---
title: "所有帳號的用量"
description: "ccam usage 一次顯示所有 Claude Code 帳號的 5 小時限制、每週限制和各模型的限制，ccam statusline 則在 Claude Code 中顯示帳號和用量。"
updated: 2026-12-30
order: 3
translation: machine
sourceHash: "2df40c687862"
---

`ccam usage` 會一次列出所有帳號在每項限制中各用了多少：5 小時限制、每週限制，以及各模型自己的每週限制（例如 Fable）。在開始長時間的任務之前，或 Claude Code 提醒你快到限制時，可以用它查看哪個帳號還有剩餘額度。`ccam statusline` 則會在你工作時，把帳號名稱和用量顯示在 Claude Code 的狀態列。如果想看用量背後的 token 數和預估費用，可以用 `ccam ccusage`，它會對每個帳號的對話執行 [ccusage](https://ccusage.com)（[見下文](#tokens-and-costs-ccam-ccusage)）。

## 用法

### 一次查看所有帳號

```sh
ccam usage
ccam u
```

`ccam usage`（簡寫為 `ccam u`）會查詢每個帳號，顯示各帳號在每項限制中用了多少。它不接受任何參數，但可以加上 `--dry-run`，因為除了自己的快取之外，它不會變更任何東西。

```console
$ ccam usage
 1 personal  9h 36m ago (cached)
   5-hour   ░░░░░░░░░░░░░░░░░░░░   0%
   Weekly   ██████████████░░░░░░  70%  resets in 2d 16h
   Fable    ██░░░░░░░░░░░░░░░░░░  12%  resets in 2d 16h
 2 work      just now (cached)
   5-hour   █████░░░░░░░░░░░░░░░  24%  resets in 2h 29m
   Weekly   ████████░░░░░░░░░░░░  41%  resets in 3d 11h
   Fable    ███████████░░░░░░░░░  55%  resets in 5d 2h
 3 side      access token expired; `ccam side` renews it when it starts
→ Most headroom: personal   (open it with ccam next --auto)
```

每個帳號先顯示一行，列出編號、名稱，以及這些數字是多久以前取得的；`(cached)` 表示數字來自已儲存的檔案，而不是端點。下面每項限制各占一行，顯示 20 格的長條、百分比，以及距離區間重設還有多久：`5-hour`、`Weekly`（所有模型），接著是各模型自己的每週區間，例如 `Fable`。帳號沒有的區間會顯示 `-`。百分比到 80% 時會變成黃色，到 100% 時變成紅色。在終端機中，所有帳號會先同時顯示為 `fetching…`，哪個帳號回應了，就畫出它的各行。

如果 Claude Code 因為某個區間已滿而拒絕了請求，該區間在重設之前都會顯示 100%；只有在達到限制至少 5 分鐘後，查詢結果顯示這個區間又有額度時才例外（[上限記錄](#the-limit-record)）。

未登入的帳號會顯示 `not logged in → ccam login <name>`，API 金鑰帳號則顯示 `no limits (API)`。登入過期的情況請參閱[下文](#expired-logins)。

最後一行只在你有多個帳號時出現，列出 [`ccam next --auto`](/features/next) 會開啟的帳號，判斷規則也幾乎相同：`auto_max_usage`、`auto_strategy`、`use_priority = true` 時的[優先順序](/docs/account-selection#priority)、執行中的工作階段，以及上次使用的帳號所屬的組織，而且絕不會列出有區間達到 100% 的帳號（[ccam 如何選擇帳號](/docs/account-selection#choosing-by-usage)）。和 `ccam next --auto` 不同的是，它不檢查登入，所以可能會列出登入已過期的帳號。使用預設的 `headroom` 策略時，這一行是 `→ Most headroom: <name>`；使用 `expiring`、`expiring-weekly` 或 `balance` 時，或由優先順序決定選擇時，則會附上理由，例如 `→ next --auto picks personal: its 5-hour window resets first, in 1h 12m (40% of its 5 hours used)`。達到限制時要改用那個帳號繼續，請參閱[達到限制時繼續工作](/features/next)和[自動切換帳號](/features/auto-switch)。

### 持續監看數字

```sh
ccam usage --watch
ccam usage --watch=10
```

`--watch` 會每 60 秒重新繪製一次報告，直到你按下 Ctrl+C；`--watch=10` 則是每 10 秒一次。值為 0 或更小時，同樣當作 60。值要寫在 `=` 之後：ccam 不接受 `--watch 10` 這種寫法，並會附上提示。

### 還有額度的帳號排在前面

```sh
ccam usage --usable-first
```

`--usable-first` 會先列出還有額度的帳號，接著是達到限制的帳號（最快可以再用的排最前面），最後是用量未知的帳號。不加這個選項時，帳號依編號排列。

如果帳號這一週已經用掉的比例，比這一週已過去的比例多出至少 15 個百分點，每週那一行的結尾會顯示 `ahead of pace`。每週的第一天不會顯示。

### 詳細資訊和 JSON

```sh
ccam usage -v
ccam usage --json
```

`-v`（`--verbose`）會在每個帳號下加上一行 `source:`，說明數字的來源（用量端點、Claude Code、狀態列、已儲存的檔案，或 Claude Code 回報的用量限制）。上限記錄覆蓋了這些數字時，後面還會接著 `Weekly full: Claude Code reported the usage limit 1h 0m ago, so 100% until the reset` 這樣的一行。

`--json` 會以 JSON 輸出報告，方便腳本使用：`name`、`slot`、`status`、`limits`（帳號開啟了用量點數時含有 `credits`）、`source`、`at`、`error`，以及上限記錄把區間設為 100% 時的 `limited` 和 `limited_windows`。沒有任何帳號時，會印出 `[]`。

### 選擇數字的來源

```sh
ccam usage --source cache
ccam usage --source claude
ccam usage --no-cache
```

`--source` 決定 ccam 從哪裡取得數字：

- `live`：以每個帳號的登入資訊查詢用量端點。除非 `config.toml` 中的 `usage_source` 另有設定，否則這就是預設值。
- `claude`：讓 Claude Code 查詢用量，所以 ccam 不會送出任何權杖（[見下文](#usage-from-claude-code-itself)）。
- `cache`：只顯示已儲存的數字，不發出任何網路請求。

其他值都會失敗，並顯示 `--source must be live, claude or cache`。不到 60 秒前的查詢結果會直接沿用，不重新查詢；`--no-cache` 則一律重新查詢，只有因請求過多而被端點要求等待的帳號例外（[數字從哪裡來](#where-the-numbers-come-from)）。

### 由 Claude Code 本身查詢用量

在 `config.toml` 的最上方（第一個 `[[group]]`、`[[profile]]` 或 `[[folder]]` 之前）設定 `usage_source = "claude"`，或加上 `--source claude` 時，ccam 完全不讀取登入權杖。它會在每個帳號的資料夾中啟動 `claude -p --input-format stream-json --output-format stream-json --verbose --safe-mode --no-session-persistence`，並透過標準輸入送出 Claude Code 的 `get_usage` 請求（需要 Claude Code 2.1.270 或更新版本）。Claude Code 會用自己的登入資訊查詢用量，並回傳 5 小時、每週和各模型的區間。

`--safe-mode` 讓帳號的 hook、MCP 伺服器和外掛都不啟動，也不儲存任何工作階段。每個帳號都要啟動一次 Claude Code（大約一秒），所以這個來源比 `live` 慢。所有帳號會同時查詢，每個帳號的逾時為 20 秒，60 秒快取也照常適用。

如果登入的存取權杖已經過期，或會在 5 分鐘內過期，逾時會放寬到 50 秒，因為 Claude Code 啟動時會更新權杖，而更新一旦被中斷，登入資訊可能就會遺失。ccam 放棄某次查詢時，會先多給這樣的更新 5 秒，再用 SIGTERM 要求 Claude Code 結束，Claude Code 收到後會再多等 2 秒，讓已經開始的更新完成（Windows 沒有 SIGTERM，所以在 Windows 上會直接終止行程）。

登入完全過期時，ccam 不會啟動 Claude Code，而是直接顯示 `` login expired → `ccam login <name>` ``。Claude Code 把這個請求標示為實驗性功能，所以如果它不再回應，ccam 會顯示已儲存的數字，`ccam doctor` 也會回報。如果 Claude Code 回報它自己的查詢失敗，ccam 會顯示已儲存的數字並附上 `the usage endpoint gave Claude Code no usage (it may be refusing lookups for now)`，而不會把帳號顯示成沒有限制的方案。

加上 `--dry-run` 時，ccam 不會啟動 Claude Code，因為 Claude Code 會寫入帳號的資料夾；它會改為顯示已儲存的數字。`usage_source` 可以設為 `live` 或 `claude`；`cache` 只能用在 `--source`。

### 來自另一台電腦的用量

```sh
ccam usage --json | ssh laptop ccam usage import - --hold 10m
```

如果好幾台電腦使用相同的帳號，可以由其中一台查詢所有帳號的用量。`ccam usage import` 會從檔案讀取 `ccam usage --json` 的輸出，用 `-` 則從標準輸入讀取，並依電子郵件和組織比對帳號。過程中不會讀取或傳送任何登入資訊。`--hold 10m` 會讓接收的電腦在 10 分鐘內（最長一小時）不自己查詢這些帳號；`--hold 0` 則結束保留。超過一小時的輸出會被拒絕，接收的電腦上由 Claude Code 回報的限制則會保留。

## 登入過期

存取權杖的有效期限只有幾個小時，Claude Code 會在啟動時更新它。`ccam usage` 不會替你更新，因為如果 Claude Code 工作階段正在使用這份登入，這時更新可能會讓那個工作階段被登出。存取權杖已過期的帳號會顯示 ``access token expired; `ccam <name>` renews it when it starts``，如果有已儲存的數字，這一行會出現在數字上方：用 `ccam <name>` 啟動該帳號一次，Claude Code 就會更新權杖，或加上 `--refresh`。[儀表板](/features/dashboard)會像 `--refresh` 一樣更新過期的權杖。如果登入已完全過期（更新權杖過期，或伺服器拒絕後 Claude Code 已清除它），帳號會顯示 `` login expired → `ccam login <name>` ``，需要重新登入。

```sh
ccam usage --refresh
```

`--refresh` 會更新過期的存取權杖。存放在 macOS 鑰匙圈中的登入資訊，由 Claude Code 更新：ccam 會短暫地在帳號資料夾中啟動它，所以執行中的帳號和匯入的帳號也適用，通常只要幾秒（最多 50 秒）。其他登入資訊由 ccam 自己更新，但只限於沒有任何 Claude Code 工作階段在執行的帳號（不論那個工作階段是怎麼啟動的），而且絕不更新匯入的 `~/.claude`；這一次更新最多可能需要 30 秒（[權杖更新](#renewing-tokens)）。它會改寫登入權杖，所以不能和 `--dry-run` 一起使用：`--dry-run cannot be combined with --refresh, which rewrites login tokens`。

## 在狀態列顯示用量

```sh
ccam statusline install
```

之後 Claude Code 會在狀態列顯示帳號名稱和用量，例如：

```text
[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h
```

每個區間都有一條 8 格的進度條，以八分之一格為單位填滿，後面是百分比，以及 `↻` 之後的重設前剩餘時間（`42m`、`1h52m`、`4d3h`）。進度條和百分比在 70% 以下為綠色，70% 起為黃色，90% 起為紅色；設定了 `NO_COLOR` 時則沒有顏色。`Fable` 是帳號的 Fable 每週限制，數字取自 ccam 為該帳號儲存的資料（狀態列絕不會查詢用量端點），只有在這些資料包含它、而且它的重設時間還沒到時才會顯示。如果這些資料已經超過一小時，ccam 會把它調暗，除非[上限記錄](#the-limit-record)把它固定在 100%；`NO_COLOR` 下仍會調暗，這樣舊的數字看起來就不會像最新的。用量達到 90% 以上時，這一行還會附上建議 `→ ccam next --auto --continue`（包裝你自己的狀態列指令時則不會）。如果帳號已經有狀態列指令，ccam 會保留它，並在前面加上帳號名稱。狀態列也會把這些數字存下來，端點沒有回應時，`ccam usage` 就會使用這些數字（[狀態列收集器](#the-status-line-collector)）。

`ccam statusline install` 沒有選項。它會把 `ccam statusline` 指令寫入每個帳號的 `settings.json`。這個指令從標準輸入讀取 Claude Code 的狀態列 JSON，唯一的選項是 `--wrap <command>`：指定一個現有的狀態列指令，ccam 會在它輸出的第一行前面加上帳號名稱。這兩個指令都不接受 `--dry-run`，並顯示 `` --dry-run is not supported by `ccam statusline`; nothing was changed ``。

## Token 和費用：`ccam ccusage`

`ccam usage` 顯示的是帳號在每項限制中用了多少；[ccusage](https://ccusage.com) 計算的則是 Claude Code 對話記錄檔中的 token 數和預估費用。單獨執行時，ccusage 只會在 `~/.claude` 和 `~/.config/claude`（或 `CLAUDE_CONFIG_DIR` 指定的資料夾）中尋找 Claude Code 的記錄檔，所以它唯一看得到的 ccam 帳號，是在 `~/.claude` 原地匯入的那個。`ccam ccusage` 執行它時，會把 `CLAUDE_CONFIG_DIR` 設為所有有對話的帳號資料夾，讓一份報告涵蓋全部帳號：

```sh
ccam ccusage
ccam ccusage daily --breakdown
ccam ccusage claude monthly --json
```

只執行 `ccam ccusage` 時，會印出 ccusage 涵蓋所有帳號的每日報告。ccam 會先讀取自己的選項；從第一個不屬於 ccam 的參數開始，所有內容都會照你輸入的樣子傳給 ccusage：`daily --breakdown` 會加上每個模型的費用，`claude monthly --json` 則只統計 Claude Code，依月份以 JSON 輸出。`ccam ccusage -- --help` 會顯示 ccusage 本身的說明。ccam 唯一可能改動的參數是 `--config`，這是為了 `bun x` 和 `npx`（見下文）。

```sh
ccam ccusage -a work blocks --active
ccam ccusage -a work,side weekly
```

`-a`（`--account`）會把報告限制在你指定的帳號，可以用名稱或編號指定，以逗號分隔或重複指定選項都行。`blocks --active` 會顯示目前的 5 小時區塊，而每個帳號都有自己的區塊，所以使用時請只指定一個帳號。

`PATH` 中有 Bun 時，ccam 會執行 `bun x --bun ccusage`：由 Bun 執行你安裝的 `ccusage`，或從 npm 下載，過程中不會啟動 Node.js。沒有 Bun 時，如果已安裝 `ccusage`，ccam 就執行它，否則執行 `npx ccusage@latest`，由它下載 ccusage。Bun 和 `npx` 會在 ccam 自己的資料夾（`~/.local/state/ccam/ccusage`）中啟動，而不是你目前所在的資料夾，所以那裡的專案無法透過它的 `node_modules/.bin`、`package.json` 中的 `bin` 或 `.npmrc` 中的 registry 決定要執行什麼。`ccam --dry-run ccusage` 會印出要執行的指令（包括進入該資料夾的 `cd`），但不會實際執行。三者都無法使用時，ccam 會請你安裝 Node.js、Bun 或 ccusage。在 Linux 和 macOS 上，ccusage 會取代 ccam 的行程；在 Windows 上，ccam 會等它結束，並以它的結束代碼結束。在 WSL 中，ccam 會略過位於 Windows 磁碟機上的 `ccusage`、`bun` 或 `npx`，因為它們會以 Windows 程式執行，看不到帳號資料夾；如果 WSL 中先找到的是 Windows 的 `ccusage`，ccam 會啟動安裝在 Linux 中的那一個，或讓 Bun 下載。

- 報告涵蓋資料夾中有對話（也就是有 `projects` 資料夾）的帳號。多個帳號透過群組共用的對話只會計算一次。
- 使用 `-a` 時，透過群組共用對話記錄的帳號會帶入整個群組的對話，ccam 也會說明是哪些帳號的對話：`ccam: work shares its conversation history with personal, so the report counts their conversations too`。
- 除非你指定其中一個，否則 ccusage 也會回報它找到的其他程式設計工具（例如 Codex）：`ccam ccusage claude daily` 只統計 Claude Code。
- 由 ccam 執行時，ccusage 只會從 `./.ccusage` 和各帳號資料夾讀取它的設定（`ccusage.json`）。`--config` 可以指定其他檔案：`ccam ccusage daily --config ~/.config/claude/ccusage.json`。由於 Bun 和 `npx` 會在 ccam 自己的資料夾中啟動，如果 `./.ccusage/ccusage.json` 存在，而你又沒有指定檔案，ccam 會用 `--config` 把這個檔案傳給它們；相對路徑的 `--config` 也會改成完整路徑再傳入。這時 ccusage 會以 ccam 的資料夾為基準解讀其他相對路徑（例如 `--pi-path`），所以這些路徑請寫成完整路徑。
- ccusage 會把路徑中含有逗號的資料夾當成兩個資料夾，所以 ccam 會拒絕這樣的資料夾並指出是哪個帳號；請用 `-a` 把這個帳號排除在外。
- `ccusage` 是 ccam 的指令，所以名為 ccusage 的帳號要用 `ccam run ccusage` 啟動；`ccam doctor` 也會提醒這一點。

## 每個提示詞的 token 數：`ccam tokens`

```sh
ccam tokens
ccam tokens --hours 72 --limit 0
ccam tokens -a work --json
```

`ccam tokens` 會根據這台電腦上的對話，計算過去 24 小時內送出和收到的 token 數，先依帳號統計，再列出最近 25 個提示詞各自的數字。`--hours` 可以往回看更久，`--limit` 設定列出多少個提示詞（0 表示只顯示總計），`-a` 則只看一個帳號。它只顯示數字、時間、模型和專案資料夾的名稱，絕不顯示提示詞或回覆的內容。它不需要其他程式；想看每日、每週或每月的報告，請用 `ccam ccusage`。儀表板的 [Tokens 分頁](/features/dashboard#the-tokens-tab)會顯示每小時和每天的 token 數，方便觀察長期趨勢。

`COST` 是 token 依 Claude API 的公開定價換算成美元的費用，逐筆請求計算：輸入、快取讀取、快取寫入和輸出，各自依回答該請求的模型價格計算。這是供比較用的預估值，訂閱方案並不是依此計費。金額後面的 `+` 表示不含 ccam 不知道價格的模型所收到的請求，`-` 表示全部請求都是如此。價格隨 ccam 一起提供，所以 `ccam update` 會帶來新模型的價格。

帳號共用對話記錄時，ccam 依據 Claude Code 寫入對話的帳號，以及它自己為每段移轉的對話所做的記錄來判斷。如果兩者都無法判斷某些請求屬於哪個帳號，這些請求會列為 `?`。你自己用另一個帳號接續的對話，仍然算在它原本開始的帳號上。

## 運作方式

### 數字從哪裡來

數字有三個來源：

- Anthropic 的用量端點 `GET https://api.anthropic.com/api/oauth/usage`，以每個帳號自己的登入資訊呼叫。這個端點沒有公開文件，隨時可能變更；格式改變時，`ccam doctor` 會告訴你。
- Claude Code 交給狀態列指令的值，由 `ccam statusline` 儲存。
- 設定 `usage_source = "claude"` 時，Claude Code 自己的查詢結果（[見上文](#usage-from-claude-code-itself)）。

ccam 會同時查詢所有帳號，每個帳號各自查詢，哪個帳號一回應就重新繪製它的那幾行。建立連線最多花 2 秒，每個帳號總共有 3 秒。查詢失敗或沒有及時回應的帳號會顯示已儲存的數字，所以一個緩慢的帳號絕不會拖住其他帳號。ccam 不跟隨重新導向，因為重新導向會把權杖送到別的地方；回應內容也最多只讀取 1 MB。

<!-- motion:usage-fetch -->

`personal` 和 `work` 及時回應，顯示即時的數字。`side` 花了超過 3 秒，所以 ccam 改為顯示它已儲存的數字。接著 ccam 為每個帳號畫出一個區塊，並選出最後一行要列出的帳號。

查詢單一帳號時，ccam 會依序做以下檢查：

<!-- motion:usage-cache -->

1. 加上 `--source cache` 時，直接使用已儲存的數字。
2. 除非設定了 `--no-cache`，否則 `~/.local/state/ccam/usage/<name>.json` 中不到 60 秒前測得的即時結果會直接使用，並以現在的時間判斷：之後已經重設的區間會顯示 0%，日期比目前時間還晚的檔案則不算新。連續執行兩次 `ccam usage`，每個帳號只會發出一次請求。
3. ccam 從 `.credentials.json`（或 macOS 鑰匙圈）讀取登入資訊，不做任何變更，而且只讀取其中的 `claudeAiOauth` 部分。如果沒有訂閱方案的登入資訊，就顯示 `not logged in`；如果 `.claude.json` 中有 API 金鑰，則顯示 `no limits (API)`。更新權杖已過期、或已被 Claude Code 清除的登入，會顯示 `` login expired → `ccam login <name>` ``，而且不會查詢。
4. 已過期的存取權杖不會拿來使用。沒有 `--refresh` 時，帳號會顯示已儲存的數字，並附上 ``access token expired; `ccam <name>` renews it when it starts``。
5. 否則 ccam 會呼叫端點。401 或 403 視為登入過期（`login expired: authentication failed (401)`），其他狀態碼或無法解讀的回應則視為錯誤；兩者都會改用已儲存的數字。因 Ctrl+C 而中止的查詢會顯示 `cancelled`。429 表示端點收到這個帳號太多請求：ccam 會寫入 `<name>.pause`，記下可以再次查詢的時間（依 `Retry-After`，沒有的話就是 5 分鐘，最長一小時），顯示已儲存的數字並附上 `rate limited by the usage endpoint; asking again after 15:10`，而且在那之前都不會為這個帳號呼叫端點，即使加上 `--no-cache` 也一樣。立刻重新查詢只會延長速率限制。
6. 正常的回應會連同測量時間寫入 `<name>.json`。

需要已儲存的數字時，ccam 會取最新一次儲存的查詢結果（`<name>.json`，或來自 Claude Code 查詢的 `<name>.claude.json`）；如果 `<name>.statusline.json` 寫入的時間更晚，就用狀態列的 5 小時和每週區間覆蓋上去。狀態列沒有的模型區間，則維持查詢時儲存的值。數字儲存之後已經重設的區間會顯示 0%，因為舊的百分比已經不成立。這就是範例中 `personal` 顯示 `0%`、卻沒有重設時間的原因。

端點有兩種回應格式。較新的格式有一個 `limits` 陣列，包含 `session`（5 小時）、`weekly_all` 和 `weekly_scoped`（各模型）項目；較舊的格式則有 `five_hour`、`seven_day`、`seven_day_opus` 和 `seven_day_sonnet` 物件。ccam 兩種都讀得懂：以 `limits` 陣列為準，它沒有涵蓋的部分再由舊物件補上。ccam 會把完全沒有限制資料的回應視為格式已變更，`ccam doctor` 會告訴你這件事。

### 上限記錄

Claude Code 因用量限制而停止某一輪時，[ccam 外掛](/docs/install#claude-code-plugin)的 hook 會從對話中讀取被拒絕的請求：哪個區間已滿（5 小時、每週、Opus、Sonnet 或 Fable），以及何時重設，並寫入 `~/.local/state/ccam/usage/<name>.limit.json`。不論 ccam 從哪個來源得知了什麼數字，這份記錄都會優先套用：記錄中的每個區間在重設之前都算作 100%，不管已儲存的數字有多舊或多低。因此在那之前，`ccam next --auto`、`ccam pick`、`--fallback` 和 [`auto_switch`](/features/auto-switch) 都不會再選中這個帳號。

限制有可能在重設時間之前就解除，例如你使用了限制重設（Claude Code 中的 `/limit-reset`）。因此，在達到限制 5 分鐘以上之後查詢用量端點（不論是 ccam 還是 Claude Code 查詢的），如果顯示該區間低於 100%，這個區間就以查詢結果為準，不再依照記錄。狀態列不算在內。這 5 分鐘是為了避免剛被拒絕的帳號，在數字還沒反映出限制時又被選中。

如果沒有其他資訊，帳號顯示的就只有這份記錄（加上 `-v` 時為 `source: the usage limit Claude Code reported`）。hook 不會為無人看管的工作階段（`-p` 執行和背景工作階段）寫入記錄，不過 `ccam agent` 會記錄它自己的執行所遇到的限制；組織設定的停用（例如組織的用量已用完，或某個群組的上限設為 $0）也不會寫入記錄，因為管理員隨時可以解除。用 `ccam login` 改登入另一個 Claude 帳號時，ccam 會捨棄這份記錄；刪除這個檔案也能清除記錄。

### 權杖更新

更新權杖會輪替：每更新一次，就會拿到新的更新權杖，舊的則隨之失效。如果 ccam 在 Claude Code 以同一個帳號執行時更新登入，那個工作階段就會被登出。所以 `ccam usage` 只讀取權杖、從不寫入，除非你加上 `--refresh`。

ccam 絕不寫入 macOS 鑰匙圈。遇到鑰匙圈中已過期的登入資訊，它會在帳號資料夾中啟動 Claude Code，送出[上面](#usage-from-claude-code-itself)說明的請求：Claude Code 啟動時會在自己的鎖之下更新登入資訊，所以該帳號正在執行的工作階段不會被登出。接著 ccam 用更新後的權杖查詢用量端點。同一份登入資訊同一時間只會進行一次更新，這段期間 `ccam rename`、`remove` 和 `logout` 會拒絕執行。按 Ctrl+C 後，已經開始的更新會再多給 5 秒，ccam 才會要求 Claude Code 結束。如果之後登入資訊仍然過期，帳號會顯示 `token not renewed: still expired after running Claude Code`。

對於 `.credentials.json` 中的登入資訊，ccam 會：

1. 拒絕以 `ccam import` 原地登錄的帳號，因為直接執行的 `claude` 可能會在 ccam 不知道的時候使用那份登入資訊；
2. 取得鎖定檔 `~/.local/state/ccam/locks/profile-<name>.refresh.lock`，避免兩個 ccam 行程同時更新同一個權杖；鎖被占用時，帳號會顯示 `token not renewed: another ccam process is using this login right now (a refresh, rename, remove or logout)`。`ccam rename`、`remove` 和 `logout` 也會取得這個鎖，並在更新進行期間拒絕執行；
3. 持有鎖之後，只要該帳號有工作階段在執行就拒絕，不論它是怎麼啟動的（透過 ccam、直接執行 `claude`、IDE，或背景工作階段和它背後那個會自行更新登入的常駐程式）；如果另一個行程已經更新了權杖，就略過請求；
4. Claude Code 在帳號資料夾中持有它自己的更新鎖（`.oauth_refresh.lock`、`<folder>.lock`）時，不送出任何請求：這表示 Claude Code 正在更新那份登入；
5. 把更新權杖送到權杖端點，並等待回應最多 30 秒，這和 Claude Code 自己更新時給的時間相同。請求一旦送出就絕不中斷，即使按 Ctrl+C 也一樣：伺服器可能已經輪替了更新權杖，而新的登入資訊只在它的回應裡。Ctrl+C 或掛斷會結束其他查詢，等回應儲存好之後 ccam 才結束（按 Ctrl+C 後的結束代碼為 130）；
6. 在 Claude Code 的寫入鎖（`.storage-write.lock`）下儲存，而且只變更 `.credentials.json` 當下內容中的權杖欄位：Claude Code 在這段期間寫入的內容（例如 MCP 登入）會保留，Claude Code 在這段期間更新的登入也會保留；如果這段期間帳號已經登出，ccam 也絕不會讓它恢復登入。如果回應提供了新更新權杖的有效期限，ccam 會像 Claude Code 一樣把它存為 `refreshTokenExpiresAt`。

更新沒有成功時，會在帳號那一行或已儲存的數字上方說明原因，例如 `token not renewed: a session is running`；如果請求已經送出，但回應無法使用或儲存，則顯示 `login may be lost: …`，並建議你：如果 Claude Code 之後要求你登入，就執行 `ccam login <name>`。

### 狀態列收集器

Claude Code 會執行狀態列指令，並透過管線傳給它一份 JSON 文件。ccam 從中讀取模型名稱和 `rate_limits`：

<!-- motion:usage-statusline -->

1. ccam 從 `CCAM_PROFILE`（ccam 啟動 Claude Code 時會設定）找出帳號；沒有這個變數時，就拿 `CLAUDE_CONFIG_DIR` 和各帳號資料夾比對。
2. ccam 讀取 `rate_limits.five_hour` 和 `rate_limits.seven_day`。API 金鑰帳號的 JSON 中沒有速率限制，工作階段第一次回應之前也沒有；這時不會儲存任何東西。
3. ccam 寫入 `~/.local/state/ccam/usage/<name>.statusline.json`。端點沒有回應時，`ccam usage` 會使用這個檔案。
4. ccam 印出 `[name] model  5h <bar> N% ↻<left>  7d <bar> N% ↻<left>`。模型未知時會省略模型，用量未知的區間也會省略；已儲存的數字有 Fable 區間（而且重設時間還沒到）時，`Fable <bar> N% ↻<left>` 會接在它們後面；區間沒有已知的下次重設時間時，則省略 `↻` 的部分。加上 `--wrap` 時，ccam 會用相同的輸入透過 `sh -c` 執行你的指令，再照 Claude Code 顯示狀態列的方式印出輸出：所有非空白的行，第一行前面加上 `[name]`。指令失敗時只顯示帳號名稱。在 Windows 上，ccam 執行指令的方式和 Claude Code 相同：有安裝 Git Bash 就用 Git Bash，否則用 PowerShell。
5. 5 小時或每週用量達到 90% 以上、而且還有其他帳號時，這一行下方的第二行會顯示 `→ ccam next --auto --continue`，例如 `[work] Opus  5h ███████▌ 93% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`。包裝起來的指令，輸出不會加上這個提示。

包裝的指令沒有自己的時間限制：Claude Code 給狀態列指令 10 分鐘，並在較新的更新開始時停止還在執行的那一次，所以緩慢的指令會和沒有 ccam 時顯示得一樣。Claude Code 結束 ccam 時，該指令也會跟著結束（在 Linux 和 macOS 上，連同它啟動的所有行程）。

`ccam statusline install` 會把 `statusLine` 寫入每個帳號的 `settings.json`，並保留這個物件的其他鍵，例如 `padding`、`refreshInterval` 和 `hideVimModeIndicator`。如果帳號已經有狀態列指令，ccam 會以 `--wrap '<old command>'` 的形式保留它；在 Windows 上則是 `--wrap-base64 <base64>`，在兩種 shell 中都不需要加引號。如果狀態列原本就在執行 ccam（從其他路徑執行，或以舊版的方式加上引號），ccam 會直接取代它，而不是再包裝一層，並保留它原本包裝的指令。

在 Windows 上，ccam 的路徑會以正斜線寫入，家目錄則寫成 `~`（`~/.local/bin/ccam.exe statusline`），Git Bash 和 PowerShell 都看得懂。需要加引號的路徑，會依 Claude Code 使用的 shell 寫成完整路徑：Git Bash 用 `'…'`，PowerShell 用 `& '…'`。透過群組共用的 `settings.json` 只會經由它的連結寫入一次，群組中的每個帳號就都會取得這項設定。再次執行時，對已經使用 ccam 的檔案會印出 `(already set)`。

## 安全性和特殊情況

- 除非你加上 `--refresh`，否則 `ccam usage` 絕不變更權杖檔案。存取權杖過期時，用 `ccam <name>` 執行該帳號一次，Claude Code 就會更新它。完全過期的登入則需要執行 `ccam login <name>`。
- `--refresh` 絕不碰執行中帳號的登入檔案（即使 Claude Code 不是透過 ccam 啟動的）或匯入帳號的登入檔案，鑰匙圈中的登入資訊則交給 Claude Code。拒絕更新時，帳號會顯示已儲存的數字和原因（`token not renewed: …`）。
- 用量端點沒有公開文件，隨時可能變更。即使變更了，你仍然看得到已儲存的數字，`ccam doctor` 也會回報格式已改變。
- 既沒有已儲存的數字、也沒有回應時，帳號那一行會顯示 `lookup failed:` 和原因，例如加上 `--source cache` 時的 `no saved usage`。
- 快取檔案只存放百分比和重設時間，絕不存放權杖。

## 相關內容

- [ccam 如何選擇帳號](/docs/account-selection)
- [達到限制時繼續工作](/features/next)
- [自動切換帳號](/features/auto-switch)
- [Claude Code 達到用量限制時該怎麼辦](/guides/usage-limit-workflow)
- [指令參考](/docs/commands)
