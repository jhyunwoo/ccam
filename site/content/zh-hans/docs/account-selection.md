---
title: "ccam 如何选择账号"
description: "不指定账号时，ccam 会按文件夹、轮流顺序或用量选出一个账号。本页说明 ccam next、--fallback、ccam pick、ccam agent 和 auto_switch 背后的规则。"
updated: 2026-12-27
order: 4
translation: machine
sourceHash: "c9b799d5ac8f"
---

如果你指定了账号，例如运行 `ccam work`，或者用 `ccwork` 这样的快捷命令，ccam 就启动那个账号。其他启动都由 ccam 按三条规则之一替你选择：看你所在的文件夹、轮流使用，或者看每个账号已经用掉了多少限额。本页说明这三条规则、哪个命令用哪条规则、可以给账号设置的优先级，以及哪些账号永远不会入选。

## 哪些命令会替你选择

| 命令 | 选择方式 | 其他组织 |
| --- | --- | --- |
| `ccam -p "…"`、`ccam run`、`ccam --dry-run` | 文件夹的账号，否则用默认账号（[见下文](#starting-without-an-account-name)） | 不涉及：账号是确定的 |
| `ccam next` | 你上次使用的账号之后的那个账号（[轮流选择](#taking-turns)） | 会选；带 `--continue` 时，只有设置了 `cross_org = true` 才会 |
| `ccam next --auto`、仪表盘中的 `n` | 余量最多的账号（[按用量选择](#choosing-by-usage)） | 只有使用 `--cross-org` 或设置 `cross_org = true` 时才会 |
| `ccam --fallback` | 你指定的账号或文件夹的账号；它达到限额时，按用量选下一个（[详情](/features/next#run-again-at-the-limit)） | 只有设置 `cross_org = true` 时才会 |
| `ccam pick` | 按用量选择，同时启动的任务会分到不同的账号（[详情](#spreading-parallel-work)） | 只有使用 `--cross-org` 或设置 `cross_org = true` 时才会 |
| `ccam agent` | 按用量选择，但从不选调用它的账号，使用 `--pane` 时除外（[在 herdr 中](/features/agent#in-herdr)） | 只有使用 `--cross-org` 或设置 `cross_org = true` 时才会 |
| [`auto_switch`](/features/auto-switch) | 按用量选择，另有更多条件（[详情](#when-auto-switch-chooses)） | 从不 |
| 设置 `relay = true` 时的 `/ccam:switch` | 你指定的账号，否则按用量选择 | 先询问你 |

**Team 和 Enterprise 席位。** 自动选择（`ccam next`、`--fallback`、`ccam pick`、`ccam agent`、仪表盘中的 `n`，以及开启后的 [`auto_switch`](/features/auto-switch)）也会在同一个 Claude Team 或 Enterprise 组织的席位之间切换，这可能违反 Anthropic 的条款。依赖这项功能之前，请先阅读[常见问题](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)，并向你所在的组织和 Anthropic 确认。

## 不指定账号名启动

不指定账号名的启动按以下顺序决定用哪个账号：

1. 用 [`ccam folder`](/features/folder) 为你所在的文件夹（或离它最近的上层文件夹）设置的账号；
2. 否则用默认账号，也就是 `ccam use` 设置的账号；
3. 如果没有默认账号，就用 `ccam list` 中编号最小的账号。

以下启动都不指定账号：`ccam -p "…"` 以及其他第一个参数是 Claude Code 选项的启动，单独运行的 `ccam run` 和 `ccam --dry-run`，以及 `ccam --fallback -p "…"` 的第一次尝试。仪表盘（单独运行 `ccam`）打开时，光标就停在这个账号上。

`ccam next` 不看文件夹。`ccam pick` 只用文件夹的账号来确定应该留在哪个组织。

## 轮流选择

单纯的 `ccam next` 按编号顺序轮流选择。每次通过 ccam 启动都会把时间写入 `~/.local/state/ccam/last-used/<name>`，所以 ccam 知道你上次用的是哪个账号。它从这个账号开始按编号往后找，到最后一个之后再绕回第一个，选中遇到的第一个已登录账号：

<!-- motion:next-rotate -->

`work` 是最近启动的，所以从它之后开始找。`side` 没有登录，跳过，于是选中 `lab`。如果 `lab` 也已退出登录，查找就会绕回到 `personal`（图中的 `% len`）。

- 轮流选择永远不会回到出发时的账号。如果没有其他已登录的账号，它会停止并显示 `no logged-in account other than <name>`。
- 它不看用量，所以可能选中已经达到限额的账号。`--auto` 可以避免这种情况。
- 使用 `--continue` 时，查找从对话所在的账号开始，并跳过其他组织的账号，除非设置了 `cross_org = true`（[见下文](#staying-in-one-organization)）。
- 试运行（`ccam --dry-run next`）不记录启动，所以不会推进轮流的顺序。
- 开启[优先级](#priority)后，先按优先级轮流，优先级相同的账号之间再按编号轮流。

## 按用量选择

`ccam next --auto`、仪表盘中的 `n`、`--fallback`、`ccam pick`、`ccam agent`、`auto_switch` 和接力都会选择余量最多的账号，也就是各项限额剩得最多的账号。ccam 会像 [`ccam usage`](/features/usage) 一样同时查询所有候选账号的用量，并根据每个账号的 5 小时窗口和每周窗口来判断。如果指定了模型（Claude Code、`ccam pick` 或 `ccam agent` 的 `--model`），还会计入这个模型自己的每周窗口（名称中含有 `opus`、`sonnet`、`haiku` 或 `fable`）。接力和 `auto_switch` 计入对话所用的模型；你自己输入 `ccam next --continue --auto` 时，如果要计入模型，请在 `--` 之后加上它（`-- --model opus`）。

ccam 把账号分成三档：

<!-- motion:next-auto -->

1. **有余量**：每个窗口都低于 `auto_max_usage`（默认 100）。策略在这些账号中选择。
2. **超出阈值**：低于 100%，但已达到或超过 `auto_max_usage`。只有在没有账号有余量时才会用到，这时由 `headroom` 策略选择。把工作分散到多个账号时，刚挑选过的账号排在最后，哪怕因此要选一个超过 `auto_max_usage` 的账号（[见下文](#spreading-parallel-work)）。
3. **已满**：某个窗口已达 100%，或者 ccam 不知道它的 5 小时用量。这类账号从不入选，只有 `--fallback` 和达到限额后继续运行的 `ccam agent` 例外：它们会把用量未知的账号放在最后尝试。

在[仪表盘](/features/dashboard)的 Settings 选项卡中选择策略，它会保存为 `config.toml` 中的 `auto_strategy`；单个命令可以用 `--strategy` 覆盖：

| 策略 | 选择 | 适合 |
| --- | --- | --- |
| `headroom`（默认） | 在 5 小时用量与最低值相差不超过 3 个百分点的账号中，选每周用量最少的那个。每周用量更少时，12% 的账号会胜过 10% 的账号，但 14% 的账号不会 | 眼下余量最多 |
| `expiring` | 5 小时窗口最早重置的账号 | 赶在 5 小时额度白白重置之前把它用掉 |
| `expiring-weekly` | 每周窗口最早重置的账号。每周重置时间未知的账号排在最后，5 小时用量用来决定并列的先后 | 赶在每周额度白白重置之前把它用掉 |
| `balance` | 到每周窗口重置为止，平均每天剩余的每周额度最多的账号；计算时，正在使用这个账号的每个 ccam 会话都算作对它的占用 | 把每周额度均匀地分摊到多个会话 |

这些数据遵循 `ccam usage` 的规则：不到 60 秒的数据会直接复用；没有响应或访问令牌已过期的账号，按它保存的数据判断。重置时间已过的已保存窗口按 0% 计算。使用默认的 `live` 来源时，每个账号的查询有 3 秒时间，选择账号时从不为登录续期；设置 `usage_source = "claude"` 时，由 Claude Code 自己查询用量（最多 20 秒，令牌即将过期时最多 50 秒），并在启动时为令牌续期。

Claude Code 拒绝过请求的窗口，在重置之前一律按 100% 计算，不管数据怎么显示：[ccam 插件](/docs/install#claude-code-plugin)会记下这次限额（[用量限制记录](/features/usage#the-limit-record)）。因此，刚达到限额的账号在重置之前不会再次入选，即使它保存的数据已经过时。只有达到限额 5 分钟或更久之后的用量查询显示这个窗口又有余量，记录才会提前失效，例如使用了限额重置（Claude Code 中的 `/limit-reset`）之后。

与轮流选择不同，如果你上次用的账号余量仍然最多，`--auto` 也可能选中它。

## 优先级

你可以告诉 ccam 先用哪些账号。给账号设置一个优先级，即 1 或更大的整数：数字越小，越先使用。只有在 `use_priority = true` 时优先级才起作用，所以关掉它不会丢失已设置的优先级。在[仪表盘](/features/dashboard)中，Accounts 选项卡上的 `p` 设置所选账号的优先级，Settings 选项卡中的 `Use priorities` 开启或关闭优先级；也可以直接编辑 `config.toml`：

```toml
use_priority = true

[[profile]]
name = "personal"
slot = 1
priority = 1   # used first

[[profile]]
name = "work"
slot = 2
priority = 2
```

- **按用量选择**：在有余量的账号（低于 100%，且已知 5 小时用量）中，只考虑优先级数字最小的那些。一个账号会一直用到已满，即使超过了 `auto_max_usage`；然后由 `auto_max_usage` 和策略，如前所述，在优先级相同的账号中选择。数字最小的账号都已满时，就用下一个数字。
- **轮流选择**：不带选项的 `ccam next` 按优先级顺序遍历账号，再按编号顺序。
- 没有优先级的账号排在所有有优先级的账号之后。
- 如果是优先级决定了选择，理由中会写明：`priority 1; 60% of its 5 hours used, the least`。
- `--fallback` 会按同样的顺序，把用量未知的账号放在最后尝试。
- 分散并行任务的规则仍然适用：最近 2 分钟内挑选过的账号排在最后，不论它的优先级是多少。

## 永远不会入选的账号

`ccam next`、`--auto`、`--fallback`、`ccam pick`、`ccam agent` 和 `auto_switch` 会排除以下账号：

- 登录信息不可用的账号：从未登录、已退出登录，或者登录已完全过期（用 `ccam login <name>` 解决）；
- 用 `ccam config set <name>.auto false` 或在仪表盘 Accounts 选项卡中按 `t` 排除的账号。`ccam <name>` 仍会启动它们，`auto_switch` 也仍会在它们自己的会话达到限额时把会话移走；
- 使用 API 密钥的账号，包括 Console 登录，因为它们没有套餐限额（[API 密钥账号](/features/api)）；
- 按用量选择时，用量已达 100% 的账号和 5 小时用量未知的账号（例外见上面的“已满”档）；
- 使用 `claude setup-token` 令牌的账号，除非你允许使用其他组织，因为 ccam 无法判断这个令牌属于谁的订阅（[Setup-token 账号](/features/api#setup-token-accounts)）；
- 对于 `ccam agent`，调用它的那个账号，使用 `--pane` 时除外（[在 herdr 中](/features/agent#in-herdr)）。

仪表盘中的 `n` 和 `ccam usage` 的最后一行只看用量数据，不检查登录，所以给出的可能是登录已过期的账号。`ccam next --auto` 会跳过这样的账号。

## 留在同一个组织内

按用量选择以及 `ccam next --continue`，都只在与你离开的账号同类的账号之间进行：同一个 Claude Team 或 Enterprise 组织的席位，或者个人套餐（Pro 和 Max）。因此，公司账号上的工作不会转到私人账号上继续，反过来也一样。“你离开的账号”在不同场合指的是：`--continue` 中对话所在的账号，`ccam next --auto` 中你上次使用的账号，`ccam pick` 中文件夹的账号，`ccam agent` 中调用它的账号，以及仪表盘中光标所在的账号。

- ccam 从每个账号的 `.claude.json` 得知它所属的组织；文件中没有写明时，就用 `ccam login` 记录的信息。ccam 判断不出组织的账号，可以与任何账号匹配。
- 登录同一个 Claude 账号的两个文件夹共用这个账号的限额，所以它们永远不会互相接替，即使设置了 `cross_org` 也一样。
- `--cross-org`，或者 `config.toml` 中的 `cross_org = true`，让 ccam 也能在其他组织中选择。`--fallback` 和仪表盘中的 `n` 只认 `cross_org = true`。
- 无论 `cross_org` 如何设置，`auto_switch` 都不会离开当前的组织。
- 在 `/ccam:switch` 之后，移到另一个组织之前总会等你回答 yes（[详情](/features/next#inside-claude-code)）。

如果这条规则导致按用量选择时没有账号可选，ccam 会明确告诉你：`` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``。

## 分散并行任务

新任务的用量要过一会儿才会反映在数据中，所以同时启动的多个任务都会把同一个账号看作余量最多的账号。`ccam pick` 和 `ccam agent` 会把每次挑选记录在 `~/.local/state/ccam/picks/<name>` 中，并把最近 2 分钟内挑选过的账号排在其他账号之后。因此，只要有足够多的账号还有余量，同时启动的任务就会分到不同的账号。如果每个有余量的账号最近都被挑选过，后续任务会按各账号剩下的余量分配，并计入最近的挑选（[工作原理](/features/pick#how-it-works)）。`auto_switch` 也以同样的方式记录它的每次移动。

挑选在锁（`~/.local/state/ccam/picks.lock`）的保护下逐个进行，所以同时启动的两个脚本能看到彼此的挑选。挑选并不会预留账号；如果某个任务遇到限额也必须完成，请给它加上 `--fallback`。`balance` 策略同样会分散会话，因为每个正在运行的会话都会计入它所用的账号。

## auto_switch 选择账号时

[`auto_switch`](/features/auto-switch) 像 `--auto` 一样按用量选择（`auto_max_usage`、`auto_strategy` 和对话所用的模型），并且只在与它离开的账号同类的账号中选择。入选的账号还必须满足以下条件：

- 已登录，而且登录可以由 Claude Code 续期；
- 没有与离开的账号登录同一个 Claude 账号；
- 不使用 API 密钥；
- 有 ccam 知道的套餐；
- 就 ccam 自己的用量查询所见，没有开启用量积分；
- 已在 Claude Code 中信任这个文件夹；
- 如果对话以某个代理运行，要与离开的账号共享代理：两边的 `agents` 和 `plugins` 文件夹以及 `settings.json` 必须各自（通过组）是同一份，或者两边都没有。

最近 2 分钟内有其他会话移入的账号排在其他账号之后。选择必须在大约 6 秒内完成；用量查询耗时更长时，会话留在原处。设置 `usage_source = "claude"` 时，`auto_switch` 只根据保存的数据做决定；这时 ccam 无法判断用量积分是否开启，就假定它们是关闭的。

## 没有账号有余量时

按用量选择找不到账号时，ccam 以退出码 75（`EX_TEMPFAIL`）退出，让脚本能把“稍后再试”和失败区分开；轮流选择则会停止并显示 `no logged-in account other than <name>`，退出码为 1。没有任何账号登录时，ccam 显示 `no logged-in account to pick`；每个账号都已用满或用量未知时，显示 `` no account with known usage and headroom (see `ccam usage`) ``。

加上 `--wait` 时，`ccam next --auto`、`ccam pick` 和 `ccam agent` 会改为等待。ccam 会一直等到第一个已满账号的窗口重置（在重置时间之后 30 秒，这时用量查询会显示新的窗口），打印 `ccam: no account has room; waiting until 15:10`，然后重新选择。如果没有账号说明何时重置，它会在 10 分钟后再看一次。单独的 `--wait` 最多等待 5 小时，`--wait=2h` 可以设定上限；值要写在 `=` 之后。如果到时仍没有账号空出来，ccam 以 75 退出。在账号名之前加上 `--wait` 时，`--fallback` 也会以同样的方式等待（[详情](/features/next#run-again-at-the-limit)）。

`auto_switch` 从不等待：没有其他账号有余量时，Claude Code 会像平常一样处理这次限额（[你会看到什么](/features/auto-switch#when-nothing-moves)）。

## 设置

对所有账号生效的设置写在 `config.toml` 的顶部，位于第一个 `[[group]]`、`[[profile]]` 或 `[[folder]]` 之上。写在其中某个表下面的设置属于那个表：ccam 每次启动都会对此发出警告，保存配置的命令也会拒绝执行，直到你把它移上去。`ccam config set <setting> <value>` 可以不打开文件就修改设置。

```toml
# ~/.config/ccam/config.toml
auto_max_usage = 80        # keep 20% of each account for interactive work
auto_max_weekly = 97       # a line of its own for the weekly windows
auto_strategy = "expiring" # or "headroom" (the default), "expiring-weekly" or "balance"
cross_org = false          # true: --auto, pick and agent may choose in other organizations
use_priority = true        # each account's priority = N counts (lower first)
```

| 设置 | 用于单个命令 | 默认值 |
| --- | --- | --- |
| `auto_max_usage` | `--max-usage <1-100>` | 100 |
| `auto_max_weekly` | 无 | 无：`auto_max_usage` 对每个窗口都适用 |
| 账号的 `max_usage` | `--max-usage <1-100>` | 无：按 `auto_max_usage` 计算 |
| 账号的 `auto` | 无 | `true` |
| `auto_strategy` | `--strategy headroom\|expiring\|expiring-weekly\|balance`，或仪表盘的 Settings 选项卡 | `headroom` |
| `cross_org` | `--cross-org` | `false` |
| `use_priority` | 无 | `false` |

## 相关内容

- [达到用量限制后继续工作](/features/next)
- [达到用量限制时自动切换账号](/features/auto-switch)
- [所有账号的用量](/features/usage)
- [为脚本选择账号](/features/pick)
- [用其他账号运行子代理](/features/agent)
