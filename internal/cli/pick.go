package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/fsutil"
	"github.com/jhyunwoo/ccam/internal/lock"
	"github.com/jhyunwoo/ccam/internal/usage"
)

// recentPick is how long a picked account goes to the back of the line, so
// workers that start together get different accounts.
const recentPick = 2 * time.Minute

type pickResult struct {
	Name     string        `json:"name"`
	Slot     int           `json:"slot"`
	Email    string        `json:"email,omitempty"`
	FiveHour *usage.Window `json:"five_hour,omitempty"`
	Weekly   *usage.Window `json:"weekly,omitempty"`
	Source   string        `json:"source,omitempty"`
	Reason   string        `json:"reason,omitempty"` // why this account was chosen
}

func pickCmd(e *env) *cobra.Command {
	var asJSON bool
	var model string
	var choice choiceFlags
	cmd := &cobra.Command{
		Use:   "pick [--json] [--model <model>] [--max-usage N] [--strategy S] [--wait[=D]]",
		Short: "Print the account with the most room, for scripts and parallel workers",
		Long: "Chooses a logged-in account by usage, the way next --auto does, and prints its\n" +
			"name. Calls made within 2 minutes of each other get different accounts while\n" +
			"there are enough accounts with room, so workers started together spread out;\n" +
			"further ones go where the most room is left for each.\n" +
			"With --model, that model's weekly limit counts too. With no account to pick,\n" +
			"ccam exits with code 75; --wait waits for an account to reset instead.\n" +
			"An account with auto off (ccam config set <account>.auto false) is never picked.",
		Example: "  ccam \"$(ccam pick)\" -p \"fix the failing tests\"\n" +
			"  for t in a b c; do ccam \"$(ccam pick)\" -p \"task $t\" & done; wait\n" +
			"  ccam pick --json --model opus --max-usage 80",
		Args: func(cmd *cobra.Command, args []string) error {
			if err := spacedValue(cmd, args, "wait", DefaultWait); err != nil {
				return err
			}
			return cobra.NoArgs(cmd, args)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := e.load()
			if err != nil {
				return err
			}
			p, err := choice.policy(cfg, nil)
			if err != nil {
				return err
			}
			p.Model = model
			d, err := waitFor(choice.wait)
			if err != nil {
				return err
			}
			// Workers stay in the organization of the session that asks,
			// else of the account this folder would start.
			base := callerProfile(e, cfg)
			org := newOrgs(e, cfg, choice.crossOrg)
			var profs []*config.Profile
			var off []string // left out only by auto = false
			for i := range cfg.Profiles {
				prof := &cfg.Profiles[i]
				switch {
				case !hasLogin(e, prof) || !org.fits(base, prof):
				case prof.SkipAuto:
					off = append(off, prof.Name)
				default:
					profs = append(profs, prof)
				}
			}
			if len(profs) == 0 {
				return noRoom(noChoice("no account to pick", off, org.none(base, "no logged-in account to pick")))
			}
			var picked *usage.Report
			var all []*usage.Report
			prof, err := untilRoom(e, p, d, "no account with known usage and headroom (see `ccam usage`)", func() (*config.Profile, []*usage.Report, error) {
				prof, r, reports, err := pickOnce(e, cfg, profs, p)
				picked, all = r, reports
				return prof, reports, err
			})
			if err != nil {
				return err
			}
			if !asJSON {
				e.printf("%s\n", prof.Name)
				return nil
			}
			now := clock()
			why := p.Why(picked, all, now)
			if top := p.Choose(all, now); top != picked {
				// spread passed over top, picked a moment ago: Why would
				// compare picked with every account.
				why = p.Use(picked, now) + "; " + top.Name + " was picked a moment ago"
			}
			out := pickResult{Name: prof.Name, Slot: prof.Slot, Email: prof.Email, Source: picked.Source, Reason: why}
			if l := picked.Limits; l != nil {
				out.FiveHour, out.Weekly = &l.FiveHour, &l.Weekly
			}
			data, _ := json.MarshalIndent(out, "", "  ")
			e.printf("%s\n", data)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the account and its usage as JSON")
	cmd.Flags().StringVar(&model, "model", "", "count this model's weekly limit too, e.g. opus")
	choice.add(cmd)
	return cmd
}

// pickPath records when an account was last picked.
func pickPath(e *env, name string) string { return filepath.Join(e.paths.State, "picks", name) }

// picksLock is held while an account is chosen and marked as picked.
func picksLock(e *env) string { return filepath.Join(e.paths.State, "picks.lock") }

// recentPicks counts the picks of account name within recentPick. A pick dated
// after now (the clock was set back) is not recent.
func recentPicks(e *env, name string, now time.Time) int {
	recent := func(at time.Time) bool { return !at.After(now) && now.Sub(at) < recentPick }
	info, err := os.Stat(pickPath(e, name))
	if err != nil {
		return 0
	}
	times := pickTimes(e, name)
	if len(times) == 0 {
		times = []time.Time{info.ModTime()} // unreadable: at least one
	}
	n := 0
	for _, at := range times {
		if recent(at) {
			n++
		}
	}
	return n
}

// pickTimes are the times notePick recorded for account name.
func pickTimes(e *env, name string) []time.Time {
	data, _ := os.ReadFile(pickPath(e, name))
	var out []time.Time
	for line := range strings.Lines(string(data)) {
		if at, err := time.Parse(time.RFC3339, strings.TrimSpace(line)); err == nil {
			out = append(out, at)
		}
	}
	return out
}

// writePicks saves times, the latest last. An older ccam goes by the file's
// time, so it is the latest pick's.
func writePicks(e *env, name string, times []time.Time) {
	var b strings.Builder
	for _, at := range times {
		b.WriteString(at.UTC().Format(time.RFC3339) + "\n")
	}
	last := times[len(times)-1]
	if fsutil.WriteFast(pickPath(e, name), []byte(b.String())) == nil {
		_ = os.Chtimes(pickPath(e, name), last, last)
	}
}

// notePick records that account name was picked now, beside its other recent
// picks.
func notePick(e *env, name string, now time.Time) {
	times := slices.DeleteFunc(pickTimes(e, name), func(at time.Time) bool { return at.After(now) || now.Sub(at) >= recentPick })
	writePicks(e, name, append(times, now))
}

// dropPick takes back the pick notePick recorded at at; the account's other
// picks stay.
func dropPick(e *env, name string, at time.Time) {
	if l, err := waitLock(picksLock(e), time.Second); err == nil {
		defer l.Unlock()
	}
	times := pickTimes(e, name)
	i := slices.IndexFunc(times, at.Truncate(time.Second).Equal)
	switch {
	case i < 0:
	case len(times) == 1:
		_ = os.Remove(pickPath(e, name))
	default:
		writePicks(e, name, slices.Delete(times, i, i+1))
	}
}

// pickOnce chooses under a lock, so concurrent picks see each other's
// choice: accounts picked within recentPick come last. The usage is looked up
// before it, so that a slow lookup holds up nobody else's choice.
func pickOnce(e *env, cfg *config.Config, profs []*config.Profile, p usage.Policy) (*config.Profile, *usage.Report, []*usage.Report, error) {
	reports := reportsOf(e, cfg, profs, usage.Options{})
	l, err := waitLock(picksLock(e), 30*time.Second)
	if err != nil {
		return nil, nil, nil, err
	}
	defer l.Unlock()
	now := clock()
	best := spread(e, p, reports, now)
	if best == nil {
		return nil, nil, reports, nil
	}
	if !e.dryRun {
		notePick(e, best.Name, now)
	}
	prof, _ := cfg.Find(best.Name)
	return prof, best, reports, nil
}

// spread chooses by p among reports, the accounts picked within recentPick
// (by ccam pick, or by an auto_switch hook) last. When all of them were, it
// shares the work out by the room they have, counting those picks.
func spread(e *env, p usage.Policy, reports []*usage.Report, now time.Time) *usage.Report {
	taken := map[*usage.Report]int{}
	var fresh []*usage.Report
	for _, r := range reports {
		if taken[r] = recentPicks(e, r.Name, now); taken[r] == 0 {
			fresh = append(fresh, r)
		}
	}
	if best := p.Choose(fresh, now); best != nil {
		return best
	}
	return p.Share(reports, func(r *usage.Report) int { return taken[r] }, now)
}

// waitLock takes the flock at path, retrying until timeout.
func waitLock(path string, timeout time.Duration) (*lock.Flock, error) {
	deadline := time.Now().Add(timeout)
	for {
		l, err := lock.TryFlock(path)
		if err == nil || !errors.Is(err, lock.ErrBusy) {
			return l, err
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("another ccam pick holds %s", path)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
