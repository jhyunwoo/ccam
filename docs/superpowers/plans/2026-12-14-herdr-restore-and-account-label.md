# herdr session restore and sidebar account label Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A new opt-in plugin `ccam-herdr` runs `ccam hook herdr` on Claude Code's SessionStart and Stop, which tells herdr the pane's account label (`claude · <account>`) and a restore command (`ccam run <account> --resume <id> …`) built the way a relay hop builds its args.

**Architecture:** `internal/session` learns to read another process's argv (`Args`) and to check ancestry (`IsAncestor`). `internal/cli/herdr.go` holds the herdr CLI runner (reused by the next plan), the restore-argv builder, and `hookHerdr`. `hookCmd` routes `herdr` before it reads stdin or config. The plugin is two JSON files; e2e drives the real binary under the fake claude, with the fake claude binary copied to the name `herdr` acting as herdr.

**Tech Stack:** Go 1.26, cobra, golang.org/x/sys/unix (darwin sysctl), Claude Code plugin manifests.

**Spec:** `docs/superpowers/specs/2026-12-13-herdr-restore-and-account-label-design.md` (Korean). Read it before any task; section numbers below refer to it.

## Global Constraints

- All program output, help, comments, commit messages and test names are English. No Hangul in `cmd/`, `internal/` non-test Go sources, `install.*`, `scripts/*.sh` (enforced by `internal/e2e/english_test.go`).
- The hook never prints anything and always exits 0 for `herdr`, whatever herdr does (spec 2, "피해야 할 결과").
- herdr is called only through `$HERDR_BIN_PATH` with `pane report-agent-session` and `pane report-metadata`. Never `pane report-agent` (no lifecycle authority).
- Source name `ccam`; `--agent claude`; `--seq` = `time.Now().UnixNano()`; each herdr call has a 2 s timeout; child stdout/stderr discarded; environment inherited.
- Label text exactly `claude · <account>` (U+00B7 between spaces, as `launcher.setTitle`).
- Restore argv starts exactly `["ccam", "run", <account>, "--resume", <session id>]`.
- herdr argv rules: no `'`, no control characters (< 0x20 or 0x7f) in any element, at most 64 elements, at most 8 KiB total (sum of element byte lengths).
- Bypass is carried only when `launcher.AllowsBypass(userArgs)` is true, where `userArgs` come from the ancestor claude's argv. Without readable argv, no bypass.
- Never touch the user's real `~/.claude` or `~/.local/share/ccam`; tests use `CCAM_HOME` temp dirs.
- The existing `plugins/ccam` plugin stays unchanged (version 0.5.0).
- `go test ./...` and `golangci-lint run` pass at every commit.

## Review Focus

1. A forged hook input (`permission_mode: bypassPermissions`) from a command run inside a session that was not started with bypass must not produce a restore command with bypass. Expect `--permission-mode` absent for bypass, never `--allow-dangerously-skip-permissions`. Pinned in Task 3 (unit) and Task 4 (e2e).
2. Claude Code installed as a node script: the process argv is `[node, /path/cli.js, …]`. The script path must not end up in the restore command and must not stop ccam's `--mcp-config` from being stripped. Pinned in Task 2.
3. herdr missing, slow (sleeps past 2 s) or failing: the hook still exits 0, prints nothing, and returns within about 2.5 s. Pinned in Task 4.
4. A `-p` worker or `ccam agent` run inside the herdr pane inherits `HERDR_PANE_ID`: it must make no herdr call. Pinned in Task 3 (unit) and Task 4 (e2e).
5. A session whose start args hold an apostrophe (`--append-system-prompt "don't"`) still gets a restore command, without the carried flags but with mode and effort. Pinned in Task 2.

---

### Task 1: Read a process's start args and check ancestry

**Files:**
- Create: `internal/session/args.go` (shared `IsAncestor`), `internal/session/args_test.go`
- Modify: `internal/session/parent_darwin.go`, `internal/session/parent_linux.go`, `internal/session/parent_windows.go`, `internal/session/parent_other.go` (add `Args`)

