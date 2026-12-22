---
title: "ccam và các công cụ đổi tài khoản Claude Code khác"
description: "So sánh ccam với claude-swap, CCS, clausona, clauth, CAAM, cux và các công cụ đổi tài khoản Claude Code khác, và cách làm nào hợp với nhu cầu nào."
updated: 2026-12-22
order: 2
translation: machine
sourceHash: "a67314a8758c"
---

Các công cụ đổi tài khoản Claude Code đi theo một trong hai hướng. Phần lớn hoán đổi thông tin đăng nhập bên trong thư mục `~/.claude` duy nhất, nên mỗi lúc chỉ một tài khoản hoạt động. Một số khác, trong đó có ccam, cho mỗi tài khoản một thư mục riêng bằng `CLAUDE_CONFIG_DIR`, nên tài khoản nào cũng giữ được trạng thái đăng nhập và nhiều tài khoản có thể chạy cùng lúc. ccam còn thêm khả năng dùng chung cài đặt và máy chủ MCP, và làm tiếp một cuộc hội thoại trong thư mục của tài khoản khác.

## Hoán đổi một thông tin đăng nhập hay dùng thư mục riêng?

Cách **hoán đổi thông tin đăng nhập** giữ một bộ cài đặt, máy chủ MCP và lịch sử duy nhất, vì chỉ có một thư mục. Đổi tài khoản nhanh, và một phiên đang chạy có thể nhận thông tin đăng nhập mới. Nhưng mỗi lúc chỉ một tài khoản hoạt động, chung cho mọi terminal và trình soạn thảo.

Để hoán đổi, công cụ giữ một bản sao thông tin đăng nhập của mọi tài khoản khác rồi ghi bản đó vào đúng chỗ. Mỗi lần gia hạn thông tin đăng nhập, Claude Code lại thay refresh token bên trong, nên từng bản sao đã lưu phải luôn khớp với các phiên đang chạy. Tài khoản bị đăng xuất hoặc phải `/login` lại sau khi đổi là một trong những lỗi mà các dự án này phải sửa nhiều nhất.

