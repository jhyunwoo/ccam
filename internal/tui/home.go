package tui

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/jhyunwoo/ccam/internal/homesync"
)

// HomeOffer is what ~/.claude gained for the accounts, as the dashboard
// offers it (a *homesync.Plan).
type HomeOffer interface {
	Lines() []homesync.Line
	Accounts() []string
	// First reports whether ccam had no record of ~/.claude yet.
	First() bool
}

// homeQuiet is how long the offer, which opens by itself, ignores keys: a
// key typed for the Accounts tab (enter, a digit) must not answer it.
const homeQuiet = 500 * time.Millisecond

// homeMsg is the result of the check the dashboard starts when it opens.
type homeMsg struct {
	offer HomeOffer
	err   error
}

func (d *Dashboard) checkHome() tea.Msg {
	o, err := d.be.HomeChanges()
	return homeMsg{offer: o, err: err}
}

func (d *Dashboard) gotHome(msg homeMsg) {
	if msg.err != nil {
		d.notice = notice{text: "could not check ~/.claude: " + msg.err.Error(), err: true}
		return
	}
	d.homeOffer = msg.offer
	d.offerHome()
}

// offerHome opens the offer once no dialog is open and nothing is busy;
// it is offered once per dashboard.
func (d *Dashboard) offerHome() {
	if d.homeOffer == nil || d.dlg != nil || d.busy != "" {
		return
	}
	d.dlg, d.homeOffer = d.homeDialog(d.homeOffer), nil
}

// homeDialog asks whether to copy what ~/.claude gained into every
// account. esc closes it with nothing noted, so it is asked again next time.
func (d *Dashboard) homeDialog(o HomeOffer) dialog {
	title, intro := "~/.claude changed", "Since ccam last looked, ~/.claude gained:"
	if o.First() {
		title, intro = "Copy from ~/.claude", "~/.claude has what the accounts lack:"
	}
	lines := o.Lines()
	w := 0
	for _, l := range lines {
		w = max(w, ansi.StringWidth(l.Item))
	}
	body := []string{intro}
	for _, l := range lines {
		if l.Item == "" {
			body = append(body, "  "+l.Text)
		} else {
			body = append(body, "  "+padRight(l.Item, w)+"  "+l.Text)
		}
	}
	body = append(body, "Copy them into every account ("+strings.Join(o.Accounts(), ", ")+")?")
	labels := []string{"Copy into every account", "No, skip these changes"}
	return &choiceDialog{title: title, body: strings.Join(body, "\n"), labels: labels, quiet: d.now().Add(homeQuiet), onPick: func(d *Dashboard, i int) tea.Cmd {
		if i == 1 {
			d.after(nil, d.be.SkipHome(o), "skipped; ccam asks again when ~/.claude changes")
			return nil
		}
		return d.run("Copying from ~/.claude…", func() doneMsg {
			r, err := d.be.ApplyHome(o)
			return doneMsg{notice: homeNotice(r), err: err, extensions: true}
		})
	}}
}

// homeNotice says what ApplyHome did.
func homeNotice(r homesync.Result) string {
	text := "nothing was copied from ~/.claude"
	if len(r.Accounts) > 0 {
		text = "copied from ~/.claude into " + strings.Join(r.Accounts, ", ")
	}
	if r.Kept+r.KeptServers > 0 {
		text += "; " + homesync.KeptText(r.Kept, r.KeptServers)
	}
	if len(r.Held) > 0 {
		text += "; MCP servers wait until no session runs in " + strings.Join(r.Held, ", ")
	}
	return text
}
