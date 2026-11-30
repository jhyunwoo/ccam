---
title: "更新 ccam"
description: "ccam update 會在檢查 SHA-256 之後，以最新的 GitHub 發行版本取代 ccam；--check 只回報，--version 則安裝指定的發行版本標籤。"
updated: 2026-11-29
order: 18
translation: machine
sourceHash: "528c176166d9"
---

`ccam update` 會從 GitHub 下載 ccam 的發行版本，用該版本的 `checksums.txt` 驗證，再以一次重新命名取代正在執行的執行檔。如果你是用安裝腳本或壓縮檔安裝 ccam，請用這個指令更新。[儀表板](/features/dashboard)每次開啟時也會向 GitHub 查詢最新的發行版本，並以 `U` 提供更新：按下後會先詢問，再執行同樣的步驟。其他指令絕不連線到 GitHub，所以離線時也一樣能用。

## 用法

### 安裝最新的發行版本

```sh
ccam update
```

`ccam update` 會向 GitHub 查詢最新的發行版本，下載並檢查後取代 ccam：

```console
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.4.0 → 0.5.0 (/home/you/.local/bin/ccam)
```

沒有較新的發行版本時，ccam 會印出 `ccam 0.4.0 is up to date.`，不變更任何東西。

### 檢查是否有較新的發行版本

```sh
ccam update --check
```

`--check` 只會告訴你是否有較新的發行版本，不會下載任何東西：

```console
$ ccam update --check
ccam 0.5.0 is available (you have 0.4.0). Run `ccam update`.
```

### 安裝指定的發行版本

```sh
ccam update --version v0.3.0
```

`--version` 會安裝你指定的發行版本，不論比目前的版本新或舊，所以也可以用來回復舊版。標籤必須是 `vMAJOR.MINOR.PATCH` 的形式，可以帶有預發行版本或組建後綴；開頭的 `v` 可以省略。其他寫法都會失敗，例如 `--version takes a release tag such as v0.3.0, not "1.2"`。如果指定的正是你目前的版本，ccam 會印出 `ccam 0.4.0 is already installed.` 另外，`--check` 和 `--version` 不能一起使用。

### 預覽更新

```sh
ccam --dry-run update
```

加上 `--dry-run` 時，ccam 會查詢最新的標籤（除非 `--version` 已經指定），並對執行檔做同樣的檢查，然後印出它會下載、驗證和取代的內容，但不會真的下載：

```console
$ ccam --dry-run update
Would update ccam 0.4.0 → 0.5.0:
  download  https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
  verify    with https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/checksums.txt
  replace   /home/you/.local/bin/ccam
```

## 運作方式

ccam 會先檢查下載的檔案，才去動已安裝的執行檔，並以一次重新命名完成取代。啟動 Claude Code 時，這些程式碼完全不會執行。

1. ccam 找出正在執行的執行檔，並解開符號連結，取得它的實際路徑。要取代的就是這個實際路徑上的檔案。
2. 沒有 `--version` 時，ccam 會請求 `<releases>/latest` 但不跟隨重新導向，並從 `Location` 標頭（`…/tag/v0.5.0`）讀出標籤。這裡用的是發行版本頁面，而不是 GitHub API，所以不受 API 每小時 60 次請求的限制。查詢會在 10 秒後逾時。
3. ccam 用嚴格的格式檢查標籤。標籤會出現在下載網址和印出的 shell 指令中，所以任何含有 `/`、`%`、空白或 shell 特殊字元的內容都無法通過檢查。接著 ccam 會把它和正在執行的版本比較；預發行版本排在對應的正式版本之前。
4. ccam 判斷自己到底能不能取代這個執行檔（見下文）。
5. ccam 同時下載 `ccam_<os>_<arch>.tar.gz`（在 Windows 上是 `ccam_windows_<arch>.zip`）和 `checksums.txt`，兩者合計有 2 分鐘的時間。每個下載的上限是 256 MB。
6. 做任何其他事之前，壓縮檔的 SHA-256 必須和 `checksums.txt` 中對應的那一行相符。缺少那一行或總和檢查碼不同時，更新會以 `nothing was changed` 停止。
7. ccam 讀取壓縮檔，取出第一個名為 `ccam` 的一般檔案（Windows 的 zip 中則是 `ccam.exe`）。資料夾、連結和其他項目都會略過，執行檔的大小上限同樣是 256 MB。
8. ccam 把新的執行檔寫進執行檔旁邊的暫存檔 `.ccam.tmp*`，套用舊檔案的權限位元，寫入磁碟後，再重新命名覆蓋舊檔案。

