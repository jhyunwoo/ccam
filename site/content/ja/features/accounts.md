---
title: "アカウントの追加"
description: "ccam addでClaude Codeのアカウントを追加する方法、リモートマシンでのサインイン、ccam importでの既存フォルダーの登録、一覧表示、名前の変更、削除を説明します。"
updated: 2026-12-26
order: 1
translation: machine
sourceHash: "710d1d1f0a06"
---

ccamのアカウントは、それぞれが独立したClaude Codeの設定フォルダーで、ログインも別々です。`ccam add`はアカウントを作成してサインインまで済ませ、`ccam import`は`~/.claude`のような既存のフォルダーを登録します。このページでは、アカウントの一覧表示、名前の変更、削除も説明します。

## 使い方

コマンドが`<name|number>`を受け取るところでは、アカウント名かスロット番号（`ccam list`の`#`列）を指定できます。`ccam list`と`ccam completion`は何も変更しないので、`--dry-run`を付けても動きます。アカウントを変更するコマンド（`add`、`login`、`logout`、`use`、`rename`、`remove`、`import`）は、`` --dry-run is not supported by `ccam add`; nothing was changed ``と表示してドライランを受け付けません（メッセージには実行したコマンドの名前が入ります）。

### アカウントを追加する

```sh
ccam add
```

ターミナルでオプションを付けずに`ccam add`を実行すると、ウィザードが開きます。ウィザードは次の順に進みます。

1. アカウント名（コマンドで指定していない場合）
2. サインインの方法（今すぐClaudeにログイン、APIキー、あとでClaudeにログイン）
3. 参加するグループ。`default`にチェックが入った状態で表示されます（グループがまだ1つもなければ、`default`グループが共有する項目を表示します）
4. `Create a shortcut command for work? [y/N]`
5. 確認用のまとめ

`Esc`で1つ前の手順に戻れます。まとめを確定するとccamがアカウントを作成し、「今すぐClaudeにログイン」を選んだ場合は`claude auth login`を起動して、ブラウザーでサインインページを開きます。

```sh
ccam add work --shortcut ccwork
ccam add side --no-login --group default --group team
```

`--group`、`--no-group`、`--shortcut`、`--no-login`のどれかを付けた場合や、ターミナルなしで（たとえばパイプから）実行した場合は、ウィザードを開かず、名前の指定が必須になります。各オプションの扱いは次のとおりです。

- `--shortcut <command>`：何かを作成する前に、コマンド名が[ショートカットの規則](/features/shortcuts)に合っているかを確認し、最後の手順で`~/.local/bin`にコマンドを作成します。このオプションがなければ、ショートカットは作成しません。
- `--group <group>`：`default`の代わりにこのグループに参加します。繰り返し指定すると、複数のグループに参加できます。`default`がなければccamが作成しますが、それ以外のまだ存在しないグループは受け付けず、`ccam group add`を案内します。
- `--no-group`：どのグループにも参加せず、何も共有しません。
- `--no-login`：サインインせずにアカウントを作成します。あとで`ccam login <name>`でサインインしてください。
- `--api --key-from <source>`：Claudeのログインの代わりにAPIキーを使うアカウントにします（[APIキーのアカウント](/features/api)）。

アカウント名は`a-z`、`0-9`、`-`、`_`からなる1〜32文字で、先頭は英字か数字にします。`ccam 2`はスロット2を指すので、数字だけの名前は使えません。また、`ccam <name>`の意味があいまいにならないよう、ccamのコマンド名（`add`、`list`、`ls`、`run`、`use`、`next`、`usage`、`u`、`share`、`mcp`、`login`、`logout`、`rename`、`remove`、`rm`、`import`、`migrate`、`doctor`、`shims`、`shortcut`、`completion`、`help`、`version`、`statusline`、`update`、`uninstall`、`folder`、`pick`、`ext`、`group`、`groups`、`hook`、`agent`、`agents`、`attach`、`ccusage`）も使えません。

