---
title: "切换账号"
description: "用 ccam <name>、账号编号、ccwork 这样的快捷命令或仪表盘，以任意账号启动 Claude Code。后面的参数原样传给 claude。"
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

切换账号，就是以你想用的账号启动 Claude Code：`ccam work`、`ccam 2`、`ccwork` 这样的快捷命令，或者仪表盘。名称后面的所有内容都原样传给 `claude`，所以凡是你会输入 `claude` 的地方都能用它：终端里、脚本里，或者通过管道输入。会话结束之前一直使用同一个账号；要把对话转到另一个账号，参见[达到用量限制后继续工作](/features/next)。

## 用法

### 启动账号

```sh
ccam work
ccam 2
ccam run work
```

`ccam work` 以账号 `work` 启动 Claude Code，`ccam 2` 启动 `ccam list` 中编号为 2 的账号。`ccam run work` 是 `ccam work` 的完整写法；不带名称的 `ccam run` 启动当前文件夹的账号或默认账号（[见下文](#without-an-account-name)）。账号名不能和 `add`、`list`、`run`、`usage` 这些 ccam 命令同名，所以 `ccam <word>` 永远不会有歧义。

### 把参数传给 Claude Code

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

ccam 不读取账号名之后的参数，而是按原来的顺序传给 `claude`。所以 `ccam work --resume` 会以 `work` 运行 `claude --resume`，`ccam work --help` 显示的是 Claude Code 的帮助。名称后面的 `--` 可写可不写。标准输入、退出码和信号的行为都和 `claude` 一样，所以既可以用管道输入，也可以在脚本中运行。

ccam 只在账号名之前读取自己的选项：`--dry-run` 和 `--fallback`（见下文）；`--no-auto-switch`，它在 `auto_switch` 开启时[让会话留在自己的账号上](/features/auto-switch#keep-one-session-on-its-account)；作为第一个参数的 `-v` 或 `--version`，打印 `ccam <version>`；以及 `-h` 或 `--help`，以 `ccam --help` 或 `ccam run --help` 的形式显示 ccam 的帮助。账号名之后的每个参数都属于 Claude Code，包括 `--dry-run` 和 `--help`。

### 快捷命令

快捷命令是某个账号专属的命令，例如 `work` 的 `ccwork`。`ccam add` 会询问是否创建，之后也可以用 `ccam shortcut` 添加：

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

之后 `ccwork --resume` 的效果就和 `ccam work --resume` 一样。如何重命名、删除快捷命令，以及在 Windows 上的用法，参见[快捷命令](/features/shortcuts)。

### 仪表盘

标准输入和输出都是终端时，不带参数的 `ccam` 会打开[仪表盘](/features/dashboard)，否则打印 `ccam list`。移到某个账号（用方向键，或输入编号），按 `Enter` 启动它；`n` 启动余量最多的账号，`o` 让你选择 `--continue`、`--resume` 或其他参数。仪表盘会在 Claude Code 启动前关闭，所以终端会先恢复原状。

### 不指定账号名

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

如果第一个参数以 `-` 开头，又不是 ccam 自己的选项，ccam 会替你选择账号，并把全部参数传给 Claude Code。它使用 [`ccam folder`](/features/folder) 为当前文件夹设置的账号；没有设置时使用默认账号，也就是用 `ccam use` 设置的账号，如果也没设置过，就用编号最小的账号（[详情](/docs/account-selection#starting-without-an-account-name)）。

`ccam use work` 把 `work` 设为默认账号。`ccam folder work ~/code/company` 让 `work` 成为这个文件夹及其所有子文件夹的账号，不管默认账号是哪个。

### 预览启动

```sh
ccam --dry-run work -p "fix the tests"
```

`--dry-run` 打印 ccam 将要运行的命令，然后退出，不启动 Claude Code。它可以写成 `ccam --dry-run work`、`ccam run --dry-run work` 或 `ccam --dry-run`（对应文件夹的账号或默认账号），`--dry-run` 和 `--fallback` 谁前谁后都可以。

试运行会打印一行命令，可以直接粘贴到 shell（在 Windows 上是 PowerShell）中运行。这一行开头是这次启动对环境变量所做的改动：总会有 `CLAUDE_CONFIG_DIR` 和 `CCAM_PROFILE`；去掉的变量（例如继承来的 `CCAM_RELAY`）显示为 `env -u <name>`；如果是 [API 密钥账号](/features/api)，还会显示它的接口地址、模型和密钥的来源（`ANTHROPIC_API_KEY="$WORK_KEY"`），但从不显示密钥本身：

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

PowerShell 这一行运行完后会恢复原来的变量，效果和 shell 中的 `VAR=x cmd` 一样；它通过 `Start-Process` 把命令行交给 Claude Code，所以 Windows PowerShell 5.1 和 PowerShell 7 的运行结果相同。如果启动时把某个变量设为空值，下面会多一行 `#` 注释，说明 7.5 之前的 PowerShell 会改为删除这个变量。对于 npm 安装的 `claude.cmd`，这一行运行的是启动时实际会用的 `cmd.exe` 命令（[见下文](#safety-and-edge-cases)）；启动时会被拒绝的参数，在试运行中同样会失败。

### 达到限额时重新运行

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback` 用于 `-p` 和 `--print` 运行。账号达到用量限制时，ccam 会以余量最多的已登录账号重新运行同一个命令，并且只输出最终完成的那次运行的结果（[ccam 如何判断](/features/next#run-again-at-the-limit)）。没有 `-p` 时，ccam 会停止，并提示改用 `ccam next --auto --continue`。

## 工作原理

通过 ccam 启动，只比直接启动 Claude Code 多花约 4 ms。ccam 读取 `~/.config/ccam/config.toml`，找到账号，检查账号文件夹与组之间的链接，加上组的 MCP 服务器，记录会话，然后把自身替换为 `claude`，同时把 `CLAUDE_CONFIG_DIR` 设为账号文件夹、`CCAM_PROFILE` 设为账号名。除非你开启了 `relay` 或 [`auto_switch`](/features/auto-switch)，否则 ccam 不会留下任何进程继续运行。每一步的详细过程，参见 [ccam 的工作原理](/docs/how-it-works#starting-claude-code)。

### Remote Control

`ccam work rc`（或 `ccam work remote-control`）以 `work` 启动 Claude Code 的 Remote Control。Remote Control 会话只从账号的 `.claude.json` 读取 MCP 服务器，所以如果账号共享 MCP 服务器，ccam 会先询问是否把它们复制过去（[在 ccam 中使用 Remote Control](/guides/remote-control)）。

## 安全性与边界情况

- 如果 shell 中设置了 `CLAUDE_CODE_OAUTH_TOKEN`、`ANTHROPIC_API_KEY` 或 `ANTHROPIC_AUTH_TOKEN`，Claude Code 可能会使用这个密钥或令牌，而不是账号自己的登录信息，所以 ccam 会在启动前向标准错误输出一条警告（`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`）。ccam 只读取这些变量，不做改动；[API 密钥账号](/features/api)则会清除它们。
- 名称或编号不存在时，ccam 会以 `no account "<name>"` 停止，并提示查看 `ccam list`。如果一个账号都没有，ccam 会请你用 `ccam add <name>` 添加一个。
- 如果某个共享路径变成了普通文件，或者指向了错误的位置，ccam 会以 `stopped because of share link problems:` 停止，列出这些问题，并请你运行 `ccam doctor --fix`。启动过程中它不会移动任何数据。
- 如果同一文件夹中还有另一个 Claude Code 会话在运行，并且它和这个账号共享对话历史（同在一个组），ccam 会警告对话历史可能混在一起，并询问 `Run anyway? [y/N]`。比较文件夹时会先解析符号链接。没有终端时（标准输入来自 `/dev/null` 也算没有终端），或者在后台作业中运行时，它只显示警告，然后继续。新的 `-p` 运行会开启自己的对话，不会收到警告；`--version`、`--help` 以及 `mcp`、`auth`、`plugin` 这类不打开对话的子命令完全不做这项检查。
- `--dry-run` 会跳过 MCP 同步、新服务器提示、`mcp list` 说明、对话历史检查、会话标记、终端标题和最近使用时间，也不执行 exec。不过它仍会检查共享链接，并像正常启动那样补建缺失的链接。
- `work` 已在运行时执行 `ccam work rc`，ccam 不会改动 `.claude.json`，并会说明这一点，然后启动不带组服务器的 Remote Control；等会话退出后再运行一次，就能复制这些服务器。加上 `--dry-run` 时，它只打印这条消息，既不询问也不复制。
- 使用 `mcp_strategy = "sync"` 时，同步失败会打印 `ccam: MCP sync failed (launching anyway): …`，Claude Code 照常以原有的服务器启动。
- 在 Windows 上，npm 安装的 `claude.cmd` 会在 `cmd.exe` 中运行，完整路径和每个参数都加上引号，这样 `cmd.exe` 不会把其中任何内容当作自己的语法（`&`、`%PATH%`）。含有换行符的参数无法这样传递，ccam 会拒绝它，并建议安装原生的 Claude Code。

## 相关内容

- [快捷命令](/features/shortcuts)
- [按文件夹使用账号](/features/folder)
- [仪表盘](/features/dashboard)
- [ccam 的工作原理](/docs/how-it-works)
- [在 ccam 中使用 Remote Control](/guides/remote-control)
- [命令参考](/docs/commands)
