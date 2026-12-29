# ccam — Claude Code Account Manager

**English** · [한국어](README.ko.md) · Website: https://ccam.dev

- Use Claude Code with your work and personal accounts on one computer without mixing them up. ccam is a free, open-source command-line tool that keeps several Claude Code accounts apart and switches between them with one command.
- Each account keeps its own login in a separate CLAUDE_CONFIG_DIR, while you choose which of MCP servers, settings, CLAUDE.md, extensions and conversation history the accounts share.
- Install it on Linux, macOS or Windows with one command, then run ccam add for each account.
- ccam is an unofficial project and is not affiliated with or endorsed by Anthropic.

![Terminal recording: ccam add work signs in to a second account, ccwork and ccam personal start Claude Code as each account from its own folder, and ccam usage shows both accounts' usage](docs/demo.gif)

<sub>Recorded with sample accounts and usage; a stand-in takes the place of Claude Code.</sub>

`ccam` is a single Go binary for adding and switching between several Claude Code accounts in a terminal on Linux, macOS or Windows. Each account gets its own `CLAUDE_CONFIG_DIR`, so logins stay separate, and you choose per item whether MCP servers, settings, the global CLAUDE.md, extensions and conversation history are shared.

> **Check the terms first.** Whether using several accounts is allowed depends on each account's Anthropic terms (the [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) for Pro and Max, the [Commercial Terms](https://www.anthropic.com/legal/commercial-terms) for Team and Enterprise, the [Usage Policy](https://www.anthropic.com/legal/aup) for all) and your organization's policy. ccam does not raise, merge or hide an account's limits: every account still stops at its own. ccam carries your work on as another of your accounts when you ask, or by itself at a limit when you turn on `auto_switch` (Linux and macOS). Whether that is allowed for your accounts is your call.

> **Team and Enterprise seats.** Automatic choice (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, the dashboard's `n`, and [`auto_switch`](https://ccam.dev/en/features/next#auto-switch) when you turn it on) also switches between seats of the same Claude Team or Enterprise organization. Anthropic's help center says "Each seat on a Team plan is assigned to one named individual, and only that person may use it" and "Users can't route their work through another user's account to use that user's remaining usage" ([Team plans](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); likewise for [Enterprise plans](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)). Using automatic choice between seats may therefore violate Anthropic's terms. Whether you use it there is your call: check with your organization and Anthropic before you rely on it. Personal plans (Pro, Max) are covered by the note above.

All program output (messages, prompts, help) is in English.

## Why ccam

- **Logins are never copied.** Each account signs in once in its own folder, and Claude Code renews its own token there. Switching never logs an account out, and several accounts can run at once.
- **Nothing runs beside Claude Code by default.** ccam `exec`s into `claude`: no wrapper, proxy or daemon, and about 4 ms added at launch. (Windows has no `exec`; there ccam waits for Claude Code and passes its exit code on.) With `relay = true` (or `auto_switch = true`, on Linux and macOS) in `config.toml`, ccam waits beside each interactive session instead, so it can carry the conversation on as another account.
- **Groups decide what is shared.** A group names the items it shares (MCP servers, settings, CLAUDE.md, extensions, history) and its accounts; an account can be in several. MCP servers go through `--mcp-config`, so a launch leaves `.claude.json` alone (ccam writes it, with a backup, only when an account leaves or rejoins MCP sharing, on `ccam mcp import`, and for Remote Control).
- **Changes are planned and backed up.** A plan before any files move (naming the files inside folders that differ), backups, `--dry-run`, atomic writes, and `ccam doctor --fix`, which also finishes a change that stopped halfway.
- **Limits handled for scripts too.** `ccam --fallback work -p "…"` runs the same command again as the account with the most room when `work` reaches its limit, and `ccam pick` gives each parallel worker its own account; both exit with 75 (or `--wait`) when nobody has room. Interactive sessions get a `ccam next --auto --continue` hint in the status line, and with `auto_switch = true` (Linux, macOS; off by default, experimental) ccam moves a session that Claude Code stops at its limit to another account with room by itself. Within one Team or Enterprise organization these choices, `auto_switch` included, also move work between seats, which may violate Anthropic's terms (see "Team and Enterprise seats" above).
- **Subagents on your other accounts.** From a Claude Code session, `ccam agent "<task>"` runs the task with `claude -p` in the same folder as another of your accounts, in the session's permission mode and effort, and returns Claude's last reply, so parts of one long task use another account's usage. At that account's limit the agent's conversation goes on as the next one; `--resume <id>` follows an agent up. Inside [herdr](https://github.com/ogulcancelik/herdr) or the Herdr app, `ccam agent --pane` runs the agent as an interactive Claude Code in a pane or terminal of its own, where you watch it and answer its permission prompts (the session's own account may run it too). The ccam plugin teaches Claude Code when to use it. Within one Team or Enterprise organization it uses other seats, with the same caveat as above.
- **The right account per project.** `ccam folder work ~/code/company` makes name-less launches there use `work`.
- **One static binary.** Linux, macOS and Windows, no runtime to install, checksum-verified install and update, no telemetry.

How this compares with Paradev, claude-swap, CCS, clauth, CAAM, cux and others: [ccam.dev/en/compare/account-switchers](https://ccam.dev/en/compare/account-switchers).

## Install

```bash
curl -fsSL https://ccam.dev/install.sh | sh
```

Linux (Ubuntu, Debian, Fedora, Arch, Alpine, …) and macOS are supported. This installs `~/.local/bin/ccam` after verifying the release checksum, and tells you when `~/.local/bin` is not in your `PATH`.

On Windows 10 or 11, in PowerShell:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

This installs `%USERPROFILE%\.local\bin\ccam.exe` after verifying the checksum and adds the folder to your user `PATH`. Shared folders work as they are; sharing single files (`settings.json`, `CLAUDE.md`, `history.jsonl`) needs Developer Mode, because Windows lets only that mode (or an administrator) link files, so without it the first `ccam add` creates group `default` with MCP servers and extensions only. Running the script again updates ccam, also while a session runs from the old binary, and renews shortcuts that are hard links. Alternatives: `brew install jhyunwoo/tap/ccam` (macOS, Linux; update with `brew upgrade ccam`), the `.deb` from [Releases](https://github.com/jhyunwoo/ccam/releases), or `go install github.com/jhyunwoo/ccam/cmd/ccam@latest` (Go 1.26+; a build of a release tag reports its version, so `ccam update` works for it). Claude Code (`claude`) must be installed.

Claude Code plugin (Claude Code 2.1.275+): `/plugin install ccam --marketplace jhyunwoo/ccam`. The notification and the limit record at a usage limit, `/ccam:switch`, `auto_switch` and Claude's use of `ccam agent` depend on it. It also teaches Claude Code to check usage, hand parts of a task to agents on your other accounts with `ccam agent`, start workers on other accounts with `ccam pick`, and explain missing skills with `ccam ext`. Its skill `/ccam:agent-driven-development` runs an implementation plan's tasks and reviews through `ccam agent` on your other accounts. A second plugin, `/plugin install ccam-agents --marketplace jhyunwoo/ccam`, adds a pane and a status line entry that show the session's `ccam agent` runs (with the account each runs as) and Claude Code's own subagents as a tree, with a run that went on at a usage limit or through `--resume` under the one it follows (needs a Claude Code that runs mods); `ccam agent --list` prints the agents in a terminal, and `--session <id>` narrows it to one session's. A third plugin, `/plugin install ccam-herdr --marketplace jhyunwoo/ccam`, is for [herdr](https://github.com/ogulcancelik/herdr) and Herdr app users: it shows `claude · <account>` as the agent's name in herdr's sidebar, labels a Herdr app terminal `ccam.account=<account>` and, when herdr or the Herdr app restarts, reopens each pane's or kept terminal's conversation as the same account (`ccam run <account> --resume <id>`, with the session's start flags, permission mode and effort); [guide](https://ccam.dev/en/guides/herdr).

## Update

```bash
ccam update            # install the latest release
ccam update --check    # only say whether a newer release exists
```

`ccam update` downloads the release for your system, checks it against the release's `checksums.txt` (SHA-256) and replaces the `ccam` binary in one rename; shortcut commands link to it, so they update too. `--version v0.2.0` installs a specific release (also an older one), and `ccam --dry-run update` shows what would be downloaded and replaced. The dashboard (`ccam` on a terminal) asks GitHub for the latest release each time it opens and, when there is a newer one, offers it: press `U` and confirm. No other command checks, and ccam never updates without asking. A `.deb` install is left to apt: download the new `.deb` from [Releases](https://github.com/jhyunwoo/ccam/releases) and run `sudo apt install ./ccam_<version>_linux_<arch>.deb`. Rerunning the install script also updates a `~/.local/bin` install.

## Quick start

```bash
ccam add             # name → sign-in → groups → shortcut? → summary → browser login
ccam add work --shortcut ccwork    # second account with the shortcut command ccwork

ccwork               # Claude Code as account work (via its shortcut)
ccam work --resume   # by name; everything after the name goes to claude unchanged
ccam                 # dashboard: accounts, agents, tokens per hour, groups, folders, extensions, sign-ins, health
ccam folder work ~/code/company   # name-less launches in that folder use work
ccam usage           # 5-hour, weekly and per-model (Fable) usage of every account
ccam next --continue # out of quota? continue the same conversation on the next account
ccam --fallback work -p "fix the tests"   # in scripts: rerun on another account at the limit
ccam agent "find why TestParse fails"     # from Claude Code: a subagent that runs as another account
ccam agents          # background sessions of every account; ccam attach <id> opens one
```

An existing `~/.claude` can be registered in place with `ccam import` (nothing is moved or copied).

To start the shared settings from the setup you already have, `ccam migrate` copies `~/.claude`'s settings.json, CLAUDE.md, extensions and MCP servers into the shared group. The original folder is only read; conversation history is copied only with `--history`. On a terminal it first shows a checklist of the items to copy, then prints the plan and asks (`ccam --dry-run migrate` only prints it). The saved sign-ins (OAuth) of MCP servers are not copied, since a copied sign-in logs the other holders out; the plan names the accounts that sign in with `/mcp`.

Signing in on a remote machine over SSH: the browser on your computer ends on a `http://localhost:<port>/callback?code=…` page that does not load. Paste that address into the terminal where `ccam add` or `ccam login` runs, and ccam passes it to Claude Code on the server.

## Commands

| Command | What it does |
| --- | --- |
| `ccam` | Full-screen dashboard (prints the list when not on a terminal). Its Tokens tab charts the tokens per hour or per day, with what they cost at API list prices, of all accounts or one, and keeps them in ccam's state folder; Claude Code deletes old conversations (after 30 days by default), so open the tab at least that often to leave no gap |
| `ccam <name\|number> [claude args]` | Run `claude` as that account; args are passed through verbatim |
| `<shortcut> [claude args]` | Launch through the account's shortcut command, if it has one |
| `ccam add [name]` | Add an account (wizard on a terminal; `--no-login`, `--group <group>`, `--no-group`, `--shortcut <cmd>`; `--api --key-from env:NAME\|command:CMD` for an API key account, with `--base-url`, `--auth bearer` and `--model` for another endpoint; `--token-from env:NAME\|command:CMD` for a token from `claude setup-token`) |
| `ccam shortcut <name> [cmd] [--remove]` | Show, create, rename or remove an account's shortcut command |
| `ccam list [--json]` | List accounts |
| `ccam use <name>` | Default account for name-less runs such as `ccam -p "…"` |
| `ccam folder [name] [folder] [--remove]` | Account for name-less runs in a folder and below; without arguments, list them |
| `ccam --fallback [name] -p …` | Run again as the account with the most room when the account reaches its usage limit (`-p` runs only) |
| `ccam --no-auto-switch [name] [claude args]` | Keep this session on its account at a usage limit even with `auto_switch = true`, for work that a restart would cut off, such as a long security scan |
| `ccam next [--auto] [--continue [--brief]] [--dsp] [-- claude args]` | Next account; `--auto` picks by usage (`--max-usage`, `--strategy headroom\|expiring\|expiring-weekly\|balance`, `--wait`) and says why; `--continue --brief` starts a new conversation from a summary of the last one; `--dsp` adds `--dangerously-skip-permissions`. Claude's own options go after `--`: `ccam next -c --auto -- --model opus` |
| `ccam pick [--json] [--model m] [--wait]` | Print the account with the most room for a script; workers started together get different accounts; exit 75 when none |
| `ccam agent [--pane] [--model m] [--resume id] [--json] <task>` | Run a task with `claude -p` in this folder as another account (never the one it is called from) in the calling session's permission mode and effort, and print Claude's last reply; with `--pane`, inside herdr or the Herdr app, it runs as an interactive Claude Code in a new pane or terminal instead, and the calling account may run it too; at that account's limit the conversation goes on as another; `--resume` continues an agent's conversation; exit 75 when no account has room |
| `ccam agents [--all] [--json]` | Background sessions and open sessions of every account in one list; `--all` also lists finished ones |
| `ccam attach <id\|name> [claude args]` | Open a background session as the account that started it (a unique start of the id, or part of its name, is enough) |
| `ccam ext [name] [--json]` | Skills, commands, plugins, MCP servers and hooks each account loads, with their source and problems |
| `ccam usage [--watch] [--json] [-v] [--source live\|claude\|cache]` | Usage (`ccam u`); `--source claude` lets Claude Code look it up, so ccam sends no token |
| `ccam usage --usable-first` | Accounts with room first, then those at a limit (the one usable again soonest first), then those whose usage is unknown |
| `ccam usage import <file\|-> [--hold 10m]` | Take over the usage another computer measured: `ccam usage --json \| ssh laptop ccam usage import - --hold 10m`. Accounts are matched by email and organization; no login is read or sent. `--hold` keeps this computer from looking them up for that long |
| `ccam tokens [--hours 24] [--limit 25] [-a account] [--json]` | Tokens sent and received per account and per prompt, and what they cost in dollars at the Claude API's list prices (an estimate: a subscription is not billed by it), from the conversations on this computer. Numbers, times, models and folder names only, never the text. In a shared history, `?` stands for requests whose account nothing tells, such as those after a move made by a ccam older than this command |
| `ccam ccusage [-a name[,name…]] [ccusage args]` | [ccusage](https://ccusage.com)'s token and cost reports over the conversations of every account, or of the accounts `-a` names (one that shares its history through a group brings the group's conversations). ccusage's own arguments go on as typed, and it also counts the other coding tools it finds unless you name one: `ccam ccusage claude daily`. `blocks` needs one account, as each has its own 5-hour windows: `ccam ccusage -a work blocks --active`. With Bun on PATH it runs `bun x --bun ccusage` (an installed ccusage, or else one Bun fetches, without Node.js), else an installed ccusage, else `npx ccusage@latest`; Bun and npx start in ccam's own folder, so the folder you are in cannot choose what they run, and ccam passes them `./.ccusage/ccusage.json` or a relative `--config` by its full path |
| `ccam config [list\|get\|set\|unset\|path]` | Show and change ccam's settings, checked before they are saved (see [Settings](#settings)) |
| `ccam desktop [name] [--delete]` | Experimental, macOS and Windows: a Claude Desktop window of its own for each account (see [Claude Desktop](#claude-desktop)) |
| `ccam menubar [install\|uninstall]` | macOS: usage and account actions in the menu bar, through [SwiftBar](https://github.com/swiftbar/SwiftBar) (`brew install swiftbar`) |
| `ccam group [add\|set\|join\|leave\|show\|rename\|remove]` | Groups: what a set of accounts share; changes print a plan and ask first |
| `ccam share <name>` | What an account shares, and through which group |
| `ccam mcp add\|add-json\|list\|remove\|import` | Shared MCP servers |
| `ccam login\|logout <name>` | Log in again / log out (the login and its MCP sign-ins; asks first when something goes with it); `ccam login --expired` signs in every account whose login no longer works, one after another |
| `ccam rename` / `ccam remove` | Rename / remove (logged out first, then the folder goes to a trash folder) |
| `ccam import [dir]` | Register an existing config folder |
| `ccam migrate [dir]` | Copy an existing setup (default `~/.claude`) into the shared group; `--group`, item flags, `--history`, `--yes` |
| `ccam doctor [--fix]` | Check links, permissions, login, version, usage format; repair |
| `ccam statusline install` | Show the account with usage bars (5h, 7d, Fable) in Claude Code's status line |
| `ccam update [--check] [--version vX.Y.Z]` | Update ccam to the latest (or that) release, checksum verified |
| `ccam uninstall` | Remove every account (logged out first), the shortcuts, ccam's folders and ccam itself; an imported folder stays |
| `ccam shims install` | Recreate the shortcut links, for example after moving ccam |
| `ccam version` | Print the version (also `ccam -v`) |
| `ccam completion bash\|zsh\|fish\|powershell` | Shell completion |

Put `--dry-run` first to print what would happen (`ccam --dry-run work`). It works for launching (`ccam <name>`, `run`, `next`, `agent`, `attach`, `ccusage`), `group`, `migrate`, `folder`, `shortcut`, `pick`, `config`, `update`, `uninstall` and `doctor --fix`. Commands that only read, such as `list`, `usage`, `share` and `ext`, accept it and change nothing anyway; the rest refuse it rather than run for real.

## Settings

```bash
ccam config                          # every setting and its value
ccam config set auto_max_usage 80    # automatic choices prefer accounts below 80%
ccam config set auto_max_weekly 97   # a line of its own for the weekly and model windows
ccam config set work.auto false      # leave work out of automatic choices
ccam config set work.max_usage 60    # work's own auto_max_usage
ccam config set work.slot 1          # change its number; a number in use is swapped
ccam config unset work.max_usage
```

`ccam config --help` lists every key. An account with `auto` off is never chosen by `ccam next`, `pick`, `agent`, `--fallback`, `auto_switch` or the dashboard's `n`; `ccam work` still starts it, and its own sessions still move away at a limit. In the dashboard, `t` on the Accounts tab turns it off and on. The usage lines are preferences: when every account is over its line, the one with the most room is taken, and an account at 100% never.

**Setup-token accounts.** `ccam add ci --token-from env:CLAUDE_TOKEN_CI` (or `command:pass show claude/ci`) adds an account that signs in with a token from `claude setup-token`. ccam does not store the token: it reads it at each launch and passes it to Claude Code as `CLAUDE_CODE_OAUTH_TOKEN`. The usage endpoint does not answer such a token, so ccam shows what the status line and Claude Code's limit messages reported, and `usage not known yet` until then. Automatic choices take the account only once its usage is known and only with `--cross-org` (or `cross_org = true`), since ccam cannot tell whose subscription a token is, and `auto_switch` never moves a session to or from it.

## Claude Desktop

Experimental, macOS and Windows. `ccam desktop work` opens a Claude Desktop window for the account work, beside your normal one and those of your other accounts. Each window is the installed app started on a data folder of its own (`--user-data-dir`), so sign in once in each window; ccam copies no login and does not check which account you use there. Your normal Claude Desktop is not touched. Anthropic does not document this switch for Claude Desktop, so a later version may stop taking it.

`ccam desktop` lists the windows with their size on disk, which can be several hundred megabytes each. `ccam remove` moves the window's folder to the trash, `ccam rename` renames it and `ccam desktop <name> --delete` deletes it; all refuse while the window is open. On Windows the app must be installed per user, and a closed window counts as open until File > Exit.

## Sharing

A group shares the items it names between the accounts in it: `ccam group add team --items history --members work,side`. An account can be in several groups, but each item comes from one group only; the first account creates `default` (MCP servers, settings, CLAUDE.md, extensions) and later ones join it.

| Item | How |
| --- | --- |
| MCP servers | The group's `mcp.json` is passed with `--mcp-config` at launch (`.claude.json` untouched at launch; an account that leaves MCP sharing gets the group's servers in its own `.claude.json`, unless `--fresh`) |
| settings.json, global CLAUDE.md | Symlinks to the group's files |
| Agents, commands, skills, plugins | The folders `agents/ commands/ skills/ plugins/ output-styles/ rules/` are linked |
| Conversation history | `projects/` and `history.jsonl` are linked → `--continue`/`--resume` on another account |

The login files (`.credentials.json`, `.claude.json`) are never shared. A group change moves every account it concerns in one plan, backs originals up to `.ccam-backup/<time>/` and lets you resolve differing files (keep group / use mine / merge JSON). A `config.toml` from before groups is read as groups and rewritten at the next save, with the old file kept as `config.toml.bak`.

A server added inside a session with `claude mcp add` is saved for that account only, and without `-s user` for that folder only. At the next launch ccam names it and its folder; move it into the group with `ccam mcp import <account> <server>`. To have ccam write the servers into `.claude.json` instead, put `mcp_strategy = "sync"` at the top of `config.toml` (above the first `[[group]]`, `[[profile]]` or `[[folder]]`); servers of the same name that the account has on its own stay as they are.

ccam warns when two accounts that share conversation history run in the same folder at once.

## Usage lookup

```
$ ccam usage
 1 personal  just now
   5-hour   ██████████████░░░░░░  72%  resets in 1h 40m
   Weekly   ████████░░░░░░░░░░░░  41%  resets in 3d 6h
   Fable    ██████████████████░░  88%  resets in 1d 6h
 2 work      just now
   5-hour   ██░░░░░░░░░░░░░░░░░░   8%  resets in 4h 12m
   Weekly   ████░░░░░░░░░░░░░░░░  19%  resets in 5d 2h
 3 side      12m ago (cached)
   5-hour   ████████████████████ 100%  resets in 22m
   Weekly   ██████████████░░░░░░  68%  resets in 1d 9h
→ Most headroom: work   (open it with ccam next --auto)
```

Queries every account's usage in parallel with its own token (3 s per account, 60 s cache). The endpoint is undocumented and may change; on failure the last known or status-line values are shown and `ccam doctor` reports format changes. A weekly line ends with `ahead of pace` when the usage is 15 points or more over the share of the week that has passed (not in the week's first day). A window Claude Code reported full (through the plugin's hook) counts as 100% until its reset. Expired tokens are refreshed only with `--refresh` and when the dashboard opens: a login in the macOS Keychain by Claude Code, which ccam starts for a moment, any other by ccam (up to 30 s), and never while that account is running, however Claude Code was started.

## herdr and the Herdr app

In [herdr](https://github.com/ogulcancelik/herdr) or the Herdr app, each Claude Code session shows its account and comes back as the same account, in the same conversation, after a restart. Set it up once per computer ([full guide](https://ccam.dev/en/guides/herdr)):

1. **Versions.** ccam 0.21.0 or later (0.20.0 is enough for herdr alone). herdr 0.9.2 or later, as the running server reports it in `herdr status`. The Herdr app was checked with 0.1.21 (herdr-core 0.1.23, `hc --version`).
2. **`PATH`.** In a new pane or terminal, `command -v ccam` must print a path: the hooks run `ccam hook herdr`, and a restore runs `ccam run …` in the pane's shell. The Herdr app also needs `hc` or `herdr-core` on that `PATH`.
3. **Plugins.** Inside a session started with ccam, `/plugin install ccam-herdr --marketplace jhyunwoo/ccam` for the account name and the restore, and `/plugin install ccam --marketplace jhyunwoo/ccam` to hand work to other accounts with `ccam agent --pane`. Accounts that share extensions through a group load them; `ccam ext` marks an account that does not with `-`, so install them there too.
4. **Not herdr's own Claude Code integration.** `herdr integration install claude` makes herdr reopen a pane that ccam has not reported yet with a plain `claude --resume` under `~/.claude`. `grep -l herdr-agent-state ~/.local/share/ccam/profiles/*/settings.json` lists the account settings that load it (`ccam migrate` copies it along with `~/.claude/settings.json`); delete its `SessionStart` hook there.
5. **Start sessions with ccam.** `ccam c2` or `ccam "$(ccam pick)"` in a pane or terminal. A plain `claude`, `herdr agent start --kind claude` and the Herdr app's + menu Claude tab start a session without an account. In the Herdr app, `herdr-app do tab.new --name c2 --folder "$PWD" --argv '["ccam","c2"]'` opens a tab that runs `ccam c2`.
6. **Check.** After the first turn, herdr's sidebar names the pane `claude · c2`; in the Herdr app, `hc get $HC_TERMINAL_ID` shows `"ccam.account":"c2"` and, for a terminal that comes back after a restart, `"keep":true`. After `herdr server stop` and `herdr` (which ends every program in herdr's panes) the pane reopens as `ccam run c2 --resume <id> …`, unless `~/.config/herdr/config.toml` sets `resume_agents_on_restore = false`.

## Files

```
~/.config/ccam/config.toml           accounts and sharing settings
~/.local/share/ccam/profiles/<name>/ each account's CLAUDE_CONFIG_DIR
~/.local/share/ccam/groups/<group>/  shared storage
~/.local/share/ccam/desktop/<name>/  each account's Claude Desktop window (ccam desktop)
~/.local/state/ccam/                 usage cache, limit records, last-used times, notes
~/.local/state/ccam/locks/           session markers and lock files
~/.local/bin/<shortcut>              links to ccam (only for accounts that have one)
```

Setting `CCAM_HOME` moves every path under it (for tests).

## Performance

`ccam <name>` reads one file, checks links with `lstat`, and `exec`s into `claude`: about 4 ms p95 added on a typical laptop, 12 MB peak memory. On Windows, which has no `exec`, ccam starts `claude.exe` with the same console and waits for it; with `relay = true` or `auto_switch = true`, ccam starts interactive sessions as a child and waits beside them on Linux and macOS too. `CCAM_TRACE=1` prints per-step timings; `CCAM_PPROF=<file>` writes a CPU profile.

## Troubleshooting

- When anything looks wrong, run `ccam doctor`; `ccam doctor --fix` repairs what it can (changed files are backed up).
- "stopped because of share link problems" → a real file has appeared where a shared item should be a link. `doctor --fix` links it to the group again: when the group has no copy, that file becomes the group's copy; when it has one, the group's copy stays and the file is backed up.
- Login expired → `ccam login <name>`. When only the access token expired (`access token expired`), starting that account once lets Claude Code renew it.

## Development

```bash
go build ./cmd/ccam
go test ./...
golangci-lint run
scripts/perf-check.sh           # launch-path targets with hyperfine
scripts/bench-compare.sh main   # fail on >20% benchmark regressions (benchstat)
```

Design and decision log: [docs/PLAN.md](docs/PLAN.md). Claude Code folder findings: [docs/claude-layout.md](docs/claude-layout.md). Manual checklist: [docs/manual-qa.md](docs/manual-qa.md).

## License

[MIT](LICENSE). ccam is an unofficial project and is not affiliated with or endorsed by Anthropic.
