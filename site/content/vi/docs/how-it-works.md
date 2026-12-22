---
title: "Cách ccam hoạt động"
description: "ccam đặt mỗi tài khoản Claude Code vào thư mục riêng, khởi động Claude Code trong khoảng 4 ms, dùng chung tệp qua liên kết và nắm mức sử dụng của mọi tài khoản."
updated: 2026-12-22
order: 3
translation: machine
sourceHash: "d1b119bdb5a0"
---

ccam là một trình khởi chạy: mỗi tài khoản có một thư mục cấu hình Claude Code riêng, ccam khởi động Claude Code với thư mục đó rồi đứng ngoài, để Claude Code lo mọi việc còn lại như thường lệ. Cơ chế này chỉ gồm vài thành phần. Nắm được chúng, bạn sẽ đoán trước được ccam làm gì, chẳng hạn một lệnh dùng tài khoản nào, các tài khoản dùng chung những gì, con số mức sử dụng lấy từ đâu và khi nào ccam vẫn đang chạy.

## Mỗi tài khoản là một thư mục

Claude Code giữ thông tin đăng nhập, cài đặt và lịch sử hội thoại trong một thư mục, mặc định là `~/.claude`, và dùng thư mục khác nếu `CLAUDE_CONFIG_DIR` chỉ định. Một tài khoản ccam là một thư mục như vậy: `~/.local/share/ccam/profiles/<name>/` với tài khoản do ccam tạo, hoặc một thư mục bạn đăng ký tại chỗ bằng `ccam import`, chẳng hạn `~/.claude`. Trang [Tìm hiểu CLAUDE_CONFIG_DIR](/guides/claude-config-dir) liệt kê những gì nằm trong thư mục này.

Thông tin đăng nhập nằm nguyên ở chỗ Claude Code đã lưu: trong tệp `.credentials.json` bên trong thư mục, hoặc trên macOS là trong Chuỗi khóa (Keychain), ở mục gắn với đường dẫn của thư mục. ccam không bao giờ sao chép hay di chuyển thông tin đăng nhập. Tệp `~/.config/ccam/config.toml` liệt kê các tài khoản, các nhóm và các quy tắc thư mục, và là tệp cấu hình duy nhất ccam đọc mỗi lần khởi động.

## Khởi động Claude Code

Lần khởi động nào cũng đi qua cùng các bước, từ dòng lệnh đến Claude Code:

<!-- motion:launch -->

