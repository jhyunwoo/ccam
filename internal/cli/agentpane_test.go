package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jhyunwoo/ccam/internal/launcher"
	"github.com/jhyunwoo/ccam/internal/lock"
	"github.com/jhyunwoo/ccam/internal/paths"
	"github.com/jhyunwoo/ccam/internal/transcript"
)

// stubHerdr replaces herdrRun with one that records every call (the args
// after bin) and answers each with out and err.
func stubHerdr(t *testing.T, out string, err error) *[][]string {
	t.Helper()
	var got [][]string
	old := herdrRun
	herdrRun = func(_ context.Context, bin string, args ...string) ([]byte, error) {
		got = append(got, append([]string{bin}, args...))
		return []byte(out), err
	}
	t.Cleanup(func() { herdrRun = old })
	return &got
}

func TestHerdrSplit(t *testing.T) {
	got := stubHerdr(t, `{"result":{"pane":{"pane_id":"w1:p4","workspace_id":"w1"}}}`, nil)
	pane, err := herdrSplit(context.Background(), "/x/herdr", "w1:p1", "right", "/w")
	if err != nil || pane != "w1:p4" {
		t.Fatalf("got %q, %v", pane, err)
	}
	want := [][]string{{"/x/herdr", "pane", "split", "w1:p1", "--direction", "right", "--cwd", "/w", "--no-focus"}}
	if !reflect.DeepEqual(*got, want) {
		t.Fatalf("calls %q, want %q", *got, want)
	}
}

func TestHerdrSplitFailures(t *testing.T) {
	boom := errors.New("exit status 1")
	for _, tt := range []struct {
		name string
		out  string
		err  error
	}{
		{"herdr fails", `{"result":{"pane":{"pane_id":"w1:p4"}}}`, boom},
		{"not json", `noise`, nil},
		{"no pane", `{"result":{}}`, nil},
		{"empty pane id", `{"result":{"pane":{"pane_id":""}}}`, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			stubHerdr(t, tt.out, tt.err)
			if pane, err := herdrSplit(context.Background(), "/x/herdr", "w1:p1", "right", "/w"); err == nil {
				t.Fatalf("got pane %q and no error", pane)
			}
		})
	}
}

func TestHerdrStatus(t *testing.T) {
	for _, tt := range []struct {
		name       string
		out        string
		err        error
		wantStatus string
		wantOK     bool
	}{
		{"blocked claude", `{"result":{"agent":{"agent":"claude","agent_status":"blocked"}}}`, nil, "blocked", true},
		{"working claude", `{"result":{"agent":{"agent":"claude","agent_status":"working","extra":1}}}`, nil, "working", true},
		{"another agent", `{"result":{"agent":{"agent":"codex","agent_status":"idle"}}}`, nil, "", false},
		{"no agent in the pane", `{"result":{"agent":{}}}`, nil, "", false},
		{"not json", `noise`, nil, "", false},
		{"herdr fails", `{"result":{"agent":{"agent":"claude","agent_status":"idle"}}}`, errors.New("exit status 1"), "", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := stubHerdr(t, tt.out, tt.err)
			status, ok := herdrAgentStatus(context.Background(), "/x/herdr", "w1:p4")
			if status != tt.wantStatus || ok != tt.wantOK {
				t.Fatalf("got %q %v, want %q %v", status, ok, tt.wantStatus, tt.wantOK)
			}
			want := [][]string{{"/x/herdr", "agent", "get", "w1:p4"}}
			if !reflect.DeepEqual(*got, want) {
				t.Fatalf("calls %q, want %q", *got, want)
			}
		})
	}
}

func TestHerdrWait(t *testing.T) {
	const idle = `{"result":{"agent":{"agent":"claude","agent_status":"idle"}}}`
	t.Run("default states", func(t *testing.T) {
		got := stubHerdr(t, idle, nil)
		status, err := herdrAgentWait(context.Background(), "/x/herdr", "w1:p4")
		if err != nil || status != "idle" {
			t.Fatalf("got %q, %v", status, err)
		}
		want := [][]string{{"/x/herdr", "agent", "wait", "w1:p4"}}
		if !reflect.DeepEqual(*got, want) {
			t.Fatalf("calls %q, want %q", *got, want)
		}
	})
	t.Run("each wanted state is its own --until", func(t *testing.T) {
		got := stubHerdr(t, idle, nil)
		if _, err := herdrAgentWait(context.Background(), "/x/herdr", "w1:p4", "idle", "done"); err != nil {
			t.Fatal(err)
		}
		want := [][]string{{"/x/herdr", "agent", "wait", "w1:p4", "--until", "idle", "--until", "done"}}
		if !reflect.DeepEqual(*got, want) {
			t.Fatalf("calls %q, want %q", *got, want)
		}
	})
	t.Run("failures", func(t *testing.T) {
		for _, tt := range []struct {
			name string
			out  string
			err  error
		}{
			{"herdr fails", idle, errors.New("exit status 1")},
			{"not json", `noise`, nil},
			{"another agent", `{"result":{"agent":{"agent":"codex","agent_status":"idle"}}}`, nil},
			{"no status", `{"result":{"agent":{"agent":"claude"}}}`, nil},
		} {
			stubHerdr(t, tt.out, tt.err)
			if status, err := herdrAgentWait(context.Background(), "/x/herdr", "w1:p4"); err == nil {
				t.Errorf("%s: got status %q and no error", tt.name, status)
			}
		}
	})
}

