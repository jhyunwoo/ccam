package cli

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/jhyunwoo/ccam/internal/clean"
	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/fsutil"
	"github.com/jhyunwoo/ccam/internal/handoff"
	"github.com/jhyunwoo/ccam/internal/launcher"
	"github.com/jhyunwoo/ccam/internal/lock"
	"github.com/jhyunwoo/ccam/internal/profile"
	tokencount "github.com/jhyunwoo/ccam/internal/tokens"
	"github.com/jhyunwoo/ccam/internal/transcript"
	"github.com/jhyunwoo/ccam/internal/usage"
)

// agentEnv marks the environment of a claude that ccam agent runs. It goes
// on to everything that claude starts, so an agent cannot start agents of
// its own: it loads the same plugin and skill, and could otherwise spread
// over every account.
const agentEnv = "CCAM_AGENT"

// agentKeep is how long a record of an agent's conversation is kept.
const agentKeep = 30 * 24 * time.Hour

// How an agent conversation stands. A record holds starting, waiting, done,
// failed, moved or stopped; a conversation that is running has no state yet,
// and holds its lock file (agentLockPath).
const (
	agentRunning  = "running"
	agentStarting = "starting" // in a pane, not yet working on the task
	agentWaiting  = "waiting"  // at its limit, waiting for an account to reset
	agentDone     = "done"
	agentFailed   = "failed"
	agentMoved    = "moved" // went on as another account
	agentStopped  = "stopped"
)

// agentTitleMax is how many characters of the task a record keeps as its title.
const agentTitleMax = 80

// agentRecord is what ccam keeps of each conversation an agent ran, in
// state/agent/<session id>.json: ccam agent --resume continues it from
// there, and ccam next --continue leaves it out.
type agentRecord struct {
	Account       string    `json:"account"`
	Cwd           string    `json:"cwd"`
	Transcript    string    `json:"transcript"`
	Caller        string    `json:"caller,omitempty"`         // the account that ran ccam agent
	Title         string    `json:"title,omitempty"`          // the first line of the task
	CallerSession string    `json:"caller_session,omitempty"` // the Claude Code session that ran ccam agent
	State         string    `json:"state,omitempty"`          // how it stands, see agentDone and the others
	MovedTo       string    `json:"moved_to,omitempty"`       // the account it went on as, when moved
	Follows       string    `json:"follows,omitempty"`        // the session id of the run it goes on from
	Pane          string    `json:"pane,omitempty"`           // the herdr pane an interactive agent runs in
	PID           int       `json:"pid,omitempty"`            // the ccam process in that pane
	ClaudePID     int       `json:"claude_pid,omitempty"`     // the claude process it runs
	At            time.Time `json:"at"`
	Ended         time.Time `json:"ended,omitzero"`
}

// agentOutput is what --json prints.
type agentOutput struct {
	Account   string   `json:"account"`
	SessionID string   `json:"session_id"`
	Result    string   `json:"result"`
	IsError   bool     `json:"is_error"`
	Accounts  []string `json:"accounts"`       // every account the task ran as, in order
	Pane      string   `json:"pane,omitempty"` // the herdr pane it ran in (--pane)
}

