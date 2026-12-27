---
title: "Cách ccam chọn tài khoản"
description: "Khi không nêu tên tài khoản, ccam chọn theo thư mục, luân phiên hoặc theo mức sử dụng. Quy tắc của ccam next, --fallback, ccam pick, ccam agent và auto_switch."
updated: 2026-12-27
order: 4
translation: machine
sourceHash: "c9b799d5ac8f"
---

Khi bạn nêu tên tài khoản, như trong `ccam work`, hoặc dùng lệnh tắt như `ccwork`, ccam khởi động đúng tài khoản đó. Mọi lần khởi động khác đều để ccam tự chọn theo một trong ba quy tắc: thư mục bạn đang ở, luân phiên, hoặc mỗi tài khoản đã dùng bao nhiêu phần giới hạn của mình. Trang này giải thích ba quy tắc đó, lệnh nào dùng quy tắc nào, mức ưu tiên bạn có thể đặt cho tài khoản, và những tài khoản nào không bao giờ được chọn.

## Lệnh nào tự chọn tài khoản

| Lệnh | Cách chọn | Tổ chức khác |
| --- | --- | --- |
| `ccam -p "…"`, `ccam run`, `ccam --dry-run` | Tài khoản của thư mục, nếu không có thì tài khoản mặc định ([bên dưới](#starting-without-an-account-name)) | Không cần chọn: tài khoản đã xác định |
| `ccam next` | Tài khoản đứng sau tài khoản bạn dùng gần nhất ([luân phiên](#taking-turns)) | Có; với `--continue` thì chỉ khi `cross_org = true` |
| `ccam next --auto`, phím `n` trên bảng điều khiển | Tài khoản còn nhiều hạn mức nhất ([theo mức sử dụng](#choosing-by-usage)) | Chỉ với `--cross-org` hoặc `cross_org = true` |
| `ccam --fallback` | Tài khoản bạn nêu tên, hoặc tài khoản của thư mục; khi tài khoản đó chạm giới hạn thì lấy tài khoản kế tiếp theo mức sử dụng ([chi tiết](/features/next#run-again-at-the-limit)) | Chỉ với `cross_org = true` |
| `ccam pick` | Theo mức sử dụng, và các worker khởi động cùng lúc nhận những tài khoản khác nhau ([chi tiết](#spreading-parallel-work)) | Chỉ với `--cross-org` hoặc `cross_org = true` |
| `ccam agent` | Theo mức sử dụng, không bao giờ lấy tài khoản gọi lệnh, trừ khi dùng `--pane` ([Trong herdr](/features/agent#in-herdr)) | Chỉ với `--cross-org` hoặc `cross_org = true` |
| [`auto_switch`](/features/auto-switch) | Theo mức sử dụng, kèm thêm điều kiện ([chi tiết](#when-auto-switch-chooses)) | Không bao giờ |
| `/ccam:switch` với `relay = true` | Tài khoản bạn nêu tên, nếu không có thì theo mức sử dụng | Hỏi bạn trước |

**Seat của gói Team và Enterprise.** Các lựa chọn tự động (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, phím `n` trên bảng điều khiển, và cả [`auto_switch`](/features/auto-switch) khi bạn bật) cũng chuyển qua lại giữa các seat của cùng một tổ chức Claude Team hoặc Enterprise. Việc này có thể vi phạm điều khoản của Anthropic. Hãy đọc [Câu hỏi thường gặp](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) và xác nhận lại với tổ chức của bạn cũng như với Anthropic trước khi dựa vào tính năng này.

## Khởi động không nêu tên tài khoản

Khi bạn không nêu tên tài khoản, ccam dùng:

1. tài khoản đã gán bằng [`ccam folder`](/features/folder) cho thư mục bạn đang ở, hoặc cho thư mục cha gần nhất của thư mục đó;
2. nếu không có, tài khoản mặc định, do `ccam use` đặt;
3. nếu chưa có tài khoản mặc định, tài khoản có số thứ tự nhỏ nhất trong `ccam list`.

Những lần khởi động sau đây không nêu tên tài khoản: `ccam -p "…"` và mọi lần khởi động khác có đối số đầu tiên là một tùy chọn của Claude Code, `ccam run` và `ccam --dry-run` khi đứng một mình, và lần thử đầu tiên của `ccam --fallback -p "…"`. Bảng điều khiển (chỉ gõ `ccam`) mở ra với con trỏ đặt sẵn ở tài khoản đó.

`ccam next` không xét đến thư mục. `ccam pick` chỉ dùng tài khoản của thư mục để biết cần ở lại trong tổ chức nào.

## Luân phiên

Khi không kèm tùy chọn, `ccam next` chọn luân phiên theo thứ tự số. Mỗi lần khởi động qua ccam đều ghi thời điểm vào `~/.local/state/ccam/last-used/<name>`, nhờ đó ccam biết bạn dùng tài khoản nào gần nhất. Từ tài khoản đó, ccam đi tiếp theo thứ tự số, hết danh sách thì quay về đầu, và lấy tài khoản đầu tiên đã đăng nhập:

<!-- motion:next-rotate -->

`work` là tài khoản khởi động gần nhất, nên lượt duyệt bắt đầu ngay sau tài khoản này. `side` chưa đăng nhập nên bị bỏ qua, và `lab` được chọn. Nếu `lab` cũng đã đăng xuất, lượt duyệt sẽ vòng về `personal` (`% len` trong sơ đồ).

- Luân phiên không bao giờ trả về chính tài khoản xuất phát. Nếu không còn tài khoản nào khác đã đăng nhập, lệnh dừng với `no logged-in account other than <name>`.
- Cách này không xét mức sử dụng, nên có thể rơi vào một tài khoản đã chạm giới hạn. `--auto` tránh được chuyện đó.
- Với `--continue`, lượt duyệt bắt đầu từ tài khoản đang giữ cuộc hội thoại và bỏ qua các tài khoản thuộc tổ chức khác, trừ khi `cross_org = true` ([bên dưới](#staying-in-one-organization)).
- Chạy thử (`ccam --dry-run next`) không ghi lại lần khởi động nào, nên không làm lượt luân phiên tiến lên.
- Khi [mức ưu tiên](#priority) đang bật, lượt duyệt đi theo mức ưu tiên trước, rồi theo số thứ tự giữa các tài khoản cùng mức ưu tiên.

## Chọn theo mức sử dụng

`ccam next --auto`, phím `n` trên bảng điều khiển, `--fallback`, `ccam pick`, `ccam agent`, `auto_switch` và relay đều chọn tài khoản còn nhiều hạn mức nhất, tức là tài khoản còn lại nhiều phần giới hạn nhất. ccam tra cứu mức sử dụng của mọi tài khoản ứng viên cùng lúc, giống như [`ccam usage`](/features/usage), rồi đánh giá từng tài khoản theo giới hạn 5 giờ và giới hạn hàng tuần. Khi bạn nêu một mô hình (`--model` cho Claude Code, `ccam pick` hoặc `ccam agent`), giới hạn hàng tuần riêng của mô hình đó cũng được tính (khi tên mô hình có `opus`, `sonnet`, `haiku` hoặc `fable`). Relay và `auto_switch` tính theo mô hình cuộc hội thoại đang dùng. Còn với lệnh `ccam next --continue --auto` bạn tự gõ, hãy thêm mô hình sau `--` (`-- --model opus`) để mô hình đó được tính.

ccam chia các tài khoản thành ba bậc:

<!-- motion:next-auto -->

1. **Còn hạn mức** (Room): mọi giới hạn đều dưới `auto_max_usage` (mặc định 100). Chiến lược chọn trong số các tài khoản này.
2. **Vượt ngưỡng** (Over): dưới 100% nhưng bằng hoặc cao hơn `auto_max_usage`. Bậc này chỉ được dùng khi không tài khoản nào còn hạn mức, và khi đó chiến lược `headroom` quyết định. Khi công việc được chia cho nhiều tài khoản, tài khoản vừa được chọn bị xếp cuối, dù vì thế ccam phải lấy một tài khoản đã vượt `auto_max_usage` ([bên dưới](#spreading-parallel-work)).
3. **Đầy** (Full): có một giới hạn ở mức 100%, hoặc ccam không biết mức sử dụng 5 giờ. Tài khoản ở bậc này không bao giờ được chọn, trừ một ngoại lệ: `--fallback`, và `ccam agent` khi chạy tiếp sau một lần chạm giới hạn, thử các tài khoản chưa rõ mức sử dụng sau cùng.

Chọn chiến lược trong thẻ Settings của [bảng điều khiển](/features/dashboard), ccam lưu lựa chọn đó thành `auto_strategy` trong `config.toml`; `--strategy` ghi đè cho riêng một lệnh:

| Chiến lược | Chọn | Phù hợp khi |
| --- | --- | --- |
| `headroom` (mặc định) | Trong các tài khoản có mức sử dụng 5 giờ cách mức thấp nhất không quá 3 điểm, lấy tài khoản đã dùng ít nhất trong tuần. Tài khoản ở 12% thắng tài khoản ở 10% nếu đã dùng ít hơn trong tuần, nhưng tài khoản ở 14% thì không | Cần nhiều hạn mức nhất ngay lúc này |
| `expiring` | Tài khoản có giới hạn 5 giờ đặt lại sớm nhất | Tận dụng hạn mức 5 giờ trước khi bị đặt lại mà chưa dùng hết |
| `expiring-weekly` | Tài khoản có giới hạn hàng tuần đặt lại sớm nhất. Tài khoản chưa biết lần đặt lại hàng tuần xếp cuối, và mức sử dụng 5 giờ quyết định khi bằng nhau | Tận dụng hạn mức hàng tuần trước khi bị đặt lại mà chưa dùng hết |
| `balance` | Tài khoản còn nhiều hạn mức hàng tuần nhất tính trên mỗi ngày còn lại trước lần đặt lại hàng tuần; mỗi phiên ccam đang chạy bằng tài khoản đó được trừ vào phần này | Dùng hạn mức hàng tuần đều tay qua nhiều phiên |

Các con số theo đúng quy tắc của `ccam usage`: số liệu chưa quá 60 giây thì được dùng lại, còn tài khoản không phản hồi hoặc có access token đã hết hạn thì được đánh giá theo số liệu đã lưu. Một giới hạn đã lưu mà thời điểm đặt lại đã qua thì được tính là 0%. Với nguồn mặc định `live`, lượt tra cứu của mỗi tài khoản được chờ tối đa 3 giây, và ccam không bao giờ gia hạn thông tin đăng nhập khi chọn tài khoản. Với `usage_source = "claude"`, Claude Code tự tra cứu các con số (tối đa 20 giây, hoặc 50 giây khi token sắp hết hạn) và gia hạn token khi khởi động.

Nếu Claude Code đã từ chối một yêu cầu vì một giới hạn, giới hạn đó được tính là 100% cho đến khi đặt lại, bất kể các con số nói gì: [plugin ccam](/docs/install#claude-code-plugin) ghi lại giới hạn này ([bản ghi giới hạn](/features/usage#the-limit-record)). Vì vậy, tài khoản vừa chạm giới hạn không được chọn lại trước lần đặt lại, kể cả khi số liệu đã lưu đã cũ. Chỉ một lượt tra cứu mức sử dụng diễn ra từ 5 phút trở lên sau lúc chạm giới hạn và cho thấy giới hạn đó còn hạn mức mới kết thúc tình trạng này sớm hơn, chẳng hạn sau một lượt đặt lại giới hạn (`/limit-reset` trong Claude Code).

Khác với luân phiên, `--auto` có thể chọn lại tài khoản bạn dùng gần nhất nếu tài khoản đó vẫn còn nhiều hạn mức nhất.

## Mức ưu tiên

Bạn có thể cho ccam biết nên dùng tài khoản nào trước. Hãy đặt cho tài khoản một mức ưu tiên, là số nguyên từ 1 trở lên: số nhỏ hơn được dùng trước. Mức ưu tiên chỉ có tác dụng khi `use_priority = true`, nên bạn có thể tắt chúng mà không mất giá trị đã đặt. Trong [bảng điều khiển](/features/dashboard), phím `p` trên thẻ Accounts đặt mức ưu tiên cho tài khoản đang chọn và `Use priorities` trong thẻ Settings bật hoặc tắt mức ưu tiên; hoặc sửa `config.toml`:

```toml
use_priority = true

[[profile]]
name = "personal"
slot = 1
priority = 1   # used first

[[profile]]
name = "work"
slot = 2
priority = 2
```

- **Chọn theo mức sử dụng**: trong các tài khoản còn hạn mức (dưới 100%, và đã biết mức sử dụng 5 giờ), chỉ những tài khoản có số ưu tiên thấp nhất được xét. Một tài khoản được dùng cho đến khi đầy, kể cả vượt `auto_max_usage`; sau đó `auto_max_usage` và chiến lược chọn giữa các tài khoản cùng mức ưu tiên, như ở trên. Khi mọi tài khoản có số thấp nhất đều đã đầy, ccam dùng số kế tiếp.
- **Luân phiên**: `ccam next` thông thường duyệt các tài khoản theo thứ tự ưu tiên, rồi theo số thứ tự.
- Tài khoản không có mức ưu tiên đứng sau mọi tài khoản có mức ưu tiên.
- Khi mức ưu tiên quyết định lựa chọn, lý do sẽ nói rõ điều đó: `priority 1; 60% of its 5 hours used, the least`.
- `--fallback` thử các tài khoản chưa rõ mức sử dụng sau cùng, theo cùng thứ tự.
- Việc chia việc chạy song song vẫn áp dụng: tài khoản được chọn trong 2 phút gần nhất đứng cuối, bất kể mức ưu tiên.

## Những tài khoản không bao giờ được chọn

`ccam next`, `--auto`, `--fallback`, `ccam pick`, `ccam agent` và `auto_switch` đều bỏ qua:

- tài khoản không có thông tin đăng nhập dùng được: chưa từng đăng nhập, đã đăng xuất, hoặc có thông tin đăng nhập đã hết hạn hoàn toàn (`ccam login <name>` khắc phục trường hợp này);
- tài khoản bạn đã loại bằng `ccam config set <name>.auto false`, hoặc bằng phím `t` trên thẻ Accounts của bảng điều khiển. `ccam <name>` vẫn khởi động các tài khoản này, và `auto_switch` vẫn chuyển các phiên của chính chúng đi khi chạm giới hạn;
- tài khoản dùng API key, kể cả tài khoản đăng nhập bằng Console, vì chúng không có giới hạn của gói ([Tài khoản API key](/features/api));
- với các lựa chọn theo mức sử dụng, tài khoản đã ở 100% và tài khoản chưa rõ mức sử dụng 5 giờ (nhưng hãy xem lại bậc Đầy ở trên);
- tài khoản dùng token từ `claude setup-token`, trừ khi bạn cho phép các tổ chức khác, vì ccam không biết token đó thuộc gói đăng ký của ai ([Tài khoản setup-token](/features/api#setup-token-accounts));
- với `ccam agent`, chính tài khoản gọi lệnh, trừ khi dùng `--pane` ([Trong herdr](/features/agent#in-herdr)).

Phím `n` trên bảng điều khiển và dòng cuối của `ccam usage` chỉ nhìn vào số liệu mức sử dụng và không kiểm tra thông tin đăng nhập, nên có thể nêu tên một tài khoản đã hết hạn đăng nhập. `ccam next --auto` thì bỏ qua tài khoản đó.

## Ở lại trong một tổ chức

Khi chọn theo mức sử dụng và khi chạy `ccam next --continue`, ccam chỉ chọn trong các tài khoản cùng loại với tài khoản bạn rời đi: các seat của cùng một tổ chức Claude Team hoặc Enterprise, hoặc các gói cá nhân (Pro và Max). Nhờ vậy, công việc từ tài khoản công ty không tiếp tục trên tài khoản riêng của bạn, và ngược lại. Tài khoản bạn rời đi là tài khoản của cuộc hội thoại khi dùng `--continue`, tài khoản bạn dùng gần nhất với `ccam next --auto`, tài khoản của thư mục với `ccam pick`, tài khoản gọi lệnh với `ccam agent`, và tài khoản đang ở dưới con trỏ trên bảng điều khiển.

- ccam biết tổ chức của mỗi tài khoản qua tệp `.claude.json` của tài khoản đó, hoặc qua thông tin `ccam login` đã ghi lại khi tệp này không cho biết. Tài khoản mà ccam không xác định được tổ chức có thể ghép với bất kỳ tài khoản nào.
- Hai thư mục cùng đăng nhập vào một tài khoản Claude thì dùng chung giới hạn của tài khoản đó, nên ccam không bao giờ chuyển từ thư mục này sang thư mục kia, kể cả khi có `cross_org`.
- `--cross-org`, hoặc `cross_org = true` trong `config.toml`, cho phép ccam chọn cả trong các tổ chức khác. `--fallback` và phím `n` trên bảng điều khiển chỉ làm theo `cross_org = true`.
- `auto_switch` không bao giờ rời khỏi tổ chức, bất kể `cross_org` đặt thế nào.
- Sau `/ccam:switch`, muốn chuyển sang tổ chức khác thì ccam luôn chờ bạn đồng ý ([chi tiết](/features/next#inside-claude-code)).

Khi quy tắc này khiến không còn tài khoản nào để chọn theo mức sử dụng, ccam báo: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.

## Chia việc chạy song song

Mức sử dụng của một tác vụ mới phải một lúc sau mới hiện trong các con số, nên các worker khởi động cùng lúc đều sẽ thấy cùng một tài khoản là tài khoản còn nhiều hạn mức nhất. `ccam pick` và `ccam agent` ghi lại mỗi lần chọn trong `~/.local/state/ccam/picks/<name>` và xếp các tài khoản được chọn trong 2 phút gần nhất xuống sau các tài khoản khác. Nhờ vậy, các worker khởi động cùng lúc nhận những tài khoản khác nhau, miễn là còn đủ tài khoản còn hạn mức. Khi mọi tài khoản còn hạn mức đều vừa được chọn, các worker tiếp theo được chia theo phần hạn mức còn lại của từng tài khoản, có tính cả những lần chọn gần đây ([Cách hoạt động](/features/pick#how-it-works)). `auto_switch` cũng ghi lại các lần chuyển của mình theo cách này.

Các lần chọn diễn ra lần lượt dưới một khóa (`~/.local/state/ccam/picks.lock`), nên hai script khởi động cùng lúc vẫn thấy lựa chọn của nhau. ccam không giữ chỗ tài khoản đã chọn, nên tác vụ nào cần chạy tiếp được khi chạm giới hạn thì hãy thêm `--fallback`. Chiến lược `balance` cũng phân tán các phiên, vì mỗi phiên đang chạy đều bị trừ vào tài khoản tương ứng.

## Khi auto_switch chọn tài khoản

[`auto_switch`](/features/auto-switch) chọn theo mức sử dụng giống `--auto` (`auto_max_usage`, `auto_strategy` và mô hình của cuộc hội thoại), trong các tài khoản cùng loại với tài khoản đang rời đi. Ngoài ra, tài khoản được chọn phải:

- đã đăng nhập bằng thông tin đăng nhập mà Claude Code gia hạn được;
- không đăng nhập vào cùng tài khoản Claude với tài khoản đang rời đi;
- không dùng API key;
- có gói ccam nhận biết được;
- không bật tín dụng sử dụng, theo những gì lượt tra cứu mức sử dụng của chính ccam cho thấy;
- đã tin cậy thư mục này trong Claude Code;
- nếu cuộc hội thoại chạy với một agent, phải có cùng các agent với tài khoản đang rời đi: thư mục `agents`, thư mục `plugins` và `settings.json` của hai bên đều phải là cùng một bản (qua một nhóm), hoặc cùng không có.

Tài khoản mà một phiên khác vừa chuyển sang trong 2 phút gần nhất bị xếp sau các tài khoản khác. Lựa chọn phải xong trong khoảng 6 giây; nếu các lượt tra cứu mức sử dụng lâu hơn thế, phiên vẫn ở lại tài khoản cũ. Với `usage_source = "claude"`, `auto_switch` chỉ quyết định dựa trên số liệu đã lưu, và vì khi đó ccam không biết tín dụng sử dụng có bật hay không, ccam coi như đang tắt.

## Khi không tài khoản nào còn hạn mức

Khi lựa chọn theo mức sử dụng không tìm được tài khoản nào, ccam thoát với mã 75 (`EX_TEMPFAIL`), để script phân biệt được "thử lại sau" với một lỗi thật sự. Luân phiên thì khác: lệnh dừng với `no logged-in account other than <name>` và mã 1. ccam báo `no logged-in account to pick` khi không tài khoản nào đăng nhập, và `` no account with known usage and headroom (see `ccam usage`) `` khi mọi tài khoản đều đầy hoặc chưa rõ mức sử dụng.

Với `--wait`, `ccam next --auto`, `ccam pick` và `ccam agent` chờ thay vì thoát. ccam đợi đến lần đặt lại sớm nhất trong các tài khoản đã đầy (30 giây sau thời điểm đặt lại, khi lượt tra cứu mức sử dụng đã thấy chu kỳ giới hạn mới), in `ccam: no account has room; waiting until 15:10` rồi chọn lại. Nếu không tài khoản nào cho biết khi nào đặt lại, ccam xem lại sau 10 phút. `--wait` không kèm giá trị thì chờ tối đa 5 giờ, còn `--wait=2h` đặt thời gian chờ tối đa; giá trị phải viết sau dấu `=`. Nếu hết thời gian mà vẫn không tài khoản nào có lại hạn mức, ccam thoát với mã 75. `--fallback` cũng chờ như vậy khi bạn đặt `--wait` trước tên tài khoản ([chi tiết](/features/next#run-again-at-the-limit)).

`auto_switch` không bao giờ chờ: khi không còn tài khoản nào khác còn hạn mức, Claude Code xử lý giới hạn như thường lệ ([bạn sẽ thấy gì](/features/auto-switch#when-nothing-moves)).

## Cài đặt

Cài đặt chung cho mọi tài khoản nằm ở đầu `config.toml`, phía trên `[[group]]`, `[[profile]]` hoặc `[[folder]]` đầu tiên. Cài đặt nằm bên dưới một trong các khai báo đó thuộc về bảng ấy: ccam cảnh báo ở mỗi lần khởi động, và các lệnh lưu cấu hình từ chối chạy cho đến khi bạn dời cài đặt lên trên. `ccam config set <setting> <value>` đổi một cài đặt mà không cần mở tệp.

```toml
# ~/.config/ccam/config.toml
auto_max_usage = 80        # keep 20% of each account for interactive work
auto_max_weekly = 97       # a line of its own for the weekly windows
auto_strategy = "expiring" # or "headroom" (the default), "expiring-weekly" or "balance"
cross_org = false          # true: --auto, pick and agent may choose in other organizations
use_priority = true        # each account's priority = N counts (lower first)
```

| Cài đặt | Cho riêng một lệnh | Mặc định |
| --- | --- | --- |
| `auto_max_usage` | `--max-usage <1-100>` | 100 |
| `auto_max_weekly` | không có | không có: `auto_max_usage` áp dụng cho mọi giới hạn |
| `max_usage` của một tài khoản | `--max-usage <1-100>` | không có: `auto_max_usage` áp dụng |
| `auto` của một tài khoản | không có | `true` |
| `auto_strategy` | `--strategy headroom\|expiring\|expiring-weekly\|balance`, hoặc thẻ Settings của bảng điều khiển | `headroom` |
| `cross_org` | `--cross-org` | `false` |
| `use_priority` | không có | `false` |

## Liên quan

- [Tiếp tục khi chạm giới hạn](/features/next)
- [Tự động đổi tài khoản](/features/auto-switch)
- [Mức sử dụng của mọi tài khoản](/features/usage)
- [Chọn tài khoản cho script](/features/pick)
- [Subagent trên các tài khoản khác](/features/agent)
