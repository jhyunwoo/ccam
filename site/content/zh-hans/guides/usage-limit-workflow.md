---
title: "Claude Code 达到用量限制时怎么办"
description: "等待限额重置，或者马上在另一个 Claude Code 账号上继续同一段对话。本文一步步说明 5 小时限额和每周限额如何运作。"
updated: 2026-11-29
order: 2
translation: machine
sourceHash: "3c9d6f6f4f66"
---

账号达到用量限制（也常被叫作 rate limit）时，你有两个选择：等限额重置，或者现在就换到你自己的另一个账号，继续同一段对话。用 ccam 的话，后者只需要一条命令：`ccam next --auto --continue`。

## Claude Code 有哪些限额？

在 Pro 和 Max 套餐中，Claude Code 有 [5 小时会话限额和每周限额](https://support.claude.com/en/articles/11145838-using-claude-code-with-your-pro-or-max-plan)。这两项限额都和网页版及各个应用里的 Claude 共用，用量会同时计入两项。其中一项用完时，Claude Code 会[显示一条消息](https://code.claude.com/docs/en/errors#youve-hit-your-session-limit)，比如“You've hit your session limit · resets 3:45pm”。换模型也没用，因为限额覆盖所有模型。

## 方法 1：等待重置

如果你只有一个账号，那就等。较新版本的 Claude Code 会[在打开的会话里等待](https://code.claude.com/docs/en/interactive-mode#wait-for-a-usage-limit-to-reset)，限额一重置就自动接着完成任务。在 Claude Code 中运行 `/usage`，可以查看套餐的各项限额已经用了多少。

## 方法 2：现在就换个账号继续

如果你有第二个账号，就能立刻继续同一段对话。先做一次设置：

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work
ccam group set default --add history
ccam statusline install
```

现在，工作时状态栏会显示当前账号和它的 5 小时用量，限额到了也不会措手不及。

达到限额后，先退出 Claude Code（`/exit`），然后运行：

```sh
ccam usage
```

```console
 1 personal  just now
   5-hour   ████████████████████ 100%  resets in 22m
   Weekly   ██████████████░░░░░░  68%  resets in 1d 9h
 2 work      just now
   5-hour   ██░░░░░░░░░░░░░░░░░░   8%  resets in 4h 12m
   Weekly   ████░░░░░░░░░░░░░░░░  19%  resets in 5d 2h
→ Most headroom: work   (open it with ccam next --auto)
```

在余量最多的账号中打开这段对话：

```sh
ccam next --auto --continue
```

Claude Code 会以 `work` 启动，并打开当前文件夹最近的一段对话，之前说过的内容都在。共享对话历史（即上面的 `ccam group set default --add history`）意味着两个账号处理的是同一段对话；不共享的话，Claude Code 会把对话复制到 `work`，ccam 会告诉你第一次回复要重新读取多少 token。

在 Claude Code 中装上 [ccam 插件](/docs/install#claude-code-plugin)后，会话因达到限额停下时会弹出通知，并记下已满的时间窗口，这样在窗口重置之前，`ccam next --auto` 不会再选中这个账号。`/ccam:switch`（或 `/ccam:switch work`）会为 `ccam next --continue` 记下这段对话，这样它继续的正好就是这一段。

**Team 和 Enterprise 席位。** 自动选择账号（`ccam next`、`--fallback`、`ccam pick`、`ccam agent`、仪表盘中的 `n`，以及开启后的 [`auto_switch`](/features/auto-switch)）也会在同一个 Claude Team 或 Enterprise 组织的席位之间切换，这可能违反 Anthropic 的条款。依赖这项功能之前，请先阅读[常见问题](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)，并向你所在的组织和 Anthropic 确认。

## ccam 会自动切换账号吗？

只有你开启了才会。

- 默认情况下，你工作时 ccam 并不在运行：它启动 Claude Code 后就用 Claude Code 替换了自己，所以什么时候切换由你决定。`ccam next --auto` 会选出余量最多的账号，范围限定在同一个 Team 或 Enterprise 组织内，或者个人套餐之间（[ccam 如何选择](/docs/account-selection#choosing-by-usage)）。
- 在 `config.toml` 中设置 `relay = true` 后，ccam 会改为在会话旁边持续运行，这样 `/ccam:switch` 就能自己把对话接下去，并保留会话的选项、权限模式、推理强度和代理；要把对话移到另一个组织的账号之前，ccam 会先问你。
- 设置 `auto_switch = true`（Linux 和 macOS；实验性功能）后，ccam 还会自己完成切换：Claude Code 因达到限额停止会话，而另一个同类账号还有余量时，ccam 会结束这个会话，到那个账号上继续这段对话（[条件与代价](/features/auto-switch)）。

另一些工具则是直接替换正在运行的会话的登录信息；[ccam 与其他账号切换工具](/compare/account-switchers)解释了两者的区别。

## 注意事项

- 在你工作时所在的同一个文件夹中运行 `ccam next --continue`；对话是按项目文件夹保存的。
- 尽量不要让两个账号同时处理同一段对话。你这样做时，ccam 会发出警告。
- 不共享对话历史时，对话会复制到另一个账号，两份副本从此各走各的；`/rewind` 用来恢复代码的检查点留在第一个账号里。
- 新账号上的第一条消息可能会比平时多消耗一些限额，因为这个账号还没有缓存这段对话。`ccam next --continue --brief` 会改为从一份简短的摘要开始。
- 能不能像这样在账号之间切换，取决于适用于每个账号的条款。

每个选项的说明，参见[所有账号的用量](/features/usage)和[达到用量限制后继续工作](/features/next)。
