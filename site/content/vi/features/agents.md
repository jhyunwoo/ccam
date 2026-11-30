---
title: "Phiên chạy nền của mọi tài khoản"
description: "ccam agents liệt kê các agent chạy nền và các phiên đang mở của Claude Code trên mọi tài khoản trong một bảng, còn ccam attach mở một phiên theo ID."
updated: 2026-11-29
order: 14
translation: machine
sourceHash: "39ba698776aa"
---

Claude Code giữ phiên chạy nền (`claude --bg`, chế độ xem agent) riêng cho từng tài khoản: `claude agents` chỉ hiện các phiên của tài khoản đang chạy lệnh đó. `ccam agents` hỏi mọi tài khoản cùng lúc và liệt kê chung các phiên, còn `ccam attach <id|name>` mở một phiên chạy nền bằng đúng tài khoản đã khởi động phiên đó.

## Cách dùng

### Khởi động phiên chạy nền

```sh
ccam work --bg "fix the flaky test"
```

`--bg` là tùy chọn của chính Claude Code. ccam chuyển tiếp tùy chọn này như mọi đối số đứng sau tên tài khoản, nên phiên này chạy ở chế độ nền bằng tài khoản `work`.

### Liệt kê phiên của mọi tài khoản

```sh
ccam agents
ccam agents --all
ccam agents --json
```

`ccam agents` hỏi mọi tài khoản cùng lúc và liệt kê các phiên trong một bảng, phiên mới nhất ở trên cùng:

```console
$ ccam agents
Account   ID        Name   State           Folder      Started
work      -         -      open (busy)     ~/code/web  just now
personal  49ec0028  probe  blocked, idle   ~/code/app  12m ago
Open a background session with `ccam attach <id>`.
```

`State` là trạng thái của phiên chạy nền (`working`, `blocked`, `done`, `failed`, `stopped`) và việc tiến trình của phiên đang làm (`busy`, `waiting`, `idle`); phiên tương tác đang mở thì hiện `open`.

`--all` liệt kê thêm các phiên chạy nền đã xong, thất bại hoặc đã dừng. `--json` in các phiên dưới dạng JSON cho script, mỗi phiên kèm trường `account` cho biết phiên thuộc tài khoản nào.

### Mở một phiên

```sh
ccam attach 49ec0028
ccam attach 49ec
ccam attach probe
```

`ccam attach <id|name>` mở một phiên chạy nền bằng tài khoản đã khởi động phiên đó. Chỉ cần một tiền tố của ID, miễn là không trùng với ID nào khác, như ở dòng thứ hai; còn một từ không phải tiền tố ID thì được so với tên các phiên, không phân biệt hoa thường, như ở dòng thứ ba.

Mọi thứ sau ID được chuyển nguyên vẹn cho `claude attach`, kể cả các cờ: `ccam attach 49ec --dry-run` chuyển `--dry-run` cho Claude Code. Muốn ccam chỉ in lệnh ra, hãy đặt `--dry-run` trước ID (`ccam --dry-run attach 49ec` hoặc `ccam attach --dry-run 49ec`).

## Cách hoạt động

1. Với mỗi tài khoản, ccam chạy `claude agents --json` (kèm `--all` nếu bạn đưa vào) với `CLAUDE_CONFIG_DIR` của tài khoản đó, song song, mỗi lần chạy chờ tối đa 15 giây. Lệnh này đọc danh sách phiên của chính tài khoản và không khởi động dịch vụ chạy nền của Claude Code.
2. Mỗi mục được gắn tên tài khoản, và danh sách được sắp theo thời điểm bắt đầu, mới nhất ở trên cùng. Tài khoản nào không phản hồi thì được nêu tên trên đầu ra lỗi chuẩn và bị bỏ ra, rồi ccam thoát với mã 1, để script không nhầm một lần thất bại với danh sách rỗng.
3. `ccam attach` tìm `jobs/<id>` trong thư mục của từng tài khoản, nơi Claude Code lưu phiên chạy nền, rồi chạy `claude attach <id>` bằng tài khoản đó, giống cách `ccam <name>` khởi động Claude Code. Một từ không phải tiền tố ID thì được so với tên các phiên, không phân biệt hoa thường; một từ trông giống ID thì không bao giờ bị coi là tên.

## An toàn và các trường hợp đặc biệt

- ID phiên chạy nền thuộc về một tài khoản: `claude attach` chạy bằng tài khoản khác không tìm thấy các ID này, và `ccam attach` giải quyết đúng vấn đề này.
- Nếu phiên ở hai tài khoản có chung tiền tố ID hoặc chung một từ trong tên, `ccam attach` liệt kê các phiên đó và yêu cầu ID hoặc tên dài hơn.
- ccam truyền các máy chủ MCP dùng chung cho Claude Code bằng `--mcp-config=<file>` trong một đối số duy nhất, dạng mà `claude agents` và `claude attach` chấp nhận; phiên chạy nền vẫn tiếp tục dùng tệp đó khi khởi động lại.
- Dịch vụ chạy nền của tài khoản API key lấy key từ shell đã khởi động dịch vụ. Hãy khởi động phiên chạy nền đầu tiên của tài khoản như vậy qua ccam (`ccam gw --bg …`), để dịch vụ có key.

## Liên quan

- [Đổi tài khoản](/features/launch)
- [Chọn tài khoản cho script](/features/pick)
- [Bảng điều khiển](/features/dashboard)
