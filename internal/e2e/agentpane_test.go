package e2e

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// paneSetup is a herdr tab as `ccam agent --pane` sees it: the calling Claude
// Code session (account personal, in pane w1:p1, in acceptEdits at effort
// high), the fake herdr (a copy of the fake claude by its program name), which
// runs what is typed into a pane with the ccam copy in panebin, and accounts
// with saved usage. The fake claude plays an interactive worker in a pane.
type paneSetup struct {
	h        *harness
	project  string
	env      []string
	herdr    string // the fake herdr
	log      string // the calls the fake herdr got
	state    string // the fake herdr's panes
	terms    string // the accounts whose worker got TERM, in order
	agentLog string // the account and args of each claude run of an agent
	envFile  string // CCAM_AGENT as the last worker had it
}

const callerSession = "caller-session"

// newPaneSetup makes the accounts personal and work (and third, when
// fiveHour names it), each with the 5-hour usage fiveHour gives it.
func newPaneSetup(t *testing.T, fiveHour map[string]int) *paneSetup {
	t.Helper()
	h := newHarness(t)
	h.addAccounts()
	if _, ok := fiveHour["third"]; ok {
		if r := h.run("", []string{"FAKE_EMAIL=ops@company.com"}, "ccam", "add", "third"); r.code != 0 {
			t.Fatalf("add third: %+v", r)
		}
	}
	usageDir := filepath.Join(h.home, "state", "usage")
	os.MkdirAll(usageDir, 0o700)
	now := time.Now().UTC()
	for name, pct := range fiveHour {
		os.WriteFile(filepath.Join(usageDir, name+".json"), fmt.Appendf(nil,
			`{"at":%q,"limits":{"five_hour":{"percent":%d,"resets_at":%q,"known":true},"weekly":{"percent":10,"resets_at":%q,"known":true}}}`,
			now.Format(time.RFC3339), pct, now.Add(2*time.Hour).Format(time.RFC3339), now.Add(72*time.Hour).Format(time.RFC3339)), 0o600)
	}
	project := filepath.Join(h.home, "app")
	os.MkdirAll(project, 0o700)
	project, _ = filepath.EvalSymlinks(project)
	// The calling session's conversation, which says its permission mode.
	conv := filepath.Join(h.profileDir("personal"), "projects", slugOf(project), callerSession+".jsonl")
	os.MkdirAll(filepath.Dir(conv), 0o700)
	os.WriteFile(conv, []byte(`{"type":"user","message":{"role":"user","content":"go"},"permissionMode":"acceptEdits","sessionId":"`+callerSession+`"}`+"\n"), 0o600)

	s := &paneSetup{h: h, project: project, herdr: filepath.Join(h.home, "bin", "herdr"+exe), log: filepath.Join(h.home, "herdr.log"),
		state: filepath.Join(h.home, "herdr-state"), terms: filepath.Join(h.home, "terms"), agentLog: filepath.Join(h.home, "agent.log"),
		envFile: filepath.Join(h.home, "env")}
	copyFile(t, fakeBin, s.herdr)
	panebin := filepath.Join(h.home, "panebin")
	copyFile(t, ccamBin, filepath.Join(panebin, "ccam"+exe))
	os.MkdirAll(s.state, 0o700)
	s.env = []string{
		"HERDR_ENV=1", "HERDR_PANE_ID=w1:p1", "HERDR_BIN_PATH=" + s.herdr,
		"FAKE_HERDR_LOG=" + s.log, "FAKE_HERDR_STATE=" + s.state, "FAKE_HERDR_PANE_PATH=" + panebin,
		"CCAM_PROFILE=personal", "CLAUDE_CODE_SESSION_ID=" + callerSession, "CLAUDE_EFFORT=high",
		"FAKE_TERMS=" + s.terms, "FAKE_AGENT_LOG=" + s.agentLog, "FAKE_ENV_FILE=" + s.envFile, "FAKE_ENV_NAMES=CCAM_AGENT",
	}
	return s
}

// paneOnly skips a test of the pane on Windows, where --pane runs the agent in
// the background.
func paneOnly(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("--pane runs the agent in the background on Windows")
	}
}

func copyFile(t *testing.T, from, to string) {
	t.Helper()
	data, err := os.ReadFile(from)
	if err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Dir(to), 0o700)
	if err := os.WriteFile(to, data, 0o700); err != nil {
		t.Fatal(err)
	}
}

