---
title: "新增帳號"
description: "用 ccam add 新增 Claude Code 帳號、在遠端機器上登入、用 ccam import 登錄現有的資料夾，以及列出、重新命名或移除帳號。"
updated: 2026-12-26
order: 1
translation: machine
sourceHash: "710d1d1f0a06"
---

每個 ccam 帳號都是一個獨立的 Claude Code 設定資料夾，有自己的登入資訊。`ccam add` 會建立帳號並完成登入，`ccam import` 則會登錄你現有的資料夾，例如 `~/.claude`。本頁也說明如何列出、重新命名和移除帳號。

## 用法

凡是接受 `<name|number>` 的指令，都可以指定帳號名稱或編號（`ccam list` 的 `#` 欄）。`ccam list` 和 `ccam completion` 不會變更任何東西，所以接受 `--dry-run`。會變更帳號的指令（`add`、`login`、`logout`、`use`、`rename`、`remove` 和 `import`）則不接受，並顯示 `` --dry-run is not supported by `ccam add`; nothing was changed ``（訊息中的指令名稱依實際執行的指令而定）。

### 新增帳號

```sh
ccam add
```

在終端機中不加任何選項執行 `ccam add`，會開啟設定精靈，依序經過以下步驟：

1. 帳號名稱（如果你還沒指定）；
2. 帳號的登入方式：現在以 Claude 登入、使用 API 金鑰，或稍後再以 Claude 登入；
3. 要加入哪些群組，`default` 已預先勾選（還沒有任何群組時，則顯示 `default` 群組會共用哪些項目）；
4. `Create a shortcut command for work? [y/N]`；
5. 最後顯示摘要讓你確認。

按 `Esc` 可以回到上一步。確認摘要後，ccam 會建立帳號；如果選的是現在以 Claude 登入，還會啟動 `claude auth login`，在瀏覽器中開啟登入頁面。

```sh
ccam add work --shortcut ccwork
ccam add side --no-login --group default --group team
```

只要加上 `--group`、`--no-group`、`--shortcut` 或 `--no-login` 其中任何一個，或不在終端機中執行（例如從管線執行），就會略過設定精靈，這時必須指定名稱。各個選項的處理方式如下：

- `--shortcut <command>`：在建立任何東西之前，ccam 會先依[快捷指令的規則](/features/shortcuts)檢查指令名稱，並在最後一步於 `~/.local/bin` 建立這個指令。不加這個選項就不會建立快捷指令。
- `--group <group>`：帳號會加入這個群組，而不是 `default`。重複指定就能加入多個群組。`default` 不存在時，ccam 會建立它，但如果指定的是其他還不存在的群組，ccam 會拒絕，並提示你先用 `ccam group add` 建立。
- `--no-group`：帳號不加入任何群組，也不共用任何項目。
- `--no-login`：ccam 只建立帳號，不登入。之後再用 `ccam login <name>` 登入。
- `--api --key-from <source>`：帳號改用 API 金鑰，而不是 Claude 登入（[API 金鑰帳號](/features/api)）。

帳號名稱由 1 到 32 個 `a-z`、`0-9`、`-` 和 `_` 字元組成，開頭必須是字母或數字。名稱不能全是數字，因為 `ccam 2` 指的是編號 2 的帳號。名稱也不能和 ccam 的指令相同（`add`、`list`、`ls`、`run`、`use`、`next`、`usage`、`u`、`share`、`mcp`、`login`、`logout`、`rename`、`remove`、`rm`、`import`、`migrate`、`doctor`、`shims`、`shortcut`、`completion`、`help`、`version`、`statusline`、`update`、`uninstall`、`folder`、`pick`、`ext`、`group`、`groups`、`hook`、`agent`、`agents`、`attach`、`ccusage`），所以 `ccam <name>` 永遠不會有歧義。

