package tui

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/jhyunwoo/ccam/internal/tokens"
)

// tokensDash opens the Tokens tab at 2026-12-02 14:30 local time.
func tokensDash(t *testing.T, f *fake, w, h int) (*Dashboard, tea.Model) {
	t.Helper()
	d := dash(f)
	d.now = func() time.Time { return time.Date(2026, 12, 2, 14, 30, 0, 0, time.Local) }
	d.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return d, press(t, d, "right", "right")
}

// ago is what account used in the hour n hours before 14:00.
func ago(n int, account string, sent, received, cached int64, calls int) tokens.Hour {
	return tokens.Hour{At: time.Date(2026, 12, 2, 14-n, 0, 0, 0, time.Local), Account: account,
		Count: tokens.Count{Sent: sent, Received: received, CacheRead: cached, Calls: calls}}
}

func TestTokensTabHoursDaysAndAccounts(t *testing.T) {
	f := newFake(t)
	f.hours = []tokens.Hour{
		ago(30, "work", 50e6, 0, 0, 7), ago(2, "personal", 2e6, 1000, 1e6, 3), ago(2, "work", 2e6, 0, 2e6, 1), ago(0, "work", 900e3, 100e3, 0, 2),
	}
	f.hours[0].Unpriced, f.hours[1].Cost, f.hours[2].Cost, f.hours[3].Cost = 7, 1234.5, 0.25, 5.6
	_, m := tokensDash(t, f, 100, 40)
	s := screen(m)
	for _, want := range []string{
		"Tokens per hour · all accounts · 24h 5.0M ($1,240) · 7d 55.0M ($1,240+) · counted at 14:30",
		"Hour          Tokens       Cost     Sent  Received  From cache  Requests",
		"❯  12-02 14:00     1.0M      $5.60   900.0k    100.0k          0%         2",
		"   12-02 13:00        -          -        -         -           -         -",
		"   12-02 12:00     4.0M     $1,235     4.0M      1.0k         75%         4",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("no %q in\n%s", want, s)
		}
	}
	// One account, then the next one with tokens, then all of them again.
	m = press(t, m, "a")
	if s := screen(m); !strings.Contains(s, "Tokens per hour · personal ·") || !strings.Contains(s, "12-02 12:00     2.0M") || !strings.Contains(s, "12-02 14:00        -") {
		t.Errorf("personal:\n%s", s)
	}
	m = press(t, m, "a")
	if s := screen(m); !strings.Contains(s, "Tokens per hour · work ·") {
		t.Errorf("work:\n%s", s)
	}
	m = press(t, m, "a", "d")
	if s := screen(m); !strings.Contains(s, "Tokens per day · all accounts") || !strings.Contains(s, "❯  2026-12-02     5.0M") ||
		!strings.Contains(s, "   2026-12-01    50.0M") || !strings.Contains(s, "   2026-11-26        -") {
		t.Errorf("days:\n%s", s)
	}
	if n := count(f.calls, "tokens"); n != 1 {
		t.Errorf("counted %d times", n)
	}
	if press(t, m, "r"); count(f.calls, "tokens") != 2 {
		t.Error("r did not count again")
	}
}

// The chart: the newest hour on the right, columns as high as their share
// of the highest one shown, the selected one marked on the axis.
func TestTokenChart(t *testing.T) {
	f := newFake(t)
	f.hours = []tokens.Hour{ago(23, "work", 800, 0, 0, 1), ago(3, "work", 400, 0, 0, 1), ago(1, "work", 1, 0, 0, 1), ago(0, "work", 100, 0, 0, 1)}
	d, _ := tokensDash(t, f, 80, 30)
	chart := func(cur, height int) string {
		var out []string
		for _, l := range d.tokenChart(d.tokenRows(), cur, 80, height) {
			out = append(out, strings.TrimRight(ansi.Strip(l), " "))
		}
		return strings.Join(out, "\n")
	}
	if got, want := chart(1, 4), strings.TrimPrefix(`
    800 │█
        │█
    400 │█                   █
        │█                   █ ▁▄
      0 └──────────────────────▲─
                  12-02       12:00`, "\n"); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	// An hour the chart has no room for scrolls into view.
	f.hours = append(f.hours, ago(300, "work", 1600, 0, 0, 1))
	d, _ = tokensDash(t, f, 80, 30)
	if got := chart(300, 4); !strings.HasPrefix(got, "   1.6k │█\n") || !strings.Contains(got, "0 └▲─") {
		t.Errorf("scrolled:\n%s", got)
	}
}

