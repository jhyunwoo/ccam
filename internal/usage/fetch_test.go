package usage

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jhyunwoo/ccam/internal/lock"
	"github.com/jhyunwoo/ccam/internal/session"
)

type env struct {
	t       *testing.T
	f       *Fetcher
	root    string
	hits    atomic.Int32
	refresh atomic.Int32
}

// newEnv starts a fake usage API. The token decides the behaviour:
// "ok-<fixture>" → 200 with that fixture, "slow" → hangs, "bad" → 401, "boom" → 500.
func newEnv(t *testing.T) *env {
	e := &env{t: t, root: t.TempDir()}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			e.refresh.Add(1)
			var body map[string]string
			json.NewDecoder(r.Body).Decode(&body)
			if body["grant_type"] != "refresh_token" || body["refresh_token"] != "rt-old" {
				w.WriteHeader(400)
				return
			}
			fmt.Fprint(w, `{"access_token":"ok-new-format.json","refresh_token":"rt-new","expires_in":3600}`)
			return
		}
		e.hits.Add(1)
		if r.Header.Get("anthropic-beta") != "oauth-2025-04-20" {
			w.WriteHeader(400)
			return
		}
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		switch {
		case strings.HasPrefix(tok, "ok-"):
			http.ServeFile(w, r, filepath.Join("testdata", strings.TrimPrefix(tok, "ok-")))
		case tok == "slow":
			select {
			case <-r.Context().Done():
			case <-time.After(10 * time.Second):
			}
		case tok == "weird":
			fmt.Fprint(w, `{"brand_new_shape":true}`)
		case tok == "bad":
			w.WriteHeader(401)
		case tok == "limited":
			w.Header().Set("Retry-After", "120")
			w.WriteHeader(429)
		default:
			w.WriteHeader(500)
		}
	}))
	t.Cleanup(srv.Close)
	e.f = NewFetcher(filepath.Join(e.root, "state"))
	e.f.URL = srv.URL + "/usage"
	e.f.TokenURL = srv.URL + "/token"
	return e
}

func (e *env) account(name, token string, expiresAt int64) Account {
	dir := filepath.Join(e.root, name)
	os.MkdirAll(dir, 0o700)
	if token != "" {
		cred := fmt.Sprintf(`{"claudeAiOauth":{"accessToken":%q,"refreshToken":"rt-old","expiresAt":%d},"mcpOAuth":{"x":"keep"}}`, token, expiresAt)
		os.WriteFile(filepath.Join(dir, ".credentials.json"), []byte(cred), 0o600)
	}
	return Account{Name: name, Dir: dir, SessionDir: filepath.Join(e.root, "run", name)}
}

var future = time.Now().Add(time.Hour).UnixMilli()

func TestFetchAllParallelWithOneHungAccount(t *testing.T) {
	e := newEnv(t)
	accts := []Account{
		e.account("a", "ok-new-format.json", future),
		e.account("b", "ok-old-format.json", future),
		e.account("c", "slow", future),
		e.account("d", "ok-scoped-only.json", future),
		e.account("e", "ok-new-format.json", future),
	}
	var arrived []string
	start := time.Now()
	reports := e.f.FetchAll(context.Background(), accts, Options{}, func(i int, r Report) {
		arrived = append(arrived, r.Name)
	})
	took := time.Since(start)
	if took > accountTimeout+500*time.Millisecond {
		t.Fatalf("took %v", took)
	}
	if arrived[len(arrived)-1] != "c" {
		t.Fatalf("hung account should arrive last: %v", arrived)
	}
	for _, r := range reports {
		if r.Name == "c" {
			if r.Status != StatusError || r.Limits != nil {
				t.Fatalf("hung: %+v", r)
			}
			continue
		}
		if r.Status != StatusOK || r.Limits == nil || r.Source != "live" {
			t.Fatalf("%s: %+v", r.Name, r)
		}
	}
	if reports[1].Limits.FiveHour.Percent != 100 {
		t.Fatal("order must follow input")
	}
}

