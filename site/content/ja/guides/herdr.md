---
title: "ccamでherdrとHerdrアプリを使う"
description: "herdrとHerdrアプリでccamを使います。ペインやターミナルごとのアカウントの確認、再起動後の会話の復元、ほかのアカウントへの作業の任せ方を説明します。"
updated: 2026-12-23
order: 0
translation: machine
sourceHash: "068b2e3b14d8"
---

[herdr](https://github.com/ogulcancelik/herdr)とHerdrアプリは、どちらも複数のClaude Codeセッションを1つの画面に並べます。ccamはこの両方と連携するので、各セッションは自分のアカウントのままです。できることは3つあります。

- 各セッションがどのアカウントで動いているかがわかります。
- 再起動後も、セッションは同じアカウント、同じ会話で戻ります。
- セッションから、ほかのアカウントにタスクを任せられます。作業の様子は専用のウィンドウで見られます。

ccamがないと、これらはどれもできません。

- どのセッションも単なる`claude`なので、アカウントを区別できません。
- 再起動後、herdrはセッションを単なる`claude --resume`で開き直します。これはアカウントのフォルダーではなく`~/.claude`を使うので、会話が見つからないか、間違ったアカウントで開きます。
- 再起動後、Herdrアプリはターミナルを空のシェルとして戻します。
- 別のアカウントに任せたタスクは、見えないところで動きます。

## 使っているのはどちらか

この2つは別のプログラムです。

| | herdr | Herdrアプリ |
| --- | --- | --- |
| 何か | コーディングエージェント向けのターミナルマルチプレクサー。コマンドは`herdr` | デスクトップアプリ。エンジンはherdr-core。コマンドは`herdr-app`と`hc` |
| Claude Codeが動く場所 | ペイン | ターミナル（タブ） |
| 中にいるとき | `echo $HERDR_ENV`が`1`を表示する | `echo $HC_TERMINAL_ID`が`t1w`のようなアドレスを表示する |

Herdrアプリのターミナルの中でherdrを動かしている場合、ccamはherdrとして扱います。このページでは、共通する手順は1回だけ書き、違う手順にはどちらの話かを明記しています。

例では、`c2`と`c3`の2つのアカウントを使います。自分のアカウント名に置き換えてください。アカウント名は`ccam list`で確認できます。

## セットアップする

herdrかHerdrアプリを動かすコンピューターごとに、1回ずつ、次の順で行います。herdrにもHerdrアプリにも入っていないセッションには影響せず、有効にする設定もありません。

### バージョンを確認する

シェルで次を実行します。

```sh
ccam --version
herdr status
hc --version
```

- **ccam 0.21.0以降。** herdrだけなら0.20.0で足ります。Herdrアプリには0.21.0が必要です。`ccam update`で最新のccamにできます。
- **herdr 0.9.2以降。** これより古いherdrは復元コマンドを無視します。`herdr status`には、クライアントのバージョンと、`server:`の下に実行中のサーバーのバージョンの2つが表示されます。有効なのはサーバーのほうです。`herdr update`のあと、サーバーを再起動するまでは2つが食い違うことがあります。
- **Herdrアプリ。** このガイドは、Herdrアプリ0.1.21とそのエンジンであるherdr-core 0.1.23で確認しています。`hc --version`はherdr-coreのバージョンを表示します。

使っているほうの項目だけで足ります。

### ペインがccamを見つけられるようにする

プラグインのフックは`ccam hook herdr`を実行し、復元ではペインの新しいシェルで`ccam run …`を実行します。どちらも、herdrやHerdrアプリが起動するシェルの`PATH`に`ccam`がある必要があります。新しいペインかターミナルを開いて、次を実行します。

```sh
command -v ccam
```

`/home/you/.local/bin/ccam`のようなパスが表示されるはずです。何も表示されない場合は、シェルの起動ファイル（`~/.zshrc`や`~/.bashrc`など）で、ccamのあるフォルダーを`PATH`に追加してください。インストールスクリプトはccamを`~/.local/bin`に、`go install`は`~/go/bin`に置きます。そのあと新しいペインを開いてください。すでに開いているペインは、古い`PATH`のままです。

Herdrアプリでは、`herdr-core`か`hc`も、その`PATH`上にある必要があります（`command -v hc`）。herdrは、各ペインに自分の`herdr`の場所を伝えるので、これ以上は必要ありません。

### プラグインをインストールする

`ccam c2`のようにccamでセッションを起動し、Claude Codeの中でプラグインをインストールします。

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

```sh
/plugin install ccam --marketplace jhyunwoo/ccam
```

- `ccam-herdr`は、herdrのサイドバーやターミナルのラベルにアカウント名を表示し、復元コマンドを送ります。セッションの開始時とターンの終了時に`ccam hook herdr`を実行します。
- `ccam`は、ほかのアカウントに専用のウィンドウで作業を任せるためのものです（[後述](#hand-work-to-your-other-accounts)）。プラグインのスキルが、いつどのように任せるかをClaude Codeに伝えます。名前と復元だけが目的なら、入れなくてかまいません。

インストールは1回で済みます。`default`グループのように、グループで拡張機能を共有しているアカウントは、どれもこれらを読み込みます（[Claude Codeプラグイン](/docs/install#claude-code-plugin)）。どのアカウントが読み込んでいるかは、シェルで`ccam ext`を実行すると確認できます。

```console
$ ccam ext
Plugins
                   c2       c3       c4
  ccam-herdr@ccam  default  default  -
  ccam@ccam        default  default  -
```

`default`のようなグループ名は、そのアカウントがそのグループからプラグインを読み込んでいることを示し、`account`は自分のフォルダーから読み込んでいることを示します。`-`は読み込んでいないことを示します。そのアカウント（`ccam c4`）を起動して、そこにもプラグインをインストールしてください。`(off)`は、インストール済みでも無効になっていることを示します。そのアカウントのセッションで`/plugin`から有効にしてください。

プラグインのインストール前から動いていたセッションは、起動し直すまで読み込まないことがあります。

### herdrのClaude Code連携は使わない

herdrには、Claude Code用の独自の連携（`herdr integration install claude`）があります。ccamとは併用しないでください。これもペインを開き直すので、両方が開き直そうとします。先に使われるのはccamのコマンドです。しかし、ccamがまだ報告していないペイン（たとえば最初のターンの終了をまだ待っているペイン）では、herdr自身の`claude --resume`にフォールバックします。これは`~/.claude`で開くので、間違ったアカウントになるおそれがあります。

この連携は、`herdr-agent-state.sh`を実行する`SessionStart`フックです。herdrは、インストールを実行したシェルのClaude Codeフォルダーに、このフックを書き込みます。ふつうのシェルからなら`~/.claude`で、これを読むのは素の`claude`だけなので、ccamのセッションには影響しません。ccamのセッションの中のシェル（Claude Code自身のBashツールなど）からなら、そのアカウントのフォルダーです。`ccam migrate`も、`~/.claude/settings.json`と一緒にこのフックをコピーします。アカウントの中から探すには、次を実行します。

```sh
grep -l herdr-agent-state ~/.local/share/ccam/profiles/*/settings.json
```

表示された各ファイルが、この連携を読み込んでいます。ファイルを開いて、コマンドが`herdr-agent-state.sh`を実行する`SessionStart`のエントリーを削除してください。ファイルがグループで共有されている場合、パスは`~/.local/share/ccam/groups/`へのリンクで、変更はそのグループのすべてのアカウントに及びます。このパターンが対象にするのは、ccamが作成したアカウントです。`ccam import`で登録したアカウントは元のフォルダーのままで、それは`ccam list --json`で確認できます。

### セッションはccamで起動する

ペインかターミナルを開き、ふだんどおりccamでClaude Codeを起動します。herdrでは、デフォルトのキーで`ctrl+b`に続けて`v`か`-`を押すとペインを分割でき、`ctrl+b`に続けて`c`を押すとタブを開けます。

```sh
ccam c2
ccam c3 --model opus
ccam "$(ccam pick)"
```

`ccam c2`は`c2`アカウントを起動します。`ccam "$(ccam pick)"`は最も余裕があるアカウントを起動するので、続けて開いたペインがアカウントに分散します（[スクリプト用のアカウント選び](/features/pick)）。

アカウントを持つのは、ccamが起動したセッションだけです。素の`claude`はccamのものではなく、ccamは何もしません。Herdrアプリの+メニューにあるClaudeタブも、素の`claude`を起動するので同じです。Herdrアプリでは、ターミナルで`ccam c2`を実行するか、それを起動してくれるタブを開きます。

```sh
herdr-app do tab.new --name c2 --folder "$PWD" --argv '["ccam","c2"]'
```

これで、`c2`という名前のタブが現在のフォルダーで開き、`ccam c2`を実行します。Claude Codeに別のClaude Codeを開くよう頼んだ場合も、ccamプラグインのスキルが同じことをするので、新しいセッションにはアカウントがあります。

herdrでは、`herdr agent start --kind claude`でClaude Codeを起動しないでください。ペインに素の`claude`を入力するので、そのセッションにはアカウントがなく、ccamはサイドバーの名前も復元コマンドも設定しません。

### 動作を確認する

ペインかターミナルで`ccam c2`を起動し、プロンプトを1つ送って、答えが返るまで待ちます。

- **herdrでは、**サイドバーのペイン名が`claude`から`claude · c2`に変わります。
- **Herdrアプリでは、**そのターミナルで`hc get $HC_TERMINAL_ID`を実行します。Claude Codeのプロンプトから実行するには、先頭に`!`を付けます。出力の`labels`の下に`"ccam.account":"c2"`があるはずです。再起動後にターミナルが戻るために必要な`"keep":true`もあるはずです（[後述](#get-the-conversation-back-after-a-restart)）。

herdrで復元を試すには、`herdr server stop`でサーバーを止めてから、もう一度`herdr`を実行します。これはherdrのすべてのペインのすべてのプログラムを終了させるので、ほかに何も動いていないときに行ってください。ペインは、同じ会話で`ccam run c2 --resume …`として開くはずです。`ctrl+b`に続けて`q`でデタッチしても何も止まらないので、復元は要りません。`~/.config/herdr/config.toml`で無効にしていない限り、herdrはエージェントのペインを開き直します。

```toml
[session]
resume_agents_on_restore = false
```

この行があれば削除してください。Herdrアプリは、次にエンジンかコンピューターを再起動したときに復元します。

足りないものがあれば、[問題と解決方法](#problems-and-fixes)を見てください。

## セッションのアカウントを確認する

**herdrでは、**数秒以内に、サイドバーのペインの名前が`claude`から`claude · c2`に変わります。ccamがターミナルのタイトルに入れるのと同じテキストです。Claude Codeが終了すると、herdrはこの名前を消します。

**Herdrアプリでは、**ターミナルに`ccam.account=c2`というラベルが付きます。ラベルは、そのターミナルで次のコマンドを実行すると確認できます。

```sh
hc get $HC_TERMINAL_ID
```

アプリのサイドバーには、自分のセッションについては、これまでどおりタブの名前かClaude Codeのタイトルが表示されます。プログラムがアカウント名を表示できる場所が、アプリにないためです。アカウントは、エージェントのヘルパーの行に表示されます（[後述](#hand-work-to-your-other-accounts)）。使用量の上限などでセッションがほかのアカウントで続くときは、ラベルもそのアカウントに変わります。

## 再起動後に会話を戻す

ターンが終わると、ccamはherdrまたはHerdrアプリに、そのセッションの開き直し方を伝えます。再起動すると、セッションのフォルダーで次のコマンドを実行します。

```console
ccam run c2 --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

会話は`c2`で開き、再起動前の続きから再開できます。

- **herdrでは、**herdrの再起動時に行われます。ccamが報告した各ペインは、そのコマンドで開き直されます。
- **Herdrアプリでは、**アプリのエンジンが再起動したときやコンピューターを再起動したときに行われ、対象は保持されているターミナルだけです。保持されているターミナルでも、ccamが報告していないものは、そのフォルダーの空のシェルとして開き直されます。保持されていないターミナルは復元されません。

アプリのウィンドウで開いたターミナルは保持されます。ほかの方法（たとえばモバイルアプリ）で開いたターミナルは、保持されないことがあります。ターミナルが保持されているかどうかは`hc get $HC_TERMINAL_ID`で確認でき、次のコマンドで保持するようにできます。

```sh
hc keep $HC_TERMINAL_ID
```

### 復元で戻るもの

セッションは次のように元の状態に戻ります。

- **権限モードとeffortレベル。** ターンの終了時にセッションが入っていたモード（Shift+Tabで変えたものも含みます）と、そのeffortレベルです。`default`も明示的に書き込むので、アカウントの`permissions.defaultMode`設定によって、復元したセッションがほかのモードになることはありません。
- **`--resume`が戻さない起動オプション。** セッションを起動したときに指定したオプションです。たとえば`--add-dir`、`--mcp-config`、`--settings`、`--plugin-dir`、ツールとシステムプロンプトのオプションがあります。プロンプト、`--worktree`、会話を選ぶオプションは含めません。共有MCPサーバーは`ccam run`があらためて追加するので、コマンドにオプションを入れる必要はありません。
- **`--no-auto-switch`。** このオプションを付けて起動したセッションは、復元後も[そのアカウントに残ります](/features/auto-switch#keep-one-session-on-its-account)。
- **bypassモードは、セッションがそのモードに入れた場合だけ。** セッションが`bypassPermissions`モード（`--dangerously-skip-permissions`または`--permission-mode bypassPermissions`）で起動した場合、または`--allow-dangerously-skip-permissions`を付けて起動した場合は戻ります。これらなしで起動したセッションは、会話ファイルに何と書いてあっても、bypassなしで復元されます。ccamはこれを、Claude Codeプロセス自身の起動オプションから読み取ります。フックの入力、その環境変数、会話ファイルからは読み取りません。セッション内で動くコマンドは、これらを偽造したり書き換えたりできるからです。
- **Windowsで戻るものは少ない。** Windowsではccamがほかのプロセスの起動オプションを読めないため、コマンドには権限モードとeffortレベルだけが入り、起動オプションは入らず、bypassも戻りません。WindowsのHerdrアプリでは、ラベルは付きますが、復元はされません。

ccamは、別のアカウントへの引き継ぎ（`relay`、`auto_switch`）と同じ方法でコマンドを作ります。そのため、復元と引き継ぎは同じオプションを同じように扱います。復元コマンドの制限に引っかかるオプションがある場合（herdrではシステムプロンプト内の`'`、どちらでも64個を超える引数）、コマンドにはモード、effortレベル、`--no-auto-switch`だけが残ります。

## ほかのアカウントに作業を任せる

herdrまたはHerdrアプリの中のClaude Codeセッションから`ccam agent --pane "<task>"`を実行すると、タスクが対話型のClaude Codeとして、専用のウィンドウで、手持ちのアカウントのどれかで動きます。セッション自身のアカウントが選ばれることもあります。作業の様子を見ることができ、権限プロンプトには自分で答えます。エージェントの回答は、自分のセッションに戻ります。

このコマンドを自分で入力することはあまりありません。`ccam`プラグインをインストールしていれば、「この変更を私の別のアカウントでレビューして。様子を見たい」のように、普通の言葉でClaude Codeに頼みます。プラグインのスキルが、herdrでもHerdrアプリでも、Claude Codeに`--pane`を付けてエージェントを起動させます。`/ccam:agent-driven-development`は、計画のすべてのタスクで同じようにします。この用途に`ccam-herdr`プラグインは不要です。

**herdrでは、**エージェントはフォーカスを奪わずに、自分のペインの隣の新しいペインで開きます。サイドバーには`claude · c3 · agent`という名前で表示されます。エージェントが待っているときは、herdrが通知を表示します。エージェントが終わってもペインは開いたままで、続きのタスクではこのペインを再利用できます。

**Herdrアプリでは、**エージェントは自分のセッションの下にあるヘルパーターミナルで開きます。サイドバーには、アカウント名の`c3`という行で表示されます。その名前のターミナルがすでに開いている場合は、`c3-2`になります。

- 行をクリックすると、エージェントの作業を見たり、権限プロンプトに答えたりできます。
- エージェントが待っているときは、アプリがそのタブとスペースに、対応が必要だという印を付けます。
- エージェントが回答すると、ccamはエージェントを終了してターミナルを削除するので、行は消えます。回答は自分のセッションに届きます。
- 使用量の上限に達すると、エージェントは新しいターミナルで別のアカウントとして続き、ccamは古いターミナルを削除します。
- 実行が失敗したときや自分で止めたときは、ターミナルが残るので、`hc read <terminal>`で内容を読めます。
- `--resume`による続きのタスクは、新しいターミナルで開きます。

Herdrアプリでは、自分のセッションに次の行が表示されます。

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as c3 in Herdr terminal t5k; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in Herdr terminal t5k is waiting for you
The change drops the last token of every line …
ccam: agent finished as c3; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

2行目は、エージェントが権限プロンプトで止まったときに表示されます。herdrでは、この2行がターミナルの代わりにペインを示します。`ccam: agent runs as c3 in herdr pane w1:p4; session …`と`ccam: the agent in pane w1:p4 is waiting for you`です。

Claude Codeに別のClaude Codeを起動するよう頼んだ場合、Claude Codeは`hc run … claude`ではなくccamを通して起動します。そのため、エージェントにはアカウントがあり、ccamによる制限が適用されます。Herdrアプリでは、ccamは自分で開いたターミナルにしか触れません。アプリのエンジンを止めたり再起動したりすることもありません。`--pane`のしくみの全体は、[herdrで使う](/features/agent#in-herdr)に書いてあります。

## 制限事項

- **最初のターンが終わる前。** Claude Codeは最初のプロンプトのあとに会話ファイルを書き込みます。存在しない会話は再開できません。それより前に再起動しても、セッションは復元されません。アカウントのラベルやサイドバーの名前は、その時点ですでに表示されています。
- **`/clear`の直後。** 新しいセッションにはまだ会話ファイルがないので、前の復元コマンドが次のターンの終了まで残ります。そのあいだに再起動すると、`/clear`より前の会話が開きます。
- **`claude -w`のセッション。** Claude Codeは会話をworktreeの下に保存し、復元コマンドはセッションのフォルダーで実行されるため、`--resume`が会話を見つけられないことがあります。`--worktree`オプションは引き継ぎません。
- **以前にClaude Codeが終了したペイン（herdr）。** そのようなペインで新しいセッションを始めたとき、herdrは送られたサイドバーの名前を無視することがあります。名前は最初のターンが終わったあとに表示されます。
- **`--resume`や`--continue`で開いたセッション（herdr）。** ccamは起動時にコマンドを送りますが、herdrがまだClaude Codeを認識しておらず、拒否することがあります。最初のターンの終了時にもう一度送ります。それより前に再起動すると、ペインは復元されません。
- **古いherdr。** 0.9.2より前のherdrは、復元コマンドを無視します。
- **Herdrアプリがターミナルにトークンを付けるようになる前に作ったターミナル。** このようなターミナルにはラベルが付きますが、ccamは復元レコードに署名できません。新しいターミナルを開いてください。
- **ほかの復元レコードの送信元（Herdrアプリ）。** Claude Codeやほかのプログラムが、同じセッションについて独自の復元レコードを送り始めた場合は、最後に届いたものが有効になります。ccamはターンごとに送るので、通常はccamのものが残ります。

ここまでの内容は、herdr 0.9.5とherdr-core 0.1.23のドキュメントとソースコードに基づいています。どちらも、報告の受け付け方を変更することがあります。

## 問題と解決方法

### セッションの開始時とターンの終了時のたびにフックのエラーが出る

プラグインがccamより新しく、ccamが`ccam hook herdr`をまだ知らないためです（`ccam hook --help`で、お使いのccamのフックがわかります）。`ccam update`を実行してください。

### サイドバーに`claude`のままと表示される（herdr）

ペインで`echo $HERDR_ENV`が`1`と表示されること、`ccam <name>`でセッションを起動したこと（素の`claude`はccamのものではありません）、アカウントがプラグインを読み込んでいること（`ccam ext`に表示されます）を確認してください。以前にClaude Codeが終了したペインでは、最初のターンが終わると名前が表示されます（[制限事項](#limits)）。

### ターミナルに`ccam.account`のラベルがない（Herdrアプリ）

`echo $HC_TERMINAL_ID`がアドレスを表示すること、+メニューのClaudeタブではなく`ccam <name>`でセッションを起動したこと、アカウントがプラグインを読み込んでいること（`ccam ext`）を確認してください。ラベルを付けるには、`herdr-core`か`hc`が、Claude Codeから見える`PATH`上に必要です。アプリのターミナルからsshで入ったシェルには`HC_TERMINAL_ID`がありますが、この2つはないことがあり、その場合ccamは何もしません。

### 再起動後、ペインが間違ったアカウントで開いた、またはまったく開かなかった（herdr）

会話にまだ終了したターンがなかったか、herdrが0.9.2より古いか、herdrの設定に`resume_agents_on_restore = false`があるか（[前述](#check-that-it-works)）、ccamがまだ報告していないペインをherdr自身のClaude Code連携が開き直したことが原因です（[前述](#leave-out-herdr-s-claude-code-integration)）。手動で続けるには、ペインのフォルダーで`ccam c2 --resume`を実行してください。

### 再起動後、ターミナルが空のシェルになった、または消えた（Herdrアプリ）

空のシェルになるのは、会話にまだ終了したターンがなかった、アプリがターミナルにトークンを付けるようになる前にターミナルを作った、またはセッションをccamが起動していなかった、のいずれかです。ターミナルが消えたのは、保持されていなかったためです。次回から`hc keep $HC_TERMINAL_ID`を実行してください（[前述](#get-the-conversation-back-after-a-restart)）。手動で続けるには、そのフォルダーで`ccam c2 --resume`を実行してください。

### 復元したセッションにオプションが足りない

コマンドに入るのは、Claude Codeプロセスが起動されたときのオプションです。あとから、たとえば`/add-dir`で設定したオプションは含まれません。復元コマンドの制限に反するコマンド（[復元で戻るもの](#what-a-restore-brings-back)を参照）には、モードとeffortレベルだけが残ります。

### `--pane needs herdr or the Herdr app`

herdrまたはHerdrアプリの中のClaude Codeセッションから実行しないと、`ccam agent --pane`はこのメッセージを表示し、終了コード2で終了します。セッションは、ペインかターミナルで起動してください。Herdrアプリでは、`herdr-core`か`hc`も`PATH`上に必要です。

### ヘルパーターミナルが開いたままになった（Herdrアプリ）

ccamは、失敗したエージェントや自分で止めたエージェントのターミナルを、理由を確認できるように残します。`hc read t5k`で内容を読み、不要になったら`hc rm t5k`で削除してください。回答のあとや、使用量の上限でエージェントがほかのアカウントで続くときは、ccamがターミナルを自分で削除します。

### ccamがターミナルでエージェントを起動できなかった（Herdrアプリ）

ccamは次の3つのいずれかを表示します。

- `herdr-core could not start the agent in a Herdr terminal (…)`または`the Herdr terminal did not start ccam`。ターミナルでは何も動きませんでした。ccamは開いたターミナルを削除し、`ccam agent`が`--pane`なしで行うのと同じように、代わりにタスクをバックグラウンドで実行します。
- `the agent's ccam in Herdr terminal t5k failed; see it with: hc read t5k`。ccamはターミナルで起動しましたが、Claude Codeを起動する前に失敗しました（たとえば`claude`が見つからなかった場合）。ccamは終了コード`1`で終了し、エラーを表示したターミナルを残します。
- `herdr-core did not see the agent's Claude Code start in Herdr terminal t5k, so ccam stopped it`。ccamは終了コード`1`で終了し、読めるようにターミナルを残します。

## ccamが行うこと

`ccam hook herdr`は、セッションの開始時と各ターンの終了時に実行されます。誰も操作していないセッション（`claude -p`、バックグラウンドセッション）、`ccam agent`のワーカー、サブエージェントのターン、ccamが起動していないセッションでは、処理を止めます。

- **herdrでは、**名前のために`herdr pane report-metadata … --display-agent "claude · c2"`を実行し、会話ファイルが存在してそのアカウントに属している場合は、復元コマンドのために`herdr pane report-agent-session … -- ccam run c2 --resume <id> …`を実行します。
- **Herdrアプリでは、**`hc label <terminal> ccam.account=c2`を実行し、同じコマンドの復元レコードをClaude Codeのターミナルに書き込みます。レコードにはそのターミナル自身のトークンで署名するので、アプリはそのターミナルの中のプログラムから届いたものだけを受け付けます。

`herdr`や`hc`の各呼び出しには2秒の制限時間があり、失敗はすべて無視し、フックは何も出力しません。そのため、プログラムがないか遅くても、フックのエラーとして表示されることはありません。設定するのは名前、ラベル、復元コマンドだけです。アプリがClaude Codeについて表示する状態（working、idle、blocked）はこれまでどおりアプリ自身のもので、ccamは報告しません。Claude Codeが終了すると、herdrもHerdrアプリも復元コマンドを破棄します。ターンごとに送り直しても問題はなく、拒否された報告が再試行される仕組みにもなっています。

## 関連項目

- [アカウントの切り替え](/features/launch)
- [別のアカウントで動くサブエージェント：herdrで使う](/features/agent#in-herdr)
- [スクリプト用のアカウント選び](/features/pick)
- [上限に達したときの続け方](/features/next)
- [ccamのインストール](/docs/install)
