---
title: "用其他账号运行子代理"
description: "ccam agent 以你的另一个账号运行 Claude Code 任务的一部分，并返回 Claude 的回复，让一个长任务能用上多个账号的用量。"
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "9e994d2f3275"
---

Claude Code 自带的子代理和启动它们的会话使用同一个账号，消耗的也是这个账号的用量。`ccam agent "<task>"` 则在同一个文件夹中，以你的另一个账号用 `claude -p` 运行任务，并输出 Claude 的最后一条回复。从 Claude Code 会话中调用时，它就像一个消耗其他账号用量的子代理。这样，一个长任务在会话自己的账号本该耗尽用量之后，仍能继续进行。在 [herdr 或 Herdr 应用](/guides/herdr)中，它还可以改在单独的窗格或终端里运行，你可以在那里看着它工作，并回答它的权限提示（[在 herdr 中](#in-herdr)）。

## 用法

Claude Code 通过它的 Bash 工具运行这个命令。装好 [ccam 插件](/docs/install#claude-code-plugin)后，直接用平常的话提要求就行，例如“这个任务的各个部分用我的其他账号来做”，也可以把这句话写进 CLAUDE.md。插件的技能会告诉 Claude Code：在后台启动每个代理，把任务写得能独立看懂，并给修改文件的代理分配各自的部分或各自的 git worktree。

### 给代理分配任务

```sh
ccam agent "find why TestParse fails and fix it; reply with what you changed"
ccam agent --json < task.md
```

`ccam agent "<task>"` 在当前文件夹中以另一个账号用 `claude -p` 运行任务，并等它完成。选项后面的所有词会合并成一个任务；如果没有，ccam 就像第二行那样从标准输入读取任务。Claude 的最后一条回复写到标准输出；以 `ccam:` 开头的行写到标准错误，说明所用的账号和会话：

```console
$ ccam agent "summarize what internal/usage does"
ccam: agent runs as work (12% of its 5 hours used); session 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
internal/usage looks up the 5-hour and weekly usage of every account …
ccam: agent finished as work; follow up with: ccam agent --resume 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

`--json` 则改为输出 `{account, session_id, result, is_error, accounts}`，其中 `accounts` 列出任务运行时用过的所有账号。

退出码：claude 自己的退出码（代理完成时为 `0`）；除调用方以外没有账号还有余量时（使用 `--pane` 时，是完全没有账号有余量时）为 `75`（`EX_TEMPFAIL`）；其他错误（例如代理试图再启动一个代理）为 `1`。

**Team 和 Enterprise 席位。** `ccam agent` 会自行选择账号。在同一个 Claude Team 或 Enterprise 组织内，它会在另一个席位上运行任务，这可能违反 Anthropic 的条款。依赖这项功能之前，请先阅读[常见问题](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)，并向你所在的组织和 Anthropic 确认。

### 选择模型

```sh
ccam agent --model opus -- "-v breaks the parser: find out why"
```

`--model` 设置代理使用的模型，选择账号时也会把这个模型的每周窗口考虑进去。不加这个选项时，代理使用账号的默认模型。如果任务以 `-` 开头，请把它放在 `--` 后面，免得 ccam 把它当成选项。

### 追加任务

```sh
ccam agent --resume 7f3c9a2e-… "now add a test for it"
```

`--resume <id>` 用一个后续任务继续之前某个代理的对话。id 就是代理第一行和最后一行 `ccam:` 输出里给出的会话 ID。ccam 会在代理原来运行的文件夹中运行后续任务：原来的账号还有余量就用它，否则换另一个账号（[工作原理](#how-it-works)第 5 步）。

### 更改运行任务的账号

```sh
ccam agent --strategy expiring "…"
ccam agent --wait=1h "…"
```

`ccam agent` 选择账号的方式和 [`ccam pick`](/features/pick) 相同，选项也一样：

- `--max-usage <1-100>`：用量低于这个值的账号优先。不加这个选项时，使用 `auto_max_usage`，没有设置则为 100。
- `--strategy headroom|expiring|expiring-weekly|balance`：[选择规则](/docs/account-selection#choosing-by-usage)。不加这个选项时，使用 `auto_strategy`，没有设置则为 `headroom`。
- `--cross-org`：也可以用其他组织的账号运行。不加这个选项时，由 `cross_org` 决定，你没有设置时它是关闭的。
- `--wait[=<duration>]`：没有账号还有余量时，等最先重置的账号恢复，而不是以退出码 75 退出；最多等 5 小时，或者像第二行那样在 `=` 后面指定时长。

### 预览选择结果

```sh
ccam --dry-run agent "…"
```

`--dry-run` 打印 ccam 会选择的账号和将要运行的命令，但不实际运行。

### 在其他账号上运行整份计划

ccam 插件的技能 `/ccam:agent-driven-development` 运行实现计划的方式和 superpowers 的 subagent-driven development 一样：每个任务有一个实现者，每个任务之后有一次审查，最后还有一次全面审查。不同的是，它用 `ccam agent` 启动其中的每一个，于是这份计划的用量分散到你的其他账号上，而不是落在会话自己的账号上。要修复审查发现的问题时，它用 `--resume` 继续同一个代理，代理因此保留着自己的对话。没有账号还有余量时（退出码 75），这一项工作改由会话自己的子代理完成。插件的安装方式见 [Claude Code 插件](/docs/install#claude-code-plugin)；已经装过的话，[更新插件](/docs/skills#3-update-or-remove)即可。

### 查看代理

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

`ccam agent --list` 按从新到旧的顺序列出最近 24 小时内的代理，以及仍在运行的代理（不论多久之前启动）：显示账号、状态、启动时间和任务。任务取自你给出的任务的第一行，最多 80 个字符。

```console
$ ccam agent --list
Account  State               Started  Task
work     running pane w1:p4  3m ago   Task 4: add the --list flag to ccam agent
work     running             8m ago   Review task 3: spec compliance and code quality
side     moved               12m ago  Review task 3: spec compliance and code quality → work
side     done                42m ago  Task 3: record the title and the caller session
work     failed              1h ago   Task 2: print the agent state in a table
```

状态有：

- `starting`：用 `--pane` 启动的代理正在窗格中打开它的 Claude Code，还没有开始处理任务。
- `running`：代理正在工作。herdr 窗格或 Herdr 应用终端中的代理会在状态后面显示 `pane <id>`，如上面的第一行。
- `waiting`：它的账号达到了用量限制，也没有其他账号还有余量，所以在等某个账号重置（`--wait`）。
- `done`：已完成。
- `failed`：以错误结束，或者没有账号可以继续运行。
- `moved`：它的账号达到了用量限制，对话改由另一个账号继续。任务列以 `→ <account>` 结尾，继续运行的那次是单独的一行，就像上面的第二个 `work` 行。
- `stopped`：运行被中断，或者它的 `ccam agent` 被杀掉了。

`--session <id>` 把列表限制为那个 Claude Code 会话启动的代理（不论多久之前），可以多次指定；`$CLAUDE_CODE_SESSION_ID` 是运行这条命令的会话的 id。没有代理时，它会打印 `No agents for this session.`；不加 `--session` 时打印 `No agents in the last 24 hours.` `--json` 输出一个对象列表（没有代理时是 `[]`），键为 `session_id`、`account`、`caller`、`caller_session`、`title`、`cwd`、`state`、`moved_to`、`follows`、`pane`、`started_at` 和 `ended_at`（代理运行或等待时，或被杀掉时，最后一项为空）。`follows` 是这次运行所接续的那次运行的会话 id：要么是它在用量限制处接着往下做的那次运行，要么是 `--resume` 指定的那次；第一次运行时它为空。`pane` 是用 `--pane` 启动的代理所在的 herdr 窗格或 Herdr 应用终端，其他情况下为空：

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

在 Claude Code 中，`ccam-agents` 插件会在对话旁边的窗格里显示这个会话的这份列表，排成一棵树，其中也有 Claude Code 自己的子代理，接续另一次运行的那次运行挂在它的下面；状态栏则显示正在运行的代理数量；参见 [Agents 窗格](/docs/install#agents-pane)。

## 在 herdr 中

[herdr](https://github.com/ogulcancelik/herdr) 是面向编程代理的终端复用器，Herdr 应用是用来运行它们的桌面应用（[在 ccam 中使用 herdr 和 Herdr 应用](/guides/herdr)）。在 herdr 窗格或 Herdr 应用终端里的 Claude Code 会话中，`--pane` 会让代理作为交互式的 Claude Code 在你旁边的新窗格中运行（在 Herdr 应用中，是你的会话下方的辅助终端），这样你可以看着它工作，并回答它的权限提示：

```sh
ccam agent --pane "review the parser change; reply with what is wrong"
ccam agent --pane --json < task.md
```

新窗格打开时不会抢走焦点，herdr 的侧边栏把它命名为 `claude · <account> · agent`；这不需要 [ccam-herdr 插件](/guides/herdr)。同一个会话再启动的代理会堆叠在最新打开的代理窗格下面，所以你自己的窗格只会变窄一次。在 Herdr 应用中，侧边栏把代理显示为以账号命名的辅助行，点击这一行就能看着它工作。标准错误中的几行会指明窗格：

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as side in herdr pane w1:p4; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in pane w1:p4 is waiting for you
The change drops the last token of every line …
ccam: agent finished as side; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

第二行在代理因权限提示而停下时出现，第三行是代理的最后一条回复。在 Herdr 应用中，前两行指明的是终端而不是窗格。

- **账号。** ccam 选择账号的方式和 [`ccam pick`](/features/pick) 相同，选项也和上面一样，而且调用它的会话的账号也在候选之列。恰好选中它时，标准错误会显示 `(this session's account)`。登录到同一个 Claude 账号的其他文件夹仍然不参与，其他组织也一样，除非你指定 `--cross-org`。不加 `--pane` 时，`ccam agent` 仍然从不以调用它的账号运行。代理只沿用调用它的会话的权限模式和推理强度，不会更多，见[下文](#how-it-works)。
- **权限提示。** 你在窗格中回答它们。代理因某个权限提示而停下时，herdr 会显示通知 `ccam: agent on <account> needs you`，ccam 则打印 `ccam: the agent in pane <pane> is waiting for you`。Herdr 应用不显示通知，而是把该终端的选项卡标为需要你处理。调用该代理的 Claude Code 不会替你回答。
- **关于任务的问题。** 代理运行时没有 AskUserQuestion 工具，所以它会把这类问题写在回复里，回复作为结果回到调用它的会话，由该会话用 `--resume` 回答。
- **何时结束。** ccam 等代理的这一轮结束，然后结束代理的 Claude Code；在窗格里按 Esc 来中断代理不算结束，所以 ccam 会继续等它的下一条回复。窗格保持打开，显示 ccam 的一行说明代理是如何结束的，然后是代理的最后一条回复。输出和不加 `--pane` 时相同，`--json` 会多出窗格：`{account, session_id, result, is_error, accounts, pane}`。在 Herdr 应用中，代理回答之后，或在用量限制处改以另一个账号继续之后，ccam 会删除终端；运行失败或被停止后则保留终端，这样你可以在终端里看到原因。
- **追加任务。** `ccam agent --pane --resume <id> "<follow-up>"` 会在原来的窗格仍然打开、且其中的 shell 停在提示符处时，在同一个窗格里重新打开这段对话。如果你关闭了该窗格，或在其中启动了别的程序，ccam 会改在新窗格中打开。代理结束时 ccam 不会关闭 herdr 窗格。用完后用 `herdr pane close <pane>` 关闭；ccam 只处理它自己打开的窗格。Herdr 应用每次追加任务都会打开新终端。
- **达到用量限制时，** 对话会改由另一个账号继续，和不加 `--pane` 时一样：如果窗格中的 shell 已回到提示符处，就在同一个窗格中继续，否则在新窗格中继续（在 Herdr 应用中总是在新终端中继续）。用 `--wait` 等账号重置之后，对话总是在新窗格中继续，因为这期间你可能已经用过旧窗格了。
- **窗格无法启动 ccam 时（herdr）。** ccam 通过在窗格的 shell 中输入一条简短的 `ccam` 命令来启动代理，所以 `ccam` 必须在那个 shell 的 `PATH` 中。如果窗格没有启动它，ccam 会关闭为这次运行打开的窗格（`--resume` 重用的窗格保持打开），在标准错误中说明原因，并改为在后台运行任务。如果 ccam 已在窗格中启动，但 herdr 不认识代理的 Claude Code，ccam 会停止它，关闭窗格，并以 `1` 退出。如果窗格中的 ccam 在 Claude Code 运行之前就失败了（例如找不到 `claude`），窗格会带着这条错误保持打开，ccam 以 `1` 退出。Herdr 应用通过完整路径启动 ccam，不经过 shell，所以在那里 ccam 不必在任何 PATH 中。它失败时的结局相同：没能启动 ccam 的终端会被删除，任务改在后台运行；ccam 或 Claude Code 失败的终端会保留下来供你查看。
- **在 herdr 之外与在 Windows 上。** 在 herdr 窗格和 Herdr 应用终端之外使用 `--pane` 会以 `2` 退出。在 Windows 上，它在后台运行代理，并在标准错误中说明，因为那里的 Claude Code 只能靠杀掉进程来结束。

装好 [ccam 插件](/docs/install#claude-code-plugin)后，只要 Claude Code 在 herdr 或 Herdr 应用中运行，它的技能和 `/ccam:agent-driven-development` 就会给它们启动的代理加上 `--pane`，并在用完后关闭它们自己打开的 herdr 窗格（Herdr 应用的终端由 ccam 自己删除）。已经装过插件的话，[更新插件](/docs/skills#3-update-or-remove)。

## 工作原理

1. **调用方不参与。** 调用 `ccam agent` 的账号（会话由 ccam 启动时，就是这个会话的账号；否则是 `CLAUDE_CONFIG_DIR` 指定的文件夹对应的账号；两者都没有时，是在当前文件夹中启动时会用的账号）从不运行代理（使用 [`--pane`](#in-herdr) 时除外）；登录到同一个 Claude 账号的其他文件夹也不会，因为它们共用限额。除非指定 `--cross-org`，代理只在调用方所在的[组织](/docs/account-selection#staying-in-one-organization)内运行。
2. **选择方式和 `ccam pick` 一样。** 用量的查询方式和 [`ccam pick`](/features/pick) 相同；只要还有余量的账号够多，相隔 2 分钟以内启动的代理会分到不同的账号。
3. **只沿用会话的权限，绝不扩大。** `claude -p` 里没有人能批准工具调用，所以代理沿用调用它的会话的权限模式和推理强度。从终端运行时，适用 Claude Code 的默认模式和你设置中的权限规则。`ccam agent` 没有任何能授予更多权限的选项。
4. **达到用量限制时，对话会接着进行。** 代理的账号达到限额时，ccam 会像[插件钩子](/features/usage#the-limit-record)那样记下这次限额，然后以余量最多的账号继续同一段对话：Claude Code 把对话复制过去（`--resume <file> --fork-session`），第一条消息是“Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.”每个账号只尝试一次。
5. **每段代理对话都有记录**，保存在 `~/.local/state/ccam/agent/<session id>.json` 中（保留 30 天）：账号、文件夹、任务标题、调用它的账号和 Claude Code 会话、状态、它所接续的会话（`follows`，在从另一次运行接着往下做时有值）、它所在的 herdr 窗格或 Herdr 应用终端（`--pane`），以及开始和结束时间。代理运行期间，它的 `ccam agent` 会在记录旁边持有一个锁文件 `<session id>.lock`；`--list` 就是靠它区分仍在运行的代理和被杀掉的代理，而不会去读代理的输出。`--resume <id>` 会在原来的文件夹中继续这段对话：原来的账号还有余量就用它，否则换另一个账号。[`ccam next --continue`](/features/next) 会跳过代理对话，所以它继续的始终是你自己的对话。

## 安全性与边界情况

- 代理不能再启动自己的代理：ccam 会给它加上 `CCAM_AGENT=1` 标记，`ccam agent` 在这样的环境中会拒绝运行。
- 停止 `ccam agent`（按 Ctrl+C、收到信号，或 Claude Code 中断这条命令）也会停止代理。使用 `--pane` 时，这会结束代理的 Claude Code，窗格或终端则保持打开。
- 代理看不到调用它的那段对话，只能看到自己的任务。
- 同时编辑相同文件的代理会覆盖彼此的修改。请给每个代理分配任务中各自的部分，或者各自的 git worktree。
- 调用方的会话移到另一个账号时（[`auto_switch`](/features/auto-switch)），它启动的代理也会随之停止。它们的对话还在：用 `--resume <id>` 可以继续。
- `agent` 是命令名，所以新账号不能叫 `agent`；已有的同名账号仍可用 `ccam run agent` 启动。

## 相关内容

- [ccam 如何选择账号](/docs/account-selection)
- [为脚本选择账号](/features/pick)
- [达到用量限制后继续工作](/features/next)
- [所有账号的后台会话](/features/agents)
