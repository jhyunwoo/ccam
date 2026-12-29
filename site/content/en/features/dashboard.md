---
title: The dashboard
description: ccam on a terminal opens a full-screen dashboard of accounts, groups, folder rules, extensions and checks; every change shows its plan first.
updated: 2026-12-30
order: 10
translation: source
---

`ccam` without arguments opens a full-screen dashboard when standard input and output are a terminal; otherwise it prints `ccam list`. The dashboard shows every account with its usage and groups, and does what the commands do: launch, add, log in, change groups, set folder rules, list background sessions, check and repair. Launching, or attaching to a background session, closes it; adding an account or logging in hands the terminal over for a moment, then returns to the dashboard.

```console
 ccam v0.14.0 · 3 accounts · 2 groups               ✔ default · ▸ this folder · • running

 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Your Claude accounts and their usage limits; enter launches the selected one.

 All accounts (2 of 3)  5-hour ████░░░░  48%   Weekly ██████░░  70%   Fable ████░░░░  49%
    # Account       5-hour        Weekly        Fable         Last  Groups
   1. personal ✔  ↻  72% 1h 40m    41% 3d 6h     88% 3d 6h    -     default
 ❯ 2. work      ▸•   25% 4h 12m   100% 22m       10% 5d 2h    -     default team
   3. side          ✘ not logged in                           -     no group

 enter to launch · n for most room · r to refresh · a to add · ? for shortcuts
```

The line under the tab names says in one sentence what the current tab is for. On a wider terminal the Accounts tab also shows each account's email. On a terminal about 92 columns or wider, the end of the tab line shows on every tab whether [`auto_switch`](/features/auto-switch) is on (Linux and macOS; Windows ignores it); the [Settings tab](#the-settings-tab) turns it on or off. When it is on, the Health tab lists what it still needs: Claude Code 2.1.214 or later, and the ccam plugin turned on in every account that signs in with a Claude subscription. While [priorities](/docs/account-selection#priority) are on, the tab line also says `priority on` where there is room, and the Accounts tab adds a `Prio` column (`-` for none). When accounts are chosen by a [strategy](/docs/account-selection#choosing-by-usage) other than the default, the tab line names it where there is room: `by weekly reset`, `by 5-hour reset` or `by balance`. A narrow terminal drops `priority on` first, then the strategy.

Each time it opens, the dashboard asks GitHub in the background whether a newer ccam release exists; the first frame never waits for it, and when you are offline, nothing is shown. When there is one, a line under the title recommends it:

```console
 ● ccam 0.10.2 is available (you have 0.10.1) · press U to update
```

`U` asks first, then updates the way [`ccam update`](/features/update) does: the release is checked against its SHA-256 checksums and replaces ccam in one step. The dashboard you are in is still the old version, so quit and start `ccam` again. When the update cannot be done here, for example for a copy of ccam installed from the `.deb` package, the dashboard shows the same advice as `ccam update` and keeps the offer.

The first frame draws from `config.toml` alone, in well under 100 ms; usage fills in as each account answers. Each limit has its own column: the 5-hour window, the weekly window for all models, and Fable's own weekly window; `-` means the account has no such window. A column shows the percentage used and how long until the window resets (`1h 40m`, `3d 6h`), counting down while the dashboard stays open; a terminal about 94 columns or wider also draws a bar in front of the percentage. A percentage turns yellow at 80% and red at 100%. `↻` marks an account that holds an unused limit reset, which Claude Code's `/limit-reset` can use. ccam knows this only from what Claude Code saved in the account's folder the last time it ran there within three days, so an account without the mark may still hold one, and the dashboard cannot tell how many. If a lookup fails, cached values are shown dimmed. A window Claude Code reported full shows 100% until its reset.

