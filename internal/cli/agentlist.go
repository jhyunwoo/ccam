package cli

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/jhyunwoo/ccam/internal/clean"
	"github.com/jhyunwoo/ccam/internal/fsutil"
	"github.com/jhyunwoo/ccam/internal/lock"
)

// agentListWindow is how far back ccam agent --list looks when no session is
// named; an agent that is still running is listed whatever its age.
const agentListWindow = 24 * time.Hour

// agentCallersMin is how many records a list has to have read anew before it
// writes the callers file again: reading fewer costs less than writing it.
const agentCallersMin = 64

// agentCallersPath is the callers file: which session called each agent, so
// that the list of one session's agents opens only their records.
func agentCallersPath(e *env) string { return filepath.Join(agentDir(e), "callers") }

// agentCaller is what the callers file keeps of one record.
type agentCaller struct {
	Mod     int64  `json:"mod"`     // when the record was written, in Unix nanoseconds
	Session string `json:"session"` // its caller_session
}

// agentListEntry is one agent conversation as ccam agent --list --json
// prints it.
type agentListEntry struct {
	SessionID     string `json:"session_id"`
	Account       string `json:"account"`
	Caller        string `json:"caller"`
	CallerSession string `json:"caller_session"`
	Title         string `json:"title"`
	Cwd           string `json:"cwd"`
	State         string `json:"state"`
	MovedTo       string `json:"moved_to"`
	Follows       string `json:"follows"`
	Pane          string `json:"pane"`       // the herdr pane an interactive agent runs in, "" for none
	StartedAt     string `json:"started_at"` // RFC 3339, UTC
	EndedAt       string `json:"ended_at"`   // "" while running or waiting
}

// agentListMarks is what ccam agent --list --json --marks prints.
type agentListMarks struct {
	Marks  string           `json:"marks"` // agentMarksDir
	Agents []agentListEntry `json:"agents"`
}

// runAgentList is ccam agent --list: the list as JSON (with marks, together
// with where the marks are), or as a table.
func runAgentList(e *env, sessions []string, asJSON, marks bool) error {
	list, err := listAgentRecords(e, sessions, clock())
	if err != nil {
		return err
	}
	if asJSON {
		if list == nil {
			list = []agentListEntry{}
		}
		var out any = list
		if marks {
			out = agentListMarks{agentMarksDir(e), list}
		}
		data, _ := json.MarshalIndent(out, "", "  ")
		e.printf("%s\n", data)
		return nil
	}
	printAgentList(e, list, len(sessions) > 0)
	return nil
}

// listAgentRecords reads the records in state/agent, newest first. Without
// sessions it keeps those started in the last agentListWindow and those still
// running; with sessions, every record of an agent that Claude Code session
// (caller_session) called. The ccam-agents plugin of every open session asks
// for that, an older one every few seconds, so a record the callers file has under another session is not
// opened unless it was written since.
func listAgentRecords(e *env, sessions []string, now time.Time) ([]agentListEntry, error) {
	files, err := os.ReadDir(agentDir(e))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	type found struct {
		agentListEntry
		at time.Time
	}
	var known map[string]agentCaller
	callers, learned := map[string]agentCaller{}, 0
	if len(sessions) > 0 {
		// Without a readable file every record is opened, as the first time.
		if data, err := os.ReadFile(agentCallersPath(e)); err == nil {
			_ = json.Unmarshal(data, &known)
		}
	}
	var got []found
	for _, f := range files {
		id, ok := strings.CutSuffix(f.Name(), ".json")
		if !ok || !sessionID(id) {
			continue
		}
		var mod int64 // taken before the record is read: a write in between shows next time
		if len(sessions) > 0 {
			info, err := f.Info()
			if err != nil {
				continue
			}
			mod = info.ModTime().UnixNano()
			if c, ok := known[id]; ok && c.Mod == mod {
				callers[id] = c
				if !slices.Contains(sessions, c.Session) {
					continue
				}
			}
		}
		data, err := os.ReadFile(filepath.Join(agentDir(e), f.Name()))
		if err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, fs.ErrPermission) {
			return nil, err // no file handle to spare: a list without it would be taken for the whole
		}
		var rec agentRecord
		if err != nil || json.Unmarshal(data, &rec) != nil {
			continue
		}
		if len(sessions) > 0 {
			if _, ok := callers[id]; !ok {
				callers[id] = agentCaller{mod, rec.CallerSession}
				learned++
			}
			if !slices.Contains(sessions, rec.CallerSession) {
				continue
			}
		}
		state, live := agentStateOf(e, id, rec.State)
		if len(sessions) == 0 && !live && now.Sub(rec.At) > agentListWindow {
			continue
		}
		ent := agentListEntry{
			SessionID: id, Account: rec.Account, Caller: rec.Caller, CallerSession: rec.CallerSession,
			Title: rec.Title, Cwd: rec.Cwd, State: state, MovedTo: rec.MovedTo, Follows: rec.Follows,
			Pane: rec.Pane, StartedAt: rec.At.UTC().Format(time.RFC3339),
		}
		if !rec.Ended.IsZero() {
			ent.EndedAt = rec.Ended.UTC().Format(time.RFC3339)
		}
		got = append(got, found{ent, rec.At})
	}
	if learned >= agentCallersMin && !e.dryRun {
		data, _ := json.Marshal(callers)
		_ = fsutil.AtomicWrite(agentCallersPath(e), data, 0o600) // unwritten, the next list opens them again
	}
	slices.SortStableFunc(got, func(a, b found) int { return b.at.Compare(a.at) })
	var list []agentListEntry
	for _, g := range got {
		list = append(list, g.agentListEntry)
	}
	return list, nil
}

// agentStateOf is how conversation id stands: what its record says once it
// has ended, else running or waiting while its run holds the lock, and
// stopped when that run is gone (it was killed). live reports a run that
// still holds the lock.
func agentStateOf(e *env, id, stored string) (state string, live bool) {
	switch stored {
	case agentDone, agentFailed, agentMoved, agentStopped:
		return stored, false
	}
	// Probing a lock file that is not there would create it.
	if _, err := os.Stat(agentLockPath(e, id)); err != nil {
		return agentStopped, false
	}
	lk, err := lock.TryFlock(agentLockPath(e, id))
	switch {
	case err == nil:
		lk.Unlock() // the file stays for the 30-day prune
	case !errors.Is(err, fs.ErrPermission): // held, or it cannot be told now
		return cmp.Or(stored, agentRunning), true
	}
	return agentStopped, false
}

// printAgentList prints list as a table; bySession says it was asked for
// named sessions, which changes what an empty list says.
func printAgentList(e *env, list []agentListEntry, bySession bool) {
	if len(list) == 0 {
		if bySession {
			e.printf("No agents for this session.\n")
		} else {
			e.printf("No agents in the last 24 hours.\n")
		}
		return
	}
	now := clock()
	tw := tabwriter.NewWriter(e.stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "Account\tState\tStarted\tTask")
	for _, a := range list {
		started := "-"
		if at, err := time.Parse(time.RFC3339, a.StartedAt); err == nil {
			started = Ago(now.Sub(at))
		}
		// A title is the person's or a model's text.
		task := cmp.Or(clean.Text(a.Title), "-")
		if a.State == agentMoved && a.MovedTo != "" {
			task += " → " + clean.Text(a.MovedTo)
		}
		state := a.State
		if a.Pane != "" {
			state += " pane " + clean.Text(a.Pane)
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", clean.Text(a.Account), state, started, task)
	}
	_ = tw.Flush()
}
