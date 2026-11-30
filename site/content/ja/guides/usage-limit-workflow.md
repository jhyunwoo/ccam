---
title: "Claude Codeが使用量の上限に達したときの対処法"
description: "リセットを待つか、別のClaude Codeアカウントで同じ会話をすぐに続けるかを選べます。5時間と週間の上限のしくみと、対処の手順を説明します。"
updated: 2026-11-29
order: 2
translation: machine
sourceHash: "3c9d6f6f4f66"
---

アカウントが使用量の上限（レート制限と呼ばれることもあります）に達したときの選択肢は2つです。上限がリセットされるまで待つか、自分の別のアカウントで同じ会話を今すぐ続けるかです。ccamを使えば、後者は`ccam next --auto --continue`というコマンド1つで済みます。

## Claude Codeにはどんな上限がありますか？

ProプランとMaxプランのClaude Codeには、[5時間のセッション上限と週間の上限](https://support.claude.com/en/articles/11145838-using-claude-code-with-your-pro-or-max-plan)があります。どちらもWeb版やアプリのClaudeと共通で、使った分は両方の上限に同時に数えられます。どちらかを使い切ると、Claude Codeは「You've hit your session limit · resets 3:45pm」のような[メッセージを表示します](https://code.claude.com/docs/en/errors#youve-hit-your-session-limit)。上限はすべてのモデルにまたがるので、モデルを切り替えても解決しません。

## 方法1：リセットを待つ

アカウントが1つなら、待つしかありません。最近のClaude Codeは[開いたセッションのまま待機し](https://code.claude.com/docs/en/interactive-mode#wait-for-a-usage-limit-to-reset)、上限がリセットされると自動でタスクを再開します。Claude Codeの中で`/usage`を実行すると、プランの上限をどれだけ使ったかを確認できます。

## 方法2：今すぐ別のアカウントで続ける

2つ目のアカウントがあれば、同じ会話をすぐに続けられます。まず一度だけ設定しておきます。

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work
ccam group set default --add history
ccam statusline install
```

これで作業中はステータスラインにアカウントと5時間の使用量が表示されるので、上限に不意を突かれることがなくなります。

上限に達したら、Claude Codeを終了（`/exit`）してから、次のコマンドを実行します。

```sh
ccam usage
```

```console
 1 personal  just now
   5-hour   ████████████████████ 100%  resets in 22m
   Weekly   ██████████████░░░░░░  68%  resets in 1d 9h
 2 work      just now
   5-hour   ██░░░░░░░░░░░░░░░░░░   8%  resets in 4h 12m
   Weekly   ████░░░░░░░░░░░░░░░░  19%  resets in 5d 2h
→ Most headroom: work   (open it with ccam next --auto)
```

最も余裕があるアカウントで会話を開きます。

```sh
ccam next --auto --continue
```

Claude Codeが`work`のアカウントで起動し、今いるフォルダーの最新の会話を、それまでのやり取りごと開きます。履歴を共有していれば（上の`ccam group set default --add history`）、両方のアカウントが同じ会話を使います。共有していなければClaude Codeが会話を`work`にコピーし、最初の応答で読み直すトークン数をccamが知らせます。

Claude Codeに[ccamプラグイン](/docs/install#claude-code-plugin)を入れておくと、上限で止まったセッションが通知を表示し、使い切った枠を記録するので、`ccam next --auto`がリセット前にそのアカウントを再び選ぶことはありません。`/ccam:switch`（または`/ccam:switch work`）は会話をメモに残すので、`ccam next --continue`はほかでもないその会話を続けます。

**TeamとEnterpriseのシート。** アカウントの自動選択（`ccam next`、`--fallback`、`ccam pick`、`ccam agent`、ダッシュボードの`n`、有効にした場合の[`auto_switch`](/features/auto-switch)）は、同じClaude TeamまたはEnterpriseの組織に属するシートの間でも切り替えます。これはAnthropicの規約に違反するおそれがあります。この機能に頼る前に[よくある質問](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)を読み、所属する組織とAnthropicに確認してください。

## ccamは自動でアカウントを切り替えますか？

有効にした場合だけです。

- デフォルトでは、作業中にccamは動いていません。ccamはClaude Codeを起動すると自分自身をClaude Codeに置き換えるので、切り替えるタイミングは自分で決めます。`ccam next --auto`は、1つのTeamまたはEnterpriseの組織の中、あるいは個人プランの中から、最も余裕があるアカウントを選びます（[ccamの選び方](/docs/account-selection#choosing-by-usage)）。
- `config.toml`で`relay = true`を設定すると、ccamはセッションと並んで動き続けます。そのため`/ccam:switch`だけで会話が自動的に続き、セッションのオプション、権限モード、effortレベル、エージェントもそのまま引き継がれます。別の組織のアカウントに会話を移す前には、ccamが確認を求めます。
- `auto_switch = true`を設定すると（LinuxとmacOS、実験的な機能）、切り替えそのものもccamが行います。Claude Codeがセッションを上限で止め、同じ種類の別のアカウントに余裕があれば、ccamはセッションを終了させ、そのアカウントで会話を続けます（[条件とコスト](/features/auto-switch)）。

ほかのツールの中には、実行中のセッションのログインを入れ替えるものもあります。違いは[ccamとほかのアカウント切り替えツール](/compare/account-switchers)で説明しています。

## 注意点

- `ccam next --continue`は、作業していたのと同じフォルダーで実行してください。会話はプロジェクトのフォルダーごとに保存されています。
- 2つのアカウントで同じ会話を同時に使うのは避けてください。そうしようとすると、ccamが警告します。
- 履歴を共有していない場合、会話はもう一方のアカウントにコピーされ、2つのコピーはそれぞれ別々に進みます。`/rewind`でコードを戻すためのチェックポイントは、元のアカウントに残ります。
- 新しいアカウントではまだ会話がキャッシュされていないので、最初のメッセージで上限をいつもより多く使うことがあります。`ccam next --continue --brief`なら、代わりに短い要約から始めます。
- このようにアカウントを切り替えてよいかどうかは、それぞれのアカウントに適用される規約によります。

すべてのオプションについては、[すべてのアカウントの使用量](/features/usage)と[上限に達したときの続け方](/features/next)を参照してください。