func agentCmd(e *env) *cobra.Command {
	var asJSON, list, pane, marks bool
	var model, resume, inPane string
	var sessions []string
	var choice choiceFlags
	cmd := &cobra.Command{
		Use:   "agent [--pane] [--model <model>] [--resume <id>] [--json] [--] <task> | ccam agent --list [--session <id>] [--json]",
		Short: "Run a task as another account, so it uses that account's usage",
		Long: "Runs the task with claude -p in this folder as another logged-in account and prints\n" +
			"Claude's last reply. Claude Code calls it like a subagent that uses another account's\n" +
			"usage, so one task can go on longer than the current account's limits allow.\n\n" +
			"It never runs as the account it is called from (CCAM_PROFILE in a session ccam started,\n" +
			"else the account of this folder; --pane below is the exception), nor as another folder\n" +
			"of that Claude account, and it stays among that account's Team or Enterprise\n" +
			"organization, or personal plans (--cross-org also takes the others). It picks by usage\n" +
			"as `ccam pick` does, and agents started together get different accounts. The agent\n" +
			"works in the permission mode and effort of the session that calls it, never more: run\n" +
			"from a terminal, Claude Code's default mode applies. When the agent's account reaches\n" +
			"its usage limit, its conversation goes on as another account. With no account to run\n" +
			"as, ccam exits with code 75; --wait waits for one to reset.\n\n" +
			"The task comes from the arguments, or from standard input when there are none.\n" +
			"stderr names the agent's session; --resume <id> continues that conversation with a\n" +
			"follow-up task. An agent cannot start agents of its own.\n\n" +
			"--pane, from a Claude Code session in a herdr pane or a Herdr app terminal, runs the\n" +
			"agent as an interactive Claude Code in a new pane beside it (a new terminal in the\n" +
			"Herdr app) instead, where you can watch it and answer its permission prompts; it may\n" +
			"then run as the calling account too. ccam waits for the agent's turn to end, prints\n" +
			"its reply as above (--json adds the pane or terminal), and ends that Claude Code. A\n" +
			"herdr pane stays open, and --pane --resume continues in it; a Herdr app terminal is\n" +
			"removed after a finished run and kept after a failed or stopped one, and --pane\n" +
			"--resume opens a new one. On Windows the agent runs in the background.\n\n" +
			"--list shows the agents of the last 24 hours or still running instead (or, with\n" +
			"--session, those that Claude Code session called): account, state and task, as JSON\n" +
			"with --json.\n\n" +
			"Not to be confused with `ccam agents`, which lists sessions, and `ccam attach`.",
		Example: "  ccam agent \"find why TestParse fails and fix it; reply with what changed\"\n" +
			"  ccam agent --model opus -- \"-v breaks the parser: find out why\"\n" +
			"  ccam agent --resume 7f3c9a2e-… \"now add a test for it\"\n" +
			"  ccam agent --json < task.md\n" +
			"  ccam agent --pane --json < task.md\n" +
			"  ccam agent --list --session \"$CLAUDE_CODE_SESSION_ID\"",
		Args: func(cmd *cobra.Command, args []string) error {
			return spacedValue(cmd, args, "wait", DefaultWait)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if inPane != "" {
				if len(args) > 0 || cmd.Flags().NFlag() > 1 {
					return errors.New("--in-pane takes nothing else")
				}
				return runInPane(e, inPane)
			}
			if !list && len(sessions) > 0 {
				return errors.New("--session goes with --list")
			}
			if list {
				if pane {
					return errors.New("--pane does not go with --list")
				}
				if len(args) > 0 || resume != "" {
					return errors.New("--list takes no task and no --resume")
				}
				for _, id := range sessions {
					if !sessionID(id) {
						return fmt.Errorf("--session %q is not a session id", id)
					}
				}
				return runAgentList(e, sessions, asJSON, marks)
			}
			if os.Getenv(agentEnv) != "" {
				return errors.New("ccam agent runs inside an agent here, which cannot start agents of its own; do the task yourself")
			}
			var host paneHost
			if pane {
				if bin, callerPane, ok := herdrBin(); ok {
					host = herdrHost{bin, callerPane}
				} else if bin, _, ok := hcBin(); ok {
					host = hcHost{bin}
				} else {
					return codedError{2, "--pane needs herdr or the Herdr app: run ccam agent from a Claude Code session in a herdr pane or a Herdr app terminal"}
				}
				// Only killing it would end an interactive claude there.
				if runtime.GOOS == "windows" {
					fmt.Fprintln(e.stderr, "ccam: --pane is not supported on Windows; the agent runs in the background")
					pane = false
				}
			}
			task := strings.TrimSpace(strings.Join(args, " "))
			if task == "" && !isTerminal(e.stdin) {
				in, err := readInput(e.stdin, e.stderr, stdinWait)
				if err != nil {
					return err
				}
				task = strings.TrimSpace(string(in))
			}
			if task == "" {
				return errors.New("give the task as arguments or on standard input")
			}
			cfg, err := e.load()
			if err != nil {
				return err
			}
			p, err := choice.policy(cfg, nil)
			if err != nil {
				return err
			}
			p.Model = model
			wait, err := waitFor(choice.wait)
			if err != nil {
				return err
			}
			a := &agentRun{e: e, cfg: cfg, policy: p, wait: wait, org: newOrgs(e, cfg, choice.crossOrg), json: asJSON, pane: pane, host: host}
			a.caller = callerProfile(e, cfg)
			a.title = agentTitle(task)
			if id := os.Getenv("CLAUDE_CODE_SESSION_ID"); sessionID(id) {
				a.callerSession = id
			}
			var base []string
			if model != "" {
				base = append(base, "--model", model)
			}
			// The calling session's permission mode and effort, which a -p
			// run needs to use tools at all: nobody is there to allow them
			// (and a pane agent gets no more than a background one).
			// A mode ccam cannot tell, or one Claude Code would refuse, is
			// the default one, named so that the agent account's own
			// settings cannot give it more.
			mode := callerMode(e, a.caller)
			base, dropped := launcher.WithState(base, mode, os.Getenv("CLAUDE_EFFORT"))
			if mode == "" || len(dropped) > 0 {
				base = append(base, "--permission-mode", "default")
			}
			a.base = base
			if resume != "" {
				return a.resume(resume, task)
			}
			return a.start(task)
		},
	}
	cmd.Flags().StringVar(&model, "model", "", "the model the agent uses (its weekly limit counts too), e.g. opus")
	cmd.Flags().StringVar(&resume, "resume", "", "continue the conversation of an earlier agent (the session id it printed)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the account, session and reply (with --list, the agents) as JSON")
	cmd.Flags().BoolVar(&pane, "pane", false, "run the agent as an interactive Claude Code in a new herdr pane (a new terminal in the Herdr app) beside this one")
	cmd.Flags().BoolVar(&list, "list", false, "list the agents of the last 24 hours or still running: account, state and task")
	cmd.Flags().StringArrayVar(&sessions, "session", nil, "with --list, only the agents this Claude Code session called, whatever their age (repeatable)")
	cmd.Flags().BoolVar(&marks, "marks", false, "with --list --json, also say where the marks of changed agents are (used by the ccam-agents plugin)")
	_ = cmd.Flags().MarkHidden("marks")
	choice.add(cmd)
	// The entry that `ccam agent --pane` has the pane it opens run: typed into a
	// herdr pane, started by hc in a Herdr app terminal.
	cmd.Flags().StringVar(&inPane, "in-pane", "", "run the worker of this agent session in this herdr pane or Herdr app terminal (internal)")
	_ = cmd.Flags().MarkHidden("in-pane")
	return cmd
}

