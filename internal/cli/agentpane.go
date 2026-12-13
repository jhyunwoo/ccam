package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/jhyunwoo/ccam/internal/clean"
	"github.com/jhyunwoo/ccam/internal/launcher"
	"github.com/jhyunwoo/ccam/internal/lock"
	"github.com/jhyunwoo/ccam/internal/paths"
	"github.com/jhyunwoo/ccam/internal/transcript"
)

// The calls below are what `ccam agent --pane` asks herdr, each a thin
// wrapper over herdrRun that takes the caller's context: how long a call may
// take is the caller's to say (a wait has no limit). An error is herdr's exit
// status or an answer that does not have what the call needs.

// herdrSplit splits the pane target in direction ("right" or "down"), in the
// folder cwd and without moving focus, and returns the new pane's id.
func herdrSplit(ctx context.Context, bin, target, direction, cwd string) (string, error) {
	out, err := herdrRun(ctx, bin, "pane", "split", target, "--direction", direction, "--cwd", cwd, "--no-focus")
	if err != nil {
		return "", err
	}
	var res struct {
		Result struct {
			Pane struct {
				ID string `json:"pane_id"`
			} `json:"pane"`
		} `json:"result"`
	}
	if err := json.Unmarshal(out, &res); err != nil {
		return "", err
	}
	if res.Result.Pane.ID == "" {
		return "", errors.New("herdr pane split gave no pane id")
	}
	return res.Result.Pane.ID, nil
}

// herdrPaneRun types command and Enter into the shell of the pane.
func herdrPaneRun(ctx context.Context, bin, pane, command string) error {
	_, err := herdrRun(ctx, bin, "pane", "run", pane, command)
	return err
}

// herdrPaneClose closes the pane.
func herdrPaneClose(ctx context.Context, bin, pane string) error {
	_, err := herdrRun(ctx, bin, "pane", "close", pane)
	return err
}

// herdrPaneExists reports whether herdr still has the pane: it can say what
// runs in it.
func herdrPaneExists(ctx context.Context, bin, pane string) bool {
	_, err := herdrRun(ctx, bin, "pane", "process-info", "--pane", pane)
	return err == nil
}

// claudeStatus is the status of the Claude Code in the output of `agent get`
// and `agent wait`, and false for anything else: a pane with another agent in
// it, or no status.
func claudeStatus(out []byte) (string, bool) {
	var res struct {
		Result struct {
			Agent struct {
				Agent  string `json:"agent"`
				Status string `json:"agent_status"`
			} `json:"agent"`
		} `json:"result"`
	}
	if err := json.Unmarshal(out, &res); err != nil {
		return "", false
	}
	a := res.Result.Agent
	if a.Agent != "claude" || a.Status == "" {
		return "", false
	}
	return a.Status, true
}

// herdrAgentStatus is the status herdr sees ("idle", "working", "blocked",
// "done") of the Claude Code in the pane, and false when herdr does not answer
// or the pane has no Claude Code in it.
func herdrAgentStatus(ctx context.Context, bin, pane string) (string, bool) {
	out, err := herdrRun(ctx, bin, "agent", "get", pane)
	if err != nil {
		return "", false
	}
	return claudeStatus(out)
}

// herdrAgentWait waits until the Claude Code in the pane has one of the
// statuses until (idle, done or blocked when there is none) and returns the
// one it has; it returns when ctx ends, with the error.
func herdrAgentWait(ctx context.Context, bin, pane string, until ...string) (string, error) {
	args := []string{"agent", "wait", pane}
	for _, s := range until {
		args = append(args, "--until", s)
	}
	out, err := herdrRun(ctx, bin, args...)
	if err != nil {
		return "", err
	}
	status, ok := claudeStatus(out)
	if !ok {
		return "", errors.New("herdr agent wait gave no claude status")
	}
	return status, nil
}

// herdrNotify shows a notification in the herdr app, with the sound of a
// request. A notification that does not show is not worth a failure.
func herdrNotify(ctx context.Context, bin, title, body string) {
	_, _ = herdrRun(ctx, bin, "notification", "show", title, "--body", body, "--sound", "request")
}

// herdrLabel sets the name herdr shows for the agent in the pane. Its source,
// ccam-agent, is not the hook's (ccam): the two do not take each other's
// labels, and the time as the sequence makes herdr take the later report.
func herdrLabel(ctx context.Context, bin, pane, text string) {
	_, _ = herdrRun(ctx, bin, "pane", "report-metadata", pane, "--source", "ccam-agent", "--agent", "claude",
		"--display-agent", text, "--seq", strconv.FormatInt(time.Now().UnixNano(), 10))
}

