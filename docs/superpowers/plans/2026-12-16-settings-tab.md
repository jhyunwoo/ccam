# Dashboard Settings Tab Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A new last dashboard tab, `Settings`, where ↑/↓ moves between six options (use priorities, four strategies, auto_switch) and Enter turns one on or off / chooses it; `P`, `b` and `w` leave the Accounts tab.

**Architecture:** One new file `internal/tui/settingstab.go` with the tab's view and keys, following the Folders tab (`foldersView`/`foldersKey` in `internal/tui/tabs.go`). It calls the Backend methods that already exist (`SetUsePriority`, `SetStrategy`, `SetAutoSwitch`). `dash.go` gains the tab constant and wiring; `accounts.go` loses the three keys.

**Tech Stack:** Go 1.26, bubbletea v2 (`charm.land/bubbletea/v2`), `github.com/charmbracelet/x/ansi`.

**Spec:** `docs/superpowers/specs/2026-12-16-settings-tab-design.md`

## Global Constraints

- Every program string is English; no Hangul in Go source outside tests (TestSourceHasNoHangul, TestOutputHasNoHangul).
- Code, comments and commits in English. Comments in the repo's style: full sentences saying why.
- No Backend interface change, no config format change.
- auto_switch is never turned on without the existing `Turn auto_switch on?` confirm; on Windows (`d.goos == "windows"`) it is never saved.
- Commits end with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- Tests: `go test ./internal/tui/` while working; `go test ./...` and `golangci-lint run` before the last commit of a task.

## Review Focus