// agentRun is one ccam agent: who called it, how accounts are chosen, and
// the claude args every run of it shares.
type agentRun struct {
	e      *env
	cfg    *config.Config
	policy usage.Policy
	wait   time.Duration
	org    *orgs
	caller *config.Profile // nil when ccam agent knows of none
	base   []string        // claude args before the session's, shared by run (after -p) and runPane
	json   bool
	pane   bool     // the agent runs interactively in a herdr pane or a Herdr app terminal, and may run as the caller
	host   paneHost // the program the pane is in; set when pane is
	paneID string   // the pane it ran in, for --json

	title         string // what the records call the task
	callerSession string // the Claude Code session that ran ccam agent, "" for none
}

// agentTitle is the first line of task that says anything, cleaned for a
// terminal and cut to agentTitleMax characters.
func agentTitle(task string) string {
	for _, line := range strings.Split(task, "\n") {
		// clean.Text drops tabs, so they are spaces before it, and the
		// control character it drops may leave two spaces together.
		line = strings.Join(strings.Fields(clean.Text(strings.Join(strings.Fields(line), " "))), " ")
		if line == "" {
			continue
		}
		if r := []rune(line); len(r) > agentTitleMax {
			return string(r[:agentTitleMax]) + "…"
		}
		return line
	}
	return ""
}

