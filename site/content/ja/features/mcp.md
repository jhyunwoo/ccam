---
title: "共有MCPサーバー"
description: "ccam mcp add、add-json、list、remove、importで、グループごとに1つのMCPサーバーの一覧を管理します。一覧は--mcp-configで渡すか、各アカウントに同期します。"
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

`ccam mcp`を使うと、MCPサーバーを一度追加するだけで、すべてのアカウントで使えます。あるセッションの中で追加したサーバーをほかのアカウントと共有するには、`ccam mcp import`を使います。Claude CodeはユーザーのMCPサーバーを`.claude.json`に保存しますが、このファイルにはアカウントのログインも入っているので、アカウント間では共有できません。そこでccamは、共有するサーバーをグループのファイル`mcp.json`に保存し、起動時にグループのすべてのアカウントに渡します。

## 使い方

`ccam mcp list`は何も変更せず、`--dry-run`も受け付けます。`add`、`add-json`、`remove`、`import`はこのオプションを受け付けず、何も変更しません。どのコマンドも、後ろに`-h`か`--help`を付けるとヘルプを表示します。

### サーバーを追加する

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

`ccam mcp add <name> -- <command>`は、ローカル（stdio）のサーバーを追加します。Claude Codeは、`--`のあとのコマンドを引数ごと実行します。`-e`または`--env KEY=VALUE`は、そのコマンドに環境変数を渡します。複数回指定できます。

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

`--url`は、Claude Codeがネットワーク経由で接続するリモートサーバーを追加します。`--transport`で接続方式を指定します。デフォルトの`http`か、`sse`です。`--header 'Name: value'`は、トークンなどのHTTPヘッダーをリクエストのたびに送ります。これも複数回指定できます。`add`には`--`のあとのコマンドか`--url`のどちらかが必要で、どちらもなければ`a command to run (after --) or --url is required`と表示して失敗します。`--header`は`--url`のサーバーにだけ、`--env`はコマンドのサーバーにだけ適用されます。

変更は各アカウントの次の起動から反映されます。実行中のセッションは、起動したときのサーバーを使い続けます。

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

グループにすでにある名前を追加すると、その定義が置き換わり、`added`ではなく`updated`と表示されます。サーバーがアカウントに届くのは、そのアカウントがそのグループに入っていて、グループがMCPを共有している場合（`ccam group set <group> --add mcp`）だけです。グループがMCPを共有していなければ、`add`がその旨を表示します。

### JSONからサーバーを追加する

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

`ccam mcp add-json`は、`claude mcp add-json`と同じJSONを受け取ります。定義は、`command`か`url`を含むオブジェクトである必要があります。

### グループを選ぶ

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g`または`--group`で、サーバーを別のグループに入れます。指定しない場合、`add`、`add-json`、`remove`は、いずれかのアカウントがMCPを共有しているグループが1つだけならそのグループを、そうでなければ`default`を使います。`import`は常にそのアカウントがMCPを共有しているグループを使い、`list`はすべてのグループを表示するので、`-g`の影響を受けません。

### サーバーの一覧と削除

```sh
ccam mcp list
ccam mcp remove ctx
```

`ccam mcp list`は、すべてのグループのサーバーを表示します。

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

グループの下には、ほかのアカウントに届かないサーバーがすべて示されます。

- アカウントが自分用に追加したサーバーは`only in account work: pg`
- 1つのフォルダー用に追加したサーバー（オプションなしの`claude mcp add`。後述）は`only in account side, for /home/me/code/app only: notes`
- アカウント独自のサーバーがグループのサーバーと同じ名前のときは`account work has its own …, used in its sessions in place of the group's`
- このフォルダーの`.mcp.json`と、その承認を待っているアカウント（`waiting for approval in`）
- `in no account, only in ~/.claude.json (plain claude's)`のサーバーと、それらをコピーする[`ccam migrate --mcp`](/features/migrate)のコマンド

`ccam mcp remove ctx`は、サーバーをグループから削除します。Remote Controlでの起動時に各アカウントの`.claude.json`に作られたコピーからも削除します。

### アカウント独自のサーバーを共有する

