---
title: "达到用量限制后继续工作"
description: "账号达到用量限制时，用 ccam next --continue 把对话带到另一个账号，用 /ccam:switch 交接对话，用 --fallback 重新运行 -p 任务。"
updated: 2026-12-15
order: 4
translation: machine
sourceHash: "35e434494015"
---

Claude Code 因用量限制停下时，你可以等限额重置，也可以马上换成自己的另一个账号继续。ccam 提供了四种继续的方式：

- `ccam next --continue` 以另一个账号打开当前文件夹中的上一段对话，不管两个账号是否共享对话历史（[见下文](#continue)）。只运行 `ccam next` 则以下一个账号开启新会话。
- 在 Claude Code 中，[ccam 插件](#inside-claude-code)会在会话因限额停下时通知你，`/ccam:switch` 则把对话交给另一个账号。
- 开启[自动切换](/features/auto-switch)后（Linux 和 macOS），如果 Claude Code 因限额停下了某个交互式会话，ccam 会自己把它移到别的账号。
- 对于运行 `claude -p` 的脚本，`ccam --fallback` 会以另一个账号重新运行命令（[见下文](#run-again-at-the-limit)）。

## 用法

### 切换到下一个账号

```sh
ccam next
```

`ccam next` 以下一个账号开启新的 Claude Code 会话：按编号顺序，或在 `use_priority = true` 时按[优先级](/docs/account-selection#priority)顺序，排在你上次所用账号之后的那个已登录账号。ccam 先在标准错误上以 `→ <from> → <to>` 的形式打印这次切换，再像 `ccam <name>` 一样以新账号启动 Claude Code。`<from>` 是你上次用的账号；使用 `--continue` 时，则是对话所属的账号。

**Team 和 Enterprise 席位。** 自动选择账号（`ccam next`、`--fallback`、`ccam pick`、`ccam agent`、仪表盘中的 `n`，以及开启后的 [`auto_switch`](/features/auto-switch)）也会在同一个 Claude Team 或 Enterprise 组织的席位之间切换，这可能违反 Anthropic 的条款。依赖这项功能之前，请先阅读[常见问题](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)，并向你所在的组织和 Anthropic 确认。

### 选择余量最多的账号

```sh
ccam next --auto
ccam next --auto --max-usage 80
ccam next --auto --strategy balance
```

`--auto` 像 `ccam usage` 一样同时查询所有账号的用量，选出余量最多的已登录账号，并跳过用量已达 100% 的账号（[选择方式](/docs/account-selection#choosing-by-usage)）。这时 `→` 那一行会给出选择的理由。有两个选项可以改变账号的排序方式：

- `--max-usage <1-100>`：用量低于这个值的账号优先，一个都没有时才考虑其他账号。不加这个选项时，使用 `config.toml` 中的 `auto_max_usage`，没有设置则为 100。
- `--strategy headroom|expiring|expiring-weekly|balance`：`headroom` 在 5 小时用量与最低值相差不超过 3 个百分点的账号中，选每周用量最少的；`expiring` 选 5 小时窗口最先重置的账号；`expiring-weekly` 选每周窗口最先重置的账号；`balance` 选平均每天剩余每周额度最多的账号（[各策略说明](/docs/account-selection#choosing-by-usage)）。不加这个选项时，使用 `auto_strategy`，没有设置则为 `headroom`。

```sh
ccam next --auto --cross-org
ccam next --auto --wait
```

- `--cross-org`：也从其他组织的账号中选择。不加这个选项时，ccam 只在你切换前所用账号的组织内选择，除非设置了 `cross_org = true`（[组织规则](/docs/account-selection#staying-in-one-organization)）。
- `--wait[=<duration>]`：没有账号还有余量时，等最先重置的账号恢复，而不是以退出码 75 退出。ccam 最多等 5 小时，或者等你指定的时长（`--wait=2h`）。值要写在 `=` 后面：`--wait 2h` 会被拒绝，并提示 `--wait takes its value after '=': --wait=2h`（[详情](/docs/account-selection#when-no-account-has-room)）。

这四个选项都只能和 `--auto` 一起使用。

### 继续对话

```sh
ccam next --continue
ccam next -c --auto
ccam next -c --brief
```

`--continue`（`-c`）不开新会话，而是在新账号上打开当前文件夹中的上一段对话，不管两个账号是否共享对话历史。和 `--auto` 一起使用时，对话会转到余量最多的账号。ccam 如何找到对话并把它带过去，见下文的 [`--continue`](#continue)。

`--brief` 只能和 `--continue` 一起用。新账号不恢复整段对话，而是根据 ccam 为上一段对话写的摘要开启新对话，这样就不用把整段对话重读一遍（[`--brief`](#brief)）。

### 把选项传给 Claude Code

```sh
ccam next -c --auto --dsp
ccam next -c --auto -- --model opus
```

`--dsp` 会以 `--dangerously-skip-permissions` 启动 Claude Code，效果和在 `--` 之后写这个选项一样。`ccam <name>` 会把名称后面的所有内容原样传下去，`ccam next` 则不同，它会自己解析参数。所以 Claude Code 的其他选项（例如 `--model`）要放在 `--` 之后，ccam 会把它们原样传给 `claude`；使用 `--continue` 时，`--resume` 相关参数会排在它们前面。如果没有 `--`，ccam 会以 `ccam: unknown flag: --model` 停止。

### 预览选择结果

```sh
ccam --dry-run next --auto
```

`--dry-run` 打印 `→ <from> → <to>` 和 ccam 将要运行的命令行，但不启动 Claude Code，也不记录这次启动，所以轮换顺序不会往前推。同时加上 `--continue` 时，它还会说明将继续哪一段对话：

```console
$ ccam --dry-run next --auto --continue
→ personal → work (12% of its 5 hours used, the least)
  continuing "Fix the flaky tests" (about 182k tokens); work does not share personal's history, so Claude Code copies it into work
CLAUDE_CONFIG_DIR=/home/you/.local/share/ccam/profiles/work CCAM_PROFILE=work /usr/local/bin/claude --resume /home/you/.local/share/ccam/profiles/personal/projects/-home-you-code-app/4f1c….jsonl --fork-session
```

## 工作原理

每次通过 ccam 启动，都会把时间写入 `~/.local/state/ccam/last-used/<name>`，`ccam next` 读取这些文件，就知道你上次用的是哪个账号。

1. ccam 列出登录信息可用的账号：`.credentials.json` 中（在 macOS 上是钥匙串中）有 Claude 登录，并且没有完全过期，也没有被 Claude Code 清除。使用 API 密钥的账号没有套餐限额，永远不会被选中。
2. 不加 `--auto` 时，ccam 按顺序轮流选择：从你上次所用账号的下一个开始，按编号顺序取第一个已登录的账号；`use_priority = true` 时则按优先级顺序，再按编号。使用 `--continue` 时，则从持有这段对话的账号开始，并且只在它的组织内选择，除非设置了 `cross_org = true`。
3. 使用 `--auto` 时，ccam 像 `ccam usage` 一样同时查询所有账号的用量，选出余量最多的那个；`use_priority = true` 时，只考虑仍有余量且优先级数字最小的账号。用量已达 100% 的账号、其他组织的账号（除非加了 `--cross-org`），以及登录到同一个 Claude 账号的文件夹都会排除在外。
4. 然后 ccam 完全按照 `ccam <name>` 的方式启动选中的账号：检查账号的链接，应用 MCP 共享，登记会话，再把自身替换为 Claude Code（[切换账号](/features/launch)）。

[ccam 如何选择账号](/docs/account-selection)逐步讲解了这两种规则、改变它们的设置（`auto_max_usage`、`auto_strategy`、`cross_org`、`use_priority`），以及没有账号还有余量时会怎样：ccam 以退出码 75 退出，或者在加了 `--wait` 时等待最先到来的重置。

### --continue

1. ccam 在每个账号中查找当前文件夹的上一段对话：在 `projects/<folder>/` 下的 `<session>.jsonl` 文件中（文件夹名就是解析链接后的工作文件夹路径，除字母和数字以外的字符都换成 `-`，和 Claude Code 的命名方式一致），选出提示或回复最新的那个。没有提示或回复的会话会跳过，例如只运行过 `/mcp`、`/usage` 或 `/status` 的会话，或者空文件。如果某个会话留下了交接记录（因为用量限制或 `/ccam:switch`，见下文），并且没有哪段对话在交接记录写下 2 分钟之后还有提示或回复，就改用这个会话；Claude Code 在 `/exit` 时写入的行不算在内。
2. 对话所属的账号就是你要切换离开的账号，新账号按上面的规则选出，限定在同一组织内，除非设置了 `cross_org = true`（或者和 `--auto` 一起加了 `--cross-org`）。如果有多个账号共享这份对话历史，对话归属于 `.claude.json` 表明最后运行过它的账号（`lastSessionId`），否则归属于最近使用的账号。
3. 如果新账号共享这份对话历史（同一个组文件夹），ccam 会启动 `claude --resume <session id>`，打开的正是这段对话（`--continue` 则会打开这个文件夹中最新的那段，不一定是它）。
4. 否则会启动 `claude --resume <the conversation's file> --fork-session`：Claude Code 以新的会话 ID 把整段对话复制到新账号自己的对话历史中，原对话保持不变。此后，新账号的 `--continue` 就能找到它。
5. 除非你在 `--` 之后给出了 `--agent`，ccam 还会把对话所用的代理一并传过去：取文件夹的 `.claude/settings.local.json` 或 `.claude/settings.json`，或者账号 `settings.json` 中的 `agent` 设置；都没有时，取对话中最后一行 `agent-setting` 指定的代理。Claude Code 复制对话时（第 4 步）不会恢复代理，而会以默认代理继续，所有工具都可用。如果新账号不共享旧账号的代理、插件和设置（即通过组共享同样的 `agents`、`plugins` 文件夹和 `settings.json`），ccam 会在说明这次移动的那一行之后再加一行：`work does not share personal's agents, plugins and settings, so it may not have agent "reviewer" or may define it differently: the conversation may go on without that agent's tool limits`。

ccam 会告诉你对话有多大，因为新账号在第一次回复时要把它全部重读一遍。提示缓存从不在组织之间共享，而每个个人套餐都自成一个组织，所以两个账号属于不同组织时，ccam 会加上 `prompt caches are not shared between organizations, so the first reply reads it all again`。如果旧账号登录了某些 MCP 服务器，而新账号没有，ccam 会列出它们：`work is not signed in to MCP servers that personal is signed in to: linear (sign in with /mcp there; sign-ins are not shared)`。在组中共享 `history` 就不用复制，始终只有一段对话，`/rewind` 用来恢复代码的检查点（`file-history/`）也会一起共享。

### --brief

`--continue` 会恢复整段对话，新账号在第一次回复时要全部重读。`ccam next --continue --brief` 则开启一段新对话，起点是 ccam 为旧对话写的摘要，这份摘要不借助任何模型生成：

```console
$ ccam next --auto --continue --brief
→ personal → work (12% of its 5 hours used, the least)
  starting a new conversation with ccam's summary of "Fix the flaky tests" instead of resuming it (about 182k tokens)
  summary (6k characters): /home/you/.local/state/ccam/brief/4f1c….md
```

摘要按以下顺序包含这些内容，没有内容的部分会省略：

1. 对话标题；
2. 对话记录文件的路径，Claude 需要查细节时可以去搜索；
3. 你的第一个请求（请求超过四个时）；
4. Claude Code 上次压缩对话时写的摘要；
5. 你最近的四个请求，其中的 `!` 命令和斜杠命令保留你输入时的原样；
6. Claude 的最后一次回复；
7. 待办列表；
8. Claude 最近修改的 10 个文件；
9. 这个文件夹的 `git status --short --branch`，最多 800 个字符。

待办列表最多保留 10 项：先去掉已完成的项，再去掉排在最后的步骤，这样当前步骤和接下来的几步都会保留。过长的部分会从中间截断，整份摘要控制在 16,000 个字符以内。

ccam 把摘要保存为 `~/.local/state/ccam/brief/<session>.md`，只有你自己能读；下一次使用 `--brief` 时，会删除超过 7 天的摘要。Claude Code 启动时带着一条提示，并附上提示中提到的文件：`Read @"<the summary>", the summary ccam wrote of my earlier Claude Code conversation, which is not loaded here. Then reply with one or two sentences on where the work stands, and wait for my next message.` 如果你在 `--` 之后给出了提示，它会取代最后一句（变成 `Then: <your prompt>`），`--` 之后的其他选项跟在后面。

Claude Code 的 @ 提及遇到 `"` 就结束，遇到 `#` 就截断，所以摘要路径中有这两个字符之一时，ccam 会改用相对于工作文件夹的路径来提及它；如果相对路径里也有，提示中就直接写出这个文件，由 Claude 用 Read 工具读取。由于文件在工作文件夹之外，Read 工具会先询问（在 Manual 模式下的 `-p` 运行中，Claude Code 会拒绝这次读取，Claude 只能不看摘要继续工作）。

`ccam --dry-run next --continue --brief` 只打印摘要，不保存任何内容。旧对话保持原样，新对话只知道摘要里写的内容，所以当任务本身比一路走来的每个细节更重要时，再用 `--brief`。没有 `--continue` 时，ccam 会以 `--brief works with --continue` 停止；如果读不了对话，或者对话里没有可以总结的内容，它会停止，并提示不带 `--brief` 的 `ccam next --continue` 可以完整恢复对话。[接力](#relay)和 [`auto_switch`](#auto-switch) 总是恢复整段对话。Claude Code 自己的 `--brief` 选项和它的其他选项一样，放在 `--` 之后。

## 在 Claude Code 中

[ccam 插件](/docs/install#claude-code-plugin)会添加两个钩子（需要 Claude Code 2.1.78 或更高版本）：

- 某一轮对话因用量限制停下时，它会记下这段对话，并在支持桌面通知的终端（iTerm2、WezTerm、Windows Terminal、kitty、Ghostty）中显示通知：``ccam: work hit its 5-hour limit (resets 3:45pm). `ccam next --continue` continues the conversation on another account.``

  Claude Code 视为用量限制的各种消息，它都认得：5 小时限额、每周限额、普通限额和模型限额（`You've hit your session limit`、`You've hit your limit`，以及表示模型额度用完的 `You've reached your …`），用量积分和支出上限，以及组织停用了账号的情况。

  如果 Claude Code 已把被拒绝的请求写入对话，钩子还会把已满的时间窗口记录下来，直到它重置为止（[用量限制记录](/features/usage#the-limit-record)）；组织设置的停用除外，因为组织管理员随时可以解除。服务器的短暂限流或 API 密钥的速率限制不算用量限制，钩子不会处理；无人值守的会话（`-p` 运行和后台会话）也不处理。子代理或工作流代理因用量限制停下，也算作它所在会话的停止，即使主对话只是在等它：Claude Code 会把这条被拒绝的请求写入会话 `subagents` 文件夹中这个代理自己的文件，钩子就从那里读取。多个代理同时停下时，会话只会得到一条交接记录和一条通知。

  Claude Code 2.1.234 及更高版本还会在会话中等待，等 5 小时窗口重置后自动继续；通知让你可以选择改为切换账号。开启 [`auto_switch`](/features/auto-switch) 后（Linux 和 macOS），只要另一个账号还有余量，ccam 就会替你切换。如果没有其他账号可以接手，也就是没有其他账号属于同一个 Team 或 Enterprise 组织，或者没有别的个人套餐（开启 `cross_org` 时，任何其他 Claude 账号都可以接手），通知的结尾会改为 `You have no other personal plans, so ccam cannot move this conversation.` 或 `You have no other accounts in Acme, so ccam cannot move this conversation.`。
- `/ccam:switch [account]` 会记下这段对话，并在发出任何请求之前结束这一轮：输入 `/exit`，然后运行 `ccam next --continue`，就会在你指定的账号（或下一个账号）上继续这段对话。如果会话中还没有对话，它会提示没有可继续的内容。只有你亲手输入才会运行它：从插件 0.3.2 起，Claude 无法运行 `/ccam:switch`，Claude 安排的任务（CronCreate、ScheduleWakeup 或 `.claude/scheduled_tasks.json`）会把它当作纯文本交给 Claude。

  如果你指定的账号不在对话所属的组织内（另一个 Team 或 Enterprise 组织的席位、从席位换到个人套餐或者反过来，或者任意一方是 API 密钥账号），无论 `cross_org` 怎么设置，`ccam next --continue` 都会先问你：`ccam: /ccam:switch named home, a personal plan, but this conversation is on work, a Claude Team seat in Acme. Move it to home? [y/N]`。你没有指定账号时，ccam 会自己挑一个（`cross_org = true` 时可以挑其他组织的账号），移过去之前也会同样询问：`ccam: the account picked for /ccam:switch is home, a personal plan, …`。只有回答 `y` 或 `yes` 才会移动；在 Linux 和 macOS 上，提问之前按下的键会先被丢弃。其他任何回答，或者没有终端可以提问，对话和交接记录都会保持原样：``the conversation stays on work, a Claude Team seat in Acme: it moves to home, a personal plan, only when you answer yes on a terminal. `ccam next --continue` asks again, and `ccam work --resume <session id>` continues it as work``（如果账号是 ccam 挑的，`ccam next --continue` 会重新挑选）。和自动选择一样，ccam 判断不出组织的账号可以和任何账号匹配。

交接记录保存在 `~/.local/state/ccam/handoff/<account>/<session>.json` 中，每个会话一个文件，所以同一账号的两个会话不会互相覆盖。它保留 12 小时，只在下一个会话即将启动时使用一次；启动失败时它会留着，供下次再试。它属于会话启动时所在的文件夹，即使之后在 Claude Code 的 shell 中执行过 `cd` 也不变。`ccam rename` 会更新其中的账号名；如果其中指定的账号后来被删除了，ccam 会说明这一点，然后照常选择。

### 接力

在 `config.toml` 顶部设置 `relay = true` 后，ccam 不再用 Claude Code 替换自身，而是在交互式会话旁边一直运行；执行 `/ccam:switch` 之后，它会自己继续这个会话的对话（其他会话留下的交接记录不会处理）：钩子结束 Claude Code，ccam 用这个会话的交接记录运行 `ccam next --continue`。没有指定账号时，它选余量最多的账号，并把对话所用的模型考虑在内；如果因为 `cross_org = true` 而选中了其他组织的账号，它会在移动对话之前先问上面那个问题。在 Windows 上，钩子无法结束 Claude Code：输入 `/exit`，ccam 就会继续这段对话。如果目标账号不在对话所属的组织内，钩子也不会结束 Claude Code，而是提示 `ccam: type /exit; ccam then asks whether to continue this conversation on home, a personal plan (work is a Claude Team seat in Acme).`，等你输入 `/exit` 后，ccam 再问上面那个问题。代价是每个会话多一个等待中的 ccam 进程，所以这个功能默认关闭。

接力后的会话会保留恢复对话时不会还原的内容：`--add-dir`、`--mcp-config`、工具列表、`--settings`、`--plugin-dir` 和系统提示等选项，对话的权限模式，会话的推理强度，以及对话所用的代理（参见 [`--continue`](#continue)）。`--model` 和 `--name` 由 Claude Code 自己从对话中还原。其他内容（`--worktree`、`--debug`、`--remote-control`、ccam 不认识的选项）会在 `ccam: not carried over: …` 中列出。切换时从不问共享对话历史的问题，切换期间你输入的内容会被丢弃；它唯一会问的，就是移到其他组织的账号之前的那个问题。

只有 Claude Code 是按 `/ccam:switch` 的要求结束的，接力才会继续这段对话。如果你先输入了 `/exit`，在它结束时按了 Ctrl+C，或者 ccam 收到挂断或其他信号，又或者终端已经关闭，都不会继续。这时交接记录会保留下来，之后可以用 `ccam next --continue` 继续。在旧版 ccam 的接力下启动的会话，以及无人值守的会话（`-p` 运行和后台会话），钩子不会结束它们，而是显示让你输入 `/exit` 的提示。`claude remote-control` 运行时不使用接力。

### `auto_switch`

在 `config.toml` 顶部设置 `auto_switch = true` 后（Linux 和 macOS），如果 Claude Code 因用量限制停下了一个交互式会话，而另一个同类账号还有余量，ccam 会自己完成切换：插件的钩子结束 Claude Code，ccam 像 `/ccam:switch` 之后的[接力](#relay)那样，在那个账号上继续这段对话。这个功能默认关闭，属于实验性功能，开启后可能违反[你所用套餐的条款](/features/auto-switch#anthropic-s-terms)。如何开启、什么时候会移动会话、移动的代价、它绝不会做的事以及 Anthropic 的条款怎么说，参见[达到用量限制时自动切换账号](/features/auto-switch)。

## 达到限额时重新运行

`ccam next` 用于已经停下的交互式会话。非交互式运行（脚本或定时任务中的 `claude -p`）没法等你来处理，所以在账号名之前加上 `--fallback`，就能让 ccam 替它切换：

```sh
ccam --fallback work -p "fix the failing tests" --output-format json
ccam --fallback -p "summarise" < notes.txt
ccam run --fallback work -p "review the diff"
```

像第二行那样不指定账号名时，第一次尝试以文件夹的账号或默认账号运行。`ccam run --fallback work` 是 `ccam --fallback work` 的完整写法。

```console
$ ccam --fallback personal -p "summarise" < notes.txt
ccam: personal reached its usage limit; running the command again as work
Summary: …
```

1. `--fallback` 只能和 `-p` 或 `--print` 一起使用；否则 ccam 会停止，并提示改用 `ccam next --auto --continue`。
2. 通过管道传入的标准输入只读取一次，最多 10 MiB，然后提供给每一次尝试。和 Claude Code 一样，ccam 最多等 3 秒让输入开始（使用 `--input-format stream-json` 时除外）；如果管道一直开着却不发送任何内容，这次运行就没有输入，ccam 会在标准错误中注明。
3. ccam 以子进程方式启动 `claude`，而不是用 `exec`；它先扣住标准输出，标准错误则实时传出。
4. 如果 `claude` 以 0 退出，或者因为其他原因失败，扣住的输出和退出码会原样传出。被信号结束的运行（退出码大于 128）也一样：它是被要求停止的，不会再运行。
5. 出现以下任一情况，这次失败就算作达到用量限制：Claude Code 的消息说明达到了用量限制（[钩子](#inside-claude-code)认得的任何一种用量限制消息都算，`--output-format json` 或 `stream-json` 输出中的也算）；或者账号的用量显示其 5 小时窗口、每周窗口或 `--model` 窗口已达 100%（包括用量限制记录）。
6. 这时会丢弃这次尝试的输出，以另一个已登录账号运行同一个命令：先是 `--auto` 会选的账号（[选择方式](/docs/account-selection#choosing-by-usage)），然后按编号顺序（`use_priority = true` 时先按优先级）尝试查不到用量的账号。用量已达 100% 的账号会跳过，用 API 密钥登录的账号从不尝试，每个账号最多尝试一次。
7. 如果参数中有 `-c`、`--continue`、`-r` 或 `--resume`，只尝试同一对话历史组中的账号，以确保能找到那段对话。
8. 和 `--auto` 一样，只尝试同一组织的账号（`cross_org = true` 可以取消这个限制）。

下一个账号按和 `--auto` 相同的规则选择（`auto_max_usage`、`auto_strategy`、`--model` 窗口）。没有账号可试时，ccam 会打印最后一次尝试的输出，说明已登录的账号都没有余量了，并以退出码 75 退出。如果在账号名之前加上 `--wait`（`ccam --fallback --wait=2h work -p …`），它会改为等待最先重置的账号，之后可能再把每个账号试一遍；它总会先至少等待一次，所以刚达到限额的账号不会马上又被运行。时长限制的是整次运行的总等待时间，而不是每一次等待。如果用空格隔开（`--wait 30m`），会被拒绝，提示和 `ccam next` 相同。Claude Code 参数前面的 `--` 和任何启动一样有效（`ccam --fallback work -- -p …`）。`ccam --dry-run --fallback work -p …` 会打印第一次尝试的命令。

除非开启 [`auto_switch`](/features/auto-switch)，交互式会话不会自动切换。运行 `ccam statusline install` 后，一旦 5 小时或每周用量达到 90%，状态栏就会加上 `→ ccam next --auto --continue`，除非它包装的是你自己的状态栏命令（[所有账号的用量](/features/usage)）。

## 安全性与边界情况

- 没有登录的账号永远不会被选中。如果没有其他已登录的账号，单独的 `ccam next` 会以 `no logged-in account other than <name>` 停止。
- 使用 `--continue` 但文件夹中没有对话时：`no account has a conversation in <folder> to continue`。
- 使用 `--auto` 时，如果组织规则排除了所有账号：`` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``。
- 使用 `--auto` 但没有已登录的账号时：`no logged-in account to pick`。所有账号都已用满或用量未知时：`` no account with known usage and headroom (see `ccam usage`) ``。这两种情况都以退出码 75 结束。
- `--max-usage`、`--strategy`、`--wait` 和 `--cross-org` 只能和 `--auto` 一起使用，超出 1-100 的值或未知的策略会被拒绝。
- 分叉（fork）只复制对话，不复制账号的其他状态：除非共享对话历史，原账号 `file-history/` 中的检查点不会一起带过去。
- 即使加了 `--dry-run`，`--auto` 也会发出网络请求。它只读取，从不写入令牌文件。
- 选中的账号和 `ccam <name>` 走同一条启动路径，所以检查也相同，包括这条警告：这个文件夹中已经有另一个共享同一对话历史的 Claude Code 会话在运行。
- 只有 Claude Code 真正启动时才会写入 `last-used`。`--dry-run` 不会动它，所以试运行不会推进轮换顺序。
- `--fallback` 会扣住标准输出，直到一次尝试结束，所以 `--output-format stream-json` 这类流式输出会在最后一次性到达。以流式方式发送 `stream-json` 输入、并且要等到回复才继续发送的客户端无法使用 `--fallback`。第一次尝试在达到限额之前改过的文件会保持修改后的状态；下一次尝试会从头执行这条提示。

## 相关内容

- [ccam 如何选择账号](/docs/account-selection)
- [达到用量限制时自动切换账号](/features/auto-switch)
- [所有账号的用量](/features/usage)
- [在账号之间共享](/features/share)
- [Claude Code 达到用量限制时怎么办](/guides/usage-limit-workflow)
