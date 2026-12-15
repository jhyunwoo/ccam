package homesync

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/fsutil"
	"github.com/jhyunwoo/ccam/internal/launcher"
	"github.com/jhyunwoo/ccam/internal/mcp"
	"github.com/jhyunwoo/ccam/internal/paths"
	"github.com/jhyunwoo/ccam/internal/profile"
	"github.com/jhyunwoo/ccam/internal/share"
)

// Target is where share items reach accounts: a group's folder, or the
// folder of an account that gets the items from no group.
type Target struct {
	Name     string   // "group default", "account side": for messages
	Dir      string   // the group's or the account's folder
	Accounts []string // the accounts it reaches, in config order
	Items    []string // of Items
	Account  string   // the account whose folder it is; "" for a group
	MCPState string   // an account's MCP state folder (launcher.MCPStateDir)
	Running  bool     // a session runs in the account: its .claude.json is not written
}

// Targets lists where ~/.claude's items go: each group with members, for
// the Items it shares, then each account, for the Items no group gives it.
func Targets(cfg *config.Config, p paths.Paths, running func(name string) bool) []Target {
	var out []Target
	for i := range cfg.Groups {
		g := &cfg.Groups[i]
		var items, members []string
		for _, item := range Items {
			if g.Has(item) {
				items = append(items, item)
			}
		}
		for _, prof := range cfg.Profiles {
			if g.HasMember(prof.Name) {
				members = append(members, prof.Name)
			}
		}
		if len(items) > 0 && len(members) > 0 {
			out = append(out, Target{Name: "group " + g.Name, Dir: p.GroupDir(g.Folder()), Accounts: members, Items: items})
		}
	}
	for i := range cfg.Profiles {
		prof := &cfg.Profiles[i]
		var items []string
		for _, item := range Items {
			if cfg.GroupFor(prof.Name, item) == nil {
				items = append(items, item)
			}
		}
		if len(items) > 0 {
			out = append(out, Target{Name: "account " + prof.Name, Dir: profile.Dir(p, prof), Accounts: []string{prof.Name}, Items: items,
				Account: prof.Name, MCPState: launcher.MCPStateDir(p, prof.Name), Running: running(prof.Name)})
		}
	}
	return out
}

// Kind is what happens to one file in one target.
type Kind int

const (
	Copy          Kind = iota // the target lacks it
	Overwrite                 // the target still has what ccam last saw in ~/.claude
	MergeJSON                 // settings.json or keybindings.json: the target's values win
	MergeRegistry             // a plugin registry, its paths pointed at the target
	Keep                      // the target's copy differs and stays as it is
)

// Op is one file of ~/.claude for one target.
type Op struct {
	Target int    // index in Plan.Targets
	Rel    string // slash-separated, relative to ~/.claude and to the target
	Kind   Kind
	// New says the target had nothing at the first two components of Rel
	// (a skill folder it lacked).
	New  bool
	data []byte   // MergeJSON, MergeRegistry: what to write
	adds []string // MergeJSON: the keys it adds or changes
}

// MCPKind is what happens to one MCP server in one target.
type MCPKind int

const (
	MCPAdd     MCPKind = iota // the target lacks it
	MCPReplace                // the target still has what ccam last saw
	MCPKeep                   // the target's definition differs and stays
	MCPHeld                   // added or replaced once the account is not running
)

// MCPOp is one user MCP server of ~/.claude.json for one target.
type MCPOp struct {
	Target int
	Name   string
	Kind   MCPKind
}

// Plan is what copying ~/.claude's changes into the targets does.
type Plan struct {
	Source  *Source
	Last    *Seen // nil the first time
	Targets []Target
	Ops     []Op
	MCP     []MCPOp
	held    map[string]bool // servers Apply left for a running account
}

// registries are the plugin registries, which hold absolute paths.
var registries = map[string]bool{"plugins/installed_plugins.json": true, "plugins/known_marketplaces.json": true}

