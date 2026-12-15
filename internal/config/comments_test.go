package config

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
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

// Comment lines right below a key, with a blank line after them, stay with
// that key: here a commented-out setting of the account above, which stays
// when the next account goes.
func TestSaveKeepsCommentsBelowAKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	file := `[[group]]
name = "default"
items = ["mcp", "settings", "memory", "extensions", "history"]
members = ["a", "b"]

[[profile]]
name = "a"
slot = 1
# email = "old@example.com"

[[profile]]
name = "b"
slot = 2
`
	if err := os.WriteFile(path, []byte(file), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	c.Remove("b")
	if err := c.Save(path); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if !regexp.MustCompile(`name = ['"]a['"]\nslot = 1\n# email = "old@example\.com"\n`).Match(raw) {
		t.Errorf("the commented-out line left its account:\n%s", raw)
	}
}

// A file of comments only keeps them at the top.
func TestSaveKeepsACommentedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("# default = \"work\"\n# relay = true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	c.Relay = true
	if err := c.Save(path); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if !strings.HasPrefix(string(raw), "# default = \"work\"\n# relay = true\n\n") || !strings.Contains(string(raw), "\nrelay = true\n") {
		t.Errorf("%s", raw)
	}
}

// Two folder rules for the same path keep a comment each.
func TestKeepCommentsOfTwins(t *testing.T) {
	old := "# one\n[[folder]]\npath = '/x'\naccount = 'a'\n\n# two\n[[folder]]\npath = '/x'\naccount = 'b'\n"
	out := "[[folder]]\npath = '/x'\naccount = 'a'\n\n[[folder]]\npath = '/x'\naccount = 'b'\n"
	if got := string(keepComments([]byte(old), []byte(out))); got != old {
		t.Errorf("got\n%s", got)
	}
}

// keepComments never panics, and what it returns reads as out does.
func FuzzKeepComments(f *testing.F) {
	f.Add([]byte(commented), []byte("default = 'work'\n\n[[profile]]\nname = 'work'\nslot = 1\n"))
	f.Add([]byte("# only\n"), []byte("relay = true\n"))
	f.Add([]byte("a = 1\n# below\n\n# tail\n"), []byte("a = 1\nb = 2\n"))
	f.Fuzz(func(t *testing.T, old, out []byte) {
		var want map[string]any
		if toml.Unmarshal(out, &want) != nil {
			return
		}
		var got map[string]any
		if err := toml.Unmarshal(keepComments(old, out), &got); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("%v: %v against %v", err, got, want)
		}
	})
}
