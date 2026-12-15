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
	// New says the target lacked Rel's unit (a skill folder, a plugin, a
	// marketplace).
	New  bool
	data []byte   // MergeJSON, MergeRegistry: what to write
	adds []string // MergeJSON: the keys it adds or changes
	// stays is what of the target a Keep leaves as it is, counted once: Rel,
	// the file in the way of its folder, or (on one op of it) the first file
	// of the rest of its marketplace that the target does not hold as ccam
	// saw it; empty when Rel stays only because the rest of its marketplace
	// does, or because the target lacks that marketplace.
	stays string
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
	// markets lists the Source files of each marketplace, by unit; made on
	// first need (marketFiles).
	markets map[string][]string
}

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
		var mine []string
		for _, rel := range rels {
			entry, _, _ := strings.Cut(rel, "/")
			if slices.Contains(t.Items, itemOf[entry]) {
				mine = append(mine, rel)
			}
		}
		ops, err := pl.fileOps(ti, t, mine)
		if err != nil {
			return nil, err
		}
		pl.Ops = append(pl.Ops, ops...)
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

// fileOps decides what each of rels (the files of ~/.claude that changed
// this round, for t) does in target t, leaving out what does nothing.
//
// A marketplace is a git checkout, or a downloaded tree whose files belong
// to one version: a mix of two versions breaks it. So the target keeps
// all of one, every op of it Keep, when it keeps a file of it, or when it
// does not hold the rest of it (its files outside rels) as ccam last saw
// them: one it lacks or has changed is one of another version. A target
// that lacks a marketplace ccam saw before thus keeps lacking it; one new
// in ~/.claude, all of it in rels, comes whole. A marketplace kept for its
// rest counts the first file of it the target has otherwise; one the
// target lacks counts nothing, as nothing of the target differs.
func (pl *Plan) fileOps(ti int, t Target, rels []string) ([]Op, error) {
	var ops []Op
	kept := map[string]bool{}
	for _, rel := range rels {
		entry, _, _ := strings.Cut(rel, "/")
		op, ok, err := pl.fileOp(ti, t, rel, entry)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		if op.Kind == Keep && op.stays == "" {
			op.stays = rel
		}
		if op.Kind == Keep && marketplace(rel) {
			kept[unitOf(rel)] = true
		}
		ops = append(ops, op)
	}
	// The marketplaces with a file to change, checked once each.
	checked := map[string]bool{}
	var round map[string]bool
	for i := range ops {
		if !marketplace(ops[i].Rel) {
			continue
		}
		unit := unitOf(ops[i].Rel)
		if kept[unit] || checked[unit] {
			continue
		}
		checked[unit] = true
		if round == nil {
			round = map[string]bool{}
			for _, rel := range rels {
				if marketplace(rel) {
					round[rel] = true
				}
			}
		}
		if off := pl.holdsRest(t.Dir, unit, round); off != "" {
			kept[unit] = true
			if !ops[i].New {
				ops[i].stays = off
			}
		}
	}
	for i := range ops {
		if kept[unitOf(ops[i].Rel)] {
			ops[i].Kind, ops[i].data, ops[i].adds = Keep, nil, nil
		}
	}
	return ops, nil
}

// holdsRest returns the first file of the marketplace unit, not in round,
// that dir lacks or has otherwise than ~/.claude (than ccam last saw it,
// since it did not change); "" when dir holds all of them.
func (pl *Plan) holdsRest(dir, unit string, round map[string]bool) string {
	for _, rel := range pl.marketFiles()[unit] {
		if !round[rel] && !pl.holds(filepath.Join(dir, filepath.FromSlash(rel)), rel) {
			return rel
		}
	}
	return ""
}

// marketFiles lists the Source files of each marketplace, by unit and in
// order, made once per plan.
func (pl *Plan) marketFiles() map[string][]string {
	if pl.markets == nil {
		pl.markets = map[string][]string{}
		for rel := range pl.Source.Files {
			if marketplace(rel) {
				unit := unitOf(rel)
				pl.markets[unit] = append(pl.markets[unit], rel)
			}
		}
		for _, rels := range pl.markets {
			slices.Sort(rels)
		}
	}
	return pl.markets
}

// holds reports whether path has ~/.claude's rel, as fileOp compares: a
// link by where it points (sameLink), a file by its size and then its
// content. A link to a file with that content holds it too.
func (pl *Plan) holds(path, rel string) bool {
	f := pl.Source.Files[rel]
	info, err := os.Lstat(path)
	if err != nil {
		return false
	}
	if link, isLink := strings.CutPrefix(f.Sum, "link:"); isLink {
		l, ok := fsutil.LinkTargetOf(path, info)
		return ok && pl.sameLink(path, l, rel, link)
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		if info, err = os.Stat(path); err != nil {
			return false
		}
	}
	if !info.Mode().IsRegular() || info.Size() != f.Size {
		return false
	}
	sum, err := hashFile(path)
	return err == nil && sum == f.Sum
}

