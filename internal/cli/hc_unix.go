//go:build !windows

package cli

import (
	"os"
	"syscall"
)

// writeTTY writes data, in one write, to the terminal device at path, which
// must be there. O_NOCTTY keeps a terminal that is nobody's from becoming this
// process's controlling terminal. A variable so tests can stand in for it.
var writeTTY = func(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|syscall.O_NOCTTY, 0)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}
