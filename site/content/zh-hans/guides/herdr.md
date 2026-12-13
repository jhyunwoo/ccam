---
title: "在 ccam 中使用 herdr"
description: "查看每个 herdr 窗格以哪个 ccam 账号运行，并借助 ccam-herdr 插件，在 herdr 重新启动后以同一账号重新打开窗格中的对话。"
updated: 2026-12-14
order: 5
translation: machine
sourceHash: "981c7e79e4f9"
---

[herdr](https://github.com/ogulcancelik/herdr) 是面向编程代理的终端复用器。如果你在多个 herdr 窗格中运行 Claude Code，每个窗格用不同的 ccam 账号，不加处理会出现两个问题。一是侧边栏把每个窗格都显示为 `claude`，看不出窗格用的是哪个账号。二是 herdr 装了它自带的 Claude Code 集成后，重新启动时会用普通的 `claude --resume <id>` 重新打开每个窗格；这条命令用的是 `~/.claude` 而不是账号的文件夹，所以找不到对话，或者对话在错误的账号下打开。

`ccam-herdr` 插件解决这两个问题。它会告诉 herdr 每个窗格以哪个账号运行（侧边栏显示 `claude · work`），以及以该账号重新打开对话的命令。

## 设置

你需要 herdr 0.9.2 或更高版本（它接受程序发来的恢复命令），以及包含 `ccam hook herdr` 的 ccam 发布版本（0.20.0 或更高版本）。运行 `ccam update` 获取最新的 ccam，然后在 Claude Code 中安装插件：

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

插件添加了 `SessionStart` 和 `Stop` 的钩子，它们运行 `ccam hook herdr`，所以 Claude Code 看到的 `PATH` 中必须有 `ccam`。只需安装一次：通过组共享扩展的账号（比如 `default` 组）都会加载它，`ccam ext` 会显示是哪些账号（[Claude Code 插件](/docs/install#claude-code-plugin)）。其他都不用改：没有要打开的设置，不在 herdr 窗格中的会话也不受影响。

## 在窗格中启动会话

在 herdr 窗格中照常运行 ccam：

```sh
ccam work
ccam side --model opus
ccam "$(ccam pick)"
```

`ccam work` 启动 `work` 账号。`ccam "$(ccam pick)"` 启动余量最多的账号，所以一个接一个打开的窗格会分散到你的各个账号上（[为脚本选择账号](/features/pick)）。几秒钟内，窗格在 herdr 侧边栏中的名称就会从 `claude` 变成 `claude · work`，和 ccam 写在终端标题里的文字相同。Claude Code 退出时，herdr 会去掉这个名称。

## 恢复会带回什么

一轮对话结束后，herdr 就知道怎么重新打开窗格。重新启动 herdr 时，它会在窗格的文件夹（即这段对话所属的文件夹）中运行这条命令：

```console
ccam run work --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

对话会以 `work` 账号打开，会话也恢复成原来的样子：

- **权限模式和推理强度。** 这一轮结束时会话所处的模式（包括你用 Shift+Tab 改过的），以及它的推理强度。`default` 也会写出来，这样账号的 `permissions.defaultMode` 设置就不会让恢复的会话进入别的模式。
- **`--resume` 不会带回的启动选项。** 你启动会话时给的选项，比如 `--add-dir`、`--mcp-config`、`--settings`、`--plugin-dir`，以及工具和系统提示词相关的选项。提示词、`--worktree` 和用来选择对话的选项不会带上。共享的 MCP 服务器不需要在命令中加选项，因为 `ccam run` 会重新添加它们。
- **只有会话本来能进入 bypass 模式时才恢复它。** 如果会话以 `bypassPermissions` 模式启动（`--dangerously-skip-permissions` 或 `--permission-mode bypassPermissions`），或带有 `--allow-dangerously-skip-permissions`，就会恢复 bypass 模式。没有这些而启动的会话，不论对话文件怎么写，都会不带 bypass 恢复。ccam 从 Claude Code 进程自己的启动选项中读取这一点，而不是从钩子的输入、它的环境变量或对话文件中读取，因为会话里运行的命令可以伪造或修改它们。
- **Windows 上带回的内容更少。** ccam 在 Windows 上无法读取另一个进程的启动选项，所以命令只带权限模式和推理强度，不带任何启动选项，也从不带 bypass。

ccam 构建这条命令的方式，和切换到另一个账号时（`relay`、`auto_switch`）相同，所以恢复和切换对相同的选项处理一致。如果某个选项超出了 herdr 对恢复命令的限制（系统提示词中有 `'`，或参数超过 64 个），命令就只保留模式和推理强度。

## 限制

- **第一轮结束之前。** Claude Code 在你发出第一条提示词之后才写入对话文件，而不存在的对话无法恢复。在此之前重新启动 herdr，窗格不会恢复。侧边栏中的名称则已经有了。
- **`/clear` 之后不久。** 新会话还没有对话文件，所以在下一轮结束之前，herdr 会保留 `/clear` 之前那段对话的命令。其间重新启动会打开旧的对话。
- **Claude Code 之前退出过的窗格。** 在这样的窗格中启动新会话时发送的侧边栏名称，herdr 可能会丢弃。名称会在第一轮结束后显示。
- **用 `--resume` 或 `--continue` 打开的会话。** ccam 在启动时就发送命令，但 herdr 可能还没发现 Claude Code，因而拒绝它。第一轮结束时会再发送一次。在此之前重新启动，窗格不会恢复。
- **`claude -w` 会话。** Claude Code 把对话存放在 worktree 下，而 herdr 在窗格的文件夹中运行恢复命令，所以 `--resume` 可能找不到它。`--worktree` 选项不会带过去。
- **较旧的 herdr。** 0.9.2 之前，herdr 会忽略恢复命令。

以上依据 herdr 0.9.5 的文档和源码。herdr 接收上报的方式可能会改变。

## Claude Code 的 herdr 集成

用 ccam 时不需要 `herdr integration install claude`，最好不装。两者都会重新打开窗格，ccam 的命令在前。但 ccam 还没上报过的窗格（比如还在等第一轮结束的窗格）会退回到 herdr 自己的 `claude --resume`，它在 `~/.claude` 下打开，可能用的是错误的账号。

`herdr agent start --kind claude` 会在窗格的 shell 中输入 `claude`，所以不经过 ccam：这个窗格没有账号，没有侧边栏名称，也没有来自 ccam 的恢复命令。请改为打开一个窗格，在它的 shell 中运行 `ccam <name>`。要在窗格中把任务交给另一个账号，请用 `ccam agent --pane`（[见下文](#agents-on-other-accounts-in-a-pane)）。

## 在窗格中用其他账号运行代理

在 herdr 窗格里的 Claude Code 会话中，`ccam agent --pane "<task>"` 会在你旁边的新窗格里，以你的某个账号（包括该会话自己的账号）把任务作为交互式 Claude Code 运行。侧边栏把这个窗格命名为 `claude · <account> · agent`，你在窗格中回答代理的权限提示，代理在等你时 herdr 会显示通知。这只需要 herdr 和 ccam，不需要 `ccam-herdr` 插件。ccam 不会为这些窗格向 herdr 提供恢复命令：herdr 重新启动后，用 `ccam agent --pane --resume <id>` 继续对话。[在 herdr 中](/features/agent#in-herdr)介绍了它的工作方式。

## ccam 做了什么

`ccam hook herdr` 在会话开始时和每一轮结束时运行：

1. 它检查自己是否在 herdr 窗格中运行（已设置 `HERDR_ENV=1`、`HERDR_PANE_ID` 和 `HERDR_BIN_PATH`）。在 herdr 之外，它会在读取任何内容之前停止。
2. 遇到没人操作的会话（`claude -p`、后台会话）、`ccam agent` 的任务（`ccam agent --pane` 会自己设置其窗格的侧边栏名称）、子代理的某一轮，以及不是由 ccam 启动的会话时，它会停止。
3. 它向 herdr 上报窗格的名称：`herdr pane report-metadata … --display-agent "claude · work"`。
4. 如果对话文件存在且属于该账号，它会根据会话的模式、推理强度和 Claude Code 进程的启动选项构建恢复命令，并上报：`herdr pane report-agent-session … -- ccam run work --resume <id> …`。

它只通过 `herdr` 程序与 herdr 通信，每次调用限时 2 秒，忽略任何失败，也从不打印任何内容，所以 herdr 缺失或响应慢时，永远不会表现为钩子错误。它只设置名称和恢复命令。herdr 作为代理状态显示的内容（working、idle、blocked）仍由 herdr 自己根据屏幕判断。herdr 看到 Claude Code 退出时，会丢弃这两项。herdr 再次收到相同的上报时不会有任何改变，所以每一轮都重复上报是无害的，被拒绝的上报也就是这样得到再试一次的机会。

## 问题与解决方法

### 每次会话开始和每一轮结束时都出现钩子错误

插件比你的 ccam 新，而你的 ccam 还不认识 `ccam hook herdr`（`ccam hook --help` 会显示你的 ccam 有哪些钩子）。运行 `ccam update`。

### 侧边栏仍显示 `claude`

检查窗格中 `echo $HERDR_ENV` 是否输出 `1`，会话是否用 `ccam <name>` 启动（单纯的 `claude` 不是 ccam 的），以及账号是否加载了插件：`ccam ext` 会列出它。在 Claude Code 之前退出过的窗格中，名称要等第一轮结束后才出现（[限制](#limits)）。

### 重新启动后窗格以错误的账号打开，或根本没有打开

对话还没有结束过任何一轮，或 herdr 比 0.9.2 旧，或 herdr 自己的 Claude Code 集成重新打开了 ccam 还没上报过的窗格（[上文](#the-herdr-integration-for-claude-code)）。要手动继续，请在窗格的文件夹中运行 `ccam work --resume`。

### 恢复的会话缺少某个选项

命令带的是 Claude Code 进程启动时用的选项。之后才设置的选项（比如用 `/add-dir` 设置的）不在其中。违反 herdr 规则的命令（见[恢复会带回什么](#what-a-restore-brings-back)）只保留模式和推理强度。

## 相关内容

- [切换账号](/features/launch)
- [用其他账号运行子代理：在 herdr 中](/features/agent#in-herdr)
- [为脚本选择账号](/features/pick)
- [达到用量限制后继续工作](/features/next)
- [安装 ccam](/docs/install)
