package tokens

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// hour is an hour of requests to claude-x, whose price is not known.
func hour(sec int, account string, sent, received, cached int64, calls int) Hour {
	return Hour{At: base.Add(time.Duration(sec) * time.Second), Account: account, Count: Count{Sent: sent, Received: received, CacheRead: cached, Calls: calls, Unpriced: calls}}
}

func at(sec int) time.Time { return base.Add(time.Duration(sec) * time.Second) }

func these(folders ...Folder) func() ([]Folder, error) {
	return func() ([]Folder, error) { return folders, nil }
}

func folder(path, account string) Folder {
	return Folder{Path: path, Accounts: []Account{{Name: account}}}
}

// sent is the tokens account sent in hours.
func sent(hours []Hour, account string) (n int64) {
	for _, h := range hours {
		if h.Account == account {
			n += h.Sent
		}
	}
	return n
}

const day = 86400

func TestUpdateHours(t *testing.T) {
	tmp := t.TempDir()
	saved := filepath.Join(tmp, "state", "token-hours.json")
	work, side := filepath.Join(tmp, "work"), filepath.Join(tmp, "side")
	folders := these(folder(work, "work"), folder(side, "side"))
	update := func(sec int, want ...Hour) {
		t.Helper()
		got, err := UpdateHours(saved, folders, "", at(sec), true)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("%v\n got %+v\nwant %+v", err, got, want)
		}
	}
	// base is 10:00. A response written across 11:00 counts once, at 10:00,
	// and one older than 30 days not at all.
	old := filepath.Join(work, "-p", "old.jsonl")
	write(t, old, 10, reply(-31*86400, "m0", "claude-x", 1000, 0, 0, 0), reply(10, "m1", "claude-x", 1, 10, 100, 5))
	write(t, filepath.Join(work, "-p", "s.jsonl"), 3700,
		reply(3590, "m2", "claude-x", 2, 0, 0, 1), reply(3610, "m2", "claude-x", 2, 0, 0, 7), reply(3700, "m3", "claude-x", 3, 0, 0, 1))
	write(t, filepath.Join(side, "-p", "s.jsonl"), 20, reply(20, "m4", "claude-x", 4, 0, 0, 1))
	first := []Hour{hour(0, "side", 4, 1, 0, 1), hour(0, "work", 113, 12, 10, 2), hour(3600, "work", 3, 1, 0, 1)}
	update(3800, first...)
	if info, err := os.Stat(saved); err != nil || info.Size() == 0 {
		t.Fatal(err)
	}
	// Counted again an hour later, nothing changes: m2 stays at 10:00 though
	// 11:00 counts again.
	update(3600+3800, first...)

	// The next count adds what came since, a late row of the hour before
	// included, and keeps the hours whose conversations are gone.
	if err := os.RemoveAll(filepath.Join(side, "-p")); err != nil {
		t.Fatal(err)
	}
	os.Remove(old)
	write(t, filepath.Join(work, "-p", "s2.jsonl"), 7300, reply(7100, "m5", "claude-x", 5, 0, 0, 1), reply(7300, "m6", "claude-x", 6, 0, 0, 1))
	now := []Hour{first[0], first[1], hour(3600, "work", 8, 2, 0, 2), hour(7200, "work", 6, 1, 0, 1)}
	update(7500, now...)

	// Without save the file stays as it is.
	before, _ := os.ReadFile(saved)
	write(t, filepath.Join(work, "-p", "s3.jsonl"), 7600, reply(7600, "m7", "claude-x", 7, 0, 0, 1))
	if got, err := UpdateHours(saved, folders, "", at(7700), false); err != nil || len(got) != 4 || got[3].Sent != 13 {
		t.Fatalf("%v %+v", err, got)
	}
	if after, _ := os.ReadFile(saved); string(after) != string(before) {
		t.Fatal("saved without save")
	}
}