An account whose access token has expired, as it does after a few hours without use, shows its cached values dimmed at first; ccam renews the token meanwhile, as [`ccam usage --refresh`](/features/usage#expired-logins) does, and then shows the current ones. When the token could not be renewed, the values stay dimmed, or a faint `⚠ token expired` shows if there are none. Outside the macOS Keychain, for example, ccam does not renew the login of a running account. When another account's folder holds the same login, ccam renews it only when you press `r`, since the renewal logs the other account out. `⚠ login expired` means the account needs `ccam login`.

With two or more accounts, the line above the table shows how much of all accounts' limits is used: for each window, the mean percentage of the accounts that report it, an account at its limit counting as 100%. `All accounts (2 of 3)` means one account has no data (still loading, logged out, or an API key); Fable counts only the accounts that have a Fable window. On a terminal narrower than about 75 columns this line shows its percentages without bars, and below about 62 columns it starts with `All (2 of 3)`. When the accounts do not all fit on the screen, this line and the column heads stay above them, and `↑ 2 more` and `↓ 1 more` count the accounts out of view.

## Tabs

| Tab | What it shows | Keys |
| --- | --- | --- |
| Accounts | number, name, email, 5-hour, weekly and Fable usage with the time to each reset, last use, groups; `✔` the default, `▸` this folder's account, `•` running (also Claude Code started without ccam: plain `claude`, an IDE, background sessions and their daemon), `↻` holds an unused limit reset | below |
| Agents | what [`ccam agents`](/features/agents) lists: the background sessions and open sessions of every account, with their state, folder and start time (below) | `enter` attach (as `ccam attach`), `x` stop, `r` reload |
| Tokens | the tokens sent and received per hour or per day, of every account or of one, as a chart and a table (below) | `d` hours or days, `a` the next account, `↑`/`↓` move, `r` count again |
| Groups | each group, what it shares and its accounts, and the accounts in no group | `enter` edit, `n` new, `e` rename, `x` remove |
| Folders | the [`ccam folder`](/features/folder) rules and the one that applies here, even when you reached the folder through a symbolic link (new rules are stored with links resolved) | `n` use an account here, `enter` change, `x` remove |
| Extensions | what [`ccam ext`](/features/ext) shows, each extension once with the groups it comes from, `off:` the accounts where a plugin is not turned on, the account's own servers that apply to this folder only, `This folder's project`, and problems that belong to no account | `r` reload |
| Sign-ins | the MCP servers each account still has to sign in to, with a sign-in link and its state (below) | `enter` open the link, `o` open every waiting link, `p` paste the redirect URL, `x` skip, `r` check again |
| Health | what [`ccam doctor`](/features/doctor) reports, as a box per account (below) | `f` repair the selected box, `F` repair all (`doctor --fix`), `↑`/`↓` move between boxes |
| Settings | whether [priorities](/docs/account-selection#priority) are on, how accounts are [chosen by usage](/docs/account-selection#choosing-by-usage) and whether [`auto_switch`](/features/auto-switch) is on (below) | `↑`/`↓` move, `enter` turn on or off, or choose |

`←`/`→` or `Tab` switch tabs, `?` lists the keys of the current tab, `r` refreshes usage, bypassing the short cache and renewing expired access tokens, and loads the Agents, Tokens, Extensions, Sign-ins and Health tabs again, and `q` or `Esc` quits. Quitting, or starting an account, waits for a renewal already sent: the server may have replaced the refresh token, and only its answer holds the login.

## Keys on the Accounts tab

| Key | What it does |
| --- | --- |
| `Enter` | Start Claude Code as the selected account |
| `1`–`9` | Move to the account with that number; type `1` `2` quickly for 12. Only `Enter` launches |
| `↑`/`↓`, `k`/`j` | Move |
| `n` | Start the account [`ccam next --auto`](/features/next) would choose ([how](/docs/account-selection#choosing-by-usage)) |
| `o` | Start with options: `--continue`, `--resume`, other arguments, or a dry run |
| `u` | Usage details: 5-hour, weekly and model windows with their resets, whether the account holds an unused limit reset, and where the numbers come from |
| `a` | Add an account (the wizard below) |
| `l` | Log in again |
| `s` | Choose the account's groups |
| `d` | Make it the default account |
| `f` | Use it in the current folder |
| `e` | Rename it |
| `c` | Set or remove its shortcut command |
| `p` | Set its [priority](/docs/account-selection#priority): 1 or more, a lower number used first; empty for none. Priorities only count while they are turned on in the [Settings tab](#the-settings-tab) |
| `x` | Remove it (asks first, with No selected) |

## The Health tab

The Health tab runs the checks of [`ccam doctor`](/features/doctor) when you open it and draws the same view: a first line with a mark per account, then a box per account. Each row in a box is one area that was checked, `Folder`, `Login` and `Share links` first, marked `✔` OK, `ℹ` information, `⚠` a warning or `✘` an error, so you see at once which account has a problem and where. Findings that belong to no account go in a `General` box.

```console
 ✘ personal   ⚠ work

 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

 4 problems; f repairs the selected box, F all of them (ccam doctor --fix).
```

`↑`/`↓` move from box to box, and the selected box has an accent-colored border. `f` repairs only the selected box, the way `ccam doctor --fix` would: on an account's box it repairs that account alone, and on the `General` box the findings of no account (plugin paths and shortcuts); every other account is only checked again. It asks first (``Like `ccam doctor --fix`: missing links and group folders are made, and a real file where a link belongs is backed up first; where the group has its own copy, the account then sees the group's. Nothing is lost.``), and a box with nothing to repair just says `nothing to repair in <name>`. `F` repairs everything at once, like `ccam doctor --fix`, and `r` checks again.

## The Agents tab

The Agents tab shows what [`ccam agents`](/features/agents) prints: the background sessions and open sessions of every account, with the account each belongs to. It asks every account's Claude Code at once (`claude agents --json`, each with a 15-second timeout) when you first open the tab, on `r`, after a stop, and after a change to the config, and says `Asking every account's Claude Code for its sessions…` until all have answered.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Background agents and open sessions of every account; enter attaches to one.

    Account   ID        Name   State          Folder      Started
 ❯  work      -         -      open (busy)    ~/code/web  now
    personal  49ec0028  probe  blocked, idle  ~/code/app  12m

 ✘ lab: could not list its sessions: exit status 1 'claude agents --json' is
   not available in this environment.

 enter to attach · x to stop · r to reload · ? for shortcuts
```

`State` is a background session's state and what its process is doing, or `open` for an interactive session, as in `ccam agents`. If an account cannot be queried, a `✘` line under the list shows what Claude Code said, like `lab` above, which has its agent view turned off. Finished background sessions are left out (`ccam agents --all` lists them), and when every account answered and none has a session, the tab says ``No sessions. Start one in the background with `ccam <account> --bg "…"`.`` On a narrow terminal the tab drops `Started`, then `Name`, then `Folder`, and truncates long folder paths from the left.

`Enter` on a background session closes the dashboard and opens the session in this terminal as its account, the way `ccam attach <id>` does; the dashboard does not come back (in Claude Code, `←` goes to its agent view and `Ctrl+Z` to the shell). An open session has no ID, so `Enter` and `x` only say that a background session is needed. `x` asks first, with `No, keep it` selected: ``It runs as personal. Like `ccam personal stop 49ec0028`, Claude Code stops it and keeps its conversation, which `ccam attach 49ec0028` opens again.`` On yes, ccam runs `claude stop <id>` as that account, says ``49ec0028 (personal) stopped; `ccam attach 49ec0028` opens it again`` or why it could not, and reads the list again.

## The Tokens tab

The Tokens tab shows how many tokens the accounts used in each hour and what they cost at API prices, so you see when the work happened and how it changes over the days. It counts the same requests as [`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens), from the conversations on this computer: not claude.ai, and not the same accounts on another computer.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Tokens sent and received per hour on this computer; cost at API list prices.

 Tokens per hour · all accounts · 24h 1.0B ($1,046) · 7d 6.7B ($5,180) · counted at 14:30

 246.5M │          █
        │          █▂                 ▂     ▆                                             ▁
        │    ▁▆    ██                 █▂  ▁ █                  ▄ ▁▅▅ ▂                   ▄█
        │    ███ ▄▅██▆   ▇            ██ ▇████               ▁▂█ ███▄█   ▁           ▃▅▁ ██
        │   ▂███▅█████▄ ▅█▇         ▃▇██▅█████▅ ▆▇█         ▃███▆█████▅ ▇█▅         ▄███▇██
      0 └─────────────────────────────────────────────────────────────────────────────────▲
                12:00       12-27       12:00       12-28       12:00       12-29

    Hour          Tokens       Cost     Sent  Received  From cache  Requests
 ❯  12-29 14:00   155.2M    $181.06   154.4M    878.4k         89%       460
    12-29 13:00   122.3M    $161.37   121.6M    683.2k         87%       362
    12-29 12:00    41.1M     $94.98    40.9M    195.2k         74%       120
   ↓ 141 more

 d for days · a for one account · r to count again · ? for shortcuts
