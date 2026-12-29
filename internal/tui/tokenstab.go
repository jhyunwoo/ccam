package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/jhyunwoo/ccam/internal/tokens"
)

// tokensTab is the Tokens tab: the tokens of each hour, or of each day, of
// every account or of one.
type tokensTab struct {
	hours    []tokens.Hour // oldest first
	err      error
	at       time.Time // when hours were counted; zero before the first count
	counting bool
	days     bool   // a row is a day
	account  string // "" for every account
}

const (
	tokenHoursMax = 30 * 24
	tokenHoursMin = 24
	tokenDaysMin  = 7
	tokenDaysMax  = 3 * 366
)

// tokenRow is one hour or one day.
type tokenRow struct {
	at time.Time // the start of the hour, or noon of the day, in local time
	tokens.Count
}

func (r tokenRow) total() int64 { return r.Sent + r.Received }

// tokenRows is a row for every hour or day, those without a request too,
// from the current one back.
func (d *Dashboard) tokenRows() []tokenRow {
	if d.tokens.at.IsZero() {
		return nil
	}
	// start is the at of the row that holds at.
	start := func(at time.Time) time.Time { return tokens.HourOf(at).Local() }
	before := func(at time.Time) time.Time { return at.Add(-time.Hour) }
	least, most := tokenHoursMin, tokenHoursMax
	if d.tokens.days {
		start = func(at time.Time) time.Time {
			y, m, day := at.Local().Date()
			return time.Date(y, m, day, 12, 0, 0, 0, time.Local) // daylight saving may skip midnight
		}
		before = func(at time.Time) time.Time { return at.AddDate(0, 0, -1) }
		least, most = tokenDaysMin, tokenDaysMax
	}
	sums := map[int64]*tokens.Count{}
	oldest := start(d.now())
	for _, h := range d.tokens.hours {
		if d.tokens.account != "" && h.Account != d.tokens.account {
			continue
		}
		at := start(h.At)
		c := sums[at.Unix()]
		if c == nil {
			c = &tokens.Count{}
			sums[at.Unix()] = c
		}
		c.Merge(h.Count)
		if at.Before(oldest) {
			oldest = at
		}
	}
	var rows []tokenRow
	for at := start(d.now()); len(rows) < least || len(rows) < most && !at.Before(oldest); at = before(at) {
		row := tokenRow{at: at}
		if c := sums[at.Unix()]; c != nil {
			row.Count = *c
		}
		rows = append(rows, row)
	}
	return rows
}

// gotTokens takes the answer of TokenHours, and counts again when the
// config changed, or r was pressed, while it counted.
func (d *Dashboard) gotTokens(msg tokensMsg) tea.Cmd {
	d.tokens.counting, d.tokens.err = false, msg.err
	if msg.err == nil || msg.hours != nil {
		d.tokens.hours, d.tokens.at = msg.hours, d.now()
	}
	if !slices.Contains(d.tokenAccounts(), d.tokens.account) {
		d.tokens.account = "" // renamed or removed
	}
	d.cursor[tabTokens] = max(0, min(d.cursor[tabTokens], d.rowCount(tabTokens)-1))
	return d.openTab()
}

// tokenAccounts is what a goes through: every account together (""), then
// each one with tokens, in the config's order, then tokens.Unknown.
func (d *Dashboard) tokenAccounts() []string {
	has := map[string]bool{}
	for _, h := range d.tokens.hours {
		has[h.Account] = true
	}
	out := []string{""}
	for _, p := range d.cfg.Profiles {
		if has[p.Name] {
			out = append(out, p.Name)
		}
	}
	if has[tokens.Unknown] {
		out = append(out, tokens.Unknown)
	}
	return out
}