**Interfaces:**
- Produces: `session.Args(pid int) ([]string, bool)` — the argv process `pid` was started with; `false` on Windows and other OSes, for pid ≤ 0, or when unreadable.
- Produces: `session.IsAncestor(pid int) bool` — whether `pid` is a strict ancestor of the current process, walking `session.Parent` from `os.Getpid()` at most 16 steps.

- [ ] **Step 1: Write the failing tests** in `internal/session/args_test.go`:
  - `TestArgsOfSelf`: on darwin and linux, `Args(os.Getpid())` returns `os.Args` exactly (`slices.Equal`), ok true. On other GOOS, ok false.
  - `TestArgsOfChildWithSpacesAndEmpty`: on darwin and linux, start `os.Args[0]` with `-test.run=^$` plus args `"a b"`, `""`, `"x"` (exec.Command, Start, defer Kill); poll `Args(pid)` up to 2 s until it returns those trailing elements; assert the last three elements equal `["a b", "", "x"]`.
  - `TestArgsOfBadPid`: `Args(0)` and `Args(-1)` return ok false.
  - `TestIsAncestor`: `IsAncestor(os.Getppid())` is true on darwin, linux, windows; `IsAncestor(os.Getpid())` is false (strict); a started child's pid is false.
- [ ] **Step 2: Run** `go test ./internal/session -run 'TestArgs|TestIsAncestor'` — expect FAIL (undefined: Args, IsAncestor).
- [ ] **Step 3: Implement.**
  - darwin: `unix.SysctlRaw("kern.procargs2", pid)`; layout is argc (int32 little-endian, 4 bytes), the exec path, NUL padding, then argc NUL-terminated strings. Skip the path and all NULs after it, then read argc strings (empty strings are kept: count NULs, do not skip runs once inside argv).
  - linux: read `/proc/<pid>/cmdline`, trim one trailing NUL, split on NUL.
  - windows and other: return `nil, false`.
  - `IsAncestor` in `args.go`, no build tag (uses `Parent`).
- [ ] **Step 4: Run** `go test ./internal/session` — PASS. Cross-compile check: `GOOS=windows go vet ./internal/session && GOOS=freebsd go vet ./internal/session`.
- [ ] **Step 5: Commit** `feat(session): read a process's start args and check ancestry`.

### Task 2: Build the restore command

**Files:**
- Modify: `internal/launcher/carry.go` (export), and its callers inside `internal/launcher`
- Create: `internal/cli/herdr.go`, `internal/cli/herdr_test.go`

**Interfaces:**
- Consumes: `session.Args`, `session.IsAncestor`, `session.Parent`, `session.Exe` (Task 1).
- Produces: `launcher.HopArgs(userArgs []string, mode, effort string) (args, dropped []string)` (rename of `hopArgs`) and `launcher.AllowsBypass(args []string) bool` (rename of `allowsBypass`); update their callers in `internal/launcher`.
- Produces: `herdrResumeArgv(account, id string, userArgs []string, mode, effort string) ([]string, bool)` in `internal/cli/herdr.go`.
- Produces: `claudeUserArgs(e *env, cfg *config.Config, prof *config.Profile, argv []string) []string` — argv of the claude process minus argv[0] and minus the first element equal to ccam's own MCP flag.
- Produces: `var claudeStartArgs = func(claudePID int) ([]string, bool)` — the argv of the claude process to restore from; a variable so unit tests replace it.

