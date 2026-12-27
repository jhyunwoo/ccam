package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jhyunwoo/ccam/internal/launcher"
	"github.com/jhyunwoo/ccam/internal/usage"
)

// ccam config lists every setting with its value or default, and get, set
// and unset work on one; a comment in the file outlives a change.
func TestConfigListGetSetUnset(t *testing.T) {
	c := newTestCLI(t, nil)
	raw, _ := os.ReadFile(c.p.ConfigFile())
	os.WriteFile(c.p.ConfigFile(), append([]byte("# my settings\n"), raw...), 0o600)

	out := c.ok("config")
	for _, want := range []string{"default = personal (default)\n", "auto_max_usage = 100 (default)\n", "auto_max_weekly = (not set)\n", "auto_switch = false (default)\n",
		"work.auto = true (default)\n", "work.max_usage = (not set)\n", "work.priority = (not set)\n", "work.slot = 2\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("config: missing %q in\n%s", want, out)
		}
	}
	if c.ok("config", "list") != out {
		t.Error("config list differs from config")
	}

	if out := c.ok("config", "set", "auto_max_usage", "80"); out != "✓ auto_max_usage = 80\n" {
		t.Errorf("set: %q", out)
	}
	c.ok("config", "set", "auto_max_weekly", "97.5")
	c.ok("config", "set", "auto_strategy", "balance")
	c.ok("config", "set", "cross_org", "on")
	c.ok("config", "set", "default", "2")
	cfg := c.cfg()
	if cfg.AutoMaxUsage != 80 || cfg.AutoMaxWeekly != 97.5 || cfg.AutoStrategy != usage.Balance || !cfg.CrossOrg || cfg.Default != "work" {
		t.Fatalf("saved: %+v", cfg)
	}
	if raw, _ := os.ReadFile(c.p.ConfigFile()); !strings.Contains(string(raw), "# my settings\n") {
		t.Errorf("the comment is gone:\n%s", raw)
	}
	if out := c.ok("config", "get", "auto_max_usage"); out != "80\n" {
		t.Errorf("get: %q", out)
	}
	if out := c.ok("config", "get", "default", "--json"); out != "\"work\"\n" {
		t.Errorf("get --json: %q", out)
	}
	if out := c.ok("config", "get", "work.max_usage"); out != "\n" {
		t.Errorf("get of a setting without a value: %q", out)
	}
	if out := c.ok("config", "get", "work.max_usage", "--json"); out != "null\n" {
		t.Errorf("get --json of a setting without a value: %q", out)
	}

	var all map[string]any
	out = c.ok("config", "--json")
	if err := json.Unmarshal([]byte(out), &all); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if all["auto_max_usage"] != 80.0 || all["cross_org"] != true || all["relay"] != false || all["theme"] != "auto" || all["work.auto"] != true || all["side.slot"] != 3.0 {
		t.Errorf("config --json: %v", all)
	}
	if v, ok := all["work.priority"]; !ok || v != nil {
		t.Errorf("a setting without a value is not null: %v %v", v, ok)
	}
	// In the order of the settings, not of the alphabet.
	if strings.Index(out, `"default"`) > strings.Index(out, `"auto_max_usage"`) || strings.Index(out, `"theme"`) > strings.Index(out, `"personal.auto"`) {
		t.Errorf("order:\n%s", out)
	}

	if out := c.ok("config", "unset", "auto_max_usage"); out != "✓ auto_max_usage is not set now (default: 100)\n" {
		t.Errorf("unset: %q", out)
	}
	if out := c.ok("config", "unset", "auto_max_weekly"); out != "✓ auto_max_weekly is not set now\n" {
		t.Errorf("unset: %q", out)
	}
	if cfg := c.cfg(); cfg.AutoMaxUsage != 0 || cfg.AutoMaxWeekly != 0 {
		t.Fatalf("unset: %+v", cfg)
	}
	if out := c.ok("config", "path"); strings.TrimSpace(out) != c.p.ConfigFile() {
		t.Errorf("path: %q", out)
	}
}

