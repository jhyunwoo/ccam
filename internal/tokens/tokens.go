// Package tokens counts the tokens Claude Code sent and received, from the
// conversations it saved on this computer (transcript.Rows). It keeps
// numbers, model ids, times and folder names: never the text of a prompt or
// a reply.
//
// Which account a request counts for, the first of these that applies:
//   - The account of the last move ccam noted for the conversation at or
//     before the request (RecordMove).
//   - A projects folder one account keeps to itself: that account, since
//     only a Claude Code that ccam started as it writes there.
//   - A history several accounts share (a group with the history item):
//     Unknown from a prompt on that is ccam's own continue prompt with no
//     move noted for it (a move made before ccam noted them). Otherwise the
//     session-owner rows of the conversation, which name the Claude account
//     and organization the session started as: the sharing account logged
//     in to that Claude account, and Unknown when no owner row came before
//     the request or the owner is none of them, or more than one of them
//     (two folders with one login). A subagent's file has no owner rows:
//     its session's count.
//
// The owner rows do not change when another account resumes the session
// under its id (Claude Code 2.1.346-2.1.358), so they tell who started a
// conversation and nothing about who ran it later. A conversation resumed
// as another account without ccam's move (ccam <account> --resume <id>, a
// /login inside the session) counts for the account it started as.
package tokens

import (
	"cmp"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jhyunwoo/ccam/internal/handoff"
	"github.com/jhyunwoo/ccam/internal/transcript"
)

// continuePrompts start the prompt ccam gives a conversation it moved to
// another account after a usage limit.
var continuePrompts = []string{handoff.ContinuePrompt, handoff.SubagentPrompt}

// Unknown is the account of a request whose account the files do not tell.
const Unknown = "?"

// Account is an account that keeps its conversations in a Folder.
type Account struct {
	Name string
	ID   string // the accountUuid of its login; "" when unknown
	Org  string // the organizationUuid of its login
}

// Folder is one projects folder and the accounts whose conversations are in
// it: more than one when a group shares the history.
type Folder struct {
	Path     string
	Accounts []Account
}

// Options choose what Read counts.
type Options struct {
	Since time.Time // requests made at or after it
	Home  string    // shown as "~" when a session ran in it
	Only  string    // count only this account's requests ("" = all)
	Moves string    // the folder of the moves ccam noted (RecordMove); "" for none
}

// Count is a sum over requests. Sent is everything a request carried to the
// model: input, cache read and cache write.
type Count struct {
	Sent      int64 `json:"sent"`
	Received  int64 `json:"received"`
	CacheRead int64 `json:"cache_read"`
	Calls     int   `json:"calls"`
	// Cost is what the tokens cost at the Claude API's list prices, in US
	// dollars, without those of the Unpriced calls, whose price ccam does
	// not know. A subscription is not billed by it.
	Cost     float64 `json:"cost_usd"`
	Unpriced int     `json:"unpriced_calls"`
}

func (c *Count) add(r *request) {
	c.Sent += r.input + r.cacheRead + r.cacheWrite
	c.Received += r.output
	c.CacheRead += r.cacheRead
	c.Calls++
	if usd, ok := r.cost(); ok {
		c.Cost += usd
	} else {
		c.Unpriced++
	}
}

// Merge adds the requests of o to c.
func (c *Count) Merge(o Count) {
	c.Sent += o.Sent
	c.Received += o.Received
	c.CacheRead += o.CacheRead
	c.Calls += o.Calls
	c.Cost += o.Cost
	c.Unpriced += o.Unpriced
}

// Total is what one account sent and received.
type Total struct {
	Account string `json:"account"`
	Count
	Prompts int `json:"prompts"`
}

// Prompt is one prompt a person sent and the requests that answered it.
type Prompt struct {
	At       time.Time `json:"at"`
	Accounts []string  `json:"accounts"` // in the order they first answered
	Project  string    `json:"project"`  // the session's folder, its name only
	Models   []string  `json:"models"`
	Count
}

// Report is what Read found: a total per account, by name with Unknown
// last, and the prompts, oldest first.
type Report struct {
	Totals  []Total  `json:"accounts"`
	Prompts []Prompt `json:"prompts"`
}

