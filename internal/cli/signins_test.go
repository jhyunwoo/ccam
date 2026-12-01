package cli

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jhyunwoo/ccam/internal/signin"
)

// fakeMCP makes claude a script that records, for each account, its
// arguments, CLAUDE_CONFIG_DIR, work folder and whether stdin is a
// terminal in <dir>/<account>.args, .dir, .pwd and .tty, then runs body.
func fakeMCP(t *testing.T, c *testCLI, body string) (dir string) {
	t.Helper()
	dir = t.TempDir()
	t.Setenv("FAKE_MCP_DIR", dir)
	scriptClaude(t, c, `out="$FAKE_MCP_DIR/${CLAUDE_CONFIG_DIR##*/}"
echo "$@" > "$out.args"
echo "$CLAUDE_CONFIG_DIR" > "$out.dir"
pwd -P > "$out.pwd"
if [ -t 0 ]; then echo yes > "$out.tty"; else echo no > "$out.tty"; fi
`+body)
	return dir
}

func readTrim(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(data))
}

func TestSignInCheckRunsMcpList(t *testing.T) {
	c := newTestCLI(t, nil)
	dir := fakeMCP(t, c, `case "${CLAUDE_CONFIG_DIR##*/}" in
personal) printf '\nsomething broke\n    at a stack frame\n' >&2; exit 1 ;;
*) cat "$out.list" ;;
esac`)
	list, err := os.ReadFile(filepath.Join("..", "signin", "testdata", "list.txt"))
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "work.list"), list, 0o600)
	os.WriteFile(filepath.Join(dir, "side.list"), nil, 0o600)
	os.WriteFile(filepath.Join(c.p.ProfileDir("work"), ".claude.json"),
		[]byte(`{"oauthAccount":{"accountUuid":"u-work","emailAddress":"w@example.com"}}`), 0o600)
	cwd := t.TempDir()
	t.Chdir(cwd)
	e, _ := c.env()
	b := backend{e: e}

	got := b.SignInCheck("work")
	if got.Err != nil {
		t.Fatal(got.Err)
	}
	want := signin.NeedsAuth(list)
	if len(want) == 0 || !reflect.DeepEqual(got.Servers, want) {
		t.Errorf("servers %q, want %q", got.Servers, want)
	}
	if got.Account != "work" || got.Email != "w@example.com" || got.UUID != "u-work" {
		t.Errorf("%+v", got)
	}
	if a := readTrim(t, filepath.Join(dir, "work.args")); a != "mcp list" {
		t.Errorf("claude ran with %q", a)
	}
	if d := readTrim(t, filepath.Join(dir, "work.dir")); d != c.p.ProfileDir("work") {
		t.Errorf("CLAUDE_CONFIG_DIR %q, want %q", d, c.p.ProfileDir("work"))
	}
	real, _ := filepath.EvalSymlinks(cwd)
	if p := readTrim(t, filepath.Join(dir, "work.pwd")); p != real {
		t.Errorf("ran in %q, want the current folder %q", p, real)
	}

	// No login: no identity, and nothing to sign in to is no error.
	if got := b.SignInCheck("side"); got.Err != nil || got.Email != "" || got.UUID != "" || len(got.Servers) != 0 {
		t.Errorf("side: %+v", got)
	}
	// A failing claude is an error with the first line it said, not a panic.
	if got := b.SignInCheck("personal"); got.Err == nil || !strings.HasSuffix(got.Err.Error(), ": something broke") {
		t.Errorf("personal: %+v", got)
	}
	if got := b.SignInCheck("gone"); got.Err == nil || got.Account != "gone" {
		t.Errorf("unknown account: %+v", got)
	}
}

