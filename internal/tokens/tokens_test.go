package tokens

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jhyunwoo/ccam/internal/handoff"
)

var base = time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)

func ts(sec int) string { return base.Add(time.Duration(sec) * time.Second).Format(time.RFC3339) }

func user(sec int, cwd string) string {
	return fmt.Sprintf(`{"type":"user","timestamp":%q,"cwd":%q,"message":{"role":"user","content":"SECRET PROMPT"}}`, ts(sec), cwd)
}

func toolResult(sec int) string {
	return fmt.Sprintf(`{"type":"user","timestamp":%q,"message":{"role":"user","content":[{"type":"tool_result","content":"SECRET OUTPUT"}]}}`, ts(sec))
}

// reply is a response: in input, cr cache read, cw cache write, out output.
func reply(sec int, id, model string, in, cr, cw, out int) string {
	return fmt.Sprintf(`{"type":"assistant","timestamp":%q,"message":{"id":%q,"model":%q,"content":[{"type":"text","text":"SECRET REPLY"}],"usage":{"input_tokens":%d,"cache_read_input_tokens":%d,"cache_creation_input_tokens":%d,"output_tokens":%d}}}`,
		ts(sec), id, model, in, cr, cw, out)
}

func owner(account, org string) string {
	return fmt.Sprintf(`{"type":"session-owner","accountUuid":%q,"organizationUuid":%q,"via":"login","sessionId":"x"}`, account, org)
}

// write saves a conversation, last written at base+sec.
func write(t *testing.T, path string, sec int, lines ...string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	mod := base.Add(time.Duration(sec) * time.Second)
	if err := os.Chtimes(path, mod, mod); err != nil {
		t.Fatal(err)
	}
}

func since(sec int) Options { return Options{Since: base.Add(time.Duration(sec) * time.Second)} }

