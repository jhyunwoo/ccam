package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/lock"
)

// fakePaneHost is a paneHost that records what the worker asks of it, so that
// the generic part of a pane run is tested apart from any real host.
type fakePaneHost struct {
	calls   []string
	out     *bytes.Buffer // where notify writes, to show its order against the waiting line
	startFn func(w *herdrWorker) error
	seen    bool // status answers
}

func (f *fakePaneHost) note(format string, args ...any) {
	f.calls = append(f.calls, fmt.Sprintf(format, args...))
}

func (f *fakePaneHost) at(place string) string { return "spot " + place }
func (f *fakePaneHost) dryRun() string         { return "a fake spot" }
func (f *fakePaneHost) start(w *herdrWorker) error {
	f.note("start")
	return f.startFn(w)
}
func (f *fakePaneHost) notTaken() error { f.note("notTaken"); return errors.New("not taken") }
func (f *fakePaneHost) status(_ context.Context, place string) (string, bool) {
	f.note("status %s", place)
	return "idle", f.seen
}
func (f *fakePaneHost) wait(_ context.Context, place string, until ...string) (string, error) {
	f.note("wait %s %v", place, until)
	return "idle", nil
}
func (f *fakePaneHost) announce(_ context.Context, _ *herdrWorker, who string) {
	f.note("announce %s", who)
}
func (f *fakePaneHost) notify(_ context.Context, _ *herdrWorker) {
	f.note("notify")
	if f.out != nil {
		f.out.WriteString("[notify]")
	}
}
func (f *fakePaneHost) discard(place string) { f.note("discard %s", place) }
func (f *fakePaneHost) entryFailed(place string) error {
	f.note("entryFailed %s", place)
	return errors.New("entry failed")
}
func (f *fakePaneHost) unseen(place string) error {
	f.note("unseen %s", place)
	return errors.New("unseen")
}
func (f *fakePaneHost) ended(_ *herdrWorker, state string)   { f.note("ended %s", state) }
func (f *fakePaneHost) followUp(*env, string) string         { return "" }
func (f *fakePaneHost) afterLimit(*herdrWorker, bool) string { return "" }

// newHostWorker is a worker on host, over the record newPaneWorker made, with
// stderr captured.
func newHostWorker(t *testing.T, host paneHost) (*herdrWorker, *paneWorker, *bytes.Buffer) {
	t.Helper()
	pw := newPaneWorker(t)
	errb := &bytes.Buffer{}
	pw.e.stderr = errb
	hw := &herdrWorker{a: &agentRun{e: pw.e}, host: host, id: pw.id, rec: pw.record(t), ctx: context.Background()}
	// A worker that open started holds the agent's lock until it ends; on
	// Windows an open lock file would keep the test's folder from going.
	t.Cleanup(func() {
		if hw.lk != nil {
			hw.lk.Unlock()
		}
	})
	return hw, pw, errb
}

// setState is what the entry does to the record once it has taken it.
func (w *paneWorker) setState(t *testing.T, state string) {
	t.Helper()
	rec := w.record(t)
	rec.State = state
	w.save(t, rec)
}

// A host that could not start the worker leaves nothing of the run: the record,
// launch file and lock go, and the place goes too when this run opened it.
func TestOpenDiscardsARunTheHostDidNotStart(t *testing.T) {
	for _, tt := range []struct {
		name       string
		opened     bool
		wantCalls  []string
		wantReason string
	}{
		{"place opened", true, []string{"start", "discard w1:p9"}, "boom"},
		{"nothing opened", false, []string{"start"}, "boom"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			host := &fakePaneHost{}
			hw, pw, _ := newHostWorker(t, host)
			host.startFn = func(w *herdrWorker) error {
				if tt.opened {
					w.pane, w.opened = "w1:p9", true
				}
				_ = w.save(agentStarting, "")
				return errors.New("boom")
			}
			err := hw.open(nil)
			var ns paneNotStarted
			if !errors.As(err, &ns) || ns.why != tt.wantReason {
				t.Fatalf("got %v, want a paneNotStarted of %q", err, tt.wantReason)
			}
			if !reflect.DeepEqual(host.calls, tt.wantCalls) {
				t.Fatalf("host calls %q, want %q", host.calls, tt.wantCalls)
			}
			if _, ok := loadAgentRecord(pw.e, pw.id); ok {
				t.Fatal("the record of a run that did not start is left")
			}
			if _, err := os.Stat(agentLaunchPath(pw.e, pw.id)); !os.IsNotExist(err) {
				t.Fatalf("the launch file is left: %v", err)
			}
			lk, err := lock.TryFlock(agentLockPath(pw.e, pw.id))
			if err != nil {
				t.Fatalf("the lock is held: %v", err)
			}
			lk.Unlock()
		})
	}
}

