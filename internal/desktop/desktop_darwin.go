package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// QuitHint is what a refusal adds after asking to quit a window.
const QuitHint = ""

const notOnFolderHint = ""

const bundleID = "com.anthropic.claudefordesktop"

// helperTimeout bounds ps, open and osascript.
const helperTimeout = 10 * time.Second

// What a login session gives an app started from the Dock, as far as the
// app needs it. `open` hands the app its own environment, so a terminal's
// variables (CLAUDE_CONFIG_DIR, CCAM_*, a token) would reach the app and
// the Claude Code it runs.
var launchKeys = []string{"HOME", "USER", "LOGNAME", "SHELL", "TMPDIR", "LANG"}

const launchPath = "/usr/bin:/bin:/usr/sbin:/sbin"

// ps and command are replaced in tests.
var (
	// ps prints the id and the command line of every process.
	ps = func() ([]byte, error) {
		ctx, cancel := context.WithTimeout(context.Background(), helperTimeout)
		defer cancel()
		return exec.CommandContext(ctx, "/bin/ps", "-axww", "-o", "pid=,command=").Output()
	}
	// command runs a helper with env as its whole environment.
	command = func(env []string, name string, args ...string) ([]byte, error) {
		ctx, cancel := context.WithTimeout(context.Background(), helperTimeout)
		defer cancel()
		c := exec.CommandContext(ctx, name, args...)
		c.Env = env
		return c.CombinedOutput()
	}
)

func platform() System {
	return System{Supported: true, Running: running, Start: start, Show: show}
}

// running finds the copies in one process list: the app does not stop a
// second copy on a folder, so the process list is the only record of one.
func running(dirs []string) (map[string]int, error) {
	out, err := ps()
	if err != nil {
		return nil, fmt.Errorf("could not read the process list (%v)", err)
	}
	open, rows := mainProcesses(string(out), dirs)
	if rows == 0 {
		return nil, errors.New("could not read the process list (it is empty)")
	}
	return open, nil
}

// mainProcesses finds, in the output of ps, the app's main process on each
// of dirs, and counts the rows it read. The main process carries the switch
// and no --type=, which its helper processes do. ps joins the arguments
// with spaces, so the switch must end at a space or at the end of the line,
// and the program must be an app bundle's own, which leaves out the `open`
// that carries the switch for a moment.
func mainProcesses(out string, dirs []string) (map[string]int, int) {
	open, rows := map[string]int{}, 0
	for line := range strings.SplitSeq(out, "\n") {
		id, cmd, _ := strings.Cut(strings.TrimSpace(line), " ")
		pid, err := strconv.Atoi(id)
		if err != nil {
			continue
		}
		rows++
		if strings.Contains(cmd, " --type=") {
			continue
		}
		for _, dir := range dirs {
			sw := "--user-data-dir=" + dir
			at := strings.Index(cmd, sw)
			if at < 0 || !strings.Contains(cmd[:at], ".app/Contents/MacOS/") {
				continue
			}
			if rest := cmd[at+len(sw):]; rest != "" && rest[0] != ' ' {
				continue
			}
			if _, ok := open[dir]; !ok {
				open[dir] = pid
			}
		}
	}
	return open, rows
}

// launchEnv is the environment the app is started with.
func launchEnv() []string {
	env := []string{"PATH=" + launchPath}
	for _, k := range launchKeys {
		if v := os.Getenv(k); v != "" {
			env = append(env, k+"="+v)
		}
	}
	return env
}

func start(dir string) error {
	out, err := command(launchEnv(), "/usr/bin/open", "-n", "-b", bundleID, "--args", "--user-data-dir="+dir)
	if err != nil {
		return fmt.Errorf("could not start Claude Desktop (%s); is it installed? %s", lastLine(out, err), DownloadURL)
	}
	return nil
}

// show brings the copy with this process id forward. AppKit needs no
// permission for it, as scripting System Events would.
func show(_ string, pid int) error {
	script := fmt.Sprintf(`ObjC.import("AppKit"); var app = $.NSRunningApplication.runningApplicationWithProcessIdentifier(%d); app.isNil() ? false : app.activateWithOptions($.NSApplicationActivateAllWindows)`, pid)
	out, err := command(os.Environ(), "/usr/bin/osascript", "-l", "JavaScript", "-e", script)
	if err != nil || strings.TrimSpace(string(out)) != "true" {
		return fmt.Errorf("osascript: %s", lastLine(out, err))
	}
	return nil
}

// lastLine is the last line a helper printed, or its error.
func lastLine(out []byte, err error) string {
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if s := strings.TrimSpace(lines[len(lines)-1]); s != "" {
		return s
	}
	if err != nil {
		return err.Error()
	}
	return "no answer"
}
