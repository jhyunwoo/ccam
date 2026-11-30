---
title: Background sessions of every account
description: ccam agents lists the Claude Code background agents and open sessions of all your accounts in one table, and ccam attach opens one by its ID.
updated: 2026-11-29
order: 14
translation: source
---

Claude Code keeps background sessions (`claude --bg`, agent view) per account: `claude agents` only shows the sessions of the account it runs as. `ccam agents` asks every account at once and lists them together, and `ccam attach <id|name>` opens a background session as whichever account started it.

## Usage

### Starting a background session

```sh
ccam work --bg "fix the flaky test"
```

`--bg` is Claude Code's own option. ccam passes it on like any argument after the account name, so the session runs in the background as `work`.

### Listing every account's sessions

```sh
ccam agents
ccam agents --all
ccam agents --json
```

`ccam agents` asks every account at once and lists their sessions in one table, newest first:

```console
$ ccam agents
Account   ID        Name   State           Folder      Started
work      -         -      open (busy)     ~/code/web  just now
personal  49ec0028  probe  blocked, idle   ~/code/app  12m ago
Open a background session with `ccam attach <id>`.
```

`State` is the background session's state (`working`, `blocked`, `done`, `failed`, `stopped`) and what its process is doing (`busy`, `waiting`, `idle`); an open interactive session shows `open`.

`--all` also lists the background sessions that are done, failed or stopped. `--json` prints the sessions as JSON for scripts, each with the `account` it belongs to.

### Opening a session

```sh
ccam attach 49ec0028
ccam attach 49ec
ccam attach probe
```

`ccam attach <id|name>` opens a background session as the account that started it. A unique prefix of the ID is enough, as in the second line, and a word that is not an ID prefix is matched against the session names, ignoring case, as in the third.

Everything after the ID goes to `claude attach` unchanged, flags included: `ccam attach 49ec --dry-run` hands `--dry-run` to Claude Code. To print the command instead, put `--dry-run` before the ID (`ccam --dry-run attach 49ec` or `ccam attach --dry-run 49ec`).

## How it works

1. For every account, ccam runs `claude agents --json` (with `--all` when given) with the account's `CLAUDE_CONFIG_DIR`, in parallel, each with a 15-second timeout. This reads the account's own session list and does not start Claude Code's background service.
2. Each entry gets the account's name, and the list is sorted by start time, newest first. An account that does not answer is named on standard error and left out, and ccam then exits with code 1, so a script does not mistake a failure for an empty list.
3. `ccam attach` looks for `jobs/<id>` in each account's folder, where Claude Code keeps a background session, and runs `claude attach <id>` as that account, the same way `ccam <name>` starts Claude Code. A word that is not an ID prefix is matched against session names, case-insensitively; a word that looks like an ID is never taken for a name.

## Safety and edge cases

- Background session IDs belong to one account: `claude attach` run as another account cannot find them, which is what `ccam attach` sorts out.
- If sessions in two accounts share an ID prefix or a name word, `ccam attach` lists them and asks for a longer ID or name.
- ccam passes its shared MCP servers to Claude Code with `--mcp-config=<file>` in one argument, which `claude agents` and `claude attach` accept; background sessions keep using that file when they restart.
- An API key account's background service takes its key from the shell that started it. Start the first background session of such an account through ccam (`ccam gw --bg …`), so the service has the key.

## Related

- [Switching accounts](/features/launch)
- [Picking an account for scripts](/features/pick)
- [The dashboard](/features/dashboard)
