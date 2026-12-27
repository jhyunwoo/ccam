package cli

import (
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/fsutil"
	"github.com/jhyunwoo/ccam/internal/usage"
)

// usagePolicy is the rule next --auto judges accounts by, or the default
// one when the config's cannot be used.
func usagePolicy(cfg *config.Config) usage.Policy {
	p, err := choiceFlags{}.policy(cfg, nil)
	if err != nil {
		return usage.Policy{}
	}
	return p
}

// usageRows is what `ccam usage --json` prints: the reports with the pace
// of their week windows, who each account is logged in as and how old its
// values are (what `ccam usage import` on another computer matches and
// dates them by), and when an account at a limit can be used again.
func usageRows(e *env, cfg *config.Config, reports []usage.Report, usableFirst bool) []*usage.Report {
	p := usagePolicy(cfg)
	org := newOrgs(e, cfg, false)
	now := time.Now()
	rows := make([]*usage.Report, len(reports))
	for i := range reports {
		r := reports[i].WithPace()
		if prof, ok := cfg.Find(r.Name); ok && prof.API == nil {
			if id := org.of(prof); id != nil {
				r.Email, r.OrgUUID = id.Email, id.OrgUUID
			}
		}
		if r.Limits != nil && !r.At.IsZero() {
			age := math.Round(max(0, now.Sub(r.Oldest()).Seconds())*10) / 10
			r.AgeSeconds = &age
		}
		if at, ok := p.UsableAt(&r); ok {
			r.UsableAt = at
		}
		rows[i] = &r
	}
	if usableFirst {
		rows = p.UsableFirst(rows)
	}
	return rows
}

func usageImportCmd(e *env) *cobra.Command {
	var hold time.Duration
	cmd := &cobra.Command{
		Use:   "import <file|->",
		Short: "Take the usage another computer measured (its `ccam usage --json`) for the same accounts",
		Long: "Computers that run the same accounts can leave the usage lookups to one of them:\n\n" +
			"  ccam usage --json | ssh laptop ccam usage import - --hold 10m\n\n" +
			"A row is taken for the account here that is logged in with the same email and organization, when it is\n" +
			"newer than the usage saved here. Its age is its age_seconds and, for a file, the time since the file was\n" +
			"written, so the two clocks need not agree; output over 1h old is refused. No login is read or sent. A limit Claude Code reported here stays whatever the row says.\n\n" +
			"--hold keeps ccam here from looking those accounts up for that long: at most 1h after the usage was\n" +
			"measured, and not past its earliest reset. --hold 0 ends the holds of all accounts here.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if hold < 0 || hold > usage.MaxHold {
				return fmt.Errorf("--hold must be between 0 and %s", usage.Duration(usage.MaxHold))
			}
			var data []byte
			var err error
			now := time.Now()
			waited := time.Duration(0) // since the output was written
			if args[0] == "-" {
				if data, err = io.ReadAll(io.LimitReader(e.in, usage.MaxImport+1)); err == nil && len(data) > usage.MaxImport {
					err = fmt.Errorf("the input is too large")
				}
				waited = fileAge(os.Stdin.Stat, now) // `import - < file`
			} else {
				data, err = fsutil.ReadRegular(args[0], usage.MaxImport)
				waited = fileAge(func() (os.FileInfo, error) { return os.Stat(args[0]) }, now)
			}
			if err != nil {
				return err
			}
			readings, err := usage.ParseImport(data, waited, now)
			if err != nil {
				return err
			}
			cfg, err := e.load()
			if err != nil {
				return err
			}
			return importUsage(e, cfg, readings, hold, cmd.Flags().Changed("hold"), now)
		},
	}
	cmd.Flags().DurationVar(&hold, "hold", 0, "do not look these accounts up for this long, such as 10m (at most 1h; 0 ends a hold)")
	return cmd
}

// fileAge is how long ago the regular file stat describes was written; 0
// for a pipe, whose output is new.
func fileAge(stat func() (os.FileInfo, error), now time.Time) time.Duration {
	info, err := stat()
	if err != nil || !info.Mode().IsRegular() {
		return 0
	}
	return max(now.Sub(info.ModTime()), 0)
}

// importUsage saves each account's newest reading of the same login, and
// sets or ends its hold when --hold was given (holding). Files are named by
// the accounts here only, never by anything a reading says.
func importUsage(e *env, cfg *config.Config, readings []usage.Reading, hold time.Duration, holding bool, now time.Time) error {
	org := newOrgs(e, cfg, false)
	dir := usageStateDir(e)
	matched := 0
	for i := range cfg.Profiles {
		p := &cfg.Profiles[i]
		id := org.of(p)
		if p.API != nil || id == nil || id.Email == "" || id.OrgUUID == "" {
			continue
		}
		var rd *usage.Reading
		for j := range readings {
			if c := &readings[j]; strings.EqualFold(c.Email, id.Email) && c.OrgUUID == id.OrgUUID && (rd == nil || c.At.After(rd.At)) {
				rd = c
			}
		}
		if rd == nil {
			if _, held := usage.Held(dir, p.Name, now); held && holding && hold == 0 {
				if err := usage.SetHold(dir, p.Name, now, now); err != nil {
					return err
				}
				e.printf("· %s: hold ended\n", p.Name)
			}
			continue
		}
		matched++
		saved, err := usage.SaveImport(dir, p.Name, rd.Limits, rd.At, now)
		if err != nil {
			return err
		}
		line := fmt.Sprintf("· %s: kept the usage saved here, which is as new", p.Name)
		if saved {
			line = fmt.Sprintf("✓ %s: took the usage measured %s", p.Name, Ago(now.Sub(rd.At)))
		}
		if holding {
			until := rd.HoldUntil(now, hold)
			if err := usage.SetHold(dir, p.Name, until, now); err != nil {
				return err
			}
			switch {
			case hold == 0:
				line += "; hold ended"
			case until.After(now):
				line += "; no lookups here for " + usage.Duration(until.Sub(now))
			default:
				line += "; not held (the usage is over 1h old, or a window resets now)"
			}
		}
		e.printf("%s\n", line)
	}
	if matched == 0 {
		e.printf("No account here is logged in with the email and organization of a row that has usage.\n")
	}
	return nil
}
