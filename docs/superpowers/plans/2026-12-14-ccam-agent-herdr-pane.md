# ccam agent workers in herdr panes Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `ccam agent --pane` runs the worker as an interactive Claude Code in a new herdr pane beside the caller, with every rule `ccam agent` applies today (plus the caller's own account as a candidate), waits for its turn to end, ends it, and prints today's JSON plus the pane id; the two ccam skills use it inside herdr.

**Architecture:** The dispatching `ccam agent --pane` picks the account, writes the agent record (state `starting`) and a launch file, splits a herdr pane and types `ccam agent --in-pane <id>` into it. That in-pane ccam runs claude as its child (no exec), records both PIDs, and watches the dispatcher's agent lock so the worker never outlives it. The dispatcher waits on herdr's agent status, confirms the turn end in the conversation file, reads the answer from there, ends claude with TERM, and moves to another account in the same pane at a usage limit.

**Tech Stack:** Go 1.26, cobra, herdr CLI (JSON on stdout), Claude Code skills (Markdown).

**Spec:** `docs/superpowers/specs/2026-12-14-ccam-agent-herdr-pane-design.md` (Korean). Read it before any task; section numbers below refer to it. This plan builds on `docs/superpowers/plans/2026-12-14-herdr-restore-and-account-label.md`, which must be done first (it adds `herdrBin`, `herdrRun` and the fake herdr).

## Global Constraints

