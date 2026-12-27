package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unicode"

	"github.com/spf13/cobra"

	"github.com/jhyunwoo/ccam/internal/clean"
	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/fsutil"
	"github.com/jhyunwoo/ccam/internal/launcher"
	"github.com/jhyunwoo/ccam/internal/usage"
)

// The menu bar is a SwiftBar plugin (github.com/swiftbar/SwiftBar): a script
// in SwiftBar's plugin folder that SwiftBar runs every menubarEvery and whose
// output, `ccam menubar`, it shows as a menu.
const (
	// menubarEvery is the refresh interval in the plugin's file name. The
	// lookups behind it go by the usual 60-second cache; a menu that is
	// always there asks less often than that.
	menubarEvery  = "5m"
	menubarPlugin = "ccam." + menubarEvery + ".sh"
	// menubarMark is in the script ccam writes: uninstall removes no other.
	menubarMark = "# Written by `ccam menubar install`"
)

func menubarCmd(e *env) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "menubar",
		Short: "Usage of every account in the macOS menu bar, as a SwiftBar plugin",
		Long: "Prints a menu in SwiftBar's format: the default account's 5-hour usage as the title, and for each\n" +
			"account its windows with their resets, and items that open Claude Code as it, make it the default\n" +
			"or leave it out of automatic choices. `ccam menubar install` puts a script that runs this in\n" +
			"SwiftBar's plugin folder (SwiftBar: `brew install swiftbar`), refreshed every " + menubarEvery + ".",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := menubarOS(); err != nil {
				return err
			}
			cfg, err := e.load()
			if err != nil {
				return err
			}
			reports := e.fetcher().FetchAll(context.Background(), usageAccounts(e, cfg), usage.Options{}, nil)
			self, _ := ccamPath() // without it the menu has no actions
			e.printf("%s\n", strings.Join(menuLines(cfg, reports, newOrgs(e, cfg, false).of, self, time.Now()), "\n"))
			return nil
		},
	}
	cmd.AddCommand(
		&cobra.Command{
			Use:   "install",
			Short: "Put the menu's script in SwiftBar's plugin folder",
			Args:  cobra.NoArgs,
			RunE:  func(cmd *cobra.Command, args []string) error { return menubarInstall(e) },
		},
		&cobra.Command{
			Use:   "uninstall",
			Short: "Remove the script `ccam menubar install` wrote",
			Args:  cobra.NoArgs,
			RunE:  func(cmd *cobra.Command, args []string) error { return menubarUninstall(e) },
		},
	)
	return cmd
}

func menubarOS() error {
	if runtime.GOOS != "darwin" {
		return errors.New("ccam menubar is for SwiftBar, which runs on macOS only")
	}
	return nil
}

// menuText is s as text of a menu line. SwiftBar splits its input into
// lines at every Unicode line break and a line into text and parameters at
// the first "|", so text from an account (an email, an organization's name,
// an error) must have neither, or it could add lines and actions.
func menuText(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '|' || r == '\u2028' || r == '\u2029' {
			return -1
		}
		return r
	}, clean.Text(s))
}

// swiftBarPath is path as the value of a SwiftBar bash= parameter, or ""
// when it cannot be one. SwiftBar reads a quoted value up to the quote, and
// runs the path through a shell with quotes around it only when it has a
// space, so nothing a shell or SwiftBar would act on may be in it.
func swiftBarPath(path string) string {
	if !strings.HasPrefix(path, "/") || strings.IndexFunc(path, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("/._-+@:, ", r)
	}) >= 0 {
		return ""
	}
	if strings.Contains(path, " ") {
		return `"` + path + `"`
	}
	return path
}

// menuLines is the menu in SwiftBar's format: the title, then after "---"
// one line per account with its details and actions in a submenu ("--").
// No line begins with text from an account, which could pass for "--". self
// is ccam's path, who gives an account's login, and at is now.
func menuLines(cfg *config.Config, reports []usage.Report, who func(*config.Profile) *config.Identity, self string, now time.Time) []string {
	def, _ := cfg.DefaultProfile()
	title := "ccam"
	var body []string
	run := swiftBarPath(self)
	for i := range reports {
		r := &reports[i]
		p, ok := cfg.Find(r.Name)
		if !ok {
			continue
		}
		if p == def {
			title = p.Name
			if r.Limits != nil && r.Limits.FiveHour.Known {
				title += fmt.Sprintf(" %.0f%%", r.Limits.FiveHour.Percent)
			}
		}
		head := p.Name + "  " + menuSummary(r)
		if p == def {
			head += "  (default)"
		}
		if p.SkipAuto {
			head += "  (off)"
		}
		body = append(body, head)
		if id := who(p); id != nil && id.Email != "" && p.API == nil {
			line := "--Logged in as " + menuText(id.Email)
			if id.Pool() != config.Personal && id.OrgName != "" {
				line += ", " + menuText(id.OrgName)
			}
			body = append(body, line)
		}
		if r.Limits != nil {
			body = append(body, menuWindow("5-hour", r.Limits.FiveHour, time.Time{}, now), menuWindow("Weekly", r.Limits.Weekly, r.At, now))
			for _, s := range r.Limits.Scoped {
				body = append(body, menuWindow(menuText(s.Name), s.Window, r.At, now))
			}
		}
		if r.Err != "" {
			body = append(body, "--Lookup: "+menuText(r.Err))
		}
		if run == "" {
			continue
		}
		body = append(body, "-----", fmt.Sprintf("--Open Claude Code | bash=%s param1=run param2=%s terminal=true", run, p.Name))
		if p != def {
			body = append(body, fmt.Sprintf("--Make default | bash=%s param1=use param2=%s terminal=false refresh=true", run, p.Name))
		}
		label, auto := "Leave out of automatic choice", "false"
		if p.SkipAuto {
			label, auto = "Use in automatic choice", "true"
		}
		body = append(body, fmt.Sprintf("--%s | bash=%s param1=config param2=set param3=%s.auto param4=%s terminal=false refresh=true", label, run, p.Name, auto))
	}
	if len(body) == 0 {
		body = []string{"No accounts yet: ccam add <name>"}
	}
	return append(append([]string{title, "---"}, body...), "---", "Refresh | refresh=true")
}