// callerProfile is the account ccam agent is called from: the one of the
// session ccam started (CCAM_PROFILE), else the one whose folder the
// session runs on (CLAUDE_CONFIG_DIR, for a Claude Code started without
// ccam), else the one this folder starts.
func callerProfile(e *env, cfg *config.Config) *config.Profile {
	if name := os.Getenv("CCAM_PROFILE"); name != "" {
		if p, ok := cfg.Find(name); ok {
			return p
		}
	}
	if dir := os.Getenv("CLAUDE_CONFIG_DIR"); dir != "" {
		for i := range cfg.Profiles {
			if filepath.Clean(profile.Dir(e.paths, &cfg.Profiles[i])) == filepath.Clean(dir) {
				return &cfg.Profiles[i]
			}
		}
	}
	p, _ := launcher.HereProfile(cfg)
	return p
}

// callerMode is the permission mode of the Claude Code session that runs
// ccam agent (CLAUDE_CODE_SESSION_ID), read from its conversation in the
// caller's folder: under projects/ by its id, since the shell may have
// left the folder the session started in, and back as far as it takes, as
// the session may be deep in a long turn. "" when there is none; within a
// session ccam says so, as the agent then may not change anything.
func callerMode(e *env, caller *config.Profile) string {
	id := os.Getenv("CLAUDE_CODE_SESSION_ID")
	mode := ""
	if path := callerTranscript(e, caller, id); path != "" {
		mode = transcript.LastPermissionMode(path)
	}
	if mode == "" && id != "" {
		fmt.Fprintln(e.stderr, "ccam: could not tell this session's permission mode, so the agent runs in the default mode, where it may not edit files or run commands")
	}
	return mode
}

func callerTranscript(e *env, caller *config.Profile, id string) string {
	if caller == nil || !sessionID(id) {
		return ""
	}
	matches, _ := filepath.Glob(filepath.Join(profile.Dir(e.paths, caller), "projects", "*", id+".jsonl"))
	if len(matches) == 0 {
		return ""
	}
	return matches[0]
}

// sessionID reports whether id may name a conversation file: 1-64 of
// [A-Za-z0-9_-], so it cannot leave the folder it is looked up in.
func sessionID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	for _, c := range id {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}

// newSessionID makes a random (version 4) UUID, the form Claude Code's
// --session-id takes.
func newSessionID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// candidates are the accounts an agent may run as: logged in, not the
// caller unless the agent runs in a pane, fitting the caller (not its
// Claude account, its pool) and without auto off; off names those that
// only auto = false leaves out.
func (a *agentRun) candidates() (out []*config.Profile, off []string) {
	for i := range a.cfg.Profiles {
		prof := &a.cfg.Profiles[i]
		switch {
		case !a.pane && a.caller != nil && prof.Name == a.caller.Name:
		case !hasLogin(a.e, prof) || !a.org.fits(a.caller, prof):
		case prof.SkipAuto:
			off = append(off, prof.Name)
		default:
			out = append(out, prof)
		}
	}
	return out, off
}

// none is the message when no account may run the agent.
func (a *agentRun) none(msg string) string {
	if a.caller == nil {
		return msg
	}
	if !a.pane {
		msg += " other than " + a.caller.Name
	}
	return a.org.none(a.caller, msg)
}

