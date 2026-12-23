# `--no-auto-switch` Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A launch flag that keeps one session on its account at a usage limit while `auto_switch = true`.

**Architecture:** `internal/app` takes the flag off the front of the arguments and sets `launcher.NoAutoSwitch`. The launcher puts `CCAM_NO_AUTO_SWITCH=1` in claude's environment, which the plugin's hooks inherit. The stop-failure hook then leaves the session, and the restore command and the relay's hop carry the flag on.

**Tech Stack:** Go 1.26, no new dependency.

**Spec:** docs/superpowers/specs/2026-12-23-no-auto-switch-design.md

## Global Constraints

- Program output, code, comments and commits in English (no Hangul).
- The launch path reads no more files and stays free of cobra, bubbletea and net/http.
- Arguments after the account name go to claude unparsed.
- Notification: `<hit>. This session was started with --no-auto-switch, so it stays on <account>.`
- Tests never touch the real `~/.claude` or `~/.local/share/ccam`.

## Review Focus

- The flag after the account name (`ccam work --no-auto-switch`): claude's argument, not ccam's (Task 1).
- A ccam started inside a flagged session: moves as configured (Task 1).
- `/ccam:switch` in a flagged session, then a limit on the new account: the session stays there (Task 2).
- A limit that auto_switch would not move anyway (spend limit, `auto_switch` off): the usual notification (Task 2).
- A Herdr restart: the restored session is still flagged (Task 2).

---

### Task 1: The flag and the mark

**Files:** Modify `internal/app/app.go`, `internal/launcher/launch.go`, `internal/launcher/launcher.go`, `internal/cli/agenthc.go`, help in `internal/cli/profiles.go` and `internal/cli/root.go`. Test `internal/app/app_test.go`, `internal/launcher/launcher_test.go`, `internal/e2e/autoswitch_test.go`.

**Interfaces:** Produces `launcher.NoAutoSwitch bool` (var) and `launcher.NoAutoSwitchEnv = "CCAM_NO_AUTO_SWITCH"` (const); `route.stay bool`.

- [ ] Failing tests: `TestParse` rows for `ccam --no-auto-switch work -c`, `ccam --no-auto-switch`, `ccam run --no-auto-switch work`, with `--dry-run` in either order, `ccam work --no-auto-switch` (claude's), `ccam --no-auto-switch usage` (cobra gets `--no-auto-switch`); `TestEnvReplacesConfigDir` with an inherited `CCAM_NO_AUTO_SWITCH=1` dropped; e2e: `--dry-run` shows the variable, and `--fallback` with the flag exits 1 naming both.
- [ ] Implement; `buildEnv` drops an inherited mark, `LaunchThen` adds it after `Ready` when `NoAutoSwitch` is set.
- [ ] `go test ./internal/app ./internal/launcher` passes.
- [ ] Commit.

### Task 2: The hook, the hop and the restore command

**Files:** Modify `internal/cli/autoswitch.go`, `internal/cli/next.go`, `internal/cli/herdr.go`, `internal/launcher/relay.go`. Test `internal/cli/autoswitch_test.go`, `internal/cli/herdr_test.go`, `internal/e2e/autoswitch_test.go`.

**Interfaces:** Consumes Task 1's names. Produces `limitFacts.pinned bool`, `stayPinned`, and a hidden `--no-auto-switch` on `ccam next` for the hop.

- [ ] Failing tests: `TestEligible` (pinned stays, before every other reason; off and no usage limit still win), `TestStayNotes` (the text above), `TestAutoSwitchHook` (pinned: note and limit record there, nothing ended), `TestHerdrResumeArgv` with the variable set (`ccam run --no-auto-switch work --resume s1`), e2e: a flagged session at its limit is left alone, and after `/ccam:switch` the next claude still has the variable.
- [ ] Implement; `resumeArgv` reads the variable, `hop` adds the flag when `NoAutoSwitch` is set.
- [ ] `go test ./...` and `golangci-lint run` pass.
- [ ] Commit.

### Task 3: Documents

**Files:** `README.md`, `README.ko.md`, `CLAUDE.md`, `docs/PLAN.md`, `site/content/<locale>/features/auto-switch.md`, `features/launch.md`, `docs/commands.md`.

- [ ] English pages: a `## Keep one session on its account` section after "When nothing moves" in auto-switch; the flag in launch's list of ccam's own options and in commands' "Run" part.
- [ ] Translations with the `translate-<code>` briefs, changing only what the English change touches; `node scripts/i18n-check.ts --strict` prints `i18n: ok`.
- [ ] Commit.
