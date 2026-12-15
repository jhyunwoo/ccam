package homesync

import (
	"encoding/json"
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
	Accounts []string // the accounts that got something
	Kept     int      // files left as the accounts have them
	Held     []string // running accounts whose MCP servers wait
	Backups  []string // backup folders written
}

// Apply carries out pl, target by target. A file it replaces or merges is
// first copied to <target>/.ccam-backup/<time>/. MCP servers go into a
// group's mcp.json under its lock, or into an account's .claude.json; an
// account running now (or when the plan was built) keeps its .claude.json
// as it is, and its servers are offered again. It stops at the first
// error; what was written stays, and its backups are in Result.Backups.
func (pl *Plan) Apply(now time.Time, running func(name string) bool) (Result, error) {
	var res Result
	pl.held = map[string]bool{}
	got := map[int]bool{}
	for ti, t := range pl.Targets {
		a := &applier{pl: pl, t: t, now: now, res: &res}
		for _, op := range pl.Ops {
			switch {
			case op.Target != ti:
			case op.Kind == Keep:
				res.Kept++
			default:
				if err := a.file(op); err != nil {
					return res, fmt.Errorf("%s: %s: %w", t.Name, op.Rel, err)
				}
				got[ti] = true
			}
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
	return res, nil
}

// Seen is the record to save once pl is applied or declined: ~/.claude as
// Build saw it. When applied, a server held for a running account keeps
// what the last record had (or stays out of it), so it is offered again.
func (pl *Plan) Seen(applied bool) *Seen {
	s := &Seen{Files: maps.Clone(pl.Source.Files), MCP: maps.Clone(pl.Source.MCPSums)}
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
	backup string // made on the first backup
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

// mcp writes the target's MCP servers; wrote says whether it did.
func (a *applier) mcp(ti int, running func(name string) bool) (wrote bool, err error) {
	add, replace := map[string]json.RawMessage{}, map[string]json.RawMessage{}
	held := false
	for _, m := range a.pl.MCP {
		switch {
		case m.Target != ti:
		case m.Kind == MCPAdd:
			add[m.Name] = a.pl.Source.MCP[m.Name]
		case m.Kind == MCPReplace:
			replace[m.Name] = a.pl.Source.MCP[m.Name]
		case m.Kind == MCPHeld:
			a.pl.held[m.Name], held = true, true
		}
	}
	if a.t.Account != "" && len(add)+len(replace) > 0 && (a.t.Running || running(a.t.Account)) {
		for n := range add {
			a.pl.held[n] = true
		}
		for n := range replace {
			a.pl.held[n] = true
		}
		add, replace, held = nil, nil, true
	}
	if held {
		a.res.Held = append(a.res.Held, a.t.Account)
	}
	if len(add)+len(replace) == 0 {
		return false, nil
	}
	if a.t.Account != "" {
		maps.Copy(add, replace)
		return true, mcp.SetUserServers(a.t.Dir, a.t.MCPState, add)
	}
	path := mcp.Path(a.t.Dir)
	return true, mcp.Update(path, func(store *mcp.Store) error {
		if err := a.save(path, "mcp.json"); err != nil {
			return err
		}
		for n, def := range add {
			if _, there := store.Servers[n]; !there { // one added meanwhile stays
				store.Servers[n] = def
			}
		}
		maps.Copy(store.Servers, replace)
		return nil
	})
}
