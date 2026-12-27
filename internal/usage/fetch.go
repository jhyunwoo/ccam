package usage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jhyunwoo/ccam/internal/creds"
	"github.com/jhyunwoo/ccam/internal/fsutil"
	"github.com/jhyunwoo/ccam/internal/profile"
)

// Endpoint is the undocumented usage API (docs/claude-layout.md).
const Endpoint = "https://api.anthropic.com/api/oauth/usage"

const (
	CacheTTL       = 60 * time.Second
	connectTimeout = 2 * time.Second
	accountTimeout = 3 * time.Second
)

// LookupTimeout bounds one account's live lookup.
const LookupTimeout = accountTimeout

type Status string

const (
	StatusOK        Status = "ok"
	StatusExpired   Status = "expired"    // token expired; values may come from cache
	StatusLoggedOut Status = "logged_out" // no credentials
	StatusAPI       Status = "api"        // API key account, no subscription limits
	StatusError     Status = "error"      // request failed; values may come from cache
	StatusPending   Status = "pending"    // not answered yet (live view only)
	StatusUnknown   Status = "unknown"    // a setup-token account nothing is saved of
)

// Account is one profile to query.
type Account struct {
	Name       string
	Slot       int
	Dir        string // CLAUDE_CONFIG_DIR
	SessionDir string // markers of running sessions started by ccam
	Imported   bool   // registered in place; plain `claude` may use it without ccam's lock
	API        bool   // an API key account (ccam add --api): no subscription limits
	// Token is a setup-token account (ccam add --token-from): a subscription
	// with limits, whose token the usage endpoint does not answer. Its usage
	// is what the status line and Claude Code's limit rows said.
	Token    bool
	Priority int // the account's priority when use_priority is on (0: none)
	// MaxUsage and SkipAuto are the account's max_usage and auto = false.
	MaxUsage float64
	SkipAuto bool
}

// Report is one account's result.
type Report struct {
	Name   string    `json:"name"`
	Slot   int       `json:"slot"`
	Status Status    `json:"status"`
	Limits *Limits   `json:"limits,omitempty"`
	Source string    `json:"source,omitempty"` // live | claude | cache | statusline | limit | import
	At     time.Time `json:"at,omitzero"`      // when the values were measured
	Err    string    `json:"error,omitempty"`
	// Limited is when Claude Code reported the usage limit that set the
	// windows LimitedWindows names ("5-hour", "Weekly", a model) to 100%
	// until their reset, over what the source said; zero when none.
	Limited        time.Time `json:"limited,omitzero"`
	LimitedWindows []string  `json:"limited_windows,omitempty"`
	// FormatChanged means the endpoint answered but the parser did not
	// understand it; doctor reports this.
	FormatChanged bool `json:"format_changed,omitempty"`
	// Sessions is how many ccam sessions of the account run now; the
	// caller fills it in for the balance strategy.
	Sessions int `json:"sessions,omitempty"`
	// Priority is the account's priority when use_priority is on: a lower
	// number is chosen first (Policy.Choose); 0 is none, after the others.
	Priority int `json:"priority,omitempty"`
	// MaxUsage is the account's own line in automatic choices (max_usage),
	// 0 for none; SkipAuto leaves it out of them (auto = false).
	MaxUsage float64 `json:"max_usage,omitempty"`
	SkipAuto bool    `json:"skip_auto,omitempty"`
	// HoldsReset means the account holds an unused limit reset, as Claude
	// Code last saw it (profile.HoldsReset); the dashboard fills it in.
	HoldsReset bool `json:"holds_reset,omitempty"`
	// Email and OrgUUID are who the account is logged in as and AgeSeconds
	// how old the values are; `ccam usage --json` fills them in, so that
	// another computer can take the values over (ccam usage import).
	Email      string   `json:"email,omitempty"`
	OrgUUID    string   `json:"org_uuid,omitempty"`
	AgeSeconds *float64 `json:"age_seconds,omitempty"`
	// UsableAt is when an account at a limit can be used again
	// (Policy.UsableAt); `ccam usage --json` fills it in.
	UsableAt time.Time `json:"usable_at,omitzero"`
	// Held is until when ccam does not look the account up, as `ccam usage
	// import --hold` asked.
	Held time.Time `json:"held_until,omitzero"`
	// lookup is the newest lookup of the usage endpoint (live or claude)
	// the values come from, without a status line's on top (no Limits when
	// none); withLimit reads it, and Fetch drops it.
	lookup cached
	// under is when the values under a newer status line's were measured.
	under time.Time
}