// An account's settings are <account>.<setting>, by name or number; slot
// takes a free number or swaps with the account that has it.
func TestConfigAccountSettings(t *testing.T) {
	c := newTestCLI(t, nil)
	if out := c.ok("config", "set", "work.auto", "false"); out != "✓ work.auto = false\n" {
		t.Errorf("%q", out)
	}
	if out := c.ok("config", "set", "3.max_usage", "60"); out != "✓ side.max_usage = 60\n" {
		t.Errorf("by number: %q", out)
	}
	if out := c.ok("config", "set", "side.priority", "2"); !strings.HasPrefix(out, "✓ side.priority = 2\n") || !strings.Contains(out, "`ccam config set use_priority true`") {
		t.Errorf("a priority while they are off: %q", out)
	}
	c.ok("config", "set", "use_priority", "true")
	if out := c.ok("config", "set", "personal.priority", "1"); out != "✓ personal.priority = 1\n" {
		t.Errorf("%q", out)
	}
	cfg := c.cfg()
	work, _ := cfg.Find("work")
	side, _ := cfg.Find("side")
	if !work.SkipAuto || side.MaxUsage != 60 || side.Priority != 2 || !cfg.UsePriority {
		t.Fatalf("saved: %+v %+v", work, side)
	}
	if raw, _ := os.ReadFile(c.p.ConfigFile()); !strings.Contains(string(raw), "skip_auto = true") {
		t.Errorf("auto = false is saved as skip_auto = true:\n%s", raw)
	}
	if out := c.ok("list"); !strings.Contains(out, "Auto") || !strings.Contains(out, "off") {
		t.Errorf("list does not mark work:\n%s", out)
	}
	var rows []struct {
		Name     string  `json:"name"`
		Auto     bool    `json:"auto"`
		MaxUsage float64 `json:"max_usage"`
	}
	if err := json.Unmarshal([]byte(c.ok("list", "--json")), &rows); err != nil || rows[0].Auto != true || rows[1].Auto != false || rows[2].MaxUsage != 60 {
		t.Errorf("list --json: %v %+v", err, rows)
	}

	if out := c.ok("config", "set", "work.slot", "7"); out != "✓ work.slot = 7\n" {
		t.Errorf("a free number: %q", out)
	}
	if out := c.ok("config", "set", "work.slot", "1"); out != "✓ work.slot = 1\n  personal is number 7 now\n" {
		t.Errorf("a number in use: %q", out)
	}
	cfg = c.cfg()
	if p, _ := cfg.Find("1"); p == nil || p.Name != "work" {
		t.Errorf("number 1 is %+v", p)
	}
	if p, _ := cfg.Find("7"); p == nil || p.Name != "personal" {
		t.Errorf("number 7 is %+v", p)
	}

	c.ok("config", "unset", "work.auto")
	c.ok("config", "unset", "side.max_usage")
	c.ok("config", "unset", "side.priority")
	cfg = c.cfg()
	work, _ = cfg.Find("work")
	side, _ = cfg.Find("side")
	if work.SkipAuto || side.MaxUsage != 0 || side.Priority != 0 {
		t.Fatalf("unset: %+v %+v", work, side)
	}
	if out := c.ok("list"); strings.Contains(out, "Auto") {
		t.Errorf("the Auto column with no account left out:\n%s", out)
	}
}

