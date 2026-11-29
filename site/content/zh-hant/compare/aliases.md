---
title: "ccam 與 shell 別名的比較"
description: "逐項比較兩種執行多個 Claude Code 帳號的方法：搭配 CLAUDE_CONFIG_DIR 的 shell 別名，以及 ccam。"
updated: 2026-10-26
order: 1
translation: machine
sourceHash: "c30d84bceba0"
---

為每個帳號設定一個 shell 別名，是執行多個 Claude Code 帳號最簡單的方法。ccam 底層做的是同一件事，並加上共用、切換和用量追蹤。

## 別名的設定方式

每多一個帳號，就在 `~/.bashrc` 或 `~/.zshrc` 加一行，然後開一個新的終端機，執行一次別名來登入：

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

`claude` 仍是你的第一個帳號，`claude-work` 則啟動第二個。這就是 [Claude Code 文件介紹的做法](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts)。

## ccam 的設定方式

安裝 ccam 並新增帳號，這裡順便為它設定專屬的快捷指令：

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add work --shortcut ccwork
```

`ccam work` 和 `ccwork` 都會啟動這個帳號，在腳本中也都能用。

## 並列比較

| | shell 別名 | ccam |
| --- | --- | --- |
| 獨立的登入 | 是 | 是 |
| 每個帳號的設定步驟 | 編輯 `~/.bashrc`，再登入 | `ccam add` |
| 可在腳本和其他程式中使用 | 否，別名只在 shell 中有效 | 是，`ccam work` 和 `ccwork` 這類快捷指令都是真正的指令 |
| 共用設定、`CLAUDE.md`、擴充功能 | 手動複製或連結 | 是，逐項選擇，並保留備份 |
| 共用 MCP 伺服器 | 手動，每個帳號各設定一次 | 執行一次 `ccam mcp add` |
| 在另一個帳號接續對話 | 否 | `ccam next --continue` |
| 所有帳號的用量 | 否 | `ccam usage` |
| 選出剩餘額度最多的帳號 | 否 | `ccam next --auto` |
| 達到限制時，以另一個帳號重新執行 `-p` 工作 | 否 | `ccam --fallback` |
| 為每個專案資料夾指定帳號 | 否 | `ccam folder` |
| 在狀態列顯示帳號名稱 | 否 | `ccam statusline install` |
| 修復損壞的連結 | 手動 | `ccam doctor --fix` |
| 額外的軟體 | 無 | 一個靜態執行檔 |

如果你有兩個帳號，而且不想在它們之間共用任何東西，就選別名。如果你希望這些帳號用起來像同一套環境，就選 ccam。你也可以先用別名，之後再改用 ccam：`ccam import` 會在原位置登錄現有的 `~/.claude-*` 資料夾。

[如何在一台電腦上使用多個帳號](/guides/multiple-claude-code-accounts)逐步說明這兩種做法，[ccam 與其他帳號切換工具](/compare/account-switchers)則比較 ccam 和靠替換單一登入資訊來切換的工具。
