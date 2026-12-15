package homesync

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

// A plugin and a marketplace are named as Claude Code names them, and a
// plugin is new where the target lacks it, whatever other plugins it has.
func TestLinesNamePluginsAndMarketplaces(t *testing.T) {
	f := newFixture(t)
	write(t, f.src, map[string]string{
		"plugins/cache/m/superpowers/1.0.0/skills/x/SKILL.md": "x",
		"plugins/marketplaces/official/README.md":             "readme",
		"plugins/cache/m/other/1.0.0/a.md":                    "a",
	})
	write(t, f.group, map[string]string{"plugins/cache/m/other/1.0.0/b.md": "b"})
	lines(t, f.build(t, nil, f.groupTarget()), []Line{{"plugins/", "new: official marketplace, superpowers; updated: other"}})
}

// A marketplace is a git checkout: when the accounts changed a file of it,
// all of it stays as they have it, also when they change it after the plan.
func TestMarketplaceStaysWhole(t *testing.T) {
	f := newFixture(t)
	a, b := "plugins/marketplaces/official/a.md", "plugins/marketplaces/official/b.md"
	write(t, f.src, map[string]string{a: "1", b: "1"})
	write(t, f.group, map[string]string{a: "1", b: "1"})
	last := f.seen(t)
	write(t, f.src, map[string]string{a: "2", b: "2"})

	pl := f.build(t, last, f.groupTarget())
	if k := kinds(pl); k["0:"+a] != Overwrite || k["0:"+b] != Overwrite {
		t.Fatalf("kinds %v", k)
	}
	write(t, f.group, map[string]string{a: "edited"}) // while the dialog is open
	if _, err := pl.Apply(now, notRunning); err != nil {
		t.Fatal(err)
	}
	if got := tree(t, f.group)[filepath.Join(f.group, filepath.FromSlash(b))]; got != "1" {
		t.Errorf("b.md: %q", got)
	}

	c := "plugins/marketplaces/official/c.md"
	write(t, f.src, map[string]string{c: "new"})
	pl = f.build(t, last, f.groupTarget())
	if k := kinds(pl); k["0:"+a] != Keep || k["0:"+b] != Keep || k["0:"+c] != Keep || !pl.Empty() {
		t.Fatalf("kinds %v", k)
	}
	// Only a.md was changed in the accounts: b.md and c.md stay with it.
	lines(t, pl, []Line{{"", "1 file differs in the accounts and stays as it is"}})
}

// A marketplace the accounts held back in one round stays whole in the
// next, when ~/.claude changes files of it that they still have as ccam
// last saw them or lack: those would mix two versions of it.
func TestMarketplaceHeldBackStaysWhole(t *testing.T) {
	f := newFixture(t)
	m := "plugins/marketplaces/official/"
	a, b, c, n := m+"a.md", m+"b.md", m+"c.md", m+"n.md"
	write(t, f.src, map[string]string{a: "1", b: "1", c: "1"})
	write(t, f.group, map[string]string{a: "1", b: "1", c: "1"})
	last := f.seen(t)

	// ~/.claude moves to a second version, which adds n.md; the accounts
	// edited a.md, so all of it stays at the first.
	write(t, f.src, map[string]string{a: "22", b: "22", n: "22"})
	write(t, f.group, map[string]string{a: "edited"})
	pl := f.build(t, last, f.groupTarget())
	if k := kinds(pl); k["0:"+a] != Keep || k["0:"+b] != Keep || k["0:"+n] != Keep {
		t.Fatalf("kinds %v", k)
	}
	if _, err := pl.Apply(now, notRunning); err != nil {
		t.Fatal(err)
	}
	// Noted as the dashboard notes it once applied.
	record := filepath.Join(f.root, "state", "claude-home.json")
	if err := pl.Seen(true).Save(record); err != nil {
		t.Fatal(err)
	}
	last, err := LoadSeen(record)
	if err != nil {
		t.Fatal(err)
	}
	before := tree(t, f.group)

	// c.md, the same in both versions, and n.md change.
	write(t, f.src, map[string]string{c: "333", n: "333"})
	pl = f.build(t, last, f.groupTarget())
	if k := kinds(pl); len(k) != 2 || k["0:"+c] != Keep || k["0:"+n] != Keep || !pl.Empty() {
		t.Fatalf("kinds %v, empty %v", k, pl.Empty())
	}
	lines(t, pl, []Line{{"", "1 file differs in the accounts and stays as it is"}})
	res, err := pl.Apply(now, notRunning)
	if err != nil || res.Kept != 1 {
		t.Fatal(res, err)
	}
	if got := tree(t, f.group); !reflect.DeepEqual(got, before) {
		t.Errorf("the group's marketplace changed:\n%v\n%v", before, got)
	}
}

