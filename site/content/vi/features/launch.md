---
title: "Đổi tài khoản"
description: "Khởi động Claude Code bằng tài khoản bất kỳ qua ccam <name>, số thứ tự, lệnh tắt như ccwork hoặc bảng điều khiển. Đối số được chuyển nguyên vẹn cho claude."
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

Để đổi tài khoản, bạn khởi động Claude Code bằng tài khoản mình muốn: `ccam work`, `ccam 2`, một lệnh tắt như `ccwork`, hoặc bảng điều khiển. Mọi thứ sau tên tài khoản được chuyển nguyên vẹn cho `claude`, nên bạn dùng được ở bất cứ đâu mình vẫn gõ `claude`: trong terminal, trong script, hay khi pipe dữ liệu vào. Mỗi phiên ở nguyên trên tài khoản của mình cho đến khi kết thúc. Để mang cuộc hội thoại sang tài khoản khác, hãy xem [Tiếp tục khi chạm giới hạn](/features/next).

## Cách dùng

### Khởi động một tài khoản

```sh
ccam work
ccam 2
ccam run work
```

`ccam work` khởi động Claude Code bằng tài khoản `work`, còn `ccam 2` khởi động tài khoản mang số 2 trong `ccam list`. `ccam run work` là dạng đầy đủ của `ccam work`; `ccam run` không kèm tên sẽ khởi động tài khoản của thư mục hiện tại hoặc tài khoản mặc định ([xem bên dưới](#without-an-account-name)). Tên tài khoản không được trùng tên lệnh của ccam như `add`, `list`, `run` hay `usage`, nên `ccam <word>` luôn chỉ có một nghĩa.

### Truyền đối số cho Claude Code

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

ccam không đọc các đối số đứng sau tên tài khoản mà chuyển chúng cho `claude` theo đúng thứ tự, nên `ccam work --resume` chạy `claude --resume` bằng tài khoản `work`, và `ccam work --help` hiện trợ giúp của Claude Code. Dấu `--` sau tên là không bắt buộc. Đầu vào chuẩn, mã thoát và tín hiệu hoạt động như với `claude`, nên bạn có thể pipe dữ liệu vào và chạy lệnh từ script.

ccam chỉ đọc tùy chọn của riêng mình khi chúng đứng trước tên tài khoản: `--dry-run` và `--fallback` (xem bên dưới), `--no-auto-switch` để [giữ phiên ở lại tài khoản của nó](/features/auto-switch#keep-one-session-on-its-account) khi `auto_switch` đang bật, `-v` hoặc `--version` ở vị trí đối số đầu tiên để in `ccam <version>`, và `-h` hoặc `--help` để hiện trợ giúp của ccam khi viết thành `ccam --help` hoặc `ccam run --help`. Sau tên tài khoản, mọi đối số đều thuộc về Claude Code, kể cả `--dry-run` và `--help`.

### Lệnh tắt

Lệnh tắt là một lệnh riêng cho một tài khoản, chẳng hạn `ccwork` cho `work`. `ccam add` đề nghị tạo lệnh tắt, còn `ccam shortcut` thêm lệnh tắt về sau:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Sau đó, `ccwork --resume` làm đúng việc của `ccam work --resume`. Trang [Lệnh tắt](/features/shortcuts) hướng dẫn cách đổi tên, xóa lệnh tắt và dùng lệnh tắt trên Windows.

### Bảng điều khiển

Khi đầu vào và đầu ra chuẩn là terminal, `ccam` không kèm đối số sẽ mở [bảng điều khiển](/features/dashboard); nếu không, lệnh này in danh sách như `ccam list`. Di chuyển tới một tài khoản (bằng phím mũi tên hoặc gõ số của tài khoản) rồi nhấn `Enter` để khởi động; `n` khởi động tài khoản còn nhiều hạn mức nhất, còn `o` đưa ra lựa chọn `--continue`, `--resume` hoặc các đối số khác. Bảng điều khiển đóng lại trước khi Claude Code khởi động, nên terminal được khôi phục trước.

### Không ghi tên tài khoản

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

Khi đối số đầu tiên bắt đầu bằng `-` và không phải cờ của ccam, ccam chọn tài khoản giúp bạn và chuyển mọi đối số cho Claude Code. ccam dùng tài khoản được gán cho thư mục hiện tại bằng [`ccam folder`](/features/folder); nếu không có, ccam dùng tài khoản mặc định, tức là tài khoản đặt bằng `ccam use`, hoặc tài khoản có số nhỏ nhất nếu bạn chưa đặt ([chi tiết](/docs/account-selection#starting-without-an-account-name)).

`ccam use work` đặt `work` làm tài khoản mặc định. `ccam folder work ~/code/company` gán `work` cho thư mục đó và mọi thư mục con bên dưới, bất kể tài khoản mặc định là gì.

### Xem trước lần khởi động

```sh
ccam --dry-run work -p "fix the tests"
```

`--dry-run` in ra lệnh mà ccam sẽ chạy rồi thoát, không khởi động Claude Code. Tùy chọn này dùng được ở dạng `ccam --dry-run work`, `ccam run --dry-run work` và `ccam --dry-run` (cho tài khoản của thư mục hoặc tài khoản mặc định), và `--dry-run` với `--fallback` có thể đứng theo thứ tự bất kỳ.

Lần chạy thử in ra một dòng mà bạn có thể dán vào shell, hoặc vào PowerShell trên Windows. Dòng này mở đầu bằng những gì lần khởi động thay đổi trong biến môi trường: luôn có `CLAUDE_CONFIG_DIR` và `CCAM_PROFILE`, `env -u <name>` cho biến bị bỏ đi (chẳng hạn `CCAM_RELAY` kế thừa từ môi trường), và với [tài khoản API key](/features/api) thì có endpoint, mô hình và nguồn lấy key (`ANTHROPIC_API_KEY="$WORK_KEY"`), không bao giờ có chính key đó:

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

Dòng PowerShell khôi phục các biến sau khi chạy xong, giống `VAR=x cmd` trong shell, và giao dòng lệnh cho Claude Code qua `Start-Process`, nên Windows PowerShell 5.1 và PowerShell 7 chạy dòng này như nhau. Khi lần khởi động đặt một biến thành giá trị rỗng, một dòng `#` bên dưới lưu ý rằng PowerShell trước 7.5 sẽ xóa biến đó thay vì để giá trị rỗng. Với `claude.cmd` do npm cài, dòng này chạy đúng lệnh `cmd.exe` mà lần khởi động sẽ dùng ([xem bên dưới](#safety-and-edge-cases)), và đối số nào bị lần khởi động từ chối ở đó cũng làm lần chạy thử thất bại.

### Chạy lại khi chạm giới hạn

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback` dành cho các lần chạy `-p` và `--print`. Khi tài khoản chạm giới hạn sử dụng, ccam chạy lại đúng lệnh đó bằng tài khoản đã đăng nhập còn nhiều hạn mức nhất, và chỉ chuyển ra đầu ra của lần chạy đã hoàn tất ([cách ccam quyết định](/features/next#run-again-at-the-limit)). Nếu không có `-p`, ccam dừng lại và gợi ý dùng `ccam next --auto --continue`.

## Cách hoạt động

Mỗi lần khởi động chỉ thêm khoảng 4 ms trước khi Claude Code chạy. ccam đọc `~/.config/ccam/config.toml`, tìm tài khoản, kiểm tra liên kết giữa thư mục tài khoản và các nhóm của tài khoản, thêm máy chủ MCP của nhóm, ghi lại phiên rồi tự thay thế mình bằng `claude`, với `CLAUDE_CONFIG_DIR` trỏ tới thư mục tài khoản và `CCAM_PROFILE` là tên tài khoản. Sau đó không còn phần nào của ccam tiếp tục chạy, trừ khi bạn bật `relay` hoặc [`auto_switch`](/features/auto-switch). Trang [Cách ccam hoạt động](/docs/how-it-works#starting-claude-code) trình bày chi tiết từng bước.

### Remote Control

`ccam work rc` (hoặc `ccam work remote-control`) khởi động Remote Control của Claude Code bằng tài khoản `work`. Các phiên Remote Control chỉ đọc máy chủ MCP từ `.claude.json` của tài khoản, nên khi tài khoản dùng chung máy chủ MCP, ccam đề nghị sao chép chúng vào tệp đó trước ([Dùng Remote Control với ccam](/guides/remote-control)).

## An toàn và các trường hợp đặc biệt

- Khi shell có đặt `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` hoặc `ANTHROPIC_AUTH_TOKEN`, Claude Code có thể dùng key hoặc token đó thay cho thông tin đăng nhập của tài khoản, nên ccam cảnh báo bạn trên đầu ra lỗi chuẩn trước khi khởi động (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`). ccam chỉ đọc các biến này; riêng [tài khoản API key](/features/api) thì xóa chúng đi.
- Tên hoặc số không tồn tại làm lệnh dừng với `no account "<name>"` và gợi ý xem `ccam list`. Khi chưa có tài khoản nào, ccam nhắc bạn thêm tài khoản bằng `ccam add <name>`.
- Nếu một đường dẫn dùng chung đã thành tệp thường hoặc trỏ sai chỗ, ccam dừng với `stopped because of share link problems:`, liệt kê các vấn đề và đề nghị bạn chạy `ccam doctor --fix`. ccam không di chuyển dữ liệu trong lúc khởi động.
- Nếu một phiên Claude Code khác dùng chung lịch sử hội thoại với tài khoản này (cùng nhóm) đang chạy trong cùng thư mục, ccam cảnh báo rằng lịch sử có thể bị lẫn và hỏi `Run anyway? [y/N]`. Thư mục được so sánh sau khi phân giải liên kết tượng trưng. Khi không có terminal (đầu vào chuẩn từ `/dev/null` cũng tính là không có), hoặc khi chạy từ một job nền, ccam hiện cảnh báo rồi tiếp tục. Lần chạy `-p` mới bắt đầu cuộc hội thoại riêng nên không nhận cảnh báo; ccam hoàn toàn không kiểm tra `--version`, `--help` và các lệnh con không mở cuộc hội thoại nào, như `mcp`, `auth` hay `plugin`.
- `--dry-run` bỏ qua việc đồng bộ MCP, thông báo máy chủ mới, ghi chú của `mcp list`, kiểm tra lịch sử, tệp đánh dấu phiên, tiêu đề terminal và thời điểm dùng gần nhất, và không exec. Tùy chọn này vẫn kiểm tra liên kết dùng chung, và tạo liên kết còn thiếu như một lần khởi động bình thường.
- Khi `work` đang chạy, `ccam work rc` để nguyên `.claude.json`, báo cho bạn biết, và khởi động Remote Control không kèm máy chủ của nhóm; hãy chạy lại lệnh sau khi phiên kết thúc để sao chép các máy chủ đó. Với `--dry-run`, ccam in thông báo nhưng không hỏi và không sao chép.
- Với `mcp_strategy = "sync"`, nếu đồng bộ thất bại, ccam in `ccam: MCP sync failed (launching anyway): …` và Claude Code khởi động với các máy chủ đã có sẵn.
- Trên Windows, `claude.cmd` do npm cài chạy trong `cmd.exe` với đường dẫn đầy đủ và mọi đối số được đặt trong ngoặc kép, để `cmd.exe` không hiểu đối số nào thành cú pháp của riêng mình (`&`, `%PATH%`). Đối số có dấu xuống dòng không truyền được theo cách này nên bị từ chối, kèm lời khuyên cài bản Claude Code gốc (native).

## Liên quan

- [Lệnh tắt](/features/shortcuts)
- [Tài khoản theo thư mục](/features/folder)
- [Bảng điều khiển](/features/dashboard)
- [Cách ccam hoạt động](/docs/how-it-works)
- [Dùng Remote Control với ccam](/guides/remote-control)
- [Tham chiếu lệnh](/docs/commands)
