package cli

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/usage"
)

func TestMenuLines(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	w := func(p float64, d time.Duration) usage.Window {
		return usage.Window{Percent: p, ResetsAt: now.Add(d), Known: true}
	}
	cfg := &config.Config{Default: "work", Profiles: []config.Profile{
		{Name: "personal", Slot: 1}, {Name: "work", Slot: 2}, {Name: "key", Slot: 3, API: &config.API{KeyFrom: "env:K"}}, {Name: "new", Slot: 4}, {Name: "old", Slot: 5, SkipAuto: true},
	}}
	ids := map[string]*config.Identity{
		"personal": {Email: "me@example.com", OrgUUID: "p", OrgName: "me@example.com's Organization", OrgType: "claude_max"},
		"work":     {Email: "dev@example.com", OrgUUID: "w", OrgName: "Acme", OrgType: "claude_team"},
	}
	who := func(p *config.Profile) *config.Identity { return ids[p.Name] }
	reports := []usage.Report{
		{Name: "personal", Status: usage.StatusOK, At: now, Limits: &usage.Limits{FiveHour: w(8, 100*time.Minute), Weekly: w(70, 84*time.Hour),
			Scoped: []usage.Scoped{{Name: "Fable", Window: w(12, 84*time.Hour)}}}},
		{Name: "work", Status: usage.StatusOK, At: now, Limits: &usage.Limits{FiveHour: w(42.4, 3*time.Hour), Weekly: usage.Window{}}},
		{Name: "key", Status: usage.StatusAPI},
		{Name: "new", Status: usage.StatusLoggedOut},
		{Name: "old", Status: usage.StatusExpired, Err: "login expired → `ccam login old`"},
	}
	got := strings.Join(menuLines(cfg, reports, who, "/opt/homebrew/opt/ccam/bin/ccam", now), "\n")
	want := strings.Join([]string{
		"work 42%",
		"---",
		"personal  5h 8% · 7d 70%",
		"--Logged in as me@example.com",
		"--5-hour 8%, resets in 1h 40m",
		"--Weekly 70%, resets in 3d 12h, ahead of pace",
		"--Fable 12%, resets in 3d 12h",
		"-----",
		"--Open Claude Code | bash=/opt/homebrew/opt/ccam/bin/ccam param1=run param2=personal terminal=true",
		"--Make default | bash=/opt/homebrew/opt/ccam/bin/ccam param1=use param2=personal terminal=false refresh=true",
		"--Leave out of automatic choice | bash=/opt/homebrew/opt/ccam/bin/ccam param1=config param2=set param3=personal.auto param4=false terminal=false refresh=true",
		"work  5h 42% · 7d -  (default)",
		"--Logged in as dev@example.com, Acme",
		"--5-hour 42%, resets in 3h 0m",
		"--Weekly -",
		"-----",
		"--Open Claude Code | bash=/opt/homebrew/opt/ccam/bin/ccam param1=run param2=work terminal=true",
		"--Leave out of automatic choice | bash=/opt/homebrew/opt/ccam/bin/ccam param1=config param2=set param3=work.auto param4=false terminal=false refresh=true",
		"key  no limits (API)",
		"-----",
		"--Open Claude Code | bash=/opt/homebrew/opt/ccam/bin/ccam param1=run param2=key terminal=true",
		"--Make default | bash=/opt/homebrew/opt/ccam/bin/ccam param1=use param2=key terminal=false refresh=true",
		"--Leave out of automatic choice | bash=/opt/homebrew/opt/ccam/bin/ccam param1=config param2=set param3=key.auto param4=false terminal=false refresh=true",
		"new  not logged in",
		"-----",
		"--Open Claude Code | bash=/opt/homebrew/opt/ccam/bin/ccam param1=run param2=new terminal=true",
		"--Make default | bash=/opt/homebrew/opt/ccam/bin/ccam param1=use param2=new terminal=false refresh=true",
		"--Leave out of automatic choice | bash=/opt/homebrew/opt/ccam/bin/ccam param1=config param2=set param3=new.auto param4=false terminal=false refresh=true",
		"old  usage unknown  (off)",
		"--Lookup: login expired → `ccam login old`",
		"-----",
		"--Open Claude Code | bash=/opt/homebrew/opt/ccam/bin/ccam param1=run param2=old terminal=true",
		"--Make default | bash=/opt/homebrew/opt/ccam/bin/ccam param1=use param2=old terminal=false refresh=true",
		"--Use in automatic choice | bash=/opt/homebrew/opt/ccam/bin/ccam param1=config param2=set param3=old.auto param4=true terminal=false refresh=true",
		"---",
		"Refresh | refresh=true",
	}, "\n")
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	if lines := menuLines(&config.Config{}, nil, who, "/bin/ccam", now); strings.Join(lines, "\n") != "ccam\n---\nNo accounts yet: ccam add <name>\n---\nRefresh | refresh=true" {
		t.Fatalf("no accounts:\n%s", strings.Join(lines, "\n"))
	}
}

