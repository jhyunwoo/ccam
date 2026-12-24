package usage

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/jhyunwoo/ccam/internal/fsutil"
	"github.com/jhyunwoo/ccam/internal/lock"
)

// Many ccams may want an account's usage at once: thirty sessions that stop
// at one limit, or workers started together. One of them looks it up while
// the others wait and take what it found, so the endpoint gets one request
// rather than thirty (which it would refuse) and macOS one Keychain read.

// outcome is when a lookup began and how it ended, for the ccams that waited
// for it; the usage it got is in the cache.
type outcome struct {
	Began         time.Time `json:"began"`
	At            time.Time `json:"at"`
	Status        Status    `json:"status"`
	Err           string    `json:"error,omitempty"`
	FormatChanged bool      `json:"format_changed,omitempty"`
}

// How long a ccam waits for another one's lookup before it goes by the saved
// values: a slow Keychain read and a slow answer. A probe is a whole Claude
// Code start.
const (
	sharedWait      = 2*accountTimeout + time.Second
	sharedProbeWait = probeTimeout + time.Second
)

// sharePoll is how often a waiting ccam looks whether the lookup is over.
const sharePoll = 25 * time.Millisecond

func (f *Fetcher) lookupLock(name, src string) string {
	return filepath.Join(f.StateDir, name+"."+src+".lock")
}

func (f *Fetcher) outcomePath(name, src string) string {
	return filepath.Join(f.StateDir, name+"."+src+".outcome.json")
}

// LoginPath is where the last look at account name's login is kept
// (creds.HasSaved).
func LoginPath(stateDir, name string) string { return filepath.Join(stateDir, name+".login") }

// oneLookup runs look, a lookup of a with src (live or claude), unless
// another ccam has one under way: then it waits for that one, at most half
// of the time ctx leaves, and reports what it got, the usage or its failure.
// It looks itself when the other one left neither (it was killed or
// cancelled), and without a lock where none can be taken.
//
// began is when the caller started, before it looked at the cache: what came
// since then is no older than the saved usage it would have taken. With
// NoCache the other lookup must have begun after it, or the answer may be
// from before what the caller wants to see.
func (f *Fetcher) oneLookup(ctx context.Context, a Account, r Report, src string, opt Options, began time.Time, look func() Report) Report {
	wait := sharedWait
	if src == "claude" {
		wait = sharedProbeWait
	}
	if end, ok := ctx.Deadline(); ok {
		wait = min(wait, time.Until(end)/2)
	}
	path := f.lookupLock(a.Name, src)
	l, err := lock.TryFlock(path)
	for end := time.Now().Add(wait); errors.Is(err, lock.ErrBusy); l, err = lock.TryFlock(path) {
		if !time.Now().Before(end) {
			return f.fallback(a, r, StatusError, "another ccam is still looking this up")
		}
		select {
		case <-ctx.Done():
			return f.fallback(a, r, StatusError, "cancelled")
		case <-time.After(sharePoll):
		}
	}
	if err == nil {
		defer l.Unlock()
	}
	now := f.Now()
	if o, ok := f.readOutcome(a.Name, src); ok {
		since := o.At
		if opt.NoCache {
			since = o.Began
		}
		if since.After(began) && !o.At.After(now) {
			c, saved := f.readCache(a.Name, src)
			switch {
			case o.Status == StatusLoggedOut || o.Status == StatusAPI:
				r.Status = o.Status
				return r
			case o.Status != StatusOK:
				r.FormatChanged = o.FormatChanged
				return f.fallback(a, r, o.Status, o.Err)
			case saved:
				r.Status, r.Limits, r.Source, r.At, r.lookup = StatusOK, c.Limits, src, c.At, c
				return r
			}
		}
	}
	r = look()
	if ctx.Err() == nil {
		data, _ := json.Marshal(outcome{Began: now, At: f.Now(), Status: r.Status, Err: r.Err, FormatChanged: r.FormatChanged})
		_ = fsutil.WriteFast(f.outcomePath(a.Name, src), data)
	}
	return r
}

func (f *Fetcher) readOutcome(name, src string) (outcome, bool) {
	var o outcome
	data, err := os.ReadFile(f.outcomePath(name, src))
	return o, err == nil && json.Unmarshal(data, &o) == nil && o.Status != ""
}
