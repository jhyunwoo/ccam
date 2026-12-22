---
title: "ccamのしくみ"
description: "ccamが各Claude Codeアカウントを専用のフォルダーに分け、約4ミリ秒でClaude Codeを起動し、リンクでファイルを共有し、全アカウントの使用量を把握するしくみです。"
updated: 2026-12-22
order: 3
translation: machine
sourceHash: "d1b119bdb5a0"
---

ccamはランチャーです。アカウントごとに専用のClaude Code設定フォルダーを用意し、そのフォルダーでClaude Codeを起動したら、そこで役目を終えます。その後はいつもどおり、Claude Codeがすべてを処理します。しくみを構成する要素はわずかで、それを知っておくとccamの動きを予想しやすくなります。たとえば、コマンドがどのアカウントを使うのか、アカウント同士で何を共有するのか、使用量の数値がどこから来るのか、ccamがまだ動いているのはどんなときか、といったことです。

## アカウントの実体はフォルダー

Claude Codeは、ログイン、設定、会話履歴を1つのフォルダーに保存します。デフォルトは`~/.claude`で、`CLAUDE_CONFIG_DIR`で別のフォルダーを指定すればそちらを使います。ccamのアカウントとは、このフォルダーのことです。ccamが作成したアカウントなら`~/.local/share/ccam/profiles/<name>/`、`ccam import`でその場所のまま登録したアカウントなら`~/.claude`のような既存のフォルダーです。フォルダーの中身は[CLAUDE_CONFIG_DIRの解説](/guides/claude-config-dir)にまとめています。

ログインは、Claude Codeが保存した場所にそのまま残ります。保存先はフォルダー内の`.credentials.json`で、macOSではフォルダーのパスをキーにしてキーチェーンに保存されます。ccamがログインをコピーしたり移動したりすることはありません。`~/.config/ccam/config.toml`にはアカウント、グループ、フォルダーのルールが記録されていて、起動時に読む設定ファイルはこれ1つだけです。

## Claude Codeの起動

起動するときは、コマンドラインからClaude Codeまで、毎回同じ手順をたどります。

<!-- motion:launch -->

