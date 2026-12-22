---
title: "常见问题"
metaTitle: "ccam 常见问题：使用多个 Claude Code 账号"
description: "关于 ccam、Claude Code 账号、用量限制、共享、隐私以及支持哪些系统的常见问题解答。"
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "8a178916aab6"
---

## ccam 是 Anthropic 的官方工具吗？

不是。ccam 是一个非官方的开源项目，与 Anthropic 没有关联，也未获得 Anthropic 的认可。它用的是 `CLAUDE_CONFIG_DIR` 设置，也就是 [Claude Code 文档](https://code.claude.com/docs/en/env-vars)中用来并行运行多个账号的那个设置。

## 我可以使用多个 Claude Code 账号吗？

这取决于每个账号适用的条款；如果是工作账号，还取决于你所在组织的规定：Pro 和 Max 适用 Anthropic 的[消费者条款](https://www.anthropic.com/legal/consumer-terms)（Consumer Terms），Team 和 Enterprise 适用其[商业条款](https://www.anthropic.com/legal/commercial-terms)（Commercial Terms），所有账号都适用其[使用政策](https://www.anthropic.com/legal/aup)（Usage Policy）。使用多个账号之前，请先查看这些条款。ccam 不会提高、合并或隐藏账号的限额，每个账号仍然会在达到自己的限额时停下。你要求时，它会把工作移到你的另一个账号上；如果你开启了 [`auto_switch`](/features/auto-switch)（Linux 和 macOS），它还会在达到限额时自行移动。使用之前，请确认你的账号是否允许这样做；决定权在你。

**Team 和 Enterprise 席位。** 自动选择账号（`ccam next`、`--fallback`、`ccam pick`、[`ccam agent`](/features/agent)、仪表盘中的 `n`，以及开启后的 [`auto_switch`](/features/auto-switch)）也会在同一个 Claude Team 或 Enterprise 组织的席位之间切换。Anthropic 帮助中心写道：“Each seat on a Team plan is assigned to one named individual, and only that person may use it”（Team 套餐的每个席位都分配给一位指定的个人，只有这个人可以使用），以及“Users can't route their work through another user's account to use that user's remaining usage”（用户不能通过另一位用户的账号来处理自己的工作，以使用对方剩余的用量）（[Team 套餐](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129)；[Enterprise 套餐](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)的规定相同）。因此，在席位之间使用自动选择可能违反 Anthropic 的条款。要不要在席位之间使用，由你自己决定：依赖这项功能之前，请先向你所在的组织和 Anthropic 确认。个人套餐（Pro、Max）的情况见上一段。

## ccam 能绕过用量限制吗？

不能越过任何账号自己的限额：每个账号都保留自己的限额，到了就停，ccam 不会提高、合并或隐藏它们。ccam 会把限额显示出来，并在某个账号用完时，让你换到自己的另一个账号上继续；开启 `auto_switch` 后，它会自己完成这一步（见下一个问题）。在同一个 Team 或 Enterprise 组织的席位之间，换到另一个席位上继续，用的是那个席位剩余的用量，而对于别人的席位，Anthropic 帮助中心明确不允许这样做（见上文的“Team 和 Enterprise 席位”）。

## 会话达到限额时，ccam 能自己切换账号吗？

只有你开启了才会。在 `~/.config/ccam/config.toml` 顶部设置 `auto_switch = true`（Linux 和 macOS；默认关闭，属于实验性功能）后，如果 Claude Code 因 5 小时、每周、Opus、Sonnet 或 Fable 限额停止了一个交互式会话（由 ccam 启动的会话），ccam 会结束这个会话，并以你的另一个还有余量的账号继续这段对话：同一个 Team 或 Enterprise 组织的另一个席位，或者另一个个人套餐（Pro、Max）。它从不在达到限额之前切换，从不在后台监视你的用量，也从不把工作移出或移入 Team 或 Enterprise 组织。

用在席位上时，它会把你的工作从一个席位转到另一个席位，这可能违反 Anthropic 的条款（见上文的“Team 和 Enterprise 席位”）。对于个人套餐，Anthropic 的条款没有明确规定：消费者条款禁止“through automated or non-human means”（通过自动化或非人工的方式）访问服务，除非 Anthropic 明确允许，而一次移动会代你发送一条消息。要不要开启，由你自己决定。

[`auto_switch`](/features/auto-switch) 列出了所有条件，以及一次移动的代价。

## 如何在一台电脑上使用两个 Claude Code 账号？

用 `CLAUDE_CONFIG_DIR` 给每个账号单独的配置文件夹。ccam 会替你做好这件事：为每个账号运行 `ccam add`，然后用 `ccam personal` 和 `ccam work` 启动它们，也可以用你自己命名的快捷命令，比如 `ccwork`。[首次设置](/docs/quick-start)会一步步带你完成，[指南](/guides/multiple-claude-code-accounts)还介绍了手动设置的方法。

## 如何在另一个账号上继续对话？

在这个文件夹中运行 `ccam next --continue`：它会把这个文件夹最近的一段对话带到下一个账号（加上 `--auto` 则选余量最多的账号）。在 Claude Code 中，[ccam 插件](/docs/install#claude-code-plugin)的 `/ccam:switch` 会对你当前的会话做同样的事。如果两个账号共享对话历史（`ccam group set default --add history`，或者给它们单独建一个组：`ccam group add pair --items history --members work,side`），新账号打开的就是那段对话本身；否则 Claude Code 会把它复制到新账号的对话历史里。加上 `--brief`，新账号会从一份简短的摘要开始，而不是整段对话。所有选项见[达到用量限制后继续工作](/features/next)。

## ccam 会查看或发送我的登录信息吗？

ccam 从不在账号之间共享或复制你的 Claude 登录信息，也从不复制 MCP 服务器的登录。它读取账号的访问令牌，只是为了向 Anthropic 的用量接口查询这个账号的用量，用于 `ccam usage`、仪表盘、`ccam doctor` 和自动选择（`ccam next --auto`、`ccam pick`、`ccam agent`、`--fallback`，以及会话达到限额时的 `auto_switch`）。它只在仪表盘中和运行 `ccam usage --refresh` 时为过期的令牌续期，并让 Claude Code 为 macOS 钥匙串中的登录信息续期；设置 `usage_source = "claude"` 时，它不会把令牌发到任何地方，读取保存的登录信息（那个文件或 macOS 钥匙串中的条目）也只是为了判断它是否仍然有效。`ccam ext` 和 `ccam doctor` 会读取账号各个 MCP 登录的名称，但从不读取其中的令牌。ccam 没有遥测。除了这些查询，它唯一会主动发出的请求，是仪表盘向 GitHub 检查有没有更新的 ccam 版本，其中不带任何关于你或你账号的信息。

## 如何在远程服务器上登录？

像平常一样在 SSH 会话中运行 `ccam add` 或 `ccam login <name>`。Claude Code 在服务器上等待登录，所以你电脑上的浏览器最后会停在一个打不开的 `http://localhost:<port>/callback?code=…` 页面。从浏览器复制这个地址，粘贴到终端中：ccam 会把它交给服务器上的 Claude Code，由后者完成登录。这个地址里有一次性代码，请不要分享给别人。

## 我的账号保存在哪里？

在 `~/.local/share/ccam/profiles/<name>/` 中，每个账号一个文件夹。在 macOS 上，Claude Code 把登录信息本身放在钥匙串中，条目名称由这个文件夹得出，所以 `ccam rename` 在这种情况下会保留文件夹原来的名称。

## 我现有的 ~/.claude 会怎样？

什么都不会变，除非你运行 `ccam import` 或 `ccam migrate`。导入会在原地注册这个文件夹，所以直接运行 `claude` 和运行 `ccam <name>` 用的仍是同一个账号和同一套设置。`ccam migrate` 会把其中的设置、`CLAUDE.md`、扩展和 MCP 服务器复制到共享的 `default` 组，对这个文件夹只读不写。

## ccam 支持哪些系统？

Linux（Ubuntu、Debian、Fedora、Arch、Alpine 等）、macOS 以及 Windows 10 和 11，可以原生运行，也可以在 WSL 中运行。在 Windows 上，共享 `settings.json` 这类文件需要开启开发人员模式，共享文件夹则不需要；没有开启时，第一次 `ccam add` 创建的 `default` 组只包含 MCP 服务器和扩展（[在 Windows 上共享](/features/share#on-windows)）。

## 为什么某个 MCP 服务器只出现在一个账号中？

在会话中用 `claude mcp add` 添加的服务器只为这个账号保存；不加 `-s user` 时，还只对当前文件夹有效。下次启动这个账号时 ccam 会提醒你，`ccam mcp list` 和 `ccam ext` 也会显示这些服务器；用 `ccam mcp import <account> <server>` 把服务器移到共享组。

## ccam 会拖慢 Claude Code 吗？

通过 ccam 启动 Claude Code 大约多花 4 毫秒，这是在一台笔记本电脑上用 `scripts/perf-check.sh` 测出来的。ccam 读取一个小文件，检查共享链接，然后用 `claude` 替换自身，所以默认情况下，你工作时它并不在运行。Windows 无法替换进程，所以在 Windows 上，ccam 启动 Claude Code 后只是等它结束，除此之外什么也不做。开启 `relay` 或 `auto_switch` 后，ccam 会以同样的方式在每个交互式会话旁边持续运行，以便在另一个账号上继续对话。

## 如何更新 ccam？

运行 `ccam update`。它会下载最新版本，核对校验和，然后替换 `ccam` 文件；`ccam update --check` 只告诉你有没有更新的版本。有新版本时，仪表盘也会告诉你，按 `U` 会先询问再安装；ccam 从不自行更新。如果你装的是 `.deb` 软件包，请改用 apt 安装新的 `.deb`。参见[更新](/docs/install#update)。

## 如何卸载 ccam？

运行 `ccam uninstall`。它会先列出要删除的内容并征求确认，然后删除每个账号（先退出登录）、快捷命令、`~/.config/ccam`、`~/.local/share/ccam`、`~/.local/state/ccam` 和 `ccam` 命令。导入的 `~/.claude` 会保留下来，里面留有一份它在各个组中共享过的内容。参见[安装](/docs/install#uninstall)。
