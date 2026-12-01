package signin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// guard bounds every wait in these tests; it only turns a hang into a failure.
const guard = 10 * time.Second

// fakeProc is a login the test drives: it writes the output, then ends it.
type fakeProc struct {
	key    Key
	ctx    context.Context
	r      *io.PipeReader
	w      *io.PipeWriter
	end    chan error
	waited chan struct{}
}

func (p *fakeProc) Output() io.Reader { return p.r }

func (p *fakeProc) Wait() error {
	defer close(p.waited)
	select {
	case err := <-p.end:
		return err
	case <-p.ctx.Done():
		return p.ctx.Err()
	}
}

// write sends s as output. It returns once the Manager's reads have taken
// all of s, which does not mean the Manager has acted on it yet.
func (p *fakeProc) write(t *testing.T, s string) {
	t.Helper()
	if _, err := p.w.Write([]byte(s)); err != nil {
		t.Fatalf("write %v: %v", p.key, err)
	}
}

// exit ends the login with the output s and exit code code.
func (p *fakeProc) exit(t *testing.T, s string, code int) {
	t.Helper()
	if s != "" {
		p.write(t, s)
	}
	p.w.Close()
	if code == 0 {
		p.end <- nil
	} else {
		p.end <- fmt.Errorf("exit status %d", code)
	}
}

type fakeLauncher struct {
	mu     sync.Mutex
	count  map[Key]int
	all    []*fakeProc
	procs  chan *fakeProc
	tokens map[string]map[string]bool
	err    error // what signedIn fails with, when set
}

func newFakeLauncher() *fakeLauncher {
	return &fakeLauncher{
		count:  map[Key]int{},
		procs:  make(chan *fakeProc, 100),
		tokens: map[string]map[string]bool{},
	}
}

func (f *fakeLauncher) launch(ctx context.Context, k Key) (Proc, error) {
	r, w := io.Pipe()
	p := &fakeProc{key: k, ctx: ctx, r: r, w: w, end: make(chan error, 1), waited: make(chan struct{})}
	go func() {
		select {
		case <-ctx.Done():
			w.Close()
		case <-p.waited:
		}
	}()
	f.mu.Lock()
	f.count[k]++
	f.all = append(f.all, p)
	f.mu.Unlock()
	f.procs <- p
	return p, nil
}

func (f *fakeLauncher) signedIn(account string) (map[string]bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	out := map[string]bool{}
	for s, ok := range f.tokens[account] {
		out[s] = ok
	}
	return out, nil
}

func (f *fakeLauncher) setErr(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
}

func (f *fakeLauncher) setToken(k Key) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.tokens[k.Account] == nil {
		f.tokens[k.Account] = map[string]bool{}
	}
	f.tokens[k.Account][k.Server] = true
}

func (f *fakeLauncher) launches(k Key) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.count[k]
}

func (f *fakeLauncher) next(t *testing.T) *fakeProc {
	t.Helper()
	select {
	case p := <-f.procs:
		return p
	case <-time.After(guard):
		t.Fatal("no launch")
		return nil
	}
}

func newTestManager(t *testing.T) (*Manager, *fakeLauncher) {
	t.Helper()
	f := newFakeLauncher()
	m := NewManager(f.launch, f.signedIn)
	t.Cleanup(m.Close)
	return m, f
}

// nextEvent returns the next event.
func nextEvent(t *testing.T, m *Manager) Event {
	t.Helper()
	select {
	case e, ok := <-m.Events():
		if !ok {
			t.Fatal("events closed")
		}
		return e
	case <-time.After(guard):
		t.Fatal("no event")
		return Event{}
	}
}

// waitFor reads events until one for k has kind, failing on a Failed event for k
// unless that is the kind wanted. It returns that event and every event read.
func waitFor(t *testing.T, m *Manager, k Key, kind Kind) (Event, []Event) {
	t.Helper()
	var seen []Event
	for {
		e := nextEvent(t, m)
		seen = append(seen, e)
		if e.Key == k && e.Kind == kind {
			return e, seen
		}
		if e.Key == k && e.Kind == Failed {
			t.Fatalf("%v failed: %q (waiting for %v)", k, e.Err, kind)
		}
	}
}