func (d *Dashboard) tokensKey(k tea.KeyPressMsg) tea.Cmd {
	switch latinKey(k.String()) {
	case "d":
		d.tokens.days = !d.tokens.days
		d.cursor[tabTokens] = 0
	case "a":
		all := d.tokenAccounts()
		d.tokens.account = all[(slices.Index(all, d.tokens.account)+1)%len(all)]
		d.cursor[tabTokens] = max(0, min(d.cursor[tabTokens], d.rowCount(tabTokens)-1))
	default:
		return d.moveCursor(k)
	}
	return nil
}

func (d *Dashboard) tokensView(w int) ([]string, int) {
	t := d.theme
	spin := t.accent().Render(spinner[d.frame%len(spinner)])
	var failed []string
	if d.tokens.err != nil {
		for _, l := range wrap(symFail+" "+d.tokens.err.Error(), w-2) {
			failed = append(failed, " "+t.error().Render(l))
		}
	}
	if d.tokens.at.IsZero() {
		if d.tokens.err != nil && !d.tokens.counting {
			return failed, -1
		}
		var out []string
		for _, l := range wrap("Counting the tokens in this computer's conversations. The first time, this reads the last 30 days.", w-4) {
			out = append(out, "   "+l)
		}
		out[0] = " " + spin + out[0][2:]
		return out, -1
	}
	if len(d.tokens.hours) == 0 && !d.tokens.counting {
		return append(failed, " No requests in the conversations on this computer."), -1
	}
	rows := d.tokenRows()
	cur := d.cursor[tabTokens]

	unit, layout := "hour", "01-02 15:04"
	if d.tokens.days {
		unit, layout = "day", "2006-01-02"
	}
	who := "all accounts"
	switch d.tokens.account {
	case "":
	case tokens.Unknown:
		who = "account not known (?)"
	default:
		who = d.tokens.account
	}
	head := " " + t.bold().Render("Tokens per "+unit) + symDot + who
	about := []string{"24h " + d.tokensSince(24), "7d " + d.tokensSince(7*24)}
	if d.tokens.counting {
		about = slices.Insert(about, 0, "counting")
	} else {
		about = append(about, "counted at "+d.tokens.at.Local().Format("15:04"))
	}
	for _, s := range about {
		if ansi.StringWidth(head)+ansi.StringWidth(symDot+s) > w-1 {
			break
		}
		head += t.dim().Render(symDot + s)
	}
	out := append(failed, head)
	if h := min(10, (d.height-14)/2); h >= 4 {
		out = append(append(append(out, ""), d.tokenChart(rows, cur, w, h)...), "")
	}

	// The columns that fit, the first ones first.
	type column struct {
		head  string
		width int
		cell  func(tokenRow) string
	}
	cols := []column{
		{"Tokens", 7, func(r tokenRow) string { return tokenCount(r.total()) }},
		{"Cost", 9, func(r tokenRow) string { return r.CostText() }},
		{"Sent", 7, func(r tokenRow) string { return tokenCount(r.Sent) }},
		{"Received", 8, func(r tokenRow) string { return tokenCount(r.Received) }},
		{"From cache", 10, func(r tokenRow) string {
			return fmt.Sprintf("%.0f%%", float64(r.CacheRead)/float64(max(r.Sent, 1))*100)
		}},
		{"Requests", 8, func(r tokenRow) string { return fmt.Sprint(r.Calls) }},
	}
	line := func(first string, cell func(column) string) string {
		s := padRight(first, len(layout))
		for _, c := range cols {
			if 4+ansi.StringWidth(s)+2+c.width > w-1 {
				break
			}
			s += "  " + padLeft(cell(c), c.width)
		}
		return s
	}
	out = append(out, t.dim().Render("    "+line(strings.ToUpper(unit[:1])+unit[1:], func(c column) string { return c.head })))
	first := len(out)
	for i, r := range rows {
		mark := "  "
		if i == cur {
			mark = t.accent().Render(symCursor) + " "
		}
		out = append(out, " "+mark+" "+line(r.at.Format(layout), func(c column) string {
			if r.Calls == 0 {
				return "-"
			}
			return c.cell(r)
		}))
	}
	return out, first + cur
}

