---
title: "安装 ccam"
metaTitle: "在 Linux、macOS 和 Windows 上安装 ccam"
description: "在 Linux、macOS 或 Windows 上用一条命令、Homebrew、.deb 或 go install 安装 ccam，之后用 ccam update 更新。需要先装好 Claude Code。"
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

ccam 负责替你启动 Claude Code，所以请先安装 [Claude Code](https://docs.claude.com/en/docs/claude-code/overview)，并确认 `claude --version` 能正常运行。

在 Linux 或 macOS 的终端中运行：

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

脚本会下载适合你系统的发布版本，校验 SHA-256 校验和，然后把 `ccam` 放进 `~/.local/bin`。之后你选择的快捷命令（例如 `ccwork`）也由 ccam 创建在这个文件夹里。如果这个文件夹不在 `PATH` 中，脚本会打印出需要添加到 `~/.bashrc` 或 `~/.zshrc` 的那一行。

Windows 用户请在 PowerShell 中运行：

```powershell
irm https://ccam.dev/install.ps1 | iex
```

它会下载 `ccam_windows_<arch>.zip`，校验 SHA-256 校验和，然后把 `ccam.exe` 放进 `%USERPROFILE%\.local\bin`，也就是 Claude Code 安装程序存放 `claude.exe` 的文件夹。如果这个文件夹还不在用户 `PATH` 中，脚本会把它加进去，`%USERPROFILE%\bin` 等已有条目保持不变。完成后请打开一个新终端。

## 支持的系统

- x86-64 和 ARM64 上的 Linux：Ubuntu、Debian、Fedora、Arch、Alpine 及其他发行版。可执行文件是静态链接的，没有任何依赖。
- Apple 芯片和 Intel 处理器上的 macOS。
- x86-64 和 ARM64 上的 Windows 10 和 11，可在 PowerShell、Windows Terminal 或 Git Bash 中使用：
  - 共享文件夹不需要开发人员模式。
  - 共享文件（`settings.json`、`CLAUDE.md`、`history.jsonl`）需要开启开发人员模式（设置 > 系统 > 开发者选项），因为 Windows 只允许在这个模式下或由管理员创建指向文件的链接；参见[在 Windows 上共享](/features/share#on-windows)。
  - 没有开启开发人员模式时，第一次运行 `ccam add` 创建的 `default` 组只共享 MCP 服务器和扩展，并会说明开启开发人员模式后如何加上其余各项。
- 在 WSL 中，ccam 的用法和在其他 Linux 系统上一样。

## 其他安装方式

**Homebrew。** 在 macOS 和 Linux 上：

```sh
brew install jhyunwoo/tap/ccam
```

`ccwork` 这样的快捷命令仍然创建在 `~/.local/bin` 中，所以这个文件夹必须在你的 `PATH` 中。运行 `brew upgrade` 之后，它们照常可用。

**Debian 和 Ubuntu 软件包。** 从[发布页面](https://github.com/jhyunwoo/ccam/releases)下载 `ccam_<version>_linux_amd64.deb` 并安装：

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

软件包会安装 `/usr/bin/ccam`。

**从源码安装。** 需要 Go 1.26 或更高版本：

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

如果安装的是发布标签（`@latest` 或 `@vX.Y.Z`），ccam 会报告这个版本号，`ccam update` 和仪表盘里的更新提示也都能用。用 `@main` 构建的版本，或者从本地检出构建、且在标签之后还有新提交的版本，会报告 `dev`；除非传入 `--version`，否则 `ccam update` 会拒绝更新它。

**安装指定版本。** 设置 `CCAM_VERSION`：

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## Shell 补全

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

补全覆盖 `ccam` 的所有命令和选项，也能补全账号名。

## Claude Code 插件

想充分发挥 ccam 的作用，请安装 ccam 插件：达到用量限制时的通知和用量限制记录、`/ccam:switch`、[自动切换](/features/auto-switch)，以及 Claude 调用 [`ccam agent`](/features/agent)，都离不开它。插件还会教 Claude Code 自己使用 ccam：查看哪个账号还有余量，用 `ccam pick` 在不同账号上启动并行的 `claude -p` 任务，以及用 `ccam ext` 解释为什么缺少某个技能或 MCP 服务器。在 Claude Code 中安装：

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

它会添加：

- 一个技能：会建议执行登录或移动文件的命令，但从不自己运行；
- `/ccam:usage`、`/ccam:ext` 和 `/ccam:switch` 三个命令；
- 技能 `/ccam:agent-driven-development`：它通过 [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts) 运行计划中的各个任务和对应的审查，让这份计划的用量落在你的其他账号上（已经装过插件的话，[更新插件](/docs/skills#3-update-or-remove)）；
- 两个钩子（[详情](/features/next#inside-claude-code)）。一个在会话因用量限制停下时显示终端通知；在 Linux 和 macOS 上，如果开启了 [`auto_switch`](/features/auto-switch)，ccam 随后会把会话移到另一个还有余量的账号。另一个让 `/ccam:switch [account]` 把对话交给另一个账号。

钩子会运行 `ccam`，因此 ccam 必须在 Claude Code 看得到的 `PATH` 里。插件只需安装一次：像 `default` 组那样通过组共享扩展和 `settings.json` 的账号，都会加载它。`ccam ext` 会显示哪些账号加载了它。

[技能与插件](/docs/skills)逐一介绍每个技能和命令：它做什么、什么时候用，以及对 Claude 说什么。

## Agents 窗格

`ccam-agents` 插件会在对话旁边添加一个窗格，把为这个会话工作的各方按启动顺序排成一棵树。第一行是主会话：一旦有 [`ccam agent`](/features/agent#watching-agents) 运行指明了它的账号，就显示这个账号，并显示 `working` 或 `idle`，以及按状态统计的运行数量。下面是这个会话启动的 `ccam agent` 运行和 Claude Code 自己的子代理（Agent 工具）。每一行有它的状态（运行时是旋转动画，之后 `✓` 表示完成，`✗` 表示失败，`■` 表示已停止）、ccam 代理所用的账号、已运行多久和任务。接在另一次运行之后的运行（在用量限制处换了账号，或者通过 `--resume`）挂在它所接续的那次运行下面。在限额处接着往下做的那次运行显示 `↪`，接续它的那次标题是 `after limit` 并带有新账号；恢复对话则标为 `↻`。窗格较宽时，每一行还有一条时间条，所有行共用同一条时间轴。已结束的运行多于可显示的行数时，最早的几次会折叠成 `… <n> earlier finished`。只要有任何一种运行在进行，状态栏就会显示 `ccam: <n> agent(s) running`。在 Claude Code 中安装：

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

它需要支持 mods 的 Claude Code 版本（在 2.1.336 上测试过），以及 `PATH` 中的 `ccam`；ccam 版本过旧时，窗格会显示 `This needs a newer ccam: run ccam update.`，`PATH` 中没有 `ccam` 时则显示 `ccam was not found on the PATH.` 窗格只会在这个会话的第一次运行（两种运行都算）出现时自动打开一次，而且只在终端宽度至少 144 列时才会打开。`/ccam-agents` 在任何宽度下都能打开它。窗格只显示这个会话的运行：会话移到另一个进程后（[`auto_switch`](/features/auto-switch) 和 relay 就会这样），那之前的代理不会出现，队友和工作流代理也不会出现。Claude Code 子代理的那一行会一直保留到 Claude Code 进程结束，所以 `/clear` 不会清掉它，重启 Claude Code 后它就没有了。

## 检查安装

```sh
ccam version
ccam doctor
```

`ccam doctor` 会检查能否找到 Claude Code，以及每个账号文件夹、链接和登录信息是否正常。接下来请阅读[首次设置](/docs/quick-start)。

## 更新

```sh
ccam update --check
ccam update
```

`ccam update --check` 只告诉你有没有新版本。`ccam update` 会下载适合你系统的发布版本，对照这个版本的 `checksums.txt` 校验 SHA-256 校验和，然后一步替换 `ccam` 文件。校验和不匹配时，什么都不会改。`ccwork` 这样的快捷命令是指向 ccam 的链接，所以会立即运行新版本。

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

仪表盘（在终端中不带参数运行 `ccam`）每次打开时也会检查新版本，有新版本就提示你更新：按 `U` 并确认即可。除此之外没有别的命令会检查更新，ccam 也从不未经询问就自行更新。要安装某个特定版本（包括旧版本），请传入 `--version`。`ccam --dry-run update` 会显示将要下载和替换的内容，但不做任何更改。

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

再次运行安装脚本，同样会更新 `~/.local/bin` 中的 ccam。如果你是用 `go install` 从发布标签构建的 ccam，可以运行 `ccam update`，也可以再运行一次同样的 `go install` 命令。

**Windows。** `ccam update` 会下载 Windows 版的 `.zip`。Windows 上无法替换正在运行的程序，所以旧的可执行文件会改名为 `ccam.exe.old`，等下次更新时再删除；如果还有会话在用更早的 `ccam.exe.old` 运行，新名称就是 `ccam.exe.old-<time>`。属于硬链接的快捷命令随后会立即更新。再次运行 `install.ps1` 也是同样的做法，即使还有 Claude Code 会话在用旧的可执行文件运行也没问题；更新硬链接快捷命令时，它会打印 `OK 2 shortcuts now run the new ccam`。

**Homebrew。** 对于 Homebrew 安装的 ccam，`ccam update` 不会更新，而是交给 Homebrew 处理。用下面的命令更新：

```sh
brew upgrade ccam
```

**Debian 和 Ubuntu 软件包。** 对于 apt 安装的 `/usr/bin/ccam`，`ccam update` 不会替换，而是打印下面的步骤：从[发布页面](https://github.com/jhyunwoo/ccam/releases)下载新的 `ccam_<version>_linux_amd64.deb`，覆盖安装旧版本：

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## 卸载

`ccam uninstall` 会删除 ccam 及其创建的所有内容。它会先列出要删除的内容，再征求你的确认：

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall` 只显示这份清单，不删除任何东西。不带这个选项运行时，`ccam uninstall` 会这样做：

- 每个账号都会像执行 `ccam remove` 那样删除。位于 ccam 文件夹中的账号会先退出登录，再连同文件夹一起删除，其中的对话历史和设置也一并删除。
- 你[导入](/docs/commands)的 `~/.claude` 文件夹会留在原处，供直接运行的 `claude` 使用。如果它在某个组中，会拿回一份自己共享过的所有内容的副本。它的 `settings.json` 中的 ccam 状态栏会换回 ccam 包装的原状态栏（如果有的话）。如果它装了 ccam 插件，ccam 会打印需要在 Claude Code 中运行的 `/plugin uninstall` 命令。
- 快捷命令、`~/.config/ccam`、`~/.local/share/ccam`（包括 ccam 的回收文件夹）和 `~/.local/state/ccam` 都会删除，最后删除 `ccam` 命令本身。

只要还有账号在运行，ccam 就会拒绝卸载；请先退出这个账号的 Claude Code 会话。apt 安装的 `/usr/bin/ccam` 会保留下来，之后用 `sudo apt remove ccam` 删除即可。Homebrew 安装的 ccam 也会保留：用 `brew uninstall ccam` 删除。在 Windows 上，正在运行的程序无法删除自己，所以 `ccam uninstall` 最后会打印删除 `ccam.exe` 的 `Remove-Item` 命令。
