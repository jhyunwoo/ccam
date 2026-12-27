package usage

import (
	"strings"
	"testing"
	"time"
)

func TestUsableFirst(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	in := func(d time.Duration) time.Time { return now.Add(d) }
	rs := []*Report{
		{Name: "unknown", Status: StatusError},
		{Name: "week-full", Status: StatusOK, Limits: &Limits{FiveHour: window(100, in(time.Hour)), Weekly: window(100, in(50*time.Hour))}},
		{Name: "room", Status: StatusOK, Limits: &Limits{FiveHour: window(99, in(time.Hour)), Weekly: window(40, in(50*time.Hour))}},
		{Name: "no-reset", Status: StatusOK, Limits: &Limits{FiveHour: Window{Percent: 100, Known: true}, Weekly: window(100, in(time.Hour))}},
		{Name: "api", Status: StatusAPI},
		{Name: "five-full", Status: StatusOK, Limits: &Limits{FiveHour: window(100, in(2*time.Hour)), Weekly: window(40, in(50*time.Hour))}},
		{Name: "room2", Status: StatusOK, Limits: &Limits{FiveHour: window(0, in(time.Hour))}},
		// Only the limit Claude Code reported is known of it.
		{Name: "limit-only", Status: StatusError, Source: "limit", Limits: &Limits{Weekly: window(100, in(90*time.Minute))}},
		{Name: "logged-out", Status: StatusLoggedOut},
	}
	var got []string
	for _, r := range (Policy{}).UsableFirst(rs) {
		got = append(got, r.Name)
	}
	if want := "room room2 limit-only five-full week-full no-reset unknown api logged-out"; strings.Join(got, " ") != want {
		t.Fatalf("got  %s\nwant %s", strings.Join(got, " "), want)
	}
	if rs[0].Name != "unknown" {
		t.Fatal("UsableFirst reordered what it was given")
	}

	p := Policy{}
	if at, ok := p.UsableAt(rs[1]); !ok || !at.Equal(in(50*time.Hour)) {
		t.Errorf("the last of the full windows' resets: %s %v", at, ok)
	}
	if at, ok := p.UsableAt(rs[5]); !ok || !at.Equal(in(2*time.Hour)) {
		t.Errorf("a window with room does not count: %s %v", at, ok)
	}
	for _, i := range []int{0, 2, 3, 4} {
		if at, ok := p.UsableAt(rs[i]); ok {
			t.Errorf("%s: usable at %s", rs[i].Name, at)
		}
	}
	// A model's week counts when the choice is for that model.
	fable := &Report{Name: "f", Status: StatusOK, Limits: &Limits{FiveHour: window(10, in(time.Hour)), Scoped: []Scoped{{Name: "Fable", Window: window(100, in(30*time.Hour))}}}}
	if _, ok := p.UsableAt(fable); ok {
		t.Error("the Fable week counted without --model")
	}
	if at, ok := (Policy{Model: "fable"}).UsableAt(fable); !ok || !at.Equal(in(30*time.Hour)) {
		t.Errorf("with the model: %s %v", at, ok)
	}
}

// auto = false is about automatic choices: an account with room that is
// left out of them is still one with room.
func TestUsableFirstCountsAccountsLeftOut(t *testing.T) {
	w := func(p float64) Window { return Window{Percent: p, Known: true} }
	off := &Report{Name: "off", Status: StatusOK, SkipAuto: true, Limits: &Limits{FiveHour: w(10), Weekly: w(10)}}
	unknown := &Report{Name: "unknown", Status: StatusOK}
	got := Policy{}.UsableFirst([]*Report{unknown, off})
	if got[0] != off {
		t.Fatalf("first is %s, want off", got[0].Name)
	}
}
