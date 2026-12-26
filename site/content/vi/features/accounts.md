---
title: "Thêm tài khoản"
description: "Thêm tài khoản Claude Code bằng ccam add, đăng nhập trên máy từ xa, đăng ký thư mục có sẵn bằng ccam import, và liệt kê, đổi tên hoặc xóa tài khoản."
updated: 2026-12-26
order: 1
translation: machine
sourceHash: "710d1d1f0a06"
---

Mỗi tài khoản ccam là một thư mục cấu hình Claude Code riêng, có thông tin đăng nhập riêng. `ccam add` tạo tài khoản và đăng nhập cho tài khoản đó, còn `ccam import` đăng ký một thư mục bạn đã có sẵn, chẳng hạn `~/.claude`. Trang này cũng hướng dẫn cách liệt kê, đổi tên và xóa tài khoản.

## Cách dùng

Với mọi lệnh nhận `<name|number>`, bạn có thể ghi tên tài khoản hoặc số thứ tự của tài khoản (slot, tức cột `#` trong `ccam list`). `ccam list` và `ccam completion` không thay đổi gì nên nhận `--dry-run`. Các lệnh thay đổi tài khoản (`add`, `login`, `logout`, `use`, `rename`, `remove` và `import`) thì từ chối tùy chọn này với thông báo `` --dry-run is not supported by `ccam add`; nothing was changed `` (kèm tên lệnh tương ứng).

### Thêm tài khoản

```sh
ccam add
```

Chạy `ccam add` trong terminal mà không kèm tùy chọn nào sẽ mở trình hướng dẫn, gồm các bước sau:

1. tên tài khoản, nếu bạn chưa ghi tên;
2. cách tài khoản đăng nhập: đăng nhập Claude ngay, dùng API key, hoặc đăng nhập Claude sau;
3. các nhóm sẽ tham gia, trong đó `default` đã được chọn sẵn (nếu chưa có nhóm nào, trình hướng dẫn cho biết nhóm `default` sẽ dùng chung những gì);
4. `Create a shortcut command for work? [y/N]`;
5. bản tóm tắt để bạn xác nhận.

`Esc` quay lại bước trước. Sau bản tóm tắt, ccam tạo tài khoản. Nếu bạn chọn đăng nhập Claude ngay, ccam khởi động `claude auth login` để mở trang đăng nhập trong trình duyệt.

```sh
ccam add work --shortcut ccwork
ccam add side --no-login --group default --group team
```

Chỉ cần có một trong các tùy chọn `--group`, `--no-group`, `--shortcut` hoặc `--no-login`, hoặc chạy không có terminal (chẳng hạn từ một pipe), là trình hướng dẫn được bỏ qua; khi đó bắt buộc phải có tên. ccam xử lý từng tùy chọn như sau:

- `--shortcut <command>`: ccam kiểm tra tên lệnh theo [quy tắc đặt lệnh tắt](/features/shortcuts) trước khi tạo bất cứ thứ gì, và tạo lệnh trong `~/.local/bin` ở bước cuối cùng. Không có tùy chọn này thì ccam không tạo lệnh tắt nào.
- `--group <group>`: tài khoản tham gia nhóm này thay vì `default`. Lặp lại tùy chọn để tham gia nhiều nhóm. ccam tự tạo `default` khi nhóm này chưa có, nhưng từ chối mọi nhóm khác chưa tồn tại và gợi ý dùng `ccam group add`.
- `--no-group`: tài khoản không tham gia nhóm nào và không dùng chung gì.
- `--no-login`: ccam tạo tài khoản mà không đăng nhập. Bạn đăng nhập sau bằng `ccam login <name>`.
- `--api --key-from <source>`: tài khoản dùng API key thay cho đăng nhập Claude ([Tài khoản API key](/features/api)).

