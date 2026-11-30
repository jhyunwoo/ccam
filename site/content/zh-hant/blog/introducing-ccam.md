---
title: "介紹 ccam"
description: "ccam 為什麼誕生、它能為擁有多個 Claude Code 帳號的人做些什麼，以及它如何做到不礙事。"
updated: 2026-11-29
order: 1
translation: machine
sourceHash: "1c216080e7ca"
---

ccam 是一個小型的命令列工具，適合在同一台電腦上使用多個 Claude Code 帳號的人：例如一個個人帳號加一個工作帳號，或是為一個長期專案準備的好幾個帳號。

## 問題所在

Claude Code 透過 [`CLAUDE_CONFIG_DIR`](/guides/claude-config-dir) 支援多個帳號：每個帳號一個資料夾。但實際用起來，每個資料夾都是一座孤島。設定、`CLAUDE.md`、MCP 伺服器、代理和技能都得在每個資料夾重新設定一次，還要手動保持一致。對話只能留在開始時的地方。而某個帳號達到用量限制時，你只有試了才會發現。

## ccam 能做什麼

- `ccam add` 會建立資料夾、執行登入；需要的話，還會為帳號設定一個你自己命名的快捷指令，例如 `ccwork`。
- `ccam work` 和 `ccwork` 會以該帳號啟動 Claude Code，並把所有參數原封不動地傳過去。
- MCP 伺服器、設定、`CLAUDE.md` 和擴充功能透過連結共用，可以逐項、逐帳號設定。登入資訊則絕不共用。
- `ccam usage` 會顯示每個帳號的 5 小時用量和每週用量；`ccam next --continue` 則在下一個帳號接續對話。

## 不礙事

每次開工作階段前都要執行的工具，不該帶來任何你感覺得到的負擔。ccam 只讀取一個設定檔，每個共用連結只用一到兩次系統呼叫檢查，然後就以 `claude` 取代自己。它大約只多花 4 毫秒，而且預設情況下，你工作時它並沒有在執行。

它對你的檔案也很謹慎。每次變更共用設定，都會先印出計畫才開始，並把原始檔案保留在備份資料夾。`ccam doctor` 會檢查連結、權限和登入狀態，並修復可以安全修復的部分。

## 試試看

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add
```

[初次設定](/docs/quick-start)會帶你新增兩個帳號；[如何使用多個 Claude Code 帳號](/guides/multiple-claude-code-accounts)則說明使用和不使用 ccam 的做法。

ccam 是開放原始碼的非官方工具：它與 Anthropic 沒有關聯，也未獲得 Anthropic 認可。能否使用多個帳號，取決於各帳號適用的條款。歡迎到 [GitHub](https://github.com/jhyunwoo/ccam) 提供意見回饋和翻譯。
