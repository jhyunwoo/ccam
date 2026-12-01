//go:build !windows

package signin

import (
	"context"
	"os"
	"os/exec"
	"syscall"
	"time"

	"github.com/charmbracelet/x/xpty"
)

func startPTY(ctx context.Context, c *exec.Cmd) (Proc, error) {
	pt, err := xpty.NewUnixPty(ptyWidth, ptyHeight)
	if err != nil {
		return nil, err
	}
	r, w, err := os.Pipe()
	if err != nil {
		_ = pt.Close()
		return nil, err
	}
	c.Stdin, c.Stdout, c.Stderr = pt.Slave(), w, w
	// A session of its own makes the pty c's controlling terminal (Ctty is
	// the child's fd 0) and c the leader of a new process group, which a
	// kill of -pid ends whole.
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
	if c.Cancel != nil { // made by exec.CommandContext
		c.Cancel = func() error { return syscall.Kill(-c.Process.Pid, syscall.SIGKILL) }
	}
	err = c.Start()
	pt.Slave().Close()
	w.Close()
	if err != nil {
		pt.Master().Close()
		r.Close()
		return nil, err
	}

	p := &proc{out: &closeAtEnd{f: r}, done: make(chan struct{})}
	pid := c.Process.Pid
	var killed bool
	fired := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		killed = syscall.Kill(-pid, syscall.SIGKILL) == nil
		close(fired)
	})
	go func() {
		err := c.Wait()
		if !stop() {
			<-fired
			if killed {
				err = ctx.Err()
			}
		}
		// The master stays open until now: closing it would hang up c.
		pt.Master().Close()
		// What c started may hold the pipe open; Output ends anyway.
		time.AfterFunc(outputGrace, func() { r.Close() })
		p.err = err
		close(p.done)
	}()
	return p, nil
}
