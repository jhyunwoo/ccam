---
title: "Subagent trên các tài khoản khác"
description: "ccam agent chạy một phần tác vụ Claude Code bằng tài khoản khác của bạn và trả về câu trả lời của Claude, để một tác vụ dài dùng hạn mức của nhiều tài khoản."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "9e994d2f3275"
---

Subagent có sẵn của Claude Code chạy bằng tài khoản của phiên đã khởi động chúng, nên tiêu vào hạn mức của chính tài khoản đó. `ccam agent "<task>"` chạy một tác vụ bằng `claude -p` trong cùng thư mục nhưng với một tài khoản khác của bạn, rồi in câu trả lời cuối cùng của Claude. Khi được gọi từ một phiên Claude Code, lệnh này hoạt động như một subagent tiêu hạn mức của tài khoản khác, nhờ đó một tác vụ dài vẫn chạy tiếp được sau thời điểm tài khoản của phiên lẽ ra đã hết hạn mức. Trong [herdr hoặc ứng dụng Herdr](/guides/herdr), agent có thể chạy trong một pane hoặc terminal riêng, nơi bạn theo dõi nó làm việc và trả lời các lời nhắc cấp quyền của nó ([Trong herdr](#in-herdr)).

## Cách dùng

Claude Code chạy lệnh này qua công cụ Bash. Khi đã cài [plugin ccam](/docs/install#claude-code-plugin), bạn chỉ cần yêu cầu bằng lời thường, chẳng hạn "dùng các tài khoản khác của tôi cho từng phần của tác vụ này", hoặc ghi yêu cầu đó vào CLAUDE.md. Skill của plugin hướng dẫn Claude Code khởi động mỗi agent ở chế độ nền, viết tác vụ đủ rõ để agent tự hiểu mà không cần thêm ngữ cảnh, và giao cho các agent sửa tệp phần việc riêng hoặc git worktree riêng.

### Giao tác vụ cho agent

```sh
ccam agent "find why TestParse fails and fix it; reply with what you changed"
ccam agent --json < task.md
```

`ccam agent "<task>"` chạy tác vụ bằng `claude -p` trong thư mục này với một tài khoản khác và chờ đến khi xong. Các từ đứng sau tùy chọn được ghép thành một tác vụ; nếu không có từ nào, ccam đọc tác vụ từ đầu vào chuẩn, như ở dòng thứ hai. Câu trả lời cuối cùng của Claude được in ra đầu ra chuẩn, còn các dòng bắt đầu bằng `ccam:` được in ra đầu ra lỗi chuẩn, cho biết tài khoản và phiên:

```console
$ ccam agent "summarize what internal/usage does"
ccam: agent runs as work (12% of its 5 hours used); session 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
internal/usage looks up the 5-hour and weekly usage of every account …
ccam: agent finished as work; follow up with: ccam agent --resume 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

Với `--json`, lệnh in `{account, session_id, result, is_error, accounts}` thay cho dạng trên, trong đó `accounts` liệt kê mọi tài khoản đã chạy tác vụ.

Mã thoát: mã của chính claude (`0` khi agent chạy xong), `75` (`EX_TEMPFAIL`) khi ngoài tài khoản gọi lệnh ra không tài khoản nào còn hạn mức (với `--pane`, khi không tài khoản nào còn hạn mức), và `1` cho các lỗi khác, chẳng hạn một agent tìm cách khởi động agent khác.

**Seat của gói Team và Enterprise.** `ccam agent` tự chọn tài khoản. Trong cùng một tổ chức Claude Team hoặc Enterprise, lệnh này chạy tác vụ trên một seat khác, và việc đó có thể vi phạm điều khoản của Anthropic. Hãy đọc [Câu hỏi thường gặp](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) và xác nhận lại với tổ chức của bạn cũng như với Anthropic trước khi dựa vào tính năng này.

### Chọn mô hình

```sh
ccam agent --model opus -- "-v breaks the parser: find out why"
```

`--model` đặt mô hình mà agent dùng, và giới hạn hàng tuần của mô hình đó cũng được tính khi chọn tài khoản. Nếu không có tùy chọn này, agent dùng mô hình mặc định của tài khoản. Khi tác vụ bắt đầu bằng `-`, hãy đặt tác vụ sau `--` để ccam không hiểu nhầm thành tùy chọn.

### Giao việc tiếp theo

```sh
ccam agent --resume 7f3c9a2e-… "now add a test for it"
```

`--resume <id>` tiếp tục cuộc hội thoại của một agent trước đó với một tác vụ tiếp theo. ID chính là mã phiên ghi ở dòng `ccam:` đầu tiên và cuối cùng của agent. ccam chạy tác vụ tiếp theo trong thư mục agent đã chạy, bằng chính tài khoản đã chạy agent nếu tài khoản đó vẫn còn hạn mức, nếu không thì bằng tài khoản khác ([Cách hoạt động](#how-it-works), bước 5).

### Thay đổi tài khoản chạy agent

```sh
ccam agent --strategy expiring "…"
ccam agent --wait=1h "…"
```

`ccam agent` chọn tài khoản giống như [`ccam pick`](/features/pick) và nhận cùng các tùy chọn:

- `--max-usage <1-100>`: tài khoản có mức sử dụng dưới ngưỡng này được xét trước. Nếu không có tùy chọn này, ccam dùng `auto_max_usage`, hoặc 100 nếu chưa đặt.
- `--strategy headroom|expiring|expiring-weekly|balance`: [quy tắc chọn](/docs/account-selection#choosing-by-usage). Nếu không có tùy chọn này, ccam dùng `auto_strategy`, hoặc `headroom` nếu chưa đặt.
- `--cross-org`: chạy cả bằng tài khoản thuộc tổ chức khác. Nếu không có tùy chọn này, `cross_org` quyết định, và thiết lập này mặc định tắt.
- `--wait[=<duration>]`: khi không tài khoản nào còn hạn mức, chờ đến khi tài khoản đầu tiên đặt lại thay vì thoát với mã 75, tối đa 5 giờ hoặc theo thời gian bạn ghi sau dấu `=`, như ở dòng thứ hai.

### Xem trước lựa chọn

```sh
ccam --dry-run agent "…"
```

`--dry-run` in tài khoản ccam sẽ chọn và lệnh sẽ chạy, nhưng không chạy lệnh đó.

### Chạy cả một kế hoạch trên các tài khoản khác

Skill `/ccam:agent-driven-development` của plugin ccam chạy một kế hoạch triển khai giống như subagent-driven development của superpowers, với một agent triển khai cho mỗi tác vụ, một lần review sau mỗi tác vụ và một lần review tổng thể ở cuối, nhưng khởi động từng agent bằng `ccam agent`, nên mức sử dụng của kế hoạch được rải ra các tài khoản khác của bạn thay vì dồn vào tài khoản của phiên. Để sửa những gì lần review tìm ra, skill làm tiếp với chính agent đó bằng `--resume`, nên agent giữ nguyên cuộc hội thoại của nó. Khi không tài khoản nào còn hạn mức (mã thoát 75), skill giao việc đó cho subagent của chính phiên. Cài plugin theo hướng dẫn ở [Plugin cho Claude Code](/docs/install#claude-code-plugin), hoặc [cập nhật plugin](/docs/skills#3-update-or-remove) nếu bạn đã có plugin.

### Xem các agent

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

`ccam agent --list` hiện các agent trong 24 giờ qua, cùng mọi agent còn đang chạy dù đã khởi động từ bao lâu, mới nhất trước: tài khoản, trạng thái, thời điểm khởi động và tác vụ, tức dòng đầu của tác vụ bạn đã giao, cắt còn 80 ký tự.

```console
$ ccam agent --list
Account  State               Started  Task
work     running pane w1:p4  3m ago   Task 4: add the --list flag to ccam agent
work     running             8m ago   Review task 3: spec compliance and code quality
side     moved               12m ago  Review task 3: spec compliance and code quality → work
side     done                42m ago  Task 3: record the title and the caller session
work     failed              1h ago   Task 2: print the agent state in a table
```

Các trạng thái gồm:

- `starting`: agent khởi động bằng `--pane` đang mở Claude Code trong pane và chưa nhận tác vụ.
- `running`: agent đang làm việc. Agent trong một pane herdr hoặc một terminal của ứng dụng Herdr hiện `pane <id>` sau trạng thái, như dòng đầu tiên ở trên.
- `waiting`: tài khoản của agent chạm giới hạn sử dụng và không tài khoản nào khác còn hạn mức, nên agent chờ một tài khoản đặt lại (`--wait`).
- `done`: agent đã xong.
- `failed`: agent kết thúc với lỗi, hoặc không còn tài khoản nào để chạy tiếp.
- `moved`: tài khoản của agent chạm giới hạn sử dụng và cuộc hội thoại đã tiếp tục bằng tài khoản khác. Cột tác vụ kết thúc bằng `→ <account>`, và lần chạy tiếp theo là một dòng riêng, như dòng `work` thứ hai ở trên.
- `stopped`: lần chạy bị ngắt, hoặc `ccam agent` của nó bị kill.

`--session <id>` giới hạn danh sách ở các agent do phiên Claude Code đó khởi động, dù đã từ bao lâu, và có thể dùng nhiều lần; `$CLAUDE_CODE_SESSION_ID` là id của phiên đang chạy lệnh. Khi không có agent nào, lệnh in `No agents for this session.`, còn khi không có `--session` thì in `No agents in the last 24 hours.` `--json` in một danh sách các đối tượng (`[]` khi không có agent nào) với các khóa `session_id`, `account`, `caller`, `caller_session`, `title`, `cwd`, `state`, `moved_to`, `follows`, `pane`, `started_at` và `ended_at` (để trống khi agent đang chạy hoặc đang chờ, hoặc khi agent bị kill). `follows` là session id của lần chạy mà lần này tiếp nối: lần chạy mà nó đã tiếp tục từ đó khi chạm giới hạn sử dụng, hoặc lần chạy mà `--resume` đã nêu; với lần chạy đầu tiên thì để trống. `pane` là pane herdr, hoặc terminal của ứng dụng Herdr, của agent khởi động bằng `--pane`, và để trống với mọi agent khác:

```json
[
  {
    "session_id": "7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f",
    "account": "work",
    "caller": "main",
    "caller_session": "c0ffee00-1111-4222-8333-444455556666",
    "title": "Task 4: add the --list flag to ccam agent",
    "cwd": "/home/me/project",
    "state": "running",
    "moved_to": "",
    "follows": "",
    "pane": "",
    "started_at": "2026-12-05T00:27:10Z",
    "ended_at": ""
  }
]
```

Trong Claude Code, plugin `ccam-agents` hiện danh sách này cho phiên hiện tại trong một pane cạnh cuộc hội thoại, dưới dạng một cây cùng các subagent của chính Claude Code và với mỗi lần chạy tiếp nối lần khác nằm dưới lần đó, và hiện số agent đang chạy trên dòng trạng thái; xem [Agents pane](/docs/install#agents-pane).

## Trong herdr

[herdr](https://github.com/ogulcancelik/herdr) là một terminal multiplexer dành cho các agent lập trình, còn ứng dụng Herdr là một ứng dụng desktop để chạy chúng ([Dùng herdr và ứng dụng Herdr với ccam](/guides/herdr)). Từ một phiên Claude Code trong pane herdr hoặc terminal của ứng dụng Herdr, `--pane` chạy agent như một Claude Code tương tác trong một pane mới cạnh pane của bạn (trong ứng dụng Herdr là một terminal phụ trợ bên dưới phiên của bạn), để bạn theo dõi nó làm việc và trả lời các lời nhắc cấp quyền của nó:

```sh
ccam agent --pane "review the parser change; reply with what is wrong"
ccam agent --pane --json < task.md
```

Pane mở ra mà không lấy focus, và thanh bên của herdr đặt tên pane là `claude · <account> · agent`; việc này không cần [plugin ccam-herdr](/guides/herdr). Các agent khác từ cùng phiên xếp bên dưới pane agent đang mở mới nhất, nên pane của bạn chỉ hẹp lại một lần. Trong ứng dụng Herdr, thanh bên hiển thị agent thành một dòng phụ trợ đặt tên theo tài khoản của agent, và bạn nhấp vào dòng đó để theo dõi. Các dòng ở đầu ra lỗi chuẩn nêu tên pane:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as side in herdr pane w1:p4; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in pane w1:p4 is waiting for you
The change drops the last token of every line …
ccam: agent finished as side; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

Dòng thứ hai xuất hiện khi agent dừng lại ở một lời nhắc cấp quyền, và dòng thứ ba là câu trả lời cuối cùng của agent. Trong ứng dụng Herdr, hai dòng đầu nêu tên terminal thay vì pane.

- **Tài khoản.** ccam chọn giống như [`ccam pick`](/features/pick), với cùng các tùy chọn như trên, và tài khoản của phiên gọi lệnh cũng là một ứng viên. Khi tài khoản đó được chọn, đầu ra lỗi chuẩn ghi `(this session's account)`. Các thư mục khác đăng nhập vào cùng tài khoản Claude vẫn bị loại, các tổ chức khác cũng vậy trừ khi bạn dùng `--cross-org`. Không có `--pane`, `ccam agent` vẫn không bao giờ chạy bằng tài khoản gọi lệnh. Agent nhận chế độ quyền và mức effort của phiên gọi lệnh, không hơn, như nêu [bên dưới](#how-it-works).
- **Lời nhắc cấp quyền.** Bạn trả lời chúng trong pane. Khi agent dừng lại ở một lời nhắc, herdr hiện thông báo `ccam: agent on <account> needs you`, và ccam in `ccam: the agent in pane <pane> is waiting for you`. Ứng dụng Herdr đánh dấu tab của terminal là cần bạn thay vì hiện thông báo. Phiên Claude Code đã gọi agent không trả lời thay bạn.
- **Câu hỏi về tác vụ.** Agent chạy không có công cụ AskUserQuestion, nên nó viết câu hỏi như vậy vào câu trả lời, và câu trả lời quay về phiên gọi lệnh làm kết quả. Phiên đó trả lời bằng `--resume`.
- **Khi agent kết thúc.** ccam chờ đến khi lượt của agent kết thúc, rồi kết thúc Claude Code của agent; nhấn Esc trong pane để ngắt agent không phải là kết thúc, nên ccam tiếp tục chờ câu trả lời kế tiếp của nó. Pane vẫn mở và hiện một dòng từ ccam về cách agent kết thúc, rồi đến câu trả lời cuối cùng của agent. Đầu ra giống như khi không có `--pane`, và `--json` thêm pane: `{account, session_id, result, is_error, accounts, pane}`. Trong ứng dụng Herdr, ccam xóa terminal sau khi agent đã trả lời, hoặc đã tiếp tục bằng tài khoản khác khi chạm giới hạn sử dụng, và để lại terminal sau một lần chạy thất bại hoặc bị dừng, để bạn đọc được lý do trong terminal.
- **Giao việc tiếp theo.** `ccam agent --pane --resume <id> "<follow-up>"` mở lại cuộc hội thoại trong cùng pane khi pane đó còn mở và shell của nó đang ở prompt. Khi bạn đã đóng pane, hoặc đã chạy chương trình khác trong đó, ccam mở một pane mới thay vào đó. ccam không đóng pane herdr khi agent kết thúc. Hãy đóng pane bằng `herdr pane close <pane>` khi bạn xong việc với nó; ccam chỉ xử lý các pane do chính nó mở. Ứng dụng Herdr luôn mở một terminal mới cho lần giao việc tiếp theo.
- **Khi chạm giới hạn sử dụng,** cuộc hội thoại tiếp tục bằng tài khoản khác, như khi không có `--pane`: trong cùng pane khi shell của nó đã trở lại prompt, nếu không thì trong một pane mới (trong ứng dụng Herdr luôn là một terminal mới). Sau khi `--wait` đã chờ một tài khoản đặt lại, cuộc hội thoại luôn tiếp tục trong một pane mới, vì bạn có thể đã dùng pane cũ trong lúc đó.
- **Khi pane không khởi động được ccam (herdr).** ccam khởi động agent bằng cách gõ một lệnh `ccam` ngắn vào shell của pane, nên `ccam` phải có trong `PATH` của shell đó. Khi pane không khởi động nó, ccam đóng pane mà nó đã mở cho lần chạy này (pane do `--resume` dùng lại thì vẫn mở), nêu lý do ở đầu ra lỗi chuẩn và chạy tác vụ ở chế độ nền thay vào đó. Khi ccam đã khởi động trong pane nhưng herdr không nhận ra Claude Code của agent, ccam dừng agent, đóng pane và thoát với mã `1`. Khi ccam trong pane thất bại trước khi Claude Code chạy, chẳng hạn vì không tìm thấy `claude`, pane vẫn mở cùng lỗi đó, và ccam thoát với mã `1`. Ứng dụng Herdr khởi động ccam bằng đường dẫn đầy đủ, không qua shell, nên ở đó ccam không cần nằm trong PATH nào. Các lỗi kết thúc theo cùng cách: ccam xóa terminal không khởi động được ccam và chạy tác vụ ở chế độ nền, còn terminal mà ccam hoặc Claude Code đã thất bại thì được để lại cho bạn đọc.
- **Ngoài herdr và trên Windows.** `--pane` ngoài pane herdr và terminal của ứng dụng Herdr thoát với mã `2`. Trên Windows, lệnh chạy agent ở chế độ nền và nói rõ điều đó ở đầu ra lỗi chuẩn, vì Claude Code ở đó chỉ có thể kết thúc bằng cách kill tiến trình.

Khi đã cài [plugin ccam](/docs/install#claude-code-plugin), skill của plugin và `/ccam:agent-driven-development` thêm `--pane` vào các agent mà chúng khởi động mỗi khi Claude Code chạy trong herdr hoặc ứng dụng Herdr, và đóng các pane herdr chúng đã mở khi xong việc (ccam tự xóa terminal của ứng dụng Herdr). Nếu bạn đã có plugin, hãy [cập nhật plugin](/docs/skills#3-update-or-remove).

## Cách hoạt động

1. **Tài khoản gọi lệnh bị loại ra.** Tài khoản gọi `ccam agent` (tài khoản của phiên do ccam khởi động, nếu không thì tài khoản có thư mục do `CLAUDE_CONFIG_DIR` chỉ định, nếu vẫn không có thì tài khoản mà thư mục này khởi động) không bao giờ chạy agent, trừ khi dùng [`--pane`](#in-herdr). Một thư mục khác đăng nhập vào cùng tài khoản Claude, vốn dùng chung giới hạn, thì lúc nào cũng bị loại. Agent chỉ chạy trong [tổ chức](/docs/account-selection#staying-in-one-organization) của tài khoản gọi lệnh, trừ khi có `--cross-org`.
2. **Chọn như `ccam pick`.** ccam tra cứu mức sử dụng giống như [`ccam pick`](/features/pick), và các agent khởi động cách nhau không quá 2 phút sẽ nhận các tài khoản khác nhau, miễn là còn đủ tài khoản có hạn mức.
3. **Chạy với quyền của phiên, không bao giờ hơn.** Trong `claude -p` không có ai để cho phép dùng một công cụ, nên agent nhận chế độ quyền và mức effort của phiên đã gọi nó. Khi chạy từ terminal, chế độ mặc định của Claude Code và các quy tắc quyền trong cài đặt của bạn được áp dụng. `ccam agent` không có tùy chọn nào cấp thêm quyền.
4. **Khi chạm giới hạn sử dụng, cuộc hội thoại được chuyển tiếp.** Khi tài khoản của agent chạm giới hạn, ccam ghi lại giới hạn giống như [hook của plugin](/features/usage#the-limit-record) và tiếp tục chính cuộc hội thoại đó bằng tài khoản còn nhiều hạn mức nhất: Claude Code sao chép cuộc hội thoại sang tài khoản đó (`--resume <file> --fork-session`), với tin nhắn đầu tiên "Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete." Mỗi tài khoản chỉ được thử một lần.
5. **Mọi cuộc hội thoại của agent đều được ghi lại** trong `~/.local/state/ccam/agent/<session id>.json` (giữ 30 ngày): tài khoản, thư mục, tiêu đề của tác vụ, tài khoản và phiên Claude Code đã gọi agent, trạng thái, phiên mà nó tiếp nối (`follows`, khi nó tiếp tục từ một lần chạy khác), pane herdr hoặc terminal của ứng dụng Herdr mà nó chạy trong đó (`--pane`), và thời điểm bắt đầu cũng như kết thúc. Khi agent chạy, `ccam agent` của nó giữ một tệp khóa `<session id>.lock` bên cạnh bản ghi; nhờ đó `--list` phân biệt agent đang chạy với agent đã bị kill, và lệnh này không đọc đầu ra của agent. `--resume <id>` tiếp tục cuộc hội thoại trong thư mục mà agent đã chạy, bằng tài khoản đã chạy nếu tài khoản đó vẫn còn hạn mức, nếu không thì bằng tài khoản khác. [`ccam next --continue`](/features/next) bỏ qua các cuộc hội thoại của agent, nên vẫn tiếp tục đúng cuộc hội thoại của bạn.

## An toàn và các trường hợp đặc biệt

- Agent không thể tự khởi động agent khác: ccam đánh dấu agent bằng `CCAM_AGENT=1`, và `ccam agent` từ chối chạy bên trong agent.
- Dừng `ccam agent` (bằng Ctrl+C, một tín hiệu, hoặc khi Claude Code ngắt lệnh) cũng dừng luôn agent. Với `--pane`, việc đó kết thúc Claude Code của agent và để pane hoặc terminal của nó mở.
- Agent không thấy cuộc hội thoại đã gọi nó, chỉ thấy tác vụ được giao.
- Các agent cùng lúc sửa cùng những tệp sẽ ghi đè công việc của nhau. Hãy giao cho mỗi agent một phần việc riêng, hoặc một git worktree riêng.
- Khi phiên gọi lệnh chuyển sang tài khoản khác ([`auto_switch`](/features/auto-switch)), các agent mà phiên đó đã khởi động cũng dừng theo. Cuộc hội thoại của các agent vẫn còn: `--resume <id>` sẽ tiếp tục chúng.
- `agent` là tên lệnh, nên không thể đặt tên tài khoản mới là `agent`; tài khoản cũ đã mang tên này vẫn khởi động được bằng `ccam run agent`.

## Liên quan

- [Cách ccam chọn tài khoản](/docs/account-selection)
- [Chọn tài khoản cho script](/features/pick)
- [Tiếp tục khi chạm giới hạn](/features/next)
- [Phiên chạy nền của mọi tài khoản](/features/agents)
