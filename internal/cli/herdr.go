package cli

import (
	"os"
	"slices"

	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/launcher"
	"github.com/jhyunwoo/ccam/internal/mcp"
	"github.com/jhyunwoo/ccam/internal/session"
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

// herdrResumeArgv is the command that restores the conversation id as the
// account: `ccam run <account> --resume <id>` with the claude args a relay
// hop would give the session after it (launcher.HopArgs: what the session
// started with that resuming does not restore, its permission mode and
// effort; bypass only when the session started with it or allowed it).
//
// When those args break herdr's rules (a ' in a system prompt, too many
// flags) it falls back to the state alone, the mode and effort, and says no
// when even that breaks them.
func herdrResumeArgv(account, id string, userArgs []string, mode, effort string) ([]string, bool) {
	base := []string{"ccam", "run", account, "--resume", id}
	args, _ := launcher.HopArgs(userArgs, mode, effort)
	if argv := append(slices.Clone(base), args...); herdrArgvOK(argv) {
		return argv, true
	}
	if mode == "bypassPermissions" && !launcher.AllowsBypass(userArgs) {
		mode = ""
	}
	state, _ := launcher.WithState(nil, mode, effort)
	if argv := append(base, state...); herdrArgvOK(argv) {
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
