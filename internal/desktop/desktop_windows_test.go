package desktop

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// No test may start the Claude Desktop installed here.
func TestMain(m *testing.M) {
	spawn = func(_ []string, path string, _ ...string) error { panic("a test started " + path) }
	os.Exit(m.Run())
}

// A running copy holds its lock file as the browser engine does: open for
// writing, shared for reading only, deleted when it lets go.
func TestRunningTellsACopyByItsLockFile(t *testing.T) {
	dir := t.TempDir()
	if open, err := running([]string{dir, filepath.Join(dir, "missing")}); err != nil || len(open) != 0 {
		t.Fatalf("no lock file: %v %v", open, err)
	}
	path := filepath.Join(dir, lockFile)
	p, _ := windows.UTF16PtrFromString(path)
	h, err := windows.CreateFile(p, windows.GENERIC_WRITE, windows.FILE_SHARE_READ, nil, windows.CREATE_ALWAYS,
		windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_DELETE_ON_CLOSE, 0)
	if err != nil {
		t.Fatal(err)
	}
	open, err := running([]string{dir})
	if _, ok := open[dir]; err != nil || !ok {
		windows.CloseHandle(h)
		t.Fatalf("held lock file: %v %v", open, err)
	}
	windows.CloseHandle(h)
	if open, err := running([]string{dir}); err != nil || len(open) != 0 {
		t.Fatalf("after the copy ended: %v %v", open, err)
	}
	// One left behind, held by nobody, is no copy; it is not written to.
	os.WriteFile(path, []byte("x"), 0o600)
	if open, err := running([]string{dir}); err != nil || len(open) != 0 {
		t.Fatalf("lock file nobody holds: %v %v", open, err)
	}
	if data, _ := os.ReadFile(path); string(data) != "x" {
		t.Fatalf("the lock file was changed: %q", data)
	}
}

// The login session's variables hold none that only this process has.
func TestLoginEnvLeavesOutTheSessionVariables(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", `C:\x\profiles\work`)
	t.Setenv("CCAM_PROFILE", "work")
	t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", "secret")
	env, err := loginEnv()
	if err != nil {
		t.Fatal(err)
	}
	local := false
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		switch strings.ToUpper(name) {
		case "CLAUDE_CONFIG_DIR", "CCAM_PROFILE", "CLAUDE_CODE_OAUTH_TOKEN":
			t.Errorf("the login environment has %s", name)
		case "LOCALAPPDATA":
			local = true
		}
	}
	if !local {
		t.Fatalf("no LOCALAPPDATA in %d variables", len(env))
	}
}

func TestStartRunsThePerUserLauncher(t *testing.T) {
	local := t.TempDir()
	launcher := filepath.Join(local, "AnthropicClaude", "claude.exe")
	origEnv, origSpawn := loginEnv, spawn
	t.Cleanup(func() { loginEnv, spawn = origEnv, origSpawn })
	env := []string{"LocalAppData=" + local, "Path=C:\\Windows"}
	loginEnv = func() ([]string, error) { return env, nil }
	var got []string
	spawn = func(e []string, path string, args ...string) error {
		got = append(append([]string{path}, args...), e...)
		return nil
	}
	dir := filepath.Join(t.TempDir(), "desktop", "work")
	if err := start(dir); err == nil || !strings.Contains(err.Error(), launcher) || got != nil {
		t.Fatalf("without a launcher: %v, ran %q", err, got)
	}
	os.MkdirAll(filepath.Dir(launcher), 0o700)
	os.WriteFile(launcher, nil, 0o700)
	if err := start(dir); err != nil {
		t.Fatal(err)
	}
	if want := append([]string{launcher, "--user-data-dir=" + dir}, env...); !slices.Equal(got, want) {
		t.Fatalf("ran %q, want %q", got, want)
	}
	loginEnv = func() ([]string, error) { return nil, errors.New("no token") }
	got = nil
	if err := start(dir); err == nil || got != nil {
		t.Fatalf("without the variables: %v, ran %q", err, got)
	}
}
