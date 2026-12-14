# herdr-core (Herdr app) support Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Inside a Herdr app terminal (herdr-core, `hc`), the ccam-herdr hook labels the terminal with its account and writes a signed OSC 7577 restore record, and `ccam agent --pane` runs the worker in a helper terminal opened with `hc run`, with every rule the herdr pane worker has; the skills and the docs cover the Herdr app.

**Architecture:** herdr-core becomes a second host next to herdr. `hcBin()` detects it (herdr wins when both are present). The hook gains a herdr-core branch: `hc label`, and a restore frame written to Claude's controlling terminal. The pane worker's herdr calls move behind a `paneHost` interface. `hcHost` opens the worker with `hc run --bg --no-notify` and watches Claude's own OSC 7501 status through `hc get` and `hc wait`. The worker's environment travels as the caller's: path variables through `/usr/bin/env` in argv, everything else in the 0600 launch file.

**Tech Stack:** Go 1.26, cobra, herdr-core 0.1.23 CLI (`hc`, JSON on stdout), golang.org/x/sys/unix, github.com/charmbracelet/x/xpty (tests), Claude Code skills (Markdown), the Next.js site under `site/`.

**Spec:** `docs/superpowers/specs/2026-12-14-herdr-core-support-design.md` (Korean). Read it before any task; section numbers below refer to it. The earlier herdr plans (`docs/superpowers/plans/2026-12-14-herdr-restore-and-account-label.md`, `docs/superpowers/plans/2026-12-14-ccam-agent-herdr-pane.md`) are done; this plan changes none of their behaviour.

## Global Constraints

- English only in program output, help, comments, commits and test names (`internal/e2e/english_test.go`). Korean appears only where the plan quotes it for `CLAUDE.md`, `README.ko.md`, `docs/PLAN.md`, `docs/manual-qa.md` and the ko site pages.
- herdr wins: with `HERDR_ENV=1` and `HERDR_PANE_ID` set (`herdrBin()` ok), everything behaves exactly as today, whatever `HC_*` says.
- herdr-core is present when `HC_TERMINAL_ID` is non-empty and `exec.LookPath("herdr-core")` succeeds, else `exec.LookPath("hc")`.
- Every hc call goes through `herdrRun` with a context of `herdrTimeout` (2 s), except `hc wait`, which is bounded by its `--timeout`. A failed hc call never prints anything from the hook.
- hc command lines, exactly:
  - label: `label <HC_TERMINAL_ID> ccam.account=<account>`
  - run: `run --bg --json --no-notify --name <name> --cwd <folder> --label ccam.account=<account> -- /usr/bin/env [-u K]... [K=V]... <ccam> agent --in-pane <id>`, where `<ccam>` is `os.Executable()`
  - `ls --json`, `get --json <t>`, `wait <t> --timeout 10 --json`, `rm <t>`, `kill <t>`
- ccam never sends OSC 7501, never sends a clearing OSC 7577 record (`clear=1`), never runs `hc server …`, and calls `rm`/`kill` only on terminals it opened.
- Restore frame: `ESC ] 7577 ; <body>:mac=<sha256 hex of "<body>:<OSC7577_TOKEN>"> ESC \`. The body is `pid=<pid>:time=<unix s>:argv=<b64>,<b64>…`, plus `:cwd=<b64>` when cwd is absolute. b64 is standard base64 with padding. Limits: 1–64 argv elements, no byte below 0x20 or equal to 0x7f, argv[0] absolute or a bare name (not starting with `-`, no `/`), whole frame at most 8192 bytes.
- Restore is sent only on Linux and macOS, only with `OSC7577_TOKEN` set, only when `CLAUDE_PID` is an ancestor of the hook (it is the record's pid), and only to Claude's controlling terminal (`session.TTY`). cwd is `CLAUDE_PROJECT_DIR` when absolute, never the hook input's `cwd`. Silent when any condition fails.
- Path variables, in this order: `CCAM_HOME`, `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME`, `XDG_CACHE_HOME`. Unset ones come first as `-u K`, then the set ones as `K=V`. No other variable goes on argv.
- The worker's environment is the caller's, except for two groups. The worker terminal's own values are kept for `HC_*` (prefix), `OSC7577_TOKEN`, `TERM`, `TERM_PROGRAM`, `TERM_PROGRAM_VERSION` and `COLORTERM`. These are dropped from both: `CLAUDECODE`, `CLAUDE_CODE_SESSION_ID`, `CLAUDE_CODE_ENTRYPOINT`, `CLAUDE_PID`, `CCAM_PROFILE`, `CCAM_RELAY`, `CCAM_AGENT`. ccam adds `CCAM_AGENT=1` back as today.
- Launch file `state/agent/<id>.launch.json`, 0600, `{"args":[...],"env":["K=V",...]}`. `env` is present only for herdr-core workers. The in-pane ccam reads it once and removes it, as today.
- Worker terminal name: the account. If a live terminal already has that name, try `<account>-2`, `-3`, …. Each candidate is at most 32 bytes: the account part is cut, never the suffix.
- Herdr app lines (herdr's lines stay byte for byte as they are):
  - `ccam: agent runs as <who> in Herdr terminal <t>; session <id>`
  - `ccam: the agent in Herdr terminal <t> is waiting for you`
  - `ccam: the agent would run as <account> in a Herdr terminal; at its usage limit, as another account`
  - not started: `herdr-core could not start the agent in a Herdr terminal (<err>)`, `the Herdr terminal did not start ccam`
  - not seen: `herdr-core did not see the agent's Claude Code start in Herdr terminal <t>, so ccam stopped it`
  - entry failed: `the agent's ccam in Herdr terminal <t> failed; see it with: hc read <t>`
