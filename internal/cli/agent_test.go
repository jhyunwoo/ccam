package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/launcher"
	"github.com/jhyunwoo/ccam/internal/paths"
	"github.com/jhyunwoo/ccam/internal/profile"
)

func TestSessionID(t *testing.T) {
	for id, want := range map[string]bool{
		"a2d835df-fff1-4910-ba33-4afd9ca51435": true,
		"caller_session":                       true,
		"":                                     false,
		"../x":                                 false,
		"a/b":                                  false,
		"a.b":                                  false,
		string(make([]byte, 65)):               false,
	} {
		if got := sessionID(id); got != want {
			t.Errorf("sessionID(%q) = %v", id, got)
		}
	}
	uuid := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	a, b := newSessionID(), newSessionID()
	if !uuid.MatchString(a) || a == b || !sessionID(a) {
		t.Fatalf("%s %s", a, b)
	}
}

func TestAgentResult(t *testing.T) {
	r, ok := agentResult([]byte("warming up\n{\"type\":\"result\",\"subtype\":\"success\",\"is_error\":false,\"result\":\"line 1\\nline 2\"}\n"))
	if !ok || r.Result != "line 1\nline 2" || r.IsError {
		t.Fatalf("%+v %v", r, ok)
	}
	r, ok = agentResult([]byte(`{"type":"result","subtype":"error_max_turns","is_error":true}`))
	if !ok || !r.IsError || r.Subtype != "error_max_turns" {
		t.Fatalf("%+v %v", r, ok)
	}
	if _, ok := agentResult([]byte("plain text\n{\"type\":\"system\"}\n")); ok {
		t.Fatal("no result object")
	}
}

// A run that ends with 0 but gives no result, or an error result, fails.
func TestAgentFinishFails(t *testing.T) {
	var out, errb bytes.Buffer
	a := &agentRun{e: &env{stdout: &out, stderr: &errb}}
	prof := &config.Profile{Name: "work"}
	err := a.finish(prof, "id", []string{"work"}, claudeResult{}, false, []byte("oops\n"), 0)
	var code launcher.ExitCode
	if !errors.As(err, &code) || code != 1 || out.String() != "oops\n" || !strings.Contains(errb.String(), "the agent stopped as work") {
		t.Fatalf("%v %q %q", err, out.String(), errb.String())
	}
	out.Reset()
	if err := a.finish(prof, "id", []string{"work"}, claudeResult{Type: "result", Result: "done"}, true, nil, 0); err != nil || out.String() != "done\n" {
		t.Fatalf("%v %q", err, out.String())
	}
	if err := a.finish(prof, "id", nil, claudeResult{Type: "result", IsError: true, Result: "no"}, true, nil, 0); !errors.As(err, &code) || code != 1 {
		t.Fatalf("error result: %v", err)
	}
}

// The follow-up a pane run suggests goes on in a pane too.
func TestAgentFinishPaneHint(t *testing.T) {
	prof := &config.Profile{Name: "work"}
	for _, tt := range []struct {
		pane, want string
	}{
		{"", "ccam: agent finished as work; follow up with: ccam agent --resume id \"…\"\n"},
		{"w1:p2", "ccam: agent finished as work; follow up with: ccam agent --pane --resume id \"…\"\n"},
	} {
		var out, errb bytes.Buffer
		a := &agentRun{e: &env{stdout: &out, stderr: &errb}, paneID: tt.pane}
		if err := a.finish(prof, "id", []string{"work"}, claudeResult{Type: "result", Result: "done"}, true, nil, 0); err != nil || errb.String() != tt.want {
			t.Errorf("pane %q: %v %q, want %q", tt.pane, err, errb.String(), tt.want)
		}
	}
}

func TestAgentTitle(t *testing.T) {
	long := strings.Repeat("é", 100)
	for task, want := range map[string]string{
		"fix the parser\nmore detail":    "fix the parser",
		"\n\n  Task 3:\tadd   tests  \n": "Task 3: add tests",
		"\x1b[31mred\x1b[0m title":       "[31mred[0m title",
		long:                             strings.Repeat("é", 80) + "…",
		"   \n\t\n":                      "",
	} {
		if got := agentTitle(task); got != want {
			t.Errorf("agentTitle(%q) = %q, want %q", task, got, want)
		}
	}
}

