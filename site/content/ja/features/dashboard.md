---
title: "ダッシュボード"
description: "ターミナルでccamを実行すると、アカウント、グループ、フォルダーのルール、拡張機能、点検結果の全画面ダッシュボードが開きます。変更はどれも先に計画を表示します。"
updated: 2026-12-30
order: 10
translation: machine
sourceHash: "a910039104e5"
---

引数なしの`ccam`は、標準入力と標準出力がターミナルなら全画面のダッシュボードを開き、そうでなければ`ccam list`と同じ一覧を出力します。ダッシュボードにはすべてのアカウントが使用量やグループとともに並び、コマンドと同じ操作をここで行えます。起動、追加、ログイン、グループの変更、フォルダーのルールの設定、バックグラウンドセッションの一覧表示、点検と修復です。アカウントを起動するか、バックグラウンドセッションにアタッチするとダッシュボードは閉じます。アカウントの追加やログインでは少しの間ターミナルを明け渡し、終わるとダッシュボードに戻ります。

```console
 ccam v0.14.0 · 3 accounts · 2 groups               ✔ default · ▸ this folder · • running

 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Your Claude accounts and their usage limits; enter launches the selected one.

 All accounts (2 of 3)  5-hour ████░░░░  48%   Weekly ██████░░  70%   Fable ████░░░░  49%
    # Account       5-hour        Weekly        Fable         Last  Groups
   1. personal ✔  ↻  72% 1h 40m    41% 3d 6h     88% 3d 6h    -     default
 ❯ 2. work      ▸•   25% 4h 12m   100% 22m       10% 5d 2h    -     default team
   3. side          ✘ not logged in                           -     no group

 enter to launch · n for most room · r to refresh · a to add · ? for shortcuts
```