// `claude mcp list` writes Claude Code's needs-auth cache and sign-in
// entries, so a dry run does not run it.
func TestSignInCheckDryRun(t *testing.T) {
	c := newTestCLI(t, nil)
	dir := fakeMCP(t, c, "")
	e, _ := c.env()
	e.dryRun = true
	got := (backend{e: e}).SignInCheck("work")
	if !errors.Is(got.Err, errDryRun) || got.Account != "work" {
		t.Fatalf("%+v", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "work.args")); !os.IsNotExist(err) {
		t.Fatalf("claude ran in a dry run: %v", err)
	}
}

func TestSignInCheckWithoutClaude(t *testing.T) {
	c := newTestCLI(t, nil)
	cfg := c.cfg()
	cfg.ClaudeBin = filepath.Join(t.TempDir(), "no-claude")
	if err := cfg.Save(c.p.ConfigFile()); err != nil {
		t.Fatal(err)
	}
	e, _ := c.env()
	if got := (backend{e: e}).SignInCheck("work"); got.Err == nil {
		t.Fatalf("%+v", got)
	}
}

func TestSignInCheckTimeout(t *testing.T) {
	c := newTestCLI(t, nil)
	fakeMCP(t, c, "exec sleep 5")
	orig := signInTimeout
	signInTimeout = 200 * time.Millisecond
	t.Cleanup(func() { signInTimeout = orig })
	e, _ := c.env()
	start := time.Now()
	got := (backend{e: e}).SignInCheck("work")
	if took := time.Since(start); took > 3*time.Second {
		t.Errorf("took %v", took)
	}
	if got.Err == nil || !strings.Contains(got.Err.Error(), "within") {
		t.Fatalf("%+v", got)
	}
}

// The login runs as the account it is for, found when it starts: the
// dashboard may have been open while the account was renamed or removed.
func TestSignInLaunchRunsMcpLogin(t *testing.T) {
	c := newTestCLI(t, nil)
	dir := fakeMCP(t, c, `echo started`)
	e, _ := c.env()
	b := backend{e: e}

	p, err := b.launchSignIn(context.Background(), signin.Key{Account: "work", Server: "plugin:sentry:sentry"})
	if err != nil {
		t.Fatal(err)
	}
	out, _ := io.ReadAll(p.Output())
	if err := p.Wait(); err != nil {
		t.Fatal(err, string(out))
	}
	if !strings.Contains(string(out), "started") {
		t.Errorf("output %q", out)
	}
	if a := readTrim(t, filepath.Join(dir, "work.args")); a != "mcp login plugin:sentry:sentry --no-browser" {
		t.Errorf("claude ran with %q", a)
	}
	if d := readTrim(t, filepath.Join(dir, "work.dir")); d != c.p.ProfileDir("work") {
		t.Errorf("CLAUDE_CONFIG_DIR %q", d)
	}
	if tty := readTrim(t, filepath.Join(dir, "work.tty")); tty != "yes" {
		t.Errorf("stdin is not a terminal")
	}

	cfg := c.cfg()
	cfg.Profiles = cfg.Profiles[:1] // only personal is left
	if err := cfg.Save(c.p.ConfigFile()); err != nil {
		t.Fatal(err)
	}
	if _, err := b.launchSignIn(context.Background(), signin.Key{Account: "work", Server: "sentry"}); err == nil {
		t.Fatal("an account removed since must not start a login")
	}

	dry := *e
	dry.dryRun = true
	if _, err := (backend{e: &dry}).launchSignIn(context.Background(), signin.Key{Account: "personal", Server: "sentry"}); !errors.Is(err, errDryRun) {
		t.Fatalf("a dry run must not sign in: %v", err)
	}
}

// Every login of an account would want one callback port if the port
// were fixed, so a port set where ccam runs does not reach the login.
func TestSignInLaunchDropsCallbackPort(t *testing.T) {
	c := newTestCLI(t, nil)
	dir := fakeMCP(t, c, `echo "${MCP_OAUTH_CALLBACK_PORT-unset}" > "$out.port"`)
	t.Setenv("MCP_OAUTH_CALLBACK_PORT", "5555")
	e, _ := c.env()
	p, err := (backend{e: e}).launchSignIn(context.Background(), signin.Key{Account: "work", Server: "sentry"})
	if err != nil {
		t.Fatal(err)
	}
	io.ReadAll(p.Output())
	if err := p.Wait(); err != nil {
		t.Fatal(err)
	}
	if port := readTrim(t, filepath.Join(dir, "work.port")); port != "unset" {
		t.Errorf("MCP_OAUTH_CALLBACK_PORT=%s reached the login", port)
	}
}

