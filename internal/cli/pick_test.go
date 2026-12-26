package cli

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestPickSpreadsWorkersOverAccounts(t *testing.T) {
	c := newTestCLI(t, map[string]int{"personal": 30, "work": 10, "side": 50})
	var got []string
	for range 4 {
		out, errOut, code := c.run("", "pick")
		if code != 0 {
			t.Fatalf("%d %s", code, errOut)
		}
		got = append(got, strings.TrimSpace(out))
	}
	// Lowest usage first, then the next ones; when every account was
	// picked recently, the lowest again.
	if want := []string{"work", "personal", "side", "work"}; !slices.Equal(got, want) {
		t.Fatalf("picked %v, want %v", got, want)
	}
}

// Once every account was picked, more workers share them by the room each has
// left, instead of all going to the one with the most.
func TestPickSharesManyWorkersByRoom(t *testing.T) {
	c := newTestCLI(t, map[string]int{"personal": 20, "work": 20, "side": 60})
	got := map[string]int{}
	for range 24 {
		out, errOut, code := c.run("", "pick")
		if code != 0 {
			t.Fatalf("%d %s", code, errOut)
		}
		got[strings.TrimSpace(out)]++
	}
	// 80, 80 and 40 points of room.
	if want := map[string]int{"personal": 10, "work": 10, "side": 4}; !maps.Equal(got, want) {
		t.Fatalf("picked %v, want %v", got, want)
	}
}

// A pick counts for 2 minutes, each on its own, and one taken back no longer
// counts while the others do.
func TestRecentPicks(t *testing.T) {
	e := &env{paths: newTestCLI(t, nil).p}
	now := time.Now().Truncate(time.Second)
	count := func(at time.Time) int { return recentPicks(e, "work", at) }
	if n := count(now); n != 0 {
		t.Fatalf("never picked: %d", n)
	}
	for _, at := range []time.Time{now.Add(-3 * time.Minute), now.Add(-time.Minute), now, now} {
		notePick(e, "work", at)
	}
	if n := count(now); n != 3 {
		t.Errorf("picked three times in 2 minutes: %d", n)
	}
	if n := count(now.Add(90 * time.Second)); n != 2 {
		t.Errorf("90 seconds later: %d", n)
	}
	dropPick(e, "work", now)
	if n := count(now); n != 2 {
		t.Errorf("after one was taken back: %d", n)
	}
	dropPick(e, "work", now)
	// An older ccam goes by the file's time.
	if info, err := os.Stat(pickPath(e, "work")); err != nil || !info.ModTime().Equal(now.Add(-time.Minute)) {
		t.Errorf("the mark's time: %v %v", info, err)
	}
	dropPick(e, "work", now.Add(-time.Minute))
	if n := count(now); n != 0 || fileThere(pickPath(e, "work")) {
		t.Errorf("after all were taken back: %d", n)
	}
	// The mark of an older ccam, or one that cannot be read, is one pick.
	markPicked(t, pickPath(e, "work"), now)
	if n := count(now); n != 1 {
		t.Errorf("a mark without times: %d", n)
	}
}

func TestPickConcurrentCallsGetDifferentAccounts(t *testing.T) {
	c := newTestCLI(t, map[string]int{"personal": 30, "work": 10, "side": 50})
	var mu sync.Mutex
	var got []string
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			out, errOut, code := c.run("", "pick")
			if code != 0 {
				t.Errorf("%d %s", code, errOut)
			}
			mu.Lock()
			got = append(got, strings.TrimSpace(out))
			mu.Unlock()
		})
	}
	wg.Wait()
	slices.Sort(got)
	if want := []string{"personal", "side", "work"}; !slices.Equal(got, want) {
		t.Fatalf("picked %v", got)
	}
}