func TestFetchUsesFreshCacheThenFallsBack(t *testing.T) {
	e := newEnv(t)
	// Before the fixture's 5-hour reset (2026-10-18T18:10Z).
	base := time.Date(2026, 10, 18, 17, 0, 0, 0, time.UTC)
	e.f.Now = func() time.Time { return base }
	a := e.account("a", "ok-new-format.json", future)
	ctx := context.Background()
	e.f.Fetch(ctx, a, Options{})
	e.f.Fetch(ctx, a, Options{})
	if e.hits.Load() != 1 {
		t.Fatalf("second call within 60s should hit the cache, hits=%d", e.hits.Load())
	}
	e.f.Fetch(ctx, a, Options{NoCache: true})
	if e.hits.Load() != 2 {
		t.Fatal("--no-cache must query")
	}
	// Server now fails: old values come back marked as cache.
	e.f.Now = func() time.Time { return base.Add(10 * time.Minute) }
	a = e.account("a", "boom", future)
	r := e.f.Fetch(ctx, a, Options{})
	if r.Status != StatusError || r.Source != "cache" || r.Limits == nil || r.Limits.FiveHour.Percent != 72 {
		t.Fatalf("fallback: %+v", r)
	}
	// Once the 5-hour window has reset, the saved 72% no longer applies;
	// the weekly window (resets 10-22) still does.
	e.f.Now = func() time.Time { return base.Add(2 * time.Hour) }
	r = e.f.Fetch(ctx, a, Options{})
	if l := r.Limits; l == nil || !l.FiveHour.Known || l.FiveHour.Percent != 0 || !l.FiveHour.ResetsAt.IsZero() || l.Weekly.Percent != 41 {
		t.Fatalf("lapsed window: %+v", l)
	}
}

func TestFetchStatusLineCacheAndSourceCache(t *testing.T) {
	e := newEnv(t)
	a := e.account("a", "boom", future)
	SaveStatusLine(e.f.StateDir, "a", Limits{FiveHour: Window{Percent: 23, Known: true}}, time.Now())
	r := e.f.Fetch(context.Background(), a, Options{})
	if r.Source != "statusline" || r.Limits.FiveHour.Percent != 23 {
		t.Fatalf("%+v", r)
	}
	hits := e.hits.Load()
	r = e.f.Fetch(context.Background(), a, Options{Source: "cache"})
	if e.hits.Load() != hits || r.Status != StatusOK || r.Source != "statusline" {
		t.Fatalf("--source cache must not query: %+v", r)
	}
	r = e.f.Fetch(context.Background(), e.account("z", "boom", future), Options{Source: "cache"})
	if r.Status != StatusError {
		t.Fatalf("no cache: %+v", r)
	}
}

func TestFetchExpiredLoggedOutAndAPI(t *testing.T) {
	e := newEnv(t)
	past := time.Now().Add(-time.Hour).UnixMilli()
	r := e.f.Fetch(context.Background(), e.account("x", "ok-new-format.json", past), Options{})
	if r.Status != StatusExpired || e.hits.Load() != 0 {
		t.Fatalf("expired must not query: %+v", r)
	}
	if r := e.f.Fetch(context.Background(), e.account("bad", "bad", future), Options{}); r.Status != StatusExpired {
		t.Fatalf("401: %+v", r)
	}
	if r := e.f.Fetch(context.Background(), e.account("none", "", 0), Options{}); r.Status != StatusLoggedOut {
		t.Fatalf("no creds: %+v", r)
	}
	api := e.account("api", "", 0)
	os.WriteFile(filepath.Join(api.Dir, ".claude.json"), []byte(`{"primaryApiKey":"sk-x"}`), 0o600)
	if r := e.f.Fetch(context.Background(), api, Options{}); r.Status != StatusAPI {
		t.Fatalf("api: %+v", r)
	}
}

