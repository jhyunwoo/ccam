---
title: "ccam 与其他 Claude Code 账号切换工具"
description: "ccam 与 claude-swap、CCS、clausona、clauth、CAAM、cux 等 Claude Code 账号切换工具的对比，以及哪种做法适合哪种用途。"
updated: 2026-12-22
order: 2
translation: machine
sourceHash: "a67314a8758c"
---

切换 Claude Code 账号的工具，做法不外乎两种。大多数工具在唯一的 `~/.claude` 文件夹里替换登录信息，所以同一时间只有一个账号生效。另一些工具（ccam 也在其中）用 `CLAUDE_CONFIG_DIR` 给每个账号单独一个文件夹，所以每个账号都保持登录，还能同时运行好几个。ccam 还加上了共享的设置和 MCP 服务器，并能在另一个账号的文件夹里继续对话。

## 替换登录信息，还是分开文件夹？

**替换登录信息**只有一套设置、MCP 服务器和对话历史，因为只有一个文件夹。切换很快，正在运行的会话也能用上新的登录信息。但同一时间只有一个账号生效，所有终端和编辑器用的都是它。

为了替换，工具要保存其他每个账号的登录信息副本，切换时再写回原位。Claude Code 每次续期登录都会换掉其中的刷新令牌，所以每份保存的副本都得和正在运行的会话保持同步。切换后账号被登出，或者需要重新 `/login`，正是这些项目最常修复的问题之一。

**分开文件夹**是 [Claude Code 文档介绍的方法](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts)。每个账号都保持登录，工作会话和个人会话可以并行运行。每份登录信息都留在各自的文件夹里，由 Claude Code 照常续期。代价是每个文件夹一开始都有各自独立的设置、MCP 服务器和对话历史，除非有工具来共享它们。

## 各工具对比

以下信息取自各项目自己的文档和源代码（2026-10-20；clausona 为 v0.12.0-beta）。“未说明”表示项目没有提到，而不是缺少这项功能。

