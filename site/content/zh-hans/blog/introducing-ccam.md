---
title: "认识 ccam"
description: "ccam 为什么而做，能为手里有多个 Claude Code 账号的人做些什么，以及它怎样做到不打扰你的工作。"
updated: 2026-11-29
order: 1
translation: machine
sourceHash: "1c216080e7ca"
---

ccam 是一个小巧的命令行工具，写给在同一台电脑上使用多个 Claude Code 账号的人：比如一个个人账号加一个工作账号，或者为一个长期项目准备的好几个账号。

## 问题在哪里

Claude Code 通过 [`CLAUDE_CONFIG_DIR`](/guides/claude-config-dir) 支持多个账号：每个账号一个文件夹。可真用起来，每个文件夹都是一座孤岛。设置、`CLAUDE.md`、MCP 服务器、代理和技能都得在每个文件夹里重新配置一遍，再靠手动保持同步。对话在哪个账号里开始，就只能留在哪个账号里。而某个账号什么时候达到用量限制，你只有用着用着撞上了才知道。

## ccam 能做什么

- `ccam add` 创建文件夹、完成登录；如果你需要，还会给账号配一个你自己起名的快捷命令，比如 `ccwork`。
- `ccam work` 和 `ccwork` 以这个账号启动 Claude Code，所有参数原样传过去。
- MCP 服务器、设置、`CLAUDE.md` 和扩展通过链接共享，共享哪一项、哪些账号共享，都可以逐一选择。登录信息永远不共享。
- `ccam usage` 显示每个账号的 5 小时用量和每周用量；`ccam next --continue` 在下一个账号中接着刚才的对话继续。

## 不碍事

每次开会话前都要运行的工具，不应该带来任何你能察觉到的开销。ccam 只读取一个配置文件，每个共享链接只用一两次系统调用检查，然后用 `claude` 替换自身。整个过程只多花约 4 毫秒，而且默认情况下，你工作时它根本不在运行。

它对你的文件也很谨慎。每次更改共享设置，动手之前都会先打印计划，并把原始文件留在备份文件夹里。`ccam doctor` 检查链接、权限和登录，并修复能安全修复的问题。

## 试一试

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add
```

[首次设置](/docs/quick-start)会带你添加两个账号，[如何使用多个 Claude Code 账号](/guides/multiple-claude-code-accounts)则介绍了用和不用 ccam 的两种做法。

ccam 是开源的非官方项目，与 Anthropic 没有关联，也未获得 Anthropic 的认可。你能否使用多个账号，取决于适用于每个账号的条款。欢迎在 [GitHub](https://github.com/jhyunwoo/ccam) 上反馈意见、贡献翻译。
