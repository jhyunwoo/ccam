# Agents Flow Pane and Usage Bars Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `ccam statusline` draws usage bars with reset times for 5h, 7d and Fable; the `ccam-agents` pane draws this session's ccam agents and Claude Code subagents as one tree with time bars; ccam records name the run they continue (`follows`).

**Architecture:** Go: `follows` in `internal/cli/agent.go`/`agentlist.go`; a saved-usage reader `usage.Saved` in `internal/usage`; the bar line in a new `internal/cli/statusbar.go` called from `runStatusline`. Mod: a pure layout module `plugins/ccam-agents/hooks/flow.ts` (rows, tree, bars, widths, colors) and `register.tsx` wiring (the ccam poll, `agent.spawn`/`agent.report`/`turn.*` observers, reconciliation, the redraw timer, rendering).

**Tech Stack:** Go 1.26, cobra; Claude Code mod API 2.1.336 (`claude-code`, `claude-code/testing`), TSX; Markdown site (`site/`, pnpm, 30 locales).

**Spec:** `docs/superpowers/specs/2026-12-05-agents-flow-pane-and-usage-bars-design.md`. Read it before any task.

## Global Constraints

- All program output, code, comments and commit messages are English. No Hangul in Go sources, `install.sh`, `install.ps1`, `scripts/*.sh` (`internal/e2e/english_test.go`). Test data that needs wide characters uses CJK ideographs written as escapes (`'漢字'`), never Hangul.
- File writes use `fsutil.AtomicWrite`; tests never touch the real `~/.claude` or `~/.local/share/ccam` (use `newTestCLI`, the e2e harness or `t.TempDir()`).
- Go toolchain: `source /tmp/claude-1000/-home-jhyunwoo-workspace-ccam/b011b12d-2673-467a-a4fc-c17ae415249a/scratchpad/goenv.sh` (go1.26.11) before any `go` command. Full test runs: `mkdir -p ~/.cache/ccam-test-tmp && TMPDIR=~/.cache/ccam-test-tmp go test ./...` (the /tmp tmpfs quota fails `TestUpdate` otherwise); remove that folder afterwards. Lint: `go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run`.
- Mod checks, from the repo root (`S=/tmp/claude-1000/-home-jhyunwoo-workspace-ccam/286ed0e6-43d7-4b12-8559-6f54cc3faaa5/scratchpad`):
  `site/node_modules/.bin/tsc -p $S/tsc` (prints nothing),
  `env -u CLAUDE_CONFIG_DIR HOME=$(mktemp -d -p $S) claude plugin validate plugins/ccam-agents` (no refusals),
  `env -u CLAUDE_CONFIG_DIR HOME=$(mktemp -d -p $S) claude plugin test plugins/ccam-agents` (all pass).
