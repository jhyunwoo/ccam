---
title: "ccam 的工作原理"
description: "ccam 如何把每个 Claude Code 账号放在各自的文件夹中，在约 4 ms 内启动 Claude Code，通过链接共享文件，并掌握每个账号的用量。"
updated: 2026-12-22
order: 3
translation: machine
sourceHash: "d1b119bdb5a0"
---

ccam 是一个启动器。它为每个账号准备一个单独的 Claude Code 配置文件夹，用这个文件夹启动 Claude Code，然后就不再插手，其余的事都由 Claude Code 照常处理。了解其中涉及的几个部分，你就能预料 ccam 会怎么做：某个命令用的是哪个账号，账号之间共享什么，用量数据从哪里来，以及 ccam 什么时候仍在运行。

## 一个账号就是一个文件夹

Claude Code 把登录信息、设置和对话历史都放在一个文件夹里，默认是 `~/.claude`；如果 `CLAUDE_CONFIG_DIR` 指定了别的文件夹，就改用那个。ccam 的账号就是这样一个文件夹：可以是 ccam 创建的 `~/.local/share/ccam/profiles/<name>/`，也可以是你用 `ccam import` 在原位置注册的文件夹，例如 `~/.claude`。文件夹里有哪些内容，参见 [CLAUDE_CONFIG_DIR 详解](/guides/claude-config-dir)。

登录信息留在 Claude Code 存放它的地方：文件夹中的 `.credentials.json`，在 macOS 上则是钥匙串中按这个文件夹路径保存的条目。ccam 从不复制或移动登录信息。`~/.config/ccam/config.toml` 列出账号、组和文件夹规则，也是启动时唯一要读取的配置文件。

## 启动 Claude Code

每次启动都经过相同的步骤，从命令行一直到 Claude Code：

<!-- motion:launch -->

