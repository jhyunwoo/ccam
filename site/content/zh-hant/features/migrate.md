---
title: "複製現有的設定"
description: "用 ccam migrate 把現有 ~/.claude 中的設定、CLAUDE.md、擴充功能和 MCP 伺服器複製到 ccam 群組。"
updated: 2026-12-15
order: 12
translation: machine
sourceHash: "0f97e5a6c58b"
---

如果你在使用 ccam 之前就用過 Claude Code，你的設定放在 `~/.claude` 和 `~/.claude.json` 中。`ccam migrate` 會把這些設定複製到一個共用群組，讓透過該群組共用這些項目的每個帳號，一開始就有你原本的設定。ccam 只讀取來源資料夾，直接執行的 `claude` 也和以前一樣能用。請在第一次 `ccam add` 之後執行一次；`~/.claude.json` 中有 MCP 伺服器時，第一次 `ccam add` 會在提示中列出它們。

之後，[儀表板](/features/dashboard#copying-what-claude-gained)會自動留意 `~/.claude`：當某個工具在那裡安裝了技能、外掛或 MCP 伺服器，它會詢問是否把新內容複製到每個帳號。`ccam migrate` 仍是手動複製的方式，可以逐項複製，也可以複製到你指定的群組。

## 用法

### 用核取清單複製

```sh
ccam migrate
```

`ccam migrate` 會從 `~/.claude` 複製到 `default` 群組。在終端機中、沒有指定項目選項也沒有加 `--yes` 時，ccam 會先顯示一份核取清單：

```console
 Copy into group default

 From /home/me/.claude
 Choose what to copy (Space to toggle)
 ❯ [✔] MCP servers
   [✔] settings.json
   [✔] global CLAUDE.md
   [✔] skills, agents, commands, plugins
   [ ] conversation history

 space to toggle · enter to show the plan · esc to cancel
```

Space（或 `x`）切換游標所在的項目，方向鍵或 `j`/`k` 移動游標，Enter 顯示計畫，Esc、`q` 或 Ctrl+C 則會印出 `Cancelled.`。來源中沒有內容的項目會標示為 `not found`。如果你取消勾選所有項目，ccam 會印出 `Nothing selected.` 並停止。

接著 ccam 會印出計畫，並在複製前詢問你：

```console
$ ccam migrate --yes
Copy from /home/me/.claude into group default (/home/me/.local/share/ccam/groups/default):
  mcp         ~/.claude.json  new: fs, linear
              sign-ins        not copied (a sign-in works for one account only); sign in with /mcp: linear in personal, work
  settings    settings.json   new: 61 B
              not found, skipped: keybindings.json
  memory      CLAUDE.md       new: 11 B
  extensions  agents/         add 1 file the group lacks (6 B)
              skills/         add 1 file the group lacks (13 B)
              not found, skipped: commands/, plugins/, output-styles/, rules/
  Conversation history (projects/, history.jsonl) is not included; add --history to copy it.
✓ Copied into group default: 2 MCP servers, settings.json, CLAUDE.md, agents/, skills/
MCP sign-ins are not copied (a sign-in works for one account only). Sign in with /mcp to linear in personal, work.
Group default: personal, work
```

群組只會影響它自己的帳號，而且只限於它共用的項目，所以摘要會列出群組的帳號。如果群組沒有共用某個已複製的項目，或有些帳號不在群組中，ccam 會印出可以改變這一點的 `ccam group set <group> --add <items>` 和 `ccam group join <group> <accounts>` 指令。

### 預覽計畫

```sh
ccam --dry-run migrate
```

`--dry-run` 會印出計畫，並在任何詢問或複製之前停止。核取清單仍然會出現，所以你可以預覽某種選擇的結果。

### 不用核取清單選擇項目

```sh
ccam migrate --settings --mcp
ccam migrate --history --yes
```

項目選項只會複製你指定的項目，ccam 也不會顯示核取清單：

- `--settings`：`settings.json`；
- `--memory`：全域 `CLAUDE.md`；
- `--extensions`：`agents/`、`commands/`、`skills/`、`plugins/`、`output-styles/` 和 `rules/`；
- `--mcp`：使用者 MCP 伺服器（`.claude.json` 中的 `mcpServers`）；
- `--history`：對話記錄（`projects/` 和 `history.jsonl`）。

`-y` 或 `--yes` 會不詢問直接複製，發生衝突時保留群組的副本。沒有指定項目選項、ccam 又不顯示核取清單時（因為不在終端機中，或你加了 `--yes`），會複製對話記錄以外的所有內容；對話記錄預設不包含在內，因為 `projects/` 可能很大。

### 從其他資料夾複製，或複製到其他群組

```sh
ccam migrate ~/.claude-work --group work
```

資料夾參數指定要從哪個 Claude Code 資料夾複製；沒有指定時，ccam 使用 `~/.claude`。`-g` 或 `--group` 指定要複製到哪個群組；沒有指定時為 `default`。ccam 不接受 `on`、`off`、`local` 和 `none` 這幾個名稱，並顯示像 `"off" cannot be a group name` 這樣的錯誤訊息。

## 運作方式

ccam 在複製任何東西之前，會先建立一份完整的計畫：選出項目、讀取來源和群組，並規劃每個路徑。在你確認之前，什麼都不會寫入。

1. **找出來源。** 路徑不存在、不是資料夾，或沒有任何已知的 Claude Code 項目時，ccam 會拒絕。只複製 MCP 伺服器時，只要 `~/.claude.json` 中有伺服器，`~/.claude` 是空的或不存在都沒關係。ccam 會找出屬於該資料夾的 `.claude.json`：在資料夾內；如果是內部沒有這個檔案的 `~/.claude`，則是它旁邊的 `~/.claude.json`。沒有設定 `CLAUDE_CONFIG_DIR` 時，Claude Code 就把它放在那裡。
2. **把項目對應到路徑。** 每個路徑都來自群組使用的同一份允許清單。MCP 伺服器是從 `.claude.json` 中掃描那一個鍵讀出來的，不會解析整個檔案。
3. **只複製，絕不移動。** 檔案會先寫成目標旁邊的暫存檔，再重新命名成 `~/.local/share/ccam/groups/<group>/` 中的檔案，所以複製中斷也絕不會留下不完整的檔案。MCP 伺服器則在持有鎖時寫入群組的 `mcp.json`：另一個 ccam 行程在這段期間新增的伺服器會保留下來，為 [Remote Control](/guides/remote-control) 建立的副本也會在之後更新。

每個項目都把一個來源路徑對應到一個群組路徑：

<!-- motion:migrate-items -->

兩列對話記錄是虛線，因為只有加上 `--history` 才會複製。`.credentials.json` 和 `.claude.json` 在 ccam 的絕不共用清單上，永遠不會進入群組：只要其中之一出現在路徑中，ccam 就會以內部錯誤停止，走訪資料夾時也會依名稱略過它們。

ccam 會為每個路徑標上一種狀態，計畫中的每一行描述的就是這個狀態：

<!-- motion:migrate-states -->

- **Missing**：來源中沒有，或應該是資料夾的地方是檔案。每個項目只列一次，標示為 `not found, skipped`。
- **Linked**：來源路徑已經解析到群組的副本，例如來源本身就是 ccam 的帳號資料夾時。
- **Same**：群組已經有相同的內容。
- **New**：群組沒有，所以整個複製過去。
- **Merge**：兩邊都有的資料夾。ccam 只加入群組沒有的檔案；內容不同的檔案維持群組中的版本，計畫會顯示 `group copies kept`。對於 `plugins/`，登錄檔 `installed_plugins.json` 和 `known_marketplaces.json` 會合併，外掛的絕對路徑也會改寫成指向群組的資料夾。
- **Conflict**：兩邊都有、但內容不同的檔案。你可以逐檔選擇 `keep group` 或 `use mine`；`.json` 檔案另外有 `merge JSON`（深層合併，值衝突時以群組為準），`history.jsonl` 則有 `merge by line`。定義不同的 MCP 伺服器也算衝突，可以選 `keep group` 或 `use mine`。列出的第一個選擇是按 Enter 時的預設值；`--yes` 一律保留群組的副本。

這份核取清單和 `ccam add` 使用的是同一種；ccam 會檢查路徑和 MCP 伺服器清單，標示出缺少的項目。

### MCP 登入

使用 OAuth 登入的 MCP 伺服器，會把權杖存放在登入檔案 `.credentials.json` 的 `mcpOAuth` 底下，而不是伺服器清單中。ccam 不會複製這些權杖。複製的登入和原本的登入持有相同的更新權杖，而伺服器會在第一次更新時輪換這個權杖，於是其他所有持有者（包括來源 `~/.claude`）都會從該伺服器登出。因此，每複製一個來源已登入的伺服器，計畫中的 `sign-ins` 那一行就會列出群組中必須自行用 `/mcp` 登入的帳號，摘要也會再列一次。沒有權杖的項目不算登入，不會列出；已經有自己登入的帳號，以及群組保留自己定義的伺服器，也不會列出。ccam 不會寫入任何登入檔案。

## 安全性和特殊情況

- ccam 只讀取來源，不會移動、連結或變更其中的任何檔案，也絕不寫入來源的登入資訊；在 macOS 上可能從鑰匙圈讀取登入資訊時也一樣。
- `use mine`、合併，或在現有的 `mcp.json` 中加入新的 MCP 伺服器，都會取代群組檔案；取代之前，群組的副本會先儲存到 `<group>/.ccam-backup/<time>/`。每次執行的資料夾名稱都不同，所以同一秒內執行兩次也不會互相覆蓋備份。摘要會印出這個路徑。
- 加上 `--yes` 時，每個衝突都保留群組的副本，ccam 也會告訴你如何改成自己選擇：不加 `--yes` 再執行一次同樣的指令。
- 如果沒有任何東西需要變更，ccam 會印出 `Nothing to copy.`；如果每個衝突都保留群組的副本，則印出 `Nothing to copy: the group keeps its own copies.`
- 如果複製中途失敗，ccam 會停止並印出 `The source folder was not changed. Group files replaced so far are saved in`，後面接著備份資料夾。再執行一次，就會複製還沒完整複製的檔案。
- 有多個群組共用 MCP 時，`ccam doctor`、`ccam ext` 和 `ccam mcp list` 建議的指令會是 `ccam migrate --mcp --group <a|b>`。
- 來源不存在時，會以 `no Claude Code folder at <path>. Give the folder to copy from: ccam migrate <folder>` 結束。

## 相關內容

- [在帳號之間共用](/features/share)
- [檢查和修復](/features/doctor)
- [在一台電腦上使用多個 Claude Code 帳號](/guides/multiple-claude-code-accounts)
- [CLAUDE_CONFIG_DIR 說明](/guides/claude-config-dir)
