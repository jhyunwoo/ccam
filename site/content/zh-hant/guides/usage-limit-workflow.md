---
title: "Claude Code 達到用量限制時該怎麼辦"
description: "等限制重設，或立刻在另一個 Claude Code 帳號接續同一段對話。逐步說明 5 小時限制和每週限制的運作方式。"
updated: 2026-11-29
order: 2
translation: machine
sourceHash: "3c9d6f6f4f66"
---

帳號達到用量限制（也就是常說的 rate limit）時，你有兩個選擇：等限制重設，或現在就用你的另一個帳號接續同一段對話。用 ccam 的話，第二種只要一個指令：`ccam next --auto --continue`。

## Claude Code 有哪些限制？

在 Pro 和 Max 方案中，Claude Code 有 [5 小時的工作階段限制和每週限制](https://support.claude.com/en/articles/11145838-using-claude-code-with-your-pro-or-max-plan)。這兩項限制和網頁版及應用程式中的 Claude 共用，用量會同時計入兩者。其中一項用完時，Claude Code 會[顯示訊息](https://code.claude.com/docs/en/errors#youve-hit-your-session-limit)，例如「You've hit your session limit · resets 3:45pm」。換模型也沒用，因為這些限制涵蓋所有模型。

## 做法 1：等待重設

如果你只有一個帳號，就只能等。較新版本的 Claude Code 會[在開啟的工作階段中等待](https://code.claude.com/docs/en/interactive-mode#wait-for-a-usage-limit-to-reset)，限制一重設就自動繼續任務。在 Claude Code 中執行 `/usage`，可以查看方案的各項限制已經用掉多少。

## 做法 2：現在就換帳號接續

如果你有第二個帳號，就能立刻接續同一段對話。先完成一次設定：

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work
ccam group set default --add history
ccam statusline install
```

之後工作時，狀態列會顯示目前的帳號和它的 5 小時用量，達到限制時就不會措手不及。

達到限制後，先離開 Claude Code（`/exit`），再執行：

```sh
ccam usage
```

```console
 1 personal  just now
   5-hour   ████████████████████ 100%  resets in 22m
   Weekly   ██████████████░░░░░░  68%  resets in 1d 9h
 2 work      just now
   5-hour   ██░░░░░░░░░░░░░░░░░░   8%  resets in 4h 12m
   Weekly   ████░░░░░░░░░░░░░░░░  19%  resets in 5d 2h
→ Most headroom: work   (open it with ccam next --auto)
```

在剩餘額度最多的帳號開啟這段對話：

```sh
ccam next --auto --continue
```

Claude Code 會以 `work` 啟動，並開啟目前資料夾最近的一段對話，先前的內容都在。共用對話記錄（上面的 `ccam group set default --add history`）時，兩個帳號處理的是同一段對話；沒有共用時，Claude Code 會把對話複製到 `work`，ccam 也會告訴你第一次回覆得重新讀取多少 token。

在 Claude Code 中裝了 [ccam 外掛](/docs/install#claude-code-plugin)的話，工作階段因限制而停止時會顯示通知，並記下已滿的區間，讓 `ccam next --auto` 在重設之前不會再選那個帳號。`/ccam:switch`（或 `/ccam:switch work`）會替 `ccam next --continue` 記下這段對話，讓它接續的正是這一段。

**Team 和 Enterprise 席位。** 自動選擇帳號（`ccam next`、`--fallback`、`ccam pick`、`ccam agent`、儀表板的 `n`，以及你開啟後的 [`auto_switch`](/features/auto-switch)）也會在同一個 Claude Team 或 Enterprise 組織的席位之間切換，這可能違反 Anthropic 的條款。依賴這項功能之前，請先閱讀[常見問題](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)，並向你所屬的組織和 Anthropic 確認。

## ccam 會自動切換帳號嗎？

只有在你開啟這項功能時才會。

- 預設情況下，你工作時 ccam 並沒有在執行：它啟動 Claude Code 後，就用 Claude Code 取代自己，所以什麼時候切換由你決定。`ccam next --auto` 會在同一個 Team 或 Enterprise 組織內，或在個人方案之間，選出剩餘額度最多的帳號（[ccam 如何選擇](/docs/account-selection#choosing-by-usage)）。
- 在 `config.toml` 設定 `relay = true` 時，ccam 會改為在工作階段旁持續執行，所以 `/ccam:switch` 會自己接續對話，並沿用工作階段的選項、權限模式、推理強度和代理；要把對話移到其他組織的帳號之前，ccam 會先問你。
- 設定 `auto_switch = true` 時（Linux 和 macOS；實驗性功能），ccam 還會自己完成切換：Claude Code 因限制停止工作階段，而另一個同類帳號還有剩餘額度時，ccam 會結束這個工作階段，到那個帳號接續對話（[條件和代價](/features/auto-switch)）。

另有一些工具是直接替換執行中工作階段的登入資訊；兩者的差異請參閱 [ccam 與其他帳號切換工具](/compare/account-switchers)。

## 注意事項

- 請在原本工作的資料夾執行 `ccam next --continue`；對話是依專案資料夾分別儲存的。
- 避免讓兩個帳號同時處理同一段對話。如果你這麼做，ccam 會警告你。
- 沒有共用對話記錄時，對話會複製到另一個帳號，之後兩份副本各自發展；`/rewind` 用來還原程式碼的檢查點則留在第一個帳號。
- 新帳號的第一則訊息可能會比平常用掉更多額度，因為那個帳號還沒有快取這段對話。`ccam next --continue --brief` 則改從一份簡短的摘要開始。
- 能否這樣在帳號之間切換，取決於各帳號適用的條款。

所有選項請參閱[所有帳號的用量](/features/usage)和[達到限制時繼續工作](/features/next)。
