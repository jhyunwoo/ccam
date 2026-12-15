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
		if got := keepComments([]byte(old), out, nil); string(got) != string(out) {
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
	if got := string(keepComments([]byte(old), []byte(out), nil)); got != old {
		t.Errorf("got\n%s", got)
	}
}

// keepComments never panics, and what it returns reads as out does, with
// renames or without.
func FuzzKeepComments(f *testing.F) {
	f.Add([]byte(commented), []byte("default = 'work'\n\n[[profile]]\nname = 'work'\nslot = 1\n"))
	f.Add([]byte("# only\n"), []byte("relay = true\n"))
	f.Add([]byte("a = 1\n# below\n\n# tail\n"), []byte("a = 1\nb = 2\n"))
	f.Fuzz(func(t *testing.T, old, out []byte) {
		var want map[string]any
		if toml.Unmarshal(out, &want) != nil {
			return
		}
		for _, renamed := range []map[entry]string{nil, {{"profile", "work"}: "old", {"profile", "old"}: "work", {"group", "default"}: "main"}} {
			var got map[string]any
			if err := toml.Unmarshal(keepComments(old, out, renamed), &got); err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("%v: %v against %v", err, got, want)
			}
		}
	})
}

// saveAndRead saves c to path and returns the file.
func saveAndRead(t *testing.T, c *Config, path string) string {
	t.Helper()
	if err := c.Save(path); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// loadFile writes file to a config.toml of its own and loads it.
func loadFile(t *testing.T, file string) (*Config, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(file), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil || len(c.Unknown()) != 0 {
		t.Fatalf("%v %q", err, c.Unknown())
	}
	return c, path
}

// matchAll reports each pattern of wants that s does not match.
func matchAll(t *testing.T, s string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !regexp.MustCompile(want).MatchString(s) {
			t.Errorf("no %s in\n%s", want, s)
		}
	}
}

// A renamed account keeps its comments: above it, after a value, the
// commented-out line below a key, and those of its tables.
func TestSaveKeepsCommentsOfARenamedAccount(t *testing.T) {
	file := strings.Replace(commented, "email = \"w@example.com\"\n",
		"email = \"w@example.com\"\n# priority = 1\n\n# its endpoint\n[profile.api]\nkey_from = \"env:KEY\" # from the shell\n", 1)
	c, path := loadFile(t, file)
	c.RenameProfile("work", "job")
	s := saveAndRead(t, c, path)
	matchAll(t, s,
		`# the account a bare ccam opens\ndefault = ['"]job['"]\n`,
		`members = \[['"]job['"], ['"]old['"]\]\n`,
		`# the job account\n\[\[profile\]\]\nname = ['"]job['"]\n`,
		`slot = 1 # first\n`,
		`email = ['"]w@example\.com['"]\n# priority = 1\n`,
		`# its endpoint\n\[profile\.api\]\nkey_from = ['"]env:KEY['"] # from the shell\n`,
		`# an old one\n\[\[profile\]\]\nname = ['"]old['"]\n`,
	)
	again, err := Load(path)
	if err != nil || len(again.Unknown()) != 0 || len(again.Profiles) != 2 || again.Profiles[0].Name != "job" || again.Default != "job" {
		t.Fatalf("%v %q %+v", err, again.Unknown(), again)
	}
}

// A renamed group keeps its comments.
func TestSaveKeepsCommentsOfARenamedGroup(t *testing.T) {
	file := strings.Replace(commented, "[[group]]\n", "# what they share\n[[group]]\n", 1)
	file = strings.Replace(file, `"history"]`+"\n", `"history"] # all five`+"\n", 1)
	c, path := loadFile(t, file)
	if err := c.RenameGroup("default", "main"); err != nil {
		t.Fatal(err)
	}
	s := saveAndRead(t, c, path)
	matchAll(t, s,
		`# what they share\n\[\[group\]\]\nname = ['"]main['"]\n`,
		`items = \[[^\n]*\] # all five\n`,
		`# the job account\n\[\[profile\]\]\nname = ['"]work['"]\n`,
	)
	again, err := Load(path)
	if err != nil || len(again.Unknown()) != 0 || len(again.Groups) != 1 || again.Groups[0].Name != "main" {
		t.Fatalf("%v %q %+v", err, again.Unknown(), again)
	}
}

// Renames compose: the comments of the file's account go to the name it
// has at the save, wherever it went on the way.
func TestRenamesCompose(t *testing.T) {
	const file = "# a's\n[[profile]]\nname = 'a'\nslot = 1 # a's slot\n\n# b's\n[[profile]]\nname = 'b'\nslot = 2 # b's slot\n"
	for _, tc := range []struct {
		name    string
		renames [][2]string
		want    string
	}{
		{"a to x to c", [][2]string{{"a", "x"}, {"x", "c"}},
			"# a's\n[[profile]]\nname = 'c'\nslot = 1 # a's slot\n\n# b's\n[[profile]]\nname = 'b'\nslot = 2 # b's slot\n"},
		{"a and b swap through t", [][2]string{{"a", "t"}, {"b", "a"}, {"t", "b"}},
			"# a's\n[[profile]]\nname = 'b'\nslot = 1 # a's slot\n\n# b's\n[[profile]]\nname = 'a'\nslot = 2 # b's slot\n"},
		{"a to x and back", [][2]string{{"a", "x"}, {"x", "a"}}, file},
		{"a to x, b to a", [][2]string{{"a", "x"}, {"b", "a"}},
			"# a's\n[[profile]]\nname = 'x'\nslot = 1 # a's slot\n\n# b's\n[[profile]]\nname = 'a'\nslot = 2 # b's slot\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, path := loadFile(t, file)
			for _, r := range tc.renames {
				c.RenameProfile(r[0], r[1])
			}
			if got := strings.ReplaceAll(saveAndRead(t, c, path), `"`, "'"); got != tc.want {
				t.Errorf("got\n%s\nwant\n%s", got, tc.want)
			}
		})
	}
}

// A clone has the renames of its original, and renames of its own that the
// original does not have.
func TestCloneCopiesRenames(t *testing.T) {
	c, path := loadFile(t, commented)
	c.RenameProfile("old", "aged")
	c.Clone().RenameProfile("work", "job")
	matchAll(t, saveAndRead(t, c, path),
		`# the job account\n\[\[profile\]\]\nname = ['"]work['"]\n`,
		`# an old one\n\[\[profile\]\]\nname = ['"]aged['"]\n`)

	c, path = loadFile(t, commented)
	c.RenameProfile("work", "job")
	matchAll(t, saveAndRead(t, c.Clone(), path), `# the job account\n\[\[profile\]\]\nname = ['"]job['"]\n`)
}

// A save leaves the file with the new names, so the renames start again
// from there: a second save changes nothing, and a rename back after it
// takes the comments back.
func TestSaveClearsRenames(t *testing.T) {
	c, path := loadFile(t, commented)
	c.RenameProfile("work", "job")
	first := saveAndRead(t, c, path)
	if again := saveAndRead(t, c, path); again != first {
		t.Errorf("the second save changed the file:\n%s\nto\n%s", first, again)
	}
	c.RenameProfile("job", "work")
	matchAll(t, saveAndRead(t, c, path), `# the job account\n\[\[profile\]\]\nname = ['"]work['"]\n`, `slot = 1 # first\n`)
}
