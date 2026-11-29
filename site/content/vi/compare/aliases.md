---
title: "So sánh ccam với alias của shell"
description: "So sánh từng tính năng giữa alias của shell dùng CLAUDE_CONFIG_DIR và ccam khi chạy nhiều tài khoản Claude Code."
updated: 2026-10-26
order: 1
translation: machine
sourceHash: "c30d84bceba0"
---

Đặt cho mỗi tài khoản một alias của shell là cách đơn giản nhất để chạy nhiều tài khoản Claude Code. Về bản chất, ccam cũng làm đúng như vậy, rồi thêm phần dùng chung, đổi tài khoản và theo dõi mức sử dụng.

## Thiết lập bằng alias

Thêm vào `~/.bashrc` hoặc `~/.zshrc` một dòng cho mỗi tài khoản bổ sung, mở terminal mới rồi chạy alias một lần để đăng nhập:

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

`claude` vẫn là tài khoản đầu tiên của bạn, còn `claude-work` khởi động tài khoản thứ hai. Đây là cách mà [tài liệu của Claude Code mô tả](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts).

## Thiết lập bằng ccam

Cài ccam rồi thêm tài khoản, ở đây kèm luôn một lệnh tắt riêng cho tài khoản đó:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add work --shortcut ccwork
```

`ccam work` và `ccwork` đều khởi động tài khoản này, và cả hai cũng dùng được trong script.

## So sánh song song

| | Alias của shell | ccam |
| --- | --- | --- |
| Đăng nhập riêng cho từng tài khoản | Có | Có |
| Thiết lập mỗi tài khoản | Sửa `~/.bashrc`, đăng nhập | `ccam add` |
| Dùng được trong script và chương trình khác | Không, alias chỉ có trong shell | Có, `ccam work` và các lệnh tắt như `ccwork` là lệnh thật |
| Dùng chung cài đặt, `CLAUDE.md`, tiện ích mở rộng | Tự sao chép hoặc tạo liên kết | Có, chọn theo từng mục, có sao lưu |
| Dùng chung máy chủ MCP | Làm tay, cho từng tài khoản | `ccam mcp add` một lần |
| Làm tiếp cuộc hội thoại trên tài khoản khác | Không | `ccam next --continue` |
| Mức sử dụng của mọi tài khoản | Không | `ccam usage` |
| Chọn tài khoản còn nhiều hạn mức nhất | Không | `ccam next --auto` |
| Chạy lại tác vụ `-p` bằng tài khoản khác khi chạm giới hạn | Không | `ccam --fallback` |
| Mỗi thư mục dự án một tài khoản | Không | `ccam folder` |
| Tên tài khoản trên dòng trạng thái | Không | `ccam statusline install` |
| Sửa liên kết hỏng | Làm tay | `ccam doctor --fix` |
| Phần mềm phải cài thêm | Không có | Một tệp thực thi tĩnh |

Chọn alias nếu bạn có hai tài khoản và không muốn chúng dùng chung thứ gì. Chọn ccam nếu bạn muốn mọi tài khoản vận hành như một bộ thiết lập duy nhất. Bạn cũng có thể bắt đầu với alias rồi chuyển sang ccam sau: `ccam import` đăng ký các thư mục `~/.claude-*` có sẵn ngay tại chỗ.

Bài [cách dùng nhiều tài khoản trên một máy tính](/guides/multiple-claude-code-accounts) giải thích từng bước cả hai cách, còn bài [ccam và các công cụ đổi tài khoản khác](/compare/account-switchers) so sánh ccam với những công cụ chỉ hoán đổi một thông tin đăng nhập duy nhất.