// SwiftBar ends a line at any Unicode line break, takes what follows the
// first "|" as parameters and counts leading "--" as a submenu: text that
// comes from an account's login, the usage endpoint or an error adds no
// line, no parameter and no action.
func TestMenuLinesTakeNothingFromAccountText(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	evil := "x\n---\nPwn | bash=/bin/sh param1=-c\u2028--y|bash=/tmp/a\u2029z\r| href=http://e\u0085.example terminal=false"
	cfg := &config.Config{Profiles: []config.Profile{{Name: "a", Slot: 1}}}
	who := func(*config.Profile) *config.Identity {
		return &config.Identity{Email: "--" + evil, OrgUUID: "o", OrgName: evil, OrgType: "claude_team"}
	}
	reports := []usage.Report{{Name: "a", Status: usage.StatusError, Err: evil, At: now,
		Limits: &usage.Limits{FiveHour: usage.Window{Percent: 5, Known: true}, Scoped: []usage.Scoped{{Name: evil, Window: usage.Window{Percent: 1, Known: true}}}}}}
	self := "/usr/local/bin/ccam"
	lines := menuLines(cfg, reports, who, self, now)
	if len(lines) != 13 {
		t.Fatalf("%d lines:\n%s", len(lines), strings.Join(lines, "\n"))
	}
	actions := 0
	for _, l := range lines {
		if strings.ContainsAny(l, "\n\r\u2028\u2029\u0085") {
			t.Errorf("a line break in %q", l)
		}
		text, params, has := strings.Cut(l, "|")
		if strings.Contains(params, "|") {
			t.Errorf("a second | in %q", l)
		}
		if has && params != " refresh=true" {
			actions++
			if !strings.HasPrefix(params, " bash="+self+" param1=") || strings.Contains(params, "href") || strings.Contains(params, "/bin/sh") || strings.Contains(params, "/tmp") {
				t.Errorf("parameters not ccam's own: %q", l)
			}
			if text != "--Open Claude Code " && text != "--Leave out of automatic choice " {
				t.Errorf("an action on %q", text)
			}
		}
		if strings.HasPrefix(l, "---") && l != "---" && l != "-----" {
			t.Errorf("account text at the start of %q", l)
		}
	}
	if actions != 2 {
		t.Errorf("%d actions:\n%s", actions, strings.Join(lines, "\n"))
	}
}

func TestSwiftBarPath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("macOS paths")
	}
	for path, want := range map[string]string{
		"/opt/homebrew/opt/ccam/bin/ccam":        "/opt/homebrew/opt/ccam/bin/ccam",
		"/Users/me/My Tools/ccam":                `"/Users/me/My Tools/ccam"`,
		"/Users/정현우/.local/bin/ccam":             "/Users/정현우/.local/bin/ccam",
		"/Users/me/it's/ccam":                    "",
		`/Users/me/a"b/ccam`:                     "",
		"/Users/me/$(touch x)/ccam":              "",
		"/Users/me/a|b/ccam":                     "",
		"/Users/me/a;b/ccam":                     "",
		"/Users/me/a\nb/ccam":                    "",
		"/Users/me/a\\b/ccam":                    "",
		"ccam":                                   "",
		"":                                       "",
		"/Users/me/go/bin/ccam_v1.2+3@x:y,z-0/c": "/Users/me/go/bin/ccam_v1.2+3@x:y,z-0/c",
	} {
		if got := swiftBarPath(path); got != want {
			t.Errorf("swiftBarPath(%q) = %q, want %q", path, got, want)
		}
	}
	// Without a path SwiftBar can run, the menu has no actions but Refresh.
	cfg := &config.Config{Profiles: []config.Profile{{Name: "a", Slot: 1}}}
	lines := menuLines(cfg, []usage.Report{{Name: "a", Status: usage.StatusLoggedOut}}, func(*config.Profile) *config.Identity { return nil }, "/x/it's/ccam", time.Now())
	if got := strings.Join(lines, "\n"); got != "a\n---\na  not logged in  (default)\n---\nRefresh | refresh=true" {
		t.Fatalf("%s", got)
	}
}

