package homesync

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/jhyunwoo/ccam/internal/mcp"
	"github.com/jhyunwoo/ccam/internal/share"
)

// tree maps every file under root to its content (a link to "-> target").
func tree(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if l, err := os.Readlink(p); err == nil {
			out[p] = "-> " + l
			return nil
		}
		b, err := os.ReadFile(p)
		out[p] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

var now = time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)

func notRunning(string) bool { return false }

func TestApplyFiles(t *testing.T) {
	f := newFixture(t)
	write(t, f.src, map[string]string{"CLAUDE.md": "old", "settings.json": `{"a":1}`, "rules/r.md": "rule"})
	write(t, f.group, map[string]string{"CLAUDE.md": "old", "settings.json": `{"b":2}`, "rules/r.md": "ours"})
	last := f.seen(t)
	write(t, f.src, map[string]string{"CLAUDE.md": "new", "settings.json": `{"a":1,"c":3}`, "rules/r.md": "rule 2", "skills/alpha/SKILL.md": "alpha"})
	write(t, f.home, map[string]string{".claude.json": `{"x":1}`})
	before := tree(t, f.home)
	pl := f.build(t, last, f.groupTarget())
	want := map[string]Kind{"0:CLAUDE.md": Overwrite, "0:settings.json": MergeJSON, "0:rules/r.md": Keep, "0:skills/alpha/SKILL.md": Copy}
	if k := kinds(pl); !reflect.DeepEqual(k, want) {
		t.Fatalf("kinds %v", k)
	}
	res, err := pl.Apply(now, notRunning)
	if err != nil {
		t.Fatal(err)
	}
	after := tree(t, f.group)
	backup := filepath.Join(f.group, share.BackupDir, "20261215-100000")
	for path, content := range map[string]string{
		"skills/alpha/SKILL.md": "alpha", "CLAUDE.md": "new", "rules/r.md": "ours",
		filepath.Join(share.BackupDir, "20261215-100000", "CLAUDE.md"):     "old",
		filepath.Join(share.BackupDir, "20261215-100000", "settings.json"): `{"b":2}`,
	} {
		if got := after[filepath.Join(f.group, filepath.FromSlash(path))]; got != content {
			t.Errorf("%s: %q, want %q", path, got, content)
		}
	}
	// "a" was in ~/.claude last time and the group lacks it: it stays out.
	var settings map[string]int
	if err := json.Unmarshal([]byte(after[filepath.Join(f.group, "settings.json")]), &settings); err != nil || !reflect.DeepEqual(settings, map[string]int{"b": 2, "c": 3}) {
		t.Errorf("settings %v %v", settings, err)
	}
	if res.Kept != 1 || !reflect.DeepEqual(res.Accounts, []string{"personal", "work"}) || !reflect.DeepEqual(res.Backups, []string{backup}) || len(res.Held) != 0 {
		t.Errorf("result %+v", res)
	}
	if got := tree(t, f.home); !reflect.DeepEqual(got, before) {
		t.Errorf("~/.claude changed:\n%v\n%v", before, got)
	}
}

func TestApplyLink(t *testing.T) {
	f := newFixture(t)
	write(t, f.src, map[string]string{"skills/beta/SKILL.md": "beta"})
	symlink(t, "SKILL.md", filepath.Join(f.src, "skills", "beta", "ln"))
	if _, err := f.build(t, nil, f.groupTarget()).Apply(now, notRunning); err != nil {
		t.Fatal(err)
	}
	if l, err := os.Readlink(filepath.Join(f.group, "skills", "beta", "ln")); err != nil || l != "SKILL.md" {
		t.Fatalf("link %q %v", l, err)
	}
}