Tên tài khoản dài từ 1 đến 32 ký tự, gồm `a-z`, `0-9`, `-` và `_`, và phải bắt đầu bằng chữ cái hoặc chữ số. Tên không được chỉ gồm chữ số, vì `ccam 2` nghĩa là tài khoản có số thứ tự 2. Tên cũng không được trùng với lệnh của ccam (`add`, `list`, `ls`, `run`, `use`, `next`, `usage`, `u`, `share`, `mcp`, `login`, `logout`, `rename`, `remove`, `rm`, `import`, `migrate`, `doctor`, `shims`, `shortcut`, `completion`, `help`, `version`, `statusline`, `update`, `uninstall`, `folder`, `pick`, `ext`, `group`, `groups`, `hook`, `agent`, `agents`, `attach`, `ccusage`), nhờ vậy `ccam <name>` luôn chỉ có một nghĩa.

Tài khoản đầu tiên bạn thêm sẽ trở thành tài khoản mặc định. Nếu không có `--group`, tài khoản mới tham gia nhóm `default`. Tài khoản đầu tiên tạo ra nhóm này để dùng chung máy chủ MCP, cài đặt, `CLAUDE.md` và tiện ích mở rộng; xem [dùng chung giữa các tài khoản](/features/share). Trên Windows, chỉ có thể liên kết tệp khi bật Developer Mode. Khi chưa bật, tài khoản đầu tiên tạo `default` chỉ với `mcp` và `extensions` rồi báo cho bạn (`Note: files can be linked on Windows only in Developer Mode (Settings > System > For developers), so group default shares only mcp, extensions. …`), và ccam từ chối `--group` với nhóm dùng chung mục settings, memory hoặc history.

### Đăng nhập trên máy từ xa

Qua SSH, phần việc trên trình duyệt của `claude auth login` có thể không hoạt động. Claude Code chờ kết quả đăng nhập trên một máy chủ callback ở máy từ xa (`http://localhost:<port>/callback`), nhưng trình duyệt hoàn tất việc đăng nhập lại chạy trên máy tính của bạn. Ở đó, địa chỉ này không dẫn tới đâu cả và trình duyệt báo lỗi như `ERR_CONNECTION_REFUSED`. Tuy vậy, địa chỉ vẫn chứa mã dùng một lần, nên ccam có thể chuyển mã này đến đúng chỗ:

<!-- motion:accounts-relay -->

ccam không giao terminal của bạn cho Claude Code. Thay vào đó, ccam nối đầu vào chuẩn của Claude Code với một pipe và chép từng dòng bạn gõ vào pipe đó, nên mã bạn dán ở lời nhắc `Paste code here` của Claude Code vẫn đến nơi. Khi một dòng là địa chỉ callback, ccam chỉ chấp nhận nếu host là `localhost`, `127.0.0.1` hoặc `[::1]`, có ghi cổng, đường dẫn là `/callback` và có đủ cả `code` lẫn `state`; có thể bỏ phần `http://`. Sau đó, ccam gửi yêu cầu tới địa chỉ này ngay trên máy từ xa, chờ tối đa 10 giây và không đi theo chuyển hướng, đúng như trình duyệt lẽ ra sẽ làm. Yêu cầu đến được máy chủ callback của `claude auth login` đang chờ (đường nét đứt trong sơ đồ). Claude Code nhận mã và lưu thông tin đăng nhập, trên Linux là vào `.credentials.json` trong thư mục tài khoản. Dòng bạn dán vào không bao giờ khiến ccam kết nối tới host nào khác.

Trước khi bắt đầu đăng nhập, ccam in ra:

```text
On a remote machine? If your browser ends up on an http://localhost:…/callback page that does not load, paste that address here.
```

Khi thành công, ccam in `→ Passed the sign-in to Claude Code on this machine.`

Trong lúc chờ bạn nhập trên terminal, ccam tắt chế độ echo và chế độ dòng của terminal, rồi hiện một dấu `*` cho mỗi ký tự bạn gõ, nên mã hoặc địa chỉ callback bạn dán vào không hiện lên màn hình. ccam tự xử lý việc sửa dòng: `Enter` gửi dòng, `Backspace` xóa một ký tự, và `Ctrl+D` trên dòng trống kết thúc việc nhập. ccam khôi phục terminal khi đăng nhập kết thúc, và cả khi nhận `Ctrl+C`, `SIGTERM` hoặc `SIGHUP`; các tín hiệu này vẫn kết thúc ccam như bình thường. Khi đầu vào chuẩn và đầu ra lỗi chuẩn không phải terminal, ccam chép các dòng nguyên như khi nhận được.