func TestHerdrPaneCalls(t *testing.T) {
	ctx := context.Background()
	t.Run("run", func(t *testing.T) {
		got := stubHerdr(t, "", nil)
		if err := herdrPaneRun(ctx, "/x/herdr", "w1:p4", "ccam agent --in-pane s1"); err != nil {
			t.Fatal(err)
		}
		want := [][]string{{"/x/herdr", "pane", "run", "w1:p4", "ccam agent --in-pane s1"}}
		if !reflect.DeepEqual(*got, want) {
			t.Fatalf("calls %q, want %q", *got, want)
		}
	})
	t.Run("run fails", func(t *testing.T) {
		stubHerdr(t, "", errors.New("exit status 1"))
		if err := herdrPaneRun(ctx, "/x/herdr", "w1:p4", "ccam"); err == nil {
			t.Fatal("no error")
		}
	})
	t.Run("close", func(t *testing.T) {
		got := stubHerdr(t, "", nil)
		if err := herdrPaneClose(ctx, "/x/herdr", "w1:p4"); err != nil {
			t.Fatal(err)
		}
		want := [][]string{{"/x/herdr", "pane", "close", "w1:p4"}}
		if !reflect.DeepEqual(*got, want) {
			t.Fatalf("calls %q, want %q", *got, want)
		}
	})
	t.Run("close fails", func(t *testing.T) {
		stubHerdr(t, "", errors.New("exit status 1"))
		if err := herdrPaneClose(ctx, "/x/herdr", "w1:p4"); err == nil {
			t.Fatal("no error")
		}
	})
	t.Run("exists", func(t *testing.T) {
		got := stubHerdr(t, "", nil)
		if !herdrPaneExists(ctx, "/x/herdr", "w1:p4") {
			t.Fatal("an answering herdr says the pane is gone")
		}
		want := [][]string{{"/x/herdr", "pane", "process-info", "--pane", "w1:p4"}}
		if !reflect.DeepEqual(*got, want) {
			t.Fatalf("calls %q, want %q", *got, want)
		}
	})
	t.Run("gone", func(t *testing.T) {
		stubHerdr(t, "", errors.New("exit status 1"))
		if herdrPaneExists(ctx, "/x/herdr", "w1:p4") {
			t.Fatal("a failing process-info says the pane is there")
		}
	})
}

// A pane is free for the next run only when herdr shows its shell as the
// foreground process group (herdr 0.9.5's PaneProcessInfo); a program the
// person started there, an answer without the pids, or an error is not free.
func TestHerdrShellFree(t *testing.T) {
	info := func(fields string) string {
		return `{"id":"1","result":{"type":"pane_process_info","process_info":{"pane_id":"w1:p4"` + fields + `}}}`
	}
	for _, tt := range []struct {
		name string
		out  string
		err  error
		want bool
	}{
		{"shell at its prompt", info(`,"shell_pid":4000,"foreground_process_group_id":4000,"tty":"/dev/ttys004","foreground_processes":[{"pid":4000,"name":"zsh","argv":["-zsh"]}]`), nil, true},
		{"vim in the foreground", info(`,"shell_pid":4000,"foreground_process_group_id":4100,"foreground_processes":[{"pid":4100,"name":"vim","argv":["vim"]}]`), nil, false},
		{"no foreground group", info(`,"shell_pid":4000`), nil, false},
		{"no shell pid", info(`,"foreground_process_group_id":4000`), nil, false},
		{"neither", info(``), nil, false},
		{"not json", `noise`, nil, false},
		{"herdr fails", info(`,"shell_pid":4000,"foreground_process_group_id":4000`), errors.New("exit status 1"), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := stubHerdr(t, tt.out, tt.err)
			if free := herdrShellFree(context.Background(), "/x/herdr", "w1:p4"); free != tt.want {
				t.Fatalf("got %v, want %v", free, tt.want)
			}
			if want := [][]string{{"/x/herdr", "pane", "process-info", "--pane", "w1:p4"}}; !reflect.DeepEqual(*got, want) {
				t.Fatalf("calls %q, want %q", *got, want)
			}
		})
	}
}

