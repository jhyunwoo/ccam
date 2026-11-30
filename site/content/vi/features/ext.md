---
title: "Kiểm tra tiện ích mở rộng"
description: "ccam ext hiện các skill, lệnh, plugin, máy chủ MCP và hook mà mỗi tài khoản nạp, nguồn gốc của từng thứ, và những gì đang hỏng."
updated: 2026-11-29
order: 16
translation: machine
sourceHash: "9f5705204b5f"
---

`ccam ext` trả lời câu hỏi: "Vì sao skill (hay máy chủ MCP) này chạy ở tài khoản này mà không chạy ở tài khoản kia?" Với từng tài khoản, lệnh này liệt kê các tiện ích mở rộng mà Claude Code nạp và nguồn gốc của từng tiện ích: một nhóm dùng chung, thư mục riêng của tài khoản, hay dự án bạn đang mở. Bên dưới bảng, lệnh liệt kê những gì đang khiến một tiện ích mở rộng không được nạp như bạn mong đợi. Lệnh này không thay đổi gì.

## Cách dùng

```sh
ccam ext
ccam ext work
```

`ccam ext` hiện mọi tài khoản cạnh nhau, còn `ccam ext work` chỉ hiện `work` (chỉ định bằng tên hoặc số thứ tự):

```console
$ ccam ext
Skills
          personal   work
  half    account !  -
  review  -          default

Commands
          personal  work
  deploy  default   default

MCP servers
       personal   work
  ctx  default !  default

Hooks (commands per event)
              personal     work
  PreToolUse  1 (default)  1 (default)

This project (/home/me/code/app):
  commands: ship
  MCP servers: fs

Sources: a group name (shared), account (its own folder), local (its own, for this folder only), - (not loaded); (off): installed, not turned on.
! personal: MCP server ctx is defined differently in group default's mcp.json and .claude.json
! personal: half: no SKILL.md, so Claude Code does not load it
```

Mỗi ô cho biết nguồn của mục đó trong tài khoản đó: nhóm dùng chung (`default`), `account` khi mục nằm trong thư mục riêng của tài khoản, `local` với máy chủ MCP mà tài khoản chỉ có ở thư mục này, hoặc `-` khi tài khoản không có mục đó. Plugin đã cài nhưng chưa bật hiện `(off)` sau nguồn. `!` đánh dấu mục có vấn đề, được giải thích bên dưới bảng; những vấn đề không thuộc tài khoản nào, chẳng hạn máy chủ mà chỉ lệnh `claude` thông thường có, được liệt kê sau cùng và không kèm tên tài khoản.

```sh
ccam ext --json
```

`--json` in cùng báo cáo đó cho script (`accounts`, dự án, `problems`), kèm `remote` ở các máy chủ MCP mà Claude Code kết nối qua mạng. Khi chưa có tài khoản nào, lệnh in báo cáo với `accounts: []`.

## Những gì lệnh này đọc

| Loại | Vị trí | Nguồn hiển thị |
| --- | --- | --- |
| Skill | mỗi thư mục trong `skills/` có `SKILL.md` | nhóm mà `skills/` liên kết tới, hoặc `account` |
| Lệnh, agent | các tệp `.md` trong `commands/` và `agents/`, thư mục con hiện dưới dạng `folder/name` | nhóm, hoặc `account` |
| Plugin | `plugins/installed_plugins.json`, được bật hoặc tắt bằng `enabledPlugins` trong cài đặt của tài khoản và của dự án; plugin chỉ cài cho một dự án thì chỉ hiện trong dự án đó | nhóm, hoặc `account`; `(off)` khi chưa bật |
| Máy chủ MCP | `mcp.json` của nhóm (khi MCP được dùng chung), `.claude.json` của tài khoản (máy chủ riêng, và máy chủ chỉ dành cho thư mục này), và máy chủ của các plugin, dưới dạng `plugin:<plugin>:<server>` | nhóm, `account` hoặc `local` |
| Hook | `hooks` trong `settings.json`, đếm theo từng sự kiện | nhóm, hoặc `account` |
| Dự án này | `.claude/skills`, `.claude/commands`, `.claude/agents`, `.claude/settings.json`, `.claude/settings.local.json` và `.mcp.json` trong thư mục hiện tại | liệt kê một lần; tài khoản chưa tin cậy thư mục sẽ bị báo vấn đề với các máy chủ trong `.mcp.json` |

