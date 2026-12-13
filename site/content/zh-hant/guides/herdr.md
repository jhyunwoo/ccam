---
title: "搭配 ccam 使用 herdr"
description: "用 ccam-herdr 外掛查看每個 herdr 窗格以哪個 ccam 帳號執行，並在 herdr 重新啟動後，以同一個帳號重新開啟窗格中的對話。"
updated: 2026-12-14
order: 5
translation: machine
sourceHash: "981c7e79e4f9"
---

[herdr](https://github.com/ogulcancelik/herdr) 是供寫程式的代理使用的終端機多工器。如果你在多個 herdr 窗格中執行 Claude Code，而且每個窗格使用不同的 ccam 帳號，沒有輔助的話會出兩個問題。側邊欄把每個窗格都顯示成 `claude`，所以你分不出窗格用的是哪個帳號。另外，如果 herdr 已安裝 Claude Code 整合，它重新啟動時會用單純的 `claude --resume <id>` 重新開啟每個窗格。這個指令使用的是 `~/.claude`，而不是帳號的資料夾，所以找不到對話，或是對話在錯誤的帳號下開啟。

`ccam-herdr` 外掛可以解決這兩個問題。它會告訴 herdr 每個窗格以哪個帳號執行（側邊欄會顯示 `claude · work`），以及以該帳號重新開啟對話的指令。

## 設定

你需要 herdr 0.9.2 或更新版本（它接受來自程式的還原指令），以及包含 `ccam hook herdr` 的 ccam 發行版本（0.20.0 或更新版本）。執行 `ccam update` 取得最新的 ccam，然後在 Claude Code 中安裝外掛：

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

這個外掛會為 `SessionStart` 和 `Stop` 加入 hook，執行 `ccam hook herdr`，所以 Claude Code 看得到的 `PATH` 中必須有 `ccam`。只需安裝一次：透過群組共用擴充功能的帳號（例如 `default` 群組）都會載入它，而 `ccam ext` 會顯示哪些帳號有載入（[Claude Code 外掛](/docs/install#claude-code-plugin)）。其他都不會變：沒有可以用來開啟它的設定，不在 herdr 窗格中的工作階段也不受影響。

## 在窗格中啟動工作階段

和平常一樣在 herdr 窗格中執行 ccam：

```sh
ccam work
ccam side --model opus
ccam "$(ccam pick)"
```

`ccam work` 會以 `work` 帳號啟動 Claude Code。`ccam "$(ccam pick)"` 會以剩餘額度最多的帳號啟動，所以一個接一個開啟的窗格會分散到各個帳號（[為腳本選擇帳號](/features/pick)）。幾秒內，herdr 側邊欄中的窗格名稱會從 `claude` 變成 `claude · work`，和 ccam 放進終端機標題的文字相同。Claude Code 結束時，herdr 會移除這個名稱。

## 還原會帶回什麼

某一輪結束後，herdr 就知道如何重新開啟窗格。重新啟動 herdr 時，它會在窗格的資料夾（也就是這段對話所屬的資料夾）執行這個指令：

```console
ccam run work --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

對話會以 `work` 帳號開啟，工作階段也會恢復原狀：

- **權限模式和推理強度。** 這一輪結束時工作階段所處的模式（包括你用 Shift+Tab 切換過的模式），以及它的推理強度。`default` 也會寫出來，所以帳號的 `permissions.defaultMode` 設定不會讓還原的工作階段改用其他模式。
- **`--resume` 不會帶回的啟動旗標。** 你啟動工作階段時給的旗標，例如 `--add-dir`、`--mcp-config`、`--settings`、`--plugin-dir`，以及工具和系統提示詞的旗標。提示詞、`--worktree` 和用來選擇對話的旗標不會帶入。共用的 MCP 伺服器不需要在指令中加旗標，因為 `ccam run` 會再加一次。
- **只有工作階段本來就能進入時，才會有 bypass 模式。** 如果工作階段是以 `bypassPermissions` 模式啟動（`--dangerously-skip-permissions` 或 `--permission-mode bypassPermissions`），或帶有 `--allow-dangerously-skip-permissions`，這個模式就會恢復。沒有這些條件而啟動的工作階段，不論對話記錄檔寫了什麼，還原時都不會有 bypass。ccam 是從 Claude Code 行程本身的啟動旗標讀取這項資訊，而不是從 hook 的輸入、hook 的環境變數或對話記錄檔讀取，因為工作階段中執行的指令可能偽造或修改這些內容。
- **Windows 上帶回的內容較少。** ccam 在 Windows 上無法讀取另一個行程的啟動旗標，所以指令會帶權限模式和推理強度，但沒有啟動旗標，也絕不會有 bypass。

ccam 建立這個指令的方式，和換到另一個帳號時（`relay`、`auto_switch`）相同，所以還原和換帳號對相同的旗標處理方式一致。如果某個旗標超出 herdr 對還原指令的限制（系統提示詞中有 `'`，或參數超過 64 個），指令就只保留權限模式和推理強度。

## 限制

- **第一輪結束之前。** Claude Code 會在你送出第一個提示詞之後才寫入對話記錄檔，而不存在的對話無法接續。在這之前重新啟動 herdr，不會還原窗格。側邊欄的名稱已經會顯示。
- **`/clear` 之後立刻。** 新的工作階段還沒有對話記錄檔，所以 herdr 會保留 `/clear` 之前那段對話的指令，直到下一輪結束。在這期間重新啟動，會開啟舊的對話。
- **Claude Code 先前已結束的窗格。** 在這種窗格中啟動新工作階段時送出的側邊欄名稱，herdr 可能會丟掉。名稱會在第一輪結束後顯示。
- **用 `--resume` 或 `--continue` 開啟的工作階段。** ccam 一開始就送出指令，但 herdr 可能還沒偵測到 Claude Code，因而拒絕。第一輪結束時會再送一次。在這之前重新啟動，不會還原窗格。
- **`claude -w` 工作階段。** Claude Code 把對話存在 worktree 之下，而 herdr 在窗格的資料夾執行還原指令，所以 `--resume` 可能找不到它。`--worktree` 旗標不會帶入。
- **較舊的 herdr。** 0.9.2 之前的 herdr 會忽略還原指令。

這些內容依據 herdr 0.9.5 的文件和原始碼。herdr 可能會改變接收回報的方式。

## herdr 的 Claude Code 整合

搭配 ccam 時不需要 `herdr integration install claude`，最好不要裝。兩者都會重新開啟窗格，ccam 的指令優先。但是 ccam 還沒回報過的窗格（例如還在等第一輪結束的窗格），會退回 herdr 自己的 `claude --resume`，它在 `~/.claude` 下開啟，可能是錯誤的帳號。

`herdr agent start --kind claude` 會把 `claude` 輸入窗格的 shell，所以不會經過 ccam：這種窗格沒有 ccam 提供的帳號、側邊欄名稱和還原指令。改為開啟窗格，再在它的 shell 中執行 `ccam <name>`。要在窗格中把任務交給另一個帳號，請用 `ccam agent --pane`（見[下方](#agents-on-other-accounts-in-a-pane)）。

## 窗格中其他帳號上的代理

從 herdr 窗格中的 Claude Code 工作階段，`ccam agent --pane "<task>"` 會以你的某個帳號（也包括工作階段本身的帳號），在你旁邊的新窗格以互動式 Claude Code 執行任務。側邊欄會把窗格命名為 `claude · <account> · agent`，你在窗格中回應代理的權限提示，代理在等你時 herdr 會顯示通知。這只需要 herdr 和 ccam，不需要 `ccam-herdr` 外掛。ccam 不會為這些窗格給 herdr 還原指令：herdr 重新啟動後，用 `ccam agent --pane --resume <id>` 接續對話。[在 herdr 中](/features/agent#in-herdr)說明了它如何運作。

## ccam 做了什麼

`ccam hook herdr` 會在工作階段開始時，以及每一輪結束時執行：

1. 它會檢查自己是否在 herdr 窗格中執行（有設定 `HERDR_ENV=1`、`HERDR_PANE_ID` 和 `HERDR_BIN_PATH`）。在 herdr 之外，它會在讀取任何東西之前就停下來。
2. 遇到沒有人操作的工作階段（`claude -p`、背景工作階段）、`ccam agent` 的工作程序（`ccam agent --pane` 會自己設定它窗格的側邊欄名稱）、子代理的那一輪，以及不是由 ccam 啟動的工作階段，它也會停下來。
3. 它會向 herdr 回報窗格名稱：`herdr pane report-metadata … --display-agent "claude · work"`。
4. 如果對話記錄檔存在而且屬於這個帳號，它會依工作階段的模式、推理強度，以及 Claude Code 行程的啟動旗標建立還原指令，並回報：`herdr pane report-agent-session … -- ccam run work --resume <id> …`。

它只透過 `herdr` 程式與 herdr 溝通，每次呼叫給 2 秒，忽略任何失敗，也從不輸出任何內容，所以 herdr 不存在或很慢時，絕不會顯示成 hook 錯誤。它只設定名稱和還原指令。herdr 當作代理狀態顯示的內容（working、idle、blocked）仍由 herdr 自己從畫面判斷。herdr 看到 Claude Code 結束時，會把這兩項都丟掉。herdr 再次收到相同的回報時不會有任何變化，所以每一輪都重複回報是無害的，被拒絕的回報也因此有機會再試一次。

## 問題與解決方法

### 每次工作階段開始和每一輪結束都出現 hook 錯誤

外掛比你的 ccam 新，而你的 ccam 還不認得 `ccam hook herdr`（`ccam hook --help` 會顯示你的 ccam 有哪些 hook）。執行 `ccam update`。

### 側邊欄仍顯示 `claude`

確認在窗格中 `echo $HERDR_ENV` 會印出 `1`，確認你是用 `ccam <name>` 啟動工作階段（單純的 `claude` 不是 ccam 的），也確認帳號有載入外掛：`ccam ext` 會列出它。在 Claude Code 先前已結束的窗格中，名稱會在第一輪結束後出現（[限制](#limits)）。

### 重新啟動後，窗格以錯誤的帳號開啟，或根本沒有開啟

這段對話還沒有結束過任何一輪，或 herdr 比 0.9.2 舊，或 herdr 自己的 Claude Code 整合重新開啟了 ccam 還沒回報過的窗格（[上方](#the-herdr-integration-for-claude-code)）。要手動接續，請在窗格的資料夾中執行 `ccam work --resume`。

### 還原的工作階段少了某個旗標

指令帶的是 Claude Code 行程啟動時使用的旗標。你之後才設定的旗標（例如用 `/add-dir`）不在其中。違反 herdr 規則的指令（請見[還原會帶回什麼](#what-a-restore-brings-back)）只會保留權限模式和推理強度。

## 相關內容

- [切換帳號](/features/launch)
- [其他帳號上的子代理：在 herdr 中](/features/agent#in-herdr)
- [為腳本選擇帳號](/features/pick)
- [達到限制時繼續工作](/features/next)
- [安裝 ccam](/docs/install)