タブ名の下の行は、今のタブの役割を1文で説明します。幅の広いターミナルでは、Accountsタブに各アカウントのメールアドレスも表示されます。幅がおよそ92列以上のターミナルでは、どのタブでも、タブの行の末尾に[`auto_switch`](/features/auto-switch)が有効かどうかが表示されます（LinuxとmacOSのみ。Windowsでは無視されます）。[Settingsタブ](#the-settings-tab)で、有効と無効を切り替えられます。有効にしている場合は、動作に足りないものをHealthタブが挙げます。必要なのは、Claude Code 2.1.214以降と、Claudeのサブスクリプションでログインするすべてのアカウントで有効になっているccamプラグインです。[優先順位](/docs/account-selection#priority)が有効なあいだは、タブの行に余裕があれば`priority on`とも表示され、Accountsタブには`Prio`列が加わります（優先順位がないアカウントは`-`）。アカウントをデフォルト以外の[戦略](/docs/account-selection#choosing-by-usage)で選ぶときは、余裕があればタブの行に戦略名も表示されます：`by weekly reset`、`by 5-hour reset`、`by balance`。幅の狭いターミナルでは、先に`priority on`が、次に戦略名が省かれます。

ダッシュボードは開くたびに、ccamの新しいリリースが出ていないかをバックグラウンドでGitHubに問い合わせます。最初の画面がこの問い合わせを待つことはなく、オフラインのときは何も表示しません。新しいリリースがあれば、タイトルの下の行で知らせます。

```console
 ● ccam 0.10.2 is available (you have 0.10.1) · press U to update
```

`U`を押すと、確認のあとで[`ccam update`](/features/update)と同じ方法で更新します。リリースをSHA-256チェックサムと照合し、ccamを一度に置き換えます。開いているダッシュボードは古いバージョンのままなので、いったん終了して`ccam`を起動し直してください。`.deb`パッケージでインストールしたccamのように、ここでは更新できない場合は、`ccam update`と同じ対処方法を表示し、更新の案内はそのまま残します。

最初の画面は`config.toml`だけを読んで描画するので、100ミリ秒よりずっと短い時間で表示されます。使用量は、各アカウントから応答が届いた順に埋まっていきます。上限ごとに列が分かれていて、5時間の枠、全モデル共通の週間の枠、Fable専用の週間の枠が並びます。`-`は、そのアカウントにその枠がないという意味です。各列には使用率と、枠がリセットされるまでの時間（`1h 40m`、`3d 6h`）が表示され、ダッシュボードを開いている間はカウントダウンが進みます。幅がおよそ94列以上のターミナルでは、使用率の前にバーも表示されます。使用率は80%で黄色、100%で赤になります。`↻`は、Claude Codeの`/limit-reset`で使える未使用の上限リセットを持っているアカウントの印です。ccamがこれを知る手がかりは、過去3日以内にClaude Codeがそのアカウントのフォルダーで最後に動いたときに保存した情報だけです。そのため、印のないアカウントにもリセットが残っていることがあり、いくつ残っているかもダッシュボードにはわかりません。問い合わせに失敗したときは、キャッシュの値を薄い色で表示します。Claude Codeが上限に達したと報告した枠は、リセットされるまで100%と表示されます。

しばらく使わずに数時間たつと、アクセストークンの期限が切れます。期限が切れたアカウントは、最初はキャッシュの値を薄い色で表示します。その間にccamが[`ccam usage --refresh`](/features/usage#expired-logins)と同じようにトークンを更新し、更新できたら最新の値を表示します。更新できなかったときは値が薄いままになり、値がなければ薄い`⚠ token expired`が表示されます。たとえば、macOSのキーチェーン以外では、ccamは実行中のアカウントのログインを更新しません。ほかのアカウントのフォルダーに同じログインがある場合、更新するとそのアカウントがログアウトされるので、ccamが更新するのは`r`を押したときだけです。`⚠ login expired`は、そのアカウントで`ccam login`が必要だという意味です。

アカウントが2つ以上あると、表の上の行に、すべてのアカウントの上限がどれだけ使われているかが表示されます。枠ごとに、その枠を報告しているアカウントの使用率の平均で、上限に達したアカウントは100%として数えます。`All accounts (2 of 3)`は、1つのアカウントにデータがない（読み込み中、ログアウト中、APIキーのいずれか）という意味です。Fableは、Fableの枠があるアカウントだけを数えます。幅がおよそ75列未満のターミナルでは、この行はバーなしで使用率だけを表示し、およそ62列未満では`All (2 of 3)`で始まります。アカウントがすべては画面に収まらないときは、この行と列見出しが上に残り、`↑ 2 more`と`↓ 1 more`が画面の外にあるアカウントの数を示します。

## タブ

| タブ | 表示内容 | キー |
| --- | --- | --- |
| Accounts | 番号、名前、メールアドレス、5時間・週間・Fableの使用量と各リセットまでの時間、最終使用、グループ。`✔`はデフォルト、`▸`はこのフォルダーのアカウント、`•`は実行中（ccamを通さずに起動したClaude Code、つまり素の`claude`、IDE、バックグラウンドセッションとそのデーモンも含む）、`↻`は未使用の上限リセットあり | 後述 |
| Agents | [`ccam agents`](/features/agents)の一覧と同じ内容。すべてのアカウントのバックグラウンドセッションと開いているセッションを、状態、フォルダー、開始時刻とともに表示（後述） | `enter`でアタッチ（`ccam attach`と同じ）、`x`で停止、`r`で再読み込み |
| Tokens | 全アカウントまたは1つのアカウントが送受信したトークン数を、時間ごとまたは日ごとにグラフと表で表示（後述） | `d`で時間・日の切り替え、`a`で次のアカウント、`↑`/`↓`で移動、`r`で数え直し |
| Groups | 各グループの共有項目と所属アカウント、どのグループにも入っていないアカウント | `enter`で編集、`n`で新規作成、`e`で名前の変更、`x`で削除 |
| Folders | [`ccam folder`](/features/folder)のルールと、ここで適用されるルール。シンボリックリンクを通ってたどり着いたフォルダーでも正しく判定（新しいルールはリンクを解決したパスで保存） | `n`でここで使うアカウントを設定、`enter`で変更、`x`で削除 |
| Extensions | [`ccam ext`](/features/ext)の表示内容。各拡張機能を提供元のグループとともに一度ずつ表示し、`off:`にはプラグインが有効になっていないアカウントを表示。このフォルダーだけに適用されるアカウント独自のサーバー、`This folder's project`、どのアカウントにも属さない問題も表示 | `r`で再読み込み |
| Sign-ins | 各アカウントがまだサインインしていないMCPサーバーと、そのサインイン用のリンクと状態（後述） | `enter`でリンクを開く、`o`で待機中のリンクをすべて開く、`p`でリダイレクトURLを貼り付け、`x`でスキップ、`r`で確認し直す |
| Health | [`ccam doctor`](/features/doctor)の報告内容を、アカウントごとのボックスで表示（後述） | `f`で選択中のボックスを修復、`F`ですべて修復（`doctor --fix`）、`↑`/`↓`でボックス間を移動 |
| Settings | [優先順位](/docs/account-selection#priority)が有効かどうか、アカウントを[使用量で選ぶ](/docs/account-selection#choosing-by-usage)方法、[`auto_switch`](/features/auto-switch)が有効かどうか（後述） | `↑`/`↓`で移動、`enter`でオン・オフの切り替え、または選択 |

`←`/`→`か`Tab`でタブを切り替え、`?`で今のタブのキーを一覧できます。`r`は短時間のキャッシュを使わずに使用量を取り直し、期限切れのアクセストークンも更新したうえで、Agents、Tokens、Extensions、Sign-ins、Healthの各タブを読み込み直します。`q`か`Esc`で終了します。送信済みのトークン更新がある場合、終了とアカウントの起動は、その応答を待ってからになります。サーバーがリフレッシュトークンを入れ替えている可能性があり、新しいログインはその応答の中にしかないからです。

## Accountsタブのキー

| キー | 動作 |
| --- | --- |
| `Enter` | 選択中のアカウントでClaude Codeを起動します |
| `1`–`9` | その番号のアカウントに移動します。12なら`1` `2`とすばやく入力します。起動するのは`Enter`だけです |
| `↑`/`↓`、`k`/`j` | 移動します |
| `n` | [`ccam next --auto`](/features/next)が選ぶアカウントを起動します（[選び方](/docs/account-selection#choosing-by-usage)） |
| `o` | オプションを付けて起動します。`--continue`、`--resume`、そのほかの引数、ドライランを指定できます |
| `u` | 使用量の詳細を表示します。5時間・週間・モデル別の枠とそれぞれのリセット、未使用の上限リセットの有無、数値の取得元がわかります |
| `a` | アカウントを追加します（後述のウィザード） |
| `l` | ログインし直します |
| `s` | アカウントが入るグループを選びます |
| `d` | デフォルトのアカウントにします |
| `f` | 今いるフォルダーで使うアカウントにします |
| `e` | 名前を変更します |
| `c` | ショートカットコマンドを設定または削除します |
| `p` | [優先順位](/docs/account-selection#priority)を設定します。1以上で、小さい番号ほど先に使い、空にすると優先順位なしになります。優先順位が働くのは、[Settingsタブ](#the-settings-tab)で有効にしているあいだだけです |
| `x` | 削除します（先に確認し、最初はNoが選ばれています） |

## Healthタブ

Healthタブは、開いたときに[`ccam doctor`](/features/doctor)と同じ点検を実行し、同じ画面を描画します。1行目にアカウントごとの印が並び、その下にアカウントごとのボックスが続きます。ボックスの各行は点検した領域1つ分で、先頭は`Folder`、`Login`、`Share links`です。各行には`✔`（正常）、`ℹ`（情報）、`⚠`（警告）、`✘`（エラー）の印が付くので、どのアカウントのどこに問題があるかがひと目でわかります。どのアカウントにも属さない結果は`General`ボックスにまとめられます。

```console
 ✘ personal   ⚠ work

 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

 4 problems; f repairs the selected box, F all of them (ccam doctor --fix).
```

`↑`/`↓`でボックス間を移動でき、選択中のボックスはアクセントカラーの枠線で示されます。`f`は選択中のボックスだけを、`ccam doctor --fix`と同じ方法で修復します。アカウントのボックスならそのアカウントだけを、`General`ボックスならどのアカウントにも属さない結果（プラグインのパスとショートカット）を修復し、ほかのアカウントは点検し直すだけです。修復の前には確認があり（``Like `ccam doctor --fix`: missing links and group folders are made, and a real file where a link belongs is backed up first; where the group has its own copy, the account then sees the group's. Nothing is lost.``）、修復するものがないボックスでは`nothing to repair in <name>`と表示するだけです。`F`は`ccam doctor --fix`と同じようにすべてを一度に修復し、`r`は点検をやり直します。

## Agentsタブ

Agentsタブには、[`ccam agents`](/features/agents)が出力する内容、つまりすべてのアカウントのバックグラウンドセッションと開いているセッションが、それぞれが属するアカウントとともに表示されます。タブを初めて開いたとき、`r`を押したとき、セッションを停止したあと、設定が変わったあとに、すべてのアカウントのClaude Codeへ同時に問い合わせ（`claude agents --json`、タイムアウトはそれぞれ15秒）、すべてが応答するまで`Asking every account's Claude Code for its sessions…`と表示します。

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Background agents and open sessions of every account; enter attaches to one.

    Account   ID        Name   State          Folder      Started
 ❯  work      -         -      open (busy)    ~/code/web  now
    personal  49ec0028  probe  blocked, idle  ~/code/app  12m

 ✘ lab: could not list its sessions: exit status 1 'claude agents --json' is
   not available in this environment.

 enter to attach · x to stop · r to reload · ? for shortcuts
```

`State`は`ccam agents`と同じく、バックグラウンドセッションの状態とプロセスの動作状況を示し、対話型のセッションなら`open`と表示します。問い合わせできないアカウントがあると、一覧の下の`✘`の行にClaude Codeが返した内容が表示されます。上の例の`lab`がそれで、このアカウントではエージェントビューが無効になっています。終了したバックグラウンドセッションは表示されません（`ccam agents --all`なら一覧に出ます）。すべてのアカウントが応答し、どこにもセッションがないときは``No sessions. Start one in the background with `ccam <account> --bg "…"`.``と表示されます。幅の狭いターミナルでは`Started`、`Name`、`Folder`の順に列を省き、長いフォルダーのパスは左側を切り詰めます。

バックグラウンドセッションで`Enter`を押すと、ダッシュボードを閉じ、`ccam attach <id>`と同じように、そのセッションを起動したアカウントでこのターミナルに開きます。ダッシュボードには戻りません（Claude Codeでは、`←`でエージェントビューに、`Ctrl+Z`でシェルに移れます）。開いているセッションにはIDがないので、`Enter`や`x`を押しても、バックグラウンドセッションでないと操作できないと表示されるだけです。`x`は、`No, keep it`を選んだ状態で確認を求めます（``It runs as personal. Like `ccam personal stop 49ec0028`, Claude Code stops it and keeps its conversation, which `ccam attach 49ec0028` opens again.``）。Yesを選ぶと、ccamはそのアカウントで`claude stop <id>`を実行し、``49ec0028 (personal) stopped; `ccam attach 49ec0028` opens it again``と表示するか停止できなかった理由を示して、一覧を読み込み直します。

## Tokensタブ

Tokensタブは、各アカウントが1時間ごとに使ったトークン数とAPI価格でのコストを表示するので、作業した時間帯と、日を追った変化がわかります。数えるのは[`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens)と同じリクエストで、このコンピューター上の会話が対象です。claude.aiでの利用や、ほかのコンピューターで使った同じアカウントの分は含まれません。

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Tokens sent and received per hour on this computer; cost at API list prices.

 Tokens per hour · all accounts · 24h 1.0B ($1,046) · 7d 6.7B ($5,180) · counted at 14:30

 246.5M │          █
        │          █▂                 ▂     ▆                                             ▁
        │    ▁▆    ██                 █▂  ▁ █                  ▄ ▁▅▅ ▂                   ▄█
        │    ███ ▄▅██▆   ▇            ██ ▇████               ▁▂█ ███▄█   ▁           ▃▅▁ ██
        │   ▂███▅█████▄ ▅█▇         ▃▇██▅█████▅ ▆▇█         ▃███▆█████▅ ▇█▅         ▄███▇██
      0 └─────────────────────────────────────────────────────────────────────────────────▲
                12:00       12-27       12:00       12-28       12:00       12-29

    Hour          Tokens       Cost     Sent  Received  From cache  Requests
 ❯  12-29 14:00   155.2M    $181.06   154.4M    878.4k         89%       460
    12-29 13:00   122.3M    $161.37   121.6M    683.2k         87%       362
    12-29 12:00    41.1M     $94.98    40.9M    195.2k         74%       120
   ↓ 141 more

 d for days · a for one account · r to count again · ? for shortcuts
```

グラフでは右端、表では一番上が最新の時間で、`▲`は選択中の時間を示します。`Tokens`は`Sent`と`Received`の合計です。`Cost`は、そのトークンをClaude APIの定価で計算した米ドルの金額です。比べるための目安で、サブスクリプションがこの金額で請求されることはありません。`Sent`はリクエストが運ぶすべて、つまり新しい入力、プロンプトキャッシュから読み込んだ分、キャッシュに書き込んだ分です。`From cache`は、そのうちキャッシュから読み込んだ割合です。`d`で時間ごと（直近30日間）と日ごとを切り替え、`a`で全アカウントから、トークンのある各アカウントへ順に移ります。`?`は、どのアカウントかを特定できないリクエストと、削除したアカウントを表します。22行未満のターミナルでは、グラフを省いて表だけを表示します。

Claude Codeは古い会話を削除します（`cleanupPeriodDays`で指定しなければ30日後）。そのためccamは、時間ごとの数値を`~/.local/state/ccam/token-hours.json`に保存します。保存するのは時刻、アカウント名、数、コストだけで、プロンプトや応答の本文は含みません。初めてタブを開くと、ccamは直近30日分を読み込むため、数秒かかることがあります。その後は、前回以降に増えた分だけを読みます。数えるのはタブを開いたときと`r`を押したときだけで、バックグラウンドでは何も動きません。抜けが出ないように、少なくとも30日に一度はタブを開いてください。

## Sign-insタブ

MCPサーバーへのサインインはアカウントごとに別々なので、5つのアカウントが読み込むサーバーなら5回サインインが必要です。Sign-insタブはそれらを1つの画面にまとめて表示し、サインインを代わりに始めます。タブを開いたときと`r`を押したとき、ccamは今のフォルダーで、すべてのアカウントとして同時に`claude mcp list`を実行し（タイムアウトはそれぞれ60秒）、`Needs authentication`と報告されたサーバーを残します。対象は、アカウント自身のサーバー、このフォルダーで承認済みのプロジェクトのサーバー、プラグインのサーバー、claude.aiのコネクターです。デフォルトの`mcp_strategy = "flag"`のグループからしか受け取っていないサーバーは一覧に出ません。ccamはそれらをセッションの起動時にしかClaude Codeに渡さないため、`claude mcp list`や`claude mcp login`からは見えないからです。`mcp_strategy = "sync"`の場合やRemote Controlのためにアカウントの`.claude.json`へコピーされたグループのサーバーは、一覧に出ます（[MCPの共有](/features/mcp#how-it-works)）。

行は、`Checking 3 accounts…`の下に、アカウントが応答した順に現れます。すべてのアカウントが応答すると、ccamは行ごとにそのアカウントとして`claude mcp login <server> --no-browser`を実行します。同時に実行するのは6つまでで、残りの行は空きが出るまで`queued`と表示されます。

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 MCP servers each account still has to sign in to; open the links to sign in.

 ❯  personal  linear                                                          ✓ signed in
    personal  plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 3:41
    side      linear                ✗ the login ended without storing a token
    work      claude.ai Gmail       https://claude.ai/api/organizations/x/m…  open link
              sign in to claude.ai as me@work.example first
    work      plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 4:11

 enter open link · o open all · p paste redirect URL · x skip · r check again
```

各リンクはターミナルのハイパーリンクで、たいていのターミナルではCtrl+クリックかCmd+クリックで開けます。`Enter`は選択中のリンクをブラウザーで開き、`o`は確認を求めてから、待機中のリンクをすべて開きます。ccamが自分からブラウザーのタブを開くことはありません。Claude Codeはブラウザーでの操作を5分間待ち、状態の欄にはその残り時間がカウントダウンで表示されます。時間切れになると、ccamはサインインを始め直し、その行には新しいリンクが出ます。これはダッシュボードを開いている間ずっと続きます。

ブラウザーで承認すると、行は`✓ signed in`に変わります。ccamはこれを、サインインがどう終わったかではなく、アカウントに保存されたトークンから判断します。サインインを始めると、そのサーバーの既存のトークンがまず無効になるので、ccamはアカウントにトークンがないサーバーに限ってサインインを始め、始める直前にもう一度それを確かめます。アカウントのサインイン情報を読めない場合は、サインインを始めずにその行を失敗にします。トークンを保存した後でサーバーのアドレスが変わった場合など、ccamがサインインを始める前からアカウントにトークンがあるサーバーには、リンクは出ず、行に`has a token already; sign in again with /mcp in Claude Code`と表示されます。

失敗した行には`✗`と、理由を示す1行が表示されます。開始から2分半もたたずにタイムアウトすることが3回続いた場合も、行はこうして終わります。`x`は次の確認までそのサインインをスキップし、`r`はすべてのアカウントを確認し直して、失敗した行とスキップした行をもう一度始めます。

claude.aiのコネクターはClaudeアカウントに付いているので、同じClaudeアカウントであるアカウント同士は、コネクターの行を1つ共有します。そのリンクは、その時点でブラウザーがログインしているclaude.aiアカウントをサインインさせるため、行にはどのアカウントを使うかが表示されます（`sign in to claude.ai as me@work.example first`）。また、`o`はコネクターのリンクを対象外にするので、1つずつ`Enter`で開いてください。ccamにはコネクターのサインインが終わったかどうかがわかりません。`Enter`で開くと状態は`open link`から`opened`に変わり、サインイン済みのコネクターは次の確認で一覧から消え、次にClaude Codeを起動したときから使えます。

SSHで接続したマシンでは、ブラウザーは別のコンピューターで動いています。承認するとブラウザーは`http://localhost:…/callback?code=…&state=…`というアドレスに移りますが、このページは読み込まれません。タブには`On a remote machine, press p and paste the address from the browser after approving.`と表示されます。`p`はそのアドレスを受け取り、待機中のサインインに渡します。ccamはまず、そのアドレスが選択中の行の現在のリンクのものかを確かめ、ほかの行のものや期限切れのリンクのものは`this redirect URL belongs to another sign-in or an expired link`と表示して受け付けません。コネクターには貼り付けるアドレスがありません。

ほかのタブを見ている間も、サインインは動き続けます。止まるのはダッシュボードを閉じたときで、アカウントの追加やログインのためにターミナルを明け渡したときも止まります。確認できなかったアカウントについては、一覧の下に`could not check: claude mcp list did not finish within 1m0s`のような行が表示されます。サインインが必要なものがなければ、タブには`Every account is signed in to every MCP server it loads.`と表示されます。

## Settingsタブ

Settingsタブには、1つのアカウントではなく、すべてのアカウントに共通する設定が並びます。`↑`/`↓`で6つの行の間を移動し、`Enter`でカーソルのある行を変更します。変更はそのつど`config.toml`に保存され、ステータスラインに何が変わったかが表示されます。

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 How ccam chooses accounts and what it does at a usage limit.

 Priority
 ❯ [✔] Use priorities        lowest priority number first (p on Accounts)

 Choose accounts by
   (●) Most room now         the least 5-hour use, then weekly
   ( ) Weekly reset soonest  waste no weekly quota
   ( ) 5-hour reset soonest  waste no 5-hour quota
   ( ) Even weekly use       the most weekly quota left per day

 At a usage limit
   [ ] auto_switch           move a session to another account with room

 enter to change · ↑/↓ to move · ? for shortcuts
```

- `Use priorities`は、`use_priority`のオンとオフを切り替えます。アカウントの番号はAccountsタブの`p`で設定し、この行が有効なあいだだけ番号が働きます（[優先順位](/docs/account-selection#priority)）。ステータスラインには`priority is on: the lowest number with room goes first`または`priority is off: accounts are chosen by usage alone`と表示されます。
- `Choose accounts by`の下の4つの行は[戦略](/docs/account-selection#choosing-by-usage)で、印の付いた行が今使われている戦略です。ほかの行で`Enter`を押すとその戦略を選び、`auto_strategy`として保存します。`Most room now`は`headroom`、`Weekly reset soonest`は`expiring-weekly`、`5-hour reset soonest`は`expiring`、`Even weekly use`は`balance`です。`headroom`がデフォルトなので、`Most room now`を選ぶと`auto_strategy`はファイルから削除されます。ステータスラインには、たとえば`accounts are now chosen by weekly reset soonest (expiring-weekly)`と表示されます。印の付いた行で`Enter`を押しても、何も書き込みません。`config.toml`にccamが知らない`auto_strategy`がある場合は、どの行にも印が付かず、どれかの行を選ぶとその値が置き換えられます。
- `auto_switch`は、同名の設定を有効または無効にします（LinuxとmacOS）。無効にするときは、`Enter`を押すとすぐに切り替わります。有効にするときは、セッションをアカウント間で移すことになるため、先に確認します。それがAnthropicの規約に沿うかどうかは自分で判断します（[詳細](/features/auto-switch#anthropic-s-terms)）。そのあとに起動したセッションから反映されます。Windowsではこの設定は無視されます。行は薄い色で表示されて`ignored on Windows`と示され、`Enter`を押すとその旨が表示されるだけで、何も保存しません。

## グループの変更

Groupsタブで`Enter`を押すとエディターが開きます。左に項目、右にアカウントが並び、`Tab`で左右の列を移動し、`Space`でオン・オフを切り替えます。いずれかのアカウントがすでに別のグループから受け取っている項目は、理由とともにグレー表示になります。同じ項目を二重に受け取ることになるアカウントも同様です。1つの項目は1つのグループからしか受け取れません。`Enter`を押すと計画が表示されます。

```console
 ──────────────────────────────────────────────────────────────────────────────
  Groups of side

  ● side  +history (group team)
    ⎿  link     projects, history.jsonl: profiles/side → groups/team

  Do you want to apply this plan?
  ❯ 1. Yes
    2. No
```

ファイルがグループのコピーと異なる場合、ccamはまずどうするかを尋ねます（グループのものを残す、自分のものを使う、マージする）。そのあと、変更は[`ccam group`](/features/share)と同じコードを使ってバックグラウンドで進みます。最初に設定を保存し、各アカウントのデータを順に移し、元のファイルは`.ccam-backup/`に移します。MCPの共有から抜けるアカウントの`.claude.json`には、グループのサーバーが残ります。

実行中のアカウントのデータを動かすことになる変更は、そのアカウント名を表示して受け付けません。計画を開いている間にアカウントが起動した場合も同じです。別のccamプロセスがグループを変更したために古くなった計画も、`the groups changed while this plan waited; nothing was moved, make the change again`と表示して受け付けません。別のccamプロセスがグループを変更している最中は、新しい変更、名前の変更、削除のどれを選んでも`another ccam process is changing the groups right now`と表示されます。変更が途中で止まった場合は、Healthタブの`F`（または`ccam doctor --fix`）がその変更を最後まで終えるまで、これらの操作は始まりません。

## アカウントの追加

`a`を押すと、ターミナルで`ccam add`を実行したときと同じウィザードが開きます。

1. アカウント名。
2. サインインの方法。Claudeのサブスクリプションで今すぐ（ブラウザーで）ログインするか、[APIキー](/features/api)を使うか、Claudeのサブスクリプションであとでログインするかを選びます。
3. APIキーの場合は、起動のたびにccamがキーを読み取る場所（`env:NAME`か`command:COMMAND`）、エンドポイント、キーの送り方、モデル。
4. 参加するグループ（`default`にはチェックが入っています）。グループがまだない場合は、`default`グループで共有する項目。
5. 必要なら、ショートカットコマンド。
6. 確認用のまとめ。

`Esc`で前の手順に戻り、最初の手順ではウィザードを閉じます。

## アカウントの削除

`x`を押すと、何かを実行する前に、Noを選んだ状態で確認を求め、削除で何が起きるかを示します（`It is logged out first (its login is revoked), then its folder goes to ccam's trash; the groups' shared files stay.`）。APIキーのアカウントには取り消すログインがありません。また、同じログインを別のアカウントも使っている場合はログアウトしません。インポートしたアカウントは、フォルダーがそのまま残ります（`It was imported, so its folder /home/me/.claude stays where it is: it leaves its groups first and keeps a copy of what they share, then ccam forgets it.`）。

## 色

配色はClaude CodeのターミナルUIでの色の役割に合わせているので、Claude Codeと並べても違和感がありません。グループ名には、名前から決まる色が付きます。ccamはターミナルに背景色を問い合わせ、ライトテーマかダークテーマを選びます。自分で指定するときは、`config.toml`の先頭、最初の`[[group]]`、`[[profile]]`、`[[folder]]`より上に書きます。

```toml
theme = 'dark'   # auto (default), dark, light, dark-daltonized, light-daltonized, dark-ansi, light-ansi
```

`-daltonized`のテーマは赤と緑を見分けにくい色覚向けで、`-ansi`のテーマはターミナル自体の16色を使います。`NO_COLOR`を設定すると色を付けません。

## ~/.claudeに増えたものをコピーする

ツールによっては、スキル、プラグイン、フック、MCPサーバーを`~/.claude`と`~/.claude.json`にインストールします。素の`claude`はこれらを読み込みますが、ccamのアカウントは読み込みません。ダッシュボードを開くたびに、ccamはバックグラウンドでこれらのファイルを前回確認した内容と比べます。アカウントに届けるべき新しいものがあれば、ほかのダイアログが開いていないときに一度だけ尋ねます。

```console
 ──────────────────────────────────────────────────────────────────────────────
  ~/.claude changed

  Since ccam last looked, ~/.claude gained:
    skills/        new: find-skills, review
    settings.json  adds hooks.SessionStart
    MCP servers    new: linear
  Copy them into every account (personal, work, side)?

  ❯ 1. Copy into every account
    2. No, skip these changes
```

- `1`でコピーします。各項目は、それを共有するグループに入るので、メンバー全員に一度で届きます。どのグループからもその項目を受け取らないアカウントには、そのアカウントのフォルダーに入ります。ステータスラインに、どのアカウントに入ったかが表示されます。
- `2`は、`~/.claude`の今の内容を記録するだけで、何もコピーしません。`skipped; ccam asks again when ~/.claude changes`と表示されます。
- `Esc`はダイアログを閉じるだけで、何も記録しません。次にダッシュボードを開いたときに、もう一度尋ねます。

最初のときは、ccamにまだ記録がないので、ダイアログのタイトルは`Copy from ~/.claude`になり、`~/.claude`にあってアカウントにないものを一覧にします。何も変わらない場合、ダッシュボードは何も尋ねません。

コピーするのは、`settings.json`、`keybindings.json`、`CLAUDE.md`、フォルダーの`agents`、`commands`、`skills`、`plugins`、`output-styles`、`rules`、そして`~/.claude.json`にあるユーザーのMCPサーバーです。つまり、[グループ](/features/share)が共有できる項目から会話履歴を除いたものです。`~/.claude`から削除されたものは削除せず、`hooks/`、`skills/synced/`、ログインのトークンはコピーしません。

- アカウントが変更したファイルは、そのまま残ります。ccamがファイルを置き換えるのは、アカウントにあるコピーが、ccamが`~/.claude`で最後に見たものと同じ間だけです。そうでなければ、ステータスラインの最後に`1 file differs in the accounts and stays as it is`と表示されます。`settings.json`と`keybindings.json`は置き換えず、マージします。新しいキーを追加し、アカウント自身の値を優先します。プラグインのレジストリにあるパスは、グループまたはアカウントのフォルダーを指すように書き換えます。
- プラグインのマーケットプレイス（`plugins/marketplaces/<name>`）は1つのチェックアウトなので、ccamは丸ごと更新するか、まったく更新しないかのどちらかです。更新するのは、アカウントにあるマーケットプレイスの全体が、ccamが`~/.claude`で最後に見たものと同じ間だけです。アカウントがファイルを1つでも変更していれば、マーケットプレイス全体がアカウントにあるままで残ります。ccamが以前に見たマーケットプレイスがアカウントになければ、何もコピーしません。`~/.claude`に新しく増えたマーケットプレイスは、すべてのアカウントに届きます。
- 置き換えるかマージするファイルは、先にそのグループまたはアカウントのフォルダーの`.ccam-backup/<time>/`にコピーします。
- 実行中のアカウントの`.claude.json`は、Claude Codeも書き込むおそれがあるあいだは書き込みません。MCPサーバーは待機し、ステータスラインに`MCP servers wait until no session runs in side`と表示されます。セッションが終わったあとの最初のダッシュボードで、もう一度尋ねます。
- `~/.claude`と`~/.claude.json`は読み取るだけです。ccamは記録を`~/.local/state/ccam/claude-home.json`に残します。

## 安全性と特殊なケース

- ダッシュボードはコマンドと同じ関数を呼び出すので、規則はすべてそのまま当てはまります。データを動かす前に計画を示すこと、実行中のアカウントへの変更を拒否すること、バックアップを取ること、ログイントークンがアカウントの外に出ないことです。
- ダッシュボード自体にはドライランがありません。名前を付けない`ccam --dry-run`は、このフォルダーのアカウントがどう起動するかを表示します。アカウントで`o`を押すと、その起動だけをドライランで確認できます。
- Claude Codeが起動する前や、ログインが始まる前に、ターミナルは元の状態に戻ります。
- ダイアログを出すには画面が小さすぎる場合、まずタブの行を減らします。行は折り返さず、`…`で切り詰めます。高さが足りない画面では、次に空行とタブの説明を省くので、キーのヒントの行は見えたままです。40列未満または8行未満では、ダッシュボードは`Too small: ccam needs 40x8 (now 36x7)`だけを表示します。
- 変更、削除、アップデート、修復の適用中に`Ctrl+C`を押すと、ccamはその完了を待ってから終了します。ステータス行には`ccam quits when it is done.`と表示されます。
- `U`でccamを更新したあとは、アカウントの追加やログインからダッシュボードに戻っても、更新の案内は再表示されません。

## 関連項目

- [アカウント間の共有](/features/share)
- [アカウントの切り替え](/features/launch)
- [アカウントの追加](/features/accounts)
- [すべてのアカウントの使用量](/features/usage)
