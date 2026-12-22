---
title: "技能與外掛"
metaTitle: "ccam 的 Claude Code 技能與外掛"
description: "安裝 ccam 的 Claude Code 外掛，並了解每個技能和指令做什麼、什麼時候用，以及要對 Claude 說什麼才能啟動它。"
updated: 2026-12-22
order: 7
translation: machine
sourceHash: "834faec1b4ae"
---

`ccam` 是在終端機中輸入的指令。它的外掛把 ccam 帶進 Claude Code，讓你可以用一般的話來問，例如：「哪個帳號還有額度？」、「這件事交給我的其他帳號做」、「為什麼這個技能在這裡找不到？」Claude 會替你執行對應的 `ccam` 指令。

外掛共有三個，多數人只需要第一個。

| 外掛 | 用途 | 加入的內容 |
| --- | --- | --- |
| `ccam` | 在 Claude Code 中處理你的帳號 | `ccam` 技能、`/ccam:usage`、`/ccam:switch`、`/ccam:ext`、`/ccam:agent-driven-development`，以及達到用量限制時的通知 |
| `ccam-agents` | 查看替這個工作階段工作的代理 | 對話旁的窗格、`/ccam-agents` |
| `ccam-herdr` | 在 herdr 或 Herdr 應用程式中使用 ccam | herdr 側邊欄和 Herdr 應用程式終端機上的帳號名稱，以及重新啟動後仍能回來的對話 |

技能是一組說明，Claude 在你的要求符合時會去讀它，所以你不必記住它的名稱。以 `/` 開頭的指令則要自己輸入。你的要求符合時，Claude 也可能自己啟動 `/ccam:usage`、`/ccam:ext` 和 `/ccam:agent-driven-development`。`/ccam:switch` 只有在你自己輸入時才會執行。

## 我需要哪一個？

