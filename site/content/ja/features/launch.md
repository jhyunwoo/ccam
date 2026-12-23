---
title: "アカウントの切り替え"
description: "ccam <name>、番号、ccworkのようなショートカット、ダッシュボードのどれかで、好きなアカウントのClaude Codeを起動します。引数はそのままclaudeに渡ります。"
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

アカウントを切り替えるには、使いたいアカウントでClaude Codeを起動します。方法は`ccam work`、`ccam 2`、`ccwork`のようなショートカット、ダッシュボードのいずれかです。名前のあとに書いたものはすべてそのまま`claude`に渡るので、ターミナルでも、スクリプトでも、パイプで入力を渡すときでも、`claude`と入力するところならどこでも使えます。セッションは終了するまで同じアカウントのままです。会話を別のアカウントに引き継ぐ方法は、[上限に達したときの続け方](/features/next)を参照してください。

## 使い方

### アカウントを起動する

```sh
ccam work
ccam 2
ccam run work
```

`ccam work`はアカウント`work`でClaude Codeを起動し、`ccam 2`は`ccam list`で番号が2のアカウントを起動します。`ccam run work`は`ccam work`の長い形式です。名前を付けない`ccam run`は、今のフォルダーに設定したアカウントか、デフォルトのアカウントを起動します（[後述](#without-an-account-name)）。アカウント名には`add`、`list`、`run`、`usage`などのccamのコマンド名を使えないので、`ccam <word>`の意味があいまいになることはありません。

### Claude Codeに引数を渡す

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

ccamはアカウント名のあとにある引数を読まずに、同じ順番のまま`claude`に渡します。そのため、`ccam work --resume`は`work`アカウントで`claude --resume`を実行し、`ccam work --help`はClaude Codeのヘルプを表示します。名前のあとの`--`は省略できます。標準入力、終了コード、シグナルは`claude`と同じように扱われるので、パイプで入力を渡したり、スクリプトから実行したりできます。

ccamが自分のオプションとして読むのは、アカウント名より前にあるものだけです。対象は`--dry-run`と`--fallback`（後述）、`auto_switch`が有効なときに[セッションをそのアカウントに残す](/features/auto-switch#keep-one-session-on-its-account)`--no-auto-switch`、最初の引数に置いた`-v`または`--version`（`ccam <version>`を表示）、そして`-h`または`--help`（`ccam --help`や`ccam run --help`の形でccamのヘルプを表示）です。名前のあとにある引数は、`--dry-run`や`--help`も含めてすべてClaude Codeのオプションとして扱われます。

### ショートカットコマンド

ショートカットは、1つのアカウント専用のコマンドです。たとえば`work`用に`ccwork`を作れます。`ccam add`の途中で作成を勧められるほか、あとから`ccam shortcut`で追加することもできます。

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

これで、`ccwork --resume`は`ccam work --resume`と同じ動作になります。名前の変更、削除、Windowsでの扱いは[ショートカットコマンド](/features/shortcuts)で説明しています。

### ダッシュボード

引数なしの`ccam`は、標準入力と標準出力がターミナルなら[ダッシュボード](/features/dashboard)を開き、そうでなければ`ccam list`と同じ一覧を表示します。矢印キーか番号の入力でアカウントに移動し、`Enter`を押すと、そのアカウントが起動します。`n`は最も余裕があるアカウントを起動し、`o`では`--continue`、`--resume`などの引数を選べます。ダッシュボードはClaude Codeが起動する前に閉じるので、ターミナルは先に元の状態に戻ります。

### アカウント名を省略する

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

最初の引数が`-`で始まり、ccam自身のフラグでもない場合は、ccamがアカウントを選んで、すべての引数をClaude Codeに渡します。使うのは、[`ccam folder`](/features/folder)で今のフォルダーに設定したアカウントで、なければデフォルトのアカウントです。デフォルトのアカウントは`ccam use`で設定したアカウントで、設定していなければ番号が最も小さいアカウントになります（[詳細](/docs/account-selection#starting-without-an-account-name)）。

`ccam use work`は`work`をデフォルトのアカウントにします。`ccam folder work ~/code/company`は、デフォルトがどのアカウントであっても、そのフォルダーとその下のすべてのフォルダーで`work`を使うようにします。

### 起動内容を事前に確認する

```sh
ccam --dry-run work -p "fix the tests"
```

`--dry-run`は、ccamが実行するはずのコマンドを表示し、Claude Codeを起動せずに終了します。`ccam --dry-run work`、`ccam run --dry-run work`、`ccam --dry-run`（今のフォルダーのアカウントかデフォルトのアカウント）の形で使え、`--dry-run`と`--fallback`はどちらを先に書いてもかまいません。

ドライランは、そのままシェル（WindowsではPowerShell）に貼り付けられる1行を出力します。行の先頭には、この起動で環境に加わる変更が並びます。`CLAUDE_CONFIG_DIR`と`CCAM_PROFILE`は常に表示され、取り除く変数（引き継いだ`CCAM_RELAY`など）は`env -u <name>`で示されます。[APIキーのアカウント](/features/api)では、エンドポイント、モデル、キーの取得元（`ANTHROPIC_API_KEY="$WORK_KEY"`）も表示されますが、キーそのものは表示されません。

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

PowerShellの行は、シェルの`VAR=x cmd`と同じように、実行後に変数を元に戻します。また、`Start-Process`でClaude Codeにコマンドラインを渡すので、Windows PowerShell 5.1でもPowerShell 7でも同じように動きます。起動で変数に空の値を設定する場合は、その下の`#`で始まる行で、7.5より前のPowerShellではそうした変数が空になる代わりに削除されることを知らせます。npmでインストールした`claude.cmd`の場合、この行は起動時と同じ`cmd.exe`のコマンドを実行します（[後述](#safety-and-edge-cases)）。起動時に拒否される引数は、ドライランでも失敗します。

### 上限に達したら再実行する

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback`は、`-p`や`--print`で実行するときのオプションです。アカウントが使用量の上限に達すると、ログイン済みで最も余裕があるアカウントで同じコマンドを実行し直し、最後まで終わった実行の出力だけを返します（[判断のしかた](/features/next#run-again-at-the-limit)）。`-p`がなければccamは止まり、`ccam next --auto --continue`を案内します。

## しくみ

ccam経由で起動すると、Claude Codeが立ち上がるまでの時間が約4ミリ秒増えます。ccamは`~/.config/ccam/config.toml`を読み込んでアカウントを見つけ、アカウントのフォルダーとグループの間のリンクを確認し、グループのMCPサーバーを追加し、セッションを記録してから、自分自身を`claude`に置き換えます。このとき`CLAUDE_CONFIG_DIR`にはアカウントのフォルダー、`CCAM_PROFILE`にはアカウント名が設定されます。`relay`や[`auto_switch`](/features/auto-switch)を有効にしない限り、ccamのプロセスは何も残りません。各手順の詳細は[ccamのしくみ](/docs/how-it-works#starting-claude-code)で説明しています。

### Remote Control

`ccam work rc`（または`ccam work remote-control`）は、`work`アカウントでClaude CodeのRemote Controlを起動します。Remote Controlのセッションは、アカウントの`.claude.json`にあるMCPサーバーしか読み込みません。そのため、アカウントがMCPサーバーを共有している場合は、先にそこへコピーするかどうかをccamが尋ねます（[ccamでRemote Controlを使う](/guides/remote-control)）。

## 安全性と特殊なケース

- シェルに`CLAUDE_CODE_OAUTH_TOKEN`、`ANTHROPIC_API_KEY`、`ANTHROPIC_AUTH_TOKEN`が設定されていると、Claude Codeはアカウント自身のログインではなく、そのキーやトークンを使うことがあります。そのためccamは、起動する前に標準エラー出力で警告します（`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`）。ccamはこれらの変数を読むだけです。ただし[APIキーのアカウント](/features/api)では、逆にこれらの変数を消去します。
- 存在しない名前や番号を指定すると`no account "<name>"`と表示して止まり、`ccam list`を案内します。アカウントが1つもない場合は、`ccam add <name>`で追加するよう求めます。
- 共有しているパスが通常のファイルになっていたり、間違った場所を指していたりすると、ccamは`stopped because of share link problems:`と表示して止まり、問題を一覧にして、`ccam doctor --fix`を実行するよう求めます。起動の途中でデータを移動することはありません。
- このアカウントと会話履歴を共有している（同じグループの）別のClaude Codeセッションが同じフォルダーで動いていると、ccamは履歴が混ざるおそれがあると警告し、`Run anyway? [y/N]`と尋ねます。フォルダーは、シンボリックリンクを解決したうえで比較します。ターミナルがない場合（`/dev/null`からの標準入力もターミナルなしとみなします）や、バックグラウンドのジョブから実行した場合は、警告を表示して続行します。新しく`-p`で実行する場合は独立した会話を始めるので、警告は出ません。`--version`、`--help`、`mcp`、`auth`、`plugin`のように会話を開かないサブコマンドは、この確認の対象外です。
- `--dry-run`では、MCPの同期、新しいサーバーの通知、`mcp list`についての注記、履歴の確認、セッションの目印、ターミナルのタイトル、最終使用日時の記録を省き、execもしません。共有リンクの確認は行い、足りないリンクは通常の起動と同じように作成します。
- `work`がすでに実行中のときに`ccam work rc`を実行すると、`.claude.json`には触れずにそのことを表示し、グループのサーバーなしでRemote Controlを起動します。サーバーをコピーするには、セッションが終わってからもう一度実行してください。`--dry-run`ではメッセージを表示するだけで、確認もコピーもしません。
- `mcp_strategy = "sync"`のとき、同期に失敗すると`ccam: MCP sync failed (launching anyway): …`と表示し、Claude Codeはそれまでのサーバーのまま起動します。
- Windowsでは、npmでインストールした`claude.cmd`を`cmd.exe`の中でフルパスで実行し、すべての引数を引用符で囲みます。こうして、`cmd.exe`がどの引数も自分の構文（`&`、`%PATH%`）として解釈しないようにしています。改行を含む引数はこの方法では渡せないので受け付けず、ネイティブ版のClaude Codeをインストールするよう案内します。

## 関連項目

- [ショートカットコマンド](/features/shortcuts)
- [フォルダーごとのアカウント](/features/folder)
- [ダッシュボード](/features/dashboard)
- [ccamのしくみ](/docs/how-it-works)
- [ccamでRemote Controlを使う](/guides/remote-control)
- [コマンドリファレンス](/docs/commands)
