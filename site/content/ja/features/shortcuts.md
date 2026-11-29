---
title: "ショートカットコマンド"
description: "ccam shortcutで、アカウントにccworkのような専用のコマンドを付けます。~/.local/binのリンクは、ccam shims installで作り直せます。"
updated: 2026-11-29
order: 8
translation: machine
sourceHash: "c0028a6ba8c7"
---

ショートカットは、特定のアカウントでClaude Codeを起動する、自分で名前を付けたコマンドです。`ccwork --resume`は`ccam work --resume`と同じ動作をします。実体は`~/.local/bin`にあるccamへのリンクなので、bash、zsh、スクリプトなど、`PATH`からプログラムを実行するものならどこでも使えます。ショートカットは必須ではありません。よく起動するアカウントに作っておくと便利です。

## 使い方

### ショートカットを作る

```sh
ccam shortcut work ccwork
ccam shortcut 2 ccside
ccam add side --shortcut ccside
```

`ccam shortcut work ccwork`は、`work`アカウントでClaude Codeを起動するコマンド`ccwork`を作ります。`ccam shortcut 2 ccside`は、番号2のアカウントについて同じことをします。アカウントを追加するときは、`--shortcut`でショートカットも同時に作れます。

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

ショートカットは1アカウントにつき1つまでで、`~/.config/ccam/config.toml`に`shortcut`として保存されます。`ccam add`のウィザードは`Create a shortcut command for <name>? [y/N]`と尋ね、続けて`Shortcut name [cc<name>]:`と尋ねます。ウィザードを使わない場合、`ccam add`がショートカットを作るのは`--shortcut`を付けたときだけです。`ccam list`には各アカウントのショートカットが表示され、ない場合は`-`と表示されます。

名前の規則は次のとおりで、この順に確認されます。

- `a-z`、`0-9`、`.`、`-`、`_`からなる1〜64文字で、先頭が英字か数字であること
- `ccam`、`claude`、または`run`や`usage`のようなccamのコマンドでないこと
- ほかのアカウントのショートカットでないこと
- `~/.local/bin`にある既存のファイルと同じ名前でないこと。ただし、ccamが作ったリンク（このアカウント自身のショートカットなど）は除きます
- `PATH`上にある別の実行ファイルの名前でないこと

`config.toml`も、読み込むときに同じ規則で確認されます。ショートカットを手で編集して、パターンに合わなくなったり、`claude`や`ccam`になったり、2つのアカウントで使われたりした場合は、直すまでは、どのコマンドもそのアカウント名を示すメッセージを表示して失敗します。

`--dry-run`を付けると、`ccam shortcut`は名前を確認して`Would set the shortcut of work to ccwork.`と表示するだけで、保存もリンクもしません。

### ショートカットの確認、名前の変更、削除

```sh
ccam shortcut work
ccam shortcut work ccw
ccam shortcut work --remove
```

コマンド名を付けずに`ccam shortcut work`を実行すると、アカウントのショートカットを表示します。新しいコマンド名を指定すると、ショートカットの名前が変わります。このとき、ccamは古いリンクを削除し、新しいリンクを作ります。`--remove`は、ショートカットとそのリンクを削除します。`--dry-run`を付けた削除は`Would remove ccwork, the shortcut of work.`と表示するだけで、何も変更しません。

```console
$ ccam shortcut work ccw
✓ shortcut for work: ccw (was ccwork)
$ ccam shortcut work --remove
✓ ccw removed; work has no shortcut now
$ ccam shortcut work
work: none (add one with `ccam shortcut work ccwork`)
```

コマンド名と`--remove`を同時に指定すると、`give a command or --remove, not both`と表示して止まります。今と同じ名前を設定すると`work: ccwork (unchanged)`と表示し、リンクがなければ作り直します。

### ショートカットを使う

```sh
ccwork -p "summarise" --output-format json
```

ショートカットは、`ccam <name>`が名前のあとにある引数を扱うのと同じように、すべての引数をClaude Codeに渡します。`--dry-run`や`--help`も例外ではありません。起動内容を事前に確認するには、`ccam --dry-run work`を使ってください。

