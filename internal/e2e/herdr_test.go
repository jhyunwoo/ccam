package e2e

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// herdrSetup is a work account, a project folder and the env of a Claude Code
// pane inside herdr: the fake claude plays the plugin's SessionStart and Stop
// hooks (the real `ccam hook herdr`) around one first turn of its
// conversation, and the fake herdr, a copy of the fake claude by its
// program name, records each call it gets.
type herdrSetup struct {
	h       *harness
	project string
	env     []string
	log     string // what the fake herdr was called with
	times   string // each hook's wall time in ms
}

func newHerdrSetup(t *testing.T) *herdrSetup {
	t.Helper()
	h := newHarness(t)
	h.addAccounts()
	project := filepath.Join(h.home, "app")
	os.MkdirAll(project, 0o700)
	project, _ = filepath.EvalSymlinks(project)
	conv := filepath.Join(h.profileDir("work"), "projects", slugOf(project), "s1.jsonl")

	herdr := filepath.Join(h.home, "bin", "herdr"+exe)
	data, err := os.ReadFile(fakeBin)
	if err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Dir(herdr), 0o700)
	if err := os.WriteFile(herdr, data, 0o700); err != nil {
		t.Fatal(err)
	}
	s := &herdrSetup{h: h, project: project, log: filepath.Join(h.home, "herdr.log"), times: filepath.Join(h.home, "hook-times")}
	s.env = []string{
		"HERDR_ENV=1", "HERDR_PANE_ID=w1:p2", "HERDR_BIN_PATH=" + herdr,
		"FAKE_HOOK=herdr", "FAKE_CCAM=" + ccamBin, "FAKE_SWITCH_TRANSCRIPT=" + conv,
		"FAKE_HERDR_LOG=" + s.log, "FAKE_HOOK_TIMES=" + s.times,
	}
	return s
}

// run starts `ccam run work <claudeArgs>` in the project with the pane's env
// and extra.
func (s *herdrSetup) run(extra []string, claudeArgs ...string) result {
	s.h.t.Helper()
	return s.h.runIn(s.project, "", append(slices.Clone(s.env), extra...), append([]string{"ccam", "run", "work"}, claudeArgs...)...)
}

// calls are the calls the fake herdr got, in the order of the log, each with
// its args.
func (s *herdrSetup) calls() [][]string {
	s.h.t.Helper()
	data, err := os.ReadFile(s.log)
	if err != nil {
		s.h.t.Fatalf("herdr was not called: %v", err)
	}
	var calls [][]string
	for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		calls = append(calls, strings.Split(line, "\x00"))
	}
	return calls
}

// restoreArgs is the command of the restore report among calls: what
// follows `--`.
func restoreArgs(t *testing.T, calls [][]string) []string {
	t.Helper()
	var found []string
	for _, c := range calls {
		if len(c) > 2 && c[0] == "pane" && c[1] == "report-agent-session" {
			if found != nil {
				t.Fatalf("two restore reports: %q", calls)
			}
			end := slices.Index(c, "--")
			if end < 0 {
				t.Fatalf("restore report without --: %q", c)
			}
			found = c[end+1:]
		}
	}
	if found == nil {
		t.Fatalf("no restore report: %q", calls)
	}
	return found
}

// isMetadata reports whether c is the report of the pane's account label.
func isMetadata(c []string) bool {
	return len(c) > 2 && c[0] == "pane" && c[1] == "report-metadata" && c[2] == "w1:p2" &&
		slices.Contains(c, "--display-agent") && c[slices.Index(c, "--display-agent")+1] == "claude · work"
}