// itemOf maps each share.Layout name homesync reads to its item.
var itemOf = func() map[string]string {
	m := map[string]string{}
	for _, item := range Items {
		for _, e := range share.Layout[item] {
			m[e.Name] = item
		}
	}
	return m
}()

// Build plans, for each target, every file and MCP server ~/.claude changed
// since last (all of them when last is nil). It only reads the disk.
func Build(src *Source, last *Seen, targets []Target) (*Plan, error) {
	pl := &Plan{Source: src, Last: last, Targets: targets}
	var rels []string
	for rel, f := range src.Files {
		if old, ok := last.file(rel); !ok || old.Sum != f.Sum {
			rels = append(rels, rel)
		}
	}
	slices.Sort(rels)
	for ti, t := range targets {
		if samePath(t.Dir, src.Dir) {
			continue // an account registered in place: it is ~/.claude
		}
		for _, rel := range rels {
			entry, _, _ := strings.Cut(rel, "/")
			if !slices.Contains(t.Items, itemOf[entry]) {
				continue
			}
			op, ok, err := pl.fileOp(ti, t, rel, entry)
			if err != nil {
				return nil, err
			}
			if ok {
				pl.Ops = append(pl.Ops, op)
			}
		}
		if slices.Contains(t.Items, "mcp") {
			if err := pl.mcpOps(ti, t); err != nil {
				return nil, err
			}
		}
	}
	return pl, nil
}

func (s *Seen) file(rel string) (File, bool) {
	if s == nil {
		return File{}, false
	}
	f, ok := s.Files[rel]
	return f, ok
}

// samePath reports whether two folders are the same one, links resolved.
func samePath(a, b string) bool {
	ra, err := filepath.EvalSymlinks(a)
	if err != nil {
		return false
	}
	rb, err := filepath.EvalSymlinks(b)
	return err == nil && ra == rb
}

// fileOp decides what rel does in target t; ok is false when nothing.
func (pl *Plan) fileOp(ti int, t Target, rel, entry string) (op Op, ok bool, err error) {
	src := pl.Source
	op = Op{Target: ti, Rel: rel}
	if r, err := filepath.EvalSymlinks(filepath.Join(t.Dir, entry)); err == nil && r == src.Entries[entry] {
		return op, false, nil // the target's entry is ~/.claude's own
	}
	target := filepath.Join(t.Dir, filepath.FromSlash(rel))
	op.New = !fsutil.Exists(filepath.Join(t.Dir, filepath.FromSlash(firstTwo(rel))))
	from := src.Path(rel)
	f := src.Files[rel]
	if registries[rel] {
		return pl.registryOp(op, t, from, target)
	}
	info, err := os.Lstat(target)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		op.Kind = Copy
		return op, true, nil
	case err != nil:
		return op, false, err
	}
	if strings.HasPrefix(f.Sum, "link:") {
		if l, isLink := fsutil.LinkTargetOf(target, info); isLink && "link:"+l == f.Sum {
			return op, false, nil
		}
		op.Kind = Keep // links are only ever added
		return op, true, nil
	}
	op.Kind = Keep
	if info.IsDir() {
		return op, true, nil
	}
	sum, err := hashFile(target)
	if err != nil {
		return op, true, nil // a link to nothing, say: left as it is
	}
	if sum == f.Sum {
		return op, false, nil
	}
	if old, seen := pl.Last.file(rel); seen && old.Sum == sum {
		op.Kind = Overwrite
		return op, true, nil
	}
	if rel == "settings.json" || rel == "keybindings.json" {
		return mergeOp(op, from, target)
	}
	return op, true, nil
}

