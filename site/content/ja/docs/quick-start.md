---
title: "初期設定"
metaTitle: "初期設定：Claude Codeアカウントの追加と切り替え"
description: "ccamを一から設定します。Claude Codeのアカウントを追加して設定を引き継ぎ、ccworkのようなショートカットを付け、プラグインを有効にして使用量を確認します。"
updated: 2026-12-26
order: 2
translation: machine
sourceHash: "a786d54356d8"
---

このページでは、ccamをインストールした直後の状態から、短いコマンド1つでアカウントを切り替えられるようになるまでを順に説明します。先に[ccamをインストール](/docs/install)してください。ccamを使うにはClaude Codeが必要です。すでにClaude Codeを使っている場合は、始める前にこのページの最後にある[すでに~/.claudeを使っている場合](#already-using-claude)を読んでください。

## 1. 最初のアカウントを追加する

```sh
ccam add
```

ウィザードが、`personal`や`work`のようなアカウント名、ほかのアカウントと共有する項目、ショートカットコマンドを作るかどうか（手順3を参照）を順に尋ねます。続いて`claude auth login`を実行してブラウザーを開くので、そこでサインインします。リモートマシンでは、ブラウザーが読み込めない`http://localhost:…/callback`のページで止まることがあります。その場合は、そのページのアドレスをターミナルに貼り付ければ、ccamがサインインを完了します。サインインが終わると、次のように表示されます。

```console
✓ personal (me@example.com) added
  no shortcut (add one with `ccam shortcut personal ccpersonal`)
```

## 2. 今までの設定を引き継ぐ

以前からClaude Codeを使っていれば、設定、`CLAUDE.md`、拡張機能は`~/.claude`に、MCPサーバーは`~/.claude.json`に入っています。最初のアカウントを追加すると、ウィザードがこれらを共有の`default`グループにコピーするかどうかを尋ねるので、コピーすればすべてのアカウントで使えます。断った場合や、ウィザードを使わずにアカウントを追加した場合は、自分で次を実行してください。

```sh
ccam migrate
```

どちらの場合も、ccamはコピーする内容を表示し、実行する前に確認を求めます。`~/.claude`は読み取るだけで、ログインをコピーすることはありません。会話履歴も、`--history`を付けない限りコピーしません。詳しくは[既存の環境をコピーする](/features/share#copy-an-existing-setup)を参照してください。

## 3. 2つ目のアカウントを追加する

```sh
ccam add work
```

名前はコマンドラインで指定したので、ウィザードは名前の質問を飛ばし、参加するグループを`default`にチェックが入った状態で表示します。今回は`ccwork`のような専用のショートカットコマンドを付けて、短いコマンド1つで起動できるようにしましょう。グループを選んだあと、ウィザードは次のように尋ねます。

```console
 Create a shortcut command for work? [y/N]
 A command such as ccwork that opens Claude Code as this account.
```

`y`を押したら名前を入力します。Enterキーだけを押すと、提案された名前になります。

```console
 Shortcut name [ccwork]: █
 a-z, 0-9, '.', '-' and '_'; Enter alone uses ccwork
```

続いて、ブラウザーでもう一方のアカウントにサインインします。ccamが、追加したアカウントとそのショートカットを表示します。

```console
✓ work (work@example.com) added
  shortcut: ccwork
```

## 4. アカウントを切り替える

`ccam work`は、workアカウントでClaude Codeを起動します。ショートカットの質問を飛ばした場合でも、ショートカットはいつでも追加できます。

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

これで、次のどのコマンドでもworkアカウントでClaude Codeが起動します（`2`は`ccam list`でのこのアカウントの番号です）。

```sh
ccwork
ccam work
ccam 2
```

`ccam`だけを実行すると[ダッシュボード](/features/dashboard)が開きます。矢印キーか番号でアカウントを選び、Enterキーを押してください。アカウントを起動するすべての方法は、[アカウントの切り替え](/features/launch)で紹介しています。

ショートカットやアカウント名のあとに書いたものはすべてそのままClaude Codeに渡るので、使い慣れたオプションをこれまでどおり使えます。

```sh
ccwork --resume
ccam work -p "fix the failing test" --output-format json
cat error.log | ccwork -p "what caused this?"
```

## 5. プラグインとステータスラインを有効にする

あと2つ設定しておくと、使用量の上限に対処しやすくなります。まず、Claude Codeの中でccamプラグインをインストールします。

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

プラグインは、セッションが使用量の上限で止まると知らせ、ccamがそのアカウントを早すぎるタイミングで再び選ばないよう、上限を記録します。さらに`/ccam:switch`を追加し、Claudeが`ccam agent`でタスクの一部をほかのアカウントに任せられるようにします。インストールは1回で十分です。`default`グループは拡張機能と`settings.json`を共有しているので、グループ内のすべてのアカウントにプラグインが入ります。どのアカウントが読み込んでいるかは`ccam ext`で確認できます。[スキルとプラグイン](/docs/skills)では、各スキルとコマンドがどんな場面に向いているかを説明しています。

次に、Claude Codeのステータスラインにアカウント名と使用量を表示します。

```sh
ccam statusline install
```

これでステータスラインに`[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`のように表示されます（上限ごとにバーとリセットまでの残り時間が付きます）。そのため、気づかないうちに上限に達して驚くことがなくなります。

## 6. 共有する項目を選ぶ

デフォルトでは、MCPサーバー、`settings.json`、グローバルの`CLAUDE.md`、拡張機能（エージェント、コマンド、スキル、プラグイン）を、`default`グループを使ってアカウント間で共有します。会話履歴は共有しません。アカウントをまたいで会話を続けたい場合は、会話履歴をグループに追加します。

```sh
ccam group set default --add history
```

ccamは何かを変更する前に、アカウントごとに何を移動するかを表示します。詳しくは[アカウント間の共有](/features/share)を参照してください。

## 7. 使用量を確認し、上限に達しても作業を続ける

```sh
ccam usage
ccam next --continue
```

`ccam usage`は、すべてのアカウントの5時間と週間の使用量を表示します（[すべてのアカウントの使用量](/features/usage)）。アカウントが上限に達したら、`ccam next --continue`で次のアカウントに切り替えて同じ会話を開けます。Claude Codeの中からなら、`/ccam:switch`で同じことができます（[上限に達したときの続け方](/features/next)）。LinuxとmacOSでは、[アカウントの自動切り替え](/features/auto-switch)を有効にすれば、この切り替えをccamに任せられます。長いタスクでは、Claudeが[`ccam agent`](/features/agent)でタスクの一部をほかのアカウントに任せることもできます。

## すでに~/.claudeを使っている場合

もう一度サインインする代わりに、そのフォルダーを登録します。

```sh
ccam import
```

フォルダーはその場所に残り、素の`claude`もこれまでどおり使えます。