### リンクを作り直す

```sh
ccam shims install
```

`ccam shims install`は、足りないショートカットのリンクをすべて作り、古くなったリンクを、このコマンドを実行したccamのバイナリに向け直します。ccamを移動したあとなどに使います。あるショートカットの場所に別のファイルがあっても、ほかのショートカットの処理は止まりません。引数は取らず、`--dry-run`は`` ccam: --dry-run is not supported by `ccam shims install`; nothing was changed ``と表示して拒否します。

## しくみ

ccamはショートカットの名前を保存する前に、binフォルダーと、`PATH`上のほかのすべてのフォルダーと照らし合わせて確認します。

<!-- motion:shortcuts-check -->

名前は上から順に確認を通っていきます。各確認の横には、そこで拒否される名前の例を示しています。`Work`はパターンに合わず、`run`はccamのコマンド、`ccside`はほかのアカウントのもの、`ccfile`は`~/.local/bin`にある既存のファイルで、`git`は`/usr/bin/git`を隠してしまいます。すべての確認を通った名前だけが保存され、リンクされます。

1. ccamは名前を`^[a-z0-9][a-z0-9._-]{0,63}$`と照合し、続いてccam自身のコマンド名、ほかのアカウントのショートカットと照合します。`~/.local/bin/<name>`を確認し、`PATH`上のそれ以外の各フォルダーでは、ccamへのリンクではない同じ名前の実行ファイルがあれば拒否します。
2. 一時ファイル、`fsync`、`rename`を使って`config.toml`を保存します。
3. 古いショートカットのリンクを削除します。ただし、それがccamへのリンクである場合だけです。
4. 設定済みのショートカットをすべて名前順にたどり、足りないリンクを作ります。リンクは、ccamのバイナリの実際のパスを指すシンボリックリンクです。あるショートカットの場所に別のファイルがあっても、ほかのショートカットの作成は止まりません。エラーには、作れなかったショートカットがすべて示されます。

ccamは、作成したすべてのリンクと、各リンクが実行するバイナリを`~/.local/state/ccam/shortcuts.json`に記録します。リンクがccamのパスを指している場合か、リンクとccamのパスが同じファイルに解決される場合、そのリンクはccam自身のものとみなされます。記録済みのリンクのうち、その後バイナリが移動または置き換えられたもの（ccamのバイナリを別のフォルダーに移した、再インストールしたなど）は古くなったリンクで、ccamはそのリンクを実行中のccamのバイナリに向け直します。インストールされている別のccamのコピーを指す記録済みのリンクは、そのまま残します。削除と上書きの確認はすべてこれらの判定を通るので、自分で置いたccamのコピーや自分で作ったリンクのように、ccamが作っていないファイルに触れることはありません。

ショートカットを実行したとき、ccamに必要なのは入力された名前だけです。

<!-- motion:shortcuts-link -->

シェルが`PATH`上で`ccwork`を見つけ、カーネルがリンクをたどってccamのバイナリを起動します。このとき、起動時の名前（`argv[0]`）は`ccwork`のままです。`ccam`以外の名前で起動されたccamは、`config.toml`を一度読み込み、`shortcut`がその名前になっているアカウントを探します。その後は読み込み済みの設定を使って[`ccam <name>`](/features/launch)と同じ手順をたどり、引数をそのまま`claude`に渡します。

シェルのエイリアスやラッパースクリプトではなくシンボリックリンクを使うのは、すべてのシェルとスクリプトで動き、余分なシェルの起動（約1〜2ミリ秒かかります）を避けられ、起動時に読むファイルも1つのままで済むからです。`scripts/perf-check.sh`は、`ccam <name>`と同じ10ミリ秒（p95）の上限に照らして、`hyperfine`でショートカットを計測します。

### Windowsの場合

Windowsでのショートカットは、`%USERPROFILE%\.local\bin`にある`ccwork.exe`です。ccamはアカウントを探す前に（大文字と小文字を区別せずに）`.exe`を取り除くので、`ccwork`、`ccwork.exe`、`CCWORK.EXE`のどれでも`work`が起動します。ccamはまずシンボリックリンクを作ろうとします。Windowsでこれができるのは、開発者モードのときか管理者の場合です。その権限がなければハードリンクを作ります。これは同じ`ccam.exe`ファイルに付けた2つ目の名前で、特別な権限は要りません。ハードリンクは、`ccam.exe`と同じファイルであればccam自身のものとみなされます。

