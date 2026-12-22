package usage

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jhyunwoo/ccam/internal/lock"
)

// keychainAccount is an account whose login is in the macOS Keychain, stood
// in for by a `security` that prints the file put writes.
func keychainAccount(t *testing.T, e *env, name string) (a Account, put func(login string)) {
	t.Helper()
	bin, item := t.TempDir(), filepath.Join(t.TempDir(), "item")
	if err := os.WriteFile(filepath.Join(bin, "security"), []byte("#!/bin/sh\nexec cat \"$CCAM_TEST_ITEM\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("CCAM_TEST_ITEM", item)
	put = func(login string) {
		if err := os.WriteFile(item, []byte(`{"claudeAiOauth":`+login+`}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	put(`{"accessToken":"stale","refreshToken":"rt-old","expiresAt":1}`)
	return e.account(name, "", 0), put
}

// ccam only reads the Keychain, so Claude Code renews a login there: a probe
// does as it starts. ccam then asks the endpoint itself, whatever the probe
// answered, since Claude Code may answer from an older snapshot. An account
// registered in place is renewed too: Claude Code takes its own locks.
func TestRefreshHasClaudeCodeRenewAKeychainLogin(t *testing.T) {
	for _, imported := range []bool{false, true} {
		e := newEnv(t)
		a, put := keychainAccount(t, e, "x")
		a.Imported = imported
		probes := 0
		e.f.Probe = func(ctx context.Context, _ Account) ([]byte, error) {
			probes++
			if d, _ := ctx.Deadline(); time.Until(d) < 40*time.Second {
				t.Errorf("a renewal gets only %v", time.Until(d))
			}
			put(fmt.Sprintf(`{"accessToken":"ok-new-format.json","refreshToken":"rt-new","expiresAt":%d}`, future))
			return nil, errors.New("no answer")
		}
		if r := e.f.Fetch(context.Background(), a, Options{}); r.Status != StatusExpired || probes != 0 {
			t.Fatalf("without Refresh: %+v, %d probes", r, probes)
		}
		r := e.f.Fetch(context.Background(), a, Options{Refresh: true})
		if r.Status != StatusOK || r.Source != "live" || r.Limits == nil || probes != 1 || e.hits.Load() != 1 {
			t.Fatalf("%+v, %d probes, %d lookups", r, probes, e.hits.Load())
		}
		if e.refresh.Load() != 0 {
			t.Fatal("ccam renewed a Keychain login itself")
		}
	}
}

// A Keychain login Claude Code did not renew leaves the saved usage, with the
// reason; one the server refused needs a new login.
func TestRefreshSaysWhyAKeychainLoginWasNotRenewed(t *testing.T) {
	e := newEnv(t)
	a, put := keychainAccount(t, e, "x")
	e.f.writeCache("x", "live", cached{At: time.Now().Add(-9 * time.Hour), Limits: &Limits{Weekly: Window{Percent: 7, Known: true}}})
	for _, c := range []struct {
		name  string
		probe func(context.Context, Account) ([]byte, error)
		want  string
	}{
		{"no Claude Code", nil, "token not renewed: no way to run Claude Code"},
		{"failed", func(context.Context, Account) ([]byte, error) { return nil, errors.New("exit status 1") }, "token not renewed: running Claude Code: exit status 1"},
		{"not renewed", func(context.Context, Account) ([]byte, error) { return nil, nil }, "token not renewed: still expired after running Claude Code"},
		{"refused", func(context.Context, Account) ([]byte, error) {
			put(`{"accessToken":"","refreshToken":"","expiresAt":0}`)
			return nil, nil
		}, "login expired → `ccam login x`"},
	} {
		e.f.Probe = c.probe
		r := e.f.Fetch(context.Background(), a, Options{Refresh: true})
		if r.Status != StatusExpired || r.Err != c.want || r.Limits == nil || r.Limits.Weekly.Percent != 7 {
			t.Errorf("%s: %+v", c.name, r)
		}
	}
}

// Leaving the dashboard cancels its lookups. Claude Code, asked to end, waits
// only 2 s for a renewal in flight, and one cut off loses the login, so a
// probe that has started gets time to finish; none starts after the cancel.
func TestRefreshLetsClaudeCodeFinishARenewal(t *testing.T) {
	e := newEnv(t)
	a, put := keychainAccount(t, e, "x")
	ctx, cancel := context.WithCancel(context.Background())
	probes := 0
	e.f.Probe = func(ctx context.Context, _ Account) ([]byte, error) {
		probes++
		cancel()
		select {
		case <-ctx.Done():
			t.Error("the renewal was cut off")
		case <-time.After(300 * time.Millisecond):
		}
		return nil, nil
	}
	e.f.Fetch(ctx, a, Options{Refresh: true})
	put(`{"accessToken":"stale","refreshToken":"rt-old","expiresAt":1}`)
	if r := e.f.Fetch(ctx, a, Options{Refresh: true}); r.Status != StatusExpired || probes != 1 {
		t.Fatalf("a cancelled lookup started Claude Code: %d %+v", probes, r)
	}
}

// A renewal that hangs does not hold up the one who left for long: the probe
// is asked to end after renewGrace, with usage_source = "claude" too.
func TestRefreshEndsAHangingRenewal(t *testing.T) {
	orig := renewGrace
	renewGrace = 200 * time.Millisecond
	t.Cleanup(func() { renewGrace = orig })
	for _, source := range []string{"live", "claude"} {
		e := newEnv(t)
		e.f.Source = source
		a, _ := keychainAccount(t, e, "x")
		ctx, cancel := context.WithCancel(context.Background())
		var took time.Duration
		e.f.Probe = func(ctx context.Context, _ Account) ([]byte, error) {
			cancel()
			start := time.Now()
			select {
			case <-ctx.Done():
			case <-time.After(5 * time.Second):
			}
			took = time.Since(start)
			return nil, ctx.Err()
		}
		e.f.Fetch(ctx, a, Options{Refresh: true})
		if took < renewGrace || took > 3*time.Second {
			t.Errorf("%s: the probe was ended after %v", source, took)
		}
		took = 0
		if e.f.Fetch(ctx, a, Options{Refresh: true}); took >= renewGrace {
			t.Errorf("%s: a cancelled lookup started a renewal", source)
		}
	}
}

// One renewal of a Keychain login runs at a time, and holds the lock that
// rename, remove and logout take.
func TestRefreshOfAKeychainLoginTakesTheLock(t *testing.T) {
	e := newEnv(t)
	a, put := keychainAccount(t, e, "x")
	probes := 0
	e.f.Probe = func(context.Context, Account) ([]byte, error) {
		probes++
		if l, err := lock.TryFlock(RefreshLock(a.SessionDir)); !errors.Is(err, lock.ErrBusy) {
			t.Errorf("the lock is free during a renewal (%v)", err)
			l.Unlock()
		}
		put(fmt.Sprintf(`{"accessToken":"ok-new-format.json","refreshToken":"rt-new","expiresAt":%d}`, future))
		return nil, nil
	}
	l, err := lock.TryFlock(RefreshLock(a.SessionDir))
	if err != nil {
		t.Fatal(err)
	}
	r := e.f.Fetch(context.Background(), a, Options{Refresh: true})
	if r.Status != StatusExpired || !strings.Contains(r.Err, "another ccam process") || probes != 0 {
		t.Fatalf("while another holds the lock: %+v, %d probes", r, probes)
	}
	l.Unlock()
	if r := e.f.Fetch(context.Background(), a, Options{Refresh: true}); r.Status != StatusOK || probes != 1 {
		t.Fatalf("%+v, %d probes", r, probes)
	}
}
