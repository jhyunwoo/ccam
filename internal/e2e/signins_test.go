package e2e

import (
	"bytes"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

// signInLink matches the target of an OSC 8 link the fake claude's login
// prints, and captures it.
var signInLink = regexp.MustCompile(`\x1b\]8;[^;\x07\x1b]*;(https://auth\.example\.com/[^\x07\x1b]*)(?:\x07|\x1b\\)`)

// signInLinks are the sign-in link targets the terminal showed, in order,
// with where each one first appeared.
func signInLinks(out string) (links []string, at []int) {
	for _, m := range signInLink.FindAllStringSubmatchIndex(out, -1) {
		link := out[m[2]:m[3]]
		if len(links) == 0 || links[len(links)-1] != link {
			links, at = append(links, link), append(at, m[0])
		}
	}
	return links, at
}

// startSignIns starts the dashboard of accounts work and personal, where
// work needs a sign-in to linear, and opens the Sign-ins tab.
func startSignIns(t *testing.T, extraEnv ...string) (*signInsHarness, *terminal) {
	t.Helper()
	ptyCommand(t, "true") // skips without a terminal helper
	h := newHarness(t)
	mcpDir := t.TempDir()
	for _, name := range []string{"work", "personal"} {
		h.ok("ccam", "add", name, "--no-login")
		// The sign-ins read the login file before they start a login.
		if err := os.WriteFile(filepath.Join(h.profileDir(name), ".credentials.json"),
			[]byte(`{"claudeAiOauth":{"accessToken":"fake","expiresAt":4102444800000}}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(mcpDir, "work.list"),
		[]byte("Checking MCP server health\u2026\n\nlinear: https://x (HTTP) - ! Needs authentication\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Ending the dashboard hangs up the terminal of each login, which alone
	// would end them; claude as this wrapper ignores the hangup, so only the
	// dashboard can end its logins.
	wrapper := filepath.Join(h.home, "claude-nohup")
	if err := os.WriteFile(wrapper, []byte("#!/bin/sh\ntrap '' HUP\nexec "+fakeBin+" \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	cfgFile := filepath.Join(h.home, "config", "config.toml")
	cfg, err := os.ReadFile(cfgFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(cfg, []byte(fakeBin)) {
		t.Fatalf("claude_bin is not the fake claude:\n%s", cfg)
	}
	if err := os.WriteFile(cfgFile, bytes.Replace(cfg, []byte(fakeBin), []byte(wrapper), 1), 0o600); err != nil {
		t.Fatal(err)
	}
	// The links are read from their terminal hyperlinks, which the dashboard
	// writes only for a terminal that supports them: CI runners have no TERM.
	env := append([]string{"TERM=xterm-256color", "FAKE_MCP_DIR=" + mcpDir}, extraEnv...)
	term := h.startTerminal(h.home, "stty rows 24 cols 80; exec "+ccamBin, env...)
	waitShown(t, term, "the dashboard did not show the accounts", func(out string) bool { return strings.Contains(out, "personal") })
	// Accounts, Agents, Tokens, Groups, Folders, Extensions, then Sign-ins.
	for range 6 {
		term.in.Write([]byte("\x1b[C"))
		time.Sleep(50 * time.Millisecond)
	}
	waitShown(t, term, "the Sign-ins tab did not open", func(out string) bool { return strings.Contains(out, "MCP servers each account") })
	return &signInsHarness{h, mcpDir}, term
}

// signInsHarness is a harness with the folder of what each account's
// `claude mcp list` prints.
type signInsHarness struct {
	*harness
	mcpDir string
}

// waitShown waits up to 15 s until done holds for what the terminal showed.
func waitShown(t *testing.T, term *terminal, failure string, done func(out string) bool) string {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		out := term.out.String()
		if done(out) {
			return out
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s:\n%q", failure, out)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// mcpLogins are the fake claude's `mcp login` processes still running.
func mcpLogins(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "darwin" {
		out, err := exec.Command("ps", "-axww", "-o", "pid,command").Output()
		if err != nil {
			t.Fatal(err)
		}
		var left []string
		for _, line := range strings.Split(string(out), "\n") {
			if strings.Contains(line, fakeBin+" mcp login") {
				left = append(left, line)
			}
		}
		return strings.Join(left, "\n")
	}
	out, err := exec.Command("pgrep", "-af", regexp.QuoteMeta(fakeBin)+" mcp login").Output()
	if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 1 {
		return "" // none
	} else if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

// From the dashboard to the end: the Sign-ins tab finds the server work
// needs a sign-in to, shows the link of the login it starts, takes the
// address the browser went to after approving, and the token lands in
// work's login file. Leaving the dashboard ends every login.
func TestSignInsTabEndToEnd(t *testing.T) {
	h, term := startSignIns(t)
	out := waitShown(t, term, "the Sign-ins tab showed no link for work's linear", func(out string) bool {
		links, _ := signInLinks(out)
		return len(links) > 0 && strings.Contains(out, "linear")
	})
	if !strings.Contains(out, "work  linear") {
		t.Fatalf("no row for work's linear:\n%q", out)
	}
	links, _ := signInLinks(out)
	first := links[len(links)-1]
	link, err := url.Parse(first)
	if err != nil {
		t.Fatal(err)
	}
	redirect, err := url.Parse(link.Query().Get("redirect_uri"))
	if err != nil || redirect.Port() == "" {
		t.Fatalf("the link %s has no redirect port: %v", link, err)
	}
	state := link.Query().Get("state")
	if state == "" {
		t.Fatalf("the link %s has no state", link)
	}

	term.in.Write([]byte("p"))
	waitShown(t, term, "p opened no dialog", func(out string) bool { return strings.Contains(out, "Paste the address") })
	term.in.Write([]byte("http://localhost:" + redirect.Port() + "/callback?code=c&state=" + state))
	time.Sleep(100 * time.Millisecond)
	term.in.Write([]byte("\r"))
	waitShown(t, term, "the row did not show the sign-in", func(out string) bool { return strings.Contains(out, "✓ signed in") })
	data, err := os.ReadFile(filepath.Join(h.profileDir("work"), ".credentials.json"))
	if err != nil || !strings.Contains(string(data), `"linear|0000000000000000"`) {
		t.Fatalf("work's login file has no linear sign-in: %s %v", data, err)
	}
	if data, _ := os.ReadFile(filepath.Join(h.profileDir("personal"), ".credentials.json")); strings.Contains(string(data), "mcpOAuth") {
		t.Fatalf("personal's login file was changed: %s", data)
	}

	// A login that still waits for the browser when the dashboard ends: work
	// now also needs notion, and r checks again.
	if err := os.WriteFile(filepath.Join(h.mcpDir, "work.list"), []byte("linear: https://x (HTTP) - ! Needs authentication\n"+
		"notion: https://y (HTTP) - ! Needs authentication\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	term.in.Write([]byte("r"))
	waitShown(t, term, "the check again showed no link for work's notion", func(out string) bool {
		links, _ := signInLinks(out)
		return links[len(links)-1] != first
	})
	// linear has its token now: no login may start again and revoke it.
	if left := mcpLogins(t); !strings.Contains(left, "mcp login notion") || strings.Contains(left, "mcp login linear") {
		t.Fatalf("not only notion's login runs: %q", left)
	}
	term.in.Write([]byte("q"))
	if _, err := term.wait(10 * time.Second); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for left := mcpLogins(t); left != ""; left = mcpLogins(t) {
		if time.Now().After(deadline) {
			t.Fatalf("logins still run after the dashboard ended:\n%s", left)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// Claude Code gives up waiting for the browser after a while; the tab then
// shows the link of a new login (another state) instead of an error.
func TestSignInsRenewsLink(t *testing.T) {
	_, term := startSignIns(t, "FAKE_MCP_LOGIN_WAIT=1s")
	out := waitShown(t, term, "the link was not renewed", func(out string) bool {
		links, _ := signInLinks(out)
		return len(links) >= 2
	})
	links, at := signInLinks(out)
	states := map[string]bool{}
	for _, l := range links[:2] {
		u, err := url.Parse(l)
		if err != nil {
			t.Fatal(err)
		}
		states[u.Query().Get("state")] = true
	}
	if len(states) != 2 {
		t.Fatalf("the renewed link kept its state: %q", links[:2])
	}
	// The third quick timeout in a row fails the sign-in; nothing before the
	// renewed link may.
	if strings.Contains(out[:at[1]], "✗") {
		t.Fatalf("a sign-in failed before the link was renewed:\n%q", out[:at[1]])
	}
	term.in.Write([]byte("q"))
	if _, err := term.wait(10 * time.Second); err != nil {
		t.Fatal(err)
	}
}
