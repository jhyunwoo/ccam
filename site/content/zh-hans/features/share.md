---
title: "在账号之间共享"
description: "ccam 的组在 Claude Code 账号之间共享 MCP 服务器、settings.json、CLAUDE.md、扩展和对话历史，而每个账号的登录信息始终各自独立。"
updated: 2026-11-29
order: 7
translation: machine
sourceHash: "737df85c56b7"
---

每个账号都保留自己的登录信息。其他内容都可以通过**组**共享：组规定共享哪些项、包含哪些账号，ccam 把这些账号的相应文件链接到同一个文件夹 `~/.local/share/ccam/groups/<group>/`，所以在一个账号中做的更改会出现在所有账号中。

## 可以共享的内容

| 项 | 共享的内容 |
| --- | --- |
| `mcp` | MCP 服务器：组的 `mcp.json`，在启动时传给 Claude Code（[共享的 MCP 服务器](/features/mcp)） |
| `settings` | `settings.json`：权限、钩子、模型、状态栏 |
| `memory` | 全局 `CLAUDE.md` |
| `extensions` | `agents/`、`commands/`、`skills/`、`plugins/`、`output-styles/`、`rules/` |
| `history` | 对话历史：`projects/` 和 `history.jsonl`，让另一个账号可以继续同一段对话 |

你的第一个账号会创建 `default` 组，它共享除对话历史以外的所有内容；之后添加的账号都会加入这个组，除非你另行指定。如果账号所属的组都不共享某一项，这一项就留在账号自己的文件夹中。

登录文件 `.credentials.json` 和 `.claude.json` 永远不会共享。ccam 只链接一份固定列表中的路径，而这两个文件不在列表中。

## 组

最常见的更改，是让一个账号中的对话能在另一个账号中继续。为此，把对话历史加入组：

```sh
ccam group set default --add history
```

这样，`default` 中的所有账号就共享同一份对话历史。一个账号可以属于多个组，但每一项只能来自一个组。如果只想让 `work` 和 `side` 共享对话历史，而不与你的其他账号共享，就不要让 `default` 共享对话历史，而是给这两个账号单独建一个组。在 `config.toml` 中，这样的设置写作：

```toml
[[group]]
name = 'default'
items = ['mcp', 'settings', 'memory', 'extensions']
members = ['personal', 'work', 'side']

[[group]]
name = 'team'
items = ['history']
members = ['work', 'side']
```

`ccam share work` 显示一个账号共享哪些内容，以及通过哪个组共享。[仪表盘](/features/dashboard)的 **Groups** 选项卡也能做同样的更改；在某个账号上按 `s`，就可以选择它所属的组。

## 用法

账号用名称或编号指定，项则写成由 `mcp`、`settings`、`memory`、`extensions` 和 `history` 组成的逗号分隔列表。添加账号时，可以用 `ccam add --group <group>`（可重复使用）或 `--no-group` 选择它所属的组（[添加账号](/features/accounts)）。

### 查看组

```sh
ccam group
ccam group show default
ccam share work
```

`ccam group`（或 `ccam group list`）列出所有组、每个组共享的内容及其账号。`ccam group show default` 还会显示组的文件夹和 MCP 服务器。`ccam share work` 则从账号这一侧来看：一个账号共享哪些内容，以及通过哪个组共享。

```console
$ ccam group
Group    Shares                          Accounts
default  mcp settings memory extensions  personal, work, side
team     history                         work, side

$ ccam share work
Sharing for work
  mcp         MCP servers                        group default
  settings    settings.json                      group default
  memory      global CLAUDE.md                   group default
  extensions  agents, commands, skills, plugins  group default
  history     conversation history               group team
Groups: default, team. Change them with `ccam group`.
```

### 创建组

```sh
ccam group add team --items history --members work,side
```