// A value that cannot work or a key that is no setting changes nothing, and
// the error names the settings there are; --dry-run checks and saves nothing.
func TestConfigRefusesAndDryRun(t *testing.T) {
	c := newTestCLI(t, nil)
	before, _ := os.ReadFile(c.p.ConfigFile())
	for _, k := range []struct {
		args []string
		want string
	}{
		{[]string{"set", "auto_max_usage", "0"}, "1 to 100"},
		{[]string{"set", "auto_max_usage", "101"}, "1 to 100"},
		{[]string{"set", "auto_max_weekly", "many"}, "1 to 100"},
		{[]string{"set", "work.max_usage", "150"}, "1 to 100"},
		{[]string{"set", "auto_strategy", "random"}, "headroom, expiring, expiring-weekly or balance"},
		{[]string{"set", "usage_source", "cache"}, "live or claude"},
		{[]string{"set", "theme", "pink"}, "auto, dark"},
		{[]string{"set", "relay", "maybe"}, "true or false"},
		{[]string{"set", "work.auto", "1"}, "true or false"},
		{[]string{"set", "default", "nobody"}, `no account "nobody"`},
		{[]string{"set", "claude_bin", "no-such-claude-anywhere"}, "not a command on PATH"},
		{[]string{"set", "claude_bin", filepath.Join(c.p.Home, "no", "claude")}, "not an executable file"},
		{[]string{"set", "work.priority", "0"}, "1 or more"},
		{[]string{"set", "work.slot", "0"}, "1 or more"},
		{[]string{"set", "work.slot", "x"}, "1 or more"},
		{[]string{"unset", "work.slot"}, "always has a number"},
		{[]string{"set", "auto_max", "80"}, "auto_max_usage, auto_max_weekly"},
		{[]string{"get", "automax"}, "<account>.auto, <account>.max_usage, <account>.priority, <account>.slot"},
		{[]string{"set", "work.automatic", "false"}, "work.auto, work.max_usage, work.priority, work.slot"},
		{[]string{"get", "nobody.auto"}, `no account "nobody"`},
		{[]string{"set", "auto_max_usage"}, "accepts 2 arg"},
	} {
		_, errOut, code := c.run("", append([]string{"config"}, k.args...)...)
		if code == 0 || !strings.Contains(errOut, k.want) {
			t.Errorf("config %v: %d %q, want %q", k.args, code, errOut, k.want)
		}
	}
	for _, k := range []struct {
		args []string
		want string
	}{
		{[]string{"set", "auto_max_usage", "80"}, "Would set auto_max_usage = 80.\n"},
		{[]string{"set", "2.auto", "off"}, "Would set work.auto = false.\n"},
		{[]string{"set", "side.slot", "1"}, "Would set side.slot = 1.\n"},
		{[]string{"unset", "default"}, "Would unset default.\n"},
	} {
		out, errOut, code := c.run("", append([]string{"--dry-run", "config"}, k.args...)...)
		if code != 0 || out != k.want {
			t.Errorf("--dry-run config %v: %d %q %q", k.args, code, out, errOut)
		}
	}
	if _, errOut, code := c.run("", "--dry-run", "config", "set", "theme", "pink"); code == 0 || !strings.Contains(errOut, "auto, dark") {
		t.Errorf("a dry run does not check the value: %d %q", code, errOut)
	}
	if after, _ := os.ReadFile(c.p.ConfigFile()); string(after) != string(before) {
		t.Errorf("the file changed:\n%s", after)
	}
	// claude_bin takes a command that is there: the stub on PATH.
	if out := c.ok("config", "set", "claude_bin", stubClaude); !strings.HasPrefix(out, "✓ claude_bin = ") {
		t.Errorf("%q", out)
	}
}

func setAuto(t *testing.T, c *testCLI, on bool, names ...string) {
	t.Helper()
	for _, n := range names {
		v := "false"
		if on {
			v = "true"
		}
		c.ok("config", "set", n+".auto", v)
	}
}

