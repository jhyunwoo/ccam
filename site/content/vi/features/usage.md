---
title: "Mức sử dụng của mọi tài khoản"
description: "ccam usage hiện cùng lúc giới hạn 5 giờ, hàng tuần và theo mô hình của mọi tài khoản Claude Code. ccam statusline đưa tài khoản và mức sử dụng vào Claude Code."
updated: 2026-12-30
order: 3
translation: machine
sourceHash: "2df40c687862"
---

`ccam usage` cho bạn thấy cùng lúc mọi tài khoản đã dùng bao nhiêu trong từng giới hạn: giới hạn 5 giờ, giới hạn hàng tuần và giới hạn hàng tuần riêng của từng mô hình (như Fable). Hãy xem trước khi bắt đầu một tác vụ dài, hoặc khi Claude Code báo sắp chạm giới hạn, để biết tài khoản nào còn hạn mức. `ccam statusline` đưa tên tài khoản và mức sử dụng của tài khoản đó lên dòng trạng thái của Claude Code trong lúc bạn làm việc. Muốn xem số token và chi phí ước tính đằng sau mức sử dụng, hãy dùng `ccam ccusage`: lệnh này chạy [ccusage](https://ccusage.com) trên các cuộc hội thoại của mọi tài khoản ([xem bên dưới](#tokens-and-costs-ccam-ccusage)).

## Cách dùng

### Mọi tài khoản cùng lúc

```sh
ccam usage
ccam u
```

`ccam usage`, hay gọn hơn là `ccam u`, tra cứu mọi tài khoản và cho biết mỗi tài khoản đã dùng bao nhiêu trong từng giới hạn. Lệnh này không nhận đối số nào nhưng chấp nhận `--dry-run`, vì ngoài bộ nhớ đệm của chính mình, lệnh không thay đổi gì cả.

```console
$ ccam usage
 1 personal  9h 36m ago (cached)
   5-hour   ░░░░░░░░░░░░░░░░░░░░   0%
   Weekly   ██████████████░░░░░░  70%  resets in 2d 16h
   Fable    ██░░░░░░░░░░░░░░░░░░  12%  resets in 2d 16h
 2 work      just now (cached)
   5-hour   █████░░░░░░░░░░░░░░░  24%  resets in 2h 29m
   Weekly   ████████░░░░░░░░░░░░  41%  resets in 3d 11h
   Fable    ███████████░░░░░░░░░  55%  resets in 5d 2h
 3 side      access token expired; `ccam side` renews it when it starts
→ Most headroom: personal   (open it with ccam next --auto)
```

Mỗi tài khoản có một dòng ghi số thứ tự, tên và các con số được lấy cách đây bao lâu; `(cached)` nghĩa là các con số lấy từ tệp đã lưu chứ không phải từ endpoint. Bên dưới, mỗi giới hạn có một dòng với thanh 20 ô, tỷ lệ phần trăm và thời gian còn lại đến khi giới hạn đặt lại: `5-hour`, `Weekly` (mọi mô hình), rồi đến giới hạn hàng tuần riêng của từng mô hình, như `Fable`. Giới hạn nào tài khoản không có thì hiện `-`. Tỷ lệ phần trăm chuyển sang màu vàng ở 80% và màu đỏ ở 100%. Trên terminal, mọi tài khoản hiện ra ngay một lượt với trạng thái `fetching…`, và các dòng của từng tài khoản được vẽ ngay khi tài khoản đó phản hồi.

Nếu Claude Code từng từ chối yêu cầu vì một giới hạn đã đầy, giới hạn đó hiện 100% cho đến khi đặt lại, trừ khi một lượt tra cứu cách lúc chạm giới hạn ít nhất 5 phút cho thấy giới hạn này lại còn hạn mức ([bản ghi giới hạn](#the-limit-record)).

Tài khoản chưa đăng nhập hiện `not logged in → ccam login <name>`, còn tài khoản API key hiện `no limits (API)`. Trường hợp thông tin đăng nhập hết hạn được trình bày [bên dưới](#expired-logins).

Dòng cuối cùng chỉ hiện khi bạn có nhiều hơn một tài khoản. Dòng này nêu tên tài khoản mà [`ccam next --auto`](/features/next) sẽ mở, theo gần như cùng một bộ quy tắc: `auto_max_usage`, `auto_strategy`, [mức ưu tiên](/docs/account-selection#priority) khi `use_priority = true`, các phiên đang chạy, tổ chức của tài khoản bạn dùng gần nhất, và không bao giờ chọn tài khoản có giới hạn nào ở mức 100% ([Cách ccam chọn tài khoản](/docs/account-selection#choosing-by-usage)). Khác với `ccam next --auto`, dòng này không kiểm tra thông tin đăng nhập, nên có thể nêu tên một tài khoản đã hết hạn đăng nhập. Với chiến lược mặc định `headroom`, dòng cuối có dạng `→ Most headroom: <name>`; với `expiring`, `expiring-weekly` hoặc `balance`, hoặc khi một mức ưu tiên quyết định lựa chọn, dòng này nêu lý do, chẳng hạn `→ next --auto picks personal: its 5-hour window resets first, in 1h 12m (40% of its 5 hours used)`. Để làm tiếp bằng tài khoản đó khi chạm giới hạn, xem [Tiếp tục khi chạm giới hạn](/features/next) và [Tự động đổi tài khoản](/features/auto-switch).

### Theo dõi các con số

```sh
ccam usage --watch
ccam usage --watch=10
```

`--watch` vẽ lại báo cáo mỗi 60 giây cho đến khi bạn nhấn Ctrl+C, còn `--watch=10` thì vẽ lại mỗi 10 giây. Giá trị từ 0 trở xuống cũng có nghĩa là 60. Giá trị phải đặt sau dấu `=`: `--watch 10` bị từ chối kèm gợi ý.

### Tài khoản còn hạn mức lên trước

```sh
ccam usage --usable-first
```

`--usable-first` liệt kê các tài khoản còn hạn mức trước, rồi đến các tài khoản đang ở giới hạn, bắt đầu từ tài khoản dùng lại được sớm nhất, sau cùng là các tài khoản chưa rõ mức sử dụng. Khi không có tùy chọn này, các tài khoản xếp theo số thứ tự.

Dòng hàng tuần kết thúc bằng `ahead of pace` khi tài khoản đã dùng nhiều hơn phần tuần đã trôi qua ít nhất 15 điểm. Dòng này không hiện trong ngày đầu của tuần.

### Chi tiết và JSON

```sh
ccam usage -v
ccam usage --json
```

`-v` (`--verbose`) thêm một dòng `source:` dưới mỗi tài khoản, cho biết các con số lấy từ đâu (endpoint mức sử dụng, Claude Code, dòng trạng thái, tệp đã lưu, hoặc giới hạn sử dụng mà Claude Code đã báo). Khi bản ghi giới hạn ghi đè các con số, theo sau là một dòng như `Weekly full: Claude Code reported the usage limit 1h 0m ago, so 100% until the reset`.

`--json` in các báo cáo dưới dạng JSON để dùng trong script: `name`, `slot`, `status`, `limits` (kèm `credits` khi tài khoản bật tín dụng sử dụng), `source`, `at`, `error`, và `limited` cùng `limited_windows` khi bản ghi giới hạn đặt các giới hạn thành 100%. Khi không có tài khoản nào, lệnh in ra `[]`.

### Chọn nguồn lấy các con số

```sh
ccam usage --source cache
ccam usage --source claude
ccam usage --no-cache
```

`--source` quyết định cách ccam lấy các con số:

- `live` hỏi endpoint mức sử dụng bằng thông tin đăng nhập của từng tài khoản. Đây là giá trị mặc định, trừ khi `usage_source` trong `config.toml` chỉ định khác.
- `claude` nhờ Claude Code tra cứu mức sử dụng, nên ccam không gửi token nào ([xem bên dưới](#usage-from-claude-code-itself)).
- `cache` chỉ hiện các con số đã lưu và không gửi yêu cầu mạng nào.

Giá trị khác sẽ báo lỗi `--source must be live, claude or cache`. Lượt tra cứu chưa quá 60 giây được dùng lại thay vì hỏi lại; `--no-cache` vẫn hỏi lại, trừ tài khoản mà endpoint đã bảo phải chờ do gửi quá nhiều yêu cầu ([Các con số lấy từ đâu](#where-the-numbers-come-from)).

### Mức sử dụng do chính Claude Code tra cứu

Với `usage_source = "claude"` ở đầu `config.toml` (phía trên `[[group]]`, `[[profile]]` hoặc `[[folder]]` đầu tiên), hoặc với `--source claude`, ccam hoàn toàn không đọc token đăng nhập. Với mỗi tài khoản, ccam khởi động `claude -p --input-format stream-json --output-format stream-json --verbose --safe-mode --no-session-persistence` trong thư mục của tài khoản và gửi yêu cầu `get_usage` của Claude Code qua đầu vào chuẩn (cần Claude Code 2.1.270 trở lên). Claude Code tra cứu mức sử dụng bằng thông tin đăng nhập của chính mình và trả về giới hạn 5 giờ, giới hạn hàng tuần và giới hạn theo mô hình.

`--safe-mode` ngăn hook, máy chủ MCP và plugin của tài khoản khởi động, và không phiên nào được lưu. Mỗi tài khoản cần khởi động Claude Code một lần (khoảng một giây), nên nguồn này chậm hơn `live`. ccam hỏi mọi tài khoản cùng lúc, mỗi tài khoản chờ tối đa 20 giây, và bộ nhớ đệm 60 giây vẫn áp dụng như thường.

ccam chờ 50 giây cho thông tin đăng nhập có access token đã hết hạn hoặc sẽ hết hạn trong vòng 5 phút, vì Claude Code gia hạn token khi khởi động và một lần gia hạn bị cắt ngang có thể làm mất thông tin đăng nhập. Khi bỏ dở một lượt tra cứu, ccam cho lần gia hạn như vậy thêm 5 giây, rồi yêu cầu Claude Code thoát bằng SIGTERM; khi đó Claude Code chờ thêm 2 giây để hoàn tất lần gia hạn đã bắt đầu (Windows không có SIGTERM, nên ở đó tiến trình bị buộc dừng).

Thông tin đăng nhập đã hết hạn hoàn toàn hiện `` login expired → `ccam login <name>` `` mà không khởi động Claude Code. Claude Code đánh dấu yêu cầu này là thử nghiệm, nên nếu một lúc nào đó Claude Code không trả lời yêu cầu này nữa, ccam hiện các con số đã lưu và `ccam doctor` báo lại việc đó. Khi Claude Code trả lời rằng lượt tra cứu của chính Claude Code thất bại, ccam hiện các con số đã lưu kèm `the usage endpoint gave Claude Code no usage (it may be refusing lookups for now)`, chứ không hiển thị như một gói không có giới hạn.

Với `--dry-run`, ccam không khởi động Claude Code, vì Claude Code ghi vào thư mục tài khoản; thay vào đó, ccam hiện các con số đã lưu. `usage_source` nhận `live` hoặc `claude`; `cache` chỉ là lựa chọn của `--source`.

### Mức sử dụng từ máy tính khác

```sh
ccam usage --json | ssh laptop ccam usage import - --hold 10m
```

Khi nhiều máy tính chạy cùng các tài khoản, một máy có thể tra cứu mức sử dụng cho tất cả. `ccam usage import` đọc đầu ra của `ccam usage --json` từ một tệp, hoặc từ đầu vào chuẩn với `-`, và ghép các tài khoản theo email và tổ chức. Không có thông tin đăng nhập nào được đọc hay gửi đi. `--hold 10m` khiến máy nhận không tự tra cứu các tài khoản đó trong 10 phút (tối đa một giờ); `--hold 0` chấm dứt việc này. Đầu ra cũ hơn một giờ bị từ chối, và giới hạn mà Claude Code đã báo trên máy nhận vẫn được giữ.

## Thông tin đăng nhập hết hạn

Access token có hiệu lực vài giờ, và Claude Code gia hạn token khi khởi động. `ccam usage` không gia hạn thay bạn, vì gia hạn thông tin đăng nhập trong lúc một phiên Claude Code đang dùng có thể làm phiên đó bị đăng xuất. Tài khoản có access token đã hết hạn hiện ``access token expired; `ccam <name>` renews it when it starts``, phía trên các con số đã lưu nếu có: chỉ cần khởi động tài khoản một lần bằng `ccam <name>` là Claude Code gia hạn token, hoặc truyền `--refresh`. [Bảng điều khiển](/features/dashboard) gia hạn các token hết hạn giống như `--refresh`. Thông tin đăng nhập đã hết hạn hoàn toàn, do refresh token hết hạn hoặc do Claude Code đã xóa sau khi máy chủ từ chối, hiện `` login expired → `ccam login <name>` `` và cần đăng nhập lại.

```sh
ccam usage --refresh
```

`--refresh` gia hạn các access token đã hết hạn. Thông tin đăng nhập lưu trong Chuỗi khóa (Keychain) của macOS do Claude Code gia hạn: ccam khởi động Claude Code trong chốc lát ở thư mục của tài khoản, nên cách này dùng được cả cho tài khoản đang chạy lẫn tài khoản đã nhập, và thường mất vài giây (tối đa 50 giây). Thông tin đăng nhập nào khác thì ccam tự gia hạn, nhưng chỉ cho tài khoản không có phiên Claude Code nào đang chạy, dù phiên đó được khởi động theo cách nào, và không bao giờ trong `~/.claude` đã nhập; việc đó có thể mất tới 30 giây ([Gia hạn token](#renewing-tokens)). Không thể dùng tùy chọn này cùng `--dry-run`, vì tùy chọn này ghi lại token đăng nhập: `--dry-run cannot be combined with --refresh, which rewrites login tokens`.

## Mức sử dụng trên dòng trạng thái

```sh
ccam statusline install
```

Sau đó, Claude Code hiện tên tài khoản và mức sử dụng trên dòng trạng thái, ví dụ:

```text
[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h
```

Mỗi giới hạn có một thanh 8 ô, tô theo từng phần tám ô, rồi đến phần trăm và, sau `↻`, thời gian còn lại cho đến khi đặt lại (`42m`, `1h52m`, `4d3h`). Thanh và phần trăm màu xanh lá dưới 70%, vàng từ 70% và đỏ từ 90%; khi đặt `NO_COLOR` thì không có màu. `Fable` là giới hạn hàng tuần Fable của tài khoản, lấy từ các con số ccam đã lưu cho tài khoản (dòng trạng thái không bao giờ hỏi endpoint mức sử dụng), và chỉ hiện khi các con số đó có giới hạn này và lần đặt lại của nó chưa qua. ccam làm mờ dòng này khi các con số đã cũ hơn một giờ, trừ khi [bản ghi giới hạn](#the-limit-record) giữ nó ở 100%; phần làm mờ vẫn còn khi đặt `NO_COLOR`, để một con số cũ không trông như còn mới. Từ 90% trở lên, dòng này còn gợi ý `→ ccam next --auto --continue`, trừ khi dòng trạng thái đang bọc một lệnh của riêng bạn. Nếu tài khoản đã có lệnh dòng trạng thái, ccam giữ lệnh đó và thêm tên tài khoản vào phía trước. Dòng trạng thái cũng lưu lại các con số, và `ccam usage` dùng chúng khi endpoint không phản hồi ([bộ thu thập từ dòng trạng thái](#the-status-line-collector)).

`ccam statusline install` không nhận tùy chọn nào. Lệnh này ghi lệnh `ccam statusline` vào `settings.json` của mọi tài khoản. Lệnh được ghi vào đó đọc JSON dòng trạng thái của Claude Code từ đầu vào chuẩn và chỉ có một tùy chọn là `--wrap <command>`, dùng để bọc một lệnh dòng trạng thái có sẵn: ccam thêm tên tài khoản vào trước dòng đầu tiên mà lệnh đó in ra. Cả hai lệnh đều từ chối `--dry-run` với thông báo `` --dry-run is not supported by `ccam statusline`; nothing was changed ``.

## Token và chi phí: `ccam ccusage`

`ccam usage` cho biết một tài khoản đã dùng bao nhiêu trong mỗi giới hạn. Còn [ccusage](https://ccusage.com) thì đếm token và chi phí ước tính trong nhật ký hội thoại của Claude Code. Khi chạy riêng, ccusage chỉ tìm nhật ký của Claude Code trong `~/.claude` và `~/.config/claude` (hoặc các thư mục mà `CLAUDE_CONFIG_DIR` chỉ định), nên tài khoản ccam duy nhất ccusage thấy được là tài khoản được nhập tại chỗ ở `~/.claude`. `ccam ccusage` chạy ccusage với `CLAUDE_CONFIG_DIR` trỏ tới thư mục của mọi tài khoản có hội thoại, để một báo cáo bao quát tất cả:

```sh
ccam ccusage
ccam ccusage daily --breakdown
ccam ccusage claude monthly --json
```

Chạy riêng `ccam ccusage` sẽ in báo cáo theo ngày của ccusage cho mọi tài khoản. ccam đọc các tùy chọn của mình trước; từ đối số đầu tiên không thuộc ccam trở đi, mọi thứ được chuyển cho ccusage đúng như bạn gõ: `daily --breakdown` thêm chi phí theo từng mô hình, còn `claude monthly --json` chỉ tính Claude Code, theo tháng, dưới dạng JSON. `ccam ccusage -- --help` hiện trợ giúp riêng của ccusage. Đối số duy nhất ccam có thể thay đổi là `--config`, khi chạy bằng `bun x` và `npx` (xem bên dưới).

```sh
ccam ccusage -a work blocks --active
ccam ccusage -a work,side weekly
```

`-a` (`--account`) giới hạn báo cáo ở các tài khoản bạn chỉ định, theo tên hoặc số, phân tách bằng dấu phẩy hoặc lặp lại tùy chọn. `blocks --active` hiện khối 5 giờ hiện tại, và mỗi tài khoản có khối riêng, nên hãy chỉ định một tài khoản khi dùng báo cáo này.

Khi có Bun trên `PATH`, ccam chạy `bun x --bun ccusage`: Bun chạy `ccusage` bạn đã cài, hoặc tải từ npm, mà không khởi động Node.js. Khi không có Bun, ccam chạy `ccusage` nếu đã cài, nếu không thì `npx ccusage@latest`, lệnh này sẽ tải ccusage về. Bun và `npx` khởi động trong thư mục riêng của ccam (`~/.local/state/ccam/ccusage`) chứ không phải thư mục bạn đang ở, nên dự án ở đó không thể quyết định chúng chạy gì qua `node_modules/.bin`, một `bin` trong `package.json` hay một registry trong `.npmrc` của dự án. `ccam --dry-run ccusage` in ra lệnh sẽ chạy, kèm lệnh `cd` vào thư mục đó, thay vì chạy thật. Khi không có cách nào dùng được, ccam nhắc bạn cài Node.js, Bun hoặc ccusage. Trên Linux và macOS, ccusage thế chỗ ccam; trên Windows, ccam chờ ccusage chạy xong rồi thoát với mã thoát của ccusage. Trong WSL, ccam bỏ qua `ccusage`, `bun` hoặc `npx` nằm trên ổ đĩa Windows, vì chúng sẽ chạy như chương trình Windows mà không thấy các thư mục tài khoản; khi một `ccusage` của Windows đứng trước ở đó, ccam khởi động bản đã cài trong Linux, hoặc để Bun tải một bản về.

- Báo cáo bao gồm các tài khoản có hội thoại trong thư mục của mình (có thư mục `projects`). Cuộc hội thoại mà các tài khoản dùng chung qua nhóm chỉ được tính một lần.
- Với `-a`, tài khoản dùng chung lịch sử qua nhóm sẽ kéo theo hội thoại của cả nhóm, và ccam cho biết đó là của những tài khoản nào: `ccam: work shares its conversation history with personal, so the report counts their conversations too`.
- ccusage còn báo cáo các công cụ lập trình khác mà ccusage tìm thấy, như Codex, trừ khi bạn chỉ định một công cụ: `ccam ccusage claude daily` chỉ tính Claude Code.
- Khi chạy qua ccam, ccusage chỉ đọc cài đặt (`ccusage.json`) từ `./.ccusage` và các thư mục tài khoản. `--config` chỉ định một tệp khác: `ccam ccusage daily --config ~/.config/claude/ccusage.json`. Vì Bun và `npx` khởi động trong thư mục riêng của ccam, ccam truyền cho chúng `./.ccusage/ccusage.json` qua `--config` khi tệp đó tồn tại và bạn không chỉ định tệp nào, đồng thời đổi `--config` dạng tương đối thành đường dẫn đầy đủ. Khi đó, ccusage đọc các đường dẫn tương đối khác, như `--pi-path`, tính từ thư mục của ccam, nên hãy ghi chúng bằng đường dẫn đầy đủ.
- ccusage sẽ hiểu thư mục có dấu phẩy trong đường dẫn thành hai thư mục, nên ccam từ chối thư mục đó và nêu tên tài khoản; hãy dùng `-a` để loại tài khoản đó ra.
- `ccusage` là một lệnh của ccam, nên tài khoản tên ccusage phải khởi động bằng `ccam run ccusage`; `ccam doctor` cũng nhắc bạn như vậy.

## Token theo từng prompt: `ccam tokens`

```sh
ccam tokens
ccam tokens --hours 72 --limit 0
ccam tokens -a work --json
```

`ccam tokens` đếm số token đã gửi và nhận trong 24 giờ qua, trước hết theo từng tài khoản, rồi theo từng prompt trong 25 prompt gần nhất, dựa trên các cuộc hội thoại có trên máy tính này. `--hours` nhìn ngược xa hơn, `--limit` đặt số prompt được liệt kê (0 để chỉ lấy tổng), và `-a` giới hạn ở một tài khoản. Lệnh này hiển thị số liệu, thời điểm, mô hình và tên thư mục dự án, không bao giờ hiển thị nội dung của prompt hay câu trả lời. Lệnh không cần chương trình nào khác; muốn xem báo cáo theo ngày, tuần hoặc tháng, hãy dùng `ccam ccusage`. [Thẻ Tokens](/features/dashboard#the-tokens-tab) của bảng điều khiển hiển thị số token theo giờ và theo ngày, để thấy xu hướng theo thời gian.

`COST` là chi phí của số token tính bằng đô la Mỹ theo bảng giá niêm yết của Claude API, tính từng yêu cầu một: đầu vào, phần đọc từ bộ nhớ đệm, phần ghi vào bộ nhớ đệm và đầu ra, theo giá của mô hình đã trả lời. Đây là con số ước tính để so sánh; gói đăng ký không bị tính tiền theo con số này. Dấu `+` sau số tiền nghĩa là con số bỏ qua những yêu cầu gửi đến mô hình mà ccam chưa biết giá, còn `-` nghĩa là toàn bộ yêu cầu đều như vậy. Bảng giá đi kèm ccam, nên `ccam update` sẽ mang về giá của các mô hình mới.

Khi các tài khoản dùng chung lịch sử, ccam dựa vào tài khoản mà Claude Code đã ghi vào cuộc hội thoại và vào ghi chú riêng của ccam về từng cuộc hội thoại mà ccam đã chuyển. Những yêu cầu mà cả hai nguồn đều không cho biết tài khoản được liệt kê là `?`. Cuộc hội thoại bạn tự làm tiếp bằng một tài khoản khác vẫn được tính cho tài khoản mà nó bắt đầu.

## Cách hoạt động

### Các con số lấy từ đâu

Các con số đến từ ba nguồn:

- Endpoint mức sử dụng của Anthropic, `GET https://api.anthropic.com/api/oauth/usage`, được gọi bằng thông tin đăng nhập riêng của từng tài khoản. Endpoint này không có tài liệu công khai và có thể thay đổi; `ccam doctor` sẽ báo cho bạn khi định dạng của endpoint thay đổi.
- Các giá trị Claude Code truyền cho lệnh dòng trạng thái, do `ccam statusline` lưu lại.
- Lượt tra cứu của chính Claude Code, khi đặt `usage_source = "claude"` ([xem ở trên](#usage-from-claude-code-itself)).

ccam tra cứu mọi tài khoản cùng lúc, mỗi tài khoản một lượt riêng, và vẽ lại các dòng của tài khoản ngay khi tài khoản đó phản hồi. Bước kết nối được phép mất tối đa 2 giây, còn mỗi tài khoản có tổng cộng 3 giây. Tài khoản lỗi hoặc không phản hồi kịp sẽ hiện các con số đã lưu, nên một tài khoản chậm không bao giờ bắt các tài khoản khác phải chờ. ccam không đi theo chuyển hướng, vì chuyển hướng sẽ gửi token tới nơi khác, và chỉ đọc tối đa 1 MB phản hồi.

<!-- motion:usage-fetch -->

`personal` và `work` phản hồi kịp nên hiện số liệu trực tiếp. `side` mất hơn 3 giây, nên ccam hiện các con số đã lưu của tài khoản này. Sau đó, ccam vẽ một khối cho mỗi tài khoản và chọn tài khoản được nêu tên ở dòng cuối.

Với từng tài khoản, ccam lần lượt kiểm tra như sau:

<!-- motion:usage-cache -->

1. Với `--source cache`, ccam dùng ngay các con số đã lưu.
2. Nếu không có `--no-cache`, ccam dùng kết quả trực tiếp trong `~/.local/state/ccam/usage/<name>.json` được đo chưa đến 60 giây trước, đánh giá theo thời điểm hiện tại: giới hạn nào đã đặt lại kể từ lúc đo thì hiện 0%, và tệp mang thời điểm đi trước đồng hồ không được coi là mới. Chạy `ccam usage` hai lần liên tiếp chỉ tốn một yêu cầu cho mỗi tài khoản.
3. ccam đọc thông tin đăng nhập từ `.credentials.json` (hoặc từ Chuỗi khóa của macOS) mà không thay đổi gì, và chỉ đọc phần `claudeAiOauth`. Nếu không có thông tin đăng nhập của gói đăng ký, tài khoản hiện `not logged in`, hoặc `no limits (API)` khi `.claude.json` chứa API key. Thông tin đăng nhập có refresh token đã hết hạn, hoặc đã bị Claude Code xóa, hiện `` login expired → `ccam login <name>` `` và không được tra cứu.
4. ccam không dùng access token đã hết hạn. Nếu không có `--refresh`, tài khoản hiện các con số đã lưu kèm ``access token expired; `ccam <name>` renews it when it starts``.
5. Nếu không rơi vào các trường hợp trên, ccam gọi endpoint. Mã 401 hoặc 403 được tính là thông tin đăng nhập hết hạn (`login expired: authentication failed (401)`), còn mã trạng thái khác hoặc phản hồi không đọc được thì tính là lỗi; cả hai trường hợp đều dùng lại các con số đã lưu. Lượt tra cứu bị dừng bằng Ctrl+C hiện `cancelled`. Mã 429 nghĩa là endpoint đã nhận quá nhiều yêu cầu cho tài khoản này: ccam ghi `<name>.pause` kèm thời điểm có thể hỏi lại (`Retry-After`, hoặc 5 phút, tối đa một giờ), hiện các con số đã lưu kèm `rate limited by the usage endpoint; asking again after 15:10`, và không gọi endpoint cho tài khoản đó cho đến lúc ấy, kể cả với `--no-cache`. Hỏi lại ngay chỉ khiến giới hạn tốc độ kéo dài thêm.
6. Phản hồi hợp lệ được ghi vào `<name>.json` cùng thời điểm đo.

Với các con số đã lưu, ccam lấy lượt tra cứu được lưu mới nhất (`<name>.json`, hoặc `<name>.claude.json` từ các lượt tra cứu của Claude Code), và nếu `<name>.statusline.json` được ghi sau đó thì đặt giới hạn 5 giờ và hàng tuần của dòng trạng thái đè lên; các giới hạn theo mô hình, vốn không có trên dòng trạng thái, giữ nguyên như lượt tra cứu đã lưu. Giới hạn đã đặt lại kể từ khi các con số được lưu sẽ hiện 0%, vì tỷ lệ cũ không còn đúng. Đó là lý do `personal` trong ví dụ hiện `0%` mà không có thời gian đặt lại.

Endpoint có hai định dạng phản hồi. Định dạng mới có mảng `limits` với các mục `session` (5 giờ), `weekly_all` và `weekly_scoped` (theo mô hình). Định dạng cũ có các đối tượng `five_hour`, `seven_day`, `seven_day_opus` và `seven_day_sonnet`. ccam đọc cả hai: mảng `limits` được ưu tiên, còn các đối tượng cũ bổ sung phần mảng này không có. Phản hồi không có giới hạn nào được coi là định dạng đã thay đổi, và `ccam doctor` sẽ báo cho bạn.

### Bản ghi giới hạn

Khi Claude Code dừng một lượt vì chạm giới hạn sử dụng, hook của [plugin ccam](/docs/install#claude-code-plugin) đọc yêu cầu bị từ chối trong cuộc hội thoại: giới hạn nào đã đầy (5 giờ, hàng tuần, Opus, Sonnet hay Fable) và khi nào giới hạn đó đặt lại. Hook ghi thông tin này vào `~/.local/state/ccam/usage/<name>.limit.json`. ccam đặt bản ghi này đè lên mọi thông tin khác, từ mọi nguồn: mỗi giới hạn trong bản ghi được tính là 100% cho đến khi đặt lại, dù các con số đã lưu cũ hay thấp đến đâu, nên `ccam next --auto`, `ccam pick`, `--fallback` và [`auto_switch`](/features/auto-switch) không chọn lại tài khoản đó trước thời điểm ấy.

Giới hạn có thể kết thúc sớm hơn thời điểm đặt lại, chẳng hạn khi bạn dùng một lượt đặt lại giới hạn (`/limit-reset` trong Claude Code). Vì vậy, nếu một lượt tra cứu endpoint mức sử dụng (của ccam hay của Claude Code) diễn ra từ 5 phút trở lên sau khi chạm giới hạn và cho thấy giới hạn đó dưới 100%, kết quả này được ưu tiên hơn bản ghi ở giới hạn đó. Dòng trạng thái không được tính. Khoảng chờ 5 phút ngăn một tài khoản vừa bị từ chối được chọn lại dựa trên những con số chưa kịp phản ánh giới hạn.

Khi không có thông tin nào khác, tài khoản chỉ hiện nội dung của bản ghi (`source: the usage limit Claude Code reported` khi dùng `-v`). Hook không ghi bản ghi cho các phiên không có người theo dõi (lần chạy `-p` và phiên chạy nền), dù `ccam agent` vẫn tự ghi lại các giới hạn mà các lần chạy của mình gặp phải. Hook cũng không ghi bản ghi khi tổ chức chặn việc sử dụng (chẳng hạn khi tổ chức đã hết mức sử dụng hoặc giới hạn của một nhóm là $0), vì quản trị viên của tổ chức có thể bỏ chặn bất cứ lúc nào. Đăng nhập vào một tài khoản Claude khác bằng `ccam login` sẽ xóa bản ghi; xóa tệp này cũng vậy.

### Gia hạn token

Refresh token được xoay vòng: mỗi lần gia hạn sẽ cấp refresh token mới và vô hiệu hóa token cũ. Nếu ccam gia hạn thông tin đăng nhập trong lúc Claude Code đang chạy bằng cùng tài khoản, phiên đó sẽ bị đăng xuất. Vì vậy, `ccam usage` chỉ đọc token và không bao giờ ghi, trừ khi bạn truyền `--refresh`.

ccam không bao giờ ghi vào Chuỗi khóa (Keychain) của macOS. Với thông tin đăng nhập hết hạn nằm ở đó, ccam khởi động Claude Code trong thư mục của tài khoản bằng yêu cầu mô tả [ở trên](#usage-from-claude-code-itself): Claude Code gia hạn thông tin đăng nhập ngay khi khởi động, dưới các khóa riêng của Claude Code, nên các phiên đang chạy của tài khoản vẫn đăng nhập. Sau đó ccam hỏi endpoint mức sử dụng bằng token đã gia hạn. Mỗi lúc chỉ có một lần gia hạn chạy cho một thông tin đăng nhập, và trong lúc đó `ccam rename`, `remove` và `logout` từ chối chạy. Sau Ctrl+C, lần gia hạn đã bắt đầu được thêm 5 giây trước khi ccam yêu cầu Claude Code thoát. Nếu sau đó thông tin đăng nhập vẫn hết hạn, tài khoản hiện `token not renewed: still expired after running Claude Code`.

Với thông tin đăng nhập trong `.credentials.json`, ccam:

1. từ chối các tài khoản đăng ký tại chỗ bằng `ccam import`, vì lệnh `claude` thông thường có thể đang dùng thông tin đăng nhập đó mà ccam không biết;
2. giữ một tệp khóa, `~/.local/state/ccam/locks/profile-<name>.refresh.lock`, để hai tiến trình ccam không bao giờ cùng gia hạn một token; trong lúc khóa đang bị giữ, tài khoản hiện `token not renewed: another ccam process is using this login right now (a refresh, rename, remove or logout)`. `ccam rename`, `remove` và `logout` cũng giữ khóa này, và từ chối chạy khi đang có một lần gia hạn diễn ra;
3. trong khi giữ khóa, từ chối nếu tài khoản có phiên đang chạy, dù phiên đó được khởi động theo cách nào (qua ccam, bằng `claude` thông thường, từ IDE, hay là phiên chạy nền cùng daemon đứng sau, vốn tự gia hạn thông tin đăng nhập), và bỏ qua yêu cầu nếu một tiến trình khác đã gia hạn token;
4. không gửi gì khi Claude Code đang giữ các khóa gia hạn riêng trong thư mục tài khoản (`.oauth_refresh.lock`, `<folder>.lock`), vì lúc đó Claude Code đang gia hạn chính thông tin đăng nhập ấy;
5. gửi refresh token tới endpoint token và chờ phản hồi tối đa 30 giây, bằng thời gian mà Claude Code dành cho những lần tự gia hạn. Yêu cầu đã gửi đi thì không bao giờ bị ngắt, kể cả bằng Ctrl+C: máy chủ có thể đã xoay vòng refresh token, và chỉ phản hồi của máy chủ mới mang thông tin đăng nhập mới. Ctrl+C hoặc tín hiệu hangup kết thúc các lượt tra cứu khác, và ccam thoát (với mã 130 sau Ctrl+C) khi đã lưu xong phản hồi;
6. lưu trong khi giữ khóa ghi của Claude Code (`.storage-write.lock`) và chỉ thay đổi các trường token của `.credentials.json` theo trạng thái lúc đó: những gì Claude Code ghi trong lúc ấy (như thông tin đăng nhập máy chủ MCP) được giữ nguyên, thông tin đăng nhập mà Claude Code đã gia hạn trong lúc ấy được giữ lại, và một lần đăng xuất không bao giờ bị hoàn tác. Khi phản hồi cho biết thời hạn của refresh token mới, ccam lưu giá trị này vào `refreshTokenExpiresAt`, giống cách Claude Code làm.

Lần gia hạn nào không thành công đều nêu lý do, trên dòng của tài khoản hoặc phía trên các con số đã lưu: chẳng hạn `token not renewed: a session is running`, hoặc `login may be lost: …` khi yêu cầu đã được gửi nhưng phản hồi không dùng được hoặc không lưu được, kèm lời khuyên chạy `ccam login <name>` nếu sau đó Claude Code yêu cầu bạn đăng nhập.

### Bộ thu thập từ dòng trạng thái

Claude Code chạy lệnh dòng trạng thái và truyền cho lệnh này một tài liệu JSON qua pipe. ccam đọc tên mô hình và `rate_limits` từ tài liệu đó:

<!-- motion:usage-statusline -->

1. ccam xác định tài khoản qua `CCAM_PROFILE`, biến mà ccam đặt khi khởi động Claude Code; nếu không có biến này, ccam so khớp `CLAUDE_CONFIG_DIR` với các thư mục tài khoản.
2. ccam đọc `rate_limits.five_hour` và `rate_limits.seven_day`. JSON không có thông tin giới hạn với tài khoản API key, hoặc trước phản hồi đầu tiên của phiên; khi đó ccam không lưu gì.
3. ccam ghi `~/.local/state/ccam/usage/<name>.statusline.json`. `ccam usage` dùng tệp này khi endpoint không phản hồi.
4. ccam in ra `[name] model  5h <bar> N% ↻<left>  7d <bar> N% ↻<left>`. Mô hình bị bỏ khi chưa biết, và một giới hạn bị bỏ khi chưa biết mức sử dụng của nó; `Fable <bar> N% ↻<left>` đi sau các giới hạn này khi các con số đã lưu có giới hạn đó (với lần đặt lại chưa qua), và phần `↻` bị bỏ khi một giới hạn không có lần đặt lại nào đã biết phía trước. Với `--wrap`, ccam chạy lệnh của bạn qua `sh -c` với cùng đầu vào, rồi in đầu ra theo cách Claude Code hiển thị dòng trạng thái: mọi dòng không trống, với `[name]` đứng trước dòng đầu tiên. Nếu lệnh thất bại, dòng trạng thái chỉ hiện tên tài khoản. Trên Windows, ccam chạy lệnh giống như Claude Code: bằng Git Bash nếu đã cài, nếu không thì bằng PowerShell.
5. Khi mức sử dụng 5 giờ hoặc hàng tuần từ 90% trở lên và còn tài khoản khác, dòng thứ hai bên dưới dòng trạng thái hiện `→ ccam next --auto --continue`, ví dụ `[work] Opus  5h ███████▌ 93% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`. Đầu ra của lệnh được bọc không có gợi ý này.

Lệnh được bọc không có giới hạn thời gian riêng: Claude Code cho lệnh dòng trạng thái 10 phút và dừng một lần chạy khi lần cập nhật mới hơn bắt đầu, nên lệnh chậm vẫn hiển thị như khi không có ccam. Khi Claude Code kết thúc ccam, lệnh được bọc cũng kết thúc theo (trên Linux và macOS là cùng mọi tiến trình mà lệnh đó đã khởi động).

`ccam statusline install` ghi `statusLine` vào `settings.json` của từng tài khoản và giữ các khóa khác của đối tượng, như `padding`, `refreshInterval` và `hideVimModeIndicator`. Khi tài khoản đã có lệnh dòng trạng thái, ccam giữ lệnh đó dưới dạng `--wrap '<old command>'`; trên Windows là `--wrap-base64 <base64>`, dạng không cần đặt trong dấu nháy ở cả hai shell. Nếu dòng trạng thái đã chạy ccam (từ đường dẫn khác, hoặc được đặt trong dấu nháy theo cách một phiên bản cũ đã ghi), ccam ghi đè lệnh đó chứ không bọc thêm, và giữ lại lệnh mà lệnh cũ đang bọc.

Trên Windows, đường dẫn tới ccam được ghi bằng dấu gạch chéo xuôi và `~` cho thư mục home (`~/.local/bin/ccam.exe statusline`), dạng mà cả Git Bash lẫn PowerShell đều hiểu. Đường dẫn cần đặt trong dấu nháy được ghi đầy đủ theo shell mà Claude Code dùng: `'…'` cho Git Bash, `& '…'` cho PowerShell. `settings.json` dùng chung qua nhóm chỉ được ghi một lần, qua liên kết, nên mọi tài khoản trong nhóm đều nhận được. Chạy lại lệnh sẽ in `(already set)` cho các tệp đã dùng ccam.

## An toàn và các trường hợp đặc biệt

- `ccam usage` không bao giờ thay đổi tệp token, trừ khi bạn truyền `--refresh`. Khi access token đã hết hạn, hãy chạy tài khoản một lần bằng `ccam <name>` để Claude Code gia hạn. Thông tin đăng nhập đã hết hạn hoàn toàn thì cần `ccam login <name>`.
- `--refresh` không bao giờ đụng tới tệp đăng nhập của tài khoản đang chạy (kể cả khi Claude Code được khởi động không qua ccam) hay của tài khoản được nhập, và để Claude Code gia hạn thông tin đăng nhập trong Chuỗi khóa. Lần gia hạn bị từ chối hiện các con số đã lưu cùng lý do (`token not renewed: …`).
- Endpoint mức sử dụng không có tài liệu công khai và có thể thay đổi. Khi endpoint thay đổi, bạn vẫn thấy các con số đã lưu, và `ccam doctor` báo định dạng đã thay đổi.
- Khi không có con số đã lưu và cũng không có phản hồi, dòng của tài khoản hiện `lookup failed:` kèm lý do, chẳng hạn `no saved usage` khi dùng `--source cache`.
- Các tệp bộ nhớ đệm chỉ chứa tỷ lệ phần trăm và thời điểm đặt lại, không bao giờ chứa token.

## Liên quan

- [Cách ccam chọn tài khoản](/docs/account-selection)
- [Tiếp tục khi chạm giới hạn](/features/next)
- [Tự động đổi tài khoản](/features/auto-switch)
- [Làm gì khi Claude Code chạm giới hạn sử dụng](/guides/usage-limit-workflow)
- [Tham chiếu lệnh](/docs/commands)
