//go:build !windows

package cli

import (
	"os"
	"syscall"
	"testing"
	"time"
)

// A signal that would end ccam ends the dashboard instead, and one that comes
// while ccam waits for a renewal afterwards is kept until it is done: ccam
// itself renews a login file, and dying before the answer is saved loses it.
func TestHoldSignals(t *testing.T) {
	raise := func(s syscall.Signal) {
		t.Helper()
		if err := syscall.Kill(os.Getpid(), s); err != nil {
			t.Fatal(err)
		}
	}
	quit := make(chan struct{}, 1)
	release := holdSignals(func() { quit <- struct{}{} })
	raise(syscall.SIGHUP) // the terminal window is closed
	select {
	case <-quit:
	case <-time.After(5 * time.Second):
		t.Fatal("the dashboard goes on after SIGHUP")
	}
	raise(syscall.SIGINT) // Ctrl+C during the wait: ccam still lives
	time.Sleep(50 * time.Millisecond)
	if s := release(); s != syscall.SIGHUP {
		t.Fatalf("release = %v, want the first signal", s)
	}

	if s := holdSignals(func() { t.Error("quit without a signal") })(); s != nil {
		t.Fatalf("release = %v without a signal", s)
	}
}
