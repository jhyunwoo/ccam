package session

import (
	"os"
	"strconv"
	"strings"
)

// Parent is the parent of process pid: field 4 of /proc/<pid>/stat.
func Parent(pid int) (int, bool) {
	fields, ok := stat(pid)
	if !ok || len(fields) < 2 {
		return 0, false
	}
	ppid, err := strconv.Atoi(fields[1])
	return ppid, err == nil
}

// Exe is the program process pid runs, links resolved (/proc/<pid>/exe).
func Exe(pid int) (string, bool) {
	path, err := os.Readlink("/proc/" + strconv.Itoa(pid) + "/exe")
	return path, err == nil
}

// Args is the argv process pid was started with (/proc/<pid>/cmdline).
func Args(pid int) ([]string, bool) {
	if pid <= 0 {
		return nil, false
	}
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/cmdline")
	if err != nil || len(b) == 0 {
		return nil, false
	}
	return strings.Split(strings.TrimSuffix(string(b), "\x00"), "\x00"), true
}
