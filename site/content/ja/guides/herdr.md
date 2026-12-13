---
title: "ccamでherdrを使う"
description: "ccam-herdrプラグインで、herdrの各ペインがどのccamアカウントで動いているかを確認し、herdrを再起動したあとも同じアカウントで会話を開き直せるようにします。"
updated: 2026-12-14
order: 5
translation: machine
sourceHash: "cc8eb04e59d7"
---

[herdr](https://github.com/ogulcancelik/herdr)は、コーディングエージェント向けのターミナルマルチプレクサーです。複数のherdrのペインでClaude Codeを動かし、それぞれ別のccamアカウントを使っている場合、何も手を加えないと問題が2つ起こります。1つ目は、サイドバーがどのペインも`claude`と表示するため、ペインがどのアカウントを使っているかわからないことです。2つ目は、Claude Codeとの連携をインストールした状態でherdrを再起動すると、各ペインが単なる`claude --resume <id>`で開き直されることです。これはアカウントのフォルダーではなく`~/.claude`を使うので、会話が見つからないか、間違ったアカウントで開きます。

`ccam-herdr`プラグインは、この2つを解決します。各ペインがどのアカウントで動いているか（サイドバーには`claude · work`と表示されます）と、そのアカウントで会話を開き直すコマンドをherdrに伝えます。

## セットアップする

herdr 0.9.2以降（プログラムからの復元コマンドを受け付けるバージョン）と、`ccam hook herdr`を含むccamのリリース（0.19.0より新しいもの）が必要です。`ccam update`で最新のccamにしてから、Claude Codeの中でプラグインをインストールします。

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

プラグインは`SessionStart`と`Stop`のフックを追加し、どちらも`ccam hook herdr`を実行します。そのため、`ccam`はClaude Codeから見える`PATH`上に置く必要があります。インストールは1回で済みます。`default`グループのように、グループで拡張機能を共有しているアカウントは、どれもこのプラグインを読み込むからです。どのアカウントが読み込んでいるかは`ccam ext`で確認できます（[Claude Codeプラグイン](/docs/install#claude-code-plugin)）。ほかに変わることはありません。有効にする設定はなく、herdrのペインの外にあるセッションには影響しません。

## ペインでセッションを起動する

herdrのペインでは、ふだんどおりccamを実行します。

```sh
ccam work
ccam side --model opus
ccam "$(ccam pick)"
```

`ccam work`は`work`アカウントを起動します。`ccam "$(ccam pick)"`は最も余裕があるアカウントを起動するので、続けて開いたペインがアカウントに分散します（[スクリプト用のアカウント選び](/features/pick)）。数秒以内に、herdrのサイドバーに表示されるペインの名前が`claude`から`claude · work`に変わります。ccamがターミナルのタイトルに入れるのと同じテキストです。Claude Codeが終了すると、herdrはこの名前を消します。

## 復元で戻るもの

ターンが終わると、herdrはそのペインの開き直し方を把握します。herdrを再起動すると、ペインのフォルダー（会話が属しているフォルダー）で次のコマンドを実行します。

```console
ccam run work --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

会話は`work`で開き、セッションは次のように元の状態に戻ります。

- **権限モードとeffortレベル。** ターンの終了時にセッションが入っていたモード（Shift+Tabで変えたものも含みます）と、そのeffortレベルです。`default`も明示的に書き込むので、アカウントの`permissions.defaultMode`設定によって、復元したセッションがほかのモードになることはありません。
- **`--resume`が戻さない起動オプション。** セッションを起動したときに指定したオプションです。たとえば`--add-dir`、`--mcp-config`、`--settings`、`--plugin-dir`、ツールとシステムプロンプトのオプションがあります。プロンプト、`--worktree`、会話を選ぶオプションは含めません。共有MCPサーバーは`ccam run`があらためて追加するので、コマンドにオプションを入れる必要はありません。
- **bypassモードは、セッションがそのモードに入れた場合だけ。** セッションが`bypassPermissions`モード（`--dangerously-skip-permissions`または`--permission-mode bypassPermissions`）で起動した場合、または`--allow-dangerously-skip-permissions`を付けて起動した場合は戻ります。これらなしで起動したセッションは、会話ファイルに何と書いてあっても、bypassなしで復元されます。ccamはこれを、Claude Codeプロセス自身の起動オプションから読み取ります。フックの入力、その環境変数、会話ファイルからは読み取りません。セッション内で動くコマンドは、これらを偽造したり書き換えたりできるからです。
- **Windowsで戻るものは少ない。** Windowsではccamがほかのプロセスの起動オプションを読めないため、コマンドには権限モードとeffortレベルだけが入り、起動オプションは入らず、bypassも戻りません。

ccamは、別のアカウントへの引き継ぎ（`relay`、`auto_switch`）と同じ方法でコマンドを作ります。そのため、復元と引き継ぎは同じオプションを同じように扱います。復元コマンドに対するherdrの制限に引っかかるオプションがある場合（システムプロンプト内の`'`、または64個を超える引数）、コマンドにはモードとeffortレベルだけが残ります。

## 制限事項

- **最初のターンが終わる前。** Claude Codeは最初のプロンプトのあとに会話ファイルを書き込みます。存在しない会話は再開できません。それより前にherdrを再起動しても、ペインは復元されません。サイドバーの名前は、その時点ですでに表示されています。
- **`/clear`の直後。** 新しいセッションにはまだ会話ファイルがないので、herdrは次のターンが終わるまで、`/clear`より前の会話のコマンドを保持します。そのあいだに再起動すると、古い会話が開きます。
- **以前にClaude Codeが終了したペイン。** そのようなペインで新しいセッションを始めたとき、herdrは送られた名前を無視することがあります。名前は最初のターンが終わったあとに表示されます。
- **`--resume`や`--continue`で開いたセッション。** ccamは起動時にコマンドを送りますが、herdrがまだClaude Codeを認識しておらず、拒否することがあります。最初のターンの終了時にもう一度送ります。それより前に再起動すると、ペインは復元されません。
- **`claude -w`のセッション。** Claude Codeは会話をworktreeの下に保存し、herdrは復元コマンドをペインのフォルダーで実行するため、`--resume`が会話を見つけられないことがあります。`--worktree`オプションは引き継ぎません。
- **古いherdr。** 0.9.2より前のherdrは、復元コマンドを無視します。

ここまでの内容は、herdr 0.9.5のドキュメントとソースコードに基づいています。herdrは、報告の受け付け方を変更することがあります。

## herdrのClaude Code連携

ccamを使う場合、`herdr integration install claude`は必要なく、入れないほうがよいです。どちらもペインを開き直しますが、先に使われるのはccamのコマンドです。しかし、ccamがまだ報告していないペイン（最初のターンの終了を待っているペインなど）では、herdr自身の`claude --resume`にフォールバックします。これは`~/.claude`で開くので、間違ったアカウントになるおそれがあります。

`herdr agent start --kind claude`は、ペインのシェルに`claude`と入力します。ccamを通らないため、そのペインにはアカウントも、サイドバーの名前も、ccamの復元コマンドもありません。代わりに、ペインを開いてそのシェルで`ccam <name>`を実行してください。別のアカウントにペインでタスクを任せるには、`ccam agent --pane`を使います（[後述](#agents-on-other-accounts-in-a-pane)）。

## 別のアカウントのエージェントをペインで動かす

herdrのペインにあるClaude Codeセッションから、`ccam agent --pane "<task>"`でタスクを実行できます。タスクは、自分のペインの隣の新しいペインで、対話型のClaude Codeとして、セッション自身のアカウントを含む手持ちのアカウントのどれかで動きます。サイドバーにはペインが`claude · <account> · agent`という名前で表示され、エージェントの権限プロンプトにはペインの中で答えます。エージェントが待っているときは、herdrが通知を表示します。必要なのはherdrとccamだけで、`ccam-herdr`プラグインは要りません。ccamは、これらのペインの復元コマンドをherdrに渡しません。herdrを再起動したあとは、`ccam agent --pane --resume <id>`で会話を続けます。しくみは[herdrで使う](/features/agent#in-herdr)に書いてあります。

## ccamが行うこと

`ccam hook herdr`は、セッションの開始時と各ターンの終了時に実行されます。処理は次のとおりです。

1. herdrのペイン内で実行されていることを確認します（`HERDR_ENV=1`、`HERDR_PANE_ID`、`HERDR_BIN_PATH`が設定されていること）。herdrの外では、何も読み取る前に処理を止めます。
2. 誰も操作していないセッション（`claude -p`、バックグラウンドセッション）、`ccam agent`のワーカー（`ccam agent --pane`は、そのペインのサイドバーの名前を自分で設定します）、サブエージェントのターン、ccamが起動していないセッションでは、処理を止めます。
3. ペインの名前を`herdr pane report-metadata … --display-agent "claude · work"`でherdrに報告します。
4. 会話ファイルが存在し、アカウントに属している場合は、セッションのモード、effortレベル、Claude Codeプロセスの起動オプションから復元コマンドを作り、`herdr pane report-agent-session … -- ccam run work --resume <id> …`でherdrに報告します。

herdrとのやり取りは`herdr`プログラムだけを通して行い、各呼び出しに2秒の制限時間を設け、失敗はすべて無視し、何も出力しません。そのため、herdrがないか遅くても、フックのエラーとして表示されることはありません。設定するのは名前と復元コマンドだけです。herdrがエージェントの状態（working、idle、blocked）として表示するものは、これまでどおりherdr自身が画面から判断します。herdrはClaude Codeの終了を検知すると、この2つを破棄します。herdrは同じ報告をもう一度受け取っても何も変えないので、ターンごとに繰り返しても問題なく、拒否された報告が再試行される仕組みにもなっています。

## 問題と解決方法

### セッションの開始時とターンの終了時のたびにフックのエラーが出る

プラグインがccamより新しく、ccamが`ccam hook herdr`をまだ知らないためです（`ccam hook --help`で、お使いのccamのフックがわかります）。`ccam update`を実行してください。

### サイドバーに`claude`のままと表示される

ペインで`echo $HERDR_ENV`が`1`と表示されること、`ccam <name>`でセッションを起動したこと（素の`claude`はccamのものではありません）、アカウントがプラグインを読み込んでいること（`ccam ext`に表示されます）を確認してください。以前にClaude Codeが終了したペインでは、最初のターンが終わると名前が表示されます（[制限事項](#limits)）。

### 再起動後、ペインが間違ったアカウントで開いた、またはまったく開かなかった

会話にまだ終了したターンがなかったか、herdrが0.9.2より古いか、ccamがまだ報告していないペインをherdr自身のClaude Code連携が開き直したことが原因です（[前述](#the-herdr-integration-for-claude-code)）。手動で続けるには、ペインのフォルダーで`ccam work --resume`を実行してください。

### 復元したセッションにオプションが足りない

コマンドに入るのは、Claude Codeプロセスが起動されたときのオプションです。あとから、たとえば`/add-dir`で設定したオプションは含まれません。herdrの決まり（[復元で戻るもの](#what-a-restore-brings-back)を参照）に反するコマンドには、モードとeffortレベルだけが残ります。

## 関連項目

- [アカウントの切り替え](/features/launch)
- [別のアカウントで動くサブエージェント：herdrで使う](/features/agent#in-herdr)
- [スクリプト用のアカウント選び](/features/pick)
- [上限に達したときの続け方](/features/next)
- [ccamのインストール](/docs/install)
