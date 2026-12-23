---
title: "アカウントの自動切り替え"
description: "auto_switchを有効にすると、使用量の上限で止まったClaude Codeのセッションを、ccamが余裕のある別のアカウントに移し、そこで会話を続けます。"
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

`auto_switch = true`にすると（LinuxとmacOS）、Claude Codeがセッションを使用量の上限で止めたときに、ccamがそのセッションを自動で別のアカウントに移し、コマンドを入力しなくても会話がそのまま続きます。デフォルトでは無効で、実験的な機能です。有効にすると、利用しているプランの規約に違反するおそれがあります（[後述](#anthropic-s-terms)）。無効のままなら、`ccam next --continue`か`/ccam:switch`で自分で切り替えます（[上限に達したときの続け方](/features/next)）。

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**TeamとEnterpriseのシート。** TeamやEnterpriseのシートでは、`auto_switch`は作業を同じ組織の別のシートに移します。これはAnthropicの規約に違反するおそれがあります。この機能に頼る前に[よくある質問](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)を読み、所属する組織とAnthropicに確認してください。

## 有効にする

1. すべてのアカウントで[ccamプラグイン](/docs/install#claude-code-plugin)を有効にし、Claude Code 2.1.214以降を使います。このバージョン以降のClaude Codeは、自分のプロセスID（`CLAUDE_PID`）をプラグインのフックに渡します。
2. [ダッシュボード](/features/dashboard)でSettingsタブを開き、`auto_switch`を選んで`Enter`を押して確認するか、自分で`config.toml`の先頭、最初の`[[group]]`、`[[profile]]`、`[[folder]]`より上に設定を追加します。

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. 新しいセッションをccam経由で起動します（`ccam <name>`、ショートカット、ダッシュボードのどれでもかまいません）。`auto_switch`を有効にすると[リレー](/features/next#relay)も有効になるので、ccamは自分をClaude Codeに置き換えず、対話型のセッションそれぞれと並行して動き続けます。その分、セッションごとに待機するccamのプロセスが1つ増えます。
4. `ccam doctor`を実行します。`auto_switch`が有効な間は、ccamプラグインのないアカウントと、2.1.214より古いClaude Codeについて警告し、シートについてはAnthropicのシートに関する規則を改めて示します（[点検項目](/features/doctor)）。

Windowsではこの設定は無視され、`ccam doctor`がそのことを知らせます。Windowsでも、`relay = true`なら`/ccam:switch`と`/exit`で会話を別のアカウントに移せます。

## 上限に達したときの動き

1. Claude Codeが使用量の上限でターンを止めます。プラグインのフックが余裕のある別のアカウントを選び、Claude Codeを終了させます。
2. セッションと並行して動いているccamが、デスクトップ通知に対応したターミナルで`ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`のような通知を表示します。
3. ccamが上の出力例の1行目を表示し、選んだアカウントでそのセッションの`ccam next --continue`を実行します。このコマンドが残りの2行を表示し、リレーと同じように、セッションのオプション、権限モード、effortレベル、エージェントを引き継いでClaude Codeを起動します。
4. 新しいセッションは、決まったメッセージから始まります。移動のときにccamがユーザーに代わって送るメッセージは、これだけです（`/ccam:switch`のあとの移動では何も送りません）。

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

サブエージェントが上限に達した場合は、サブエージェント、ワークフロー、バックグラウンドのコマンドが古いセッションと一緒に止まっているため、メッセージは次のものになります。

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

新しいアカウントも上限に達したら、そこでも同じことが起こります。上限の記録があるので、リセット前のアカウントに戻ることはありません。すべてのアカウントがいっぱいになったら、セッションは最後のアカウントにとどまります。

始まった移動を止めるには、Claude Codeが終了するまでの間にCtrl+Cを押します。``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``と表示されます。

## セッションを移す条件

ccamがセッションを移すのは、次の条件をすべて満たすときだけです。

1. ccamが[`--no-auto-switch`](#keep-one-session-on-its-account)なしでターミナルにそのセッションを起動し、並行して動き続けていること。`auto_switch`を有効にしたあとに起動した対話型のセッションなら、この条件を満たします。有効にする前に起動したセッションや、古いccamで起動したセッションには、``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.``で終わる通知が表示されます。無人のセッション（`-p`での実行とバックグラウンドセッション）、`claude remote-control`、ccamを使わずに起動したClaude Codeは移しません。
2. そのアカウントでccamプラグインが有効になっていて、Claude Code 2.1.214以降を使っていること。
3. Claude Codeが、拒否されたリクエストをリセット時刻と一緒に会話に書き込んでいること。対象は、そのアカウントの5時間、週間、Opus、Sonnet、Fableの上限です。
   - Fableのモデルが週間の割り当てを使い切ると、Claude Codeは`You've hit your Fable limit`または`You're out of usage credits`と表示し、拒否されたリクエストにはFableの週間の枠が記されます。これがFableの上限で、移動先のアカウントには、そのアカウント自身のFableの週間の枠に余裕が必要です。
   - 支出の上限、ほかのリクエストでの使用量クレジットの枯渇、組織が設定した停止、サーバーのスロットリング、APIキーのレート制限では、セッションを移しません。
   - サブエージェントやワークフローのエージェントが達した上限も対象です。メインの会話がそのエージェントを待っているだけでもかまいません。その上限がOpus、Sonnet、Fableの週間の上限なら、会話そのものがそのモデルで動いているときだけセッションを移します。
4. ccamがそのアカウントのプランを知っていること。プランは`.claude.json`か、`ccam login`が記録した内容からわかります。わからない場合、通知は`ccam does not know personal's plan, so auto_switch leaves this session.`で終わります。
5. セッションがRemote Controlに接続されていないこと。別のアカウントに移ると、操作に使っているアプリに再接続されないため、セッションはそのまま残り、通知がそのことを知らせます。
6. 上限のリセットが今から15分より先であること。待ち時間がそれより短ければ、ccamはセッションをClaude Codeに任せます（`ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`）。
7. 上限に達してから、プロンプトを入力していないこと。
8. 別のアカウントに余裕があること（[後述](#which-account-it-moves-to)）。

## 移動先のアカウント

ccamは[`ccam next --auto`](/docs/account-selection#choosing-by-usage)と同じように、`auto_max_usage`、`auto_strategy`、会話のモデルを考慮して、移動元と同じ種類のアカウントの中から選びます。同じ種類とは、同じTeamまたはEnterpriseの組織の別のシートか、別の個人プラン（ProまたはMax）です。ここでは`cross_org`と`--cross-org`は適用されません。さらに移動先のアカウントには、Claude Codeが更新できるログインでログインしていること、ccamがプランを知っていること、使用量クレジットが無効であること、Claude Codeでこのフォルダーを信頼済みであることが必要です。会話がエージェントとして動いている場合は、そのエージェントを共有していることも必要です。すべての条件は、[ccamがアカウントを選ぶしくみ](/docs/account-selection#when-auto-switch-chooses)に一覧があります。

[上限の記録](/features/usage#the-limit-record)がある枠はいっぱいとみなし、直近2分以内にほかのセッションの移動先になったアカウントは、ほかのアカウントのあとに回します。

## 何も移さない場合

ほかのアカウントに余裕がなければ、何も移しません。Claude Codeがいつもどおり上限に対処し、セッション内で待つか選択肢を示します。通知は、どのアカウントが最初に空くかを伝えます。たとえば`ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.`のように表示されます。シートの場合は`None of your other accounts in Acme has room now`となります。

余裕のあるアカウントがあっても、前のセクションの後半に挙げた条件ですべて対象から外れた場合は、通知がそのアカウントと理由を示します。

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

フックは、会話がエージェントとして動いていることを、`agent`設定か、Claude Codeが会話にときどき（およびセッションの終了時に）書き込むエージェント名の行から知ります。今のところセッションの`--agent`にしかエージェントが示されておらず、選んだアカウントがエージェントを共有していない場合、`ccam next --continue`は何も起動せずにメモを残します。このとき2つ目のデスクトップ通知が``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.``と知らせ、標準エラー出力のエラーには``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``が付け加えられます。

## 1つのセッションを同じアカウントに残す

セッションを移すとClaude Codeが再起動し、その時点で実行中のエージェントとワークフローは止まります。長時間のセキュリティスキャンのように、1つのアカウントの1つのセッションで続ける必要がある作業は、`--no-auto-switch`を付けてセッションを起動してください。

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

このオプションはアカウント名より前に置くため、`ccwork`などのショートカットには付けられません。代わりに`ccam --no-auto-switch work`を使ってください。効果はそのセッションだけで、ほかのセッションでは`auto_switch`が有効なままです。すでに実行中のセッションには追加できません。`/exit`と入力してから、2つ目のコマンドで会話を再開してください。

使用量の上限に達してもセッションはそのまま残り、通知がそのことを知らせます：`ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.`。その後の上限への対応はClaude Code自身が行います。バージョン2.1.234以降はセッション内で待機し、5時間の上限がリセットされたあとに続行します。ただし、セッションがRemote Controlに接続されている場合は、リセット後にプロンプトを送ってください。ccamは通常どおり上限を記録するので、それまで自動での選択はこのアカウントを飛ばします。

`/ccam:switch`や`ccam next --continue`で会話を自分で移すことは引き続きできます。`/ccam:switch`のあと、リレーは新しいアカウントでも`--no-auto-switch`を付けてセッションを起動します。`ccam next --continue`は付けずに起動します。`--no-auto-switch`と`--fallback`は併用できません。

## 移動のコスト

- Claude Codeが再起動するので、数秒かかります。
- Claudeが起動したバックグラウンドのシェル、開発サーバー、エージェントは、古いセッションと一緒に止まります。
- 新しいアカウントは、[`ccam next --continue`](/features/next#continue)と同じく最初の応答で会話全体を読み直します。ccamはその会話の大きさを表示します。移動で[`--brief`](/features/next#brief)を使うことはありません。

## 行わないこと

`auto_switch`は、Claude Codeが上限を報告する前に切り替えることはありません。バックグラウンドで使用量を監視することも、ログインをコピー、更新、受け渡しすることもありません。

## Anthropicの規約

TeamやEnterpriseのシートでは、`auto_switch`は作業を同じ組織の別のシートに移します。Anthropicのヘルプセンターには、「Each seat on a Team plan is assigned to one named individual, and only that person may use it」（Teamプランの各シートは特定の個人に割り当てられ、その本人しか使えません）、「Users can't route their work through another user's account to use that user's remaining usage」（ほかのユーザーのアカウントを経由して作業し、そのユーザーの残りの使用量を使うことはできません）と書かれています（[Teamプラン](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129)。[Enterpriseプラン](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)についても同様です）。

個人プラン（Pro、Max）について、自分のアカウント同士が上限に達したときに自動で引き継ぎ合ってよいかどうかは、Anthropicの規約に書かれていません。[消費者向け利用規約](https://www.anthropic.com/legal/consumer-terms)は、Anthropicが明示的に許可した場合を除き、「through automated or non-human means, whether through a bot, script, or otherwise」（ボット、スクリプト、その他の方法による、自動化された手段や人間以外の手段で）サービスにアクセスすることを禁じています。そして移動の際には、上に示した決まったメッセージのどちらかが、ユーザーに代わって送られます。2026年11月12日から施行されている[利用ポリシー](https://www.anthropic.com/legal/aup)は、禁止事項の1つとして「Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products」（当社の製品に設けられた機能、制限、ガードレールを意図的に回避または妨害すること）を挙げています。

ccamは、`auto_switch`がこれらの規約に沿っているとは主張しません。有効にするかどうかはご自身の判断であり、そのリスクもご自身が負います。Anthropicは、規約に違反していると判断した場合、アカウントや、TeamまたはEnterpriseの組織のアクセスを停止することがあります。

## 関連項目

- [上限に達したときの続け方](/features/next)
- [ccamがアカウントを選ぶしくみ](/docs/account-selection)
- [すべてのアカウントの使用量](/features/usage)
- [点検と修復](/features/doctor)
