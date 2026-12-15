package tui

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/jhyunwoo/ccam/internal/signin"
)

const (
	signAccountMax = 16
	signServerMax  = 28
	signServerMin  = 8
	signLinkMin    = 10
	remoteHint     = "On a remote machine, press p and paste the address from the browser after approving."
)

// signinsTab is the Sign-ins tab: the answers of the latest check of every
// account, the sign-ins they make, and the last event of each sign-in.
type signinsTab struct {
	gen    int                    // numbers the checks: only the newest one's answers count
	asked  int                    // accounts the current check asks
	found  map[string]SignInFound // the current check's answers, by account
	done   []string               // accounts in the order they answered
	keys   []signin.Key           // the rows, by account then server
	remote bool
	// events is each sign-in's last event. A check keeps them: a sign-in
	// that runs on sends no new event when it is wanted again.
	events    map[signin.Key]signin.Event
	opened    map[signin.Key]bool // connector links opened with enter
	renewing  map[signin.Key]bool // started again after its link expired
	ch        <-chan signin.Event
	listening bool // ch is being received
	ticking   bool // the one-second redraw runs
}

type (
	signInCheckMsg struct {
		gen     int
		account string
		found   SignInFound
	}
	signInEventMsg struct{ ev signin.Event }
	signInTickMsg  struct{}
)

func (s *signinsTab) checking() bool { return len(s.found) < s.asked }

// waiting reports a link waiting for the browser.
func (s *signinsTab) waiting() bool {
	for _, e := range s.events {
		if e.Kind == signin.Waiting {
			return true
		}
	}
	return false
}

// listen receives the next event; it ends when the channel is closed.
func (s *signinsTab) listen() tea.Cmd {
	if s.ch == nil {
		return nil
	}
	ch := s.ch
	return func() tea.Msg {
		ev, ok := <-ch
		if !ok {
			return nil
		}
		return signInEventMsg{ev}
	}
}

// signInKeys are the sign-ins of the answers, by account then server. A
// claude.ai connector is one sign-in per Claude account, so the accounts
// that share one (the same UUID) get one row, under the first account.
func signInKeys(found map[string]SignInFound) []signin.Key {
	var keys []signin.Key
	seen := map[[2]string]bool{}
	for _, a := range slices.Sorted(maps.Keys(found)) {
		f := found[a]
		for _, server := range slices.Sorted(slices.Values(f.Servers)) {
			if signin.IsConnectorName(server) && f.UUID != "" {
				if seen[[2]string{f.UUID, server}] {
					continue
				}
				seen[[2]string{f.UUID, server}] = true
			}
			keys = append(keys, signin.Key{Account: a, Server: server})
		}
	}
	return keys
}

// checkSignIns asks every account at once which servers need a sign-in,
// and starts receiving the sign-ins' events the first time.
func (d *Dashboard) checkSignIns() tea.Cmd {
	s := &d.signins
	s.gen++
	s.asked, s.found, s.done, s.keys = len(d.cfg.Profiles), map[string]SignInFound{}, nil, nil
	s.remote = d.be.Remote()
	if s.events == nil {
		s.events, s.opened, s.renewing = map[signin.Key]signin.Event{}, map[signin.Key]bool{}, map[signin.Key]bool{}
	}
	cmds := []tea.Cmd{d.tick()}
	gen := s.gen
	for _, p := range d.cfg.Profiles {
		name := p.Name
		cmds = append(cmds, func() tea.Msg { return signInCheckMsg{gen, name, d.be.SignInCheck(name)} })
	}
	if s.asked == 0 {
		d.wantSignIns()
	}
	if !s.listening {
		if s.ch = d.be.SignInEvents(); s.ch != nil {
			s.listening = true
			cmds = append(cmds, s.listen())
		}
	}
	return tea.Batch(cmds...)
}

// signInChecked takes an account's answer; the last one starts the sign-ins.
func (d *Dashboard) signInChecked(msg signInCheckMsg) {
	s := &d.signins
	if msg.gen != s.gen {
		return
	}
	s.found[msg.account] = msg.found
	s.done = append(s.done, msg.account)
	s.keys = signInKeys(s.found)
	if !s.checking() {
		d.wantSignIns()
	}
}

// wantSignIns runs the sign-ins of the finished check and forgets the rest.
func (d *Dashboard) wantSignIns() {
	s := &d.signins
	want := map[signin.Key]bool{}
	for _, k := range s.keys {
		want[k] = true
	}
	maps.DeleteFunc(s.events, func(k signin.Key, _ signin.Event) bool { return !want[k] })
	maps.DeleteFunc(s.opened, func(k signin.Key, _ bool) bool { return !want[k] })
	maps.DeleteFunc(s.renewing, func(k signin.Key, _ bool) bool { return !want[k] })
	d.be.SignInWant(s.keys)
	d.cursor[tabSignIns] = max(0, min(d.cursor[tabSignIns], len(s.keys)-1))
}

