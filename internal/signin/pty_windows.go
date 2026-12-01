package signin

import (
	"context"
	"os"
	"os/exec"

	"github.com/charmbracelet/x/xpty"
	"golang.org/x/sys/windows"
)

func startPTY(ctx context.Context, c *exec.Cmd) (Proc, error) {
	pt, err := xpty.NewConPty(ptyWidth, ptyHeight)
	if err != nil {
		return nil, err
	}
	// Output reads a handle of its own on the pseudo-console's output pipe.
	// Closing the pseudo-console then breaks the pipe, which reads as EOF
	// once what is left in it has been read, instead of pulling the handle
	// from under a read.
	self := windows.CurrentProcess()
	var h windows.Handle
	if err := windows.DuplicateHandle(self, windows.Handle(pt.OutPipeReadFd()), self, &h, 0, false, windows.DUPLICATE_SAME_ACCESS); err != nil {
		_ = pt.Close()
		return nil, err
	}
	out := os.NewFile(uintptr(h), "conpty")
	if err := pt.Start(c); err != nil {
		_ = pt.Close()
		out.Close()
		return nil, err
	}

	p := &proc{out: &closeAtEnd{f: out}, done: make(chan struct{})}
	go func() {
		err := xpty.WaitProcess(ctx, c)
		// The output pipe ends only with the pseudo-console, not with c.
		_ = pt.Close()
		p.err = err
		close(p.done)
	}()
	return p, nil
}
