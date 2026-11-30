---
title: "檢查和修復"
description: "用 ccam doctor 檢查共用連結、檔案權限、登入狀態和 Claude Code 版本，再用 ccam doctor --fix 修復可以安全修復的問題。"
updated: 2026-11-29
order: 17
translation: machine
sourceHash: "15b1b632c81d"
---

`ccam doctor` 會檢查 ccam 的安裝狀態：Claude Code 執行檔、每個帳號的資料夾、登入資訊和共用連結、共用的 MCP 伺服器、用量端點，以及你的快捷指令。`ccam doctor --fix` 會在不遺失資料的前提下盡量修復，要取代的檔案會先移到備份資料夾。`ccam <name>` 因為共用連結的問題而停止時、手動還原檔案之後，或是 Claude Code 更新之後，都可以執行它。

## 用法

### 檢查所有項目

```sh
ccam doctor
```

`ccam doctor` 會執行所有檢查，但不做任何變更，也不接受參數。第一行一次標出每個帳號的狀態，讓你還沒細看就知道問題在哪裡。下面每個帳號各有一個方框；不屬於任何帳號的檢查結果（Claude Code、環境變數、外掛、MCP 伺服器、快捷指令、資料夾規則、群組和設定、`auto_switch`）則放在 `General` 方框。方框標題會顯示該帳號最嚴重的標記和問題數量。方框裡每一列代表一個檢查過的項目，固定依序是 `Folder`、`Login`、`Share links`，然後才是其他項目，每列都有標記：`✔` 正常、`ℹ` 資訊、`⚠` 警告、`✘` 錯誤。沒有任何問題的資料夾會顯示 `✔ Folder  OK`。

```console
$ ccam doctor
 ⚠ General   ✘ personal   ⚠ work

 ╭─ ⚠ General · 1 problem ───────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp              │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

`ccam doctor --fix` repairs what it can.
```

在終端機上，方框會配合終端機的寬度，過長的訊息會換行，並使用終端機本身的色彩（設定 `NO_COLOR` 可以關閉）。方框最窄為 29 欄，所以終端機再窄也不會把字切斷。輸出到管線或檔案時沒有色彩，訊息也不會換行或截斷，所以 `ccam doctor | grep settings.json` 能找到完整的一行；這時每個方框都和最長的那一行一樣寬。儀表板的 Health 分頁也顯示相同的方框。

只要還有至少一個 `✘` 沒有修復，結束代碼就是 `1`，否則是 `0`。警告和資訊不會讓執行失敗。沒有加 `--fix` 而執行失敗時，ccam 最後會輸出一行空白和 `` `ccam doctor --fix` repairs what it can. ``。無法載入設定時，同樣以 `1` 結束，並顯示開頭為 `ccam:` 的錯誤。

### 修復可以安全修復的問題

```sh
ccam doctor --fix
```

