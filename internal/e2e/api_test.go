package e2e

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestAPIKeyAccount(t *testing.T) {
	h := newHarness(t)
	h.addAccounts()
	envFile := filepath.Join(h.home, "env")
	names := "FAKE_ENV_NAMES=ANTHROPIC_API_KEY,ANTHROPIC_AUTH_TOKEN,ANTHROPIC_BASE_URL,ANTHROPIC_MODEL,CLAUDE_CODE_OAUTH_TOKEN,CLAUDE_CODE_USE_BEDROCK"
	seen := func() string {
		data, _ := os.ReadFile(envFile)
		os.Remove(envFile)
		return string(data)
	}

	r := h.run("", nil, "ccam", "add", "gw", "--api", "--base-url", "https://llm.example.com/v1", "--auth", "bearer",
		"--model", "claude-sonnet-5-5", "--key-from", "env:GW_KEY")
	if r.code != 0 || !strings.Contains(r.stdout, "gw (API: llm.example.com) added") || !strings.Contains(r.stderr, "$GW_KEY") {
		t.Fatalf("add: %+v", r)
	}
	if out := h.ok("ccam", "list"); !strings.Contains(out, "(API: llm.example.com)") {
		t.Fatalf("list:\n%s", out)
	}

	// The key and endpoint reach claude; inherited credentials do not.
	inherited := []string{"FAKE_ENV_FILE=" + envFile, names, "GW_KEY=sk-gw-123", "ANTHROPIC_API_KEY=sk-from-shell",
		"CLAUDE_CODE_OAUTH_TOKEN=oauth-from-shell", "CLAUDE_CODE_USE_BEDROCK=1"}
	if r := h.run("", inherited, "ccam", "gw", "-p", "hi"); r.code != 0 {
		t.Fatalf("launch: %+v", r)
	}
	want := "ANTHROPIC_AUTH_TOKEN=sk-gw-123\nANTHROPIC_BASE_URL=https://llm.example.com/v1\nANTHROPIC_MODEL=claude-sonnet-5-5\n"
	if got := seen(); got != want {
		t.Fatalf("env:\n%s\nwant:\n%s", got, want)
	}
	// The dry run shows the endpoint and where the key comes from, not the key.
	out := h.run("", inherited, "ccam", "--dry-run", "gw", "-p", "hi").stdout
	keyRef := `ANTHROPIC_AUTH_TOKEN="$GW_KEY"`
	if runtime.GOOS == "windows" {
		keyRef = "$env:ANTHROPIC_AUTH_TOKEN=$env:GW_KEY;"
	}
	for _, s := range []string{"ANTHROPIC_BASE_URL", "llm.example.com/v1", "ANTHROPIC_MODEL", "CCAM_PROFILE", keyRef, "ANTHROPIC_API_KEY"} {
		if !strings.Contains(out, s) {
			t.Errorf("dry run lacks %q: %s", s, out)
		}
	}
	if strings.Contains(out, "sk-gw-123") || strings.Contains(out, "sk-from-shell") {
		t.Fatalf("dry run shows a key: %s", out)
	}
	// A plain account keeps whatever the shell has.
	h.run("", inherited, "ccam", "work", "-p", "hi")
	if got := seen(); !strings.Contains(got, "ANTHROPIC_API_KEY=sk-from-shell") {
		t.Fatalf("plain account env:\n%s", got)
	}

	// An empty key stops the launch before claude starts.
	os.Remove(h.log)
	if r := h.run("", []string{"GW_KEY="}, "ccam", "gw", "-p", "hi"); r.code == 0 || !strings.Contains(r.stderr, "$GW_KEY") {
		t.Fatalf("empty key: %+v", r)
	}
	if _, err := os.Stat(h.log); err == nil {
		t.Fatal("claude ran without a key")
	}

	// command: sources are run at launch only, never by a dry run.
	marker := filepath.Join(h.home, "command-ran")
	cmd := "echo sk-cmd-456 && echo ran > " + marker
	if runtime.GOOS == "windows" {
		cmd = "echo sk-cmd-456&& echo ran > " + marker
	}
	h.ok("ccam", "add", "direct", "--api", "--key-from", "command:"+cmd)
	h.ok("ccam", "--dry-run", "direct", "-p", "hi")
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a dry run ran the key command")
	}
	h.run("", []string{"FAKE_ENV_FILE=" + envFile, names}, "ccam", "direct", "-p", "hi")
	if got := seen(); got != "ANTHROPIC_API_KEY=sk-cmd-456\n" {
		t.Fatalf("command key env: %q", got)
	}

	// No login to run or remove, and usage says API.
	if r := h.run("", nil, "ccam", "login", "gw"); r.code == 0 || !strings.Contains(r.stderr, "API key account") {
		t.Fatalf("login: %+v", r)
	}
	if out := h.run("", nil, "ccam", "usage").stdout; !strings.Contains(out, "gw") || !strings.Contains(out, "API") {
		t.Fatalf("usage:\n%s", out)
	}
	if r := h.run("", nil, "ccam", "add", "bad", "--api", "--key-from", "file:/x"); r.code == 0 {
		t.Fatal("a bad key source was accepted")
	}
	if r := h.run("", nil, "ccam", "add", "bad", "--base-url", "https://x"); r.code == 0 || !strings.Contains(r.stderr, "--api") {
		t.Fatalf("--base-url without --api: %+v", r)
	}
}

