---
title: "ccam 的運作方式"
description: "ccam 如何把每個 Claude Code 帳號放在各自的資料夾、在約 4 ms 內啟動 Claude Code、用連結共用檔案，並掌握每個帳號的用量。"
updated: 2026-12-22
order: 3
translation: machine
sourceHash: "d1b119bdb5a0"
---

ccam 是個啟動器。它為每個帳號準備專屬的 Claude Code 設定資料夾，用這個資料夾啟動 Claude Code，接著就退到一旁，其餘的事都由 Claude Code 照常處理。了解其中的幾個環節，就能預料 ccam 會怎麼做，例如某個指令會用哪個帳號、帳號之間共用什麼、用量數字從哪裡來，以及 ccam 什麼時候還在執行。

## 帳號就是資料夾

Claude Code 把登入資訊、設定和對話記錄放在同一個資料夾，預設是 `~/.claude`；`CLAUDE_CONFIG_DIR` 指定了別的資料夾時，就改用那個資料夾。ccam 的帳號就是這樣的資料夾：ccam 建立的帳號位於 `~/.local/share/ccam/profiles/<name>/`，也可以是你用 `ccam import` 在原位置登錄的資料夾，例如 `~/.claude`。資料夾裡有哪些內容，請參閱 [CLAUDE_CONFIG_DIR 說明](/guides/claude-config-dir)。

登入資訊留在 Claude Code 存放的位置：資料夾內的 `.credentials.json`，在 macOS 上則是鑰匙圈中以資料夾路徑記錄的項目。ccam 絕不複製或移動登入資訊。`~/.config/ccam/config.toml` 列出帳號、群組和資料夾規則，也是啟動時唯一會讀取的設定檔。

## 啟動 Claude Code

從命令列到 Claude Code，每次啟動都走同樣的步驟：

<!-- motion:launch -->

