package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jhyunwoo/ccam/internal/launcher"
)

// The calls below are what `ccam agent --pane` asks herdr-core (`hc`), the
// Herdr app's engine, each a thin wrapper over herdrRun that takes the caller's
// context. An error is hc's exit status or an answer that does not have what
// the call needs.

// hcTerminal is the part of a terminal's JSON (`hc get --json`) that ccam
// reads: its address ("t5"), its name, whether it is "live" or "finished", and
// the status of the app in it, if any.
type hcTerminal struct {
	Address string `json:"address"`
	Name    string `json:"name"`
	State   string `json:"state"`
	Status  *struct {
		App   string `json:"app"`
		State string `json:"state"`
		Kind  string `json:"kind"`
	} `json:"status"`
}

// hcGet is terminal t as herdr-core has it.
func hcGet(ctx context.Context, bin, t string) (hcTerminal, error) {
	out, err := herdrRun(ctx, bin, "get", "--json", t)
	if err != nil {
		return hcTerminal{}, err
	}
	var term hcTerminal
	if err := json.Unmarshal(out, &term); err != nil {
		return hcTerminal{}, err
	}
	return term, nil
}

// hcLive is the names of the terminals herdr-core has live: a finished
// terminal is not in its list, and its name is free again. Only the name is
// read: `hc ls --json` prints a shorter row than `hc get --json`, with the
// status as a word.
func hcLive(ctx context.Context, bin string) ([]string, error) {
	out, err := herdrRun(ctx, bin, "ls", "--json")
	if err != nil {
		return nil, err
	}
	var res struct {
		Terminals []struct {
			Name string `json:"name"`
		} `json:"terminals"`
	}
	if err := json.Unmarshal(out, &res); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(res.Terminals))
	for _, t := range res.Terminals {
		names = append(names, t.Name)
	}
	return names, nil
}

// hcNameMax is the longest name herdr-core takes for a terminal.
const hcNameMax = 32

// hcWorkerName is the name of the terminal a worker of account runs in: the
// account's, or the first of account-2, account-3 and so on that none of live
// has (the terminals herdr-core has live, which may be the person's own). A
// name is at most hcNameMax bytes: the account is cut, never the suffix.
func hcWorkerName(account string, live []string) string {
	for n := 1; ; n++ {
		suffix := ""
		if n > 1 {
			suffix = "-" + strconv.Itoa(n)
		}
		name := account[:min(len(account), hcNameMax-len(suffix))] + suffix
		if !slices.Contains(live, name) {
			return name
		}
	}
}

// hcPathVars are the variables that tell a ccam where its files are, in the
// order they go on the argv of a worker's terminal (hcEnvArgs).
var hcPathVars = []string{"CCAM_HOME", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "XDG_CACHE_HOME"}

// hcEnvArgs is the part of the `env` command line that gives the worker's ccam
// the caller's paths: -u K for each of hcPathVars that environ lacks, then K=V
// for each it has. herdr-core keeps the argv it runs, so nothing else of the
// caller's environment goes on it (see workerEnviron).
func hcEnvArgs(environ []string) []string {
	set := map[string]string{}
	for _, kv := range environ {
		if k, v, ok := strings.Cut(kv, "="); ok && slices.Contains(hcPathVars, k) {
			set[k] = v
		}
	}
	var unset, args []string
	for _, k := range hcPathVars {
		if v, ok := set[k]; ok {
			args = append(args, k+"="+v)
		} else {
			unset = append(unset, "-u", k)
		}
	}
	return append(unset, args...)
}

// workerEnviron is the environment the worker's Claude Code runs in, from the
// caller's (what the launch file carries) and the entry's own, which is that of
// the terminal herdr-core started it in. It is the caller's, so that the
// worker finds claude where the caller does and reaches the same API, except
// for what belongs to the terminal (HC_*, the token that signs its restore
// records, and what names the terminal program): that is the terminal's own.
// What marks a Claude Code session or an agent is neither's.
func workerEnviron(caller, own []string) []string {
	environ := launchEnviron(caller)
	for _, kv := range own {
		if hcTerminalVar(envName(kv)) {
			environ = append(environ, kv)
		}
	}
	return environ
}