func readWait(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("testdata/login-wait.txt")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func keys(n int) []Key {
	var ks []Key
	for i := 1; i <= n; i++ {
		ks = append(ks, Key{"c1", fmt.Sprintf("s%d", i)})
	}
	return ks
}

func TestManagerLimitsRunning(t *testing.T) {
	m, f := newTestManager(t)
	ks := keys(8)
	m.Want(ks)
	launched := map[Key]*fakeProc{}
	for range MaxRunning {
		p := f.next(t)
		launched[p.key] = p
	}
	for _, k := range ks[:MaxRunning] {
		if launched[k] == nil {
			t.Fatalf("%v not launched; launched %v", k, launched)
		}
	}
	queued := map[Key]bool{}
	for len(queued) < 2 {
		if e := nextEvent(t, m); e.Kind == Queued {
			queued[e.Key] = true
		}
	}
	if !queued[ks[6]] || !queued[ks[7]] {
		t.Fatalf("queued %v", queued)
	}
	if len(f.procs) != 0 {
		t.Fatalf("%d launches past %d", len(f.procs), MaxRunning)
	}

	f.setToken(ks[0])
	launched[ks[0]].exit(t, "", 0)
	if p := f.next(t); p.key != ks[6] {
		t.Fatalf("launched %v, want %v", p.key, ks[6])
	}
	waitFor(t, m, ks[0], SignedIn)
	m.Close()
	if f.launches(ks[7]) != 0 {
		t.Fatal("the 8th key was launched with no free place")
	}
}

func TestManagerWaitingHasURLAndExpiry(t *testing.T) {
	f := newFakeLauncher()
	m := NewManager(f.launch, f.signedIn)
	t.Cleanup(m.Close)
	t0 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	m.now = func() time.Time { return t0 }
	k := Key{"c1", "sentry"}
	m.Want([]Key{k})
	p := f.next(t)
	p.write(t, readWait(t))
	e, _ := waitFor(t, m, k, Waiting)
	if !strings.HasPrefix(e.URL, "https://mcp.sentry.dev/oauth/authorize?") || !strings.HasSuffix(e.URL, "state=S1") {
		t.Fatalf("URL %q", e.URL)
	}
	if !e.Expires.Equal(t0.Add(LoginWait)) {
		t.Fatalf("Expires %v, want %v", e.Expires, t0.Add(LoginWait))
	}
}

func TestManagerURLSplitAcrossReads(t *testing.T) {
	plain := "Visit this URL to authorize:\r\n  https://a/authorize?client_id=x&redirect_uri=http%3A%2F%2Flocalhost%3A59860%2Fcallback&state=S1\r\n"
	for name, out := range map[string]string{"osc8": readWait(t), "plain": plain} {
		t.Run(name, func(t *testing.T) {
			m, f := newTestManager(t)
			k := Key{"c1", "sentry"}
			m.Want([]Key{k})
			p := f.next(t)
			i := strings.Index(out, "client_id")
			p.write(t, out[:i])
			p.write(t, out[i:])
			p.exit(t, "", 1)
			_, seen := waitFor(t, m, k, Failed)
			var urls []string
			for _, e := range seen {
				if e.Kind == Waiting {
					urls = append(urls, e.URL)
				}
			}
			if len(urls) != 1 || !strings.HasSuffix(urls[0], "state=S1") {
				t.Fatalf("Waiting URLs %q", urls)
			}
		})
	}
}

func TestManagerRenewsOnTimeout(t *testing.T) {
	f := newFakeLauncher()
	m := NewManager(f.launch, f.signedIn)
	t.Cleanup(m.Close)
	var mu sync.Mutex
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	m.now = func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	k := Key{"c1", "sentry"}
	m.Want([]Key{k})
	p := f.next(t)
	p.write(t, readWait(t))
	first, _ := waitFor(t, m, k, Waiting)

	mu.Lock()
	now = now.Add(LoginWait)
	mu.Unlock()
	p.exit(t, "Couldn't complete authentication for \"sentry\": Authentication timeout\n", 1)
	p2 := f.next(t)
	if p2.key != k {
		t.Fatalf("launched %v", p2.key)
	}
	p2.write(t, strings.ReplaceAll(readWait(t), "state=S1", "state=S2"))
	second, seen := waitFor(t, m, k, Waiting)
	if !strings.HasSuffix(second.URL, "state=S2") || !second.Expires.Equal(first.Expires.Add(LoginWait)) {
		t.Fatalf("second Waiting %+v after %+v", second, first)
	}
	for _, e := range seen {
		if e.Kind == Failed {
			t.Fatalf("Failed on renewal: %+v", e)
		}
	}
	if err := m.Paste(k, "http://127.0.0.1:59860/callback?code=c&state=S1"); err == nil {
		t.Fatal("paste for the link before renewal accepted")
	}
}

func TestManagerNoRenewOnOtherError(t *testing.T) {
	m, f := newTestManager(t)
	k := Key{"c1", "x"}
	m.Want([]Key{k})
	p := f.next(t)
	p.exit(t, "\x1b[31mNo MCP server named \"x\". Run `claude mcp list`.\x1b[0m\n", 1)
	e, _ := waitFor(t, m, k, Failed)
	if e.Err != "No MCP server named \"x\". Run `claude mcp list`." {
		t.Fatalf("Err %q", e.Err)
	}
	m.Close()
	if n := f.launches(k); n != 1 {
		t.Fatalf("launched %d times", n)
	}
}

func TestManagerSignedInByToken(t *testing.T) {
	m, f := newTestManager(t)
	yes, no := Key{"c1", "yes"}, Key{"c1", "no"}
	m.Want([]Key{yes, no})
	procs := map[Key]*fakeProc{}
	for range 2 {
		p := f.next(t)
		procs[p.key] = p
	}
	f.setToken(yes)
	procs[yes].exit(t, readWait(t), 0)
	waitFor(t, m, yes, SignedIn)
	procs[no].exit(t, readWait(t), 0)
	e, _ := waitFor(t, m, no, Failed)
	if e.Err == "" {
		t.Fatal("Failed without Err")
	}
	// Wanted again, the key signed in here stays signed in.
	m.Want([]Key{yes})
	if e := nextEvent(t, m); e.Key != yes || e.Kind != SignedIn {
		t.Fatalf("%+v, want SignedIn", e)
	}
	m.Close()
	if n := f.launches(yes); n != 1 {
		t.Fatalf("launched %d times", n)
	}
}

// A token found before the first login of a key (one made elsewhere, or
// kept from the server's old address) is not reported as this sign-in, and
// no login is started: it would revoke the token.
func TestManagerHasTokenBeforeLaunch(t *testing.T) {
	m, f := newTestManager(t)
	k := Key{"c1", "sentry"}
	f.setToken(k)
	m.Want([]Key{k})
	if e := nextEvent(t, m); e.Key != k || e.Kind != HasToken {
		t.Fatalf("%+v, want HasToken", e)
	}
	m.Close()
	if n := f.launches(k); n != 0 {
		t.Fatalf("launched %d times", n)
	}
}

func TestManagerConnector(t *testing.T) {
	m, f := newTestManager(t)
	ks := keys(MaxRunning + 1)
	conn := ks[0]
	m.Want(ks)
	var cp *fakeProc
	for range MaxRunning {
		if p := f.next(t); p.key == conn {
			cp = p
		}
	}
	cp.exit(t, "Visit https://claude.ai/connect/x\nOnce authorized on claude.ai, the connector will be available the next time you start Claude Code.\n", 0)
	e, _ := waitFor(t, m, conn, Connector)
	if e.URL != "https://claude.ai/connect/x" {
		t.Fatalf("URL %q", e.URL)
	}
	if p := f.next(t); p.key != ks[MaxRunning] {
		t.Fatalf("launched %v, want %v", p.key, ks[MaxRunning])
	}
	m.Close()
	if n := f.launches(conn); n != 1 {
		t.Fatalf("connector launched %d times", n)
	}
}

func TestManagerConnectorByName(t *testing.T) {
	m, f := newTestManager(t)
	ok, bad := Key{"c1", "claude.ai X"}, Key{"c2", "claude.ai X"}
	m.Want([]Key{ok, bad})
	procs := map[Key]*fakeProc{}
	for range 2 {
		p := f.next(t)
		procs[p.key] = p
	}
	procs[ok].exit(t, "Visit https://claude.ai/connect/x\n", 0)
	e, _ := waitFor(t, m, ok, Connector)
	if e.URL != "https://claude.ai/connect/x" {
		t.Fatalf("URL %q", e.URL)
	}
	procs[bad].exit(t, "Couldn't complete authentication for \"claude.ai X\": no access\n", 1)
	e, _ = waitFor(t, m, bad, Failed)
	if e.Err != "Couldn't complete authentication for \"claude.ai X\": no access" {
		t.Fatalf("Err %q", e.Err)
	}
}

func TestManagerFailedText(t *testing.T) {
	m, f := newTestManager(t)
	ks := keys(3)
	m.Want(ks)
	procs := map[Key]*fakeProc{}
	for range 3 {
		p := f.next(t)
		procs[p.key] = p
	}
	procs[ks[0]].exit(t, "Couldn't complete authentication for \"s1\": denied\n", 0)
	procs[ks[1]].exit(t, readWait(t)+"Done\n", 0)
	procs[ks[2]].exit(t, "", 1)
	got := map[Key]string{}
	for len(got) < 3 {
		if e := nextEvent(t, m); e.Kind == Failed {
			got[e.Key] = e.Err
		}
	}
	want := map[Key]string{
		ks[0]: "Couldn't complete authentication for \"s1\": denied",
		ks[1]: "the login ended without storing a token",
		ks[2]: "exit status 1",
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%v Err %q, want %q", k, got[k], w)
		}
	}
}

