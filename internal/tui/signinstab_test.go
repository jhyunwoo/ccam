package tui

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/exp/teatest/v2"

	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/signin"
)

// signFake has the accounts names and no other.
func signFake(t *testing.T, names ...string) *fake {
	f := newFake(t)
	f.cfg = &config.Config{}
	for i, n := range names {
		f.cfg.Profiles = append(f.cfg.Profiles, config.Profile{Name: n, Slot: i + 1})
	}
	f.found = map[string]SignInFound{}
	return f
}

// openSignIns opens the Sign-ins tab (left wraps from Accounts to Settings,
// Health, then Sign-ins) in a 100x30 screen and runs its checks; events
// already in f.events arrive after them.
func openSignIns(t *testing.T, f *fake, now time.Time) *Dashboard {
	t.Helper()
	d := dash(f)
	d.now = func() time.Time { return now }
	d.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	press(t, d, "left", "left", "left")
	if d.tab != tabSignIns {
		t.Fatalf("tab %d", d.tab)
	}
	return d
}

// sendEvents gives the tab events as the Backend's channel would.
func sendEvents(f *fake, evs ...signin.Event) {
	f.events = make(chan signin.Event, len(evs))
	for _, e := range evs {
		f.events <- e
	}
	close(f.events)
}

// lineWith is the screen line that holds all of parts, or "".
func lineWith(s string, parts ...string) string {
	for _, l := range strings.Split(s, "\n") {
		if !slices.ContainsFunc(parts, func(p string) bool { return !strings.Contains(l, p) }) {
			return l
		}
	}
	return ""
}

func count(calls []string, call string) int {
	n := 0
	for _, c := range calls {
		if c == call {
			n++
		}
	}
	return n
}

func TestSignInsTabPlace(t *testing.T) {
	want := []string{"Accounts", "Agents", "Tokens", "Groups", "Folders", "Extensions", "Sign-ins", "Health", "Settings"}
	if !slices.Equal(tabNames, want) || tabNames[tabSignIns] != "Sign-ins" || tabNames[tabHealth] != "Health" || tabNames[tabSettings] != "Settings" {
		t.Fatal(tabNames)
	}
}

func TestSignInsChecksEveryAccount(t *testing.T) {
	f := signFake(t, "c2", "c1")
	f.found["c1"] = SignInFound{Servers: []string{"sentry", "linear"}}
	f.found["c2"] = SignInFound{Servers: []string{"linear"}}
	openSignIns(t, f, time.Now())
	if count(f.calls, "check c1") != 1 || count(f.calls, "check c2") != 1 {
		t.Fatal(f.calls)
	}
	want := []signin.Key{{Account: "c1", Server: "linear"}, {Account: "c1", Server: "sentry"}, {Account: "c2", Server: "linear"}}
	if len(f.wants) != 1 || !slices.Equal(f.wants[0], want) {
		t.Fatalf("%v", f.wants)
	}
}

func TestSignInsMergesConnectors(t *testing.T) {
	f := signFake(t, "c1", "c2", "c3")
	f.found["c1"] = SignInFound{UUID: "u1", Servers: []string{"claude.ai X"}}
	f.found["c2"] = SignInFound{UUID: "u1", Servers: []string{"claude.ai X", "linear"}}
	f.found["c3"] = SignInFound{UUID: "u2", Servers: []string{"claude.ai X"}}
	openSignIns(t, f, time.Now())
	want := []signin.Key{{Account: "c1", Server: "claude.ai X"}, {Account: "c2", Server: "linear"}, {Account: "c3", Server: "claude.ai X"}}
	if len(f.wants) != 1 || !slices.Equal(f.wants[0], want) {
		t.Fatalf("%v", f.wants)
	}
}