你新增的第一個帳號會成為預設帳號。沒有 `--group` 時，新帳號會加入 `default` 群組。這個群組由第一個帳號建立，共用 MCP 伺服器、設定、`CLAUDE.md` 和擴充功能（請參閱[在帳號之間共用](/features/share)）。在 Windows 上，必須開啟開發人員模式才能連結檔案。沒有開啟時，第一個帳號建立的 `default` 只會共用 `mcp` 和 `extensions`，ccam 也會說明這一點（`Note: files can be linked on Windows only in Developer Mode (Settings > System > For developers), so group default shares only mcp, extensions. …`）；此外，ccam 不接受用 `--group` 加入共用設定、記憶或對話記錄的群組。

### 在遠端機器上登入

透過 SSH 連線時，`claude auth login` 在瀏覽器端的那一半可能會出問題。Claude Code 會在遠端機器的回呼伺服器（`http://localhost:<port>/callback`）上等待登入，但完成登入的瀏覽器是在你的電腦上執行；這個位址在你的電腦上連不到任何地方，瀏覽器會顯示 `ERR_CONNECTION_REFUSED` 之類的錯誤。不過這個位址仍帶著一次性代碼，所以 ccam 可以替你轉交：

<!-- motion:accounts-relay -->

ccam 不會把終端機直接交給 Claude Code。它把 Claude Code 的標準輸入接到一條管線，再把你輸入的每一行複製進去，所以在 Claude Code 的 `Paste code here` 提示貼上的代碼照樣送得到。如果某一行是回呼位址，ccam 只在以下條件全部成立時才接受：主機是 `localhost`、`127.0.0.1` 或 `[::1]`，有指定連接埠，路徑是 `/callback`，而且同時帶有 `code` 和 `state`；`http://` 可以省略。接著 ccam 會像瀏覽器原本該做的那樣，在伺服器上請求這個位址，逾時為 10 秒，而且不跟隨重新導向。請求會送進 `claude auth login` 正在等待的回呼伺服器（圖中的虛線）。Claude Code 收到代碼後會儲存登入資訊，在 Linux 上存放在帳號資料夾中的 `.credentials.json`。不論貼上什麼內容，都不會讓 ccam 連線到其他主機。

開始登入前，ccam 會印出：

```text
On a remote machine? If your browser ends up on an http://localhost:…/callback page that does not load, paste that address here.
```

成功時會印出 `→ Passed the sign-in to Claude Code on this machine.`

登入在終端機上等待輸入時，ccam 會關閉終端機的回顯和行模式，你每輸入一個字元就顯示一個 `*`，所以貼上的代碼或回呼位址不會出現在畫面上。行編輯由 ccam 自己處理：`Enter` 送出這一行，`Backspace` 刪除一個字元，在空行上按 `Ctrl+D` 結束輸入。登入結束時，終端機設定會還原；收到 `Ctrl+C`、`SIGTERM` 或 `SIGHUP` 時也會還原，而且這些按鍵和訊號照樣會結束 ccam。標準輸入和標準錯誤不是終端機時，ccam 會直接照原樣複製收到的每一行。

### 登錄現有的資料夾

```sh
ccam import
ccam import ~/.claude-ops --name ops
```

`ccam import` 會在原位置登錄資料夾（記錄為 `config.toml` 中的 `dir`），而不是建立新的資料夾。它絕不移動或複製資料夾：複製出來的更新權杖會讓這些副本互相把對方登出。

不指定資料夾時，它會尋找尚未登錄的 `~/.claude` 和 `~/.claude-*` 資料夾，逐一詢問你；加上 `-y` 或 `--yes` 則不詢問，直接匯入找到的每個資料夾。帳號名稱取自資料夾名稱（`~/.claude` 為 `main`，`~/.claude-work` 為 `work`，`~/.claude-2` 為 `acct2`）。如果 ccam 推導不出名稱，或名稱已被使用，就會列出該資料夾和要執行的 `--name` 指令。找到但匯入失敗的資料夾會顯示為 `Skipped <path>: <reason>`，其他資料夾照樣匯入。

