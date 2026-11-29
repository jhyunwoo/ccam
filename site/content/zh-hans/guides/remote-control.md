---
title: "在 ccam 中使用 Remote Control"
description: "用 ccam <name> rc 以任意账号启动 Claude Code 的 Remote Control：哪些选项适用、ccam 为什么提出复制共享的 MCP 服务器，以及出了问题怎么解决。"
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc` 以 `work` 账号启动 Claude Code 的 Remote Control，这样你就能在 claude.ai/code 或 Claude 手机应用中操控这台电脑上的会话。它和 `claude rc` 用法一样，只有一处不同：如果账号共享 MCP 服务器，ccam 会问一次要不要把它们复制到账号的 `.claude.json` 中，因为 Remote Control 会话只从这个文件读取服务器。

## 启动

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc` 以 `work` 账号启动 Remote Control，`ccam 2 rc` 则以 `ccam list` 中编号为 2 的账号启动。`remote-control` 是 `rc` 的完整写法。[快捷命令](/features/shortcuts)用法相同：`ccwork rc` 就是 `ccam work rc`。在你要工作的文件夹中运行这条命令，然后打开 claude.ai/code 或 Claude 应用，并用与 `work` 相同的 Claude 账号登录。

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

`rc` 之后的选项原样交给 Remote Control：`--name laptop` 给 claude.ai/code 中显示的会话命名，`--spawn worktree` 让每个新会话在各自的 git worktree 中启动（[Remote Control 选项](#remote-control-options)）。

```sh
ccam --dry-run work rc
```

写在账号之前的 `--dry-run` 只打印命令，不真正运行（[ccam 选项](#ccam-options-and-settings)）。

## 选项

这里会碰到两类选项：一类是 ccam 自己的，写在账号名之前，或者放在 ccam 的设置里；另一类是 Remote Control 的，写在 `rc` 之后，原样传给 Claude Code。

### ccam 选项和设置

| 选项或设置 | 作用 | 默认值 |
| --- | --- | --- |
| `--dry-run`（写在账号之前） | 打印环境变量和命令，有 MCP 提示时也一并打印。既不询问也不复制 | 关闭 |
| `~/.config/ccam/config.toml` 顶部的 `mcp_strategy = "sync"` | 每次启动前都把组的服务器复制到 `.claude.json`，不管是不是 Remote Control，所以从不询问 | `"flag"` |
| `ccam group leave <group> work` | 把账号移出与它共享 MCP 的组。组的服务器会作为账号自己的服务器复制到它的 `.claude.json` 中，所以 Remote Control 能用上，也不会询问；加上 `--fresh` 时，账号只带着自己的服务器重新开始 | 在 `default` 中 |

如果账号共享 MCP 服务器，而它的 `.claude.json` 里没有组当前的服务器列表，或者某个复制过去的服务器不见了，ccam 会询问 `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`。回答 `y` 就复制；回答 `N` 或直接按回车，则不带这些服务器启动。

### Remote Control 选项

`rc` 之后的所有内容都归 Claude Code 处理。下面是 Claude Code 2.1.304 中 `claude remote-control` 的选项；`ccam work rc --help` 会列出你所用版本的选项。

| 选项 | 作用 |
| --- | --- |
| `--name <name>` | 在 claude.ai/code 中显示的会话名称 |
| `--remote-control-session-name-prefix <prefix>` | 自动生成的会话名称的前缀（默认是主机名） |
| `-c`、`--continue` | 重新连接 Remote Control 为当前文件夹最后记录的会话，约 4 小时内有效 |
| `--session-id <id>` | 重新连接指定的会话 |
| `--permission-mode <mode>` | 新会话的权限模式：`acceptEdits`、`auto`、`bypassPermissions`、`default`、`dontAsk` 或 `plan` |
| `--spawn <mode>` | `same-dir`（默认）、`worktree`（每个会话一个 git worktree）或 `session`（只有一个会话，会话结束就退出） |
| `--capacity <N>` | `same-dir` 和 `worktree` 模式下同时运行的会话数上限（默认 32） |
| `--[no-]create-session-in-dir` | 启动时在当前文件夹中创建第一个会话（默认开启） |
| `--[no-]chrome` | 新会话使用 Claude in Chrome（默认关闭） |
| `-d`、`--debug`、`--debug-file <path>`、`-v`、`--verbose` | 调试输出和详细输出 |

ccam 解析 Claude Code 命令的方式和 Claude Code 自己一样，会把选项连同它的值一起跳过，所以 `ccam work rc --name laptop` 和 `ccam work --model opus rc` 都会启动 Remote Control。ccam 不认识的选项会被当作不带值的选项；保险起见，请把 `rc` 紧跟在账号名之后。

## ccam 做了什么

启动走的是平常的流程（[切换账号](/features/launch)），只是 MCP 这一步有所不同：

<!-- motion:launch-rc -->

1. 和任何一次启动一样，ccam 找到账号，检查它的共享链接，并解析 `claude` 的位置。
2. 它发现命令是 `rc` 或 `remote-control`，于是不加 `--mcp-config`。
3. 如果账号共享 MCP 服务器，它会把组的 `mcp.json` 与 `~/.local/state/ccam/mcp/work/` 中的 `sync-stamp` 比较，并检查组的每个服务器是否都还在 `.claude.json` 中。如果 `.claude.json` 已经包含当前的服务器，或者组里没有服务器，就直接跳到第 6 步。
4. 否则，它会列出会话将缺少的服务器：

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. 回答 `y` 时，它先备份 `.claude.json`，拿到 Claude Code 自己的锁，再把组的服务器加进 `mcpServers`，同时保留账号的其他服务器；如果账号自己有一个和组服务器同名的服务器，ccam 会保留账号的那个，并说明这一点。回答 `N`、没有终端，或者账号正在运行时，它不做任何更改，并给出提示：

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. 它记录这次会话，把 `CLAUDE_CONFIG_DIR` 设为账号文件夹，然后通过 `exec` 把自己替换为 `claude rc`。

之后 Remote Control 会作为服务器一直运行。它为你启动的每个会话都是这个进程的子进程，所以都以 `work` 的身份运行：使用 `work` 的登录信息、设置和对话历史，并计入 `work` 的用量限制。ccam 启动的 Remote Control 服务器运行期间，ccam 会把这个账号视为正在运行。直接用 `claude remote-control` 启动的服务器，只有在有会话时才算数；还没有会话的这种服务器，ccam 看不到。

试运行能看出区别。普通启动会把组的服务器作为参数传入，Remote Control 则不会：

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## 为什么这样设计

**Remote Control 不接受 `--mcp-config`。** 普通启动时，ccam 以 `--mcp-config=<path>` 的形式把组的服务器交给 Claude Code，从不写入 Claude Code 的文件。`claude remote-control` 会拒绝写在它命令名之前的这个选项，写在命令名之后也不接受，所以在 ccam 0.6.0 之前，凡是共享 MCP 服务器的账号，`ccam work rc` 都会失败。现在 ccam 不再加这个选项。

**它的会话只从 `.claude.json` 读取服务器。** Remote Control 启动的会话不会继承命令行中的选项。它们能找到用户 MCP 服务器的地方只有一个，就是账号的 `.claude.json`。这个文件还保存着账号的登录信息和各文件夹的状态，所以 ccam 不能像对待 `settings.json` 那样把它链接到共享副本。要让会话拿到共享的服务器列表，唯一的办法就是把服务器复制进这个文件。

**ccam 写入之前会先询问。** 在默认的 flag 策略下，ccam 启动时不会动 `.claude.json`。Remote Control 是唯一必须写入这个文件的启动方式，所以 ccam 会先询问、保留备份，并且只改动 `mcpServers`。（启动之外，退出或加入 MCP 共享以及 `ccam mcp import` 也会写入这个文件，它们的计划里都会写明。）

**账号运行时不写入。** Claude Code 在会话期间会重写 `.claude.json`，从外部做的修改会丢失或被覆盖。因此只要这个账号有任何会话在运行，包括另一个 Remote Control 服务器和不经 ccam 启动的 Claude Code，ccam 都会跳过复制。

**每次变化只问一次。** 复制之后，`sync-stamp` 会记下组的 `mcp.json` 的修改时间。只有这个文件发生变化（例如运行 `ccam mcp add` 之后），或者某个复制过去的服务器从 `.claude.json` 中消失时，ccam 才会再问。如果你回答 `N`，因为还没有副本，每次启动 Remote Control 都会再问。

**`ccam mcp` 会让副本保持最新。** 名称冲突时，`.claude.json` 中的条目优先于 `--mcp-config`，所以旧副本在普通启动时也会盖住较新的定义。因此 `ccam mcp add`、`add-json`、`remove` 和 `import`，以及 `ccam migrate`，都会更新所有没在运行的账号中的副本，并在副本有变化时告诉你：

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**没有终端时，答案就是“否”。** Remote Control 常常在脚本、服务或 `nohup` 中运行，没人能回答问题。这时 ccam 不会干等，而是不带这些服务器直接启动。

## 问题与解决方法

### Remote Control 会话中缺少共享的 MCP 服务器

可能是当时回答了 `N`、没有终端，或者账号正在运行。停止 Remote Control，关闭这个账号的其他会话，然后在终端中重新运行 `ccam work rc`，回答 `y`。如果不想再被问到，请在 `~/.config/ccam/config.toml` 中设置 `mcp_strategy = "sync"`。会话运行期间，它已加载的服务器不会变化，所以复制之后请开一个新会话。

### “Account work is running, so its .claude.json is left alone”

`work` 还有会话开着：可能是普通的 `ccam work`、快捷命令，或者另一个 Remote Control 服务器。退出它，再重新运行 `ccam work rc`。其他账号运行的会话不算在内。

### ccam 每次都询问

你还没有复制这些服务器。回答一次 `y`，或者设置 `mcp_strategy = "sync"`。如果你根本不想在 Remote Control 中使用这些服务器，就停止与这个账号共享 MCP，并且不保留这些服务器：运行 `ccam group leave default work --fresh`，或者把 MCP 放到一个单独的组里，不让这个账号加入。普通的 `ccam group leave` 会把组的服务器复制到这个账号的 `.claude.json` 中，Remote Control 也就能用上它们。

### `ccam work rc` 立即失败，并报出与 `--mcp-config` 有关的错误

你的 ccam 早于 0.6.0，会把 `--mcp-config` 传给 Remote Control。请运行 `ccam update`。如果 ccam 已经是最新版本，同样的错误说明 `rc` 之前有一个 ccam 不认识、且带值的选项，ccam 把那个值误当成了命令；请把 `rc` 紧跟在账号名之后。

### 用 `ccam mcp` 做的更改没有同步到 Remote Control

`ccam mcp add` 和 `remove` 只更新没在运行的账号中的副本，并会提示：`Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` 停止 Remote Control 后重新启动；ccam 会发现 `mcp.json` 变了，并再次询问。

### 用的是我自己的服务器，而不是组的

如果账号自己有一个和组服务器同名的服务器，复制时会保留它，并说明这一点：`account work has its own MCP servers fs, so group default's servers with those names are not copied there`。要用组的服务器，请删掉账号自己的（`claude mcp remove -s user <name>`）；要让所有账号都用你的版本，请用 `ccam mcp import work <server> --force` 把它移进组。`.claude.json` 的备份放在 `~/.local/state/ccam/mcp/work/backups/` 中，那里会保留最新的五份。

### 我想删除复制过去的服务器

`ccam mcp remove <server>` 会把服务器从组和每一份副本中删除。若要回到复制之前的状态，请在这个账号没有任何会话运行时，从 `~/.local/state/ccam/mcp/work/backups/` 恢复最新的备份。

### Remote Control 询问是否信任这个文件夹，或者在没有终端时直接退出

文件夹信任是按账号保存在 `.claude.json` 中的，所以你以 `personal` 身份信任过的文件夹，对 `work` 来说是新的。先在那个文件夹中运行一次 `ccam work` 并选择信任，再在那里启动 Remote Control。

### “You must be logged in with a Claude account that has a subscription”

Remote Control 需要用 Claude 订阅登录。在 `ccam list` 中查看这个账号的邮箱，必要时用 `ccam login work` 重新登录。

### 手机上看不到会话

Claude 应用或 claude.ai/code 登录的是另一个 Claude 账号。把它和 `ccam list` 为 `work` 显示的邮箱对比一下。

### ccam 警告这个文件夹中有另一个 Claude Code 会话共享对话历史

与这个账号在同一个组里共享对话历史的另一个账号，正在同一个文件夹中运行。如果两个账号的会话继续的是同一段对话，对话历史可能会混在一起。只有在它们处理不同对话时才回答 `y`，否则请换个文件夹启动 Remote Control。

## 相关内容

- [切换账号](/features/launch)
- [共享的 MCP 服务器](/features/mcp)
- [在账号之间共享](/features/share)
- [添加账号](/features/accounts)
