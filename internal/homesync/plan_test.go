package homesync

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/launcher"
	"github.com/jhyunwoo/ccam/internal/mcp"
	"github.com/jhyunwoo/ccam/internal/paths"
)

// fixture is a home with ~/.claude, a group folder and an account folder.
type fixture struct{ root, home, src, group, acct string }

func newFixture(t *testing.T) fixture {
	t.Helper()
	root := t.TempDir()
	f := fixture{root: root, home: filepath.Join(root, "home"), group: filepath.Join(root, "groups", "default"), acct: filepath.Join(root, "profiles", "side")}
	f.src = filepath.Join(f.home, ".claude")
	for _, d := range []string{f.src, f.group, f.acct} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func (f fixture) groupTarget() Target {
	return Target{Name: "group default", Dir: f.group, Accounts: []string{"personal", "work"}, Items: Items}
}

func (f fixture) acctTarget(running bool) Target {
	return Target{Name: "account side", Dir: f.acct, Accounts: []string{"side"}, Items: Items, Account: "side", MCPState: filepath.Join(f.root, "state", "mcp", "side"), Running: running}
}

func (f fixture) build(t *testing.T, last *Seen, targets ...Target) *Plan {
	t.Helper()
	src, err := Read(f.home, last)
	if err != nil {
		t.Fatal(err)
	}
	pl, err := Build(src, last, targets)
	if err != nil {
		t.Fatal(err)
	}
	return pl
}

// seen is a record of ~/.claude as it is now.
func (f fixture) seen(t *testing.T) *Seen {
	t.Helper()
	src, err := Read(f.home, nil)
	if err != nil {
		t.Fatal(err)
	}
	return (&Plan{Source: src}).Seen(false)
}

// kinds maps "<target index>:<rel>" to each op's kind.
func kinds(pl *Plan) map[string]Kind {
	out := map[string]Kind{}
	for _, op := range pl.Ops {
		out[string(rune('0'+op.Target))+":"+op.Rel] = op.Kind
	}
	return out
}

func lines(t *testing.T, pl *Plan, want []Line) {
	t.Helper()
	if got := pl.Lines(); !reflect.DeepEqual(got, want) {
		t.Fatalf("lines\n got %q\nwant %q", got, want)
	}
}

func TestTargets(t *testing.T) {
	t.Setenv("CCAM_HOME", t.TempDir())
	p := paths.FromEnv()
	cfg := &config.Config{
		Profiles: []config.Profile{{Name: "personal", Slot: 1}, {Name: "work", Slot: 2}, {Name: "side", Slot: 3}},
		Groups: []config.Group{
			{Name: "default", Items: []string{"mcp", "settings", "memory", "extensions"}, Members: []string{"work", "personal"}},
			{Name: "team", Items: []string{"history"}, Members: []string{"work"}},
			{Name: "empty", Items: []string{"settings"}},
		},
	}
	got := Targets(cfg, p, func(name string) bool { return name == "side" })
	want := []Target{
		{Name: "group default", Dir: p.GroupDir("default"), Accounts: []string{"personal", "work"}, Items: []string{"mcp", "settings", "memory", "extensions"}},
		{Name: "account side", Dir: p.ProfileDir("side"), Accounts: []string{"side"}, Items: Items, Account: "side", MCPState: launcher.MCPStateDir(p, "side"), Running: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("\n got %+v\nwant %+v", got, want)
	}
}

func TestBuildFirstTime(t *testing.T) {
	f := newFixture(t)
	write(t, f.src, map[string]string{"skills/alpha/SKILL.md": "alpha", "CLAUDE.md": "mine", "settings.json": `{"hooks":{"SessionStart":[1]}}`})
	write(t, f.group, map[string]string{"CLAUDE.md": "group", "settings.json": `{"theme":"dark"}`})
	pl := f.build(t, nil, f.groupTarget())
	lines(t, pl, []Line{{"settings.json", "adds hooks.SessionStart"}, {"skills/", "new: alpha"}, {"", "1 file differs in the accounts and stays as it is"}})
	if pl.Empty() || !pl.First() {
		t.Errorf("empty %v first %v", pl.Empty(), pl.First())
	}
	if got := pl.Accounts(); !reflect.DeepEqual(got, []string{"personal", "work"}) {
		t.Errorf("accounts %v", got)
	}
	if k := kinds(pl); k["0:CLAUDE.md"] != Keep || k["0:skills/alpha/SKILL.md"] != Copy || k["0:settings.json"] != MergeJSON {
		t.Errorf("kinds %v", k)
	}
}

func TestBuildSinceLast(t *testing.T) {
	f := newFixture(t)
	write(t, f.src, map[string]string{"CLAUDE.md": "old"})
	write(t, f.group, map[string]string{"CLAUDE.md": "old"})
	last := f.seen(t)
	write(t, f.src, map[string]string{"CLAUDE.md": "newer"})
	pl := f.build(t, last, f.groupTarget())
	lines(t, pl, []Line{{"CLAUDE.md", "updated"}})
	if k := kinds(pl); k["0:CLAUDE.md"] != Overwrite || pl.First() {
		t.Errorf("kinds %v, first %v", k, pl.First())
	}

	// The accounts edited the group's copy: it stays.
	write(t, f.group, map[string]string{"CLAUDE.md": "edited"})
	pl = f.build(t, last, f.groupTarget())
	if k := kinds(pl); k["0:CLAUDE.md"] != Keep || !pl.Empty() {
		t.Fatalf("kinds %v, empty %v", k, pl.Empty())
	}
	lines(t, pl, []Line{{"", "1 file differs in the accounts and stays as it is"}})
}

func TestBuildNothingNew(t *testing.T) {
	f := newFixture(t)
	write(t, f.src, map[string]string{"CLAUDE.md": "mine", "skills/alpha/SKILL.md": "alpha"})
	pl := f.build(t, f.seen(t), f.groupTarget())
	if len(pl.Ops) != 0 || len(pl.MCP) != 0 || !pl.Empty() {
		t.Fatalf("%+v", pl)
	}
}

func TestBuildLinkedEntry(t *testing.T) {
	f := newFixture(t)
	write(t, f.group, map[string]string{"skills/alpha/SKILL.md": "alpha"})
	symlink(t, filepath.Join(f.group, "skills"), filepath.Join(f.src, "skills"))
	write(t, f.src, map[string]string{"CLAUDE.md": "mine"})
	pl := f.build(t, nil, f.groupTarget())
	for _, op := range pl.Ops {
		if strings.HasPrefix(op.Rel, "skills/") {
			t.Errorf("an op through the group's own folder: %+v", op)
		}
	}
	if k := kinds(pl); k["0:CLAUDE.md"] != Copy {
		t.Errorf("kinds %v", k)
	}

	// An account registered in place: its folder is ~/.claude.
	pl = f.build(t, nil, Target{Name: "account main", Dir: f.src, Accounts: []string{"main"}, Items: Items, Account: "main"})
	if len(pl.Ops) != 0 || len(pl.MCP) != 0 {
		t.Fatalf("%+v", pl.Ops)
	}
}

func TestBuildBadJSON(t *testing.T) {
	f := newFixture(t)
	write(t, f.src, map[string]string{"settings.json": `{"a":1}`})
	write(t, f.group, map[string]string{"settings.json": `{`})
	pl := f.build(t, nil, f.groupTarget())
	if k := kinds(pl); k["0:settings.json"] != Keep {
		t.Fatalf("kinds %v", k)
	}
}

func TestBuildMCP(t *testing.T) {
	f := newFixture(t)
	write(t, f.home, map[string]string{".claude.json": `{"mcpServers":{"linear":{"type":"http","url":"https://l"},"fs":{"command":"fs"}}}`})
	store := &mcp.Store{Servers: map[string]json.RawMessage{"fs": json.RawMessage(`{"command":"fs"}`)}}
	if err := store.Save(mcp.Path(f.group)); err != nil {
		t.Fatal(err)
	}
	pl := f.build(t, nil, f.groupTarget(), f.acctTarget(true))
	want := []MCPOp{{0, "linear", MCPAdd}, {1, "fs", MCPHeld}, {1, "linear", MCPHeld}}
	if !reflect.DeepEqual(pl.MCP, want) {
		t.Fatalf("\n got %+v\nwant %+v", pl.MCP, want)
	}
	lines(t, pl, []Line{{"MCP servers", "new: linear"}})
	if got := pl.Accounts(); !reflect.DeepEqual(got, []string{"personal", "work"}) {
		t.Errorf("accounts %v", got)
	}

	// Only held servers: nothing to ask.
	if pl := f.build(t, nil, f.acctTarget(true)); !pl.Empty() {
		t.Errorf("held only: %+v", pl.MCP)
	}

	// linear changed in ~/.claude.json; the group still has what ccam saw.
	store.Servers["linear"] = json.RawMessage(`{"type":"http","url":"https://l"}`)
	if err := store.Save(mcp.Path(f.group)); err != nil {
		t.Fatal(err)
	}
	last := f.seen(t)
	write(t, f.home, map[string]string{".claude.json": `{"mcpServers":{"linear":{"type":"http","url":"https://l2"},"fs":{"command":"fs"}}}`})
	pl = f.build(t, last, f.groupTarget())
	if want := []MCPOp{{0, "linear", MCPReplace}}; !reflect.DeepEqual(pl.MCP, want) {
		t.Fatalf("replace: %+v", pl.MCP)
	}
	lines(t, pl, []Line{{"MCP servers", "updated: linear"}})

	// The group's linear was changed by the accounts: kept.
	store.Servers["linear"] = json.RawMessage(`{"type":"http","url":"https://mine"}`)
	if err := store.Save(mcp.Path(f.group)); err != nil {
		t.Fatal(err)
	}
	pl = f.build(t, last, f.groupTarget())
	if want := []MCPOp{{0, "linear", MCPKeep}}; !reflect.DeepEqual(pl.MCP, want) || !pl.Empty() {
		t.Fatalf("keep: %+v", pl.MCP)
	}
}

func TestBuildRegistry(t *testing.T) {
	f := newFixture(t)
	from := filepath.Join(f.src, "plugins", "cache", "m", "p", "1")
	reg, _ := json.Marshal(map[string]any{"version": 2, "plugins": map[string]any{"p@m": []any{map[string]any{"installPath": from}}}})
	write(t, f.src, map[string]string{"plugins/installed_plugins.json": string(reg), "plugins/cache/m/p/1/x": "x"})
	pl := f.build(t, nil, f.groupTarget())
	for _, op := range pl.Ops {
		if op.Rel != "plugins/installed_plugins.json" {
			continue
		}
		want, _ := json.Marshal(filepath.Join(f.group, "plugins", "cache", "m", "p", "1"))
		if op.Kind != MergeRegistry || !strings.Contains(string(op.data), string(want)) {
			t.Fatalf("%v %s", op.Kind, op.data)
		}
		return
	}
	t.Fatalf("no registry op: %+v", pl.Ops)
}

func TestLinesNames(t *testing.T) {
	f := newFixture(t)
	for _, n := range []string{"a", "b", "c", "d", "e", "f"} {
		write(t, f.src, map[string]string{"skills/" + n + "/SKILL.md": n})
	}
	lines(t, f.build(t, nil, f.groupTarget()), []Line{{"skills/", "new: a, b, c, d +2 more"}})
}

// registry is an installed_plugins.json with plugin p@m at version under dir.
func registry(dir string, plugins map[string]string) string {
	m := map[string]any{}
	for key, version := range plugins {
		m[key] = []any{map[string]any{"scope": "user", "version": version, "installPath": filepath.Join(dir, "cache", "m", key, version)}}
	}
	b, _ := json.Marshal(map[string]any{"version": 2, "plugins": m})
	return string(b)
}

func opOf(t *testing.T, pl *Plan, ti int, rel string) Op {
	t.Helper()
	for _, op := range pl.Ops {
		if op.Target == ti && op.Rel == rel {
			return op
		}
	}
	t.Fatalf("no op for %d:%s in %+v", ti, rel, pl.Ops)
	return Op{}
}

func TestBuildBadSourceJSON(t *testing.T) {
	f := newFixture(t)
	write(t, f.src, map[string]string{"settings.json": `{"a":1}`})
	write(t, f.group, map[string]string{"settings.json": `{"a":1}`})
	last := f.seen(t)
	write(t, f.src, map[string]string{"settings.json": `{"a":1,`})
	pl := f.build(t, last, f.groupTarget())
	if k := kinds(pl); len(k) != 0 || !pl.Empty() {
		t.Fatalf("a broken ~/.claude/settings.json was planned: %v", k)
	}
	pl = f.build(t, nil, f.acctTarget(false))
	if k := kinds(pl); len(k) != 0 {
		t.Fatalf("a broken ~/.claude/settings.json was planned for a target without one: %v", k)
	}
}

func TestBuildSettingsNamesKeysWhenReplaced(t *testing.T) {
	f := newFixture(t)
	write(t, f.src, map[string]string{"settings.json": `{"a":1}`})
	write(t, f.group, map[string]string{"settings.json": `{"a":1}`})
	last := f.seen(t)
	write(t, f.src, map[string]string{"settings.json": `{"a":1,"hooks":{"SessionStart":[1]}}`})
	pl := f.build(t, last, f.groupTarget())
	if op := opOf(t, pl, 0, "settings.json"); op.Kind != Overwrite {
		t.Fatalf("kind %v", op.Kind)
	}
	lines(t, pl, []Line{{"settings.json", "adds hooks.SessionStart"}})
}

func TestBuildSettingsKeepsWhatTheAccountsRemoved(t *testing.T) {
	f := newFixture(t)
	write(t, f.src, map[string]string{"settings.json": `{"hooks":{"S":[1]},"theme":"dark"}`})
	write(t, f.group, map[string]string{"settings.json": `{"hooks":{"S":[1]},"theme":"dark"}`})
	last := f.seen(t)
	write(t, f.group, map[string]string{"settings.json": `{"theme":"dark","model":"m"}`})
	write(t, f.src, map[string]string{"settings.json": `{"hooks":{"S":[1]},"theme":"dark","x":1}`})
	pl := f.build(t, last, f.groupTarget())
	op := opOf(t, pl, 0, "settings.json")
	var got map[string]any
	if err := json.Unmarshal(op.data, &got); err != nil || op.Kind != MergeJSON {
		t.Fatalf("%v %s %v", op.Kind, op.data, err)
	}
	if !reflect.DeepEqual(got, map[string]any{"theme": "dark", "model": "m", "x": float64(1)}) {
		t.Fatalf("merged %v", got)
	}
	lines(t, pl, []Line{{"settings.json", "adds x"}})
}

func TestBuildRegistryReplacesAnUpdatedPlugin(t *testing.T) {
	f := newFixture(t)
	srcPlugins, grpPlugins := filepath.Join(f.src, "plugins"), filepath.Join(f.group, "plugins")
	write(t, f.src, map[string]string{"plugins/installed_plugins.json": registry(srcPlugins, map[string]string{"p@m": "1.0.0", "q@m": "1.0.0"})})
	write(t, f.group, map[string]string{"plugins/installed_plugins.json": registry(grpPlugins, map[string]string{"p@m": "1.0.0", "q@m": "2.0.0"})})
	last := f.seen(t)
	write(t, f.src, map[string]string{"plugins/installed_plugins.json": registry(srcPlugins, map[string]string{"p@m": "1.1.0", "q@m": "1.1.0"})})
	pl := f.build(t, last, f.groupTarget())
	op := opOf(t, pl, 0, "plugins/installed_plugins.json")
	// p@m was as ccam last saw it: replaced, not doubled. q@m was updated
	// in the accounts: it stays.
	if want := registry(grpPlugins, map[string]string{"p@m": "1.1.0", "q@m": "2.0.0"}); op.Kind != MergeRegistry || !sameJSON(op.data, []byte(want)) {
		t.Fatalf("%v\n got %s\nwant %s", op.Kind, op.data, want)
	}
}

func TestBuildRegistryDoesNotBringBackARemovedPlugin(t *testing.T) {
	f := newFixture(t)
	srcPlugins, grpPlugins := filepath.Join(f.src, "plugins"), filepath.Join(f.group, "plugins")
	write(t, f.src, map[string]string{"plugins/installed_plugins.json": registry(srcPlugins, map[string]string{"x@m": "1"})})
	write(t, f.group, map[string]string{"plugins/installed_plugins.json": registry(grpPlugins, map[string]string{"x@m": "1"})})
	last := f.seen(t)
	write(t, f.group, map[string]string{"plugins/installed_plugins.json": registry(grpPlugins, map[string]string{})})
	write(t, f.src, map[string]string{"plugins/installed_plugins.json": registry(srcPlugins, map[string]string{"x@m": "1", "y@m": "1"})})
	pl := f.build(t, last, f.groupTarget(), f.acctTarget(false))
	if want := registry(grpPlugins, map[string]string{"y@m": "1"}); !sameJSON(opOf(t, pl, 0, "plugins/installed_plugins.json").data, []byte(want)) {
		t.Fatalf("group: %s", opOf(t, pl, 0, "plugins/installed_plugins.json").data)
	}
	// An account without a registry gets only the plugin ~/.claude gained.
	if want := registry(filepath.Join(f.acct, "plugins"), map[string]string{"y@m": "1"}); !sameJSON(opOf(t, pl, 1, "plugins/installed_plugins.json").data, []byte(want)) {
		t.Fatalf("account: %s", opOf(t, pl, 1, "plugins/installed_plugins.json").data)
	}
}
