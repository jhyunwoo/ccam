package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/jhyunwoo/ccam/internal/launcher"
	"github.com/jhyunwoo/ccam/internal/mcp"
	"github.com/jhyunwoo/ccam/internal/profile"
	"github.com/jhyunwoo/ccam/internal/signin"
	"github.com/jhyunwoo/ccam/internal/tui"
)

// signInTimeout bounds one account's `claude mcp list` on the Sign-ins tab,
// which waits for every server to answer.
var signInTimeout = 60 * time.Second

// SignInCheck runs `claude mcp list` as account in the current folder (so
// the folder's own servers are listed too) and reports the servers that
// need a sign-in. A dry run runs nothing: the list writes Claude Code's
// needs-auth cache and sign-in entries.
func (b backend) SignInCheck(account string) tui.SignInFound {
	found := tui.SignInFound{Account: account}
	if err := b.changing(); err != nil {
		found.Err = err
		return found
	}
	cfg, p, err := b.e.loadProfile(account)
	if err != nil {
		found.Err = err
		return found
	}
	dir := profile.Dir(b.e.paths, p)
	if id, _ := profile.ReadIdentity(dir); id != nil {
		found.Email, found.UUID = id.Email, id.AccountUUID
	}
	bin, err := launcher.ResolveClaude(b.e.paths, cfg.ClaudeBin)
	if err != nil {
		found.Err = err
		return found
	}
	ctx, cancel := context.WithTimeout(context.Background(), signInTimeout)
	defer cancel()
	c, err := launcher.ClaudeCommand(ctx, bin, "mcp", "list")
	if err != nil {
		found.Err = err
		return found
	}
	c.Env = launcher.ProfileEnv(b.e.paths, os.Environ(), dir, p.Name)
	var stderr bytes.Buffer
	c.Stderr = &stderr
	c.WaitDelay = agentsWaitDelay // as asAccount: claude may leave a process behind
	out, err := c.Output()
	switch {
	case ctx.Err() != nil:
		found.Err = fmt.Errorf("claude mcp list did not finish within %s", signInTimeout)
	case errors.Is(err, exec.ErrWaitDelay): // claude itself ended well
		found.Servers = signin.NeedsAuth(out)
	case err != nil:
		found.Err = fmt.Errorf("claude mcp list: %w", err)
		if msg := firstLine(stderr.String()); msg != "" {
			found.Err = fmt.Errorf("%w: %s", found.Err, msg)
		}
	default:
		found.Servers = signin.NeedsAuth(out)
	}
	return found
}

// firstLine is the first line of s that is not blank, trimmed.
func firstLine(s string) string {
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			return l
		}
	}
	return ""
}

// launchSignIn is the Manager's Launch: `claude mcp login <server>
// --no-browser` as the account, found in the config when the login starts,
// since the dashboard may have been open while it was renamed or removed.
// Ending ctx kills the login.
func (b backend) launchSignIn(ctx context.Context, k signin.Key) (signin.Proc, error) {
	if err := b.changing(); err != nil { // a login rewrites the account's tokens
		return nil, err
	}
	cfg, p, err := b.e.loadProfile(k.Account)
	if err != nil {
		return nil, err
	}
	bin, err := launcher.ResolveClaude(b.e.paths, cfg.ClaudeBin)
	if err != nil {
		return nil, err
	}
	c, err := launcher.ClaudeCommand(ctx, bin, "mcp", "login", k.Server, "--no-browser")
	if err != nil {
		return nil, err
	}
	// A fixed callback port would make every login of the account want the
	// same port; without one, Claude Code picks a free one.
	environ := slices.DeleteFunc(os.Environ(), func(kv string) bool {
		k, _, _ := strings.Cut(kv, "=")
		return strings.EqualFold(k, "MCP_OAUTH_CALLBACK_PORT")
	})
	c.Env = launcher.ProfileEnv(b.e.paths, environ, profile.Dir(b.e.paths, p), p.Name)
	// On Windows exec ignores ctx: StartPTY's ends the login.
	return signin.StartPTY(ctx, c)
}

// signedIn is the Manager's signedIn: the servers the account has a token
// for, read when asked, or why the login could not be read.
func (b backend) signedIn(account string) (map[string]bool, error) {
	_, p, err := b.e.loadProfile(account)
	if err != nil {
		return nil, err
	}
	return mcp.SignedInErr(profile.Dir(b.e.paths, p), b.e.paths.Home)
}

var errNoSignIns = errors.New("sign-ins are not available here")

func (b backend) SignInWant(keys []signin.Key) {
	if b.signins != nil {
		b.signins.Want(keys)
	}
}

func (b backend) SignInSkip(k signin.Key) {
	if b.signins != nil {
		b.signins.Skip(k)
	}
}

func (b backend) SignInPaste(k signin.Key, line string) error {
	if b.signins == nil {
		return errNoSignIns
	}
	return b.signins.Paste(k, line)
}

// SignInEvents is nil without a Manager: the tab then waits for none.
func (b backend) SignInEvents() <-chan signin.Event {
	if b.signins == nil {
		return nil
	}
	return b.signins.Events()
}

func (b backend) OpenURL(url string) error { return signin.OpenURL(url) }

func (b backend) Remote() bool { return os.Getenv("SSH_CONNECTION") != "" }
