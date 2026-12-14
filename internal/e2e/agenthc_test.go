package e2e

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// hcPaneSetup is a terminal t1 of the Herdr app as `ccam agent --pane` sees it
// (a paneSetup without the herdr pane): the calling Claude Code session, the
// accounts and the fake claude are paneSetup's, the fake herdr-core (a copy of
// the fake claude by its program name) is all the PATH has of the app, and it
// starts what `hc run` is given as a terminal of its own, with the bare
// environment the app gives one. The caller's env has what the worker must get
// from the caller (ANTHROPIC_BASE_URL, a secret) and what it must not
// (HC_TERMINAL_ID, OSC7577_TOKEN).
type hcPaneSetup struct {
	*paneSetup
	herdrEnv []string // the herdr pane's env, which the tests of herdr winning add
	hcBin    string   // the folder of the fake herdr-core, first on PATH
	hcLog    string   // what the fake herdr-core was called with
	hcState  string   // its terminals
	// The path variables of the caller's env: two are set, the other two are not.
	xdgData, xdgCache string
}

func newHcPaneSetup(t *testing.T, fiveHour map[string]int) *hcPaneSetup {
	t.Helper()
	paneOnly(t)
	p := newPaneSetup(t, fiveHour)
	p.h.proc = noTerminal()
	p.h.env = slices.DeleteFunc(p.h.env, func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return slices.Contains([]string{"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "XDG_CACHE_HOME"}, name)
	})
	s := &hcPaneSetup{paneSetup: p, hcBin: filepath.Join(p.h.home, "hc-bin"), hcLog: filepath.Join(p.h.home, "hc.log"),
		hcState: filepath.Join(p.h.home, "hc-state"), xdgData: filepath.Join(p.h.home, "xdg-data"), xdgCache: filepath.Join(p.h.home, "xdg-cache")}
	copyFile(t, fakeBin, filepath.Join(s.hcBin, "herdr-core"+exe))
	os.MkdirAll(s.hcState, 0o700)
	// No herdr: the caller's Claude Code runs in a terminal of the Herdr app.
	var keep []string
	for _, kv := range p.env {
		if name, _, _ := strings.Cut(kv, "="); strings.HasPrefix(name, "HERDR_") || strings.HasPrefix(name, "FAKE_HERDR_") {
			s.herdrEnv = append(s.herdrEnv, kv)
		} else {
			keep = append(keep, kv)
		}
	}
	p.env = append(keep,
		"HC_TERMINAL_ID=t1", "OSC7577_TOKEN=caller-tok",
		"PATH="+s.hcBin+string(os.PathListSeparator)+filepath.Join(p.h.home, "bin")+string(os.PathListSeparator)+systemPath,
		"FAKE_HC_STATE="+s.hcState, "FAKE_HC_LOG="+s.hcLog,
		"XDG_DATA_HOME="+s.xdgData, "XDG_CACHE_HOME="+s.xdgCache,
		"ANTHROPIC_BASE_URL=http://caller.test", "CCAM_TEST_SECRET=s3cr3t-value",
		"FAKE_ENV_NAMES=CCAM_AGENT,ANTHROPIC_BASE_URL,HC_TERMINAL_ID,OSC7577_TOKEN,CCAM_TEST_SECRET")
	// Whatever a test leaves running (the terminals the fake started, with the
	// fake claude in them) stops with it.
	t.Cleanup(func() {
		files, _ := filepath.Glob(filepath.Join(s.hcState, "t*.json"))
		for _, f := range files {
			var rec struct {
				PID int `json:"pid"`
			}
			if data, err := os.ReadFile(f); err == nil && json.Unmarshal(data, &rec) == nil && rec.PID > 0 {
				killGroup(rec.PID)
			}
		}
	})
	return s
}

// hcCalls are the calls the fake herdr-core got so far, in order, each with
// its args; none when it was not called.
func (s *hcPaneSetup) hcCalls() [][]string {
	s.h.t.Helper()
	data, _ := os.ReadFile(s.hcLog)
	var calls [][]string
	for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		if line != "" {
			calls = append(calls, strings.Split(line, "\x00"))
		}
	}
	return calls
}

// runLine is the `hc run` line for the worker of session id as account, named
// name, in the project: the paths of the caller's env, set or not, and no
// other value of it.
func (s *hcPaneSetup) runLine(name, account, id string) []string {
	return []string{"run", "--bg", "--json", "--no-notify", "--name", name, "--cwd", s.project, "--label", "ccam.account=" + account, "--",
		"/usr/bin/env", "-u", "XDG_CONFIG_HOME", "-u", "XDG_STATE_HOME", "CCAM_HOME=" + s.h.home, "XDG_DATA_HOME=" + s.xdgData, "XDG_CACHE_HOME=" + s.xdgCache,
		"<ccam>", "agent", "--in-pane", id}
}

