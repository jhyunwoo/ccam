# Copying ~/.claude changes into every account: Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** When `ccam` opens the dashboard, find what plain Claude Code's `~/.claude` (and `~/.claude.json`) gained since ccam last looked, and after one question copy it into every account.

**Architecture:** A new package `internal/homesync` reads `~/.claude` (Task 1), plans per target (each group that shares an item, each account that gets it from no group) with a three-way rule against what ccam last saw (Task 2), and applies the plan with backups (Task 3). The dashboard runs the check in the background at `Init` through two new `Backend` methods and asks with a `choiceDialog` (Task 4). The record of what ccam saw is `~/.local/state/ccam/claude-home.json`.

**Tech Stack:** Go 1.26, bubbletea v2 (`internal/tui`), `internal/share`, `internal/mcp`, the vinext site under `site/`.

**Spec:** `docs/superpowers/specs/2026-12-15-claude-home-sync-design.md`

## Global Constraints

- `~/.claude` and `~/.claude.json` are only read; nothing in them is written, moved or linked.
- Only paths of `share.Layout` for the items `settings`, `memory`, `extensions` are copied, and MCP servers for `mcp`; `share.Never` names (`.credentials.json`, `.claude.json`), `skills/synced/` and the `history` item are never copied.
- A file the accounts changed themselves is never overwritten; a running account's `.claude.json` is never written.
- File writes use `fsutil.AtomicWrite` or `fsutil.CopyFile`; a replaced or merged file is first copied to `<target>/.ccam-backup/<fsutil.Stamp(now)>/<rel>` (one `fsutil.UniqueDir` per target per apply).
- The check runs only from the dashboard, off the UI thread; the launch path (`ccam <name>`) is not touched, so no benchmark is needed. No package `init()` touches the disk; no new dependency.
- Program output, code, comments and commit messages are English; no Hangul in non-test Go sources (TestSourceHasNoHangul, TestOutputHasNoHangul).
- Tests run under `CCAM_HOME` / `t.TempDir()` only; never the real `~/.claude` or `~/.local/share/ccam`.
- Every commit message ends with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Review Focus

