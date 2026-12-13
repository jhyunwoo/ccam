//go:build !windows

package cli

import (
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// TestHelperClaudeStart is the process the tests below start. As mid it
// starts probe, which asks for the arguments of its parent.
func TestHelperClaudeStart(t *testing.T) {
	switch os.Getenv("CCAM_TEST_CLAUDE_START") {
	case "mid":
		cmd := exec.Command(os.Args[0], "-test.run=^TestHelperClaudeStart$")
		cmd.Env = append(os.Environ(), "CCAM_TEST_CLAUDE_START=probe")
		cmd.Stdout = os.Stdout
		if err := cmd.Run(); err != nil {
			t.Fatal(err)
		}
	case "probe":
		args, ok := claudeStartArgs(os.Getppid())
		found := "ok=0"
		if ok {
			found = "ok=1"
		}
		os.Stdout.WriteString("args:" + strings.Join(append([]string{found}, args...), "\x00") + "\n")
	}
}

// probeArgs runs cmd, whose child is the probe, and reads what the probe
// found for the arguments of cmd.
func probeArgs(t *testing.T, cmd *exec.Cmd) ([]string, bool) {
	t.Helper()
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	for _, line := range strings.Split(string(out), "\n") {
		if rest, ok := strings.CutPrefix(line, "args:"); ok {
			fields := strings.Split(rest, "\x00")
			return fields[1:], fields[0] == "ok=1"
		}
	}
	t.Fatalf("no answer in %q", out)
	return nil, false
}

// A Claude Code that started itself again leaves the arguments the person
// gave with its parent, the same program; any other parent is not asked.
func TestClaudeStartArgs(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("start arguments are not readable on " + runtime.GOOS)
	}
	helper := "-test.run=^TestHelperClaudeStart$"

	// mid is the same program as this process, which started it.
	mid := exec.Command(os.Args[0], helper)
	mid.Env = append(os.Environ(), "CCAM_TEST_CLAUDE_START=mid")
	if got, ok := probeArgs(t, mid); !ok || !slices.Equal(got, os.Args) {
		t.Errorf("self-relaunch: got %q %v, want this process's %q", got, ok, os.Args)
	}

	// sh is another program than this process, so its own arguments count.
	sh := exec.Command("sh", "-c", `"$0" `+helper+`; true`, os.Args[0])
	sh.Env = append(os.Environ(), "CCAM_TEST_CLAUDE_START=probe")
	if got, ok := probeArgs(t, sh); !ok || !slices.Equal(got, sh.Args) {
		t.Errorf("plain: got %q %v, want %q", got, ok, sh.Args)
	}

	// A process that is no ancestor of this one is not read.
	sleep := exec.Command("sleep", "5")
	if err := sleep.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sleep.Process.Kill(); _ = sleep.Wait() }()
	if _, ok := claudeStartArgs(sleep.Process.Pid); ok {
		t.Error("a child is read")
	}
	if _, ok := claudeStartArgs(os.Getpid()); ok {
		t.Error("this process is read")
	}
}
