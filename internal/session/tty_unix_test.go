//go:build linux || darwin

package session

import (
	"os"
	"os/exec"
	"syscall"
	"testing"

	"github.com/charmbracelet/x/xpty"
)

// startSleep starts `sleep 5` with c's SysProcAttr and stdin as given, and
// kills and reaps it when the test ends.
func startSleep(t *testing.T, stdin *os.File, attr *syscall.SysProcAttr) int {
	t.Helper()
	c := exec.Command("sleep", "5")
	c.Stdin = stdin
	c.SysProcAttr = attr
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		c.Process.Kill()
		c.Wait()
	})
	return c.Process.Pid
}

// A process started with a pty as its controlling terminal (as
// internal/signin does) reports that pty's slave device.
func TestTTYOfPTYChild(t *testing.T) {
	pt, err := xpty.NewUnixPty(80, 24)
	if err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { pt.Close() })
	slave := pt.Slave()
	pid := startSleep(t, slave, &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0})

	path, ok := TTY(pid)
	if !ok {
		t.Fatalf("no terminal for %d, whose controlling terminal is %s", pid, slave.Name())
	}
	got, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	want, err := slave.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(got, want) {
		t.Fatalf("TTY(%d) = %s, want %s", pid, path, slave.Name())
	}
}

// A session leader with no terminal has none to report.
func TestTTYNoneWithoutTerminal(t *testing.T) {
	devnull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer devnull.Close()
	pid := startSleep(t, devnull, &syscall.SysProcAttr{Setsid: true})

	if path, ok := TTY(pid); ok {
		t.Fatalf("TTY(%d) = %s, want none", pid, path)
	}
}

func TestTTYBadPID(t *testing.T) {
	for _, pid := range []int{0, -1} {
		if path, ok := TTY(pid); ok {
			t.Errorf("TTY(%d) = %s, want none", pid, path)
		}
	}
}
