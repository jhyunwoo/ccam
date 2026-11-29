---
title: "按文件夹使用账号"
description: "ccam folder 让一个文件夹及其下所有文件夹在不指定账号名启动 Claude Code 时使用同一个账号，例如公司代码使用 work。"
updated: 2026-11-29
order: 9
translation: machine
sourceHash: "c3c62f05b28d"
---

`ccam folder` 为文件夹指定账号，例如公司代码用 `work`：运行 `ccam folder work ~/code/company` 之后，在 `~/code/company` 或其子文件夹中，所有不指定账号名的启动都会以 `work` 启动 Claude Code。在这个文件夹之外，照旧启动默认账号。如果指定了账号，无论是用 `ccam personal` 还是 `ccpersonal` 这样的快捷命令，总是启动那个账号。

## 用法

### 为文件夹设置账号

```sh
ccam folder work ~/code/company
ccam folder personal
```

`ccam folder work ~/code/company` 让 `~/code/company` 及其下的所有文件夹使用 `work`。账号可以用名称或编号指定，文件夹可以是相对路径或绝对路径；像第二行那样不给出文件夹时，ccam 使用当前文件夹。ccam 保存的是解析掉符号链接之后的文件夹路径；再次设置同一个文件夹会替换它的账号。使用 `--dry-run` 时，ccam 只打印更改，不保存。

```console
$ ccam folder work ~/code/company
✓ /home/me/code/company → work
  ccam without an account name starts work here and in every folder below.
```

### 查看文件夹

```sh
ccam folder
```

不带参数的 `ccam folder` 会列出设置了账号的文件夹，然后显示在当前文件夹中启动时会用哪个账号，以及原因：

```console
$ cd ~/code/company/api && ccam folder
/home/me/code/company → work

Here (/home/me/code/company/api): work, set for /home/me/code/company
```

### 删除文件夹的账号

```sh
ccam folder --remove ~/code/company
```

`--remove` 只删除与这个文件夹完全对应的条目；不给出文件夹时，删除当前文件夹的条目。如果在一个只是从上层文件夹继承账号的子文件夹中运行，ccam 会指出那个上层文件夹，不删除任何内容。

### 在文件夹中启动 Claude Code

```sh
cd ~/code/company/api && ccam -p "summarise the open issues"
```

在 `~/code/company` 中，这条命令以 `work` 运行。以下启动会使用文件夹的账号：

- `ccam -p "…"`，以及其他第一个参数是 Claude Code 选项的启动
- 不带名称的 `ccam run`，以及 `ccam --dry-run`
- `ccam --fallback -p "…"` 的第一次尝试
- 仪表盘，即单独的 `ccam`，打开时光标停在文件夹的账号上，即使你是通过符号链接进入这个文件夹的

## 工作原理

每个文件夹对应 `~/.config/ccam/config.toml` 中的一个 `[[folder]]` 条目，而每次启动本来就要读取这个文件：

```toml
[[folder]]
path = '/home/me/code/company'
account = 'work'
```

1. `ccam folder` 把文件夹解析为绝对路径（解析掉符号链接）并保存。再次设置同一个文件夹会替换它的账号。
2. 不指定名称的启动会查看这些文件夹条目。没有任何条目时，直接使用默认账号。
3. 否则，它把工作目录与每个 `path` 按字符串比较：匹配文件夹本身或其下的文件夹，但不匹配只是开头字母相同的文件夹（`/code/company` 不包括 `/code/companyx`）。最深的条目优先，所以 `~/code` 可以用 `personal`，而 `~/code/company` 用 `work`。
4. 只有工作目录按原样什么都匹配不上时，ccam 才会解析它的符号链接，再比较一次。
5. 在 Windows 和 macOS 上，比较时不区分大小写，与这两个系统的文件系统通常的行为一致。

除了 `config.toml` 之外不读取任何文件，所以在文件夹中启动不会增加可测量的时间（无论有无条目都是 4.0 ms，`hyperfine`，300 次运行）。

## 安全性与边界情况

- `ccam rename` 会把文件夹条目改到新名称下，`ccam remove` 会删除被删账号的条目。
- 如果条目对应的账号已不存在，在这个文件夹中不指定名称的启动会停止：`<folder> is set to account "<name>", which does not exist. Change it with ccam folder`。`ccam doctor` 会报告这类条目，以及文件夹已不存在的条目。
- `ccam next` 按轮换或用量选择账号，不看文件夹。

## 相关内容

- [切换账号](/features/launch)
- [快捷命令](/features/shortcuts)
- [添加账号](/features/accounts)
- [命令参考](/docs/commands)