// registryOp merges a plugin registry, its paths pointed at the target.
func (pl *Plan) registryOp(op Op, t Target, from, target string) (Op, bool, error) {
	src := pl.Source
	mine, err := os.ReadFile(from)
	if err != nil {
		return op, false, err
	}
	cur, err := os.ReadFile(target)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		cur = []byte("{}")
	case err != nil:
		return op, false, err
	}
	data, err := share.MergedRegistry(mine, cur, filepath.Join(t.Dir, "plugins"), filepath.Join(src.Dir, "plugins"), src.Entries["plugins"])
	if err != nil {
		op.Kind = Keep // not JSON on one side
		return op, true, nil
	}
	if sameJSON(data, cur) {
		return op, false, nil
	}
	op.Kind, op.data = MergeRegistry, data
	return op, true, nil
}

// mergeOp merges ~/.claude's JSON settings into the target's, whose values
// win.
func mergeOp(op Op, from, target string) (Op, bool, error) {
	mine, err := os.ReadFile(from)
	if err != nil {
		return op, false, err
	}
	cur, err := os.ReadFile(target)
	if err != nil {
		return op, false, err
	}
	merged, err := share.MergeJSONBytes(cur, mine)
	if err != nil {
		return op, true, nil // not JSON on one side: Keep
	}
	adds := changedKeys(cur, merged)
	if len(adds) == 0 {
		return op, false, nil
	}
	op.Kind, op.data, op.adds = MergeJSON, merged, adds
	return op, true, nil
}

func (pl *Plan) mcpOps(ti int, t Target) error {
	var current map[string]json.RawMessage
	if t.Account == "" {
		store, err := mcp.Load(mcp.Path(t.Dir))
		if err != nil {
			return err
		}
		current = store.Servers
	} else {
		servers, err := mcp.LocalServers(t.Dir)
		if err != nil {
			return fmt.Errorf("could not read the MCP servers of %s: %w", t.Account, err)
		}
		current = servers
	}
	var last map[string]string
	if pl.Last != nil {
		last = pl.Last.MCP
	}
	for _, name := range slices.Sorted(maps.Keys(pl.Source.MCP)) {
		sum := pl.Source.MCPSums[name]
		if last[name] == sum {
			continue
		}
		def := pl.Source.MCP[name]
		cur, ok := current[name]
		var kind MCPKind
		switch {
		case !ok:
			kind = MCPAdd
		case mcp.SameDef(cur, def):
			continue
		case last[name] != "" && mcp.DefHash(cur) == last[name]:
			kind = MCPReplace
		default:
			kind = MCPKeep
		}
		if t.Running && (kind == MCPAdd || kind == MCPReplace) {
			kind = MCPHeld
		}
		pl.MCP = append(pl.MCP, MCPOp{Target: ti, Name: name, Kind: kind})
	}
	return nil
}

// firstTwo is rel up to its second component: "skills/alpha" of
// "skills/alpha/SKILL.md".
func firstTwo(rel string) string {
	parts := strings.SplitN(rel, "/", 3)
	return strings.Join(parts[:min(2, len(parts))], "/")
}

func sameJSON(a, b []byte) bool {
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return bytes.Equal(a, b)
	}
	return reflect.DeepEqual(x, y)
}

// changedKeys lists the keys whose values differ between two JSON objects,
// at most two levels deep ("hooks.SessionStart"), sorted. after only adds
// to before (a merge), so its keys are the ones to look at.
func changedKeys(before, after []byte) []string {
	var b, a map[string]any
	if json.Unmarshal(before, &b) != nil || json.Unmarshal(after, &a) != nil {
		return nil
	}
	var out []string
	for k, av := range a {
		bv, had := b[k]
		if had && reflect.DeepEqual(av, bv) {
			continue
		}
		am, aObj := av.(map[string]any)
		bm, bObj := bv.(map[string]any)
		if !aObj || had && !bObj || len(am) == 0 {
			out = append(out, k)
			continue
		}
		for sk, sv := range am {
			if old, ok := bm[sk]; !ok || !reflect.DeepEqual(sv, old) {
				out = append(out, k+"."+sk)
			}
		}
	}
	slices.Sort(out)
	return out
}

// Empty reports whether the plan changes no target.
func (pl *Plan) Empty() bool {
	for _, op := range pl.Ops {
		if op.Kind != Keep {
			return false
		}
	}
	for _, m := range pl.MCP {
		if m.Kind == MCPAdd || m.Kind == MCPReplace {
			return false
		}
	}
	return true
}