type request struct {
	folder                               int // its place in the folders read
	at                                   time.Time
	account                              string
	prompt                               *prompt // nil: before the first prompt of what was read
	model                                string
	input, cacheRead, cacheWrite, output int64
	cacheWrite1h                         int64 // of cacheWrite
	fast, us                             bool
}

type prompt struct {
	at      time.Time
	project string
}

// file is one conversation to read: a session's own, or a subagent's.
type file struct {
	path    string
	mod     time.Time
	folder  int
	session string // the session id, of a subagent's file its parent's
	sub     bool
}

// Read counts the requests made since o.Since in the conversations of
// folders. A response that several rows or files repeat (a row per content
// block, the copies in a resumed or forked conversation) counts once, for
// the file that was written to least recently: the original, as a rule.
func Read(folders []Folder, o Options) Report { return report(read(folders, o), o.Only) }

func read(folders []Folder, o Options) []*request {
	var files []file
	for i, f := range folders {
		files = append(files, list(f.Path, i, o.Since)...)
	}
	// Sessions before their subagents, whose requests go under the session's
	// prompts; older files first.
	slices.SortFunc(files, func(a, b file) int {
		if a.sub != b.sub {
			if a.sub {
				return 1
			}
			return -1
		}
		return cmp.Or(a.mod.Compare(b.mod), strings.Compare(a.path, b.path))
	})
	type key struct {
		folder  int
		session string
	}
	prompts := map[key][]*prompt{}
	// Who ran each session from when on: the moves noted for it, and Unknown
	// from a continue prompt on that has none. A subagent's file goes by its
	// session's, read before it.
	ran := map[key][]move{}
	owners := map[key]*transcript.Row{} // of the sessions: a subagent's file has no owner rows
	seen := map[string]*request{}       // by message id
	var requests []*request
	rows := readAll(files)
	for i, f := range files {
		k := key{f.folder, f.session}
		accounts := folders[f.folder].Accounts
		if !f.sub {
			ran[k] = readMoves(o.Moves, f.session)
		}
		owner := owners[k]
		var last time.Time // the prompt before
		project := ""
		for _, row := range rows[i] {
			if project == "" && row.Cwd != "" {
				project = projectName(row.Cwd, o.Home)
			}
			switch row.Kind {
			case transcript.Owner:
				owner = &row
				if !f.sub {
					owners[k] = owner
				}
			case transcript.Prompt:
				if !f.sub {
					in := project
					if row.Cwd != "" {
						in = projectName(row.Cwd, o.Home)
					}
					prompts[k] = append(prompts[k], &prompt{at: row.At, project: in})
					// ccam notes a move right before Claude Code starts
					// with the prompt: no prompt comes between them.
					noted := slices.ContainsFunc(ran[k], func(m move) bool { return m.at.After(last) && !m.at.After(row.At) })
					if row.Marked && !noted && len(accounts) > 1 {
						ran[k] = append(ran[k], move{row.At, Unknown})
					}
					last = row.At
				}
			case transcript.Reply:
				if row.At.Before(o.Since) {
					continue
				}
				if r, ok := seen[row.MessageID]; ok && row.MessageID != "" {
					// A later block of a response still being written may
					// report more output.
					r.output = max(r.output, row.Output)
					continue
				}
				r := &request{folder: f.folder, at: row.At, account: accountOf(accounts, owner), model: row.Model,
					input: row.Input, cacheRead: row.CacheRead, cacheWrite: row.CacheWrite, output: row.Output,
					cacheWrite1h: row.CacheWrite1h, fast: row.Fast, us: row.US}
				// The latest move at or before the request.
				var moved time.Time
				for _, m := range ran[k] {
					if !m.at.After(row.At) && !m.at.Before(moved) {
						r.account, moved = m.account, m.at
					}
				}
				// The latest prompt before the request: of a session's own
				// file the last one read, of a subagent's by time.
				ps := prompts[k]
				for i := len(ps) - 1; i >= 0 && r.prompt == nil; i-- {
					if !f.sub || !ps[i].at.After(row.At) {
						r.prompt = ps[i]
					}
				}
				if row.MessageID != "" {
					seen[row.MessageID] = r
				}
				requests = append(requests, r)
			}
		}
		rows[i] = nil
	}
	return requests
}