// run runs ccam with args in the project, with the pane's env and extra.
func (s *paneSetup) run(stdin string, extra []string, args ...string) result {
	s.h.t.Helper()
	return s.h.runIn(s.project, stdin, append(slices.Clone(s.env), extra...), append([]string{"ccam"}, args...)...)
}

// cmd is the ccam command of run, to start and stop by hand.
func (s *paneSetup) cmd(extra []string, args ...string) *exec.Cmd {
	cmd := exec.Command(ccamBin, args...)
	cmd.Dir = s.project
	cmd.SysProcAttr = s.h.proc
	cmd.Env = append(append(slices.Clone(s.h.env), s.env...), extra...)
	return cmd
}

// calls are the calls the fake herdr got since the last look, each with its args.
func (s *paneSetup) calls() [][]string {
	s.h.t.Helper()
	data, _ := os.ReadFile(s.log)
	os.Remove(s.log)
	var calls [][]string
	for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		if line != "" {
			calls = append(calls, strings.Split(line, "\x00"))
		}
	}
	return calls
}

// terminated are the accounts whose worker got TERM.
func (s *paneSetup) terminated() []string {
	data, _ := os.ReadFile(s.terms)
	return strings.Fields(string(data))
}

// paneOut is what --json prints.
type paneOut struct {
	Account   string   `json:"account"`
	SessionID string   `json:"session_id"`
	Result    string   `json:"result"`
	IsError   bool     `json:"is_error"`
	Accounts  []string `json:"accounts"`
	Pane      string   `json:"pane"`
}

func parseOut(t *testing.T, r result) paneOut {
	t.Helper()
	var o paneOut
	if err := json.Unmarshal([]byte(r.stdout), &o); err != nil {
		t.Fatalf("output %+v: %v", r, err)
	}
	return o
}

// with reports whether calls has one that starts with prefix.
func with(calls [][]string, prefix ...string) bool { return count(calls, prefix...) > 0 }

// count is how many of calls start with prefix.
func count(calls [][]string, prefix ...string) int {
	n := 0
	for _, c := range calls {
		if len(c) >= len(prefix) && slices.Equal(c[:len(prefix)], prefix) {
			n++
		}
	}
	return n
}

// label is the call that names the agent in pane for herdr's sidebar.
func label(calls [][]string, pane, account string) bool {
	for _, c := range calls {
		if len(c) > 2 && c[0] == "pane" && c[1] == "report-metadata" && c[2] == pane {
			i := slices.Index(c, "--display-agent")
			if i > 0 && i+1 < len(c) && c[i+1] == "claude · "+account+" · agent" &&
				argAfter(c, "--source") == "ccam-agent" && argAfter(c, "--agent") == "claude" && argAfter(c, "--seq") != "" {
				return true
			}
		}
	}
	return false
}

