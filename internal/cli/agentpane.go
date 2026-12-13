package cli

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"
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