// signedIn reads the account's login when asked and says when it cannot.
func TestSignInSignedIn(t *testing.T) {
	c := newTestCLI(t, map[string]int{"work": 10})
	os.WriteFile(filepath.Join(c.p.ProfileDir("work"), ".credentials.json"),
		[]byte(`{"claudeAiOauth":{"accessToken":"pct-10"},"mcpOAuth":{"sentry|0123456789abcdef":{"accessToken":"t"}}}`), 0o600)
	e, _ := c.env()
	b := backend{e: e}
	got, err := b.signedIn("work")
	if err != nil || !reflect.DeepEqual(got, map[string]bool{"sentry": true}) {
		t.Fatalf("%v %v", got, err)
	}
	if got, err := b.signedIn("side"); err == nil {
		t.Errorf("a login that cannot be read must be an error: %v", got)
	}
	if got, err := b.signedIn("gone"); err == nil {
		t.Errorf("unknown account: %v", got)
	}
}

// The Manager runs the backend's login and reports its link.
func TestSignInManagerUsesBackend(t *testing.T) {
	c := newTestCLI(t, map[string]int{"work": 10})
	wait, err := filepath.Abs(filepath.Join("..", "signin", "testdata", "login-wait.txt"))
	if err != nil {
		t.Fatal(err)
	}
	fakeMCP(t, c, `cat '`+wait+`'; exec sleep 30`)
	e, _ := c.env()
	b := backend{e: e}
	b.signins = signin.NewManager(b.launchSignIn, b.signedIn)
	done := make(chan struct{})
	t.Cleanup(func() { b.signins.Close(); <-done })
	k := signin.Key{Account: "work", Server: "sentry"}
	got := make(chan signin.Event, 16)
	go func() {
		defer close(done)
		for ev := range b.SignInEvents() {
			got <- ev
		}
	}()
	b.SignInWant([]signin.Key{k})
	timeout := time.After(10 * time.Second)
	for {
		select {
		case ev := <-got:
			if ev.Kind == signin.Failed {
				t.Fatalf("%+v", ev)
			}
			if ev.Kind != signin.Waiting {
				continue
			}
			if ev.Key != k || !strings.HasPrefix(ev.URL, "https://mcp.sentry.dev/oauth/authorize") {
				t.Fatalf("%+v", ev)
			}
			start := time.Now()
			b.signins.Close()
			if took := time.Since(start); took > 5*time.Second {
				t.Errorf("Close took %v", took)
			}
			return
		case <-timeout:
			t.Fatal("no link")
		}
	}
}

// A backend made without a Manager (the tests, the agents' tab) does nothing.
func TestSignInWithoutManager(t *testing.T) {
	c := newTestCLI(t, nil)
	e, _ := c.env()
	b := backend{e: e}
	b.SignInWant([]signin.Key{{Account: "work", Server: "sentry"}})
	b.SignInSkip(signin.Key{Account: "work", Server: "sentry"})
	if b.SignInEvents() != nil {
		t.Error("events")
	}
	if err := b.SignInPaste(signin.Key{Account: "work", Server: "sentry"}, "http://localhost:1/callback"); err == nil {
		t.Error("paste")
	}
}

func TestSignInRemote(t *testing.T) {
	t.Setenv("SSH_CONNECTION", "10.0.0.2 50000 10.0.0.1 22")
	if !(backend{}).Remote() {
		t.Error("SSH_CONNECTION set")
	}
	t.Setenv("SSH_CONNECTION", "")
	if (backend{}).Remote() {
		t.Error("SSH_CONNECTION empty")
	}
}
