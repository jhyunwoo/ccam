package usage

import (
	"context"
	"encoding/json"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jhyunwoo/ccam/internal/lock"
)

// atOnce looks a up from n Fetchers together, as n ccam processes would:
// the lookup is held up until all of them have started.
func (e *env) atOnce(n int, a Account, opt Options) []Report {
	e.t.Helper()
	l, err := lock.TryFlock(e.f.lookupLock(a.Name, "live"))
	if err != nil {
		e.t.Fatal(err)
	}
	reports := make([]Report, n)
	var wg, started sync.WaitGroup
	started.Add(n)
	for i := range n {
		f := NewFetcher(e.f.StateDir)
		f.URL, f.TokenURL = e.f.URL, e.f.TokenURL
		var once sync.Once
		f.Now = func() time.Time { // first asked for when the lookup starts
			defer once.Do(started.Done)
			return time.Now()
		}
		wg.Go(func() { reports[i] = f.Fetch(context.Background(), a, opt) })
	}
	started.Wait()
	time.Sleep(20 * time.Millisecond) // Windows' clock is coarse
	l.Unlock()
	wg.Wait()
	return reports
}

// Thirty ccams that want an account's usage at once make one request, also
// with --no-cache, and all get its answer.
func TestLookupsAtOnceAreOne(t *testing.T) {
	e := newEnv(t)
	a := e.account("a", "ok-new-format.json", future)
	for i, opt := range []Options{{}, {NoCache: true}} {
		before := e.hits.Load()
		for _, r := range e.atOnce(30, a, opt) {
			if r.Status != StatusOK || r.Source != "live" || r.Limits == nil {
				t.Fatalf("%d: %+v", i, r)
			}
		}
		if n := e.hits.Load() - before; n != 1 {
			t.Fatalf("%d: %d requests, want 1", i, n)
		}
		// Saved values stand for a minute, which is not what is tested here.
		os.Remove(e.f.cachePath("a", "live"))
	}
}

// A lookup that fails is not repeated by the ones that waited for it.
func TestFailedLookupIsShared(t *testing.T) {
	e := newEnv(t)
	for token, want := range map[string]Status{"boom": StatusError, "bad": StatusExpired, "": StatusLoggedOut} {
		t.Run("token "+token, func(t *testing.T) {
			a := e.account("a"+token, token, future)
			before := e.hits.Load()
			for _, r := range e.atOnce(30, a, Options{}) {
				if r.Status != want {
					t.Fatalf("%+v, want %s", r, want)
				}
			}
			if n := e.hits.Load() - before; n > 1 {
				t.Fatalf("%d requests, want at most 1", n)
			}
			// The failure holds only for those: the next one looks again.
			before = e.hits.Load()
			if e.f.Fetch(context.Background(), a, Options{}); token != "" && e.hits.Load() != before+1 {
				t.Fatal("a later lookup took the old failure")
			}
		})
	}
}

// A ccam that ends without an answer (killed, or cancelled) leaves the lookup
// to the next one, and one that never ends holds the others up no longer than
// their own ctx.
func TestLookupLeftUndone(t *testing.T) {
	e := newEnv(t)
	a := e.account("a", "ok-new-format.json", future)
	l, err := lock.TryFlock(e.f.lookupLock("a", "live"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if r := e.f.Fetch(ctx, a, Options{}); r.Status != StatusError || e.hits.Load() != 0 {
		t.Fatalf("while another one looks: %+v, %d requests", r, e.hits.Load())
	}
	l.Unlock()
	if r := e.f.Fetch(context.Background(), a, Options{}); r.Status != StatusOK || e.hits.Load() != 1 {
		t.Fatalf("after it ended: %+v, %d requests", r, e.hits.Load())
	}
}

// A caller with a deadline gets the saved usage while there is time left to
// act on it, not when the time is over.
func TestLookupElsewhereLeavesTime(t *testing.T) {
	e := newEnv(t)
	a := e.account("a", "ok-new-format.json", future)
	l, err := lock.TryFlock(e.f.lookupLock("a", "live"))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	if r := e.f.Fetch(ctx, a, Options{}); r.Status != StatusError || ctx.Err() != nil {
		t.Fatalf("%+v, ctx %v", r, ctx.Err())
	}
}

// With NoCache a caller wants to see what holds now: the answer to a request
// made before it asked will not do, nor will that lookup's failure.
func TestNoCacheWantsALaterLookup(t *testing.T) {
	e := newEnv(t)
	a := e.account("a", "ok-new-format.json", future)
	l, err := lock.TryFlock(e.f.lookupLock("a", "live"))
	if err != nil {
		t.Fatal(err)
	}
	// Another ccam's lookup began before this caller and ends after it.
	before := time.Now().Add(-time.Second)
	time.AfterFunc(200*time.Millisecond, func() {
		data, _ := json.Marshal(outcome{Began: before, At: time.Now(), Status: StatusError, Err: "old"})
		if err := os.WriteFile(e.f.outcomePath("a", "live"), data, 0o600); err != nil {
			t.Error(err)
		}
		l.Unlock()
	})
	if r := e.f.Fetch(context.Background(), a, Options{NoCache: true}); r.Status != StatusOK || e.hits.Load() != 1 {
		t.Fatalf("%+v, %d requests", r, e.hits.Load())
	}
}