### Đăng ký thư mục có sẵn

```sh
ccam import
ccam import ~/.claude-ops --name ops
```

`ccam import` đăng ký một thư mục ngay tại chỗ, dưới dạng `dir` trong `config.toml`, thay vì tạo thư mục mới. Lệnh này không bao giờ di chuyển hay sao chép thư mục: refresh token bị sao chép sẽ khiến các bản sao đăng xuất lẫn nhau.

Khi không có đối số thư mục, lệnh này tìm các thư mục `~/.claude` và `~/.claude-*` chưa được đăng ký rồi hỏi bạn về từng thư mục; `-y` hoặc `--yes` nhập mọi thư mục tìm thấy mà không hỏi. Tên tài khoản lấy theo tên thư mục (`~/.claude` thành `main`, `~/.claude-work` thành `work`, `~/.claude-2` thành `acct2`). Nếu ccam không suy ra được tên, hoặc tên đã có tài khoản dùng, ccam liệt kê thư mục đó kèm lệnh `--name` cần chạy. Thư mục nào nhập không thành công sẽ được báo là `Skipped <path>: <reason>`, còn các thư mục khác vẫn được nhập.

`ccam import ~/.claude-ops --name ops` chỉ đăng ký thư mục đó, với tên `ops`; không có `--name` thì tên lấy theo thư mục như trên. `--name` chỉ dùng được khi có thư mục, nên `ccam import --name ops` bị từ chối với thông báo `--name needs a folder: ccam import <folder> --name ops`.

ccam hỏi hết các câu hỏi trước, sau đó mới tải lại `config.toml` và đăng ký các thư mục, nên những thay đổi mà các lệnh ccam khác lưu trong lúc đó vẫn được giữ. Các dòng `✓` chỉ hiện sau khi lưu.

Khi không có `CLAUDE_CONFIG_DIR`, Claude Code giữ `.claude.json` trong thư mục home, bên cạnh `~/.claude`. Vì vậy, khi bạn nhập `~/.claude` mà thư mục này chưa có `.claude.json` riêng, ccam tạo liên kết `~/.claude/.claude.json` trỏ tới `~/.claude.json`. Nhờ đó, lệnh `claude` thông thường và `ccam main` thấy cùng một tài khoản.

Nếu `~/.claude` đã có `.claude.json` riêng bên cạnh `~/.claude.json`, ccam để nguyên cả hai và báo cho bạn. Khi đó, `ccam main` dùng tệp bên trong còn `claude` thông thường dùng tệp bên ngoài, nên thông tin đăng nhập và máy chủ MCP của hai bên tách rời nhau. Để chỉ giữ một tệp, hãy thay tệp bên trong bằng một liên kết ([doctor](/features/doctor) cũng báo trường hợp này).

Khi thư mục giữ cùng thông tin đăng nhập với một tài khoản đã đăng ký (tức là thư mục được sao chép), ccam báo cho bạn: bên nào gia hạn thông tin đăng nhập trước sẽ làm bên kia bị đăng xuất, vì vậy hãy chạy `ccam login <name>` trước khi dùng.

Tài khoản được nhập không thuộc nhóm nào cho đến khi bạn thêm vào một nhóm (`ccam group join <group> <name>`), và ccam không tạo lệnh tắt cho các tài khoản này.

### Liệt kê tài khoản và chọn tài khoản mặc định

```sh
ccam list
ccam list --json
ccam use 2
```

`ccam list` (hoặc `ccam ls`) hiển thị số thứ tự, tên, lệnh tắt, email, các nhóm và lần dùng gần nhất, với dấu `*` trước tài khoản mặc định. Email là email mà thư mục đang đăng nhập (lấy từ `.claude.json` của thư mục); khi email này khác email ccam đã ghi lại, email đã ghi hiện phía sau dưới dạng `(was …)`:

```console
$ ccam list
   #  Name      Shortcut  Email             Groups        Last used
*  1  work      ccwork    user@example.com  default team  -
   2  personal  -         me@side.dev       default       -
```

