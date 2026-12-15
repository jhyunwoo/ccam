# All-Accounts Usage Line Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Above the Accounts table, the dashboard shows how much of all accounts' combined 5-hour, weekly and Fable capacity is used, with a bar and a percentage each.

**Architecture:** One new function in `internal/tui/accounts.go` builds the line from the reports the dashboard already holds (`d.usage`, which carry the limit records). `accountsView` puts it first when there are two or more accounts.

**Tech Stack:** Go 1.26, bubbletea v2, lipgloss v2 (the dashboard's existing `Theme`).

**Spec:** docs/superpowers/specs/2026-12-15-total-usage-design.md

## Global Constraints

- All program output is English (TestSourceHasNoHangul, TestOutputHasNoHangul).
- The launch path (`ccam <name>`) is not touched.
- Bars and percentages use the account cells' styles: `t.bar(percent, width)` and `t.percentStyle(percent)` with `%3.0f%%`.
- The line fits 80 columns.

## Review Focus

- Every account still loading or logged out: the line shows `-` for every window and `All accounts (0 of N)`, and nothing divides by zero. Test in Task 1.
- An account whose report has no Fable window: Fable averages only the accounts that have one. Test in Task 1.
- An account at its limit (100% from the limit record): counts as 100%. The record is already applied in `d.usage`; the test feeds a 100% window. Test in Task 1.
- A narrow terminal (80 columns, then 60): the line is not cut, and below the bar threshold it shows percentages only. Test in Task 1.
- The cursor and `enter` still reach the right account with the extra line above the table. Test in Task 1.

---

### Task 1: The line

**Files:**
- Modify: `internal/tui/accounts.go`
- Test: `internal/tui/dash_test.go`

**Interfaces:**
- Produces: `func (d *Dashboard) totalLine(w int) (string, bool)`. It is false with fewer than two accounts. `accountsView` puts the line first and returns the cursor line one further down.

Rules:
- An account counts when `d.usage[name]` exists and its `Limits` is not nil, whatever its status (cached values count).
- The label is `All accounts (<N>)` when every account counts, and `All accounts (<k> of <N>)` otherwise. N is `len(d.cfg.Profiles)`.
- Each window (`FiveHour`, `Weekly`, `modelWindow(l, "fable")`) is the mean `Percent` over the counted accounts whose window is `Known`. With none, the window shows `-`.
- The layout is `" " + label + "  5-hour " + cell + "   Weekly " + cell + "   Fable " + cell`, where cell is `bar + " " + pct` and pct is `%3.0f%%`.
  - The label and the window names are dim.
  - `barW = min(20, (w - fixed)/3 - 1)`, where `fixed` is the line's width without bars.
  - Below 4, there are no bars.

- [ ] **Step 1: Write the failing tests**
  - `TestTotalUsageLine` sets up personal (5-hour 70, weekly 10, Fable 100), work (5-hour 20, weekly 100, no Fable) and side (logged out). At 120 columns the screen has `All accounts (2 of 3)`, `5-hour`, ` 45%`, `Weekly`, ` 55%`, `Fable` and `100%` on one line, above the line with `Account`. When side also reports (5-hour 0, weekly 0), it shows `All accounts (3)` and `5-hour` at ` 30%`.
  - `TestTotalUsageLineNarrow`: at 80 columns the line holds `Fable` and its percent and is at most 80 columns wide. At 60 columns it holds no `█`/`░` and still shows the three percentages.
  - `TestTotalUsageLineNoData`: while every report is missing, the line reads `All accounts (0 of 3)` with `-` for each window.
  - `TestTotalUsageLineOneAccount`: a config with one account shows no `All accounts`.
  - `TestTotalUsageCursor`: after `j`, `enter` launches work (`Result().Profile == "work"`).
- [ ] **Step 2: Run them to see them fail.** Run: `go test ./internal/tui/ -run TotalUsage`. Expected: FAIL (no `All accounts`).
- [ ] **Step 3: Implement** `totalLine` and the change in `accountsView`.
- [ ] **Step 4: Run** `go test ./internal/tui/ ./internal/e2e/`. Expected: PASS.
- [ ] **Step 5: Commit** `feat(tui): the Accounts tab shows how much of all accounts' limits is used`.

### Task 2: Documentation

**Files:**
- Modify: `site/content/en/features/dashboard.md`. Add the line to the first `console` sample, and add a sentence to the paragraph on the usage columns about how it is computed: the mean of the accounts with data, an account at its limit as 100%, `(k of N)`, Fable only over accounts that have it. Set `updated: 2026-12-15`.
- Modify: the same page in the 29 other locales, through the translate agents (`translation: machine`, `sourceHash`).
- Modify: `docs/PLAN.md`. Add a section `## 2026-12-15: 대시보드의 전체 계정 사용량 줄`.

- [ ] **Step 1:** Write the English page and the PLAN.md section.
- [ ] **Step 2:** Translate.
- [ ] **Step 3:** Run `node scripts/i18n-check.ts && scripts/site.sh --no-deploy`. Expected: `i18n: ok` and `site: ok (not deployed)`.
- [ ] **Step 4:** Commit the English page first, then the translations.

## Final checks

Run `scripts/ci.sh`. Expected: `ci: ok`.