// sameRun reports whether the call got is want, whose "<ccam>" is the ccam the
// tests run.
func sameRun(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if want[i] == "<ccam>" {
			a, _ := filepath.EvalSymlinks(got[i])
			b, _ := filepath.EvalSymlinks(ccamBin)
			if a == "" || a != b {
				return false
			}
		} else if got[i] != want[i] {
			return false
		}
	}
	return true
}

// runs are the calls of `hc run` among calls.
func runs(calls [][]string) [][]string {
	var out [][]string
	for _, c := range calls {
		if c[0] == "run" {
			out = append(out, c)
		}
	}
	return out
}

// The agent runs as an interactive Claude Code in a new terminal of the Herdr
// app, started with `hc run --bg`: the line carries the paths and nothing else
// of the caller's env (herdr-core keeps its argv), and the worker still gets
// the rest of it, but not the terminal and token of the caller's. The terminal
// is removed once the agent is done.
func TestAgentHcRunsAndAnswers(t *testing.T) {
	s := newHcPaneSetup(t, map[string]int{"personal": 50, "work": 10})
	r := s.run("", nil, "agent", "--pane", "--json", "task")
	if r.code != 0 {
		t.Fatalf("%+v", r)
	}
	o := parseOut(t, r)
	if o.Pane != "t2" || o.Result != "done: task" || o.IsError || o.Account != "work" || !slices.Equal(o.Accounts, []string{"work"}) {
		t.Fatalf("output %+v", o)
	}
	if !strings.Contains(r.stderr, "ccam: agent runs as work in Herdr terminal t2; session "+o.SessionID+"\n") {
		t.Fatalf("stderr: %s", r.stderr)
	}
	calls := s.hcCalls()
	if got := runs(calls); len(got) != 1 || !sameRun(got[0], s.runLine("work", "work", o.SessionID)) {
		t.Fatalf("run calls: %q, want %q", got, s.runLine("work", "work", o.SessionID))
	}
	if data, _ := os.ReadFile(s.hcLog); strings.Contains(string(data), "s3cr3t-value") {
		t.Fatalf("a secret of the caller's env is in what herdr-core was called with: %q", data)
	}
	const wantEnv = "CCAM_AGENT=1\nANTHROPIC_BASE_URL=http://caller.test\nHC_TERMINAL_ID=t2\nOSC7577_TOKEN=tok-t2\nCCAM_TEST_SECRET=s3cr3t-value\n"
	if b, _ := os.ReadFile(s.envFile); string(b) != wantEnv {
		t.Fatalf("worker env: %q, want %q", b, wantEnv)
	}
	if last := calls[len(calls)-1]; !slices.Equal(last, []string{"rm", "t2"}) || count(calls, "rm") != 1 || with(calls, "kill") {
		t.Fatalf("hc calls: %q", calls)
	}
	dir, args := s.h.called()
	if dir != s.h.profileDir("work") || slices.Contains(args, "-p") || !slices.Contains(args, "--disallowedTools=AskUserQuestion") ||
		argAfter(args, "--permission-mode") != "acceptEdits" || argAfter(args, "--effort") != "high" || argAfter(args, "--session-id") != o.SessionID {
		t.Fatalf("worker ran in %s with %q", dir, args)
	}
	if got := s.terminated(); !slices.Equal(got, []string{"work"}) {
		t.Fatalf("TERM went to %v", got)
	}
	rec := agentRecordOf(t, s.h, o.SessionID)
	if rec["state"] != "done" || rec["pane"] != "t2" || rec["caller_session"] != callerSession || rec["ended"] == nil {
		t.Fatalf("record: %v", rec)
	}
	if b, _ := os.ReadFile(filepath.Join(s.hcState, "t2.out")); !strings.Contains(string(b), "ccam: agent done as work; session "+o.SessionID) {
		t.Fatalf("the terminal shows %q", b)
	}
}

// A worker that waits on the person is told about once, on stderr alone: the
// Herdr app shows it, so herdr-core is asked for nothing beyond the waiting.
func TestAgentHcBlocked(t *testing.T) {
	s := newHcPaneSetup(t, map[string]int{"personal": 50, "work": 10})
	r := s.run("", []string{"FAKE_WORKER_BLOCK=1s"}, "agent", "--pane", "--json", "task")
	if o := parseOut(t, r); r.code != 0 || o.Result != "done: task" {
		t.Fatalf("%+v", r)
	}
	if n := strings.Count(r.stderr, "ccam: the agent in Herdr terminal t2 is waiting for you\n"); n != 1 {
		t.Fatalf("%d waiting lines, stderr: %s", n, r.stderr)
	}
	for _, c := range s.hcCalls() {
		if !slices.Contains([]string{"ls", "run", "get", "wait", "rm"}, c[0]) {
			t.Fatalf("herdr-core was asked for %q", c)
		}
	}
}