func TestHerdrNotify(t *testing.T) {
	got := stubHerdr(t, "", errors.New("exit status 1")) // a failure is not reported
	herdrNotify(context.Background(), "/x/herdr", "ccam: agent on work needs you", "pane w1:p4")
	want := [][]string{{"/x/herdr", "notification", "show", "ccam: agent on work needs you", "--body", "pane w1:p4", "--sound", "request"}}
	if !reflect.DeepEqual(*got, want) {
		t.Fatalf("calls %q, want %q", *got, want)
	}
}

func TestHerdrLabel(t *testing.T) {
	got := stubHerdr(t, "", errors.New("exit status 1")) // a failure is not reported
	herdrLabel(context.Background(), "/x/herdr", "w1:p4", "claude · work · agent")
	if len(*got) != 1 {
		t.Fatalf("calls %q", *got)
	}
	call := (*got)[0]
	if len(call) != 12 {
		t.Fatalf("call %q", call)
	}
	if want := []string{"/x/herdr", "pane", "report-metadata", "w1:p4", "--source", "ccam-agent", "--agent", "claude",
		"--display-agent", "claude · work · agent", "--seq"}; !reflect.DeepEqual(call[:11], want) {
		t.Fatalf("call %q, want it to begin %q", call, want)
	}
	if seq, err := strconv.ParseInt(call[11], 10, 64); err != nil || seq <= 0 {
		t.Fatalf("seq %q is not a positive time", call[11])
	}
}

func TestPaneSplitTarget(t *testing.T) {
	for _, tt := range []struct {
		name          string
		open          []string
		wantTarget    string
		wantDirection string
	}{
		{"no worker panes open", nil, "w1:p1", "right"},
		{"empty list", []string{}, "w1:p1", "right"},
		{"one open", []string{"w1:p4"}, "w1:p4", "down"},
		{"the newest of several", []string{"w1:p4", "w1:p6"}, "w1:p6", "down"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			target, direction := paneSplitTarget("w1:p1", tt.open)
			if target != tt.wantTarget || direction != tt.wantDirection {
				t.Fatalf("got %q %q, want %q %q", target, direction, tt.wantTarget, tt.wantDirection)
			}
		})
	}
}

// paneStep is what the scripted paneWatch shows after one Wait: the status or
// error Wait returns, what Digest, Alive, Limited and Prompted say from then
// on, and how long after waitTurn began it is.
type paneStep struct {
	status     string
	err        error // Wait's error, instead of status
	digest     transcript.Digest
	digestErr  error
	dead       bool // Alive is false
	limited    bool
	unprompted bool // Prompted is false
	at         time.Duration
}

// scriptedPane is a paneWatch that plays steps in order, one per Wait, and
// fails the test when waitTurn waits past the end of the script.
type scriptedPane struct {
	t       *testing.T
	steps   []paneStep
	next    int
	waits   [][]string // the statuses each Wait was given
	blocked int        // calls of Blocked
}

func (p *scriptedPane) step() paneStep { return p.steps[p.next-1] }

func (p *scriptedPane) Wait(until ...string) (string, error) {
	p.waits = append(p.waits, until)
	if p.next >= len(p.steps) {
		p.t.Fatalf("waitTurn waited %d times, the script has %d steps", len(p.waits), len(p.steps))
	}
	p.next++
	s := p.step()
	return s.status, s.err
}

func (p *scriptedPane) Digest() (transcript.Digest, error) {
	return p.step().digest, p.step().digestErr
}
func (p *scriptedPane) Alive() bool    { return !p.step().dead }
func (p *scriptedPane) Limited() bool  { return p.step().limited }
func (p *scriptedPane) Prompted() bool { return !p.step().unprompted }
func (p *scriptedPane) Blocked()       { p.blocked++ }

// now is the time of the step played last: 0 before the first.
func (p *scriptedPane) now() time.Duration {
	if p.next == 0 {
		return 0
	}
	return p.step().at
}

// stubPaneSleep replaces the pause of waitTurn with a recorder, so a test
// neither sleeps nor loses sight of how long waitTurn would have.
func stubPaneSleep(t *testing.T) *[]time.Duration {
	t.Helper()
	var got []time.Duration
	old := paneSleep
	paneSleep = func(d time.Duration) { got = append(got, d) }
	t.Cleanup(func() { paneSleep = old })
	return &got
}

