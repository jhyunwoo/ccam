---
title: "Lệnh tắt"
description: "Gán cho một tài khoản lệnh riêng như ccwork bằng ccam shortcut, và tạo lại các liên kết trong ~/.local/bin bằng ccam shims install."
updated: 2026-11-29
order: 8
translation: machine
sourceHash: "c0028a6ba8c7"
---

Lệnh tắt là một lệnh do bạn tự đặt tên, dùng để khởi động Claude Code bằng một tài khoản: `ccwork --resume` làm đúng việc của `ccam work --resume`. Lệnh tắt là một liên kết tới ccam nằm trong `~/.local/bin`, nên dùng được trong bash, zsh, script và mọi thứ khác chạy chương trình từ `PATH`. Bạn không bắt buộc phải có lệnh tắt; hãy tạo cho những tài khoản bạn hay khởi động.

## Cách dùng

### Tạo lệnh tắt

```sh
ccam shortcut work ccwork
ccam shortcut 2 ccside
ccam add side --shortcut ccside
```

`ccam shortcut work ccwork` tạo lệnh `ccwork` để khởi động Claude Code bằng `work`; `ccam shortcut 2 ccside` làm tương tự cho tài khoản số 2. Khi thêm tài khoản, `--shortcut` tạo lệnh tắt ngay trong cùng bước:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Mỗi tài khoản có tối đa một lệnh tắt, lưu ở khóa `shortcut` trong `~/.config/ccam/config.toml`. Trình hướng dẫn của `ccam add` hỏi `Create a shortcut command for <name>? [y/N]` rồi đến `Shortcut name [cc<name>]:`. Ngoài trình hướng dẫn, `ccam add` chỉ tạo lệnh tắt khi có `--shortcut`. `ccam list` hiện lệnh tắt của từng tài khoản, hoặc `-` nếu không có.

Quy tắc đặt tên, kiểm tra theo thứ tự sau:

- dài từ 1 đến 64 ký tự, gồm `a-z`, `0-9`, `.`, `-` và `_`, bắt đầu bằng chữ cái hoặc chữ số;
- không phải `ccam`, `claude` hay một lệnh của ccam như `run` hoặc `usage`;
- không trùng lệnh tắt của tài khoản khác;
- không trùng một tệp đã có trong `~/.local/bin`, trừ khi đó là liên kết do ccam tạo (chẳng hạn lệnh tắt hiện tại của chính tài khoản này);
- không trùng tên một tệp thực thi khác trong `PATH` của bạn.

Khi nạp `config.toml`, ccam cũng kiểm tra tệp này theo đúng các quy tắc đó. Nếu bạn tự sửa một lệnh tắt khiến tên sai mẫu, trùng `claude` hoặc `ccam`, hay bị hai tài khoản cùng dùng, mọi lệnh đều thất bại với thông báo nêu tên tài khoản đó cho đến khi bạn sửa lại.

Với `--dry-run`, `ccam shortcut` kiểm tra tên rồi in `Would set the shortcut of work to ccwork.` mà không lưu hay tạo liên kết nào.

### Xem, đổi tên và xóa lệnh tắt

```sh
ccam shortcut work
ccam shortcut work ccw
ccam shortcut work --remove
```

`ccam shortcut work` không kèm tên lệnh thì hiện lệnh tắt của tài khoản. Đưa một tên lệnh mới là đổi tên lệnh tắt: ccam xóa liên kết cũ và tạo liên kết mới. `--remove` xóa lệnh tắt cùng liên kết tương ứng. Với `--dry-run`, lệnh xóa in `Would remove ccwork, the shortcut of work.` và không thay đổi gì.

```console
$ ccam shortcut work ccw
✓ shortcut for work: ccw (was ccwork)
$ ccam shortcut work --remove
✓ ccw removed; work has no shortcut now
$ ccam shortcut work
work: none (add one with `ccam shortcut work ccwork`)
```

Nếu bạn đưa cả tên lệnh lẫn `--remove`, lệnh dừng với `give a command or --remove, not both`. Nếu bạn đặt lại đúng tên lệnh tắt mà tài khoản đang có, ccam in `work: ccwork (unchanged)` và tạo lại liên kết nếu liên kết bị thiếu.

### Dùng lệnh tắt

```sh
ccwork -p "summarise" --output-format json
```

Lệnh tắt chuyển mọi đối số cho Claude Code, giống như `ccam <name>` làm với các đối số đứng sau tên tài khoản. Kể cả `--dry-run` và `--help` cũng được chuyển đi: muốn xem trước một lần khởi động, hãy dùng `ccam --dry-run work`.

### Tạo lại các liên kết

```sh
ccam shims install
```