- The accounts edited a shared file (the group's `CLAUDE.md`) and a tool also changed `~/.claude/CLAUDE.md`: the group's copy stays, the dialog does not open for it alone, and the notice counts it as differing. Test in Task 2.
- `~/.claude/skills` is a link into a group (or an account is registered in place at `~/.claude`): nothing is offered or written for that entry. Test in Task 2.
- An account that gets MCP from no group has a session running: its `.claude.json` is untouched, a change that is only that never opens the dialog, and the server is offered again once the account is not running. Tests in Tasks 2, 3 and 4.
- A `settings.json` on either side that is not valid JSON: the plan does not fail; that file is kept. Test in Task 2.
- Declined changes are not asked again, and esc asks again on the next open; no `~/.claude` at all opens nothing and writes nothing. Tests in Task 4.

---

### Task 1: Reading ~/.claude and the record of what ccam saw

**Files:**
- Create: `internal/homesync/source.go`
- Modify: `internal/mcp/mcp.go` (export the definition hash)
- Test: `internal/homesync/source_test.go`

**Interfaces:**
- Produces (used by Tasks 2 to 4):
  - `var Items = []string{"mcp", "settings", "memory", "extensions"}`
  - `type File struct { Size int64 \`json:"size"\`; Mod int64 \`json:"mod"\` /* Unix ns */; Sum string \`json:"sum"\` /* sha256 hex, or "link:<target>" */ }`
  - `type Seen struct { Files map[string]File \`json:"files"\`; MCP map[string]string \`json:"mcp"\` }`: Files keyed by slash-separated path relative to `~/.claude` (`"skills/alpha/SKILL.md"`); MCP maps server name to `mcp.DefHash` of its definition.
  - `func SeenPath(p paths.Paths) string` = `filepath.Join(p.State, "claude-home.json")`
  - `func LoadSeen(path string) (*Seen, error)`: `nil, nil` when the file does not exist.
  - `func (s *Seen) Save(path string) error`: `fsutil.MarshalJSON` + `fsutil.AtomicWrite(path, data, 0o600)`.
  - `type Source struct { Dir string; Files map[string]File; MCP map[string]json.RawMessage; MCPSums map[string]string; Entries map[string]string }`: `Entries` maps a `share.Layout` name present in `~/.claude` to the path it resolves to (`filepath.EvalSymlinks`).
  - `func (s *Source) Path(rel string) string`: the file `rel` is read from (`Entries[first component]` joined with the rest).
  - `func Read(home string, last *Seen) (*Source, error)`
  - In `internal/mcp`: `func DefHash(def json.RawMessage) string` (the existing `defHash`, exported; callers updated).

- [ ] **Step 1: Write the failing tests** in `internal/homesync/source_test.go`, with a helper `write(t, dir string, files map[string]string)` like `internal/migrate/migrate_test.go`'s:
  - `TestReadSource`: home holds `.claude/settings.json`, `.claude/CLAUDE.md`, `.claude/skills/alpha/SKILL.md`, `.claude/skills/synced/x/SKILL.md`, `.claude/hooks/h.sh`, `.claude/projects/p/s.jsonl`, `.claude/.credentials.json` and `.claude.json` = `{"mcpServers":{"linear":{"type":"http","url":"https://x"}}}`. `Read(home, nil)` gives `Files` with exactly the keys `settings.json`, `CLAUDE.md`, `skills/alpha/SKILL.md`; each `Sum` is the hex sha256 of its content; `MCP` has only `linear` and `MCPSums["linear"] == mcp.DefHash(MCP["linear"])`; `Entries` has `settings.json`, `CLAUDE.md`, `skills`.
  - `TestReadKeepsSumOfUnchanged`: after a first `Read`, a `last` whose `Files["CLAUDE.md"]` is the read one with `Sum: "fake"` makes `Read(home, last)` return `Sum == "fake"` for it; after `CLAUDE.md` is rewritten with another length, `Read` returns the real sum again.
  - `TestReadLinks`: `.claude/skills` is a symlink to `<tmp>/elsewhere` holding `beta/SKILL.md`, and `.claude/skills/beta/ln` (inside it) is a symlink to `/x` → `Files` has `skills/beta/SKILL.md` and `skills/beta/ln` with `Sum == "link:/x"`; `Entries["skills"]` is the resolved `<tmp>/elsewhere`.
  - `TestReadMissing`: no `~/.claude` and no `~/.claude.json` → empty `Files` and `MCP`, nil error.
  - `TestSeenRoundTrip`: `LoadSeen` of a missing path is `nil, nil`; `Save` then `LoadSeen` gives an equal `Seen`; the file mode is `0600` (skip the mode check on Windows).

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/homesync/`
Expected: FAIL (package does not compile: `Read`, `Seen` undefined)

- [ ] **Step 3: Implement** `internal/homesync/source.go` (package comment: what the package does, that `~/.claude` is only read) and export `mcp.DefHash`.
  - The entries walked are `share.Layout["settings"]`, `["memory"]`, `["extensions"]` in that order; a missing entry, or one whose kind (file or folder) does not match the Layout, is skipped as `migrate.buildEntry` does. Folders are walked with `filepath.WalkDir` on the resolved path, skipping `share.Never` names and the folder `skills/synced`; regular files and symlinks are recorded, other kinds skipped.
  - A file whose `Size` and `Mod` equal `last`'s keeps `last.Sum`; others are hashed with `crypto/sha256` while streaming.
  - MCP servers come from `migrate.ClaudeJSON(dir, home)` and `mcp.LocalServers(filepath.Dir(from))`; an error reading them is returned.

- [ ] **Step 4: Run the tests to see them pass**

Run: `go test ./internal/homesync/ ./internal/mcp/`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/homesync internal/mcp/mcp.go
git commit -m "feat(homesync): read ~/.claude and the record of what ccam saw"
```

### Task 2: Planning what each target gets

**Files:**
- Create: `internal/homesync/plan.go`
- Modify: `internal/share/merge.go` (a pure registry merge)
- Test: `internal/homesync/plan_test.go`, `internal/share/share_test.go`

**Interfaces:**
- Consumes: Task 1's `Source`, `Seen`, `Items`, `mcp.DefHash`.
- Produces (used by Tasks 3 and 4):
  - `type Target struct { Name string /* "group default", "account side" */; Dir string; Accounts []string; Items []string; Account string /* "" for a group */; MCPState string /* account: launcher.MCPStateDir */; Running bool }`
  - `func Targets(cfg *config.Config, p paths.Paths, running func(name string) bool) []Target`: first each group in config order that has members and shares some of `Items` (`Dir = p.GroupDir(g.Folder())`, `Accounts` = its members in `cfg.Profiles` order, `Items` = its items of `Items`); then each account in config order with the `Items` it gets from no group (`cfg.GroupFor(name, item) == nil`), `Dir = profile.Dir(p, &prof)`, `Accounts = [name]`.
  - `type Kind int` with `Copy`, `Overwrite`, `MergeJSON`, `MergeRegistry`, `Keep`; `type Op struct { Target int; Rel string; Kind Kind; New bool /* the target had nothing at the first two components of Rel */ }` plus unexported merged bytes and added keys.
  - `type MCPKind int` with `MCPAdd`, `MCPReplace`, `MCPKeep`, `MCPHeld`; `type MCPOp struct { Target int; Name string; Kind MCPKind }`.
  - `type Plan struct { Source *Source; Last *Seen; Targets []Target; Ops []Op; MCP []MCPOp }` (plus unexported fields Task 3 needs).
  - `func Build(src *Source, last *Seen, targets []Target) (*Plan, error)`
  - `func (pl *Plan) Empty() bool`: no Op other than `Keep` and no `MCPAdd`/`MCPReplace`.
  - `func (pl *Plan) First() bool`: `pl.Last == nil`.
  - `func (pl *Plan) Accounts() []string`: accounts of targets with a non-`Keep` Op or an `MCPAdd`/`MCPReplace`, in order of first appearance.
  - `type Line struct{ Item, Text string }`; `func (pl *Plan) Lines() []Line`
  - `func KeptText(n int) string`: `"1 file differs in the accounts and stays as it is"`, else `"<n> files differ in the accounts and stay as they are"`.
  - In `internal/share`: `func MergedRegistry(mine, group []byte, groupDir string, myDirs ...string) ([]byte, error)`, the body of `MergeRegistry` without the files (`groupDir` is the plugins folder the paths point at); `MergeRegistry` keeps its signature and behavior and calls it.

The rule `Build` follows, per changed source file (`last == nil`, not in `last.Files`, or another `Sum`) and per target whose `Items` hold the file's item, `t` being the target's file:

1. The target's entry resolves (`filepath.EvalSymlinks`) to `src.Entries[entry]`, or the target's `Dir` resolves to `src.Dir`: nothing.
2. `plugins/installed_plugins.json` or `plugins/known_marketplaces.json`: `MergedRegistry(source, target or "{}", <target>/plugins, src.Dir/plugins, src.Entries["plugins"])`; `MergeRegistry` when the result differs from the target by JSON meaning, else nothing.
3. `t` missing (`os.Lstat`): `Copy`.
4. `t` has the source's content (for a link: the same link target): nothing.
5. A symlink in the source: `Keep` (links are only ever added).
6. `last` has the file and `sha256(t) == last.Files[rel].Sum`: `Overwrite`.
7. `settings.json` or `keybindings.json`: `share.MergeJSONBytes(t, source)`; `MergeJSON` when the result differs from `t` by JSON meaning (its added keys: paths of at most two levels, dot-joined, whose values differ, sorted, e.g. `hooks.SessionStart`), nothing when it does not, `Keep` when either side is not valid JSON.
8. Anything else: `Keep`.

MCP, per server new or with another sum than `last.MCP` and per target holding `mcp` (a group's servers from `mcp.Load(mcp.Path(Dir))`, an account's from `mcp.LocalServers(Dir)`): missing → `MCPAdd`; `mcp.SameDef` → nothing; `mcp.DefHash(cur) == last.MCP[name]` → `MCPReplace`; else `MCPKeep`. For an account target with `Running`, `MCPAdd` and `MCPReplace` become `MCPHeld`.

`Lines` lists entries in Layout order (`settings.json`, `keybindings.json`, `CLAUDE.md`, `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/`, `rules/`), then `MCP servers`, then `{"", KeptText(n)}` when there are `n > 0` `Keep` ops, merging all targets. A folder's text is `new: <names>` (second components of ops with `New`) and/or `updated: <names>` (the others), joined by `"; "`; a file's text is `adds <keys>` when some op is `MergeJSON`, else `updated` when some op is `Overwrite`, else `new`; MCP's is `new: <names>` (`MCPAdd`) and/or `updated: <names>` (`MCPReplace`). A name list is sorted, the first four joined by `", "`, then ` +<rest> more`. Entries with only `Keep` ops get no line.

- [ ] **Step 1: Write the failing tests** in `internal/homesync/plan_test.go` (a fixture with home, a group folder and an account folder; most tests give `Build` `Target` literals) and `TestMergedRegistry` in `internal/share/share_test.go`:
  - `TestTargets`: profiles personal, work, side; group default `[mcp settings memory extensions]` with personal and work; group team `[history]` with work; group empty `[settings]` with no members → targets `{Name: "group default", Accounts: [personal work], Items: [mcp settings memory extensions]}` and `{Name: "account side", Account: "side", Items: [mcp settings memory extensions], MCPState: launcher.MCPStateDir(p, "side"), Running: <running("side")>}`, nothing else.
  - `TestBuildFirstTime` (`last == nil`, one group target): source `skills/alpha/SKILL.md` (group lacks), `CLAUDE.md` = `"mine"` (group: `"group"`), `settings.json` = `{"hooks":{"SessionStart":[1]}}` (group: `{"theme":"dark"}`) → `Lines()` equals `[{settings.json, adds hooks.SessionStart} {skills/, new: alpha} {"", 1 file differs in the accounts and stays as it is}]`, `Empty()` false, `First()` true.
  - `TestBuildSinceLast`: with `last` from the current source, changing `~/.claude/CLAUDE.md` while the group's still equals the old content gives `[{CLAUDE.md, updated}]`; when the group's `CLAUDE.md` was edited instead, the op is `Keep` and `Empty()` is true.
  - `TestBuildNothingNew`: `last` equal to the source → no ops, `Empty()` true.
  - `TestBuildLinkedEntry`: `~/.claude/skills` is a symlink to the group's `skills` → no op with `Rel` under `skills/`.
  - `TestBuildBadJSON`: the group's `settings.json` is `{` → a `Keep` op for it and a nil error.
  - `TestBuildMCP`: source servers `linear` and `fs`, the group's `mcp.json` has `fs` with the same definition, an account target (running) has none → `MCP` holds `{group, linear, MCPAdd}` and `{account, linear, MCPHeld}` only, and `Lines()` ends with `{MCP servers, new: linear}`. With `last` recorded and `linear`'s definition changed while the group still has the old one → `MCPReplace` and `updated: linear`. A plan whose only change is `MCPHeld` is `Empty()`.
  - `TestBuildRegistry`: source `plugins/installed_plugins.json` with an `installPath` under `<home>/.claude/plugins/cache/m/p/1` and the group lacking it → a `MergeRegistry` op whose bytes hold the path under `<group>/plugins/cache/m/p/1`.
  - `TestLinesNames`: six new skills `a`..`f` → `{skills/, new: a, b, c, d +2 more}`.
  - `TestMergedRegistry`: paths through either given dir point at `groupDir`, and the group's values win on a clash.

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/homesync/ ./internal/share/`
Expected: FAIL (`Build`, `Targets`, `MergedRegistry` undefined)

- [ ] **Step 3: Implement** `plan.go` by the rule above, and `MergedRegistry` with `MergeRegistry` calling it.

- [ ] **Step 4: Run the tests to see them pass**

Run: `go test ./internal/homesync/ ./internal/share/ ./internal/migrate/`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/homesync internal/share
git commit -m "feat(homesync): plan what each group and account gets from ~/.claude"
```

### Task 3: Applying a plan

**Files:**
- Create: `internal/homesync/apply.go`
- Modify: `internal/mcp/mcp.go` (`SetUserServers`)
- Test: `internal/homesync/apply_test.go`, `internal/mcp/mcp_test.go`

**Interfaces:**
- Consumes: Task 2's `Plan`, `Op`, `MCPOp`, `Target`.
- Produces (used by Task 4):
  - `type Result struct { Accounts []string; Kept int; Held []string /* running accounts whose MCP servers wait */; Backups []string }`
  - `func (pl *Plan) Apply(now time.Time, running func(name string) bool) (Result, error)`: targets in order; `Copy` with `fsutil.CopyFile(src.Path(rel), t)` (a link: `fsutil.CopyLink(fsutil.PortableLink(...), t)`); `Overwrite` backs `t` up then copies; `MergeJSON`/`MergeRegistry` back up `t` when it exists, then `fsutil.AtomicWrite(t, data, 0o600)`; `Keep` counts. A group's MCP ops go through `mcp.Update(mcp.Path(Dir), …)` after a backup of `mcp.json`; an account's through `mcp.SetUserServers(Dir, MCPState, servers)` unless `Running` or `running(Account)` now, in which case its names are held and the account goes into `Held`. It stops at the first error.
  - `func (pl *Plan) Seen(applied bool) *Seen`: `Files` = `pl.Source.Files`, `MCP` = `pl.Source.MCPSums`; when `applied`, a held server keeps `pl.Last`'s value (or is left out when `pl.Last` lacks it), so it is offered again.
  - In `internal/mcp`: `func SetUserServers(profileDir, stateDir string, servers map[string]json.RawMessage) error`: sets each server by name in the profile's `.claude.json` through `editServers(profileDir, stateDir, true, …)` (Claude Code's lock, a backup in `stateDir/backups`); writes nothing when every server is already there with the same definition.

