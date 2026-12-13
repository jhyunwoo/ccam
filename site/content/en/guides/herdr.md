---
title: Using herdr with ccam
description: See which ccam account each herdr pane runs as, and reopen a pane's conversation as the same account after herdr restarts, with the ccam-herdr plugin.
updated: 2026-12-14
order: 5
translation: source
---

[herdr](https://github.com/ogulcancelik/herdr) is a terminal multiplexer for coding agents. If you run Claude Code in several herdr panes, each as a different ccam account, two things go wrong without help. The sidebar shows every pane as `claude`, so you cannot tell which account a pane uses. And when herdr restarts with its Claude Code integration installed, it reopens each pane with a plain `claude --resume <id>`, which uses `~/.claude` instead of the account's folder, so the conversation is not found or opens under the wrong account.

The `ccam-herdr` plugin fixes both. It tells herdr the account each pane runs as (the sidebar shows `claude · work`) and the command that reopens the conversation as that account.

## Set it up

You need herdr 0.9.2 or later, which accepts a restore command from a program, and a ccam release that includes `ccam hook herdr` (newer than 0.19.0). Run `ccam update` to get the latest ccam, then install the plugin inside Claude Code:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

The plugin adds hooks for `SessionStart` and `Stop` that run `ccam hook herdr`, so `ccam` must be on the `PATH` Claude Code sees. Install it once: accounts that share extensions through a group, as the `default` group does, all load it, and `ccam ext` shows which accounts do ([Claude Code plugin](/docs/install#claude-code-plugin)). Nothing else changes: there is no setting to turn it on, and a session that is not in a herdr pane is not affected.

## Start sessions in panes

Run ccam in a herdr pane as usual:

```sh
ccam work
ccam side --model opus
ccam "$(ccam pick)"
```

`ccam work` starts the account `work`. `ccam "$(ccam pick)"` starts the account with the most room, so panes opened one after another spread over your accounts ([Picking an account for scripts](/features/pick)). Within a few seconds the pane's name in herdr's sidebar changes from `claude` to `claude · work`, the same text ccam puts in the terminal title. herdr removes the name when Claude Code exits.

## What a restore brings back

After a turn has ended, herdr knows how to reopen the pane. When you restart herdr, it runs this command in the pane's folder, which is the folder the conversation belongs to:

```console
ccam run work --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

The conversation opens as `work`, and the session comes back as it was:

- **Permission mode and effort.** The mode the session was in when the turn ended, including one you changed with Shift+Tab, and its effort level. `default` is written out too, so the account's `permissions.defaultMode` setting does not give the restored session another mode.
- **Start flags that `--resume` does not bring back.** The flags you gave when you started the session, such as `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` and the tool and system prompt flags. The prompt, `--worktree` and the flags that choose a conversation are left out. The shared MCP servers need no flag in the command, because `ccam run` adds them again.
- **Bypass mode only when the session could enter it.** It comes back if the session started in `bypassPermissions` mode (`--dangerously-skip-permissions` or `--permission-mode bypassPermissions`) or with `--allow-dangerously-skip-permissions`. A session that started without them is restored without bypass, whatever the conversation file says. ccam reads this from the start flags of the Claude Code process itself, not from the hook's input, its environment variables or the conversation file, which a command running in the session could forge or edit.
- **Windows brings back less.** ccam cannot read another process's start flags there, so the command carries the permission mode and effort but no start flags and never bypass.

ccam builds the command the way it does for a hop to another account (`relay`, `auto_switch`), so a restore and a hop treat the same flags the same way. If a flag breaks herdr's limits for a restore command (a `'` in a system prompt, or more than 64 arguments), the command keeps only the mode and effort.

## Limits

- **Before the first turn ends.** Claude Code writes the conversation file after your first prompt, and a conversation that does not exist cannot be resumed. A herdr restart before that does not restore the pane. The sidebar name is already there.
- **Right after `/clear`.** The new session has no conversation file yet, so herdr keeps the command of the conversation before `/clear` until the next turn ends. A restart in between opens the old conversation.
- **A pane where Claude Code exited before.** herdr may drop the sidebar name sent when a new session starts in such a pane. The name shows after the first turn ends.
- **A session opened with `--resume` or `--continue`.** ccam sends the command at the start, but herdr may not have noticed Claude Code yet and refuses it. The end of the first turn sends it again. A restart before that does not restore the pane.
- **`claude -w` sessions.** Claude Code stores the conversation under the worktree, and herdr runs the restore command in the pane's folder, so `--resume` may not find it. The `--worktree` flag is not carried over.
- **Older herdr.** Before 0.9.2, herdr ignores the restore command.

These follow herdr 0.9.5's documentation and source. herdr may change how it takes reports.

## The herdr integration for Claude Code

You do not need `herdr integration install claude` with ccam, and it is better left out. Both would reopen a pane, ccam's command first. But a pane that ccam has not reported yet, such as one still waiting for its first turn to end, would fall back to herdr's own `claude --resume`, which opens under `~/.claude`, possibly as the wrong account.

`herdr agent start --kind claude` types `claude` into the pane's shell, so it does not go through ccam: that pane has no account, no sidebar name and no restore command from ccam. Open a pane and run `ccam <name>` in its shell instead. To hand a task to another account in a pane, use `ccam agent --pane` ([below](#agents-on-other-accounts-in-a-pane)).

## Agents on other accounts in a pane

From a Claude Code session in a herdr pane, `ccam agent --pane "<task>"` runs the task as an interactive Claude Code in a new pane beside yours, as one of your accounts, the session's own included. The sidebar names the pane `claude · <account> · agent`, you answer the agent's permission prompts in the pane, and herdr shows a notification when it waits for you. This needs herdr and ccam only, not the `ccam-herdr` plugin. ccam gives herdr no restore command for these panes: after a herdr restart, `ccam agent --pane --resume <id>` continues the conversation. [In herdr](/features/agent#in-herdr) describes how it works.

## What ccam does

`ccam hook herdr` runs at the start of a session and at the end of every turn:

1. It checks that it runs in a herdr pane (`HERDR_ENV=1`, `HERDR_PANE_ID` and `HERDR_BIN_PATH` set). Outside herdr it stops before it reads anything.
2. It stops for a session nobody sits at (`claude -p`, background sessions), for `ccam agent` workers (`ccam agent --pane` sets the sidebar name of its pane itself), for a subagent's turn, and for a session that was not started by ccam.
3. It reports the pane's name to herdr: `herdr pane report-metadata … --display-agent "claude · work"`.
4. If the conversation file exists and belongs to the account, it builds the restore command from the session's mode, its effort and the start flags of the Claude Code process, and reports it: `herdr pane report-agent-session … -- ccam run work --resume <id> …`.

It talks to herdr only through the `herdr` program, gives each call 2 seconds, ignores any failure, and never prints anything, so a missing or slow herdr never shows as a hook error. It only sets the name and the restore command. What herdr shows as the agent's state (working, idle, blocked) is still herdr's own, from the screen. When herdr sees Claude Code exit, it drops both. herdr takes the same report again without changing anything, so repeating it every turn is harmless and is how a refused report gets another try.

## Problems and fixes

### A hook error appears at every session start and turn end

The plugin is newer than your ccam, which does not know `ccam hook herdr` yet (`ccam hook --help` shows the hooks your ccam has). Run `ccam update`.

### The sidebar still shows `claude`

Check that `echo $HERDR_ENV` prints `1` in the pane, that you started the session with `ccam <name>` (a plain `claude` is not ccam's), and that the account loads the plugin: `ccam ext` lists it. In a pane where Claude Code exited before, the name appears when the first turn ends ([Limits](#limits)).

### After a restart the pane opened as the wrong account, or not at all

The conversation had no finished turn yet, or herdr is older than 0.9.2, or herdr's own Claude Code integration reopened a pane that ccam had not reported yet ([above](#the-herdr-integration-for-claude-code)). To continue by hand, run `ccam work --resume` in the pane's folder.

### The restored session is missing a flag

The command carries the flags that the Claude Code process was started with. A flag you set later, for example with `/add-dir`, is not one of them. A command that breaks herdr's rules (see [What a restore brings back](#what-a-restore-brings-back)) keeps only the mode and effort.

## Related

- [Switching accounts](/features/launch)
- [Subagents on other accounts: in herdr](/features/agent#in-herdr)
- [Picking an account for scripts](/features/pick)
- [Continuing at the limit](/features/next)
- [Install ccam](/docs/install)