// The launch file is written before the host starts the worker, since the
// entry reads it at once.
func TestOpenWritesTheLaunchFileBeforeTheHostStarts(t *testing.T) {
	host := &fakePaneHost{}
	hw, pw, _ := newHostWorker(t, host)
	if err := os.Remove(agentLaunchPath(pw.e, pw.id)); err != nil {
		t.Fatal(err)
	}
	var seen bool
	host.startFn = func(w *herdrWorker) error {
		_, err := os.Stat(agentLaunchPath(pw.e, pw.id))
		seen = err == nil
		return errors.New("stop here")
	}
	_ = hw.open([]string{"--", "fix it"})
	if !seen {
		t.Fatal("the launch file was not there when the host started")
	}
}

// A worker the host never saw: when the entry itself failed (state failed) the
// place stays and the host says so; otherwise the host says it never saw
// Claude Code. Either way the record ends failed.
func TestOpenWhenTheHostNeverSawClaude(t *testing.T) {
	for _, tt := range []struct {
		name      string
		state     string
		wantCalls []string
		wantErr   string
	}{
		{"entry failed", agentFailed, []string{"start", "ended failed", "entryFailed w1:p9"}, "entry failed"},
		{"claude not seen", agentDone, []string{"start", "ended failed", "unseen w1:p9"}, "unseen"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			host := &fakePaneHost{}
			hw, pw, _ := newHostWorker(t, host)
			host.startFn = func(w *herdrWorker) error {
				w.pane, w.opened = "w1:p9", true
				_ = w.save(agentStarting, "")
				pw.setState(t, tt.state)
				return nil
			}
			err := hw.open(nil)
			if err == nil || err.Error() != tt.wantErr {
				t.Fatalf("got %v, want %q", err, tt.wantErr)
			}
			// The record ends, and the host hears of it, before the host closes anything.
			if !reflect.DeepEqual(host.calls, tt.wantCalls) {
				t.Fatalf("host calls %q, want %q", host.calls, tt.wantCalls)
			}
			if rec := pw.record(t); rec.State != agentFailed {
				t.Fatalf("record state %q, want failed", rec.State)
			}
		})
	}
}

// Once the host sees Claude Code, it names the worker and says where it runs,
// with the caller's own account marked as such.
func TestOpenAnnouncesOnceSeen(t *testing.T) {
	for _, tt := range []struct {
		name   string
		caller *config.Profile
		who    string
	}{
		{"another account", &config.Profile{Name: "personal"}, "announce work"},
		{"the caller's account", &config.Profile{Name: "work"}, "announce work (this session's account)"},
		{"no caller", nil, "announce work"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			host := &fakePaneHost{seen: true}
			hw, pw, _ := newHostWorker(t, host)
			hw.a.caller = tt.caller
			host.startFn = func(w *herdrWorker) error {
				w.pane = "w1:p9"
				_ = w.save(agentStarting, "")
				pw.setState(t, agentRunning)
				return nil
			}
			if err := hw.open(nil); err != nil {
				t.Fatal(err)
			}
			if want := []string{"start", "status w1:p9", tt.who}; !reflect.DeepEqual(host.calls, want) {
				t.Fatalf("host calls %q, want %q", host.calls, want)
			}
		})
	}
}

