---
title: "コマンドリファレンス"
metaTitle: "ccamコマンドリファレンス"
description: "ccam addやccam <name>から、ccam usage、ccam next、ccam doctorまで、ccamのすべてのコマンドとオプションをまとめています。"
updated: 2026-12-30
order: 5
translation: machine
sourceHash: "ca733840b25d"
---

コマンドの前に`--dry-run`を付けると、実際には実行せずに、何をするかだけを確認できます（例：`ccam --dry-run work`）。使えるのは、Claude Codeを起動するとき（`ccam <name>`、`ccam run`、`ccam next`、`ccam agent`、`ccam attach`、`ccam ccusage`）と、`group`、`migrate`、`folder`、`shortcut`、`pick`、`config`、`update`、`uninstall`、`doctor --fix`です。`list`、`usage`、`share`、`ext`のように読み取るだけのコマンドは、このオプションを受け付けますが、もともと何も変更しません。それ以外のコマンドは、`group rename`も含めてこのオプションを受け付けず、実行しません。

<!-- commands -->

## アカウントの追加と削除

- `ccam add`はウィザードを開きます。名前、ログイン方法、グループ、ショートカットを順に設定します。
- `ccam add work --group default --group team`は、ウィザードを使わずに`work`を追加し、両方のグループに入れます。
- `ccam add side --shortcut ccside`は、`side`を起動するコマンド`ccside`も作ります。
- `ccam add ci --no-login`は、ログインせずに`ci`を作ります。あとで`ccam login ci`でログインしてください。
- `ccam add gw --api --base-url https://llm.example.com --auth bearer --key-from env:GW_KEY`は、Claudeのログインの代わりにAPIキーを使うアカウントを追加します。ccamはキーを起動のたびに読み取り、保存することはありません（[APIキーのアカウント](/features/api)）。
- `ccam add ci --token-from env:CLAUDE_TOKEN_CI`は、`claude setup-token`のトークンでログインするアカウントを追加します。トークンは同じように起動のたびに読み取ります（[setup-tokenのアカウント](/features/api#setup-token-accounts)）。
- `ccam login --expired`は、ログインが使えなくなったすべてのアカウントに順番にログインします。Claude Codeが消去したログインも対象です。
- `ccam logout side`は`side`からログアウトします。MCPのサインインも一緒に消える場合は、先に確認します。
- `ccam rename work job`は、`work`の名前を`job`に変えます。macOSではキーチェーンがフォルダーのパスでログインを保存しているので、フォルダーの名前は変わりません。
- `ccam remove side`は確認を求めたうえで、管理下のアカウント（`ccam import`で登録したものではなく、ccamがフォルダーを作ったアカウント）であればログアウトし、フォルダーを`~/.local/share/ccam/trash`に移します。ただし、同じログインを別のアカウントも使っている場合はログアウトしません。インポートしたアカウントを削除すると、そのアカウントはグループから外れ、共有していた各項目のコピーがフォルダーに残ります。
- `ccam import ~/.claude-old --name old`は、手元にあるフォルダーをその場所のまま`old`として登録します。ccamがログインを移動したりコピーしたりすることはありません。

フォルダーを指定しない`ccam import`は、`~/.claude`と`~/.claude-*`を探し、見つけたフォルダーごとに登録するかどうかを尋ねます。失敗したフォルダーは`Skipped <path>: <reason>`と報告し、残りは登録します。フォルダーの名前がすでに使われている場合は、`ccam import <folder> --name <name>`でそのフォルダーだけをインポートしてください。

`ccam rename`、`ccam remove`、`ccam group`の各コマンドは、そのアカウントでClaude Codeが動いている間はアカウントを変更しません。起動のしかたは問いません（バックグラウンドセッションも含みます）。先にセッションを終了してください。グループの変更が終わっていない間も拒否します（``the last group change stopped halfway; finish it with `ccam doctor --fix` first``）。

`ccam list --json`は、すべてのアカウントを、スロット、ショートカット、メールアドレス、フォルダーを含めて出力します。`groups`配列にはアカウントが属するグループが入り、`share`オブジェクトは各項目（`mcp`、`settings`、`memory`、`extensions`、`history`）を、その提供元のグループか`local`に対応付けます。

## Claude Codeの起動

`ccam <name|number> [arguments]`は、そのアカウントでClaude Codeを起動します。ccamは名前のあとの引数を読まずに、同じ順序のまま`claude`に渡します。標準入力、終了コード、シグナルも、`claude`を直接使う場合とまったく同じように動きます。名前のあとの`--`は省略できます。

`ccam -p "summarise"`のように、引数はあってもアカウント名がない`ccam`は、今いるフォルダーに設定されたアカウントを使い、設定がなければデフォルトのアカウントを使います。

- `ccam folder work ~/code/company`は、`~/code/company`とその下のすべてのフォルダーで使うアカウントを`work`にします。
- `ccam folder`は、設定したフォルダーの一覧と、今いるフォルダーで使われるアカウントを表示します。
- `ccam folder --remove ~/code/company`は、そのフォルダーの設定を削除します。
- `ccam use work`は、`work`をデフォルトのアカウントにします。

`ccam --fallback work -p "fix the tests"`のようにアカウント名の前に置く`--fallback`は、`-p`/`--print`での実行用です。アカウントが使用量の上限に達すると、ccamはログイン済みで最も余裕があるアカウントで同じコマンドを実行し直し、最後まで終わった実行の出力だけを表示します。詳しくは[フォルダーごとのアカウント](/features/folder)と[上限に達したら再実行する](/features/next#run-again-at-the-limit)を参照してください。

`ccam --no-auto-switch work`のようにアカウント名の前に`--no-auto-switch`を付けると、`auto_switch = true`でほかのセッションが移される場合でも、そのセッションは使用量の上限に達しても同じアカウントに残ります。詳しくは[1つのセッションを同じアカウントに残す](/features/auto-switch#keep-one-session-on-its-account)を参照してください。

`ccwork`のようなショートカットも、同じようにそのアカウントを起動します。`ccwork --resume`は`ccam work --resume`と同じ動作です。詳しくは後述の[ショートカット](/docs/commands#shortcuts)を参照してください。

## ショートカット

- `ccam shortcut work ccwork`は、`work`用のショートカット`ccwork`を作ります。すでにショートカットがあれば名前を変えます。
- `ccam shortcut work`は、ショートカットを表示します。
- `ccam shortcut work --remove`は、ショートカットを削除します。

ショートカットは自分で名前を付けるコマンドで、決まったアカウントでClaude Codeを起動します。`ccam work`と同じく、すべての引数をそのままClaude Codeに渡すので、`ccwork --resume`も`ccwork -p "hi"`も期待どおりに動きます。実体は、`~/.local/bin`に置かれたccamへのリンクです。

ショートカットは任意です。`ccam add`のウィザードは作るかどうかを尋ね、`ccam add <name> --shortcut <command>`なら尋ねずに作ります。`ccam list`は各アカウントのショートカットを表示し、ないときは`-`と表示します。

名前に使える文字は、a-z、0-9、`.`、`-`、`_`です。ccamのコマンド名、ほかのアカウントのショートカット、`PATH`上にあるほかのプログラムと同じ名前は使えません。自分で置いたccamのコピーやリンクのように、ccamが作っていない`~/.local/bin`内のファイルと同じ名前も使えません。`config.toml`を手作業で編集して付けたショートカットがこれらの規則に反していたり、`claude`や`ccam`だったり、2つのアカウントに付けられていたりすると、`config.toml`の読み込みが失敗し、エラーにそのアカウント名が表示されます。

`ccam rename`ではショートカットの名前は変わらず、`ccam remove`ではアカウントと一緒にショートカットも削除されます。`ccam shims install`は、ccamを移動したあとなどに、すべてのアカウントのリンクを作り直します。あるショートカットの場所にファイルがあって作れなくても、ほかのショートカットは作られます。

## 使用量と切り替え

- `ccam usage`（または`ccam u`）は、すべてのアカウントの5時間と週間の使用量を表示します。`--watch`を付けると60秒ごとに表示を更新し、`--json`はスクリプト向けに出力します。`--source claude`は問い合わせをClaude Codeに任せるので、ccamはトークンを送りません。`--usable-first`を付けると、余裕のあるアカウントを先に並べます。
- `ccam usage import`は、別のコンピューターで測った使用量を取り込みます（[別のコンピューターの使用量](/features/usage#usage-from-another-computer)）。
- `ccam tokens`は、直近24時間に各アカウントと各プロンプトが送受信したトークン数を数え、API価格でのコストも示します（[`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens)）。
- `ccam next --continue`は、このフォルダーの最後の会話を次のアカウントで続けます。`--brief`を付けると、最後の会話の要約から新しい会話として始めます。
- `ccam next --auto`は、最も余裕があるアカウントを起動します。`--max-usage 80`を付けると使用量が80%未満のアカウントを優先し、`--wait`を付けると、余裕のあるアカウントがないときにリセットを待ちます。
- `ccam next -c --auto --dsp`は両方を組み合わせ、Claude Codeを`--dangerously-skip-permissions`付きで起動します。
- `ccam pick`はスクリプト向けに最も余裕があるアカウントを出力し、`ccam "$(ccam pick)" -p "…"`はそのアカウントでワーカーを起動します。
- `ccam agent "…"`はサブエージェントのように別のアカウントでタスクを実行し、`ccam agent --resume <id> "…"`はそのエージェントに続きを頼みます。
- `ccam agents`はすべてのアカウントのバックグラウンドセッションを一覧表示し、`ccam attach 49ec0028`は、IDか名前で指定したセッションを、それを起動したアカウントで開きます。
- `ccam ccusage claude daily`はccusageを使って、すべてのアカウントのClaude Codeのトークン数とコストを集計します。`ccam ccusage -a work blocks --active`は、1つのアカウントの現在の5時間ブロックを表示します。

**TeamとEnterpriseのシート。** アカウントの自動選択（`ccam next`、`--fallback`、`ccam pick`、`ccam agent`、ダッシュボードの`n`、有効にした場合の[`auto_switch`](/features/auto-switch)）は、同じClaude TeamまたはEnterpriseの組織に属するシートの間でも切り替えます。これはAnthropicの規約に違反するおそれがあります。この機能に頼る前に[よくある質問](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)を読み、所属する組織とAnthropicに確認してください。

- `next --auto`、`--fallback`、`ccam pick`、`ccam agent`は、同じ方法でアカウントを選びます（[ccamがアカウントを選ぶしくみ](/docs/account-selection)）。まず`auto_max_usage`（`config.toml`、デフォルトは100）未満のアカウントを優先し、`auto_strategy`（`headroom`、`expiring`、`expiring-weekly`、`balance`。ダッシュボードのSettingsタブで設定できます）に従って選びます。`--model`の週間の枠も考慮します。使用量が100%のアカウント（Claude Codeが上限に達したと報告した枠は、リセットまで100%と数えます）やAPIキーのログインは選ばず、起点のアカウントと同じ組織の中から選びます（範囲を広げるには`--cross-org`か`cross_org = true`）。`use_priority = true`のときは、まだ余裕があるアカウントのうち`priority`の番号が最も小さいものが先になります（[優先順位](/docs/account-selection#priority)）。
- `--wait`の値は`=`のあとに書きます（`--wait=2h`）。スペースで区切って書くと、ヒントを表示して受け付けません。選べるアカウントがない場合は終了コード75で終了します。`--wait`を付けていれば、最初にリセットされるアカウントを待ちます。
- `ccam next --continue`は、履歴を共有していないアカウント間でも会話を引き継ぎます。その場合はClaude Codeが会話を新しいアカウントにコピーします。`--brief`を付けると、新しいアカウントは代わりに新しい会話を始めます。元になるのは、ccamがモデルを使わずに書く前回の会話の要約です（[`--brief`](/features/next#brief)）。
- `ccam <name>`と違い、`ccam next`は自分のオプションを読むので、Claude Codeのオプションは`--`のあとに置きます。これを付けないと、ccamは`unknown flag`と表示して止まります。
- `ccam agent`は、呼び出し元とは別のアカウントを使い、このフォルダーで`claude -p`のタスクを実行します。権限モードとeffortは呼び出したセッションのものを使い、Claudeの最後の応答を表示します。そのアカウントが上限に達すると、会話はさらに別のアカウントで続きます（[別のアカウントで動くサブエージェント](/features/agent)）。herdrやHerdrアプリの中では、`--pane`を付けると、代わりにタスクを新しいペインまたはターミナルの対話型のClaude Codeで実行し、呼び出し元のアカウントを使うこともあります（[herdrで使う](/features/agent#in-herdr)）。
- Claude Codeの中では、プラグインの`/ccam:switch [account]`が会話を引き継ぎます。プラグインのフックが実行するのは`ccam hook`です。
- `config.toml`で`auto_switch = true`を設定すると（LinuxとmacOS。デフォルトは無効）、上限のフックはさらに、ccamが起動した対話型のセッションを終了させ、余裕のある別のアカウントで続けます。ただし、移す先は同じ種類のアカウント、つまり同じ組織の別のシートか、別の個人プランだけです（[`auto_switch`](/features/auto-switch)）。

[上限に達したときの続け方](/features/next)、[スクリプト用のアカウント選び](/features/pick)、[別のアカウントで動くサブエージェント](/features/agent)、[すべてのアカウントのバックグラウンドセッション](/features/agents)も参照してください。

## 設定

- `ccam config`は、すべての設定とその値を一覧表示し、`ccam config --help`は各設定を説明します。
- `ccam config set auto_max_usage 80`は、値を確認してから設定を変更します。
- `ccam config set work.auto false`は、`work`を自動選択の対象から外します。`ccam work`なら引き続き起動できます。
- `ccam config set work.slot 1`は、`work`の番号を変更します。すでに使われている番号とは入れ替わります。
- `ccam config unset auto_max_usage`は、設定をデフォルトに戻します。

1つのアカウントの設定は`<account>.<setting>`の形で書きます。`auto`、`max_usage`、`priority`、`slot`があります。`ccam config get <setting>`はスクリプト向けに値を1つ出力し、`ccam config path`は`config.toml`の場所を出力します。自動選択の設定が何をするかは、[ccamがアカウントを選ぶしくみ](/docs/account-selection#settings)を参照してください。

## メニューバーとClaude Desktop

- `ccam menubar install`は、[SwiftBar](https://github.com/swiftbar/SwiftBar)（`brew install swiftbar`）を使って、すべてのアカウントの使用量をmacOSのメニューバーに表示します。メニューからは、アカウントを指定してClaude Codeを開く、デフォルトのアカウントを設定する、アカウントごとに自動選択を無効にする・有効にする、といった操作もできます。`ccam menubar uninstall`は、これを削除します。
- `ccam desktop work`は、普段のウィンドウやほかのアカウントのウィンドウとは別に、`work`用のClaude Desktopのウィンドウを開きます。`ccam desktop`はウィンドウを一覧表示し、`ccam desktop work --delete`は1つのウィンドウのフォルダーを削除します。

`ccam desktop`は実験的な機能で、macOSとWindowsで動きます。各ウィンドウは、インストール済みのアプリを`--user-data-dir`で専用のデータフォルダーを指定して起動したものです。AnthropicはClaude Desktopでこのオプションを公開していないため、今後のバージョンで使えなくなることがあります。ログインは各ウィンドウで1回ずつ行ってください。ccamはログインをコピーせず、どのアカウントでログインするかも確認しません。普段のClaude Desktopとそのデータは、読み取りも変更もしません。Windowsではアプリをユーザーごとにインストールしておく必要があり、閉じたウィンドウは、**File**、**Exit**の順に選ぶまで動き続けます。

## 共有

- `ccam group`は、グループごとに、共有する項目と所属するアカウントを一覧表示します。
- `ccam group add team --items history --members work,side`は、`work`と`side`の間で会話履歴を共有するグループ`team`を作ります。
- `ccam group set default --add history`は、`default`のすべてのアカウントで履歴の共有を始めます。
- `ccam group join team personal`は、`personal`を`team`に加えます。
- `ccam group leave team side --fresh`は、`side`を`team`から外します。`--fresh`を付けると、グループの項目のコピーを持たずに始めます。
- `ccam share work`は、`work`が何をどのグループを通じて共有しているかを表示します。

グループは、所属するアカウントの間で項目を共有します。1つのアカウントは複数のグループに入れますが、各項目を受け取れるのは1つのグループからだけです。詳しくは[アカウント間の共有](/features/share)を参照してください。

## 既存の環境のコピー

- `ccam migrate`は、`~/.claude`を`default`グループにコピーします。
- `ccam --dry-run migrate`は計画を表示するだけで、何もコピーしません。
- `ccam migrate ~/.claude-work --group work --settings --mcp`は、`~/.claude-work`の`settings.json`とMCPサーバーだけを、グループ`work`にコピーします。
- `ccam migrate --history --yes`は、確認なしで会話履歴だけをコピーします。

`ccam migrate`は、Claude Codeのフォルダーから`settings.json`、`CLAUDE.md`、拡張機能、ユーザーMCPサーバーをグループにコピーし、それらの項目を共有するすべてのアカウントで使えるようにします。元のフォルダーは読み取るだけです。

- `--settings`、`--memory`、`--extensions`、`--mcp`、`--history`は、指定した項目だけをコピーします。どれも付けない場合、ターミナルではチェックリストが表示され、会話履歴以外のすべてにチェックが入った状態から選べます。ターミナル以外では、会話履歴以外のすべてをコピーします。
- `--mcp`は、`~/.claude`が空か存在しなくても、`~/.claude.json`にサーバーがあれば使えます。
- `-g`または`--group`でグループを選びます。
- `-y`または`--yes`を付けると確認なしでコピーし、内容が異なるファイルはグループのものを残します。

MCPのサインインはコピーしません。コピーしたサインインは、ほかの持ち主をログアウトさせてしまうからです。`/mcp`でサインインが必要なアカウントは計画に表示されます。詳しくは[既存の環境のコピー](/features/migrate)を参照してください。

## MCPサーバー

- `ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code`は、コマンドを実行するサーバーを、グループのすべてのアカウントに追加します。
- `ccam mcp add docs --url https://mcp.example.com/mcp --header "Authorization: Bearer $TOKEN"`は、リクエストのたびにヘッダーを送るリモートサーバーを追加します。
- `ccam mcp add-json db '{"type":"stdio","command":"db-mcp"}'`は、`claude mcp add-json`と同じ形式のJSONからサーバーを追加します。
- `ccam mcp list`は、すべてのグループのサーバーと、1つのアカウントだけが持つサーバーを一覧表示します。
- `ccam mcp import work gh`は、`work`だけが持つサーバー`gh`を、そのアカウントのグループに移します。
- `ccam mcp remove fs`は、グループからサーバーを削除します。

`ccam mcp import <account>`は、そのアカウントだけが持つサーバーを、アカウントが属するグループに移します。特定のフォルダー専用のサーバー（オプションなしの`claude mcp add`で追加したもの）も対象で、移したあとはどのフォルダーでも読み込まれます。グループがすでに同じ名前を別の定義で使っている場合、そのサーバーは飛ばします。`--force`を付けるとグループのものを置き換えます。その際、ccamは先にバックアップを取ります。

## メンテナンス

- `ccam doctor`はccamの環境を点検するだけで、何も変更しません。`ccam doctor --fix`は、安全に直せるものをバックアップを取りながら修復します（[点検と修復](/features/doctor)）。
- `ccam statusline install`は、Claude Codeのステータスラインにアカウント名と使用量を表示します。
- `ccam ext`は、すべてのアカウントのスキル、コマンド、MCPサーバー、フックと、それらの読み込みを妨げている問題を表示します。
- `ccam shims install`は、ショートカットのリンクを作り直します。
- `ccam update`はccamの最新リリースをインストールし、`ccam update --check`は新しいリリースがあるかどうかを知らせるだけです。
- `ccam uninstall`は、すべてのアカウント、ccamのフォルダー、ccam自体を削除します。
- `ccam version`、`ccam -v`、`ccam --version`はバージョンを表示します。
- `ccam completion bash`はbash用の補完スクリプトを出力します。`zsh`、`fish`、`powershell`も同じように使えます。

`ccam update`は、ccamを置き換える前にリリースのSHA-256チェックサムを確かめます。`--version v0.2.0`を付けると、特定のリリースをインストールします。`.deb`パッケージでインストールしたccamは、代わりにaptで更新します。詳しくは[アップデート](/docs/install#update)を参照してください。

`ccam uninstall`は、削除するものを一覧表示してから確認を求めます。対象は、`ccam remove`と同じ方法で削除するすべてのアカウント、ショートカットコマンド、ccamのフォルダー、`ccam`コマンドです。インポートしたフォルダーはその場所に残ります。詳しくは[アンインストール](/docs/install#uninstall)を参照してください。

## ファイル

| パス | 内容 |
| --- | --- |
| `~/.config/ccam/config.toml` | アカウント、グループ、設定（`theme`、`usage_source`、`relay`、`auto_switch`、`cross_org`など）。設定はファイルの先頭、最初の`[[group]]`、`[[profile]]`、`[[folder]]`より上に書きます。テーブルの下に書いた設定はそのテーブルに属してしまうので、ccamは起動のたびと`ccam doctor`で警告し、設定を保存するコマンドはその設定を移すまで実行を拒否します。ccamがファイルを保存するときは、設定、テーブル、アカウントの上と後ろのコメントを残します。名前を変更したアカウントやグループのコメントも残ります。削除したアカウントのコメントと、複数行にわたる値の中のコメントは消えます |
| `~/.local/share/ccam/profiles/<name>/` | 各アカウントの`CLAUDE_CONFIG_DIR` |
| `~/.local/share/ccam/desktop/<name>/` | 各アカウントのClaude Desktopウィンドウのデータフォルダー |
| `~/.local/share/ccam/groups/<group>/` | 共有される設定、MCPサーバー、拡張機能、履歴 |
| `~/.local/state/ccam/` | 使用量のキャッシュ、上限の記録、ロック、メモなどの状態（表の下の一覧を参照） |
| `~/.local/bin/<shortcut>` | `ccwork`などのショートカットコマンド（ccamへのリンク） |

状態フォルダーには次のものが入ります。

- 使用量のキャッシュと上限の記録（`usage/<name>.json`、`usage/<name>.limit.json`）
- 各アカウントを最後に使った日時
- セッションの目印とロック（`locks/`）
- ccamが作ったショートカット（`shortcuts.json`）
- 終わっていないグループの変更（`group-change.json`）
- ccamが最後に確認したときの`~/.claude`と`~/.claude.json`の内容。ダッシュボードは、それ以降に変わったものだけを提案します（`claude-home.json`）
- `/ccam:switch`と上限のフックが残すメモ（`handoff/<account>/<session>.json`）
- `ccam pick`、`ccam agent`、`auto_switch`が各アカウントを最後に選んだ日時（`picks/<name>`。選択は2分間有効）
- 会話を別のアカウントに移した日時と移した先（`moves/<session id>`、180日間保存）
- ダッシュボードの[Tokensタブ](/features/dashboard#the-tokens-tab)が表示する、時間ごとのトークン数（`token-hours.json`）
- `--brief`の要約（`brief/<session>.md`、7日間保存）
- `ccam agent`が実行した会話（`agent/<session id>.json`、30日間保存）

`XDG_CONFIG_HOME`、`XDG_DATA_HOME`、`XDG_STATE_HOME`を設定すると、これらのフォルダーの場所が変わります。Windowsでは`~`は`%USERPROFILE%`を指し、ショートカットは`<shortcut>.exe`になります。
