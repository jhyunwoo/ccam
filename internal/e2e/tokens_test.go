package e2e

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jhyunwoo/ccam/internal/handoff"
	"github.com/jhyunwoo/ccam/internal/transcript"
)

// ccam tokens counts what each account's conversations sent and received:
// by the account's folder, and in a shared history by the owner rows (the
// account a conversation started as). It shows no text of a prompt or reply
// and no path.
func TestTokens(t *testing.T) {
	h := newHarness(t)
	h.addAccounts()
	now := time.Now().UTC()
	at := func(ago time.Duration) string { return now.Add(-ago).Format(time.RFC3339) }
	project := filepath.Join(h.home, "code", "app")
	user := func(ago time.Duration) string {
		return fmt.Sprintf(`{"type":"user","timestamp":%q,"cwd":%q,"message":{"role":"user","content":"SECRET PROMPT"}}`, at(ago), project)
	}
	reply := func(ago time.Duration, id string, in, cached, out int) string {
		return fmt.Sprintf(`{"type":"assistant","timestamp":%q,"message":{"id":%q,"model":"claude-opus-5-5","content":[{"type":"text","text":"SECRET REPLY"}],"usage":{"input_tokens":%d,"cache_read_input_tokens":%d,"output_tokens":%d}}}`,
			at(ago), id, in, cached, out)
	}
	owner := func(account string) string {
		return fmt.Sprintf(`{"type":"session-owner","accountUuid":%q,"organizationUuid":"org-1","via":"login","sessionId":"x"}`, account)
	}
	conv := func(account, name string, lines ...string) string {
		t.Helper()
		path := filepath.Join(h.profileDir(account), "projects", "-code-app", name+".jsonl")
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	type report struct {
		Hours    float64
		Accounts []struct {
			Account                        string
			Sent, Received, Calls, Prompts int
			Cost                           float64 `json:"cost_usd"`
		}
		Prompts []struct {
			Accounts []string
			Project  string
			Models   []string
			Sent     int
		}
	}
	read := func(args ...string) report {
		t.Helper()
		var r report
		out := h.ok(append([]string{"ccam", "tokens", "--json"}, args...)...)
		if err := json.Unmarshal([]byte(out), &r); err != nil || strings.Contains(out, "SECRET") || strings.Contains(out, h.home) {
			t.Fatalf("%v: %s", err, out)
		}
		return r
	}

	// Each account's own folder. The second row repeats the response.
	conv("work", "s1", owner("u-work"), user(10*time.Minute), reply(9*time.Minute, "m1", 200, 1000, 20), reply(9*time.Minute, "m1", 200, 1000, 30),
		user(5*time.Minute), reply(4*time.Minute, "m2", 300, 0, 5))
	old := conv("personal", "s0", owner("u-personal"), user(31*time.Hour), reply(30*time.Hour, "m0", 50, 0, 5))
	if err := os.Chtimes(old, now.Add(-30*time.Hour), now.Add(-30*time.Hour)); err != nil {
		t.Fatal(err)
	}
	r := read()
	if r.Hours != 24 || len(r.Accounts) != 1 || r.Accounts[0].Account != "work" || r.Accounts[0].Sent != 1500 || r.Accounts[0].Received != 35 ||
		r.Accounts[0].Calls != 2 || r.Accounts[0].Prompts != 2 || len(r.Prompts) != 2 || r.Prompts[0].Project != "app" || r.Prompts[0].Sent != 1200 {
		t.Fatalf("%+v", r)
	}
	// 500 of input, 1000 read from the cache and 35 of output, of Opus 5.5.
	if want := (500*4 + 1000*0.20 + 35*20) / 1e6; math.Abs(r.Accounts[0].Cost-want) > 1e-9 {
		t.Fatalf("cost %v, want %v", r.Accounts[0].Cost, want)
	}
	if r := read("--hours", "48", "--limit", "1"); len(r.Accounts) != 2 || r.Accounts[0].Account != "personal" || len(r.Prompts) != 1 || r.Prompts[0].Sent != 300 {
		t.Fatalf("48 hours, the last prompt: %+v", r)
	}
	if r := read("-a", "2"); len(r.Accounts) != 1 || r.Accounts[0].Account != "work" {
		t.Fatalf("-a 2: %+v", r)
	}
	if r := read("-a", "personal"); len(r.Accounts) != 0 || len(r.Prompts) != 0 {
		t.Fatalf("-a personal: %+v", r)
	}
	out := h.ok("ccam", "tokens")
	for _, s := range []string{"last 24 hours", "ACCOUNT", "work", "1.5k", "67%", "COST", "<$0.01", "Cost at the Claude API's list prices", "PROJECT", "app", "opus-5-5", "1.2k"} {
		if !strings.Contains(out, s) {
			t.Errorf("the table lacks %q:\n%s", s, out)
		}
	}
	if strings.Contains(out, "SECRET") || strings.Contains(out, h.home) || strings.Contains(out, "?") {
		t.Fatalf("the table shows text, a path or an unknown account:\n%s", out)
	}
	if out := h.ok("ccam", "tokens", "--limit", "0"); strings.Contains(out, "PROJECT") || !strings.Contains(out, "work") {
		t.Fatalf("--limit 0:\n%s", out)
	}
	if out := h.ok("ccam", "tokens", "-a", "personal"); out != "No requests in the last 24 hours.\n" {
		t.Fatalf("nothing to show: %q", out)
	}
	for _, bad := range [][]string{{"--hours", "0"}, {"--limit", "-1"}, {"-a", "nobody"}, {"extra"}} {
		if r := h.run("", nil, append([]string{"ccam", "tokens"}, bad...)...); r.code == 0 {
			t.Errorf("%v was accepted: %+v", bad, r)
		}
	}

	// A shared history: the owner rows tell the accounts apart.
	h.ok("ccam", "group", "set", "default", "--add", "history", "--yes")
	for name, account := range map[string]string{"work": "u-work", "personal": "u-personal"} {
		id := fmt.Sprintf(`{"oauthAccount":{"accountUuid":%q,"emailAddress":"%s@example.com","organizationUuid":"org-1","organizationName":"Org","organizationType":"claude_team"}}`, account, name)
		if err := os.WriteFile(filepath.Join(h.profileDir(name), ".claude.json"), []byte(id), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// A conversation whose owner rows name both, and one that names no
	// owner.
	conv("personal", "s1", owner("u-work"), user(10*time.Minute), reply(9*time.Minute, "m1", 200, 1000, 30),
		user(5*time.Minute), reply(4*time.Minute, "m2", 300, 0, 5),
		owner("u-personal"), reply(3*time.Minute, "m3", 4000, 0, 5))
	conv("work", "s2", user(2*time.Minute), reply(1*time.Minute, "m4", 70, 0, 7))
	r = read()
	sent := map[string]int{}
	for _, a := range r.Accounts {
		sent[a.Account] = a.Sent
	}
	if len(sent) != 3 || sent["work"] != 1500 || sent["personal"] != 4000 || sent["?"] != 70 {
		t.Fatalf("shared history: %+v", r)
	}
	if p := r.Prompts[1]; strings.Join(p.Accounts, ">") != "work>personal" || p.Sent != 4300 {
		t.Fatalf("a prompt two accounts answered: %+v", r.Prompts)
	}
	if r := read("-a", "?"); len(r.Accounts) != 1 || r.Accounts[0].Sent != 70 {
		t.Fatalf("-a ?: %+v", r)
	}
	if out := h.ok("ccam", "tokens"); !strings.Contains(out, "work>personal") || !strings.Contains(out, "?: in a history several accounts share") {
		t.Fatalf("shared history table:\n%s", out)
	}
}

// A conversation that ccam next --continue carries on as another account
// under its session id keeps the owner rows of the account it started as:
// ccam notes the move, and ccam tokens counts by it. A conversation with
// ccam's continue prompt and no note counts for nobody from there on.
func TestTokensFollowAMovedConversation(t *testing.T) {
	h := newHarness(t)
	h.addAccounts()
	h.ok("ccam", "group", "set", "default", "--add", "history", "--yes")
	for name, account := range map[string]string{"work": "u-work", "personal": "u-personal"} {
		id := fmt.Sprintf(`{"oauthAccount":{"accountUuid":%q,"emailAddress":"%s@example.com","organizationUuid":"org-1","organizationName":"Org","organizationType":"claude_team"}}`, account, name)
		if err := os.WriteFile(filepath.Join(h.profileDir(name), ".claude.json"), []byte(id), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	project := filepath.Join(h.home, "app")
	os.MkdirAll(project, 0o700)
	real, _ := filepath.EvalSymlinks(project)
	at := func(d time.Duration) string { return time.Now().Add(d).UTC().Format(time.RFC3339Nano) }
	user := func(d time.Duration, text string) string {
		return fmt.Sprintf(`{"type":"user","timestamp":%q,"cwd":%q,"message":{"role":"user","content":%q}}`, at(d), real, text)
	}
	reply := func(d time.Duration, id string, in int) string {
		return fmt.Sprintf(`{"type":"assistant","timestamp":%q,"message":{"id":%q,"model":"claude-opus-5-5","content":[{"type":"text","text":"Done."}],"usage":{"input_tokens":%d,"output_tokens":1}}}`, at(d), id, in)
	}
	const started = `{"type":"session-owner","accountUuid":"u-personal","organizationUuid":"org-1","via":"login","sessionId":"x"}`
	add := func(name string, lines ...string) {
		t.Helper()
		path := filepath.Join(h.profileDir("personal"), "projects", transcript.Slug(real), name+".jsonl")
		os.MkdirAll(filepath.Dir(path), 0o700)
		f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		fmt.Fprintln(f, strings.Join(lines, "\n"))
	}
	sent := func() map[string]int {
		t.Helper()
		var r struct {
			Accounts []struct {
				Account string
				Sent    int
			}
		}
		if err := json.Unmarshal([]byte(h.ok("ccam", "tokens", "--json")), &r); err != nil {
			t.Fatal(err)
		}
		out := map[string]int{}
		for _, a := range r.Accounts {
			out[a.Account] = a.Sent
		}
		return out
	}
	// Moved before ccam noted moves: its continue prompt is all there is.
	add("s0", started, user(-20*time.Minute, "Fix the tests"), reply(-19*time.Minute, "m0", 10),
		started, user(-18*time.Minute, handoff.ContinuePrompt), reply(-17*time.Minute, "m1", 20))
	// personal ran s1 and work goes on with it.
	add("s1", started, user(-10*time.Minute, "Fix the build"), reply(-9*time.Minute, "m2", 100))
	usedAgo(t, h, map[string]int{"personal": 600, "work": 3000})
	ranIt(t, h, "personal", real, "s1")
	note := filepath.Join(h.home, "state", "moves", "s1")
	if r := h.runIn(project, "", nil, "ccam", "--dry-run", "next", "--continue"); r.code != 0 || fileExists(note) {
		t.Fatalf("a dry run notes nothing: %+v", r)
	}
	if r := h.runIn(project, "", nil, "ccam", "next", "--continue"); r.code != 0 || !strings.Contains(r.stderr, "→ personal → work") {
		t.Fatalf("%+v", r)
	}
	if dir, args := h.called(); dir != h.profileDir("work") || strings.Join(args, " ") != "--resume s1" {
		t.Fatalf("claude ran in %s with %v", dir, args)
	}
	if data, _ := os.ReadFile(note); !strings.HasSuffix(string(data), " work\n") || strings.Count(string(data), "\n") != 1 {
		t.Fatalf("the note: %q", data)
	}
	// Claude Code goes on writing the owner row of the account it started as.
	add("s1", started, user(2*time.Second, "And the docs"), started, reply(3*time.Second, "m3", 4000))
	if got := sent(); len(got) != 3 || got["personal"] != 110 || got["work"] != 4000 || got["?"] != 20 {
		t.Fatalf("after the move: %v", got)
	}
	// The note follows the account's new name, and is nobody's once the
	// account is removed.
	h.ok("ccam", "rename", "work", "job")
	if got := sent(); got["job"] != 4000 || got["work"] != 0 {
		t.Fatalf("after the rename: %v", got)
	}
	h.ok("ccam", "remove", "job", "--yes")
	if got := sent(); got["?"] != 4000 || got["job"] != 0 {
		t.Fatalf("after the removal: %v", got)
	}
}
