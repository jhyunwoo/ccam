package cli

import (
	"cmp"
	"context"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"sync"

	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/session"
	"github.com/jhyunwoo/ccam/internal/transcript"
)

// hcBin is the herdr-core program (herdr-core, else hc) and the Herdr app
// terminal the process runs in, which is the HC_TERMINAL_ID the app gives its
// terminals' processes. It says no inside a herdr pane (herdrBin), which wins
// whatever HC_* says, and without a program to call: a terminal reached over
// ssh, or an app that is gone, leaves HC_TERMINAL_ID with nothing behind it.
func hcBin() (bin, terminal string, ok bool) {
	if _, _, inHerdr := herdrBin(); inHerdr {
		return "", "", false
	}
	terminal = os.Getenv("HC_TERMINAL_ID")
	if terminal == "" {
		return "", "", false
	}
	for _, name := range []string{"herdr-core", "hc"} {
		if path, err := exec.LookPath(name); err == nil {
			return path, terminal, true
		}
	}
	return "", "", false
}

// claudeTTY is the terminal device Claude Code (the hook's CLAUDE_PID) runs
// on. A variable so tests can stand in for it.
var claudeTTY = session.TTY

// hookHerdrCore is hookHerdr for the Herdr app (herdr-core, `hc`): it labels
// the terminal this Claude Code runs in with the account, and tells herdr-core
// how to reopen the conversation after the app restarts: `ccam run <account>
// --resume <id>` with the state of the session, as a record Claude Code's
// terminal gets (resumeFrame, signed with OSC7577_TOKEN). The label goes out
// for any session of a registered account; the record only for a conversation
// that is the account's own (ownTranscript), on Linux and macOS, with a token,
// when CLAUDE_PID is a process above this hook, and with a terminal of Claude
// Code's to write it to. The two do not depend on each other, and neither
// failing is the hook's failure: it never returns an error, and says nothing.
func hookHerdrCore(e *env, in hookInput, cfg *config.Config, bin, terminal string) error {
	if in.AgentID != "" || !sessionID(in.SessionID) {
		return nil
	}
	p, ok := cfg.Find(os.Getenv("CCAM_PROFILE"))
	if !ok {
		return nil
	}
	var wg sync.WaitGroup
	wg.Go(func() {
		ctx, cancel := context.WithTimeout(context.Background(), herdrTimeout)
		defer cancel()
		_, _ = herdrRun(ctx, bin, "label", terminal, "ccam.account="+p.Name)
	})
	if path, frame, ok := hcRestore(e, in, cfg, p); ok {
		_ = writeTTY(path, []byte(frame))
	}
	wg.Wait()
	return nil
}

// hcRestore is the record that restores the session in of account p, and the
// terminal device to write it to; ok is false when any of what it needs is
// missing (hookHerdrCore). The command is built as hookHerdr's is, and when
// herdr-core would not take it (resumeFrame) shrinks as resumeArgv does. The
// folder is the one the session started in (CLAUDE_PROJECT_DIR), not the hook
// input's cwd, which follows a cd in Claude Code's shell.
func hcRestore(e *env, in hookInput, cfg *config.Config, p *config.Profile) (path, frame string, ok bool) {
	token := os.Getenv("OSC7577_TOKEN")
	if runtime.GOOS == "windows" || token == "" || !ownTranscript(e, p, in.SessionID, in.Transcript) {
		return "", "", false
	}
	pid, _ := strconv.Atoi(os.Getenv("CLAUDE_PID"))
	if !session.IsAncestor(pid) {
		return "", "", false
	}
	path, ok = claudeTTY(pid)
	if !ok {
		return "", "", false
	}
	mode := in.PermissionMode
	if mode == "" {
		mode = transcript.LastPermissionMode(in.Transcript)
	}
	var userArgs []string
	if argv, ok := claudeStartArgs(pid); ok {
		userArgs = claudeUserArgs(e, cfg, p, argv)
	}
	at, cwd := clock(), os.Getenv("CLAUDE_PROJECT_DIR")
	record := func(argv []string) (string, bool) { return resumeFrame(token, pid, at, argv, cwd) }
	argv, ok := resumeArgv(p.Name, in.SessionID, userArgs, mode, cmp.Or(in.Effort.Level, os.Getenv("CLAUDE_EFFORT")),
		func(argv []string) bool { _, ok := record(argv); return ok })
	if !ok {
		return "", "", false
	}
	frame, ok = record(argv)
	return path, frame, ok
}