// The session starts before its conversation has a file, so SessionStart
// reports only the label; at the end of the first turn the conversation is
// the account's own and the restore command goes out too, with what the
// session started with, its mode and its effort.
func TestHerdrHookReportsAccountAndRestore(t *testing.T) {
	s := newHerdrSetup(t)
	extra := t.TempDir()
	r := s.run([]string{"FAKE_HOOK_MODE=bypassPermissions", "FAKE_EFFORT=high"}, "--add-dir", extra, "--dangerously-skip-permissions")
	if r.code != 0 || r.stdout != "" || r.stderr != "" {
		t.Fatalf("%+v", r)
	}
	calls := s.calls()
	if len(calls) != 3 {
		t.Fatalf("want the label at the start and the label and restore at the turn end, got %q", calls)
	}
	if !isMetadata(calls[0]) {
		t.Fatalf("the start reports the label alone: %q", calls[0])
	}
	if n := slices.IndexFunc(calls[1:], isMetadata); n < 0 {
		t.Fatalf("the turn end reports the label too: %q", calls[1:])
	}
	want := "ccam run work --resume s1 --add-dir " + extra + " --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high"
	if runtime.GOOS == "windows" {
		// No arguments of another process to read there: nothing the session
		// started with is carried, and bypass was not asked for.
		want = "ccam run work --resume s1 --effort high"
	}
	if got := strings.Join(restoreArgs(t, calls[1:]), " "); got != want {
		t.Fatalf("restore command\n got: %s\nwant: %s", got, want)
	}
}

// The conversation's mode is what the session says, which a restore does not
// take on trust: bypass comes back only for a session that started with it.
func TestHerdrHookForgedBypassStaysOut(t *testing.T) {
	s := newHerdrSetup(t)
	r := s.run([]string{"FAKE_HOOK_MODE=bypassPermissions", "FAKE_EFFORT=high"})
	if r.code != 0 || r.stdout != "" || r.stderr != "" {
		t.Fatalf("%+v", r)
	}
	got := strings.Join(restoreArgs(t, s.calls()[1:]), " ")
	if strings.Contains(got, "bypassPermissions") || strings.Contains(got, "--allow-dangerously-skip-permissions") {
		t.Fatalf("a session that did not start with bypass gets it back: %s", got)
	}
	if want := "ccam run work --resume s1 --effort high"; got != want {
		t.Fatalf("restore command\n got: %s\nwant: %s", got, want)
	}
}

// The --mcp-config that `ccam run` puts in front of claude's arguments for the
// account's share group is ccam's own, and the restore command goes through
// ccam again, which adds it again: it is not in the command.
func TestHerdrHookRestoreLeavesOutCcamsMCPConfig(t *testing.T) {
	s := newHerdrSetup(t)
	s.h.ok("ccam", "mcp", "add-json", "Z", `{"type":"stdio","command":"z-mcp"}`)
	groupMCP := filepath.Join(s.h.home, "data", "groups", "default", "mcp.json")
	extra := t.TempDir()
	r := s.run([]string{"FAKE_HOOK_MODE=default", "FAKE_EFFORT=high"}, "--add-dir", extra)
	if r.code != 0 || r.stdout != "" {
		t.Fatalf("%+v", r)
	}
	if _, args := s.h.called(); !slices.Contains(args, "--mcp-config="+groupMCP) {
		t.Fatalf("ccam did not give claude its group's mcp.json: %q", args)
	}
	got := restoreArgs(t, s.calls()[1:])
	for _, a := range got {
		if strings.HasPrefix(a, "--mcp-config") {
			t.Fatalf("the restore command has ccam's own --mcp-config: %q", got)
		}
	}
	if runtime.GOOS != "windows" && !slices.Contains(got, extra) {
		t.Fatalf("the restore command lost the session's own arguments: %q", got)
	}
}

// Outside herdr, for an unattended session and for a ccam agent's worker,
// the hook tells herdr nothing.
func TestHerdrHookNoCallsOutsideHerdrOrInWorkers(t *testing.T) {
	for _, c := range []struct {
		name  string
		omit  string   // env name left out
		extra []string // env added
	}{
		{"outside herdr", "HERDR_ENV", nil},
		{"unattended entrypoint", "", []string{"FAKE_HOOK_ENTRYPOINT=sdk-cli"}},
		{"ccam agent worker", "", []string{"CCAM_AGENT=1"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := newHerdrSetup(t)
			s.env = slices.DeleteFunc(s.env, func(kv string) bool { return strings.HasPrefix(kv, c.omit+"=") && c.omit != "" })
			r := s.run(append([]string{"FAKE_EFFORT=high"}, c.extra...))
			if r.code != 0 || r.stdout != "" || r.stderr != "" {
				t.Fatalf("%+v", r)
			}
			if data, err := os.ReadFile(s.log); err == nil {
				t.Fatalf("herdr was called: %q", data)
			}
			// The fake claude did run the hook, twice.
			if n := len(hookTimes(t, s.times)); n != 2 {
				t.Fatalf("the hook ran %d times", n)
			}
		})
	}
}

