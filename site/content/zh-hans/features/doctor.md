---
title: "检查与修复"
description: "用 ccam doctor 检查共享链接、文件权限、登录和 Claude Code 版本，再用 ccam doctor --fix 修复可以安全修复的问题。"
updated: 2026-11-29
order: 17
translation: machine
sourceHash: "15b1b632c81d"
---

`ccam doctor` 检查 ccam 的安装情况：Claude Code 可执行文件、每个账号的文件夹、登录和共享链接、共享的 MCP 服务器、用量接口以及你的快捷命令。`ccam doctor --fix` 会修复那些不丢数据就能修复的问题，要替换的文件都会先移到备份文件夹。`ccam <name>` 因共享链接问题停下时、手动恢复文件之后，或者 Claude Code 更新之后，都可以运行它。

## 用法

### 检查全部

```sh
ccam doctor
```

`ccam doctor` 运行所有检查，不做任何更改，也不接受参数。第一行一次标出所有账号的状态，让你在细看之前就知道问题出在哪里。下面每个账号一个框；不属于任何账号的结果（Claude Code、环境变量、插件、MCP 服务器、快捷命令、文件夹规则、组和设置、`auto_switch`）放在 `General` 框里。框的标题显示这个账号最严重的标记和问题数量。框内每一行是一个检查过的方面，总是先依次列出 `Folder`、`Login` 和 `Share links`，再列出其他方面，并带一个标记：`✔` 正常，`ℹ` 信息，`⚠` 警告，`✘` 错误。没有任何问题的文件夹显示 `✔ Folder  OK`。

```console
$ ccam doctor
 ⚠ General   ✘ personal   ⚠ work

 ╭─ ⚠ General · 1 problem ───────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp              │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

`ccam doctor --fix` repairs what it can.
```

在终端中，框会适应终端宽度，长消息会换行，并使用终端自己的颜色（`NO_COLOR` 可以关闭颜色）。框至少有 29 列宽，所以在窄终端上也不会有单词被截断。输出到管道或文件时没有颜色，消息也不会换行或截断，所以 `ccam doctor | grep settings.json` 能找到完整的一行；这时每个框都和最长的一行一样宽。仪表盘的 Health 选项卡显示的也是这些框。

只要还有至少一条 `✘` 结果没有修复，退出码就是 `1`，否则是 `0`。警告和信息不会让运行失败。不带 `--fix` 运行失败时，ccam 最后会输出一个空行和 `` `ccam doctor --fix` repairs what it can. ``。配置无法加载时，同样以 `1` 和一条 `ccam:` 错误结束。

### 修复可以安全修复的问题

```sh
ccam doctor --fix
```

