---
title: "共用的 MCP 伺服器"
description: "用 ccam mcp add、add-json、list、remove 和 import 為每個群組維護一份 MCP 伺服器清單，透過 --mcp-config 傳入，或同步到每個帳號。"
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

用 `ccam mcp` 為所有帳號一次新增 MCP 伺服器，用 `ccam mcp import` 讓其他帳號也能使用你在某個工作階段中新增的伺服器。Claude Code 把使用者 MCP 伺服器存放在 `.claude.json`，而帳號的登入資訊也在同一個檔案中，所以這個檔案無法在帳號之間共用。ccam 改為把共用的伺服器保存在群組檔案 `mcp.json` 中，並在啟動時交給群組中的每個帳號。

## 用法

`ccam mcp list` 不會變更任何東西，接受 `--dry-run`；`add`、`add-json`、`remove` 和 `import` 則會拒絕這個選項，也不變更任何東西。在任何一個子指令後面加上 `-h` 或 `--help`，就會顯示它的說明。

### 新增伺服器

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

`ccam mcp add <name> -- <command>` 會新增本機（stdio）伺服器：Claude Code 會執行 `--` 後面的指令和它的參數。`-e` 或 `--env KEY=VALUE` 為這個指令設定環境變數，可以重複指定。

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

`--url` 會新增 Claude Code 透過網路連線的遠端伺服器。`--transport` 設定連線方式：預設的 `http`，或 `sse`。`--header 'Name: value'` 會在每個請求中附上 HTTP 標頭（例如權杖），可以重複指定。`add` 需要 `--` 後面的指令或 `--url` 其中之一，否則會失敗並顯示 `a command to run (after --) or --url is required`。`--header` 只適用於 `--url` 伺服器，`--env` 只適用於指令伺服器。

變更會從每個帳號下次啟動時生效；執行中的工作階段會繼續使用啟動時的伺服器：

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

新增群組中已有的名稱時，會取代原本的定義，並印出 `updated` 而不是 `added`。帳號必須屬於該群組，而且該群組共用 MCP（`ccam group set <group> --add mcp`），伺服器才會送到這個帳號；群組沒有共用 MCP 時，`add` 會告訴你。

### 從 JSON 新增伺服器

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

`ccam mcp add-json` 接受和 `claude mcp add-json` 相同的 JSON。定義必須是含有 `command` 或 `url` 的物件。

### 選擇群組

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g` 或 `--group` 會把伺服器放進另一個群組。沒有指定時，如果只有一個群組在為帳號共用 MCP，`add`、`add-json` 和 `remove` 就使用那個群組，否則使用 `default`。`import` 一律使用帳號用來共用 MCP 的群組，`list` 則顯示所有群組，所以 `-g` 不會影響這兩個子指令。

### 列出和移除伺服器

```sh
ccam mcp list
ccam mcp remove ctx
```

`ccam mcp list` 會顯示每個群組的伺服器：

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

在群組下方，它會列出每個不會送到其他帳號的伺服器：

- `only in account work: pg`：帳號為自己新增的伺服器；
- `only in account side, for /home/me/code/app only: notes`：為某個資料夾新增的伺服器（一般的 `claude mcp add`，見下文）；
- `account work has its own …, used in its sessions in place of the group's`：帳號自己的伺服器和群組伺服器同名時；
- 這個資料夾的 `.mcp.json`，以及還在等哪些帳號核准（`waiting for approval in`）；
- `in no account, only in ~/.claude.json (plain claude's)` 的伺服器，並附上可以複製它們的 [`ccam migrate --mcp`](/features/migrate) 指令。

`ccam mcp remove ctx` 會把這個伺服器從群組移除，也會從 Remote Control 啟動時在各帳號 `.claude.json` 中建立的副本裡移除。

### 共用帳號自己的伺服器

```sh
ccam mcp import work
ccam mcp import work gh --force
```

