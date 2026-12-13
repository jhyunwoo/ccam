package cli

import (
	"reflect"
	"slices"
	"strings"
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
