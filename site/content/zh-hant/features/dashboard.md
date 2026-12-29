---
title: "儀表板"
description: "在終端機執行 ccam 會開啟全螢幕儀表板，集中顯示帳號、群組、資料夾規則、擴充功能和檢查結果；每項變更都會先顯示計畫。"
updated: 2026-12-30
order: 10
translation: machine
sourceHash: "a910039104e5"
---

標準輸入和輸出都是終端機時，不帶參數執行 `ccam` 會開啟全螢幕儀表板；否則會印出和 `ccam list` 相同的內容。儀表板列出每個帳號的用量和群組，指令能做的事它也都能做：啟動、新增帳號、登入、變更群組、設定資料夾規則、列出背景工作階段、檢查和修復。啟動帳號或連接背景工作階段時，儀表板會關閉；新增帳號或登入時，則會暫時把終端機交出去，完成後再回到儀表板。

```console
 ccam v0.14.0 · 3 accounts · 2 groups               ✔ default · ▸ this folder · • running

 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Your Claude accounts and their usage limits; enter launches the selected one.

 All accounts (2 of 3)  5-hour ████░░░░  48%   Weekly ██████░░  70%   Fable ████░░░░  49%
    # Account       5-hour        Weekly        Fable         Last  Groups
   1. personal ✔  ↻  72% 1h 40m    41% 3d 6h     88% 3d 6h    -     default
 ❯ 2. work      ▸•   25% 4h 12m   100% 22m       10% 5d 2h    -     default team
   3. side          ✘ not logged in                           -     no group

 enter to launch · n for most room · r to refresh · a to add · ? for shortcuts
```

