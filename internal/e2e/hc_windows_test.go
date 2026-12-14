package e2e

import "syscall"

// noTerminal is how a program starts on Windows, where the hook writes no
// restore record to a terminal.
func noTerminal() *syscall.SysProcAttr { return nil }

// killGroup does nothing on Windows, where the tests of the Herdr app's
// terminals do not run.
func killGroup(int) {}
