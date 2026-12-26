---
title: "VS Codeで複数のClaude Codeアカウントを使う"
description: "ccamのアカウントごとにVS Codeのプロファイルを作り、Claude Code拡張機能でフォルダーごとに別のClaudeアカウントを使う方法と、使える機能、使えない機能を説明します。"
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "8e72ac43ccec"
---

VS CodeのClaude Code拡張機能は、ccamにどんなアカウントがあっても`~/.claude`を使います。アカウントごとにVS Codeのプロファイルを1つ作れば、フォルダーはそれぞれのアカウントで開きます。

- 2つのウィンドウで2つのアカウントを同時に使えます。
- VS Codeはフォルダーのプロファイルを覚えていて、再起動したあともそのまま使います。
- 拡張機能は、ccamにすでにあるログインを使います。ログインし直す必要はありません。

VS Codeの統合ターミナルでは、これらの設定はどれも不要です。`ccam work`は、ほかのターミナルと同じように動きます。

## 設定する

アカウントごとに一度だけ行います。ここでは、アカウント`work`とフォルダー`~/code/company`を例にします。

**1. アカウントのフォルダーを調べます。** `ccam list --json`が`dir`として表示します。

```console
$ ccam list --json | grep '"dir"'
    "dir": "/home/me/.local/share/ccam/profiles/work",
```

**2. VS Codeのプロファイルを作ります。** コマンドパレットを開いて「**Profiles: New Profile…**」を実行し、名前を`work`にして、Defaultプロファイルからコピーします。こうすると、拡張機能と設定が引き継がれます。

**3. プロファイルにアカウントを指定します。** 新しいプロファイルを使っているウィンドウで「**Preferences: Open User Settings (JSON)**」を実行し、手順1のパスを使って次の内容を追加します。

```json
{
  "claudeCode.environmentVariables": [
    { "name": "CLAUDE_CONFIG_DIR", "value": "/home/me/.local/share/ccam/profiles/work" }
  ]
}
```

パスは省略せずに書いてください。拡張機能は`~`と相対パスを無視します。Windowsでは、バックスラッシュをそれぞれ2つ重ねてください（`"C:\\Users\\me\\.local\\share\\ccam\\profiles\\work"`）。

**4. そのプロファイルでフォルダーを開きます。**

```sh
code --profile work ~/code/company
```

`--profile`が必要なのは最初の1回だけです。それ以降は、どの方法で開いても、VS Codeはそのフォルダーをプロファイル`work`で開きます。

**5. アカウントを確認します。** Claude Codeのパネルで`/`を入力し、「**Status**」を選びます。ログインしているアカウントが表示されます。

## 使える機能

| | VS Codeでは |
| --- | --- |
| ログイン | アカウント自身のもの。`ccam work`と同じ |
| 共有の設定、`CLAUDE.md`、スキル、プラグイン、会話履歴 | 可。アカウントのフォルダーにリンクされている（[共有](/features/share)） |
| 共有MCPサーバー | ccamがアカウントの`.claude.json`にコピーしたあとだけ可。下の説明を参照 |
| 会話を別のアカウントに移す | 不可。バージョン2.1.347以降の拡張機能は、別のログインで会話を続けることを[拒否](https://github.com/anthropics/claude-code/issues/117760)し、代わりにコピーを提案する |
| `auto_switch`、`relay`、`ccam folder` | 不可。ccamがClaude Codeを起動したときに働く |
| [APIキーのアカウント](/features/api) | 不可。ccamはClaude Codeを起動するときに設定を渡す |

**MCPサーバー。** 通常、ccamはClaude Codeを起動するときに共有サーバーを渡しますが、ここで起動するのはVS Codeです。`~/.config/ccam/config.toml`の先頭に`mcp_strategy = "sync"`を書き、そのアカウントのVS Codeのウィンドウとセッションを閉じてください。ccamは使用中のアカウントには書き込まないからです。そのあと`ccam work`を一度実行すると、ccamが共有サーバーをアカウントの`.claude.json`にコピーします。共有サーバーを変更したあとも、同じ手順を行ってください。

## 避けること

- **拡張機能のSwitch account。** フォルダーそのものが別のアカウントでログインした状態になるので、`ccam work`もそのアカウントを使います。代わりに、別のプロファイルでフォルダーを開いてください。
- **`CLAUDE_CONFIG_DIR=… code <folder>`。** 一見うまく動きます。しかし、同じVS Codeであとから開くフォルダーもすべてそのアカウントになり、再起動するとそのアカウントは使われなくなります。
- **`claudeCode.claudeProcessWrapper`。** ラッパーを使うと、セッションはデフォルトの権限モードで始まり、拡張機能はセッションの削除もターミナルの読み取りもできなくなります。
- **プロジェクトの`.vscode/settings.json`。** VS Codeは、ここに書いた`claudeCode.environmentVariables`を無視します。

macOS上のVS Code 1.151とClaude Code拡張機能2.1.358で確認しました。