// Oldest is when the oldest of r's values were measured: At, or for a status
// line laid over older values, the time of those.
func (r *Report) Oldest() time.Time {
	if r.under.IsZero() {
		return r.At
	}
	return r.under
}

type Options struct {
	NoCache bool
	// Source is "live" (ccam asks the usage endpoint), "claude" (Claude Code
	// does, see ProbeRequest), "cache" (saved values only), or "" for the
	// Fetcher's Source.
	Source  string
	Refresh bool // refresh expired tokens (one in a file only when the profile is not running)
}

// Fetcher queries accounts in parallel over one shared HTTP client.
type Fetcher struct {
	Client *http.Client
	// TokenClient sends token renewals: Client without its 3 s wait for an
	// answer, which refreshTimeout bounds instead (nil: Client).
	TokenClient *http.Client
	URL         string
	TokenURL    string
	StateDir    string // ~/.local/state/ccam/usage
	Home        string // names the macOS Keychain item of an imported ~/.claude
	Now         func() time.Time
	// Source is what Options.Source "" means (config usage_source).
	Source string
	// Probe runs Claude Code in the account's folder with ProbeRequest on
	// its standard input and returns its output.
	Probe func(ctx context.Context, a Account) ([]byte, error)
}

func NewFetcher(stateDir string) *Fetcher {
	tr := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: connectTimeout}).DialContext,
		TLSHandshakeTimeout:   connectTimeout,
		ResponseHeaderTimeout: accountTimeout,
		ForceAttemptHTTP2:     true,
		MaxIdleConnsPerHost:   8,
	}
	// Neither endpoint redirects; following one would resend the token (or
	// the refresh token in a POST body) elsewhere.
	noRedirect := func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	token := tr.Clone()
	token.ResponseHeaderTimeout = 0
	return &Fetcher{
		Client:      &http.Client{Transport: tr, CheckRedirect: noRedirect},
		TokenClient: &http.Client{Transport: token, CheckRedirect: noRedirect},
		URL:         Endpoint,
		TokenURL:    TokenURL,
		StateDir:    stateDir,
		Now:         time.Now,
	}
}

// FetchAll queries every account at once and calls onResult as each one
// finishes (from multiple goroutines, serialized). It returns all reports
// in input order.
func (f *Fetcher) FetchAll(ctx context.Context, accts []Account, opt Options, onResult func(int, Report)) []Report {
	out := make([]Report, len(accts))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i, a := range accts {
		wg.Go(func() {
			r := f.Fetch(ctx, a, opt)
			mu.Lock()
			out[i] = r
			if onResult != nil {
				onResult(i, r)
			}
			mu.Unlock()
		})
	}
	wg.Wait()
	return out
}

// Fetch queries one account, falling back to cached values on failure. A
// window Claude Code has reported full (SaveLimit) counts as full until its
// reset, whatever the values say.
func (f *Fetcher) Fetch(ctx context.Context, a Account, opt Options) Report {
	r := f.withLimit(a, f.fetch(ctx, a, opt))
	r.lookup = cached{}
	r.MaxUsage, r.SkipAuto = a.MaxUsage, a.SkipAuto
	return r
}

func (f *Fetcher) fetch(ctx context.Context, a Account, opt Options) Report {
	r := Report{Name: a.Name, Slot: a.Slot, Priority: a.Priority}
	if a.API {
		r.Status = StatusAPI
		return r
	}
	if until, ok := f.held(a.Name); ok && opt.Source != "cache" {
		// Another computer looks this account up and hands its usage over.
		if h := f.fallback(a, r, StatusOK, ""); h.Limits != nil {
			h.Held = until
			return h
		}
	}
	if a.Token {
		// Nothing is asked: neither ccam nor Claude Code can look it up.
		if c, ok := f.readCache(a.Name, "statusline"); ok {
			r.Status, r.Limits, r.Source, r.At = StatusOK, c.Limits, "statusline", c.At
			return r
		}
		r.Status = StatusUnknown
		return r
	}
	if opt.Source == "" && f.Source == "claude" {
		opt.Source = f.Source // the config picks live or claude; cache is asked for per call
	}
	if opt.Source == "claude" {
		return f.fetchClaude(ctx, a, opt)
	}
	if opt.Source == "cache" {
		r = f.fallback(a, r, StatusOK, "")
		if r.Limits == nil {
			// Nothing saved: say why when the account has no working login.
			switch _, _, err := readCredentials(a.Dir, f.Home, f.Now()); {
			case errors.Is(err, errLoginExpired):
				r.Status, r.Err = StatusExpired, loginExpired(a.Name)
			case errors.Is(err, errNoOAuth):
				r.Err = ""
				r.Status = StatusLoggedOut
				if creds.APIKey(a.Dir) {
					r.Status = StatusAPI
				}
			}
		}
		return r
	}
	began := f.Now()
	if !opt.NoCache {
		if c, ok := f.readCache(a.Name, "live"); ok && fresh(c.At, f.Now()) {
			r.Status, r.Limits, r.Source, r.At, r.lookup = StatusOK, c.Limits, "live", c.At, c
			return r
		}
	}
	if opt.Refresh {
		// It may renew the login first, which takes long and has a lock of
		// its own (creds.RefreshLock); nobody else is to wait for that.
		return f.lookUp(ctx, a, r, opt)
	}
	return f.oneLookup(ctx, a, r, "live", opt, began, func() Report { return f.lookUp(ctx, a, r, opt) })
}