- [ ] **Step 1: Write the failing tests** in `internal/cli/herdr_test.go` (table tests; `base := []string{"ccam","run","work","--resume","s1"}`):
  - no user args, mode `bypassPermissions`, effort `high` → `base + ["--effort","high"]`, ok (bypass dropped, no `--permission-mode`).
  - user args `["--dangerously-skip-permissions"]`, mode `bypassPermissions`, effort `""` → `base + ["--permission-mode","bypassPermissions","--allow-dangerously-skip-permissions"]`.
  - user args `["--allow-dangerously-skip-permissions"]`, mode `acceptEdits` → contains `--permission-mode acceptEdits` and `--allow-dangerously-skip-permissions`.
  - user args `["--add-dir","../lib","--settings","s.json","fix it"]`, mode `default` → `base + ["--add-dir","../lib","--settings","s.json","--permission-mode","default"]` (prompt dropped).
  - hop argv `["--add-dir","x","--resume","/p/a.jsonl","--fork-session","--session-id","u1","--","go on"]`, mode `auto` → `base + ["--add-dir","x","--permission-mode","auto"]`.
  - unknown mode `weird` → no `--permission-mode` element.
  - account `agent` (legacy reserved name) → argv[2] is `agent`.
  - user args `["--append-system-prompt","don't"]`, mode `plan`, effort `low` → `base + ["--permission-mode","plan","--effort","low"]` (fallback without carried flags).
  - user args `["--dangerously-skip-permissions","--append-system-prompt","don't"]`, mode `bypassPermissions` → fallback keeps `--permission-mode bypassPermissions --allow-dangerously-skip-permissions`.
  - effort `"x'y"` → ok false.
  - 70 `--add-dir` pairs → fallback (≤ 64 elements), ok true.
  - `TestClaudeUserArgs`: with an account sharing `mcp` in group `g`, argv `["claude","--mcp-config=<GroupDir(g)>/mcp.json","--add-dir","x"]` → `["--add-dir","x"]`; argv `["node","/opt/claude/cli.js","--mcp-config=<same>","-p"]` → `["/opt/claude/cli.js","-p"]` (the script path stays; CarryArgs drops non-flags); a user's own `--mcp-config=/elsewhere.json` stays; an account with `mcp` local strips nothing.
- [ ] **Step 2: Run** `go test ./internal/cli -run 'TestHerdrResumeArgv|TestClaudeUserArgs'` — FAIL (undefined).
- [ ] **Step 3: Implement.**
  - Rename in launcher (keep doc comments).
  - `herdrResumeArgv`: `args, _ := launcher.HopArgs(userArgs, mode, effort)`; candidate = base + args; if it breaks the herdr rules, rebuild as base + `launcher.WithState(nil, m, effort)` where `m` is `""` when `mode == "bypassPermissions" && !launcher.AllowsBypass(userArgs)`, else `mode`; if that still breaks the rules, return `nil, false`.
  - `claudeUserArgs`: ccam's flag is `"--mcp-config=" + mcp.Path(e.paths.GroupDir(folder))` where `folder := prof.Share.Get("mcp")`, only when `folder != config.Local` and `cfg.Strategy() != config.MCPSync` (as `launcher.applyMCP` decides; no stat).
  - `claudeStartArgs` default: false unless `session.IsAncestor(claudePID)`. If `session.Parent(claudePID)` is the same executable file as `claudePID` (`session.Exe` + `os.SameFile`, the self-relaunch case `launcher.RelayChild` describes), read the parent's argv; else `claudePID`'s.
- [ ] **Step 4: Run** `go test ./internal/cli ./internal/launcher` — PASS.
- [ ] **Step 5: Commit** `feat(cli): build a herdr restore command the way a relay hop builds its args`.

### Task 3: `ccam hook herdr`

**Files:**
- Modify: `internal/cli/hook.go` (route, help, `hookInput.PermissionMode`)
- Modify: `internal/cli/herdr.go` (runner, `hookHerdr`)
- Test: `internal/cli/herdr_test.go`

**Interfaces:**
- Consumes: Task 2's functions.
- Produces (used by the next plan, keep the names): `herdrBin() (bin, pane string, ok bool)` — `HERDR_BIN_PATH` and `HERDR_PANE_ID` when `HERDR_ENV == "1"` and both are non-empty; `var herdrRun = func(ctx context.Context, bin string, args ...string) ([]byte, error)` — runs bin with args, environment inherited, stderr discarded, returns stdout.
- Produces: `hookHerdr(e *env, in hookInput, cfg *config.Config) error` (always nil) and the field `hookInput.PermissionMode string \`json:"permission_mode"\``.

