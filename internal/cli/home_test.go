package cli

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/fsutil"
	"github.com/jhyunwoo/ccam/internal/homesync"
	"github.com/jhyunwoo/ccam/internal/launcher"
	"github.com/jhyunwoo/ccam/internal/mcp"
	"github.com/jhyunwoo/ccam/internal/session"
	"github.com/jhyunwoo/ccam/internal/tui"
	"github.com/jhyunwoo/ccam/internal/usage"
)

// expiredWork gives work an expired login and the token server answer,
// called after sent is closed.
func expiredWork(t *testing.T, c *testCLI, answer func()) (cred string, sent chan struct{}) {
	t.Helper()
	sent = make(chan struct{})
	var once sync.Once
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		once.Do(func() { close(sent) })
		answer()
		fmt.Fprint(w, `{"access_token":"pct-5","refresh_token":"FAKE-RT-NEW","expires_in":3600}`)
	}))
	t.Cleanup(srv.Close)
	orig := newFetcher
	newFetcher = func(dir string) *usage.Fetcher {
		f := orig(dir)
		f.TokenURL = srv.URL
		return f
	}
	t.Cleanup(func() { newFetcher = orig })
	cred = filepath.Join(c.p.ProfileDir("work"), ".credentials.json")
	os.WriteFile(cred, []byte(`{"claudeAiOauth":{"accessToken":"stale","refreshToken":"FAKE-RT-OLD","expiresAt":1}}`), 0o600)
	return cred, sent
}

// A fresh lookup, which the dashboard makes on r and for an expired login it
// finds as it opens, renews the login as `ccam usage --refresh` does, so it
// shows the usage of now instead of the saved one. The first lookup renews
// nothing, and neither does a dry run.
func TestDashboardReloadRenewsLogin(t *testing.T) {
	c := newTestCLI(t, nil)
	cred, _ := expiredWork(t, c, func() {})
	e, _ := c.env()
	b := backend{e: e, renew: newRenewals()}

	if r := b.Usage(context.Background(), "work", false); r.Status != usage.StatusExpired {
		t.Fatalf("the first lookup: %+v", r)
	}
	e.dryRun = true
	if r := b.Usage(context.Background(), "work", true); r.Status != usage.StatusExpired {
		t.Fatalf("r in a dry run: %+v", r)
	}
	e.dryRun = false
	r := b.Usage(context.Background(), "work", true)
	if r.Status != usage.StatusOK || r.Source != "live" || r.Limits.FiveHour.Percent != 5 {
		t.Fatalf("r: %+v", r)
	}
	if data, _ := os.ReadFile(cred); !strings.Contains(string(data), "FAKE-RT-NEW") {
		t.Fatalf("the renewed login was not saved: %s", data)
	}
}

// Leaving the dashboard waits for a renewal r sent: the server may have
// rotated the refresh token already, and only its answer holds the login.
func TestDashboardWaitsForRenewal(t *testing.T) {
	c := newTestCLI(t, nil)
	cred, sent := expiredWork(t, c, func() { time.Sleep(300 * time.Millisecond) })
	e, _ := c.env()
	b := backend{e: e, renew: newRenewals()}

	go b.Usage(context.Background(), "work", true)
	<-sent
	b.renew.end()
	if data, _ := os.ReadFile(cred); !strings.Contains(string(data), "FAKE-RT-NEW") {
		t.Fatalf("the dashboard ended before the renewal was saved: %s", data)
	}
}

// The dashboard marks an account that holds an unused limit reset: what
// Claude Code saved in the account's .claude.json, read with its usage.
func TestDashboardUsageSaysWhoHoldsAReset(t *testing.T) {
	c := newTestCLI(t, map[string]int{"personal": 5, "work": 5})
	now := time.Now()
	saved := fmt.Sprintf(`{"oauthAccount":{"accountUuid":"u-1"},"unusedLimitResetStatusCache":{"accountUuid":"u-1","holdsUnusedReset":true,"checkedAt":%d,"validUntil":%d}}`,
		now.Add(-time.Hour).UnixMilli(), now.Add(time.Hour).UnixMilli())
	if err := os.WriteFile(filepath.Join(c.p.ProfileDir("work"), ".claude.json"), []byte(saved), 0o600); err != nil {
		t.Fatal(err)
	}
	e, _ := c.env()
	b := backend{e: e}
	for name, want := range map[string]bool{"work": true, "personal": false} {
		if r := b.Usage(context.Background(), name, false); r.Status != usage.StatusOK || r.HoldsReset != want {
			t.Errorf("%s: %+v", name, r)
		}
	}
}

