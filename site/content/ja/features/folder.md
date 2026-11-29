---
title: "フォルダーごとのアカウント"
description: "ccam folderで、フォルダーとその下のすべてで使うアカウント（会社のコードならworkなど）を決めます。アカウント名なしでClaude Codeを起動したときに使われます。"
updated: 2026-11-29
order: 9
translation: machine
sourceHash: "c3c62f05b28d"
---

`ccam folder`は、フォルダーごとに使うアカウントを決めます（会社のコードなら`work`など）。`ccam folder work ~/code/company`を実行したあとは、`~/code/company`とそのサブフォルダーでアカウント名を指定せずに起動すると、`work`アカウントでClaude Codeが起動します。そのフォルダーの外では、これまでどおりデフォルトのアカウントが起動します。`ccam personal`や、`ccpersonal`のようなショートカットでアカウントを指定した場合は、常にそのアカウントが起動します。

## 使い方

### フォルダーのアカウントを設定する

```sh
ccam folder work ~/code/company
ccam folder personal
```

`ccam folder work ~/code/company`は、`~/code/company`とその下にあるすべてのフォルダーのアカウントを`work`にします。アカウントは名前か番号で、フォルダーは相対パスか絶対パスで指定します。2行目のようにフォルダーを省略すると、現在のフォルダーが対象になります。ccamはシンボリックリンクを解決したパスでフォルダーを保存します。同じフォルダーをもう一度設定すると、アカウントが上書きされます。`--dry-run`を付けると、変更内容を表示するだけで保存はしません。

```console
$ ccam folder work ~/code/company
✓ /home/me/code/company → work
  ccam without an account name starts work here and in every folder below.
```

### フォルダーを確認する

```sh
ccam folder
```

引数なしの`ccam folder`は、アカウントを設定したフォルダーの一覧に続けて、現在のフォルダーで起動したときに使われるアカウントと、その理由を表示します。

```console
$ cd ~/code/company/api && ccam folder
/home/me/code/company → work

Here (/home/me/code/company/api): work, set for /home/me/code/company
```

### フォルダーのアカウントを解除する

```sh
ccam folder --remove ~/code/company
```

`--remove`は、指定したフォルダーそのもののエントリーを削除します。フォルダーを省略すると、現在のフォルダーが対象です。親フォルダーからアカウントを受け継いでいるだけのサブフォルダーで実行すると、ccamはその親フォルダーを示し、何も削除しません。

### フォルダーでClaude Codeを起動する

```sh
cd ~/code/company/api && ccam -p "summarise the open issues"
```

`~/code/company`の中なら、このコマンドは`work`アカウントで実行されます。フォルダーのアカウントを使うのは、次の起動です。

- `ccam -p "…"`をはじめ、最初の引数がClaude Codeのオプションである起動
- 名前なしの`ccam run`と、`ccam --dry-run`
- `ccam --fallback -p "…"`の最初の試行
- ダッシュボード（`ccam`だけ）。フォルダーのアカウントにカーソルを置いた状態で開きます。シンボリックリンクを通ってそのフォルダーに来た場合も同じです

## しくみ

フォルダーの設定は、1つのフォルダーにつき1つの`[[folder]]`エントリーとして`~/.config/ccam/config.toml`に保存されます。このファイルは、どの起動でももともと読み込まれます。

```toml
[[folder]]
path = '/home/me/code/company'
account = 'work'
```

1. `ccam folder`は、シンボリックリンクを解決したフォルダーの絶対パスを保存します。同じフォルダーをもう一度設定すると、アカウントが上書きされます。
2. 名前なしで起動すると、フォルダーのエントリーを確認します。エントリーが1つもなければ、すぐにデフォルトのアカウントを使います。
3. エントリーがあれば、作業ディレクトリを各`path`と文字列として比較します。一致するのはそのフォルダー自体かその下のフォルダーだけで、同じ文字で始まるだけのフォルダーは一致しません（`/code/company`は`/code/companyx`を含みません）。最も深いエントリーが優先されるので、`~/code`を`personal`にしたまま、`~/code/company`を`work`にできます。
4. 作業ディレクトリがそのままではどれにも一致しない場合に限り、ccamはそのシンボリックリンクを解決して、もう一度比較します。
5. WindowsとmacOSでは、それぞれのファイルシステムが通常そうであるように、大文字と小文字を区別せずに比較します。

`config.toml`以外のファイルは読まないので、フォルダー内で起動しても、測定できるほどの時間は増えません（エントリーの有無にかかわらず4.0ミリ秒。`hyperfine`で300回計測）。

## 安全性と特殊なケース

- `ccam rename`はフォルダーのエントリーを新しい名前に引き継ぎ、`ccam remove`は削除したアカウントのエントリーを削除します。
- アカウントがもう存在しないエントリーがあると、そのフォルダーでの名前なしの起動は`<folder> is set to account "<name>", which does not exist. Change it with ccam folder`と表示して止まります。`ccam doctor`は、そのようなエントリーと、フォルダーがなくなったエントリーを報告します。
- `ccam next`は順番か使用量でアカウントを選び、フォルダーは見ません。

## 関連項目

- [アカウントの切り替え](/features/launch)
- [ショートカットコマンド](/features/shortcuts)
- [アカウントの追加](/features/accounts)
- [コマンドリファレンス](/docs/commands)
