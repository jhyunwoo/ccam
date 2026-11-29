---
title: "Giới thiệu ccam"
description: "Vì sao có ccam, ccam giúp gì cho người dùng nhiều tài khoản Claude Code, và cách ccam làm việc mà không cản trở bạn."
updated: 2026-11-29
order: 1
translation: machine
sourceHash: "1c216080e7ca"
---

ccam là một công cụ dòng lệnh nhỏ dành cho những ai dùng nhiều hơn một tài khoản Claude Code trên cùng một máy tính: một tài khoản cá nhân và một tài khoản công việc, hoặc nhiều tài khoản cho một dự án dài hơi.

## Vấn đề

Claude Code hỗ trợ nhiều tài khoản qua [`CLAUDE_CONFIG_DIR`](/guides/claude-config-dir): mỗi tài khoản một thư mục. Trên thực tế, mỗi thư mục là một hòn đảo biệt lập. Cài đặt, `CLAUDE.md`, máy chủ MCP, agent và skill phải thiết lập lại ở từng thư mục và tự tay giữ cho đồng bộ. Cuộc hội thoại bắt đầu ở thư mục nào thì nằm lại ở đó. Và khi một tài khoản chạm giới hạn sử dụng, phải dùng thử bạn mới biết.

## ccam làm gì

- `ccam add` tạo thư mục, chạy bước đăng nhập, và gán cho tài khoản một lệnh tắt do chính bạn đặt tên nếu bạn muốn, chẳng hạn `ccwork`.
- `ccam work` và `ccwork` khởi động Claude Code bằng tài khoản đó và chuyển nguyên vẹn mọi đối số.
- Máy chủ MCP, cài đặt, `CLAUDE.md` và tiện ích mở rộng được dùng chung qua liên kết, chọn được theo từng mục và cho từng tài khoản. Thông tin đăng nhập không bao giờ được dùng chung.
- `ccam usage` hiển thị mức sử dụng 5 giờ và hàng tuần của mọi tài khoản. `ccam next --continue` làm tiếp cuộc hội thoại trên tài khoản kế tiếp.

## Không cản trở công việc

Một công cụ bạn chạy trước mỗi phiên làm việc thì không nên tốn thêm thứ gì mà bạn cảm nhận được. ccam đọc một tệp cấu hình, kiểm tra mỗi liên kết dùng chung bằng một hoặc hai lời gọi hệ thống, rồi tự thay mình bằng `claude`. Tất cả chỉ thêm khoảng 4 mili giây, và theo mặc định ccam không chạy trong lúc bạn làm việc.

ccam cũng cẩn thận với tệp của bạn. Mọi thay đổi về dùng chung đều in kế hoạch ra trước khi bắt đầu và giữ bản gốc trong một thư mục sao lưu. `ccam doctor` kiểm tra liên kết, quyền truy cập và thông tin đăng nhập, rồi sửa những gì có thể sửa an toàn.

## Dùng thử

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add
```

Trang [thiết lập ban đầu](/docs/quick-start) hướng dẫn từng bước thêm hai tài khoản, còn bài [cách dùng nhiều tài khoản Claude Code](/guides/multiple-claude-code-accounts) giải thích cách làm khi có và khi không có ccam.

ccam là phần mềm mã nguồn mở và không chính thức: dự án không liên kết với Anthropic và không được Anthropic xác nhận. Bạn có được dùng nhiều hơn một tài khoản hay không phụ thuộc vào điều khoản áp dụng cho từng tài khoản. Mọi góp ý và bản dịch đều được hoan nghênh trên [GitHub](https://github.com/jhyunwoo/ccam).
