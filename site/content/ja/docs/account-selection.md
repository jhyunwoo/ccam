---
title: "ccamがアカウントを選ぶしくみ"
description: "アカウント名がないとき、ccamはフォルダー、順番、使用量のいずれかで選びます。ccam next、--fallback、ccam pick、ccam agent、auto_switchの選択規則を解説します。"
updated: 2026-12-27
order: 4
translation: machine
sourceHash: "c9b799d5ac8f"
---

`ccam work`と入力するか、`ccwork`のようなショートカットを使ってアカウントを指定すれば、ccamはそのアカウントを起動します。それ以外の起動では、今いるフォルダー、順番に回す方法、各アカウントが上限をどれだけ使ったか、という3つの規則のいずれかでccamがアカウントを選びます。このページでは、それぞれの規則の内容、どのコマンドがどの規則を使うか、アカウントに付けられる優先順位、選ばれることのないアカウントはどれかを説明します。

## アカウントを選ぶコマンド

| コマンド | 選び方 | ほかの組織 |
| --- | --- | --- |
| `ccam -p "…"`、`ccam run`、`ccam --dry-run` | フォルダーのアカウント、なければデフォルトのアカウント（[後述](#starting-without-an-account-name)） | 該当しない（アカウントが決まっている） |
| `ccam next` | 最後に使ったアカウントの次のアカウント（[順番に回す](#taking-turns)） | 対象。`--continue`付きでは`cross_org = true`のときだけ |
| `ccam next --auto`、ダッシュボードの`n` | 最も余裕があるアカウント（[使用量で選ぶ](#choosing-by-usage)） | `--cross-org`か`cross_org = true`のときだけ |
| `ccam --fallback` | 指定したアカウントか、フォルダーのアカウント。上限に達したら、使用量で次のアカウント（[詳細](/features/next#run-again-at-the-limit)） | `cross_org = true`のときだけ |
| `ccam pick` | 使用量で選び、同時に起動したワーカーには別々のアカウントを渡す（[詳細](#spreading-parallel-work)） | `--cross-org`か`cross_org = true`のときだけ |
| `ccam agent` | 使用量で選ぶ。呼び出し元のアカウントは選ばない（`--pane`を付けたときを除く。[herdrで使う](/features/agent#in-herdr)） | `--cross-org`か`cross_org = true`のときだけ |
| [`auto_switch`](/features/auto-switch) | 使用量で選ぶ。さらに条件が加わる（[詳細](#when-auto-switch-chooses)） | 対象外 |
| `relay = true`のときの`/ccam:switch` | 指定したアカウント、なければ使用量で選ぶ | 先に確認する |

**TeamとEnterpriseのシート。** アカウントの自動選択（`ccam next`、`--fallback`、`ccam pick`、`ccam agent`、ダッシュボードの`n`、有効にした場合の[`auto_switch`](/features/auto-switch)）は、同じClaude TeamまたはEnterpriseの組織に属するシートの間でも切り替えます。これはAnthropicの規約に違反するおそれがあります。この機能に頼る前に[よくある質問](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)を読み、所属する組織とAnthropicに確認してください。

## アカウント名なしで起動する

アカウント名を指定せずに起動すると、次の順でアカウントが決まります。

1. 今いるフォルダー、またはその上にある最も近いフォルダーに[`ccam folder`](/features/folder)で設定したアカウント
2. それがなければ、`ccam use`で設定したデフォルトのアカウント
3. デフォルトのアカウントもなければ、`ccam list`で番号が最も小さいアカウント

アカウント名を指定しない起動とは、`ccam -p "…"`をはじめ最初の引数がClaude Codeのオプションである起動、ほかに何も付けない`ccam run`と`ccam --dry-run`、`ccam --fallback -p "…"`の最初の試行です。ダッシュボード（`ccam`だけ）は、このアカウントにカーソルを置いた状態で開きます。

`ccam next`はフォルダーを見ません。`ccam pick`がフォルダーのアカウントを使うのは、どの組織の中で選ぶかを知るためだけです。

## 順番に回す

オプションなしの`ccam next`は、アカウントを番号順に回します。ccam経由で起動するたびに、その時刻が`~/.local/state/ccam/last-used/<name>`に書き込まれるので、ccamは最後に使ったアカウントがわかります。そのアカウントから番号順に進み、最後の番号の次は最初に戻って、最初に見つかったログイン済みのアカウントを選びます。

<!-- motion:next-rotate -->

図では`work`を最後に起動したので、その次から探し始めます。`side`はログインしていないので飛ばし、`lab`を選びます。`lab`もログアウトしていたら、最初に戻って`personal`を選んでいたはずです（図の`% len`）。

- 順番に回す方法では、出発点のアカウントが選ばれることはありません。ほかにログイン済みのアカウントがなければ、`no logged-in account other than <name>`と表示して止まります。
- 使用量を見ないので、上限に達したアカウントを選ぶこともあります。それを避けるには`--auto`を使います。
- `--continue`を付けると、会話があるアカウントから探し始め、`cross_org = true`でない限り、ほかの組織のアカウントは飛ばします（[後述](#staying-in-one-organization)）。
- ドライラン（`ccam --dry-run next`）は起動を記録しないので、順番は進みません。
- [優先順位](#priority)が有効なときは、まず優先順位の順に回り、優先順位が同じアカウントの間では番号順に回ります。

## 使用量で選ぶ

`ccam next --auto`、ダッシュボードの`n`、`--fallback`、`ccam pick`、`ccam agent`、`auto_switch`、リレーは、最も余裕があるアカウント、つまり上限の残りが最も多いアカウントを選びます。ccamは[`ccam usage`](/features/usage)と同じように候補すべての使用量を一度に問い合わせ、各アカウントを5時間の枠と週間の枠で判断します。モデルを指定した場合（Claude Code、`ccam pick`、`ccam agent`の`--model`）は、そのモデル専用の週間の枠も数えます（名前に`opus`、`sonnet`、`haiku`、`fable`を含むモデル）。リレーと`auto_switch`は、会話が使っているモデルを数えます。自分で入力する`ccam next --continue --auto`でモデルを数えるには、`--`のあとにモデルを付けます（`-- --model opus`）。

ccamはアカウントを3つの段階に分けます。

<!-- motion:next-auto -->

1. **余裕あり**：すべての枠が`auto_max_usage`（デフォルトは100）未満。この中から戦略に従って選びます。
2. **超過**：100%未満だが、`auto_max_usage`以上。余裕ありのアカウントが1つもないときだけ使い、その場合は`headroom`戦略で選びます。作業を複数のアカウントに分散するときは、`auto_max_usage`を超えたアカウントを選ぶことになっても、直前に選ばれたアカウントを最後に回します（[後述](#spreading-parallel-work)）。
3. **いっぱい**：100%の枠があるか、5時間の使用量がわからない。選ばれることはありません。ただし`--fallback`と、上限に達したあとに作業を続ける`ccam agent`は、使用量のわからないアカウントを最後に試します。

戦略は[ダッシュボード](/features/dashboard)のSettingsタブで選びます。選んだ戦略は`config.toml`の`auto_strategy`として保存されます。1回のコマンドだけ変えるなら`--strategy`を使います。

| 戦略 | 選ぶアカウント | 向いている用途 |
| --- | --- | --- |
| `headroom`（デフォルト） | 5時間の使用量が最も低いアカウントから3ポイント以内のアカウントのうち、週間の使用量が最も少ないもの。週間の使用量が少なければ12%のアカウントが10%のアカウントより優先されるが、14%のアカウントは優先されない | 今いちばん余裕があるアカウントを使う |
| `expiring` | 5時間の枠が最も早くリセットされるアカウント | 5時間の枠を、使い残したままリセットされる前に使い切る |
| `expiring-weekly` | 週間の枠が最も早くリセットされるアカウント。週間のリセット時刻がわからないアカウントは最後になり、同順位なら5時間の使用量で決める | 週間の枠を、使い残したままリセットされる前に使い切る |
| `balance` | 週間の枠がリセットされるまでの、1日あたりの週間の残り枠が最も多いアカウント。実行中のccamセッションは、それぞれ所属するアカウントの残り枠から差し引いて数える | 複数のセッションで週間の枠を均等に使う |

数値は`ccam usage`と同じ規則に従います。取得から60秒たっていない数値は再利用し、応答しないアカウントやアクセストークンの期限が切れたアカウントは、保存済みの数値で判断します。保存済みの枠のうち、リセット時刻を過ぎたものは0%と数えます。デフォルトの取得元`live`では、各アカウントの問い合わせを最大3秒まで待ち、選ぶ過程でログインを更新することはありません。`usage_source = "claude"`の場合は、Claude Codeが自分で数値を取得し（最大20秒、トークンの期限切れが近ければ50秒）、起動時にトークンを更新します。

Claude Codeがリクエストを拒否した枠は、数値にかかわらず、リセットまで100%と数えます。[ccamプラグイン](/docs/install#claude-code-plugin)がその上限を記録するからです（[上限の記録](/features/usage#the-limit-record)）。そのため、上限に達したばかりのアカウントは、保存済みの数値が古くても、リセット前に再び選ばれることはありません。この扱いがリセットより早く終わるのは、上限に達してから5分以上たって問い合わせた使用量で、その枠に余裕があるとわかった場合だけです。上限リセット（Claude Codeの`/limit-reset`）を使ったあとなどがこれに当たります。

順番に回す方法と違い、`--auto`は、最後に使ったアカウントでもまだ最も余裕があれば、そのアカウントを選ぶことがあります。

## 優先順位

どのアカウントを先に使うか、ccamに伝えられます。アカウントに1以上の整数の優先順位を付けると、番号が小さいアカウントから使います。優先順位は`use_priority = true`のときだけ働くので、値を消さずに無効にできます。[ダッシュボード](/features/dashboard)では、Accountsタブの`p`で選択中のアカウントの優先順位を設定し、Settingsタブの`Use priorities`で優先順位のオンとオフを切り替えます。`config.toml`を直接編集してもかまいません。

```toml
use_priority = true

[[profile]]
name = "personal"
slot = 1
priority = 1   # used first

[[profile]]
name = "work"
slot = 2
priority = 2
```

- **使用量で選ぶ**：余裕のあるアカウント（100%未満で、5時間の使用量がわかっているもの）のうち、優先順位の番号が最も小さいものだけが候補になります。アカウントは、`auto_max_usage`を超えても、上限に達するまで使い続けます。そのあと、`auto_max_usage`と戦略が、上で説明したとおり、優先順位が同じアカウントの中から選びます。最も小さい番号のアカウントがすべて上限に達したら、次の番号を使います。
- **順番に回す**：オプションなしの`ccam next`は、優先順位の順に、そのあと番号順にアカウントを回ります。
- 優先順位のないアカウントは、優先順位のあるすべてのアカウントのあとに回ります。
- 優先順位が選択を決めたときは、理由にそう表示されます：`priority 1; 60% of its 5 hours used, the least`。
- `--fallback`は、使用量がわからないアカウントを、同じ順序で最後に試します。
- 並行作業の分散も、そのまま働きます。直近2分以内に選ばれたアカウントは、優先順位にかかわらず最後に回ります。

## 選ばれないアカウント

`ccam next`、`--auto`、`--fallback`、`ccam pick`、`ccam agent`、`auto_switch`は、次のアカウントを除外します。

- 有効なログインがないアカウント。一度もログインしていない、ログアウトした、ログインの期限が完全に切れた、のいずれかに当たるもの（`ccam login <name>`で直せます）
- `ccam config set <name>.auto false`で、またはダッシュボードのAccountsタブの`t`で、対象から外したアカウント。`ccam <name>`では引き続き起動でき、`auto_switch`も、そのアカウントのセッションが上限に達したときは別のアカウントに移します
- Consoleのログインを含め、APIキーを使うアカウント。プランの上限がないためです（[APIキーのアカウント](/features/api)）
- 使用量で選ぶ場合は、100%のアカウントと、5時間の使用量がわからないアカウント（ただし、上の「いっぱい」の段階で説明した例外があります）
- `claude setup-token`のトークンを使うアカウント。ほかの組織を許可している場合を除きます。ccamはトークンがだれの契約のものかわからないためです（[setup-tokenのアカウント](/features/api#setup-token-accounts)）
- `ccam agent`では、呼び出し元のアカウント（`--pane`を付けたときを除く。[herdrで使う](/features/agent#in-herdr)）

ダッシュボードの`n`と`ccam usage`の最後の行は、使用量の数値だけを見て、ログインは確認しません。そのため、ログインの期限が切れたアカウントを示すことがあります。`ccam next --auto`はそのアカウントを飛ばします。

## 1つの組織の中で選ぶ

使用量で選ぶ場合と`ccam next --continue`は、移動元のアカウントと同じ種類のアカウントの中から選びます。同じClaude TeamまたはEnterpriseの組織のシート同士か、個人プラン（ProとMax）同士です。そのため、会社のアカウントで進めていた作業が個人のアカウントで続くことはなく、その逆もありません。移動元のアカウントとは、`--continue`では会話のアカウント、`ccam next --auto`では最後に使ったアカウント、`ccam pick`ではフォルダーのアカウント、`ccam agent`では呼び出し元のアカウント、ダッシュボードではカーソルがあるアカウントです。

- ccamは、各アカウントの組織を`.claude.json`で確認し、そのファイルに記載がなければ`ccam login`が記録した情報を使います。組織がわからないアカウントは、どのアカウントとも組み合わせられます。
- 同じClaudeアカウントにログインしている2つのフォルダーは上限を共有するので、`cross_org`を設定しても、一方が他方の代わりになることはありません。
- `--cross-org`か、`config.toml`の`cross_org = true`を使うと、ほかの組織のアカウントも選べるようになります。`--fallback`とダッシュボードの`n`が従うのは、`cross_org = true`だけです。
- `auto_switch`は、`cross_org`の設定にかかわらず、組織の外には出ません。
- `/ccam:switch`のあとにほかの組織へ移るときは、必ず確認を求めます（[詳細](/features/next#inside-claude-code)）。

この規則によって使用量で選べるアカウントが残らないときは、ccamが`` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``と表示して知らせます。

## 並行作業の分散

新しいジョブの使用量が数値に表れるまでには時間がかかるので、そのままでは、同時に起動したワーカーがすべて同じアカウントを最も余裕があるものと見なしてしまいます。そこで`ccam pick`と`ccam agent`は、選んだアカウントを毎回`~/.local/state/ccam/picks/<name>`に記録し、直近2分以内に選ばれたアカウントをほかのアカウントのあとに回します。こうして、余裕のあるアカウントが十分にある間は、同時に起動したワーカーがそれぞれ別のアカウントを受け取ります。余裕のあるアカウントがすべて最近選ばれていた場合、それ以降のワーカーは、最近の選択を数えに入れたうえで、各アカウントに残っている余裕に応じて振り分けます（[しくみ](/features/pick#how-it-works)）。`auto_switch`も、セッションの移動を同じように記録します。

選択はロック（`~/.local/state/ccam/picks.lock`）のもとで1つずつ行うので、同時に始まった2つのスクリプトも互いの選択がわかります。選んでもアカウントが予約されるわけではありません。上限に達しても完了させる必要があるジョブには`--fallback`を付けてください。`balance`戦略も、実行中のセッションをそれぞれのアカウントの残りから差し引いて数えるので、セッションを分散させる効果があります。

## auto_switchが選ぶとき

[`auto_switch`](/features/auto-switch)は、`--auto`と同じように使用量でアカウントを選びます（`auto_max_usage`、`auto_strategy`、会話のモデル）。候補は、移動元と同じ種類のアカウントです。さらに、移動先のアカウントは次の条件をすべて満たす必要があります。

- Claude Codeが更新できるログインでログインしている
- 移動元と同じClaudeアカウントにログインしていない
- APIキーを使っていない
- ccamがプランを把握している
- ccam自身の使用量の問い合わせでわかる範囲で、使用量クレジットが有効になっていない
- Claude Codeでこのフォルダーを信頼している
- 会話がエージェントとして動いている場合は、移動元のアカウントとエージェントを共有している。具体的には、`agents`フォルダー、`plugins`フォルダー、`settings.json`のそれぞれが、（グループを通じて）まったく同じものか、両方ともないこと

直近2分以内に別のセッションの移動先になったアカウントは、ほかのアカウントのあとに回します。選択は約6秒以内に終える必要があり、使用量の問い合わせがそれより長くかかると、セッションは移動しません。`usage_source = "claude"`の場合、`auto_switch`は保存済みの数値だけで判断します。このときccamは使用量クレジットが有効かどうかを判断できないので、無効とみなします。

## 余裕のあるアカウントがないとき

使用量で選んで何も見つからなかった場合、ccamは終了コード75（`EX_TEMPFAIL`）で終了するので、スクリプトは「あとで再試行」と失敗とを区別できます。順番に回す方法では、代わりに`no logged-in account other than <name>`と表示してコード1で止まります。ログイン済みのアカウントが1つもなければ`no logged-in account to pick`、すべてのアカウントがいっぱいか使用量がわからなければ`` no account with known usage and headroom (see `ccam usage`) ``と表示します。

`--wait`を付けると、`ccam next --auto`、`ccam pick`、`ccam agent`は終了せずに待ちます。ccamは`ccam: no account has room; waiting until 15:10`と表示し、いっぱいのアカウントの中で最も早いリセットまで（使用量の問い合わせに新しい枠が表れる、リセット時刻の30秒後まで）待ってから、改めて選びます。リセット時刻がわかるアカウントがなければ、10分後にもう一度確認します。`--wait`だけなら最長5時間待ち、`--wait=2h`のように上限を指定できます。値は`=`のあとに書きます。時間内に空きが出なければ、ccamは75で終了します。`--fallback`も、アカウント名の前に`--wait`を付ければ同じように待ちます（[詳細](/features/next#run-again-at-the-limit)）。

`auto_switch`は待ちません。余裕のあるアカウントがほかになければ、Claude Codeがいつもどおり上限を処理します（[表示される内容](/features/auto-switch#when-nothing-moves)）。

## 設定

すべてのアカウントに適用する設定は、`config.toml`の先頭、最初の`[[group]]`、`[[profile]]`、`[[folder]]`より上に書きます。それらより下に書いた設定はそのテーブルの一部になってしまうので、ccamは起動のたびに警告し、設定を保存するコマンドは、その設定を移動するまで実行を拒否します。`ccam config set <setting> <value>`を使うと、ファイルを開かずに設定を変更できます。

```toml
# ~/.config/ccam/config.toml
auto_max_usage = 80        # keep 20% of each account for interactive work
auto_max_weekly = 97       # a line of its own for the weekly windows
auto_strategy = "expiring" # or "headroom" (the default), "expiring-weekly" or "balance"
cross_org = false          # true: --auto, pick and agent may choose in other organizations
use_priority = true        # each account's priority = N counts (lower first)
```

| 設定 | 1回のコマンドだけで指定 | デフォルト |
| --- | --- | --- |
| `auto_max_usage` | `--max-usage <1-100>` | 100 |
| `auto_max_weekly` | なし | なし：`auto_max_usage`がすべての枠に適用される |
| アカウントの`max_usage` | `--max-usage <1-100>` | なし：`auto_max_usage`が適用される |
| アカウントの`auto` | なし | `true` |
| `auto_strategy` | `--strategy headroom\|expiring\|expiring-weekly\|balance`、またはダッシュボードのSettingsタブ | `headroom` |
| `cross_org` | `--cross-org` | `false` |
| `use_priority` | なし | `false` |

## 関連項目

- [上限に達したときの続け方](/features/next)
- [アカウントの自動切り替え](/features/auto-switch)
- [すべてのアカウントの使用量](/features/usage)
- [スクリプト用のアカウント選び](/features/pick)
- [別のアカウントで動くサブエージェント](/features/agent)