// readAll reads the rows of files, several at once: a day of several
// accounts' conversations is easily gigabytes.
func readAll(files []file) [][]transcript.Row {
	rows := make([][]transcript.Row, len(files))
	var next atomic.Int64
	var wg sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), len(files), 8) {
		wg.Go(func() {
			for i := int(next.Add(1)) - 1; i < len(files); i = int(next.Add(1)) - 1 {
				_ = transcript.Rows(files[i].path, continuePrompts, func(row transcript.Row) { rows[i] = append(rows[i], row) })
			}
		})
	}
	wg.Wait()
	return rows
}

// report sums requests per account and per prompt.
func report(requests []*request, only string) Report {
	totals := map[string]*Total{}
	answered := map[*prompt]*Prompt{}
	rep := Report{Totals: []Total{}, Prompts: []Prompt{}}
	var order []*prompt
	for _, r := range requests {
		if only != "" && r.account != only {
			continue
		}
		t := totals[r.account]
		if t == nil {
			t = &Total{Account: r.account}
			totals[r.account] = t
		}
		t.add(r)
		if r.prompt == nil {
			continue
		}
		p := answered[r.prompt]
		if p == nil {
			p = &Prompt{At: r.prompt.at, Project: r.prompt.project}
			answered[r.prompt] = p
			order = append(order, r.prompt)
		}
		p.add(r)
		if !slices.Contains(p.Accounts, r.account) {
			p.Accounts = append(p.Accounts, r.account)
			t.Prompts++
		}
		if !slices.Contains(p.Models, r.model) {
			p.Models = append(p.Models, r.model)
		}
	}
	for _, t := range totals {
		rep.Totals = append(rep.Totals, *t)
	}
	slices.SortFunc(rep.Totals, func(a, b Total) int {
		return cmp.Or(cmp.Compare(b2i(a.Account == Unknown), b2i(b.Account == Unknown)), strings.Compare(a.Account, b.Account))
	})
	for _, p := range order {
		rep.Prompts = append(rep.Prompts, *answered[p])
	}
	slices.SortStableFunc(rep.Prompts, func(a, b Prompt) int { return a.At.Compare(b.At) })
	return rep
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// accountOf is the account a request of a conversation that did not move
// counts for (see the package comment); owner is the last session-owner row
// before it, nil when there was none.
func accountOf(accounts []Account, owner *transcript.Row) string {
	if len(accounts) == 1 {
		return accounts[0].Name
	}
	if owner == nil {
		return Unknown
	}
	name := Unknown
	for _, a := range accounts {
		if a.ID == "" || a.ID != owner.Account || a.Org != "" && owner.Org != "" && a.Org != owner.Org {
			continue
		}
		if name != Unknown {
			return Unknown // two folders with one login
		}
		name = a.Name
	}
	return name
}

// projectName is what is shown of the folder a session ran in: its name,
// never the path, and "~" for the home folder, whose name is the user's.
func projectName(cwd, home string) string {
	cwd = filepath.Clean(cwd)
	if home != "" && cwd == filepath.Clean(home) {
		return "~"
	}
	return filepath.Base(cwd)
}

// list finds the conversations below the projects folder dir that were
// written to since since: <project>/<session id>.jsonl, and a session's
// subagents below <project>/<session id>/subagents. A session's own file is
// read with its subagents' even when it is older: it has their prompts.
func list(dir string, folder int, since time.Time) []file {
	var out []file
	projects, _ := os.ReadDir(dir) // follows the link of a shared history
	for _, p := range projects {
		pdir := filepath.Join(dir, p.Name())
		entries, _ := os.ReadDir(pdir)
		recent := map[string]bool{} // sessions with a subagent's file to read
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			_ = filepath.WalkDir(filepath.Join(pdir, e.Name(), "subagents"), func(path string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() || !strings.HasSuffix(path, ".jsonl") {
					return nil
				}
				if info, err := d.Info(); err == nil && info.Mode().IsRegular() && !info.ModTime().Before(since) {
					out = append(out, file{path: path, mod: info.ModTime(), folder: folder, session: e.Name(), sub: true})
					recent[e.Name()] = true
				}
				return nil
			})
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".jsonl") {
				continue
			}
			path := filepath.Join(pdir, e.Name())
			info, err := os.Stat(path)
			if err != nil || !info.Mode().IsRegular() {
				continue
			}
			if id := transcript.ID(path); !info.ModTime().Before(since) || recent[id] {
				out = append(out, file{path: path, mod: info.ModTime(), folder: folder, session: id})
			}
		}
	}
	return out
}
