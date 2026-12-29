---
title: "すべてのアカウントの使用量"
description: "ccam usageは、すべてのClaude Codeアカウントの5時間、週間、モデルごとの上限を一度に表示します。ccam statuslineは、アカウントと使用量をClaude Codeに表示します。"
updated: 2026-12-30
order: 3
translation: machine
sourceHash: "2df40c687862"
---

`ccam usage`は、すべてのアカウントについて、それぞれの上限をどれだけ使ったかを一度に表示します。対象は5時間の上限、週間の上限、そしてFableのようなモデルごとの週間の上限です。長いタスクを始める前や、上限が近いとClaude Codeが知らせてきたときに使えば、どのアカウントに余裕が残っているかがわかります。`ccam statusline`は、作業中のClaude Codeのステータスラインにアカウント名と使用量を表示します。使用量のもとになったトークンと推定コストを知りたいときは、`ccam ccusage`ですべてのアカウントの会話を対象に[ccusage](https://ccusage.com)を実行できます（[後述](#tokens-and-costs-ccam-ccusage)）。

## 使い方

### すべてのアカウントをまとめて確認する

```sh
ccam usage
ccam u
```

`ccam usage`（省略形は`ccam u`）は、すべてのアカウントの使用量を問い合わせ、各上限をどれだけ使ったかを表示します。引数は取りません。使用量のキャッシュ以外は何も変更しないので、`--dry-run`も付けられます。

```console
$ ccam usage
 1 personal  9h 36m ago (cached)
   5-hour   ░░░░░░░░░░░░░░░░░░░░   0%
   Weekly   ██████████████░░░░░░  70%  resets in 2d 16h
   Fable    ██░░░░░░░░░░░░░░░░░░  12%  resets in 2d 16h
 2 work      just now (cached)
   5-hour   █████░░░░░░░░░░░░░░░  24%  resets in 2h 29m
   Weekly   ████████░░░░░░░░░░░░  41%  resets in 3d 11h
   Fable    ███████████░░░░░░░░░  55%  resets in 5d 2h
 3 side      access token expired; `ccam side` renews it when it starts
→ Most headroom: personal   (open it with ccam next --auto)
```

各アカウントの先頭行には、番号、名前、数値がどれくらい前のものかが表示されます。`(cached)`は、数値をエンドポイントから取得したのではなく、保存済みのファイルから読んだことを示します。その下には上限ごとに1行ずつ、20マスのバー、使用率、枠がリセットされるまでの時間が並びます。順番は`5-hour`、`Weekly`（全モデル共通）、そして`Fable`のようなモデルごとの週間の枠です。アカウントにない枠は`-`と表示されます。使用率は80%で黄色に、100%で赤に変わります。ターミナルでは、すべてのアカウントがまず`fetching…`として一度に表示され、応答が届いたアカウントから行が描画されます。

枠がいっぱいでClaude Codeがリクエストを拒否した場合、その枠はリセットまで100%と表示されます。例外は、上限に達してから5分以上たって行った問い合わせで、その枠に再び余裕があるとわかった場合だけです（[上限の記録](#the-limit-record)）。

ログインしていないアカウントには`not logged in → ccam login <name>`、APIキーのアカウントには`no limits (API)`と表示されます。ログインの期限切れについては[後述](#expired-logins)します。

最後の行はアカウントが2つ以上あるときだけ表示され、[`ccam next --auto`](/features/next)が開くアカウントを示します。選び方もほぼ同じで、`auto_max_usage`、`auto_strategy`、`use_priority = true`のときの[優先順位](/docs/account-selection#priority)、実行中のセッション、最後に使ったアカウントの組織を考慮し、100%の枠があるアカウントは選びません（[ccamがアカウントを選ぶしくみ](/docs/account-selection#choosing-by-usage)）。ただし`ccam next --auto`と違ってログインは確認しないので、ログインの期限が切れたアカウントが示されることもあります。デフォルトの`headroom`戦略では`→ Most headroom: <name>`と表示され、`expiring`、`expiring-weekly`、`balance`のとき、または優先順位で選ばれたときは`→ next --auto picks personal: its 5-hour window resets first, in 1h 12m (40% of its 5 hours used)`のように理由も示されます。上限に達したときにそのアカウントで作業を続ける方法は、[上限に達したときの続け方](/features/next)と[アカウントの自動切り替え](/features/auto-switch)を参照してください。

### 数値を継続して表示する

```sh
ccam usage --watch
ccam usage --watch=10
```

`--watch`はCtrl+Cを押すまで60秒ごとに表示を描き直し、`--watch=10`なら10秒ごとに描き直します。0以下の値も60とみなします。値は`=`のあとに書きます。`--watch 10`のように書くと、ヒントを表示して受け付けません。

### 余裕のあるアカウントを先に表示する

```sh
ccam usage --usable-first
```

`--usable-first`を付けると、余裕のあるアカウントを先に、次に上限に達したアカウントを（再び使えるようになるのが最も早いものから順に）、最後に使用量がわからないアカウントを並べます。付けない場合は、番号順です。

週間の行の末尾には、そのアカウントが週の枠で使った割合が、週の経過した割合より15ポイント以上多いとき、`ahead of pace`と表示されます。週の最初の日は表示されません。

### 詳細表示とJSON

```sh
ccam usage -v
ccam usage --json
```

`-v`（`--verbose`）は、各アカウントの下に`source:`の行を追加し、数値の取得元（使用量エンドポイント、Claude Code、ステータスライン、保存済みのファイル、Claude Codeが報告した使用量の上限）を示します。上限の記録が数値を上書きしている場合は、続けて`Weekly full: Claude Code reported the usage limit 1h 0m ago, so 100% until the reset`のような行が表示されます。

`--json`は、スクリプト向けに結果をJSONで出力します。項目は`name`、`slot`、`status`、`limits`（アカウントで使用量クレジットが有効なら`credits`を含む）、`source`、`at`、`error`で、上限の記録で枠が100%になっている場合は`limited`と`limited_windows`も加わります。アカウントがなければ`[]`を出力します。

### 数値の取得元を選ぶ

```sh
ccam usage --source cache
ccam usage --source claude
ccam usage --no-cache
```

`--source`で、ccamが数値をどこから取得するかを決めます。

- `live`：各アカウントのログインを使って、使用量エンドポイントに問い合わせます。`config.toml`の`usage_source`で別の値を指定していなければ、これがデフォルトです。
- `claude`：Claude Codeに使用量を問い合わせてもらうので、ccamはトークンを送りません（[後述](#usage-from-claude-code-itself)）。
- `cache`：保存済みの数値だけを表示し、ネットワークにはアクセスしません。

それ以外の値を指定すると、`--source must be live, claude or cache`と表示して失敗します。取得してから60秒たっていない結果は、問い合わせ直さずにそのまま使います。`--no-cache`を付けると必ず問い合わせ直しますが、リクエストが多すぎてエンドポイントから待つよう指示されたアカウントは例外です（[数値の取得元](#where-the-numbers-come-from)）。

### Claude Code自身に使用量を問い合わせる

`config.toml`の先頭（最初の`[[group]]`、`[[profile]]`、`[[folder]]`より上）に`usage_source = "claude"`を書くか、`--source claude`を指定すると、ccamはログイントークンを一切読みません。アカウントごとに、そのフォルダーで`claude -p --input-format stream-json --output-format stream-json --verbose --safe-mode --no-session-persistence`を起動し、Claude Codeの`get_usage`リクエストを標準入力に送ります（Claude Code 2.1.270以降）。Claude Codeは自分のログインで使用量を問い合わせ、5時間、週間、モデルごとの枠を返します。

`--safe-mode`を付けているので、アカウントのフック、MCPサーバー、プラグインは起動せず、セッションも保存されません。アカウントごとにClaude Codeを1回起動する（約1秒かかる）ので、この取得元は`live`より遅くなります。問い合わせはすべてのアカウントに同時に行い、それぞれのタイムアウトは20秒です。60秒のキャッシュも通常どおり使われます。

アクセストークンの期限が切れているか、5分以内に切れるログインには、50秒まで待ちます。Claude Codeは起動時にトークンを更新するので、更新を途中で打ち切るとログインが失われるおそれがあるからです。ccamが問い合わせをあきらめるときは、そうした更新をさらに5秒待ってからSIGTERMでClaude Codeに終了を求め、Claude Codeはこれを受けると、始めた更新のためにさらに2秒待ちます（WindowsにはSIGTERMがないため、プロセスを強制終了します）。

ログインの期限が完全に切れている場合は、Claude Codeを起動せずに`` login expired → `ccam login <name>` ``と表示します。Claude Codeはこのリクエストを実験的な機能としているため、いずれ応答しなくなるかもしれません。その場合、ccamは保存済みの数値を表示し、`ccam doctor`がそのことを報告します。Claude Codeが自分の問い合わせに失敗したと答えた場合も、ccamは上限のないプランとして扱わず、`the usage endpoint gave Claude Code no usage (it may be refusing lookups for now)`と一緒に保存済みの数値を表示します。

Claude Codeはアカウントのフォルダーに書き込むので、`--dry-run`ではClaude Codeを起動せず、代わりに保存済みの数値を表示します。`usage_source`に指定できるのは`live`か`claude`で、`cache`は`--source`でしか選べません。

### 別のコンピューターの使用量

```sh
ccam usage --json | ssh laptop ccam usage import - --hold 10m
```

複数のコンピューターで同じアカウントを使っている場合は、そのうち1台がすべてのアカウントの使用量を問い合わせれば足ります。`ccam usage import`は、`ccam usage --json`の出力をファイルから、または`-`を指定して標準入力から読み取り、メールアドレスと組織でアカウントを対応付けます。ログインは読み取りも送信もしません。`--hold 10m`を付けると、受け取る側のコンピューターが、それらのアカウントを自分で問い合わせるのを10分間（最長1時間）控えます。`--hold 0`なら、この控えを終わらせます。1時間より古い出力は受け付けません。受け取る側のコンピューターでClaude Codeが報告した上限は、そのまま残ります。

## ログインの期限切れ

アクセストークンの有効期間は数時間で、Claude Codeが起動時に更新します。`ccam usage`が代わりに更新しないのは、Claude Codeのセッションが使っている最中にログインを更新すると、そのセッションがサインアウトされるおそれがあるからです。アクセストークンの期限が切れたアカウントには、保存済みの数値があればその上に``access token expired; `ccam <name>` renews it when it starts``と表示されます。`ccam <name>`で一度起動すればClaude Codeがトークンを更新します。`--refresh`を付けても更新できます。[ダッシュボード](/features/dashboard)も、`--refresh`と同じように期限切れのトークンを更新します。リフレッシュトークンの期限が切れたか、サーバーに拒否されたあとにClaude Codeがログインを消去して、ログインの期限が完全に切れた場合は`` login expired → `ccam login <name>` ``と表示され、ログインし直す必要があります。

```sh
ccam usage --refresh
```

`--refresh`を付けると、期限切れのアクセストークンを更新します。macOSのキーチェーンに保存されたログインは、ccamがアカウントのフォルダーで少しの間起動するClaude Codeが更新します。そのため、実行中のアカウントやインポートしたアカウントにも使え、たいていは数秒で終わります（最大50秒）。それ以外のログインはccamが自分で更新しますが、対象はClaude Codeのセッションが動いていないアカウントだけで（セッションの起動方法は問いません）、インポートした`~/.claude`は更新しません。こちらは最大30秒かかることがあります（[トークンの更新](#renewing-tokens)）。ログイントークンを書き換えるので、`--dry-run`とは一緒に使えません（`--dry-run cannot be combined with --refresh, which rewrites login tokens`）。

## ステータスラインでの使用量表示

```sh
ccam statusline install
```

これで、Claude Codeのステータスラインにアカウント名と使用量が表示されます。たとえば次のとおりです。

```text
[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h
```

枠ごとに8マスのバー（1マスを8分の1単位で塗ります）、使用率、`↻`に続けてリセットまでの残り時間（`42m`、`1h52m`、`4d3h`）が表示されます。バーと使用率は、70%未満が緑、70%以上が黄、90%以上が赤です。`NO_COLOR`を設定している場合は色が付きません。`Fable`は、アカウントのFableの週間の上限です。ccamが保存済みの数値から取得し（ステータスラインが使用量エンドポイントに問い合わせることはありません）、その数値にFableが含まれていて、リセット時刻をまだ過ぎていない場合にだけ表示されます。保存済みの数値が1時間より古いと、ccamはFableを薄く表示します。ただし、[上限の記録](#the-limit-record)で100%になっている場合は薄くしません。薄い表示は`NO_COLOR`でも変わらないので、古い数値が最新に見えることはありません。使用量が90%以上になると、`→ ccam next --auto --continue`も提案します。ただし、自分で設定したステータスラインのコマンドをラップしている場合は提案しません。アカウントにすでにステータスラインのコマンドがある場合は、そのコマンドを残して先頭にアカウント名を付けます。ステータスラインのコマンドは数値も保存するので、エンドポイントが応答しないときは`ccam usage`がその数値を使います（[ステータスラインからの収集](#the-status-line-collector)）。

`ccam statusline install`にオプションはありません。すべてのアカウントの`settings.json`に`ccam statusline`というコマンドを書き込みます。このコマンドはClaude Codeのステータスライン用のJSONを標準入力から読み取ります。オプションは`--wrap <command>`だけで、既存のステータスラインのコマンドを指定すると、その出力の1行目の先頭にアカウント名が付きます。どちらも`--dry-run`は受け付けず、`` --dry-run is not supported by `ccam statusline`; nothing was changed ``と表示します。

## トークンとコスト：`ccam ccusage`

`ccam usage`が示すのは、アカウントが各上限をどれだけ使ったかです。一方[ccusage](https://ccusage.com)は、Claude Codeの会話ログからトークン数と推定コストを集計します。ccusageを単独で使うと、Claude Codeのログを`~/.claude`と`~/.config/claude`（または`CLAUDE_CONFIG_DIR`で指定したフォルダー）でしか探さないため、見えるccamのアカウントは、`~/.claude`をその場所のままインポートしたものだけです。`ccam ccusage`は、会話があるすべてのアカウントのフォルダーを`CLAUDE_CONFIG_DIR`に設定してccusageを実行するので、1つのレポートで全アカウントをまとめて見られます。

```sh
ccam ccusage
ccam ccusage daily --breakdown
ccam ccusage claude monthly --json
```

`ccam ccusage`だけを実行すると、すべてのアカウントを対象にccusageの日別レポートを表示します。ccamはまず自分のオプションを読み、それ以外の最初の引数以降は、入力したとおりにccusageに渡します。たとえば`daily --breakdown`はモデルごとのコストを追加し、`claude monthly --json`はClaude Codeだけを月別にJSONで表示します。`ccam ccusage -- --help`はccusage自身のヘルプを表示します。ccamが書き換えることがある引数は`--config`だけで、これは`bun x`と`npx`のためです（後述）。

```sh
ccam ccusage -a work blocks --active
ccam ccusage -a work,side weekly
```

`-a`（`--account`）を付けると、指定したアカウントだけをレポートの対象にします。名前でも番号でも指定でき、カンマで区切っても、オプションを繰り返してもかまいません。`blocks --active`は現在の5時間のブロックを表示します。ブロックはアカウントごとに別々なので、アカウントを1つだけ指定してください。

`PATH`にBunがある場合、ccamは`bun x --bun ccusage`を実行します。Bunは、インストール済みの`ccusage`を実行するか、npmから取得して実行し、Node.jsは起動しません。Bunがない場合、ccamは`ccusage`がインストールされていればそれを実行し、なければ`npx ccusage@latest`を実行して取得します。Bunと`npx`は今いるフォルダーではなくccam自身のフォルダー（`~/.local/state/ccam/ccusage`）で起動するので、今いるフォルダーのプロジェクトが、`node_modules/.bin`、`package.json`の`bin`、`.npmrc`のレジストリを使って、実行されるものを差し替えることはできません。`ccam --dry-run ccusage`は、実行する代わりに、そのフォルダーへの`cd`を含めて実行するはずのコマンドを表示します。どれも使えない場合は、Node.js、Bun、ccusageのいずれかをインストールするよう案内します。LinuxとmacOSではccamがccusageに置き換わり、Windowsではccamがccusageの終了を待って、その終了コードで終了します。WSLでは、Windowsのドライブ上にある`ccusage`、`bun`、`npx`は使いません。それらはアカウントのフォルダーが見えないWindowsのプログラムとして動いてしまうからです。WSLでWindowsの`ccusage`のほうが先に見つかる場合、ccamはLinuxにインストールされたものを起動するか、Bunに取得させます。

- レポートの対象は、フォルダーに会話がある（`projects`フォルダーがある）アカウントです。複数のアカウントがグループで共有している会話は、1回だけ数えます。
- `-a`で、グループで履歴を共有しているアカウントを指定すると、グループ全体の会話が対象になり、ccamは誰の会話が含まれるかを表示します（`ccam: work shares its conversation history with personal, so the report counts their conversations too`）。
- ツールを1つ指定しない限り、ccusageは見つけたほかのコーディングツール（Codexなど）も報告します。`ccam ccusage claude daily`なら、Claude Codeだけになります。
- ccamから実行したccusageは、設定（`ccusage.json`）を`./.ccusage`とアカウントのフォルダーからしか読みません。別のファイルを使うには`--config`で指定します（`ccam ccusage daily --config ~/.config/claude/ccusage.json`）。Bunと`npx`はccam自身のフォルダーで起動するので、`./.ccusage/ccusage.json`があってファイルを指定していない場合は、ccamがそれを`--config`で渡します。相対パスで指定した`--config`は、フルパスに直して渡します。このときccusageは、`--pi-path`などほかの相対パスをccamのフォルダーから読むので、それらはフルパスで指定してください。
- ccusageはパスにカンマを含むフォルダーを2つのフォルダーとして読んでしまうため、ccamはそのフォルダーを拒否してアカウント名を示します。そのアカウントは`-a`で対象から外してください。
- `ccusage`はccamのコマンドなので、ccusageという名前のアカウントは`ccam run ccusage`で起動します。`ccam doctor`もそのことを知らせます。

## プロンプトごとのトークン：`ccam tokens`

```sh
ccam tokens
ccam tokens --hours 72 --limit 0
ccam tokens -a work --json
```

`ccam tokens`は、このコンピューター上の会話から、直近24時間に送受信したトークン数を、まずアカウントごとに、続いて直近25件のプロンプトごとに数えます。`--hours`でさらに前までさかのぼり、`--limit`で一覧に出すプロンプトの数を指定し（0なら合計だけ）、`-a`で1つのアカウントに絞ります。表示するのは数値、時刻、モデル、プロジェクトのフォルダー名だけで、プロンプトや応答の本文は表示しません。ほかのプログラムは必要ありません。日別、週別、月別のレポートを見るには`ccam ccusage`を使ってください。時間の経過に伴う傾向は、ダッシュボードの[Tokensタブ](/features/dashboard#the-tokens-tab)で、時間ごと・日ごとのトークン数として確認できます。

`COST`は、そのトークンをClaude APIの定価で計算した米ドルの金額で、リクエストごとに、入力、キャッシュの読み込み、キャッシュへの書き込み、出力を、応答したモデルの価格で計算します。比べるための目安で、サブスクリプションがこの金額で請求されることはありません。金額のあとの`+`は、価格がccamにわからないモデルへのリクエストを除いた金額であることを、`-`は、すべてのリクエストがそうであることを表します。価格はccamに同梱されているので、新しいモデルの価格は`ccam update`で入ります。

アカウント間で履歴を共有している場合、ccamはClaude Codeが会話に書き込んだアカウントと、ccamが自分で移した会話の記録をもとにします。どちらでもアカウントがわからないリクエストは、`?`として一覧に出ます。別のアカウントで手動で再開した会話は、最初のアカウントの分として数えます。

## しくみ

### 数値の取得元

数値の取得元は3つあります。

- Anthropicの使用量エンドポイント`GET https://api.anthropic.com/api/oauth/usage`。各アカウント自身のログインで呼び出します。公開ドキュメントはなく、変更される可能性がありますが、形式が変わったときは`ccam doctor`が知らせます。
- Claude Codeがステータスラインのコマンドに渡す値。`ccam statusline`が保存します。
- Claude Code自身による問い合わせ。`usage_source = "claude"`のときに使います（[前述](#usage-from-claude-code-itself)）。

ccamはすべてのアカウントに同時に、それぞれ個別に問い合わせ、応答があったアカウントからすぐに行を描き直します。接続を待つのは最大2秒で、1つのアカウントにかける時間は合計3秒までです。失敗したアカウントや時間内に応答しなかったアカウントは保存済みの数値を表示するので、1つの遅いアカウントがほかのアカウントを待たせることはありません。リダイレクトされるとトークンが別の場所に送られてしまうため、リダイレクトはたどらず、応答は最大1MBまでしか読みません。

<!-- motion:usage-fetch -->

`personal`と`work`は時間内に応答したので、最新の数値が表示されます。`side`は3秒より長くかかったので、代わりに保存済みの数値が表示されます。そのあとccamはアカウントごとのブロックを描画し、最後の行に示すアカウントを選びます。

1つのアカウントについて、ccamは次の順に確認します。

<!-- motion:usage-cache -->

1. `--source cache`なら、すぐに保存済みの数値を使います。
2. `--no-cache`がなければ、`~/.local/state/ccam/usage/<name>.json`にあるエンドポイントの結果が計測から60秒未満の場合、それを使います。このときは現在の時刻を基準に判断するので、その後リセットされた枠は0%と表示し、時計より先の日付のファイルは新しいものとみなしません。`ccam usage`を続けて2回実行しても、リクエストはアカウントごとに1回で済みます。
3. `.credentials.json`（またはmacOSのキーチェーン）からログインを読み取ります。内容は変更せず、読むのは`claudeAiOauth`の部分だけです。サブスクリプションのログインがなければ`not logged in`、`.claude.json`にAPIキーがあれば`no limits (API)`になります。リフレッシュトークンの期限が切れたログインや、Claude Codeが消去したログインは`` login expired → `ccam login <name>` ``と表示し、問い合わせはしません。
4. 期限切れのアクセストークンは使いません。`--refresh`がなければ、そのアカウントは``access token expired; `ccam <name>` renews it when it starts``と一緒に保存済みの数値を表示します。
5. ここまでに当てはまらなければ、エンドポイントを呼び出します。401や403はログインの期限切れ（`login expired: authentication failed (401)`）、それ以外のステータスや読み取れない応答はエラーとして扱い、どちらの場合も保存済みの数値に切り替えます。Ctrl+Cで中断した問い合わせには`cancelled`と表示します。429は、このアカウントについてエンドポイントが受けたリクエストが多すぎるという意味です。ccamは次に問い合わせる時刻（`Retry-After`の値、なければ5分後、最長で1時間後）を`<name>.pause`に書き込み、保存済みの数値を`rate limited by the usage endpoint; asking again after 15:10`と一緒に表示します。その時刻までは、`--no-cache`を付けても、そのアカウントについてはエンドポイントを呼び出しません。すぐに問い合わせ直しても、レート制限が長引くだけだからです。
6. 正常な応答は、計測した時刻と一緒に`<name>.json`に書き込みます。

保存済みの数値を表示するときは、最も新しい問い合わせ結果（`<name>.json`、またはClaude Codeによる問い合わせの`<name>.claude.json`）を使います。そのあとに`<name>.statusline.json`が書き込まれていれば、ステータスラインの5時間と週間の枠でその結果を上書きします。ステータスラインにはないモデルごとの枠は、問い合わせ結果に保存された値のままです。数値の保存後にリセットされた枠は、古い使用率がもう当てはまらないので0%と表示します。上の例で`personal`がリセット時刻なしで`0%`と表示されているのは、このためです。

エンドポイントの応答には2つの形式があります。新しい形式には`limits`配列があり、`session`（5時間）、`weekly_all`、`weekly_scoped`（モデルごと）の項目が入っています。古い形式には`five_hour`、`seven_day`、`seven_day_opus`、`seven_day_sonnet`のオブジェクトがあります。ccamは両方を読み、`limits`配列を優先して、足りないところを古いオブジェクトで補います。上限が1つも含まれない応答は形式の変更として扱い、`ccam doctor`がそのことを知らせます。

### 上限の記録

Claude Codeが使用量の上限でターンを止めると、[ccamプラグイン](/docs/install#claude-code-plugin)のフックが、拒否されたリクエストを会話から読み取ります。読み取るのは、どの枠がいっぱいになったか（5時間、週間、Opus、Sonnet、Fable）と、その枠がいつリセットされるかです。フックはそれを`~/.local/state/ccam/usage/<name>.limit.json`に書き込みます。ccamは、どの取得元から得た情報よりもこの記録を優先します。記録にある枠は、保存済みの数値がどれだけ古くても低くても、リセットまで100%として扱います。そのため、`ccam next --auto`、`ccam pick`、`--fallback`、[`auto_switch`](/features/auto-switch)が、リセット前にそのアカウントを再び選ぶことはありません。

上限は、リセット時刻より前に解除されることがあります。たとえば上限リセット（Claude Codeの`/limit-reset`）を使った場合です。そのため、上限に達してから5分以上たって使用量エンドポイントに問い合わせた結果（ccamの問い合わせでもClaude Codeの問い合わせでもかまいません）で、その枠が100%未満になっていれば、その枠については記録よりその結果を優先します。ステータスラインの値はこれに含めません。5分待つのは、拒否されたばかりのアカウントが、まだ上限を反映していない数値をもとに再び選ばれないようにするためです。

ほかに何も情報がなければ、記録だけがそのアカウントの表示になります（`-v`では`source: the usage limit Claude Code reported`）。フックは、無人のセッション（`-p`での実行とバックグラウンドセッション）については記録を書きません。ただし`ccam agent`は、自分の実行が達した上限を記録します。組織が設定した停止（たとえば組織の使用量が尽きた場合や、グループの上限が$0の場合）も、管理者がいつでも解除できるので記録しません。別のClaudeアカウントに`ccam login`でログインすると、記録は破棄されます。ファイルを削除しても記録は消えます。

### トークンの更新

リフレッシュトークンは使うたびに入れ替わります。更新すると新しいリフレッシュトークンが発行され、古いものは無効になります。同じアカウントでClaude Codeが動いているときにccamがログインを更新すると、そのセッションはサインアウトされてしまいます。そのため`ccam usage`はトークンを読むだけで、`--refresh`を付けない限り書き込みません。

ccamがmacOSのキーチェーンに書き込むことはありません。キーチェーンにある期限切れのログインについては、[前述](#usage-from-claude-code-itself)のリクエストを付けて、アカウントのフォルダーでClaude Codeを起動します。Claude Codeは起動時に、自分のロックを取ったうえでログインを更新するので、アカウントの実行中のセッションはログインしたままです。そのあとccamは、更新されたトークンで使用量エンドポイントに問い合わせます。1つのログインについて更新が同時に走るのは1回だけで、その間は`ccam rename`、`remove`、`logout`が実行を拒否します。Ctrl+Cを押したとき、始まっている更新には、ccamがClaude Codeに終了を求める前にさらに5秒の猶予を与えます。それでもログインの期限が切れたままなら、そのアカウントには`token not renewed: still expired after running Claude Code`と表示されます。

`.credentials.json`にあるログインについては、ccamは次のように動きます。

1. `ccam import`でその場所のまま登録したアカウントは更新しません。素の`claude`が、ccamの知らないところでそのログインを使っている可能性があるからです。
2. ロックファイル`~/.local/state/ccam/locks/profile-<name>.refresh.lock`を取得し、2つのccamプロセスが同じトークンを二重に更新しないようにします。ロックが取られている間、そのアカウントには`token not renewed: another ccam process is using this login right now (a refresh, rename, remove or logout)`と表示されます。`ccam rename`、`remove`、`logout`もこのロックを取得するので、更新の最中はこれらのコマンドを実行できません。
3. ロックを取得した状態で、そのアカウントのセッションが動いていれば更新しません。セッションの起動方法は問いません（ccam経由、素の`claude`、IDE、バックグラウンドセッションと、その裏で自分でログインを更新するデーモン）。別のプロセスがすでにトークンを更新していれば、リクエストを送りません。
4. Claude Codeがアカウントのフォルダーで自分の更新用のロック（`.oauth_refresh.lock`、`<folder>.lock`）を取っている間は、何も送りません。そのときはClaude Codeがそのログインを更新している最中だからです。
5. リフレッシュトークンをトークンエンドポイントにPOSTし、応答を最大30秒待ちます。これはClaude Codeが自分の更新で待つ時間と同じです。一度送ったリクエストは、Ctrl+Cを押しても中断しません。サーバーがすでにリフレッシュトークンを入れ替えている可能性があり、新しいログインはその応答でしか受け取れないからです。Ctrl+Cやハングアップでほかの問い合わせは終了し、応答を保存した時点でccamも終了します（Ctrl+Cの場合の終了コードは130）。
6. Claude Codeの書き込みロック（`.storage-write.lock`）を取得して保存し、その時点の`.credentials.json`のうちトークンの項目だけを変更します。その間にClaude Codeが書き込んだもの（MCPのサインインなど）や、Claude Codeが更新したログインはそのまま残り、ログアウトが取り消されることもありません。応答に新しいリフレッシュトークンの有効期間が含まれていれば、Claude Codeと同じく`refreshTokenExpiresAt`として保存します。

更新できなかった場合は、アカウントの行か保存済みの数値の上にその理由を表示します。たとえば`token not renewed: a session is running`です。リクエストは送ったものの応答を使えなかった、または保存できなかった場合は`login may be lost: …`と表示し、その後Claude Codeからログインを求められたら`ccam login <name>`を実行するよう案内します。

### ステータスラインからの収集

Claude Codeはステータスラインのコマンドを実行し、JSONドキュメントをパイプで渡します。ccamはそこからモデル名と`rate_limits`を読み取ります。

<!-- motion:usage-statusline -->

1. ccamがClaude Codeを起動するときに設定する`CCAM_PROFILE`から、アカウントを特定します。この変数がなければ、`CLAUDE_CONFIG_DIR`をアカウントのフォルダーと照合します。
2. `rate_limits.five_hour`と`rate_limits.seven_day`を読み取ります。APIキーのアカウントや、セッションの最初の応答より前では、JSONにレート制限の情報がありません。その場合は何も保存しません。
3. `~/.local/state/ccam/usage/<name>.statusline.json`に書き込みます。エンドポイントが応答しないとき、`ccam usage`はこのファイルを使います。
4. `[name] model  5h <bar> N% ↻<left>  7d <bar> N% ↻<left>`を出力します。モデル名が不明なときはモデル名を、使用量が不明な枠はその枠を省きます。保存済みの数値にFableの枠がある場合（リセット時刻をまだ過ぎていないもの）は、その後ろに`Fable <bar> N% ↻<left>`が続きます。また、この先のリセット時刻がわからない枠では、`↻`の部分を省きます。`--wrap`を付けた場合は、同じ入力で指定したコマンドを`sh -c`で実行し、Claude Codeがステータスラインを表示するのと同じ形で出力します。空でないすべての行を表示し、最初の行の先頭に`[name]`を付けます。コマンドが失敗した場合は、アカウント名だけを表示します。Windowsでは、Claude Codeと同じ方法でコマンドを実行します。Git Bashがインストールされていればそれを使い、なければPowerShellを使います。
5. 5時間または週間の使用量が90%以上で、ほかにもアカウントがある場合は、行の下の2行目に`→ ccam next --auto --continue`を表示します（例：`[work] Opus  5h ███████▌ 93% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`）。ラップしたコマンドの出力には、この案内は付きません。

ラップしたコマンドには、ccam独自の制限時間はありません。Claude Codeはステータスラインのコマンドに10分の猶予を与え、新しい更新が始まると実行中のものを止めるので、遅いコマンドもccamなしの場合と同じように表示されます。Claude Codeがccamを終了させると、コマンドも終了します（LinuxとmacOSでは、そのコマンドが起動したすべてのプロセスも終了します）。

`ccam statusline install`は各アカウントの`settings.json`に`statusLine`を書き込み、`padding`、`refreshInterval`、`hideVimModeIndicator`など、オブジェクト内のほかのキーは残します。アカウントにすでにステータスラインのコマンドがある場合は、そのコマンドを`--wrap '<old command>'`として残します。Windowsでは、どちらのシェルでも引用符が要らない`--wrap-base64 <base64>`として残します。ステータスラインがすでにccamを実行している場合（別のパスから実行していたり、古いバージョンが書いた引用符の付け方だったりする場合）は、ラップせずに置き換え、そのccamがラップしていたコマンドは残します。

Windowsでは、ccamへのパスをスラッシュ区切りで書き、ホームフォルダーは`~`で表します（`~/.local/bin/ccam.exe statusline`）。この形は、Git BashでもPowerShellでも解釈できます。引用符が必要なパスは、Claude Codeが使うシェルに合わせて完全な形で書きます。Git Bashなら`'…'`、PowerShellなら`& '…'`です。グループで共有している`settings.json`はリンク経由で1回だけ書き込まれ、グループ内のすべてのアカウントに反映されます。もう一度実行すると、すでにccamを使っているファイルには`(already set)`と表示します。

## 安全性と特殊なケース

- `--refresh`を付けない限り、`ccam usage`がトークンファイルを変更することはありません。アクセストークンの期限が切れたら、`ccam <name>`でそのアカウントを一度起動すれば、Claude Codeが更新します。ログインの期限が完全に切れた場合は、`ccam login <name>`が必要です。
- `--refresh`は、実行中のアカウント（ccamを使わずに起動したClaude Codeも含む）とインポートしたアカウントのログインファイルには一切触れず、キーチェーンのログインの更新はClaude Codeに任せます。更新を見送った場合は、保存済みの数値と理由（`token not renewed: …`）を表示します。
- 使用量エンドポイントは公開ドキュメントがなく、変更される可能性があります。変更された場合でも保存済みの数値は表示され、`ccam doctor`が形式の変更を報告します。
- 保存済みの数値も応答もない場合は、アカウントの行に`lookup failed:`と理由が表示されます。たとえば`--source cache`なら`no saved usage`です。
- キャッシュファイルに保存されるのは使用率とリセット時刻だけで、トークンが入ることはありません。

## 関連項目

- [ccamがアカウントを選ぶしくみ](/docs/account-selection)
- [上限に達したときの続け方](/features/next)
- [アカウントの自動切り替え](/features/auto-switch)
- [Claude Codeが使用量の上限に達したときの対処法](/guides/usage-limit-workflow)
- [コマンドリファレンス](/docs/commands)