// The agent runs as an interactive Claude Code in a new pane right of the
// caller's, gets the caller's mode and effort, cannot ask the person, and
// ends once it has answered; --json says which pane.
func TestAgentPaneRunsAndAnswers(t *testing.T) {
	paneOnly(t)
	s := newPaneSetup(t, map[string]int{"personal": 50, "work": 10})
	r := s.run("", nil, "agent", "--pane", "--json", "fix it")
	if r.code != 0 {
		t.Fatalf("%+v", r)
	}
	o := parseOut(t, r)
	if o.Pane != "w1:p2" || o.Result != "done: fix it" || o.IsError || o.Account != "work" || !slices.Equal(o.Accounts, []string{"work"}) {
		t.Fatalf("output %+v", o)
	}
	if !strings.Contains(r.stderr, "ccam: agent runs as work in herdr pane w1:p2; session "+o.SessionID+"\n") {
		t.Fatalf("stderr: %s", r.stderr)
	}
	calls := s.calls()
	if !with(calls, "pane", "split", "w1:p1", "--direction", "right", "--cwd", s.project, "--no-focus") ||
		!with(calls, "pane", "run", "w1:p2", "ccam agent --in-pane "+o.SessionID) || !label(calls, "w1:p2", "work") {
		t.Fatalf("herdr calls: %q", calls)
	}
	dir, args := s.h.called()
	got := strings.Join(args, " ")
	if dir != s.h.profileDir("work") || !slices.Contains(args, "--disallowedTools=AskUserQuestion") || slices.Contains(args, "-p") ||
		argAfter(args, "--permission-mode") != "acceptEdits" || argAfter(args, "--effort") != "high" ||
		argAfter(args, "--session-id") != o.SessionID || !strings.HasSuffix(got, " -- fix it") {
		t.Fatalf("worker ran in %s with %q", dir, args)
	}
	if b, _ := os.ReadFile(s.envFile); string(b) != "CCAM_AGENT=1\n" {
		t.Fatalf("worker env: %q", b)
	}
	if got := s.terminated(); !slices.Equal(got, []string{"work"}) {
		t.Fatalf("TERM went to %v", got)
	}
	rec := agentRecordOf(t, s.h, o.SessionID)
	if rec["state"] != "done" || rec["pane"] != "w1:p2" || rec["caller_session"] != callerSession || rec["ended"] == nil {
		t.Fatalf("record: %v", rec)
	}
	if _, err := os.Stat(filepath.Join(s.h.home, "state", "agent", o.SessionID+".lock")); !os.IsNotExist(err) {
		t.Fatalf("lock left behind: %v", err)
	}
	// The pane shows what the agent did once its Claude Code has ended.
	if b, _ := os.ReadFile(filepath.Join(s.state, "w1:p2.out")); !strings.Contains(string(b), "ccam: agent done as work; session "+o.SessionID) {
		t.Fatalf("pane shows %q", b)
	}
}

// A pane agent may run as the account that calls it; a background agent
// in the same place never does.
func TestAgentPaneCanRunAsCaller(t *testing.T) {
	paneOnly(t)
	s := newPaneSetup(t, map[string]int{"personal": 5, "work": 40})
	r := s.run("", nil, "agent", "--pane", "--json", "fix it")
	o := parseOut(t, r)
	if r.code != 0 || o.Account != "personal" || o.Pane != "w1:p2" {
		t.Fatalf("%+v", r)
	}
	if !strings.Contains(r.stderr, "ccam: agent runs as personal (this session's account) in herdr pane w1:p2; session "+o.SessionID) {
		t.Fatalf("stderr: %s", r.stderr)
	}
	r = s.run("", nil, "agent", "--json", "fix it")
	if o := parseOut(t, r); r.code != 0 || o.Account != "work" || o.Pane != "" {
		t.Fatalf("background agent: %+v", r)
	}
}

// The task reaches the worker byte for byte: it is never typed into the
// pane's shell.
func TestAgentPaneTaskBytesExact(t *testing.T) {
	paneOnly(t)
	s := newPaneSetup(t, map[string]int{"personal": 50, "work": 10})
	task := "don't touch $HOME or `pwd`\nsecond line; \"quoted\" " + strings.Repeat("0123456789", 2048) + " end"
	r := s.run(task+"\n", nil, "agent", "--pane", "--json")
	o := parseOut(t, r)
	if r.code != 0 || o.IsError {
		t.Fatalf("%+v", r)
	}
	if _, args := s.h.called(); len(args) == 0 || args[len(args)-1] != task {
		t.Fatalf("the worker's prompt is not the task (%d args)", len(args))
	}
	if calls := s.calls(); !with(calls, "pane", "run", "w1:p2", "ccam agent --in-pane "+o.SessionID) {
		t.Fatalf("herdr calls: %q", calls)
	}
}

// A worker that waits on the person (a permission prompt) is told about once,
// in herdr and on stderr; its answer comes once the person has let it go on.
func TestAgentPaneBlockedNotifies(t *testing.T) {
	paneOnly(t)
	s := newPaneSetup(t, map[string]int{"personal": 50, "work": 10})
	r := s.run("", []string{"FAKE_WORKER_BLOCK=1s"}, "agent", "--pane", "--json", "fix it")
	if o := parseOut(t, r); r.code != 0 || o.Result != "done: fix it" {
		t.Fatalf("%+v", r)
	}
	calls := s.calls()
	if n := count(calls, "notification", "show", "ccam: agent on work needs you", "--body", "pane w1:p2", "--sound", "request"); n != 1 || count(calls, "notification") != 1 {
		t.Fatalf("notifications: %q", calls)
	}
	if strings.Count(r.stderr, "ccam: the agent in pane w1:p2 is waiting for you\n") != 1 {
		t.Fatalf("stderr: %s", r.stderr)
	}
}