`--fix` 运行同样的检查，然后修复那些不丢数据就能修复的问题：要替换的文件会先放进备份文件夹，每种修复都列在[工作原理](#how-it-works)中。每条已修复的结果都以 `→ fixed` 结尾，不再算作问题：

```console
$ ccam doctor --fix
 ✔ General   ✔ personal   ⚠ work

 ╭─ ✔ General ───────────────────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp → fixed      │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✔ personal ──────────────────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700) → fixed        │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600) →   │
 │                fixed                                                      │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link → fixed     │
 │ ℹ              settings.json differed from the group's copy, which it now │
 │                uses; this account's copy is in                            │
 │                /home/me/.local/share/ccam/profiles/personal/.ccam-        │
 │                backup/20261023-212553/settings.json                       │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯
```

### 预览修复

```sh
ccam --dry-run doctor --fix
```

加上 `--dry-run` 后，ccam 会运行所有检查，但即使带了 `--fix` 也不做任何修复。它输出 `ccam doctor` 的结果，再加上 `--fix` 会移到一边的内容：

```text
ℹ settings.json differs from the group's copy: --fix would use the group's, and move this account's copy to /home/me/.local/share/ccam/profiles/personal/.ccam-backup/20261023-212543/settings.json
```

## 工作原理

各项检查按固定顺序运行，结果按账号分别显示在各自的框里。ccam 加载 `~/.config/ccam/config.toml` 并运行检查；每条结果都注明它属于哪个账号、检查的是哪个方面，ccam 再把结果归入各个框。试运行即使带了 `--fix` 也不会修复任何东西。

<!-- motion:doctor-checks -->

中间那一组检查对每个账号各运行一次。各项检查及 `--fix` 的处理如下：

1. **Claude Code 版本**。像启动器一样解析 `claude` 可执行文件，并运行 `claude --version`。找不到可执行文件、`claude_bin` 不是可执行文件，或者 `--version` 失败，都算错误。不修复。
2. **环境中的凭据**。设置了 `CLAUDE_CODE_OAUTH_TOKEN`、`ANTHROPIC_API_KEY` 或 `ANTHROPIC_AUTH_TOKEN` 时发出警告：从这个 shell 启动的每个账号都会继承它，而且 Claude Code 会优先用它，而不是账号自己的登录信息。不修复，请自行取消设置。
3. **文件夹**。账号文件夹不存在算错误，这个账号的检查就此结束。权限中设置了任何组或其他用户的权限位算警告；`--fix` 会运行 `chmod 0700`。如果导入的 `~/.claude` 在 `~/.claude.json` 之外还有自己的 `.claude.json`，算作信息：这时 `ccam main` 和直接运行的 `claude` 会各自保存登录信息和 MCP 服务器。Windows 没有权限位，所以在 Windows 上会跳过这项检查和下面的 `0600` 检查；你用户配置文件里的文件夹由它的访问控制列表保护。
4. **登录文件**。用 `lstat` 检查 `.credentials.json`。如果它是符号链接，算错误，因为每个账号都必须有自己的令牌，这一项不修复。权限不是 `0600` 算警告；`--fix` 会运行 `chmod 0600`。

   然后读取登录信息（在 macOS 上先从钥匙串读取）。没有登录，或者登录文件里没有登录信息，算警告，并提示使用 `ccam login <name>`。刷新令牌过期，或者服务器拒绝后 Claude Code 清除了登录信息，算错误 `` login expired → `ccam login <name>` ``；访问令牌过期只算信息，因为 Claude Code 会在下次启动时为它续期。登录信息保存在 Windows 凭据管理器中时，只算信息，因为 ccam 读不到它。有效的登录会显示这个文件夹当前登录的邮箱和套餐（`login valid (dev@company.com, Claude Team · Acme)`）。这些都不修复；`ccam login --expired` 会为所有需要登录的账号登录。
5. **共享链接**。只用 `lstat` 和 `readlink`，把各项可以共享的每个路径与账号所在的组逐一比对。它报告五种情况：缺少链接；链接指向别处；本该是链接的位置是普通文件；某一项已改为本地，却还留着链接；链接正确，但它指向的组文件夹不存在（`the group folder it links to is missing (…), so Claude Code cannot save there (ccam doctor --fix makes it)`；启动时不检查这一点）。缺少链接和组文件夹不存在算警告，其余算错误。

   从组复制回来时中途停止的情况也会报告：`--fix` 会把暂存的完整副本放到位，但如果之后某次启动又重新创建了这个路径，它会指出存放完整副本的文件夹，让你自己处理。较新版本的 ccam 才加进某一项的路径（对话历史的 `file-history/`、`tasks/` 和 `paste-cache/`，设置的 `keybindings.json`），在账号仍有自己的副本时只算警告：`is not shared with the group yet (ccam doctor --fix shares it; if the group has its own copy, that one is kept and this one backed up)`。启动从不会因为它们而停下。
6. **未知条目**。列出账号文件夹中 ccam 不认识的顶层名称，提示 Claude Code 的文件夹结构可能变了。仅为信息。
7. **插件路径**。插件注册表（`installed_plugins.json`、`known_marketplaces.json`）保存的是绝对路径。在每个组的 `plugins/` 中，经过某个账号文件夹的路径会在这个账号被删除或改名后失效。`--fix` 会把它们改写为组文件夹的路径，对注册表文件做一次原子写入。
8. **MCP 服务器**。每个组的 `mcp.json` 只加载一次。文件无法读取算错误；服务器定义无效算警告。直接运行 `claude` 时所用的 `~/.claude.json` 里有服务器、却没有任何账号加载它们时，算警告，并给出复制它们的 `ccam migrate --mcp` 命令（有多个组共享 MCP 时还会带上 `--group <a|b>`）。组中只有一个账号才有的服务器算信息，并给出共享它们的 `ccam mcp import` 命令；其他账号已经登录了某些 MCP 服务器、而某个账号还没有时，这个账号会收到一条警告，提示用 `/mcp` 登录（ccam 从不复制登录）。不修复。
9. **用量响应格式**。绕过缓存，逐个账号查询用量接口，直到有一个账号响应为止，整个过程共用一个 4 秒的超时。设置 `usage_source = "claude"` 时，改为让 Claude Code 为其中一个账号查询。如果响应已经无法解析，它会警告 `ccam usage` 将退回使用状态栏缓存；如果没有任何账号响应，就作为信息说明这一点（`could not check the usage response format: …`）。这是唯一会用到网络的检查。
10. **快捷命令**。仅在有账号设置了快捷命令时检查。`~/.local/bin` 中缺少链接算警告；ccam 创建的快捷命令如果仍在运行旧版 ccam（已被替换或移走的那个），也算警告（`shortcuts in <bin> that run another ccam (one replaced or moved): …`）。`--fix` 只创建和更新 ccam 自己创建、并记录在 `~/.local/state/ccam/shortcuts.json` 中的链接，从不碰其他文件。只有这些链接都创建成功，警告才会以 `→ fixed` 结尾；某个链接无法创建时，会附上原因。如果快捷命令运行的是另一个仍然安装着的 ccam，它照样能用，所以 `ccam doctor` 只把它列为信息；`--fix` 会把它指向当前这个 ccam 可执行文件。bin 文件夹不在 `PATH` 上算警告，不修复。
11. **文件夹规则**。仅在存在 [`ccam folder`](/features/folder) 条目时检查。条目对应的账号不存在算错误，条目对应的文件夹已不存在算警告。两者都不修复，因为删除条目会改变在那里启动的账号。
12. **组和设置**。不是账号的组成员、名称后来变成了 ccam 命令的账号（用 `ccam run <name>` 启动它，或者给它改名）、未知的 `theme` 或 `usage_source`，以及 `config.toml` 中 ccam 不读取的行，都算警告。最后一种通常是写在 `[[group]]`、`[[profile]]` 或 `[[folder]]` 表下面的设置，它会被当成那个表的一部分（`config.toml line 43: relay is read as part of the [profile.login] table above it; settings for all accounts go above the first [[group]], [[profile]] or [[folder]]`）；改正之前，会更改配置的命令都会拒绝执行。不修复。
13. **登录**。从每个文件夹的 `.claude.json` 读取它登录的是谁。如果文件夹现在登录的账号与 `ccam login` 记录的不同（例如在会话中执行过 `/login`），算警告；没有登录记录的账号（例如导入的账号，或旧版 ccam 创建的账号）会按记录的邮箱比较。某个文件夹和另一个文件夹登录的是同一个 Claude 账号，也算警告：两者共用用量限制。某个文件夹和另一个文件夹持有同一个登录令牌，也就是复制出来的文件夹（包括直接运行 `claude` 时所用的 `~/.claude`），算错误，因为谁先续期，另一方就会被登出；运行 `ccam login <name>`，给它一份自己的登录信息。不修复。
14. **`auto_switch`**。仅在 `auto_switch = true` 时检查。`General` 框中会有一条信息，说明 `auto_switch` 做什么，并链接到[它的说明](/features/auto-switch)。账号中每有一种带席位的套餐（Claude Team、Claude Enterprise），就会有一行列出这些账号，说明 `auto_switch` 会在同一组织的席位之间移动会话，引用 Anthropic 关于席位的规定并附上帮助中心的链接，然后把选择权交给你。早于 2.1.214 的 Claude Code 版本不会把自己的进程（`CLAUDE_PID`）告诉钩子，会话根本无法移动，所以这种情况在那里算警告。

    没有 ccam 插件或插件已关闭的账号，会在自己的框中收到一条警告，附带在 Claude Code 中修复的命令：`auto_switch is on, but work does not have the ccam plugin, so its sessions are not moved. In Claude Code as work: /plugin install ccam --marketplace jhyunwoo/ccam`（或 `/plugin enable ccam@ccam`）。API 密钥账号不在检查之列。在 Windows 上只有一行：`auto_switch is ignored on Windows; with relay = true, /ccam:switch followed by /exit still moves a conversation to another account.` 不修复。

在检查各个账号之前，如果有中途停止的**组更改**，会在 `General` 框中报告为错误：``the last group change stopped halfway (ccam doctor --fix finishes it; noted in ~/.local/state/ccam/group-change.json)``。`--fix` 会按原定的顺序、沿用当时对冲突给出的回答把它完成；在此之前，其他组更改、重命名或删除都不会开始。完成之前，ccam 只会为涉及的账号创建缺少的链接。如果无法完成，错误信息会说明：删除那个文件，就等于放弃这次更改剩下的部分。

`ccam --dry-run doctor --fix` 会显示这个顺序（`--fix finishes it in its order (b, a, c), with the answers given to its conflicts`），以及每个账号的那部分会把哪些内容移到一边。另一个 ccam 进程正在执行的组更改算作信息；在它进行期间，`--fix` 不修复任何共享链接（`its share links are not repaired while another ccam changes the groups; …`）。`--fix` 修复期间会持有 `~/.local/state/ccam/group-change.lock`，完成一次更改后会重新读取 `config.toml`。

### 修复共享链接

启动时，ccam 会当场创建缺少的链接，但遇到任何可能丢数据的情况都会停下，并让你用这个命令修复：

```console
$ ccam work
ccam: stopped because of share link problems:
  /home/me/.local/share/ccam/profiles/work/CLAUDE.md: set to shared but is a real file, not a link
Repair them with `ccam doctor --fix`, then run again
```

遇到任何共享链接问题，`--fix` 都会把账号当前的共享设置同时当作旧状态和新状态，重新规划这个账号的共享，然后执行这个计划。ccam 根据磁盘上的实际情况推导出每一步，得到的计划和 `ccam group` 更改时一模一样，所以修复遵循的规则与加入组相同。

<!-- motion:doctor-repair -->

这里的 `settings.json` 是一个普通文件。由于组里已经有一个不同的 `settings.json`，冲突采用默认选择 `keep group`，保留组的副本。账号的文件移到账号文件夹内的 `.ccam-backup/<time>/settings.json`，ccam 再把这个路径链接到组。`--fix` 会说明这一点：`settings.json differed from the group's copy, which it now uses; this account's copy is in …`。其他情况如下：

- 如果组里还没有副本，账号的文件会移入组中，成为组的第一份内容。
- 对于文件夹，组里没有的文件会移入组中。与组的副本完全相同的文件会被删除，内容不同的文件放进备份，并在一条说明中列出（`projects: 1 file differs from the group's copy (-w/memory/MEMORY.md); the group's is kept, the account's stays in …`）。
- 缺少的组文件夹会先创建。
- 对于 `history.jsonl`，默认是 `merge by line`：先是组里的行，再是你新增的行。组原来的副本保存在 `.ccam-backup/<time>/group/` 中。
- 指向其他组的链接会被替换。指向 ccam 之外某个文件夹的链接会放进备份；如果组是空的，它的内容就成为组的初始内容。
- 某一项已改为本地却仍留着的链接会被移除，账号会得到一份组内容的副本。

除了移除链接、删除与组的副本完全相同的文件之外，每一步都是把数据移进组或备份文件夹。不会丢失任何东西。

## 安全性与边界情况

- 单独运行 `ccam doctor` 从不更改任何东西。在脚本中，把 `--dry-run` 和 `--fix` 一起用，就能确保安全。
- 对于正在运行的账号，不管 Claude Code 是怎么启动的，`doctor --fix` 都只创建缺少的链接和组文件夹，这不会丢失任何东西。如果还有其他问题，它会加上 `` is running; quit Claude Code there, then run `ccam doctor --fix` again to repair the rest ``，因为会话还在不断写入修复时要移动的那些文件。
- 如果共享修复失败，ccam 会为这个账号报告 `could not repair share links: <error>`，并跳过它的未知条目检查。其他账号照常检查。
- 如果 `ccam group` 的更改中途失败，新的组已经保存，这次更改也记录在 `~/.local/state/ccam/group-change.json` 中；ccam 会让你用 `ccam doctor --fix` 完成，它会执行剩下的部分，包括 MCP 相关的步骤。
- 作为符号链接的 `.credentials.json`、过期的登录和环境中的凭据只会报告，从不更改。
- 插件注册表的改写是原子写入的，但不会复制到 `.ccam-backup/`。

## 相关内容

- [在账号之间共享](/features/share)
- [复制现有配置](/features/migrate)
- [命令参考](/docs/commands)
