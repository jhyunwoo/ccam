package usage

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// importRow is one row of another computer's `ccam usage --json`.
func importRow(email, org string, age float64, fiveHour float64, reset time.Time) string {
	return fmt.Sprintf(`{"name":"x","slot":1,"status":"ok","source":"live","email":%q,"org_uuid":%q,"age_seconds":%g,
		"limits":{"five_hour":{"percent":%g,"resets_at":%q,"known":true},"weekly":{"percent":30,"resets_at":%q,"known":true,"pace":{"expected_percent":1,"ahead":true}},
		"scoped":[{"name":"Fa\u001b[2Jble","window":{"percent":120,"resets_at":%q,"known":true}}]}}`,
		email, org, age, fiveHour, reset.Format(time.RFC3339), reset.Add(48*time.Hour).Format(time.RFC3339), reset.Add(48*time.Hour).Format(time.RFC3339))
}

func TestParseImport(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	reset := now.Add(2 * time.Hour)
	doc := "[" + strings.Join([]string{
		importRow("me@example.com", "org-1", 90, 42, reset),
		`{"name":"api","slot":2,"status":"api"}`,
		`{"name":"out","slot":3,"status":"logged_out","email":"o@example.com","org_uuid":"org-2"}`,
		// Only a limit record there: no measurement.
		`{"name":"lim","slot":4,"status":"error","source":"limit","email":"l@example.com","org_uuid":"org-3","age_seconds":5,"limits":{"five_hour":{"percent":100,"known":true},"weekly":{"percent":0,"known":false}}}`,
		// Taken over there from another computer, maybe this one.
		strings.Replace(importRow("me@example.com", "org-1", 1, 7, reset), `"age_seconds"`, `"source":"import","age_seconds"`, 1),
		// Whose it is was not known there.
		`{"name":"anon","slot":5,"status":"ok","age_seconds":5,"limits":{"five_hour":{"percent":1,"known":true},"weekly":{"percent":0,"known":false}}}`,
	}, ",") + "]"
	got, err := ParseImport([]byte(doc), 0, now)
	if err != nil || len(got) != 1 {
		t.Fatalf("%v %+v", err, got)
	}
	rd := got[0]
	if rd.Email != "me@example.com" || rd.OrgUUID != "org-1" || !rd.At.Equal(now.Add(-90*time.Second)) {
		t.Fatalf("%+v", rd)
	}
	l := rd.Limits
	if l.FiveHour != window(42, reset) || l.Weekly.Pace != nil || l.Weekly.Percent != 30 || len(l.Scoped) != 1 ||
		l.Scoped[0].Name != "Fa[2Jble" || l.Scoped[0].Window.Percent != 100 {
		t.Fatalf("%+v", l)
	}

	row := func(change func(string) string) string {
		return "[" + change(importRow("me@example.com", "org-1", 90, 42, reset)) + "]"
	}
	sub := func(old, new string) func(string) string {
		return func(s string) string {
			if !strings.Contains(s, old) {
				t.Fatalf("no %q in the row", old)
			}
			return strings.Replace(s, old, new, 1)
		}
	}
	for name, doc := range map[string]string{
		"not JSON":                `{"accounts":[]}`,
		"an older ccam's output":  row(sub(`"age_seconds":90,`, ``)),
		"a negative age":          row(sub(`"age_seconds":90`, `"age_seconds":-1`)),
		"output printed long ago": row(sub(`"age_seconds":90`, `"at":"`+now.Add(-2*time.Hour).Format(time.RFC3339)+`","age_seconds":90`)),
		"an age over a week":      row(sub(`"age_seconds":90`, `"age_seconds":604801`)),
		"an age out of range":     row(sub(`"age_seconds":90`, `"age_seconds":1e300`)),
		"a negative percentage":   row(sub(`"percent":42`, `"percent":-3`)),
		"a percentage as text":    row(sub(`"percent":42`, `"percent":"42"`)),
		"a 5-hour reset days off": row(sub(reset.Format(time.RFC3339), now.Add(7*time.Hour).Format(time.RFC3339))),
		"a weekly reset in 2099":  row(sub(reset.Add(48*time.Hour).Format(time.RFC3339), "2099-01-01T00:00:00Z")),
		"a time that is none":     row(sub(reset.Format(time.RFC3339), "tomorrow")),
		"a model without a name":  row(sub(`"name":"Fa\u001b[2Jble"`, `"name":"\u001b"`)),
		"too many model windows":  row(sub(`"scoped":[`, `"scoped":[`+strings.Repeat(`{"name":"m","window":{"percent":1,"known":true}},`, 16))),
	} {
		if got, err := ParseImport([]byte(doc), 0, now); err == nil {
			t.Errorf("%s was taken: %+v", name, got)
		}
	}
}

