---
title: "ccamのアップデート"
description: "ccam updateは、SHA-256で検証してからccamをGitHubの最新リリースに置き換えます。--checkは確認のみ、--versionは指定したタグのリリースをインストールします。"
updated: 2026-11-29
order: 18
translation: machine
sourceHash: "528c176166d9"
---

`ccam update`は、GitHubからccamのリリースをダウンロードし、リリースの`checksums.txt`で検証してから、実行中のバイナリを1回のrenameで置き換えます。インストールスクリプトかアーカイブからccamをインストールした場合に使います。[ダッシュボード](/features/dashboard)も開くたびにGitHubに最新のリリースを問い合わせ、`U`キーでのアップデートを提案します。このキーを押すと、確認を求めてから同じ手順を実行します。ほかのコマンドはGitHubに接続しないので、オフラインでも同じように動きます。

## 使い方

### 最新のリリースをインストールする

```sh
ccam update
```

`ccam update`は、GitHubに最新のリリースを問い合わせ、ダウンロードして検証し、ccamを置き換えます。

```console
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.4.0 → 0.5.0 (/home/you/.local/bin/ccam)
```

新しいリリースがなければ、ccamは`ccam 0.4.0 is up to date.`と表示し、何も変更しません。

### 新しいリリースがあるか確認する

```sh
ccam update --check
```

`--check`は新しいリリースがあるかどうかを伝えるだけで、何もダウンロードしません。

```console
$ ccam update --check
ccam 0.5.0 is available (you have 0.4.0). Run `ccam update`.
```

### 指定したリリースをインストールする

```sh
ccam update --version v0.3.0
```

`--version`は、指定したリリースをインストールします。今のものより新しくても古くてもかまわないので、以前のバージョンに戻すときにも使えます。タグは`vMAJOR.MINOR.PATCH`の形式で、プレリリースやビルドの接尾辞を付けてもかまいません。先頭の`v`は省略できます。それ以外の形式を指定すると、`--version takes a release tag such as v0.3.0, not "1.2"`のようなエラーになります。今と同じバージョンを指定した場合は、`ccam 0.4.0 is already installed.`と表示します。`--check`と`--version`は同時に使えません。

### アップデートを事前に確認する

```sh
ccam --dry-run update
```

`--dry-run`を付けると、ccamは最新のタグを調べ（`--version`でタグを指定した場合を除きます）、バイナリについて同じ確認をしてから、ダウンロード、検証、置き換えの対象を表示します。ダウンロードはしません。

```console
$ ccam --dry-run update
Would update ccam 0.4.0 → 0.5.0:
  download  https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
  verify    with https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/checksums.txt
  replace   /home/you/.local/bin/ccam
```

## しくみ

ccamは、インストール済みのバイナリに手を付ける前にダウンロードしたものを検証し、1回のrenameでバイナリを置き換えます。これらの処理は、Claude Codeを起動するときには一切実行されません。

1. ccamは実行中のバイナリを見つけ、シンボリックリンクをたどって実際のパスを求めます。置き換えるのは、この実際のパスです。
2. `--version`がない場合、ccamはリダイレクトをたどらずに`<releases>/latest`にリクエストを送り、`Location`ヘッダー（`…/tag/v0.5.0`）からタグを読み取ります。GitHub APIではなくリリースのページを使うので、APIの1時間あたり60リクエストという制限は適用されません。この問い合わせは10秒でタイムアウトします。
3. タグを厳密なパターンで確認します。タグはダウンロードURLや表示されるシェルコマンドに入るので、`/`、`%`、空白、シェルの特殊文字を含むものは通しません。続いて、実行中のバージョンと比較します。プレリリースは、対応するリリースより前として扱います。
4. そもそもバイナリを置き換えてよいかを判断します（後述）。
5. `ccam_<os>_<arch>.tar.gz`（Windowsでは`ccam_windows_<arch>.zip`）と`checksums.txt`を同時にダウンロードします。制限時間は両方合わせて2分で、各ダウンロードの上限は256MBです。
6. ほかの処理に進む前に、アーカイブのSHA-256が`checksums.txt`の該当行と一致する必要があります。行がない場合やチェックサムが異なる場合は、`nothing was changed`と表示してアップデートを止めます。
7. アーカイブを読み、`ccam`という名前の最初の通常ファイルを取り出します（Windowsのzipからは`ccam.exe`）。ディレクトリ、リンク、そのほかの項目は無視し、バイナリにも256MBの上限があります。
8. 新しいバイナリを、古いファイルと同じ権限ビットで、バイナリの隣の一時ファイル`.ccam.tmp*`に書き込みます。ディスクにフラッシュしてから、古いファイルの上にrenameします。

