---
title: "复制现有配置"
description: "用 ccam migrate 把现有 ~/.claude 中的设置、CLAUDE.md、扩展和 MCP 服务器复制到 ccam 的组中。"
updated: 2026-12-15
order: 12
translation: machine
sourceHash: "0f97e5a6c58b"
---

如果你在使用 ccam 之前就用过 Claude Code，你的配置都在 `~/.claude` 和 `~/.claude.json` 中。`ccam migrate` 会把它们复制到一个共享组中，让通过这个组共享这些项的每个账号一开始就用上你现有的配置。ccam 只读取源文件夹，直接运行的 `claude` 照常工作。在第一次 `ccam add` 之后运行一次即可；如果 `~/.claude.json` 中有 MCP 服务器，第一次 `ccam add` 会在提示中列出它们。

此后，，[仪表盘](/features/dashboard#copying-what-claude-gained)会自己留意 `~/.claude`：当某个工具在那里安装了技能、插件或 MCP 服务器，它会提出把这些新内容复制到每个账号。`ccam migrate` 仍是手动复制的方式，可以逐项选择，也可以复制到你指定的组。

## 用法

### 用清单选择要复制的内容

```sh
ccam migrate
```

`ccam migrate` 从 `~/.claude` 复制到 `default` 组。在终端中运行，且不带项选项、也不带 `--yes` 时，ccam 会先显示一个清单：

```console
 Copy into group default

 From /home/me/.claude
 Choose what to copy (Space to toggle)
 ❯ [✔] MCP servers
   [✔] settings.json
   [✔] global CLAUDE.md
   [✔] skills, agents, commands, plugins
   [ ] conversation history

 space to toggle · enter to show the plan · esc to cancel
```

Space（或 `x`）勾选或取消光标所在的项，方向键或 `j`/`k` 移动光标，Enter 显示计划，Esc、`q` 或 Ctrl+C 会打印 `Cancelled.`。源中没有内容的项会标为 `not found`。如果你取消勾选所有项，ccam 会打印 `Nothing selected.` 并停止。

然后 ccam 打印计划，并在复制之前征求确认：

```console
$ ccam migrate --yes
Copy from /home/me/.claude into group default (/home/me/.local/share/ccam/groups/default):
  mcp         ~/.claude.json  new: fs, linear
              sign-ins        not copied (a sign-in works for one account only); sign in with /mcp: linear in personal, work
  settings    settings.json   new: 61 B
              not found, skipped: keybindings.json
  memory      CLAUDE.md       new: 11 B
  extensions  agents/         add 1 file the group lacks (6 B)
              skills/         add 1 file the group lacks (13 B)
              not found, skipped: commands/, plugins/, output-styles/, rules/
  Conversation history (projects/, history.jsonl) is not included; add --history to copy it.
✓ Copied into group default: 2 MCP servers, settings.json, CLAUDE.md, agents/, skills/
MCP sign-ins are not copied (a sign-in works for one account only). Sign in with /mcp to linear in personal, work.
Group default: personal, work
```

组只影响它自己的账号，而且只涉及它共享的项，所以摘要会列出组中的账号。如果组不共享某个复制过去的项，或者有些账号不在组中，ccam 会打印用来调整的 `ccam group set <group> --add <items>` 和 `ccam group join <group> <accounts>` 命令。

### 预览计划

```sh
ccam --dry-run migrate
```

`--dry-run` 打印计划，在任何询问或复制之前停止。清单仍会出现，所以你可以预览某种选择的结果。

### 不用清单选择项

```sh
ccam migrate --settings --mcp
ccam migrate --history --yes
```

项选项只复制你指定的项，ccam 不显示清单：

- `--settings`：`settings.json`；
- `--memory`：全局 `CLAUDE.md`；
- `--extensions`：`agents/`、`commands/`、`skills/`、`plugins/`、`output-styles/` 和 `rules/`；
- `--mcp`：用户 MCP 服务器（`.claude.json` 中的 `mcpServers`）；
- `--history`：对话历史（`projects/` 和 `history.jsonl`）。

`-y` 或 `--yes` 不询问直接复制，遇到冲突时保留组中的副本。如果你没有给出项选项，ccam 也不显示清单（因为不在终端中，或者你给了 `--yes`），它会复制除对话历史以外的所有内容；对话历史默认不复制，因为 `projects/` 可能很大。

### 从其他文件夹复制，或复制到其他组

```sh
ccam migrate ~/.claude-work --group work
```

文件夹参数指定从哪个 Claude Code 文件夹复制；不给出时，ccam 使用 `~/.claude`。`-g` 或 `--group` 指定复制到哪个组；不给出时为 `default`。`on`、`off`、`local` 和 `none` 这几个名称会被拒绝，并显示类似 `"off" cannot be a group name` 的错误信息。

## 工作原理

ccam 在复制任何内容之前会先构建完整的计划：选定项，读取源和组，为每个路径做好规划。在你确认之前，不会写入任何内容。

1. **找到源。** ccam 拒绝不存在的路径、不是文件夹的路径，以及不包含任何已知 Claude Code 条目的文件夹。如果只复制 MCP 服务器，只要 `~/.claude.json` 中有服务器，`~/.claude` 为空或不存在也没关系。ccam 会找到属于这个文件夹的 `.claude.json`：在文件夹内部；对于内部没有这个文件的 `~/.claude`，则是它旁边的 `~/.claude.json`。没有设置 `CLAUDE_CONFIG_DIR` 时，Claude Code 就把它放在那里。
2. **把项映射到路径。** 每个路径都来自组所用的同一份允许列表。MCP 服务器是通过扫描 `.claude.json` 中的那一个键读出来的，而不是解析整个文件。
3. **只复制，不移动。** 文件先写入目标旁边的临时文件，再重命名为 `~/.local/share/ccam/groups/<group>/` 中的目标文件，所以复制中断也不会留下不完整的文件。MCP 服务器在锁的保护下写入组的 `mcp.json`：其他 ccam 进程在此期间添加的服务器会保留下来，为 [Remote Control](/guides/remote-control) 制作的副本也会在之后更新。

每一项都把一个源路径映射到一个组路径：

<!-- motion:migrate-items -->

对话历史的两行是虚线，因为只有加上 `--history` 才会复制它们。`.credentials.json` 和 `.claude.json` 在 ccam 的永不共享文件列表中，永远不会进入组：如果其中任何一个出现在路径中，ccam 会以内部错误停止；遍历文件夹时，也会按名称跳过它们。

ccam 为每个路径确定一个状态，计划中的每一行描述的就是这个状态：

<!-- motion:migrate-states -->

- **Missing**：源中没有，或者本该是文件夹的位置是一个文件。每项只列出一次，显示为 `not found, skipped`。
- **Linked**：源路径已经解析到组中的副本，例如源本身就是 ccam 的账号文件夹时。
- **Same**：组中已有完全相同的内容。
- **New**：组中没有，所以整体复制。
- **Merge**：两边都有的文件夹。ccam 只添加组中没有的文件；内容不同的文件保持组中的版本，计划中会显示 `group copies kept`。对于 `plugins/`，注册表 `installed_plugins.json` 和 `known_marketplaces.json` 会合并，插件的绝对路径会改写为指向组的文件夹。
- **Conflict**：两边都有、但内容不同的文件。你可以逐个文件选择：`keep group`、`use mine`；`.json` 文件还可以选 `merge JSON`（深度合并，值冲突时以组为准），`history.jsonl` 还可以选 `merge by line`。定义不同的 MCP 服务器也算冲突，可选 `keep group` 或 `use mine`。列出的第一个选项是按 Enter 时的默认值；`--yes` 总是保留组中的副本。

这个清单与 `ccam add` 使用的是同一种；ccam 通过检查路径和 MCP 服务器列表来标出缺少的项。

### MCP 登录

通过 OAuth 登录的 MCP 服务器把令牌保存在登录文件 `.credentials.json` 的 `mcpOAuth` 下，而不是服务器列表中。ccam 不会复制它们。复制过去的登录与原登录持有同一个刷新令牌，而服务器会在第一次续期时轮换这个令牌：此后其他所有持有者（包括源 `~/.claude`）在这个服务器上的登录都会失效。因此，对于源已经登录、又复制过去的每个服务器，计划中的 `sign-ins` 一行会列出组中需要自己用 `/mcp` 登录的账号，摘要中也会再说明一次。没有令牌的条目不算登录，不会列出；已经自己登录过的账号，以及定义由组保留的服务器，也不会列出。ccam 不会写入任何登录文件。

## 安全性与边界情况

- ccam 只读取源，不会移动、链接或修改其中的任何文件，也从不写入源的登录信息；在 macOS 上，即使登录信息是从钥匙串读取的，也是如此。
- 替换组中的文件之前（无论是因为 `use mine`、合并，还是现有的 `mcp.json` 中加入了新的 MCP 服务器），ccam 都会先把组中的副本保存到 `<group>/.ccam-backup/<time>/`。每次运行的文件夹名都是唯一的，所以同一秒内的两次运行不会覆盖彼此的备份。摘要会打印这个路径。
- 使用 `--yes` 时，每个冲突都保留组中的副本，ccam 会告诉你如何改为自己选择：不带 `--yes` 再运行一次同样的命令。
- 如果没有任何内容需要更改，ccam 会打印 `Nothing to copy.`；如果每个冲突都保留组中的副本，则打印 `Nothing to copy: the group keeps its own copies.`
- 如果复制中途失败，ccam 会停止，并显示 `The source folder was not changed. Group files replaced so far are saved in`，后面跟着备份文件夹。再运行一次，就会复制那些没有完整复制的文件。
- 有多个组共享 MCP 时，`ccam doctor`、`ccam ext` 和 `ccam mcp list` 建议的命令会写成 `ccam migrate --mcp --group <a|b>`。
- 源不存在时，会以 `no Claude Code folder at <path>. Give the folder to copy from: ccam migrate <folder>` 结束。

## 相关内容

- [在账号之间共享](/features/share)
- [检查与修复](/features/doctor)
- [在一台电脑上使用多个 Claude Code 账号](/guides/multiple-claude-code-accounts)
- [CLAUDE_CONFIG_DIR 详解](/guides/claude-config-dir)
