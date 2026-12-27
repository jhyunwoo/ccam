package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jhyunwoo/ccam/internal/usage"
)

// login writes who account name is logged in as, as Claude Code does.
func (c *testCLI) login(name, email, org string) {
	c.t.Helper()
	data := fmt.Sprintf(`{"oauthAccount":{"accountUuid":"acct-%s","emailAddress":%q,"organizationUuid":%q,"organizationName":"Org","organizationType":"claude_max"}}`, name, email, org)
	if err := os.WriteFile(filepath.Join(c.p.ProfileDir(name), ".claude.json"), []byte(data), 0o600); err != nil {
		c.t.Fatal(err)
	}
}

// saved writes account name's saved lookup: 5-hour and weekly usage
// measured age ago, the week resetting in weekLeft.
func (c *testCLI) saved(name string, fiveHour, weekly float64, age, weekLeft time.Duration) {
	c.t.Helper()
	dir := filepath.Join(c.p.State, "usage")
	os.MkdirAll(dir, 0o700)
	now := time.Now().UTC()
	data := fmt.Sprintf(`{"at":%q,"limits":{"five_hour":{"percent":%g,"known":true,"resets_at":%q},"weekly":{"percent":%g,"known":true,"resets_at":%q}}}`,
		now.Add(-age).Format(time.RFC3339Nano), fiveHour, now.Add(2*time.Hour).Format(time.RFC3339), weekly, now.Add(weekLeft).Format(time.RFC3339))
	if err := os.WriteFile(filepath.Join(dir, name+".json"), []byte(data), 0o600); err != nil {
		c.t.Fatal(err)
	}
}

func TestUsageUsableFirst(t *testing.T) {
	c := newTestCLI(t, map[string]int{"personal": 100, "work": 8})
	week := 84 * time.Hour
	c.saved("personal", 100, 70, 10*time.Second, week)
	c.saved("work", 8, 10, 10*time.Second, week)
	c.login("work", "dev@example.com", "org-w")

	order := func(out string) string {
		var names []string
		for _, l := range strings.Split(out, "\n") {
			if f := strings.Fields(l); len(f) > 1 && strings.HasPrefix(l, " ") && !strings.HasPrefix(l, "   ") {
				names = append(names, f[1])
			}
		}
		return strings.Join(names, " ")
	}
	out, errOut, code := c.run("", "usage")
	if code != 0 || order(out) != "personal work side" {
		t.Fatalf("%d %s\n%s", code, errOut, out)
	}
	if !strings.Contains(out, "70%  resets in 3d 11h  ahead of pace") || strings.Count(out, "ahead of pace") != 1 {
		t.Fatalf("pace:\n%s", out)
	}
	out, errOut, code = c.run("", "usage", "--usable-first")
	if code != 0 || order(out) != "work personal side" {
		t.Fatalf("%d %s\n%s", code, errOut, out)
	}

	rows := func(args ...string) []usage.Report {
		t.Helper()
		out, errOut, code := c.run("", args...)
		var rs []usage.Report
		if err := json.Unmarshal([]byte(out), &rs); err != nil || code != 0 || len(rs) != 3 {
			t.Fatalf("%v %d %s\n%s", err, code, errOut, out)
		}
		return rs
	}
	rs := rows("usage", "--json")
	personal, work, side := rs[0], rs[1], rs[2]
	if personal.Name != "personal" || work.Name != "work" || side.Name != "side" {
		t.Fatalf("order: %s %s %s", personal.Name, work.Name, side.Name)
	}
	if work.Email != "dev@example.com" || work.OrgUUID != "org-w" || personal.Email != "" {
		t.Errorf("who: %+v %+v", work, personal)
	}
	if work.AgeSeconds == nil || *work.AgeSeconds < 10 || *work.AgeSeconds > 40 || side.AgeSeconds != nil {
		t.Errorf("age: %v %v", work.AgeSeconds, side.AgeSeconds)
	}
	if !personal.UsableAt.Equal(personal.Limits.FiveHour.ResetsAt) || personal.UsableAt.IsZero() || !work.UsableAt.IsZero() || !side.UsableAt.IsZero() {
		t.Errorf("usable_at: %s %s %s", personal.UsableAt, work.UsableAt, side.UsableAt)
	}
	pace := personal.Limits.Weekly.Pace
	if pace == nil || !pace.Ahead || pace.ExpectedPercent != 50 || pace.RunsOutAt.IsZero() || personal.Limits.FiveHour.Pace != nil {
		t.Errorf("pace: %+v", pace)
	}
	if p := work.Limits.Weekly.Pace; p == nil || p.Ahead || !p.RunsOutAt.IsZero() {
		t.Errorf("pace of an account under even use: %+v", p)
	}
	if rs := rows("usage", "--json", "--usable-first"); rs[0].Name != "work" || rs[1].Name != "personal" || rs[2].Name != "side" {
		t.Errorf("--usable-first: %s %s %s", rs[0].Name, rs[1].Name, rs[2].Name)
	}
}