- [ ] **Step 1: Write the failing tests**
  - `TestApplyFiles` (one group target, built from a fixture with `last` recorded and then `~/.claude` changed): a `Copy`, an `Overwrite` of `CLAUDE.md`, a `MergeJSON` of `settings.json` and a `Keep` → afterwards the new file is there, the group's `CLAUDE.md` is the source's and the old one is under `<group>/.ccam-backup/<stamp>/CLAUDE.md` (listed in `Result.Backups`), `settings.json` holds both sides' keys, the kept file is unchanged, `Result.Kept == 1`, `Result.Accounts` is the group's members, and every file under `~/.claude` and `~/.claude.json` is byte-for-byte as before.
  - `TestApplyMCP`: source server `linear`; a group target, an account target `side` that is not running and an account target `idle` that `running` reports as started after `Build` → the group's `mcp.json` and `side`'s `.claude.json` (whose other keys stay) hold `linear`; `idle`'s `.claude.json` is unchanged; `Result.Held == ["idle"]`; `pl.Seen(true).MCP` lacks `linear` (no last), `pl.Seen(false).MCP["linear"] == mcp.DefHash(...)`.
  - `TestSetUserServers` in `internal/mcp/mcp_test.go`: adds one server and replaces another, keeps other servers and top-level keys, makes the file when there is none, and leaves a backup in `<stateDir>/backups` when it replaced a file.

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/homesync/ ./internal/mcp/`
Expected: FAIL (`Apply`, `SetUserServers` undefined)

- [ ] **Step 3: Implement** `apply.go` and `mcp.SetUserServers` as the Interfaces say. The backup folder of a target is made on its first backup: `fsutil.UniqueDir(filepath.Join(Dir, share.BackupDir, fsutil.Stamp(now)))`.

- [ ] **Step 4: Run the tests to see them pass**

Run: `go test ./internal/homesync/ ./internal/mcp/`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/homesync internal/mcp
git commit -m "feat(homesync): copy a plan into groups and accounts, with backups"
```

