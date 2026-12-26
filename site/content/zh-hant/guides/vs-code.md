---
title: "在 VS Code 中使用多個 Claude Code 帳號"
description: "在 VS Code 的 Claude Code 擴充功能中，讓每個資料夾使用自己的 Claude 帳號：為每個 ccam 帳號建立一個 VS Code 設定檔。本文也說明哪些功能可用，哪些不可用。"
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "8e72ac43ccec"
---

不論 ccam 裡有哪些帳號，VS Code 的 Claude Code 擴充功能用的都是 `~/.claude`。為每個帳號建立一個 VS Code 設定檔（Profile）之後，每個資料夾都會以自己的帳號開啟：

- 兩個視窗可以同時執行兩個帳號。
- VS Code 會記住資料夾所用的設定檔，重新啟動之後也一樣。
- 擴充功能會使用 ccam 已有的登入資訊，不需要重新登入。

在 VS Code 的整合式終端機中，這些都不需要：`ccam work` 在那裡和在其他終端機中一樣能用。

## 設定步驟

每個帳號只需要設定一次。以下用 `work` 帳號和 `~/code/company` 資料夾為例。

**1. 找出帳號資料夾。** `ccam list --json` 會把它印為 `dir`：

```console
$ ccam list --json | grep '"dir"'
    "dir": "/home/me/.local/share/ccam/profiles/work",
```

**2. 建立 VS Code 設定檔。** 開啟命令選擇區，執行 **Profiles: New Profile…**，命名為 `work`，並選擇從 Default 設定檔複製，這樣你的擴充功能和設定也會一併帶過來。

**3. 讓設定檔指向這個帳號。** 在使用新設定檔的視窗中，執行 **Preferences: Open User Settings (JSON)**，加入以下內容，其中的路徑來自第 1 步：

```json
{
  "claudeCode.environmentVariables": [
    { "name": "CLAUDE_CONFIG_DIR", "value": "/home/me/.local/share/ccam/profiles/work" }
  ]
}
```

請寫出完整路徑：擴充功能會忽略 `~` 和相對路徑。在 Windows 上，每個反斜線都要寫兩個：`"C:\\Users\\me\\.local\\share\\ccam\\profiles\\work"`。

**4. 用這個設定檔開啟資料夾。**

```sh
code --profile work ~/code/company
```

只有第一次需要 `--profile`。之後不論你用什麼方式開啟這個資料夾，VS Code 都會使用設定檔 `work`。

**5. 檢查帳號。** 在 Claude Code 面板中輸入 `/`，選擇 **Status**。它會顯示你目前登入的帳號。

## 哪些功能可用

| | 在 VS Code 中 |
| --- | --- |
| 登入資訊 | 帳號自己的，和 `ccam work` 相同 |
| 共用的設定、`CLAUDE.md`、技能、外掛和對話記錄 | 可用，它們已連結到帳號資料夾中（[共用](/features/share)） |
| 共用的 MCP 伺服器 | 只有在 ccam 把它們複製到帳號的 `.claude.json` 之後才可用，見下文 |
| 把對話移到另一個帳號 | 不可用。從 2.1.347 版起，擴充功能會[拒絕](https://github.com/anthropics/claude-code/issues/117760)以另一個登入接續對話，而是提供一份副本 |
| `auto_switch`、`relay`、`ccam folder` | 不可用，它們在由 ccam 啟動 Claude Code 時才有作用 |
| [API 金鑰帳號](/features/api) | 不可用，ccam 在啟動 Claude Code 時才傳入它們的設定 |

**MCP 伺服器。** ccam 通常在啟動 Claude Code 時傳入共用的伺服器，而這裡啟動它的是 VS Code。在 `~/.config/ccam/config.toml` 最上方寫上 `mcp_strategy = "sync"`，並關閉這個帳號的 VS Code 視窗和工作階段，因為 ccam 不會寫入使用中的帳號。然後執行一次 `ccam work`：ccam 會把共用的伺服器複製到帳號的 `.claude.json`。變更共用的伺服器之後，也要再這樣做一次。

## 應避免的做法

- **擴充功能中的 Switch account。** 它會讓這個資料夾本身登入另一個帳號，所以 `ccam work` 也會使用那個帳號。請改用另一個設定檔開啟資料夾。
- **`CLAUDE_CONFIG_DIR=… code <folder>`。** 它看起來有效。但之後在同一個 VS Code 中開啟的每個資料夾也都會使用這個帳號，而重新啟動之後，這個帳號就不再生效了。
- **`claudeCode.claudeProcessWrapper`。** 使用包裝程式時，工作階段會以預設的權限模式啟動，擴充功能也無法再刪除工作階段或讀取終端機。
- **專案的 `.vscode/settings.json`。** VS Code 會忽略寫在那裡的 `claudeCode.environmentVariables`。

以上內容已在 macOS 上以 VS Code 1.151 和 Claude Code 擴充功能 2.1.358 驗證。
