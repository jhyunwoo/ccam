package tokens

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jhyunwoo/ccam/internal/fsutil"
)

// A move is ccam continuing a conversation under its session id as another
// account (ccam next --continue with a shared history, by hand or as the
// relay's hop), or starting a copy of one as another account (ccam agent).
// Claude Code's owner rows do not show it: they keep naming the account the
// session started as. ccam notes each move in <dir>/<session id>, a line
// "<Unix milliseconds> <account>" per move, and Read goes by them.
type move struct {
	at      time.Time
	account string
}

// movesKeep is how long the moves of a conversation are kept after its
// last one.
const movesKeep = 180 * 24 * time.Hour

// RecordMove notes that account runs the conversation session from at on,
// and drops the notes of conversations not moved for movesKeep.
func RecordMove(dir, session, account string, at time.Time) error {
	if !fileName(session) {
		return fmt.Errorf("no session id: %q", session)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	entries, _ := os.ReadDir(dir)
	for _, ent := range entries {
		if info, err := ent.Info(); err == nil && !ent.IsDir() && at.Sub(info.ModTime()) > movesKeep {
			_ = os.Remove(filepath.Join(dir, ent.Name()))
		}
	}
	f, err := os.OpenFile(filepath.Join(dir, session), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(f, "%d %s\n", at.UnixMilli(), account)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// RenameAccount makes the moves to account from in dir moves to account to:
// a renamed account's new name, or Unknown for a removed one, whose
// requests then count for nobody else.
func RenameAccount(dir, from, to string) {
	entries, _ := os.ReadDir(dir)
	for _, ent := range entries {
		path := filepath.Join(dir, ent.Name())
		data, err := os.ReadFile(path)
		if err != nil || ent.IsDir() {
			continue
		}
		lines := bytes.Split(data, []byte("\n"))
		changed := false
		for i, l := range lines {
			if at, account, ok := strings.Cut(string(l), " "); ok && account == from {
				lines[i], changed = []byte(at+" "+to), true
			}
		}
		if changed {
			_ = fsutil.AtomicWrite(path, bytes.Join(lines, []byte("\n")), 0o600)
		}
	}
}

// readMoves is the moves of the conversation session noted in dir, oldest
// first.
func readMoves(dir, session string) []move {
	if dir == "" || !fileName(session) {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(dir, session))
	if err != nil {
		return nil
	}
	var out []move
	for _, l := range strings.Split(string(data), "\n") {
		at, account, ok := strings.Cut(l, " ")
		ms, err := strconv.ParseInt(at, 10, 64)
		if ok && err == nil && account != "" {
			out = append(out, move{time.UnixMilli(ms), account})
		}
	}
	slices.SortStableFunc(out, func(a, b move) int { return a.at.Compare(b.at) })
	return out
}

// fileName reports whether a session id can name a file in the moves
// folder: the letters, digits, - and _ of Claude Code's ids.
func fileName(session string) bool {
	if session == "" || len(session) > 64 {
		return false
	}
	for _, c := range session {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}