**Thư mục riêng** là cách mà [tài liệu của Claude Code mô tả](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Tài khoản nào cũng giữ trạng thái đăng nhập, và bạn có thể chạy song song một phiên công việc với một phiên cá nhân. Thông tin đăng nhập của mỗi tài khoản nằm yên trong thư mục riêng, nơi Claude Code gia hạn thông tin này như thường lệ. Cái giá phải trả là mỗi thư mục bắt đầu với cài đặt, máy chủ MCP và lịch sử riêng, trừ khi có công cụ giúp dùng chung.

## So sánh các công cụ

Thông tin lấy từ tài liệu và mã nguồn của chính từng dự án vào ngày 2026-10-20 (clausona: v0.12.0-beta). "Không có trong tài liệu" nghĩa là dự án không nói tới, chứ không có nghĩa là thiếu tính năng.

| Công cụ | Cách tiếp cận | Nhiều tài khoản cùng lúc | Mức sử dụng 5 giờ và hàng tuần | Khi chạm giới hạn | Nền tảng |
| --- | --- | --- | --- | --- | --- |
| ccam | Thư mục riêng | Có | Có, `ccam usage` | Thông báo ngay trong phiên; `ccam next --auto --continue` hoặc `/ccam:switch` chuyển cuộc hội thoại sang tài khoản còn nhiều hạn mức nhất, dù có dùng chung lịch sử hay không; `auto_switch` (tùy chọn, Linux, macOS) tự chuyển; `ccam --fallback` chạy lại tác vụ `-p`; `ccam pick` chia worker cho các tài khoản | Linux, macOS, Windows |
| [claude-swap](https://github.com/realiti4/claude-swap) | Hoán đổi thông tin đăng nhập; thư mục riêng với `cswap run` | Có, với `cswap run` | Có | `cswap auto` đổi thông tin đăng nhập khi chạm ngưỡng; phiên đang chạy vẫn tiếp tục | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Thư mục riêng | Có | Một phần | Các pool tài khoản chuyển yêu cầu sang tài khoản kế tiếp qua một proxy cục bộ | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Thư mục riêng | Có | Có | Các route chọn tài khoản còn hạn mức trước mỗi lần chạy, có thể chờ đến lần đặt lại, và giao cho mỗi worker một tài khoản khác nhau | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Hoán đổi thông tin đăng nhập; thư mục riêng với `clauth start` | Có, với `clauth start` | Có | Đổi lần lượt theo một chuỗi tài khoản dự phòng | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Hoán đổi thông tin đăng nhập, hoặc dùng hồ sơ tách biệt | Có, với hồ sơ tách biệt | Có | `caam run` chạy lại các lệnh không tương tác trên tài khoản khác | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Hoán đổi thông tin đăng nhập và bọc lệnh `claude` | Không, chỉ một tài khoản hoạt động | Có | Hoán đổi thông tin đăng nhập rồi làm tiếp cùng cuộc hội thoại | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Hoán đổi thông tin đăng nhập | Không | Có | Tùy chọn đổi khi chạm ngưỡng | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Hoán đổi thông tin đăng nhập | Không | Có | Tùy chọn đổi khi đạt 100% | macOS |

ccswap là một bản fork của claude-swap, quản lý thêm cả thông tin đăng nhập Codex. [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) và [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) cũng cho mỗi tài khoản một thư mục riêng. Một số công cụ trong danh sách còn hỗ trợ các coding agent khác như Codex hoặc Gemini.

## Cấu tạo của từng công cụ

| Công cụ | Viết bằng | Trong lúc Claude Code chạy | Sao chép thông tin đăng nhập giữa các nơi | Những gì các tài khoản dùng chung được |
| --- | --- | --- | --- | --- |
| ccam | Go, một tệp thực thi tĩnh | Theo mặc định không có gì: ccam tự thay mình bằng `claude` (trên Windows, nơi không làm được việc này, ccam chờ Claude Code thoát); khi bật `relay` hoặc `auto_switch`, ccam tiếp tục chạy song song với các phiên tương tác | Không | Nhóm: mỗi nhóm nêu các mục dùng chung và các tài khoản thành viên; một tài khoản có thể thuộc nhiều nhóm |
| claude-swap | Python 3.12+, cài bằng uv hoặc pipx | Không có gì với `cswap run`; `cswap auto` và ứng dụng trên thanh menu thì vẫn chạy | Có, khi hoán đổi thông tin đăng nhập | Với `cswap run`: cài đặt, `CLAUDE.md` và tiện ích mở rộng đi cùng nhau, lịch sử tùy chọn; máy chủ MCP được sao chép ở mỗi lần khởi động |
| CCS | Node.js 18+ hoặc Bun | CCS vẫn là tiến trình cha; pool tài khoản thêm một proxy cục bộ | Không với các thư mục tài khoản của CCS; pool tài khoản giữ thông tin đăng nhập riêng | Dùng chung hoặc cục bộ theo từng tài khoản, lịch sử trong các nhóm ngữ cảnh; máy chủ MCP được sao chép |
| clausona | TypeScript, Node.js 20+ | `claude` thông thường chạy qua một hàm shell; `clausona run` giữ Node làm tiến trình cha; sau mỗi lần thoát còn một tiến trình Node chạy nền | Không, nhưng tự gia hạn token của các tài khoản không hoạt động để đọc mức sử dụng | Mọi thứ trừ các tệp riêng của từng tài khoản, lấy từ một tài khoản chính; lịch sử tùy chọn; máy chủ thêm bằng `claude mcp add` không được dùng chung |
| clauth | Rust | clauth vẫn là tiến trình cha | Có, khi hoán đổi thông tin đăng nhập | Toàn bộ `~/.claude`, hoặc không gì cả |
| CAAM | Go | Tùy chế độ; có daemon tùy chọn | Có, ở chế độ vault | Cố định theo chế độ; máy chủ MCP được sao chép ở mỗi lần khởi động |
| cux | Go | Một lớp bọc nằm quanh `claude` | Có | Mọi thứ: chỉ một thư mục |
| CCSwitcher, Claude Switcher | Ứng dụng macOS (Swift, Python) | Ứng dụng trên thanh menu | Có | Mọi thứ: chỉ một thư mục |

## Điểm mạnh của ccam

### Thông tin đăng nhập nằm yên nơi Claude Code đặt

ccam không bao giờ sao chép thông tin đăng nhập Claude từ nơi này sang nơi khác. Thông tin đăng nhập của mỗi tài khoản nằm trong thư mục riêng, hoặc trên macOS là trong mục Chuỗi khóa (Keychain) riêng của thư mục đó, và chính Claude Code là chương trình gia hạn thông tin đó. Không có bản sao đã lưu nào có thể bị lệch. Một `~/.claude` có sẵn đăng ký bằng `ccam import` vẫn giữ mục Chuỗi khóa mà lệnh `claude` thông thường dùng, nên dù chạy theo cách nào, tài khoản vẫn giữ trạng thái đăng nhập.

ccam chỉ gia hạn token đã hết hạn trên bảng điều khiển và bằng `ccam usage --refresh`. Với thông tin đăng nhập trong Chuỗi khóa (Keychain) của macOS, ccam khởi động Claude Code trong chốc lát và để Claude Code gia hạn token. Thông tin đăng nhập nào khác thì ccam tự gia hạn: ccam lấy khóa trước, và từ chối gia hạn nếu tài khoản đó đang chạy, bất kể Claude Code khởi động theo cách nào (kể cả phiên chạy nền và daemon của chúng), hoặc nếu chính Claude Code đang gia hạn thông tin đăng nhập đó, nên ccam không bao giờ xoay vòng token trong lúc một phiên vẫn đang dùng token đó.

### Theo mặc định, không có gì chạy chen giữa bạn và Claude Code

ccam đọc một tệp, kiểm tra các liên kết rồi tự thay mình bằng `claude` (`exec`). Theo mặc định, trong lúc bạn làm việc không có tiến trình ccam, lớp bọc, proxy hay daemon nào: đầu vào chuẩn, tín hiệu và mã thoát thuộc về Claude Code, và các yêu cầu của Claude Code đi thẳng tới Anthropic. Windows không cho thay thế một tiến trình, nên trên Windows, ccam khởi động Claude Code với cùng console rồi chờ mã thoát, ngoài ra không làm gì khác. Với `relay = true` hoặc `auto_switch = true`, ccam cũng tiếp tục chạy theo cách đó song song với các phiên tương tác, để có thể làm tiếp một cuộc hội thoại trên tài khoản khác; các yêu cầu của Claude Code vẫn đi thẳng tới Anthropic.

Khởi động một tài khoản theo cách này chỉ thêm khoảng 4 ms, dưới 6 ms ở phân vị thứ 95, với bộ nhớ đỉnh 8 MB ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) với hyperfine, 300 lần chạy). Trên cùng chiếc máy tính xách tay đó, riêng việc khởi động trình thông dịch Python đã mất 13 ms, còn Node.js mất 31 ms, trước khi chương trình kịp làm gì.