// A target that lacks a marketplace ccam saw before gets none of it when
// files of it change, and is not told that anything of it stays; a
// marketplace new in ~/.claude comes whole.
func TestMarketplaceMissingFromTargetIsNotCopiedInPart(t *testing.T) {
	f := newFixture(t)
	a, b := "plugins/marketplaces/official/a.md", "plugins/marketplaces/official/b.md"
	fresh := "plugins/marketplaces/fresh/x.md"
	write(t, f.src, map[string]string{a: "1", b: "1"})
	last := f.seen(t)
	write(t, f.src, map[string]string{a: "22", fresh: "x"})

	pl := f.build(t, last, f.groupTarget())
	if k := kinds(pl); k["0:"+a] != Keep || k["0:"+fresh] != Copy {
		t.Fatalf("kinds %v", k)
	}
	// Nothing of the accounts differs: they lack it, which is not counted.
	lines(t, pl, []Line{{"plugins/", "new: fresh marketplace"}})
	if res, err := pl.Apply(now, notRunning); err != nil || res.Kept != 0 {
		t.Fatal(res, err)
	}
	want := map[string]string{filepath.Join(f.group, filepath.FromSlash(fresh)): "x"}
	if got := tree(t, f.group); !reflect.DeepEqual(got, want) {
		t.Errorf("group %v", got)
	}
}

// A target that holds all of a marketplace as ccam last saw it, its git
// folder and links included, gets the file that changed.
func TestMarketplaceInStepIsUpdated(t *testing.T) {
	f := newFixture(t)
	m := "plugins/marketplaces/official/"
	files := map[string]string{m + "a.md": "1", m + "b.md": "1", m + ".git/HEAD": "ref: refs/heads/main", m + ".git/objects/ab/cdef": "object"}
	write(t, f.src, files)
	write(t, f.group, files)
	switch err := os.Symlink("a.md", filepath.Join(f.src, filepath.FromSlash(m+"ln"))); {
	case err == nil:
		symlink(t, "a.md", filepath.Join(f.group, filepath.FromSlash(m+"ln")))
	case runtime.GOOS == "windows":
		t.Log("no links here:", err)
	default:
		t.Fatal(err)
	}
	last := f.seen(t)
	write(t, f.src, map[string]string{m + "b.md": "22"})

	pl := f.build(t, last, f.groupTarget())
	if k := kinds(pl); len(k) != 1 || k["0:"+m+"b.md"] != Overwrite {
		t.Fatalf("kinds %v", k)
	}
	lines(t, pl, []Line{{"plugins/", "updated: official marketplace"}})
	if _, err := pl.Apply(now, notRunning); err != nil {
		t.Fatal(err)
	}
	if got := tree(t, f.group)[filepath.Join(f.group, filepath.FromSlash(m+"b.md"))]; got != "22" {
		t.Errorf("b.md: %q", got)
	}
}

// A link of a marketplace that points out of ~/.claude/plugins is copied
// as an absolute path; that copy still counts as the link, so the
// marketplace keeps getting updates.
func TestMarketplaceWithACopiedLinkIsUpdated(t *testing.T) {
	f := newFixture(t)
	m := "plugins/marketplaces/official/"
	write(t, f.src, map[string]string{"CLAUDE.md": "memory", m + "a.md": "1"})
	symlink(t, "../../../CLAUDE.md", filepath.Join(f.src, filepath.FromSlash(m+"ln")))
	pl := f.build(t, nil, f.groupTarget())
	if _, err := pl.Apply(now, notRunning); err != nil {
		t.Fatal(err)
	}
	last := pl.Seen(true)
	if l, err := os.Readlink(filepath.Join(f.group, filepath.FromSlash(m+"ln"))); err != nil || !filepath.IsAbs(l) {
		t.Fatalf("the copy of the link: %q %v", l, err)
	}

	write(t, f.src, map[string]string{m + "a.md": "22"})
	pl = f.build(t, last, f.groupTarget())
	if k := kinds(pl); len(k) != 1 || k["0:"+m+"a.md"] != Overwrite {
		t.Fatalf("kinds %v", k)
	}
}