`ccam shims install` tạo mọi liên kết lệnh tắt còn thiếu và trỏ những liên kết lỗi thời về tệp thực thi ccam mà bạn dùng để chạy lệnh này, chẳng hạn sau khi bạn di chuyển ccam. Nếu có tệp chiếm chỗ một lệnh tắt, các lệnh tắt khác vẫn được tạo. Lệnh này không nhận đối số nào và từ chối `--dry-run` với `` ccam: --dry-run is not supported by `ccam shims install`; nothing was changed ``.

## Cách hoạt động

Trước khi lưu tên lệnh tắt, ccam kiểm tra tên đó với thư mục bin và mọi thư mục khác trong `PATH`:

<!-- motion:shortcuts-check -->

Tên lần lượt đi qua từng bước kiểm tra. Cạnh mỗi bước là một tên bị bước đó từ chối: `Work` sai mẫu, `run` là lệnh của ccam, `ccside` thuộc về tài khoản khác, `ccfile` là tệp đã có trong `~/.local/bin`, còn `git` sẽ che mất `/usr/bin/git`. Chỉ tên vượt qua mọi bước kiểm tra mới được lưu và tạo liên kết.

1. ccam so tên với `^[a-z0-9][a-z0-9._-]{0,63}$`, rồi với tên các lệnh của chính ccam và lệnh tắt của các tài khoản khác. ccam xem `~/.local/bin/<name>`, và ở mọi thư mục khác trong `PATH` thì từ chối nếu có tệp thực thi cùng tên mà không phải liên kết tới ccam.
2. ccam lưu `config.toml` qua một tệp tạm, `fsync` rồi `rename`.
3. ccam xóa liên kết của lệnh tắt cũ, nhưng chỉ khi đó là liên kết tới ccam.
4. ccam duyệt mọi lệnh tắt đã cấu hình theo thứ tự tên và tạo từng liên kết còn thiếu, là liên kết tượng trưng tới đường dẫn thật của tệp thực thi ccam. Nếu có tệp chiếm chỗ một lệnh tắt, các lệnh tắt khác vẫn được tạo; thông báo lỗi nêu tên từng trường hợp.

ccam ghi lại mọi liên kết mình tạo, cùng tệp thực thi mà mỗi liên kết chạy, trong `~/.local/state/ccam/shortcuts.json`. Một liên kết được coi là của ccam khi trỏ tới đường dẫn của ccam, hoặc khi liên kết và đường dẫn ccam cùng dẫn tới một tệp. Nếu tệp thực thi của một liên kết đã ghi lại bị di chuyển hay thay thế sau đó (tệp thực thi ccam được chuyển sang thư mục khác, hoặc cài lại), liên kết đó bị coi là lỗi thời và ccam trỏ liên kết đó về tệp thực thi ccam hiện tại. Liên kết đã ghi lại trỏ tới một bản ccam khác vẫn đang được cài thì được để nguyên. Mọi thao tác xóa và mọi lần kiểm tra trước khi ghi đè đều qua các phép thử này, nên ccam không động đến những tệp không do mình tạo, như bản ccam của riêng bạn hay liên kết bạn tự tạo.

Khi bạn chạy một lệnh tắt, ccam chỉ cần đúng cái tên bạn đã gõ:

<!-- motion:shortcuts-link -->

Shell tìm thấy `ccwork` trong `PATH`, nhân hệ điều hành đi theo liên kết và khởi động tệp thực thi ccam, còn tên dùng để gọi (`argv[0]`) vẫn là `ccwork`. Khi được gọi bằng bất kỳ tên nào khác `ccam`, ccam nạp `config.toml` một lần và tìm tài khoản có `shortcut` trùng tên đó. Sau đó ccam đi đúng các bước như [`ccam <name>`](/features/launch) với cấu hình đã nạp sẵn, và chuyển nguyên vẹn các đối số của bạn cho `claude`.

Vì sao dùng liên kết tượng trưng mà không dùng alias của shell hay script bọc? Liên kết tượng trưng chạy được trong mọi shell và trong script, không phải khởi động thêm một shell (tốn khoảng 1 đến 2 ms), và lần khởi động vẫn chỉ đọc một tệp. `scripts/perf-check.sh` đo lệnh tắt bằng `hyperfine` với cùng mức giới hạn 10 ms (p95) như `ccam <name>`.

### Trên Windows