func TestApplyMCP(t *testing.T) {
	f := newFixture(t)
	linear := json.RawMessage(`{"type":"http","url":"https://l"}`)
	write(t, f.home, map[string]string{".claude.json": `{"mcpServers":{"linear":{"type":"http","url":"https://l"}}}`})
	write(t, f.acct, map[string]string{".claude.json": `{"numStartups":3,"mcpServers":{"own":{"command":"o"}}}`})
	idle := filepath.Join(f.root, "profiles", "idle")
	idleJSON := `{"mcpServers":{}}`
	write(t, idle, map[string]string{".claude.json": idleJSON})
	idleTarget := Target{Name: "account idle", Dir: idle, Accounts: []string{"idle"}, Items: Items, Account: "idle", MCPState: filepath.Join(f.root, "state", "mcp", "idle")}
	pl := f.build(t, nil, f.groupTarget(), f.acctTarget(false), idleTarget)
	res, err := pl.Apply(now, func(name string) bool { return name == "idle" })
	if err != nil {
		t.Fatal(err)
	}
	store, err := mcp.Load(mcp.Path(f.group))
	if err != nil || !mcp.SameDef(store.Servers["linear"], linear) {
		t.Errorf("group: %v %v", store, err)
	}
	side, err := mcp.LocalServers(f.acct)
	if err != nil || !mcp.SameDef(side["linear"], linear) || side["own"] == nil {
		t.Errorf("side: %v %v", side, err)
	}
	if b, _ := os.ReadFile(filepath.Join(f.acct, ".claude.json")); !json.Valid(b) || !reflect.DeepEqual(jsonKeys(t, b), []string{"mcpServers", "numStartups"}) {
		t.Errorf("side's other keys: %s", b)
	}
	if b, _ := os.ReadFile(filepath.Join(idle, ".claude.json")); string(b) != idleJSON {
		t.Errorf("a running account's .claude.json was written: %s", b)
	}
	if !reflect.DeepEqual(res.Held, []string{"idle"}) || !reflect.DeepEqual(res.Accounts, []string{"personal", "work", "side"}) {
		t.Errorf("result %+v", res)
	}
	if _, ok := pl.Seen(true).MCP["linear"]; ok {
		t.Errorf("a held server was noted as seen")
	}
	if got := pl.Seen(false).MCP["linear"]; got != mcp.DefHash(linear) {
		t.Errorf("declined: %q", got)
	}
	if got := pl.Seen(true).Files; !reflect.DeepEqual(got, pl.Source.Files) {
		t.Errorf("files %v", got)
	}
}

func jsonKeys(t *testing.T, b []byte) []string {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return keys(m)
}

func TestApplyChecksTargetsAgain(t *testing.T) {
	f := newFixture(t)
	write(t, f.src, map[string]string{"settings.json": `{"a":1}`, "skills/alpha/SKILL.md": "alpha"})
	write(t, f.group, map[string]string{"settings.json": `{"b":2}`})
	linear := `{"mcpServers":{"linear":{"type":"http","url":"https://l"}}}`
	write(t, f.home, map[string]string{".claude.json": linear})
	pl := f.build(t, nil, f.groupTarget(), f.acctTarget(false))
	// While the dialog was open, the accounts wrote their own copies.
	write(t, f.group, map[string]string{"settings.json": `{"b":2,"z":9}`, "skills/alpha/SKILL.md": "mine"})
	write(t, f.acct, map[string]string{".claude.json": `{"mcpServers":{"linear":{"type":"http","url":"https://mine"}}}`})
	res, err := pl.Apply(now, notRunning)
	if err != nil {
		t.Fatal(err)
	}
	var settings map[string]int
	b, _ := os.ReadFile(filepath.Join(f.group, "settings.json"))
	if err := json.Unmarshal(b, &settings); err != nil || !reflect.DeepEqual(settings, map[string]int{"a": 1, "b": 2, "z": 9}) {
		t.Errorf("settings %s %v", b, err)
	}
	if b, _ := os.ReadFile(filepath.Join(f.group, "skills", "alpha", "SKILL.md")); string(b) != "mine" {
		t.Errorf("a file the accounts made meanwhile was replaced: %q", b)
	}
	if servers, _ := mcp.LocalServers(f.acct); !mcp.SameDef(servers["linear"], json.RawMessage(`{"type":"http","url":"https://mine"}`)) {
		t.Errorf("a server the account added meanwhile was replaced: %s", servers["linear"])
	}
	if res.Kept != 1 {
		t.Errorf("kept %d", res.Kept)
	}
}
