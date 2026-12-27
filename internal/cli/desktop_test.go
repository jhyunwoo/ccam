package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jhyunwoo/ccam/internal/desktop"
)

// fakeApp stands in for the Claude Desktop of this computer: its windows
// run on the folders in open, and a start writes what the app would.
type fakeApp struct {
	open    map[string]int
	lookErr error
	started []string
	shown   []string
}

func fakeDesktop(t *testing.T) *fakeApp {
	t.Helper()
	app := &fakeApp{open: map[string]int{}}
	orig := desktop.Host
	t.Cleanup(func() { desktop.Host = orig })
	desktop.Host = desktop.System{
		Supported: true,
		Running: func(dirs []string) (map[string]int, error) {
			if app.lookErr != nil {
				return nil, app.lookErr
			}
			out := map[string]int{}
			for _, d := range dirs {
				if pid, ok := app.open[d]; ok {
					out[d] = pid
				}
			}
			return out, nil
		},
		Start: func(dir string) error {
			app.started = append(app.started, dir)
			app.open[dir] = 4242
			return os.WriteFile(filepath.Join(dir, "config.json"), make([]byte, 2_000_000), 0o600)
		},
		Show: func(dir string, _ int) error {
			app.shown = append(app.shown, dir)
			return nil
		},
	}
	return app
}

