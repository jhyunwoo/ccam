---
title: "在帳號之間共用"
description: "ccam 群組讓 Claude Code 帳號之間共用 MCP 伺服器、settings.json、CLAUDE.md、擴充功能和對話記錄，每個帳號的登入資訊則各自獨立。"
updated: 2026-11-29
order: 7
translation: machine
sourceHash: "737df85c56b7"
---

每個帳號都保有自己的登入資訊，其他所有內容則都可以透過**群組**共用：群組指定要共用的項目和其中的帳號，ccam 會把這些帳號的檔案連結到同一個資料夾 `~/.local/share/ccam/groups/<group>/`，所以在一個帳號中所做的變更，所有帳號都看得到。

## 可以共用的項目

| 項目 | 共用的內容 |
| --- | --- |
| `mcp` | MCP 伺服器：群組的 `mcp.json`，在啟動時傳給 Claude Code（[共用的 MCP 伺服器](/features/mcp)） |
| `settings` | `settings.json`：權限、hook、模型、狀態列 |
| `memory` | 全域 `CLAUDE.md` |
| `extensions` | `agents/`、`commands/`、`skills/`、`plugins/`、`output-styles/`、`rules/` |
| `history` | 對話記錄：`projects/` 和 `history.jsonl`，讓另一個帳號可以接續對話 |

你的第一個帳號會建立 `default` 群組，共用對話記錄以外的所有項目；之後新增的帳號除非你另外指定，都會加入這個群組。如果帳號所屬的群組都沒有共用某個項目，這個項目就留在帳號自己的資料夾中。

登入檔案 `.credentials.json` 和 `.claude.json` 永遠不會共用。ccam 只連結固定清單上的路徑，而這兩個檔案不在清單上。

## 群組

最常見的變更，是讓一個帳號的對話可以在另一個帳號接續。只要把對話記錄加入群組：

```sh
ccam group set default --add history
```

之後 `default` 中的每個帳號都會共用同一份對話記錄。一個帳號可以屬於多個群組，但每個項目只能來自一個群組。如果只想讓 `work` 和 `side` 共用對話記錄，而不和其他帳號共用，就不要讓 `default` 共用對話記錄，另外為這兩個帳號建立一個群組。寫在 `config.toml` 中就像這樣：

```toml
[[group]]
name = 'default'
items = ['mcp', 'settings', 'memory', 'extensions']
members = ['personal', 'work', 'side']

[[group]]
name = 'team'
items = ['history']
members = ['work', 'side']
```

`ccam share work` 會顯示一個帳號共用哪些項目、透過哪個群組共用。[儀表板](/features/dashboard)的 **Groups** 分頁也能做同樣的變更；在帳號上按 `s` 就能選擇它的群組。

## 用法

帳號可以用名稱或編號指定；項目則寫成以逗號分隔的清單，可用的有 `mcp`、`settings`、`memory`、`extensions` 和 `history`。新增帳號時，可以用 `ccam add --group <group>`（可重複指定）或 `--no-group` 選擇它的群組（[新增帳號](/features/accounts)）。

### 查看群組

```sh
ccam group
ccam group show default
ccam share work
```

`ccam group`（或 `ccam group list`）會列出群組、各群組共用的項目和其中的帳號。`ccam group show default` 還會顯示群組的資料夾和 MCP 伺服器。`ccam share work` 則從另一邊來看：一個帳號共用哪些項目，又是透過哪個群組。

```console
$ ccam group
Group    Shares                          Accounts
default  mcp settings memory extensions  personal, work, side
team     history                         work, side

$ ccam share work
Sharing for work
  mcp         MCP servers                        group default
  settings    settings.json                      group default
  memory      global CLAUDE.md                   group default
  extensions  agents, commands, skills, plugins  group default
  history     conversation history               group team
Groups: default, team. Change them with `ccam group`.
```

### 建立群組

```sh
ccam group add team --items history --members work,side
```

