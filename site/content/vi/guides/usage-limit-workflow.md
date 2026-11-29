---
title: "Làm gì khi Claude Code chạm giới hạn sử dụng"
description: "Chờ giới hạn đặt lại, hoặc làm tiếp ngay cuộc hội thoại trên một tài khoản Claude Code khác. Giới hạn 5 giờ và hàng tuần hoạt động ra sao, từng bước một."
updated: 2026-11-29
order: 2
translation: machine
sourceHash: "3c9d6f6f4f66"
---

Khi một tài khoản chạm giới hạn sử dụng (thường gọi là rate limit), bạn có hai lựa chọn: chờ đến khi giới hạn đặt lại, hoặc làm tiếp ngay cuộc hội thoại đó trên một tài khoản khác của bạn. Với ccam, cách thứ hai chỉ cần một lệnh: `ccam next --auto --continue`.

## Claude Code có những giới hạn nào?

Với gói Pro và Max, Claude Code có [giới hạn phiên 5 giờ và giới hạn hàng tuần](https://support.claude.com/en/articles/11145838-using-claude-code-with-your-pro-or-max-plan). Cả hai giới hạn này dùng chung với Claude trên web và trong các ứng dụng, và mức sử dụng được tính vào cả hai cùng lúc. Khi một trong hai cạn, Claude Code [hiện thông báo](https://code.claude.com/docs/en/errors#youve-hit-your-session-limit) kiểu "You've hit your session limit · resets 3:45pm". Đổi mô hình cũng không giúp được gì, vì giới hạn áp dụng cho mọi mô hình.

## Cách 1: chờ giới hạn đặt lại

Nếu chỉ có một tài khoản, bạn đành chờ. Các phiên bản Claude Code gần đây [chờ ngay trong phiên đang mở](https://code.claude.com/docs/en/interactive-mode#wait-for-a-usage-limit-to-reset) và tự làm tiếp công việc khi giới hạn đặt lại. Lệnh `/usage` trong Claude Code cho biết bạn đã dùng bao nhiêu phần giới hạn của gói.

## Cách 2: làm tiếp ngay trên tài khoản khác

Nếu có tài khoản thứ hai, bạn có thể làm tiếp cuộc hội thoại đó ngay lập tức. Chỉ cần thiết lập một lần:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work
ccam group set default --add history
ccam statusline install
```

Từ giờ, trong lúc bạn làm việc, dòng trạng thái hiện tài khoản đang dùng và mức sử dụng 5 giờ của tài khoản đó, nên chạm giới hạn sẽ không còn là chuyện bất ngờ.

Khi chạm giới hạn, hãy thoát Claude Code (`/exit`), rồi chạy:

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

Mở cuộc hội thoại trên tài khoản còn nhiều hạn mức nhất:

```sh
ccam next --auto --continue
```

Claude Code khởi động bằng tài khoản `work` với cuộc hội thoại gần nhất của thư mục hiện tại, gồm mọi nội dung đã trao đổi. Nhờ dùng chung lịch sử (lệnh `ccam group set default --add history` ở trên), cả hai tài khoản làm việc trên cùng một cuộc hội thoại. Nếu không dùng chung, Claude Code sao chép cuộc hội thoại sang `work`, và ccam cho bạn biết câu trả lời đầu tiên phải đọc lại bao nhiêu token.

Khi Claude Code có [plugin ccam](/docs/install#claude-code-plugin), một phiên dừng ở giới hạn sẽ hiện thông báo và ghi lại giới hạn nào đã đầy, nên `ccam next --auto` không chọn lại tài khoản đó trước khi giới hạn đặt lại. `/ccam:switch` (hoặc `/ccam:switch work`) ghi chú lại cuộc hội thoại cho `ccam next --continue`, để lệnh này làm tiếp đúng cuộc hội thoại đó.

**Seat của gói Team và Enterprise.** Tính năng tự động chọn tài khoản (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, phím `n` trên bảng điều khiển, và cả [`auto_switch`](/features/auto-switch) khi bạn bật) cũng chuyển qua lại giữa các seat của cùng một tổ chức Claude Team hoặc Enterprise. Việc này có thể vi phạm điều khoản của Anthropic. Hãy đọc [Câu hỏi thường gặp](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) và xác nhận lại với tổ chức của bạn cũng như với Anthropic trước khi dựa vào tính năng này.

## ccam có tự động đổi tài khoản không?

Chỉ khi bạn bật tính năng này.

- Theo mặc định, ccam không chạy trong lúc bạn làm việc: ccam khởi động Claude Code rồi tự thay mình bằng Claude Code, nên bạn là người quyết định khi nào đổi. `ccam next --auto` chọn tài khoản còn nhiều hạn mức nhất, trong phạm vi một tổ chức Team hoặc Enterprise, hoặc giữa các gói cá nhân ([cách ccam chọn](/docs/account-selection#choosing-by-usage)).
- Với `relay = true` trong `config.toml`, ccam chạy song song với phiên, nên `/ccam:switch` tự làm tiếp cuộc hội thoại mà vẫn giữ nguyên các tùy chọn, chế độ quyền, mức effort và agent của phiên. ccam hỏi ý bạn trước khi chuyển cuộc hội thoại sang một tài khoản thuộc tổ chức khác.
- Với `auto_switch = true` (Linux và macOS; đang thử nghiệm), ccam còn tự đổi tài khoản: khi Claude Code dừng phiên vì chạm giới hạn và một tài khoản khác cùng loại còn hạn mức, ccam kết thúc phiên rồi làm tiếp cuộc hội thoại trên tài khoản đó ([điều kiện và chi phí](/features/auto-switch)).

Một số công cụ khác thì hoán đổi thông tin đăng nhập của phiên đang chạy; bài [ccam và các công cụ đổi tài khoản khác](/compare/account-switchers) giải thích điểm khác biệt.

## Những điều cần lưu ý

- Chạy `ccam next --continue` trong đúng thư mục bạn đã làm việc, vì cuộc hội thoại được lưu theo từng thư mục dự án.
- Tránh để hai tài khoản cùng chạy một cuộc hội thoại cùng lúc. ccam cảnh báo khi bạn thử làm vậy.
- Khi không dùng chung lịch sử, cuộc hội thoại được sao chép sang tài khoản kia, và từ đó hai bản sao đi theo hai hướng riêng. Các checkpoint mà `/rewind` dùng để khôi phục mã vẫn nằm lại ở tài khoản đầu tiên.
- Tin nhắn đầu tiên trên tài khoản mới có thể tốn nhiều hạn mức hơn bình thường, vì tài khoản đó chưa có cuộc hội thoại trong bộ nhớ đệm. Nếu muốn, `ccam next --continue --brief` cho tài khoản mới bắt đầu từ một bản tóm tắt ngắn thay vì toàn bộ cuộc hội thoại.
- Bạn có được đổi tài khoản theo cách này hay không phụ thuộc vào điều khoản áp dụng cho từng tài khoản.

Xem [Mức sử dụng của mọi tài khoản](/features/usage) và [Tiếp tục khi chạm giới hạn](/features/next) để biết đầy đủ các tùy chọn.