分頁名稱下方那一行，用一句話說明目前分頁的用途。終端機夠寬時，Accounts 分頁還會顯示每個帳號的電子郵件。終端機寬度約 92 欄以上時，每個分頁的分頁列尾端都會顯示 [`auto_switch`](/features/auto-switch) 是否開啟（僅限 Linux 和 macOS，Windows 會忽略這項設定），在 [Settings 分頁](#the-settings-tab)可以開啟或關閉它。開啟時，Health 分頁會列出還缺少的條件：Claude Code 2.1.214 以上版本，以及每個用 Claude 訂閱登入的帳號都要開啟 ccam 外掛。[優先順序](/docs/account-selection#priority)開啟期間，分頁列在有空間時還會顯示 `priority on`，Accounts 分頁會多出一欄 `Prio`（沒有優先順序則顯示 `-`）。帳號是依預設以外的[策略](/docs/account-selection#choosing-by-usage)選擇時，分頁列在有空間時會顯示策略名稱：`by weekly reset`、`by 5-hour reset` 或 `by balance`。終端機太窄時，會先去掉 `priority on`，再去掉策略。

儀表板每次開啟時，都會在背景向 GitHub 查詢有沒有較新的 ccam 發行版本。第一個畫面不會等查詢結果，離線時也不會顯示任何東西。有新版本時，標題下方會多一行建議你更新：

```console
 ● ccam 0.10.2 is available (you have 0.10.1) · press U to update
```

按 `U` 會先詢問，再用和 [`ccam update`](/features/update) 相同的方式更新：先以 SHA-256 總和檢查碼核對發行版本，再一步到位取代 ccam。你正在用的儀表板仍是舊版，所以請結束後重新執行 `ccam`。如果無法在這裡更新（例如 ccam 是用 `.deb` 套件安裝的），儀表板會顯示和 `ccam update` 相同的建議，更新提示也會繼續留著。

第一個畫面只靠 `config.toml` 繪製，遠不到 100 ms 就會出現；各帳號的用量會在回應後陸續填入。每種限制各占一欄：5 小時區間、涵蓋所有模型的每週區間，以及 Fable 專屬的每週區間；`-` 表示該帳號沒有這個區間。每欄顯示已用掉的百分比和距離重設還有多久（`1h 40m`、`3d 6h`），儀表板開著時會持續倒數；終端機寬度約 94 欄以上時，百分比前面還會畫出長條。百分比到 80% 會變成黃色，到 100% 會變成紅色。`↻` 表示該帳號手上有一次還沒用掉的限制重設，Claude Code 的 `/limit-reset` 可以用掉它。ccam 只能從 Claude Code 三天內最後一次在該帳號資料夾執行時存下的資料得知這件事，所以沒有這個標記的帳號也可能還有，儀表板也無法得知有幾次。查詢失敗時，會以淡色顯示快取的數值。Claude Code 回報已滿的區間，在重設之前都會顯示 100%。

存取權杖過期的帳號（幾個小時沒用就會這樣），一開始會以淡色顯示快取的數值；ccam 同時會像 [`ccam usage --refresh`](/features/usage#expired-logins) 一樣更新權杖，然後顯示目前的數值。如果權杖無法更新，數值會維持淡色；沒有數值時，則顯示淡色的 `⚠ token expired`。舉例來說，在 macOS 鑰匙圈以外，ccam 不會更新執行中帳號的登入資訊。如果另一個帳號的資料夾裡有相同的登入資訊，ccam 只有在你按 `r` 時才會更新，因為更新會讓另一個帳號登出。`⚠ login expired` 表示該帳號需要執行 `ccam login`。

有兩個以上的帳號時，表格上方那一行會顯示所有帳號的限制用掉了多少：每個區間取有回報該區間之帳號的平均百分比，已達限制的帳號以 100% 計算。`All accounts (2 of 3)` 表示有一個帳號沒有資料（還在載入、已登出，或使用 API 金鑰）；Fable 只計入有 Fable 區間的帳號。終端機寬度小於約 75 欄時，這一行只顯示百分比，不畫長條；小於約 62 欄時，它會改以 `All (2 of 3)` 開頭。帳號多到螢幕放不下時，這一行和欄位標題會固定在帳號上方，`↑ 2 more` 和 `↓ 1 more` 則會計算畫面外的帳號數。

## 分頁

| 分頁 | 顯示內容 | 按鍵 |
| --- | --- | --- |
| Accounts | 編號、名稱、電子郵件，5 小時、每週和 Fable 的用量及各自距離重設的時間，上次使用時間，群組；`✔` 是預設帳號，`▸` 是這個資料夾的帳號，`•` 表示執行中（不經 ccam 啟動的 Claude Code 也算：直接執行的 `claude`、IDE、背景工作階段及其常駐程式），`↻` 表示有還沒用掉的限制重設 | 見下文 |
| Agents | [`ccam agents`](/features/agents) 列出的內容：每個帳號的背景工作階段和開啟中的工作階段，以及它們的狀態、資料夾和啟動時間（見下文） | `enter` 連接（同 `ccam attach`），`x` 停止，`r` 重新載入 |
| Tokens | 所有帳號或單一帳號每小時或每天送出和收到的 token 數，以圖表和表格呈現（見下文） | `d` 切換小時或天，`a` 下一個帳號，`↑`/`↓` 移動，`r` 重新計算 |
| Groups | 每個群組共用的項目和成員帳號，以及不屬於任何群組的帳號 | `enter` 編輯，`n` 新增，`e` 重新命名，`x` 移除 |
| Folders | [`ccam folder`](/features/folder) 的規則，以及適用於目前位置的那一條；即使你是經由符號連結進入這個資料夾也一樣（新規則會以解析連結後的路徑儲存） | `n` 在這裡使用某個帳號，`enter` 變更，`x` 移除 |
| Extensions | [`ccam ext`](/features/ext) 顯示的內容：每個擴充功能只列一次，並附上來源群組；`off:` 後面是沒有開啟該外掛的帳號；另外還有帳號自己設定、只在這個資料夾生效的伺服器、`This folder's project`，以及不屬於任何帳號的問題 | `r` 重新載入 |
| Sign-ins | 每個帳號還需要登入的 MCP 伺服器，以及登入連結和它的狀態（見下文） | `enter` 開啟連結，`o` 開啟所有等待中的連結，`p` 貼上重新導向 URL，`x` 略過，`r` 重新檢查 |
| Health | [`ccam doctor`](/features/doctor) 回報的內容，每個帳號一個方框（見下文） | `f` 修復選取的方框，`F` 全部修復（`doctor --fix`），`↑`/`↓` 在方框之間移動 |
| Settings | [優先順序](/docs/account-selection#priority)是否開啟、帳號[依用量選擇](/docs/account-selection#choosing-by-usage)的方式，以及 [`auto_switch`](/features/auto-switch) 是否開啟（見下文） | `↑`/`↓` 移動，`enter` 開啟或關閉，或選擇 |

`←`/`→` 或 `Tab` 切換分頁，`?` 列出目前分頁的按鍵。`r` 會略過短暫的快取重新查詢用量、更新過期的存取權杖，並重新載入 Agents、Tokens、Extensions、Sign-ins 和 Health 分頁。`q` 或 `Esc` 結束儀表板。如果已經送出權杖更新請求，結束儀表板或啟動帳號時會等它完成：伺服器可能已經換掉更新權杖，只有它的回應裡才有新的登入資訊。

## Accounts 分頁的按鍵

| 按鍵 | 作用 |
| --- | --- |
| `Enter` | 以選取的帳號啟動 Claude Code |
| `1`–`9` | 移到該編號的帳號；快速輸入 `1` `2` 可以移到 12 號。只有 `Enter` 會啟動 |
| `↑`/`↓`、`k`/`j` | 移動 |
| `n` | 啟動 [`ccam next --auto`](/features/next) 會選的帳號（[選擇方式](/docs/account-selection#choosing-by-usage)） |
| `o` | 帶選項啟動：`--continue`、`--resume`、其他參數，或試執行 |
| `u` | 用量詳情：5 小時、每週和各模型的區間及重設時間、帳號是否有還沒用掉的限制重設，以及數字的來源 |
| `a` | 新增帳號（使用下文的設定精靈） |
| `l` | 重新登入 |
| `s` | 選擇帳號所屬的群組 |
| `d` | 設為預設帳號 |
| `f` | 在目前的資料夾使用這個帳號 |
| `e` | 重新命名 |
| `c` | 設定或移除快捷指令 |
| `p` | 設定這個帳號的[優先順序](/docs/account-selection#priority)：1 或更大，數字越小越先使用；留空表示沒有。只有在 [Settings 分頁](#the-settings-tab)中開啟時，優先順序才會生效 |
| `x` | 移除帳號（會先詢問，預設選取 No） |

## Health 分頁

開啟 Health 分頁時，它會執行 [`ccam doctor`](/features/doctor) 的檢查，畫出相同的畫面：第一行為每個帳號標一個記號，下面每個帳號各有一個方框。方框裡每一列代表一個檢查過的項目，最前面是 `Folder`、`Login` 和 `Share links`，並以 `✔`（正常）、`ℹ`（資訊）、`⚠`（警告）或 `✘`（錯誤）標示，讓你一眼看出哪個帳號在哪裡出了問題。不屬於任何帳號的檢查結果放在 `General` 方框。

```console
 ✘ personal   ⚠ work

 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

 4 problems; f repairs the selected box, F all of them (ccam doctor --fix).
```

`↑`/`↓` 在方框之間移動，選取的方框會以強調色的邊框標出。`f` 只修復選取的方框，做法和 `ccam doctor --fix` 相同：在帳號的方框上只修復那個帳號，在 `General` 方框上則修復不屬於任何帳號的問題（外掛路徑和快捷指令）；其他帳號只會重新檢查。修復前會先詢問（``Like `ccam doctor --fix`: missing links and group folders are made, and a real file where a link belongs is backed up first; where the group has its own copy, the account then sees the group's. Nothing is lost.``），沒有東西要修復的方框只會顯示 `nothing to repair in <name>`。`F` 會像 `ccam doctor --fix` 一樣一次修復全部，`r` 則重新檢查。

## Agents 分頁

Agents 分頁顯示 [`ccam agents`](/features/agents) 印出的內容：每個帳號的背景工作階段和開啟中的工作階段，以及各自所屬的帳號。第一次開啟這個分頁、按下 `r`、停止工作階段之後，以及設定變更之後，它都會同時詢問每個帳號的 Claude Code（`claude agents --json`，每個帳號的逾時為 15 秒），所有帳號回應之前會顯示 `Asking every account's Claude Code for its sessions…`。

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Background agents and open sessions of every account; enter attaches to one.

    Account   ID        Name   State          Folder      Started
 ❯  work      -         -      open (busy)    ~/code/web  now
    personal  49ec0028  probe  blocked, idle  ~/code/app  12m

 ✘ lab: could not list its sessions: exit status 1 'claude agents --json' is
   not available in this environment.

 enter to attach · x to stop · r to reload · ? for shortcuts
```

`State` 欄顯示背景工作階段的狀態，以及它的行程正在做什麼；互動式工作階段則顯示 `open`，和 `ccam agents` 一樣。無法查詢某個帳號時，清單下方會有一行 `✘`，顯示 Claude Code 的回應，例如上面的 `lab`：這個帳號關閉了 agent view。已結束的背景工作階段不會列出（`ccam agents --all` 才會列出）；所有帳號都回應了卻沒有任何工作階段時，分頁會顯示 ``No sessions. Start one in the background with `ccam <account> --bg "…"`.``。終端機較窄時，分頁會依序省略 `Started`、`Name`、`Folder` 欄，並從左側截短過長的資料夾路徑。

在背景工作階段上按 `Enter`，儀表板會關閉，並在這個終端機以該工作階段的帳號開啟它，和 `ccam attach <id>` 的做法相同；儀表板不會再回來（在 Claude Code 裡，`←` 會進入它的 agent view，`Ctrl+Z` 則回到 shell）。開啟中的工作階段沒有 ID，所以對它按 `Enter` 或 `x`，只會提示需要選擇背景工作階段。`x` 會先詢問，預設選取 `No, keep it`：``It runs as personal. Like `ccam personal stop 49ec0028`, Claude Code stops it and keeps its conversation, which `ccam attach 49ec0028` opens again.``。確認停止後，ccam 會以該帳號執行 `claude stop <id>`，顯示 ``49ec0028 (personal) stopped; `ccam attach 49ec0028` opens it again`` 或無法停止的原因，再重新讀取清單。

## Tokens 分頁

Tokens 分頁顯示各帳號每小時用了多少 token，以及依 API 價格計算的費用，讓你看出工作發生在什麼時候，以及這幾天下來的變化。它計算的請求和 [`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens) 相同，來自這台電腦上的對話：不包含 claude.ai，也不包含同一個帳號在其他電腦上的用量。

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Tokens sent and received per hour on this computer; cost at API list prices.

 Tokens per hour · all accounts · 24h 1.0B ($1,046) · 7d 6.7B ($5,180) · counted at 14:30

 246.5M │          █
        │          █▂                 ▂     ▆                                             ▁
        │    ▁▆    ██                 █▂  ▁ █                  ▄ ▁▅▅ ▂                   ▄█
        │    ███ ▄▅██▆   ▇            ██ ▇████               ▁▂█ ███▄█   ▁           ▃▅▁ ██
        │   ▂███▅█████▄ ▅█▇         ▃▇██▅█████▅ ▆▇█         ▃███▆█████▅ ▇█▅         ▄███▇██
      0 └─────────────────────────────────────────────────────────────────────────────────▲
                12:00       12-27       12:00       12-28       12:00       12-29

    Hour          Tokens       Cost     Sent  Received  From cache  Requests
 ❯  12-29 14:00   155.2M    $181.06   154.4M    878.4k         89%       460
    12-29 13:00   122.3M    $161.37   121.6M    683.2k         87%       362
    12-29 12:00    41.1M     $94.98    40.9M    195.2k         74%       120
   ↓ 141 more

 d for days · a for one account · r to count again · ? for shortcuts
```

圖表中最新的一小時在最右邊，表格中則在最上面，`▲` 標示選取的項目。`Tokens` 是 `Sent` 加上 `Received`。`Cost` 是依 Claude API 的公開定價換算成美元的費用，只是供比較用的預估值：訂閱方案並不是依此計費。`Sent` 是請求帶出的所有內容：新的輸入、從提示詞快取讀取的部分，以及寫入快取的部分；`From cache` 是其中從快取讀取的比例。`d` 在小時（最近 30 天）和天之間切換，`a` 從所有帳號依序切換到每個有 token 的帳號。`?` 代表無法判斷帳號的請求，以及已移除的帳號。終端機少於 22 列時，只顯示表格，不顯示圖表。

Claude Code 會刪除舊對話，除非 `cleanupPeriodDays` 另有設定，否則是 30 天後刪除，所以 ccam 把每小時的數字保存在 `~/.local/state/ccam/token-hours.json`：只有時間、帳號名稱、數量和費用，絕不保存提示詞或回覆的內容。第一次開啟這個分頁時，ccam 會讀取最近 30 天的資料，可能需要幾秒鐘；之後只讀取新增的部分。它只在你開啟分頁和按 `r` 時計算，背景中不會執行任何東西，所以請至少每 30 天開啟一次這個分頁，才不會出現缺漏。

## Sign-ins 分頁

每個帳號各自保有 MCP 伺服器的登入，所以五個帳號都載入的伺服器需要登入五次。Sign-ins 分頁把這些登入集中列在同一個畫面上，並替你啟動。開啟這個分頁時，以及按下 `r` 時，ccam 會在目前的資料夾中以每個帳號同時執行 `claude mcp list`（每個帳號的逾時為 60 秒），留下回報為 `Needs authentication` 的伺服器：帳號自己的伺服器、這個資料夾中已核准的專案伺服器、外掛伺服器和 claude.ai 連接器。帳號只從使用預設 `mcp_strategy = "flag"` 的群組取得的伺服器不會列出，因為 ccam 只在啟動工作階段時才把這些伺服器交給 Claude Code，`claude mcp list` 和 `claude mcp login` 都看不到它們。因為 `mcp_strategy = "sync"` 或為了 Remote Control 而複製到帳號 `.claude.json` 中的群組伺服器則會列出（[MCP 共用](/features/mcp#how-it-works)）。

每個帳號回應之後，它的列就會出現在 `Checking 3 accounts…` 下方。所有帳號都回應之後，ccam 會為每一列以該帳號執行 `claude mcp login <server> --no-browser`，一次最多六個；其他列在有空位之前會顯示 `queued`。

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 MCP servers each account still has to sign in to; open the links to sign in.

 ❯  personal  linear                                                          ✓ signed in
    personal  plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 3:41
    side      linear                ✗ the login ended without storing a token
    work      claude.ai Gmail       https://claude.ai/api/organizations/x/m…  open link
              sign in to claude.ai as me@work.example first
    work      plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 4:11

 enter open link · o open all · p paste redirect URL · x skip · r check again
```

每個連結都是終端機超連結，大多數終端機可以用 Ctrl+點選或 Cmd+點選開啟。`Enter` 會在瀏覽器中開啟選取的連結，`o` 會先詢問，再開啟所有等待中的連結；ccam 絕不會自行開啟瀏覽器分頁。Claude Code 會等瀏覽器 5 分鐘，狀態欄會倒數這段時間。時間到了之後，ccam 會重新開始登入，該列會得到新的連結；只要儀表板還開著，就會一直這樣做。

在瀏覽器中核准之後，該列會變成 `✓ signed in`。ccam 是依據帳號已儲存的權杖來判斷，而不是看登入如何結束。登入會先撤銷該伺服器現有的權杖，所以 ccam 只為帳號還沒有權杖的伺服器啟動登入，並在每次啟動前再確認一次；如果讀不到帳號的登入資訊，該列會直接失敗。如果在 ccam 為某個伺服器啟動任何登入之前，帳號就已經有它的權杖，例如權杖儲存之後伺服器位址變了，這個伺服器就不會得到連結，該列會顯示 `has a token already; sign in again with /mcp in Claude Code`。

失敗的列會顯示 `✗` 和一行原因。如果連續三次逾時，而且每次都在啟動後不到兩分半鐘，該列也會這樣結束。`x` 會略過一項登入，直到下次檢查；`r` 會重新檢查每個帳號，並重新啟動失敗和略過的列。

claude.ai 連接器屬於 Claude 帳號，所以屬於同一個 Claude 帳號的幾個帳號會共用一列連接器。它的連結會讓瀏覽器當下登入的那個 claude.ai 帳號完成登入，所以該列會說明要用哪個帳號（`sign in to claude.ai as me@work.example first`），而且 `o` 不會開啟連接器連結：請用 `Enter` 逐一開啟。ccam 看不到連接器的登入何時完成。用 `Enter` 開啟之後，狀態會從 `open link` 變成 `opened`；已登入的連接器在下次檢查時不再列出，並從下次啟動 Claude Code 起生效。

在透過 SSH 連線的機器上，瀏覽器是在另一台電腦上執行。核准之後，瀏覽器會前往一個無法載入的 `http://localhost:…/callback?code=…&state=…` 位址，分頁上會顯示 `On a remote machine, press p and paste the address from the browser after approving.` 按下 `p` 貼上這個位址，ccam 會把它交給等待中的登入。ccam 會先確認這個位址屬於選取列目前的連結；如果它來自另一列或已過期的連結，就會以 `this redirect URL belongs to another sign-in or an expired link` 拒絕。連接器沒有需要貼上的位址。

查看其他分頁時，登入仍會繼續進行。儀表板關閉時登入會停止，為了新增帳號或登入而把終端機交出去時也會停止。無法檢查的帳號會在清單下方多一行，例如 `could not check: claude mcp list did not finish within 1m0s`。如果沒有需要登入的伺服器，分頁會顯示 `Every account is signed in to every MCP server it loads.`

## Settings 分頁

Settings 分頁放的是適用於所有帳號、而不是單一帳號的選擇。`↑`/`↓` 在它的六列之間移動，`Enter` 會變更游標所在的那一列。每項變更都會立刻儲存到 `config.toml`，狀態列會說明改了什麼。

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 How ccam chooses accounts and what it does at a usage limit.

 Priority
 ❯ [✔] Use priorities        lowest priority number first (p on Accounts)

 Choose accounts by
   (●) Most room now         the least 5-hour use, then weekly
   ( ) Weekly reset soonest  waste no weekly quota
   ( ) 5-hour reset soonest  waste no 5-hour quota
   ( ) Even weekly use       the most weekly quota left per day

 At a usage limit
   [ ] auto_switch           move a session to another account with room

 enter to change · ↑/↓ to move · ? for shortcuts
```

- `Use priorities` 會開啟或關閉 `use_priority`。帳號的優先順序數字在 Accounts 分頁用 `p` 設定，這些數字只有在這一列開啟時才會生效（[優先順序](/docs/account-selection#priority)）。狀態列會顯示 `priority is on: the lowest number with room goes first` 或 `priority is off: accounts are chosen by usage alone`。
- `Choose accounts by` 底下的四列是[策略](/docs/account-selection#choosing-by-usage)，有標記的那一列是目前使用的策略。在其他列按 `Enter` 會選擇它，並儲存為 `auto_strategy`：`Most room now` 是 `headroom`，`Weekly reset soonest` 是 `expiring-weekly`，`5-hour reset soonest` 是 `expiring`，`Even weekly use` 是 `balance`。因為 `headroom` 是預設值，選擇 `Most room now` 會從檔案中移除 `auto_strategy`。狀態列會顯示類似 `accounts are now chosen by weekly reset soonest (expiring-weekly)` 的訊息。在有標記的那一列按 `Enter` 不會寫入任何東西。如果 `config.toml` 中的 `auto_strategy` 是 ccam 不認得的值，就沒有任何一列有標記，選擇任何一列都會取代它。
- `auto_switch` 會開啟或關閉同名的設定（僅限 Linux 和 macOS）。按 `Enter` 會立刻關閉它；開啟前則會先詢問，因為它會在帳號之間移動你的工作階段，這樣做是否符合 Anthropic 的條款，由你自己決定（[詳細說明](/features/auto-switch#anthropic-s-terms)）。變更只會套用到之後啟動的工作階段。Windows 會忽略這項設定：這一列會以淡色顯示並標示 `ignored on Windows`，按 `Enter` 只會說明這一點，不會儲存任何東西。

## 變更群組

在 Groups 分頁按 `Enter` 會開啟編輯器：左邊是項目，右邊是帳號，用 `Tab` 切換，用 `Space` 勾選或取消。如果某個帳號已經從其他群組取得某個項目，該項目會變成灰色並附上原因；會重複取得同一個項目的帳號也是如此。每個項目只能來自一個群組。按 `Enter` 會顯示計畫：

```console
 ──────────────────────────────────────────────────────────────────────────────
  Groups of side

  ● side  +history (group team)
    ⎿  link     projects, history.jsonl: profiles/side → groups/team

  Do you want to apply this plan?
  ❯ 1. Yes
    2. No
```

如果某個檔案和群組的副本不同，ccam 會先問你要怎麼處理（保留群組的、使用我的，或合併）。接著變更會在背景執行，用的程式碼和 [`ccam group`](/features/share) 相同：先儲存設定，再依序搬移每個帳號的資料，原始檔案則放進 `.ccam-backup/`；不再共用 MCP 的帳號，會把群組的伺服器保留在自己的 `.claude.json` 裡。

如果變更會搬移執行中帳號的資料，ccam 會拒絕並指出是哪個帳號，即使該帳號是在計畫開著時才啟動的也一樣。另一個 ccam 行程改了群組、讓計畫過時的話，ccam 會以 `the groups changed while this plan waited; nothing was moved, make the change again` 拒絕。另一個 ccam 行程正在變更群組時，新的變更、重新命名或移除會顯示 `another ccam process is changing the groups right now`；如果上一次變更中途停止，這些操作要等你在 Health 分頁按 `F`（或執行 `ccam doctor --fix`）把它完成後才會進行。

## 新增帳號

按 `a` 會開啟設定精靈，和 `ccam add` 在終端機上使用的是同一個：

1. 帳號名稱。
2. 登入方式：現在用 Claude 訂閱登入（在瀏覽器中）、使用 [API 金鑰](/features/api)，或稍後再用 Claude 訂閱登入。
3. 使用 API 金鑰時：ccam 每次啟動時從哪裡讀取金鑰（`env:NAME` 或 `command:COMMAND`）、端點、金鑰的傳送方式和模型。
4. 要加入的群組，`default` 已預先勾選（還沒有任何群組時，則改為選擇 `default` 群組要共用的項目）。
5. 快捷指令，需要的話再設定。
6. 確認摘要。

`Esc` 回到上一步；在第一步按下則會關閉設定精靈。

## 移除帳號

按 `x` 不會立刻移除：ccam 會先詢問（預設選取 No），並說明移除會做什麼：`It is logged out first (its login is revoked), then its folder goes to ccam's trash; the groups' shared files stay.` API 金鑰帳號沒有可以撤銷的登入；如果另一個帳號持有同一份登入資訊，ccam 也不會將它登出。匯入的帳號會保留它的資料夾：`It was imported, so its folder /home/me/.claude stays where it is: it leaves its groups first and keeps a copy of what they share, then ccam forgets it.`

## 色彩

配色比照 Claude Code 終端機介面各類元素的用色，所以 ccam 和它放在一起看起來很協調；群組名稱的顏色則由名稱決定。ccam 會向終端機查詢背景色，再選擇淺色或深色主題。你也可以自己指定，寫在 `config.toml` 的最上方，也就是第一個 `[[group]]`、`[[profile]]` 或 `[[folder]]` 之前：

```toml
theme = 'dark'   # auto (default), dark, light, dark-daltonized, light-daltonized, dark-ansi, light-ansi
```

`-daltonized` 主題適合紅綠色盲，`-ansi` 主題則使用終端機本身的 16 色。設定 `NO_COLOR` 會關閉色彩。

## 複製 ~/.claude 新增的內容

有些工具會把技能、外掛、hook 或 MCP 伺服器安裝到 `~/.claude` 和 `~/.claude.json`。直接執行的 `claude` 讀得到它們，ccam 的帳號卻讀不到。儀表板每次開啟時，ccam 會在背景把這些檔案和上次看到的內容比對。如果有新內容會影響到帳號，等沒有其他對話框開著時，它會詢問一次：

```console
 ──────────────────────────────────────────────────────────────────────────────
  ~/.claude changed

  Since ccam last looked, ~/.claude gained:
    skills/        new: find-skills, review
    settings.json  adds hooks.SessionStart
    MCP servers    new: linear
  Copy them into every account (personal, work, side)?

  ❯ 1. Copy into every account
    2. No, skip these changes
```

- `1` 會複製這些內容。每個項目會複製到共用它的群組，讓群組的所有成員都拿到一份；也會複製到每個沒有透過任何群組取得該項目的帳號資料夾。狀態列會說明哪些帳號拿到了它。
- `2` 會記下 `~/.claude` 目前的內容，但不複製任何東西：`skipped; ccam asks again when ~/.claude changes`。
- `Esc` 會關閉對話框，也不記下任何內容，所以下次開啟儀表板時會再問一次。

第一次時 ccam 還沒有任何記錄，因此對話框的標題是 `Copy from ~/.claude`，列出 `~/.claude` 有、帳號卻沒有的內容。如果沒有任何東西會改變，儀表板就不會詢問。

複製的範圍：`settings.json`、`keybindings.json`、`CLAUDE.md`、資料夾 `agents`、`commands`、`skills`、`plugins`、`output-styles` 和 `rules`，以及 `~/.claude.json` 中的使用者 MCP 伺服器。也就是 [群組](/features/share)能共用的項目，不含對話記錄。ccam 不會刪除已從 `~/.claude` 移除的內容，也不會複製 `hooks/`、`skills/synced/` 和登入權杖。

- 帳號自己改過的檔案會維持原樣。只有在帳號中的副本仍是 ccam 上次在 `~/.claude` 看到的那一份時，ccam 才會取代檔案；否則狀態列結尾會顯示 `1 file differs in the accounts and stays as it is`。`settings.json` 和 `keybindings.json` 則是合併：新增的鍵會加入，有衝突時以帳號自己的值為準。外掛登錄檔中的路徑會改指向群組或帳號的資料夾。
- 外掛市集（`plugins/marketplaces/<name>`）是一份完整的 checkout，所以 ccam 只會整個更新或完全不更新：只有在帳號仍完整保有 ccam 上次在 `~/.claude` 看到的內容時才會更新。如果帳號改過其中任何檔案，整個市集就維持帳號現有的樣子；如果帳號缺少 ccam 之前看過的市集，就完全不會複製它。`~/.claude` 新增的市集會複製到每個帳號。
- 被取代或合併的檔案，會先複製到該群組或帳號資料夾中的 `.ccam-backup/<time>/`。
- Claude Code 可能正在寫入的 `.claude.json`，ccam 不會寫入：它的 MCP 伺服器會先等待，狀態列會顯示 `MCP servers wait until no session runs in side`，工作階段結束後的下一次儀表板會再問一次。
- `~/.claude` 和 `~/.claude.json` 只會被讀取。ccam 把自己的記錄存在 `~/.local/state/ccam/claude-home.json`。

## 安全性和特殊情況

- 儀表板呼叫的函式和指令相同，所以所有規則照樣適用：搬移資料前先顯示計畫、拒絕變更執行中的帳號、保留備份，登入權杖也絕不會離開所屬的帳號。
- 儀表板沒有試執行：不帶名稱的 `ccam --dry-run` 會印出這個資料夾的帳號會怎麼啟動；在某個帳號上按 `o`，則可以只試執行那一次啟動。
- Claude Code 啟動或登入畫面開啟之前，終端機會先恢復原狀。
- 畫面太小、放不下對話框時，會先省略分頁的列；過長的行會以 `…` 截斷，不會換行。畫面高度不夠時，接著省略空白行和分頁說明，讓按鍵提示那一行保持可見。小於 40 欄或 8 列時，儀表板只會顯示 `Too small: ccam needs 40x8 (now 36x7)`。
- 正在套用變更、移除、更新或修復時按 `Ctrl+C`，ccam 會等它完成：狀態列會顯示 `ccam quits when it is done.`
- 用 `U` 更新 ccam 之後，儀表板從新增帳號或登入回來時，不會再出現更新提示。

## 相關內容

- [在帳號之間共用](/features/share)
- [切換帳號](/features/launch)
- [新增帳號](/features/accounts)
- [所有帳號的用量](/features/usage)