- `--pane` with neither host: exit 2, `--pane needs herdr or the Herdr app: run ccam agent from a Claude Code session in a herdr pane or a Herdr app terminal` (my call: the old text would be wrong inside the Herdr app). Windows keeps today's line and runs in the background for both hosts.
- A Herdr terminal is removed (`rm`) after its run ended `done` or `moved`, and kept after `failed` or `stopped`. Follow-ups and limit moves always open a new terminal.
- Plugins: ccam 0.6.0 → 0.7.0, ccam-herdr 0.1.0 → 0.2.0. The required ccam is written "newer than 0.20.0" until the release.
- Nothing is added to the `ccam <name>` run path. `TestPackageInitIsCheap`, `TestSourceHasNoHangul`, `TestOutputHasNoHangul`, `go test ./...` and `golangci-lint run` pass at every commit.
- Tests never reach the user's herdr-core: fake `herdr-core`/`hc` binaries come first on PATH, or `herdrRun` is stubbed.

## Review Focus

1. The caller's `PATH` and `ANTHROPIC_BASE_URL` (set only in `.zshrc`) reach the worker, although herdr-core starts the terminal with its own bare environment; the caller's `HC_TERMINAL_ID` and `OSC7577_TOKEN` do not. Pinned in Task 6 (the fake hc starts argv with a bare environment).
2. A secret in the caller's environment never appears in the `hc run` argv (which herdr-core keeps in its state), yet reaches the worker. Pinned in Task 6.
3. A live terminal already named after the account, the user's own or another worker's: the worker runs as `<account>-2`, within 32 bytes. Pinned in Tasks 5 and 6.
4. A Herdr terminal made before tokens existed (no `OSC7577_TOKEN`), a Claude with no controlling terminal, or a `CLAUDE_PID` that is not an ancestor: the hook still labels, writes nothing, prints nothing and exits 0. Pinned in Task 3.
5. `HC_TERMINAL_ID` set but no `herdr-core`/`hc` on PATH (ssh from a Herdr terminal, the app removed): the hook does nothing and `--pane` exits 2 with the needs line. Pinned in Tasks 3 and 6.

---

### Task 1: Claude's controlling terminal

**Files:**
- Create: `internal/session/tty_darwin.go`, `internal/session/tty_linux.go`, `internal/session/tty_other.go` (`//go:build !linux && !darwin`, Windows included)
- Test: `internal/session/tty_unix_test.go` (`//go:build linux || darwin`), `internal/session/tty_other_test.go`

**Interfaces:**
- Produces: `func TTY(pid int) (string, bool)`, the path of pid's controlling terminal device; false for pid ≤ 0, no controlling terminal, or no match.

- [ ] **Step 1: Write the failing tests.**
  - `TestTTYOfPTYChild`: `xpty.NewUnixPty`, start `sleep 5` with `Stdin = pt.Slave()` and `SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}` (as `internal/signin/pty_unix.go`). `TTY(pid)` is ok and `os.SameFile` with `pt.Slave().Name()`.
  - `TestTTYNoneWithoutTerminal`: `sleep 5` with `Setsid: true` and stdin from `os.DevNull` gives false.
  - `TestTTYBadPID`: `TTY(0)` and `TTY(-1)` give false.
  - `tty_other_test.go`: `TTY(os.Getpid())` gives false.
- [ ] **Step 2: Run** `go test ./internal/session -run TestTTY`: FAIL (undefined).
- [ ] **Step 3: Implement.**
  - darwin: `unix.SysctlKinfoProc("kern.proc.pid", pid)`. `Eproc.Tdev` of -1 means none. Find the `/dev/ttys*` whose `Stat_t.Rdev` equals it.
  - linux: field 7 of `/proc/<pid>/stat` (`tty_nr`), parsed after the last `)` as `start_linux.go` does. 0 means none. major = `(tty_nr>>8)&0xfff`, minor = `(tty_nr&0xff)|((tty_nr>>12)&0xfff00)`. Match `unix.Major`/`unix.Minor` of the `Rdev` of `/dev/pts/*`, then `/dev/tty*`.
- [ ] **Step 4: Run** `go test ./internal/session` and `GOOS=windows go vet ./internal/session`: PASS.
- [ ] **Step 5: Commit** `feat(session): find a process's controlling terminal`.

### Task 2: The restore frame, and one resume-argv rule for both hosts