Trên Windows, lệnh tắt là `ccwork.exe` trong `%USERPROFILE%\.local\bin`, và ccam bỏ phần `.exe` (không phân biệt hoa thường) trước khi tra tên, nên `ccwork`, `ccwork.exe` và `CCWORK.EXE` đều khởi động `work`. Trước tiên ccam tạo liên kết tượng trưng, loại liên kết Windows chỉ cho phép khi bật Developer Mode hoặc khi có quyền quản trị viên. Nếu không có quyền đó, ccam tạo liên kết cứng: một tên thứ hai cho cùng tệp `ccam.exe`, không cần đặc quyền nào. Liên kết cứng được coi là của ccam khi là cùng một tệp với `ccam.exe`.

Liên kết cứng luôn chạy đúng tệp đã dùng để tạo ra nó, nên khi `ccam update` đặt tệp mới vào chỗ của `ccam.exe`, lệnh này làm mới mọi lệnh tắt là liên kết cứng và in `✓ shortcut ccwork renewed`. Chạy lại `install.ps1` cũng làm như vậy qua `ccam shims install` (`OK 2 shortcuts now run the new ccam`); `ccam shims install` và `ccam doctor --fix` cũng làm thế với mọi lệnh tắt là bản sao của một phiên bản ccam cũ hơn. Khi kiểm tra tên, ccam tìm `<name>` kèm từng phần mở rộng trong `PATHEXT` (`.exe`, `.cmd`, v.v.) ở các thư mục khác trong `PATH`.

Hãy gõ lệnh tắt trong một shell (PowerShell, cmd.exe, Git Bash). Liên kết tượng trưng mở từ Explorer, hộp thoại Run hay `Start-Process` sẽ khởi động như `ccam` không kèm gì, tức là mở bảng điều khiển thay vì tài khoản.

## An toàn và các trường hợp đặc biệt

- **Liên kết không thuộc tài khoản nào.** Nếu một liên kết tới ccam trong `~/.local/bin` mang tên mà không tài khoản nào dùng, chẳng hạn sau khi bạn tự sửa `shortcut` trong `config.toml`, ccam không chuyển sang dùng tài khoản mặc định mà dừng với `` ccam: ccold is not the shortcut of any account (see `ccam list`, `ccam shortcut`) ``. Hãy đặt lại tên bằng `ccam shortcut`, hoặc xóa liên kết đó.
- **Tệp có sẵn.** ccam không bao giờ thay một tệp không do mình tạo. `ccam shims install` báo `<path> already exists and is not a ccam link, so it was left alone` và vẫn tạo các liên kết khác. Khi đó `ccam add` và `ccam import` in `shortcut: ccwork (not created; see above)`.
- **Tệp thực thi ccam bị di chuyển.** Nếu bạn di chuyển tệp thực thi ccam, các liên kết ccam đã tạo sẽ trỏ tới một đường dẫn không còn tồn tại. `ccam shims install` (hoặc `ccam doctor --fix`) trỏ các liên kết này về tệp thực thi ccam mà bạn dùng để chạy lệnh đó.
- **Đổi tên và xóa.** `ccam rename` giữ nguyên tên lệnh tắt, và liên kết vẫn hoạt động, vì liên kết trỏ tới ccam còn ccam tra tên trong `config.toml`. `ccam remove` xóa liên kết của tài khoản. `ccam shortcut <account> <new>` xóa liên kết cũ trước khi tạo liên kết mới.
- **PATH.** Khi ccam tạo liên kết mà `~/.local/bin` chưa có trong `PATH` của bạn, ccam in `Note: /home/me/.local/bin is not in PATH. Add it to ~/.bashrc or ~/.zshrc:` kèm dòng `export PATH=...` cần thêm. Trên Windows, ccam in dòng PowerShell thêm thư mục này vào `PATH` của người dùng.
- **Kiểm tra về sau.** `ccam doctor` báo `missing shortcuts in /home/me/.local/bin: ccwork`, báo các lệnh tắt đang chạy một phiên bản ccam cũ hơn, và cảnh báo khi thư mục không có trong `PATH`. `ccam doctor --fix` tạo các liên kết còn thiếu và làm mới những liên kết lỗi thời, nhưng chỉ ghi `→ fixed` cho những liên kết đã tạo. Lệnh tắt chạy một bản ccam khác vẫn đang được cài thì vẫn hoạt động, nên `ccam doctor` chỉ liệt kê lệnh tắt đó dưới dạng thông tin. `ccam doctor --fix` trỏ lệnh tắt về tệp thực thi ccam mà bạn dùng để chạy lệnh này, còn `ccam add` và `ccam import` hiện là ``shortcut: ccwork (runs another ccam, <path>; `ccam doctor --fix` points it at this one)``.

## Liên quan

- [Đổi tài khoản](/features/launch)
- [Thêm tài khoản](/features/accounts)
- [Tham chiếu lệnh](/docs/commands#shortcuts)
- [Cài đặt ccam](/docs/install)
