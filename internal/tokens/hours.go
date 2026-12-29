package tokens

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/jhyunwoo/ccam/internal/fsutil"
)

// Hour is what one account sent and received in one hour.
type Hour struct {
	At      time.Time `json:"at"` // its start (HourOf)
	Account string    `json:"account"`
	Count
}

// HourOf is the start of the hour of the local time that holds at: in some
// time zones not a full hour of UTC.
func HourOf(at time.Time) time.Time {
	_, offset := at.Local().Zone()
	d := time.Duration(offset) * time.Second
	return at.Add(d).Truncate(time.Hour).Add(-d)
}

// hoursFile is the saved hours, oldest first. Claude Code deletes old
// conversations (after 30 days unless cleanupPeriodDays says otherwise), so
// the hours are kept here; they hold numbers and account names only.
type hoursFile struct {
	// ReadTo is when each projects folder was last read, by place.
	ReadTo map[string]time.Time `json:"read_to"`
	// Prices is the PricesAsOf the costs of each place were last worked out
	// with; nil in a file of a ccam that kept no costs.
	Prices map[string]string `json:"prices"`
	Hours  []Hour            `json:"hours"`
}

const (
	hoursBack = 30 * 24 * time.Hour // how far back a folder is read the first time
	hoursMax  = 50_000              // the hours kept: well over a year of five busy accounts
)

type hourKey struct {
	at      int64
	account string
}

func (h Hour) key() hourKey { return hourKey{h.At.Unix(), h.Account} }

// UpdateHours counts the requests made since the hours saved at path were
// last updated, as Read counts them, and returns every hour, oldest first.
// It saves them when save is set; when that fails it returns the hours and
// the error.
//
// A saved hour is only replaced by one with as many requests or more, never
// deleted: its conversations may be gone, or the clock may have been wrong.
//
// When the prices changed since a folder's costs were worked out, its last 30
// days, or more when an older hour has no cost, are read again for them. An
// hour counted before takes only its cost, and only from the same requests:
// they may count for another account by now (a new login), and would count
// twice.
//
// folders is asked again after the count, which starts over when an account
// was renamed, added or removed meanwhile.
func UpdateHours(path string, folders func() ([]Folder, error), moves string, now time.Time, save bool) ([]Hour, error) {
	in, err := folders()
	if err != nil {
		return nil, err
	}
	var counts, before map[hourKey]*Count
	var places []string
	var prices map[string]string
	for {
		saved, err := loadHours(path)
		if err != nil {
			return nil, err
		}
		counts, before, places = countHours(saved, in, moves, now)
		prices = saved.Prices
		after, err := folders()
		if err != nil {
			return nil, err
		}
		if reflect.DeepEqual(in, after) {
			break
		}
		in = after
	}
	// Read again: RenameHours, or another ccam, may have changed it since.
	saved, err := loadHours(path)
	if err != nil {
		return nil, err
	}
	at := map[hourKey]int{}
	for i, h := range saved.Hours {
		at[h.key()] = i
	}
	for k, c := range before {
		if i, ok := at[k]; ok {
			h := &saved.Hours[i]
			if h.Calls == c.Calls && h.Sent == c.Sent && h.Received == c.Received && h.CacheRead == c.CacheRead {
				h.Count = *c
			}
		}
	}
	for k, c := range counts {
		if i, ok := at[k]; !ok {
			saved.Hours = append(saved.Hours, Hour{At: time.Unix(k.at, 0).UTC(), Account: k.account, Count: *c})
		} else if c.Calls >= saved.Hours[i].Calls {
			saved.Hours[i].Count = *c
		}
	}
	sortHours(saved.Hours)
	saved.Hours = saved.Hours[max(0, len(saved.Hours)-hoursMax):]
	if !save {
		return saved.Hours, nil
	}
	if saved.ReadTo == nil {
		saved.ReadTo = map[string]time.Time{}
	}
	if saved.Prices == nil {
		saved.Prices = map[string]string{}
	}
	for _, p := range places {
		saved.ReadTo[p] = now
		// Else a ccam that keeps no costs dropped them meanwhile: the next
		// count works them out again.
		if saved.Prices[p] == prices[p] {
			saved.Prices[p] = PricesAsOf
		}
	}
	return saved.Hours, saveHours(path, saved)
}