**Files:**
- Create: `internal/cli/hcresume.go`, `internal/cli/hcresume_test.go`
- Modify: `internal/cli/herdr.go`

**Interfaces:**
- Produces: `func resumeFrame(token string, pid int, at time.Time, argv []string, cwd string) (string, bool)`. It returns the whole frame (Global Constraints), and false for an empty token, pid ≤ 0 or a broken limit. A relative cwd is left out, not an error.
- Produces: `func resumeArgv(account, id string, userArgs []string, mode, effort string, fits func([]string) bool) ([]string, bool)`. This is today's `herdrResumeArgv` body, with `herdrArgvOK` replaced by `fits`. `herdrResumeArgv(account, id, userArgs, mode, effort)` stays and calls it with `herdrArgvOK`.

- [ ] **Step 1: Write the failing tests.**
  - `TestResumeFrameVectors`: the three published vectors of herdr-core (`crates/herdr-core/src/resume/protocol.rs`, token `dummy-token-replace-me`, time 1795543200), checked as `body+":mac="+hex` between the frame's `"\x1b]7577;"` prefix and `"\x1b\\"` suffix:
    - pid 74877, argv `nvim`, `-S`, `/home/user/.local/state/nvim/sessions/8f2c1d.vim`: mac `9dbb99bfb856749a87563839d7ce9062818d78cf25909db93f309e0cd3b1909b`.
    - pid 74877, argv `lazygit`, cwd `/home/user/src/project`: mac `35cb909805c380336efd3689a125acc774a9dec8422a1d21492ebec06ca758e1`.
    - pid 90412, argv `resume-wrap`, `ssh`, `devbox`: mac `e76149d0ba54a83570ffab0583867dacdfa23928ba9d18604f0badea88b62b65`.
  - `TestResumeFrameLimits`:
    - 64 elements are ok; 65 or 0 are not.
    - An element with `\n` or `\x7f` is refused.
    - argv[0] `-x`, `./a` or `bin/x` is refused; `/usr/local/bin/ccam` and `ccam` are ok.
    - cwd `rel/dir` leaves out `:cwd=`.
    - A frame of 8193 bytes is refused; 8192 is ok (grow one element until the boundary).
    - An empty token is refused, and so is pid 0.
  - `TestResumeArgvFallsBackForHerdrCore`: with `fits` built on `resumeFrame("t", 1, time.Unix(0, 0), argv, "/p")`, a userArgs holding `--append-system-prompt` with 9000 bytes gives `ccam run work --resume s1 --permission-mode acceptEdits --effort high`. The existing `TestHerdrResumeArgv` keeps passing unchanged.
- [ ] **Step 2: Run** `go test ./internal/cli -run 'TestResumeFrame|TestResumeArgv|TestHerdrResumeArgv'`: FAIL.
- [ ] **Step 3: Implement** with `encoding/base64` `StdEncoding`, `crypto/sha256` and `encoding/hex`.
- [ ] **Step 4: Run** the same: PASS.
- [ ] **Step 5: Commit** `feat(herdr): build herdr-core's signed restore record`.

### Task 3: The hook inside the Herdr app

**Files:**
- Create: `internal/cli/hc.go`, `internal/cli/hc_unix.go` (`//go:build !windows`), `internal/cli/hc_windows.go`, `internal/cli/hc_test.go`, `internal/cli/hc_unix_test.go`
- Modify: `internal/cli/hook.go` (gate and routing), `testdata/fakeclaude/main.go` (dispatch by name)
- Create: `testdata/fakeclaude/hc.go`, `internal/e2e/hc_test.go`

**Interfaces:**
- Consumes: `resumeFrame`, `resumeArgv` (Task 2), `session.TTY` (Task 1), and from `herdr.go`: `herdrBin`, `herdrRun`, `herdrTimeout`, `claudeStartArgs`, `claudeUserArgs`, `ownTranscript`.
- Produces: `func hcBin() (bin, terminal string, ok bool)` (Global Constraints; false whenever `herdrBin()` is ok).
- Produces: `func hookHerdrCore(e *env, in hookInput, cfg *config.Config, bin, terminal string) error`, always nil.
- Produces: `var claudeTTY = session.TTY` and `var writeTTY func(path string, data []byte) error`. On unix, writeTTY is one `Write` to `os.OpenFile(path, os.O_WRONLY|os.O_APPEND|syscall.O_NOCTTY, 0)`; on Windows it returns an error and is never reached.
- Produces: the fake herdr-core. The fake claude run by the name `herdr-core` or `hc` (`.exe` stripped) calls `fakeHerdrCore()`. It appends its args, NUL-joined, as one line to `FAKE_HC_LOG` and exits with `FAKE_HC_EXIT` (default 0). Task 6 extends it.