func TestSignInsRowsFollowEvents(t *testing.T) {
	start := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	f := signFake(t, "c1")
	f.found["c1"] = SignInFound{Servers: []string{"alpha", "bravo", "charlie", "delta", "echo"}}
	sendEvents(f,
		signin.Event{Key: signin.Key{Account: "c1", Server: "alpha"}, Kind: signin.Waiting, URL: "https://auth.example/a", Expires: start.Add(signin.LoginWait)},
		signin.Event{Key: signin.Key{Account: "c1", Server: "bravo"}, Kind: signin.SignedIn},
		signin.Event{Key: signin.Key{Account: "c1", Server: "charlie"}, Kind: signin.Failed, Err: "boom"},
		signin.Event{Key: signin.Key{Account: "c1", Server: "delta"}, Kind: signin.Queued},
	)
	d := openSignIns(t, f, start.Add(time.Second))
	s := screen(d)
	for _, want := range [][]string{
		{"c1  alpha", "https://auth.example/a", "waiting 4:59"},
		{"c1  bravo", "✓ signed in"},
		{"c1  charlie", "✗ boom"},
		{"c1  delta", "queued"},
		{"c1  echo", "starting…"}, // no event yet
	} {
		if lineWith(s, want...) == "" {
			t.Errorf("no line with %q:\n%s", want, s)
		}
	}
	d.Update(signInEventMsg{signin.Event{Key: signin.Key{Account: "c1", Server: "alpha"}, Kind: signin.SignedIn}})
	if s := screen(d); lineWith(s, "c1  alpha", "✓ signed in") == "" || strings.Contains(s, "waiting") {
		t.Fatal(s)
	}
}

// A server whose account had a token before any login (as after the
// server's address changed) gets no link: the row says where to sign in
// again, across the link and state columns, and x leaves it alone.
func TestSignInsHasToken(t *testing.T) {
	const url = "https://auth.example/authorize?client_id=abcdefghijklmnopqrstuvwxyz"
	f := signFake(t, "c1")
	f.found["c1"] = SignInFound{Servers: []string{"alpha", "bravo"}}
	sendEvents(f,
		signin.Event{Key: signin.Key{Account: "c1", Server: "alpha"}, Kind: signin.Waiting, URL: url, Expires: time.Now().Add(time.Minute)},
		signin.Event{Key: signin.Key{Account: "c1", Server: "bravo"}, Kind: signin.HasToken},
	)
	d := openSignIns(t, f, time.Now())
	s := screen(d)
	if lineWith(s, "c1  bravo", "has a token already; sign in again with /mcp in Claude Code") == "" || strings.Contains(s, "✓ signed in") {
		t.Fatal(s)
	}
	// The long label does not squeeze the other rows' links.
	if lineWith(s, "c1  alpha", url, "waiting") == "" {
		t.Fatal(s)
	}
	press(t, d, "down", "x")
	if slices.ContainsFunc(f.calls, func(c string) bool { return strings.HasPrefix(c, "skip") }) {
		t.Fatal(f.calls)
	}
}

// When Claude Code gives up waiting, the login starts again: the row says
// its link is being renewed, not that it is starting.
func TestSignInsRenewingLink(t *testing.T) {
	now := time.Now()
	k := signin.Key{Account: "c1", Server: "linear"}
	f := signFake(t, "c1")
	f.found["c1"] = SignInFound{Servers: []string{"linear"}}
	sendEvents(f, signin.Event{Key: k, Kind: signin.Starting})
	d := openSignIns(t, f, now)
	if lineWith(screen(d), "c1  linear", "starting…") == "" {
		t.Fatal(screen(d))
	}
	d.Update(signInEventMsg{signin.Event{Key: k, Kind: signin.Waiting, URL: "https://a.example/1", Expires: now.Add(time.Minute)}})
	d.Update(signInEventMsg{signin.Event{Key: k, Kind: signin.Starting}})
	if s := screen(d); lineWith(s, "c1  linear", "renewing link…") == "" || strings.Contains(s, "a.example/1") {
		t.Fatal(s)
	}
	// A renewal that timed out before its link starts again: still renewing.
	d.Update(signInEventMsg{signin.Event{Key: k, Kind: signin.Starting}})
	if s := screen(d); lineWith(s, "c1  linear", "renewing link…") == "" {
		t.Fatal(s)
	}
	d.Update(signInEventMsg{signin.Event{Key: k, Kind: signin.Waiting, URL: "https://a.example/2", Expires: now.Add(time.Minute)}})
	if s := screen(d); lineWith(s, "c1  linear", "a.example/2", "waiting") == "" || strings.Contains(s, "renewing") {
		t.Fatal(s)
	}
	// After the sign-in ends, a new start (r) is no renewal.
	d.Update(signInEventMsg{signin.Event{Key: k, Kind: signin.Failed, Err: "boom"}})
	d.Update(signInEventMsg{signin.Event{Key: k, Kind: signin.Starting}})
	if lineWith(screen(d), "c1  linear", "starting…") == "" {
		t.Fatal(screen(d))
	}
}

