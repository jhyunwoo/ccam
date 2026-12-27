package cli

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/launcher"
	"github.com/jhyunwoo/ccam/internal/usage"
)

// setting is a key of `ccam config`: a setting for all accounts, at the top
// of config.toml, or one of an account (accountSettings), whose functions
// get that account as p.
type setting struct {
	key   string
	about string // what it takes and does, for the help
	// get is the value set, nil when it is not; def is what counts then,
	// nil for nothing.
	get func(c *config.Config, p *config.Profile) any
	def func(c *config.Config) any
	// set checks v and stores it; note is something to say after it.
	set   func(e *env, c *config.Config, p *config.Profile, v string) (note string, err error)
	unset func(c *config.Config, p *config.Profile) error
}

// settings are the settings for all accounts, in the order of the file.
func settings() []setting {
	return []setting{
		{
			key: "default", about: "the account a launch without a name uses: a name or number (default: the lowest number)",
			get: func(c *config.Config, _ *config.Profile) any { return text(c.Default) },
			def: func(c *config.Config) any {
				if p, err := c.DefaultProfile(); err == nil {
					return p.Name
				}
				return nil
			},
			set: func(_ *env, c *config.Config, _ *config.Profile, v string) (string, error) {
				p, err := c.MustFind(v)
				if err == nil {
					c.Default = p.Name
				}
				return "", err
			},
			unset: func(c *config.Config, _ *config.Profile) error { c.Default = ""; return nil },
		},
		{
			key: "claude_bin", about: "the claude to run: a command on PATH or a path (default: claude)",
			get: func(c *config.Config, _ *config.Profile) any { return text(c.ClaudeBin) },
			def: func(*config.Config) any { return "claude" },
			set: func(e *env, c *config.Config, _ *config.Profile, v string) (string, error) {
				if err := checkClaudeBin(e, v); err != nil {
					return "", err
				}
				c.ClaudeBin = v
				return "", nil
			},
			unset: func(c *config.Config, _ *config.Profile) error { c.ClaudeBin = ""; return nil },
		},
		oneOf("mcp_strategy", "how a group's MCP servers reach Claude Code", func(c *config.Config) *string { return &c.MCPStrategy }, config.MCPFlag, config.MCPSync),
		percent("auto_max_usage", "automatic choices prefer accounts below this usage", func(c *config.Config) *float64 { return &c.AutoMaxUsage }, 100.0),
		percent("auto_max_weekly", "the same for the weekly and model windows; auto_max_usage and max_usage then count for the 5-hour window only", func(c *config.Config) *float64 { return &c.AutoMaxWeekly }, nil),
		oneOf("auto_strategy", "how automatic choices choose among accounts with room", func(c *config.Config) *string { return &c.AutoStrategy }, usage.Headroom, usage.Expiring, usage.ExpiringWeekly, usage.Balance),
		onOff("cross_org", "automatic choices may take an account of another organization", func(c *config.Config) *bool { return &c.CrossOrg }, nil),
		oneOf("usage_source", "who asks for the usage: ccam, or Claude Code", func(c *config.Config) *string { return &c.UsageSource }, "live", "claude"),
		onOff("relay", "ccam stays beside an interactive session, so /ccam:switch can move it", func(c *config.Config) *bool { return &c.Relay }, nil),
		onOff("auto_switch", "at a usage limit, move an interactive session to another account with room", func(c *config.Config) *bool { return &c.AutoSwitch }, func(c *config.Config) string {
			switch {
			case !c.AutoSwitch:
				return ""
			case runtime.GOOS == "windows":
				return "auto_switch is ignored on Windows"
			}
			return "Sessions started from now on are moved; `ccam doctor` says what auto_switch needs and what Anthropic's help center says of it"
		}),
		onOff("use_priority", "automatic choices and `ccam next` go by each account's priority first", func(c *config.Config) *bool { return &c.UsePriority }, nil),
		oneOf("theme", "the colors of ccam's screens", func(c *config.Config) *string { return &c.Theme }, append([]string{"auto"}, config.Themes...)...),
	}
}