1. ccam 讀取 `config.toml`，依名稱或編號找出帳號。沒有指定名稱時，就用資料夾指定的帳號或預設帳號（[ccam 如何選擇帳號](/docs/account-selection#starting-without-an-account-name)）。
2. 找出 `claude` 執行檔。路徑會連同檔案的修改時間和 `PATH` 的雜湊值，快取在 `~/.local/state/ccam/claude-path`，所以只有其中之一改變時，ccam 才會重新搜尋 `PATH`。在 `config.toml` 中用 `claude_bin` 可以指定你自己的路徑（`~/` 會展開）；指定的路徑不是可執行檔時，啟動會在寫入任何東西之前停止，並顯示 `claude_bin X is not an executable file. Check claude_bin in config.toml`。如果找到的 `claude` 就是 ccam 本身，ccam 會拒絕，因為那樣會無限循環。
3. 檢查帳號資料夾和群組之間的連結，每個項目只需一到兩次系統呼叫。缺少的連結會當場建立。只要有可能遺失資料，啟動就會停止，並提示你執行 `ccam doctor --fix`。
4. 把群組的 MCP 伺服器以一個 `--mcp-config=<path>` 參數，加在你自己的參數前面（[共用的 MCP 伺服器](/features/mcp)）。
5. 在 `~/.local/state/ccam/locks/profile-<name>/` 記錄這個工作階段，讓其他 ccam 指令知道這個帳號正在執行；同一個資料夾中如果已經有另一個工作階段在執行，而且和這個帳號共用對話記錄，就發出警告。記錄寫不進去也不會中止啟動：`ccam: could not mark the session as running (…); starting Claude Code anyway`。檢查帳號是否正在執行時，也會讀取帳號資料夾中 Claude Code 自己的記錄，所以不經 ccam 啟動的 Claude Code 也看得到，例如直接執行的 `claude`、IDE 和背景工作階段。
6. 把終端機標題設為 `claude · <name>`，把啟動時間寫入 `~/.local/state/ccam/last-used/<name>`，再透過 `exec` 以 `claude` 取代自己。

Claude Code 啟動時，`CLAUDE_CONFIG_DIR` 設為帳號資料夾，`CCAM_PROFILE` 設為帳號名稱。ccam 會清除這些變數從外部繼承的值，也會清除繼承而來的 `CCAM_RELAY`。如果是用 `ccam import` 登錄的 `~/.claude`，ccam 在 macOS 和 Windows 上還會把 `CLAUDE_SECURESTORAGE_CONFIG_DIR` 設為空值，讓這個帳號和直接執行的 `claude` 使用同一份儲存的登入資訊（鑰匙圈或認證管理員）。

ccam 以 `claude` 取代自己，所以不會留在記憶體中；按鍵和訊號直接送到 Claude Code，結束代碼也就是 Claude Code 的結束代碼；參數會照你輸入的樣子交給 Claude Code，絕不經過 shell 字串。Windows 沒有 `exec`，所以 ccam 在 Windows 上會以子行程啟動 `claude.exe`，沿用同樣的環境、參數和主控台，等它結束後再以它的結束代碼結束。Ctrl+C 會從主控台直接送到 Claude Code，所以 ccam 在等待期間會忽略它。

工作階段結束後才需要處理的事，例如發現你用 `claude mcp add` 新增的 MCP 伺服器，會留到下次啟動時處理。

`ccwork` 這類快捷指令也走同一條路。ccam 從啟動時使用的名稱認出快捷指令，從第一個參數認出 `ccam <name>`；只有 `ccam usage` 這類 ccam 指令才會經過 ccam 完整的指令剖析器：

<!-- motion:launch-route -->

ccam 讓 Claude Code 的啟動大約多花 4 ms，預算是 10 ms，由 `scripts/perf-check.sh` 把關。想知道每個步驟花了多少時間，請設定 `CCAM_TRACE=1`：

```console
$ CCAM_TRACE=1 ccam --dry-run work >/dev/null
ccam trace: start                 2.830ms (total 2.830ms)
ccam trace: load config           0.397ms (total 3.227ms)
ccam trace: prepare               0.112ms (total 3.339ms)
ccam trace: check links           0.238ms (total 3.578ms)
ccam trace: prelaunch             0.083ms (total 3.661ms)
```

## 用群組共用

群組透過一個資料夾 `~/.local/share/ccam/groups/<group>/`，在所屬帳號之間共用選定的項目。每個帳號裡的共用項目都是指向群組那一份的連結，所以在一個帳號中所做的變更，其他帳號也都看得到。可以共用的項目有 MCP 伺服器、`settings.json`、全域 `CLAUDE.md`、擴充功能（代理、指令、技能、外掛、輸出樣式和規則），以及對話記錄。你的第一個帳號會建立 `default` 群組，共用對話記錄以外的所有項目。

登入檔案 `.credentials.json` 和 `.claude.json` 永遠不會共用：ccam 只連結固定清單上的路徑，而這兩個檔案不在清單上。移動任何東西之前，ccam 會先顯示計畫，並把要取代的內容留一份備份。群組的完整說明請參閱[在帳號之間共用](/features/share)。

## 用量數字從哪裡來

`ccam usage` 會同時向 Anthropic 的用量端點查詢所有帳號，每個帳號都用自己的登入資訊，最多各等 3 秒。不到 60 秒的數字會直接沿用。帳號沒有回應時，ccam 會顯示最後儲存的數字，包括你工作時狀態列儲存的數字。設定 `usage_source = "claude"` 時，改由 Claude Code 自己查詢，ccam 不會送出任何權杖。

Claude Code 因用量限制停止工作階段時，ccam 外掛會記錄哪個區間已滿，以及它何時重設。在重設之前，不論其他數字怎麼顯示，這個區間都算作 100%，ccam 也就不會太早再次選擇這個帳號。唯一的例外是：達到限制 5 分鐘以上之後查詢的用量，顯示這個區間又有剩餘額度。數字的來源、快取和上限記錄，請參閱[所有帳號的用量](/features/usage)。

## Claude Code 外掛

[ccam 外掛](/docs/install#claude-code-plugin)負責連接 Claude Code 和 ccam：

- 某一輪因用量限制停止時，會執行一個 hook。它會顯示通知、記錄這次達到的限制，並記下這段對話，讓 `ccam next --continue` 接續的正好是這段對話。開啟 [`auto_switch`](/features/auto-switch) 時，它也會開始把對話移到另一個帳號。
- `/ccam:switch` 會記下這段對話並結束這一輪，讓你用另一個帳號接續（[達到限制時繼續工作](/features/next#inside-claude-code)）。
- `/ccam:usage` 和 `/ccam:ext` 在 Claude Code 中顯示所有帳號的用量和擴充功能。
- 外掛中的技能會告訴 Claude 如何使用 ccam：哪個帳號還有額度、如何用 [`ccam agent`](/features/agent) 以另一個帳號執行工作，以及什麼時候不該變更 ccam 的設定。

沒有外掛時，其他功能都照常運作，只是互動式工作階段達到限制時，ccam 只能從用量數字得知；`--fallback` 和 `ccam agent` 則仍會從 Claude Code 自己的輸出得知達到了限制。

## ccam 何時會持續執行

預設情況下，你工作時 ccam 完全不在執行，因為它已經以 Claude Code 取代了自己。只有以下情況，它才會持續執行：

- 設定 `relay = true` 或 `auto_switch = true` 時（Linux 和 macOS），它會在每個互動式工作階段旁持續執行，以便在 `/ccam:switch` 之後或達到限制時，用另一個帳號接續對話（[接力](/features/next#relay)）；
- 使用 `--fallback` 時，它會以子行程執行 `claude -p`，以便用另一個帳號再執行一次同一個指令（[達到限制時重新執行](/features/next#run-again-at-the-limit)）；
- 執行 `ccam agent` 時，它會以另一個帳號執行 `claude -p`，並印出 Claude 的回覆；
- 在沒有 `exec` 的 Windows 上，它會等到 Claude Code 結束。

## ccam 絕不會做的事

- 它絕不在背景執行，也不監看你的用量。`auto_switch` 只會在 Claude Code 因達到限制而停止工作階段之後才動作。
- 它絕不複製、共用或轉交登入資訊，也絕不複製 MCP 伺服器的登入。它只會在儀表板中和執行 `ccam usage --refresh` 時更新過期的存取權杖，而且只針對沒有在執行的帳號。存放在 macOS 鑰匙圈中的登入資訊由 Claude Code 更新，ccam 只是短暫啟動它。
- Claude Code 正以某個帳號執行時，它不會移動該帳號的檔案：變更群組、重新命名和移除都會拒絕執行，直到你結束工作階段。
- 它沒有遙測。它主動發出的請求只有兩種：用每個帳號自己的登入資訊查詢用量，以及儀表板向 GitHub 查詢有沒有較新的 ccam 發行版本。

## ccam 保存的檔案

- `~/.config/ccam/config.toml`：帳號、群組、資料夾規則和設定。
- `~/.local/share/ccam/profiles/<name>/`：每個帳號的 Claude Code 資料夾。
- `~/.local/share/ccam/groups/<group>/`：每個群組共用的內容。
- `~/.local/state/ccam/`：用量快取和上限記錄、啟動時間、工作階段標記、供 `ccam next --continue` 使用的交接記錄，以及其他狀態。
- `~/.local/state/ccam/claude-home.json`：ccam 上次看到的 `~/.claude` 和 `~/.claude.json` 內容，讓儀表板只提供之後有變動的部分。
- `~/.local/bin/<shortcut>`：快捷指令，也就是指向 ccam 的連結。

`XDG_CONFIG_HOME`、`XDG_DATA_HOME` 和 `XDG_STATE_HOME` 可以改變這些資料夾的位置。所有檔案都列在[指令參考](/docs/commands#files)中。

## 相關內容

- [ccam 如何選擇帳號](/docs/account-selection)
- [切換帳號](/features/launch)
- [在帳號之間共用](/features/share)
- [CLAUDE_CONFIG_DIR 說明](/guides/claude-config-dir)
