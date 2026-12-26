package fsutil

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestBrewLink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no Homebrew on Windows")
	}
	prefix := t.TempDir()
	old, now := filepath.Join(prefix, "Cellar/ccam/1.0.0/bin/ccam"), filepath.Join(prefix, "Cellar/ccam/1.1.0/bin/ccam")
	if got := BrewLink(old); got != old {
		t.Errorf("without the opt link: %s", got)
	}
	os.MkdirAll(filepath.Dir(now), 0o755)
	os.MkdirAll(filepath.Join(prefix, "opt"), 0o755)
	os.WriteFile(now, nil, 0o755)
	if err := os.Symlink("../Cellar/ccam/1.1.0", filepath.Join(prefix, "opt/ccam")); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(prefix, "opt/ccam/bin/ccam")
	// 1.0.0 is gone after the upgrade; a session started with it goes on.
	for _, path := range []string{old, now} {
		if got := BrewLink(path); got != want {
			t.Errorf("%s: %s", path, got)
		}
	}
	for _, path := range []string{"/home/me/.local/bin/ccam", prefix + "/Cellar/ccam"} {
		if got := BrewLink(path); got != path {
			t.Errorf("%s: %s", path, got)
		}
	}
}