1. ccam đọc `config.toml` và tìm tài khoản theo tên hoặc số thứ tự. Khi bạn không nêu tên, ccam lấy tài khoản của thư mục hiện tại hoặc tài khoản mặc định ([Cách ccam chọn tài khoản](/docs/account-selection#starting-without-an-account-name)).
2. ccam tìm tệp thực thi `claude`. ccam lưu đường dẫn tìm được vào bộ nhớ đệm `~/.local/state/ccam/claude-path`, kèm thời điểm sửa đổi của tệp và giá trị băm của `PATH`, nên chỉ tìm lại trong `PATH` khi một trong hai thứ đó thay đổi. Bạn có thể chỉ định đường dẫn riêng bằng `claude_bin` trong `config.toml` (`~/` được mở rộng thành thư mục home của bạn). Nếu đường dẫn đó không phải tệp thực thi, ccam dừng khởi động trước khi ghi bất cứ thứ gì, với thông báo `claude_bin X is not an executable file. Check claude_bin in config.toml`. Nếu `claude` tìm được thực ra là chính ccam, ccam từ chối chạy, vì như vậy sẽ thành vòng lặp.
3. ccam kiểm tra các liên kết giữa thư mục tài khoản và các nhóm của tài khoản, mỗi mục tốn một hoặc hai lời gọi hệ thống. Liên kết nào thiếu thì được tạo ngay lúc đó. Gặp bất cứ điều gì có thể làm mất dữ liệu, ccam dừng khởi động và chỉ bạn đến `ccam doctor --fix`.
4. ccam gộp các máy chủ MCP của nhóm thành một đối số `--mcp-config=<path>`, đặt trước các đối số của bạn ([Máy chủ MCP dùng chung](/features/mcp)).
5. ccam ghi lại phiên trong `~/.local/state/ccam/locks/profile-<name>/` để các lệnh ccam khác biết tài khoản đang chạy, và cảnh báo nếu trong cùng thư mục đang có một phiên khác dùng chung lịch sử hội thoại với tài khoản này. Không ghi được bản ghi này thì ccam vẫn khởi động, kèm dòng `ccam: could not mark the session as running (…); starting Claude Code anyway`. Khi kiểm tra một tài khoản có đang chạy không, ccam còn đọc các bản ghi của chính Claude Code trong thư mục tài khoản, nên cũng thấy cả Claude Code được khởi động không qua ccam: lệnh `claude` thông thường, IDE, phiên chạy nền.
6. ccam đặt tiêu đề terminal thành `claude · <name>`, ghi thời điểm khởi động vào `~/.local/state/ccam/last-used/<name>` rồi tự thay mình bằng `claude` qua `exec`.

Claude Code khởi động với `CLAUDE_CONFIG_DIR` trỏ tới thư mục tài khoản và `CCAM_PROFILE` mang tên tài khoản. Nếu hai biến này đã có giá trị kế thừa từ môi trường, ccam xóa đi, và làm tương tự với `CCAM_RELAY`. Với một `~/.claude` đã đăng ký bằng `ccam import`, trên macOS và Windows ccam còn đặt `CLAUDE_SECURESTORAGE_CONFIG_DIR` thành giá trị rỗng, để tài khoản đó và lệnh `claude` thông thường dùng cùng một thông tin đăng nhập đã lưu (trong Chuỗi khóa hoặc Credential Manager).

Nhờ tự thay mình bằng `claude`, ccam không ở lại trong bộ nhớ. Phím bạn gõ, tín hiệu và mã thoát đều là của chính Claude Code, còn các đối số đến Claude Code đúng như bạn gõ, không bao giờ đi qua một chuỗi lệnh shell. Windows không có `exec`, nên trên Windows ccam chạy `claude.exe` thành tiến trình con với cùng môi trường, đối số và console, chờ tiến trình này kết thúc rồi thoát với đúng mã thoát của tiến trình đó. Ctrl+C đi thẳng từ console tới Claude Code, nên trong lúc chờ ccam bỏ qua tổ hợp phím này.

Những việc cần làm sau một phiên, chẳng hạn phát hiện máy chủ MCP bạn vừa thêm bằng `claude mcp add`, được dời sang lần khởi động kế tiếp.

Lệnh tắt như `ccwork` cũng đi đúng con đường này. ccam nhận ra lệnh tắt qua tên dùng để gọi nó, và nhận ra `ccam <name>` qua đối số đầu tiên. Chỉ các lệnh của ccam như `ccam usage` mới đi qua bộ phân tích lệnh đầy đủ của ccam:

<!-- motion:launch-route -->

ccam làm Claude Code khởi động chậm thêm khoảng 4 ms, trong khi mức trần cho phép là 10 ms, do `scripts/perf-check.sh` kiểm tra. Để xem từng bước mất bao lâu, đặt `CCAM_TRACE=1`:

```console
$ CCAM_TRACE=1 ccam --dry-run work >/dev/null
ccam trace: start                 2.830ms (total 2.830ms)
ccam trace: load config           0.397ms (total 3.227ms)
ccam trace: prepare               0.112ms (total 3.339ms)
ccam trace: check links           0.238ms (total 3.578ms)
ccam trace: prelaunch             0.083ms (total 3.661ms)
```

## Dùng chung qua nhóm

Các tài khoản trong một nhóm dùng chung những mục bạn chọn qua một thư mục duy nhất, `~/.local/share/ccam/groups/<group>/`. Ở mỗi tài khoản, mục dùng chung là một liên kết tới bản của nhóm, nên thay đổi ở một tài khoản cũng có ở mọi tài khoản khác. Các mục có thể dùng chung là máy chủ MCP, `settings.json`, `CLAUDE.md` toàn cục, tiện ích mở rộng (agent, lệnh, skill, plugin, output style và rule) và lịch sử hội thoại. Tài khoản đầu tiên của bạn tạo nhóm `default`, nhóm này dùng chung mọi thứ trừ lịch sử hội thoại.

Hai tệp đăng nhập `.credentials.json` và `.claude.json` không bao giờ được dùng chung: ccam chỉ liên kết những đường dẫn có trong một danh sách cố định, và hai tệp này không nằm trong đó. Trước khi di chuyển bất cứ thứ gì, ccam cho bạn xem kế hoạch và giữ bản sao lưu của những gì sắp bị thay thế. Trang [Dùng chung giữa các tài khoản](/features/share) giải thích đầy đủ về nhóm.

## Các con số mức sử dụng lấy từ đâu

`ccam usage` hỏi endpoint mức sử dụng của Anthropic cho mọi tài khoản cùng lúc, mỗi tài khoản dùng thông tin đăng nhập riêng của mình, và chờ tối đa 3 giây cho mỗi tài khoản. Con số nào chưa quá 60 giây thì được dùng lại. Khi một tài khoản không phản hồi, ccam hiện các con số đã lưu gần nhất, kể cả số liệu mà dòng trạng thái lưu lại trong lúc bạn làm việc. Với `usage_source = "claude"`, Claude Code tự tra cứu các con số và ccam không gửi token nào.

Khi Claude Code dừng một phiên vì chạm giới hạn sử dụng, plugin ccam ghi lại giới hạn nào đã đầy và khi nào giới hạn đó được đặt lại. Cho đến lúc đặt lại, giới hạn đó được tính là 100% bất kể các con số khác ra sao, trừ khi một lượt tra cứu mức sử dụng diễn ra từ 5 phút trở lên sau lúc chạm giới hạn cho thấy giới hạn đó đã có lại hạn mức. Nhờ vậy ccam không chọn lại tài khoản này quá sớm. Trang [Mức sử dụng của mọi tài khoản](/features/usage) trình bày các nguồn số liệu, bộ nhớ đệm và bản ghi giới hạn.

## Plugin cho Claude Code

[Plugin ccam](/docs/install#claude-code-plugin) nối Claude Code với ccam:

- Một hook chạy khi một lượt dừng lại vì chạm giới hạn sử dụng. Hook này hiện thông báo, ghi lại giới hạn và ghi chú cuộc hội thoại, để `ccam next --continue` tiếp tục đúng cuộc hội thoại đó. Khi bật [`auto_switch`](/features/auto-switch), hook còn bắt đầu chuyển sang tài khoản khác.
- `/ccam:switch` ghi chú cuộc hội thoại rồi kết thúc lượt, để cuộc hội thoại tiếp tục trên một tài khoản khác ([Tiếp tục khi chạm giới hạn](/features/next#inside-claude-code)).
- `/ccam:usage` và `/ccam:ext` hiện mức sử dụng và tiện ích mở rộng của mọi tài khoản ngay trong Claude Code.
- Một skill chỉ cho Claude cách dùng ccam: tài khoản nào còn hạn mức, cách chạy việc bằng tài khoản khác với [`ccam agent`](/features/agent), và khi nào không nên đổi cài đặt của ccam.

Khi không có plugin, mọi thứ khác vẫn hoạt động, nhưng trong phiên tương tác ccam chỉ biết một tài khoản đã chạm giới hạn qua các con số mức sử dụng. `--fallback` và `ccam agent` thì vẫn đọc giới hạn từ chính đầu ra của Claude Code.

## Khi nào ccam vẫn chạy

Theo mặc định, không phần nào của ccam chạy trong lúc bạn làm việc, vì ccam đã tự thay mình bằng Claude Code. ccam chỉ tiếp tục chạy trong các trường hợp sau:

- khi đặt `relay = true` hoặc `auto_switch = true` (Linux và macOS): ccam chạy song song với mỗi phiên tương tác, để có thể tiếp tục cuộc hội thoại trên tài khoản khác sau `/ccam:switch` hoặc khi chạm giới hạn ([Relay](/features/next#relay));
- với `--fallback`: ccam chạy `claude -p` thành tiến trình con để có thể chạy lại lệnh bằng tài khoản khác ([Chạy lại khi chạm giới hạn](/features/next#run-again-at-the-limit));
- với `ccam agent`: lệnh này chạy `claude -p` bằng một tài khoản khác và in câu trả lời của Claude;
- trên Windows, vốn không có `exec`: ccam chạy trong lúc chờ Claude Code thoát.

## Những việc ccam không bao giờ làm

- ccam không bao giờ chạy nền hay theo dõi mức sử dụng của bạn. `auto_switch` chỉ hành động sau khi Claude Code đã dừng một phiên vì chạm giới hạn.
- ccam không bao giờ sao chép, dùng chung hay chuyển giao thông tin đăng nhập, và cũng không sao chép thông tin đăng nhập máy chủ MCP. ccam chỉ gia hạn access token đã hết hạn trên bảng điều khiển và bằng `ccam usage --refresh`, và chỉ cho những tài khoản hiện không chạy. Thông tin đăng nhập trong Chuỗi khóa (Keychain) của macOS do Claude Code gia hạn, và ccam khởi động Claude Code trong chốc lát để việc đó xảy ra.
- ccam không di chuyển tệp của một tài khoản khi Claude Code đang chạy bằng tài khoản đó: đổi nhóm, đổi tên hay xóa tài khoản đều bị từ chối cho đến khi bạn thoát phiên.
- ccam không thu thập dữ liệu đo từ xa (telemetry). Những yêu cầu mạng duy nhất ccam tự gửi là các lượt tra cứu mức sử dụng, mỗi lượt bằng thông tin đăng nhập của chính tài khoản đó, và lượt kiểm tra của bảng điều khiển trên GitHub xem có bản phát hành ccam mới hơn không.

## Các tệp ccam lưu giữ

- `~/.config/ccam/config.toml`: tài khoản, nhóm, quy tắc thư mục và cài đặt.
- `~/.local/share/ccam/profiles/<name>/`: thư mục Claude Code của từng tài khoản.
- `~/.local/share/ccam/groups/<group>/`: những gì mỗi nhóm dùng chung.
- `~/.local/state/ccam/`: bộ nhớ đệm mức sử dụng và bản ghi giới hạn, thời điểm khởi động, dấu hiệu phiên đang chạy, ghi chú cho `ccam next --continue` và các trạng thái khác.
- `~/.local/state/ccam/claude-home.json`: những gì ccam thấy lần trước ở `~/.claude` và `~/.claude.json`, để bảng điều khiển chỉ đề nghị những gì đã thay đổi kể từ đó.
- `~/.local/bin/<shortcut>`: các lệnh tắt, thực chất là liên kết tới ccam.

Các biến `XDG_CONFIG_HOME`, `XDG_DATA_HOME` và `XDG_STATE_HOME` đổi vị trí của những thư mục này. [Tham chiếu lệnh](/docs/commands#files) liệt kê mọi tệp.

## Liên quan

- [Cách ccam chọn tài khoản](/docs/account-selection)
- [Đổi tài khoản](/features/launch)
- [Dùng chung giữa các tài khoản](/features/share)
- [Tìm hiểu CLAUDE_CONFIG_DIR](/guides/claude-config-dir)
