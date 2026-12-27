---
title: "ccam 如何選擇帳號"
description: "沒有指定帳號時，ccam 會依資料夾、輪流順序或用量選擇帳號。本頁說明 ccam next、--fallback、ccam pick、ccam agent 和 auto_switch 背後的規則。"
updated: 2026-12-27
order: 4
translation: machine
sourceHash: "c9b799d5ac8f"
---

指定帳號時，例如 `ccam work` 或 `ccwork` 這類快捷指令，ccam 就啟動那個帳號。其他啟動方式則由 ccam 依三種規則之一替你選擇：你所在的資料夾、輪流，或各帳號的限制已經用掉多少。本頁說明這三種規則、哪個指令用哪一種、可以替帳號設定的優先順序，以及哪些帳號絕不會被選中。

## 哪些指令會替你選擇

| 指令 | 選擇方式 | 其他組織 |
| --- | --- | --- |
| `ccam -p "…"`、`ccam run`、`ccam --dry-run` | 資料夾指定的帳號，否則為預設帳號（[見下文](#starting-without-an-account-name)） | 不涉及選擇：帳號已經確定 |
| `ccam next` | 你上次使用的帳號的下一個（[輪流選擇](#taking-turns)） | 會；加上 `--continue` 時，只有設定 `cross_org = true` 才會 |
| `ccam next --auto`、儀表板的 `n` | 剩餘額度最多的帳號（[依用量](#choosing-by-usage)） | 只有加上 `--cross-org` 或設定 `cross_org = true` 時 |
| `ccam --fallback` | 你指定的帳號或資料夾指定的帳號；達到限制時，依用量選下一個（[詳細說明](/features/next#run-again-at-the-limit)） | 只有設定 `cross_org = true` 時 |
| `ccam pick` | 依用量，同時啟動的工作程序會拿到不同帳號（[詳細說明](#spreading-parallel-work)） | 只有加上 `--cross-org` 或設定 `cross_org = true` 時 |
| `ccam agent` | 依用量，絕不選呼叫它的帳號，使用 `--pane` 時除外（[在 herdr 中](/features/agent#in-herdr)） | 只有加上 `--cross-org` 或設定 `cross_org = true` 時 |
| [`auto_switch`](/features/auto-switch) | 依用量，另有其他條件（[詳細說明](#when-auto-switch-chooses)） | 絕不 |
| 設定 `relay = true` 時的 `/ccam:switch` | 你指定的帳號，否則依用量 | 先詢問你 |

**Team 和 Enterprise 席位。** 自動選擇（`ccam next`、`--fallback`、`ccam pick`、`ccam agent`、儀表板的 `n`，以及你開啟後的 [`auto_switch`](/features/auto-switch)）也會在同一個 Claude Team 或 Enterprise 組織的席位之間切換，這可能違反 Anthropic 的條款。依賴這項功能之前，請先閱讀[常見問題](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)，並向你所屬的組織和 Anthropic 確認。

## 不指定帳號名稱就啟動

沒有指定帳號名稱的啟動會依序使用：

1. 用 [`ccam folder`](/features/folder) 為你所在資料夾設定的帳號，或為最接近的上層資料夾設定的帳號；
2. 否則使用預設帳號，也就是用 `ccam use` 設定的帳號；
3. 沒有預設帳號時，使用 `ccam list` 中編號最小的帳號。

以下啟動都沒有指定帳號：`ccam -p "…"` 和其他第一個參數是 Claude Code 選項的啟動、單獨執行的 `ccam run` 和 `ccam --dry-run`，以及 `ccam --fallback -p "…"` 的第一次嘗試。儀表板（單獨執行 `ccam`）開啟時，游標會停在這個帳號上。

`ccam next` 不看資料夾。`ccam pick` 只用資料夾指定的帳號來判斷要留在哪個組織。

## 輪流選擇

單純的 `ccam next` 會依編號順序輪流選擇。每次透過 ccam 啟動，都會把時間寫入 `~/.local/state/ccam/last-used/<name>`，所以 ccam 知道你上次用的是哪個帳號。它從那個帳號依編號往後找，找到最後一個就繞回第一個，選出第一個已登入的帳號：

<!-- motion:next-rotate -->

`work` 是最近一次啟動的帳號，所以從它的下一個開始找。`side` 沒有登入，因此略過，最後選中 `lab`。如果 `lab` 也已經登出，就會繞回 `personal`（圖中的 `% len`）。

- 輪流選擇絕不會回到你出發的帳號。沒有其他已登入的帳號時，會以 `no logged-in account other than <name>` 停止。
- 它不看用量，所以可能選到已經達到限制的帳號。`--auto` 可以避免這種情況。
- 加上 `--continue` 時，會從對話所屬的帳號開始找，並略過其他組織的帳號，除非設定了 `cross_org = true`（[見下文](#staying-in-one-organization)）。
- 試執行（`ccam --dry-run next`）不會記錄啟動，所以輪流的順序不會往前推進。
- 開啟[優先順序](#priority)後，會先依優先順序輪流，優先順序相同的帳號之間再依編號輪流。

## 依用量選擇

`ccam next --auto`、儀表板的 `n`、`--fallback`、`ccam pick`、`ccam agent`、`auto_switch` 和接力，都會選擇剩餘額度最多的帳號，也就是各項限制都還剩下最多的帳號。ccam 會像 [`ccam usage`](/features/usage) 一樣同時查詢所有候選帳號的用量，再依每個帳號的 5 小時區間和每週區間判斷。指定了模型時（Claude Code、`ccam pick` 或 `ccam agent` 的 `--model`），該模型自己的每週區間也會計入（名稱中含有 `opus`、`sonnet`、`haiku` 或 `fable`）。接力和 `auto_switch` 會計入對話所用的模型；你自己輸入 `ccam next --continue --auto` 時，要在 `--` 後面加上模型（`-- --model opus`）才會計入。

ccam 把帳號分成三個等級：

<!-- motion:next-auto -->

1. **有額度**：每個區間都低於 `auto_max_usage`（預設 100）。策略會在這些帳號中選擇。
2. **超過**：低於 100%，但已達到或超過 `auto_max_usage`。只有在沒有帳號還有額度時才會用到，這時由 `headroom` 策略選擇。把工作分散到各帳號時，剛被選過的帳號一律排在最後，即使因此得改選超過 `auto_max_usage` 的帳號也一樣（[見下文](#spreading-parallel-work)）。
3. **已滿**：有區間達到 100%，或 ccam 不知道它的 5 小時用量。這種帳號絕不會被選中，只有一個例外：`--fallback`，以及達到限制後繼續執行的 `ccam agent`，會在最後才嘗試用量未知的帳號。

在[儀表板](/features/dashboard)的 Settings 分頁選擇策略，它會儲存為 `config.toml` 中的 `auto_strategy`；單一指令可以用 `--strategy` 覆寫：

| 策略 | 選擇 | 適合 |
| --- | --- | --- |
| `headroom`（預設） | 在 5 小時用量與最低值相差不超過 3 個百分點的帳號中，選每週用量最少的帳號。每週用量較少時，12% 的帳號會勝過 10% 的帳號，但 14% 的帳號不會 | 現在就要最多的剩餘額度 |
| `expiring` | 5 小時區間最早重設的帳號 | 在 5 小時額度重設前把它用掉，免得白白浪費 |
| `expiring-weekly` | 每週區間最早重設的帳號。不知道每週重設時間的帳號排在最後，5 小時用量用來決定同順位的先後 | 在每週額度重設前把它用掉，免得白白浪費 |
| `balance` | 到每週區間重設前，平均每天剩餘每週額度最多的帳號，並把每個執行中的 ccam 工作階段計入該帳號 | 讓多個工作階段平均使用每週額度 |

這些數字遵循 `ccam usage` 的規則：不到 60 秒的數字會直接沿用；沒有回應或存取權杖已過期的帳號，依已儲存的數字判斷。已儲存的區間如果已經過了重設時間，算作 0%。使用預設的 `live` 來源時，每個帳號的查詢有 3 秒時間，選擇帳號時也絕不更新登入資訊；設定 `usage_source = "claude"` 時，改由 Claude Code 自己查詢（最多 20 秒，權杖即將過期時最多 50 秒），並在啟動時更新權杖。

Claude Code 曾經拒絕請求的區間，在重設前一律算作 100%，不論數字怎麼顯示，因為 [ccam 外掛](/docs/install#claude-code-plugin)會記錄這次達到的限制（[上限記錄](/features/usage#the-limit-record)）。所以剛達到限制的帳號，即使已儲存的數字早已過時，重設前也不會再被選中。只有在達到限制 5 分鐘以上之後查詢的用量顯示該區間又有額度，這個狀態才會提前解除，例如在限制重設之後（Claude Code 中的 `/limit-reset`）。

和輪流選擇不同，如果你上次用的帳號仍然剩餘額度最多，`--auto` 也可能選它。

## 優先順序

你可以告訴 ccam 要先用哪些帳號。替帳號設定一個優先順序，也就是 1 或更大的整數：數字越小，越先使用。只有在 `use_priority = true` 時優先順序才會生效，所以關閉它不會遺失已設定的值。在[儀表板](/features/dashboard)中，Accounts 分頁的 `p` 會設定所選帳號的優先順序，Settings 分頁的 `Use priorities` 會開啟或關閉優先順序；也可以直接編輯 `config.toml`：

```toml
use_priority = true

[[profile]]
name = "personal"
slot = 1
priority = 1   # used first

[[profile]]
name = "work"
slot = 2
priority = 2
```

- **依用量選擇**：在還有額度的帳號（低於 100%，且已知 5 小時用量）中，只考慮優先順序數字最小的帳號。一個帳號會一直用到已滿，即使超過了 `auto_max_usage`；接著由 `auto_max_usage` 和策略，如前所述，在優先順序相同的帳號中選擇。數字最小的帳號都已滿時，就改用下一個數字。
- **輪流選擇**：單純的 `ccam next` 會依優先順序走訪帳號，再依編號。
- 沒有優先順序的帳號，排在所有有優先順序的帳號之後。
- 如果是優先順序決定了選擇，理由中會寫明：`priority 1; 60% of its 5 hours used, the least`。
- `--fallback` 會依同樣的順序，把用量未知的帳號放在最後嘗試。
- 分散平行工作的規則仍然適用：最近 2 分鐘內選過的帳號會排在最後，不論它的優先順序為何。

## 絕不會選中的帳號

`ccam next`、`--auto`、`--fallback`、`ccam pick`、`ccam agent` 和 `auto_switch` 會排除：

- 沒有可用登入資訊的帳號：從未登入、已登出，或登入資訊已完全過期（用 `ccam login <name>` 解決）；
- 你用 `ccam config set <name>.auto false` 排除的帳號，或在儀表板的 Accounts 分頁用 `t` 排除的帳號。`ccam <name>` 仍然可以啟動它們，`auto_switch` 也仍會在它們自己的工作階段達到限制時，把工作階段移走；
- 使用 API 金鑰的帳號，包括 Console 登入，因為它們沒有方案限制（[API 金鑰帳號](/features/api)）；
- 依用量選擇時，用量達 100% 的帳號，以及 5 小時用量未知的帳號（但請參閱上面的「已滿」等級）；
- 使用 `claude setup-token` 產生的權杖的帳號，除非你允許其他組織，因為 ccam 無法得知這個權杖屬於誰的訂閱（[Setup-token 帳號](/features/api#setup-token-accounts)）；
- 使用 `ccam agent` 時，呼叫它的那個帳號，使用 `--pane` 時除外（[在 herdr 中](/features/agent#in-herdr)）。

儀表板的 `n` 和 `ccam usage` 的最後一行只看用量數字，不檢查登入資訊，所以可能列出登入已過期的帳號。`ccam next --auto` 則會略過這種帳號。

## 留在同一個組織

依用量選擇以及 `ccam next --continue`，只會在和你要離開的帳號同類的帳號之間選擇：同一個 Claude Team 或 Enterprise 組織的席位，或個人方案（Pro 和 Max）。所以公司帳號的工作不會換到私人帳號上繼續，反之亦然。「要離開的帳號」指的是：使用 `--continue` 時為對話所屬的帳號，`ccam next --auto` 為你上次使用的帳號，`ccam pick` 為資料夾指定的帳號，`ccam agent` 為呼叫它的帳號，儀表板則為游標所在的帳號。

- ccam 從每個帳號的 `.claude.json` 得知它的組織；這個檔案沒有寫明時，就看 `ccam login` 的記錄。ccam 無法判斷組織的帳號，可以和任何帳號搭配。
- 登入同一個 Claude 帳號的兩個資料夾共用該帳號的限制，所以即使設定了 `cross_org`，其中一個也絕不會接替另一個。
- 加上 `--cross-org`，或在 `config.toml` 中設定 `cross_org = true`，ccam 也會在其他組織中選擇。`--fallback` 和儀表板的 `n` 只依循 `cross_org = true` 這個設定。
- 不論 `cross_org` 怎麼設定，`auto_switch` 都絕不離開組織。
- 在 `/ccam:switch` 之後，移到另一個組織一定要等你回答 yes（[詳細說明](/features/next#inside-claude-code)）。

依用量選擇時，如果這條規則排除了所有帳號，ccam 會告訴你：`` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``。

## 分散平行工作

新工作的用量要過一陣子才會反映在數字上，所以同時啟動的工作程序都會把同一個帳號看成剩餘額度最多的帳號。`ccam pick` 和 `ccam agent` 會把每次選擇記錄在 `~/.local/state/ccam/picks/<name>`，並把過去 2 分鐘內選過的帳號排在其他帳號之後。因此只要還有額度的帳號夠多，同時啟動的工作程序就會拿到不同的帳號。如果還有額度的帳號最近都被選過，之後的工作程序會依各帳號剩下的額度分配，並把最近的選擇算進去（[運作方式](/features/pick#how-it-works)）。`auto_switch` 也以同樣的方式記錄它的移動。

選擇會在鎖（`~/.local/state/ccam/picks.lock`）的保護下逐一進行，所以兩個同時啟動的腳本會看到彼此的選擇。選擇並不會保留帳號；如果工作碰到限制也不能中斷，請加上 `--fallback`。`balance` 策略也會分散工作階段，因為每個執行中的工作階段都會計入它所用的帳號。

## auto_switch 選擇帳號時

[`auto_switch`](/features/auto-switch) 和 `--auto` 一樣依用量選擇（`auto_max_usage`、`auto_strategy` 和對話所用的模型），而且只在和它要離開的帳號同類的帳號之間選擇。選中的帳號還必須：

- 以 Claude Code 能更新的登入資訊登入；
- 沒有和要離開的帳號登入同一個 Claude 帳號；
- 沒有使用 API 金鑰；
- 有 ccam 知道的方案；
- 就 ccam 自己的用量查詢所見，沒有開啟用量點數；
- 已在 Claude Code 中信任這個資料夾；
- 如果對話以某個代理執行，和要離開的帳號共用代理：`agents` 和 `plugins` 資料夾以及 `settings.json`，每一項都必須（透過群組）完全相同，或兩邊都沒有。

過去 2 分鐘內已有其他工作階段移入的帳號，會排在其他帳號之後。選擇必須在約 6 秒內完成；用量查詢花的時間更長時，工作階段就留在原處。設定 `usage_source = "claude"` 時，`auto_switch` 只依已儲存的數字決定；這時 ccam 無法得知用量點數是否開啟，所以會假設是關閉的。

## 沒有帳號還有額度時

依用量選擇卻找不到帳號時，ccam 會以代碼 75（`EX_TEMPFAIL`）結束，讓腳本能分辨「稍後再試」和失敗；輪流選擇則會以 `no logged-in account other than <name>` 和代碼 1 停止。沒有任何帳號登入時，ccam 會顯示 `no logged-in account to pick`；所有帳號都已滿或用量未知時，則顯示 `` no account with known usage and headroom (see `ccam usage`) ``。

加上 `--wait` 時，`ccam next --auto`、`ccam pick` 和 `ccam agent` 會改為等待。ccam 會等到第一個已滿帳號的區間重設（重設時間後 30 秒，屆時用量查詢會顯示新的區間），印出 `ccam: no account has room; waiting until 15:10`，然後再選一次。沒有任何帳號說明何時重設時，會在 10 分鐘後再查看一次。單獨使用 `--wait` 最多等 5 小時，`--wait=2h` 則可以設定等待的上限；值要寫在 `=` 後面。如果時間到了還沒有帳號空出來，ccam 會以 75 結束。`--fallback` 搭配寫在帳號名稱前的 `--wait`，也會以同樣的方式等待（[詳細說明](/features/next#run-again-at-the-limit)）。

`auto_switch` 絕不等待：沒有其他帳號還有額度時，Claude Code 會照常處理達到限制的情況（[你會看到什麼](/features/auto-switch#when-nothing-moves)）。

## 設定

適用於所有帳號的設定要放在 `config.toml` 的最上方，位於第一個 `[[group]]`、`[[profile]]` 或 `[[folder]]` 之前。放在其中任何一個下方的設定都會屬於那個表格：ccam 每次啟動時都會發出警告，而會儲存設定的指令在它移走之前都會拒絕執行。`ccam config set <setting> <value>` 可以不開啟檔案就變更設定。

```toml
# ~/.config/ccam/config.toml
auto_max_usage = 80        # keep 20% of each account for interactive work
auto_max_weekly = 97       # a line of its own for the weekly windows
auto_strategy = "expiring" # or "headroom" (the default), "expiring-weekly" or "balance"
cross_org = false          # true: --auto, pick and agent may choose in other organizations
use_priority = true        # each account's priority = N counts (lower first)
```

| 設定 | 單一指令的選項 | 預設值 |
| --- | --- | --- |
| `auto_max_usage` | `--max-usage <1-100>` | 100 |
| `auto_max_weekly` | 無 | 無：`auto_max_usage` 適用於每個區間 |
| 帳號的 `max_usage` | `--max-usage <1-100>` | 無：以 `auto_max_usage` 為準 |
| 帳號的 `auto` | 無 | `true` |
| `auto_strategy` | `--strategy headroom\|expiring\|expiring-weekly\|balance`，或儀表板的 Settings 分頁 | `headroom` |
| `cross_org` | `--cross-org` | `false` |
| `use_priority` | 無 | `false` |

## 相關內容

- [達到限制時繼續工作](/features/next)
- [自動切換帳號](/features/auto-switch)
- [所有帳號的用量](/features/usage)
- [為腳本選擇帳號](/features/pick)
- [其他帳號上的子代理](/features/agent)
