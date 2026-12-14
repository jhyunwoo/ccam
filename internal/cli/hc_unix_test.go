//go:build !windows

package cli

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

// decodeFrame reads the one OSC 7577 record in data: the fields of its body
// (argv as its elements, cwd decoded) and whether its mac is the SHA-256 of
// the body and ":" and token.
func decodeFrame(t *testing.T, data, token string) (fields map[string]string, argv []string, macOK bool) {
	t.Helper()
	const start, end = "\x1b]7577;", "\x1b\\"
	if !strings.HasPrefix(data, start) || !strings.HasSuffix(data, end) || strings.Count(data, "\x1b") != 2 {
		t.Fatalf("not one record: %q", data)
	}
	record := strings.TrimSuffix(strings.TrimPrefix(data, start), end)
	body, mac, ok := strings.Cut(record, ":mac=")
	if !ok {
		t.Fatalf("no mac in %q", record)
	}
	fields = map[string]string{}
	for _, field := range strings.Split(body, ":") {
		k, v, _ := strings.Cut(field, "=")
		fields[k] = v
	}
	decode := func(s string) string {
		b, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			t.Fatalf("%q: %v", s, err)
		}
		return string(b)
	}
	for _, a := range strings.Split(fields["argv"], ",") {
		argv = append(argv, decode(a))
	}
	if cwd, ok := fields["cwd"]; ok {
		fields["cwd"] = decode(cwd)
	}
	sum := sha256.Sum256([]byte(body + ":" + token))
	return fields, argv, mac == hex.EncodeToString(sum[:])
}

// The record tells herdr-core how to restore the session: the process that is
// Claude Code, the command, and the folder it started in (the project's, not
// the one the hook was told Claude Code is in now).
func TestHookHerdrCoreRestore(t *testing.T) {
	c, rec, conv, bin := hcHook(t)
	tty := hcTTY(t)
	writeModeRows(t, conv, `{"type":"permission-mode","permissionMode":"default"}`)
	t.Setenv("OSC7577_TOKEN", "tok")
	t.Setenv("CLAUDE_PID", strconv.Itoa(os.Getppid()))
	t.Setenv("CLAUDE_PROJECT_DIR", "/proj")
	t.Setenv("CLAUDE_EFFORT", "high")
	claudeStartArgs = func(pid int) ([]string, bool) {
		if pid != os.Getppid() {
			t.Errorf("start args asked for pid %d", pid)
		}
		return []string{"claude", "--add-dir", "../lib"}, true
	}
	before := time.Now().Unix()
	out, errOut, code := c.run(hookJSON(t, map[string]string{"session_id": "s1", "transcript_path": conv, "cwd": "/proj/sub", "permission_mode": "acceptEdits"}), "hook", "herdr")
	if code != 0 || out != "" || errOut != "" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	if want := [][]string{{bin, "label", "t5k", "ccam.account=work"}}; !reflect.DeepEqual(rec.calls(), want) {
		t.Fatalf("calls %q, want %q", rec.calls(), want)
	}
	data, err := os.ReadFile(tty)
	if err != nil {
		t.Fatal(err)
	}
	fields, argv, macOK := decodeFrame(t, string(data), "tok")
	if fields["pid"] != strconv.Itoa(os.Getppid()) {
		t.Errorf("pid %q, want the parent's %d", fields["pid"], os.Getppid())
	}
	if at, err := strconv.ParseInt(fields["time"], 10, 64); err != nil || at < before || at > time.Now().Unix() {
		t.Errorf("time %q", fields["time"])
	}
	want := []string{"ccam", "run", "work", "--resume", "s1", "--add-dir", "../lib", "--permission-mode", "acceptEdits", "--effort", "high"}
	if !reflect.DeepEqual(argv, want) {
		t.Errorf("argv %q, want %q", argv, want)
	}
	if fields["cwd"] != "/proj" {
		t.Errorf("cwd %q, want /proj", fields["cwd"])
	}
	if !macOK {
		t.Error("the mac is not the SHA-256 of the body and the token")
	}
}