### Task 4: The dashboard asks

**Files:**
- Create: `internal/tui/home.go`
- Modify: `internal/tui/dash.go` (Backend, the check at Init, the message), `internal/cli/home.go` (backend methods)
- Test: `internal/tui/dash_test.go`, `internal/cli/home_test.go`

**Interfaces:**
- Consumes: `homesync.LoadSeen`, `SeenPath`, `Read`, `Targets`, `Build`, `Plan.Empty/First/Lines/Accounts/Apply/Seen`, `Result`, `KeptText` (Tasks 1 to 3).
- Produces:
  - In `internal/tui`: `type HomeOffer interface { Lines() []homesync.Line; Accounts() []string; First() bool }` (a `*homesync.Plan` is one).
  - New `Backend` methods:
    - `HomeChanges() (HomeOffer, error)`: what `~/.claude` gained for the accounts; nil when nothing would change, after saving `pl.Seen(true)` when it differs from what was saved. Nothing is read or written when `~/.claude` and `~/.claude.json` do not exist.
    - `ApplyHome(o HomeOffer) (homesync.Result, error)`: `Apply(time.Now(), b.Running)`, then saves `Seen(true)`; errors read `could not copy from ~/.claude: <err>`.
    - `SkipHome(o HomeOffer) error`: saves `Seen(false)`; errors read `could not note what ~/.claude holds: <err>`.
  - `func (d *Dashboard) homeDialog(o HomeOffer) dialog` in `home.go`.

