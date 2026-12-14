//go:build !windows

package e2e

import "syscall"

// noTerminal starts a program in a session of its own, which has no
// controlling terminal: the terminal go test runs in is not the one of the
// Claude Code a test plays, and the hook writes restore records to that.
func noTerminal() *syscall.SysProcAttr { return &syscall.SysProcAttr{Setsid: true} }

// killGroup stops the process pid started in a session of its own (what the
// fake herdr-core makes of a terminal) and everything it started.
func killGroup(pid int) { _ = syscall.Kill(-pid, syscall.SIGKILL) }
