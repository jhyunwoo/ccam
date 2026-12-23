---
title: "在 ccam 中使用 herdr 和 Herdr 应用"
description: "在 herdr 和 Herdr 应用中使用 ccam：查看每个窗格或终端以哪个账号运行，重启后找回对话，并把任务交给你的其他账号。"
updated: 2026-12-23
order: 0
translation: machine
sourceHash: "068b2e3b14d8"
---

[herdr](https://github.com/ogulcancelik/herdr) 和 Herdr 应用都能把多个 Claude Code 会话放在同一个屏幕上。ccam 与这两者都能配合，所以每个会话都保留自己的账号。你能得到三样东西：

- 你能分清每个会话以哪个账号运行。
- 重启后，会话以同一个账号、在同一段对话中恢复。
- 会话可以把任务交给你的其他账号，你能在单独的窗口里看着它工作。

没有 ccam，这些都不会发生：

- 每个会话都只是 `claude`，所以你分不出账号。
- 重启后，herdr 用单纯的 `claude --resume` 重新打开会话。这条命令用的是 `~/.claude`，而不是账号的文件夹，所以找不到对话，或者对话在错误的账号下打开。
- 重启后，Herdr 应用把终端恢复成一个空的 shell。
- 交给另一个账号的任务在你看不到的地方运行。

## 你用的是哪一个

它们是两个不同的程序。

| | herdr | Herdr 应用 |
| --- | --- | --- |
| 它是什么 | 面向编程代理的终端复用器。命令是 `herdr`。 | 桌面应用。引擎是 herdr-core。命令是 `herdr-app` 和 `hc`。 |
| Claude Code 运行在 | 窗格 | 终端（一个选项卡） |
| 你在其中时 | `echo $HERDR_ENV` 输出 `1` | `echo $HC_TERMINAL_ID` 输出 `t1w` 这样的地址 |

如果 herdr 运行在 Herdr 应用的终端里，ccam 把它当作 herdr。本页把相同的步骤只写一次，并标出不同的步骤。

示例用两个账号，`c2` 和 `c3`。请换成你自己的账号名，`ccam list` 会列出它们。

## 设置

在每台运行 herdr 或 Herdr 应用的电脑上做一次，按下面的顺序进行。不在 herdr 或 Herdr 应用中的会话不受影响，也没有要打开的设置。

### 检查版本

在 shell 中运行：

```sh
ccam --version
herdr status
hc --version
```

- **ccam 0.21.0 或更高版本。** herdr 只需要 0.20.0，Herdr 应用需要 0.21.0。运行 `ccam update` 获取最新的 ccam。
- **herdr 0.9.2 或更高版本。** 更旧的 herdr 会忽略恢复命令。`herdr status` 会显示两个版本：客户端的，以及 `server:` 下正在运行的服务器的。以服务器的为准。`herdr update` 之后，在服务器重启之前两者可能不同。
- **Herdr 应用。** 本页已用 Herdr 应用 0.1.21 及其引擎 herdr-core 0.1.23 验证。`hc --version` 会输出 herdr-core 的版本。

只需看你所用的那一项。

### 确保窗格能找到 ccam

插件的钩子会运行 `ccam hook herdr`，恢复时会在窗格里的新 shell 中运行 `ccam run …`。两者都要求 `ccam` 在 herdr 或 Herdr 应用所启动的 shell 的 `PATH` 中。打开一个新窗格或终端，运行：

```sh
command -v ccam
```

它应该输出一个路径，比如 `/home/you/.local/bin/ccam`。如果什么也没有输出，请把 ccam 所在的文件夹加到 shell 启动文件（比如 `~/.zshrc` 或 `~/.bashrc`）的 `PATH` 中。安装脚本把 ccam 放在 `~/.local/bin`，`go install` 放在 `~/go/bin`。然后打开一个新窗格：已经打开的窗格仍用旧的 `PATH`。

在 Herdr 应用中，`herdr-core` 或 `hc` 也必须在这个 `PATH` 中（`command -v hc`）。herdr 不需要更多设置，因为它会告诉每个窗格它自己的 `herdr` 在哪里。

### 安装插件

用 ccam 启动一个会话，比如 `ccam c2`，然后在 Claude Code 中安装插件：

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

```sh
/plugin install ccam --marketplace jhyunwoo/ccam
```

- `ccam-herdr` 会在 herdr 的侧边栏或终端的标签中标出账号，并发送恢复命令。它在会话开始和一轮结束时运行 `ccam hook herdr`。
- `ccam` 用于把任务交给你的其他账号，在它们各自的窗口中运行（[见下文](#hand-work-to-your-other-accounts)）。它的技能会告诉 Claude Code 何时以及如何这样做。如果你只要名称和恢复，可以不装。

每个插件只需安装一次。通过组共享扩展的账号（比如 `default` 组）都会加载它们（[Claude Code 插件](/docs/install#claude-code-plugin)）。要看哪些账号加载了它们，请在 shell 中运行 `ccam ext`：

```console
$ ccam ext
Plugins
                   c2       c3       c4
  ccam-herdr@ccam  default  default  -
  ccam@ccam        default  default  -
```

`default` 这样的组名表示账号从该组加载插件，`account` 表示从它自己的文件夹加载。`-` 表示账号没有加载：启动那个账号（`ccam c4`），也在那里安装插件。`(off)` 表示插件已安装但被关闭，请在该账号的会话中用 `/plugin` 打开它。

安装插件时已经在运行的会话，可能要重新启动后才会加载它们。

### 不要用 herdr 的 Claude Code 集成

herdr 自带 Claude Code 集成（`herdr integration install claude`），请不要和 ccam 一起用。它也会重新打开窗格，所以两者都会尝试。ccam 的命令在前。但 ccam 还没上报过的窗格（比如还在等第一轮结束的窗格）会退回到 herdr 自己的 `claude --resume`，它在 `~/.claude` 下打开，可能用的是错误的账号。

这个集成是一个运行 `herdr-agent-state.sh` 的 `SessionStart` 钩子。herdr 把它写入你安装它的那个 shell 所对应的 Claude Code 文件夹。在普通 shell 中是 `~/.claude`，只有单纯的 `claude` 会读它，所以对 ccam 的会话没有影响。在 ccam 会话内的 shell 中（比如 Claude Code 自己的 Bash 工具）则是那个账号的文件夹。`ccam migrate` 也会把这个钩子随 `~/.claude/settings.json` 一起复制过来。要在你的账号中找到它：

```sh
grep -l herdr-agent-state ~/.local/share/ccam/profiles/*/settings.json
```

输出的每个文件都加载了这个集成。打开它，删除其中命令运行 `herdr-agent-state.sh` 的 `SessionStart` 条目。如果文件是通过组共享的，路径就是指向 `~/.local/share/ccam/groups/` 的链接，改动会作用于该组的每个账号。这个匹配模式涵盖 ccam 创建的账号。用 `ccam import` 登记的账号仍用它原来的文件夹，可用 `ccam list --json` 查看。

### 用 ccam 启动每个会话

打开一个窗格或终端，照常用 ccam 启动 Claude Code。在 herdr 中，用默认按键，`ctrl+b` 再按 `v` 或 `-` 可拆分窗格，`ctrl+b` 再按 `c` 可打开选项卡。

```sh
ccam c2
ccam c3 --model opus
ccam "$(ccam pick)"
```

`ccam c2` 启动 `c2` 账号。`ccam "$(ccam pick)"` 启动余量最多的账号，所以一个接一个打开的窗格会分散到你的各个账号上（[为脚本选择账号](/features/pick)）。

只有 ccam 启动的会话才有账号。单纯的 `claude` 不是 ccam 的，ccam 对它什么也不做。Herdr 应用 + 菜单中的 Claude 选项卡也属于这种情况，它启动的是单纯的 `claude`。在 Herdr 应用中，请在终端里运行 `ccam c2`，或者打开一个替你启动它的选项卡：

```sh
herdr-app do tab.new --name c2 --folder "$PWD" --argv '["ccam","c2"]'
```

这会在当前文件夹中打开一个名为 `c2` 的选项卡，并运行 `ccam c2`。如果你让 Claude Code 替你再开一个 Claude Code，ccam 插件的技能也会这样做，所以新会话有账号。

在 herdr 中，不要用 `herdr agent start --kind claude` 启动 Claude Code。它会在窗格里输入单纯的 `claude`，所以该会话没有账号，ccam 也不会为它设置侧边栏名称或恢复命令。

### 检查是否生效

在窗格或终端中启动 `ccam c2`，发送一条提示词，等它回答。

- **在 herdr 中，**窗格在侧边栏中的名称会从 `claude` 变成 `claude · c2`。
- **在 Herdr 应用中，**在那个终端里运行 `hc get $HC_TERMINAL_ID`。想从 Claude Code 的提示符运行，请先输入 `!`。输出的 `labels` 下应有 `"ccam.account":"c2"`，还应有 `"keep":true`，终端需要它才能在重启后回来（[见下文](#get-the-conversation-back-after-a-restart)）。

要在 herdr 中试一次恢复，请用 `herdr server stop` 停止它的服务器，再运行 `herdr`。这会结束每个 herdr 窗格中的所有程序，所以请在那里没有其他程序在运行时再做。窗格应以 `ccam run c2 --resume …` 在同一段对话中打开。用 `ctrl+b` 再按 `q` 分离不会停止任何程序，所以不需要恢复。herdr 会重新打开代理窗格，除非 `~/.config/herdr/config.toml` 把它关掉了：

```toml
[session]
resume_agents_on_restore = false
```

如果你有这一行，请删除。Herdr 应用会在它的引擎或电脑下次重启时恢复。

如果缺了什么，请参见[问题与解决方法](#problems-and-fixes)。

## 查看会话使用哪个账号

**在 herdr 中，**窗格在侧边栏中的名称会在几秒内从 `claude` 变成 `claude · c2`，和 ccam 写在终端标题里的文字相同。Claude Code 退出时，herdr 会去掉这个名称。

**在 Herdr 应用中，**终端会得到一个标签 `ccam.account=c2`。在终端里运行下面的命令可以查看：

```sh
hc get $HC_TERMINAL_ID
```

应用的侧边栏对你自己的会话仍然显示选项卡名称或 Claude Code 的标题，因为应用里没有供程序写入账号名称的位置。账号显示在代理的辅助行上（[见下文](#hand-work-to-your-other-accounts)）。如果会话改以另一个账号继续，比如在用量限制处，标签也会随之改变。

## 重启后找回对话

一轮结束后，ccam 会告诉 herdr 或 Herdr 应用如何重新打开这个会话。重启时，会在会话的文件夹中运行这条命令：

```console
ccam run c2 --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

对话会以 `c2` 账号打开，你回到了原来的地方。

- **在 herdr 中，**这发生在 herdr 重启时。ccam 上报过的每个窗格都会用它的命令重新打开。
- **在 Herdr 应用中，**这发生在应用的引擎重启或电脑重新启动时，而且只针对被保留的终端。被保留但 ccam 没有上报过的终端，会在它的文件夹中重新打开成一个空的 shell。没有被保留的终端不会恢复。

你在应用窗口中打开的终端会被保留。用其他方式打开的终端（比如从移动应用）可能不会。`hc get $HC_TERMINAL_ID` 会显示终端是否被保留，下面这条命令可以把它设为保留：

```sh
hc keep $HC_TERMINAL_ID
```

### 恢复会带回什么

会话会恢复成原来的样子：

- **权限模式和推理强度。** 这一轮结束时会话所处的模式（包括你用 Shift+Tab 改过的），以及它的推理强度。`default` 也会写出来，这样账号的 `permissions.defaultMode` 设置就不会让恢复的会话进入别的模式。
- **`--resume` 不会带回的启动选项。** 你启动会话时给的选项，比如 `--add-dir`、`--mcp-config`、`--settings`、`--plugin-dir`，以及工具和系统提示词相关的选项。提示词、`--worktree` 和用来选择对话的选项不会带上。共享的 MCP 服务器不需要在命令中加选项，因为 `ccam run` 会重新添加它们。
- **`--no-auto-switch`。** 用它启动的会话，恢复之后同样[留在原账号上](/features/auto-switch#keep-one-session-on-its-account)。
- **只有会话本来能进入 bypass 模式时才恢复它。** 如果会话以 `bypassPermissions` 模式启动（`--dangerously-skip-permissions` 或 `--permission-mode bypassPermissions`），或带有 `--allow-dangerously-skip-permissions`，就会恢复 bypass 模式。没有这些而启动的会话，不论对话文件怎么写，都会不带 bypass 恢复。ccam 从 Claude Code 进程自己的启动选项中读取这一点，而不是从钩子的输入、它的环境变量或对话文件中读取，因为会话里运行的命令可以伪造或修改它们。
- **Windows 上带回的内容更少。** ccam 在 Windows 上无法读取另一个进程的启动选项，所以命令只带权限模式和推理强度，不带任何启动选项，也从不带 bypass。Windows 上的 Herdr 应用只有标签，没有恢复。

ccam 构建这条命令的方式，和切换到另一个账号时（`relay`、`auto_switch`）相同，所以恢复和切换对相同的选项处理一致。如果某个选项超出了恢复命令的限制（herdr 中系统提示词里的 `'`，或者在任何一个里参数超过 64 个），命令就只保留模式、推理强度和 `--no-auto-switch`。

## 把任务交给你的其他账号

在 herdr 或 Herdr 应用中的 Claude Code 会话里，`ccam agent --pane "<task>"` 会以你的某个账号，在一个单独的窗口中把任务作为交互式 Claude Code 运行。这个账号也可以是会话自己的账号。你看着它工作，自己回答它的权限提示，它的回答会回到你的会话。

你很少需要自己输入这条命令。安装了 `ccam` 插件后，用日常的话告诉 Claude Code 就行，比如“在我的另一个账号上审查这个改动，让我看着它做”。插件的技能会让 Claude Code 在 herdr 和 Herdr 应用中都用 `--pane` 启动代理。`/ccam:agent-driven-development` 会对计划中的每个任务这样做。这不需要 `ccam-herdr` 插件。

**在 herdr 中，**代理会在你旁边的新窗格里打开，不抢走焦点。侧边栏把它命名为 `claude · c3 · agent`。它在等你时，herdr 会显示通知。代理完成后窗格保持打开，后续任务可以重用它。

**在 Herdr 应用中，**代理会在你的会话下方的辅助终端里打开。侧边栏把它显示为以账号命名的一行，即 `c3`。如果已经有同名的终端打开，这一行就是 `c3-2`。

- 点击这一行，可以查看代理在做什么，并回答它的权限提示。
- 它在等你时，应用会把它的选项卡和空间标为需要你处理。
- 它回答之后，ccam 会结束它并删除终端，所以这一行消失。你的会话会收到回答。
- 达到用量限制时，代理会在新终端里改以另一个账号继续，ccam 会删除旧终端。
- 如果运行失败或你停止了它，终端会保留，你可以用 `hc read <terminal>` 读取。
- 用 `--resume` 追加任务会打开一个新终端。

在 Herdr 应用中，你的会话会看到这几行：

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as c3 in Herdr terminal t5k; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in Herdr terminal t5k is waiting for you
The change drops the last token of every line …
ccam: agent finished as c3; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

第二行在代理因权限提示而停下时出现。在 herdr 中，这两行指明的是窗格而不是终端：`ccam: agent runs as c3 in herdr pane w1:p4; session …` 和 `ccam: the agent in pane w1:p4 is waiting for you`。

如果你让 Claude Code 启动另一个 Claude Code，它会通过 ccam 启动，而不是用 `hc run … claude`，所以代理有账号，也受 ccam 的限制。在 Herdr 应用中，ccam 只处理它自己打开的终端，从不停止或重启应用的引擎。[在 herdr 中](/features/agent#in-herdr)完整介绍了 `--pane` 的工作方式。

## 限制

- **第一轮结束之前。** Claude Code 在你发出第一条提示词之后才写入对话文件，而不存在的对话无法恢复。在此之前重启，会话不会恢复。账号标签或侧边栏名称则已经有了。
- **`/clear` 之后不久。** 新会话还没有对话文件，所以之前的恢复命令会保留到下一轮结束。其间重启会打开 `/clear` 之前的对话。
- **`claude -w` 会话。** Claude Code 把对话存放在 worktree 下，而恢复命令在会话的文件夹中运行，所以 `--resume` 可能找不到它。`--worktree` 选项不会带过去。
- **Claude Code 之前退出过的窗格（herdr）。** 在这样的窗格中启动新会话时发送的侧边栏名称，herdr 可能会丢弃。名称会在第一轮结束后显示。
- **用 `--resume` 或 `--continue` 打开的会话（herdr）。** ccam 在启动时就发送命令，但 herdr 可能还没发现 Claude Code，因而拒绝它。第一轮结束时会再发送一次。在此之前重启，窗格不会恢复。
- **较旧的 herdr。** 0.9.2 之前，herdr 会忽略恢复命令。
- **在 Herdr 应用给终端发放令牌之前创建的终端。** 这样的终端会得到标签，但 ccam 无法为它签署恢复记录。请打开新终端。
- **其他发送恢复记录的程序（Herdr 应用）。** 如果 Claude Code 或其他程序开始为同一个会话发送自己的恢复记录，以最新的一条为准。ccam 每一轮之后都会发送一条，所以最后留下的通常是 ccam 的。

以上依据 herdr 0.9.5 和 herdr-core 0.1.23 的文档和源码。两者接收上报的方式都可能改变。

## 问题与解决方法

### 每次会话开始和每一轮结束时都出现钩子错误

插件比你的 ccam 新，而你的 ccam 还不认识 `ccam hook herdr`（`ccam hook --help` 会显示你的 ccam 有哪些钩子）。运行 `ccam update`。

### 侧边栏仍显示 `claude`（herdr）

检查窗格中 `echo $HERDR_ENV` 是否输出 `1`，会话是否用 `ccam <name>` 启动（单纯的 `claude` 不是 ccam 的），以及账号是否加载了插件：`ccam ext` 会列出它。在 Claude Code 之前退出过的窗格中，名称要等第一轮结束后才出现（[限制](#limits)）。

### 终端没有 `ccam.account` 标签（Herdr 应用）

检查 `echo $HC_TERMINAL_ID` 是否输出地址，会话是否用 `ccam <name>` 启动而不是从 + 菜单的 Claude 选项卡启动，以及账号是否加载了插件（`ccam ext`）。标签需要 `herdr-core` 或 `hc` 在 Claude Code 看到的 `PATH` 中。从应用终端用 ssh 登录到的 shell 有 `HC_TERMINAL_ID`，但可能没有它们，这时 ccam 什么也不做。

### 重启后窗格以错误的账号打开，或根本没有打开（herdr）

对话还没有结束过任何一轮，或 herdr 比 0.9.2 旧，或 herdr 的配置中有 `resume_agents_on_restore = false`（[上文](#check-that-it-works)），或 herdr 自己的 Claude Code 集成重新打开了 ccam 还没上报过的窗格（[上文](#leave-out-herdr-s-claude-code-integration)）。要手动继续，请在窗格的文件夹中运行 `ccam c2 --resume`。

### 重启后终端是空的 shell，或者不见了（Herdr 应用）

空的 shell 表示对话还没有结束过任何一轮，或者终端是在应用给终端发放令牌之前创建的，或者会话不是 ccam 启动的。不见了的终端没有被保留：下次请运行 `hc keep $HC_TERMINAL_ID`（[上文](#get-the-conversation-back-after-a-restart)）。要手动继续，请在该文件夹中运行 `ccam c2 --resume`。

### 恢复的会话缺少某个选项

命令带的是 Claude Code 进程启动时用的选项。之后才设置的选项（比如用 `/add-dir` 设置的）不在其中。超出恢复命令限制的命令（见[恢复会带回什么](#what-a-restore-brings-back)）只保留模式和推理强度。

### `--pane needs herdr or the Herdr app`

不是在 herdr 或 Herdr 应用里的 Claude Code 会话中运行时，`ccam agent --pane` 会以退出码 2 退出，并给出这条消息。请在窗格或终端里启动会话。在 Herdr 应用中，`herdr-core` 或 `hc` 也必须在 `PATH` 中。

### 辅助终端一直开着（Herdr 应用）

ccam 会保留失败的代理或被你停止的代理的终端，让你能看到原因。用 `hc read t5k` 读取，看完后用 `hc rm t5k` 删除。代理回答之后，或者在用量限制处改以另一个账号继续时，ccam 会自己删除终端。

### ccam 无法在终端中启动代理（Herdr 应用）

ccam 会给出下面三种情况之一：

- `herdr-core could not start the agent in a Herdr terminal (…)` 或 `the Herdr terminal did not start ccam`。终端里什么也没有运行。ccam 会删除它打开的终端，改为在后台运行任务，就像 `ccam agent` 不加 `--pane` 时那样。
- `the agent's ccam in Herdr terminal t5k failed; see it with: hc read t5k`。ccam 在终端里启动了，但在 Claude Code 运行之前就失败了，比如找不到 `claude`。ccam 以 `1` 退出，并保留终端，终端里显示着错误。
- `herdr-core did not see the agent's Claude Code start in Herdr terminal t5k, so ccam stopped it`。ccam 以 `1` 退出，并保留终端供你查看。

## ccam 做了什么

`ccam hook herdr` 在会话开始时和每一轮结束时运行。遇到没人操作的会话（`claude -p`、后台会话）、`ccam agent` 的任务、子代理的某一轮，以及不是由 ccam 启动的会话时，它会停止。

- **在 herdr 中，**为了设置名称，它运行 `herdr pane report-metadata … --display-agent "claude · c2"`；当对话文件存在并且属于该账号时，为了设置恢复命令，它运行 `herdr pane report-agent-session … -- ccam run c2 --resume <id> …`。
- **在 Herdr 应用中，**它运行 `hc label <terminal> ccam.account=c2`，并把同一条命令的恢复记录写入 Claude Code 所在的终端。这条记录用该终端自己的令牌签名，所以应用只接受来自该终端内程序的记录。

每次调用 `herdr` 或 `hc` 限时 2 秒，任何失败都会被忽略，钩子也从不打印任何内容，所以程序缺失或很慢时，永远不会表现为钩子错误。它只设置名称、标签和恢复命令。应用显示的 Claude Code 状态（working、idle、blocked）仍由应用自己判断：ccam 从不上报它。Claude Code 退出时，两者都会忘掉恢复命令。每一轮再发送一次是无害的，被拒绝的上报也就是这样得到再试一次的机会。

## 相关内容

- [切换账号](/features/launch)
- [用其他账号运行子代理：在 herdr 中](/features/agent#in-herdr)
- [为脚本选择账号](/features/pick)
- [达到用量限制后继续工作](/features/next)
- [安装 ccam](/docs/install)