// hookTimes are the wall times, in ms, of the hooks the fake claude ran.
func hookTimes(t *testing.T, path string) []int {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("no hook ran: %v", err)
	}
	var times []int
	for _, f := range strings.Fields(string(data)) {
		ms, err := strconv.Atoi(f)
		if err != nil {
			t.Fatalf("hook times %q: %v", data, err)
		}
		times = append(times, ms)
	}
	return times
}

// A herdr that does not answer or fails does not fail the hook (which the
// fake claude would report as its own failure), prints nothing and does not
// hold Claude Code: each call has 2 s, and the hook runs both at once.
func TestHerdrHookSurvivesSlowAndFailingHerdr(t *testing.T) {
	t.Run("slow", func(t *testing.T) {
		s := newHerdrSetup(t)
		r := s.run([]string{"FAKE_HERDR_SLEEP=5s", "FAKE_EFFORT=high"})
		if r.code != 0 || r.stdout != "" || r.stderr != "" {
			t.Fatalf("%+v", r)
		}
		times := hookTimes(t, s.times)
		if len(times) != 2 {
			t.Fatalf("the hook ran %d times", len(times))
		}
		for _, ms := range times {
			if ms > 3000 {
				t.Fatalf("a hook took %d ms against a herdr that sleeps 5 s", ms)
			}
		}
		if n := len(s.calls()); n != 3 {
			t.Fatalf("herdr got %d calls", n)
		}
	})
	t.Run("failing", func(t *testing.T) {
		s := newHerdrSetup(t)
		r := s.run([]string{"FAKE_HERDR_EXIT=1", "FAKE_EFFORT=high"})
		if r.code != 0 || r.stdout != "" || r.stderr != "" {
			t.Fatalf("%+v", r)
		}
		if n := len(s.calls()); n != 3 {
			t.Fatalf("herdr got %d calls", n)
		}
	})
}

// The plugin runs `ccam hook herdr` at the start of a session and when a
// turn ends, and the marketplace lists it; the ccam plugin leaves herdr
// alone, so it works without it.
func TestHerdrPluginManifest(t *testing.T) {
	read := func(path ...string) []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(append([]string{repoRoot()}, path...)...))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	var hooks struct {
		Hooks map[string][]struct {
			Matcher string `json:"matcher"`
			Hooks   []struct {
				Type    string `json:"type"`
				Command string `json:"command"`
				Timeout int    `json:"timeout"`
			} `json:"hooks"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(read("plugins", "ccam-herdr", "hooks", "hooks.json"), &hooks); err != nil {
		t.Fatal(err)
	}
	if len(hooks.Hooks) != 2 {
		t.Fatalf("events %v, want SessionStart and Stop", hooks.Hooks)
	}
	for _, event := range []string{"SessionStart", "Stop"} {
		groups := hooks.Hooks[event]
		if len(groups) != 1 || groups[0].Matcher != "" || len(groups[0].Hooks) != 1 {
			t.Fatalf("%s: %+v", event, groups)
		}
		if h := groups[0].Hooks[0]; h.Type != "command" || h.Command != "ccam hook herdr" || h.Timeout != 10 {
			t.Fatalf("%s runs %+v", event, h)
		}
	}

	var plugin struct{ Name, Version, Description string }
	if err := json.Unmarshal(read("plugins", "ccam-herdr", ".claude-plugin", "plugin.json"), &plugin); err != nil || plugin.Name != "ccam-herdr" {
		t.Fatalf("plugin.json: %+v %v", plugin, err)
	}
	for _, want := range []string{"Herdr app", "newer than 0.20.0"} {
		if !strings.Contains(plugin.Description, want) {
			t.Errorf("plugin.json description lacks %q: %s", want, plugin.Description)
		}
	}

	var market struct {
		Plugins []struct{ Name, Source string } `json:"plugins"`
	}
	if err := json.Unmarshal(read(".claude-plugin", "marketplace.json"), &market); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(market.Plugins, struct{ Name, Source string }{"ccam-herdr", "./plugins/ccam-herdr"}) {
		t.Fatalf("marketplace: %+v", market.Plugins)
	}

	if strings.Contains(string(read("plugins", "ccam", "hooks", "hooks.json")), "herdr") {
		t.Fatal("the ccam plugin's hooks mention herdr")
	}
}