`--fix` 會執行相同的檢查，接著在不遺失資料的前提下盡量修復：要取代的檔案會先移到備份資料夾，每一種修復都列在[運作方式](#how-it-works)。修復過的檢查結果結尾會加上 `→ fixed`，不再算作問題：

```console
$ ccam doctor --fix
 ✔ General   ✔ personal   ⚠ work

 ╭─ ✔ General ───────────────────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp → fixed      │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✔ personal ──────────────────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700) → fixed        │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600) →   │
 │                fixed                                                      │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link → fixed     │
 │ ℹ              settings.json differed from the group's copy, which it now │
 │                uses; this account's copy is in                            │
 │                /home/me/.local/share/ccam/profiles/personal/.ccam-        │
 │                backup/20261023-212553/settings.json                       │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯
```

### 預覽修復

```sh
ccam --dry-run doctor --fix
```

加上 `--dry-run` 時，ccam 會執行所有檢查，但即使有 `--fix` 也不會修復任何東西。它會印出 `ccam doctor` 的檢查結果，並補充 `--fix` 會把哪些檔案移到一旁保存：

```text
ℹ settings.json differs from the group's copy: --fix would use the group's, and move this account's copy to /home/me/.local/share/ccam/profiles/personal/.ccam-backup/20261023-212543/settings.json
```

## 運作方式

檢查依固定順序執行，結果按帳號顯示在各自的方框中。ccam 會載入 `~/.config/ccam/config.toml` 並執行檢查；每個檢查結果都標明所屬的帳號和檢查的項目，ccam 再依此把結果分到各個方框。試執行時，即使加了 `--fix` 也不會修復任何東西。

<!-- motion:doctor-checks -->

中間的區塊會對每個帳號各執行一次。各項檢查和 `--fix` 的處理方式如下：

1. **Claude Code 版本**。用和啟動時相同的方式找出 `claude` 執行檔，並執行 `claude --version`。找不到執行檔、`claude_bin` 不是可執行檔，或 `--version` 執行失敗，都是錯誤。不修復。
2. **環境變數中的憑證**。設定了 `CLAUDE_CODE_OAUTH_TOKEN`、`ANTHROPIC_API_KEY` 或 `ANTHROPIC_AUTH_TOKEN` 時會警告：從那個 shell 啟動的每個帳號都會繼承它，而且 Claude Code 會優先使用它，而不是帳號自己的登入資訊。不修復，請自行取消設定。
3. **資料夾**。帳號資料夾不存在是錯誤，該帳號的其餘檢查也不再進行。權限中有任何 group 或 other 位元時是警告；`--fix` 會執行 `chmod 0700`。匯入的 `~/.claude` 除了旁邊的 `~/.claude.json`，自己還有一個 `.claude.json` 時，會顯示資訊：這時 `ccam main` 和直接執行的 `claude` 會各自保有不同的登入資訊和 MCP 伺服器。Windows 沒有權限位元，所以在 Windows 上會略過這項檢查和下面的 `0600` 檢查；使用者設定檔中的資料夾由它的存取清單保護。
4. **登入檔案**。以 `lstat` 檢查 `.credentials.json`。如果是符號連結就是錯誤，因為每個帳號都必須有自己的權杖；這種情況不修復。權限不是 `0600` 時是警告；`--fix` 會執行 `chmod 0600`。

   接著讀取登入資訊（在 macOS 上會先從鑰匙圈讀取）。沒有登入資訊，或登入檔案裡沒有任何登入資訊時是警告，並提示執行 `ccam login <name>`。更新權杖已過期，或伺服器拒絕後 Claude Code 已清除的登入資訊，會顯示錯誤 `` login expired → `ccam login <name>` ``；存取權杖過期只算資訊，因為 Claude Code 下次啟動時會更新它。存放在 Windows 認證管理員中的登入資訊會顯示為資訊，因為 ccam 無法讀取。有效的登入資訊會顯示這個資料夾目前登入的電子郵件和方案（`login valid (dev@company.com, Claude Team · Acme)`）。以上都不修復；`ccam login --expired` 會替所有需要重新登入的帳號登入。
5. **共用連結**。只用 `lstat` 和 `readlink`，把各項目可以共用的每個路徑拿來和帳號所屬的群組比對。它會回報五種情況：缺少連結、連結指向別處、應該是連結的地方是實際檔案、已改為不共用的項目還留著連結，以及連結正確但指向的群組資料夾不存在（`the group folder it links to is missing (…), so Claude Code cannot save there (ccam doctor --fix makes it)`；啟動時不會檢查這一點）。缺少連結和缺少群組資料夾是警告，其他都是錯誤。

   從群組複製回來的動作如果中途停止，也會回報：`--fix` 會把暫存好的完整副本放回原位；但如果之後某次啟動已經重新建立了這個路徑，它會指出存放完整副本的資料夾，讓你自行處理。較新版本的 ccam 為某個項目新增的路徑（對話記錄的 `file-history/`、`tasks/` 和 `paste-cache/`，設定的 `keybindings.json`），在帳號仍保有自己的副本時只算警告：`is not shared with the group yet (ccam doctor --fix shares it; if the group has its own copy, that one is kept and this one backed up)`。啟動不會因為它們而停止。
6. **未知項目**。列出帳號資料夾最上層中 ccam 不認得的名稱，提示 Claude Code 的資料夾結構可能已經改變。只是資訊。
7. **外掛路徑**。外掛登錄檔（`installed_plugins.json`、`known_marketplaces.json`）存的是絕對路徑。在每個群組的 `plugins/` 中，經過某個帳號資料夾的路徑，會在該帳號移除或改名後失效。`--fix` 會把這些路徑改寫成群組資料夾，以一次原子寫入更新登錄檔。
8. **MCP 伺服器**。每個群組的 `mcp.json` 只載入一次。無法讀取的檔案是錯誤；定義無效的伺服器是警告。直接執行的 `claude` 所用的 `~/.claude.json` 裡，如果有任何帳號都沒載入的伺服器，會顯示警告，並附上能複製它們的 `ccam migrate --mcp` 指令（有多個群組共用 MCP 時會加上 `--group <a|b>`）。群組中只有一個帳號有的伺服器會顯示為資訊，並附上能共用它們的 `ccam mcp import` 指令；其他帳號已登入某些 MCP 伺服器、這個帳號卻還沒登入時，會收到警告，提醒你用 `/mcp` 登入（ccam 絕不複製登入）。不修復。
9. **用量回應格式**。不使用快取，依序以各個帳號向用量端點查詢，直到有一個帳號回應為止，全部共用一個 4 秒的逾時。設定 `usage_source = "claude"` 時，則改為請 Claude Code 替一個帳號查詢。如果回應已經無法解析，會警告 `ccam usage` 將改用狀態列的快取；沒有任何帳號回應時，會以資訊說明（`could not check the usage response format: …`）。這是唯一會用到網路的檢查。
10. **快捷指令**。只在有帳號設定了快捷指令時檢查。`~/.local/bin` 中缺少連結是警告；ccam 建立的快捷指令如果還在執行舊版的 ccam（已被取代或移走的那一個），也是警告（`shortcuts in <bin> that run another ccam (one replaced or moved): …`）。`--fix` 只會建立和更新 ccam 自己建立、並記錄在 `~/.local/state/ccam/shortcuts.json` 中的連結，絕不碰其他檔案。這些連結全部建立成功時，警告結尾才會加上 `→ fixed`；有任何一個無法建立時，會附上原因。快捷指令執行的如果是另一個仍然安裝著的 ccam，它照樣能用，所以 `ccam doctor` 只把它列為資訊；`--fix` 會把它改為指向目前這個 ccam 執行檔。bin 資料夾不在 `PATH` 上時是警告，不修復。
11. **資料夾規則**。只在有 [`ccam folder`](/features/folder) 項目時檢查。項目指定的帳號不存在是錯誤，項目的資料夾已經不在是警告。兩者都不修復，因為刪除項目會改變在那裡啟動的帳號。
12. **群組和設定**。以下情況都是警告：群組成員不是帳號、帳號名稱後來變成了 ccam 的指令（用 `ccam run <name>` 啟動，或為它改名）、未知的 `theme` 或 `usage_source`，以及 `config.toml` 中 ccam 不會讀取的行。最後一種通常是設定寫在 `[[group]]`、`[[profile]]` 或 `[[folder]]` 表格下方，結果變成該表格的一部分（`config.toml line 43: relay is read as part of the [profile.login] table above it; settings for all accounts go above the first [[group]], [[profile]] or [[folder]]`）；修正之前，會變更設定的指令都會拒絕執行。不修復。
13. **登入身分**。從每個資料夾的 `.claude.json` 讀出它目前以哪個帳號登入。資料夾現在登入的帳號和 `ccam login` 記錄的不同時（例如在工作階段中執行過 `/login`），是警告；沒有登入記錄的帳號（例如匯入的帳號，或由舊版 ccam 建立的帳號）則改用記錄的電子郵件比對。資料夾和另一個資料夾登入同一個 Claude 帳號時也是警告，因為兩者會共用用量限制。資料夾和另一個資料夾持有同一個登入權杖（也就是複製來的資料夾，直接執行的 `claude` 所用的 `~/.claude` 也算）是錯誤，因為誰先更新權杖，另一方就會被登出；請執行 `ccam login <name>`，讓它有自己的登入資訊。不修復。
14. **`auto_switch`**。只在 `auto_switch = true` 時檢查。`General` 方框會有一則資訊，說明 `auto_switch` 的作用，並連到[它的說明](/features/auto-switch)。帳號中每有一種含席位的方案（Claude Team、Claude Enterprise），就會有一行列出這些帳號，說明 `auto_switch` 會在同一個組織的席位之間移動工作階段，引用 Anthropic 的席位規則並附上說明中心的連結，然後把決定權留給你。Claude Code 早於 2.1.214 的版本不會把自己的行程（`CLAUDE_PID`）告訴 hook，任何工作階段都無法移動，所以同一個方框也會對此顯示警告。

    沒有安裝 ccam 外掛或已停用外掛的帳號，會在自己的方框收到警告，並附上在 Claude Code 中修正的指令：`auto_switch is on, but work does not have the ccam plugin, so its sessions are not moved. In Claude Code as work: /plugin install ccam --marketplace jhyunwoo/ccam`（或 `/plugin enable ccam@ccam`）。API 金鑰帳號不列入檢查。在 Windows 上只會有一行：`auto_switch is ignored on Windows; with relay = true, /ccam:switch followed by /exit still moves a conversation to another account.` 不修復。

檢查帳號之前，如果有中途停止的**群組變更**，`General` 方框會顯示錯誤：``the last group change stopped halfway (ccam doctor --fix finishes it; noted in ~/.local/state/ccam/group-change.json)``。`--fix` 會依原本規劃的順序、沿用當時對衝突的回答把它完成。在完成之前，其他群組變更、重新命名或移除都不會開始，ccam 也只會替相關的帳號補上缺少的連結。如果無法完成，錯誤訊息會說明：刪除那個檔案就等於放棄其餘的變更。

`ccam --dry-run doctor --fix` 會顯示完成的順序（`--fix finishes it in its order (b, a, c), with the answers given to its conflicts`），以及每個帳號的部分會把哪些檔案移到一旁保存。另一個 ccam 行程正在進行的群組變更會顯示為資訊；在它進行期間，`--fix` 不會修復任何共用連結（`its share links are not repaired while another ccam changes the groups; …`）。`--fix` 修復時會持有 `~/.local/state/ccam/group-change.lock`，完成變更後會重新讀取 `config.toml`。

### 修復共用連結

啟動流程會當場補上缺少的連結，但遇到任何可能遺失資料的情況就會停下，並提示你使用這個指令：

```console
$ ccam work
ccam: stopped because of share link problems:
  /home/me/.local/share/ccam/profiles/work/CLAUDE.md: set to shared but is a real file, not a link
Repair them with `ccam doctor --fix`, then run again
```

遇到任何共用連結的問題，`--fix` 都會重新規劃該帳號的共用：把目前的設定同時當作舊狀態和新狀態，再執行這份計畫。ccam 會根據磁碟上的實際內容推導出每個步驟，得到的計畫和 `ccam group` 變更時相同，所以修復遵循的規則和加入群組時一樣。

<!-- motion:doctor-repair -->

這個例子裡的 `settings.json` 是實際檔案。因為群組已經有內容不同的 `settings.json`，衝突會採用預設選擇 `keep group`，保留群組的副本。帳號的檔案會移到帳號資料夾內的 `.ccam-backup/<time>/settings.json`，ccam 再把這個路徑連結到群組。`--fix` 會說明這件事：`settings.json differed from the group's copy, which it now uses; this account's copy is in …`。其他情況：

- 群組還沒有副本時，帳號的檔案會移進群組，成為群組的第一份內容。
- 如果是資料夾，群組沒有的檔案會移進群組。和群組副本完全相同的檔案會刪除，內容不同的則移到備份，並在註記中列出（`projects: 1 file differs from the group's copy (-w/memory/MEMORY.md); the group's is kept, the account's stays in …`）。
- 缺少的群組資料夾會先建立。
- `history.jsonl` 預設採用 `merge by line`：先放群組的各行，再接上你新增的各行。群組原本的副本會保存在 `.ccam-backup/<time>/group/`。
- 指向其他群組的連結會換掉。指向 ccam 以外資料夾的連結會移到備份；如果群組是空的，就以它的內容作為群組的初始內容。
- 已改為不共用的項目所留下的連結會移除，帳號會得到一份群組內容的副本。

除了移除連結，以及刪除和群組副本完全相同的檔案之外，每個步驟都是把資料移進群組或備份資料夾，不會遺失任何東西。

## 安全性和特殊情況

- 單純執行 `ccam doctor` 絕不會變更任何東西。在腳本中想確保不做變更，請把 `--dry-run` 和 `--fix` 一起使用。
- 對正在執行的帳號（不論 Claude Code 是怎麼啟動的），`doctor --fix` 只會建立缺少的連結和群組資料夾，不會遺失任何東西。如果還有其他問題，它會加上 `` is running; quit Claude Code there, then run `ccam doctor --fix` again to repair the rest ``，因為工作階段會持續寫入修復時要搬移的檔案。
- 共用修復失敗時，ccam 會對該帳號回報 `could not repair share links: <error>`，並略過它的未知項目檢查。其他帳號仍會照常檢查。
- `ccam group` 變更中途失敗時，新的群組設定已經儲存，這次變更也記錄在 `~/.local/state/ccam/group-change.json`；ccam 會請你用 `ccam doctor --fix` 完成，它會執行其餘的步驟，包括 MCP 的部分。
- 符號連結形式的 `.credentials.json`、過期的登入資訊和環境變數中的憑證只會回報，絕不會更動。
- 外掛登錄檔的改寫以原子方式寫入，但不會複製到 `.ccam-backup/`。

## 相關內容

- [在帳號之間共用](/features/share)
- [複製現有的設定](/features/migrate)
- [指令參考](/docs/commands)
