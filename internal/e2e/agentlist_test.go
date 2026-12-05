package e2e

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// agentListOf runs ccam agent --list --json with args and returns the entries.
func agentListOf(t *testing.T, h *harness, args ...string) []map[string]any {
	t.Helper()
	r := h.run("", nil, append([]string{"ccam", "agent", "--list", "--json"}, args...)...)
	if r.code != 0 {
		t.Fatalf("agent --list --json %v: %+v", args, r)
	}
	var list []map[string]any
	if err := json.Unmarshal([]byte(r.stdout), &list); err != nil {
		t.Fatalf("not JSON: %q: %v", r.stdout, err)
	}
	return list
}

// writeAgentRecord writes state/agent/<id>.json as an agent run leaves it.
func writeAgentRecord(t *testing.T, h *harness, id string, rec map[string]any) {
	t.Helper()
	dir := filepath.Join(h.home, "state", "agent")
	os.MkdirAll(dir, 0o700)
	b, _ := json.Marshal(rec)
	if err := os.WriteFile(filepath.Join(dir, id+".json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func titlesOf(list []map[string]any) []string {
	var out []string
	for _, m := range list {
		out = append(out, m["title"].(string))
	}
	return out
}

func TestAgentList(t *testing.T) {
	h := seatsHarness(t)
	env := []string{"FAKE_STDOUT=answer", "CCAM_PROFILE=c4"}
	for _, task := range []struct{ session, text string }{{"s-one", "Task 1: one"}, {"s-two", "Task 2: two"}} {
		if r := h.run("", append(env, "CLAUDE_CODE_SESSION_ID="+task.session), "ccam", "agent", task.text); r.code != 0 {
			t.Fatalf("agent %s: %+v", task.text, r)
		}
	}

	list := agentListOf(t, h)
	if got := strings.Join(titlesOf(list), "|"); got != "Task 2: two|Task 1: one" {
		t.Fatalf("list order: %s", got)
	}
	for _, m := range list {
		if m["state"] != "done" || m["caller"] != "c4" || m["moved_to"] != "" || m["follows"] != "" || m["cwd"] == "" || m["session_id"] == "" || m["account"] == "c4" {
			t.Fatalf("entry: %v", m)
		}
		for _, k := range []string{"started_at", "ended_at"} {
			if _, err := time.Parse(time.RFC3339, m[k].(string)); err != nil {
				t.Fatalf("%s %q: %v", k, m[k], err)
			}
		}
	}
	if got := list[0]["caller_session"]; got != "s-two" {
		t.Fatalf("caller_session: %v", got)
	}

	if got := strings.Join(titlesOf(agentListOf(t, h, "--session", "s-one")), "|"); got != "Task 1: one" {
		t.Fatalf("--session s-one: %s", got)
	}
	if got := strings.Join(titlesOf(agentListOf(t, h, "--session", "s-one", "--session", "s-two")), "|"); got != "Task 2: two|Task 1: one" {
		t.Fatalf("both sessions: %s", got)
	}

	r := h.run("", nil, "ccam", "agent", "--list")
	if r.code != 0 {
		t.Fatalf("table: %+v", r)
	}
	lines := strings.Split(strings.TrimSpace(r.stdout), "\n")
	if len(lines) != 3 || !regexp.MustCompile(`^Account +State +Started +Task$`).MatchString(lines[0]) ||
		!regexp.MustCompile(`^c\w +done +just now +Task 2: two$`).MatchString(lines[1]) {
		t.Fatalf("table: %q", r.stdout)
	}

	// A record older than 24 hours is listed only by its caller's session.
	old := time.Now().Add(-25 * time.Hour).UTC()
	writeAgentRecord(t, h, "old-one", map[string]any{
		"account": "c2", "cwd": h.home, "transcript": filepath.Join(h.home, "old.jsonl"), "title": "Old task",
		"caller_session": "s-old", "state": "done", "at": old, "ended": old.Add(time.Minute),
	})
	if got := strings.Join(titlesOf(agentListOf(t, h)), "|"); got != "Task 2: two|Task 1: one" {
		t.Fatalf("old record in the window: %s", got)
	}
	if got := strings.Join(titlesOf(agentListOf(t, h, "--session", "s-old")), "|"); got != "Old task" {
		t.Fatalf("old record by session: %s", got)
	}

	r = h.run("", nil, "ccam", "agent", "--list", "--session", "nobody")
	if r.code != 0 || r.stdout != "No agents for this session.\n" {
		t.Fatalf("nobody: %+v", r)
	}
	if got := agentListOf(t, h, "--session", "nobody"); len(got) != 0 {
		t.Fatalf("nobody as JSON: %v", got)
	}
}

func TestAgentListWithNoAgents(t *testing.T) {
	h := seatsHarness(t)
	r := h.run("", nil, "ccam", "agent", "--list")
	if r.code != 0 || r.stdout != "No agents in the last 24 hours.\n" {
		t.Fatalf("empty: %+v", r)
	}
	if r := h.run("", nil, "ccam", "agent", "--list", "--json"); r.code != 0 || r.stdout != "[]\n" {
		t.Fatalf("empty JSON: %+v", r)
	}
}

func TestAgentListRefusesATask(t *testing.T) {
	h := seatsHarness(t)
	log := filepath.Join(h.home, "agent.log")
	env := []string{"FAKE_AGENT_LOG=" + log, "CCAM_PROFILE=c4"}
	for _, argv := range [][]string{
		{"agent", "--list", "x"},
		{"agent", "--list", "--resume", "abc"},
		{"agent", "--list", "--session", "../x"},
		{"agent", "--session", "s-1", "x"},
	} {
		r := h.run("", env, append([]string{"ccam"}, argv...)...)
		if r.code == 0 || r.stderr == "" {
			t.Fatalf("%v: %+v", argv, r)
		}
	}
	if accounts, _ := agentRuns(t, log); len(accounts) != 0 {
		t.Fatalf("an agent ran: %v", accounts)
	}
	// Standard input is not read: it is no task.
	r := h.run("x\n", env, "ccam", "agent", "--list", "--json")
	if r.code != 0 || strings.TrimSpace(r.stdout) != "[]" {
		t.Fatalf("with stdin: %+v", r)
	}
}

func TestAgentListReadsOldRecords(t *testing.T) {
	h := seatsHarness(t)
	writeAgentRecord(t, h, "plain-1", map[string]any{
		"account": "c2", "cwd": h.home, "transcript": filepath.Join(h.home, "t.jsonl"), "at": time.Now().UTC(),
	})
	list := agentListOf(t, h)
	if len(list) != 1 || list[0]["title"] != "" || list[0]["follows"] != "" || list[0]["state"] != "stopped" || list[0]["ended_at"] != "" {
		t.Fatalf("old record: %v", list)
	}
	r := h.run("", nil, "ccam", "agent", "--list")
	if !regexp.MustCompile(`(?m)^c2 +stopped +just now +-$`).MatchString(r.stdout) {
		t.Fatalf("table: %q", r.stdout)
	}
	// Listing probes no lock that is not there: it must not leave one.
	if m, _ := filepath.Glob(filepath.Join(h.home, "state", "agent", "*.lock")); len(m) != 0 {
		t.Fatalf("listing left lock files: %v", m)
	}
}

func TestAgentListShowsMovedAndWaiting(t *testing.T) {
	h := seatsHarness(t)
	env := []string{"FAKE_STDOUT=answer", "CCAM_PROFILE=c4", "FAKE_LIMITED=c3"}
	if r := h.run("", env, "ccam", "agent", "long task"); r.code != 0 {
		t.Fatalf("agent: %+v", r)
	}
	list := agentListOf(t, h)
	states := map[string]map[string]any{}
	for _, m := range list {
		states[m["state"].(string)] = m
	}
	if len(list) != 2 || states["moved"]["moved_to"] != "cj" || states["moved"]["title"] != "long task" || states["done"]["title"] != "long task" || states["done"]["moved_to"] != "" ||
		states["done"]["follows"] != states["moved"]["session_id"] || states["moved"]["follows"] != "" {
		t.Fatalf("list: %v", list)
	}
	r := h.run("", nil, "ccam", "agent", "--list")
	if !regexp.MustCompile(`(?m)^c3 +moved +just now +long task → cj$`).MatchString(r.stdout) {
		t.Fatalf("table: %q", r.stdout)
	}

	// waiting without a run holding its lock: the run is gone.
	writeAgentRecord(t, h, "waiting-1", map[string]any{
		"account": "c2", "cwd": h.home, "transcript": filepath.Join(h.home, "t.jsonl"), "title": "was waiting",
		"state": "waiting", "at": time.Now().Add(time.Hour).UTC(),
	})
	if got := agentListOf(t, h)[0]; got["title"] != "was waiting" || got["state"] != "stopped" {
		t.Fatalf("waiting without lock: %v", got)
	}
}