// The turn's start is set by the time the host starts the worker.
func TestOpenSetsTheTurnStartBeforeTheHostStarts(t *testing.T) {
	host := &fakePaneHost{}
	hw, _, _ := newHostWorker(t, host)
	host.startFn = func(w *herdrWorker) error {
		if w.start.IsZero() {
			t.Error("the turn's start is not set when the host starts the worker")
		}
		return errors.New("stop here")
	}
	_ = hw.open(nil)
}

// The person is told through the host first (a notification, where the host has
// one), then ccam says where the worker waits in the host's words.
func TestBlockedNotifiesThenNamesThePlace(t *testing.T) {
	out := &bytes.Buffer{}
	host := &fakePaneHost{out: out}
	hw, pw, _ := newHostWorker(t, host)
	pw.e.stderr = out
	hw.pane = "w1:p9"
	hw.Blocked()
	if want := "[notify]ccam: the agent in spot w1:p9 is waiting for you\n"; out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}

// Waiting goes to the host, about the worker's place.
func TestWorkerWaitAsksTheHost(t *testing.T) {
	host := &fakePaneHost{}
	hw, _, _ := newHostWorker(t, host)
	hw.pane = "w1:p9"
	if status, err := hw.Wait("idle", "done"); err != nil || status != "idle" {
		t.Fatalf("got %q, %v", status, err)
	}
	if want := []string{"wait w1:p9 [idle done]"}; !reflect.DeepEqual(host.calls, want) {
		t.Fatalf("host calls %q, want %q", host.calls, want)
	}
}

// The host hears how each run ended, after the record says so.
func TestEndTellsTheHost(t *testing.T) {
	host := &fakePaneHost{}
	hw, pw, _ := newHostWorker(t, host)
	hw.end(agentMoved, "other")
	if want := []string{"ended moved"}; !reflect.DeepEqual(host.calls, want) {
		t.Fatalf("host calls %q, want %q", host.calls, want)
	}
	if rec := pw.record(t); rec.State != agentMoved || rec.MovedTo != "other" {
		t.Fatalf("record %+v", rec)
	}
}

// herdr's wording, which the e2e tests pin through the binary, and what each
// of its answers does to herdr.
func TestHerdrHostWords(t *testing.T) {
	var h paneHost = herdrHost{bin: "/x/herdr", callerPane: "w1:p1"}
	if got := h.at("w1:p4"); got != "pane w1:p4" {
		t.Errorf("at: %q", got)
	}
	if got := h.dryRun(); got != "a herdr pane" {
		t.Errorf("dryRun: %q", got)
	}
	if got := h.notTaken().Error(); got != "the herdr pane did not start ccam (is ccam on the PATH of your shell?)" {
		t.Errorf("notTaken: %q", got)
	}
	got := stubHerdr(t, "", nil)
	if err := h.entryFailed("w1:p4"); err == nil || err.Error() != "the agent's ccam in pane w1:p4 failed; see the pane" {
		t.Errorf("entryFailed: %v", err)
	}
	if len(*got) != 0 {
		t.Errorf("entryFailed asked herdr: %q (the pane stays)", *got)
	}
	err := h.unseen("w1:p4")
	if err == nil || err.Error() != "herdr did not see the agent's Claude Code start in pane w1:p4, so ccam stopped it" {
		t.Errorf("unseen: %v", err)
	}
	if want := [][]string{{"/x/herdr", "pane", "close", "w1:p4"}}; !reflect.DeepEqual(*got, want) {
		t.Errorf("unseen asked herdr %q, want %q", *got, want)
	}
}

func TestHerdrHostDiscardClosesThePane(t *testing.T) {
	got := stubHerdr(t, "", errors.New("exit status 1")) // a pane that does not close is not reported
	herdrHost{bin: "/x/herdr"}.discard("w1:p4")
	if want := [][]string{{"/x/herdr", "pane", "close", "w1:p4"}}; !reflect.DeepEqual(*got, want) {
		t.Fatalf("calls %q, want %q", *got, want)
	}
}