The hook routes as follows: inside herdr → `hookHerdr` (unchanged); else `hcBin()` ok → `hookHerdrCore`; else today's "outside" path (stdin not read). The filters are `hookHerdr`'s: worker, unattended, subagent, session id, account. In `hookHerdrCore`, the label call and the restore are independent; one failing does not stop the other. The restore builds mode, effort and userArgs exactly as `hookHerdr` does. It checks `session.IsAncestor(CLAUDE_PID)` itself rather than relying on `claudeStartArgs`, which tests stub. On Windows the hook only labels.

- [ ] **Step 1: Write the failing unit tests.** Use a helper like `herdrHook` that sets `HC_TERMINAL_ID=t5k`, unsets `HERDR_*`, and puts a temp dir holding an executable `herdr-core` first on PATH.
  - `TestHcBin` (`hc_test.go`):
    - herdr env set: false.
    - Only `hc` on PATH: its path.
    - Both: `herdr-core`.
    - Empty `HC_TERMINAL_ID`: false.
    - No binary: false.
  - `TestHookHerdrCoreLabels`: the calls are exactly `[[<bin>, "label", "t5k", "ccam.account=work"]]` (no token set).
  - `TestHookHerdrCoreRestore` (`hc_unix_test.go`): `OSC7577_TOKEN=tok`, `CLAUDE_PID=os.Getppid()`, `CLAUDE_PROJECT_DIR=/proj`, hook input `cwd` `/proj/sub`, and `claudeTTY` stubbed to a temp file. The file then holds one frame:
    - The pid is the ppid.
    - argv decodes to `ccam run work --resume s1 …` with the mode from the input.
    - cwd decodes to `/proj`.
    - mac equals sha256 of `body+":tok"`.
  - `TestHookHerdrCoreRestoreSilent` (unix): each case writes nothing, still labels, and returns nil with empty stdout and stderr:
    - no token;
    - `CLAUDE_PID` of a started `sleep` child (alive, not an ancestor);
    - `claudeTTY` false;
    - relative `CLAUDE_PROJECT_DIR` (frame written, without `:cwd=`);
    - no conversation (label only).
  - `TestHookHerdrWinsOverHerdrCore`: with both envs, the calls are herdr's `pane report-metadata …`, and there is no `label`.
- [ ] **Step 2: Run** `go test ./internal/cli -run 'TestHcBin|TestHookHerdrCore|TestHookHerdrWins'`: FAIL.
- [ ] **Step 3: Implement** the code, then the fake's logging mode.
- [ ] **Step 4: Write the e2e tests** in `internal/e2e/hc_test.go`, built like `newHerdrSetup` with `HC_TERMINAL_ID=t5k`, `OSC7577_TOKEN=tok`, PATH led by a dir with the fake copied as `herdr-core`, and `FAKE_HC_LOG`:
  - `TestHerdrCoreHookLabels`: `ccam run work` with `FAKE_HOOK=herdr` exits 0. The log holds `label t5k ccam.account=work` twice (SessionStart, Stop), and stderr holds no `ccam:` line. There is no tty, so no frame goes anywhere.
  - `TestHerdrCoreHookNeedsTheProgram`: the same with PATH lacking the fake. Exit 0, and no log file.
  - `TestHerdrCoreHookHerdrWins`: herdr env added. The herdr log has calls, and the hc log does not exist.
- [ ] **Step 5: Run** `go test ./internal/cli ./internal/e2e -run 'Hc|HerdrCore|Hook'`: PASS. Then `GOOS=windows go vet ./internal/cli`.
- [ ] **Step 6: Commit** `feat(herdr): label and restore Claude Code sessions in the Herdr app`.

### Task 4: herdr calls behind a host interface (no behaviour change)

**Files:**
- Modify: `internal/cli/agentpane.go`, `internal/cli/agent.go`
- Test: the existing `internal/cli/agentpane*_test.go` and `internal/e2e/agentpane_test.go`, unchanged

**Interfaces:**
- Produces, in `agentpane.go`:

```go
// paneHost is the terminal program a pane agent's worker runs in:
// herdr (herdrHost) or herdr-core, the Herdr app's engine (hcHost).
type paneHost interface {
	at(place string) string   // "pane w1:p2" / "Herdr terminal t5k", for the waiting line
	dryRun() string           // "a herdr pane" / "a Herdr terminal"
	// start saves the record (starting) and starts `ccam agent --in-pane
	// <w.id>` in a place: w.pane when set (herdr's reuse), else a new one.
	// The launch file is already written. It sets w.pane and w.opened. An
	// error means nothing started: the run goes to the background.
	start(w *herdrWorker) error
	notTaken() error          // the entry never took the record
	status(ctx context.Context, place string) (string, bool)       // Claude Code's status; false while none
	wait(ctx context.Context, place string, until ...string) (string, error)
	announce(ctx context.Context, w *herdrWorker, who string)      // once seen: names it, prints the runs line
	notify(ctx context.Context, w *herdrWorker)                     // beyond ccam's waiting line
	discard(place string)     // remove a place this run opened, after a run that did not start
	entryFailed(place string) error // the entry failed before claude ran; the place stays
	unseen(place string) error      // the host never saw Claude Code (herdr closes the pane)
	ended(w *herdrWorker, state string)                             // after w.end
	followUp(e *env, follows string) string                         // place a follow-up may reuse, "" for new
	afterLimit(w *herdrWorker, waited bool) string                  // place the next account's run may reuse
}
```

- Produces: `type herdrHost struct{ bin, callerPane string }`, holding today's herdr code. The split under `panes.lock`, `openPanes`, `pane run`, `report-metadata`, the notification, `pane close`, `followedPane` and `paneShellBack` all move into its methods unchanged. Its `notTaken`, `entryFailed` and `unseen` return today's herdr errors word for word.
- Produces: `herdrWorker` gains `host paneHost`. Its generic parts stay: `listen`, `taken`, `pause`, `save`, `end`, `stop`, `Digest`, `Alive`, `Prompted`, `Limited`. `Wait` and `Blocked` call the host. `Blocked` prints `ccam: the agent in <at(place)> is waiting for you` after `host.notify`.
- Produces: `agentRun` gains `host paneHost`, set in `agentCmd` from `herdrBin()`. `runPane` reads the host instead of calling `herdrBin()`.

- [ ] **Step 1: Run** `go test ./internal/cli ./internal/e2e -run 'Pane|WaitTurn|InPane'` and keep the output (the baseline).
- [ ] **Step 2: Move the code.** Every herdr line stays byte for byte (`TestAgentPane*` pins them). No new behaviour.
- [ ] **Step 3: Run** the Step 1 command: the same tests pass. Then run `golangci-lint run ./internal/cli`.
- [ ] **Step 4: Commit** `refactor(agent): put the pane worker's herdr calls behind a host`.

### Task 5: herdr-core calls, the worker's name and the worker's environment

**Files:**
- Create: `internal/cli/agenthc.go`, `internal/cli/agenthc_test.go`
- Modify: `internal/cli/agentpane.go` (launch file `env`, `paneReady`, `runInPane`)

**Interfaces:**
- Consumes: `paneHost`, `herdrWorker` (Task 4); `herdrRun`, `herdrTimeout`.
- Produces: `type hcTerminal struct { Address, Name, State string; Status *struct{ App, State, Kind string } }`. The fields are the JSON keys `address`, `name`, `state`, `status{app,state,kind}`.
- Produces: `func hcGet(ctx context.Context, bin, t string) (hcTerminal, error)` and `func hcLive(ctx context.Context, bin string) ([]string, error)`, the names of `ls --json` `.terminals[]`.
- Produces: `func hcWorkerName(account string, live []string) string` (Global Constraints).
- Produces: `func hcEnvArgs(environ []string) []string`, the `-u K`… then `K=V`… part of argv.
- Produces: `func workerEnviron(caller, own []string) []string` (Global Constraints).
- Produces: `type hcHost struct{ bin string }` with `status` and `wait`. `start` and the other methods come in Task 6.
  - `status`: `hcGet`; ok only when `Status != nil && Status.App == "claude-code"`. Claude's `error` counts as `idle`, so that waitTurn lets the conversation decide.
  - `wait`: loop. A finished terminal returns an error. A status in `until` (default idle, done, blocked) returns it. Otherwise run `wait <t> --timeout 10 --json` and ignore its answer and exit status; if that came back within 500 ms, pause 500 ms. When ctx ends, return its error.
- Produces: the launch file's `Env []string` (`json:"env,omitempty"`). In `paneReady`, a non-empty `Env` replaces the process environment with `workerEnviron(launch.Env, os.Environ())` before `e.load()` and `launcher.Ready`. `os.Environ()` is read before `os.Clearenv`. This way `ResolveClaude` uses the caller's PATH.
- Produces: in `runInPane`, when the record's `Pane` is empty and `HC_TERMINAL_ID` is set, the save that takes the record (running, PID) also stores `Pane = HC_TERMINAL_ID`. Only the entry writes it, so the dispatcher never overwrites the record's state.

