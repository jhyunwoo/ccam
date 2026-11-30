---
title: "ccamでRemote Controlを使う"
description: "ccam <name> rcで任意のアカウントのClaude Code Remote Controlを起動する方法、使えるオプション、共有MCPサーバーのコピーを勧める理由、問題の解決法を説明します。"
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc`は、`work`アカウントでClaude CodeのRemote Controlを起動します。これで、このコンピューター上のセッションをclaude.ai/codeやClaudeのモバイルアプリから操作できます。動作は`claude rc`と同じですが、違いが1つあります。アカウントがMCPサーバーを共有している場合、ccamはそれらをアカウントの`.claude.json`にコピーするかどうかを一度だけ尋ねます。Remote Controlのセッションがサーバーを読み込むのは、このファイルだけだからです。

## 起動する

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc`は`work`アカウントで、`ccam 2 rc`は`ccam list`の2番のアカウントでRemote Controlを起動します。`remote-control`は`rc`を省略しない形です。[ショートカット](/features/shortcuts)でも同じように使えます。`ccwork rc`は`ccam work rc`と同じです。作業したいフォルダーでコマンドを実行してから、`work`と同じClaudeアカウントでログインしたclaude.ai/codeかClaudeアプリを開いてください。

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

`rc`のあとのオプションは、そのままRemote Controlに渡ります。`--name laptop`はclaude.ai/codeに表示されるセッションに名前を付け、`--spawn worktree`は新しいセッションをそれぞれ専用のgit worktreeで起動します（[Remote Controlのオプション](#remote-control-options)）。

```sh
ccam --dry-run work rc
```

アカウント名の前に`--dry-run`を付けると、コマンドを実行せずに表示します（[ccamのオプション](#ccam-options-and-settings)）。

## オプション

ここでは2種類のオプションが関わります。アカウント名の前に書くか、ccamの設定に書くccam自身のオプションと、`rc`のあとに書いてそのままClaude Codeに渡るRemote Controlのオプションです。

### ccamのオプションと設定

| オプションまたは設定 | 動作 | デフォルト |
| --- | --- | --- |
| `--dry-run`（アカウント名の前） | 環境変数とコマンドを表示し、MCPの通知があればそれも表示します。確認もコピーもしません | オフ |
| `~/.config/ccam/config.toml`の先頭に書く`mcp_strategy = "sync"` | Remote Controlかどうかにかかわらず、起動のたびにグループのサーバーを`.claude.json`にコピーします。確認は一切ありません | `"flag"` |
| `ccam group leave <group> work` | MCPを共有しているグループからアカウントを外します。グループのサーバーがアカウント自身のものとして`.claude.json`にコピーされるので、Remote Controlでも使え、確認もありません。`--fresh`を付けると、アカウント自身のサーバーだけで始まります | `default`に所属 |

アカウントがMCPサーバーを共有していて、その`.claude.json`にグループの最新のリストが入っていない場合や、コピーしたサーバーがそこから消えている場合、ccamは`Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`と尋ねます。`y`ならコピーし、`N`かEnterならコピーせずに起動します。

### Remote Controlのオプション

`rc`のあとに書いたものはすべてClaude Codeが受け取ります。以下はClaude Code 2.1.304の`claude remote-control`のオプションです。お使いのバージョンでの一覧は`ccam work rc --help`で表示できます。

| オプション | 動作 |
| --- | --- |
| `--name <name>` | claude.ai/codeに表示されるセッション名 |
| `--remote-control-session-name-prefix <prefix>` | 自動生成されるセッション名の接頭辞（デフォルトはホスト名） |
| `-c`、`--continue` | このフォルダーでRemote Controlが最後に記録したセッションに再接続（約4時間以内） |
| `--session-id <id>` | 指定したセッションに再接続 |
| `--permission-mode <mode>` | 新しいセッションの権限モード。`acceptEdits`、`auto`、`bypassPermissions`、`default`、`dontAsk`、`plan`のいずれか |
| `--spawn <mode>` | `same-dir`（デフォルト）、`worktree`（セッションごとにgit worktreeを作る）、`session`（セッションは1つだけで、それが終わると終了する） |
| `--capacity <N>` | `same-dir`と`worktree`モードで同時に開けるセッションの上限（デフォルトは32） |
| `--[no-]create-session-in-dir` | 起動時に現在のフォルダーで最初のセッションを作るかどうか（デフォルトはオン） |
| `--[no-]chrome` | 新しいセッションでClaude in Chromeを使うかどうか（デフォルトはオフ） |
| `-d`、`--debug`、`--debug-file <path>`、`-v`、`--verbose` | デバッグ出力と詳細出力 |

ccamは、Claude Codeと同じように、オプションをその値ごと読み飛ばしてClaude Codeのコマンドを見つけます。そのため、`ccam work rc --name laptop`でも`ccam work --model opus rc`でもRemote Controlが起動します。ccamが知らないオプションは値を取らないものとして扱われるので、念のため`rc`はアカウント名のすぐあとに書いてください。

## ccamが行うこと

起動はいつもの流れ（[アカウントの切り替え](/features/launch)）をたどり、MCPの手順だけが変わります。

<!-- motion:launch-rc -->

1. ccamはほかの起動と同じように、アカウントを見つけ、共有リンクを確認し、`claude`の場所を特定します。
2. コマンドが`rc`か`remote-control`であることを確認し、`--mcp-config`を付けずにおきます。
3. アカウントがMCPサーバーを共有している場合は、グループの`mcp.json`を`~/.local/state/ccam/mcp/work/`の`sync-stamp`と比べ、グループのサーバーがすべてまだ`.claude.json`にあるかを確認します。`.claude.json`に最新のサーバーがすでに入っているか、グループにサーバーがなければ、手順6に進みます。
4. そうでなければ、セッションで使えなくなるサーバーの名前を示します。

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. `y`と答えると、`.claude.json`のバックアップを保存し、Claude Code自身のロックを取ってから、グループのサーバーを`mcpServers`に追加します。アカウントのほかのサーバーはそのまま残ります。グループのサーバーと同じ名前のサーバーをアカウントが独自に持っていれば、ccamはアカウントのサーバーを残し、その旨を表示します。`N`と答えた場合、ターミナルがない場合、アカウントが実行中の場合は、何も変更せずにその旨を表示します。

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. セッションを記録し、`CLAUDE_CONFIG_DIR`をアカウントのフォルダーに設定してから、`exec`で自分自身を`claude rc`に置き換えます。

その後、Remote Controlはサーバーとして動き続けます。Remote Controlが起動するセッションはどれもこのプロセスの子なので、`work`のアカウントで動きます。つまり`work`のログイン、設定、会話履歴を使い、使用量も`work`の上限に数えられます。ccamは、自分が起動したRemote Controlサーバーが動いている間、このアカウントを実行中として扱います。素の`claude remote-control`で起動したサーバーは、セッションがある間しか実行中として数えません。まだセッションのないサーバーは、ccamからは見えないからです。

違いはドライランで確かめられます。通常の起動ではグループのサーバーを引数で渡しますが、Remote Controlでは渡しません。

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## このように動く理由

**Remote Controlは`--mcp-config`を受け付けません。** 通常の起動では、ccamはグループのサーバーを`--mcp-config=<path>`としてClaude Codeに渡し、Claude Codeのファイルには一切書き込みません。ところが`claude remote-control`は、コマンド名の前にこのオプションがあると拒否し、コマンド名のあとでも受け付けません。そのため、ccam 0.6.0より前は、MCPサーバーを共有するアカウントではどれも`ccam work rc`が失敗していました。今のccamはこのオプションを付けません。

**セッションは`.claude.json`からしかサーバーを読み込みません。** Remote Controlが起動するセッションは、コマンドラインのオプションを引き継ぎません。セッションがユーザーMCPサーバーを見つけられるのは、アカウントの`.claude.json`だけです。このファイルにはアカウントのログイン情報やフォルダーごとの状態も入っているので、`settings.json`のように共有のコピーへリンクすることはできません。セッションに共有のリストを渡すには、サーバーをこのファイルにコピーするしかありません。

**ccamは書き込む前に確認します。** デフォルトのフラグ戦略では、ccamは起動時に`.claude.json`に手を触れません。Remote Controlはそこに書き込む必要がある唯一の起動なので、まず確認し、バックアップを残し、`mcpServers`以外には何も触れません（起動以外では、MCPの共有から抜けるときや加わるとき、そして`ccam mcp import`も、それぞれの計画に示すとおりここに書き込みます）。

**アカウントの実行中は書き込みません。** Claude Codeはセッション中に`.claude.json`を書き直すので、外から加えた変更は失われるか上書きされてしまいます。そのため、アカウントのセッションが動いている間は、ccamはコピーを見送ります。別のRemote Controlサーバーや、ccamを通さずに起動したClaude Codeもこれに含まれます。

**確認は変更ごとに一度だけです。** コピーのあと、`sync-stamp`にはグループの`mcp.json`の更新日時が記録されます。ccamが再び尋ねるのは、`ccam mcp add`のあとなどでこのファイルが変わったときか、コピーしたサーバーが`.claude.json`から消えたときだけです。`N`と答えた場合はまだコピーがないので、Remote Controlを起動するたびに尋ねます。

**`ccam mcp`がコピーを最新に保ちます。** 名前が重なると`.claude.json`のエントリーが`--mcp-config`より優先されるので、古いコピーが残っていると、通常の起動でも新しい定義が隠れてしまいます。そこで`ccam mcp add`、`add-json`、`remove`、`import`と`ccam migrate`は、実行中でないすべてのアカウントのコピーを更新し、コピーが変わったときはその旨を表示します。

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**ターミナルがなければ答えは「いいえ」です。** Remote Controlは、スクリプトやサービス、`nohup`など、誰も答えられない環境から起動されることがよくあります。その場合、ccamは答えを待たずにサーバーなしで起動します。

## 問題と解決方法

### Remote Controlのセッションに共有MCPサーバーがない

確認に`N`と答えたか、ターミナルがなかったか、アカウントが実行中だったためです。Remote Controlを止め、アカウントのほかのセッションを閉じてから、ターミナルで`ccam work rc`をもう一度実行し、`y`と答えてください。確認自体をなくすには、`~/.config/ccam/config.toml`で`mcp_strategy = "sync"`を設定します。動いているセッションのサーバーは途中で変わらないので、コピーのあとは新しいセッションを始めてください。

### 「Account work is running, so its .claude.json is left alone」と表示される

`work`のセッションがまだ開いています。通常の`ccam work`、ショートカット、別のRemote Controlサーバーのどれかです。そのセッションを終了してから、`ccam work rc`をもう一度実行してください。ほかのアカウントのセッションは関係ありません。

### ccamが毎回尋ねてくる

まだサーバーをコピーしていないためです。一度`y`と答えるか、`mcp_strategy = "sync"`を設定してください。Remote Controlでこれらのサーバーを使うつもりがなければ、サーバーを残さずにこのアカウントとのMCPの共有をやめます。`ccam group leave default work --fresh`を実行するか、そのアカウントが入っていない専用のグループでMCPを共有してください。オプションなしの`ccam group leave`では、グループのサーバーがアカウントの`.claude.json`にコピーされるので、Remote Controlでも使えます。

### `ccam work rc`が`--mcp-config`に関するエラーですぐに失敗する

お使いのccamが0.6.0より古く、Remote Controlに`--mcp-config`を渡しています。`ccam update`を実行してください。最新のccamで同じエラーが出る場合は、値を取る不明なオプションが`rc`より前にあり、ccamがその値をコマンドと取り違えています。`rc`をアカウント名のすぐあとに置いてください。

### `ccam mcp`での変更がRemote Controlに反映されない

`ccam mcp add`と`remove`が更新するのは実行中でないアカウントのコピーだけで、そのことを表示します（`Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.`）。Remote Controlを止めて起動し直してください。ccamが`mcp.json`の変更に気づき、もう一度尋ねます。

### グループのサーバーではなく自分のサーバーが使われる

グループのサーバーと同じ名前のサーバーをアカウントが独自に持っている場合、コピーはそのサーバーをそのまま残し、その旨を表示します（`account work has its own MCP servers fs, so group default's servers with those names are not copied there`）。グループのものを使うには、アカウントのものを削除します（`claude mcp remove -s user <name>`）。自分の定義をすべてのアカウントで使うには、`ccam mcp import work <server> --force`でグループに移してください。`.claude.json`のバックアップは`~/.local/state/ccam/mcp/work/backups/`にあり、新しいものから5つが残ります。

### コピーしたサーバーを削除したい

`ccam mcp remove <server>`は、グループとすべてのコピーからサーバーを削除します。コピーする前の状態に戻すには、アカウントのセッションが動いていないときに、`~/.local/state/ccam/mcp/work/backups/`から最新のバックアップを復元してください。

### Remote Controlがフォルダーを信頼するか尋ねてくる、またはターミナルなしで終了する

フォルダーの信頼はアカウントごとに`.claude.json`に保存されるので、`personal`で信頼したフォルダーも`work`にとっては初めてのフォルダーです。そのフォルダーで一度`ccam work`を実行して信頼を承認してから、そこでRemote Controlを起動してください。

### 「You must be logged in with a Claude account that has a subscription」と表示される

Remote ControlにはClaudeのサブスクリプションでのログインが必要です。`ccam list`でアカウントのメールアドレスを確認し、必要なら`ccam login work`でログインし直してください。

### スマートフォンにセッションが表示されない

Claudeアプリかclaude.ai/codeが、別のClaudeアカウントでログインしています。`ccam list`で`work`に表示されるメールアドレスと比べてください。

### このフォルダーで別のClaude Codeセッションが会話履歴を共有しているとccamが警告する

同じ履歴グループの別のアカウントが、同じフォルダーで動いています。両方のアカウントから同じ会話を続けると、履歴が混ざることがあります。それぞれが別の会話で作業する場合だけ`y`と答えるか、別のフォルダーでRemote Controlを起動してください。

## 関連項目

- [アカウントの切り替え](/features/launch)
- [共有MCPサーバー](/features/mcp)
- [アカウント間の共有](/features/share)
- [アカウントの追加](/features/accounts)
