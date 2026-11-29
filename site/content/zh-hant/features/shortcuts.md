---
title: "快捷指令"
description: "用 ccam shortcut 為帳號建立 ccwork 這類專屬指令，並用 ccam shims install 重新建立 ~/.local/bin 中的連結。"
updated: 2026-11-29
order: 8
translation: machine
sourceHash: "c0028a6ba8c7"
---

快捷指令是你自己命名、以某個帳號啟動 Claude Code 的指令：`ccwork --resume` 和 `ccam work --resume` 的效果相同。它是 `~/.local/bin` 中指向 ccam 的連結，所以在 bash、zsh、腳本，以及任何從 `PATH` 執行程式的地方都能使用。快捷指令是選用的，為常用的帳號建立一個即可。

## 用法

### 建立快捷指令

```sh
ccam shortcut work ccwork
ccam shortcut 2 ccside
ccam add side --shortcut ccside
```

`ccam shortcut work ccwork` 會建立 `ccwork` 指令，以 `work` 啟動 Claude Code；`ccam shortcut 2 ccside` 則為編號 2 的帳號做同樣的事。新增帳號時，`--shortcut` 會在同一個步驟中建立它的快捷指令：

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

一個帳號最多只有一個快捷指令，以 `shortcut` 儲存在 `~/.config/ccam/config.toml` 中。`ccam add` 設定精靈會詢問 `Create a shortcut command for <name>? [y/N]`，接著詢問 `Shortcut name [cc<name>]:`。不透過精靈時，`ccam add` 只有加上 `--shortcut` 才會建立快捷指令。`ccam list` 會顯示每個帳號的快捷指令，沒有時顯示 `-`。

名稱規則，依以下順序檢查：

- 1 到 64 個字元，可使用 `a-z`、`0-9`、`.`、`-` 和 `_`，並以字母或數字開頭；
- 不能是 `ccam`、`claude`，或 `run`、`usage` 這類 ccam 指令；
- 不能是其他帳號的快捷指令；
- 不能是 `~/.local/bin` 中已存在的檔案，除非它是 ccam 建立的連結（例如這個帳號自己的快捷指令）；
- 不能和 `PATH` 上其他執行檔同名。

載入 `config.toml` 時也會用同樣的規則檢查。如果你手動編輯快捷指令，讓它不符合格式、變成 `claude` 或 `ccam`，或同時指定給兩個帳號，在你修正之前，每個指令都會失敗，並在訊息中指出是哪個帳號。

加上 `--dry-run` 時，`ccam shortcut` 會檢查名稱並印出 `Would set the shortcut of work to ccwork.`，但不儲存，也不建立任何連結。

### 查看、重新命名和移除快捷指令

```sh
ccam shortcut work
ccam shortcut work ccw
ccam shortcut work --remove
```

`ccam shortcut work` 不指定指令名稱時，會顯示這個帳號的快捷指令。指定新的指令名稱就會重新命名快捷指令：ccam 會刪除舊的連結，再建立新的連結。`--remove` 會刪除快捷指令及其連結。加上 `--dry-run` 時，移除只會印出 `Would remove ccwork, the shortcut of work.`，不變更任何東西。

```console
$ ccam shortcut work ccw
✓ shortcut for work: ccw (was ccwork)
$ ccam shortcut work --remove
✓ ccw removed; work has no shortcut now
$ ccam shortcut work
work: none (add one with `ccam shortcut work ccwork`)
```

同時指定指令名稱和 `--remove` 會以 `give a command or --remove, not both` 停止。設定帳號已有的名稱時，會印出 `work: ccwork (unchanged)`，連結不存在時則會重新建立。

### 使用快捷指令

```sh
ccwork -p "summarise" --output-format json
```

快捷指令會把所有參數傳給 Claude Code，就像 `ccam <name>` 傳遞名稱後面的參數一樣。`--dry-run` 和 `--help` 也包括在內：若要預覽啟動，請使用 `ccam --dry-run work`。

### 重新建立連結

