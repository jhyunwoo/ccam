package creds

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// nfc is s in Unicode NFC, as Claude Code hashes a config dir's path.
func nfc(s string) string { return norm.NFC.String(s) }

// Read returns the stored login JSON, Keychain first, then the fallback file.
// When the Keychain gave no answer (the security command ran out of time, could
// not start or was killed, as on a machine with nothing to spare) and there is no
// such file, the error is ErrKeychain: the login may well be there.
func Read(dir, home string) ([]byte, Source, error) {
	ctx, cancel := context.WithTimeout(context.Background(), keychainTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "security", "find-generic-password",
		"-a", KeychainAccount(), "-w", "-s", KeychainService(dir, home)).Output()
	if err == nil && len(out) > 0 {
		return out, Keychain, nil
	}
	data, src, ferr := readFile(dir)
	var exit *exec.ExitError
	if errors.Is(ferr, ErrNone) && (ctx.Err() != nil || err != nil && !(errors.As(err, &exit) && exit.Exited())) {
		return nil, Keychain, ErrKeychain
	}
	return data, src, ferr
}

// loginStamp changes whenever the login of dir may have: it is the times and
// sizes of the login Keychain's file and of the fallback file. It is "" when
// neither is there, as with logins in a Keychain somewhere else.
func loginStamp(dir, home string) string {
	var b strings.Builder
	found := false
	for _, path := range []string{filepath.Join(home, "Library", "Keychains", "login.keychain-db"), FilePath(dir)} {
		if info, err := os.Stat(path); err == nil {
			fmt.Fprintf(&b, "%d %d", info.ModTime().UnixNano(), info.Size())
			found = true
		}
		b.WriteByte(';')
	}
	if !found {
		return ""
	}
	return b.String()
}
