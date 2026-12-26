---
title: "添加账号"
description: "用 ccam add 添加 Claude Code 账号，在远程机器上登录，用 ccam import 注册已有的文件夹，以及列出、重命名或删除账号。"
updated: 2026-12-26
order: 1
translation: machine
sourceHash: "710d1d1f0a06"
---

每个 ccam 账号都是一个独立的 Claude Code 配置文件夹，有自己的登录信息。`ccam add` 创建账号并登录，`ccam import` 则把你已有的文件夹（例如 `~/.claude`）注册进来。本页还会介绍如何列出、重命名和删除账号。

## 用法

凡是命令接受 `<name|number>` 的地方，都可以填账号名或编号（`ccam list` 中的 `#` 列）。`ccam list` 和 `ccam completion` 不做任何更改，所以接受 `--dry-run`。会更改账号的命令（`add`、`login`、`logout`、`use`、`rename`、`remove` 和 `import`）则不接受，并显示 `` --dry-run is not supported by `ccam add`; nothing was changed ``（消息里的命令名随实际运行的命令而变）。

### 添加账号

```sh
ccam add
```

在终端中不带选项运行 `ccam add` 会打开向导，依次经过以下步骤：

1. 账号名称（如果你还没给出）；
2. 账号的登录方式：现在用 Claude 登录、使用 API 密钥，或者稍后再用 Claude 登录；
3. 要加入哪些组，`default` 默认勾选（如果还没有任何组，则显示 `default` 组会共享哪些内容）；
4. `Create a shortcut command for work? [y/N]`；
5. 一份供你确认的摘要。

按 `Esc` 返回上一步。确认摘要后，ccam 创建账号；如果选的是现在用 Claude 登录，还会启动 `claude auth login`，在浏览器中打开登录页面。

```sh
ccam add work --shortcut ccwork
ccam add side --no-login --group default --group team
```

只要给出 `--group`、`--no-group`、`--shortcut` 或 `--no-login` 中的任何一个，或者不在终端中运行（例如从管道运行），就会跳过向导，这时必须指定名称。各个选项的处理方式如下：

- `--shortcut <command>`：在创建任何内容之前，ccam 会先按[快捷命令的规则](/features/shortcuts)检查命令名，最后一步才在 `~/.local/bin` 中创建这个命令。不加这个选项就不会创建快捷命令。
- `--group <group>`：账号加入这个组，而不是 `default`。重复使用可以加入多个组。`default` 不存在时 ccam 会创建它；但如果指定的其他组还不存在，ccam 会拒绝，并提示先用 `ccam group add` 创建。
- `--no-group`：账号不加入任何组，什么也不共享。
- `--no-login`：只创建账号，不登录。之后用 `ccam login <name>` 登录。
- `--api --key-from <source>`：账号使用 API 密钥，而不是 Claude 登录（[API 密钥账号](/features/api)）。

账号名由 1 到 32 个 `a-z`、`0-9`、`-` 和 `_` 字符组成，必须以字母或数字开头。名称不能全是数字，因为 `ccam 2` 表示编号为 2 的账号。名称也不能和 ccam 的命令同名（`add`、`list`、`ls`、`run`、`use`、`next`、`usage`、`u`、`share`、`mcp`、`login`、`logout`、`rename`、`remove`、`rm`、`import`、`migrate`、`doctor`、`shims`、`shortcut`、`completion`、`help`、`version`、`statusline`、`update`、`uninstall`、`folder`、`pick`、`ext`、`group`、`groups`、`hook`、`agent`、`agents`、`attach`、`ccusage`），这样 `ccam <name>` 永远不会有歧义。

你添加的第一个账号会成为默认账号。不带 `--group` 时，新账号会加入 `default` 组。这个组由第一个账号创建，共享 MCP 服务器、设置、`CLAUDE.md` 和扩展；参见[在账号之间共享](/features/share)。在 Windows 上，只有开启开发人员模式才能链接文件。没有开启时，第一个账号创建的 `default` 只共享 `mcp` 和 `extensions`，并会提示这一点（`Note: files can be linked on Windows only in Developer Mode (Settings > System > For developers), so group default shares only mcp, extensions. …`）；如果 `--group` 指定的组共享 settings、memory 或 history，ccam 会拒绝。

### 在远程机器上登录

通过 SSH 连接时，`claude auth login` 在浏览器这一环可能会出问题。Claude Code 在远程机器的回调服务器（`http://localhost:<port>/callback`）上等待登录结果，但完成登录的浏览器运行在你自己的电脑上，在那里这个地址什么也连不上，浏览器会显示 `ERR_CONNECTION_REFUSED` 之类的错误。不过这个地址里仍带着一次性代码，所以 ccam 可以替你把它送过去：