// The first count takes a while, so the tab says what it does; an error
// takes its place, or shows above the hours when only the saving failed.
func TestTokensTabWaitsAndFails(t *testing.T) {
	f := newFake(t)
	d := dash(f)
	d.tab = tabTokens
	if d.openTab() == nil || !strings.Contains(screen(d), "Counting the tokens in this computer's conversations.") {
		t.Fatalf("while it counts:\n%s", screen(d))
	}
	// A second count waits for the first one.
	d.loaded[tabTokens] = false
	if d.openTab() != nil {
		t.Fatal("two counts at once")
	}
	if _, again := d.Update(tokensMsg{}); again == nil || !d.tokens.counting {
		t.Fatal("not counted again")
	}
	if d.Update(tokensMsg{}); !strings.Contains(screen(d), "No requests in the conversations on this computer.") {
		t.Fatalf("no conversations:\n%s", screen(d))
	}

	f.hourErr = errors.New("the disk is full")
	if _, m := tokensDash(t, f, 80, 24); !strings.Contains(screen(m), "✘ the disk is full") || strings.Contains(screen(m), "Hour ") {
		t.Fatalf("no hours:\n%s", screen(m))
	}
	f.hours = []tokens.Hour{ago(0, "work", 5, 0, 0, 1)}
	if _, m := tokensDash(t, f, 80, 24); !strings.Contains(screen(m), "✘ the disk is full") || !strings.Contains(screen(m), "❯  12-02 14:00") {
		t.Fatalf("hours and an error:\n%s", screen(m))
	}
}

// The chart goes on a short screen; on any the selected hour, the column
// heads and the key line stay.
func TestTokensTabFitsTheScreen(t *testing.T) {
	f := newFake(t)
	f.hours = []tokens.Hour{ago(200, "work", 999_900_000, 999_900, 0, 12345)}
	f.hours[0].Cost, f.hours[0].Unpriced = 123_456, 1
	for _, size := range [][2]int{{40, 12}, {60, 20}, {80, 24}, {100, 30}, {200, 60}} {
		w, h := size[0], size[1]
		d, m := tokensDash(t, f, w, h)
		for _, keys := range [][]string{nil, {"end"}, {"d"}, {"end"}} {
			m = press(t, m, keys...)
			lines := strings.Split(screen(m), "\n")
			if len(lines) > h || slices.ContainsFunc(lines, func(l string) bool {
				// A narrow screen cuts the tab names and the tab's description.
				return ansi.StringWidth(l) > w || strings.HasSuffix(l, symMore) && !strings.Contains(l, "Accounts") && !strings.Contains(l, "sent and received")
			}) {
				t.Errorf("%dx%d %v: does not fit:\n%s", w, h, keys, screen(m))
			}
			if s := screen(m); !strings.Contains(s, symCursor+"  ") || !strings.Contains(s, " Tokens  ") || strings.Contains(s, "▲") != (h >= 22) {
				t.Errorf("%dx%d %v:\n%s", w, h, keys, s)
			}
		}
		if n := len(d.tokenRows()); n != 9 { // 200 hours before 14:00 is 9 days back
			t.Errorf("%d days", n)
		}
	}
}

// A day has the hours of its local date: in a time zone that is not on a
// full hour, and on a day that starts at 1:00 as daylight saving skips
// midnight.
func TestTokenDaysAreLocalDates(t *testing.T) {
	old := time.Local
	t.Cleanup(func() { time.Local = old })
	for _, tc := range []struct {
		zone string
		at   [4]int // month, day, hour, minute
	}{{"Asia/Kolkata", [4]int{12, 2, 0, 10}}, {"America/Santiago", [4]int{9, 6, 1, 10}}, {"America/Havana", [4]int{3, 8, 12, 0}}, {"Asia/Seoul", [4]int{12, 2, 23, 59}}} {
		loc, err := time.LoadLocation(tc.zone)
		if err != nil {
			t.Skip(err) // no time zones on this computer
		}
		time.Local = loc
		at := time.Date(2026, time.Month(tc.at[0]), tc.at[1], tc.at[2], tc.at[3], 0, 0, loc)
		d := dash(newFake(t))
		d.now = func() time.Time { return at.Add(48 * time.Hour) }
		d.tokens = tokensTab{hours: []tokens.Hour{{At: tokens.HourOf(at), Account: "work", Count: tokens.Count{Sent: 5, Calls: 1}}}, at: at, days: true}
		var got []string
		for _, r := range d.tokenRows()[:4] {
			got = append(got, fmt.Sprint(r.at.Format("01-02 "), r.Calls))
		}
		var want []string
		for i, calls := range []int{0, 0, 1, 0} {
			want = append(want, fmt.Sprint(time.Date(2026, at.Month(), at.Day()+2-i, 12, 0, 0, 0, time.UTC).Format("01-02 "), calls))
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", tc.zone, got, want)
		}
	}
}

// Back on the tab while it still counts, the spinner turns again.
func TestTokensSpinnerGoesOn(t *testing.T) {
	d := dash(newFake(t))
	d.tickEvery = time.Millisecond
	d.tab, d.tokens.counting, d.loaded[tabTokens] = tabTokens, true, true
	if d.openTab() == nil || !d.ticking {
		t.Fatal("no tick")
	}
}
