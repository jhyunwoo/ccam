package usage

import (
	"cmp"
	"slices"
	"time"
)

// UsableAt is when r, at a limit in a window it is judged by, can be used
// again: the last reset among its full windows. ok is false when r is not at
// a limit, or a full window's reset is not known.
func (p Policy) UsableAt(r *Report) (at time.Time, ok bool) {
	if !p.Full(r) {
		return time.Time{}, false
	}
	for _, w := range p.windows(r) {
		switch {
		case w.Percent < 100:
		case w.ResetsAt.IsZero():
			return time.Time{}, false
		case w.ResetsAt.After(at):
			at = w.ResetsAt
		}
	}
	return at, true
}

// UsableFirst orders reports for `ccam usage --usable-first`: the accounts
// with room, those at a limit (the soonest usable again first, then those
// whose reset is not known), then those whose usage is not known. Accounts
// of one kind stay in the order given.
func (p Policy) UsableFirst(reports []*Report) []*Report {
	kind := func(r *Report) (int, time.Time) {
		at, ok := p.UsableAt(r)
		switch {
		case ok:
			return 1, at
		case p.Full(r):
			return 2, time.Time{}
		case known(r):
			return 0, time.Time{}
		}
		return 3, time.Time{}
	}
	out := slices.Clone(reports)
	slices.SortStableFunc(out, func(a, b *Report) int {
		ka, ta := kind(a)
		kb, tb := kind(b)
		return cmp.Or(cmp.Compare(ka, kb), ta.Compare(tb))
	})
	return out
}
