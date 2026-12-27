---
title: ccam and other Claude Code account switchers
description: "ccam compared with Paradev, claude-swap, CCS, clausona, clauth, CAAM, cux and other Claude Code account switchers: features, price, speed and best use."
updated: 2026-12-27
published: 2026-10-19
order: 2
translation: source
---

Tools for switching Claude Code accounts take one of two approaches. Most swap the login inside the one `~/.claude` folder, so one account is active at a time. Others, ccam among them, give each account its own folder with `CLAUDE_CONFIG_DIR`, so every account stays signed in and several can run at once. ccam adds shared settings and MCP servers, and continues a conversation in another account's folder. Paradev is a desktop app for running many coding agents, with account switching as one of its features.

In short: ccam fits best if you use Claude Code in a terminal with several accounts and want it free, without a sign-up and, by default, with nothing running alongside. Paradev fits better if you want one app for Claude Code, Codex and other agents. A tool that swaps the login fits if a running session should change accounts before it reaches the limit. [Which one fits?](#which-one-fits) has the details.

## Swapping one login or separate folders?

**Swapping a login** keeps one set of settings, MCP servers and history, because there is only one folder. Switching is quick, and a running session can pick up the new login, although recent versions of Claude Code may hold that session until you confirm the change of account. But only one account is active at a time, for every terminal and editor at once.

To swap, the tool keeps a copy of every other account's login and writes it into place. Claude Code replaces the refresh token in a login as it renews it, so each saved copy has to be kept in sync with the sessions that are running. Accounts that are logged out or need `/login` again after a switch are among the problems these projects most often fix.

**Separate folders** is the method [Claude Code's documentation describes](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Every account stays logged in, and you can run a work and a personal session side by side. Each login stays in its own folder, where Claude Code renews it as usual. The price is that each folder starts with its own settings, MCP servers and history, unless a tool shares them.

## How the tools compare

Taken from each project's own documentation and source code on 2026-12-26. None of the other tools was installed or run for this page.

| Tool | Approach | Accounts at once | 5-hour and weekly usage | When a limit is reached | Platforms |
| --- | --- | --- | --- | --- | --- |
| ccam | Separate folders | Yes | Yes, `ccam usage` | A desktop notification, with the ccam plugin; `ccam next --auto --continue` moves the conversation to the account with the most room, with or without shared history; `/ccam:switch` hands it to the account you name or the next one; optional `auto_switch` (Linux, macOS) moves it by itself; `ccam --fallback` reruns `-p` jobs; `ccam pick` spreads workers | Linux, macOS, Windows |
| [Paradev](https://paradev.com) | Desktop app; a folder per account, or logins kept in Paradev's router | Yes | Yes, in the app | Local accounts: new agents start on the first one in your order that has room, and in a stopped chat you choose **Switch account**; Managed accounts: its router tries them in order | macOS; Linux (experimental) |
| [claude-swap](https://github.com/realiti4/claude-swap) | Swaps the login; separate folders with `cswap run` | Yes, with `cswap run` | Yes | `cswap auto` switches the login at a threshold (90% by default); the running session continues once you confirm, or without asking if you turn that check off | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Separate folders; a local proxy for pooled accounts | Yes | Partly: its macOS menu bar app; for proxy accounts also a command and the web dashboard | Accounts added to the proxy take over from each other; accounts with their own folder do not | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Separate folders | Yes | Yes | Routes choose an account with quota before `clausona run` starts, can wait for a reset, and hand out distinct accounts to workers; a running session stays | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Swaps the login; separate folders with `clauth start` | Yes, with `clauth start` | Yes | Optional fallback chain that switches shortly before the limit, while its terminal app or daemon runs | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Swaps the login, or isolated profiles | Yes, with isolated profiles | Yes | `caam run` retries non-interactive commands on another account | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Swaps the login and wraps `claude` | No, one active account | Yes | Swaps the login, restarts Claude Code and resumes the same conversation | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Swaps the login | No | Yes | Optional switch at a threshold | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Swaps the login | No | Yes | Optional switch at 100% | macOS |

ccswap is a fork of claude-swap that also manages Codex logins. [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) and [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) also give each account its own folder. Several of these tools also handle other coding agents, such as Codex or Gemini.

## Price and license

| Tool | Price | License | Sign-up with the maker |
| --- | --- | --- | --- |
| ccam | Free, every feature | MIT | No |
| Paradev | Free plan: desktop app, command line and local workspaces, with several accounts. [Paid plans](https://paradev.com/pricing): Pro $20 per user a month ($16 billed yearly) adds remote access, phone apps, automations and cloud workspaces; Team $60 ($54 billed yearly); Ultra $200; Enterprise on request | MIT | Yes, with GitHub or Google, on the Free plan too |
| claude-swap, CCS, clausona, clauth, CCSwitcher | Free | MIT | No |
| CAAM | Free | MIT with a rider that grants no rights to OpenAI or Anthropic | No |
| cux | Free | GPL-3.0 | No |
| Claude Switcher | Free | MIT according to its README; the repository has no license file | No |

Your Claude subscriptions are paid to Anthropic in every case. No tool on this page includes Claude usage.

## Feature by feature

"–" means that neither the documentation nor the source shows the feature. Conditions are in the cell.

| Feature | ccam | Paradev | claude-swap | CCS | clausona | clauth | CAAM | cux | CCSwitcher | Claude Switcher |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Several accounts at once | Yes | Yes | Yes | Yes | Yes | Yes | Yes | No | No | No |
| Moves a running session by itself | Optional, at the limit (Linux, macOS) | Managed accounts, through its router | Optional | Proxy accounts | – | Optional | Optional, in tmux or WezTerm | Yes | Optional | Optional |
| Switches a running session before the limit | No | – | Yes | – | – | Yes | – | With a lower threshold | Yes | – |
| Same conversation on the next account | Yes, as a copy without shared history | Yes | Yes | With shared history | With shared history | Yes | With shared history | Yes | Yes | Yes |
| Reruns a `claude -p` job at the limit | Yes | – | – | – | – | – | Yes | – | – | – |
| Picks an account with room for a new agent or script | Yes, by usage | Yes, in your order | Yes, by changing the login | Proxy accounts | Yes, by usage | Yes | Yes, by usage | – | – | – |
| Choose which items accounts share | Each item, per group | Fixed list | Settings and history | Settings and history | History | All or nothing | Extensions, item by item | One folder | One folder | One folder |
| Account per project folder | Yes | – | Yes | – | Yes | – | Yes | Yes | – | – |
| API keys | Yes | Yes | Yes, not with `cswap run` | Yes | Yes | Yes | Yes | – | – | – |
| Token counts or costs | Tokens; costs through ccusage | Both | Tokens | Both | Both | Both | Both | Tokens | Both | – |
| Other coding agents | No | Codex and many more | No | Codex, Droid | Codex | Codex | Codex, Gemini and more | – | No | Codex |
| Interface besides commands | Terminal dashboard, menu bar through SwiftBar | Desktop app | Terminal dashboard, menu bar | Web dashboard, menu bar | Terminal dashboard | Terminal dashboard | Terminal and web dashboards | – | Menu bar, widgets | Menu bar |
| Creates a git worktree per agent | Only Remote Control sessions | Yes | Only Remote Control sessions | – | With its plugins | – | – | – | – | – |
| JSON output for scripts | Yes | Yes | Yes | Yes | Yes | Yes | Yes | Some commands | – | – |

## What each tool offers, and whether ccam has it

| Tool | What it stands out for | In ccam |
| --- | --- | --- |
| Paradev | One window for many agents: a worktree per task, diffs and pull requests, cloud workspaces, phone apps, automations | Several accounts, their usage, shared setup and history: yes. From a phone: with [Claude Code's Remote Control](/guides/remote-control). Worktrees, diffs, cloud workspaces and automations: no |
| claude-swap | Switches before the limit; a Claude Desktop window per account; export and import of accounts | A Claude Desktop window per account, with `ccam desktop` (macOS, Windows; experimental). Moves a session only after the limit; no export |
| CCS | Third-party and local models, a web dashboard, a proxy that spreads requests | [API key accounts](/features/api) for endpoints in Anthropic's format, a terminal dashboard; no proxy |
| clausona | Routes that choose an account per run, MCP servers on or off per account, plugins that run fleets of workers | `ccam pick` and `ccam next --auto` choose by usage, groups decide who gets the MCP servers, [`ccam agent`](/features/agent) runs subagents on other accounts |
| clauth | A fallback chain, handing a prompt to another account from inside Claude Code, permission questions on a phone | `auto_switch` after the limit, `ccam agent`; from a phone with Remote Control |
| CAAM | Many agents, retries of `claude -p`, cooldowns and health scores, sync over SSH | Retries with `--fallback`, and a limit record that skips full accounts; no other agents, no sync |
| cux | Continues a stopped session by itself, a pool of accounts per project, retries after API errors | `auto_switch`, and [one account per folder](/features/folder); no pools, no retries after API errors |
| CCSwitcher, Claude Switcher | Usage and switching in the macOS menu bar | Usage in the terminal, the [dashboard](/features/dashboard) and Claude Code's status line, and in the menu bar with `ccam menubar`, which needs SwiftBar |

## Orca, T3 Code and cc-switch

These three desktop apps do much more than switch accounts, so they are not in the tables above. All are free and under the MIT license, and run on macOS, Windows and Linux. Taken from their own documentation and source code on 2026-12-26; none was installed or run.

- **[Orca](https://github.com/stablyai/orca)** runs many kinds of agents in one window, with a phone app. Each Claude account you add gets its own folder, and choosing another account applies to new sessions. It shows the usage of every account, and can move a session to the next one at a limit; the documentation describes that for Codex, and the source covers Claude too. It sends usage data under random identifiers unless you turn that off.
- **[T3 Code](https://github.com/pingdotgg/t3code)** controls Claude Code, Codex and other agents from a desktop, a browser or a phone. For a second Claude account, you create a folder, sign in there with `CLAUDE_CONFIG_DIR` and add it in the settings. A conversation stays with the folder it started in, and there is deliberately no automatic switching. It sends some usage data unless you turn that off.
- **[cc-switch](https://github.com/farion1231/cc-switch)** switches the provider and model that Claude Code, Codex and other tools use. With several Claude subscriptions, it either swaps the login for every terminal and editor at once or opens a terminal in an account's own folder. It shows the quota left, and by design does not change accounts when one runs low.

ccam does only the accounts, in the terminal you already use: it shares the setup item by item, continues a conversation as another account, and picks accounts for scripts. For an app around your agents, choose Orca or T3 Code; to change providers and models often, cc-switch.

## Paradev or ccam?

Paradev (formerly Superset) is a workspace, and ccam is a launcher. Both can give each account its own folder, show the 5-hour and weekly usage of every account, share settings, extensions and MCP servers, and continue a conversation as another account. They differ in the following:

- **Where you work.** Paradev's account order applies to agents started through Paradev: in its app, its terminals or with its command line. ccam works in any terminal and in scripts, on Windows too.
- **At a limit.** With Local accounts, Paradev starts new agents on the first one in your order that has room, and you move a stopped chat yourself. With Managed accounts, its router tries them in order. ccam chooses by how much room each account has, reruns `claude -p` jobs with `--fallback`, and moves a stopped session by itself if you turn on `auto_switch` (Linux, macOS).
- **Where logins go.** Paradev's form for adding an account starts on **Managed**, which stores the login in Paradev's router so that it also works in cloud workspaces. Claude Code's requests then go through that router, according to [Paradev's developer notes](https://github.com/ParadevAI/Paradev/blob/4e4809569259cf7e92ab67707d2b4f73b6a220aa/docs/agent-tooling.md), although its FAQ says that Paradev never proxies model calls. **Local** keeps the login on your computer. With ccam a login always stays on your computer, and requests go straight to the endpoint of the account.
- **Sharing.** Paradev shares a fixed list. In ccam you choose item by item and account by account.
- **Sign-up and telemetry.** Paradev needs a sign-in and sends usage data unless you turn it off. ccam has neither.
- **Everything around the agent.** Worktrees, diffs, pull requests, a browser, cloud workspaces and phone apps are in Paradev and not in ccam.

## How they are built

| Tool | Written in | While Claude Code runs | Copies logins between places | What accounts can share |
| --- | --- | --- | --- | --- |
| ccam | Go, one static binary | Nothing by default: ccam replaces itself with `claude` (on Windows, where that is not possible, it waits for Claude Code to exit); with `relay` or `auto_switch` on, ccam keeps running alongside interactive sessions, and with `--fallback` and `ccam agent` it stays as the parent process | No | Groups: each names the items it shares and its accounts; an account can be in several |
| Paradev | TypeScript, a desktop app (Electron) | The app and its background service; Managed accounts add Paradev's router | Local accounts: no; Managed accounts are stored in the router | A fixed list from `~/.claude`: settings, `CLAUDE.md`, extensions, MCP servers, history |
| claude-swap | Python 3.12+, installed with uv or pipx | Nothing with `cswap run` (on Windows it waits for Claude Code); `cswap auto` and the menu bar app keep running | Yes, when it swaps the login and into the folders of `cswap run` | With `cswap run`: settings, `CLAUDE.md`, skills, commands, agents and rules together, not plugins; history can be turned off; MCP servers copied at each launch |
| CCS | Node.js 18+ or Bun | CCS stays as the parent process; pools add a local proxy | No for its account folders; pools keep their own logins | Shared or local per account, history in context groups; MCP servers copied |
| clausona | TypeScript, Node.js 20+ | Plain `claude` runs through a shell function; `clausona run` keeps Node as the parent; a background Node process after each exit | No, but it renews idle accounts' tokens itself to read their usage | Everything except per-account files, from one primary; conversations optional; servers added with `claude mcp add` are not shared |
| clauth | Rust | With `clauth start`, clauth stays as the parent process; its terminal app or daemon for automatic switching | Yes, when it swaps the login | All of `~/.claude`, or nothing |
| CAAM | Go | Depends on the mode; an optional daemon | Yes, in its vault and shallow modes | Depends on the mode: one folder, chosen extensions, or shared history with separate settings |
| cux | Go | A wrapper stays around `claude` | Yes | Everything: one folder |
| CCSwitcher, Claude Switcher | macOS apps (Swift, Python) | The menu bar app | Yes | Everything: one folder |

## Speed and size

Only ccam was measured for this page. The other figures are what each project publishes, and they measure different things, so they do not rank the tools. Download sizes are those of the latest release on 2026-12-26.

| Tool | Published speed | Download |
| --- | --- | --- |
| ccam | About 4 ms added to each launch | 4 to 5 MB |
| Paradev | – | 240 to 275 MB |
| claude-swap | – | Python package; needs Python |
| CCS | – | npm package; needs Node.js or Bun |
| clausona | A tenth of a second or more when clausona itself starts; plain `claude` usually starts from a cached script without it | 1.5 MB; needs Node.js |
| clauth | – | 21 to 30 MB |
| CAAM | About 50 ms to switch a login | 11 to 12 MB, compressed |
| cux | About 2 seconds to restart Claude Code on the next account | 6.5 to 7 MB |
| CCSwitcher | – | 7.5 MB |
| Claude Switcher | – | 16 MB |

## What ccam does well

### Logins stay where Claude Code put them

ccam never copies a Claude login from one place to another. Each account's login stays in its own folder, or on macOS in that folder's own Keychain item, and Claude Code is the program that renews it. There is no saved copy that can fall out of sync. An existing `~/.claude` registered with `ccam import` keeps the Keychain item that plain `claude` uses, so it stays signed in either way.

ccam renews an expired token only in the dashboard and with `ccam usage --refresh`. For a login in the macOS Keychain, it starts Claude Code for a moment and has it renew the token. Any other login it renews itself, except in an imported `~/.claude`: it takes a lock first and refuses while that account is running, however Claude Code was started (including background sessions and their daemon), and while Claude Code itself is renewing that login, so it never rotates a token under a live session.

### By default, nothing runs between you and Claude Code

ccam reads one file, checks its links and replaces itself with `claude` (`exec`). By default, while you work there is no ccam process, wrapper, proxy or daemon: standard input, signals and the exit code belong to Claude Code, and its requests go straight to Anthropic. Windows cannot replace a process, so there ccam starts Claude Code with the same console and waits for its exit code, doing nothing else. With `relay = true` or `auto_switch = true`, ccam keeps running the same way alongside interactive sessions, so it can continue a conversation on another account; Claude Code's requests still go straight to Anthropic.

Starting an account this way adds about 4 ms, under 6 ms at the 95th percentile, with 12 MB of peak memory ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) with hyperfine, 300 runs). On the same laptop, starting the Python interpreter alone takes 13 ms and Node.js 31 ms, before a program does anything.

### Groups decide what is shared

MCP servers, `settings.json`, `CLAUDE.md`, extensions (agents, commands, skills, plugins) and conversation history are five separate items. A group names the items it shares and the accounts in it, so two work accounts can share history in a `work` group while a personal account keeps its own, and all three share the same MCP servers through `default`. `ccam group set work --add memory` updates every account in the group in one plan; the [dashboard](/features/dashboard) does the same with checkboxes and grays out an item an account already gets from another group.

- MCP servers are passed with `--mcp-config` at launch, so by default a launch never touches `.claude.json`, the file Claude Code rewrites while it runs. ccam writes there only in steps that say so, under Claude Code's lock and with a backup: for Remote Control after asking, when an account leaves or rejoins MCP sharing, when `ccam mcp` changes servers that were copied there, when you copy servers from `~/.claude`, and for `ccam mcp import`. `ccam mcp add` adds a server once for the whole group.
- The other items are links into the group folder, so a change made in one account shows up in the others at once. Nothing is copied at launch.
- Logins, `.claude.json` and running state are never shared.

### Every change is shown first and backed up

`ccam group` and `ccam migrate` print a plan and ask before they move anything. When a file differs between an account and its group, you choose: keep the group's, use yours, or merge the JSON; inside folders the group's copy stays and the plan names the files that differ. Originals go to `.ccam-backup/<time>/`, a removed account is logged out and its folder goes to a trash folder, and files are replaced in one rename, so an interrupted write leaves the old file. `--dry-run` shows what launching, sharing, migrating, shortcuts, updates and repairs would do. `ccam doctor --fix` repairs broken links and permissions.

### The same conversation in the next account

`ccam next --auto --continue` asks every account for its usage at once, opens the one with the most room and continues the conversation. With shared history it is the same conversation; without, Claude Code copies it into the new account (`--resume <file> --fork-session`), and ccam says how many tokens the first reply reads again.

When a limit stops a session, the ccam plugin's hook shows a notification in terminals that support one, and `/ccam:switch` hands the conversation on. By default you decide when to switch. With `auto_switch` on (Linux, macOS), ccam moves the session itself, but only after Claude Code has stopped it at a limit, and only to an account of the same kind as the one it leaves: another seat of the same organization, or another personal plan ([details](/features/auto-switch)).

Nothing watches your usage in the background, and by default choices by usage stay within the same Team or Enterprise organization, or among personal plans, as long as ccam knows the plans of both accounts, so a company conversation does not land on a private account by accident. With `ccam statusline`, the status line suggests the command once an account reaches 90%.

Scripts cannot wait for you, so `ccam --fallback work -p "…"` switches for them: when the account reaches its limit, the same command runs again as the account with the most room, and only the output of the run that finished is printed. A failure that is not a usage limit is passed on as it is. For parallel workers, `ccam pick` hands each one a different account with room, and both exit with code 75 when no account has any left.

### The right account in each folder

`ccam folder work ~/code/company` makes every launch without an account name inside that folder use `work`, while the rest of your projects keep the default account. The setting lives in the same `config.toml` every launch reads, so it costs no time.

### One binary, checked downloads

ccam is a static binary of about 12 MB with no runtime to install, for Linux, macOS and Windows. The install scripts (`install.sh`, `install.ps1`) and `ccam update` check every download against the release's SHA-256 checksums, and ccam never updates without asking. It has no telemetry: the only requests it makes are usage lookups to Anthropic for your accounts, in parallel with a 3-second timeout and a 60-second cache, renewals of expired logins in the dashboard and with `ccam usage --refresh`, the dashboard's check on GitHub for a newer release when it opens, and the downloads you ask for. With `usage_source = "claude"`, even those go through Claude Code, and ccam sends no token.

## Where other tools do more

- Paradev is a whole workspace: it creates worktrees, shows diffs and pull requests, runs agents in the cloud and has phone apps. ccam only runs Claude Code.
- claude-swap, clauth and CCSwitcher can switch the login under a running session before the account reaches its limit, and cux restarts the session on the next account by default. ccam switches `-p` runs with `--fallback`, and moves an interactive session by itself only with `auto_switch` on (Linux, macOS) and only after Claude Code has stopped it at a limit; otherwise you move it, with a notification at the limit and `/ccam:switch`.
- On Windows without Developer Mode, ccam shares folders but cannot share single files such as `settings.json` (the first `ccam add` then shares only MCP servers and extensions); claude-swap and CCS copy them there instead.
- CCSwitcher, Claude Switcher, claude-swap and CCS have a macOS menu bar app of their own; ccam's menu needs SwiftBar.
- Paradev, CCS, clausona, CAAM, clauth, ccswap and Claude Switcher also manage Codex and other coding agents.
- clausona also turns MCP servers on and off per account (ccam decides that by group), tracks local token cost itself (ccam counts tokens with `ccam tokens` and leaves costs to [ccusage](https://ccusage.com): `ccam ccusage`), and ships Claude Code plugins that run fleets of workers in tmux and other terminals.
- CAAM, CCSwitcher and Claude Switcher install with Homebrew, and clauth and CAAM sign their release checksums. ccam installs with Homebrew too, and checks checksums without a signature.

## Which one fits?

No tool is best for everyone. For running several Claude Code accounts from a terminal, we recommend ccam, and we make it, so check the tables against your own needs.

- **ccam**: accounts side by side, one shared setup, the same conversation in the next account and, by default, nothing running alongside Claude Code. Free, without a sign-up, on Linux, macOS and Windows.
- **Paradev**: several kinds of agents in one desktop app, with worktrees and code review, on macOS. Free for local work; remote access, phone apps and the cloud are paid.
- **claude-swap, clauth or CCSwitcher**: a running session that changes accounts before the limit. claude-swap and clauth can also run accounts side by side; CCSwitcher is a macOS menu bar app with one active account.
- **CCS**: third-party and local models next to your Claude accounts, and Codex.
- **clausona, clauth or CAAM**: Codex accounts as well, managed from a terminal.
- **[Plain shell aliases](/compare/aliases)**: two accounts with nothing shared.

Whether you may use more than one account depends on the terms that apply to each one. Read those terms before you start.

**Team and Enterprise seats.** Automatic account selection (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, the dashboard's `n` and, once you turn it on, [`auto_switch`](/features/auto-switch)) also switches between seats of the same Claude Team or Enterprise organization, which may violate Anthropic's terms. Read the [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) and check with your organization and Anthropic before you rely on it.
