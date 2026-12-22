---
title: Skills and plugins
metaTitle: ccam skills and plugins for Claude Code
description: Install ccam's Claude Code plugins, and see what each skill and command does, when to use it, and what to say to Claude to start it.
updated: 2026-12-22
published: 2026-12-22
order: 7
translation: source
---

`ccam` is a command you type in a terminal. Its plugins bring it into Claude Code, so you can ask in plain words: "which account has room?", "use my other accounts for this", "why is this skill missing here?" Claude then runs the right `ccam` command for you.

There are three plugins. Most people need only the first one.

| Plugin | What it is for | What it adds |
| --- | --- | --- |
| `ccam` | Working with your accounts from inside Claude Code | the `ccam` skill, `/ccam:usage`, `/ccam:switch`, `/ccam:ext`, `/ccam:agent-driven-development` and a notification at a usage limit |
| `ccam-agents` | Watching the agents that work for your session | a pane beside the conversation, `/ccam-agents` |
| `ccam-herdr` | Using ccam in herdr or the Herdr app | account names in herdr's sidebar and on Herdr app terminals, conversations that come back after a restart |

A skill is a set of instructions that Claude reads when your request matches it, so you do not have to remember its name. What starts with `/` you type yourself. Claude may also start `/ccam:usage`, `/ccam:ext` and `/ccam:agent-driven-development` on its own when your request fits. `/ccam:switch` runs only when you type it.

## Which one do I need?