func TestPickJSONDryRunAndNoRoom(t *testing.T) {
	c := newTestCLI(t, map[string]int{"personal": 30, "work": 10})
	out, _, code := c.run("", "--dry-run", "pick", "--json")
	var r pickResult
	if code != 0 || json.Unmarshal([]byte(out), &r) != nil || r.Name != "work" || r.FiveHour == nil || r.FiveHour.Percent != 10 || r.Reason != "10% of its 5 hours used, the least" {
		t.Fatalf("%d %s", code, out)
	}
	// A dry run does not count as a pick.
	if out, _, _ := c.run("", "pick"); strings.TrimSpace(out) != "work" {
		t.Fatalf("after a dry run: %q", out)
	}
	if out, _, _ := c.run("", "pick", "--max-usage", "20"); strings.TrimSpace(out) != "personal" {
		t.Fatalf("over the threshold still overflows: %q", out)
	}

	full := newTestCLI(t, map[string]int{"personal": 100})
	if _, errOut, code := full.run("", "pick"); code != exitNoRoom || !strings.Contains(errOut, "headroom") {
		t.Fatalf("full: %d %q", code, errOut)
	}
	none := newTestCLI(t, nil)
	if _, errOut, code := none.run("", "pick"); code != exitNoRoom || !strings.Contains(errOut, "logged-in") {
		t.Fatalf("nobody logged in: %d %q", code, errOut)
	}
}

// When the account the policy takes first was picked a moment ago, the
// reason says so instead of comparing the one picked with every account.
func TestPickJSONReasonAfterARecentPick(t *testing.T) {
	c := newTestCLI(t, map[string]int{"personal": 30, "work": 10, "side": 50})
	if out, _, _ := c.run("", "pick"); strings.TrimSpace(out) != "work" {
		t.Fatalf("first pick: %q", out)
	}
	for _, args := range [][]string{
		{"--dry-run", "pick", "--json"},
		// Not "every account is at 20% or more": work is below it.
		{"--dry-run", "pick", "--json", "--max-usage", "20"},
	} {
		out, errOut, code := c.run("", args...)
		var r pickResult
		if code != 0 || json.Unmarshal([]byte(out), &r) != nil || r.Name != "personal" || r.Reason != "30% of its 5 hours used; work was picked a moment ago" {
			t.Errorf("%q: %d %s%s", args, code, out, errOut)
		}
	}
	// Every account was picked a moment ago: the policy's own choice again.
	c.run("", "pick")
	c.run("", "pick")
	out, _, _ := c.run("", "--dry-run", "pick", "--json")
	var r pickResult
	if json.Unmarshal([]byte(out), &r) != nil || r.Name != "work" || r.Reason != "10% of its 5 hours used, the least" {
		t.Fatalf("every account picked: %s", out)
	}
}

// With use_priority on, pick takes the lowest priority number with room
// and says so; plain next takes turns in priority order.
func TestPriorityFromConfig(t *testing.T) {
	c := newTestCLI(t, map[string]int{"personal": 30, "work": 10, "side": 50})
	cfg := c.cfg()
	cfg.ClaudeBin = stubClaude
	cfg.UsePriority = true
	cfg.Profiles[0].Priority, cfg.Profiles[2].Priority = 1, 2 // personal, side, then work
	if err := cfg.Save(c.p.ConfigFile()); err != nil {
		t.Fatal(err)
	}
	out, _, code := c.run("", "--dry-run", "pick", "--json")
	var r pickResult
	if code != 0 || json.Unmarshal([]byte(out), &r) != nil || r.Name != "personal" || r.Reason != "priority 1; 30% of its 5 hours used, the least" {
		t.Fatalf("%d %s", code, out)
	}
	// Turns go personal, side, then work, which has no priority; by number
	// they would go personal, work, side.
	for i, k := range []struct{ from, want string }{{"personal", "side"}, {"side", "work"}, {"work", "personal"}} {
		at := strconv.FormatInt(time.Now().Add(time.Duration(i)*time.Hour).Unix(), 10) // the latest launch
		os.MkdirAll(filepath.Join(c.p.State, "last-used"), 0o700)
		os.WriteFile(filepath.Join(c.p.State, "last-used", k.from), []byte(at), 0o600)
		out, errOut, code := c.run("", "--dry-run", "next")
		if code != 0 || !strings.Contains(out, "profiles/"+k.want) && !strings.Contains(out, `profiles\`+k.want) {
			t.Errorf("after %s: %d %q %q, want %s", k.from, code, out, errOut, k.want)
		}
	}
	cfg.UsePriority = false
	if err := cfg.Save(c.p.ConfigFile()); err != nil {
		t.Fatal(err)
	}
	if out, _, _ := c.run("", "--dry-run", "pick"); strings.TrimSpace(out) != "work" {
		t.Fatalf("priority off: %q", out)
	}
}
