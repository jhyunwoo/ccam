package desktop

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
)

// QuitHint is what a refusal adds after asking to quit a window.
const QuitHint = " (on Windows closing a window does not quit the app: choose File, then Exit, in that window)"

const notOnFolderHint = ". If your normal Claude Desktop window came forward instead, this version of the app did not use the folder ccam gave it"

// lockFile is the file a running copy holds open in its data folder.
const lockFile = "lockfile"

// launcherHint is the launcher of the per-user install, as a person reads it.
const launcherHint = `%LOCALAPPDATA%\AnthropicClaude\claude.exe`

// loginEnv and spawn are replaced in tests.
var (
	// loginEnv is the environment of a new login session of this user: the
	// machine's and the user's variables, and none that only this process
	// holds (CLAUDE_CONFIG_DIR, CCAM_*, a token). A started program
	// inherits the caller's otherwise, through the launcher too.
	loginEnv = func() ([]string, error) {
		var token windows.Token
		if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_QUERY|windows.TOKEN_DUPLICATE, &token); err != nil {
			return nil, err
		}
		defer token.Close()
		return token.Environ(false)
	}
	// spawn starts a program that outlives ccam and shares nothing with
	// its console.
	spawn = func(env []string, path string, args ...string) error {
		c := exec.Command(path, args...)
		c.Env = env
		c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP}
		if err := c.Start(); err != nil {
			return err
		}
		return c.Process.Release()
	}
)

func platform() System {
	// The app allows one copy per folder: started on a folder that has a
	// running copy, it hands over to that copy, which shows its window.
	return System{Supported: true, Running: running, Start: start, Show: func(dir string, _ int) error { return start(dir) }}
}

// running tells a copy by the lock file it holds, not by the process list:
// the processes of one copy write the folder in several ways on their
// command lines.
func running(dirs []string) (map[string]int, error) {
	open := map[string]int{}
	for _, dir := range dirs {
		held, err := lockHeld(filepath.Join(dir, lockFile))
		if err != nil {
			return nil, fmt.Errorf("could not check the lock file Claude Desktop keeps in %s (%v)", dir, err)
		}
		if held {
			open[dir] = 0
		}
	}
	return open, nil
}

// lockHeld reports whether a running copy holds the lock file at path. A
// copy lets nobody else write to it, so opening it for writing fails with
// a sharing violation. No file, or one that opens, means no copy: the file
// goes with its holder. Nothing is written. Any other failure says nothing
// either way.
func lockHeld(path string) (bool, error) {
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	switch {
	case err == nil:
		f.Close()
		return false, nil
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	case errors.Is(err, windows.ERROR_SHARING_VIOLATION):
		return true, nil
	}
	return false, err
}

// start runs the launcher of the per-user install, which starts the current
// version of the app with its own arguments and environment.
func start(dir string) error {
	env, err := loginEnv()
	if err != nil {
		return fmt.Errorf("could not read the variables to start Claude Desktop with: %w", err)
	}
	launcher := launcherHint
	for _, kv := range env {
		if k, v, _ := strings.Cut(kv, "="); strings.EqualFold(k, "LOCALAPPDATA") && v != "" {
			launcher = filepath.Join(v, "AnthropicClaude", "claude.exe")
		}
	}
	if info, err := os.Stat(launcher); err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("could not start Claude Desktop: no launcher at %s; is the app installed? %s (ccam desktop works with the app installed per user, not with its MSIX package)", launcher, DownloadURL)
	}
	if err := spawn(env, launcher, "--user-data-dir="+dir); err != nil {
		return fmt.Errorf("could not start Claude Desktop: %w", err)
	}
	return nil
}
