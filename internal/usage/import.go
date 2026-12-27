package usage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jhyunwoo/ccam/internal/clean"
	"github.com/jhyunwoo/ccam/internal/fsutil"
)

// Computers that run the same accounts share the usage endpoint's patience,
// so one of them may look the usage up and hand it to the others: `ccam
// usage --json` there, `ccam usage import` here. What comes is kept apart
// from this computer's own lookups (state/usage/<name>.import.json): it is
// shown while it is the newest, and it never lifts a limit Claude Code
// reported here. A hold (<name>.hold) keeps this computer from looking the
// account up meanwhile.

const (
	// MaxImport is the most `ccam usage import` reads.
	MaxImport = 1 << 20
	// MaxHold is the longest hold, counted from when the usage was measured.
	MaxHold = time.Hour
	// maxScoped is the most model windows a row may have.
	maxScoped = 16
	// resetSlack is how far past a window's length a reset time may be: the
	// two computers' clocks differ.
	resetSlack = time.Hour
)

// Reading is one account's usage as another computer printed it.
type Reading struct {
	Email, OrgUUID string
	At             time.Time // when it was measured, by this computer's clock
	Limits         Limits
}

// ParseImport reads the output of another computer's `ccam usage --json`.
// Rows without usage of their own (not logged in, an API key, only a limit
// record) or without the account's email and organization are left out, and so
// are rows that computer imported itself: two computers that import from each
// other would get their own old values back as newer ones. A row's age is its
// age_seconds and waited, the time since the output was written, so the other
// computer's clock does not matter unless it shows output over resetSlack old.
// Anything that cannot be usage (a percentage below 0, a reset
// further away than the window is long) is an error, and nothing is taken.
func ParseImport(data []byte, waited time.Duration, now time.Time) ([]Reading, error) {
	var rows []Report
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, fmt.Errorf("not the output of `ccam usage --json`: %w", err)
	}
	var out []Reading
	for i, r := range rows {
		if r.Limits == nil || r.Source == "limit" || r.Source == "import" || r.Email == "" || r.OrgUUID == "" {
			continue
		}
		fail := func(format string, a ...any) ([]Reading, error) {
			return nil, fmt.Errorf("row %d: %s", i+1, fmt.Sprintf(format, a...))
		}
		if r.AgeSeconds == nil {
			return fail("no age_seconds (the other computer needs a ccam that prints it)")
		}
		if *r.AgeSeconds < 0 || *r.AgeSeconds > week.Seconds() {
			return fail("age_seconds must be between 0 and %d", int(week/time.Second))
		}
		age := time.Duration(*r.AgeSeconds*float64(time.Second)) + max(waited, 0)
		if !r.At.IsZero() && now.Sub(r.At) > age+resetSlack {
			return fail("the output is over %s old; take a new one", Duration(resetSlack))
		}
		if len(r.Limits.Scoped) > maxScoped {
			return fail("more than %d model windows", maxScoped)
		}
		rd := Reading{Email: r.Email, OrgUUID: r.OrgUUID, At: now.Add(-age), Limits: Limits{Credits: r.Limits.Credits}}
		var err error
		if rd.Limits.FiveHour, err = imported(r.Limits.FiveHour, 5*time.Hour, now); err != nil {
			return fail("5-hour: %v", err)
		}
		if rd.Limits.Weekly, err = imported(r.Limits.Weekly, week, now); err != nil {
			return fail("weekly: %v", err)
		}
		known := rd.Limits.FiveHour.Known || rd.Limits.Weekly.Known
		for _, s := range r.Limits.Scoped {
			w, err := imported(s.Window, week, now)
			name := clean.Text(s.Name)
			if err != nil || name == "" || len(name) > 64 {
				return fail("a model window is not usage")
			}
			rd.Limits.Scoped = append(rd.Limits.Scoped, Scoped{Name: name, Window: w})
			known = known || w.Known
		}
		if known {
			out = append(out, rd)
		}
	}
	return out, nil
}

// imported checks w, a window of length span from another computer: its
// percentage (over 100 counts as 100) and its reset time.
func imported(w Window, span time.Duration, now time.Time) (Window, error) {
	switch {
	case !w.Known:
		return Window{}, nil
	case w.Percent < 0:
		return Window{}, fmt.Errorf("a percentage below 0")
	case !w.ResetsAt.IsZero() && w.ResetsAt.After(now.Add(span+resetSlack)):
		return Window{}, fmt.Errorf("a reset further away than the window is long")
	}
	return Window{Percent: min(w.Percent, 100), ResetsAt: w.ResetsAt, Known: true}, nil
}

// HoldUntil is until when a hold of d asked for at now lasts for rd: not
// past MaxHold after rd was measured, nor past its earliest reset, when the
// values stop being true.
func (rd Reading) HoldUntil(now time.Time, d time.Duration) time.Time {
	until := now.Add(d)
	if end := rd.At.Add(MaxHold); end.Before(until) {
		until = end
	}
	ws := []Window{rd.Limits.FiveHour, rd.Limits.Weekly}
	for _, s := range rd.Limits.Scoped {
		ws = append(ws, s.Window)
	}
	for _, w := range ws {
		if w.Known && !w.ResetsAt.IsZero() && w.ResetsAt.Before(until) {
			until = w.ResetsAt
		}
	}
	return until
}

// SaveImport keeps l, measured at at on another computer, for account name.
// saved is false when usage saved here is as new or newer: that stays.
func SaveImport(stateDir, name string, l Limits, at, now time.Time) (saved bool, err error) {
	f := &Fetcher{StateDir: stateDir, Now: func() time.Time { return now }}
	if c, _, _, ok := f.newest(name); ok && !at.After(c.At) {
		return false, nil
	}
	data, err := json.Marshal(cached{At: at.UTC(), Limits: &l})
	if err != nil {
		return false, err
	}
	return true, fsutil.WriteFast(f.cachePath(name, "import"), data)
}

func (f *Fetcher) holdPath(name string) string { return filepath.Join(f.StateDir, name+".hold") }

// SetHold keeps ccam from looking account name up until until; a time that
// is not after now ends the hold.
func SetHold(stateDir, name string, until, now time.Time) error {
	f := &Fetcher{StateDir: stateDir}
	if !until.After(now) {
		if err := os.Remove(f.holdPath(name)); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	return fsutil.WriteFast(f.holdPath(name), []byte(until.UTC().Format(time.RFC3339)))
}

// Held is until when ccam does not look account name up, if a hold lasts.
func Held(stateDir, name string, now time.Time) (time.Time, bool) {
	return (&Fetcher{StateDir: stateDir, Now: func() time.Time { return now }}).held(name)
}

// held reports until when account name is not to be looked up. A hold
// longer than MaxHold is not one ccam wrote.
func (f *Fetcher) held(name string) (time.Time, bool) {
	data, err := os.ReadFile(f.holdPath(name))
	if err != nil {
		return time.Time{}, false
	}
	until, err := time.Parse(time.RFC3339, strings.TrimSpace(string(data)))
	now := f.Now()
	return until, err == nil && now.Before(until) && !until.After(now.Add(MaxHold))
}