// One computer prints `ccam usage --json`, another takes it: for the
// account logged in with the same email and organization, when it is newer.
func TestUsageImport(t *testing.T) {
	c := newTestCLI(t, map[string]int{"personal": 10, "work": 20, "side": 30})
	c.login("personal", "Me@Example.com", "org-p")
	c.login("work", "dev@example.com", "org-w")
	c.login("side", "dev@example.com", "org-s") // the same email in another organization
	c.saved("personal", 10, 10, 30*time.Minute, 84*time.Hour)
	c.saved("work", 20, 10, 5*time.Second, 84*time.Hour)
	state := filepath.Join(c.p.State, "usage")
	now := time.Now().UTC()
	row := func(email, org string, age, fiveHour float64) string {
		return fmt.Sprintf(`{"name":"../../../../evil","slot":9,"status":"ok","source":"live","email":%q,"org_uuid":%q,"age_seconds":%g,
			"limits":{"five_hour":{"percent":%g,"resets_at":%q,"known":true},"weekly":{"percent":44,"resets_at":%q,"known":true}}}`,
			email, org, age, fiveHour, now.Add(3*time.Hour).Format(time.RFC3339), now.Add(80*time.Hour).Format(time.RFC3339))
	}
	doc := "[" + strings.Join([]string{
		row("me@example.com", "org-p", 600, 55),
		row("me@example.com", "org-p", 120, 66), // the same account in another folder there, newer
		row("dev@example.com", "org-w", 60, 77), // older than what is saved here
		row("dev@example.com", "org-x", 1, 88),  // nobody here
	}, ",") + "]"
	file := filepath.Join(t.TempDir(), "usage.json")
	os.WriteFile(file, []byte(doc), 0o600)

	out, errOut, code := c.run("", "usage", "import", file, "--hold", "10m")
	if code != 0 || !strings.Contains(out, "✓ personal: took the usage measured 2m ago; no lookups here for 10m") ||
		!strings.Contains(out, "· work: kept the usage saved here, which is as new; no lookups here for 10m") || strings.Contains(out, "side") || strings.Contains(out, "evil") {
		t.Fatalf("%d %s\n%s", code, errOut, out)
	}
	// Only files of the accounts here, in the usage state folder.
	var files []string
	filepath.WalkDir(c.p.State, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && filepath.Dir(path) != state {
			files = append(files, path)
		}
		return nil
	})
	if _, err := os.Stat(filepath.Join(state, "work.import.json")); len(files) != 0 || !os.IsNotExist(err) {
		t.Fatalf("files outside the usage folder %v, or usage older than the saved one was kept (%v)", files, err)
	}
	for _, name := range []string{"personal.import.json", "personal.hold", "work.hold"} {
		if _, err := os.Stat(filepath.Join(state, name)); err != nil {
			t.Errorf("%v", err)
		}
	}
	entries, _ := os.ReadDir(state)
	for _, e := range entries {
		if n := e.Name(); !strings.HasPrefix(n, "personal.") && !strings.HasPrefix(n, "work.") {
			t.Errorf("a file of no account here: %s", n)
		}
	}

	// While held, usage shows what came, without a lookup (the fake endpoint
	// would say 10%).
	var rs []usage.Report
	out, _, _ = c.run("", "usage", "--json", "--no-cache")
	if err := json.Unmarshal([]byte(out), &rs); err != nil || rs[0].Limits.FiveHour.Percent != 66 || rs[0].Source != "import" || rs[0].Held.IsZero() ||
		rs[1].Limits.FiveHour.Percent != 20 || rs[1].Held.IsZero() || rs[2].Limits.FiveHour.Percent != 30 || !rs[2].Held.IsZero() {
		t.Fatalf("%v\n%s", err, out)
	}
	if rs[0].AgeSeconds == nil || *rs[0].AgeSeconds < 120 || *rs[0].AgeSeconds > 150 {
		t.Errorf("the age goes on from the other computer's: %v", rs[0].AgeSeconds)
	}
	out, _, _ = c.run("", "usage", "-v")
	if !strings.Contains(out, "source: measured on another computer (ccam usage import)") || strings.Count(out, "(ccam usage import --hold)") != 2 {
		t.Errorf("%s", out)
	}

	// From standard input, and --hold 0 ends the holds; without --hold they stay.
	out, errOut, code = c.run(doc, "usage", "import", "-")
	if code != 0 || strings.Contains(out, "hold") || strings.Contains(out, "lookups") {
		t.Fatalf("%d %s\n%s", code, errOut, out)
	}
	if _, err := os.Stat(filepath.Join(state, "work.hold")); err != nil {
		t.Fatalf("an import without --hold ended the hold: %v", err)
	}
	out, errOut, code = c.run(doc, "usage", "import", "-", "--hold", "0")
	if code != 0 || strings.Count(out, "; hold ended") != 2 {
		t.Fatalf("%d %s\n%s", code, errOut, out)
	}
	for _, name := range []string{"personal.hold", "work.hold"} {
		if _, err := os.Stat(filepath.Join(state, name)); !os.IsNotExist(err) {
			t.Errorf("%s: %v", name, err)
		}
	}
	// Also with no row for the account.
	if err := usage.SetHold(state, "side", time.Now().Add(5*time.Minute), time.Now()); err != nil {
		t.Fatal(err)
	}
	if out, errOut, code = c.run("[]", "usage", "import", "-", "--hold", "0"); code != 0 || !strings.Contains(out, "side: hold ended") {
		t.Fatalf("%d %s\n%s", code, errOut, out)
	}
	out, _, _ = c.run("", "usage", "--json", "--no-cache")
	if err := json.Unmarshal([]byte(out), &rs); err != nil || rs[0].Limits.FiveHour.Percent != 10 || rs[0].Source != "live" {
		t.Fatalf("after the hold a lookup shows again: %v\n%s", err, out)
	}
}

