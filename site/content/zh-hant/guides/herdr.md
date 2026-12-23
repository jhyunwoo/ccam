---
title: "搭配 ccam 使用 herdr 和 Herdr 應用程式"
description: "在 herdr 和 Herdr 應用程式中使用 ccam：查看每個窗格或終端機以哪個帳號執行，重新啟動後找回對話，並把任務交給你的其他帳號。"
updated: 2026-12-23
order: 0
translation: machine
sourceHash: "068b2e3b14d8"
---

[herdr](https://github.com/ogulcancelik/herdr) 和 Herdr 應用程式都能把多個 Claude Code 工作階段放在同一個畫面上。ccam 兩者都能搭配，所以每個工作階段都保有自己的帳號。你會得到三樣東西：

- 你可以分辨每個工作階段以哪個帳號執行。
- 重新啟動後，工作階段會以同一個帳號、在同一段對話中恢復。
- 工作階段可以把任務交給你的其他帳號，你能在獨立的視窗中看著它工作。

沒有 ccam，這些都不會發生：

- 每個工作階段都只是 `claude`，所以你分不出帳號。
- 重新啟動後，herdr 會用單純的 `claude --resume` 重新開啟工作階段。這個指令使用的是 `~/.claude`，而不是帳號的資料夾，所以找不到對話，或是對話在錯誤的帳號下開啟。
- 重新啟動後，Herdr 應用程式會把終端機還原成空的 shell。
- 交給另一個帳號的任務會在你看不到的地方執行。

## 你用的是哪一個

這是兩個不同的程式。

| | herdr | Herdr 應用程式 |
| --- | --- | --- |
| 它是什麼 | 供寫程式的代理使用的終端機多工器。指令是 `herdr`。 | 桌面應用程式。引擎是 herdr-core。指令是 `herdr-app` 和 `hc`。 |
| Claude Code 執行在 | 窗格 | 終端機（一個分頁） |
| 你在其中時 | `echo $HERDR_ENV` 會印出 `1` | `echo $HC_TERMINAL_ID` 會印出像 `t1w` 這樣的位址 |

如果 herdr 執行在 Herdr 應用程式的終端機中，ccam 會把它當作 herdr。本頁把相同的步驟只寫一次，並標出不同的步驟。

範例使用兩個帳號，`c2` 和 `c3`。請換成你自己的帳號名稱，`ccam list` 會列出它們。

## 設定

在執行 herdr 或 Herdr 應用程式的每台電腦上各做一次，並依下面的順序進行。不在 herdr 或 Herdr 應用程式中的工作階段不受影響，也沒有需要開啟的設定。

### 檢查版本

在 shell 中執行：

```sh
ccam --version
herdr status
hc --version
```

- **ccam 0.21.0 或更新版本。** herdr 只需要 0.20.0，Herdr 應用程式需要 0.21.0。執行 `ccam update` 取得最新的 ccam。
- **herdr 0.9.2 或更新版本。** 較舊的 herdr 會忽略還原指令。`herdr status` 會顯示兩個版本：客戶端的版本，以及 `server:` 後面正在執行的伺服器的版本。以伺服器的版本為準。`herdr update` 之後，兩者可能不同，直到伺服器重新啟動。
- **Herdr 應用程式。** 本指南已用 Herdr 應用程式 0.1.21 及其引擎 herdr-core 0.1.23 確認。`hc --version` 會印出 herdr-core 的版本。

你只需要確認自己所用的那一項。

### 確認窗格找得到 ccam

外掛的 hook 會執行 `ccam hook herdr`，還原時則會在窗格的新 shell 中執行 `ccam run …`。兩者都需要 `ccam` 在 herdr 或 Herdr 應用程式所啟動的 shell 的 `PATH` 中。開啟新的窗格或終端機，執行：

```sh
command -v ccam
```

它應該會印出一個路徑，例如 `/home/you/.local/bin/ccam`。如果沒有印出任何東西，請在 shell 的啟動檔（例如 `~/.zshrc` 或 `~/.bashrc`）中，把 ccam 所在的資料夾加進 `PATH`。安裝腳本會把 ccam 放在 `~/.local/bin`，`go install` 則放在 `~/go/bin`。然後開啟新的窗格：已經開著的窗格仍使用舊的 `PATH`。

在 Herdr 應用程式中，`herdr-core` 或 `hc` 也必須在那個 `PATH` 中（`command -v hc`）。herdr 不需要其他設定，因為它會告訴每個窗格自己的 `herdr` 在哪裡。

### 安裝外掛

用 ccam 啟動一個工作階段，例如 `ccam c2`，然後在 Claude Code 中安裝外掛：

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

```sh
/plugin install ccam --marketplace jhyunwoo/ccam
```

- `ccam-herdr` 會在 herdr 的側邊欄或終端機的標籤中顯示帳號名稱，並送出還原指令。它會在工作階段開始和每一輪結束時執行 `ccam hook herdr`。
- `ccam` 用來在獨立的視窗中把任務交給你的其他帳號（[見下方](#hand-work-to-your-other-accounts)）。它的技能會告訴 Claude Code 何時以及如何這麼做。如果你只要名稱和還原，可以略過它。

只需安裝一次。透過群組共用擴充功能的帳號（例如 `default` 群組）都會載入它們（[Claude Code 外掛](/docs/install#claude-code-plugin)）。要查看哪些帳號有載入，請在 shell 中執行 `ccam ext`：

```console
$ ccam ext
Plugins
                   c2       c3       c4
  ccam-herdr@ccam  default  default  -
  ccam@ccam        default  default  -
```

群組名稱（例如 `default`）表示帳號從該群組載入外掛，`account` 表示從帳號自己的資料夾載入。`-` 表示帳號沒有載入：請啟動那個帳號（`ccam c4`），也在那裡安裝外掛。`(off)` 表示外掛已安裝但被關閉，請在該帳號的工作階段中，於 `/plugin` 裡開啟它。

安裝外掛時已在執行的工作階段，可能要重新啟動後才會載入。

### 不要使用 herdr 的 Claude Code 整合

herdr 有自己的 Claude Code 整合（`herdr integration install claude`）。請不要和 ccam 一起使用。它也會重新開啟窗格，所以兩者都會嘗試。ccam 的指令優先。但是 ccam 還沒回報過的窗格（例如還在等第一輪結束的窗格），會退回 herdr 自己的 `claude --resume`。它在 `~/.claude` 下開啟，可能是錯誤的帳號。

這個整合是一個執行 `herdr-agent-state.sh` 的 `SessionStart` hook。herdr 會把它寫進你安裝它時所在 shell 的 Claude Code 資料夾。在一般 shell 中，那是 `~/.claude`，只有單純的 `claude` 會讀它，所以對 ccam 的工作階段沒有影響。在 ccam 工作階段內的 shell（例如 Claude Code 自己的 Bash 工具）中，它則是該帳號的資料夾。`ccam migrate` 也會在複製 `~/.claude/settings.json` 時一併複製這個 hook。要在你的帳號中找出它：

```sh
grep -l herdr-agent-state ~/.local/share/ccam/profiles/*/settings.json
```

這個指令印出的每個檔案都載入了這個整合。開啟它，刪除指令執行 `herdr-agent-state.sh` 的那筆 `SessionStart` 項目。如果檔案是透過群組共用的，路徑就是指向 `~/.local/share/ccam/groups/` 的連結，修改會套用到該群組的每個帳號。這個樣式涵蓋 ccam 建立的帳號。用 `ccam import` 匯入的帳號會沿用它原本的資料夾，`ccam list --json` 會顯示。

### 用 ccam 啟動每個工作階段

開啟一個窗格或終端機，和平常一樣用 ccam 啟動 Claude Code。在 herdr 中，使用預設按鍵時，`ctrl+b` 再按 `v` 或 `-` 會分割窗格，`ctrl+b` 再按 `c` 會開啟分頁。

```sh
ccam c2
ccam c3 --model opus
ccam "$(ccam pick)"
```

`ccam c2` 會啟動 `c2` 帳號。`ccam "$(ccam pick)"` 會以剩餘額度最多的帳號啟動，所以一個接一個開啟的窗格會分散到你的各個帳號（[為腳本選擇帳號](/features/pick)）。

只有 ccam 啟動的工作階段才有帳號。單純的 `claude` 不是 ccam 的，ccam 不會為它做任何事。Herdr 應用程式 + 選單中的 Claude 分頁也一樣，它啟動的是單純的 `claude`。在 Herdr 應用程式中，請在終端機裡執行 `ccam c2`，或是開啟一個替你啟動它的分頁：

```sh
herdr-app do tab.new --name c2 --folder "$PWD" --argv '["ccam","c2"]'
```

這會在目前的資料夾中開啟一個名為 `c2` 的分頁，並執行 `ccam c2`。如果你請 Claude Code 再開一個 Claude Code，ccam 外掛的技能也會這樣做，所以新的工作階段有帳號。

在 herdr 中，不要用 `herdr agent start --kind claude` 啟動 Claude Code。它會把單純的 `claude` 輸入窗格，所以那個工作階段沒有帳號，ccam 也不會為它設定側邊欄名稱或還原指令。

### 確認運作正常

在窗格或終端機中啟動 `ccam c2`，送出一個提示詞，等待回答。

- **在 herdr 中，**窗格在側邊欄的名稱會從 `claude` 變成 `claude · c2`。
- **在 Herdr 應用程式中，**在那個終端機中執行 `hc get $HC_TERMINAL_ID`。如果要從 Claude Code 的提示執行，請先輸入 `!`。輸出的 `labels` 底下應該有 `"ccam.account":"c2"`，也應該有 `"keep":true`，終端機需要它才能在重新啟動後回來（[見下方](#get-the-conversation-back-after-a-restart)）。

要在 herdr 中試試還原，請用 `herdr server stop` 停止它的伺服器，再執行 `herdr`。這會結束每個 herdr 窗格中的所有程式，所以請在沒有其他東西執行時進行。窗格應該會以 `ccam run c2 --resume …` 在同一段對話中開啟。用 `ctrl+b` 再按 `q` 分離不會停止任何東西，所以不需要還原。herdr 會重新開啟代理窗格，除非 `~/.config/herdr/config.toml` 把它關掉：

```toml
[session]
resume_agents_on_restore = false
```

如果你有這一行，請移除。Herdr 應用程式會在它的引擎下次重新啟動或電腦重新開機時還原。

如果缺少什麼，請參閱[問題與解決方法](#problems-and-fixes)。

## 查看工作階段使用哪個帳號

**在 herdr 中，**窗格在側邊欄的名稱會在幾秒內從 `claude` 變成 `claude · c2`，和 ccam 放進終端機標題的文字相同。Claude Code 結束時，herdr 會移除這個名稱。

**在 Herdr 應用程式中，**終端機會得到一個標籤 `ccam.account=c2`。在終端機中執行下面的指令可以查看：

```sh
hc get $HC_TERMINAL_ID
```

應用程式的側邊欄對你自己的工作階段仍然顯示分頁名稱或 Claude Code 的標題，因為應用程式中沒有讓程式放帳號名稱的位置。帳號會顯示在代理的輔助列上（[見下方](#hand-work-to-your-other-accounts)）。如果工作階段改以另一個帳號繼續，例如遇到用量限制時，標籤也會跟著改變。

## 重新啟動後找回對話

某一輪結束後，ccam 會告訴 herdr 或 Herdr 應用程式如何重新開啟這個工作階段。重新啟動時，會在工作階段的資料夾中執行這個指令：

```console
ccam run c2 --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

對話會以 `c2` 帳號開啟，你回到了原來的地方。

- **在 herdr 中，**這會在 herdr 重新啟動時發生。ccam 回報過的每個窗格，都會用它的指令重新開啟。
- **在 Herdr 應用程式中，**這會在應用程式的引擎重新啟動或電腦重新開機時發生，而且只針對被保留的終端機。被保留但 ccam 沒有回報過的終端機，會在它的資料夾中重新開啟成空的 shell。沒有被保留的終端機不會還原。

你在應用程式視窗中開啟的終端機會被保留。用其他方式開啟的終端機（例如從行動應用程式）可能不會。`hc get $HC_TERMINAL_ID` 會顯示終端機是否被保留，下面這個指令可以把它設為保留：

```sh
hc keep $HC_TERMINAL_ID
```

### 還原會帶回什麼

工作階段會恢復原狀：

- **權限模式和推理強度。** 這一輪結束時工作階段所處的模式（包括你用 Shift+Tab 切換過的模式），以及它的推理強度。`default` 也會寫出來，所以帳號的 `permissions.defaultMode` 設定不會讓還原的工作階段改用其他模式。
- **`--resume` 不會帶回的啟動旗標。** 你啟動工作階段時給的旗標，例如 `--add-dir`、`--mcp-config`、`--settings`、`--plugin-dir`，以及工具和系統提示詞的旗標。提示詞、`--worktree` 和用來選擇對話的旗標不會帶入。共用的 MCP 伺服器不需要在指令中加旗標，因為 `ccam run` 會再加一次。
- **`--no-auto-switch`。** 用它啟動的工作階段，還原後同樣會[留在原本的帳號](/features/auto-switch#keep-one-session-on-its-account)。
- **只有工作階段本來就能進入時，才會有 bypass 模式。** 如果工作階段是以 `bypassPermissions` 模式啟動（`--dangerously-skip-permissions` 或 `--permission-mode bypassPermissions`），或帶有 `--allow-dangerously-skip-permissions`，這個模式就會恢復。沒有這些條件而啟動的工作階段，不論對話記錄檔寫了什麼，還原時都不會有 bypass。ccam 是從 Claude Code 行程本身的啟動旗標讀取這項資訊，而不是從 hook 的輸入、hook 的環境變數或對話記錄檔讀取，因為工作階段中執行的指令可能偽造或修改這些內容。
- **Windows 上帶回的內容較少。** ccam 在 Windows 上無法讀取另一個行程的啟動旗標，所以指令會帶權限模式和推理強度，但沒有啟動旗標，也絕不會有 bypass。Windows 上的 Herdr 應用程式只有標籤，沒有還原。

ccam 建立這個指令的方式，和換到另一個帳號時（`relay`、`auto_switch`）相同，所以還原和換帳號對相同的旗標處理方式一致。如果某個旗標超出還原指令的限制（herdr 中系統提示詞裡的 `'`，或兩者之中任何一個的參數超過 64 個），指令就只保留權限模式、推理強度和 `--no-auto-switch`。

## 把任務交給你的其他帳號

在 herdr 或 Herdr 應用程式中的 Claude Code 工作階段裡，`ccam agent --pane "<task>"` 會以你的某個帳號，在獨立的視窗中把任務當作互動式 Claude Code 執行。這個帳號也可以是工作階段本身的帳號。你看著它工作，自己回應它的權限提示，它的回答會回到你的工作階段。

你很少需要自己輸入這個指令。安裝 `ccam` 外掛後，用平常的話告訴 Claude Code 即可，例如「在我的另一個帳號上審查這個變更，讓我看著它做」。外掛的技能會讓 Claude Code 在 herdr 和 Herdr 應用程式中都用 `--pane` 啟動代理。`/ccam:agent-driven-development` 會對計畫中的每個任務這樣做。這不需要 `ccam-herdr` 外掛。

**在 herdr 中，**代理會在你旁邊的新窗格中開啟，不搶走焦點。側邊欄會把它命名為 `claude · c3 · agent`。它在等你時，herdr 會顯示通知。代理完成後窗格會保持開啟，後續任務可以重用它。

**在 Herdr 應用程式中，**代理會在你的工作階段下方的輔助終端機中開啟。側邊欄把它顯示為以帳號命名的一列，也就是 `c3`。如果已經有同名的終端機開著，這一列就是 `c3-2`。

- 點擊這一列，可以查看代理在做什麼，並回應它的權限提示。
- 它在等你時，應用程式會把它的分頁和空間標示為需要你處理。
- 它回答之後，ccam 會結束它並移除終端機，所以這一列會消失。你的工作階段會收到回答。
- 達到用量限制時，代理會在新的終端機中改以另一個帳號繼續，ccam 會移除舊的終端機。
- 如果執行失敗或你停止了它，終端機會保留，你可以用 `hc read <terminal>` 讀取。
- 用 `--resume` 追加任務會開啟新的終端機。

在 Herdr 應用程式中，你的工作階段會看到這幾行：

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as c3 in Herdr terminal t5k; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in Herdr terminal t5k is waiting for you
The change drops the last token of every line …
ccam: agent finished as c3; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

第二行會在代理因權限提示而停下來時出現。在 herdr 中，這兩行指出的是窗格而不是終端機：`ccam: agent runs as c3 in herdr pane w1:p4; session …` 和 `ccam: the agent in pane w1:p4 is waiting for you`。

如果你請 Claude Code 啟動另一個 Claude Code，它會透過 ccam 啟動，而不是用 `hc run … claude`，所以代理有帳號，也受 ccam 的限制。在 Herdr 應用程式中，ccam 只處理它自己開啟的終端機，絕不會停止或重新啟動應用程式的引擎。[在 herdr 中](/features/agent#in-herdr)完整說明了 `--pane` 如何運作。

## 限制

- **第一輪結束之前。** Claude Code 會在你送出第一個提示詞之後才寫入對話記錄檔，而不存在的對話無法接續。在這之前重新啟動，不會還原工作階段。帳號標籤或側邊欄名稱已經會顯示。
- **`/clear` 之後立刻。** 新的工作階段還沒有對話記錄檔，所以先前的還原指令會保留到下一輪結束。在這期間重新啟動，會開啟 `/clear` 之前的對話。
- **`claude -w` 工作階段。** Claude Code 把對話存在 worktree 之下，而還原指令在工作階段的資料夾執行，所以 `--resume` 可能找不到它。`--worktree` 旗標不會帶入。
- **Claude Code 先前已結束的窗格（herdr）。** 在這種窗格中啟動新工作階段時送出的側邊欄名稱，herdr 可能會丟掉。名稱會在第一輪結束後顯示。
- **用 `--resume` 或 `--continue` 開啟的工作階段（herdr）。** ccam 一開始就送出指令，但 herdr 可能還沒偵測到 Claude Code，因而拒絕。第一輪結束時會再送一次。在這之前重新啟動，不會還原窗格。
- **較舊的 herdr。** 0.9.2 之前的 herdr 會忽略還原指令。
- **在 Herdr 應用程式給終端機權杖之前建立的終端機。** 這種終端機會得到標籤，但 ccam 無法為它簽署還原記錄。請開啟新的終端機。
- **其他送出還原記錄的程式（Herdr 應用程式）。** 如果 Claude Code 或其他程式開始為同一個工作階段送出自己的還原記錄，以最新的一筆為準。ccam 每一輪之後都會送出一筆，所以留下來的通常是 ccam 的。

這些內容依據 herdr 0.9.5 和 herdr-core 0.1.23 的文件和原始碼。兩者接收回報的方式都可能改變。

## 問題與解決方法

### 每次工作階段開始和每一輪結束都出現 hook 錯誤

外掛比你的 ccam 新，而你的 ccam 還不認得 `ccam hook herdr`（`ccam hook --help` 會顯示你的 ccam 有哪些 hook）。執行 `ccam update`。

### 側邊欄仍顯示 `claude`（herdr）

確認在窗格中 `echo $HERDR_ENV` 會印出 `1`，確認你是用 `ccam <name>` 啟動工作階段（單純的 `claude` 不是 ccam 的），也確認帳號有載入外掛：`ccam ext` 會列出它。在 Claude Code 先前已結束的窗格中，名稱會在第一輪結束後出現（[限制](#limits)）。

### 終端機沒有 `ccam.account` 標籤（Herdr 應用程式）

確認 `echo $HC_TERMINAL_ID` 會印出位址，確認你是用 `ccam <name>` 啟動工作階段，而不是從 + 選單的 Claude 分頁，也確認帳號有載入外掛（`ccam ext`）。標籤需要 `herdr-core` 或 `hc` 在 Claude Code 看得到的 `PATH` 中。從應用程式的終端機用 ssh 連進去的 shell 有 `HC_TERMINAL_ID`，但可能沒有它們，這時 ccam 什麼也不做。

### 重新啟動後，窗格以錯誤的帳號開啟，或根本沒有開啟（herdr）

這段對話還沒有結束過任何一輪，或 herdr 比 0.9.2 舊，或 herdr 的設定中有 `resume_agents_on_restore = false`（[上方](#check-that-it-works)），或 herdr 自己的 Claude Code 整合重新開啟了 ccam 還沒回報過的窗格（[上方](#leave-out-herdr-s-claude-code-integration)）。要手動接續，請在窗格的資料夾中執行 `ccam c2 --resume`。

### 重新啟動後，終端機是空的 shell，或不見了（Herdr 應用程式）

空的 shell 表示這段對話還沒有結束過任何一輪，或是終端機建立於應用程式給終端機權杖之前，或是工作階段不是 ccam 啟動的。不見的終端機沒有被保留：下次請執行 `hc keep $HC_TERMINAL_ID`（[上方](#get-the-conversation-back-after-a-restart)）。要手動接續，請在該資料夾中執行 `ccam c2 --resume`。

### 還原的工作階段少了某個旗標

指令帶的是 Claude Code 行程啟動時使用的旗標。你之後才設定的旗標（例如用 `/add-dir`）不在其中。超出還原指令限制的指令（請見[還原會帶回什麼](#what-a-restore-brings-back)）只會保留權限模式和推理強度。

### `--pane needs herdr or the Herdr app`

如果不是從 herdr 或 Herdr 應用程式中的 Claude Code 工作階段執行，`ccam agent --pane` 會以代碼 2 結束，並顯示這則訊息。請在窗格或終端機中啟動工作階段。在 Herdr 應用程式中，`herdr-core` 或 `hc` 也必須在 `PATH` 中。

### 輔助終端機一直開著（Herdr 應用程式）

ccam 會保留失敗的代理或被你停止的代理的終端機，讓你可以看到原因。用 `hc read t5k` 讀取，看完後用 `hc rm t5k` 移除。代理回答之後，或在用量限制時改以另一個帳號繼續，ccam 會自己移除終端機。

### ccam 無法在終端機中啟動代理（Herdr 應用程式）

ccam 會給出下面三種情況之一：

- `herdr-core could not start the agent in a Herdr terminal (…)` 或 `the Herdr terminal did not start ccam`。終端機中什麼都沒有執行。ccam 會移除它開啟的終端機，改在背景執行任務，就像 `ccam agent` 沒有 `--pane` 時那樣。
- `the agent's ccam in Herdr terminal t5k failed; see it with: hc read t5k`。ccam 在終端機中啟動了，但在 Claude Code 執行之前就失敗了，例如找不到 `claude`。ccam 以代碼 `1` 結束，並保留顯示著錯誤的終端機。
- `herdr-core did not see the agent's Claude Code start in Herdr terminal t5k, so ccam stopped it`。ccam 以代碼 `1` 結束，並保留終端機讓你查看。

## ccam 做了什麼

`ccam hook herdr` 會在工作階段開始時，以及每一輪結束時執行。遇到沒有人操作的工作階段（`claude -p`、背景工作階段）、`ccam agent` 的工作程序、子代理的那一輪，以及不是由 ccam 啟動的工作階段，它會停下來。

- **在 herdr 中，**它會為名稱執行 `herdr pane report-metadata … --display-agent "claude · c2"`；當對話記錄檔存在而且屬於這個帳號時，為還原指令執行 `herdr pane report-agent-session … -- ccam run c2 --resume <id> …`。
- **在 Herdr 應用程式中，**它會執行 `hc label <terminal> ccam.account=c2`，並把同一個指令的還原記錄寫入 Claude Code 所在的終端機。這筆記錄用該終端機自己的權杖簽署，所以應用程式只接受來自該終端機內程式的記錄。

每次呼叫 `herdr` 或 `hc` 給 2 秒，任何失敗都會被忽略，hook 也從不輸出任何內容，所以程式不存在或很慢時，絕不會顯示成 hook 錯誤。它只設定名稱、標籤和還原指令。應用程式為 Claude Code 顯示的狀態（working、idle、blocked）仍由應用程式自己判斷：ccam 絕不回報它。Claude Code 結束時，兩者都會忘掉還原指令。每一輪再送出一次是無害的，被拒絕的回報也因此有機會再試一次。

## 相關內容

- [切換帳號](/features/launch)
- [其他帳號上的子代理：在 herdr 中](/features/agent#in-herdr)
- [為腳本選擇帳號](/features/pick)
- [達到限制時繼續工作](/features/next)
- [安裝 ccam](/docs/install)