1. `config.toml`を読み、名前か番号でアカウントを見つけます。名前がなければ、フォルダーのアカウントかデフォルトのアカウントを使います（[ccamがアカウントを選ぶしくみ](/docs/account-selection#starting-without-an-account-name)）。
2. `claude`の実行ファイルを見つけます。パスは、実行ファイルの更新日時と`PATH`のハッシュと一緒に`~/.local/state/ccam/claude-path`にキャッシュされるので、ccamが`PATH`を探し直すのは、そのどちらかが変わったときだけです。`config.toml`の`claude_bin`を使えば、任意のパスを指定できます（`~/`は展開されます）。指定したパスが実行ファイルでなければ、何かを書き込む前に`claude_bin X is not an executable file. Check claude_bin in config.toml`と表示して起動を止めます。ccam自身を指す`claude`は、無限ループになるため受け付けません。
3. アカウントのフォルダーとそのグループの間のリンクを、項目ごとに1〜2回のシステムコールで確認します。足りないリンクはその場で作成します。データを失うおそれがある状態なら起動を止め、`ccam doctor --fix`を案内します。
4. グループのMCPサーバーを、1つの引数`--mcp-config=<path>`として、自分で指定した引数より前に追加します（[共有MCPサーバー](/features/mcp)）。
5. セッションを`~/.local/state/ccam/locks/profile-<name>/`に記録し、そのアカウントが実行中であることを、ほかのccamコマンドにもわかるようにします。このアカウントと会話履歴を共有する別のセッションが同じフォルダーで動いていれば、警告します。記録を書き込めなくても起動は止まらず、`ccam: could not mark the session as running (…); starting Claude Code anyway`と表示されます。アカウントが実行中かどうかを調べるときは、アカウントのフォルダーにあるClaude Code自身の記録も読むので、ccamを通さずに起動したClaude Code（素の`claude`、IDE、バックグラウンドセッション）も検出できます。
6. ターミナルのタイトルを`claude · <name>`にし、起動時刻を`~/.local/state/ccam/last-used/<name>`に書き込んでから、`exec`で自身を`claude`に置き換えます。

Claude Codeは、`CLAUDE_CONFIG_DIR`にアカウントのフォルダー、`CCAM_PROFILE`にアカウント名が設定された状態で起動します。ccamは、これらの変数と`CCAM_RELAY`について、環境から引き継いだ値を消去します。`ccam import`で登録した`~/.claude`の場合は、macOSとWindowsで`CLAUDE_SECURESTORAGE_CONFIG_DIR`に空の値も設定します。これで、そのアカウントと素の`claude`が、同じ場所（キーチェーンまたは資格情報マネージャー）に保存されたログインを使うようになります。

自身を`claude`に置き換えるので、ccamはメモリーに残りません。キー入力、シグナル、終了コードはすべてClaude Code自身のものになり、引数はシェルの文字列を経由せず、入力したとおりにClaude Codeに届きます。Windowsには`exec`がないため、ccamは同じ環境変数、引数、コンソールで`claude.exe`を子プロセスとして起動し、その終了を待って同じ終了コードで終了します。Ctrl+Cはコンソールから直接Claude Codeに届くので、待っている間、ccamはCtrl+Cを無視します。

セッションが終わったあとの処理（`claude mcp add`で追加したMCPサーバーの検出など）は、次回の起動時に行います。

`ccwork`のようなショートカットも、同じ経路をたどります。ccamは、ショートカットなら起動時のコマンド名から、`ccam <name>`なら最初の引数からアカウントを見分けます。ccamのコマンド解析をすべて通るのは、`ccam usage`のようなccam自身のコマンドだけです。

<!-- motion:launch-route -->

ccamを経由すると、Claude Codeの起動までに約4ミリ秒が加わります。許容する上限は10ミリ秒で、`scripts/perf-check.sh`がこれを超えていないかを検査しています。各手順にかかる時間を見るには、`CCAM_TRACE=1`を設定します。

```console
$ CCAM_TRACE=1 ccam --dry-run work >/dev/null
ccam trace: start                 2.830ms (total 2.830ms)
ccam trace: load config           0.397ms (total 3.227ms)
ccam trace: prepare               0.112ms (total 3.339ms)
ccam trace: check links           0.238ms (total 3.578ms)
ccam trace: prelaunch             0.083ms (total 3.661ms)
```

## グループによる共有

グループは、選んだ項目を1つのフォルダー`~/.local/share/ccam/groups/<group>/`を通じて、所属するアカウントの間で共有します。各アカウントにある共有項目はグループのものへのリンクなので、1つのアカウントで加えた変更がすべてのアカウントに反映されます。共有できる項目は、MCPサーバー、`settings.json`、グローバルの`CLAUDE.md`、拡張機能（エージェント、コマンド、スキル、プラグイン、出力スタイル、ルール）、会話履歴です。最初のアカウントを追加すると`default`グループが作られ、会話履歴以外のすべてを共有します。

ログインファイルの`.credentials.json`と`.claude.json`が共有されることはありません。ccamがリンクするのは決まったリストにあるパスだけで、この2つはリストに入っていないからです。ccamは何かを移動する前に計画を表示し、置き換えるものはバックアップに残します。グループの詳細は[アカウント間の共有](/features/share)で説明しています。

## 使用量の数値の取得元

`ccam usage`は、Anthropicの使用量エンドポイントに、すべてのアカウントの分を一度に問い合わせます。問い合わせには各アカウント自身のログインを使い、待つのは1アカウントにつき最大3秒です。取得から60秒たっていない数値は再利用します。応答しないアカウントには、最後に保存した数値を表示します。作業中にステータスラインが保存した数値もここに含まれます。`usage_source = "claude"`の場合は、Claude Codeが自分で数値を取得するので、ccamはトークンを送りません。

Claude Codeが使用量の上限でセッションを止めると、ccamプラグインが、上限に達した枠とそのリセット時刻を記録します。リセットまでは、ほかの数値がどうであれ、その枠を100%として扱います。そのため、ccamがそのアカウントを早すぎるタイミングで再び選ぶことはありません。例外は、上限に達してから5分以上たって問い合わせた使用量で、その枠に再び余裕があるとわかった場合だけです。数値の取得元、キャッシュ、上限の記録については[すべてのアカウントの使用量](/features/usage)で説明しています。

## Claude Codeプラグイン

[ccamプラグイン](/docs/install#claude-code-plugin)は、Claude Codeとccamをつなぎます。

- ターンが使用量の上限で止まると、フックが実行されます。フックは通知を表示し、上限を記録し、会話のメモを残すので、`ccam next --continue`で止まった会話そのものを続けられます。[`auto_switch`](/features/auto-switch)が有効なら、別のアカウントへの移動も始めます。
- `/ccam:switch`は会話のメモを残してターンを終え、その会話を別のアカウントで続けられるようにします（[上限に達したときの続け方](/features/next#inside-claude-code)）。
- `/ccam:usage`と`/ccam:ext`は、Claude Codeの中ですべてのアカウントの使用量と拡張機能を表示します。
- スキルは、ccamの使い方をClaudeに伝えます。伝えるのは、どのアカウントに余裕があるか、[`ccam agent`](/features/agent)で作業を別のアカウントで実行する方法、ccamの設定を変えてはいけない場面です。

プラグインがなくてもほかの機能はすべて動きますが、対話型のセッションが上限に達したことは、使用量の数値でしかccamにはわかりません。`--fallback`と`ccam agent`は、プラグインがなくてもClaude Code自身の出力から上限を読み取ります。

## ccamが動き続けるとき

デフォルトでは、作業中にccamは一切動いていません。自身をClaude Codeに置き換えるからです。ccamが動き続けるのは、次の場合だけです。

- `relay = true`または`auto_switch = true`のとき（LinuxとmacOS）。対話型のセッションごとに並行して動き、`/ccam:switch`のあとや上限に達したときに、会話を別のアカウントで続けられるようにします（[リレー](/features/next#relay)）。
- `--fallback`のとき。同じコマンドを別のアカウントで再実行できるように、`claude -p`を子プロセスとして実行します（[上限に達したら再実行する](/features/next#run-again-at-the-limit)）。
- `ccam agent`のとき。別のアカウントで`claude -p`を実行し、Claudeの応答を表示します。
- `exec`がないWindowsで、Claude Codeの終了を待っている間。

## ccamがしないこと

- バックグラウンドで動いたり、使用量を監視したりすることはありません。`auto_switch`が動くのも、Claude Codeが上限でセッションを止めたあとだけです。
- ログインをコピー、共有、受け渡しすることはなく、MCPサーバーのサインインもコピーしません。期限切れのアクセストークンを更新するのは、ダッシュボードと`ccam usage --refresh`だけで、その場合も対象は実行中でないアカウントに限ります。macOSのキーチェーンにあるログインは、ccamが少しの間起動するClaude Codeが更新します。
- あるアカウントでClaude Codeが動いている間は、そのアカウントのファイルを移動しません。グループの変更、名前の変更、削除は、セッションを終了するまで受け付けません。
- テレメトリーはありません。ccamが自分から送るリクエストは、各アカウント自身のログインで行う使用量の問い合わせと、新しいccamのリリースがないかをダッシュボードがGitHubで確認するリクエストだけです。

## ccamが保存するファイル

- `~/.config/ccam/config.toml`：アカウント、グループ、フォルダーのルール、設定
- `~/.local/share/ccam/profiles/<name>/`：各アカウントのClaude Codeフォルダー
- `~/.local/share/ccam/groups/<group>/`：各グループが共有するもの
- `~/.local/state/ccam/`：使用量のキャッシュと上限の記録、起動時刻、セッションの目印、`ccam next --continue`用のメモなどの状態
- `~/.local/state/ccam/claude-home.json`：ccamが最後に見た`~/.claude`と`~/.claude.json`の内容。ダッシュボードは、これ以降に変わったものだけを提案します
- `~/.local/bin/<shortcut>`：ショートカットコマンド（実体はccamへのリンク）

`XDG_CONFIG_HOME`、`XDG_DATA_HOME`、`XDG_STATE_HOME`を設定すると、これらのフォルダーの場所が変わります。すべてのファイルの一覧は[コマンドリファレンス](/docs/commands#files)にあります。

## 関連項目

- [ccamがアカウントを選ぶしくみ](/docs/account-selection)
- [アカウントの切り替え](/features/launch)
- [アカウント間の共有](/features/share)
- [CLAUDE_CONFIG_DIRの解説](/guides/claude-config-dir)
