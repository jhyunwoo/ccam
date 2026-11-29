---
title: "所有帳號的背景工作階段"
description: "ccam agents 在一張表格中列出你所有帳號的 Claude Code 背景代理和開啟中的工作階段，ccam attach 則依 ID 開啟其中一個。"
updated: 2026-11-29
order: 14
translation: machine
sourceHash: "39ba698776aa"
---

Claude Code 會依帳號分別保存背景工作階段（`claude --bg`、agent view）：`claude agents` 只會顯示當下所用帳號的工作階段。`ccam agents` 會同時查詢所有帳號並一起列出，`ccam attach <id|name>` 則會以啟動該背景工作階段的帳號開啟它。

## 用法

### 啟動背景工作階段

```sh
ccam work --bg "fix the flaky test"
```

`--bg` 是 Claude Code 自己的選項。ccam 會像處理帳號名稱後面的其他參數一樣把它傳下去，所以這個工作階段會以 `work` 在背景執行。

### 列出所有帳號的工作階段

```sh
ccam agents
ccam agents --all
ccam agents --json
```

`ccam agents` 會同時查詢所有帳號，在一張表格中列出它們的工作階段，最新的在前：

```console
$ ccam agents
Account   ID        Name   State           Folder      Started
work      -         -      open (busy)     ~/code/web  just now
personal  49ec0028  probe  blocked, idle   ~/code/app  12m ago
Open a background session with `ccam attach <id>`.
```

`State` 是背景工作階段的狀態（`working`、`blocked`、`done`、`failed`、`stopped`），以及它的行程正在做什麼（`busy`、`waiting`、`idle`）；開啟中的互動式工作階段會顯示 `open`。

`--all` 也會列出已完成、失敗或已停止的背景工作階段。`--json` 會以 JSON 印出工作階段供腳本使用，每一筆都附上它所屬的 `account`。

### 開啟工作階段

```sh
ccam attach 49ec0028
ccam attach 49ec
ccam attach probe
```

`ccam attach <id|name>` 會以啟動該背景工作階段的帳號開啟它。ID 只要輸入足以區分的開頭部分即可，如第二行；不是 ID 開頭的字詞，會和工作階段名稱比對（不分大小寫），如第三行。

ID 後面的所有內容都會原封不動地傳給 `claude attach`，旗標也包括在內：`ccam attach 49ec --dry-run` 會把 `--dry-run` 交給 Claude Code。如果想改為印出指令，請把 `--dry-run` 放在 ID 前面（`ccam --dry-run attach 49ec` 或 `ccam attach --dry-run 49ec`）。

## 運作方式

1. ccam 以每個帳號的 `CLAUDE_CONFIG_DIR` 平行執行 `claude agents --json`（指定了 `--all` 時也會加上），每個帳號的逾時都是 15 秒。這只會讀取帳號自己的工作階段清單，不會啟動 Claude Code 的背景服務。
2. 每一筆都會附上帳號名稱，清單依啟動時間排序，最新的在前。沒有回應的帳號會在標準錯誤中列出名稱，並從清單中略去；這時 ccam 會以結束代碼 1 結束，讓腳本不會把失敗誤認為空清單。
3. `ccam attach` 會在每個帳號的資料夾中尋找 `jobs/<id>`（Claude Code 存放背景工作階段的位置），然後以該帳號執行 `claude attach <id>`，方式和 `ccam <name>` 啟動 Claude Code 相同。不是 ID 開頭的字詞會和工作階段名稱比對（不分大小寫）；看起來像 ID 的字詞，則絕不會被當成名稱。

## 安全性和特殊情況

- 背景工作階段的 ID 只屬於一個帳號：以另一個帳號執行的 `claude attach` 找不到它們，而這正是 `ccam attach` 要解決的問題。
- 如果兩個帳號的工作階段有相同的 ID 開頭，或名稱中有相同的字詞，`ccam attach` 會列出它們，並請你輸入更長的 ID 或名稱。
- ccam 以單一參數 `--mcp-config=<file>` 把共用的 MCP 伺服器傳給 Claude Code，`claude agents` 和 `claude attach` 都接受這種寫法；背景工作階段重新啟動時，也會繼續使用那個檔案。
- API 金鑰帳號的背景服務會從啟動它的 shell 取得金鑰。請透過 ccam 啟動這種帳號的第一個背景工作階段（`ccam gw --bg …`），讓背景服務拿到金鑰。

## 相關內容

- [切換帳號](/features/launch)
- [為腳本選擇帳號](/features/pick)
- [儀表板](/features/dashboard)
