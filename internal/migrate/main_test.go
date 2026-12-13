package migrate

import (
	"os"
	"path/filepath"
	"testing"
)

// The fixtures' ~/.claude is a default login store, which creds.Read on
// macOS looks up in the Keychain before the file: a security command that
// finds nothing keeps the real Keychain's login out of the tests.
func TestMain(m *testing.M) {
	bin, err := os.MkdirTemp("", "migrate-security")
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "security"), []byte("#!/bin/sh\nexit 44\n"), 0o755); err != nil {
		panic(err)
	}
	os.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	code := m.Run()
	os.RemoveAll(bin)
	os.Exit(code)
}