```sh
ccam mcp import work
ccam mcp import work gh --force
```

`ccam mcp import work`は、`work`にしかないサーバー（1つのフォルダーだけで使うサーバーも含みます）を、そのアカウントがMCPを共有しているグループに移し、バックアップを取ってから`.claude.json`から削除します。グループがすでに同じ名前を別の定義で使っているサーバーはスキップします。`--force`を付けると、古い`mcp.json`を保存したうえで、代わりにグループの定義を置き換えます。`--keep-local`を付けると、アカウントの`.claude.json`の項目を残します（[詳細](#leaving-and-joining)）。

## しくみ

関係するファイルは次のとおりです。

- `~/.local/share/ccam/groups/<group>/mcp.json`：共有サーバー。形式は、`--mcp-config`が読む`{"mcpServers": {…}}`です。書き込みには一時ファイルとrenameを使い、サーバーの項目にはAPIキーが含まれることが多いので、モードは`0600`にします。また、書き込むのはロック`<group>/.mcp.json.lock`を取ったときだけなので、2つの`ccam mcp add`コマンドを同時に実行しても、両方のサーバーが残ります。
- `~/.local/share/ccam/profiles/<name>/.claude.json`：アカウントのサーバーを保存する、Claude Code自身のファイル。ccamは`mcpServers`というキー1つだけを探してその値を読み、起動経路でファイル全体を解析することはありません。
- `~/.local/state/ccam/mcp/<name>/`：`seen`ファイル、`sync-stamp`（ccamが書いた各コピーのハッシュを含むので、誰も変更していないコピーと、ユーザーが編集したコピーを区別できます）、`sync-checked`（sync戦略が最後に見た内容）、`kept`（MCPの共有から抜けたときにアカウントに残したサーバー）、`.claude.json`のバックアップ。

戦略は2つあり、`~/.config/ccam/config.toml`の`mcp_strategy`で設定します。デフォルトはフラグ戦略です。

<!-- motion:mcp-flag -->

1. ccamはアカウントのMCPグループを見つけ、グループの`mcp.json`があるかどうかを、解析せずに1回の`stat`で確認します。
2. `--mcp-config=<path>`を`claude`の直後、自分で指定した引数より前に置きます。そのため、自分で指定した`--mcp-config`や`--strict-mcp-config`も、その上に重ねて適用されます。
3. 前回の起動以降にアカウントの`.claude.json`が変更されたかを確認し、変更があった場合だけそのサーバーを解析します。
4. 自身をClaude Codeに置き換えます（`exec`）。

引数は`claude`の直後、自分で指定した引数より前に入ります。

<!-- motion:launch-mcp -->

パスは2つの引数ではなく、`--mcp-config=<path>`という1つの引数で渡します。Claude Codeの`--mcp-config`は複数の値を取るので、`claude --mcp-config a.json "prompt"`ではプロンプトが2つ目の設定ファイルとして読まれ、`MCP config file not found`と表示して失敗してしまいます。1つの引数の形ならこれを避けられるので、後ろに続くプロンプトやサブコマンドも動きます。ccamは、オプションをその値ごと飛ばしながら、Claude Codeと同じ方法で引数からサブコマンドを読み取り、Claude Codeがこのフラグを拒否する場合はフラグを付けません。対象は、`remote-control`または`rc`（後述）、最初に指定したバックグラウンドセッションのコマンド（`attach`、`logs`、`stop`、`kill`、`respawn`、`rm`）、そして`ccam work mcp list`、`get`、`remove`です。この3つでは、代わりにグループのサーバーを標準エラー出力に示します。

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

それ以外のサブコマンドとすべてのセッションには、フラグが付きます。Claude Codeは、アカウント自身のサーバーに加えて`--mcp-config`のサーバーを読み込みます。名前が重なった場合は`.claude.json`の項目が優先されます。フラグ戦略で`.claude.json`に書き込むのは、Remote Controlのとき、アカウントがMCPの共有から抜けるときやもう一度加わるとき（[後述](#leaving-and-joining)）、そして`ccam mcp import`のときだけです。

`claude remote-control`（`rc`）は`--mcp-config`を受け付けず、そのセッションは`.claude.json`からしかサーバーを読みません。`ccam work rc`では、ccamはフラグを付けず、ターミナル上なら、`sync`戦略と同じようにバックアップを取ってグループのサーバーを`.claude.json`にコピーするかどうかを尋ねます。コピーができるまでは毎回尋ね、その後はグループの`mcp.json`が変わったときか、コピーしたサーバーがなくなったときにだけ尋ねます（[Remote Control](/guides/remote-control#what-ccam-does)）。このコピーは名前が重なると`--mcp-config`より優先されるので、`ccam mcp add`、`add-json`、`remove`、`import`は、グループのほかのアカウントにあるコピーも更新します。

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

`✓ Updated`の行は、コピーが変わったときだけ表示されます。古いバージョンのccamが作ったコピーも同じように最新の状態になり、`ccam migrate`のあとのコピーも同様です。

セッションの中で`claude mcp add`を使って追加したサーバーは、そのアカウントの`.claude.json`にしか入りません。オプションなしの`claude mcp add`はlocalスコープを使うので、サーバーはそのアカウントの、そのフォルダーでしか読み込まれません（`-s user`を付けると、そのアカウントのどのフォルダーでも使えます）。追加された時点ではClaude Codeがすでにccamのプロセスを置き換えているので、ccamはこの追加を検出できません。そこで、次の起動時に確認します。`seen`ファイルには、`.claude.json`の更新日時と、通知済みのサーバー名が保存されています。日時が変わっていれば、ccamは名前をグループと比べ、新しいサーバーごとにヒントを一度だけ、入力を待たずに表示します。これはどちらの戦略でも同じです。

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

アカウント独自のサーバーがグループのサーバーと同じ名前の場合も、ヒントで示します。そのアカウントのセッションでは、アカウントのものが優先されるからです。

`mcp_strategy = "sync"`にすると、サーバーは`claude mcp list`や`/mcp`に通常のユーザーサーバーとして表示されます。ccamは起動前に、各アカウントの`.claude.json`にサーバーを書き込みます。

<!-- motion:mcp-sync -->

1. ccamは、グループの`mcp.json`の更新日時を`sync-stamp`と比べ、アカウントの`.claude.json`を前回見た内容と比べます。どちらも変わっていなければ、それ以上は何もしません。変わっていれば、グループのすべてのサーバーがまだ`.claude.json`にあるかも確認し、なくなったコピーを戻します（`put back group default's MCP servers that were gone from account work's .claude.json: ctx`）。
2. Claude Code自身のロックを取ります。ロックはファイルの隣にある`.claude.json.lock`というフォルダーで、`mkdir`で作ります。最大2秒待ち、Claude Codeのロックライブラリと同じく、10秒より古いロックは無効になったものとして扱います。
3. 現在の`.claude.json`を状態フォルダーの`backups/`に保存し、新しいものから5つを残します。
4. `mcpServers`にグループのすべてのサーバーを設定し、以前にccamが書き込んだサーバーのうちグループにもうないものを削除して、何かが変わったときだけ、元のモードのままファイルをアトミックに書き込みます。変更や削除の対象は、ccamが書き込み、その後誰も変更していないコピーだけです。グループのサーバーと同じ名前の独自サーバーがアカウントにある場合は、アカウントのサーバーを残し、そのことを一度だけ`account work has its own MCP servers fs, so group default's servers with those names are not copied there`と知らせます。
5. 各コピーのハッシュとともに新しいスタンプを記録し、Claude Codeを`--mcp-config`なしで起動します。

アカウントのセッションが動いている場合は、Claude Codeがどう起動されたかにかかわらず、`ccam: account work is already running, skipping MCP sync`と表示して同期をスキップします。Claude Codeは動いている間に`.claude.json`を書き換えるからです。同期に失敗した場合は`ccam: MCP sync failed (launching anyway): …`と表示し、そのまま起動します。

### 抜けるときと加わるとき

MCPの共有をやめたアカウント（`ccam group leave`、`ccam group set --remove mcp`、`ccam group remove --leave`）には、グループのサーバーが残ります。計画に従って、バックアップを取ったうえでそのサーバーをアカウントの`.claude.json`にコピーします。同じ名前のアカウント自身のサーバーは、そのまま残ります。`--fresh`を付けると何もコピーされず、読み込まれなくなるサーバーが計画に示されます。それらのサーバーがあるグループにもう一度加わると、残しておいたコピーのうち誰も変更していないものは削除されるので、その後のグループでの編集がアカウントに届くようになります。

`ccam mcp import`は、アカウント独自のサーバーをそのグループに移します。

<!-- motion:mcp-import -->

ccamはアカウントのサーバー（アカウント独自のものと、1つのフォルダーだけで使うもの）を読み、それぞれをグループの同じ名前のサーバーと、キーの順序や空白を無視して比べます。フォルダーのサーバーは、どのフォルダーでも使えるグループのサーバーになります（`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`）。1つの名前に、フォルダーごとの異なる定義が2つある場合は拒否します。プラグインのサーバーはプラグインが持ち込むので、対象になりません。グループにないサーバーと、グループに同じ定義で存在するサーバーはコピーします。定義が異なるサーバーはスキップします。グループの定義は、ほかのすべてのアカウントが使っているものだからです。

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

`--force`を付けるとグループのサーバーが置き換わり、その前に以前の`mcp.json`がグループのフォルダー内の`.ccam-backup/<time>/mcp.json`に保存されます。続いてccamは、同じロックのもとで状態フォルダーにバックアップを取ってから、コピーした項目（アカウント独自のものとフォルダーのもの）を1回の書き込みでアカウントの`.claude.json`から削除します。ccamは、グループの`mcp.json`を読み込んでからアカウントの項目を削除し終えるまでロックを保持するので、その間に誰かがグループからサーバーを削除することはありません。名前が重なるとアカウントの項目がグループのものより優先されてしまうため、この処理が必要です。`--keep-local`を付けると、項目はアカウントの`.claude.json`に残ります。

## 安全性と特殊なケース

- **サインイン。** OAuthでサインインするサーバーは、トークンをサーバーの一覧ではなく各アカウントの`.credentials.json`（`mcpOAuth`）に保存します。そのため、サーバーを共有してもサインインは共有されません。アカウントごとに一度ずつ`/mcp`でサインインしてください。ccamはサインインをコピーせず、[`ccam migrate`](/features/migrate)もコピーしません。リフレッシュトークンをコピーすると、ほかのすべての持ち主がログアウトされてしまうからです。[`ccam ext`](/features/ext)と`ccam doctor`は、ほかのアカウントはサインインしているのに、そのアカウントはサインインしていないサーバーを示し、`ccam next --continue`は新しいアカウントに足りないサーバーを伝えます。グループがログインファイルを受け取ることはありません。
- **実行中のアカウント。** `import`はグループにはコピーしますが、実行中のアカウント自身の項目は残し、その旨を表示します。セッションが終わってからもう一度実行してください。同期は実行中のアカウントをスキップします。どちらも、ccamを通さずに起動したClaude Codeのセッションも検出します。
- **Remote Control用のコピー。** 実行中のアカウントのコピーには手を付けず、`Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.`と表示します。`mcp_strategy = "sync"`なら起動のたびに同期するので、更新は必要ありません。
- **壊れたファイル。** `.claude.json`が有効なJSONでなければ、同期はファイルに触れずにエラーを報告します。2秒以内にロックを取れなければ、ccamは`could not lock … (Claude Code is writing the file)`と報告します。
- **MCPを共有していないアカウント。** `import`は拒否し、先にMCPを共有するグループにアカウントを入れる（`ccam group join <group> side`）よう案内します。
- **グループ名。** `-g`はグループ名だけを受け取ります。名前は`groups/`の下のフォルダー名になるので、`../x`のような名前は使えません。

## 関連項目

- [アカウント間の共有](/features/share)
- [既存の環境のコピー](/features/migrate)
- [ccamでRemote Controlを使う](/guides/remote-control)
- [コマンドリファレンス](/docs/commands)
