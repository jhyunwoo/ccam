package signin

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"time"
)

// Proc is a process started by StartPTY.
type Proc interface {
	// Output is the process's stdout and stderr together (on Windows, what
	// its pseudo-console shows). It reaches EOF once the process has ended,
	// at the latest outputGrace after (a process it started may hold the
	// pipe open on Unix); reading it to the end also releases it.
	Output() io.Reader
	// Wait waits until the process has been reaped. An exit code other than
	// 0 is an *exec.ExitError; a process ended because StartPTY's context
	// ended gives that context's error.
	Wait() error
}

// outputGrace is how long Output may go on after the process has been
// reaped, on Unix. A process it started can hold the pipe open for as long
// as it lives; after this the pipe is closed, so Output ends. On Windows
// the output ends with the pseudo-console, which is closed at the reaping.
var outputGrace = 2 * time.Second

// The pseudo-terminal is wide enough that a sign-in URL is never wrapped.
const ptyWidth, ptyHeight = 4096, 24

// StartPTY starts c (made by launcher.ClaudeCommand) with its stdin on a
// pseudo-terminal: `claude mcp login` refuses to run without one. On Unix
// stdout and stderr go to a pipe instead, so Claude Code shows no paste
// prompt; on Windows the pseudo-console has every handle. When ctx ends,
// the process and what it started are killed and reaped.
func StartPTY(ctx context.Context, c *exec.Cmd) (Proc, error) {
	return startPTY(ctx, c)
}

// proc is a Proc whose reaping goroutine sets err and then closes done.
type proc struct {
	out  io.Reader
	done chan struct{}
	err  error
}

func (p *proc) Output() io.Reader { return p.out }

func (p *proc) Wait() error {
	<-p.done
	return p.err
}

// closeAtEnd reads f and closes it at the first failed read, EOF included.
// f closed from elsewhere (after outputGrace) reads as EOF.
type closeAtEnd struct {
	f   *os.File
	err error
}

func (r *closeAtEnd) Read(b []byte) (int, error) {
	if r.err != nil {
		return 0, r.err
	}
	n, err := r.f.Read(b)
	if errors.Is(err, os.ErrClosed) {
		err = io.EOF
	}
	if err != nil {
		r.err = err
		r.f.Close()
	}
	return n, err
}