// A folder is read 30 days back the first time ccam sees it, whenever that
// is, and from where it was read last when it was away for a while. What
// another folder's hours hold already does not count twice.
func TestUpdateHoursReadsEachFolderFromItsLastTime(t *testing.T) {
	tmp := t.TempDir()
	saved := filepath.Join(tmp, "token-hours.json")
	a, b := filepath.Join(tmp, "a", "projects"), filepath.Join(tmp, "b", "projects")
	update := func(sec int, wantA, wantB int64, folders ...Folder) {
		t.Helper()
		got, err := UpdateHours(saved, these(folders...), "", at(sec), true)
		if err != nil || sent(got, "a") != wantA || sent(got, "b") != wantB {
			t.Fatalf("%v: a sent %d, b %d; want %d and %d", err, sent(got, "a"), sent(got, "b"), wantA, wantB)
		}
	}
	write(t, filepath.Join(a, "-p", "a.jsonl"), -3*day, reply(-3*day, "m0", "claude-x", 1, 0, 0, 0))
	// b's conversation starts as a copy of a's.
	write(t, filepath.Join(b, "-p", "b.jsonl"), -2*day, reply(-3*day, "m0", "claude-x", 1, 0, 0, 0), reply(-2*day, "m1", "claude-x", 10, 0, 0, 0))
	update(0, 1, 0, folder(a, "a"))
	update(600, 1, 10, folder(a, "a"), folder(b, "b"))

	write(t, filepath.Join(b, "-p", "c.jsonl"), 1*day, reply(1*day, "m2", "claude-x", 100, 0, 0, 0))
	away := filepath.Join(tmp, "away")
	if err := os.Rename(filepath.Join(tmp, "b"), away); err != nil {
		t.Fatal(err)
	}
	update(2*day, 1, 10, folder(a, "a"), folder(b, "b"))
	if err := os.Rename(away, filepath.Join(tmp, "b")); err != nil {
		t.Fatal(err)
	}
	update(2*day+600, 1, 110, folder(a, "a"), folder(b, "b"))
}

// A count while the clock is wrong deletes no saved hour, and what came
// meanwhile counts once it is right again.
func TestUpdateHoursWithAWrongClock(t *testing.T) {
	for _, wrong := range []int{-2500 * day, -1 * day, 5 * day, 730 * day} {
		tmp := t.TempDir()
		saved, work := filepath.Join(tmp, "token-hours.json"), filepath.Join(tmp, "work")
		if err := saveHours(saved, hoursFile{Hours: []Hour{hour(-300*day, "work", 1, 0, 0, 1), hour(-40*day, "work", 10, 0, 0, 1)}}); err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(work, "-p", "a.jsonl"), 0, reply(0, "m0", "claude-x", 100, 0, 0, 0))
		for _, now := range []int{60, wrong} {
			if _, err := UpdateHours(saved, these(folder(work, "work")), "", at(now), true); err != nil {
				t.Fatal(err)
			}
		}
		write(t, filepath.Join(work, "-p", "b.jsonl"), 2*day, reply(1*day, "m1", "claude-x", 1000, 0, 0, 0), reply(2*day, "m2", "claude-x", 10000, 0, 0, 0))
		got, err := UpdateHours(saved, these(folder(work, "work")), "", at(3*day), true)
		if err != nil || len(got) != 5 || sent(got, "work") != 11111 {
			t.Errorf("a count %d days off: %v %+v", wrong/day, err, got)
		}
	}
}

// An account renamed while its requests are counted has them under its new
// name only.
func TestUpdateHoursRenamedMeanwhile(t *testing.T) {
	tmp := t.TempDir()
	saved, work := filepath.Join(tmp, "token-hours.json"), filepath.Join(tmp, "work")
	write(t, filepath.Join(work, "-p", "a.jsonl"), 0, reply(-20*day, "m0", "claude-x", 10, 0, 0, 0), reply(0, "m1", "claude-x", 1, 0, 0, 0))
	if err := saveHours(saved, hoursFile{Hours: []Hour{hour(-50*day, "work", 100, 0, 0, 1)}}); err != nil {
		t.Fatal(err)
	}
	asked := 0
	got, err := UpdateHours(saved, func() ([]Folder, error) {
		if asked++; asked == 1 {
			return []Folder{folder(work, "work")}, nil
		}
		if asked == 2 {
			RenameHours(saved, "work", "office")
		}
		return []Folder{folder(work, "office")}, nil
	}, "", at(60), true)
	if err != nil || asked != 3 || sent(got, "work") != 0 || sent(got, "office") != 111 {
		t.Fatalf("%v, asked %d times: %+v", err, asked, got)
	}
}