// An interrupted turn is not the end: the answer is the one after it.
func TestAgentPaneInterruptWaits(t *testing.T) {
	paneOnly(t)
	s := newPaneSetup(t, map[string]int{"personal": 50, "work": 10})
	r := s.run("", []string{"FAKE_WORKER_INTERRUPT=1"}, "agent", "--pane", "--json", "fix it")
	if o := parseOut(t, r); r.code != 0 || o.Result != "done: fix it" {
		t.Fatalf("%+v", r)
	}
}

// At its usage limit the conversation goes on as another account in the same
// pane, which is named for the new account.
func TestAgentPaneLimitMovesInSamePane(t *testing.T) {
	paneOnly(t)
	s := newPaneSetup(t, map[string]int{"personal": 50, "work": 10, "third": 30})
	r := s.run("", []string{"FAKE_WORKER_LIMIT=work"}, "agent", "--pane", "--json", "long task")
	o := parseOut(t, r)
	if r.code != 0 || o.Account != "third" || o.Pane != "w1:p2" || !slices.Equal(o.Accounts, []string{"work", "third"}) || o.IsError {
		t.Fatalf("%+v", r)
	}
	if !strings.Contains(r.stderr, "ccam: work reached its usage limit; the agent goes on as third") {
		t.Fatalf("stderr: %s", r.stderr)
	}
	calls := s.calls()
	if count(calls, "pane", "split") != 1 || count(calls, "pane", "run", "w1:p2") != 2 || !with(calls, "pane", "run", "w1:p2", "ccam agent --in-pane "+o.SessionID) ||
		!label(calls, "w1:p2", "work") || !label(calls, "w1:p2", "third") || with(calls, "pane", "close") {
		t.Fatalf("herdr calls: %q", calls)
	}
	accounts, args := agentRuns(t, s.agentLog)
	if !slices.Equal(accounts, []string{"work", "third"}) || argAfter(args[1], "--session-id") != o.SessionID {
		t.Fatalf("workers: %v %v", accounts, args)
	}
	first := argAfter(args[0], "--session-id")
	if filepath.Base(argAfter(args[1], "--resume")) != first+".jsonl" || !slices.Contains(args[1], "--fork-session") {
		t.Fatalf("second worker: %v", args[1])
	}
	if rec := agentRecordOf(t, s.h, first); rec["state"] != "moved" || rec["moved_to"] != "third" || rec["pane"] != "w1:p2" {
		t.Fatalf("first record: %v", rec)
	}
	if b, _ := os.ReadFile(filepath.Join(s.h.home, "state", "moves", o.SessionID)); !strings.HasSuffix(string(b), " third\n") {
		t.Fatalf("the move's note: %q", b)
	}
	if rec := agentRecordOf(t, s.h, o.SessionID); rec["state"] != "done" || rec["follows"] != first {
		t.Fatalf("second record: %v", rec)
	}
	if got := s.terminated(); !slices.Equal(got, []string{"work", "third"}) {
		t.Fatalf("TERM went to %v", got)
	}
	if _, err := os.Stat(filepath.Join(s.h.home, "state", "usage", "work.limit.json")); err != nil {
		t.Fatalf("no limit record: %v", err)
	}
}

// When the pane does not start ccam (not on its shell's PATH), the pane is
// closed and the task runs once, as a background agent, which never runs as
// the caller.
func TestAgentPaneNoCcamInPaneFallsBack(t *testing.T) {
	paneOnly(t)
	s := newPaneSetup(t, map[string]int{"personal": 5, "work": 40})
	r := s.run("", []string{"FAKE_HERDR_PANE_PATH=" + t.TempDir()}, "agent", "--pane", "--json", "fix it")
	o := parseOut(t, r)
	if r.code != 0 || o.Account != "work" || o.Pane != "" || o.Result != "done (work)" {
		t.Fatalf("%+v", r)
	}
	if !strings.Contains(r.stderr, "ccam: the herdr pane did not start ccam (is ccam on the PATH of your shell?); the agent runs in the background\n") {
		t.Fatalf("stderr: %s", r.stderr)
	}
	if calls := s.calls(); !with(calls, "pane", "close", "w1:p2") {
		t.Fatalf("herdr calls: %q", calls)
	}
	accounts, args := agentRuns(t, s.agentLog)
	if !slices.Equal(accounts, []string{"work"}) || !slices.Contains(args[0], "-p") {
		t.Fatalf("runs: %v %v", accounts, args)
	}
	records, _ := filepath.Glob(filepath.Join(s.h.home, "state", "agent", "*.json"))
	if len(records) != 1 || filepath.Base(records[0]) != o.SessionID+".json" {
		t.Fatalf("records: %v", records)
	}
}

