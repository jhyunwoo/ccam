package signin

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
)

const (
	MaxRunning = 6
	LoginWait  = 5 * time.Minute // how long claude mcp login waits for the browser
)

// maxQuickTimeouts is how many timeouts in a row, each less than LoginWait/2
// after its start, end a sign-in Failed instead of renewing it again.
const maxQuickTimeouts = 3

// Key is one sign-in: a server of an account.
type Key struct{ Account, Server string }

// Kind is the state an Event reports.
type Kind int

const (
	Queued    Kind = iota // waits for one of the MaxRunning places
	Starting              // claude started, no link yet
	Waiting               // URL set; Expires is when claude gives up and the link is renewed
	Connector             // a claude.ai connector's link; ccam cannot see it finish
	SignedIn              // a token appeared after a login started
	Failed                // Err is the first error line
	Skipped
	HasToken // the token was there before any login of this key: none is started
)

// Event reports a new state of a sign-in.
type Event struct {
	Key
	Kind    Kind
	URL     string
	Expires time.Time
	Err     string
}

// Launch starts `claude mcp login <k.Server> --no-browser` as k.Account.
// Ending ctx must kill the process.
type Launch func(ctx context.Context, k Key) (Proc, error)

// Manager runs the sign-ins it is given, at most MaxRunning at once, renews
// a link when Claude Code gives up waiting, and reports every change as an
// Event. Its methods are safe to call from any goroutine.
type Manager struct {
	launch   Launch
	signedIn func(account string) (map[string]bool, error)
	now      func() time.Time

	mu      sync.Mutex
	closed  bool
	rows    map[Key]*row // the sign-ins queued or running
	queue   []*row       // the queued ones, in order
	running int          // places taken: goroutines not yet ended
	pending []Event      // events the pump has not sent yet
	// launched are the keys a login has been started for, so that a token
	// found before any is HasToken, not this Manager's SignedIn.
	launched map[Key]bool

	wg     sync.WaitGroup
	once   sync.Once
	wake   chan struct{}
	quit   chan struct{}
	pumped chan struct{}
	events chan Event
}

// row is one sign-in while it is queued or running. A key that is stopped
// and wanted again gets a new row, so the old goroutine can tell it is stale.
type row struct {
	key    Key
	ctx    context.Context
	cancel context.CancelFunc // nil while queued
	kind   Kind
	url    string
}

// NewManager returns a Manager that starts logins with launch and asks
// signedIn which servers of an account have a stored token. signedIn is
// called before every start and after every exit, from the login goroutines.
// When it fails, the sign-in ends Failed and no login is started: a login
// revokes the server's token, so it must never run on a guess.
func NewManager(launch Launch, signedIn func(account string) (map[string]bool, error)) *Manager {
	m := &Manager{
		launch:   launch,
		signedIn: signedIn,
		now:      time.Now,
		rows:     map[Key]*row{},
		launched: map[Key]bool{},
		wake:     make(chan struct{}, 1),
		quit:     make(chan struct{}),
		pumped:   make(chan struct{}),
		events:   make(chan Event),
	}
	go m.pump()
	return m
}

// Want makes keys the sign-ins to run: it starts the ones not queued or
// running (those past MaxRunning are Queued) and stops the rest without an
// event. A key whose login has ended (signed in, has a token, failed,
// connector, skipped) is started again.
func (m *Manager) Want(keys []Key) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return
	}
	want := make(map[Key]bool, len(keys))
	for _, k := range keys {
		want[k] = true
	}
	for k, r := range m.rows {
		if !want[k] {
			m.stop(r)
		}
	}
	var added []*row
	for _, k := range keys {
		if m.rows[k] == nil {
			r := &row{key: k, kind: Queued}
			m.rows[k] = r
			m.queue = append(m.queue, r)
			added = append(added, r)
		}
	}
	m.fill()
	for _, r := range added {
		if r.kind == Queued {
			m.emit(Event{Key: r.key, Kind: Queued})
		}
	}
}

// Skip stops k's login if it is queued or running, and reports k Skipped.
// The place is free once the login process has ended.
func (m *Manager) Skip(k Key) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return
	}
	if r := m.rows[k]; r != nil {
		m.stop(r)
	}
	m.emit(Event{Key: k, Kind: Skipped})
}

// Paste delivers line, the address the browser showed after approving, to
// k's login. It delivers nothing unless k is Waiting and line is a callback
// address for k's current link (same port and state).
func (m *Manager) Paste(k Key, line string) error {
	m.mu.Lock()
	closed := m.closed
	authURL := ""
	if r := m.rows[k]; r != nil && r.kind == Waiting {
		authURL = r.url
	}
	m.mu.Unlock()
	if closed {
		return errors.New("the sign-ins have stopped")
	}
	if authURL == "" {
		return fmt.Errorf("the sign-in to %s for %s is not waiting for the browser", k.Server, k.Account)
	}
	cb, ok := CallbackURL(line)
	if !ok {
		return errors.New("not a redirect URL; paste the whole address the browser shows after approving (http://localhost:<port>/callback?code=...&state=...)")
	}
	if !MatchesLink(cb, authURL) {
		return errors.New("this redirect URL belongs to another sign-in or an expired link")
	}
	return Deliver(cb)
}

// Events returns the events in the order they happened. It is closed by
// Close; events not received by then are dropped.
func (m *Manager) Events() <-chan Event { return m.events }

// Close kills every login, waits until each has ended, and closes Events.
// Calls after Close do nothing.
func (m *Manager) Close() {
	m.once.Do(func() {
		m.mu.Lock()
		m.closed = true
		for _, r := range m.rows {
			m.stop(r)
		}
		m.mu.Unlock()
		m.wg.Wait()
		close(m.quit)
		<-m.pumped
	})
}