- `follows`: record key `follows` (`omitempty`); `--list --json` key `follows` always present, `""` when none, placed after `moved_to`.
- Status line row, exactly: `[<label>]`, then ` <model>` when known, then for each shown window two spaces and `<name> <bar> <pct>%`, then ` ↻<left>` when its reset is known and in the future; names `5h`, `7d`, `Fable` in that order; the hint, when due, two spaces and `→ ccam next --auto --continue`. Example: `[c3] Opus  5h ███▎░░░░ 41% ↻1h52m  7d █▌░░░░░░ 18% ↻4d3h  Fable ▊░░░░░░░ 9% ↻4d3h`.
- Bar, binding: 8 cells; eighths = round(clamp(p, 0, 100) / 100 × 64); full cells `█`, the partial cell from `▏▎▍▌▋▊▉` (1/8 … 7/8), the rest `░`; p > 0 that rounds to 0 shows `▏`; p ≥ 100 fills all 8.
- Percent `%.0f`. Reset left: omitted when the reset is zero or not after now; under 1 h `<m>m` (at least `1m`); under 24 h `<h>h<m>m`; else `<d>d<h>h`; units truncated, no zero padding (`42m`, `1h5m`, `1h52m`, `4d3h`).
- Colors around bar and percent: `\x1b[32m` below 70, `\x1b[33m` from 70 to below 90, `\x1b[31m` from 90 (`hintAt`), closed by `\x1b[0m`. `NO_COLOR` non-empty drops them. A stale Fable segment is wrapped whole in `\x1b[2m` … `\x1b[0m` with no hue inside, and keeps the dim under `NO_COLOR` (Ruling below).
- Fable: from `usage.Saved` only (no network, no credentials, no `<name>.statusline.json`); shown when the window is known with a reset after now; dim when `now − report.At > 1h` unless the limit record set it to 100%.
- `--wrap` output, the hint rule and `SaveStatusLine` are unchanged.
- Mod: plugin `ccam-agents` version `0.2.0`; pane id `ccam-agents`, title `ccam agents`, command `/ccam-agents`; ccam poll 2000 ms (60000 ms after ccam turned out missing or old); redraw timer 1000 ms, only while the pane is placed (`$.ui.panes()` `isPlaced`) and a row is live; at most 20 session ids, 100 subagent runs, 200 spans; status text `ccam: <n> agent(s) running` (`agent` for 1) counting both kinds; empty text `No agents in this session yet.`; colors are theme keys only; the `ccam` plugin is untouched.
- Benchmark `ccam statusline` before and after Task 2 with `go test -run '^$' -bench BenchmarkStatusline -count 10 ./internal/cli/`, and put `go run golang.org/x/perf/cmd/benchstat@latest old.txt new.txt` output in the Task 2 commit message.
- No release, tag or ccam version bump. Commit messages end with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Rulings made while planning (the spec left these open)

- `turn.abort` is a call on `$`, not an event: the main session's span ends at `turn.complete` (which also fires for an interrupted turn, `isAborted`). Turns with `agentId` are a subagent's and do not touch the main spans.
- Teammates (`isTeammate`) and workflow agents (`workflow`) get no row: `$.agent.list()` does not list workflow agents, so reconciliation would end them at once, and teammates go idle between turns rather than end.
- A native resume keeps its `agentId` (`resume.agentId`), so native rows are keyed `<agentId>#<n>`; events find the newest row of an agentId.
- Reconciliation maps `$.agent.list()` status: absent or `killed` → `stopped`, `failed` → `failed`, `completed` → `done`; `pending`, `running`, `waiting`, `idle` stay live. A later `agent.report` for the row overrides the state and keeps the end time.
- The moved row drops its old `→ <account>` suffix; its continuation row carries the new account.
- The pane opens itself once at the first run of either kind (same 144-column floor).
- One status line row; Claude Code's status line JSON gives no width, so no second row.
- Under `NO_COLOR` the stale-Fable dim stays: `NO_COLOR` is about hue, and dropping the dim would show a stale number as fresh (an anti-goal).

## Review Focus

1. A title with wide (CJK) characters or of 200 characters: every pane line fits `bodyColumns` at 24, 40, 80 and 120 columns (Task 3 test `every line fits the pane, wide titles included`).
2. A subagent that never reports (interrupt, killed background agent, mod reloaded): its row ends `stopped` at the next poll and the redraw timer stops (Task 4 test `a subagent that vanishes ends as stopped`).
3. ccam 0.17.0, whose `--list --json` has no `follows`: the pane draws every run under the root without an error (Task 4 test `an older ccam without follows still draws`).
4. Saved usage that is missing, garbage, or from before the Fable reset: no Fable segment, no error output, exit 0 (Task 2 test `TestStatuslineFable`).
5. A 5h or 7d window at 0% or without `resets_at`: bar `░░░░░░░░ 0%` and no `↻` (Task 2 test `TestStatuslineBars`).

---

### Task 1: Agent records name the run they follow

