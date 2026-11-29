---
title: "更新 ccam"
description: "ccam update 在通过 SHA-256 校验后，用最新的 GitHub 发布版本替换 ccam；--check 只报告，--version 安装指定的发布标签。"
updated: 2026-11-29
order: 18
translation: machine
sourceHash: "528c176166d9"
---

`ccam update` 从 GitHub 下载 ccam 的发布版本，用这个版本的 `checksums.txt` 校验，再通过一次重命名替换正在运行的可执行文件。如果你是用安装脚本或从压缩包安装的 ccam，就用它来更新。[仪表盘](/features/dashboard)每次打开时也会向 GitHub 查询最新版本，并提供 `U` 键来更新：按下后先询问，再执行相同的步骤。其他命令从不连接 GitHub，所以离线时也照常工作。

## 用法

### 安装最新版本

```sh
ccam update
```

`ccam update` 向 GitHub 查询最新版本，下载、校验，然后替换 ccam：

```console
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.4.0 → 0.5.0 (/home/you/.local/bin/ccam)
```

没有更新的版本时，ccam 打印 `ccam 0.4.0 is up to date.`，不做任何更改。

### 检查是否有新版本

```sh
ccam update --check
```

`--check` 只告诉你是否有更新的版本，不下载任何内容：

```console
$ ccam update --check
ccam 0.5.0 is available (you have 0.4.0). Run `ccam update`.
```

### 安装指定版本

```sh
ccam update --version v0.3.0
```

`--version` 安装你指定的版本，可以比当前版本新，也可以比它旧，所以回退版本也用它。标签必须形如 `vMAJOR.MINOR.PATCH`，可以带预发布或构建后缀；开头的 `v` 可以省略。其他形式都会失败，例如 `--version takes a release tag such as v0.3.0, not "1.2"`。如果指定的正是你当前的版本，ccam 会打印 `ccam 0.4.0 is already installed.` `--check` 和 `--version` 不能同时使用。

### 预览更新

```sh
ccam --dry-run update
```

使用 `--dry-run` 时，ccam 会查询最新的标签（除非 `--version` 已指定），并对可执行文件做同样的检查，然后打印它将下载、校验和替换的内容，但不实际下载：

```console
$ ccam --dry-run update
Would update ccam 0.4.0 → 0.5.0:
  download  https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
  verify    with https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/checksums.txt
  replace   /home/you/.local/bin/ccam
```

## 工作原理

ccam 先校验下载的内容，再去动已安装的可执行文件，并且只用一次重命名完成替换。启动 Claude Code 时，这些代码一行都不会运行。

1. ccam 找到正在运行的可执行文件，解析符号链接得到它的真实路径。被替换的就是这个真实路径上的文件。
2. 不带 `--version` 时，ccam 请求 `<releases>/latest` 但不跟随重定向，从 `Location` 响应头（`…/tag/v0.5.0`）中读出标签。这里用的是发布页面而不是 GitHub API，所以不受 API 每小时 60 次请求的限制。查询在 10 秒后超时。
3. ccam 用严格的格式检查标签。标签会出现在下载 URL 和打印出来的 shell 命令中，所以含有 `/`、`%`、空格或 shell 特殊字符的标签都通不过。然后 ccam 把它与正在运行的版本比较；预发布版本排在对应的正式版本之前。
4. ccam 判断它到底能不能替换这个可执行文件（见下文）。
5. ccam 同时下载 `ccam_<os>_<arch>.tar.gz`（Windows 上是 `ccam_windows_<arch>.zip`）和 `checksums.txt`，两者共用 2 分钟时限。每个下载的上限为 256 MB。
6. 在做任何其他事之前，压缩包的 SHA-256 必须与 `checksums.txt` 中对应的那一行一致。缺少这一行或校验和不同，都会中止更新，并显示 `nothing was changed`。
7. ccam 读取压缩包，取出第一个名为 `ccam` 的普通文件（Windows 的 zip 中则是 `ccam.exe`）。目录、链接和其他条目都会忽略，可执行文件的上限同样为 256 MB。
8. ccam 把新的可执行文件写入旁边的临时文件 `.ccam.tmp*`，沿用旧文件的权限位，刷新到磁盘后再重命名，覆盖旧文件。

