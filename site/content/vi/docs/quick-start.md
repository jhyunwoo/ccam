---
title: "Thiết lập ban đầu"
metaTitle: "Thiết lập ban đầu: thêm và đổi tài khoản Claude Code"
description: "Thiết lập ccam từ đầu: thêm các tài khoản Claude Code, mang cài đặt cũ sang, đặt cho mỗi tài khoản một lệnh tắt như ccwork, bật plugin và xem mức sử dụng."
updated: 2026-12-26
order: 2
translation: machine
sourceHash: "a786d54356d8"
---

Trang này hướng dẫn bạn từ lúc vừa cài đặt xong cho đến khi đổi tài khoản chỉ bằng một từ. Trước hết, hãy [cài đặt ccam](/docs/install) (ccam cần có Claude Code). Nếu bạn đã dùng Claude Code, hãy đọc phần [Bạn đã dùng ~/.claude?](#already-using-claude) ở cuối trang trước khi bắt đầu.

## 1. Thêm tài khoản đầu tiên

```sh
ccam add
```

Trình hướng dẫn hỏi tên tài khoản, chẳng hạn `personal` hoặc `work`, hỏi tài khoản này dùng chung những mục nào với các tài khoản khác của bạn, và có tạo lệnh tắt hay không (xem bước 3). Sau đó, trình hướng dẫn chạy `claude auth login` để mở trình duyệt cho bạn đăng nhập. Trên máy từ xa, trình duyệt có thể dừng ở một trang `http://localhost:…/callback` không tải được. Khi đó, bạn chỉ cần dán địa chỉ của trang này vào terminal để ccam hoàn tất đăng nhập. Đăng nhập xong, bạn thấy:

```console
✓ personal (me@example.com) added
  no shortcut (add one with `ccam shortcut personal ccpersonal`)
```

## 2. Mang cài đặt hiện có sang

Nếu bạn đã từng dùng Claude Code thì cài đặt, `CLAUDE.md` và tiện ích mở rộng của bạn đang nằm trong `~/.claude`, còn máy chủ MCP nằm trong `~/.claude.json`. Sau tài khoản đầu tiên, trình hướng dẫn đề nghị sao chép tất cả vào nhóm dùng chung `default` để tài khoản nào cũng có. Nếu bạn đã từ chối, hoặc thêm tài khoản mà không qua trình hướng dẫn, hãy tự chạy:

```sh
ccam migrate
```

Trong cả hai trường hợp, ccam liệt kê những gì sẽ sao chép và hỏi bạn trước khi làm. Lệnh này chỉ đọc `~/.claude`, không bao giờ sao chép thông tin đăng nhập, và không mang lịch sử hội thoại sang trừ khi bạn thêm `--history`. Chi tiết có trong phần [sao chép thiết lập hiện có](/features/share#copy-an-existing-setup).

## 3. Thêm tài khoản thứ hai

```sh
ccam add work
```

Vì bạn đã ghi tên trên dòng lệnh, trình hướng dẫn bỏ qua bước hỏi tên và hiện danh sách nhóm để tham gia, trong đó `default` đã được chọn sẵn. Lần này, hãy đặt cho tài khoản một lệnh tắt riêng, chẳng hạn `ccwork`, để khởi động tài khoản chỉ bằng một từ. Sau phần chọn nhóm, trình hướng dẫn hỏi:

```console
 Create a shortcut command for work? [y/N]
 A command such as ccwork that opens Claude Code as this account.
```

Nhấn `y` rồi gõ tên lệnh, hoặc nhấn Enter để dùng tên được gợi ý:

```console
 Shortcut name [ccwork]: █
 a-z, 0-9, '.', '-' and '_'; Enter alone uses ccwork
```

Sau đó, đăng nhập bằng tài khoản Claude thứ hai trong trình duyệt. ccam xác nhận tài khoản cùng lệnh tắt:

```console
✓ work (work@example.com) added
  shortcut: ccwork
```

## 4. Đổi tài khoản

`ccam work` khởi động Claude Code bằng tài khoản work. Nếu đã bỏ qua câu hỏi về lệnh tắt, bạn có thể thêm lệnh tắt bất cứ lúc nào:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Giờ đây, lệnh nào dưới đây cũng khởi động Claude Code bằng tài khoản work (`2` là số thứ tự của tài khoản này trong `ccam list`):

```sh
ccwork
ccam work
ccam 2
```

Chạy `ccam` không kèm đối số sẽ mở [bảng điều khiển](/features/dashboard): di chuyển tới một tài khoản bằng phím mũi tên hoặc gõ số của tài khoản, rồi nhấn Enter. Trang [Đổi tài khoản](/features/launch) trình bày mọi cách khởi động một tài khoản.

Mọi thứ đứng sau lệnh tắt hoặc tên tài khoản đều được chuyển nguyên vẹn cho Claude Code, nên bạn vẫn dùng các tùy chọn quen thuộc:

```sh
ccwork --resume
ccam work -p "fix the failing test" --output-format json
cat error.log | ccwork -p "what caused this?"
```

## 5. Bật plugin và dòng trạng thái

Hai bước nữa giúp bạn xử lý giới hạn sử dụng dễ dàng hơn. Trước hết, cài plugin ccam ngay trong Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Plugin báo cho bạn khi một phiên dừng lại vì chạm giới hạn sử dụng, ghi lại giới hạn đó để ccam không chọn lại tài khoản ấy quá sớm, thêm lệnh `/ccam:switch` và cho phép Claude giao bớt phần việc cho các tài khoản khác của bạn bằng `ccam agent`. Bạn chỉ cần cài một lần: nhóm `default` dùng chung tiện ích mở rộng và `settings.json`, nên mọi tài khoản trong nhóm đều có plugin. `ccam ext` cho biết tài khoản nào nạp plugin. [Skill và plugin](/docs/skills) giải thích từng skill và lệnh dùng để làm gì.

Sau đó, đưa tên tài khoản và mức sử dụng của tài khoản đó lên dòng trạng thái của Claude Code:

```sh
ccam statusline install
```

Từ giờ, dòng trạng thái hiện thông tin như `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h` (một thanh và thời gian đặt lại cho từng giới hạn), nên bạn không bị bất ngờ khi chạm giới hạn.

## 6. Chọn những gì dùng chung

Theo mặc định, các tài khoản dùng chung máy chủ MCP, `settings.json`, `CLAUDE.md` toàn cục và tiện ích mở rộng (agent, lệnh, skill và plugin) qua nhóm `default`. Lịch sử hội thoại thì không. Nếu muốn tiếp tục cuộc hội thoại trên tài khoản khác, hãy thêm lịch sử hội thoại vào nhóm:

```sh
ccam group set default --add history
```

Trước khi thay đổi bất cứ thứ gì, ccam cho bạn xem những gì sẽ được chuyển đi ở từng tài khoản. Chi tiết có trong trang [Dùng chung giữa các tài khoản](/features/share).

## 7. Xem mức sử dụng và làm tiếp khi chạm giới hạn

```sh
ccam usage
ccam next --continue
```

`ccam usage` hiển thị mức sử dụng 5 giờ và hàng tuần của mọi tài khoản ([Mức sử dụng của mọi tài khoản](/features/usage)). Khi một tài khoản chạm giới hạn, `ccam next --continue` mở lại chính cuộc hội thoại đó bằng tài khoản kế tiếp, còn `/ccam:switch` làm việc này ngay trong Claude Code ([Tiếp tục khi chạm giới hạn](/features/next)). Trên Linux và macOS, tính năng [tự động đổi tài khoản](/features/auto-switch) có thể chuyển giúp bạn. Với tác vụ dài, Claude còn có thể giao bớt phần việc cho các tài khoản khác của bạn bằng [`ccam agent`](/features/agent).

## Bạn đã dùng ~/.claude?

Hãy đăng ký thư mục đó thay vì đăng nhập lại:

```sh
ccam import
```

Thư mục vẫn nằm nguyên chỗ cũ, và lệnh `claude` thông thường vẫn chạy như trước.
