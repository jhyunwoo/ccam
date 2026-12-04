//go:build !windows

package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// startSleepingAgent starts ccam agent task with a fake claude that stays 20
// seconds, waits until the list shows it running, and returns it with the
// pid of that claude. Both are killed when the test ends.
func startSleepingAgent(t *testing.T, h *harness) (*exec.Cmd, int) {
	t.Helper()
	cmd := exec.Command(ccamBin, "agent", "task")
	cmd.Env = append(append([]string{}, h.env...), "CCAM_PROFILE=c4", "FAKE_SLEEP=20", "FAKE_RECORD=interactive")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	worker := 0
	t.Cleanup(func() {
		cmd.Process.Kill()
		cmd.Wait()
		if worker > 0 {
			syscall.Kill(worker, syscall.SIGKILL)
		}
	})
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if worker == 0 {
			for _, name := range []string{"c1", "c2", "c3", "cj"} {
				if m, _ := filepath.Glob(filepath.Join(h.profileDir(name), "sessions", "*.json")); len(m) > 0 {
					worker, _ = strconv.Atoi(strings.TrimSuffix(filepath.Base(m[0]), ".json"))
				}
			}
		}
		// The list shows running as soon as the run holds its lock, before
		// the fake claude lists itself: keep polling until both are there.
		if list := agentListOf(t, h); len(list) == 1 && list[0]["state"] == "running" && worker > 0 {
			if list[0]["ended_at"] != "" {
				t.Fatalf("running entry: %v (worker %d)", list[0], worker)
			}
			return cmd, worker
		}
	}
	t.Fatal("the list never showed the agent running")
	return nil, 0
}

func TestAgentListShowsARunningAgent(t *testing.T) {
	h := seatsHarness(t)
	cmd, _ := startSleepingAgent(t, h)
	cmd.Process.Signal(syscall.SIGTERM)
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("ccam agent did not end")
	}
	list := agentListOf(t, h)
	if len(list) != 1 || list[0]["state"] != "stopped" || list[0]["ended_at"] == "" {
		t.Fatalf("after SIGTERM: %v", list)
	}
}

func TestAgentListShowsAKilledAgentStopped(t *testing.T) {
	h := seatsHarness(t)
	cmd, worker := startSleepingAgent(t, h)
	cmd.Process.Kill()
	cmd.Wait()
	if p, err := os.FindProcess(worker); err == nil {
		p.Kill()
	}
	list := agentListOf(t, h)
	if len(list) != 1 || list[0]["state"] != "stopped" || list[0]["ended_at"] != "" {
		t.Fatalf("after SIGKILL: %v", list)
	}
}