// accountSettings are the settings of one account, <account>.<key>.
func accountSettings() []setting {
	return []setting{
		{
			key: "auto", about: "true or false: whether automatic choices (next, pick, agent, --fallback, auto_switch) may take it; naming it always runs it (default: true)",
			get: func(_ *config.Config, p *config.Profile) any {
				if p.SkipAuto {
					return false
				}
				return nil
			},
			def: func(*config.Config) any { return true },
			set: func(_ *env, _ *config.Config, p *config.Profile, v string) (string, error) {
				on, err := parseBool(v)
				if err == nil {
					p.SkipAuto = !on
				}
				return "", err
			},
			unset: func(_ *config.Config, p *config.Profile) error { p.SkipAuto = false; return nil },
		},
		{
			key: "max_usage", about: "1-100: its own auto_max_usage; --max-usage wins over it (default: none)",
			get: func(_ *config.Config, p *config.Profile) any { return number(p.MaxUsage) },
			set: func(_ *env, _ *config.Config, p *config.Profile, v string) (string, error) {
				n, err := parsePercent(v)
				if err == nil {
					p.MaxUsage = n
				}
				return "", err
			},
			unset: func(_ *config.Config, p *config.Profile) error { p.MaxUsage = 0; return nil },
		},
		{
			key: "priority", about: "1 or more, a lower number first, while use_priority is on (default: none)",
			get: func(_ *config.Config, p *config.Profile) any {
				if p.Priority == 0 {
					return nil
				}
				return p.Priority
			},
			set: func(_ *env, c *config.Config, p *config.Profile, v string) (string, error) {
				n, err := strconv.Atoi(v)
				if err != nil || n < 1 {
					return "", fmt.Errorf("a priority is a whole number of 1 or more, not %q", v)
				}
				p.Priority = n
				if !c.UsePriority {
					return "Priorities are off; `ccam config set use_priority true` turns them on", nil
				}
				return "", nil
			},
			unset: func(_ *config.Config, p *config.Profile) error { p.Priority = 0; return nil },
		},
		{
			key: "slot", about: "its number, 1 or more: a free number is taken, a number in use is swapped with that account",
			get: func(_ *config.Config, p *config.Profile) any { return p.Slot },
			set: func(_ *env, c *config.Config, p *config.Profile, v string) (string, error) {
				n, err := strconv.Atoi(v)
				if err != nil {
					return "", fmt.Errorf("an account's number is a whole number of 1 or more, not %q", v)
				}
				was := p.Slot
				swapped, err := c.SetSlot(p.Name, n)
				if err != nil || swapped == "" {
					return "", err
				}
				return fmt.Sprintf("%s is number %d now", swapped, was), nil
			},
			unset: func(_ *config.Config, p *config.Profile) error {
				return fmt.Errorf("an account always has a number; `ccam config set %s.slot <number>` changes it", p.Name)
			},
		},
	}
}

