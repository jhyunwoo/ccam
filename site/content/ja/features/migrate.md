---
title: "既存の環境のコピー"
description: "ccam migrateで、既存の~/.claudeにある設定、CLAUDE.md、拡張機能、MCPサーバーをccamのグループにコピーします。"
updated: 2026-12-15
order: 12
translation: machine
sourceHash: "0f97e5a6c58b"
---

ccamを使う前からClaude Codeを使っていた場合、それまでの環境は`~/.claude`と`~/.claude.json`にあります。`ccam migrate`はこの環境を共有グループにコピーするので、グループを通じてその項目を共有するすべてのアカウントが、今の環境のまま使い始められます。コピー元のフォルダーは読み取るだけなので、素の`claude`もこれまでどおり使えます。最初の`ccam add`のあとに一度実行してください。`~/.claude.json`にMCPサーバーがあれば、最初の`ccam add`がヒントの中でその名前を示します。

そのあとは、[ダッシュボード](/features/dashboard#copying-what-claude-gained)が`~/.claude`を自動で見張ります。ツールがスキル、プラグイン、MCPサーバーをそこにインストールすると、新しいものをすべてのアカウントにコピーするかどうかを尋ねます。`ccam migrate`は、項目ごとに、または名前を指定したグループに、手でコピーするための方法として残ります。

## 使い方

### チェックリストで選んでコピーする

```sh
ccam migrate
```

`ccam migrate`は、`~/.claude`から`default`グループにコピーします。ターミナルで、項目のオプションも`--yes`も付けずに実行すると、ccamは最初にチェックリストを表示します。

```console
 Copy into group default

 From /home/me/.claude
 Choose what to copy (Space to toggle)
 ❯ [✔] MCP servers
   [✔] settings.json
   [✔] global CLAUDE.md
   [✔] skills, agents, commands, plugins
   [ ] conversation history

 space to toggle · enter to show the plan · esc to cancel
```

Spaceキー（または`x`）でカーソル位置の項目を切り替え、矢印キーか`j`/`k`で移動し、Enterキーで計画を表示します。Esc、`q`、Ctrl+Cのどれかを押すと`Cancelled.`と表示されます。コピー元に該当するものがない項目には`not found`と表示されます。チェックをすべて外すと、ccamは`Nothing selected.`と表示して終了します。

続いてccamは計画を表示し、コピーする前に確認します。

```console
$ ccam migrate --yes
Copy from /home/me/.claude into group default (/home/me/.local/share/ccam/groups/default):
  mcp         ~/.claude.json  new: fs, linear
              sign-ins        not copied (a sign-in works for one account only); sign in with /mcp: linear in personal, work
  settings    settings.json   new: 61 B
              not found, skipped: keybindings.json
  memory      CLAUDE.md       new: 11 B
  extensions  agents/         add 1 file the group lacks (6 B)
              skills/         add 1 file the group lacks (13 B)
              not found, skipped: commands/, plugins/, output-styles/, rules/
  Conversation history (projects/, history.jsonl) is not included; add --history to copy it.
✓ Copied into group default: 2 MCP servers, settings.json, CLAUDE.md, agents/, skills/
MCP sign-ins are not copied (a sign-in works for one account only). Sign in with /mcp to linear in personal, work.
Group default: personal, work
```

グループの内容が使われるのは、そのグループのアカウントで、しかもグループが共有している項目だけです。そのため、最後のまとめにはグループのアカウントが表示されます。コピーした項目のうちグループが共有していないものがある場合や、グループに入っていないアカウントがある場合は、その状態を変える`ccam group set <group> --add <items>`と`ccam group join <group> <accounts>`のコマンドを表示します。

### 計画を事前に確認する

```sh
ccam --dry-run migrate
```

`--dry-run`は計画を表示し、確認やコピーの前に終了します。チェックリストは表示されるので、選んだ内容で計画を事前に確認できます。

### チェックリストなしで項目を選ぶ

```sh
ccam migrate --settings --mcp
ccam migrate --history --yes
```

項目のオプションを付けると、指定した項目だけをコピーし、チェックリストは表示しません。

- `--settings`：`settings.json`
- `--memory`：グローバルの`CLAUDE.md`
- `--extensions`：`agents/`、`commands/`、`skills/`、`plugins/`、`output-styles/`、`rules/`
- `--mcp`：ユーザーのMCPサーバー（`.claude.json`の`mcpServers`）
- `--history`：会話履歴（`projects/`と`history.jsonl`）

`-y`または`--yes`を付けると確認なしでコピーし、競合したときはグループのコピーを残します。項目のオプションを付けず、チェックリストも表示されない場合（ターミナルがないときや、`--yes`を付けたとき）は、会話履歴以外のすべてをコピーします。`projects/`は大きくなることがあるので、会話履歴はデフォルトで除外しています。

### 別のフォルダーから、または別のグループにコピーする

```sh
ccam migrate ~/.claude-work --group work
```

フォルダーの引数で、コピー元のClaude Codeのフォルダーを指定します。省略すると`~/.claude`を使います。`-g`または`--group`でコピー先のグループを指定し、省略すると`default`になります。`on`、`off`、`local`、`none`という名前は受け付けず、`"off" cannot be a group name`のようなエラーになります。

## しくみ

ccamは、何かをコピーする前に完全な計画を作ります。項目を選び、コピー元とグループを読み取り、すべてのパスについて計画を立てます。実行を確定するまで、何も書き込みません。

1. **コピー元を見つける。** 存在しないパス、フォルダーでないパス、Claude Codeの既知の項目が1つもないパスは拒否します。MCPサーバーだけをコピーする場合は、`~/.claude.json`にサーバーがあれば、`~/.claude`が空でも存在しなくてもかまいません。ccamは、そのフォルダーに対応する`.claude.json`を見つけます。フォルダーの中にあればそれを使い、`~/.claude`の中にない場合は、その隣の`~/.claude.json`を使います。`CLAUDE_CONFIG_DIR`が設定されていないとき、Claude Codeはこのファイルをそこに置くからです。
2. **項目をパスに対応付ける。** すべてのパスは、グループが使うのと同じ許可リストから取ります。MCPサーバーは、ファイル全体を解析するのではなく、そのキー1つを探して`.claude.json`から読み取ります。
3. **移動せずにコピーする。** ファイルは、コピー先の隣に一時ファイルを書いてから名前を変える方法で`~/.local/share/ccam/groups/<group>/`にコピーするので、コピーが中断されても中途半端なファイルは残りません。MCPサーバーは、ロックを取ったうえでグループの`mcp.json`に入れます。その間にほかのccamのプロセスが追加したサーバーは残り、[Remote Control](/guides/remote-control)用に作ったコピーはその後で更新されます。

各項目は、コピー元の1つのパスをグループの1つのパスに対応付けます。

<!-- motion:migrate-items -->

履歴の2行が破線なのは、`--history`を付けたときだけコピーされるからです。`.credentials.json`と`.claude.json`は、ccamの共有禁止リストに入っていて、グループに届くことはありません。万一パスの中にどちらかが現れれば、ccamは内部エラーで停止します。フォルダーをたどる処理でも、名前でこれらをスキップします。

ccamはすべてのパスに状態を割り当てます。計画の各行が示しているのは、この状態です。

<!-- motion:migrate-states -->

- **Missing**：コピー元にないか、フォルダーがあるべき場所にファイルがある状態。項目ごとに1回、`not found, skipped`として表示されます。
- **Linked**：コピー元のパスが、すでにグループのコピーを指している状態。たとえば、コピー元がccamのプロファイルフォルダーの場合です。
- **Same**：グループにすでに同じ内容がある状態。
- **New**：グループにない状態。そのまま全体をコピーします。
- **Merge**：両方にフォルダーがある状態。ccamはグループにないファイルだけを追加します。内容が異なるファイルはグループのまま残り、計画には`group copies kept`と表示されます。`plugins/`では、レジストリの`installed_plugins.json`と`known_marketplaces.json`をマージし、プラグインの絶対パスをグループのフォルダーを指すように書き換えます。
- **Conflict**：両方に内容の異なるファイルがある状態。ファイルごとに`keep group`か`use mine`を選びます。`.json`ファイルでは`merge JSON`（値がぶつかったときはグループが優先されるディープマージ）、`history.jsonl`では`merge by line`も選べます。定義が異なるMCPサーバーも競合になり、`keep group`か`use mine`を選びます。Enterキーを押したときのデフォルトは、最初に表示される選択肢です。`--yes`では常にグループのコピーを残します。

チェックリストは、`ccam add`が使うものと同じ種類です。ccamは、パスとMCPサーバーの一覧を調べて、見つからない項目に印を付けます。

### MCPのサインイン

OAuthでサインインするMCPサーバーは、トークンをサーバーの一覧ではなく、ログインファイルである`.credentials.json`の`mcpOAuth`に保存します。ccamはこれをコピーしません。コピーしたサインインには元と同じリフレッシュトークンが入っていて、サーバーは最初の更新でそのトークンを新しいものに替えます。すると、コピー元の`~/.claude`を含むほかのすべての持ち主が、そのサーバーからログアウトされてしまいます。そのため、コピーするサーバーのうちコピー元がサインインしているものについては、`/mcp`で自分でサインインする必要があるグループのアカウントを計画の`sign-ins`の行に示し、最後のまとめでも繰り返します。トークンのない項目はサインインではないので示しません。すでに自分でサインインしているアカウントや、グループ側の定義を残すサーバーも示しません。ログインファイルには何も書き込みません。

## 安全性と特殊なケース

- コピー元は読み取るだけです。その中のファイルを移動、リンク、変更することはなく、コピー元のログインに書き込むこともありません。キーチェーンから読み取ることがあるmacOSでも同じです。
- `use mine`、マージ、既存の`mcp.json`への新しいMCPサーバーの追加でグループのファイルを置き換える前に、グループのコピーを`<group>/.ccam-backup/<time>/`に保存します。フォルダー名は実行ごとに一意なので、同じ秒に2回実行しても互いのバックアップを上書きしません。まとめにそのパスが表示されます。
- `--yes`ではすべての競合でグループのコピーを残します。自分で選びたい場合は、同じコマンドを`--yes`なしで実行するよう案内が表示されます。
- 何も変わらない場合は`Nothing to copy.`、すべての競合でグループのコピーを残す場合は`Nothing to copy: the group keeps its own copies.`と表示します。
- コピーが途中で失敗した場合、ccamは`The source folder was not changed. Group files replaced so far are saved in`に続けてバックアップフォルダーを表示し、終了します。もう一度実行すると、完全にはコピーされなかったファイルをコピーします。
- 複数のグループがMCPを共有している場合、`ccam doctor`、`ccam ext`、`ccam mcp list`が提案するコマンドは`ccam migrate --mcp --group <a|b>`になります。
- コピー元がない場合は、`no Claude Code folder at <path>. Give the folder to copy from: ccam migrate <folder>`と表示して終了します。

## 関連項目

- [アカウント間の共有](/features/share)
- [点検と修復](/features/doctor)
- [1台のPCで複数のClaude Codeアカウントを使う](/guides/multiple-claude-code-accounts)
- [CLAUDE_CONFIG_DIRの解説](/guides/claude-config-dir)