```console
$ ccam list
   #  Name      Shortcut  Email                                     Groups   Last used
*  1  work      ccwork    other@company.com (was work@example.com)  default  2m ago
```

Khi các tài khoản thuộc nhiều hơn một tổ chức, `ccam list` thêm cột `Organization` (gói cá nhân hiện là `personal`).

`ccam list --json` in danh sách tài khoản dưới dạng JSON để dùng trong script. Mỗi tài khoản là một đối tượng gồm `slot`, `shortcut`, `name`, `email` (email của thông tin đăng nhập hiện tại, như trong bảng), `default`, `dir`, `last_used` (không có nếu tài khoản chưa từng được khởi động), `groups`, `share`, `plan` và `org`. `share` cho biết mỗi mục (`mcp`, `settings`, `memory`, `extensions`, `history`) lấy từ nhóm nào, hoặc là `"local"`.

`ccam use 2` đặt tài khoản có số thứ tự 2 làm tài khoản mặc định, tức là tài khoản được khởi động khi bạn không ghi tên tài khoản và [thư mục](/features/folder) hiện tại chưa được gán tài khoản nào. Lệnh này chỉ thay đổi `default` trong `config.toml` và không nhận tùy chọn nào.

### Đăng nhập lại và đăng xuất

```sh
ccam login work
ccam login --expired
```

