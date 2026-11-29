---
title: "ccamとシェルエイリアスの比較"
description: "複数のClaude Codeアカウントを使う方法として、CLAUDE_CONFIG_DIRを使うシェルエイリアスとccamを機能ごとに比べます。"
updated: 2026-10-26
order: 1
translation: machine
sourceHash: "c30d84bceba0"
---

アカウントごとにシェルエイリアスを作るのが、複数のClaude Codeアカウントを使ういちばん簡単な方法です。ccamも内部では同じことをしていて、その上に共有、切り替え、使用量の確認を加えています。

## エイリアスで設定する

追加するアカウントごとに`~/.bashrc`か`~/.zshrc`に1行を加え、新しいターミナルを開いて、一度エイリアスを実行してログインします。

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

`claude`はそのまま1つ目のアカウントとして使え、`claude-work`で2つ目のアカウントを起動します。これは[Claude Codeのドキュメントで紹介されている方法](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts)です。

## ccamで設定する

ccamをインストールしてアカウントを追加します。ここでは、そのアカウント専用のショートカットコマンドも作ります。

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add work --shortcut ccwork
```

`ccam work`と`ccwork`のどちらでもアカウントを起動でき、どちらもスクリプトから使えます。

## 並べて比較

| | シェルエイリアス | ccam |
| --- | --- | --- |
| ログインを分ける | 可 | 可 |
| アカウントごとの設定作業 | `~/.bashrc`を編集してログイン | `ccam add` |
| スクリプトやほかのプログラムから使う | 不可。エイリアスはシェルの中だけで有効 | 可。`ccam work`も`ccwork`のようなショートカットも実際のコマンド |
| 設定、`CLAUDE.md`、拡張機能の共有 | 手作業でコピーかリンク | 可。項目ごとに選べ、バックアップ付き |
| MCPサーバーの共有 | アカウントごとに手作業 | `ccam mcp add`を一度実行 |
| 別のアカウントで会話を続ける | 不可 | `ccam next --continue` |
| すべてのアカウントの使用量 | 不可 | `ccam usage` |
| 最も余裕があるアカウントを選ぶ | 不可 | `ccam next --auto` |
| 上限に達した`-p`のジョブを別のアカウントで再実行 | 不可 | `ccam --fallback` |
| プロジェクトのフォルダーごとのアカウント | 不可 | `ccam folder` |
| ステータスラインにアカウント名を表示 | 不可 | `ccam statusline install` |
| 壊れたリンクの修復 | 手作業 | `ccam doctor --fix` |
| 追加のソフトウェア | なし | 静的バイナリ1つ |

アカウントが2つで、アカウント間で何も共有しなくてよいなら、エイリアスを選んでください。複数のアカウントを1つの環境のように使いたいなら、ccamを選んでください。最初はエイリアスで始めて、あとからccamに移ることもできます。`ccam import`は、既存の`~/.claude-*`フォルダーをその場所のまま登録します。

[1台のコンピューターで複数のアカウントを使う方法](/guides/multiple-claude-code-accounts)では、両方のやり方を順を追って説明しています。[ccamとほかのアカウント切り替えツール](/compare/account-switchers)では、1つのログインを入れ替えるツールとccamを比べています。