| 工具 | 做法 | 同时使用多个账号 | 5 小时和每周用量 | 达到限额时 | 平台 |
| --- | --- | --- | --- | --- | --- |
| ccam | 分开的文件夹 | 是 | 是，`ccam usage` | 会话中弹出通知；`ccam next --auto --continue` 或 `/ccam:switch` 把对话转到余量最多的账号，共享对话历史与否都可以；可选的 `auto_switch`（Linux、macOS）会自行移动对话；`ccam --fallback` 重新运行 `-p` 任务；`ccam pick` 把并行任务分散到各个账号 | Linux、macOS、Windows |
| [claude-swap](https://github.com/realiti4/claude-swap) | 替换登录信息；用 `cswap run` 时使用分开的文件夹 | 是，用 `cswap run` | 是 | `cswap auto` 在达到阈值时切换登录信息，正在运行的会话继续进行 | Linux、macOS、Windows |
| [CCS](https://github.com/kaitranntt/ccs) | 分开的文件夹 | 是 | 部分支持 | 账号池通过本地代理把请求转给下一个账号 | Linux、macOS、Windows |
| [clausona](https://github.com/larcane97/clausona) | 分开的文件夹 | 是 | 是 | 每次运行前按路由选出还有额度的账号，可以等待重置，还能给并行任务分配不同的账号 | Linux、macOS、Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | 替换登录信息；用 `clauth start` 时使用分开的文件夹 | 是，用 `clauth start` | 是 | 沿备用链依次切换 | Linux、macOS、Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | 替换登录信息，或使用隔离的配置 | 是，使用隔离的配置 | 是 | `caam run` 在另一个账号上重试非交互式命令 | Linux、macOS、Windows |
| [cux](https://github.com/inulute/cux) | 替换登录信息，并包装 `claude` | 否，只有一个生效的账号 | 是 | 替换登录信息，并恢复同一段对话 | Linux、macOS、Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | 替换登录信息 | 否 | 是 | 可选在达到阈值时切换 | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | 替换登录信息 | 否 | 是 | 可选在 100% 时切换 | macOS |

ccswap 是 claude-swap 的一个分支，还能管理 Codex 的登录。[claude-account](https://github.com/hamzarehmandeveloper/claude-account)、[claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) 和 [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) 也给每个账号单独一个文件夹。其中有几款工具还支持 Codex、Gemini 等其他编程代理。

## 实现方式

| 工具 | 编写语言 | Claude Code 运行期间 | 是否在不同位置之间复制登录信息 | 账号之间可以共享什么 |
| --- | --- | --- | --- | --- |
| ccam | Go，单个静态可执行文件 | 默认什么也没有：ccam 用 `claude` 替换自身（Windows 上做不到，ccam 就等 Claude Code 退出）；开启 `relay` 或 `auto_switch` 后，ccam 会在交互式会话旁边持续运行 | 否 | 组：每个组指定它共享的项和其中的账号；一个账号可以属于多个组 |
| claude-swap | Python 3.12+，用 uv 或 pipx 安装 | 用 `cswap run` 时什么也没有；`cswap auto` 和菜单栏应用会持续运行 | 是，替换登录信息时 | 用 `cswap run` 时：设置、`CLAUDE.md` 和扩展一起共享，对话历史可选；MCP 服务器每次启动时复制 |
| CCS | Node.js 18+ 或 Bun | CCS 作为父进程一直在；账号池还会加一个本地代理 | 账号文件夹不复制；账号池保存自己的登录信息 | 每个账号可选共享或本地，对话历史按上下文组共享；MCP 服务器会复制 |
| clausona | TypeScript，Node.js 20+ | 直接运行的 `claude` 会经过一个 shell 函数；`clausona run` 让 Node 作为父进程一直在；每次退出后还会留下一个后台 Node 进程 | 否，但它会自己为闲置账号的令牌续期，以便读取它们的用量 | 除各账号自己的文件外，全部来自一个主账号；对话历史可选；用 `claude mcp add` 添加的服务器不共享 |
| clauth | Rust | clauth 作为父进程一直在 | 是，替换登录信息时 | 整个 `~/.claude`，或者什么都不共享 |
| CAAM | Go | 取决于模式；可选的守护进程 | 是，在它的保管库模式下 | 由模式决定；MCP 服务器每次启动时复制 |
| cux | Go | 一个包装器始终套在 `claude` 外面 | 是 | 全部：只有一个文件夹 |
| CCSwitcher、Claude Switcher | macOS 应用（Swift、Python） | 菜单栏应用 | 是 | 全部：只有一个文件夹 |

## ccam 的长处

### 登录信息留在 Claude Code 放的地方

ccam 从不把 Claude 登录信息从一处复制到另一处。每个账号的登录信息都留在自己的文件夹里，在 macOS 上则留在这个文件夹专属的钥匙串条目中，续期由 Claude Code 负责。也就不存在可能不同步的保存副本。用 `ccam import` 注册的现有 `~/.claude` 继续使用直接运行 `claude` 时的那个钥匙串条目，所以无论用哪种方式启动，都保持登录。

ccam 只在仪表盘中和运行 `ccam usage --refresh` 时为过期的令牌续期。对于钥匙串中的登录信息，ccam 会短暂启动一下 Claude Code，让它来续期。其他登录信息由 ccam 自己续期：它会先加锁；只要这个账号正在运行（不管 Claude Code 是怎么启动的，包括后台会话及其守护进程），或者 Claude Code 自己正在为这份登录续期，它都会拒绝续期，所以绝不会在会话运行期间轮换令牌。

### 默认情况下，你和 Claude Code 之间什么也不运行

ccam 读取一个文件，检查链接，然后用 `claude` 替换自身（`exec`）。默认情况下，你工作时不存在任何 ccam 进程、包装器、代理或守护进程：标准输入、信号和退出码都归 Claude Code，它的请求直接发往 Anthropic。Windows 无法替换进程，所以在 Windows 上，ccam 用同一个控制台启动 Claude Code，然后等它返回退出码，除此之外什么也不做。设置 `relay = true` 或 `auto_switch = true` 后，ccam 会以同样的方式在交互式会话旁边持续运行，以便在另一个账号上继续对话；Claude Code 的请求仍然直接发往 Anthropic。

这样启动一个账号大约多花 4 ms，第 95 百分位不到 6 ms，峰值内存 8 MB（用 hyperfine 运行 [`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) 300 次）。在同一台笔记本电脑上，光是启动 Python 解释器就要 13 ms，Node.js 要 31 ms，这时程序还什么都没做。

### 由组决定共享什么

MCP 服务器、`settings.json`、`CLAUDE.md`、扩展（代理、命令、技能、插件）和对话历史是五个独立的项。组指定它共享哪些项、包含哪些账号，所以两个工作账号可以在 `work` 组里共享对话历史，个人账号则保留自己的，三个账号又能通过 `default` 共用同样的 MCP 服务器。`ccam group set work --add memory` 在一个计划里更新组中的所有账号；[仪表盘](/features/dashboard)用复选框做同样的事，账号已经从另一个组得到的项会显示为灰色。

- MCP 服务器在启动时用 `--mcp-config` 传入，所以默认情况下，启动从不碰 `.claude.json`，也就是 Claude Code 运行时会重写的那个文件。ccam 只在明确说明的步骤中写入这个文件，写入时持有 Claude Code 的锁并先做备份：为 Remote Control 写入（会先询问）、账号退出或重新加入 MCP 共享时写入，以及运行 `ccam mcp import` 时写入。`ccam mcp add` 一次就能为整个组添加服务器。
- 其他项是指向组文件夹的链接，所以在一个账号中做的修改会立即出现在其他账号中。启动时什么也不复制。
- 登录信息、`.claude.json` 和运行状态从不共享。

### 每项更改都先展示，并留有备份

`ccam group` 和 `ccam migrate` 会先打印计划，在移动任何东西之前征求确认。如果某个文件在账号和组之间不一致，由你选择：保留组的、用你的，还是合并 JSON；文件夹里的文件则保留组的副本，计划会列出不一致的文件。原始文件放进 `.ccam-backup/<time>/`；删除的账号会先退出登录，文件夹移到回收文件夹；文件通过一次重命名完成替换，所以写入中断也会留下旧文件。`--dry-run` 会显示启动、共享、迁移、快捷命令、更新和修复将做什么。`ccam doctor --fix` 会修复损坏的链接和权限。

### 在下一个账号中继续同一段对话

`ccam next --auto --continue` 同时查询所有账号的用量，打开余量最多的那个，再继续对话。共享历史时，这就是同一段对话；不共享时，Claude Code 会把它复制到新账号（`--resume <file> --fork-session`），ccam 会告诉你第一次回复要重新读取多少 token。

会话因达到限额而停止时，ccam 插件的钩子会弹出通知，`/ccam:switch` 则把对话交给另一个账号。默认由你决定什么时候切换。开启 `auto_switch`（Linux、macOS）后，ccam 会自己移动会话，但只在 Claude Code 因限额停止会话之后，而且只转到与原账号同类的账号：同一组织的另一个席位，或另一个个人套餐（[详情](/features/auto-switch)）。

没有任何东西在后台监视你的用量；默认情况下，自动选择也从不把工作移出或移入 Team 或 Enterprise 组织，所以公司的对话绝不会意外跑到私人账号上。账号用量达到 90% 时，状态栏会提示这条命令。

脚本没法等你，所以 `ccam --fallback work -p "…"` 会替它们切换：账号达到限额时，同一条命令会以余量最多的账号重新运行，并且只输出最终跑完的那次运行的结果。不是用量限制造成的失败会原样传回。对于并行任务，`ccam pick` 会给每个任务分配一个不同的、还有余量的账号；所有账号都没有余量时，两者都以退出码 75 退出。

### 每个文件夹都用对账号

`ccam folder work ~/code/company` 让这个文件夹里所有不带账号名的启动都使用 `work`，你的其他项目则继续使用默认账号。这项设置就在每次启动都会读取的那个 `config.toml` 里，所以不会多花任何时间。

### 单个可执行文件，下载经过校验

ccam 是一个约 10 MB 的静态可执行文件，不需要安装任何运行时，支持 Linux、macOS 和 Windows。安装脚本（`install.sh`、`install.ps1`）和 `ccam update` 会用发布版本的 SHA-256 校验和核对每个下载，ccam 也从不未经询问就更新。它没有遥测，发出的请求只有这几种：向 Anthropic 查询你各个账号的用量（并行查询，3 秒超时，60 秒缓存），仪表盘打开时向 GitHub 检查有没有更新的版本，以及你要求的下载。设置 `usage_source = "claude"` 后，连用量查询也交给 Claude Code，ccam 不发送任何令牌。

## 其他工具做得更多的地方

- claude-swap、clauth、cux、CAAM 和 CCSwitcher 能在账号超过用量阈值时，自行切换正在运行的交互式会话。ccam 用 `--fallback` 切换 `-p` 运行；只有开启了 `auto_switch`（Linux、macOS），并且是在 Claude Code 因限额停止会话之后，ccam 才会自行移动交互式会话；其他情况下由你来移动，ccam 会在达到限额时通知你，并提供 `/ccam:switch`。
- 在没有开启开发人员模式的 Windows 上，ccam 能共享文件夹，但无法共享 `settings.json` 这样的单个文件（这时第一次 `ccam add` 只共享 MCP 服务器和扩展）；claude-swap 和 CCS 在这种情况下会改为复制。
- CCSwitcher、Claude Switcher 和 claude-swap 会在 macOS 菜单栏中显示用量。
- CCS、clausona、CAAM、clauth、ccswap 和 Claude Switcher 还能管理 Codex 和其他编程代理。
- clausona 还能按账号开关扩展（ccam 的 `ccam ext` 只能查看），自己统计本地的 token 费用（ccam 把这件事交给 [ccusage](https://ccusage.com)：`ccam ccusage`），并提供在 tmux 等终端里成批运行任务的 Claude Code 插件。
- CAAM、CCSwitcher 和 Claude Switcher 可以用 Homebrew 安装，clauth 和 CAAM 会为发布的校验和签名。ccam 可以用安装脚本、`.deb` 或 `go install` 安装，会核对校验和，但没有签名。

## 哪种适合你？

如果你一次只用一个账号，或者希望正在运行的会话不用重启就能切换账号，甚至在达到限额之前就切换，就选择替换登录信息的工具。如果你想在 Linux、macOS 或 Windows 上让多个账号并行运行、共用一套配置、在下一个账号中继续同一段对话，并且默认情况下没有任何东西在 Claude Code 旁边运行，就选择 ccam。如果什么都不需要共享，[普通的 shell 别名](/compare/aliases)就够了。

你能否使用多个账号，取决于适用于每个账号的条款。开始之前，请先阅读这些条款。

**Team 和 Enterprise 席位。** 自动选择账号（`ccam next`、`--fallback`、`ccam pick`、`ccam agent`、仪表盘中的 `n`，以及开启后的 [`auto_switch`](/features/auto-switch)）也会在同一个 Claude Team 或 Enterprise 组织的席位之间切换，这可能违反 Anthropic 的条款。依赖这项功能之前，请先阅读[常见问题](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)，并向你所在的组织和 Anthropic 确认。