**Files:**
- Modify: `internal/cli/agent.go:56-67` (agentRecord), `:342`, `:391`, `:398-512` (run)
- Modify: `internal/cli/agentlist.go:26-36`, `:86-94`
- Test: `internal/e2e/agent_test.go` (`TestAgentGoesOnAtTheLimit`), `internal/e2e/agentlist_test.go` (`TestAgentList`, `TestAgentListShowsMovedAndWaiting`, `TestAgentListReadsOldRecords`)

**Interfaces:**
- Produces: record JSON `follows`; list JSON `follows`. Task 4 reads `follows` from `ccam agent --list --json`.

- [ ] **Step 1: Write the failing assertions**
  - `TestAgentGoesOnAtTheLimit`: `agentRecordOf(first)["follows"] == nil`; `agentRecordOf(second)["follows"] == first`; after `ccam agent --resume <second> "and a test"`, the record of that run (its `--session-id` from `agentRuns`) has `follows == second`.
  - `TestAgentListShowsMovedAndWaiting`: `states["done"]["follows"] == states["moved"]["session_id"]` and `states["moved"]["follows"] == ""`.
  - `TestAgentList` and `TestAgentListReadsOldRecords`: every entry has key `follows` equal to `""`.
- [ ] **Step 2: Run** `go test ./internal/e2e/ -run 'TestAgentGoesOnAtTheLimit|TestAgentList'` and see them fail on `follows`.
- [ ] **Step 3: Implement.** `agentRecord.Follows string \`json:"follows,omitempty"\`` after `MovedTo`. `run` gains a `follows string` parameter before `task`: `func (a *agentRun) run(prof *config.Profile, why, cwd, from, follows, task string) error`; the first dispatch passes `""`, `resume` passes its `id`; each attempt's record sets `Follows: follows`, and the move sets `follows = id` next to `from = path`. `agentListEntry.Follows string \`json:"follows"\`` after `MovedTo`, filled from the record.
- [ ] **Step 4: Run** the same tests, then `go test ./internal/cli/ ./internal/e2e/`: pass.
- [ ] **Step 5: Commit** `feat(agent): records name the run they follow`

---

### Task 2: The status line draws bars, reset times and Fable

**Files:**
- Modify: `internal/usage/fetch.go` (add `Saved` after `fallback`)
- Create: `internal/cli/statusbar.go`
- Modify: `internal/cli/usage.go:390-405` (the non-wrap branch of `runStatusline`)
- Test: `internal/usage/fetch_test.go`, `internal/cli/usage_test.go` (`TestStatuslineCollectsAndPrints` updated, new tests and `BenchmarkStatusline`)

**Interfaces:**
- Produces: `func Saved(stateDir, name string, now time.Time) Report` in `internal/usage`: the newer of `<name>.json` and `<name>.claude.json` (via `readCache`, so lapsed windows are reset), with `withLimit` laid over; `Report.At` is that lookup's time (the record's when only it exists), `Report.LimitedWindows` names windows the record set to 100%, `Limits` is nil when nothing is saved. It never reads `<name>.statusline.json` or credentials.
- Produces: in `internal/cli/statusbar.go`: `usageBar(percent float64) string`, `resetLeft(d time.Duration) string`, `usageSegment(name string, w usage.Window, now time.Time, color, dim bool) string`, `savedFable(e *env, name string, now time.Time) (w usage.Window, dim bool, ok bool)`.