<!-- motion:accounts-relay -->

ccam 不会把终端直接交给 Claude Code，而是把 Claude Code 的标准输入接到一个管道上，再把你输入的每一行复制进去，所以在 Claude Code 的 `Paste code here` 提示处粘贴的代码照样能送达。如果某一行是回调地址，ccam 只在以下条件全部满足时才接受：主机是 `localhost`、`127.0.0.1` 或 `[::1]`，指定了端口，路径是 `/callback`，并且 `code` 和 `state` 都在；`http://` 可以省略。然后 ccam 像浏览器本该做的那样，在服务器上请求这个地址，超时 10 秒，不跟随重定向。请求到达正在等待的 `claude auth login` 的回调服务器（图中的虚线）。Claude Code 收到代码后保存登录信息，在 Linux 上保存在账号文件夹的 `.credentials.json` 中。无论粘贴什么内容，都不会让 ccam 去连接其他主机。

登录开始前，ccam 会打印：

```text
On a remote machine? If your browser ends up on an http://localhost:…/callback page that does not load, paste that address here.
```

成功时打印 `→ Passed the sign-in to Claude Code on this machine.`

登录在终端上等待输入时，ccam 会关闭终端的回显和行模式，你每输入一个字符就显示一个 `*`，这样粘贴的代码或回调地址不会出现在屏幕上。行编辑由 ccam 自己处理：`Enter` 发送当前行，`Backspace` 删除一个字符，在空行上按 `Ctrl+D` 结束输入。登录结束时终端会恢复原状；按下 `Ctrl+C` 或收到 `SIGTERM`、`SIGHUP` 时也会恢复，这些操作照常会结束 ccam。如果标准输入和标准错误不是终端，各行按原样复制过去。

### 注册已有的文件夹

```sh
ccam import
ccam import ~/.claude-ops --name ops
```

`ccam import` 不新建文件夹，而是把现有文件夹在原处注册为 `config.toml` 中的 `dir`。它从不移动或复制文件夹：复制出来的刷新令牌会让各个副本把彼此登出。

不指定文件夹时，它会查找尚未注册的 `~/.claude` 和 `~/.claude-*` 文件夹，逐个询问；加上 `-y` 或 `--yes` 则不询问，直接导入找到的所有文件夹。名称取自文件夹名（`~/.claude` 为 `main`，`~/.claude-work` 为 `work`，`~/.claude-2` 为 `acct2`）。如果 ccam 推导不出名称，或者名称已被占用，就列出这个文件夹，并附上应运行的 `--name` 命令。某个文件夹导入失败时，会报告 `Skipped <path>: <reason>`，其余文件夹照常导入。

`ccam import ~/.claude-ops --name ops` 把这一个文件夹注册为 `ops`；不加 `--name` 时，名称按上面的规则取自文件夹名。`--name` 必须和文件夹一起使用，所以 `ccam import --name ops` 会被拒绝，并显示 `--name needs a folder: ccam import <folder> --name ops`。

ccam 会先问完所有问题，再重新加载 `config.toml` 并注册这些文件夹，因此其他 ccam 命令在此期间保存的更改不会丢失。`✓` 行在保存之后才显示。

没有设置 `CLAUDE_CONFIG_DIR` 时，Claude Code 把 `.claude.json` 放在主目录中、`~/.claude` 的旁边。所以导入 `~/.claude` 时，如果它没有自己的 `.claude.json`，ccam 会创建链接 `~/.claude/.claude.json`，指向 `~/.claude.json`。这样直接运行 `claude` 和运行 `ccam main` 看到的就是同一个账号。

如果除了 `~/.claude.json` 之外，`~/.claude` 里还有自己的 `.claude.json`，ccam 会两个都保留，并提示你。这时 `ccam main` 用里面的文件，直接运行的 `claude` 用外面的文件，两边的登录信息和 MCP 服务器互不相通。如果只想保留一个，请把里面的文件换成链接（[doctor](/features/doctor) 也会报告这种情况）。

如果这个文件夹和某个已注册账号持有同一份登录信息（复制出来的文件夹），ccam 会提醒你：谁先续期，另一方就会被登出，所以使用前请先运行 `ccam login <name>`。

导入的账号不属于任何组，需要时用 `ccam group join <group> <name>` 加入；导入时也不会创建快捷命令。