### Nhóm quyết định những gì được dùng chung

Máy chủ MCP, `settings.json`, `CLAUDE.md`, tiện ích mở rộng (agent, lệnh, skill, plugin) và lịch sử hội thoại là năm mục riêng biệt. Mỗi nhóm nêu rõ các mục nhóm dùng chung và các tài khoản thuộc nhóm, nên hai tài khoản công việc có thể dùng chung lịch sử trong nhóm `work` trong khi tài khoản cá nhân giữ lịch sử riêng, và cả ba cùng dùng chung các máy chủ MCP qua nhóm `default`. `ccam group set work --add memory` cập nhật mọi tài khoản trong nhóm bằng một kế hoạch; [bảng điều khiển](/features/dashboard) cũng làm được như vậy bằng các ô đánh dấu, và làm mờ mục nào mà một tài khoản đã nhận từ nhóm khác.

- Máy chủ MCP được truyền bằng `--mcp-config` khi khởi động, nên theo mặc định, lần khởi động không bao giờ đụng tới `.claude.json`, tệp mà Claude Code ghi lại trong lúc chạy. ccam chỉ ghi vào tệp này ở những bước có nói rõ, dưới khóa của Claude Code và có bản sao lưu: cho Remote Control sau khi hỏi, khi một tài khoản rời hoặc quay lại dùng chung MCP, và cho `ccam mcp import`. `ccam mcp add` thêm một máy chủ một lần cho cả nhóm.
- Các mục còn lại là liên kết tới thư mục của nhóm, nên thay đổi ở một tài khoản hiện ra ngay ở các tài khoản khác. Không có gì phải sao chép khi khởi động.
- Thông tin đăng nhập, `.claude.json` và trạng thái lúc chạy không bao giờ được dùng chung.

