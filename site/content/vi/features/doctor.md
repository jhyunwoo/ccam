---
title: "Kiểm tra và sửa chữa"
description: "ccam doctor kiểm tra liên kết dùng chung, quyền tệp, thông tin đăng nhập và phiên bản Claude Code; ccam doctor --fix sửa những gì sửa được an toàn."
updated: 2026-11-29
order: 17
translation: machine
sourceHash: "15b1b632c81d"
---

`ccam doctor` kiểm tra bản cài đặt ccam của bạn: tệp thực thi Claude Code, thư mục, thông tin đăng nhập và liên kết dùng chung của từng tài khoản, các máy chủ MCP dùng chung, endpoint mức sử dụng và các lệnh tắt. `ccam doctor --fix` sửa những gì sửa được mà không làm mất dữ liệu, và trước khi thay tệp nào thì chuyển tệp đó vào thư mục sao lưu. Hãy chạy lệnh này khi `ccam <name>` dừng lại vì vấn đề liên kết dùng chung, sau khi bạn tự tay khôi phục tệp, hoặc sau khi cập nhật Claude Code.

## Cách dùng

### Kiểm tra mọi thứ

```sh
ccam doctor
```

`ccam doctor` chạy mọi mục kiểm tra mà không thay đổi gì, và không nhận đối số nào. Dòng đầu tiên đánh dấu tất cả tài khoản cùng lúc, nên bạn biết vấn đề nằm ở đâu trước khi đọc tiếp. Bên dưới, mỗi tài khoản có một hộp; các kết quả không thuộc tài khoản nào (Claude Code, biến môi trường, plugin, máy chủ MCP, lệnh tắt, quy tắc thư mục, nhóm và cài đặt, `auto_switch`) nằm trong hộp `General`. Tiêu đề hộp cho biết ký hiệu nghiêm trọng nhất và số vấn đề của tài khoản. Mỗi hàng trong hộp là một mục đã kiểm tra, kèm một ký hiệu: `✔` ổn, `ℹ` thông tin, `⚠` cảnh báo, `✘` lỗi. Các hàng luôn bắt đầu bằng `Folder`, `Login` và `Share links` theo đúng thứ tự đó, rồi mới đến các mục khác. Thư mục không có vấn đề gì hiện `✔ Folder  OK`.

```console
$ ccam doctor
 ⚠ General   ✘ personal   ⚠ work

 ╭─ ⚠ General · 1 problem ───────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp              │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

`ccam doctor --fix` repairs what it can.
```

Khi in ra terminal, các hộp vừa khít chiều rộng cửa sổ, thông báo dài được ngắt dòng và ccam dùng màu của chính terminal (`NO_COLOR` tắt màu). Hộp không bao giờ hẹp hơn 29 cột, nên trên terminal hẹp cũng không có từ nào bị cắt đôi. Khi đầu ra được chuyển vào pipe hoặc tệp, ccam không tô màu, không ngắt dòng và không cắt bớt thông báo nào, nên `ccam doctor | grep settings.json` tìm được trọn dòng; lúc đó mọi hộp đều rộng bằng dòng dài nhất. Thẻ Health của bảng điều khiển hiển thị đúng các hộp này.

Mã thoát là `1` khi còn ít nhất một kết quả `✘` chưa được sửa, và `0` trong các trường hợp còn lại. Cảnh báo và thông tin không bao giờ làm lần chạy thất bại. Khi lần chạy thất bại mà không có `--fix`, ccam in một dòng trống rồi kết thúc bằng `` `ccam doctor --fix` repairs what it can. ``. Nếu không tải được cấu hình, lệnh cũng kết thúc với mã `1`, kèm một lỗi `ccam:`.

### Sửa những gì có thể sửa an toàn

```sh
ccam doctor --fix
```