- [ ] **Step 1: Write the failing tests** (`herdrRun` stubbed with canned JSON):
  - `TestHcWorkerName`:
    - `("c3", nil)` → `c3`.
    - `("c3", ["c3"])` → `c3-2`.
    - `("c3", ["c3","c3-2"])` → `c3-3`.
    - A 32-byte account that is live → the first 30 bytes + `-2`.
  - `TestHcEnvArgs`: `["CCAM_HOME=/h","XDG_DATA_HOME=/d","PATH=/x","SECRET=s"]` → `["-u","XDG_CONFIG_HOME","-u","XDG_STATE_HOME","-u","XDG_CACHE_HOME","CCAM_HOME=/h","XDG_DATA_HOME=/d"]`.
  - `TestWorkerEnviron`:
    - caller `PATH=/c`, `ANTHROPIC_BASE_URL=u`, `HC_TERMINAL_ID=t1`, `OSC7577_TOKEN=a`, `TERM=x`, `CLAUDE_PID=9`, `CCAM_AGENT=1`, `CLAUDECODE=1`;
    - own `PATH=/o`, `HC_TERMINAL_ID=t2`, `HC_SCOPE=s`, `OSC7577_TOKEN=b`, `TERM=y`;
    - result, as a set: `PATH=/c`, `ANTHROPIC_BASE_URL=u`, `HC_TERMINAL_ID=t2`, `HC_SCOPE=s`, `OSC7577_TOKEN=b`, `TERM=y`.
  - `TestHcStatus`:
    - `{"address":"t5","state":"live","status":{"app":"claude-code","state":"blocked","kind":"permission"}}` → `blocked, true`.
    - `"status":null` → false.
    - app `codex` → false.
    - state `error` → `idle, true`.
  - `TestHcWaitReturnsFinished`: get answers `"state":"finished"` → an error.
  - `TestHcWaitLoops`: get answers working, then idle → `idle`, with one `wait t5 --timeout 10 --json` call between.
  - `TestInPaneTakesCallerEnv`, using the existing in-pane test setup and `paneLaunch` stubbed to capture `pl.Env`. `paneReady` replaces the process environment (`launcher.Ready` builds claude's from it, and an API account's key handling depends on that), so the test snapshots `os.Environ()` and restores it in `t.Cleanup` (`os.Clearenv`, then `os.Setenv` for each):
    - a launch file with `env: ["PATH=/caller/bin","ANTHROPIC_BASE_URL=u","HC_TERMINAL_ID=t1"]`, with the process holding `HC_TERMINAL_ID=t9`;
    - claude gets `ANTHROPIC_BASE_URL=u`, `HC_TERMINAL_ID=t9` and `CCAM_AGENT=1`;
    - the record's pane is `t9`.
  - `TestInPaneWithoutEnvKeepsProcessEnv`: a launch file without `env` leaves the environment as today.
- [ ] **Step 2: Run** `go test ./internal/cli -run 'TestHc|TestWorkerEnviron|TestInPane'`: FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** the same: PASS. Then `go test ./internal/cli`.
- [ ] **Step 5: Commit** `feat(agent): herdr-core calls and the worker's environment for Herdr terminals`.

### Task 6: `ccam agent --pane` in the Herdr app, end to end

**Files:**
- Modify: `internal/cli/agenthc.go` (the rest of `hcHost`), `internal/cli/agent.go` (host choice, help, outside message), `internal/cli/agentpane.go` (dispatcher writes `env` for hc)
- Modify: `testdata/fakeclaude/hc.go` (state mode), `testdata/fakeclaude/main.go` (worker status for hc)
- Create: `internal/e2e/agenthc_test.go`; Modify: `internal/e2e/agentpane_test.go` (outside message)

**Interfaces:**
- Consumes: Tasks 4–5.
- Produces: the rest of `hcHost`:
  - `at` → `Herdr terminal <t>`; `dryRun` → `a Herdr terminal`.
  - `start`, under `panes.lock` (`waitLock`, 30 s): save the record (starting, no pane), `hcLive`, `hcWorkerName`, then the run line (Global Constraints). `.address` of its JSON becomes `w.pane`, with `w.opened` true. The dispatcher does not write the pane into the record: the entry does (Task 5), and the dispatcher's later saves carry `w.pane`. A failure gives `herdr-core could not start the agent in a Herdr terminal (<err>)`.
  - `notTaken` → `the Herdr terminal did not start ccam`.
  - `entryFailed` → `the agent's ccam in Herdr terminal <t> failed; see it with: hc read <t>`.
  - `unseen` keeps the terminal and returns `herdr-core did not see the agent's Claude Code start in Herdr terminal <t>, so ccam stopped it`.
  - `announce` prints the runs line. `notify` does nothing.
  - `discard`: `kill`, wait at most `paneEndWait` for `state` finished, then `rm`.
  - `ended`: for `done` or `moved`, wait at most `paneEndWait` for finished, then `rm`.
  - `followUp` and `afterLimit` return "".
- Produces: in `herdrWorker.open`, when the host is `hcHost`, the launch file carries `env: os.Environ()`.
- Produces: `agentCmd` picks `herdrHost` when `herdrBin()` is ok, else `hcHost` when `hcBin()` is ok, else exit 2 with the needs line. The help paragraph for `--pane` names the Herdr app.
- Produces: the fake herdr-core with `FAKE_HC_STATE` (a folder):
  - `ls --json` lists live terminals plus the names in `FAKE_HC_LIVE` (comma list).
  - `run --bg --json …`:
    - It gives `t2`, `t3`, … and records name, labels and pid.
    - It starts the argv after `--` detached, with only `HOME`, `PATH=/usr/bin:/bin`, `HC_TERMINAL_ID=<t>`, `OSC7577_TOKEN=tok-<t>`, `TERM=xterm-ghostty`, `TERM_PROGRAM=ghostty` (no `FAKE_*`), and output to `<t>.out`.
    - It prints `{"address":"<t>",…}`.
    - `FAKE_HC_RUN_EXIT` makes `run` fail.
  - `get --json <t>`: `state` is live while the pid runs. `status` is `{"app":"claude-code","state":<t>.status}` while live and the file exists, else null.
  - `wait <t> --timeout N --json`: polls every 20 ms until the status changes, reaches idle, done, blocked or error, the terminal finishes, or N seconds pass.
  - `label`; `rm` (fails while live); `kill` (SIGTERM to the pid).
