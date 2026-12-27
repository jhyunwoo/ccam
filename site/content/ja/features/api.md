---
title: "APIキーのアカウント"
description: "ccam add --apiは、AnthropicのAPIやゲートウェイ用のAPIキーのアカウントを追加します。キーは起動時に変数かコマンドから読み、保存しません。"
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

APIキーのアカウントは、Claudeのサブスクリプションのログインではなく、APIキーでClaude Codeを起動します。キーはAnthropicのAPI用でも、LiteLLMやOpenRouterのゲートウェイのように同じMessages形式に対応した任意のエンドポイント用でもかまいません。ccamはキーを保存しません。アカウントを起動するたびに、環境変数か、パスワードマネージャーなどのコマンドからキーを読み、そのClaude Codeのプロセスだけに渡します。

## 使い方

```sh
ccam add api --api --key-from env:ANTHROPIC_KEY_WORK
ccam add gw --api --base-url https://llm.example.com --auth bearer \
  --model claude-sonnet-5-5 --key-from 'command:pass show llm/gateway-key'
ccam add mac --api --key-from 'command:security find-generic-password -s anthropic-api -w'
ccam gw -p "summarise the open issues"
ccam list
```

```console
$ ccam list
   #  Name      Shortcut  Email                   Groups   Last used
*  1  personal  -         me@example.com          default  2h ago
   2  gw        -         (API: llm.example.com)  default  -
```

APIキーのアカウントも、ほかのアカウントと同じようにグループに加わり（デフォルトは、設定、`CLAUDE.md`、拡張機能、MCPサーバーを共有する`default`グループです）、ショートカット、`ccam folder`、`ccam ext`でも使えます。

## オプション

| オプション | 効果 | デフォルト |
| --- | --- | --- |
| `--api` | ログインする代わりに、APIキーのアカウントを追加します | オフ |
| `--key-from env:NAME` | 環境変数`NAME`からキーを読みます | |
| `--key-from command:COMMAND` | `COMMAND`を実行し（`sh -c`で実行。Windowsでは入力したとおりに引用符も残して`cmd /d /s /c "…"`の中で実行）、出力の最初の行を使います | |
| `--base-url <url>` | エンドポイント（`ANTHROPIC_BASE_URL`） | AnthropicのAPI |
| `--auth api-key\|bearer` | キーを`ANTHROPIC_API_KEY`（`x-api-key`）として送るか、`ANTHROPIC_AUTH_TOKEN`（`Authorization: Bearer`。ゲートウェイは通常こちらを求めます）として送ります | `api-key` |
| `--model <model>` | モデル（`ANTHROPIC_MODEL`） | Claude Codeのデフォルト |

設定は`config.toml`に保存されます。

```toml
[[profile]]
name = 'gw'
slot = 2

[profile.api]
base_url = 'https://llm.example.com'
key_from = 'command:pass show llm/gateway-key'
auth = 'bearer'
model = 'claude-sonnet-5-5'
```

## しくみ

アカウントを起動するたびに、通常の確認のあと、Claude Codeが起動する前に、次の処理を行います。

1. ccamがキーを読みます。`env:`なら環境変数から、`command:`ならコマンドを30秒のタイムアウト付きで実行して読みます。コマンドはターミナルでパスワードを尋ねてもかまいません。コマンドのエラー出力もターミナルに出ます。キーが空なら、キーをどこから読もうとしたかを示すメッセージを表示して起動を止めます。
2. Claude Codeのサインイン方法や使うプロバイダーを決める変数を、引き継いだ環境からすべて取り除きます。
   - キーとトークン：`ANTHROPIC_API_KEY`、`ANTHROPIC_AUTH_TOKEN`、`CLAUDE_CODE_OAUTH_TOKEN`、`CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`、`CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`
   - エンドポイント：`ANTHROPIC_BASE_URL`、`ANTHROPIC_UNIX_SOCKET`、`ANTHROPIC_MODEL`
   - プロバイダーの切り替え：`CLAUDE_CODE_USE_BEDROCK`、`CLAUDE_CODE_USE_VERTEX`、`CLAUDE_CODE_USE_FOUNDRY`、`CLAUDE_CODE_USE_ANTHROPIC_AWS`、`CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`、`CLAUDE_CODE_USE_MANTLE`、`CLAUDE_CODE_USE_GATEWAY`

   これにより、ほかの用途でシェルに設定したキーがこのアカウントに届くことはなく、サブスクリプションのログインがこのアカウントのキーより優先されることもありません。
3. 指定があれば`ANTHROPIC_BASE_URL`と`ANTHROPIC_MODEL`を設定し、キーを`ANTHROPIC_API_KEY`か`ANTHROPIC_AUTH_TOKEN`として設定します。

サブスクリプションのログインを使うアカウントは、これまでどおり、引き継いだ環境をそのまま使います。対話型のセッションでは、環境にあるキーを使うかどうかを、Claude Codeが一度尋ねることがあります。

## setup-tokenのアカウント

`claude setup-token`は、Claudeのサブスクリプション用の長期間有効なトークンを出力します。ブラウザーでログインできないコンピューター向けです。ccamは、このトークンでアカウントを起動できます。

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

APIキーと同じく、ccamはトークンを保存しません。起動のたびに読み取り、同じ変数を取り除いたうえで、そのClaude Codeに`CLAUDE_CODE_OAUTH_TOKEN`として渡します。

- 使用量エンドポイントは、このトークンには応答しません。`ccam usage`は、Claude Codeがステータスラインや上限のときに報告した内容を表示し、それまでは`usage not known yet`と表示します。
- 自動選択の対象になるのは、5時間の使用量がわかっているアカウントだけで、しかも`--cross-org`か`cross_org = true`を指定した場合に限ります。ccamはトークンがだれの契約のものかわからないためです。`auto_switch`は、このアカウントへもこのアカウントからも、セッションを移しません。

## 安全性と特殊なケース

- キーが`config.toml`、キャッシュ、ログに書き込まれることはなく、`ccam --dry-run gw`もキーを読みません。ドライランでは`command:`のソースは実行されません。代わりにドライランは、エンドポイント、モデル、キーの取得元を表示します。

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  起動時に取り除く変数が環境から引き継がれていれば、先頭に`env -u <name>`として表示されます。`env:`のソースの変数が空なら、ドライランも起動と同じように失敗します。
- `ccam add --api`は`env:`のソースをその場で確認し、変数が空なら警告します。`command:`のソースは起動するまで実行されません。
- APIキーのアカウントにはログインがないので、`ccam login`と`ccam logout`は受け付けません。`ccam doctor`はエンドポイントとキーのソースを表示し、`env:`の変数が空なら警告します。
- `ccam usage`では、このアカウントに`no limits (API)`と表示されます。APIキーには比べるべき5時間や週間の上限がないので、`ccam next --auto`、`--fallback`、`ccam pick`はサブスクリプションのアカウントの中からだけ選びます。
- `env`ブロックや`apiKeyHelper`を含む共有の`settings.json`は、APIキーのアカウントも含め、グループのすべてのアカウントに適用されます。プロバイダーの設定は共有の設定に入れないか、APIキーのアカウントを、`settings`を共有しないグループに入れてください。
- キーやトークンはそのアカウントの中だけで使われます。このアカウントのセッションの中からほかのアカウントを起動しても、ccamはそれを渡しません。

## 関連項目

- [アカウントの追加](/features/accounts)
- [アカウントの切り替え](/features/launch)
- [コマンドリファレンス](/docs/commands)
