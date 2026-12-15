package share

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/jhyunwoo/ccam/internal/config"
)

// account makes a logged-in account folder with every shareable entry.
func account(t *testing.T, root, name string) string {
	t.Helper()
	dir := filepath.Join(root, "profiles", name)
	for _, d := range []string{"agents", "commands", "skills", "plugins", "projects"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for name, body := range map[string]string{".credentials.json": `{"token":"secret"}`, ".claude.json": `{"oauthAccount":{}}`,
		"settings.json": "{}", "CLAUDE.md": "notes", "agents/a.md": "agent", "skills/s.md": "skill"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// A link (or hard link) under a shareable name that leads to the login, or
// to a folder that holds it, is refused: nothing of the login may reach a
// group, whatever name it goes by.
func TestALoginNeverReachesAGroupThroughALink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file links need Developer Mode on Windows")
	}
	all := config.Share{}
	for _, item := range config.Items {
		if item != "mcp" {
			all.Set(item, "g")
		}
	}
	plant := map[string]func(dir, other string) error{
		"a file link to the token": func(dir, _ string) error {
			os.Remove(filepath.Join(dir, "CLAUDE.md"))
			return os.Symlink(".credentials.json", filepath.Join(dir, "CLAUDE.md"))
		},
		"a file link to .claude.json": func(dir, _ string) error {
			os.Remove(filepath.Join(dir, "settings.json"))
			return os.Symlink(filepath.Join(dir, ".claude.json"), filepath.Join(dir, "settings.json"))
		},
		"a hard link to the token": func(dir, _ string) error {
			os.Remove(filepath.Join(dir, "settings.json"))
			return os.Link(filepath.Join(dir, ".credentials.json"), filepath.Join(dir, "settings.json"))
		},
		"a folder link to the account itself": func(dir, _ string) error {
			os.RemoveAll(filepath.Join(dir, "skills"))
			return os.Symlink(".", filepath.Join(dir, "skills"))
		},
		"a folder link above the account": func(dir, _ string) error {
			os.RemoveAll(filepath.Join(dir, "commands"))
			return os.Symlink("..", filepath.Join(dir, "commands"))
		},
		"a folder link to another account": func(dir, other string) error {
			os.RemoveAll(filepath.Join(dir, "skills"))
			return os.Symlink(other, filepath.Join(dir, "skills"))
		},
		"a link inside a folder": func(dir, _ string) error {
			return os.Symlink("../.credentials.json", filepath.Join(dir, "agents", "x.md"))
		},
		"a hard link inside a folder": func(dir, _ string) error {
			return os.Link(filepath.Join(dir, ".credentials.json"), filepath.Join(dir, "agents", "x.md"))
		},
		"a folder link inside a folder": func(dir, _ string) error {
			return os.Symlink("..", filepath.Join(dir, "skills", "all"))
		},
		"a link that passes through the groups folder": func(dir, other string) error {
			os.Remove(filepath.Join(dir, "CLAUDE.md"))
			return os.Symlink(filepath.Join(filepath.Dir(filepath.Dir(dir)), "groups", "..", "profiles", filepath.Base(other), ".credentials.json"), filepath.Join(dir, "CLAUDE.md"))
		},
	}
	for name, do := range plant {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			dir, other := account(t, root, "a"), account(t, root, "b")
			groups := filepath.Join(root, "groups")
			os.MkdirAll(groups, 0o700)
			if err := do(dir, other); err != nil {
				t.Fatal(err)
			}
			pl, err := Build(dir, groups, config.Share{}, all, Options{})
			if err == nil {
				err = pl.Apply()
			}
			if err == nil || !strings.Contains(err.Error(), "a login is never shared") {
				t.Fatalf("shared anyway: %v", err)
			}
			// Nothing of the login is under the groups folder.
			filepath.WalkDir(groups, func(p string, d os.DirEntry, _ error) error {
				if data, err := os.ReadFile(p); err == nil && (strings.Contains(string(data), "secret") || strings.Contains(string(data), "oauthAccount")) {
					t.Errorf("%s holds the login", p)
				}
				return nil
			})
		})
	}
}

// What people do link stays shareable: a dotfiles file, a folder elsewhere,
// links between an account's own entries.
func TestOrdinaryLinksAreNoLeak(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file links need Developer Mode on Windows")
	}
	root := t.TempDir()
	dir := account(t, root, "a")
	dot := filepath.Join(root, "dotfiles")
	os.MkdirAll(filepath.Join(dot, "skills"), 0o700)
	os.WriteFile(filepath.Join(dot, "CLAUDE.md"), []byte("mine"), 0o600)
	os.WriteFile(filepath.Join(dot, "skills", "x.md"), []byte("x"), 0o600)
	os.Remove(filepath.Join(dir, "CLAUDE.md"))
	os.RemoveAll(filepath.Join(dir, "skills"))
	os.Symlink(filepath.Join(dot, "CLAUDE.md"), filepath.Join(dir, "CLAUDE.md"))
	os.Symlink(filepath.Join(dot, "skills"), filepath.Join(dir, "skills"))
	os.Symlink("a.md", filepath.Join(dir, "agents", "alias.md"))
	os.Symlink(filepath.Join(dir, "missing"), filepath.Join(dir, "agents", "dangling.md"))
	for _, e := range []string{"CLAUDE.md", "skills", "agents", "settings.json", "plugins", "projects", "history.jsonl"} {
		if err := Leak(dir, filepath.Join(dir, e)); err != nil {
			t.Errorf("%s: %v", e, err)
		}
	}
}

// A hard link to a login deep in a shared folder is the login, on every
// system: Windows makes hard links without Developer Mode, and some of its
// file systems give a folder's entries no file id to compare.
func TestAHardLinkInAFolderIsTheLogin(t *testing.T) {
	root := t.TempDir()
	dir := account(t, root, "a")
	if err := os.MkdirAll(filepath.Join(dir, "skills", "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, login := range []string{".credentials.json", ".claude.json"} {
		link := filepath.Join(dir, "skills", "x", "SKILL.md")
		os.Remove(link)
		if err := os.Link(filepath.Join(dir, login), link); err != nil {
			t.Fatal(err)
		}
		if err := Leak(dir, filepath.Join(dir, "skills")); err == nil {
			t.Errorf("%s: no leak found", login)
		}
	}
}