- [ ] **Step 1: Benchmark first, on the unchanged code.** Add `BenchmarkStatusline` to `internal/cli/usage_test.go`: a `newTestCLI`, `CCAM_PROFILE=work`, saved `work.json` and `work.limit.json` under `c.p.State/usage`, the fixture `../usage/testdata/statusline-input.json` with resets moved ahead (as `TestStatuslineCollectsAndPrints` does), and each iteration `ExecuteWith([]string{"statusline"}, …)`. Run `go test -run '^$' -bench BenchmarkStatusline -count 10 ./internal/cli/ > $S/bench-old.txt`.
- [ ] **Step 2: Write the failing tests.**
  - `TestSaved` (usage): `work.json` at now−2h with Fable 30%, `work.claude.json` at now−30m with Fable 40% → `Saved` gives 40% and `At` = now−30m; a newer `work.statusline.json` with 5h 99% does not change `FiveHour`; `SaveLimit(dir, "work", "seven_day_overage_included", now+24h, now−1m)` → Fable 100%, `LimitedWindows` holds the scoped name; an empty dir → `Limits == nil`.
  - `TestUsageBar`: 0→`░░░░░░░░`, 0.5→`▏░░░░░░░`, 9→`▊░░░░░░░`, 18→`█▌░░░░░░`, 41→`███▎░░░░`, 99→`███████▉`, 100→`████████`, 130→`████████`, −5→`░░░░░░░░`.
  - `TestResetLeft`: 0→`""`, −1m→`""`, 30s→`1m`, 42m→`42m`, 65m→`1h5m`, 1h52m→`1h52m`, 99h30m→`4d3h`.
  - `TestStatuslineBars` (`NO_COLOR=1`): 5h 0% with `resets_at` 0 prints `5h ░░░░░░░░ 0%` with no `↻` before the next two spaces; without `NO_COLOR`, 5h at 50, 75, 90 carries `\x1b[32m`, `\x1b[33m`, `\x1b[31m` respectively; with `NO_COLOR=1` no `\x1b[3`.
  - `TestStatuslineFable` (`NO_COLOR=1`, `CCAM_PROFILE=work`): `work.json` at now−10m with Fable 9% resetting at now+99h30m+30s → contains `  Fable ▊░░░░░░░ 9% ↻4d3h` and no `\x1b[2m`; the same at now−2h → contains `\x1b[2mFable ▊░░░░░░░ 9% ↻4d3h\x1b[0m`; plus a limit record (as above) → contains `Fable ████████ 100% ↻23h59m` with no `\x1b[2m`; a Fable reset in the past, garbage in `work.json`, or no saved file → no `Fable`, exit 0, empty stderr.
  - `TestStatuslineCollectsAndPrints`: under `NO_COLOR=1` the row matches `^\[work\] Opus  5h █▉░░░░░░ 2[34]% ↻1h59m  7d ███▎░░░░ 41% ↻2d23h$`; the `--wrap` and `usage --source cache` checks stay.
  - `TestStatuslineSuggestsTheNextAccountNearTheLimit` keeps passing unchanged (the hint text is the same).
- [ ] **Step 3: Run** `go test ./internal/usage/ ./internal/cli/ -run 'TestSaved|TestUsageBar|TestResetLeft|TestStatusline'` and see them fail.
- [ ] **Step 4: Implement** `Saved`, then `statusbar.go`, then the non-wrap branch of `runStatusline`: build the row per Global Constraints, Fable from `savedFable` only when `name != ""`, the hint last.
- [ ] **Step 5: Run** the tests of Step 3, the full suite (`TMPDIR=~/.cache/ccam-test-tmp go test ./...`) and the linter: pass. `TestOutputHasNoHangul` runs the status line too.
- [ ] **Step 6: Benchmark after.** `go test -run '^$' -bench BenchmarkStatusline -count 10 ./internal/cli/ > $S/bench-new.txt`, then `go run golang.org/x/perf/cmd/benchstat@latest $S/bench-old.txt $S/bench-new.txt`.
- [ ] **Step 7: Commit** `feat(statusline): usage bars, reset times and Fable` with the benchstat table in the body.

---

### Task 3: The pane's layout module

**Files:**
- Create: `plugins/ccam-agents/hooks/flow.ts`, `plugins/ccam-agents/hooks/flow.test.ts`
- Modify: `plugins/ccam-agents/types/index.d.ts` (types only; the state keys come in Task 4)