// A removed account's hours stay with Unknown though its folder is gone, and
// the oldest hours go when there are too many.
func TestUpdateHoursKeepsRemovedAccountsAndTheNewest(t *testing.T) {
	tmp := t.TempDir()
	saved, work := filepath.Join(tmp, "token-hours.json"), filepath.Join(tmp, "work")
	write(t, filepath.Join(work, "-p", "a.jsonl"), 0, reply(0, "m0", "claude-x", 7, 0, 0, 0))
	if _, err := UpdateHours(saved, these(folder(work, "work")), "", at(60), true); err != nil {
		t.Fatal(err)
	}
	RenameHours(saved, "work", Unknown)
	if got, err := UpdateHours(saved, these(), "", at(120), true); err != nil || sent(got, Unknown) != 7 {
		t.Fatalf("%v %+v", err, got)
	}
	var many []Hour
	for i := range hoursMax + 5 {
		many = append(many, hour(i*3600, "work", 1, 0, 0, 1))
	}
	if err := saveHours(saved, hoursFile{Hours: many}); err != nil {
		t.Fatal(err)
	}
	if got, err := UpdateHours(saved, these(), "", at(120), true); err != nil || len(got) != hoursMax || !got[0].At.Equal(at(5*3600)) {
		t.Fatalf("%v, %d hours", err, len(got))
	}
}

func TestHourOf(t *testing.T) {
	old := time.Local
	t.Cleanup(func() { time.Local = old })
	for _, offset := range []int{0, 9 * 3600, 5*3600 + 1800, 5*3600 + 2700, -3*3600 - 1800} { // UTC, Korea, India, Nepal, Newfoundland
		time.Local = time.FixedZone("", offset)
		got := HourOf(at(600))
		if past := at(600).Sub(got); got.Local().Minute() != 0 || got.Local().Second() != 0 || past < 0 || past >= time.Hour {
			t.Errorf("offset %d: %v", offset, got.Local())
		}
	}
}

// A file ccam cannot read is not written over: it holds hours whose
// conversations are gone.
func TestUpdateHoursKeepsAFileItCannotRead(t *testing.T) {
	saved := filepath.Join(t.TempDir(), "token-hours.json")
	os.WriteFile(saved, []byte("{broken"), 0o600)
	if _, err := UpdateHours(saved, these(), "", base, true); err == nil || !strings.Contains(err.Error(), saved) {
		t.Fatal(err)
	}
	RenameHours(saved, "a", "b")
	if data, _ := os.ReadFile(saved); string(data) != "{broken" {
		t.Fatalf("%s", data)
	}
}

// A renamed account keeps its hours; a removed one's go to Unknown, added to
// those already there.
func TestRenameHours(t *testing.T) {
	saved := filepath.Join(t.TempDir(), "token-hours.json")
	priced := func(h Hour, usd float64) Hour {
		h.Cost, h.Unpriced = usd, 0
		return h
	}
	if err := saveHours(saved, hoursFile{ReadTo: map[string]time.Time{"/work": at(5000)}, Prices: map[string]string{"/work": PricesAsOf}, Hours: []Hour{
		priced(hour(0, Unknown, 1, 1, 1, 1), 0.5), hour(0, "side", 2, 2, 2, 2), priced(hour(0, "work", 3, 3, 3, 3), 0.25), priced(hour(3600, "work", 4, 4, 4, 4), 2)}}); err != nil {
		t.Fatal(err)
	}
	RenameHours(saved, "side", "lab")
	RenameHours(saved, "work", Unknown)
	got, err := loadHours(saved)
	want := []Hour{priced(hour(0, Unknown, 4, 4, 4, 4), 0.75), hour(0, "lab", 2, 2, 2, 2), priced(hour(3600, Unknown, 4, 4, 4, 4), 2)}
	if err != nil || !got.ReadTo["/work"].Equal(at(5000)) || got.Prices["/work"] != PricesAsOf || !reflect.DeepEqual(got.Hours, want) {
		t.Fatalf("%v %+v", err, got)
	}
}