// A setup-token account is never looked up: its usage is what the status
// line saved and the limits Claude Code reported, else unknown.
func TestFetchSetupTokenAccount(t *testing.T) {
	e := newEnv(t)
	e.f.Source = "claude"
	e.f.Probe = func(context.Context, Account) ([]byte, error) { t.Error("Claude Code was started"); return nil, nil }
	a := Account{Name: "tok", Slot: 3, Token: true}
	fetch := func() Report { return e.f.Fetch(context.Background(), a, Options{NoCache: true, Refresh: true}) }
	r := fetch()
	if r.Status != StatusUnknown || r.Limits != nil || r.Slot != 3 {
		t.Fatalf("nothing saved: %+v", r)
	}
	if out := strings.Join(Table([]*Report{&r}, RenderOptions{Now: time.Now()}), "\n"); !strings.Contains(out, "not known yet") || strings.Contains(out, "failed") {
		t.Fatalf("table:\n%s", out)
	}
	if (Policy{}).Choose([]*Report{&r}, time.Now()) != nil {
		t.Fatal("an account of unknown usage was chosen")
	}

	now := time.Now()
	reset := now.Add(2 * time.Hour).Truncate(time.Second)
	if err := SaveStatusLine(e.f.StateDir, "tok", Limits{FiveHour: Window{Percent: 40, ResetsAt: reset, Known: true}}, now.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	r = fetch()
	if r.Status != StatusOK || r.Source != "statusline" || r.Limits == nil || r.Limits.FiveHour.Percent != 40 || r.Limits.Weekly.Known {
		t.Fatalf("status line: %+v %+v", r, r.Limits)
	}
	if best := (Policy{}).Choose([]*Report{&r}, now); best == nil || best.Name != "tok" {
		t.Fatalf("known usage with room was not chosen: %+v", best)
	}

	// The limit Claude Code reported stands over the status line's value.
	week := now.Add(48 * time.Hour).Truncate(time.Second)
	if err := SaveLimit(e.f.StateDir, "tok", "seven_day", week, now); err != nil {
		t.Fatal(err)
	}
	r = fetch()
	if r.Status != StatusOK || r.Limits.Weekly.Percent != 100 || !r.Limits.Weekly.ResetsAt.Equal(week) || r.Limits.FiveHour.Percent != 40 {
		t.Fatalf("limit over the status line: %+v %+v", r, r.Limits)
	}
	// The record alone is known usage too.
	os.Remove(filepath.Join(e.f.StateDir, "tok.statusline.json"))
	r = fetch()
	if r.Status != StatusOK || r.Source != "limit" || r.Limits == nil || r.Limits.Weekly.Percent != 100 || r.Limits.FiveHour.Known {
		t.Fatalf("limit alone: %+v %+v", r, r.Limits)
	}
	if e.hits.Load() != 0 || e.refresh.Load() != 0 {
		t.Fatalf("the endpoint was asked: %d lookups, %d renewals", e.hits.Load(), e.refresh.Load())
	}
}

// An expired access token is renewed when the account starts: nothing to
// do. A login whose refresh token expired, or that Claude Code cleared,
// needs `ccam login`. The two read apart in the table and the JSON error.
func TestExpiredTokenIsNotAnExpiredLogin(t *testing.T) {
	e := newEnv(t)
	past := time.Now().Add(-time.Hour).UnixMilli()
	r := e.f.Fetch(context.Background(), e.account("x", "ok-new-format.json", past), Options{})
	out := strings.Join(Table([]*Report{&r}, RenderOptions{Now: time.Now()}), "\n")
	if r.Status != StatusExpired || !strings.Contains(r.Err, "access token expired; `ccam x` renews it when it starts") || strings.Contains(out, "login expired") || !strings.Contains(out, "access token expired") {
		t.Fatalf("token: %+v\n%s", r, out)
	}
	for _, login := range []string{
		fmt.Sprintf(`{"claudeAiOauth":{"accessToken":"ok-new-format.json","refreshToken":"rt-old","expiresAt":%d,"refreshTokenExpiresAt":%d}}`, past, past),
		`{"claudeAiOauth":{"accessToken":"","refreshToken":"","expiresAt":0}}`,
	} {
		a := e.account("y", "", 0)
		os.WriteFile(filepath.Join(a.Dir, ".credentials.json"), []byte(login), 0o600)
		for _, opt := range []Options{{}, {Refresh: true}, {Source: "cache"}} {
			r := e.f.Fetch(context.Background(), a, opt)
			if r.Status != StatusExpired || r.Err != "login expired → `ccam login y`" || e.refresh.Load() != 0 {
				t.Fatalf("%s %+v: %+v", login, opt, r)
			}
		}
	}
	if e.hits.Load() != 0 {
		t.Fatalf("%d lookups", e.hits.Load())
	}
}

// The refresh lock is also held by a rename, remove or logout of the
// account: a refresh that finds it busy says so without naming a refresh.
func TestRefreshLockHeldSaysWhatItMayBe(t *testing.T) {
	e := newEnv(t)
	a := e.account("x", "stale", time.Now().Add(-time.Hour).UnixMilli())
	os.MkdirAll(filepath.Dir(a.SessionDir), 0o700)
	l, err := lock.TryFlock(RefreshLock(a.SessionDir))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Unlock()
	r := e.f.Fetch(context.Background(), a, Options{Refresh: true})
	if r.Status != StatusExpired || e.refresh.Load() != 0 || r.Err != "token not renewed: another ccam process is using this login right now (a refresh, rename, remove or logout)" {
		t.Fatalf("%+v", r)
	}
}

func TestRefreshOnlyWhenNotRunning(t *testing.T) {
	e := newEnv(t)
	past := time.Now().Add(-time.Hour).UnixMilli()
	a := e.account("x", "stale", past)

	// This test process stands in for a running claude.
	if err := session.Register(a.SessionDir); err != nil {
		t.Fatal(err)
	}
	r := e.f.Fetch(context.Background(), a, Options{Refresh: true})
	if r.Status != StatusExpired || e.refresh.Load() != 0 || !strings.Contains(r.Err, "running") {
		t.Fatalf("refresh while running: %+v", r)
	}
	// The login works: Claude Code renews the token itself.
	if out := strings.Join(Table([]*Report{&r}, RenderOptions{Now: time.Now()}), "\n"); strings.Contains(out, "login expired") || !strings.Contains(out, "token not renewed: a session is running") {
		t.Fatalf("table: %s", out)
	}
	os.RemoveAll(a.SessionDir)

	r = e.f.Fetch(context.Background(), a, Options{Refresh: true})
	if r.Status != StatusOK || e.refresh.Load() != 1 {
		t.Fatalf("refresh: %+v", r)
	}
	data, _ := os.ReadFile(filepath.Join(a.Dir, ".credentials.json"))
	var doc struct {
		OAuth struct {
			AccessToken, RefreshToken string
			ExpiresAt                 int64
		} `json:"claudeAiOauth"`
		MCP map[string]string `json:"mcpOAuth"`
	}
	json.Unmarshal(data, &doc)
	if doc.OAuth.AccessToken != "ok-new-format.json" || doc.OAuth.RefreshToken != "rt-new" || doc.OAuth.ExpiresAt < future-60000 || doc.MCP["x"] != "keep" {
		t.Fatalf("credentials after refresh: %s", data)
	}
	if info, _ := os.Stat(filepath.Join(a.Dir, ".credentials.json")); runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatal("perm")
	}
}