// dropSignIns forgets the answers of accounts no longer in the config
// (removed or renamed) and stops their sign-ins. Only a finished check's
// keys are every sign-in, so before one has finished nothing is stopped,
// and the Manager hears of it only when a key goes: Want starts the ended
// sign-ins again.
func (d *Dashboard) dropSignIns() {
	s := &d.signins
	if s.gen == 0 || s.checking() {
		return
	}
	n := len(s.found)
	maps.DeleteFunc(s.found, func(a string, _ SignInFound) bool { _, ok := d.cfg.Find(a); return !ok })
	if len(s.found) == n {
		return
	}
	s.asked -= n - len(s.found)
	s.done = slices.DeleteFunc(s.done, func(a string) bool { _, ok := s.found[a]; return !ok })
	keys := signInKeys(s.found)
	if slices.Equal(keys, s.keys) {
		return
	}
	s.keys = keys
	d.wantSignIns()
}

// signInEvent records ev and waits for the next one. Between checks, an
// event of a sign-in the last check dropped (sent before it was stopped)
// is let go.
func (d *Dashboard) signInEvent(ev signin.Event) tea.Cmd {
	s := &d.signins
	if s.checking() || slices.Contains(s.keys, ev.Key) {
		// A start right after a waiting link (or after such a start, when
		// the renewal timed out before showing one) renews the link.
		prev := s.events[ev.Key].Kind
		s.renewing[ev.Key] = ev.Kind == signin.Starting && (prev == signin.Waiting || prev == signin.Starting && s.renewing[ev.Key])
		s.events[ev.Key] = ev
		delete(s.opened, ev.Key) // a new link has not been opened
	}
	return tea.Batch(s.listen(), d.secondTick())
}

// secondTick redraws each second while a link waits, so that its time left
// counts down; one chain at a time. Like tick, tickEvery 0 (tests) stops it.
func (d *Dashboard) secondTick() tea.Cmd {
	s := &d.signins
	if s.ticking || d.tickEvery == 0 || !s.waiting() {
		return nil
	}
	s.ticking = true
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return signInTickMsg{} })
}

// signInState is a row's state as the tab shows it.
func (d *Dashboard) signInState(k signin.Key) string {
	ev, ok := d.signins.events[k]
	if !ok {
		return "starting…"
	}
	switch ev.Kind {
	case signin.Queued:
		return "queued"
	case signin.Starting:
		if d.signins.renewing[k] {
			return "renewing link…"
		}
	case signin.Waiting:
		left := max(0, ev.Expires.Sub(d.now()))
		secs := int((left + time.Second - 1) / time.Second)
		return fmt.Sprintf("waiting %d:%02d", secs/60, secs%60)
	case signin.Connector:
		if d.signins.opened[k] {
			return "opened"
		}
		return "open link"
	case signin.SignedIn:
		return "✓ signed in"
	case signin.HasToken:
		return "has a token already; sign in again with /mcp in Claude Code"
	case signin.Skipped:
		return "skipped"
	}
	return "starting…"
}

// signinsView is a row for each sign-in (its account, server, link and
// state), then a line for each account that could not be checked.
func (d *Dashboard) signinsView(w int) ([]string, int) {
	t := d.theme
	s := &d.signins
	var failed []string
	for _, a := range slices.Sorted(maps.Keys(s.found)) {
		if s.found[a].Err != nil {
			failed = append(failed, a)
		}
	}
	var out []string
	if s.remote && len(s.keys) > 0 {
		for _, l := range wrap(remoteHint, w-2) {
			out = append(out, " "+t.dim().Render(l))
		}
		out = append(out, "")
	}
	if s.checking() {
		line := " " + t.accent().Render(spinner[d.frame%len(spinner)]) + " Checking " + plural(s.asked, "account") + "…"
		if len(s.done) > 0 {
			line += t.dim().Render("  (" + strings.Join(s.done, " done, ") + " done)")
		}
		out = append(out, line, "")
	} else if len(s.keys) == 0 && len(failed) == 0 {
		return append(out, " Every account is signed in to every MCP server it loads."), -1
	}

	accW, srvW, stW := 0, 0, 0
	states := make([]string, len(s.keys))
	for i, k := range s.keys {
		states[i] = d.signInState(k)
		accW = max(accW, ansi.StringWidth(k.Account))
		srvW = max(srvW, ansi.StringWidth(k.Server))
		if s.events[k].Kind != signin.HasToken { // spans the link column too
			stW = max(stW, ansi.StringWidth(states[i]))
		}
	}
	for _, a := range failed {
		accW = max(accW, ansi.StringWidth(a))
	}
	accW, srvW = min(accW, signAccountMax), min(srvW, signServerMax)
	// The link takes the rest; the server column gives way to it first.
	linkW := w - 4 - accW - 2 - srvW - 2 - 2 - stW
	if short := signLinkMin - linkW; short > 0 {
		cut := min(short, max(0, srvW-signServerMin))
		srvW, linkW = srvW-cut, linkW+cut
	}
	linkW = max(1, linkW)

	cur := -1
	for i, k := range s.keys {
		mark := "  "
		if i == d.cursor[tabSignIns] {
			mark, cur = t.accent().Render(symCursor)+" ", len(out)
		}
		line := " " + mark + " " + padRight(ansi.Truncate(k.Account, accW, symMore), accW) + "  " +
			padRight(ansi.Truncate(k.Server, srvW, symMore), srvW) + "  "
		ev := s.events[k]
		switch ev.Kind {
		case signin.Failed:
			out = append(out, line+t.error().Render(ansi.Truncate("✗ "+ev.Err, linkW+2+stW, symMore)))
			continue
		case signin.HasToken:
			out = append(out, line+t.dim().Render(ansi.Truncate(states[i], linkW+2+stW, symMore)))
			continue
		}
		link := ""
		if ev.URL != "" && (ev.Kind == signin.Waiting || ev.Kind == signin.Connector) {
			link = ansi.SetHyperlink(ev.URL) + ansi.Truncate(ev.URL, linkW, symMore) + ansi.ResetHyperlink()
		}
		state := t.dim().Render(states[i])
		switch ev.Kind {
		case signin.SignedIn:
			state = t.success().Render(states[i])
		case signin.Waiting:
			state = t.accent().Render(states[i])
		}
		out = append(out, line+padRight(link, linkW)+"  "+state)
		if ev.Kind == signin.Connector {
			email := cmp.Or(s.found[k.Account].Email, k.Account+"'s Claude account")
			out = append(out, strings.Repeat(" ", 4+accW+2)+t.dim().Render(ansi.Truncate("sign in to claude.ai as "+email+" first", w-6-accW, symMore)))
		}
	}
	if len(out) > 0 && len(failed) > 0 && len(s.keys) > 0 {
		out = append(out, "")
	}
	for _, a := range failed {
		for _, l := range wrap(padRight(a, accW)+"  could not check: "+s.found[a].Err.Error(), w-5) {
			out = append(out, "    "+t.error().Render(l))
		}
	}
	return out, cur
}

