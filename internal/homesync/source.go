// Package homesync finds what plain Claude Code's ~/.claude (and
// ~/.claude.json) gained since ccam last looked, and copies it into every
// account: into each group that shares the item and into the folder of
// each account that gets it from no group. The dashboard asks first.
//
// ~/.claude and ~/.claude.json are only read. Only share.Layout paths of
// the settings, memory and extensions items are considered, and the user
// MCP servers; .credentials.json, .claude.json and skills/synced are never
// copied.
package homesync

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/jhyunwoo/ccam/internal/fsutil"
	"github.com/jhyunwoo/ccam/internal/mcp"
	"github.com/jhyunwoo/ccam/internal/migrate"
	"github.com/jhyunwoo/ccam/internal/paths"
	"github.com/jhyunwoo/ccam/internal/share"
)

// Items are the share items homesync copies, in display order.
var Items = []string{"mcp", "settings", "memory", "extensions"}

// synced is where Claude Code keeps the skills it syncs from claude.ai, per
// account: never copied.
const synced = "skills/synced"

// junk are files the file manager leaves in folders: never copied.
var junk = map[string]bool{".DS_Store": true}

// File is one file (or symlink) under ~/.claude.
type File struct {
	Size int64  `json:"size"`
	Mod  int64  `json:"mod"` // modification time, Unix nanoseconds
	Sum  string `json:"sum"` // sha256 of the content, hex; "link:<target>" for a symlink
}

// Seen is what ccam last saw of ~/.claude (state/claude-home.json).
type Seen struct {
	// Files are keyed by their slash-separated path relative to ~/.claude.
	Files map[string]File `json:"files"`
	// MCP maps each user MCP server to mcp.DefHash of its definition.
	MCP map[string]string `json:"mcp"`
	// Keys holds, for each of jsonFiles, a sum of each key's value
	// (keySum), so a key the accounts changed or removed is told apart.
	Keys map[string]map[string]string `json:"keys,omitempty"`
}

// SeenPath is where the record of what ccam saw is kept.
func SeenPath(p paths.Paths) string { return filepath.Join(p.State, "claude-home.json") }

// LoadSeen reads the record; nil, nil when there is none yet.
func LoadSeen(path string) (*Seen, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	s := &Seen{}
	if err := json.Unmarshal(data, s); err != nil {
		return nil, fmt.Errorf("could not read %s: %w", path, err)
	}
	if s.Files == nil {
		s.Files = map[string]File{}
	}
	if s.MCP == nil {
		s.MCP = map[string]string{}
	}
	return s, nil
}

// Save writes the record.
func (s *Seen) Save(path string) error {
	data, err := fsutil.MarshalJSON(s)
	if err != nil {
		return err
	}
	return fsutil.AtomicWrite(path, data, 0o600)
}

// Source is ~/.claude as it is now.
type Source struct {
	Dir   string          // ~/.claude
	Files map[string]File // as Seen.Files
	// MCP are the user MCP servers of the .claude.json that belongs to Dir.
	MCP     map[string]json.RawMessage
	MCPSums map[string]string // mcp.DefHash of each
	// Keys are as Seen.Keys, for the jsonFiles that are JSON objects.
	Keys map[string]map[string]string
	// Entries maps each share.Layout name present in Dir to the path it
	// resolves to.
	Entries map[string]string
}

// pluginDirs are the paths ~/.claude's plugin registries name its plugins
// folder by.
func (s *Source) pluginDirs() []string {
	return []string{filepath.Join(s.Dir, "plugins"), s.Entries["plugins"]}
}

// Path is the file rel (a key of Files) is read from.
func (s *Source) Path(rel string) string {
	entry, rest, _ := strings.Cut(rel, "/")
	return filepath.Join(s.Entries[entry], filepath.FromSlash(rest))
}

// Read reads home's ~/.claude and the user MCP servers of its .claude.json
// (migrate.ClaudeJSON). A file whose size and modification time are those
// last saw keeps last's sum; the others are hashed. A missing ~/.claude is
// an empty Source. Like ccam migrate, it refuses a link that would take a
// login along (share.Leak).
func Read(home string, last *Seen) (*Source, error) {
	dir := filepath.Join(home, ".claude")
	src := &Source{Dir: dir, Files: map[string]File{}, MCP: map[string]json.RawMessage{}, MCPSums: map[string]string{}, Entries: map[string]string{},
		Keys: map[string]map[string]string{}}
	for _, item := range Items {
		for _, e := range share.Layout[item] {
			if err := src.readEntry(e, last); err != nil {
				return nil, err
			}
		}
	}
	for rel, registry := range jsonFiles {
		f, ok := src.Files[rel]
		if !ok || strings.HasPrefix(f.Sum, "link:") {
			continue
		}
		data, err := os.ReadFile(src.Path(rel))
		if err != nil {
			return nil, err
		}
		var dirs []string
		if registry {
			dirs = src.pluginDirs()
		}
		if sums := keySums(rel, data, dirs...); sums != nil {
			src.Keys[rel] = sums
		}
	}
	if from := migrate.ClaudeJSON(dir, home); from != "" {
		servers, err := mcp.LocalServers(filepath.Dir(from))
		if err != nil {
			return nil, fmt.Errorf("could not read the MCP servers of %s: %w", from, err)
		}
		for n, def := range servers {
			src.MCP[n], src.MCPSums[n] = def, mcp.DefHash(def)
		}
	}
	return src, nil
}

func (s *Source) readEntry(e share.Entry, last *Seen) error {
	path := filepath.Join(s.Dir, e.Name)
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil // missing, or a link to nothing
	}
	info, err := os.Stat(resolved)
	// Neither a folder nor a regular file (a pipe, a device) is nothing to copy.
	if err != nil || info.IsDir() != e.Dir || !e.Dir && !info.Mode().IsRegular() {
		return nil
	}
	if err := share.Leak(s.Dir, path); err != nil {
		return err
	}
	s.Entries[e.Name] = resolved
	if !e.Dir {
		return s.record(e.Name, resolved, info, last)
	}
	return filepath.WalkDir(resolved, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		r, _ := filepath.Rel(resolved, p)
		rel := e.Name + "/" + filepath.ToSlash(r)
		switch {
		case d.IsDir() && rel == synced:
			return filepath.SkipDir
		case d.IsDir() || share.Never[d.Name()] || junk[d.Name()]:
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if fsutil.IsLink(p, d) {
			target, err := os.Readlink(p)
			if err != nil {
				return err
			}
			s.Files[rel] = File{Size: info.Size(), Mod: info.ModTime().UnixNano(), Sum: "link:" + target}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil // a pipe, socket or device: opening one may never return
		}
		return s.record(rel, p, info, last)
	})
}

func (s *Source) record(rel, path string, info fs.FileInfo, last *Seen) error {
	f := File{Size: info.Size(), Mod: info.ModTime().UnixNano()}
	if last != nil {
		if old, ok := last.Files[rel]; ok && old.Size == f.Size && old.Mod == f.Mod && !strings.HasPrefix(old.Sum, "link:") {
			f.Sum = old.Sum
			s.Files[rel] = f
			return nil
		}
	}
	sum, err := hashFile(path)
	if err != nil {
		return err
	}
	f.Sum = sum
	s.Files[rel] = f
	return nil
}

// hashFile is the hex sha256 of a file's content.
func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