// Claude Code running on the folder without ccam (plain claude, or the
// daemon behind background sessions, which renews the login itself) holds
// the same refresh token: ccam does not rotate it under it.
func TestRefreshNotUnderClaudeCodeStartedElsewhere(t *testing.T) {
	if _, ok := session.StartTime(os.Getpid()); !ok {
		t.Skip("no process start times on this platform")
	}
	e := newEnv(t)
	a := e.account("x", "stale", time.Now().Add(-time.Hour).UnixMilli())
	daemon := filepath.Join(a.Dir, "daemon.lock") // as Claude Code's daemon writes it; this process stands in
	os.WriteFile(daemon, fmt.Appendf(nil, `{"pid":%d,"version":"2.1.308","origin":"transient","startedAt":%d}`, os.Getpid(), time.Now().UnixMilli()), 0o600)
	r := e.f.Fetch(context.Background(), a, Options{Refresh: true})
	if r.Status != StatusExpired || e.refresh.Load() != 0 || !strings.Contains(r.Err, "running") {
		t.Fatalf("refresh under the daemon: %+v", r)
	}
	os.Remove(daemon)
	if r := e.f.Fetch(context.Background(), a, Options{Refresh: true}); r.Status != StatusOK || e.refresh.Load() != 1 {
		t.Fatalf("refresh once it ended: %+v", r)
	}
}