func TestManagerWantStopsOthers(t *testing.T) {
	m, f := newTestManager(t)
	a, b := Key{"c1", "a"}, Key{"c2", "b"}
	m.Want([]Key{a, b})
	procs := map[Key]*fakeProc{}
	for range 2 {
		p := f.next(t)
		procs[p.key] = p
	}
	m.Want([]Key{a})
	select {
	case <-procs[b].ctx.Done():
	case <-time.After(guard):
		t.Fatal("b's ctx not cancelled")
	}
	if procs[a].ctx.Err() != nil {
		t.Fatal("a's ctx cancelled")
	}
	m.Close()
	if n := f.launches(a); n != 1 {
		t.Fatalf("a launched %d times", n)
	}
}

// A key left out of Want stops without an event: the next event is the
// one a later call makes.
func TestManagerWantDropIsSilent(t *testing.T) {
	m, f := newTestManager(t)
	a, b := Key{"c1", "a"}, Key{"c2", "b"}
	m.Want([]Key{a, b})
	procs := map[Key]*fakeProc{}
	for range 2 {
		p := f.next(t)
		procs[p.key] = p
	}
	for range 2 {
		if e := nextEvent(t, m); e.Kind != Starting {
			t.Fatalf("%+v", e)
		}
	}
	m.Want([]Key{a})
	select {
	case <-procs[b].waited:
	case <-time.After(guard):
		t.Fatal("b's login not ended")
	}
	m.Skip(a)
	if e := nextEvent(t, m); e.Key != a || e.Kind != Skipped {
		t.Fatalf("%+v, want a Skipped", e)
	}
}

