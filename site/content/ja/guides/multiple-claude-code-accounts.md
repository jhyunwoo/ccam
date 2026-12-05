---
title: "1台のPCで複数のClaude Codeアカウントを使う"
description: "CLAUDE_CONFIG_DIRで複数のClaude Codeアカウントを並行して使い、切り替える方法です。シェルエイリアスで手動設定する方法と、ccamで自動化する方法を説明します。"
updated: 2026-12-05
order: 1
translation: machine
sourceHash: "c43b5d54d15c"
---

アカウントごとに専用の設定フォルダーを用意します。Claude Codeは`CLAUDE_CONFIG_DIR`環境変数で指定されたフォルダーを使い、ログイン、設定、履歴をフォルダーごとに別々に保存します。そのため、どのアカウントもログインしたままで、同時に実行することもできます。設定はシェルエイリアスを使って手動で行うことも、ccamに任せることもできます。

## 手動で設定するには？

これは[Claude Codeのドキュメントで紹介されている方法](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts)です。追加するアカウントごとに、`~/.bashrc`か`~/.zshrc`に次のような行を加えます。

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

新しいターミナルを開いて`claude-work`を実行します。フォルダーが新しいので、Claude Codeからログインを求められます。それ以降は、`claude`が1つ目のアカウント、`claude-work`が2つ目のアカウントになります。

WSLを使わないWindowsでは、PowerShellのプロファイル（`notepad $PROFILE`）に関数を書けば同じことができます。

```powershell
function claude-work { $env:CLAUDE_CONFIG_DIR = "$HOME\.claude-work"; try { claude @args } finally { Remove-Item Env:CLAUDE_CONFIG_DIR } }
```

## エイリアスだけでは足りないものは？

アカウントが2つならこの方法で十分です。ただし、次の点を知っておいてください。

- どのフォルダーも空の状態から始まります。設定も`CLAUDE.md`もMCPサーバーもなく、エージェントやスキルもありません。必要なものは自分でコピーするかリンクし、コピーした内容をそろえ続ける必要があります。
- エイリアスは対話型シェルの中でしか使えません。スクリプトやMakefile、ほかのプログラムからは見えません。
- MCPサーバーはログイン情報と同じ`.claude.json`に保存されるので、フォルダー間で単純にリンクすることはできません。
- 会話は始めたアカウントに残るので、別のアカウントで続けることはできません。
- すべてのアカウントの使用量をまとめて確認する手段がありません。

## 代わりに/loginで切り替えてもよいですか？

たまに切り替えるだけなら問題ありません。Claude Codeの中で`/login`と入力すると、今使っているフォルダーの[アカウントが切り替わります](https://code.claude.com/docs/en/quickstart)。ただし、ログインできるのは一度に1つのアカウントだけなので、切り替えるたびにログインし直すことになり、2つのアカウントを並行して実行することもできません。フォルダーを分ければ、どちらの問題も起きません。

## ccamで設定するには？

ccamは同じ考え方を自動化し、足りない部分を補います。

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work --shortcut ccwork
```

これで、`ccam personal`と`ccam work`で2つのアカウントを起動できます。仕事用のアカウントに付けたショートカット`ccwork`でも起動できます。これらはエイリアスではなく実際のプログラムなので、スクリプトの中でも使えます。`ccam`だけを実行すると一覧からアカウントを選べ、`ccam use work`でそのアカウントをデフォルトにできます。

設定、`CLAUDE.md`、MCPサーバー、拡張機能は最初から共有されます。`ccam next --continue`を使えば、もう一方のアカウントで会話を続けられます。会話履歴の共有を有効にすると、両方のアカウントがコピーではなく同じ会話を使います。`ccam usage`は、すべてのアカウントの5時間と週間の使用量をまとめて表示します。

すでに`~/.claude`を使っている場合は、そのアカウントを追加し直す代わりに`ccam import`を実行してください。`ccam migrate`を使えば、その設定、MCPサーバー、拡張機能を共有の`default`グループにコピーできます。

## どのアカウントで動いているかを確かめるには？

Claude Codeの中では、`/status`でログイン中のアカウントを確認できます。ccamを使う場合は、`ccam statusline install`を一度実行しておけば、ステータスラインにアカウント名と使用量が常に表示されます（例：`[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`）。

## WindowsやWSLでも使えますか？

Claude Codeは[Windowsでネイティブに動き、WSLの中でも動きます](https://code.claude.com/docs/en/setup)。`CLAUDE_CONFIG_DIR`はどちらでも使えるので、ネイティブのWindowsでも上のエイリアスやPowerShell関数で十分です。ccamもWindowsでネイティブに動きます。PowerShellで`irm https://ccam.dev/install.ps1 | iex`を実行してインストールするか、WSLの中でLinux用のコマンドを使ってインストールしてください。ショートカットは`ccwork.exe`になり、`settings.json`のようなファイルを共有するには開発者モードが必要です（[ccamのインストール](/docs/install)）。

## トラブルシューティング

**毎回ログインを求められる。** 新しいフォルダーで初めて起動したときは、必ずログインを求められます。その後も求められ続ける場合は、ログインの期限が切れたか、ログインが削除されています。`ccam login work`を実行してください（エイリアスなら、一度起動してログインします）。

**MCPサーバーが1つのアカウントにしか表示されない。** セッション内で`claude mcp add`を使って追加したサーバーはそのアカウントのものになり、`-s user`を付けなければそのフォルダー専用になります。`ccam mcp import work <server>`で、すべてのアカウントから使えるように移せます。

**アカウントごとに設定が違う。** `ccam share work`で、そのアカウントが何をどのグループを通じて共有しているかを確認できます。`ccam group join default work`は、変わる内容を表示したうえで、そのアカウントが`default`と同じ項目を共有するようにします。`ccam doctor --fix`は壊れたリンクを修復し、変更するファイルはすべてバックアップを残します。

**2つのアカウントで同じ会話を開いてしまう。** 1つの会話を2つのアカウントで同時に進めるのは避けてください。そうしようとすると、ccamが警告します。

## どちらを選ぶべきですか？

アカウントが2つで何も共有しないなら、エイリアスで十分です。設定やMCPサーバーを共有したい、アカウントをもっと増やしたい、使用量をひと目で確かめたい、会話を引き継ぎたい、という場合は、ccamを使えば管理の手間が省けます。違いは[エイリアスとの比較](/compare/aliases)に並べてあります。1つのログインを入れ替える方式のツールについては、[ccamとほかのアカウント切り替えツール](/compare/account-switchers)を参照してください。

複数のアカウントを使ってよいかどうかは、それぞれのアカウントに適用される規約によります。始める前に規約を読んでください。

**TeamとEnterpriseのシート。** アカウントの自動選択（`ccam next`、`--fallback`、`ccam pick`、`ccam agent`、ダッシュボードの`n`、有効にした場合の[`auto_switch`](/features/auto-switch)）は、同じClaude TeamまたはEnterpriseの組織に属するシートの間でも切り替えます。これはAnthropicの規約に違反するおそれがあります。この機能に頼る前に[よくある質問](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)を読み、所属する組織とAnthropicに確認してください。