- English only in program output, help, comments, commits, test names (`internal/e2e/english_test.go`).
- `--pane` workers get exactly the permission mode and effort a background `ccam agent` gets today (`launcher.WithState` of the caller's mode and `CLAUDE_EFFORT`, `--permission-mode default` when unknown), `CCAM_AGENT=1`, and `--disallowedTools=AskUserQuestion` (one argument). No other way to pass claude args or flags.
- Account candidates for `--pane`: today's `agentRun.candidates()` plus the caller itself; other folders of the caller's Claude account stay out. Background `ccam agent` is unchanged.
- The task text never passes through a shell: only `ccam agent --in-pane <session id>` is typed into the pane.
- `--in-pane` runs only when the record is `starting`, at most 60 s old, and `CCAM_AGENT` is unset; it flips the record to `running` first.
- Waits: in-pane start ≤ 30 s, herdr detection ≤ 15 s.
- Sidebar label `claude · <account> · agent`, source `ccam-agent`, `--agent claude`.
- herdr notification title `ccam: agent on <account> needs you`, body `pane <pane id>`, `--sound request`.
- ccam only closes or types into panes it opened.
- Windows: `--pane` prints `ccam: --pane is not supported on Windows; the agent runs in the background` to stderr and runs today's background agent.
- Exit codes unchanged: 0, 1, 75; outside herdr `--pane` exits 2 with `--pane needs herdr: run ccam agent from a Claude Code session inside a herdr pane`.
- `--json` output: today's fields plus `"pane"`.
- `go test ./...` and `golangci-lint run` pass at every commit.

## Review Focus

1. A task with an apostrophe, a newline, `$HOME` and 20 KB of text reaches the worker as its first prompt byte for byte. Pinned in Task 6.
2. `ccam` not on the pane shell's PATH (the in-pane ccam never starts): the pane is closed and the task runs once, in the background; never twice. Pinned in Task 6.
3. The dispatcher is SIGKILLed mid-turn: the worker claude gets TERM within about 2 s and the record says `stopped`. Pinned in Task 6.
4. The person interrupts the worker (Esc) after a partial answer: `--pane` keeps waiting and returns the answer that follows. Pinned in Tasks 1 and 4.
5. Two `--pane` agents started together from one caller: the second splits the first worker's pane `down`, and they run as different accounts. Pinned in Tasks 3 and 6.

---

### Task 1: Tell an interrupted turn from a finished one

**Files:**
- Modify: `internal/transcript/digest.go`
- Test: `internal/transcript/digest_test.go`

**Interfaces:**
- Produces: `Digest.Interrupted bool` — a user row whose text starts with `[Request interrupted by user` comes after Claude's last reply.

- [ ] **Step 1: Write the failing test** `TestDigestInterrupted` (synthetic rows in a temp file, shapes as the existing digest tests): prompt, assistant text "half", user row `[Request interrupted by user]` → `Answer == "half"`, `Interrupted`, `!Unanswered`. Same plus a later assistant text "done" → `Answer == "done"`, `!Interrupted`. A `[Request interrupted by user for tool use]` row after the reply → `Interrupted`.
- [ ] **Step 2: Run** `go test ./internal/transcript -run TestDigestInterrupted` — FAIL.
- [ ] **Step 3: Implement** in the digest's row handling: set on such a row, clear on the next reply. `useful` must let these rows through.
- [ ] **Step 4: Run** `go test ./internal/transcript` — PASS.
- [ ] **Step 5: Commit** `feat(transcript): digest tells an interrupted turn`.

### Task 2: Record fields, the caller as a candidate, and the list

**Files:**
- Modify: `internal/cli/agent.go`, the `--list` code (`runAgentList` and its JSON entry), `plugins/ccam-agents/types/index.d.ts`
- Test: `internal/cli/agent_test.go` (or the file holding the agent unit tests)

**Interfaces:**
- Produces: `agentRecord` fields `Pane string \`json:"pane,omitempty"\``, `PID int \`json:"pid,omitempty"\`` (the in-pane ccam), `ClaudePID int \`json:"claude_pid,omitempty"\``; `const agentStarting = "starting"`.
- Produces: `agentRun.pane bool`; `candidates()` includes `a.caller` (when logged in) when `a.pane`.
- Produces: `--list` shows `pane <id>` after the state for a record with a pane, and the JSON entry has `pane`.

- [ ] **Step 1: Write the failing tests:** `TestAgentCandidatesPaneIncludesCaller` — accounts `main` (caller), `side`, and `twin` (same Claude account as `main`, the way existing `orgs.fits` tests build one): `pane=false` → `[side]`; `pane=true` → `[main, side]`. `TestAgentListShowsPane` — a record with `Pane: "w1:p4"` → human output line contains `pane w1:p4`, JSON entry `"pane": "w1:p4"`.
- [ ] **Step 2: Run** `go test ./internal/cli -run 'TestAgentCandidatesPane|TestAgentListShowsPane'` — FAIL.
- [ ] **Step 3: Implement**; add `pane?: string` to the TypeScript entry type.
- [ ] **Step 4: Run** `go test ./internal/cli` and, in `plugins/ccam-agents`, its existing test command — PASS.
- [ ] **Step 5: Commit** `feat(agent): agent records keep a herdr pane; --pane takes the caller's account too`.

### Task 3: herdr calls ccam agent needs

**Files:**
- Create: `internal/cli/agentpane.go`, `internal/cli/agentpane_test.go`

**Interfaces:**
- Consumes: `herdrRun`, `herdrBin` (previous plan).
- Produces (each takes `ctx`, `bin`; errors are herdr's exit status or a parse failure):
  - `herdrSplit(ctx, bin, target, direction, cwd string) (pane string, err error)` — `pane split <target> --direction <direction> --cwd <cwd> --no-focus`, reads `.result.pane.pane_id`.
  - `herdrPaneRun(ctx, bin, pane, command string) error`; `herdrPaneClose(ctx, bin, pane string) error`; `herdrPaneExists(ctx, bin, pane string) bool` (`pane process-info --pane <pane>` exits 0).
  - `herdrAgentStatus(ctx, bin, pane string) (status string, ok bool)` — `agent get <pane>`; ok only when `.result.agent.agent == "claude"`; status is `.result.agent.agent_status`.
  - `herdrAgentWait(ctx, bin, pane string, until ...string) (status string, err error)` — `agent wait <pane> [--until S]…`, same fields.
  - `herdrNotify(ctx, bin, title, body string)`; `herdrLabel(ctx, bin, pane, text string)` (`pane report-metadata <pane> --source ccam-agent --agent claude --display-agent <text> --seq <ns>`).
  - `paneSplitTarget(callerPane string, open []string) (target, direction string)` — `open` is the caller session's worker panes still open, oldest first: none → `(callerPane, "right")`, else `(open[len(open)-1], "down")`.

- [ ] **Step 1: Write the failing tests** with `herdrRun` stubbed to return canned JSON: split parses `{"result":{"pane":{"pane_id":"w1:p4"}}}` to `w1:p4` and passes exactly `pane split w1:p1 --direction right --cwd /w --no-focus`; status parses `{"result":{"agent":{"agent":"claude","agent_status":"blocked"}}}`; a non-claude agent → ok false; `paneSplitTarget("w1:p1", nil) == ("w1:p1","right")`, `paneSplitTarget("w1:p1", ["w1:p4","w1:p6"]) == ("w1:p6","down")`.
- [ ] **Step 2: Run** `go test ./internal/cli -run 'TestHerdr(Split|Status|Wait)|TestPaneSplitTarget'` — FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** — PASS.
- [ ] **Step 5: Commit** `feat(agent): herdr calls for agent panes`.

### Task 4: Waiting for the turn to end

**Files:**
- Modify: `internal/cli/agentpane.go`, `internal/cli/agentpane_test.go`

**Interfaces:**
- Produces: `type paneWatch interface { Wait(until ...string) (string, error); Digest() (transcript.Digest, error); Alive() bool; Blocked() }` and `waitTurn(w paneWatch) (answer string, err error)`.

Rules (spec 5.4): loop on `Wait()`. `blocked` → call `Blocked()` once per blocked spell, then `Wait("idle","done")`. `idle`/`done` → read `Digest()`: done when `Answer != "" && !Unanswered && !Interrupted`; otherwise wait again. `Alive()` false (checked after every wait and every Wait error) → return the digest's `Answer` (may be empty). A `Wait` error while alive → retry after 1 s.

- [ ] **Step 1: Write the failing tests** with a scripted fake `paneWatch`: (a) `idle` with `Unanswered` then `idle` with answer "ok" → "ok"; (b) `blocked`, `blocked` (same spell), `idle` answered → `Blocked()` called once; (c) `blocked`, `idle` answered, then on a second turn `blocked` → counted per spell; (d) `idle` with `Interrupted` then answered "fixed" → "fixed"; (e) not alive after first wait → last `Answer`.
- [ ] **Step 2: Run** `go test ./internal/cli -run TestWaitTurn` — FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** — PASS.
- [ ] **Step 5: Commit** `feat(agent): wait for a pane worker's turn to end`.

### Task 5: `ccam agent --in-pane`

**Files:**
- Modify: `internal/cli/agent.go` (hidden flag), `internal/cli/agentpane.go`
- Modify: `internal/launcher/launch.go` only if `launcher.Unattended` cannot be used as is
- Test: `internal/cli/agentpane_test.go`

**Interfaces:**
- Produces: launch file `state/agent/<id>.launch.json` (0600) `{"args": [...]}` — the full claude args (`--session-id <id>`, the shared args, optional `--resume <file> --fork-session`, `--`, prompt), written by the dispatcher (Task 6), read and removed here.
- Produces: `runInPane(e *env, id string) error`.

Behaviour (spec 5.3 step 4): refuse unless the record is `starting`, `At` within 60 s and `CCAM_AGENT` unset (error, exit 1, nothing launched). Save the record as `running` with `PID` = own pid before launching. `launcher.Ready(paths, cfg, rec.Account, args, false)`, `pl.Env += CCAM_AGENT=1`, the history question skipped (set `launcher.Unattended = true`; it must not ask), `pl.Run(paths, os.Stdin, os.Stdout, os.Stderr)`; ignore SIGINT in this process (the pane's Ctrl+C belongs to claude). Once claude has started, re-read and save the record with `ClaudePID`. Every second until claude exits: if `lock.TryFlock(agentLockPath(e, id))` succeeds (release it at once) and the record is still `starting` or `running`, TERM claude and save `stopped`. After claude exits, print to the pane: `ccam: agent <state> as <account>; session <id>` and the conversation's last answer through `clean.Lines` (Claude Code draws in the alternate screen, so its own output may be gone).

- [ ] **Step 1: Write the failing tests:** refusals (state `running`; `At` 61 s ago; `CCAM_AGENT=1`) launch nothing and leave the launch file; a valid record flips to `running` with `PID == os.Getpid()` before the (stubbed) launch.
- [ ] **Step 2: Run** `go test ./internal/cli -run TestInPane` — FAIL.
- [ ] **Step 3: Implement** (`--in-pane` hidden with `MarkHidden`; it takes no task).
- [ ] **Step 4: Run** — PASS.
- [ ] **Step 5: Commit** `feat(agent): ccam agent --in-pane runs and watches a pane worker`.

### Task 6: `ccam agent --pane` end to end

**Files:**
- Modify: `internal/cli/agent.go` (flag, help, base args, `start`/`resume`/`run` branch), `internal/cli/agentpane.go` (`runPane`)
- Modify: `testdata/fakeclaude/main.go` (fake herdr pane commands; interactive worker play)
- Create: `internal/e2e/agentpane_test.go`

**Interfaces:**
- Consumes: Tasks 2–5.
- Produces: `--pane` flag (`run the agent as an interactive Claude Code in a new herdr pane beside this one`), help paragraph, examples line `ccam agent --pane --json < task.md`.

Dispatcher, per run (spec 5.3–5.6):
1. herdr check (exit 2) and Windows fallback first. `--pane` with `--list` → error `--pane does not go with --list`.
2. Shared args: today's `base` without `-p --output-format json`, plus `--disallowedTools=AskUserQuestion`.
3. Save the record `starting` (with `Pane` once known) and the launch file; take the agent lock as `run` does.
4. Pane: on a resume, reuse `rec.Pane` of the run it follows when `herdrPaneExists` and that run's `PID` is no longer alive; else `herdrSplit(paneSplitTarget(HERDR_PANE_ID, open panes of records with this CallerSession that are not ended))` with `--cwd` the agent's folder.
5. `herdrPaneRun(pane, "ccam agent --in-pane " + id)`. Poll the record up to 30 s for `running`: if it never comes, close the pane (new panes only), remove the record and launch file, print `ccam: the herdr pane did not start ccam (is ccam on the PATH of your shell?); the agent runs in the background`, and run today's background agent for the same task. Then poll `herdrAgentStatus` up to 15 s: if herdr never sees claude, TERM `ClaudePID`, close the pane, save `failed`, exit 1.
6. `herdrLabel(pane, "claude · <account> · agent")`; stderr `ccam: agent runs as <account> in herdr pane <pane>; session <id>` (with `(this session's account)` after the account when it is the caller).
7. `waitTurn`; its `Blocked()` sends the notification and prints `ccam: the agent in pane <pane> is waiting for you`.
8. Turn end: TERM `ClaudePID`, wait for the in-pane ccam to exit (poll its `PID`, 10 s), then the limit check (`transcript.LastLimit(path, start)`) exactly as `run` does today. A limit with another account goes on in the same pane (step 3 with `--resume <file> --fork-session` and `handoff.ContinuePrompt`, step 5, label again); the old record `moved`.
9. Output through `finish` with `res.Result` = the answer, `IsError` when the answer is empty; the JSON gains `pane`.
10. INT/TERM/HUP: TERM `ClaudePID`, save `stopped`, keep the pane.

Fake herdr (extends the previous plan's): state dir `$FAKE_HERDR_STATE`. `pane split` makes `w1:p<n>` (n from a counter file starting at 2) and prints the split JSON. `pane run <pane> <cmd>`: splits `<cmd>` on spaces, resolves `argv[0]` on PATH (`$FAKE_HERDR_PANE_PATH` when set, else PATH), and starts it detached with `HERDR_ENV=1`, `HERDR_PANE_ID=<pane>`, `HERDR_BIN_PATH` itself, stdin `/dev/null` (NUL on Windows), stdout and stderr to `$FAKE_HERDR_STATE/<pane>.out`; a command it cannot resolve is a silent no-op, like a shell that prints "command not found". `agent get/wait`: read `$FAKE_HERDR_STATE/<pane>.status` (missing → exit 1 with a JSON error on stderr; `wait` polls every 20 ms for a listed status, default `idle|done|blocked`) and print `{"result":{"agent":{"agent":"claude","agent_status":"<s>"}}}`. `pane process-info --pane <p>` exits 0 unless the pane was closed. `pane close` marks it closed. Every call is logged as before.

Fake claude worker play (when `CCAM_AGENT=1`, `HERDR_PANE_ID` set and no `-p`): status `working`; append the prompt row (the argument after `--`) to `<CLAUDE_CONFIG_DIR>/projects/<transcript.Slug(cwd)>/<--session-id>.jsonl`; if `FAKE_WORKER_BLOCK` (duration) set: status `blocked` for that long; if `FAKE_WORKER_INTERRUPT` set: write reply "half" and an interrupt row, status `idle` for 300 ms, then go on; if this account is in `FAKE_WORKER_LIMIT` (comma list): write the limit row as `stopFailure` does; else write the reply `$FAKE_WORKER_ANSWER` (default `done: <first 20 chars of the prompt>`); status `idle`; then wait for SIGTERM (exit 143). Record its args to `FAKE_CLAUDE_LOG` as it does today.

- [ ] **Step 1: Write the failing e2e tests** (fake herdr as in the previous plan, `HERDR_ENV=1`, `HERDR_PANE_ID=w1:p1`, caller `CCAM_PROFILE=personal`, accounts from `addAccounts` plus a third when a test needs two workers; tests copy `ccamBin` to `<home>/panebin/ccam` + exe and set `FAKE_HERDR_PANE_PATH=<home>/panebin`):
  - `TestAgentPaneRunsAndAnswers`: `ccam agent --pane --json "fix it"` → exit 0; JSON `pane == "w1:p2"`, `result` is the fake answer, `account` one of the candidates; herdr log has `pane split w1:p1 --direction right … --no-focus`, `pane run w1:p2 ccam agent --in-pane <session_id>`, the label `claude · <account> · agent`; the worker's args contain `--disallowedTools=AskUserQuestion`, the caller's mode and effort, `--session-id <session_id>`, and its env `CCAM_AGENT=1`; the worker got TERM; the record says `done` with `pane`.
  - `TestAgentPaneCanRunAsCaller`: usage files make `personal` (the caller) the account with most room → `account == "personal"`, stderr says `(this session's account)`. Background `ccam agent` in the same setup does not run as `personal`.
  - `TestAgentPaneTaskBytesExact`: task from stdin with `don't`, a newline, `$HOME`, 20 KB → the worker's logged prompt equals it.
  - `TestAgentPaneBlockedNotifies`: `FAKE_WORKER_BLOCK=300ms` → one `notification show` call with title `ccam: agent on <account> needs you`, body `pane w1:p2`, `--sound request`; then the answer.
  - `TestAgentPaneInterruptWaits`: `FAKE_WORKER_INTERRUPT=1` → result is the final answer, not "half".
  - `TestAgentPaneLimitMovesInSamePane`: first account in `FAKE_WORKER_LIMIT` → second `pane run w1:p2 …`, no second split, `accounts` has both, first record `moved`.
  - `TestAgentPaneNoCcamInPaneFallsBack`: `FAKE_HERDR_PANE_PATH` an empty folder → `pane close w1:p2`, the stderr line, the task ran once (one worker log, a `-p` run), exit 0.
  - `TestAgentPaneParentKilled`: start `ccam agent --pane` with `FAKE_WORKER_BLOCK=10s`, wait for status `blocked`, SIGKILL the ccam process (Unix only) → within 3 s the worker got TERM and the record says `stopped`.
  - `TestAgentPaneResumeReusesPane`: after a `--pane` run, `ccam agent --pane --resume <id> --json "again"` → `pane run w1:p2 …` again, no new split, worker args have `--resume <file> --fork-session`; after `pane close w1:p2` a resume splits a new pane.
  - `TestAgentPaneTwoTogether`: two `--pane` runs started together → panes `w1:p2` (right of `w1:p1`) and the second splits `w1:p2` `down`; different accounts.
  - `TestAgentPaneOutsideHerdr`: no `HERDR_ENV` → exit 2 and the message. `TestAgentPaneWindows` (windows only): background run and the note.
- [ ] **Step 2: Run** `go test ./internal/e2e -run TestAgentPane` — FAIL.
- [ ] **Step 3: Implement** the dispatcher, then the fake herdr and fake worker additions.
- [ ] **Step 4: Run** `go test ./...` — PASS (also `go test -race ./internal/cli ./internal/e2e`).
- [ ] **Step 5: Commit** `feat(agent): ccam agent --pane runs the agent in a herdr pane`.

### Task 7: The skills

**Files:**
- Modify: `plugins/ccam/skills/ccam/SKILL.md`, `plugins/ccam/skills/agent-driven-development/SKILL.md`, `plugins/ccam/skills/agent-driven-development/implementer-prompt.md`, `task-reviewer-prompt.md`, `re-review-prompt.md`, `plugins/ccam/.claude-plugin/plugin.json` (0.5.0 → 0.6.0)
- Test: `internal/e2e/plugin_test.go`

Write exactly what spec 5.7 lists, in the skills' existing voice:
- ccam skill frontmatter `description` gains "starting another Claude Code in a herdr pane" among its triggers.
- "Hand parts of a task to another account": the `--pane` paragraph (inside herdr; the user watches and answers permission prompts there; never answer them with `herdr agent send-keys`, `agent prompt` or `pane run`; the worker ends after each answer and `--resume` reopens it in the same pane; close the pane with `herdr pane close <pane>` when done with the agent; on an "unknown flag" error from an older ccam, run again without `--pane`).
- New section "Claude Code in a herdr pane": the rule that it comes before herdr's own way of starting Claude; with a task → `ccam agent --pane`; an empty Claude for the user → split as herdr's skill says and `herdr pane run <pane> "ccam $(ccam pick)"` (or `ccam <account>` when they name one); other agent kinds are not affected.
- "Run work on other accounts": one line pointing to `ccam agent --pane` for work the user wants to watch inside herdr.
- agent-driven-development: inside herdr every dispatch and resume gets `--pane`; the ledger line carries the pane; close implementer panes at task completion and reviewer panes after reading the review; a worker waiting on a permission prompt is a wait, not one of the four stop reasons — the status line names the pane; never answer a worker's permission prompt.
- The three templates get: `Do not ask the user; put any question in your report.`

- [ ] **Step 1: Write the failing test** `TestSkillsUsePanesInHerdr` in `plugin_test.go`: the ccam SKILL.md contains `ccam agent --pane`, `herdr pane close`, `herdr agent start`, and `ccam $(ccam pick)`; its description contains `herdr pane`; agent-driven-development SKILL.md contains `--pane`; each template contains `Do not ask the user; put any question in your report.`; plugin version is `0.6.0`.
- [ ] **Step 2: Run** `go test ./internal/e2e -run TestSkillsUsePanesInHerdr` — FAIL.
- [ ] **Step 3: Edit** the files.
- [ ] **Step 4: Run** `go test ./internal/e2e` — PASS.
- [ ] **Step 5: Commit** `feat(plugins): ccam skills run agents in herdr panes inside herdr`.

### Task 8: Docs and translations

**Files:**
- Modify: `site/content/en/features/agent.md`, `site/content/en/guides/herdr.md` (from the previous plan), `README.md`, `README.ko.md`, `docs/PLAN.md`, `CLAUDE.md`, `docs/manual-qa.md`
- Modify: `site/content/<code>/features/agent.md` and `site/content/<code>/guides/herdr.md` for every other locale

- [ ] **Step 1: English site.** `features/agent.md` gains an "In herdr" section: `--pane`, the account choice including this session's account, permission prompts answered in the pane (and the notification), task questions coming back to the calling session, the worker ending after each answer (its last answer printed in the pane), `--resume` reopening it in the same pane, closing panes, Windows runs in the background. The herdr guide links to it.
- [ ] **Step 2: Other docs.** README.md and README.ko.md: one line on `ccam agent --pane` in the agent paragraph. `docs/PLAN.md`: a 2026-12-14 entry with spec 9's lists. `CLAUDE.md`: the two lines from spec 8 (the ccam agent rule's `--pane` exception and the exec exception for `--in-pane`). `docs/manual-qa.md`: spec 7's herdr run, plus whether the pane keeps Claude's screen after the worker ends and whether the folder trust question shows as `blocked`.
- [ ] **Step 3: Run** `go test ./internal/e2e -run TestSourceHasNoHangul` and `node scripts/i18n-check.ts` in `site/` — pass. Commit `docs: ccam agent --pane`.
- [ ] **Step 4: Translate.** Dispatch `translate-<code>` agents for both pages in every locale (update `features/agent.md` per the English diff of Step 1; update the herdr guide per its diff). In `site/`: `node scripts/i18n-check.ts --strict` prints `i18n: ok`. Commit `docs(site): translate ccam agent --pane`.
