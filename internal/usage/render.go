package usage

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/mattn/go-runewidth"
)

// RenderOptions controls the table.
type RenderOptions struct {
	Color   bool
	Verbose bool
	Now     time.Time
}

const barWidth = 20

// labelWidth fits "5-hour", "Weekly" and most model names ("Fable", "Opus").
const labelWidth = 8

// width measures terminal columns. Box-drawing blocks are "ambiguous width";
// Korean locales would count them as 2, but terminals draw them as 1.
var width = &runewidth.Condition{EastAsianWidth: false}

// Table renders reports as one block per account: a line with the slot,
// name and age of the numbers, then one bar per limit (5-hour, weekly and
// each model-specific weekly window). Pending reports render as
// "fetching…" on the account line so a live view can redraw in place. An
// account left out of automatic choices says "auto off" on its line.
func Table(reports []*Report, o RenderOptions) []string {
	nameW := 0
	for _, r := range reports {
		if r != nil {
			nameW = max(nameW, width.StringWidth(r.Name))
		}
	}
	var lines []string
	for _, r := range reports {
		if r == nil {
			continue
		}
		b := block(r, nameW, o)
		if r.SkipAuto {
			b[0] += "  auto off" // left out of automatic choices
		}
		lines = append(lines, b...)
	}
	return lines
}

func block(r *Report, nameW int, o RenderOptions) []string {
	head := fmt.Sprintf(" %d %s  ", r.Slot, pad(r.Name, nameW))
	switch {
	case r.Status == StatusPending:
		return []string{head + "fetching…"}
	case r.Status == StatusAPI:
		return []string{head + "no limits (API)"}
	case r.Status == StatusLoggedOut:
		return []string{head + fmt.Sprintf("not logged in → ccam login %s", r.Name)}
	case r.Limits == nil && r.Status == StatusUnknown:
		return []string{head + "usage not known yet (setup-token: the status line reports it as the account runs)"}
	case r.Limits == nil && r.Status == StatusExpired:
		return []string{head + r.Err} // the access token or the login expired, or why it was not renewed
	case r.Limits == nil:
		return []string{head + "lookup failed: " + r.Err}
	}
	l := r.Limits
	out := []string{head + basis(r, o.Now)}
	if r.Status == StatusExpired && r.Err != "" {
		// The same, above the saved numbers.
		out = append(out, "   "+r.Err)
	}
	out = append(out, limitLine("5-hour", l.FiveHour, o, false), limitLine("Weekly", l.Weekly, o, ahead(l.Weekly, r.At)))
	for _, s := range l.Scoped {
		out = append(out, limitLine(s.Name, s.Window, o, ahead(s.Window, r.At)))
	}
	if o.Verbose {
		// "(cached)" already says the numbers are saved ones; the line adds
		// where they came from, which "(cached)" does not tell.
		switch r.Source {
		case "live":
			out = append(out, "   source: live, from the usage endpoint")
		case "claude":
			out = append(out, "   source: live, from Claude Code (usage_source = \"claude\")")
		case "statusline":
			out = append(out, "   source: saved by the status line")
		case "cache":
			out = append(out, "   source: saved from the usage endpoint")
		case "limit":
			out = append(out, "   source: the usage limit Claude Code reported")
		case "import":
			out = append(out, "   source: measured on another computer (ccam usage import)")
		}
		if !r.Held.IsZero() {
			out = append(out, "   not looked up for "+Duration(r.Held.Sub(o.Now))+" (ccam usage import --hold)")
		}
		if r.Source != "limit" && !r.Limited.IsZero() {
			out = append(out, fmt.Sprintf("   %s full: Claude Code reported the usage limit %s, so 100%% until the reset",
				strings.Join(r.LimitedWindows, ", "), ago(r.Limited, o.Now)))
		}
	}
	return out
}

// limitLine is one window: label, bar, percent, time to reset and, for a
// week used faster than it passes (ahead), a note.
func limitLine(label string, w Window, o RenderOptions, ahead bool) string {
	s := "   " + pad(width.Truncate(label, labelWidth, "…"), labelWidth) + " " + gauge(w, o)
	if w.Known && !w.ResetsAt.IsZero() {
		s += "  resets in " + until(w, o.Now)
	}
	if ahead {
		s += "  ahead of pace"
	}
	return s
}

func gauge(w Window, o RenderOptions) string {
	if !w.Known {
		return "-"
	}
	filled := int(math.Round(max(0, min(w.Percent, 100)) / 100 * barWidth))
	bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)
	s := fmt.Sprintf("%s %3.0f%%", bar, w.Percent)
	if o.Color {
		switch {
		case w.Percent >= 100:
			s = "\x1b[31m" + s + "\x1b[0m"
		case w.Percent >= 80:
			s = "\x1b[33m" + s + "\x1b[0m"
		}
	}
	return s
}

func until(w Window, now time.Time) string {
	if !w.Known || w.ResetsAt.IsZero() {
		return "-"
	}
	return Duration(w.ResetsAt.Sub(now))
}

// Duration renders a short duration: "1h 40m", "3d 6h", "22m".
func Duration(d time.Duration) string {
	if d <= 0 {
		return "soon"
	}
	mins := int(d.Minutes())
	days, hours, m := mins/1440, mins%1440/60, mins%60
	switch {
	case days > 0:
		return fmt.Sprintf("%dd %dh", days, hours)
	case hours > 0:
		return fmt.Sprintf("%dh %dm", hours, m)
	default:
		return fmt.Sprintf("%dm", max(m, 1))
	}
}

// ago renders how long before now t was: "just now", "5m ago".
func ago(t, now time.Time) string {
	if d := now.Sub(t); d >= time.Minute {
		return Duration(d) + " ago"
	}
	return "just now"
}

func basis(r *Report, now time.Time) string {
	s := ago(r.At, now)
	switch {
	case r.Source == "cache" || r.Source == "statusline" || r.Source == "limit" || r.Source == "import":
		s += " (cached)"
	case r.Status == StatusExpired:
		s += " (expired)"
	}
	return s
}

func pad(s string, w int) string {
	return width.FillRight(s, w)
}