// withProfiles is cfg with only the accounts names, in that order.
func withProfiles(cfg *config.Config, names ...string) *config.Config {
	c := *cfg
	c.Profiles = nil
	for _, p := range cfg.Profiles {
		if slices.Contains(names, p.Name) {
			c.Profiles = append(c.Profiles, p)
		}
	}
	return &c
}

// An account removed or renamed while the dashboard is open loses its
// rows, and its sign-ins stop: the Manager is given the rest of the
// finished check. A connector row it had moves to an account that is
// still the same Claude account.
func TestSignInsDropRemovedAccount(t *testing.T) {
	f := signFake(t, "c1", "c2", "c3")
	f.found["c1"] = SignInFound{UUID: "u1", Servers: []string{"claude.ai X", "linear"}}
	f.found["c2"] = SignInFound{UUID: "u1", Servers: []string{"claude.ai X", "sentry"}}
	f.found["c3"] = SignInFound{Err: errors.New("claude exited with status 1")}
	d := openSignIns(t, f, time.Now())
	if len(f.wants) != 1 {
		t.Fatalf("%v", f.wants)
	}
	// A change that keeps every account starts nothing again.
	d.Update(doneMsg{cfg: withProfiles(f.cfg, "c1", "c2", "c3")})
	if len(f.wants) != 1 {
		t.Fatalf("%v", f.wants)
	}
	d.Update(doneMsg{cfg: withProfiles(f.cfg, "c2")})
	want := []signin.Key{{Account: "c2", Server: "claude.ai X"}, {Account: "c2", Server: "sentry"}}
	if len(f.wants) != 2 || !slices.Equal(f.wants[1], want) {
		t.Fatalf("%v", f.wants)
	}
	s := screen(d)
	if lineWith(s, "c1  ") != "" || strings.Contains(s, "could not check") || lineWith(s, "c2  sentry") == "" || d.signins.checking() {
		t.Fatal(s)
	}
}

// Before a check has finished, a config change gives the Manager nothing:
// the keys it would get are not every sign-in yet.
func TestSignInsConfigChangeBeforeCheck(t *testing.T) {
	f := signFake(t, "c1", "c2")
	f.found["c1"] = SignInFound{Servers: []string{"linear"}}
	d := dash(f)
	d.Update(doneMsg{cfg: withProfiles(f.cfg, "c1")})
	d.checkSignIns() // asked, not answered
	d.Update(doneMsg{cfg: withProfiles(f.cfg)})
	if len(f.wants) != 0 {
		t.Fatalf("%v", f.wants)
	}
}

func TestSignInsCheckErrorPerAccount(t *testing.T) {
	f := signFake(t, "c1", "c2")
	f.found["c1"] = SignInFound{Servers: []string{"linear"}}
	f.found["c2"] = SignInFound{Err: errors.New("claude exited with status 1")}
	d := openSignIns(t, f, time.Now())
	s := screen(d)
	if lineWith(s, "c2  could not check: claude exited with status 1") == "" || lineWith(s, "c1  linear") == "" {
		t.Fatal(s)
	}
	if len(f.wants) != 1 || !slices.Equal(f.wants[0], []signin.Key{{Account: "c1", Server: "linear"}}) {
		t.Fatalf("%v", f.wants)
	}
}

