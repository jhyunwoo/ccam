---
title: "仪表盘"
description: "在终端中运行 ccam 会打开全屏仪表盘，显示账号、组、文件夹规则、扩展和检查结果；每次更改都会先显示计划。"
updated: 2026-12-30
order: 10
translation: machine
sourceHash: "a910039104e5"
---

不带参数运行 `ccam` 时，如果标准输入和标准输出都是终端，就会打开全屏仪表盘；否则输出 `ccam list` 的内容。仪表盘列出每个账号及其用量和所在的组，命令能做的事它也都能做：启动、添加账号、登录、更改组、设置文件夹规则、列出后台会话、检查和修复。启动账号或连接后台会话时，仪表盘会关闭；添加账号或登录时，它会把终端暂时交出去，完成后再回到仪表盘。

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

选项卡名称下面那一行用一句话说明当前选项卡的用途。终端较宽时，Accounts 选项卡还会显示每个账号的邮箱。终端宽度约 92 列或更宽时，无论在哪个选项卡，选项卡那一行的末尾都会显示 [`auto_switch`](/features/auto-switch) 是否开启（Linux 和 macOS；Windows 会忽略它）；在 [Settings 选项卡](#the-settings-tab)中可以开启或关闭它。开启时，Health 选项卡会列出它还缺什么：Claude Code 2.1.214 或更高版本，以及在每个用 Claude 订阅登录的账号中启用 ccam 插件。[优先级](/docs/account-selection#priority)开启期间，选项卡那一行在有空位时还会显示 `priority on`，Accounts 选项卡会多出一列 `Prio`（没有优先级则显示 `-`）。按非默认的[策略](/docs/account-selection#choosing-by-usage)选择账号时，选项卡那一行在有空位时会显示策略名：`by weekly reset`、`by 5-hour reset` 或 `by balance`。终端较窄时，先去掉 `priority on`，再去掉策略名。

仪表盘每次打开时，都会在后台向 GitHub 查询有没有更新的 ccam 版本；第一帧从不等待查询结果，离线时则什么也不显示。有新版本时，标题下方会多出一行推荐它：

```console
 ● ccam 0.10.2 is available (you have 0.10.1) · press U to update
```

按 `U` 会先询问，然后像 [`ccam update`](/features/update) 那样更新：先用这个版本的 SHA-256 校验和核对，再一步替换 ccam。你眼前的仪表盘仍是旧版本，所以请退出后重新启动 `ccam`。如果无法在这里更新，例如 ccam 是用 `.deb` 软件包安装的，仪表盘会给出与 `ccam update` 相同的建议，更新提示也会继续保留。

第一帧只根据 `config.toml` 绘制，用时远不到 100 ms；各账号的用量返回后再陆续填入。每项限额各占一列：5 小时窗口、所有模型共用的每周窗口，以及 Fable 单独的每周窗口；`-` 表示账号没有对应的窗口。每列显示已用的百分比和距离窗口重置还有多久（`1h 40m`、`3d 6h`），仪表盘开着时会一直倒计时；终端宽约 94 列及以上时，百分比前面还会画出用量条。百分比到 80% 变黄，到 100% 变红。`↻` 表示这个账号还有一次没用掉的限额重置，可以通过 Claude Code 的 `/limit-reset` 使用。ccam 只能从 Claude Code 最近一次在这个账号的文件夹中运行时保存的信息得知这一点，而且那次运行必须在三天之内，所以没有这个标记的账号也可能还有，仪表盘也无法知道有几次。如果查询失败，缓存的数值会变暗显示。Claude Code 报告已满的窗口，在重置之前一直显示 100%。

访问令牌已过期的账号（几个小时不用就会这样），一开始先以变暗的样式显示缓存的数值；与此同时 ccam 为令牌续期，方式与 [`ccam usage --refresh`](/features/usage#expired-logins) 相同，续期后显示最新的数值。如果令牌没能续期，数值会一直变暗；没有缓存值时，则淡淡地显示 `⚠ token expired`。例如在 macOS 钥匙串之外，ccam 不会为正在运行的账号续期登录。如果另一个账号的文件夹里也有同一份登录信息，ccam 只在你按 `r` 时才续期，因为续期会让那个账号退出登录。`⚠ login expired` 表示这个账号需要运行 `ccam login`。

有两个或更多账号时，表格上方一行会显示所有账号的限额用了多少：每个窗口取报告该窗口的账号的平均百分比，已达限额的账号按 100% 计算。`All accounts (2 of 3)` 表示有一个账号没有数据（仍在加载、已退出登录或是 API 密钥账号）；Fable 只统计有 Fable 窗口的账号。终端宽度不到约 75 列时，这一行只显示百分比，不画用量条；不到约 62 列时，这一行以 `All (2 of 3)` 开头。账号在屏幕上放不下时，这一行和列标题会固定在账号上方，`↑ 2 more` 和 `↓ 1 more` 表示视野之外的账号数量。

## 选项卡

| 选项卡 | 显示内容 | 按键 |
| --- | --- | --- |
| Accounts | 编号、名称、邮箱，5 小时、每周和 Fable 用量及各自距离重置的时间，上次使用时间，所在的组；`✔` 表示默认账号，`▸` 表示当前文件夹的账号，`•` 表示正在运行（也包括不经 ccam 启动的 Claude Code：直接运行的 `claude`、IDE、后台会话及其守护进程），`↻` 表示有一次没用掉的限额重置 | 见下文 |
| Agents | [`ccam agents`](/features/agents) 列出的内容：每个账号的后台会话和打开的会话，以及它们的状态、文件夹和启动时间（见下文） | `enter` 连接（同 `ccam attach`），`x` 停止，`r` 重新加载 |
| Tokens | 所有账号或某个账号按小时或按天发送和接收的 token 数，以图表和表格显示（见下文） | `d` 切换小时和天，`a` 下一个账号，`↑`/`↓` 移动，`r` 重新统计 |
| Groups | 每个组共享的内容和其中的账号，以及不在任何组里的账号 | `enter` 编辑，`n` 新建，`e` 重命名，`x` 删除 |
| Folders | [`ccam folder`](/features/folder) 的规则，以及在当前位置生效的那一条；即使你是通过符号链接进入这个文件夹的也一样（新规则会以解析链接后的路径保存） | `n` 在此处使用某个账号，`enter` 更改，`x` 删除 |
| Extensions | [`ccam ext`](/features/ext) 显示的内容：每个扩展只列一次，并注明来自哪些组；`off:` 列出没有启用某个插件的账号；账号自己的、只对当前文件夹有效的服务器；`This folder's project`；以及不属于任何账号的问题 | `r` 重新加载 |
| Sign-ins | 每个账号还需要登录的 MCP 服务器，以及登录链接和它的状态（见下文） | `enter` 打开链接，`o` 打开所有等待中的链接，`p` 粘贴重定向 URL，`x` 跳过，`r` 重新检查 |
| Health | [`ccam doctor`](/features/doctor) 报告的内容，每个账号一个框（见下文） | `f` 修复选中的框，`F` 全部修复（`doctor --fix`），`↑`/`↓` 在框之间移动 |
| Settings | 是否开启[优先级](/docs/account-selection#priority)、账号[按用量选择](/docs/account-selection#choosing-by-usage)的方式，以及是否开启 [`auto_switch`](/features/auto-switch)（见下文） | `↑`/`↓` 移动，`enter` 开启、关闭或选择 |

`←`/`→` 或 `Tab` 切换选项卡，`?` 列出当前选项卡的按键，`r` 刷新用量（绕过短时缓存，并为过期的访问令牌续期），同时重新加载 Agents、Tokens、Extensions、Sign-ins 和 Health 选项卡，`q` 或 `Esc` 退出。如果续期请求已经发出，退出或启动账号时会等它完成：服务器可能已经换掉了刷新令牌，只有它的响应里才有新的登录信息。

## Accounts 选项卡的按键

| 按键 | 作用 |
| --- | --- |
| `Enter` | 以选中的账号启动 Claude Code |
| `1`–`9` | 跳到这个编号的账号；快速输入 `1` `2` 可跳到 12 号。只有 `Enter` 才会启动 |
| `↑`/`↓`、`k`/`j` | 移动 |
| `n` | 启动 [`ccam next --auto`](/features/next) 会选中的账号（[选择方式](/docs/account-selection#choosing-by-usage)） |
| `o` | 带选项启动：`--continue`、`--resume`、其他参数，或试运行 |
| `u` | 用量详情：5 小时、每周和各模型的时间窗口及其重置时间，这个账号是否还有没用掉的限额重置，以及这些数据从哪里来 |
| `a` | 添加账号（见下文的向导） |
| `l` | 重新登录 |
| `s` | 选择账号所在的组 |
| `d` | 设为默认账号 |
| `f` | 在当前文件夹中使用它 |
| `e` | 重命名 |
| `c` | 设置或删除它的快捷命令 |
| `p` | 设置它的[优先级](/docs/account-selection#priority)：1 或更大，数字越小越先使用；留空表示没有。优先级只有在 [Settings 选项卡](#the-settings-tab)中开启后才起作用 |
| `x` | 删除它（会先询问，默认选中 No） |

## Health 选项卡

打开 Health 选项卡时，它会运行 [`ccam doctor`](/features/doctor) 的检查，并画出相同的视图：第一行给每个账号一个标记，下面每个账号一个框。框里的每一行是一个检查过的方面，`Folder`、`Login` 和 `Share links` 排在前面，并标上 `✔` 正常、`ℹ` 信息、`⚠` 警告或 `✘` 错误，让你一眼看出哪个账号哪里有问题。不属于任何账号的结果放在 `General` 框里。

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

`↑`/`↓` 在框之间移动，选中的框带有强调色边框。`f` 只修复选中的框，做法与 `ccam doctor --fix` 相同：在账号的框上只修复这个账号，在 `General` 框上则修复不属于任何账号的问题（插件路径和快捷命令）；其他账号只会重新检查一遍。修复前会先询问（``Like `ccam doctor --fix`: missing links and group folders are made, and a real file where a link belongs is backed up first; where the group has its own copy, the account then sees the group's. Nothing is lost.``），没有可修复内容的框只会显示 `nothing to repair in <name>`。`F` 像 `ccam doctor --fix` 一样一次修复全部，`r` 重新检查。

## Agents 选项卡

Agents 选项卡显示 [`ccam agents`](/features/agents) 输出的内容：每个账号的后台会话和打开的会话，以及各自所属的账号。第一次打开这个选项卡、按 `r`、停止会话之后以及配置变更之后，它会同时询问每个账号的 Claude Code（`claude agents --json`，每个超时 15 秒），在所有账号都回答之前显示 `Asking every account's Claude Code for its sessions…`。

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

`State` 是后台会话的状态以及它的进程正在做什么；交互式会话则显示 `open`，与 `ccam agents` 一致。如果某个账号查询失败，列表下方会多一行 `✘`，显示 Claude Code 的回答，比如上面的 `lab`，它关闭了代理视图。已结束的后台会话不显示（`ccam agents --all` 会列出它们）；如果所有账号都回答了却都没有会话，选项卡会显示 ``No sessions. Start one in the background with `ccam <account> --bg "…"`.`` 终端较窄时，选项卡会依次去掉 `Started`、`Name`、`Folder` 列，并从左边截短过长的文件夹路径。

在后台会话上按 `Enter`，会关闭仪表盘，并以会话所属的账号在当前终端打开它，效果同 `ccam attach <id>`；仪表盘不会再回来（在 Claude Code 中，`←` 进入它的代理视图，`Ctrl+Z` 回到 shell）。打开的会话没有 ID，所以对它按 `Enter` 和 `x` 只会提示需要后台会话。`x` 会先询问，默认选中 `No, keep it`：``It runs as personal. Like `ccam personal stop 49ec0028`, Claude Code stops it and keeps its conversation, which `ccam attach 49ec0028` opens again.`` 确认停止后，ccam 会以这个账号运行 `claude stop <id>`，显示 ``49ec0028 (personal) stopped; `ccam attach 49ec0028` opens it again`` 或无法停止的原因，然后重新读取列表。

## Tokens 选项卡

Tokens 选项卡显示各账号每小时用了多少 token，以及按 API 价格折合的费用，让你看出工作是什么时候做的，以及几天下来有什么变化。它统计的请求和 [`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens) 一样，来自这台计算机上的对话：不包括 claude.ai，也不包括同一账号在其他计算机上的用量。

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

图表中最新的一小时在最右边，表格中则在最上面，`▲` 标出选中的那一项。`Tokens` 是 `Sent` 加 `Received`。`Cost` 是这些 token 按 Claude API 标价折合的美元费用，只是用来比较的估算值，订阅并不按它计费。`Sent` 是请求携带的全部内容：新输入、从提示词缓存读取的内容和写入缓存的内容；`From cache` 是其中从缓存读取的占比。`d` 在小时（最近 30 天）和天之间切换，`a` 从所有账号依次切换到每个有 token 记录的账号。`?` 代表无法确定账号的请求，以及已删除的账号。终端不足 22 行时，只显示表格，不显示图表。

Claude Code 会删除旧对话（除非 `cleanupPeriodDays` 另有设置，否则是 30 天后），所以 ccam 把每小时的数字保存在 `~/.local/state/ccam/token-hours.json` 中：只有时间、账号名称、计数和费用，从不保存提示词或回复的文本。第一次打开这个选项卡时，ccam 会读取最近 30 天的记录，可能需要几秒钟；之后只读取新增的部分。它只在打开选项卡和按 `r` 时统计，后台不会运行任何东西，所以请至少每 30 天打开一次这个选项卡，以免出现缺口。

## Sign-ins 选项卡

每个账号各自保存对 MCP 服务器的登录，所以五个账号都加载的服务器需要登录五次。Sign-ins 选项卡把这些登录集中列在一个屏幕上，并替你启动它们。打开这个选项卡时以及按 `r` 时，ccam 会在当前文件夹中以每个账号同时运行 `claude mcp list`（每个超时 60 秒），留下报告为 `Needs authentication` 的服务器：账号自己的服务器、这个文件夹中已批准的项目服务器、插件服务器和 claude.ai 连接器。账号只从使用默认 `mcp_strategy = "flag"` 的组得到的服务器不会列出，因为 ccam 只在启动会话时才把这些服务器交给 Claude Code，`claude mcp list` 和 `claude mcp login` 都看不到它们。因 `mcp_strategy = "sync"` 或为了 Remote Control 而复制到账号 `.claude.json` 中的组服务器会列出（[MCP 共享](/features/mcp#how-it-works)）。

每个账号回答后，它的行就出现在 `Checking 3 accounts…` 下面。所有账号都回答后，ccam 会为每一行以对应账号运行 `claude mcp login <server> --no-browser`，一次最多六个；其余的行显示 `queued`，直到有空位。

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

每个链接都是终端超链接，大多数终端用 Ctrl+点击或 Cmd+点击即可打开。`Enter` 在浏览器中打开选中的链接，`o` 先询问，再打开所有等待中的链接；ccam 从不自行打开浏览器标签页。Claude Code 会等浏览器 5 分钟，状态一栏会倒数这段时间。时间用完后，ccam 会重新开始登录，这一行会得到新的链接；只要仪表盘开着，就会一直这样。

在浏览器中批准后，这一行会变成 `✓ signed in`。ccam 根据账号已保存的令牌判断这一点，而不是看登录是怎样结束的。登录会先吊销这个服务器现有的令牌，所以 ccam 只为账号还没有令牌的服务器启动登录，并在每次启动前再检查一遍；如果读不到账号的登录信息，这一行会直接失败。如果在 ccam 为某个服务器启动任何登录之前，账号就已经有它的令牌，例如令牌保存之后服务器地址变了，这个服务器就不会得到链接，它的行显示 `has a token already; sign in again with /mcp in Claude Code`。

失败的行显示 `✗` 和一行原因。如果连续三次超时，且每次都在启动后不到两分半钟，这一行也会这样结束。`x` 跳过一个登录，直到下次检查；`r` 重新检查每个账号，并重新启动失败和跳过的行。

claude.ai 连接器跟随 Claude 账号，所以属于同一个 Claude 账号的几个账号共用一行连接器。它的链接会让浏览器当时登录的那个 claude.ai 账号完成登录，所以这一行会说明该用哪个账号（`sign in to claude.ai as me@work.example first`），而且 `o` 不会打开连接器链接：请用 `Enter` 逐个打开。ccam 看不到连接器登录何时完成。用 `Enter` 打开后，状态会从 `open link` 变为 `opened`；已登录的连接器在下次检查时不再列出，并从下次启动 Claude Code 起生效。

在通过 SSH 访问的机器上，浏览器运行在另一台电脑上。批准后，浏览器会跳到一个打不开的 `http://localhost:…/callback?code=…&state=…` 地址，选项卡上会显示 `On a remote machine, press p and paste the address from the browser after approving.` 按 `p` 粘贴这个地址，ccam 会把它交给等待中的登录。ccam 会先检查这个地址是否属于选中行的当前链接；如果它来自另一行或已过期的链接，就以 `this redirect URL belongs to another sign-in or an expired link` 拒绝。连接器没有需要粘贴的地址。

查看其他选项卡时，登录仍在继续。仪表盘关闭时登录会停止，为添加账号或登录而把终端交出去时也会停止。无法检查的账号会在列表下方多一行，比如 `could not check: claude mcp list did not finish within 1m0s`。如果没有需要登录的服务器，选项卡会显示 `Every account is signed in to every MCP server it loads.`

## Settings 选项卡

Settings 选项卡放的是适用于所有账号的选择，而不是针对某一个账号的。`↑`/`↓` 在它的六行之间移动，`Enter` 更改光标所在的那一行。每次更改都会立即保存到 `config.toml`，状态栏会说明改了什么。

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

- `Use priorities` 开启或关闭 `use_priority`。账号的数字用 Accounts 选项卡上的 `p` 设置，只有这一项开启时数字才起作用（[优先级](/docs/account-selection#priority)）。状态栏会显示 `priority is on: the lowest number with room goes first` 或 `priority is off: accounts are chosen by usage alone`。
- `Choose accounts by` 下面的四行是[策略](/docs/account-selection#choosing-by-usage)，带标记的那一行是正在使用的。在另一行上按 `Enter` 会选中它，并保存为 `auto_strategy`：`Most room now` 对应 `headroom`，`Weekly reset soonest` 对应 `expiring-weekly`，`5-hour reset soonest` 对应 `expiring`，`Even weekly use` 对应 `balance`。因为 `headroom` 是默认值，选择 `Most room now` 会从文件中删除 `auto_strategy`。例如，状态栏会显示 `accounts are now chosen by weekly reset soonest (expiring-weekly)`。在带标记的那一行上按 `Enter` 不会写入任何内容。如果 `config.toml` 中的 `auto_strategy` 是 ccam 不认识的值，就没有任何一行带标记，选择任意一行都会替换它。
- `auto_switch` 开启或关闭同名的设置（Linux 和 macOS）。`Enter` 会立即关闭它；开启前会先询问，因为它会在账号之间移动你的会话，这样做是否符合 Anthropic 的条款，由你自己决定（[详情](/features/auto-switch#anthropic-s-terms)）。设置只对之后启动的会话生效。Windows 会忽略这项设置：这一行变暗并显示 `ignored on Windows`，按 `Enter` 只会提示这一点，不保存任何内容。

## 更改组

在 Groups 选项卡中按 `Enter` 打开编辑器：左边是各项，右边是账号，`Tab` 切换，`Space` 勾选或取消。如果某个账号已经从另一个组得到某一项，这一项会变灰并注明原因；会重复得到某一项的账号也会变灰，因为每一项只能来自一个组。按 `Enter` 显示计划：

```console
 ──────────────────────────────────────────────────────────────────────────────
  Groups of side

  ● side  +history (group team)
    ⎿  link     projects, history.jsonl: profiles/side → groups/team

  Do you want to apply this plan?
  ❯ 1. Yes
    2. No
```

如果某个文件与组里的副本不同，ccam 会先问你怎么处理（保留组的、用我的，还是合并）。然后更改在后台运行，用的是和 [`ccam group`](/features/share) 相同的代码：先保存配置，再按顺序移动每个账号的数据，原始文件放进 `.ccam-backup/`；退出 MCP 共享的账号会把组的服务器保留在自己的 `.claude.json` 中。

如果更改要移动正在运行的账号的数据，就会被拒绝，并指出是哪个账号，即使这个账号是在计划打开期间才启动的也一样；如果另一个 ccam 进程改动了组，让计划过时，计划会被拒绝，并显示 `the groups changed while this plan waited; nothing was moved, make the change again`。另一个 ccam 进程正在更改组时，新的更改、重命名或删除会显示 `another ccam process is changing the groups right now`；如果之前的更改中途停止，它们要等 Health 选项卡上的 `F`（或 `ccam doctor --fix`）把它完成才能进行。

## 添加账号

按 `a` 会打开向导，和 `ccam add` 在终端中用的是同一个：

1. 账号名称。
2. 登录方式：现在就用 Claude 订阅登录（在浏览器中）、使用 [API 密钥](/features/api)，或者稍后再用 Claude 订阅登录。
3. 使用 API 密钥时：ccam 每次启动时从哪里读取密钥（`env:NAME` 或 `command:COMMAND`）、接口地址、密钥的发送方式以及模型。
4. 要加入的组，`default` 默认勾选（如果还没有任何组，则选择 `default` 组将共享哪些内容）。
5. 快捷命令（如果需要）。
6. 确认摘要。

`Esc` 返回上一步，在第一步时则关闭向导。

## 删除账号

按 `x` 会先询问（默认选中 No），确认之前什么都不会发生，并说明删除会做什么：`It is logged out first (its login is revoked), then its folder goes to ccam's trash; the groups' shared files stay.` API 密钥账号没有需要吊销的登录信息；如果另一个账号持有同一份登录信息，也不会退出登录。导入的账号会保留它的文件夹：`It was imported, so its folder /home/me/.claude stays where it is: it leaves its groups first and keeps a copy of what they share, then ccam forgets it.`

## 颜色

配色沿用 Claude Code 终端界面中各个角色的颜色，所以 ccam 和它放在一起毫不违和；组名的颜色由名称决定。ccam 会向终端查询背景色，再选浅色或深色主题。你也可以在 `config.toml` 顶部、第一个 `[[group]]`、`[[profile]]` 或 `[[folder]]` 之前自己指定：

```toml
theme = 'dark'   # auto (default), dark, light, dark-daltonized, light-daltonized, dark-ansi, light-ansi
```

`-daltonized` 主题适合红绿色盲，`-ansi` 主题使用终端自己的 16 种颜色。`NO_COLOR` 会关闭颜色。

## 复制 ~/.claude 新增的内容

有些工具会把技能、插件、钩子或 MCP 服务器安装到 `~/.claude` 和 `~/.claude.json` 中，直接运行的 `claude` 能读到它们，ccam 的账号却读不到。每次打开仪表盘时，ccam 都会在后台把这两处与上次所见的内容比较。如果有新东西可以带给各个账号，等没有其他对话框打开时，它会询问一次：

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

- `1` 复制这些内容。每一项会复制到共享它的组，让组内所有成员各得一份；对于没有从任何组得到这一项的账号，则复制到该账号自己的文件夹。状态栏会说明哪些账号得到了它。
- `2` 记下 `~/.claude` 现在的内容，但什么都不复制：`skipped; ccam asks again when ~/.claude changes`。
- `Esc` 关闭对话框，什么也不记，所以下次打开仪表盘会再问。

第一次时 ccam 还没有记录，对话框的标题是 `Copy from ~/.claude`，列出 `~/.claude` 中有而账号中没有的内容。如果没有任何变化，仪表盘就什么也不问。

复制的内容有：`settings.json`、`keybindings.json`、`CLAUDE.md`，文件夹 `agents`、`commands`、`skills`、`plugins`、`output-styles` 和 `rules`，以及 `~/.claude.json` 中的用户 MCP 服务器。也就是[组](/features/share)能共享的那些项，不含对话历史。`~/.claude` 中已删除的内容不会跟着删除，`hooks/`、`skills/synced/` 和登录令牌也不在复制之列。

- 账号改过的文件保持原样。只有账号中的副本仍是 ccam 上次在 `~/.claude` 中看到的那份时，ccam 才会替换这个文件；否则状态栏末尾会显示 `1 file differs in the accounts and stays as it is`。`settings.json` 和 `keybindings.json` 改为合并：添加新键，账号自己的值优先。插件注册表中的路径会指向组或账号的文件夹。
- 插件市场（`plugins/marketplaces/<name>`）是一个整体检出，所以 ccam 要么整体更新，要么完全不更新：只有账号仍然完整保留 ccam 上次在 `~/.claude` 中看到的内容时才会更新。如果账号改过其中任何文件，整个插件市场保持账号现有的样子；如果账号缺少 ccam 之前见过的某个插件市场，则不会复制它的任何内容。`~/.claude` 中新出现的插件市场会到达所有账号。
- 被替换或合并的文件，会先复制到该组或该账号文件夹中的 `.ccam-backup/<time>/`。
- 正在运行的账号的 `.claude.json` 不会写入，因为 Claude Code 可能同时在写它：它的 MCP 服务器要等一等，状态栏显示 `MCP servers wait until no session runs in side`，会话结束后的下一次仪表盘会再问。
- `~/.claude` 和 `~/.claude.json` 只会被读取。ccam 把记录保存在 `~/.local/state/ccam/claude-home.json` 中。

## 安全性与边界情况

- 仪表盘调用的函数和命令相同，所以所有规则照样适用：移动数据之前先给出计划、拒绝改动正在运行的账号、保留备份，登录令牌也永远不会离开所属的账号。
- 仪表盘没有试运行：不带名称的 `ccam --dry-run` 会打印当前文件夹的账号将如何启动，在某个账号上按 `o` 则可以只对这一次启动做试运行。
- Claude Code 启动或登录页面打开之前，终端会先恢复原状。
- 屏幕太小、放不下对话框时，先省略选项卡中的行；过长的行用 `…` 截断，而不是换行。屏幕较矮时，接着省略空行和选项卡说明，让按键提示行始终可见。不足 40 列或 8 行时，仪表盘只显示 `Too small: ccam needs 40x8 (now 36x7)`。
- 正在应用更改、删除、更新或修复时按 `Ctrl+C`，会等它完成：状态栏显示 `ccam quits when it is done.`
- 用 `U` 更新 ccam 之后，仪表盘从添加账号或登录返回时，不会再次提示更新。

## 相关内容

- [在账号之间共享](/features/share)
- [切换账号](/features/launch)
- [添加账号](/features/accounts)
- [所有账号的用量](/features/usage)