func TestHerdrHostStatusAndWait(t *testing.T) {
	h := herdrHost{bin: "/x/herdr"}
	got := stubHerdr(t, `{"result":{"agent":{"agent":"claude","agent_status":"blocked"}}}`, nil)
	if status, ok := h.status(context.Background(), "w1:p4"); !ok || status != "blocked" {
		t.Fatalf("status %q, %v", status, ok)
	}
	if status, err := h.wait(context.Background(), "w1:p4", "idle", "done"); err != nil || status != "blocked" {
		t.Fatalf("wait %q, %v", status, err)
	}
	want := [][]string{
		{"/x/herdr", "agent", "get", "w1:p4"},
		{"/x/herdr", "agent", "wait", "w1:p4", "--until", "idle", "--until", "done"},
	}
	if !reflect.DeepEqual(*got, want) {
		t.Fatalf("calls %q, want %q", *got, want)
	}
}

// A worker names itself in the herdr sidebar and tells the person where it runs.
func TestHerdrHostAnnounce(t *testing.T) {
	hw, _, errb := newHostWorker(t, herdrHost{bin: "/x/herdr"})
	hw.pane = "w1:p4"
	got := stubHerdr(t, "", nil)
	herdrHost{bin: "/x/herdr"}.announce(context.Background(), hw, "work (this session's account)")
	if want := "ccam: agent runs as work (this session's account) in herdr pane w1:p4; session " + hw.id + "\n"; errb.String() != want {
		t.Fatalf("got %q, want %q", errb.String(), want)
	}
	if len(*got) != 1 || (*got)[0][1] != "pane" || (*got)[0][2] != "report-metadata" || (*got)[0][3] != "w1:p4" || (*got)[0][9] != "claude · work · agent" {
		t.Fatalf("calls %q", *got)
	}
}

func TestHerdrHostNotify(t *testing.T) {
	hw, _, _ := newHostWorker(t, herdrHost{bin: "/x/herdr"})
	hw.pane = "w1:p4"
	got := stubHerdr(t, "", nil)
	herdrHost{bin: "/x/herdr"}.notify(context.Background(), hw)
	want := [][]string{{"/x/herdr", "notification", "show", "ccam: agent on work needs you", "--body", "pane w1:p4", "--sound", "request"}}
	if !reflect.DeepEqual(*got, want) {
		t.Fatalf("calls %q, want %q", *got, want)
	}
}