func TestSignInsLongURL(t *testing.T) {
	now := time.Now()
	long := "https://auth.example/authorize?" + strings.Repeat("x", 400-len("https://auth.example/authorize?"))
	f := signFake(t, "c1")
	f.found["c1"] = SignInFound{Servers: []string{"plugin:sentry:sentry"}}
	sendEvents(f, signin.Event{Key: signin.Key{Account: "c1", Server: "plugin:sentry:sentry"}, Kind: signin.Waiting, URL: long, Expires: now.Add(time.Minute)})
	d := openSignIns(t, f, now)
	d.Update(tea.WindowSizeMsg{Width: 60, Height: 24})
	raw := d.render()
	found := false
	for _, l := range strings.Split(raw, "\n") {
		if w := ansi.StringWidth(l); w > 60 {
			t.Errorf("line of %d: %q", w, ansi.Strip(l))
		}
		if strings.Contains(l, ansi.SetHyperlink(long)) {
			found = true
			if !strings.Contains(l, ansi.ResetHyperlink()) || !strings.Contains(ansi.Strip(l), "waiting 1:00") {
				t.Errorf("%q", l)
			}
		}
	}
	if !found {
		t.Fatalf("no link to the full URL:\n%q", raw)
	}
	press(t, d, "enter")
	if !slices.Contains(f.calls, "open "+long) {
		t.Fatal(f.calls)
	}
}

func TestSignInsOpenAll(t *testing.T) {
	now := time.Now()
	f := signFake(t, "c1", "c2")
	f.found["c1"] = SignInFound{Servers: []string{"alpha", "claude.ai X"}}
	f.found["c2"] = SignInFound{Servers: []string{"bravo"}}
	sendEvents(f,
		signin.Event{Key: signin.Key{Account: "c1", Server: "alpha"}, Kind: signin.Waiting, URL: "https://a.example/1", Expires: now.Add(time.Minute)},
		signin.Event{Key: signin.Key{Account: "c1", Server: "claude.ai X"}, Kind: signin.Connector, URL: "https://claude.ai/x"},
		signin.Event{Key: signin.Key{Account: "c2", Server: "bravo"}, Kind: signin.Waiting, URL: "https://b.example/2", Expires: now.Add(time.Minute)},
	)
	d := openSignIns(t, f, now)
	press(t, d, "o")
	if s := screen(d); !strings.Contains(s, "Open 2 sign-in links in the browser?") {
		t.Fatal(s)
	}
	press(t, d, "enter")
	if !slices.Contains(f.calls, "open https://a.example/1") || !slices.Contains(f.calls, "open https://b.example/2") ||
		slices.Contains(f.calls, "open https://claude.ai/x") {
		t.Fatal(f.calls)
	}

	// Nothing waiting: no dialog, a notice.
	g := signFake(t, "c1")
	d = openSignIns(t, g, now)
	press(t, d, "o")
	if s := screen(d); d.dlg != nil || !strings.Contains(s, "no sign-in link is waiting") {
		t.Fatal(s)
	}
}

func TestSignInsPaste(t *testing.T) {
	now := time.Now()
	f := signFake(t, "c1")
	f.found["c1"] = SignInFound{Servers: []string{"linear"}}
	sendEvents(f, signin.Event{Key: signin.Key{Account: "c1", Server: "linear"}, Kind: signin.Waiting, URL: "https://a.example/1", Expires: now.Add(time.Minute)})
	f.pasteErr = errors.New("this redirect URL belongs to another sign-in or an expired link")
	d := openSignIns(t, f, now)
	press(t, d, "p")
	if s := screen(d); !strings.Contains(s, "Paste the address from the browser") {
		t.Fatal(s)
	}
	const cb = "http://localhost:4567/callback?code=c&state=s"
	typeText(t, d, cb)
	press(t, d, "enter")
	if !slices.Contains(f.calls, "paste c1 linear "+cb) {
		t.Fatal(f.calls)
	}
	if s := screen(d); d.dlg != nil || !d.notice.err || !strings.Contains(s, "belongs to another sign-in") {
		t.Fatal(s)
	}
}

func TestSignInsSkip(t *testing.T) {
	f := signFake(t, "c1")
	f.found["c1"] = SignInFound{Servers: []string{"alpha", "bravo"}}
	d := openSignIns(t, f, time.Now())
	press(t, d, "down", "x")
	if !slices.Contains(f.calls, "skip c1 bravo") {
		t.Fatal(f.calls)
	}
}

