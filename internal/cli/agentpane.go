package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/jhyunwoo/ccam/internal/clean"
	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/fsutil"
	"github.com/jhyunwoo/ccam/internal/handoff"
	"github.com/jhyunwoo/ccam/internal/launcher"
	"github.com/jhyunwoo/ccam/internal/lock"
	"github.com/jhyunwoo/ccam/internal/paths"
	"github.com/jhyunwoo/ccam/internal/profile"
	"github.com/jhyunwoo/ccam/internal/session"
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

// herdrShellFree reports whether the shell of the pane has the terminal: a
// shell at its prompt is its own foreground process group. Anything else (a
// program in the foreground, an answer without the two, an error) is false.
func herdrShellFree(ctx context.Context, bin, pane string) bool {
	out, err := herdrRun(ctx, bin, "pane", "process-info", "--pane", pane)
	if err != nil {
		return false
	}
	var res struct {
		Result struct {
			Info struct {
				Shell      int `json:"shell_pid"`
				Foreground int `json:"foreground_process_group_id"`
			} `json:"process_info"`
		} `json:"result"`
	}
	if json.Unmarshal(out, &res) != nil {
		return false
	}
	i := res.Result.Info
	return i.Shell > 0 && i.Foreground == i.Shell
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

// paneHost is the terminal program a pane agent's worker runs in: herdr
// (herdrHost) or herdr-core, the Herdr app's engine (hcHost). A place is what
// it calls the worker's terminal (herdr's pane id, herdr-core's terminal id).
type paneHost interface {
	at(place string) string // "pane w1:p2" / "Herdr terminal t5k", for the waiting line
	dryRun() string         // "a herdr pane" / "a Herdr terminal"
	// start saves the record (starting) and starts `ccam agent --in-pane
	// <w.id>` in a place: w.pane when set (herdr's reuse), else a new one.
	// The launch file is already written. It sets w.pane and w.opened. An
	// error means nothing started: the run goes to the background.
	start(w *herdrWorker) error
	notTaken() error                                         // the entry never took the record
	status(ctx context.Context, place string) (string, bool) // Claude Code's status; false while none
	wait(ctx context.Context, place string, until ...string) (string, error)
	announce(ctx context.Context, w *herdrWorker, who string) // once seen: names it, prints the runs line
	notify(ctx context.Context, w *herdrWorker)               // beyond ccam's waiting line
	discard(place string)                                     // remove a place this run opened, after a run that did not start
	entryFailed(place string) error                           // the entry failed before claude ran; the place stays
	unseen(place string) error                                // the host never saw Claude Code (herdr closes the pane)
	ended(w *herdrWorker, state string)                       // after w.end
	followUp(e *env, follows string) string                   // place a follow-up may reuse, "" for new
	afterLimit(w *herdrWorker, waited bool) string            // place the next account's run may reuse
}

// herdrHost is herdr as the pane host: the worker runs in a pane that is split
// off callerPane, the pane the calling Claude Code runs in.
type herdrHost struct{ bin, callerPane string }

func (herdrHost) at(pane string) string { return "pane " + pane }

func (herdrHost) dryRun() string { return "a herdr pane" }

// start opens the worker's pane when there is none, in its folder: right of
// the caller's for the session's first worker whose pane is still open, else
// below the newest of those. It types the entry into the pane.
func (h herdrHost) start(w *herdrWorker) error {
	var err error
	if w.pane == "" {
		err = h.split(w)
	} else {
		err = w.save(agentStarting, "")
	}
	if err != nil {
		return fmt.Errorf("herdr could not open a pane for the agent (%v)", err)
	}
	ctx, cancel := context.WithTimeout(w.ctx, herdrTimeout)
	err = herdrPaneRun(ctx, h.bin, w.pane, "ccam agent --in-pane "+w.id)
	cancel()
	if err != nil {
		return fmt.Errorf("herdr could not start the agent in a pane (%v)", err)
	}
	return nil
}

// split opens the worker's pane. Dispatchers take turns to split and save the
// record, so that agents started together see each other's panes.
func (h herdrHost) split(w *herdrWorker) error {
	e := w.a.e
	l, err := waitLock(filepath.Join(e.paths.State, "panes.lock"), 30*time.Second)
	if err != nil {
		return err
	}
	defer l.Unlock()
	target, direction := paneSplitTarget(h.callerPane, h.openPanes(w))
	ctx, cancel := context.WithTimeout(w.ctx, herdrTimeout)
	defer cancel()
	pane, err := herdrSplit(ctx, h.bin, target, direction, w.rec.Cwd)
	if err != nil {
		return err
	}
	w.pane, w.opened = pane, true
	return w.save(agentStarting, "")
}

// openPanes is the newest worker pane of the calling session that herdr still
// has, if any: what paneSplitTarget needs of them.
func (h herdrHost) openPanes(w *herdrWorker) []string {
	if w.a.callerSession == "" {
		return nil
	}
	list, _ := listAgentRecords(w.a.e, []string{w.a.callerSession}, clock())
	asked := map[string]bool{}
	for _, ent := range list { // newest first
		if ent.Pane == "" || asked[ent.Pane] {
			continue
		}
		asked[ent.Pane] = true
		ctx, cancel := context.WithTimeout(w.ctx, herdrTimeout)
		open := herdrPaneExists(ctx, h.bin, ent.Pane)
		cancel()
		if open {
			return []string{ent.Pane}
		}
	}
	return nil
}

func (herdrHost) notTaken() error {
	return errors.New("the herdr pane did not start ccam (is ccam on the PATH of your shell?)")
}

func (h herdrHost) status(ctx context.Context, pane string) (string, bool) {
	return herdrAgentStatus(ctx, h.bin, pane)
}

func (h herdrHost) wait(ctx context.Context, pane string, until ...string) (string, error) {
	return herdrAgentWait(ctx, h.bin, pane, until...)
}

// announce names the worker's pane in herdr and says where it runs.
func (h herdrHost) announce(ctx context.Context, w *herdrWorker, who string) {
	herdrLabel(ctx, h.bin, w.pane, "claude · "+w.rec.Account+" · agent")
	fmt.Fprintf(w.a.e.stderr, "ccam: agent runs as %s in herdr pane %s; session %s\n", who, w.pane, w.id)
}

func (h herdrHost) notify(ctx context.Context, w *herdrWorker) {
	herdrNotify(ctx, h.bin, "ccam: agent on "+w.rec.Account+" needs you", "pane "+w.pane)
}

func (h herdrHost) discard(pane string) {
	ctx, cancel := context.WithTimeout(context.Background(), herdrTimeout)
	_ = herdrPaneClose(ctx, h.bin, pane)
	cancel()
}

// entryFailed is the error for an entry that failed before claude ran (claude
// not found, the folder gone) and said why in the pane, which stays open.
func (herdrHost) entryFailed(pane string) error {
	return fmt.Errorf("the agent's ccam in pane %s failed; see the pane", pane)
}

func (h herdrHost) unseen(pane string) error {
	h.discard(pane)
	return fmt.Errorf("herdr did not see the agent's Claude Code start in pane %s, so ccam stopped it", pane)
}

// ended has nothing to do for herdr: the pane stays open.
func (herdrHost) ended(*herdrWorker, string) {}

// followUp is the pane that the run follows (that --resume continues) ran in,
// when ccam may type into it again: no entry runs in it any more (that run's,
// or that of a run it went on as), and herdr shows its shell at its prompt,
// with nothing the person started since in the foreground. "" when there is
// none.
func (h herdrHost) followUp(e *env, follows string) string {
	rec, ok := loadAgentRecord(e, follows)
	if !ok || rec.Pane == "" || paneBusy(e, rec.Pane) || !h.shellBack(rec.Pane, 0) {
		return ""
	}
	return rec.Pane
}

// afterLimit is the pane the next account's run goes into: this one once its
// shell is back at its prompt; else, and always after a wait (the person may
// have used the pane meanwhile), "" for a new one.
func (h herdrHost) afterLimit(w *herdrWorker, waited bool) string {
	if !waited && h.shellBack(w.pane, paneShellWait) {
		return w.pane
	}
	return ""
}

// shellBack reports whether herdr shows the shell of pane at its prompt within
// d (once for 0): a shell takes the terminal back a moment after the program
// it ran has ended.
func (h herdrHost) shellBack(pane string, d time.Duration) bool {
	for end := time.Now().Add(d); ; time.Sleep(panePoll) {
		ctx, cancel := context.WithTimeout(context.Background(), herdrTimeout)
		free := herdrShellFree(ctx, h.bin, pane)
		cancel()
		if free || !time.Now().Before(end) {
			return free
		}
	}
}

// paneWatch is what waitTurn watches: a worker Claude Code in a pane host's
// terminal.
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
	// Prompted reports whether this run's prompt has reached the conversation.
	Prompted() bool
}

