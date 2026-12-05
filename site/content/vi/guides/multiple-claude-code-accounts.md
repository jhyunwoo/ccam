---
title: "Dùng nhiều tài khoản Claude Code trên một máy tính"
description: "Chạy song song nhiều tài khoản Claude Code bằng CLAUDE_CONFIG_DIR, tự làm bằng alias của shell hoặc tự động bằng ccam, và đổi qua lại giữa các tài khoản."
updated: 2026-12-05
order: 1
translation: machine
sourceHash: "c43b5d54d15c"
---

Hãy cho mỗi tài khoản một thư mục cấu hình riêng. Claude Code đọc đường dẫn thư mục từ biến môi trường `CLAUDE_CONFIG_DIR`. Mỗi thư mục giữ thông tin đăng nhập, cài đặt và lịch sử riêng, nên tài khoản nào cũng luôn ở trạng thái đăng nhập và bạn có thể chạy nhiều tài khoản cùng lúc. Bạn có thể tự thiết lập bằng một alias của shell, hoặc để ccam làm việc đó.

## Làm sao để thiết lập bằng tay?

Đây là cách mà [tài liệu của Claude Code mô tả](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Thêm vào `~/.bashrc` hoặc `~/.zshrc` một dòng cho mỗi tài khoản bổ sung:

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

Mở một terminal mới và chạy `claude-work`. Claude Code yêu cầu bạn đăng nhập vì thư mục này còn mới. Từ đó trở đi, `claude` là tài khoản thứ nhất, còn `claude-work` là tài khoản thứ hai.

Trên Windows không dùng WSL, một hàm PowerShell trong profile của bạn (`notepad $PROFILE`) cũng làm được việc tương tự:

```powershell
function claude-work { $env:CLAUDE_CONFIG_DIR = "$HOME\.claude-work"; try { claude @args } finally { Remove-Item Env:CLAUDE_CONFIG_DIR } }
```

## Cách dùng alias còn thiếu gì?

Cách này chạy tốt với hai tài khoản. Có vài điều cần biết:

- Mỗi thư mục bắt đầu trống trơn: không cài đặt, không `CLAUDE.md`, không máy chủ MCP, không agent hay skill. Bạn tự sao chép hoặc liên kết những gì cần, rồi tự giữ các bản sao đồng bộ với nhau.
- Alias chỉ tồn tại trong shell tương tác. Script, Makefile và các chương trình khác không thấy được alias.
- Máy chủ MCP nằm trong `.claude.json`, cùng chỗ với thông tin đăng nhập, nên bạn không thể chỉ việc liên kết các máy chủ này sang thư mục khác.
- Cuộc hội thoại bắt đầu ở tài khoản nào thì nằm lại ở tài khoản đó, nên bạn không thể làm tiếp trên tài khoản khác.
- Không có công cụ nào cho bạn xem cùng lúc mức sử dụng của mọi tài khoản.

## Có thể đổi tài khoản bằng /login không?

Có, nếu bạn chỉ thỉnh thoảng mới đổi. Lệnh `/login` trong Claude Code [đổi tài khoản](https://code.claude.com/docs/en/quickstart) của thư mục bạn đang dùng. Mỗi lúc chỉ một tài khoản được đăng nhập, nên lần nào đổi bạn cũng phải đăng nhập lại, và bạn không chạy song song được hai tài khoản. Dùng thư mục riêng thì tránh được cả hai chuyện này.

## Làm sao để thiết lập bằng ccam?

ccam tự động hóa đúng ý tưởng đó và bổ sung những phần còn thiếu:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work --shortcut ccwork
```

Giờ bạn khởi động hai tài khoản bằng `ccam personal` và `ccam work`, hoặc bằng `ccwork`, lệnh tắt bạn đã đặt cho tài khoản work. Vì đây là chương trình thật chứ không phải alias, các lệnh này dùng được cả trong script. Chạy `ccam` không kèm gì để chọn tài khoản từ danh sách, và `ccam use work` để đặt một tài khoản làm mặc định.

Cài đặt, `CLAUDE.md`, máy chủ MCP và tiện ích mở rộng được dùng chung ngay từ đầu. `ccam next --continue` làm tiếp một cuộc hội thoại trên tài khoản kia. Nếu bạn bật dùng chung lịch sử hội thoại, cả hai tài khoản cùng làm việc trên đúng một cuộc hội thoại thay vì trên một bản sao. `ccam usage` hiển thị cùng lúc mức sử dụng 5 giờ và hàng tuần của mọi tài khoản.

Nếu bạn đang dùng `~/.claude`, hãy chạy `ccam import` thay vì thêm lại tài khoản đó, hoặc chạy `ccam migrate` để sao chép cài đặt, máy chủ MCP và tiện ích mở rộng của thư mục này vào nhóm dùng chung `default`.

## Làm sao biết tài khoản nào đang chạy?

Trong Claude Code, `/status` cho biết bạn đang đăng nhập bằng tài khoản nào. Với ccam, chỉ cần chạy `ccam statusline install` một lần là dòng trạng thái luôn hiện tên tài khoản và mức sử dụng của tài khoản đó, ví dụ `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`.

## Cách này có dùng được trên Windows và WSL không?

Claude Code chạy [trực tiếp trên Windows và bên trong WSL](https://code.claude.com/docs/en/setup). `CLAUDE_CONFIG_DIR` hoạt động ở cả hai môi trường, nên trên Windows gốc, alias hoặc hàm PowerShell ở trên là đủ. ccam cũng chạy trực tiếp trên Windows: cài bằng `irm https://ccam.dev/install.ps1 | iex` trong PowerShell, hoặc bằng lệnh dành cho Linux bên trong WSL. Lệnh tắt khi đó có dạng `ccwork.exe`, và muốn dùng chung các tệp như `settings.json` thì cần bật Developer Mode ([Cài đặt ccam](/docs/install)).

## Khắc phục sự cố

**Lần nào Claude Code cũng bắt tôi đăng nhập.** Lần khởi động đầu tiên trong một thư mục mới luôn hỏi đăng nhập. Nếu cứ hỏi mãi, thông tin đăng nhập đã hết hạn hoặc đã bị xóa: hãy chạy `ccam login work` (hoặc chạy alias một lần rồi đăng nhập).

**Một máy chủ MCP chỉ xuất hiện ở một tài khoản.** Máy chủ thêm trong một phiên bằng `claude mcp add` thuộc về tài khoản đó, và nếu không có `-s user` thì chỉ thuộc về thư mục đó. Để đưa máy chủ sang mọi tài khoản, chạy `ccam mcp import work <server>`.

**Cài đặt mỗi tài khoản một khác.** `ccam share work` in ra tài khoản này dùng chung những gì và qua nhóm nào. `ccam group join default work` cho tài khoản dùng chung những gì `default` dùng chung, sau khi cho bạn xem trước những gì sẽ thay đổi. `ccam doctor --fix` sửa các liên kết hỏng và giữ bản sao lưu của mọi tệp mà lệnh này thay đổi.

**Hai tài khoản mở cùng một cuộc hội thoại.** Đừng làm việc trên một cuộc hội thoại bằng hai tài khoản cùng lúc. ccam cảnh báo khi bạn thử làm vậy.

## Nên chọn cách nào?

Với hai tài khoản và không cần dùng chung gì, một alias là đủ. Khi bạn muốn dùng chung cài đặt và máy chủ MCP, có nhiều tài khoản hơn, xem nhanh mức sử dụng hoặc làm tiếp cuộc hội thoại, ccam giúp bạn khỏi phải tự lo những việc lặt vặt đó. Bài [so sánh với alias](/compare/aliases) đặt các điểm khác biệt cạnh nhau, còn bài [ccam và các công cụ đổi tài khoản khác](/compare/account-switchers) nói về những công cụ chỉ hoán đổi một thông tin đăng nhập duy nhất.

Bạn có được dùng nhiều hơn một tài khoản hay không phụ thuộc vào điều khoản áp dụng cho từng tài khoản. Hãy đọc các điều khoản đó trước khi bắt đầu.

**Seat của gói Team và Enterprise.** Tính năng tự động chọn tài khoản (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, phím `n` trên bảng điều khiển, và cả [`auto_switch`](/features/auto-switch) khi bạn bật) cũng chuyển qua lại giữa các seat của cùng một tổ chức Claude Team hoặc Enterprise. Việc này có thể vi phạm điều khoản của Anthropic. Hãy đọc [Câu hỏi thường gặp](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) và xác nhận lại với tổ chức của bạn cũng như với Anthropic trước khi dựa vào tính năng này.