// tokensSince is the tokens of the last n hours, the current one included,
// and their cost.
func (d *Dashboard) tokensSince(n int) string {
	from := tokens.HourOf(d.now()).Add(-time.Duration(n-1) * time.Hour)
	var sum tokenRow
	for _, h := range d.tokens.hours {
		if !h.At.Before(from) && (d.tokens.account == "" || h.Account == d.tokens.account) {
			sum.Merge(h.Count)
		}
	}
	return tokenCount(sum.total()) + " (" + sum.CostText() + ")"
}

// tokenChart draws rows (newest first) as columns, the newest on the right,
// in height lines above an axis: as many as fit in w with row cur among
// them, marked on the axis. An hour is one cell wide, a day three.
func (d *Dashboard) tokenChart(rows []tokenRow, cur, w, height int) []string {
	t := d.theme
	const left = 9 // " 123.4M │"
	cell, bar := 1, 1
	if d.tokens.days {
		cell, bar = 3, 2
	}
	n := min(len(rows), (w-1-left)/cell)
	from := max(0, cur-n+1)
	shown := slices.Clone(rows[from : from+n])
	slices.Reverse(shown)
	sel := from + n - 1 - cur // in shown
	var top int64
	for _, r := range shown {
		top = max(top, r.total())
	}
	axis := func(label, mark string) string { return t.dim().Render(padLeft(label, left-2) + " " + mark) }
	var out []string
	for y := height - 1; y >= 0; y-- { // the line y above the axis
		var b strings.Builder
		for _, r := range shown {
			// In eighths of a line; an hour with a request shows at least one.
			full := 0
			if top > 0 {
				full = int(float64(r.total())/float64(top)*float64(height*8) + 0.5)
			}
			if r.Calls > 0 {
				full = max(full, 1)
			}
			part := []string{" ", "▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}[max(0, min(8, full-y*8))]
			b.WriteString(strings.Repeat(part, bar) + strings.Repeat(" ", cell-bar))
		}
		label := ""
		switch {
		case top == 0:
		case y == height-1:
			label = tokenCount(top)
		case height%2 == 0 && y == height/2-1:
			label = tokenCount(top / 2)
		}
		out = append(out, axis(label, "│")+t.fg(t.BarFill).Render(strings.TrimRight(b.String(), " ")))
	}
	line := t.dim().Render(strings.Repeat("─", sel*cell)) + t.accent().Render(strings.Repeat("▲", bar)) + t.dim().Render(strings.Repeat("─", (n-sel)*cell-bar))
	out = append(out, axis("0", "└")+line)

	// Labels below their columns: a date where a day starts and 12:00 in
	// between, or every seventh day counted from today.
	var b strings.Builder
	for i, r := range shown {
		label := ""
		switch {
		case d.tokens.days:
			if (from+n-1-i)%7 == 0 {
				label = r.at.Format("01-02")
			}
		case r.at.Hour() == 0:
			label = r.at.Format("01-02")
		case r.at.Hour() == 12:
			label = r.at.Format("15:04")
		}
		if x := i * cell; label != "" && x >= b.Len() && left+x+len(label) < w {
			b.WriteString(strings.Repeat(" ", x-b.Len()) + label)
		}
	}
	return append(out, strings.Repeat(" ", left)+t.dim().Render(b.String()))
}

// tokenCount is n in at most six columns: 950, 12.3k, 4.5M, 1.2B.
func tokenCount(n int64) string {
	switch {
	case n < 1000:
		return fmt.Sprint(n)
	case n < 999_950:
		return fmt.Sprintf("%.1fk", float64(n)/1e3)
	case n < 999_950_000:
		return fmt.Sprintf("%.1fM", float64(n)/1e6)
	}
	return fmt.Sprintf("%.1fB", float64(n)/1e9)
}