// A live terminal with the account's name (the person's own, or another
// worker's) leaves the worker the next name.
func TestAgentHcNameTaken(t *testing.T) {
	s := newHcPaneSetup(t, map[string]int{"personal": 50, "work": 10})
	r := s.run("", []string{"FAKE_HC_LIVE=work"}, "agent", "--pane", "--json", "task")
	o := parseOut(t, r)
	if r.code != 0 || o.Pane != "t2" || o.Result != "done: task" {
		t.Fatalf("%+v", r)
	}
	if got := runs(s.hcCalls()); len(got) != 1 || !sameRun(got[0], s.runLine("work-2", "work", o.SessionID)) {
		t.Fatalf("run calls: %q, want %q", got, s.runLine("work-2", "work", o.SessionID))
	}
}

// At its usage limit the conversation goes on as another account in a new
// terminal, named for that account, and each terminal is removed once its run
// has ended.
func TestAgentHcLimitOpensNewTerminal(t *testing.T) {
	s := newHcPaneSetup(t, map[string]int{"personal": 50, "work": 10, "third": 30})
	r := s.run("", []string{"FAKE_WORKER_LIMIT=work"}, "agent", "--pane", "--json", "long task")
	o := parseOut(t, r)
	if r.code != 0 || o.Account != "third" || o.Pane != "t3" || !slices.Equal(o.Accounts, []string{"work", "third"}) || o.IsError {
		t.Fatalf("%+v", r)
	}
	if !strings.Contains(r.stderr, "ccam: work reached its usage limit; the agent goes on as third\n") ||
		!strings.Contains(r.stderr, "ccam: agent runs as third in Herdr terminal t3; session "+o.SessionID+"\n") {
		t.Fatalf("stderr: %s", r.stderr)
	}
	accounts, args := agentRuns(t, s.agentLog)
	if !slices.Equal(accounts, []string{"work", "third"}) || argAfter(args[1], "--session-id") != o.SessionID {
		t.Fatalf("workers: %v %v", accounts, args)
	}
	first := argAfter(args[0], "--session-id")
	calls := s.hcCalls()
	got := runs(calls)
	if len(got) != 2 || !sameRun(got[0], s.runLine("work", "work", first)) || !sameRun(got[1], s.runLine("third", "third", o.SessionID)) {
		t.Fatalf("run calls: %q", got)
	}
	if !with(calls, "rm", "t2") || !with(calls, "rm", "t3") || count(calls, "rm") != 2 || with(calls, "kill") {
		t.Fatalf("hc calls: %q", calls)
	}
	if rec := agentRecordOf(t, s.h, first); rec["state"] != "moved" || rec["moved_to"] != "third" || rec["pane"] != "t2" {
		t.Fatalf("first record: %v", rec)
	}
	if rec := agentRecordOf(t, s.h, o.SessionID); rec["state"] != "done" || rec["follows"] != first || rec["pane"] != "t3" {
		t.Fatalf("second record: %v", rec)
	}
}

// A follow-up opens a new terminal, named for the account: the terminal of the
// run it follows was removed, and one still there is never typed into.
func TestAgentHcResumeOpensNewTerminal(t *testing.T) {
	s := newHcPaneSetup(t, map[string]int{"personal": 50, "work": 10})
	first := parseOut(t, s.run("", nil, "agent", "--pane", "--json", "fix it"))
	r := s.run("", nil, "agent", "--pane", "--resume", first.SessionID, "--json", "again")
	second := parseOut(t, r)
	if r.code != 0 || second.Pane != "t3" || second.Result != "done: again" || second.Account != "work" {
		t.Fatalf("%+v", r)
	}
	calls := s.hcCalls()
	if got := runs(calls); len(got) != 2 || !sameRun(got[1], s.runLine("work", "work", second.SessionID)) {
		t.Fatalf("run calls: %q", got)
	}
	if !with(calls, "rm", "t2") || !with(calls, "rm", "t3") || count(calls, "rm") != 2 || with(calls, "kill") {
		t.Fatalf("hc calls: %q", calls)
	}
	if rec := agentRecordOf(t, s.h, second.SessionID); rec["follows"] != first.SessionID || rec["pane"] != "t3" {
		t.Fatalf("record: %v", rec)
	}
}