// text and number are a setting's value, nil when it is not set.
func text(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func number(n float64) any {
	if n == 0 {
		return nil
	}
	return n
}

// oneOf is a setting that takes one of choices, the first being the default.
func oneOf(key, about string, field func(*config.Config) *string, choices ...string) setting {
	list := strings.Join(choices[:len(choices)-1], ", ") + " or " + choices[len(choices)-1]
	return setting{
		key: key, about: fmt.Sprintf("%s: %s (default: %s)", list, about, choices[0]),
		get: func(c *config.Config, _ *config.Profile) any { return text(*field(c)) },
		def: func(*config.Config) any { return choices[0] },
		set: func(_ *env, c *config.Config, _ *config.Profile, v string) (string, error) {
			if !slices.Contains(choices, v) {
				return "", fmt.Errorf("%s is %s, not %q", key, list, v)
			}
			*field(c) = v
			return "", nil
		},
		unset: func(c *config.Config, _ *config.Profile) error { *field(c) = ""; return nil },
	}
}

// percent is a setting that takes a usage of 1-100; def is what counts
// while it is not set (nil: nothing).
func percent(key, about string, field func(*config.Config) *float64, def any) setting {
	s := setting{
		key: key, about: "1-100: " + about,
		get: func(c *config.Config, _ *config.Profile) any { return number(*field(c)) },
		set: func(_ *env, c *config.Config, _ *config.Profile, v string) (string, error) {
			n, err := parsePercent(v)
			if err == nil {
				*field(c) = n
			}
			return "", err
		},
		unset: func(c *config.Config, _ *config.Profile) error { *field(c) = 0; return nil },
	}
	if def != nil {
		s.about += fmt.Sprintf(" (default: %v)", def)
		s.def = func(*config.Config) any { return def }
	} else {
		s.about += " (default: none)"
	}
	return s
}

// onOff is a setting that is true or false, false by default; note, when
// not nil, is what to say after it was set.
func onOff(key, about string, field func(*config.Config) *bool, note func(*config.Config) string) setting {
	return setting{
		key: key, about: "true or false: " + about + " (default: false)",
		get: func(c *config.Config, _ *config.Profile) any {
			if *field(c) {
				return true
			}
			return nil
		},
		def: func(*config.Config) any { return false },
		set: func(_ *env, c *config.Config, _ *config.Profile, v string) (string, error) {
			on, err := parseBool(v)
			if err != nil {
				return "", err
			}
			*field(c) = on
			if note != nil {
				return note(c), nil
			}
			return "", nil
		},
		unset: func(c *config.Config, _ *config.Profile) error { *field(c) = false; return nil },
	}
}

func parseBool(v string) (bool, error) {
	switch v {
	case "true", "on":
		return true, nil
	case "false", "off":
		return false, nil
	}
	return false, fmt.Errorf("the value is true or false, not %q", v)
}

func parsePercent(v string) (float64, error) {
	n, err := strconv.ParseFloat(v, 64)
	if err != nil || !(n >= 1 && n <= 100) {
		return 0, fmt.Errorf("the value is a usage from 1 to 100, not %q", v)
	}
	return n, nil
}

// checkClaudeBin reports a claude_bin no launch could start.
func checkClaudeBin(e *env, bin string) error {
	if strings.ContainsRune(bin, '/') || strings.ContainsRune(bin, filepath.Separator) {
		_, err := launcher.ResolveClaude(e.paths, bin)
		return err
	}
	if _, err := exec.LookPath(bin); err != nil {
		return fmt.Errorf("claude_bin %q is not a command on PATH", bin)
	}
	return nil
}

// findSetting resolves key in cfg: a setting for all accounts, or
// <account>.<setting> with the account's name or number. name is the key
// with the account's name.
func findSetting(cfg *config.Config, key string) (s setting, p *config.Profile, name string, err error) {
	account, field, isAccount := strings.Cut(key, ".")
	list, where := settings(), "ccam config --help lists the settings"
	if isAccount {
		if p, err = cfg.MustFind(account); err != nil {
			return s, nil, "", err
		}
		list, key, name = accountSettings(), field, p.Name+"."
	}
	for _, s := range list {
		if s.key == key {
			return s, p, name + key, nil
		}
	}
	var keys []string
	for _, s := range list {
		keys = append(keys, name+s.key)
	}
	if !isAccount {
		keys = append(keys, "<account>.auto", "<account>.max_usage", "<account>.priority", "<account>.slot")
	}
	return s, nil, "", fmt.Errorf("%q is not a setting. The settings are %s (%s)", name+key, strings.Join(keys, ", "), where)
}

// value is what s is in cfg, and whether that is set rather than its
// default; nil when it is neither set nor has a default.
func (s setting) value(cfg *config.Config, p *config.Profile) (v any, isSet bool) {
	if v := s.get(cfg, p); v != nil {
		return v, true
	}
	if s.def != nil {
		return s.def(cfg), false
	}
	return nil, false
}

// show writes a setting's value for people: "" for none.
func show(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

func configCmd(e *env) *cobra.Command {
	var asJSON bool
	var help strings.Builder
	help.WriteString("Shows and changes the settings in config.toml, checking each value.\n" +
		"Without a subcommand it lists them, as `ccam config list` does. A setting that is\n" +
		"not set shows its default, or nothing where it has none (null with --json).\n\n" +
		"Settings for all accounts:\n")
	for _, s := range settings() {
		fmt.Fprintf(&help, "  %-16s %s\n", s.key, s.about)
	}
	help.WriteString("\nSettings of one account, as <account>.<setting> (a name or number):\n")
	for _, s := range accountSettings() {
		fmt.Fprintf(&help, "  %-16s %s\n", s.key, s.about)
	}
	ls := func(cmd *cobra.Command, args []string) error { return listConfig(e, asJSON) }
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Show or change settings",
		Long:  strings.TrimRight(help.String(), "\n"),
		Example: "  ccam config\n" +
			"  ccam config set auto_max_usage 80\n" +
			"  ccam config set work.auto false\n" +
			"  ccam config set work.slot 1\n" +
			"  ccam config unset work.max_usage",
		Args: cobra.NoArgs,
		RunE: ls,
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print as JSON")
	lsCmd := &cobra.Command{Use: "list", Short: "List every setting and its value", Args: cobra.NoArgs, RunE: ls}
	lsCmd.Flags().BoolVar(&asJSON, "json", false, "print as JSON")
	getCmd := &cobra.Command{
		Use:   "get <key>",
		Short: "Print one setting's value",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := e.load()
			if err != nil {
				return err
			}
			s, p, _, err := findSetting(cfg, args[0])
			if err != nil {
				return err
			}
			v, _ := s.value(cfg, p)
			if asJSON {
				data, _ := json.Marshal(v)
				e.printf("%s\n", data)
				return nil
			}
			e.printf("%s\n", show(v))
			return nil
		},
	}
	getCmd.Flags().BoolVar(&asJSON, "json", false, "print as JSON")
	setCmd := &cobra.Command{
		Use:   "set <key> <value>",
		Short: "Change a setting",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			var name, note, now string
			err := changeConfig(e, func(cfg *config.Config) error {
				s, p, key, err := findSetting(cfg, args[0])
				if err != nil {
					return err
				}
				if note, err = s.set(e, cfg, p, args[1]); err != nil {
					return err
				}
				if s, p, _, err = findSetting(cfg, key); err != nil {
					return err // a new number has moved the account in the list
				}
				v, _ := s.value(cfg, p)
				name, now = key, show(v)
				return nil
			})
			if err != nil {
				return err
			}
			if e.dryRun {
				e.printf("Would set %s = %s.\n", name, now)
				return nil
			}
			e.printf("✓ %s = %s\n", name, now)
			if note != "" {
				e.printf("  %s\n", note)
			}
			return nil
		},
	}
	unsetCmd := &cobra.Command{
		Use:   "unset <key>",
		Short: "Put a setting back to its default",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var name, now string
			err := changeConfig(e, func(cfg *config.Config) error {
				s, p, key, err := findSetting(cfg, args[0])
				if err != nil {
					return err
				}
				if err := s.unset(cfg, p); err != nil {
					return err
				}
				v, _ := s.value(cfg, p)
				name, now = key, show(v)
				return nil
			})
			switch {
			case err != nil:
				return err
			case e.dryRun:
				e.printf("Would unset %s.\n", name)
			case now == "":
				e.printf("✓ %s is not set now\n", name)
			default:
				e.printf("✓ %s is not set now (default: %s)\n", name, now)
			}
			return nil
		},
	}
	pathCmd := &cobra.Command{
		Use:   "path",
		Short: "Print where config.toml is",
		Args:  cobra.NoArgs,
		Run:   func(cmd *cobra.Command, args []string) { e.printf("%s\n", e.paths.ConfigFile()) },
	}
	cmd.AddCommand(lsCmd, getCmd, setCmd, unsetCmd, pathCmd)
	return cmd
}

