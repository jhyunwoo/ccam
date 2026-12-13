package session

import "os"

// IsAncestor reports whether pid is a strict ancestor of this process,
// walking Parent from this process up at most 16 steps.
func IsAncestor(pid int) bool {
	if pid <= 0 {
		return false
	}
	cur := os.Getpid()
	for range 16 {
		parent, ok := Parent(cur)
		if !ok || parent <= 0 {
			return false
		}
		if parent == pid {
			return true
		}
		cur = parent
	}
	return false
}