### Mọi thay đổi đều hiện ra trước và được sao lưu

`ccam group` và `ccam migrate` in kế hoạch ra và hỏi trước khi di chuyển bất cứ thứ gì. Khi một tệp ở tài khoản khác với tệp của nhóm, bạn chọn: giữ bản của nhóm, dùng bản của bạn, hoặc gộp JSON; với thư mục thì bản của nhóm được giữ lại và kế hoạch nêu tên các tệp khác nhau. Bản gốc được đưa vào `.ccam-backup/<time>/`. Tài khoản bị xóa được đăng xuất, và thư mục tài khoản được chuyển vào một thư mục thùng rác. Tệp được thay bằng một thao tác đổi tên duy nhất, nên dù quá trình ghi bị gián đoạn, tệp cũ vẫn còn nguyên. `--dry-run` cho thấy trước các thao tác khởi động, dùng chung, sao chép thiết lập, lệnh tắt, cập nhật và sửa chữa sẽ làm gì. `ccam doctor --fix` sửa liên kết hỏng và quyền truy cập sai.

### Cùng một cuộc hội thoại trên tài khoản kế tiếp

`ccam next --auto --continue` hỏi mức sử dụng của mọi tài khoản cùng lúc, mở tài khoản còn nhiều hạn mức nhất và làm tiếp cuộc hội thoại. Khi dùng chung lịch sử, đó vẫn là cùng một cuộc hội thoại; nếu không, Claude Code sao chép cuộc hội thoại sang tài khoản mới (`--resume <file> --fork-session`), và ccam cho biết câu trả lời đầu tiên phải đọc lại bao nhiêu token.

Khi một phiên dừng vì chạm giới hạn, hook của plugin ccam hiện thông báo, và `/ccam:switch` chuyển cuộc hội thoại sang tài khoản khác. Theo mặc định, bạn quyết định khi nào đổi. Khi bật `auto_switch` (Linux, macOS), ccam tự chuyển phiên, nhưng chỉ sau khi Claude Code đã dừng phiên ở giới hạn, và chỉ sang một tài khoản cùng loại với tài khoản đang rời đi: một seat khác của cùng tổ chức, hoặc một gói cá nhân khác ([chi tiết](/features/auto-switch)).

Không có gì theo dõi mức sử dụng của bạn trong nền, và theo mặc định, các lựa chọn tự động không bao giờ chuyển công việc ra khỏi hay đưa vào một tổ chức Team hoặc Enterprise, nên cuộc hội thoại của công ty không bao giờ vô tình rơi vào tài khoản cá nhân. Khi một tài khoản đạt 90%, dòng trạng thái gợi ý lệnh để đổi tài khoản.

Script không thể chờ bạn, nên `ccam --fallback work -p "…"` tự đổi tài khoản thay cho script: khi tài khoản chạm giới hạn, đúng lệnh đó chạy lại bằng tài khoản còn nhiều hạn mức nhất, và chỉ đầu ra của lần chạy đã hoàn tất được in ra. Lỗi nào không phải do giới hạn sử dụng thì được chuyển tiếp nguyên trạng. Với các worker chạy song song, `ccam pick` giao cho mỗi worker một tài khoản khác nhau còn hạn mức, và cả hai lệnh đều thoát với mã 75 khi không tài khoản nào còn hạn mức.

### Đúng tài khoản cho từng thư mục

`ccam folder work ~/code/company` khiến mọi lần khởi động không nêu tên tài khoản bên trong thư mục đó dùng `work`, còn các dự án khác vẫn dùng tài khoản mặc định. Thiết lập này nằm trong chính tệp `config.toml` mà lần khởi động nào cũng đọc, nên không tốn thêm thời gian.

### Một tệp thực thi, tải xuống có kiểm tra

