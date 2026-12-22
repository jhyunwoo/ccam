---
title: "技能与插件"
metaTitle: "ccam 的 Claude Code 技能与插件"
description: "安装 ccam 的 Claude Code 插件，了解每个技能和命令做什么、什么时候用，以及对 Claude 说什么才能启动它。"
updated: 2026-12-22
order: 7
translation: machine
sourceHash: "834faec1b4ae"
---

`ccam` 是在终端里输入的命令。插件把它带进 Claude Code，这样你就可以用平常的话来问：“哪个账号还有余量？”“这件事用我的其他账号来做。”“为什么这里找不到这个技能？”Claude 会替你运行合适的 `ccam` 命令。

插件一共有三个，大多数人只需要第一个。

| 插件 | 用途 | 添加的内容 |
| --- | --- | --- |
| `ccam` | 在 Claude Code 里处理你的账号 | `ccam` 技能、`/ccam:usage`、`/ccam:switch`、`/ccam:ext`、`/ccam:agent-driven-development`，以及达到用量限制时的通知 |
| `ccam-agents` | 查看为你的会话工作的代理 | 对话旁边的一个窗格，以及 `/ccam-agents` |
| `ccam-herdr` | 在 herdr 或 Herdr 应用中使用 ccam | herdr 侧边栏和 Herdr 应用终端上的账号名称，以及重启后能恢复的对话 |

技能是一组指令，你的请求与它匹配时 Claude 就会去读，所以不必记住它的名字。以 `/` 开头的要你自己输入。请求合适时，Claude 也可能自己启动 `/ccam:usage`、`/ccam:ext` 和 `/ccam:agent-driven-development`。`/ccam:switch` 只有在你自己输入时才会运行。

## 我该用哪个？