func TestManagerSkip(t *testing.T) {
	m, f := newTestManager(t)
	ks := keys(MaxRunning + 1)
	m.Want(ks)
	var first *fakeProc
	for range MaxRunning {
		if p := f.next(t); p.key == ks[0] {
			first = p
		}
	}
	// A link line not yet ended: the Manager reads it at EOF, after Skip.
	first.write(t, "Visit https://a/authorize?redirect_uri=http%3A%2F%2Flocalhost%3A1%2Fcallback&state=S1")
	m.Skip(ks[0])
	waitFor(t, m, ks[0], Skipped)
	select {
	case <-first.ctx.Done():
	default:
		t.Fatal("skipped login still running")
	}
	if p := f.next(t); p.key != ks[MaxRunning] {
		t.Fatalf("launched %v", p.key)
	}
	// The 7th starts only after the skipped login has ended, so any event
	// of the skipped key would come before the 7th's Starting.
	_, seen := waitFor(t, m, ks[MaxRunning], Starting)
	for _, e := range seen {
		if e.Key == ks[0] {
			t.Fatalf("event after Skipped: %+v", e)
		}
	}
	if err := m.Paste(ks[0], "http://127.0.0.1:1/callback?code=c&state=S1"); err == nil {
		t.Fatal("paste accepted for a skipped key")
	}
}

