---
title: "API 金鑰帳號"
description: "ccam add --api 為 Anthropic 的 API 或閘道新增 API 金鑰帳號；金鑰在啟動時從環境變數或指令讀取，絕不儲存。"
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

API 金鑰帳號會用 API 金鑰啟動 Claude Code，而不是用 Claude 訂閱的登入資訊。金鑰可以用於 Anthropic 的 API，也可以用於任何支援相同 Messages 格式的端點，例如 LiteLLM 或 OpenRouter 閘道。ccam 不會儲存金鑰：每次啟動這個帳號時，它會從環境變數，或從密碼管理工具之類的指令讀取金鑰，並只交給那個 Claude Code 行程。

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

API 金鑰帳號和其他帳號一樣會加入群組（預設是 `default` 群組，共用設定、`CLAUDE.md`、擴充功能和 MCP 伺服器），也能搭配快捷指令、`ccam folder` 和 `ccam ext` 使用。

## 選項

| 選項 | 作用 | 預設值 |
| --- | --- | --- |
| `--api` | 新增 API 金鑰帳號，而不是登入 | 關閉 |
| `--key-from env:NAME` | 從環境變數 `NAME` 讀取金鑰 | |
| `--key-from command:COMMAND` | 執行 `COMMAND`（使用 `sh -c`；在 Windows 上則照輸入的樣子放進 `cmd /d /s /c "…"` 執行，保留引號），並使用它印出的第一行 | |
| `--base-url <url>` | 端點（`ANTHROPIC_BASE_URL`） | Anthropic 的 API |
| `--auth api-key\|bearer` | 以 `ANTHROPIC_API_KEY`（`x-api-key`）或 `ANTHROPIC_AUTH_TOKEN`（`Authorization: Bearer`，閘道通常需要這種方式）傳送金鑰 | `api-key` |
| `--model <model>` | 模型（`ANTHROPIC_MODEL`） | Claude Code 的預設值 |

這些設定儲存在 `config.toml` 中：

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

## 運作方式

每次啟動這個帳號時，在一般的檢查之後、Claude Code 啟動之前：

1. ccam 讀取金鑰：`env:` 從環境讀取，`command:` 則以 30 秒的逾時執行指令。指令可以在終端機上要求輸入密碼，它的錯誤輸出也會送到終端機。金鑰為空時，啟動會停止，並在訊息中說明原本應該從哪裡取得金鑰。
2. 移除所有繼承而來、會決定 Claude Code 登入方式或使用哪個供應商的變數：
   - 金鑰和權杖：`ANTHROPIC_API_KEY`、`ANTHROPIC_AUTH_TOKEN`、`CLAUDE_CODE_OAUTH_TOKEN`、`CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`、`CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`；
   - 端點：`ANTHROPIC_BASE_URL`、`ANTHROPIC_UNIX_SOCKET`、`ANTHROPIC_MODEL`；
   - 供應商切換開關：`CLAUDE_CODE_USE_BEDROCK`、`CLAUDE_CODE_USE_VERTEX`、`CLAUDE_CODE_USE_FOUNDRY`、`CLAUDE_CODE_USE_ANTHROPIC_AWS`、`CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`、`CLAUDE_CODE_USE_MANTLE`、`CLAUDE_CODE_USE_GATEWAY`。

   這樣一來，你為了其他用途在 shell 中設定的金鑰就不會傳到這個帳號，訂閱的登入資訊也不會蓋過它的金鑰。
3. 有指定時，設定 `ANTHROPIC_BASE_URL` 和 `ANTHROPIC_MODEL`，並把金鑰設為 `ANTHROPIC_API_KEY` 或 `ANTHROPIC_AUTH_TOKEN`。

使用訂閱登入的帳號和以前一樣，保留繼承而來的環境。在互動式工作階段中，Claude Code 可能會詢問一次，是否要使用它在環境中找到的金鑰。

## Setup-token 帳號

`claude setup-token` 會印出 Claude 訂閱的長效權杖，適合無法用瀏覽器登入的電腦。ccam 可以用這樣的權杖啟動帳號：

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

和 API 金鑰一樣，ccam 不會儲存權杖。它在每次啟動時讀取權杖，移除同樣的繼承變數之後，以 `CLAUDE_CODE_OAUTH_TOKEN` 交給那個 Claude Code。

- 用量端點不會回應這種權杖。`ccam usage` 會顯示 Claude Code 在狀態列或達到限制時回報的數字，在那之前則顯示 `usage not known yet`。
- 自動選擇只有在帳號的 5 小時用量已知，而且使用 `--cross-org` 或 `cross_org = true` 時才會選它，因為 ccam 無法得知這個權杖屬於誰的訂閱。`auto_switch` 絕不會把工作階段移到這個帳號，也不會從這個帳號移走。

## 安全性和特殊情況

- 金鑰絕不會寫入 `config.toml`、快取或記錄檔，`ccam --dry-run gw` 也不會讀取它：試執行不會執行 `command:` 來源，而是改為顯示端點、模型，以及金鑰從哪裡來：

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  啟動時會移除的繼承變數，會在開頭顯示為 `env -u <name>`。如果 `env:` 來源的變數是空的，試執行會和實際啟動一樣失敗。
- `ccam add --api` 會立即檢查 `env:` 來源，變數為空時發出警告；`command:` 來源則要到啟動時才會執行。
- `ccam login` 和 `ccam logout` 會拒絕 API 金鑰帳號，因為它沒有登入資訊。`ccam doctor` 會顯示它的端點和金鑰來源，並在 `env:` 變數為空時發出警告。
- `ccam usage` 會為它顯示 `no limits (API)`。`ccam next --auto`、`--fallback` 和 `ccam pick` 只在訂閱帳號中選擇，因為 API 金鑰沒有可以比較的 5 小時或每週限制。
- 含有 `env` 區塊或 `apiKeyHelper` 的共用 `settings.json`，會套用到群組中的每個帳號，API 金鑰帳號也不例外。請不要把供應商設定放進共用的設定，或把 API 金鑰帳號放到不共用 `settings` 的群組。
- 金鑰或權杖只屬於它的帳號：在這個帳號的工作階段中啟動另一個帳號時，ccam 不會把它傳過去。

## 相關內容

- [新增帳號](/features/accounts)
- [切換帳號](/features/launch)
- [指令參考](/docs/commands)
