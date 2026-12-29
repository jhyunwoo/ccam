---
title: "指令參考"
metaTitle: "ccam 指令參考"
description: "ccam 所有指令和選項的說明，從 ccam add、ccam <name> 到 ccam usage、ccam next 和 ccam doctor。"
updated: 2026-12-30
order: 5
translation: machine
sourceHash: "ca733840b25d"
---

在指令前加上 `--dry-run`，可以看到它會做什麼，但不會真的執行，例如 `ccam --dry-run work`。啟動 Claude Code 時（`ccam <name>`、`ccam run`、`ccam next`、`ccam agent`、`ccam attach`、`ccam ccusage`）可以用，`group`、`migrate`、`folder`、`shortcut`、`pick`、`config`、`update`、`uninstall` 和 `doctor --fix` 也可以。只讀取資料的指令（例如 `list`、`usage`、`share` 和 `ext`）也接受這個選項，只是它們本來就不會變更任何東西。其餘指令遇到它會拒絕執行，`group rename` 也是。

<!-- commands -->

## 新增和移除帳號

- `ccam add` 會開啟設定精靈，依序設定名稱、登入方式、群組和快捷指令。
- `ccam add work --group default --group team` 不經設定精靈新增 `work`，並把它加入這兩個群組。
- `ccam add side --shortcut ccside` 還會建立指令 `ccside`，用來啟動 `side`。
- `ccam add ci --no-login` 建立 `ci` 但先不登入；之後再用 `ccam login ci` 登入。
- `ccam add gw --api --base-url https://llm.example.com --auth bearer --key-from env:GW_KEY` 會新增一個用 API 金鑰、而不是 Claude 登入的帳號。ccam 每次啟動時才讀取金鑰，絕不儲存（[API 金鑰帳號](/features/api)）。
- `ccam add ci --token-from env:CLAUDE_TOKEN_CI` 會新增一個以 `claude setup-token` 產生的權杖登入的帳號，同樣在每次啟動時才讀取權杖（[Setup-token 帳號](/features/api#setup-token-accounts)）。
- `ccam login --expired` 會逐一登入每個登入資訊已經失效的帳號，包括 Claude Code 已清除登入資訊的帳號。
- `ccam logout side` 會將 `side` 登出；如果 MCP 的登入會跟著一起清除，會先詢問。
- `ccam rename work job` 把 `work` 改名為 `job`。在 macOS 上資料夾名稱不變，因為鑰匙圈是以資料夾路徑保存登入資訊。
- `ccam remove side` 會先詢問。如果是受管理的帳號（資料夾由 ccam 建立，而不是用 `ccam import` 登錄的帳號），ccam 會先將它登出，再把資料夾移到 `~/.local/share/ccam/trash`；另一個帳號持有同一份登入資訊時則不登出。移除匯入的帳號時，ccam 會把它移出所屬群組，並在它的資料夾留下每個共用項目的副本。
- `ccam import ~/.claude-old --name old` 會把你現有的資料夾以 `old` 的名稱在原位置登錄；ccam 絕不移動或複製登入資訊。

不指定資料夾的 `ccam import` 會尋找 `~/.claude` 和 `~/.claude-*`，並逐一詢問；失敗的資料夾會以 `Skipped <path>: <reason>` 回報，其他資料夾照樣登錄。如果某個資料夾的名稱已經有帳號在用，請用 `ccam import <folder> --name <name>` 單獨匯入那個資料夾。

Claude Code 正以某個帳號執行時（不論是怎麼啟動的，背景工作階段也算），`ccam rename`、`ccam remove` 和 `ccam group` 系列指令都會拒絕變更該帳號，請先結束工作階段。群組變更還沒完成時，它們也會拒絕：``the last group change stopped halfway; finish it with `ccam doctor --fix` first``。

`ccam list --json` 會輸出每個帳號的編號、快捷指令、電子郵件和資料夾。其中的 `groups` 陣列列出帳號所屬的群組，`share` 物件則把每個項目（`mcp`、`settings`、`memory`、`extensions`、`history`）對應到它的來源群組，或是 `local`。

## 啟動 Claude Code

`ccam <name|number> [arguments]` 會以該帳號啟動 Claude Code。ccam 不會解讀名稱後面的參數，而是照原本的順序傳給 `claude`；標準輸入、結束代碼和訊號的行為都和直接執行 `claude` 完全相同。名稱後面的 `--` 可加可不加。

有參數但沒有帳號名稱的 `ccam`（例如 `ccam -p "summarise"`）會使用為目前資料夾指定的帳號，沒有指定的話就用預設帳號：

- `ccam folder work ~/code/company` 讓 `~/code/company` 及其下的所有資料夾都使用 `work`。
- `ccam folder` 列出這些資料夾，以及目前資料夾使用的帳號。
- `ccam folder --remove ~/code/company` 移除那個資料夾的設定。
- `ccam use work` 把 `work` 設為預設帳號。

寫在帳號名稱前面的 `--fallback`（例如 `ccam --fallback work -p "fix the tests"`）用於 `-p`/`--print` 執行。帳號達到用量限制時，ccam 會改以已登入且剩餘額度最多的帳號，再執行一次同樣的指令，並只印出完成的那一次的輸出。請參閱[依資料夾使用帳號](/features/folder)和[達到限制時重新執行](/features/next#run-again-at-the-limit)。

在帳號名稱前面加上 `--no-auto-switch`，例如 `ccam --no-auto-switch work`，即使 `auto_switch = true` 會移動其他工作階段，這個工作階段達到用量限制時仍會留在原本的帳號。請參閱[讓某個工作階段留在同一個帳號](/features/auto-switch#keep-one-session-on-its-account)。

`ccwork` 這類快捷指令也用同樣的方式啟動對應的帳號：`ccwork --resume` 的效果就和 `ccam work --resume` 相同。請參閱下方的[快捷指令](/docs/commands#shortcuts)。

## 快捷指令

- `ccam shortcut work ccwork` 為 `work` 建立快捷指令 `ccwork`；已經有快捷指令的話，則改成這個名稱。
- `ccam shortcut work` 顯示它的快捷指令。
- `ccam shortcut work --remove` 刪除快捷指令。

快捷指令是你自己命名、以某個帳號啟動 Claude Code 的指令。它和 `ccam work` 一樣，會把所有參數原封不動地交給 Claude Code，所以 `ccwork --resume` 和 `ccwork -p "hi"` 都會照你預期的方式運作。它其實是 `~/.local/bin` 中指向 ccam 的連結。

快捷指令可有可無。`ccam add` 的設定精靈會問你要不要建立，`ccam add <name> --shortcut <command>` 則不詢問直接建立。`ccam list` 會顯示每個帳號的快捷指令，沒有的話顯示 `-`。

名稱只能使用 a-z、0-9、`.`、`-` 和 `_`。名稱不能是 ccam 的指令、其他帳號的快捷指令，或 `PATH` 上其他程式的名稱，也不能和 `~/.local/bin` 中不是 ccam 建立的檔案同名，例如你自己的 ccam 副本或連結。如果在 `config.toml` 中手動編輯的快捷指令違反這些規則、名為 `claude` 或 `ccam`，或同時指定給兩個帳號，`config.toml` 就會載入失敗，並指出是哪個帳號。

`ccam rename` 會保留快捷指令的名稱，`ccam remove` 則會連同帳號一起刪除快捷指令。`ccam shims install` 會重新建立所有帳號的連結，例如在你搬移 ccam 之後；某個快捷指令的位置被其他檔案占住時，不影響其他快捷指令。

## 用量和切換

- `ccam usage`（或 `ccam u`）顯示所有帳號的 5 小時用量和每週用量。`--watch` 每 60 秒重新繪製一次，`--json` 輸出給腳本用的格式，`--source claude` 則改由 Claude Code 查詢，ccam 不會送出任何權杖。`--usable-first` 會把還有額度的帳號排在前面。
- `ccam usage import` 會接收另一台電腦量測到的用量（[來自另一台電腦的用量](/features/usage#usage-from-another-computer)）。
- `ccam tokens` 會計算過去 24 小時內每個帳號和每個提示詞送出與收到的 token 數，以及依 API 價格計算的費用（[`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens)）。
- `ccam next --continue` 以下一個帳號接續這個資料夾最近的一段對話；加上 `--brief` 時，則以上一段對話的摘要開始一段新對話。
- `ccam next --auto` 啟動剩餘額度最多的帳號。`--max-usage 80` 會優先選用量低於 80% 的帳號；沒有任何帳號還有額度時，`--wait` 會等待限制重設。
- `ccam next -c --auto --dsp` 同時接續對話和自動選擇帳號，並以 `--dangerously-skip-permissions` 啟動 Claude Code。
- `ccam pick` 為腳本印出剩餘額度最多的帳號，`ccam "$(ccam pick)" -p "…"` 則在那個帳號上啟動一個工作程序。
- `ccam agent "…"` 像子代理一樣，以另一個帳號執行任務；`ccam agent --resume <id> "…"` 則對那個代理追加指示。
- `ccam agents` 列出所有帳號的背景工作階段；`ccam attach 49ec0028` 依 ID 或名稱，以啟動它的帳號開啟其中一個。
- `ccam ccusage claude daily` 用 ccusage 彙整所有帳號在 Claude Code 中的 token 和費用；`ccam ccusage -a work blocks --active` 則顯示單一帳號目前的 5 小時區塊。

**Team 和 Enterprise 席位。** 自動選擇帳號（`ccam next`、`--fallback`、`ccam pick`、`ccam agent`、儀表板的 `n`，以及你開啟後的 [`auto_switch`](/features/auto-switch)）也會在同一個 Claude Team 或 Enterprise 組織的席位之間切換，這可能違反 Anthropic 的條款。依賴這項功能之前，請先閱讀[常見問題](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)，並向你所屬的組織和 Anthropic 確認。

- `next --auto`、`--fallback`、`ccam pick` 和 `ccam agent` 的選擇方式相同（[ccam 如何選擇帳號](/docs/account-selection)）：優先選用量低於 `auto_max_usage`（`config.toml`，預設 100）的帳號，再依 `auto_strategy`（`headroom`、`expiring`、`expiring-weekly` 或 `balance`；儀表板的 Settings 分頁可以設定它）選擇，並把 `--model` 的每週區間算進去。它們絕不選用量已達 100% 的帳號（Claude Code 回報已滿的區間，在重設前都算 100%），也不選用 API 金鑰登入的帳號，而且只在起始帳號所屬的組織內選擇（加上 `--cross-org` 或設定 `cross_org = true` 才會擴大範圍）。設定 `use_priority = true` 後，`priority` 數字最小且仍有額度的帳號會排在最前（[優先順序](/docs/account-selection#priority)）。
- `--wait` 的值要寫在 `=` 後面（`--wait=2h`）；用空格隔開的話，ccam 會拒絕並附上提示。沒有帳號可選時，它們會以代碼 75 結束；加上 `--wait` 的話，則等第一個帳號重設。
- 即使帳號之間沒有共用對話記錄，`ccam next --continue` 也能把對話帶過去：這時 Claude Code 會把對話複製到新帳號。加上 `--brief` 時，新帳號則會從 ccam 為上一段對話寫的摘要開始一段新對話，這份摘要不經模型產生（[`--brief`](/features/next#brief)）。
- 和 `ccam <name>` 不同，`ccam next` 會解讀自己的選項，所以 Claude Code 的選項要放在 `--` 後面；少了它，ccam 會以 `unknown flag` 停止。
- `ccam agent` 會在這個資料夾中用 `claude -p`，以呼叫端以外的另一個帳號執行任務，沿用呼叫它的工作階段的權限模式和推理強度，並印出 Claude 的最後一則回覆。那個帳號達到限制時，對話會換到另一個帳號繼續（[其他帳號上的子代理](/features/agent)）。在 herdr 或 Herdr 應用程式中，`--pane` 會改為在新窗格或終端機中以互動式 Claude Code 執行任務，也可以使用呼叫端的帳號（[在 herdr 中](/features/agent#in-herdr)）。
- 在 Claude Code 中，外掛的 `/ccam:switch [account]` 會把對話交接出去；`ccam hook` 則是外掛的 hook 會執行的指令。
- 在 `config.toml` 設定 `auto_switch = true`（Linux 和 macOS；預設關閉）時，處理用量限制的 hook 還會結束由 ccam 啟動的互動式工作階段，並在另一個還有額度的帳號接續，但只限同類的帳號：同一個組織的另一個席位，或另一個個人方案（[`auto_switch`](/features/auto-switch)）。

請參閱[達到限制時繼續工作](/features/next)、[為腳本選擇帳號](/features/pick)、[其他帳號上的子代理](/features/agent)和[所有帳號的背景工作階段](/features/agents)。

## 設定

- `ccam config` 列出所有設定和它們的值，`ccam config --help` 會說明每一項設定。
- `ccam config set auto_max_usage 80` 會在檢查值之後變更一項設定。
- `ccam config set work.auto false` 會讓 `work` 不參與自動選擇；`ccam work` 仍然可以啟動它。
- `ccam config set work.slot 1` 會變更 `work` 的編號。如果編號已被使用，兩個帳號的編號會對調。
- `ccam config unset auto_max_usage` 會把設定還原為預設值。

單一帳號的設定寫成 `<account>.<setting>`：`auto`、`max_usage`、`priority` 和 `slot`。`ccam config get <setting>` 會為腳本印出單一值，`ccam config path` 則印出 `config.toml` 的位置。自動選擇相關設定的作用，請參閱 [ccam 如何選擇帳號](/docs/account-selection#settings)。

## 選單列和 Claude Desktop

- `ccam menubar install` 會透過 [SwiftBar](https://github.com/swiftbar/SwiftBar)（`brew install swiftbar`），把所有帳號的用量放進 macOS 選單列。你也可以在選單中以某個帳號開啟 Claude Code、設定預設帳號，以及為帳號開啟或關閉自動選擇。`ccam menubar uninstall` 會移除它。
- `ccam desktop work` 會為 `work` 開啟一個 Claude Desktop 視窗，和你平常的視窗以及其他帳號的視窗並存。`ccam desktop` 會列出這些視窗，`ccam desktop work --delete` 則刪除其中一個的資料夾。

`ccam desktop` 是實驗性功能，適用於 macOS 和 Windows。每個視窗都是已安裝的應用程式，並以 `--user-data-dir` 指定專屬的資料夾啟動。Anthropic 沒有為 Claude Desktop 記載這個選項，所以之後的版本可能不再接受它。每個視窗都要各自登入一次：ccam 不會複製登入資訊，也不會檢查你登入的是哪個帳號。你平常使用的 Claude Desktop 和它的資料不會被讀取或變更。在 Windows 上，應用程式必須是依使用者安裝的；關閉的視窗會繼續執行，直到你選擇 **File**，再選擇 **Exit**。

## 共用

- `ccam group` 列出所有群組、各自共用的項目和成員帳號。
- `ccam group add team --items history --members work,side` 建立群組 `team`，讓 `work` 和 `side` 共用對話記錄。
- `ccam group set default --add history` 讓 `default` 中的每個帳號開始共用對話記錄。
- `ccam group join team personal` 把 `personal` 加入 `team`。
- `ccam group leave team side --fresh` 把 `side` 移出 `team`；加上 `--fresh` 時，它不會拿到群組項目的副本，而是從空白開始。
- `ccam share work` 顯示 `work` 共用哪些項目，以及透過哪個群組共用。

群組會在成員帳號之間共用項目；一個帳號可以屬於多個群組，但每個項目只會來自一個群組。請參閱[在帳號之間共用](/features/share)。

## 複製現有的設定

- `ccam migrate` 把 `~/.claude` 複製到 `default` 群組。
- `ccam --dry-run migrate` 只顯示計畫，不複製任何東西。
- `ccam migrate ~/.claude-work --group work --settings --mcp` 只把 `~/.claude-work` 的 `settings.json` 和 MCP 伺服器複製到群組 `work`。
- `ccam migrate --history --yes` 只複製對話記錄，而且不詢問。

`ccam migrate` 會把 Claude Code 資料夾中的 `settings.json`、`CLAUDE.md`、擴充功能和使用者 MCP 伺服器複製到群組，讓共用這些項目的每個帳號都能使用。ccam 只會讀取來源資料夾。

- `--settings`、`--memory`、`--extensions`、`--mcp` 和 `--history` 只複製你指定的項目。不加這些選項時，在終端機上會出現核取清單讓你選擇，對話記錄以外的項目都已勾選；不在終端機上時，則複製對話記錄以外的所有項目。
- 即使 `~/.claude` 是空的或不存在，只要 `~/.claude.json` 中有伺服器，`--mcp` 也能用。
- `-g` 或 `--group` 指定群組。
- `-y` 或 `--yes` 不詢問直接複製；檔案內容不同時，保留群組的副本。

MCP 的登入不會複製，因為複製的登入會讓其他持有者被登出；計畫會列出需要自行用 `/mcp` 登入的帳號。請參閱[複製現有的設定](/features/migrate)。

## MCP 伺服器

- `ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code` 為群組的每個帳號新增一個執行指令的伺服器。
- `ccam mcp add docs --url https://mcp.example.com/mcp --header "Authorization: Bearer $TOKEN"` 新增一個遠端伺服器，每次請求都會帶上這個標頭。
- `ccam mcp add-json db '{"type":"stdio","command":"db-mcp"}'` 以 `claude mcp add-json` 接受的 JSON 新增伺服器。
- `ccam mcp list` 列出每個群組的伺服器，以及只有單一帳號有的伺服器。
- `ccam mcp import work gh` 把只有 `work` 有的伺服器 `gh` 移到它的群組。
- `ccam mcp remove fs` 從群組中移除伺服器。

`ccam mcp import <account>` 會把只有那個帳號有的伺服器移到它的群組，包括只為單一資料夾設定的伺服器（一般的 `claude mcp add`），移過去之後，這些伺服器在每個資料夾都會載入。如果群組已經用同一個名稱定義了不同的伺服器，就會略過；加上 `--force` 可以取代群組的副本，ccam 會先備份。

## 維護

- `ccam doctor` 檢查 ccam 的設定，不做任何變更；`ccam doctor --fix` 修復可以安全修復的問題，並保留備份（[檢查和修復](/features/doctor)）。
- `ccam statusline install` 在 Claude Code 的狀態列顯示帳號名稱和用量。
- `ccam ext` 顯示每個帳號的技能、指令、MCP 伺服器和 hook，以及讓它們無法載入的問題。
- `ccam shims install` 重新建立快捷指令的連結。
- `ccam update` 安裝最新的 ccam 發行版本，`ccam update --check` 則只告訴你有沒有較新的版本。
- `ccam uninstall` 移除所有帳號、ccam 的資料夾和 ccam 本身。
- `ccam version`、`ccam -v` 和 `ccam --version` 印出版本。
- `ccam completion bash` 印出 bash 的自動補齊腳本；`zsh`、`fish` 和 `powershell` 用法相同。

`ccam update` 在取代 ccam 之前，會先檢查發行版本的 SHA-256 總和檢查碼；`--version v0.2.0` 可以安裝特定的發行版本。用 `.deb` 套件安裝的 ccam 則改用 apt 更新。請參閱[更新](/docs/install#update)。

`ccam uninstall` 會先列出要移除的內容並詢問你：像 `ccam remove` 那樣移除每個帳號，以及快捷指令、ccam 的資料夾和 `ccam` 指令。匯入的資料夾會留在原處。請參閱[解除安裝](/docs/install#uninstall)。

## 檔案

| 路徑 | 內容 |
| --- | --- |
| `~/.config/ccam/config.toml` | 帳號、群組和設定（`theme`、`usage_source`、`relay`、`auto_switch`、`cross_org` …）。設定要寫在最上方，也就是第一個 `[[group]]`、`[[profile]]` 或 `[[folder]]` 之前：寫在表格下方的設定會變成那個表格的一部分，所以 ccam 每次啟動時和 `ccam doctor` 中都會警告，會儲存設定的指令也會在它移走之前拒絕執行。ccam 儲存這個檔案時，會保留設定、表格和帳號上方與後方的註解；重新命名的帳號或群組也一樣會保留；你移除的帳號，它的註解會被捨棄，跨越多行的值裡面的註解也一樣 |
| `~/.local/share/ccam/profiles/<name>/` | 每個帳號的 `CLAUDE_CONFIG_DIR` |
| `~/.local/share/ccam/desktop/<name>/` | 每個帳號的 Claude Desktop 視窗所用的資料夾 |
| `~/.local/share/ccam/groups/<group>/` | 共用的設定、MCP 伺服器、擴充功能和對話記錄 |
| `~/.local/state/ccam/` | 用量快取、上限記錄、鎖定檔、交接記錄和其他狀態（見表格下方的清單） |
| `~/.local/bin/<shortcut>` | `ccwork` 這類快捷指令，是指向 ccam 的連結 |

狀態資料夾包含：

- 用量快取和上限記錄（`usage/<name>.json`、`usage/<name>.limit.json`）；
- 上次使用的時間；
- 工作階段標記和鎖定檔（`locks/`）；
- ccam 建立的快捷指令（`shortcuts.json`）；
- 尚未完成的群組變更（`group-change.json`）；
- ccam 上次查看時 `~/.claude` 和 `~/.claude.json` 的內容，讓儀表板只提供之後變動的部分（`claude-home.json`）；
- `/ccam:switch` 和處理用量限制的 hook 留下的交接記錄（`handoff/<account>/<session>.json`）；
- `ccam pick`、`ccam agent` 或 `auto_switch` 上次選中各帳號的時間（`picks/<name>`；每次選擇在 2 分鐘內有效）；
- 對話移到另一個帳號的時間和目標帳號，保留 180 天（`moves/<session id>`）；
- 儀表板的 [Tokens 分頁](/features/dashboard#the-tokens-tab)顯示的每小時 token 數（`token-hours.json`）；
- `--brief` 的摘要，保留 7 天（`brief/<session>.md`）；
- `ccam agent` 執行過的對話，保留 30 天（`agent/<session id>.json`）。

設定 `XDG_CONFIG_HOME`、`XDG_DATA_HOME` 或 `XDG_STATE_HOME` 可以改變這些資料夾的位置。在 Windows 上，`~` 是 `%USERPROFILE%`，快捷指令則是 `<shortcut>.exe`。
