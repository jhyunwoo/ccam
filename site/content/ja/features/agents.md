---
title: "すべてのアカウントのバックグラウンドセッション"
description: "ccam agentsは、全アカウントのClaude Codeのバックグラウンドエージェントと開いているセッションを1つの表にまとめます。ccam attachはIDを指定して1つを開きます。"
updated: 2026-11-29
order: 14
translation: machine
sourceHash: "39ba698776aa"
---

Claude Codeは、バックグラウンドセッション（`claude --bg`、エージェントビュー）をアカウントごとに管理しています。そのため`claude agents`には、実行しているアカウントのセッションしか表示されません。`ccam agents`はすべてのアカウントに一度に問い合わせて、まとめて一覧表示します。`ccam attach <id|name>`は、バックグラウンドセッションを、そのセッションを始めたアカウントで開きます。

## 使い方

### バックグラウンドセッションを始める

```sh
ccam work --bg "fix the flaky test"
```

`--bg`はClaude Code自身のオプションです。ccamはこれを、アカウント名のあとにあるほかの引数と同じようにそのまま渡すので、`work`アカウントのセッションがバックグラウンドで動きます。

### すべてのアカウントのセッションを一覧表示する

```sh
ccam agents
ccam agents --all
ccam agents --json
```

`ccam agents`はすべてのアカウントに一度に問い合わせ、それぞれのセッションを新しい順に1つの表にまとめます。

```console
$ ccam agents
Account   ID        Name   State           Folder      Started
work      -         -      open (busy)     ~/code/web  just now
personal  49ec0028  probe  blocked, idle   ~/code/app  12m ago
Open a background session with `ccam attach <id>`.
```

`State`には、バックグラウンドセッションの状態（`working`、`blocked`、`done`、`failed`、`stopped`）と、そのプロセスが何をしているか（`busy`、`waiting`、`idle`）が表示されます。開いている対話型のセッションは`open`です。

`--all`を付けると、完了、失敗、停止したバックグラウンドセッションも表示します。`--json`はスクリプト向けにセッションをJSONで出力し、それぞれに所属する`account`が付きます。

### セッションを開く

```sh
ccam attach 49ec0028
ccam attach 49ec
ccam attach probe
```

`ccam attach <id|name>`は、バックグラウンドセッションを、そのセッションを始めたアカウントで開きます。2行目のように、IDは先頭の一部だけでも、1つに決まれば十分です。3行目のように、どのIDの先頭にも当たらない語は、大文字と小文字を区別せずにセッションの名前と照合します。

IDのあとに書いたものは、フラグも含めてすべてそのまま`claude attach`に渡ります。`ccam attach 49ec --dry-run`なら、`--dry-run`はClaude Codeに渡されます。代わりにコマンドを表示させるには、`--dry-run`をIDの前に置きます（`ccam --dry-run attach 49ec`または`ccam attach --dry-run 49ec`）。

## しくみ

1. ccamはすべてのアカウントについて、アカウントの`CLAUDE_CONFIG_DIR`を設定して`claude agents --json`（指定があれば`--all`付き）を並列に実行します。タイムアウトはそれぞれ15秒です。この処理はアカウント自身のセッション一覧を読むだけで、Claude Codeのバックグラウンドサービスは起動しません。
2. 各エントリーにアカウント名を付け、一覧を開始時刻の新しい順に並べます。応答しないアカウントは、標準エラー出力に名前を表示して一覧から外します。その場合ccamは終了コード1で終わるので、スクリプトが失敗を空の一覧と取り違えることはありません。
3. `ccam attach`は、Claude Codeがバックグラウンドセッションを保存する`jobs/<id>`を各アカウントのフォルダーで探し、`ccam <name>`がClaude Codeを起動するのと同じ方法で、そのアカウントで`claude attach <id>`を実行します。どのIDの先頭にも当たらない語は、大文字と小文字を区別せずにセッション名と照合します。IDらしく見える語が名前として扱われることはありません。

## 安全性と特殊なケース

- バックグラウンドセッションのIDは、1つのアカウントに属します。別のアカウントで実行した`claude attach`では見つかりません。これを解決するのが`ccam attach`です。
- 2つのアカウントのセッションで、IDの先頭部分や名前の語が重なる場合、`ccam attach`は該当するセッションを一覧表示し、もっと長いIDや名前を指定するよう求めます。
- ccamは共有MCPサーバーを`--mcp-config=<file>`という1つの引数でClaude Codeに渡します。`claude agents`と`claude attach`はこれを受け付け、バックグラウンドセッションは再起動したときもそのファイルを使い続けます。
- APIキーのアカウントのバックグラウンドサービスは、サービスを起動したシェルからキーを受け取ります。サービスにキーが渡るように、そのようなアカウントの最初のバックグラウンドセッションはccam経由で起動してください（`ccam gw --bg …`）。

## 関連項目

- [アカウントの切り替え](/features/launch)
- [スクリプト用のアカウント選び](/features/pick)
- [ダッシュボード](/features/dashboard)
