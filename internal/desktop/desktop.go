// Package desktop gives each account a Claude Desktop window of its own: a
// copy of the app started on a data folder only that account uses
// (--user-data-dir, a switch of the browser engine the app is built on).
// The app keeps its sign-in in its data folder, so each window stays signed
// in separately. ccam never reads or writes a sign-in, and never touches
// the folder the app normally uses.
package desktop

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// DownloadURL is where the app comes from.
const DownloadURL = "https://claude.ai/download"

// ErrUnsupported is the answer where the app cannot be given a window per
// account (Linux).
var ErrUnsupported = errors.New("ccam desktop works on macOS and Windows only")

// System is how this package sees and starts the app on one computer.
type System struct {
	// Supported is false where ccam desktop does not work.
	Supported bool
	// Running reports which of dirs a copy of the app runs on, each with
	// the process id of the copy (0 where a copy is not known by one). An
	// error means it cannot be told, which is not "none".
	Running func(dirs []string) (map[string]int, error)
	// Start starts a copy of the app on dir and returns at once.
	Start func(dir string) error
	// Show brings the window of the copy running on dir forward.
	Show func(dir string, pid int) error
}

// Host is this computer. Tests replace it.
var Host = platform()

// How long a started copy gets to show up, and to write its first files.
var (
	startTimeout = 20 * time.Second
	filesTimeout = 10 * time.Second
	poll         = 250 * time.Millisecond
)

// Root is the folder that holds one data folder per account. It is in
// ccam's data folder and outside every account's CLAUDE_CONFIG_DIR.
func Root(data string) string { return filepath.Join(data, "desktop") }

// Dir is the data folder of an account's window, named after the account.
func Dir(data, account string) string { return filepath.Join(Root(data), account) }

// LongPath reports whether dir leaves little room for a Unix socket the
// app may make in it: a socket's path holds 104 bytes on macOS.
func LongPath(dir string) bool { return runtime.GOOS != "windows" && len(dir) > 80 }

// Used reports whether a window ever ran on dir.
func Used(dir string) bool {
	entries, err := os.ReadDir(dir)
	return err == nil && len(entries) > 0
}

// Size is the bytes of the files under dir; links are not followed.
func Size(dir string) int64 {
	var total int64
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}

// Running reports which of dirs a window runs on, as System.Running does.
// Folders that do not exist are not asked about, so the computer is not
// looked at when there is none.
func Running(dirs ...string) (map[string]int, error) {
	var have []string
	for _, dir := range dirs {
		if _, err := os.Lstat(dir); err == nil {
			have = append(have, dir)
		}
	}
	if len(have) == 0 || !Host.Supported {
		return nil, nil
	}
	return Host.Running(have)
}

// Result is what Open did.
type Result struct {
	Started  bool // false: the window was open and was brought forward
	FirstUse bool // the folder was empty: nobody has signed in there
	Unused   bool // the app started and left the folder empty: it did not take the switch
}

// Open opens the window that runs on dir, or brings it forward when it is
// open. It starts nothing when it cannot tell whether a copy runs on dir:
// the app itself does not stop a second copy on one folder (macOS).
func Open(dir string) (Result, error) {
	if !Host.Supported {
		return Result{}, ErrUnsupported
	}
	open, err := Host.Running([]string{dir})
	if err != nil {
		return Result{}, fmt.Errorf("%w, so ccam cannot tell whether this window is already open; nothing was started", err)
	}
	if pid, ok := open[dir]; ok {
		if err := Host.Show(dir, pid); err != nil {
			return Result{}, fmt.Errorf("the window is open, but could not be brought forward: %w", err)
		}
		return Result{}, nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return Result{}, err
	}
	res := Result{Started: true, FirstUse: !Used(dir)}
	if err := Host.Start(dir); err != nil {
		return Result{}, err
	}
	if !wait(startTimeout, func() bool {
		open, _ := Host.Running([]string{dir})
		_, ok := open[dir]
		return ok
	}) {
		return Result{}, fmt.Errorf("started Claude Desktop, but it did not show up within %.0f seconds; check whether a window opened before running this again%s", startTimeout.Seconds(), notOnFolderHint)
	}
	res.Unused = res.FirstUse && !wait(filesTimeout, func() bool { return Used(dir) })
	return res, nil
}

// wait polls check until it is true or timeout has passed, and returns its
// last answer.
func wait(timeout time.Duration, check func() bool) bool {
	deadline := time.Now().Add(timeout)
	for {
		if check() {
			return true
		}
		if !time.Now().Before(deadline) {
			return false
		}
		time.Sleep(poll)
	}
}