## Các vấn đề được báo

- **Liên kết hỏng**: liên kết trong `skills/`, `commands/` hoặc `agents/` có đích không còn nữa, hoặc thư mục dùng chung (`skills`, `commands`, `agents`, `plugins`) liên kết tới một chỗ không tồn tại (sửa bằng `ccam doctor --fix`, lệnh này tạo lại thư mục nhóm bị thiếu).
- **Thư mục skill không có `SKILL.md`**: Claude Code bỏ qua thư mục đó.
- **Máy chủ MCP được định nghĩa khác nhau ở hai nơi**: `mcp.json` của nhóm và `.claude.json` của tài khoản, hoặc một trong hai tệp đó và `.mcp.json` của dự án. Định nghĩa giống hệt nhau ở cả hai nơi (như những gì `mcp_strategy = "sync"` ghi) thì không phải vấn đề. Hãy chuyển máy chủ riêng của tài khoản vào nhóm bằng `ccam mcp import <account> <server>`.
- **`installed_plugins.json` không phải JSON hợp lệ**, plugin không có tên trong `enabledPlugins`, và plugin bị thiếu thư mục.
- **Máy chủ chỉ một tài khoản nạp**: máy chủ chỉ có trong `.claude.json` của tài khoản này, mà các tài khoản khác trong nhóm không nạp, và máy chủ nằm ở phạm vi local của tài khoản cho thư mục này (phạm vi mà `claude mcp add` dùng khi không có `-s user`). Mỗi máy chủ đi kèm lệnh `ccam mcp import` để dùng chung máy chủ đó. Máy chủ trong `~/.claude.json` của lệnh `claude` thông thường mà không tài khoản nào nạp thì đi kèm lệnh `ccam migrate --mcp`.
- **Máy chủ của dự án đang chờ phê duyệt**: tài khoản chưa tin cậy thư mục, nên Claude Code sẽ hỏi một lần, và cho đến lúc đó các máy chủ trong `.mcp.json` của dự án phải chờ. Thông báo vấn đề cho biết phê duyệt ở đâu: `"enabledMcpjsonServers"` trong `settings.json` của các tài khoản thuộc nhóm dùng chung cài đặt, hoặc của riêng tài khoản này. Tin cậy đã cấp cho worktree chính của một kho git cũng áp dụng cho các worktree khác của kho đó.
- **Đăng nhập và connector**: máy chủ MCP cần đăng nhập ở tài khoản này trong khi tài khoản khác đã đăng nhập vào máy chủ đó (thông tin đăng nhập máy chủ chỉ có hiệu lực cho một tài khoản; hãy đăng nhập bằng `/mcp`), và các connector của claude.ai mà tài khoản khác đã dùng còn tài khoản này thì chưa.

## An toàn và các trường hợp đặc biệt

- `ccam ext` không thay đổi gì và không gửi yêu cầu mạng nào. Lệnh này đọc tên máy chủ và số hook, không bao giờ đọc giá trị của `env` hay header trong định nghĩa MCP. Để kiểm tra đăng nhập, lệnh đọc tên các máy chủ MCP đã đăng nhập, lưu trong thông tin đăng nhập của từng tài khoản, trên macOS là từ Chuỗi khóa (Keychain), nhưng không bao giờ đọc token, và chỉ đọc với những tài khoản nạp một máy chủ mà tài khoản khác cũng nạp.
- Lệnh hiện những gì có trên đĩa. Máy chủ mà cài đặt được quản lý (managed settings) chặn vẫn xuất hiện; plugin bị tắt trong cài đặt hiện `(off)`.
- Hãy chạy lệnh trong thư mục dự án để báo cáo có cả thư mục `.claude` và `.mcp.json` của dự án đó.

## Liên quan

- [Dùng chung giữa các tài khoản](/features/share)
- [Máy chủ MCP dùng chung](/features/mcp)
- [Kiểm tra và sửa chữa](/features/doctor)