func TestRateLimitedLookupWaitsBeforeAskingAgain(t *testing.T) {
	e := newEnv(t)
	base := time.Now() // the token in e.account expires an hour from now
	e.f.Now = func() time.Time { return base }
	a := e.account("a", "limited", future)
	r := e.f.Fetch(context.Background(), a, Options{NoCache: true})
	if r.Status != StatusError || !strings.Contains(r.Err, "rate limited") || e.hits.Load() != 1 {
		t.Fatalf("first: %+v hits=%d", r, e.hits.Load())
	}
	// Within Retry-After, even --no-cache does not ask again.
	e.f.Now = func() time.Time { return base.Add(time.Minute) }
	r = e.f.Fetch(context.Background(), a, Options{NoCache: true})
	if e.hits.Load() != 1 || !strings.Contains(r.Err, "rate limited") {
		t.Fatalf("during the pause: %+v hits=%d", r, e.hits.Load())
	}
	e.f.Now = func() time.Time { return base.Add(3 * time.Minute) }
	e.f.Fetch(context.Background(), a, Options{NoCache: true})
	if e.hits.Load() != 2 {
		t.Fatalf("after the pause: hits=%d", e.hits.Load())
	}
}

func TestRetryAfter(t *testing.T) {
	at := time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
	for in, want := range map[string]time.Duration{
		"":                              defaultPause,
		"30":                            30 * time.Second,
		"Tue, 20 Oct 2026 12:10:00 GMT": 10 * time.Minute,
		"soon":                          defaultPause,
		"999999":                        maxPause,
	} {
		if got := retryAfter(in, at); got != want {
			t.Errorf("%q: %v", in, got)
		}
	}
}

func TestFormatChangeIsFlagged(t *testing.T) {
	e := newEnv(t)
	r := e.f.Fetch(context.Background(), e.account("w", "weird", future), Options{})
	if !r.FormatChanged || r.Status != StatusError {
		t.Fatalf("%+v", r)
	}
	if r := e.f.Fetch(context.Background(), e.account("b", "boom", future), Options{}); r.FormatChanged {
		t.Fatal("HTTP 500 is not a format change")
	}
}

func TestRefreshRateLimitedSaysWait(t *testing.T) {
	e := newEnv(t)
	limited := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	t.Cleanup(limited.Close)
	e.f.TokenURL = limited.URL
	a := e.account("x", "stale", time.Now().Add(-time.Hour).UnixMilli())
	r := e.f.Fetch(context.Background(), a, Options{Refresh: true})
	if r.Status != StatusExpired || !strings.Contains(r.Err, "try again later") || strings.Contains(r.Err, "ccam login") {
		t.Fatalf("%+v", r)
	}
	data, _ := os.ReadFile(filepath.Join(a.Dir, ".credentials.json"))
	if !strings.Contains(string(data), `"rt-old"`) {
		t.Fatalf("credentials must be untouched: %s", data)
	}
}

func TestTokenURLIsClaudeCodes(t *testing.T) {
	// Claude Code 2.1.304 refreshes at this address (TOKEN_URL in its bundle).
	if TokenURL != "https://platform.claude.com/v1/oauth/token" {
		t.Fatal(TokenURL)
	}
}

func TestRefreshRefusedForImportedProfile(t *testing.T) {
	e := newEnv(t)
	a := e.account("x", "stale", time.Now().Add(-time.Hour).UnixMilli())
	a.Imported = true
	r := e.f.Fetch(context.Background(), a, Options{Refresh: true})
	if r.Status != StatusExpired || e.refresh.Load() != 0 || !strings.Contains(r.Err, "claude") {
		t.Fatalf("%+v", r)
	}
}

// usage_source in the config picks live or claude; "cache" there is not a
// choice and asks the endpoint, as doctor says.
func TestConfigSourceCacheIsLive(t *testing.T) {
	e := newEnv(t)
	e.f.Source = "cache"
	r := e.f.Fetch(context.Background(), e.account("a", "ok-new-format.json", future), Options{NoCache: true})
	if e.hits.Load() != 1 || r.Source != "live" {
		t.Fatalf("%d hits: %+v", e.hits.Load(), r)
	}
}