// changeConfig applies change to the config and saves it (env.update); a
// dry run applies it to a copy that is not saved, so that it still checks.
func changeConfig(e *env, change func(*config.Config) error) error {
	if e.dryRun {
		cfg, err := e.load()
		if err != nil {
			return err
		}
		return change(cfg)
	}
	_, err := e.update(change)
	return err
}

// listConfig prints every setting: those for all accounts, then each
// account's. As JSON it is one object of key and value, null for a setting
// without a value.
func listConfig(e *env, asJSON bool) error {
	cfg, err := e.load()
	if err != nil {
		return err
	}
	type row struct {
		key   string
		v     any
		isSet bool
	}
	var rows []row
	for _, s := range settings() {
		v, isSet := s.value(cfg, nil)
		rows = append(rows, row{s.key, v, isSet})
	}
	for i := range cfg.Profiles {
		p := &cfg.Profiles[i]
		for _, s := range accountSettings() {
			v, isSet := s.value(cfg, p)
			rows = append(rows, row{p.Name + "." + s.key, v, isSet})
		}
	}
	if asJSON {
		// Written by hand to keep the order of the settings.
		var b strings.Builder
		b.WriteString("{\n")
		for i, r := range rows {
			k, _ := json.Marshal(r.key)
			v, _ := json.Marshal(r.v)
			fmt.Fprintf(&b, "  %s: %s", k, v)
			if i < len(rows)-1 {
				b.WriteString(",")
			}
			b.WriteString("\n")
		}
		b.WriteString("}\n")
		e.printf("%s", b.String())
		return nil
	}
	for _, r := range rows {
		switch {
		case r.isSet:
			e.printf("%s = %s\n", r.key, show(r.v))
		case r.v != nil:
			e.printf("%s = %s (default)\n", r.key, show(r.v))
		default:
			e.printf("%s = (not set)\n", r.key)
		}
	}
	for _, u := range cfg.Unknown() {
		fmt.Fprintf(e.stderr, "ccam: config.toml %s\n", u)
	}
	return nil
}
