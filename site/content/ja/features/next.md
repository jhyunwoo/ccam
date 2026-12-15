---
title: "上限に達したときの続け方"
description: "アカウントが使用量の上限に達したら、ccam next --continueで会話を別のアカウントに移せます。/ccam:switchでも引き継げ、-pのジョブは--fallbackで再実行します。"
updated: 2026-12-15
order: 4
translation: machine
sourceHash: "35e434494015"
---

使用量の上限でClaude Codeが止まったら、リセットを待つこともできますが、手持ちの別のアカウントですぐに作業を続けることもできます。ccamには続ける方法が4つあります。

- `ccam next --continue`は、このフォルダーの最後の会話を別のアカウントで開きます。2つのアカウントが履歴を共有しているかどうかは関係ありません（[後述](#continue)）。オプションなしの`ccam next`は、次のアカウントで新しいセッションを開きます。
- Claude Codeの中では、[ccamプラグイン](#inside-claude-code)が、上限でセッションが止まったことを知らせます。`/ccam:switch`で会話を引き渡すこともできます。
- [アカウントの自動切り替え](/features/auto-switch)を有効にすると（LinuxとmacOS）、Claude Codeが上限で止めた対話型のセッションを、ccamが自動で別のアカウントに移します。
- `claude -p`を実行するスクリプトでは、`ccam --fallback`が別のアカウントで同じコマンドを実行し直します（[後述](#run-again-at-the-limit)）。

## 使い方

### 次のアカウントに切り替える

```sh
ccam next
```

`ccam next`は、次のアカウントでClaude Codeの新しいセッションを起動します。次のアカウントとは、最後に使ったアカウントから番号順に数えて次にある、ログイン済みのアカウントです。`use_priority = true`のときは、番号順ではなく[優先順位](/docs/account-selection#priority)順に数えます。ccamは切り替えを`→ <from> → <to>`の形で標準エラー出力に表示してから、`ccam <name>`と同じ方法で新しいアカウントでClaude Codeを起動します。`<from>`は最後に使ったアカウントで、`--continue`を付けた場合は会話が属するアカウントです。

**TeamとEnterpriseのシート。** アカウントの自動選択（`ccam next`、`--fallback`、`ccam pick`、`ccam agent`、ダッシュボードの`n`、有効にした場合の[`auto_switch`](/features/auto-switch)）は、同じClaude TeamまたはEnterpriseの組織に属するシートの間でも切り替えます。これはAnthropicの規約に違反するおそれがあります。この機能に頼る前に[よくある質問](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)を読み、所属する組織とAnthropicに確認してください。

### 最も余裕があるアカウントを選ぶ

```sh
ccam next --auto
ccam next --auto --max-usage 80
ccam next --auto --strategy balance
```

`--auto`は、`ccam usage`と同じようにすべてのアカウントの使用量を一度に問い合わせ、100%のアカウントを除いて、ログイン済みで最も余裕があるアカウントを選びます（[選び方](/docs/account-selection#choosing-by-usage)）。このとき`→`の行には選んだ理由も表示されます。アカウントの順位付けは、次の2つのオプションで変えられます。

- `--max-usage <1-100>`：使用量がこの値未満のアカウントを優先し、それ以外のアカウントは、この値未満のアカウントが1つもないときにだけ選びます。指定しなければ`config.toml`の`auto_max_usage`が使われ、それもなければ100です。
- `--strategy headroom|expiring|expiring-weekly|balance`：`headroom`は、5時間の使用量が最小値から3ポイント以内のアカウントのうち、週間の使用量が最も少ないものを選びます。`expiring`は5時間の枠のリセットが最も早いアカウントを、`expiring-weekly`は週間の枠のリセットが最も早いアカウントを、`balance`は1日あたりの週間の残り枠が最も多いアカウントを選びます（[戦略](/docs/account-selection#choosing-by-usage)）。指定しなければ`auto_strategy`が使われ、それもなければ`headroom`です。

```sh
ccam next --auto --cross-org
ccam next --auto --wait
```

- `--cross-org`：別の組織のアカウントも選択肢に入れます。指定しなければ、`cross_org = true`でない限り、切り替え元のアカウントと同じ組織の中から選びます（[組織](/docs/account-selection#staying-in-one-organization)）。
- `--wait[=<duration>]`：余裕のあるアカウントがないとき、終了コード75で終了する代わりに、いずれかのアカウントがリセットされるまで待ちます。待つのは最長5時間、または指定した時間（`--wait=2h`）です。値は`=`のあとに書きます。`--wait 2h`と書くと、`--wait takes its value after '=': --wait=2h`というヒントを表示して受け付けません（[詳細](/docs/account-selection#when-no-account-has-room)）。

この4つのオプションは、`--auto`と一緒のときだけ使えます。

### 会話を続ける

```sh
ccam next --continue
ccam next -c --auto
ccam next -c --brief
```

`--continue`（`-c`）は、新しいセッションの代わりに、このフォルダーの最後の会話を新しいアカウントで開きます。2つのアカウントが履歴を共有しているかどうかは関係ありません。`--auto`と組み合わせると、最も余裕があるアカウントに会話が移ります。ccamが会話を見つけて引き継ぐしくみは、後述の[`--continue`](#continue)で説明します。

`--brief`は`--continue`と一緒のときだけ使えます。会話全体を再開する代わりに、ccamが前の会話について書いた要約をもとに、新しいアカウントで新しい会話を始めます。そのため、新しいアカウントが会話全体を読み直す必要はありません（[`--brief`](#brief)）。

### Claude Codeにオプションを渡す

```sh
ccam next -c --auto --dsp
ccam next -c --auto -- --model opus
```

`--dsp`を付けると、Claude Codeを`--dangerously-skip-permissions`付きで起動します。このオプションを`--`のあとに置いたときと同じです。名前のあとに書いたものをすべてそのまま渡す`ccam <name>`と違い、`ccam next`は引数を自分で読みます。そのため、`--model`のようなClaude Codeのほかのオプションは`--`のあとに置きます。ccamはそれらをそのまま`claude`に渡し、`--continue`のときは`--resume`の引数をその前に置きます。`--`がないと、ccamは`ccam: unknown flag: --model`と表示して止まります。

### 選ばれるアカウントを事前に確認する

```sh
ccam --dry-run next --auto
```

`--dry-run`は、`→ <from> → <to>`と、ccamが実行するはずのコマンドラインを表示します。Claude Codeは起動せず、起動の記録も残さないので、順番は進みません。`--continue`も付けると、どの会話を続けるかも表示します。

```console
$ ccam --dry-run next --auto --continue
→ personal → work (12% of its 5 hours used, the least)
  continuing "Fix the flaky tests" (about 182k tokens); work does not share personal's history, so Claude Code copies it into work
CLAUDE_CONFIG_DIR=/home/you/.local/share/ccam/profiles/work CCAM_PROFILE=work /usr/local/bin/claude --resume /home/you/.local/share/ccam/profiles/personal/projects/-home-you-code-app/4f1c….jsonl --fork-session
```

## しくみ

ccam経由で起動するたびに、その時刻が`~/.local/state/ccam/last-used/<name>`に書き込まれます。`ccam next`はこれらのファイルを読んで、最後に使ったアカウントを判断します。

1. 使えるログインがあるアカウントを一覧にします。使えるログインとは、`.credentials.json`（macOSではキーチェーン）にあるClaudeのログインで、期限が完全には切れておらず、Claude Codeに消去されてもいないものです。APIキーを使うアカウントにはプランの上限がないので、選ばれることはありません。
2. `--auto`がなければ、順番に回します。最後に使ったアカウントの次から番号順に見て、最初に見つかったログイン済みのアカウントを選びます。`use_priority = true`のときは優先順位の順に、同じ優先順位なら番号順に見ます。`--continue`のときは会話があるアカウントを起点にし、`cross_org = true`でない限り、そのアカウントと同じ組織の中から選びます。
3. `--auto`のときは、`ccam usage`と同じようにすべてのアカウントの使用量を一度に問い合わせ、最も余裕があるアカウントを選びます。`use_priority = true`のときは、余裕のあるアカウントのうち優先順位の番号が最も小さいものだけが候補になります。100%のアカウント、別の組織のアカウント（`--cross-org`がない場合）、同じClaudeアカウントにログインしているフォルダーは除外します。
4. 選んだアカウントを、`ccam <name>`とまったく同じ方法で起動します。アカウントのリンクを確認し、MCPの共有を適用し、セッションを登録してから、自分自身をClaude Codeに置き換えます（[アカウントの切り替え](/features/launch)）。

2つの選び方の手順、選び方を変える設定（`auto_max_usage`、`auto_strategy`、`cross_org`、`use_priority`）、余裕のあるアカウントがないときの動作（終了コード75で終了するか、`--wait`なら最初のリセットを待つ）は、[ccamがアカウントを選ぶしくみ](/docs/account-selection)で詳しく説明しています。

### --continue

1. すべてのアカウントから、このフォルダーの最後の会話を探します。対象は`projects/<folder>/`にある`<session>.jsonl`ファイルで、その中から最も新しいプロンプトか応答を含むものを選びます（フォルダー名は、リンクを解決した作業フォルダーのパスで、英字と数字以外の文字をすべて`-`に置き換えたものです。Claude Codeの命名と同じです）。`/mcp`、`/usage`、`/status`を実行しただけのセッションや空のファイルのように、プロンプトも応答もないセッションは飛ばします。セッションがメモ（使用量の上限か`/ccam:switch`によるもの。後述）を残していて、メモを残してから2分より後にプロンプトや応答がある会話がなければ、メモを残したそのセッション自体を使います。`/exit`のときにClaude Codeが書き込む行は数えません。
2. 会話が属するアカウントが切り替え元になり、新しいアカウントは上の手順で選びます。`cross_org = true`の場合と、`--auto`に`--cross-org`を付けた場合を除き、同じ組織の中から選びます。複数のアカウントがその履歴を共有している場合、会話は、`.claude.json`でその会話を最後に実行したと記録されているアカウント（`lastSessionId`）に属し、そうしたアカウントがなければ最後に使ったアカウントに属します。
3. 新しいアカウントがその履歴を共有している（同じグループのフォルダーを使っている）場合は、`claude --resume <session id>`でその会話そのものを開きます（`--continue`だと、フォルダーで最も新しい会話が開いてしまいます）。
4. 共有していなければ、`claude --resume <the conversation's file> --fork-session`を起動します。Claude Codeは会話全体を新しいセッションIDで新しいアカウント自身の履歴にコピーし、元の会話はそのまま残ります。以後は、新しいアカウントの`--continue`でもその会話が見つかります。
5. `--`のあとで`--agent`を指定しない限り、ccamは会話が使っているエージェントも引き継ぎます。引き継ぐのは、フォルダーの`.claude/settings.local.json`か`.claude/settings.json`、またはアカウントの`settings.json`にある`agent`設定で、それもなければ会話の最後の`agent-setting`行に書かれたエージェントです。Claude Codeは会話をコピーするとき（手順4）にエージェントを復元しないので、そのままではデフォルトのエージェントとして、すべてのツールを使える状態で会話を続けてしまいます。新しいアカウントが古いアカウントのエージェント、プラグイン、設定を共有していない（グループで同じ`agents`フォルダー、`plugins`フォルダー、`settings.json`を使っていない）場合は、移動についての行のあとに`work does not share personal's agents, plugins and settings, so it may not have agent "reviewer" or may define it differently: the conversation may go on without that agent's tool limits`という行を加えます。

ccamは会話の大きさも表示します。新しいアカウントは、最初の応答で会話全体を読み直すからです。プロンプトキャッシュは組織の間で共有されず、個人プランはそれぞれが独立した組織なので、2つのアカウントの組織が違う場合は`prompt caches are not shared between organizations, so the first reply reads it all again`と付け加えます。古いアカウントがサインインしているMCPサーバーに新しいアカウントがサインインしていなければ、そのサーバーの名前を示します（`work is not signed in to MCP servers that personal is signed in to: linear (sign in with /mcp there; sign-ins are not shared)`）。グループで`history`を共有すればコピーは不要になり、会話は1つのままで、`/rewind`がコードを復元するためのチェックポイント（`file-history/`）も共有されます。

### --brief

`--continue`は会話全体を再開するので、新しいアカウントは最初の応答で会話全体を読み直します。`ccam next --continue --brief`は代わりに、ccamがモデルを使わずに書いた前の会話の要約をもとに、新しい会話を始めます。

```console
$ ccam next --auto --continue --brief
→ personal → work (12% of its 5 hours used, the least)
  starting a new conversation with ccam's summary of "Fix the flaky tests" instead of resuming it (about 182k tokens)
  summary (6k characters): /home/you/.local/state/ccam/brief/4f1c….md
```

要約には次の内容が、この順番で入ります（書くことがある項目だけです）。

1. 会話のタイトル
2. 会話記録のパス（Claudeが細部を確認したいときに検索するため）
3. 最初の依頼（依頼が4つより多かった場合）
4. Claude Codeが最後に会話を圧縮したときに書いた要約
5. 最後の4つの依頼（`!`コマンドとスラッシュコマンドは入力したとおり）
6. Claudeの最後の応答
7. ToDoリスト
8. Claudeが最後に変更した10個のファイル
9. フォルダーの`git status --short --branch`（最大800文字）

ToDoリストに残すのは最大10項目です。まず完了した項目を、次に最も先のステップを省くので、現在のステップとその次のステップは残ります。長い部分は中ほどを切り詰め、要約全体を16,000文字未満に収めます。

ccamは要約を、ほかのユーザーには読めないファイル`~/.local/state/ccam/brief/<session>.md`として保存し、次に`--brief`を使ったときに7日より古い要約を削除します。Claude Codeは`Read @"<the summary>", the summary ccam wrote of my earlier Claude Code conversation, which is not loaded here. Then reply with one or two sentences on where the work stands, and wait for my next message.`という1つのプロンプトで始まり、そこでメンションしたファイルを添付します。`--`のあとにプロンプトを指定すると、それが最後の文の代わりになり（`Then: <your prompt>`）、`--`のあとのほかのオプションは、プロンプトの次に置かれます。

Claude Codeは、メンションを`"`で終わりとみなし、`#`で切ってしまいます。そのため、要約のパスにどちらかが含まれる場合は、作業フォルダーからの相対パスでメンションします。その相対パスにも含まれる場合は、プロンプトでファイル名を示し、ClaudeがReadツールで読み込みます。ファイルが作業フォルダーの外にあるので、このときは読み込みの前に確認が入ります（Manualモードの`-p`実行では、Claude Codeが読み込みを拒否し、Claudeは要約なしで続けます）。

`ccam --dry-run next --continue --brief`は要約を表示するだけで、何も保存しません。元の会話はそのまま残り、新しい会話は要約に書かれたことしか知りません。ここまでの経緯の細部よりもタスクそのものが大事なときに、`--brief`を使ってください。`--continue`がなければ、ccamは`--brief works with --continue`と表示して止まります。会話を読めないときや、要約できる内容が会話に見つからないときも止まり、`--brief`を付けない`ccam next --continue`なら会話全体を再開できると案内します。[リレー](#relay)と[`auto_switch`](#auto-switch)は、常に会話全体を再開します。Claude Code自身の`--brief`オプションは、ほかのオプションと同じく`--`のあとに置きます。

## Claude Codeの中で

[ccamプラグイン](/docs/install#claude-code-plugin)は、2つのフックを追加します（Claude Code 2.1.78以降）。

- ターンが使用量の上限で止まると、会話をメモに残し、デスクトップ通知に対応したターミナル（iTerm2、WezTerm、Windows Terminal、kitty、Ghostty）で``ccam: work hit its 5-hour limit (resets 3:45pm). `ccam next --continue` continues the conversation on another account.``という通知を表示します。

  このフックは、Claude Codeが使用量の上限とみなすメッセージをすべて認識します。5時間、週間、通常、モデルごとの上限（`You've hit your session limit`、`You've hit your limit`、モデルの割り当てについての`You've reached your …`）、使用量クレジットと支出の上限、そして組織によるアカウントの停止です。

  Claude Codeが拒否されたリクエストを会話に書き込んでいる場合、フックはいっぱいになった枠もリセットまで記録します（[上限の記録](/features/usage#the-limit-record)）。ただし、組織が設定した停止は管理者がいつでも解除できるので記録しません。サーバー側の短いスロットリングやAPIキーのレート制限は使用量の上限ではないので、何もしません。無人のセッション（`-p`での実行とバックグラウンドセッション）も同様です。サブエージェントやワークフローのエージェントが使用量の上限で止まった場合は、メインの会話がそれを待っているだけでも、そのセッションの停止として扱います。Claude Codeはその拒否されたリクエストを、セッションの`subagents`フォルダーにあるエージェント自身のファイルに書き込み、フックはそこから読み取ります。複数のエージェントが同時に止まっても、セッションに残るメモと通知は1つずつです。

  Claude Code 2.1.234以降は、5時間の枠がリセットされるまでセッション内で待ち、そのあと自動で続行します。通知を見て、待つ代わりに切り替えることもできます。[`auto_switch`](/features/auto-switch)を有効にしていれば（LinuxとmacOS）、ほかのアカウントに余裕があるときにccamが代わりに切り替えます。引き継げるアカウントがない場合、つまり同じTeamまたはEnterpriseの組織に属するアカウントがほかにないか、ほかに個人プランのアカウントがない場合（`cross_org`を有効にしていれば、ほかのどのClaudeアカウントでも引き継げます）、通知は代わりに`You have no other personal plans, so ccam cannot move this conversation.`または`You have no other accounts in Acme, so ccam cannot move this conversation.`で終わります。
- `/ccam:switch [account]`は会話をメモに残し、リクエストを送る前にターンを終えます。`/exit`と入力してから`ccam next --continue`を実行すると、指定したアカウント（指定がなければ次のアカウント）で会話を続けられます。まだ会話がないセッションでは、続けるものがないと表示します。このコマンドが実行されるのは、自分で入力したときだけです。プラグイン0.3.2以降、Claudeは`/ccam:switch`を実行できず、Claudeがスケジュールしたジョブ（CronCreate、ScheduleWakeup、`.claude/scheduled_tasks.json`）からは、ただのテキストとしてClaudeに渡されます。

  指定したアカウントが会話の組織の外にある場合（別のTeamやEnterpriseの組織のシート、シートから個人プランへの移動やその逆、どちらかがAPIキーのアカウントの場合）は、`cross_org`の設定にかかわらず、`ccam next --continue`がまず確認します（`ccam: /ccam:switch named home, a personal plan, but this conversation is on work, a Claude Team seat in Acme. Move it to home? [y/N]`）。アカウントを指定せずにccamが自分で選んだ場合も、`cross_org = true`で別の組織のアカウントが選ばれたときは、移す前に同じように確認します（`ccam: the account picked for /ccam:switch is home, a personal plan, …`）。会話が移るのは`y`か`yes`と答えたときだけです。LinuxとmacOSでは、質問の前に入力されたキーは先に捨てます。それ以外の答えの場合や、確認に使えるターミナルがない場合は、会話もメモもそのまま残ります（``the conversation stays on work, a Claude Team seat in Acme: it moves to home, a personal plan, only when you answer yes on a terminal. `ccam next --continue` asks again, and `ccam work --resume <session id>` continues it as work``）。ccamが自分で選んでいた場合は、次の`ccam next --continue`がもう一度選び直します。自動で選ぶ場合と同じく、組織を判別できないアカウントは、どの組織のアカウントとも組み合わせられます。

メモはセッションごとに1つのファイルとして`~/.local/state/ccam/handoff/<account>/<session>.json`に保存されるので、同じアカウントの2つのセッションが互いのメモを上書きすることはありません。メモは12時間保持され、次のセッションを起動する直前に1回だけ使われます。起動に失敗した場合は、次の試行のために残ります。メモはセッションを始めたフォルダーに属し、Claude Codeのシェルで`cd`したあとも変わりません。`ccam rename`はメモの中の名前を更新します。メモにあるアカウントがその後削除されていた場合は、ccamがそのことを伝え、通常どおりアカウントを選びます。

### リレー

`config.toml`の先頭に`relay = true`を書くと、ccamは自分をClaude Codeに置き換えずに、対話型のセッションと並行して動き続けます。そして`/ccam:switch`のあと、そのセッションの会話を自動で続けます（別のセッションが残したメモには反応しません）。フックがClaude Codeを終了させ、ccamがそのセッションのメモを使って`ccam next --continue`を実行するという流れです。アカウントを指定しなかった場合は、会話のモデルも考慮して最も余裕があるアカウントを選びます。`cross_org = true`の設定で、選んだアカウントが別の組織のものになるときは、会話を移す前に上の質問をします。WindowsではフックがClaude Codeを終了させられないので、`/exit`と入力してください。そのあとccamが会話を続けます。会話の組織の外にあるアカウントの場合も、フックはClaude Codeを終了させず、`ccam: type /exit; ccam then asks whether to continue this conversation on home, a personal plan (work is a Claude Team seat in Acme).`と表示します。`/exit`と入力すると、ccamが上の質問をします。リレーではセッションごとに待機するccamのプロセスが1つ必要になるため、デフォルトでは無効です。

リレーで引き継いだセッションには、会話を再開しただけでは戻らないものも引き継がれます。オプション（`--add-dir`、`--mcp-config`、ツールの一覧、`--settings`、`--plugin-dir`、システムプロンプトのオプションなど）、会話の権限モード、セッションのeffortレベル、会話が使っているエージェントです（[`--continue`](#continue)を参照）。`--model`と`--name`は、Claude Code自身が会話から復元します。それ以外のもの（`--worktree`、`--debug`、`--remote-control`、ccamが知らないオプション）は、`ccam: not carried over: …`で名前を示します。切り替えの際に履歴の共有についての質問はせず、切り替え中に入力したものは捨てられます。切り替えでする質問は、別の組織のアカウントに移す前の質問だけです。

リレーが会話を続けるのは、`/ccam:switch`の求めに応じてClaude Codeが終了した場合だけです。先に`/exit`と入力した場合、終了の途中でCtrl+Cを押した場合、ccamがハングアップやほかのシグナルを受け取った場合、ターミナルがなくなった場合は続けません。その場合もメモは残るので、あとで`ccam next --continue`で続けられます。古いバージョンのccamのリレーで始まったセッションや、無人のセッション（`-p`での実行とバックグラウンドセッション）は、フックが終了させず、代わりに`/exit`を案内するメッセージを表示します。`claude remote-control`はリレーなしで動きます。

### `auto_switch`

`config.toml`の先頭に`auto_switch = true`を書くと（LinuxとmacOS）、Claude Codeが対話型のセッションを使用量の上限で止め、同じ種類の別のアカウントに余裕があるときに、ccamが自分でセッションを移します。プラグインのフックがClaude Codeを終了させ、[リレー](#relay)が`/ccam:switch`のあとに行うのと同じ方法で、ccamがそのアカウントで会話を続けます。デフォルトでは無効で、実験的な機能です。有効にすると、[利用しているプランの規約](/features/auto-switch#anthropic-s-terms)に違反するおそれがあります。有効にする方法、セッションを移す条件、移動のコスト、行わないこと、Anthropicの規約の内容は、[アカウントの自動切り替え](/features/auto-switch)で説明しています。

## 上限に達したら再実行する

`ccam next`は、止まった対話型のセッションのためのコマンドです。スクリプトや定期実行ジョブで動かす`claude -p`のような非対話型の実行は、人の操作を待てません。そこで、アカウント名の前に`--fallback`を付けると、ccamが代わりにアカウントを切り替えます。

```sh
ccam --fallback work -p "fix the failing tests" --output-format json
ccam --fallback -p "summarise" < notes.txt
ccam run --fallback work -p "review the diff"
```

2行目のようにアカウント名を省略すると、最初の試行は今のフォルダーのアカウントかデフォルトのアカウントで実行します。`ccam run --fallback work`は`ccam --fallback work`の長い形式です。

```console
$ ccam --fallback personal -p "summarise" < notes.txt
ccam: personal reached its usage limit; running the command again as work
Summary: …
```

1. `--fallback`は`-p`か`--print`と一緒のときだけ使えます。それ以外では、ccamは止まって`ccam next --auto --continue`を案内します。
2. パイプからの標準入力は、最大10MiBまで1回だけ読み込み、すべての試行に渡します。Claude Codeと同じく、ccamは入力が始まるまで最大3秒待ちます（`--input-format stream-json`の場合を除く）。パイプが開いたまま何も送ってこなければ、入力なしで実行し、そのことを標準エラー出力で知らせます。
3. ccamは`exec`ではなく子プロセスとして`claude`を起動し、標準出力は手元に保留して、標準エラー出力は届いたそばから流します。
4. `claude`が0で終了した場合や、上限以外の理由で失敗した場合は、保留した出力と終了コードをそのまま返します。シグナルで終了した実行（終了コードが128より大きいもの）も同じです。停止を求められた実行なので、再実行はしません。
5. 失敗が使用量の上限によるものと判断するのは、Claude Codeのメッセージがそう示しているとき（[フック](#inside-claude-code)が認識する使用量の上限のメッセージのどれかで、`--output-format json`や`stream-json`の出力の中にあるものも含みます）、またはアカウントの使用量で5時間、週間、`--model`のいずれかの枠が100%になっているとき（上限の記録も含みます）です。
6. その場合、その試行の出力は捨て、ログイン済みの別のアカウントで同じコマンドを実行します。試す順番は、まず`--auto`が選ぶアカウント（[選び方](/docs/account-selection#choosing-by-usage)）、次に使用量を問い合わせられないアカウント（番号順。`use_priority = true`のときは優先順位が先）です。100%のアカウントは飛ばし、APIキーでログインしたアカウントは試さず、各アカウントを試すのは最大1回です。
7. 引数に`-c`、`--continue`、`-r`、`--resume`のどれかがあれば、会話を見つけられるように、同じ履歴グループのアカウントだけを試します。
8. `--auto`と同じく、同じ組織のアカウントだけを試します（`cross_org = true`でこの制限は外れます）。

次のアカウントは`--auto`と同じ規則（`auto_max_usage`、`auto_strategy`、`--model`の枠）で選びます。試せるアカウントがなくなると、ccamは最後の試行の出力を表示し、余裕のあるログイン済みのアカウントがないことを伝えて、終了コード75で終了します。アカウント名の前に`--wait`を付けると（`ccam --fallback --wait=2h work -p …`）、代わりにいずれかのアカウントがリセットされるまで待ち、そのあとすべてのアカウントをもう一度試すことがあります。最初に必ず1回は待つので、上限に達したばかりのアカウントですぐに実行し直すことはありません。指定した時間は、1回ごとの待ち時間ではなく、その実行で待つ時間の合計の上限です。スペースで区切って書くと（`--wait 30m`）、`ccam next`と同じヒントを表示して受け付けません。Claude Codeの引数の前に置く`--`は、ほかの起動と同じように使えます（`ccam --fallback work -- -p …`）。`ccam --dry-run --fallback work -p …`は、最初の試行のコマンドを表示します。

[`auto_switch`](/features/auto-switch)を有効にしない限り、対話型のセッションが自動で切り替わることはありません。`ccam statusline install`を実行しておくと、5時間または週間の使用量が90%に達したときに、ステータスラインに`→ ccam next --auto --continue`が追加されます。ただし、自分で設定したステータスラインのコマンドをラップしている場合は追加されません（[すべてのアカウントの使用量](/features/usage)）。

## 安全性と特殊なケース

- ログインしていないアカウントが選ばれることはありません。ほかにログイン済みのアカウントがなければ、オプションなしの`ccam next`は`no logged-in account other than <name>`と表示して止まります。
- `--continue`を付けたのにフォルダーに会話がない場合は、`no account has a conversation in <folder> to continue`と表示されます。
- `--auto`で、組織の規則によって候補のアカウントが1つも残らない場合は、`` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``と表示されます。
- `--auto`で、ログイン済みのアカウントがない場合は`no logged-in account to pick`、すべてのアカウントが上限に達しているか使用量が不明な場合は`` no account with known usage and headroom (see `ccam usage`) ``と表示されます。どちらも終了コード75で終了します。
- `--max-usage`、`--strategy`、`--wait`、`--cross-org`は`--auto`と一緒のときだけ使えます。1〜100の範囲外の値や、不明な戦略は受け付けません。
- フォークでコピーされるのは会話だけで、アカウントのほかの状態はコピーされません。履歴を共有していない限り、元のアカウントの`file-history/`にあるチェックポイントは引き継がれません。
- `--auto`は、`--dry-run`を付けていてもネットワークにリクエストを送ります。読み取るだけで、トークンファイルに書き込むことはありません。
- 選ばれたアカウントは`ccam <name>`と同じ経路で起動するので、同じ確認が行われます。同じ履歴を共有する別のClaude Codeセッションがこのフォルダーですでに動いているときの警告も含まれます。
- `last-used`は、Claude Codeが実際に起動したときにだけ書き込まれます。`--dry-run`ではこれを変更しないので、ドライランで順番が進むことはありません。
- `--fallback`は試行が終わるまで標準出力を保留するので、`--output-format stream-json`のようなストリーミング出力も最後にまとめて届きます。`stream-json`の入力をストリーミングし、応答を待ってから続きを送るクライアントでは、`--fallback`を使えません。最初の試行が上限に達する前に変更したファイルは変更されたまま残り、次の試行はプロンプトを最初からやり直します。

## 関連項目

- [ccamがアカウントを選ぶしくみ](/docs/account-selection)
- [アカウントの自動切り替え](/features/auto-switch)
- [すべてのアカウントの使用量](/features/usage)
- [アカウント間の共有](/features/share)
- [Claude Codeが使用量の上限に達したときの対処法](/guides/usage-limit-workflow)
