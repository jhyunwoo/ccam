---
title: "CLAUDE_CONFIG_DIRの解説"
description: "Claude CodeでCLAUDE_CONFIG_DIRが果たす役割、フォルダーに保存される内容、macOSでのログインの保存先、アカウント間で共有できるファイルを説明します。"
updated: 2026-11-29
order: 4
translation: machine
sourceHash: "e6982b4bbd14"
---

`CLAUDE_CONFIG_DIR`は、`~/.claude`の代わりに使うフォルダーをClaude Codeに伝えます。ログイン、設定、MCPサーバー、プラグイン、会話履歴など、アカウントに固有のものはすべてそのフォルダーに保存されます。別々のフォルダーを指定すれば、アカウントを分けられます。

```sh
CLAUDE_CONFIG_DIR=~/.claude-work claude
```

## CLAUDE_CONFIG_DIRは公式にサポートされていますか？

はい。Claude Codeは[環境変数](https://code.claude.com/docs/en/env-vars)の一覧で、設定フォルダーを変更する方法としてこの変数を挙げ、「複数のアカウントを並行して使うのに便利」と説明しています。[認証ガイド](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts)でも、複数のアカウントでログインする方法としてこの変数を使っています。シェルやユーザー設定では指定できますが、プロジェクトの設定では指定できません。

## フォルダーには何が入っていますか？

Claude Code 2.1.309で確認した内容です。

| パス | 内容 | 共有 |
| --- | --- | --- |
| `.credentials.json` | ログイントークン（Linux、Windows）、MCPのOAuthトークン | 不可 |
| `.claude.json` | アカウント情報、ユーザーMCPサーバー、プロジェクトごとの状態 | 不可（MCPサーバーは別の方法で共有） |
| `settings.json` | 権限、フック、モデル、ステータスライン、プラグイン | 可 |
| `CLAUDE.md` | 全体に適用される指示 | 可 |
| `agents/`、`commands/`、`skills/`、`plugins/` | 拡張機能 | 可 |
| `projects/` | `.jsonl`ファイルとして保存された会話、プロジェクトごとのメモリー | 可 |
| `history.jsonl` | プロンプトの履歴 | 可 |
| `sessions/`、`shell-snapshots/`、`cache/`など | 実行時の状態 | 不可 |

## つまずきやすい点は？

**`CLAUDE_CONFIG_DIR`を設定していないと、`.claude.json`は`~/.claude`の中にありません。** このときClaude Codeは、フォルダーの隣の`~/.claude.json`にこのファイルを置きます。`CLAUDE_CONFIG_DIR=~/.claude`を使い始めると、Claude Codeは代わりに`~/.claude/.claude.json`を探すので、アカウントが見つかりません。`ccam import`は、この2つのファイルをリンクしてこの問題を解決します。以前に`CLAUDE_CONFIG_DIR=~/.claude`で実行したことがあり、`~/.claude`にすでに独自の`.claude.json`がある場合は、どちらが正しいかはユーザーにしか判断できないので、ccamは両方のファイルを残し、その旨を知らせます。

**macOSでは、ログインはフォルダーではなくキーチェーンにあります。** Claude Codeはログインを`Claude Code-credentials`という名前で保存します。`CLAUDE_CONFIG_DIR`を設定している場合は、名前の末尾に`-`と、フォルダーパスのSHA-256の先頭8桁（16進数）が付きます。キーチェーン項目のアカウント名は`$USER`です。そのため、フォルダーが違えばキーチェーンの項目も別になり、フォルダーを移動したり名前を変えたりするとログインが失われます。macOSで`ccam rename`がフォルダーの名前を変えないのはこのためです。キーチェーンへの書き込みが拒否された場合、Claude Codeは[ドキュメント](https://code.claude.com/docs/en/authentication#credential-management)に書かれているとおり、代わりにフォルダー内の`.credentials.json`を使います。

**すべてのサインインがフォルダーに保存されるわけではありません。** APIキーを使わないClaude Consoleのサインインはフォルダーの外に保存されるので、フォルダーを分けても、この種のサインインを2つ使い分けることはできません。claude.aiのログインとAPIキーは、フォルダーごとに保存されます。

## Windowsではフォルダーはどこにありますか？

デフォルトでは`%USERPROFILE%\.claude`です。ログインはその中の`.credentials.json`に保存されます。Claude CodeがWindowsの資格情報マネージャーを使うように設定されている場合は、macOSと同じようにフォルダーパスから作った名前で、資格情報マネージャーに保存されます。追加するアカウントごとに、LinuxやmacOSと同じ方法で`CLAUDE_CONFIG_DIR`に別のフォルダーを設定してください。

## フォルダー間でファイルを共有できますか？

シンボリックリンクが使えます。Claude Codeは、リンクになっている`settings.json`や`projects/`フォルダーを通して読み書きし、リンクはそのまま保ちます。例外はMCPサーバーです。ログインと同じ`.claude.json`に保存されるので、代わりに`--mcp-config`で渡してください。

ccamは、これらのルールをそのまま土台にしています。フォルダーをどうリンクするかは[共有](/features/share)を、全体像は[複数アカウントのガイド](/guides/multiple-claude-code-accounts)を参照してください。
