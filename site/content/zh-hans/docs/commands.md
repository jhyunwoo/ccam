---
title: "命令参考"
metaTitle: "ccam 命令参考"
description: "ccam 的全部命令和选项，从 ccam add、ccam <name> 到 ccam usage、ccam next 和 ccam doctor，都在这里。"
updated: 2026-12-30
order: 5
translation: machine
sourceHash: "ca733840b25d"
---

想知道一条命令会做什么而又不真正执行，就在命令前面加上 `--dry-run`，例如 `ccam --dry-run work`。启动 Claude Code 的命令（`ccam <name>`、`ccam run`、`ccam next`、`ccam agent`、`ccam attach`、`ccam ccusage`）以及 `group`、`migrate`、`folder`、`shortcut`、`pick`、`config`、`update`、`uninstall` 和 `doctor --fix` 都支持这个选项。`list`、`usage`、`share`、`ext` 这类只读命令也接受它，反正它们本来就不会改动任何东西。其余命令遇到它会直接拒绝，不会运行，`group rename` 也是如此。

<!-- commands -->

## 添加和删除账号

- `ccam add` 打开向导，依次设置名称、登录方式、组和快捷命令。
- `ccam add work --group default --group team` 不经向导直接添加 `work`，并把它放进这两个组。
- `ccam add side --shortcut ccside` 同时创建命令 `ccside`，用来启动 `side`。
- `ccam add ci --no-login` 创建 `ci` 但不登录；以后再用 `ccam login ci` 登录。
- `ccam add gw --api --base-url https://llm.example.com --auth bearer --key-from env:GW_KEY` 添加一个用 API 密钥代替 Claude 登录的账号。ccam 每次启动时读取密钥，从不保存它（[API 密钥账号](/features/api)）。
- `ccam add ci --token-from env:CLAUDE_TOKEN_CI` 添加一个用 `claude setup-token` 令牌登录的账号，令牌同样在每次启动时读取（[Setup-token 账号](/features/api#setup-token-accounts)）。
- `ccam login --expired` 依次为每个登录已失效的账号重新登录，包括登录被 Claude Code 清除的账号。
- `ccam logout side` 让 `side` 退出登录；如果 MCP 登录会随之一起清除，会先询问。
- `ccam rename work job` 把 `work` 改名为 `job`。在 macOS 上文件夹保留原名，因为钥匙串按文件夹路径保存登录信息。
- `ccam remove side` 会先询问，再删除账号。如果是受管账号（文件夹由 ccam 创建，而不是用 `ccam import` 注册的），会先让它退出登录（另一个账号持有同一份登录信息时除外），然后把它的文件夹移到 `~/.local/share/ccam/trash`。删除导入的账号时，会把它移出所在的组，并在它的文件夹里为每个共享项留一份副本。
- `ccam import ~/.claude-old --name old` 把你已有的文件夹在原地注册为 `old`；ccam 从不移动或复制登录信息。

不指定文件夹时，`ccam import` 会查找 `~/.claude` 和 `~/.claude-*`，逐个询问；失败的文件夹会报告为 `Skipped <path>: <reason>`，其余的照常注册。如果某个文件夹的名称已被占用，请用 `ccam import <folder> --name <name>` 单独导入它。

只要 Claude Code 正以某个账号运行，不管是怎么启动的（包括后台会话），`ccam rename`、`ccam remove` 和 `ccam group` 系列命令都会拒绝更改这个账号。请先退出会话。组更改还没完成时，它们同样会拒绝：``the last group change stopped halfway; finish it with `ccam doctor --fix` first``。

`ccam list --json` 输出每个账号及其编号、快捷命令、邮箱和文件夹。其中 `groups` 数组列出账号所在的组，`share` 对象把每一项（`mcp`、`settings`、`memory`、`extensions`、`history`）对应到它所来自的组，或者 `local`。

## 启动 Claude Code

`ccam <name|number> [arguments]` 以这个账号启动 Claude Code。ccam 不解析名称之后的参数，而是按原顺序传给 `claude`；标准输入、退出码和信号的表现都和直接运行 `claude` 完全一样。名称后面的 `--` 可加可不加。

`ccam` 带参数却没有账号名时（例如 `ccam -p "summarise"`），会使用为当前文件夹设置的账号，没有设置则使用默认账号：

- `ccam folder work ~/code/company` 让 `~/code/company` 及其下的所有文件夹都使用 `work`。
- `ccam folder` 列出这些文件夹，以及当前文件夹使用的账号。
- `ccam folder --remove ~/code/company` 删除这个文件夹的条目。
- `ccam use work` 把 `work` 设为默认账号。

写在账号名之前的 `--fallback`（如 `ccam --fallback work -p "fix the tests"`）用于 `-p`/`--print` 运行。账号达到用量限制时，ccam 会以余量最多的已登录账号重新运行同一条命令，并只输出最终跑完的那次运行的结果。参见[按文件夹使用账号](/features/folder)和[达到限额时重新运行](/features/next#run-again-at-the-limit)。

在账号名之前加 `--no-auto-switch`，例如 `ccam --no-auto-switch work`，那么即使 `auto_switch = true` 会移动其他会话，这个会话达到用量限制时仍留在原账号上。参见[让某个会话留在同一个账号上](/features/auto-switch#keep-one-session-on-its-account)。

`ccwork` 这样的快捷命令也以同样的方式启动对应的账号：`ccwork --resume` 和 `ccam work --resume` 效果相同。参见下文的[快捷命令](/docs/commands#shortcuts)。

## 快捷命令

- `ccam shortcut work ccwork` 为 `work` 创建快捷命令 `ccwork`；如果已经有快捷命令，就把它改成这个名字。
- `ccam shortcut work` 显示它。
- `ccam shortcut work --remove` 删除它。

快捷命令是你自己命名、用来以某个账号启动 Claude Code 的命令。它和 `ccam work` 一样，把所有参数原样交给 Claude Code，所以 `ccwork --resume` 和 `ccwork -p "hi"` 都会按你预期的那样工作。它实际上是 `~/.local/bin` 中指向 ccam 的链接。

快捷命令是可选的。`ccam add` 向导会问你要不要创建，`ccam add <name> --shortcut <command>` 则不问直接创建；`ccam list` 会显示每个账号的快捷命令，没有时显示 `-`。

名称只能使用 a-z、0-9、`.`、`-` 和 `_`。名称不能是 ccam 的命令、其他账号的快捷命令或你 `PATH` 上其他程序的名字，也不能与 `~/.local/bin` 中并非 ccam 创建的文件重名，例如你自己复制或链接的 ccam。如果在 `config.toml` 中手动编辑的快捷命令违反这些规则、名为 `claude` 或 `ccam`，或者同时分给了两个账号，`config.toml` 就会加载失败，并指出是哪个账号。

`ccam rename` 会保留快捷命令的名称，`ccam remove` 会连同账号一起删除快捷命令。`ccam shims install` 会重新创建所有账号的链接，比如在你移动了 ccam 之后；某个快捷命令的位置被别的文件占着，也不影响其他快捷命令。

## 用量与切换

- `ccam usage`（或 `ccam u`）显示所有账号的 5 小时用量和每周用量。`--watch` 每 60 秒重绘一次，`--json` 输出供脚本使用的格式，`--source claude` 让 Claude Code 去查询，这样 ccam 不会发送任何令牌。`--usable-first` 把还有余量的账号排在前面。
- `ccam usage import` 接收另一台计算机查到的用量（[来自另一台计算机的用量](/features/usage#usage-from-another-computer)）。
- `ccam tokens` 统计每个账号和每条提示词在最近 24 小时内发送和接收的 token 数，以及按 API 价格折合的费用（[`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens)）。
- `ccam next --continue` 以下一个账号继续当前文件夹中的上一段对话；加上 `--brief` 时，则从上一段对话的摘要开始一段新对话。
- `ccam next --auto` 启动余量最多的账号。`--max-usage 80` 优先选择用量低于 80% 的账号，`--wait` 在没有账号还有余量时等待重置。
- `ccam next -c --auto --dsp` 同时做到这两点，并以 `--dangerously-skip-permissions` 启动 Claude Code。
- `ccam pick` 为脚本输出余量最多的账号，`ccam "$(ccam pick)" -p "…"` 则在这个账号上启动一个任务。
- `ccam agent "…"` 以另一个账号运行任务，就像子代理一样；`ccam agent --resume <id> "…"` 则给这个代理追加任务。
- `ccam agents` 列出所有账号的后台会话，`ccam attach 49ec0028` 按 ID 或名称打开其中一个，并以启动它的账号运行。
- `ccam ccusage claude daily` 借助 ccusage 统计所有账号的 Claude Code token 用量和费用，`ccam ccusage -a work blocks --active` 显示某个账号当前的 5 小时区块。

**Team 和 Enterprise 席位。** 自动选择账号（`ccam next`、`--fallback`、`ccam pick`、`ccam agent`、仪表盘中的 `n`，以及开启后的 [`auto_switch`](/features/auto-switch)）也会在同一个 Claude Team 或 Enterprise 组织的席位之间切换，这可能违反 Anthropic 的条款。依赖这项功能之前，请先阅读[常见问题](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)，并向你所在的组织和 Anthropic 确认。

- `next --auto`、`--fallback`、`ccam pick` 和 `ccam agent` 的选择方式相同（[ccam 如何选择账号](/docs/account-selection)）：先看低于 `auto_max_usage`（`config.toml`，默认 100）的账号，再按 `auto_strategy`（`headroom`、`expiring`、`expiring-weekly` 或 `balance`；仪表盘的 Settings 选项卡可以设置它）挑选，并把 `--model` 对应的每周时间窗口计算在内。它们从不选择已达 100% 的账号（Claude Code 报告已满的窗口在重置前按 100% 计），也从不选择 API 密钥登录的账号，并且只在出发账号所属的组织内选择（用 `--cross-org` 或 `cross_org = true` 扩大范围）。设置 `use_priority = true` 后，`priority` 数字最小且仍有余量的账号排在最前（[优先级](/docs/account-selection#priority)）。
- `--wait` 的值要写在 `=` 之后（`--wait=2h`）；用空格隔开会被拒绝，并给出提示。没有账号可选时，它们以退出码 75 退出；带 `--wait` 时，则等第一个账号重置。
- 即使两个账号不共享对话历史，`ccam next --continue` 也能把对话带过去：这时由 Claude Code 把对话复制到新账号中。加上 `--brief` 时，新账号会改为开始一段新对话，起点是 ccam 为上一段对话写的摘要，写摘要时不借助任何模型（[`--brief`](/features/next#brief)）。
- 和 `ccam <name>` 不同，`ccam next` 会解析自己的选项，所以 Claude Code 的选项要放在 `--` 之后；不这样写，ccam 就会以 `unknown flag` 停止。
- `ccam agent` 在当前文件夹中用 `claude -p` 运行任务，但用的是另一个账号，而不是调用它的那个账号；权限模式和推理强度沿用调用它的会话，完成后输出 Claude 的最后一条回复。那个账号达到限额时，对话会换成另一个账号继续（[用其他账号运行子代理](/features/agent)）。在 herdr 或 Herdr 应用中，`--pane` 会改为在新窗格或终端里以交互式 Claude Code 运行任务，也可以使用调用它的账号（[在 herdr 中](/features/agent#in-herdr)）。
- 在 Claude Code 中，插件的 `/ccam:switch [account]` 用来把对话交给另一个账号，`ccam hook` 则是插件的钩子所运行的命令。
- 在 `config.toml` 中设置 `auto_switch = true`（Linux 和 macOS；默认关闭）后，用量限制钩子还会结束由 ccam 启动的交互式会话，并在另一个有余量的账号上继续它，但只限同类账号：同一组织的另一个席位，或另一个个人套餐（[`auto_switch`](/features/auto-switch)）。

参见[达到用量限制后继续工作](/features/next)、[为脚本选择账号](/features/pick)、[用其他账号运行子代理](/features/agent)和[所有账号的后台会话](/features/agents)。

## 设置

- `ccam config` 列出所有设置及其值，`ccam config --help` 解释每一项。
- `ccam config set auto_max_usage 80` 先检查值，再修改设置。
- `ccam config set work.auto false` 把 `work` 排除在自动选择之外；`ccam work` 仍会启动它。
- `ccam config set work.slot 1` 修改 `work` 的编号。如果这个编号已被占用，两个账号的编号会互换。
- `ccam config unset auto_max_usage` 把设置恢复为默认值。

单个账号的设置写成 `<account>.<setting>`：`auto`、`max_usage`、`priority` 和 `slot`。`ccam config get <setting>` 为脚本输出某一项的值，`ccam config path` 输出 `config.toml` 的位置。自动选择相关设置的作用，参见 [ccam 如何选择账号](/docs/account-selection#settings)。

## 菜单栏和 Claude Desktop

- `ccam menubar install` 通过 [SwiftBar](https://github.com/swiftbar/SwiftBar)（`brew install swiftbar`）把所有账号的用量显示在 macOS 菜单栏中。菜单还可以用某个账号打开 Claude Code、设置默认账号，以及为某个账号关闭或开启自动选择。`ccam menubar uninstall` 将其移除。
- `ccam desktop work` 为 `work` 打开一个 Claude Desktop 窗口，与你平时用的窗口和其他账号的窗口并存。`ccam desktop` 列出这些窗口，`ccam desktop work --delete` 删除其中一个窗口的文件夹。

`ccam desktop` 是实验性功能，适用于 macOS 和 Windows。每个窗口都是已安装的应用，用 `--user-data-dir` 指向自己的数据文件夹启动。Anthropic 没有为 Claude Desktop 公布这个选项，所以以后的版本可能不再接受它。每个窗口都要登录一次：ccam 不复制任何登录信息，也不检查你登录的是哪个账号。你平时用的 Claude Desktop 及其数据不会被读取或改动。在 Windows 上，应用必须按用户安装，关闭的窗口会继续运行，直到你选择 **File**，再选择 **Exit**。

## 共享

- `ccam group` 列出所有组，以及每个组共享的内容和其中的账号。
- `ccam group add team --items history --members work,side` 创建 `team` 组，让 `work` 和 `side` 共享对话历史。
- `ccam group set default --add history` 让 `default` 中的每个账号开始共享对话历史。
- `ccam group join team personal` 把 `personal` 加入 `team`。
- `ccam group leave team side --fresh` 把 `side` 移出 `team`；加上 `--fresh`，它会从空白开始，而不是带走组内各项的副本。
- `ccam share work` 显示 `work` 共享哪些内容，以及通过哪个组共享。

组让其中的账号共享各项内容；一个账号可以属于多个组，但每一项只能来自一个组。参见[在账号之间共享](/features/share)。

## 复制现有配置

- `ccam migrate` 把 `~/.claude` 复制到 `default` 组。
- `ccam --dry-run migrate` 只显示计划，不复制任何东西。
- `ccam migrate ~/.claude-work --group work --settings --mcp` 只把 `~/.claude-work` 的 `settings.json` 和 MCP 服务器复制到 `work` 组。
- `ccam migrate --history --yes` 只复制对话历史，不询问。

`ccam migrate` 把 Claude Code 文件夹中的 `settings.json`、`CLAUDE.md`、扩展和用户 MCP 服务器复制到一个组里，共享这些项的每个账号都能用上。源文件夹只读不写。

- `--settings`、`--memory`、`--extensions`、`--mcp` 和 `--history` 只复制你指定的项。不加这些选项时，在终端中会显示一个清单让你选择，除对话历史外都已勾选；在其他环境中，则复制除对话历史以外的所有内容。
- 即使 `~/.claude` 是空的或不存在，只要 `~/.claude.json` 里有服务器，`--mcp` 也能用。
- `-g` 或 `--group` 指定组。
- `-y` 或 `--yes` 不询问直接复制，文件内容不同时保留组里的副本。

MCP 登录不会复制，因为复制过去的登录会把其他持有者登出；计划会列出需要用 `/mcp` 自己登录的账号。参见[复制现有配置](/features/migrate)。

## MCP 服务器

- `ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code` 为组中的每个账号添加一个运行命令的服务器。
- `ccam mcp add docs --url https://mcp.example.com/mcp --header "Authorization: Bearer $TOKEN"` 添加一个远程服务器，每次请求都带上指定的请求头。
- `ccam mcp add-json db '{"type":"stdio","command":"db-mcp"}'` 用 `claude mcp add-json` 所接受的 JSON 添加服务器。
- `ccam mcp list` 列出每个组的服务器，以及只有某一个账号才有的服务器。
- `ccam mcp import work gh` 把只有 `work` 才有的服务器 `gh` 移到它的组里。
- `ccam mcp remove fs` 从组中删除一个服务器。

`ccam mcp import <account>` 把只有这个账号才有的服务器移到它的组里，包括只对某一个文件夹有效的服务器（用普通的 `claude mcp add` 添加的），移过去之后它们会在所有文件夹中加载。如果组里已有同名但定义不同的服务器，就跳过它；加上 `--force` 可以替换组中的副本，ccam 会先备份。

## 维护

- `ccam doctor` 检查 ccam 的配置，不做任何更改；`ccam doctor --fix` 修复可以安全修复的问题，并保留备份（[检查与修复](/features/doctor)）。
- `ccam statusline install` 在 Claude Code 的状态栏中显示账号名和它的用量。
- `ccam ext` 显示每个账号的技能、命令、MCP 服务器和钩子，以及导致它们无法加载的问题。
- `ccam shims install` 重新创建快捷命令的链接。
- `ccam update` 安装最新版本的 ccam，`ccam update --check` 只告诉你有没有更新的版本。
- `ccam uninstall` 删除所有账号、ccam 的文件夹以及 ccam 本身。
- `ccam version`、`ccam -v` 和 `ccam --version` 输出版本号。
- `ccam completion bash` 输出 bash 的补全脚本；`zsh`、`fish` 和 `powershell` 用法相同。

`ccam update` 在替换 ccam 之前会核对新版本的 SHA-256 校验和，`--version v0.2.0` 可以安装指定的版本。用 `.deb` 软件包安装的 ccam 则改用 apt 更新。参见[更新](/docs/install#update)。

`ccam uninstall` 会先列出要删除的内容并征求确认：像 `ccam remove` 那样删除每个账号，再删除快捷命令、ccam 的文件夹和 `ccam` 命令。导入的文件夹会留在原处。参见[卸载](/docs/install#uninstall)。

## 文件

| 路径 | 内容 |
| --- | --- |
| `~/.config/ccam/config.toml` | 账号、组和设置（`theme`、`usage_source`、`relay`、`auto_switch`、`cross_org` …）。设置要写在文件顶部、第一个 `[[group]]`、`[[profile]]` 或 `[[folder]]` 之前：写在某个表下面的设置会归属那个表，所以 ccam 每次启动时和 `ccam doctor` 都会对此发出警告，会保存配置的命令也会拒绝执行，直到你把它移到顶部。ccam 保存这个文件时，会保留设置、表和账号上方与后面的注释，重命名的账号或组的注释也会保留；删除的账号的注释会被丢弃，跨多行的值里面的注释也会被丢弃 |
| `~/.local/share/ccam/profiles/<name>/` | 每个账号的 `CLAUDE_CONFIG_DIR` |
| `~/.local/share/ccam/desktop/<name>/` | 每个账号的 Claude Desktop 窗口的数据文件夹 |
| `~/.local/share/ccam/groups/<group>/` | 共享的设置、MCP 服务器、扩展和对话历史 |
| `~/.local/state/ccam/` | 用量缓存、用量限制记录、锁、交接记录和其他状态（见表格下方的列表） |
| `~/.local/bin/<shortcut>` | `ccwork` 这样的快捷命令，是指向 ccam 的链接 |

状态文件夹中保存着：

- 用量缓存和用量限制记录（`usage/<name>.json`、`usage/<name>.limit.json`）；
- 最近使用时间；
- 会话标记和锁（`locks/`）；
- ccam 创建的快捷命令（`shortcuts.json`）；
- 尚未完成的组更改（`group-change.json`）；
- ccam 上次查看时 `~/.claude` 和 `~/.claude.json` 的内容，这样仪表盘只提供此后有变化的部分（`claude-home.json`）；
- `/ccam:switch` 和用量限制钩子留下的交接记录（`handoff/<account>/<session>.json`）；
- `ccam pick`、`ccam agent` 或 `auto_switch` 最近一次选中各账号的时间（`picks/<name>`；一次选择在 2 分钟内有效）；
- 对话何时移到了另一个账号、移到了哪个账号，保留 180 天（`moves/<session id>`）；
- 仪表盘的 [Tokens 选项卡](/features/dashboard#the-tokens-tab)显示的每小时 token 数（`token-hours.json`）；
- `--brief` 的摘要，保留 7 天（`brief/<session>.md`）；
- `ccam agent` 运行过的对话，保留 30 天（`agent/<session id>.json`）。

设置 `XDG_CONFIG_HOME`、`XDG_DATA_HOME` 或 `XDG_STATE_HOME` 可以改变这些文件夹的位置。在 Windows 上，`~` 是 `%USERPROFILE%`，快捷命令是 `<shortcut>.exe`。