const (
	// paneRecheckPause is how long waitTurn waits before it asks herdr again
	// after an idle that is not a turn's end: herdr's wait returns at once when
	// the worker already has the status it waits for.
	paneRecheckPause = 500 * time.Millisecond
	// paneRetryPause is how long waitTurn waits after herdr's wait fails.
	paneRetryPause = time.Second
	// paneAskWait is how long a worker that herdr shows idle may go without
	// this run's prompt in its conversation before the person is told: Claude
	// Code asks a first-run question (whether to trust the folder) before it
	// takes the prompt up, and herdr may show that as idle.
	paneAskWait = 20 * time.Second
)

// paneSleep is how waitTurn pauses; tests replace it.
var paneSleep = time.Sleep

// waitTurn waits until the worker's turn has ended and returns its last
// answer. herdr's idle or done is not enough (it shows idle before the worker
// has taken the prompt up, and while the person has interrupted it), so the
// conversation has the last word: the turn has ended when Claude has answered
// the last prompt with a reply that does not go on to call a tool, and the
// person has not interrupted since, or when the turn ended on a usage limit,
// which leaves no answer. A worker that is gone ends it too, with the last
// answer it gave, if any. The person is told each time the worker waits for
// them (blocked, until it works again), and once when it has shown idle
// paneAskWait after waitTurn began without having taken the prompt up. The
// error is always nil: there is nothing in a turn that waiting longer does not
// mend.
func waitTurn(w paneWatch) (string, error) {
	var until []string
	blocked, asked := false, false
	began := clock()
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
		switch status {
		case "blocked":
			if !blocked {
				blocked = true
				w.Blocked()
			}
			// Once the person has answered it works again, and may ask again.
			until = []string{"working", "idle", "done"}
			continue
		case "working":
			blocked, until = false, nil
			continue
		}
		blocked, until = false, nil
		if status == "idle" || status == "done" {
			d, err := w.Digest()
			if err == nil && (d.Answer != "" && !d.Unanswered && !d.Interrupted && d.StopReason != "tool_use" || w.Limited()) {
				return d.Answer, nil
			}
			if !asked && clock().Sub(began) >= paneAskWait && !w.Prompted() {
				asked = true
				w.Blocked()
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
// worker in (agentLaunch); the entry reads it and removes it.
func agentLaunchPath(e *env, id string) string { return filepath.Join(agentDir(e), id+".launch.json") }

// agentLaunch is the launch file: the claude args, and for a worker in a Herdr
// terminal the caller's environment, which the terminal does not have (the
// entry takes it up: workerEnviron).
type agentLaunch struct {
	Args []string `json:"args"`
	Env  []string `json:"env,omitempty"`
}

// paneOpen reports whether a record in state has not ended: it is still
// starting or running, and nobody has said how it went.
func paneOpen(state string) bool { return state == agentStarting || state == agentRunning }

// runInPane is `ccam agent --in-pane <id>`, which the dispatcher has a new herdr
// pane (typed into it) or a new Herdr app terminal (started in it, no shell) run:
// it runs the worker's Claude Code there, as a child that this process watches,
// and tells the pane how it ended. It runs once, within a minute of the record,
// and never inside an agent; anything else is refused with nothing launched, the
// record as it was and the launch file removed (paneRefuse). Once it has taken
// the record (running, with its pid) a failure ends the record as failed.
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
		return paneRefuse(e, id, fmt.Errorf("no agent conversation %s", id))
	}
	if rec.State != agentStarting {
		return paneRefuse(e, id, fmt.Errorf("agent %s is %s, not starting", id, rec.State))
	}
	if age := clock().Sub(rec.At); age > paneStartWindow || age < -paneStartWindow {
		return paneRefuse(e, id, fmt.Errorf("agent %s was made %d s ago; --in-pane runs within %d s of that", id, int(age.Seconds()), int(paneStartWindow.Seconds())))
	}
	rec.State, rec.PID = agentRunning, os.Getpid()
	if rec.Pane == "" {
		// A Herdr terminal is not known to the dispatcher before it runs this.
		rec.Pane = os.Getenv("HC_TERMINAL_ID")
	}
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
	// The dispatcher gives up a run it did not see the entry take in time, and
	// removes its record: a run that is not this entry's does not start, and
	// one given up meanwhile ends at once.
	givenUp := fmt.Errorf("agent %s was given up by the ccam agent that started it", id)
	if cur, ok := loadAgentRecord(e, id); !ok || cur.State != agentRunning || cur.PID != os.Getpid() {
		return givenUp
	}
	stop := make(chan struct{})
	var watcher sync.WaitGroup
	pl.OnStart = func(pid int) {
		cur, ok := loadAgentRecord(e, id)
		if !ok {
			if p, err := os.FindProcess(pid); err == nil {
				_ = p.Signal(syscall.SIGTERM)
			}
			return
		}
		cur.ClaudePID = pid
		_ = saveAgentRecord(e, id, cur)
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
	cur, ok := loadAgentRecord(e, id)
	if !ok {
		return givenUp
	}
	rec = cur
	e.printf("ccam: agent %s as %s; session %s\n", rec.State, rec.Account, id)
	// Claude Code draws in the alternate screen, so its own output may be gone.
	if d, err := transcript.ReadDigest(rec.Transcript); err == nil && d.Answer != "" {
		e.printf("%s\n", clean.Lines(strings.TrimRight(d.Answer, "\n")))
	}
	return nil
}

// paneRefuse returns cause for an entry that is refused, after it removes the
// launch file of the worker: nothing will read it, and it holds the caller's
// environment. A call from inside an agent is refused before this, and leaves
// the file for the worker it is meant for.
func paneRefuse(e *env, id string, cause error) error {
	if sessionID(id) {
		_ = os.Remove(agentLaunchPath(e, id))
	}
	return cause
}

// paneReady reads the launch file the dispatcher left and removes it, goes to
// the folder of the conversation and gets claude ready to start as the record's
// account, with the args of the launch file and CCAM_AGENT=1. It asks nothing:
// the caller's own session is in this folder too. When the launch file has the
// caller's environment, that becomes this process's (with the terminal's own
// values, workerEnviron), before anything is looked up: claude is found on the
// caller's PATH, and its environment is made from this one.
func paneReady(e *env, id string, rec agentRecord) (*launcher.Plan, error) {
	data, err := os.ReadFile(agentLaunchPath(e, id))
	if err != nil {
		return nil, err
	}
	_ = os.Remove(agentLaunchPath(e, id))
	var launch agentLaunch
	if err := json.Unmarshal(data, &launch); err != nil || len(launch.Args) == 0 {
		return nil, fmt.Errorf("the launch file of agent %s has no claude args", id)
	}
	if len(launch.Env) > 0 {
		environ := workerEnviron(launch.Env, os.Environ())
		os.Clearenv()
		for _, kv := range environ {
			if k, v, ok := strings.Cut(kv, "="); ok && k != "" {
				_ = os.Setenv(k, v)
			}
		}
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
// (Claude Code killed the session that ran it, say), and when the lock is free
// and the record is gone, the dispatcher gave the run up: either way the worker
// gets TERM, and a record is saved as stopped, so that it does not go on alone.
// It returns at that, or when stop is closed.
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
		if ok && !paneOpen(rec.State) {
			continue
		}
		if p, err := os.FindProcess(claudePID); err == nil {
			_ = p.Signal(syscall.SIGTERM)
		}
		if ok {
			rec.State, rec.Ended = agentStopped, clock().UTC()
			_ = saveAgentRecord(e, id, rec)
		}
		return
	}
}

// The waits of the dispatcher, `ccam agent --pane`.
const (
	// paneTakeWait is how long the entry typed into the pane has to take the
	// record: the pane's shell may still be starting.
	paneTakeWait = 30 * time.Second
	// paneSeeWait is how long herdr has after that to see the worker's Claude
	// Code, which it tells by its process (0.5 to 8 s).
	paneSeeWait = 15 * time.Second
	// paneEndWait is how long the entry has to end once its claude got TERM.
	paneEndWait = 10 * time.Second
	// paneWaitSpan is how long one herdr wait runs before it is asked again.
	paneWaitSpan = 5 * time.Minute
	// paneShellWait is how long the pane's shell has to take the terminal
	// back once the entry has ended, for the next run to go into the pane.
	paneShellWait = 2 * time.Second
	// panePoll is how often the dispatcher looks while it waits for the pane.
	panePoll = 100 * time.Millisecond
)

// paneNotStarted is the error of a run the pane did not start: nothing runs
// and nothing is left of the run, so the agent may run in the background
// instead. why says what went wrong.
type paneNotStarted struct{ why string }

func (e paneNotStarted) Error() string { return e.why }

// runPane is run for a pane agent: each run of its conversation is an
// interactive Claude Code that `ccam agent --in-pane` starts in a terminal of
// the pane host (a.host), beside the caller's, and the turn it works on ends
// it; for herdr the pane stays open. At a usage limit the conversation goes on
// as another account, in the same pane when the host says it may, as run does.
// A follow-up (follows set) goes into the pane of the run it follows when the
// host says it is still there and free. When the host does not start the
// worker, the task runs as a background agent instead.
func (a *agentRun) runPane(prof *config.Profile, why, cwd, from, follows, task string) error {
	e := a.e
	pane := a.host.followUp(e, follows)
	tried := map[string]bool{}
	var accounts []string
	left, waited := a.wait, false
	for {
		tried[prof.Name] = true
		accounts = append(accounts, prof.Name)
		id := newSessionID()
		// One argument: --disallowedTools takes several, and would take the
		// next one too. Questions about the task go into the answer.
		args := append(slices.Clone(a.base), "--disallowedTools=AskUserQuestion", "--session-id", id)
		if from != "" {
			args = append(args, "--resume", from, "--fork-session")
		}
		args = append(args, "--", task)
		if e.dryRun {
			pl, err := launcher.Ready(e.paths, a.cfg, prof.Name, args, true)
			if err != nil {
				return err
			}
			if err := pl.DryRun(e.stdout); err != nil {
				return err
			}
			fmt.Fprintf(e.stderr, "ccam: the agent would run as %s in %s; at its usage limit, as another account\n", prof.Name, a.host.dryRun())
			return nil
		}
		rec := agentRecord{Account: prof.Name, Cwd: cwd, Transcript: filepath.Join(transcript.ProjectDir(profile.Dir(e.paths, prof), cwd), id+".jsonl"),
			Title: a.title, CallerSession: a.callerSession, Follows: follows, State: agentStarting, At: clock().UTC()}
		if a.caller != nil {
			rec.Caller = a.caller.Name
		}
		w := &herdrWorker{a: a, host: a.host, pane: pane, id: id, rec: rec, prompts: priorPrompts(from)}
		unlisten := w.listen()
		if from != "" {
			noteAgentMove(e, id, prof)
		}
		err := w.open(args)
		var answer string
		if err == nil {
			answer, _ = waitTurn(w)
		}
		unlisten()
		a.paneID = w.pane
		if sig := w.sig.Load(); sig != 0 {
			w.end(agentStopped, "")
			return a.finish(prof, id, accounts, claudeResult{Subtype: agentStopped}, true, nil, 128+int(sig))
		}
		var notStarted paneNotStarted
		if errors.As(err, &notStarted) {
			a.paneID = ""
			fmt.Fprintf(e.stderr, "ccam: %s; the agent runs in the background\n", notStarted.why)
			return a.inBackground(prof, why, cwd, from, follows, task)
		}
		if err != nil {
			if a.json {
				// As finish prints it, without a follow-up: the conversation
				// may not have begun.
				data, _ := json.MarshalIndent(agentOutput{Account: prof.Name, SessionID: id, Result: err.Error(), IsError: true, Accounts: accounts, Pane: a.paneID}, "", "  ")
				e.printf("%s\n", data)
			}
			return err
		}

		lim, limited := transcript.LastLimit(rec.Transcript, w.start)
		if !limited {
			// A worker that ended before it answered this turn leaves the
			// answer of an earlier one (a follow-up's conversation holds it),
			// or a text it wrote on the way, before a tool call.
			if d, err := w.Digest(); err != nil || d.Unanswered || d.StopReason == "tool_use" {
				answer = ""
			}
			state := agentDone
			if answer == "" {
				state = agentStopped
			}
			w.end(state, "")
			return a.finish(prof, id, accounts, claudeResult{Subtype: state, Result: answer, IsError: answer == ""}, true, nil, 0)
		}
		// The answer before a limit is an earlier turn's: what the agent has
		// to show is the limit, as run shows it.
		recordAgentLimit(e, prof, rec.Transcript, w.start)
		atLimit := claudeResult{Subtype: agentFailed, Result: lim.Text, IsError: true}
		// The next account must fit the caller, which a pane agent may run
		// as, and not be another folder of its Claude account.
		fit := prof
		if a.caller != nil {
			fit = a.caller
		}
		next, _ := targetIn(e, a.cfg, a.org, fit, tried, nil, a.policy)
		if next == nil && left > 0 {
			fmt.Fprintf(e.stderr, "ccam: %s reached its usage limit, and no other account the agent may use has room left\n", prof.Name)
			_ = w.save(agentWaiting, "")
			w.stop()
			began := clock()
			next, err = a.waitAccount(fit, map[string]bool{}, left)
			left -= clock().Sub(began)
			if err != nil {
				w.end(agentFailed, "")
				_ = a.finish(prof, id, accounts, atLimit, true, nil, 1)
				return err
			}
			tried, waited = map[string]bool{}, true
		}
		if next == nil {
			w.end(agentFailed, "")
			_ = a.finish(prof, id, accounts, atLimit, true, nil, 1)
			fmt.Fprintf(e.stderr, "ccam: %s reached its usage limit, and no other account the agent may use has room left\n", prof.Name)
			return launcher.ExitCode(exitNoRoom)
		}
		w.end(agentMoved, next.Name)
		// The host says whether the next run may go into this pane.
		pane = a.host.afterLimit(w, waited)
		if waited {
			fmt.Fprintf(e.stderr, "ccam: the agent goes on as %s\n", next.Name)
			waited = false
		} else {
			fmt.Fprintf(e.stderr, "ccam: %s reached its usage limit; the agent goes on as %s\n", prof.Name, next.Name)
		}
		prof, why, from, follows, task = next, "", rec.Transcript, id, handoff.ContinuePrompt
	}
}

// inBackground runs the task as a background agent, from where the pane run
// stands, after the pane did not start the worker. Only a pane agent runs as
// the caller, so a run that was to be the caller's goes to another account.
func (a *agentRun) inBackground(prof *config.Profile, why, cwd, from, follows, task string) error {
	a.pane = false
	if a.caller != nil && prof.Name == a.caller.Name {
		var err error
		if prof, why, err = a.pick(); err != nil {
			return err
		}
	}
	return a.run(prof, why, cwd, from, follows, task)
}

// paneBusy reports whether the entry of some agent run still runs in pane.
func paneBusy(e *env, pane string) bool {
	files, _ := os.ReadDir(agentDir(e))
	for _, f := range files {
		if id, ok := strings.CutSuffix(f.Name(), ".json"); ok {
			if rec, ok := loadAgentRecord(e, id); ok && rec.Pane == pane && processRuns(rec.PID) {
				return true
			}
		}
	}
	return false
}

// priorPrompts is how many prompts the conversation at from holds, which a
// copy of it (--resume from --fork-session) starts with; 0 for none.
func priorPrompts(from string) int {
	if from == "" {
		return 0
	}
	d, _ := transcript.ReadDigest(from)
	return len(d.Prompts)
}

// processRuns reports whether process pid runs; one that has ended and that
// its parent has not reaped yet does not.
func processRuns(pid int) bool {
	_, ok := session.StartTime(pid)
	return pid > 0 && ok
}

// herdrWorker is one run of a pane agent's conversation as the dispatcher
// sees it, and what waitTurn watches (paneWatch). What is the pane host's, it
// asks of host.
type herdrWorker struct {
	a      *agentRun
	host   paneHost
	pane   string // the host's place for it; "" until it has one
	opened bool   // this run opened the place
	id     string
	rec    agentRecord // as this run makes it; the entry adds its pids to the saved one
	lk     *lock.Flock
	start  time.Time // when the host was told to start the worker: the turn's start
	// prompts is how many prompts the conversation holds before this run's:
	// those of the conversation it was copied from (--fork-session).
	prompts int

	ctx context.Context // ends when the dispatcher gets a signal
	sig atomic.Int32    // that signal

	claudePID int
	stopped   bool // its claude got TERM
}

// listen ends w.ctx at INT, TERM or HUP and keeps the signal, until the
// returned func is called. A signal stops the worker rather than the
// dispatcher, which then says so.
func (w *herdrWorker) listen() func() {
	ctx, cancel := context.WithCancel(context.Background())
	w.ctx = ctx
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	done := make(chan struct{})
	go func() {
		select {
		case s := <-sigs:
			if n, ok := s.(syscall.Signal); ok {
				w.sig.Store(int32(n))
			}
			cancel()
		case <-done:
		}
	}()
	return func() {
		signal.Stop(sigs)
		close(done)
		cancel()
	}
}

// open starts the worker: with the lock held, it leaves the claude args in
// the launch file, has the host save the record (starting) and start the entry
// in a place, then waits for the entry to take the record and for the host to
// see its Claude Code, and has the host name it. The error is paneNotStarted
// when the host did not start it or the entry did not take the record, and
// w.ctx's when a signal came.
func (w *herdrWorker) open(args []string) error {
	e := w.a.e
	// The entry stops its worker whenever this lock is free.
	lk, err := lock.TryFlock(agentLockPath(e, w.id))
	if err != nil {
		return err
	}
	w.lk = lk
	al := agentLaunch{Args: args}
	if _, ok := w.host.(hcHost); ok {
		// The terminal herdr-core starts has the app's environment, not the
		// caller's, which the entry takes from here (workerEnviron).
		al.Env = launchEnviron(os.Environ())
	}
	launch, _ := json.Marshal(al)
	if err := fsutil.AtomicWrite(agentLaunchPath(e, w.id), launch, 0o600); err != nil {
		releaseAgentLock(e, w.id, lk)
		return err
	}
	w.start = clock()
	err = w.host.start(w)
	if err == nil && !w.taken() {
		err = w.host.notTaken()
	}
	if w.ctx.Err() != nil {
		return w.ctx.Err()
	}
	if err != nil {
		w.discard()
		return paneNotStarted{err.Error()}
	}
	if !w.seen() {
		if w.ctx.Err() != nil {
			return w.ctx.Err()
		}
		// It may have begun the task: it does not run again in the background.
		rec, _ := loadAgentRecord(e, w.id)
		w.end(agentFailed, "")
		if rec.State == agentFailed {
			// The entry failed before claude ran (claude not found, the
			// folder gone), and said why in its place, which stays.
			return w.host.entryFailed(w.pane)
		}
		return w.host.unseen(w.pane)
	}
	who := w.rec.Account
	if w.a.caller != nil && w.a.caller.Name == who {
		who += " (this session's account)"
	}
	ctx, cancel := context.WithTimeout(w.ctx, herdrTimeout)
	w.host.announce(ctx, w, who)
	cancel()
	return nil
}

// taken waits, at most paneTakeWait, for the entry to take the record.
func (w *herdrWorker) taken() bool {
	for end := time.Now().Add(paneTakeWait); time.Now().Before(end); {
		if rec, ok := loadAgentRecord(w.a.e, w.id); ok && rec.State != agentStarting {
			return true
		}
		if !w.pause() {
			return false
		}
	}
	return false
}

// seen waits, at most paneSeeWait, for the host to see the worker's Claude
// Code, and gives up when the entry has ended the record.
func (w *herdrWorker) seen() bool {
	for end := time.Now().Add(paneSeeWait); time.Now().Before(end); {
		if rec, ok := loadAgentRecord(w.a.e, w.id); ok && !paneOpen(rec.State) {
			return false
		}
		ctx, cancel := context.WithTimeout(w.ctx, herdrTimeout)
		_, ok := w.host.status(ctx, w.pane)
		cancel()
		if ok {
			return true
		}
		if !w.pause() {
			return false
		}
	}
	return false
}

// pause waits panePoll, and reports false when a signal came first.
func (w *herdrWorker) pause() bool {
	select {
	case <-w.ctx.Done():
		return false
	case <-time.After(panePoll):
		return true
	}
}

// save writes the record with state (and movedTo), on top of what the entry
// wrote into it.
func (w *herdrWorker) save(state, movedTo string) error {
	rec := w.rec
	if cur, ok := loadAgentRecord(w.a.e, w.id); ok {
		rec = cur
	}
	rec.State, rec.MovedTo, rec.Pane = state, movedTo, w.pane
	switch state {
	case agentDone, agentFailed, agentMoved, agentStopped:
		rec.Ended = clock().UTC()
	}
	return saveAgentRecord(w.a.e, w.id, rec)
}

// end saves how the run ended, then stops the worker and lets go of the lock:
// the entry reads the state once its claude has ended, and stops the worker
// itself when the lock is free while the record has not ended. The host hears
// of it last.
func (w *herdrWorker) end(state, movedTo string) {
	_ = w.save(state, movedTo)
	w.stop()
	_ = os.Remove(agentLaunchPath(w.a.e, w.id))
	releaseAgentLock(w.a.e, w.id, w.lk)
	w.host.ended(w, state)
}

// stop sends TERM to the worker's claude, once, and waits at most paneEndWait
// for the entry to end, so that the pane's shell is free again. claude's pid
// may reach the record only meanwhile.
func (w *herdrWorker) stop() {
	if w.stopped {
		return
	}
	w.stopped = true
	termed := false
	for end := time.Now().Add(paneEndWait); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		rec, ok := loadAgentRecord(w.a.e, w.id)
		if !ok {
			return
		}
		if !termed && processRuns(rec.ClaudePID) {
			if p, err := os.FindProcess(rec.ClaudePID); err == nil {
				_ = p.Signal(syscall.SIGTERM)
			}
			termed = true
		}
		if !processRuns(rec.PID) {
			return
		}
	}
}

// discard undoes a run that the host did not start: its record, launch file
// and lock go, and the place too when this run opened it.
func (w *herdrWorker) discard() {
	e := w.a.e
	_ = os.Remove(filepath.Join(agentDir(e), w.id+".json"))
	markAgentCaller(e, w.rec.CallerSession)
	_ = os.Remove(agentLaunchPath(e, w.id))
	releaseAgentLock(e, w.id, w.lk)
	if w.opened {
		w.host.discard(w.pane)
	}
}

// Wait is the host's wait, asked again every paneWaitSpan and ended by a signal.
func (w *herdrWorker) Wait(until ...string) (string, error) {
	ctx, cancel := context.WithTimeout(w.ctx, paneWaitSpan)
	defer cancel()
	return w.host.wait(ctx, w.pane, until...)
}

// Digest reads the conversation as far as this run goes: until it holds this
// run's prompt, all it holds is the copy of the conversation the run goes on
// from, whose answer is an earlier turn's, so it has no answer yet.
func (w *herdrWorker) Digest() (transcript.Digest, error) {
	d, err := transcript.ReadDigest(w.rec.Transcript)
	if err == nil && len(d.Prompts) <= w.prompts {
		d.Answer, d.Unanswered, d.Interrupted = "", true, false
	}
	return d, err
}

// Alive is false once a signal came or the worker's claude has ended; true
// while the entry has not said which process claude is.
func (w *herdrWorker) Alive() bool {
	if w.ctx.Err() != nil {
		return false
	}
	if w.claudePID == 0 {
		if rec, ok := loadAgentRecord(w.a.e, w.id); ok {
			w.claudePID = rec.ClaudePID
		}
		if w.claudePID == 0 {
			return true
		}
	}
	return processRuns(w.claudePID)
}

func (w *herdrWorker) Blocked() {
	ctx, cancel := context.WithTimeout(w.ctx, herdrTimeout)
	w.host.notify(ctx, w)
	cancel()
	fmt.Fprintf(w.a.e.stderr, "ccam: the agent in %s is waiting for you\n", w.host.at(w.pane))
}

// Prompted counts the prompts of the conversation: a copy of another (a
// follow-up's) holds that one's.
func (w *herdrWorker) Prompted() bool {
	d, err := transcript.ReadDigest(w.rec.Transcript)
	return err == nil && len(d.Prompts) > w.prompts
}

// Limited looks at this turn alone: the conversation of a follow-up holds the
// limits of earlier ones.
func (w *herdrWorker) Limited() bool {
	_, ok := transcript.LastLimit(w.rec.Transcript, w.start)
	return ok
}
