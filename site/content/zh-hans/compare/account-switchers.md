---
title: "ccam 与其他 Claude Code 账号切换工具"
description: "ccam 与 Paradev、claude-swap、CCS、clausona、clauth、CAAM、cux 等 Claude Code 账号切换工具的对比：功能、价格、速度和最适合的用途。"
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "3ca94f6b28a7"
---

切换 Claude Code 账号的工具，做法不外乎两种。大多数工具在唯一的 `~/.claude` 文件夹里替换登录信息，所以同一时间只有一个账号生效。另一些工具（ccam 也在其中）用 `CLAUDE_CONFIG_DIR` 给每个账号单独一个文件夹，所以每个账号都保持登录，还能同时运行好几个。ccam 还加上了共享的设置和 MCP 服务器，并能在另一个账号的文件夹里继续对话。Paradev 是用来运行多个编程代理的桌面应用，账号切换只是它的功能之一。

简单说：如果你在终端里用 Claude Code 管理多个账号，希望免费、无需注册，并且默认没有任何东西在旁边运行，ccam 最合适。如果想用一个应用同时管理 Claude Code、Codex 和其他代理，Paradev 更合适。如果希望正在运行的会话在达到限额之前就换账号，适合用替换登录信息的工具。详情见[哪种适合你？](#which-one-fits)

## 替换登录信息，还是分开文件夹？

**替换登录信息**只有一套设置、MCP 服务器和对话历史，因为只有一个文件夹。切换很快，正在运行的会话也能用上新的登录信息，不过较新版本的 Claude Code 可能会让会话先等你确认更换账号。但同一时间只有一个账号生效，所有终端和编辑器用的都是它。

为了替换，工具要保存其他每个账号的登录信息副本，切换时再写回原位。Claude Code 每次续期登录都会换掉其中的刷新令牌，所以每份保存的副本都得和正在运行的会话保持同步。切换后账号被登出，或者需要重新 `/login`，正是这些项目最常修复的问题之一。

**分开文件夹**是 [Claude Code 文档介绍的方法](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts)。每个账号都保持登录，工作会话和个人会话可以并行运行。每份登录信息都留在各自的文件夹里，由 Claude Code 照常续期。代价是每个文件夹一开始都有各自独立的设置、MCP 服务器和对话历史，除非有工具来共享它们。

## 各工具对比

以下信息取自各项目自己的文档和源代码（2026-12-26）。本页没有安装或运行过其他任何工具。

| 工具 | 做法 | 同时使用多个账号 | 5 小时和每周用量 | 达到限额时 | 平台 |
| --- | --- | --- | --- | --- | --- |
| ccam | 分开的文件夹 | 是 | 是，`ccam usage` | 桌面通知（需要 ccam 插件）；`ccam next --auto --continue` 把对话转到余量最多的账号，共享对话历史与否都可以；`/ccam:switch` 把对话交给你指定的账号或下一个账号；可选的 `auto_switch`（Linux、macOS）会自行移动对话；`ccam --fallback` 重新运行 `-p` 任务；`ccam pick` 把并行任务分散到各个账号 | Linux、macOS、Windows |
| [Paradev](https://paradev.com) | 桌面应用；每个账号一个文件夹，或把登录信息保存在 Paradev 的路由器中 | 是 | 是，在应用中 | Local 账号：新代理从你排好的顺序里第一个有余量的账号开始，在已停止的聊天中可以选择 **Switch account**；Managed 账号：由它的路由器按顺序依次尝试 | macOS；Linux（实验性） |
| [claude-swap](https://github.com/realiti4/claude-swap) | 替换登录信息；用 `cswap run` 时使用分开的文件夹 | 是，用 `cswap run` | 是 | `cswap auto` 在达到阈值（默认 90%）时切换登录信息；正在运行的会话在你确认后继续，关闭这项确认则不再询问直接继续 | Linux、macOS、Windows |
| [CCS](https://github.com/kaitranntt/ccs) | 分开的文件夹；账号池使用本地代理 | 是 | 部分支持：它的 macOS 菜单栏应用；代理账号还可用命令和网页仪表盘 | 加入代理的账号会互相接替；有自己文件夹的账号不会 | Linux、macOS、Windows |
| [clausona](https://github.com/larcane97/clausona) | 分开的文件夹 | 是 | 是 | 在 `clausona run` 启动前按路由选出还有额度的账号，可以等待重置，还能给并行任务分配不同的账号；正在运行的会话保持不变 | Linux、macOS、Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | 替换登录信息；用 `clauth start` 时使用分开的文件夹 | 是，用 `clauth start` | 是 | 可选的备用链，在接近限额时切换，需要它的终端应用或守护进程正在运行 | Linux、macOS、Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | 替换登录信息，或使用隔离的配置 | 是，使用隔离的配置 | 是 | `caam run` 在另一个账号上重试非交互式命令 | Linux、macOS、Windows |
| [cux](https://github.com/inulute/cux) | 替换登录信息，并包装 `claude` | 否，只有一个生效的账号 | 是 | 替换登录信息，重启 Claude Code，并恢复同一段对话 | Linux、macOS、Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | 替换登录信息 | 否 | 是 | 可选在达到阈值时切换 | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | 替换登录信息 | 否 | 是 | 可选在 100% 时切换 | macOS |

ccswap 是 claude-swap 的一个分支，还能管理 Codex 的登录。[claude-account](https://github.com/hamzarehmandeveloper/claude-account)、[claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) 和 [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) 也给每个账号单独一个文件夹。其中有几款工具还支持 Codex、Gemini 等其他编程代理。

## 价格与许可证

| 工具 | 价格 | 许可证 | 是否需要向开发方注册 |
| --- | --- | --- | --- |
| ccam | 免费，所有功能 | MIT | 否 |
| Paradev | Free 套餐：桌面应用、命令行和本地工作区，可使用多个账号。[付费套餐](https://paradev.com/pricing)：Pro 每用户每月 $20（按年付费 $16），增加远程访问、手机应用、自动化和云工作区；Team $60（按年付费 $54）；Ultra $200；Enterprise 需联系询价 | MIT | 是，用 GitHub 或 Google 账号，Free 套餐也一样 |
| claude-swap、CCS、clausona、clauth、CCSwitcher | 免费 | MIT | 否 |
| CAAM | 免费 | MIT，另附一条额外条款，该条款不授予 OpenAI 或 Anthropic 任何权利 | 否 |
| cux | 免费 | GPL-3.0 | 否 |
| Claude Switcher | 免费 | 据其 README 为 MIT；仓库中没有许可证文件 | 否 |

无论用哪个工具，Claude 订阅费都付给 Anthropic。本页的所有工具都不包含 Claude 用量。

## 逐项功能对比

“–”表示文档和源代码都没有显示出这项功能。条件写在单元格里。

| 功能 | ccam | Paradev | claude-swap | CCS | clausona | clauth | CAAM | cux | CCSwitcher | Claude Switcher |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 同时使用多个账号 | 是 | 是 | 是 | 是 | 是 | 是 | 是 | 否 | 否 | 否 |
| 自行移动正在运行的会话 | 可选，在达到限额时（Linux、macOS） | Managed 账号，通过它的路由器 | 可选 | 代理账号 | – | 可选 | 可选，在 tmux 或 WezTerm 中 | 是 | 可选 | 可选 |
| 在达到限额之前切换正在运行的会话 | 否 | – | 是 | – | – | 是 | – | 调低阈值后可以 | 是 | – |
| 在下一个账号中继续同一段对话 | 是，不共享对话历史时是一份副本 | 是 | 是 | 共享对话历史时可以 | 共享对话历史时可以 | 是 | 共享对话历史时可以 | 是 | 是 | 是 |
| 在达到限额时重新运行 `claude -p` 任务 | 是 | – | – | – | – | – | 是 | – | – | – |
| 为新的代理或脚本选出有余量的账号 | 是，按用量 | 是，按你排的顺序 | 是，通过更换登录信息 | 代理账号 | 是，按用量 | 是 | 是，按用量 | – | – | – |
| 选择账号之间共享哪些项 | 每一项，按组 | 固定列表 | 设置和对话历史 | 设置和对话历史 | 对话历史 | 全部或全不 | 扩展，逐项 | 一个文件夹 | 一个文件夹 | 一个文件夹 |
| 每个项目文件夹一个账号 | 是 | – | 是 | – | 是 | – | 是 | 是 | – | – |
| API 密钥 | 是 | 是 | 是，用 `cswap run` 时不行 | 是 | 是 | 是 | 是 | – | – | – |
| token 数或费用 | token 数；费用通过 ccusage | 两者 | token 数 | 两者 | 两者 | 两者 | 两者 | token 数 | 两者 | – |
| 其他编程代理 | 否 | Codex 等许多 | 否 | Codex、Droid | Codex | Codex | Codex、Gemini 等 | – | 否 | Codex |
| 命令之外的界面 | 终端仪表盘、通过 SwiftBar 的菜单栏 | 桌面应用 | 终端仪表盘、菜单栏 | 网页仪表盘、菜单栏 | 终端仪表盘 | 终端仪表盘 | 终端和网页仪表盘 | – | 菜单栏、小组件 | 菜单栏 |
| 为每个代理创建 git worktree | 仅 Remote Control 会话 | 是 | 仅 Remote Control 会话 | – | 用它的插件时 | – | – | – | – | – |
| 供脚本使用的 JSON 输出 | 是 | 是 | 是 | 是 | 是 | 是 | 是 | 部分命令 | – | – |

## 各工具的特色，以及 ccam 有没有

| 工具 | 突出之处 | ccam 中的情况 |
| --- | --- | --- |
| Paradev | 一个窗口管理多个代理：每个任务一个 worktree、diff 和拉取请求、云工作区、手机应用、自动化 | 多个账号、各账号的用量、共享的配置和对话历史：有。在手机上使用：通过 [Claude Code 的 Remote Control](/guides/remote-control)。worktree、diff、云工作区和自动化：没有 |
| claude-swap | 在达到限额前切换；每个账号一个 Claude Desktop 窗口；账号的导出和导入 | 用 `ccam desktop` 为每个账号开一个 Claude Desktop 窗口（macOS、Windows；实验性）。只在达到限额之后移动会话；不能导出 |
| CCS | 第三方模型和本地模型、网页仪表盘、能分散请求的代理 | 支持 Anthropic 格式接口的 [API 密钥账号](/features/api)、终端仪表盘；没有代理 |
| clausona | 每次运行时按路由选账号、按账号开关 MCP 服务器、成批运行任务的插件 | `ccam pick` 和 `ccam next --auto` 按用量选择，由组决定谁用哪些 MCP 服务器，[`ccam agent`](/features/agent) 在其他账号上运行子代理 |
| clauth | 备用链、在 Claude Code 内把提示词交给另一个账号、在手机上回答权限询问 | 达到限额后的 `auto_switch`、`ccam agent`；在手机上用 Remote Control |
| CAAM | 支持许多代理、重试 `claude -p`、冷却时间和健康评分、通过 SSH 同步 | 用 `--fallback` 重试，并用限额记录跳过已满的账号；不支持其他代理，没有同步 |
| cux | 自动继续已停止的会话、每个项目一个账号池、API 错误后重试 | `auto_switch`，以及[每个文件夹一个账号](/features/folder)；没有账号池，API 错误后不重试 |
| CCSwitcher、Claude Switcher | 在 macOS 菜单栏中查看用量和切换 | 在终端、[仪表盘](/features/dashboard)和 Claude Code 的状态栏中查看用量，也可以用 `ccam menubar` 在菜单栏中查看，这需要 SwiftBar |

## Orca、T3 Code 和 cc-switch

这三款桌面应用能做的事远不止切换账号，因此没有列入上面的表格。它们都是免费的，采用 MIT 许可证，可在 macOS、Windows 和 Linux 上运行。以下信息取自它们自己的文档和源代码（2026-12-26）；没有安装或运行过其中任何一款。

- **[Orca](https://github.com/stablyai/orca)** 在一个窗口中运行多种代理，并提供手机应用。你添加的每个 Claude 账号都有自己的文件夹，选择另一个账号只对新会话生效。它显示每个账号的用量，还能在达到上限时把会话移到下一个账号；文档中描述的是 Codex 的这项功能，而源代码也支持 Claude。除非你关闭该选项，否则它会以随机标识符发送使用数据。
- **[T3 Code](https://github.com/pingdotgg/t3code)** 可以从桌面、浏览器或手机控制 Claude Code、Codex 和其他代理。要使用第二个 Claude 账号，需要创建一个文件夹，用 `CLAUDE_CONFIG_DIR` 在其中登录，再到设置中添加。对话会一直留在开始它的文件夹中，而且刻意不提供自动切换。除非你关闭该选项，否则它会发送一些使用数据。
- **[cc-switch](https://github.com/farion1231/cc-switch)** 用于切换 Claude Code、Codex 和其他工具使用的提供商和模型。如果有多个 Claude 订阅，它可以一次性替换所有终端和编辑器的登录信息，或者在某个账号自己的文件夹中打开终端。它显示订阅的剩余额度，并且在设计上不会在某个账号快用完时更换账号。

ccam 只管账号，就在你已经在用的终端里：它逐项共享配置，换一个账号继续对话，并为脚本挑选账号。如果想要一个围绕代理的应用，请选 Orca 或 T3 Code；如果经常更换提供商和模型，请选 cc-switch。

## Paradev 还是 ccam？

Paradev（前身是 Superset）是工作区，ccam 是启动器。两者都能给每个账号单独一个文件夹、显示每个账号的 5 小时和每周用量、共享设置、扩展和 MCP 服务器，并以另一个账号继续对话。区别如下：

- **工作的地方。** Paradev 的账号顺序只适用于通过 Paradev 启动的代理：在它的应用、它的终端中，或用它的命令行。ccam 在任何终端和脚本中都能用，Windows 上也一样。
- **达到限额时。** 用 Local 账号时，Paradev 让新代理从你排好的顺序里第一个有余量的账号开始，已停止的聊天要你自己移动。用 Managed 账号时，由它的路由器按顺序依次尝试。ccam 按各账号的余量选择，用 `--fallback` 重新运行 `claude -p` 任务，开启 `auto_switch`（Linux、macOS）后还会自行移动已停止的会话。
- **登录信息去哪里。** Paradev 添加账号的表单默认停在 **Managed**，它把登录信息存放在 Paradev 的路由器里，这样在云工作区中也能用。据 [Paradev 的开发者说明](https://github.com/ParadevAI/Paradev/blob/4e4809569259cf7e92ab67707d2b4f73b6a220aa/docs/agent-tooling.md)，Claude Code 的请求随后会经过这个路由器；不过它的常见问题说，Paradev 从不代理模型调用。**Local** 把登录信息留在你的电脑上。用 ccam 时，登录信息始终留在你的电脑上，请求直接发往该账号的接口。
- **共享。** Paradev 共享固定的一份列表。在 ccam 中，你可以逐项、逐个账号地选择。
- **注册和遥测。** Paradev 需要登录，并会发送使用数据，除非你关闭。ccam 两者都没有。
- **代理之外的一切。** worktree、diff、拉取请求、浏览器、云工作区和手机应用，Paradev 里有，ccam 里没有。

## 实现方式

| 工具 | 编写语言 | Claude Code 运行期间 | 是否在不同位置之间复制登录信息 | 账号之间可以共享什么 |
| --- | --- | --- | --- | --- |
| ccam | Go，单个静态可执行文件 | 默认什么也没有：ccam 用 `claude` 替换自身（Windows 上做不到，ccam 就等 Claude Code 退出）；开启 `relay` 或 `auto_switch` 后，ccam 会在交互式会话旁边持续运行，用 `--fallback` 和 `ccam agent` 时则一直作为父进程 | 否 | 组：每个组指定它共享的项和其中的账号；一个账号可以属于多个组 |
| Paradev | TypeScript，桌面应用（Electron） | 应用及其后台服务；Managed 账号还会加上 Paradev 的路由器 | Local 账号：否；Managed 账号保存在路由器中 | 来自 `~/.claude` 的固定列表：设置、`CLAUDE.md`、扩展、MCP 服务器、对话历史 |
| claude-swap | Python 3.12+，用 uv 或 pipx 安装 | 用 `cswap run` 时什么也没有（Windows 上会等待 Claude Code）；`cswap auto` 和菜单栏应用会持续运行 | 是，替换登录信息时，以及复制到 `cswap run` 的文件夹时 | 用 `cswap run` 时：设置、`CLAUDE.md`、技能、命令、代理和规则一起共享，不含插件；对话历史可以关闭；MCP 服务器每次启动时复制 |
| CCS | Node.js 18+ 或 Bun | CCS 作为父进程一直在；账号池还会加一个本地代理 | 账号文件夹不复制；账号池保存自己的登录信息 | 每个账号可选共享或本地，对话历史按上下文组共享；MCP 服务器会复制 |
| clausona | TypeScript，Node.js 20+ | 直接运行的 `claude` 会经过一个 shell 函数；`clausona run` 让 Node 作为父进程一直在；每次退出后还会留下一个后台 Node 进程 | 否，但它会自己为闲置账号的令牌续期，以便读取它们的用量 | 除各账号自己的文件外，全部来自一个主账号；对话可选；用 `claude mcp add` 添加的服务器不共享 |
| clauth | Rust | 用 `clauth start` 时，clauth 作为父进程一直在；自动切换时还有它的终端应用或守护进程 | 是，替换登录信息时 | 整个 `~/.claude`，或者什么都不共享 |
| CAAM | Go | 取决于模式；可选的守护进程 | 是，在它的保管库模式和浅层模式下 | 取决于模式：一个文件夹、选定的扩展，或者共享对话历史但设置各自独立 |
| cux | Go | 一个包装器始终套在 `claude` 外面 | 是 | 全部：只有一个文件夹 |
| CCSwitcher、Claude Switcher | macOS 应用（Swift、Python） | 菜单栏应用 | 是 | 全部：只有一个文件夹 |

## 速度与大小

本页只实测了 ccam。其他数字是各项目自己公布的，测量的内容各不相同，所以不能用来给这些工具排名。下载大小是 2026-12-26 最新发布版本的大小。

| 工具 | 公布的速度 | 下载大小 |
| --- | --- | --- |
| ccam | 每次启动大约多花 4 ms | 4 到 5 MB |
| Paradev | – | 240 到 275 MB |
| claude-swap | – | Python 包；需要 Python |
| CCS | – | npm 包；需要 Node.js 或 Bun |
| clausona | clausona 自己启动时需要十分之一秒或更久；直接运行的 `claude` 通常从缓存的脚本启动，不经过它 | 1.5 MB；需要 Node.js |
| clauth | – | 21 到 30 MB |
| CAAM | 切换一次登录信息大约 50 ms | 11 到 12 MB（压缩后） |
| cux | 在下一个账号上重启 Claude Code 大约 2 秒 | 6.5 到 7 MB |
| CCSwitcher | – | 7.5 MB |
| Claude Switcher | – | 16 MB |

## ccam 的长处

### 登录信息留在 Claude Code 放的地方

ccam 从不把 Claude 登录信息从一处复制到另一处。每个账号的登录信息都留在自己的文件夹里，在 macOS 上则留在这个文件夹专属的钥匙串条目中，续期由 Claude Code 负责。也就不存在可能不同步的保存副本。用 `ccam import` 注册的现有 `~/.claude` 继续使用直接运行 `claude` 时的那个钥匙串条目，所以无论用哪种方式启动，都保持登录。

ccam 只在仪表盘中和运行 `ccam usage --refresh` 时为过期的令牌续期。对于钥匙串中的登录信息，ccam 会短暂启动一下 Claude Code，让它来续期。其他登录信息由 ccam 自己续期，导入的 `~/.claude` 除外：它会先加锁；只要这个账号正在运行（不管 Claude Code 是怎么启动的，包括后台会话及其守护进程），或者 Claude Code 自己正在为这份登录续期，它都会拒绝续期，所以绝不会在会话运行期间轮换令牌。

### 默认情况下，你和 Claude Code 之间什么也不运行

ccam 读取一个文件，检查链接，然后用 `claude` 替换自身（`exec`）。默认情况下，你工作时不存在任何 ccam 进程、包装器、代理或守护进程：标准输入、信号和退出码都归 Claude Code，它的请求直接发往 Anthropic。Windows 无法替换进程，所以在 Windows 上，ccam 用同一个控制台启动 Claude Code，然后等它返回退出码，除此之外什么也不做。设置 `relay = true` 或 `auto_switch = true` 后，ccam 会以同样的方式在交互式会话旁边持续运行，以便在另一个账号上继续对话；Claude Code 的请求仍然直接发往 Anthropic。

这样启动一个账号大约多花 4 ms，第 95 百分位不到 6 ms，峰值内存 12 MB（用 hyperfine 运行 [`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) 300 次）。在同一台笔记本电脑上，光是启动 Python 解释器就要 13 ms，Node.js 要 31 ms，这时程序还什么都没做。

### 由组决定共享什么

MCP 服务器、`settings.json`、`CLAUDE.md`、扩展（代理、命令、技能、插件）和对话历史是五个独立的项。组指定它共享哪些项、包含哪些账号，所以两个工作账号可以在 `work` 组里共享对话历史，个人账号则保留自己的，三个账号又能通过 `default` 共用同样的 MCP 服务器。`ccam group set work --add memory` 在一个计划里更新组中的所有账号；[仪表盘](/features/dashboard)用复选框做同样的事，账号已经从另一个组得到的项会显示为灰色。

- MCP 服务器在启动时用 `--mcp-config` 传入，所以默认情况下，启动从不碰 `.claude.json`，也就是 Claude Code 运行时会重写的那个文件。ccam 只在明确说明的步骤中写入这个文件，写入时持有 Claude Code 的锁并先做备份：为 Remote Control 写入（会先询问）、账号退出或重新加入 MCP 共享时写入、`ccam mcp` 更改已复制到那里的服务器时写入、从 `~/.claude` 复制服务器时写入，以及运行 `ccam mcp import` 时写入。`ccam mcp add` 一次就能为整个组添加服务器。
- 其他项是指向组文件夹的链接，所以在一个账号中做的修改会立即出现在其他账号中。启动时什么也不复制。
- 登录信息、`.claude.json` 和运行状态从不共享。

### 每项更改都先展示，并留有备份

`ccam group` 和 `ccam migrate` 会先打印计划，在移动任何东西之前征求确认。如果某个文件在账号和组之间不一致，由你选择：保留组的、用你的，还是合并 JSON；文件夹里的文件则保留组的副本，计划会列出不一致的文件。原始文件放进 `.ccam-backup/<time>/`；删除的账号会先退出登录，文件夹移到回收文件夹；文件通过一次重命名完成替换，所以写入中断也会留下旧文件。`--dry-run` 会显示启动、共享、迁移、快捷命令、更新和修复将做什么。`ccam doctor --fix` 会修复损坏的链接和权限。

### 在下一个账号中继续同一段对话

`ccam next --auto --continue` 同时查询所有账号的用量，打开余量最多的那个，再继续对话。共享历史时，这就是同一段对话；不共享时，Claude Code 会把它复制到新账号（`--resume <file> --fork-session`），ccam 会告诉你第一次回复要重新读取多少 token。

会话因达到限额而停止时，ccam 插件的钩子会在支持通知的终端里弹出通知，`/ccam:switch` 则把对话交给另一个账号。默认由你决定什么时候切换。开启 `auto_switch`（Linux、macOS）后，ccam 会自己移动会话，但只在 Claude Code 因限额停止会话之后，而且只转到与原账号同类的账号：同一组织的另一个席位，或另一个个人套餐（[详情](/features/auto-switch)）。

没有任何东西在后台监视你的用量；默认情况下，按用量做的选择只在同一个 Team 或 Enterprise 组织内，或在个人套餐之间进行（前提是 ccam 知道两个账号的套餐），所以公司的对话不会意外跑到私人账号上。用 `ccam statusline` 时，账号用量达到 90% 后，状态栏会提示这条命令。

脚本没法等你，所以 `ccam --fallback work -p "…"` 会替它们切换：账号达到限额时，同一条命令会以余量最多的账号重新运行，并且只输出最终跑完的那次运行的结果。不是用量限制造成的失败会原样传回。对于并行任务，`ccam pick` 会给每个任务分配一个不同的、还有余量的账号；所有账号都没有余量时，两者都以退出码 75 退出。

### 每个文件夹都用对账号

`ccam folder work ~/code/company` 让这个文件夹里所有不带账号名的启动都使用 `work`，你的其他项目则继续使用默认账号。这项设置就在每次启动都会读取的那个 `config.toml` 里，所以不会多花任何时间。

### 单个可执行文件，下载经过校验

ccam 是一个约 12 MB 的静态可执行文件，不需要安装任何运行时，支持 Linux、macOS 和 Windows。安装脚本（`install.sh`、`install.ps1`）和 `ccam update` 会用发布版本的 SHA-256 校验和核对每个下载，ccam 也从不未经询问就更新。它没有遥测，发出的请求只有这几种：向 Anthropic 查询你各个账号的用量（并行查询，3 秒超时，60 秒缓存），在仪表盘中和运行 `ccam usage --refresh` 时为过期的登录续期，仪表盘打开时向 GitHub 检查有没有更新的版本，以及你要求的下载。设置 `usage_source = "claude"` 后，连用量查询也交给 Claude Code，ccam 不发送任何令牌。

## 其他工具做得更多的地方

- Paradev 是一整个工作区：它会创建 worktree，显示 diff 和拉取请求，在云端运行代理，还有手机应用。ccam 只运行 Claude Code。
- claude-swap、clauth 和 CCSwitcher 能在账号达到限额之前，替换正在运行的会话所用的登录信息；cux 默认会在下一个账号上重启会话。ccam 用 `--fallback` 切换 `-p` 运行；只有开启了 `auto_switch`（Linux、macOS），并且是在 Claude Code 因限额停止会话之后，ccam 才会自行移动交互式会话；其他情况下由你来移动，ccam 会在达到限额时通知你，并提供 `/ccam:switch`。
- 在没有开启开发人员模式的 Windows 上，ccam 能共享文件夹，但无法共享 `settings.json` 这样的单个文件（这时第一次 `ccam add` 只共享 MCP 服务器和扩展）；claude-swap 和 CCS 在这种情况下会改为复制。
- CCSwitcher、Claude Switcher、claude-swap 和 CCS 都有自己的 macOS 菜单栏应用；ccam 的菜单需要 SwiftBar。
- Paradev、CCS、clausona、CAAM、clauth、ccswap 和 Claude Switcher 还能管理 Codex 和其他编程代理。
- clausona 还能按账号开关 MCP 服务器（ccam 按组来决定），自己统计本地的 token 费用（ccam 用 `ccam tokens` 统计 token 数，费用则交给 [ccusage](https://ccusage.com)：`ccam ccusage`），并提供在 tmux 等终端里成批运行任务的 Claude Code 插件。
- CAAM、CCSwitcher 和 Claude Switcher 可以用 Homebrew 安装，clauth 和 CAAM 会为发布的校验和签名。ccam 也可以用 Homebrew 安装，会核对校验和，但没有签名。

## 哪种适合你？

没有哪个工具适合所有人。要在终端里运行多个 Claude Code 账号，我们推荐 ccam；ccam 是我们开发的，所以请对照这些表格，看是否符合你自己的需求。

- **ccam**：多个账号并行运行、共用一套配置、在下一个账号中继续同一段对话，并且默认情况下没有任何东西在 Claude Code 旁边运行。免费，无需注册，支持 Linux、macOS 和 Windows。
- **Paradev**：在一个桌面应用里管理多种代理，带 worktree 和代码审查，支持 macOS。本地使用免费；远程访问、手机应用和云端功能需要付费。
- **claude-swap、clauth 或 CCSwitcher**：正在运行的会话在达到限额之前就换账号。claude-swap 和 clauth 也能让多个账号并行运行；CCSwitcher 是 macOS 菜单栏应用，只有一个生效的账号。
- **CCS**：在 Claude 账号之外，还要用第三方模型和本地模型，以及 Codex。
- **clausona、clauth 或 CAAM**：同时管理 Codex 账号，在终端里操作。
- **[普通的 shell 别名](/compare/aliases)**：两个账号，什么都不共享。

你能否使用多个账号，取决于适用于每个账号的条款。开始之前，请先阅读这些条款。

**Team 和 Enterprise 席位。** 自动选择账号（`ccam next`、`--fallback`、`ccam pick`、`ccam agent`、仪表盘中的 `n`，以及开启后的 [`auto_switch`](/features/auto-switch)）也会在同一个 Claude Team 或 Enterprise 组织的席位之间切换，这可能违反 Anthropic 的条款。依赖这项功能之前，请先阅读[常见问题](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)，并向你所在的组织和 Anthropic 确认。