// An account's own folder: every request there is its own. A response
// counts once however many rows repeat it, under the prompt before it.
func TestReadCountsRequestsPerPrompt(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "projects")
	home := filepath.Join(t.TempDir(), "home")
	write(t, filepath.Join(dir, "-p-app", "s1.jsonl"), 200,
		user(0, filepath.Join(home, "code", "app")),
		reply(1, "m1", "claude-opus-5-5", 10, 100, 20, 1), // two rows of one response:
		reply(2, "m1", "claude-opus-5-5", 10, 100, 20, 5), // the later one has more output
		toolResult(3),
		reply(4, "m2", "claude-haiku-5-5", 1, 2, 3, 4),
		user(100, home),
		reply(101, "m3", "claude-opus-5-5", 1000, 0, 0, 10),
	)
	// A subagent's requests go under the session's prompt of that time.
	write(t, filepath.Join(dir, "-p-app", "s1", "subagents", "agent-a1.jsonl"), 60,
		reply(50, "m4", "claude-haiku-5-5", 5, 5, 0, 5),
	)
	write(t, filepath.Join(dir, "-p-app", "s1", "subagents", "workflows", "w1", "agent-a2.jsonl"), 150,
		reply(150, "m5", "claude-haiku-5-5", 7, 0, 0, 7),
	)
	o := since(0)
	o.Home = home
	got := Read([]Folder{{Path: dir, Accounts: []Account{{Name: "work"}}}}, o)
	// The costs are the sums over the prompts' requests, m1 with the output
	// of its later row.
	first := (10*4+100*0.20+20*5+5*20)/1e6 + (1*0.10+2*0.01+3*0.125+4*0.50)/1e6 + (5*0.10+5*0.01+5*0.50)/1e6
	second := (1000*4+10*20)/1e6 + (7*0.10+7*0.50)/1e6
	costs := []*float64{&got.Totals[0].Cost, &got.Prompts[0].Cost, &got.Prompts[1].Cost}
	for i, want := range []float64{first + second, first, second} {
		if math.Abs(*costs[i]-want) > 1e-12 {
			t.Errorf("cost %d: %v, want %v", i, *costs[i], want)
		}
		*costs[i] = 0
	}
	want := Report{
		Totals: []Total{{Account: "work", Count: Count{Sent: 130 + 6 + 1000 + 10 + 7, Received: 5 + 4 + 10 + 5 + 7, CacheRead: 100 + 2 + 5, Calls: 5}, Prompts: 2}},
		Prompts: []Prompt{
			{At: base, Accounts: []string{"work"}, Project: "app", Models: []string{"claude-opus-5-5", "claude-haiku-5-5"},
				Count: Count{Sent: 130 + 6 + 10, Received: 5 + 4 + 5, CacheRead: 100 + 2 + 5, Calls: 3}},
			{At: base.Add(100 * time.Second), Accounts: []string{"work"}, Project: "~", Models: []string{"claude-opus-5-5", "claude-haiku-5-5"},
				Count: Count{Sent: 1000 + 7, Received: 10 + 7, Calls: 2}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
	// Nothing of what was said is in it, and no path.
	data, _ := json.Marshal(got)
	if s := string(data); strings.Contains(s, "SECRET") || strings.Contains(s, home) {
		t.Fatalf("the report holds text or a path: %s", s)
	}

	// Only requests in the window count; the prompt may be older.
	got = Read([]Folder{{Path: dir, Accounts: []Account{{Name: "work"}}}}, since(3))
	if len(got.Totals) != 1 || got.Totals[0].Calls != 4 || got.Totals[0].Prompts != 2 || got.Prompts[0].Calls != 2 || !got.Prompts[0].At.Equal(base) {
		t.Fatalf("window: %+v", got)
	}
	// A file not written to in the window is not read; a session's own is,
	// for the prompts of a subagent's file that was.
	write(t, filepath.Join(dir, "-p-app", "old.jsonl"), 10, user(0, "/p/app"), reply(120, "m9", "claude-opus-5-5", 1, 1, 1, 1))
	if err := os.Chtimes(filepath.Join(dir, "-p-app", "s1.jsonl"), base, base); err != nil {
		t.Fatal(err)
	}
	got = Read([]Folder{{Path: dir, Accounts: []Account{{Name: "work"}}}}, since(110))
	if len(got.Totals) != 1 || got.Totals[0].Calls != 1 || got.Totals[0].Sent != 7 || len(got.Prompts) != 1 || !got.Prompts[0].At.Equal(base.Add(100*time.Second)) {
		t.Fatalf("by file time: %+v", got)
	}
	if got := Read([]Folder{{Path: filepath.Join(dir, "none")}}, since(0)); len(got.Totals) != 0 || got.Totals == nil || got.Prompts == nil {
		t.Fatalf("no folder: %+v", got)
	}
}

// A conversation another account continued in a copy (resume --fork-session)
// repeats the first account's rows: they count once, for the original.
func TestReadCountsACopiedResponseOnce(t *testing.T) {
	root := t.TempDir()
	a, b := filepath.Join(root, "a", "projects"), filepath.Join(root, "b", "projects")
	write(t, filepath.Join(a, "-p", "s1.jsonl"), 20, user(0, "/p"), reply(1, "m1", "claude-x", 10, 0, 0, 1))
	write(t, filepath.Join(b, "-p", "s2.jsonl"), 40, user(0, "/p"), reply(1, "m1", "claude-x", 10, 0, 0, 1),
		user(30, "/p"), reply(31, "m2", "claude-x", 20, 0, 0, 2))
	folders := []Folder{{Path: b, Accounts: []Account{{Name: "b"}}}, {Path: a, Accounts: []Account{{Name: "a"}}}}
	got := Read(folders, since(0))
	want := []Total{{Account: "a", Count: Count{Sent: 10, Received: 1, Calls: 1, Unpriced: 1}, Prompts: 1}, {Account: "b", Count: Count{Sent: 20, Received: 2, Calls: 1, Unpriced: 1}, Prompts: 1}}
	if !reflect.DeepEqual(got.Totals, want) || len(got.Prompts) != 2 {
		t.Fatalf("%+v", got)
	}
	only := since(0)
	only.Only = "b"
	if got := Read(folders, only); len(got.Totals) != 1 || got.Totals[0].Account != "b" || len(got.Prompts) != 1 || got.Prompts[0].Sent != 20 {
		t.Fatalf("only b: %+v", got)
	}
}

// In a history several accounts share, the owner rows tell whose a request
// is; where they do not, it is unknown.
func TestReadSharedHistoryGoesByOwnerRows(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "projects")
	accounts := []Account{{Name: "work", ID: "acct-w", Org: "org-1"}, {Name: "home", ID: "acct-h", Org: "org-2"},
		{Name: "twin", ID: "acct-t", Org: "org-3"}, {Name: "twin2", ID: "acct-t", Org: "org-3"}, {Name: "token"}}
	// The requests after an owner row count for the account it names, and
	// a prompt that two accounts answered names both.
	write(t, filepath.Join(dir, "-p", "moved.jsonl"), 100,
		owner("acct-w", "org-1"), user(0, "/p"), reply(1, "m1", "claude-opus-5-5", 1, 0, 0, 1),
		owner("acct-w", "org-1"), reply(2, "m2", "claude-opus-5-5", 2, 0, 0, 1),
		owner("acct-h", "org-2"), reply(3, "m3", "claude-opus-5-5", 4, 0, 0, 1),
		user(10, "/p"), reply(11, "m4", "claude-opus-5-5", 8, 0, 0, 1))
	// No owner row before the request, an owner that is no account here, an
	// owner in another organization, and a login two folders hold.
	write(t, filepath.Join(dir, "-p", "none.jsonl"), 100, user(20, "/p"), reply(21, "m5", "claude-opus-5-5", 16, 0, 0, 1), owner("acct-w", "org-1"))
	write(t, filepath.Join(dir, "-p", "stranger.jsonl"), 100, owner("acct-x", "org-1"), user(30, "/p"), reply(31, "m6", "claude-opus-5-5", 32, 0, 0, 1))
	write(t, filepath.Join(dir, "-p", "otherorg.jsonl"), 100, owner("acct-w", "org-9"), user(40, "/p"), reply(41, "m7", "claude-opus-5-5", 64, 0, 0, 1))
	write(t, filepath.Join(dir, "-p", "twins.jsonl"), 100, owner("acct-t", "org-3"), user(50, "/p"), reply(51, "m8", "claude-opus-5-5", 128, 0, 0, 1))
	got := Read([]Folder{{Path: dir, Accounts: accounts}}, since(0))
	sent := map[string]int64{}
	for _, tot := range got.Totals {
		sent[tot.Account] = tot.Sent
	}
	if want := map[string]int64{"work": 3, "home": 12, Unknown: 16 + 32 + 64 + 128}; !reflect.DeepEqual(sent, want) {
		t.Fatalf("sent %v, want %v", sent, want)
	}
	if got.Totals[len(got.Totals)-1].Account != Unknown {
		t.Fatalf("the unknown account comes last: %+v", got.Totals)
	}
	if p := got.Prompts[0]; !reflect.DeepEqual(p.Accounts, []string{"work", "home"}) || p.Sent != 7 {
		t.Fatalf("a prompt two accounts answered: %+v", p)
	}
	// One account in the folder needs no owner rows.
	got = Read([]Folder{{Path: dir, Accounts: accounts[:1]}}, since(0))
	if len(got.Totals) != 1 || got.Totals[0].Account != "work" || got.Totals[0].Calls != 8 {
		t.Fatalf("own folder: %+v", got.Totals)
	}
}

// continued is the prompt ccam gives a conversation it moved after a limit.
func continued(sec int, text string) string {
	return fmt.Sprintf(`{"type":"user","timestamp":%q,"cwd":"/p","message":{"role":"user","content":%q}}`, ts(sec), text)
}

func sentBy(rep Report) map[string]int64 {
	out := map[string]int64{}
	for _, tot := range rep.Totals {
		out[tot.Account] = tot.Sent
	}
	return out
}

// A subagent's file has no owner rows: its requests in a shared history count
// for the account of its session.
func TestReadSubagentOfASharedHistory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "projects")
	write(t, filepath.Join(dir, "-p", "s1.jsonl"), 100, owner("acct-w", ""), user(0, "/p"), reply(1, "a1", "claude-opus-5-5", 1, 0, 0, 1))
	write(t, filepath.Join(dir, "-p", "s1", "subagents", "agent-1.jsonl"), 100, reply(2, "a2", "claude-haiku-5-5", 2, 0, 0, 1))
	rep := Read([]Folder{{Path: dir, Accounts: []Account{{Name: "work", ID: "acct-w"}, {Name: "home", ID: "acct-h"}}}}, since(0))
	if len(rep.Totals) != 1 || rep.Totals[0].Account != "work" || rep.Totals[0].Calls != 2 {
		t.Fatalf("%+v", rep.Totals)
	}
}