// sameLink reports whether l, the target of the link at path, points where
// a copy of ~/.claude's link rel (to link) does: Apply writes a link out of
// its entry as an absolute path (fsutil.PortableLink), and a Windows
// junction reads back as one.
func (pl *Plan) sameLink(path, l, rel, link string) bool {
	if l == link {
		return true
	}
	entry, _, _ := strings.Cut(rel, "/")
	want := fsutil.PortableLink(pl.Source.Path(rel), link, pl.Source.Entries[entry])
	abs := func(s string) string {
		if filepath.IsAbs(s) {
			return filepath.Clean(s)
		}
		return filepath.Join(filepath.Dir(path), s)
	}
	return abs(l) == abs(want)
}

// fileOp decides what rel does in target t; ok is false when nothing.
func (pl *Plan) fileOp(ti int, t Target, rel, entry string) (op Op, ok bool, err error) {
	src := pl.Source
	op = Op{Target: ti, Rel: rel}
	if r, err := filepath.EvalSymlinks(filepath.Join(t.Dir, entry)); err == nil && r == src.Entries[entry] {
		return op, false, nil // the target's entry is ~/.claude's own
	}
	target := filepath.Join(t.Dir, filepath.FromSlash(rel))
	op.New = !fsutil.Exists(filepath.Join(t.Dir, filepath.FromSlash(unitOf(rel))))
	from := src.Path(rel)
	f := src.Files[rel]
	info, err := os.Lstat(target)
	if err != nil {
		if part, ok := blocked(t.Dir, rel); ok {
			op.Kind, op.stays = Keep, part // a file where ~/.claude has a folder: left as it is
			return op, true, nil
		}
	}
	if registry, ok := jsonFiles[rel]; ok && !strings.HasPrefix(f.Sum, "link:") {
		return pl.jsonOp(op, t, from, target, registry)
	}
	switch {
	case errors.Is(err, fs.ErrNotExist):
		op.Kind = Copy
		return op, true, nil
	case err != nil:
		return op, false, err
	}
	if strings.HasPrefix(f.Sum, "link:") {
		if l, isLink := fsutil.LinkTargetOf(target, info); isLink && pl.sameLink(target, l, rel, strings.TrimPrefix(f.Sum, "link:")) {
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
	}
	return op, true, nil
}

// jsonOp plans a settings file or plugin registry key by key (keyed).
// ~/.claude's copy must be JSON, or there is nothing to copy. A settings
// file the target lacks is copied; one it still has whole as ccam last saw
// it is replaced. Otherwise each key of ~/.claude's copy that the target
// does not have as it is:
//   - is added when the target lacks it, unless ccam saw it last time (the
//     accounts removed it, or never had it);
//   - replaces the target's when that is as ccam last saw it;
//   - else stays as the target has it; a settings key is merged into, the
//     target's values winning.
//
// A registry's paths are pointed at the target's plugins folder first.
func (pl *Plan) jsonOp(op Op, t Target, from, target string, registry bool) (Op, bool, error) {
	src := pl.Source
	mine, err := os.ReadFile(from)
	if err != nil {
		return op, false, err
	}
	var dirs []string
	if registry {
		dir := filepath.Join(t.Dir, "plugins")
		dirs = []string{dir}
		if mine, err = share.MergedRegistry(mine, []byte("{}"), dir, src.pluginDirs()...); err != nil {
			return op, false, nil
		}
	} else if !json.Valid(mine) {
		return op, false, nil
	}
	cur, err := os.ReadFile(target)
	switch {
	case errors.Is(err, fs.ErrNotExist) && !registry:
		op.Kind = Copy
		return op, true, nil
	case errors.Is(err, fs.ErrNotExist):
		cur = []byte("{}")
	case err != nil:
		op.Kind = Keep // a folder, say: left as it is
		return op, true, nil
	}
	var doc, ours any
	if json.Unmarshal(cur, &doc) != nil {
		op.Kind = Keep
		return op, true, nil
	}
	if sameJSON(mine, cur) {
		return op, false, nil
	}
	if old, seen := pl.Last.file(op.Rel); seen && !registry {
		if sum, err := hashFile(target); err == nil && sum == old.Sum {
			op.Kind, op.adds = Overwrite, changedKeys(cur, mine)
			return op, true, nil
		}
	}
	_ = json.Unmarshal(mine, &ours)
	theirs, ok := keyed(op.Rel, doc)
	add, ok2 := keyed(op.Rel, ours)
	if !ok || !ok2 {
		op.Kind = Keep
		return op, true, nil
	}
	last := pl.Last.keys(op.Rel)
	changed, kept := false, false
	for _, k := range slices.Sorted(maps.Keys(add)) {
		v := add[k]
		tv, has := theirs[k]
		tsum := ""
		if has {
			tsum = keySum(tv, dirs...)
		}
		lsum, seen := last[k]
		switch {
		case has && tsum == keySum(v, dirs...):
		case !has && seen: // the accounts removed it, or never had it
		case !has, tsum == lsum:
			theirs[k], changed = v, true
		case registry:
			kept = true
		default:
			if merged := mergeInto(tv, v); reflect.DeepEqual(merged, tv) {
				kept = true
			} else {
				theirs[k], changed = merged, true
			}
		}
	}
	switch {
	case !changed && kept:
		op.Kind = Keep
		return op, true, nil
	case !changed:
		return op, false, nil
	}
	if op.Rel == installed {
		// The registry's own fields ("version") come along when missing.
		top, all := doc.(map[string]any), ours.(map[string]any)
		for k, v := range all {
			if _, has := top[k]; !has {
				top[k] = v
			}
		}
	}
	data, err := fsutil.MarshalJSON(doc)
	if err != nil {
		return op, false, err
	}
	op.Kind, op.data, op.adds = MergeJSON, data, changedKeys(cur, data)
	if registry {
		op.Kind = MergeRegistry
	}
	return op, true, nil
}

func (s *Seen) keys(rel string) map[string]string {
	if s == nil {
		return nil
	}
	return s.Keys[rel]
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
	for _, name := range slices.Sorted(maps.Keys(pl.Source.MCP)) {
		if last, _ := pl.Last.mcp(name); last == pl.Source.MCPSums[name] {
			continue
		}
		kind, ok := pl.mcpKind(name, current)
		if !ok {
			continue
		}
		if t.Running && (kind == MCPAdd || kind == MCPReplace) {
			kind = MCPHeld
		}
		pl.MCP = append(pl.MCP, MCPOp{Target: ti, Name: name, Kind: kind})
	}
	return nil
}

// mcpKind is what server name, changed since ccam last looked, does in a
// target whose servers are current; ok is false when the target has it
// already.
func (pl *Plan) mcpKind(name string, current map[string]json.RawMessage) (MCPKind, bool) {
	def := pl.Source.MCP[name]
	last, _ := pl.Last.mcp(name)
	cur, has := current[name]
	switch {
	case !has:
		return MCPAdd, true
	case mcp.SameDef(cur, def):
		return 0, false
	case last != "" && mcp.DefHash(cur) == last:
		return MCPReplace, true
	}
	return MCPKeep, true
}

// unitOf is the folder of rel that is one thing: a plugin
// (plugins/cache/<marketplace>/<plugin>), a marketplace
// (plugins/marketplaces/<name>), else rel up to its second component
// ("skills/alpha" of "skills/alpha/SKILL.md").
func unitOf(rel string) string {
	parts := strings.Split(rel, "/")
	n := 2
	if len(parts) > 2 && parts[0] == "plugins" {
		switch parts[1] {
		case "cache":
			n = 4
		case "marketplaces":
			n = 3
		}
	}
	return strings.Join(parts[:min(n, len(parts))], "/")
}

// unitName is how the dashboard names rel's unit: its last component, and
// "<name> marketplace" for a marketplace.
func unitName(rel string) string {
	unit := unitOf(rel)
	name := unit[strings.LastIndex(unit, "/")+1:]
	if marketplace(rel) {
		name += " marketplace"
	}
	return name
}

// marketplace reports whether rel is in a marketplace's folder.
func marketplace(rel string) bool {
	return strings.HasPrefix(rel, "plugins/marketplaces/") && strings.Count(rel, "/") >= 3
}

// blocked returns what stands in dir where rel needs a folder: a file named
// like a folder of ~/.claude, or a link to nothing.
func blocked(dir, rel string) (string, bool) {
	parts := strings.Split(rel, "/")
	for i := 1; i < len(parts); i++ {
		part := strings.Join(parts[:i], "/")
		path := filepath.Join(dir, filepath.FromSlash(part))
		info, err := os.Stat(path)
		if err != nil {
			_, err := os.Lstat(path)
			return part, err == nil
		}
		if !info.IsDir() {
			return part, true
		}
	}
	return "", false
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
	kept, keptServers := map[string]bool{}, map[string]bool{}
	byEntry := map[string][]Op{}
	for _, op := range pl.Ops {
		if op.Kind == Keep {
			if op.stays != "" {
				kept[op.stays] = true
			}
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
		case MCPKeep:
			keptServers[m.Name] = true
		}
	}
	if text := newUpdated(added, updated); text != "" {
		out = append(out, Line{"MCP servers", text})
	}
	if len(kept)+len(keptServers) > 0 {
		out = append(out, Line{"", KeptText(len(kept), len(keptServers))})
	}
	return out
}

func folderText(ops []Op) string {
	var added, updated []string
	for _, op := range ops {
		name := unitName(op.Rel)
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

// KeptText says how many files and MCP servers stay as the accounts have
// them.
func KeptText(files, servers int) string {
	var parts []string
	for _, c := range []struct {
		n    int
		what string
	}{{files, "file"}, {servers, "MCP server"}} {
		switch {
		case c.n == 1:
			parts = append(parts, "1 "+c.what)
		case c.n > 1:
			parts = append(parts, fmt.Sprintf("%d %ss", c.n, c.what))
		}
	}
	if files+servers == 1 {
		return parts[0] + " differs in the accounts and stays as it is"
	}
	return strings.Join(parts, " and ") + " differ in the accounts and stay as they are"
}
