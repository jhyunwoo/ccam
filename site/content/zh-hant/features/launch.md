---
title: "切換帳號"
description: "用 ccam <name>、帳號編號、ccwork 這類快捷指令或儀表板，以任一帳號啟動 Claude Code。後面的參數會原封不動地傳給 claude。"
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

要切換帳號，就以你想用的帳號啟動 Claude Code：`ccam work`、`ccam 2`、`ccwork` 這類快捷指令，或儀表板。名稱後面的所有內容都會原封不動地傳給 `claude`，所以凡是你會輸入 `claude` 的地方都能改用它：終端機、腳本，或搭配管線輸入。工作階段在結束之前都會留在同一個帳號；若想把對話帶到另一個帳號，請參閱[達到限制時繼續工作](/features/next)。

## 用法

### 啟動帳號

```sh
ccam work
ccam 2
ccam run work
```

`ccam work` 會以帳號 `work` 啟動 Claude Code，`ccam 2` 則啟動 `ccam list` 中編號為 2 的帳號。`ccam run work` 是 `ccam work` 的完整寫法；不帶名稱的 `ccam run` 會啟動目前資料夾的帳號或預設帳號（[見下文](#without-an-account-name)）。帳號名稱不能是 `add`、`list`、`run` 或 `usage` 這類 ccam 指令名稱，所以 `ccam <word>` 永遠不會有歧義。

### 把參數傳給 Claude Code

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

ccam 不會讀取帳號名稱後面的參數，而是依原本的順序傳給 `claude`。所以 `ccam work --resume` 會以 `work` 執行 `claude --resume`，`ccam work --help` 顯示的則是 Claude Code 的說明。名稱後面的 `--` 可加可不加。標準輸入、結束代碼和訊號的行為都和 `claude` 相同，所以你可以用管線傳入資料，也能在腳本中執行。

ccam 只在帳號名稱前面讀取自己的選項：`--dry-run` 和 `--fallback`（見下文）；`--no-auto-switch`，它會在 `auto_switch` 開啟時[讓工作階段留在原本的帳號](/features/auto-switch#keep-one-session-on-its-account)；`-v` 或 `--version`，作為第一個參數時會印出 `ccam <version>`；以及 `-h` 或 `--help`，寫成 `ccam --help` 或 `ccam run --help` 時會顯示 ccam 的說明。名稱後面的每個參數都屬於 Claude Code，`--dry-run` 和 `--help` 也不例外。

### 快捷指令

快捷指令是專屬於某個帳號的獨立指令，例如 `work` 的 `ccwork`。`ccam add` 會詢問要不要建立，之後也能用 `ccam shortcut` 新增：

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

之後 `ccwork --resume` 的效果就和 `ccam work --resume` 一樣。重新命名、移除快捷指令以及 Windows 上的情況，請參閱[快捷指令](/features/shortcuts)。

### 儀表板

標準輸入和輸出都是終端機時，不加參數的 `ccam` 會開啟[儀表板](/features/dashboard)，否則會印出 `ccam list`。移到某個帳號（用方向鍵，或輸入帳號編號）再按 `Enter` 即可啟動；`n` 會啟動剩餘額度最多的帳號，`o` 則讓你選擇 `--continue`、`--resume` 或其他參數。儀表板會在 Claude Code 啟動前關閉，所以終端機會先還原。

### 不指定帳號名稱

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

第一個參數以 `-` 開頭、又不是 ccam 自己的旗標時，ccam 會替你選擇帳號，並把所有參數傳給 Claude Code。它會使用以 [`ccam folder`](/features/folder) 為目前資料夾設定的帳號；沒有的話就用預設帳號，也就是以 `ccam use` 設定的帳號；如果你沒有設定過，就是編號最小的帳號（[詳細說明](/docs/account-selection#starting-without-an-account-name)）。

`ccam use work` 會把 `work` 設為預設帳號。`ccam folder work ~/code/company` 則讓 `work` 成為那個資料夾及其下所有資料夾的帳號，不論預設帳號是哪一個。

### 預覽啟動

```sh
ccam --dry-run work -p "fix the tests"
```

`--dry-run` 會印出 ccam 要執行的指令，然後直接結束，不會啟動 Claude Code。它可以寫成 `ccam --dry-run work`、`ccam run --dry-run work` 或 `ccam --dry-run`（用於目前資料夾的帳號或預設帳號），`--dry-run` 和 `--fallback` 的順序也不拘。

試執行會印出一行可以直接貼到 shell（在 Windows 上則是 PowerShell）的指令。這一行開頭列出啟動時對環境做的變更：一定包含 `CLAUDE_CONFIG_DIR` 和 `CCAM_PROFILE`；要移除的變數（例如繼承來的 `CCAM_RELAY`）會寫成 `env -u <name>`；[API 金鑰帳號](/features/api)則會列出端點、模型和金鑰的來源（`ANTHROPIC_API_KEY="$WORK_KEY"`），但絕不顯示金鑰本身：

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

PowerShell 的這一行會在執行後把變數還原，效果和 shell 中的 `VAR=x cmd` 一樣，並透過 `Start-Process` 把命令列交給 Claude Code，所以 Windows PowerShell 5.1 和 PowerShell 7 的執行方式相同。如果啟動時把某個變數設為空值，下方會多一行 `#`，說明 PowerShell 7.5 之前的版本會改為移除這種變數。如果是 npm 安裝的 `claude.cmd`，這一行會執行啟動時實際使用的 `cmd.exe` 指令（[見下文](#safety-and-edge-cases)），實際啟動時不接受的參數，試執行同樣會失敗。

### 達到限制時重新執行

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback` 用於 `-p` 和 `--print` 執行。帳號達到用量限制時，ccam 會改以剩餘額度最多的已登入帳號再次執行同一個指令，並且只輸出最後完成的那次執行結果（[如何決定](/features/next#run-again-at-the-limit)）。沒有 `-p` 時，ccam 會停止，並提示你改用 `ccam next --auto --continue`。

## 運作方式

透過 ccam 啟動，只會讓 Claude Code 晚大約 4 ms 開始執行。ccam 會讀取 `~/.config/ccam/config.toml`、找到帳號、檢查帳號資料夾和群組之間的連結、加入群組的 MCP 伺服器、記錄工作階段，然後以 `claude` 取代自己，並把 `CLAUDE_CONFIG_DIR` 設為帳號資料夾、`CCAM_PROFILE` 設為帳號名稱。除非你開啟 `relay` 或 [`auto_switch`](/features/auto-switch)，否則啟動之後不會有任何 ccam 行程繼續執行。每個步驟的詳細說明，請參閱 [ccam 的運作方式](/docs/how-it-works#starting-claude-code)。

### Remote Control

`ccam work rc`（或 `ccam work remote-control`）會以 `work` 啟動 Claude Code 的 Remote Control。Remote Control 工作階段只會從帳號的 `.claude.json` 讀取 MCP 伺服器，所以帳號有共用 MCP 伺服器時，ccam 會先詢問要不要把它們複製到那裡（[搭配 ccam 使用 Remote Control](/guides/remote-control)）。

## 安全性和特殊情況

- 如果 shell 設定了 `CLAUDE_CODE_OAUTH_TOKEN`、`ANTHROPIC_API_KEY` 或 `ANTHROPIC_AUTH_TOKEN`，Claude Code 可能會使用那個金鑰或權杖，而不是帳號自己的登入資訊，所以 ccam 會在啟動前透過標準錯誤警告你（`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`）。ccam 只會讀取這些變數；[API 金鑰帳號](/features/api)則會清除它們。
- 名稱或編號不存在時，ccam 會以 `no account "<name>"` 停止，並提示你查看 `ccam list`。完全沒有帳號時，ccam 會請你用 `ccam add <name>` 新增一個。
- 如果某個共用路徑變成了一般檔案，或指向錯誤的位置，ccam 會以 `stopped because of share link problems:` 停止，列出這些問題，並請你執行 `ccam doctor --fix`。在啟動流程中，ccam 不會搬動任何資料。
- 如果同一個資料夾中，已經有另一個和這個帳號共用對話記錄（同一個群組）的 Claude Code 工作階段在執行，ccam 會警告對話記錄可能混在一起，並詢問 `Run anyway? [y/N]`。比對資料夾時會先解開符號連結。沒有終端機時（標準輸入來自 `/dev/null` 也算沒有），或從背景工作執行時，ccam 只顯示警告，然後繼續。新的 `-p` 執行會開始自己的對話，所以不會收到警告；`--version`、`--help`，以及 `mcp`、`auth`、`plugin` 這類不會開啟對話的子指令，則完全不檢查。
- `--dry-run` 會略過 MCP 同步、新伺服器通知、`mcp list` 的提示、對話記錄檢查、工作階段標記、終端機標題和上次使用時間，也不會 exec。不過它仍會檢查共用連結，並像一般啟動一樣補建缺少的連結。
- 如果 `work` 已經在執行，`ccam work rc` 不會動 `.claude.json`，會告訴你這一點，然後直接啟動不帶群組伺服器的 Remote Control；等工作階段結束後再執行一次，就能複製這些伺服器。加上 `--dry-run` 時，它只會印出訊息，不詢問也不複製。
- 使用 `mcp_strategy = "sync"` 時，如果同步失敗，ccam 會印出 `ccam: MCP sync failed (launching anyway): …`，Claude Code 則以原本就有的伺服器啟動。
- 在 Windows 上，npm 安裝的 `claude.cmd` 會以完整路徑在 `cmd.exe` 中執行，每個參數都會加上引號，讓 `cmd.exe` 不會把任何參數當成自己的語法（`&`、`%PATH%`）。含有換行的參數無法這樣傳遞，所以 ccam 會拒絕，並建議你改裝原生版的 Claude Code。

## 相關內容

- [快捷指令](/features/shortcuts)
- [依資料夾使用帳號](/features/folder)
- [儀表板](/features/dashboard)
- [ccam 的運作方式](/docs/how-it-works)
- [搭配 ccam 使用 Remote Control](/guides/remote-control)
- [指令參考](/docs/commands)
