# Agents flow pane and usage bars: design

Date: 2026-12-05. Branch: `feat/agents-flow-pane` (from main at a0b16582, ccam v0.17.0).

## Intent

The owner opened the `ccam-agents` pane (released in v0.17.0) and found that it
works but does not show running agents well. In their words, they want it to
show beautifully that the agents are connected to each other, that is, the
main session and its subagents and how they interact, in the side panel. Today
the pane is a plain text table: state, account, elapsed time and task, newest
first, one row per run.

They also find the status line unintuitive: for the session's account it shows
percentages only (`[work] · Opus · 5h 24% · 7d 41%`). They want progress bars
for the 5-hour, weekly and Fable usage, each with the time left until that limit
resets.

The goal behind both: see at a glance who is doing what for this session, and
how much room the account has left.

## Decisions the owner made

- **B:** the pane shows both kinds of subagent in one tree. That means ccam
  agents (runs of `ccam agent` as other accounts) and Claude Code's own subagents
  (the Agent tool: Explore, general-purpose, plugin agents, forks).
- **Layout 1:** a tree with a time bar per row, rather than a lane timeline or
  cards.

## My calls (presented to the owner, not objected to; open to correction)

- The status line bars are drawn by ccam's own `ccam statusline` command (Go),
  not by the mod. The status line the owner sees is that command's output, and
  this way every ccam user gets the bars, whether or not the mod is installed.
- ccam records gain one field, `follows`, so the pane can draw a run that went
  on after a usage limit, or a `--resume`, as the continuation of the run it
  came from.
- The changed docs pages are translated into all 29 other locales in the same
  change, as v0.17.0 did. The reason is that CI's `pnpm check` treats structural
  differences between locales as errors.

## Goals

### The pane (plugin `ccam-agents`)

Sketch at a wide dock (about 70 columns):

```
 ◆ main · c3  working          3 running · 4 done · 1 failed
                                    ├──────── 20m ────────┤
 ◆ main  c3                  ▕█▌  ██▌    █▊      ███▶
 ├─↪ Task 3: parser   c2 2m10s           ▕████▏
 │ └─⠹ after limit    c4 1m02s                ▕██▶
 ├─✓ Review Task 2    c5 2m40s      ▕████▏
 ├─◇ Explore: usages  ·    38s   ▕█▏
 │ └─◇ general-purpose ·   12s    ▕▏
 └─✗ Task 1 fix       c2 failed ▕██▏
```

Sketch at a narrow dock (about 40 columns), where the time bars drop out:

```
 ◆ main · c3  working     3 running
 ├─↪ Task 3: parser        c2 2m10s
 │ └─⠹ after limit         c4 1m02s
 ├─✓ Review Task 2         c5 2m40s
 ├─◇ Explore: usages       ·    38s
 └─✗ Task 1 fix            c2 failed
```

What the pane shows:

