package e2e

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// hcSetup is a work account, a project folder and the env of a Claude Code in
// a terminal t5k of the Herdr app: the fake claude plays the plugin's
// SessionStart and Stop hooks (the real `ccam hook herdr`) around one first
// turn of its conversation, and the fake herdr-core, a copy of the fake claude
// by its program name that is all the PATH has of the app, records each call
// it gets. Nothing of the developer's own terminal reaches it (the harness
// drops HC_* and OSC7577_TOKEN), and Claude Code has no terminal to write a
// restore record to.
type hcSetup struct {
	h       *harness
	project string
	env     []string
	bin     string // the folder of the fake herdr-core, first on PATH
	log     string // what the fake herdr-core was called with
	times   string // each hook's wall time in ms
}

func newHcSetup(t *testing.T) *hcSetup {
	t.Helper()
	h := newHarness(t)
	h.proc = noTerminal()
	h.addAccounts()
	project := filepath.Join(h.home, "app")
	os.MkdirAll(project, 0o700)
	project, _ = filepath.EvalSymlinks(project)
	conv := filepath.Join(h.profileDir("work"), "projects", slugOf(project), "s1.jsonl")

	s := &hcSetup{h: h, project: project, bin: filepath.Join(h.home, "hc-bin"),
		log: filepath.Join(h.home, "hc.log"), times: filepath.Join(h.home, "hook-times")}
	copyFile(t, fakeBin, filepath.Join(s.bin, "herdr-core"+exe))
	s.env = []string{
		"HC_TERMINAL_ID=t5k", "OSC7577_TOKEN=tok",
		"PATH=" + s.bin + string(os.PathListSeparator) + filepath.Join(h.home, "bin") + string(os.PathListSeparator) + systemPath,
		"FAKE_HOOK=herdr", "FAKE_CCAM=" + ccamBin, "FAKE_SWITCH_TRANSCRIPT=" + conv,
		"FAKE_HC_LOG=" + s.log, "FAKE_HOOK_TIMES=" + s.times,
	}
	return s
}

// run starts `ccam run work <claudeArgs>` in the project with the terminal's
// env and extra.
func (s *hcSetup) run(extra []string, claudeArgs ...string) result {
	s.h.t.Helper()
	return s.h.runIn(s.project, "", append(slices.Clone(s.env), extra...), append([]string{"ccam", "run", "work"}, claudeArgs...)...)
}

// calls are the calls the fake herdr-core got, in the order of the log, each
// with its args.
func (s *hcSetup) calls() [][]string {
	s.h.t.Helper()
	data, err := os.ReadFile(s.log)
	if err != nil {
		s.h.t.Fatalf("herdr-core was not called: %v", err)
	}
	var calls [][]string
	for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		calls = append(calls, strings.Split(line, "\x00"))
	}
	return calls
}

// The hook names the account on the terminal at the start of the session and
// at the end of each turn, and says nothing. The fake claude has no terminal,
// so no restore record goes anywhere.
func TestHerdrCoreHookLabels(t *testing.T) {
	s := newHcSetup(t)
	r := s.run(nil)
	if r.code != 0 || r.stdout != "" || r.stderr != "" {
		t.Fatalf("%+v", r)
	}
	label := []string{"label", "t5k", "ccam.account=work"}
	if got, want := s.calls(), [][]string{label, label}; !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("herdr-core calls %q, want %q", got, want)
	}
}

// A terminal of the Herdr app that has no herdr-core behind it (ssh from it,
// the app removed) gets nothing, and the hook, which did run, does not fail.
func TestHerdrCoreHookNeedsTheProgram(t *testing.T) {
	s := newHcSetup(t)
	if err := os.Remove(filepath.Join(s.bin, "herdr-core"+exe)); err != nil {
		t.Fatal(err)
	}
	r := s.run(nil)
	if r.code != 0 || r.stdout != "" || r.stderr != "" {
		t.Fatalf("%+v", r)
	}
	if data, err := os.ReadFile(s.log); err == nil {
		t.Fatalf("herdr-core was called: %q", data)
	}
	if n := len(hookTimes(t, s.times)); n != 2 {
		t.Fatalf("the hook ran %d times", n)
	}
}

// herdr wins: a Claude Code in a herdr pane that runs in the Herdr app is
// herdr's, and herdr-core is not called.
func TestHerdrCoreHookHerdrWins(t *testing.T) {
	s := newHcSetup(t)
	herdr, herdrLog := filepath.Join(s.h.home, "bin", "herdr"+exe), filepath.Join(s.h.home, "herdr.log")
	copyFile(t, fakeBin, herdr)
	r := s.run([]string{"HERDR_ENV=1", "HERDR_PANE_ID=w1:p2", "HERDR_BIN_PATH=" + herdr, "FAKE_HERDR_LOG=" + herdrLog})
	if r.code != 0 || r.stdout != "" || r.stderr != "" {
		t.Fatalf("%+v", r)
	}
	data, err := os.ReadFile(herdrLog)
	if err != nil || !strings.Contains(string(data), "pane\x00report-metadata\x00w1:p2\x00") {
		t.Fatalf("herdr was not told the label: %q %v", data, err)
	}
	if data, err := os.ReadFile(s.log); err == nil {
		t.Fatalf("herdr-core was called: %q", data)
	}
	if n := len(hookTimes(t, s.times)); n != 2 {
		t.Fatalf("the hook ran %d times", n)
	}
}