func TestSignInsRecheck(t *testing.T) {
	f := signFake(t, "c1", "c2")
	f.found["c1"] = SignInFound{Servers: []string{"alpha"}}
	d := openSignIns(t, f, time.Now())
	f.found["c1"] = SignInFound{Servers: []string{"bravo"}}
	f.found["c2"] = SignInFound{Servers: []string{"alpha"}}
	press(t, d, "r")
	if count(f.calls, "check c1") != 2 || count(f.calls, "check c2") != 2 {
		t.Fatal(f.calls)
	}
	want := []signin.Key{{Account: "c1", Server: "bravo"}, {Account: "c2", Server: "alpha"}}
	if len(f.wants) != 2 || !slices.Equal(f.wants[1], want) {
		t.Fatalf("%v", f.wants)
	}
	if s := screen(d); lineWith(s, "c1  bravo") == "" || lineWith(s, "c1  alpha") != "" {
		t.Fatal(s)
	}
	// Another tab's r does not check: the tab checks again when opened.
	press(t, d, "right", "r")
	if count(f.calls, "check c1") != 2 {
		t.Fatal(f.calls)
	}
	press(t, d, "left")
	if count(f.calls, "check c1") != 3 {
		t.Fatal(f.calls)
	}
}

// An answer of an older check counts for nothing.
func TestSignInsDropsAnOlderCheck(t *testing.T) {
	f := signFake(t, "c1")
	d := openSignIns(t, f, time.Now())
	d.Update(signInCheckMsg{gen: d.signins.gen - 1, account: "c1", found: SignInFound{Servers: []string{"old"}}})
	if s := screen(d); strings.Contains(s, "c1  old") || len(f.wants) != 1 {
		t.Fatalf("%v\n%s", f.wants, s)
	}
}

func TestSignInsNothingToDo(t *testing.T) {
	f := signFake(t, "c1", "c2")
	d := openSignIns(t, f, time.Now())
	if s := screen(d); !strings.Contains(s, "Every account is signed in to every MCP server it loads.") {
		t.Fatal(s)
	}
}

func TestSignInsRemoteHint(t *testing.T) {
	const hint = "On a remote machine, press p and paste the address from the browser after approving."
	f := signFake(t, "c1")
	f.found["c1"] = SignInFound{Servers: []string{"linear"}}
	if s := screen(openSignIns(t, f, time.Now())); strings.Contains(s, hint) {
		t.Fatal(s)
	}
	f.remote = true
	if s := screen(openSignIns(t, f, time.Now())); !strings.Contains(s, hint) {
		t.Fatal(s)
	}
}

func TestSignInsConnectorRow(t *testing.T) {
	f := signFake(t, "c1")
	f.found["c1"] = SignInFound{Email: "me@example.com", Servers: []string{"claude.ai X"}}
	sendEvents(f, signin.Event{Key: signin.Key{Account: "c1", Server: "claude.ai X"}, Kind: signin.Connector, URL: "https://claude.ai/x"})
	d := openSignIns(t, f, time.Now())
	if s := screen(d); !strings.Contains(s, "sign in to claude.ai as me@example.com first") || lineWith(s, "c1  claude.ai X", "https://claude.ai/x") == "" {
		t.Fatal(s)
	}
}

// The one-second redraw runs only while a link waits, as one chain.
func TestSignInsTickOnlyWhileWaiting(t *testing.T) {
	f := signFake(t, "c1")
	f.found["c1"] = SignInFound{Servers: []string{"linear"}}
	d := openSignIns(t, f, time.Now())
	d.tickEvery = time.Millisecond // only nonzero turns ticking on
	k := signin.Key{Account: "c1", Server: "linear"}
	if _, cmd := d.Update(signInEventMsg{signin.Event{Key: k, Kind: signin.Starting}}); d.signins.ticking {
		t.Fatalf("ticks with no link waiting (%v)", cmd != nil)
	}
	d.Update(signInEventMsg{signin.Event{Key: k, Kind: signin.Waiting, URL: "https://a.example", Expires: time.Now().Add(time.Minute)}})
	if !d.signins.ticking {
		t.Fatal("no tick while a link waits")
	}
	if d.secondTick() != nil {
		t.Fatal("a second chain")
	}
	if _, cmd := d.Update(signInTickMsg{}); cmd == nil || !d.signins.ticking {
		t.Fatal("the tick stopped while a link waits")
	}
	d.Update(signInEventMsg{signin.Event{Key: k, Kind: signin.SignedIn}})
	if _, cmd := d.Update(signInTickMsg{}); cmd != nil || d.signins.ticking {
		t.Fatal("ticks on with no link waiting")
	}
}