1. **A root row for the main session.** It shows the account (see "Left to the
   builder") and whether the main session is working or idle, from
   `turn.start`, `turn.complete` and `turn.abort`. A header line counts the runs
   by state.
2. **One row per subagent run this session started**, nested under the run or
   session that started it:
   - **ccam agents** come from `ccam agent --list --session <ids> --json`, the
     same poll as today. They hang under the root.
   - **Claude Code subagents** come from the `agent.spawn` and `agent.report`
     events. `await next(e)` on `agent.spawn` gives the `agentId`, and
     `e.parentAgentId` gives the parent. A subagent started inside another
     subagent hangs under it, so the tree can be more than one level deep.
   - **A ccam run whose `follows` names another run** hangs under that run.
     - Each row keeps its own state glyph and bar. A moved run shows `↪` in
       the warning color, and its bar ends at its `ended_at`. Its continuation
       shows the spinner and a `▶` bar head while it runs.
     - When the earlier run is `moved`, the continuation's title is
       `after limit` (it would only repeat the task) and its badge names the
       new account.
     - Otherwise it is a `--resume`, and the row shows `↻` and the follow-up's
       own title.
     - A run whose `follows` names a run not in the list hangs under the root.
   - **A Claude Code subagent that is resumed** (`agent.spawn` with
     `resume.agentId`) gets a new row under its earlier run, drawn like a ccam
     resume (`↻`).
   - **A Claude Code subagent row that never gets an `agent.report`** must
     still end: the pane checks its live rows against `$.agent.list()` at
     each poll, and a live row whose agent is gone ends as `stopped`. This
     covers an interrupt, a killed background agent and a mod reload mid-run.
     So a row can never stay live forever and keep the redraw timer going.
3. **Each row has these parts:**
   - tree connectors (`├─ │ └─`)
   - a state glyph: an animated spinner while running or waiting, `✓` done,
     `✗` failed, `■` stopped, `↪` moved
   - the title: the ccam record's title, or the subagent's `description` with
     its `subagentType`
   - an account badge: the account name for ccam agents, or `·` for Claude
     Code subagents, which run as the session's own account
   - the elapsed time
4. **Time bars on wide panes.** All rows share one time axis, from the earliest
   shown start to now, and an axis line labels the span. Each row's bar runs
   from its start to its end, or to now with a `▶` head while it runs. Eighth
   blocks give sub-cell precision. The root row's bar shows the main session's
   working spans, so you can see when it dispatched and when it waited.
5. **Colors from theme keys, never hex**, so light and dark themes both work:
   - Each account gets a stable color, from a hash of its name, out of a
     palette of theme keys (for example suggestion, claude, permission,
     planMode, autoAccept, ide, merged, remember).
   - States: done `success`, failed `error`, moved `warning`, stopped
     `inactive`.
   - Finished rows dim their text but keep the glyph color.
6. **Order and overflow.** Rows are in start order, oldest at the top, so the
   tree reads like the session's story. When there are more rows than room, the
   oldest finished top-level runs collapse into one line,
   `… <n> earlier finished`. Live rows are never collapsed.
7. **Width degrades in order.** The time bars go first, then the elapsed
   column. The title is truncated last. Every line fits `bodyColumns`.
8. **Motion only when something moves.** While the pane is placed and a run is
   live, the pane redraws once a second (spinner, elapsed time, bar heads).
   Otherwise there is no redraw timer. The ccam poll stays at 2 s, and the
   surfaces gate stays: no polling in a headless `claude -p`.
9. **The mod's status entry** counts running runs of both kinds:
   `ccam: <n> agent(s) running`.
10. **Claude Code subagent runs and the main session's working spans live in
    `$.state`**, so a reload of the mod keeps them. They are capped at the 100
    newest runs and 200 spans. "Session" here means the Claude Code process:
    `/clear` and `/resume` change the session id but keep every row, as the
    ccam poll already does with its earlier ids. A new process starts empty. The `agent.spawn` and `agent.report` hooks only observe:
    - they return what `next` returned
    - they never deny, rewrite or consume
    - when the hook's own code fails, the spawn or report goes on unchanged

### `follows` (ccam, Go)

- `agentRecord` gets `Follows string` (`json:"follows,omitempty"`): the session
  id this run continues.
  - After a move, it is the previous run's id.
  - On `--resume <id>`, it is that id.
  - A first dispatch leaves it empty.
- `agentListEntry` gets `follows` (always present, `""` when none), next to
  `moved_to`. Docs that list the JSON keys add it.
- Nothing else about recording or listing changes.

### The status line (ccam, Go)

`ccam statusline` without `--wrap` prints one row:

```
[c3] Opus  5h ███▎░░░░ 41% ↻1h52m  7d █▌░░░░░░ 18% ↻4d3h  Fable ▊░░░░░░░ 9% ↻4d3h
```

- **Bars:**
  - 8 cells, filled linearly: `percent / 100 × 64` eighths, rounded to the
    nearest eighth. Full cells are `█`, the partial cell is one of `▏▎▍▌▋▊▉`,
    and the rest is `░`. A value above 0% that rounds to nothing still shows
    `▏`, and a value from 100% up fills all 8 cells. This rule is binding:
    tests and the docs example use it.
  - SGR colors: green below 70%, yellow from 70% to below 90%, red from 90%. The
    90% threshold is the same as the existing `hintAt`.
  - With `NO_COLOR` set, the bars and text are the same, with no color.
- **Percent:** a whole number, as today.
- **Reset:** `↻` and the time left, as `42m`, `1h52m` or `4d3h`. It is left out
  when the window has no reset time.
- **Sources:**
  - **5h and 7d** come from Claude Code's status line JSON, as today, which also
    carries the reset times.
  - **Fable** comes from ccam's saved usage for this account: the model window
    whose name contains `fable`, which is how ccam records the endpoint's
    `seven_day_overage_included`. The statusline makes no network call.
  - **Which saved files:** read Fable the way `ccam usage --source cache` reads
    one account, through the `usage` package's own code rather than a second
    parser:
    - the newer of the saved lookups (`<name>.json`, `<name>.claude.json`);
    - then the usage-limit overlay (`<name>.limit.json`) with its existing
      rules, including the lift after `liftDelay`.

    That is at most three small files for this one account.
  - Fable is shown only when known and not past its reset. It is dimmed when the
    saved lookup it came from is more than 1 hour old, judged by that lookup's
    time (my call).
  - A Fable value that the usage-limit overlay forces to 100% is not dimmed:
    it comes from Claude Code's own limit row and holds until its reset.
  - A window that is not known is left out, as today.
- **The hint** `→ ccam next --auto --continue` still ends the row at 90% or
  more when there is another account.
- **Unchanged:** `--wrap` output and the saving of the status line's numbers.
  It stays fast: no network, and nothing read beyond config.toml and this
  account's saved usage.

### Docs

The status line and pane docs are updated:
- `site/content/en/features/usage.md`: the example line, and steps 4 and 5 of
  the status line collector.
- The `usage-statusline` diagram's text, in `site/lib/diagrams/usage-statusline.ts`.
- `site/content/en/docs/install.md`: the "Agents pane" paragraph.
- `site/content/en/features/agent.md`: the `--list` JSON keys and sample, and
  the "Watching agents" section's description of the pane.
- The README lines that describe these, if any.

The same paragraphs are translated in all 29 other locales. A Korean decision
entry goes into `docs/PLAN.md`.

## Non-goals

- A lane timeline or cards (the owner chose layout 1).
- Agents of other sessions, or of a session that moved to another process.
- Attaching a ccam agent to the Claude Code subagent that ran it: ccam agents
  always hang under the root.
- Bars in `--wrap` mode.
- A status line drawn by the mod (the `StatusLine` render hook).
- Actions in the pane (stop, resume, open a transcript).
- Keeping Claude Code subagent runs after the session ends.

## Anti-goals (a failure even if it technically works)

- The pane costs something while nothing runs: polling in `-p`, or a redraw
  loop with nothing live.
- A failed or stopped run that is easy to miss.
- A status line that shows a stale Fable number as if it were fresh.
- A slower status line: any network call, or reading more than this account's
  saved usage.
- A hook that changes how Claude Code spawns subagents or delivers their
  reports.
- Any line wider than the pane, or escape sequences in pane text.

## Constraints

From CLAUDE.md and the project:
- All program output, code, comments and commits are in English, with no Hangul
  (TestSourceHasNoHangul, TestOutputHasNoHangul). Box-drawing and block
  characters are fine.
- File writes use `fsutil.AtomicWrite`.
- Tests never touch the real `~/.claude` or `~/.local/share/ccam`.
- A change to usage lookups puts benchstat results in the commit message. The
  statusline's new read of saved usage counts, so benchmark `ccam statusline`
  before and after.
- The mod targets the 2.1.336 mod API types. It must pass `claude plugin test`,
  `claude plugin validate` and `tsc -p`. The plugin version goes up (0.2.0),
  and the `ccam` plugin is untouched.
- Go 1.26; `go test ./...` and `golangci-lint run` must pass.

## Approaches considered

**Pane layout:**
1. **Tree with time bars (chosen).** Hierarchy on the left and parallelism on
   the right. It degrades to a plain tree in a narrow dock.
2. **Lane timeline.** One lane per run, with arrows at dispatch and return. It
   has the strongest sense of interaction, but needs more than 70 columns, and
   titles get cut hard in a dock.
3. **Cards.** A bordered box per run. It is rich, but takes 4 rows a run, so
   only about 5 fit. Dropped.

**Status line:**
1. **ccam statusline prints colored bars (chosen).** Every ccam user gets them,
   with or without the mod.
2. **The mod redraws Claude Code's `StatusLine`.** Only mod users would see it,
   it duplicates ccam's logic, and it is terminal-only. Dropped.

## Left to the builder

- **The root row's account.** Use the `caller` field of this session's ccam
  agents. Before the first ccam agent, the root shows `main` alone, unless a
  cheap way to learn the account turns up.
- Exact glyphs, spinner frames, palette order, the axis label format and the
  collapse wording, within the rules above.
- Whether Claude Code's status line JSON carries the terminal width. If it
  does, the status line may move Fable or the hint onto a second row when one
  row would not fit.
- How workflow agents without an `agentId`, and teammates, appear: include them
  when the events give enough to draw a row, skip them otherwise.
