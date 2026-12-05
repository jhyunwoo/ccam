package cli

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jhyunwoo/ccam/internal/usage"
)

const barCells = 8

// partials are the eighths of a cell, 1/8 to 7/8.
var partials = []rune("▏▎▍▌▋▊▉")

// usageBar draws percent as barCells cells with eighth-cell steps. A usage
// above 0 shows at least the thinnest step, and 100 fills every cell.
func usageBar(percent float64) string {
	percent = min(max(percent, 0), 100)
	eighths := int(percent/100*barCells*8 + 0.5)
	if eighths == 0 && percent > 0 {
		eighths = 1
	}
	full, part := eighths/8, eighths%8
	var b strings.Builder
	b.WriteString(strings.Repeat("█", full))
	cells := full
	if part > 0 {
		b.WriteRune(partials[part-1])
		cells++
	}
	b.WriteString(strings.Repeat("░", barCells-cells))
	return b.String()
}

// resetLeft is the time until a reset as 42m, 1h52m or 4d3h, truncated; ""
// when there is none left.
func resetLeft(d time.Duration) string {
	switch {
	case d <= 0:
		return ""
	case d < time.Hour:
		return fmt.Sprintf("%dm", max(int(d/time.Minute), 1))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh%dm", int(d/time.Hour), int(d%time.Hour/time.Minute))
	}
	return fmt.Sprintf("%dd%dh", int(d/(24*time.Hour)), int(d%(24*time.Hour)/time.Hour))
}

// usageSegment is "<name> <bar> <pct>%" and " ↻<left>" when the reset is
// still ahead. The bar and percentage take the color of the usage when color
// is set; a dim segment is dimmed whole, with no color inside.
func usageSegment(name string, w usage.Window, now time.Time, color, dim bool) string {
	body := fmt.Sprintf("%s %.0f%%", usageBar(w.Percent), w.Percent)
	if color && !dim {
		hue := "\x1b[32m"
		switch {
		case w.Percent >= hintAt:
			hue = "\x1b[31m"
		case w.Percent >= 70:
			hue = "\x1b[33m"
		}
		body = hue + body + "\x1b[0m"
	}
	seg := name + " " + body
	if left := resetLeft(w.ResetsAt.Sub(now)); left != "" {
		seg += " ↻" + left
	}
	if dim {
		seg = "\x1b[2m" + seg + "\x1b[0m"
	}
	return seg
}

// savedFable is the Fable week ccam has saved for account name, when it is
// known and has not reset. dim means the numbers are over an hour old, unless
// Claude Code's limit record set the window to 100%.
func savedFable(e *env, name string, now time.Time) (w usage.Window, dim bool, ok bool) {
	r := usage.Saved(usageStateDir(e), name, now)
	if r.Limits == nil {
		return usage.Window{}, false, false
	}
	for _, s := range r.Limits.Scoped {
		if !strings.Contains(strings.ToLower(s.Name), "fable") {
			continue
		}
		if !s.Window.Known || !s.Window.ResetsAt.After(now) {
			return usage.Window{}, false, false
		}
		limited := slices.Contains(r.LimitedWindows, s.Name)
		return s.Window, !limited && now.Sub(r.At) > time.Hour, true
	}
	return usage.Window{}, false, false
}
