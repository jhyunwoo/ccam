package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The calls below are what `ccam agent --pane` asks herdr-core (`hc`), the
// Herdr app's engine, each a thin wrapper over herdrRun that takes the caller's
// context. An error is hc's exit status or an answer that does not have what
// the call needs.

// hcTerminal is the part of a terminal's JSON (`hc get --json`, and each of
// `hc ls --json`'s terminals) that ccam reads: its address ("t5"), its name,
// whether it is "live" or "finished", and the status of the app in it, if any.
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
// terminal is not in its list, and its name is free again.
func hcLive(ctx context.Context, bin string) ([]string, error) {
	out, err := herdrRun(ctx, bin, "ls", "--json")
	if err != nil {
		return nil, err
	}
	var res struct {
		Terminals []hcTerminal `json:"terminals"`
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
	var environ []string
	for _, kv := range caller {
		if name := envName(kv); !hcTerminalVar(name) && !hcSessionVar(name) {
			environ = append(environ, kv)
		}
	}
	for _, kv := range own {
		if hcTerminalVar(envName(kv)) {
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
		"CCAM_PROFILE", "CCAM_RELAY", agentEnv:
		return true
	}
	return false
}

// hcHost is herdr-core as the pane host: a worker runs in a terminal it starts
// (`hc run`), whose address is the place.
type hcHost struct{ bin string }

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
