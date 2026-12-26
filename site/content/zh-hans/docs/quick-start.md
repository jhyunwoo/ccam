---
title: "首次设置"
metaTitle: "首次设置：添加和切换 Claude Code 账号"
description: "从零开始设置 ccam：添加 Claude Code 账号，迁移现有设置，为每个账号配一个 ccwork 这样的快捷命令，开启插件并查看用量。"
updated: 2026-12-26
order: 2
translation: machine
sourceHash: "a786d54356d8"
---

本页带你从刚装好 ccam 开始，一步步配置到只输入一个词就能切换账号。请先[安装 ccam](/docs/install)；ccam 要配合 Claude Code 使用。如果你已经在用 Claude Code，开始之前请先读本页末尾的[已经在用 ~/.claude？](#already-using-claude)。

## 1. 添加第一个账号

```sh
ccam add
```

向导会问你账号名称（例如 `personal` 或 `work`）、这个账号要和其他账号共享哪些项，以及是否创建快捷命令（见第 3 步）。然后它运行 `claude auth login`，打开浏览器让你登录。在远程机器上，浏览器最后可能停在一个打不开的 `http://localhost:…/callback` 页面；把这个地址粘贴到终端里，ccam 就会完成登录。登录完成后，你会看到：

```console
✓ personal (me@example.com) added
  no shortcut (add one with `ccam shortcut personal ccpersonal`)
```

## 2. 迁移现有设置

如果以前用过 Claude Code，你的设置、`CLAUDE.md` 和扩展都在 `~/.claude` 里，MCP 服务器则在 `~/.claude.json` 里。添加第一个账号后，向导会提议把它们复制到共享的 `default` 组，让每个账号都能用上。如果你当时选择了不复制，或者添加账号时没有使用向导，请自己运行：

```sh
ccam migrate
```

无论哪种方式，ccam 都会先列出要复制的内容，征得你的同意后再复制。它只读取 `~/.claude`，从不复制登录信息；除非你加上 `--history`，否则不会复制对话历史。详情参见[复制现有配置](/features/share#copy-an-existing-setup)。

## 3. 添加第二个账号

```sh
ccam add work
```

名称已经在命令行里给出，所以向导会跳过这一步，直接列出可加入的组，`default` 已勾选。这次给账号设一个专属的快捷命令，例如 `ccwork`，这样输入一个词就能启动它。选完组后，向导会问：

```console
 Create a shortcut command for work? [y/N]
 A command such as ccwork that opens Claude Code as this account.
```

按 `y`，然后输入名称；或者直接按回车，使用建议的名称：

```console
 Shortcut name [ccwork]: █
 a-z, 0-9, '.', '-' and '_'; Enter alone uses ccwork
```

接着在浏览器中用另一个账号登录。ccam 会显示添加好的账号和快捷命令：

```console
✓ work (work@example.com) added
  shortcut: ccwork
```

## 4. 切换账号

`ccam work` 会以 work 账号启动 Claude Code。如果你跳过了快捷命令那一步，随时都可以补上：

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

现在，下面每条命令都会以 work 账号启动 Claude Code（`2` 是它在 `ccam list` 中的编号）：

```sh
ccwork
ccam work
ccam 2
```

只运行 `ccam` 会打开[仪表盘](/features/dashboard)：用方向键或账号编号移到某个账号，然后按回车。启动账号的所有方式，参见[切换账号](/features/launch)。

快捷命令或账号名后面的所有内容都会原样传给 Claude Code，所以你熟悉的选项照样能用：

```sh
ccwork --resume
ccam work -p "fix the failing test" --output-format json
cat error.log | ccwork -p "what caused this?"
```

## 5. 开启插件和状态栏

再做两步，应对用量限制会轻松很多。首先，在 Claude Code 中安装 ccam 插件：

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

会话因用量限制停下时，插件会通知你，并记下这个账号已达到限额，免得 ccam 过早地再次选中它；它还会添加 `/ccam:switch`，并让 Claude 用 `ccam agent` 把任务的一部分交给你的其他账号。插件只需安装一次：`default` 组共享扩展和 `settings.json`，组里的每个账号都会得到这个插件。`ccam ext` 会显示哪些账号加载了它。[技能与插件](/docs/skills)介绍了每个技能和命令各有什么用处。

然后把账号名和用量显示在 Claude Code 的状态栏中：

```sh
ccam statusline install
```

现在状态栏会显示类似 `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h` 的内容（每个限额都有一条进度条和距离重置的时间），快到限额时你心里早就有数。

## 6. 选择共享内容

默认情况下，MCP 服务器、`settings.json`、全局 `CLAUDE.md` 和扩展（代理、命令、技能和插件）通过 `default` 组在账号之间共享，对话历史则不共享。如果想跨账号继续对话，就把它加进这个组：

```sh
ccam group set default --add history
```

ccam 改动任何内容之前，都会先列出每个账号要移动哪些内容。详情参见[在账号之间共享](/features/share)。

## 7. 查看用量，达到限额后继续工作

```sh
ccam usage
ccam next --continue
```

`ccam usage` 显示每个账号的 5 小时用量和每周用量（[所有账号的用量](/features/usage)）。某个账号达到限额时，`ccam next --continue` 会以下一个账号打开同一段对话；在 Claude Code 里，用 `/ccam:switch` 也能做到（[达到用量限制后继续工作](/features/next)）。在 Linux 和 macOS 上，[自动切换](/features/auto-switch)可以替你完成这一步。遇到长任务时，Claude 还可以用 [`ccam agent`](/features/agent) 把其中一部分交给你的其他账号。

## 已经在用 ~/.claude？

直接注册它，不用重新登录：

```sh
ccam import
```

这个文件夹留在原处，直接运行 `claude` 也和以前一样。
