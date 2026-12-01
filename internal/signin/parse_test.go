package signin

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func readTestdata(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// The plugin and claude.ai rows in list.txt are synthetic: name, `: `, target,
// ` - ` status, as the real rows.
func TestNeedsAuth(t *testing.T) {
	got := NeedsAuth(readTestdata(t, "list.txt"))
	want := []string{"sentry", "linear", "plugin:sentry:sentry", "claude.ai ElevenLabs (2)"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestNeedsAuthIgnoresNoise(t *testing.T) {
	if got := NeedsAuth([]byte("No MCP servers configured. Use `claude mcp add` to add a server.\n")); got != nil {
		t.Fatalf("got %q, want nil", got)
	}
	got := NeedsAuth([]byte("Checking MCP server health…\r\n\r\na: b - ! Needs authentication\r\n"))
	if !slices.Equal(got, []string{"a"}) {
		t.Fatalf("got %q, want [a]", got)
	}
}

func TestAuthURL(t *testing.T) {
	got := AuthURL(readTestdata(t, "login-wait.txt"))
	if !strings.HasPrefix(got, "https://mcp.sentry.dev/oauth/authorize?") || !strings.HasSuffix(got, "state=S1") {
		t.Fatalf("got %q", got)
	}
	// ST-terminated OSC 8 link.
	st := "\x1b]8;;https://a/b?c=1\x1b\\text\x1b]8;;\x1b\\\n"
	if got := AuthURL([]byte(st)); got != "https://a/b?c=1" {
		t.Fatalf("ST form: got %q", got)
	}
	if got := AuthURL([]byte("Visit this URL to authorize:\n  https://x/y?a=1\n")); got != "https://x/y?a=1" {
		t.Fatalf("plain: got %q", got)
	}
	if got := AuthURL([]byte("Starting authentication…\n")); got != "" {
		t.Fatalf("none: got %q", got)
	}
	// An OSC 8 target is a link only with an http or https scheme.
	for _, target := range []string{"httpx://a/b", "http:a", "file:///etc/passwd", "javascript:alert(1)"} {
		if got := AuthURL([]byte("\x1b]8;;" + target + "\x07click\x1b]8;;\x07\n")); got != "" {
			t.Errorf("OSC 8 target %q: got %q", target, got)
		}
	}
}

func TestTimedOut(t *testing.T) {
	if !TimedOut([]byte(`Couldn't complete authentication for "sentry": Authentication timeout`)) {
		t.Fatal("want true")
	}
	if TimedOut([]byte(`Couldn't complete authentication for "sentry": this isn't an interactive terminal.`)) {
		t.Fatal("want false")
	}
}

func TestIsConnector(t *testing.T) {
	if !IsConnector([]byte("Once authorized on claude.ai, the connector will be available the next time you start Claude Code.")) {
		t.Fatal("want true")
	}
	if IsConnector([]byte("Starting authentication\n")) {
		t.Fatal("want false")
	}
	if !IsConnectorName("claude.ai ElevenLabs (2)") || IsConnectorName("plugin:sentry:sentry") {
		t.Fatal("IsConnectorName wrong")
	}
}

func TestErrorLine(t *testing.T) {
	in := "\x1b[31mNo MCP server named \"x\". Run `claude mcp list`.\x1b[0m\n"
	if got := ErrorLine([]byte(in)); got != "No MCP server named \"x\". Run `claude mcp list`." {
		t.Fatalf("got %q", got)
	}
	in = "Starting\nCouldn't complete authentication for \"s\": boom\nlater line\n\n"
	if got := ErrorLine([]byte(in)); got != "Couldn't complete authentication for \"s\": boom" {
		t.Fatalf("got %q", got)
	}
	if got := ErrorLine([]byte("a\n\nlast one\n\n")); got != "last one" {
		t.Fatalf("got %q", got)
	}
}