// pick chooses the candidate with the most room, waiting for one as --wait
// says, and says why it was chosen.
func (a *agentRun) pick() (*config.Profile, string, error) {
	profs, off := a.candidates()
	if len(profs) == 0 {
		return nil, "", noRoom(noChoice("no account to run the agent as", off, a.none("no logged-in account to run the agent as")))
	}
	var picked *usage.Report
	prof, err := untilRoom(a.e, a.policy, a.wait, a.none("no account with known usage and headroom to run the agent as"), func() (*config.Profile, []*usage.Report, error) {
		prof, r, reports, err := pickOnce(a.e, a.cfg, profs, a.policy)
		picked = r
		return prof, reports, err
	})
	if err != nil {
		return nil, "", err
	}
	return prof, a.policy.Use(picked, clock()), nil
}

// start runs task in a new conversation as the account with the most room.
func (a *agentRun) start(task string) error {
	prof, why, err := a.pick()
	if err != nil {
		return err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	return a.run(prof, why, cwd, "", "", task)
}

// resume continues the conversation of the agent session id with task: as
// the account that ran it when that account may and has room, else as
// another, which Claude Code copies the conversation into. It runs in the
// folder that conversation belongs to.
func (a *agentRun) resume(id, task string) error {
	rec, ok := loadAgentRecord(a.e, id)
	if !ok {
		return fmt.Errorf("no agent conversation %s; ccam agent names its conversation on stderr when it starts and ends", id)
	}
	if _, err := os.Stat(rec.Transcript); err != nil {
		return fmt.Errorf("the conversation of agent %s is gone (%s)", id, rec.Transcript)
	}
	// A conversation stays in the organization it ran in, as a new one
	// stays in the caller's: resuming it copies it to the account that goes on.
	if ran, ok := a.cfg.Find(rec.Account); ok && a.caller != nil && !a.org.cross && !a.org.samePool(a.caller, ran) {
		return fmt.Errorf("agent %s ran as %s, outside %s's organization; --cross-org continues it from here", id, ran.Name, a.caller.Name)
	}
	if err := os.Chdir(rec.Cwd); err != nil {
		return fmt.Errorf("the folder of agent %s: %w", id, err)
	}
	var prof *config.Profile
	why := ""
	profs, _ := a.candidates()
	for _, p := range profs {
		if p.Name == rec.Account {
			if r := reportsOf(a.e, a.cfg, []*config.Profile{p}, usage.Options{}); !a.policy.Full(r[0]) {
				prof, why = p, a.policy.Use(r[0], clock())
			}
		}
	}
	if prof == nil {
		var err error
		if prof, why, err = a.pick(); err != nil {
			return err
		}
	}
	return a.run(prof, why, rec.Cwd, rec.Transcript, id, task)
}

// run runs claude -p as prof in cwd, in a new conversation, or in a copy of
// the conversation at from (--resume <file> --fork-session) when from is
// set; follows is the session id of the run that conversation is, recorded
// with each run. When the account reaches its usage limit, the conversation
// goes on the same way as another account, at most once per account. A pane
// agent runs in a herdr pane instead (runPane).
func (a *agentRun) run(prof *config.Profile, why, cwd, from, follows, task string) error {
	if a.pane {
		return a.runPane(prof, why, cwd, from, follows, task)
	}
	e := a.e
	tried := map[string]bool{}
	if a.caller != nil {
		tried[a.caller.Name] = true // never the caller, and only what fits it
	}
	var accounts []string
	left, waited := a.wait, false
	for {
		tried[prof.Name] = true
		accounts = append(accounts, prof.Name)
		id := newSessionID()
		args := append([]string{"-p", "--output-format", "json"}, a.base...)
		args = append(args, "--session-id", id)
		if from != "" {
			args = append(args, "--resume", from, "--fork-session")
		}
		args = append(args, "--", task)
		pl, err := launcher.Ready(e.paths, a.cfg, prof.Name, args, e.dryRun)
		if err != nil {
			return err
		}
		if e.dryRun {
			if err := pl.DryRun(e.stdout); err != nil {
				return err
			}
			fmt.Fprintf(e.stderr, "ccam: the agent would run as %s; at its usage limit, as another account\n", prof.Name)
			return nil
		}
		pl.Env = append(pl.Env, agentEnv+"=1")
		pl.PassInterrupt = true
		path := filepath.Join(transcript.ProjectDir(profile.Dir(e.paths, prof), cwd), id+".jsonl")
		rec := agentRecord{Account: prof.Name, Cwd: cwd, Transcript: path, Title: a.title, CallerSession: a.callerSession, Follows: follows, At: clock().UTC()}
		if a.caller != nil {
			rec.Caller = a.caller.Name
		}
		// The lock says the conversation is running; without one the
		// agent goes on all the same.
		lk, _ := lock.TryFlock(agentLockPath(e, id))
		if err := saveAgentRecord(e, id, rec); err != nil {
			pl.Done()
			releaseAgentLock(e, id, lk)
			return err
		}
		if from != "" {
			noteAgentMove(e, id, prof)
		}
		if why != "" {
			fmt.Fprintf(e.stderr, "ccam: agent runs as %s (%s); session %s\n", prof.Name, why, id)
		} else {
			fmt.Fprintf(e.stderr, "ccam: agent runs as %s; session %s\n", prof.Name, id)
		}
		start := clock()
		var out bytes.Buffer
		errTail := &tail{max: 64 << 10}
		code, err := pl.Run(e.paths, bytes.NewReader(nil), &out, io.MultiWriter(e.stderr, errTail))
		pl.Done()
		if err != nil {
			a.end(id, rec, agentFailed, "", lk)
			return err
		}
		res, ok := agentResult(out.Bytes())
		failed := code != 0 || res.IsError
		stopped := code > 128 || pl.Signaled()
		// A run stopped by a signal was asked to end, not refused.
		if !failed || stopped || !limited(e, a.cfg, prof, a.policy, out.Bytes(), errTail.buf) {
			state := agentDone
			switch {
			case stopped:
				state = agentStopped
			case failed || !ok:
				state = agentFailed
			}
			a.end(id, rec, state, "", lk)
			return a.finish(prof, id, accounts, res, ok, out.Bytes(), code)
		}
		recordAgentLimit(e, prof, path, start)
		next, _ := targetIn(e, a.cfg, a.org, prof, tried, nil, a.policy)
		if next == nil && left > 0 {
			fmt.Fprintf(e.stderr, "ccam: %s reached its usage limit, and no other account the agent may use has room left\n", prof.Name)
			rec.State = agentWaiting
			_ = saveAgentRecord(e, id, rec)
			began := clock()
			again := map[string]bool{}
			if a.caller != nil {
				again[a.caller.Name] = true
			}
			next, err = a.waitAccount(prof, again, left)
			left -= clock().Sub(began)
			if err != nil {
				a.end(id, rec, agentFailed, "", lk)
				_ = a.finish(prof, id, accounts, res, ok, out.Bytes(), code)
				return err
			}
			tried, waited = again, true
		}
		if next == nil {
			a.end(id, rec, agentFailed, "", lk)
			_ = a.finish(prof, id, accounts, res, ok, out.Bytes(), code)
			fmt.Fprintf(e.stderr, "ccam: %s reached its usage limit, and no other account the agent may use has room left\n", prof.Name)
			return launcher.ExitCode(exitNoRoom)
		}
		a.end(id, rec, agentMoved, next.Name, lk)
		if waited {
			fmt.Fprintf(e.stderr, "ccam: the agent goes on as %s\n", next.Name)
			waited = false
		} else {
			fmt.Fprintf(e.stderr, "ccam: %s reached its usage limit; the agent goes on as %s\n", prof.Name, next.Name)
		}
		prof, why, from, follows, task = next, "", path, id, handoff.ContinuePrompt
	}
}

// noteAgentMove notes that the copy id of an agent's conversation goes on
// as prof. The copy has a session id of its own, but it starts with the
// rows of the account before, the owner rows and ccam's continue prompt
// included, which in a shared history say nothing of prof (ccam tokens).
func noteAgentMove(e *env, id string, prof *config.Profile) {
	_ = tokencount.RecordMove(movesDir(e), id, prof.Name, clock())
}

// waitAccount waits, at most left, for an account to have room that the
// conversation may go on as (targetIn from from, leaving out again). The
// first look only finds out how long to wait (as for --fallback): saved usage
// may still show room in an account that just reached its limit.
func (a *agentRun) waitAccount(from *config.Profile, again map[string]bool, left time.Duration) (*config.Profile, error) {
	first := true
	return untilRoom(a.e, a.policy, left, a.none("no account has room left to run the agent as"), func() (*config.Profile, []*usage.Report, error) {
		p, reports := targetIn(a.e, a.cfg, a.org, from, again, nil, a.policy)
		if first {
			first = false
			return nil, reports, nil
		}
		return p, reports, nil
	})
}

// end writes how the conversation id ended into its record, then lets go of
// its lock and removes the file. The run goes on whether or not the record
// can be written: it was saved once already.
func (a *agentRun) end(id string, rec agentRecord, state, movedTo string, lk *lock.Flock) {
	rec.State, rec.MovedTo, rec.Ended = state, movedTo, clock().UTC()
	_ = saveAgentRecord(a.e, id, rec)
	releaseAgentLock(a.e, id, lk)
}

// releaseAgentLock lets go of the lock on conversation id (nil when there
// is none) and removes its file.
func releaseAgentLock(e *env, id string, lk *lock.Flock) {
	if lk != nil {
		lk.Unlock()
		_ = os.Remove(agentLockPath(e, id))
	}
}

// claudeResult is the part of claude -p --output-format json's result that
// ccam agent reads.
type claudeResult struct {
	Type    string `json:"type"`
	Subtype string `json:"subtype"`
	IsError bool   `json:"is_error"`
	Result  string `json:"result"`
}

// agentResult reads the result object of claude -p --output-format json:
// the last line of out that is one. ok is false when there is none.
func agentResult(out []byte) (res claudeResult, ok bool) {
	lines := bytes.Split(bytes.TrimSpace(out), []byte("\n"))
	for i := len(lines) - 1; i >= 0; i-- {
		var r claudeResult
		if json.Unmarshal(bytes.TrimSpace(lines[i]), &r) == nil && r.Type == "result" {
			return r, true
		}
	}
	return claudeResult{}, false
}

// finish prints what the agent answered: Claude's last reply on stdout
// (claude's own output when it gave no result), or the JSON of --json, and
// on stderr how to follow up.
func (a *agentRun) finish(prof *config.Profile, id string, accounts []string, res claudeResult, ok bool, out []byte, code int) error {
	e := a.e
	failed := code != 0 || res.IsError || !ok
	switch {
	case a.json:
		o := agentOutput{Account: prof.Name, SessionID: id, Result: res.Result, IsError: failed, Accounts: accounts, Pane: a.paneID}
		if !ok {
			o.Result = strings.TrimSpace(string(out))
		}
		data, _ := json.MarshalIndent(o, "", "  ")
		e.printf("%s\n", data)
	case ok && res.Result != "":
		// The reply is a model's text: it must not drive the terminal.
		e.printf("%s\n", clean.Lines(strings.TrimRight(res.Result, "\n")))
	case ok:
		fmt.Fprintf(e.stderr, "ccam: the agent gave no reply (%s)\n", res.Subtype)
	default:
		_, _ = io.WriteString(e.stdout, clean.Lines(string(out)))
	}
	follow := fmt.Sprintf("ccam agent --resume %s \"…\"", id)
	if a.paneID != "" {
		follow = fmt.Sprintf("ccam agent --pane --resume %s \"…\"", id)
	}
	if !failed {
		fmt.Fprintf(e.stderr, "ccam: agent finished as %s; follow up with: %s\n", prof.Name, follow)
		return nil
	}
	fmt.Fprintf(e.stderr, "ccam: the agent stopped as %s; its conversation goes on with: %s\n", prof.Name, follow)
	if code == 0 {
		code = 1 // no result, or one that is an error, is no success
	}
	return exitWith(code)
}

// recordAgentLimit records the usage limit the agent's conversation at path
// ran into since start, from the row Claude Code wrote for it, as the hook
// does for a session: a -p run's hook does nothing, and without the record
// the next choice could take this account again while its saved usage
// still shows room. An organization's stop is not recorded.
func recordAgentLimit(e *env, prof *config.Profile, path string, start time.Time) {
	lim, ok := transcript.LastLimit(path, start.Add(-time.Second))
	if !ok || handoff.Classify(lim.Text) == handoff.Org || !usage.LimitWindow(lim.Window) {
		return
	}
	_ = usage.SaveLimit(usageStateDir(e), prof.Name, lim.Window, lim.ResetsAt, lim.At)
}

func agentDir(e *env) string { return filepath.Join(e.paths.State, "agent") }

// agentLockPath is the file an agent conversation holds a lock on while it runs.
func agentLockPath(e *env, id string) string { return filepath.Join(agentDir(e), id+".lock") }

// agentMarksDir holds a file per Claude Code session that called agents, named
// after it and written anew whenever a record of one of them changes. The
// ccam-agents plugin looks at its session's file, which costs no process, and
// runs ccam agent --list only when that says there is something new.
func agentMarksDir(e *env) string { return filepath.Join(agentDir(e), "marks") }

// markAgentCaller says that a record of an agent session called has changed.
// Call it after the change. Unwritten, the plugin sees the change late.
func markAgentCaller(e *env, session string) {
	if sessionID(session) {
		_ = fsutil.WriteFast(filepath.Join(agentMarksDir(e), session), []byte(clock().UTC().Format(time.RFC3339Nano)+"\n"))
	}
}

// saveAgentRecord writes the record of the agent conversation id, and, the
// first time a ccam does, drops records older than agentKeep.
func saveAgentRecord(e *env, id string, rec agentRecord) error {
	dir := agentDir(e)
	if !e.pruned {
		e.pruned = true
		pruneAgents(dir)
		pruneAgents(agentMarksDir(e))
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	path := filepath.Join(dir, id+".json")
	var was agentRecord
	if old, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(old, &was)
	}
	data, _ := json.MarshalIndent(rec, "", "  ")
	if err := fsutil.AtomicWrite(path, append(data, '\n'), 0o600); err != nil {
		return err
	}
	markAgentCaller(e, rec.CallerSession)
	if was.CallerSession != rec.CallerSession {
		markAgentCaller(e, was.CallerSession) // another session resumed the agent: it leaves this one's list
	}
	return nil
}

// pruneAgents removes the files in dir last written before agentKeep.
func pruneAgents(dir string) {
	entries, _ := os.ReadDir(dir)
	now := clock()
	for _, ent := range entries {
		if info, err := ent.Info(); err == nil && !ent.IsDir() && now.Sub(info.ModTime()) > agentKeep {
			_ = os.Remove(filepath.Join(dir, ent.Name()))
		}
	}
}

// loadAgentRecord reads the record of the agent conversation id.
func loadAgentRecord(e *env, id string) (agentRecord, bool) {
	var rec agentRecord
	if !sessionID(id) {
		return rec, false
	}
	data, err := os.ReadFile(filepath.Join(agentDir(e), id+".json"))
	if err != nil || json.Unmarshal(data, &rec) != nil || rec.Transcript == "" || rec.Cwd == "" {
		return rec, false
	}
	return rec, true
}

// agentConversation reports whether the conversation at path is one an
// agent ran, which ccam next --continue leaves out: the person's
// conversation is the one to continue, not an agent's that went on later.
func agentConversation(e *env, path string) bool {
	_, err := os.Stat(filepath.Join(agentDir(e), transcript.ID(path)+".json"))
	return err == nil
}