func TestWaitTurn(t *testing.T) {
	answered := func(answer string) transcript.Digest { return transcript.Digest{Answer: answer} }
	unanswered := transcript.Digest{Answer: "old", Unanswered: true}
	interrupted := transcript.Digest{Answer: "half", Interrupted: true}
	boom := errors.New("herdr wait: exit status 1")
	afterBlocked := []string{"working", "idle", "done"}
	pause := 500 * time.Millisecond
	for _, tt := range []struct {
		name        string
		steps       []paneStep
		want        string
		wantBlocked int
		wantWaits   [][]string
		wantSleeps  []time.Duration
	}{
		{
			name:      "an answer ends the turn",
			steps:     []paneStep{{status: "idle", digest: answered("ok")}},
			want:      "ok",
			wantWaits: [][]string{nil},
		},
		{
			name:      "done counts like idle",
			steps:     []paneStep{{status: "done", digest: answered("ok")}},
			want:      "ok",
			wantWaits: [][]string{nil},
		},
		{
			// herdr's idle before the worker took the prompt up.
			name: "idle before the answer is not the end",
			steps: []paneStep{
				{status: "idle", digest: unanswered},
				{status: "idle", digest: answered("ok")},
			},
			want:       "ok",
			wantWaits:  [][]string{nil, nil},
			wantSleeps: []time.Duration{pause},
		},
		{
			// A text the reply goes on from to call a tool.
			name: "a text before a tool call is not the end",
			steps: []paneStep{
				{status: "idle", digest: transcript.Digest{Answer: "Let me look at the parser first", StopReason: "tool_use"}},
				{status: "idle", digest: transcript.Digest{Answer: "fixed", StopReason: "end_turn"}},
			},
			want:       "fixed",
			wantWaits:  [][]string{nil, nil},
			wantSleeps: []time.Duration{pause},
		},
		{
			name: "blocked is told once per spell",
			steps: []paneStep{
				{status: "blocked"},
				{status: "blocked"},
				{status: "idle", digest: answered("ok")},
			},
			want:        "ok",
			wantBlocked: 1,
			wantWaits:   [][]string{nil, afterBlocked, afterBlocked},
		},
		{
			name: "each blocked spell is told",
			steps: []paneStep{
				{status: "blocked"},
				{status: "idle", digest: unanswered},
				{status: "blocked"},
				{status: "idle", digest: answered("ok")},
			},
			want:        "ok",
			wantBlocked: 2,
			wantWaits:   [][]string{nil, afterBlocked, nil, afterBlocked},
			wantSleeps:  []time.Duration{pause},
		},
		{
			// Two permission prompts in one turn, with work between them.
			name: "a second prompt after work is told too",
			steps: []paneStep{
				{status: "blocked"},
				{status: "working"},
				{status: "blocked"},
				{status: "idle", digest: answered("ok")},
			},
			want:        "ok",
			wantBlocked: 2,
			wantWaits:   [][]string{nil, afterBlocked, nil, afterBlocked},
		},
		{
			// A first-run question (trust this folder?) holds the prompt back,
			// and herdr shows idle.
			name: "idle without the prompt is told once, after 20 s",
			steps: []paneStep{
				{status: "idle", digest: unanswered, unprompted: true, at: 10 * time.Second},
				{status: "idle", digest: unanswered, unprompted: true, at: 19 * time.Second},
				{status: "idle", digest: unanswered, unprompted: true, at: 20 * time.Second},
				{status: "idle", digest: unanswered, unprompted: true, at: 40 * time.Second},
				{status: "idle", digest: answered("ok"), at: 41 * time.Second},
			},
			want:        "ok",
			wantBlocked: 1,
			wantWaits:   [][]string{nil, nil, nil, nil, nil},
			wantSleeps:  []time.Duration{pause, pause, pause, pause},
		},
		{
			name: "idle with the prompt taken up is not told",
			steps: []paneStep{
				{status: "idle", digest: unanswered, at: 30 * time.Second},
				{status: "idle", digest: answered("ok"), at: 31 * time.Second},
			},
			want:       "ok",
			wantWaits:  [][]string{nil, nil},
			wantSleeps: []time.Duration{pause},
		},
		{
			name: "an interrupted turn goes on waiting",
			steps: []paneStep{
				{status: "idle", digest: interrupted},
				{status: "idle", digest: answered("fixed")},
			},
			want:       "fixed",
			wantWaits:  [][]string{nil, nil},
			wantSleeps: []time.Duration{pause},
		},
		{
			name:      "a worker that is gone gives its last answer",
			steps:     []paneStep{{status: "idle", digest: unanswered, dead: true}},
			want:      "old",
			wantWaits: [][]string{nil},
		},
		{
			name:      "a worker that is gone before any answer gives none",
			steps:     []paneStep{{status: "blocked", digest: transcript.Digest{}, dead: true}},
			want:      "",
			wantWaits: [][]string{nil},
		},
		{
			// A turn that hit a usage limit ends with a row the digest does
			// not take for an answer.
			name:      "a limit ends the turn",
			steps:     []paneStep{{status: "idle", digest: unanswered, limited: true}},
			want:      "old",
			wantWaits: [][]string{nil},
		},
		{
			name:      "a limit ends the turn with no answer at all",
			steps:     []paneStep{{status: "idle", limited: true}},
			want:      "",
			wantWaits: [][]string{nil},
		},
		{
			// The conversation file is not there before the worker's first row.
			name: "an unreadable conversation is not the end",
			steps: []paneStep{
				{status: "idle", digestErr: errors.New("no such file")},
				{status: "idle", digest: answered("ok")},
			},
			want:       "ok",
			wantWaits:  [][]string{nil, nil},
			wantSleeps: []time.Duration{pause},
		},
		{
			name: "a wait that fails is retried after a second",
			steps: []paneStep{
				{err: boom},
				{err: boom},
				{status: "idle", digest: answered("ok")},
			},
			want:       "ok",
			wantWaits:  [][]string{nil, nil, nil},
			wantSleeps: []time.Duration{time.Second, time.Second},
		},
		{
			name: "a wait that fails keeps the blocked spell",
			steps: []paneStep{
				{status: "blocked"},
				{err: boom},
				{status: "blocked"},
				{status: "idle", digest: answered("ok")},
			},
			want:        "ok",
			wantBlocked: 1,
			wantWaits:   [][]string{nil, afterBlocked, afterBlocked, afterBlocked},
			wantSleeps:  []time.Duration{time.Second},
		},
		{
			name:      "a wait that fails on a worker that is gone gives its last answer",
			steps:     []paneStep{{err: boom, digest: answered("last"), dead: true}},
			want:      "last",
			wantWaits: [][]string{nil},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			sleeps := stubPaneSleep(t)
			p := &scriptedPane{t: t, steps: tt.steps}
			began := time.Now()
			old := clock
			clock = func() time.Time { return began.Add(p.now()) }
			t.Cleanup(func() { clock = old })
			got, err := waitTurn(p)
			if err != nil || got != tt.want {
				t.Fatalf("got %q, %v, want %q", got, err, tt.want)
			}
			if p.blocked != tt.wantBlocked {
				t.Errorf("Blocked called %d times, want %d", p.blocked, tt.wantBlocked)
			}
			if !reflect.DeepEqual(p.waits, tt.wantWaits) {
				t.Errorf("waited for %q, want %q", p.waits, tt.wantWaits)
			}
			if !reflect.DeepEqual(*sleeps, tt.wantSleeps) {
				t.Errorf("paused %v, want %v", *sleeps, tt.wantSleeps)
			}
			if p.next != len(p.steps) {
				t.Errorf("played %d of %d steps", p.next, len(p.steps))
			}
		})
	}
}

