---
title: "快捷命令"
description: "用 ccam shortcut 为账号创建 ccwork 这样的专属命令，并用 ccam shims install 重新创建 ~/.local/bin 中的链接。"
updated: 2026-11-29
order: 8
translation: machine
sourceHash: "c0028a6ba8c7"
---

快捷命令是你自己命名的命令，用来以某个账号启动 Claude Code：`ccwork --resume` 的效果与 `ccam work --resume` 相同。它是 `~/.local/bin` 中指向 ccam 的链接，所以在 bash、zsh、脚本以及其他任何从 `PATH` 运行程序的地方都能用。快捷命令是可选的，为你经常启动的账号创建即可。

## 用法

### 创建快捷命令

```sh
ccam shortcut work ccwork
ccam shortcut 2 ccside
ccam add side --shortcut ccside
```

`ccam shortcut work ccwork` 创建命令 `ccwork`，它以 `work` 启动 Claude Code；`ccam shortcut 2 ccside` 则为编号为 2 的账号做同样的事。添加账号时，`--shortcut` 会在同一步中创建它的快捷命令：

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

一个账号最多有一个快捷命令，以 `shortcut` 保存在 `~/.config/ccam/config.toml` 中。`ccam add` 向导会先问 `Create a shortcut command for <name>? [y/N]`，再问 `Shortcut name [cc<name>]:`。不在向导中时，`ccam add` 只有带上 `--shortcut` 才会创建快捷命令。`ccam list` 显示每个账号的快捷命令，没有时显示 `-`。

名称规则如下，按顺序检查：

- 由 1 到 64 个 `a-z`、`0-9`、`.`、`-` 和 `_` 字符组成，以字母或数字开头；
- 不能是 `ccam`、`claude`，也不能是 `run` 或 `usage` 这样的 ccam 命令；
- 不能是其他账号的快捷命令；
- 不能是 `~/.local/bin` 中已有的文件，除非那是 ccam 创建的链接（例如这个账号自己的快捷命令）；
- 不能与你 `PATH` 上的其他可执行文件同名。

加载 `config.toml` 时也会按同样的规则检查。如果你手动编辑快捷命令，使它不符合格式、变成了 `claude` 或 `ccam`，或者被两个账号同时使用，那么在你修正之前，所有命令都会失败，并在消息中指出是哪个账号。

使用 `--dry-run` 时，`ccam shortcut` 只检查名称并打印 `Would set the shortcut of work to ccwork.`，不保存，也不创建链接。

### 查看、重命名和删除快捷命令

```sh
ccam shortcut work
ccam shortcut work ccw
ccam shortcut work --remove
```

不带命令名的 `ccam shortcut work` 显示这个账号的快捷命令。给出新的命令名就会重命名快捷命令：ccam 删除旧链接，再创建新链接。`--remove` 删除快捷命令及其链接。使用 `--dry-run` 时，删除操作只打印 `Would remove ccwork, the shortcut of work.`，不做任何更改。

```console
$ ccam shortcut work ccw
✓ shortcut for work: ccw (was ccwork)
$ ccam shortcut work --remove
✓ ccw removed; work has no shortcut now
$ ccam shortcut work
work: none (add one with `ccam shortcut work ccwork`)
```

同时给出命令名和 `--remove` 会停止并显示 `give a command or --remove, not both`。设置账号已有的名称会打印 `work: ccwork (unchanged)`；如果链接不见了，还会重新创建。

### 使用快捷命令

```sh
ccwork -p "summarise" --output-format json
```

快捷命令会把所有参数传给 Claude Code，就像 `ccam <name>` 处理名称之后的参数一样。其中也包括 `--dry-run` 和 `--help`：要预览一次启动，请使用 `ccam --dry-run work`。

### 重新创建链接

```sh
ccam shims install
```

`ccam shims install` 会创建所有缺少的快捷命令链接，并把过时的链接指向你运行这个命令时所用的 ccam 可执行文件，例如在你移动了 ccam 之后。某个快捷命令的位置被文件占用，不会影响其他快捷命令。这个命令不接受参数，也不接受 `--dry-run`，会显示 `` ccam: --dry-run is not supported by `ccam shims install`; nothing was changed ``。

## 工作原理

保存快捷命令名称之前，ccam 会对照 bin 文件夹和 `PATH` 上的其他每个文件夹检查它：

<!-- motion:shortcuts-check -->

名称按顺序依次经过各项检查。每项检查旁边是一个会被它拒绝的名称：`Work` 不符合格式，`run` 是 ccam 命令，`ccside` 属于另一个账号，`ccfile` 是 `~/.local/bin` 中已有的文件，`git` 会遮住 `/usr/bin/git`。只有通过所有检查的名称才会保存并创建链接。

1. ccam 先用 `^[a-z0-9][a-z0-9._-]{0,63}$` 匹配名称，再与 ccam 自己的命令名和其他账号的快捷命令比较。它会查看 `~/.local/bin/<name>`；在 `PATH` 上的其他每个文件夹中，只要有同名的可执行文件且不是指向 ccam 的链接，就拒绝这个名称。
2. ccam 通过临时文件、`fsync` 和 `rename` 保存 `config.toml`。
3. ccam 删除旧快捷命令的链接，但只在它是指向 ccam 的链接时才删除。
4. ccam 按名称顺序检查每个已配置的快捷命令，为缺少链接的创建链接，也就是指向 ccam 可执行文件真实路径的符号链接。某个快捷命令的位置被文件占用，不会影响其他快捷命令；错误信息会逐一列出。

