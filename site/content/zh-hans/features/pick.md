---
title: "为脚本选择账号"
description: "ccam pick 为脚本输出余量最多的账号，让同时启动的任务分到不同的账号，并在没有账号有余量时以 75 退出。"
updated: 2026-12-26
order: 13
translation: machine
sourceHash: "7a4df80bbca1"
---

`ccam pick` 输出已登录账号中余量最多的那个账号的名称，让脚本用它启动 Claude Code。只要有足够多的账号还有余量，同时启动的任务就会各自分到不同的账号，所以一批 `claude -p` 任务会分散到你的各个账号上，而不是耗尽其中一个。

## 用法

### 用选出的账号启动任务

```sh
ccam "$(ccam pick)" -p "fix the failing tests"
```

`ccam pick` 只输出账号名，所以 `ccam "$(ccam pick)"` 会以那个账号启动 Claude Code。退出码：在标准输出上给出名称时为 `0`；没有账号有余量或没有任何账号登录时为 `75`（`EX_TEMPFAIL`）；其他错误（例如选项写错）为 `1`。在脚本中检查 `75`，或者用 `--wait` 让任务等待（见下文）。

**Team 和 Enterprise 席位。** 自动选择账号（`ccam next`、`--fallback`、`ccam pick`、`ccam agent`、仪表盘中的 `n`，以及开启后的 [`auto_switch`](/features/auto-switch)）也会在同一个 Claude Team 或 Enterprise 组织的席位之间切换，这可能违反 Anthropic 的条款。依赖这项功能之前，请先阅读[常见问题](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)，并向你所在的组织和 Anthropic 确认。

### 分散并行任务

```sh
for task in parse lint docs; do
  ccam "$(ccam pick)" -p "do the $task task" > "$task.json" &
done; wait
```

每次 `ccam pick` 都会把它的选择记住 2 分钟；只要其他账号还有余量，下一次挑选就会避开这个账号。因此，有三个账号有余量时，上面的三个任务会在三个不同的账号上启动（[工作原理](#how-it-works)）。

### 查看选中某个账号的原因

```sh
ccam pick --json
```

`--json` 输出账号、它的 5 小时和每周用量、这些数据的来源，以及选中它的原因：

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

### 调整选择方式

```sh
ccam pick --model opus
ccam pick --max-usage 80 --strategy expiring
ccam pick --strategy balance
ccam pick --cross-org
```

- `--model <model>`：同时计入这个模型的每周窗口，例如 `opus`，这样已经用完 Opus 额度的账号就不会被挑去跑 Opus 任务。
- `--max-usage <1-100>`：用量低于这个值的账号优先。不指定时使用 `auto_max_usage`，没有设置则为 100。
- `--strategy headroom|expiring|expiring-weekly|balance`：`headroom` 在 5 小时用量与最低值相差不超过 3 个百分点的账号中选每周用量最少的，`expiring` 选 5 小时窗口最早重置的，`expiring-weekly` 选每周窗口最早重置的，`balance` 选平均每天剩余每周额度最多的（正在运行的会话较少的账号优先）。不指定时使用 `auto_strategy`，没有设置则为 `headroom`。
- `--cross-org`：也从其他组织的账号中选择。不指定时由 `cross_org` 决定；除非你设置了它，否则是关闭的。

`ccam --dry-run pick` 以同样的方式选择，但不记录这次挑选，所以下一次挑选可能会选中同一个账号。

### 没有账号有余量时

```sh
ccam pick --wait=2h
ccam --fallback "$(ccam pick)" -p "…"
```

`--wait` 会等第一个账号重置，而不是以退出码 75 退出；最多等待 5 小时，或者你指定的时长。值要写在 `=` 之后：`--wait 30m` 会被拒绝，并提示 `--wait takes its value after '=': --wait=30m`。

如果账号在任务进行中达到限额，在账号名之前加上 `--fallback`，就会以另一个账号重新运行这个任务（[达到限额时重新运行](/features/next#run-again-at-the-limit)）。

## 工作原理

1. ccam 列出已登录的账号，范围限于在这个文件夹中启动时会用的那个账号所属的组织（见[组织](/docs/account-selection#staying-in-one-organization)）；API 密钥账号和 Console 登录没有限额，不在其中。与那个账号登录同一个 Claude 账号的文件夹也会排除在外。
2. 获取一个锁（`~/.local/state/ccam/picks.lock`），让同时运行的挑选依次进行。
3. 像 `ccam usage` 一样同时查询每个账号的用量，并使用 60 秒缓存。Claude Code 报告已满的窗口在重置前按 100% 计算（[用量限制记录](/features/usage#the-limit-record)），所以刚达到限额的账号即使保存的数据还显示有余量，也会排除在外。
4. 先排除最近 2 分钟内挑选过的账号，无论是 `ccam pick`、`ccam agent` 挑选的，还是 [`auto_switch`](/features/auto-switch) 把会话移过去的（`~/.local/state/ccam/picks/<name>`；时间戳在未来的挑选不算），再按 `ccam next --auto` 的[选择规则](/docs/account-selection#choosing-by-usage)在其余账号中挑选：优先选低于 `auto_max_usage` 的账号，按策略选择，从不选用量已达 100% 的账号。如果因此跳过了规则本来会选的账号，`--json` 的 `reason` 会说明这一点：`30% of its 5 hours used; work was picked a moment ago`。
5. 如果每个有余量的账号最近都被挑选过，后续任务会分到每个任务能分得余量最多的账号：ccam 用账号的余量（以 `auto_max_usage` 为上限）除以最近 2 分钟内分到该账号的任务数（包括新任务）。当余量分别为 80、80 和 40 个百分点时，十个任务按 4、4、2 分配。
6. 记录这次挑选并释放锁，然后输出账号名。

之所以要记住 2 分钟，是因为新任务的用量要过一会儿才会反映在数据中：没有它，同时启动的五个任务都会把同一个账号看作余量最多的账号。

## 安全性与边界情况

- `ccam pick` 只读取用量并写入挑选时间；除了 `ccam usage` 本身会做的之外，它从不续期或读取令牌。
- 挑选并不会预留账号。2 分钟之后，两个脚本仍可能在同一个账号上启动；这个账号达到限额时，可以用 `--fallback` 补救。
- 用 `--wait` 等待时不持有锁，所以其他挑选在此期间照常进行。
- `ccam pick` 不会直接返回用 [`ccam folder`](/features/folder) 为文件夹设置的账号：它按用量选择，文件夹的账号只用来确定应该留在哪个组织。

## 相关内容

- [ccam 如何选择账号](/docs/account-selection)
- [达到限额时重新运行](/features/next#run-again-at-the-limit)
- [用其他账号运行子代理](/features/agent)
- [所有账号的用量](/features/usage)
- [API 密钥账号](/features/api)
