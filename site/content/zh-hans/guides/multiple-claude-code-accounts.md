---
title: "在一台电脑上使用多个 Claude Code 账号"
description: "用 CLAUDE_CONFIG_DIR 让多个 Claude Code 账号并行运行，并在它们之间切换：既可以用 shell 别名手动设置，也可以交给 ccam 自动完成。"
updated: 2026-12-05
order: 1
translation: machine
sourceHash: "c43b5d54d15c"
---

给每个账号单独一个配置文件夹就行。Claude Code 从 `CLAUDE_CONFIG_DIR` 环境变量读取文件夹位置，每个文件夹保存各自的登录信息、设置和对话历史，所以每个账号都能一直保持登录，还可以同时运行。你可以用 shell 别名手动设置，也可以交给 ccam。

## 如何手动设置？

这是 [Claude Code 文档介绍的方法](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts)。在 `~/.bashrc` 或 `~/.zshrc` 中为每个额外的账号加一行：

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

打开新终端，运行 `claude-work`。文件夹是新的，所以 Claude Code 会要求你登录。从此以后，`claude` 是你的第一个账号，`claude-work` 是第二个。

在没有 WSL 的 Windows 上，可以在 PowerShell 配置文件（`notepad $PROFILE`）里加一个函数，效果相同：

```powershell
function claude-work { $env:CLAUDE_CONFIG_DIR = "$HOME\.claude-work"; try { claude @args } finally { Remove-Item Env:CLAUDE_CONFIG_DIR } }
```

## 别名方式有哪些不足？

两个账号用起来没问题，但要知道这几点：

- 每个文件夹一开始都是空的：没有设置、没有 `CLAUDE.md`、没有 MCP 服务器，也没有代理和技能。需要什么，你得自己复制或链接过去，还要自己让这些副本保持同步。
- 别名只存在于交互式 shell 中，脚本、Makefile 和其他程序都看不到。
- MCP 服务器保存在 `.claude.json` 里，和登录信息放在一起，所以没法简单地在文件夹之间链接。
- 对话只留在开始时所用的账号里，没法换到另一个账号继续。
- 没有办法一次看到所有账号的用量。

## 能不能改用 /login 切换账号？

如果只是偶尔切换，当然可以。在 Claude Code 里输入 `/login`，会[切换当前文件夹的账号](https://code.claude.com/docs/en/quickstart)。同一时间只能登录一个账号，所以每次切换都要重新登录，也没法让两个账号并行运行。分开的文件夹能同时避免这两个问题。

## 如何用 ccam 设置？

ccam 把同样的思路自动化，并补上了缺少的部分：

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work --shortcut ccwork
```

现在 `ccam personal` 和 `ccam work` 分别启动这两个账号，你给 work 账号设的快捷命令 `ccwork` 也行。它们是真正的程序而不是别名，所以在脚本里也能用。单独运行 `ccam` 可以从列表里挑一个账号，`ccam use work` 则把某个账号设为默认账号。

设置、`CLAUDE.md`、MCP 服务器和扩展从一开始就是共享的。`ccam next --continue` 会在另一个账号上继续对话。如果开启对话历史共享，两个账号处理的就是同一段对话，而不是一份副本。`ccam usage` 一次显示所有账号的 5 小时用量和每周用量。

如果你已经在用 `~/.claude`，请运行 `ccam import`，不要再把这个账号添加一遍；也可以运行 `ccam migrate`，把其中的设置、MCP 服务器和扩展复制到共享的 `default` 组。

## 怎么知道当前运行的是哪个账号？

在 Claude Code 里，`/status` 会显示你登录的账号。用 ccam 的话，运行一次 `ccam statusline install`，状态栏就会一直显示账号名和它的用量，例如 `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`。

## 在 Windows 和 WSL 上能用吗？

Claude Code [可以在 Windows 上原生运行，也可以在 WSL 中运行](https://code.claude.com/docs/en/setup)。`CLAUDE_CONFIG_DIR` 在两种环境中都有效，所以在原生 Windows 上，用上面的别名或 PowerShell 函数就够了。ccam 同样可以在 Windows 上原生运行：在 PowerShell 中用 `irm https://ccam.dev/install.ps1 | iex` 安装，或者在 WSL 中用 Linux 的安装命令。快捷命令会变成 `ccwork.exe`；共享 `settings.json` 这类文件需要开启开发人员模式（[安装 ccam](/docs/install)）。

## 故障排除

**Claude Code 每次都要求我登录。** 在新文件夹中第一次启动时总会要求登录。如果一直要求，说明登录已过期或被删除：运行 `ccam login work`（或者用别名启动一次并登录）。

**某个 MCP 服务器只出现在一个账号中。** 在会话中用 `claude mcp add` 添加的服务器只属于这个账号；不加 `-s user` 时，还只属于当前文件夹。用 `ccam mcp import work <server>` 把它移给所有账号。

**各账号的设置不一样。** `ccam share work` 会列出这个账号共享哪些内容、通过哪个组共享；`ccam group join default work` 会先显示将要发生的变化，再让它共享 `default` 所共享的内容。`ccam doctor --fix` 会修复损坏的链接，并为它改动的每个文件保留备份。

**两个账号打开了同一段对话。** 尽量不要在两个账号里同时处理同一段对话。你这样做时，ccam 会发出警告。

## 该选哪一种？

只有两个账号、也不需要共享任何内容的话，别名就够了。如果你想共享设置和 MCP 服务器、使用更多账号、一眼看清用量，或者换个账号接着对话，ccam 能帮你省掉这些琐碎的管理工作。[与别名的对比](/compare/aliases)并排列出了两者的差异，[ccam 与其他账号切换工具](/compare/account-switchers)则介绍了那些靠替换登录信息来切换的工具。

你能否使用多个账号，取决于适用于每个账号的条款。开始之前，请先阅读这些条款。

**Team 和 Enterprise 席位。** 自动选择账号（`ccam next`、`--fallback`、`ccam pick`、`ccam agent`、仪表盘中的 `n`，以及开启后的 [`auto_switch`](/features/auto-switch)）也会在同一个 Claude Team 或 Enterprise 组织的席位之间切换，这可能违反 Anthropic 的条款。依赖这项功能之前，请先阅读[常见问题](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)，并向你所在的组织和 Anthropic 确认。