- [ ] **Step 1: Write the failing tests** (stub `herdrRun` to record calls, `claudeStartArgs` to return `["claude"], true` unless a test says otherwise; `t.Setenv` for env; scratch `CCAM_HOME` with account `work` and a conversation file `<profile>/projects/p/s1.jsonl`):
  - `TestHookHerdrReportsLabelAndResume`: env `HERDR_ENV=1`, `HERDR_PANE_ID=w1:p2`, `HERDR_BIN_PATH=/x/herdr`, `CCAM_PROFILE=work`, `CLAUDE_EFFORT=high`; input `{session_id:s1, transcript_path:<that file>, permission_mode:acceptEdits}` → exactly two calls: `pane report-metadata w1:p2 --source ccam --agent claude --display-agent "claude · work" --seq <n>` and `pane report-agent-session w1:p2 --source ccam --agent claude --seq <n> -- ccam run work --resume s1 --permission-mode acceptEdits --effort high`. `<n>` parses as a positive int64.
  - `TestHookHerdrLabelOnlyWithoutConversation`: transcript path does not exist → only the metadata call.
  - `TestHookHerdrForgedBypass`: `claudeStartArgs` returns `["claude"]`, input `permission_mode: bypassPermissions` → restore argv has no `bypassPermissions` and no `--allow-dangerously-skip-permissions`.
  - `TestHookHerdrModeFallsBackToConversation`: no `permission_mode` in input, conversation's last `permission-mode` row says `plan` → restore argv has `--permission-mode plan`.
  - `TestHookHerdrSilentCases` (table; each expects zero calls, nil error, empty stdout): `HERDR_ENV` unset; `HERDR_PANE_ID` empty; `CLAUDE_CODE_SESSION_ATTENDED=0`; `CLAUDE_CODE_ENTRYPOINT=sdk-cli`; `CCAM_AGENT=1`; `agent_id` set; `CCAM_PROFILE=nobody`; `session_id` `../x`.
  - `TestHookHerdrSkipsStdinOutsideHerdr`: `HERDR_ENV` unset and stdin a reader that fails the test when read → nil error.
  - `TestHookHerdrIgnoresHerdrFailure`: `herdrRun` returns an error → nil error, nothing printed.
- [ ] **Step 2: Run** `go test ./internal/cli -run TestHookHerdr` — FAIL.
- [ ] **Step 3: Implement.**
  - In `hookCmd`: `Use: "hook stop-failure|switch|herdr"`, add `herdr` to `ValidArgs`, add one help paragraph: "herdr  inside a herdr pane (the ccam-herdr plugin): tell herdr the pane's account and how to reopen the conversation after a herdr restart". At the top of `RunE`, when `args[0] == "herdr"`: if `herdrBin` is not ok, `unattended()` or `CCAM_AGENT` is set, return nil before decoding stdin or loading config; otherwise decode, load config and call `hookHerdr`. Every error inside the herdr path returns nil.
  - `hookHerdr`: stop on `agent_id`, unknown account, or `!sessionID(in.SessionID)`. Label call always. Restore call only when `ownTranscript`; mode = `in.PermissionMode`, else `transcript.LastPermissionMode(in.Transcript)`; effort = `in.Effort.Level`, else `CLAUDE_EFFORT`; userArgs = `claudeUserArgs(…)` of `claudeStartArgs(CLAUDE_PID)` when that is ok, else nil. Run both calls concurrently, each with `context.WithTimeout(2*time.Second)`, wait for both.
  - Default `herdrRun`: `exec.CommandContext`, `Stdout` to a buffer, `Stderr` discarded, `WaitDelay` 100 ms so a child that holds its pipes cannot stretch the hook.
- [ ] **Step 4: Run** `go test ./internal/cli` — PASS.
- [ ] **Step 5: Commit** `feat(hook): ccam hook herdr reports the account label and restore command to herdr`.

### Task 4: The `ccam-herdr` plugin, and e2e under a fake claude and a fake herdr

**Files:**
- Create: `plugins/ccam-herdr/.claude-plugin/plugin.json`, `plugins/ccam-herdr/hooks/hooks.json`
- Modify: `.claude-plugin/marketplace.json`
- Modify: `testdata/fakeclaude/main.go`, `testdata/fakeclaude/hook.go` (herdr hook play; fake herdr by program name)
- Create: `internal/e2e/herdr_test.go`

