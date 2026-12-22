---
title: "Câu hỏi thường gặp"
metaTitle: "Hỏi đáp về ccam: dùng nhiều tài khoản Claude Code"
description: "Giải đáp về ccam, tài khoản Claude Code, giới hạn sử dụng, dùng chung, quyền riêng tư và các hệ điều hành được hỗ trợ."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "8a178916aab6"
---

## ccam có phải công cụ chính thức của Anthropic không?

Không. ccam là dự án mã nguồn mở không chính thức, không liên kết với Anthropic và không được Anthropic xác nhận. ccam dùng thiết lập `CLAUDE_CONFIG_DIR` mà [tài liệu của Claude Code mô tả](https://code.claude.com/docs/en/env-vars) để chạy song song nhiều tài khoản.

## Tôi có được phép dùng nhiều tài khoản Claude Code không?

Câu trả lời tùy vào điều khoản của từng tài khoản, và với tài khoản công việc thì tùy cả vào chính sách của tổ chức bạn: [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) của Anthropic cho Pro và Max, [Commercial Terms](https://www.anthropic.com/legal/commercial-terms) cho Team và Enterprise, và [Usage Policy](https://www.anthropic.com/legal/aup) cho mọi gói. Hãy đọc các điều khoản này trước khi dùng nhiều tài khoản. ccam không nâng, gộp hay che giấu giới hạn của tài khoản nào, và tài khoản nào cũng vẫn dừng ở giới hạn của riêng mình. Khi bạn yêu cầu, ccam chuyển công việc sang một tài khoản khác của bạn; nếu bạn bật [`auto_switch`](/features/auto-switch) (Linux và macOS), ccam tự chuyển khi chạm giới hạn. Trước khi dùng, hãy kiểm tra xem các tài khoản của bạn có được phép làm vậy không; quyết định là ở bạn.

**Seat của gói Team và Enterprise.** Tính năng tự động chọn tài khoản (`ccam next`, `--fallback`, `ccam pick`, [`ccam agent`](/features/agent), phím `n` trên bảng điều khiển và [`auto_switch`](/features/auto-switch) khi bạn bật) cũng chuyển qua lại giữa các seat của cùng một tổ chức Claude Team hoặc Enterprise. Trung tâm trợ giúp của Anthropic ghi rõ "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (mỗi seat của gói Team được giao cho đích danh một người, và chỉ người đó được dùng) và "Users can't route their work through another user's account to use that user's remaining usage" (người dùng không được chuyển công việc của mình qua tài khoản của người dùng khác để dùng phần hạn mức còn lại của người đó) ([gói Team](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); tương tự với [gói Enterprise](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)). Vì vậy, dùng tính năng tự động chọn tài khoản giữa các seat có thể vi phạm điều khoản của Anthropic. Có dùng tính năng này với seat hay không là do bạn quyết định: hãy xác nhận lại với tổ chức của bạn cũng như với Anthropic trước khi dựa vào tính năng này. Các gói cá nhân (Pro, Max) đã được nói đến ở đoạn trên.

## ccam có giúp vượt qua giới hạn sử dụng không?

Không vượt qua được giới hạn riêng của bất kỳ tài khoản nào: mỗi tài khoản vẫn giữ các giới hạn của mình và dừng lại ở đó, còn ccam không nâng, gộp hay che giấu các giới hạn này. ccam cho bạn thấy các giới hạn, và khi một tài khoản hết hạn mức, ccam giúp bạn làm tiếp trên một tài khoản khác của mình; khi bật `auto_switch`, ccam tự làm việc này (xem câu hỏi tiếp theo). Giữa các seat của cùng một tổ chức Team hoặc Enterprise, làm tiếp trên seat khác nghĩa là dùng phần hạn mức còn lại của seat đó. Trung tâm trợ giúp của Anthropic không cho phép dùng như vậy với seat của người dùng khác (xem mục Seat của gói Team và Enterprise ở trên).

## ccam có tự đổi tài khoản khi một phiên chạm giới hạn không?

Chỉ khi bạn bật tính năng này, bằng cách đặt `auto_switch = true` ở đầu `~/.config/ccam/config.toml` (Linux và macOS; mặc định tắt và đang thử nghiệm). Khi đó, nếu Claude Code dừng một phiên tương tác (do ccam khởi động) vì chạm giới hạn 5 giờ, hàng tuần, Opus, Sonnet hoặc Fable, ccam kết thúc phiên đó và làm tiếp cuộc hội thoại bằng một tài khoản khác của bạn còn hạn mức: một seat khác của cùng tổ chức Team hoặc Enterprise, hoặc một gói cá nhân khác (Pro, Max). ccam không bao giờ đổi trước khi chạm giới hạn, không bao giờ theo dõi mức sử dụng của bạn trong nền, và không bao giờ chuyển công việc ra khỏi hay đưa vào một tổ chức Team hoặc Enterprise.

Với seat, ccam chuyển công việc của bạn từ seat này sang seat khác, và việc này có thể vi phạm điều khoản của Anthropic (xem mục Seat của gói Team và Enterprise ở trên). Với gói cá nhân, điều khoản của Anthropic không nói rõ: Consumer Terms cấm truy cập Dịch vụ "through automated or non-human means" (bằng phương tiện tự động hoặc không phải con người) trừ khi Anthropic cho phép rõ ràng, mà mỗi lần chuyển, ccam gửi một tin nhắn thay cho bạn. Có bật tính năng này hay không là do bạn quyết định.

Trang [`auto_switch`](/features/auto-switch) liệt kê mọi điều kiện và chi phí của mỗi lần chuyển.

## Làm sao để dùng hai tài khoản Claude Code trên một máy tính?

Cho mỗi tài khoản một thư mục cấu hình riêng bằng `CLAUDE_CONFIG_DIR`. ccam làm việc này thay bạn: chạy `ccam add` cho từng tài khoản, rồi khởi động bằng `ccam personal` và `ccam work`, hoặc bằng lệnh tắt do bạn tự đặt tên, chẳng hạn `ccwork`. Trang [Thiết lập ban đầu](/docs/quick-start) hướng dẫn từng bước, còn bài [hướng dẫn](/guides/multiple-claude-code-accounts) chỉ thêm cách tự làm bằng tay.

## Làm sao để làm tiếp một cuộc hội thoại trên tài khoản khác?

Chạy `ccam next --continue` trong thư mục đó: lệnh này mang cuộc hội thoại gần nhất của thư mục sang tài khoản kế tiếp (thêm `--auto` để chọn tài khoản còn nhiều hạn mức nhất). Bên trong Claude Code, `/ccam:switch` của [plugin ccam](/docs/install#claude-code-plugin) cũng làm như vậy cho phiên bạn đang dùng. Khi hai tài khoản dùng chung lịch sử hội thoại (`ccam group set default --add history`, hoặc một nhóm riêng cho hai tài khoản: `ccam group add pair --items history --members work,side`), tài khoản mới mở đúng cuộc hội thoại đó; nếu không, Claude Code sao chép cuộc hội thoại vào lịch sử của tài khoản mới. Thêm `--brief` để tài khoản mới bắt đầu từ một bản tóm tắt ngắn thay vì toàn bộ cuộc hội thoại. Trang [Tiếp tục khi chạm giới hạn](/features/next) có đủ mọi tùy chọn.

## ccam có xem hay gửi thông tin đăng nhập của tôi đi không?

ccam không bao giờ dùng chung hay sao chép thông tin đăng nhập Claude của bạn giữa các tài khoản, và không bao giờ sao chép thông tin đăng nhập máy chủ MCP. ccam chỉ đọc access token của một tài khoản để hỏi endpoint mức sử dụng của Anthropic về mức sử dụng của chính tài khoản đó: cho `ccam usage`, bảng điều khiển, `ccam doctor` và việc chọn tự động (`ccam next --auto`, `ccam pick`, `ccam agent`, `--fallback`, và `auto_switch` khi một phiên chạm giới hạn). ccam chỉ gia hạn token đã hết hạn trên bảng điều khiển và bằng `ccam usage --refresh`, và để Claude Code gia hạn thông tin đăng nhập nằm trong Chuỗi khóa (Keychain) của macOS. Với `usage_source = "claude"`, ccam không gửi token đi đâu cả, và chỉ đọc thông tin đăng nhập đã lưu, tức tệp hoặc mục trong Chuỗi khóa (Keychain) của macOS, để biết thông tin đó còn dùng được không. `ccam ext` và `ccam doctor` đọc tên các máy chủ MCP mà tài khoản đã đăng nhập, không bao giờ đọc token. ccam không thu thập dữ liệu đo từ xa (telemetry). Ngoài các lượt tra cứu đó, yêu cầu duy nhất ccam tự gửi đi là khi bảng điều khiển hỏi GitHub xem có bản phát hành ccam mới hơn không, và yêu cầu này không mang theo thông tin gì về bạn hay các tài khoản của bạn.

## Làm sao để đăng nhập trên máy chủ từ xa?

Chạy `ccam add` hoặc `ccam login <name>` trong phiên SSH như bình thường. Claude Code chờ đăng nhập ở phía máy chủ, nên trình duyệt trên máy tính của bạn sẽ dừng ở một trang `http://localhost:<port>/callback?code=…` không tải được. Hãy sao chép địa chỉ đó từ trình duyệt và dán vào terminal: ccam chuyển địa chỉ cho Claude Code trên máy chủ, và Claude Code hoàn tất việc đăng nhập. Địa chỉ này chứa mã dùng một lần, vì vậy đừng chia sẻ cho ai.

## Các tài khoản của tôi được lưu ở đâu?

Trong `~/.local/share/ccam/profiles/<name>/`, mỗi tài khoản một thư mục. Trên macOS, riêng thông tin đăng nhập thì Claude Code giữ trong Chuỗi khóa, dưới một cái tên suy ra từ thư mục đó, nên trên hệ điều hành này `ccam rename` giữ nguyên tên cũ của thư mục.

## Thư mục ~/.claude có sẵn của tôi sẽ ra sao?

Không có gì thay đổi, trừ khi bạn chạy `ccam import` hoặc `ccam migrate`. Lệnh import đăng ký thư mục ngay tại chỗ, nên lệnh `claude` thông thường và `ccam <name>` vẫn dùng cùng một tài khoản và cùng cài đặt. `ccam migrate` sao chép cài đặt, `CLAUDE.md`, tiện ích mở rộng và máy chủ MCP của thư mục đó vào nhóm dùng chung `default`, và chỉ đọc chứ không sửa thư mục.

## ccam hỗ trợ những hệ điều hành nào?

Linux (Ubuntu, Debian, Fedora, Arch, Alpine và các bản phân phối khác), macOS cùng Windows 10 và 11, chạy trực tiếp hoặc bên trong WSL. Trên Windows, muốn dùng chung các tệp như `settings.json` thì cần bật Developer Mode. Thư mục dùng chung vẫn hoạt động khi chưa bật chế độ này, và khi đó lần `ccam add` đầu tiên tạo nhóm `default` chỉ gồm máy chủ MCP và tiện ích mở rộng ([dùng chung trên Windows](/features/share#on-windows)).

## Vì sao một máy chủ MCP chỉ xuất hiện ở một tài khoản?

Máy chủ thêm trong một phiên bằng `claude mcp add` chỉ được lưu cho tài khoản đó, và nếu không có `-s user` thì chỉ cho thư mục hiện tại. ccam báo cho bạn ở lần khởi động kế tiếp của tài khoản, và cả `ccam mcp list` lẫn `ccam ext` đều hiển thị những máy chủ này. Hãy chuyển máy chủ sang nhóm dùng chung bằng `ccam mcp import <account> <server>`.

## ccam có làm Claude Code chậm đi không?

Khởi động Claude Code qua ccam chỉ tốn thêm khoảng 4 mili giây, đo bằng `scripts/perf-check.sh` trên một máy tính xách tay. ccam đọc một tệp nhỏ, kiểm tra các liên kết dùng chung rồi tự thay mình bằng `claude`, nên theo mặc định ccam không chạy trong lúc bạn làm việc. Windows không cho thay thế một tiến trình, nên trên Windows, ccam khởi động Claude Code rồi chờ, ngoài ra không làm gì khác. Khi bật `relay` hoặc `auto_switch`, ccam cũng tiếp tục chạy theo cách đó song song với mỗi phiên tương tác, để có thể làm tiếp cuộc hội thoại trên một tài khoản khác.

## Làm sao để cập nhật ccam?

Chạy `ccam update`. Lệnh này tải bản phát hành mới nhất, kiểm tra mã băm rồi thay tệp `ccam`; `ccam update --check` chỉ cho biết đã có bản phát hành mới hơn hay chưa. Bảng điều khiển cũng báo khi có bản mới, và phím `U` cài bản đó sau khi hỏi bạn; ccam không bao giờ tự cập nhật. Nếu bạn cài từ gói `.deb`, hãy dùng apt để cài gói `.deb` mới. Xem [cập nhật](/docs/install#update).

## Làm sao để gỡ cài đặt ccam?

Chạy `ccam uninstall`. Lệnh này liệt kê những gì sẽ xóa và hỏi trước, sau đó xóa mọi tài khoản (đăng xuất trước), các lệnh tắt, `~/.config/ccam`, `~/.local/share/ccam`, `~/.local/state/ccam` và lệnh `ccam`. Thư mục `~/.claude` đã nhập vẫn được giữ lại, kèm một bản sao những gì thư mục đó đã dùng chung trong các nhóm. Xem [gỡ cài đặt](/docs/install#uninstall).