- Produces: the fake claude's worker mode also starts when `CCAM_AGENT=1`, `HC_TERMINAL_ID` and `FAKE_HC_STATE` are set. It then writes `<FAKE_HC_STATE>/<HC_TERMINAL_ID>.status`.

- [ ] **Step 1: Write the failing e2e tests** in `agenthc_test.go`, with a setup like `newPaneSetup`. The caller env has `HC_TERMINAL_ID=t1`, `OSC7577_TOKEN=caller-tok`, no `HERDR_*`, PATH led by the fake as `herdr-core`, `FAKE_HC_STATE`, `FAKE_HC_LOG`, `ANTHROPIC_BASE_URL=http://caller.test`, `CCAM_TEST_SECRET=s3cr3t-value`, and `FAKE_ENV_NAMES=CCAM_AGENT,ANTHROPIC_BASE_URL,HC_TERMINAL_ID,OSC7577_TOKEN,CCAM_TEST_SECRET`.
  - `TestAgentHcRunsAndAnswers`: `--pane --json "task"`, exit 0.
    - JSON `pane` is `t2`, and `result` is the worker's answer.
    - stderr holds `ccam: agent runs as work in Herdr terminal t2; session <id>\n`.
    - Exactly one `run` call in the log, holding `--bg`, `--no-notify`, `--name work`, `--label ccam.account=work`, `--`, `/usr/bin/env`, `CCAM_HOME=<home>`, `agent`, `--in-pane`, `<id>`.
    - No log line holds `s3cr3t-value`.
    - The worker's env file shows `CCAM_AGENT=1`, `ANTHROPIC_BASE_URL=http://caller.test`, `HC_TERMINAL_ID=t2`, `OSC7577_TOKEN=tok-t2` and `CCAM_TEST_SECRET=s3cr3t-value`.
    - The log ends with `rm t2`.
  - `TestAgentHcBlocked`: `FAKE_WORKER_BLOCK=1s` gives `ccam: the agent in Herdr terminal t2 is waiting for you\n` exactly once.
  - `TestAgentHcNameTaken`: `FAKE_HC_LIVE=work` makes the run carry `--name work-2`.
  - `TestAgentHcLimitOpensNewTerminal`: `FAKE_WORKER_LIMIT=work`.
    - Two `run` calls; the second has `--name` and `ccam.account=` of the next account.
    - JSON `accounts` is `[work, <next>]`, and `pane` is `t3`.
    - `rm t2` and `rm t3` both appear.
  - `TestAgentHcCallerKilled`: SIGKILL the dispatcher once the record is running. Within 5 s the worker got TERM (`FAKE_TERMS`) and the record says `stopped`. There is no `rm`.
  - `TestAgentHcRunFailsFallsBack`: `FAKE_HC_RUN_EXIT=1`. stderr has `herdr-core could not start the agent in a Herdr terminal (` and `; the agent runs in the background`. The task ran once, with `-p`.
  - `TestAgentHcDryRun`: `ccam --dry-run agent --pane x` prints the dry-run line and makes no `run` call.
  - `TestAgentPaneHerdrWinsOverHc`: herdr env added, so the herdr fake gets `pane split`, and no hc log exists.
  - `TestAgentPaneNeedsAHost`: `HC_TERMINAL_ID` set but the fake not on PATH gives exit 2 and the needs line. Update `TestAgentPaneOutsideHerdr` to the new line.
- [ ] **Step 2: Run** `go test ./internal/e2e -run 'AgentHc|AgentPane'`: FAIL.
- [ ] **Step 3: Implement** the code, then the fake.
- [ ] **Step 4: Run** `go test ./internal/cli ./internal/e2e` and `go test -race ./internal/cli`: PASS. Run `TestAgentHcCallerKilled` 10 times (`-count=10`): all pass.
- [ ] **Step 5: Commit** `feat(agent): ccam agent --pane runs workers in Herdr app terminals`.

### Task 7: Skills and plugins

**Files:**
- Modify: `plugins/ccam/skills/ccam/SKILL.md`, `plugins/ccam/skills/agent-driven-development/SKILL.md`, `plugins/ccam/.claude-plugin/plugin.json` (0.7.0), `plugins/ccam-herdr/.claude-plugin/plugin.json` (0.2.0), `plugins/ccam-herdr/hooks/hooks.json` (description), `.claude-plugin/marketplace.json`
- Test: `internal/e2e/plugin_test.go`, `internal/e2e/herdr_test.go` (`TestHerdrPluginManifest`)

