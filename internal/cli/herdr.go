package cli

import (
	"bytes"
	"cmp"
	"context"
	"io"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/launcher"
	"github.com/jhyunwoo/ccam/internal/mcp"
	"github.com/jhyunwoo/ccam/internal/session"
	"github.com/jhyunwoo/ccam/internal/transcript"
)

// herdr takes a restore command as an argv it quotes into a shell line, so
// the argv stays small and plain.
const (
	herdrMaxElements = 64
	herdrMaxBytes    = 8 * 1024
)

// herdrArgvOK reports whether herdr may be given argv to restore a pane
// with: at most 64 elements and 8 KiB in all, and no ' or control character
// (below 0x20, or 0x7f) in any element.
func herdrArgvOK(argv []string) bool {
	if len(argv) > herdrMaxElements {
		return false
	}
	total := 0
	for _, a := range argv {
		if total += len(a); total > herdrMaxBytes {
			return false
		}
		for i := 0; i < len(a); i++ {
			if c := a[i]; c == '\'' || c < 0x20 || c == 0x7f {
				return false
			}
		}
	}
	return true
}

// herdrResumeArgv is resumeArgv for herdr, which takes the argv as a restore
// command (herdrArgvOK).
func herdrResumeArgv(account, id string, userArgs []string, mode, effort string) ([]string, bool) {
	return resumeArgv(account, id, userArgs, mode, effort, herdrArgvOK)
}

// resumeArgv is the command that restores the conversation id as the
// account: `ccam run <account> --resume <id>` with the claude args a relay
// hop would give the session after it (launcher.HopArgs: what the session
// started with that resuming does not restore, its permission mode and
// effort; bypass only when the session started with it or allowed it). A
// session started with --no-auto-switch (the hook inherits its mark) is
// restored with it: `ccam run --no-auto-switch <account> …`.
//
// fits says whether the host that keeps the command (herdr, herdr-core) takes
// an argv. When it refuses those args (a ' in a system prompt for herdr, a
// record over 8 KiB for herdr-core, too many flags for both) it falls back to
// the state alone, the mode and effort (and the bypass the original args
// allowed), and says no when even that does not fit.
func resumeArgv(account, id string, userArgs []string, mode, effort string, fits func([]string) bool) ([]string, bool) {
	base := []string{"ccam", "run"}
	if os.Getenv(launcher.NoAutoSwitchEnv) != "" {
		base = append(base, "--no-auto-switch")
	}
	base = append(base, account, "--resume", id)
	args, _ := launcher.HopArgs(userArgs, mode, effort)
	if argv := append(slices.Clone(base), args...); fits(argv) {
		return argv, true
	}
	var allow []string
	if launcher.AllowsBypass(userArgs) {
		allow = []string{"--allow-dangerously-skip-permissions"}
	} else if mode == "bypassPermissions" {
		mode = ""
	}
	state, _ := launcher.WithState(allow, mode, effort)
	if argv := append(base, state...); fits(argv) {
		return argv, true
	}
	return nil, false
}

// claudeUserArgs is what the person gave claude, from the argv of the
// Claude Code process: argv without argv[0] and without the first --mcp-config
// that is ccam's own (launcher.applyMCP adds it, so a restore through ccam
// adds it again). The script path of a node-run claude stays, as the one
// non-flag CarryArgs drops with the prompt.
func claudeUserArgs(e *env, cfg *config.Config, prof *config.Profile, argv []string) []string {
	if len(argv) == 0 {
		return nil
	}
	args := slices.Clone(argv[1:])
	if folder := prof.Share.Get("mcp"); folder != config.Local && cfg.Strategy() != config.MCPSync {
		flag := "--mcp-config=" + mcp.Path(e.paths.GroupDir(folder))
		if i := slices.Index(args, flag); i >= 0 {
			args = slices.Delete(args, i, i+1)
		}
	}
	return args
}