What the dashboard does:
- `Init` adds a command that calls `HomeChanges` and returns `homeMsg{offer HomeOffer; err error}`.
- On `homeMsg`: an error sets the notice `could not check ~/.claude: <err>` (as an error); an offer is kept, and opened once no dialog is open and nothing is busy, on `homeMsg`, after each key and after `doneMsg`. It is offered once per dashboard.
- The dialog is a `choiceDialog`:
  - title `~/.claude changed`, or `Copy from ~/.claude` when `First()`;
  - body: `Since ccam last looked, ~/.claude gained:` (when `First()`: `~/.claude has what the accounts lack:`), then one line per `Line` as `  <Item padded to the longest Item>  <Text>` (an empty Item: just `  <Text>`), then `Copy them into every account (<accounts joined by ", ">)?`;
  - options `Copy into every account` and `No, skip these changes`.
- 1: `d.busy = "Copying from ~/.claude…"`, then a command running `ApplyHome` that returns `doneMsg` with the notice `copied from ~/.claude into <accounts>`, followed by `; <KeptText(Kept)>` when `Kept > 0` and `; MCP servers wait until no session runs in <Held joined by ", ">` when `Held` is not empty.
- 2: `SkipHome`, then the notice `skipped; ccam asks again when ~/.claude changes` (or the error).
- esc: closes; nothing is saved.

