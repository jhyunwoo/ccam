package app

import (
	"os"
	"runtime"
	"slices"
	"strings"
	"syscall"
)

// withoutMallocLogging starts ccam again, in this process, without the
// MallocStackLogging variables when it has any. With one set, whatever its
// value ("0" too), macOS's malloc writes a line to the terminal in every
// process ccam forks, before that becomes another program, and the lines land
// all over the dashboard. malloc reads them before main, so unsetting them
// here would be too late. It returns when there is nothing to do or the exec
// failed; ccam then just runs on.
func withoutMallocLogging(argv []string) {
	if runtime.GOOS != "darwin" {
		return
	}
	environ := os.Environ()
	env := dropMallocLogging(environ)
	if len(env) == len(environ) {
		return
	}
	if self, err := os.Executable(); err == nil {
		_ = syscall.Exec(self, argv, env)
	}
}

// dropMallocLogging is environ without the MallocStackLogging variables.
func dropMallocLogging(environ []string) []string {
	return slices.DeleteFunc(slices.Clone(environ), func(kv string) bool {
		return strings.HasPrefix(kv, "MallocStackLogging")
	})
}
