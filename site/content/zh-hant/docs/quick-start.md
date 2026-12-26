---
title: "初次設定"
metaTitle: "初次設定：新增和切換 Claude Code 帳號"
description: "從頭設定 ccam：新增你的 Claude Code 帳號、帶入現有的設定、為每個帳號建立 ccwork 這類快捷指令、開啟外掛，並查看用量。"
updated: 2026-12-26
order: 2
translation: machine
sourceHash: "a786d54356d8"
---

這一頁從剛安裝好的 ccam 開始，帶你設定到只要輸入一個詞就能切換帳號。請先[安裝 ccam](/docs/install)；ccam 需要搭配 Claude Code 使用。如果你已經在使用 Claude Code，開始之前請先閱讀本頁最後的[已經在使用 ~/.claude？](#already-using-claude)。

## 1. 新增第一個帳號

```sh
ccam add
```

設定精靈會詢問帳號名稱（例如 `personal` 或 `work`）、這個帳號要和其他帳號共用哪些項目，以及要不要建立快捷指令（見第 3 步）。接著它會執行 `claude auth login`，開啟瀏覽器讓你登入。在遠端機器上，瀏覽器最後可能會停在無法載入的 `http://localhost:…/callback` 頁面；把這個網址貼到終端機，ccam 就會完成登入。登入完成後，你會看到：

```console
✓ personal (me@example.com) added
  no shortcut (add one with `ccam shortcut personal ccpersonal`)
```

## 2. 帶入現有的設定

如果你用過 Claude Code，設定、`CLAUDE.md` 和擴充功能都在 `~/.claude` 中，MCP 伺服器則在 `~/.claude.json` 中。新增第一個帳號後，精靈會詢問是否把它們複製到共用的 `default` 群組，讓每個帳號都能使用。如果你當時選擇不複製，或新增帳號時沒有使用精靈，請自己執行：

```sh
ccam migrate
```

不論哪一種方式，ccam 都會先列出要複製的內容並詢問你。它只會讀取 `~/.claude`，絕不複製登入資訊；除非加上 `--history`，否則也不會複製對話記錄。詳情請參閱[複製現有的設定](/features/share#copy-an-existing-setup)。

## 3. 新增第二個帳號

```sh
ccam add work
```

名稱已經在命令列指定了，所以設定精靈會跳過這一步，直接列出可以加入的群組，並預先勾選 `default`。這次請為帳號建立專屬的快捷指令，例如 `ccwork`，以後只要輸入一個詞就能啟動它。選完群組後，設定精靈會詢問：

```console
 Create a shortcut command for work? [y/N]
 A command such as ccwork that opens Claude Code as this account.
```

按 `y` 後輸入名稱，或直接按 Enter 使用建議的名稱：

```console
 Shortcut name [ccwork]: █
 a-z, 0-9, '.', '-' and '_'; Enter alone uses ccwork
```

接著在瀏覽器中用另一個帳號登入。ccam 會確認帳號和它的快捷指令：

```console
✓ work (work@example.com) added
  shortcut: ccwork
```

## 4. 切換帳號

`ccam work` 會以 work 帳號啟動 Claude Code。如果你剛才跳過了快捷指令的問題，隨時都可以補建：

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

現在，下面每個指令都會以 work 帳號啟動 Claude Code（`2` 是它在 `ccam list` 中的編號）：

```sh
ccwork
ccam work
ccam 2
```

只執行 `ccam` 會開啟[儀表板](/features/dashboard)：用方向鍵或帳號編號移到某個帳號，再按 Enter。啟動帳號的所有方式都整理在[切換帳號](/features/launch)。

快捷指令或帳號名稱後面的所有內容，都會原封不動地傳給 Claude Code，所以你熟悉的選項照樣能用：

```sh
ccwork --resume
ccam work -p "fix the failing test" --output-format json
cat error.log | ccwork -p "what caused this?"
```

## 5. 開啟外掛和狀態列

再做兩個步驟，應付用量限制會輕鬆許多。首先，在 Claude Code 中安裝 ccam 外掛：

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

工作階段因用量限制而停止時，外掛會通知你，並記下這次限制，讓 ccam 不會太早又選到那個帳號。它還會加入 `/ccam:switch`，並讓 Claude 能用 `ccam agent` 把任務的一部分交給你的其他帳號。外掛只需安裝一次：`default` 群組會共用擴充功能和 `settings.json`，所以群組中的每個帳號都會取得外掛。`ccam ext` 會列出哪些帳號載入了外掛。[技能與外掛](/docs/skills)說明每個技能和指令的用途。

接著讓 Claude Code 的狀態列顯示帳號名稱和用量：

```sh
ccam statusline install
```

之後狀態列會顯示像 `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h` 這樣的內容（每項限制都有一條進度條和重設前的剩餘時間），快到限制時你就不會措手不及。

## 6. 選擇要共用的項目

預設情況下，帳號之間會透過 `default` 群組共用 MCP 伺服器、`settings.json`、全域 `CLAUDE.md` 和擴充功能（代理、指令、技能和外掛），但不共用對話記錄。如果想在不同帳號之間接續對話，請把對話記錄加進群組：

```sh
ccam group set default --add history
```

在變更任何東西之前，ccam 會先列出它要為每個帳號移動哪些內容。詳情請參閱[在帳號之間共用](/features/share)。

## 7. 查看用量，達到限制時繼續工作

```sh
ccam usage
ccam next --continue
```

`ccam usage` 會顯示每個帳號的 5 小時用量和每週用量（[所有帳號的用量](/features/usage)）。某個帳號達到限制時，`ccam next --continue` 會用下一個帳號開啟同一段對話；在 Claude Code 裡，`/ccam:switch` 也能做到同樣的事（[達到限制時繼續工作](/features/next)）。在 Linux 和 macOS 上，[自動切換](/features/auto-switch)可以替你完成切換。遇到長時間的任務，Claude 也能用 [`ccam agent`](/features/agent) 把其中幾部分交給你的其他帳號。

## 已經在使用 ~/.claude？

直接登錄這個資料夾，不必重新登入：

```sh
ccam import
```

資料夾會留在原處，直接執行 `claude` 也和以前一樣。
