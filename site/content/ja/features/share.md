---
title: "アカウント間の共有"
description: "ccamのグループは、MCPサーバー、settings.json、CLAUDE.md、拡張機能、会話履歴をClaude Codeのアカウント間で共有します。ログインはアカウントごとに分けたままです。"
updated: 2026-11-29
order: 7
translation: machine
sourceHash: "737df85c56b7"
---

ログインはアカウントごとに別々です。それ以外のものは、**グループ**を通じて共有できます。グループには共有する項目と所属するアカウントを指定します。ccamは所属する各アカウントのファイルを1つのフォルダー`~/.local/share/ccam/groups/<group>/`にリンクするので、1つのアカウントで加えた変更がすべてのアカウントに反映されます。

## 共有できる項目

| 項目 | 共有されるもの |
| --- | --- |
| `mcp` | MCPサーバー。グループの`mcp.json`を起動時にClaude Codeに渡します（[共有MCPサーバー](/features/mcp)） |
| `settings` | `settings.json`（権限、フック、モデル、ステータスライン） |
| `memory` | グローバルの`CLAUDE.md` |
| `extensions` | `agents/`、`commands/`、`skills/`、`plugins/`、`output-styles/`、`rules/` |
| `history` | 会話履歴（`projects/`と`history.jsonl`）。別のアカウントで会話を続けられるようになります |

最初のアカウントを追加すると、会話履歴以外のすべてを共有する`default`グループが作られます。その後に追加したアカウントも、特に指定しない限りこのグループに入ります。アカウントが入っているどのグループも共有していない項目は、そのアカウント自身のフォルダーに残ります。

ログインファイルの`.credentials.json`と`.claude.json`が共有されることはありません。ccamがリンクするのは決まったリストにあるパスだけで、この2つはそのリストに入っていません。

## グループ

最もよくある変更は、あるアカウントの会話を別のアカウントで続けられるようにすることです。それには、グループに履歴を追加します。

```sh
ccam group set default --add history
```

これで、`default`のすべてのアカウントが1つの会話履歴を共有します。アカウントは複数のグループに入れますが、それぞれの項目は1つのグループからしか受け取れません。履歴を`work`と`side`の間だけで共有し、ほかのアカウントとは共有しない場合は、履歴を`default`に含めず、この2つのアカウント専用のグループを作ります。`config.toml`では、この構成は次のようになります。

```toml
[[group]]
name = 'default'
items = ['mcp', 'settings', 'memory', 'extensions']
members = ['personal', 'work', 'side']

[[group]]
name = 'team'
items = ['history']
members = ['work', 'side']
```

`ccam share work`は、アカウントが何をどのグループを通じて共有しているかを表示します。[ダッシュボード](/features/dashboard)の**Groups**タブでも同じ変更ができます。アカウントの上で`s`を押すと、そのアカウントのグループを選べます。

## 使い方

アカウントは名前か番号で指定し、項目は`mcp`、`settings`、`memory`、`extensions`、`history`をカンマ区切りで指定します。アカウントを追加するときは、`ccam add --group <group>`（繰り返し指定できます）か`--no-group`でグループを選べます（[アカウントの追加](/features/accounts)）。

### グループを確認する

```sh
ccam group
ccam group show default
ccam share work
```

`ccam group`（または`ccam group list`）は、グループの一覧と、それぞれが共有する項目、所属するアカウントを表示します。`ccam group show default`は、それに加えてグループのフォルダーとMCPサーバーも表示します。`ccam share work`は逆の側から見たもので、1つのアカウントが何をどのグループを通じて共有しているかを示します。

```console
$ ccam group
Group    Shares                          Accounts
default  mcp settings memory extensions  personal, work, side
team     history                         work, side

$ ccam share work
Sharing for work
  mcp         MCP servers                        group default
  settings    settings.json                      group default
  memory      global CLAUDE.md                   group default
  extensions  agents, commands, skills, plugins  group default
  history     conversation history               group team
Groups: default, team. Change them with `ccam group`.
```