// When the ccam typed into the pane fails before claude starts (here
// claude_bin is gone), the agent fails with that said, --json says so too,
// and the pane stays open with the entry's own error in it. The task does not
// run in the background: claude could still have started.
func TestAgentPaneEntryFails(t *testing.T) {
	paneOnly(t)
	s := newPaneSetup(t, map[string]int{"personal": 50, "work": 10})
	config := filepath.Join(s.h.home, "config", "config.toml")
	data, err := os.ReadFile(config)
	if err != nil || !strings.Contains(string(data), fakeBin) {
		t.Fatalf("config %q: %v", data, err)
	}
	os.WriteFile(config, []byte(strings.ReplaceAll(string(data), fakeBin, filepath.Join(s.h.home, "no-claude"))), 0o600)
	r := s.run("", nil, "agent", "--pane", "--json", "fix it")
	const why = "the agent's ccam in pane w1:p2 failed; see the pane"
	o := parseOut(t, r)
	if r.code != 1 || !o.IsError || o.Result != why || o.Pane != "w1:p2" || o.Account != "work" || r.stderr != "ccam: "+why+"\n" {
		t.Fatalf("%+v", r)
	}
	if calls := s.calls(); with(calls, "pane", "close") {
		t.Fatalf("herdr calls: %q", calls)
	}
	if b, _ := os.ReadFile(filepath.Join(s.state, "w1:p2.out")); !strings.Contains(string(b), "claude_bin") {
		t.Fatalf("pane shows %q", b)
	}
	if rec := agentRecordOf(t, s.h, o.SessionID); rec["state"] != "failed" {
		t.Fatalf("record: %v", rec)
	}
	if accounts, _ := agentRuns(t, s.agentLog); len(accounts) != 0 {
		t.Fatalf("ran as %v", accounts)
	}
}

// A follow-up opens the conversation again in the pane the agent ran in;
// once that pane is closed, in a new one.
func TestAgentPaneResumeReusesPane(t *testing.T) {
	paneOnly(t)
	s := newPaneSetup(t, map[string]int{"personal": 50, "work": 10})
	first := parseOut(t, s.run("", nil, "agent", "--pane", "--json", "fix it"))
	s.calls()
	r := s.run("", nil, "agent", "--pane", "--resume", first.SessionID, "--json", "again")
	second := parseOut(t, r)
	if r.code != 0 || second.Pane != "w1:p2" || second.Result != "done: again" {
		t.Fatalf("%+v", r)
	}
	calls := s.calls()
	if with(calls, "pane", "split") || !with(calls, "pane", "run", "w1:p2", "ccam agent --in-pane "+second.SessionID) {
		t.Fatalf("herdr calls: %q", calls)
	}
	_, args := s.h.called()
	if conv := argAfter(args, "--resume"); filepath.Base(conv) != first.SessionID+".jsonl" || !slices.Contains(args, "--fork-session") || args[len(args)-1] != "again" {
		t.Fatalf("worker args: %q", args)
	}

	closePane := exec.Command(s.herdr, "pane", "close", "w1:p2")
	closePane.Env = append(slices.Clone(s.h.env), s.env...)
	if out, err := closePane.CombinedOutput(); err != nil {
		t.Fatalf("pane close: %v %s", err, out)
	}
	s.calls()
	r = s.run("", nil, "agent", "--pane", "--resume", second.SessionID, "--json", "and again")
	if third := parseOut(t, r); r.code != 0 || third.Pane != "w1:p3" {
		t.Fatalf("%+v", r)
	}
	if calls := s.calls(); !with(calls, "pane", "split", "w1:p1", "--direction", "right") || !with(calls, "pane", "run", "w1:p3") {
		t.Fatalf("herdr calls: %q", calls)
	}
}

