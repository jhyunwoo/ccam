---
title: "点検と修復"
description: "ccam doctorで共有リンク、ファイルの権限、ログイン、Claude Codeのバージョンを点検し、安全に直せるものはccam doctor --fixで修復します。"
updated: 2026-11-29
order: 17
translation: machine
sourceHash: "15b1b632c81d"
---

`ccam doctor`は、ccamの環境を点検します。対象は、Claude Codeのバイナリ、各アカウントのフォルダー・ログイン・共有リンク、共有MCPサーバー、使用量エンドポイント、ショートカットコマンドです。`ccam doctor --fix`はデータを失わずに直せるものを修復し、置き換えるファイルは先にバックアップフォルダーへ移します。`ccam <name>`が共有リンクの問題で止まったとき、ファイルを手作業で復元したあと、Claude Codeを更新したあとに実行してください。

## 使い方

### すべてを点検する

```sh
ccam doctor
```

`ccam doctor`はすべての点検を実行し、何も変更しません。引数は取りません。1行目にすべてのアカウントの印がまとめて並ぶので、細かい内容を読む前にどこに問題があるかがわかります。その下にはアカウントごとのボックスが並び、どのアカウントにも属さない結果（Claude Code、環境変数、プラグイン、MCPサーバー、ショートカット、フォルダーのルール、グループと設定、`auto_switch`）は`General`ボックスに入ります。ボックスのタイトルには、そのアカウントでいちばん重い印と問題の数が表示されます。ボックス内の行は点検した領域ごとに分かれていて、常に`Folder`、`Login`、`Share links`の順に並び、そのあとにほかの領域が続きます。各行には`✔`（正常）、`ℹ`（情報）、`⚠`（警告）、`✘`（エラー）の印が付きます。問題のないフォルダーは`✔ Folder  OK`と表示されます。

```console
$ ccam doctor
 ⚠ General   ✘ personal   ⚠ work

 ╭─ ⚠ General · 1 problem ───────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp              │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

`ccam doctor --fix` repairs what it can.
```

ターミナルに表示するときは、ボックスをターミナルの幅に合わせ、長いメッセージを折り返し、ターミナル自体の配色を使います（`NO_COLOR`で色を消せます）。ボックスの幅が29列より狭くなることはないので、幅の狭いターミナルでも単語が途中で切れません。パイプやファイルに出力すると色は付かず、メッセージの折り返しや切り詰めもないので、`ccam doctor | grep settings.json`で行全体を見つけられます。このときは、どのボックスも最も長い行に合わせた幅になります。ダッシュボードのHealthタブにも同じボックスが表示されます。

修復されていない`✘`の結果が残っている場合、終了コードは`1`になり、それ以外は`0`です。警告や情報だけで失敗扱いになることはありません。`--fix`なしで失敗した場合、ccamは空行と`` `ccam doctor --fix` repairs what it can. ``を出力して終わります。設定を読み込めない場合も、`ccam:`で始まるエラーとともに`1`で終了します。

### 安全に直せるものを修復する

```sh
ccam doctor --fix
```