// The key line names every key in 80 columns.
func TestSignInsKeyLine(t *testing.T) {
	f := signFake(t, "c1")
	d := openSignIns(t, f, time.Now())
	d.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	lines := strings.Split(screen(d), "\n")
	if got := strings.TrimSpace(lines[len(lines)-1]); got != "enter open link · o open all · p paste redirect URL · x skip · r check again" {
		t.Fatalf("%q", got)
	}
	press(t, d, "?")
	s := screen(d)
	if !strings.Contains(s, "paste the redirect URL") || !strings.Contains(s, "open every waiting link") {
		t.Fatal(s)
	}
	// r is listed once, as the tab's own key.
	if n := strings.Count(s, " r "); n != 1 || !strings.Contains(s, "check every account again") {
		t.Fatalf("r listed %d times:\n%s", n, s)
	}
}

// No events channel (nil) leaves the tab working.
func TestSignInsWithoutEvents(t *testing.T) {
	f := signFake(t, "c1")
	f.found["c1"] = SignInFound{Servers: []string{"linear"}}
	d := openSignIns(t, f, time.Now())
	if d.signins.listening || lineWith(screen(d), "c1  linear", "starting…") == "" {
		t.Fatal(screen(d))
	}
}

// A paste (as the terminal sends it) reaches SignInPaste without its newline.
func TestSignInsPasteMsg(t *testing.T) {
	now := time.Now()
	f := signFake(t, "c1")
	f.found["c1"] = SignInFound{Servers: []string{"linear"}}
	sendEvents(f, signin.Event{Key: signin.Key{Account: "c1", Server: "linear"}, Kind: signin.Waiting, URL: "https://a.example/1", Expires: now.Add(time.Minute)})
	d := openSignIns(t, f, now)
	press(t, d, "p")
	const cb = "http://localhost:4567/callback?code=c&state=s"
	d.Update(tea.PasteMsg{Content: cb + "\n"})
	press(t, d, "enter")
	if !slices.Contains(f.calls, "paste c1 linear "+cb) {
		t.Fatal(f.calls)
	}
}

// The terminal gets the link as an OSC 8 hyperlink to the full URL.
func TestSignInsLinkReachesTheTerminal(t *testing.T) {
	const url = "https://auth.example/authorize?state=abc123"
	f := signFake(t, "c1")
	f.found["c1"] = SignInFound{Servers: []string{"linear"}}
	sendEvents(f, signin.Event{Key: signin.Key{Account: "c1", Server: "linear"}, Kind: signin.Waiting, URL: url, Expires: time.Now().Add(time.Minute)})
	// Without a terminal (NoTTY) the renderer drops links; a real one keeps them.
	tm := teatest.NewTestModel(t, dash(f), teatest.WithInitialTermSize(100, 24),
		teatest.WithProgramOptions(tea.WithColorProfile(colorprofile.ANSI256)))
	tm.Send(key("left"))
	tm.Send(key("left"))
	tm.Send(key("left"))
	teatest.WaitFor(t, tm.Output(), func(b []byte) bool { return bytes.Contains(b, []byte("\x1b]8;")) && bytes.Contains(b, []byte(url)) },
		teatest.WithDuration(2*time.Second))
	tm.Send(key("q"))
	tm.WaitFinished(t, teatest.WithFinalTimeout(2*time.Second))
}

// An event for a sign-in the last check dropped neither shows nor ticks.
func TestSignInsIgnoresDroppedSignIns(t *testing.T) {
	f := signFake(t, "c1")
	f.found["c1"] = SignInFound{Servers: []string{"linear"}}
	d := openSignIns(t, f, time.Now())
	d.tickEvery = time.Millisecond
	d.Update(signInEventMsg{signin.Event{Key: signin.Key{Account: "c1", Server: "gone"}, Kind: signin.Waiting, URL: "https://a.example", Expires: time.Now().Add(time.Minute)}})
	if d.signins.ticking || strings.Contains(screen(d), "a.example") {
		t.Fatal(screen(d))
	}
}
