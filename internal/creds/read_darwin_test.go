package creds

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jhyunwoo/ccam/internal/lock"
)

// A Keychain that does not answer must not hold up the choice of an
// account: Has gives up like Read does.
func TestHasGivesUpOnAHangingKeychain(t *testing.T) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "security"), []byte("#!/bin/sh\nexec sleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	start := time.Now()
	if Has(t.TempDir(), t.TempDir()) {
		t.Fatal("no login is stored")
	}
	if took := time.Since(start); took > keychainTimeout+5*time.Second {
		t.Fatalf("took %v", took)
	}
}

// fakeSecurity puts a security command first on the PATH that notes each
// start and then does what the file mode says: hang, or print a login.
func fakeSecurity(t *testing.T) (starts func() int, mode func(string)) {
	t.Helper()
	bin := t.TempDir()
	script := "#!/bin/sh\necho x >> '" + bin + "/starts'\ncase $(cat '" + bin + "/mode') in\n" +
		"hang) exec sleep 30 ;;\n" +
		"none) exit 44 ;;\n" +
		"killed) kill -9 $$ ;;\n" +
		"*) echo '{\"claudeAiOauth\":{\"accessToken\":\"secret-token\",\"refreshToken\":\"r\",\"expiresAt\":4000000000000}}' ;;\nesac\n"
	if err := os.WriteFile(filepath.Join(bin, "security"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	mode = func(m string) {
		if err := os.WriteFile(filepath.Join(bin, "mode"), []byte(m), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	mode("login")
	return func() int {
		data, _ := os.ReadFile(filepath.Join(bin, "starts"))
		return strings.Count(string(data), "x")
	}, mode
}

// keychainFile makes home's login Keychain file, dated at.
func keychainFile(t *testing.T, home string, at time.Time) {
	t.Helper()
	path := filepath.Join(home, "Library", "Keychains", "login.keychain-db")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, at, at); err != nil {
		t.Fatal(err)
	}
}

// Many ccams that ask at once start one security process between them, and
// none while the answer stands: until the Keychain changes, or a minute is
// over. Nothing of the login is written down.
func TestHasSavedAsksTheKeychainOnce(t *testing.T) {
	starts, mode := fakeSecurity(t)
	old := keychainTimeout
	keychainTimeout = time.Minute // a busy machine starts the script late
	t.Cleanup(func() { keychainTimeout = old })
	dir, home, file := t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "usage", "work.login")
	then := time.Now().Add(-time.Hour)
	keychainFile(t, home, then)

	var wg sync.WaitGroup
	for range 30 {
		wg.Go(func() {
			if !HasSaved(dir, home, file) {
				t.Error("a working login was not found")
			}
		})
	}
	wg.Wait()
	if n := starts(); n != 1 {
		t.Fatalf("%d security processes, want 1", n)
	}
	data, err := os.ReadFile(file)
	if err != nil || strings.Contains(string(data), "secret") {
		t.Fatalf("%q %v", data, err)
	}

	// Logged out: the Keychain's file changes with it.
	mode("none")
	keychainFile(t, home, then.Add(time.Minute))
	if HasSaved(dir, home, file) || starts() != 2 {
		t.Fatalf("a changed Keychain was not asked (%d starts)", starts())
	}
	// No login is not kept: a login shows at once.
	mode("login")
	if !HasSaved(dir, home, file) || starts() != 3 {
		t.Fatalf("a new login was missed (%d starts)", starts())
	}
	// A minute later it is asked again.
	_, stamp, _ := strings.Cut(string(data), "\n")
	past := strconv.FormatInt(time.Now().Add(-savedFor).UnixNano(), 10) + "\n" + stamp
	if err := os.WriteFile(file, []byte(past), 0o600); err != nil {
		t.Fatal(err)
	}
	if !HasSaved(dir, home, file) || starts() != 4 {
		t.Fatalf("an old answer still stood (%d starts)", starts())
	}
}

// A Keychain that does not answer, as on a machine with nothing to spare, is
// not "logged out": Read says so, and a login that worked before still counts.
func TestSilentKeychainIsNotLoggedOut(t *testing.T) {
	starts, mode := fakeSecurity(t)
	dir, home, file := t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "work.login")
	then := time.Now().Add(-time.Hour)
	keychainFile(t, home, then)
	if !HasSaved(dir, home, file) {
		t.Fatal("a working login was not found")
	}
	keychainFile(t, home, then.Add(time.Minute))
	for _, m := range []string{"hang", "killed"} {
		mode(m)
		if _, _, err := Read(dir, home); !errors.Is(err, ErrKeychain) {
			t.Fatalf("%s: %v", m, err)
		}
	}
	mode("hang")
	// One asks, and the others that wait for it take its word.
	before := starts()
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if !HasSaved(dir, home, file) {
				t.Error("a login that worked before counts as logged out")
			}
		})
	}
	wg.Wait()
	if n := starts() - before; n > 2 {
		t.Fatalf("%d security processes for a Keychain that does not answer", n)
	}
	mode("none")
	if _, _, err := Read(dir, home); !errors.Is(err, ErrNone) {
		t.Fatalf("no login: %v", err)
	}
	// One that is killed before it has an answer leaves none to go by.
	l, err := lock.TryFlock(LoginLock(file))
	if err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(200*time.Millisecond, l.Unlock)
	if HasSaved(dir, home, file) {
		t.Fatal("a logged-out account counts as logged in")
	}
}
