package session

import (
	"os"
	"os/exec"
	"runtime"
	"slices"
	"testing"
	"time"
)

func argsSupported() bool { return runtime.GOOS == "darwin" || runtime.GOOS == "linux" }

// parentSupported is where Parent knows the process that started another
// (parent_*.go); elsewhere it is a stub and IsAncestor is always false.
func parentSupported() bool { return argsSupported() || runtime.GOOS == "windows" }

func TestHelperSleep(t *testing.T) {
	if os.Getenv("CCAM_TEST_HELPER_SLEEP") != "1" {
		return
	}
	time.Sleep(10 * time.Second)
}

func TestArgsOfSelf(t *testing.T) {
	got, ok := Args(os.Getpid())
	if !argsSupported() {
		if ok {
			t.Fatalf("Args ok on %s", runtime.GOOS)
		}
		return
	}
	if !ok || !slices.Equal(got, os.Args) {
		t.Fatalf("Args(self) = %q, %v; want %q", got, ok, os.Args)
	}
}

func TestArgsOfChildWithSpacesAndEmpty(t *testing.T) {
	if !argsSupported() {
		t.Skip("Args is not readable on " + runtime.GOOS)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestHelperSleep$", "a b", "", "x")
	cmd.Env = append(os.Environ(), "CCAM_TEST_HELPER_SLEEP=1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	want := []string{"a b", "", "x"}
	var got []string
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		args, ok := Args(cmd.Process.Pid)
		if ok && len(args) >= 3 {
			got = args[len(args)-3:]
			if slices.Equal(got, want) {
				return
			}
		}
	}
	t.Fatalf("trailing args = %q, want %q", got, want)
}

func TestArgsOfBadPid(t *testing.T) {
	for _, pid := range []int{0, -1} {
		if _, ok := Args(pid); ok {
			t.Fatalf("Args(%d) ok", pid)
		}
	}
}

func TestIsAncestor(t *testing.T) {
	if got := IsAncestor(os.Getppid()); got != parentSupported() {
		t.Fatalf("IsAncestor(parent) = %v on %s, want %v", got, runtime.GOOS, parentSupported())
	}
	if IsAncestor(os.Getpid()) {
		t.Fatal("self is an ancestor")
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestHelperSleep$")
	cmd.Env = append(os.Environ(), "CCAM_TEST_HELPER_SLEEP=1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	if IsAncestor(cmd.Process.Pid) {
		t.Fatal("child is an ancestor")
	}
}