// Whatever keeps the hook from telling herdr-core how to restore the session,
// it still labels, prints nothing and does not fail.
func TestHookHerdrCoreRestoreSilent(t *testing.T) {
	// Found now: PATH is the folder of herdr-core alone once a test has set up.
	sleepBin, err := exec.LookPath("sleep")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name      string
		tweak     func(t *testing.T, conv string)
		wantFrame bool // sent, without a folder
	}{
		{name: "no token", tweak: func(t *testing.T, _ string) { t.Setenv("OSC7577_TOKEN", "") }},
		{name: "claude is not an ancestor", tweak: func(t *testing.T, _ string) {
			sleep := exec.Command(sleepBin, "30")
			if err := sleep.Start(); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { sleep.Process.Kill(); sleep.Wait() })
			t.Setenv("CLAUDE_PID", strconv.Itoa(sleep.Process.Pid))
		}},
		{name: "no terminal", tweak: func(*testing.T, string) {
			claudeTTY = func(int) (string, bool) { return "", false }
		}},
		{name: "relative project folder", wantFrame: true, tweak: func(t *testing.T, _ string) { t.Setenv("CLAUDE_PROJECT_DIR", "proj") }},
		{name: "no conversation", tweak: func(t *testing.T, conv string) {
			if err := os.Remove(conv); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, rec, conv, bin := hcHook(t)
			tty := hcTTY(t)
			writeModeRows(t, conv, `{"type":"permission-mode","permissionMode":"default"}`)
			t.Setenv("OSC7577_TOKEN", "tok")
			t.Setenv("CLAUDE_PID", strconv.Itoa(os.Getppid()))
			t.Setenv("CLAUDE_PROJECT_DIR", "/proj")
			tt.tweak(t, conv)
			out, errOut, code := c.run(hookJSON(t, map[string]string{"session_id": "s1", "transcript_path": conv, "cwd": "/proj/sub"}), "hook", "herdr")
			if code != 0 || out != "" || errOut != "" {
				t.Fatalf("%d %q %q", code, out, errOut)
			}
			if want := [][]string{{bin, "label", "t5k", "ccam.account=work"}}; !reflect.DeepEqual(rec.calls(), want) {
				t.Fatalf("calls %q, want %q", rec.calls(), want)
			}
			data, _ := os.ReadFile(tty)
			if !tt.wantFrame {
				if len(data) != 0 {
					t.Fatalf("written to the terminal: %q", data)
				}
				return
			}
			fields, argv, macOK := decodeFrame(t, string(data), "tok")
			if _, ok := fields["cwd"]; ok || !macOK || argv[0] != "ccam" {
				t.Fatalf("want a record without a folder, got %q", data)
			}
		})
	}
}

// The label and the restore do not wait on each other: a herdr-core that
// fails does not keep the record from the terminal, nor a terminal that
// cannot be written to keep the label from herdr-core.
func TestHookHerdrCoreCallsAreIndependent(t *testing.T) {
	setup := func(t *testing.T) (*testCLI, *herdrCalls, string, string) {
		c, rec, conv, _ := hcHook(t)
		tty := hcTTY(t)
		writeModeRows(t, conv, `{"type":"permission-mode","permissionMode":"default"}`)
		t.Setenv("OSC7577_TOKEN", "tok")
		t.Setenv("CLAUDE_PID", strconv.Itoa(os.Getppid()))
		return c, rec, conv, tty
	}
	input := func(t *testing.T, conv string) string {
		return hookJSON(t, map[string]string{"session_id": "s1", "transcript_path": conv})
	}
	t.Run("label fails", func(t *testing.T) {
		c, rec, conv, tty := setup(t)
		rec.err = errors.New("herdr-core is gone")
		if out, errOut, code := c.run(input(t, conv), "hook", "herdr"); code != 0 || out != "" || errOut != "" {
			t.Fatalf("%d %q %q", code, out, errOut)
		}
		if len(rec.calls()) != 1 {
			t.Fatalf("calls %q", rec.calls())
		}
		if data, _ := os.ReadFile(tty); len(data) == 0 {
			t.Fatal("no record written")
		}
	})
	t.Run("write fails", func(t *testing.T) {
		c, rec, conv, tty := setup(t)
		old := writeTTY
		writeTTY = func(string, []byte) error { return errors.New("terminal is gone") }
		t.Cleanup(func() { writeTTY = old })
		if out, errOut, code := c.run(input(t, conv), "hook", "herdr"); code != 0 || out != "" || errOut != "" {
			t.Fatalf("%d %q %q", code, out, errOut)
		}
		if len(rec.calls()) != 1 {
			t.Fatalf("calls %q", rec.calls())
		}
		if data, _ := os.ReadFile(tty); len(data) != 0 {
			t.Fatalf("written: %q", data)
		}
	})
}

// writeTTY adds to a terminal that is there, and makes none.
func TestWriteTTY(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tty")
	if err := os.WriteFile(path, []byte("shown\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeTTY(path, []byte("record")); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); string(data) != "shown\nrecord" {
		t.Fatalf("file holds %q", data)
	}
	missing := filepath.Join(dir, "gone")
	if err := writeTTY(missing, []byte("record")); err == nil {
		t.Fatal("no error for a terminal that is not there")
	}
	if _, err := os.Stat(missing); err == nil {
		t.Fatal("a file was made")
	}
}
