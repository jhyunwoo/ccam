---
title: "Dùng herdr và ứng dụng Herdr với ccam"
description: "Dùng ccam trong herdr hoặc ứng dụng Herdr: xem tài khoản của từng pane hay terminal, lấy lại cuộc hội thoại sau khi khởi động lại, giao việc cho tài khoản khác."
updated: 2026-12-23
order: 0
translation: machine
sourceHash: "068b2e3b14d8"
---

[herdr](https://github.com/ogulcancelik/herdr) và ứng dụng Herdr đều đặt nhiều phiên Claude Code lên cùng một màn hình. ccam hoạt động với cả hai, nên mỗi phiên giữ tài khoản của riêng mình. Bạn nhận được ba điều:

- Bạn biết mỗi phiên đang chạy bằng tài khoản nào.
- Sau khi khởi động lại, một phiên trở lại với cùng tài khoản, trong cùng cuộc hội thoại.
- Một phiên có thể giao tác vụ cho các tài khoản khác của bạn, trong một cửa sổ nơi bạn theo dõi quá trình làm việc.

Không có ccam, không điều nào trong số đó xảy ra:

- Mọi phiên chỉ là `claude`, nên bạn không phân biệt được các tài khoản.
- Sau khi khởi động lại, herdr mở lại một phiên bằng `claude --resume` thông thường. Lệnh này dùng `~/.claude` thay vì thư mục của tài khoản, nên không tìm thấy cuộc hội thoại hoặc mở dưới tài khoản sai.
- Sau khi khởi động lại, ứng dụng Herdr đưa một terminal trở lại dưới dạng shell trống.
- Một tác vụ giao cho tài khoản khác chạy ở nơi bạn không nhìn thấy.

## Bạn dùng cái nào?

Đây là hai chương trình khác nhau.

| | herdr | Ứng dụng Herdr |
| --- | --- | --- |
| Đó là gì | Một terminal multiplexer dành cho các agent lập trình. Lệnh của nó là `herdr`. | Một ứng dụng desktop. Engine của nó là herdr-core. Các lệnh của nó là `herdr-app` và `hc`. |
| Claude Code chạy trong | Một pane | Một terminal (một tab) |
| Bạn đang ở bên trong khi | `echo $HERDR_ENV` in `1` | `echo $HC_TERMINAL_ID` in một địa chỉ như `t1w` |

Nếu herdr chạy bên trong một terminal của ứng dụng Herdr, ccam coi đó là herdr. Trang này nêu các bước giống nhau một lần và đánh dấu các bước khác nhau.

Các ví dụ dùng hai tài khoản, `c2` và `c3`. Hãy dùng tên tài khoản của bạn; `ccam list` cho biết chúng.

## Thiết lập

Làm một lần trên mỗi máy chạy herdr hoặc ứng dụng Herdr, theo thứ tự dưới đây. Phiên không chạy trong herdr hoặc ứng dụng Herdr không bị ảnh hưởng, và không có cài đặt nào để bật.

### Kiểm tra phiên bản

Chạy các lệnh này trong shell:

```sh
ccam --version
herdr status
hc --version
```

- **ccam 0.21.0 trở lên.** Với herdr, 0.20.0 là đủ. Ứng dụng Herdr cần 0.21.0. Chạy `ccam update` để lấy ccam mới nhất.
- **herdr 0.9.2 trở lên.** herdr cũ hơn bỏ qua lệnh khôi phục. `herdr status` hiển thị hai phiên bản: của client và của server đang chạy ở dòng `server:`. Phiên bản của server mới là phiên bản có tác dụng. Sau `herdr update`, hai phiên bản có thể khác nhau cho đến khi server khởi động lại.
- **Ứng dụng Herdr.** Hướng dẫn này đã kiểm tra với ứng dụng Herdr 0.1.21 và engine của nó, herdr-core 0.1.23. `hc --version` in phiên bản herdr-core.

Bạn chỉ cần dòng ứng với cái bạn dùng.

### Đảm bảo pane tìm thấy ccam

Hook của plugin chạy `ccam hook herdr`, còn lần khôi phục chạy `ccam run …` trong một shell mới của pane. Cả hai đều cần `ccam` nằm trong `PATH` của shell mà herdr hoặc ứng dụng Herdr khởi động. Mở một pane hoặc terminal mới và chạy:

```sh
command -v ccam
```

Lệnh này phải in ra một đường dẫn, chẳng hạn `/home/you/.local/bin/ccam`. Nếu không in gì, hãy thêm thư mục chứa ccam vào `PATH` trong tệp khởi động của shell, chẳng hạn `~/.zshrc` hoặc `~/.bashrc`. Script cài đặt đặt ccam trong `~/.local/bin`, còn `go install` đặt trong `~/go/bin`. Sau đó mở một pane mới: pane đang mở sẵn vẫn giữ `PATH` cũ.

Trong ứng dụng Herdr, `herdr-core` hoặc `hc` cũng phải nằm trong `PATH` đó (`command -v hc`). herdr không cần thêm gì, vì herdr cho mỗi pane biết `herdr` của riêng nó nằm ở đâu.

### Cài các plugin

Khởi động một phiên bằng ccam, chẳng hạn `ccam c2`, rồi cài các plugin trong Claude Code:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

```sh
/plugin install ccam --marketplace jhyunwoo/ccam
```

- `ccam-herdr` đặt tên tài khoản trên thanh bên của herdr hoặc trong nhãn của terminal, và gửi lệnh khôi phục. Plugin này chạy `ccam hook herdr` khi phiên bắt đầu và khi một lượt kết thúc.
- `ccam` dùng để giao việc cho các tài khoản khác của bạn trong cửa sổ riêng ([bên dưới](#hand-work-to-your-other-accounts)). Skill của plugin cho Claude Code biết khi nào và làm thế nào. Bỏ qua plugin này nếu bạn chỉ muốn có tên tài khoản và khôi phục.

Chỉ cần cài một lần. Các tài khoản dùng chung tiện ích mở rộng qua một nhóm, như nhóm `default`, đều nạp các plugin này ([Plugin Claude Code](/docs/install#claude-code-plugin)). Để xem tài khoản nào đã nạp, chạy `ccam ext` trong shell:

```console
$ ccam ext
Plugins
                   c2       c3       c4
  ccam-herdr@ccam  default  default  -
  ccam@ccam        default  default  -
```

Tên nhóm như `default` nghĩa là tài khoản nạp plugin từ nhóm đó, còn `account` nghĩa là nạp từ thư mục của chính tài khoản. `-` nghĩa là tài khoản chưa nạp plugin: hãy khởi động tài khoản đó (`ccam c4`) và cài plugin ở đó nữa. `(off)` nghĩa là plugin đã cài nhưng đang tắt. Hãy bật trong `/plugin` ở một phiên của tài khoản đó.

Phiên đã chạy sẵn khi bạn cài plugin có thể chưa nạp chúng cho đến khi khởi động lại.

### Bỏ tích hợp Claude Code của herdr

herdr có tích hợp Claude Code riêng (`herdr integration install claude`). Đừng dùng tích hợp này với ccam. Tích hợp đó cũng mở lại pane, nên cả hai sẽ cùng thử. Lệnh của ccam được thử trước. Nhưng một pane mà ccam chưa báo cáo, chẳng hạn pane còn đang đợi lượt đầu tiên kết thúc, sẽ quay về `claude --resume` riêng của herdr. Lệnh này mở dưới `~/.claude`, có thể là tài khoản sai.

Tích hợp này là một hook `SessionStart` chạy `herdr-agent-state.sh`. herdr ghi hook vào thư mục Claude Code của shell mà bạn cài từ đó. Từ một shell thuần, đó là `~/.claude`, chỉ một lệnh `claude` thuần mới đọc, nên ở đó hook không gây hại cho các phiên của ccam. Từ một shell bên trong phiên ccam, chẳng hạn công cụ Bash của chính Claude Code, đó là thư mục của tài khoản đó. `ccam migrate` cũng sao chép hook cùng với `~/.claude/settings.json`. Để tìm hook trong các tài khoản của bạn:

```sh
grep -l herdr-agent-state ~/.local/share/ccam/profiles/*/settings.json
```

Mỗi tệp lệnh này in ra đều nạp tích hợp. Mở tệp và xóa mục `SessionStart` có lệnh chạy `herdr-agent-state.sh`. Khi tệp được dùng chung qua một nhóm, đường dẫn là một liên kết tới `~/.local/share/ccam/groups/`, và thay đổi áp dụng cho mọi tài khoản trong nhóm đó. Mẫu tìm kiếm này bao gồm các tài khoản do ccam tạo. Tài khoản bạn đăng ký bằng `ccam import` giữ nguyên thư mục vốn có, và `ccam list --json` cho thấy thư mục đó.

### Khởi động mỗi phiên bằng ccam

Mở một pane hoặc một terminal và khởi động Claude Code bằng ccam như bình thường. Trong herdr, với phím mặc định, `ctrl+b` rồi `v` hoặc `-` chia pane, và `ctrl+b` rồi `c` mở một tab.

```sh
ccam c2
ccam c3 --model opus
ccam "$(ccam pick)"
```

`ccam c2` khởi động tài khoản `c2`. `ccam "$(ccam pick)"` khởi động tài khoản còn nhiều hạn mức nhất, nên các pane mở lần lượt sẽ trải đều trên các tài khoản của bạn ([Chọn tài khoản cho script](/features/pick)).

Chỉ phiên do ccam khởi động mới có tài khoản. Một lệnh `claude` thuần không phải của ccam, và ccam không làm gì cho lệnh đó. Điều này gồm cả tab Claude trong menu + của ứng dụng Herdr, vốn khởi động một lệnh `claude` thuần. Trong ứng dụng Herdr, hãy chạy `ccam c2` trong một terminal, hoặc mở một tab khởi động sẵn lệnh đó cho bạn:

```sh
herdr-app do tab.new --name c2 --folder "$PWD" --argv '["ccam","c2"]'
```

Lệnh này mở một tab tên `c2`, trong thư mục hiện tại, chạy `ccam c2`. Nếu bạn nhờ Claude Code mở một Claude Code khác, skill của plugin ccam cũng làm như vậy, nên phiên mới có tài khoản.

Trong herdr, đừng khởi động Claude Code bằng `herdr agent start --kind claude`. Lệnh này gõ một `claude` thuần vào pane, nên phiên đó không có tài khoản, và ccam không đặt tên thanh bên hay lệnh khôi phục cho phiên đó.

### Kiểm tra xem đã hoạt động chưa

Khởi động `ccam c2` trong một pane hoặc terminal, gửi một prompt và đợi câu trả lời.

- **Trong herdr,** tên của pane trên thanh bên đổi từ `claude` thành `claude · c2`.
- **Trong ứng dụng Herdr,** chạy `hc get $HC_TERMINAL_ID` trong terminal đó. Gõ `!` trước để chạy từ lời nhắc của Claude Code. Đầu ra phải có `"ccam.account":"c2"` dưới `labels`. Đầu ra cũng phải có `"keep":true`, thứ mà terminal cần để quay lại sau khi khởi động lại ([bên dưới](#get-the-conversation-back-after-a-restart)).

Để thử khôi phục trong herdr, dừng server của herdr bằng `herdr server stop` rồi chạy lại `herdr`. Việc này kết thúc mọi chương trình trong mọi pane của herdr, nên hãy làm khi không có gì khác đang chạy ở đó. Pane phải mở lại dưới dạng `ccam run c2 --resume …` trong cùng cuộc hội thoại. Tách ra bằng `ctrl+b` rồi `q` không dừng gì cả, nên không cần khôi phục. herdr mở lại các pane agent, trừ khi `~/.config/herdr/config.toml` tắt việc đó:

```toml
[session]
resume_agents_on_restore = false
```

Hãy xóa dòng đó nếu bạn có. Ứng dụng Herdr khôi phục ở lần khởi động lại tiếp theo của engine hoặc của máy.

Nếu thiếu gì đó, xem [Sự cố và cách khắc phục](#problems-and-fixes).

## Xem một phiên dùng tài khoản nào

**Trong herdr,** tên pane trên thanh bên đổi từ `claude` thành `claude · c2` trong vài giây. Đó là cùng dòng chữ mà ccam đặt vào tiêu đề terminal. herdr xóa tên này khi Claude Code thoát.

**Trong ứng dụng Herdr,** terminal có một nhãn, `ccam.account=c2`. Chạy lệnh này trong terminal để xem:

```sh
hc get $HC_TERMINAL_ID
```

Thanh bên của ứng dụng vẫn hiển thị tên tab hoặc tiêu đề của Claude Code cho phiên của chính bạn, vì ứng dụng không có chỗ để một chương trình đặt tên tài khoản ở đó. Tài khoản hiện trên các dòng phụ trợ của agent ([bên dưới](#hand-work-to-your-other-accounts)). Nếu phiên tiếp tục bằng tài khoản khác, chẳng hạn khi chạm giới hạn sử dụng, nhãn đổi theo.

## Lấy lại cuộc hội thoại sau khi khởi động lại

Sau khi một lượt kết thúc, ccam báo cho herdr hoặc ứng dụng Herdr cách mở lại phiên. Khi khởi động lại, chương trình đó chạy lệnh sau trong thư mục của phiên:

```console
ccam run c2 --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

Cuộc hội thoại mở ra với tài khoản `c2`, và bạn trở lại đúng chỗ đã dừng.

- **Trong herdr,** việc này xảy ra khi herdr khởi động lại. Mỗi pane mà ccam đã báo cáo được mở lại bằng lệnh của nó.
- **Trong ứng dụng Herdr,** việc này xảy ra khi engine của ứng dụng khởi động lại hoặc máy khởi động lại, và chỉ với terminal được giữ lại. Một terminal được giữ lại mà ccam chưa báo cáo mở lại dưới dạng shell trống trong thư mục của nó. Terminal không được giữ lại thì không được khôi phục.

Terminal bạn mở trong cửa sổ của ứng dụng được giữ lại. Terminal mở bằng cách khác, chẳng hạn từ ứng dụng di động, có thể không. `hc get $HC_TERMINAL_ID` cho biết một terminal có được giữ lại không, và lệnh sau bật tính năng đó:

```sh
hc keep $HC_TERMINAL_ID
```

### Khôi phục mang lại những gì

Phiên trở lại như trước:

- **Chế độ quyền và effort.** Chế độ mà phiên đang ở khi lượt kết thúc, kể cả chế độ bạn đã đổi bằng Shift+Tab, cùng mức effort của phiên. `default` cũng được ghi ra, để cài đặt `permissions.defaultMode` của tài khoản không đưa phiên được khôi phục vào một chế độ khác.
- **Các cờ khởi động mà `--resume` không mang lại.** Các cờ bạn đưa vào khi khởi động phiên, chẳng hạn `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` và các cờ về công cụ và system prompt. Prompt, `--worktree` và các cờ chọn cuộc hội thoại bị bỏ ra. Máy chủ MCP dùng chung không cần cờ nào trong lệnh, vì `ccam run` thêm lại chúng.
- **`--no-auto-switch`.** Phiên bạn khởi động với tùy chọn này vẫn ở lại [tài khoản của nó](/features/auto-switch#keep-one-session-on-its-account) cả sau khi khôi phục.
- **Chế độ bypass chỉ trở lại khi phiên có thể vào chế độ đó.** Chế độ này trở lại nếu phiên đã khởi động ở chế độ `bypassPermissions` (`--dangerously-skip-permissions` hoặc `--permission-mode bypassPermissions`) hoặc với `--allow-dangerously-skip-permissions`. Phiên khởi động mà không có chúng được khôi phục không có bypass, bất kể tệp hội thoại ghi gì. ccam đọc điều này từ các cờ khởi động của chính tiến trình Claude Code, không đọc từ đầu vào của hook, biến môi trường của hook hay tệp hội thoại, những thứ mà một lệnh chạy trong phiên có thể làm giả hoặc sửa.
- **Windows khôi phục ít hơn.** Ở đó ccam không đọc được cờ khởi động của tiến trình khác, nên lệnh có chế độ quyền và mức effort nhưng không có cờ khởi động nào và không bao giờ có bypass. Ứng dụng Herdr trên Windows có nhãn nhưng không có khôi phục.

ccam dựng lệnh theo cách ccam làm khi chuyển sang tài khoản khác (`relay`, `auto_switch`), nên khôi phục và chuyển tài khoản xử lý cùng một cờ theo cùng một cách. Nếu một cờ vượt giới hạn cho lệnh khôi phục (một `'` trong system prompt trong herdr, hoặc hơn 64 đối số ở cả hai), lệnh chỉ giữ chế độ, mức effort và `--no-auto-switch`.

## Giao việc cho các tài khoản khác của bạn

Từ một phiên Claude Code trong herdr hoặc ứng dụng Herdr, `ccam agent --pane "<task>"` chạy tác vụ như một Claude Code tương tác trong một cửa sổ riêng, bằng một trong các tài khoản của bạn. Tài khoản của chính phiên đó cũng có thể là tài khoản được chọn. Bạn theo dõi agent làm việc, trả lời các lời nhắc cấp quyền của nó, và câu trả lời của nó quay về phiên của bạn.

Bạn hiếm khi phải tự gõ lệnh này. Khi đã cài plugin `ccam`, hãy nói với Claude Code bằng lời thường, chẳng hạn "review thay đổi này bằng một trong các tài khoản khác của tôi, và để tôi xem". Skill của plugin khiến Claude Code khởi động agent bằng `--pane`, cả trong herdr lẫn trong ứng dụng Herdr. `/ccam:agent-driven-development` làm vậy cho mọi tác vụ của một kế hoạch. Không cần plugin `ccam-herdr` cho việc này.

**Trong herdr,** agent mở trong một pane mới cạnh pane của bạn, không lấy focus. Thanh bên đặt tên pane là `claude · c3 · agent`. herdr hiện thông báo khi agent chờ bạn. Pane vẫn mở khi agent xong, và một lần giao việc tiếp theo có thể dùng lại pane đó.

**Trong ứng dụng Herdr,** agent mở trong một terminal phụ trợ bên dưới phiên của bạn. Thanh bên hiển thị agent thành một dòng đặt tên theo tài khoản, `c3`. Nếu đã có một terminal tên đó đang mở, dòng đó là `c3-2`.

- Nhấp vào dòng đó để xem agent đang làm gì và trả lời các lời nhắc cấp quyền của nó.
- Khi agent chờ bạn, ứng dụng đánh dấu tab và space của agent là cần bạn.
- Khi agent đã trả lời, ccam kết thúc agent và xóa terminal, nên dòng đó biến mất. Phiên của bạn nhận được câu trả lời.
- Khi chạm giới hạn sử dụng, agent tiếp tục bằng tài khoản khác trong một terminal mới, và ccam xóa terminal cũ.
- Nếu lần chạy thất bại hoặc bạn dừng lại, terminal vẫn còn để bạn đọc bằng `hc read <terminal>`.
- Giao việc tiếp theo bằng `--resume` mở một terminal mới.

Phiên của bạn thấy các dòng này trong ứng dụng Herdr:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as c3 in Herdr terminal t5k; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in Herdr terminal t5k is waiting for you
The change drops the last token of every line …
ccam: agent finished as c3; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

Dòng thứ hai xuất hiện khi agent dừng lại ở một lời nhắc cấp quyền. Trong herdr, hai dòng này nêu tên pane thay vì terminal: `ccam: agent runs as c3 in herdr pane w1:p4; session …` và `ccam: the agent in pane w1:p4 is waiting for you`.

Nếu bạn nhờ Claude Code khởi động một Claude Code khác, việc đó đi qua ccam chứ không phải `hc run … claude`, nên agent có tài khoản và chịu các giới hạn của ccam. Trong ứng dụng Herdr, ccam chỉ động đến các terminal do chính ccam mở. ccam không bao giờ dừng hay khởi động lại engine của ứng dụng. [Trong herdr](/features/agent#in-herdr) mô tả đầy đủ cách `--pane` hoạt động.

## Hạn chế

- **Trước khi lượt đầu tiên kết thúc.** Claude Code ghi tệp hội thoại sau prompt đầu tiên của bạn, và một cuộc hội thoại chưa tồn tại thì không thể làm tiếp. Nếu khởi động lại trước đó, phiên không được khôi phục. Nhãn tài khoản hoặc tên trên thanh bên thì đã có.
- **Ngay sau `/clear`.** Phiên mới chưa có tệp hội thoại, nên lệnh khôi phục trước đó vẫn giữ nguyên cho đến khi lượt tiếp theo kết thúc. Khởi động lại ở giữa sẽ mở cuộc hội thoại từ trước `/clear`.
- **Phiên `claude -w`.** Claude Code lưu cuộc hội thoại dưới worktree, còn lệnh khôi phục chạy trong thư mục của phiên, nên `--resume` có thể không tìm thấy cuộc hội thoại. Cờ `--worktree` không được chuyển sang.
- **Pane mà Claude Code đã thoát trước đó (herdr).** herdr có thể bỏ tên trên thanh bên được gửi khi một phiên mới bắt đầu trong pane như vậy. Tên xuất hiện sau khi lượt đầu tiên kết thúc.
- **Phiên mở bằng `--resume` hoặc `--continue` (herdr).** ccam gửi lệnh lúc bắt đầu, nhưng herdr có thể chưa nhận ra Claude Code và từ chối lệnh. Cuối lượt đầu tiên, lệnh được gửi lại. Khởi động lại trước đó thì pane không được khôi phục.
- **herdr cũ hơn.** Trước 0.9.2, herdr bỏ qua lệnh khôi phục.
- **Terminal tạo trước khi ứng dụng Herdr cấp token cho terminal.** Terminal như vậy có nhãn, nhưng ccam không ký được bản ghi khôi phục cho nó. Hãy mở một terminal mới.
- **Một bên khác gửi bản ghi khôi phục (ứng dụng Herdr).** Nếu Claude Code hoặc một chương trình khác bắt đầu gửi bản ghi khôi phục riêng cho cùng phiên, bản mới nhất được dùng. ccam gửi một bản sau mỗi lượt, nên thường bản của ccam là bản còn lại.

Những điều này theo tài liệu và mã nguồn của herdr 0.9.5 và herdr-core 0.1.23. Cả hai có thể thay đổi cách nhận báo cáo.

## Sự cố và cách khắc phục

### Lỗi hook xuất hiện mỗi khi phiên bắt đầu và mỗi khi lượt kết thúc

Plugin mới hơn ccam của bạn, và ccam đó chưa biết `ccam hook herdr` (`ccam hook --help` cho biết các hook mà ccam của bạn có). Chạy `ccam update`.

### Thanh bên vẫn hiển thị `claude` (herdr)

Kiểm tra `echo $HERDR_ENV` có in `1` trong pane không, bạn đã khởi động phiên bằng `ccam <name>` chưa (một lệnh `claude` thuần không phải của ccam), và tài khoản có nạp plugin không: `ccam ext` liệt kê plugin đó. Trong pane mà Claude Code đã thoát trước đó, tên xuất hiện khi lượt đầu tiên kết thúc ([Hạn chế](#limits)).

### Terminal không có nhãn `ccam.account` (ứng dụng Herdr)

Kiểm tra `echo $HC_TERMINAL_ID` có in một địa chỉ không, bạn đã khởi động phiên bằng `ccam <name>` chứ không phải từ tab Claude trong menu +, và tài khoản có nạp plugin không (`ccam ext`). Nhãn cần `herdr-core` hoặc `hc` trong `PATH` mà Claude Code nhìn thấy. Một shell bạn vào bằng ssh từ một terminal của ứng dụng có `HC_TERMINAL_ID` nhưng có thể không có chúng, và khi đó ccam không làm gì.

### Sau khi khởi động lại, pane mở bằng tài khoản sai hoặc không mở (herdr)

Cuộc hội thoại chưa có lượt nào kết thúc, hoặc herdr cũ hơn 0.9.2, hoặc `resume_agents_on_restore = false` nằm trong cấu hình của herdr ([ở trên](#check-that-it-works)), hoặc tích hợp Claude Code riêng của herdr đã mở lại một pane mà ccam chưa báo cáo ([ở trên](#leave-out-herdr-s-claude-code-integration)). Để làm tiếp thủ công, hãy chạy `ccam c2 --resume` trong thư mục của pane.

### Sau khi khởi động lại, terminal là shell trống hoặc biến mất (ứng dụng Herdr)

Shell trống nghĩa là cuộc hội thoại chưa có lượt nào kết thúc, hoặc terminal được tạo trước khi ứng dụng cấp token cho terminal, hoặc phiên không do ccam khởi động. Terminal biến mất là terminal không được giữ lại: lần sau hãy chạy `hc keep $HC_TERMINAL_ID` ([ở trên](#get-the-conversation-back-after-a-restart)). Để làm tiếp thủ công, hãy chạy `ccam c2 --resume` trong thư mục đó.

### Phiên được khôi phục thiếu một cờ

Lệnh mang theo các cờ mà tiến trình Claude Code đã được khởi động với. Một cờ bạn đặt sau đó, chẳng hạn bằng `/add-dir`, không nằm trong số đó. Một lệnh vượt giới hạn cho lệnh khôi phục (xem [Khôi phục mang lại những gì](#what-a-restore-brings-back)) chỉ giữ chế độ và mức effort.

### `--pane needs herdr or the Herdr app`

`ccam agent --pane` thoát với mã 2 cùng thông báo này khi không chạy từ một phiên Claude Code bên trong herdr hoặc ứng dụng Herdr. Hãy khởi động phiên trong một pane hoặc terminal. Trong ứng dụng Herdr, `herdr-core` hoặc `hc` cũng phải nằm trong `PATH`.

### Một terminal phụ trợ vẫn còn mở (ứng dụng Herdr)

ccam giữ lại terminal của agent đã thất bại hoặc do bạn dừng, để bạn xem được lý do. Đọc terminal bằng `hc read t5k`, và xóa bằng `hc rm t5k` khi xong. ccam tự xóa terminal sau khi có câu trả lời, hoặc khi agent tiếp tục bằng tài khoản khác do chạm giới hạn sử dụng.

### ccam không khởi động được agent trong terminal (ứng dụng Herdr)

ccam nói một trong ba điều sau:

- `herdr-core could not start the agent in a Herdr terminal (…)` hoặc `the Herdr terminal did not start ccam`. Không có gì chạy trong terminal. ccam xóa terminal mà ccam đã mở và chạy tác vụ ở chế độ nền thay vào đó, như `ccam agent` làm khi không có `--pane`.
- `the agent's ccam in Herdr terminal t5k failed; see it with: hc read t5k`. ccam đã khởi động trong terminal nhưng thất bại trước khi Claude Code chạy, chẳng hạn vì không tìm thấy `claude`. ccam thoát với mã `1` và để lại terminal, nơi hiện lỗi.
- `herdr-core did not see the agent's Claude Code start in Herdr terminal t5k, so ccam stopped it`. ccam thoát với mã `1` và để lại terminal cho bạn đọc.

## ccam làm gì

`ccam hook herdr` chạy khi phiên bắt đầu và khi mỗi lượt kết thúc. Hook dừng ở phiên không có ai ngồi trước (`claude -p`, phiên chạy nền), ở worker `ccam agent`, ở lượt của subagent và ở phiên không do ccam khởi động.

- **Trong herdr,** hook chạy `herdr pane report-metadata … --display-agent "claude · c2"` để đặt tên, và, khi tệp hội thoại tồn tại và thuộc về tài khoản, `herdr pane report-agent-session … -- ccam run c2 --resume <id> …` để đặt lệnh khôi phục.
- **Trong ứng dụng Herdr,** hook chạy `hc label <terminal> ccam.account=c2`, và ghi một bản ghi khôi phục cho cùng lệnh đó vào terminal của Claude Code. Bản ghi được ký bằng token riêng của terminal, nên ứng dụng chỉ nhận bản ghi từ một chương trình trong terminal đó.

Hook cho mỗi lệnh gọi `herdr` hoặc `hc` 2 giây, bỏ qua mọi lỗi và không bao giờ in gì, nên chương trình thiếu hoặc chậm không bao giờ hiện thành lỗi hook. Hook chỉ đặt tên, nhãn và lệnh khôi phục. Trạng thái mà ứng dụng hiển thị cho Claude Code (đang làm việc, nhàn rỗi, bị chặn) vẫn là việc của ứng dụng: ccam không bao giờ báo cáo trạng thái này. Khi Claude Code thoát, cả hai bỏ lệnh khôi phục. Gửi lại ở mỗi lượt là vô hại, và đó cũng là cách một báo cáo bị từ chối được thử lại.

## Liên quan

- [Đổi tài khoản](/features/launch)
- [Subagent trên các tài khoản khác: trong herdr](/features/agent#in-herdr)
- [Chọn tài khoản cho script](/features/pick)
- [Tiếp tục khi chạm giới hạn](/features/next)
- [Cài đặt ccam](/docs/install)
