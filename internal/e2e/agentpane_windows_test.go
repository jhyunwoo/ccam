package e2e

import (
	"strings"
	"testing"
)

// On Windows --pane runs the agent in the background, and says so.
func TestAgentPaneWindows(t *testing.T) {
	s := newPaneSetup(t, map[string]int{"personal": 50, "work": 10})
	r := s.run("", nil, "agent", "--pane", "--json", "fix it")
	if o := parseOut(t, r); r.code != 0 || o.Account != "work" || o.Pane != "" || o.Result != "done (work)" {
		t.Fatalf("%+v", r)
	}
	if !strings.Contains(r.stderr, "ccam: --pane is not supported on Windows; the agent runs in the background\n") {
		t.Fatalf("stderr: %s", r.stderr)
	}
	if calls := s.calls(); len(calls) != 0 {
		t.Fatalf("herdr calls: %q", calls)
	}
	if accounts, args := agentRuns(t, s.agentLog); len(accounts) != 1 || args[0][0] != "-p" {
		t.Fatalf("runs: %v %v", accounts, args)
	}
}