最初に追加したアカウントが、デフォルトのアカウントになります。`--group`を付けなければ、新しいアカウントは`default`グループに参加します。このグループは最初のアカウントが作成し、MCPサーバー、設定、`CLAUDE.md`、拡張機能を共有します（[アカウント間の共有](/features/share)を参照）。Windowsでは、ファイルをリンクできるのは開発者モードのときだけです。開発者モードでなければ、最初のアカウントは`mcp`と`extensions`だけを共有する`default`を作成し、そのことを知らせます（`Note: files can be linked on Windows only in Developer Mode (Settings > System > For developers), so group default shares only mcp, extensions. …`）。また、設定、メモリー、履歴を共有するグループを`--group`で指定しても受け付けません。

### リモートマシンでサインインする

SSH経由では、`claude auth login`のブラウザー側の手順がうまくいかないことがあります。Claude Codeはリモートマシン上のコールバックサーバー（`http://localhost:<port>/callback`）でサインインの完了を待ちますが、サインインを終えるブラウザーは手元のコンピューターで動いています。手元ではそのアドレスはどこにもつながらないため、ブラウザーには`ERR_CONNECTION_REFUSED`などのエラーが表示されます。それでもアドレスにはワンタイムコードが含まれているので、ccamがそのコードをClaude Codeに届けられます。

<!-- motion:accounts-relay -->

ccamはターミナルをClaude Codeに渡しません。Claude Codeの標準入力をパイプにつなぎ、入力された行を1行ずつそこへコピーします。そのため、Claude Codeの`Paste code here`プロンプトにコードを貼り付けた場合も、コードはそのまま届きます。入力された行がコールバックアドレスなら、ccamが受け付けるのは、ホストが`localhost`、`127.0.0.1`、`[::1]`のいずれかで、ポートの指定があり、パスが`/callback`で、`code`と`state`の両方がそろっているときだけです。`http://`は省略できます。受け付けたアドレスには、ブラウザーが本来するのと同じように、ccamがサーバー上からリクエストを送ります。タイムアウトは10秒で、リダイレクトはたどりません。このリクエストは、待機中の`claude auth login`のコールバックサーバーに届きます（図の破線）。Claude Codeはコードを受け取ってログインを保存します。保存先は、Linuxではアカウントのフォルダー内の`.credentials.json`です。何を貼り付けても、ccamがほかのホストに接続することはありません。

ログインを始める前に、ccamは次のメッセージを表示します。

```text
On a remote machine? If your browser ends up on an http://localhost:…/callback page that does not load, paste that address here.
```

うまくいくと、`→ Passed the sign-in to Claude Code on this machine.`と表示します。

ログインがターミナルで入力を待っている間、ccamはターミナルのエコーと行モードをオフにし、入力された文字の代わりに1文字ごとに`*`を表示します。貼り付けたコードやコールバックアドレスが画面に出ることはありません。行の編集はccam自身が受け持ち、`Enter`で行を送り、`Backspace`で1文字消し、空の行で`Ctrl+D`を押すと入力を終えます。ターミナルの設定は、ログインが終わると元に戻ります。`Ctrl+C`、`SIGTERM`、`SIGHUP`を受けたときも元に戻り、ccamはそのまま終了します。標準入力と標準エラー出力がターミナルでなければ、行は届いたとおりにコピーします。

### 既存のフォルダーを登録する

```sh
ccam import
ccam import ~/.claude-ops --name ops
```

`ccam import`は新しいフォルダーを作らずに、既存のフォルダーをその場所のまま`config.toml`の`dir`として登録します。フォルダーを移動もコピーもしません。リフレッシュトークンをコピーすると、コピー同士が互いをログアウトさせてしまうからです。

フォルダーを指定しなければ、まだ登録していない`~/.claude`と`~/.claude-*`のフォルダーを探し、1つずつ確認します。`-y`または`--yes`を付けると、見つかったフォルダーを確認なしですべてインポートします。名前はフォルダー名から決まります（`~/.claude`は`main`、`~/.claude-work`は`work`、`~/.claude-2`は`acct2`）。名前を決められない場合や、その名前がすでに使われている場合は、実行すべき`--name`付きのコマンドと一緒にそのフォルダーを表示します。見つかったフォルダーのうち失敗したものは`Skipped <path>: <reason>`と報告し、残りはインポートします。