環境變數 `CCAM_RELEASES_URL` 可以取代 `https://github.com/jhyunwoo/ccam/releases`，用於鏡像站或測試。它的結構必須相同：`<url>/latest` 會重新導向到 `<url>/tag/<tag>`，檔案則位於 `<url>/download/<tag>/<asset>`。

從查詢標籤到重新命名的完整流程：

<!-- motion:update-pipeline -->

壓縮檔和 `checksums.txt` 會平行下載，總和檢查碼相符之前不會寫入任何東西。重新命名是原子操作，所以就算當機或磁碟已滿，留下的不是舊執行檔就是新執行檔，絕不會只有一半。`~/.local/bin/ccwork` 這類快捷指令是指向 ccam 執行檔的符號連結，所以不必做任何變更，就會執行新版本。

在 Windows 上，執行中程式的檔案無法取代或刪除，只能重新命名。ccam 會把新的執行檔寫入 `ccam.exe.new`，把執行中的 `ccam.exe` 重新命名為 `ccam.exe.old`，再把新檔案重新命名為 `ccam.exe`。如果最後一步失敗，舊的執行檔會改回原來的名稱。下次更新時，會刪除能刪除的 `ccam.exe.old` 檔案；如果還有工作階段在執行先前的 `ccam.exe.old`，執行中的執行檔就會改名為 `ccam.exe.old-<time>`。以永久連結而不是符號連結建立的快捷指令（[快捷指令](/features/shortcuts)），會在之後立刻更新，所以也會執行新版本；這包括 ccam 為任何較舊版本 ccam 建立的永久連結，而不只是剛被取代的那個執行檔。

### 由套件管理的安裝

從 `.deb` 安裝的 ccam 歸 apt 管理，如果繞過 apt 取代它，套件資料庫就會和實際檔案不一致。下載之前，ccam 會先檢查執行檔歸誰管理：

<!-- motion:update-managed -->

1. 位於 `/usr/bin`、`/bin`、`/usr/sbin` 或 `/sbin` 的執行檔，一律視為由套件管理。
2. 在其他位置時，如果已安裝 `dpkg`，而且 `dpkg -S <path>` 執行成功，也視為由套件管理。
3. 否則 ccam 會在執行檔旁邊建立再刪除一個暫存檔 `.ccam-update-*`，確認自己能在那裡寫入。

如果執行檔由套件管理，ccam 會停止，並印出 apt 的更新步驟：

```console
$ ccam update
ccam: /usr/bin/ccam was installed by a package, so `ccam update` leaves it alone.
To update the .deb, download ccam_0.5.0_linux_amd64.deb from https://github.com/jhyunwoo/ccam/releases/tag/v0.5.0 and run:
  sudo apt install ./ccam_0.5.0_linux_amd64.deb
Or install a copy in ~/.local/bin with the install script:
  curl -fsSL https://ccam.dev/install.sh | sh
```

在 Linux 以外的系統上，只會印出安裝腳本那一行，在 Windows 上是 `irm https://ccam.dev/install.ps1 | iex`。資料夾無法寫入時，ccam 會建議重新執行安裝腳本，把 ccam 安裝到 `~/.local/bin`。

## 安全性和特殊情況

- 開發版組建的版本會顯示為 `dev`，沒有可以比較的發行版本，所以 `ccam update` 和 `ccam update --check` 會拒絕執行。`ccam update --version vX.Y.Z` 可以把發行版本安裝在它上面。用 `go install` 建置的版本，請參閱[安裝 ccam](/docs/install#other-ways-to-install)。
- 下載失敗、找不到適用於你的平台的檔案，或總和檢查碼不符時，已安裝的執行檔都會維持原樣。
- 不存在的發行版本會以 `there is no release <tag>` 失敗。GitHub 以 HTTP 403 或 429 拒絕時，ccam 會說明這可能是速率限制，並請你稍後再試。
- `--check` 只會讀取。它不會檢查執行檔是否由套件管理，或是否可以寫入。
- 以 `--version` 指定較舊的標籤，就能回復舊版。

## 相關內容

- [安裝 ccam](/docs/install)
- [指令參考](/docs/commands)
- [常見問題](/docs/faq)