### 列出账号和设置默认账号

```sh
ccam list
ccam list --json
ccam use 2
```

`ccam list`（或 `ccam ls`）显示编号、名称、快捷命令、邮箱、组和最近使用时间，默认账号前面标有 `*`。邮箱是这个文件夹当前登录所用的邮箱（取自它的 `.claude.json`）；如果和 ccam 记录的不同，记录的邮箱会以 `(was …)` 的形式跟在后面：

```console
$ ccam list
   #  Name      Shortcut  Email             Groups        Last used
*  1  work      ccwork    user@example.com  default team  -
   2  personal  -         me@side.dev       default       -
```

```console
$ ccam list
   #  Name      Shortcut  Email                                     Groups   Last used
*  1  work      ccwork    other@company.com (was work@example.com)  default  2m ago
```

如果账号分属多个组织，`ccam list` 会多出一列 `Organization`（个人套餐显示为 `personal`）。

`ccam list --json` 以 JSON 格式输出账号，供脚本使用。每个账号是一个对象，包含 `slot`、`shortcut`、`name`、`email`（和表格中一样，是当前登录的邮箱）、`default`、`dir`、`last_used`（账号从未启动过时省略）、`groups`、`share`、`plan` 和 `org`。`share` 把每一项（`mcp`、`settings`、`memory`、`extensions`、`history`）映射到提供它的组，或者映射到 `"local"`。

`ccam use 2` 把编号为 2 的账号设为默认账号：既没有给出账号名、当前[文件夹](/features/folder)也没有设置账号时，启动的就是默认账号。它只修改 `config.toml` 中的 `default`，没有任何选项。

### 重新登录和退出登录

```sh
ccam login work
ccam login --expired
```

