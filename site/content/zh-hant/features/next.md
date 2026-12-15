---
title: "達到限制時繼續工作"
description: "帳號達到用量限制時，ccam next --continue 會把對話帶到另一個帳號，/ccam:switch 會把對話交接出去，--fallback 則會重新執行 -p 工作。"
updated: 2026-12-15
order: 4
translation: machine
sourceHash: "35e434494015"
---

Claude Code 因用量限制而停止時，你可以等待重設，也可以馬上改用你的另一個帳號繼續。ccam 提供四種繼續的方式：

- `ccam next --continue` 會以另一個帳號開啟這個資料夾的上一段對話，不論兩個帳號是否共用對話記錄（[見下文](#continue)）。單純的 `ccam next` 則以下一個帳號開啟新的工作階段。
- 在 Claude Code 中，[ccam 外掛](#inside-claude-code)會在工作階段因限制而停止時通知你，`/ccam:switch` 則能把對話交接出去。
- 開啟[自動切換](/features/auto-switch)時（Linux 和 macOS），如果 Claude Code 因限制而停止互動式工作階段，ccam 會自行把它移到別的帳號。
- 執行 `claude -p` 的腳本可以用 `ccam --fallback`，以另一個帳號重新執行同一個指令（[見下文](#run-again-at-the-limit)）。

## 用法

### 切換到下一個帳號

```sh
ccam next
```

`ccam next` 會以下一個帳號開啟新的 Claude Code 工作階段，也就是依編號順序，或在 `use_priority = true` 時依[優先順序](/docs/account-selection#priority)，排在你上次使用的帳號之後的已登入帳號。ccam 會在標準錯誤印出 `→ <from> → <to>` 表示這次切換，再用和 `ccam <name>` 相同的方式，以新帳號啟動 Claude Code。`<from>` 是你上次使用的帳號；加上 `--continue` 時，則是這段對話所屬的帳號。

**Team 和 Enterprise 席位。** 自動選擇帳號（`ccam next`、`--fallback`、`ccam pick`、`ccam agent`、儀表板的 `n`，以及你開啟後的 [`auto_switch`](/features/auto-switch)）也會在同一個 Claude Team 或 Enterprise 組織的席位之間切換，這可能違反 Anthropic 的條款。依賴這項功能之前，請先閱讀[常見問題](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)，並向你所屬的組織和 Anthropic 確認。

### 選擇剩餘額度最多的帳號

```sh
ccam next --auto
ccam next --auto --max-usage 80
ccam next --auto --strategy balance
```

`--auto` 會像 `ccam usage` 一樣同時查詢所有帳號的用量，選出剩餘額度最多的已登入帳號，並略過用量已達 100% 的帳號（[選擇方式](/docs/account-selection#choosing-by-usage)）。這時 `→` 那一行會附上選擇的理由。有兩個選項會改變帳號的排序方式：

- `--max-usage <1-100>`：用量低於這個值的帳號優先；只有在沒有任何帳號低於這個值時，才考慮其他帳號。沒有這個選項時，使用 `config.toml` 中的 `auto_max_usage`；連它也沒有設定時為 100。
- `--strategy headroom|expiring|expiring-weekly|balance`：`headroom` 會在 5 小時用量與最低值相差不超過 3 個百分點的帳號中，選每週用量最少的帳號；`expiring` 選 5 小時區間最早重設的帳號；`expiring-weekly` 選每週區間最早重設的帳號；`balance` 選平均每天剩餘每週額度最多的帳號（[策略](/docs/account-selection#choosing-by-usage)）。沒有這個選項時，使用 `auto_strategy`；連它也沒有設定時為 `headroom`。

```sh
ccam next --auto --cross-org
ccam next --auto --wait
```

- `--cross-org`：也從其他組織的帳號中選擇。沒有這個選項時，ccam 只在你要離開的那個帳號所屬的組織內選擇，除非設定了 `cross_org = true`（[組織](/docs/account-selection#staying-in-one-organization)）。
- `--wait[=<duration>]`：沒有任何帳號還有額度時，等到第一個帳號重設，而不是以代碼 75 結束。ccam 最多等待 5 小時，或等待你指定的時間（`--wait=2h`）。值要寫在 `=` 之後：ccam 不接受 `--wait 2h`，並會提示 `--wait takes its value after '=': --wait=2h`（[詳細說明](/docs/account-selection#when-no-account-has-room)）。

這四個選項都只能搭配 `--auto` 使用。

### 接續對話

```sh
ccam next --continue
ccam next -c --auto
ccam next -c --brief
```

`--continue`（`-c`）會在新帳號上開啟這個資料夾的上一段對話，而不是新的工作階段，不論兩個帳號是否共用對話記錄。搭配 `--auto` 時，對話會移到剩餘額度最多的帳號。ccam 如何找到對話並帶過去，請參閱下方的 [`--continue`](#continue)。

`--brief` 只能搭配 `--continue` 使用。新帳號不會恢復整段對話，而是從 ccam 為上一段對話寫的摘要開始新的對話，因此不必把整段對話重新讀一遍（[`--brief`](#brief)）。

### 把選項傳給 Claude Code

```sh
ccam next -c --auto --dsp
ccam next -c --auto -- --model opus
```

`--dsp` 會以 `--dangerously-skip-permissions` 啟動 Claude Code，效果就像把該選項寫在 `--` 後面。`ccam <name>` 會把名稱後面的所有內容直接傳下去，`ccam next` 則會自己讀取參數。所以 Claude Code 的其他選項（例如 `--model`）要放在 `--` 後面，ccam 會原封不動地傳給 `claude`；加上 `--continue` 時，`--resume` 參數會排在它們前面。少了 `--`，ccam 會以 `ccam: unknown flag: --model` 停止。

### 預覽選擇結果

```sh
ccam --dry-run next --auto
```

`--dry-run` 會印出 `→ <from> → <to>` 和 ccam 要執行的命令列，但不啟動 Claude Code，也不記錄這次啟動，所以輪替不會往前推進。同時加上 `--continue` 時，還會說明它會接續哪一段對話：

```console
$ ccam --dry-run next --auto --continue
→ personal → work (12% of its 5 hours used, the least)
  continuing "Fix the flaky tests" (about 182k tokens); work does not share personal's history, so Claude Code copies it into work
CLAUDE_CONFIG_DIR=/home/you/.local/share/ccam/profiles/work CCAM_PROFILE=work /usr/local/bin/claude --resume /home/you/.local/share/ccam/profiles/personal/projects/-home-you-code-app/4f1c….jsonl --fork-session
```

## 運作方式

每次透過 ccam 啟動，都會把時間寫入 `~/.local/state/ccam/last-used/<name>`；`ccam next` 會讀取這些檔案，得知你上次使用的是哪個帳號。

1. ccam 列出登入資訊仍然有效的帳號：存放在 `.credentials.json`（在 macOS 上則是鑰匙圈）中的 Claude 登入，而且沒有完全過期，也沒有被 Claude Code 清除。使用 API 金鑰的帳號沒有方案限制，所以絕不會被選中。
2. 沒有 `--auto` 時，ccam 會輪流選擇：從你上次使用的帳號之後開始，依編號順序取下一個已登入的帳號；`use_priority = true` 時則依優先順序，再依編號。加上 `--continue` 時，則從持有這段對話的帳號開始，並留在它所屬的組織內，除非設定了 `cross_org = true`。
3. 加上 `--auto` 時，ccam 會像 `ccam usage` 一樣同時查詢所有帳號的用量，選出剩餘額度最多的帳號；`use_priority = true` 時，只考慮仍有額度且優先順序數字最小的帳號。用量已達 100% 的帳號、其他組織的帳號（除非加上 `--cross-org`），以及登入同一個 Claude 帳號的資料夾，都會排除在外。
4. 接著 ccam 會完全照 `ccam <name>` 的方式啟動選中的帳號：檢查帳號的連結、套用 MCP 共用、記錄工作階段，然後以 Claude Code 取代自己（[切換帳號](/features/launch)）。

[ccam 如何選擇帳號](/docs/account-selection)會一步步說明這兩種規則、可以改變規則的設定（`auto_max_usage`、`auto_strategy`、`cross_org`、`use_priority`），以及沒有任何帳號還有額度時的情況：ccam 會以代碼 75 結束，或在加上 `--wait` 時等到第一次重設。

### --continue

1. ccam 會在每個帳號中尋找這個資料夾的上一段對話：在 `projects/<folder>/` 的 `<session>.jsonl` 檔案中，找出含有最新提示詞或回覆的那一個（資料夾名稱沿用 Claude Code 的命名方式：把工作資料夾解開連結後，字母和數字以外的每個字元都換成 `-`）。沒有提示詞或回覆的工作階段會略過，例如只執行過 `/mcp`、`/usage` 或 `/status` 的工作階段，或是空白檔案。如果某個工作階段留下了交接記錄（因為用量限制或 `/ccam:switch`，見下文），而且沒有任何對話的提示詞或回覆比這份記錄晚超過 2 分鐘，就改用那個工作階段；Claude Code 在 `/exit` 時寫入的資料列不算在內。
2. 這段對話所屬的帳號，就是你要切換離開的帳號；新帳號則依上述方式選出，並限定在同一個組織內，除非設定了 `cross_org = true`（或搭配 `--auto` 加上 `--cross-org`）。如果有多個帳號共用那份對話記錄，對話屬於 `.claude.json` 顯示最後執行過該對話的帳號（`lastSessionId`），否則屬於最近使用的帳號。
3. 如果新帳號共用那份對話記錄（同一個群組資料夾），ccam 會啟動 `claude --resume <session id>`，也就是那一段對話本身（`--continue` 則會開啟資料夾中最新的那段對話，不論是哪一段）。
4. 否則它會啟動 `claude --resume <the conversation's file> --fork-session`：Claude Code 會用新的工作階段 ID，把整段對話複製到新帳號自己的對話記錄中，原本的對話維持不變。之後新帳號的 `--continue` 就找得到它。
5. 除非你在 `--` 之後指定了 `--agent`，否則 ccam 也會把對話所用的代理傳下去：資料夾的 `.claude/settings.local.json` 或 `.claude/settings.json`、或帳號的 `settings.json` 中的 `agent` 設定；沒有的話，就是對話最後一筆 `agent-setting` 資料列指定的代理。Claude Code 複製對話時（第 4 步）不會恢復代理，而會以預設代理、帶著所有工具繼續。如果新帳號沒有共用舊帳號的代理、外掛和設定（也就是沒有透過群組使用相同的 `agents` 和 `plugins` 資料夾以及 `settings.json`），ccam 會在說明這次移動的那一行之後再加一行：`work does not share personal's agents, plugins and settings, so it may not have agent "reviewer" or may define it differently: the conversation may go on without that agent's tool limits`。

ccam 會告訴你這段對話有多大，因為新帳號第一次回覆時會把整段對話重新讀一遍。提示快取不會在組織之間共用，而每個個人方案都各自算一個組織，所以兩個帳號屬於不同組織時，ccam 會加上 `prompt caches are not shared between organizations, so the first reply reads it all again`。如果舊帳號登入了某些 MCP 伺服器，而新帳號沒有，ccam 會列出這些伺服器：`work is not signed in to MCP servers that personal is signed in to: linear (sign in with /mcp there; sign-ins are not shared)`。在群組中共用 `history` 可以免去複製、維持同一段對話，還能共用 `/rewind` 還原程式碼時所用的檢查點（`file-history/`）。

### --brief

`--continue` 會恢復整段對話，新帳號第一次回覆時要把它全部重新讀一遍。`ccam next --continue --brief` 則改為開始一段新的對話，內容來自 ccam 自行整理的舊對話摘要，過程中不會呼叫任何模型：

```console
$ ccam next --auto --continue --brief
→ personal → work (12% of its 5 hours used, the least)
  starting a new conversation with ccam's summary of "Fix the flaky tests" instead of resuming it (about 182k tokens)
  summary (6k characters): /home/you/.local/state/ccam/brief/4f1c….md
```

摘要依序包含以下內容（沒有內容的項目會省略）：

1. 對話的標題；
2. 對話記錄檔的路徑，讓 Claude 需要細節時可以搜尋；
3. 你的第一個請求（請求超過四個時）；
4. Claude Code 上次壓縮對話時寫的摘要；
5. 你最後的四個請求，其中的 `!` 指令和斜線指令保持你輸入時的樣子；
6. Claude 的最後一則回覆；
7. 待辦清單；
8. Claude 最後變更的 10 個檔案；
9. 資料夾的 `git status --short --branch`，最多 800 個字元。

待辦清單最多保留 10 項：先捨棄已完成的項目，再捨棄排得最後面的步驟，讓目前的步驟和緊接著的幾個步驟留下來。過長的部分會從中間截斷，整份摘要不超過 16,000 個字元。

ccam 會把摘要存為 `~/.local/state/ccam/brief/<session>.md`，只有你能讀取；下一次使用 `--brief` 時，會刪除超過 7 天的摘要。Claude Code 啟動時會帶著一個提示詞，並附加其中提到的檔案：`Read @"<the summary>", the summary ccam wrote of my earlier Claude Code conversation, which is not loaded here. Then reply with one or two sentences on where the work stands, and wait for my next message.` 如果你在 `--` 後面提供了提示詞，它會取代最後一句（`Then: <your prompt>`），`--` 後面的其他選項則接在它後面。

Claude Code 處理檔案提及時，遇到 `"` 就會結束，遇到 `#` 則會截斷。所以摘要的路徑含有這兩個字元之一時，ccam 會改用相對於工作資料夾的路徑來提及它；如果相對路徑也含有這種字元，提示詞會直接寫出檔名，由 Claude 用它的 Read 工具讀取。由於檔案位於工作資料夾之外，讀取前會先詢問（在 Manual 模式的 `-p` 執行中，Claude Code 會拒絕讀取，Claude 會不讀摘要直接繼續）。

`ccam --dry-run next --continue --brief` 會印出摘要，但什麼都不儲存。舊對話維持原樣，新對話只知道摘要裡寫的內容，所以在任務本身比一路走來的每個細節更重要時，才使用 `--brief`。沒有 `--continue` 時，ccam 會以 `--brief works with --continue` 停止；如果讀不到對話，或對話中找不到可以摘要的內容，ccam 也會停止，並說明不加 `--brief` 的 `ccam next --continue` 會完整恢復對話。[接力](#relay)和 [`auto_switch`](#auto-switch) 一律恢復整段對話。Claude Code 自己的 `--brief` 選項和它的其他選項一樣，要放在 `--` 後面。

## 在 Claude Code 中

[ccam 外掛](/docs/install#claude-code-plugin)會加入兩個 hook（需要 Claude Code 2.1.78 或更新版本）：

- 某一輪因用量限制而停止時，hook 會記下這段對話，並在支援的終端機（iTerm2、WezTerm、Windows 終端機、kitty、Ghostty）中顯示桌面通知：``ccam: work hit its 5-hour limit (resets 3:45pm). `ccam next --continue` continues the conversation on another account.``

  它認得 Claude Code 視為用量限制的每一種訊息：5 小時、每週、一般和模型的限制（`You've hit your session limit`、`You've hit your limit`，以及表示模型額度用完的 `You've reached your …`）、用量點數和支出上限，以及組織停用帳號。

  如果 Claude Code 已把被拒絕的請求寫入對話，hook 也會記下已滿的區間，在它重設之前都算作已滿（[上限記錄](/features/usage#the-limit-record)）；組織設定的停用則例外，因為管理員隨時可以解除。短暫的伺服器節流或 API 金鑰的速率限制不算用量限制，hook 不會處理；無人看管的工作階段（`-p` 執行和背景工作階段）也一樣。子代理或工作流程代理因用量限制而停止時，就算主對話只是在等它，也算是它所屬工作階段的停止：Claude Code 會把那個被拒絕的請求寫進工作階段 `subagents` 資料夾中該代理自己的檔案，hook 會從那裡讀取。多個代理同時停止時，工作階段只會得到一筆交接記錄和一則通知。

  Claude Code 2.1.234 及更新版本還會在工作階段中等待，等 5 小時區間重設後自行繼續；通知讓你可以改選切換帳號，而開啟 [`auto_switch`](/features/auto-switch) 時（Linux 和 macOS），只要有其他帳號還有額度，ccam 就會替你切換。如果沒有其他帳號可以接手，也就是沒有其他帳號屬於同一個 Team 或 Enterprise 組織，或沒有其他個人方案時（開啟 `cross_org` 時，任何其他 Claude 帳號都可以接手），通知會改以 `You have no other personal plans, so ccam cannot move this conversation.` 或 `You have no other accounts in Acme, so ccam cannot move this conversation.` 結尾。
- `/ccam:switch [account]` 會記下這段對話，並在發出任何請求之前結束這一輪：輸入 `/exit`，再執行 `ccam next --continue`，就能在你指定的帳號（或下一個帳號）接續對話。在還沒有任何對話的工作階段中，它會告訴你沒有可以接續的內容。只有你親手輸入才會執行它：從外掛 0.3.2 起，Claude 無法執行 `/ccam:switch`，Claude 排定的工作（CronCreate、ScheduleWakeup 或 `.claude/scheduled_tasks.json`）也只會把它當成純文字交給 Claude。

  如果你指定的帳號不在對話所屬的組織內（另一個 Team 或 Enterprise 組織的席位、從席位換成個人方案或反過來，或任一方是 API 金鑰帳號），不論 `cross_org` 怎麼設定，`ccam next --continue` 都會先詢問：`ccam: /ccam:switch named home, a personal plan, but this conversation is on work, a Claude Team seat in Acme. Move it to home? [y/N]`。你沒有指定帳號時，ccam 會自己挑選；`cross_org = true` 讓它可以挑到另一個組織的帳號，這時移過去之前也會同樣詢問：`ccam: the account picked for /ccam:switch is home, a personal plan, …`。只有回答 `y` 或 `yes` 才會移動；在 Linux 和 macOS 上，ccam 會先丟棄提問之前按下的按鍵。其他任何回答，或沒有終端機可以詢問時，對話和交接記錄都會留在原處：``the conversation stays on work, a Claude Team seat in Acme: it moves to home, a personal plan, only when you answer yes on a terminal. `ccam next --continue` asks again, and `ccam work --resume <session id>` continues it as work``（如果帳號是 ccam 挑的，`ccam next --continue` 會重新挑選）。和自動選擇時一樣，如果 ccam 判斷不出某個帳號屬於哪個組織，就把它視為和任何組織都相符。

交接記錄存放在 `~/.local/state/ccam/handoff/<account>/<session>.json`，每個工作階段一個檔案，所以同一個帳號的兩個工作階段絕不會覆寫彼此的記錄。記錄保留 12 小時，只在下一個工作階段即將啟動時使用一次；啟動失敗時會留著，供下次重試。記錄屬於工作階段啟動時所在的資料夾，即使之後在 Claude Code 的 shell 中執行了 `cd` 也一樣。`ccam rename` 會更新其中的名稱；如果記錄指定的帳號後來被移除了，ccam 會告訴你，並照常選擇帳號。

### 接力

在 `config.toml` 的最上方設定 `relay = true` 時，ccam 不會以 Claude Code 取代自己，而是在互動式工作階段旁持續執行；執行 `/ccam:switch` 之後，ccam 會自行接續那個工作階段的對話（其他工作階段留下的交接記錄不會處理）：hook 會結束 Claude Code，ccam 再以該工作階段的交接記錄執行 `ccam next --continue`。沒有指定帳號時，ccam 會選剩餘額度最多的帳號，並把對話所用的模型考慮在內；如果 `cross_org = true` 讓選中的帳號屬於另一個組織，ccam 在把對話移過去之前，會先問上面那個問題。在 Windows 上，hook 無法結束 Claude Code：請輸入 `/exit`，ccam 就會接續。如果指定的帳號不在對話所屬的組織內，hook 也不會結束 Claude Code，而是顯示 `ccam: type /exit; ccam then asks whether to continue this conversation on home, a personal plan (work is a Claude Team seat in Acme).`；等你輸入 `/exit` 之後，ccam 會問上面那個問題。這樣每個工作階段都要多一個等待中的 ccam 行程，所以預設是關閉的。

接力的工作階段會保留恢復對話時不會還原的東西：`--add-dir`、`--mcp-config`、工具清單、`--settings`、`--plugin-dir` 和系統提示詞選項等選項，以及對話的權限模式、工作階段的推理強度和對話所用的代理（請參閱 [`--continue`](#continue)）。`--model` 和 `--name` 則由 Claude Code 自己從對話中還原。其他任何東西（`--worktree`、`--debug`、`--remote-control`，以及 ccam 不認得的選項）都會列在 `ccam: not carried over: …` 中。切換時絕不會詢問共用對話記錄的問題，切換期間輸入的內容也會丟棄；它唯一會問的，就是移到另一個組織的帳號之前的那個問題。

只有當 Claude Code 照 `/ccam:switch` 的要求結束時，接力才會接續對話。如果你先輸入了 `/exit`、在它結束時按了 Ctrl+C、ccam 收到掛斷或其他訊號，或終端機已經不在，都不會接續。這時交接記錄會留下來，之後可以用 `ccam next --continue` 接續。在較舊版 ccam 的接力下啟動的工作階段，或無人看管的工作階段（`-p` 執行和背景工作階段），hook 不會結束它們，而是改為顯示 `/exit` 的提示訊息。`claude remote-control` 不會透過接力執行。

### `auto_switch`

在 `config.toml` 的最上方設定 `auto_switch = true`（Linux 和 macOS）時，如果 Claude Code 因用量限制而停止互動式工作階段，而另一個同類帳號還有額度，ccam 就會自行完成切換：外掛的 hook 會結束 Claude Code，ccam 再像[接力](#relay)在 `/ccam:switch` 之後那樣，在那個帳號接續對話。這項功能預設關閉，屬於實驗性功能，開啟後可能違反[你所用方案的條款](/features/auto-switch#anthropic-s-terms)。如何開啟、什麼時候會移動工作階段、移動的代價、它絕不會做的事，以及 Anthropic 的條款怎麼說，請參閱[自動切換帳號](/features/auto-switch)。

## 達到限制時重新執行

`ccam next` 適用於已經停下來的互動式工作階段。非互動式的執行（腳本或排程工作中的 `claude -p`）沒辦法等你處理，所以在帳號名稱前加上 `--fallback`，就能讓 ccam 替它切換：

```sh
ccam --fallback work -p "fix the failing tests" --output-format json
ccam --fallback -p "summarise" < notes.txt
ccam run --fallback work -p "review the diff"
```

像第二行那樣不指定帳號名稱時，第一次嘗試會以目前資料夾的帳號或預設帳號執行。`ccam run --fallback work` 是 `ccam --fallback work` 的完整寫法。

```console
$ ccam --fallback personal -p "summarise" < notes.txt
ccam: personal reached its usage limit; running the command again as work
Summary: …
```

1. `--fallback` 只能搭配 `-p` 或 `--print` 使用；否則 ccam 會停止，並提示你改用 `ccam next --auto --continue`。
2. 透過管線傳入的標準輸入只會讀取一次，最多 10 MiB，並提供給每一次嘗試。ccam 和 Claude Code 一樣，最多等 3 秒讓輸入開始（使用 `--input-format stream-json` 時除外）；如果管線一直開著卻沒有送出任何內容，這次執行就沒有輸入，ccam 會在標準錯誤中註明。
3. ccam 以子行程的方式啟動 `claude`，而不是使用 `exec`；標準輸出會先暫存，標準錯誤則即時傳遞。
4. `claude` 以 0 結束，或因其他原因失敗時，暫存的輸出和結束代碼會原封不動地傳回。因訊號而結束的執行（結束代碼大於 128）也一樣：那是有人要求它停止，所以不會重新執行。
5. 以下情況的失敗會視為達到用量限制：Claude Code 的訊息表明是用量限制（[hook](#inside-claude-code) 認得的任何一種用量限制訊息，也包括 `--output-format json` 或 `stream-json` 輸出中的訊息），或帳號的用量顯示 5 小時、每週或 `--model` 區間已達 100%（包括上限記錄）。
6. 這時會丟棄該次嘗試的輸出，改以另一個已登入的帳號執行同一個指令：先試 `--auto` 會選的帳號（[選擇方式](/docs/account-selection#choosing-by-usage)），再依編號順序（`use_priority = true` 時先依優先順序）試查不到用量的帳號。用量已達 100% 的帳號會略過，以 API 金鑰登入的帳號一律不試，每個帳號最多只試一次。
7. 參數中有 `-c`、`--continue`、`-r` 或 `--resume` 時，只會嘗試同一個對話記錄群組中的帳號，這樣才找得到那段對話。
8. 和 `--auto` 一樣，只會嘗試同一個組織的帳號（設定 `cross_org = true` 可以解除這個限制）。

下一個帳號依和 `--auto` 相同的規則選擇（`auto_max_usage`、`auto_strategy`、`--model` 的區間）。沒有帳號可試時，ccam 會印出最後一次嘗試的輸出，說明沒有任何已登入的帳號還有剩餘額度，並以代碼 75 結束。在帳號名稱前加上 `--wait`（`ccam --fallback --wait=2h work -p …`）時，ccam 會改為等第一個帳號重設，然後可能再把每個帳號都試一遍；它一定會先等待至少一次，所以不會馬上又用剛達到限制的帳號執行。你指定的時間限制的是整次執行總共能等多久，而不是每次等待的長度。如果用空格分開寫（`--wait 30m`），ccam 會拒絕，並給出和 `ccam next` 相同的提示。Claude Code 參數前面加上 `--` 的寫法和一般啟動一樣有效（`ccam --fallback work -- -p …`）。`ccam --dry-run --fallback work -p …` 會印出第一次嘗試的指令。

除非你開啟 [`auto_switch`](/features/auto-switch)，否則互動式工作階段不會自動切換。執行過 `ccam statusline install` 後，5 小時或每週用量一達到 90%，狀態列就會加上 `→ ccam next --auto --continue`（包裝你自己的狀態列指令時則不會；請參閱[所有帳號的用量](/features/usage)）。

## 安全性和特殊情況

- 沒有登入資訊的帳號絕不會被選中。沒有其他已登入的帳號時，單純的 `ccam next` 會以 `no logged-in account other than <name>` 停止。
- 加上 `--continue`，但資料夾中沒有對話時：`no account has a conversation in <folder> to continue`。
- 加上 `--auto`，但組織規則排除了所有帳號時：`` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``。
- 加上 `--auto`，但沒有已登入的帳號時：`no logged-in account to pick`。每個帳號都已用滿或用量不明時：`` no account with known usage and headroom (see `ccam usage`) ``。兩者的結束代碼都是 75。
- `--max-usage`、`--strategy`、`--wait` 和 `--cross-org` 只能搭配 `--auto` 使用；ccam 不接受 1-100 以外的值，也不接受不認得的策略。
- 分支（fork）只會複製對話，不會複製帳號的其他狀態：除非共用對話記錄，否則原帳號 `file-history/` 中的檢查點不會跟著過來。
- 即使加上 `--dry-run`，`--auto` 仍會發出網路請求。它只會讀取，絕不寫入權杖檔案。
- 選中的帳號會經由和 `ccam <name>` 相同的流程啟動，所以適用同樣的檢查，包括這個資料夾中已有另一個共用相同對話記錄的 Claude Code 工作階段在執行時的警告。
- `last-used` 只會在 Claude Code 實際啟動時寫入。`--dry-run` 不會動它，所以試執行不會讓輪替往前推進。
- `--fallback` 會暫存標準輸出，直到一次嘗試結束，所以 `--output-format stream-json` 這類串流輸出會到最後才一次全部送出。以串流方式送出 `stream-json` 輸入、並等收到回覆才繼續送出的用戶端，無法使用 `--fallback`。第一次嘗試在達到限制前變更的檔案會維持變更後的狀態；下一次嘗試會從頭重新執行提示詞。

## 相關內容

- [ccam 如何選擇帳號](/docs/account-selection)
- [自動切換帳號](/features/auto-switch)
- [所有帳號的用量](/features/usage)
- [在帳號之間共用](/features/share)
- [Claude Code 達到用量限制時該怎麼辦](/guides/usage-limit-workflow)