// A conversation that ccam continued as another account under its session
// id keeps the owner rows of the account it started as. Its requests count
// by the moves ccam noted; from a continue prompt on that has no noted
// move, for nobody.
func TestReadGoesByNotedMoves(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "projects")
	moves := filepath.Join(t.TempDir(), "moves")
	shared := []Account{{Name: "work", ID: "acct-w"}, {Name: "home", ID: "acct-h"}, {Name: "lab", ID: "acct-l"}}
	at := func(sec int) time.Time { return base.Add(time.Duration(sec) * time.Second) }
	note := func(session, account string, sec int) {
		t.Helper()
		if err := RecordMove(moves, session, account, at(sec)); err != nil {
			t.Fatal(err)
		}
	}
	w := owner("acct-w", "")
	// Several moves: after a limit to home (with the prompt), by hand to
	// lab (no prompt of ccam's), after a subagent's limit back to work.
	write(t, filepath.Join(dir, "-p", "s1.jsonl"), 100,
		w, user(0, "/p"), reply(1, "a1", "claude-opus-5-5", 1, 0, 0, 1),
		w, continued(12, handoff.ContinuePrompt), reply(13, "a2", "claude-opus-5-5", 2, 0, 0, 1),
		w, user(22, "/p"), reply(23, "a3", "claude-opus-5-5", 4, 0, 0, 1),
		w, continued(31, handoff.SubagentPrompt), reply(32, "a4", "claude-opus-5-5", 8, 0, 0, 1))
	note("s1", "home", 10)
	note("s1", "lab", 20)
	note("s1", "work", 30)
	// A subagent's requests go by its session's moves.
	write(t, filepath.Join(dir, "-p", "s1", "subagents", "agent-1.jsonl"), 100, reply(14, "a5", "claude-haiku-5-5", 16, 0, 0, 1))
	// Moved before ccam noted moves: nobody's from the continue prompt on,
	// until a move that is noted.
	write(t, filepath.Join(dir, "-p", "old.jsonl"), 100,
		w, user(40, "/p"), reply(41, "b1", "claude-opus-5-5", 32, 0, 0, 1),
		w, continued(50, handoff.ContinuePrompt), reply(51, "b2", "claude-opus-5-5", 64, 0, 0, 1),
		user(55, "/p"), reply(56, "b3", "claude-opus-5-5", 128, 0, 0, 1),
		w, continued(61, handoff.ContinuePrompt), reply(62, "b4", "claude-opus-5-5", 256, 0, 0, 1))
	note("old", "home", 60)
	// A person who quotes the prompt did not move the conversation.
	write(t, filepath.Join(dir, "-p", "quote.jsonl"), 100,
		w, continued(70, "What does this mean: "+handoff.ContinuePrompt), reply(71, "c1", "claude-opus-5-5", 512, 0, 0, 1))
	folders := []Folder{{Path: dir, Accounts: shared}}
	o := since(0)
	o.Moves = moves
	got := Read(folders, o)
	if want := map[string]int64{"work": 1 + 8 + 32 + 512, "home": 2 + 16 + 256, "lab": 4, Unknown: 64 + 128}; !reflect.DeepEqual(sentBy(got), want) {
		t.Fatalf("sent %v, want %v", sentBy(got), want)
	}
	// Without the notes, s1's continue prompts say that it moved, not where.
	if want := map[string]int64{"work": 1 + 32 + 512, Unknown: 2 + 4 + 8 + 16 + 64 + 128 + 256}; !reflect.DeepEqual(sentBy(Read(folders, since(0))), want) {
		t.Fatalf("no notes: sent %v, want %v", sentBy(Read(folders, since(0))), want)
	}

	// A copy (--fork-session) in an account's own folder repeats the rows,
	// the continue prompt included: what it repeats counts once, as in the
	// original, and what it adds for the folder's account.
	own := filepath.Join(t.TempDir(), "projects")
	write(t, filepath.Join(own, "-p", "copy.jsonl"), 200,
		w, user(0, "/p"), reply(1, "a1", "claude-opus-5-5", 1, 0, 0, 1),
		w, continued(12, handoff.ContinuePrompt), reply(13, "a2", "claude-opus-5-5", 2, 0, 0, 1),
		continued(80, handoff.ContinuePrompt), reply(81, "d1", "claude-opus-5-5", 1024, 0, 0, 1))
	got = Read(append(folders, Folder{Path: own, Accounts: []Account{{Name: "solo"}}}), o)
	if want := map[string]int64{"work": 1 + 8 + 32 + 512, "home": 2 + 16 + 256, "lab": 4, Unknown: 64 + 128, "solo": 1024}; !reflect.DeepEqual(sentBy(got), want) {
		t.Fatalf("with a copy: sent %v, want %v", sentBy(got), want)
	}

	// A renamed account keeps its moves; a removed one's count for nobody.
	RenameAccount(moves, "home", "house")
	RenameAccount(moves, "lab", Unknown)
	renamed := []Folder{{Path: dir, Accounts: []Account{{Name: "work", ID: "acct-w"}, {Name: "house", ID: "acct-h"}}}}
	if want := map[string]int64{"work": 1 + 8 + 32 + 512, "house": 2 + 16 + 256, Unknown: 4 + 64 + 128}; !reflect.DeepEqual(sentBy(Read(renamed, o)), want) {
		t.Fatalf("renamed: sent %v, want %v", sentBy(Read(renamed, o)), want)
	}
}