// claudeStartArgs is the argv of the Claude Code process claudePID (the
// hook's CLAUDE_PID) to restore from, which must be an ancestor of this
// process. When Claude Code started itself again (the case
// launcher.RelayChild describes) the one it started has the same program as
// its parent, and the parent has the arguments the person gave. A variable
// so tests can stand in for it.
var claudeStartArgs = func(claudePID int) ([]string, bool) {
	if !session.IsAncestor(claudePID) {
		return nil, false
	}
	pid := claudePID
	if parent, ok := session.Parent(claudePID); ok && sameProgram(parent, claudePID) {
		pid = parent
	}
	return session.Args(pid)
}

// sameProgram reports whether processes a and b run the same executable file.
func sameProgram(a, b int) bool {
	pa, ok1 := session.Exe(a)
	pb, ok2 := session.Exe(b)
	if !ok1 || !ok2 {
		return false
	}
	fa, err1 := os.Stat(pa)
	fb, err2 := os.Stat(pb)
	return err1 == nil && err2 == nil && os.SameFile(fa, fb)
}

// herdrBin is the herdr program and the pane the process runs in, from the
// environment herdr gives a pane's processes: HERDR_ENV is "1" and both
// HERDR_BIN_PATH and HERDR_PANE_ID are set.
func herdrBin() (bin, pane string, ok bool) {
	bin, pane = os.Getenv("HERDR_BIN_PATH"), os.Getenv("HERDR_PANE_ID")
	return bin, pane, os.Getenv("HERDR_ENV") == "1" && bin != "" && pane != ""
}

// herdrTimeout is how long each call to herdr may take; a hook must not
// wait on a herdr that does not answer.
const herdrTimeout = 2 * time.Second

// herdrRun runs bin with args, in this environment, and returns what it
// printed. What it says on stderr is dropped, and a child that holds on to
// its pipes after the context ends does not keep this waiting (WaitDelay).
// A variable so tests can stand in for herdr.
var herdrRun = func(ctx context.Context, bin string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, bin, args...)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, io.Discard
	cmd.WaitDelay = 100 * time.Millisecond
	err := cmd.Run()
	return out.Bytes(), err
}

// hookHerdr tells herdr, about the pane this Claude Code runs in, which
// account it is (the label shown for the agent, "claude · work", as the
// terminal title says it) and how to reopen the conversation after herdr
// restarts (`ccam run <account> --resume <id>` with the state of the session,
// herdrResumeArgv). The label goes out for any session of a registered
// account; the restore command only for a conversation that is the account's
// own (ownTranscript). A subagent's stop is not the session's. herdr failing
// to answer is not the hook's failure: it never returns an error.
func hookHerdr(e *env, in hookInput, cfg *config.Config) error {
	bin, pane, ok := herdrBin()
	if !ok || in.AgentID != "" || !sessionID(in.SessionID) {
		return nil
	}
	p, ok := cfg.Find(os.Getenv("CCAM_PROFILE"))
	if !ok {
		return nil
	}
	// Each report carries the time as its sequence, so that herdr takes the
	// later of two reports from the same source.
	seq := func() string { return strconv.FormatInt(time.Now().UnixNano(), 10) }
	calls := [][]string{{"pane", "report-metadata", pane, "--source", "ccam", "--agent", "claude",
		"--display-agent", "claude \u00b7 " + p.Name, "--seq", seq()}}
	if ownTranscript(e, p, in.SessionID, in.Transcript) {
		mode := in.PermissionMode
		if mode == "" {
			mode = transcript.LastPermissionMode(in.Transcript)
		}
		var userArgs []string
		pid, _ := strconv.Atoi(os.Getenv("CLAUDE_PID"))
		if argv, ok := claudeStartArgs(pid); ok {
			userArgs = claudeUserArgs(e, cfg, p, argv)
		}
		if argv, ok := herdrResumeArgv(p.Name, in.SessionID, userArgs, mode, cmp.Or(in.Effort.Level, os.Getenv("CLAUDE_EFFORT"))); ok {
			calls = append(calls, append([]string{"pane", "report-agent-session", pane, "--source", "ccam", "--agent", "claude", "--seq", seq(), "--"}, argv...))
		}
	}
	var wg sync.WaitGroup
	for _, args := range calls {
		wg.Go(func() {
			ctx, cancel := context.WithTimeout(context.Background(), herdrTimeout)
			defer cancel()
			_, _ = herdrRun(ctx, bin, args...)
		})
	}
	wg.Wait()
	return nil
}
