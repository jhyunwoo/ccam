---
title: "ccamのインストール"
metaTitle: "Linux、macOS、Windowsにccamをインストール"
description: "Linux、macOS、Windowsに、コマンド1つ、Homebrew、.deb、go installのいずれかでccamをインストールし、ccam updateで更新します。先にClaude Codeが必要です。"
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

ccamはClaude Codeを起動するツールなので、先に[Claude Code](https://docs.claude.com/en/docs/claude-code/overview)をインストールし、`claude --version`が実行できることを確認してください。

LinuxまたはmacOSでは、ターミナルで次のコマンドを実行します。

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

スクリプトはお使いのシステム用のリリースをダウンロードし、SHA-256チェックサムを確かめてから、`ccam`を`~/.local/bin`に置きます。あとで選ぶ`ccwork`などのショートカットコマンドも、ccamはこのフォルダーに作成します。このフォルダーが`PATH`に入っていなければ、`~/.bashrc`または`~/.zshrc`に追加する行をスクリプトが表示します。

Windowsでは、PowerShellで次のコマンドを実行します。

```powershell
irm https://ccam.dev/install.ps1 | iex
```

スクリプトは`ccam_windows_<arch>.zip`をダウンロードし、SHA-256チェックサムを確かめてから、`ccam.exe`を`%USERPROFILE%\.local\bin`に置きます。Claude Codeのインストーラーが`claude.exe`を置くのと同じフォルダーです。このフォルダーがまだユーザーの`PATH`になければスクリプトが追加し、`%USERPROFILE%\bin`などの既存の項目はそのまま残します。終わったら、新しいターミナルを開いてください。

## 対応システム

- x86-64・ARM64のLinux（Ubuntu、Debian、Fedora、Arch、Alpineなどのディストリビューション）。バイナリは静的リンクで、依存関係はありません。
- Appleシリコン搭載とIntel搭載のmacOS。
- x86-64・ARM64のWindows 10と11。PowerShell、Windows Terminal、Git Bashで使えます。
  - 共有フォルダーは、開発者モードでなくても使えます。
  - 共有ファイル（`settings.json`、`CLAUDE.md`、`history.jsonl`）には開発者モード（設定 > システム > 開発者向け）が必要です。Windowsでファイルへのリンクを作れるのは、このモードか管理者だけだからです。[Windowsでの共有](/features/share#on-windows)も参照してください。
  - 開発者モードでなければ、最初の`ccam add`はMCPサーバーと拡張機能だけを共有する`default`グループを作り、開発者モードを有効にしたあとで残りの項目を追加する方法を案内します。
- WSLの中でも、ccamはほかのLinuxシステムと同じように動きます。

## そのほかのインストール方法

**Homebrew。** macOSとLinuxで使えます。

```sh
brew install jhyunwoo/tap/ccam
```

`ccwork`などのショートカットは、この場合も`~/.local/bin`に作成されるので、このフォルダーが`PATH`に入っている必要があります。`brew upgrade`のあとも、ショートカットはそのまま使えます。

**DebianとUbuntuのパッケージ。** [リリースページ](https://github.com/jhyunwoo/ccam/releases)から`ccam_<version>_linux_amd64.deb`をダウンロードして、インストールします。

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

このパッケージは`/usr/bin/ccam`をインストールします。

**ソースから。** Go 1.26以降で次のコマンドを実行します。

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

リリースタグ（`@latest`または`@vX.Y.Z`）からインストールすると、ccamはそのリリースのバージョンを表示し、`ccam update`やダッシュボードの更新案内も使えます。`@main`をビルドした場合や、タグより後のコミットがあるローカルのチェックアウトからビルドした場合はバージョンが`dev`になり、`--version`を指定しない限り`ccam update`は更新を受け付けません。

**特定のバージョン。** `CCAM_VERSION`を指定します。

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## シェル補完

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

`ccam`のすべてのコマンドとオプションを補完でき、アカウント名も補完されます。

## Claude Codeプラグイン

ccamを十分に活用するには、ccamプラグインをインストールしてください。使用量の上限に達したときの通知と上限の記録、`/ccam:switch`、[アカウントの自動切り替え](/features/auto-switch)、Claudeによる[`ccam agent`](/features/agent)の利用には、どれもこのプラグインが必要です。さらに、Claude Code自身もccamを使えるようになります。どのアカウントに余裕があるかを確かめる、`ccam pick`で別々のアカウントに`claude -p`のワーカーを並列で起動する、スキルやMCPサーバーが見つからない理由を`ccam ext`で説明する、といった使い方です。Claude Codeの中で、次のようにインストールします。

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

追加されるものは次のとおりです。

- ログインやファイルの移動を伴うコマンドを提案するだけで、自分では実行しないスキル
- `/ccam:usage`、`/ccam:ext`、`/ccam:switch`の各コマンド
- スキル`/ccam:agent-driven-development`。計画のタスクとそのレビューを[`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts)で実行するので、計画の使用量はほかのアカウントにかかります（すでにプラグインを入れている場合は、[アップデート](/docs/skills#3-update-or-remove)してください）
- 2つのフック（[詳細](/features/next#inside-claude-code)）。1つは、セッションが使用量の上限で止まったときにターミナルに通知を表示します。LinuxとmacOSで[`auto_switch`](/features/auto-switch)を有効にしていれば、続いてccamがそのセッションを余裕のある別のアカウントに移します。もう1つは、`/ccam:switch [account]`で会話を別のアカウントに引き渡せるようにします。

フックは`ccam`を実行するので、ccamはClaude Codeから見える`PATH`上に置く必要があります。プラグインのインストールは1回で済みます。`default`グループのように、グループで拡張機能と`settings.json`を共有しているアカウントは、どれもこのプラグインを読み込むからです。どのアカウントが読み込んでいるかは`ccam ext`で確認できます。

[スキルとプラグイン](/docs/skills)では、各スキルとコマンドの働き、使う場面、Claudeへの頼み方を説明しています。

## Agentsペイン

`ccam-agents`プラグインは、会話の横に、このセッションのために誰が働いているかを、実行を始めた順に1本のツリーで表示するペインを追加します。1行目はメインセッションです。[`ccam agent`](/features/agent#watching-agents)の実行でアカウントがわかったあとは、そのアカウントと`working`か`idle`、そして実行を状態ごとに数えた件数を表示します。その下に、このセッションが起動した`ccam agent`の実行と、Claude Code自身のサブエージェント（Agentツール）が並びます。各行には、状態（実行中はスピナー、終了後は`✓`が完了、`✗`が失敗、`■`が停止）、ccam agentの場合はアカウント、実行時間、タスクを表示します。別の実行の続きとして動いた実行は、続き元の実行の下に付きます。使用量の上限で別のアカウントに引き継いだ場合や、`--resume`で再開した場合が該当します。上限で引き継がれた実行には`↪`が付き、その続きは`after limit`というタイトルと新しいアカウントで表示されます。再開は`↻`で示します。幅の広いペインでは、各行に共通の時間軸上のバーも表示します。終了した実行が行数より多くなると、古いものから`… <n> earlier finished`にまとめて折りたたみます。どちらの種類でも実行中のものがあるあいだは、ステータスラインに`ccam: <n> agent(s) running`と表示されます。Claude Codeの中で、次のようにインストールします。

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

mod（拡張機能）を実行できるバージョンのClaude Code（2.1.336で動作確認）と、`PATH`上の`ccam`が必要です。古いccamではペインに`This needs a newer ccam: run ccam update.`と表示され、`PATH`に`ccam`がなければ`ccam was not found on the PATH.`と表示されます。ペインは、このセッションで最初に実行が現れたとき（どちらの種類でも）に1回だけ自動的に開き、それもターミナルの幅が144桁以上のときに限ります。`/ccam-agents`を使うと、どの幅でも開けます。表示されるのはこのセッションの実行だけです。[`auto_switch`](/features/auto-switch)やリレーのように、セッションがほかのプロセスに移った場合、そのセッションのエージェントは表示されません。チームメイトやワークフローのエージェントも表示されません。Claude Codeのサブエージェントの行は、Claude Codeのプロセスが続くあいだ残るので、`/clear`しても消えず、Claude Codeを再起動すると消えます。

## インストールの確認

```sh
ccam version
ccam doctor
```

`ccam doctor`は、Claude Codeが見つかるかどうかと、すべてのアカウントのフォルダー、リンク、ログインに問題がないかを確認します。続いて[初期設定](/docs/quick-start)に進んでください。

## アップデート

```sh
ccam update --check
ccam update
```

`ccam update --check`は、新しいリリースがあるかどうかを知らせるだけです。`ccam update`はお使いのシステム用のリリースをダウンロードし、そのSHA-256チェックサムをリリースの`checksums.txt`と照合してから、`ccam`ファイルを一度に置き換えます。チェックサムが一致しなければ、何も変更しません。`ccwork`などのショートカットはccamへのリンクなので、すぐに新しいバージョンで動きます。

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

ダッシュボード（ターミナルで引数を付けずに`ccam`を実行したときの画面）も、開くたびに新しいリリースを確認し、あれば更新を勧めます。`U`を押して確定すると更新されます。これ以外のコマンドが更新を確認することはなく、ccamが確認なしに更新することもありません。古いものも含めて特定のリリースをインストールするには、`--version`を指定します。`ccam --dry-run update`は、何をダウンロードして何を置き換えるかを、何も変更せずに表示します。

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

インストールスクリプトをもう一度実行しても、`~/.local/bin`のccamが更新されます。リリースタグから`go install`でビルドした場合は、`ccam update`を使っても、同じ`go install`コマンドをもう一度実行してもかまいません。

**Windows。** `ccam update`はWindows用の`.zip`をダウンロードします。Windowsでは実行中のプログラムを置き換えられないため、古いバイナリは`ccam.exe.old`という名前に変わり、次のアップデートで削除されます。以前の`ccam.exe.old`からまだセッションが動いている間は、名前が`ccam.exe.old-<time>`になります。ハードリンクになっているショートカットは、その直後に作り直されます。`install.ps1`をもう一度実行した場合も同じように動き、古いバイナリでClaude Codeのセッションが動いていても更新できます。ハードリンクのショートカットを作り直したときは、`OK 2 shortcuts now run the new ccam`と表示します。

**Homebrew。** Homebrewでインストールしたccamの更新は、`ccam update`では行わず、Homebrewに任せます。次のコマンドで更新してください。

```sh
brew upgrade ccam
```

**DebianとUbuntuのパッケージ。** `ccam update`は、aptでインストールした`/usr/bin/ccam`を置き換えず、代わりに次の手順を表示します。[リリースページ](https://github.com/jhyunwoo/ccam/releases)から新しい`ccam_<version>_linux_amd64.deb`をダウンロードし、古いパッケージに上書きしてインストールします。

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## アンインストール

`ccam uninstall`は、ccamとccamが作ったものをすべて削除します。最初に削除するものを一覧で示し、確認を求めます。

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall`は一覧を表示するだけで、何も削除しません。ドライランなしの`ccam uninstall`は、次のように削除を進めます。

- すべてのアカウントを`ccam remove`と同じように削除します。ccamのフォルダーにあるアカウントは、先にログアウトしてからフォルダーごと削除するので、会話履歴と設定も消えます。
- [インポートした](/docs/commands)`~/.claude`フォルダーは、素の`claude`で使えるように、その場所に残します。グループに入っていれば、共有していたものすべてのコピーをフォルダーに戻します。フォルダーの`settings.json`にあるccamのステータスラインは、ccamがラップしていたステータスラインがあればそれに戻します。ccamプラグインが入っている場合は、Claude Codeで実行する`/plugin uninstall`コマンドを表示します。
- ショートカットコマンド、`~/.config/ccam`、`~/.local/share/ccam`（ccamのごみ箱を含む）、`~/.local/state/ccam`を削除し、最後に`ccam`コマンド自体を削除します。

実行中のアカウントがあると、ccamはアンインストールを拒否します。先にそのアカウントのClaude Codeのセッションを終了してください。aptでインストールした`/usr/bin/ccam`は残るので、あとで`sudo apt remove ccam`で削除してください。Homebrewでインストールしたものも残るので、`brew uninstall ccam`で削除してください。Windowsでは実行中のプログラムが自分自身を削除できないため、`ccam uninstall`は最後に`ccam.exe`を削除する`Remove-Item`コマンドを表示して終わります。