// stop drops r and kills its login. m.mu is held.
func (m *Manager) stop(r *row) {
	delete(m.rows, r.key)
	for i, q := range m.queue {
		if q == r {
			m.queue = append(m.queue[:i], m.queue[i+1:]...)
			break
		}
	}
	if r.cancel != nil {
		r.cancel()
	}
}

// fill starts queued rows while places are free. m.mu is held.
func (m *Manager) fill() {
	for !m.closed && m.running < MaxRunning && len(m.queue) > 0 {
		r := m.queue[0]
		m.queue = m.queue[1:]
		r.ctx, r.cancel = context.WithCancel(context.Background())
		r.kind = Starting
		m.running++
		m.wg.Add(1)
		go m.run(r)
	}
}

// run runs r's login, again each time Claude Code gives up waiting, then
// frees r's place.
func (m *Manager) run(r *row) {
	defer m.wg.Done()
	defer r.cancel()
	m.finish(r, m.login(r))
}

// login returns the event r ends with, or nil when r was stopped.
func (m *Manager) login(r *row) *Event {
	k := r.key
	quick := 0
	for {
		if done := m.tokenCheck(k); done != nil {
			m.mu.Lock()
			if done.Kind == SignedIn && !m.launched[k] {
				done.Kind = HasToken
			}
			m.mu.Unlock()
			return done
		}
		start := m.now()
		if !m.update(r, Event{Key: k, Kind: Starting}) {
			return nil
		}
		p, err := m.launch(r.ctx, k)
		if err != nil {
			if r.ctx.Err() != nil {
				return nil
			}
			return &Event{Key: k, Kind: Failed, Err: err.Error()}
		}
		m.mu.Lock()
		m.launched[k] = true
		m.mu.Unlock()
		out := m.read(r, p.Output(), start)
		waitErr := p.Wait()
		if r.ctx.Err() != nil {
			return nil
		}
		if done := m.tokenCheck(k); done != nil {
			return done
		}
		switch {
		case (IsConnectorName(k.Server) || IsConnector(out)) && AuthURL(out) != "":
			return &Event{Key: k, Kind: Connector, URL: AuthURL(out)}
		case TimedOut(out):
			// A timeout long before LoginWait is no real wait for the
			// browser; renewing it again and again would spin.
			if m.now().Sub(start) < LoginWait/2 {
				quick++
			} else {
				quick = 0
			}
			if quick < maxQuickTimeouts {
				continue
			}
		}
		// After exit 0 the last line is no error, unless it says so.
		msg := ErrorLine(out)
		switch {
		case waitErr == nil && !strings.HasPrefix(msg, "Couldn't complete authentication"):
			msg = "the login ended without storing a token"
		case msg == "":
			msg = waitErr.Error()
		}
		return &Event{Key: k, Kind: Failed, Err: msg}
	}
}

// tokenCheck returns SignedIn when k has a stored token, Failed when that
// cannot be read, and nil when k has no token. login makes a SignedIn found
// before k's first launch HasToken.
func (m *Manager) tokenCheck(k Key) *Event {
	tokens, err := m.signedIn(k.Account)
	if err != nil {
		return &Event{Key: k, Kind: Failed, Err: "could not read the account's sign-ins: " + err.Error()}
	}
	if tokens[k.Server] {
		return &Event{Key: k, Kind: SignedIn}
	}
	return nil
}

// read reads the login's output to its end and reports the first link in it,
// as soon as the line holding it is complete.
func (m *Manager) read(r *row, out io.Reader, start time.Time) []byte {
	var buf []byte
	chunk := make([]byte, 4096)
	sent := false
	for {
		n, err := out.Read(chunk)
		buf = append(buf, chunk[:n]...)
		if !sent {
			lines := buf
			if err == nil {
				lines = buf[:bytes.LastIndexByte(buf, '\n')+1]
			}
			if u := AuthURL(lines); u != "" {
				sent = true
				e := Event{Key: r.key, Kind: Waiting, URL: u, Expires: start.Add(LoginWait)}
				if IsConnectorName(r.key.Server) || IsConnector(buf) {
					e.Kind, e.Expires = Connector, time.Time{}
				}
				m.update(r, e)
			}
		}
		if err != nil {
			return buf
		}
	}
}

// update sets r's state to e and reports it, unless r was stopped.
func (m *Manager) update(r *row, e Event) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.rows[r.key] != r {
		return false
	}
	r.kind, r.url = e.Kind, e.URL
	m.emit(e)
	return true
}

// finish frees r's place, reports e unless r was stopped or e repeats the
// Connector link already reported, and starts the next queued row.
func (m *Manager) finish(r *row, e *Event) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.running--
	if m.rows[r.key] == r {
		delete(m.rows, r.key)
		if e != nil && (e.Kind != Connector || r.kind != Connector) {
			m.emit(*e)
		}
	}
	m.fill()
}

// emit queues e for the pump. m.mu is held.
func (m *Manager) emit(e Event) {
	m.pending = append(m.pending, e)
	select {
	case m.wake <- struct{}{}:
	default:
	}
}

// pump sends the queued events, so a slow receiver never blocks the Manager.
func (m *Manager) pump() {
	defer close(m.pumped)
	defer close(m.events)
	for {
		select {
		case <-m.wake:
		case <-m.quit:
			return
		}
		m.mu.Lock()
		batch := m.pending
		m.pending = nil
		m.mu.Unlock()
		for _, e := range batch {
			select {
			case m.events <- e:
			case <-m.quit:
				return
			}
		}
	}
}
