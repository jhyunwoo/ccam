package cli

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"testing"
)

// hcPrograms puts a program named after each of names in a new folder, makes
// that folder the whole PATH (the folders of the machine are not on it, so no
// test finds the herdr-core installed there), and returns the paths.
func hcPrograms(t *testing.T, names ...string) []string {
	t.Helper()
	dir := t.TempDir()
	var paths []string
	for _, name := range names {
		path := filepath.Join(dir, name+exeSuffix)
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}
	t.Setenv("PATH", dir)
	return paths
}

// hcTTY makes a file the terminal of Claude Code (claudeTTY), and returns it.
func hcTTY(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tty")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	old := claudeTTY
	claudeTTY = func(int) (string, bool) { return path, true }
	t.Cleanup(func() { claudeTTY = old })
	return path
}

// hcHook is herdrHook for a Claude Code in a Herdr app terminal t5k, running
// as the account work: HERDR_* is not set, and a program herdr-core is all
// there is on PATH. Claude Code has no terminal (hcTTY gives it one), so that
// no test writes to the one it runs in. It returns the calls recorded, the
// path of the conversation s1 and that of herdr-core.
func hcHook(t *testing.T) (*testCLI, *herdrCalls, string, string) {
	t.Helper()
	c, rec, conv := herdrHook(t)
	for _, name := range []string{"HERDR_ENV", "HERDR_PANE_ID", "HERDR_BIN_PATH"} {
		t.Setenv(name, "")
	}
	old := claudeTTY
	claudeTTY = func(int) (string, bool) { return "", false }
	t.Cleanup(func() { claudeTTY = old })
	bin := hcPrograms(t, "herdr-core")[0]
	t.Setenv("HC_TERMINAL_ID", "t5k")
	return c, rec, conv, bin
}

func TestHcBin(t *testing.T) {
	tests := []struct {
		name     string
		terminal string
		herdr    bool
		programs []string
		want     int // index in programs of the one found, or -1
	}{
		{name: "inside herdr", terminal: "t5k", herdr: true, programs: []string{"herdr-core"}, want: -1},
		{name: "only hc", terminal: "t5k", programs: []string{"hc"}, want: 0},
		{name: "both", terminal: "t5k", programs: []string{"hc", "herdr-core"}, want: 1},
		{name: "no terminal", terminal: "", programs: []string{"herdr-core"}, want: -1},
		{name: "no program", terminal: "t5k", programs: nil, want: -1},
		{name: "another program", terminal: "t5k", programs: []string{"herdr"}, want: -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths := hcPrograms(t, tt.programs...)
			t.Setenv("HC_TERMINAL_ID", tt.terminal)
			t.Setenv("HERDR_ENV", "")
			t.Setenv("HERDR_PANE_ID", "")
			t.Setenv("HERDR_BIN_PATH", "")
			if tt.herdr {
				t.Setenv("HERDR_ENV", "1")
				t.Setenv("HERDR_PANE_ID", "w1:p2")
				t.Setenv("HERDR_BIN_PATH", "/x/herdr")
			}
			bin, terminal, ok := hcBin()
			if tt.want < 0 {
				if ok || bin != "" || terminal != "" {
					t.Fatalf("got %q %q %v, want none", bin, terminal, ok)
				}
				return
			}
			if !ok || bin != paths[tt.want] || terminal != "t5k" {
				t.Fatalf("got %q %q %v, want %q t5k", bin, terminal, ok, paths[tt.want])
			}
		})
	}
}

// The hook names the account on the terminal, and with no token or no
// terminal of Claude Code's to write to, that is all it does.
func TestHookHerdrCoreLabels(t *testing.T) {
	c, rec, conv, bin := hcHook(t)
	tty := hcTTY(t)
	writeModeRows(t, conv, `{"type":"permission-mode","permissionMode":"default"}`)
	out, errOut, code := c.run(hookJSON(t, map[string]string{"session_id": "s1", "transcript_path": conv}), "hook", "herdr")
	if code != 0 || out != "" || errOut != "" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	if want := [][]string{{bin, "label", "t5k", "ccam.account=work"}}; !reflect.DeepEqual(rec.calls(), want) {
		t.Fatalf("calls %q, want %q", rec.calls(), want)
	}
	if data, _ := os.ReadFile(tty); len(data) != 0 {
		t.Fatalf("written to the terminal: %q", data)
	}
}

// The filters of the herdr hook hold: a worker, a session nobody sits at, a
// subagent, and a session of no account label nothing and write nothing.
func TestHookHerdrCoreSilentCases(t *testing.T) {
	tests := []struct {
		name string
		set  map[string]string
		in   map[string]string
	}{
		{name: "no terminal", set: map[string]string{"HC_TERMINAL_ID": ""}},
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
			c, rec, conv, _ := hcHook(t)
			tty := hcTTY(t)
			writeModeRows(t, conv, `{"type":"permission-mode","permissionMode":"default"}`)
			t.Setenv("OSC7577_TOKEN", "tok")
			t.Setenv("CLAUDE_PID", strconv.Itoa(os.Getppid()))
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
				t.Fatalf("herdr-core was called: %q", calls)
			}
			if data, _ := os.ReadFile(tty); len(data) != 0 {
				t.Fatalf("written to the terminal: %q", data)
			}
		})
	}
}

// A terminal of the Herdr app whose herdr-core is not here (ssh from it, the
// app removed) is not one the hook can tell anything: it does not read its
// input either.
func TestHookHerdrCoreNeedsTheProgram(t *testing.T) {
	c, rec, _, _ := hcHook(t)
	hcPrograms(t)
	if out, errOut, code := c.runWith(failReader{t}, "hook", "herdr"); code != 0 || out != "" || errOut != "" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	if calls := rec.calls(); len(calls) != 0 {
		t.Fatalf("herdr-core was called: %q", calls)
	}
}

// herdr wins: in a herdr pane inside the Herdr app, the hook is herdr's.
func TestHookHerdrWinsOverHerdrCore(t *testing.T) {
	c, rec, conv, _ := hcHook(t)
	tty := hcTTY(t)
	writeModeRows(t, conv, `{"type":"permission-mode","permissionMode":"default"}`)
	t.Setenv("OSC7577_TOKEN", "tok")
	t.Setenv("CLAUDE_PID", strconv.Itoa(os.Getppid()))
	t.Setenv("HERDR_ENV", "1")
	t.Setenv("HERDR_PANE_ID", "w1:p2")
	t.Setenv("HERDR_BIN_PATH", "/x/herdr")
	out, errOut, code := c.run(hookJSON(t, map[string]string{"session_id": "s1", "transcript_path": conv}), "hook", "herdr")
	if code != 0 || out != "" || errOut != "" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	if rec.call("report-metadata") == nil || rec.call("report-agent-session") == nil {
		t.Fatalf("want herdr's label and restore, got %q", rec.calls())
	}
	for _, call := range rec.calls() {
		if call[0] != "/x/herdr" || slices.Contains(call, "label") {
			t.Fatalf("a call that is not herdr's: %q", call)
		}
	}
	if data, _ := os.ReadFile(tty); len(data) != 0 {
		t.Fatalf("written to the terminal: %q", data)
	}
}