**Interfaces:**
- Consumes: the built `ccam` binary (`ccamBin`) and fake claude (`fakeBin`) of `internal/e2e`.
- Produces (the next plan extends it): the fake claude acts as herdr when `strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe") == "herdr"`: it appends one line per call to `$FAKE_HERDR_LOG` (args joined with NUL, then `\n`), sleeps `$FAKE_HERDR_SLEEP` (Go duration) if set, exits `$FAKE_HERDR_EXIT` (default 0). Tests copy `fakeBin` to `<home>/bin/herdr` + `exe` and point `HERDR_BIN_PATH` at it. No change to `scripts/windows-test.sh` is needed.
- Produces: fake claude `FAKE_HOOK=herdr` plays a session start and a turn end: runs `$FAKE_CCAM hook herdr` twice as its child with `CLAUDE_PID=<its pid>`, `CLAUDE_CODE_SESSION_ATTENDED=1`, `CLAUDE_CODE_ENTRYPOINT=cli`, `CLAUDE_EFFORT=$FAKE_EFFORT`, input `{session_id, transcript_path, cwd, hook_event_name, permission_mode: $FAKE_HOOK_MODE, effort}`; it writes the conversation file (`FAKE_SWITCH_TRANSCRIPT`) with one prompt row between the two calls, as a real first turn would. `FAKE_HOOK_ENTRYPOINT` replaces the `cli` entrypoint when set; each hook's wall time is appended to `$FAKE_HOOK_TIMES` (milliseconds, one per line) when set.