`ccam group add` 會建立一個群組，在 `--members` 指定的帳號之間共用 `--items` 指定的項目。你可以省略 `--members`，之後再用 `ccam group join` 加入帳號。這些帳號中的項目會移到群組的資料夾：第一份直接放進去，其餘的再合併進去，內容不同的檔案則保留在該帳號的備份中（[帳號開始共用時](#when-an-account-starts-sharing)）。`--from <account>` 決定先放入哪個帳號的那一份；沒有指定時，預設帳號優先，其餘帳號依編號排列。

### 變更群組共用的項目

```sh
ccam group set default --add history
ccam group set default --remove history --fresh
ccam group set team --items history,memory --from work
```

`--add` 讓群組中的每個帳號開始共用這些項目，`--remove` 則讓它們停止共用；兩者可以同時使用。`--items` 會直接設定完整的清單，不能和前兩者並用。停止共用某個項目的帳號會保留一份群組內容的副本，加上 `--fresh` 時則從空白開始（匯入的資料夾仍會保留一份）。`--from` 的作用和在 `ccam group add` 中相同。

### 加入和移出帳號

```sh
ccam group join team personal
ccam group join team personal --replace
ccam group leave team side
```

`ccam group join team personal` 把 `personal` 加入 `team`，讓它開始共用群組的項目。如果帳號已經從另一個群組取得其中某個項目，ccam 會拒絕；`--replace` 則會先讓它離開那個群組。`ccam group leave team side` 把 `side` 移出群組：它會保留一份群組項目的副本，MCP 伺服器也包括在內；加上 `--fresh` 則從空白開始（[帳號停止共用時](#when-an-account-stops-sharing)）。兩個指令都可以一次指定多個帳號。

### 重新命名和移除群組

```sh
ccam group rename team pair
ccam group remove pair --leave
```

`ccam group rename team pair` 只在設定中重新命名群組，所以什麼都不會移動。`ccam group remove pair --leave` 會先把群組的帳號移出（每個帳號都保留一份項目副本），再移除群組；沒有加 `--leave` 時，ccam 會拒絕移除仍有帳號的群組（[詳細說明](#renaming-removing-and-the-old-format)）。

### 計畫、詢問和試執行

```sh
ccam --dry-run group set default --add history
```

每個會移動資料的指令都會印出計畫，針對每個和群組副本內容不同的檔案詢問你，並在變更任何東西之前詢問 `Proceed? [y/N]`：

```console
$ ccam group set default --add history
Plan (paths in /home/me/.local/share/ccam):
personal: +history (group default)
  move     projects, history.jsonl: profiles/personal → groups/default (first content of the group)
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/personal → groups/default
work: +history (group default)
  merge    new files in projects: profiles/work → groups/default
  conflict profiles/work/history.jsonl ↔ groups/default/history.jsonl: merge by line
  back up  projects, history.jsonl: profiles/work → profiles/work/.ccam-backup/20261023-213057
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/work → groups/default
  Note: projects: 1 file differs from the group's copy (-home-me-code-app/s1.jsonl); the group's is kept, the account's stays in profiles/work/.ccam-backup/20261023-213057/projects
Proceed? [y/N]
```

`--dry-run` 只印出計畫，不變更任何東西；`ccam group rename` 本來就不移動任何東西，所以不接受它。`--prefer group|mine|merge` 會用同一種方式決定所有衝突，不再逐一詢問。`-y` 或 `--yes` 會不詢問直接執行，衝突則依 `--prefer` 決定，沒有指定時採用每個檔案的預設選擇（[衝突](#how-it-works)）。

## 帳號開始共用時

帳號開始共用某個項目時（它加入了群組，或它的群組新增了這個項目），ccam 會：

1. 為每個帳號印出計畫，列出將移動、複製或連結的每個檔案，並在開始前徵求你的同意；
2. 群組還是空的時，把帳號的檔案移到群組資料夾，否則只加入群組還沒有的檔案；
3. 同一個檔案內容不同時，詢問要保留群組的版本、使用你的版本，還是合併 JSON；
4. 把你的原始檔案保留在帳號資料夾內的 `.ccam-backup/<time>/`；
5. 以指向群組的連結取代原始檔案。

對話檔案以工作階段 ID 命名，所以多個帳號的對話記錄可以合併在一起，不會衝突。

Claude Code 正以某個帳號執行時，不論它是怎麼啟動的（背景工作階段也算），ccam 都不會變更這個帳號，因為工作階段會持續寫入正在移動的檔案。請先結束工作階段。ccam 在儲存前會再檢查一次，所以就算工作階段是在 ccam 等你回答時才啟動，ccam 也會發現。

## 帳號停止共用時

```sh
ccam group leave team work
ccam group set default --remove history
```

`ccam group leave team work` 讓一個帳號離開群組，`ccam group set default --remove history` 則讓整個群組停止共用某個項目。不論哪一種，連結都會移除，帳號會得到一份群組目前內容的副本；群組的 MCP 伺服器會寫入帳號自己的 `.claude.json`，和它原有的伺服器並列。如果想改為從空白開始，請加上 `--fresh`，計畫會列出將不再載入的 MCP 伺服器。`~/.claude` 這類匯入的資料夾一定會保留一份副本。群組則會為其他帳號保留它的內容。

## 複製現有的設定

如果你在使用 ccam 之前就用過 Claude Code，你的設定在 `~/.claude`，MCP 伺服器則在 `~/.claude.json`。`ccam migrate` 會把它們複製到群組，讓共用這些項目的每個帳號都能使用：

```sh
ccam migrate
```

ccam 會先顯示要複製的內容並詢問你。它只讀取 `~/.claude`，絕不複製登入資訊，而且只有加上 `--history` 才會複製對話記錄。核取清單、選項和 MCP 登入的說明，請參閱[複製現有的設定](/features/migrate)。

## MCP 伺服器

Claude Code 把 MCP 伺服器和登入資訊一起存放在 `.claude.json`，所以這個檔案無法共用。ccam 改為把群組的伺服器保存在群組的 `mcp.json` 中，並以 `--mcp-config=<group>/mcp.json` 啟動 Claude Code：

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp list
```

你在工作階段中用 `claude mcp add` 新增的伺服器只會留在那個帳號；下次啟動該帳號時，ccam 會列出這個伺服器，並附上把它移到群組的指令（`ccam mcp import work gh`）。使用 OAuth 登入的伺服器，登入狀態存放在各帳號的登入資訊中，所以請在每個帳號中用 `/mcp` 各登入一次。指令、`sync` 策略和 Remote Control 的說明，請參閱[共用的 MCP 伺服器](/features/mcp)。

## 兩個帳號在同一個資料夾

共用對話記錄的帳號會寫入相同的檔案。如果某個資料夾中已經有同一群組的另一個帳號在執行，你又在那裡啟動第二個 Claude Code 工作階段，ccam 會警告你並詢問是否繼續。

## 運作方式

涉及的檔案：

- `~/.config/ccam/config.toml`：`[[group]]` 項目，包含 `name`、`items`、`members`，以及資料夾名稱不同時的 `dir`。
- `~/.local/share/ccam/profiles/<name>/`：帳號的 `CLAUDE_CONFIG_DIR`。
- `~/.local/share/ccam/groups/<folder>/`：共用的副本。

讀取 `config.toml` 時，每個帳號的群組會解析成每個項目對應一個資料夾。五個帳號大約只需要 25 µs，所以啟動時仍然只讀取 `config.toml`。如果設定中有帳號會從兩個群組取得同一個項目，就是錯誤，修正之前什麼都不會啟動。

變更會先套用在設定的副本上：

1. 指令修改這份副本，修改時會檢查規則。
2. ccam 比較新舊設定，為每個項目有變動的帳號建立計畫。計畫會一個接一個建立，每份計畫都看得到前面的計畫將放進群組資料夾的內容，所以只有第一個帳號會把自己的那一份移進去。群組的第一份副本依序來自：群組資料夾（如果它已經有一份）、`--from` 指定的帳號、預設帳號，接著是依編號排列的其他帳號。
3. 如果其中有帳號正在執行（不論 Claude Code 是怎麼啟動的；``work is running; quit Claude Code there first, then change the groups (`ccam agents` lists the sessions)``），或在沒有開發人員模式的 Windows 上有檔案需要連結，ccam 會拒絕。
4. ccam 解決衝突（詢問你，或依 `--prefer`），印出計畫，並請你確認。
5. 儲存前，ccam 會再檢查一次。如果在 ccam 等你回答期間有帳號啟動，變更就會停止；如果另一個 ccam 行程在這段期間變更了相同的群組，變更也會停止（`the groups changed while this plan waited; nothing was moved, make the change again`）。新的設定會在移動任何東西之前先儲存，這次變更也會記錄在 `~/.local/state/ccam/group-change.json`。如果某個步驟中途停止，這份記錄會留下來：`ccam doctor --fix` 會依原本的順序、用你給過的回答完成這次變更，包括 MCP 的步驟；在那之前，不會開始其他群組變更（``the last group change stopped halfway; finish it with `ccam doctor --fix` first``）。
6. MCP 的步驟最先執行。帳號把擴充功能移出群組時，群組外掛清單中經過帳號資料夾的路徑，都會改為指向群組資料夾（計畫中的 `group plugin lists:`）。接著依序執行各份計畫。每個步驟都是把資料移到群組或備份資料夾；只有和群組副本完全相同的檔案會直接刪除，不放進備份。

ccam 保有一份允許清單，列出每個項目涵蓋的路徑。不在清單上的東西永遠不會進入群組。ccam 也明確把 `.credentials.json` 和 `.claude.json` 列為絕不共用，只要其中之一出現在清單中，就會以內部錯誤停止。`mcp` 項目沒有路徑：伺服器清單存放在 `.claude.json` 裡，所以 [MCP 共用](/features/mcp)要透過群組的 `mcp.json` 運作。

以下是 `side` 開始共用對話記錄、而群組已經有內容時，`projects/` 這個資料夾會發生的事：

<!-- motion:share-on -->

如果群組在這個路徑還沒有任何內容，這個帳號就是第一個共用它的帳號，它的資料夾會原封不動地移過去。否則群組缺少的每個檔案都會移進群組，兩邊都有的檔案則留在帳號的資料夾中，因此保留的是群組的版本。和群組內容相同的檔案會刪除，內容不同的檔案則會列在計畫中（`Note: projects: 1 file differs from the group's copy (…); the group's is kept, the account's stays in …`）。

接著帳號的這個資料夾會移到帳號資料夾內的 `.ccam-backup/<time>/`，原位置改為連結。如果群組的項目本身就是指向這個加入帳號自身項目的連結，帳號的內容會取代該連結放進群組。對話檔案以工作階段 ID 命名，所以多個帳號的對話記錄可以合併而不會衝突。`plugins/` 的登錄檔儲存的是經過帳號資料夾的絕對路徑；ccam 會把它們改為指向群組的資料夾，群組已經有登錄檔時，則把帳號的項目合併進去。

離開則是反過來處理連結：

<!-- motion:share-off -->

ccam 會先把群組目前的內容複製到帳號資料夾中的 `.ccam-backup/incomplete-<name>`，等複製完成後才取代連結。如果複製中途停止，連結會維持原狀，`ccam doctor --fix` 會再複製一次（這種收尾的計畫會顯示 `restore <entry>: … (copied back from the group before a stop)`）。群組會為其他帳號保留它的內容。

- 只有當連結仍和建立計畫時一樣指向 groups 資料夾內時，ccam 才會移除它。之後有所變動的路徑，例如原本是連結的地方變成了實際檔案，會維持原狀，變更也會停止。
- 加上 `--fresh` 時會略過複製。
- 帳號把某個項目移到資料夾仍是空的群組時，會帶著一份它原本看到的內容過去，所以它的檔案都會保留。這份副本在完成之前，會暫存在 `<group>/.ccam-incomplete-<name>`。
- 停止共用 MCP 的帳號會保留群組的伺服器：這些伺服器會寫入帳號自己的 `.claude.json`（並保留備份），但帳號已經有同名伺服器時，則維持帳號原本的伺服器。加上 `--fresh` 時，計畫則改為列出將不再載入的伺服器。再次加入時，沒有人改動過的副本會移除。
- 離開 `extensions` 時，群組外掛清單中經過離開帳號資料夾的路徑，也會改為指向群組資料夾；對其他帳號來說，改寫後的路徑指向的仍是同樣的外掛。

兩邊都有、但內容不同的單一檔案就是衝突：

<!-- motion:share-conflict -->

`settings.json` 這類單一檔案由你選擇；資料夾內則保留群組的副本，並在計畫中列出內容不同的檔案。可用的選擇依檔案而定，第一個是預設值：

| 檔案 | 選擇 |
| --- | --- |
| `history.jsonl` | `merge by line`、`keep group`、`use mine` |
| 其他 `.json` 檔案 | `keep group`、`use mine`、`merge JSON` |
| 其他所有檔案 | `keep group`、`use mine` |

`merge JSON` 會遞迴合併物件、合併陣列並去除重複，兩邊對同一個鍵設定了不同的值時，保留群組的值，所以其他帳號看不到任何變化。除了 `keep group` 以外，每個選擇都會先把群組的副本存到帳號的 `.ccam-backup/<time>/group/`。你自己的檔案一律會放進備份。

每次啟動時，ccam 只用 `lstat` 和 `readlink`，把清單上的每個路徑和帳號的群組比對。缺少的連結會當場建立。該是連結的地方是實際檔案、連結指向錯誤的位置，或殘留過時的連結，都會中止啟動，並提示你執行 `ccam doctor --fix`。

### 重新命名、移除和舊格式

- `ccam group rename` 只變更設定。資料夾維持原名，群組會把它記錄為 `dir`，所以什麼都不會移動，也不會遺失任何東西。
- 除非加上 `--leave`，否則 `ccam group remove` 會拒絕移除仍有帳號的群組。加上之後，每個帳號都會保留一份副本，資料夾則移到 `~/.local/share/ccam/trash/`，除非還有其他群組在使用它。
- 在有群組之前，`config.toml` 會為每個帳號儲存一個 `[profile.share]` 表格。ccam 會把這種格式當作群組讀取，不移動任何東西。第一次儲存時，它會寫入新格式，並把舊檔案保留為 `config.toml.bak`。由相同帳號共用的項目會成為一個以資料夾命名的群組；其餘的則取得 `default-history` 之類的名稱，並繼續使用同一個資料夾。

### 在 Windows 上

Windows 只有在開發人員模式（設定 > 系統 > 開發人員專用）下，或以系統管理員身分，才能建立符號連結。沒有這項權限時，共用的資料夾會改用目錄連接點（directory junction），對 Claude Code 來說效果相同。共用的檔案（`settings.json`、`CLAUDE.md`、`history.jsonl`）只能是符號連結，所以如果群組變更需要這種連結，ccam 會在移動任何東西之前就拒絕。也因為如此，在 Windows 上第一次執行 `ccam add` 時，建立的 `default` 群組只會共用 `mcp` 和 `extensions`，ccam 也會說明這一點；此外，ccam 不接受用 `ccam add --group` 加入共用設定、記憶或對話記錄的群組。

## 發生問題時

```sh
ccam doctor
ccam doctor --fix
```

如果某個共用路徑變成了一般檔案（例如你手動還原了備份），ccam 會在啟動 Claude Code 之前停止，並提示你執行 `ccam doctor --fix`。修復會把這個路徑重新連結到群組：群組沒有副本時，這個檔案就成為群組的副本；否則群組保留自己的副本，你的檔案則放進備份，`--fix` 會告訴你備份的位置。中途停止的群組變更，也由 `ccam doctor --fix` 完成（[檢查和修復](/features/doctor)）。

## 安全性和特殊情況

- **正在執行的帳號。** 只要 Claude Code 正以變更涉及的某個帳號執行，不論是不是 ccam 啟動的（直接執行的 `claude`、IDE、背景工作階段），ccam 都會拒絕變更，因為工作階段會持續寫入這些檔案。儲存前會再檢查一次。離開和加入只影響指定的帳號；離開 `extensions` 時也會改寫群組外掛清單中的路徑，但對其他帳號而言，這些路徑的意義不變。`--dry-run` 仍然會印出計畫。
- **備份。** 每份計畫在帳號資料夾中都有自己的 `.ccam-backup/<time>/` 資料夾。ccam 絕不刪除它們。
- **你自己的連結。** 如果某個路徑已經是你自己建立的連結（例如指向 dotfiles 儲存庫），而群組是空的，ccam 會把連結的目標複製到群組，並把連結本身移到備份。ccam 不會更動連結的目標。
- **匯入的資料夾。** 用 `ccam import` 在原位置登錄的帳號（例如 `~/.claude`）會在原位置變更，所以直接執行的 `claude` 也會看到變更；計畫會註明這一點。它離開群組時一定會保留一份副本，即使加上 `--fresh` 也一樣；`ccam remove` 在移除這個帳號的登錄之前，也會以這種方式讓它離開群組。它在群組中時，共用的檔案位於群組資料夾中，所以刪除 `~/.local/share/ccam` 之前，請先移除這個帳號（或讓它離開群組）。
- **兩個帳號在同一個資料夾。** 共用對話記錄的帳號會寫入相同的檔案。某個資料夾中已有一個帳號在執行，又有第二個帳號在那裡啟動時，ccam 會警告並詢問你。
- **手動編輯。** 如果 `members` 列出了不是帳號的名稱，ccam 會忽略它，`ccam doctor` 則會回報。`local`、`on`、`off` 和 `none` 不能當作群組名稱。

## 相關內容

- [共用的 MCP 伺服器](/features/mcp)
- [複製現有的設定](/features/migrate)
- [儀表板](/features/dashboard)
- [ccam 的運作方式](/docs/how-it-works)
- [指令參考](/docs/commands)