func TestManagerPasteChecksRow(t *testing.T) {
	got := make(chan url.Values, 10)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got <- r.URL.Query()
		http.Redirect(w, r, "https://example.com/signed-in", http.StatusFound)
	}))
	defer srv.Close()
	su, _ := url.Parse(srv.URL)
	port := su.Port()

	m, f := newTestManager(t)
	k, other := Key{"c1", "sentry"}, Key{"c2", "sentry"}
	m.Want([]Key{k, other})
	procs := map[Key]*fakeProc{}
	for range 2 {
		p := f.next(t)
		procs[p.key] = p
	}
	if err := m.Paste(k, "http://127.0.0.1:"+port+"/callback?code=c&state=S1"); err == nil {
		t.Fatal("paste accepted before the link was shown")
	}
	procs[k].write(t, strings.ReplaceAll(readWait(t), "59860", port))
	waitFor(t, m, k, Waiting)

	if err := m.Paste(k, "http://127.0.0.1:59861/callback?code=c&state=S1"); err == nil {
		t.Fatal("another port accepted")
	}
	if err := m.Paste(k, "http://127.0.0.1:"+port+"/callback?code=c&state=S0"); err == nil {
		t.Fatal("another state accepted")
	}
	if err := m.Paste(k, "abc123"); err == nil {
		t.Fatal("a non-callback line accepted")
	}
	if err := m.Paste(other, "http://127.0.0.1:"+port+"/callback?code=c&state=S1"); err == nil {
		t.Fatal("paste accepted for a key not Waiting")
	}
	if len(got) != 0 {
		t.Fatalf("delivered %v", <-got)
	}
	if err := m.Paste(k, "http://127.0.0.1:"+port+"/callback?code=c1&state=S1"); err != nil {
		t.Fatal(err)
	}
	if q := <-got; q.Get("code") != "c1" || q.Get("state") != "S1" {
		t.Fatalf("callback got %v", q)
	}
}

func TestManagerCloseKillsAll(t *testing.T) {
	m, f := newTestManager(t)
	ks := keys(MaxRunning + 2)
	m.Want(ks)
	var procs []*fakeProc
	for range MaxRunning {
		procs = append(procs, f.next(t))
	}
	m.Close()
	for _, p := range procs {
		if p.ctx.Err() == nil {
			t.Fatalf("%v not cancelled", p.key)
		}
		select {
		case <-p.waited:
		default:
			t.Fatalf("Close returned before %v's Wait", p.key)
		}
	}
	for range m.Events() {
	}
	if f.launches(ks[MaxRunning]) != 0 {
		t.Fatal("a queued key was launched")
	}
	m.Want(ks)
	m.Skip(ks[0])
	if err := m.Paste(ks[0], "http://127.0.0.1:1/callback?code=c&state=s"); err == nil {
		t.Fatal("Paste after Close")
	}
	m.Close()
}

func TestManagerEventsNeverBlock(t *testing.T) {
	m, f := newTestManager(t)
	ks := keys(20)
	m.Want(ks)
	for range ks {
		p := f.next(t)
		p.exit(t, "boom\n", 1)
	}
	done := make(chan struct{})
	go func() { m.Close(); close(done) }()
	select {
	case <-done:
	case <-time.After(guard):
		t.Fatal("Close blocked")
	}
}