`ccam mcp import work` 會把只有 `work` 有的伺服器（包括只為某個資料夾設定的伺服器）移到它用來共用 MCP 的群組，先做好備份，再從它的 `.claude.json` 中移除。如果群組已經有同名但定義不同的伺服器，就略過這個伺服器。`--force` 則會在儲存舊的 `mcp.json` 之後，改為取代群組的定義；`--keep-local` 會把項目留在帳號的 `.claude.json` 中（[詳細做法](#leaving-and-joining)）。

## 運作方式

涉及的檔案：

- `~/.local/share/ccam/groups/<group>/mcp.json`：共用的伺服器，格式為 `{"mcpServers": {…}}`，也就是 `--mcp-config` 讀取的格式。寫入時會先寫暫存檔再重新命名，權限為 `0600`，因為伺服器項目常常帶有 API 金鑰；而且只在持有鎖 `<group>/.mcp.json.lock` 時寫入，所以同時執行兩個 `ccam mcp add`，兩者的伺服器都會保留。
- `~/.local/share/ccam/profiles/<name>/.claude.json`：Claude Code 自己的檔案，存放帳號的伺服器。ccam 只掃描並讀取其中的 `mcpServers` 這個鍵，在啟動流程中絕不解析整個檔案。
- `~/.local/state/ccam/mcp/<name>/`：`seen` 檔案、`sync-stamp`（附有 ccam 寫入的每份副本的雜湊值，用來分辨沒人改過的副本和你編輯過的副本）、`sync-checked`（sync 策略上次看到的內容）、`kept`（帳號退出 MCP 共用時保留的伺服器），以及 `.claude.json` 的備份。

共有兩種策略，由 `~/.config/ccam/config.toml` 中的 `mcp_strategy` 設定。預設是 flag 策略：

<!-- motion:mcp-flag -->

1. ccam 找出帳號的 MCP 群組，用一次 `stat` 確認群組的 `mcp.json` 存在，但不解析它。
2. ccam 把 `--mcp-config=<path>` 放在 `claude` 的正後方、你自己的參數之前，所以你自己的 `--mcp-config` 或 `--strict-mcp-config` 仍會疊加套用。
3. ccam 檢查帳號的 `.claude.json` 自上次啟動後是否有變更，有變更時才解析其中的伺服器。
4. ccam 以 Claude Code 取代自己（`exec`）。

這個參數緊接在 `claude` 之後、你的參數之前：

<!-- motion:launch-mcp -->

路徑以單一參數 `--mcp-config=<path>` 傳入，而不是拆成兩個參數。Claude Code 的 `--mcp-config` 可以接受多個值，所以 `claude --mcp-config a.json "prompt"` 會把提示詞當成第二個設定檔讀取，並以 `MCP config file not found` 失敗。單一參數的寫法可以避免這個問題，後面接提示詞或子指令都沒問題。ccam 會和 Claude Code 一樣從參數中讀出子指令（連同值一起略過選項），並在 Claude Code 會拒絕這個旗標的地方省略它：`remote-control` 或 `rc`（見下文）、放在最前面的背景工作階段指令（`attach`、`logs`、`stop`、`kill`、`respawn`、`rm`），以及 `ccam work mcp list`、`get` 和 `remove`。對最後這三個，ccam 會改為在標準錯誤中列出群組的伺服器：

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

其他所有子指令和工作階段都會帶上這個旗標。Claude Code 會在帳號自己的伺服器之外，再載入 `--mcp-config` 的伺服器；名稱衝突時，`.claude.json` 中的項目優先。flag 策略只在以下情況寫入 `.claude.json`：Remote Control、帳號退出或重新加入 MCP 共用時（[見下文](#leaving-and-joining)），以及 `ccam mcp import`。

`claude remote-control`（`rc`）不接受 `--mcp-config`，它的工作階段只從 `.claude.json` 讀取伺服器。執行 `ccam work rc` 時，ccam 不加上這個旗標，並在終端機上詢問是否要像 `sync` 策略那樣，先備份再把群組的伺服器複製到 `.claude.json`。在副本建立之前會一直詢問，之後只有在群組的 `mcp.json` 變更，或某個複製過去的伺服器不見了，才會再次詢問（[Remote Control](/guides/remote-control#what-ccam-does)）。由於名稱衝突時這種副本會優先於 `--mcp-config`，`ccam mcp add`、`add-json`、`remove` 和 `import` 會一併更新群組中其他帳號持有的副本：

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

只有副本真的有變更時，才會出現 `✓ Updated` 這一行。較舊版本的 ccam 建立的副本也會以同樣的方式更新，`ccam migrate` 之後的副本也一樣。

在工作階段中用 `claude mcp add` 新增的伺服器，只會寫入該帳號的 `.claude.json`。一般的 `claude mcp add` 使用 local 範圍：伺服器只會在那一個資料夾中為那一個帳號載入（加上 `-s user` 則會讓它在該帳號的每個資料夾中都可用）。新增的當下 ccam 看不到，因為 Claude Code 已經取代了 ccam 行程，所以 ccam 會在下次啟動時檢查。`seen` 檔案記錄 `.claude.json` 的修改時間，以及已經回報過的伺服器名稱。時間不同時，ccam 會把名稱和群組比對，為每個新的伺服器印出一次提示，不會等待輸入；兩種策略都一樣：

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

如果帳號自己的伺服器和群組伺服器同名，提示也會列出它，因為在該帳號的工作階段中，帳號自己的伺服器優先。

設定 `mcp_strategy = "sync"` 時，這些伺服器會以一般使用者伺服器的形式出現在 `claude mcp list` 和 `/mcp` 中，ccam 會在啟動前把它們寫入每個帳號的 `.claude.json`：

<!-- motion:mcp-sync -->

1. ccam 把群組 `mcp.json` 的修改時間和 `sync-stamp` 比對，並把帳號的 `.claude.json` 和上次看到的內容比對。兩者都沒有變更時，就不做其他事。否則還會確認每個群組伺服器都仍在 `.claude.json` 中，並把不見的副本放回去（`put back group default's MCP servers that were gone from account work's .claude.json: ctx`）。
2. 取得 Claude Code 自己的鎖，也就是檔案旁邊以 `mkdir` 建立的資料夾 `.claude.json.lock`。最多等待 2 秒，並和 Claude Code 的鎖函式庫一樣，把超過 10 秒的鎖視為已失效。
3. 把目前的 `.claude.json` 儲存到狀態資料夾的 `backups/`，保留最新的 5 份。
4. 在 `mcpServers` 中設定每個群組伺服器，移除先前寫入、但群組已經沒有的伺服器，而且只在有變更時，才以檔案原本的權限原子寫入。它只會變更或移除自己寫入、之後也沒人改過的副本。如果帳號自己有和群組伺服器同名的伺服器，ccam 會保留帳號的伺服器，並告知一次：`account work has its own MCP servers fs, so group default's servers with those names are not copied there`。
5. 記錄新的時間戳記和每份副本的雜湊值，然後啟動 Claude Code，不帶 `--mcp-config`。

帳號有工作階段正在執行時（不論 Claude Code 是怎麼啟動的），會略過同步並顯示 `ccam: account work is already running, skipping MCP sync`，因為 Claude Code 執行期間會改寫 `.claude.json`。同步失敗時會印出 `ccam: MCP sync failed (launching anyway): …`，並照常啟動。

### 退出與加入

停止共用 MCP 的帳號（`ccam group leave`、`ccam group set --remove mcp`、`ccam group remove --leave`）會保留群組的伺服器：計畫會先備份，再把它們複製到該帳號的 `.claude.json`，帳號自己的同名伺服器則維持不變。加上 `--fresh` 時一個也不保留，計畫會列出將不再載入的伺服器。帳號再次加入擁有這些伺服器的群組時，沒人改過的保留副本會移除，讓群組之後的修改能送到它。

`ccam mcp import` 會把帳號自己的伺服器移到它的群組：

<!-- motion:mcp-import -->

ccam 讀取帳號的伺服器，包括它自己的，以及只為某個資料夾設定的，並逐一和群組中同名的伺服器比對，比對時忽略鍵的順序和空白。資料夾伺服器會變成適用於每個資料夾的群組伺服器（`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`）；同一個名稱有兩種不同的資料夾定義時，ccam 會拒絕。外掛的伺服器不列入，因為外掛自己會帶來。群組沒有的伺服器，或群組中定義相同的伺服器，會複製過去。定義不同的則會略過，因為其他所有帳號用的都是群組的定義：

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

加上 `--force` 時，ccam 會取代群組的伺服器，並先把原本的 `mcp.json` 儲存到群組資料夾內的 `.ccam-backup/<time>/mcp.json`。接著 ccam 會在同一個鎖之下、先在狀態資料夾中備份，再以一次寫入從帳號的 `.claude.json` 移除已複製的項目，包括它自己的和資料夾的項目。ccam 從讀取群組的 `mcp.json` 起就一直鎖住它，直到這些項目移除為止，所以這段期間沒有人能從群組移除該伺服器。之所以需要這一步，是因為名稱衝突時，帳號的項目會優先於群組的項目。加上 `--keep-local` 時，這些項目會留在帳號的 `.claude.json` 中。

## 安全性和特殊情況

- **登入。** 使用 OAuth 登入的伺服器會把權杖存放在每個帳號的 `.credentials.json`（`mcpOAuth`），而不是伺服器清單中，所以共用伺服器並不會共用它的登入。請在每個帳號中用 `/mcp` 登入一次。ccam 絕不複製登入，[`ccam migrate`](/features/migrate) 也不會：複製的更新權杖會讓其他所有持有者登出。[`ccam ext`](/features/ext) 和 `ccam doctor` 會列出某個帳號尚未登入、但另一個帳號已登入的伺服器，`ccam next --continue` 則會說明新帳號缺少哪些登入。群組絕不會收到任何登入檔案。
- **正在執行的帳號。** `import` 會複製到群組，但會保留正在執行的帳號自己的項目，並告訴你；請在工作階段結束後再執行一次。同步會略過正在執行的帳號。兩者也都偵測得到不經 ccam 啟動的 Claude Code 工作階段。
- **為 Remote Control 建立的副本。** 正在執行的帳號的副本不會更動：`Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` 設定 `mcp_strategy = "sync"` 時不需要更新任何東西，因為每次啟動都會同步。
- **損壞的檔案。** 如果 `.claude.json` 不是有效的 JSON，同步不會動它，並回報錯誤。如果 2 秒內無法取得鎖，ccam 會回報 `could not lock … (Claude Code is writing the file)`。
- **不共用 MCP 的帳號。** `import` 會拒絕，並告訴你先把該帳號加入共用 MCP 的群組（`ccam group join <group> side`）。
- **群組名稱。** `-g` 只接受群組名稱；名稱會成為 `groups/` 下的資料夾，所以 ccam 會拒絕 `../x` 這類名稱。

## 相關內容

- [在帳號之間共用](/features/share)
- [複製現有的設定](/features/migrate)
- [搭配 ccam 使用 Remote Control](/guides/remote-control)
- [指令參考](/docs/commands)