`ccam import ~/.claude-ops --name ops` 會把這個資料夾登錄為 `ops`；不加 `--name` 時，名稱同樣取自資料夾。`--name` 必須搭配資料夾使用，所以 ccam 會拒絕 `ccam import --name ops`，並顯示 `--name needs a folder: ccam import <folder> --name ops`。

ccam 會先問完所有問題，再重新載入 `config.toml` 並登錄這些資料夾，所以其他 ccam 指令在這段期間儲存的變更都會保留。`✓` 開頭的那幾行會在儲存之後才出現。

沒有設定 `CLAUDE_CONFIG_DIR` 時，Claude Code 會把 `.claude.json` 放在家目錄中、`~/.claude` 的旁邊。因此匯入 `~/.claude` 時，如果它沒有自己的 `.claude.json`，ccam 會建立連結 `~/.claude/.claude.json`，指向 `~/.claude.json`。這樣直接執行 `claude` 和執行 `ccam main` 看到的就是同一個帳號。

如果 `~/.claude` 除了外面的 `~/.claude.json`，裡面還有自己的 `.claude.json`，ccam 會兩個都保留，並告訴你這件事。這時 `ccam main` 會使用內層的檔案，直接執行 `claude` 則使用外層的檔案，兩邊的登入資訊和 MCP 伺服器各自分開。若只想留一份，請把內層的檔案換成連結（[doctor](/features/doctor) 也會回報這個狀況）。

如果這個資料夾的登入資訊和某個已登錄的帳號相同（也就是複製來的資料夾），ccam 會提醒你：哪一邊先更新登入，就會把另一邊登出，所以使用前請先執行 `ccam login <name>`。

匯入的帳號在你把它加入群組（`ccam group join <group> <name>`）之前不屬於任何群組，也不會建立快捷指令。

### 列出帳號和選擇預設帳號

```sh
ccam list
ccam list --json
ccam use 2
```

`ccam list`（或 `ccam ls`）會顯示編號、名稱、快捷指令、電子郵件、群組和上次使用時間，預設帳號前面標有 `*`。顯示的是資料夾目前登入的電子郵件（取自它的 `.claude.json`）；如果和 ccam 記錄的不同，後面會以 `(was …)` 附上記錄中的電子郵件：

```console
$ ccam list
   #  Name      Shortcut  Email             Groups        Last used
*  1  work      ccwork    user@example.com  default team  -
   2  personal  -         me@side.dev       default       -
```

```console
$ ccam list
   #  Name      Shortcut  Email                                     Groups   Last used
*  1  work      ccwork    other@company.com (was work@example.com)  default  2m ago
```

帳號分屬不只一個組織時，`ccam list` 會多出 `Organization` 欄（個人方案顯示為 `personal`）。

`ccam list --json` 會以 JSON 輸出帳號，方便腳本使用。每個帳號是一個物件，包含 `slot`、`shortcut`、`name`、`email`（和表格一樣是目前登入的電子郵件）、`default`、`dir`、`last_used`（帳號從未啟動時省略）、`groups`、`share`、`plan` 和 `org`。`share` 會把每個項目（`mcp`、`settings`、`memory`、`extensions`、`history`）對應到提供該項目的群組，或對應到 `"local"`。

`ccam use 2` 會把編號 2 的帳號設為預設帳號，也就是你沒有指定帳號名稱、目前的[資料夾](/features/folder)也沒有設定帳號時，會啟動的那個帳號。它只會變更 `config.toml` 中的 `default`，而且沒有任何選項。

### 重新登入和登出

```sh
ccam login work
ccam login --expired
```