- [ ] **Step 1: Write the plugin files.** `plugin.json`: `name` `ccam-herdr`, `version` `0.1.0`, schema, author, homepage, repository, license as `plugins/ccam-agents/.claude-plugin/plugin.json`; description: "Tells herdr which ccam account a Claude Code pane runs as, and how to reopen its conversation after a herdr restart. Needs a ccam release with `ccam hook herdr`." `hooks.json`: exactly the JSON in spec 5.2. Marketplace entry `{name: "ccam-herdr", source: "./plugins/ccam-herdr", description: <same idea, one sentence>, category: "productivity"}` after `ccam-agents`.
- [ ] **Step 2: Write the failing e2e tests** in `internal/e2e/herdr_test.go` (use `newHarness`, `addAccounts`, project conversation path under `h.profileDir("work")/projects/<slug>/s1.jsonl`, `HERDR_ENV=1`, `HERDR_PANE_ID=w1:p2`, `HERDR_BIN_PATH=<fake herdr>`, `FAKE_HOOK=herdr`, `FAKE_CCAM=ccamBin`):
  - `TestHerdrHookReportsAccountAndRestore`: run `ccam run work --add-dir <dir> --dangerously-skip-permissions` with `FAKE_HOOK_MODE=bypassPermissions`, `FAKE_EFFORT=high`. Herdr log: the first call (start) holds only the metadata report with `claude · work`; the second call set (turn end) holds the restore report whose args after `--` equal `ccam run work --resume s1 --add-dir <dir> --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high` on darwin and linux, and `ccam run work --resume s1 --effort high` on windows.
  - `TestHerdrHookForgedBypassStaysOut`: same, started without bypass flags, `FAKE_HOOK_MODE=bypassPermissions` → restore args contain neither `bypassPermissions` nor `--allow-dangerously-skip-permissions`.
  - `TestHerdrHookNoCallsOutsideHerdrOrInWorkers` (table): no `HERDR_ENV`; `CLAUDE_CODE_ENTRYPOINT=sdk-cli` (set by `FAKE_HOOK_ENTRYPOINT`, which the fake passes through); `CCAM_AGENT=1` → herdr log absent, ccam exit 0.
  - `TestHerdrHookSurvivesSlowAndFailingHerdr`: `FAKE_HERDR_SLEEP=5s` → each `ccam hook herdr` returns exit 0 with empty stdout within 3 s (the fake claude records each hook's duration to `$FAKE_HOOK_TIMES`); `FAKE_HERDR_EXIT=1` → exit 0.
  - `TestHerdrPluginManifest`: `plugins/ccam-herdr/hooks/hooks.json` parses and both `SessionStart` and `Stop` run exactly `ccam hook herdr` with timeout 10; `.claude-plugin/marketplace.json` lists `ccam-herdr` with source `./plugins/ccam-herdr`; `plugins/ccam/hooks/hooks.json` does not mention `herdr`.
- [ ] **Step 3: Run** `go test ./internal/e2e -run 'TestHerdr'` — FAIL.
- [ ] **Step 4: Implement** the fake claude's herdr mode and `FAKE_HOOK=herdr` play (keep `stopFailure` untouched; dispatch on `FAKE_HOOK`).
- [ ] **Step 5: Run** `go test ./...` — PASS. If `claude` is installed, `claude plugin validate plugins/ccam-herdr` passes.
- [ ] **Step 6: Measure** the hook inside herdr with hyperfine: `hyperfine -N --warmup 3 'env HERDR_ENV=1 HERDR_PANE_ID=w1:p2 HERDR_BIN_PATH=<fake herdr> CCAM_HOME=<scratch> CCAM_PROFILE=work ./ccam hook herdr' --input <hook json file>`; and outside herdr (no `HERDR_ENV`). Put both means in the commit message.
- [ ] **Step 7: Commit** `feat(plugins): ccam-herdr plugin runs ccam hook herdr on SessionStart and Stop`.

### Task 5: Confirm the hook inputs Claude Code gives, and docs

**Files:**
- Modify: `docs/claude-layout.md` (hook section), `docs/manual-qa.md`, `docs/PLAN.md`, `CLAUDE.md`, `README.md`, `README.ko.md`
- Create: `site/content/en/guides/herdr.md`

- [ ] **Step 1: Check what SessionStart and Stop give a hook.** Write a scratch settings file whose `SessionStart` and `Stop` hooks run `sh -c 'env | grep -E "^CLAUDE_(PID|EFFORT)=" ; cat'` appending to a scratch file. Run `ccam <an account> -p --settings <that file> "reply ok"` once (one short prompt of the user's usage; never edit an account's own settings). Record in `docs/claude-layout.md`'s hook section whether `permission_mode`, `effort.level` and `CLAUDE_PID` are present for each event, with the Claude Code version (`claude --version`). If `CLAUDE_PID` is absent, stop and report: Task 2's `claudeStartArgs` then needs the nearest-ancestor rule from spec 7, which this plan does not build.
- [ ] **Step 2: Write `site/content/en/guides/herdr.md`** ("Using herdr with ccam"; front matter like `guides/remote-control.md`, `updated: 2026-12-14`, next free `order`, `translation: source`). Cover spec 8's list: install `ccam-herdr` and the ccam version it needs; start `ccam <name>` or `ccam "$(ccam pick)"` in herdr panes; the sidebar label; what a restore brings back (mode, effort, start flags; bypass only when the session started with it or allowed it; Windows: mode and effort only); limits (before the first turn ends, right after `/clear`, a pane where Claude exited before shows the label after the first turn, `claude -w`); herdr's own Claude integration is not needed; `herdr agent start --kind claude` does not go through ccam.
- [ ] **Step 3: Other docs.** README.md and README.ko.md: one line in the plugin paragraph for `/plugin install ccam-herdr --marketplace jhyunwoo/ccam`. `docs/PLAN.md`: a 2026-12-13 entry with the owner's choices and my calls from spec 9. `CLAUDE.md` 규칙 section: the rule line from spec 8. `docs/manual-qa.md`: the herdr check from spec 7.
- [ ] **Step 4: Run** `go test ./internal/e2e -run TestSourceHasNoHangul` and, in `site/`, `node scripts/i18n-check.ts` — both pass.
- [ ] **Step 5: Commit** `docs: herdr guide, ccam-herdr plugin, and the hook inputs Claude Code gives`.

### Task 6: Translate the herdr guide

**Files:**
- Create: `site/content/<code>/guides/herdr.md` for every locale directory in `site/content/` except `en`.

- [ ] **Step 1: Dispatch** one `translate-<code>` agent per locale (they run in parallel; each follows `.claude/agents/translate-<code>.md`). Each writes a new translation of `site/content/en/guides/herdr.md` with `sourceHash` from `node scripts/i18n-check.ts --hash content/en/guides/herdr.md` (run in `site/`), `updated: 2026-12-14`, code spans and links unchanged.
- [ ] **Step 2: Run** in `site/`: `node scripts/i18n-check.ts --strict` — prints `i18n: ok`.
- [ ] **Step 3: Commit** `docs(site): translate the herdr guide`.
