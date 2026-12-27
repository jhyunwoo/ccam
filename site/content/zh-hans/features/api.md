---
title: "API 密钥账号"
description: "ccam add --api 为 Anthropic 的 API 或网关添加 API 密钥账号；密钥在启动时从变量或命令中读取，从不保存。"
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

API 密钥账号用 API 密钥而不是 Claude 订阅登录来启动 Claude Code。密钥可以用于 Anthropic 的 API，也可以用于任何使用相同 Messages 格式的接口，例如 LiteLLM 或 OpenRouter 网关。ccam 不保存密钥。每次启动这个账号时，ccam 都从环境变量或某个命令（例如密码管理器）读取密钥，并只把它交给那个 Claude Code 进程。

## 用法

```sh
ccam add api --api --key-from env:ANTHROPIC_KEY_WORK
ccam add gw --api --base-url https://llm.example.com --auth bearer \
  --model claude-sonnet-5-5 --key-from 'command:pass show llm/gateway-key'
ccam add mac --api --key-from 'command:security find-generic-password -s anthropic-api -w'
ccam gw -p "summarise the open issues"
ccam list
```

```console
$ ccam list
   #  Name      Shortcut  Email                   Groups   Last used
*  1  personal  -         me@example.com          default  2h ago
   2  gw        -         (API: llm.example.com)  default  -
```

API 密钥账号和其他账号一样加入组（默认是 `default` 组，它共享设置、`CLAUDE.md`、扩展和 MCP 服务器），也可以配合快捷命令、`ccam folder` 和 `ccam ext` 使用。

## 选项

| 选项 | 作用 | 默认值 |
| --- | --- | --- |
| `--api` | 添加 API 密钥账号，而不是登录 | 关闭 |
| `--key-from env:NAME` | 从环境变量 `NAME` 读取密钥 | |
| `--key-from command:COMMAND` | 运行 `COMMAND`（用 `sh -c` 运行；在 Windows 上则按输入原样放进 `cmd /d /s /c "…"`，保留引号），使用它输出的第一行 | |
| `--base-url <url>` | 接口地址（`ANTHROPIC_BASE_URL`） | Anthropic 的 API |
| `--auth api-key\|bearer` | 把密钥作为 `ANTHROPIC_API_KEY`（`x-api-key`）发送，或作为 `ANTHROPIC_AUTH_TOKEN`（`Authorization: Bearer`，网关通常要求这种方式）发送 | `api-key` |
| `--model <model>` | 模型（`ANTHROPIC_MODEL`） | Claude Code 的默认模型 |

这些设置保存在 `config.toml` 中：

```toml
[[profile]]
name = 'gw'
slot = 2

[profile.api]
base_url = 'https://llm.example.com'
key_from = 'command:pass show llm/gateway-key'
auth = 'bearer'
model = 'claude-sonnet-5-5'
```

## 工作原理

每次启动这个账号时，在常规检查之后、Claude Code 启动之前：

1. ccam 读取密钥：`env:` 从环境中读取，`command:` 运行这个命令读取，超时为 30 秒。命令可以在终端上询问密码，它的错误输出也会显示在终端上。密钥为空时，启动会停止，并说明本应在哪里找到密钥。
2. 删除所有继承来的、决定 Claude Code 如何登录或使用哪个提供商的变量：
   - 密钥和令牌：`ANTHROPIC_API_KEY`、`ANTHROPIC_AUTH_TOKEN`、`CLAUDE_CODE_OAUTH_TOKEN`、`CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`、`CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`；
   - 接口地址：`ANTHROPIC_BASE_URL`、`ANTHROPIC_UNIX_SOCKET`、`ANTHROPIC_MODEL`；
   - 提供商开关：`CLAUDE_CODE_USE_BEDROCK`、`CLAUDE_CODE_USE_VERTEX`、`CLAUDE_CODE_USE_FOUNDRY`、`CLAUDE_CODE_USE_ANTHROPIC_AWS`、`CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`、`CLAUDE_CODE_USE_MANTLE`、`CLAUDE_CODE_USE_GATEWAY`。

   这样，你在 shell 中为别的用途设置的密钥到不了这个账号，订阅登录也不能盖过它的密钥。
3. 如果给出了 `ANTHROPIC_BASE_URL` 和 `ANTHROPIC_MODEL`，就设置它们，并把密钥设为 `ANTHROPIC_API_KEY` 或 `ANTHROPIC_AUTH_TOKEN`。

使用订阅登录的账号和以前一样，保留继承来的环境。在交互式会话中，Claude Code 可能会询问一次是否使用它在环境中找到的密钥。

## Setup-token 账号

`claude setup-token` 会为 Claude 订阅输出一个长期有效的令牌，适合无法用浏览器登录的计算机。ccam 可以用这样的令牌启动账号：

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

和 API 密钥一样，ccam 不保存这个令牌。它每次启动时读取令牌，先删除同样那些继承来的变量，再以 `CLAUDE_CODE_OAUTH_TOKEN` 的形式传给那个 Claude Code。

- 用量接口不接受这种令牌。`ccam usage` 显示 Claude Code 在状态栏或达到限额时报告的数字，在此之前显示 `usage not known yet`。
- 自动选择只在已知这个账号 5 小时用量时才会选它，而且只有在使用 `--cross-org` 或设置了 `cross_org = true` 时才会，因为 ccam 无法判断这个令牌属于谁的订阅。`auto_switch` 从不把会话移到它上面，也不从它上面移走。

## 安全性与边界情况

- 密钥从不写入 `config.toml`、缓存或日志，`ccam --dry-run gw` 也不会读取它：试运行不会运行 `command:` 来源。试运行改为显示接口地址、模型以及密钥的来源：

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  启动时要删除的继承变量，以 `env -u <name>` 的形式显示在开头。如果 `env:` 来源的变量为空，试运行会像真正启动时一样失败。
- `ccam add --api` 会立即检查 `env:` 来源，变量为空时发出警告；`command:` 来源要到启动时才会运行。
- API 密钥账号没有登录，所以 `ccam login` 和 `ccam logout` 不接受它。`ccam doctor` 会显示它的接口地址和密钥来源，并在 `env:` 变量为空时发出警告。
- `ccam usage` 对它显示 `no limits (API)`。`ccam next --auto`、`--fallback` 和 `ccam pick` 只在订阅账号中选择，因为 API 密钥没有可供比较的 5 小时限额或每周限额。
- 带有 `env` 块或 `apiKeyHelper` 的共享 `settings.json` 会作用于组中的每个账号，包括 API 密钥账号。请不要把提供商设置放进共享设置，或者把 API 密钥账号放进一个不共享 `settings` 的组。
- 密钥或令牌只属于它的账号：在这个账号的会话里启动另一个账号时，ccam 不会把它传过去。

## 相关内容

- [添加账号](/features/accounts)
- [切换账号](/features/launch)
- [命令参考](/docs/commands)
