---
title: "Dùng herdr với ccam"
description: "Xem mỗi pane herdr chạy bằng tài khoản ccam nào, và mở lại cuộc hội thoại của pane bằng đúng tài khoản đó sau khi herdr khởi động lại, nhờ plugin ccam-herdr."
updated: 2026-12-14
order: 5
translation: machine
sourceHash: "cc8eb04e59d7"
---

[herdr](https://github.com/ogulcancelik/herdr) là một terminal multiplexer dành cho các agent lập trình. Nếu bạn chạy Claude Code trong nhiều pane herdr, mỗi pane một tài khoản ccam khác nhau, thì khi không có công cụ hỗ trợ sẽ nảy sinh hai vấn đề. Thanh bên hiển thị mọi pane là `claude`, nên bạn không biết pane nào đang dùng tài khoản nào. Và khi herdr khởi động lại với tích hợp Claude Code đã cài, herdr mở lại từng pane bằng một lệnh `claude --resume <id>` thông thường. Lệnh này dùng `~/.claude` thay vì thư mục của tài khoản, nên không tìm thấy cuộc hội thoại hoặc mở nó dưới tài khoản sai.

Plugin `ccam-herdr` giải quyết cả hai. Plugin báo cho herdr biết mỗi pane chạy bằng tài khoản nào (thanh bên hiển thị `claude · work`) và lệnh mở lại cuộc hội thoại bằng tài khoản đó.

## Thiết lập

Bạn cần herdr 0.9.2 trở lên, phiên bản chấp nhận lệnh khôi phục từ một chương trình, và một bản phát hành ccam có `ccam hook herdr` (mới hơn 0.19.0). Chạy `ccam update` để lấy ccam mới nhất, rồi cài plugin trong Claude Code:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Plugin thêm các hook cho `SessionStart` và `Stop`, chạy `ccam hook herdr`, nên `ccam` phải nằm trong `PATH` mà Claude Code nhìn thấy. Chỉ cần cài một lần: các tài khoản dùng chung tiện ích mở rộng qua một nhóm, như nhóm `default`, đều nạp plugin này, và `ccam ext` cho biết tài khoản nào đã nạp ([Plugin Claude Code](/docs/install#claude-code-plugin)). Ngoài ra không có gì thay đổi: không có cài đặt nào để bật plugin, và phiên không chạy trong pane herdr không bị ảnh hưởng.

## Khởi động phiên trong pane

Chạy ccam trong pane herdr như bình thường:

```sh
ccam work
ccam side --model opus
ccam "$(ccam pick)"
```

`ccam work` khởi động tài khoản `work`. `ccam "$(ccam pick)"` khởi động tài khoản còn nhiều hạn mức nhất, nên các pane mở lần lượt sẽ trải đều trên các tài khoản của bạn ([Chọn tài khoản cho script](/features/pick)). Trong vài giây, tên pane trên thanh bên của herdr đổi từ `claude` thành `claude · work`, cùng dòng chữ mà ccam đặt vào tiêu đề terminal. herdr xóa tên này khi Claude Code thoát.

## Khôi phục mang lại những gì

Sau khi một lượt kết thúc, herdr biết cách mở lại pane. Khi bạn khởi động lại herdr, herdr chạy lệnh sau trong thư mục của pane, tức thư mục mà cuộc hội thoại thuộc về:

```console
ccam run work --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

Cuộc hội thoại mở ra với tài khoản `work`, và phiên trở lại như trước:

- **Chế độ quyền và effort.** Chế độ mà phiên đang ở khi lượt kết thúc, kể cả chế độ bạn đã đổi bằng Shift+Tab, cùng mức effort của phiên. `default` cũng được ghi ra, để cài đặt `permissions.defaultMode` của tài khoản không đưa phiên được khôi phục vào một chế độ khác.
- **Các cờ khởi động mà `--resume` không mang lại.** Các cờ bạn đưa vào khi khởi động phiên, chẳng hạn `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` và các cờ về công cụ và system prompt. Prompt, `--worktree` và các cờ chọn cuộc hội thoại bị bỏ ra. Máy chủ MCP dùng chung không cần cờ nào trong lệnh, vì `ccam run` thêm lại chúng.
- **Chế độ bypass chỉ trở lại khi phiên có thể vào chế độ đó.** Chế độ này trở lại nếu phiên đã khởi động ở chế độ `bypassPermissions` (`--dangerously-skip-permissions` hoặc `--permission-mode bypassPermissions`) hoặc với `--allow-dangerously-skip-permissions`. Phiên khởi động mà không có chúng được khôi phục không có bypass, bất kể tệp hội thoại ghi gì. ccam đọc điều này từ các cờ khởi động của chính tiến trình Claude Code, không đọc từ đầu vào của hook, biến môi trường của hook hay tệp hội thoại, những thứ mà một lệnh chạy trong phiên có thể làm giả hoặc sửa.
- **Windows khôi phục ít hơn.** Ở đó ccam không đọc được cờ khởi động của tiến trình khác, nên lệnh có chế độ quyền và mức effort nhưng không có cờ khởi động nào và không bao giờ có bypass.

ccam dựng lệnh theo cách ccam làm khi chuyển sang tài khoản khác (`relay`, `auto_switch`), nên khôi phục và chuyển tài khoản xử lý cùng một cờ theo cùng một cách. Nếu một cờ vượt giới hạn của herdr cho lệnh khôi phục (một `'` trong system prompt, hoặc hơn 64 đối số), lệnh chỉ giữ chế độ và mức effort.

## Hạn chế

- **Trước khi lượt đầu tiên kết thúc.** Claude Code ghi tệp hội thoại sau prompt đầu tiên của bạn, và một cuộc hội thoại chưa tồn tại thì không thể làm tiếp. Nếu herdr khởi động lại trước đó, pane không được khôi phục. Tên trên thanh bên thì đã có.
- **Ngay sau `/clear`.** Phiên mới chưa có tệp hội thoại, nên herdr giữ lệnh của cuộc hội thoại trước `/clear` cho đến khi lượt tiếp theo kết thúc. Khởi động lại ở giữa sẽ mở cuộc hội thoại cũ.
- **Pane mà Claude Code đã thoát trước đó.** herdr có thể bỏ tên trên thanh bên được gửi khi một phiên mới bắt đầu trong pane như vậy. Tên xuất hiện sau khi lượt đầu tiên kết thúc.
- **Phiên mở bằng `--resume` hoặc `--continue`.** ccam gửi lệnh lúc bắt đầu, nhưng herdr có thể chưa nhận ra Claude Code và từ chối lệnh. Cuối lượt đầu tiên, lệnh được gửi lại. Khởi động lại trước đó thì pane không được khôi phục.
- **Phiên `claude -w`.** Claude Code lưu cuộc hội thoại dưới worktree, còn herdr chạy lệnh khôi phục trong thư mục của pane, nên `--resume` có thể không tìm thấy cuộc hội thoại. Cờ `--worktree` không được chuyển sang.
- **herdr cũ hơn.** Trước 0.9.2, herdr bỏ qua lệnh khôi phục.

Những điều này theo tài liệu và mã nguồn của herdr 0.9.5. herdr có thể thay đổi cách nhận báo cáo.

## Tích hợp herdr cho Claude Code

Với ccam, bạn không cần `herdr integration install claude`, và tốt hơn là không cài. Cả hai đều có thể mở lại pane, và lệnh của ccam được thử trước. Nhưng một pane mà ccam chưa báo cáo, chẳng hạn pane còn đang đợi lượt đầu tiên kết thúc, sẽ quay về `claude --resume` riêng của herdr, lệnh này mở dưới `~/.claude`, có thể là tài khoản sai.

`herdr agent start --kind claude` gõ `claude` vào shell của pane, nên không đi qua ccam: pane đó không có tài khoản, không có tên trên thanh bên và không có lệnh khôi phục nào từ ccam. Thay vào đó, hãy mở một pane và chạy `ccam <name>` trong shell của pane. Để giao một tác vụ cho tài khoản khác trong một pane, hãy dùng `ccam agent --pane` ([bên dưới](#agents-on-other-accounts-in-a-pane)).

## Agent trên các tài khoản khác trong một pane

Từ một phiên Claude Code trong pane herdr, `ccam agent --pane "<task>"` chạy tác vụ như một Claude Code tương tác trong một pane mới cạnh pane của bạn, bằng một trong các tài khoản của bạn, kể cả tài khoản của chính phiên. Thanh bên đặt tên pane là `claude · <account> · agent`, bạn trả lời các lời nhắc cấp quyền của agent ngay trong pane, và herdr hiện thông báo khi agent chờ bạn. Việc này chỉ cần herdr và ccam, không cần plugin `ccam-herdr`. ccam không đưa lệnh khôi phục nào cho herdr với các pane này: sau khi herdr khởi động lại, `ccam agent --pane --resume <id>` tiếp tục cuộc hội thoại. [Trong herdr](/features/agent#in-herdr) mô tả cách việc này hoạt động.

## ccam làm gì

`ccam hook herdr` chạy khi phiên bắt đầu và khi mỗi lượt kết thúc:

1. Hook kiểm tra xem có đang chạy trong pane herdr không (`HERDR_ENV=1`, `HERDR_PANE_ID` và `HERDR_BIN_PATH` được đặt). Bên ngoài herdr, hook dừng trước khi đọc bất cứ thứ gì.
2. Hook dừng ở phiên không có ai ngồi trước (`claude -p`, phiên chạy nền), ở worker `ccam agent` (`ccam agent --pane` tự đặt tên thanh bên cho pane của nó), ở lượt của subagent và ở phiên không do ccam khởi động.
3. Hook báo tên pane cho herdr: `herdr pane report-metadata … --display-agent "claude · work"`.
4. Nếu tệp hội thoại tồn tại và thuộc về tài khoản, hook dựng lệnh khôi phục từ chế độ của phiên, mức effort và các cờ khởi động của tiến trình Claude Code, rồi báo lệnh đó: `herdr pane report-agent-session … -- ccam run work --resume <id> …`.

Hook chỉ nói chuyện với herdr qua chương trình `herdr`, cho mỗi lệnh gọi 2 giây, bỏ qua mọi lỗi và không bao giờ in gì, nên herdr thiếu hoặc chậm không bao giờ hiện thành lỗi hook. Hook chỉ đặt tên và lệnh khôi phục. Trạng thái mà herdr hiển thị cho agent (đang làm việc, nhàn rỗi, bị chặn) vẫn là việc của herdr, dựa trên màn hình. Khi herdr thấy Claude Code thoát, herdr bỏ cả hai. herdr nhận lại cùng một báo cáo mà không đổi gì, nên lặp lại ở mỗi lượt là vô hại, và đó cũng là cách một báo cáo bị từ chối được thử lại.

## Sự cố và cách khắc phục

### Lỗi hook xuất hiện mỗi khi phiên bắt đầu và mỗi khi lượt kết thúc

Plugin mới hơn ccam của bạn, và ccam đó chưa biết `ccam hook herdr` (`ccam hook --help` cho biết các hook mà ccam của bạn có). Chạy `ccam update`.

### Thanh bên vẫn hiển thị `claude`

Kiểm tra `echo $HERDR_ENV` có in `1` trong pane không, bạn đã khởi động phiên bằng `ccam <name>` chưa (một lệnh `claude` thuần không phải của ccam), và tài khoản có nạp plugin không: `ccam ext` liệt kê plugin đó. Trong pane mà Claude Code đã thoát trước đó, tên xuất hiện khi lượt đầu tiên kết thúc ([Hạn chế](#limits)).

### Sau khi khởi động lại, pane mở bằng tài khoản sai hoặc không mở

Cuộc hội thoại chưa có lượt nào kết thúc, hoặc herdr cũ hơn 0.9.2, hoặc tích hợp Claude Code riêng của herdr đã mở lại một pane mà ccam chưa báo cáo ([ở trên](#the-herdr-integration-for-claude-code)). Để làm tiếp thủ công, hãy chạy `ccam work --resume` trong thư mục của pane.

### Phiên được khôi phục thiếu một cờ

Lệnh mang theo các cờ mà tiến trình Claude Code đã được khởi động với. Một cờ bạn đặt sau đó, chẳng hạn bằng `/add-dir`, không nằm trong số đó. Một lệnh vi phạm quy tắc của herdr (xem [Khôi phục mang lại những gì](#what-a-restore-brings-back)) chỉ giữ chế độ và mức effort.

## Liên quan

- [Đổi tài khoản](/features/launch)
- [Subagent trên các tài khoản khác: trong herdr](/features/agent#in-herdr)
- [Chọn tài khoản cho script](/features/pick)
- [Tiếp tục khi chạm giới hạn](/features/next)
- [Cài đặt ccam](/docs/install)
