---
title: "CLAUDE_CONFIG_DIR 說明"
description: "CLAUDE_CONFIG_DIR 在 Claude Code 中的作用、資料夾裡存放了什麼、macOS 把登入資訊放在哪裡，以及哪些檔案可以在帳號之間共用。"
updated: 2026-11-29
order: 4
translation: machine
sourceHash: "e6982b4bbd14"
---

`CLAUDE_CONFIG_DIR` 告訴 Claude Code 要用哪個資料夾來取代 `~/.claude`。所有和帳號有關的內容都存放在這裡：登入資訊、設定、MCP 伺服器、外掛和對話記錄。把它指向不同的資料夾，就能得到彼此獨立的帳號。

```sh
CLAUDE_CONFIG_DIR=~/.claude-work claude
```

## CLAUDE_CONFIG_DIR 有官方支援嗎？

有。Claude Code 的[環境變數](https://code.claude.com/docs/en/env-vars)清單收錄了它，用途是覆寫設定資料夾，並註明「適合同時執行多個帳號」；Claude Code 的[驗證指南](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts)也用它來登入多個帳號。這個變數可以寫在 shell 或使用者設定中，但不能寫在專案的設定裡。

## 資料夾裡有什麼？

以 Claude Code 2.1.309 確認：

| 路徑 | 內容 | 可否共用 |
| --- | --- | --- |
| `.credentials.json` | 登入權杖（Linux、Windows）、MCP OAuth 權杖 | 否 |
| `.claude.json` | 帳號資訊、使用者 MCP 伺服器、各專案的狀態 | 否（MCP 伺服器另外處理） |
| `settings.json` | 權限、hook、模型、狀態列、外掛 | 是 |
| `CLAUDE.md` | 全域指示 | 是 |
| `agents/`、`commands/`、`skills/`、`plugins/` | 擴充功能 | 是 |
| `projects/` | 以 `.jsonl` 檔案儲存的對話、各專案的記憶 | 是 |
| `history.jsonl` | 提示詞記錄 | 是 |
| `sessions/`、`shell-snapshots/`、`cache/` 等 | 執行時期的狀態 | 否 |

## 有哪些容易出錯的地方？

**沒有設定 `CLAUDE_CONFIG_DIR` 時，`.claude.json` 不在 `~/.claude` 裡面。** 這時 Claude Code 會把它放在資料夾旁邊的 `~/.claude.json`。如果你開始使用 `CLAUDE_CONFIG_DIR=~/.claude`，Claude Code 會改找 `~/.claude/.claude.json`，於是找不到你的帳號。`ccam import` 會把兩者連結起來，解決這個問題。如果 `~/.claude` 已經有自己的 `.claude.json`（是先前以 `CLAUDE_CONFIG_DIR=~/.claude` 執行時留下的），ccam 會保留兩個檔案並告訴你，因為只有你知道哪一個才對。

**在 macOS 上，登入資訊存放在鑰匙圈，而不是資料夾裡。** Claude Code 以 `Claude Code-credentials` 這個名稱儲存登入資訊。設定了 `CLAUDE_CONFIG_DIR` 時，名稱結尾還會加上 `-` 和資料夾路徑 SHA-256 雜湊值的前 8 個十六進位數字。這個鑰匙圈項目的帳號名稱是 `$USER`。因此，不同的資料夾會有各自的鑰匙圈項目，資料夾一旦移動或改名，就會失去登入資訊；這就是 `ccam rename` 在 macOS 上保留資料夾名稱的原因。如果鑰匙圈拒絕寫入，Claude Code 會改用資料夾中的 `.credentials.json`，[它的文件](https://code.claude.com/docs/en/authentication#credential-management)中也有說明。

**不是所有登入都存放在資料夾裡。** 沒有使用 API 金鑰的 Claude Console 登入存放在資料夾之外，所以就算用不同的資料夾，也無法把兩個這類登入分開。claude.ai 登入和 API 金鑰則依資料夾分別保存。

## 在 Windows 上，資料夾在哪裡？

預設是 `%USERPROFILE%\.claude`。登入資訊存放在其中的 `.credentials.json`；如果 Claude Code 設定為使用 Windows 認證管理員，則存放在認證管理員中，名稱和 macOS 一樣由資料夾路徑衍生而來。每多一個帳號，就把 `CLAUDE_CONFIG_DIR` 設為另一個資料夾，做法和 Linux、macOS 相同。

## 資料夾之間可以共用檔案嗎？

可以用符號連結：Claude Code 會透過連結讀寫 `settings.json` 或 `projects/` 資料夾，並保留連結。MCP 伺服器是例外，因為它們和登入資訊一起放在 `.claude.json` 裡；請改用 `--mcp-config` 傳入。

ccam 正是建立在這些規則之上。ccam 如何連結資料夾，請參閱[共用](/features/share)；想了解全貌，請參閱[多帳號指南](/guides/multiple-claude-code-accounts)。