// launchEnviron is the part of the caller's environment that the launch file
// carries: all but what the worker never takes from it (workerEnviron), so that
// the terminal's token, what marks the caller's session and the key or token of
// the caller's account do not sit in a file on disk.
func launchEnviron(caller []string) []string {
	var environ []string
	for _, kv := range launcher.WithoutSessionAuth(caller) {
		if name := envName(kv); !hcTerminalVar(name) && !hcSessionVar(name) {
			environ = append(environ, kv)
		}
	}
	return environ
}

// envName is the name of a KEY=value environment entry.
func envName(kv string) string {
	name, _, _ := strings.Cut(kv, "=")
	return name
}

// hcTerminalVar reports whether the variable is one the terminal gives its
// processes: its HC_* values, the token its terminal signs restore records
// with, and what names the terminal program.
func hcTerminalVar(name string) bool {
	switch name {
	case "OSC7577_TOKEN", "TERM", "TERM_PROGRAM", "TERM_PROGRAM_VERSION", "COLORTERM":
		return true
	}
	return strings.HasPrefix(name, "HC_")
}

// hcSessionVar reports whether the variable marks the Claude Code session or
// the ccam agent that the environment comes from, and so is not the worker's.
func hcSessionVar(name string) bool {
	switch name {
	case "CLAUDECODE", "CLAUDE_CODE_SESSION_ID", "CLAUDE_CODE_ENTRYPOINT", "CLAUDE_PID",
		"CCAM_PROFILE", "CCAM_RELAY", launcher.NoAutoSwitchEnv, agentEnv:
		return true
	}
	return false
}

// hcHost is herdr-core as the pane host: a worker runs in a terminal it starts
// (`hc run`), whose address is the place. Every run opens a terminal of its own
// (followUp and afterLimit have none to reuse), and each hc call but `wait`
// has a timeout of its own (herdrTimeout).
type hcHost struct{ bin string }

func (hcHost) at(terminal string) string { return "Herdr terminal " + terminal }

func (hcHost) dryRun() string { return "a Herdr terminal" }

// start opens the worker's terminal and starts the entry in it: `hc run --bg`
// with the entry as the command, behind `env` for the paths the caller's ccam
// uses (hcEnvArgs). The terminal is the app's, so it does not have the
// caller's environment: the entry takes it from the launch file (workerEnviron)
// and records its terminal as the pane itself, which is why the record is not
// saved again here. Dispatchers take turns, so that agents started together see
// each other's terminals and do not take the same name.
func (h hcHost) start(w *herdrWorker) error {
	if err := h.open(w); err != nil {
		return fmt.Errorf("herdr-core could not start the agent in a Herdr terminal (%v)", err)
	}
	return nil
}

func (h hcHost) open(w *herdrWorker) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	l, err := waitLock(filepath.Join(w.a.e.paths.State, "panes.lock"), 30*time.Second)
	if err != nil {
		return err
	}
	defer l.Unlock()
	if err := w.save(agentStarting, ""); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(w.ctx, herdrTimeout)
	live, err := hcLive(ctx, h.bin)
	cancel()
	if err != nil {
		return err
	}
	args := []string{"run", "--bg", "--json", "--no-notify", "--name", hcWorkerName(w.rec.Account, live), "--cwd", w.rec.Cwd,
		"--label", "ccam.account=" + w.rec.Account, "--", "/usr/bin/env"}
	args = append(args, hcEnvArgs(os.Environ())...)
	args = append(args, self, "agent", "--in-pane", w.id)
	ctx, cancel = context.WithTimeout(w.ctx, herdrTimeout)
	out, err := herdrRun(ctx, h.bin, args...)
	cancel()
	if err != nil {
		return err
	}
	var res struct {
		Address string `json:"address"`
	}
	if err := json.Unmarshal(out, &res); err != nil {
		return err
	}
	if res.Address == "" {
		return errors.New("hc run gave no terminal address")
	}
	w.pane, w.opened = res.Address, true
	return nil
}

func (hcHost) notTaken() error { return errors.New("the Herdr terminal did not start ccam") }

// entryFailed is the error for an entry that failed before claude ran, which
// the terminal shows; it stays for the person to read.
func (hcHost) entryFailed(terminal string) error {
	return fmt.Errorf("the agent's ccam in Herdr terminal %s failed; see it with: hc read %s", terminal, terminal)
}

// unseen leaves the terminal: ccam has stopped the worker (end), which ends the
// terminal's process, and what it shows may say why herdr-core saw no Claude
// Code.
func (hcHost) unseen(terminal string) error {
	return fmt.Errorf("herdr-core did not see the agent's Claude Code start in Herdr terminal %s, so ccam stopped it", terminal)
}