// countHours counts the requests in each of folders made since saved says it
// was last read, and apart from them those before that it came across: all
// there are to work costs out again for when the prices changed. It returns
// the places of the folders it read.
func countHours(saved hoursFile, folders []Folder, moves string, now time.Time) (counts, before map[hourKey]*Count, places []string) {
	var there []Folder
	var from []time.Time
	since := now
	reprice := HourOf(now.Add(-hoursBack))
	if i := slices.IndexFunc(saved.Hours, func(h Hour) bool { return h.Unpriced > 0 }); i >= 0 && saved.Hours[i].At.Before(reprice) {
		reprice = saved.Hours[i].At
	}
	for _, f := range folders {
		p := place(f.Path)
		if p == "" {
			continue // read from where it was once it is back
		}
		// A last read after now was by a clock that was ahead.
		start := HourOf(now.Add(-hoursBack))
		if last := saved.ReadTo[p]; !last.IsZero() && !last.After(now) {
			// The hour before counts again: a response is written once it is
			// complete, so one that began in it may have come after the read.
			start = HourOf(last).Add(-time.Hour)
		}
		there, places, from = append(there, f), append(places, p), append(from, start)
		if start.Before(since) {
			since = start
		}
		if saved.Prices[p] != PricesAsOf && reprice.Before(since) {
			since = reprice
		}
	}
	counts, before = map[hourKey]*Count{}, map[hourKey]*Count{}
	// Every folder is read as far back as any, as a response may be copied
	// from one to another, and an hour more, so that a response written
	// across the start counts for the hour it began in.
	for _, r := range read(there, Options{Since: since.Add(-time.Hour), Moves: moves}) {
		to := counts
		if r.at.Before(from[r.folder]) {
			to = before
		}
		k := hourKey{HourOf(r.at).Unix(), r.account}
		if to[k] == nil {
			to[k] = &Count{}
		}
		to[k].add(r)
	}
	return counts, before, places
}

// place is where the links of the projects folder dir lead, so that a
// history accounts share is the same place through each of them; "" when the
// account's folder is not there (a drive that is not mounted). An account
// without a conversation has no projects folder yet.
func place(dir string) string {
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		return real
	}
	if real, err := filepath.EvalSymlinks(filepath.Dir(dir)); err == nil {
		return filepath.Join(real, filepath.Base(dir))
	}
	return ""
}

// RenameHours makes the hours saved at path for the account from those of
// the account to: a renamed account's new name, or Unknown for a removed one.
func RenameHours(path, from, to string) {
	saved, err := loadHours(path)
	if err != nil {
		return
	}
	at := map[hourKey]int{} // the hours of to → their place in hours
	hours := make([]Hour, 0, len(saved.Hours))
	changed := false
	for _, h := range saved.Hours {
		if h.Account == from {
			h.Account, changed = to, true
		}
		if h.Account == to {
			if i, ok := at[h.key()]; ok {
				hours[i].Merge(h.Count)
				continue
			}
			at[h.key()] = len(hours)
		}
		hours = append(hours, h)
	}
	if changed {
		sortHours(hours)
		saved.Hours = hours
		_ = saveHours(path, saved)
	}
}

func sortHours(hours []Hour) {
	slices.SortFunc(hours, func(a, b Hour) int {
		return cmp.Or(a.At.Compare(b.At), strings.Compare(a.Account, b.Account))
	})
}

func loadHours(path string) (hoursFile, error) {
	var f hoursFile
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return f, nil
	}
	if err == nil {
		err = json.Unmarshal(data, &f)
	}
	if err != nil {
		return hoursFile{}, fmt.Errorf("could not read the tokens per hour saved in %s: %w", path, err)
	}
	if f.Prices == nil {
		for i := range f.Hours {
			f.Hours[i].Unpriced = f.Hours[i].Calls
		}
	}
	return f, nil
}

func saveHours(path string, f hoursFile) error {
	data, err := json.Marshal(f)
	if err == nil {
		err = fsutil.AtomicWrite(path, append(data, '\n'), 0o600)
	}
	if err != nil {
		return fmt.Errorf("could not save the tokens per hour: %w", err)
	}
	return nil
}
