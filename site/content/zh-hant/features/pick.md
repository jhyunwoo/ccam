---
title: "為腳本選擇帳號"
description: "ccam pick 為腳本印出剩餘額度最多的帳號，讓同時啟動的工作程序拿到不同帳號，沒有帳號還有額度時以 75 結束。"
updated: 2026-12-26
order: 13
translation: machine
sourceHash: "7a4df80bbca1"
---

`ccam pick` 會印出剩餘額度最多的已登入帳號名稱，讓腳本用它啟動 Claude Code。只要還有額度的帳號夠多，同時啟動的工作程序就會各自拿到不同的帳號，所以一批 `claude -p` 工作會分散到你的各個帳號，而不是把一個帳號用光。

## 用法

### 用選出的帳號啟動工作

```sh
ccam "$(ccam pick)" -p "fix the failing tests"
```

`ccam pick` 只印出帳號名稱，所以 `ccam "$(ccam pick)"` 會以那個帳號啟動 Claude Code。結束代碼：`0` 表示在標準輸出印出了名稱，`75`（`EX_TEMPFAIL`）表示沒有帳號還有額度或沒有帳號登入，`1` 表示其他錯誤，例如旗標錯誤。請在腳本中檢查 `75`，或用 `--wait` 讓工作等待（見下文）。

**Team 和 Enterprise 席位。** 自動選擇帳號（`ccam next`、`--fallback`、`ccam pick`、`ccam agent`、儀表板的 `n`，以及你開啟後的 [`auto_switch`](/features/auto-switch)）也會在同一個 Claude Team 或 Enterprise 組織的席位之間切換，這可能違反 Anthropic 的條款。依賴這項功能之前，請先閱讀[常見問題](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)，並向你所屬的組織和 Anthropic 確認。

### 分散平行工作

```sh
for task in parse lint docs; do
  ccam "$(ccam pick)" -p "do the $task task" > "$task.json" &
done; wait
```