// paneWorker is an isolated ccam home with the record of a worker in state
// starting, made now, and the launch file the dispatcher leaves for it.
type paneWorker struct {
	e    *env
	out  *bytes.Buffer // what the pane shows
	id   string
	cwd  string
	args []string
}

func newPaneWorker(t *testing.T) *paneWorker {
	t.Helper()
	t.Setenv(agentEnv, "") // a test run inside an agent must not refuse them all
	// The entry changes folder and sets launcher.Unattended for the rest of its process.
	t.Chdir(t.TempDir())
	t.Cleanup(func() { launcher.Unattended = false })
	e, _ := newTestCLI(t, nil).env()
	w := &paneWorker{e: e, out: &bytes.Buffer{}, id: newSessionID()}
	e.stdout = w.out
	w.cwd, _ = filepath.EvalSymlinks(t.TempDir())
	w.args = []string{"--session-id", w.id, "--", "fix it"}
	w.save(t, agentRecord{Account: "work", Cwd: w.cwd, Transcript: filepath.Join(t.TempDir(), w.id+".jsonl"),
		Title: "fix it", Pane: "w1:p4", State: agentStarting, At: time.Now().UTC()})
	data, _ := json.Marshal(map[string]any{"args": w.args})
	if err := os.WriteFile(agentLaunchPath(e, w.id), data, 0o600); err != nil {
		t.Fatal(err)
	}
	return w
}

func (w *paneWorker) save(t *testing.T, rec agentRecord) {
	t.Helper()
	if err := saveAgentRecord(w.e, w.id, rec); err != nil {
		t.Fatal(err)
	}
}

func (w *paneWorker) record(t *testing.T) agentRecord {
	t.Helper()
	rec, ok := loadAgentRecord(w.e, w.id)
	if !ok {
		t.Fatal("no record")
	}
	return rec
}

// holdLock takes the lock of the worker as the dispatcher holds it while it
// waits; the returned func lets it go.
func (w *paneWorker) holdLock(t *testing.T) (release func()) {
	t.Helper()
	lk, err := lock.TryFlock(agentLockPath(w.e, w.id))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(lk.Unlock)
	return lk.Unlock
}