// With no pane to reuse herdr splits one off the caller's pane and types the
// entry into it; with one, it only types.
func TestHerdrHostStart(t *testing.T) {
	split := `{"result":{"pane":{"pane_id":"w1:p5"}}}`
	t.Run("new pane", func(t *testing.T) {
		h := herdrHost{bin: "/x/herdr", callerPane: "w1:p1"}
		hw, pw, _ := newHostWorker(t, h)
		got := stubHerdr(t, split, nil)
		if err := h.start(hw); err != nil {
			t.Fatal(err)
		}
		want := [][]string{
			{"/x/herdr", "pane", "split", "w1:p1", "--direction", "right", "--cwd", hw.rec.Cwd, "--no-focus"},
			{"/x/herdr", "pane", "run", "w1:p5", "ccam agent --in-pane " + hw.id},
		}
		if !reflect.DeepEqual(*got, want) {
			t.Fatalf("calls %q, want %q", *got, want)
		}
		if hw.pane != "w1:p5" || !hw.opened {
			t.Fatalf("pane %q, opened %v", hw.pane, hw.opened)
		}
		if rec := pw.record(t); rec.State != agentStarting || rec.Pane != "w1:p5" {
			t.Fatalf("record %+v", rec)
		}
	})
	t.Run("reused pane", func(t *testing.T) {
		h := herdrHost{bin: "/x/herdr", callerPane: "w1:p1"}
		hw, pw, _ := newHostWorker(t, h)
		hw.pane = "w1:p4"
		got := stubHerdr(t, "", nil)
		if err := h.start(hw); err != nil {
			t.Fatal(err)
		}
		want := [][]string{{"/x/herdr", "pane", "run", "w1:p4", "ccam agent --in-pane " + hw.id}}
		if !reflect.DeepEqual(*got, want) {
			t.Fatalf("calls %q, want %q", *got, want)
		}
		if hw.pane != "w1:p4" || hw.opened {
			t.Fatalf("pane %q, opened %v", hw.pane, hw.opened)
		}
		if rec := pw.record(t); rec.State != agentStarting || rec.Pane != "w1:p4" {
			t.Fatalf("record %+v", rec)
		}
	})
	t.Run("split fails", func(t *testing.T) {
		h := herdrHost{bin: "/x/herdr", callerPane: "w1:p1"}
		hw, _, _ := newHostWorker(t, h)
		stubHerdr(t, "", errors.New("exit status 1"))
		err := h.start(hw)
		if err == nil || err.Error() != "herdr could not open a pane for the agent (exit status 1)" {
			t.Fatalf("got %v", err)
		}
		if hw.pane != "" || hw.opened {
			t.Fatalf("pane %q, opened %v", hw.pane, hw.opened)
		}
	})
	t.Run("entry cannot be typed", func(t *testing.T) {
		h := herdrHost{bin: "/x/herdr", callerPane: "w1:p1"}
		hw, _, _ := newHostWorker(t, h)
		hw.pane = "w1:p4"
		stubHerdr(t, "", errors.New("exit status 1"))
		err := h.start(hw)
		if err == nil || err.Error() != "herdr could not start the agent in a pane (exit status 1)" {
			t.Fatalf("got %v", err)
		}
	})
}

// A pane is for the next run only while herdr shows its shell at the prompt,
// and not after a wait, when the person may have used it meanwhile.
func TestHerdrHostAfterLimit(t *testing.T) {
	free := `{"result":{"process_info":{"shell_pid":4000,"foreground_process_group_id":4000}}}`
	busy := `{"result":{"process_info":{"shell_pid":4000,"foreground_process_group_id":4100}}}`
	for _, tt := range []struct {
		name   string
		out    string
		waited bool
		want   string
	}{
		{"shell back", free, false, "w1:p4"},
		{"after a wait", free, true, ""},
		{"person's program in it", busy, false, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			stubHerdr(t, tt.out, nil)
			hw := &herdrWorker{pane: "w1:p4"}
			// Unless it waited, a busy pane is polled for paneShellWait (2 s) before
			// the answer is "": the "person's program" case takes that long.
			if got := (herdrHost{bin: "/x/herdr"}).afterLimit(hw, tt.waited); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// A follow-up goes into the pane of the run it follows only when no entry runs
// in it and herdr shows its shell free.
func TestHerdrHostFollowUp(t *testing.T) {
	free := `{"result":{"process_info":{"shell_pid":4000,"foreground_process_group_id":4000}}}`
	pw := newPaneWorker(t) // a record in w1:p4 with no entry
	h := herdrHost{bin: "/x/herdr"}
	stubHerdr(t, free, nil)
	if got := h.followUp(pw.e, pw.id); got != "w1:p4" {
		t.Fatalf("got %q, want the pane of the run it follows", got)
	}
	if got := h.followUp(pw.e, "no-such-run"); got != "" {
		t.Fatalf("got %q for a run with no record", got)
	}
	rec := pw.record(t)
	rec.State, rec.PID = agentRunning, os.Getpid()
	if err := saveAgentRecord(pw.e, newSessionID(), rec); err != nil {
		t.Fatal(err)
	}
	if got := h.followUp(pw.e, pw.id); got != "" {
		t.Fatalf("got %q although an entry runs in it", got)
	}
}