// A caller that is killed (Claude Code ended the session that ran it, say)
// leaves no worker behind: the ccam in the terminal stops it and says so in
// the record. Nobody removes the terminal then.
func TestAgentHcCallerKilled(t *testing.T) {
	s := newHcPaneSetup(t, map[string]int{"personal": 50, "work": 10})
	cmd := s.cmd([]string{"FAKE_WORKER_BLOCK=30s"}, "agent", "--pane", "--json", "task")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	records := func() (id string, rec map[string]any) {
		files, _ := filepath.Glob(filepath.Join(s.h.home, "state", "agent", "*.json"))
		for _, f := range files {
			if strings.HasSuffix(f, ".launch.json") {
				continue
			}
			if data, err := os.ReadFile(f); err == nil && json.Unmarshal(data, &rec) == nil {
				return strings.TrimSuffix(filepath.Base(f), ".json"), rec
			}
		}
		return "", nil
	}
	var id string
	for end := time.Now().Add(30 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		var rec map[string]any
		if id, rec = records(); rec != nil && rec["state"] == "running" && rec["claude_pid"] != nil {
			break
		}
		if time.Now().After(end) {
			t.Fatalf("the worker did not start; record %v", rec)
		}
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	for end := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if rec := agentRecordOf(t, s.h, id); rec["state"] == "stopped" && slices.Equal(s.terminated(), []string{"work"}) {
			break
		}
		if time.Now().After(end) {
			t.Fatalf("5 s after the caller was killed the record is %v and TERM went to %v", agentRecordOf(t, s.h, id), s.terminated())
		}
	}
	if calls := s.hcCalls(); with(calls, "rm") || with(calls, "kill") {
		t.Fatalf("hc calls: %q", calls)
	}
}

// When herdr-core does not start the terminal, nothing is left of the run and
// the task runs once, as a background agent, which never runs as the caller.
func TestAgentHcRunFailsFallsBack(t *testing.T) {
	s := newHcPaneSetup(t, map[string]int{"personal": 5, "work": 40})
	r := s.run("", []string{"FAKE_HC_RUN_EXIT=1"}, "agent", "--pane", "--json", "task")
	o := parseOut(t, r)
	if r.code != 0 || o.Account != "work" || o.Pane != "" || o.Result != "done (work)" {
		t.Fatalf("%+v", r)
	}
	if !strings.Contains(r.stderr, "ccam: herdr-core could not start the agent in a Herdr terminal (exit status 1); the agent runs in the background\n") {
		t.Fatalf("stderr: %s", r.stderr)
	}
	calls := s.hcCalls()
	if count(calls, "run") != 1 || with(calls, "rm") || with(calls, "kill") {
		t.Fatalf("hc calls: %q", calls)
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

// A dry run says what would run, where, and starts no terminal.
func TestAgentHcDryRun(t *testing.T) {
	s := newHcPaneSetup(t, map[string]int{"personal": 50, "work": 10})
	r := s.run("", nil, "--dry-run", "agent", "--pane", "x")
	if r.code != 0 || r.stderr != "ccam: the agent would run as work in a Herdr terminal; at its usage limit, as another account\n" || !strings.Contains(r.stdout, "--session-id") {
		t.Fatalf("%+v", r)
	}
	if calls := s.hcCalls(); len(calls) != 0 {
		t.Fatalf("hc calls: %q", calls)
	}
	if accounts, _ := agentRuns(t, s.agentLog); len(accounts) != 0 {
		t.Fatalf("ran as %v", accounts)
	}
}

// herdr wins: in a herdr pane that runs in the Herdr app the worker is a herdr
// pane, and herdr-core is not called.
func TestAgentPaneHerdrWinsOverHc(t *testing.T) {
	s := newHcPaneSetup(t, map[string]int{"personal": 50, "work": 10})
	r := s.run("", s.herdrEnv, "agent", "--pane", "--json", "fix it")
	o := parseOut(t, r)
	if r.code != 0 || o.Pane != "w1:p2" || o.Result != "done: fix it" {
		t.Fatalf("%+v", r)
	}
	if calls := s.calls(); !with(calls, "pane", "split", "w1:p1", "--direction", "right") {
		t.Fatalf("herdr calls: %q", calls)
	}
	if data, err := os.ReadFile(s.hcLog); err == nil {
		t.Fatalf("herdr-core was called: %q", data)
	}
}

// A terminal of the Herdr app that has no herdr-core behind it (ssh from it,
// the app removed) gives --pane no place to run: it is refused with code 2.
func TestAgentPaneNeedsAHost(t *testing.T) {
	s := newHcPaneSetup(t, map[string]int{"personal": 50, "work": 10})
	noApp := "PATH=" + filepath.Join(s.h.home, "bin") + string(os.PathListSeparator) + systemPath
	r := s.run("", []string{noApp}, "agent", "--pane", "fix it")
	if r.code != 2 || r.stderr != "ccam: --pane needs herdr or the Herdr app: run ccam agent from a Claude Code session in a herdr pane or a Herdr app terminal\n" {
		t.Fatalf("%+v", r)
	}
	if calls := s.hcCalls(); len(calls) != 0 {
		t.Fatalf("hc calls: %q", calls)
	}
	if accounts, _ := agentRuns(t, s.agentLog); len(accounts) != 0 {
		t.Fatalf("ran as %v", accounts)
	}
}
