---
title: "其他帳號上的子代理"
description: "ccam agent 會以你的另一個帳號執行 Claude Code 任務的一部分，並傳回 Claude 的回覆，讓一項長時間的任務能分用多個帳號的用量。"
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "9e994d2f3275"
---

Claude Code 內建的子代理會沿用啟動它們的工作階段所用的帳號，所以花的是那個帳號的用量。`ccam agent "<task>"` 則會在同一個資料夾中，以你的另一個帳號用 `claude -p` 執行任務，並印出 Claude 的最後一則回覆。從 Claude Code 工作階段呼叫時，它就像一個花用另一個帳號用量的子代理，所以即使單靠工作階段本身的帳號早就會用完額度，長時間的任務仍能繼續下去。在 [herdr 或 Herdr 應用程式](/guides/herdr)中，它也可以改在獨立的窗格或終端機執行，讓你可以看著它工作，並回應它的權限提示（[在 herdr 中](#in-herdr)）。

## 用法

Claude Code 會透過它的 Bash 工具執行這個指令。安裝 [ccam 外掛](/docs/install#claude-code-plugin)後，直接用一般的話提出要求即可，例如「用我的其他帳號來處理這個任務的各個部分」，或把這句話寫進你的 CLAUDE.md。外掛的技能會告訴 Claude Code：在背景啟動每個代理、寫出能獨立理解的任務，並讓修改檔案的代理各自負責自己的部分，或使用各自的 git worktree。

### 把任務交給代理

```sh
ccam agent "find why TestParse fails and fix it; reply with what you changed"
ccam agent --json < task.md
```

`ccam agent "<task>"` 會在這個資料夾中，以另一個帳號用 `claude -p` 執行任務，並等到任務完成。選項後面的文字會合併成一項任務；沒有任何文字時，ccam 會像第二行那樣，從標準輸入讀取任務。Claude 的最後一則回覆會寫到標準輸出，以 `ccam:` 開頭的行則寫到標準錯誤，列出所用的帳號和工作階段：

```console
$ ccam agent "summarize what internal/usage does"
ccam: agent runs as work (12% of its 5 hours used); session 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
internal/usage looks up the 5-hour and weekly usage of every account …
ccam: agent finished as work; follow up with: ccam agent --resume 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

`--json` 則改為印出 `{account, session_id, result, is_error, accounts}`，其中 `accounts` 列出這項任務用過的每個帳號。

結束代碼：claude 本身的結束代碼（代理完成時為 `0`）；除了呼叫端之外沒有任何帳號還有額度時為 `75`（`EX_TEMPFAIL`；使用 `--pane` 時，則是完全沒有帳號還有額度時）；其他錯誤（例如代理嘗試啟動另一個代理）為 `1`。

**Team 和 Enterprise 席位。** `ccam agent` 會自行選擇帳號。在同一個 Claude Team 或 Enterprise 組織內，它會在另一個席位上執行任務，這可能違反 Anthropic 的條款。依賴這項功能之前，請先閱讀[常見問題](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)，並向你所屬的組織和 Anthropic 確認。

### 選擇模型

```sh
ccam agent --model opus -- "-v breaks the parser: find out why"
```

`--model` 設定代理使用的模型，這時選擇帳號也會把該模型的每週區間考慮進去。沒有這個選項時，代理會使用帳號的預設模型。如果任務以 `-` 開頭，請把它放在 `--` 後面，免得 ccam 把它當成選項。

### 交辦後續任務

```sh
ccam agent --resume 7f3c9a2e-… "now add a test for it"
```

`--resume <id>` 會以後續任務接續先前某個代理的對話。id 就是代理第一行和最後一行 `ccam:` 訊息中列出的工作階段。ccam 會在代理原本執行的資料夾中執行後續任務；原本執行的帳號還有額度時就用它，否則改用另一個帳號（[運作方式](#how-it-works)第 5 步）。

### 改變執行任務的帳號

```sh
ccam agent --strategy expiring "…"
ccam agent --wait=1h "…"
```

`ccam agent` 選擇帳號的方式和 [`ccam pick`](/features/pick) 相同，也接受相同的選項：

- `--max-usage <1-100>`：用量低於這個值的帳號優先。沒有這個選項時，使用 `auto_max_usage`；連它也沒有設定時為 100。
- `--strategy headroom|expiring|expiring-weekly|balance`：[選擇規則](/docs/account-selection#choosing-by-usage)。沒有這個選項時，使用 `auto_strategy`；連它也沒有設定時為 `headroom`。
- `--cross-org`：也可以用其他組織的帳號執行。沒有這個選項時由 `cross_org` 決定；你沒有設定的話，它就是關閉的。
- `--wait[=<duration>]`：沒有任何帳號還有額度時，等到第一個帳號重設，而不是以代碼 75 結束；最多等待 5 小時，或像第二行那樣，在 `=` 之後指定等待時間。

### 預覽選擇結果

```sh
ccam --dry-run agent "…"
```

`--dry-run` 會印出 ccam 會選的帳號和要執行的指令，但不會實際執行。

### 一次把整份計畫交給其他帳號

ccam 外掛的技能 `/ccam:agent-driven-development` 執行實作計畫的方式，和 superpowers 的 subagent-driven development 相同：每項任務各有一個實作者，每項任務之後各有一次審查，最後再做一次全面審查。不同的是，它用 `ccam agent` 啟動其中每一個，所以計畫的用量會分散到你的其他帳號，而不是花在工作階段本身的帳號上。要修正審查發現的問題時，它會用 `--resume` 接著交辦給同一個代理，讓代理保有它的對話。沒有任何帳號還有額度時（結束代碼 75），這項工作改由工作階段自己的子代理處理。外掛的安裝方式請參閱 [Claude Code 外掛](/docs/install#claude-code-plugin)；如果已經安裝，請[更新外掛](/docs/skills#3-update-or-remove)。

### 查看代理

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

`ccam agent --list` 會列出最近 24 小時內的代理，以及仍在執行的代理（不論多久以前啟動），最新的排在最前面。每個代理會顯示帳號、狀態、啟動時間和任務；任務是你交辦內容的第一行，最多截取 80 個字元。

```console
$ ccam agent --list
Account  State               Started  Task
work     running pane w1:p4  3m ago   Task 4: add the --list flag to ccam agent
work     running             8m ago   Review task 3: spec compliance and code quality
side     moved               12m ago  Review task 3: spec compliance and code quality → work
side     done                42m ago  Task 3: record the title and the caller session
work     failed              1h ago   Task 2: print the agent state in a table
```

狀態如下：

- `starting`：以 `--pane` 啟動的代理正在窗格中開啟它的 Claude Code，還沒開始處理任務。
- `running`：代理正在工作。在 herdr 窗格或 Herdr 應用程式終端機中的代理會在狀態後面顯示 `pane <id>`，就像上面的第一列。
- `waiting`：它的帳號達到用量限制，而且沒有其他帳號還有額度，所以它在等待其中一個帳號重設（`--wait`）。
- `done`：已完成。
- `failed`：以錯誤結束，或是已經沒有可以繼續的帳號。
- `moved`：它的帳號達到用量限制，對話改以另一個帳號繼續。任務欄會以 `→ <account>` 結尾，繼續執行的那一次是獨立的一列，就像上面的第二個 `work` 列。
- `stopped`：執行被中斷，或是它的 `ccam agent` 被終止。

`--session <id>` 會把清單限定在該 Claude Code 工作階段啟動的代理（不論多久以前），而且可以重複指定；`$CLAUDE_CODE_SESSION_ID` 是執行這個指令的工作階段的 id。沒有代理時，它會印出 `No agents for this session.`；沒有加 `--session` 時則印出 `No agents in the last 24 hours.` `--json` 會印出一個物件清單（沒有代理時為 `[]`），鍵為 `session_id`、`account`、`caller`、`caller_session`、`title`、`cwd`、`state`、`moved_to`、`follows`、`pane`、`started_at` 和 `ended_at`（代理執行中或等待中，或被終止時為空）。`follows` 是這次執行所接續的那次執行的工作階段 id：也就是它在用量限制時從哪一次執行接下去，或是 `--resume` 指定的那一次；第一次執行時為空。`pane` 是以 `--pane` 啟動的代理所在的 herdr 窗格或 Herdr 應用程式終端機，其他代理為空：

```json
[
  {
    "session_id": "7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f",
    "account": "work",
    "caller": "main",
    "caller_session": "c0ffee00-1111-4222-8333-444455556666",
    "title": "Task 4: add the --list flag to ccam agent",
    "cwd": "/home/me/project",
    "state": "running",
    "moved_to": "",
    "follows": "",
    "pane": "",
    "started_at": "2026-12-05T00:27:10Z",
    "ended_at": ""
  }
]
```

在 Claude Code 中，`ccam-agents` 外掛會在對話旁的窗格顯示這個工作階段的這份清單，以樹狀呈現，其中包含 Claude Code 自己的子代理，接續另一次執行的執行會掛在它的下面；狀態列則顯示執行中的代理數量。請參閱[代理窗格](/docs/install#agents-pane)。

## 在 herdr 中

[herdr](https://github.com/ogulcancelik/herdr) 是供寫程式的代理使用的終端機多工器，Herdr 應用程式則是用來執行它們的桌面應用程式（[搭配 ccam 使用 herdr 和 Herdr 應用程式](/guides/herdr)）。從 herdr 窗格或 Herdr 應用程式終端機中的 Claude Code 工作階段，`--pane` 會讓代理以互動式 Claude Code 的形式，在你旁邊的新窗格執行（在 Herdr 應用程式中，是你的工作階段下方的輔助終端機），讓你可以看著它工作，並回應它的權限提示：

```sh
ccam agent --pane "review the parser change; reply with what is wrong"
ccam agent --pane --json < task.md
```

窗格開啟時不會搶走焦點，herdr 的側邊欄會把它命名為 `claude · <account> · agent`；這不需要 [ccam-herdr 外掛](/guides/herdr)。同一個工作階段啟動的更多代理，會堆疊在最新一個開啟中的代理窗格下方，所以你自己的窗格只會變窄一次。在 Herdr 應用程式中，側邊欄會把代理顯示為以帳號命名的輔助列，點擊這一列就能看著它工作。標準錯誤中的行會指出窗格：

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as side in herdr pane w1:p4; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in pane w1:p4 is waiting for you
The change drops the last token of every line …
ccam: agent finished as side; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

第二行會在代理因權限提示而停下來時出現，第三行是代理的最後一則回覆。在 Herdr 應用程式中，前兩行指出的是終端機而不是窗格。

- **帳號。** ccam 選擇帳號的方式和 [`ccam pick`](/features/pick) 相同，選項也和上面一樣，而呼叫它的工作階段的帳號也是候選之一。選中它時，標準錯誤會印出 `(this session's account)`。登入同一個 Claude 帳號的其他資料夾仍然排除在外，其他組織也一樣，除非你加上 `--cross-org`。沒有 `--pane` 時，`ccam agent` 仍然絕不會以呼叫它的帳號執行。代理只會沿用呼叫端工作階段的權限模式和推理強度，不會更多，如[下方](#how-it-works)所述。
- **權限提示。** 你在窗格中回應它們。代理因權限提示而停下時，herdr 會顯示通知 `ccam: agent on <account> needs you`，ccam 會印出 `ccam: the agent in pane <pane> is waiting for you`。Herdr 應用程式不顯示通知，而是把該終端機的分頁標示為需要你處理。呼叫代理的 Claude Code 工作階段不會替你回應。
- **關於任務的問題。** 代理執行時沒有 AskUserQuestion 工具，所以它會把這類問題寫在回覆裡，這則回覆會作為結果回到呼叫端的工作階段。那個工作階段再用 `--resume` 回答。
- **結束時。** ccam 會等代理的這一輪結束，然後結束代理的 Claude Code；在窗格中按 Esc 中斷代理不算結束，所以 ccam 會繼續等它的下一則回覆。窗格會保持開啟，顯示一行 ccam 說明代理如何結束的訊息，接著是代理的最後一則回覆。輸出和沒有 `--pane` 時相同，`--json` 則多了窗格：`{account, session_id, result, is_error, accounts, pane}`。在 Herdr 應用程式中，代理回答之後，或在用量限制時改以另一個帳號繼續之後，ccam 會移除終端機；執行失敗或被停止後則會保留終端機，讓你可以在終端機中看到原因。
- **後續任務。** `ccam agent --pane --resume <id> "<follow-up>"` 會在同一個窗格仍然開著、而且其中的 shell 停在提示符號處時，在同一個窗格中重新開啟這段對話。如果你關閉了該窗格，或在裡面啟動了別的程式，ccam 會改開新窗格。代理結束時 ccam 不會關閉 herdr 窗格。不再需要窗格時，用 `herdr pane close <pane>` 關閉它；ccam 只處理自己開啟的窗格。Herdr 應用程式每次追加任務都會開啟新的終端機。
- **達到用量限制時，**對話會改以另一個帳號繼續，和沒有 `--pane` 時一樣：如果窗格中的 shell 已回到提示符號處，就在同一個窗格中繼續，否則在新窗格中繼續（在 Herdr 應用程式中一律是新的終端機）。用 `--wait` 等帳號重設之後，對話一律在新窗格中繼續，因為這段期間你可能已經用過舊窗格了。
- **窗格無法啟動 ccam 時（herdr）。** ccam 是把一行簡短的 `ccam` 指令輸入窗格的 shell 來啟動代理，所以 `ccam` 必須在那個 shell 的 `PATH` 中。窗格沒有執行它時，ccam 會關閉這次執行開啟的窗格（`--resume` 重用的窗格會保持開啟），在標準錯誤說明原因，改在背景執行任務。ccam 已在窗格中啟動，但 herdr 認不出代理的 Claude Code 時，ccam 會停止它、關閉窗格，並以代碼 `1` 結束。窗格中的 ccam 在 Claude Code 執行之前就失敗時（例如找不到 `claude`），窗格會帶著該錯誤保持開啟，ccam 以代碼 `1` 結束。Herdr 應用程式用完整路徑啟動 ccam，不經過 shell，所以在那裡 ccam 不必在任何 PATH 中。它失敗時的結果相同：沒能啟動 ccam 的終端機會被移除，任務改在背景執行；ccam 或 Claude Code 失敗的終端機會保留下來，讓你查看。
- **在 herdr 之外和 Windows 上。** 在 herdr 窗格和 Herdr 應用程式終端機之外使用 `--pane` 會以代碼 `2` 結束。在 Windows 上，它會在背景執行代理，並在標準錯誤說明，因為那裡的 Claude Code 只能靠終止行程來結束。

安裝 [ccam 外掛](/docs/install#claude-code-plugin)後，只要 Claude Code 在 herdr 或 Herdr 應用程式中執行，外掛的技能和 `/ccam:agent-driven-development` 啟動的代理就會加上 `--pane`，並在用完後關閉它們開啟的 herdr 窗格（Herdr 應用程式的終端機由 ccam 自己移除）。如果已經安裝外掛，請[更新外掛](/docs/skills#3-update-or-remove)。

## 運作方式

1. **不使用呼叫端的帳號。** 呼叫 `ccam agent` 的帳號（ccam 啟動的工作階段所用的帳號，否則是 `CLAUDE_CONFIG_DIR` 指定的資料夾對應的帳號，再不然就是這個資料夾會啟動的帳號）絕不會執行代理（使用 [`--pane`](#in-herdr) 時除外）；登入同一個 Claude 帳號、與它共用限制的其他資料夾也不會。除非 `--cross-org` 另有指定，代理會留在呼叫端所屬的[組織](/docs/account-selection#staying-in-one-organization)內。
2. **選擇方式和 `ccam pick` 相同。** 查詢用量的方式和 [`ccam pick`](/features/pick) 一樣；只要還有足夠多的帳號有額度，彼此相隔 2 分鐘內啟動的代理就會分到不同的帳號。
3. **只沿用工作階段的權限，不會更多。** `claude -p` 執行時沒有人可以即時允許工具，所以代理會沿用呼叫它的工作階段的權限模式和推理強度。從終端機執行時，適用 Claude Code 的預設模式和你設定中的權限規則。`ccam agent` 沒有任何能給予更多權限的選項。
4. **達到用量限制時，對話會換個帳號繼續。** 代理的帳號達到限制時，ccam 會像[外掛的 hook](/features/usage#the-limit-record) 那樣記錄這次限制，再以剩餘額度最多的帳號繼續同一段對話：Claude Code 會把對話複製過去（`--resume <file> --fork-session`），第一則訊息是「Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.」每個帳號只會嘗試一次。
5. **每段代理對話都會記錄下來**，存放在 `~/.local/state/ccam/agent/<session id>.json`（保留 30 天），內容包括帳號、資料夾、任務標題、呼叫它的帳號和 Claude Code 工作階段、狀態、它所接續的工作階段（`follows`，從另一次執行接下去時才有）、它執行所在的 herdr 窗格或 Herdr 應用程式終端機（`--pane`），以及開始和結束時間。代理執行期間，它的 `ccam agent` 會在記錄旁持有一個鎖檔 `<session id>.lock`；`--list` 就是靠它分辨執行中的代理和已被終止的代理，並不會讀取代理的輸出。`--resume <id>` 會在原本的資料夾中接續對話；原本執行的帳號還有額度時就用它，否則改用另一個帳號。[`ccam next --continue`](/features/next) 會略過代理的對話，所以接續的始終是你自己的對話。

## 安全性和特殊情況

- 代理無法再啟動自己的代理：ccam 會以 `CCAM_AGENT=1` 標記它，而 `ccam agent` 在代理裡會拒絕執行。
- 停止 `ccam agent`（按 Ctrl+C、收到訊號，或 Claude Code 中斷這個指令）也會一併停止代理。使用 `--pane` 時，這會結束代理的 Claude Code，並讓它的窗格或終端機保持開啟。
- 代理看不到呼叫它的對話，只看得到自己的任務。
- 同時編輯相同檔案的代理會覆寫彼此的成果。請讓每個代理負責任務中各自的部分，或使用各自的 git worktree。
- 呼叫端的工作階段移到另一個帳號時（[`auto_switch`](/features/auto-switch)），它啟動的代理也會跟著停止。不過它們的對話仍會保留：`--resume <id>` 可以接續。
- `agent` 是指令名稱，所以新帳號不能命名為 `agent`；已經存在的同名帳號仍可用 `ccam run agent` 啟動。

## 相關內容

- [ccam 如何選擇帳號](/docs/account-selection)
- [為腳本選擇帳號](/features/pick)
- [達到限制時繼續工作](/features/next)
- [所有帳號的背景工作階段](/features/agents)