**Interfaces:**
- Produces, in `types/index.d.ts`:
  - `CcamAgent` gains `follows?: string` (absent from ccam 0.17.0).
  - `NativeRun = { key: string; agentId: string; parentKey: string; resumed: boolean; type: string; description: string; state: 'running' | 'done' | 'failed' | 'stopped'; startedAt: number; endedAt: number }` (ms; `endedAt` 0 while live; `parentKey` `''` for the main session).
  - `Span = { start: number; end: number }` (`end` 0 while the turn runs).
- Produces, in `hooks/flow.ts`:
  - `type Tone` (the theme keys used), `type Piece = { text: string; color?: Tone; dim?: boolean }`, `type Line = Piece[]`.
  - `type Flow = { ccam: CcamAgent[]; runs: NativeRun[]; spans: Span[]; account: string; now: number; columns: number; rows: number }` (`account` `''` until known; `rows` is the line budget).
  - `PALETTE: readonly Tone[] = ['suggestion', 'claude', 'permission', 'planMode', 'autoAccept', 'ide', 'merged', 'remember']`, `accountColor(name: string): Tone` (stable string hash mod 8), `cells(text: string): number` (CJK and Hangul ranges and fullwidth forms count 2, control characters 0, else 1), `clip(text: string, width: number): string` (to `width` cells, ending `…` when cut), `isLive(state: string): boolean` (`running` or `waiting`), `layout(flow: Flow): Line[]`.