// What another computer measured is shown while it is the newest, is not
// saved over newer usage of this computer's, and keeps ccam from looking
// the account up only while a hold lasts.
func TestImportedUsage(t *testing.T) {
	ctx := context.Background()
	now := time.Now().Truncate(time.Second)
	e := newEnv(t)
	e.f.Now = func() time.Time { return now }
	a := e.account("a", "ok-new-format.json", future)
	dir := e.f.StateDir
	theirs := Limits{FiveHour: window(61, now.Add(time.Hour)), Weekly: window(30, now.Add(50*time.Hour))}

	e.f.writeCache("a", "live", cached{At: now.Add(-10 * time.Minute), Limits: &Limits{FiveHour: window(20, now.Add(time.Hour))}})
	if saved, err := SaveImport(dir, "a", theirs, now.Add(-10*time.Minute), now); err != nil || saved {
		t.Fatalf("usage as old as this computer's was saved: %v %v", saved, err)
	}
	if saved, err := SaveImport(dir, "a", theirs, now.Add(-2*time.Minute), now); err != nil || !saved {
		t.Fatalf("newer usage was not saved: %v %v", saved, err)
	}
	if saved, _ := SaveImport(dir, "a", Limits{FiveHour: window(1, now.Add(time.Hour))}, now.Add(-3*time.Minute), now); saved {
		t.Fatal("older usage replaced what was handed over before")
	}
	if r := e.f.Fetch(ctx, a, Options{Source: "cache"}); r.Source != "import" || r.Limits.FiveHour.Percent != 61 || !r.At.Equal(now.Add(-2*time.Minute)) {
		t.Fatalf("saved values: %+v", r)
	}
	if r := Saved(dir, "a", now); r.Source != "import" || r.Limits.FiveHour.Percent != 61 {
		t.Fatalf("Saved: %+v", r)
	}
	if lines := strings.Join(Table([]*Report{{Name: "a", Slot: 1, Status: StatusOK, Source: "import", At: now.Add(-2 * time.Minute), Limits: &theirs, Held: now.Add(8 * time.Minute)}},
		RenderOptions{Now: now, Verbose: true}), "\n"); !strings.Contains(lines, "2m ago (cached)") || !strings.Contains(lines, "source: measured on another computer") || !strings.Contains(lines, "not looked up for 8m") {
		t.Fatalf("%s", lines)
	}

	// Without a hold ccam looks the account up as before.
	if r := e.f.Fetch(ctx, a, Options{}); r.Source != "live" || e.hits.Load() != 1 || !r.Held.IsZero() {
		t.Fatalf("no hold: %+v hits=%d", r, e.hits.Load())
	}
	// A hold: no lookup, by ccam or by Claude Code, whatever the cache's age.
	until := now.Add(8 * time.Minute)
	if err := SetHold(dir, "a", until, now); err != nil {
		t.Fatal(err)
	}
	e.f.Probe = func(context.Context, Account) ([]byte, error) { t.Error("Claude Code was started"); return nil, nil }
	for _, opt := range []Options{{}, {NoCache: true}, {Source: "claude"}, {Refresh: true}} {
		if r := e.f.Fetch(ctx, a, opt); e.hits.Load() != 1 || r.Status != StatusOK || r.Limits == nil || !r.Held.Equal(until) {
			t.Fatalf("%+v held: %+v hits=%d", opt, r, e.hits.Load())
		}
	}
	// It ends at its time, and when it is taken back.
	e.f.Now = func() time.Time { return until }
	if r := e.f.Fetch(ctx, a, Options{NoCache: true}); e.hits.Load() != 2 || !r.Held.IsZero() {
		t.Fatalf("after the hold: %+v hits=%d", r, e.hits.Load())
	}
	e.f.Now = func() time.Time { return now }
	if err := SetHold(dir, "a", now, now); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "a.hold")); !os.IsNotExist(err) {
		t.Fatalf("the hold's file is still there: %v", err)
	}
	if err := SetHold(dir, "a", now, now); err != nil {
		t.Fatalf("ending a hold twice: %v", err)
	}
	// A hold longer than ccam sets is not one of its own.
	os.WriteFile(filepath.Join(dir, "a.hold"), []byte(now.Add(48*time.Hour).Format(time.RFC3339)), 0o600)
	if r := e.f.Fetch(ctx, a, Options{NoCache: true}); e.hits.Load() != 3 || !r.Held.IsZero() {
		t.Fatalf("a hold of two days: %+v hits=%d", r, e.hits.Load())
	}
	// With nothing saved, a hold does not leave the account unknown.
	b := e.account("b", "ok-new-format.json", future)
	SetHold(dir, "b", until, now)
	if r := e.f.Fetch(ctx, b, Options{}); r.Source != "live" || r.Limits == nil {
		t.Fatalf("held with nothing saved: %+v", r)
	}

	for _, p := range []string{"a.import.json", "a.hold"} {
		found := false
		for _, c := range CachePaths(dir, "a") {
			found = found || c == filepath.Join(dir, p)
		}
		if !found {
			t.Errorf("CachePaths leaves out %s: rename and remove would not see it", p)
		}
	}
}

