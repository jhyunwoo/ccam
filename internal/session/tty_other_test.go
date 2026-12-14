//go:build !linux && !darwin

package session

import (
	"os"
	"testing"
)

func TestTTYIsUnknownHere(t *testing.T) {
	if path, ok := TTY(os.Getpid()); ok {
		t.Fatalf("TTY = %s, want none", path)
	}
}