每次 `ccam pick` 都會把自己的選擇記住 2 分鐘；只要還有其他帳號有額度，下一次選擇就會避開這個帳號。因此只要有三個帳號還有額度，上面這三個工作就會在三個不同的帳號上啟動（[運作方式](#how-it-works)）。

### 查看選擇某個帳號的原因

```sh
ccam pick --json
```

`--json` 會印出帳號、它的 5 小時和每週用量、這些數字的來源，以及選擇它的原因：

```console
$ ccam pick --json
{
  "name": "work",
  "slot": 2,
  "email": "dev@company.com",
  "five_hour": { "percent": 12, "resets_at": "2026-10-20T15:10:00Z", "known": true },
  "weekly": { "percent": 41, "resets_at": "2026-10-24T09:00:00Z", "known": true },
  "source": "live",
  "reason": "12% of its 5 hours used, the least"
}
```

### 改變選擇方式

```sh
ccam pick --model opus
ccam pick --max-usage 80 --strategy expiring
ccam pick --strategy balance
ccam pick --cross-org
```

- `--model <model>`：也計入該模型的每週區間，例如 `opus`，這樣已經用完 Opus 額度的帳號，就不會被選去執行 Opus 工作。
- `--max-usage <1-100>`：用量低於這個值的帳號優先。沒有這個選項時，使用 `auto_max_usage`；連它也沒有設定時為 100。
- `--strategy headroom|expiring|expiring-weekly|balance`：`headroom` 在 5 小時用量與最低值相差不超過 3 個百分點的帳號中，選每週用量最少的帳號；`expiring` 選 5 小時區間最早重設的帳號；`expiring-weekly` 選每週區間最早重設的帳號；`balance` 選平均每天剩餘每週額度最多的帳號，執行中的工作階段較少者優先。沒有這個選項時，使用 `auto_strategy`；連它也沒有設定時為 `headroom`。
- `--cross-org`：也選擇其他組織的帳號。沒有這個選項時由 `cross_org` 決定；你沒有設定的話，它就是關閉的。

`ccam --dry-run pick` 會以同樣的方式選擇，但不記錄這次選擇，所以下一次可能會選到同一個帳號。

### 沒有帳號還有額度時

```sh
ccam pick --wait=2h
ccam --fallback "$(ccam pick)" -p "…"
```

`--wait` 會等待第一個帳號重設，而不是以代碼 75 結束；最多等 5 小時，或等你指定的時間。值要寫在 `=` 後面：ccam 不接受 `--wait 30m`，並會提示 `--wait takes its value after '=': --wait=30m`。

如果帳號在工作進行中達到限制，在帳號名稱前加上 `--fallback`，就會改用另一個帳號重新執行這項工作（[達到限制時重新執行](/features/next#run-again-at-the-limit)）。

## 運作方式

1. ccam 先找出這個資料夾會啟動的帳號，再列出和它同一個組織的已登入帳號（請參閱[組織](/docs/account-selection#staying-in-one-organization)）；API 金鑰帳號和 Console 登入沒有限制，因此不列入，和那個帳號登入同一個 Claude 帳號的資料夾也不列入。
2. 取得一個鎖（`~/.local/state/ccam/picks.lock`），讓同時進行的選擇依序執行。
3. 以和 `ccam usage` 相同的方式同時查詢所有帳號的用量，並使用 60 秒的快取。Claude Code 回報已滿的區間在重設前都算作 100%（[上限記錄](/features/usage#the-limit-record)），所以剛達到限制的帳號，即使已儲存的數字仍顯示有額度，也會排除在外。
4. 先排除過去 2 分鐘內選過的帳號，不論是 `ccam pick` 或 `ccam agent` 選的，還是 [`auto_switch`](/features/auto-switch) 把工作階段移到那裡（`~/.local/state/ccam/picks/<name>`；時間戳記在未來的選擇記錄不算數），再由 `ccam next --auto` 的[選擇規則](/docs/account-selection#choosing-by-usage)在其餘帳號中選擇：低於 `auto_max_usage` 的帳號優先、依策略選擇，絕不選用量 100% 的帳號。如果因此略過了規則原本會選的帳號，`--json` 的 `reason` 會說明這一點：`30% of its 5 hours used; work was picked a moment ago`。
5. 如果還有額度的帳號最近都被選過，之後的工作程序會分到每個工作程序可用額度剩最多的帳號：ccam 把帳號的剩餘額度（以 `auto_max_usage` 為上限）除以過去 2 分鐘內分到該帳號的工作程序數（包含新的這一個）。剩餘額度為 80、80 和 40 個百分點時，十個工作程序會分成 4、4、2。
6. 記錄這次選擇並釋放鎖，然後印出名稱。

之所以要記住 2 分鐘，是因為新工作的用量要過一陣子才會反映在數字上：少了這段時間，同時啟動的五個工作程序都會把同一個帳號看成剩餘額度最多的帳號。

## 安全性和特殊情況

- `ccam pick` 只讀取用量並寫入選擇的時間；除了 `ccam usage` 本來就會做的事之外，它絕不更新或讀取權杖。
- 選擇並不會保留帳號。2 分鐘後，兩個腳本仍可能在同一個帳號上啟動；請使用 `--fallback`，在那個帳號達到限制時補救。
- 用 `--wait` 等待時不會持有鎖，所以其他選擇可以照常進行。
- `ccam pick` 不會直接傳回用 [`ccam folder`](/features/folder) 為資料夾設定的帳號：它依用量選擇，只用資料夾指定的帳號來判斷要留在哪個組織。

## 相關內容

- [ccam 如何選擇帳號](/docs/account-selection)
- [達到限制時重新執行](/features/next#run-again-at-the-limit)
- [其他帳號上的子代理](/features/agent)
- [所有帳號的用量](/features/usage)
- [API 金鑰帳號](/features/api)