### グループを作る

```sh
ccam group add team --items history --members work,side
```

`ccam group add`は、`--items`で指定した項目を、`--members`で指定したアカウントの間で共有するグループを作ります。`--members`を省略して、あとから`ccam group join`でアカウントを加えることもできます。各アカウントにあった該当項目は、グループのフォルダーに移ります。最初のアカウントのコピーがそのままグループの内容になり、ほかのアカウントのコピーはそこにマージされます。内容の異なるファイルは、それぞれアカウントのバックアップに残ります（[アカウントが共有を始めるとき](#when-an-account-starts-sharing)）。`--from <account>`で、どのアカウントのコピーを最初に入れるかを選べます。指定しない場合はデフォルトのアカウントが最初で、残りは番号順です。

### グループが共有する項目を変える

```sh
ccam group set default --add history
ccam group set default --remove history --fresh
ccam group set team --items history,memory --from work
```

`--add`を付けるとグループのすべてのアカウントがその項目を共有し始め、`--remove`を付けると共有をやめます。この2つは同時に指定できます。`--items`は代わりに項目のリスト全体を指定するもので、この2つとは組み合わせられません。項目の共有をやめたアカウントにはグループの内容のコピーが残り、`--fresh`を付けるとコピーなしで始まります（インポートしたフォルダーには、それでもコピーが残ります）。`--from`は`ccam group add`と同じように働きます。

### アカウントを加える、外す

```sh
ccam group join team personal
ccam group join team personal --replace
ccam group leave team side
```

`ccam group join team personal`は`personal`を`team`に入れ、グループの項目を共有するようにします。そのグループの項目のどれかを、すでに別のグループから受け取っているアカウントは加えられません。`--replace`を付けると、その項目を受け取っていたグループから先に外します。`ccam group leave team side`は`side`をグループから外します。外れたアカウントには、MCPサーバーも含めてグループの項目のコピーが残ります。`--fresh`を付けると、コピーなしで始まります（[アカウントが共有をやめるとき](#when-an-account-stops-sharing)）。どちらのコマンドも、一度に複数のアカウントを指定できます。

### グループの名前を変える、削除する

```sh
ccam group rename team pair
ccam group remove pair --leave
```

`ccam group rename team pair`は設定の中だけでグループの名前を変えるので、何も移動しません。`ccam group remove pair --leave`は、グループのアカウントにそれぞれ項目のコピーを持たせて外してから、グループを削除します。`--leave`を付けないと、アカウントが残っているグループは削除できません（[詳細](#renaming-removing-and-the-old-format)）。

### 計画、確認、ドライラン

```sh
ccam --dry-run group set default --add history
```

データを移動するコマンドはどれも、計画を表示し、グループのコピーと内容が異なるファイルについて1つずつ確認したうえで、何かを変更する前に`Proceed? [y/N]`と尋ねます。

```console
$ ccam group set default --add history
Plan (paths in /home/me/.local/share/ccam):
personal: +history (group default)
  move     projects, history.jsonl: profiles/personal → groups/default (first content of the group)
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/personal → groups/default
work: +history (group default)
  merge    new files in projects: profiles/work → groups/default
  conflict profiles/work/history.jsonl ↔ groups/default/history.jsonl: merge by line
  back up  projects, history.jsonl: profiles/work → profiles/work/.ccam-backup/20261023-213057
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/work → groups/default
  Note: projects: 1 file differs from the group's copy (-home-me-code-app/s1.jsonl); the group's is kept, the account's stays in profiles/work/.ccam-backup/20261023-213057/projects
Proceed? [y/N]
```

`--dry-run`は計画を表示するだけで、何も変更しません。何も移動しない`ccam group rename`は、このオプションを受け付けません。`--prefer group|mine|merge`は、確認する代わりにすべての競合を同じ方法で決めます。`-y`または`--yes`は確認なしで実行し、競合は`--prefer`に従うか、指定がなければファイルごとのデフォルトに従います（[競合](#how-it-works)）。

## アカウントが共有を始めるとき

アカウントが項目の共有を始めるとき（グループに加わったときや、グループにその項目が追加されたとき）、ccamは次のように処理します。

1. 移動、コピー、リンクするすべてのファイルの計画をアカウントごとに表示し、始める前に確認します。
2. グループがまだ空なら、アカウントのファイルをグループのフォルダーに移動します。空でなければ、グループにまだないファイルを追加します。
3. 同じファイルの内容が異なる場合は、グループのものを残すか、自分のものを使うか、JSONをマージするかを尋ねます。
4. 元のファイルを、アカウントのフォルダー内の`.ccam-backup/<time>/`に保存します。
5. 元のファイルを、グループへのリンクに置き換えます。

会話ファイルの名前はセッションIDなので、複数のアカウントの履歴を競合なくまとめられます。

そのアカウントでClaude Codeが動いている間は、どう起動されたかにかかわらず（バックグラウンドセッションを含みます）、ccamはそのアカウントを変更しません。セッションが、移動中のファイルに書き込み続けるためです。先にセッションを終了してください。ccamは保存の直前にもう一度確認するので、回答を待っている間に始まったセッションも見逃しません。

## アカウントが共有をやめるとき

```sh
ccam group leave team work
ccam group set default --remove history
```

`ccam group leave team work`は1つのアカウントをグループから外し、`ccam group set default --remove history`は、グループ全体で特定の項目の共有をやめます。どちらの場合もリンクが削除され、アカウントにはグループの現在の内容のコピーが作られます。グループのMCPサーバーは、アカウント自身のサーバーと並んで、そのアカウントの`.claude.json`に入ります。代わりに空の状態から始めるには、`--fresh`を付けます。この場合、計画には読み込まれなくなるMCPサーバーが表示されます。`~/.claude`のようなインポートしたフォルダーには、常にコピーが残ります。グループの内容は、ほかのアカウントのためにそのまま残ります。

## 既存の環境をコピーする

ccamを使う前からClaude Codeを使っていた場合、設定は`~/.claude`に、MCPサーバーは`~/.claude.json`にあります。`ccam migrate`はこれらをグループにコピーするので、その項目を共有するすべてのアカウントで使えるようになります。

```sh
ccam migrate
```

ccamはコピーする内容を表示し、先に確認します。`~/.claude`は読み取るだけで、ログインをコピーすることはなく、会話履歴は`--history`を付けたときだけコピーします。チェックリスト、オプション、MCPのサインインについては[既存の環境のコピー](/features/migrate)で説明しています。

## MCPサーバー

Claude CodeはMCPサーバーをログインと一緒に`.claude.json`に保存するので、このファイルは共有できません。そこでccamは、グループのサーバーをグループの`mcp.json`に保存し、`--mcp-config=<group>/mcp.json`を付けてClaude Codeを起動します。

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp list
```

セッション内で`claude mcp add`を使って追加したサーバーは、そのアカウントにだけ残ります。次にそのアカウントを起動するとき、ccamはそのサーバー名と、グループに移すためのコマンド（`ccam mcp import work gh`）を表示します。OAuthでサインインするサーバーは、サインイン情報を各アカウントのログインに保存するので、アカウントごとに一度ずつ`/mcp`でサインインしてください。コマンド、`sync`戦略、Remote Controlについては[共有MCPサーバー](/features/mcp)で説明しています。

## 同じフォルダーで2つのアカウントを使う場合

会話履歴を共有するアカウントは、同じファイルに書き込みます。同じグループの別のアカウントがすでに動いているフォルダーで2つ目のClaude Codeセッションを起動すると、ccamは警告し、続けるかどうかを尋ねます。

## しくみ

関係するファイルは次のとおりです。

- `~/.config/ccam/config.toml`：`[[group]]`のエントリー（`name`、`items`、`members`、フォルダー名がグループ名と異なる場合は`dir`）
- `~/.local/share/ccam/profiles/<name>/`：アカウントの`CLAUDE_CONFIG_DIR`
- `~/.local/share/ccam/groups/<folder>/`：共有されるコピー

`config.toml`を読み込むと、各アカウントのグループが、項目ごとに1つのフォルダーへと解決されます。この処理はアカウント5つで約25マイクロ秒しかかからないので、起動時に読むファイルは`config.toml`だけのままです。あるアカウントが1つの項目を2つのグループから受け取る設定はエラーになり、直すまで何も起動しません。

変更は、設定のコピーに対して行います。

1. コマンドがコピーを編集し、その際に規則を確認します。
2. ccamは変更前と変更後を比べ、項目が変わるアカウントごとに計画を立てます。計画は1つずつ順に立てます。各計画は、それより前の計画でグループのフォルダーに入るものを踏まえるので、自分のコピーをグループに移すのは最初のアカウントだけです。グループの最初のコピーは、次の順で決まります。グループのフォルダー（すでにコピーがある場合）、`--from`のアカウント、デフォルトのアカウント、残りのアカウント（番号順）です。
3. それらのアカウントのどれかが動いていれば、Claude Codeがどう起動されたかにかかわらず、ccamは拒否します（``work is running; quit Claude Code there first, then change the groups (`ccam agents` lists the sessions)``）。開発者モードでないWindowsで、ファイルにリンクが必要になる場合も拒否します。
4. ccamは競合を解決し（確認するか、`--prefer`に従います）、計画を表示して確認を求めます。
5. 保存の直前に、ccamはもう一度確認します。回答を待っている間にアカウントが起動していれば、変更は止まります。その間にほかのccamのプロセスが同じグループを変更した場合も止まります（`the groups changed while this plan waited; nothing was moved, make the change again`）。何かを移動する前に新しい設定を保存し、変更内容を`~/.local/state/ccam/group-change.json`に記録します。途中の手順で止まった場合は、この記録が残ります。`ccam doctor --fix`が、MCPの手順も含め、入力済みの回答どおりに元の順序で変更を完了させます。それまでは、ほかのグループの変更は始まりません（``the last group change stopped halfway; finish it with `ccam doctor --fix` first``）。
6. まずMCPの手順を実行します。アカウントがグループから拡張機能を外す場合は、グループのプラグインの一覧のうち、パスがアカウントのフォルダーを経由しているものを、グループのフォルダーを指すように書き換えます（計画では`group plugin lists:`）。その後、計画を順に実行します。どの手順も、データをグループかバックアップフォルダーに移します。グループのコピーと同一のファイルだけは、バックアップせずに削除します。

ccamには、各項目が対象とするパスの許可リストがあります。リストにないものがグループに入ることはありません。さらに`.credentials.json`と`.claude.json`を共有禁止のファイルとして指定しており、万一どちらかがリストに現れれば、内部エラーで停止します。`mcp`項目にはパスがありません。サーバーの一覧は`.claude.json`の中にあるため、[MCPの共有](/features/mcp)はグループの`mcp.json`を通じて行います。

次の図は、グループにすでに内容があり、`side`が履歴の共有を始めたときに、1つのフォルダー`projects/`がどうなるかを示しています。

<!-- motion:share-on -->

グループのそのパスにまだ何もなければ、そのアカウントが最初の共有者になり、フォルダーがそのままグループに移ります。そうでなければ、グループにないファイルを1つずつグループに移し、両方にあるファイルはアカウントのフォルダーに残すので、グループ側の内容が保たれます。グループのものと同一のファイルは削除し、内容が異なるファイルは計画に名前を示します（`Note: projects: 1 file differs from the group's copy (…); the group's is kept, the account's stays in …`）。

その後、アカウント側にあったフォルダーはアカウントのフォルダー内の`.ccam-backup/<time>/`に移され、代わりにリンクが置かれます。グループ側の項目そのものが、加わるアカウント自身の項目へのリンクになっている場合は、そのリンクの代わりにアカウントの内容がグループに入ります。会話ファイルの名前はセッションIDなので、複数のアカウントの履歴がぶつかることなくまとまります。`plugins/`のレジストリは、アカウントのフォルダーを経由する絶対パスを保存しています。ccamはこのパスをグループのフォルダーに向け直し、グループにすでにレジストリがあれば、アカウントの項目をそこにマージします。

グループから抜けるときは、これと逆の手順でリンクを外します。

<!-- motion:share-off -->

ccamはまず、グループの現在の内容をアカウントのフォルダー内の`.ccam-backup/incomplete-<name>`にコピーし、コピーが完了してから初めてリンクを置き換えます。コピーが途中で止まった場合はリンクがそのまま残り、`ccam doctor --fix`がもう一度コピーします（そのように完了させるときの計画には`restore <entry>: … (copied back from the group before a stop)`と表示されます）。グループの内容は、ほかのアカウントのためにそのまま残ります。

- ccamがリンクを削除するのは、計画を作ったときと同じように、リンクがまだgroupsフォルダーの中を指している場合だけです。リンクがあった場所に実際のファイルがあるなど、その後に変わったパスはそのまま残し、変更を止めます。
- `--fresh`を付けると、コピーを省略します。
- フォルダーがまだ空のグループに項目を移すアカウントは、それまで見ていた内容のコピーを持ち込むので、ファイルを失いません。このコピーは、完了するまで`<group>/.ccam-incomplete-<name>`に置かれます。
- MCPの共有をやめたアカウントには、グループのサーバーが残ります。サーバーはアカウント自身の`.claude.json`に入ります（バックアップは残ります）。ただし、アカウントに同じ名前のサーバーがすでにある場合は、そのサーバーがそのまま残ります。`--fresh`を付けた場合は、代わりに読み込まれなくなるサーバーを計画に示します。もう一度加わると、誰も変更していないコピーは削除されます。
- `extensions`から抜けるときは、グループのプラグインの一覧のうち、パスが抜けるアカウントのフォルダーを経由していたものも、グループのフォルダーを指すように書き換えます。ほかのアカウントにとって、書き換えたパスは同じプラグインを指します。

両方に存在し、内容が異なる単一のファイルは競合になります。

<!-- motion:share-conflict -->

`settings.json`のような単一のファイルでは、どうするかを選べます。フォルダーの中ではグループのコピーが残り、内容の異なるファイルの名前が計画に示されます。選択肢はファイルによって異なり、最初のものがデフォルトです。

| ファイル | 選択肢 |
| --- | --- |
| `history.jsonl` | `merge by line`、`keep group`、`use mine` |
| そのほかの`.json`ファイル | `keep group`、`use mine`、`merge JSON` |
| それ以外 | `keep group`、`use mine` |

`merge JSON`は、オブジェクトを再帰的にマージし、配列を重複なしで結合します。両方が同じキーに異なる値を設定している場合はグループの値を残すので、ほかのアカウントから見た内容は変わりません。`keep group`以外を選ぶと、先にグループのコピーをアカウントの`.ccam-backup/<time>/group/`に保存します。自分のファイルは、どれを選んでも必ずバックアップに移ります。

起動のたびに、ccamはリストの各パスをアカウントのグループと照合します。使うのは`lstat`と`readlink`だけです。足りないリンクはその場で作成します。リンクがあるべき場所に実際のファイルがある場合、リンクが間違った場所を指している場合、古いリンクが残っている場合は、起動を止めて`ccam doctor --fix`を案内します。

### 名前の変更、削除、古い形式

- `ccam group rename`は設定だけを変更します。フォルダーの名前はそのままで、グループはその名前を`dir`として記録するので、何も移動せず、何も失われません。
- `ccam group remove`は、`--leave`を付けない限り、アカウントがあるグループの削除を拒否します。付けた場合は各アカウントにコピーが残り、フォルダーは、ほかのグループが使っていなければ`~/.local/share/ccam/trash/`に移ります。
- グループが導入される前、`config.toml`はアカウントごとに`[profile.share]`テーブルを保存していました。ccamはこの形式を、何も移動せずにグループとして読み込みます。最初に保存するときに新しい形式で書き込み、古いファイルを`config.toml.bak`として残します。同じアカウントが共有していた項目は、フォルダーの名前を付けた1つのグループになり、残りには`default-history`のような名前が付いて、同じフォルダーを使い続けます。

### Windowsの場合

Windowsでシンボリックリンクを作れるのは、開発者モード（設定 > システム > 開発者向け）のときか、管理者の場合だけです。その権限がなければ、共有フォルダーはディレクトリジャンクションになります。Claude Codeから見た動作は同じです。共有ファイル（`settings.json`、`CLAUDE.md`、`history.jsonl`）はシンボリックリンクにしかできないので、それが必要になるグループの変更は、何かを移動する前の段階で受け付けません。同じ理由で、Windowsでの最初の`ccam add`は`mcp`と`extensions`だけを共有する`default`グループを作ってその旨を表示し、設定、メモリー、履歴を共有するグループへの`ccam add --group`も受け付けません。

## 問題が起きたとき

```sh
ccam doctor
ccam doctor --fix
```

バックアップを手作業で戻したあとなどに、共有パスが通常のファイルになってしまった場合、ccamはClaude Codeを起動する前に止まり、`ccam doctor --fix`を案内します。修復では、そのパスをもう一度グループにリンクします。グループにコピーがなければ、そのファイルがグループのコピーになります。グループにコピーがあればグループのものが残り、自分のファイルはバックアップに移ります。その場所は`--fix`が表示します。途中で止まったグループの変更も、`ccam doctor --fix`が完了させます（[点検と修復](/features/doctor)）。

## 安全性と特殊なケース

- **実行中のアカウント。** 変更によってファイルを移動するアカウントのどれかで、Claude Codeが動いている間は変更を拒否します。ccamが起動したかどうか（素の`claude`、IDE、バックグラウンドセッション）にかかわらず、セッションが移動対象のファイルに書き込み続けるためです。この確認は保存の直前にもう一度行います。グループから抜ける操作と加わる操作は、指定したアカウントにしか影響しません。`extensions`から抜けるときはグループのプラグインの一覧のパスも書き換えますが、ほかのアカウントにとっての意味は変わりません。`--dry-run`なら、この場合でも計画を表示します。
- **バックアップ。** 計画ごとに、アカウントのフォルダー内に専用の`.ccam-backup/<time>/`フォルダーが作られます。ccamがこれを削除することはありません。
- **自分で作ったリンク。** パスがすでに自分で作ったリンク（dotfilesのリポジトリへのリンクなど）で、グループが空の場合、ccamはリンク先の内容をグループにコピーし、リンク自体をバックアップに移します。リンク先には手を付けません。
- **インポートしたフォルダー。** `ccam import`でその場所のまま登録したアカウント（`~/.claude`など）はその場で変更されるので、素の`claude`からも変更が見えます。計画にもその旨が表示されます。グループから抜けるときは、`--fresh`を付けても常にコピーが残ります。`ccam remove`も、アカウントの登録を解除する前に、この方法でグループから抜けさせます。グループに入っている間、共有ファイルはグループのフォルダーにあるので、`~/.local/share/ccam`を削除する前に、アカウントを削除してください（またはグループから抜けてください）。
- **1つのフォルダーで2つのアカウント。** 履歴を共有するアカウントは同じファイルに書き込みます。すでに1つが動いているフォルダーで2つ目が起動すると、ccamは警告し、確認を求めます。
- **手作業での編集。** `members`にアカウントではない名前があれば、ccamはその名前を無視し、`ccam doctor`が報告します。`local`、`on`、`off`、`none`はグループ名に使えません。

## 関連項目

- [共有MCPサーバー](/features/mcp)
- [既存の環境のコピー](/features/migrate)
- [ダッシュボード](/features/dashboard)
- [ccamのしくみ](/docs/how-it-works)
- [コマンドリファレンス](/docs/commands)
