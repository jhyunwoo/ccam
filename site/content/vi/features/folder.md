---
title: "Tài khoản theo thư mục"
description: "ccam folder cho một thư mục và mọi thư mục con dùng một tài khoản, như work cho mã nguồn công ty, khi bạn khởi động Claude Code mà không nêu tên tài khoản."
updated: 2026-11-29
order: 9
translation: machine
sourceHash: "c3c62f05b28d"
---

`ccam folder` chọn tài khoản cho một thư mục, chẳng hạn `work` cho mã nguồn của công ty: sau khi chạy `ccam folder work ~/code/company`, mọi lần khởi động không nêu tên tài khoản trong `~/code/company` hoặc các thư mục con đều khởi động Claude Code bằng `work`. Bên ngoài thư mục đó, tài khoản mặc định vẫn khởi động như trước. Khi bạn nêu tên tài khoản, bằng `ccam personal` hay lệnh tắt như `ccpersonal`, ccam luôn khởi động đúng tài khoản đó.

## Cách dùng

### Gán tài khoản cho thư mục

```sh
ccam folder work ~/code/company
ccam folder personal
```

`ccam folder work ~/code/company` đặt `work` làm tài khoản cho `~/code/company` và mọi thư mục bên dưới. Bạn chỉ định tài khoản bằng tên hoặc số thứ tự, và thư mục bằng đường dẫn tương đối hoặc tuyệt đối; nếu không nêu thư mục, như ở dòng thứ hai, ccam dùng thư mục hiện tại. ccam lưu thư mục sau khi đã phân giải các liên kết tượng trưng, và gán lại một thư mục sẽ thay tài khoản cũ của thư mục đó. Với `--dry-run`, ccam in thay đổi mà không lưu.

```console
$ ccam folder work ~/code/company
✓ /home/me/code/company → work
  ccam without an account name starts work here and in every folder below.
```

### Xem các thư mục

```sh
ccam folder
```

`ccam folder` không kèm đối số liệt kê các thư mục đã có tài khoản, rồi cho biết tài khoản mà một lần khởi động ở thư mục hiện tại sẽ dùng, kèm lý do:

```console
$ cd ~/code/company/api && ccam folder
/home/me/code/company → work

Here (/home/me/code/company/api): work, set for /home/me/code/company
```

### Gỡ tài khoản khỏi thư mục

```sh
ccam folder --remove ~/code/company
```

`--remove` xóa mục của đúng thư mục đó, hoặc của thư mục hiện tại nếu bạn không nêu thư mục nào. Ở một thư mục con chỉ kế thừa tài khoản từ thư mục cha, ccam nêu tên thư mục cha và không xóa gì.

### Khởi động Claude Code trong thư mục

```sh
cd ~/code/company/api && ccam -p "summarise the open issues"
```

Bên trong `~/code/company`, lệnh này chạy bằng `work`. Những lần khởi động sau đây dùng tài khoản của thư mục:

- `ccam -p "…"` và mọi lần khởi động khác có đối số đầu tiên là một tùy chọn của Claude Code
- `ccam run` không kèm tên, và `ccam --dry-run`
- `ccam --fallback -p "…"` ở lần thử đầu tiên
- bảng điều khiển (chỉ gõ `ccam`), mở ra với con trỏ đặt ở tài khoản của thư mục, kể cả khi bạn vào thư mục qua một liên kết tượng trưng

## Cách hoạt động

Mỗi thư mục là một mục `[[folder]]` trong `~/.config/ccam/config.toml`, tệp mà lần khởi động nào cũng đọc:

```toml
[[folder]]
path = '/home/me/code/company'
account = 'work'
```

1. `ccam folder` chuyển thư mục thành đường dẫn tuyệt đối, đã phân giải các liên kết tượng trưng, rồi lưu lại. Gán lại một thư mục sẽ thay tài khoản của thư mục đó.
2. Khi khởi động không nêu tên, ccam xét các mục thư mục. Nếu không có mục nào, ccam lấy ngay tài khoản mặc định.
3. Nếu có, ccam so thư mục làm việc với từng `path` dưới dạng chuỗi: khớp khi đó là chính thư mục ấy hoặc một thư mục bên dưới, không bao giờ khớp với thư mục chỉ có tên bắt đầu bằng cùng các chữ cái (`/code/company` không bao gồm `/code/companyx`). Mục sâu nhất được ưu tiên, nên `~/code` có thể là `personal` trong khi `~/code/company` là `work`.
4. Chỉ khi thư mục làm việc ở dạng nguyên gốc không khớp mục nào, ccam mới phân giải các liên kết tượng trưng của thư mục đó và so lại.
5. Trên Windows và macOS, phép so sánh không phân biệt chữ hoa chữ thường, giống cách hệ thống tệp của hai hệ điều hành này thường làm.

Ngoài `config.toml`, ccam không đọc tệp nào khác, nên khởi động bên trong một thư mục không tốn thêm thời gian đo được (4,0 ms dù có hay không có mục thư mục, đo bằng `hyperfine`, 300 lần chạy).

## An toàn và các trường hợp đặc biệt

- `ccam rename` chuyển các mục thư mục sang tên mới, còn `ccam remove` xóa các mục của tài khoản bị xóa.
- Mục nào trỏ tới tài khoản không còn tồn tại sẽ chặn lần khởi động không nêu tên trong thư mục đó: `<folder> is set to account "<name>", which does not exist. Change it with ccam folder`. `ccam doctor` báo những mục như vậy, cùng các mục có thư mục đã không còn.
- `ccam next` chọn luân phiên hoặc theo mức sử dụng và không xét đến thư mục.

## Liên quan

- [Đổi tài khoản](/features/launch)
- [Lệnh tắt](/features/shortcuts)
- [Thêm tài khoản](/features/accounts)
- [Tham chiếu lệnh](/docs/commands)