环境变量 `CCAM_RELEASES_URL` 可以替换 `https://github.com/jhyunwoo/ccam/releases`，用于镜像或测试。它的结构必须相同：`<url>/latest` 重定向到 `<url>/tag/<tag>`，资源文件位于 `<url>/download/<tag>/<asset>`。

从查询标签到重命名的完整流程：

<!-- motion:update-pipeline -->

压缩包和 `checksums.txt` 并行下载，校验和一致之前不会写入任何内容。重命名是原子操作，所以即使崩溃或磁盘已满，留下的也只会是旧的或新的可执行文件，绝不会是半个。`~/.local/bin/ccwork` 这样的快捷命令是指向 ccam 可执行文件的符号链接，所以不需要任何改动就会运行新版本。

在 Windows 上，正在运行的程序文件不能替换或删除，只能重命名。ccam 把新的可执行文件写入 `ccam.exe.new`，把正在运行的 `ccam.exe` 重命名为 `ccam.exe.old`，再把新文件重命名为 `ccam.exe`。如果最后一步失败，旧的可执行文件会改回原名。下一次更新会删除能删掉的 `ccam.exe.old` 文件；如果仍有会话在运行更早的 `ccam.exe.old`，正在运行的可执行文件会改名为 `ccam.exe.old-<time>`。硬链接（而不是符号链接）形式的快捷命令（[快捷命令](/features/shortcuts)）会紧接着更新，所以它们也会运行新版本；这包括 ccam 为任何旧版本 ccam 创建的硬链接，而不只是刚被替换的那个可执行文件的硬链接。

### 由软件包管理的安装

从 `.deb` 安装的 ccam 归 apt 管理，绕过 apt 替换它，会让软件包数据库与实际文件不一致。下载之前，ccam 会检查这个可执行文件归谁管理：

<!-- motion:update-managed -->

1. 位于 `/usr/bin`、`/bin`、`/usr/sbin` 或 `/sbin` 中的可执行文件，视为由软件包管理。
2. 在其他位置，如果安装了 `dpkg` 且 `dpkg -S <path>` 成功，也视为由软件包管理。
3. 否则，ccam 会在可执行文件旁边创建并删除一个临时的 `.ccam-update-*` 文件，确认自己能在那里写入。

对于由软件包管理的可执行文件，ccam 会停止，并打印用 apt 更新的步骤：

```console
$ ccam update
ccam: /usr/bin/ccam was installed by a package, so `ccam update` leaves it alone.
To update the .deb, download ccam_0.5.0_linux_amd64.deb from https://github.com/jhyunwoo/ccam/releases/tag/v0.5.0 and run:
  sudo apt install ./ccam_0.5.0_linux_amd64.deb
Or install a copy in ~/.local/bin with the install script:
  curl -fsSL https://ccam.dev/install.sh | sh
```

在 Linux 以外的系统上，只打印安装脚本那一行：Windows 上是 `irm https://ccam.dev/install.ps1 | iex`。如果文件夹不可写，ccam 会建议重新运行安装脚本，它会把 ccam 安装到 `~/.local/bin`。

## 安全性与边界情况

- 开发构建报告的版本是 `dev`，没有可以比较的发布版本，所以 `ccam update` 和 `ccam update --check` 不接受它。`ccam update --version vX.Y.Z` 可以在它之上安装一个发布版本。用 `go install` 构建的版本，参见[安装 ccam](/docs/install#other-ways-to-install)。
- 下载失败、缺少适用于你平台的资源文件，或者校验和不一致，都不会改动已安装的可执行文件。
- 不存在的版本会失败，并显示 `there is no release <tag>`。如果 GitHub 以 HTTP 403 或 429 拒绝请求，ccam 会说明这多半是速率限制，请你稍后再试。
- `--check` 只读取，不检查可执行文件是否由软件包管理，也不检查是否可写。
- 用 `--version` 指定较旧的标签，就可以回退版本。

## 相关内容

- [安装 ccam](/docs/install)
- [命令参考](/docs/commands)
- [常见问题](/docs/faq)
