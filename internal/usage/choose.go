package usage

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// Strategies for Policy.Strategy.
const (
	Headroom = "headroom" // the least weekly usage within nearFive of the lowest 5-hour usage (default)
	Expiring = "expiring" // the soonest 5-hour reset, so its quota is not left unused
	// ExpiringWeekly takes the soonest weekly reset, so the week's quota is
	// not left unused.
	ExpiringWeekly = "expiring-weekly"
	// Balance takes the account whose weekly quota would go unused first:
	// the most left per day until its reset, less for each running session.
	Balance = "balance"
)

// Policy is how `ccam next --auto`, `--fallback` and `ccam pick` choose an
// account from its usage. An account is judged by its 5-hour and weekly
// windows, and by the weekly window of the model named with --model.
type Policy struct {
	// MaxUsage is the usage (1-100) up to which an account is preferred; 0
	// means 100. An account's own line (Report.MaxUsage) stands in for it
	// unless Fixed is set. Accounts at or over their line are only chosen
	// when no account is below its line, and accounts at 100% never.
	MaxUsage float64
	// MaxWeekly is the line for the weekly window and the model's; 0 means
	// the line of the 5-hour window. When set, MaxUsage and an account's own
	// line count for the 5-hour window only.
	MaxWeekly float64
	// Fixed means MaxUsage came from --max-usage, which wins over each
	// account's own line.
	Fixed    bool
	Strategy string // Headroom (also ""), Expiring, ExpiringWeekly or Balance
	Model    string // the --model argument, if any
}

// Check reports a policy that cannot be used, such as a typo in config.toml.
func (p Policy) Check() error {
	if p.MaxUsage < 0 || p.MaxUsage > 100 {
		return fmt.Errorf("auto_max_usage must be between 1 and 100, not %g", p.MaxUsage)
	}
	if p.MaxWeekly < 0 || p.MaxWeekly > 100 {
		return fmt.Errorf("auto_max_weekly must be between 1 and 100, not %g", p.MaxWeekly)
	}
	if p.Strategy != "" && p.Strategy != Headroom && p.Strategy != Expiring && p.Strategy != ExpiringWeekly && p.Strategy != Balance {
		return fmt.Errorf("auto_strategy must be %q, %q, %q or %q, not %q", Headroom, Expiring, ExpiringWeekly, Balance, p.Strategy)
	}
	return nil
}

func (p Policy) max() float64 {
	if p.MaxUsage <= 0 {
		return 100
	}
	return p.MaxUsage
}

// five is the line of r's 5-hour window: its own, unless --max-usage set
// MaxUsage, else MaxUsage.
func (p Policy) five(r *Report) float64 {
	if !p.Fixed && r.MaxUsage > 0 {
		return r.MaxUsage
	}
	return p.max()
}

// week is the line of r's weekly window and its model's.
func (p Policy) week(r *Report) float64 {
	if p.MaxWeekly > 0 {
		return p.MaxWeekly
	}
	return p.five(r)
}

// room is how many points r is below its lines, in the window closest to
// its line; 0 or less means it is at or over one.
func (p Policy) room(r *Report) float64 {
	room := math.Inf(1)
	if w := r.Limits.FiveHour; w.Known {
		room = p.five(r) - w.Percent
	}
	for _, w := range p.weekly(r) {
		room = min(room, p.week(r)-w.Percent)
	}
	return room
}

// windows lists the known windows r is judged by.
func (p Policy) windows(r *Report) []Window {
	if w := r.Limits.FiveHour; w.Known {
		return append([]Window{w}, p.weekly(r)...)
	}
	return p.weekly(r)
}

// weekly lists the known weekly windows r is judged by: the account's and,
// with --model, that model's.
func (p Policy) weekly(r *Report) []Window {
	var out []Window
	if w := r.Limits.Weekly; w.Known {
		out = append(out, w)
	}
	if fam := family(p.Model); fam != "" {
		for _, s := range r.Limits.Scoped {
			if s.Window.Known && strings.Contains(strings.ToLower(s.Name), fam) {
				out = append(out, s.Window)
			}
		}
	}
	return out
}

