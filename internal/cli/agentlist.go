package cli

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/jhyunwoo/ccam/internal/clean"
	"github.com/jhyunwoo/ccam/internal/lock"
)

// agentListWindow is how far back ccam agent --list looks when no session is
// named; an agent that is still running is listed whatever its age.
const agentListWindow = 24 * time.Hour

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

// runAgentList is ccam agent --list: the list as JSON, or as a table.
func runAgentList(e *env, sessions []string, asJSON bool) error {
	list, err := listAgentRecords(e, sessions, clock())
	if err != nil {
		return err
	}
	if asJSON {
		if list == nil {
			list = []agentListEntry{}
		}
		data, _ := json.MarshalIndent(list, "", "  ")
		e.printf("%s\n", data)
		return nil
	}
	printAgentList(e, list, len(sessions) > 0)
	return nil
}

// listAgentRecords reads the records in state/agent, newest first. Without
// sessions it keeps those started in the last agentListWindow and those still
// running; with sessions, every record of an agent that Claude Code session
// (caller_session) called.
func listAgentRecords(e *env, sessions []string, now time.Time) ([]agentListEntry, error) {
	files, err := os.ReadDir(agentDir(e))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	type found struct {
		agentListEntry
		at time.Time
	}
	var got []found
	for _, f := range files {
		id, ok := strings.CutSuffix(f.Name(), ".json")
		if !ok || !sessionID(id) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(agentDir(e), f.Name()))
		var rec agentRecord
		if err != nil || json.Unmarshal(data, &rec) != nil {
			continue
		}
		if len(sessions) > 0 && !slices.Contains(sessions, rec.CallerSession) {
			continue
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
	// Probing a lock file that is not there would create it, and listing
	// must not write anything.
	if _, err := os.Stat(agentLockPath(e, id)); err != nil {
		return agentStopped, false
	}
	lk, err := lock.TryFlock(agentLockPath(e, id))
	switch {
	case errors.Is(err, lock.ErrBusy):
		return cmp.Or(stored, agentRunning), true
	case err == nil:
		lk.Unlock() // the file stays for the 30-day prune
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