// A setup-token account passes its token to Claude Code and nothing else:
// the value is in no file and no output. It has no login, and it is an
// automatic choice only once its usage is known.
func TestSetupTokenAccount(t *testing.T) {
	h := newHarness(t)
	h.addAccounts()
	const secret = "sk-ant-oat01-secret"
	envFile := filepath.Join(h.home, "env")
	names := "FAKE_ENV_NAMES=ANTHROPIC_API_KEY,ANTHROPIC_AUTH_TOKEN,ANTHROPIC_BASE_URL,ANTHROPIC_MODEL,CLAUDE_CODE_OAUTH_TOKEN"
	shown := func(r result) {
		t.Helper()
		if strings.Contains(r.stdout+r.stderr, secret) {
			t.Fatalf("the token was printed: %+v", r)
		}
	}

	r := h.run("", nil, "ccam", "add", "tok", "--token-from", "env:TOK")
	if r.code != 0 || !strings.Contains(r.stdout, "tok (setup-token) added") || !strings.Contains(r.stderr, "the token comes from $TOK, which is empty") {
		t.Fatalf("add: %+v", r)
	}
	if out := h.ok("ccam", "list"); !strings.Contains(out, "(setup-token)") {
		t.Fatalf("list:\n%s", out)
	}
	for _, bad := range [][]string{
		{"add", "bad", "--token-from", "file:/x"},
		{"add", "bad", "--token-from", "env:TOK", "--api", "--key-from", "env:K"},
		{"add", "bad", "--token-from", "env:TOK", "--base-url", "https://x"},
		{"add", "--token-from", "env:TOK"},
	} {
		if r := h.run("", nil, append([]string{"ccam"}, bad...)...); r.code == 0 {
			t.Fatalf("%v was accepted", bad)
		}
	}

	// The token reaches claude; a key or token of the shell does not.
	inherited := []string{"FAKE_ENV_FILE=" + envFile, names, "TOK=" + secret, "ANTHROPIC_API_KEY=sk-from-shell", "CLAUDE_CODE_OAUTH_TOKEN=oauth-from-shell"}
	r = h.run("", inherited, "ccam", "tok", "-p", "hi")
	if data, _ := os.ReadFile(envFile); r.code != 0 || string(data) != "CLAUDE_CODE_OAUTH_TOKEN="+secret+"\n" {
		t.Fatalf("launch: %+v\nenv: %q", r, data)
	}
	shown(r)
	// A dry run names the variable the token comes from.
	r = h.run("", inherited, "ccam", "--dry-run", "tok", "-p", "hi")
	ref := `CLAUDE_CODE_OAUTH_TOKEN="$TOK"`
	if runtime.GOOS == "windows" {
		ref = "$env:CLAUDE_CODE_OAUTH_TOKEN=$env:TOK;"
	}
	if r.code != 0 || !strings.Contains(r.stdout, ref) {
		t.Fatalf("dry run: %+v", r)
	}
	shown(r)
	// Neither the settings nor ccam's state hold it.
	filepath.WalkDir(h.home, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || path == envFile {
			return nil
		}
		if data, _ := os.ReadFile(path); strings.Contains(string(data), secret) {
			t.Errorf("%s holds the token", path)
		}
		return nil
	})
	if cfg, _ := os.ReadFile(filepath.Join(h.home, "config", "config.toml")); !strings.Contains(string(cfg), "setup-token") || !strings.Contains(string(cfg), "env:TOK") {
		t.Fatalf("config.toml:\n%s", cfg)
	}

	// Without the token nothing starts, and a failing command shows none.
	os.Remove(h.log)
	if r := h.run("", []string{"TOK="}, "ccam", "tok", "-p", "hi"); r.code == 0 || !strings.Contains(r.stderr, "the token comes from $TOK, which is empty") {
		t.Fatalf("empty token: %+v", r)
	}
	fails := "echo " + secret + "; exit 3"
	if runtime.GOOS == "windows" {
		fails = "echo " + secret + "& exit 3"
	}
	h.ok("ccam", "add", "cmd", "--token-from", "command:"+fails)
	r = h.run("", nil, "ccam", "cmd", "-p", "hi")
	if r.code == 0 || !strings.Contains(r.stderr, "the token command failed") {
		t.Fatalf("failing command: %+v", r)
	}
	shown(r)
	if _, err := os.Stat(h.log); err == nil {
		t.Fatal("claude ran without a token")
	}
	h.ok("ccam", "remove", "cmd", "--yes")

	// No login to run or remove.
	for _, verb := range []string{"login", "logout"} {
		if r := h.run("", nil, "ccam", verb, "tok"); r.code == 0 || !strings.Contains(r.stderr, "tok is a setup-token account") {
			t.Fatalf("%s: %+v", verb, r)
		}
	}

	// Its usage is unknown, so no automatic choice takes it, even when
	// every other account is full.
	h.usageNow(map[string]int{"personal": 100, "work": 100})
	if out := h.ok("ccam", "usage"); !strings.Contains(out, "usage not known yet (setup-token") {
		t.Fatalf("usage:\n%s", out)
	}
	if out := h.ok("ccam", "usage", "--json"); !strings.Contains(out, `"status": "unknown"`) {
		t.Fatalf("usage --json:\n%s", out)
	}
	if r := h.run("", nil, "ccam", "pick"); r.code != 75 || r.stdout != "" {
		t.Fatalf("pick with unknown usage: %+v", r)
	}
	h.ok("ccam", "work", "-p", "hi")
	if r := h.run("", nil, "ccam", "--dry-run", "next"); r.code != 0 || !strings.Contains(r.stderr, "→ work → personal") {
		t.Fatalf("next with unknown usage: %+v", r)
	}
	// The status line of one of its sessions says it; then it is chosen.
	line := `{"rate_limits":{"five_hour":{"used_percentage":30,"resets_at":` + strconv.FormatInt(time.Now().Add(2*time.Hour).Unix(), 10) + `}}}`
	if r := h.run(line, []string{"CCAM_PROFILE=tok"}, "ccam", "statusline"); r.code != 0 {
		t.Fatalf("statusline: %+v", r)
	}
	if out := h.ok("ccam", "usage"); !strings.Contains(out, "30%") || strings.Contains(out, "not known yet") {
		t.Fatalf("usage after the status line:\n%s", out)
	}
	// Whose subscription it is cannot be told, so only --cross-org takes it.
	if r := h.run("", nil, "ccam", "pick"); r.code != 75 {
		t.Fatalf("pick: %+v", r)
	}
	if out := h.ok("ccam", "pick", "--cross-org"); out != "tok\n" {
		t.Fatalf("pick --cross-org: %q", out)
	}
	r = h.run("", []string{"TOK=" + secret}, "ccam", "--dry-run", "next", "--auto", "--cross-org")
	if r.code != 0 || !strings.Contains(r.stderr, "→ tok") {
		t.Fatalf("next: %+v", r)
	}
	shown(r)
}