// paneSplitTarget is the pane to split for a worker and which way: the first
// worker of the session goes to the right of the caller's pane, and each
// after it below the newest worker pane still open. open is the session's
// worker panes still open, oldest first.
func paneSplitTarget(callerPane string, open []string) (target, direction string) {
	if len(open) == 0 {
		return callerPane, "right"
	}
	return open[len(open)-1], "down"
}

// paneWatch is what waitTurn watches: a worker Claude Code in a herdr pane.
type paneWatch interface {
	// Wait returns when the worker has one of the statuses until (idle, done
	// or blocked when there is none), and returns that status.
	Wait(until ...string) (string, error)
	// Digest reads the conversation the worker writes.
	Digest() (transcript.Digest, error)
	// Alive reports whether the worker's claude still runs.
	Alive() bool
	// Blocked tells the person the worker waits for them.
	Blocked()
	// Limited reports whether the turn ended on a usage limit.
	Limited() bool
}

const (
	// paneRecheckPause is how long waitTurn waits before it asks herdr again
	// after an idle that is not a turn's end: herdr's wait returns at once when
	// the worker already has the status it waits for.
	paneRecheckPause = 500 * time.Millisecond
	// paneRetryPause is how long waitTurn waits after herdr's wait fails.
	paneRetryPause = time.Second
)

// paneSleep is how waitTurn pauses; tests replace it.
var paneSleep = time.Sleep

// waitTurn waits until the worker's turn has ended and returns its last
// answer. herdr's idle or done is not enough (it shows idle before the worker
// has taken the prompt up, and while the person has interrupted it), so the
// conversation has the last word: the turn has ended when Claude has answered
// the last prompt and the person has not interrupted since, or when the turn
// ended on a usage limit, which leaves no answer. A worker that is gone ends it
// too, with the last answer it gave, if any. The error is always nil: there is
// nothing in a turn that waiting longer does not mend.
func waitTurn(w paneWatch) (string, error) {
	var until []string
	blocked := false
	for {
		status, err := w.Wait(until...)
		if !w.Alive() {
			d, _ := w.Digest() // unreadable: no answer
			return d.Answer, nil
		}
		if err != nil {
			paneSleep(paneRetryPause)
			continue
		}
		if status == "blocked" {
			if !blocked {
				blocked = true
				w.Blocked()
			}
			until = []string{"idle", "done"}
			continue
		}
		blocked, until = false, nil
		if status == "idle" || status == "done" {
			d, err := w.Digest()
			if err == nil && (d.Answer != "" && !d.Unanswered && !d.Interrupted || w.Limited()) {
				return d.Answer, nil
			}
		}
		paneSleep(paneRecheckPause)
	}
}

// paneStartWindow is how old a record in state starting may be for the entry
// to run: the dispatcher types the command into the pane right after it saves
// the record.
const paneStartWindow = 60 * time.Second

// paneTick is how often the entry looks whether its dispatcher is still there;
// tests replace it.
var paneTick = time.Second

// paneLaunch runs claude as pl says, with the pane's terminal, and returns its
// exit code once it has ended; tests replace it so that no claude starts.
var paneLaunch = func(pl *launcher.Plan, p paths.Paths) (int, error) {
	return pl.Run(p, os.Stdin, os.Stdout, os.Stderr)
}

// agentLaunchPath is the file the dispatcher leaves the claude args of a pane
// worker in, as {"args": [...]}; the entry reads it and removes it.
func agentLaunchPath(e *env, id string) string { return filepath.Join(agentDir(e), id+".launch.json") }

// paneOpen reports whether a record in state has not ended: it is still
// starting or running, and nobody has said how it went.
func paneOpen(state string) bool { return state == agentStarting || state == agentRunning }

