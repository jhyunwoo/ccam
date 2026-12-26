---
title: "Dùng nhiều tài khoản Claude Code trong VS Code"
description: "Cho mỗi thư mục dùng tài khoản Claude riêng trong tiện ích Claude Code cho VS Code, với một profile VS Code cho mỗi tài khoản ccam. Kèm phần dùng được và không."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "8e72ac43ccec"
---

Tiện ích mở rộng Claude Code cho VS Code dùng `~/.claude`, bất kể ccam có những tài khoản nào. Khi mỗi tài khoản có một profile VS Code, mỗi thư mục sẽ mở bằng tài khoản riêng của mình:

- Hai cửa sổ có thể chạy hai tài khoản cùng lúc.
- VS Code nhớ profile của từng thư mục, kể cả sau khi khởi động lại.
- Tiện ích dùng thông tin đăng nhập ccam đã có. Bạn không phải đăng nhập lại.

Trong terminal tích hợp của VS Code, bạn không cần làm gì trong số này: `ccam work` chạy ở đó như trong mọi terminal khác.

## Thiết lập

Làm một lần cho mỗi tài khoản. Ví dụ này dùng tài khoản `work` và thư mục `~/code/company`.

**1. Tìm thư mục của tài khoản.** `ccam list --json` in thư mục này ở mục `dir`:

```console
$ ccam list --json | grep '"dir"'
    "dir": "/home/me/.local/share/ccam/profiles/work",
```

**2. Tạo một profile VS Code.** Mở Command Palette, chạy **Profiles: New Profile…**, đặt tên là `work` và sao chép từ profile Default để mang theo các tiện ích và cài đặt của bạn.

**3. Trỏ profile tới tài khoản.** Trong một cửa sổ đang dùng profile mới, chạy **Preferences: Open User Settings (JSON)** rồi thêm đoạn sau, với đường dẫn lấy từ bước 1:

```json
{
  "claudeCode.environmentVariables": [
    { "name": "CLAUDE_CONFIG_DIR", "value": "/home/me/.local/share/ccam/profiles/work" }
  ]
}
```

Hãy viết đường dẫn đầy đủ: tiện ích bỏ qua `~` và đường dẫn tương đối. Trên Windows, viết đôi mỗi dấu gạch chéo ngược: `"C:\\Users\\me\\.local\\share\\ccam\\profiles\\work"`.

**4. Mở thư mục bằng profile đó.**

```sh
code --profile work ~/code/company
```

Bạn chỉ cần `--profile` ở lần đầu. Từ đó trở đi, VS Code mở thư mục này bằng profile `work`, dù bạn mở theo cách nào.

**5. Kiểm tra tài khoản.** Trong bảng Claude Code, gõ `/` rồi chọn **Status**. Mục này hiển thị tài khoản bạn đang đăng nhập.

## Những gì dùng được

| | Trong VS Code |
| --- | --- |
| Thông tin đăng nhập | Của chính tài khoản, giống như `ccam work` |
| Cài đặt, `CLAUDE.md`, skill, plugin và lịch sử hội thoại dùng chung | Có, chúng được liên kết vào thư mục của tài khoản ([dùng chung](/features/share)) |
| Máy chủ MCP dùng chung | Chỉ sau khi ccam sao chép chúng vào `.claude.json` của tài khoản, xem bên dưới |
| Chuyển cuộc hội thoại sang tài khoản khác | Không. Từ phiên bản 2.1.347, tiện ích [từ chối](https://github.com/anthropics/claude-code/issues/117760) tiếp tục cuộc hội thoại bằng một đăng nhập khác mà đề nghị tạo một bản sao |
| `auto_switch`, `relay`, `ccam folder` | Không, chúng hoạt động khi ccam khởi động Claude Code |
| [Tài khoản API key](/features/api) | Không, ccam truyền cài đặt của các tài khoản này khi khởi động Claude Code |

**Máy chủ MCP.** Thông thường ccam truyền các máy chủ dùng chung khi khởi động Claude Code, còn ở đây VS Code mới là bên khởi động. Hãy đặt `mcp_strategy = "sync"` ở đầu `~/.config/ccam/config.toml` và đóng các cửa sổ VS Code cùng các phiên của tài khoản đó, vì ccam không ghi vào một tài khoản đang được dùng. Sau đó chạy `ccam work` một lần: ccam sao chép các máy chủ dùng chung vào `.claude.json` của tài khoản. Làm lại như vậy sau khi bạn thay đổi các máy chủ dùng chung.

## Những điều nên tránh

- **Switch account trong tiện ích.** Lệnh này đăng nhập chính thư mục đó vào một tài khoản khác, nên `ccam work` cũng dùng tài khoản ấy. Thay vào đó, hãy mở thư mục bằng một profile khác.
- **`CLAUDE_CONFIG_DIR=… code <folder>`.** Cách này trông có vẻ chạy được. Nhưng mọi thư mục bạn mở sau đó trong cùng VS Code cũng dùng tài khoản ấy, và sau khi khởi động lại thì tài khoản không còn được áp dụng.
- **`claudeCode.claudeProcessWrapper`.** Khi có wrapper, các phiên khởi động ở chế độ quyền mặc định, và tiện ích không còn xóa được phiên hay đọc được terminal.
- **`.vscode/settings.json` của dự án.** VS Code bỏ qua `claudeCode.environmentVariables` ở đó.

Đã kiểm tra với VS Code 1.151 và tiện ích Claude Code 2.1.358 trên macOS.