func TestUsageImportRefuses(t *testing.T) {
	c := newTestCLI(t, map[string]int{"personal": 10})
	c.login("personal", "me@example.com", "org-p")
	state := filepath.Join(c.p.State, "usage")
	good := `{"name":"a","status":"ok","email":"me@example.com","org_uuid":"org-p","age_seconds":1,"limits":{"five_hour":{"percent":5,"known":true},"weekly":{"percent":5,"known":true}}}`
	bad := strings.Replace(good, `"percent":5`, `"percent":-5`, 1)
	for name, tc := range map[string]struct {
		stdin string
		args  []string
		want  string
	}{
		"a bad row after a good one": {"[" + good + "," + bad + "]", []string{"-"}, "row 2: 5-hour: a percentage below 0"},
		"not usage --json":           {`{"schemaVersion":1}`, []string{"-"}, "not the output of `ccam usage --json`"},
		"too much input":             {"[" + strings.Repeat(" ", usage.MaxImport) + "]", []string{"-"}, "too large"},
		"a hold over an hour":        {"[" + good + "]", []string{"-", "--hold", "2h"}, "--hold must be between 0 and 1h 0m"},
		"a negative hold":            {"[" + good + "]", []string{"-", "--hold=-1m"}, "--hold must be between"},
		"a hold without a unit":      {"[" + good + "]", []string{"-", "--hold", "600"}, "invalid argument"},
		"no file":                    {"", []string{filepath.Join(t.TempDir(), "none.json")}, "none.json"},
		"a folder":                   {"", []string{t.TempDir()}, "not a regular file"},
		"no argument":                {"", nil, "accepts 1 arg"},
		"a dry run":                  {"[" + good + "]", []string{"-", "--dry-run"}, "--dry-run is not supported"},
	} {
		_, errOut, code := c.run(tc.stdin, append([]string{"usage", "import"}, tc.args...)...)
		if code == 0 || !strings.Contains(errOut, tc.want) {
			t.Errorf("%s: exit %d: %s", name, code, errOut)
		}
		if entries, _ := os.ReadDir(state); len(entries) != 0 {
			t.Fatalf("%s: something was saved: %v", name, entries)
		}
	}
	// Nobody here: said, and nothing saved.
	out, errOut, code := c.run("["+strings.Replace(good, "org-p", "org-q", 1)+"]", "usage", "import", "-", "--hold", "5m")
	if entries, _ := os.ReadDir(state); code != 0 || !strings.Contains(out, "No account here is logged in with the email and organization") || len(entries) != 0 {
		t.Fatalf("%d %s%s %v", code, out, errOut, entries)
	}
}