// A limit Claude Code reported here stays, whatever another computer says
// of that window and however long after the limit it measured it.
func TestImportDoesNotLiftALimit(t *testing.T) {
	ctx := context.Background()
	now := time.Now().Truncate(time.Second)
	reset := now.Add(3 * time.Hour)
	e := newEnv(t)
	e.f.Now = func() time.Time { return now }
	a := e.account("a", "boom", future)
	dir := e.f.StateDir
	if err := SaveLimit(dir, "a", "five_hour", reset, now.Add(-30*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if saved, err := SaveImport(dir, "a", Limits{FiveHour: window(12, reset), Weekly: window(30, now.Add(50*time.Hour))}, now.Add(-time.Minute), now); err != nil || !saved {
		t.Fatalf("%v %v", saved, err)
	}
	for _, r := range []Report{e.f.Fetch(ctx, a, Options{}), e.f.Fetch(ctx, a, Options{Source: "cache"}), Saved(dir, "a", now)} {
		if r.Limits == nil || r.Limits.FiveHour.Percent != 100 || !r.Limits.FiveHour.ResetsAt.Equal(reset) || r.Limits.Weekly.Percent != 30 || r.Limited.IsZero() {
			t.Fatalf("the limit was lifted: %+v %+v", r, r.Limits)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "a.limit.json")); err != nil {
		t.Fatalf("the limit record: %v", err)
	}
	// The same values from a lookup made here would lift it.
	e.f.writeCache("a", "live", cached{At: now.Add(-30 * time.Second), Limits: &Limits{FiveHour: window(12, reset)}})
	if r := e.f.Fetch(ctx, a, Options{}); r.Limits.FiveHour.Percent != 12 {
		t.Fatalf("a lookup here did not lift it: %+v", r.Limits)
	}

	// Another login in the folder: what was handed over was not its.
	SetHold(dir, "a", now.Add(time.Minute), now)
	DropLimit(dir, "a")
	for _, p := range []string{"a.limit.json", "a.import.json", "a.hold"} {
		if _, err := os.Stat(filepath.Join(dir, p)); !os.IsNotExist(err) {
			t.Errorf("%s is still there: %v", p, err)
		}
	}
}

// A lookup made here that lifted a limit keeps it lifted when a newer import
// is what is shown.
func TestImportKeepsALimitLifted(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	reset := now.Add(3 * time.Hour)
	e := newEnv(t)
	e.f.Now = func() time.Time { return now }
	a := e.account("a", "boom", future)
	dir := e.f.StateDir
	if err := SaveLimit(dir, "a", "five_hour", reset, now.Add(-30*time.Minute)); err != nil {
		t.Fatal(err)
	}
	e.f.writeCache("a", "live", cached{At: now.Add(-20 * time.Minute), Limits: &Limits{FiveHour: window(20, reset)}})
	if saved, err := SaveImport(dir, "a", Limits{FiveHour: window(22, reset)}, now.Add(-time.Minute), now); err != nil || !saved {
		t.Fatalf("%v %v", saved, err)
	}
	for _, r := range []Report{e.f.Fetch(context.Background(), a, Options{Source: "cache"}), Saved(dir, "a", now)} {
		if r.Source != "import" || r.Limits.FiveHour.Percent != 22 || !r.Limited.IsZero() {
			t.Fatalf("%+v %+v", r, r.Limits)
		}
	}
}

// Output that waited is as old as it is: the same file taken twice is not
// newer the second time.
func TestImportOfAnOldFile(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	doc := []byte("[" + importRow("me@example.com", "org-1", 90, 42, now.Add(2*time.Hour)) + "]")
	dir := t.TempDir()
	for i, want := range []bool{true, false} {
		later := now.Add(time.Duration(i) * 10 * time.Minute)
		rds, err := ParseImport(doc, later.Sub(now), later)
		if err != nil || len(rds) != 1 || !rds[0].At.Equal(now.Add(-90*time.Second)) {
			t.Fatalf("%v %+v", err, rds)
		}
		if saved, err := SaveImport(dir, "a", rds[0].Limits, rds[0].At, later); err != nil || saved != want {
			t.Fatalf("time %d: saved %v, %v", i+1, saved, err)
		}
	}
}

// A status line over an older lookup: the model windows are the lookup's,
// so another computer must not take them for new.
func TestOldest(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	e := newEnv(t)
	e.f.Now = func() time.Time { return now }
	a := e.account("a", "boom", future)
	reset := now.Add(3 * time.Hour)
	e.f.writeCache("a", "live", cached{At: now.Add(-2 * time.Hour), Limits: &Limits{FiveHour: window(20, reset)}})
	e.f.writeCache("a", "statusline", cached{At: now.Add(-time.Minute), Limits: &Limits{FiveHour: window(30, reset)}})
	r := e.f.Fetch(context.Background(), a, Options{Source: "cache"})
	if r.Source != "statusline" || !r.At.Equal(now.Add(-time.Minute)) || !r.Oldest().Equal(now.Add(-2*time.Hour)) {
		t.Fatalf("%+v oldest %s", r, r.Oldest())
	}
}

func TestHoldUntil(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	rd := Reading{At: now.Add(-5 * time.Minute), Limits: Limits{FiveHour: window(10, now.Add(3*time.Hour)), Weekly: window(10, now.Add(50*time.Hour))}}
	if got := rd.HoldUntil(now, 10*time.Minute); !got.Equal(now.Add(10 * time.Minute)) {
		t.Errorf("ten minutes: %s", got)
	}
	if got := rd.HoldUntil(now, time.Hour); !got.Equal(now.Add(55 * time.Minute)) {
		t.Errorf("not past an hour after it was measured: %s", got)
	}
	rd.Limits.Scoped = []Scoped{{Name: "Fable", Window: window(10, now.Add(4*time.Minute))}}
	if got := rd.HoldUntil(now, 10*time.Minute); !got.Equal(now.Add(4 * time.Minute)) {
		t.Errorf("not past the earliest reset: %s", got)
	}
	old := Reading{At: now.Add(-2 * time.Hour), Limits: Limits{FiveHour: window(10, now.Add(3*time.Hour))}}
	if got := old.HoldUntil(now, 10*time.Minute); got.After(now) {
		t.Errorf("usage two hours old holds nothing: %s", got)
	}
	if got := rd.HoldUntil(now, 0); got.After(now) {
		t.Errorf("--hold 0: %s", got)
	}
}