```

The newest hour is on the right of the chart and at the top of the table, and `▲` marks the selected one. `Tokens` is `Sent` plus `Received`. `Cost` is what they cost in US dollars at the Claude API's list prices, an estimate to compare by: a subscription is not billed by it. `Sent` is everything a request carries: new input, what is read from the prompt cache and what is written to it; `From cache` is the share that was read from it. `d` switches between hours (the last 30 days) and days, and `a` goes from all accounts to each account that has tokens. `?` stands for requests whose account nothing tells, and for removed accounts. On a terminal with fewer than 22 rows the table shows without the chart.

Claude Code deletes old conversations, after 30 days unless `cleanupPeriodDays` says otherwise, so ccam keeps the numbers of each hour in `~/.local/state/ccam/token-hours.json`: times, account names, counts and costs, never the text of a prompt or a reply. The first time you open the tab, ccam reads the last 30 days, which can take some seconds; after that, only what came since. It counts when you open the tab and on `r`, and nothing runs in the background, so open the tab at least once every 30 days to leave no gap.

## The Sign-ins tab

Each account keeps its own sign-ins to MCP servers, so a server that five accounts load needs five sign-ins. The Sign-ins tab lists them all on one screen and starts them for you. When you open the tab, and on `r`, ccam runs `claude mcp list` as every account at once in the current folder, each with a 60-second timeout, and keeps the servers it reports as `Needs authentication`: the account's own servers, the folder's approved project servers, plugin servers and claude.ai connectors. Servers an account gets only from a group with the default `mcp_strategy = "flag"` are not listed, because ccam hands them to Claude Code only when it launches a session, and `claude mcp list` and `claude mcp login` do not see them. Group servers copied into the account's `.claude.json`, with `mcp_strategy = "sync"` or for Remote Control, are listed ([MCP sharing](/features/mcp#how-it-works)).

Rows appear as each account answers, under `Checking 3 accounts…`. Once every account has answered, ccam runs `claude mcp login <server> --no-browser` as the account for each row, six at a time; the others show `queued` until a place frees up.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 MCP servers each account still has to sign in to; open the links to sign in.

 ❯  personal  linear                                                          ✓ signed in
    personal  plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 3:41
    side      linear                ✗ the login ended without storing a token
    work      claude.ai Gmail       https://claude.ai/api/organizations/x/m…  open link
              sign in to claude.ai as me@work.example first
    work      plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 4:11

 enter open link · o open all · p paste redirect URL · x skip · r check again
```

