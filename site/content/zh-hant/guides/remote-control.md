---
title: "搭配 ccam 使用 Remote Control"
description: "用 ccam <name> rc 以任一帳號啟動 Claude Code 的 Remote Control：適用哪些選項、ccam 為什麼會詢問是否複製共用的 MCP 伺服器，以及如何排除問題。"
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc` 會以 `work` 帳號啟動 Claude Code 的 Remote Control，讓你從 claude.ai/code 或 Claude 行動應用程式操作這台電腦上的工作階段。它的用法和 `claude rc` 一樣，只差一點：如果帳號有共用 MCP 伺服器，ccam 會詢問一次要不要把它們複製到帳號的 `.claude.json`，因為 Remote Control 的工作階段只會從這個檔案讀取伺服器。

## 啟動

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc` 以 `work` 帳號啟動 Remote Control，`ccam 2 rc` 則以 `ccam list` 中編號 2 的帳號啟動。`remote-control` 是 `rc` 的完整名稱。[快捷指令](/features/shortcuts)的用法相同：`ccwork rc` 就等於 `ccam work rc`。在你要工作的資料夾執行指令，然後開啟 claude.ai/code 或 Claude 應用程式，並用和 `work` 相同的 Claude 帳號登入。

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

`rc` 後面的選項會原封不動交給 Remote Control：`--name laptop` 設定在 claude.ai/code 中顯示的工作階段名稱，`--spawn worktree` 則讓每個新工作階段在各自的 git worktree 中啟動（[Remote Control 選項](#remote-control-options)）。

```sh
ccam --dry-run work rc
```

把 `--dry-run` 放在帳號前面，會印出指令而不執行（[ccam 選項](#ccam-options-and-settings)）。

## 選項

這裡會用到兩類選項：ccam 自己的選項，寫在帳號名稱前面或放在 ccam 的設定中；以及 Remote Control 的選項，寫在 `rc` 後面，原封不動地傳給 Claude Code。

### ccam 選項和設定

| 選項或設定 | 作用 | 預設 |
| --- | --- | --- |
| `--dry-run`（放在帳號前面） | 印出環境變數和指令，有 MCP 提示的話也一併印出。不會詢問，也不會複製 | 關閉 |
| `~/.config/ccam/config.toml` 最上方的 `mcp_strategy = "sync"` | 每次啟動前都把群組的伺服器複製到 `.claude.json`，不論是否為 Remote Control，所以永遠不會詢問 | `"flag"` |
| `ccam group leave <group> work` | 把帳號移出和它共用 MCP 的群組。群組的伺服器會複製到它的 `.claude.json`，成為它自己的伺服器，所以 Remote Control 也有這些伺服器，不會詢問；加上 `--fresh` 時，則只保留帳號自己的伺服器 | 在 `default` 中 |

帳號有共用 MCP 伺服器，但它的 `.claude.json` 缺少群組目前的清單，或某個已複製的伺服器從中消失時，ccam 會詢問 `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`。回答 `y` 會複製；回答 `N` 或直接按 Enter，則不帶這些伺服器啟動。

### Remote Control 選項

`rc` 後面的所有內容都屬於 Claude Code。下表是 Claude Code 2.1.304 中 `claude remote-control` 的選項；`ccam work rc --help` 會列出你所用版本的選項。

| 選項 | 作用 |
| --- | --- |
| `--name <name>` | 在 claude.ai/code 中顯示的工作階段名稱 |
| `--remote-control-session-name-prefix <prefix>` | 自動產生的工作階段名稱的前綴（預設為主機名稱） |
| `-c`、`--continue` | 重新連上 Remote Control 最後為這個資料夾記錄的工作階段，約 4 小時內有效 |
| `--session-id <id>` | 重新連上指定的工作階段 |
| `--permission-mode <mode>` | 新工作階段的權限模式：`acceptEdits`、`auto`、`bypassPermissions`、`default`、`dontAsk` 或 `plan` |
| `--spawn <mode>` | `same-dir`（預設）、`worktree`（每個工作階段一個 git worktree）或 `session`（只有一個工作階段，結束時一併退出） |
| `--capacity <N>` | `same-dir` 和 `worktree` 模式下可同時執行的工作階段數上限（預設 32） |
| `--[no-]create-session-in-dir` | 啟動時在目前資料夾建立第一個工作階段（預設開啟） |
| `--[no-]chrome` | 新工作階段使用 Claude in Chrome（預設關閉） |
| `-d`、`--debug`、`--debug-file <path>`、`-v`、`--verbose` | 除錯輸出和詳細輸出 |

ccam 會像 Claude Code 一樣解讀命令列：略過各個選項及其值，找出指令，所以 `ccam work rc --name laptop` 和 `ccam work --model opus rc` 都會啟動 Remote Control。ccam 會把不認得的選項當成不帶值的選項；保險起見，請把 `rc` 緊接在帳號名稱後面。

## ccam 做了什麼

啟動走的是平常的流程（[切換帳號](/features/launch)），只有 MCP 這一步不同：

<!-- motion:launch-rc -->

1. 和每次啟動一樣，ccam 會找到帳號、檢查共用連結，並找出 `claude` 的位置。
2. ccam 發現指令是 `rc` 或 `remote-control`，於是不加上 `--mcp-config`。
3. 如果帳號有共用 MCP 伺服器，它會比對群組的 `mcp.json` 和 `~/.local/state/ccam/mcp/work/` 中的 `sync-stamp`，並確認每個群組伺服器都還在 `.claude.json` 裡。如果 `.claude.json` 已經有目前的伺服器，或群組沒有任何伺服器，就直接跳到第 6 步。
4. 否則，ccam 會列出這些工作階段拿不到的伺服器：

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. 回答 `y` 時，它會備份 `.claude.json`、取得 Claude Code 自己的鎖，把群組的伺服器加進 `mcpServers`，並保留帳號的其他伺服器；如果帳號自己有和群組伺服器同名的伺服器，ccam 會保留帳號的那一個，並告訴你。回答 `N`、沒有終端機，或帳號正在執行時，它不做任何變更，並顯示：

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. 它會記錄這個工作階段，把 `CLAUDE_CONFIG_DIR` 設為帳號資料夾，再透過 `exec` 把自己換成 `claude rc`。

接著 Remote Control 會以伺服器的形式持續執行。它替你啟動的每個工作階段都是這個行程的子行程，所以都以 `work` 的身分執行：使用 `work` 的登入資訊、設定和對話記錄，並計入 `work` 的用量限制。ccam 啟動的 Remote Control 伺服器執行期間，ccam 會把該帳號視為執行中。直接用 `claude remote-control` 啟動的伺服器，只有在有工作階段時才算；還沒有工作階段的這種伺服器，ccam 看不到。

試執行可以看出差別：一般啟動會把群組的伺服器當成參數傳入，Remote Control 則不會：

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## 為什麼這樣設計

**Remote Control 不接受 `--mcp-config`。** 一般啟動時，ccam 會以 `--mcp-config=<path>` 把群組的伺服器交給 Claude Code，從不寫入 Claude Code 的檔案。但 `claude remote-control` 會拒絕放在指令名稱前面的這個選項，放在指令名稱後面也不接受，所以在 ccam 0.6.0 之前，只要帳號共用 MCP 伺服器，`ccam work rc` 就會失敗。現在 ccam 不再加上這個選項。

**它的工作階段只從 `.claude.json` 讀取伺服器。** Remote Control 啟動的工作階段不會繼承命令列上的選項，只會在帳號的 `.claude.json` 中尋找使用者 MCP 伺服器。這個檔案也存放帳號的登入資訊和各資料夾的狀態，所以 ccam 無法像處理 `settings.json` 那樣，把它連結到共用的副本。要讓這些工作階段拿到共用清單，唯一的辦法就是把伺服器複製進這個檔案。

**ccam 寫入前會先詢問。** 在預設的 flag 策略下，ccam 啟動時不會動 `.claude.json`。Remote Control 是唯一需要在啟動時寫入這個檔案的情況，所以 ccam 會先詢問、保留備份，而且只動 `mcpServers`。（在啟動之外，退出或加入 MCP 共用以及 `ccam mcp import` 也會寫入這個檔案，各自的計畫中都會寫明。）

**帳號執行中時不寫入。** Claude Code 在工作階段期間會改寫 `.claude.json`，從外部做的變更可能遺失或被覆寫。所以只要帳號有任何工作階段在執行，包括另一個 Remote Control 伺服器，以及不經 ccam 啟動的 Claude Code，ccam 都會略過複製。

**每次變更只問一次。** 複製之後，`sync-stamp` 會記下群組 `mcp.json` 的修改時間。只有在那個檔案變更時（例如執行 `ccam mcp add` 之後），或某個已複製的伺服器從 `.claude.json` 中消失時，ccam 才會再問。如果你回答 `N`，因為還沒有副本，每次啟動 Remote Control 都會再問。

**`ccam mcp` 會讓副本保持最新。** 名稱相同時，`.claude.json` 中的項目優先於 `--mcp-config`，所以舊的副本在一般啟動時也會蓋過較新的定義。因此 `ccam mcp add`、`add-json`、`remove`、`import` 和 `ccam migrate` 都會更新每個未執行帳號中的副本，並在副本有變更時告訴你：

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**沒有終端機時，答案就是「否」。** Remote Control 常從腳本、服務或 `nohup` 執行，沒有人能回答。這時 ccam 不會等待，而是直接不帶這些伺服器啟動。

## 問題與解決方法

### Remote Control 工作階段中缺少共用的 MCP 伺服器

原因是詢問時回答了 `N`、當時沒有終端機，或帳號正在執行。停止 Remote Control，關閉該帳號的其他工作階段，然後在終端機中重新執行 `ccam work rc`，並回答 `y`。如果不想再看到這個問題，請在 `~/.config/ccam/config.toml` 中設定 `mcp_strategy = "sync"`。工作階段執行期間，已載入的伺服器不會改變，所以複製之後請開啟新的工作階段。

### 「Account work is running, so its .claude.json is left alone」

`work` 還有工作階段開著：可能是一般的 `ccam work`、快捷指令，或另一個 Remote Control 伺服器。結束它，再重新執行 `ccam work rc`。其他帳號執行的工作階段不算在內。

### ccam 每次都會詢問

你還沒有複製這些伺服器。回答一次 `y`，或設定 `mcp_strategy = "sync"`。如果你完全不想在 Remote Control 中使用這些伺服器，就讓該帳號停止共用 MCP，而且不保留這些伺服器：執行 `ccam group leave default work --fresh`，或把 MCP 放在一個專屬群組，並且不讓該帳號加入。單純的 `ccam group leave` 會把群組的伺服器複製到該帳號的 `.claude.json`，所以 Remote Control 還是會有它們。

### `ccam work rc` 一啟動就失敗，並出現和 `--mcp-config` 有關的錯誤

你的 ccam 比 0.6.0 舊，會把 `--mcp-config` 傳給 Remote Control。請執行 `ccam update`。如果 ccam 已經是新版卻出現同樣的錯誤，表示 `rc` 前面有一個 ccam 不認得、而且帶值的選項，ccam 把那個值誤當成了指令；請把 `rc` 緊接在帳號名稱後面。

### 用 `ccam mcp` 做的變更沒有反映到 Remote Control

`ccam mcp add` 和 `remove` 只會更新未執行帳號中的副本，並會提示：`Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` 停止 Remote Control 再重新啟動；ccam 會發現 `mcp.json` 已經變更，並再問一次。

### 用到的是我自己的伺服器，而不是群組的

如果帳號自己有和群組伺服器同名的伺服器，複製時會保留它，並告訴你：`account work has its own MCP servers fs, so group default's servers with those names are not copied there`。想改用群組的伺服器，請移除帳號的那一個（`claude mcp remove -s user <name>`）；想讓所有帳號都用你的版本，請用 `ccam mcp import work <server> --force` 把它移進群組。`.claude.json` 的備份存放在 `~/.local/state/ccam/mcp/work/backups/`，只保留最新的五份。

### 我想移除複製過去的伺服器

`ccam mcp remove <server>` 會把伺服器從群組和每一份副本中移除。想回到複製之前的狀態，請在該帳號沒有任何工作階段執行時，從 `~/.local/state/ccam/mcp/work/backups/` 還原最新的備份。

### Remote Control 詢問是否信任資料夾，或在沒有終端機時直接退出

資料夾的信任設定依帳號分別存放在 `.claude.json` 中，所以你以 `personal` 信任過的資料夾，對 `work` 來說是新的。先在那個資料夾執行一次 `ccam work` 並接受信任，再在那裡啟動 Remote Control。

### 「You must be logged in with a Claude account that has a subscription」

Remote Control 需要以 Claude 訂閱登入。在 `ccam list` 中確認該帳號的電子郵件，必要時用 `ccam login work` 重新登入。

### 手機上看不到工作階段

Claude 應用程式或 claude.ai/code 登入的是另一個 Claude 帳號。把它和 `ccam list` 為 `work` 顯示的電子郵件比對看看。

### ccam 警告這個資料夾中有另一個 Claude Code 工作階段共用對話記錄

同一個對話記錄群組中的另一個帳號，正在同一個資料夾中執行。兩個帳號的工作階段如果接續同一段對話，對話記錄可能會混在一起。只有在它們會處理不同對話時才回答 `y`，否則請到另一個資料夾啟動 Remote Control。

## 相關內容

- [切換帳號](/features/launch)
- [共用的 MCP 伺服器](/features/mcp)
- [在帳號之間共用](/features/share)
- [新增帳號](/features/accounts)
