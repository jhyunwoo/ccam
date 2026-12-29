---
title: "所有账号的用量"
description: "ccam usage 一次显示所有 Claude Code 账号的 5 小时限额、每周限额和模型限额用了多少，ccam statusline 则在 Claude Code 中显示账号和用量。"
updated: 2026-12-30
order: 3
translation: machine
sourceHash: "2df40c687862"
---

`ccam usage` 一次列出所有账号各项限额的使用情况：5 小时限额、每周限额，以及各模型自己的每周限额（例如 Fable）。开始长任务之前，或者 Claude Code 提示快到限额时，可以用它看看哪个账号还有余量。`ccam statusline` 则在你工作时把账号名和用量显示在 Claude Code 的状态栏里。如果想看用量背后的 token 数和估算费用，`ccam ccusage` 会对所有账号的对话运行 [ccusage](https://ccusage.com)（[见下文](#tokens-and-costs-ccam-ccusage)）。

## 用法

### 一次查看所有账号

```sh
ccam usage
ccam u
```

`ccam usage`（简写为 `ccam u`）会查询每个账号，显示各项限额用了多少。它不接受参数；除了自己的缓存之外什么都不改，所以接受 `--dry-run`。

```console
$ ccam usage
 1 personal  9h 36m ago (cached)
   5-hour   ░░░░░░░░░░░░░░░░░░░░   0%
   Weekly   ██████████████░░░░░░  70%  resets in 2d 16h
   Fable    ██░░░░░░░░░░░░░░░░░░  12%  resets in 2d 16h
 2 work      just now (cached)
   5-hour   █████░░░░░░░░░░░░░░░  24%  resets in 2h 29m
   Weekly   ████████░░░░░░░░░░░░  41%  resets in 3d 11h
   Fable    ███████████░░░░░░░░░  55%  resets in 5d 2h
 3 side      access token expired; `ccam side` renews it when it starts
→ Most headroom: personal   (open it with ccam next --auto)
```

每个账号先有一行，显示编号、名称以及数据是多久之前的；`(cached)` 表示数据来自保存的文件，而不是用量接口。下面每项限额占一行，显示 20 格的进度条、百分比和距离时间窗口重置还有多久：先是 `5-hour`、`Weekly`（所有模型），然后是各模型自己的每周窗口，例如 `Fable`。账号没有的时间窗口显示 `-`。百分比到 80% 变黄，到 100% 变红。在终端中，所有账号会先一起显示为 `fetching…`，哪个账号返回了结果，就绘制哪个账号的各行。

如果 Claude Code 因为某个时间窗口已满而拒绝了请求，这个窗口在重置之前一直显示 100%；除非达到限额至少 5 分钟后的查询显示它又有了余量（[用量限制记录](#the-limit-record)）。

未登录的账号显示 `not logged in → ccam login <name>`，API 密钥账号显示 `no limits (API)`。登录过期的情况见[下文](#expired-logins)。

最后一行只在你有多个账号时显示，给出 [`ccam next --auto`](/features/next) 会打开的账号，所用的规则几乎相同：`auto_max_usage`、`auto_strategy`、`use_priority = true` 时的[优先级](/docs/account-selection#priority)、正在运行的会话、你上次所用账号的组织，并且从不选任何时间窗口已达 100% 的账号（[ccam 如何选择账号](/docs/account-selection#choosing-by-usage)）。和 `ccam next --auto` 不同的是，它不检查登录，所以给出的可能是登录已过期的账号。使用默认的 `headroom` 策略时，这一行是 `→ Most headroom: <name>`；使用 `expiring`、`expiring-weekly` 或 `balance` 时，或由优先级决定了选择时，会给出理由，例如 `→ next --auto picks personal: its 5-hour window resets first, in 1h 12m (40% of its 5 hours used)`。达到限额时想换成那个账号继续，参见[达到用量限制后继续工作](/features/next)和[达到用量限制时自动切换账号](/features/auto-switch)。

### 持续刷新

```sh
ccam usage --watch
ccam usage --watch=10
```

`--watch` 每 60 秒重新绘制一次报告，直到你按下 Ctrl+C；`--watch=10` 则每 10 秒一次。值为 0 或负数时也按 60 秒算。值要写在 `=` 后面：`--watch 10` 会被拒绝，并给出提示。

### 先显示还有余量的账号

```sh
ccam usage --usable-first
```

`--usable-first` 先列出还有余量的账号，再列出已达限额的账号（最先恢复可用的排在前面），最后是用量未知的账号。不加这个选项时，账号按编号顺序排列。

如果账号本周已用的比例比本周已过去的比例至少高出 15 个百分点，每周那一行的末尾会显示 `ahead of pace`。每周的第一天不显示。

### 详细信息和 JSON

```sh
ccam usage -v
ccam usage --json
```

`-v`（`--verbose`）会在每个账号下加一行 `source:`，说明数据来自哪里：用量接口、Claude Code、状态栏、保存的文件，或者 Claude Code 报告的用量限制。如果用量限制记录覆盖了这些数据，后面还会有一行说明，例如 `Weekly full: Claude Code reported the usage limit 1h 0m ago, so 100% until the reset`。

`--json` 以 JSON 格式输出报告，供脚本使用：`name`、`slot`、`status`、`limits`（账号开启了用量积分时包含 `credits`）、`source`、`at`、`error`，以及用量限制记录把时间窗口设为 100% 时的 `limited` 和 `limited_windows`。没有任何账号时输出 `[]`。

### 选择数据来源

```sh
ccam usage --source cache
ccam usage --source claude
ccam usage --no-cache
```

`--source` 决定 ccam 从哪里获取数据：

- `live` 用每个账号的登录信息查询用量接口。除非 `config.toml` 中的 `usage_source` 另有设置，否则默认用它。
- `claude` 让 Claude Code 去查询用量，ccam 不发送任何令牌（[见下文](#usage-from-claude-code-itself)）。
- `cache` 只显示保存的数据，不发出任何网络请求。

其他任何值都会失败，并显示 `--source must be live, claude or cache`。60 秒内的查询结果会直接复用，不会重新请求；`--no-cache` 则无论如何都重新查询，只有因请求过多而被接口要求等待的账号除外（[数据从哪里来](#where-the-numbers-come-from)）。

### 由 Claude Code 自己查询用量

在 `config.toml` 顶部（第一个 `[[group]]`、`[[profile]]` 或 `[[folder]]` 之前）设置 `usage_source = "claude"`，或者使用 `--source claude` 时，ccam 完全不读取登录令牌。它会在每个账号的文件夹中启动 `claude -p --input-format stream-json --output-format stream-json --verbose --safe-mode --no-session-persistence`，并通过标准输入发送 Claude Code 的 `get_usage` 请求（需要 Claude Code 2.1.270 或更高版本）。Claude Code 用自己的登录信息查询用量，返回 5 小时、每周和各模型的时间窗口。

`--safe-mode` 不让账号的钩子、MCP 服务器和插件启动，也不保存会话。每个账号都要启动一次 Claude Code（大约一秒），所以这种来源比 `live` 慢。所有账号同时查询，每个账号的超时为 20 秒，60 秒缓存照常生效。

如果访问令牌已经过期，或者 5 分钟内就会过期，查询时限会放宽到 50 秒，因为 Claude Code 会在启动时续期，续期被中途打断可能导致登录信息丢失。ccam 放弃某次查询时，会再给这样的续期 5 秒，然后用 SIGTERM 请 Claude Code 退出，Claude Code 会为已经开始的续期再等 2 秒（Windows 没有 SIGTERM，所以在 Windows 上会直接终止进程）。

登录已完全过期时，直接显示 `` login expired → `ccam login <name>` ``，不启动 Claude Code。Claude Code 把这个请求标为实验性功能，所以如果它不再响应，ccam 会显示保存的数据，`ccam doctor` 也会报告这个问题。如果 Claude Code 回答说它自己的查询失败了，ccam 会显示保存的数据，并附上 `the usage endpoint gave Claude Code no usage (it may be refusing lookups for now)`，而不会当成没有限额的套餐。

使用 `--dry-run` 时，ccam 不会启动 Claude Code（Claude Code 会写入账号文件夹），而是显示保存的数据。`usage_source` 可以设为 `live` 或 `claude`；`cache` 只能用在 `--source` 中。

### 来自另一台计算机的用量

```sh
ccam usage --json | ssh laptop ccam usage import - --hold 10m
```

如果几台计算机运行的是同一批账号，可以让其中一台为所有计算机查询用量。`ccam usage import` 从文件读取 `ccam usage --json` 的输出，用 `-` 则从标准输入读取，并按邮箱和组织匹配账号。它不会读取或发送任何登录信息。`--hold 10m` 让接收的计算机在 10 分钟内不再自己查询这些账号的用量（最长一小时），`--hold 0` 则结束这种状态。超过一小时的输出会被拒绝，接收方的计算机上由 Claude Code 报告的限额则保持不变。

## 登录过期

访问令牌的有效期只有几个小时，Claude Code 启动时会为它续期。`ccam usage` 不会替你续期，因为在 Claude Code 会话正在使用某份登录信息时续期，可能会把那个会话登出。访问令牌过期的账号会显示 ``access token expired; `ccam <name>` renews it when it starts``，如果有保存的数据，这一行显示在数据上方：用 `ccam <name>` 启动一次这个账号，Claude Code 就会为令牌续期，也可以加上 `--refresh`。[仪表盘](/features/dashboard)会像 `--refresh` 那样为过期的令牌续期。如果登录已完全过期（刷新令牌过期，或者服务器拒绝后 Claude Code 清除了它），则显示 `` login expired → `ccam login <name>` ``，需要重新登录。

```sh
ccam usage --refresh
```

`--refresh` 为过期的访问令牌续期。保存在 macOS 钥匙串中的登录信息由 Claude Code 续期：ccam 会在账号的文件夹中短暂启动它，所以对正在运行的账号和导入的账号也有效，通常只需几秒（最多 50 秒）。其他登录信息由 ccam 自己续期，但只针对没有正在运行 Claude Code 会话的账号，不管会话是怎么启动的，也从不用于导入的 `~/.claude`；这最多可能需要 30 秒（[令牌续期](#renewing-tokens)）。它会改写登录令牌，所以不能和 `--dry-run` 一起用：`--dry-run cannot be combined with --refresh, which rewrites login tokens`。

## 在状态栏中显示用量

```sh
ccam statusline install
```

之后 Claude Code 会在状态栏中显示账号名和用量，例如：

```text
[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h
```

每个窗口有一条 8 格的进度条（按八分之一格填充），后面是百分比，以及 `↻` 之后距离重置还剩多久（`42m`、`1h52m`、`4d3h`）。进度条和百分比在 70% 以下为绿色，70% 起为黄色，90% 起为红色；设置了 `NO_COLOR` 时没有颜色。`Fable` 是账号的 Fable 每周限额，取自 ccam 已为这个账号保存的数据（状态栏从不查询用量接口），只有在这些数据里有它、并且它的重置时间还没过时才会显示。这些数据超过一小时时，ccam 会把它调暗，除非[用量限制记录](#the-limit-record)把它固定在 100%；设置了 `NO_COLOR` 时仍会调暗，免得旧数字看起来像是最新的。用量达到 90% 起，这一行还会建议 `→ ccam next --auto --continue`，除非它包装的是你自己的状态栏命令。如果账号已经有状态栏命令，ccam 会保留它，并在前面加上账号名。状态栏还会保存自己的数据，用量接口没有响应时，`ccam usage` 会用这些数据（[状态栏收集器](#the-status-line-collector)）。

`ccam statusline install` 没有选项。它把 `ccam statusline` 命令写入每个账号的 `settings.json`。这个命令从标准输入读取 Claude Code 的状态栏 JSON，它唯一的选项是 `--wrap <command>`：指定一条现有的状态栏命令，在它输出的第一行前面加上账号名。两个命令都不接受 `--dry-run`，并显示 `` --dry-run is not supported by `ccam statusline`; nothing was changed ``。

## Token 和费用：`ccam ccusage`

`ccam usage` 显示账号各项限额用了多少，[ccusage](https://ccusage.com) 统计的则是 Claude Code 对话日志中的 token 数和估算费用。单独运行时，它只在 `~/.claude` 和 `~/.config/claude`（或 `CLAUDE_CONFIG_DIR` 指定的文件夹）中查找 Claude Code 的日志，所以在 ccam 的账号中，它只能看到在 `~/.claude` 原地导入的那一个。`ccam ccusage` 运行它时，会把 `CLAUDE_CONFIG_DIR` 设为所有有对话的账号的文件夹，这样一份报告就能涵盖全部账号：

```sh
ccam ccusage
ccam ccusage daily --breakdown
ccam ccusage claude monthly --json
```

只运行 `ccam ccusage` 会输出 ccusage 汇总所有账号的每日报告。ccam 先读取自己的选项，从第一个不属于它的参数开始，所有内容都按你输入的原样传给 ccusage：`daily --breakdown` 会加上每个模型的费用，`claude monthly --json` 只统计 Claude Code，按月以 JSON 输出。`ccam ccusage -- --help` 显示 ccusage 自己的帮助。ccam 唯一可能改动的参数是 `--config`，用于 `bun x` 和 `npx`（见下文）。

```sh
ccam ccusage -a work blocks --active
ccam ccusage -a work,side weekly
```

`-a`（`--account`）把报告限定在你指定的账号上，可以用名称或编号，用逗号分隔，或者重复使用这个选项。`blocks --active` 显示当前的 5 小时区块，而每个账号都有自己的区块，所以用它时请只指定一个账号。

如果 `PATH` 中有 Bun，ccam 会运行 `bun x --bun ccusage`：Bun 运行你安装的 `ccusage`，或者从 npm 获取它，全程不启动 Node.js。没有 Bun 时，如果装了 `ccusage`，ccam 就运行它，否则运行 `npx ccusage@latest`，由它获取 ccusage。Bun 和 `npx` 在 ccam 自己的文件夹（`~/.local/state/ccam/ccusage`）中启动，而不是在你当前所在的文件夹，所以那里的项目无法借助自己的 `node_modules/.bin`、`package.json` 中的 `bin` 或 `.npmrc` 中的 registry 来左右实际运行的程序。`ccam --dry-run ccusage` 不运行命令，只打印将要运行的命令，其中包括进入这个文件夹的 `cd`。三者都不可用时，ccam 会提示你安装 Node.js、Bun 或 ccusage。在 Linux 和 macOS 上，ccusage 会取代 ccam 进程；在 Windows 上，ccam 会等它结束，并以它的退出码退出。在 WSL 中，ccam 会跳过 Windows 驱动器上的 `ccusage`、`bun` 或 `npx`，因为它们会作为 Windows 程序运行，访问不到账号文件夹；如果 WSL 中排在前面的是 Windows 的 `ccusage`，ccam 会启动安装在 Linux 中的那个，或者让 Bun 获取一个。

- 报告涵盖文件夹中有对话（即有 `projects` 文件夹）的账号。几个账号通过组共享的对话只计一次。
- 使用 `-a` 时，如果某个账号通过组共享对话历史，整个组的对话都会计入，ccam 会说明涉及哪些账号：`ccam: work shares its conversation history with personal, so the report counts their conversations too`。
- ccusage 还会报告它找到的其他编程工具（例如 Codex），除非你指定其中一个：`ccam ccusage claude daily` 只统计 Claude Code。
- 由 ccam 运行时，ccusage 只从 `./.ccusage` 和各账号文件夹读取设置（`ccusage.json`）。用 `--config` 可以指定其他文件：`ccam ccusage daily --config ~/.config/claude/ccusage.json`。由于 Bun 和 `npx` 在 ccam 自己的文件夹中启动，如果 `./.ccusage/ccusage.json` 存在而你没有指定文件，ccam 会用 `--config` 把它传过去；相对路径的 `--config` 则改成完整路径再传。这样 ccusage 会以 ccam 的文件夹为基准解析其他相对路径（例如 `--pi-path`），所以这些路径请写完整。
- ccusage 会把路径中带逗号的文件夹当成两个文件夹，所以 ccam 会拒绝运行，并指出是哪个账号；请用 `-a` 把这个账号排除在外。
- `ccusage` 是 ccam 的命令，所以名为 ccusage 的账号要用 `ccam run ccusage` 启动；`ccam doctor` 会提示这一点。

## 每条提示词的 token 数：`ccam tokens`

```sh
ccam tokens
ccam tokens --hours 72 --limit 0
ccam tokens -a work --json
```

`ccam tokens` 根据这台计算机上的对话，统计最近 24 小时发送和接收的 token 数，先按账号汇总，再逐条列出最近的 25 条提示词。`--hours` 可以查看更早的记录，`--limit` 设置列出多少条提示词（0 表示只显示汇总），`-a` 只统计一个账号。它只显示数字、时间、模型和项目文件夹的名称，从不显示提示词或回复的文本。它不需要其他程序；要按日、周或月生成报告，请用 `ccam ccusage`。仪表盘的 [Tokens 选项卡](/features/dashboard#the-tokens-tab)按小时和按天显示 token 数，方便查看随时间的变化趋势。

`COST` 是这些 token 按 Claude API 标价折合的美元费用，逐个请求计算：输入、缓存读取、缓存写入和输出，都按回答该请求的模型的价格计费。它只是用来比较的估算值，订阅并不按它计费。金额后面的 `+` 表示其中不含 ccam 不知道价格的模型的请求，`-` 表示所有请求都是如此。价格随 ccam 一起发布，所以 `ccam update` 会带来新模型的价格。

账号共享对话历史时，ccam 以 Claude Code 写进对话的账号为准，并参考它自己对每段移动过的对话所做的记录。两者都无法确定账号的请求会列为 `?`。如果你手动以另一个账号恢复一段对话，它仍然计入这段对话最初所属的账号。

## 工作原理

### 数据从哪里来

数据有三个来源：

- Anthropic 的用量接口 `GET https://api.anthropic.com/api/oauth/usage`，用每个账号自己的登录信息调用。这个接口没有公开文档，随时可能变化；格式一变，`ccam doctor` 就会告诉你。
- Claude Code 传给状态栏命令的值，由 `ccam statusline` 保存下来。
- Claude Code 自己的查询，也就是设置了 `usage_source = "claude"` 的情况（[见上文](#usage-from-claude-code-itself)）。

ccam 同时查询所有账号，每个账号各查各的，哪个账号一返回就重绘它的各行。建立连接最多 2 秒，每个账号总共 3 秒。查询失败或没能按时响应的账号显示保存的数据，所以一个慢账号永远不会拖住其他账号。ccam 不跟随重定向，因为重定向会把令牌发到别处；每个响应最多读取 1 MB。

<!-- motion:usage-fetch -->

`personal` 和 `work` 按时响应，显示实时数据。`side` 超过了 3 秒，所以 ccam 改为显示它保存的数据。然后 ccam 为每个账号绘制一块内容，并选出最后一行给出的账号。

对单个账号，ccam 按以下顺序检查：

<!-- motion:usage-cache -->

1. 使用 `--source cache` 时，直接用保存的数据。
2. 除非设置了 `--no-cache`，否则 `~/.local/state/ccam/usage/<name>.json` 中测量时间不到 60 秒的实时结果会直接使用，并按当前时间判断：之后已经重置的时间窗口显示 0%，时间戳晚于当前时钟的文件不算新数据。所以连续运行两次 `ccam usage`，每个账号只发出一次请求。
3. ccam 从 `.credentials.json`（或 macOS 钥匙串）中读取登录信息，不做任何修改，而且只读取其中的 `claudeAiOauth` 部分。没有订阅登录时显示 `not logged in`；如果 `.claude.json` 中是 API 密钥，则显示 `no limits (API)`。刷新令牌已过期或已被 Claude Code 清除的登录信息显示 `` login expired → `ccam login <name>` ``，不再查询。
4. 过期的访问令牌不会拿来用。不加 `--refresh` 时，这个账号显示保存的数据，并附上 ``access token expired; `ccam <name>` renews it when it starts``。
5. 否则 ccam 调用用量接口。401 或 403 视为登录过期（`login expired: authentication failed (401)`），其他状态码或无法读取的响应视为错误；这两种情况都会退回到保存的数据。被 Ctrl+C 中断的查询显示 `cancelled`。429 表示接口收到了这个账号太多请求：ccam 会写入 `<name>.pause`，记下下次可以查询的时间（`Retry-After` 给出的时间，没有时为 5 分钟，最长一小时），显示保存的数据并附上 `rate limited by the usage endpoint; asking again after 15:10`，在那之前不再为这个账号调用接口，即使用了 `--no-cache` 也一样。立刻重试只会让速率限制持续更久。
6. 正常的响应会连同测量时间一起写入 `<name>.json`。

显示保存的数据时，ccam 取最新保存的查询结果（`<name>.json`，或 Claude Code 查询得到的 `<name>.claude.json`）；如果 `<name>.statusline.json` 写入得更晚，就用状态栏的 5 小时和每周窗口覆盖上去。状态栏没有各模型的时间窗口，这部分保持查询结果保存时的样子。保存之后已经重置的时间窗口显示 0%，因为旧的百分比已经不再适用。这就是示例中 `personal` 显示 `0%` 而没有重置时间的原因。

用量接口有两种响应格式。较新的格式有一个 `limits` 数组，包含 `session`（5 小时）、`weekly_all` 和 `weekly_scoped`（按模型）条目。较旧的格式有 `five_hour`、`seven_day`、`seven_day_opus` 和 `seven_day_sonnet` 对象。ccam 两种都能读取：以 `limits` 数组为准，旧对象补上它没有覆盖的部分。完全不含限额的响应会被视为格式已变，`ccam doctor` 会告诉你。

### 用量限制记录

Claude Code 因用量限制停下某一轮对话时，[ccam 插件](/docs/install#claude-code-plugin)的钩子会从对话中读出被拒绝的请求：哪个时间窗口满了（5 小时、每周、Opus、Sonnet 或 Fable），以及它什么时候重置。钩子把这些信息写入 `~/.local/state/ccam/usage/<name>.limit.json`。不管数据来自哪个来源，ccam 都会把这条记录叠加在上面：记录中的每个时间窗口在重置前都按 100% 计算，无论保存的数据多旧、多低。因此在那之前，`ccam next --auto`、`ccam pick`、`--fallback` 和 [`auto_switch`](/features/auto-switch) 都不会再选这个账号。

限额也可能在重置时间之前就解除，例如你使用了限额重置（Claude Code 中的 `/limit-reset`）。所以，如果在达到限额 5 分钟或更久之后查询用量接口（不管是 ccam 还是 Claude Code 发起的查询），结果显示这个时间窗口低于 100%，这个窗口就以查询结果为准，不再按记录计算。状态栏的数据不算。等 5 分钟，是为了避免刚被拒绝的账号因为数据还没反映出限额而再次被选中。

如果没有其他数据，账号显示的就只有这条记录（加 `-v` 时显示 `source: the usage limit Claude Code reported`）。对于无人值守的会话（`-p` 运行和后台会话），钩子不写记录，不过 `ccam agent` 会记录它自己的运行遇到的限额；组织设置的停用（例如组织的用量耗尽，或者某个组的额度为 $0）也不写记录，因为组织管理员随时可以解除。用 `ccam login` 登录另一个 Claude 账号会丢弃这条记录；删除这个文件也能清除它。

### 令牌续期

刷新令牌是轮换的：每续期一次就会得到新的刷新令牌，旧的随即失效。如果 ccam 在 Claude Code 正以同一账号运行时为登录续期，那个会话就会被登出。所以除非你加上 `--refresh`，`ccam usage` 只读取令牌，从不写入。

ccam 从不写入 macOS 钥匙串。对于钥匙串中已过期的登录信息，ccam 会在账号的文件夹中启动 Claude Code，并发送[上文](#usage-from-claude-code-itself)描述的请求：Claude Code 启动时在自己的锁之下为登录续期，所以这个账号正在运行的会话仍保持登录。随后 ccam 用续期后的令牌查询用量接口。同一份登录信息同一时间只会有一个续期在进行，其间 `ccam rename`、`remove` 和 `logout` 会拒绝执行。按 Ctrl+C 后，已经开始的续期还有 5 秒，之后 ccam 才请 Claude Code 退出。如果之后登录仍然过期，账号会显示 `token not renewed: still expired after running Claude Code`。

对于 `.credentials.json` 中的登录信息，ccam 会：

1. 拒绝用 `ccam import` 原地注册的账号，因为直接运行的 `claude` 可能在 ccam 不知情的情况下使用那份登录信息；
2. 获取锁文件 `~/.local/state/ccam/locks/profile-<name>.refresh.lock`，确保不会有两个 ccam 进程同时为同一个令牌续期；锁被占用期间，这个账号显示 `token not renewed: another ccam process is using this login right now (a refresh, rename, remove or logout)`。`ccam rename`、`remove` 和 `logout` 也会获取这个锁，续期进行期间它们会拒绝执行；
3. 拿到锁之后，如果这个账号有会话正在运行，就拒绝续期，不管会话是怎么启动的（通过 ccam、直接运行的 `claude`、IDE，或者后台会话及其背后会自行续期的守护进程）；如果另一个进程已经续期了令牌，就跳过请求；
4. 如果 Claude Code 在账号文件夹中持有它自己的续期锁（`.oauth_refresh.lock`、`<folder>.lock`），就什么也不发送：这说明 Claude Code 此刻正在为这份登录续期；
5. 把刷新令牌提交到令牌接口，最多等待 30 秒响应，这也是 Claude Code 给自己续期留的时间。请求一旦发出就不会中断，即使按 Ctrl+C 也一样：服务器可能已经轮换了刷新令牌，而新的登录信息只在它的响应里。Ctrl+C 或挂断会结束其他查询，ccam 在保存好响应后退出（按 Ctrl+C 后退出码为 130）；
6. 在 Claude Code 的写入锁（`.storage-write.lock`）下保存，并且只修改 `.credentials.json` 当时内容中的令牌字段：Claude Code 在此期间写入的内容（例如 MCP 登录）保持不变，Claude Code 在此期间续期的登录会保留，已经退出的登录也绝不会被恢复。如果响应给出了新刷新令牌的有效期，ccam 会像 Claude Code 一样把它保存为 `refreshTokenExpiresAt`。

续期没有成功时，会在账号那一行或它保存的数据上方说明原因，例如 `token not renewed: a session is running`；如果请求已经发出，但响应无法使用或保存，则显示 `login may be lost: …`，并建议你在 Claude Code 随后要求登录时运行 `ccam login <name>`。

### 状态栏收集器

Claude Code 运行状态栏命令时，会通过管道传给它一个 JSON 文档。ccam 从中读取模型名称和 `rate_limits`：

<!-- motion:usage-statusline -->

1. ccam 根据 `CCAM_PROFILE`（ccam 启动 Claude Code 时设置）确定账号；没有这个变量时，就把 `CLAUDE_CONFIG_DIR` 和各账号文件夹逐一比对。
2. ccam 读取 `rate_limits.five_hour` 和 `rate_limits.seven_day`。API 密钥账号的 JSON 中没有速率限制，会话收到第一次响应之前也没有；这时不保存任何内容。
3. ccam 写入 `~/.local/state/ccam/usage/<name>.statusline.json`。用量接口没有响应时，`ccam usage` 会用它。
4. ccam 打印 `[name] model  5h <bar> N% ↻<left>  7d <bar> N% ↻<left>`。模型未知时省略模型，某个窗口的用量未知时省略该窗口；保存的数据里有 Fable 窗口（并且它的重置时间还没过）时，`Fable <bar> N% ↻<left>` 会接在它们后面；某个窗口没有已知的、还在前方的重置时间时，省略 `↻` 部分。使用 `--wrap` 时，它会用 `sh -c` 以相同的输入运行你的命令，并按 Claude Code 显示状态栏的方式打印输出：每个非空行都打印，第一行前面加上 `[name]`。命令失败时只显示账号名。在 Windows 上，它按 Claude Code 的方式运行命令：装了 Git Bash 就用 Git Bash，否则用 PowerShell。
5. 5 小时或每周用量达到 90% 或以上、并且还有其他账号时，这一行下方的第二行会显示 `→ ccam next --auto --continue`，例如 `[work] Opus  5h ███████▌ 93% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`。被包装命令的输出不会加这个提示。

被包装的命令没有自己的时间限制：Claude Code 给状态栏命令 10 分钟，新的更新开始时会停止正在进行的运行，所以慢命令的表现和不用 ccam 时一样。Claude Code 结束 ccam 时，这个命令也会结束（在 Linux 和 macOS 上，连同它启动的所有进程）。

`ccam statusline install` 把 `statusLine` 写入每个账号的 `settings.json`，并保留这个对象的其他键，例如 `padding`、`refreshInterval` 和 `hideVimModeIndicator`。如果账号已经有状态栏命令，ccam 会把它保留为 `--wrap '<old command>'`；在 Windows 上则是 `--wrap-base64 <base64>`，这样在两种 shell 中都不用加引号。如果状态栏命令本来就在运行 ccam（路径不同，或者是旧版本写入的带引号写法），ccam 会直接替换它，而不是再包一层，并保留它所包装的命令。

在 Windows 上，ccam 的路径用正斜杠书写，主文件夹写成 `~`（`~/.local/bin/ccam.exe statusline`），Git Bash 和 PowerShell 都能识别。需要加引号的路径会按 Claude Code 所用的 shell 完整写出：Git Bash 用 `'…'`，PowerShell 用 `& '…'`。通过组共享的 `settings.json` 只经由它的链接写入一次，组里的每个账号都会得到。再次运行时，对已经在用 ccam 的文件会打印 `(already set)`。

## 安全性与边界情况

- 除非加上 `--refresh`，否则 `ccam usage` 从不修改令牌文件。访问令牌过期时，用 `ccam <name>` 运行一次这个账号，Claude Code 就会续期。登录完全过期时，需要运行 `ccam login <name>`。
- `--refresh` 从不触碰正在运行的账号（即使 Claude Code 不是通过 ccam 启动的）或导入账号的登录文件，钥匙串中的登录信息则交给 Claude Code。续期被拒绝时，显示保存的数据和原因（`token not renewed: …`）。
- 用量接口没有公开文档，随时可能变化。即使它变了，你仍能看到保存的数据，`ccam doctor` 也会报告格式变化。
- 既没有保存的数据，也没有收到响应时，账号那一行会显示 `lookup failed:` 和原因，例如使用 `--source cache` 时的 `no saved usage`。
- 缓存文件只保存百分比和重置时间，从不保存令牌。

## 相关内容

- [ccam 如何选择账号](/docs/account-selection)
- [达到用量限制后继续工作](/features/next)
- [达到用量限制时自动切换账号](/features/auto-switch)
- [Claude Code 达到用量限制时怎么办](/guides/usage-limit-workflow)
- [命令参考](/docs/commands)