// family is the model family a --model value names: opus, sonnet, haiku
// or fable, as aliases and full IDs both contain it.
func family(model string) string {
	m := strings.ToLower(model)
	for _, f := range []string{"opus", "sonnet", "haiku", "fable"} {
		if strings.Contains(m, f) {
			return f
		}
	}
	return ""
}

// known reports whether r has known 5-hour usage and is not logged out.
func known(r *Report) bool {
	return r != nil && r.Limits != nil && r.Limits.FiveHour.Known && r.Status != StatusLoggedOut
}

// usable reports whether r is known and not left out of automatic choices
// (auto = false).
func usable(r *Report) bool { return known(r) && !r.SkipAuto }

// peak is r's highest usage among the windows it is judged by.
func (p Policy) peak(r *Report) float64 {
	top := 0.0
	for _, w := range p.windows(r) {
		top = max(top, w.Percent)
	}
	return top
}

// Full reports whether r is at 100% in a window it is judged by.
func (p Policy) Full(r *Report) bool {
	return r != nil && r.Limits != nil && p.peak(r) >= 100
}

// Choose returns the account to use, or nil when every account is full or
// its usage is unknown. Of the accounts with room, those with the lowest
// priority number come first (ranked); among them, below their lines (room)
// the strategy decides, and when every one is at or over a line, the one
// headroom would choose is taken.
func (p Policy) Choose(reports []*Report, now time.Time) *Report {
	rs, over := p.pool(p.ranked(reports))
	if over {
		return Policy{}.best(rs, now)
	}
	return p.best(rs, now)
}

// pool is what Choose chooses among: the accounts below their lines or,
// when none is, those below 100% (over).
func (p Policy) pool(reports []*Report) (rs []*Report, over bool) {
	var free, overs []*Report
	for _, r := range reports {
		if !usable(r) {
			continue
		}
		switch {
		case p.peak(r) >= 100:
		case p.room(r) <= 0:
			overs = append(overs, r)
		default:
			free = append(free, r)
		}
	}
	if len(free) > 0 {
		return free, false
	}
	return overs, true
}

// Share returns the account to use when every one Choose would take was given
// work a moment ago (taken says how often): among the same accounts, the one
// with the most room left for each piece of work, the next one counted too.
// Accounts with the same share are chosen between as Choose does.
func (p Policy) Share(reports []*Report, taken func(*Report) int, now time.Time) *Report {
	rs, over := p.pool(p.ranked(reports))
	tied := p
	if over {
		tied = Policy{}
	}
	var most []*Report
	best := 0.0
	for _, r := range rs {
		room := p.room(r)
		if over {
			room = 100 - p.peak(r)
		}
		switch share := room / float64(taken(r)+1); {
		case most == nil || share > best:
			most, best = []*Report{r}, share
		case share == best:
			most = append(most, r)
		}
	}
	return tied.best(most, now)
}

// Rank orders priorities: a lower number first, none (0) after every number.
func Rank(r *Report) int {
	if r.Priority <= 0 {
		return math.MaxInt
	}
	return r.Priority
}

// open reports whether r could be chosen: usage known and below 100%.
func (p Policy) open(r *Report) bool { return usable(r) && p.peak(r) < 100 }

// ranked keeps the accounts of reports with the best priority among those
// that could be chosen; the others are only taken when these are full.
func (p Policy) ranked(reports []*Report) []*Report {
	best := math.MaxInt
	for _, r := range reports {
		if p.open(r) {
			best = min(best, Rank(r))
		}
	}
	var out []*Report
	for _, r := range reports {
		if p.open(r) && Rank(r) == best {
			out = append(out, r)
		}
	}
	return out
}

// Ranked reports whether priorities narrow the choice among reports: some
// account that could be chosen is left out for one with a lower number.
func (p Policy) Ranked(reports []*Report) bool {
	n := 0
	for _, r := range reports {
		if p.open(r) {
			n++
		}
	}
	return len(p.ranked(reports)) < n
}

