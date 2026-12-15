package homesync

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"

	"github.com/jhyunwoo/ccam/internal/mcp"
)

func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		path := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func symlink(t *testing.T, target, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		if runtime.GOOS == "windows" {
			t.Skip("symlinks need developer mode:", err)
		}
		t.Fatal(err)
	}
}

func sum(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func keys[V any](m map[string]V) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func TestReadSource(t *testing.T) {
	home := t.TempDir()
	write(t, home, map[string]string{
		".claude/settings.json":            `{"theme":"dark"}`,
		".claude/CLAUDE.md":                "memory",
		".claude/skills/alpha/SKILL.md":    "alpha",
		".claude/skills/synced/x/SKILL.md": "synced",
		".claude/hooks/h.sh":               "echo",
		".claude/projects/p/s.jsonl":       "{}",
		".claude/.credentials.json":        "secret",
		".claude.json":                     `{"mcpServers":{"linear":{"type":"http","url":"https://x"}}}`,
	})
	src, err := Read(home, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := keys(src.Files), []string{"CLAUDE.md", "settings.json", "skills/alpha/SKILL.md"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("files %v, want %v", got, want)
	}
	for rel, content := range map[string]string{"CLAUDE.md": "memory", "settings.json": `{"theme":"dark"}`, "skills/alpha/SKILL.md": "alpha"} {
		if f := src.Files[rel]; f.Sum != sum(content) || f.Size != int64(len(content)) || f.Mod == 0 {
			t.Errorf("%s: %+v", rel, f)
		}
	}
	if got := keys(src.MCP); !reflect.DeepEqual(got, []string{"linear"}) {
		t.Fatalf("servers %v", got)
	}
	if src.MCPSums["linear"] != mcp.DefHash(src.MCP["linear"]) || src.MCPSums["linear"] == "" {
		t.Errorf("sum %q", src.MCPSums["linear"])
	}
	if got := keys(src.Entries); !reflect.DeepEqual(got, []string{"CLAUDE.md", "settings.json", "skills"}) {
		t.Errorf("entries %v", got)
	}
	if src.Dir != filepath.Join(home, ".claude") {
		t.Errorf("dir %s", src.Dir)
	}
	if b, err := os.ReadFile(src.Path("skills/alpha/SKILL.md")); err != nil || string(b) != "alpha" {
		t.Errorf("Path: %q %v", b, err)
	}
}

func TestReadKeepsSumOfUnchanged(t *testing.T) {
	home := t.TempDir()
	write(t, home, map[string]string{".claude/CLAUDE.md": "memory"})
	first, err := Read(home, nil)
	if err != nil {
		t.Fatal(err)
	}
	f := first.Files["CLAUDE.md"]
	f.Sum = "fake"
	last := &Seen{Files: map[string]File{"CLAUDE.md": f}}
	again, err := Read(home, last)
	if err != nil {
		t.Fatal(err)
	}
	if again.Files["CLAUDE.md"].Sum != "fake" {
		t.Fatalf("an unchanged file was hashed again: %+v", again.Files["CLAUDE.md"])
	}
	write(t, home, map[string]string{".claude/CLAUDE.md": "a longer memory"})
	changed, err := Read(home, last)
	if err != nil {
		t.Fatal(err)
	}
	if changed.Files["CLAUDE.md"].Sum != sum("a longer memory") {
		t.Fatalf("a changed file kept its old sum: %+v", changed.Files["CLAUDE.md"])
	}
}

func TestReadLinks(t *testing.T) {
	home := t.TempDir()
	elsewhere := filepath.Join(t.TempDir(), "elsewhere")
	write(t, elsewhere, map[string]string{"beta/SKILL.md": "beta"})
	symlink(t, "/x", filepath.Join(elsewhere, "beta", "ln"))
	symlink(t, elsewhere, filepath.Join(home, ".claude", "skills"))
	src, err := Read(home, nil)
	if err != nil {
		t.Fatal(err)
	}
	if src.Files["skills/beta/SKILL.md"].Sum != sum("beta") {
		t.Errorf("file through a linked folder: %+v", src.Files)
	}
	if src.Files["skills/beta/ln"].Sum != "link:"+filepath.FromSlash("/x") { // Windows writes \x
		t.Errorf("link: %+v", src.Files["skills/beta/ln"])
	}
	want, _ := filepath.EvalSymlinks(elsewhere)
	if src.Entries["skills"] != want {
		t.Errorf("entry %q, want %q", src.Entries["skills"], want)
	}
}

func TestReadMissing(t *testing.T) {
	src, err := Read(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(src.Files) != 0 || len(src.MCP) != 0 {
		t.Fatalf("%+v", src)
	}
}

func TestSeenRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state", "claude-home.json")
	if s, err := LoadSeen(path); s != nil || err != nil {
		t.Fatalf("missing: %v %v", s, err)
	}
	s := &Seen{Files: map[string]File{"CLAUDE.md": {Size: 6, Mod: 42, Sum: "abc"}}, MCP: map[string]string{"linear": "def"}}
	if err := s.Save(path); err != nil {
		t.Fatal(err)
	}
	back, err := LoadSeen(path)
	if err != nil || !reflect.DeepEqual(back, s) {
		t.Fatalf("%+v %v", back, err)
	}
	if runtime.GOOS != "windows" {
		if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
			t.Errorf("mode %v", info.Mode())
		}
	}
	var raw map[string]json.RawMessage
	data, _ := os.ReadFile(path)
	if json.Unmarshal(data, &raw) != nil || raw["files"] == nil || raw["mcp"] == nil {
		t.Errorf("json %s", data)
	}
}

func TestReadSkipsFinderFiles(t *testing.T) {
	f := newFixture(t)
	write(t, f.src, map[string]string{"skills/a/SKILL.md": "a", "skills/.DS_Store": "x", "skills/a/.DS_Store": "x"})
	src, err := Read(f.home, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := keys(src.Files); !reflect.DeepEqual(got, []string{"skills/a/SKILL.md"}) {
		t.Fatalf("files %v", got)
	}
}
