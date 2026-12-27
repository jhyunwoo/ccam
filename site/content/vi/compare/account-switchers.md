---
title: "ccam và các công cụ đổi tài khoản Claude Code khác"
description: "ccam so với Paradev, claude-swap, CCS, clausona, clauth, CAAM, cux và các công cụ đổi tài khoản Claude Code khác: tính năng, giá, tốc độ, nhu cầu hợp."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "3ca94f6b28a7"
---

Các công cụ đổi tài khoản Claude Code đi theo một trong hai hướng. Phần lớn hoán đổi thông tin đăng nhập bên trong thư mục `~/.claude` duy nhất, nên mỗi lúc chỉ một tài khoản hoạt động. Một số khác, trong đó có ccam, cho mỗi tài khoản một thư mục riêng bằng `CLAUDE_CONFIG_DIR`, nên tài khoản nào cũng giữ được trạng thái đăng nhập và nhiều tài khoản có thể chạy cùng lúc. ccam còn thêm khả năng dùng chung cài đặt và máy chủ MCP, và làm tiếp một cuộc hội thoại trong thư mục của tài khoản khác. Paradev là một ứng dụng desktop để chạy nhiều coding agent, trong đó đổi tài khoản là một trong các tính năng.

Tóm lại: ccam hợp nhất nếu bạn dùng Claude Code trong terminal với nhiều tài khoản và muốn dùng miễn phí, không cần đăng ký và, theo mặc định, không có gì chạy kèm. Paradev hợp hơn nếu bạn muốn một ứng dụng cho Claude Code, Codex và các agent khác. Công cụ hoán đổi thông tin đăng nhập hợp nếu bạn muốn một phiên đang chạy đổi tài khoản trước khi chạm giới hạn. Xem [Công cụ nào phù hợp?](#which-one-fits) để biết chi tiết.

## Hoán đổi một thông tin đăng nhập hay dùng thư mục riêng?

Cách **hoán đổi thông tin đăng nhập** giữ một bộ cài đặt, máy chủ MCP và lịch sử duy nhất, vì chỉ có một thư mục. Đổi tài khoản nhanh, và một phiên đang chạy có thể nhận thông tin đăng nhập mới, dù các phiên bản Claude Code gần đây có thể giữ phiên đó lại cho đến khi bạn xác nhận đổi tài khoản. Nhưng mỗi lúc chỉ một tài khoản hoạt động, chung cho mọi terminal và trình soạn thảo.

Để hoán đổi, công cụ giữ một bản sao thông tin đăng nhập của mọi tài khoản khác rồi ghi bản đó vào đúng chỗ. Mỗi lần gia hạn thông tin đăng nhập, Claude Code lại thay refresh token bên trong, nên từng bản sao đã lưu phải luôn khớp với các phiên đang chạy. Tài khoản bị đăng xuất hoặc phải `/login` lại sau khi đổi là một trong những lỗi mà các dự án này phải sửa nhiều nhất.

**Thư mục riêng** là cách mà [tài liệu của Claude Code mô tả](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Tài khoản nào cũng giữ trạng thái đăng nhập, và bạn có thể chạy song song một phiên công việc với một phiên cá nhân. Thông tin đăng nhập của mỗi tài khoản nằm yên trong thư mục riêng, nơi Claude Code gia hạn thông tin này như thường lệ. Cái giá phải trả là mỗi thư mục bắt đầu với cài đặt, máy chủ MCP và lịch sử riêng, trừ khi có công cụ giúp dùng chung.

## So sánh các công cụ

Thông tin lấy từ tài liệu và mã nguồn của chính từng dự án vào ngày 26 tháng 12 năm 2026. Không công cụ nào khác được cài đặt hay chạy thử cho trang này.

| Công cụ | Cách tiếp cận | Nhiều tài khoản cùng lúc | Mức sử dụng 5 giờ và hàng tuần | Khi chạm giới hạn | Nền tảng |
| --- | --- | --- | --- | --- | --- |
| ccam | Thư mục riêng | Có | Có, `ccam usage` | Thông báo trên màn hình, khi có plugin ccam; `ccam next --auto --continue` chuyển cuộc hội thoại sang tài khoản còn nhiều hạn mức nhất, dù có dùng chung lịch sử hay không; `/ccam:switch` chuyển sang tài khoản bạn nêu tên hoặc tài khoản kế tiếp; `auto_switch` (tùy chọn, Linux, macOS) tự chuyển; `ccam --fallback` chạy lại tác vụ `-p`; `ccam pick` chia worker cho các tài khoản | Linux, macOS, Windows |
| [Paradev](https://paradev.com) | Ứng dụng desktop; một thư mục cho mỗi tài khoản, hoặc thông tin đăng nhập lưu trong router của Paradev | Có | Có, trong ứng dụng | Tài khoản Local: agent mới khởi động trên tài khoản đầu tiên còn hạn mức theo thứ tự của bạn, và trong cuộc hội thoại đã dừng bạn chọn **Switch account**; tài khoản Managed: router của Paradev thử lần lượt theo thứ tự | macOS; Linux (thử nghiệm) |
| [claude-swap](https://github.com/realiti4/claude-swap) | Hoán đổi thông tin đăng nhập; thư mục riêng với `cswap run` | Có, với `cswap run` | Có | `cswap auto` đổi thông tin đăng nhập khi chạm ngưỡng (mặc định 90%); phiên đang chạy tiếp tục sau khi bạn xác nhận, hoặc không hỏi nếu bạn tắt bước kiểm tra đó | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Thư mục riêng; proxy cục bộ cho các tài khoản gộp pool | Có | Một phần: ứng dụng thanh menu macOS của CCS; với tài khoản proxy còn có một lệnh và dashboard web | Các tài khoản thêm vào proxy tiếp quản lẫn nhau; tài khoản có thư mục riêng thì không | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Thư mục riêng | Có | Có | Các route chọn tài khoản còn hạn mức trước khi `clausona run` bắt đầu, có thể chờ đến lần đặt lại, và giao cho mỗi worker một tài khoản khác nhau; phiên đang chạy giữ nguyên | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Hoán đổi thông tin đăng nhập; thư mục riêng với `clauth start` | Có, với `clauth start` | Có | Chuỗi tài khoản dự phòng (tùy chọn) đổi ngay trước khi chạm giới hạn, khi ứng dụng terminal hoặc daemon của clauth đang chạy | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Hoán đổi thông tin đăng nhập, hoặc dùng hồ sơ tách biệt | Có, với hồ sơ tách biệt | Có | `caam run` chạy lại các lệnh không tương tác trên tài khoản khác | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Hoán đổi thông tin đăng nhập và bọc lệnh `claude` | Không, chỉ một tài khoản hoạt động | Có | Hoán đổi thông tin đăng nhập, khởi động lại Claude Code rồi làm tiếp cùng cuộc hội thoại | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Hoán đổi thông tin đăng nhập | Không | Có | Tùy chọn đổi khi chạm ngưỡng | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Hoán đổi thông tin đăng nhập | Không | Có | Tùy chọn đổi khi đạt 100% | macOS |

ccswap là một bản fork của claude-swap, quản lý thêm cả thông tin đăng nhập Codex. [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) và [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) cũng cho mỗi tài khoản một thư mục riêng. Một số công cụ trong danh sách còn hỗ trợ các coding agent khác như Codex hoặc Gemini.

## Giá và giấy phép

| Công cụ | Giá | Giấy phép | Phải đăng ký với nhà phát triển |
| --- | --- | --- | --- |
| ccam | Miễn phí, đủ mọi tính năng | MIT | Không |
| Paradev | Gói Free: ứng dụng desktop, dòng lệnh và workspace cục bộ, với nhiều tài khoản. [Gói trả phí](https://paradev.com/pricing): Pro $20 mỗi người dùng mỗi tháng ($16 nếu trả theo năm) thêm truy cập từ xa, ứng dụng điện thoại, tự động hóa và workspace trên cloud; Team $60 ($54 nếu trả theo năm); Ultra $200; Enterprise theo yêu cầu | MIT | Có, bằng GitHub hoặc Google, kể cả với gói Free |
| claude-swap, CCS, clausona, clauth, CCSwitcher | Miễn phí | MIT | Không |
| CAAM | Miễn phí | MIT kèm một điều khoản bổ sung (rider) không cấp quyền nào cho OpenAI hay Anthropic | Không |
| cux | Miễn phí | GPL-3.0 | Không |
| Claude Switcher | Miễn phí | MIT theo README của công cụ; kho mã không có tệp giấy phép | Không |

Trong mọi trường hợp, gói đăng ký Claude của bạn vẫn trả cho Anthropic. Không công cụ nào trên trang này đã bao gồm mức sử dụng Claude.

## Từng tính năng một

"–" nghĩa là cả tài liệu lẫn mã nguồn đều không cho thấy tính năng đó. Điều kiện ghi ngay trong ô.

| Tính năng | ccam | Paradev | claude-swap | CCS | clausona | clauth | CAAM | cux | CCSwitcher | Claude Switcher |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Nhiều tài khoản cùng lúc | Có | Có | Có | Có | Có | Có | Có | Không | Không | Không |
| Tự chuyển một phiên đang chạy | Tùy chọn, ở giới hạn (Linux, macOS) | Tài khoản Managed, qua router | Tùy chọn | Tài khoản proxy | – | Tùy chọn | Tùy chọn, trong tmux hoặc WezTerm | Có | Tùy chọn | Tùy chọn |
| Chuyển phiên đang chạy trước khi chạm giới hạn | Không | – | Có | – | – | Có | – | Với ngưỡng thấp hơn | Có | – |
| Cùng cuộc hội thoại trên tài khoản kế tiếp | Có, dưới dạng bản sao nếu không dùng chung lịch sử | Có | Có | Khi dùng chung lịch sử | Khi dùng chung lịch sử | Có | Khi dùng chung lịch sử | Có | Có | Có |
| Chạy lại tác vụ `claude -p` khi chạm giới hạn | Có | – | – | – | – | – | Có | – | – | – |
| Chọn tài khoản còn hạn mức cho agent hoặc script mới | Có, theo mức sử dụng | Có, theo thứ tự của bạn | Có, bằng cách đổi thông tin đăng nhập | Tài khoản proxy | Có, theo mức sử dụng | Có | Có, theo mức sử dụng | – | – | – |
| Chọn mục mà các tài khoản dùng chung | Từng mục, theo nhóm | Danh sách cố định | Cài đặt và lịch sử | Cài đặt và lịch sử | Lịch sử | Tất cả hoặc không gì | Tiện ích mở rộng, từng mục | Một thư mục | Một thư mục | Một thư mục |
| Tài khoản riêng cho từng thư mục dự án | Có | – | Có | – | Có | – | Có | Có | – | – |
| API key | Có | Có | Có, nhưng không với `cswap run` | Có | Có | Có | Có | – | – | – |
| Số token hoặc chi phí | Số token; chi phí qua ccusage | Cả hai | Số token | Cả hai | Cả hai | Cả hai | Cả hai | Số token | Cả hai | – |
| Coding agent khác | Không | Codex và nhiều agent khác | Không | Codex, Droid | Codex | Codex | Codex, Gemini và nhiều agent khác | – | Không | Codex |
| Giao diện ngoài dòng lệnh | Bảng điều khiển trên terminal, thanh menu qua SwiftBar | Ứng dụng desktop | Dashboard trên terminal, thanh menu | Dashboard web, thanh menu | Dashboard trên terminal | Dashboard trên terminal | Dashboard trên terminal và web | – | Thanh menu, widget | Thanh menu |
| Tạo git worktree cho mỗi agent | Chỉ phiên Remote Control | Có | Chỉ phiên Remote Control | – | Với plugin đi kèm | – | – | – | – | – |
| Đầu ra JSON cho script | Có | Có | Có | Có | Có | Có | Có | Một số lệnh | – | – |

## Mỗi công cụ có gì nổi bật, và ccam có không

| Công cụ | Điểm nổi bật | Trong ccam |
| --- | --- | --- |
| Paradev | Một cửa sổ cho nhiều agent: worktree cho mỗi tác vụ, diff và pull request, workspace trên cloud, ứng dụng điện thoại, tự động hóa | Nhiều tài khoản, mức sử dụng của chúng, thiết lập và lịch sử dùng chung: có. Từ điện thoại: qua [Remote Control của Claude Code](/guides/remote-control). Worktree, diff, workspace trên cloud và tự động hóa: không |
| claude-swap | Đổi trước khi chạm giới hạn; một cửa sổ Claude Desktop cho mỗi tài khoản; xuất và nhập tài khoản | Một cửa sổ Claude Desktop cho mỗi tài khoản, với `ccam desktop` (macOS, Windows; thử nghiệm). Chỉ chuyển phiên sau khi chạm giới hạn; không xuất được tài khoản |
| CCS | Mô hình của bên thứ ba và mô hình cục bộ, dashboard web, proxy dàn trải các yêu cầu | [Tài khoản API key](/features/api) cho các endpoint theo định dạng của Anthropic, bảng điều khiển trên terminal; không có proxy |
| clausona | Route chọn tài khoản cho mỗi lần chạy, bật hoặc tắt máy chủ MCP theo từng tài khoản, plugin chạy cả loạt worker | `ccam pick` và `ccam next --auto` chọn theo mức sử dụng, nhóm quyết định tài khoản nào nhận máy chủ MCP, [`ccam agent`](/features/agent) chạy subagent trên các tài khoản khác |
| clauth | Chuỗi tài khoản dự phòng, chuyển một prompt sang tài khoản khác ngay trong Claude Code, câu hỏi về quyền hiện trên điện thoại | `auto_switch` sau khi chạm giới hạn, `ccam agent`; từ điện thoại qua Remote Control |
| CAAM | Nhiều agent, chạy lại `claude -p`, cooldown và điểm sức khỏe, đồng bộ qua SSH | Chạy lại bằng `--fallback`, và bản ghi giới hạn giúp bỏ qua tài khoản đã đầy; không có agent khác, không đồng bộ |
| cux | Tự làm tiếp một phiên đã dừng, pool tài khoản cho từng dự án, chạy lại sau lỗi API | `auto_switch`, và [một tài khoản cho mỗi thư mục](/features/folder); không có pool, không chạy lại sau lỗi API |
| CCSwitcher, Claude Switcher | Mức sử dụng và đổi tài khoản trên thanh menu macOS | Mức sử dụng trong terminal, [bảng điều khiển](/features/dashboard) và dòng trạng thái của Claude Code, và trên thanh menu với `ccam menubar`, lệnh này cần SwiftBar |

## Orca, T3 Code và cc-switch

Ba ứng dụng desktop này làm được nhiều hơn hẳn việc đổi tài khoản, nên không có trong các bảng ở trên. Cả ba đều miễn phí, theo giấy phép MIT và chạy trên macOS, Windows và Linux. Thông tin lấy từ tài liệu và mã nguồn của chính các dự án vào ngày 2026-12-26; không công cụ nào được cài đặt hay chạy thử.

- **[Orca](https://github.com/stablyai/orca)** chạy nhiều loại agent trong một cửa sổ, kèm ứng dụng trên điện thoại. Mỗi tài khoản Claude bạn thêm có thư mục riêng, và việc chọn tài khoản khác chỉ áp dụng cho phiên mới. Orca hiển thị mức sử dụng của mọi tài khoản và có thể chuyển một phiên sang tài khoản kế tiếp khi chạm giới hạn; tài liệu mô tả tính năng này cho Codex, còn mã nguồn hỗ trợ cả Claude. Orca gửi dữ liệu sử dụng gắn với mã định danh ngẫu nhiên, trừ khi bạn tắt đi.
- **[T3 Code](https://github.com/pingdotgg/t3code)** điều khiển Claude Code, Codex và các agent khác từ máy tính, trình duyệt hoặc điện thoại. Để dùng tài khoản Claude thứ hai, bạn tạo một thư mục, đăng nhập trong đó bằng `CLAUDE_CONFIG_DIR` rồi thêm vào phần cài đặt. Cuộc hội thoại ở lại với thư mục nơi nó bắt đầu, và ứng dụng cố ý không có tính năng tự động đổi tài khoản. T3 Code gửi một số dữ liệu sử dụng, trừ khi bạn tắt đi.
- **[cc-switch](https://github.com/farion1231/cc-switch)** đổi nhà cung cấp và mô hình mà Claude Code, Codex và các công cụ khác dùng. Với nhiều gói đăng ký Claude, cc-switch hoặc hoán đổi thông tin đăng nhập cho mọi terminal và trình soạn thảo cùng lúc, hoặc mở một terminal trong thư mục riêng của một tài khoản. Ứng dụng hiển thị hạn mức còn lại của gói đăng ký, và theo thiết kế không đổi tài khoản khi một tài khoản sắp hết.

ccam chỉ lo phần tài khoản, ngay trong terminal bạn đang dùng: ccam dùng chung thiết lập theo từng mục, tiếp tục cuộc hội thoại bằng tài khoản khác và chọn tài khoản cho script. Nếu muốn một ứng dụng bao quanh các agent, hãy chọn Orca hoặc T3 Code; nếu thường xuyên đổi nhà cung cấp và mô hình, hãy chọn cc-switch.

## Paradev hay ccam?

Paradev (trước đây là Superset) là một workspace, còn ccam là một công cụ khởi chạy. Cả hai đều có thể cho mỗi tài khoản một thư mục riêng, hiển thị mức sử dụng 5 giờ và hàng tuần của mọi tài khoản, dùng chung cài đặt, tiện ích mở rộng và máy chủ MCP, và làm tiếp một cuộc hội thoại bằng tài khoản khác. Hai bên khác nhau ở các điểm sau:

- **Nơi bạn làm việc.** Thứ tự tài khoản của Paradev áp dụng cho agent khởi động qua Paradev: trong ứng dụng, trong các terminal của nó hoặc bằng dòng lệnh của nó. ccam chạy trong mọi terminal và trong script, kể cả trên Windows.
- **Khi chạm giới hạn.** Với tài khoản Local, Paradev khởi động agent mới trên tài khoản đầu tiên còn hạn mức theo thứ tự của bạn, và bạn tự chuyển cuộc hội thoại đã dừng. Với tài khoản Managed, router của Paradev thử lần lượt theo thứ tự. ccam chọn theo hạn mức còn lại của từng tài khoản, chạy lại tác vụ `claude -p` bằng `--fallback`, và tự chuyển một phiên đã dừng nếu bạn bật `auto_switch` (Linux, macOS).
- **Thông tin đăng nhập nằm ở đâu.** Biểu mẫu thêm tài khoản của Paradev mặc định chọn **Managed**, kiểu này lưu thông tin đăng nhập trong router của Paradev để dùng được cả trong workspace trên cloud. Theo [ghi chú dành cho nhà phát triển của Paradev](https://github.com/ParadevAI/Paradev/blob/4e4809569259cf7e92ab67707d2b4f73b6a220aa/docs/agent-tooling.md), yêu cầu của Claude Code khi đó đi qua router này, mặc dù phần câu hỏi thường gặp của Paradev nói rằng Paradev không bao giờ làm proxy cho các lần gọi mô hình. **Local** giữ thông tin đăng nhập trên máy của bạn. Với ccam, thông tin đăng nhập luôn nằm trên máy của bạn, và yêu cầu đi thẳng tới endpoint của tài khoản.
- **Dùng chung.** Paradev dùng chung một danh sách cố định. Trong ccam, bạn chọn từng mục và từng tài khoản.
- **Đăng ký và dữ liệu đo từ xa.** Paradev cần đăng nhập và gửi dữ liệu sử dụng trừ khi bạn tắt. ccam không có cả hai.
- **Mọi thứ quanh agent.** Worktree, diff, pull request, trình duyệt, workspace trên cloud và ứng dụng điện thoại có trong Paradev, còn ccam thì không.

## Cấu tạo của từng công cụ

| Công cụ | Viết bằng | Trong lúc Claude Code chạy | Sao chép thông tin đăng nhập giữa các nơi | Những gì các tài khoản dùng chung được |
| --- | --- | --- | --- | --- |
| ccam | Go, một tệp thực thi tĩnh | Theo mặc định không có gì: ccam tự thay mình bằng `claude` (trên Windows, nơi không làm được việc này, ccam chờ Claude Code thoát); khi bật `relay` hoặc `auto_switch`, ccam tiếp tục chạy song song với các phiên tương tác, còn với `--fallback` và `ccam agent`, ccam vẫn là tiến trình cha | Không | Nhóm: mỗi nhóm nêu các mục dùng chung và các tài khoản thành viên; một tài khoản có thể thuộc nhiều nhóm |
| Paradev | TypeScript, ứng dụng desktop (Electron) | Ứng dụng và dịch vụ nền của nó; tài khoản Managed thêm router của Paradev | Tài khoản Local: không; tài khoản Managed được lưu trong router | Một danh sách cố định lấy từ `~/.claude`: cài đặt, `CLAUDE.md`, tiện ích mở rộng, máy chủ MCP, lịch sử |
| claude-swap | Python 3.12+, cài bằng uv hoặc pipx | Không có gì với `cswap run` (trên Windows thì chờ Claude Code); `cswap auto` và ứng dụng trên thanh menu thì vẫn chạy | Có, khi hoán đổi thông tin đăng nhập và vào các thư mục của `cswap run` | Với `cswap run`: cài đặt, `CLAUDE.md`, skill, lệnh, agent và rule đi cùng nhau, không gồm plugin; có thể tắt lịch sử; máy chủ MCP được sao chép ở mỗi lần khởi động |
| CCS | Node.js 18+ hoặc Bun | CCS vẫn là tiến trình cha; pool tài khoản thêm một proxy cục bộ | Không với các thư mục tài khoản của CCS; pool tài khoản giữ thông tin đăng nhập riêng | Dùng chung hoặc cục bộ theo từng tài khoản, lịch sử trong các nhóm ngữ cảnh; máy chủ MCP được sao chép |
| clausona | TypeScript, Node.js 20+ | `claude` thông thường chạy qua một hàm shell; `clausona run` giữ Node làm tiến trình cha; sau mỗi lần thoát còn một tiến trình Node chạy nền | Không, nhưng tự gia hạn token của các tài khoản không hoạt động để đọc mức sử dụng | Mọi thứ trừ các tệp riêng của từng tài khoản, lấy từ một tài khoản chính; cuộc hội thoại tùy chọn; máy chủ thêm bằng `claude mcp add` không được dùng chung |
| clauth | Rust | Với `clauth start`, clauth vẫn là tiến trình cha; ứng dụng terminal hoặc daemon của clauth dùng để tự động đổi tài khoản | Có, khi hoán đổi thông tin đăng nhập | Toàn bộ `~/.claude`, hoặc không gì cả |
| CAAM | Go | Tùy chế độ; có daemon tùy chọn | Có, ở chế độ vault và shallow | Tùy chế độ: một thư mục, các tiện ích mở rộng được chọn, hoặc lịch sử dùng chung với cài đặt riêng |
| cux | Go | Một lớp bọc nằm quanh `claude` | Có | Mọi thứ: chỉ một thư mục |
| CCSwitcher, Claude Switcher | Ứng dụng macOS (Swift, Python) | Ứng dụng trên thanh menu | Có | Mọi thứ: chỉ một thư mục |

## Tốc độ và dung lượng

Chỉ ccam được đo cho trang này. Các con số còn lại do từng dự án tự công bố và đo những thứ khác nhau, nên không dùng để xếp hạng các công cụ. Dung lượng tải xuống là của bản phát hành mới nhất vào ngày 26 tháng 12 năm 2026.

| Công cụ | Tốc độ do dự án công bố | Dung lượng tải xuống |
| --- | --- | --- |
| ccam | Thêm khoảng 4 ms mỗi lần khởi động | 4–5 MB |
| Paradev | – | 240–275 MB |
| claude-swap | – | Gói Python; cần Python |
| CCS | – | Gói npm; cần Node.js hoặc Bun |
| clausona | Một phần mười giây hoặc hơn khi chính clausona khởi động; `claude` thông thường thường khởi động từ một script lưu đệm mà không qua clausona | 1,5 MB; cần Node.js |
| clauth | – | 21–30 MB |
| CAAM | Khoảng 50 ms để đổi thông tin đăng nhập | 11–12 MB, đã nén |
| cux | Khoảng 2 giây để khởi động lại Claude Code trên tài khoản kế tiếp | 6,5–7 MB |
| CCSwitcher | – | 7,5 MB |
| Claude Switcher | – | 16 MB |

## Điểm mạnh của ccam

### Thông tin đăng nhập nằm yên nơi Claude Code đặt

ccam không bao giờ sao chép thông tin đăng nhập Claude từ nơi này sang nơi khác. Thông tin đăng nhập của mỗi tài khoản nằm trong thư mục riêng, hoặc trên macOS là trong mục Chuỗi khóa (Keychain) riêng của thư mục đó, và chính Claude Code là chương trình gia hạn thông tin đó. Không có bản sao đã lưu nào có thể bị lệch. Một `~/.claude` có sẵn đăng ký bằng `ccam import` vẫn giữ mục Chuỗi khóa mà lệnh `claude` thông thường dùng, nên dù chạy theo cách nào, tài khoản vẫn giữ trạng thái đăng nhập.

ccam chỉ gia hạn token đã hết hạn trên bảng điều khiển và bằng `ccam usage --refresh`. Với thông tin đăng nhập trong Chuỗi khóa (Keychain) của macOS, ccam khởi động Claude Code trong chốc lát và để Claude Code gia hạn token. Thông tin đăng nhập nào khác thì ccam tự gia hạn, trừ trong một `~/.claude` đã nhập: ccam lấy khóa trước, và từ chối gia hạn nếu tài khoản đó đang chạy, bất kể Claude Code khởi động theo cách nào (kể cả phiên chạy nền và daemon của chúng), hoặc nếu chính Claude Code đang gia hạn thông tin đăng nhập đó, nên ccam không bao giờ xoay vòng token trong lúc một phiên vẫn đang dùng token đó.

### Theo mặc định, không có gì chạy chen giữa bạn và Claude Code

ccam đọc một tệp, kiểm tra các liên kết rồi tự thay mình bằng `claude` (`exec`). Theo mặc định, trong lúc bạn làm việc không có tiến trình ccam, lớp bọc, proxy hay daemon nào: đầu vào chuẩn, tín hiệu và mã thoát thuộc về Claude Code, và các yêu cầu của Claude Code đi thẳng tới Anthropic. Windows không cho thay thế một tiến trình, nên trên Windows, ccam khởi động Claude Code với cùng console rồi chờ mã thoát, ngoài ra không làm gì khác. Với `relay = true` hoặc `auto_switch = true`, ccam cũng tiếp tục chạy theo cách đó song song với các phiên tương tác, để có thể làm tiếp một cuộc hội thoại trên tài khoản khác; các yêu cầu của Claude Code vẫn đi thẳng tới Anthropic.

Khởi động một tài khoản theo cách này chỉ thêm khoảng 4 ms, dưới 6 ms ở phân vị thứ 95, với bộ nhớ đỉnh 12 MB ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) với hyperfine, 300 lần chạy). Trên cùng chiếc máy tính xách tay đó, riêng việc khởi động trình thông dịch Python đã mất 13 ms, còn Node.js mất 31 ms, trước khi chương trình kịp làm gì.

### Nhóm quyết định những gì được dùng chung

Máy chủ MCP, `settings.json`, `CLAUDE.md`, tiện ích mở rộng (agent, lệnh, skill, plugin) và lịch sử hội thoại là năm mục riêng biệt. Mỗi nhóm nêu rõ các mục nhóm dùng chung và các tài khoản thuộc nhóm, nên hai tài khoản công việc có thể dùng chung lịch sử trong nhóm `work` trong khi tài khoản cá nhân giữ lịch sử riêng, và cả ba cùng dùng chung các máy chủ MCP qua nhóm `default`. `ccam group set work --add memory` cập nhật mọi tài khoản trong nhóm bằng một kế hoạch; [bảng điều khiển](/features/dashboard) cũng làm được như vậy bằng các ô đánh dấu, và làm mờ mục nào mà một tài khoản đã nhận từ nhóm khác.

- Máy chủ MCP được truyền bằng `--mcp-config` khi khởi động, nên theo mặc định, lần khởi động không bao giờ đụng tới `.claude.json`, tệp mà Claude Code ghi lại trong lúc chạy. ccam chỉ ghi vào tệp này ở những bước có nói rõ, dưới khóa của Claude Code và có bản sao lưu: cho Remote Control sau khi hỏi, khi một tài khoản rời hoặc quay lại dùng chung MCP, khi `ccam mcp` thay đổi những máy chủ đã được sao chép vào đó, khi bạn sao chép máy chủ từ `~/.claude`, và cho `ccam mcp import`. `ccam mcp add` thêm một máy chủ một lần cho cả nhóm.
- Các mục còn lại là liên kết tới thư mục của nhóm, nên thay đổi ở một tài khoản hiện ra ngay ở các tài khoản khác. Không có gì phải sao chép khi khởi động.
- Thông tin đăng nhập, `.claude.json` và trạng thái lúc chạy không bao giờ được dùng chung.

### Mọi thay đổi đều hiện ra trước và được sao lưu

`ccam group` và `ccam migrate` in kế hoạch ra và hỏi trước khi di chuyển bất cứ thứ gì. Khi một tệp ở tài khoản khác với tệp của nhóm, bạn chọn: giữ bản của nhóm, dùng bản của bạn, hoặc gộp JSON; với thư mục thì bản của nhóm được giữ lại và kế hoạch nêu tên các tệp khác nhau. Bản gốc được đưa vào `.ccam-backup/<time>/`. Tài khoản bị xóa được đăng xuất, và thư mục tài khoản được chuyển vào một thư mục thùng rác. Tệp được thay bằng một thao tác đổi tên duy nhất, nên dù quá trình ghi bị gián đoạn, tệp cũ vẫn còn nguyên. `--dry-run` cho thấy trước các thao tác khởi động, dùng chung, sao chép thiết lập, lệnh tắt, cập nhật và sửa chữa sẽ làm gì. `ccam doctor --fix` sửa liên kết hỏng và quyền truy cập sai.

### Cùng một cuộc hội thoại trên tài khoản kế tiếp

`ccam next --auto --continue` hỏi mức sử dụng của mọi tài khoản cùng lúc, mở tài khoản còn nhiều hạn mức nhất và làm tiếp cuộc hội thoại. Khi dùng chung lịch sử, đó vẫn là cùng một cuộc hội thoại; nếu không, Claude Code sao chép cuộc hội thoại sang tài khoản mới (`--resume <file> --fork-session`), và ccam cho biết câu trả lời đầu tiên phải đọc lại bao nhiêu token.

Khi một phiên dừng vì chạm giới hạn, hook của plugin ccam hiện thông báo trong những terminal hỗ trợ thông báo, và `/ccam:switch` chuyển cuộc hội thoại sang tài khoản khác. Theo mặc định, bạn quyết định khi nào đổi. Khi bật `auto_switch` (Linux, macOS), ccam tự chuyển phiên, nhưng chỉ sau khi Claude Code đã dừng phiên ở giới hạn, và chỉ sang một tài khoản cùng loại với tài khoản đang rời đi: một seat khác của cùng tổ chức, hoặc một gói cá nhân khác ([chi tiết](/features/auto-switch)).

Không có gì theo dõi mức sử dụng của bạn trong nền, và theo mặc định, các lựa chọn theo mức sử dụng chỉ diễn ra trong cùng một tổ chức Team hoặc Enterprise, hoặc giữa các gói cá nhân, miễn là ccam biết gói của cả hai tài khoản, nên cuộc hội thoại của công ty không vô tình rơi vào tài khoản cá nhân. Với `ccam statusline`, dòng trạng thái gợi ý lệnh khi một tài khoản đạt 90%.

Script không thể chờ bạn, nên `ccam --fallback work -p "…"` tự đổi tài khoản thay cho script: khi tài khoản chạm giới hạn, đúng lệnh đó chạy lại bằng tài khoản còn nhiều hạn mức nhất, và chỉ đầu ra của lần chạy đã hoàn tất được in ra. Lỗi nào không phải do giới hạn sử dụng thì được chuyển tiếp nguyên trạng. Với các worker chạy song song, `ccam pick` giao cho mỗi worker một tài khoản khác nhau còn hạn mức, và cả hai lệnh đều thoát với mã 75 khi không tài khoản nào còn hạn mức.

### Đúng tài khoản cho từng thư mục

`ccam folder work ~/code/company` khiến mọi lần khởi động không nêu tên tài khoản bên trong thư mục đó dùng `work`, còn các dự án khác vẫn dùng tài khoản mặc định. Thiết lập này nằm trong chính tệp `config.toml` mà lần khởi động nào cũng đọc, nên không tốn thêm thời gian.

### Một tệp thực thi, tải xuống có kiểm tra

ccam là một tệp thực thi tĩnh khoảng 12 MB, không cần cài thêm môi trường chạy nào, cho Linux, macOS và Windows. Các script cài đặt (`install.sh`, `install.ps1`) và `ccam update` kiểm tra mọi tệp tải xuống với mã băm SHA-256 của bản phát hành, và ccam không bao giờ cập nhật mà không hỏi. ccam không thu thập dữ liệu đo từ xa (telemetry): các yêu cầu duy nhất ccam gửi đi là lượt tra cứu mức sử dụng các tài khoản của bạn tới Anthropic, chạy song song với thời gian chờ tối đa 3 giây và bộ nhớ đệm 60 giây, các lượt gia hạn thông tin đăng nhập đã hết hạn trên bảng điều khiển và bằng `ccam usage --refresh`, lượt bảng điều khiển hỏi GitHub về bản phát hành mới hơn khi mở, và các lượt tải xuống mà bạn yêu cầu. Với `usage_source = "claude"`, ngay cả các lượt tra cứu đó cũng đi qua Claude Code, và ccam không gửi token nào.

## Những điểm công cụ khác làm được nhiều hơn

- Paradev là cả một workspace: tạo worktree, hiển thị diff và pull request, chạy agent trên cloud và có ứng dụng điện thoại. ccam chỉ chạy Claude Code.
- claude-swap, clauth và CCSwitcher có thể đổi thông tin đăng nhập ngay dưới một phiên đang chạy trước khi tài khoản chạm giới hạn, còn cux theo mặc định khởi động lại phiên trên tài khoản kế tiếp. ccam đổi tài khoản cho các lần chạy `-p` bằng `--fallback`, và chỉ tự chuyển một phiên tương tác khi bật `auto_switch` (Linux, macOS) và sau khi Claude Code đã dừng phiên đó ở giới hạn; ngoài trường hợp này, bạn tự chuyển, với thông báo khi chạm giới hạn và `/ccam:switch`.
- Trên Windows chưa bật Developer Mode, ccam dùng chung được thư mục nhưng không dùng chung được tệp đơn lẻ như `settings.json` (khi đó lần `ccam add` đầu tiên chỉ dùng chung máy chủ MCP và tiện ích mở rộng); trong trường hợp này, claude-swap và CCS sao chép các tệp đó.
- CCSwitcher, Claude Switcher, claude-swap và CCS có ứng dụng thanh menu macOS riêng; menu của ccam cần SwiftBar.
- Paradev, CCS, clausona, CAAM, clauth, ccswap và Claude Switcher còn quản lý cả Codex và các coding agent khác.
- clausona còn bật, tắt máy chủ MCP theo từng tài khoản (ccam quyết định việc này theo nhóm), tự theo dõi chi phí token cục bộ (ccam đếm token bằng `ccam tokens` và giao chi phí cho [ccusage](https://ccusage.com): `ccam ccusage`), và kèm theo các plugin Claude Code chạy cả loạt worker trong tmux và các terminal khác.
- CAAM, CCSwitcher và Claude Switcher cài được bằng Homebrew, còn clauth và CAAM có ký mã băm của bản phát hành. ccam cũng cài được bằng Homebrew, và kiểm tra mã băm nhưng không có chữ ký.

## Công cụ nào phù hợp?

Không công cụ nào hợp với mọi người. Để chạy nhiều tài khoản Claude Code từ terminal, chúng tôi khuyên dùng ccam, và chính chúng tôi làm ra ccam, nên hãy đối chiếu các bảng với nhu cầu của bạn.

- **ccam**: các tài khoản chạy song song, một bộ thiết lập dùng chung, cùng cuộc hội thoại trên tài khoản kế tiếp và, theo mặc định, không có gì chạy kèm Claude Code. Miễn phí, không cần đăng ký, trên Linux, macOS và Windows.
- **Paradev**: nhiều loại agent trong một ứng dụng desktop, có worktree và review code, trên macOS. Miễn phí cho việc làm cục bộ; truy cập từ xa, ứng dụng điện thoại và cloud thì trả phí.
- **claude-swap, clauth hoặc CCSwitcher**: một phiên đang chạy đổi tài khoản trước khi chạm giới hạn. claude-swap và clauth cũng chạy song song được các tài khoản; CCSwitcher là ứng dụng thanh menu macOS với một tài khoản hoạt động.
- **CCS**: mô hình của bên thứ ba và mô hình cục bộ bên cạnh các tài khoản Claude, và Codex.
- **clausona, clauth hoặc CAAM**: quản lý cả tài khoản Codex, từ terminal.
- **[Alias đơn giản của shell](/compare/aliases)**: hai tài khoản, không dùng chung gì.

Bạn có được dùng nhiều hơn một tài khoản hay không phụ thuộc vào điều khoản áp dụng cho từng tài khoản. Hãy đọc các điều khoản đó trước khi bắt đầu.

**Seat của gói Team và Enterprise.** Tính năng tự động chọn tài khoản (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, phím `n` trên bảng điều khiển, và cả [`auto_switch`](/features/auto-switch) khi bạn bật) cũng chuyển qua lại giữa các seat của cùng một tổ chức Claude Team hoặc Enterprise. Việc này có thể vi phạm điều khoản của Anthropic. Hãy đọc [Câu hỏi thường gặp](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) và xác nhận lại với tổ chức của bạn cũng như với Anthropic trước khi dựa vào tính năng này.