Each link is a terminal hyperlink, which most terminals open with Ctrl+click or Cmd+click. `Enter` opens the selected link in the browser, and `o` asks, then opens every waiting link; ccam opens no browser tab on its own. Claude Code waits five minutes for the browser, and the state counts that time down. When it runs out, ccam starts the sign-in again and the row gets a new link, for as long as the dashboard stays open.

After you approve in the browser, the row turns `✓ signed in`. ccam tells this from the token the account has stored, not from how the login ended. A login first revokes the server's existing token, so ccam starts one only for a server the account has no token for, and checks that again right before each start; when it cannot read the account's sign-ins, the row fails instead. A server the account already has a token for before ccam starts any login for it, as when the server's address has changed since the token was stored, gets no link: its row says `has a token already; sign in again with /mcp in Claude Code`.

A failed row shows `✗` and one line saying why. Three timeouts in a row, each less than two and a half minutes after its start, also end the row this way. `x` skips a sign-in until the next check, and `r` checks every account again and starts the failed and skipped rows again.

A claude.ai connector comes with the Claude account, so accounts that are the same Claude account share one connector row. Its link signs in whichever claude.ai account the browser is signed in to at that moment, so the row says which one to use (`sign in to claude.ai as me@work.example first`), and `o` leaves connector links out: open each one with `Enter`. ccam cannot see a connector sign-in finish. The state changes from `open link` to `opened` once `Enter` has opened it, the next check no longer lists a connector that is signed in, and the connector works from the next Claude Code start.

On a machine you reach over SSH, the browser runs on another computer. After you approve, it goes to a `http://localhost:…/callback?code=…&state=…` address that does not load, and the tab says `On a remote machine, press p and paste the address from the browser after approving.` `p` takes that address and passes it to the waiting login. ccam first checks that the address belongs to the selected row's current link, and refuses one from another row or an expired link with `this redirect URL belongs to another sign-in or an expired link`. A connector has no address to paste.

The sign-ins keep running while you look at other tabs. They stop when the dashboard closes, also when it hands the terminal over to add an account or log in. An account that could not be checked gets a line under the list, such as `could not check: claude mcp list did not finish within 1m0s`. When nothing needs a sign-in, the tab says `Every account is signed in to every MCP server it loads.`

