---
title: "Cập nhật ccam"
description: "ccam update kiểm tra SHA-256 rồi thay ccam bằng bản phát hành mới nhất trên GitHub; --check chỉ báo có bản mới hay không, --version cài thẻ phát hành bạn chọn."
updated: 2026-11-29
order: 18
translation: machine
sourceHash: "528c176166d9"
---

`ccam update` tải một bản phát hành ccam từ GitHub, đối chiếu bản tải về với tệp `checksums.txt` của bản phát hành đó, rồi thay tệp thực thi đang chạy chỉ bằng một lần đổi tên. Lệnh này dành cho bản ccam cài bằng script cài đặt hoặc từ tệp nén. Mỗi lần mở, [bảng điều khiển](/features/dashboard) cũng hỏi GitHub về bản phát hành mới nhất và mời bạn cập nhật bằng phím `U`; khi bạn nhấn phím này, bảng điều khiển hỏi xác nhận rồi chạy đúng các bước như lệnh trên. Các lệnh khác không bao giờ kết nối tới GitHub, nên khi không có mạng vẫn chạy như thường.

## Cách dùng

### Cài bản phát hành mới nhất

```sh
ccam update
```

`ccam update` hỏi GitHub bản phát hành mới nhất là bản nào, tải bản đó về, kiểm tra rồi thay ccam:

```console
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.4.0 → 0.5.0 (/home/you/.local/bin/ccam)
```

Nếu chưa có bản phát hành nào mới hơn, ccam in `ccam 0.4.0 is up to date.` và không thay đổi gì.

### Kiểm tra bản phát hành mới hơn

```sh
ccam update --check
```

`--check` chỉ cho biết đã có bản phát hành mới hơn hay chưa, và không tải gì về:

```console
$ ccam update --check
ccam 0.5.0 is available (you have 0.4.0). Run `ccam update`.
```

### Cài một bản phát hành cụ thể

```sh
ccam update --version v0.3.0
```

`--version` cài đúng bản phát hành bạn nêu, dù mới hơn hay cũ hơn bản đang có, nên đây cũng là cách quay về phiên bản trước. Thẻ phải có dạng `vMAJOR.MINOR.PATCH`, có thể kèm hậu tố pre-release hoặc build, và chữ `v` ở đầu có thể bỏ. Mọi giá trị khác đều báo lỗi, chẳng hạn `--version takes a release tag such as v0.3.0, not "1.2"`. Nếu bạn nêu đúng phiên bản đang cài, ccam in `ccam 0.4.0 is already installed.` Không dùng được `--check` và `--version` cùng lúc.

### Xem trước bản cập nhật

```sh
ccam --dry-run update
```

Với `--dry-run`, ccam vẫn tra thẻ mới nhất (trừ khi `--version` đã nêu thẻ) và chạy đúng các bước kiểm tra tệp thực thi như khi cập nhật thật, rồi in ra những gì sẽ tải về, kiểm tra và thay thế, nhưng không tải gì:

```console
$ ccam --dry-run update
Would update ccam 0.4.0 → 0.5.0:
  download  https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
  verify    with https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/checksums.txt
  replace   /home/you/.local/bin/ccam
```

## Cách hoạt động

ccam kiểm tra tệp tải về trước khi động đến tệp thực thi đã cài, và thay tệp thực thi chỉ bằng một lần đổi tên. Phần mã này hoàn toàn không chạy khi bạn khởi động Claude Code.

1. ccam tìm tệp thực thi đang chạy và đi theo các liên kết tượng trưng để lấy đường dẫn thật. Tệp ở đường dẫn thật đó là tệp được thay.
2. Khi không có `--version`, ccam gửi yêu cầu tới `<releases>/latest` nhưng không đi theo chuyển hướng, mà đọc thẻ từ header `Location` (`…/tag/v0.5.0`). Cách này dùng trang Releases thay cho GitHub API, nên giới hạn 60 yêu cầu mỗi giờ của API không áp dụng. Lượt tra cứu dừng lại nếu quá 10 giây.
3. ccam đối chiếu thẻ với một mẫu nghiêm ngặt. Thẻ còn xuất hiện trong URL tải về và trong một lệnh shell mà ccam in ra, nên thẻ nào chứa `/`, `%`, khoảng trắng hay ký tự đặc biệt của shell đều bị chặn. Sau đó ccam so thẻ với phiên bản đang chạy; bản pre-release được coi là cũ hơn bản phát hành chính thức tương ứng.
4. ccam xác định xem mình có được phép thay tệp thực thi hay không (xem bên dưới).
5. ccam tải cùng lúc `ccam_<os>_<arch>.tar.gz` (trên Windows là `ccam_windows_<arch>.zip`) và `checksums.txt`, với tổng thời gian 2 phút cho cả hai. Mỗi tệp tải về tối đa 256 MB.
6. Mã băm SHA-256 của tệp nén phải khớp với dòng tương ứng trong `checksums.txt` thì ccam mới làm tiếp. Nếu thiếu dòng đó hoặc mã băm không khớp, ccam dừng cập nhật với thông báo `nothing was changed`.
7. ccam đọc tệp nén và lấy tệp thông thường đầu tiên tên là `ccam` (với tệp zip cho Windows là `ccam.exe`), bỏ qua thư mục, liên kết và các mục khác. Tệp thực thi này cũng chỉ được tối đa 256 MB.
8. ccam ghi tệp thực thi mới vào tệp tạm `.ccam.tmp*` cạnh tệp thực thi cũ, giữ nguyên các bit quyền của tệp cũ, đẩy dữ liệu xuống đĩa rồi đổi tên tệp tạm đè lên tệp cũ.

