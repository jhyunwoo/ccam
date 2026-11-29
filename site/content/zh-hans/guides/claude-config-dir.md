---
title: "CLAUDE_CONFIG_DIR 详解"
description: "CLAUDE_CONFIG_DIR 在 Claude Code 中起什么作用、文件夹里存了哪些内容、macOS 把登录信息放在哪里，以及哪些文件可以在账号之间共享。"
updated: 2026-11-29
order: 4
translation: machine
sourceHash: "e6982b4bbd14"
---

`CLAUDE_CONFIG_DIR` 告诉 Claude Code 用哪个文件夹来代替 `~/.claude`。与账号有关的一切都放在这里：登录信息、设置、MCP 服务器、插件和对话历史。把它指向不同的文件夹，就得到了彼此独立的账号。

```sh
CLAUDE_CONFIG_DIR=~/.claude-work claude
```

## CLAUDE_CONFIG_DIR 是官方支持的吗？

是的。Claude Code 在[环境变量](https://code.claude.com/docs/en/env-vars)列表中把它列为覆盖配置文件夹的方式，并注明它“适合并行运行多个账号”；[身份验证指南](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts)介绍登录多个账号时，用的也是它。你可以在 shell 或用户设置中设置它，但不能写在项目设置里。

## 文件夹里有什么？

以下内容已用 Claude Code 2.1.309 核实：

| 路径 | 内容 | 可共享 |
| --- | --- | --- |
| `.credentials.json` | 登录令牌（Linux、Windows）、MCP OAuth 令牌 | 否 |
| `.claude.json` | 账号信息、用户级 MCP 服务器、各项目的状态 | 否（MCP 服务器另行处理） |
| `settings.json` | 权限、钩子、模型、状态栏、插件 | 是 |
| `CLAUDE.md` | 全局指令 | 是 |
| `agents/`、`commands/`、`skills/`、`plugins/` | 扩展 | 是 |
| `projects/` | 以 `.jsonl` 文件保存的对话、各项目的记忆 | 是 |
| `history.jsonl` | 提示词历史 | 是 |
| `sessions/`、`shell-snapshots/`、`cache/` 等 | 运行时状态 | 否 |

## 哪些地方容易出错？

**不设置 `CLAUDE_CONFIG_DIR` 时，`.claude.json` 不在 `~/.claude` 里面。** 这时 Claude Code 把它放在 `~/.claude.json`，就在文件夹旁边。如果你开始使用 `CLAUDE_CONFIG_DIR=~/.claude`，Claude Code 会改去找 `~/.claude/.claude.json`，结果找不到你的账号。`ccam import` 的解决办法是把这两个位置链接起来。如果 `~/.claude` 里已经有自己的 `.claude.json`（之前用 `CLAUDE_CONFIG_DIR=~/.claude` 运行时留下的），ccam 会保留这两个文件并告诉你，因为只有你知道哪一个才是对的。

**在 macOS 上，登录信息保存在钥匙串里，而不是文件夹中。** Claude Code 用 `Claude Code-credentials` 这个名称保存登录信息。设置了 `CLAUDE_CONFIG_DIR` 时，名称末尾还会加上 `-` 和文件夹路径 SHA-256 值的前 8 位十六进制数字。这个钥匙串条目的账户名是 `$USER`。所以不同的文件夹会有各自的钥匙串条目，而文件夹一旦移动或改名，登录就丢了；这也是 `ccam rename` 在 macOS 上保留文件夹名称的原因。如果钥匙串拒绝写入，Claude Code 会退而使用文件夹中的 `.credentials.json`，[它的文档](https://code.claude.com/docs/en/authentication#credential-management)里也是这么说的。

**并不是所有登录方式都保存在文件夹里。** 不带 API 密钥的 Claude Console 登录保存在文件夹之外，所以即使用不同的文件夹，也没法让两个这样的登录互不干扰。claude.ai 登录和 API 密钥则按文件夹分别保存。

## Windows 上的文件夹在哪里？

默认是 `%USERPROFILE%\.claude`。登录信息保存在其中的 `.credentials.json` 里；如果 Claude Code 设置为使用 Windows 凭据管理器，则保存在凭据管理器中，名称和 macOS 上一样由文件夹路径得出。每多一个账号，就把 `CLAUDE_CONFIG_DIR` 设为另一个文件夹，做法和 Linux、macOS 相同。

## 文件夹之间能共享文件吗？

可以用符号链接：Claude Code 会通过链接过来的 `settings.json` 或 `projects/` 文件夹读写，并保留链接。MCP 服务器是例外，因为它们和登录信息一起存放在 `.claude.json` 中；请改用 `--mcp-config` 传入。

ccam 正是建立在这些规则之上的。它如何链接文件夹，参见[在账号之间共享](/features/share)；想了解全貌，参见[多账号指南](/guides/multiple-claude-code-accounts)。
