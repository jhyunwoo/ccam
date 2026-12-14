package e2e

import "syscall"

// noTerminal is how a program starts on Windows, where the hook writes no
// restore record to a terminal.
func noTerminal() *syscall.SysProcAttr { return nil }