| You want to | Use |
| --- | --- |
| see which account has room | [`/ccam:usage`](#ccam-usage-see-every-account-s-usage), or ask Claude |
| go on with this conversation on another account | [`/ccam:switch`](#ccam-switch-continue-on-another-account) |
| have your other accounts do parts of a big task | [the `ccam` skill](#the-ccam-skill-ask-in-plain-words): "use my other accounts for this" |
| carry out a written plan, with a review after each task | [`/ccam:agent-driven-development`](#ccam-agent-driven-development-carry-out-a-plan) |
| find out why a skill or an MCP server is missing in one account | [`/ccam:ext`](#ccam-ext-find-out-what-is-missing) |
| see which agents are running, and as which account | [`ccam-agents`](#the-ccam-agents-plugin-watch-the-agents) |
| tell your accounts apart in herdr or the Herdr app | [`ccam-herdr`](#the-ccam-herdr-plugin-names-and-restores) |

## Install the plugins

You need ccam itself first ([Install ccam](/docs/install)), and `ccam` must be on the `PATH` that Claude Code sees. The commands below need Claude Code 2.1.292 or later; `claude update` gets the newest version.

### 1. Install

Start Claude Code with ccam, for example `ccam work`, and type this at its prompt:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Add the other two only if you want them:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

```text
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

You can also install from a shell. ccam passes everything after the account name to Claude Code:

```sh
ccam work plugin install ccam --marketplace jhyunwoo/ccam
```

A session that was already open may not load the plugin until you start it again.

### 2. Check which accounts have it

Accounts that share extensions and `settings.json` through a group, as the `default` group does, all load a plugin you installed once. `ccam ext` shows who has it:

```console
$ ccam ext
Plugins
             personal  work     side
  ccam@ccam  default   default  -
```

`default` means the account gets the plugin from that group, and `account` means the account has it in its own folder. `-` means it does not have the plugin: start that account (`ccam side`) and install it there too. `(off)` means it is installed but turned off; turn it on with `/plugin` in a session of that account.

### 3. Update or remove

To get a new version, type `/plugin`, open the plugin on the **Installed** tab and choose **Update now**, or run this in a shell:

```sh
ccam work plugin update ccam@ccam
```

The plugins come from the same repository as ccam, and a new skill may use a new ccam option, so run `ccam update` as well.

To remove a plugin, type this in a session. To turn it off for a while, use the **Installed** tab.

```text
/plugin uninstall ccam@ccam
```

Start the session again after an update. Accounts that share the plugin through a group share these changes too: what you update, turn off or remove in one of them changes for all of them.

## The ccam skill: ask in plain words

This is the skill you will use most, and you do not call it. Claude reads it when you talk about your accounts, a usage limit or parallel work. It teaches Claude which `ccam` command answers your question and which ones it must leave to you.

**Use it when**

- you are about to start something big and want to know which account has room for it;
- one task is so large that it would use up this account's 5-hour limit;
- you have several independent jobs, such as tests to fix in three packages;
- you want a second opinion on a change from an agent that has not seen your conversation;
- a skill or an MCP server works in one account but not in another.

**What to say**

```text
Which of my accounts has the most room right now?
```

```text
Use my other accounts for this: review internal/api, internal/db and internal/web
separately, then give me one list of problems.
```

```text
Have an agent on another account review my uncommitted changes. It should only read.
```

For the second and third request, Claude starts agents with [`ccam agent`](/features/agent). Each one runs as another of your accounts, in the same folder and with the same permission mode as your session, and its usage counts against that account. Claude waits for their answers and puts them together.

**Before you hand out work**

- **Let the agents make changes.** An agent cannot ask you for permission. In the default permission mode it can read, but it may not change files or run tests. If it should, switch your session to `acceptEdits` or `auto` first by pressing Shift+Tab. In `acceptEdits`, an agent runs only the commands that your `permissions.allow` rules permit.
- **Know which accounts can help.** ccam uses accounts of the same kind only: from a Team or Enterprise seat, other seats of the same organization; from a personal plan, your other personal plans. API key accounts are not used.
- **Check the terms.** Running work on another seat may violate Anthropic's terms. Read the [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) first.

To have Claude do this without being asked each time, write it in your `CLAUDE.md`:

```markdown
For big tasks, hand independent parts to my other accounts with `ccam agent`.
```

**Good to know**

- An agent does not see your conversation. Claude writes it a task that stands on its own, so the more clearly you say what you want, the better the result.
- Agents that change the same file at the same time overwrite each other. Ask for parts that do not overlap.
- In herdr and the Herdr app, each agent opens in a pane or terminal of its own. There you can answer its permission questions, and it may also run as the account you are using.
- Handing work over costs some time and usage of its own. For a small task, let Claude do it directly.
- The skill has Claude suggest commands that log in or move files, such as `ccam add`, `ccam login` or `ccam migrate`, instead of running them. It also tells Claude never to turn on [automatic switching](/features/auto-switch) for you.

## /ccam:usage: see every account's usage

Claude looks up the 5-hour and weekly usage of all your accounts and tells you in one or two sentences which one has the most room, which are close to a limit and when that limit resets.

**Use it when** you want to check quickly without leaving the conversation: before a long task, before you hand work to other accounts, or when answers start to mention a limit.

```text
/ccam:usage
```

**Good to know**

- For the full table, type `! ccam usage` at Claude Code's prompt or run `ccam usage` in a shell. This also works at the limit, when Claude can no longer write a summary.
- To keep the numbers in view all the time, put them in the [status line](/features/usage#usage-in-the-status-line).

## /ccam:switch: continue on another account

Hands this conversation to another account. You go on where you stopped, with the whole conversation.

**Use it when**

- this account has reached its limit, or is about to, and you do not want to wait for the reset;
- you started a conversation as the wrong account and want to go on with it as the right one. The original stays in the first account, unless the two accounts share their history.

```text
/ccam:switch
/ccam:switch side
```

Then type `/exit` and run this in the same folder:

```sh
ccam next --continue
```

If you named no account, ccam takes the next one in order, even if it is nearly full. To go to the one with the most room, run this instead:

```sh
ccam next --auto --continue
```

**Good to know**

- It works at the limit too, because it ends the turn before anything is sent to Claude.
- Only you can run it. Claude cannot switch accounts by itself with this command.
- ccam asks first when the account you name is outside this conversation's organization, for example a personal plan when you work on a Team seat.
- With `relay = true` in `config.toml`, ccam does the `/exit` and the second command for you on Linux and macOS ([Relay](/features/next#relay)).
- For a very long conversation, `ccam next --continue --brief` starts a new one from a summary, which costs the other account much less.

The plugin also tells you when a session stops at a limit, with a desktop notification in terminals that support one. See [Continuing at the limit](/features/next#inside-claude-code).

## /ccam:ext: find out what is missing

Claude checks which skills, commands, plugins, MCP servers and hooks each account loads and where each one comes from. It then tells you what is broken and which command fixes it.

**Use it when**

- a skill, command or MCP server works in one account but not in another;
- you have just installed something and want to know which accounts got it;
- an MCP server asks you to sign in again in one account.

```text
/ccam:ext
```

**Good to know**

- It only looks. For the full list, run `ccam ext` in a shell. To repair broken links, run `ccam doctor --fix`; to share a server that one account added on its own, run `ccam mcp import <account> <server>`.
- [Extensions per account](/features/ext) explains every column and every problem it can report.

## /ccam:agent-driven-development: carry out a plan

Carries out a written implementation plan task by task, using your other accounts. For each task, one agent writes the code, tests and commits it, and another agent reviews it. Important problems are fixed and reviewed again before the next task starts, in up to five rounds. Small ones, and any still open after that, are noted for the end, when one more agent reviews the whole branch.

**Use it when**

- you have a plan with several tasks that do not depend closely on each other;
- the work is too long for one account's limit;
- you want every step reviewed by an agent that did not write it.

**Use something else when** there is no plan yet (ask Claude to write one first), the change is small, or the tasks are so tangled that they must be done in one go. A review after each task costs more usage than doing everything in one conversation.

**How to use it**

1. Have a plan in a file, in a git repository with at least one commit. Each task needs a heading such as `## Task 1: Add the parser`, with the English word `Task`. You can ask Claude for it: `Write an implementation plan to docs/plan.md, with a heading "## Task N: …" for each task.`
2. Read the plan and correct it. After this, Claude works through it without asking at each step.
3. Set the permission mode to `acceptEdits`, `auto` or `bypassPermissions` by pressing Shift+Tab. Agents get the same mode as your session, and in the default mode they may not change files. In `acceptEdits`, the accounts also need `permissions.allow` rules for your test and commit commands.
4. Start it:

```text
/ccam:agent-driven-development docs/plan.md
```

**Good to know**

- It works in a separate git worktree or on a branch, not on `main`, unless you agree to that.
- It stops and asks before anything that cannot be undone, that concerns security or that reaches beyond its branch, such as a merge or a push to a shared branch, and when the plan is too unclear to follow. Everything else it decides itself. At the end it lists those decisions and asks what to do with the branch.
- Progress is kept in `.ccam/add/` in your repository, which git ignores. To go on after a break, type the same command again in the same folder.
- The same accounts can help as with [the `ccam` skill](#the-ccam-skill-ask-in-plain-words), and the same terms apply.
- When no other account has room, the session's own subagent does that one step instead.
- It is adapted from a skill of the superpowers plugin (subagent-driven development). You do not need that plugin.

## The ccam-agents plugin: watch the agents

Opens a pane beside the conversation that shows the agents working for this session as a tree: agents on your other accounts, with the account each runs as, and Claude Code's own subagents. Each has its state, how long it has run and its task. The status line shows how many are running.

**Use it when** you hand work to several agents at once, or carry out a plan, and want to see what is going on without asking Claude.

```text
/ccam-agents
```

**Good to know**

- The pane opens by itself at the first agent when the terminal is at least 144 columns wide. The command opens it at any width.
- It needs a Claude Code version that supports mods. Without it, `ccam agent --list` prints the agents that ran on your other accounts.
- [Agents pane](/docs/install#agents-pane) explains the symbols.

## The ccam-herdr plugin: names and restores

For people who run several sessions side by side in herdr or the Herdr app. herdr's sidebar shows which account each session runs as. The Herdr app keeps the account as a label on the terminal, which `hc get $HC_TERMINAL_ID` prints; its sidebar does not show it. After a restart, a session that has finished at least one turn comes back as the same account, in the same conversation (not in the Herdr app on Windows).

**Use it when** you keep several accounts open at once in herdr or the Herdr app. Outside those two programs it does nothing.

There is no command to type: it works from the next session you start with `ccam <name>`. [Using herdr and the Herdr app with ccam](/guides/herdr) has the versions it needs and a check that it works.

## Putting it together

**Before a big task.** Type `/ccam:usage`. If this account is nearly full, start the work on another one (`ccam side`), or ask Claude to share the work out over your other accounts.

**A limit in the middle of your work.** Type `/ccam:switch`, then `/exit`, then run `ccam next --auto --continue`. To have ccam do all of this for you, read about [automatic switching](/features/auto-switch) first, including what Anthropic's terms say.

**A feature that takes all day.** Ask Claude for a plan, read it, then run `/ccam:agent-driven-development`. With `ccam-agents` installed, you can follow the progress in the pane.

**A new MCP server that only one account has.** Type `/ccam:ext`, then run the command Claude suggests.

## If a skill does not react

1. Type `/` and look for `ccam:` in the list. If nothing is there, the plugin is not loaded: run `ccam ext` in a shell and look at the `Plugins` part.
2. Start the session again. A plugin installed or updated while it was open may not be loaded yet.
3. Type `! ccam version` at Claude Code's prompt. If the command is not found, add ccam's folder to your `PATH` ([Install ccam](/docs/install)) and start Claude Code again.
4. If Claude does the work itself although you wanted your other accounts to do it, say so by name: "use `ccam agent`". You can also type `/ccam:ccam` to have Claude read the skill.
5. Run `ccam doctor`. It finds broken links, logins and plugin paths.
