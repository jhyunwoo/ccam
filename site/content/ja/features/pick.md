---
title: "スクリプト用のアカウント選び"
description: "ccam pickは、スクリプト向けに最も余裕があるアカウントを表示し、同時に起動したワーカーには別々のアカウントを渡し、余裕がなければ75で終了します。"
updated: 2026-12-26
order: 13
translation: machine
sourceHash: "7a4df80bbca1"
---

`ccam pick`は、ログイン済みのアカウントのうち最も余裕があるアカウントの名前を表示します。スクリプトはその名前でClaude Codeを起動できます。余裕のあるアカウントが十分にある限り、同時に起動したワーカーはそれぞれ別のアカウントを受け取るので、一連の`claude -p`のジョブが1つのアカウントを使い切ることはなく、手持ちのアカウントに分散されます。

## 使い方

### 選んだアカウントでジョブを始める

```sh
ccam "$(ccam pick)" -p "fix the failing tests"
```

`ccam pick`はアカウントの名前だけを出力するので、`ccam "$(ccam pick)"`でそのアカウントでClaude Codeを起動できます。終了コードは、標準出力に名前を出したときは`0`、余裕のあるアカウントがないか、ログイン済みのアカウントがないときは`75`（`EX_TEMPFAIL`）、不正なフラグなどそのほかのエラーでは`1`です。スクリプトでは`75`を確認するか、`--wait`（後述）でジョブを待たせてください。

**TeamとEnterpriseのシート。** アカウントの自動選択（`ccam next`、`--fallback`、`ccam pick`、`ccam agent`、ダッシュボードの`n`、有効にした場合の[`auto_switch`](/features/auto-switch)）は、同じClaude TeamまたはEnterpriseの組織に属するシートの間でも切り替えます。これはAnthropicの規約に違反するおそれがあります。この機能に頼る前に[よくある質問](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)を読み、所属する組織とAnthropicに確認してください。

### 並行するジョブを分散する

```sh
for task in parse lint docs; do
  ccam "$(ccam pick)" -p "do the $task task" > "$task.json" &
done; wait
```