// runInPane is `ccam agent --in-pane <id>`, which the dispatcher types into a
// new herdr pane: it runs the worker's Claude Code there, as a child that this
// process watches, and tells the pane how it ended. It runs once, within a
// minute of the record, and never inside an agent; anything else is refused
// with nothing launched and the record as it was. Once it has taken the record
// (running, with its pid) a failure ends the record as failed.
//
// At the turn's end the dispatcher saves how the record ended before it sends
// TERM to claude, so what this prints is what it finds in the record. It writes
// stopped itself only when the dispatcher has gone (watchDispatcher).
func runInPane(e *env, id string) error {
	if os.Getenv(agentEnv) != "" {
		return fmt.Errorf("--in-pane runs outside an agent, and %s is set here", agentEnv)
	}
	rec, ok := loadAgentRecord(e, id)
	if !ok {
		return fmt.Errorf("no agent conversation %s", id)
	}
	if rec.State != agentStarting {
		return fmt.Errorf("agent %s is %s, not starting", id, rec.State)
	}
	if age := clock().Sub(rec.At); age > paneStartWindow || age < -paneStartWindow {
		return fmt.Errorf("agent %s was made %d s ago; --in-pane runs within %d s of that", id, int(age.Seconds()), int(paneStartWindow.Seconds()))
	}
	rec.State, rec.PID = agentRunning, os.Getpid()
	if err := saveAgentRecord(e, id, rec); err != nil {
		return err
	}
	// Ctrl+C in the pane is claude's.
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)
	defer signal.Stop(interrupt)

	pl, err := paneReady(e, id, rec)
	if err != nil {
		return paneFail(e, id, rec, err)
	}
	defer pl.Done()
	stop := make(chan struct{})
	var watcher sync.WaitGroup
	pl.OnStart = func(pid int) {
		if cur, ok := loadAgentRecord(e, id); ok {
			cur.ClaudePID = pid
			_ = saveAgentRecord(e, id, cur)
		}
		watcher.Add(1)
		go func() {
			defer watcher.Done()
			watchDispatcher(e, id, pid, stop)
		}()
	}
	_, err = paneLaunch(pl, e.paths)
	close(stop)
	watcher.Wait() // what it saved is in the record before it is read
	if err != nil {
		return paneFail(e, id, rec, err)
	}
	if cur, ok := loadAgentRecord(e, id); ok {
		rec = cur
	}
	e.printf("ccam: agent %s as %s; session %s\n", rec.State, rec.Account, id)
	// Claude Code draws in the alternate screen, so its own output may be gone.
	if d, err := transcript.ReadDigest(rec.Transcript); err == nil && d.Answer != "" {
		e.printf("%s\n", clean.Lines(strings.TrimRight(d.Answer, "\n")))
	}
	return nil
}

// paneReady reads the launch file the dispatcher left and removes it, goes to
// the folder of the conversation and gets claude ready to start as the record's
// account, with the args of the launch file and CCAM_AGENT=1. It asks nothing:
// the caller's own session is in this folder too.
func paneReady(e *env, id string, rec agentRecord) (*launcher.Plan, error) {
	data, err := os.ReadFile(agentLaunchPath(e, id))
	if err != nil {
		return nil, err
	}
	_ = os.Remove(agentLaunchPath(e, id))
	var launch struct {
		Args []string `json:"args"`
	}
	if err := json.Unmarshal(data, &launch); err != nil || len(launch.Args) == 0 {
		return nil, fmt.Errorf("the launch file of agent %s has no claude args", id)
	}
	cfg, err := e.load()
	if err != nil {
		return nil, err
	}
	if err := os.Chdir(rec.Cwd); err != nil {
		return nil, fmt.Errorf("the folder of agent %s: %w", id, err)
	}
	launcher.Unattended = true
	pl, err := launcher.Ready(e.paths, cfg, rec.Account, launch.Args, false)
	if err != nil {
		return nil, err
	}
	pl.Env = append(pl.Env, agentEnv+"=1")
	return pl, nil
}

// paneFail ends the record of conversation id as failed, unless the dispatcher
// has said how it ended, and returns cause.
func paneFail(e *env, id string, rec agentRecord, cause error) error {
	if cur, ok := loadAgentRecord(e, id); ok {
		rec = cur
	}
	if paneOpen(rec.State) {
		rec.State, rec.Ended = agentFailed, clock().UTC()
		_ = saveAgentRecord(e, id, rec)
	}
	return cause
}

// watchDispatcher looks every paneTick whether the dispatcher, which holds the
// lock of conversation id while it waits for the worker, is still there. When
// the lock is free and the record has not ended, the dispatcher has gone
// (Claude Code killed the session that ran it, say): the worker gets TERM and
// the record is saved as stopped, so that it does not go on alone. It returns
// at that, or when stop is closed.
func watchDispatcher(e *env, id string, claudePID int, stop <-chan struct{}) {
	tick := time.NewTicker(paneTick)
	defer tick.Stop()
	for {
		select {
		case <-stop:
			return
		case <-tick.C:
		}
		lk, err := lock.TryFlock(agentLockPath(e, id))
		if err != nil {
			continue // held, or not for this process to say
		}
		lk.Unlock()
		rec, ok := loadAgentRecord(e, id)
		if !ok || !paneOpen(rec.State) {
			continue
		}
		if p, err := os.FindProcess(claudePID); err == nil {
			_ = p.Signal(syscall.SIGTERM)
		}
		rec.State, rec.Ended = agentStopped, clock().UTC()
		_ = saveAgentRecord(e, id, rec)
		return
	}
}