`ccam login work` 按 `ccam add` 的方式让已有账号 `work` 重新登录（见[工作原理](#how-it-works)第 5、6 步）。Claude Code 只把邮箱当作登录页面的提示，所以你最后登录的可能是另一个 Claude 账号；ccam 会把新的登录信息和 `[profile.login]` 比较，发现不同就提示你（`ccam: this login is other@company.com, but work was dev@company.com before.`）。ccam 会保留新的登录信息，并告诉你如何撤销：``To undo it, run `ccam login work` again and sign in as dev@company.com.``

登录到另一个 Claude 账号时，这个账号的[用量限制记录](/features/usage#the-limit-record)也会作废，因为那些限额属于之前的 Claude 账号。如果另一个 ccam 账号登录的是同一个 Claude 账号，ccam 会提醒你这两个账号共用用量限制。

`ccam login --expired` 会依次登录所有从未登录过或登录已过期的账号。登录过期是指刷新令牌已过期，或者服务器拒绝后 Claude Code 清除了登录信息。打开第一个浏览器之前，它会先检查能否保存 `config.toml`。`--expired` 是 `ccam login` 唯一的选项。

```sh
ccam logout side
```

`ccam logout side` 在这个账号中运行 `claude auth logout`，并清除保存的邮箱；登录记录会保留，下次登录时拿来比较。Claude Code 会吊销这份登录信息，并删除它为这个账号保存的内容，包括 MCP 服务器的登录。所以遇到以下情况时，ccam 会先警告你并征求确认：

- 这份登录信息中有 MCP 登录；
- 账号正在运行（它的会话也会被登出）；
- 另一个账号的文件夹持有同一份登录信息（复制出来的文件夹），退出登录会把它一并吊销。

例如：

```console
$ ccam logout side
Logging out also removes side's MCP server sign-ins (linear); sign in to them again with /mcp.
Log out side? [y/N]
```

加上 `-y` 或 `--yes` 则不询问，直接退出登录。如果只是想换一个 Claude 账号登录，运行 `ccam login <name>` 就够了，而且这样会保留 MCP 登录。

### 重命名和删除账号

```sh
ccam rename side personal
ccam remove personal
```

`ccam rename side personal` 把账号 `side` 改名为 `personal`。账号文件夹、ccam 以这个账号名保存的状态和交接记录都会改用新名称；原来是默认账号的，改名后仍是默认账号；快捷命令保持原名，照常可用。这个命令没有选项。

`ccam remove personal` 会先征求确认。如果账号文件夹是 ccam 创建的，它会让账号退出登录，然后把文件夹移到回收文件夹 `~/.local/share/ccam/trash/`，并删除账号的快捷命令。加上 `-y` 或 `--yes` 则不询问直接删除。用 `ccam import` 注册的账号会保留文件夹和登录信息（[安全性与边界情况](#safety-and-edge-cases)）。

Claude Code 正以这个账号运行时，这两个命令都会拒绝执行。会移动哪些内容、按什么顺序移动、文件夹什么时候保留旧名称，参见[重命名和删除](#rename-and-remove)。

### Shell 补全

```sh
ccam completion zsh > "${fpath[1]}/_ccam"
```

`ccam completion zsh` 会输出 zsh 补全脚本，账号名也能补全；上面的例子把它存到 zsh 的 `fpath` 列出的第一个文件夹里。`bash`、`fish` 和 `powershell` 的用法相同，其他 shell 都会失败，并显示 `only bash, zsh, fish and powershell are supported`。

## 工作原理

添加账号时，ccam 依次创建文件夹、加入组、保存配置、登录，最后创建快捷命令。运行 `ccam add work --shortcut ccwork` 时，ccam 会执行以下步骤：

<!-- motion:accounts-add -->

1. ccam 先检查名称和快捷命令，再创建任何东西。
2. ccam 以 `0700` 权限创建 `~/.local/share/ccam/profiles/work/`，并给账号分配最小的空闲编号，所以已删除账号的编号会重新分配出去。第一个账号会成为默认账号。
3. 账号加入它的组（除非 `--group` 或 `--no-group` 另有指定，否则是 `default`；第一个账号会创建 `default`），ccam 把新建的空文件夹链接到这些组，例如把 `settings.json` 链接到 `groups/default/settings.json`。如果这一步失败，ccam 会删除新文件夹，因为留下的文件夹会让之后每次重试都因 `folder already exists` 而失败。
4. 账号经由临时文件、`fsync` 和 `rename` 保存到 `~/.config/ccam/config.toml`，所以即使中途崩溃，也不会留下写了一半的配置。
5. ccam 把 `CLAUDE_CONFIG_DIR` 设为账号文件夹，启动 `claude auth login`，并用 `--email` 传入账号上次使用的邮箱，让登录页面预先填好。登录失败时账号仍会保留，ccam 会打印错误，并提示你稍后运行 `ccam login work`。
6. ccam 从 `profiles/work/.claude.json` 中读取 `oauthAccount`：邮箱、账号 ID 和组织 ID、组织名称以及套餐（`claude_max`、`claude_team` …）。这个文件可能有好几 MB，所以 ccam 只扫描这一个键，不解析整个文件。ccam 把这些信息保存在 `config.toml` 的 `[profile.login]` 中。
7. ccam 把 `~/.local/bin/ccwork` 链接到 ccam 可执行文件（ccam 启动时会在 `config.toml` 中查找 `argv[0]`），并把这个链接记录在 `~/.local/state/ccam/shortcuts.json` 中。如果无法创建链接，账号照样添加成功，ccam 会说明原因（`Could not create shortcuts: …`），摘要中显示 `shortcut: ccwork (not created; see above)`。

登录可能要花几分钟，期间另一个 ccam 进程可能会保存配置。所以需要等待的命令会重新加载 `config.toml`，只应用自己的那一项更改（这里是邮箱），然后保存。出于同样的原因，`ccam remove` 在询问之后也会重新加载。

### 重命名和删除

`ccam rename` 和 `ccam remove` 处理的是账号文件夹，以及 ccam 在其他位置以这个账号名保存的内容，包括：

- `~/.local/state/ccam/last-used/<name>`；
- `~/.local/state/ccam/mcp/<name>`；
- 用量缓存 `~/.local/state/ccam/usage/<name>.json` 和 `<name>.statusline.json`；
- 用量限制记录 `<name>.limit.json`；
- `~/.local/state/ccam/handoff/<name>/` 中的交接记录。

`ccam remove work` 按以下顺序处理它们：

<!-- motion:accounts-remove -->

1. 账号正在运行时，`ccam remove` 先拒绝；否则征求确认，并在你回答后再检查一次（这样能发现提示期间新启动的会话）。
2. 先检查能否保存 `config.toml`，再做任何更改。
3. 如果账号共享扩展，ccam 会改写组里的 `installed_plugins.json` 和 `known_marketplaces.json`，因为 Claude Code 保存的是插件的绝对路径，这些路径可能经过这个账号的文件夹。
4. 接着，受管账号（文件夹由 ccam 创建的账号，区别于用 `ccam import` 注册的账号）会退出登录：在它的文件夹中运行 `claude auth logout`，这样回收文件夹里就不会留着仍然有效的登录信息（在 macOS 上，也不会留下以这个文件夹命名的钥匙串条目，否则之后同名的账号会继承它）。API 密钥账号会跳过这一步；另一个账号的文件夹持有同一份登录信息时也会跳过，因为退出登录会把它一并吊销。退出登录失败时会报告出来，删除照常继续。
5. ccam 把文件夹移到 `~/.local/share/ccam/trash/<name>-<time>/`，从 `config.toml` 中移除这个账号，删除上面列出的路径，以免之后同名的账号继承它们，最后删除快捷命令的链接：`✓ side removed (folder moved to /home/you/.local/share/ccam/trash/side-20261023-212306; logged out first)`。

如果最后还是无法保存 `config.toml`，文件夹会从回收文件夹移回来。要恢复已删除的账号，把文件夹从回收文件夹移回原处，再重新登录即可。

`ccam rename` 会重命名文件夹，并把其中 `plugins/` 里的插件路径从旧文件夹改写为新文件夹。它把上面这些路径改到新名称下；如果账号原来是默认账号，改名后仍然是。它还会更新交接记录，所以 `ccam next --continue` 仍能找到它们。快捷命令保持原名。如果插件路径改写失败，或者无法保存 `config.toml`，文件夹会改回原来的名称。

在 macOS 上，以及 Claude Code 把登录信息存进凭据管理器的 Windows 上，文件夹本身会保留旧名称：登录信息和 MCP 登录都按文件夹路径保存，文件夹一移动就会退出登录。这时配置会在新名称旁边用 `folder` 记下这个文件夹，ccam 会显示 `its folder stays …: the macOS Keychain keeps the login under the folder's path`。

## 安全性与边界情况

- 账号正在运行时，`ccam rename` 和 `ccam remove` 会拒绝执行，并显示 ``work is running; quit its Claude Code sessions first (`ccam agents` lists them, `ccam work stop <id>` ends a background one)``，因为会话还在不断写入这个文件夹。不管 Claude Code 是怎么启动的，这项检查都有效：通过 ccam、直接运行 `claude`、IDE、后台会话及其守护进程。
- 另一个 ccam 进程正在续期或更改这份登录信息时，`ccam rename`、`ccam remove` 和 `ccam logout` 会拒绝执行：``another ccam process is using the login of work right now (a refresh, rename, remove or logout); try again in a moment``。
- 另一个 ccam 进程正在更改组时，`ccam rename` 和 `ccam remove` 会拒绝执行，并显示 `another ccam process is changing the groups right now; try again when it is done`；如果上一次组更改中途停止，则显示 ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``。
- 对导入的账号执行 `ccam remove` 时，文件夹和登录信息都会保留，供直接运行的 `claude` 使用。如果账号在某些组中，它会先像 `ccam group leave` 那样离开这些组：每个共享项在文件夹中变成组内容的一份副本，组的 MCP 服务器写入它的 `.claude.json`。然后取消注册：`✓ main unregistered (folder ... left in place; it left its groups with a copy of what they share)`。ccam 为它的 `.claude.json` 做的备份会移到 `<folder>/.ccam-backup/mcp-<time>`；无法移动时，备份留在 `~/.local/state/ccam/mcp/<name>/backups` 中，消息会说明这一点。你的 `~/.claude` 不会移到回收文件夹。
- 两个账号不能共用一个文件夹：如果 `config.toml` 中同一个文件夹出现两次，配置会加载失败。
- 如果 `profiles/` 中已经有同名文件夹，`ccam add` 会拒绝这个名称，并提示改用 `ccam import`。在 macOS 上，如果钥匙串中还留着旧版 ccam 为新文件夹路径保存的登录信息或 MCP 登录，它也会停止，并给出删除它们的 `security delete-generic-password` 命令。如果无法保存 `config.toml`，ccam 会把新文件夹再删掉。
- `ccam import` 会拒绝已注册的文件夹、不是文件夹的路径和已被占用的名称。如果文件夹是 `~/.claude` 的副本（同一份登录信息），即使 `~/.claude` 本身没有注册，ccam 也会发出警告。
- 账号正在运行时，`ccam logout` 会先询问；`ccam login` 不做这项检查。
- 如果转交时连不上 Claude Code（例如登录已经结束），ccam 会打印 `ccam: could not pass the sign-in to Claude Code:` 和原因。HTTP 错误通常表示代码已过期；请重新开始登录。

## 相关内容

- [首次设置](/docs/quick-start)
- [切换账号](/features/launch)
- [快捷命令](/features/shortcuts)
- [在账号之间共享](/features/share)
- [API 密钥账号](/features/api)
