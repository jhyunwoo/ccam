package session

import (
	"path/filepath"
	"strconv"

	"golang.org/x/sys/unix"
)

// TTY is the terminal device that is the controlling terminal of process
// pid: field 7 of /proc/<pid>/stat (tty_nr) gives its device number, and the
// node of /dev/pts (a pty slave) or /dev/tty* with that number is the path.
func TTY(pid int) (string, bool) {
	if pid <= 0 {
		return "", false
	}
	fields, ok := stat(pid)
	if !ok || len(fields) < 5 {
		return "", false
	}
	n, err := strconv.ParseInt(fields[4], 10, 64)
	if err != nil || n == 0 { // 0 is no controlling terminal
		return "", false
	}
	// tty_nr is the kernel's 32-bit device number: the major in bits 8-19,
	// the minor's low byte in bits 0-7 and the rest of it from bit 20 up.
	dev := uint32(n)
	major := (dev >> 8) & 0xfff
	minor := (dev & 0xff) | ((dev >> 12) & 0xfff00)
	for _, pattern := range []string{"/dev/pts/*", "/dev/tty*"} {
		nodes, _ := filepath.Glob(pattern)
		for _, node := range nodes {
			var st unix.Stat_t
			if unix.Stat(node, &st) != nil {
				continue
			}
			if unix.Major(uint64(st.Rdev)) == major && unix.Minor(uint64(st.Rdev)) == minor {
				return node, true
			}
		}
	}
	return "", false
}
