# Weekly-reset strategy and the dashboard's choice of it: Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the `expiring-weekly` strategy (the account whose weekly window resets soonest) and let the user choose the strategy in the `ccam` dashboard with `b`.

**Architecture:** The strategy is one more case of `usage.Policy` (`internal/usage/choose.go`), so every chooser (`next --auto`, the dashboard's `n`, `--fallback`, `pick`, `agent`, `auto_switch`, the relay, the last line of `ccam usage`) gets it at once. The dashboard opens a `choiceDialog` on `b` and saves the choice through a new `Backend.SetStrategy`, which writes `auto_strategy`, exactly as `SetUsePriority` writes `use_priority`.

**Tech Stack:** Go 1.26, bubbletea v2 (`internal/tui`), cobra (`internal/cli`), the vinext site under `site/`.

**Spec:** `docs/superpowers/specs/2026-12-15-weekly-reset-strategy-design.md`

## Global Constraints

- Program output, code, comments and commit messages are English; no Hangul in non-test Go sources under `cmd/` and `internal/` (TestSourceHasNoHangul, TestOutputHasNoHangul).
- The strategy value is `expiring-weekly`; `auto_strategy` and `--strategy` stay, and `headroom`, `expiring`, `balance` behave as today.
- Config writes go through `backend.update` (which saves with `fsutil.AtomicWrite`); `headroom` is saved as an empty `auto_strategy`.
- The launch path (`ccam <name>`) is not touched, so no benchmark is needed.
- Tests never touch the real `~/.claude` or `~/.local/share/ccam` (they run under `CCAM_HOME` in a temp dir, as the existing helpers do).
- Every commit message ends with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Review Focus

- A saved weekly reset time already in the past (old saved usage): that week has started over and its next reset is unknown, so the account goes last, not first. Test in Task 1.
- No account has a known weekly reset (a new account, a week not started): the choice falls back to the least 5-hour use, and the reason says the reset is unknown. Test in Task 1.
- The account whose week resets soonest is at or over `auto_max_usage`, or its `--model` window is full: it is not taken while another account is below; when every account is over, `headroom` decides, as for the other strategies. Test in Task 1.
- `config.toml` holds a strategy ccam does not know (a typo): the dashboard opens `b` with the cursor on headroom, shows no strategy label, and choosing one fixes the file. Test in Task 2.
- A narrow terminal with priority on, a strategy and auto_switch: labels drop from the front (priority first, then the strategy), are never cut, and the tab line never exceeds the width. Test in Task 2.

---

### Task 1: The `expiring-weekly` strategy

**Files:**
- Modify: `internal/usage/choose.go`
- Modify: `internal/cli/choose.go` (the `--strategy` help)
- Test: `internal/usage/choose_test.go`, `internal/cli/usage_test.go`

**Interfaces:**
- Produces: `usage.ExpiringWeekly = "expiring-weekly"` (exported const beside `Headroom`, `Expiring`, `Balance`), used by Task 2.

- [ ] **Step 1: Write the failing tests**

In `TestPolicyChoose`, add these cases (helpers `rep`, `weekIn` exist; `rep` sets the weekly reset 72h ahead, `week < 0` leaves the week unknown; `h := time.Hour`):

```go
{"expiring-weekly takes the soonest weekly reset", Policy{Strategy: ExpiringWeekly}, []*Report{rep("a", 10, h, 10), weekIn(rep("b", 60, h, 80), 24*h)}, "b"},
{"expiring-weekly puts an unknown week last", Policy{Strategy: ExpiringWeekly}, []*Report{rep("a", 50, h, -1), weekIn(rep("b", 60, h, 80), 48*h)}, "b"},
{"expiring-weekly puts a passed reset last", Policy{Strategy: ExpiringWeekly}, []*Report{weekIn(rep("a", 10, h, 10), -h), weekIn(rep("b", 60, h, 80), 48*h)}, "b"},
{"expiring-weekly breaks a tie by 5-hour use", Policy{Strategy: ExpiringWeekly}, []*Report{rep("a", 40, h, 10), rep("b", 20, h, 10)}, "b"},
{"expiring-weekly with no known reset goes by 5-hour use", Policy{Strategy: ExpiringWeekly}, []*Report{rep("a", 40, h, -1), rep("b", 20, h, -1)}, "b"},
{"expiring-weekly still skips full", Policy{Strategy: ExpiringWeekly}, []*Report{weekIn(rep("a", 100, h, 10), 24*h), rep("b", 50, h, 10)}, "b"},
{"expiring-weekly keeps below the threshold first", Policy{Strategy: ExpiringWeekly, MaxUsage: 80}, []*Report{weekIn(rep("a", 10, h, 85), 24*h), rep("b", 50, h, 10)}, "b"},
{"expiring-weekly over the threshold goes by headroom", Policy{Strategy: ExpiringWeekly, MaxUsage: 30}, []*Report{weekIn(rep("a", 60, h, 40), 24*h), rep("b", 40, h, 40)}, "b"},
{"expiring-weekly counts a full model window", Policy{Strategy: ExpiringWeekly, Model: "opus"}, []*Report{
	weekIn(rep("a", 10, h, 10, Scoped{Name: "Opus", Window: Window{Percent: 100, Known: true}}), 24*h),
	rep("b", 50, h, 10),
}, "b"},
```

In `TestPolicyWhy` (where `a := rep("a", 12, 42*time.Minute, 41)`), add:

```go
{Policy{Strategy: ExpiringWeekly}, a, []*Report{a, b}, "its week resets first, in 3d 0h (41% of its week used)"},
{Policy{Strategy: ExpiringWeekly}, rep("c", 12, time.Hour, -1), nil, "its weekly reset is unknown (12% of its 5 hours used)"},
```

In `TestPolicyUse`, add:

```go
{Policy{Strategy: ExpiringWeekly}, a, "its week resets in 3d 0h (41% of its week used)"},
{Policy{MaxUsage: 10, Strategy: ExpiringWeekly}, a, "12% of its 5 hours used"},
```

In `TestPolicyCheck`, also require `(Policy{Strategy: ExpiringWeekly}).Check() == nil`, and that the error for `{Strategy: "random"}` contains `"expiring-weekly"`.

In `TestNextAutoPicksLowest` (`internal/cli/usage_test.go`), after the balance run: every week in that fake is 10% and resets at the same time, so the 5-hour use breaks the tie:

```go
out, errOut, code = c.run("", "--dry-run", "next", "--auto", "--strategy", "expiring-weekly")
if code != 0 || !strings.Contains(out, c.p.ProfileDir("side")) || !strings.Contains(errOut, "its week resets first") || !strings.Contains(errOut, "(10% of its week used)") {
	t.Fatalf("%d out=%s err=%s", code, out, errOut)
}
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/usage/ -run 'TestPolicy' && go test ./internal/cli/ -run TestNextAutoPicksLowest`
Expected: build failure `undefined: ExpiringWeekly`, then (once the const exists) the new cases fail.

- [ ] **Step 3: Implement in `internal/usage/choose.go`**

- Const `ExpiringWeekly = "expiring-weekly"` with a comment: the soonest weekly reset, so the week's quota is not left unused.
- `Check` accepts it; its message becomes `auto_strategy must be "headroom", "expiring", "expiring-weekly" or "balance", not %q`. Update the `Policy.Strategy` field comment.
- `func weekResetIn(r *Report, now time.Time) time.Duration`: time until `r.Limits.Weekly.ResetsAt`; the max duration (`1<<63 - 1`, as `resetIn`) when the week is not `Known`, the time is zero, or it is not after `now`.
- `before`: a `case ExpiringWeekly` comparing `weekResetIn`, smaller first; ties fall through to `fewer`.
- `why`, below `MaxUsage`: `its week resets first, in <Duration> (<N>% of its week used)` when the reset is known, else `its weekly reset is unknown (<N>% of its 5 hours used)`. Use `Duration(...)` and `%.0f%%` as the other cases do.
- `Use`, below `MaxUsage`: `its week resets in <Duration> (<N>% of its week used)` when known; otherwise the plain 5-hour text it already returns.

In `internal/cli/choose.go`, the `--strategy` help names the four values: `headroom (least weekly usage within 3 points of the lowest 5-hour usage), expiring (soonest 5-hour reset), expiring-weekly (soonest weekly reset) or balance (weekly quota that would go unused first) (config: auto_strategy)`.

- [ ] **Step 4: Run the tests to see them pass**

Run: `go test ./internal/usage/ ./internal/cli/`
Expected: `ok` for both.

- [ ] **Step 5: Commit**

```bash
git add internal/usage/choose.go internal/usage/choose_test.go internal/cli/choose.go internal/cli/usage_test.go
git commit -m "feat(usage): expiring-weekly strategy takes the soonest weekly reset"
```

---

### Task 2: Choosing the strategy in the dashboard

**Files:**
- Modify: `internal/tui/dash.go` (Backend interface, tab-line labels, help rows)
- Modify: `internal/tui/accounts.go` (key `b`, the dialog)
- Modify: `internal/cli/home.go` (`backend.SetStrategy`)
- Test: `internal/tui/dash_test.go` (fake + tests), `internal/tui/layouts_test.go`, `internal/cli/home_test.go`

**Interfaces:**
- Consumes: `usage.Headroom`, `usage.Expiring`, `usage.ExpiringWeekly`, `usage.Balance`; `usage.Policy.Check`.
- Produces: `Backend.SetStrategy(s string) (*config.Config, error)`: comment "SetStrategy sets auto_strategy, how accounts are chosen by usage; headroom is saved as the default (empty)."

The four strategies, in dialog order, with their copy (one table in `accounts.go`; the dialog, the notice and the tab line all read it):

| value | name (dialog, notice) | dialog description | tab-line label |
| --- | --- | --- | --- |
| `headroom` | `Most room now` | `the least 5-hour use, then weekly` | none |
| `expiring-weekly` | `Weekly reset soonest` | `use up the week before it resets` | `by weekly reset` |
| `expiring` | `5-hour reset soonest` | `use up 5 hours before they reset` | `by 5-hour reset` |
| `balance` | `Even weekly use` | `the most weekly quota left per day` | `by balance` |

- [ ] **Step 1: Write the failing tests**

`internal/cli/home_test.go`, `TestBackendSetStrategy`: with `e, _ := newTestCLI(t, nil).env()` and `b := backend{e: e}`:
- `b.SetStrategy("expiring-weekly")` → no error, and `config.Load(c.p.ConfigFile())` has `AutoStrategy == "expiring-weekly"`.
- `b.SetStrategy("headroom")` → saved `AutoStrategy == ""`.
- `b.SetStrategy("random")` → error, saved value unchanged.

`internal/tui/dash_test.go`: add to `fake`

```go
func (f *fake) SetStrategy(s string) (*config.Config, error) {
	return f.change("strategy "+s, func(c *config.Config) error {
		c.AutoStrategy = strings.TrimPrefix(s, usage.Headroom) // headroom is the default, ""
		return nil
	})
}
```

and `TestStrategyDialog`. Usage: personal 5-hour 10%, week 10% resetting in 72h; work 5-hour 50%, week 10% in 48h; side 5-hour 60%, week 80% in 24h (all `Known`; pin the clock with `d.now = func() time.Time { return now }` and set each `ResetsAt` from that `now`, as `TestAccountsShowTimeToReset` does). The cursor starts on personal, and `n` never takes the account it starts from, so headroom takes work and expiring-weekly takes side. Width 120.
- `b` → the screen shows `Choose accounts by`; the line with `❯` (symCursor) contains `Most room now` and `current`.
- `j`, `enter` → `f.cfg.AutoStrategy == "expiring-weekly"`, `f.calls` ends with `strategy expiring-weekly`, the screen shows `accounts are now chosen by weekly reset soonest (expiring-weekly)` and the tab line ends in `by weekly reset · auto_switch off` (with `d.goos = "linux"`).
- `n` → `d.Result().Profile == "side"`.
- `b`, `enter` (the current one again) → `f.calls` gets no new entry.
- `b`, `k`, `enter` → `f.calls` ends with `strategy headroom`, `f.cfg.AutoStrategy == ""`, no `by ` label in the tab line.
- With `f.cfg.AutoStrategy = "random"` in a fresh dashboard: no `by ` label; `b` puts the cursor on `Most room now`.

`TestStrategyLabelFits` (Review Focus, narrow terminal): `UsePriority = true`, `AutoStrategy = "expiring-weekly"`, `AutoSwitch = false`, `goos = "linux"`. For every width from 60 to 160, on the Accounts tab, the plain tab line is at most `width-1` columns wide; if it contains `priority on` it contains `by weekly reset`, and if it contains `by weekly reset` it ends with `auto_switch off`; no label is cut (the line ends in `Health` or in a whole label). At 160 all three appear.

`internal/tui/layouts_test.go`, `TestKoreanKeysMatchEnglish`: add `{dashRun, []string{"b"}}` and `{dashRun, []string{"b", "j", "enter"}}`.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/tui/ ./internal/cli/ -run 'Strategy|KoreanKeys'`
Expected: `internal/cli` does not build (`b.SetStrategy undefined`); in `internal/tui`, `TestStrategyDialog` fails (`b` opens nothing), `TestStrategyLabelFits` fails (no strategy label) and the Korean cases fail (the last key does nothing in English).

- [ ] **Step 3: Implement**

- `internal/tui/dash.go`: `SetStrategy` in `Backend` beside `SetUsePriority`. The tab-line labels become the non-empty parts `[priority on, strategy label, auto_switch label]` joined with `symDot`; try the join of `parts[i:]` for `i` from 0 and keep the first that fits (today's loop does this for two parts). The strategy label is styled `accent`, as `priority on`. Help rows for the Accounts tab: add `{"b", "how accounts are chosen"}` after `P`. `keysLine` is unchanged.
- `internal/tui/accounts.go`: `case "b": d.dlg = d.strategyDialog()` in `accountsKey`. `strategyDialog()` returns a `choiceDialog` with title `Choose accounts by`, body `How n, next --auto, pick, agent and auto_switch choose an account (auto_strategy in config.toml).`, labels `<name> (<value>): <description>` with `symDot + "current"` appended to the current one, and the cursor on it (on headroom when `auto_strategy` is empty or unknown). On pick: the current one closes the dialog without a call; another calls `d.be.SetStrategy(value)` and `d.after(cfg, err, "accounts are now chosen by " + strings.ToLower(name) + " (" + value + ")")`.
- `internal/cli/home.go`: `func (b backend) SetStrategy(s string) (*config.Config, error)` through `b.update`: refuse what `usage.Policy{Strategy: s}.Check()` refuses; store `""` for `usage.Headroom`, else `s`.

- [ ] **Step 4: Run the tests to see them pass**

Run: `go test ./internal/tui/ ./internal/cli/ ./internal/e2e/`
Expected: `ok` for all three (e2e includes TestOutputHasNoHangul and TestSourceHasNoHangul).

- [ ] **Step 5: Commit**

```bash
git add internal/tui/dash.go internal/tui/accounts.go internal/tui/dash_test.go internal/tui/layouts_test.go internal/cli/home.go internal/cli/home_test.go
git commit -m "feat(tui): b chooses how accounts are chosen, saved as auto_strategy"
```

---

### Task 3: Decision record, READMEs and the English site pages

**Files:**
- Modify: `docs/PLAN.md`, `README.md`, `README.ko.md`
- Modify: `site/content/en/docs/account-selection.md`, `site/content/en/docs/commands.md`, `site/content/en/features/next.md`, `site/content/en/features/pick.md`, `site/content/en/features/agent.md`, `site/content/en/features/usage.md`, `site/content/en/features/dashboard.md`

- [ ] **Step 1: Write the docs**

- `docs/PLAN.md`: a new section at the end, `## 2026-12-15: 주간 초기화 순 전략(expiring-weekly)과 대시보드의 기준 선택`, in the shape of the 2026-12-13 priority section: the owner's request, what the owner chose (one strategy among four, not stacked criteria; chosen in the dashboard with `b`, not in a file), the implementation (`Policy` case, `weekResetIn` with a passed reset counted as unknown, `SetStrategy`, tab-line label), what I chose (the reset time of the general weekly window even with `--model`; picking the current strategy writes nothing), and that the launch path did not change so no benchmark was run.
- `README.md` and `README.ko.md`: `--strategy headroom|expiring|balance` becomes `--strategy headroom|expiring|expiring-weekly|balance`.
- `account-selection.md`: in the strategy table, a row after `expiring`: `` `expiring-weekly` `` | The account whose weekly window resets soonest; an account whose weekly reset is not known goes last, and the 5-hour usage breaks a tie | Using weekly quota before it resets unused. The sentence before the table says the strategy is chosen in the dashboard with `b` and saved as `auto_strategy` in `config.toml`, and `--strategy` overrides it for one command. Rename the `expiring` row's description to say 5-hour where it does not already.
- `next.md`, `pick.md`, `agent.md`: the `--strategy` lists name `expiring-weekly` (the account whose week resets first).
- `usage.md`: the last-line paragraph lists `expiring-weekly` with `expiring` and `balance`.
- `commands.md`: `(headroom, expiring, expiring-weekly or balance)`.
- `dashboard.md`: a key-table row after `P`: `` | `b` | Choose how accounts are chosen by usage ([strategies](/docs/account-selection#choosing-by-usage)); saved as `auto_strategy` | ``; where the page describes the tab line's `priority on` and `auto_switch` labels, add the strategy label (`by weekly reset`, `by 5-hour reset`, `by balance`; none for headroom).
- Each changed English page: `updated: 2026-12-15` in its front matter.

- [ ] **Step 2: Check the site**

Run: `scripts/site.sh --no-deploy`
Expected: build, `pnpm check` and unit tests pass. The i18n check reports the translations of the changed pages as out of date (Task 4 fixes them); nothing else fails.

- [ ] **Step 3: Commit**

```bash
git add docs/PLAN.md README.md README.ko.md site/content/en
git commit -m "docs: expiring-weekly strategy and the dashboard's b"
```

---

### Task 4: Translations

**Files:**
- Modify: the seven pages of Task 3 under `site/content/<lang>/` for `ar bn de es fa fil fr gu ha hi id it ja kn ko mr pl pt-br ru sw ta te th tr uk ur vi zh-hans zh-hant`

- [ ] **Step 1: Translate**

Dispatch the `translate-<lang>` agent for each of the 29 languages (several at a time), each given the seven English pages of Task 3 to update. Each agent sets `translation: machine` and `sourceHash` (`node scripts/i18n-check.ts --hash content/en/<section>/<slug>.md`), keeps glossary terms, code and inline code exactly, and touches nothing else.

- [ ] **Step 2: Check the site**

Run: `scripts/site.sh --no-deploy`
Expected: everything passes, the i18n check included.

- [ ] **Step 3: Commit**

```bash
git add site/content
git commit -m "docs(site): translate the expiring-weekly strategy and the dashboard's b"
```

---

### Task 5: Whole-branch check

- [ ] **Step 1: Run the local CI**

Run: `scripts/ci.sh`
Expected: vet (also for Linux and Windows), `go test -race ./...`, golangci-lint and perf-check all pass. Push, release and site deploy are not part of this plan; they wait for the owner.