ccam 把它创建的每个链接，以及每个链接运行的可执行文件，记录在 `~/.local/state/ccam/shortcuts.json` 中。如果链接指向 ccam 的路径，或者链接与 ccam 路径解析到同一个文件，这个链接就算 ccam 自己的。如果已记录的链接所运行的可执行文件后来被移动或替换（ccam 可执行文件移到了别的文件夹，或者重新安装），这个链接就过时了，ccam 会把它指向当前这个 ccam 可执行文件。指向另一个已安装的 ccam 副本的已记录链接保持原样。每次删除和每次覆盖前的检查都要经过这些判断，所以 ccam 不会碰不是它创建的文件，例如你自己复制的 ccam 或你自己创建的链接。

运行快捷命令时，ccam 只需要你输入的那个名称：

<!-- motion:shortcuts-link -->

shell 在 `PATH` 上找到 `ccwork`，内核跟随链接启动 ccam 可执行文件，而启动时所用的名称（`argv[0]`）仍然是 `ccwork`。只要启动名称不是 `ccam`，ccam 就会加载一次 `config.toml`，找到 `shortcut` 等于这个名称的账号。然后，它在配置已加载的情况下执行与 [`ccam <name>`](/features/launch) 相同的步骤，并把你的参数原封不动地传给 `claude`。

为什么用符号链接，而不用 shell 别名或包装脚本：符号链接在每种 shell 和脚本中都能用，还省去了多启动一个 shell 的开销（那会多花约 1 到 2 ms），启动时也仍然只读取一个文件。`scripts/perf-check.sh` 用 `hyperfine` 测量快捷命令，上限与 `ccam <name>` 相同，为 10 ms（p95）。

### 在 Windows 上

快捷命令是 `%USERPROFILE%\.local\bin` 中的 `ccwork.exe`，ccam 在查找之前会去掉 `.exe`（不区分大小写），所以 `ccwork`、`ccwork.exe` 和 `CCWORK.EXE` 都会启动 `work`。ccam 先尝试创建符号链接，只有在开发人员模式下或以管理员身份，Windows 才允许这样做。没有这项权限时，它会创建硬链接：同一个 `ccam.exe` 文件的第二个名称，不需要任何特权。硬链接与 `ccam.exe` 是同一个文件时，就算 ccam 自己的链接。

硬链接总是运行创建它时的那个文件，所以 `ccam update` 用新文件替换 `ccam.exe` 时，会更新每个硬链接形式的快捷命令，并打印 `✓ shortcut ccwork renewed`。再次运行 `install.ps1` 会通过 `ccam shims install` 做同样的事（`OK 2 shortcuts now run the new ccam`）；对于任何作为旧版本 ccam 副本的快捷命令，`ccam shims install` 和 `ccam doctor --fix` 也会这样做。名称检查会在其他 `PATH` 文件夹中查找带有 `PATHEXT` 中各个扩展名（`.exe`、`.cmd` 等）的 `<name>`。

请在 shell（PowerShell、cmd.exe、Git Bash）中输入快捷命令。从文件资源管理器、“运行”对话框或 `Start-Process` 打开的符号链接会以普通的 `ccam` 启动，打开的是仪表盘，而不是这个账号。

## 安全性与边界情况

- **没有账号认领的链接。** 如果 `~/.local/bin` 中某个指向 ccam 的链接的名称没有任何账号使用（例如你手动编辑了 `config.toml` 中的 `shortcut` 之后），ccam 不会退回到默认账号，而是停止并显示 `` ccam: ccold is not the shortcut of any account (see `ccam list`, `ccam shortcut`) ``。请用 `ccam shortcut` 重新设置名称，或者删除这个链接。
- **已有的文件。** ccam 从不替换不是它创建的文件。`ccam shims install` 会报告 `<path> already exists and is not a ccam link, so it was left alone`，并照样创建其他链接。这时 `ccam add` 和 `ccam import` 会打印 `shortcut: ccwork (not created; see above)`。
- **移动了 ccam 可执行文件。** 如果你移动了 ccam 可执行文件，ccam 创建的链接就会指向一个已不存在的路径。`ccam shims install`（或 `ccam doctor --fix`）会把它们指向你运行这个命令时所用的 ccam 可执行文件。
- **重命名和删除。** `ccam rename` 保留快捷命令的名称，链接也继续有效，因为它指向 ccam，而 ccam 会在 `config.toml` 中查找这个名称。`ccam remove` 删除这个账号的链接。`ccam shortcut <account> <new>` 先删除旧链接，再创建新链接。
- **PATH。** 如果 ccam 创建链接时 `~/.local/bin` 不在你的 `PATH` 上，它会打印 `Note: /home/me/.local/bin is not in PATH. Add it to ~/.bashrc or ~/.zshrc:`，后面跟着需要添加的 `export PATH=...` 那一行。在 Windows 上，它会改为打印一行 PowerShell 命令，用来把这个文件夹添加到你的用户 `PATH` 中。
- **之后再检查。** `ccam doctor` 会报告 `missing shortcuts in /home/me/.local/bin: ccwork` 以及运行旧版本 ccam 的快捷命令，并在这个文件夹不在 `PATH` 上时发出警告。`ccam doctor --fix` 会创建缺少的链接、更新过时的链接，并且只对它创建的链接显示 `→ fixed`。运行另一个仍然安装着的 ccam 的快捷命令可以正常使用，所以 `ccam doctor` 只把它列为信息；`ccam doctor --fix` 会把它指向你运行这个命令时所用的 ccam 可执行文件，`ccam add` 和 `ccam import` 则把它显示为 ``shortcut: ccwork (runs another ccam, <path>; `ccam doctor --fix` points it at this one)``。

## 相关内容

- [切换账号](/features/launch)
- [添加账号](/features/accounts)
- [命令参考](/docs/commands#shortcuts)
- [安装 ccam](/docs/install)
