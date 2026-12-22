---
title: Subagents on other accounts
description: ccam agent runs part of a Claude Code task as another of your accounts and returns Claude's reply, so one long task uses the usage of several accounts.
updated: 2026-12-22
order: 6
translation: source
---

Claude Code's own subagents run as the account of the session that starts them, so they spend that account's usage. `ccam agent "<task>"` runs a task with `claude -p` in the same folder as another of your accounts and prints Claude's last reply. Called from a Claude Code session, it works like a subagent that spends another account's usage, so one long task can go on after the session's own account would have run out. Inside [herdr or the Herdr app](/guides/herdr) it can run in a pane or terminal of its own instead, where you watch it and answer its permission prompts ([In herdr](#in-herdr)).

## Usage

Claude Code runs it through its Bash tool. With the [ccam plugin](/docs/install#claude-code-plugin) installed, ask for it in plain words, for example "use my other accounts for the parts of this task", or put that in your CLAUDE.md. The plugin's skill tells Claude Code to start each agent in the background, to write a task that stands alone, and to give agents that edit files their own part or git worktree.

### Giving an agent a task

```sh
ccam agent "find why TestParse fails and fix it; reply with what you changed"
ccam agent --json < task.md
```

`ccam agent "<task>"` runs the task with `claude -p` in this folder as another account and waits until it finishes. The words after the options are joined into one task; when there are none, ccam reads the task from standard input, as in the second line. Claude's last reply goes to standard output, and the lines that start with `ccam:` go to standard error and name the account and the session:

```console
$ ccam agent "summarize what internal/usage does"
ccam: agent runs as work (12% of its 5 hours used); session 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
internal/usage looks up the 5-hour and weekly usage of every account …
ccam: agent finished as work; follow up with: ccam agent --resume 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

`--json` prints `{account, session_id, result, is_error, accounts}` instead, where `accounts` lists every account the task ran as.

Exit codes: claude's own (`0` when the agent finished), `75` (`EX_TEMPFAIL`) when no account other than the caller has room (with `--pane`, when no account at all has), `1` for other errors such as an agent trying to start another.

**Team and Enterprise seats.** `ccam agent` chooses the account by itself. Within one Claude Team or Enterprise organization it runs the task on another seat, which may violate Anthropic's terms. Read the [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) and check with your organization and Anthropic before you rely on it.

### Choosing the model

```sh
ccam agent --model opus -- "-v breaks the parser: find out why"
```

`--model` sets the model the agent runs with, and that model's weekly window then counts in the choice of account too. Without it, the agent uses the account's default model. Put the task after `--` when it starts with `-`, so ccam does not read it as an option.

### Following up

```sh
ccam agent --resume 7f3c9a2e-… "now add a test for it"
```

`--resume <id>` continues an earlier agent's conversation with a follow-up task. The id is the session named on the agent's first and last `ccam:` lines. ccam runs the follow-up in the folder the agent ran in, as the account that ran it when that one still has room, otherwise as another ([How it works](#how-it-works), step 5).

### Changing which account runs it

```sh
ccam agent --strategy expiring "…"
ccam agent --wait=1h "…"
```

`ccam agent` picks the account the way [`ccam pick`](/features/pick) does and takes the same options:

- `--max-usage <1-100>`: accounts below this usage come first. Without it, `auto_max_usage` applies, otherwise 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: the [choice rule](/docs/account-selection#choosing-by-usage). Without it, `auto_strategy` applies, otherwise `headroom`.
- `--cross-org`: also run as accounts of other organizations. Without it, `cross_org` decides, and it is off unless you set it.
- `--wait[=<duration>]`: when no account has room, wait for the first one to reset instead of exiting with code 75, at most 5 hours or as long as you give after `=`, as in the second line.

### Previewing the choice

```sh
ccam --dry-run agent "…"
```

`--dry-run` prints the account ccam would choose and the command it would run, without running it.

### Running a whole plan on other accounts

The ccam plugin's skill `/ccam:agent-driven-development` runs an implementation plan the way superpowers' subagent-driven development does, with an implementer for each task, a review after each task and a broad review at the end, but starts every one of them with `ccam agent`, so the plan's usage is spread over your other accounts instead of the session's own. To fix what a review finds, it follows the same agent up with `--resume`, so the agent keeps its conversation. When no account has room (exit code 75), it does that one job with the session's own subagent instead. Install the plugin as described in [Claude Code plugin](/docs/install#claude-code-plugin), or [update it](/docs/skills#3-update-or-remove) if you already have it.

### Watching agents

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

`ccam agent --list` shows the agents of the last 24 hours, and any that is still running however long ago it started, newest first: the account, the state, when it started and its task, which is the first line of the task you gave, cut to 80 characters.

```console
$ ccam agent --list
Account  State               Started  Task
work     running pane w1:p4  3m ago   Task 4: add the --list flag to ccam agent
work     running             8m ago   Review task 3: spec compliance and code quality
side     moved               12m ago  Review task 3: spec compliance and code quality → work
side     done                42m ago  Task 3: record the title and the caller session
work     failed              1h ago   Task 2: print the agent state in a table
```

The states are:

- `starting`: an agent started with `--pane` is opening its Claude Code in the pane and has not taken up the task yet.
- `running`: the agent is working. An agent in a herdr pane or a Herdr app terminal shows `pane <id>` after the state, as the first row above.
- `waiting`: its account reached the usage limit and no other has room, so it waits for one to reset (`--wait`).
- `done`: it finished.
- `failed`: it ended with an error, or no account was left to go on as.
- `moved`: its account reached the usage limit and the conversation went on as another account. The task column ends in `→ <account>`, and the run that goes on is a row of its own, as the second `work` row above.
- `stopped`: the run was interrupted, or its `ccam agent` was killed.

`--session <id>` limits the list to the agents that Claude Code session started, however long ago, and can be given more than once; `$CLAUDE_CODE_SESSION_ID` is the id of the session that runs the command. It prints `No agents for this session.` when there are none, and without `--session`, `No agents in the last 24 hours.` `--json` prints a list of objects (`[]` when there are none) with the keys `session_id`, `account`, `caller`, `caller_session`, `title`, `cwd`, `state`, `moved_to`, `follows`, `pane`, `started_at` and `ended_at` (empty while the agent runs or waits, or when it was killed). `follows` is the session id of the run this one continues: the run it went on from at a usage limit, or the one `--resume` named; it is empty for a first run. `pane` is the herdr pane, or the Herdr app terminal, of an agent started with `--pane`, and empty for any other:

```json
[
  {
    "session_id": "7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f",
    "account": "work",
    "caller": "main",
    "caller_session": "c0ffee00-1111-4222-8333-444455556666",
    "title": "Task 4: add the --list flag to ccam agent",
    "cwd": "/home/me/project",
    "state": "running",
    "moved_to": "",
    "follows": "",
    "pane": "",
    "started_at": "2026-12-05T00:27:10Z",
    "ended_at": ""
  }
]
```

Inside Claude Code, the `ccam-agents` plugin shows this list for this session in a pane beside the conversation, as a tree with Claude Code's own subagents and with each run that continues another under it, and the number of running agents in the status line; see [Agents pane](/docs/install#agents-pane).

## In herdr

[herdr](https://github.com/ogulcancelik/herdr) is a terminal multiplexer for coding agents, and the Herdr app is a desktop app for running them ([Using herdr and the Herdr app with ccam](/guides/herdr)). From a Claude Code session in a herdr pane or a Herdr app terminal, `--pane` runs the agent as an interactive Claude Code in a new pane beside yours (in the Herdr app, a helper terminal under your session), so you can watch it work and answer its permission prompts:

```sh
ccam agent --pane "review the parser change; reply with what is wrong"
ccam agent --pane --json < task.md
```

The pane opens without taking focus, and herdr's sidebar names it `claude · <account> · agent`; the [ccam-herdr plugin](/guides/herdr) is not needed for that. More agents from the same session stack below the newest open agent pane, so your own pane narrows once. In the Herdr app, the sidebar shows the agent as a helper row named after its account, and you click the row to watch it. The stderr lines name the pane:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as side in herdr pane w1:p4; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in pane w1:p4 is waiting for you
The change drops the last token of every line …
ccam: agent finished as side; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

The second line appears when the agent stops for a permission prompt, and the third is the agent's last answer. In the Herdr app, the first two lines name the terminal instead of the pane.

- **The account.** ccam picks it as [`ccam pick`](/features/pick) does, with the same options as above, and the account of the session that called it is a candidate too. When it is the one, stderr says `(this session's account)`. Other folders logged in to the same Claude account still stay out, and so do other organizations unless you give `--cross-org`. Without `--pane`, `ccam agent` still never runs as the account that called it. The agent gets the calling session's permission mode and effort and nothing more, as [below](#how-it-works).
- **Permission prompts.** You answer them in the pane. When the agent stops for one, herdr shows the notification `ccam: agent on <account> needs you`, and ccam prints `ccam: the agent in pane <pane> is waiting for you`. The Herdr app marks the terminal's tab as needing you instead of showing a notification. The Claude Code that called the agent does not answer for you.
- **Questions about the task.** The agent runs without the AskUserQuestion tool, so it writes such a question in its answer, which goes back to the calling session as the result. That session answers with `--resume`.
- **When it ends.** ccam waits for the agent's turn to end, then ends the agent's Claude Code; pressing Esc in the pane to interrupt the agent is not an end, so ccam goes on waiting for its next answer. The pane stays open and shows a line from ccam about how the agent ended, then the agent's last answer. The output is the same as without `--pane`, and `--json` adds the pane: `{account, session_id, result, is_error, accounts, pane}`. In the Herdr app, ccam removes the terminal once the agent has answered, or has moved on at a usage limit, and leaves it after a failed or stopped run, so you can read why in the terminal.
- **Following up.** `ccam agent --pane --resume <id> "<follow-up>"` opens the conversation again in the same pane when that pane is still open and its shell is at its prompt. When you closed the pane, or started another program in it, ccam opens a new pane instead. ccam does not close a herdr pane when the agent ends. Close one with `herdr pane close <pane>` when you are done with it; ccam only handles panes it opened. The Herdr app always opens a new terminal for a follow-up.
- **At a usage limit,** the conversation goes on as another account, as it does without `--pane`: in the same pane once its shell is back at its prompt, otherwise in a new pane (always a new terminal in the Herdr app). After `--wait` has waited for an account to reset, it always goes on in a new pane, since you may have used the old one meanwhile.
- **When the pane cannot start ccam (herdr).** ccam starts the agent by typing a short `ccam` command into the pane's shell, so `ccam` must be on that shell's `PATH`. When the pane does not start it, ccam closes the pane it opened for this run (a pane that `--resume` reused stays open), says why on stderr and runs the task in the background instead. When ccam started in the pane but herdr does not recognize the agent's Claude Code, ccam stops it, closes the pane and exits with `1`. When ccam in the pane failed before Claude Code ran, for example because `claude` was not found, the pane stays open with that error, and ccam exits with `1`. The Herdr app starts ccam by its full path, without a shell, so ccam need not be on any PATH there. Its failures end the same ways: the terminal that did not start ccam is removed and the task runs in the background, and a terminal where ccam or Claude Code failed stays for you to read.
- **Outside herdr and on Windows.** `--pane` outside a herdr pane and a Herdr app terminal exits with `2`. On Windows it runs the agent in the background and says so on stderr, since a Claude Code there can only be ended by killing it.

With the [ccam plugin](/docs/install#claude-code-plugin) installed, its skill and `/ccam:agent-driven-development` add `--pane` to the agents they start whenever Claude Code runs inside herdr or the Herdr app, and close the herdr panes they opened once they are done with them (ccam removes a Herdr app terminal itself). If you already have the plugin, [update it](/docs/skills#3-update-or-remove).

## How it works

1. **The caller is left out.** The account `ccam agent` is called from (the one of the session ccam started, else the one whose folder `CLAUDE_CONFIG_DIR` names, else the one this folder starts) never runs the agent, except with [`--pane`](#in-herdr), nor does another folder logged in to the same Claude account, which shares its limits. The agent stays in the caller's [organization](/docs/account-selection#staying-in-one-organization) unless `--cross-org` says otherwise.
2. **It picks like `ccam pick`.** Usage is looked up the way [`ccam pick`](/features/pick) does, and agents started within 2 minutes of each other get different accounts while enough have room.
3. **It runs with the session's permissions, never more.** Nobody is there to allow a tool in `claude -p`, so the agent gets the permission mode and effort of the session that called it. Run from a terminal, Claude Code's default mode and your settings' permission rules apply. `ccam agent` has no option that grants more.
4. **At a usage limit, the conversation moves on.** When the agent's account reaches its limit, ccam records the limit as the [plugin hook](/features/usage#the-limit-record) would and continues the same conversation as the account with the most room: Claude Code copies it there (`--resume <file> --fork-session`), with the first message "Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete." Each account is tried once.
5. **Every agent conversation is recorded** in `~/.local/state/ccam/agent/<session id>.json` (30 days): the account, the folder, the task's title, the account and Claude Code session that called it, its state, the session it continues (`follows`, when it goes on from another run), the herdr pane or Herdr app terminal it runs in (`--pane`), and when it started and ended. While the agent runs, its `ccam agent` holds a lock file, `<session id>.lock`, next to the record; that is how `--list` tells a running agent from one that was killed, and it does not read the agent's output. `--resume <id>` continues the conversation in its folder, as the account that ran it when that one still has room, otherwise as another. [`ccam next --continue`](/features/next) leaves agent conversations out, so it keeps continuing yours.

## Safety and edge cases

- An agent cannot start agents of its own: ccam marks it with `CCAM_AGENT=1`, and `ccam agent` refuses to run there.
- Stopping `ccam agent` (Ctrl+C, a signal, or Claude Code interrupting the command) stops the agent too. With `--pane`, that ends the agent's Claude Code and leaves its pane or terminal open.
- The agent does not see the conversation that called it, only its task.
- Agents that edit the same files at once overwrite each other's work. Give each its own part of the task, or its own git worktree.
- When the calling session moves to another account ([`auto_switch`](/features/auto-switch)), the agents it started stop with it. Their conversations remain: `--resume <id>` continues them.
- `agent` is a command name, so no new account can be called `agent`; an existing one still starts with `ccam run agent`.

## Related

- [How ccam picks an account](/docs/account-selection)
- [Picking an account for scripts](/features/pick)
- [Continuing at the limit](/features/next)
- [Background sessions of every account](/features/agents)