`ccam group add` 创建一个组，在 `--members` 给出的账号之间共享 `--items` 给出的项。也可以省略 `--members`，之后再用 `ccam group join` 添加账号。这些账号中相应项的副本会移入组的文件夹：第一份副本成为组的内容，其余的合并进去，内容不同的文件都保留在各账号的备份中（[账号开始共享时](#when-an-account-starts-sharing)）。`--from <account>` 决定谁的副本最先放进去；不指定时，默认账号排在最前，其余账号按编号排列。

### 更改组共享的内容

```sh
ccam group set default --add history
ccam group set default --remove history --fresh
ccam group set team --items history,memory --from work
```

`--add` 让组中的每个账号开始共享这些项，`--remove` 让它们停止共享；两者可以同时使用。`--items` 则直接设置完整的列表，不能与前两者一起使用。停止共享某一项的账号会保留一份组中内容的副本；加上 `--fresh` 时则不带副本，从空白开始（导入的文件夹仍会保留一份）。`--from` 的作用与 `ccam group add` 中相同。

### 添加和移出账号

```sh
ccam group join team personal
ccam group join team personal --replace
ccam group leave team side
```

`ccam group join team personal` 把 `personal` 加入 `team`，让它开始共享这个组的项。如果某个账号已经从另一个组获得了其中某一项，加入会被拒绝；`--replace` 会先让它退出那个组。`ccam group leave team side` 把 `side` 移出组：它会保留一份组中各项的副本，包括 MCP 服务器；加上 `--fresh` 时则不带这些内容（[账号停止共享时](#when-an-account-stops-sharing)）。两个命令都可以一次指定多个账号。

### 重命名和删除组

```sh
ccam group rename team pair
ccam group remove pair --leave
```

`ccam group rename team pair` 只在配置中重命名组，所以什么都不会移动。`ccam group remove pair --leave` 先把组中的账号移出（每个账号都带走一份各项的副本），再删除这个组；不加 `--leave` 时，仍有账号的组不能删除（[详情](#renaming-removing-and-the-old-format)）。

### 计划、询问和试运行

```sh
ccam --dry-run group set default --add history
```

每个会移动数据的命令都会先打印计划，对每个与组中副本不同的文件逐一询问，并在改动任何内容之前询问 `Proceed? [y/N]`：

```console
$ ccam group set default --add history
Plan (paths in /home/me/.local/share/ccam):
personal: +history (group default)
  move     projects, history.jsonl: profiles/personal → groups/default (first content of the group)
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/personal → groups/default
work: +history (group default)
  merge    new files in projects: profiles/work → groups/default
  conflict profiles/work/history.jsonl ↔ groups/default/history.jsonl: merge by line
  back up  projects, history.jsonl: profiles/work → profiles/work/.ccam-backup/20261023-213057
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/work → groups/default
  Note: projects: 1 file differs from the group's copy (-home-me-code-app/s1.jsonl); the group's is kept, the account's stays in profiles/work/.ccam-backup/20261023-213057/projects
Proceed? [y/N]
```

`--dry-run` 只打印计划，不做任何更改；`ccam group rename` 本来就不移动任何内容，所以不接受它。`--prefer group|mine|merge` 用同一种方式处理所有冲突，不再逐一询问。`-y` 或 `--yes` 不询问直接执行，这时冲突按 `--prefer` 处理，没有指定时按每个文件的默认选项处理（[冲突](#how-it-works)）。

## 账号开始共享时

某个账号开始共享某一项时（它加入了一个组，或者它所在的组添加了这一项），ccam 会：

1. 为每个账号打印一份计划，列出将要移动、复制或链接的每个文件，并在开始前征求你的确认；
2. 如果组仍为空，就把账号的文件移入组文件夹；否则只添加组中还没有的文件；
3. 同一个文件内容不同时，询问你是保留组中的版本、使用你的版本，还是合并 JSON；
4. 把你的原始文件保留在账号文件夹内的 `.ccam-backup/<time>/` 中；
5. 用指向组的链接替换原始文件。

对话文件以会话 ID 命名，所以多个账号的对话历史可以合并在一起而不会冲突。

Claude Code 正以某个账号运行时，无论它是怎样启动的（包括后台会话），ccam 都不会更改这个账号，因为会话会不断写入正要移动的文件。请先退出会话。ccam 在保存前还会再检查一次，所以即使会话是在 ccam 等你回答期间启动的，它也能发现。

## 账号停止共享时

```sh
ccam group leave team work
ccam group set default --remove history
```

`ccam group leave team work` 把一个账号移出组，`ccam group set default --remove history` 让整个组停止共享某一项。无论哪种方式，链接都会移除，账号会得到一份组中当前内容的副本；组的 MCP 服务器会写入它自己的 `.claude.json`，与它自己的服务器放在一起。如果想从空白开始，请加上 `--fresh`；这时计划会列出将不再加载的 MCP 服务器。`~/.claude` 这样的导入文件夹总会保留一份副本。组的内容仍为其他账号保留。

## 复制现有配置

如果你在使用 ccam 之前就用过 Claude Code，设置就在 `~/.claude` 中，MCP 服务器在 `~/.claude.json` 中。`ccam migrate` 会把它们复制到一个组中，让共享这些项的每个账号都能用上：

```sh
ccam migrate
```

ccam 会先显示将要复制的内容并征求确认。它只读取 `~/.claude`，从不复制登录信息，只有加上 `--history` 时才复制对话历史。清单、选项和 MCP 登录的说明见[复制现有配置](/features/migrate)。

## MCP 服务器

Claude Code 把 MCP 服务器和登录信息一起保存在 `.claude.json` 中，所以这个文件不能共享。ccam 改为把组的服务器保存在组的 `mcp.json` 中，并用 `--mcp-config=<group>/mcp.json` 启动 Claude Code：

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp list
```

你在会话中用 `claude mcp add` 添加的服务器只留在那个账号中；这个账号下次启动时，ccam 会列出这个服务器，并给出把它移到组中的命令（`ccam mcp import work gh`）。通过 OAuth 登录的服务器把登录保存在每个账号自己的登录信息中，所以需要在每个账号中用 `/mcp` 各登录一次。命令、`sync` 策略和 Remote Control 的说明见[共享的 MCP 服务器](/features/mcp)。

## 同一文件夹中的两个账号

共享对话历史的账号会写入相同的文件。如果你在某个文件夹中启动第二个 Claude Code 会话，而同一组的另一个账号已经在这个文件夹中运行，ccam 会发出警告，并询问是否继续。

## 工作原理

涉及的文件：

- `~/.config/ccam/config.toml`：`[[group]]` 条目，包括 `name`、`items`、`members`，以及文件夹名与组名不同时的 `dir`。
- `~/.local/share/ccam/profiles/<name>/`：账号的 `CLAUDE_CONFIG_DIR`。
- `~/.local/share/ccam/groups/<folder>/`：共享的副本。

读取 `config.toml` 时，ccam 会根据每个账号所属的组，为每一项确定一个文件夹。五个账号大约只需 25 µs，所以启动时仍然只读取 `config.toml`。如果配置会让某个账号从两个组获得同一项，这个配置就是错误的，修正之前什么都无法启动。

更改是在配置的副本上进行的：

1. 命令编辑这份副本，编辑时会检查规则。
2. ccam 比较新旧配置，为每个项有变化的账号构建计划。这些计划依次构建，每个计划都能看到前面的计划将放入组文件夹的内容，所以只有第一个账号会把自己的副本移进去。组的第一份副本按以下顺序取得：组文件夹（如果已有副本）、`--from` 指定的账号、默认账号，然后是按编号排列的其他账号。
3. 如果其中某个账号正在运行，无论 Claude Code 是怎样启动的，ccam 都会拒绝执行（``work is running; quit Claude Code there first, then change the groups (`ccam agents` lists the sessions)``）；在没有开启开发人员模式的 Windows 上，如果某个文件需要链接，也会拒绝。
4. ccam 处理冲突（逐一询问，或按 `--prefer`），打印计划并请你确认。
5. 保存前一刻，ccam 会再检查一次。如果在 ccam 等你回答期间有账号启动，更改会停止；如果另一个 ccam 进程在此期间更改了同样的组，更改也会停止（`the groups changed while this plan waited; nothing was moved, make the change again`）。移动任何内容之前，新配置会先保存，这次更改也会记在 `~/.local/state/ccam/group-change.json` 中。如果某一步中途停止，这条记录会保留下来：`ccam doctor --fix` 会按原来的顺序、用你给出的回答完成这次更改，包括 MCP 相关的步骤；在此之前，其他组更改都不会开始（``the last group change stopped halfway; finish it with `ccam doctor --fix` first``）。
6. MCP 相关的步骤最先执行。账号把扩展移出某个组时，组的插件列表中凡是经过某个账号文件夹的路径，都会改为指向组文件夹（计划中的 `group plugin lists:`）。然后各个计划按顺序执行。每一步都是把数据移入组或备份文件夹；只有与组中副本完全相同的文件才会直接删除，而不是备份。

ccam 维护一份允许列表，列出每一项涵盖的路径。不在列表中的内容永远进不了组。ccam 还把 `.credentials.json` 和 `.claude.json` 明确列为永不共享，如果其中任何一个出现在列表中，ccam 会以内部错误停止。`mcp` 这一项没有路径：服务器列表位于 `.claude.json` 内部，所以 [MCP 共享](/features/mcp)通过组的 `mcp.json` 实现。

下面是 `side` 开始共享对话历史、而组中已有内容时，`projects/` 这个文件夹的变化：

<!-- motion:share-on -->

如果组中这个路径下还没有内容，这个账号就是第一个共享它的账号，它的文件夹会原样移过去。否则，组中缺少的文件会逐个移入组中，两边都有的文件留在账号的文件夹中，组里的版本保持不变。与组中完全相同的文件会删除，计划会列出内容不同的文件（`Note: projects: 1 file differs from the group's copy (…); the group's is kept, the account's stays in …`）。

然后，账号的这个文件夹移到账号文件夹内的 `.ccam-backup/<time>/`，原位置换成链接。如果组中的条目本身就是指向加入账号自身条目的链接，账号的内容会进入组中取代它。对话文件以会话 ID 命名，所以多个账号的对话历史可以合并而不会冲突。`plugins/` 中的注册表保存的是经过账号文件夹的绝对路径；ccam 会把它们改为指向组的文件夹，如果组中已有注册表，就把账号的条目合并进去。

离开组时，链接的处理方向相反：

<!-- motion:share-off -->

ccam 先把组中当前的内容复制到账号文件夹内的 `.ccam-backup/incomplete-<name>`，复制完成后才替换链接。如果复制中途停止，链接保持原样，`ccam doctor --fix` 会重新复制（这种收尾的计划会显示 `restore <entry>: … (copied back from the group before a stop)`）。组的内容仍为其他账号保留。

- 只有链接仍像制定计划时那样指向组文件夹内部，ccam 才会移除它。此后发生了变化的路径，例如原来是链接的位置变成了普通文件，会保持原样，更改也会停止。
- 使用 `--fresh` 时跳过复制。
- 如果一个账号把某一项移到文件夹仍为空的组，它会带上一份自己原先看到的内容，所以它的文件得以保留。这份副本在完整之前暂存在 `<group>/.ccam-incomplete-<name>` 中。
- 停止共享 MCP 的账号会保留组的服务器：它们会写入这个账号自己的 `.claude.json`（并保留备份），但账号已有同名服务器的除外，那些服务器保持不变。使用 `--fresh` 时，计划会改为列出将不再加载的服务器。再次加入时，没有人改动过的副本会移除。
- 离开 `extensions` 时，组的插件列表中经过离开账号文件夹的路径也会改为指向组文件夹；对其他账号来说，改写后的路径指向的仍是同样的插件。

两边都存在、但内容不同的单个文件就是冲突：

<!-- motion:share-conflict -->

对于 `settings.json` 这样的单个文件，由你来选择；文件夹内部则保留组中的副本，计划会列出内容不同的文件。可选项取决于文件，第一个是默认值：

| 文件 | 可选项 |
| --- | --- |
| `history.jsonl` | `merge by line`、`keep group`、`use mine` |
| 其他 `.json` 文件 | `keep group`、`use mine`、`merge JSON` |
| 其他文件 | `keep group`、`use mine` |

`merge JSON` 递归合并对象，合并数组并去掉重复项；两边对同一个键设置了不同的值时，保留组中的值，所以其他账号看不到任何变化。除 `keep group` 之外的每个选项都会先把组中的副本保存到账号的 `.ccam-backup/<time>/group/`。你自己的文件总会放进备份。

每次启动时，ccam 只用 `lstat` 和 `readlink`，把列表中的每个路径与账号所属的组比较。缺少的链接当场创建。应该是链接的位置却是普通文件、链接指向错误的位置，或者链接已经失效，都会中止启动，并提示运行 `ccam doctor --fix`。

### 重命名、删除和旧格式

- `ccam group rename` 只更改配置。文件夹保留原名，组把它记录为 `dir`，所以不会移动任何内容，也不会丢失任何内容。
- 对于还有账号的组，`ccam group remove` 会拒绝执行，除非加上 `--leave`。这样每个账号都会保留一份副本，文件夹会移到 `~/.local/share/ccam/trash/`，除非另一个组还在使用它。
- 在引入组之前，`config.toml` 为每个账号保存一个 `[profile.share]` 表。ccam 会把这种格式读作组，不移动任何内容。第一次保存时，它写入新格式，并把旧文件保留为 `config.toml.bak`。由同一批账号共享的项会合并为一个以文件夹命名的组；其余的项得到 `default-history` 这样的名称，并继续使用同一个文件夹。

### 在 Windows 上

Windows 只有在开发人员模式（设置 > 系统 > 开发者选项）下，或者以管理员身份，才能创建符号链接。没有这项权限时，共享的文件夹会变成目录联接，对 Claude Code 来说效果相同。共享的文件（`settings.json`、`CLAUDE.md`、`history.jsonl`）只能是符号链接，所以需要符号链接的组更改会在移动任何内容之前被拒绝。出于同样的原因，在 Windows 上第一次运行 `ccam add` 时创建的 `default` 组只包含 `mcp` 和 `extensions`，并会说明这一点；用 `ccam add --group` 加入共享设置、全局 CLAUDE.md 或对话历史的组，也会被拒绝。

## 出现问题时

```sh
ccam doctor
ccam doctor --fix
```

如果某个共享路径变成了普通文件（例如你手动恢复了备份之后），ccam 会在启动 Claude Code 之前停止，并提示运行 `ccam doctor --fix`。修复会把这个路径重新链接到组：如果组中还没有副本，这个文件就成为组的副本；否则组保留自己的副本，你的文件放进备份，`--fix` 会告诉你备份在哪里。中途停止的组更改也由 `ccam doctor --fix` 完成（[检查与修复](/features/doctor)）。

## 安全性与边界情况

- **正在运行的账号。** 如果 Claude Code 正以某个要移动的账号运行，无论会话是不是 ccam 启动的（直接运行的 `claude`、IDE、后台会话），更改都会被拒绝，因为会话会不断写入这些文件。保存前一刻还会再检查一次。离开和加入只影响指定的账号；离开 `extensions` 时还会改写组的插件列表中的路径，但对其他账号来说，这些路径的含义不变。`--dry-run` 仍会打印计划。
- **备份。** 每个计划在账号文件夹中都有自己的 `.ccam-backup/<time>/` 文件夹。ccam 从不删除它们。
- **你自己的链接。** 如果某个路径已经是你自己创建的链接（例如指向 dotfiles 仓库），而组是空的，ccam 会把链接的目标复制到组中，再把链接本身移到备份中。链接的目标不会改动。
- **导入的文件夹。** 用 `ccam import` 在原位置注册的账号（例如 `~/.claude`）会在原位置更改，所以直接运行的 `claude` 也会看到这些变化；计划中会注明这一点。这样的账号离开组时总会保留一份副本，即使加了 `--fresh` 也一样；`ccam remove` 在取消注册这个账号之前，也会以这种方式让它退出所属的组。它在组中时，共享的文件存放在组文件夹里，所以删除 `~/.local/share/ccam` 之前，请先删除这个账号（或让它退出这些组）。
- **同一文件夹中的两个账号。** 共享对话历史的账号会写入相同的文件。如果某个文件夹中已有一个账号在运行，第二个账号在这里启动时，ccam 会发出警告并询问你。
- **手动编辑。** 如果 `members` 中列出的名称不是账号，ccam 会忽略它，`ccam doctor` 会报告这个问题。`local`、`on`、`off` 和 `none` 不能用作组名。

## 相关内容

- [共享的 MCP 服务器](/features/mcp)
- [复制现有配置](/features/migrate)
- [仪表盘](/features/dashboard)
- [ccam 的工作原理](/docs/how-it-works)
- [命令参考](/docs/commands)
