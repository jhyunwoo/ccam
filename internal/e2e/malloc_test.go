package e2e

import (
	"runtime"
	"strings"
	"testing"
	"time"
)

// With MallocStackLogging in the environment, whatever its value, macOS writes
// a line to the terminal for each process ccam starts, which landed all over
// the dashboard. ccam doctor starts one (security) per account.
func TestMallocStackLoggingDoesNotWriteOverCcam(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS's malloc")
	}
	h := newHarness(t)
	h.ok("ccam", "add", "work", "--no-login")
	term := h.startTerminal(h.home, "MallocStackLogging=0 MallocStackLoggingNoCompact=0 exec "+ccamBin+" doctor")
	_, _ = term.wait(30 * time.Second) // doctor's exit code is about the account
	out := term.out.String()
	if !strings.Contains(out, "work") {
		t.Fatalf("ccam doctor did not run:\n%s", out)
	}
	if strings.Contains(out, "turn off malloc stack logging") {
		t.Fatalf("malloc wrote over ccam's output:\n%s", out)
	}
}
