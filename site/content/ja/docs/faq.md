---
title: "よくある質問"
metaTitle: "ccamのよくある質問：Claude Codeの複数アカウント"
description: "ccam、Claude Codeのアカウント、使用量の上限、共有、プライバシー、対応システムについてよくある質問とその答えです。"
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "8a178916aab6"
---

## ccamはAnthropicの公式ツールですか？

いいえ。ccamは非公式のオープンソースプロジェクトで、Anthropicとは提携しておらず、Anthropicの承認も受けていません。ccamは、複数のアカウントを並行して使うために[Claude Codeがドキュメントで説明している](https://code.claude.com/docs/en/env-vars)`CLAUDE_CONFIG_DIR`の設定を利用しています。

## 複数のClaude Codeアカウントを使ってもよいのですか？

各アカウントの規約によります。仕事用のアカウントなら、組織のポリシーにもよります。ProとMaxにはAnthropicの[消費者向け利用規約](https://www.anthropic.com/legal/consumer-terms)、TeamとEnterpriseには[商用利用規約](https://www.anthropic.com/legal/commercial-terms)、そしてすべてのプランに[利用ポリシー](https://www.anthropic.com/legal/aup)が適用されます。複数のアカウントを使う前に確認してください。ccamはアカウントの上限を引き上げたり、まとめたり、隠したりはせず、どのアカウントもそれぞれの上限で止まります。ccamは、指示があったとき、または[`auto_switch`](/features/auto-switch)（LinuxとmacOS）を有効にしていれば上限に達した時点で自動的に、作業を手持ちの別のアカウントに移します。使う前に、手持ちのアカウントでそれが認められているかどうかを確認してください。最終的な判断はご自身で行ってください。

**TeamとEnterpriseのシート。** アカウントの自動選択（`ccam next`、`--fallback`、`ccam pick`、[`ccam agent`](/features/agent)、ダッシュボードの`n`、有効にした場合の[`auto_switch`](/features/auto-switch)）は、同じClaude TeamまたはEnterpriseの組織に属するシートの間でも切り替えます。Anthropicのヘルプセンターには「Each seat on a Team plan is assigned to one named individual, and only that person may use it」（Teamプランの各シートは特定の個人に割り当てられ、その本人しか使えません）、「Users can't route their work through another user's account to use that user's remaining usage」（ほかのユーザーのアカウントを経由して作業し、そのユーザーの残りの使用量を使うことはできません）と書かれています（[Teamプラン](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129)。[Enterpriseプラン](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)も同様です）。そのため、シートの間で自動選択を使うと、Anthropicの規約に違反するおそれがあります。シートの間で使うかどうかは、ご自身で判断してください。この機能に頼る前に、所属する組織とAnthropicに確認してください。個人プラン（Pro、Max）については、上の段落を参照してください。

## ccamで使用量の上限を回避できますか？

どのアカウントも、それぞれの上限を超えて使うことはできません。各アカウントの上限はそのままで、上限に達すれば止まります。ccamが上限を引き上げたり、まとめたり、隠したりすることはありません。ccamは上限を表示し、あるアカウントが上限に達したときに、手持ちの別のアカウントで続けられるようにします。`auto_switch`を有効にしていれば、それを自動で行います（次の質問を参照）。1つのTeamまたはEnterpriseの組織のシートの間では、別のシートで続けるとそのシートの残りの使用量を使うことになり、Anthropicのヘルプセンターはほかのユーザーのシートについてそれを認めていません（上の「TeamとEnterpriseのシート」を参照）。

## セッションが上限に達したとき、ccamが自動でアカウントを切り替えることはできますか？

有効にした場合だけです。`~/.config/ccam/config.toml`の先頭に`auto_switch = true`を書くと（LinuxとmacOS。デフォルトでは無効で、実験的な機能です）、Claude Codeが対話型のセッション（ccamが起動したもの）を5時間、週間、Opus、Sonnet、Fableのいずれかの上限で止めたときに、ccamはそのセッションを終了させ、余裕のある手持ちの別のアカウントで会話を続けます。移す先は、同じTeamまたはEnterpriseの組織の別のシートか、別の個人プラン（Pro、Max）です。上限に達する前に切り替えることはありません。バックグラウンドで使用量を監視することも、TeamやEnterpriseの組織の外へ、あるいは組織の中へ作業を移すこともありません。

シートの場合は作業をあるシートから別のシートへ移すことになり、Anthropicの規約に違反するおそれがあります（上の「TeamとEnterpriseのシート」を参照）。個人プランについては、Anthropicの規約ははっきりと定めていません。消費者向け利用規約は、Anthropicが明示的に許可しない限り、「through automated or non-human means」（自動化された手段や人間以外の手段で）サービスにアクセスすることを禁じています。そして会話を移すとき、ccamはユーザーに代わってメッセージを1つ送ります。有効にするかどうかは、ご自身で判断してください。

すべての条件と、会話を移すときのコストは[`auto_switch`](/features/auto-switch)にまとめています。

## 1台のコンピューターで2つのClaude Codeアカウントを使うには？

`CLAUDE_CONFIG_DIR`で、アカウントごとに専用の設定フォルダーを割り当てます。ccamを使えば、これを自動で行えます。アカウントごとに`ccam add`を実行し、`ccam personal`や`ccam work`、または`ccwork`のように自分で名前を付けたショートカットで起動してください。手順は[初期設定](/docs/quick-start)で説明しています。手動で設定する方法は[ガイド](/guides/multiple-claude-code-accounts)にもあります。

## 別のアカウントで会話を続けるには？

そのフォルダーで`ccam next --continue`を実行します。フォルダーの最後の会話が次のアカウントに引き継がれます（最も余裕があるアカウントを使うなら`--auto`）。Claude Codeの中では、[ccamプラグイン](/docs/install#claude-code-plugin)の`/ccam:switch`が、今のセッションで同じことをします。2つのアカウントが会話履歴を共有していれば（`ccam group set default --add history`、または2つのアカウントだけのグループを作る`ccam group add pair --items history --members work,side`）、新しいアカウントはその会話そのものを開きます。共有していなければ、Claude Codeが会話を新しいアカウントの履歴にコピーします。`--brief`を付けると、会話全体ではなく短い要約から新しいアカウントを始めます。すべてのオプションは[上限に達したときの続け方](/features/next)にあります。

## ccamはログイン情報を見たり送ったりしますか？

ccamがClaudeのログインをアカウント間で共有したりコピーしたりすることはなく、MCPサーバーのサインインをコピーすることもありません。アカウントのアクセストークンを読むのは、Anthropicの使用量エンドポイントにそのアカウントの使用量を問い合わせるときだけです。対象は、`ccam usage`、ダッシュボード、`ccam doctor`、そして自動選択（`ccam next --auto`、`ccam pick`、`ccam agent`、`--fallback`、セッションが上限に達したときの`auto_switch`）です。期限切れのトークンを更新するのは、ダッシュボードと`ccam usage --refresh`だけで、macOSのキーチェーンにあるログインはClaude Codeに更新させます。`usage_source = "claude"`を設定すると、トークンをどこにも送らず、保存されたログイン（ファイル、またはmacOSのキーチェーンの項目）も、まだ有効かどうかを確かめるためだけに読みます。`ccam ext`と`ccam doctor`が読むのはアカウントのMCPサインインの名前だけで、トークンは読みません。ccamにテレメトリーはありません。これらの問い合わせのほかにccamが自分から送るリクエストは、ダッシュボードが新しいccamのリリースをGitHubで確かめるものだけで、ユーザーやそのアカウントについての情報は何も含みません。

## リモートサーバーでログインするには？

SSHセッションで、いつもどおり`ccam add`か`ccam login <name>`を実行します。Claude Codeはサーバー上でログインの完了を待つので、手元のコンピューターのブラウザーは最後に`http://localhost:<port>/callback?code=…`のページに移動しますが、このページは表示されません。そのアドレスをブラウザーからコピーし、ターミナルに貼り付けてください。ccamがそれをサーバー上のClaude Codeに渡し、Claude Codeがログインを完了させます。アドレスにはワンタイムコードが含まれているので、ほかの人と共有しないでください。

## アカウントはどこに保存されますか？

`~/.local/share/ccam/profiles/<name>/`に、アカウントごとのフォルダーとして保存されます。macOSでは、Claude Codeはログイン自体を、そのフォルダーから決まる名前でキーチェーンに保存します。そのため、macOSでは`ccam rename`を実行してもフォルダーの名前は元のままです。

## 既存の~/.claudeはどうなりますか？

`ccam import`か`ccam migrate`を実行しない限り、何も変わりません。インポートはフォルダーをその場所のまま登録するので、素の`claude`も`ccam <name>`も、同じアカウントと設定を使い続けます。`ccam migrate`は、そのフォルダーの設定、`CLAUDE.md`、拡張機能、MCPサーバーを共有の`default`グループにコピーします。フォルダーは読み取るだけです。

## ccamはどのシステムに対応していますか？

Linux（Ubuntu、Debian、Fedora、Arch、Alpineなど）、macOS、Windows 10と11（ネイティブ、またはWSLの中）です。Windowsで`settings.json`のようなファイルを共有するには、開発者モードが必要です。フォルダーの共有は開発者モードなしでも動きます。開発者モードでない場合、最初の`ccam add`はMCPサーバーと拡張機能だけを共有する`default`グループを作ります（[Windowsでの共有](/features/share#on-windows)）。

## MCPサーバーが1つのアカウントにしか表示されないのはなぜですか？

セッションの中で`claude mcp add`を使って追加したサーバーは、そのアカウントにだけ保存され、`-s user`を付けなければ今のフォルダーにだけ保存されます。ccamは次にそのアカウントを起動したときにそのことを知らせます。こうしたサーバーは`ccam mcp list`と`ccam ext`にも表示されます。`ccam mcp import <account> <server>`で、サーバーを共有グループに移してください。

## ccamを使うとClaude Codeは遅くなりますか？

ccam経由でClaude Codeを起動すると、起動時間が約4ミリ秒増えます。ノートパソコンで`scripts/perf-check.sh`を使って測った値です。ccamは小さなファイルを1つ読み、共有リンクを確認してから自分自身を`claude`に置き換えるので、デフォルトでは作業中にccamは動いていません。Windowsではプロセスを置き換えられないので、ccamはClaude Codeを起動して終了を待つだけで、ほかには何もしません。`relay`か`auto_switch`を有効にすると、ccamは同じように対話型のセッションごとにその横で動き続け、別のアカウントで会話を続けられるようにします。

## ccamをアップデートするには？

`ccam update`を実行します。最新のリリースをダウンロードしてチェックサムを確かめ、`ccam`のファイルを置き換えます。`ccam update --check`は、新しいリリースがあるかどうかを知らせるだけです。ダッシュボードも新しいリリースがあれば知らせ、`U`を押すと確認のうえでインストールします。ccamが勝手に更新されることはありません。`.deb`パッケージでインストールした場合は、代わりに新しい`.deb`をaptでインストールしてください。詳しくは[アップデート](/docs/install#update)を参照してください。

## ccamをアンインストールするには？

`ccam uninstall`を実行します。削除するものを一覧で示して確認を求めたうえで、すべてのアカウント（先にログアウトします）、ショートカットコマンド、`~/.config/ccam`、`~/.local/share/ccam`、`~/.local/state/ccam`、`ccam`コマンドを削除します。インポートした`~/.claude`は残り、グループで共有していたもののコピーがそこに入ります。詳しくは[インストール](/docs/install#uninstall)のページを参照してください。
