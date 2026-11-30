---
title: "依資料夾使用帳號"
description: "不指定帳號名稱啟動 Claude Code 時，ccam folder 讓某個資料夾及其下所有資料夾都使用同一個帳號，例如公司的程式碼使用 work。"
updated: 2026-11-29
order: 9
translation: machine
sourceHash: "c3c62f05b28d"
---

`ccam folder` 為資料夾指定帳號，例如公司的程式碼使用 `work`：執行 `ccam folder work ~/code/company` 之後，在 `~/code/company` 或其子資料夾中不指定帳號名稱的任何啟動，都會以 `work` 啟動 Claude Code。在這個資料夾之外，則和以前一樣啟動預設帳號。指定帳號時，不論是用 `ccam personal` 還是 `ccpersonal` 這類快捷指令，一律啟動那個帳號。

## 用法

### 設定資料夾的帳號

```sh
ccam folder work ~/code/company
ccam folder personal
```

`ccam folder work ~/code/company` 讓 `~/code/company` 及其下的每個資料夾都使用 `work`。帳號可以用名稱或編號指定，資料夾可以是相對路徑或絕對路徑；像第二行那樣不指定資料夾時，ccam 會使用目前的資料夾。ccam 儲存資料夾時會先解開其中的符號連結；再次設定同一個資料夾，會取代原本的帳號。加上 `--dry-run` 時，ccam 只印出變更，不會儲存。

```console
$ ccam folder work ~/code/company
✓ /home/me/code/company → work
  ccam without an account name starts work here and in every folder below.
```

### 查看資料夾

```sh
ccam folder
```

不帶參數的 `ccam folder` 會列出已指定帳號的資料夾，接著顯示在目前的資料夾中啟動會使用哪個帳號，以及原因：

```console
$ cd ~/code/company/api && ccam folder
/home/me/code/company → work

Here (/home/me/code/company/api): work, set for /home/me/code/company
```

### 移除資料夾的帳號

```sh
ccam folder --remove ~/code/company
```

`--remove` 只刪除那個資料夾本身的項目；沒有指定資料夾時，則刪除目前資料夾的項目。如果在只是從上層資料夾繼承帳號的子資料夾中執行，ccam 會列出那個上層資料夾，不移除任何東西。

### 在資料夾中啟動 Claude Code

```sh
cd ~/code/company/api && ccam -p "summarise the open issues"
```

在 `~/code/company` 內，這行指令會以 `work` 執行。以下啟動會使用資料夾指定的帳號：

- `ccam -p "…"`，以及其他第一個參數是 Claude Code 選項的啟動
- 不帶名稱的 `ccam run`，以及 `ccam --dry-run`
- `ccam --fallback -p "…"` 的第一次嘗試
- 儀表板，也就是單獨執行的 `ccam`：開啟時游標會停在資料夾指定的帳號上，即使你是透過符號連結進入這個資料夾也一樣

## 運作方式

每個資料夾都是 `~/.config/ccam/config.toml` 中的一個 `[[folder]]` 項目，而每次啟動本來就會讀取這個檔案：

```toml
[[folder]]
path = '/home/me/code/company'
account = 'work'
```

1. `ccam folder` 把資料夾解析成已解開符號連結的絕對路徑，再儲存起來。再次設定同一個資料夾時，會取代它的帳號。
2. 不指定名稱的啟動會查看資料夾項目。沒有任何項目時，會直接採用預設帳號。
3. 否則會以字串比對工作目錄和每個 `path`：只比對資料夾本身或它底下的資料夾，絕不會比對到只是開頭字母相同的資料夾（`/code/company` 不涵蓋 `/code/companyx`）。最深的項目優先，所以 `~/code` 可以是 `personal`，而 `~/code/company` 是 `work`。
4. 只有在工作目錄照原樣比對不到任何項目時，ccam 才會解開它的符號連結，再比對一次。
5. 在 Windows 和 macOS 上，比對時不分大小寫，和這兩個系統的檔案系統通常的做法一致。

除了 `config.toml` 之外不讀取任何檔案，所以在資料夾中啟動不會多花可測量的時間（不論有沒有項目都是 4.0 ms；`hyperfine`，300 次執行）。

## 安全性和特殊情況

- `ccam rename` 會把資料夾項目轉移到新名稱，`ccam remove` 則會刪除已移除帳號的項目。
- 如果項目的帳號已不存在，在那個資料夾中不指定名稱的啟動會停止：`<folder> is set to account "<name>", which does not exist. Change it with ccam folder`。`ccam doctor` 會回報這類項目，以及資料夾已不存在的項目。
- `ccam next` 依輪流順序或用量選擇帳號，不看資料夾。

## 相關內容

- [切換帳號](/features/launch)
- [快捷指令](/features/shortcuts)
- [新增帳號](/features/accounts)
- [指令參考](/docs/commands)
