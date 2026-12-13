//go:build !windows

package cli

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/jhyunwoo/ccam/internal/launcher"
	"github.com/jhyunwoo/ccam/internal/lock"
)

// stubPaneTick makes the entry look at its dispatcher every d.
func stubPaneTick(t *testing.T, d time.Duration) {
	t.Helper()
	old := paneTick
	paneTick = d
	t.Cleanup(func() { paneTick = old })
}

// stubClaudeProcess replaces the launch of claude with a real process that
// sleeps for seconds, started the way Run starts claude (pl.OnStart gets its
// pid) after before, if any, has run. The result is the signal that ended the
// process, or 0 when it ended on its own.
func stubClaudeProcess(t *testing.T, seconds string, before func()) *syscall.Signal {
	t.Helper()
	sleep, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip("no sleep:", err)
	}
	var ended syscall.Signal
	stubPaneLaunch(t, func(pl *launcher.Plan) (int, error) {
		if before != nil {
			before()
		}
		cmd := exec.Command(sleep, seconds)
		if err := cmd.Start(); err != nil {
			return 0, err
		}
		stop := time.AfterFunc(10*time.Second, func() { _ = cmd.Process.Kill() }) // a watcher that never acts
		defer stop.Stop()
		pl.OnStart(cmd.Process.Pid)
		var ee *exec.ExitError
		if err := cmd.Wait(); errors.As(err, &ee) {
			ended = ee.Sys().(syscall.WaitStatus).Signal()
		}
		return 0, nil
	})
	return &ended
}

// When the dispatcher's lock is free while the record still says running, the
// dispatcher is gone: the entry sends TERM to claude and saves the record as
// stopped, which the pane then shows. The lock is not kept.
func TestInPaneStopsAWorkerWhoseDispatcherIsGone(t *testing.T) {
	w := newPaneWorker(t)
	stubPaneTick(t, 10*time.Millisecond)
	ended := stubClaudeProcess(t, "30", nil)
	if err := runInPane(w.e, w.id); err != nil {
		t.Fatal(err)
	}
	if *ended != syscall.SIGTERM {
		t.Fatalf("claude ended with signal %v, want TERM", *ended)
	}
	if got := w.record(t); got.State != agentStopped || got.Ended.IsZero() || got.ClaudePID == 0 {
		t.Fatalf("record %+v", got)
	}
	if want := "ccam: agent stopped as work; session " + w.id + "\n"; w.out.String() != want {
		t.Fatalf("got %q, want %q", w.out.String(), want)
	}
	lk, err := lock.TryFlock(agentLockPath(w.e, w.id))
	if err != nil {
		t.Fatalf("the entry keeps the lock: %v", err)
	}
	lk.Unlock()
}

// No TERM while the dispatcher holds its lock, nor once the record has ended
// (the dispatcher saves that before it lets go of the lock and ends claude).
func TestInPaneLeavesAWorkerThatHasADispatcher(t *testing.T) {
	for _, tt := range []struct {
		name      string
		holdLock  bool
		state     string
		wantState string
	}{
		{"the dispatcher waits", true, agentRunning, agentRunning},
		{"the record has ended", false, agentDone, agentDone},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := newPaneWorker(t)
			if tt.holdLock {
				w.holdLock(t)
			}
			stubPaneTick(t, 10*time.Millisecond)
			// The entry has marked the record running when claude starts; the
			// dispatcher's own state comes after that.
			ended := stubClaudeProcess(t, "0.3", func() {
				rec := w.record(t)
				rec.State = tt.state
				w.save(t, rec)
			})
			if err := runInPane(w.e, w.id); err != nil {
				t.Fatal(err)
			}
			if *ended != 0 || w.record(t).State != tt.wantState {
				t.Fatalf("claude ended with signal %v, record %+v", *ended, w.record(t))
			}
		})
	}
}

// A dispatcher that did not see the entry take the record in time gives the
// run up: it removes the record and lets go of the lock, and runs the task in
// the background. A worker whose record is gone gets TERM, when claude starts
// (with the lock still held, only that can end it) or later, once the lock is
// free; the entry leaves the record gone and says the run was given up.
func TestInPaneEndsAWorkerGivenUp(t *testing.T) {
	for _, tt := range []struct {
		name  string
		while bool // the record goes while claude runs, not before it starts
	}{
		{"before claude starts", false},
		{"while claude runs", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := newPaneWorker(t)
			release := w.holdLock(t)
			stubPaneTick(t, 10*time.Millisecond)
			record := filepath.Join(agentDir(w.e), w.id+".json")
			gone := make(chan struct{}) // the record is gone and the lock free
			ended := stubClaudeProcess(t, "30", func() {
				if !tt.while {
					if err := os.Remove(record); err != nil {
						t.Error(err)
					}
					close(gone)
					return
				}
				go func() {
					defer close(gone)
					for rec, _ := loadAgentRecord(w.e, w.id); rec.ClaudePID == 0; rec, _ = loadAgentRecord(w.e, w.id) {
						time.Sleep(5 * time.Millisecond)
					}
					if err := os.Remove(record); err != nil {
						t.Error(err)
					}
					release()
				}()
			})
			err := runInPane(w.e, w.id)
			<-gone
			if err == nil || !strings.Contains(err.Error(), "given up") {
				t.Fatalf("got %v", err)
			}
			if *ended != syscall.SIGTERM {
				t.Fatalf("claude ended with signal %v, want TERM", *ended)
			}
			if _, err := os.Stat(record); !os.IsNotExist(err) {
				t.Fatalf("the record is back: %v", err)
			}
		})
	}
}

// The dispatcher's worker is alive while the entry has not said which process
// claude is, then as long as that process runs, and not once a signal came.
func TestHerdrWorkerAlive(t *testing.T) {
	w := newPaneWorker(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	hw := &herdrWorker{a: &agentRun{e: w.e}, id: w.id, rec: w.record(t), ctx: ctx}
	if !hw.Alive() {
		t.Fatal("not alive before claude's pid is known")
	}
	ended := exec.Command("true")
	if err := ended.Run(); err != nil {
		t.Skip("no true:", err)
	}
	rec := w.record(t)
	rec.ClaudePID = ended.Process.Pid
	w.save(t, rec)
	if hw.Alive() {
		t.Fatal("alive after claude ended")
	}
	rec.ClaudePID = os.Getpid()
	w.save(t, rec)
	hw = &herdrWorker{a: &agentRun{e: w.e}, id: w.id, rec: rec, ctx: ctx}
	if !hw.Alive() {
		t.Fatal("not alive while claude runs")
	}
	cancel()
	if hw.Alive() {
		t.Fatal("alive after a signal")
	}
}
