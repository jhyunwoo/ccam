package session

import (
	"path/filepath"

	"golang.org/x/sys/unix"
)

// noDev is NODEV of <sys/types.h>: the controlling terminal of a process
// that has none.
const noDev = -1

// TTY is the terminal device that is the controlling terminal of process
// pid: kern.proc.pid gives its device number (e_tdev), and the /dev/ttys*
// node with that number is the path. A pty slave is one of those.
func TTY(pid int) (string, bool) {
	if pid <= 0 {
		return "", false
	}
	kp, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil || kp.Proc.P_pid != int32(pid) || kp.Eproc.Tdev == noDev {
		return "", false
	}
	nodes, _ := filepath.Glob("/dev/ttys*")
	for _, node := range nodes {
		var st unix.Stat_t
		if unix.Stat(node, &st) == nil && st.Rdev == kp.Eproc.Tdev {
			return node, true
		}
	}
	return "", false
}