// Only an answer the parser does not know is a format change, not a probe
// that failed for another reason.
func TestProbeFailureIsNotAFormatChange(t *testing.T) {
	e := newEnv(t)
	e.f.Source = "claude"
	answer := []byte(`{"type":"control_response","response":{"subtype":"error","request_id":"ccam","error":"Unknown subtype"}}`)
	e.f.Probe = func(context.Context, Account) ([]byte, error) { return answer, nil }
	if r := e.f.Fetch(context.Background(), e.account("a", "ok-new-format.json", future), Options{}); r.FormatChanged || r.Status != StatusError {
		t.Fatalf("%+v", r)
	}
	answer = []byte("Error: something else\n")
	if r := e.f.Fetch(context.Background(), e.account("b", "ok-new-format.json", future), Options{}); !r.FormatChanged {
		t.Fatalf("no answer at all: %+v", r)
	}
}

// Numbers saved within the last 60 seconds stand in for a lookup, judged as
// of now: a window that has reset since is at 0%. A cache dated after now
// (the clock was set back) is not fresh.
func TestFreshCacheIsJudgedNow(t *testing.T) {
	ctx := context.Background()
	at := time.Date(2026, 10, 22, 9, 0, 0, 0, time.UTC)
	saved := &Limits{FiveHour: window(100, at.Add(10*time.Second)), Weekly: window(41, at.Add(48*time.Hour))}
	lapsed := func(t *testing.T, r Report, source string) {
		t.Helper()
		if l := r.Limits; r.Source != source || l == nil || !l.FiveHour.Known || l.FiveHour.Percent != 0 || !l.FiveHour.ResetsAt.IsZero() || l.Weekly.Percent != 41 {
			t.Fatalf("%+v", r)
		}
	}
	e := newEnv(t)
	e.f.Now = func() time.Time { return at.Add(40 * time.Second) }
	e.f.writeCache("a", "live", cached{At: at, Limits: saved})
	lapsed(t, e.f.Fetch(ctx, e.account("a", "ok-new-format.json", future), Options{}), "live")
	if e.hits.Load() != 0 {
		t.Fatal("the cache was not used")
	}
	probes := 0
	e.f.Probe = func(context.Context, Account) ([]byte, error) { probes++; return nil, nil }
	e.f.writeCache("c", "claude", cached{At: at, Limits: saved})
	lapsed(t, e.f.Fetch(ctx, e.account("c", "ok-new-format.json", future), Options{Source: "claude"}), "claude")
	if probes != 0 {
		t.Fatal("the claude cache was not used")
	}

	now := time.Now()
	e.f.Now = func() time.Time { return now }
	for src, opt := range map[string]Options{"live": {}, "claude": {Source: "claude"}} {
		e.f.writeCache("ahead-"+src, src, cached{At: now.Add(2 * time.Hour), Limits: &Limits{FiveHour: window(5, now.Add(3*time.Hour))}})
		hits, before := e.hits.Load(), probes
		e.f.Fetch(ctx, e.account("ahead-"+src, "ok-new-format.json", future), opt)
		if e.hits.Load() == hits && probes == before {
			t.Errorf("%s: a cache dated ahead of the clock counted as fresh", src)
		}
	}
}