`layout` per spec "The pane" items 1-7:
- Line 1, the header: `◆ main · <account>` (or `◆ main`), two spaces, `working` (`claude`) or `idle` (`inactive`) from the last span, and the state counts of all rows (`3 running · 4 done · 1 failed`, zero counts left out; `running` counts `waiting` too).
- Tree: ccam rows hang under the run their `follows` names when it is listed, else the root; native rows under their `parentKey` row when present, else the root. Siblings in start order, oldest first. Connectors `├─`, `└─`, ancestors `│ ` or `  `.
- Row: connectors, state glyph (spinner frame `'⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏'[Math.floor(now / 1000) % 10]` in the row's account color for live rows, `✓` `success`, `✗` `error`, `■` `inactive`, `↪` `warning`), space, title, badge, elapsed (the existing `42s`/`2m10s`/`1h05m` format). Titles: ccam `title` (`-` when empty), or `after limit` when the parent ccam run is `moved`, or `↻ <title>` for a ccam resume or a native `resumed` row; native `<type>: <description>` (`<type>` alone when the description is empty). Badge: the ccam account, or `·` for natives. Account colors from `accountColor`; native rows and the root use the session account's color (`claude` while unknown). Finished rows: every piece but the glyph `dim`.
- Wide (bars fit at least 12 cells after tree, title up to 28 cells, badge and elapsed): an axis line `├──── <span> ────┤` over the bar column (span in the elapsed format), a root row `◆ main  <account>` whose bar draws each span, and a bar per row. Shared axis from the earliest shown start (or span start) to now, at least 60 s wide. A bar fills from its start cell to its end in eighths (`▏`…`▉`, at least `▏`), ends in `▶` while live, and takes the row's account color, dim when finished.
- Narrow: no axis, root row or bars; the header is the root. If the title would get fewer than 8 cells, the elapsed column goes too. The title is clipped last.
- Overflow: when the lines exceed `rows`, the oldest finished top-level runs (whole subtrees with nothing live) collapse into one line `… <n> earlier finished` right under the root; live rows never collapse; the result may still exceed `rows` when everything is live.
- Every line's `cells` ≤ `columns`. No text from a record reaches a line with control characters.

- [ ] **Step 1: Write the failing tests** in `flow.test.ts` (`import { expect, test } from 'claude-code/testing'`; join pieces to read a line):
  - `nests continuations and subagents in start order`: at 40 columns, ccam `a-1` moved (c2, 09:57:50–10:00:00), `a-2` running (c4, follows `a-1`, 10:00:00), native `n-1` Explore `usages` done, native `n-2` under `n-1` → lines match, in order, `/^◆ main · home  working/`, `/^├─↪ Task 3: parser +c2 +2m10s$/`, `/^│ └─. after limit +c4 +\d/`, `/^└─✓ Explore: usages +· /`, `/^  └─. general-purpose/`.
  - `a resumed run shows ↻ and its own title` and `a follows that names no listed run hangs under the root`.
  - `draws time bars on a wide pane and drops them on a narrow one`: 80 columns → an axis line matching `/├─+ \S+ ─+┤/` and a row containing `█` or `▏`; 40 columns → neither.
  - `root bar shows working spans`: 80 columns, spans `[{start: now−600000, end: now−300000}, {start: now−60000, end: 0}]` → the root row has bar pieces and its last bar piece ends in `▶`.
  - `every line fits the pane, wide titles included`: titles of `'漢字'.repeat(40)` and of 200 `x`, at 24, 40, 80 and 120 columns → every `cells(line) ≤ columns`; at 24 columns no line holds an elapsed time.
  - `collapses the oldest finished runs and never a live one`: 30 finished top-level runs and 1 live, `rows: 10` → one line `/… \d+ earlier finished$/`, the live title present, at most 10 lines.
  - `finished rows dim and glyphs color by state`: the `✓` piece has `success` and no `dim`, its title piece `dim`; `✗` `error`; `■` `inactive`; `↪` `warning`.
  - `account colors are stable`: `accountColor('c2')` twice is equal and in `PALETTE`.
  - `a title cannot carry escapes`: a title holding `\u001b[31m` and `\n` → no line contains `\u001b` or `\n`.
- [ ] **Step 2: Run** the mod tests (Global Constraints): the new ones fail.
- [ ] **Step 3: Implement** `flow.ts`.
- [ ] **Step 4: Run** tsc, validate and the mod tests: all pass (the 12 existing tests are untouched by this task).
- [ ] **Step 5: Commit** `feat(plugin): ccam-agents lays out a tree with time bars`

---

### Task 4: The pane draws both kinds of agent and moves only when needed

**Files:**
- Modify: `plugins/ccam-agents/hooks/register.tsx`, `plugins/ccam-agents/hooks/register.test.tsx`, `plugins/ccam-agents/types/index.d.ts` (state keys), `plugins/ccam-agents/.claude-plugin/plugin.json`, `.claude-plugin/marketplace.json` (the `ccam-agents` description)

**Interfaces:**
- Consumes: Task 3's `layout`, `isLive`, `NativeRun`, `Span`, `Line`; Task 1's `follows`.
- Produces: `PluginState['ccam-agents']` gains `runs: NativeRun[]` and `spans: Span[]`.

Behaviour (spec "The pane" items 1, 2, 8-10):
- `agent.spawn`: `const result = await next(e)`, then, without awaiting and with errors swallowed, record a row when `result.agentId` is set and neither `e.isTeammate` nor `e.workflow` is: key `<agentId>#<n>`, `parentKey` = the newest row of `e.resume?.agentId` when resuming (`resumed: true`), else of `e.parentAgentId`, else `''`; `type` `e.subagentType`, `description` `e.description`, `running`, `startedAt` now. Return `result` unchanged.
- `agent.report`: the same observe-only shape; the newest row of `e.agentId` takes `completed`→`done`, `failed`→`failed`, `stopped`→`stopped` and `endedAt` now (kept when already set).
- `turn.start` / `turn.complete` without `e.agentId`: open a span / close the open one; record without awaiting, then `return next(e)`.
- At most 100 runs (drop the oldest starts) and 200 spans (drop the oldest).
- Each poll, after the surfaces gate and before the ccam call: when a row is live, `await $.agent.list()` and end rows by the reconciliation ruling.
- The ccam poll stays as it is (2 s, 60 s after a missing or old ccam, the session-id list, the error texts).
- At every poll past the surfaces gate, whatever the ccam call did, and after each recorded event: the status entry counts running ccam agents plus live native rows; the pane opens itself once at the first run of either kind; the redraw timer (`$.clock.every(1000, …)` calling `$.ui.invalidate('ui.render')`) runs exactly while a row of either kind is live and `$.ui.panes()` has `ccam-agents` with `isPlaced`. The old invalidate-on-live in the poll goes.
- The root's account is the `caller` of this session's newest ccam agent that has one, else `''`.
- `ui.render` on the Pane: `layout({ …, columns: e.props.bodyColumns, rows: max(1, viewport rows − 4 − error line) })`; the error line first in `warning`; each `Line` as one `Text wrap="truncate-end" mono` holding a `Text` per piece with its `color` and `dimColor`; when there are no rows of either kind, `No agents in this session yet.` dimmed under the header.
- Command description: `Show the agents this session started: ccam agents on other accounts and Claude Code subagents`. `plugin.json` version `0.2.0`, description `Shows this session's ccam agents and Claude Code subagents as a tree with time bars, and counts the running ones in the status line.`; the marketplace entry says the same.

- [ ] **Step 1: Extend the test engine** in `register.test.tsx`: answer `agent.spawn` (`{ model: 'm', agentId: world.nextId }`), `agent.report` (`{ text: e.text }`), `agent.list` (`{ value: world.agents }`), `ui.panes` (`{ value: [{ id: 'ccam-agents', title: 'ccam agents', isShown: true, isFocused: false, isPlaced: world.placed }] }`), `ui.invalidate` (count into `world.invalidations`), and `turn.start`/`turn.complete` pass-throughs.
- [ ] **Step 2: Rewrite the tests that pinned the old rows**: `lists this session's agents on every surface` (the row matches `/└─. Task 3: add parser tests +work +2m10s/`), `moved agents name the next account` (now: the moved row shows `↪`, its continuation `after limit` with `cj`), `draws the newest first, dims finished rows and fits the pane` → `draws oldest first and fits the pane`. Keep the other existing tests as they are.
- [ ] **Step 3: Write the new failing tests:**
  - `shows Claude Code subagents under the run that started them`: two spawns, the second with `parentAgentId: 'n-1'` → the second row is indented under the first.
  - `a report ends the row with its state`: report `failed` → `✗`.
  - `a subagent that vanishes ends as stopped`: spawn, then `world.agents = []`, advance 2000 → `■` and the status entry cleared.
  - `a resumed subagent gets a new row under its earlier run`: spawn `n-1`, report `completed`, spawn with `resume: { agentId: 'n-1' }` answered `n-1` → two rows, the second under the first with `↻`.
  - `hooks only observe`: `$.agent.spawn` resolves to exactly what the engine answered; `$.agent.report` to `{ text }` as given; a teammate spawn and a workflow spawn add no row.
  - `follows the main session's turns`: `turn.start` → header `working`; `turn.complete` → `idle`; a `turn.start` with `agentId` changes nothing.
  - `status counts both kinds`: one running ccam agent and one live subagent → `ccam: 2 agents running`.
  - `redraws once a second only while a run is live and the pane is placed`: live and placed → 3 invalidations in 3000 ms; after the run ends → none in 5000 ms; live but `world.placed = false` → none.
  - `keeps at most 100 subagent runs`: 101 spawns → the stored `runs` (read with an atom of the same plugin and key) has 100, the first spawn gone.
  - `names the account once a ccam agent does`: an agent with `caller: 'home'` → header `◆ main · home`.
  - `an older ccam without follows still draws`: a listing whose entries lack `follows` → both rows under the root, no error line.
- [ ] **Step 4: Run** the mod tests: the new and rewritten ones fail.
- [ ] **Step 5: Implement** the behaviour above, the state keys and the versions.
- [ ] **Step 6: Run** tsc, validate (it lists the new hooks; refusals none) and the mod tests: all pass.
- [ ] **Step 7: Commit** `feat(plugin): ccam-agents shows subagents and continuations as one tree`

---

### Task 5: English docs, READMEs, diagram and decision log

**Files:**
- Modify: `site/content/en/features/usage.md` (line 108 example; collector steps 4-5 at lines 202-203; `updated:`), `site/lib/diagrams/usage-statusline.ts:22`, `site/content/en/docs/install.md` ("Agents pane", lines 97-105), `site/content/en/features/agent.md` (line 108 key list, the JSON sample at ~112-125, line 127, "How it works" record fields), `README.md` (lines 47 and 110), `README.ko.md` (the same two places), `docs/PLAN.md` (new entry at the end)

**Interfaces:**
- Consumes: Tasks 1-4 as built. Take every sample line from a real run (`go build ./cmd/ccam`, then `ccam statusline` fed the fixture under a temp `CCAM_HOME`), not from the spec.

- [ ] **Step 1: `usage.md`.** The example becomes a real bar row; describe the bars (8 cells, color thresholds, `NO_COLOR`), `↻` time to reset, and Fable from saved usage (dim after 1 h unless the limit record holds it at 100%). Steps 4-5: the new row and where the hint goes. Bump `updated:`.
- [ ] **Step 2: Diagram.** The end box becomes `"[work] Opus"` with sub `"5h █▉░░░░░░ 24% ↻1h52m"`.
- [ ] **Step 3: `install.md` "Agents pane".** What it now shows: the main session with working/idle, ccam agents and Claude Code subagents in one tree in start order, continuations under the run they follow (`↪` then `after limit`, `↻` for a resume), state glyphs, time bars on a wide pane, collapsed `… <n> earlier finished`, the status count of both kinds, that it opens itself at the first run of either kind, and that subagent rows last for the Claude Code process. Keep the install line, version needs and error texts.
- [ ] **Step 4: `agent.md`.** Add `follows` to the key list (the session id this run continues: the run it went on from at a usage limit, or the one `--resume` named; empty for a first run) and to the sample; update the pane sentence at line 127 and the record fields in "How it works".
- [ ] **Step 5: READMEs.** README.md line 47: the pane shows ccam agents and Claude Code subagents as a tree; line 110: `Show the account with usage bars (5h, 7d, Fable) in Claude Code's status line`. Mirror both in README.ko.md in Korean.
- [ ] **Step 6: `docs/PLAN.md`.** One Korean entry dated 2026-12-05 in the log's style: the owner's request, choices (B, layout 1), what was added (`follows`, `usage.Saved`, the bar row, the tree pane 0.2.0), the calls (spec "My calls" and this plan's Rulings), benchstat summary, and what was left out (spec Non-goals, live smoke test pending).
- [ ] **Step 7: Check.** `cd site && node scripts/gen-commands.ts && node scripts/i18n-check.ts && pnpm check`: passes with stale-translation warnings only.
- [ ] **Step 8: Commit** `docs: usage bars in the status line, the agents tree pane and follows`

---

### Task 6: The 29 other locales

**Files:**
- Modify: `site/content/<locale>/features/usage.md`, `site/content/<locale>/docs/install.md`, `site/content/<locale>/features/agent.md` for every locale except `en` (ar bn de es fa fil fr gu ha hi id it ja kn ko mr pl pt-br ru sw ta te th tr uk ur vi zh-hans zh-hant)

**Interfaces:**
- Consumes: Task 5's three English pages.

- [ ] **Step 1: Translate.** One `translate-<locale>` agent per locale, in parallel, each updating its three pages from the English sources with `site/CLAUDE.md` and `i18n/glossary.yaml`, and setting `sourceHash` from `node scripts/i18n-check.ts --hash content/en/<section>/<slug>.md`. Code blocks, the bar row, glyphs and anchors stay byte-identical to English.
- [ ] **Step 2: Check.** `cd site && node scripts/i18n-check.ts --strict && pnpm check`: pass, no stale warnings for the three pages.
- [ ] **Step 3: Commit** `docs(i18n): usage bars, the agents tree pane and follows in 29 locales`