環境変数`CCAM_RELEASES_URL`を設定すると、`https://github.com/jhyunwoo/ccam/releases`の代わりにそのURLを使います。ミラーやテスト用です。構成は同じでなければなりません。`<url>/latest`が`<url>/tag/<tag>`にリダイレクトし、アセットが`<url>/download/<tag>/<asset>`にある必要があります。

タグの問い合わせからrenameまでの全体の流れは次のとおりです。

<!-- motion:update-pipeline -->

アーカイブと`checksums.txt`は並行してダウンロードされ、チェックサムが一致するまで何も書き込まれません。renameはアトミックなので、クラッシュやディスクの容量不足が起きても、残るのは古いバイナリか新しいバイナリのどちらかで、中途半端なものが残ることはありません。`~/.local/bin/ccwork`のようなショートカットコマンドはccamのバイナリへのシンボリックリンクなので、何も変えなくても新しいバージョンが実行されます。

Windowsでは、実行中のプログラムのファイルは置き換えも削除もできず、名前を変えることしかできません。ccamは新しいバイナリを`ccam.exe.new`に書き込み、実行中の`ccam.exe`の名前を`ccam.exe.old`に変えてから、新しいファイルの名前を`ccam.exe`に変えます。最後の手順が失敗した場合は、古いバイナリの名前を元に戻します。次のアップデートでは、削除できる`ccam.exe.old`ファイルを削除します。以前の`ccam.exe.old`からまだセッションが動いている間は、代わりに実行中のバイナリの名前が`ccam.exe.old-<time>`になります。シンボリックリンクではなくハードリンクになっているショートカット（[ショートカットコマンド](/features/shortcuts)）はその直後に作り直されるので、これらも新しいバージョンを実行します。対象は、置き換えたばかりのバイナリのハードリンクだけでなく、ccamが作った、古いバージョンのccamのハードリンクすべてです。

### パッケージでインストールした場合

`.deb`からインストールしたccamはaptの管理下にあり、aptを通さずに置き換えると、パッケージのデータベースと実際のファイルが食い違ってしまいます。そこでccamは、ダウンロードする前にバイナリの所有者を確認します。

<!-- motion:update-managed -->

1. `/usr/bin`、`/bin`、`/usr/sbin`、`/sbin`にあるバイナリは、パッケージで管理されているとみなします。
2. それ以外の場所でも、`dpkg`がインストールされていて`dpkg -S <path>`が成功すれば、パッケージで管理されているとみなします。
3. どちらでもなければ、バイナリの隣に一時ファイル`.ccam-update-*`を作って削除し、そこに書き込めることを確かめます。

パッケージで管理されているバイナリの場合、ccamは止まり、aptでの手順を表示します。

```console
$ ccam update
ccam: /usr/bin/ccam was installed by a package, so `ccam update` leaves it alone.
To update the .deb, download ccam_0.5.0_linux_amd64.deb from https://github.com/jhyunwoo/ccam/releases/tag/v0.5.0 and run:
  sudo apt install ./ccam_0.5.0_linux_amd64.deb
Or install a copy in ~/.local/bin with the install script:
  curl -fsSL https://ccam.dev/install.sh | sh
```

Linux以外のシステムでは、インストールスクリプトの行だけが表示されます。Windowsでは`irm https://ccam.dev/install.ps1 | iex`です。フォルダーに書き込めない場合は、インストールスクリプトをもう一度実行するよう提案します。インストールスクリプトはccamを`~/.local/bin`にインストールします。

## 安全性と特殊なケース

- 開発版のビルドはバージョンを`dev`と報告し、比較するリリースがないので、`ccam update`と`ccam update --check`は受け付けません。`ccam update --version vX.Y.Z`なら、その上にリリースをインストールできます。`go install`で作ったビルドについては、[ccamのインストール](/docs/install#other-ways-to-install)を参照してください。
- ダウンロードに失敗した場合、使っているプラットフォーム用のアセットがない場合、チェックサムが一致しない場合は、インストール済みのバイナリはそのまま残ります。
- 存在しないリリースを指定すると、`there is no release <tag>`と表示して失敗します。GitHubがHTTP 403や429で拒否した場合、ccamはレート制限の可能性が高いことを伝え、しばらくしてから再試行するよう求めます。
- `--check`は読み取るだけです。バイナリがパッケージで管理されているか、書き込めるかは確認しません。
- 以前のバージョンに戻すには、`--version`に古いタグを指定します。

## 関連項目

- [ccamのインストール](/docs/install)
- [コマンドリファレンス](/docs/commands)
- [よくある質問](/docs/faq)
