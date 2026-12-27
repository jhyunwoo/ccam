package desktop

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
)

// No test may start, focus or look for the Claude Desktop installed here.
func TestMain(m *testing.M) {
	ps = func() ([]byte, error) { panic("a test read the real process list") }
	command = func(_ []string, name string, _ ...string) ([]byte, error) {
		panic("a test ran " + name)
	}
	os.Exit(m.Run())
}

const app = "/Applications/Claude.app/Contents/MacOS/Claude"
const helper = "/Applications/Claude.app/Contents/Frameworks/Claude Helper.app/Contents/MacOS/Claude Helper"

func TestMainProcesses(t *testing.T) {
	work, side, spaced := "/d/desktop/work", "/d/desktop/side", "/Users/a b/ccam/desktop/job"
	out := strings.Join([]string{
		"    1 /sbin/launchd",
		"  300 " + app, // the normal app, on its usual folder
		"  301 " + helper + " --type=renderer --user-data-dir=/Users/me/Library/Application Support/Claude",
		"  410 " + app + " --user-data-dir=" + work,
		"  411 " + helper + " --type=gpu-process --user-data-dir=" + work + " --seatbelt-client=41",
		"  420 " + app + " --user-data-dir=" + work + "-2", // another folder, whose name begins the same
		"  430 /usr/bin/open -n -b com.anthropic.claudefordesktop --args --user-data-dir=" + side,
		"  440 " + app + " --user-data-dir=" + spaced + " --no-sandbox",
		"  450 grep --user-data-dir=" + side,
		"",
	}, "\n")
	open, rows := mainProcesses(out, []string{work, side, spaced, work + "-2"})
	if rows != 9 {
		t.Fatalf("read %d rows", rows)
	}
	want := map[string]int{work: 410, work + "-2": 420, spaced: 440}
	if len(open) != len(want) {
		t.Fatalf("got %v, want %v", open, want)
	}
	for dir, pid := range want {
		if open[dir] != pid {
			t.Errorf("%s: pid %d, want %d", dir, open[dir], pid)
		}
	}
}

// A process list that cannot be read is not "no window".
func TestRunningFailsWithoutAProcessList(t *testing.T) {
	orig := ps
	t.Cleanup(func() { ps = orig })
	for name, fake := range map[string]func() ([]byte, error){
		"ps fails":   func() ([]byte, error) { return nil, errors.New("exit status 1") },
		"no process": func() ([]byte, error) { return []byte("\n"), nil },
	} {
		ps = fake
		if open, err := running([]string{"/d/desktop/work"}); err == nil {
			t.Errorf("%s: no error (%v)", name, open)
		}
	}
	ps = func() ([]byte, error) {
		return []byte("  1 /sbin/launchd\n 9 " + app + " --user-data-dir=/d/desktop/work\n"), nil
	}
	open, err := running([]string{"/d/desktop/work"})
	if err != nil || open["/d/desktop/work"] != 9 {
		t.Fatalf("%v %v", open, err)
	}
}

// The app gets a login session's variables, not the terminal's: nothing of
// the ccam session, and no token.
func TestStartPassesNoSessionVariables(t *testing.T) {
	t.Setenv("HOME", "/Users/me")
	t.Setenv("CLAUDE_CONFIG_DIR", "/x/profiles/work")
	t.Setenv("CCAM_PROFILE", "work")
	t.Setenv("CCAM_RELAY", "2:1")
	t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", "secret")
	t.Setenv("ANTHROPIC_API_KEY", "secret")
	t.Setenv("ANTHROPIC_AUTH_TOKEN", "secret")
	t.Setenv("PATH", "/venv/bin:/usr/bin")
	var gotEnv, gotArgv []string
	orig := command
	t.Cleanup(func() { command = orig })
	command = func(env []string, name string, args ...string) ([]byte, error) {
		gotEnv, gotArgv = env, append([]string{name}, args...)
		return nil, nil
	}
	dir := "/d/desktop/work"
	if err := start(dir); err != nil {
		t.Fatal(err)
	}
	want := []string{"/usr/bin/open", "-n", "-b", "com.anthropic.claudefordesktop", "--args", "--user-data-dir=" + dir}
	if !slices.Equal(gotArgv, want) {
		t.Fatalf("ran %q, want %q", gotArgv, want)
	}
	if !slices.Contains(gotEnv, "HOME=/Users/me") || !slices.Contains(gotEnv, "PATH=/usr/bin:/bin:/usr/sbin:/sbin") {
		t.Fatalf("env %q", gotEnv)
	}
	for _, kv := range gotEnv {
		name, _, _ := strings.Cut(kv, "=")
		if !slices.Contains(launchKeys, name) && name != "PATH" {
			t.Errorf("the app got %s", name)
		}
	}
}

func TestStartSaysWhenTheAppIsMissing(t *testing.T) {
	orig := command
	t.Cleanup(func() { command = orig })
	command = func([]string, string, ...string) ([]byte, error) {
		return []byte("Unable to find application named 'com.anthropic.claudefordesktop'\n"), errors.New("exit status 1")
	}
	err := start("/d/desktop/work")
	if err == nil || !strings.Contains(err.Error(), "Unable to find application") || !strings.Contains(err.Error(), DownloadURL) {
		t.Fatalf("got %v", err)
	}
}

func TestShowActivatesTheProcess(t *testing.T) {
	orig := command
	t.Cleanup(func() { command = orig })
	answer := "true\n"
	var argv []string
	command = func(_ []string, name string, args ...string) ([]byte, error) {
		argv = append([]string{name}, args...)
		return []byte(answer), nil
	}
	if err := show("/d/desktop/work", 410); err != nil {
		t.Fatal(err)
	}
	if argv[0] != "/usr/bin/osascript" || !strings.Contains(argv[len(argv)-1], "runningApplicationWithProcessIdentifier(410)") {
		t.Fatalf("ran %q", argv)
	}
	answer = "false\n"
	if err := show("/d/desktop/work", 410); err == nil {
		t.Fatal("no error when the process is not an app")
	}
}