- [ ] **Step 1: Write the failing tests**
  - In `dash_test.go`: the fake gets `home HomeOffer`, `homeErr error`, `homeRes homesync.Result`; `ApplyHome` records the call `"home apply"`, `SkipHome` records `"home skip"` (`HomeChanges` records nothing, so existing call checks hold); a `fakeOffer` type implements `HomeOffer`.
    - `TestHomeDialog`: an offer with lines `{skills/, new: alpha}`, `{settings.json, adds hooks.SessionStart}` and accounts personal, work → after `drain(d, d.Init())` the screen has `~/.claude changed`, `skills/         new: alpha` (padded to `settings.json`), `Copy them into every account (personal, work)?`; enter records `home apply` and the notice reads `copied from ~/.claude into personal, work`. With `homeRes{Kept: 2, Held: ["side"]}` the notice ends `; 2 files differ in the accounts and stay as they are; MCP servers wait until no session runs in side`.
    - `TestHomeDialogSkipAndEsc`: `2` records `home skip` and the notice `skipped; ccam asks again when ~/.claude changes`; on a fresh dashboard, esc closes it with no call, and later keys do not open it again.
    - `TestHomeDialogWaits`: with the `b` dialog open when `homeMsg` arrives, the screen still shows `Choose accounts by`; after esc it shows `~/.claude changed`.
    - `TestHomeFirstTime`: `First()` true → `Copy from ~/.claude` and `~/.claude has what the accounts lack:`.
    - `TestHomeCheckError`: `homeErr = errors.New("boom")` → notice `could not check ~/.claude: boom`, no dialog.
  - In `home_test.go`, `TestBackendHomeChanges` (with `newTestCLI`, whose accounts personal, work and side share only history, so each account folder is a target):
    - With no `~/.claude`, `HomeChanges` is nil and `homesync.SeenPath(c.p)` does not exist.
    - With `<CCAM_HOME>/home/.claude/skills/alpha/SKILL.md`: an offer with `{skills/, new: alpha}` and accounts personal, work, side; `ApplyHome` copies it into each account folder; the next `HomeChanges` is nil.
    - After `skills/beta/SKILL.md` is added: an offer; `SkipHome`; the next `HomeChanges` is nil and no account has `beta`.
    - A server `linear` in `<CCAM_HOME>/home/.claude.json` while `side` is running (a session marker as the existing running tests make one): `side`'s `.claude.json` stays without it and `Result.Held == ["side"]`; once `side` is not running, `HomeChanges` offers `{MCP servers, new: linear}` again.

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/tui/ ./internal/cli/`
Expected: FAIL (`HomeOffer`, `homeMsg`, backend methods undefined)

- [ ] **Step 3: Implement** the `Backend` methods in `internal/cli/home.go` (config from `b.e.load()`, `homesync.Targets(cfg, b.e.paths, b.Running)`), and `homeMsg`, the Init command, the offer and `home.go` in `internal/tui`.

- [ ] **Step 4: Run the tests to see them pass**

Run: `go test ./internal/tui/ ./internal/cli/ ./internal/e2e/`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/tui internal/cli
git commit -m "feat(tui): the dashboard offers what ~/.claude gained to every account"
```

