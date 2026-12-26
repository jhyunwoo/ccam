---
title: "安裝 ccam"
metaTitle: "在 Linux、macOS 和 Windows 上安裝 ccam"
description: "在 Linux、macOS 或 Windows 上用一行指令、Homebrew、.deb 或 go install 安裝 ccam，之後用 ccam update 更新。請先安裝 Claude Code。"
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

ccam 會替你啟動 Claude Code，所以請先安裝 [Claude Code](https://docs.claude.com/en/docs/claude-code/overview)，並確認 `claude --version` 能正常執行。

在 Linux 或 macOS 的終端機中執行：

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

這個腳本會下載適合你系統的發行版本、驗證 SHA-256 總和檢查碼，再把 `ccam` 放進 `~/.local/bin`。ccam 之後也會把你選定的快捷指令（例如 `ccwork`）建立在這裡。如果這個資料夾不在 `PATH` 中，腳本會印出需要加進 `~/.bashrc` 或 `~/.zshrc` 的那一行。

在 Windows 上，請在 PowerShell 中執行：

```powershell
irm https://ccam.dev/install.ps1 | iex
```

腳本會下載 `ccam_windows_<arch>.zip`、驗證 SHA-256 總和檢查碼，再把 `ccam.exe` 放進 `%USERPROFILE%\.local\bin`，也就是 Claude Code 安裝程式放置 `claude.exe` 的資料夾。如果這個資料夾還不在使用者的 `PATH` 中，腳本會把它加進去，`%USERPROFILE%\bin` 這類既有項目則維持原樣。完成後請開啟新的終端機。

## 支援的系統

- x86-64 和 ARM64 上的 Linux：Ubuntu、Debian、Fedora、Arch、Alpine 及其他發行版。執行檔採靜態連結，沒有任何相依套件。
- 搭載 Apple 晶片或 Intel 處理器的 macOS。
- x86-64 和 ARM64 上的 Windows 10 和 11，可在 PowerShell、Windows 終端機或 Git Bash 中使用：
  - 共用資料夾不需要開發人員模式。
  - 共用檔案（`settings.json`、`CLAUDE.md`、`history.jsonl`）需要開發人員模式（設定 > 系統 > 開發人員專用），因為 Windows 只允許在這個模式下或由系統管理員建立指向檔案的連結；請參閱 [Windows 上的共用](/features/share#on-windows)。
  - 沒有開發人員模式時，第一次執行 `ccam add` 建立的 `default` 群組只會共用 MCP 伺服器和擴充功能，ccam 也會說明開啟開發人員模式後如何加入其餘項目。
- 在 WSL 中，ccam 的運作方式和在其他 Linux 系統上相同。

## 其他安裝方式

**Homebrew。** 在 macOS 和 Linux 上：

```sh
brew install jhyunwoo/tap/ccam
```

`ccwork` 這類快捷指令仍然會建立在 `~/.local/bin` 中，所以這個資料夾必須在你的 `PATH` 中。執行 `brew upgrade` 之後，它們照樣能用。

**Debian 和 Ubuntu 套件。** 從[發行版本頁面](https://github.com/jhyunwoo/ccam/releases)下載 `ccam_<version>_linux_amd64.deb` 並安裝：

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

這個套件會安裝 `/usr/bin/ccam`。

**從原始碼安裝。** 需要 Go 1.26 或更新版本：

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

安裝發行標籤（`@latest` 或 `@vX.Y.Z`）時，ccam 會顯示該版本號，`ccam update` 和儀表板的更新提示也都能使用。如果建置的是 `@main`，或是標籤之後還有其他提交的本機簽出，版本會顯示為 `dev`，這時除非加上 `--version`，否則 `ccam update` 不會更新它。

**指定版本。** 設定 `CCAM_VERSION`：

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## Shell 自動補齊

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

自動補齊涵蓋所有 `ccam` 指令和選項，帳號名稱也包括在內。

## Claude Code 外掛

想充分發揮 ccam 的功能，請安裝 ccam 外掛：達到用量限制時的通知和上限記錄、`/ccam:switch`、[自動切換](/features/auto-switch)，以及讓 Claude 使用 [`ccam agent`](/features/agent)，都要靠這個外掛。它也會教 Claude Code 自己使用 ccam：查看哪個帳號還有額度、用 `ccam pick` 在不同帳號上啟動平行的 `claude -p` 工作程序，以及用 `ccam ext` 說明為什麼少了某個技能或 MCP 伺服器。請在 Claude Code 中安裝：

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

外掛會加入：

- 一個技能：會建議登入或移動檔案的指令，但從不自己執行；
- `/ccam:usage`、`/ccam:ext` 和 `/ccam:switch` 這幾個指令；
- 技能 `/ccam:agent-driven-development`：它會透過 [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts) 執行計畫中的各項任務和審查，讓計畫的用量落在你的其他帳號上（如果已經安裝外掛，請[更新外掛](/docs/skills#3-update-or-remove)）；
- 兩個 hook（[詳細說明](/features/next#inside-claude-code)）。第一個會在工作階段因用量限制而停止時顯示終端機通知；在 Linux 和 macOS 上開啟 [`auto_switch`](/features/auto-switch) 時，ccam 接著會把工作階段移到另一個還有額度的帳號。第二個讓 `/ccam:switch [account]` 能把對話交給另一個帳號。

這些 hook 會執行 `ccam`，所以 ccam 必須位於 Claude Code 看得到的 `PATH` 中。外掛只需安裝一次：透過群組共用擴充功能和 `settings.json` 的帳號（`default` 群組就是如此）都會載入它。`ccam ext` 會列出哪些帳號載入了外掛。

[技能與外掛](/docs/skills)說明每個技能和指令：它做什麼、什麼時候用，以及要對 Claude 說什麼。

## 代理窗格

`ccam-agents` 外掛會在對話旁加入一個窗格，以一棵樹依啟動順序顯示替這個工作階段工作的是誰。第一行是主工作階段：[`ccam agent`](/features/agent#watching-agents) 執行指定帳號後會顯示它的帳號，以及 `working` 或 `idle`，後面是依狀態統計的執行次數。下面是這個工作階段啟動的 `ccam agent` 執行，以及 Claude Code 自己的子代理（Agent 工具）；每一列都有狀態（執行中是旋轉動畫，之後是 `✓` 完成、`✗` 失敗、`■` 已停止）、ccam 代理的帳號、已執行多久，以及它的任務。接續另一次執行的執行（在用量限制時改以另一個帳號繼續，或透過 `--resume`）會掛在它所接續的那次執行下面。在限制時繼續下去的那次執行會顯示 `↪`，它的接續執行標題為 `after limit`，並附上新的帳號；用 resume 接續的則標上 `↻`。窗格夠寬時，每一列還有一條位於共同時間軸上的時間條。已完成的執行多過列數時，最舊的會收合成 `… <n> earlier finished`。只要有任何一種執行在進行，狀態列就會顯示 `ccam: <n> agent(s) running`。請在 Claude Code 中安裝：

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

它需要支援 mod 的 Claude Code 版本（以 2.1.336 測試過），而且 `ccam` 必須位於 `PATH` 中；如果 ccam 的版本較舊，窗格會顯示 `This needs a newer ccam: run ccam update.`，`PATH` 中找不到 `ccam` 時則會顯示 `ccam was not found on the PATH.`。窗格只會在這個工作階段的第一次執行（兩種執行都算）啟動時自動開啟一次，而且只有在終端機寬度至少 144 欄時才會開啟。不論寬度多少，都可以用 `/ccam-agents` 開啟。窗格只會顯示這個工作階段的執行：如果工作階段像 [`auto_switch`](/features/auto-switch) 和接力那樣移到另一個行程，它的代理就不會出現，teammate 和工作流程代理也不會出現。Claude Code 子代理的那一列會一直保留到 Claude Code 行程結束，所以 `/clear` 之後仍在，重新啟動 Claude Code 後才會消失。

## 確認安裝

```sh
ccam version
ccam doctor
```

`ccam doctor` 會確認找得到 Claude Code，以及每個帳號資料夾、連結和登入資訊都沒有問題。接下來請繼續[初次設定](/docs/quick-start)。

## 更新

```sh
ccam update --check
ccam update
```

`ccam update --check` 只會告訴你有沒有較新的發行版本。`ccam update` 會下載適合你系統的發行版本，用該版本的 `checksums.txt` 驗證 SHA-256 總和檢查碼，然後一次替換掉 `ccam` 檔案。總和檢查碼不符時，什麼都不會變更。`ccwork` 這類快捷指令是指向 ccam 的連結，所以會立刻執行新版本。

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

儀表板（在終端機中不加參數執行 `ccam`）每次開啟時也會檢查有沒有新的發行版本，有的話就會提示你更新：按 `U` 再確認即可。其他指令都不會檢查更新，ccam 也絕不會不經詢問就自行更新。要安裝特定的發行版本（包括較舊的版本），請加上 `--version`。`ccam --dry-run update` 會顯示要下載和替換的內容，但不會做任何變更。

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

重新執行安裝腳本，也會更新 `~/.local/bin` 中的 ccam。如果你是用 `go install` 從發行標籤建置 ccam，可以執行 `ccam update`，或再執行一次同樣的 `go install` 指令。

**Windows。** `ccam update` 會下載 Windows 版的 `.zip`。Windows 無法替換執行中的程式，所以舊的執行檔會改名為 `ccam.exe.old`，等下次更新時再刪除；如果還有工作階段在執行更早的 `ccam.exe.old`，名稱則會是 `ccam.exe.old-<time>`。以永久連結建立的快捷指令會緊接著更新。再次執行 `install.ps1` 也是同樣的做法，即使還有 Claude Code 工作階段在執行舊的執行檔也沒關係；更新以永久連結建立的快捷指令時，它會印出 `OK 2 shortcuts now run the new ccam`。

**Homebrew。** 由 Homebrew 安裝的 ccam，`ccam update` 不會更新，而是交給 Homebrew 處理。用以下指令更新：

```sh
brew upgrade ccam
```

**Debian 和 Ubuntu 套件。** `ccam update` 不會替換由 apt 安裝的 `/usr/bin/ccam`，而是改為印出以下步驟：從[發行版本頁面](https://github.com/jhyunwoo/ccam/releases)下載新的 `ccam_<version>_linux_amd64.deb`，直接覆蓋舊版安裝：

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## 解除安裝

`ccam uninstall` 會移除 ccam 和它建立的所有東西。它會先列出要移除的項目，再詢問你：

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall` 只會顯示這份清單，不會移除任何東西。不加這個選項時，`ccam uninstall` 會：

- 像 `ccam remove` 一樣移除每個帳號。位於 ccam 資料夾中的帳號會先登出，再連同資料夾一起刪除，裡面的對話記錄和設定也不例外。
- 把你[匯入](/docs/commands)的 `~/.claude` 資料夾留在原處，讓你照樣直接執行 `claude`。如果這個資料夾屬於某個群組，會取回所有共用項目的副本。資料夾中 `settings.json` 的 ccam 狀態列，會換回 ccam 原本包裝的狀態列（如果有的話）。如果資料夾裝了 ccam 外掛，ccam 會印出要在 Claude Code 中執行的 `/plugin uninstall` 指令。
- 刪除快捷指令、`~/.config/ccam`、`~/.local/share/ccam`（包括 ccam 的垃圾桶）和 `~/.local/state/ccam`，最後刪除 `ccam` 指令本身。

只要還有帳號在執行，ccam 就不會解除安裝；請先結束該帳號的 Claude Code 工作階段。由 apt 安裝的 `/usr/bin/ccam` 會保留下來，之後請用 `sudo apt remove ccam` 移除。由 Homebrew 安裝的 ccam 也會保留：用 `brew uninstall ccam` 移除。在 Windows 上，執行中的程式無法刪除自己，所以 `ccam uninstall` 最後會印出刪除 `ccam.exe` 的 `Remove-Item` 指令。