`ccam login work` 會用和 `ccam add` 相同的方式，讓現有的帳號 `work` 重新登入（[運作方式](#how-it-works)的第 5 和第 6 步）。Claude Code 只把電子郵件當作登入頁面的提示，所以你最後登入的可能是和之前不同的 Claude 帳號；ccam 會拿新的登入資訊和 `[profile.login]` 比對，不同時就會告訴你（`ccam: this login is other@company.com, but work was dev@company.com before.`）。它會保留新的登入，並說明如何復原：``To undo it, run `ccam login work` again and sign in as dev@company.com.``

改登入另一個 Claude 帳號時，這個帳號的[上限記錄](/features/usage#the-limit-record)也會一併捨棄，因為那些限制屬於原本的 Claude 帳號。如果另一個 ccam 帳號登入的是同一個 Claude 帳號，ccam 會警告這兩個帳號共用用量限制。

`ccam login --expired` 會逐一登入每個從未登入、或登入已過期的帳號；登入過期是指更新權杖已經過期，或伺服器拒絕後 Claude Code 已清除該登入。開啟第一個瀏覽器之前，它會先確認 `config.toml` 可以儲存。`--expired` 是 `ccam login` 唯一的選項。

```sh
ccam logout side
```

`ccam logout side` 會在帳號中執行 `claude auth logout`，並清除儲存的電子郵件；登入記錄則會保留，下次登入時拿來比對。Claude Code 會撤銷登入，並刪除它為這個帳號儲存的資料，包括 MCP 伺服器的登入。因此在下列情況，ccam 會先警告並詢問你：

- 這份登入資訊含有 MCP 登入；
- 帳號正在執行（它的工作階段也會一起登出）；
- 另一個帳號的資料夾持有同一份登入資訊（複製來的資料夾），登出也會一併撤銷它。

例如：

```console
$ ccam logout side
Logging out also removes side's MCP server sign-ins (linear); sign in to them again with /mcp.
Log out side? [y/N]
```

加上 `-y` 或 `--yes` 會直接登出，不再詢問。如果只是想改用另一個 Claude 帳號登入，執行 `ccam login <name>` 就夠了，而且會保留 MCP 登入。

### 重新命名和移除帳號

```sh
ccam rename side personal
ccam remove personal
```

`ccam rename side personal` 會把帳號 `side` 改名為 `personal`。帳號的資料夾、ccam 以帳號名稱保存的狀態，以及工作階段的交接記錄都會換到新名稱下；原本是預設帳號的話，會繼續當預設帳號；快捷指令則保留原本的名稱，照常可用。這個指令沒有選項。

`ccam remove personal` 會先詢問你。接著，如果帳號資料夾是 ccam 建立的，就先把帳號登出，再把資料夾移到 `~/.local/share/ccam/trash/` 的垃圾桶，並刪除帳號的快捷指令。加上 `-y` 或 `--yes` 會直接移除，不再詢問。以 `ccam import` 登錄的帳號會保留它的資料夾和登入資訊（[安全性和特殊情況](#safety-and-edge-cases)）。

Claude Code 正以該帳號執行時，這兩個指令都會拒絕執行。[重新命名和移除](#rename-and-remove)說明了會移動哪些內容、依什麼順序，以及資料夾什麼時候會保留舊名稱。

### Shell 自動補齊

```sh
ccam completion zsh > "${fpath[1]}/_ccam"
```

`ccam completion zsh` 會印出 zsh 的自動補齊腳本，也能補齊帳號名稱；上面的範例把它存到 zsh `fpath` 的第一個資料夾。`bash`、`fish` 和 `powershell` 的用法相同，其他 shell 則會失敗並顯示 `only bash, zsh, fish and powershell are supported`。

## 運作方式

新增帳號時，ccam 會依序建立資料夾、加入群組、儲存設定、登入，最後建立快捷指令。執行 `ccam add work --shortcut ccwork` 時，ccam 會經過以下步驟：

<!-- motion:accounts-add -->

1. 在建立任何東西之前，ccam 會先檢查名稱和快捷指令。
2. ccam 以權限 `0700` 建立 `~/.local/share/ccam/profiles/work/`，並把目前最小的未使用編號分配給這個帳號，所以已移除帳號留下的編號會再拿來用。第一個帳號會成為預設帳號。
3. 帳號加入它的群組（除非 `--group` 或 `--no-group` 另有指定，否則就是 `default`；第一個帳號會建立 `default`），ccam 再把新建的空資料夾連結到這些群組，例如把 `settings.json` 連結到 `groups/default/settings.json`。如果這一步失敗，ccam 會移除新資料夾，因為殘留的資料夾會讓之後每次重試都因 `folder already exists` 而失敗。
4. 帳號會透過暫存檔、`fsync` 和 `rename` 寫入 `~/.config/ccam/config.toml`，所以就算當機，也不會留下只寫了一半的設定。
5. ccam 把 `CLAUDE_CONFIG_DIR` 設為帳號資料夾後啟動 `claude auth login`，並用 `--email` 帶入帳號上次使用的電子郵件，讓登入頁面預先填好。登入失敗時，帳號仍會保留，ccam 會印出錯誤，並請你稍後執行 `ccam login work`。
6. ccam 從 `profiles/work/.claude.json` 讀取 `oauthAccount`：電子郵件、帳號和組織的 ID、組織名稱，以及方案（`claude_max`、`claude_team` …）。這個檔案可能有好幾 MB，所以 ccam 只掃描這一個鍵，不解析整個檔案。ccam 會把這些資訊存到 `config.toml` 的 `[profile.login]` 中。
7. ccam 把 `~/.local/bin/ccwork` 連結到 ccam 執行檔（ccam 啟動時會在 `config.toml` 中查詢 `argv[0]`），並把這個連結記錄在 `~/.local/state/ccam/shortcuts.json`。如果無法建立連結，帳號仍會新增，ccam 會說明原因（`Could not create shortcuts: …`），摘要則顯示 `shortcut: ccwork (not created; see above)`。

登入可能要花上幾分鐘，這段期間另一個 ccam 行程可能會儲存設定。所以需要等待的指令會重新載入 `config.toml`，只套用自己的那一項變更（這裡是電子郵件），再儲存。`ccam remove` 也是因為這個原因，才會在詢問之後重新載入。

### 重新命名和移除

`ccam rename` 和 `ccam remove` 處理的不只是帳號資料夾，還有 ccam 在其他地方以帳號名稱保存的內容，包括：

- `~/.local/state/ccam/last-used/<name>`；
- `~/.local/state/ccam/mcp/<name>`；
- 用量快取 `~/.local/state/ccam/usage/<name>.json` 和 `<name>.statusline.json`；
- 上限記錄 `<name>.limit.json`；
- `~/.local/state/ccam/handoff/<name>/` 中的工作階段交接記錄。

`ccam remove work` 依以下順序處理：

<!-- motion:accounts-remove -->

1. 帳號正在執行時，`ccam remove` 會直接拒絕；否則它會詢問你，並在你回答後再檢查一次（這樣才能抓到在提示顯示期間啟動的工作階段）。
2. 在變更任何東西之前，先確認 `config.toml` 可以儲存。
3. 如果帳號共用擴充功能，ccam 會改寫群組的 `installed_plugins.json` 和 `known_marketplaces.json`，因為 Claude Code 儲存的是外掛的絕對路徑，而這些路徑可能經過這個帳號的資料夾。
4. 接著登出受管理的帳號（資料夾由 ccam 建立的帳號，而不是以 `ccam import` 登錄的帳號）：ccam 在它的資料夾中執行 `claude auth logout`，讓仍然有效的登入資訊不會留在垃圾桶裡（在 macOS 上，則是不會留在以資料夾命名的鑰匙圈項目中，否則之後同名的帳號會繼承它）。API 金鑰帳號會略過這一步；另一個帳號的資料夾持有同一份登入資訊時也會略過，因為登出會連那份一起撤銷。登出失敗時會回報，移除則照常進行。
5. ccam 把資料夾移到 `~/.local/share/ccam/trash/<name>-<time>/`，從 `config.toml` 中移除帳號，並刪除上述路徑，讓之後同名的帳號不會繼承它們，最後移除快捷指令的連結：`✓ side removed (folder moved to /home/you/.local/share/ccam/trash/side-20261023-212306; logged out first)`。

如果最後還是無法儲存 `config.toml`，資料夾會從垃圾桶搬回來。想復原已移除的帳號，請把資料夾從垃圾桶移回原處，再重新登入。

`ccam rename` 會重新命名資料夾，並把 `plugins/` 中的外掛路徑從舊資料夾改寫成新資料夾。上述路徑會改到新名稱下；如果帳號原本是預設帳號，也會維持預設。交接記錄同樣會更新，讓 `ccam next --continue` 仍然找得到。快捷指令的名稱不變。如果改寫外掛路徑失敗，或無法儲存 `config.toml`，資料夾會改回原本的名稱。

在 macOS 上，以及 Claude Code 把登入資訊存放在認證管理員的 Windows 上，資料夾本身會保留舊名稱，因為登入資訊和 MCP 登入是依資料夾路徑儲存的，資料夾一移動就會被登出。這時設定檔會在新名稱旁把資料夾記錄為 `folder`，ccam 則會顯示 `its folder stays …: the macOS Keychain keeps the login under the folder's path`。

## 安全性和特殊情況

- 帳號正在執行時，`ccam rename` 和 `ccam remove` 會拒絕執行，並顯示 ``work is running; quit its Claude Code sessions first (`ccam agents` lists them, `ccam work stop <id>` ends a background one)``，因為工作階段會持續寫入該資料夾。不論 Claude Code 是怎麼啟動的，這項檢查都涵蓋在內：透過 ccam、直接執行 `claude`、IDE、背景工作階段及其常駐程式。
- 另一個 ccam 行程正在更新或變更該登入時，`ccam rename`、`ccam remove` 和 `ccam logout` 會拒絕執行：``another ccam process is using the login of work right now (a refresh, rename, remove or logout); try again in a moment``。
- 另一個 ccam 行程正在變更群組時，`ccam rename` 和 `ccam remove` 會拒絕並顯示 `another ccam process is changing the groups right now; try again when it is done`；上一次群組變更中途停止時，則顯示 ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``。
- 對匯入的帳號執行 `ccam remove` 時，資料夾和登入資訊都會保留，讓你繼續直接執行 `claude`。如果帳號屬於某些群組，會先像 `ccam group leave` 一樣離開群組：每個共用項目都會在資料夾中換成群組內容的副本，群組的 MCP 伺服器則寫入它的 `.claude.json`。然後才取消登錄：`✓ main unregistered (folder ... left in place; it left its groups with a copy of what they share)`。ccam 為它的 `.claude.json` 建立的備份會移到 `<folder>/.ccam-backup/mcp-<time>`；如果無法移動，備份會留在 `~/.local/state/ccam/mcp/<name>/backups`，訊息中也會說明。ccam 不會把你的 `~/.claude` 移到垃圾桶。
- 兩個帳號不能使用同一個資料夾：`config.toml` 裡同一個資料夾出現兩次時，會載入失敗。
- 如果 `profiles/` 中已經有同名的資料夾，`ccam add` 會拒絕這個名稱，並提示你使用 `ccam import`。在 macOS 上，如果鑰匙圈裡還留著舊版 ccam 為新資料夾路徑存下的登入或 MCP 登入，它也會停止，並列出可以移除它們的 `security delete-generic-password` 指令。如果無法儲存 `config.toml`，ccam 也會把新資料夾移除。
- `ccam import` 不接受已登錄的資料夾、不是資料夾的路徑，以及已被使用的名稱。如果資料夾是 `~/.claude` 的副本（同一份登入資訊），即使 `~/.claude` 本身沒有登錄，ccam 也會發出警告。
- 帳號正在執行時，`ccam logout` 會先詢問；`ccam login` 則不檢查。
- 如果轉交無法送達 Claude Code（例如登入已經結束），ccam 會印出 `ccam: could not pass the sign-in to Claude Code:` 和原因。HTTP 錯誤通常表示代碼已經過期；請重新開始登入。

## 相關內容

- [初次設定](/docs/quick-start)
- [切換帳號](/features/launch)
- [快捷指令](/features/shortcuts)
- [在帳號之間共用](/features/share)
- [API 金鑰帳號](/features/api)
