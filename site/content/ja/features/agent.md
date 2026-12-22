---
title: "別のアカウントで動くサブエージェント"
description: "ccam agentは、Claude Codeのタスクの一部を手持ちの別のアカウントで実行し、Claudeの応答を返します。1つの長いタスクで、複数のアカウントの使用量を使えます。"
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "9e994d2f3275"
---

Claude Code標準のサブエージェントは、起動元のセッションと同じアカウントで動くので、そのアカウントの使用量を消費します。`ccam agent "<task>"`は、同じフォルダーで、手持ちの別のアカウントを使って`claude -p`でタスクを実行し、Claudeの最後の応答を表示します。Claude Codeのセッションから呼び出すと、別のアカウントの使用量を使うサブエージェントのように働くので、セッション自身のアカウントだけでは使用量が尽きてしまうような長いタスクも続けられます。[herdrやHerdrアプリ](/guides/herdr)の中では、代わりに専用のペインかターミナルで実行でき、その様子を見ながら権限プロンプトに答えられます（[herdrで使う](#in-herdr)）。

## 使い方

Claude Codeは、このコマンドをBashツールで実行します。[ccamプラグイン](/docs/install#claude-code-plugin)をインストールしていれば、「このタスクの各部分に私の別のアカウントを使って」のように普通の言葉で頼むか、同じ内容をCLAUDE.mdに書いておくだけです。プラグインのスキルがClaude Codeに、各エージェントをバックグラウンドで起動すること、それだけで完結するタスクを書くこと、ファイルを編集するエージェントにはそれぞれ専用の担当部分かgit worktreeを割り当てることを指示します。

### エージェントにタスクを渡す

```sh
ccam agent "find why TestParse fails and fix it; reply with what you changed"
ccam agent --json < task.md
```

`ccam agent "<task>"`は、このフォルダーで、別のアカウントを使って`claude -p`でタスクを実行し、終わるまで待ちます。オプションのあとにある語は、つなげて1つのタスクにします。何もなければ、2行目のように標準入力からタスクを読み込みます。Claudeの最後の応答は標準出力に出ます。`ccam:`で始まる行は標準エラー出力に出て、使ったアカウントとセッションを示します。

```console
$ ccam agent "summarize what internal/usage does"
ccam: agent runs as work (12% of its 5 hours used); session 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
internal/usage looks up the 5-hour and weekly usage of every account …
ccam: agent finished as work; follow up with: ccam agent --resume 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

`--json`を付けると、代わりに`{account, session_id, result, is_error, accounts}`を出力します。`accounts`は、そのタスクを実行したすべてのアカウントの一覧です。

終了コードは、claude自身の終了コード（エージェントが最後まで終わったときは`0`）、呼び出し元以外に余裕のあるアカウントがないとき（`--pane`を付けた場合は、余裕のあるアカウントが1つもないとき）は`75`（`EX_TEMPFAIL`）、エージェントがさらに別のエージェントを起動しようとしたときなど、そのほかのエラーでは`1`です。

**TeamとEnterpriseのシート。** `ccam agent`はアカウントを自分で選びます。1つのClaude TeamまたはEnterpriseの組織の中では、タスクを別のシートで実行します。これはAnthropicの規約に違反するおそれがあります。この機能に頼る前に[よくある質問](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)を読み、所属する組織とAnthropicに確認してください。

### モデルを選ぶ

```sh
ccam agent --model opus -- "-v breaks the parser: find out why"
```

`--model`は、エージェントが使うモデルを指定します。指定すると、アカウントを選ぶときにそのモデルの週間の枠も考慮します。指定しなければ、エージェントはアカウントのデフォルトのモデルを使います。タスクが`-`で始まる場合は、ccamがオプションと読み違えないよう、タスクを`--`のあとに置いてください。

### 続きを頼む

```sh
ccam agent --resume 7f3c9a2e-… "now add a test for it"
```

`--resume <id>`は、以前のエージェントの会話に続きのタスクを与えて再開します。IDには、そのエージェントの最初と最後の`ccam:`行に表示されるセッションIDを指定します。続きのタスクは、エージェントが動いたフォルダーで実行します。そのエージェントを実行したアカウントにまだ余裕があればそのアカウントで、なければ別のアカウントで実行します（[しくみ](#how-it-works)の手順5）。

### 実行するアカウントの選び方を変える

```sh
ccam agent --strategy expiring "…"
ccam agent --wait=1h "…"
```

`ccam agent`は[`ccam pick`](/features/pick)と同じ方法でアカウントを選び、同じオプションを使えます。

- `--max-usage <1-100>`：使用量がこの値未満のアカウントを優先します。指定しなければ`auto_max_usage`が使われ、それもなければ100です。
- `--strategy headroom|expiring|expiring-weekly|balance`：[選び方の規則](/docs/account-selection#choosing-by-usage)を指定します。指定しなければ`auto_strategy`が使われ、それもなければ`headroom`です。
- `--cross-org`：ほかの組織のアカウントでも実行します。指定しなければ`cross_org`の設定に従い、設定していなければ無効です。
- `--wait[=<duration>]`：余裕のあるアカウントがないとき、終了コード75で終了する代わりに、いずれかのアカウントがリセットされるまで待ちます。待つのは最長5時間か、2行目のように`=`のあとに指定した時間です。

### 選ばれるアカウントを事前に確認する

```sh
ccam --dry-run agent "…"
```

`--dry-run`は、ccamが選ぶはずのアカウントと実行するはずのコマンドを、実行せずに表示します。

### 計画全体を別のアカウントで実行する

ccamプラグインのスキル`/ccam:agent-driven-development`は、superpowersのsubagent-driven developmentと同じ流れで実装計画を実行します。タスクごとに実装担当、タスクごとにレビュー、最後に全体のレビューを置きますが、そのすべてを`ccam agent`で起動するので、計画の使用量はセッション自身のアカウントではなく、ほかのアカウントに分散します。レビューの指摘を直すときは、同じエージェントに`--resume`で続きを頼むので、エージェントは会話を保ったままです。余裕のあるアカウントがないとき（終了コード75）は、その1件だけセッション自身のサブエージェントで実行します。プラグインは[Claude Codeプラグイン](/docs/install#claude-code-plugin)の手順でインストールします。すでに入れている場合は、[アップデート](/docs/skills#3-update-or-remove)してください。

### エージェントの状況を見る

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

`ccam agent --list`は、過去24時間のエージェントと、開始がそれより前でもまだ実行中のエージェントを、新しい順に表示します。表示するのは、アカウント、状態、開始時刻、タスクです。タスクは、渡したタスクの1行目を80文字で切ったものです。

```console
$ ccam agent --list
Account  State               Started  Task
work     running pane w1:p4  3m ago   Task 4: add the --list flag to ccam agent
work     running             8m ago   Review task 3: spec compliance and code quality
side     moved               12m ago  Review task 3: spec compliance and code quality → work
side     done                42m ago  Task 3: record the title and the caller session
work     failed              1h ago   Task 2: print the agent state in a table
```

状態は次のとおりです。

- `starting`：`--pane`を付けて起動したエージェントが、ペインでClaude Codeを開いているところで、まだタスクに着手していない。
- `running`：エージェントが作業中。herdrのペインやHerdrアプリのターミナルで動くエージェントは、状態の後ろに`pane <id>`が付く（上の最初の行）。
- `waiting`：アカウントが使用量の上限に達し、ほかに余裕のあるアカウントもないので、いずれかがリセットされるのを待っている（`--wait`）。
- `done`：終了した。
- `failed`：エラーで終了した、または引き継ぐアカウントが残っていなかった。
- `moved`：アカウントが使用量の上限に達し、会話はほかのアカウントに引き継がれた。タスクの列の末尾に`→ <account>`が付き、続きの実行は上の2行目の`work`のように別の行になる。
- `stopped`：実行が中断された、または`ccam agent`が強制終了された。

`--session <id>`を付けると、そのClaude Codeセッションが起動したエージェントだけを、いつ起動したものでも表示します。複数回指定できます。`$CLAUDE_CODE_SESSION_ID`は、コマンドを実行しているセッションのIDです。該当するエージェントがなければ`No agents for this session.`と表示し、`--session`なしでは`No agents in the last 24 hours.`と表示します。`--json`はオブジェクトの一覧（なければ`[]`）を出力し、キーは`session_id`、`account`、`caller`、`caller_session`、`title`、`cwd`、`state`、`moved_to`、`follows`、`pane`、`started_at`、`ended_at`（エージェントが実行中か待機中のあいだ、または強制終了された場合は空）です。`follows`は、その実行が続きとなる実行のセッションIDです。使用量の上限で引き継いだ元の実行か、`--resume`で指定した実行を指し、最初の実行では空です。`pane`は、`--pane`を付けて起動したエージェントが動くherdrのペインまたはHerdrアプリのターミナルで、ほかのエージェントでは空です。

```json
[
  {
    "session_id": "7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f",
    "account": "work",
    "caller": "main",
    "caller_session": "c0ffee00-1111-4222-8333-444455556666",
    "title": "Task 4: add the --list flag to ccam agent",
    "cwd": "/home/me/project",
    "state": "running",
    "moved_to": "",
    "follows": "",
    "pane": "",
    "started_at": "2026-12-05T00:27:10Z",
    "ended_at": ""
  }
]
```

Claude Codeの中では、`ccam-agents`プラグインが、このセッションのこの一覧を会話の横のペインにツリーで表示します。ツリーにはClaude Code自身のサブエージェントも並び、別の実行の続きとなる実行はその下に付きます。実行中のエージェント数はステータスラインに表示します。詳しくは[Agentsペイン](/docs/install#agents-pane)を参照してください。

## herdrで使う

[herdr](https://github.com/ogulcancelik/herdr)はコーディングエージェント向けのターミナルマルチプレクサーで、Herdrアプリはそれらを動かすためのデスクトップアプリです（[ccamでherdrとHerdrアプリを使う](/guides/herdr)）。herdrのペインまたはHerdrアプリのターミナルにあるClaude Codeセッションから`--pane`を付けると、エージェントを対話型のClaude Codeとして、自分のペインの隣の新しいペイン（Herdrアプリでは、自分のセッションの下のヘルパーターミナル）で実行します。作業の様子を見ながら、権限プロンプトに答えられます。

```sh
ccam agent --pane "review the parser change; reply with what is wrong"
ccam agent --pane --json < task.md
```

ペインはフォーカスを奪わずに開き、herdrのサイドバーには`claude · <account> · agent`という名前で表示されます。そのために[ccam-herdrプラグイン](/guides/herdr)は必要ありません。同じセッションのエージェントがさらに増えると、最も新しく開いたエージェントのペインの下に積み重なるので、自分のペインが狭くなるのは1回だけです。Herdrアプリでは、サイドバーにエージェントがアカウント名のヘルパーの行として表示され、その行をクリックして様子を見ます。標準エラー出力の行には、ペインが示されます。

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as side in herdr pane w1:p4; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in pane w1:p4 is waiting for you
The change drops the last token of every line …
ccam: agent finished as side; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

2行目はエージェントが権限プロンプトで止まったときに表示され、3行目はエージェントの最後の回答です。Herdrアプリでは、最初の2行がペインの代わりにターミナルを示します。

- **アカウント。** ccamは、上で説明したものと同じオプションで、[`ccam pick`](/features/pick)と同じようにアカウントを選びます。呼び出したセッションのアカウントも候補になります。それが選ばれたときは、標準エラー出力に`(this session's account)`と表示されます。同じClaudeアカウントにログインしているほかのフォルダーは、これまでどおり候補に入りません。ほかの組織も、`--cross-org`を指定しない限り候補に入りません。`--pane`を付けない`ccam agent`は、これまでどおり呼び出し元のアカウントでは動きません。エージェントには、呼び出したセッションの権限モードとeffortだけを渡し、それ以上は渡しません（[後述](#how-it-works)）。
- **権限プロンプト。** 答えるのはペインの中です。エージェントが権限プロンプトで止まると、herdrは`ccam: agent on <account> needs you`という通知を表示し、ccamは`ccam: the agent in pane <pane> is waiting for you`と出力します。Herdrアプリでは、通知を表示する代わりに、そのターミナルのタブに対応が必要だという印を付けます。エージェントを呼び出したClaude Codeが、代わりに答えることはありません。
- **タスクについての質問。** エージェントはAskUserQuestionツールを使わずに動くので、質問は回答の中に書きます。その回答は結果として、呼び出したセッションに戻ります。そのセッションは`--resume`で答えます。
- **終わるとき。** ccamはエージェントのターンが終わるのを待ち、そのあとでエージェントのClaude Codeを終了します。ペインでEscキーを押してエージェントを中断しても、それは終了ではないので、ccamは次の回答を待ち続けます。ペインは開いたままで、エージェントがどのように終わったかを示すccamの行と、エージェントの最後の回答が表示されます。出力は`--pane`なしと同じで、`--json`ではペインが加わり、`{account, session_id, result, is_error, accounts, pane}`を出力します。Herdrアプリでは、エージェントが回答したあとや、使用量の上限でほかのアカウントに移ったあとは、ccamがターミナルを削除します。実行が失敗したときや止めたときは、理由をターミナルで読めるように残します。
- **続きを頼む。** `ccam agent --pane --resume <id> "<follow-up>"`は、そのペインがまだ開いていて、シェルがプロンプトで待っているときは、同じペインで会話をもう一度開きます。ペインを閉じたときや、ペインで別のプログラムを起動したときは、ccamが新しいペインを開きます。エージェントが終了しても、ccamはherdrのペインを閉じません。不要になったペインは`herdr pane close <pane>`で閉じてください。ccamが扱うのは、自分で開いたペインだけです。Herdrアプリでは、続きのタスクのたびに必ず新しいターミナルを開きます。
- **使用量の上限に達したとき**は、`--pane`なしのときと同じように、会話は別のアカウントに引き継がれます。ペインのシェルがプロンプトに戻っているときは同じペインで、そうでないときは新しいペイン（Herdrアプリでは常に新しいターミナル）で続きます。`--wait`でアカウントのリセットを待ったあとは、そのあいだに古いペインを使っていることがあるため、必ず新しいペインで続きます。
- **ペインがccamを起動できないとき（herdr）。** ccamは、ペインのシェルに短い`ccam`コマンドを入力してエージェントを起動します。そのため、そのシェルの`PATH`に`ccam`が必要です。ペインがccamを起動しなかった場合、ccamはこの実行のために開いたペインを閉じ（`--resume`が再利用したペインは開いたままです）、理由を標準エラー出力に出して、代わりにタスクをバックグラウンドで実行します。ペインでccamは起動したのに、herdrがエージェントのClaude Codeを認識しない場合は、ccamはエージェントを止め、ペインを閉じて、終了コード`1`で終了します。ペインの中のccamがClaude Codeを起動する前に失敗した場合（たとえば`claude`が見つからないとき）は、ペインはそのエラーを表示した状態で開いたままになり、ccamは終了コード`1`で終了します。Herdrアプリは、シェルを通さずにccamをフルパスで起動するので、そこではccamがどのPATH上にもなくてかまいません。失敗したときの終わり方は同じです。ccamを起動しなかったターミナルは削除してタスクをバックグラウンドで実行し、ccamまたはClaude Codeが失敗したターミナルは、読めるように残します。
- **herdrの外とWindows。** herdrのペインとHerdrアプリのターミナルの外で`--pane`を使うと、終了コード`2`で終了します。Windowsでは、エージェントをバックグラウンドで実行し、その旨を標準エラー出力に出します。Windowsでは、Claude Codeを終了する方法が強制終了しかないためです。

[ccamプラグイン](/docs/install#claude-code-plugin)をインストールしていると、そのスキルと`/ccam:agent-driven-development`は、Claude Codeがherdrの中やHerdrアプリの中で動いているときは常に、起動するエージェントに`--pane`を付けます。また、自分で開いたherdrのペインは、用が済んだら閉じます（Herdrアプリのターミナルはccamが自分で削除します）。すでにプラグインを入れている場合は、[アップデート](/docs/skills#3-update-or-remove)してください。

## しくみ

1. **呼び出し元は使いません。** `ccam agent`を呼び出したアカウント（ccamが起動したセッションのアカウント、なければ`CLAUDE_CONFIG_DIR`で指定したフォルダーのアカウント、それもなければこのフォルダーで起動するアカウント）がエージェントを実行することはありません（[`--pane`](#in-herdr)を付けた場合を除く）。同じClaudeアカウントにログインしている別のフォルダーも、上限を共有しているので使いません。`--cross-org`を指定しない限り、エージェントは呼び出し元と同じ[組織](/docs/account-selection#staying-in-one-organization)の中で動きます。
2. **`ccam pick`と同じように選びます。** 使用量は[`ccam pick`](/features/pick)と同じ方法で問い合わせます。2分以内に続けて起動したエージェントには、余裕のあるアカウントが足りている限り、別々のアカウントを割り当てます。
3. **セッションの権限で動き、それ以上の権限は持ちません。** `claude -p`ではツールの使用を許可する人がいないので、エージェントは呼び出したセッションの権限モードとeffortを引き継ぎます。ターミナルから実行した場合は、Claude Codeのデフォルトのモードと、設定にある権限ルールが適用されます。`ccam agent`には、より大きな権限を与えるオプションはありません。
4. **使用量の上限に達すると、会話を別のアカウントに移します。** エージェントのアカウントが上限に達すると、ccamは[プラグインのフック](/features/usage#the-limit-record)と同じように上限を記録し、最も余裕があるアカウントで同じ会話を続けます。Claude Codeが会話をそのアカウントにコピーし（`--resume <file> --fork-session`）、最初のメッセージは「Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.」です。各アカウントを試すのは1回だけです。
5. **エージェントの会話はすべて記録します。** 記録先は`~/.local/state/ccam/agent/<session id>.json`です（30日間保持）。アカウント、フォルダー、タスクのタイトル、呼び出したアカウントとClaude Codeセッション、状態、引き継ぎ元のセッション（別の実行から続く場合の`follows`）、動いているherdrのペインまたはHerdrアプリのターミナル（`--pane`）、開始と終了の時刻を記録します。エージェントが動いている間は、その`ccam agent`が記録の隣にロックファイル`<session id>.lock`を保持します。`--list`はこれで、実行中のエージェントと強制終了されたエージェントを見分けます。エージェントの出力は読みません。`--resume <id>`は、その会話を元のフォルダーで、実行したアカウントにまだ余裕があればそのアカウントで、なければ別のアカウントで続けます。[`ccam next --continue`](/features/next)はエージェントの会話を対象にしないので、これまでどおり自分の会話を続けられます。

## 安全性と特殊なケース

- エージェントが自分でさらにエージェントを起動することはできません。ccamはエージェントに`CCAM_AGENT=1`という印を付け、その中では`ccam agent`が実行を拒否します。
- `ccam agent`を止めると（Ctrl+C、シグナル、Claude Codeによるコマンドの中断）、エージェントも止まります。`--pane`を付けている場合は、エージェントのClaude Codeを終了し、ペインまたはターミナルは開いたままにします。
- エージェントには、自分を呼び出した会話は見えません。見えるのは自分のタスクだけです。
- 同じファイルを同時に編集するエージェントは、互いの作業を上書きしてしまいます。エージェントごとにタスクの担当部分を分けるか、専用のgit worktreeを用意してください。
- 呼び出し元のセッションが別のアカウントに移ると（[`auto_switch`](/features/auto-switch)）、そのセッションが起動したエージェントも一緒に止まります。会話は残るので、`--resume <id>`で続けられます。
- `agent`はコマンド名なので、新しいアカウントに`agent`という名前は付けられません。すでにその名前のアカウントがある場合は、引き続き`ccam run agent`で起動できます。

## 関連項目

- [ccamがアカウントを選ぶしくみ](/docs/account-selection)
- [スクリプト用のアカウント選び](/features/pick)
- [上限に達したときの続け方](/features/next)
- [すべてのアカウントのバックグラウンドセッション](/features/agents)