// nearFive is how many points of 5-hour usage headroom counts as about the
// same: of the accounts within it of the lowest, the one with the least of
// its week used is taken.
const nearFive = 3

func (p Policy) headroom() bool { return p.Strategy == "" || p.Strategy == Headroom }

func (p Policy) best(rs []*Report, now time.Time) *Report {
	if p.headroom() {
		// Measured from the lowest, so the choice does not depend on the
		// order of rs: 12% may beat 10%, and 14% 12%, but 14% never 10%.
		if low := lowest(rs); low != nil {
			var near []*Report
			for _, r := range rs {
				if r.Limits.FiveHour.Percent-low.Limits.FiveHour.Percent <= nearFive {
					near = append(near, r)
				}
			}
			rs = near
		}
	}
	var best *Report
	for _, r := range rs {
		if best == nil || p.before(r, best, now) {
			best = r
		}
	}
	return best
}

// before reports whether a is a better choice than b.
func (p Policy) before(a, b *Report, now time.Time) bool {
	switch p.Strategy {
	case Expiring:
		ra, rb := resetIn(a, now), resetIn(b, now)
		if ra != rb {
			return ra < rb
		}
	case ExpiringWeekly:
		ra, rb := weekResetIn(a, now), weekResetIn(b, now)
		if ra != rb {
			return ra < rb
		}
	case Balance:
		ua, ub := urgency(a, now), urgency(b, now)
		if ua != ub {
			return ua > ub
		}
	case "", Headroom:
		// best kept those near the lowest 5-hour usage. An unknown week
		// counts as unused, as in urgency.
		if wa, wb := a.Limits.Weekly.Percent, b.Limits.Weekly.Percent; wa != wb {
			return wa < wb
		}
	}
	return fewer(a, b)
}

// fewer reports whether a has used less of its 5 hours than b, or as much
// and less of its week.
func fewer(a, b *Report) bool {
	if fa, fb := a.Limits.FiveHour.Percent, b.Limits.FiveHour.Percent; fa != fb {
		return fa < fb
	}
	return a.Limits.Weekly.Percent < b.Limits.Weekly.Percent
}

// lowest is the account of rs with the least of its 5 hours used.
func lowest(rs []*Report) *Report {
	var low *Report
	for _, r := range rs {
		if low == nil || fewer(r, low) {
			low = r
		}
	}
	return low
}

// sessionCost is how much of the weekly quota per day a running session
// is taken to use, so balance spreads sessions over the accounts.
const sessionCost = 10

// urgency is the share of r's weekly quota left per day until the week
// resets, less sessionCost for each running session. Without a known week,
// a full week is assumed.
func urgency(r *Report, now time.Time) float64 {
	w := r.Limits.Weekly
	left, days := 100.0, 7.0
	if w.Known {
		left = 100 - w.Percent
		if !w.ResetsAt.IsZero() {
			days = max(w.ResetsAt.Sub(now).Hours()/24, 1.0/24)
		}
	}
	return left/days - sessionCost*float64(r.Sessions)
}

// Why says in a few words why Choose took r from reports.
func (p Policy) Why(r *Report, reports []*Report, now time.Time) string {
	if r == nil || !usable(r) {
		return ""
	}
	if p.Full(r) || !p.Ranked(reports) {
		return p.why(r, reports, now, "every account")
	}
	return fmt.Sprintf("priority %d; %s", r.Priority, p.why(r, p.ranked(reports), now, "every account of that priority"))
}

