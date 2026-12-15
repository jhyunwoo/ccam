---
title: "Tiếp tục khi chạm giới hạn"
description: "Khi tài khoản chạm giới hạn sử dụng, ccam next --continue hoặc /ccam:switch đưa cuộc hội thoại sang tài khoản khác, còn --fallback chạy lại tác vụ -p."
updated: 2026-12-15
order: 4
translation: machine
sourceHash: "35e434494015"
---

Khi giới hạn sử dụng làm Claude Code dừng lại, bạn có thể chờ đến lúc đặt lại, hoặc làm tiếp ngay bằng một tài khoản khác của mình. ccam có bốn cách để làm tiếp:

- `ccam next --continue` mở cuộc hội thoại gần nhất của thư mục này bằng một tài khoản khác, dù hai tài khoản có dùng chung lịch sử hay không ([xem bên dưới](#continue)). `ccam next` không kèm tùy chọn thì mở một phiên mới bằng tài khoản kế tiếp.
- Bên trong Claude Code, [plugin ccam](#inside-claude-code) báo cho bạn khi một phiên dừng vì chạm giới hạn, và `/ccam:switch` chuyển cuộc hội thoại sang tài khoản khác.
- Khi bật [tự động đổi tài khoản](/features/auto-switch) (Linux và macOS), ccam tự chuyển phiên tương tác bị Claude Code dừng vì chạm giới hạn sang tài khoản khác.
- Với script chạy `claude -p`, `ccam --fallback` chạy lại lệnh bằng một tài khoản khác ([xem bên dưới](#run-again-at-the-limit)).

## Cách dùng

### Chuyển sang tài khoản kế tiếp

```sh
ccam next
```

`ccam next` khởi động một phiên Claude Code mới bằng tài khoản kế tiếp, tức là tài khoản đã đăng nhập đứng sau tài khoản bạn dùng gần nhất, theo thứ tự số, hoặc theo thứ tự [mức ưu tiên](/docs/account-selection#priority) khi `use_priority = true`. ccam in lần chuyển dưới dạng `→ <from> → <to>` ra đầu ra lỗi chuẩn, rồi khởi động Claude Code bằng tài khoản mới theo cùng cách với `ccam <name>`. `<from>` là tài khoản bạn dùng gần nhất, hoặc khi có `--continue` thì là tài khoản sở hữu cuộc hội thoại.

**Seat của gói Team và Enterprise.** Tính năng tự động chọn tài khoản (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, phím `n` trên bảng điều khiển, và cả [`auto_switch`](/features/auto-switch) khi bạn bật) cũng chuyển qua lại giữa các seat của cùng một tổ chức Claude Team hoặc Enterprise. Việc này có thể vi phạm điều khoản của Anthropic. Hãy đọc [Câu hỏi thường gặp](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) và xác nhận lại với tổ chức của bạn cũng như với Anthropic trước khi dựa vào tính năng này.

### Chọn tài khoản còn nhiều hạn mức nhất

```sh
ccam next --auto
ccam next --auto --max-usage 80
ccam next --auto --strategy balance
```

`--auto` tra cứu cùng lúc mức sử dụng của mọi tài khoản, như `ccam usage`, rồi chọn tài khoản đã đăng nhập còn nhiều hạn mức nhất, bỏ qua các tài khoản đã ở mức 100% ([cách chọn](/docs/account-selection#choosing-by-usage)). Khi đó, dòng `→` nêu lý do của lựa chọn. Hai tùy chọn sau thay đổi cách xếp hạng tài khoản:

- `--max-usage <1-100>`: tài khoản có mức sử dụng dưới ngưỡng này được xét trước; các tài khoản khác chỉ được xét khi không còn tài khoản nào dưới ngưỡng. Nếu không có tùy chọn này, ccam dùng `auto_max_usage` trong `config.toml`, hoặc 100 nếu chưa đặt.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom` chọn tài khoản có mức sử dụng hàng tuần thấp nhất trong số các tài khoản có mức sử dụng 5 giờ cách mức thấp nhất không quá 3 điểm; `expiring` chọn tài khoản có giới hạn 5 giờ đặt lại sớm nhất, `expiring-weekly` chọn tài khoản có tuần đặt lại sớm nhất; còn `balance` chọn tài khoản còn nhiều hạn mức hàng tuần nhất tính theo mỗi ngày ([các chiến lược](/docs/account-selection#choosing-by-usage)). Nếu không có tùy chọn này, ccam dùng `auto_strategy`, hoặc `headroom` nếu chưa đặt.

```sh
ccam next --auto --cross-org
ccam next --auto --wait
```

- `--cross-org`: chọn cả tài khoản thuộc tổ chức khác. Nếu không có tùy chọn này, ccam chỉ chọn trong tổ chức của tài khoản bạn đang rời đi, trừ khi đặt `cross_org = true` ([tổ chức](/docs/account-selection#staying-in-one-organization)).
- `--wait[=<duration>]`: khi không tài khoản nào còn hạn mức, chờ đến khi tài khoản đầu tiên đặt lại thay vì thoát với mã 75. ccam chờ tối đa 5 giờ, hoặc theo thời gian bạn chỉ định (`--wait=2h`). Giá trị phải đặt sau dấu `=`: `--wait 2h` bị từ chối kèm gợi ý `--wait takes its value after '=': --wait=2h` ([chi tiết](/docs/account-selection#when-no-account-has-room)).

Bốn tùy chọn này chỉ dùng được cùng `--auto`.

### Tiếp tục cuộc hội thoại

```sh
ccam next --continue
ccam next -c --auto
ccam next -c --brief
```

`--continue` (`-c`) mở cuộc hội thoại gần nhất của thư mục này trên tài khoản mới thay vì mở phiên mới, dù hai tài khoản có dùng chung lịch sử hay không. Khi đi cùng `--auto`, cuộc hội thoại được chuyển sang tài khoản còn nhiều hạn mức nhất. Phần [`--continue`](#continue) bên dưới giải thích cách ccam tìm và mang cuộc hội thoại sang.

`--brief` chỉ dùng được cùng `--continue`. Thay vì tiếp tục toàn bộ cuộc hội thoại, tài khoản mới bắt đầu cuộc hội thoại mới từ bản tóm tắt ccam viết về cuộc hội thoại trước, nên không phải đọc lại toàn bộ ([`--brief`](#brief)).

### Truyền tùy chọn cho Claude Code

```sh
ccam next -c --auto --dsp
ccam next -c --auto -- --model opus
```

`--dsp` khởi động Claude Code với `--dangerously-skip-permissions`, như thể bạn đã ghi tùy chọn đó sau `--`. Khác với `ccam <name>`, vốn chuyển tiếp mọi thứ đứng sau tên, `ccam next` tự đọc các đối số của mình. Vì vậy, các tùy chọn khác của Claude Code, như `--model`, phải đặt sau `--`, và ccam chuyển chúng nguyên vẹn cho `claude`; khi có `--continue`, các đối số `--resume` đứng trước chúng. Nếu thiếu `--`, ccam dừng với `ccam: unknown flag: --model`.

### Xem trước lựa chọn

```sh
ccam --dry-run next --auto
```

`--dry-run` in `→ <from> → <to>` và dòng lệnh ccam sẽ chạy, nhưng không khởi động Claude Code và không ghi lại lần khởi động, nên vòng luân phiên không tiến lên. Khi có thêm `--continue`, lệnh còn cho biết sẽ tiếp tục cuộc hội thoại nào:

```console
$ ccam --dry-run next --auto --continue
→ personal → work (12% of its 5 hours used, the least)
  continuing "Fix the flaky tests" (about 182k tokens); work does not share personal's history, so Claude Code copies it into work
CLAUDE_CONFIG_DIR=/home/you/.local/share/ccam/profiles/work CCAM_PROFILE=work /usr/local/bin/claude --resume /home/you/.local/share/ccam/profiles/personal/projects/-home-you-code-app/4f1c….jsonl --fork-session
```

## Cách hoạt động

Mỗi lần khởi động qua ccam đều ghi thời điểm vào `~/.local/state/ccam/last-used/<name>`, và `ccam next` đọc các tệp này để biết bạn dùng tài khoản nào gần nhất.

1. ccam liệt kê các tài khoản có thông tin đăng nhập dùng được: thông tin đăng nhập Claude trong `.credentials.json`, hoặc trong Chuỗi khóa (Keychain) trên macOS, chưa hết hạn hoàn toàn và chưa bị Claude Code xóa. Tài khoản dùng API key không có giới hạn của gói nên không bao giờ được chọn.
2. Nếu không có `--auto`, ccam chọn luân phiên: bắt đầu từ sau tài khoản bạn dùng gần nhất và lấy tài khoản đã đăng nhập kế tiếp theo thứ tự số; khi `use_priority = true`, theo thứ tự mức ưu tiên, rồi đến số. Khi có `--continue`, ccam bắt đầu từ tài khoản chứa cuộc hội thoại và chỉ chọn trong tổ chức của tài khoản đó, trừ khi đặt `cross_org = true`.
3. Khi có `--auto`, ccam tra cứu cùng lúc mức sử dụng của mọi tài khoản, như `ccam usage`, rồi lấy tài khoản còn nhiều hạn mức nhất; khi `use_priority = true`, chỉ xét các tài khoản có số ưu tiên thấp nhất mà vẫn còn hạn mức. ccam loại các tài khoản đã ở mức 100%, tài khoản thuộc tổ chức khác (trừ khi có `--cross-org`) và các thư mục đăng nhập vào cùng tài khoản Claude.
4. Sau đó, ccam khởi động tài khoản được chọn đúng như `ccam <name>`: kiểm tra liên kết của tài khoản, áp dụng máy chủ MCP dùng chung, ghi lại phiên và tự thay thế mình bằng Claude Code ([Đổi tài khoản](/features/launch)).

Trang [Cách ccam chọn tài khoản](/docs/account-selection) giải thích từng bước của cả hai quy tắc, cùng các thiết lập làm thay đổi chúng (`auto_max_usage`, `auto_strategy`, `cross_org`, `use_priority`) và điều xảy ra khi không tài khoản nào còn hạn mức: ccam thoát với mã 75, hoặc với `--wait` thì chờ lần đặt lại đầu tiên.

### --continue

1. ccam tìm cuộc hội thoại gần nhất của thư mục này trong mọi tài khoản: trong số các tệp `<session>.jsonl` ở `projects/<folder>/` (tên thư mục là thư mục làm việc sau khi phân giải liên kết, với mọi ký tự không phải chữ cái hay chữ số được đổi thành `-`, theo cách Claude Code đặt tên), ccam chọn tệp có prompt hoặc câu trả lời mới nhất. Phiên không có prompt hay câu trả lời nào, chẳng hạn phiên chỉ chạy `/mcp`, `/usage` hoặc `/status`, hay tệp rỗng, sẽ bị bỏ qua. Nếu một phiên để lại ghi chú (do chạm giới hạn sử dụng hoặc do `/ccam:switch`, xem bên dưới) và không cuộc hội thoại nào có prompt hay câu trả lời muộn hơn ghi chú đó quá 2 phút, ccam dùng đúng phiên đó; các dòng Claude Code ghi khi `/exit` không được tính.
2. Tài khoản sở hữu cuộc hội thoại là tài khoản bạn rời đi, còn tài khoản mới được chọn như trên, trong cùng tổ chức, trừ khi đặt `cross_org = true` (hoặc `--cross-org` cùng `--auto`). Khi nhiều tài khoản dùng chung lịch sử đó, cuộc hội thoại thuộc về tài khoản có `.claude.json` cho biết đã chạy cuộc hội thoại gần nhất (`lastSessionId`); nếu không thì thuộc về tài khoản dùng gần nhất.
3. Nếu tài khoản mới dùng chung lịch sử đó (cùng thư mục của nhóm), ccam khởi động `claude --resume <session id>`, tức là mở đúng cuộc hội thoại ấy (còn `--continue` sẽ mở cuộc hội thoại nào mới nhất trong thư mục).
4. Nếu không, ccam khởi động `claude --resume <the conversation's file> --fork-session`: Claude Code sao chép toàn bộ cuộc hội thoại, với ID phiên mới, vào lịch sử riêng của tài khoản mới, còn bản gốc giữ nguyên. Từ đó trở đi, `--continue` của tài khoản mới sẽ tìm thấy cuộc hội thoại này.
5. Trừ khi bạn ghi `--agent` sau `--`, ccam còn chuyển tiếp agent của cuộc hội thoại: lấy từ thiết lập `agent` trong `.claude/settings.local.json` hoặc `.claude/settings.json` của thư mục, hoặc trong `settings.json` của tài khoản; nếu không có thì lấy agent được nêu ở dòng `agent-setting` cuối cùng của cuộc hội thoại. Claude Code không khôi phục agent khi sao chép cuộc hội thoại (bước 4), và sẽ tiếp tục với agent mặc định, được dùng mọi công cụ. Khi tài khoản mới không dùng chung agent, plugin và cài đặt với tài khoản cũ (cùng các thư mục `agents` và `plugins` và `settings.json`, qua một nhóm), ccam thêm một dòng sau dòng báo việc chuyển: `work does not share personal's agents, plugins and settings, so it may not have agent "reviewer" or may define it differently: the conversation may go on without that agent's tool limits`.

ccam cho biết cuộc hội thoại lớn cỡ nào, vì tài khoản mới sẽ đọc lại toàn bộ khi trả lời lần đầu. Bộ nhớ đệm prompt không bao giờ được dùng chung giữa các tổ chức, và mỗi gói cá nhân là một tổ chức riêng, nên khi hai tài khoản thuộc hai tổ chức khác nhau, ccam thêm `prompt caches are not shared between organizations, so the first reply reads it all again`. Khi tài khoản cũ đã đăng nhập vào những máy chủ MCP mà tài khoản mới chưa đăng nhập, ccam nêu tên các máy chủ đó: `work is not signed in to MCP servers that personal is signed in to: linear (sign in with /mcp there; sign-ins are not shared)`. Dùng chung `history` trong một nhóm giúp tránh việc sao chép, giữ một cuộc hội thoại duy nhất, và còn dùng chung các checkpoint mà `/rewind` dùng để khôi phục mã (`file-history/`).

### --brief

`--continue` tiếp tục toàn bộ cuộc hội thoại, và tài khoản mới đọc lại tất cả khi trả lời lần đầu. Còn `ccam next --continue --brief` bắt đầu một cuộc hội thoại mới, từ bản tóm tắt mà ccam tự viết về cuộc hội thoại cũ, không nhờ đến mô hình nào:

```console
$ ccam next --auto --continue --brief
→ personal → work (12% of its 5 hours used, the least)
  starting a new conversation with ccam's summary of "Fix the flaky tests" instead of resuming it (about 182k tokens)
  summary (6k characters): /home/you/.local/state/ccam/brief/4f1c….md
```

Bản tóm tắt gồm các phần sau, theo thứ tự này, và chỉ khi phần đó có nội dung:

1. tiêu đề cuộc hội thoại;
2. đường dẫn tới bản ghi đầy đủ (transcript) của cuộc hội thoại, để Claude tra cứu khi cần chi tiết;
3. yêu cầu đầu tiên của bạn, nếu có hơn bốn yêu cầu;
4. bản tóm tắt Claude Code viết ở lần nén (compact) cuộc hội thoại gần nhất;
5. bốn yêu cầu gần nhất của bạn, kèm các lệnh `!` và lệnh slash đúng như bạn đã gõ;
6. câu trả lời gần nhất của Claude;
7. danh sách việc cần làm;
8. 10 tệp mà Claude sửa gần nhất;
9. kết quả `git status --short --branch` của thư mục, tối đa 800 ký tự.

Danh sách việc cần làm giữ tối đa 10 mục: các mục đã xong bị bỏ trước, sau đó đến các bước còn xa nhất, để bước hiện tại và vài bước kế tiếp được giữ lại. Phần dài bị cắt bớt ở giữa, và toàn bộ bản tóm tắt luôn dưới 16.000 ký tự.

ccam lưu bản tóm tắt thành `~/.local/state/ccam/brief/<session>.md`, chỉ bạn đọc được, và lần `--brief` tiếp theo sẽ xóa các bản tóm tắt cũ hơn 7 ngày. Claude Code khởi động với một prompt duy nhất và đính kèm tệp được nhắc đến trong prompt: `Read @"<the summary>", the summary ccam wrote of my earlier Claude Code conversation, which is not loaded here. Then reply with one or two sentences on where the work stands, and wait for my next message.` Prompt bạn ghi sau `--` sẽ thay cho câu cuối (`Then: <your prompt>`), còn các tùy chọn khác sau `--` đứng sau prompt đó.

Với cú pháp nhắc tệp (mention), Claude Code kết thúc tại dấu `"` và cắt ngắn tại dấu `#`, nên khi đường dẫn của bản tóm tắt có một trong hai ký tự này, ccam nhắc tệp bằng đường dẫn tương đối tính từ thư mục làm việc. Nếu đường dẫn tương đối cũng chứa một trong hai ký tự đó, prompt chỉ nêu tên tệp, và Claude đọc tệp bằng công cụ Read; công cụ này sẽ hỏi trước vì tệp nằm ngoài các thư mục làm việc (trong lần chạy `-p` ở chế độ Manual, Claude Code từ chối việc đọc và Claude tiếp tục mà không có bản tóm tắt).

`ccam --dry-run next --continue --brief` in bản tóm tắt và không lưu gì. Cuộc hội thoại cũ giữ nguyên, còn cuộc hội thoại mới chỉ biết những gì có trong bản tóm tắt, nên hãy dùng `--brief` khi bản thân công việc quan trọng hơn mọi chi tiết về quá trình đã qua. Nếu thiếu `--continue`, ccam dừng với `--brief works with --continue`; khi không đọc được cuộc hội thoại hoặc không tìm thấy gì để tóm tắt, ccam dừng và cho biết `ccam next --continue` không kèm `--brief` sẽ tiếp tục toàn bộ cuộc hội thoại. [Relay](#relay) và [`auto_switch`](#auto-switch) luôn tiếp tục toàn bộ cuộc hội thoại. Tùy chọn `--brief` riêng của Claude Code phải đặt sau `--`, như các tùy chọn khác của Claude Code.

## Bên trong Claude Code

[Plugin ccam](/docs/install#claude-code-plugin) thêm hai hook (cần Claude Code 2.1.78 trở lên):

- Khi một lượt dừng vì chạm giới hạn sử dụng, hook ghi chú lại cuộc hội thoại và hiện thông báo trên màn hình ở các terminal hỗ trợ (iTerm2, WezTerm, Windows Terminal, kitty, Ghostty): ``ccam: work hit its 5-hour limit (resets 3:45pm). `ccam next --continue` continues the conversation on another account.``

  Hook nhận ra mọi thông báo mà Claude Code coi là giới hạn sử dụng: giới hạn 5 giờ, giới hạn hàng tuần, giới hạn thông thường và giới hạn theo mô hình (`You've hit your session limit`, `You've hit your limit`, `You've reached your …` cho hạn mức của một mô hình), tín dụng sử dụng và giới hạn chi tiêu, cũng như trường hợp tổ chức chặn tài khoản.

  Khi Claude Code đã ghi yêu cầu bị từ chối vào cuộc hội thoại, hook còn ghi lại giới hạn đã đầy cho đến lúc đặt lại ([bản ghi giới hạn](/features/usage#the-limit-record)), trừ trường hợp tổ chức chặn tài khoản, vì quản trị viên của tổ chức có thể bỏ chặn bất cứ lúc nào. Hook bỏ qua các đợt điều tiết ngắn của máy chủ và giới hạn tốc độ của API key, vì đó không phải là giới hạn sử dụng; hook cũng bỏ qua các phiên không có người theo dõi (lần chạy `-p` và phiên chạy nền). Khi subagent hoặc agent của workflow dừng vì giới hạn sử dụng, hook tính như chính phiên chứa agent đó đã dừng, kể cả khi cuộc hội thoại chính chỉ đang chờ agent: Claude Code ghi yêu cầu bị từ chối vào tệp riêng của agent trong thư mục `subagents` của phiên, và hook đọc yêu cầu ở đó. Khi nhiều agent cùng dừng một lúc, phiên chỉ nhận một ghi chú và một thông báo.

  Từ phiên bản 2.1.234, Claude Code còn chờ ngay trong phiên và tự tiếp tục sau khi giới hạn 5 giờ đặt lại; thông báo cho bạn lựa chọn đổi tài khoản thay vì chờ, và khi bật [`auto_switch`](/features/auto-switch) (Linux và macOS), ccam đổi giúp bạn nếu có tài khoản khác còn hạn mức. Khi không tài khoản nào khác được phép tiếp nhận, vì không tài khoản nào khác thuộc cùng tổ chức Team hoặc Enterprise, hoặc không có gói cá nhân nào khác (khi bật `cross_org`, mọi tài khoản Claude khác đều được phép), thông báo kết thúc bằng `You have no other personal plans, so ccam cannot move this conversation.` hoặc `You have no other accounts in Acme, so ccam cannot move this conversation.` thay cho lời gợi ý đổi tài khoản.
- `/ccam:switch [account]` ghi chú cuộc hội thoại và kết thúc lượt trước khi gửi bất kỳ yêu cầu nào: gõ `/exit`, rồi chạy `ccam next --continue` để tiếp tục trên tài khoản bạn đã nêu tên (hoặc trên tài khoản kế tiếp). Trong phiên chưa có cuộc hội thoại nào, lệnh này báo rằng không có gì để tiếp tục. Lệnh chỉ chạy khi chính bạn gõ: từ plugin 0.3.2, Claude không thể chạy `/ccam:switch`, và tác vụ do Claude lên lịch (CronCreate, ScheduleWakeup hoặc `.claude/scheduled_tasks.json`) chỉ chuyển lệnh này cho Claude dưới dạng văn bản thường.

  Khi tài khoản bạn nêu tên nằm ngoài tổ chức của cuộc hội thoại (seat của một tổ chức Team hoặc Enterprise khác, gói cá nhân thay cho seat hoặc ngược lại, hoặc một bên là tài khoản API key), `ccam next --continue` hỏi trước, bất kể `cross_org` đặt thế nào: `ccam: /ccam:switch named home, a personal plan, but this conversation is on work, a Claude Team seat in Acme. Move it to home? [y/N]`. Khi bạn không nêu tên và `cross_org = true` cho phép ccam tự chọn một tài khoản thuộc tổ chức khác, ccam cũng hỏi như vậy trước khi chuyển: `ccam: the account picked for /ccam:switch is home, a personal plan, …`. Chỉ `y` hoặc `yes` mới chuyển cuộc hội thoại; trên Linux và macOS, các phím đã gõ trước khi câu hỏi hiện ra sẽ bị bỏ qua. Câu trả lời khác, hoặc không có terminal để hỏi, sẽ để nguyên cuộc hội thoại và ghi chú: ``the conversation stays on work, a Claude Team seat in Acme: it moves to home, a personal plan, only when you answer yes on a terminal. `ccam next --continue` asks again, and `ccam work --resume <session id>` continues it as work`` (nếu tài khoản do ccam chọn, `ccam next --continue` sẽ chọn lại). Cũng như với các lựa chọn tự động, tài khoản mà ccam không xác định được tổ chức thì được coi là hợp với mọi tổ chức.

Ghi chú nằm trong `~/.local/state/ccam/handoff/<account>/<session>.json`, mỗi phiên một tệp, nên hai phiên của cùng một tài khoản không bao giờ ghi đè ghi chú của nhau. Ghi chú được giữ 12 giờ và chỉ dùng một lần, ngay trước khi phiên tiếp theo bắt đầu; nếu lần khởi động thất bại, ghi chú được giữ cho lần thử sau. Ghi chú gắn với thư mục nơi phiên bắt đầu, kể cả khi bạn đã `cd` trong shell của Claude Code. `ccam rename` cập nhật các tên trong ghi chú; nếu tài khoản được nêu trong ghi chú đã bị xóa, ccam báo cho bạn và chọn tài khoản như thường lệ.

### Relay

Với `relay = true` ở đầu `config.toml`, ccam tiếp tục chạy song song với các phiên tương tác thay vì tự thay thế mình bằng Claude Code, và sau `/ccam:switch`, ccam tự tiếp tục cuộc hội thoại của phiên đó (ghi chú do phiên khác để lại thì không được xử lý): hook kết thúc Claude Code, và ccam chạy `ccam next --continue` với ghi chú của phiên. Khi không nêu tên tài khoản, ccam chọn tài khoản còn nhiều hạn mức nhất, có tính đến mô hình của cuộc hội thoại; khi `cross_org = true` và tài khoản được chọn thuộc tổ chức khác, ccam đặt câu hỏi nêu ở trên trước khi chuyển cuộc hội thoại sang. Trên Windows, hook không thể kết thúc Claude Code: hãy gõ `/exit`, rồi ccam sẽ tiếp tục cuộc hội thoại. Hook cũng không kết thúc Claude Code khi tài khoản đích nằm ngoài tổ chức của cuộc hội thoại: hook báo `ccam: type /exit; ccam then asks whether to continue this conversation on home, a personal plan (work is a Claude Team seat in Acme).`, và ccam đặt câu hỏi nêu ở trên sau khi bạn gõ `/exit`. Mỗi phiên tốn thêm một tiến trình ccam đang chờ, nên tính năng này mặc định tắt.

Phiên được relay giữ lại những thứ mà việc mở lại cuộc hội thoại không khôi phục được: các tùy chọn như `--add-dir`, `--mcp-config`, danh sách công cụ, `--settings`, `--plugin-dir` và các tùy chọn system prompt, chế độ quyền của cuộc hội thoại, mức effort của phiên và agent của cuộc hội thoại (xem [`--continue`](#continue)). Bản thân Claude Code khôi phục `--model` và `--name` từ cuộc hội thoại. Mọi thứ khác (`--worktree`, `--debug`, `--remote-control`, các tùy chọn ccam không biết) được nêu tên trong `ccam: not carried over: …`. Lần chuyển không bao giờ hỏi về lịch sử dùng chung, và những gì bạn gõ trong lúc chuyển sẽ bị bỏ; câu hỏi duy nhất là câu hỏi trước khi chuyển sang tài khoản thuộc tổ chức khác.

Relay chỉ tiếp tục cuộc hội thoại khi Claude Code kết thúc theo cách `/ccam:switch` yêu cầu: không tiếp tục khi bạn đã gõ `/exit` trước, nhấn Ctrl+C trong lúc Claude Code đang kết thúc, hoặc ccam nhận tín hiệu hangup hay tín hiệu khác, và cũng không khi terminal đã đóng. Khi đó, ghi chú được giữ lại để `ccam next --continue` tiếp tục sau. Phiên khởi động qua relay của một phiên bản ccam cũ hơn, hoặc phiên không có người theo dõi (lần chạy `-p` và phiên chạy nền), không bị hook kết thúc mà chỉ nhận thông báo nhắc gõ `/exit`. `claude remote-control` chạy không có relay.

### `auto_switch`

Với `auto_switch = true` ở đầu `config.toml` (Linux và macOS), ccam tự chuyển khi Claude Code dừng một phiên tương tác vì chạm giới hạn sử dụng và có một tài khoản khác cùng loại còn hạn mức: hook của plugin kết thúc Claude Code, và ccam tiếp tục cuộc hội thoại trên tài khoản đó, giống cách [relay](#relay) làm sau `/ccam:switch`. Tính năng này mặc định tắt và còn đang thử nghiệm; bật lên có thể vi phạm [điều khoản của gói bạn dùng](/features/auto-switch#anthropic-s-terms). Trang [Tự động đổi tài khoản](/features/auto-switch) giải thích cách bật, khi nào ccam chuyển phiên, mỗi lần chuyển tốn gì, những gì tính năng này không bao giờ làm và điều khoản của Anthropic nói gì.

## Chạy lại khi chạm giới hạn

`ccam next` dành cho phiên tương tác đã dừng. Lần chạy không tương tác, như `claude -p` trong script hay tác vụ định kỳ, không thể chờ bạn, nên hãy đặt `--fallback` trước tên tài khoản để ccam đổi tài khoản thay bạn:

```sh
ccam --fallback work -p "fix the failing tests" --output-format json
ccam --fallback -p "summarise" < notes.txt
ccam run --fallback work -p "review the diff"
```

Khi không có tên tài khoản, như ở dòng thứ hai, lần thử đầu tiên chạy bằng tài khoản của thư mục hoặc tài khoản mặc định. `ccam run --fallback work` là dạng đầy đủ của `ccam --fallback work`.

```console
$ ccam --fallback personal -p "summarise" < notes.txt
ccam: personal reached its usage limit; running the command again as work
Summary: …
```

1. `--fallback` chỉ dùng được cùng `-p` hoặc `--print`; nếu không, ccam dừng và gợi ý dùng `ccam next --auto --continue`.
2. Đầu vào chuẩn từ pipe được đọc một lần, tối đa 10 MiB, và đưa cho mọi lần thử. Giống Claude Code, ccam chờ dữ liệu bắt đầu đến tối đa 3 giây (trừ khi dùng `--input-format stream-json`); nếu pipe vẫn mở nhưng không gửi gì, lần chạy không có đầu vào và ccam ghi một dòng lưu ý ra đầu ra lỗi chuẩn.
3. ccam khởi động `claude` như một tiến trình con thay vì `exec`, giữ lại đầu ra chuẩn, còn đầu ra lỗi chuẩn thì chuyển qua ngay khi có.
4. Khi `claude` thoát với mã 0, hoặc thất bại vì lý do khác, ccam chuyển ra nguyên vẹn đầu ra đang giữ và mã thoát. Lần chạy bị dừng bằng tín hiệu (mã thoát lớn hơn 128) cũng vậy: lần chạy đó đã được yêu cầu dừng, nên không chạy lại.
5. Lần thất bại được tính là do giới hạn sử dụng khi thông báo của Claude Code nói vậy (bất kỳ thông báo giới hạn sử dụng nào mà [hook](#inside-claude-code) nhận ra, kể cả bên trong đầu ra `--output-format json` hoặc `stream-json`), hoặc khi mức sử dụng của tài khoản cho thấy giới hạn 5 giờ, hàng tuần hoặc của mô hình trong `--model` đã ở mức 100% (tính cả bản ghi giới hạn).
6. Khi đó, ccam bỏ đầu ra của lần thử ấy và chạy lại cùng lệnh bằng một tài khoản đã đăng nhập khác: trước hết là tài khoản mà `--auto` sẽ chọn ([cách chọn](/docs/account-selection#choosing-by-usage)), sau đó đến các tài khoản không tra cứu được mức sử dụng, theo thứ tự số (khi `use_priority = true` thì xét mức ưu tiên trước). Tài khoản đã ở mức 100% bị bỏ qua, tài khoản đăng nhập bằng API key không bao giờ được thử, và mỗi tài khoản chỉ được thử tối đa một lần.
7. Khi đối số có `-c`, `--continue`, `-r` hoặc `--resume`, ccam chỉ thử các tài khoản trong cùng nhóm lịch sử, để tìm được cuộc hội thoại.
8. ccam chỉ thử tài khoản thuộc cùng tổ chức, như với `--auto` (`cross_org = true` bỏ hạn chế này).

Tài khoản kế tiếp được chọn theo cùng quy tắc với `--auto` (`auto_max_usage`, `auto_strategy`, giới hạn của mô hình trong `--model`). Khi không còn tài khoản nào, ccam in đầu ra của lần thử cuối, báo rằng không tài khoản đã đăng nhập nào còn hạn mức, và thoát với mã 75. Với `--wait` đặt trước tên tài khoản (`ccam --fallback --wait=2h work -p …`), ccam chờ đến khi tài khoản đầu tiên đặt lại, rồi có thể thử lại mọi tài khoản; ccam luôn chờ ít nhất một lần trước, để tài khoản vừa chạm giới hạn không bị chạy lại ngay. Thời lượng bạn chỉ định là giới hạn cho tổng thời gian chờ của cả lần chạy, không phải cho từng lần chờ. Nếu viết có dấu cách (`--wait 30m`), giá trị bị từ chối kèm gợi ý giống `ccam next`. Dấu `--` đứng trước các đối số của Claude Code dùng được như với mọi lần khởi động (`ccam --fallback work -- -p …`). `ccam --dry-run --fallback work -p …` in lệnh của lần thử đầu tiên.

Phiên tương tác không tự đổi tài khoản trừ khi bạn bật [`auto_switch`](/features/auto-switch). Sau `ccam statusline install`, dòng trạng thái thêm `→ ccam next --auto --continue` khi mức sử dụng 5 giờ hoặc hàng tuần đạt 90%, trừ khi dòng trạng thái đang bọc một lệnh của riêng bạn ([Mức sử dụng của mọi tài khoản](/features/usage)).

## An toàn và các trường hợp đặc biệt

- Tài khoản chưa đăng nhập không bao giờ được chọn. Khi không có tài khoản đã đăng nhập nào khác, `ccam next` không kèm tùy chọn dừng với `no logged-in account other than <name>`.
- Với `--continue` khi thư mục chưa có cuộc hội thoại nào: `no account has a conversation in <folder> to continue`.
- Với `--auto`, khi quy tắc tổ chức loại hết mọi tài khoản: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.
- Với `--auto` khi không có tài khoản nào đã đăng nhập: `no logged-in account to pick`. Khi mọi tài khoản đều đã đầy hoặc không rõ mức sử dụng: `` no account with known usage and headroom (see `ccam usage`) ``. Cả hai trường hợp đều thoát với mã 75.
- `--max-usage`, `--strategy`, `--wait` và `--cross-org` chỉ dùng được với `--auto`; giá trị ngoài phạm vi 1-100 hoặc chiến lược không xác định sẽ bị từ chối.
- Bản fork chỉ sao chép cuộc hội thoại, không sao chép trạng thái khác của tài khoản: các checkpoint trong `file-history/` của tài khoản gốc không đi theo, trừ khi lịch sử được dùng chung.
- `--auto` vẫn gửi yêu cầu mạng kể cả khi có `--dry-run`. Tùy chọn này chỉ đọc, không bao giờ ghi tệp token.
- Tài khoản được chọn khởi động theo cùng đường với `ccam <name>`, nên cũng qua các bước kiểm tra như vậy, kể cả cảnh báo khi một phiên Claude Code khác dùng chung lịch sử đang chạy trong thư mục này.
- `last-used` chỉ được ghi khi Claude Code thực sự khởi động. `--dry-run` không đụng tới tệp này, nên lần chạy thử không làm vòng luân phiên tiến lên.
- `--fallback` giữ đầu ra chuẩn cho đến khi một lần thử kết thúc, nên đầu ra dạng luồng như `--output-format stream-json` đến cùng một lúc ở cuối. Client gửi đầu vào `stream-json` theo luồng và chờ phản hồi trước khi gửi tiếp thì không dùng được `--fallback`. Các tệp mà lần thử đầu tiên đã sửa trước khi chạm giới hạn vẫn giữ nguyên thay đổi; lần thử tiếp theo bắt đầu lại prompt từ đầu.

## Liên quan

- [Cách ccam chọn tài khoản](/docs/account-selection)
- [Tự động đổi tài khoản](/features/auto-switch)
- [Mức sử dụng của mọi tài khoản](/features/usage)
- [Dùng chung giữa các tài khoản](/features/share)
- [Làm gì khi Claude Code chạm giới hạn sử dụng](/guides/usage-limit-workflow)