`--fix` chạy cùng các mục kiểm tra, rồi sửa những gì sửa được mà không làm mất dữ liệu: tệp nào cần thay đều được chuyển vào thư mục sao lưu trước, và từng cách sửa được liệt kê trong phần [Cách hoạt động](#how-it-works). Kết quả nào đã sửa xong thì kết thúc bằng `→ fixed` và không còn tính là vấn đề:

```console
$ ccam doctor --fix
 ✔ General   ✔ personal   ⚠ work

 ╭─ ✔ General ───────────────────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp → fixed      │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✔ personal ──────────────────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700) → fixed        │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600) →   │
 │                fixed                                                      │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link → fixed     │
 │ ℹ              settings.json differed from the group's copy, which it now │
 │                uses; this account's copy is in                            │
 │                /home/me/.local/share/ccam/profiles/personal/.ccam-        │
 │                backup/20261023-212553/settings.json                       │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯
```

### Xem trước một lần sửa

```sh
ccam --dry-run doctor --fix
```

Với `--dry-run`, ccam chạy mọi mục kiểm tra nhưng không sửa gì, kể cả khi có `--fix`. Lệnh in các kết quả của `ccam doctor`, kèm theo những gì `--fix` sẽ cất vào bản sao lưu:

```text
ℹ settings.json differs from the group's copy: --fix would use the group's, and move this account's copy to /home/me/.local/share/ccam/profiles/personal/.ccam-backup/20261023-212543/settings.json
```

## Cách hoạt động

Các mục kiểm tra chạy theo một thứ tự cố định, và kết quả hiện trong các hộp, mỗi tài khoản một hộp. ccam đọc `~/.config/ccam/config.toml` rồi chạy các mục kiểm tra. Mỗi kết quả ghi rõ thuộc tài khoản nào và đã kiểm tra mục nào, rồi ccam gom các kết quả vào từng hộp. Lần chạy thử không bao giờ sửa gì, kể cả khi có `--fix`.

<!-- motion:doctor-checks -->

Khối ở giữa chạy một lần cho mỗi tài khoản. Dưới đây là các mục kiểm tra và việc `--fix` làm ở từng mục:

1. **Phiên bản Claude Code**. Tìm tệp thực thi `claude` theo đúng cách ccam tìm khi khởi động, rồi chạy `claude --version`. Không tìm thấy tệp thực thi, `claude_bin` không phải tệp chạy được, hoặc `--version` thất bại đều là lỗi. ccam không tự sửa mục này.
2. **Thông tin đăng nhập trong biến môi trường**. Cảnh báo khi môi trường có `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` hoặc `ANTHROPIC_AUTH_TOKEN`: mọi tài khoản khởi động từ shell đó đều kế thừa biến này, và Claude Code ưu tiên dùng biến đó thay vì thông tin đăng nhập của chính tài khoản. ccam không tự sửa mục này; bạn cần gỡ biến đó khỏi môi trường.
3. **Thư mục**. Thiếu thư mục tài khoản là lỗi, và các mục kiểm tra còn lại của tài khoản đó dừng tại đây. Quyền có bật bất kỳ bit group hoặc other nào là cảnh báo; `--fix` chạy `chmod 0700`. Thư mục `~/.claude` đã nhập mà có `.claude.json` riêng bên cạnh `~/.claude.json` thì được báo dưới dạng thông tin: khi đó `ccam main` và `claude` thông thường giữ thông tin đăng nhập và máy chủ MCP tách biệt nhau. Windows không có bit quyền, nên ở đó ccam bỏ qua mục này và mục kiểm tra `0600` bên dưới; thư mục nằm trong hồ sơ người dùng của bạn được bảo vệ bằng danh sách kiểm soát truy cập.
4. **Tệp đăng nhập**. ccam kiểm tra `.credentials.json` bằng `lstat`. Nếu tệp này là liên kết tượng trưng thì đó là lỗi, vì mỗi tài khoản phải có token riêng; ccam không sửa lỗi này. Quyền khác `0600` là cảnh báo; `--fix` chạy `chmod 0600`.

   Sau đó ccam đọc thông tin đăng nhập; trên macOS, ccam đọc Chuỗi khóa (Keychain) trước. Chưa có thông tin đăng nhập, hoặc tệp đăng nhập không chứa thông tin đăng nhập nào, là cảnh báo kèm gợi ý chạy `ccam login <name>`. Refresh token hết hạn, hoặc thông tin đăng nhập mà Claude Code đã xóa sau khi máy chủ từ chối, là lỗi `` login expired → `ccam login <name>` ``; còn access token hết hạn chỉ là thông tin, vì Claude Code gia hạn token ở lần khởi động tiếp theo. Thông tin đăng nhập lưu trong Credential Manager của Windows cũng chỉ được báo dưới dạng thông tin, vì ccam không đọc được nơi này. Với thông tin đăng nhập hợp lệ, ccam hiện email mà thư mục đang đăng nhập, kèm gói đăng ký (`login valid (dev@company.com, Claude Team · Acme)`). ccam không tự sửa trường hợp nào ở trên; `ccam login --expired` đăng nhập lại mọi tài khoản cần đăng nhập.
5. **Liên kết dùng chung**. Với từng đường dẫn mà các mục có thể dùng chung, ccam đối chiếu với các nhóm của tài khoản, chỉ bằng `lstat` và `readlink`. Mục này báo năm loại vấn đề: thiếu liên kết, liên kết trỏ sang chỗ khác, tệp thật nằm ở chỗ lẽ ra là liên kết, liên kết còn sót lại của một mục nay không còn dùng chung, và liên kết đúng nhưng thư mục nhóm mà liên kết trỏ tới đã mất (`the group folder it links to is missing (…), so Claude Code cannot save there (ccam doctor --fix makes it)`; lúc khởi động, ccam không kiểm tra trường hợp này). Thiếu liên kết và thiếu thư mục nhóm là cảnh báo, các loại còn lại là lỗi.

   Lần sao chép ngược từ nhóm về mà dừng giữa chừng cũng được báo: `--fix` đặt bản sao đầy đủ đã chuẩn bị sẵn vào đúng chỗ, nhưng nếu từ lúc đó một lần khởi động đã tạo lại đường dẫn này, ccam chỉ nêu tên thư mục đang giữ bản sao đầy đủ để bạn tự xử lý. Những đường dẫn mà phiên bản ccam mới hơn thêm vào một mục (`file-history/`, `tasks/` và `paste-cache/` cho mục lịch sử, `keybindings.json` cho mục cài đặt) chỉ là cảnh báo khi tài khoản vẫn còn bản riêng: `is not shared with the group yet (ccam doctor --fix shares it; if the group has its own copy, that one is kept and this one backed up)`. Lần khởi động không bao giờ dừng lại vì các đường dẫn này.
6. **Tệp và thư mục lạ**. Liệt kê những tên ở cấp trên cùng trong thư mục tài khoản mà ccam không biết, như một dấu hiệu cho thấy cấu trúc thư mục của Claude Code đã thay đổi. Mục này chỉ là thông tin.
7. **Đường dẫn plugin**. Các tệp đăng ký plugin (`installed_plugins.json`, `known_marketplaces.json`) lưu đường dẫn tuyệt đối. Trong `plugins/` của mỗi nhóm, đường dẫn nào đi qua thư mục của một tài khoản sẽ hỏng khi tài khoản đó bị xóa hoặc đổi tên. `--fix` ghi lại các đường dẫn này cho trỏ vào thư mục nhóm, trong một lần ghi nguyên tử vào tệp đăng ký.
8. **Máy chủ MCP**. Đọc `mcp.json` của mỗi nhóm một lần. Tệp không đọc được là lỗi; máy chủ có định nghĩa không hợp lệ là cảnh báo. Máy chủ nằm trong `~/.claude.json` của `claude` thông thường mà không tài khoản nào nạp là cảnh báo, kèm lệnh `ccam migrate --mcp` để sao chép các máy chủ đó (thêm `--group <a|b>` khi có nhiều nhóm dùng chung MCP). Máy chủ mà chỉ một tài khoản trong nhóm có thì được báo dưới dạng thông tin, kèm lệnh `ccam mcp import` để dùng chung. Tài khoản chưa đăng nhập vào những máy chủ MCP mà các tài khoản khác đã đăng nhập sẽ nhận cảnh báo nhắc đăng nhập bằng `/mcp` (ccam không bao giờ sao chép thông tin đăng nhập máy chủ MCP). ccam không tự sửa mục này.
9. **Định dạng phản hồi mức sử dụng**. Gọi endpoint mức sử dụng, không qua bộ nhớ đệm, lần lượt cho từng tài khoản cho đến khi có một tài khoản trả lời, tất cả trong thời gian chờ chung tối đa 4 giây. Với `usage_source = "claude"`, ccam hỏi Claude Code của một tài khoản thay vì gọi endpoint. Nếu phản hồi không còn đúng định dạng mà ccam đọc được, ccam cảnh báo rằng `ccam usage` sẽ chuyển sang dùng bộ nhớ đệm của dòng trạng thái; nếu không tài khoản nào trả lời, ccam chỉ ghi chú dưới dạng thông tin (`could not check the usage response format: …`). Đây là mục kiểm tra duy nhất dùng mạng.
10. **Lệnh tắt**. Chỉ chạy khi ít nhất một tài khoản có lệnh tắt. Thiếu liên kết trong `~/.local/bin` là cảnh báo; lệnh tắt do ccam tạo nhưng vẫn chạy một phiên bản ccam cũ hơn (bản đã bị thay thế hoặc di chuyển) cũng là cảnh báo (`shortcuts in <bin> that run another ccam (one replaced or moved): …`). `--fix` chỉ tạo và làm mới những liên kết do ccam tạo và đã ghi trong `~/.local/state/ccam/shortcuts.json`, không bao giờ động tới tệp khác. Cảnh báo chỉ kết thúc bằng `→ fixed` khi tạo được tất cả các liên kết đó; liên kết nào không tạo được thì kèm theo lý do. Lệnh tắt trỏ tới một bản ccam khác còn cài trên máy thì vẫn hoạt động, nên `ccam doctor` chỉ liệt kê dưới dạng thông tin; `--fix` trỏ lệnh tắt đó về tệp thực thi ccam hiện tại. Thư mục bin không nằm trong `PATH` là cảnh báo, và ccam không tự sửa.
11. **Quy tắc thư mục**. Chỉ chạy khi có mục [`ccam folder`](/features/folder). Một mục là lỗi nếu tài khoản của mục không tồn tại, và là cảnh báo nếu thư mục của mục đã không còn. ccam không tự sửa trường hợp nào, vì xóa một mục sẽ đổi tài khoản khởi động ở thư mục đó.
12. **Nhóm và cài đặt**. Các trường hợp sau là cảnh báo: thành viên nhóm không phải là tài khoản; tài khoản có tên mà về sau trở thành một lệnh của ccam (hãy khởi động bằng `ccam run <name>` hoặc đổi tên tài khoản); giá trị `theme` hoặc `usage_source` mà ccam không nhận ra; và những dòng trong `config.toml` mà ccam không đọc. Loại cuối thường là một cài đặt nằm bên dưới bảng `[[group]]`, `[[profile]]` hoặc `[[folder]]`, nên bị tính là một phần của bảng đó (`config.toml line 43: relay is read as part of the [profile.login] table above it; settings for all accounts go above the first [[group]], [[profile]] or [[folder]]`); các lệnh thay đổi cấu hình từ chối chạy cho đến khi dòng đó được sửa. ccam không tự sửa mục này.
13. **Tài khoản đang đăng nhập**. Đọc `.claude.json` của từng thư mục để biết thư mục đó đang đăng nhập bằng tài khoản nào. Thư mục nay đăng nhập vào tài khoản khác với tài khoản mà `ccam login` đã ghi lại (chẳng hạn sau khi chạy `/login` trong một phiên) là cảnh báo; với tài khoản không có bản ghi đăng nhập, như tài khoản đã nhập hoặc do phiên bản ccam cũ hơn tạo, ccam so theo email đã ghi. Thư mục đăng nhập cùng tài khoản Claude với một thư mục khác cũng là cảnh báo, vì hai thư mục này dùng chung giới hạn sử dụng. Thư mục giữ cùng token đăng nhập với một thư mục khác, tức là một bản sao thư mục (tính cả `~/.claude` của `claude` thông thường), là lỗi, vì bên nào gia hạn token trước sẽ làm bên kia bị đăng xuất; hãy chạy `ccam login <name>` để thư mục đó có token riêng. ccam không tự sửa mục này.
14. **`auto_switch`**. Chỉ chạy khi `auto_switch = true`. Một dòng thông tin trong hộp `General` giải thích `auto_switch` làm gì và dẫn tới [phần mô tả tính năng này](/features/auto-switch). Với mỗi loại gói có seat mà các tài khoản đang dùng (Claude Team, Claude Enterprise), một dòng nêu tên các tài khoản thuộc gói đó, cho biết `auto_switch` chuyển phiên giữa các seat của cùng một tổ chức, trích quy định về seat của Anthropic kèm liên kết tới trung tâm trợ giúp, rồi để bạn tự quyết định. Phiên bản Claude Code cũ hơn 2.1.214 cũng bị cảnh báo ở đó: các phiên bản này không cho hook biết tiến trình của mình (`CLAUDE_PID`), nên không phiên nào chuyển được.

    Tài khoản chưa có plugin ccam, hoặc đã tắt plugin, nhận cảnh báo trong hộp của chính tài khoản đó, kèm lệnh sửa trong Claude Code: `auto_switch is on, but work does not have the ccam plugin, so its sessions are not moved. In Claude Code as work: /plugin install ccam --marketplace jhyunwoo/ccam` (hoặc `/plugin enable ccam@ccam`). Mục này bỏ qua tài khoản API key. Trên Windows chỉ có đúng một dòng: `auto_switch is ignored on Windows; with relay = true, /ccam:switch followed by /exit still moves a conversation to another account.` ccam không tự sửa mục này.

Trước khi kiểm tra từng tài khoản, ccam báo lỗi trong hộp `General` nếu có một **lần thay đổi nhóm** dừng giữa chừng: ``the last group change stopped halfway (ccam doctor --fix finishes it; noted in ~/.local/state/ccam/group-change.json)``. `--fix` hoàn tất lần thay đổi đó theo đúng thứ tự đã lên kế hoạch, với những câu trả lời bạn đã chọn cho các xung đột. Trước khi hoàn tất, không lần thay đổi nhóm, đổi tên hay xóa tài khoản nào khác bắt đầu được, và với các tài khoản liên quan, ccam chỉ tạo những liên kết còn thiếu. Nếu không thể hoàn tất, thông báo lỗi cho biết xóa tệp đó nghĩa là bỏ luôn phần còn lại của lần thay đổi.

`ccam --dry-run doctor --fix` cho thấy thứ tự đó (`--fix finishes it in its order (b, a, c), with the answers given to its conflicts`) và những gì phần việc của từng tài khoản sẽ cất vào bản sao lưu. Lần thay đổi nhóm do một tiến trình ccam khác đang chạy ngay lúc này chỉ là thông tin, và trong lúc thay đổi đó diễn ra, `--fix` không sửa liên kết dùng chung nào (`its share links are not repaired while another ccam changes the groups; …`). Trong lúc sửa, `--fix` giữ khóa `~/.local/state/ccam/group-change.lock`, và đọc lại `config.toml` sau khi hoàn tất một lần thay đổi.

### Sửa liên kết dùng chung

Lúc khởi động, ccam tạo ngay liên kết còn thiếu, nhưng dừng lại trước bất cứ điều gì có thể làm mất dữ liệu và chỉ bạn đến đây:

```console
$ ccam work
ccam: stopped because of share link problems:
  /home/me/.local/share/ccam/profiles/work/CLAUDE.md: set to shared but is a real file, not a link
Repair them with `ccam doctor --fix`, then run again
```

Với mọi vấn đề về liên kết dùng chung, `--fix` lập lại kế hoạch dùng chung cho tài khoản, lấy thiết lập hiện tại làm cả trạng thái cũ lẫn trạng thái mới, rồi làm theo kế hoạch đó. ccam suy ra từng bước từ những gì đang có trên đĩa, nên kế hoạch giống hệt kế hoạch mà một thay đổi bằng `ccam group` tạo ra, và việc sửa tuân theo đúng các quy tắc như khi tham gia nhóm.

<!-- motion:doctor-repair -->

Trong ví dụ này, `settings.json` là một tệp thật. Vì nhóm đã có một `settings.json` khác, xung đột được giải quyết theo lựa chọn mặc định `keep group`, nên bản của nhóm được giữ lại. Tệp của tài khoản được chuyển vào `.ccam-backup/<time>/settings.json` trong thư mục tài khoản, rồi ccam liên kết đường dẫn đó tới nhóm. `--fix` báo lại như sau: `settings.json differed from the group's copy, which it now uses; this account's copy is in …`. Các trường hợp khác:

- Nếu nhóm chưa có bản nào, tệp của tài khoản được chuyển vào nhóm và trở thành nội dung đầu tiên của nhóm.
- Với thư mục, những tệp nhóm chưa có được chuyển vào nhóm. Tệp giống hệt bản của nhóm thì bị xóa, còn tệp khác bản của nhóm được đưa vào bản sao lưu và nêu tên trong một ghi chú (`projects: 1 file differs from the group's copy (-w/memory/MEMORY.md); the group's is kept, the account's stays in …`).
- Thư mục nhóm còn thiếu được tạo trước tiên.
- Với `history.jsonl`, mặc định là `merge by line`: các dòng của nhóm trước, rồi đến các dòng mới của bạn. Bản trước đó của nhóm được lưu trong `.ccam-backup/<time>/group/`.
- Liên kết tới nhóm khác được thay thế. Liên kết tới một thư mục nằm ngoài ccam được đưa vào bản sao lưu, và nếu nhóm còn trống thì nội dung của thư mục đó trở thành nội dung ban đầu của nhóm.
- Liên kết còn sót lại của một mục nay không còn dùng chung được gỡ bỏ, và tài khoản nhận một bản sao nội dung của nhóm.

Ngoài việc gỡ liên kết và xóa những tệp giống hệt bản của nhóm, mọi bước đều chuyển dữ liệu vào nhóm hoặc vào thư mục sao lưu. Không có gì bị mất.

## An toàn và các trường hợp đặc biệt

- Chạy `ccam doctor` không kèm tùy chọn thì không bao giờ có gì thay đổi. Trong script, muốn chắc chắn thì dùng `--dry-run` cùng với `--fix`.
- Với tài khoản đang chạy, dù Claude Code được khởi động theo cách nào, `doctor --fix` chỉ tạo liên kết còn thiếu và thư mục nhóm còn thiếu, những việc không làm mất gì. Nếu vẫn còn việc khác cần sửa, lệnh ghi thêm `` is running; quit Claude Code there, then run `ccam doctor --fix` again to repair the rest ``, vì phiên đó vẫn đang ghi vào những tệp mà lần sửa sẽ di chuyển.
- Nếu sửa liên kết dùng chung thất bại, ccam báo `could not repair share links: <error>` cho tài khoản đó và bỏ qua mục kiểm tra tệp và thư mục lạ của tài khoản này. Các tài khoản khác vẫn được kiểm tra.
- Nếu một thay đổi bằng `ccam group` thất bại giữa chừng, các nhóm mới đã được lưu và lần thay đổi được ghi chú trong `~/.local/state/ccam/group-change.json`. ccam nhắc bạn hoàn tất bằng `ccam doctor --fix`, lệnh này làm nốt phần còn lại, kể cả các bước MCP.
- Trường hợp `.credentials.json` là liên kết tượng trưng, thông tin đăng nhập đã hết hạn và thông tin đăng nhập nằm trong biến môi trường đều chỉ được báo; ccam không bao giờ thay đổi những thứ này.
- Khi ghi lại tệp đăng ký plugin, ccam ghi theo kiểu nguyên tử nhưng không lưu bản cũ vào `.ccam-backup/`.

## Liên quan

- [Dùng chung giữa các tài khoản](/features/share)
- [Sao chép thiết lập hiện có](/features/migrate)
- [Tham chiếu lệnh](/docs/commands)