// why is Why among reports; every names them where all are at their lines.
// Where r is below its lines, it also names the accounts passed over for
// being at theirs.
func (p Policy) why(r *Report, reports []*Report, now time.Time, every string) string {
	five := fmt.Sprintf("%.0f%% of its 5 hours used", r.Limits.FiveHour.Percent)
	if p.room(r) <= 0 {
		at := every + " is " + p.atLine(r, reports, false)
		if near := p.nearWhy(r, reports, five); near != "" {
			return at + "; " + near
		}
		return at + "; it has the lowest use, " + five
	}
	var over []string
	for _, o := range reports {
		if p.open(o) && p.room(o) <= 0 {
			over = append(over, o.Name)
		}
	}
	why := p.below(r, reports, now, five)
	switch n := len(over); {
	case n == 1:
		why += "; " + over[0] + " is " + p.atLine(r, reports, false)
	case n > 1:
		why += "; " + strings.Join(over[:n-1], ", ") + " and " + over[n-1] + " are " + p.atLine(r, reports, true)
	}
	return why
}

// atLine says where the accounts of reports at their lines are: "at 80% or
// more" when r and all of them go by one line in every window, else "at or
// over the usage set for it" (for them, of several).
func (p Policy) atLine(r *Report, reports []*Report, several bool) string {
	line := p.five(r)
	for _, o := range append([]*Report{r}, reports...) {
		if usable(o) && (p.five(o) != line || p.week(o) != line) {
			if several {
				return "at or over the usage set for them"
			}
			return "at or over the usage set for it"
		}
	}
	return fmt.Sprintf("at %.0f%% or more", line)
}

// below is why among reports for r below its lines.
func (p Policy) below(r *Report, reports []*Report, now time.Time, five string) string {
	if p.headroom() {
		if near := p.nearWhy(r, reports, five); near != "" {
			return near
		}
	}
	switch p.Strategy {
	case Expiring:
		if at := r.Limits.FiveHour.ResetsAt; !at.IsZero() {
			if tie := p.tiedWhy(r, reports, func(o *Report) time.Duration { return resetIn(o, now) }); tie != "" {
				return fmt.Sprintf("its 5-hour window resets in %s, %s", Duration(at.Sub(now)), tie)
			}
			return fmt.Sprintf("its 5-hour window resets first, in %s (%s)", Duration(at.Sub(now)), five)
		}
	case ExpiringWeekly:
		if in := weekResetIn(r, now); in != never {
			if tie := p.tiedWhy(r, reports, func(o *Report) time.Duration { return weekResetIn(o, now) }); tie != "" {
				return fmt.Sprintf("its week resets in %s, %s", Duration(in), tie)
			}
			return fmt.Sprintf("its week resets first, in %s (%.0f%% of its week used)", Duration(in), r.Limits.Weekly.Percent)
		}
		return fmt.Sprintf("its weekly reset is unknown (%s)", five)
	case Balance:
		w := r.Limits.Weekly
		why := "its weekly use is unknown"
		if w.Known {
			why = fmt.Sprintf("%.0f%% of its week is left", 100-w.Percent)
			if !w.ResetsAt.IsZero() {
				why += ", resetting in " + Duration(w.ResetsAt.Sub(now))
			}
		}
		if r.Sessions > 0 {
			why += fmt.Sprintf("; %d running", r.Sessions)
		}
		return why
	}
	return five + ", the least"
}

// tiedWhy says why r was taken over the accounts that reset when it does
// (resetIn of each), where fewer decides: against the one fewer would take
// next. It is "" when no other account resets then.
func (p Policy) tiedWhy(r *Report, reports []*Report, resetIn func(*Report) time.Duration) string {
	rs, _ := p.pool(reports)
	var names []string
	var next *Report
	for _, o := range rs {
		if o.Name == r.Name || resetIn(o) != resetIn(r) {
			continue
		}
		names = append(names, o.Name+"'s")
		if next == nil || fewer(o, next) {
			next = o
		}
	}
	if next == nil {
		return ""
	}
	as := "as " + names[0] + " does"
	if len(names) > 1 {
		as = "as " + strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1] + " do"
	}
	five, nextFive := r.Limits.FiveHour.Percent, next.Limits.FiveHour.Percent
	week, nextWeek := r.Limits.Weekly.Percent, next.Limits.Weekly.Percent
	switch {
	case five < nextFive:
		a, b := apart(five, nextFive)
		return fmt.Sprintf("%s, and it has less of its 5 hours used (%s against %s)", as, a, b)
	case five == nextFive && week < nextWeek:
		a, b := apart(week, nextWeek)
		if !r.Limits.Weekly.Known {
			a = "unknown, counted as unused,"
		}
		return fmt.Sprintf("%s, and it has as much of its 5 hours used (%.0f%%) but less of its week (%s against %s)", as, five, a, b)
	}
	return fmt.Sprintf("%s, with as much of its 5 hours and its week used (%.0f%%, %.0f%%)", as, five, week)
}