ハードリンクは常に作成元のファイルを実行します。そのため`ccam update`は、`ccam.exe`の場所に新しいファイルを置いたとき、ハードリンクのショートカットをすべて作り直し、`✓ shortcut ccwork renewed`と表示します。`install.ps1`をもう一度実行した場合も、`ccam shims install`を通じて同じことが行われます（`OK 2 shortcuts now run the new ccam`）。古いバージョンのccamのコピーになっているショートカットについては、`ccam shims install`と`ccam doctor --fix`も同じことをします。名前の確認では、ほかの`PATH`フォルダーで、`PATHEXT`の各拡張子（`.exe`、`.cmd`など）を付けた`<name>`を探します。

ショートカットはシェル（PowerShell、cmd.exe、Git Bash）で入力してください。エクスプローラー、［ファイル名を指定して実行］ダイアログ、`Start-Process`から開いたシンボリックリンクは、ただの`ccam`として起動するので、アカウントではなくダッシュボードが開きます。

## 安全性と特殊なケース

- **どのアカウントのものでもないリンク。** `config.toml`の`shortcut`を手で編集したあとなどに、`~/.local/bin`にあるccamへのリンクの名前をどのアカウントも使っていない場合、ccamはデフォルトのアカウントで代用せず、`` ccam: ccold is not the shortcut of any account (see `ccam list`, `ccam shortcut`) ``と表示して止まります。`ccam shortcut`で名前を設定し直すか、リンクを削除してください。
- **既存のファイル。** ccamは、自分が作っていないファイルを置き換えることはありません。`ccam shims install`は`<path> already exists and is not a ccam link, so it was left alone`と報告したうえで、ほかのリンクは作ります。この場合、`ccam add`と`ccam import`は`shortcut: ccwork (not created; see above)`と表示します。
- **ccamのバイナリを移動した場合。** ccamのバイナリを移動すると、ccamが作ったリンクは存在しないパスを指すようになります。`ccam shims install`（または`ccam doctor --fix`）を実行すると、そのコマンドを実行したccamのバイナリにリンクを向け直します。
- **名前の変更と削除。** `ccam rename`ではショートカットの名前は変わらず、リンクも動き続けます。リンクはccamを指していて、ccamが`config.toml`で名前を調べるからです。`ccam remove`はアカウントのリンクを削除します。`ccam shortcut <account> <new>`は、新しいリンクを作る前に古いリンクを削除します。
- **PATH。** リンクを作ったときに`~/.local/bin`が`PATH`に含まれていなければ、ccamは`Note: /home/me/.local/bin is not in PATH. Add it to ~/.bashrc or ~/.zshrc:`に続けて、追加すべき`export PATH=...`の行を表示します。Windowsでは代わりに、ユーザーの`PATH`にフォルダーを追加するPowerShellの行を表示します。
- **あとから確認する。** `ccam doctor`は、`missing shortcuts in /home/me/.local/bin: ccwork`のような足りないショートカットと、古いバージョンのccamを実行するショートカットを報告し、フォルダーが`PATH`に含まれていなければ警告します。`ccam doctor --fix`は足りないリンクを作り、古くなったリンクを作り直しますが、`→ fixed`と表示するのは新しく作ったものについてだけです。まだインストールされている別のccamを実行するショートカットは動作するので、`ccam doctor`は情報として示すだけです。`ccam doctor --fix`はそのショートカットを、コマンドを実行したccamのバイナリに向け直します。`ccam add`と`ccam import`では``shortcut: ccwork (runs another ccam, <path>; `ccam doctor --fix` points it at this one)``と表示されます。

## 関連項目

- [アカウントの切り替え](/features/launch)
- [アカウントの追加](/features/accounts)
- [コマンドリファレンス](/docs/commands#shortcuts)
- [ccamのインストール](/docs/install)
