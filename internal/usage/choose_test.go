package usage

import (
	"maps"
	"strings"
	"testing"
	"time"
)

var fixedNow = time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)

// rep is an account whose 5-hour window resets in fiveIn and is at five%,
// with the weekly window at week% (negative: unknown).
func rep(name string, five float64, fiveIn time.Duration, week float64, scoped ...Scoped) *Report {
	l := &Limits{FiveHour: Window{Percent: five, ResetsAt: fixedNow.Add(fiveIn), Known: five >= 0}, Scoped: scoped}
	if week >= 0 {
		l.Weekly = Window{Percent: week, ResetsAt: fixedNow.Add(72 * time.Hour), Known: true}
	}
	if five < 0 {
		l.FiveHour = Window{}
	}
	return &Report{Name: name, Status: StatusOK, Limits: l}
}

func weekIn(r *Report, d time.Duration) *Report {
	r.Limits.Weekly.ResetsAt = fixedNow.Add(d)
	return r
}

func sessions(r *Report, n int) *Report {
	r.Sessions = n
	return r
}

func TestPolicyWhy(t *testing.T) {
	a, b := rep("a", 12, 42*time.Minute, 41), sessions(rep("b", 30, time.Hour, 20), 1)
	// d is within 3 points of e's 5-hour use, with less of its week used.
	d, e := rep("d", 52, time.Hour, 10), rep("e", 50, time.Hour, 60)
	cases := []struct {
		policy Policy
		in     *Report
		from   []*Report
		want   string
	}{
		{Policy{}, a, []*Report{a, b}, "12% of its 5 hours used, the least"},
		{Policy{Strategy: Expiring}, a, []*Report{a, b}, "its 5-hour window resets first, in 42m (12% of its 5 hours used)"},
		{Policy{Strategy: Balance}, b, []*Report{a, b}, "80% of its week is left, resetting in 3d 0h; 1 running"},
		{Policy{Strategy: ExpiringWeekly}, a, []*Report{a, weekIn(rep("b", 30, time.Hour, 20), 96*time.Hour)}, "its week resets first, in 3d 0h (41% of its week used)"},
		// Weeks that reset together: the 5-hour use, then the week's, decides.
		{Policy{Strategy: ExpiringWeekly}, a, []*Report{a, b}, "its week resets in 3d 0h, as b's does, and it has less of its 5 hours used (12% against 30%)"},
		{Policy{Strategy: ExpiringWeekly}, a, []*Report{a, b, rep("c", 50, time.Hour, 5)}, "its week resets in 3d 0h, as b's and c's do, and it has less of its 5 hours used (12% against 30%)"},
		{Policy{Strategy: ExpiringWeekly}, a, []*Report{a, rep("x", 12, time.Hour, 60)}, "its week resets in 3d 0h, as x's does, and it has as much of its 5 hours used (12%) but less of its week (41% against 60%)"},
		{Policy{Strategy: ExpiringWeekly}, a, []*Report{a, rep("y", 12, time.Hour, 41)}, "its week resets in 3d 0h, as y's does, with as much of its 5 hours and its week used (12%, 41%)"},
		{Policy{Strategy: Expiring}, a, []*Report{a, rep("z", 30, 42*time.Minute, 20)}, "its 5-hour window resets in 42m, as z's does, and it has less of its 5 hours used (12% against 30%)"},
		// An unknown week counts as unused; close percentages keep a decimal.
		{Policy{Strategy: Expiring}, rep("u", 12, 42*time.Minute, -1), []*Report{rep("u", 12, 42*time.Minute, -1), rep("v", 12, 42*time.Minute, 30)}, "its 5-hour window resets in 42m, as v's does, and it has as much of its 5 hours used (12%) but less of its week (unknown, counted as unused, against 30%)"},
		{Policy{Strategy: Expiring}, rep("p", 12.2, 42*time.Minute, 20), []*Report{rep("p", 12.2, 42*time.Minute, 20), rep("q", 12.4, 42*time.Minute, 20)}, "its 5-hour window resets in 42m, as q's does, and it has less of its 5 hours used (12.2% against 12.4%)"},
		{Policy{Strategy: ExpiringWeekly}, rep("c", 12, time.Hour, -1), nil, "its weekly reset is unknown (12% of its 5 hours used)"},
		{Policy{MaxUsage: 10}, a, []*Report{a, b}, "every account is at 10% or more; it has the lowest use, 12% of its 5 hours used"},
		{Policy{}, d, []*Report{d, e}, "52% of its 5 hours used, within 3 points of e's 50%, with less of its week used (10% against 60%)"},
		{Policy{MaxUsage: 30}, d, []*Report{d, e}, "every account is at 30% or more; 52% of its 5 hours used, within 3 points of e's 50%, with less of its week used (10% against 60%)"},
		{Policy{}, rep("c", -1, 0, -1), nil, ""},
	}
	for _, c := range cases {
		if got := c.policy.Why(c.in, c.from, fixedNow); got != c.want {
			t.Errorf("%+v for %s: got %q, want %q", c.policy, c.in.Name, got, c.want)
		}
	}
}

