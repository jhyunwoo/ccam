---
title: "Tìm hiểu CLAUDE_CONFIG_DIR"
description: "CLAUDE_CONFIG_DIR làm gì trong Claude Code, thư mục chứa những gì, macOS giữ thông tin đăng nhập ở đâu và tệp nào dùng chung được giữa các tài khoản."
updated: 2026-11-29
order: 4
translation: machine
sourceHash: "e6982b4bbd14"
---

`CLAUDE_CONFIG_DIR` cho Claude Code biết phải dùng thư mục nào thay cho `~/.claude`. Mọi thứ riêng của một tài khoản đều nằm trong thư mục đó: thông tin đăng nhập, cài đặt, máy chủ MCP, plugin và lịch sử hội thoại. Trỏ biến này tới những thư mục khác nhau là bạn có những tài khoản tách biệt.

```sh
CLAUDE_CONFIG_DIR=~/.claude-work claude
```

## CLAUDE_CONFIG_DIR có được hỗ trợ chính thức không?

Có. Claude Code liệt kê biến này trong danh sách [biến môi trường](https://code.claude.com/docs/en/env-vars) như cách thay thư mục cấu hình, kèm lời mô tả "useful for running multiple accounts side by side" (hữu ích khi chạy song song nhiều tài khoản). [Hướng dẫn xác thực](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts) của Claude Code cũng dùng biến này để đăng nhập nhiều tài khoản. Bạn có thể đặt biến trong shell hoặc trong cài đặt người dùng, nhưng không đặt được trong cài đặt của dự án.

## Trong thư mục có những gì?

Đã kiểm tra với Claude Code 2.1.309:

| Đường dẫn | Nội dung | Dùng chung được |
| --- | --- | --- |
| `.credentials.json` | Token đăng nhập (Linux, Windows), token OAuth của MCP | Không |
| `.claude.json` | Thông tin tài khoản, máy chủ MCP cấp người dùng, trạng thái theo từng dự án | Không (máy chủ MCP dùng chung theo cách riêng) |
| `settings.json` | Quyền, hook, mô hình, dòng trạng thái, plugin | Có |
| `CLAUDE.md` | Chỉ dẫn chung cho mọi dự án | Có |
| `agents/`, `commands/`, `skills/`, `plugins/` | Tiện ích mở rộng | Có |
| `projects/` | Các cuộc hội thoại dưới dạng tệp `.jsonl`, bộ nhớ theo từng dự án | Có |
| `history.jsonl` | Lịch sử prompt | Có |
| `sessions/`, `shell-snapshots/`, `cache/` và các mục khác | Trạng thái lúc chạy | Không |

## Những điểm nào dễ gây nhầm lẫn?

**Khi không đặt `CLAUDE_CONFIG_DIR`, `.claude.json` không nằm trong `~/.claude`.** Lúc đó Claude Code giữ tệp này ở `~/.claude.json`, ngay cạnh thư mục. Nếu bạn bắt đầu dùng `CLAUDE_CONFIG_DIR=~/.claude`, Claude Code sẽ đi tìm `~/.claude/.claude.json` và không thấy tài khoản của bạn đâu. `ccam import` xử lý chuyện này bằng cách liên kết hai tệp với nhau. Nếu `~/.claude` đã có sẵn một `.claude.json` riêng, do một lần chạy trước đó với `CLAUDE_CONFIG_DIR=~/.claude`, ccam để nguyên cả hai tệp và báo cho bạn biết, vì chỉ bạn mới biết tệp nào đúng.

**Trên macOS, thông tin đăng nhập nằm trong Chuỗi khóa (Keychain), không nằm trong thư mục.** Claude Code lưu thông tin này dưới tên `Claude Code-credentials`. Khi có đặt `CLAUDE_CONFIG_DIR`, tên này có thêm đuôi `-` cùng 8 chữ số hex đầu tiên của mã SHA-256 tính trên đường dẫn thư mục. Tên tài khoản của mục Chuỗi khóa này là `$USER`. Vì thế mỗi thư mục có một mục Chuỗi khóa riêng, và thư mục nào bị di chuyển hay đổi tên sẽ mất thông tin đăng nhập; đó là lý do `ccam rename` giữ nguyên tên thư mục trên macOS. Nếu Chuỗi khóa từ chối ghi, Claude Code chuyển sang dùng `.credentials.json` trong thư mục, như [tài liệu của Claude Code](https://code.claude.com/docs/en/authentication#credential-management) mô tả.

**Không phải kiểu đăng nhập nào cũng nằm trong thư mục.** Đăng nhập Claude Console không kèm API key được lưu bên ngoài thư mục, nên dù dùng các thư mục riêng, bạn cũng không tách được hai thông tin đăng nhập kiểu này. Đăng nhập claude.ai và API key thì được giữ riêng theo từng thư mục.

## Trên Windows, thư mục nằm ở đâu?

Mặc định là `%USERPROFILE%\.claude`. Thông tin đăng nhập nằm trong tệp `.credentials.json` bên trong thư mục đó, hoặc trong Windows Credential Manager nếu Claude Code được thiết lập để dùng công cụ này, dưới một cái tên suy ra từ đường dẫn thư mục giống như trên macOS. Với mỗi tài khoản bổ sung, bạn đặt `CLAUDE_CONFIG_DIR` thành một thư mục khác, giống hệt trên Linux và macOS.

## Các thư mục có dùng chung tệp được không?

Được, bằng liên kết tượng trưng: Claude Code đọc và ghi qua một `settings.json` hoặc một thư mục `projects/` đã liên kết mà vẫn giữ nguyên liên kết đó. Máy chủ MCP là ngoại lệ vì nằm chung tệp `.claude.json` với thông tin đăng nhập; hãy truyền các máy chủ này bằng `--mcp-config`.

ccam dựa đúng trên những quy tắc này. Xem [dùng chung](/features/share) để biết ccam liên kết các thư mục ra sao, và [hướng dẫn dùng nhiều tài khoản](/guides/multiple-claude-code-accounts) để nắm bức tranh tổng thể.