// A --pane agent may run as the account that called it; a background agent
// never does. Another folder of the caller's Claude account stays out either way.
func TestAgentCandidatesPaneIncludesCaller(t *testing.T) {
	t.Setenv("CCAM_HOME", t.TempDir())
	e := &env{paths: paths.FromEnv(), stdout: os.Stdout, stderr: os.Stderr}
	cfg := &config.Config{}
	for i, name := range []string{"main", "side", "twin"} {
		cfg.Profiles = append(cfg.Profiles, config.Profile{Name: name, Slot: i + 1})
		dir := profile.Dir(e.paths, &cfg.Profiles[i])
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		cred := `{"claudeAiOauth":{"accessToken":"t","expiresAt":4102444800000}}`
		if err := os.WriteFile(filepath.Join(dir, ".credentials.json"), []byte(cred), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// twin is another folder of main's Claude account; side is another account in the same pool.
	logIn(t, profile.Dir(e.paths, &cfg.Profiles[0]), "u1", "acme", "claude_team")
	logIn(t, profile.Dir(e.paths, &cfg.Profiles[1]), "u2", "acme", "claude_team")
	logIn(t, profile.Dir(e.paths, &cfg.Profiles[2]), "u1", "acme", "claude_team")

	names := func(pane bool) []string {
		a := &agentRun{e: e, cfg: cfg, org: newOrgs(e, cfg, false), caller: &cfg.Profiles[0], pane: pane}
		var out []string
		profs, _ := a.candidates()
		for _, p := range profs {
			out = append(out, p.Name)
		}
		return out
	}
	if got := names(false); !slices.Equal(got, []string{"side"}) {
		t.Fatalf("background agent: %v", got)
	}
	if got := names(true); !slices.Equal(got, []string{"main", "side"}) {
		t.Fatalf("pane agent: %v", got)
	}
}

// ccam agent --list shows the pane a record ran in, in the table and in the JSON.
func TestAgentListShowsPane(t *testing.T) {
	c := newTestCLI(t, nil)
	e, _ := c.env()
	id := "22222222-2222-4222-8222-222222222222"
	rec := agentRecord{Account: "work", Cwd: t.TempDir(), Transcript: "/x.jsonl", Title: "fix it", Pane: "w1:p4", State: agentDone, At: time.Now()}
	if err := saveAgentRecord(e, id, rec); err != nil {
		t.Fatal(err)
	}
	out, errOut, code := c.run("", "agent", "--list")
	if code != 0 || !strings.Contains(out, "pane w1:p4") {
		t.Fatalf("human list: %d %q %s", code, out, errOut)
	}
	out, errOut, code = c.run("", "agent", "--list", "--json")
	if code != 0 || !strings.Contains(out, `"pane": "w1:p4"`) {
		t.Fatalf("json list: %d %q %s", code, out, errOut)
	}
}

// saveCalled saves the record of an agent that session called and returns its id.
func saveCalled(t *testing.T, e *env, n int, session, title string) string {
	t.Helper()
	id := fmt.Sprintf("33333333-3333-4333-8333-%012d", n)
	rec := agentRecord{Account: "work", Cwd: "/repo", Transcript: "/x.jsonl", Title: title, CallerSession: session, State: agentDone, At: time.Now()}
	if err := saveAgentRecord(e, id, rec); err != nil {
		t.Fatal(err)
	}
	return id
}

func listedTitles(t *testing.T, e *env, session string) string {
	t.Helper()
	list, err := listAgentRecords(e, []string{session}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	var titles []string
	for _, ent := range list {
		titles = append(titles, ent.Title)
	}
	slices.Sort(titles)
	return strings.Join(titles, "|")
}

// The ccam-agents plugin lists one session's agents every few seconds, so a
// record of another session is read once, and again only when it changed.
func TestAgentListReadsOtherSessionsOnce(t *testing.T) {
	c := newTestCLI(t, nil)
	e, _ := c.env()
	saveCalled(t, e, 0, "s-mine", "mine")
	var other string
	for n := range agentCallersMin {
		other = saveCalled(t, e, n+1, "s-other", "other")
	}
	if got := listedTitles(t, e, "s-mine"); got != "mine" {
		t.Fatalf("first list: %q", got)
	}

	// Only a list that opens the record can see this: its time is unchanged.
	path := filepath.Join(agentDir(e), other+".json")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if err := os.WriteFile(path, bytes.ReplaceAll(data, []byte("s-other"), []byte("s-mine")), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	if got := listedTitles(t, e, "s-mine"); got != "mine" {
		t.Fatalf("an unchanged record of another session was read again: %q", got)
	}
}

// What the list remembers never hides a change: a record that went over to
// this session, one that ended, a new one, or a damaged callers file.
func TestAgentListSeesChangesAfterCallersFile(t *testing.T) {
	c := newTestCLI(t, nil)
	e, _ := c.env()
	saveCalled(t, e, 0, "s-mine", "mine")
	for n := range agentCallersMin {
		saveCalled(t, e, n+1, "s-other", "other")
	}
	listedTitles(t, e, "s-mine")
	if _, err := os.Stat(agentCallersPath(e)); err != nil {
		t.Fatalf("no callers file: %v", err)
	}

	saveCalled(t, e, 0, "s-mine", "mine, ended")
	saveCalled(t, e, 1, "s-mine", "resumed here")
	saveCalled(t, e, agentCallersMin+1, "s-mine", "new")
	const want = "mine, ended|new|resumed here"
	if got := listedTitles(t, e, "s-mine"); got != want {
		t.Fatalf("after changes: %q, want %q", got, want)
	}
	if err := os.WriteFile(agentCallersPath(e), []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := listedTitles(t, e, "s-mine"); got != want {
		t.Fatalf("with a damaged callers file: %q, want %q", got, want)
	}
}

// --dry-run changes nothing, the callers file included.
func TestAgentListDryRunWritesNoCallersFile(t *testing.T) {
	c := newTestCLI(t, nil)
	e, _ := c.env()
	for n := range agentCallersMin {
		saveCalled(t, e, n, "s-mine", "mine")
	}
	e.dryRun = true
	listedTitles(t, e, "s-mine")
	if _, err := os.Stat(agentCallersPath(e)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("--dry-run wrote the callers file: %v", err)
	}
}

func BenchmarkAgentListSession(b *testing.B) {
	b.Setenv("CCAM_HOME", b.TempDir())
	e := &env{paths: paths.FromEnv(), stdout: io.Discard, stderr: io.Discard}
	if err := os.MkdirAll(agentDir(e), 0o700); err != nil {
		b.Fatal(err)
	}
	for n := range 1300 {
		data, _ := json.MarshalIndent(agentRecord{
			Account: "work", Cwd: "/repo", Transcript: "/x.jsonl", Title: "task", CallerSession: fmt.Sprintf("s-%d", n%50), State: agentDone, At: time.Now(),
		}, "", "  ")
		if err := os.WriteFile(filepath.Join(agentDir(e), fmt.Sprintf("33333333-3333-4333-8333-%012d.json", n)), data, 0o600); err != nil {
			b.Fatal(err)
		}
	}
	b.ResetTimer()
	for b.Loop() {
		if list, err := listAgentRecords(e, []string{"s-1"}, time.Now()); err != nil || len(list) != 26 {
			b.Fatal(len(list), err)
		}
	}
}

// With no account to run as, a background agent says it looked at those other
// than the caller; a pane agent, which may run as the caller, does not.
func TestAgentNoneWithPane(t *testing.T) {
	t.Setenv("CCAM_HOME", t.TempDir())
	e := &env{paths: paths.FromEnv(), stdout: os.Stdout, stderr: os.Stderr}
	cfg := &config.Config{Profiles: []config.Profile{{Name: "main", Slot: 1}}}
	a := &agentRun{e: e, cfg: cfg, org: newOrgs(e, cfg, false), caller: &cfg.Profiles[0]}
	if got := a.none("no account"); got != "no account other than main" {
		t.Fatalf("background agent: %q", got)
	}
	a.pane = true
	if got := a.none("no account"); got != "no account" {
		t.Fatalf("pane agent: %q", got)
	}
}

// Every change of an agent's record leaves a mark for the session that called
// it, and for no other: the ccam-agents plugin runs ccam only then.
func TestAgentChangesMarkTheirCaller(t *testing.T) {
	c := newTestCLI(t, nil)
	e, _ := c.env()
	saveCalled(t, e, 0, "s-mine", "mine")
	mark := filepath.Join(agentMarksDir(e), "s-mine")
	first, err := os.ReadFile(mark)
	if err != nil {
		t.Fatal(err)
	}
	saveCalled(t, e, 1, "s-other", "other")
	if now, _ := os.ReadFile(mark); !bytes.Equal(now, first) {
		t.Fatal("another session's agent marked this one")
	}
	time.Sleep(20 * time.Millisecond) // Windows' clock is coarse
	saveCalled(t, e, 0, "s-mine", "mine, ended")
	if now, _ := os.ReadFile(mark); bytes.Equal(now, first) {
		t.Fatal("a changed record left no mark")
	}
	// Another session resumes the agent: it leaves the list of this one.
	before, _ := os.ReadFile(mark)
	time.Sleep(20 * time.Millisecond)
	saveCalled(t, e, 0, "s-other", "resumed there")
	if now, _ := os.ReadFile(mark); bytes.Equal(now, before) {
		t.Fatal("an agent another session took over left no mark")
	}
	saveCalled(t, e, 0, "s-mine", "mine again")
	// A record that no Claude Code session called has nobody to tell, and a
	// session id that is no file name marks nothing.
	saveCalled(t, e, 2, "", "by hand")
	saveCalled(t, e, 3, "../../s-evil", "evil")
	marks, err := os.ReadDir(agentMarksDir(e))
	if err != nil || len(marks) != 2 {
		t.Fatalf("%v %v", marks, err)
	}

	// The plugin asks where the marks are; without --marks the list is as
	// older plugins read it.
	out, errOut, code := c.run("", "agent", "--list", "--session", "s-mine", "--json", "--marks")
	var with agentListMarks
	if err := json.Unmarshal([]byte(out), &with); code != 0 || err != nil || with.Marks != agentMarksDir(e) || len(with.Agents) != 1 {
		t.Fatalf("%d %v %s %s", code, err, out, errOut)
	}
	out, _, _ = c.run("", "agent", "--list", "--session", "s-none", "--json", "--marks")
	if !strings.Contains(out, `"agents": []`) {
		t.Fatalf("no agents: %s", out)
	}
	out, _, _ = c.run("", "agent", "--list", "--session", "s-mine", "--json")
	var plain []agentListEntry
	if err := json.Unmarshal([]byte(out), &plain); err != nil || len(plain) != 1 {
		t.Fatalf("%v %s", err, out)
	}
}

// Records and marks older than agentKeep go with the first record a ccam
// saves; the marks' folder itself stays.
func TestAgentPrune(t *testing.T) {
	c := newTestCLI(t, nil)
	e, _ := c.env()
	id := saveCalled(t, e, 0, "s-old", "old")
	old := time.Now().Add(-agentKeep - time.Hour)
	record, mark := filepath.Join(agentDir(e), id+".json"), filepath.Join(agentMarksDir(e), "s-old")
	for _, path := range []string{record, mark, agentMarksDir(e)} {
		if err := os.Chtimes(path, old, old); err != nil {
			t.Fatal(err)
		}
	}
	e, _ = c.env() // the next ccam
	saveCalled(t, e, 1, "s-new", "new")
	if fileThere(record) || fileThere(mark) || !fileThere(filepath.Join(agentMarksDir(e), "s-new")) {
		t.Fatalf("record %v, mark %v", fileThere(record), fileThere(mark))
	}
}

// A list that could not read a record fails rather than leave the agent out,
// as the plugin takes a list for the whole; a lock that cannot be tried does
// not make a running agent a stopped one.
func TestAgentListWhenFilesFail(t *testing.T) {
	c := newTestCLI(t, nil)
	e, _ := c.env()
	id := "44444444-4444-4444-8444-444444444444"
	rec := agentRecord{Account: "work", Cwd: "/repo", Transcript: "/x.jsonl", Title: "run", CallerSession: "s-mine", State: agentRunning, At: time.Now()}
	if err := saveAgentRecord(e, id, rec); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(agentLockPath(e, id), 0o700); err != nil { // a folder opens as no lock
		t.Fatal(err)
	}
	if list, err := listAgentRecords(e, []string{"s-mine"}, time.Now()); err != nil || len(list) != 1 || list[0].State != agentRunning {
		t.Fatalf("%+v %v", list, err)
	}
	record := filepath.Join(agentDir(e), id+".json")
	if err := errors.Join(os.Remove(record), os.Mkdir(record, 0o700)); err != nil { // reads as an error
		t.Fatal(err)
	}
	if list, err := listAgentRecords(e, []string{"s-mine"}, time.Now()); err == nil {
		t.Fatalf("a list without the record: %+v", list)
	}

	// One nobody lets this user read is left out, as it always would be.
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		return
	}
	if err := errors.Join(os.Remove(record), os.WriteFile(record, nil, 0)); err != nil {
		t.Fatal(err)
	}
	if list, err := listAgentRecords(e, []string{"s-mine"}, time.Now()); err != nil || len(list) != 0 {
		t.Fatalf("%+v %v", list, err)
	}
}
