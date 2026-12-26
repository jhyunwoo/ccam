---
title: "在 VS Code 中使用多个 Claude Code 账号"
description: "在 VS Code 的 Claude Code 扩展中，让每个文件夹使用自己的 Claude 账号：为每个 ccam 账号建一个 VS Code 配置文件。本文也说明哪些功能可用，哪些不可用。"
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "8e72ac43ccec"
---

不管 ccam 里有哪些账号，VS Code 的 Claude Code 扩展用的都是 `~/.claude`。为每个账号建一个 VS Code 配置文件（Profile）之后，每个文件夹都会以自己的账号打开：

- 两个窗口可以同时运行两个账号。
- VS Code 会记住文件夹对应的配置文件，重启之后也一样。
- 扩展使用 ccam 已有的登录信息，不需要重新登录。

在 VS Code 的集成终端中，这些都不需要：`ccam work` 在那里和在其他终端中一样能用。

## 设置

每个账号只需设置一次。下面以 `work` 账号和 `~/code/company` 文件夹为例。

**1. 找到账号文件夹。** `ccam list --json` 会把它显示为 `dir`：

```console
$ ccam list --json | grep '"dir"'
    "dir": "/home/me/.local/share/ccam/profiles/work",
```

**2. 新建一个 VS Code 配置文件。** 打开命令面板，运行 **Profiles: New Profile…**，命名为 `work`，并选择从 Default 配置文件复制，这样你的扩展和设置也会一起带过来。

**3. 让配置文件指向这个账号。** 在使用新配置文件的窗口中，运行 **Preferences: Open User Settings (JSON)**，加入下面的内容，其中的路径来自第 1 步：

```json
{
  "claudeCode.environmentVariables": [
    { "name": "CLAUDE_CONFIG_DIR", "value": "/home/me/.local/share/ccam/profiles/work" }
  ]
}
```

请写完整路径：扩展会忽略 `~` 和相对路径。在 Windows 上，每个反斜杠都要写两个：`"C:\\Users\\me\\.local\\share\\ccam\\profiles\\work"`。

**4. 用这个配置文件打开文件夹。**

```sh
code --profile work ~/code/company
```

只有第一次需要 `--profile`。之后无论你用什么方式打开这个文件夹，VS Code 都会使用配置文件 `work`。

**5. 检查账号。** 在 Claude Code 面板中输入 `/`，选择 **Status**。它会显示你当前登录的账号。

## 哪些功能可用

| | 在 VS Code 中 |
| --- | --- |
| 登录信息 | 账号自己的，和 `ccam work` 相同 |
| 共享的设置、`CLAUDE.md`、技能、插件和对话历史 | 可用，它们已链接到账号文件夹中（[共享](/features/share)） |
| 共享的 MCP 服务器 | 只有在 ccam 把它们复制到账号的 `.claude.json` 之后才可用，见下文 |
| 把对话转到另一个账号 | 不可用。从 2.1.347 版起，扩展会[拒绝](https://github.com/anthropics/claude-code/issues/117760)以另一个登录继续对话，而是提供一份副本 |
| `auto_switch`、`relay`、`ccam folder` | 不可用，它们在由 ccam 启动 Claude Code 时才起作用 |
| [API 密钥账号](/features/api) | 不可用，ccam 在启动 Claude Code 时才传入它们的设置 |

**MCP 服务器。** ccam 通常在启动 Claude Code 时传入共享的服务器，而这里启动它的是 VS Code。在 `~/.config/ccam/config.toml` 的顶部写上 `mcp_strategy = "sync"`，并关闭这个账号的 VS Code 窗口和会话，因为 ccam 不会写入正在使用的账号。然后运行一次 `ccam work`：ccam 会把共享的服务器复制到账号的 `.claude.json` 中。更改共享的服务器之后，也要再这样做一次。

## 应避免的做法

- **扩展中的 Switch account。** 它会让这个文件夹本身登录到另一个账号，于是 `ccam work` 也会使用那个账号。请改用另一个配置文件打开文件夹。
- **`CLAUDE_CONFIG_DIR=… code <folder>`。** 它看起来有效。但之后在同一个 VS Code 中打开的每个文件夹也都会用这个账号，而重启之后这个账号就不再生效了。
- **`claudeCode.claudeProcessWrapper`。** 使用包装程序时，会话会以默认的权限模式启动，扩展也无法再删除会话或读取终端。
- **项目的 `.vscode/settings.json`。** VS Code 会忽略写在那里的 `claudeCode.environmentVariables`。

以上内容已在 macOS 上用 VS Code 1.151 和 Claude Code 扩展 2.1.358 验证。