Write exactly what spec 5.5 lists, in the skills' existing voice:
- The ccam skill's herdr section widens to "herdr or the Herdr app (herdr-core: `HC_TERMINAL_ID` is set)".
  - Inside the Herdr app, another Claude Code starts through `ccam agent --pane`, never `hc run … claude`, an hc template that starts Claude, or `herdr-app do … --argv '["claude"]'`, even when herdr-core's skill suggests them.
  - Never `hc send` or `hc wait` a ccam worker. `--pane` returns its answer, and follow-ups use `--pane --resume`.
  - An empty Claude for the person: `herdr-app do tab.new --name <account> --argv '["ccam","<account>"]'`, with the account they named or `ccam pick`'s.
- The description gains "Herdr app" and "hc" among its triggers.
- agent-driven-development: every place that says herdr also covers the Herdr app.

- [ ] **Step 1: Write the failing test** `TestSkillsUseHerdrApp` in `plugin_test.go`:
  - The ccam SKILL.md contains `Herdr app`, `HC_TERMINAL_ID`, `hc run`, `herdr-app do tab.new` and `ccam agent --pane`.
  - Its description contains `Herdr app`.
  - agent-driven-development's SKILL.md contains `Herdr app`.
  - Versions: ccam `0.7.0`, ccam-herdr `0.2.0`. Update the 0.6.0 pin in `TestSkillsUsePanesInHerdr`.
  - The ccam-herdr plugin.json description contains `Herdr app` and `newer than 0.20.0`; `TestHerdrPluginManifest` checks the same.
- [ ] **Step 2: Run** `go test ./internal/e2e -run 'TestSkills|TestHerdrPluginManifest'`: FAIL.
- [ ] **Step 3: Edit** the files.
- [ ] **Step 4: Run** `go test ./internal/e2e`: PASS.
- [ ] **Step 5: Commit** `feat(plugins): ccam skills and ccam-herdr cover the Herdr app`.

### Task 8: English docs, the herdr page and the rules

**Files:**
- Modify: `site/content/en/guides/herdr.md` (rewrite), `site/lib/nav.ts`, `site/content/en/features/agent.md`, `site/content/en/docs/commands.md`, `README.md`, `README.ko.md`, `CLAUDE.md`, `docs/PLAN.md`, `docs/manual-qa.md`

- [ ] **Step 1: Rewrite the guide** (spec 8). The title is "Using herdr and the Herdr app with ccam"; the URL stays.
  - Order of the page: what you get; set it up (plugin, start each pane or tab with `ccam <account>`); see which account; restore after a restart (Herdr app: kept terminals only, `hc keep <t>`); hand work to other accounts (`--pane` and the skills); limits; problems and fixes; related.
  - Mark the herdr/Herdr app differences where they occur.
  - Use short sentences, and examples of what the person sees: the helper row `c3`, the `ccam.account` label in `hc get`, the stderr lines from Global Constraints.
  - Keep the frontmatter fields the other guides have.
  - Move `guides/herdr` to the first slot of the guides group in `nav.ts`.
- [ ] **Step 2: Update the other pages.**
  - `features/agent.md`, the `--pane` section: a herdr pane or a Herdr app helper terminal, and that the terminal is removed after an answer. Keep the anchor `#in-herdr` working: every locale links it.
  - `docs/commands.md`, the `ccam agent` line: "Inside herdr or the Herdr app".
  - README.md and README.ko.md: their herdr mentions (agent paragraph, ccam-herdr plugin sentence, commands table row) name the Herdr app.
- [ ] **Step 3: Update the rules and records.**
  - `CLAUDE.md`: add spec 5.6's sentence after the herdr rule. Widen `--pane` in the ccam agent rule to "herdr pane이나 Herdr 앱 도우미 터미널의 대화형 작업자". Widen the `--in-pane` exec exception to "(herdr pane·Herdr 앱 도우미 터미널 작업자, Linux·macOS)".
  - `docs/PLAN.md`: a 2026-12-14 entry with spec 9's decisions.
  - `docs/manual-qa.md`: spec 6's manual checks, with an isolated `HC_SESSION` and scratch XDG paths, plus spec 7's open facts.
- [ ] **Step 4: Run** `go test ./internal/e2e -run TestSourceHasNoHangul`. In `site/`, run `node scripts/i18n-check.ts` and `pnpm check`: pass. Stale translations are expected until Task 9.
- [ ] **Step 5: Commit** `docs: herdr and the Herdr app with ccam`.

### Task 9: Translations

**Files:**
- Modify: `site/content/<code>/guides/herdr.md`, `site/content/<code>/features/agent.md`, `site/content/<code>/docs/commands.md` for every locale other than `en`

- [ ] **Step 1: Translate.** Dispatch the `translate-<code>` agents in groups:
  - Each rewrites `guides/herdr.md` from the new English page.
  - Each updates only the changed lines of `features/agent.md` and `docs/commands.md`, per the English diff of Task 8.
  - Each sets `sourceHash` as `node scripts/i18n-check.ts --hash <en page>` prints it.
- [ ] **Step 2: Run** in `site/`: `node scripts/i18n-check.ts --strict` prints `i18n: ok`, and `pnpm check` passes.
- [ ] **Step 3: Commit** `docs(site): translate the herdr and Herdr app guide`.