// Use says what Why says without comparing the account with the others:
// for an account taken while a better one was passed over.
func TestPolicyUse(t *testing.T) {
	a, b := rep("a", 12, 42*time.Minute, 41), sessions(rep("b", 30, time.Hour, 20), 1)
	cases := []struct {
		policy Policy
		in     *Report
		want   string
	}{
		{Policy{}, a, "12% of its 5 hours used"},
		{Policy{Strategy: Expiring}, a, "its 5-hour window resets in 42m (12% of its 5 hours used)"},
		{Policy{Strategy: Balance}, b, "80% of its week is left, resetting in 3d 0h; 1 running"},
		{Policy{MaxUsage: 10}, a, "12% of its 5 hours used"},
		{Policy{MaxUsage: 10, Strategy: Balance}, b, "30% of its 5 hours used"},
		{Policy{Strategy: ExpiringWeekly}, a, "its week resets in 3d 0h (41% of its week used)"},
		{Policy{MaxUsage: 10, Strategy: ExpiringWeekly}, a, "12% of its 5 hours used"},
		{Policy{}, rep("c", -1, 0, -1), ""},
	}
	for _, c := range cases {
		if got := c.policy.Use(c.in, fixedNow); got != c.want {
			t.Errorf("%+v for %s: got %q, want %q", c.policy, c.in.Name, got, c.want)
		}
	}
}

func repName(r *Report) string {
	if r == nil {
		return ""
	}
	return r.Name
}

