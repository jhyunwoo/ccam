package desktop

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// fakeHost is a computer whose app runs on the folders in open. A start
// puts the folder there and, with files, writes what the app would.
type fakeHost struct {
	open    map[string]int
	lookErr error
	started []string
	shown   []int
	files   bool
	hidden  bool // a started copy does not show up
}

func useFake(t *testing.T) *fakeHost {
	t.Helper()
	f := &fakeHost{open: map[string]int{}, files: true}
	orig, st, ft, p := Host, startTimeout, filesTimeout, poll
	startTimeout, filesTimeout, poll = 50*time.Millisecond, 50*time.Millisecond, time.Millisecond
	t.Cleanup(func() { Host, startTimeout, filesTimeout, poll = orig, st, ft, p })
	Host = System{
		Supported: true,
		Running: func(dirs []string) (map[string]int, error) {
			if f.lookErr != nil {
				return nil, f.lookErr
			}
			out := map[string]int{}
			for _, d := range dirs {
				if pid, ok := f.open[d]; ok {
					out[d] = pid
				}
			}
			return out, nil
		},
		Start: func(dir string) error {
			f.started = append(f.started, dir)
			if !f.hidden {
				f.open[dir] = 4242
			}
			if f.files {
				return os.WriteFile(filepath.Join(dir, "Preferences"), []byte("{}"), 0o600)
			}
			return nil
		},
		Show: func(_ string, pid int) error {
			f.shown = append(f.shown, pid)
			return nil
		},
	}
	return f
}

func TestOpenStartsOnceThenBringsForward(t *testing.T) {
	f := useFake(t)
	dir := Dir(t.TempDir(), "work")
	res, err := Open(dir)
	if err != nil || !res.Started || !res.FirstUse || res.Unused {
		t.Fatalf("first open: %+v %v", res, err)
	}
	if runtime.GOOS != "windows" {
		for _, d := range []string{dir, filepath.Dir(dir)} {
			if info, err := os.Stat(d); err != nil || info.Mode().Perm() != 0o700 {
				t.Fatalf("%s: %v %v, want 0700", d, info.Mode(), err)
			}
		}
	}
	res, err = Open(dir)
	if err != nil || res.Started {
		t.Fatalf("second open: %+v %v", res, err)
	}
	if len(f.started) != 1 || len(f.shown) != 1 || f.shown[0] != 4242 {
		t.Fatalf("started %v, shown %v: want one start, then the running copy brought forward", f.started, f.shown)
	}
	// A window that was used before is no first use.
	delete(f.open, dir)
	if res, err = Open(dir); err != nil || !res.Started || res.FirstUse {
		t.Fatalf("open of a used folder: %+v %v", res, err)
	}
}

// Without knowing whether a copy runs on the folder nothing is started: a
// second copy on one folder is what Open exists to prevent.
func TestOpenStartsNothingWhenItCannotTell(t *testing.T) {
	f := useFake(t)
	f.lookErr = errors.New("could not read the process list (exit status 1)")
	dir := Dir(t.TempDir(), "work")
	if _, err := Open(dir); err == nil || !errors.Is(err, f.lookErr) {
		t.Fatalf("want the look's error, got %v", err)
	}
	if len(f.started) != 0 {
		t.Fatalf("started %v", f.started)
	}
	if _, err := os.Stat(dir); err == nil {
		t.Fatal("the folder was made")
	}
}

func TestOpenReportsAFolderTheAppLeftEmpty(t *testing.T) {
	f := useFake(t)
	f.files = false
	res, err := Open(Dir(t.TempDir(), "work"))
	if err != nil || !res.Started || !res.Unused {
		t.Fatalf("%+v %v", res, err)
	}
}

func TestOpenReportsACopyThatDidNotShowUp(t *testing.T) {
	f := useFake(t)
	f.hidden = true
	if _, err := Open(Dir(t.TempDir(), "work")); err == nil {
		t.Fatal("no error for a copy that never showed up")
	}
}

func TestOpenWhereUnsupported(t *testing.T) {
	useFake(t)
	Host = System{}
	dir := Dir(t.TempDir(), "work")
	if _, err := Open(dir); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("got %v", err)
	}
	os.MkdirAll(dir, 0o700)
	if open, err := Running(dir); open != nil || err != nil {
		t.Fatalf("Running where unsupported: %v %v", open, err)
	}
}

// Folders that do not exist cannot have a window: the computer is not
// looked at for them, so commands on accounts without a window cost nothing.
func TestRunningAsksOnlyAboutFoldersThatExist(t *testing.T) {
	f := useFake(t)
	f.lookErr = errors.New("looked")
	data := t.TempDir()
	if open, err := Running(Dir(data, "work"), Dir(data, "side")); err != nil || len(open) != 0 {
		t.Fatalf("no folder: %v %v", open, err)
	}
	os.MkdirAll(Dir(data, "side"), 0o700)
	if _, err := Running(Dir(data, "work"), Dir(data, "side")); !errors.Is(err, f.lookErr) {
		t.Fatalf("a folder: %v", err)
	}
	f.lookErr = nil
	f.open[Dir(data, "side")] = 7
	open, err := Running(Dir(data, "work"), Dir(data, "side"))
	if err != nil || len(open) != 1 || open[Dir(data, "side")] != 7 {
		t.Fatalf("%v %v", open, err)
	}
}

func TestUsedAndSize(t *testing.T) {
	dir := Dir(t.TempDir(), "work")
	if Used(dir) || Size(dir) != 0 {
		t.Fatal("a missing folder counts as used")
	}
	os.MkdirAll(filepath.Join(dir, "Cache"), 0o700)
	os.WriteFile(filepath.Join(dir, "config.json"), make([]byte, 100), 0o600)
	os.WriteFile(filepath.Join(dir, "Cache", "data"), make([]byte, 1000), 0o600)
	if !Used(dir) || Size(dir) != 1100 {
		t.Fatalf("used %v, size %d", Used(dir), Size(dir))
	}
}

func TestDirIsOutsideTheAccountFolders(t *testing.T) {
	data := filepath.Join("x", "data")
	if got, want := Dir(data, "work"), filepath.Join(data, "desktop", "work"); got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}
