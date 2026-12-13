//go:build !windows

package e2e

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// When the ccam that opened the pane gets TERM, or is killed outright, the
// worker gets TERM and the record says stopped; the pane stays open.
func TestAgentPaneParentKilled(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGTERM, syscall.SIGKILL} {
		t.Run(sig.String(), func(t *testing.T) {
			s := newPaneSetup(t, map[string]int{"personal": 50, "work": 10})
			cmd := s.cmd([]string{"FAKE_WORKER_BLOCK=10s"}, "agent", "--pane", "--json", "long task")
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			status := filepath.Join(s.state, "w1:p2.status")
			for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
				if b, _ := os.ReadFile(status); string(b) == "blocked" {
					break
				}
				if time.Now().After(deadline) {
					cmd.Process.Kill()
					t.Fatal("the worker never waited for the person")
				}
			}
			cmd.Process.Signal(sig)
			done := make(chan error, 1)
			go func() { done <- cmd.Wait() }()
			select {
			case <-done:
			case <-time.After(10 * time.Second):
				cmd.Process.Kill()
				t.Fatal("ccam agent did not end")
			}
			if cmd.ProcessState.ExitCode() == 0 {
				t.Fatal("exit 0")
			}
			records, _ := filepath.Glob(filepath.Join(s.h.home, "state", "agent", "*.json"))
			if len(records) != 1 {
				t.Fatalf("records: %v", records)
			}
			id := strings.TrimSuffix(filepath.Base(records[0]), ".json")
			var rec map[string]any
			for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(20 * time.Millisecond) {
				rec = agentRecordOf(t, s.h, id)
				if rec["state"] == "stopped" && slices.Equal(s.terminated(), []string{"work"}) {
					break
				}
				if time.Now().After(deadline) {
					t.Fatalf("record %v, TERM went to %v", rec, s.terminated())
				}
			}
			if calls := s.calls(); with(calls, "pane", "close") {
				t.Fatalf("the pane was closed: %q", calls)
			}
		})
	}
}