func TestPolicyChoose(t *testing.T) {
	h := time.Hour
	cases := []struct {
		name   string
		policy Policy
		in     []*Report
		want   string
	}{
		{"lowest 5-hour usage", Policy{}, []*Report{rep("a", 60, time.Hour, 10), rep("b", 20, 3*time.Hour, 10)}, "b"},
		{"weekly breaks a 5-hour tie", Policy{}, []*Report{rep("a", 40, time.Hour, 70), rep("b", 40, time.Hour, 20)}, "b"},
		{"weekly breaks a tie when all are over", Policy{MaxUsage: 30}, []*Report{rep("a", 50, time.Hour, 60), rep("b", 50, time.Hour, 10)}, "b"},
		{"within 3 points the week decides", Policy{}, []*Report{rep("a", 10, time.Hour, 90), rep("b", 12, time.Hour, 50)}, "b"},
		{"3 points still count", Policy{}, []*Report{rep("a", 10, time.Hour, 90), rep("b", 13, time.Hour, 50)}, "b"},
		{"over 3 points the 5 hours decide", Policy{}, []*Report{rep("a", 10, time.Hour, 90), rep("b", 13.5, time.Hour, 0)}, "a"},
		// c is within 3 points of b but not of a, the lowest: not taken.
		{"3 points from the lowest", Policy{}, []*Report{rep("a", 10, time.Hour, 90), rep("b", 12, time.Hour, 50), rep("c", 14, time.Hour, 10)}, "b"},
		{"3 points from the lowest, in any order", Policy{}, []*Report{rep("c", 14, time.Hour, 10), rep("b", 12, time.Hour, 50), rep("a", 10, time.Hour, 90)}, "b"},
		{"within 3 points when all are over", Policy{MaxUsage: 30}, []*Report{rep("a", 50, time.Hour, 60), rep("b", 52, time.Hour, 10)}, "b"},
		{"expiring keeps its own order", Policy{Strategy: Expiring}, []*Report{rep("a", 10, time.Hour, 90), rep("b", 12, time.Hour, 10)}, "a"},
		{"full is skipped", Policy{}, []*Report{rep("a", 100, time.Hour, 10), rep("b", 90, time.Hour, 10)}, "b"},
		{"weekly full is skipped", Policy{}, []*Report{rep("a", 5, time.Hour, 100), rep("b", 90, time.Hour, 10)}, "b"},
		{"unknown is skipped", Policy{}, []*Report{rep("a", -1, 0, 10), rep("b", 90, time.Hour, 10)}, "b"},
		{"nothing left", Policy{}, []*Report{rep("a", 100, time.Hour, 10)}, ""},
		{"below the threshold first", Policy{MaxUsage: 80}, []*Report{rep("a", 85, time.Hour, 10), rep("b", 70, time.Hour, 79)}, "b"},
		{"weekly over the threshold", Policy{MaxUsage: 80}, []*Report{rep("a", 10, time.Hour, 85), rep("b", 70, time.Hour, 20)}, "b"},
		{"overflow when all are over", Policy{MaxUsage: 80}, []*Report{rep("a", 95, time.Hour, 10), rep("b", 85, time.Hour, 10)}, "b"},
		{"expiring takes the soonest reset", Policy{Strategy: Expiring}, []*Report{rep("a", 10, 4*time.Hour, 10), rep("b", 50, 30*time.Minute, 10)}, "b"},
		{"expiring still skips full", Policy{Strategy: Expiring}, []*Report{rep("a", 10, 4*time.Hour, 10), rep("b", 100, 30*time.Minute, 10)}, "a"},
		{"model window counts", Policy{Model: "opus"}, []*Report{
			rep("a", 10, time.Hour, 10, Scoped{Name: "Opus", Window: Window{Percent: 100, Known: true}}),
			rep("b", 50, time.Hour, 10, Scoped{Name: "Opus", Window: Window{Percent: 20, Known: true}}),
		}, "b"},
		{"other model windows do not", Policy{Model: "claude-sonnet-5-5"}, []*Report{
			rep("a", 10, time.Hour, 10, Scoped{Name: "Opus", Window: Window{Percent: 100, Known: true}}),
			rep("b", 50, time.Hour, 10),
		}, "a"},
		{"logged out is skipped", Policy{}, []*Report{{Name: "a", Status: StatusLoggedOut, Limits: rep("a", 1, time.Hour, 1).Limits}, rep("b", 50, time.Hour, 10)}, "b"},
		// a: 90% left over 3 days (30/day); b: 50% left over 1 day (50/day).
		{"balance takes the week that would go unused", Policy{Strategy: Balance}, []*Report{rep("a", 10, time.Hour, 10), weekIn(rep("b", 60, time.Hour, 50), 24*time.Hour)}, "b"},
		{"balance counts running sessions", Policy{Strategy: Balance}, []*Report{rep("a", 10, time.Hour, 10), sessions(weekIn(rep("b", 60, time.Hour, 50), 24*time.Hour), 3)}, "a"},
		{"balance still skips full", Policy{Strategy: Balance}, []*Report{rep("a", 10, time.Hour, 10), weekIn(rep("b", 100, time.Hour, 50), 24*time.Hour)}, "a"},
		{"expiring-weekly takes the soonest weekly reset", Policy{Strategy: ExpiringWeekly}, []*Report{rep("a", 10, h, 10), weekIn(rep("b", 60, h, 80), 24*h)}, "b"},
		{"expiring-weekly puts an unknown week last", Policy{Strategy: ExpiringWeekly}, []*Report{rep("a", 50, h, -1), weekIn(rep("b", 60, h, 80), 48*h)}, "b"},
		{"expiring-weekly puts a passed reset last", Policy{Strategy: ExpiringWeekly}, []*Report{weekIn(rep("a", 10, h, 10), -h), weekIn(rep("b", 60, h, 80), 48*h)}, "b"},
		{"expiring-weekly breaks a tie by 5-hour use", Policy{Strategy: ExpiringWeekly}, []*Report{rep("a", 40, h, 10), rep("b", 20, h, 10)}, "b"},
		{"expiring-weekly with no known reset goes by 5-hour use", Policy{Strategy: ExpiringWeekly}, []*Report{rep("a", 40, h, -1), rep("b", 20, h, -1)}, "b"},
		{"expiring-weekly still skips full", Policy{Strategy: ExpiringWeekly}, []*Report{weekIn(rep("a", 100, h, 10), 24*h), rep("b", 50, h, 10)}, "b"},
		{"expiring-weekly keeps below the threshold first", Policy{Strategy: ExpiringWeekly, MaxUsage: 80}, []*Report{weekIn(rep("a", 10, h, 85), 24*h), rep("b", 50, h, 10)}, "b"},
		{"expiring-weekly over the threshold goes by headroom", Policy{Strategy: ExpiringWeekly, MaxUsage: 30}, []*Report{weekIn(rep("a", 60, h, 40), 24*h), rep("b", 40, h, 40)}, "b"},
		{"expiring-weekly counts a full model window", Policy{Strategy: ExpiringWeekly, Model: "opus"}, []*Report{
			weekIn(rep("a", 10, h, 10, Scoped{Name: "Opus", Window: Window{Percent: 100, Known: true}}), 24*h),
			rep("b", 50, h, 10),
		}, "b"},
	}
	for _, c := range cases {
		if got := repName(c.policy.Choose(c.in, fixedNow)); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestPolicyFreeAt(t *testing.T) {
	// Only full accounts block a choice (over the threshold still overflows),
	// so FreeAt is when the first of them has a window reset.
	p := Policy{MaxUsage: 80}
	in := []*Report{
		rep("a", 100, 2*time.Hour, 10),     // 5-hour full: free in 2h
		rep("b", 50, 4*time.Hour, 100),     // weekly full: free in 72h
		rep("c", 100, 30*time.Minute, 100), // both full: free when the later one resets, 72h
		rep("d", -1, 0, 10),                // unknown: no time
	}
	if got := p.FreeAt(in, fixedNow); !got.Equal(fixedNow.Add(2 * time.Hour)) {
		t.Fatalf("FreeAt %v", got.Sub(fixedNow))
	}
	if got := p.FreeAt([]*Report{rep("d", -1, 0, -1)}, fixedNow); !got.IsZero() {
		t.Fatalf("unknown only: %v", got)
	}
}

func TestPolicyCheck(t *testing.T) {
	for _, bad := range []Policy{{MaxUsage: -1}, {MaxUsage: 101}, {Strategy: "random"}} {
		if bad.Check() == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
	if (Policy{MaxUsage: 80, Strategy: Expiring}).Check() != nil || (Policy{Strategy: Balance}).Check() != nil || (Policy{Strategy: ExpiringWeekly}).Check() != nil || (Policy{}).Check() != nil {
		t.Fatal("valid policy refused")
	}
	if err := (Policy{Strategy: "random"}).Check(); err == nil || !strings.Contains(err.Error(), `"expiring-weekly"`) {
		t.Fatalf("the error does not name expiring-weekly: %v", err)
	}
}

// Full is the limit Choose sees: the 5-hour, weekly and --model windows.
func TestPolicyFull(t *testing.T) {
	opus := Scoped{Name: "Opus", Window: Window{Percent: 100, Known: true}}
	cases := []struct {
		policy Policy
		in     *Report
		want   bool
	}{
		{Policy{}, nil, false},
		{Policy{}, &Report{Name: "x"}, false},
		{Policy{}, rep("a", 100, time.Hour, 10), true},
		{Policy{}, rep("a", 20, time.Hour, 100), true},
		{Policy{}, rep("a", 20, time.Hour, 10, opus), false},
		{Policy{Model: "opus"}, rep("a", 20, time.Hour, 10, opus), true},
		{Policy{Model: "sonnet"}, rep("a", 20, time.Hour, 10, opus), false},
		{Policy{Model: "opus"}, rep("a", 20, time.Hour, 10, Scoped{Name: "Opus", Window: Window{Percent: 100}}), false}, // unknown
	}
	for i, tc := range cases {
		if got := tc.policy.Full(tc.in); got != tc.want {
			t.Errorf("%d: %v", i, got)
		}
	}
}

func prio(r *Report, n int) *Report {
	r.Priority = n
	return r
}

// The lowest priority number with room goes first, ahead of auto_max_usage
// and the strategy; accounts without a priority (0) go after the others.
func TestChoosePriority(t *testing.T) {
	cases := []struct {
		name   string
		policy Policy
		in     []*Report
		want   string
	}{
		{"lower number first", Policy{}, []*Report{prio(rep("a", 10, time.Hour, 10), 2), prio(rep("b", 60, time.Hour, 60), 1)}, "b"},
		{"before auto_max_usage", Policy{MaxUsage: 50}, []*Report{prio(rep("a", 10, time.Hour, 10), 2), prio(rep("b", 60, time.Hour, 60), 1)}, "b"},
		{"full skipped", Policy{}, []*Report{prio(rep("a", 10, time.Hour, 10), 2), prio(rep("b", 100, time.Hour, 60), 1)}, "a"},
		{"unknown skipped", Policy{}, []*Report{prio(rep("a", 10, time.Hour, 10), 2), prio(rep("b", -1, 0, -1), 1)}, "a"},
		{"unset last", Policy{}, []*Report{rep("a", 0, time.Hour, 0), prio(rep("b", 90, time.Hour, 90), 3)}, "b"},
		{"tie uses strategy", Policy{}, []*Report{prio(rep("a", 40, time.Hour, 10), 1), prio(rep("b", 20, time.Hour, 10), 1), prio(rep("c", 0, time.Hour, 0), 2)}, "b"},
		{"tie uses auto_max_usage", Policy{MaxUsage: 50}, []*Report{prio(rep("a", 20, time.Hour, 60), 1), prio(rep("b", 40, time.Hour, 10), 1)}, "b"},
		{"none set", Policy{}, []*Report{rep("a", 40, time.Hour, 10), rep("b", 20, time.Hour, 10)}, "b"},
	}
	for _, c := range cases {
		got := c.policy.Choose(c.in, fixedNow)
		if got == nil || got.Name != c.want {
			t.Errorf("%s: got %v, want %s", c.name, got, c.want)
		}
	}
}

func TestPolicyWhyPriority(t *testing.T) {
	a, b := prio(rep("a", 60, time.Hour, 60), 1), prio(rep("b", 10, time.Hour, 10), 2)
	c := rep("c", 10, time.Hour, 10)
	full := prio(rep("f", 100, time.Hour, 60), 1)
	// a's Opus window is full, so under the Opus policy it was never a choice.
	opusFull := prio(rep("o", 10, time.Hour, 10, Scoped{Name: "Opus", Window: Window{Percent: 100, Known: true}}), 1)
	plain := rep("p", 20, time.Hour, 10)
	cases := []struct {
		policy Policy
		in     *Report
		from   []*Report
		want   string
	}{
		{Policy{Model: "opus"}, plain, []*Report{opusFull, plain}, "20% of its 5 hours used, the least"},
		{Policy{}, a, []*Report{a, b}, "priority 1; 60% of its 5 hours used, the least"},
		{Policy{MaxUsage: 50}, a, []*Report{a, b}, "priority 1; every account of that priority is at 50% or more; it has the lowest use, 60% of its 5 hours used"},
		{Policy{}, c, []*Report{full, c}, "10% of its 5 hours used, the least"}, // the full one was never a choice
		{Policy{}, b, []*Report{b, prio(rep("d", 20, time.Hour, 10), 2)}, "10% of its 5 hours used, the least"},
	}
	for _, k := range cases {
		if got := k.policy.Why(k.in, k.from, fixedNow); got != k.want {
			t.Errorf("%+v for %s: got %q, want %q", k.policy, k.in.Name, got, k.want)
		}
	}
	for _, k := range []struct {
		in   []*Report
		want bool
	}{{[]*Report{a, b}, true}, {[]*Report{b, c}, true}, {[]*Report{c, rep("e", 1, time.Hour, 1)}, false}} {
		if got := (Policy{}).Ranked(k.in); got != k.want {
			t.Errorf("Ranked(%s, %s) = %v, want %v", k.in[0].Name, k.in[1].Name, got, k.want)
		}
	}
}

// Share counts the room up to MaxUsage and, over it, up to 100%, in every
// window the policy judges by, the model's too.
func TestPolicyShare(t *testing.T) {
	opus := func(pct float64) Scoped { return Scoped{Name: "Opus", Window: Window{Percent: pct, Known: true}} }
	cases := []struct {
		name   string
		policy Policy
		from   []*Report
		want   map[string]int
	}{
		{"by room", Policy{}, []*Report{rep("a", 20, time.Hour, 10), rep("b", 60, time.Hour, 10)}, map[string]int{"a": 8, "b": 4}},
		{"up to max", Policy{MaxUsage: 80}, []*Report{rep("a", 20, time.Hour, 10), rep("b", 70, time.Hour, 10), rep("over", 85, time.Hour, 10)}, map[string]int{"a": 11, "b": 1}},
		{"over max, by the model's week", Policy{MaxUsage: 80, Model: "opus"}, []*Report{rep("a", 10, time.Hour, 10, opus(99)), rep("b", 50, time.Hour, 50, opus(82))}, map[string]int{"b": 12}},
		{"full", Policy{}, []*Report{rep("a", 100, time.Hour, 10)}, map[string]int{"": 12}},
	}
	for _, c := range cases {
		got := map[string]int{}
		for range 12 {
			name := ""
			if r := c.policy.Share(c.from, func(r *Report) int { return got[r.Name] }, fixedNow); r != nil {
				name = r.Name
			}
			got[name]++
		}
		if !maps.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func line(r *Report, max float64) *Report {
	r.MaxUsage = max
	return r
}

func off(r *Report) *Report {
	r.SkipAuto = true
	return r
}

// An account's own line (max_usage) stands in for auto_max_usage unless
// --max-usage was given; auto_max_weekly is the line of the weekly and model
// windows, and then the others count for the 5-hour window only.
func TestPolicyLines(t *testing.T) {
	h := time.Hour
	opus := func(pct float64) Scoped { return Scoped{Name: "Opus", Window: Window{Percent: pct, Known: true}} }
	cases := []struct {
		name   string
		policy Policy
		in     []*Report
		want   string
	}{
		{"over its own line", Policy{MaxUsage: 80}, []*Report{line(rep("a", 50, h, 10), 40), rep("b", 70, h, 10)}, "b"},
		{"its own line is above the global one", Policy{MaxUsage: 40}, []*Report{line(rep("a", 50, h, 10), 60), rep("b", 45, h, 10)}, "a"},
		{"--max-usage wins over its own line", Policy{MaxUsage: 80, Fixed: true}, []*Report{line(rep("a", 50, h, 10), 40), rep("b", 70, h, 10)}, "a"},
		{"its own line counts for the week too", Policy{}, []*Report{line(rep("a", 10, h, 70), 60), rep("b", 50, h, 10)}, "b"},
		{"with a weekly line, its own is for the 5 hours", Policy{MaxWeekly: 95}, []*Report{line(rep("a", 10, h, 70), 60), rep("b", 50, h, 10)}, "a"},
		{"the week against the weekly line", Policy{MaxUsage: 50, MaxWeekly: 95}, []*Report{rep("a", 10, h, 90), rep("b", 30, h, 20)}, "a"},
		{"a weekly line below the 5-hour one", Policy{MaxUsage: 90, MaxWeekly: 50}, []*Report{rep("a", 10, h, 60), rep("b", 80, h, 20)}, "b"},
		{"the 5 hours still against auto_max_usage", Policy{MaxUsage: 50, MaxWeekly: 95}, []*Report{rep("a", 60, h, 10), rep("b", 40, h, 90)}, "b"},
		{"the model's week against the weekly line", Policy{MaxUsage: 50, MaxWeekly: 95, Model: "opus"}, []*Report{rep("a", 10, h, 10, opus(96)), rep("b", 40, h, 10, opus(90))}, "b"},
		{"over every line: headroom", Policy{MaxUsage: 50, MaxWeekly: 60}, []*Report{rep("a", 70, h, 10), rep("b", 20, h, 80)}, "b"},
		{"full under a weekly line", Policy{MaxWeekly: 100}, []*Report{rep("a", 10, h, 100), rep("b", 90, h, 99)}, "b"},
		{"auto off is never chosen", Policy{}, []*Report{off(rep("a", 10, h, 10)), rep("b", 90, h, 10)}, "b"},
		{"auto off, the only one", Policy{}, []*Report{off(rep("a", 10, h, 10))}, ""},
	}
	for _, c := range cases {
		if got := repName(c.policy.Choose(c.in, fixedNow)); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
	for _, bad := range []Policy{{MaxWeekly: -1}, {MaxWeekly: 101}} {
		if err := bad.Check(); err == nil || !strings.Contains(err.Error(), "auto_max_weekly") {
			t.Errorf("%+v: %v", bad, err)
		}
	}
	if err := (Policy{MaxUsage: 80, MaxWeekly: 97}).Check(); err != nil {
		t.Error(err)
	}
}

// Why names the line only when every account goes by one; Share counts the
// room below each window's line; an account with auto off does not hold up
// a wait, but is still told to be full.
func TestPolicyLinesWhyShareFreeAt(t *testing.T) {
	h := time.Hour
	a, b := line(rep("a", 50, h, 10), 40), rep("b", 85, h, 10)
	if got, want := (Policy{MaxUsage: 80}).Why(a, []*Report{a, b}, fixedNow), "every account is at or over the usage set for it; it has the lowest use, 50% of its 5 hours used"; got != want {
		t.Errorf("own lines: %q", got)
	}
	if got, want := (Policy{MaxUsage: 40, Fixed: true}).Why(a, []*Report{a, b}, fixedNow), "every account is at 40% or more; it has the lowest use, 50% of its 5 hours used"; got != want {
		t.Errorf("--max-usage: %q", got)
	}
	c, d := rep("c", 20, h, 96), rep("d", 60, h, 97)
	if got, want := (Policy{MaxUsage: 50, MaxWeekly: 95}).Why(c, []*Report{c, d}, fixedNow), "every account is at or over the usage set for it; it has the lowest use, 20% of its 5 hours used"; got != want {
		t.Errorf("a weekly line: %q", got)
	}
	// The accounts passed over for being at their lines are named.
	if got, want := (Policy{MaxUsage: 50, MaxWeekly: 99}).Why(c, []*Report{c, d}, fixedNow), "20% of its 5 hours used, the least; d is at or over the usage set for it"; got != want {
		t.Errorf("below both lines: %q", got)
	}
	low := rep("low", 30, h, 10)
	if got, want := (Policy{MaxUsage: 80}).Why(low, []*Report{low, rep("x", 10, h, 90), rep("y", 5, h, 85)}, fixedNow), "30% of its 5 hours used, the least; x and y are at 80% or more"; got != want {
		t.Errorf("one line: %q", got)
	}
	if got, want := (Policy{MaxUsage: 80}).Why(low, []*Report{low, rep("x", 50, h, 10)}, fixedNow), "30% of its 5 hours used, the least"; got != want {
		t.Errorf("none passed over: %q", got)
	}
	if got, want := (Policy{MaxUsage: 50, MaxWeekly: 95}).Use(c, fixedNow), "20% of its 5 hours used"; got != want {
		t.Errorf("Use: %q", got)
	}

	// e: 30 points below its 5-hour line, 5 below the weekly one; f: 20 and 45.
	e, f := rep("e", 20, h, 90), rep("f", 30, h, 50)
	got := map[string]int{}
	for range 10 {
		r := (Policy{MaxUsage: 50, MaxWeekly: 95}).Share([]*Report{e, f}, func(r *Report) int { return got[r.Name] }, fixedNow)
		got[r.Name]++
	}
	if want := map[string]int{"e": 2, "f": 8}; !maps.Equal(got, want) {
		t.Errorf("Share: %v, want %v", got, want)
	}

	full := off(rep("g", 100, 2*h, 10))
	if !(Policy{}).Full(full) {
		t.Error("an account with auto off at 100% is not full")
	}
	if at := (Policy{}).FreeAt([]*Report{full, rep("i", 100, 3*h, 10)}, fixedNow); !at.Equal(fixedNow.Add(3 * h)) {
		t.Errorf("FreeAt counts the account with auto off: %v", at.Sub(fixedNow))
	}
	if got := (Policy{}).Share([]*Report{full, off(rep("j", 10, h, 10))}, func(*Report) int { return 0 }, fixedNow); got != nil {
		t.Errorf("Share took %s, which has auto off", got.Name)
	}
}
