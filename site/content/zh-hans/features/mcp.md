---
title: "共享的 MCP 服务器"
description: "用 ccam mcp add、add-json、list、remove 和 import 为每个组维护一份 MCP 服务器列表，通过 --mcp-config 传入，或同步到每个账号中。"
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

用 `ccam mcp` 可以一次为所有账号添加 MCP 服务器，用 `ccam mcp import` 可以把你在某个会话中添加的服务器共享给其他账号。Claude Code 把用户 MCP 服务器保存在 `.claude.json` 中，而这个文件同时保存着账号的登录信息，所以不能在账号之间共享。ccam 改为把共享的服务器保存在组文件 `mcp.json` 中，并在启动时把它交给组中的每个账号。

## 用法

`ccam mcp list` 不做任何更改，接受 `--dry-run`；`add`、`add-json`、`remove` 和 `import` 不接受它，也不会做任何更改。在其中任何一个后面加上 `-h` 或 `--help`，可以查看它的帮助。

### 添加服务器

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

`ccam mcp add <name> -- <command>` 添加一个本地（stdio）服务器：Claude Code 会运行 `--` 之后的命令及其参数。`-e` 或 `--env KEY=VALUE` 为这个命令设置一个环境变量，可以重复使用。

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

`--url` 添加一个 Claude Code 通过网络访问的远程服务器。`--transport` 设置访问方式：默认的 `http`，或者 `sse`。`--header 'Name: value'` 在每个请求中附带一个 HTTP 请求头（例如令牌），可以重复使用。`add` 需要 `--` 之后的命令或 `--url` 二者之一，否则会失败并显示 `a command to run (after --) or --url is required`。`--header` 只适用于 `--url` 服务器，`--env` 只适用于命令服务器。

更改从每个账号下次启动时生效；正在运行的会话保留启动时的服务器：

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

添加组中已有的名称会替换它的定义，并打印 `updated` 而不是 `added`。只有账号属于这个组、而且这个组共享 MCP（`ccam group set <group> --add mcp`）时，账号才能用上这些服务器；如果组不共享 MCP，`add` 会提示你。

### 用 JSON 添加服务器

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

`ccam mcp add-json` 接受与 `claude mcp add-json` 相同的 JSON。定义必须是带有 `command` 或 `url` 的对象。

### 选择组

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g` 或 `--group` 把服务器放进另一个组。不指定时，如果账号共享 MCP 用的都是同一个组，`add`、`add-json` 和 `remove` 就用那个组，否则用 `default`。`import` 总是使用账号共享 MCP 所用的组，`list` 显示所有组，所以 `-g` 对它们不起作用。

### 列出和删除服务器

```sh
ccam mcp list
ccam mcp remove ctx
```

`ccam mcp list` 显示每个组的服务器：

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

在各个组下方，它会列出所有到不了其他账号的服务器：

- `only in account work: pg`：账号为自己添加的服务器；
- `only in account side, for /home/me/code/app only: notes`：为某一个文件夹添加的服务器（普通的 `claude mcp add`，见下文）；
- `account work has its own …, used in its sessions in place of the group's`：账号自己的服务器与组中某个服务器同名；
- 当前文件夹的 `.mcp.json`，连同还在等待批准它的账号（`waiting for approval in`）；
- `in no account, only in ~/.claude.json (plain claude's)` 的服务器，并附上复制它们的 [`ccam migrate --mcp`](/features/migrate) 命令。

`ccam mcp remove ctx` 把这个服务器从组中删除，也从 Remote Control 启动时在各账号 `.claude.json` 中留下的副本里删除。

### 共享账号自己的服务器

```sh
ccam mcp import work
ccam mcp import work gh --force
```

