package share

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Leak reports, as an error, that sharing path would take a login along.
// path is an entry of the Claude Code folder owner (Layout names it), so
// its own name is never one of Never; but a link under a shareable name can
// lead to a Never file, or to a folder that holds one, and would put the
// login into the group as that name's content:
//
//	CLAUDE.md -> .credentials.json   the token, sent as memory by every member
//	skills -> .                      the whole account folder
//	agents/x.md -> ../.credentials.json
//	settings.json, a hard link to .credentials.json
//
// Such a link can be in a folder before its owner logs in (a dotfiles
// repository, an archive), so it is refused wherever it is found.
func Leak(owner, path string) error {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil // missing, or a link to nothing: there is nothing to take
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return nil
	}
	l := leak{entry: path}
	if real, err := filepath.EvalSymlinks(owner); err == nil {
		l.owner = real
	}
	for name := range Never {
		if s, err := os.Stat(filepath.Join(owner, name)); err == nil {
			l.logins = append(l.logins, s)
		}
	}
	// Whether path itself is a link: its folder may be reached through one.
	linked := true
	if parent, err := filepath.EvalSymlinks(filepath.Dir(path)); err == nil {
		linked = filepath.Join(parent, filepath.Base(path)) != resolved
	}
	if err := l.check(path, resolved, info, linked); err != nil || !info.IsDir() {
		return err
	}
	return filepath.WalkDir(resolved, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil // what cannot be read is not copied either
		}
		// The walk starts in a real folder and follows no link, so a
		// regular file is itself: only a hard link makes it a login. Its
		// own lstat, not the folder entry's info: on Windows file systems
		// without object ids an entry has no file id to compare.
		if d.Type().IsRegular() {
			info, err := os.Lstat(p)
			if err != nil {
				return nil
			}
			return l.check(p, p, info, false)
		}
		// A link is copied as a link and still leads there from the group;
		// a hard link is the file itself under another name.
		target, err := filepath.EvalSymlinks(p)
		if err != nil {
			return nil
		}
		info, err := os.Stat(target)
		if err != nil {
			return nil
		}
		return l.check(p, target, info, p != target)
	})
}

type leak struct {
	entry  string        // the entry being shared
	owner  string        // the account's folder, links resolved
	logins []os.FileInfo // its Never files
}

// check is Leak for one path, which resolves to target (info); linked
// says whether path is a link.
func (l leak) check(path, target string, info os.FileInfo, linked bool) error {
	bad := linked && Never[filepath.Base(target)]
	for _, login := range l.logins {
		bad = bad || os.SameFile(info, login)
	}
	if info.IsDir() {
		// The account's folder or one above it, or another folder that
		// holds a login of its own.
		bad = l.owner != "" && (target == l.owner || strings.HasPrefix(l.owner, strings.TrimSuffix(target, string(filepath.Separator))+string(filepath.Separator)))
		for name := range Never {
			if _, err := os.Lstat(filepath.Join(target, name)); linked && err == nil {
				bad = true
			}
		}
	}
	if !bad {
		return nil
	}
	if path == l.entry {
		return fmt.Errorf("%s leads to %s, which holds a login, and a login is never shared. Remove %s (or replace it with a real file) and run the command again", path, target, path)
	}
	return fmt.Errorf("%s leads to %s, which holds a login, and a login is never shared. Remove %s and run the command again", path, target, path)
}