```sh
ccam shims install
```

`ccam shims install` 會建立所有缺少的快捷指令連結，並把過時的連結改為指向你用來執行它的 ccam 執行檔，例如在你移動過 ccam 之後。某個快捷指令的位置被檔案占用時，不會影響其他快捷指令。這個指令不接受參數，並會以 `` ccam: --dry-run is not supported by `ccam shims install`; nothing was changed `` 拒絕 `--dry-run`。

## 運作方式

儲存快捷指令名稱之前，ccam 會拿它和 bin 資料夾以及 `PATH` 上的其他每個資料夾比對：

<!-- motion:shortcuts-check -->

名稱會依序通過各項檢查。每項檢查旁邊列出一個它會拒絕的名稱：`Work` 不符合格式，`run` 是 ccam 指令，`ccside` 屬於另一個帳號，`ccfile` 是 `~/.local/bin` 中已存在的檔案，`git` 則會遮蔽 `/usr/bin/git`。只有通過所有檢查的名稱，才會儲存並建立連結。

1. ccam 先把名稱和 `^[a-z0-9][a-z0-9._-]{0,63}$` 比對，再和 ccam 自己的指令名稱以及其他帳號的快捷指令比對。接著查看 `~/.local/bin/<name>`；在 `PATH` 上的其他每個資料夾中，只要有同名、但不是指向 ccam 連結的執行檔，就拒絕這個名稱。
2. ccam 透過暫存檔、`fsync` 和 `rename` 儲存 `config.toml`。
3. ccam 刪除舊快捷指令的連結，但只在它是指向 ccam 的連結時才刪除。
4. ccam 依名稱順序走訪每個已設定的快捷指令，為缺少連結的快捷指令建立連結，也就是指向 ccam 執行檔實際路徑的符號連結。某個快捷指令的位置被檔案占用時，不會影響其他快捷指令；錯誤訊息會逐一列出。

ccam 會把它建立的每個連結，以及每個連結所執行的執行檔，記錄在 `~/.local/state/ccam/shortcuts.json`。連結指向 ccam 的路徑，或連結和 ccam 路徑解析到同一個檔案時，就算是 ccam 自己的連結。已記錄的連結如果執行的執行檔後來移走或換掉了（ccam 執行檔移到其他資料夾、重新安裝），就算是過時的連結，ccam 會把它改為指向目前這個 ccam 執行檔。指向另一份已安裝 ccam 的已記錄連結則維持原狀。每次移除和覆寫前的檢查都會經過這些測試，所以 ccam 不會動到不是它建立的檔案，例如你自己的 ccam 副本，或你自己建立的連結。

執行快捷指令時，ccam 唯一需要的就是你輸入的名稱：

<!-- motion:shortcuts-link -->

shell 在 `PATH` 上找到 `ccwork`，核心跟隨連結啟動 ccam 執行檔，而啟動時的名稱（`argv[0]`）仍然是 `ccwork`。以 `ccam` 以外的任何名稱啟動時，ccam 會載入一次 `config.toml`，找出 `shortcut` 正是這個名稱的帳號。接著沿用已載入的設定，執行和 [`ccam <name>`](/features/launch) 相同的步驟，並把你的參數原封不動地傳給 `claude`。

為什麼用符號連結，而不是 shell 別名或包裝腳本？符號連結在每種 shell 和腳本中都能運作，不必多啟動一個 shell（那會多花大約 1 到 2 ms），啟動時也仍然只讀取一個檔案。`scripts/perf-check.sh` 會用 `hyperfine` 測量快捷指令，標準和 `ccam <name>` 一樣是 10 ms（p95）。

### 在 Windows 上

快捷指令是 `%USERPROFILE%\.local\bin` 中的 `ccwork.exe`，ccam 查詢前會去掉 `.exe`（不分大小寫），所以 `ccwork`、`ccwork.exe` 和 `CCWORK.EXE` 都會啟動 `work`。ccam 會先建立符號連結，而 Windows 只在開發人員模式下或對系統管理員允許這麼做。沒有這項權限時，ccam 會改為建立永久連結（hard link），也就是同一個 `ccam.exe` 檔案的第二個名稱，不需要任何權限。永久連結和 `ccam.exe` 是同一個檔案時，就算是 ccam 自己的連結。