// lookUp asks the usage endpoint about a.
func (f *Fetcher) lookUp(ctx context.Context, a Account, r Report, opt Options) Report {
	cred, src, err := readCredentials(a.Dir, f.Home, f.Now())
	switch {
	case errors.Is(err, errLoginExpired):
		return f.fallback(a, r, StatusExpired, loginExpired(a.Name))
	case errors.Is(err, errNoOAuth):
		if creds.APIKey(a.Dir) {
			r.Status = StatusAPI
			return r
		}
		r.Status = StatusLoggedOut
		return r
	case errors.Is(err, creds.ErrCredentialManager):
		return f.fallback(a, r, StatusError, err.Error()+`; usage_source = "claude" asks Claude Code instead`)
	case err != nil:
		return f.fallback(a, r, StatusError, err.Error())
	}
	if cred.expired(f.Now()) {
		if !opt.Refresh {
			return f.fallback(a, r, StatusExpired, fmt.Sprintf("access token expired; `ccam %s` renews it when it starts", a.Name))
		}
		renew := f.refresh
		if src == creds.Keychain {
			renew = f.refreshByClaude
		}
		// Not bounded by the lookup's 3 s: a renewal may take as long as
		// Claude Code lets its own (refreshTimeout).
		if cred, err = renew(ctx, a); err != nil {
			// Most refusals leave a working login (Claude Code renews it);
			// a renewal ccam lost says so itself.
			why := err.Error()
			switch {
			case errors.Is(err, errLoginExpired):
				why = loginExpired(a.Name)
			case !errors.Is(err, errLoginLost):
				why = "token not renewed: " + why
			}
			return f.fallback(a, r, StatusExpired, why)
		}
	}
	if until, ok := f.paused(a.Name); ok {
		return f.fallback(a, r, StatusError, pausedMsg(until))
	}
	ctx, cancel := context.WithTimeout(ctx, accountTimeout)
	defer cancel()
	limits, status, err := f.live(ctx, cred.AccessToken)
	var limited rateLimited
	if errors.As(err, &limited) {
		until := f.Now().Add(retryAfter(limited.retryAfter, f.Now()))
		_ = fsutil.WriteFast(f.pausePath(a.Name), []byte(until.UTC().Format(time.RFC3339)))
		return f.fallback(a, r, StatusError, pausedMsg(until))
	}
	if err != nil {
		r.FormatChanged = errors.Is(err, errFormat)
		return f.fallback(a, r, status, err.Error())
	}
	r.Status, r.Limits, r.Source, r.At = StatusOK, &limits, "live", f.Now()
	r.lookup = cached{At: r.At, Limits: &limits}
	f.writeCache(a.Name, "live", r.lookup)
	return r
}

