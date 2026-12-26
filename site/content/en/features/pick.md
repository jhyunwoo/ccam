---
title: Picking an account for scripts
description: ccam pick prints the account with the most room for a script, gives workers started together different accounts, and exits 75 when none has room.
updated: 2026-12-26
order: 13
translation: source
---

`ccam pick` prints the name of the logged-in account with the most room, so a script can start Claude Code with it. Workers started at the same time each get a different account as long as enough accounts have room, so a batch of `claude -p` jobs spreads over your accounts instead of draining one.

## Usage

### Starting a job on the picked account

```sh
ccam "$(ccam pick)" -p "fix the failing tests"
```

`ccam pick` prints only the account's name, so `ccam "$(ccam pick)"` starts Claude Code as that account. Exit codes: `0` with a name on standard output, `75` (`EX_TEMPFAIL`) when no account has room or none is logged in, `1` for other errors such as a bad flag. Check for `75` in a script, or let the job wait with `--wait` (below).

**Team and Enterprise seats.** Automatic account selection (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, the dashboard's `n` and, once you turn it on, [`auto_switch`](/features/auto-switch)) also switches between seats of the same Claude Team or Enterprise organization, which may violate Anthropic's terms. Read the [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) and check with your organization and Anthropic before you rely on it.

### Spreading parallel jobs

```sh
for task in parse lint docs; do
  ccam "$(ccam pick)" -p "do the $task task" > "$task.json" &
done; wait
```

Each `ccam pick` remembers its choice for 2 minutes, and the next pick leaves that account out while others have room. The three jobs above therefore start on three different accounts when three have room ([How it works](#how-it-works)).

### Seeing why an account was chosen

```sh
ccam pick --json
```

`--json` prints the account, its 5-hour and weekly usage, where the numbers come from and why it was chosen:

```console
$ ccam pick --json
{
  "name": "work",
  "slot": 2,
  "email": "dev@company.com",
  "five_hour": { "percent": 12, "resets_at": "2026-10-20T15:10:00Z", "known": true },
  "weekly": { "percent": 41, "resets_at": "2026-10-24T09:00:00Z", "known": true },
  "source": "live",
  "reason": "12% of its 5 hours used, the least"
}
```

### Changing how it chooses

```sh
ccam pick --model opus
ccam pick --max-usage 80 --strategy expiring
ccam pick --strategy balance
ccam pick --cross-org
```

- `--model <model>`: also count that model's weekly window, such as `opus`, so an account that has used up its Opus allowance is not picked for an Opus job.
- `--max-usage <1-100>`: accounts below this usage come first. Without it, `auto_max_usage` applies, otherwise 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom` takes the least weekly usage among the accounts within 3 points of the lowest 5-hour usage, `expiring` the soonest 5-hour reset, `expiring-weekly` the soonest weekly reset and `balance` the most weekly quota left per day, with fewer running sessions first. Without it, `auto_strategy` applies, otherwise `headroom`.
- `--cross-org`: also choose accounts of other organizations. Without it, `cross_org` decides, and it is off unless you set it.

`ccam --dry-run pick` chooses the same way but does not record the pick, so the next pick may choose the same account.

### When no account has room

```sh
ccam pick --wait=2h
ccam --fallback "$(ccam pick)" -p "…"
```

`--wait` waits for the first account to reset instead of exiting with code 75, at most 5 hours or as long as you give. The value goes after `=`: `--wait 30m` is refused with the hint `--wait takes its value after '=': --wait=30m`.

If the account reaches its limit during the job, `--fallback` before the account name runs the job again as another account ([Run again at the limit](/features/next#run-again-at-the-limit)).

## How it works

1. ccam lists the logged-in accounts (API key accounts and Console logins have no limits and are left out) in the organization of the account this folder would start (see [organizations](/docs/account-selection#staying-in-one-organization)); a folder logged in to the same Claude account as that one is left out too.
2. It takes a lock (`~/.local/state/ccam/picks.lock`), so picks running at the same time happen one after another.
3. It looks up every account's usage at once, the same way `ccam usage` does, with the 60-second cache. A window Claude Code reported full counts as 100% until its reset ([the limit record](/features/usage#the-limit-record)), so an account that has just hit its limit is excluded even if its saved numbers still show room.
4. Accounts picked within the last 2 minutes, by `ccam pick`, by `ccam agent` or by [`auto_switch`](/features/auto-switch) moving a session there (`~/.local/state/ccam/picks/<name>`; a pick with a future timestamp does not count), are left out first, and the [choice rules](/docs/account-selection#choosing-by-usage) of `ccam next --auto` pick among the rest: below `auto_max_usage` first, by the strategy, never an account at 100%. If this skips the account the rules would otherwise choose, the `reason` of `--json` says so: `30% of its 5 hours used; work was picked a moment ago`.
5. If every account with room was picked recently, further workers go where the most room is left for each: ccam divides the room an account has (up to `auto_max_usage`) by the workers sent there in the last 2 minutes, the new one included. With 80, 80 and 40 points of room, ten workers go 4, 4 and 2.
6. The pick is recorded and the lock released, then the name is printed.

The 2-minute window matters because a new job's usage takes a while to show in the numbers: without it, five workers started together would all see the same account as the one with the most room.

## Safety and edge cases

- `ccam pick` only reads usage and writes the pick time; it never renews or reads tokens beyond what `ccam usage` does.
- A pick does not reserve the account. Two scripts may still start on the same account after 2 minutes; use `--fallback` to recover when that account hits its limit.
- Waiting with `--wait` holds no lock, so other picks go on meanwhile.
- `ccam pick` does not simply return the folder's account set with [`ccam folder`](/features/folder): it chooses by usage, and uses the folder's account only to know which organization to stay in.

## Related

- [How ccam picks an account](/docs/account-selection)
- [Run again at the limit](/features/next#run-again-at-the-limit)
- [Subagents on other accounts](/features/agent)
- [Usage of every account](/features/usage)
- [API key accounts](/features/api)
