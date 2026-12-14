package cli

import (
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The published test vectors of herdr-core (crates/herdr-core/src/resume/protocol.rs).
func TestResumeFrameVectors(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("ccam sends herdr-core's restore record only on Linux and macOS, where these paths are absolute")
	}
	const token = "dummy-token-replace-me"
	at := time.Unix(1795543200, 0)
	tests := []struct {
		name string
		pid  int
		argv []string
		cwd  string
		body string
		mac  string
	}{
		{name: "nvim", pid: 74877, argv: []string{"nvim", "-S", "/home/user/.local/state/nvim/sessions/8f2c1d.vim"},
			body: "pid=74877:time=1795543200:argv=bnZpbQ==,LVM=,L2hvbWUvdXNlci8ubG9jYWwvc3RhdGUvbnZpbS9zZXNzaW9ucy84ZjJjMWQudmlt",
			mac:  "9dbb99bfb856749a87563839d7ce9062818d78cf25909db93f309e0cd3b1909b"},
		{name: "lazygit", pid: 74877, argv: []string{"lazygit"}, cwd: "/home/user/src/project",
			body: "pid=74877:time=1795543200:argv=bGF6eWdpdA==:cwd=L2hvbWUvdXNlci9zcmMvcHJvamVjdA==",
			mac:  "35cb909805c380336efd3689a125acc774a9dec8422a1d21492ebec06ca758e1"},
		{name: "resume-wrap", pid: 90412, argv: []string{"resume-wrap", "ssh", "devbox"},
			body: "pid=90412:time=1795543200:argv=cmVzdW1lLXdyYXA=,c3No,ZGV2Ym94",
			mac:  "e76149d0ba54a83570ffab0583867dacdfa23928ba9d18604f0badea88b62b65"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := resumeFrame(token, tt.pid, at, tt.argv, tt.cwd)
			if !ok {
				t.Fatal("frame refused")
			}
			if want := "\x1b]7577;" + tt.body + ":mac=" + tt.mac + "\x1b\\"; got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

func TestResumeFrameLimits(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("ccam sends herdr-core's restore record only on Linux and macOS, where these paths are absolute")
	}
	frame := func(argv []string, cwd string) (string, bool) {
		return resumeFrame("t", 1, time.Unix(1, 0), argv, cwd)
	}
	many := func(n int) []string {
		argv := []string{"ccam"}
		for len(argv) < n {
			argv = append(argv, "a")
		}
		return argv
	}
	tests := []struct {
		name string
		argv []string
		cwd  string
		ok   bool
	}{
		{name: "64 elements", argv: many(64), ok: true},
		{name: "65 elements", argv: many(65)},
		{name: "no elements", argv: nil},
		{name: "a newline", argv: []string{"ccam", "a\nb"}},
		{name: "a delete character", argv: []string{"ccam", "a\x7fb"}},
		{name: "a NUL", argv: []string{"ccam", "a\x00b"}},
		{name: "a C1 control character", argv: []string{"ccam", "a\u0085b"}},
		{name: "invalid UTF-8", argv: []string{"ccam", "a\xffb"}},
		{name: "text beyond ASCII", argv: []string{"ccam", "café 中"}, ok: true},
		{name: "a flag as the program", argv: []string{"-x", "a"}},
		{name: "a relative path as the program", argv: []string{"./a"}},
		{name: "a directory path as the program", argv: []string{"bin/x"}},
		{name: "an empty program", argv: []string{""}},
		{name: "the current directory as the program", argv: []string{"."}},
		{name: "the parent directory as the program", argv: []string{".."}},
		{name: "an absolute program", argv: []string{"/usr/local/bin/ccam"}, ok: true},
		{name: "a bare program", argv: []string{"ccam"}, ok: true},
		{name: "an absolute cwd", argv: []string{"ccam"}, cwd: "/p", ok: true},
		{name: "a cwd with a control character", argv: []string{"ccam"}, cwd: "/p\nq"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, ok := frame(tt.argv, tt.cwd); ok != tt.ok {
				t.Fatalf("ok = %v, want %v", ok, tt.ok)
			}
		})
	}

	t.Run("a relative cwd is left out", func(t *testing.T) {
		got, ok := frame([]string{"ccam"}, "rel/dir")
		if !ok {
			t.Fatal("frame refused")
		}
		if strings.Contains(got, ":cwd=") {
			t.Fatalf("frame carries the cwd: %q", got)
		}
		if want, _ := frame([]string{"ccam"}, ""); got != want {
			t.Fatalf("got %q, want the frame without a cwd %q", got, want)
		}
	})
	t.Run("an absolute cwd is carried", func(t *testing.T) {
		got, ok := frame([]string{"ccam"}, "/p")
		if !ok || !strings.Contains(got, ":cwd=L3A=:mac=") {
			t.Fatalf("got %q %v", got, ok)
		}
	})
	t.Run("an empty token", func(t *testing.T) {
		if _, ok := resumeFrame("", 1, time.Unix(1, 0), []string{"ccam"}, ""); ok {
			t.Fatal("frame built without a token")
		}
	})
	for _, pid := range []int{0, -1} {
		t.Run("pid "+strconv.Itoa(pid), func(t *testing.T) {
			if _, ok := resumeFrame("t", pid, time.Unix(1, 0), []string{"ccam"}, ""); ok {
				t.Fatal("frame built without a pid")
			}
		})
	}

	t.Run("8192 bytes in all", func(t *testing.T) {
		// One element grows until the frame is 8192 bytes; a pid with one more
		// digit then makes it 8193. The time's digits move the size by single
		// bytes, so that some length of the element lands on 8192 exactly.
		for _, secs := range []int64{0, 10, 100, 1000} {
			at := time.Unix(secs, 0)
			for n := 1; ; n++ {
				argv := []string{"ccam", strings.Repeat("a", n)}
				got, ok := resumeFrame("t", 9, at, argv, "")
				if !ok {
					break
				}
				if len(got) != 8192 {
					continue
				}
				if _, ok := resumeFrame("t", 10, at, argv, ""); ok {
					t.Fatal("a frame of 8193 bytes is built")
				}
				return
			}
		}
		t.Fatal("no frame of 8192 bytes found")
	})
}

func TestResumeArgvFallsBackForHerdrCore(t *testing.T) {
	fits := func(argv []string) bool {
		_, ok := resumeFrame("t", 1, time.Unix(0, 0), argv, "/p")
		return ok
	}
	userArgs := []string{"--append-system-prompt", strings.Repeat("x", 9000)}
	got, ok := resumeArgv("work", "s1", userArgs, "acceptEdits", "high", fits)
	want := []string{"ccam", "run", "work", "--resume", "s1", "--permission-mode", "acceptEdits", "--effort", "high"}
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q %v, want %q", got, ok, want)
	}
	// What fits is carried whole.
	got, ok = resumeArgv("work", "s1", []string{"--add-dir", "../lib"}, "acceptEdits", "high", fits)
	want = []string{"ccam", "run", "work", "--resume", "s1", "--add-dir", "../lib", "--permission-mode", "acceptEdits", "--effort", "high"}
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q %v, want %q", got, ok, want)
	}
	// And nothing fitting is no.
	if _, ok := resumeArgv("work", "s1", nil, "", "", func([]string) bool { return false }); ok {
		t.Fatal("an argv that fits nothing is given")
	}
}
