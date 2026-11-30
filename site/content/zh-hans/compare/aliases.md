---
title: "ccam 与 shell 别名对比"
description: "逐项对比运行多个 Claude Code 账号的两种方式：配合 CLAUDE_CONFIG_DIR 的 shell 别名，以及 ccam。"
updated: 2026-10-26
order: 1
translation: machine
sourceHash: "c30d84bceba0"
---

给每个账号设一个 shell 别名，是运行多个 Claude Code 账号最简单的办法。ccam 底层做的是同一件事，另外加上了共享、切换和用量跟踪。

## 别名方式

在 `~/.bashrc` 或 `~/.zshrc` 中为每个额外的账号加一行，打开新终端，再运行一次别名完成登录：

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

`claude` 仍是你的第一个账号，`claude-work` 启动第二个。这就是 [Claude Code 文档介绍的方法](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts)。

## ccam 方式

安装 ccam 并添加账号，这里顺便给它配了一个专属的快捷命令：

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add work --shortcut ccwork
```

`ccam work` 和 `ccwork` 都能启动这个账号，在脚本里也一样能用。

## 并排对比

| | Shell 别名 | ccam |
| --- | --- | --- |
| 各自独立的登录信息 | 是 | 是 |
| 每个账号的设置步骤 | 编辑 `~/.bashrc`，然后登录 | `ccam add` |
| 在脚本和其他程序中可用 | 否，别名只在 shell 里有效 | 是，`ccam work` 和 `ccwork` 这类快捷命令都是真正的命令 |
| 共享设置、`CLAUDE.md`、扩展 | 手动复制或链接 | 是，逐项选择，并有备份 |
| 共享 MCP 服务器 | 手动，每个账号分别设置 | 运行一次 `ccam mcp add` |
| 在另一个账号中继续对话 | 否 | `ccam next --continue` |
| 查看所有账号的用量 | 否 | `ccam usage` |
| 选出余量最多的账号 | 否 | `ccam next --auto` |
| 达到限额时换一个账号重新运行 `-p` 任务 | 否 | `ccam --fallback` |
| 每个项目文件夹各用一个账号 | 否 | `ccam folder` |
| 在状态栏中显示账号名 | 否 | `ccam statusline install` |
| 修复损坏的链接 | 手动 | `ccam doctor --fix` |
| 额外的软件 | 无 | 一个静态可执行文件 |

如果你只有两个账号，而且不需要在它们之间共享任何东西，选别名就行。如果你希望多个账号用起来像同一套环境，就选 ccam。也可以先用别名，以后再换成 ccam：`ccam import` 会在原地注册已有的 `~/.claude-*` 文件夹。

[如何在一台电脑上使用多个账号](/guides/multiple-claude-code-accounts)一步步介绍了这两种方法，[ccam 与其他账号切换工具](/compare/account-switchers)则把 ccam 与那些靠替换登录信息来切换的工具做了对比。
