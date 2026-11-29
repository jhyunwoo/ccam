---
title: "拡張機能の確認"
description: "ccam extは、各アカウントが読み込むスキル、コマンド、プラグイン、MCPサーバー、フックと、それぞれの提供元、壊れている箇所を表示します。"
updated: 2026-11-29
order: 16
translation: machine
sourceHash: "9f5705204b5f"
---

`ccam ext`は、「このスキル（またはMCPサーバー）が、あるアカウントでは動くのに別のアカウントでは動かないのはなぜか」という疑問に答えます。アカウントごとに、Claude Codeが読み込む拡張機能と、それぞれの提供元（共有グループ、アカウント自身のフォルダー、今いるプロジェクト）を一覧にします。表の下には、拡張機能が期待どおりに読み込まれない原因を挙げます。何も変更しません。

## 使い方

```sh
ccam ext
ccam ext work
```

`ccam ext`はすべてのアカウントを並べて表示し、`ccam ext work`は`work`だけを表示します（名前か番号で指定します）。

```console
$ ccam ext
Skills
          personal   work
  half    account !  -
  review  -          default

Commands
          personal  work
  deploy  default   default

MCP servers
       personal   work
  ctx  default !  default

Hooks (commands per event)
              personal     work
  PreToolUse  1 (default)  1 (default)

This project (/home/me/code/app):
  commands: ship
  MCP servers: fs

Sources: a group name (shared), account (its own folder), local (its own, for this folder only), - (not loaded); (off): installed, not turned on.
! personal: MCP server ctx is defined differently in group default's mcp.json and .claude.json
! personal: half: no SKILL.md, so Claude Code does not load it
```

各セルは、そのアカウントでのその項目の提供元を示します。共有グループ（`default`）、アカウント自身のフォルダーにある場合は`account`、そのアカウントがこのフォルダーだけで使うMCPサーバーは`local`、そのアカウントにない場合は`-`です。インストール済みでも有効になっていないプラグインには、提供元のあとに`(off)`が付きます。`!`は問題のある項目を示し、その説明は表の下にあります。素の`claude`にしかないサーバーのように、どのアカウントにも属さない問題は、アカウント名なしで最後に示されます。

```sh
ccam ext --json
```

`--json`は、同じ報告をスクリプト向けに出力します（`accounts`、プロジェクト、`problems`）。Claude Codeがネットワーク経由で接続するMCPサーバーには`remote`が付きます。アカウントがなければ、`accounts: []`の報告を出力します。

## 読み取る場所

| 種類 | 場所 | 表示される提供元 |
| --- | --- | --- |
| スキル | `skills/`の中で`SKILL.md`があるフォルダー | `skills/`のリンク先のグループ、または`account` |
| コマンド、エージェント | `commands/`と`agents/`の下の`.md`ファイル。サブフォルダーのものは`folder/name`と表示 | グループ、または`account` |
| プラグイン | `plugins/installed_plugins.json`。アカウントとプロジェクトの設定にある`enabledPlugins`で有効・無効が決まります。1つのプロジェクトだけにインストールしたプラグインは、そのプロジェクトでだけ表示されます | グループ、または`account`。有効でなければ`(off)` |
| MCPサーバー | グループの`mcp.json`（MCPを共有している場合）、アカウントの`.claude.json`（アカウント独自のサーバーと、このフォルダーだけで使うサーバー）、プラグインのサーバー（`plugin:<plugin>:<server>`と表示） | グループ、`account`、または`local` |
| フック | `settings.json`の`hooks`。イベントごとに数えます | グループ、または`account` |
| このプロジェクト | 現在のフォルダーの`.claude/skills`、`.claude/commands`、`.claude/agents`、`.claude/settings.json`、`.claude/settings.local.json`、`.mcp.json` | 1回だけ表示。フォルダーを信頼していないアカウントには、`.mcp.json`のサーバーについて問題が示されます |

## 報告する問題

- **壊れたリンク**：`skills/`、`commands/`、`agents/`の中にある、リンク先が消えたリンク。または、存在しない場所にリンクしている共有フォルダー（`skills`、`commands`、`agents`、`plugins`）。`ccam doctor --fix`で修復できます。グループのフォルダーがなければ作り直します。
- **`SKILL.md`がないスキルのフォルダー**：Claude Codeはこれをスキップします。
- **2か所で定義が異なるMCPサーバー**：グループの`mcp.json`とアカウントの`.claude.json`、またはそのどちらかとプロジェクトの`.mcp.json`で、定義が異なるもの。両方の定義が同一なら（`mcp_strategy = "sync"`はそのように書き込みます）問題ではありません。アカウント独自のサーバーをグループに移すには、`ccam mcp import <account> <server>`を使います。
- **有効なJSONではない`installed_plugins.json`**、`enabledPlugins`に名前がないプラグイン、フォルダーがないプラグイン。
- **1つのアカウントだけが読み込むサーバー**：このアカウントの`.claude.json`にだけあり、グループのほかのアカウントが読み込まないサーバーと、このフォルダーについてアカウントのlocalスコープにあるサーバー（`-s user`を付けない`claude mcp add`はこうなります）。それぞれに、共有するための`ccam mcp import`のコマンドが付きます。素の`claude`の`~/.claude.json`にあって、どのアカウントも読み込まないサーバーには、`ccam migrate --mcp`のコマンドが付きます。
- **承認待ちのプロジェクトのサーバー**：アカウントがまだそのフォルダーを信頼していないので、Claude Codeが一度確認を求め、それまでプロジェクトの`.mcp.json`のサーバーは待機します。問題の説明には承認する場所が示されます。設定を共有するグループのアカウント、またはこのアカウントの`settings.json`にある`"enabledMcpjsonServers"`です。gitリポジトリのメインのワークツリーに与えた信頼は、ほかのワークツリーにも適用されます。
- **サインインとコネクター**：ほかのアカウントはサインインしているのに、このアカウントではサインインが必要なMCPサーバー（サインインは1つのアカウントでしか有効ではありません。`/mcp`でサインインしてください）と、ほかのアカウントでは使ったことがあり、このアカウントでは使ったことのないclaude.aiのコネクター。

## 安全性と特殊なケース

- `ccam ext`は何も変更せず、ネットワークへのリクエストも送りません。読むのはサーバー名とフックの数だけで、MCPの定義にある`env`やヘッダーの値は読みません。サインインの確認では、各アカウントのログイン（macOSではキーチェーン）にあるMCPのサインインの名前を読みますが、トークンは読みません。また、確認の対象は、ほかのアカウントも読み込むサーバーを読み込んでいるアカウントだけです。
- 表示するのはディスク上の状態です。管理設定でブロックされたサーバーも表示され、設定で無効にしたプラグインには`(off)`が付きます。
- プロジェクトのフォルダーで実行すると、そのプロジェクトの`.claude`フォルダーと`.mcp.json`も対象になります。

## 関連項目

- [アカウント間の共有](/features/share)
- [共有MCPサーバー](/features/mcp)
- [点検と修復](/features/doctor)