`ccam login work` đăng nhập lại tài khoản `work` đã có, giống như `ccam add` ([Cách hoạt động](#how-it-works), bước 5 và 6). Claude Code chỉ dùng email làm gợi ý cho trang đăng nhập, nên bạn có thể đăng nhập vào một tài khoản Claude khác với trước đây. ccam so sánh thông tin đăng nhập mới với `[profile.login]` và báo cho bạn khi hai bên khác nhau (`ccam: this login is other@company.com, but work was dev@company.com before.`). ccam giữ thông tin đăng nhập mới và cho biết cách hoàn tác: ``To undo it, run `ccam login work` again and sign in as dev@company.com.``

Đăng nhập vào một tài khoản Claude khác cũng xóa [bản ghi giới hạn](/features/usage#the-limit-record) của tài khoản, vì các giới hạn đó thuộc về tài khoản Claude cũ. Khi một tài khoản ccam khác đang đăng nhập vào cùng tài khoản Claude, ccam cảnh báo rằng hai tài khoản dùng chung giới hạn sử dụng.

`ccam login --expired` lần lượt đăng nhập mọi tài khoản chưa từng đăng nhập hoặc có thông tin đăng nhập đã hết hạn, tức là refresh token đã hết hạn, hoặc Claude Code đã xóa thông tin đăng nhập sau khi máy chủ từ chối. Trước khi mở trình duyệt lần đầu, lệnh này kiểm tra xem có lưu được `config.toml` hay không. `--expired` là tùy chọn duy nhất của `ccam login`.

```sh
ccam logout side
```

`ccam logout side` chạy `claude auth logout` trong tài khoản và xóa email đã lưu; bản ghi đăng nhập vẫn được giữ để đối chiếu với lần đăng nhập sau. Claude Code thu hồi thông tin đăng nhập và xóa những gì đã lưu cho tài khoản, kể cả thông tin đăng nhập máy chủ MCP. Vì vậy, ccam cảnh báo và hỏi bạn trước trong các trường hợp sau:

- tài khoản có lưu thông tin đăng nhập máy chủ MCP;
- tài khoản đang chạy (các phiên của tài khoản cũng bị đăng xuất);
- thư mục của một tài khoản khác giữ cùng thông tin đăng nhập (thư mục được sao chép); đăng xuất sẽ thu hồi luôn thông tin đó.

Ví dụ:

```console
$ ccam logout side
Logging out also removes side's MCP server sign-ins (linear); sign in to them again with /mcp.
Log out side? [y/N]
```

`-y` hoặc `--yes` đăng xuất mà không hỏi. Nếu chỉ muốn đăng nhập bằng một tài khoản Claude khác, chạy `ccam login <name>` là đủ, và lệnh này giữ lại thông tin đăng nhập máy chủ MCP.

### Đổi tên và xóa tài khoản

```sh
ccam rename side personal
ccam remove personal
```

`ccam rename side personal` đổi tên tài khoản `side` thành `personal`. Thư mục, trạng thái ccam lưu theo tên tài khoản và các ghi chú phiên đều chuyển sang tên mới. Nếu là tài khoản mặc định, tài khoản vẫn giữ vai trò đó, còn lệnh tắt vẫn giữ tên riêng và vẫn chạy được. Lệnh này không nhận tùy chọn nào.

`ccam remove personal` hỏi bạn trước. Sau đó, lệnh này đăng xuất tài khoản (nếu thư mục do ccam tạo), chuyển thư mục vào thùng rác trong `~/.local/share/ccam/trash/` và xóa lệnh tắt của tài khoản. `-y` hoặc `--yes` xóa mà không hỏi. Tài khoản đăng ký bằng `ccam import` thì vẫn giữ thư mục và thông tin đăng nhập ([An toàn và các trường hợp đặc biệt](#safety-and-edge-cases)).

Cả hai lệnh đều từ chối khi Claude Code đang chạy bằng tài khoản đó. Phần [Đổi tên và xóa](#rename-and-remove) liệt kê những gì được chuyển, theo thứ tự nào, và khi nào thư mục giữ tên cũ.

### Tự động hoàn thành lệnh trong shell

```sh
ccam completion zsh > "${fpath[1]}/_ccam"
```

`ccam completion zsh` in ra script tự động hoàn thành cho zsh, và script này hoàn thành được cả tên tài khoản. Ví dụ trên lưu script vào thư mục đầu tiên trong `fpath` của zsh. `bash`, `fish` và `powershell` cũng dùng như vậy; shell khác sẽ báo lỗi `only bash, zsh, fish and powershell are supported`.

## Cách hoạt động

Khi thêm một tài khoản, ccam lần lượt tạo thư mục, tham gia các nhóm, lưu cấu hình, đăng nhập rồi tạo lệnh tắt. Khi bạn chạy `ccam add work --shortcut ccwork`, ccam làm các bước sau:

<!-- motion:accounts-add -->

1. ccam kiểm tra tên và lệnh tắt trước khi tạo bất cứ thứ gì.
2. ccam tạo `~/.local/share/ccam/profiles/work/` với quyền `0700` và gán cho tài khoản số thứ tự nhỏ nhất còn trống, nên số của tài khoản đã xóa sẽ được dùng lại. Tài khoản đầu tiên trở thành tài khoản mặc định.
3. Tài khoản tham gia các nhóm của mình (`default`, trừ khi `--group` hoặc `--no-group` chỉ định khác; tài khoản đầu tiên tạo ra `default`), và ccam liên kết thư mục mới (vẫn còn trống) vào các nhóm đó, ví dụ `settings.json` trỏ tới `groups/default/settings.json`. Nếu bước này thất bại, ccam xóa thư mục mới, vì thư mục còn sót lại sẽ chặn mọi lần thử lại với lỗi `folder already exists`.
4. ccam lưu tài khoản vào `~/.config/ccam/config.toml` qua một tệp tạm, `fsync` rồi `rename`, nên dù có sự cố, cấu hình cũng không bao giờ bị ghi dở.
5. ccam khởi động `claude auth login` với `CLAUDE_CONFIG_DIR` trỏ tới thư mục tài khoản, kèm `--email` là email gần nhất của tài khoản để trang đăng nhập được điền sẵn. Nếu đăng nhập thất bại, tài khoản vẫn được giữ; ccam in lỗi và nhắc bạn chạy `ccam login work` sau.
6. ccam đọc `oauthAccount` từ `profiles/work/.claude.json`: email, ID tài khoản và ID tổ chức, tên tổ chức và gói (`claude_max`, `claude_team` …). Tệp này có thể nặng vài megabyte, nên ccam chỉ quét tìm đúng khóa đó thay vì phân tích cả tệp. ccam lưu các thông tin này vào `[profile.login]` trong `config.toml`.
7. ccam tạo liên kết `~/.local/bin/ccwork` tới tệp thực thi ccam (khi khởi động, tệp thực thi này tra `argv[0]` trong `config.toml`), rồi ghi liên kết vào `~/.local/state/ccam/shortcuts.json`. Nếu không tạo được liên kết, tài khoản vẫn được thêm; ccam cho biết lý do (`Could not create shortcuts: …`) và bản tóm tắt hiện `shortcut: ccwork (not created; see above)`.

Đăng nhập có thể mất vài phút, và trong lúc đó một tiến trình ccam khác có thể lưu cấu hình. Vì vậy, các lệnh phải chờ sẽ tải lại `config.toml`, áp dụng đúng một thay đổi của mình (ở đây là email) rồi mới lưu. Cũng vì lý do này, `ccam remove` tải lại cấu hình sau khi hỏi bạn.

### Đổi tên và xóa

`ccam rename` và `ccam remove` tác động lên thư mục của tài khoản và lên những gì ccam lưu ở nơi khác theo tên tài khoản, gồm:

- `~/.local/state/ccam/last-used/<name>`;
- `~/.local/state/ccam/mcp/<name>`;
- bộ nhớ đệm mức sử dụng `~/.local/state/ccam/usage/<name>.json` và `<name>.statusline.json`;
- bản ghi giới hạn `<name>.limit.json`;
- các ghi chú phiên trong `~/.local/state/ccam/handoff/<name>/`.

`ccam remove work` xử lý chúng theo thứ tự sau:

<!-- motion:accounts-remove -->

1. Trước tiên, `ccam remove` từ chối nếu tài khoản đang chạy, sau đó mới hỏi bạn, rồi kiểm tra lại sau khi bạn trả lời (để phát hiện phiên được khởi động trong lúc câu hỏi còn mở).
2. Trước khi thay đổi bất cứ thứ gì, lệnh này kiểm tra xem có lưu được `config.toml` không.
3. Nếu tài khoản dùng chung tiện ích mở rộng, ccam ghi lại `installed_plugins.json` và `known_marketplaces.json` của nhóm, vì Claude Code lưu đường dẫn plugin tuyệt đối, có thể đi qua thư mục của tài khoản này.
4. Tiếp theo, ccam đăng xuất tài khoản được quản lý (tài khoản có thư mục do ccam tạo, khác với tài khoản đăng ký bằng `ccam import`): `claude auth logout` chạy trong thư mục của tài khoản. Nhờ vậy, thùng rác không còn giữ thông tin đăng nhập nào dùng được, và trên macOS cũng không còn mục Chuỗi khóa (Keychain) nào mang tên thư mục để một tài khoản cùng tên tạo sau này kế thừa. ccam bỏ qua bước này với tài khoản API key, và khi thư mục của một tài khoản khác giữ cùng thông tin đăng nhập, vì đăng xuất sẽ thu hồi cả thông tin đó. Nếu đăng xuất thất bại, ccam báo lỗi và vẫn tiếp tục xóa.
5. ccam chuyển thư mục vào `~/.local/share/ccam/trash/<name>-<time>/`, gỡ tài khoản khỏi `config.toml`, xóa các đường dẫn kể trên để tài khoản cùng tên tạo sau này không kế thừa chúng, và gỡ liên kết lệnh tắt: `✓ side removed (folder moved to /home/you/.local/share/ccam/trash/side-20261023-212306; logged out first)`.

Nếu cuối cùng vẫn không lưu được `config.toml`, ccam đưa thư mục trở lại từ thùng rác. Muốn khôi phục một tài khoản đã xóa, hãy chuyển thư mục từ thùng rác về chỗ cũ rồi đăng nhập lại.

`ccam rename` đổi tên thư mục và sửa các đường dẫn plugin trong `plugins/` của thư mục, từ thư mục cũ sang thư mục mới. Lệnh này chuyển các đường dẫn kể trên sang tên mới, giữ tài khoản làm mặc định nếu trước đó là mặc định, và cập nhật các ghi chú phiên để `ccam next --continue` vẫn tìm thấy chúng. Lệnh tắt giữ nguyên tên. Nếu sửa đường dẫn plugin thất bại, hoặc không lưu được `config.toml`, ccam đổi thư mục về tên cũ.

Trên macOS, và trên Windows khi Claude Code lưu thông tin đăng nhập trong Credential Manager, bản thân thư mục vẫn giữ tên cũ. Lý do là thông tin đăng nhập của tài khoản và của các máy chủ MCP được lưu theo đường dẫn thư mục, nên dời thư mục đi sẽ làm tài khoản bị đăng xuất. Khi đó, cấu hình ghi thư mục dưới dạng `folder` bên cạnh tên mới, và ccam báo `its folder stays …: the macOS Keychain keeps the login under the folder's path`.

## An toàn và các trường hợp đặc biệt

- `ccam rename` và `ccam remove` từ chối khi tài khoản đang chạy, với thông báo ``work is running; quit its Claude Code sessions first (`ccam agents` lists them, `ccam work stop <id>` ends a background one)``, vì phiên đang chạy vẫn ghi vào thư mục. Lần kiểm tra này áp dụng cho mọi phiên Claude Code, dù khởi động theo cách nào: qua ccam, bằng `claude` thông thường, từ IDE, kể cả phiên chạy nền và daemon của các phiên đó.
- `ccam rename`, `ccam remove` và `ccam logout` từ chối khi một tiến trình ccam khác đang gia hạn hoặc thay đổi thông tin đăng nhập đó: ``another ccam process is using the login of work right now (a refresh, rename, remove or logout); try again in a moment``.
- Khi một tiến trình ccam khác đang thay đổi nhóm, `ccam rename` và `ccam remove` từ chối với thông báo `another ccam process is changing the groups right now; try again when it is done`; nếu lần thay đổi nhóm trước dừng giữa chừng, thông báo là ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.
- Với tài khoản được nhập, `ccam remove` giữ lại thư mục và thông tin đăng nhập để lệnh `claude` thông thường vẫn dùng được. Nếu tài khoản thuộc nhóm nào, trước tiên tài khoản rời nhóm như khi chạy `ccam group leave`: mỗi mục dùng chung trở thành một bản sao của bản trong nhóm, nằm ngay trong thư mục, và các máy chủ MCP của nhóm được đưa vào `.claude.json` của thư mục. Sau đó, tài khoản được hủy đăng ký: `✓ main unregistered (folder ... left in place; it left its groups with a copy of what they share)`. Các bản sao lưu `.claude.json` do ccam tạo được chuyển vào `<folder>/.ccam-backup/mcp-<time>`; nếu không chuyển được, chúng ở lại `~/.local/state/ccam/mcp/<name>/backups` và thông báo sẽ nói rõ. `~/.claude` của bạn không bị chuyển vào thùng rác.
- Hai tài khoản không thể dùng chung một thư mục: `config.toml` ghi cùng một thư mục hai lần sẽ không tải được.
- `ccam add` từ chối tên mà thư mục tương ứng đã có trong `profiles/`, và gợi ý dùng `ccam import`. Trên macOS, lệnh này cũng dừng lại khi Chuỗi khóa vẫn còn giữ thông tin đăng nhập của tài khoản hoặc của máy chủ MCP cho đường dẫn của thư mục mới, do một phiên bản ccam cũ để lại, và nêu lệnh `security delete-generic-password` để xóa chúng. Nếu không lưu được `config.toml`, ccam xóa lại thư mục mới.
- `ccam import` từ chối thư mục đã được đăng ký, đường dẫn không phải thư mục, và tên đã có tài khoản dùng. ccam cũng cảnh báo khi thư mục là bản sao của `~/.claude` (cùng thông tin đăng nhập), kể cả khi bản thân `~/.claude` chưa được đăng ký.
- Nếu tài khoản đang chạy, `ccam logout` hỏi bạn trước; `ccam login` thì không kiểm tra.
- Nếu phần chuyển tiếp đăng nhập không tới được Claude Code, chẳng hạn khi đăng nhập đã kết thúc, ccam in `ccam: could not pass the sign-in to Claude Code:` kèm lý do. Lỗi HTTP thường có nghĩa là mã đã hết hạn; hãy bắt đầu đăng nhập lại.

## Liên quan

- [Thiết lập ban đầu](/docs/quick-start)
- [Đổi tài khoản](/features/launch)
- [Lệnh tắt](/features/shortcuts)
- [Dùng chung giữa các tài khoản](/features/share)
- [Tài khoản API key](/features/api)