// menuSummary is an account's usage on its own line of the menu.
func menuSummary(r *usage.Report) string {
	switch {
	case r.Status == usage.StatusAPI:
		return "no limits (API)"
	case r.Status == usage.StatusLoggedOut:
		return "not logged in"
	case r.Limits == nil:
		return "usage unknown"
	}
	pct := func(w usage.Window) string {
		if !w.Known {
			return "-"
		}
		return fmt.Sprintf("%.0f%%", w.Percent)
	}
	return "5h " + pct(r.Limits.FiveHour) + " · 7d " + pct(r.Limits.Weekly)
}

// menuWindow is one window in an account's submenu. at is when a week's
// window was measured, for its pace; zero for the 5-hour window.
func menuWindow(label string, w usage.Window, at, now time.Time) string {
	if !w.Known {
		return "--" + label + " -"
	}
	s := fmt.Sprintf("--%s %.0f%%", label, w.Percent)
	if !w.ResetsAt.IsZero() {
		s += ", resets in " + usage.Duration(w.ResetsAt.Sub(now))
	}
	if p, ok := usage.PaceOf(w, at); ok && p.Ahead {
		s += ", ahead of pace"
	}
	return s
}

// swiftBarFolder asks macOS where SwiftBar keeps its plugins; tests replace
// it.
var swiftBarFolder = func() (string, error) {
	out, err := exec.Command("/usr/bin/defaults", "read", "com.ameba.SwiftBar", "PluginDirectory").Output()
	return strings.TrimSpace(string(out)), err
}

// menubarScript is where the menu's script goes; ok is false when SwiftBar
// has no plugin folder (it is not installed, or was never opened).
func menubarScript(e *env) (path string, ok bool) {
	dir, err := swiftBarFolder()
	if rest, home := strings.CutPrefix(dir, "~/"); home {
		dir = filepath.Join(e.paths.Home, rest) // SwiftBar expands it too
	}
	if info, serr := os.Stat(dir); err != nil || !filepath.IsAbs(dir) || serr != nil || !info.IsDir() {
		return "", false
	}
	return filepath.Join(dir, menubarPlugin), true
}

// oursMenubar reports whether the file at path is a script ccam wrote;
// missing is true when there is none.
func oursMenubar(path string) (ours, missing bool, err error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, true, nil
	}
	return bytes.Contains(data, []byte(menubarMark)), false, err
}

// menubarOf is the menu's script when it runs the ccam at self, "" when
// there is none: `ccam uninstall` removes it, and never one that runs
// another ccam.
func menubarOf(e *env, self string) string {
	if menubarOS() != nil {
		return ""
	}
	path, ok := menubarScript(e)
	if !ok {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil || !bytes.Contains(data, []byte(menubarMark)) || !bytes.Contains(data, []byte("\nexec "+launcher.ShellQuote(self)+" menubar\n")) {
		return ""
	}
	return path
}

func menubarInstall(e *env) error {
	if err := menubarOS(); err != nil {
		return err
	}
	path, ok := menubarScript(e)
	if !ok {
		return errors.New("SwiftBar has no plugin folder here. Install it with `brew install swiftbar`, open it once and choose its plugin folder, then run `ccam menubar install` again")
	}
	ours, missing, err := oursMenubar(path)
	if err != nil {
		return err
	}
	if !ours && !missing {
		return fmt.Errorf("%s is not a script ccam wrote; move it away first", path)
	}
	// SwiftBar runs plugins with a short PATH: the script names ccam by the
	// path that stays across upgrades.
	self, err := ccamPath()
	if err != nil {
		return err
	}
	script := "#!/bin/sh\n" + menubarMark + "; `ccam menubar uninstall` removes it.\nexec " + launcher.ShellQuote(self) + " menubar\n"
	if err := fsutil.AtomicWrite(path, []byte(script), 0o755); err != nil {
		return err
	}
	for _, v := range []string{"CCAM_HOME", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME"} {
		if os.Getenv(v) != "" {
			fmt.Fprintf(e.stderr, "ccam: $%s is set here. SwiftBar may not have it; the menu then shows the accounts of the default folders\n", v)
			break
		}
	}
	e.printf("✓ %s\nSwiftBar shows it in the menu bar in a moment, and refreshes it every %s.\n", path, menubarEvery)
	return nil
}

func menubarUninstall(e *env) error {
	if err := menubarOS(); err != nil {
		return err
	}
	path, ok := menubarScript(e)
	if !ok {
		e.printf("· Nothing to remove: SwiftBar has no plugin folder here.\n")
		return nil
	}
	ours, missing, err := oursMenubar(path)
	switch {
	case err != nil:
		return err
	case missing:
		e.printf("· Nothing to remove: there is no %s.\n", path)
		return nil
	case !ours:
		return fmt.Errorf("%s is not a script ccam wrote; it stays", path)
	}
	if err := os.Remove(path); err != nil {
		return err
	}
	e.printf("✓ Removed %s\n", path)
	return nil
}
