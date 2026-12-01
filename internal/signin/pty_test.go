package signin

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/charmbracelet/x/term"
)

// TestHelperProcess is not a test: StartPTY's tests run the test binary
// itself as the child. It reports whether its stdin and stdout are
// terminals, starts a copy of itself that shares its stdout if
// SIGNIN_HELPER_SPAWN is set, sleeps for SIGNIN_HELPER_SLEEP if set, and
// exits with code 3. The copy ignores the hangup that ending the session
// sends, says "child-ready <pid>" and sleeps, so only a kill of the whole
// process group ends it.
func TestHelperProcess(t *testing.T) {
	if os.Getenv("SIGNIN_HELPER") != "1" {
		return
	}
	if os.Getenv("SIGNIN_HELPER_CHILD") == "1" {
		signal.Ignore(syscall.SIGHUP)
		fmt.Printf("child-ready %d\n", os.Getpid())
		if runtime.GOOS != "windows" {
			os.NewFile(3, "ready").Close() // the parent may exit now
		}
		time.Sleep(time.Minute)
		os.Exit(0)
	}
	fmt.Printf("stdin-tty=%v\n", term.IsTerminal(os.Stdin.Fd()))
	fmt.Printf("stdout-tty=%v\n", term.IsTerminal(os.Stdout.Fd()))
	if os.Getenv("SIGNIN_HELPER_SPAWN") == "1" {
		c := helperCommand("SIGNIN_HELPER_CHILD=1")
		c.Stdout = os.Stdout
		// On Unix the copy must ignore the hangup before this process (the
		// session leader) exits; it closes its end of ready once it does.
		var ready *os.File
		if runtime.GOOS != "windows" {
			r, w, err := os.Pipe()
			if err != nil {
				os.Exit(4)
			}
			c.ExtraFiles, ready = []*os.File{w}, r
		}
		if err := c.Start(); err != nil {
			os.Exit(4)
		}
		if ready != nil {
			c.ExtraFiles[0].Close()
			_, _ = io.ReadAll(ready)
		}
	}
	if d, err := time.ParseDuration(os.Getenv("SIGNIN_HELPER_SLEEP")); err == nil {
		time.Sleep(d)
	}
	os.Exit(3)
}

func helperCommand(env ...string) *exec.Cmd {
	self, err := os.Executable()
	if err != nil {
		panic(err)
	}
	c := exec.Command(self, "-test.run=^TestHelperProcess$")
	c.Env = append(append(os.Environ(), "SIGNIN_HELPER=1"), env...)
	return c
}

// readAll reads r to EOF, failing the test if that takes longer than d.
func readAll(t *testing.T, r io.Reader, d time.Duration) string {
	t.Helper()
	type result struct {
		b   []byte
		err error
	}
	ch := make(chan result, 1)
	go func() {
		b, err := io.ReadAll(r)
		ch <- result{b, err}
	}()
	select {
	case res := <-ch:
		if res.err != nil {
			t.Fatalf("reading output: %v", res.err)
		}
		return string(res.b)
	case <-time.After(d):
		t.Fatalf("output did not reach EOF within %v", d)
		return ""
	}
}

// startedChild reads the helper's output up to its child's "child-ready"
// line and returns a reader of the rest. The child is killed when the test
// ends.
func startedChild(t *testing.T, p Proc) io.Reader {
	t.Helper()
	r := bufio.NewReader(p.Output())
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			t.Fatalf("output ended before the helper's child started: %v", err)
		}
		if _, pid, ok := strings.Cut(strings.TrimSpace(line), "child-ready "); ok {
			if n, err := strconv.Atoi(pid); err == nil {
				t.Cleanup(func() {
					if c, err := os.FindProcess(n); err == nil {
						_ = c.Kill()
					}
				})
			}
			return r
		}
	}
}

// wait calls p.Wait, failing the test if it does not return within d.
func wait(t *testing.T, p Proc, d time.Duration) error {
	t.Helper()
	ch := make(chan error, 1)
	go func() { ch <- p.Wait() }()
	select {
	case err := <-ch:
		return err
	case <-time.After(d):
		t.Fatalf("Wait did not return within %v", d)
		return nil
	}
}

func TestStartPTYGivesTerminalStdin(t *testing.T) {
	p, err := StartPTY(context.Background(), helperCommand())
	if err != nil {
		t.Fatal(err)
	}
	out := readAll(t, p.Output(), 10*time.Second)
	if !strings.Contains(out, "stdin-tty=true") {
		t.Errorf("stdin is not a terminal; output:\n%s", out)
	}
	// ConPTY gives the child a console on every handle; on Unix stdout is a
	// pipe, so Claude Code prints no paste prompt.
	if runtime.GOOS != "windows" && !strings.Contains(out, "stdout-tty=false") {
		t.Errorf("stdout is a terminal; output:\n%s", out)
	}
	err = wait(t, p, 10*time.Second)
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ExitCode() != 3 {
		t.Errorf("Wait = %v, want exit code 3", err)
	}
}

// The helper's own child keeps the output pipe open, so the output reaches
// EOF only if ending the context ends every process the command started.
func TestStartPTYCancelKills(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p, err := StartPTY(ctx, helperCommand("SIGNIN_HELPER_SLEEP=1m", "SIGNIN_HELPER_SPAWN=1"))
	if err != nil {
		t.Fatal(err)
	}
	rest := startedChild(t, p)
	cancel()
	err = wait(t, p, 5*time.Second)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Wait = %v, want context.Canceled", err)
	}
	readAll(t, rest, 5*time.Second)
}

// A command made with exec.CommandContext (as launcher.ClaudeCommand makes
// it) is ended whole when that context ends, not just its first process.
// On Windows the command is not started by os/exec, which then never
// watches its context: only StartPTY's context ends it there.
func TestStartPTYCommandContextKills(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("os/exec does not start the command on Windows")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	h := helperCommand("SIGNIN_HELPER_SLEEP=1m", "SIGNIN_HELPER_SPAWN=1")
	c := exec.CommandContext(ctx, h.Path, h.Args[1:]...)
	c.Env = h.Env
	p, err := StartPTY(context.Background(), c)
	if err != nil {
		t.Fatal(err)
	}
	rest := startedChild(t, p)
	cancel()
	if err := wait(t, p, 5*time.Second); err == nil {
		t.Error("Wait = nil, want an error after the command's context ended")
	}
	readAll(t, rest, 5*time.Second)
}

// A process the login started may keep the output pipe open after the
// login has ended (here one that ignores the hangup and outlives it). The
// output still ends soon after the login is reaped, so a reader of it to
// the end (the Manager, and through it Close) is not held up.
func TestStartPTYOutputEndsAfterExit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the output ends with the pseudo-console, closed when the login is reaped")
	}
	orig := outputGrace
	outputGrace = 200 * time.Millisecond
	t.Cleanup(func() { outputGrace = orig })
	p, err := StartPTY(context.Background(), helperCommand("SIGNIN_HELPER_SPAWN=1"))
	if err != nil {
		t.Fatal(err)
	}
	rest := startedChild(t, p)
	start := time.Now() // the leader exits after this, so the grace starts later
	var ee *exec.ExitError
	if err := wait(t, p, 5*time.Second); !errors.As(err, &ee) || ee.ExitCode() != 3 {
		t.Errorf("Wait = %v, want exit code 3", err)
	}
	readAll(t, rest, outputGrace+3*time.Second)
	if took := time.Since(start); took < outputGrace/2 {
		t.Errorf("output ended %v after the exit, before the grace of %v", took, outputGrace)
	}
}