`ccam pick`は選んだアカウントを2分間覚えておき、次の選択では、ほかに余裕のあるアカウントがある限り、そのアカウントを除外します。そのため上の3つのジョブは、余裕のあるアカウントが3つあれば、それぞれ別のアカウントで始まります（[しくみ](#how-it-works)）。

### アカウントが選ばれた理由を確認する

```sh
ccam pick --json
```

`--json`は、アカウント、その5時間と週間の使用量、数値の取得元、選ばれた理由を表示します。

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

### 選び方を変える

```sh
ccam pick --model opus
ccam pick --max-usage 80 --strategy expiring
ccam pick --strategy balance
ccam pick --cross-org
```

- `--model <model>`：`opus`など、そのモデルの週間の枠も数えます。Opusの枠を使い切ったアカウントが、Opusのジョブに選ばれないようにするためです。
- `--max-usage <1-100>`：使用量がこの値未満のアカウントを優先します。指定しなければ`auto_max_usage`が、それもなければ100が適用されます。
- `--strategy headroom|expiring|expiring-weekly|balance`：`headroom`は、5時間の使用量が最も低いアカウントから3ポイント以内のアカウントのうち、週間の使用量が最も少ないものを選びます。`expiring`は5時間の枠のリセットが最も早いもの、`expiring-weekly`は週間の枠のリセットが最も早いもの、`balance`は1日あたりの週間の残り枠が最も多いものを選び、実行中のセッションが少ないアカウントを優先します。指定しなければ`auto_strategy`が、それもなければ`headroom`が適用されます。
- `--cross-org`：ほかの組織のアカウントも選びます。指定しなければ`cross_org`の設定に従い、設定していなければ無効です。

`ccam --dry-run pick`は同じ方法で選びますが、選択を記録しないので、次の選択で同じアカウントが選ばれることがあります。

### 余裕のあるアカウントがないとき

```sh
ccam pick --wait=2h
ccam --fallback "$(ccam pick)" -p "…"
```

`--wait`を付けると、コード75で終了する代わりに、いずれかのアカウントがリセットされるまで待ちます。待つのは最長5時間か、指定した時間までです。値は`=`のあとに書きます。`--wait 30m`と書くと、`--wait takes its value after '=': --wait=30m`というヒントを表示して受け付けません。

ジョブの途中でアカウントが上限に達しても、アカウント名の前に`--fallback`を付けておけば、別のアカウントでジョブを再実行します（[上限に達したら再実行する](/features/next#run-again-at-the-limit)）。

## しくみ

1. ccamは、このフォルダーで起動されるはずのアカウントと同じ組織（[組織](/docs/account-selection#staying-in-one-organization)を参照）にある、ログイン済みのアカウントを一覧にします（APIキーのアカウントとConsoleのログインには上限がないので除外します）。そのアカウントと同じClaudeアカウントにログインしているフォルダーも除外します。
2. ロック（`~/.local/state/ccam/picks.lock`）を取るので、同時に実行された選択は1つずつ順番に処理されます。
3. `ccam usage`と同じ方法で、60秒のキャッシュを使いながら、すべてのアカウントの使用量を一度に問い合わせます。Claude Codeが上限に達したと報告した枠は、リセットまで100%と数えます（[上限の記録](/features/usage#the-limit-record)）。そのため、上限に達したばかりのアカウントは、保存済みの数値ではまだ余裕があっても除外されます。
4. 直近2分以内に選ばれたアカウント（`ccam pick`か`ccam agent`が選んだアカウントと、[`auto_switch`](/features/auto-switch)がセッションを移したアカウント。記録は`~/.local/state/ccam/picks/<name>`にあり、未来の時刻が記録された選択は数えません）をまず除き、残りの中から`ccam next --auto`の[選び方の規則](/docs/account-selection#choosing-by-usage)で選びます。`auto_max_usage`未満のアカウントを優先し、戦略に従い、100%のアカウントは選びません。このために、本来なら規則が選ぶはずのアカウントが見送られた場合は、`--json`の`reason`がそのことを`30% of its 5 hours used; work was picked a moment ago`のように示します。
5. 余裕のあるアカウントがすべて最近選ばれていた場合、それ以降のワーカーは、1ワーカーあたりの余裕が最も大きく残るところに割り当てます。ccamは、アカウントの余裕（`auto_max_usage`まで）を、直近2分以内にそのアカウントに割り当てたワーカーの数（新しいワーカーを含む）で割ります。余裕が80、80、40ポイントなら、10個のワーカーは4、4、2に分かれます。
6. 選択を記録してロックを解放し、名前を表示します。

この2分間が重要なのは、新しいジョブの使用量が数値に表れるまでに時間がかかるからです。これがなければ、同時に起動した5つのワーカーがすべて、同じアカウントを最も余裕があるものと見なしてしまいます。

## 安全性と特殊なケース

- `ccam pick`が行うのは、使用量を読むことと、選択した時刻を書き込むことだけです。`ccam usage`がする以上に、トークンを更新したり読んだりすることはありません。
- 選んでもアカウントが予約されるわけではありません。2分が過ぎれば、2つのスクリプトが同じアカウントで始まることもあります。そのアカウントが上限に達したときに立て直せるよう、`--fallback`を使ってください。
- `--wait`で待っている間はロックを持たないので、その間もほかの選択は進みます。
- `ccam pick`は、[`ccam folder`](/features/folder)で設定したフォルダーのアカウントをそのまま返すわけではありません。使用量で選び、フォルダーのアカウントは、どの組織の中で選ぶかを知るためだけに使います。

## 関連項目

- [ccamがアカウントを選ぶしくみ](/docs/account-selection)
- [上限に達したら再実行する](/features/next#run-again-at-the-limit)
- [別のアカウントで動くサブエージェント](/features/agent)
- [すべてのアカウントの使用量](/features/usage)
- [APIキーのアカウント](/features/api)