## The Settings tab

The Settings tab holds the choices that apply to every account, not to one. `↑`/`↓` move between its six rows and `Enter` changes the row under the cursor. Each change is saved to `config.toml` at once, and the status line says what changed.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 How ccam chooses accounts and what it does at a usage limit.

 Priority
 ❯ [✔] Use priorities        lowest priority number first (p on Accounts)

 Choose accounts by
   (●) Most room now         the least 5-hour use, then weekly
   ( ) Weekly reset soonest  waste no weekly quota
   ( ) 5-hour reset soonest  waste no 5-hour quota
   ( ) Even weekly use       the most weekly quota left per day

 At a usage limit
   [ ] auto_switch           move a session to another account with room

 enter to change · ↑/↓ to move · ? for shortcuts
```

- `Use priorities` turns `use_priority` on or off. You set an account's number with `p` on the Accounts tab, and the numbers only count while this is on ([Priority](/docs/account-selection#priority)). The status line says `priority is on: the lowest number with room goes first` or `priority is off: accounts are chosen by usage alone`.
- The four rows under `Choose accounts by` are the [strategies](/docs/account-selection#choosing-by-usage), and the marked one is in use. `Enter` on another row chooses it and saves it as `auto_strategy`: `Most room now` is `headroom`, `Weekly reset soonest` is `expiring-weekly`, `5-hour reset soonest` is `expiring` and `Even weekly use` is `balance`. Because `headroom` is the default, choosing `Most room now` removes `auto_strategy` from the file. The status line says, for example, `accounts are now chosen by weekly reset soonest (expiring-weekly)`. `Enter` on the marked row writes nothing. When `config.toml` holds an `auto_strategy` that ccam does not know, no row is marked, and choosing any row replaces it.
- `auto_switch` turns the setting of the same name on or off (Linux and macOS). `Enter` turns it off at once. Turning it on asks first, because it moves your sessions between accounts, and whether that fits Anthropic's terms is your call ([details](/features/auto-switch#anthropic-s-terms)). It applies to sessions started from then on. Windows ignores the setting: the row is dimmed and says `ignored on Windows`, and `Enter` says so and saves nothing.

## Changing groups

On the Groups tab, `Enter` opens the editor: the items on the left, the accounts on the right, `Tab` to switch, `Space` to toggle. An item that one of the accounts already gets from another group is grayed out with the reason, as is an account that would get an item twice; an item can come from one group only. `Enter` shows the plan:

```console
 ──────────────────────────────────────────────────────────────────────────────
  Groups of side

  ● side  +history (group team)
    ⎿  link     projects, history.jsonl: profiles/side → groups/team

  Do you want to apply this plan?
  ❯ 1. Yes
    2. No
```

If a file differs from the group's copy, ccam first asks what to do (keep the group's, use mine or merge). Then the change runs in the background with the same code as [`ccam group`](/features/share): the config is saved first, each account's data moves in order, and the originals go to `.ccam-backup/`; an account that leaves MCP sharing keeps the group's servers in its `.claude.json`.

A change that would move the data of a running account is refused with the account's name, even when the account started while the plan was open, and a plan that became outdated because another ccam process changed the groups is refused with `the groups changed while this plan waited; nothing was moved, make the change again`. While another ccam process changes the groups, a new change, rename or remove says `another ccam process is changing the groups right now`; after a change that stopped halfway, they wait until `F` on the Health tab (or `ccam doctor --fix`) has finished it.

## Adding an account

`a` opens the wizard that `ccam add` also uses on a terminal:

1. The account name.
2. How it signs in: a Claude subscription now (in the browser), an [API key](/features/api), or a Claude subscription later.
3. For an API key: where ccam reads the key at each launch (`env:NAME` or `command:COMMAND`), the endpoint, how the key is sent and the model.
4. The groups to join, with `default` checked (if no groups exist yet, what the `default` group will share).
5. A shortcut command, if you want one.
6. A summary to confirm.

`Esc` goes back one step, and on the first step closes the wizard.

## Removing an account

`x` asks before anything happens, with No selected, and says what the removal does: `It is logged out first (its login is revoked), then its folder goes to ccam's trash; the groups' shared files stay.` For an API key account there is no login to revoke, and when another account holds the same login it is not logged out. An imported account keeps its folder: `It was imported, so its folder /home/me/.claude stays where it is: it leaves its groups first and keeps a copy of what they share, then ccam forgets it.`

## Colors

The colors follow the roles of Claude Code's terminal UI, so ccam looks at home next to it; group names get a color from their name. ccam asks the terminal for its background and picks a light or dark theme. Set one yourself at the top of `config.toml`, above the first `[[group]]`, `[[profile]]` or `[[folder]]`:

```toml
theme = 'dark'   # auto (default), dark, light, dark-daltonized, light-daltonized, dark-ansi, light-ansi
```

The `-daltonized` themes are for red-green color blindness and the `-ansi` themes use the terminal's own 16 colors. `NO_COLOR` turns colors off.

## Copying what ~/.claude gained

Some tools install their skills, plugins, hooks or MCP servers into `~/.claude` and `~/.claude.json`, where plain `claude` reads them but ccam's accounts do not. Each time the dashboard opens, ccam compares those files with what it saw last time, in the background. When something new would reach the accounts, it asks once no other dialog is open:

```console
 ──────────────────────────────────────────────────────────────────────────────
  ~/.claude changed

  Since ccam last looked, ~/.claude gained:
    skills/        new: find-skills, review
    settings.json  adds hooks.SessionStart
    MCP servers    new: linear
  Copy them into every account (personal, work, side)?

  ❯ 1. Copy into every account
    2. No, skip these changes