// A pane where something else has the terminal (vim the person started there)
// is never typed into: a follow-up, and the run after a usage limit, open a
// new pane below it instead.
func TestAgentPaneBusyPaneSplits(t *testing.T) {
	paneOnly(t)
	busy := []string{"FAKE_HERDR_BUSY=w1:p2"}
	s := newPaneSetup(t, map[string]int{"personal": 50, "work": 10})
	first := parseOut(t, s.run("", nil, "agent", "--pane", "--json", "fix it"))
	s.calls()
	r := s.run("", busy, "agent", "--pane", "--resume", first.SessionID, "--json", "again")
	if o := parseOut(t, r); r.code != 0 || o.Pane != "w1:p3" || o.Result != "done: again" {
		t.Fatalf("follow-up: %+v", r)
	}
	if calls := s.calls(); with(calls, "pane", "run", "w1:p2") || !with(calls, "pane", "split", "w1:p2", "--direction", "down") || !with(calls, "pane", "run", "w1:p3") {
		t.Fatalf("follow-up herdr calls: %q", calls)
	}

	s = newPaneSetup(t, map[string]int{"personal": 50, "work": 10, "third": 30})
	r = s.run("", append([]string{"FAKE_WORKER_LIMIT=work"}, busy...), "agent", "--pane", "--json", "long task")
	o := parseOut(t, r)
	if r.code != 0 || o.Pane != "w1:p3" || !slices.Equal(o.Accounts, []string{"work", "third"}) || o.IsError {
		t.Fatalf("limit move: %+v", r)
	}
	calls := s.calls()
	if count(calls, "pane", "run", "w1:p2") != 1 || !with(calls, "pane", "split", "w1:p2", "--direction", "down") ||
		!with(calls, "pane", "run", "w1:p3", "ccam agent --in-pane "+o.SessionID) {
		t.Fatalf("limit move herdr calls: %q", calls)
	}
}

// Agents started together stack in one column right of the caller, and run
// as different accounts.
func TestAgentPaneTwoTogether(t *testing.T) {
	paneOnly(t)
	s := newPaneSetup(t, map[string]int{"personal": 50, "work": 10, "third": 30})
	var outs [2]strings.Builder
	var cmds [2]*exec.Cmd
	for i := range cmds {
		cmds[i] = s.cmd(nil, "agent", "--pane", "--json", fmt.Sprintf("task %d", i))
		cmds[i].Stdout = &outs[i]
		if err := cmds[i].Start(); err != nil {
			t.Fatal(err)
		}
	}
	panes, accounts := map[string]bool{}, map[string]bool{}
	for i, cmd := range cmds {
		if err := cmd.Wait(); err != nil {
			t.Fatalf("agent %d: %v", i, err)
		}
		o := parseOut(t, result{stdout: outs[i].String()})
		panes[o.Pane], accounts[o.Account] = true, true
	}
	if !panes["w1:p2"] || !panes["w1:p3"] || len(accounts) != 2 {
		t.Fatalf("panes %v, accounts %v", panes, accounts)
	}
	calls := s.calls()
	if !with(calls, "pane", "split", "w1:p1", "--direction", "right") || !with(calls, "pane", "split", "w1:p2", "--direction", "down") {
		t.Fatalf("herdr calls: %q", calls)
	}
}

// Outside herdr and the Herdr app --pane is refused with code 2, and it does
// not go with --list.
func TestAgentPaneOutsideHerdr(t *testing.T) {
	s := newPaneSetup(t, map[string]int{"personal": 50, "work": 10})
	r := s.run("", []string{"HERDR_ENV="}, "agent", "--pane", "fix it")
	if r.code != 2 || r.stderr != "ccam: --pane needs herdr or the Herdr app: run ccam agent from a Claude Code session in a herdr pane or a Herdr app terminal\n" {
		t.Fatalf("%+v", r)
	}
	if r := s.run("", nil, "agent", "--pane", "--list"); r.code != 1 || !strings.Contains(r.stderr, "--pane does not go with --list") {
		t.Fatalf("--list: %+v", r)
	}
	if accounts, _ := agentRuns(t, s.agentLog); len(accounts) != 0 {
		t.Fatalf("ran as %v", accounts)
	}
}
