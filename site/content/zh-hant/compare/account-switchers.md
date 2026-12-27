---
title: "ccam 與其他 Claude Code 帳號切換工具"
description: "ccam 與 Paradev、claude-swap、CCS、clausona、clauth、CAAM、cux 等 Claude Code 帳號切換工具的比較：功能、價格、速度和適用情境。"
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "3ca94f6b28a7"
---

切換 Claude Code 帳號的工具，大致分成兩種做法。多數工具在唯一的 `~/.claude` 資料夾裡替換登入資訊，所以同一時間只有一個帳號在使用。另一些工具（ccam 也是其中之一）則用 `CLAUDE_CONFIG_DIR` 給每個帳號一個獨立的資料夾，所以每個帳號都保持登入，也能同時執行好幾個。ccam 還提供共用的設定和 MCP 伺服器，並能在另一個帳號的資料夾接續對話。Paradev 是用來執行多個程式設計代理的桌面 App，帳號切換只是它的功能之一。

簡單來說：如果你在終端機中使用多個帳號的 Claude Code，而且希望免費、不必註冊，預設也不要有任何東西在旁邊執行，ccam 最適合。如果你想用一個 App 管理 Claude Code、Codex 和其他代理，Paradev 比較合適。如果希望執行中的工作階段在達到限制之前就換帳號，則適合替換登入資訊的工具。詳細說明請見[哪一種適合你？](#which-one-fits)

## 替換單一登入資訊，還是使用獨立的資料夾？

**替換登入資訊**只會有一套設定、MCP 伺服器和對話記錄，因為只有一個資料夾。切換很快，執行中的工作階段也能改用新的登入資訊，不過較新版本的 Claude Code 可能會讓該工作階段先暫停，等你確認更換帳號後才繼續。但同一時間只有一個帳號在使用，而且所有終端機和編輯器都會一起切換。

為了替換，工具會保存其他每個帳號的登入資訊副本，切換時再寫回原位。Claude Code 每次更新登入時，都會換掉其中的更新權杖，所以每份保存的副本都必須和執行中的工作階段保持同步。這些專案最常修正的問題裡，就包括切換後帳號被登出，或必須重新 `/login`。

**獨立的資料夾**是 [Claude Code 文件介紹的做法](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts)。每個帳號都保持登入，你可以讓工作和個人的工作階段同時執行。每份登入資訊都留在各自的資料夾，由 Claude Code 照常更新。代價是每個資料夾一開始都有各自的設定、MCP 伺服器和對話記錄，除非有工具幫你共用。

## 各工具比較

以下資訊取自各專案自己的文件和原始碼，日期為 2026-12-26。為了撰寫本頁，沒有安裝或執行其他任何工具。

| 工具 | 做法 | 同時使用多個帳號 | 5 小時和每週用量 | 達到限制時 | 平台 |
| --- | --- | --- | --- | --- | --- |
| ccam | 獨立的資料夾 | 是 | 是，`ccam usage` | 搭配 ccam 外掛時顯示桌面通知；`ccam next --auto --continue` 會把對話移到剩餘額度最多的帳號，不論是否共用對話記錄；`/ccam:switch` 會把對話交給你指定的帳號或下一個帳號；選用的 `auto_switch`（Linux、macOS）會自動移動；`ccam --fallback` 會重新執行 `-p` 工作；`ccam pick` 把工作程序分散到各帳號 | Linux、macOS、Windows |
| [Paradev](https://paradev.com) | 桌面 App；每個帳號一個資料夾，或把登入資訊存放在 Paradev 的路由 | 是 | 是，在 App 中 | Local 帳號：新的代理會從你排定的順序中第一個還有額度的帳號啟動，已停止的聊天中則由你選擇 **Switch account**；Managed 帳號：由它的路由依序嘗試 | macOS；Linux（實驗性） |
| [claude-swap](https://github.com/realiti4/claude-swap) | 替換登入資訊；用 `cswap run` 時是獨立的資料夾 | 是，用 `cswap run` 時 | 是 | `cswap auto` 在達到門檻時切換登入資訊（預設 90%）；執行中的工作階段在你確認後繼續，關閉這項確認則不會詢問 | Linux、macOS、Windows |
| [CCS](https://github.com/kaitranntt/ccs) | 獨立的資料夾；帳號池使用本機 proxy | 是 | 部分支援：它的 macOS 選單列 App；proxy 帳號另有指令和網頁儀表板 | 加入 proxy 的帳號會互相接手；有自己資料夾的帳號則不會 | Linux、macOS、Windows |
| [clausona](https://github.com/larcane97/clausona) | 獨立的資料夾 | 是 | 是 | 在 `clausona run` 啟動前由路由選出還有額度的帳號，可以等待重設，並分配不同的帳號給各個工作程序；執行中的工作階段維持原帳號 | Linux、macOS、Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | 替換登入資訊；用 `clauth start` 時是獨立的資料夾 | 是，用 `clauth start` 時 | 是 | 選用的備援鏈會在達到限制前不久切換，前提是它的終端機 App 或常駐程式正在執行 | Linux、macOS、Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | 替換登入資訊，或使用隔離的設定檔 | 是，使用隔離的設定檔時 | 是 | `caam run` 會在另一個帳號上重試非互動式指令 | Linux、macOS、Windows |
| [cux](https://github.com/inulute/cux) | 替換登入資訊，並包裝 `claude` | 否，只有一個使用中的帳號 | 是 | 替換登入資訊、重新啟動 Claude Code，並接續同一段對話 | Linux、macOS、Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | 替換登入資訊 | 否 | 是 | 可選擇在達到門檻時切換 | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | 替換登入資訊 | 否 | 是 | 可選擇在 100% 時切換 | macOS |

ccswap 是 claude-swap 的分支，還能管理 Codex 的登入。[claude-account](https://github.com/hamzarehmandeveloper/claude-account)、[claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) 和 [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) 也都為每個帳號提供獨立的資料夾。這些工具中有好幾個也支援其他程式設計代理，例如 Codex 或 Gemini。

## 價格和授權

| 工具 | 價格 | 授權 | 是否需要向開發者註冊 |
| --- | --- | --- | --- |
| ccam | 免費，所有功能 | MIT | 否 |
| Paradev | Free 方案：桌面 App、命令列和本機工作區，可使用多個帳號。[付費方案](https://paradev.com/pricing)：Pro 每位使用者每月 $20（按年計費為 $16），增加遠端存取、手機 App、自動化和雲端工作區；Team $60（按年計費為 $54）；Ultra $200；Enterprise 另行洽詢 | MIT | 是，用 GitHub 或 Google 登入，Free 方案也一樣 |
| claude-swap、CCS、clausona、clauth、CCSwitcher | 免費 | MIT | 否 |
| CAAM | 免費 | MIT，另加一項不授予 OpenAI 或 Anthropic 任何權利的附加條款 | 否 |
| cux | 免費 | GPL-3.0 | 否 |
| Claude Switcher | 免費 | 依其 README 為 MIT；儲存庫中沒有授權檔案 | 否 |

不論使用哪個工具，Claude 訂閱費用都是付給 Anthropic。本頁的所有工具都不包含 Claude 用量。

## 功能逐項比較

「–」表示文件和原始碼都沒有顯示有這項功能。條件寫在儲存格中。

| 功能 | ccam | Paradev | claude-swap | CCS | clausona | clauth | CAAM | cux | CCSwitcher | Claude Switcher |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 同時使用多個帳號 | 是 | 是 | 是 | 是 | 是 | 是 | 是 | 否 | 否 | 否 |
| 自動移動執行中的工作階段 | 可選，在達到限制時（Linux、macOS） | Managed 帳號，透過它的路由 | 可選 | proxy 帳號 | – | 可選 | 可選，在 tmux 或 WezTerm 中 | 是 | 可選 | 可選 |
| 在達到限制前切換執行中的工作階段 | 否 | – | 是 | – | – | 是 | – | 門檻設得較低時 | 是 | – |
| 在下一個帳號接續同一段對話 | 是，沒有共用對話記錄時以副本接續 | 是 | 是 | 有共用對話記錄時 | 有共用對話記錄時 | 是 | 有共用對話記錄時 | 是 | 是 | 是 |
| 達到限制時重新執行 `claude -p` 工作 | 是 | – | – | – | – | – | 是 | – | – | – |
| 為新的代理或腳本選出還有額度的帳號 | 是，依用量 | 是，依你排定的順序 | 是，透過更換登入資訊 | proxy 帳號 | 是，依用量 | 是 | 是，依用量 | – | – | – |
| 選擇帳號之間共用的項目 | 每個項目，依群組 | 固定清單 | 設定和對話記錄 | 設定和對話記錄 | 對話記錄 | 全部或完全不共用 | 擴充功能，逐項 | 一個資料夾 | 一個資料夾 | 一個資料夾 |
| 每個專案資料夾使用一個帳號 | 是 | – | 是 | – | 是 | – | 是 | 是 | – | – |
| API 金鑰 | 是 | 是 | 是，但 `cswap run` 不支援 | 是 | 是 | 是 | 是 | – | – | – |
| token 數或費用 | token 數；費用透過 ccusage | 兩者 | token 數 | 兩者 | 兩者 | 兩者 | 兩者 | token 數 | 兩者 | – |
| 其他程式設計代理 | 否 | Codex 和更多其他代理 | 否 | Codex、Droid | Codex | Codex | Codex、Gemini 等 | – | 否 | Codex |
| 指令以外的介面 | 終端機儀表板、透過 SwiftBar 的選單列 | 桌面 App | 終端機儀表板、選單列 | 網頁儀表板、選單列 | 終端機儀表板 | 終端機儀表板 | 終端機和網頁儀表板 | – | 選單列、小工具 | 選單列 |
| 為每個代理建立 git worktree | 只限 Remote Control 工作階段 | 是 | 只限 Remote Control 工作階段 | – | 透過它的外掛 | – | – | – | – | – |
| 供腳本使用的 JSON 輸出 | 是 | 是 | 是 | 是 | 是 | 是 | 是 | 部分指令 | – | – |

## 各工具的特色，以及 ccam 有沒有

| 工具 | 特色 | 在 ccam 中 |
| --- | --- | --- |
| Paradev | 一個視窗管理多種代理：每個任務一個 worktree、diff 和 pull request、雲端工作區、手機 App、自動化 | 多個帳號、帳號用量、共用設定和對話記錄：有。用手機操作：搭配 [Claude Code 的 Remote Control](/guides/remote-control)。worktree、diff、雲端工作區和自動化：沒有 |
| claude-swap | 在達到限制前切換；每個帳號一個 Claude Desktop 視窗；帳號的匯出和匯入 | 用 `ccam desktop` 為每個帳號開一個 Claude Desktop 視窗（macOS、Windows；實驗性功能）。只在達到限制後才移動工作階段；沒有匯出 |
| CCS | 第三方和本機模型、網頁儀表板、分散請求的 proxy | 為 Anthropic 格式端點提供的 [API 金鑰帳號](/features/api)、終端機儀表板；沒有 proxy |
| clausona | 每次執行時選出帳號的路由、依帳號開關 MCP 伺服器、能執行大批工作程序的外掛 | `ccam pick` 和 `ccam next --auto` 依用量選擇，由群組決定哪些帳號使用 MCP 伺服器，[`ccam agent`](/features/agent) 會在其他帳號上執行子代理 |
| clauth | 備援鏈、在 Claude Code 中把提示交給另一個帳號、在手機上回答權限問題 | 達到限制後的 `auto_switch`、`ccam agent`；用手機操作則搭配 Remote Control |
| CAAM | 多種代理、重試 `claude -p`、冷卻時間和健康分數、透過 SSH 同步 | 用 `--fallback` 重試，並用限制記錄跳過已滿的帳號；沒有其他代理，也沒有同步 |
| cux | 自動接續已停止的工作階段、每個專案一個帳號池、API 錯誤後重試 | `auto_switch`，以及[每個資料夾一個帳號](/features/folder)；沒有帳號池，API 錯誤後也不會重試 |
| CCSwitcher、Claude Switcher | 在 macOS 選單列顯示用量並切換 | 在終端機、[儀表板](/features/dashboard)和 Claude Code 的狀態列顯示用量，也可以用 `ccam menubar` 顯示在選單列，但需要 SwiftBar |

## Orca、T3 Code 和 cc-switch

這三款桌面 App 能做的事遠不只切換帳號，所以沒有列在上面的表格中。它們都免費並採用 MIT 授權，可在 macOS、Windows 和 Linux 上執行。以下資訊取自它們自己的文件和原始碼，日期為 2026-12-26；沒有安裝或執行其中任何一款。

- **[Orca](https://github.com/stablyai/orca)** 在一個視窗中執行多種代理，並有手機 App。你新增的每個 Claude 帳號都有自己的資料夾，選擇另一個帳號只套用到新的工作階段。它顯示每個帳號的用量，也能在達到上限時把工作階段移到下一個帳號；文件描述的是 Codex 的這項功能，原始碼則也涵蓋 Claude。除非你關閉，否則它會以隨機識別碼傳送使用資料。
- **[T3 Code](https://github.com/pingdotgg/t3code)** 可以從桌面、瀏覽器或手機控制 Claude Code、Codex 和其他代理。要使用第二個 Claude 帳號，你得建立一個資料夾，用 `CLAUDE_CONFIG_DIR` 在其中登入，再到設定中新增。對話會留在開始它的資料夾，而且刻意不提供自動切換。除非你關閉，否則它會傳送部分使用資料。
- **[cc-switch](https://github.com/farion1231/cc-switch)** 切換 Claude Code、Codex 和其他工具使用的供應商和模型。如果有多個 Claude 訂閱方案，它可以一次替換所有終端機和編輯器的登入資訊，或在某個帳號自己的資料夾中開啟終端機。它顯示訂閱的剩餘額度，而且在設計上不會在額度快用完時更換帳號。

ccam 只處理帳號，就在你原本使用的終端機中：它逐項共用設定，換另一個帳號接續對話，並為指令稿挑選帳號。想要一款以代理為中心的 App，請選 Orca 或 T3 Code；經常更換供應商和模型，請選 cc-switch。

## Paradev 還是 ccam？

Paradev（前身為 Superset）是工作區，ccam 則是啟動器。兩者都能為每個帳號提供獨立的資料夾、顯示每個帳號的 5 小時和每週用量、共用設定、擴充功能和 MCP 伺服器，並以另一個帳號接續對話。兩者的差異如下：

- **工作的地方。** Paradev 的帳號順序適用於透過 Paradev 啟動的代理：在它的 App、它的終端機，或用它的命令列。ccam 可以在任何終端機和腳本中使用，Windows 也一樣。
- **達到限制時。** 使用 Local 帳號時，Paradev 會讓新的代理從你排定的順序中第一個還有額度的帳號啟動，已停止的聊天則由你自己移動。使用 Managed 帳號時，由它的路由依序嘗試。ccam 依各帳號的剩餘額度選擇，用 `--fallback` 重新執行 `claude -p` 工作，開啟 `auto_switch`（Linux、macOS）時也會自動移動已停止的工作階段。
- **登入資訊放在哪裡。** Paradev 新增帳號的表單一開始選取的是 **Managed**，這會把登入資訊存放在 Paradev 的路由，讓它在雲端工作區也能使用。依照 [Paradev 的開發者說明](https://github.com/ParadevAI/Paradev/blob/4e4809569259cf7e92ab67707d2b4f73b6a220aa/docs/agent-tooling.md)，這時 Claude Code 的請求會經過該路由；不過它的常見問題寫道，Paradev 從不代理模型呼叫。**Local** 則把登入資訊留在你的電腦上。使用 ccam 時，登入資訊一律留在你的電腦上，請求也直接送往該帳號的端點。
- **共用。** Paradev 共用固定的清單。在 ccam 中，你可以逐項、逐帳號選擇。
- **註冊和遙測。** Paradev 需要登入，並會傳送使用資料，除非你關閉。ccam 兩者都沒有。
- **代理周邊的一切功能。** worktree、diff、pull request、瀏覽器、雲端工作區和手機 App，Paradev 都有，ccam 沒有。

## 各工具的實作方式

| 工具 | 開發語言 | Claude Code 執行期間 | 是否在不同位置之間複製登入資訊 | 帳號之間可以共用什麼 |
| --- | --- | --- | --- | --- |
| ccam | Go，單一靜態執行檔 | 預設沒有任何東西在執行：ccam 會以 `claude` 取代自己（Windows 無法這樣做，ccam 在那裡會等待 Claude Code 結束）；開啟 `relay` 或 `auto_switch` 時，ccam 會在互動式工作階段旁持續執行，使用 `--fallback` 和 `ccam agent` 時則一直作為父行程 | 否 | 群組：每個群組指定共用的項目和成員帳號；一個帳號可以屬於多個群組 |
| Paradev | TypeScript，桌面 App（Electron） | App 和它的背景服務；Managed 帳號還會加上 Paradev 的路由 | Local 帳號：否；Managed 帳號存放在路由中 | 來自 `~/.claude` 的固定清單：設定、`CLAUDE.md`、擴充功能、MCP 伺服器、對話記錄 |
| claude-swap | Python 3.12+，用 uv 或 pipx 安裝 | 用 `cswap run` 時沒有（在 Windows 上會等待 Claude Code）；`cswap auto` 和選單列 App 會持續執行 | 是，替換登入資訊時，以及寫入 `cswap run` 的資料夾時 | 用 `cswap run` 時：設定、`CLAUDE.md`、技能、指令、代理和規則一起共用，不含外掛；對話記錄可以關閉；MCP 伺服器在每次啟動時複製 |
| CCS | Node.js 18+ 或 Bun | CCS 一直作為父行程；帳號池會再加上本機 proxy | 帳號資料夾不複製；帳號池保存自己的登入資訊 | 每個帳號可選共用或本機，對話記錄透過情境群組共用；MCP 伺服器以複製方式提供 |
| clausona | TypeScript，Node.js 20+ | 一般的 `claude` 會經過 shell 函式執行；`clausona run` 讓 Node 一直作為父行程；每次結束後會留下一個背景 Node 行程 | 否，但它會自行更新閒置帳號的權杖，以便讀取用量 | 除了各帳號專屬的檔案，全部來自一個主要帳號；對話可選；用 `claude mcp add` 新增的伺服器不共用 |
| clauth | Rust | 用 `clauth start` 時，clauth 一直作為父行程；自動切換靠它的終端機 App 或常駐程式 | 是，替換登入資訊時 | 整個 `~/.claude`，或完全不共用 |
| CAAM | Go | 視模式而定；可選用常駐程式 | 是，在保管庫模式和淺層模式下 | 由模式決定：一個資料夾、選定的擴充功能，或共用對話記錄但設定各自獨立 |
| cux | Go | 包裝程式一直包在 `claude` 外面 | 是 | 全部：只有一個資料夾 |
| CCSwitcher、Claude Switcher | macOS App（Swift、Python） | 選單列 App | 是 | 全部：只有一個資料夾 |

## 速度和大小

本頁只實際測量了 ccam。其他數字是各專案自己公布的，而且測量的內容不同，所以不能拿來為這些工具排名。下載大小是 2026-12-26 時最新發行版本的大小。

| 工具 | 公布的速度 | 下載大小 |
| --- | --- | --- |
| ccam | 每次啟動約多 4 ms | 4 到 5 MB |
| Paradev | – | 240 到 275 MB |
| claude-swap | – | Python 套件；需要 Python |
| CCS | – | npm 套件；需要 Node.js 或 Bun |
| clausona | clausona 本身啟動時要 0.1 秒以上；一般的 `claude` 通常從快取的腳本啟動，不經過它 | 1.5 MB；需要 Node.js |
| clauth | – | 21 到 30 MB |
| CAAM | 切換登入資訊約 50 ms | 11 到 12 MB（壓縮後） |
| cux | 在下一個帳號重新啟動 Claude Code 約 2 秒 | 6.5 到 7 MB |
| CCSwitcher | – | 7.5 MB |
| Claude Switcher | – | 16 MB |

## ccam 的強項

### 登入資訊留在 Claude Code 放的地方

ccam 絕不把 Claude 的登入資訊從一個地方複製到另一個地方。每個帳號的登入資訊都留在自己的資料夾（在 macOS 上則是該資料夾專屬的鑰匙圈項目），並由 Claude Code 負責更新，所以不會有失去同步的副本。用 `ccam import` 登錄的現有 `~/.claude` 會繼續使用直接執行 `claude` 時的那個鑰匙圈項目，所以不論用哪種方式啟動，都會保持登入。

ccam 只會在儀表板中和執行 `ccam usage --refresh` 時更新過期的權杖。存放在 macOS 鑰匙圈中的登入資訊，ccam 會短暫啟動 Claude Code，讓它來更新權杖。其他登入資訊則由 ccam 自己更新，已匯入的 `~/.claude` 除外：它會先取得鎖，並在該帳號執行中時拒絕更新（不論 Claude Code 是怎麼啟動的，背景工作階段及其常駐程式也算）；Claude Code 本身正在更新那份登入資訊時也會拒絕，所以絕不會在執行中的工作階段底下輪替權杖。

### 預設情況下，你和 Claude Code 之間沒有任何東西在執行

ccam 讀取一個檔案、檢查連結，然後以 `claude` 取代自己（`exec`）。預設情況下，你工作時沒有任何 ccam 行程、包裝程式、proxy 或常駐程式：標準輸入、訊號和結束代碼都屬於 Claude Code，它的請求也直接送往 Anthropic。Windows 無法取代行程，所以 ccam 在那裡會用同一個主控台啟動 Claude Code，並等待它的結束代碼，除此之外什麼都不做。設定 `relay = true` 或 `auto_switch = true` 時，ccam 會以同樣的方式在互動式工作階段旁持續執行，以便在另一個帳號接續對話；Claude Code 的請求仍然直接送往 Anthropic。

以這種方式啟動帳號，大約只多花 4 ms，第 95 百分位數低於 6 ms，峰值記憶體 12 MB（用 hyperfine 執行 [`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh)，共 300 次）。在同一台筆電上，光是啟動 Python 直譯器就要 13 ms，Node.js 要 31 ms，這還是在程式開始做任何事之前。

### 由群組決定共用什麼

MCP 伺服器、`settings.json`、`CLAUDE.md`、擴充功能（代理、指令、技能、外掛）和對話記錄是五個獨立的項目。群組會指定它共用的項目和成員帳號，所以兩個工作帳號可以在 `work` 群組中共用對話記錄，個人帳號則保有自己的記錄，三個帳號又都透過 `default` 使用同一組 MCP 伺服器。`ccam group set work --add memory` 會用一份計畫更新群組中的每個帳號；[儀表板](/features/dashboard)則用核取方塊做同樣的事，並把帳號已經從其他群組取得的項目顯示為灰色。

- MCP 伺服器在啟動時透過 `--mcp-config` 傳入，所以預設情況下，啟動時絕不會動到 `.claude.json`，也就是 Claude Code 執行時會改寫的那個檔案。ccam 只在會明確告知的步驟中寫入這個檔案，而且會先取得 Claude Code 的鎖並備份：詢問後為 Remote Control 寫入、帳號退出或重新加入 MCP 共用時、`ccam mcp` 變更複製到該檔案的伺服器時、你從 `~/.claude` 複製伺服器時，以及執行 `ccam mcp import` 時。`ccam mcp add` 只要執行一次，就能替整個群組新增伺服器。
- 其他項目是指向群組資料夾的連結，所以在一個帳號中做的變更，會立刻出現在其他帳號。啟動時不會複製任何東西。
- 登入資訊、`.claude.json` 和執行狀態絕不共用。

### 每項變更都先顯示，並保留備份

`ccam group` 和 `ccam migrate` 在移動任何東西之前，都會先印出計畫並詢問你。帳號和群組的某個檔案不同時，由你選擇：保留群組的、使用你的，或合併 JSON；資料夾裡則保留群組的副本，並在計畫中列出內容不同的檔案。原始檔案會放到 `.ccam-backup/<time>/`；移除的帳號會先登出，資料夾再移到垃圾桶資料夾；檔案以一次重新命名完成替換，所以寫入中斷時，舊檔案還在。`--dry-run` 會顯示啟動、共用、遷移、快捷指令、更新和修復會做什麼。`ccam doctor --fix` 會修復損壞的連結和權限。

### 在下一個帳號接續同一段對話

`ccam next --auto --continue` 會同時查詢所有帳號的用量，開啟剩餘額度最多的帳號，並接續對話。有共用對話記錄時，接續的是同一段對話；沒有的話，Claude Code 會把對話複製到新帳號（`--resume <file> --fork-session`），ccam 也會告訴你第一次回覆要重新讀取多少 token。

工作階段因限制而停止時，ccam 外掛的 hook 會在支援通知的終端機中顯示通知，`/ccam:switch` 則會把對話交接出去。預設情況下，什麼時候切換由你決定。開啟 `auto_switch` 時（Linux、macOS），ccam 會自己移動工作階段，但只在 Claude Code 因限制停止它之後，而且只會移到和原帳號同類的帳號：同一個組織的另一個席位，或另一個個人方案（[詳細說明](/features/auto-switch)）。

沒有任何東西在背景監看你的用量；預設情況下，依用量做的選擇只會在同一個 Team 或 Enterprise 組織內，或個人方案之間進行（前提是 ccam 知道兩個帳號的方案），所以公司的對話不會意外跑到私人帳號上。使用 `ccam statusline` 時，帳號用量達到 90% 後，狀態列會建議你執行這個指令。

腳本沒辦法等你，所以 `ccam --fallback work -p "…"` 會替腳本切換：帳號達到限制時，同一個指令會以剩餘額度最多的帳號再執行一次，而且只印出完成的那一次的輸出。不是用量限制造成的失敗，則原樣傳回。平行執行工作程序時，`ccam pick` 會給每個工作程序一個不同、還有額度的帳號；沒有任何帳號還有額度時，兩者都會以代碼 75 結束。

### 每個資料夾用對的帳號

`ccam folder work ~/code/company` 讓在那個資料夾中不指定帳號名稱的每次啟動都使用 `work`，其他專案則繼續使用預設帳號。這項設定存放在每次啟動都會讀取的同一個 `config.toml` 裡，所以不會多花任何時間。

### 單一執行檔，下載都經過驗證

ccam 是一個約 12 MB 的靜態執行檔，不需要另外安裝執行環境，支援 Linux、macOS 和 Windows。安裝腳本（`install.sh`、`install.ps1`）和 `ccam update` 會用發行版本的 SHA-256 總和檢查碼核對每個下載，ccam 也絕不會不經詢問就自行更新。它沒有遙測，會發出的請求只有這些：向 Anthropic 查詢你各帳號的用量（平行查詢，3 秒逾時，快取 60 秒）、在儀表板中和執行 `ccam usage --refresh` 時更新過期的登入資訊、儀表板開啟時向 GitHub 檢查有沒有較新的發行版本，以及你要求的下載。設定 `usage_source = "claude"` 時，連這些請求也交給 Claude Code，ccam 不會送出任何權杖。

## 其他工具做得更多的地方

- Paradev 是完整的工作區：它會建立 worktree、顯示 diff 和 pull request、在雲端執行代理，也有手機 App。ccam 只負責執行 Claude Code。
- claude-swap、clauth 和 CCSwitcher 能在帳號達到限制之前，就替換執行中工作階段底下的登入資訊，cux 則預設會在下一個帳號重新啟動工作階段。ccam 用 `--fallback` 切換 `-p` 執行；只有開啟 `auto_switch`（Linux、macOS）時才會自行移動互動式工作階段，而且只在 Claude Code 因限制停止它之後；其他情況則由你自己移動，ccam 會在達到限制時通知你，並提供 `/ccam:switch`。
- 在沒有開啟開發人員模式的 Windows 上，ccam 可以共用資料夾，但無法共用 `settings.json` 這類單一檔案（這時第一次 `ccam add` 只會共用 MCP 伺服器和擴充功能）；claude-swap 和 CCS 在 Windows 上則改用複製。
- CCSwitcher、Claude Switcher、claude-swap 和 CCS 都有自己的 macOS 選單列 App；ccam 的選單需要 SwiftBar。
- Paradev、CCS、clausona、CAAM、clauth、ccswap 和 Claude Switcher 也能管理 Codex 和其他程式設計代理。
- clausona 還能依帳號開關 MCP 伺服器（ccam 由群組決定），自己追蹤本機的 token 費用（ccam 用 `ccam tokens` 計算 token 數，費用則交給 [ccusage](https://ccusage.com)：`ccam ccusage`），並提供能在 tmux 和其他終端機中執行大批工作程序的 Claude Code 外掛。
- CAAM、CCSwitcher 和 Claude Switcher 可以用 Homebrew 安裝，clauth 和 CAAM 會為發行版本的總和檢查碼簽章。ccam 也可以用 Homebrew 安裝，會檢查總和檢查碼，但沒有簽章。

## 哪一種適合你？

沒有哪個工具適合所有人。如果要在終端機中使用多個 Claude Code 帳號，我們推薦 ccam，而它正是我們開發的，所以請依自己的需求對照這些表格。

- **ccam**：多個帳號同時執行、共用一套設定、在下一個帳號接續同一段對話，而且預設沒有任何東西在 Claude Code 旁邊執行。免費，不必註冊，Linux、macOS 和 Windows 都適用。
- **Paradev**：在一個桌面 App 中管理多種代理，附有 worktree 和程式碼審查，適用 macOS。本機工作免費；遠端存取、手機 App 和雲端需付費。
- **claude-swap、clauth 或 CCSwitcher**：希望執行中的工作階段在達到限制之前就換帳號。claude-swap 和 clauth 也能讓多個帳號同時執行；CCSwitcher 是 macOS 選單列 App，同一時間只有一個使用中的帳號。
- **CCS**：除了 Claude 帳號，也要使用第三方和本機模型，以及 Codex。
- **clausona、clauth 或 CAAM**：也要管理 Codex 帳號，並從終端機操作。
- **[單純的 shell 別名](/compare/aliases)**：兩個帳號，什麼都不共用。

能否使用多個帳號，取決於各帳號適用的條款。開始之前，請先閱讀這些條款。

**Team 和 Enterprise 席位。** 自動選擇帳號（`ccam next`、`--fallback`、`ccam pick`、`ccam agent`、儀表板的 `n`，以及你開啟後的 [`auto_switch`](/features/auto-switch)）也會在同一個 Claude Team 或 Enterprise 組織的席位之間切換，這可能違反 Anthropic 的條款。依賴這項功能之前，請先閱讀[常見問題](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)，並向你所屬的組織和 Anthropic 確認。