// First reports whether ccam had no record of ~/.claude yet.
func (pl *Plan) First() bool { return pl.Last == nil }

// Accounts lists the accounts the plan changes something for.
func (pl *Plan) Accounts() []string {
	reach := map[int]bool{}
	for _, op := range pl.Ops {
		if op.Kind != Keep {
			reach[op.Target] = true
		}
	}
	for _, m := range pl.MCP {
		if m.Kind == MCPAdd || m.Kind == MCPReplace {
			reach[m.Target] = true
		}
	}
	var out []string
	for ti, t := range pl.Targets {
		for _, a := range t.Accounts {
			if reach[ti] && !slices.Contains(out, a) {
				out = append(out, a)
			}
		}
	}
	return out
}

// Line is one line of what the plan copies, as the dashboard shows it.
type Line struct{ Item, Text string }

// Lines describes the plan over all targets: one line per share.Layout
// entry it changes, one for MCP servers, and one for the files it keeps.
func (pl *Plan) Lines() []Line {
	var out []Line
	kept := 0
	byEntry := map[string][]Op{}
	for _, op := range pl.Ops {
		if op.Kind == Keep {
			kept++
			continue
		}
		entry, _, _ := strings.Cut(op.Rel, "/")
		byEntry[entry] = append(byEntry[entry], op)
	}
	for _, item := range Items {
		for _, e := range share.Layout[item] {
			ops := byEntry[e.Name]
			switch {
			case len(ops) == 0:
			case e.Dir:
				out = append(out, Line{e.Name + "/", folderText(ops)})
			default:
				out = append(out, Line{e.Name, fileText(ops)})
			}
		}
	}
	var added, updated []string
	for _, m := range pl.MCP {
		switch m.Kind {
		case MCPAdd:
			added = append(added, m.Name)
		case MCPReplace:
			updated = append(updated, m.Name)
		}
	}
	if text := newUpdated(added, updated); text != "" {
		out = append(out, Line{"MCP servers", text})
	}
	if kept > 0 {
		out = append(out, Line{"", KeptText(kept)})
	}
	return out
}

func folderText(ops []Op) string {
	var added, updated []string
	for _, op := range ops {
		name := strings.SplitN(op.Rel, "/", 3)[1]
		if op.New {
			added = append(added, name)
		} else {
			updated = append(updated, name)
		}
	}
	return newUpdated(added, updated)
}

func fileText(ops []Op) string {
	var adds []string
	overwrite := false
	for _, op := range ops {
		adds = append(adds, op.adds...)
		overwrite = overwrite || op.Kind == Overwrite
	}
	switch {
	case len(adds) > 0:
		return "adds " + nameList(adds)
	case overwrite:
		return "updated"
	}
	return "new"
}

// newUpdated is "new: <added>; updated: <updated>", either part left out
// when empty; a name in both counts as new.
func newUpdated(added, updated []string) string {
	var parts []string
	if len(added) > 0 {
		parts = append(parts, "new: "+nameList(added))
	}
	updated = slices.DeleteFunc(updated, func(n string) bool { return slices.Contains(added, n) })
	if len(updated) > 0 {
		parts = append(parts, "updated: "+nameList(updated))
	}
	return strings.Join(parts, "; ")
}

// nameList is names sorted without repeats, the first four of them.
func nameList(names []string) string {
	names = slices.Compact(slices.Sorted(slices.Values(names)))
	if len(names) <= 4 {
		return strings.Join(names, ", ")
	}
	return strings.Join(names[:4], ", ") + fmt.Sprintf(" +%d more", len(names)-4)
}

// KeptText says how many files stay as the accounts have them.
func KeptText(n int) string {
	if n == 1 {
		return "1 file differs in the accounts and stays as it is"
	}
	return fmt.Sprintf("%d files differ in the accounts and stay as they are", n)
}