func TestManagerLaunchError(t *testing.T) {
	m := NewManager(func(context.Context, Key) (Proc, error) {
		return nil, errors.New("claude not found")
	}, func(string) (map[string]bool, error) { return nil, nil })
	t.Cleanup(m.Close)
	k := Key{"c1", "s"}
	m.Want([]Key{k})
	e, _ := waitFor(t, m, k, Failed)
	if e.Err != "claude not found" {
		t.Fatalf("Err %q", e.Err)
	}
}

func TestManagerQuickTimeoutsEnd(t *testing.T) {
	f := newFakeLauncher()
	m := NewManager(f.launch, f.signedIn)
	t.Cleanup(m.Close)
	t0 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	m.now = func() time.Time { return t0 } // every launch ends at once
	k := Key{"c1", "sentry"}
	m.Want([]Key{k})
	line := "Couldn't complete authentication for \"sentry\": Authentication timeout"
	stop, driven := make(chan struct{}), make(chan struct{})
	go func() { // ends every launch with a timeout
		defer close(driven)
		for {
			select {
			case p := <-f.procs:
				if f.launches(k) > 5 {
					continue // leave it waiting, so the test fails instead of spinning
				}
				_, _ = p.w.Write([]byte(line + "\n"))
				p.w.Close()
				p.end <- errors.New("exit status 1")
			case <-stop:
				return
			}
		}
	}()
	e, _ := waitFor(t, m, k, Failed)
	close(stop)
	<-driven
	if e.Err != line {
		t.Fatalf("Err %q", e.Err)
	}
	m.Close()
	if n := f.launches(k); n != 3 {
		t.Fatalf("launched %d times, want 3", n)
	}
}

func TestManagerRenewalChecksTokenFirst(t *testing.T) {
	f := newFakeLauncher()
	k := Key{"c1", "sentry"}
	var mu sync.Mutex
	calls := 0
	// 1: before the first start, 2: after its exit, 3: before the renewal.
	m := NewManager(f.launch, func(string) (map[string]bool, error) {
		mu.Lock()
		defer mu.Unlock()
		calls++
		return map[string]bool{k.Server: calls >= 3}, nil
	})
	t.Cleanup(m.Close)
	m.Want([]Key{k})
	f.next(t).exit(t, "Couldn't complete authentication for \"sentry\": Authentication timeout\n", 1)
	waitFor(t, m, k, SignedIn)
	m.Close()
	if n := f.launches(k); n != 1 {
		t.Fatalf("launched %d times", n)
	}
}

func TestManagerTokenReadError(t *testing.T) {
	m, f := newTestManager(t)
	f.setErr(errors.New("bad json"))
	before := Key{"c1", "s1"}
	m.Want([]Key{before})
	e, _ := waitFor(t, m, before, Failed)
	if e.Err != "could not read the account's sign-ins: bad json" {
		t.Fatalf("Err %q", e.Err)
	}

	f.setErr(nil)
	after := Key{"c1", "s2"}
	m.Want([]Key{after})
	p := f.next(t)
	f.setErr(errors.New("bad json"))
	p.exit(t, "Couldn't complete authentication for \"s2\": Authentication timeout\n", 1)
	e, _ = waitFor(t, m, after, Failed)
	if e.Err != "could not read the account's sign-ins: bad json" {
		t.Fatalf("Err %q", e.Err)
	}
	m.Close()
	if n, a := f.launches(before), f.launches(after); n != 0 || a != 1 {
		t.Fatalf("launched %d and %d times", n, a)
	}
}

func TestManagerLongTimeoutResetsQuickCount(t *testing.T) {
	f := newFakeLauncher()
	m := NewManager(f.launch, f.signedIn)
	t.Cleanup(m.Close)
	var mu sync.Mutex
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	m.now = func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	k := Key{"c1", "sentry"}
	m.Want([]Key{k})
	// quick, quick, long (resets), quick, quick: still renewing.
	for i := range 5 {
		p := f.next(t)
		if i == 2 {
			mu.Lock()
			now = now.Add(LoginWait)
			mu.Unlock()
		}
		p.exit(t, "Couldn't complete authentication for \"sentry\": Authentication timeout\n", 1)
	}
	if p := f.next(t); p.key != k {
		t.Fatalf("launched %v", p.key)
	}
}