Biến môi trường `CCAM_RELEASES_URL` thay cho `https://github.com/jhyunwoo/ccam/releases` khi bạn dùng máy chủ gương (mirror) hoặc khi kiểm thử. Địa chỉ thay thế phải có cùng cấu trúc: `<url>/latest` chuyển hướng tới `<url>/tag/<tag>`, và các tệp của bản phát hành nằm ở `<url>/download/<tag>/<asset>`.

Toàn bộ quy trình, từ lúc tra thẻ đến lần đổi tên:

<!-- motion:update-pipeline -->

Tệp nén và `checksums.txt` được tải song song, và ccam không ghi gì cho đến khi mã băm khớp. Lần đổi tên là thao tác nguyên tử, nên dù có sự cố giữa chừng hay đĩa bị đầy, máy của bạn vẫn chỉ có hoặc tệp thực thi cũ hoặc tệp mới, không bao giờ có một tệp dở dang. Các lệnh tắt như `~/.local/bin/ccwork` là liên kết tượng trưng tới tệp thực thi ccam, nên chạy phiên bản mới mà không cần sửa gì.

Trên Windows, tệp của một chương trình đang chạy không thay hay xóa được, chỉ đổi tên được. Vì vậy ccam ghi tệp thực thi mới vào `ccam.exe.new`, đổi tên `ccam.exe` đang chạy thành `ccam.exe.old`, rồi đổi tên tệp mới thành `ccam.exe`. Nếu bước cuối thất bại, tệp thực thi cũ được đổi lại tên cũ. Lần cập nhật sau xóa những tệp `ccam.exe.old` nào xóa được; nếu vẫn còn phiên đang chạy từ một `ccam.exe.old` trước đó, ccam đặt cho tệp thực thi đang chạy một tên khác là `ccam.exe.old-<time>`. Ngay sau đó, ccam làm mới các lệnh tắt là liên kết cứng thay vì liên kết tượng trưng ([Lệnh tắt](/features/shortcuts)), để các lệnh tắt này cũng chạy phiên bản mới. Không chỉ liên kết cứng tới tệp thực thi vừa thay, mọi liên kết cứng mà ccam đã tạo tới bất kỳ phiên bản ccam cũ nào cũng được làm mới.

### Bản cài qua trình quản lý gói

Bản ccam cài từ gói `.deb` thuộc quyền quản lý của apt. Nếu thay tệp đó sau lưng apt, cơ sở dữ liệu gói sẽ không còn khớp với tệp thật. Vì vậy, trước khi tải về, ccam kiểm tra xem tệp thực thi thuộc về ai:

<!-- motion:update-managed -->

1. Tệp thực thi nằm trong `/usr/bin`, `/bin`, `/usr/sbin` hoặc `/sbin` được coi là bản cài qua trình quản lý gói.
2. Ở các vị trí khác, nếu máy có `dpkg` và `dpkg -S <path>` chạy thành công, tệp thực thi cũng được coi là bản cài qua trình quản lý gói.
3. Nếu không thuộc hai trường hợp trên, ccam tạo rồi xóa một tệp tạm `.ccam-update-*` cạnh tệp thực thi để chắc chắn mình ghi được vào thư mục đó.

Nếu tệp thực thi là bản cài qua trình quản lý gói, ccam dừng lại và in các bước cập nhật bằng apt:

```console
$ ccam update
ccam: /usr/bin/ccam was installed by a package, so `ccam update` leaves it alone.
To update the .deb, download ccam_0.5.0_linux_amd64.deb from https://github.com/jhyunwoo/ccam/releases/tag/v0.5.0 and run:
  sudo apt install ./ccam_0.5.0_linux_amd64.deb
Or install a copy in ~/.local/bin with the install script:
  curl -fsSL https://ccam.dev/install.sh | sh
```

Trên các hệ thống không phải Linux, ccam chỉ in dòng chạy script cài đặt, trên Windows là `irm https://ccam.dev/install.ps1 | iex`. Khi không ghi được vào thư mục chứa tệp thực thi, ccam gợi ý chạy lại script cài đặt; script này cài ccam vào `~/.local/bin`.

## An toàn và các trường hợp đặc biệt

- Bản dựng phát triển báo phiên bản là `dev` và không có bản phát hành nào để so sánh, nên `ccam update` và `ccam update --check` từ chối cập nhật bản này. `ccam update --version vX.Y.Z` cài một bản phát hành đè lên bản dựng đó. Với bản dựng tạo bằng `go install`, xem [Cài đặt ccam](/docs/install#other-ways-to-install).
- Khi tải về thất bại, bản phát hành không có tệp cho nền tảng của bạn, hoặc mã băm không khớp, tệp thực thi đã cài vẫn giữ nguyên.
- Nếu bản phát hành không tồn tại, ccam báo lỗi `there is no release <tag>`. Khi GitHub từ chối với HTTP 403 hoặc 429, ccam cho biết nhiều khả năng bạn đã chạm giới hạn tốc độ và đề nghị thử lại sau.
- `--check` chỉ đọc. Tùy chọn này không kiểm tra xem tệp thực thi có phải bản cài qua trình quản lý gói không, cũng không kiểm tra có ghi được không.
- Muốn quay về phiên bản trước, hãy dùng `--version` với một thẻ cũ hơn.

## Liên quan

- [Cài đặt ccam](/docs/install)
- [Tham chiếu lệnh](/docs/commands)
- [Câu hỏi thường gặp](/docs/faq)