// The dashboard's Settings tab saves auto_switch, and nothing when it is off.
func TestBackendSetAutoSwitch(t *testing.T) {
	c := newTestCLI(t, nil)
	e, _ := c.env()
	b := backend{e: e}
	for _, on := range []bool{true, false} {
		cfg, err := b.SetAutoSwitch(on)
		if err != nil || cfg.AutoSwitch != on {
			t.Fatalf("%v: %v, %+v", on, err, cfg)
		}
		saved, err := os.ReadFile(c.p.ConfigFile())
		if err != nil || strings.Contains(string(saved), "auto_switch = true") != on || strings.Contains(string(saved), "auto_switch = false") {
			t.Fatalf("%v: %v\n%s", on, err, saved)
		}
	}
}

// The dashboard's Settings tab saves the strategy as auto_strategy: headroom,
// the default, as nothing, and a strategy ccam does not know not at all.
func TestBackendSetStrategy(t *testing.T) {
	c := newTestCLI(t, nil)
	e, _ := c.env()
	b := backend{e: e}
	saved := func() string {
		cfg, err := config.Load(c.p.ConfigFile())
		if err != nil {
			t.Fatal(err)
		}
		return cfg.AutoStrategy
	}
	if _, err := b.SetStrategy("expiring-weekly"); err != nil || saved() != "expiring-weekly" {
		t.Fatalf("expiring-weekly: %v, saved %q", err, saved())
	}
	if _, err := b.SetStrategy("headroom"); err != nil || saved() != "" {
		t.Fatalf("headroom: %v, saved %q", err, saved())
	}
	if _, err := b.SetStrategy("balance"); err != nil || saved() != "balance" {
		t.Fatalf("balance: %v, saved %q", err, saved())
	}
	if _, err := b.SetStrategy("random"); err == nil || saved() != "balance" {
		t.Fatalf("random: %v, saved %q", err, saved())
	}
}

