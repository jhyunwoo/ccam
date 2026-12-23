---
title: Using herdr and the Herdr app with ccam
description: Use ccam in herdr or the Herdr app. See which account each pane or terminal uses, get conversations back after a restart, and hand work to other accounts.
updated: 2026-12-23
order: 0
translation: source
---

[herdr](https://github.com/ogulcancelik/herdr) and the Herdr app both put several Claude Code sessions on one screen. ccam works with both, so each session keeps its own account. You get three things:

- You can tell which account each session runs as.
- After a restart, a session comes back as the same account, in the same conversation.
- A session can hand a task to your other accounts, in a window where you watch it work.

Without ccam, none of this happens:

- Every session is just `claude`, so you cannot tell the accounts apart.
- After a restart, herdr reopens a session with a plain `claude --resume`. That uses `~/.claude`, not the account's folder, so the conversation is not found or opens under the wrong account.
- After a restart, the Herdr app brings a terminal back as an empty shell.
- A task handed to another account runs out of sight.

## Which one do you use?

They are two different programs.

| | herdr | Herdr app |
| --- | --- | --- |
| What it is | A terminal multiplexer for coding agents. Its command is `herdr`. | A desktop app. Its engine is herdr-core. Its commands are `herdr-app` and `hc`. |
| Claude Code runs in | A pane | A terminal (a tab) |
| You are inside it when | `echo $HERDR_ENV` prints `1` | `echo $HC_TERMINAL_ID` prints an address such as `t1w` |

If herdr runs inside a Herdr app terminal, ccam treats it as herdr. This page gives the steps that are the same once, and marks the ones that differ.

The examples use two accounts, `c2` and `c3`. Use your own account names. `ccam list` shows them.

## Set it up

Do this once on each computer where herdr or the Herdr app runs, in the order below. A session that is not in herdr or the Herdr app is not affected, and there is no setting to turn on.

### Check the versions

Run these in a shell:

```sh
ccam --version
herdr status
hc --version
```

- **ccam 0.21.0 or later.** 0.20.0 is enough for herdr. The Herdr app needs 0.21.0. Run `ccam update` to get the latest ccam.
- **herdr 0.9.2 or later.** Older herdr ignores the restore command. `herdr status` shows two versions, the client's and the running server's under `server:`. The server's is the one that counts. After `herdr update` the two can differ until the server restarts.
- **The Herdr app.** This guide was checked with Herdr app 0.1.21 and its engine, herdr-core 0.1.23. `hc --version` prints the herdr-core version.

You need only the line for the one you use.

### Make sure panes find ccam

The plugin's hooks run `ccam hook herdr`, and a restore runs `ccam run …` in a new shell in the pane. Both need `ccam` on the `PATH` of the shell that herdr or the Herdr app starts. Open a new pane or terminal and run:

```sh
command -v ccam
```

It should print a path, such as `/home/you/.local/bin/ccam`. If it prints nothing, add the folder that ccam is in to `PATH` in your shell's startup file, such as `~/.zshrc` or `~/.bashrc`. The install script puts ccam in `~/.local/bin`, and `go install` in `~/go/bin`. Then open a new pane: one that was already open keeps its old `PATH`.

In the Herdr app, `herdr-core` or `hc` must also be on that `PATH` (`command -v hc`). herdr needs nothing more, because it tells each pane where its own `herdr` is.

### Install the plugins

Start a session with ccam, for example `ccam c2`, and install the plugins inside Claude Code:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

```sh
/plugin install ccam --marketplace jhyunwoo/ccam
```

- `ccam-herdr` names the account in herdr's sidebar or in the terminal's label, and sends the restore command. It runs `ccam hook herdr` when a session starts and when a turn ends.
- `ccam` is for handing work to your other accounts in a window of their own ([below](#hand-work-to-your-other-accounts)). Its skill tells Claude Code when and how to do it. Skip it if you only want the name and the restore.

Install them once. Accounts that share extensions through a group, as the `default` group does, all load them ([Claude Code plugin](/docs/install#claude-code-plugin)). To see which accounts load them, run `ccam ext` in a shell:

```console
$ ccam ext
Plugins
                   c2       c3       c4
  ccam-herdr@ccam  default  default  -
  ccam@ccam        default  default  -
```

A group name such as `default` means the account loads the plugin from that group, and `account` means from its own folder. `-` means the account does not load it: start that account (`ccam c4`) and install the plugins there too. `(off)` means the plugin is installed but turned off. Turn it on in `/plugin` in a session of that account.

A session that was already running when you installed the plugins may not load them until it starts again.

### Leave out herdr's Claude Code integration

herdr has its own integration for Claude Code (`herdr integration install claude`). Do not use it with ccam. It reopens panes too, so both would try. ccam's command goes first. But a pane that ccam has not reported yet, for example one still waiting for its first turn to end, falls back to herdr's own `claude --resume`. That opens under `~/.claude`, possibly as the wrong account.

The integration is a `SessionStart` hook that runs `herdr-agent-state.sh`. herdr writes it into the Claude Code folder of the shell you install it from. From a plain shell that is `~/.claude`, which only a plain `claude` reads, so there it does no harm to ccam's sessions. From a shell inside a ccam session, such as Claude Code's own Bash tool, it is that account's folder. `ccam migrate` also copies the hook along with `~/.claude/settings.json`. To find it in your accounts:

```sh
grep -l herdr-agent-state ~/.local/share/ccam/profiles/*/settings.json
```

Each file this prints loads the integration. Open it and delete the `SessionStart` entry whose command runs `herdr-agent-state.sh`. When the file is shared through a group, the path is a link into `~/.local/share/ccam/groups/`, and the change applies to every account in that group. The pattern covers the accounts that ccam created. An account that you registered with `ccam import` keeps the folder it had, which `ccam list --json` shows.

### Start each session with ccam

Open a pane or a terminal and start Claude Code with ccam, as usual. In herdr, with the default keys, `ctrl+b` then `v` or `-` splits the pane, and `ctrl+b` then `c` opens a tab.

```sh
ccam c2
ccam c3 --model opus
ccam "$(ccam pick)"
```

`ccam c2` starts the account `c2`. `ccam "$(ccam pick)"` starts the account with the most room, so panes opened one after another spread over your accounts ([Picking an account for scripts](/features/pick)).

Only a session that ccam starts has an account. A plain `claude` is not ccam's, and ccam does nothing for it. That includes the Claude tab in the Herdr app's + menu, which starts a plain `claude`. In the Herdr app, run `ccam c2` in a terminal, or open a tab that starts it for you:

```sh
herdr-app do tab.new --name c2 --folder "$PWD" --argv '["ccam","c2"]'
```

This opens a tab named `c2`, in the current folder, that runs `ccam c2`. If you ask Claude Code to open another Claude Code for you, the ccam plugin's skill does the same, so the new session has an account.

In herdr, do not start Claude Code with `herdr agent start --kind claude`. It types a plain `claude` into the pane, so that session has no account, and ccam sets no sidebar name or restore command for it.

### Check that it works

Start `ccam c2` in a pane or terminal, send one prompt, and wait for the answer.

- **In herdr,** the pane's name in the sidebar changes from `claude` to `claude · c2`.
- **In the Herdr app,** run `hc get $HC_TERMINAL_ID` in that terminal. Type `!` first to run it from Claude Code's prompt. The output should have `"ccam.account":"c2"` under `labels`. It should also have `"keep":true`, which a terminal needs to come back after a restart ([below](#get-the-conversation-back-after-a-restart)).

To try a restore in herdr, stop its server with `herdr server stop` and run `herdr` again. This ends every program in every herdr pane, so do it when nothing else is running there. The pane should open as `ccam run c2 --resume …` in the same conversation. Detaching with `ctrl+b` then `q` stops nothing, so it needs no restore. herdr reopens agent panes unless `~/.config/herdr/config.toml` turns it off:

```toml
[session]
resume_agents_on_restore = false
```

Remove that line if you have it. The Herdr app restores at the next restart of its engine or of the computer.

If something is missing, see [Problems and fixes](#problems-and-fixes).

## See which account a session uses

**In herdr,** the pane's name in the sidebar changes from `claude` to `claude · c2` within a few seconds. It is the same text ccam puts in the terminal title. herdr removes the name when Claude Code exits.

**In the Herdr app,** the terminal gets a label, `ccam.account=c2`. Run this in the terminal to see it:

```sh
hc get $HC_TERMINAL_ID
```

The app's sidebar still shows the tab name or Claude Code's title for your own session, because the app has no place for a program to put an account name there. The account shows on the helper rows of agents ([below](#hand-work-to-your-other-accounts)). If the session goes on as another account, for example at a usage limit, the label changes with it.

## Get the conversation back after a restart

After a turn has ended, ccam tells herdr or the Herdr app how to reopen the session. When it restarts, it runs this command in the session's folder:

```console
ccam run c2 --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

The conversation opens as `c2`, and you are back where you were.

- **In herdr,** this happens when herdr restarts. Each pane that ccam reported reopens with its command.
- **In the Herdr app,** this happens when the app's engine restarts or the computer reboots, and only for a terminal that is kept. A kept terminal that ccam did not report reopens as an empty shell in its folder. A terminal that is not kept is not restored.

Terminals you open in the app's window are kept. One opened another way, for example from the mobile app, may not be. `hc get $HC_TERMINAL_ID` shows whether a terminal is kept, and this turns it on:

```sh
hc keep $HC_TERMINAL_ID
```

### What a restore brings back

The session comes back as it was:

- **Permission mode and effort.** The mode the session was in when the turn ended, including one you changed with Shift+Tab, and its effort level. `default` is written out too, so the account's `permissions.defaultMode` setting does not give the restored session another mode.
- **Start flags that `--resume` does not bring back.** The flags you gave when you started the session, such as `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` and the tool and system prompt flags. The prompt, `--worktree` and the flags that choose a conversation are left out. The shared MCP servers need no flag in the command, because `ccam run` adds them again.
- **`--no-auto-switch`.** A session you started with it stays [on its account](/features/auto-switch#keep-one-session-on-its-account) after the restore too.
- **Bypass mode only when the session could enter it.** It comes back if the session started in `bypassPermissions` mode (`--dangerously-skip-permissions` or `--permission-mode bypassPermissions`) or with `--allow-dangerously-skip-permissions`. A session that started without them is restored without bypass, whatever the conversation file says. ccam reads this from the start flags of the Claude Code process itself, not from the hook's input, its environment variables or the conversation file, which a command running in the session could forge or edit.
- **Windows brings back less.** ccam cannot read another process's start flags there, so the command carries the permission mode and effort but no start flags and never bypass. The Herdr app on Windows gets the label and no restore.

ccam builds the command the way it does for a hop to another account (`relay`, `auto_switch`), so a restore and a hop treat the same flags the same way. If a flag breaks the limits for a restore command (a `'` in a system prompt in herdr, or more than 64 arguments in either), the command keeps only the mode, the effort and `--no-auto-switch`.

## Hand work to your other accounts

From a Claude Code session in herdr or the Herdr app, `ccam agent --pane "<task>"` runs the task as an interactive Claude Code in a window of its own, as one of your accounts. The session's own account may be the one. You watch it work, you answer its permission prompts, and its answer goes back to your session.

You rarely type this command yourself. With the `ccam` plugin installed, ask Claude Code in plain words, for example "review this change on one of my other accounts, and let me watch". The plugin's skill makes Claude Code start the agent with `--pane`, in herdr and in the Herdr app. `/ccam:agent-driven-development` does it for every task of a plan. The `ccam-herdr` plugin is not needed for this.

**In herdr,** the agent opens in a new pane beside yours, without taking focus. The sidebar names it `claude · c3 · agent`. herdr shows a notification when it waits for you. The pane stays open when the agent is done, and a follow-up can reuse it.

**In the Herdr app,** the agent opens in a helper terminal under your session. The sidebar shows it as a row named after the account, `c3`. If a terminal with that name is already open, the row is `c3-2`.

- Click the row to look at what the agent is doing and to answer its permission prompts.
- When it waits for you, the app marks its tab and space as needing you.
- When it has answered, ccam ends it and removes the terminal, so the row goes away. Your session gets the answer.
- At a usage limit, the agent goes on as another account in a new terminal, and ccam removes the old one.
- If the run fails or you stop it, the terminal stays so you can read it with `hc read <terminal>`.
- A follow-up with `--resume` opens a new terminal.

Your session sees these lines in the Herdr app:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as c3 in Herdr terminal t5k; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in Herdr terminal t5k is waiting for you
The change drops the last token of every line …
ccam: agent finished as c3; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

The second line appears when the agent stops for a permission prompt. In herdr, these two lines name the pane instead of the terminal: `ccam: agent runs as c3 in herdr pane w1:p4; session …` and `ccam: the agent in pane w1:p4 is waiting for you`.

If you ask Claude Code to start another Claude Code, it starts it through ccam and not with `hc run … claude`, so the agent gets an account and ccam's limits. In the Herdr app, ccam only touches terminals it opened. It never stops or restarts the app's engine. [In herdr](/features/agent#in-herdr) describes how `--pane` works in full.

## Limits

- **Before the first turn ends.** Claude Code writes the conversation file after your first prompt, and a conversation that does not exist cannot be resumed. A restart before that does not restore the session. The account label or sidebar name is already there.
- **Right after `/clear`.** The new session has no conversation file yet, so the earlier restore command stays until the next turn ends. A restart in between opens the conversation from before `/clear`.
- **`claude -w` sessions.** Claude Code stores the conversation under the worktree, and the restore command runs in the session's folder, so `--resume` may not find it. The `--worktree` flag is not carried over.
- **A pane where Claude Code exited before (herdr).** herdr may drop the sidebar name sent when a new session starts in such a pane. The name shows after the first turn ends.
- **A session opened with `--resume` or `--continue` (herdr).** ccam sends the command at the start, but herdr may not have noticed Claude Code yet and refuses it. The end of the first turn sends it again. A restart before that does not restore the pane.
- **Older herdr.** Before 0.9.2, herdr ignores the restore command.
- **A terminal made before the Herdr app gave terminals a token.** Such a terminal gets the label, but ccam cannot sign a restore record for it. Open a new terminal.
- **Another sender of restore records (Herdr app).** If Claude Code or another program starts to send its own restore record for the same session, the latest one wins. ccam sends one after every turn, so ccam's is usually the one that stays.

These follow the documentation and source of herdr 0.9.5 and herdr-core 0.1.23. Either may change how it takes reports.

## Problems and fixes

### A hook error appears at every session start and turn end

The plugin is newer than your ccam, which does not know `ccam hook herdr` yet (`ccam hook --help` shows the hooks your ccam has). Run `ccam update`.

### The sidebar still shows `claude` (herdr)

Check that `echo $HERDR_ENV` prints `1` in the pane, that you started the session with `ccam <name>` (a plain `claude` is not ccam's), and that the account loads the plugin: `ccam ext` lists it. In a pane where Claude Code exited before, the name appears when the first turn ends ([Limits](#limits)).

### The terminal has no `ccam.account` label (Herdr app)

Check that `echo $HC_TERMINAL_ID` prints an address, that you started the session with `ccam <name>` and not from the + menu's Claude tab, and that the account loads the plugin (`ccam ext`). The label needs `herdr-core` or `hc` on the `PATH` Claude Code sees. A shell you reached with ssh from an app terminal has `HC_TERMINAL_ID` but may not have them, and then ccam does nothing.

### After a restart the pane opened as the wrong account, or not at all (herdr)

The conversation had no finished turn yet, or herdr is older than 0.9.2, or `resume_agents_on_restore = false` is in herdr's config ([above](#check-that-it-works)), or herdr's own Claude Code integration reopened a pane that ccam had not reported yet ([above](#leave-out-herdr-s-claude-code-integration)). To continue by hand, run `ccam c2 --resume` in the pane's folder.

### After a restart the terminal is an empty shell, or gone (Herdr app)

An empty shell means the conversation had no finished turn yet, or the terminal was made before the app gave terminals a token, or the session was not started by ccam. A terminal that is gone was not kept: run `hc keep $HC_TERMINAL_ID` next time ([above](#get-the-conversation-back-after-a-restart)). To continue by hand, run `ccam c2 --resume` in the folder.

### The restored session is missing a flag

The command carries the flags that the Claude Code process was started with. A flag you set later, for example with `/add-dir`, is not one of them. A command that breaks the limits for a restore command (see [What a restore brings back](#what-a-restore-brings-back)) keeps only the mode and effort.

### `--pane needs herdr or the Herdr app`

`ccam agent --pane` exits with code 2 and this message when it does not run from a Claude Code session inside herdr or the Herdr app. Start the session in a pane or terminal. In the Herdr app, `herdr-core` or `hc` must also be on the `PATH`.

### A helper terminal stayed open (Herdr app)

ccam keeps the terminal of an agent that failed or that you stopped, so you can see why. Read it with `hc read t5k`, and remove it with `hc rm t5k` when you are done. ccam removes the terminal itself after an answer, or when the agent goes on as another account at a usage limit.

### ccam could not start the agent in a terminal (Herdr app)

ccam says one of three things:

- `herdr-core could not start the agent in a Herdr terminal (…)` or `the Herdr terminal did not start ccam`. Nothing ran in a terminal. ccam removes the terminal it opened and runs the task in the background instead, as `ccam agent` does without `--pane`.
- `the agent's ccam in Herdr terminal t5k failed; see it with: hc read t5k`. ccam started in the terminal but failed before Claude Code ran, for example because `claude` was not found. ccam exits with `1` and leaves the terminal, which shows the error.
- `herdr-core did not see the agent's Claude Code start in Herdr terminal t5k, so ccam stopped it`. ccam exits with `1` and leaves the terminal for you to read.

## What ccam does

`ccam hook herdr` runs at the start of a session and at the end of every turn. It stops for a session nobody sits at (`claude -p`, background sessions), for `ccam agent` workers, for a subagent's turn, and for a session that ccam did not start.

- **In herdr,** it runs `herdr pane report-metadata … --display-agent "claude · c2"` for the name, and, when the conversation file exists and belongs to the account, `herdr pane report-agent-session … -- ccam run c2 --resume <id> …` for the restore command.
- **In the Herdr app,** it runs `hc label <terminal> ccam.account=c2`, and writes a restore record for the same command to Claude Code's terminal. The record is signed with the terminal's own token, so the app takes it only from a program in that terminal.

Each call to `herdr` or `hc` gets 2 seconds, any failure is ignored, and the hook never prints anything, so a missing or slow program never shows as a hook error. It only sets the name, the label and the restore command. The state the app shows for Claude Code (working, idle, blocked) stays its own: ccam never reports it. When Claude Code exits, both forget the restore command. Sending it again every turn is harmless, and is how a refused report gets another try.

## Related

- [Switching accounts](/features/launch)
- [Subagents on other accounts: in herdr](/features/agent#in-herdr)
- [Picking an account for scripts](/features/pick)
- [Continuing at the limit](/features/next)
- [Install ccam](/docs/install)