永久連結一律執行建立時所指的那個檔案，所以 `ccam update` 用新檔案取代 `ccam.exe` 時，會更新每個以永久連結建立的快捷指令，並印出 `✓ shortcut ccwork renewed`。再次執行 `install.ps1` 也會透過 `ccam shims install` 做同樣的事（`OK 2 shortcuts now run the new ccam`）；如果某個快捷指令是較舊版本 ccam 的副本，`ccam shims install` 和 `ccam doctor --fix` 也會這麼做。名稱檢查會在其他 `PATH` 資料夾中，以 `PATHEXT` 裡的每個副檔名（`.exe`、`.cmd` 等）尋找 `<name>`。

請在 shell（PowerShell、cmd.exe、Git Bash）中輸入快捷指令。從檔案總管、「執行」對話方塊或 `Start-Process` 開啟的符號連結，會以單純的 `ccam` 啟動，開啟的是儀表板，而不是那個帳號。

## 安全性和特殊情況

- **沒有帳號認領的連結。** 如果 `~/.local/bin` 中某個指向 ccam 的連結名稱沒有任何帳號使用（例如你手動編輯了 `config.toml` 中的 `shortcut` 之後），ccam 不會改用預設帳號，而是以 `` ccam: ccold is not the shortcut of any account (see `ccam list`, `ccam shortcut`) `` 停止。請用 `ccam shortcut` 重新設定名稱，或刪除這個連結。
- **已存在的檔案。** ccam 絕不取代不是它建立的檔案。`ccam shims install` 會回報 `<path> already exists and is not a ccam link, so it was left alone`，並照樣建立其他連結。這時 `ccam add` 和 `ccam import` 會印出 `shortcut: ccwork (not created; see above)`。
- **移動過的 ccam 執行檔。** 如果你移動了 ccam 執行檔，ccam 建立的連結會指向已不存在的路徑。`ccam shims install`（或 `ccam doctor --fix`）會把這些連結改為指向你用來執行它的 ccam 執行檔。
- **重新命名和移除。** `ccam rename` 會保留快捷指令的名稱，連結也繼續有效，因為它指向 ccam，而 ccam 會在 `config.toml` 中查詢這個名稱。`ccam remove` 會刪除帳號的連結。`ccam shortcut <account> <new>` 會先刪除舊連結，再建立新連結。
- **PATH。** ccam 建立連結時，如果 `~/.local/bin` 不在你的 `PATH` 上，它會印出 `Note: /home/me/.local/bin is not in PATH. Add it to ~/.bashrc or ~/.zshrc:`，後面接著要加入的 `export PATH=...` 那一行。在 Windows 上，則改為印出把該資料夾加到使用者 `PATH` 的 PowerShell 指令。
- **事後檢查。** `ccam doctor` 會回報 `missing shortcuts in /home/me/.local/bin: ccwork`，以及執行較舊版本 ccam 的快捷指令，並在該資料夾不在 `PATH` 上時發出警告。`ccam doctor --fix` 會建立缺少的連結、更新過時的連結，而且只對它建立的連結顯示 `→ fixed`。如果快捷指令執行的是另一份仍然安裝著的 ccam，它照樣能用，所以 `ccam doctor` 只把它列為資訊；`ccam doctor --fix` 會把它改為指向你用來執行它的 ccam 執行檔，`ccam add` 和 `ccam import` 則會顯示 ``shortcut: ccwork (runs another ccam, <path>; `ccam doctor --fix` points it at this one)``。

## 相關內容

- [切換帳號](/features/launch)
- [新增帳號](/features/accounts)
- [指令參考](/docs/commands#shortcuts)
- [安裝 ccam](/docs/install)
