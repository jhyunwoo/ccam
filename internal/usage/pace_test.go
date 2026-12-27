package usage

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// A week is ahead of pace when its usage is 15 points or more over the
// share of the week gone, counted to when the usage was measured.
func TestPaceOf(t *testing.T) {
	at := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	for _, tc := range []struct {
		name     string
		percent  float64
		left     time.Duration // from at to the reset
		ok       bool
		expected float64
		ahead    bool
		runsOut  time.Duration // from at; 0: not before the reset
	}{
		{"half the week gone, 70% used", 70, 84 * time.Hour, true, 50, true, 36 * time.Hour},
		{"14 points over is not ahead", 64, 84 * time.Hour, true, 50, false, 47*time.Hour + 15*time.Minute},
		{"15 points over is", 65, 84 * time.Hour, true, 50, true, 84 * time.Hour * 35 / 65},
		{"under even use", 20, 84 * time.Hour, true, 50, false, 0},
		{"full already", 100, 3 * day, true, 57.1, true, time.Nanosecond},
		{"nothing used", 0, 3 * day, true, 57.1, false, 0},
		{"the week's first day", 60, 6*day + time.Hour, false, 0, false, 0},
		{"a day in", 60, 6 * day, true, 14.3, true, 16 * time.Hour},
		{"reset passed", 60, -time.Hour, false, 0, false, 0},
		{"reset more than a week away", 60, 8 * day, false, 0, false, 0},
	} {
		p, ok := PaceOf(Window{Percent: tc.percent, ResetsAt: at.Add(tc.left), Known: true}, at)
		if ok != tc.ok || p.ExpectedPercent != tc.expected || p.Ahead != tc.ahead {
			t.Errorf("%s: %+v ok=%v", tc.name, p, ok)
		}
		switch {
		case tc.runsOut == 0 && !p.RunsOutAt.IsZero():
			t.Errorf("%s: runs out at %s, which is not before the reset", tc.name, p.RunsOutAt)
		case tc.runsOut != 0 && !p.RunsOutAt.Equal(at.Add(tc.runsOut).Truncate(time.Second)):
			t.Errorf("%s: runs out at %s, want %s", tc.name, p.RunsOutAt, at.Add(tc.runsOut))
		}
	}
	if _, ok := PaceOf(Window{Percent: 70, Known: true}, at); ok {
		t.Error("a window without a reset time has no pace")
	}
	if _, ok := PaceOf(Window{Percent: 70, ResetsAt: at.Add(84 * time.Hour)}, at); ok {
		t.Error("an unknown window has no pace")
	}
}

// The JSON carries the pace on the weekly and model windows, never on the
// 5-hour one, and the report it was made from stays as it was.
func TestWithPace(t *testing.T) {
	at := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	half := at.Add(84 * time.Hour)
	l := &Limits{FiveHour: window(90, at.Add(time.Hour)), Weekly: window(70, half),
		Scoped: []Scoped{{Name: "Fable", Window: window(10, half)}, {Name: "Opus", Window: window(5, at.Add(6*24*time.Hour+time.Hour))}}}
	r := Report{Name: "a", At: at, Limits: l}
	out := r.WithPace()
	if l.Weekly.Pace != nil || l.Scoped[0].Window.Pace != nil {
		t.Fatal("WithPace changed the report it was given")
	}
	got := out.Limits
	if got.FiveHour.Pace != nil || got.Weekly.Pace == nil || !got.Weekly.Pace.Ahead || got.Scoped[0].Window.Pace == nil || got.Scoped[0].Window.Pace.Ahead || got.Scoped[1].Window.Pace != nil {
		t.Fatalf("%+v", got)
	}
	data, _ := json.Marshal(out)
	if s := string(data); !strings.Contains(s, `"pace":{"expected_percent":50,"ahead":true,"runs_out_at":"2026-12-12T00:00:00Z"}`) ||
		!strings.Contains(s, `"pace":{"expected_percent":50,"ahead":false}`) || strings.Count(s, `"pace"`) != 2 {
		t.Fatalf("%s", s)
	}
	// What is saved has no pace: it is of the moment it is printed.
	if data, _ := json.Marshal(cached{At: at, Limits: l}); strings.Contains(string(data), "pace") {
		t.Fatalf("%s", data)
	}
}

func TestTableSaysAheadOfPace(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	at := now.Add(-2 * time.Hour) // the values are two hours old: the pace is that moment's
	half := at.Add(84 * time.Hour)
	lines := Table([]*Report{{Name: "a", Slot: 1, Status: StatusOK, Source: "cache", At: at, Limits: &Limits{
		FiveHour: window(99, now.Add(time.Hour)), Weekly: window(65, half), Scoped: []Scoped{{Name: "Fable", Window: window(64, half)}}}}}, RenderOptions{Now: now})
	want := []string{
		" 1 a  2h 0m ago (cached)",
		"   5-hour   ████████████████████  99%  resets in 1h 0m",
		"   Weekly   █████████████░░░░░░░  65%  resets in 3d 10h  ahead of pace",
		"   Fable    █████████████░░░░░░░  64%  resets in 3d 10h",
	}
	if got, exp := strings.Join(lines, "\n"), strings.Join(want, "\n"); got != exp {
		t.Fatalf("got\n%s\nwant\n%s", got, exp)
	}
	for _, l := range lines {
		if width.StringWidth(l) > 80 {
			t.Errorf("wider than 80 columns: %s", l)
		}
	}
}