func TestBackendHomeChanges(t *testing.T) {
	c := newTestCLI(t, nil)
	e, _ := c.env()
	b := backend{e: e}
	offer := func() tui.HomeOffer {
		t.Helper()
		o, err := b.HomeChanges()
		if err != nil {
			t.Fatal(err)
		}
		return o
	}
	if o := offer(); o != nil {
		t.Fatalf("an offer without ~/.claude: %v", o.Lines())
	}
	if fsutil.Exists(homesync.SeenPath(c.p)) {
		t.Fatal("a record without ~/.claude")
	}

	claude := filepath.Join(c.p.Home, ".claude")
	writeTestFile(t, filepath.Join(claude, "skills", "alpha", "SKILL.md"), "alpha")
	o := offer()
	if o == nil || !reflect.DeepEqual(o.Lines(), []homesync.Line{{Item: "skills/", Text: "new: alpha"}}) || !reflect.DeepEqual(o.Accounts(), []string{"personal", "work", "side"}) {
		t.Fatalf("%v", o)
	}
	if _, err := b.ApplyHome(o); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"personal", "work", "side"} {
		if !fsutil.Exists(filepath.Join(c.p.ProfileDir(name), "skills", "alpha", "SKILL.md")) {
			t.Errorf("%s did not get alpha", name)
		}
	}
	if o := offer(); o != nil {
		t.Fatalf("offered again: %v", o.Lines())
	}

	writeTestFile(t, filepath.Join(claude, "skills", "beta", "SKILL.md"), "beta")
	o = offer()
	if o == nil {
		t.Fatal("beta not offered")
	}
	if err := b.SkipHome(o); err != nil {
		t.Fatal(err)
	}
	if o := offer(); o != nil {
		t.Fatalf("a skipped change offered again: %v", o.Lines())
	}
	for _, name := range []string{"personal", "work", "side"} {
		if fsutil.Exists(filepath.Join(c.p.ProfileDir(name), "skills", "beta")) {
			t.Errorf("%s got a skipped skill", name)
		}
	}

	// side is running: its .claude.json waits.
	dir := launcher.SessionDir(c.p, "side")
	if err := session.Register(dir); err != nil {
		t.Fatal(err)
	}
	if !b.Running("side") {
		t.Skip("session tracking is not supported on this platform")
	}
	writeTestFile(t, filepath.Join(c.p.Home, ".claude.json"), `{"mcpServers":{"linear":{"type":"http","url":"https://l"}}}`)
	o = offer()
	if o == nil {
		t.Fatal("linear not offered")
	}
	res, err := b.ApplyHome(o)
	if err != nil || !reflect.DeepEqual(res.Held, []string{"side"}) {
		t.Fatalf("%+v %v", res, err)
	}
	if servers, _ := mcp.LocalServers(c.p.ProfileDir("side")); servers["linear"] != nil {
		t.Fatal("a running account's .claude.json was written")
	}
	if servers, _ := mcp.LocalServers(c.p.ProfileDir("work")); servers["linear"] == nil {
		t.Fatal("work did not get linear")
	}
	session.Unregister(dir)
	o = offer()
	if o == nil || !reflect.DeepEqual(o.Lines(), []homesync.Line{{Item: "MCP servers", Text: "new: linear"}}) || !reflect.DeepEqual(o.Accounts(), []string{"side"}) {
		t.Fatalf("not offered again once side stopped: %v", o)
	}
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestBackendHomeChangesWithoutAccounts(t *testing.T) {
	c := newTestCLI(t, nil)
	if err := (&config.Config{}).Save(c.p.ConfigFile()); err != nil {
		t.Fatal(err)
	}
	e, _ := c.env()
	b := backend{e: e}
	writeTestFile(t, filepath.Join(c.p.Home, ".claude", "skills", "alpha", "SKILL.md"), "alpha")
	if o, err := b.HomeChanges(); o != nil || err != nil {
		t.Fatalf("%v %v", o, err)
	}
	// The first account added later still gets the first offer.
	if fsutil.Exists(homesync.SeenPath(c.p)) {
		t.Fatal("ccam noted ~/.claude while there were no accounts")
	}
}

// The Tokens tab's hours are saved in the state folder and follow a renamed
// or removed account; a dry run counts them and saves nothing.
func TestBackendTokenHours(t *testing.T) {
	c := newTestCLI(t, nil)
	cfg := c.cfg()
	cfg.Groups = nil // each account keeps its own conversations
	if err := cfg.Resolve(); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Save(c.p.ConfigFile()); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	conversation := filepath.Join(c.p.ProfileDir("work"), "projects", "-p", "s1.jsonl")
	os.MkdirAll(filepath.Dir(conversation), 0o700)
	row := fmt.Sprintf(`{"type":"assistant","timestamp":%q,"message":{"id":"m1","model":"claude-x","usage":{"input_tokens":7,"output_tokens":3}}}`+"\n", now.UTC().Format(time.RFC3339Nano))
	if err := os.WriteFile(conversation, []byte(row), 0o600); err != nil {
		t.Fatal(err)
	}
	e, _ := c.env()
	b := backend{e: e}
	dry := *e
	dry.dryRun = true
	hours, err := (backend{e: &dry}).TokenHours()
	if err != nil || len(hours) != 1 || hours[0].Account != "work" || hours[0].Sent != 7 || hours[0].Received != 3 {
		t.Fatalf("%v %+v", err, hours)
	}
	if _, err := os.Stat(hoursPath(e)); err == nil {
		t.Fatal("a dry run saved the hours")
	}
	if _, err := b.TokenHours(); err != nil {
		t.Fatal(err)
	}
	account := func() string {
		t.Helper()
		data, err := os.ReadFile(hoursPath(e))
		if err != nil {
			t.Fatal(err)
		}
		_, name, _ := strings.Cut(string(data), `"account":"`)
		name, _, _ = strings.Cut(name, `"`)
		return name
	}
	if _, err := b.Rename("work", "office"); err != nil || account() != "office" {
		t.Fatalf("%v %s", err, account())
	}
	if _, _, err := b.Remove("office"); err != nil || account() != "?" {
		t.Fatalf("%v %s", err, account())
	}
}