```

- `1` copies them. Each item goes to the group that shares it, so all of its members get it once, and to the folder of every account that gets the item from no group. The status line says which accounts got it.
- `2` notes what `~/.claude` holds now and copies nothing: `skipped; ccam asks again when ~/.claude changes`.
- `Esc` closes the dialog and notes nothing, so the next dashboard asks again.

The first time, ccam has no record yet, so the dialog is titled `Copy from ~/.claude` and lists what `~/.claude` has that the accounts lack. If nothing would change, the dashboard asks nothing.

What it copies: `settings.json`, `keybindings.json`, `CLAUDE.md`, the folders `agents`, `commands`, `skills`, `plugins`, `output-styles` and `rules`, and the user MCP servers of `~/.claude.json`: the items a [group](/features/share) can share, without conversation history. It does not delete what was removed from `~/.claude`, and it leaves out `hooks/`, `skills/synced/` and login tokens.

- A file an account changed stays as it is. ccam replaces a file only while the account's copy is still the one ccam last saw in `~/.claude`; otherwise the status line ends with `1 file differs in the accounts and stays as it is`. `settings.json` and `keybindings.json` are merged instead: new keys are added and the account's own values win. Paths in the plugin registries are pointed at the group's or account's folder.
- A plugin marketplace (`plugins/marketplaces/<name>`) is one checkout, so ccam updates it whole or not at all: only while the account still holds all of it as ccam last saw it in `~/.claude`. If the account changed any of its files, the whole marketplace stays as the account has it; if the account lacks a marketplace ccam saw before, none of it is copied. A marketplace new in `~/.claude` reaches every account.
- A file that is replaced or merged is first copied to `.ccam-backup/<time>/` in that group's or account's folder.
- A running account's `.claude.json` is not written while Claude Code may write it too: its MCP servers wait, the status line says `MCP servers wait until no session runs in side`, and the next dashboard after the session ends asks again.
- `~/.claude` and `~/.claude.json` are only read. ccam keeps its record in `~/.local/state/ccam/claude-home.json`.

## Safety and edge cases

- The dashboard calls the same functions as the commands, so every rule holds: plans before data moves, refusals for running accounts, backups, and login tokens that never leave an account.
- The dashboard has no dry run: `ccam --dry-run` without a name prints how this folder's account would start, and `o` on an account offers a dry run of that one launch.
- The terminal is restored before Claude Code starts or the login opens.
- A screen too small for a dialog drops the tab's rows first; lines are cut with `…` rather than wrapped. On a short screen, blank lines and the tab description are dropped next, so the key-hint line stays visible. Below 40 columns or 8 rows the dashboard shows only `Too small: ccam needs 40x8 (now 36x7)`.
- `Ctrl+C` while a change, a removal, an update or a repair is being applied waits for it: the status line says `ccam quits when it is done.`
- After `U` has updated ccam, the offer does not come back when the dashboard returns from adding an account or a login.

## Related

- [Sharing between accounts](/features/share)
- [Switching accounts](/features/launch)
- [Adding accounts](/features/accounts)
- [Usage of every account](/features/usage)