1. No accounts at all: the Settings tab still changes settings (Accounts' `p == nil` early return must not apply). Test in Task 1 (`TestSettingsWithNoAccounts`).
2. A short terminal: the cursor row stays on screen when it moves to auto_switch (body passes the cursor line to `window`). Test in Task 1 (`TestSettingsTab`, height 12).
3. An 80-column terminal: every tab name stays whole on the tab line now that there are eight. Test in Task 1 (`TestTabNamesFit80`).
4. `auto_strategy` written out as `headroom`, or a value ccam does not know: Enter on the current row writes nothing (a write drops config.toml comments); with an unknown value no row is marked and Enter on Most room now writes `headroom`. Test in Task 1 (`TestSettingsStrategy`).
5. The Korean layout: j/k (ㅓ/ㅏ) move in the Settings tab like j/k. Test in Task 1 (`TestKoreanKeysMatchEnglish` case).

---

### Task 1: Settings tab in the dashboard

**Files:**
- Create: `internal/tui/settingstab.go`
- Modify: `internal/tui/dash.go`, `internal/tui/accounts.go`
- Test: `internal/tui/dash_test.go`, `internal/tui/layouts_test.go`, `internal/tui/signinstab_test.go` (and any other test that reaches a tab by wrapping left from Accounts)

**Interfaces:**
- Produces: `tabSettings` (= 7, after `tabHealth`); `func (d *Dashboard) settingsView(w int) ([]string, int)`; `func (d *Dashboard) settingsKey(k tea.KeyPressMsg) tea.Cmd`.
- Consumes: `strategies`, `strategyIndex`, `autoSwitch` (now in `accounts.go`; move them into `settingstab.go`), `d.after`, `d.moveCursor`, Backend `SetUsePriority`/`SetStrategy`/`SetAutoSwitch`.

**Rows** (cursor index → option). Headings are view lines only; the cursor never lands on them, so `rowCount(tabSettings)` is 6 and the shared `moveCursor` works unchanged.

```
 Priority
 ❯ [✔] Use priorities         lowest priority number first (p on Accounts)      ← 0
                                                                                (blank)
 Choose accounts by
   (●) Most room now          the least 5-hour use, then weekly                 ← 1..4 = strategies[0..3]
   ( ) Weekly reset soonest   waste no weekly quota
   ( ) 5-hour reset soonest   waste no 5-hour quota
   ( ) Even weekly use        the most weekly quota left per day
                                                                                (blank)
 At a usage limit
   [ ] auto_switch            move a session to another account with room       ← 5
```

- Headings in `t.bold()`. Check box `[ ]` / `"[" + t.success().Render(symOK) + "]"` as in `editorRow` (groupstab.go). Radio `( )` / `"(" + t.success().Render(symItem) + ")"`. Cursor row: `t.accent().Render(symCursor) + " "` and the label in accent, as in `checklist.styled`. Label column padded to the widest label; the about text in `t.dim()`. Strategy abouts are `strategies[i].about`.
- A strategy row is marked only when it is current *and known*: `d.cfg.AutoStrategy == "" || strategies[cur].value == d.cfg.AutoStrategy` (the rule `strategyDialog` uses today).
- Windows: the auto_switch row is `t.inactive().Render("[ ] auto_switch")` and the about is `ignored on Windows`, as `editorRow` draws a blocked row.
- `tabNames` gains `"Settings"`; `tabAbout` gains `"How ccam chooses accounts and what it does at a usage limit."`. `cursor` and `loaded` become `[8]`.
- Key line on the tab: `[]string{"enter to change", "↑/↓ to move"}`. `?` rows: `{"enter", "turn on or off, or choose"}`.

**Enter, by cursor row:**
- 0: what `P` does today (same notices: `priority is on: the lowest number with room goes first` / `priority is off: accounts are chosen by usage alone`).
- 1..4: what `strategyDialog`'s `onPick` does today, for `strategies[row-1]`: nothing when that row is current and known; else `SetStrategy`, notice `accounts are now chosen by <lower-case name> (<value>)`. Delete `strategyDialog` (it has no other caller).
- 5: `d.autoSwitch()` unchanged (confirm to turn on, off at once, Windows notice `auto_switch is ignored on Windows`).

**Accounts tab:** remove `P`, `b`, `w` from `accountsKey`, the help rows `P`, `b`, `w`, and `"b for how n chooses"` from the key line. `p` stays; its hint becomes `1 or more, a lower number first, while priorities are on (Settings tab); leave it empty for none`, and its added notice `; turn priorities on in the Settings tab` (was `; press P to turn priority on`). The tab line's status labels stay as they are.

**Tab line at 80 columns:** eight tab names joined by `" "` need 83 columns. When `" " + strings.Join(tabs, " ")` is wider than `w-1`, join them with `""` instead (76 columns). The labels keep their rule (only where there is room).

- [ ] **Step 1: Write the failing tests** in `dash_test.go`. Reach the tab with `press(t, m, "left")` (left wraps from Accounts to the last tab). Use `newFake`, `dash`, `screen`, `tabLineOf` as the existing tests do.

  - `TestSettingsTab`: on Settings, `screen` contains `Priority`, `Choose accounts by`, `At a usage limit`, `Use priorities`, all four strategy names and `auto_switch`; the line holding `symCursor` holds `Use priorities`. After `down`: the cursor line holds `Most room now`. After `end`: `auto_switch`; `home`: `Use priorities`; `up` at the top stays on `Use priorities`. With `tea.WindowSizeMsg{Width: 80, Height: 12}`, after `end` the screen still shows the `auto_switch` line. The key line contains `enter to change`; `?` shows `turn on or off, or choose`.
  - `TestSettingsPriority`: `enter` on row 0 → last of `f.calls` is `use priority true`, `f.cfg.UsePriority`, screen contains `priority is on: the lowest number with room goes first` and the row's `[✔]`; `enter` again → `use priority false` and `priority is off: accounts are chosen by usage alone`.
  - `TestSettingsWithNoAccounts`: `f.cfg.Profiles = nil` (and `Default = ""`, groups emptied so `Resolve` passes, or a fresh `config.Config{}`), Settings, `enter` → `f.cfg.UsePriority` is true.
  - `TestSettingsStrategy`: port `TestStrategyDialog` (same usage reports and `n` results). `down, down, enter` → `f.cfg.AutoStrategy == "expiring-weekly"`, last call `strategy expiring-weekly`, notice `accounts are now chosen by weekly reset soonest (expiring-weekly)`, `tabLineOf` ends `by weekly reset · auto_switch off`, the `(●)` mark is on the Weekly reset soonest line; back on Accounts `n` launches `side`. Enter on the current row → no new call. Back to Most room now → `strategy headroom`, `AutoStrategy == ""`, no `by ` in the tab line, `n` launches `work`. `AutoStrategy = "headroom"` → the Most room now line holds `(●)`, Enter writes nothing. `AutoStrategy = "random"` → no line holds `(●)`, no `by ` label, Enter on Most room now → `strategy headroom`.
  - `TestSettingsAutoSwitch`: port `TestAutoSwitchKey` with `end, enter` in place of `w`: linux → `Turn auto_switch on?` and `https://ccam.dev/en/features/auto-switch` on screen, nothing saved; `esc` → no calls; `enter, enter` → on, `auto_switch is on: `, tab line ends `auto_switch on`; `enter` → off at once, `auto_switch is off: `. windows → the row says `ignored on Windows`, `enter` → `auto_switch is ignored on Windows`, no call.
  - `TestAccountsKeysMoved`: on Accounts, each of `P`, `b`, `w` → no new call and no dialog (screen equal to before the key). `?` contains none of `turn priority on or off`, `how accounts are chosen`, `auto_switch on or off`. The key line at width 120 has no `b for`. `p`'s dialog shows `Settings tab`.
  - `TestTabNamesFit80`: width 80, for every tab, the tab line contains every name in `tabNames` and no `symMore`.

- [ ] **Step 2: Run them and see them fail**

  Run: `go test ./internal/tui/ -run 'TestSettings|TestAccountsKeysMoved|TestTabNamesFit80'`
  Expected: FAIL (no Settings tab; `P` still saves).

- [ ] **Step 3: Implement** `settingstab.go`, the `dash.go` wiring (constant, names, about, arrays, `rowCount`, `key` dispatch, `body`, `keysLine`, `helpView`, tab-line join) and the `accounts.go` removals, as specified above.

- [ ] **Step 4: Bring the old tests along**
  - Delete `TestAutoSwitchKey`, `TestStrategyDialog`, `TestStrategyDialogFits80` (ported above). In `TestPriority` replace each `P` with going to Settings, `enter`, and back to Accounts (`right`).
  - Every test that wraps left from Accounts to reach Health, Sign-ins or Extensions needs one more `left` (`TestTabsHelpAndHealth`, `TestScreensFit`, the sequence at `dash_test.go:1620`, `layouts_test.go:146`, `signinstab_test.go:38,379,507`); check each by what the test expects to see.
  - `TestScreensFit`: also `{"left"}` and `{"left", "end", "enter"}` (the confirm dialog).
  - `TestTabLineSaysWhetherAutoSwitchIsOn` and `TestStrategyLabelFits`: the tab names now end in `Settings`; the auto_switch label's least widths (now 89 and 90) move by the new tab's width (measure and update the numbers and the `d.width = 90` comment); skip `tabSettings` when counting `auto_switch` on the screen (the tab has its own row).
  - `TestHomeDialogWaits`: open another dialog than `b` (e.g. `o`) and assert its title.
  - `TestKoreanKeysMatchEnglish`: drop `{"P"}`, `{"b"}`, `{"b","j","enter"}`; add `right(7, "j", "j", "enter")` and `right(7, "j", "k")`.
  - `TestEveryTabSaysWhatItIsFor` passes with the new about.

- [ ] **Step 5: Run the package and the whole suite**

  Run: `go test ./internal/tui/ && go test ./... && golangci-lint run`
  Expected: all PASS, no lint findings.

- [ ] **Step 6: Commit**

```bash
git add internal/tui/
git commit -m "feat(tui): a Settings tab for priorities, the strategy and auto_switch"
```

---

### Task 2: English documentation

**Files:**
- Modify: `site/content/en/features/dashboard.md`, `site/content/en/features/auto-switch.md`, `site/content/en/docs/account-selection.md`, `site/content/en/docs/commands.md`, `docs/PLAN.md`

**Interfaces:**
- Consumes: Task 1's strings (tab name, row labels, key line, notices) and the measured widths from `TestTabLineSaysWhetherAutoSwitchIsOn`.

- [ ] **Step 1: dashboard.md** — add `Settings` to the three tab-line drawings (lines with `Accounts   Agents   Groups …`); a `Settings` row in the Tabs table (what it shows: priorities, how accounts are chosen, auto_switch; keys: `↑`/`↓` move, `enter` turn on or off / choose); remove the `P`, `b`, `w` rows from the Accounts keys table and say in the `p` row that priorities only count while turned on in the Settings tab; in the paragraph under the tab names, `w` on the Accounts tab → the Settings tab, and "about 90 columns" → the measured width; a short `## The Settings tab` section with a drawing of the six rows (as in Task 1) and their rules (Enter saves to `config.toml` at once; auto_switch asks first when turning on and is ignored on Windows; the strategy rows are `auto_strategy`, Use priorities is `use_priority`).
- [ ] **Step 2: auto-switch.md** — step 2: turn it on in the dashboard's Settings tab (select `auto_switch`, Enter, confirm) instead of `w` on the Accounts tab.
- [ ] **Step 3: account-selection.md and commands.md** — `b` → the dashboard's Settings tab (lines 65, 171 and commands.md 76); `P` → the Settings tab's `Use priorities` (line 82; `p` still sets the number).
- [ ] **Step 4: docs/PLAN.md** — a `## 2026-12-16: 대시보드 Settings 탭` entry in the style of the one above it: the owner's request, what moved, the 80-column tab-line join, the calls made.
- [ ] **Step 5: Check**

  Run: `cd site && node scripts/i18n-check.ts --hash content/en/features/dashboard.md` (it runs) and `grep -rn '`w`\|`b`\|`P`' content/en` shows no dashboard key left behind.

- [ ] **Step 6: Commit**

```bash
git add site/content/en docs/PLAN.md
git commit -m "docs: the dashboard's Settings tab"
```

---

### Task 3: Translations

**Files:**
- Modify: `site/content/<lang>/features/dashboard.md`, `…/features/auto-switch.md`, `…/docs/account-selection.md`, `…/docs/commands.md` for the 29 languages other than `en`.

**Interfaces:**
- Consumes: Task 2's English pages.

- [ ] **Step 1:** For each language, run the `translate-<lang>` agent on the four changed English pages: update only the changed passages, keep `translation: machine`, set `sourceHash` from `node scripts/i18n-check.ts --hash content/en/<section>/<slug>.md`.
- [ ] **Step 2: Check**

  Run: `cd site && pnpm check`
  Expected: PASS (i18n check sees every sourceHash current).

- [ ] **Step 3: Commit**

```bash
git add site/content
git commit -m "docs(site): translate the dashboard's Settings tab"
```