### Task 5: Documentation

**Files:**
- Modify: `site/content/en/features/dashboard.md` (a section `## Copying what ~/.claude gained` before `## Safety and edge cases`), `site/content/en/features/migrate.md` (one paragraph: the dashboard offers new things in `~/.claude` by itself; `ccam migrate` stays the way to copy by hand), `site/content/en/docs/how-it-works.md` (`Files ccam keeps`: `~/.local/state/ccam/claude-home.json`, what ccam last saw of `~/.claude`), with `updated: 2026-12-15`; the same pages in the 29 other locales; `docs/PLAN.md` (a section `## 2026-12-15: ~/.claude 변경을 모든 계정에 반영`); `CLAUDE.md` (one rule line, below)

The dashboard section says, in the site's style: when the check runs; what it covers and leaves out (deletions, history, `hooks/`, `skills/synced/`); the dialog (a `console` block with the dialog of Task 4); the three answers; the rule that a file the accounts changed stays; backups in `.ccam-backup/`; a running account's MCP servers waiting; `~/.claude` only read.

The `CLAUDE.md` rule (Korean, under `## 규칙`): `- 대시보드는 ~/.claude·~/.claude.json에서 바뀐 것(internal/homesync, 기록 state/claude-home.json)을 물어본 뒤에만 모든 계정(항목을 공유하는 그룹, 그룹 밖 계정의 폴더)에 넣는다. ~/.claude는 읽기만 하고, 계정 쪽에서 바꾼 파일은 덮어쓰지 않으며, 실행 중인 계정의 .claude.json에는 쓰지 않는다`

- [ ] **Step 1: Write the English pages, PLAN.md and the CLAUDE.md line**
- [ ] **Step 2: Translate** with the `translate-<lang>` agents (each page with `translation: machine` and its `sourceHash`), in batches.
- [ ] **Step 3: Check the site**

Run: `node scripts/i18n-check.ts && scripts/site.sh --no-deploy`
Expected: `i18n: ok` and `site: ok (not deployed)`

- [ ] **Step 4: Commit** (English first, translations in a second commit)

```bash
git add site/content/en docs/PLAN.md CLAUDE.md
git commit -m "docs: the dashboard copies what ~/.claude gained into every account"
git add site/content
git commit -m "docs(site): translate copying what ~/.claude gained"
```

## Final checks

Run: `scripts/ci.sh`
Expected: `ci: ok` (vet, Linux and Windows vet, `go test -race ./...`, golangci-lint, perf-check with every run path under its limit)