// apart writes two different percentages with as many decimals (up to two)
// as it takes to tell them apart.
func apart(a, b float64) (string, string) {
	for prec := 0; ; prec++ {
		x, y := strconv.FormatFloat(a, 'f', prec, 64)+"%", strconv.FormatFloat(b, 'f', prec, 64)+"%"
		if x != y || prec == 2 {
			return x, y
		}
	}
}

// nearWhy says why headroom took r over the account with the least of its
// 5 hours used, or "" when r is that account (or ties with it).
func (p Policy) nearWhy(r *Report, reports []*Report, five string) string {
	rs, _ := p.pool(reports)
	low := lowest(rs)
	if low == nil || low.Limits.FiveHour.Percent >= r.Limits.FiveHour.Percent {
		return ""
	}
	week := "unknown, counted as unused"
	if r.Limits.Weekly.Known {
		week = fmt.Sprintf("%.0f%%", r.Limits.Weekly.Percent)
	}
	return fmt.Sprintf("%s, within %d points of %s's %.0f%%, with less of its week used (%s against %.0f%%)",
		five, nearFive, low.Name, low.Limits.FiveHour.Percent, week, low.Limits.Weekly.Percent)
}

// Use says in a few words how far r is by what p goes by, as Why does but
// without comparing it with other accounts: for an account taken while the
// one Choose takes was passed over.
func (p Policy) Use(r *Report, now time.Time) string {
	if r == nil || !usable(r) {
		return ""
	}
	five := fmt.Sprintf("%.0f%% of its 5 hours used", r.Limits.FiveHour.Percent)
	if p.room(r) > 0 {
		switch p.Strategy {
		case Expiring:
			if at := r.Limits.FiveHour.ResetsAt; !at.IsZero() {
				return fmt.Sprintf("its 5-hour window resets in %s (%s)", Duration(at.Sub(now)), five)
			}
		case ExpiringWeekly:
			if in := weekResetIn(r, now); in != never {
				return fmt.Sprintf("its week resets in %s (%.0f%% of its week used)", Duration(in), r.Limits.Weekly.Percent)
			}
		case Balance:
			return p.Why(r, nil, now) // it names no other account
		}
	}
	return five
}

// resetIn is the time until r's 5-hour window resets; a window that is not
// running (no reset time) sorts last.
func resetIn(r *Report, now time.Time) time.Duration {
	at := r.Limits.FiveHour.ResetsAt
	if at.IsZero() {
		return never
	}
	return at.Sub(now)
}

// never is the time until a reset that is not known.
const never time.Duration = 1<<63 - 1

// weekResetIn is the time until r's weekly window resets. A reset that is
// not known sorts last, and so does one already past: that week has started
// over and its next reset is not known.
func weekResetIn(r *Report, now time.Time) time.Duration {
	w := r.Limits.Weekly
	if !w.Known || !w.ResetsAt.After(now) {
		return never
	}
	return w.ResetsAt.Sub(now)
}

// FreeAt returns when the first full account gets room again: the reset of
// its latest window at 100%. It is zero when no full account has a known
// reset time.
func (p Policy) FreeAt(reports []*Report, now time.Time) time.Time {
	var first time.Time
	for _, r := range reports {
		if !usable(r) {
			continue
		}
		var at time.Time
		for _, w := range p.windows(r) {
			if w.Percent >= 100 && w.ResetsAt.After(at) {
				at = w.ResetsAt
			}
		}
		if at.After(now) && (first.IsZero() || at.Before(first)) {
			first = at
		}
	}
	return first
}