`--fix`は同じ点検を実行したうえで、データを失わずに直せるものを修復します。置き換えるファイルは先にバックアップフォルダーへ移します。個々の修復内容は[しくみ](#how-it-works)で説明しています。修復した結果の末尾には`→ fixed`が付き、問題としては数えられなくなります。

```console
$ ccam doctor --fix
 ✔ General   ✔ personal   ⚠ work

 ╭─ ✔ General ───────────────────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp → fixed      │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✔ personal ──────────────────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700) → fixed        │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600) →   │
 │                fixed                                                      │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link → fixed     │
 │ ℹ              settings.json differed from the group's copy, which it now │
 │                uses; this account's copy is in                            │
 │                /home/me/.local/share/ccam/profiles/personal/.ccam-        │
 │                backup/20261023-212553/settings.json                       │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯
```

### 修復の内容を事前に確認する

```sh
ccam --dry-run doctor --fix
```

`--dry-run`を付けると、`--fix`があってもすべての点検を実行するだけで、何も修復しません。`ccam doctor`の結果に加えて、`--fix`なら退避するファイルを表示します。

```text
ℹ settings.json differs from the group's copy: --fix would use the group's, and move this account's copy to /home/me/.local/share/ccam/profiles/personal/.ccam-backup/20261023-212543/settings.json
```

## しくみ

点検は決まった順序で実行され、結果はアカウントごとに1つのボックスにまとまります。ccamは`~/.config/ccam/config.toml`を読み込んでから点検を実行します。各結果には、属するアカウントと点検した領域が記録されていて、ccamはそれをもとに結果をボックスに振り分けます。ドライランでは、`--fix`を付けても何も修復しません。

<!-- motion:doctor-checks -->

図の中央のブロックは、アカウントごとに一度ずつ実行されます。各点検の内容と、`--fix`による対処は次のとおりです。

1. **Claude Codeのバージョン**。起動時と同じ方法で`claude`のバイナリを特定し、`claude --version`を実行します。バイナリが見つからない、`claude_bin`が実行可能ファイルではない、`--version`が失敗する、のいずれかに当てはまればエラーです。修復はしません。
2. **環境変数の認証情報**。`CLAUDE_CODE_OAUTH_TOKEN`、`ANTHROPIC_API_KEY`、`ANTHROPIC_AUTH_TOKEN`のどれかが設定されていると警告します。そのシェルから起動したすべてのアカウントがこの値を引き継ぎ、Claude Codeはアカウント自身のログインよりこちらを優先するためです。修復はしないので、自分で設定を解除してください。
3. **フォルダー**。アカウントのフォルダーがなければエラーで、そのアカウントの点検はそこで終わります。グループやその他のユーザーに権限ビットが立っていれば警告で、`--fix`は`chmod 0700`を実行します。インポートした`~/.claude`の中に、`~/.claude.json`とは別の独自の`.claude.json`がある場合は情報です。この場合、`ccam main`と素の`claude`は、ログイン情報とMCPサーバーを別々に持つことになります。Windowsには権限ビットがないため、この点検と後述の`0600`の点検は行いません。ユーザープロファイル内のフォルダーは、アクセス制御リストで保護されています。
4. **ログインファイル**。`.credentials.json`を`lstat`で確認します。アカウントごとに専用のトークンが必要なので、シンボリックリンクになっていればエラーで、修復はしません。モードが`0600`以外なら警告で、`--fix`は`chmod 0600`を実行します。

   続いてログインを読み取ります（macOSではまずキーチェーンから）。ログインがない場合や、ログインファイルにログインが入っていない場合は警告で、`ccam login <name>`を案内します。リフレッシュトークンの期限が切れた場合や、サーバーに拒否されてClaude Codeがログインを消去した場合は、`` login expired → `ccam login <name>` ``というエラーです。アクセストークンの期限切れは、次の起動時にClaude Codeが更新するので、情報にとどまります。Windowsの資格情報マネージャーに保存されたログインは、ccamが読み取れないので情報です。ログインが有効なら、そのフォルダーが現在ログインしているメールアドレスとプランが表示されます（`login valid (dev@company.com, Claude Team · Acme)`）。どれも修復はしませんが、`ccam login --expired`を使えば、ログインが必要なすべてのアカウントにまとめてログインできます。
5. **共有リンク**。項目として共有できるすべてのパスを、アカウントのグループと照らし合わせます。使うのは`lstat`と`readlink`だけです。報告するのは次の5種類です。リンクがない、リンクが別の場所を指している、リンクがあるべき場所に実ファイルがある、ローカルに戻した項目のリンクが残っている、リンク自体は正しいがリンク先のグループのフォルダーがない（`the group folder it links to is missing (…), so Claude Code cannot save there (ccam doctor --fix makes it)`。起動時にはこれを確認しません）。リンクがない場合とグループのフォルダーがない場合は警告、それ以外はエラーです。

   グループの内容をアカウントにコピーし戻す処理が途中で止まった場合も報告します。`--fix`は用意済みの完全なコピーを所定の場所に置きます。ただし、そのあとの起動でパスが作り直されていた場合は、完全なコピーがあるフォルダーを示すので、自分で整理してください。新しいバージョンのccamで項目に加わったパス（履歴の`file-history/`、`tasks/`、`paste-cache/`、設定の`keybindings.json`）は、アカウントがまだ自分のコピーを持っている間は警告にとどまります（`is not shared with the group yet (ccam doctor --fix shares it; if the group has its own copy, that one is kept and this one backed up)`）。これが原因で起動が止まることはありません。
6. **不明なエントリー**。アカウントのフォルダーの最上位にある、ccamの知らない名前を一覧にします。Claude Codeのフォルダー構成が変わったことに気づく手がかりになります。情報のみです。
7. **プラグインのパス**。プラグインのレジストリ（`installed_plugins.json`、`known_marketplaces.json`）には絶対パスが保存されます。各グループの`plugins/`の中で、特定のアカウントのフォルダーを経由するパスは、そのアカウントを削除したり名前を変えたりすると壊れます。`--fix`は、それらのパスがグループのフォルダーを指すように、レジストリファイルをアトミックに書き換えます。
8. **MCPサーバー**。各グループの`mcp.json`を一度ずつ読み込みます。読めないファイルはエラー、定義が正しくないサーバーは警告です。素の`claude`の`~/.claude.json`にあって、どのアカウントも読み込まないサーバーは警告になり、それらをコピーする`ccam migrate --mcp`のコマンドを示します（複数のグループがMCPを共有している場合は`--group <a|b>`付き）。グループの中で1つのアカウントだけが持つサーバーは情報で、それを共有する`ccam mcp import`のコマンドを示します。ほかのアカウントがサインインしているMCPサーバーにサインインしていないアカウントには、`/mcp`でサインインするよう警告します（ccamがサインイン情報をコピーすることはありません）。修復はしません。
9. **使用量の応答形式**。キャッシュを使わずに、応答が返るまでアカウントを順に替えながら使用量エンドポイントに問い合わせます。タイムアウトは全体で4秒です。`usage_source = "claude"`の場合は、代わりにあるアカウントについてClaude Codeに問い合わせます。応答を解析できなくなっていれば、`ccam usage`がステータスラインのキャッシュを代わりに使うことを警告します。どのアカウントからも応答がなかった場合は、その旨を情報として示します（`could not check the usage response format: …`）。ネットワークを使う点検はこれだけです。
10. **ショートカット**。ショートカットを持つアカウントがある場合だけ点検します。`~/.local/bin`にリンクがなければ警告です。ccamが作ったショートカットが、置き換えられたり移動されたりした古いバージョンのccamをまだ実行している場合も警告です（`shortcuts in <bin> that run another ccam (one replaced or moved): …`）。`--fix`が作成・更新するのは、ccamが作って`~/.local/state/ccam/shortcuts.json`に記録したリンクだけで、ほかのファイルには一切触れません。警告の末尾に`→ fixed`が付くのは、それらのリンクがすべて作成できた場合だけです。作成できなかったものがあれば、その理由が付け加えられます。まだインストールされている別のccamを実行するショートカットは動作するので、`ccam doctor`は情報として示すだけです。`--fix`はそのショートカットを、このccamのバイナリに向け直します。binフォルダーが`PATH`に入っていなければ警告で、修復はしません。
11. **フォルダー**。[`ccam folder`](/features/folder)のエントリーがある場合だけ点検します。存在しないアカウントを指すエントリーはエラー、フォルダーがなくなったエントリーは警告です。エントリーを消すとそのフォルダーで起動するアカウントが変わってしまうので、どちらも修復しません。
12. **グループと設定**。アカウントではないグループのメンバー、あとからccamのコマンド名と重なった名前のアカウント（`ccam run <name>`で起動するか、名前を変えてください）、不明な`theme`や`usage_source`、ccamが読まない`config.toml`の行は警告です。最後のものはたいてい、`[[group]]`、`[[profile]]`、`[[folder]]`のテーブルの下に書いたために、そのテーブルの一部として読まれてしまった設定です（`config.toml line 43: relay is read as part of the [profile.login] table above it; settings for all accounts go above the first [[group]], [[profile]] or [[folder]]`）。これが直るまで、設定を変更するコマンドは実行を拒否します。修復はしません。
13. **ログイン**。各フォルダーがどのアカウントでログインしているかを、そのフォルダーの`.claude.json`から読み取ります。`ccam login`が記録したアカウントとは別のアカウントでログインしているフォルダー（セッション内で`/login`を実行したあとなど）は警告です。インポートしたアカウントや古いバージョンのccamで作ったアカウントのように、ログインの記録がないアカウントは、記録されたメールアドレスで比べます。別のフォルダーと同じClaudeアカウントでログインしているフォルダーも警告です。両者は使用量の上限を共有することになるからです。別のフォルダーと同じログイントークンを持つフォルダー、つまりコピーしたフォルダー（素の`claude`の`~/.claude`も含む）はエラーです。先にトークンを更新したほうがもう一方をログアウトさせてしまうためで、`ccam login <name>`を実行して、そのフォルダー専用のログインを持たせてください。修復はしません。
14. **`auto_switch`**。`auto_switch = true`のときだけ点検します。`General`ボックスの情報で`auto_switch`の働きを説明し、[詳しい説明](/features/auto-switch)へのリンクを示します。アカウントの中にシートのあるプラン（Claude Team、Claude Enterprise）があれば、プランごとに1行で該当するアカウントを挙げ、`auto_switch`が1つの組織のシート間でセッションを移すことを伝えます。そのうえでAnthropicのシートに関する規則をヘルプセンターのリンクとともに引用し、使うかどうかの判断はユーザーに任せます。Claude Codeが2.1.214より古い場合は、フックに自身のプロセス（`CLAUDE_PID`）が伝わらず、どのセッションも移せないため、ここで警告します。

    ccamプラグインが入っていない、またはプラグインが無効になっているアカウントには、そのアカウントのボックスに警告が出て、Claude Codeで問題を直すコマンドが示されます（`auto_switch is on, but work does not have the ccam plugin, so its sessions are not moved. In Claude Code as work: /plugin install ccam --marketplace jhyunwoo/ccam`、または`/plugin enable ccam@ccam`）。APIキーのアカウントは対象外です。Windowsでは`auto_switch is ignored on Windows; with relay = true, /ccam:switch followed by /exit still moves a conversation to another account.`という1行だけが表示されます。修復はしません。

アカウントの点検より前に、途中で止まった**グループの変更**が`General`ボックスのエラーとして示されます（``the last group change stopped halfway (ccam doctor --fix finishes it; noted in ~/.local/state/ccam/group-change.json)``）。`--fix`は計画どおりの順序で、競合への回答に従ってその変更を完了させます。それまでは、ほかのグループの変更、名前の変更、削除は始まりません。完了するまで、ccamは関係するアカウントについて足りないリンクを作るだけです。完了できない場合は、そのファイルを削除すれば残りの変更を破棄できる、とエラーで知らせます。

`ccam --dry-run doctor --fix`は、その順序（`--fix finishes it in its order (b, a, c), with the answers given to its conflicts`）と、アカウントごとの処理で退避されるものを示します。別のccamプロセスが実行中のグループの変更は情報として示され、その間は`--fix`も共有リンクを修復しません（`its share links are not repaired while another ccam changes the groups; …`）。`--fix`は修復の間`~/.local/state/ccam/group-change.lock`を保持し、変更を完了させたあとで`config.toml`を読み込み直します。

### 共有リンクの修復

起動時には、足りないリンクはその場で作られます。一方、データを失うおそれのある問題では起動を止め、この修復を案内します。

```console
$ ccam work
ccam: stopped because of share link problems:
  /home/me/.local/share/ccam/profiles/work/CLAUDE.md: set to shared but is a real file, not a link
Repair them with `ccam doctor --fix`, then run again
```

共有リンクに問題があると、`--fix`はアカウントの現在の設定を変更前と変更後の両方の状態として共有の計画を立て直し、その計画を実行します。ccamはディスク上の状態からすべての手順を導くので、`ccam group`で変更したときと同じ計画になり、修復もグループに参加するときと同じ規則に従います。

<!-- motion:doctor-repair -->

この例では、`settings.json`が実ファイルになっています。グループにはすでに内容の異なる`settings.json`があるので、競合はデフォルトの選択である`keep group`になり、グループのコピーが残ります。アカウントのファイルはアカウントのフォルダー内の`.ccam-backup/<time>/settings.json`に移り、ccamはそのパスをグループにリンクします。`--fix`はその旨を表示します（`settings.json differed from the group's copy, which it now uses; this account's copy is in …`）。ほかのケースは次のとおりです。

- グループにまだコピーがなければ、アカウントのファイルがグループに移り、グループの最初の内容になります。
- フォルダーの場合は、グループにないファイルがグループに移ります。グループのコピーと同じファイルは削除し、内容の異なるファイルはバックアップに移して、そのファイル名を注記で示します（`projects: 1 file differs from the group's copy (-w/memory/MEMORY.md); the group's is kept, the account's stays in …`）。
- グループのフォルダーがなければ、先に作成します。
- `history.jsonl`のデフォルトは`merge by line`です。グループの行のあとに、自分の新しい行が続きます。グループの以前のコピーは`.ccam-backup/<time>/group/`に保存されます。
- 別のグループへのリンクは置き換えます。ccamの外のフォルダーへのリンクはバックアップに移し、グループが空ならそのリンク先の内容をグループの最初の内容にします。
- ローカルに戻した項目のリンクが残っていれば削除し、アカウントにはグループの内容のコピーを置きます。

リンクの削除と、グループのコピーと同じファイルの削除を除けば、どの手順もデータをグループかバックアップフォルダーに移すだけです。失われるものはありません。

## 安全性と特殊なケース

- オプションなしの`ccam doctor`は何も変更しません。スクリプトで念のため確かめたいときは、`--fix`に`--dry-run`を組み合わせてください。
- 実行中のアカウントでは、Claude Codeをどう起動したかにかかわらず、`doctor --fix`は足りないリンクと足りないグループのフォルダーを作るだけです。これなら何も失われません。ほかにも直すものが残っている場合は、`` is running; quit Claude Code there, then run `ccam doctor --fix` again to repair the rest ``と付け加えます。修復で移すファイルに、セッションが書き込み続けるためです。
- 共有の修復に失敗すると、ccamはそのアカウントについて`could not repair share links: <error>`と報告し、不明なエントリーの点検を省きます。ほかのアカウントの点検は続けます。
- `ccam group`による変更が途中で失敗した場合、新しいグループの設定はすでに保存されていて、変更内容は`~/.local/state/ccam/group-change.json`に記録されています。ccamは`ccam doctor --fix`で完了させるよう案内し、これがMCPの手順も含めて変更の残りを実行します。
- シンボリックリンクになった`.credentials.json`、期限切れのログイン、環境変数の認証情報は、報告するだけで変更はしません。
- プラグインのレジストリの書き換えはアトミックに行いますが、`.ccam-backup/`にはコピーしません。

## 関連項目

- [アカウント間の共有](/features/share)
- [既存の環境のコピー](/features/migrate)
- [コマンドリファレンス](/docs/commands)