// A target with a file where ~/.claude has a folder keeps its file, and the
// other targets still get theirs.
func TestTargetWithAFileForAFolder(t *testing.T) {
	f := newFixture(t)
	write(t, f.src, map[string]string{"skills/alpha/SKILL.md": "alpha", "skills/alpha/ref.md": "ref"})
	write(t, f.group, map[string]string{"skills/alpha": "a file"})
	pl := f.build(t, nil, f.groupTarget(), f.acctTarget(false))
	if k := kinds(pl); k["0:skills/alpha/SKILL.md"] != Keep || k["1:skills/alpha/SKILL.md"] != Copy {
		t.Fatalf("kinds %v", k)
	}
	// The one file in the way is what differs, not each file it holds up.
	lines(t, pl, []Line{{"skills/", "new: alpha"}, {"", "1 file differs in the accounts and stays as it is"}})
	if res, err := pl.Apply(now, notRunning); err != nil || res.Kept != 1 {
		t.Fatal(res, err)
	}
	if got := tree(t, f.group)[filepath.Join(f.group, "skills", "alpha")]; got != "a file" {
		t.Errorf("group: %q", got)
	}
	if got := tree(t, f.acct)[filepath.Join(f.acct, "skills", "alpha", "SKILL.md")]; got != "alpha" {
		t.Errorf("account: %q", got)
	}
}

// What stays is counted once however many targets keep it, MCP servers too.
func TestCountsWhatStays(t *testing.T) {
	f := newFixture(t)
	write(t, f.src, map[string]string{"CLAUDE.md": "mine"})
	write(t, f.group, map[string]string{"CLAUDE.md": "group"})
	write(t, f.acct, map[string]string{"CLAUDE.md": "side", ".claude.json": `{"mcpServers":{"linear":{"type":"http","url":"https://other"}}}`})
	write(t, f.home, map[string]string{".claude.json": `{"mcpServers":{"linear":{"type":"http","url":"https://l"}}}`})
	pl := f.build(t, nil, f.groupTarget(), f.acctTarget(false))
	want := "1 file and 1 MCP server differ in the accounts and stay as they are"
	lines(t, pl, []Line{{"MCP servers", "new: linear"}, {"", want}})
	res, err := pl.Apply(now, notRunning)
	if err != nil {
		t.Fatal(err)
	}
	if res.Kept != 1 || res.KeptServers != 1 || KeptText(res.Kept, res.KeptServers) != want {
		t.Errorf("%+v %q", res, KeptText(res.Kept, res.KeptServers))
	}
	for _, c := range []struct {
		files, servers int
		want           string
	}{
		{1, 0, "1 file differs in the accounts and stays as it is"},
		{3, 0, "3 files differ in the accounts and stay as they are"},
		{0, 1, "1 MCP server differs in the accounts and stays as it is"},
		{2, 2, "2 files and 2 MCP servers differ in the accounts and stay as they are"},
	} {
		if got := KeptText(c.files, c.servers); got != c.want {
			t.Errorf("%d %d: %q", c.files, c.servers, got)
		}
	}
}

// A link to nothing where ~/.claude has a folder stays as the target has
// it, and the other targets still get theirs: it made every copy fail.
func TestTargetWithALinkToNothingForAFolder(t *testing.T) {
	f := newFixture(t)
	write(t, f.src, map[string]string{"skills/alpha/SKILL.md": "alpha"})
	if err := os.MkdirAll(filepath.Join(f.group, "skills"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(f.group, "gone"), filepath.Join(f.group, "skills", "alpha")); err != nil {
		t.Skip("no links here:", err)
	}
	pl := f.build(t, nil, f.groupTarget(), f.acctTarget(false))
	if k := kinds(pl); k["0:skills/alpha/SKILL.md"] != Keep || k["1:skills/alpha/SKILL.md"] != Copy {
		t.Fatalf("kinds %v", k)
	}
	if _, err := pl.Apply(now, notRunning); err != nil {
		t.Fatal(err)
	}
	if got := tree(t, f.acct)[filepath.Join(f.acct, "skills", "alpha", "SKILL.md")]; got != "alpha" {
		t.Errorf("account: %q", got)
	}
}

// A file named plugins where ~/.claude has the folder keeps its file also
// for the plugin registry: on Windows reading under it is "not found".
func TestRegistryUnderAFile(t *testing.T) {
	f := newFixture(t)
	write(t, f.src, map[string]string{"plugins/installed_plugins.json": registry(filepath.Join(f.src, "plugins"), map[string]string{"p@m": "1"})})
	write(t, f.group, map[string]string{"plugins": "a file"})
	pl := f.build(t, nil, f.groupTarget())
	if k := kinds(pl); k["0:plugins/installed_plugins.json"] != Keep {
		t.Fatalf("kinds %v", k)
	}
	if _, err := pl.Apply(now, notRunning); err != nil {
		t.Fatal(err)
	}
	if got := tree(t, f.group)[filepath.Join(f.group, "plugins")]; got != "a file" {
		t.Errorf("group: %q", got)
	}
}
