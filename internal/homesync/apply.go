package homesync

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/jhyunwoo/ccam/internal/fsutil"
	"github.com/jhyunwoo/ccam/internal/mcp"
	"github.com/jhyunwoo/ccam/internal/share"
)

// Result is what Apply did, for the notice.
type Result struct {
	Accounts    []string // the accounts that got something
	Kept        int      // files left as the accounts have them
	KeptServers int      // MCP servers left as the accounts have them
	Held        []string // running accounts whose MCP servers wait
	Backups     []string // backup folders written
}

// Apply carries out pl, target by target. Each file and server is decided
// again from the target as it is now, so what the accounts wrote while the
// dialog was open stays. A file it replaces or merges is first copied to
// <target>/.ccam-backup/<time>/. MCP servers go into a
// group's mcp.json under its lock, or into an account's .claude.json; an
// account running now (or when the plan was built) keeps its .claude.json
// as it is, and its servers are offered again. It stops at the first
// error; what was written stays, and its backups are in Result.Backups.
func (pl *Plan) Apply(now time.Time, running func(name string) bool) (Result, error) {
	var res Result
	pl.held = map[string]bool{}
	got := map[int]bool{}
	kept, keptServers := map[string]bool{}, map[string]bool{}
	for ti, t := range pl.Targets {
		a := &applier{pl: pl, t: t, now: now, res: &res, kept: keptServers}
		var rels []string
		for _, planned := range pl.Ops {
			if planned.Target == ti {
				rels = append(rels, planned.Rel)
			}
		}
		ops, err := pl.fileOps(ti, t, rels)
		if err != nil {
			return res, fmt.Errorf("%s: %w", t.Name, err)
		}
		for _, op := range ops {
			if op.Kind == Keep {
				if op.stays != "" {
					kept[op.stays] = true
				}
				continue
			}
			if err := a.file(op); err != nil {
				return res, fmt.Errorf("%s: %s: %w", t.Name, op.Rel, err)
			}
			got[ti] = true
		}
		wrote, err := a.mcp(ti, running)
		if err != nil {
			return res, fmt.Errorf("%s: MCP servers: %w", t.Name, err)
		}
		got[ti] = got[ti] || wrote
	}
	for ti, t := range pl.Targets {
		for _, name := range t.Accounts {
			if got[ti] && !slices.Contains(res.Accounts, name) {
				res.Accounts = append(res.Accounts, name)
			}
		}
	}
	res.Kept, res.KeptServers = len(kept), len(keptServers)
	return res, nil
}

// Seen is the record to save once pl is applied or declined: ~/.claude as
// Build saw it. When applied, a server held for a running account keeps
// what the last record had (or stays out of it), so it is offered again.
func (pl *Plan) Seen(applied bool) *Seen {
	s := &Seen{Files: maps.Clone(pl.Source.Files), MCP: maps.Clone(pl.Source.MCPSums), Keys: maps.Clone(pl.Source.Keys)}
	if !applied {
		return s
	}
	held := maps.Clone(pl.held)
	for _, m := range pl.MCP {
		if m.Kind == MCPHeld {
			if held == nil {
				held = map[string]bool{}
			}
			held[m.Name] = true
		}
	}
	for n := range held {
		if old, ok := pl.Last.mcp(n); ok {
			s.MCP[n] = old
		} else {
			delete(s.MCP, n)
		}
	}
	return s
}

func (s *Seen) mcp(name string) (string, bool) {
	if s == nil {
		return "", false
	}
	sum, ok := s.MCP[name]
	return sum, ok
}

// applier carries out the plan for one target.
type applier struct {
	pl     *Plan
	t      Target
	now    time.Time
	res    *Result
	backup string          // made on the first backup
	kept   map[string]bool // MCP servers left as a target has them
}

// save copies the target's file at path to the backup folder as rel.
func (a *applier) save(path, rel string) error {
	if !fsutil.Exists(path) {
		return nil
	}
	if a.backup == "" {
		a.backup = fsutil.UniqueDir(filepath.Join(a.t.Dir, share.BackupDir, fsutil.Stamp(a.now)))
		a.res.Backups = append(a.res.Backups, a.backup)
	}
	return fsutil.CopyFile(path, filepath.Join(a.backup, filepath.FromSlash(rel)))
}

func (a *applier) file(op Op) error {
	src := a.pl.Source
	from := src.Path(op.Rel)
	to := filepath.Join(a.t.Dir, filepath.FromSlash(op.Rel))
	switch op.Kind {
	case Copy:
		if link, ok := strings.CutPrefix(src.Files[op.Rel].Sum, "link:"); ok {
			entry, _, _ := strings.Cut(op.Rel, "/")
			if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
				return err
			}
			return fsutil.CopyLink(fsutil.PortableLink(from, link, src.Entries[entry]), to)
		}
		return fsutil.CopyFile(from, to)
	case Overwrite:
		if err := a.save(to, op.Rel); err != nil {
			return err
		}
		return fsutil.CopyFile(from, to)
	case MergeJSON, MergeRegistry:
		if err := a.save(to, op.Rel); err != nil {
			return err
		}
		return fsutil.AtomicWrite(to, op.data, 0o600)
	}
	return nil
}

// errUnchanged leaves a group's mcp.json unsaved.
var errUnchanged = errors.New("nothing to change")

// mcp writes the target's MCP servers; wrote says whether it did.
func (a *applier) mcp(ti int, running func(name string) bool) (wrote bool, err error) {
	var names []string
	held := false
	for _, m := range a.pl.MCP {
		switch {
		case m.Target != ti:
		case m.Kind == MCPAdd || m.Kind == MCPReplace:
			names = append(names, m.Name)
		case m.Kind == MCPHeld:
			a.pl.held[m.Name], held = true, true
		case m.Kind == MCPKeep:
			a.kept[m.Name] = true
		}
	}
	if a.t.Account != "" && len(names) > 0 && (a.t.Running || running(a.t.Account)) {
		for _, n := range names {
			a.pl.held[n] = true
		}
		names, held = nil, true
	}
	if held {
		a.res.Held = append(a.res.Held, a.t.Account)
	}
	if len(names) == 0 {
		return false, nil
	}
	// What the target needs now: a server it gained or changed meanwhile
	// stays.
	pick := func(current map[string]json.RawMessage) map[string]json.RawMessage {
		set := map[string]json.RawMessage{}
		for _, n := range names {
			switch k, ok := a.pl.mcpKind(n, current); {
			case ok && (k == MCPAdd || k == MCPReplace):
				set[n] = a.pl.Source.MCP[n]
			case ok && k == MCPKeep:
				a.kept[n] = true // changed in the target meanwhile
			}
		}
		return set
	}
	if a.t.Account != "" {
		current, err := mcp.LocalServers(a.t.Dir)
		if err != nil {
			return false, err
		}
		set := pick(current)
		if len(set) == 0 {
			return false, nil
		}
		return true, mcp.SetUserServers(a.t.Dir, a.t.MCPState, set)
	}
	path := mcp.Path(a.t.Dir)
	err = mcp.Update(path, func(store *mcp.Store) error {
		set := pick(store.Servers)
		if len(set) == 0 {
			return errUnchanged
		}
		if err := a.save(path, "mcp.json"); err != nil {
			return err
		}
		if store.Servers == nil {
			store.Servers = map[string]json.RawMessage{}
		}
		maps.Copy(store.Servers, set)
		return nil
	})
	if errors.Is(err, errUnchanged) {
		return false, nil
	}
	return err == nil, err
}
