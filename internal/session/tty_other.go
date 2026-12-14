//go:build !linux && !darwin

package session

// TTY is unknown here.
func TTY(pid int) (string, bool) { return "", false }