// stubPaneLaunch replaces the launch of claude with fn and counts its calls,
// so that no claude starts. fn calls pl.OnStart where Run would.
func stubPaneLaunch(t *testing.T, fn func(pl *launcher.Plan) (int, error)) *int {
	t.Helper()
	calls := new(int)
	old := paneLaunch
	paneLaunch = func(pl *launcher.Plan, _ paths.Paths) (int, error) { *calls++; return fn(pl) }
	t.Cleanup(func() { paneLaunch = old })
	return calls
}

// An entry that is not the one the dispatcher just made is refused with an
// error, nothing launched and the record as it was. The launch file, which holds
// the caller's environment, is removed, except when the entry runs inside an
// agent: that is not the entry the file is for.
func TestInPaneRefusals(t *testing.T) {
	for _, tt := range []struct {
		name     string
		state    string
		age      time.Duration
		agent    string // CCAM_AGENT
		want     string
		fileLeft bool // the launch file is still there
	}{
		{"already running", agentRunning, 0, "", "running", false},
		{"ended", agentDone, 0, "", "done", false},
		{"made 61 s ago", agentStarting, 61 * time.Second, "", "ago", false},
		{"inside an agent", agentStarting, 0, "1", agentEnv, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := newPaneWorker(t)
			rec := w.record(t)
			rec.State, rec.At = tt.state, time.Now().UTC().Add(-tt.age)
			w.save(t, rec)
			t.Setenv(agentEnv, tt.agent)
			calls := stubPaneLaunch(t, func(*launcher.Plan) (int, error) { return 0, nil })
			err := runInPane(w.e, w.id)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got %v, want an error with %q", err, tt.want)
			}
			if *calls != 0 {
				t.Fatal("claude was launched")
			}
			if _, err := os.Stat(agentLaunchPath(w.e, w.id)); (err == nil) != tt.fileLeft {
				t.Fatalf("launch file left: %v (%v), want %v", err == nil, err, tt.fileLeft)
			}
			if got := w.record(t); got.State != tt.state || got.PID != 0 || w.out.Len() != 0 {
				t.Fatalf("record %+v, output %q", got, w.out.String())
			}
		})
	}
	t.Run("no record", func(t *testing.T) {
		w := newPaneWorker(t)
		calls := stubPaneLaunch(t, func(*launcher.Plan) (int, error) { return 0, nil })
		if err := runInPane(w.e, newSessionID()); err == nil || *calls != 0 {
			t.Fatalf("got %v, %d launches", err, *calls)
		}
		// The record is gone but the launch file is not.
		if err := os.Remove(filepath.Join(agentDir(w.e), w.id+".json")); err != nil {
			t.Fatal(err)
		}
		if err := runInPane(w.e, w.id); err == nil || *calls != 0 {
			t.Fatalf("got %v, %d launches", err, *calls)
		}
		if _, err := os.Stat(agentLaunchPath(w.e, w.id)); err == nil {
			t.Fatal("the launch file is left")
		}
	})
	t.Run("not a session id", func(t *testing.T) {
		w := newPaneWorker(t)
		// agentLaunchPath(e, "../stray") is outside the agent folder: not for the entry to remove.
		stray := agentLaunchPath(w.e, "../stray")
		if err := os.WriteFile(stray, []byte("{}"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := runInPane(w.e, "../stray"); err == nil {
			t.Fatal("refused nothing")
		}
		if _, err := os.Stat(stray); err != nil {
			t.Fatalf("the entry removed a file outside the agent folder: %v", err)
		}
	})
}

// The entry marks the record running with its own pid before claude starts,
// and starts the worker as the record's account with the launch file's args,
// CCAM_AGENT=1, and no question about a session in the folder. The launch
// file is gone, and claude's pid is in the record once it runs.
func TestInPaneRunsTheWorker(t *testing.T) {
	w := newPaneWorker(t)
	w.holdLock(t)
	var before agentRecord
	var plan *launcher.Plan
	var unattended, launchFileLeft bool
	var cwd string
	stubPaneLaunch(t, func(pl *launcher.Plan) (int, error) {
		before, plan, unattended = w.record(t), pl, launcher.Unattended
		_, err := os.Stat(agentLaunchPath(w.e, w.id))
		launchFileLeft = err == nil
		cwd, _ = os.Getwd()
		pl.OnStart(4242)
		return 0, nil
	})
	if err := runInPane(w.e, w.id); err != nil {
		t.Fatal(err)
	}
	if before.State != agentRunning || before.PID != os.Getpid() || before.ClaudePID != 0 {
		t.Fatalf("record at launch: %+v", before)
	}
	if plan.Profile.Name != "work" || !reflect.DeepEqual(plan.UserArgs, w.args) {
		t.Fatalf("plan: %s %q", plan.Profile.Name, plan.UserArgs)
	}
	agentEnvSet := false
	for _, v := range plan.Env {
		agentEnvSet = agentEnvSet || v == agentEnv+"=1"
	}
	if !agentEnvSet || !unattended || launchFileLeft || cwd != w.cwd {
		t.Fatalf("CCAM_AGENT=1 %v, unattended %v, launch file left %v, folder %q", agentEnvSet, unattended, launchFileLeft, cwd)
	}
	if got := w.record(t); got.ClaudePID != 4242 || got.PID != os.Getpid() {
		t.Fatalf("record after the start: %+v", got)
	}
}

// What the pane shows once claude has exited is the state the dispatcher
// saved, and the conversation's last reply with nothing in it that drives
// the terminal.
func TestInPanePrintsTheOutcome(t *testing.T) {
	w := newPaneWorker(t)
	w.holdLock(t)
	rec := w.record(t)
	row := `{"type":"assistant","message":{"role":"assistant","content":[{"type":"text","text":"fixed it\n\u001b[31mred\u001b[0m\nsecond line"}]}}`
	if err := os.WriteFile(rec.Transcript, []byte(row+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stubPaneLaunch(t, func(pl *launcher.Plan) (int, error) {
		pl.OnStart(4242)
		done := w.record(t)
		done.State, done.Ended = agentDone, time.Now().UTC() // the dispatcher ends it before it sends TERM
		w.save(t, done)
		return 143, nil
	})
	if err := runInPane(w.e, w.id); err != nil {
		t.Fatal(err)
	}
	want := "ccam: agent done as work; session " + w.id + "\nfixed it\n[31mred[0m\nsecond line\n"
	if got := w.out.String(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// A conversation with no reply shows the state line alone; claude that
// cannot start ends the record as failed, and the entry says why.
func TestInPaneWithoutAReplyAndWithoutClaude(t *testing.T) {
	w := newPaneWorker(t)
	w.holdLock(t)
	stubPaneLaunch(t, func(pl *launcher.Plan) (int, error) {
		pl.OnStart(4242)
		done := w.record(t)
		done.State = agentFailed
		w.save(t, done)
		return 1, nil
	})
	if err := runInPane(w.e, w.id); err != nil {
		t.Fatal(err)
	}
	if want := "ccam: agent failed as work; session " + w.id + "\n"; w.out.String() != want {
		t.Fatalf("got %q, want %q", w.out.String(), want)
	}

	w = newPaneWorker(t)
	w.holdLock(t)
	boom := errors.New("fork/exec claude: no such file")
	stubPaneLaunch(t, func(*launcher.Plan) (int, error) { return 0, boom })
	if err := runInPane(w.e, w.id); !errors.Is(err, boom) {
		t.Fatalf("got %v", err)
	}
	if got := w.record(t); got.State != agentFailed || got.Ended.IsZero() || w.out.Len() != 0 {
		t.Fatalf("record %+v, output %q", got, w.out.String())
	}
}

// The entry for a worker that is not set up (no launch file, an account
// that is gone) ends its record as failed instead of leaving it running.
func TestInPaneFailsTheRecordWhenItCannotLaunch(t *testing.T) {
	calls := stubPaneLaunch(t, func(*launcher.Plan) (int, error) { return 0, nil })
	w := newPaneWorker(t)
	if err := os.Remove(agentLaunchPath(w.e, w.id)); err != nil {
		t.Fatal(err)
	}
	if err := runInPane(w.e, w.id); err == nil || w.record(t).State != agentFailed {
		t.Fatalf("no launch file: %v, %+v", err, w.record(t))
	}
	w = newPaneWorker(t)
	rec := w.record(t)
	rec.Account = "gone"
	w.save(t, rec)
	if err := runInPane(w.e, w.id); err == nil || w.record(t).State != agentFailed {
		t.Fatalf("no account: %v, %+v", err, w.record(t))
	}
	if *calls != 0 {
		t.Fatal("claude was launched")
	}
}

// --in-pane is not in the help, takes no task and no other option, and runs
// the same entry (so inside an agent it refuses).
func TestInPaneFlag(t *testing.T) {
	c := newTestCLI(t, nil)
	if out, _, code := c.run("", "agent", "--help"); code != 0 || strings.Contains(out, "in-pane") {
		t.Fatalf("help: %d, in-pane shown: %v", code, strings.Contains(out, "in-pane"))
	}
	id := newSessionID()
	for _, args := range [][]string{{"agent", "--in-pane", id, "a task"}, {"agent", "--in-pane", id, "--model", "opus"}, {"agent", "--in-pane", id, "--list"}} {
		if _, errOut, code := c.run("", args...); code != 1 || !strings.Contains(errOut, "--in-pane takes nothing else") {
			t.Fatalf("%q: %d %q", args, code, errOut)
		}
	}
	t.Setenv(agentEnv, "1")
	calls := stubPaneLaunch(t, func(*launcher.Plan) (int, error) { return 0, nil })
	if _, errOut, code := c.run("", "agent", "--in-pane", id); code != 1 || !strings.Contains(errOut, agentEnv) || *calls != 0 {
		t.Fatalf("inside an agent: %d %q, %d launches", code, errOut, *calls)
	}
}

// A usage limit ends the dispatcher's turn only when it came in that turn: the
// conversation of a follow-up holds the limits of earlier ones.
func TestHerdrWorkerLimited(t *testing.T) {
	w := newPaneWorker(t)
	rec := w.record(t)
	at := time.Now().UTC()
	row := fmt.Sprintf(`{"isSidechain":false,"type":"assistant","timestamp":%q,"message":{"model":"<synthetic>","role":"assistant","type":"message",`+
		`"content":[{"type":"text","text":"You've hit your session limit"}]},"apiError":"usage_limit_reached","apiErrorParams":{"rate_limit_info":`+
		`{"status":"rejected","resetsAt":%d,"rateLimitType":"five_hour"}},"error":"rate_limit","isApiErrorMessage":true,"apiErrorStatus":429}`,
		at.Format(time.RFC3339Nano), at.Add(time.Hour).Unix())
	if err := os.WriteFile(rec.Transcript, []byte(row+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	hw := &herdrWorker{a: &agentRun{e: w.e}, id: w.id, rec: rec, start: at.Add(-time.Second)}
	if !hw.Limited() {
		t.Fatal("a limit of this turn does not count")
	}
	hw.start = at.Add(time.Millisecond)
	if hw.Limited() {
		t.Fatal("a limit of an earlier turn counts")
	}
}

// A pane is busy while the entry of any run in it still runs, whichever run
// the follow-up names.
func TestPaneBusy(t *testing.T) {
	w := newPaneWorker(t)
	rec := w.record(t) // in w1:p4, with no entry yet
	if paneBusy(w.e, "w1:p4") {
		t.Fatal("busy with no entry")
	}
	rec.State, rec.PID = agentRunning, os.Getpid()
	if err := saveAgentRecord(w.e, newSessionID(), rec); err != nil {
		t.Fatal(err)
	}
	if !paneBusy(w.e, "w1:p4") || paneBusy(w.e, "w1:p5") {
		t.Fatal("a running entry does not make its pane busy, or another one")
	}
}

// A run that goes on from another conversation starts with a copy of it,
// which ends in the earlier turn's answer: that is no answer of this run's,
// whether the worker goes on to answer its own prompt or ends first.
func TestHerdrWorkerCopiedHistory(t *testing.T) {
	w := newPaneWorker(t)
	rec := w.record(t)
	prompt := func(text string) string {
		return `{"type":"user","message":{"role":"user","content":"` + text + `"},"timestamp":"2026-12-14T10:00:00Z"}`
	}
	reply := func(text string) string {
		return `{"type":"assistant","message":{"role":"assistant","content":[{"type":"text","text":"` + text + `"}]},"timestamp":"2026-12-14T10:00:01Z"}`
	}
	history := prompt("first") + "\n" + reply("old answer") + "\n"
	from := filepath.Join(t.TempDir(), "from.jsonl")
	for _, path := range []string{from, rec.Transcript} {
		if err := os.WriteFile(path, []byte(history), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	stubHerdr(t, `{"result":{"agent":{"agent":"claude","agent_status":"idle"}}}`, nil)
	worker := func(ctx context.Context) *herdrWorker {
		return &herdrWorker{a: &agentRun{e: w.e}, host: herdrHost{}, id: w.id, rec: rec, ctx: ctx, prompts: priorPrompts(from)}
	}

	if d, err := worker(context.Background()).Digest(); err != nil || d.Answer != "" || !d.Unanswered {
		t.Fatalf("the copied history reads as an answer: %+v %v", d, err)
	}
	// Ended before it wrote its prompt: no answer.
	ended, cancel := context.WithCancel(context.Background())
	cancel()
	if got, _ := waitTurn(worker(ended)); got != "" {
		t.Fatalf("a worker that ended first answered %q", got)
	}
	// Idle before it wrote its prompt, then it answers it: that answer.
	old := paneSleep
	t.Cleanup(func() { paneSleep = old })
	paneSleep = func(time.Duration) {
		f, err := os.OpenFile(rec.Transcript, os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if _, err := f.WriteString(prompt("again") + "\n" + reply("new answer") + "\n"); err != nil {
			t.Fatal(err)
		}
		paneSleep = func(time.Duration) {}
	}
	if got, _ := waitTurn(worker(context.Background())); got != "new answer" {
		t.Fatalf("got %q, want this run's answer", got)
	}
}
