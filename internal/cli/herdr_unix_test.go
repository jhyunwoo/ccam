//go:build !windows

package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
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

// The default herdrRun gives the program its arguments, returns what it
// printed and not what it said on stderr, and does not wait for a child that
// holds the pipes after the program exits.
func TestHerdrRunWaitsOnlyForTheProgram(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "herdr")
	script := "#!/bin/sh\necho \"$1 $2\"\necho noise >&2\nsleep 2 &\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	out, _ := herdrRun(context.Background(), bin, "pane", "report-metadata")
	if string(out) != "pane report-metadata\n" {
		t.Errorf("stdout %q", out)
	}
	if d := time.Since(start); d > time.Second {
		t.Errorf("waited %v for a child that holds the pipes", d)
	}
}