| 你想要 | 用这个 |
| --- | --- |
| 看哪个账号还有余量 | [`/ccam:usage`](#ccam-usage-see-every-account-s-usage)，或者直接问 Claude |
| 在另一个账号上继续这段对话 | [`/ccam:switch`](#ccam-switch-continue-on-another-account) |
| 让其他账号分担大任务的一部分 | [`ccam` 技能](#the-ccam-skill-ask-in-plain-words)：“这件事用我的其他账号来做” |
| 执行一份书面计划，每个任务之后都有审查 | [`/ccam:agent-driven-development`](#ccam-agent-driven-development-carry-out-a-plan) |
| 查明某个账号里为什么缺少技能或 MCP 服务器 | [`/ccam:ext`](#ccam-ext-find-out-what-is-missing) |
| 看有哪些代理在运行，各以哪个账号运行 | [`ccam-agents`](#the-ccam-agents-plugin-watch-the-agents) |
| 在 herdr 或 Herdr 应用中区分各个账号 | [`ccam-herdr`](#the-ccam-herdr-plugin-names-and-restores) |

## 安装插件

需要先装好 ccam 本身（[安装 ccam](/docs/install)），而且 `ccam` 必须在 Claude Code 看得到的 `PATH` 里。下面的命令需要 Claude Code 2.1.292 或更高版本；运行 `claude update` 可以得到最新版本。

### 1. 安装

用 ccam 启动 Claude Code，例如 `ccam work`，然后在它的提示符处输入：

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

另外两个插件，需要时再装：

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

```text
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

也可以在 shell 里安装。ccam 会把账号名之后的所有参数原样交给 Claude Code：

```sh
ccam work plugin install ccam --marketplace jhyunwoo/ccam
```

已经打开的会话可能要重新启动后才会加载插件。

### 2. 查看哪些账号有这个插件

通过组共享扩展和 `settings.json` 的账号（`default` 组就是这样），都会加载你装过一次的插件。`ccam ext` 会显示哪些账号有它：

```console
$ ccam ext
Plugins
             personal  work     side
  ccam@ccam  default   default  -
```

`default` 表示账号从这个组得到插件，`account` 表示账号自己的文件夹里就有。`-` 表示没有这个插件：启动这个账号（`ccam side`），在那里也装一次。`(off)` 表示已安装但被关闭；在这个账号的会话里用 `/plugin` 打开它。

### 3. 更新或移除

要获取新版本，输入 `/plugin`，在 **Installed** 选项卡中打开这个插件并选择 **Update now**，或者在 shell 里运行：

```sh
ccam work plugin update ccam@ccam
```

这些插件和 ccam 来自同一个仓库，新的技能可能用到 ccam 的新选项，所以也要运行 `ccam update`。

要移除插件，在会话里输入下面的命令。只想暂时关闭的话，用 **Installed** 选项卡。

```text
/plugin uninstall ccam@ccam
```

更新之后要重新启动会话。通过组共享这个插件的账号，也共享这些改动：在其中一个账号里更新、关闭或移除，所有账号都会跟着变。

## ccam 技能：用平常的话来问

这是你用得最多的技能，而且不用你去调用。你谈到账号、用量限制或并行工作时，Claude 就会去读它。它告诉 Claude：哪个 `ccam` 命令能回答你的问题，哪些命令必须留给你自己运行。

**适用场景**

- 要开始一件大事，想知道哪个账号还有余量；
- 一个任务太大，会用光这个账号的 5 小时限额；
- 有几件互不依赖的工作，比如要修三个包里的测试；
- 想让一个没看过你们对话的代理，对某处改动给出另一种意见；
- 某个技能或 MCP 服务器在一个账号里能用，在另一个账号里不行。

**可以这样说**

```text
Which of my accounts has the most room right now?
```

```text
Use my other accounts for this: review internal/api, internal/db and internal/web
separately, then give me one list of problems.
```

```text
Have an agent on another account review my uncommitted changes. It should only read.
```

对于第二个和第三个请求，Claude 会用 [`ccam agent`](/features/agent) 启动代理。每个代理以你的另一个账号运行，在同一个文件夹里，权限模式与你的会话相同，用量计入那个账号。Claude 等它们的答复，再汇总起来。

**分派工作之前**

- **让代理修改文件。** 代理无法向你请求权限。在默认权限模式下，它能读取，但不能修改文件或运行测试。如果需要，先按 Shift+Tab 把会话切换到 `acceptEdits` 或 `auto`。在 `acceptEdits` 下，代理只会运行你的 `permissions.allow` 规则允许的命令。
- **了解哪些账号能帮忙。** ccam 只用同类账号：从 Team 或 Enterprise 席位出发，用同一组织的其他席位；从个人套餐出发，用你的其他个人套餐。不会用 API 密钥账号。
- **查看条款。** 在另一个席位上运行工作可能违反 Anthropic 的条款。请先阅读[常见问题](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)。

要让 Claude 不用你每次开口就这样做，把它写进你的 `CLAUDE.md`：

```markdown
For big tasks, hand independent parts to my other accounts with `ccam agent`.
```

**注意事项**

- 代理看不到你的对话。Claude 会为它写一个能独立看懂的任务，所以你把想要的说得越清楚，结果越好。
- 同时修改同一个文件的代理会互相覆盖。要求分成互不重叠的几部分。
- 在 herdr 和 Herdr 应用中，每个代理会在自己的窗格或终端里打开。你可以在那里回答它的权限提问，它也可能以你正在用的账号运行。
- 分派工作本身要花一些时间，也要消耗用量。小任务让 Claude 直接做。
- 这个技能让 Claude 把登录或移动文件的命令（如 `ccam add`、`ccam login` 或 `ccam migrate`）作为建议提出，而不是自己运行。它还告诉 Claude 永远不要替你开启[自动切换](/features/auto-switch)。

## /ccam:usage：查看所有账号的用量

Claude 查询你所有账号的 5 小时用量和每周用量，用一两句话告诉你哪个账号余量最多、哪些账号接近限额，以及限额什么时候重置。

**适用场景**：想不离开对话就快速看一眼：长任务之前、把工作交给其他账号之前，或者回答里开始提到限额的时候。

```text
/ccam:usage
```

**注意事项**

- 要看完整的表，在 Claude Code 的提示符处输入 `! ccam usage`，或者在 shell 里运行 `ccam usage`。到了限额、Claude 已经无法写摘要时，这样也行得通。
- 想一直看到这些数字，把它们放进[状态栏](/features/usage#usage-in-the-status-line)。

## /ccam:switch：在另一个账号上继续

把这段对话交给另一个账号。你带着整段对话，从停下的地方接着做。

**适用场景**

- 这个账号已经达到限额或快到了，而你不想等重置；
- 你用错了账号开始对话，想改用正确的账号继续。原来的对话仍留在第一个账号里，除非两个账号共享对话历史。

```text
/ccam:switch
/ccam:switch side
```

然后输入 `/exit`，并在同一个文件夹中运行：

```sh
ccam next --continue
```

如果没有指定账号，ccam 会按顺序取下一个，哪怕它已经快满了。要换到余量最多的账号，改为运行：

```sh
ccam next --auto --continue
```

**注意事项**

- 到了限额时也能用，因为它在任何内容发给 Claude 之前就结束了这一轮。
- 只有你能运行它。Claude 不能用这个命令自己切换账号。
- 你指定的账号不在这段对话所属的组织内时，ccam 会先询问，例如在 Team 席位上工作时选了个人套餐。
- 在 `config.toml` 中设置 `relay = true` 后，Linux 和 macOS 上的 ccam 会替你完成 `/exit` 和第二条命令（[接力](/features/next#relay)）。
- 对话很长时，`ccam next --continue --brief` 会根据摘要开始一段新的对话，对另一个账号来说花费少得多。

会话因限额停下时，插件也会通知你，在支持桌面通知的终端里是一条桌面通知。参见[达到限额时继续](/features/next#inside-claude-code)。

## /ccam:ext：查明缺少了什么

Claude 检查每个账号加载了哪些技能、命令、插件、MCP 服务器和钩子，以及它们各自来自哪里。然后告诉你哪里坏了，用哪条命令修复。

**适用场景**

- 某个技能、命令或 MCP 服务器在一个账号里能用，在另一个账号里不行；
- 刚装了什么东西，想知道哪些账号得到了它；
- 某个账号里的 MCP 服务器要求你重新登录。

```text
/ccam:ext
```

**注意事项**

- 它只查看，不修改。要看完整列表，在 shell 里运行 `ccam ext`。要修复损坏的链接，运行 `ccam doctor --fix`；要共享某个账号自己添加的服务器，运行 `ccam mcp import <account> <server>`。
- [每个账号的扩展](/features/ext)解释了每一列，以及它能报告的每种问题。

## /ccam:agent-driven-development：执行一份计划

用你的其他账号，按任务逐个执行一份书面的实现计划。每个任务由一个代理写代码、测试并提交，再由另一个代理审查。重要的问题会先修复并再次审查，然后才开始下一个任务，最多五轮。小问题，以及五轮之后仍未解决的问题，会记下来留到最后，那时再由一个代理审查整个分支。

**适用场景**

- 你有一份计划，包含几个彼此依赖不紧的任务；
- 工作太长，一个账号的限额不够；
- 希望每一步都由没有写这部分代码的代理来审查。

**不适合的情况**：还没有计划（先让 Claude 写一份）、改动很小，或者任务纠缠得很紧、必须一次做完。每个任务之后都审查，比在一段对话里全做完要多花用量。

**使用方法**

1. 把计划放在一个文件里，所在的 git 仓库至少有一次提交。每个任务需要一个标题，如 `## Task 1: Add the parser`，其中用英文单词 `Task`。可以让 Claude 来写：`Write an implementation plan to docs/plan.md, with a heading "## Task N: …" for each task.`
2. 阅读并修改计划。之后 Claude 会一路做下去，不会每一步都问你。
3. 按 Shift+Tab 把权限模式设为 `acceptEdits`、`auto` 或 `bypassPermissions`。代理得到的模式和你的会话相同，默认模式下它们不能修改文件。在 `acceptEdits` 下，这些账号还需要为你的测试和提交命令设置 `permissions.allow` 规则。
4. 启动：

```text
/ccam:agent-driven-development docs/plan.md
```

**注意事项**

- 它在单独的 git worktree 或分支上工作，不在 `main` 上，除非你同意。
- 遇到无法撤销的事、涉及安全的事，或者超出它所在分支的事（例如合并，或推送到共享分支），它会停下来问你；计划太含糊、没法照着做时也一样。其他的都自己决定。结束时它会列出这些决定，并问你怎么处理这个分支。
- 进度保存在你仓库的 `.ccam/add/` 中，git 会忽略它。休息之后要接着做，在同一个文件夹里再输入同一条命令。
- 能帮忙的账号和 [`ccam` 技能](#the-ccam-skill-ask-in-plain-words)相同，适用的条款也相同。
- 没有其他账号有余量时，这一步改由会话自己的子代理完成。
- 它改编自 superpowers 插件中的一个技能（subagent-driven development）。你不需要装那个插件。

## ccam-agents 插件：查看代理

在对话旁边打开一个窗格，以树的形式显示为这个会话工作的代理：你其他账号上的代理（标出每个所用的账号）和 Claude Code 自己的子代理。每个代理都显示状态、已运行多久和它的任务。状态栏显示有多少个正在运行。

**适用场景**：一次把工作交给多个代理，或者在执行一份计划，想不问 Claude 就知道进展。

```text
/ccam-agents
```

**注意事项**

- 终端宽度至少 144 列时，窗格会在第一个代理出现时自动打开。这个命令在任何宽度下都能打开它。
- 需要支持 mods 的 Claude Code 版本。没有的话，`ccam agent --list` 会打印在你其他账号上运行过的代理。
- [Agents 窗格](/docs/install#agents-pane)解释了各个符号。

## ccam-herdr 插件：账号名与恢复

适合在 herdr 或 Herdr 应用里并排运行多个会话的人。herdr 的侧边栏显示每个会话以哪个账号运行。Herdr 应用把账号作为标签保存在终端上，用 `hc get $HC_TERMINAL_ID` 可以打印出来；它的侧边栏不显示。重启后，至少完成过一轮的会话会以同一个账号回来，回到同一段对话（Windows 上的 Herdr 应用除外）。

**适用场景**：在 herdr 或 Herdr 应用里同时开着多个账号。在这两个程序之外它什么也不做。

没有需要输入的命令：从你下一次用 `ccam <name>` 启动的会话开始生效。[在 ccam 中使用 herdr 和 Herdr 应用](/guides/herdr)说明了需要的版本，以及确认它在工作的检查方法。

## 综合运用

**大任务之前。** 输入 `/ccam:usage`。如果这个账号快满了，就在另一个账号上开始工作（`ccam side`），或者让 Claude 把工作分给你的其他账号。

**工作中途遇到限额。** 输入 `/ccam:switch`，再输入 `/exit`，然后运行 `ccam next --auto --continue`。想让 ccam 替你做完这些，先读[自动切换](/features/auto-switch)，包括 Anthropic 的条款怎么说。

**一个要做一整天的功能。** 让 Claude 写一份计划，读一遍，再运行 `/ccam:agent-driven-development`。装了 `ccam-agents` 的话，可以在窗格里跟踪进度。

**只有一个账号有的新 MCP 服务器。** 输入 `/ccam:ext`，再运行 Claude 建议的命令。

## 技能没有反应时

1. 输入 `/`，在列表里找 `ccam:`。如果没有，说明插件没有加载：在 shell 里运行 `ccam ext`，看 `Plugins` 部分。
2. 重新启动会话。会话打开期间安装或更新的插件可能还没加载。
3. 在 Claude Code 的提示符处输入 `! ccam version`。如果提示找不到命令，把 ccam 所在的文件夹加到 `PATH` 里（[安装 ccam](/docs/install)），再重新启动 Claude Code。
4. 如果 Claude 自己动手做了，而你想让其他账号来做，就直接点名：“用 `ccam agent`”。也可以输入 `/ccam:ccam`，让 Claude 去读这个技能。
5. 运行 `ccam doctor`。它会找出损坏的链接、登录和插件路径。
