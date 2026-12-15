package config

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const commented = `# my ccam setup

# the account a bare ccam opens
default = "work"
relay = true # keeps /ccam:switch working

[[group]]
name = "default"
items = ["mcp", "settings", "memory", "extensions", "history"]
members = ["work", "old"]

# the job account
[[profile]]
name = "work"
slot = 1 # first
email = "w@example.com"

# an old one
[[profile]]
name = "old"
slot = 2

# folders below
`

// A save keeps the comments of config.toml: above a setting, a table or an
// account, after a value, and at the top and the end of the file. The
// comments of an account that is gone go with it.
func TestSaveKeepsComments(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(commented), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil || len(c.Unknown()) != 0 {
		t.Fatalf("%v %q", err, c.Unknown())
	}
	c.Remove("old")
	c.AutoStrategy = "balance"
	if err := c.Save(path); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	s := string(raw)
	for _, want := range []string{
		`^# my ccam setup\n\n`,
		`# the account a bare ccam opens\ndefault = ['"]work['"]\n`,
		`relay = true # keeps /ccam:switch working\n`,
		`# the job account\n\[\[profile\]\]\nname = ['"]work['"]\n`,
		`slot = 1 # first\n`,
		`auto_strategy = ['"]balance['"]\n`,
		`\n# folders below\n$`,
	} {
		if !regexp.MustCompile(want).MatchString(s) {
			t.Errorf("no %s in\n%s", want, s)
		}
	}
	if strings.Contains(s, "# an old one") || strings.Contains(s, "'old'") {
		t.Errorf("the removed account's comment stayed:\n%s", s)
	}
	again, err := Load(path)
	if err != nil || len(again.Unknown()) != 0 || again.AutoStrategy != "balance" || len(again.Profiles) != 1 {
		t.Fatalf("%v %q %+v", err, again.Unknown(), again)
	}
}

// A comment follows its account when the accounts move around.
func TestSaveKeepsCommentsOfMovedAccounts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(commented), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	c.Profiles[0], c.Profiles[1] = c.Profiles[1], c.Profiles[0]
	if err := c.Save(path); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	s := string(raw)
	if !regexp.MustCompile(`# an old one\n\[\[profile\]\]\nname = ['"]old['"]\n`).MatchString(s) ||
		!regexp.MustCompile(`# the job account\n\[\[profile\]\]\nname = ['"]work['"]\n`).MatchString(s) ||
		strings.Index(s, "# an old one") > strings.Index(s, "# the job account") {
		t.Errorf("comments did not follow their accounts:\n%s", s)
	}
}

// What keepComments cannot place exactly, it leaves out: the new content
// is written as it is.
func TestKeepCommentsFallsBack(t *testing.T) {
	out := []byte("default = 'work'\n")
	for _, old := range []string{"default = \n# broken\n", "", "default = 'x'\n"} {
		if got := keepComments([]byte(old), out); string(got) != string(out) {
			t.Errorf("%q: got %q", old, got)
		}
	}
}