// The status line has no model windows and leaves out a window that is
// not running, so a newer status line only updates the 5-hour and weekly
// windows it knows over the saved lookup.
func TestStatusLineAddsToTheSavedLookup(t *testing.T) {
	ctx := context.Background()
	now := time.Now().Truncate(time.Second)
	fable := Scoped{Name: "Fable", Window: window(100, now.Add(48*time.Hour))}
	lookup := &Limits{FiveHour: window(5, now.Add(time.Hour)), Weekly: window(40, now.Add(72*time.Hour)), Scoped: []Scoped{fable}}
	for name, tc := range map[string]struct {
		token string
		exp   int64
		opt   Options
	}{
		"rate limited":  {"limited", future, Options{}},
		"expired token": {"ok-new-format.json", now.Add(-time.Hour).UnixMilli(), Options{}},
		"saved only":    {"boom", future, Options{Source: "cache"}},
	} {
		e := newEnv(t)
		e.f.Now = func() time.Time { return now }
		a := e.account("a", tc.token, tc.exp)
		e.f.writeCache("a", "live", cached{At: now.Add(-5 * time.Minute), Limits: lookup})
		SaveStatusLine(e.f.StateDir, "a", Limits{FiveHour: window(22, now.Add(time.Hour)), Weekly: window(41, now.Add(72*time.Hour))}, now.Add(-time.Minute))
		r := e.f.Fetch(ctx, a, tc.opt)
		if l := r.Limits; r.Source != "statusline" || l.FiveHour.Percent != 22 || l.Weekly.Percent != 41 || len(l.Scoped) != 1 || l.Scoped[0].Window.Percent != 100 {
			t.Fatalf("%s: %+v %+v", name, r, r.Limits)
		}
		if (Policy{Model: "fable"}).Choose([]*Report{&r}, now) != nil || (Policy{}).Choose([]*Report{&r}, now) == nil {
			t.Fatalf("%s: the Fable week is full, the rest is not", name)
		}
		// Without its 5-hour window, the lookup's stands.
		SaveStatusLine(e.f.StateDir, "a", Limits{Weekly: window(41, now.Add(72*time.Hour))}, now)
		r = e.f.Fetch(ctx, a, tc.opt)
		if l := r.Limits; !l.FiveHour.Known || l.FiveHour.Percent != 5 || (Policy{}).Choose([]*Report{&r}, now) == nil {
			t.Fatalf("%s: %+v", name, r.Limits)
		}
		// An older status line changes nothing.
		SaveStatusLine(e.f.StateDir, "a", Limits{FiveHour: window(90, now.Add(time.Hour))}, now.Add(-time.Hour))
		if r = e.f.Fetch(ctx, a, tc.opt); r.Source != "cache" || r.Limits.FiveHour.Percent != 5 {
			t.Fatalf("%s: older status line: %+v %+v", name, r, r.Limits)
		}
	}
}

// Saved is the newer of ccam's and Claude Code's saved lookups with the
// limit record on top; it never reads the status line's values.
func TestSaved(t *testing.T) {
	now := time.Now()
	reset := now.Add(48 * time.Hour)
	fable := func(p float64) *Limits {
		return &Limits{FiveHour: window(10, now.Add(time.Hour)), Scoped: []Scoped{{Name: "Fable", Window: window(p, reset)}}}
	}
	dir := t.TempDir()
	f := &Fetcher{StateDir: dir, Now: func() time.Time { return now }}
	f.writeCache("work", "live", cached{At: now.Add(-2 * time.Hour), Limits: fable(30)})
	f.writeCache("work", "claude", cached{At: now.Add(-30 * time.Minute), Limits: fable(40)})
	f.writeCache("work", "statusline", cached{At: now, Limits: &Limits{FiveHour: window(99, now.Add(time.Hour))}})
	r := Saved(dir, "work", now)
	if r.Limits == nil || len(r.Limits.Scoped) != 1 || r.Limits.Scoped[0].Window.Percent != 40 || !r.At.Equal(now.Add(-30*time.Minute)) {
		t.Fatalf("the newer lookup: %+v %+v", r, r.Limits)
	}
	if r.Limits.FiveHour.Percent != 10 {
		t.Fatalf("the status line's 5h leaked in: %+v", r.Limits.FiveHour)
	}
	if err := SaveLimit(dir, "work", "seven_day_overage_included", now.Add(24*time.Hour), now.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	r = Saved(dir, "work", now)
	if w := r.Limits.Scoped[0].Window; w.Percent != 100 || !w.ResetsAt.Equal(now.Add(24*time.Hour)) || !slices.Equal(r.LimitedWindows, []string{"Fable"}) {
		t.Fatalf("the limit record: %+v %v", r.Limits.Scoped, r.LimitedWindows)
	}
	if r := Saved(t.TempDir(), "work", now); r.Limits != nil {
		t.Fatalf("nothing saved: %+v", r.Limits)
	}
}