// usedDesktop makes the folder of a window that ran before and is closed.
func usedDesktop(t *testing.T, c *testCLI, name string) string {
	t.Helper()
	dir := desktop.Dir(c.p.Data, name)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestDesktopOpensListsAndDeletes(t *testing.T) {
	c := newTestCLI(t, nil)
	app := fakeDesktop(t)
	dir := desktop.Dir(c.p.Data, "work")
	if rel, err := filepath.Rel(c.p.ProfileDir("work"), dir); err != nil || !strings.HasPrefix(rel, "..") {
		t.Fatalf("the window's folder %s is inside the account's folder", dir)
	}

	out := c.ok("desktop")
	if strings.Count(out, "never opened") != 3 || len(app.started) != 0 {
		t.Fatalf("list before any window:\n%s", out)
	}
	out = c.ok("desktop", "work")
	if !strings.Contains(out, "Opened a Claude Desktop window for work") || !strings.Contains(out, "Sign in there") {
		t.Fatalf("first open:\n%s", out)
	}
	if len(app.started) != 1 || app.started[0] != dir {
		t.Fatalf("started %v, want %s", app.started, dir)
	}
	// By number, while it is open: brought forward, not started again.
	out = c.ok("desktop", "2")
	if !strings.Contains(out, "window of work is already open") || len(app.started) != 1 || len(app.shown) != 1 {
		t.Fatalf("second open: started %v, shown %v\n%s", app.started, app.shown, out)
	}
	out = c.ok("desktop")
	if !strings.Contains(out, "open") || !strings.Contains(out, "2 MB") || strings.Count(out, "never opened") != 2 {
		t.Fatalf("list with an open window:\n%s", out)
	}
	if _, errOut, code := c.run("y\n", "desktop", "work", "--delete"); code == 0 || !strings.Contains(errOut, "window of work is open") {
		t.Fatalf("delete with the window open: %d %s", code, errOut)
	}

	delete(app.open, dir)
	if out = c.ok("desktop"); !strings.Contains(out, "closed") {
		t.Fatalf("list with a closed window:\n%s", out)
	}
	if out = c.ok("desktop", "work"); !strings.Contains(out, "Opened the Claude Desktop window of work") || strings.Contains(out, "Sign in") {
		t.Fatalf("open of a used window:\n%s", out)
	}
	delete(app.open, dir)
	out, _, _ = c.run("n\n", "desktop", "work", "--delete")
	if !strings.Contains(out, "Delete the Claude Desktop folder of work") || !strings.Contains(out, "Cancelled") || !fileThere(dir) {
		t.Fatalf("delete answered no:\n%s", out)
	}
	if out, errOut, code := c.run("y\n", "desktop", "work", "--delete"); code != 0 || fileThere(dir) {
		t.Fatalf("delete: %d %s %s", code, out, errOut)
	}
	if out = c.ok("desktop", "side", "--delete"); !strings.Contains(out, "side has no Claude Desktop folder") {
		t.Fatalf("delete of nothing:\n%s", out)
	}
	if _, errOut, code := c.run("", "desktop", "--delete"); code == 0 || !strings.Contains(errOut, "--delete needs an account") {
		t.Fatalf("--delete alone: %d %s", code, errOut)
	}
	if _, errOut, code := c.run("", "--dry-run", "desktop", "side"); code == 0 || !strings.Contains(errOut, "--dry-run is not supported") || len(app.started) != 2 {
		t.Fatalf("dry run: %d %s, started %v", code, errOut, app.started)
	}
}

// When it cannot be told whether a window is open, nothing is started,
// deleted, moved or removed.
func TestDesktopDoesNothingWhenItCannotTell(t *testing.T) {
	c := newTestCLI(t, nil)
	app := fakeDesktop(t)
	app.lookErr = errors.New("could not read the process list (exit status 1)")
	if _, errOut, code := c.run("", "desktop", "side"); code == 0 || !strings.Contains(errOut, "cannot tell") || len(app.started) != 0 {
		t.Fatalf("open: %d %s, started %v", code, errOut, app.started)
	}
	if fileThere(desktop.Dir(c.p.Data, "side")) {
		t.Fatal("a folder was made")
	}
	dir := usedDesktop(t, c, "work")
	for _, args := range [][]string{
		{"desktop", "work", "--delete"},
		{"remove", "work", "--yes"},
		{"rename", "work", "job"},
		{"uninstall", "--yes"},
	} {
		_, errOut, code := c.run("y\n", args...)
		if code == 0 || !strings.Contains(errOut, "cannot tell whether a Claude Desktop window is open") {
			t.Errorf("%v: %d %s", args, code, errOut)
		}
		if _, ok := c.cfg().Find("work"); !ok || !fileThere(filepath.Join(dir, "config.json")) || !fileThere(c.p.ProfileDir("work")) {
			t.Fatalf("%v changed something", args)
		}
	}
	// The list still works, and says what it could not see.
	out, errOut, code := c.run("", "desktop")
	if code != 0 || !strings.Contains(out, "unknown") || !strings.Contains(errOut, "open windows are not marked") {
		t.Fatalf("list: %d %s %s", code, out, errOut)
	}
}

func TestRemoveTakesTheDesktopFolderToTheTrash(t *testing.T) {
	c := newTestCLI(t, nil)
	app := fakeDesktop(t)
	dir := usedDesktop(t, c, "work")
	app.open[dir] = 7
	if _, errOut, code := c.run("y\n", "remove", "work"); code == 0 || !strings.Contains(errOut, "Claude Desktop window of work is open") {
		t.Fatalf("remove with the window open: %d %s", code, errOut)
	}
	if !fileThere(dir) || !fileThere(c.p.ProfileDir("work")) {
		t.Fatal("something was removed")
	}
	delete(app.open, dir)
	out, errOut, code := c.run("y\n", "remove", "work")
	if code != 0 {
		t.Fatalf("%d %s", code, errOut)
	}
	// Said before the answer, and again with where it went.
	asked, done, _ := strings.Cut(out, "[y/N]")
	if !strings.Contains(asked, "Its Claude Desktop folder ("+dir) || !strings.Contains(done, "its Claude Desktop folder moved to ") {
		t.Fatalf("%s", out)
	}
	trashed, _ := filepath.Glob(filepath.Join(c.p.TrashDir(), "work-desktop-*", "config.json"))
	if len(trashed) != 1 || fileThere(dir) {
		t.Fatalf("trash: %v", trashed)
	}
	// An account without a window: the app is not looked at, nothing is said.
	app.lookErr = errors.New("looked")
	if out = c.ok("remove", "side", "--yes"); strings.Contains(out, "Claude Desktop") {
		t.Fatalf("%s", out)
	}
}

func TestRenameMovesTheDesktopFolder(t *testing.T) {
	c := newTestCLI(t, nil)
	app := fakeDesktop(t)
	orig := namedByFolder
	namedByFolder = func(string) string { return "" }
	t.Cleanup(func() { namedByFolder = orig })
	dir := usedDesktop(t, c, "work")
	app.open[dir] = 7
	if _, errOut, code := c.run("", "rename", "work", "job"); code == 0 || !strings.Contains(errOut, "Claude Desktop window of work is open") {
		t.Fatalf("rename with the window open: %d %s", code, errOut)
	}
	delete(app.open, dir)
	// A folder of no account under the new name is not replaced.
	stray := usedDesktop(t, c, "job")
	if _, errOut, code := c.run("", "rename", "work", "job"); code == 0 || !strings.Contains(errOut, "is in the way") {
		t.Fatalf("rename onto a folder: %d %s", code, errOut)
	}
	if _, ok := c.cfg().Find("work"); !ok || !fileThere(c.p.ProfileDir("work")) || fileThere(c.p.ProfileDir("job")) || !fileThere(dir) {
		t.Fatal("the refused rename changed something")
	}
	if out := c.ok("desktop"); !strings.Contains(out, "belong to no account: job") {
		t.Fatalf("%s", out)
	}
	os.RemoveAll(stray)
	c.ok("rename", "work", "job")
	if fileThere(dir) || !fileThere(filepath.Join(desktop.Dir(c.p.Data, "job"), "config.json")) {
		t.Fatal("the window's folder did not follow the name")
	}
	if c.ok("desktop", "job"); len(app.started) != 1 || app.started[0] != desktop.Dir(c.p.Data, "job") {
		t.Fatalf("started %v", app.started)
	}
}

func TestUninstallRefusesWithADesktopWindowOpen(t *testing.T) {
	c := newTestCLI(t, nil)
	app := fakeDesktop(t)
	usedDesktop(t, c, "work")
	stray := usedDesktop(t, c, "old") // of no account: deleted all the same
	out := c.ok("--dry-run", "uninstall")
	if !strings.Contains(out, "Claude Desktop folders (the windows' sign-ins and conversation lists): old, work") {
		t.Fatalf("%s", out)
	}
	app.open[stray] = 7
	if _, errOut, code := c.run("", "uninstall", "--yes"); code == 0 || !strings.Contains(errOut, "Claude Desktop window of old is open") {
		t.Fatalf("%d %s", code, errOut)
	}
	if !fileThere(c.p.ConfigFile()) || !fileThere(stray) {
		t.Fatal("something was removed")
	}
}

func TestDesktopWhereUnsupported(t *testing.T) {
	c := newTestCLI(t, nil)
	fakeDesktop(t)
	desktop.Host = desktop.System{}
	for _, args := range [][]string{{"desktop"}, {"desktop", "work"}, {"desktop", "work", "--delete"}} {
		if _, errOut, code := c.run("", args...); code == 0 || !strings.Contains(errOut, "macOS and Windows only") {
			t.Errorf("%v: %d %s", args, code, errOut)
		}
	}
	// A folder brought from another computer is no reason to refuse.
	usedDesktop(t, c, "work")
	c.ok("remove", "work", "--yes")
}