// RecordMove drops the notes of conversations not moved for movesKeep, and
// takes no session id that could name a file elsewhere.
func TestRecordMoveKeepsRecentNotes(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "moves")
	now := time.Now()
	for name, age := range map[string]time.Duration{"stale": movesKeep + time.Hour, "recent": movesKeep - time.Hour} {
		if err := RecordMove(dir, name, "work", now.Add(-age)); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(filepath.Join(dir, name), now.Add(-age), now.Add(-age)); err != nil {
			t.Fatal(err)
		}
	}
	if err := RecordMove(dir, "s1", "home", now); err != nil {
		t.Fatal(err)
	}
	if err := RecordMove(dir, "s1", "work", now.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	var names []string
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if !reflect.DeepEqual(names, []string{"recent", "s1"}) {
		t.Fatalf("kept %v", names)
	}
	if got := readMoves(dir, "s1"); len(got) != 2 || got[0].account != "home" || got[1].account != "work" || !got[0].at.Equal(now.Truncate(time.Millisecond)) {
		t.Fatalf("moves %+v", got)
	}
	for _, bad := range []string{"", "../x", "a/b", "a b"} {
		if err := RecordMove(dir, bad, "work", now); err == nil {
			t.Errorf("session id %q was taken", bad)
		}
	}
}
