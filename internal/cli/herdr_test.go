package cli

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/mcp"
	"github.com/jhyunwoo/ccam/internal/paths"
)

func TestHerdrResumeArgv(t *testing.T) {
	base := []string{"ccam", "run", "work", "--resume", "s1"}
	with := func(more ...string) []string { return append(slices.Clone(base), more...) }
	manyDirs := make([]string, 0, 140)
	for range 70 {
		manyDirs = append(manyDirs, "--add-dir", "d")
	}
	tests := []struct {
		name     string
		account  string
		userArgs []string
		mode     string
		effort   string
		want     []string
		wantOK   bool
	}{
		{name: "bypass without a start in it is dropped", userArgs: nil, mode: "bypassPermissions", effort: "high",
			want: with("--effort", "high"), wantOK: true},
		{name: "bypass the session started with", userArgs: []string{"--dangerously-skip-permissions"}, mode: "bypassPermissions",
			want: with("--permission-mode", "bypassPermissions", "--allow-dangerously-skip-permissions"), wantOK: true},
		{name: "bypass allowed, another mode", userArgs: []string{"--allow-dangerously-skip-permissions"}, mode: "acceptEdits",
			want: with("--permission-mode", "acceptEdits", "--allow-dangerously-skip-permissions"), wantOK: true},
		{name: "carried flags, no prompt", userArgs: []string{"--add-dir", "../lib", "--settings", "s.json", "fix it"}, mode: "default",
			want: with("--add-dir", "../lib", "--settings", "s.json", "--permission-mode", "default"), wantOK: true},
		{name: "a hop's argv", userArgs: []string{"--add-dir", "x", "--resume", "/p/a.jsonl", "--fork-session", "--session-id", "u1", "--", "go on"}, mode: "auto",
			want: with("--add-dir", "x", "--permission-mode", "auto"), wantOK: true},
		{name: "unknown mode", userArgs: nil, mode: "weird",
			want: base, wantOK: true},
		{name: "legacy reserved account name", account: "agent", userArgs: nil, mode: "plan",
			want: []string{"ccam", "run", "agent", "--resume", "s1", "--permission-mode", "plan"}, wantOK: true},
		{name: "a quote falls back to the state alone", userArgs: []string{"--append-system-prompt", "don't"}, mode: "plan", effort: "low",
			want: with("--permission-mode", "plan", "--effort", "low"), wantOK: true},
		{name: "the fallback keeps an allowed bypass", userArgs: []string{"--dangerously-skip-permissions", "--append-system-prompt", "don't"}, mode: "bypassPermissions",
			want: with("--permission-mode", "bypassPermissions", "--allow-dangerously-skip-permissions"), wantOK: true},
		{name: "the fallback keeps an allowance in another mode", userArgs: []string{"--allow-dangerously-skip-permissions", "--append-system-prompt", "don't"}, mode: "acceptEdits",
			want: with("--permission-mode", "acceptEdits", "--allow-dangerously-skip-permissions"), wantOK: true},
		{name: "the fallback drops a bypass nobody allowed", userArgs: []string{"--append-system-prompt", "don't"}, mode: "bypassPermissions",
			want: base, wantOK: true},
		{name: "a quote in the effort", userArgs: nil, effort: "x'y", wantOK: false},
		{name: "a control character in a carried flag", userArgs: []string{"--add-dir", "a\nb"}, mode: "plan",
			want: with("--permission-mode", "plan"), wantOK: true},
		{name: "too many flags fall back", userArgs: manyDirs, mode: "plan",
			want: with("--permission-mode", "plan"), wantOK: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account := tt.account
			if account == "" {
				account = "work"
			}
			got, ok := herdrResumeArgv(account, "s1", tt.userArgs, tt.mode, tt.effort)
			if ok != tt.wantOK || !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %q %v, want %q %v", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

// A session started with --no-auto-switch is restored with it, also when the
// host refuses the carried flags.
func TestHerdrResumeArgvKeepsNoAutoSwitch(t *testing.T) {
	t.Setenv("CCAM_NO_AUTO_SWITCH", "1")
	want := []string{"ccam", "run", "--no-auto-switch", "work", "--resume", "s1", "--permission-mode", "plan"}
	for _, userArgs := range [][]string{nil, {"--append-system-prompt", "don't"}} {
		if got, ok := herdrResumeArgv("work", "s1", userArgs, "plan", ""); !ok || !slices.Equal(got, want) {
			t.Errorf("%q: %q %v, want %q", userArgs, got, ok, want)
		}
	}
}

func TestHerdrRulesLimits(t *testing.T) {
	if !herdrArgvOK([]string{"ccam", "run", "a", "--resume", "s1"}) {
		t.Fatal("a plain command is refused")
	}
	for name, argv := range map[string][]string{
		"quote":     {"ccam", "it's"},
		"newline":   {"ccam", "a\nb"},
		"tab":       {"ccam", "a\tb"},
		"del":       {"ccam", "a\x7fb"},
		"elements":  make([]string, 65),
		"total":     {"ccam", strings.Repeat("a", 8*1024)},
		"total two": {strings.Repeat("a", 4*1024), strings.Repeat("b", 4*1024+1)},
	} {
		if herdrArgvOK(argv) {
			t.Errorf("%s is allowed", name)
		}
	}
	if !herdrArgvOK(make([]string, 64)) {
		t.Error("64 elements are refused")
	}
	if !herdrArgvOK([]string{strings.Repeat("a", 8*1024)}) {
		t.Error("exactly 8 KiB is refused")
	}
}

func TestClaudeUserArgs(t *testing.T) {
	t.Setenv("CCAM_HOME", t.TempDir())
	e := &env{paths: paths.FromEnv()}
	flag := "--mcp-config=" + mcp.Path(e.paths.GroupDir("g"))
	shared := &config.Profile{Name: "a", Share: config.Share{MCP: "g"}}
	cfg := &config.Config{}
	tests := []struct {
		name string
		cfg  *config.Config
		prof *config.Profile
		argv []string
		want []string
	}{
		{"the flag is stripped", cfg, shared, []string{"claude", flag, "--add-dir", "x"}, []string{"--add-dir", "x"}},
		{"a script path stays", cfg, shared, []string{"node", "/opt/claude/cli.js", flag, "-p"}, []string{"/opt/claude/cli.js", "-p"}},
		{"the person's own flag stays", cfg, shared, []string{"claude", "--mcp-config=/elsewhere.json", "-p"}, []string{"--mcp-config=/elsewhere.json", "-p"}},
		{"only the first is stripped", cfg, shared, []string{"claude", flag, flag}, []string{flag}},
		{"local mcp strips nothing", cfg, &config.Profile{Name: "a", Share: config.Share{MCP: config.Local}}, []string{"claude", flag}, []string{flag}},
		{"sync passes no flag", &config.Config{MCPStrategy: config.MCPSync}, shared, []string{"claude", flag}, []string{flag}},
		{"no arguments", cfg, shared, []string{"claude"}, []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := claudeUserArgs(e, tt.cfg, tt.prof, tt.argv)
			if !slices.Equal(got, tt.want) {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// herdrCalls records what the hook asks herdr, standing in for herdrRun.
type herdrCalls struct {
	mu  sync.Mutex
	got [][]string // bin, then its args
	err error      // what every call returns
}

func (h *herdrCalls) calls() [][]string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Clone(h.got)
}

// call is the recorded call that runs the herdr subcommand sub ("pane
// report-metadata" is "report-metadata"), or nil.
func (h *herdrCalls) call(sub string) []string {
	for _, c := range h.calls() {
		if len(c) > 2 && c[2] == sub {
			return c
		}
	}
	return nil
}

// herdrHook stubs herdr and the arguments Claude Code was started with, and
// makes the environment that of a Claude Code in a herdr pane running as the
// account work: tests change it with t.Setenv after this. It returns the
// calls recorded and the path of the conversation s1 in that account's folder.
func herdrHook(t *testing.T) (*testCLI, *herdrCalls, string) {
	t.Helper()
	hookEnv(t)
	c := newTestCLI(t, nil)
	t.Setenv("HERDR_ENV", "1")
	t.Setenv("HERDR_PANE_ID", "w1:p2")
	t.Setenv("HERDR_BIN_PATH", "/x/herdr")
	t.Setenv("CCAM_PROFILE", "work")
	t.Setenv(agentEnv, "")
	rec := &herdrCalls{}
	oldRun, oldArgs := herdrRun, claudeStartArgs
	herdrRun = func(_ context.Context, bin string, args ...string) ([]byte, error) {
		rec.mu.Lock()
		defer rec.mu.Unlock()
		rec.got = append(rec.got, append([]string{bin}, args...))
		return []byte("noise"), rec.err
	}
	claudeStartArgs = func(int) ([]string, bool) { return []string{"claude"}, true }
	t.Cleanup(func() { herdrRun, claudeStartArgs = oldRun, oldArgs })
	conv := filepath.Join(c.p.ProfileDir("work"), "projects", "p", "s1.jsonl")
	if err := os.MkdirAll(filepath.Dir(conv), 0o700); err != nil {
		t.Fatal(err)
	}
	return c, rec, conv
}

func writeModeRows(t *testing.T, path string, rows ...string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(strings.Join(rows, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// seqOf is the --seq of a herdr call, which must be a positive int64.
func seqOf(t *testing.T, call []string) string {
	t.Helper()
	i := slices.Index(call, "--seq")
	if i < 0 || i+1 >= len(call) {
		t.Fatalf("no --seq in %q", call)
	}
	if n, err := strconv.ParseInt(call[i+1], 10, 64); err != nil || n <= 0 {
		t.Fatalf("--seq %q is not a positive int64", call[i+1])
	}
	return call[i+1]
}

func TestHookHerdrReportsLabelAndResume(t *testing.T) {
	c, rec, conv := herdrHook(t)
	t.Setenv("CLAUDE_EFFORT", "high")
	writeModeRows(t, conv, `{"type":"permission-mode","permissionMode":"default"}`)
	out, errOut, code := c.run(hookJSON(t, map[string]string{"session_id": "s1", "transcript_path": conv, "permission_mode": "acceptEdits"}), "hook", "herdr")
	if code != 0 || out != "" || errOut != "" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	if n := len(rec.calls()); n != 2 {
		t.Fatalf("%d calls, want 2: %q", n, rec.calls())
	}
	label, restore := rec.call("report-metadata"), rec.call("report-agent-session")
	wantLabel := []string{"/x/herdr", "pane", "report-metadata", "w1:p2", "--source", "ccam", "--agent", "claude", "--display-agent", "claude \u00b7 work", "--seq", seqOf(t, label)}
	if !slices.Equal(label, wantLabel) {
		t.Errorf("label call %q, want %q", label, wantLabel)
	}
	wantRestore := []string{"/x/herdr", "pane", "report-agent-session", "w1:p2", "--source", "ccam", "--agent", "claude", "--seq", seqOf(t, restore),
		"--", "ccam", "run", "work", "--resume", "s1", "--permission-mode", "acceptEdits", "--effort", "high"}
	if !slices.Equal(restore, wantRestore) {
		t.Errorf("restore call %q, want %q", restore, wantRestore)
	}
}

// The effort Claude Code gives the hook in its input is the session's own
// now; CLAUDE_EFFORT is what it started with.
func TestHookHerdrEffortFromInputWins(t *testing.T) {
	c, rec, conv := herdrHook(t)
	t.Setenv("CLAUDE_EFFORT", "high")
	writeModeRows(t, conv, `{"type":"permission-mode","permissionMode":"default"}`)
	in, err := json.Marshal(map[string]any{"session_id": "s1", "transcript_path": conv, "effort": map[string]string{"level": "low"}})
	if err != nil {
		t.Fatal(err)
	}
	c.run(string(in), "hook", "herdr")
	restore := rec.call("report-agent-session")
	if restore == nil {
		t.Fatalf("no restore call in %q", rec.calls())
	}
	if i := slices.Index(restore, "--effort"); i < 0 || restore[i+1] != "low" || slices.Contains(restore, "high") {
		t.Fatalf("want --effort low alone, got %q", restore)
	}
}

func TestHookHerdrLabelOnlyWithoutConversation(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "s1.jsonl")
	if err := os.WriteFile(outside, []byte(`{"type":"permission-mode","permissionMode":"plan"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	tests := map[string]func(conv string) string{
		"no conversation file":              func(conv string) string { return conv },
		"a file outside the account folder": func(string) string { return outside },
	}
	for name, path := range tests {
		t.Run(name, func(t *testing.T) {
			c, rec, conv := herdrHook(t)
			out, _, code := c.run(hookJSON(t, map[string]string{"session_id": "s1", "transcript_path": path(conv)}), "hook", "herdr")
			if code != 0 || out != "" {
				t.Fatalf("%d %q", code, out)
			}
			if calls := rec.calls(); len(calls) != 1 || rec.call("report-metadata") == nil {
				t.Fatalf("want the label alone, got %q", calls)
			}
		})
	}
}

// What the hook says about the session's mode is only what the session
// says: a bypass nothing started the session with does not reach the restore.
func TestHookHerdrForgedBypass(t *testing.T) {
	c, rec, conv := herdrHook(t)
	writeModeRows(t, conv, `{"type":"permission-mode","permissionMode":"default"}`)
	c.run(hookJSON(t, map[string]string{"session_id": "s1", "transcript_path": conv, "permission_mode": "bypassPermissions"}), "hook", "herdr")
	restore := rec.call("report-agent-session")
	if restore == nil {
		t.Fatalf("no restore call in %q", rec.calls())
	}
	for _, a := range restore {
		if a == "bypassPermissions" || a == "--allow-dangerously-skip-permissions" {
			t.Fatalf("a bypass nothing allowed is restored: %q", restore)
		}
	}
}

func TestHookHerdrModeFallsBackToConversation(t *testing.T) {
	c, rec, conv := herdrHook(t)
	writeModeRows(t, conv, `{"type":"permission-mode","permissionMode":"acceptEdits"}`, `{"type":"permission-mode","permissionMode":"plan"}`)
	c.run(hookJSON(t, map[string]string{"session_id": "s1", "transcript_path": conv}), "hook", "herdr")
	restore := rec.call("report-agent-session")
	if i := slices.Index(restore, "--permission-mode"); i < 0 || restore[i+1] != "plan" {
		t.Fatalf("want --permission-mode plan, got %q", restore)
	}
}

// Claude Code's own arguments come back, as they do over a relay hop.
func TestHookHerdrCarriesTheStartArgs(t *testing.T) {
	c, rec, conv := herdrHook(t)
	claudeStartArgs = func(pid int) ([]string, bool) {
		if pid != 4242 {
			t.Errorf("start args asked for pid %d", pid)
		}
		return []string{"claude", "--add-dir", "../lib", "--dangerously-skip-permissions"}, true
	}
	t.Setenv("CLAUDE_PID", "4242")
	writeModeRows(t, conv, `{"type":"permission-mode","permissionMode":"bypassPermissions"}`)
	c.run(hookJSON(t, map[string]string{"session_id": "s1", "transcript_path": conv}), "hook", "herdr")
	restore := rec.call("report-agent-session")
	i := slices.Index(restore, "--")
	got := restore[i+1:]
	want := []string{"ccam", "run", "work", "--resume", "s1", "--add-dir", "../lib", "--permission-mode", "bypassPermissions", "--allow-dangerously-skip-permissions"}
	if i < 0 || !slices.Equal(got, want) {
		t.Fatalf("restore %q, want %q", got, want)
	}
}

func TestHookHerdrSilentCases(t *testing.T) {
	tests := []struct {
		name string
		set  map[string]string
		in   map[string]string
	}{
		{name: "HERDR_ENV unset", set: map[string]string{"HERDR_ENV": ""}},
		{name: "HERDR_ENV not 1", set: map[string]string{"HERDR_ENV": "0"}},
		{name: "no pane", set: map[string]string{"HERDR_PANE_ID": ""}},
		{name: "no herdr program", set: map[string]string{"HERDR_BIN_PATH": ""}},
		{name: "attended off", set: map[string]string{"CLAUDE_CODE_SESSION_ATTENDED": "0"}},
		{name: "sdk entrypoint", set: map[string]string{"CLAUDE_CODE_ENTRYPOINT": "sdk-cli"}},
		{name: "ccam agent", set: map[string]string{"CCAM_AGENT": "1"}},
		{name: "subagent", in: map[string]string{"agent_id": "a1"}},
		{name: "unknown account", set: map[string]string{"CCAM_PROFILE": "nobody"}},
		{name: "no account", set: map[string]string{"CCAM_PROFILE": ""}},
		{name: "session id that is a path", in: map[string]string{"session_id": "../x"}},
		{name: "no session id", in: map[string]string{"session_id": ""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, rec, conv := herdrHook(t)
			writeModeRows(t, conv, `{"type":"permission-mode","permissionMode":"default"}`)
			for k, v := range tt.set {
				t.Setenv(k, v)
			}
			in := map[string]string{"session_id": "s1", "transcript_path": conv}
			for k, v := range tt.in {
				in[k] = v
			}
			out, errOut, code := c.run(hookJSON(t, in), "hook", "herdr")
			if code != 0 || out != "" || errOut != "" {
				t.Fatalf("%d %q %q", code, out, errOut)
			}
			if calls := rec.calls(); len(calls) != 0 {
				t.Fatalf("herdr was called: %q", calls)
			}
		})
	}
}

// failReader fails the test when it is read.
type failReader struct{ t *testing.T }

func (r failReader) Read([]byte) (int, error) {
	r.t.Error("stdin was read")
	return 0, errors.New("read")
}

// Outside herdr every hook of the plugin runs this one: it must not wait
// for the JSON on stdin, nor read the config.
func TestHookHerdrSkipsStdinOutsideHerdr(t *testing.T) {
	c, rec, _ := herdrHook(t)
	t.Setenv("HERDR_ENV", "")
	if out, errOut, code := c.runWith(failReader{t}, "hook", "herdr"); code != 0 || out != "" || errOut != "" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	if calls := rec.calls(); len(calls) != 0 {
		t.Fatalf("herdr was called: %q", calls)
	}
}

func TestHookHerdrIgnoresHerdrFailure(t *testing.T) {
	c, rec, conv := herdrHook(t)
	rec.err = errors.New("herdr is gone")
	writeModeRows(t, conv, `{"type":"permission-mode","permissionMode":"default"}`)
	out, errOut, code := c.run(hookJSON(t, map[string]string{"session_id": "s1", "transcript_path": conv}), "hook", "herdr")
	if code != 0 || out != "" || errOut != "" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	if n := len(rec.calls()); n != 2 {
		t.Fatalf("%d calls, want both made", n)
	}
}