| 你想要 | 使用 |
| --- | --- |
| 查看哪個帳號還有額度 | [`/ccam:usage`](#ccam-usage-see-every-account-s-usage)，或直接問 Claude |
| 在另一個帳號上繼續這段對話 | [`/ccam:switch`](#ccam-switch-continue-on-another-account) |
| 讓其他帳號分擔大型任務的一部分 | [`ccam` 技能](#the-ccam-skill-ask-in-plain-words)：「這件事交給我的其他帳號做」 |
| 執行一份寫好的計畫，每項任務完成後都做審查 | [`/ccam:agent-driven-development`](#ccam-agent-driven-development-carry-out-a-plan) |
| 找出某個帳號為什麼少了技能或 MCP 伺服器 | [`/ccam:ext`](#ccam-ext-find-out-what-is-missing) |
| 查看哪些代理正在執行，以及各自用哪個帳號 | [`ccam-agents`](#the-ccam-agents-plugin-watch-the-agents) |
| 在 herdr 或 Herdr 應用程式中分辨各個帳號 | [`ccam-herdr`](#the-ccam-herdr-plugin-names-and-restores) |

## 安裝外掛

你需要先安裝 ccam 本身（[安裝 ccam](/docs/install)），而且 `ccam` 必須位於 Claude Code 看得到的 `PATH` 中。下面的指令需要 Claude Code 2.1.292 或更新版本；執行 `claude update` 就能取得最新版本。

### 1. 安裝

用 ccam 啟動 Claude Code，例如 `ccam work`，然後在提示中輸入：

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

另外兩個外掛只有在需要時才安裝：

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

```text
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

你也可以從 shell 安裝。ccam 會把帳號名稱之後的所有內容都傳給 Claude Code：

```sh
ccam work plugin install ccam --marketplace jhyunwoo/ccam
```

已經開啟的工作階段可能要重新啟動後才會載入外掛。

### 2. 確認哪些帳號有這個外掛

透過群組共用擴充功能和 `settings.json` 的帳號（`default` 群組就是如此），都會載入你只安裝一次的外掛。`ccam ext` 會列出哪些帳號有它：

```console
$ ccam ext
Plugins
             personal  work     side
  ccam@ccam  default   default  -
```

`default` 表示帳號從該群組取得外掛，`account` 表示外掛在帳號自己的資料夾中。`-` 表示該帳號沒有這個外掛：請啟動那個帳號（`ccam side`），也在那裡安裝。`(off)` 表示已安裝但已關閉；請在該帳號的工作階段中用 `/plugin` 開啟。

### 3. 更新或移除

要取得新版本，請輸入 `/plugin`，在 **Installed** 分頁中開啟該外掛並選擇 **Update now**，或在 shell 中執行：

```sh
ccam work plugin update ccam@ccam
```

外掛和 ccam 來自同一個儲存庫，新的技能可能會用到 ccam 的新選項，所以也請執行 `ccam update`。

要移除外掛，請在工作階段中輸入下面的指令。如果只想暫時關閉，請使用 **Installed** 分頁。

```text
/plugin uninstall ccam@ccam
```

更新後請重新啟動工作階段。透過群組共用外掛的帳號，變更也是共用的：你在其中一個帳號更新、關閉或移除外掛，所有帳號都會跟著改變。

## ccam 技能：用一般的話來問

這是你最常用到的技能，而且不必呼叫它。你談到帳號、用量限制或平行工作時，Claude 就會去讀它。它會告訴 Claude 哪個 `ccam` 指令能回答你的問題，又有哪些指令必須留給你自己執行。

**使用時機**

- 即將開始一件大事，想知道哪個帳號還有足夠的額度；
- 單一任務太大，會用完這個帳號的 5 小時限制；
- 有好幾項彼此獨立的工作，例如要修三個套件的測試；
- 想請一個沒看過你對話的代理，對某項變更提供另一種看法；
- 某個技能或 MCP 伺服器在一個帳號能用，在另一個帳號卻不能用。

**可以這樣說**

```text
Which of my accounts has the most room right now?
```

```text
Use my other accounts for this: review internal/api, internal/db and internal/web
separately, then give me one list of problems.
```

```text
Have an agent on another account review my uncommitted changes. It should only read.
```

第二個和第三個要求，Claude 會用 [`ccam agent`](/features/agent) 啟動代理。每個代理都以你的另一個帳號執行，使用相同的資料夾和與你的工作階段相同的權限模式，用量也算在那個帳號上。Claude 會等它們回覆，再把結果整合起來。

**交辦工作之前**

- **讓代理能修改檔案。** 代理無法向你詢問權限。在預設的權限模式下，它可以讀取，但不能修改檔案或執行測試。如果需要，請先按 Shift+Tab，把你的工作階段切換成 `acceptEdits` 或 `auto`。在 `acceptEdits` 下，代理只會執行你的 `permissions.allow` 規則允許的指令。
- **了解哪些帳號能幫忙。** ccam 只會使用同類的帳號：從 Team 或 Enterprise 席位出發，使用同一個組織的其他席位；從個人方案出發，使用你的其他個人方案。API 金鑰帳號不會被使用。
- **確認使用條款。** 把工作交給另一個席位執行，可能違反 Anthropic 的服務條款。請先閱讀[常見問題](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)。

如果想讓 Claude 不用每次被要求，就主動這樣做，請把它寫進你的 `CLAUDE.md`：

```markdown
For big tasks, hand independent parts to my other accounts with `ccam agent`.
```

**注意事項**

- 代理看不到你的對話。Claude 會替它寫出一項能獨立理解的任務，所以你說得越清楚，結果就越好。
- 同時修改同一個檔案的代理會互相覆蓋。請要求分成互不重疊的部分。
- 在 herdr 和 Herdr 應用程式中，每個代理都會在自己的窗格或終端機中開啟。你可以在那裡回應它的權限提示，它也可能以你目前使用的帳號執行。
- 交辦工作本身也要花一些時間和用量。小任務就讓 Claude 直接做。
- 這個技能會讓 Claude 建議你執行登入或移動檔案的指令，例如 `ccam add`、`ccam login` 或 `ccam migrate`，而不是自己執行。它也會要求 Claude 絕不替你開啟[自動切換](/features/auto-switch)。

## /ccam:usage：查看每個帳號的用量

Claude 會查詢你所有帳號的 5 小時用量和每週用量，並用一兩句話告訴你哪個帳號剩餘額度最多、哪些帳號接近限制，以及限制什麼時候重設。

**使用時機：** 想在不離開對話的情況下快速確認，例如開始長時間的任務之前、把工作交給其他帳號之前，或是回答開始提到限制的時候。

```text
/ccam:usage
```

**注意事項**

- 想看完整的表格，請在 Claude Code 的提示中輸入 `! ccam usage`，或在 shell 中執行 `ccam usage`。已達限制、Claude 無法再寫出摘要時，這樣也行得通。
- 想隨時看到這些數字，請把它們放進[狀態列](/features/usage#usage-in-the-status-line)。

## /ccam:switch：在另一個帳號上繼續

把這段對話交給另一個帳號。你可以從停下來的地方繼續，而且保有整段對話。

**使用時機**

- 這個帳號已達限制或快到了，而你不想等到重設；
- 你一開始用錯了帳號，想改用正確的帳號繼續這段對話。除非兩個帳號共用對話記錄，否則原本的對話仍留在第一個帳號中。

```text
/ccam:switch
/ccam:switch side
```

接著輸入 `/exit`，並在同一個資料夾中執行：

```sh
ccam next --continue
```

如果你沒有指定帳號，ccam 會依順序選下一個，即使它幾乎已滿也一樣。如果想換到剩餘額度最多的帳號，請改為執行：

```sh
ccam next --auto --continue
```

**注意事項**

- 已達限制時也能使用，因為它會在任何內容送到 Claude 之前就結束這一輪。
- 只有你能執行它。Claude 無法用這個指令自己切換帳號。
- 如果你指定的帳號不在這段對話所屬的組織中（例如在 Team 席位上工作時指定個人方案），ccam 會先詢問。
- 在 `config.toml` 中設定 `relay = true` 後，ccam 在 Linux 和 macOS 上會替你完成 `/exit` 和第二個指令（[接力](/features/next#relay)）。
- 對話很長時，`ccam next --continue --brief` 會從摘要開始一段新的對話，讓另一個帳號花的用量少很多。

工作階段在限制處停下時，外掛也會通知你；支援桌面通知的終端機會顯示桌面通知。請參閱[在限制處繼續](/features/next#inside-claude-code)。

## /ccam:ext：找出缺少了什麼

Claude 會檢查每個帳號載入了哪些技能、指令、外掛、MCP 伺服器和 hook，以及各自的來源。接著它會告訴你哪裡壞了，以及用哪個指令可以修復。

**使用時機**

- 某個技能、指令或 MCP 伺服器在一個帳號能用，在另一個帳號卻不能用；
- 剛安裝了某個東西，想知道哪些帳號取得了它；
- 某個 MCP 伺服器要求你在其中一個帳號重新登入。

```text
/ccam:ext
```

**注意事項**

- 它只做檢查。想看完整的清單，請在 shell 中執行 `ccam ext`。要修復損壞的連結，請執行 `ccam doctor --fix`；要共用某個帳號自己新增的伺服器，請執行 `ccam mcp import <account> <server>`。
- [每個帳號的擴充功能](/features/ext)說明了每一欄，以及它可能回報的每種問題。

## /ccam:agent-driven-development：執行計畫

用你的其他帳號，逐項任務執行一份寫好的實作計畫。每項任務由一個代理寫程式、測試並提交，再由另一個代理審查。重要的問題會先修正並再次審查，才會開始下一項任務，最多進行五輪。小問題和五輪後仍未解決的問題會記下來留到最後，屆時再由一個代理審查整個分支。

**使用時機**

- 你有一份包含多項任務的計畫，而且任務之間的相依性不高；
- 工作太長，一個帳號的限制不夠用；
- 你希望每個步驟都由沒有寫過它的代理審查。

**這些情況請改用其他做法：** 還沒有計畫（請先請 Claude 寫一份）、變更很小，或任務糾纏得太緊，必須一次做完。每項任務之後都審查，花的用量比在一段對話中全部做完還多。

**使用方式**

1. 把計畫放在檔案中，而且要在至少有一次提交的 git 儲存庫裡。每項任務都需要一個標題，例如 `## Task 1: Add the parser`，其中要使用英文的 `Task`。你可以請 Claude 寫：`Write an implementation plan to docs/plan.md, with a heading "## Task N: …" for each task.`
2. 閱讀計畫並加以修正。之後 Claude 會一路做下去，不會每一步都詢問。
3. 按 Shift+Tab，把權限模式設為 `acceptEdits`、`auto` 或 `bypassPermissions`。代理會取得與你的工作階段相同的模式，在預設模式下它們不能修改檔案。在 `acceptEdits` 下，這些帳號還需要有涵蓋你的測試和提交指令的 `permissions.allow` 規則。
4. 啟動它：

```text
/ccam:agent-driven-development docs/plan.md
```

**注意事項**

- 它會在獨立的 git worktree 或分支上進行，而不是在 `main` 上，除非你同意。
- 遇到無法復原、涉及安全性，或會影響到自己分支以外的事情（例如合併，或推送到共用分支），以及計畫模糊到無法照著做時，它會停下來詢問。其他事情都由它自己決定。最後它會列出這些決定，並詢問要怎麼處理這個分支。
- 進度記錄在你儲存庫的 `.ccam/add/` 中，git 會忽略它。中斷之後要繼續，請在同一個資料夾中再輸入一次相同的指令。
- 能幫忙的帳號和 [`ccam` 技能](#the-ccam-skill-ask-in-plain-words)相同，適用的條款也相同。
- 沒有其他帳號還有額度時，這一步改由工作階段自己的子代理執行。
- 它改編自 superpowers 外掛的一個技能（subagent-driven development）。你不需要安裝那個外掛。

## ccam-agents 外掛：查看代理

在對話旁開啟一個窗格，以一棵樹顯示替這個工作階段工作的代理：你其他帳號上的代理（附上各自使用的帳號），以及 Claude Code 自己的子代理。每個代理都有它的狀態、已執行多久和任務。狀態列會顯示有幾個正在執行。

**使用時機：** 一次把工作交給好幾個代理，或正在執行計畫，而你想直接看出進度，不必問 Claude。

```text
/ccam-agents
```

**注意事項**

- 終端機寬度至少 144 欄時，窗格會在第一個代理出現時自動開啟。不論寬度多少，都可以用這個指令開啟它。
- 它需要支援 mod 的 Claude Code 版本。沒有的話，`ccam agent --list` 會列出在你其他帳號上執行過的代理。
- [代理窗格](/docs/install#agents-pane)說明了各個符號的意思。

## ccam-herdr 外掛：名稱與還原

適合在 herdr 或 Herdr 應用程式中同時執行多個工作階段的人。herdr 的側邊欄會顯示每個工作階段以哪個帳號執行。Herdr 應用程式則把帳號存成終端機上的標籤，可以用 `hc get $HC_TERMINAL_ID` 印出；它的側邊欄不會顯示帳號。重新啟動之後，至少完成過一輪對話的工作階段，會以同一個帳號、在同一段對話中回來（Windows 上的 Herdr 應用程式除外）。

**使用時機：** 你在 herdr 或 Herdr 應用程式中同時開著好幾個帳號。在這兩個程式之外，它什麼都不做。

沒有要輸入的指令：從你下一次用 `ccam <name>` 啟動的工作階段開始，它就會運作。[在 herdr 和 Herdr 應用程式中使用 ccam](/guides/herdr) 列出了它需要的版本，以及確認它有運作的方法。

## 整合起來用

**大型任務之前。** 輸入 `/ccam:usage`。如果這個帳號快滿了，就改用另一個帳號開始工作（`ccam side`），或請 Claude 把工作分給你的其他帳號。

**工作到一半達到限制。** 輸入 `/ccam:switch`，然後輸入 `/exit`，再執行 `ccam next --auto --continue`。如果想讓 ccam 替你完成這一切，請先閱讀[自動切換](/features/auto-switch)，包括 Anthropic 的條款怎麼說。

**需要花一整天的功能。** 請 Claude 寫一份計畫，閱讀後再執行 `/ccam:agent-driven-development`。安裝了 `ccam-agents` 的話，可以在窗格中追蹤進度。

**只有一個帳號有的新 MCP 伺服器。** 輸入 `/ccam:ext`，然後執行 Claude 建議的指令。

## 技能沒有反應時

1. 輸入 `/`，在清單中找 `ccam:`。如果找不到，表示外掛沒有載入：請在 shell 中執行 `ccam ext`，查看 `Plugins` 的部分。
2. 重新啟動工作階段。在工作階段開啟期間安裝或更新的外掛，可能還沒有載入。
3. 在 Claude Code 的提示中輸入 `! ccam version`。如果找不到指令，請把 ccam 的資料夾加進 `PATH`（[安裝 ccam](/docs/install)），再重新啟動 Claude Code。
4. 如果 Claude 自己做了這件事，但你希望由其他帳號來做，請明確地說：「用 `ccam agent`」。你也可以輸入 `/ccam:ccam`，讓 Claude 讀取這個技能。
5. 執行 `ccam doctor`。它會找出損壞的連結、登入資訊和外掛路徑。