// What ccam started from inside a session of a setup-token or API key account
// runs as another account does not get that account's token or key.
func TestSessionTokenStaysWithItsAccount(t *testing.T) {
	h := newHarness(t)
	h.addAccounts()
	const secret = "sk-ant-oat01-FAKE"
	envFile := filepath.Join(t.TempDir(), "env")
	session := []string{"FAKE_ENV_FILE=" + envFile, "FAKE_ENV_NAMES=CLAUDE_CODE_OAUTH_TOKEN,CCAM_API_ACCOUNT,CCAM_PROFILE",
		"CCAM_API_ACCOUNT=1", "CLAUDE_CODE_OAUTH_TOKEN=" + secret, "CCAM_PROFILE=tok"}
	r := h.run("", session, "ccam", "work", "-p", "hi")
	if r.code != 0 || strings.Contains(r.stderr, "is set") {
		t.Fatalf("%+v", r)
	}
	data, err := os.ReadFile(envFile)
	if err != nil || strings.TrimSpace(string(data)) != "CCAM_PROFILE=work" {
		t.Fatalf("work got the token (%v):\n%s", err, data)
	}
}

// A key or token in the shell would quietly replace a login account's own.
func TestLaunchWarnsAboutAuthVariables(t *testing.T) {
	h := newHarness(t)
	h.addAccounts()
	r := h.run("", []string{"ANTHROPIC_API_KEY=sk-x", "CLAUDE_CODE_OAUTH_TOKEN=", "ANTHROPIC_AUTH_TOKEN="}, "ccam", "work", "-p", "hi")
	if r.code != 0 || !strings.Contains(r.stderr, "$ANTHROPIC_API_KEY is set") || !strings.Contains(r.stderr, "work's login") {
		t.Fatalf("%+v", r)
	}
	r = h.run("", []string{"ANTHROPIC_API_KEY=", "CLAUDE_CODE_OAUTH_TOKEN=", "ANTHROPIC_AUTH_TOKEN="}, "ccam", "work", "-p", "hi")
	if strings.Contains(r.stderr, "is set") {
		t.Fatalf("no warning without a value: %+v", r)
	}
}
