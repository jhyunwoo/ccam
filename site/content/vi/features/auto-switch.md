---
title: "Tự động đổi tài khoản"
description: "Khi bật auto_switch, ccam chuyển phiên Claude Code bị dừng vì giới hạn sử dụng sang một tài khoản khác của bạn còn hạn mức và tiếp tục cuộc hội thoại ở đó."
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

Với `auto_switch = true` (Linux và macOS), khi Claude Code dừng một phiên vì chạm giới hạn sử dụng, ccam tự chuyển phiên đó sang tài khoản khác và cuộc hội thoại tiếp tục ở đó mà bạn không cần gõ lệnh nào. Tính năng này mặc định tắt và còn đang thử nghiệm; bật lên có thể vi phạm điều khoản của gói bạn dùng ([xem bên dưới](#anthropic-s-terms)). Khi không bật, bạn tự đổi tài khoản bằng `ccam next --continue` hoặc `/ccam:switch` ([Tiếp tục khi chạm giới hạn](/features/next)).

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**Seat của gói Team và Enterprise.** Trên seat của gói Team và Enterprise, `auto_switch` chuyển công việc của bạn sang một seat khác trong cùng tổ chức. Việc này có thể vi phạm điều khoản của Anthropic. Hãy đọc [Câu hỏi thường gặp](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) và xác nhận lại với tổ chức của bạn cũng như với Anthropic trước khi dựa vào tính năng này.

## Cách bật

1. Bật [plugin ccam](/docs/install#claude-code-plugin) ở mọi tài khoản, và dùng Claude Code 2.1.214 trở lên; từ phiên bản này, Claude Code truyền ID tiến trình của mình cho hook của plugin (`CLAUDE_PID`).
2. Trong [bảng điều khiển](/features/dashboard), mở thẻ Settings, chọn `auto_switch`, nhấn `Enter` rồi xác nhận; hoặc tự thêm thiết lập vào đầu `config.toml`, phía trên `[[group]]`, `[[profile]]` hoặc `[[folder]]` đầu tiên:

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. Khởi động phiên mới qua ccam: `ccam <name>`, lệnh tắt hoặc bảng điều khiển. `auto_switch` bật [relay](/features/next#relay), nên ccam tiếp tục chạy song song với từng phiên tương tác thay vì tự thay thế mình bằng Claude Code. Vì vậy, mỗi phiên tốn thêm một tiến trình ccam đang chờ.
4. Chạy `ccam doctor`. Khi `auto_switch` đang bật, lệnh này cảnh báo các tài khoản chưa có plugin ccam và các phiên bản Claude Code cũ hơn 2.1.214, đồng thời nhắc lại quy định về seat của Anthropic với các tài khoản là seat ([các mục kiểm tra](/features/doctor)).

Trên Windows, thiết lập này bị bỏ qua và `ccam doctor` sẽ báo cho bạn. Ở đó, với `relay = true`, `/ccam:switch` và `/exit` vẫn chuyển được cuộc hội thoại sang tài khoản khác.

## Điều gì xảy ra khi chạm giới hạn

1. Claude Code dừng một lượt vì chạm giới hạn sử dụng. Hook của plugin chọn một tài khoản khác còn hạn mức và kết thúc Claude Code.
2. ccam (đang chạy song song với phiên) hiện thông báo trên màn hình ở các terminal hỗ trợ, chẳng hạn `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`
3. ccam in dòng đầu tiên của ví dụ ở trên và chạy `ccam next --continue` cho phiên đó bằng tài khoản đã chọn. Lệnh này in hai dòng còn lại và khởi động Claude Code với các tùy chọn, chế độ quyền, mức effort và agent của phiên, giống như relay.
4. Phiên mới bắt đầu bằng một tin nhắn cố định, tin nhắn duy nhất mà lần chuyển gửi thay cho bạn (lần chuyển sau `/ccam:switch` không gửi gì):

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

Khi subagent là bên chạm giới hạn, tin nhắn sẽ là nội dung dưới đây, vì các subagent, workflow và lệnh chạy nền đã dừng cùng phiên cũ:

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

Nếu tài khoản mới cũng chạm giới hạn, quá trình trên lặp lại ở đó. Nhờ các bản ghi giới hạn, chuỗi chuyển không quay lại tài khoản nào trước khi tài khoản đó đặt lại, nên khi mọi tài khoản đều đầy, phiên ở lại trên tài khoản cuối cùng.

Để dừng một lần chuyển đã bắt đầu, nhấn Ctrl+C trong lúc Claude Code đang đóng: ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## Khi nào ccam chuyển phiên

ccam chỉ chuyển phiên khi mọi điều kiện sau đều đúng:

1. ccam đã khởi động phiên trong terminal, không kèm [`--no-auto-switch`](#keep-one-session-on-its-account), và đang chạy song song với phiên đó. Điều kiện này đúng với các phiên tương tác bạn khởi động sau khi bật `auto_switch`. Phiên khởi động trước đó, hoặc bằng một phiên bản ccam cũ hơn, nhận thông báo kết thúc bằng ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` Các phiên không có người theo dõi (lần chạy `-p` và phiên chạy nền), `claude remote-control` và Claude Code khởi động không qua ccam không bao giờ bị chuyển.
2. Tài khoản đã bật plugin ccam và chạy Claude Code 2.1.214 trở lên.
3. Claude Code đã ghi yêu cầu bị từ chối vào cuộc hội thoại, kèm thời điểm đặt lại, cho giới hạn 5 giờ, hàng tuần, Opus, Sonnet hoặc Fable của tài khoản đó.
   - Khi một mô hình Fable đã dùng hết hạn mức hàng tuần, Claude Code báo `You've hit your Fable limit` hoặc `You're out of usage credits`, và yêu cầu bị từ chối ghi rõ là tuần của Fable. Đó là giới hạn Fable, và tài khoản kế tiếp phải còn hạn mức trong giới hạn Fable hàng tuần của chính tài khoản đó.
   - Phiên không bao giờ bị chuyển vì giới hạn chi tiêu, vì hết tín dụng sử dụng ở các yêu cầu khác, vì tổ chức chặn tài khoản, vì máy chủ điều tiết hay vì giới hạn tốc độ của API key.
   - Giới hạn của subagent hoặc agent của workflow vẫn được tính, kể cả khi cuộc hội thoại chính chỉ đang chờ agent đó. Nếu đó là giới hạn hàng tuần của Opus, Sonnet hoặc Fable, phiên chỉ được chuyển khi chính cuộc hội thoại chạy trên mô hình đó.
4. ccam biết gói của tài khoản, qua `.claude.json` của tài khoản hoặc qua thông tin `ccam login` đã ghi lại. Nếu không, thông báo kết thúc bằng `ccam does not know personal's plan, so auto_switch leaves this session.`
5. Phiên không kết nối với Remote Control. Ở tài khoản khác, phiên sẽ không kết nối lại với ứng dụng bạn đang dùng để điều khiển, nên ccam để phiên ở lại và thông báo cho bạn biết.
6. Giới hạn còn hơn 15 phút nữa mới đặt lại. Nếu thời gian chờ ngắn hơn, ccam để phiên lại cho Claude Code: `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. Bạn chưa gõ prompt nào kể từ lúc chạm giới hạn.
8. Có tài khoản khác còn hạn mức ([xem bên dưới](#which-account-it-moves-to)).

## Chuyển sang tài khoản nào

ccam chọn giống như [`ccam next --auto`](/docs/account-selection#choosing-by-usage), dựa trên `auto_max_usage`, `auto_strategy` và mô hình của cuộc hội thoại, trong số các tài khoản cùng loại với tài khoản bạn rời đi: một seat khác của cùng tổ chức Team hoặc Enterprise, hoặc một gói cá nhân khác (Pro hoặc Max). `cross_org` và `--cross-org` không áp dụng ở đây. Tài khoản đó còn phải đăng nhập bằng thông tin đăng nhập mà Claude Code gia hạn được, có gói mà ccam biết, đang tắt tín dụng sử dụng, đã tin cậy thư mục này trong Claude Code, và khi cuộc hội thoại chạy với một agent thì phải dùng chung agent đó. Trang [Cách ccam chọn tài khoản](/docs/account-selection#when-auto-switch-chooses) liệt kê đầy đủ mọi điều kiện.

Giới hạn có [bản ghi giới hạn](/features/usage#the-limit-record) được tính là đã đầy, và tài khoản mà một phiên khác vừa chuyển sang trong 2 phút gần nhất được xếp sau các tài khoản còn lại.

## Khi ccam không chuyển phiên

Khi không tài khoản nào khác còn hạn mức, ccam không chuyển phiên: Claude Code xử lý giới hạn như thường lệ, chờ ngay trong phiên hoặc đưa ra các lựa chọn của mình. Thông báo cho biết tài khoản nào có hạn mức trở lại sớm nhất, ví dụ `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` Với seat, thông báo ghi `None of your other accounts in Acme has room now`.

Khi các điều kiện cuối cùng mà tài khoản phải đáp ứng (nêu ở phần trên) loại hết mọi tài khoản còn hạn mức, thông báo nêu tên tài khoản và lý do:

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

Hook biết cuộc hội thoại chạy với một agent nhờ thiết lập `agent`, hoặc nhờ dòng nêu tên agent mà Claude Code thỉnh thoảng ghi vào cuộc hội thoại và ghi khi phiên kết thúc. Nếu đến lúc đó chỉ có `--agent` của phiên nêu tên agent, và tài khoản được chọn không dùng chung các agent, `ccam next --continue` không khởi động gì và giữ lại ghi chú, rồi một thông báo thứ hai trên màn hình hiện ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` Thông báo lỗi trên đầu ra lỗi chuẩn còn thêm: ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``.

## Giữ một phiên ở lại tài khoản của nó

Mỗi lần chuyển, Claude Code khởi động lại, và các agent cùng workflow đang chạy lúc đó sẽ dừng. Với công việc phải nằm trọn trong một phiên trên một tài khoản, chẳng hạn một lượt quét bảo mật dài, hãy khởi động phiên với `--no-auto-switch`:

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

Tùy chọn này đứng trước tên tài khoản, nên lệnh tắt như `ccwork` không nhận được nó; thay vào đó hãy dùng `ccam --no-auto-switch work`. Nó chỉ áp dụng cho phiên đó: `auto_switch` vẫn bật cho các phiên khác. Bạn không thể thêm nó vào một phiên đang chạy: gõ `/exit`, rồi tiếp tục cuộc hội thoại bằng lệnh thứ hai.

Khi chạm giới hạn sử dụng, phiên ở nguyên chỗ cũ, và thông báo cho biết điều đó: `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` Sau đó Claude Code tự xử lý giới hạn; từ phiên bản 2.1.234, nó chờ ngay trong phiên và tiếp tục sau khi giới hạn 5 giờ đặt lại, trừ khi phiên đang kết nối với Remote Control: khi đó hãy gửi một prompt sau lần đặt lại. ccam ghi nhận giới hạn như thường lệ, nên các lựa chọn tự động bỏ qua tài khoản này cho đến lúc đó.

Bạn vẫn có thể tự chuyển cuộc hội thoại bằng `/ccam:switch` hoặc `ccam next --continue`. Sau `/ccam:switch`, relay cũng khởi động phiên trên tài khoản mới với `--no-auto-switch`; `ccam next --continue` thì khởi động phiên không kèm tùy chọn này. `--no-auto-switch` và `--fallback` không dùng cùng nhau được.

## Cái giá của một lần chuyển

- Claude Code khởi động lại, mất vài giây.
- Các shell nền, máy chủ phát triển (dev server) và agent mà Claude đã khởi động sẽ dừng cùng phiên cũ.
- Tài khoản mới đọc lại toàn bộ cuộc hội thoại khi trả lời lần đầu, như với [`ccam next --continue`](/features/next#continue), và ccam cho biết cuộc hội thoại lớn cỡ nào. Lần chuyển không bao giờ dùng [`--brief`](/features/next#brief).

## Những gì tính năng này không bao giờ làm

`auto_switch` không bao giờ đổi tài khoản trước khi Claude Code báo chạm giới hạn, không bao giờ theo dõi mức sử dụng của bạn ở chế độ nền, và không bao giờ sao chép, gia hạn hay chuyển giao thông tin đăng nhập.

## Điều khoản của Anthropic

Trên seat của gói Team và Enterprise, `auto_switch` chuyển công việc của bạn sang một seat khác trong cùng tổ chức. Trung tâm trợ giúp của Anthropic ghi rằng "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (mỗi seat của gói Team được giao cho đích danh một người, và chỉ người đó được dùng) và "Users can't route their work through another user's account to use that user's remaining usage" (người dùng không được chuyển công việc của mình qua tài khoản của người dùng khác để dùng phần hạn mức còn lại của người đó) ([gói Team](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); tương tự với [gói Enterprise](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)).

Với gói cá nhân (Pro, Max), điều khoản của Anthropic không nói rõ các tài khoản của chính bạn có được tự động tiếp quản cho nhau khi chạm giới hạn hay không. [Điều khoản dành cho người tiêu dùng (Consumer Terms)](https://www.anthropic.com/legal/consumer-terms) cấm truy cập Dịch vụ "through automated or non-human means, whether through a bot, script, or otherwise" (bằng phương tiện tự động hoặc không phải con người, dù qua bot, script hay cách khác) trừ khi Anthropic cho phép rõ ràng, mà mỗi lần chuyển lại gửi thay bạn một trong các tin nhắn cố định ở trên. [Chính sách sử dụng (Usage Policy)](https://www.anthropic.com/legal/aup), có hiệu lực từ ngày 12 tháng 11 năm 2026, liệt kê "Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products" (cố ý vượt qua hoặc cản trở các tính năng, hạn chế hay biện pháp bảo vệ được thiết lập trong sản phẩm của chúng tôi) trong số các hành vi bị cấm.

ccam không khẳng định `auto_switch` tuân thủ các điều khoản này. Bật hay không là quyết định của bạn, và rủi ro cũng do bạn chịu: Anthropic có thể đình chỉ một tài khoản, hoặc quyền truy cập của một tổ chức Team hay Enterprise, khi cho rằng điều khoản đã bị vi phạm.

## Liên quan

- [Tiếp tục khi chạm giới hạn](/features/next)
- [Cách ccam chọn tài khoản](/docs/account-selection)
- [Mức sử dụng của mọi tài khoản](/features/usage)
- [Kiểm tra và sửa chữa](/features/doctor)