ccam là một tệp thực thi tĩnh khoảng 10 MB, không cần cài thêm môi trường chạy nào, cho Linux, macOS và Windows. Các script cài đặt (`install.sh`, `install.ps1`) và `ccam update` kiểm tra mọi tệp tải xuống với mã băm SHA-256 của bản phát hành, và ccam không bao giờ cập nhật mà không hỏi. ccam không thu thập dữ liệu đo từ xa (telemetry): các yêu cầu duy nhất ccam gửi đi là lượt tra cứu mức sử dụng các tài khoản của bạn tới Anthropic, chạy song song với thời gian chờ tối đa 3 giây và bộ nhớ đệm 60 giây, lượt bảng điều khiển hỏi GitHub về bản phát hành mới hơn khi mở, và các lượt tải xuống mà bạn yêu cầu. Với `usage_source = "claude"`, ngay cả các lượt tra cứu đó cũng đi qua Claude Code, và ccam không gửi token nào.

## Những điểm công cụ khác làm được nhiều hơn

- claude-swap, clauth, cux, CAAM và CCSwitcher có thể tự đổi tài khoản cho một phiên tương tác đang chạy khi tài khoản vượt một ngưỡng sử dụng. ccam đổi tài khoản cho các lần chạy `-p` bằng `--fallback`, và chỉ tự chuyển một phiên tương tác khi bật `auto_switch` (Linux, macOS) và sau khi Claude Code đã dừng phiên đó ở giới hạn; ngoài trường hợp này, bạn tự chuyển, với thông báo khi chạm giới hạn và `/ccam:switch`.
- Trên Windows chưa bật Developer Mode, ccam dùng chung được thư mục nhưng không dùng chung được tệp đơn lẻ như `settings.json` (khi đó lần `ccam add` đầu tiên chỉ dùng chung máy chủ MCP và tiện ích mở rộng); trong trường hợp này, claude-swap và CCS sao chép các tệp đó.
- CCSwitcher, Claude Switcher và claude-swap hiển thị mức sử dụng trên thanh menu của macOS.
- CCS, clausona, CAAM, clauth, ccswap và Claude Switcher còn quản lý cả Codex và các coding agent khác.
- clausona còn bật, tắt tiện ích mở rộng theo từng tài khoản (`ccam ext` của ccam chỉ hiển thị chúng), tự theo dõi chi phí token cục bộ (ccam giao việc này cho [ccusage](https://ccusage.com): `ccam ccusage`), và kèm theo các plugin Claude Code chạy cả loạt worker trong tmux và các terminal khác.
- CAAM, CCSwitcher và Claude Switcher cài được bằng Homebrew, còn clauth và CAAM có ký mã băm của bản phát hành. ccam cài bằng script riêng, gói `.deb` hoặc `go install`, và kiểm tra mã băm nhưng không có chữ ký.

## Công cụ nào phù hợp?

Hãy chọn công cụ hoán đổi thông tin đăng nhập nếu bạn chỉ dùng một tài khoản mỗi lúc, hoặc muốn một phiên đang chạy đổi tài khoản mà không cần khởi động lại, kể cả trước khi chạm giới hạn. Chọn ccam nếu bạn muốn chạy song song nhiều tài khoản, một bộ thiết lập dùng chung, làm tiếp cùng cuộc hội thoại trên tài khoản kế tiếp và, theo mặc định, không có gì chạy kèm Claude Code, trên Linux, macOS hoặc Windows. Nếu không cần dùng chung gì, [alias đơn giản của shell](/compare/aliases) là đủ.

Bạn có được dùng nhiều hơn một tài khoản hay không phụ thuộc vào điều khoản áp dụng cho từng tài khoản. Hãy đọc các điều khoản đó trước khi bắt đầu.

**Seat của gói Team và Enterprise.** Tính năng tự động chọn tài khoản (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, phím `n` trên bảng điều khiển, và cả [`auto_switch`](/features/auto-switch) khi bạn bật) cũng chuyển qua lại giữa các seat của cùng một tổ chức Claude Team hoặc Enterprise. Việc này có thể vi phạm điều khoản của Anthropic. Hãy đọc [Câu hỏi thường gặp](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) và xác nhận lại với tổ chức của bạn cũng như với Anthropic trước khi dựa vào tính năng này.