func TestMenubarInstall(t *testing.T) {
	if runtime.GOOS != "darwin" {
		c := newTestCLI(t, nil)
		for _, args := range [][]string{{"menubar"}, {"menubar", "install"}, {"menubar", "uninstall"}} {
			if _, errOut, code := c.run("", args...); code == 0 || !strings.Contains(errOut, "macOS only") {
				t.Errorf("%v: %d %s", args, code, errOut)
			}
		}
		return
	}
	c := newTestCLI(t, map[string]int{"personal": 37})
	folder := ""
	orig := swiftBarFolder
	swiftBarFolder = func() (string, error) {
		if folder == "" {
			return "", os.ErrNotExist // as `defaults read` fails without SwiftBar
		}
		return folder, nil
	}
	t.Cleanup(func() { swiftBarFolder = orig })

	// Without SwiftBar: how to get it, and nothing to remove.
	_, errOut, code := c.run("", "menubar", "install")
	if code == 0 || !strings.Contains(errOut, "brew install swiftbar") {
		t.Fatalf("%d %s", code, errOut)
	}
	if out, errOut, code := c.run("", "menubar", "uninstall"); code != 0 || !strings.Contains(out, "Nothing to remove") {
		t.Fatalf("%d %s%s", code, out, errOut)
	}
	folder = filepath.Join(c.p.Home, "gone") // a folder SwiftBar remembers but that is not there
	if _, errOut, code := c.run("", "menubar", "install"); code == 0 || !strings.Contains(errOut, "brew install swiftbar") {
		t.Fatalf("%d %s", code, errOut)
	}

	// SwiftBar keeps the folder as it was typed, ~ and all.
	dir := filepath.Join(c.p.Home, "Swift Bar", "Plugins")
	os.MkdirAll(dir, 0o700)
	folder = "~/Swift Bar/Plugins"
	script := filepath.Join(dir, "ccam.5m.sh")
	out, errOut, code := c.run("", "menubar", "install")
	if code != 0 || !strings.Contains(out, "✓ "+script) {
		t.Fatalf("%d %s%s", code, out, errOut)
	}
	self, err := ccamPath()
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(script)
	info, _ := os.Stat(script)
	if !strings.HasPrefix(string(data), "#!/bin/sh\n") || !strings.Contains(string(data), "\nexec "+self+" menubar\n") || !filepath.IsAbs(self) || info.Mode().Perm() != 0o755 {
		t.Fatalf("%v\n%s", info.Mode(), data)
	}
	if _, errOut, code := c.run("", "menubar", "install"); code != 0 {
		t.Fatalf("installing again: %d %s", code, errOut)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Fatalf("%v", entries)
	}

	// `ccam uninstall` takes the script that runs this ccam, not another's.
	ce := &env{paths: c.p}
	if got := menubarOf(ce, self); got != script {
		t.Fatalf("menubarOf: %q, want %q", got, script)
	}
	if got := menubarOf(ce, "/opt/other/ccam"); got != "" {
		t.Fatalf("menubarOf another ccam: %q", got)
	}

	// The menu itself, from the lookups the usage command makes.
	out, errOut, code = c.run("", "menubar")
	if code != 0 || !strings.HasPrefix(out, "personal 37%\n---\npersonal  5h 37% · 7d 10%  (default)\n") || !strings.Contains(out, "\nwork  not logged in\n") || !strings.HasSuffix(out, "\n---\nRefresh | refresh=true\n") {
		t.Fatalf("%d %s\n%s", code, errOut, out)
	}

	// uninstall removes the script ccam wrote, and no other.
	other := filepath.Join(dir, "weather.1h.sh")
	os.WriteFile(other, []byte("#!/bin/sh\necho sun\n"), 0o755)
	if out, errOut, code := c.run("", "menubar", "uninstall"); code != 0 || !strings.Contains(out, "✓ Removed "+script) {
		t.Fatalf("%d %s%s", code, out, errOut)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 || entries[0].Name() != "weather.1h.sh" {
		t.Fatalf("%v", entries)
	}
	if out, _, code := c.run("", "menubar", "uninstall"); code != 0 || !strings.Contains(out, "Nothing to remove") {
		t.Fatalf("%d %s", code, out)
	}
	mine := "#!/bin/sh\necho my own plugin of the same name\n"
	os.WriteFile(script, []byte(mine), 0o755)
	for _, sub := range []string{"install", "uninstall"} {
		_, errOut, code := c.run("", "menubar", sub)
		if data, _ := os.ReadFile(script); code == 0 || !strings.Contains(errOut, "is not a script ccam wrote") || string(data) != mine {
			t.Fatalf("%s over a file that is not ccam's: %d %s\n%s", sub, code, errOut, data)
		}
	}
}

func TestMenubarIsNoAccountName(t *testing.T) {
	if err := config.ValidateName("menubar"); err == nil {
		t.Fatal("an account could be named menubar")
	}
}
