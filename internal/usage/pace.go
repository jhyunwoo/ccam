package usage

import (
	"math"
	"slices"
	"time"
)

const (
	week = 7 * 24 * time.Hour
	// paceAfter is how old a week must be before its pace is told: right
	// after a reset almost any usage is far ahead of the little time gone.
	paceAfter = 24 * time.Hour
	// paceAhead is how many points over even use count as ahead of pace.
	paceAhead = 15
)

// Pace is how a week's window stands against even use of the week.
type Pace struct {
	// ExpectedPercent is the share of the week that had passed.
	ExpectedPercent float64 `json:"expected_percent"`
	// Ahead: the usage is paceAhead points or more over ExpectedPercent.
	Ahead bool `json:"ahead"`
	// RunsOutAt is when the window is full at the rate so far; zero when
	// that is not before its reset.
	RunsOutAt time.Time `json:"runs_out_at,omitzero"`
}

// PaceOf is the pace of w, a week's window measured at at. The time gone is
// counted to at, not to now: saved values are judged by the moment they are
// of. ok is false without a reset time within a week of at, and in the
// week's first day.
func PaceOf(w Window, at time.Time) (p Pace, ok bool) {
	left := w.ResetsAt.Sub(at)
	if !w.Known || w.ResetsAt.IsZero() || at.IsZero() || left <= 0 || left > week {
		return Pace{}, false
	}
	gone := week - left
	if gone < paceAfter {
		return Pace{}, false
	}
	expected := float64(gone) / float64(week) * 100
	p = Pace{ExpectedPercent: math.Round(expected*10) / 10, Ahead: w.Percent-expected >= paceAhead}
	switch {
	case w.Percent >= 100:
		p.RunsOutAt = at.UTC().Truncate(time.Second)
	case w.Percent > 0:
		// Compared before the conversion: a tiny percentage lasts for longer
		// than a Duration holds.
		if rest := float64(gone) * (100 - w.Percent) / w.Percent; rest < float64(left) {
			p.RunsOutAt = at.Add(time.Duration(rest)).UTC().Truncate(time.Second)
		}
	}
	return p, true
}

// ahead reports whether w, measured at at, is ahead of pace.
func ahead(w Window, at time.Time) bool {
	p, ok := PaceOf(w, at)
	return ok && p.Ahead
}

// WithPace returns r with the pace of its weekly and model windows filled
// in, for `ccam usage --json`. The 5-hour window has none.
func (r Report) WithPace() Report {
	if r.Limits == nil {
		return r
	}
	l := *r.Limits
	l.Scoped = slices.Clone(l.Scoped)
	set := func(w *Window) {
		w.Pace = nil
		if p, ok := PaceOf(*w, r.At); ok {
			w.Pace = &p
		}
	}
	set(&l.Weekly)
	for i := range l.Scoped {
		set(&l.Scoped[i].Window)
	}
	r.Limits = &l
	return r
}