func (f *Fetcher) live(ctx context.Context, token string) (Limits, Status, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL, nil)
	if err != nil {
		return Limits{}, StatusError, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("anthropic-beta", "oauth-2025-04-20")
	req.Header.Set("User-Agent", "ccam")
	resp, err := f.Client.Do(req)
	if err != nil {
		switch {
		case errors.Is(ctx.Err(), context.Canceled):
			return Limits{}, StatusError, errors.New("cancelled")
		case ctx.Err() != nil:
			return Limits{}, StatusError, fmt.Errorf("no response (over %s)", accountTimeout)
		}
		return Limits{}, StatusError, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Limits{}, StatusError, err
	}
	switch {
	case resp.StatusCode == http.StatusTooManyRequests:
		return Limits{}, StatusError, rateLimited{retryAfter: resp.Header.Get("Retry-After")}
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return Limits{}, StatusExpired, fmt.Errorf("login expired: authentication failed (%d)", resp.StatusCode)
	case resp.StatusCode != http.StatusOK:
		return Limits{}, StatusError, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	l, err := ParseLive(body)
	if err != nil {
		return Limits{}, StatusError, fmt.Errorf("%w: %v", errFormat, err)
	}
	return l, StatusOK, nil
}

// newest is the newest saved usage of account name (base): a lookup of
// ccam's own or Claude Code's, or what another computer handed over
// (imported: ccam usage import). lookup is the newest of the first two: only
// a lookup made here lifts a limit (lifted), also while a newer import is
// what is shown.
func (f *Fetcher) newest(name string) (base, lookup cached, imported, found bool) {
	for _, src := range []string{"live", "claude", "import"} {
		c, ok := f.readCache(name, src)
		if !ok {
			continue
		}
		if !found || c.At.After(base.At) {
			base, imported, found = c, src == "import", true
		}
		if src != "import" && (lookup.Limits == nil || c.At.After(lookup.At)) {
			lookup = c
		}
	}
	return base, lookup, imported, found
}

// fallback fills r with the saved values: the newest lookup (live, claude
// or another computer's), with the windows a newer status line knows on
// top. The status line has no model windows and leaves out a window that is
// not running, so it never replaces a lookup's values wholesale.
func (f *Fetcher) fallback(a Account, r Report, status Status, errMsg string) Report {
	r.Status, r.Err = status, errMsg
	base, lookup, imported, found := f.newest(a.Name)
	line, haveLine := f.readCache(a.Name, "statusline")
	switch {
	case !found && !haveLine:
		if status == StatusOK {
			r.Status, r.Err = StatusError, "no saved usage"
		}
		return r
	case !found:
		r.Limits, r.At, r.Source = line.Limits, line.At, "statusline"
		return r
	}
	r.Limits, r.At, r.Source, r.lookup = base.Limits, base.At, "cache", lookup
	if imported {
		r.Source = "import"
	}
	if haveLine && line.At.After(base.At) {
		merged := *base.Limits // the lookup stays as it was
		if line.Limits.FiveHour.Known {
			merged.FiveHour = line.Limits.FiveHour
		}
		if line.Limits.Weekly.Known {
			merged.Weekly = line.Limits.Weekly
		}
		r.Limits, r.At, r.Source, r.under = &merged, line.At, "statusline", base.At
	}
	return r
}

// Saved is what ccam has saved of account name, without a lookup: the newest
// of its own, Claude Code's and another computer's lookups of the usage
// endpoint (lapsed windows reset) with the limit record laid over. At is that lookup's time (the
// record's when only it exists) and Limits is nil when nothing is saved.
// The status line's values are not read: they have no model windows.
func Saved(stateDir, name string, now time.Time) Report {
	f := &Fetcher{StateDir: stateDir, Now: func() time.Time { return now }}
	r := Report{Name: name}
	if base, lookup, imported, found := f.newest(name); found {
		r.Limits, r.At, r.Source, r.lookup = base.Limits, base.At, "cache", lookup
		if imported {
			r.Source = "import"
		}
	}
	r = f.withLimit(Account{Name: name}, r)
	r.lookup = cached{}
	return r
}

type cached struct {
	At     time.Time `json:"at"`
	Limits *Limits   `json:"limits"`
}

// fresh reports whether values saved at at stand in for a lookup at now. A
// time after now (the clock was set back) is not fresh.
func fresh(at, now time.Time) bool {
	age := now.Sub(at)
	return age >= 0 && age < CacheTTL
}

func (f *Fetcher) cachePath(name, src string) string {
	if src == "live" {
		return filepath.Join(f.StateDir, name+".json")
	}
	return filepath.Join(f.StateDir, name+"."+src+".json")
}

// CachePaths lists the files kept of account name in stateDir: its caches,
// its limit record and what ccam's lookups share.
func CachePaths(stateDir, name string) []string {
	f := Fetcher{StateDir: stateDir}
	return []string{f.cachePath(name, "live"), f.cachePath(name, "claude"), f.cachePath(name, "statusline"), f.cachePath(name, "import"), f.holdPath(name), f.pausePath(name), f.limitPath(name),
		f.lookupLock(name, "live"), f.lookupLock(name, "claude"), f.outcomePath(name, "live"), f.outcomePath(name, "claude"), LoginPath(stateDir, name), creds.LoginLock(LoginPath(stateDir, name))}
}

// The endpoint answers HTTP 429 when asked too often. ccam then leaves the
// account alone for Retry-After (or defaultPause), up to maxPause, and shows
// saved numbers meanwhile, so retries do not keep the limit going.
const (
	defaultPause = 5 * time.Minute
	maxPause     = time.Hour
)

type rateLimited struct{ retryAfter string }

func (rateLimited) Error() string { return "rate limited" }

// retryAfter reads a Retry-After value: seconds or an HTTP date.
func retryAfter(v string, now time.Time) time.Duration {
	d := defaultPause
	if secs, err := strconv.Atoi(v); err == nil && secs > 0 {
		d = time.Duration(secs) * time.Second
	} else if at, err := http.ParseTime(v); err == nil && at.After(now) {
		d = at.Sub(now)
	}
	return min(d, maxPause)
}

func (f *Fetcher) pausePath(name string) string {
	return filepath.Join(f.StateDir, name+".pause")
}

// paused reports whether the endpoint asked to wait for this account.
func (f *Fetcher) paused(name string) (time.Time, bool) {
	data, err := os.ReadFile(f.pausePath(name))
	if err != nil {
		return time.Time{}, false
	}
	until, err := time.Parse(time.RFC3339, strings.TrimSpace(string(data)))
	return until, err == nil && f.Now().Before(until)
}

func pausedMsg(until time.Time) string {
	return "rate limited by the usage endpoint; asking again after " + until.Local().Format("15:04")
}

func (f *Fetcher) readCache(name, src string) (cached, bool) {
	data, err := os.ReadFile(f.cachePath(name, src))
	if err != nil {
		return cached{}, false
	}
	var c cached
	if json.Unmarshal(data, &c) != nil || c.Limits == nil {
		return cached{}, false
	}
	// A window that has reset since the values were saved has started over.
	c.Limits = c.Limits.as(f.Now())
	return c, true
}

func (f *Fetcher) writeCache(name, src string, c cached) {
	data, _ := json.Marshal(c)
	_ = fsutil.WriteFast(f.cachePath(name, src), data)
}

// SaveStatusLine stores values captured by the status line collector.
func SaveStatusLine(stateDir, name string, l Limits, at time.Time) error {
	data, err := json.Marshal(cached{At: at, Limits: &l})
	if err != nil {
		return err
	}
	return fsutil.WriteFast(filepath.Join(stateDir, name+".statusline.json"), data)
}

var (
	errNoOAuth = errors.New("no subscription login")
	// errLoginExpired is a login Claude Code cannot renew (creds.Judge).
	errLoginExpired = errors.New("login expired")
	errFormat       = errors.New("the usage response format changed")
)

type oauthCred struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	ExpiresAt    int64  `json:"expiresAt"` // Unix ms
	ClientID     string `json:"clientId"`  // the OAuth client the login was made with ("" = Claude Code's)
	// refreshExpiresAt is when a renewed refresh token expires (Unix ms),
	// when the token endpoint said so; only a renewal sets it.
	refreshExpiresAt int64
}

// loginExpired is the error of a login Claude Code cannot renew.
func loginExpired(name string) string {
	return fmt.Sprintf("login expired → `ccam login %s`", name)
}

func (c oauthCred) expired(now time.Time) bool {
	return c.ExpiresAt > 0 && now.UnixMilli() >= c.ExpiresAt
}

// readCredentials reads only; ccam never rewrites the token file except
// for an explicit --refresh.
func readCredentials(dir, home string, now time.Time) (oauthCred, creds.Source, error) {
	var c oauthCred
	data, src, err := creds.Read(dir, home)
	if errors.Is(err, creds.ErrNone) {
		return c, src, errNoOAuth
	}
	if err != nil {
		return c, src, err
	}
	if creds.Judge(data, now) == "login expired" {
		return c, src, errLoginExpired
	}
	raw, ok, err := profile.TopLevelValue(data, "claudeAiOauth")
	if err == nil && ok {
		err = json.Unmarshal(raw, &c)
	}
	if err == nil && c.AccessToken == "" {
		err = errNoOAuth
	}
	return c, src, err
}