// An account with auto off is left out by pick, next --auto and plain next,
// but runs when it is named; when every other account is left out, the
// error says so and how to put one back.
func TestAutoOffIsLeftOutOfChoices(t *testing.T) {
	c := newTestCLI(t, map[string]int{"personal": 60, "work": 10, "side": 30})
	c.ok("config", "set", "claude_bin", stubClaude)
	setAuto(t, c, false, "work")

	var got []string
	for range 3 {
		got = append(got, strings.TrimSpace(c.ok("pick")))
	}
	if want := []string{"side", "personal", "side"}; !slices.Equal(got, want) {
		t.Errorf("picked %v, want %v", got, want)
	}
	here := func(out, name string) bool {
		return strings.Contains(out, "profiles/"+name) || strings.Contains(out, `profiles\`+name)
	}
	if out, errOut, code := c.run("", "--dry-run", "next", "--auto"); code != 0 || !here(out, "side") {
		t.Errorf("next --auto: %d %q %q", code, out, errOut)
	}
	// The turn after personal (the first in number order) is work's.
	if out, errOut, code := c.run("", "--dry-run", "next"); code != 0 || !here(out, "side") {
		t.Errorf("next: %d %q %q", code, out, errOut)
	}
	e, cfg := c.env()
	if pl, err := launcher.Ready(e.paths, cfg, "work", nil, true); err != nil || pl.Profile.Name != "work" {
		t.Errorf("naming it: %v %+v", err, pl)
	}
	out, _, _ := c.run("", "usage")
	if !strings.Contains(out, " 2 work") || !strings.Contains(out, "auto off") || !strings.Contains(out, "→ next --auto picks side: 30% of its 5 hours used, the least; auto is off for work\n") {
		t.Errorf("usage:\n%s", out)
	}
	var reports []usage.Report
	out, _, _ = c.run("", "usage", "--json")
	if err := json.Unmarshal([]byte(out), &reports); err != nil || !reports[1].SkipAuto || reports[0].SkipAuto {
		t.Errorf("usage --json: %v %s", err, out)
	}

	setAuto(t, c, false, "personal", "side")
	hint := "personal, work and side are left out of automatic choice (`ccam config set personal.auto true` puts personal back)"
	if _, errOut, code := c.run("", "pick"); code != exitNoRoom || !strings.Contains(errOut, "no account to pick: "+hint) {
		t.Errorf("pick with every account left out: %d %q", code, errOut)
	}
	if _, errOut, code := c.run("", "--dry-run", "next", "--auto", "--wait"); code != exitNoRoom || !strings.Contains(errOut, hint) {
		t.Errorf("next --auto with every account left out: %d %q", code, errOut)
	}
	if _, errOut, code := c.run("", "--dry-run", "next"); code == 0 || !strings.Contains(errOut, "work and side are left out of automatic choice (`ccam config set work.auto true` puts work back)") {
		t.Errorf("next with every other account left out: %d %q", code, errOut)
	}
	if out, _, _ := c.run("", "usage"); strings.Contains(out, "→") {
		t.Errorf("usage advises an account though all are left out:\n%s", out)
	}
}

// --fallback and ccam agent pass over an account with auto off, and
// auto_switch does too: with no other candidate its notification says so.
func TestAutoOffInFallbackAgentAndAutoSwitch(t *testing.T) {
	c := newTestCLI(t, map[string]int{"personal": 100, "work": 10, "side": 30})
	setAuto(t, c, false, "work")
	e, cfg := c.env()
	from, _ := cfg.Find("personal")
	tried := map[string]bool{"personal": true}
	if p, _ := fallbackTarget(e, cfg, from, tried, []string{"-p", "hi"}, usage.Policy{}); p == nil || p.Name != "side" {
		t.Errorf("fallback took %+v, want side", p)
	}
	a := &agentRun{e: e, cfg: cfg, org: newOrgs(e, cfg, false), caller: from}
	profs, off := a.candidates()
	if len(profs) != 1 || profs[0].Name != "side" || !slices.Equal(off, []string{"work"}) {
		t.Errorf("agent candidates %v, left out %v", profs, off)
	}

	setAuto(t, c, false, "side")
	e, cfg = c.env()
	from, _ = cfg.Find("personal")
	if p, _ := fallbackTarget(e, cfg, from, tried, []string{"-p", "hi"}, usage.Policy{}); p != nil {
		t.Errorf("fallback took %s, which is left out", p.Name)
	}
	if profs, off := fallbackCandidates(e, cfg, newOrgs(e, cfg, false), from, tried, nil); len(profs) != 0 || !slices.Equal(off, []string{"work", "side"}) {
		t.Errorf("fallback candidates %v, left out %v", profs, off)
	}
	a = &agentRun{e: e, cfg: cfg, org: newOrgs(e, cfg, false), caller: from}
	if _, _, err := a.pick(); err == nil || !strings.Contains(err.Error(), "no account to run the agent as: work and side are left out of automatic choice") {
		t.Errorf("agent with every other account left out: %v", err)
	}
}

func TestAutoSwitchLeavesOutAutoOff(t *testing.T) {
	folder, _ := filepath.EvalSymlinks(t.TempDir())
	c := newTestCLI(t, map[string]int{"personal": 100, "work": 40, "side": 10})
	logInTrusting(t, c.p.ProfileDir("personal"), "u1", "p1", "claude_max", folder)
	logInTrusting(t, c.p.ProfileDir("work"), "u2", "w1", "claude_max", folder)
	logInTrusting(t, c.p.ProfileDir("side"), "u3", "s1", "claude_pro", folder)
	setAuto(t, c, false, "side")
	e, cfg := c.env()
	from, _ := cfg.Find("personal")
	tg, err := autoTarget(context.Background(), e, cfg, from, folder, "", usage.Policy{})
	if err != nil || tg.to == nil || tg.to.Name != "work" || len(tg.off) != 0 {
		t.Fatalf("%v %+v", err, tg)
	}
	// A session of an account with auto off still moves away at its limit.
	from, _ = cfg.Find("side")
	if tg, err := autoTarget(context.Background(), e, cfg, from, folder, "", usage.Policy{}); err != nil || tg.to == nil || tg.to.Name != "work" {
		t.Fatalf("away from side: %v %+v", err, tg)
	}

	setAuto(t, c, false, "work")
	e, cfg = c.env()
	from, _ = cfg.Find("personal")
	tg, err = autoTarget(context.Background(), e, cfg, from, folder, "", usage.Policy{})
	if err != nil || tg.to != nil || !slices.Equal(tg.off, []string{"work", "side"}) {
		t.Fatalf("every candidate left out: %v %+v", err, tg)
	}
	now := time.Now()
	note := tg.note("personal reached its 5-hour limit", "personal", nil, now.Add(time.Hour), now)
	if want := "personal reached its 5-hour limit. work and side are left out of automatic choice (auto = false), so auto_switch did not move the conversation there; /ccam:switch work moves it."; note != want {
		t.Errorf("note %q", note)
	}
}

// An account's max_usage is its own line, auto_max_weekly the week's, and
// --max-usage wins over an account's own; ccam usage then says why instead
// of "Most headroom".
func TestChoiceLinesFromConfig(t *testing.T) {
	c := newTestCLI(t, map[string]int{"personal": 60, "work": 20, "side": 30})
	c.ok("config", "set", "work.max_usage", "15")
	if got := strings.TrimSpace(c.ok("pick")); got != "side" {
		t.Errorf("picked %s though work is over its max_usage, want side", got)
	}
	out, _, _ := c.run("", "usage")
	if !strings.Contains(out, "→ next --auto picks side: 30% of its 5 hours used, the least; work is at or over the usage set for it\n") {
		t.Errorf("usage:\n%s", out)
	}
	c2 := newTestCLI(t, map[string]int{"personal": 60, "work": 20, "side": 30})
	c2.ok("config", "set", "work.max_usage", "15")
	if got := strings.TrimSpace(c2.ok("pick", "--max-usage", "50")); got != "work" {
		t.Errorf("picked %s with --max-usage 50, want work", got)
	}
	// The test accounts' weeks are at 10%.
	c3 := newTestCLI(t, map[string]int{"personal": 60, "work": 20, "side": 30})
	c3.ok("config", "set", "auto_max_weekly", "5")
	c3.ok("config", "set", "auto_max_usage", "25")
	var res pickResult
	if err := json.Unmarshal([]byte(c3.ok("pick", "--json")), &res); err != nil || res.Name != "work" || !strings.HasPrefix(res.Reason, "every account is at or over the usage set for it") {
		t.Errorf("%v %+v", err, res)
	}
	_, cfg := c3.env()
	p, err := choiceFlags{}.policy(cfg, nil)
	if err != nil || p.MaxUsage != 25 || p.MaxWeekly != 5 || p.Fixed {
		t.Errorf("%v %+v", err, p)
	}
	if p, _ := (choiceFlags{maxUsage: 70}).policy(cfg, nil); p.MaxUsage != 70 || !p.Fixed || p.MaxWeekly != 5 {
		t.Errorf("--max-usage: %+v", p)
	}
	// A value written by hand that cannot work is refused where it is used.
	raw, _ := os.ReadFile(c3.p.ConfigFile())
	os.WriteFile(c3.p.ConfigFile(), []byte(strings.Replace(string(raw), "auto_max_weekly = 5.0", "auto_max_weekly = 150.0", 1)), 0o600)
	if _, errOut, code := c3.run("", "pick"); code == 0 || !strings.Contains(errOut, "auto_max_weekly must be between 1 and 100") {
		t.Errorf("auto_max_weekly = 150: %d %q", code, errOut)
	}
}
