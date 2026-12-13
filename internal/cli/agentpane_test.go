package cli

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"testing"
	"time"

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
// error Wait returns, and what Digest, Alive and Limited say from then on.
type paneStep struct {
	status    string
	err       error // Wait's error, instead of status
	digest    transcript.Digest
	digestErr error
	dead      bool // Alive is false
	limited   bool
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
func (p *scriptedPane) Alive() bool   { return !p.step().dead }
func (p *scriptedPane) Limited() bool { return p.step().limited }
func (p *scriptedPane) Blocked()      { p.blocked++ }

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
	both := []string{"idle", "done"}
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
			wantSleeps: []time.Duration{500 * time.Millisecond},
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
			wantWaits:   [][]string{nil, both, both},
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
			wantWaits:   [][]string{nil, both, nil, both},
			wantSleeps:  []time.Duration{500 * time.Millisecond},
		},
		{
			name: "an interrupted turn goes on waiting",
			steps: []paneStep{
				{status: "idle", digest: interrupted},
				{status: "idle", digest: answered("fixed")},
			},
			want:       "fixed",
			wantWaits:  [][]string{nil, nil},
			wantSleeps: []time.Duration{500 * time.Millisecond},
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
			wantSleeps: []time.Duration{500 * time.Millisecond},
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
			wantWaits:   [][]string{nil, both, both, both},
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