1. ccam 读取 `config.toml`，按名称或编号找到账号。没有给出名称时，它使用当前文件夹的账号或默认账号（[ccam 如何选择账号](/docs/account-selection#starting-without-an-account-name)）。
2. 找到 `claude` 可执行文件。它的路径连同文件的修改时间和 `PATH` 的哈希值一起缓存在 `~/.local/state/ccam/claude-path` 中，只有其中之一发生变化，ccam 才会重新搜索 `PATH`。你可以用 `config.toml` 中的 `claude_bin` 指定自己的路径（会展开 `~/`）；如果它不是可执行文件，启动会在写入任何内容之前停止，并显示 `claude_bin X is not an executable file. Check claude_bin in config.toml`。如果找到的 `claude` 就是 ccam 自己，ccam 会拒绝使用，因为那样会陷入循环。
3. 检查账号文件夹与所属组之间的链接，每项只需一到两次系统调用。缺少的链接当场创建。任何可能导致数据丢失的情况都会中止启动，并提示运行 `ccam doctor --fix`。
4. 把组的 MCP 服务器以单个 `--mcp-config=<path>` 参数加在你自己的参数之前（[共享的 MCP 服务器](/features/mcp)）。
5. 在 `~/.local/state/ccam/locks/profile-<name>/` 中记录这个会话，让其他 ccam 命令知道这个账号正在运行；如果同一文件夹中有另一个会话在运行，并且与这个账号共享对话历史，还会发出警告。记录写不进去也不会中止启动，只会显示 `ccam: could not mark the session as running (…); starting Claude Code anyway`。判断账号是否正在运行时，ccam 还会读取 Claude Code 自己在账号文件夹中的记录，所以也能看到不经 ccam 启动的 Claude Code：直接运行的 `claude`、IDE 和后台会话。
6. 把终端标题设为 `claude · <name>`，把启动时间写入 `~/.local/state/ccam/last-used/<name>`，然后通过 `exec` 用 `claude` 替换自身。

Claude Code 启动时，`CLAUDE_CONFIG_DIR` 设为账号文件夹，`CCAM_PROFILE` 设为账号名。这两个变量如果有继承来的值，ccam 会清除，继承来的 `CCAM_RELAY` 也一样。对于用 `ccam import` 注册的 `~/.claude`，ccam 在 macOS 和 Windows 上还会把 `CLAUDE_SECURESTORAGE_CONFIG_DIR` 设为空值，让这个账号和直接运行的 `claude` 使用同一份保存的登录信息（在钥匙串或凭据管理器中）。

用 `claude` 替换自身，意味着 ccam 不会留在内存中，按键、信号和退出码都直接属于 Claude Code，参数也按你输入的样子交给 Claude Code，从不经过 shell 字符串。Windows 没有 `exec`，所以 ccam 在 Windows 上以子进程方式启动 `claude.exe`，使用相同的环境、参数和控制台，等它结束后以它的退出码退出。Ctrl+C 会直接从控制台传给 Claude Code，所以 ccam 在等待期间忽略它。

会话结束后要做的事，例如发现你用 `claude mcp add` 添加的 MCP 服务器，放到下次启动时进行。

`ccwork` 这样的快捷命令走的也是这条路径。ccam 根据启动时所用的名称认出快捷命令，根据第一个参数认出 `ccam <name>`；只有 `ccam usage` 这样的 ccam 命令才会经过 ccam 完整的命令解析器：

<!-- motion:launch-route -->

ccam 在 Claude Code 启动前大约增加 4 ms，预算是 10 ms，由 `scripts/perf-check.sh` 把关。要查看每一步的耗时，请设置 `CCAM_TRACE=1`：

```console
$ CCAM_TRACE=1 ccam --dry-run work >/dev/null
ccam trace: start                 2.830ms (total 2.830ms)
ccam trace: load config           0.397ms (total 3.227ms)
ccam trace: prepare               0.112ms (total 3.339ms)
ccam trace: check links           0.238ms (total 3.578ms)
ccam trace: prelaunch             0.083ms (total 3.661ms)
```

## 通过组共享

组通过一个文件夹 `~/.local/share/ccam/groups/<group>/`，在组内的账号之间共享选定的项。每个账号里的共享项都是指向组中那一份的链接，所以在一个账号中做的更改会出现在所有账号中。可以共享的项有：MCP 服务器、`settings.json`、全局 `CLAUDE.md`、扩展（代理、命令、技能、插件、输出样式和规则）以及对话历史。你的第一个账号会创建 `default` 组，它共享除对话历史以外的所有内容。

登录文件 `.credentials.json` 和 `.claude.json` 永远不会共享：ccam 只链接一份固定列表中的路径，而这两个文件不在列表中。移动任何内容之前，ccam 都会先显示计划，并备份它要替换的内容。组的完整说明见[在账号之间共享](/features/share)。

## 用量数据从哪里来

`ccam usage` 用每个账号自己的登录信息，同时向 Anthropic 的用量接口查询所有账号，每个账号最多等待 3 秒。不到 60 秒的数据会直接复用。某个账号没有响应时，ccam 显示它最后保存的数据，包括你工作时状态栏保存的数据。设置 `usage_source = "claude"` 时，由 Claude Code 自己查询用量，ccam 不发送任何令牌。

Claude Code 因用量限制停止某个会话时，ccam 插件会记录哪个窗口已满、何时重置。在重置之前，不管其他数据怎么显示，这个窗口都按 100% 计算，除非达到限额 5 分钟或更久之后的用量查询显示它又有了余量。这样 ccam 就不会过早地再次选中这个账号。数据的来源、缓存和用量限制记录，参见[所有账号的用量](/features/usage)。

## Claude Code 插件

[ccam 插件](/docs/install#claude-code-plugin)把 Claude Code 和 ccam 连接起来：

- 某一轮对话因用量限制停下时，会运行一个钩子：它显示通知，记录这次限额，并记下这段对话，让 `ccam next --continue` 继续的正是这段对话。开启 [`auto_switch`](/features/auto-switch) 时，它还会着手把对话移到另一个账号。
- `/ccam:switch` 记下这段对话并结束这一轮，以便用另一个账号继续（[达到用量限制后继续工作](/features/next#inside-claude-code)）。
- `/ccam:usage` 和 `/ccam:ext` 在 Claude Code 中显示每个账号的用量和扩展。
- 一个技能告诉 Claude 如何使用 ccam：哪个账号还有余量，如何用 [`ccam agent`](/features/agent) 把工作交给另一个账号运行，以及什么时候不该改动 ccam 的设置。

没有插件时，其他功能照常工作，但在交互式会话中，ccam 只能从用量数据得知达到了限额；`--fallback` 和 `ccam agent` 仍会从 Claude Code 自己的输出中识别出限额。

## ccam 什么时候仍在运行

默认情况下，你工作时 ccam 完全不在运行：它已经用 Claude Code 替换了自身。只有以下几种情况它才会继续运行：

- 设置 `relay = true` 或 `auto_switch = true` 时（Linux 和 macOS），ccam 在每个交互式会话旁边运行，以便在 `/ccam:switch` 之后或达到限额时用另一个账号继续对话（[接力](/features/next#relay)）；
- 使用 `--fallback` 时，ccam 以子进程方式运行 `claude -p`，以便用另一个账号重新运行这个命令（[达到限额时重新运行](/features/next#run-again-at-the-limit)）；
- 运行 `ccam agent` 时，ccam 以另一个账号运行 `claude -p`，并打印 Claude 的回复；
- 在没有 `exec` 的 Windows 上，ccam 会一直运行，等待 Claude Code 退出。

## ccam 从不做的事

- 它从不在后台运行，也不监视你的用量。`auto_switch` 只在 Claude Code 因达到限额而停下会话之后才会行动。
- 它从不复制、共享或转交登录信息，也从不复制 MCP 服务器的登录。它只在仪表盘中和运行 `ccam usage --refresh` 时为过期的访问令牌续期，而且只针对没有在运行的账号。macOS 钥匙串中的登录信息由 Claude Code 续期，ccam 会短暂启动它。
- Claude Code 正以某个账号运行时，ccam 不会移动这个账号的文件：在你退出会话之前，更改组、重命名和删除都会拒绝执行。
- 它没有遥测，自己主动发出的请求只有两种：用每个账号自己的登录信息查询用量，以及仪表盘在 GitHub 上检查有没有更新的 ccam 版本。

## ccam 保存的文件

- `~/.config/ccam/config.toml`：账号、组、文件夹规则和设置。
- `~/.local/share/ccam/profiles/<name>/`：每个账号的 Claude Code 文件夹。
- `~/.local/share/ccam/groups/<group>/`：每个组共享的内容。
- `~/.local/state/ccam/`：用量缓存和用量限制记录、启动时间、会话标记、供 `ccam next --continue` 使用的交接记录，以及其他状态。
- `~/.local/state/ccam/claude-home.json`：ccam 上次看到的 `~/.claude` 和 `~/.claude.json` 的内容，这样仪表盘只提出此后发生的变化。
- `~/.local/bin/<shortcut>`：快捷命令，它们是指向 ccam 的链接。

设置 `XDG_CONFIG_HOME`、`XDG_DATA_HOME` 和 `XDG_STATE_HOME` 可以改变这些文件夹的位置。[命令参考](/docs/commands#files)列出了所有文件。

## 相关内容

- [ccam 如何选择账号](/docs/account-selection)
- [切换账号](/features/launch)
- [在账号之间共享](/features/share)
- [CLAUDE_CONFIG_DIR 详解](/guides/claude-config-dir)