`ccam mcp import work` 把只有 `work` 才有的服务器（包括只对某一个文件夹有效的服务器）移到这个账号共享 MCP 所用的组中，先做备份，再把它们从这个账号的 `.claude.json` 中删除。如果组中已有同名但定义不同的服务器，就跳过这个服务器。`--force` 则会先保存旧的 `mcp.json`，再替换组中的定义；`--keep-local` 会把这些条目留在账号的 `.claude.json` 中（[原理](#leaving-and-joining)）。

## 工作原理

涉及的文件：

- `~/.local/share/ccam/groups/<group>/mcp.json`：共享的服务器，格式为 `{"mcpServers": {…}}`，也就是 `--mcp-config` 读取的格式。它通过临时文件和重命名写入，权限为 `0600`，因为服务器条目里常常带有 API 密钥；而且只在锁 `<group>/.mcp.json.lock` 下写入，所以同时运行的两个 `ccam mcp add` 命令都能保住各自的服务器。
- `~/.local/share/ccam/profiles/<name>/.claude.json`：Claude Code 自己的文件，保存账号的服务器。ccam 只扫描找出其中的 `mcpServers` 这一个键并读取它的值，在启动路径上从不解析整个文件。
- `~/.local/state/ccam/mcp/<name>/`：`seen` 文件、`sync-stamp`（带有 ccam 写入的每个副本的哈希值，用来区分没人改过的副本和你编辑过的副本）、`sync-checked`（sync 策略上次看到的内容）、`kept`（账号退出 MCP 共享时保留的服务器），以及 `.claude.json` 的备份。

共有两种策略，由 `~/.config/ccam/config.toml` 中的 `mcp_strategy` 设置。默认是 flag 策略：

<!-- motion:mcp-flag -->

1. ccam 找到账号的 MCP 组，用一次 `stat` 确认组的 `mcp.json` 存在，但不解析它。
2. ccam 把 `--mcp-config=<path>` 紧跟在 `claude` 之后、你自己的参数之前，所以你自己的 `--mcp-config` 或 `--strict-mcp-config` 仍会在此基础上生效。
3. ccam 检查账号的 `.claude.json` 自上次启动以来是否有变化，有变化时才解析其中的服务器。
4. ccam 用 Claude Code 替换自身（`exec`）。

这个参数紧跟在 `claude` 之后，位于你的参数之前：

<!-- motion:launch-mcp -->

路径以单个参数 `--mcp-config=<path>` 传入，而不是拆成两个参数。Claude Code 的 `--mcp-config` 接受多个值，所以 `claude --mcp-config a.json "prompt"` 会把提示当作第二个配置文件读取，并以 `MCP config file not found` 失败。单参数形式避免了这个问题，后面跟着提示或子命令也能正常工作。ccam 像 Claude Code 一样从参数中读出 Claude Code 的子命令，跳过选项及其值，并在 Claude Code 不接受这个参数的地方省略它：`remote-control` 或 `rc`（见下文）、放在最前面的后台会话命令（`attach`、`logs`、`stop`、`kill`、`respawn`、`rm`），以及 `ccam work mcp list`、`get` 和 `remove`。对于后面这三个，ccam 会改为在标准错误中列出组的服务器：

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

其他所有子命令和所有会话都保留这个参数。Claude Code 会在账号自己的服务器之外，再加载 `--mcp-config` 中的服务器；名称冲突时，`.claude.json` 中的条目优先。flag 策略只在以下情况写入 `.claude.json`：Remote Control、账号退出或重新加入 MCP 共享时（[见下文](#leaving-and-joining)），以及运行 `ccam mcp import` 时。

`claude remote-control`（`rc`）不接受 `--mcp-config`，它的会话只从 `.claude.json` 读取服务器。对于 `ccam work rc`，ccam 不加这个参数，并在终端上询问是否像 `sync` 策略那样，先做备份再把组的服务器复制到 `.claude.json` 中。在副本存在之前它会一直询问，之后只有在组的 `mcp.json` 变化或某个已复制的服务器消失后才会再问（[Remote Control](/guides/remote-control#what-ccam-does)）。由于名称冲突时这种副本优先于 `--mcp-config`，`ccam mcp add`、`add-json`、`remove` 和 `import` 会更新组中其他账号持有的副本：

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

只有副本发生变化时才会出现 `✓ Updated` 这一行。旧版本 ccam 创建的副本也会以同样的方式更新，`ccam migrate` 之后的副本也是如此。

在会话中用 `claude mcp add` 添加的服务器只会进入那个账号的 `.claude.json`。普通的 `claude mcp add` 使用本地作用域：服务器只在那一个文件夹中为那一个账号加载（加上 `-s user` 则这个账号在所有文件夹中都能使用）。添加发生时 ccam 看不到，因为 Claude Code 已经替换了 ccam 进程，所以 ccam 会在下次启动时检查。`seen` 文件保存 `.claude.json` 的修改时间和已经提示过的服务器名称。时间不一致时，ccam 把这些名称与组比较，为每个新服务器打印一次提示，不等待输入；两种策略都是如此：

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

如果账号自己的服务器与组中的服务器同名，提示也会列出来，因为在这个账号的会话中，账号自己的服务器优先。

设置 `mcp_strategy = "sync"` 时，这些服务器会作为普通的用户服务器出现在 `claude mcp list` 和 `/mcp` 中，ccam 会在启动前把它们写入每个账号的 `.claude.json`：

<!-- motion:mcp-sync -->

1. ccam 把组的 `mcp.json` 的修改时间与 `sync-stamp` 比较，把账号的 `.claude.json` 与上次看到的内容比较。如果两者都没有变化，就不再做别的事。否则，它还会检查组中的每个服务器是否仍在 `.claude.json` 中，并把消失的副本放回去（`put back group default's MCP servers that were gone from account work's .claude.json: ctx`）。
2. 获取 Claude Code 自己的锁，也就是文件旁边用 `mkdir` 创建的 `.claude.json.lock` 文件夹。它最多等待 2 秒，并把存在超过 10 秒的锁视为失效，与 Claude Code 所用的锁库做法相同。
3. 把当前的 `.claude.json` 保存到状态文件夹中的 `backups/`，只保留最新的 5 份。
4. 在 `mcpServers` 中设置组中的每个服务器，删除它以前写入、但组中已经没有的服务器；只有内容有变化时，才以文件原有的权限原子地写入。它只更改或删除自己写入、此后没有人改动过的副本。如果账号自己有一个与组服务器同名的服务器，ccam 会保留账号的服务器，并说明一次：`account work has its own MCP servers fs, so group default's servers with those names are not copied there`。
5. 记录新的时间戳和每个副本的哈希值，然后 Claude Code 在不带 `--mcp-config` 的情况下启动。

如果这个账号有会话正在运行，无论 Claude Code 是怎样启动的，都会跳过同步并显示 `ccam: account work is already running, skipping MCP sync`，因为 Claude Code 运行时会改写 `.claude.json`。同步失败时会打印 `ccam: MCP sync failed (launching anyway): …`，然后照常启动。

### 退出与加入

停止共享 MCP 的账号（`ccam group leave`、`ccam group set --remove mcp`、`ccam group remove --leave`）会保留组的服务器：计划会先做备份，再把它们复制到这个账号的 `.claude.json` 中，账号自己的同名服务器保持不变。加上 `--fresh` 时，它不会得到任何服务器，计划会列出将不再加载的服务器。它再次加入有这些服务器的组时，没有人改动过的保留副本会删除，这样组之后的修改就能对它生效。

`ccam mcp import` 把账号自己的服务器移到它的组中：

<!-- motion:mcp-import -->

ccam 读取账号的服务器，包括它自己的服务器和只对某一个文件夹有效的服务器，并把每一个与组中的同名服务器比较，比较时忽略键的顺序和空白。文件夹服务器会变成对所有文件夹都有效的组服务器（`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`）；同一个名称有两个不同的文件夹定义时会拒绝导入。插件的服务器不在导入范围内，因为它们由插件提供。组中没有的服务器，或者组中定义相同的服务器，会复制过去。定义不同的服务器会跳过，因为其他所有账号用的都是组中的定义：

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

使用 `--force` 时，组中的服务器会被替换，之前的 `mcp.json` 会先保存到组文件夹内的 `.ccam-backup/<time>/mcp.json`。然后，ccam 在同一把锁下、在状态文件夹中做好备份之后，一次写入就从账号的 `.claude.json` 中删除已复制的条目，包括账号自己的和文件夹的。从读取组的 `mcp.json` 起，ccam 就一直锁着它，直到这些条目删除完毕，这样在此期间就没有人能把这个服务器从组中删除。之所以要这样做，是因为名称冲突时账号的条目会优先于组中的条目。使用 `--keep-local` 时，这些条目会留在账号的 `.claude.json` 中。

## 安全性与边界情况

- **登录。** 通过 OAuth 登录的服务器把令牌保存在每个账号的 `.credentials.json`（`mcpOAuth`）中，而不是服务器列表中，所以共享服务器并不会共享它的登录。请在每个账号中用 `/mcp` 各登录一次。ccam 从不复制登录，[`ccam migrate`](/features/migrate) 也不会：复制过去的刷新令牌会把其他所有持有者登出。如果某个账号没有登录某些服务器、而另一个账号已经登录，[`ccam ext`](/features/ext) 和 `ccam doctor` 会列出这些服务器，`ccam next --continue` 也会说明新账号缺少哪些登录。组永远不会拿到登录文件。
- **正在运行的账号。** `import` 会复制到组中，但保留正在运行的账号自己的条目，并提示你；会话结束后请再运行一次。同步会跳过正在运行的账号。两者也都能发现不经 ccam 启动的 Claude Code 会话。
- **为 Remote Control 制作的副本。** 正在运行的账号的副本不会改动：`Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` 设置 `mcp_strategy = "sync"` 时无需更新，因为每次启动都会同步。
- **损坏的文件。** 如果 `.claude.json` 不是有效的 JSON，同步不会动它，并报告错误。如果 2 秒内拿不到锁，ccam 会报告 `could not lock … (Claude Code is writing the file)`。
- **不共享 MCP 的账号。** `import` 会拒绝执行，并提示你先把这个账号放进一个共享 MCP 的组（`ccam group join <group> side`）。
- **组名。** `-g` 只接受组名；组名会成为 `groups/` 下的一个文件夹，所以 `../x` 这样的名称会被拒绝。

## 相关内容

- [在账号之间共享](/features/share)
- [复制现有配置](/features/migrate)
- [在 ccam 中使用 Remote Control](/guides/remote-control)
- [命令参考](/docs/commands)