// signinsKey: enter opens the selected link, o every waiting link, p takes
// the address the browser shows after approving, x skips the sign-in.
func (d *Dashboard) signinsKey(k tea.KeyPressMsg) tea.Cmd {
	s := &d.signins
	switch latinKey(k.String()) {
	case "o":
		return d.openAllSignIns()
	case "enter", "p", "x":
	default:
		return d.moveCursor(k)
	}
	i := d.cursor[tabSignIns]
	if i >= len(s.keys) {
		return nil
	}
	key := s.keys[i]
	ev, ok := s.events[key]
	switch latinKey(k.String()) {
	case "enter":
		if !ok || ev.URL == "" || ev.Kind != signin.Waiting && ev.Kind != signin.Connector {
			d.notice = notice{text: "this sign-in has no link to open", err: true}
			return nil
		}
		if err := d.be.OpenURL(ev.URL); err != nil {
			d.notice = notice{text: err.Error(), err: true}
			return nil
		}
		if ev.Kind == signin.Connector {
			s.opened[key] = true
		}
	case "p":
		if ev.Kind == signin.Connector || signin.IsConnectorName(key.Server) {
			d.notice = notice{text: "a claude.ai connector has no redirect URL to paste; open its link instead", err: true}
			return nil
		}
		if !ok || ev.Kind != signin.Waiting {
			d.notice = notice{text: "this sign-in is not waiting for the browser", err: true}
			return nil
		}
		d.dlg = newInputDialog("Paste the address from the browser",
			"After approving, the browser goes to a localhost address that may not load; copy it whole.",
			"", "http://localhost:…/callback?code=…&state=…",
			func(d *Dashboard, v string) (tea.Cmd, error) {
				if v == "" {
					return nil, errors.New("paste the whole address the browser shows after approving")
				}
				return d.run("Passing the address to Claude Code…", func() doneMsg {
					return doneMsg{notice: "passed the address to the sign-in of " + key.Server + " (" + key.Account + ")",
						err: d.be.SignInPaste(key, v)}
				}), nil
			})
	case "x":
		if ev.Kind != signin.SignedIn && ev.Kind != signin.HasToken {
			d.be.SignInSkip(key)
		}
	}
	return nil
}

// openAllSignIns asks, then opens every waiting link. A claude.ai
// connector's link is left out: it signs in whichever claude.ai account the
// browser has, so each one is opened on its own.
func (d *Dashboard) openAllSignIns() tea.Cmd {
	var urls []string
	for _, k := range d.signins.keys {
		if ev := d.signins.events[k]; ev.Kind == signin.Waiting && ev.URL != "" {
			urls = append(urls, ev.URL)
		}
	}
	if len(urls) == 0 {
		d.notice = notice{text: "no sign-in link is waiting", err: true}
		return nil
	}
	d.dlg = newConfirm("Open "+plural(len(urls), "sign-in link")+" in the browser?",
		"claude.ai connector links are left out: open each on its own while the browser is signed in to claude.ai as its account.",
		"Yes, open them", func(d *Dashboard) tea.Cmd {
			for _, u := range urls {
				if err := d.be.OpenURL(u); err != nil {
					d.notice = notice{text: err.Error(), err: true}
					return nil
				}
			}
			return nil
		})
	return nil
}