// announce says where the worker runs. The terminal is already named for its
// account (hc run's --name and --label).
func (hcHost) announce(_ context.Context, w *herdrWorker, who string) {
	fmt.Fprintf(w.a.e.stderr, "ccam: agent runs as %s in Herdr terminal %s; session %s\n", who, w.pane, w.id)
}

// notify has nothing to add to the waiting line: the Herdr app shows a worker
// that waits for the person.
func (hcHost) notify(context.Context, *herdrWorker) {}

// discard undoes a terminal this run opened for a worker that did not start:
// it is killed, given paneEndWait to finish, and removed.
func (h hcHost) discard(terminal string) {
	h.call("kill", terminal)
	h.remove(terminal)
}

// ended removes the terminal of a run that has ended done or moved, once it has
// finished; after a failure or a stop it stays, for `hc read`. Only a terminal
// this run opened is touched.
func (h hcHost) ended(w *herdrWorker, state string) {
	if w.opened && (state == agentDone || state == agentMoved) {
		h.remove(w.pane)
	}
}

func (hcHost) followUp(*env, string) string { return "" }

func (hcHost) afterLimit(*herdrWorker, bool) string { return "" }

// call runs one hc call whose answer does not matter, with a timeout of its
// own.
func (h hcHost) call(args ...string) {
	ctx, cancel := context.WithTimeout(context.Background(), herdrTimeout)
	_, _ = herdrRun(ctx, h.bin, args...)
	cancel()
}

// remove waits, at most paneEndWait, for the terminal to finish (herdr-core no
// longer having it counts), then removes it.
func (h hcHost) remove(terminal string) {
	for end := time.Now().Add(paneEndWait); ; hcPause(context.Background(), panePoll) {
		ctx, cancel := context.WithTimeout(context.Background(), herdrTimeout)
		t, err := hcGet(ctx, h.bin, terminal)
		cancel()
		if err != nil || t.State == "finished" || !time.Now().Before(end) {
			break
		}
	}
	h.call("rm", terminal)
}

// hcClaude is the status of the Claude Code in terminal t, and false when t
// shows another app or none. Claude's error (the API refused the turn) counts as
// idle: waitTurn then lets the conversation say how the turn ended.
func hcClaude(t hcTerminal) (string, bool) {
	s := t.Status
	if s == nil || s.App != "claude-code" || s.State == "" {
		return "", false
	}
	if s.State == "error" {
		return "idle", true
	}
	return s.State, true
}

func (h hcHost) status(ctx context.Context, terminal string) (string, bool) {
	t, err := hcGet(ctx, h.bin, terminal)
	if err != nil {
		return "", false
	}
	return hcClaude(t)
}

const (
	// hcWaitSpan is how long one `hc wait` runs before the status is looked at
	// again.
	hcWaitSpan = 10
	// hcWaitFloor is how long `hc wait` has to take for the loop not to pause:
	// it returns at once when the terminal already has a status it waits for.
	hcWaitFloor = 500 * time.Millisecond
)

// hcPause waits d, or until ctx ends; tests replace it.
var hcPause = func(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

// wait returns the status of the Claude Code in the terminal as soon as it is
// one of until (idle, done or blocked when there is none), and the context's
// error when ctx ends first. It looks at the terminal, and when it has none of
// them lets `hc wait` hold the call for hcWaitSpan seconds: hc's answer and exit
// status do not matter (a timeout is the usual end), the terminal is looked at
// again either way. A finished terminal is an error: nothing there will change.
func (h hcHost) wait(ctx context.Context, terminal string, until ...string) (string, error) {
	if len(until) == 0 {
		until = []string{"idle", "done", "blocked"}
	}
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		getCtx, cancel := context.WithTimeout(ctx, herdrTimeout)
		t, err := hcGet(getCtx, h.bin, terminal)
		cancel()
		if err != nil {
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			return "", err
		}
		if t.State == "finished" {
			return "", fmt.Errorf("the Herdr terminal %s has finished", terminal)
		}
		if status, ok := hcClaude(t); ok && slices.Contains(until, status) {
			return status, nil
		}
		began := time.Now()
		_, _ = herdrRun(ctx, h.bin, "wait", terminal, "--timeout", strconv.Itoa(hcWaitSpan), "--json")
		if time.Since(began) < hcWaitFloor {
			hcPause(ctx, hcWaitFloor)
		}
	}
}