`ccam import ~/.claude-ops --name ops`は、そのフォルダーだけを`ops`として登録します。`--name`がなければ、上と同じくフォルダー名から名前を決めます。`--name`はフォルダーと一緒にしか使えないため、`ccam import --name ops`と実行すると、`--name needs a folder: ccam import <folder> --name ops`と表示して受け付けません。

ccamは先にすべての質問を済ませてから`config.toml`を読み込み直し、フォルダーを登録します。そのため、その間にほかのccamコマンドが保存した変更も失われません。`✓`の行は保存のあとに表示されます。

`CLAUDE_CONFIG_DIR`が設定されていなければ、Claude Codeは`.claude.json`を`~/.claude`の隣、つまりホームフォルダーに置きます。そこで、`~/.claude`をインポートしたときにフォルダー内に専用の`.claude.json`がなければ、ccamは`~/.claude.json`を指すリンク`~/.claude/.claude.json`を作ります。これで、素の`claude`と`ccam main`が同じアカウントを使います。

`~/.claude`の中に、`~/.claude.json`とは別の専用の`.claude.json`がある場合、ccamは両方をそのまま残し、そのことを知らせます。この状態では`ccam main`は内側のファイルを、素の`claude`は外側のファイルを使うので、ログイン情報とMCPサーバーが別々になります。1つにまとめるには、内側のファイルをリンクに置き換えてください（[doctor](/features/doctor)もこの状態を報告します）。

フォルダーが登録済みのアカウントと同じログインを使っている場合（コピーしたフォルダー）も、ccamはそのことを知らせます。先にログインを更新したほうがもう一方をログアウトさせてしまうので、使う前に`ccam login <name>`を実行してください。

インポートしたアカウントは、グループに追加する（`ccam group join <group> <name>`）まではどのグループにも属さず、ショートカットも作成されません。

### アカウントの一覧表示とデフォルトの設定

```sh
ccam list
ccam list --json
ccam use 2
```

`ccam list`（または`ccam ls`）は、スロット、名前、ショートカット、メールアドレス、グループ、最終使用日時を表示し、デフォルトのアカウントの前に`*`を付けます。メールアドレスは、そのフォルダーが今ログインしているもの（フォルダーの`.claude.json`から読み取ります）です。ccamが記録したものと違う場合は、記録されたほうが`(was …)`として後ろに付きます。

```console
$ ccam list
   #  Name      Shortcut  Email             Groups        Last used
*  1  work      ccwork    user@example.com  default team  -
   2  personal  -         me@side.dev       default       -
```

```console
$ ccam list
   #  Name      Shortcut  Email                                     Groups   Last used
*  1  work      ccwork    other@company.com (was work@example.com)  default  2m ago
```

アカウントが複数の組織にまたがっている場合、`ccam list`は`Organization`列を追加します（個人プランは`personal`と表示されます）。

`ccam list --json`は、スクリプト向けにアカウントをJSONで出力します。各アカウントは、`slot`、`shortcut`、`name`、`email`（表と同じく現在のログインのもの）、`default`、`dir`、`last_used`（一度も起動していないアカウントでは省略）、`groups`、`share`、`plan`、`org`からなるオブジェクトです。`share`は、各項目（`mcp`、`settings`、`memory`、`extensions`、`history`）を、その項目の提供元のグループ、または`"local"`に対応付けます。

`ccam use 2`は、スロット2のアカウントをデフォルトにします。デフォルトのアカウントとは、アカウント名を指定せず、[フォルダー](/features/folder)にもアカウントが設定されていないときに起動するアカウントです。このコマンドが変更するのは`config.toml`の`default`だけで、オプションはありません。

### サインインのやり直しとログアウト

```sh
ccam login work
ccam login --expired
```

