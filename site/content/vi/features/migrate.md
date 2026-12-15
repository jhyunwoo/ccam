---
title: "Sao chép thiết lập hiện có"
description: "Sao chép cài đặt, CLAUDE.md, tiện ích mở rộng và máy chủ MCP của một ~/.claude có sẵn vào một nhóm ccam bằng ccam migrate."
updated: 2026-12-15
order: 12
translation: machine
sourceHash: "0f97e5a6c58b"
---

Nếu bạn đã dùng Claude Code trước khi có ccam, thiết lập của bạn nằm trong `~/.claude` và `~/.claude.json`. `ccam migrate` sao chép thiết lập đó vào một nhóm dùng chung, để mọi tài khoản dùng chung các mục ấy qua nhóm đều bắt đầu với đúng thiết lập bạn đang có. ccam chỉ đọc thư mục nguồn, và lệnh `claude` thông thường vẫn hoạt động như trước. Hãy chạy lệnh này một lần sau lần `ccam add` đầu tiên; khi `~/.claude.json` có máy chủ MCP, lần `ccam add` đầu tiên sẽ nêu tên các máy chủ đó trong lời gợi ý.

Sau đó, [bảng điều khiển](/features/dashboard#copying-what-claude-gained) tự theo dõi `~/.claude`: khi một công cụ cài skill, plugin hoặc máy chủ MCP vào đó, bảng điều khiển đề nghị sao chép những thứ mới vào mọi tài khoản. `ccam migrate` vẫn là cách sao chép thủ công, từng mục một hoặc vào một nhóm do bạn chọn.

## Cách dùng

### Sao chép bằng danh sách chọn

```sh
ccam migrate
```

`ccam migrate` sao chép từ `~/.claude` vào nhóm `default`. Khi chạy trong terminal, không có tùy chọn mục nào và không có `--yes`, ccam hiện một danh sách chọn trước:

```console
 Copy into group default

 From /home/me/.claude
 Choose what to copy (Space to toggle)
 ❯ [✔] MCP servers
   [✔] settings.json
   [✔] global CLAUDE.md
   [✔] skills, agents, commands, plugins
   [ ] conversation history

 space to toggle · enter to show the plan · esc to cancel
```

Phím Space (hoặc `x`) bật/tắt mục dưới con trỏ, phím mũi tên hoặc `j`/`k` di chuyển con trỏ, Enter hiện kế hoạch, còn Esc, `q` hoặc Ctrl+C thì in `Cancelled.`. Mục nào thư mục nguồn không có gì thì được đánh dấu `not found`. Nếu bạn bỏ chọn tất cả, ccam in `Nothing selected.` rồi dừng.

Sau đó ccam in kế hoạch và hỏi trước khi sao chép:

```console
$ ccam migrate --yes
Copy from /home/me/.claude into group default (/home/me/.local/share/ccam/groups/default):
  mcp         ~/.claude.json  new: fs, linear
              sign-ins        not copied (a sign-in works for one account only); sign in with /mcp: linear in personal, work
  settings    settings.json   new: 61 B
              not found, skipped: keybindings.json
  memory      CLAUDE.md       new: 11 B
  extensions  agents/         add 1 file the group lacks (6 B)
              skills/         add 1 file the group lacks (13 B)
              not found, skipped: commands/, plugins/, output-styles/, rules/
  Conversation history (projects/, history.jsonl) is not included; add --history to copy it.
✓ Copied into group default: 2 MCP servers, settings.json, CLAUDE.md, agents/, skills/
MCP sign-ins are not copied (a sign-in works for one account only). Sign in with /mcp to linear in personal, work.
Group default: personal, work
```

Một nhóm chỉ tác động đến các tài khoản của chính nhóm, và chỉ với những mục nhóm dùng chung, nên phần tóm tắt liệt kê các tài khoản của nhóm. Khi nhóm không dùng chung một trong các mục vừa sao chép, hoặc có tài khoản chưa thuộc nhóm, ccam in các lệnh `ccam group set <group> --add <items>` và `ccam group join <group> <accounts>` để bạn điều chỉnh.

### Xem trước kế hoạch

```sh
ccam --dry-run migrate
```

`--dry-run` in kế hoạch rồi dừng trước mọi câu hỏi và mọi thao tác sao chép. Danh sách chọn vẫn hiện ra, nên bạn có thể xem trước một lựa chọn.

### Chọn mục mà không qua danh sách chọn

```sh
ccam migrate --settings --mcp
ccam migrate --history --yes
```

Các tùy chọn mục chỉ sao chép những mục bạn nêu, và ccam không hiện danh sách chọn:

- `--settings`: `settings.json`;
- `--memory`: `CLAUDE.md` toàn cục;
- `--extensions`: `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/` và `rules/`;
- `--mcp`: các máy chủ MCP người dùng (`mcpServers` trong `.claude.json`);
- `--history`: lịch sử hội thoại (`projects/` và `history.jsonl`).

`-y` hoặc `--yes` sao chép mà không hỏi, và khi có xung đột thì giữ bản của nhóm. Khi bạn không đưa tùy chọn mục nào và ccam không hiện danh sách chọn (vì không chạy trong terminal hoặc vì bạn đã đưa `--yes`), ccam sao chép mọi thứ trừ lịch sử hội thoại; mục này mặc định bị bỏ ra vì `projects/` có thể rất lớn.

### Sao chép từ thư mục khác hoặc vào nhóm khác

```sh
ccam migrate ~/.claude-work --group work
```

Đối số thư mục là thư mục Claude Code nguồn cần sao chép; nếu không có đối số này, ccam dùng `~/.claude`. `-g` hoặc `--group` chỉ định nhóm đích; nếu không có, ccam dùng `default`. Các tên `on`, `off`, `local` và `none` bị từ chối, ví dụ với thông báo `"off" cannot be a group name`.

## Cách hoạt động

ccam lập một kế hoạch hoàn chỉnh trước khi sao chép bất cứ thứ gì: chọn các mục, đọc nguồn và nhóm, rồi lên kế hoạch cho từng đường dẫn. Không có gì được ghi cho đến khi bạn xác nhận.

1. **Tìm nguồn.** ccam từ chối đường dẫn không tồn tại, không phải thư mục, hoặc không chứa mục Claude Code nào mà ccam nhận ra. Nếu chỉ sao chép máy chủ MCP, `~/.claude` trống hoặc không tồn tại cũng không sao, miễn là `~/.claude.json` có máy chủ. ccam tìm tệp `.claude.json` thuộc về thư mục: nằm bên trong thư mục, hoặc với `~/.claude` không có tệp đó bên trong thì là `~/.claude.json` nằm cạnh. Đó là chỗ Claude Code lưu tệp này khi `CLAUDE_CONFIG_DIR` chưa được đặt.
2. **Ánh xạ mục sang đường dẫn.** Mọi đường dẫn đều lấy từ cùng danh sách cho phép mà nhóm dùng. ccam đọc máy chủ MCP từ `.claude.json` bằng cách quét tìm đúng một khóa đó thay vì phân tích toàn bộ tệp.
3. **Chỉ sao chép, không di chuyển.** Tệp được ghi vào `~/.local/share/ccam/groups/<group>/` qua một tệp tạm cạnh tệp đích rồi đổi tên, nên lần sao chép bị gián đoạn không bao giờ để lại tệp dở dang. Máy chủ MCP được đưa vào `mcp.json` của nhóm trong lúc giữ khóa của tệp: máy chủ mà một tiến trình ccam khác thêm vào trong lúc đó vẫn được giữ, và các bản sao tạo cho [Remote Control](/guides/remote-control) được cập nhật sau đó.

Mỗi mục ánh xạ một đường dẫn nguồn sang một đường dẫn trong nhóm:

<!-- motion:migrate-items -->

Hai hàng lịch sử được vẽ nét đứt vì chỉ được sao chép khi có `--history`. `.credentials.json` và `.claude.json` nằm trong danh sách các tệp không bao giờ dùng chung của ccam và không bao giờ vào được nhóm: ccam dừng với lỗi nội bộ nếu một trong hai tệp này xuất hiện giữa các đường dẫn, và khi duyệt thư mục, ccam bỏ qua chúng theo tên.

ccam gán cho mỗi đường dẫn một trạng thái, và mỗi dòng của kế hoạch mô tả trạng thái đó:

<!-- motion:migrate-states -->

- **Thiếu** (Missing): không có trong nguồn, hoặc là tệp ở chỗ lẽ ra là thư mục. Được liệt kê một lần cho mỗi mục dưới dạng `not found, skipped`.
- **Đã liên kết** (Linked): đường dẫn nguồn đã trỏ tới bản của nhóm, chẳng hạn khi nguồn là thư mục tài khoản của ccam.
- **Giống nhau** (Same): nhóm đã có nội dung giống hệt.
- **Mới** (New): nhóm chưa có, nên được sao chép nguyên vẹn.
- **Gộp** (Merge): thư mục có ở cả hai bên. ccam chỉ thêm những tệp nhóm chưa có; tệp nào khác nhau thì giữ như bản của nhóm và kế hoạch ghi `group copies kept`. Với `plugins/`, ccam gộp các tệp đăng ký `installed_plugins.json` và `known_marketplaces.json`, và ghi lại các đường dẫn plugin tuyệt đối để trỏ về thư mục của nhóm.
- **Xung đột** (Conflict): tệp có ở cả hai bên nhưng nội dung khác nhau. Bạn chọn cho từng tệp: `keep group`, `use mine`, thêm `merge JSON` với tệp `.json` (gộp sâu, giá trị của nhóm thắng khi hai bên khác nhau) hoặc `merge by line` với `history.jsonl`. Máy chủ MCP có định nghĩa khác nhau cũng là xung đột, với lựa chọn `keep group` hoặc `use mine`. Lựa chọn đứng đầu là mặc định khi bạn nhấn Enter; `--yes` luôn giữ bản của nhóm.

Danh sách chọn này cùng loại với danh sách `ccam add` dùng; ccam đánh dấu các mục còn thiếu bằng cách kiểm tra các đường dẫn và danh sách máy chủ MCP.

### Thông tin đăng nhập máy chủ MCP

Máy chủ MCP đăng nhập bằng OAuth giữ token trong tệp đăng nhập, `.credentials.json`, dưới khóa `mcpOAuth`, chứ không phải trong danh sách máy chủ. ccam không sao chép các token này. Thông tin đăng nhập bị sao chép giữ cùng refresh token với bản gốc, và máy chủ đổi token đó ở lần gia hạn đầu tiên: khi ấy mọi nơi khác đang giữ token, kể cả `~/.claude` nguồn, đều bị đăng xuất khỏi máy chủ đó. Vì vậy, với mỗi máy chủ được sao chép mà nguồn đã đăng nhập, dòng `sign-ins` của kế hoạch liệt kê các tài khoản trong nhóm cần tự đăng nhập bằng `/mcp`, và phần tóm tắt nhắc lại danh sách này. Mục không có token thì không phải là thông tin đăng nhập nên không được liệt kê; tài khoản đã tự đăng nhập rồi, hay máy chủ mà nhóm giữ định nghĩa của mình, cũng không được liệt kê. ccam không ghi tệp đăng nhập nào.

## An toàn và các trường hợp đặc biệt

- ccam chỉ đọc nguồn. Không tệp nào trong đó bị di chuyển, liên kết hay thay đổi, và thông tin đăng nhập của nguồn không bao giờ bị ghi, kể cả trên macOS, nơi ccam có thể đọc thông tin này từ Chuỗi khóa (Keychain).
- Trước khi một tệp của nhóm bị thay, do `use mine`, do gộp, hoặc do thêm máy chủ MCP mới vào một `mcp.json` có sẵn, ccam lưu bản của nhóm vào `<group>/.ccam-backup/<time>/`. Tên thư mục là duy nhất cho mỗi lần chạy, nên hai lần chạy trong cùng một giây không ghi đè bản sao lưu của nhau. Phần tóm tắt in ra đường dẫn này.
- Với `--yes`, mọi xung đột đều giữ bản của nhóm, và ccam cho biết cách để tự chọn: chạy lại đúng lệnh đó mà không có `--yes`.
- Nếu không có gì thay đổi, ccam in `Nothing to copy.`; nếu mọi xung đột đều giữ bản của nhóm, ccam in `Nothing to copy: the group keeps its own copies.`
- Nếu sao chép thất bại giữa chừng, ccam dừng với `The source folder was not changed. Group files replaced so far are saved in`, theo sau là thư mục sao lưu. Chạy lại lệnh sẽ sao chép nốt những tệp chưa sao chép xong.
- Khi có nhiều nhóm dùng chung MCP, lệnh mà `ccam doctor`, `ccam ext` và `ccam mcp list` gợi ý có dạng `ccam migrate --mcp --group <a|b>`.
- Nếu không có nguồn, lệnh kết thúc với `no Claude Code folder at <path>. Give the folder to copy from: ccam migrate <folder>`.

## Liên quan

- [Dùng chung giữa các tài khoản](/features/share)
- [Kiểm tra và sửa chữa](/features/doctor)
- [Dùng nhiều tài khoản Claude Code trên một máy tính](/guides/multiple-claude-code-accounts)
- [Tìm hiểu CLAUDE_CONFIG_DIR](/guides/claude-config-dir)
