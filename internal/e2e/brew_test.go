package e2e

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// A shortcut made by a ccam from Homebrew goes on working after `brew
// upgrade` deletes the version that made it.
func TestShortcutSurvivesBrewUpgrade(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no Homebrew on Windows")
	}
	h := newHarness(t)
	prefix := filepath.Join(h.home, "brew") // run takes programs relative to h.home/bin
	bin, err := os.ReadFile(ccamBin)
	if err != nil {
		t.Fatal(err)
	}
	install := func(version string) {
		dir := filepath.Join(prefix, "Cellar", "ccam", version, "bin")
		os.MkdirAll(dir, 0o755)
		if err := os.WriteFile(filepath.Join(dir, "ccam"), bin, 0o755); err != nil {
			t.Fatal(err)
		}
		os.MkdirAll(filepath.Join(prefix, "opt"), 0o755)
		link := filepath.Join(prefix, "opt", "ccam")
		os.Remove(link)
		if err := os.Symlink(filepath.Join("..", "Cellar", "ccam", version), link); err != nil {
			t.Fatal(err)
		}
	}
	install("1.0.0")
	if r := h.run("", nil, "../brew/Cellar/ccam/1.0.0/bin/ccam", "add", "work", "--no-login", "--shortcut", "ccwork"); r.code != 0 {
		t.Fatalf("add: %+v", r)
	}
	install("1.1.0")
	os.RemoveAll(filepath.Join(prefix, "Cellar", "ccam", "1.0.0"))
	if r := h.run("", nil, "ccwork", "--version"); r.code != 0 {
		target, _ := os.Readlink(filepath.Join(h.home, "bin", "ccwork"))
		t.Fatalf("the shortcut to %s after the upgrade: %+v", target, r)
	}
	if r := h.run("", nil, "../brew/opt/ccam/bin/ccam", "--dry-run", "uninstall"); r.code != 0 || !strings.Contains(r.stdout, "stays: a package installed it (brew uninstall ccam)") {
		t.Fatalf("uninstall: %+v", r)
	}
}