`ccam login work`は、既存のアカウント`work`に、`ccam add`と同じ方法でサインインし直します（[しくみ](#how-it-works)の手順5と6）。Claude Codeはメールアドレスをログインページへのヒントとしてしか使わないため、以前とは別のClaudeアカウントにサインインしてしまうことがあります。ccamは新しいログインを`[profile.login]`と比べ、違っていればそう伝えます（`ccam: this login is other@company.com, but work was dev@company.com before.`）。新しいログインはそのまま残し、元に戻す方法を案内します（``To undo it, run `ccam login work` again and sign in as dev@company.com.``）。

別のClaudeアカウントにログインし直した場合は、そのccamアカウントの[上限の記録](/features/usage#the-limit-record)も破棄します。記録されていたのは、前のClaudeアカウントの上限だからです。同じClaudeアカウントにほかのccamアカウントもログインしている場合は、2つのアカウントが使用量の上限を共有することを警告します。

`ccam login --expired`は、一度もログインしていないアカウントと、ログインの期限が切れたアカウントに、順番にログインしていきます。期限切れとは、リフレッシュトークンの期限が切れたか、サーバーに拒否されたあとにClaude Codeがログインを消去した状態です。最初のブラウザーを開く前に、`config.toml`を保存できるかどうかを確認します。`ccam login`のオプションは`--expired`だけです。

```sh
ccam logout side
```

`ccam logout side`は、そのアカウントで`claude auth logout`を実行し、保存してあるメールアドレスを消去します。ログインの記録は残るので、次のログインはその記録と照合されます。Claude Codeはログインを取り消し、MCPサーバーのサインイン情報も含めて、そのアカウントについて保存しているものを削除します。そのため、次の場合はccamが警告して先に確認を求めます。

- ログインにMCPのサインイン情報がある
- アカウントが実行中である（そのセッションもサインアウトされます）
- ほかのアカウントのフォルダーに同じログインがある（コピーしたフォルダー）。ログアウトすると、そちらのログインも取り消されます

たとえば次のようになります。

```console
$ ccam logout side
Logging out also removes side's MCP server sign-ins (linear); sign in to them again with /mcp.
Log out side? [y/N]
```

`-y`または`--yes`を付けると、確認せずにログアウトします。別のClaudeアカウントでログインし直すだけなら`ccam login <name>`で十分で、MCPのサインイン情報も残ります。

### アカウント名の変更とアカウントの削除

```sh
ccam rename side personal
ccam remove personal
```

`ccam rename side personal`は、アカウント`side`の名前を`personal`に変えます。フォルダー、ccamがアカウント名で管理している状態、セッションのメモは新しい名前に移ります。デフォルトのアカウントだった場合はデフォルトのままで、ショートカットコマンドは名前が変わらず、そのまま使えます。オプションはありません。

`ccam remove personal`は、まず確認を求めます。続いて、ccamがフォルダーを作成したアカウントならログアウトし、フォルダーを`~/.local/share/ccam/trash/`のごみ箱に移して、アカウントのショートカットを削除します。`-y`または`--yes`を付けると、確認なしで削除します。`ccam import`で登録したアカウントは、フォルダーもログインも残ります（[安全性と特殊なケース](#safety-and-edge-cases)）。

どちらのコマンドも、そのアカウントでClaude Codeが動いている間は実行できません。何がどの順番で移動するか、フォルダーが古い名前のまま残るのはどんなときかは、[名前の変更と削除](#rename-and-remove)で説明しています。

### シェル補完

```sh
ccam completion zsh > "${fpath[1]}/_ccam"
```

`ccam completion zsh`は、アカウント名も補完するzsh用の補完スクリプトを出力します。上の例では、zshの`fpath`の最初のフォルダーに保存しています。`bash`、`fish`、`powershell`も同じように使えます。それ以外のシェルを指定すると、`only bash, zsh, fish and powershell are supported`と表示して失敗します。

## しくみ

アカウントを追加すると、フォルダーの作成、グループへの参加、設定の保存、サインイン、ショートカットの作成がこの順に行われます。`ccam add work --shortcut ccwork`を実行したときの手順は次のとおりです。

<!-- motion:accounts-add -->

1. 何かを作成する前に、名前とショートカットを確認します。
2. `~/.local/share/ccam/profiles/work/`をモード`0700`で作成し、空いている最も小さいスロット番号をアカウントに割り当てます。そのため、削除したアカウントの番号は再利用されます。最初のアカウントがデフォルトになります。
3. アカウントがグループに参加し（`--group`や`--no-group`で指定しない限り`default`。最初のアカウントが`default`を作成します）、ccamは作成したばかりの空のフォルダーを参加したグループにリンクします。たとえば`settings.json`を`groups/default/settings.json`にリンクします。これに失敗した場合は、新しいフォルダーを削除します。フォルダーが残っていると、やり直すたびに`folder already exists`で止まってしまうからです。
4. アカウントを`~/.config/ccam/config.toml`に保存します。一時ファイルに書き込み、`fsync`してから`rename`するので、途中でクラッシュしても書きかけの設定が残ることはありません。
5. `CLAUDE_CONFIG_DIR`をアカウントのフォルダーに設定して`claude auth login`を起動します。`--email`にはアカウントの前回のメールアドレスを渡すので、ログインページにあらかじめ入力されます。ログインに失敗してもアカウントは残り、ccamはエラーを表示して、あとで`ccam login work`を実行するよう案内します。
6. `profiles/work/.claude.json`から`oauthAccount`を読み取ります。中身は、メールアドレス、アカウントと組織のID、組織の名前、プラン（`claude_max`、`claude_team`など）です。このファイルは数メガバイトになることがあるので、ファイル全体を解析せず、その1つのキーだけを探します。読み取った情報は`config.toml`の`[profile.login]`に保存します。
7. `~/.local/bin/ccwork`をccamのバイナリにリンクし（ccamは起動時に`argv[0]`を`config.toml`で調べます）、そのリンクを`~/.local/state/ccam/shortcuts.json`に記録します。リンクを作れなかった場合もアカウントは追加され、ccamが理由を表示し（`Could not create shortcuts: …`）、まとめには`shortcut: ccwork (not created; see above)`と表示されます。

ログインには数分かかることがあり、その間に別のccamプロセスが設定を保存するかもしれません。そのため、待ち時間のあるコマンドは`config.toml`を読み込み直し、自分の変更（ここではメールアドレス）だけを反映して保存します。`ccam remove`も同じ理由で、確認のあとに読み込み直します。

### 名前の変更と削除

`ccam rename`と`ccam remove`は、アカウントのフォルダーに加えて、ccamがアカウント名で別の場所に保存しているものも対象にします。具体的には次のとおりです。

- `~/.local/state/ccam/last-used/<name>`
- `~/.local/state/ccam/mcp/<name>`
- 使用量のキャッシュ`~/.local/state/ccam/usage/<name>.json`と`<name>.statusline.json`
- 上限の記録`<name>.limit.json`
- `~/.local/state/ccam/handoff/<name>/`にあるセッションのメモ

`ccam remove work`は、次の順番で処理します。

<!-- motion:accounts-remove -->

1. `ccam remove`は、まずアカウントが実行中なら拒否し、そうでなければ確認を求めます。答えたあとにも、実行中かどうかをもう一度調べます（確認を待っている間に起動したセッションも見逃しません）。
2. 何かを変更する前に、`config.toml`を保存できるかを確かめます。
3. アカウントが拡張機能を共有している場合は、グループの`installed_plugins.json`と`known_marketplaces.json`を書き換えます。Claude Codeはプラグインを絶対パスで保存していて、そのパスがこのアカウントのフォルダーを経由していることがあるためです。
4. 次に、管理下のアカウント（`ccam import`で登録したものではなく、ccamがフォルダーを作成したアカウント）をログアウトします。そのフォルダーで`claude auth logout`を実行するので、有効なログインがごみ箱に残ることはありません（macOSでは、フォルダー名が付いたキーチェーン項目にも残りません。残っていると、あとで同じ名前で作ったアカウントがそれを引き継いでしまいます）。APIキーのアカウントと、ほかのアカウントのフォルダーに同じログインがある場合は、この手順を飛ばします。後者では、ログアウトするとそちらのログインまで取り消されてしまうからです。ログアウトに失敗した場合は報告し、削除は続けます。
5. フォルダーを`~/.local/share/ccam/trash/<name>-<time>/`に移し、アカウントを`config.toml`から外します。あとで同じ名前で作ったアカウントに引き継がれないよう、上に挙げたパスを削除し、ショートカットのリンクも削除します（`✓ side removed (folder moved to /home/you/.local/share/ccam/trash/side-20261023-212306; logged out first)`）。

それでも`config.toml`を保存できなかった場合は、フォルダーをごみ箱から戻します。削除したアカウントを復元するには、ごみ箱からフォルダーを戻して、もう一度ログインしてください。

`ccam rename`はフォルダーの名前を変え、フォルダー内の`plugins/`にあるプラグインのパスを、古いフォルダーから新しいフォルダーに書き換えます。上に挙げたパスも新しい名前に移し、デフォルトのアカウントだった場合はデフォルトのままにします。セッションのメモも更新するので、`ccam next --continue`は引き続きメモを見つけられます。ショートカットコマンドの名前は変わりません。プラグインのパスの書き換えに失敗した場合や、`config.toml`を保存できない場合は、フォルダーの名前を元に戻します。

macOSと、Claude Codeがログインを資格情報マネージャーに保存しているWindowsでは、フォルダー自体は古い名前のまま残します。ログインとMCPのサインイン情報はフォルダーのパスに結び付けて保存されているため、フォルダーを移動するとログアウトされてしまうからです。その場合、設定には新しい名前と並べてフォルダーを`folder`として記録し、ccamは`its folder stays …: the macOS Keychain keeps the login under the folder's path`と表示します。

## 安全性と特殊なケース

- アカウントが実行中の間、`ccam rename`と`ccam remove`は``work is running; quit its Claude Code sessions first (`ccam agents` lists them, `ccam work stop <id>` ends a background one)``と表示して拒否します。セッションがフォルダーに書き込み続けるためです。この確認は、Claude Codeの起動方法を問いません。ccam経由、素の`claude`、IDE、バックグラウンドセッションとそのデーモンのどれも対象です。
- ほかのccamプロセスがそのログインを更新または変更している間、`ccam rename`、`ccam remove`、`ccam logout`は実行を拒否します（``another ccam process is using the login of work right now (a refresh, rename, remove or logout); try again in a moment``）。
- ほかのccamプロセスでグループの変更が進んでいる間は、`ccam rename`と`ccam remove`は`another ccam process is changing the groups right now; try again when it is done`と表示して拒否します。グループの変更が途中で止まったあとは、``the last group change stopped halfway; finish it with `ccam doctor --fix` first``と表示して拒否します。
- インポートしたアカウントに`ccam remove`を実行しても、素の`claude`で使えるよう、フォルダーとそのログインは残します。アカウントがグループに入っていれば、まず`ccam group leave`と同じ方法でグループから抜けます。共有していた各項目はグループのもののコピーとしてフォルダーに置かれ、グループのMCPサーバーはフォルダーの`.claude.json`に入ります。そのあとで登録を解除します（`✓ main unregistered (folder ... left in place; it left its groups with a copy of what they share)`）。ccamが作った`.claude.json`のバックアップは`<folder>/.ccam-backup/mcp-<time>`に移します。移せなかった場合は`~/.local/state/ccam/mcp/<name>/backups`に残し、メッセージでそのことを伝えます。`~/.claude`がごみ箱に移されることはありません。
- 2つのアカウントが同じフォルダーを使うことはできません。`config.toml`で同じフォルダーを2回指定すると、読み込みに失敗します。
- `profiles/`にすでにフォルダーがある名前は、`ccam add`が受け付けず、`ccam import`を案内します。macOSでは、新しいフォルダーのパスに対応するログインやMCPのサインイン情報が、古いバージョンのccamが残したままキーチェーンにある場合も止まり、それらを削除する`security delete-generic-password`コマンドを示します。`config.toml`を保存できない場合は、作成した新しいフォルダーを削除します。
- `ccam import`は、登録済みのフォルダー、フォルダーではないパス、使用中の名前を受け付けません。また、フォルダーが`~/.claude`のコピー（同じログイン）であれば、`~/.claude`自体が登録されていなくても警告します。
- `ccam logout`はアカウントが実行中なら先に確認を求めますが、`ccam login`は確認しません。
- ログインが終わったあとなど、サインインの中継がClaude Codeに届かない場合は、`ccam: could not pass the sign-in to Claude Code:`と理由を表示します。HTTPエラーなら、たいていはコードの期限切れです。ログインをやり直してください。

## 関連項目

- [初期設定](/docs/quick-start)
- [アカウントの切り替え](/features/launch)
- [ショートカットコマンド](/features/shortcuts)
- [アカウント間の共有](/features/share)
- [APIキーのアカウント](/features/api)
