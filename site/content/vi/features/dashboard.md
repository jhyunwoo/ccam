---
title: "Bảng điều khiển"
description: "ccam trên terminal mở bảng điều khiển toàn màn hình gồm tài khoản, nhóm, quy tắc thư mục, tiện ích mở rộng và kiểm tra; mọi thay đổi đều hiện kế hoạch trước."
updated: 2026-12-30
order: 10
translation: machine
sourceHash: "a910039104e5"
---

Khi đầu vào và đầu ra chuẩn là terminal, `ccam` không kèm đối số sẽ mở bảng điều khiển toàn màn hình; nếu không, lệnh in ra kết quả của `ccam list`. Bảng điều khiển hiển thị mọi tài khoản cùng mức sử dụng và nhóm của từng tài khoản, và làm được những việc các lệnh làm: khởi động, thêm tài khoản, đăng nhập, thay đổi nhóm, đặt quy tắc thư mục, liệt kê phiên chạy nền, kiểm tra và sửa lỗi. Khi bạn khởi động một tài khoản hoặc gắn vào một phiên chạy nền, bảng điều khiển đóng lại; khi bạn thêm tài khoản hoặc đăng nhập, bảng điều khiển tạm nhường terminal trong chốc lát rồi quay lại.

```console
 ccam v0.14.0 · 3 accounts · 2 groups               ✔ default · ▸ this folder · • running

 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Your Claude accounts and their usage limits; enter launches the selected one.

 All accounts (2 of 3)  5-hour ████░░░░  48%   Weekly ██████░░  70%   Fable ████░░░░  49%
    # Account       5-hour        Weekly        Fable         Last  Groups
   1. personal ✔  ↻  72% 1h 40m    41% 3d 6h     88% 3d 6h    -     default
 ❯ 2. work      ▸•   25% 4h 12m   100% 22m       10% 5d 2h    -     default team
   3. side          ✘ not logged in                           -     no group

 enter to launch · n for most room · r to refresh · a to add · ? for shortcuts
```

Dòng dưới tên các thẻ tóm tắt trong một câu công dụng của thẻ hiện tại. Trên terminal rộng hơn, thẻ Accounts hiển thị thêm email của từng tài khoản. Trên terminal rộng khoảng 92 cột trở lên, cuối dòng tên thẻ ở mọi thẻ cho biết [`auto_switch`](/features/auto-switch) đang bật hay tắt (Linux và macOS; Windows bỏ qua cài đặt này); [thẻ Settings](#the-settings-tab) bật hoặc tắt tính năng này. Khi tính năng này bật, thẻ Health liệt kê những điều kiện còn thiếu: Claude Code 2.1.214 trở lên, và plugin ccam được bật trong mọi tài khoản đăng nhập bằng gói đăng ký Claude. Khi [mức ưu tiên](/docs/account-selection#priority) đang bật, dòng thẻ còn hiển thị `priority on` nếu còn chỗ, và thẻ Accounts thêm cột `Prio` (`-` nếu không có). Khi các tài khoản được chọn theo một [chiến lược](/docs/account-selection#choosing-by-usage) khác mặc định, dòng thẻ nêu tên chiến lược đó nếu còn chỗ: `by weekly reset`, `by 5-hour reset` hoặc `by balance`. Terminal hẹp bỏ `priority on` trước, rồi đến chiến lược.

Mỗi lần mở, bảng điều khiển hỏi GitHub trong nền xem đã có bản phát hành ccam mới hơn chưa; khung hình đầu tiên không bao giờ phải chờ việc này, và khi bạn không có mạng thì không hiện gì cả. Nếu có bản mới, một dòng dưới tiêu đề sẽ gợi ý cập nhật:

```console
 ● ccam 0.10.2 is available (you have 0.10.1) · press U to update
```

Phím `U` hỏi trước, rồi cập nhật giống như [`ccam update`](/features/update): bản phát hành được kiểm tra với mã băm SHA-256 rồi thay ccam trong một bước. Bảng điều khiển bạn đang dùng vẫn là phiên bản cũ, nên hãy thoát rồi chạy lại `ccam`. Khi không cập nhật được tại đây, chẳng hạn với ccam cài từ gói `.deb`, bảng điều khiển hiện lời khuyên giống `ccam update` và vẫn giữ lời mời cập nhật.

Khung hình đầu tiên chỉ vẽ từ `config.toml`, mất chưa tới 100 ms; mức sử dụng được điền dần khi từng tài khoản phản hồi. Mỗi giới hạn có một cột riêng: giới hạn 5 giờ, giới hạn hàng tuần cho mọi mô hình, và giới hạn hàng tuần riêng của Fable; `-` nghĩa là tài khoản không có giới hạn đó. Mỗi cột hiện phần trăm đã dùng và thời gian còn lại đến lần đặt lại (`1h 40m`, `3d 6h`), đếm ngược trong lúc bảng điều khiển còn mở; terminal rộng khoảng 94 cột trở lên còn vẽ thêm một thanh trước con số phần trăm. Con số phần trăm chuyển sang màu vàng ở 80% và màu đỏ ở 100%. `↻` đánh dấu tài khoản đang giữ một lượt đặt lại giới hạn chưa dùng, có thể dùng bằng lệnh `/limit-reset` của Claude Code. ccam chỉ biết tài khoản còn lượt đặt lại hay không qua những gì Claude Code đã lưu trong thư mục của tài khoản ở lần chạy gần nhất trong vòng ba ngày, nên tài khoản không có dấu này vẫn có thể còn lượt đặt lại, và bảng điều khiển không biết được còn bao nhiêu lượt. Nếu một lượt tra cứu thất bại, các giá trị trong bộ nhớ đệm được hiện mờ. Giới hạn nào Claude Code báo đã đầy thì hiện 100% cho đến khi đặt lại.

Tài khoản có access token đã hết hạn, như sau vài giờ không dùng, lúc đầu hiện các giá trị trong bộ nhớ đệm ở dạng mờ; trong lúc đó ccam gia hạn token, giống [`ccam usage --refresh`](/features/usage#expired-logins), rồi hiện các giá trị hiện tại. Khi không gia hạn được token, các giá trị vẫn mờ, hoặc nếu chưa có giá trị nào thì hiện dòng `⚠ token expired` mờ. Chẳng hạn, ngoài Chuỗi khóa (Keychain) của macOS, ccam không gia hạn thông tin đăng nhập của tài khoản đang chạy. Khi thư mục của một tài khoản khác giữ cùng thông tin đăng nhập, ccam chỉ gia hạn khi bạn nhấn `r`, vì việc gia hạn làm tài khoản kia bị đăng xuất. `⚠ login expired` nghĩa là tài khoản cần chạy `ccam login`.

Khi có từ hai tài khoản trở lên, dòng phía trên bảng cho biết mức đã dùng của giới hạn trên mọi tài khoản: với từng giới hạn, đó là phần trăm trung bình của những tài khoản có số liệu, tài khoản chạm giới hạn tính là 100%. `All accounts (2 of 3)` nghĩa là có một tài khoản chưa có dữ liệu (đang tải, đã đăng xuất hoặc dùng API key); Fable chỉ tính những tài khoản có giới hạn Fable. Trên terminal hẹp hơn khoảng 75 cột, dòng này chỉ hiện con số phần trăm, không có thanh; dưới khoảng 62 cột, dòng này bắt đầu bằng `All (2 of 3)`. Khi màn hình không đủ chỗ cho mọi tài khoản, dòng này và các đầu cột vẫn nằm phía trên danh sách, còn `↑ 2 more` và `↓ 1 more` đếm số tài khoản nằm ngoài tầm nhìn.

## Các thẻ

| Thẻ | Nội dung | Phím |
| --- | --- | --- |
| Accounts | số thứ tự, tên, email, mức sử dụng 5 giờ, hàng tuần và Fable kèm thời gian đến mỗi lần đặt lại, lần dùng gần nhất, nhóm; `✔` tài khoản mặc định, `▸` tài khoản của thư mục này, `•` đang chạy (kể cả Claude Code khởi động không qua ccam: `claude` thông thường, IDE, phiên chạy nền và daemon của chúng), `↻` còn một lượt đặt lại giới hạn chưa dùng | xem bên dưới |
| Agents | những gì [`ccam agents`](/features/agents) liệt kê: phiên chạy nền và phiên đang mở của mọi tài khoản, kèm trạng thái, thư mục và thời điểm bắt đầu (xem bên dưới) | `enter` gắn vào (như `ccam attach`), `x` dừng, `r` tải lại |
| Tokens | số token đã gửi và nhận theo từng giờ hoặc từng ngày, của mọi tài khoản hoặc một tài khoản, dưới dạng biểu đồ và bảng (xem bên dưới) | `d` theo giờ hoặc ngày, `a` tài khoản tiếp theo, `↑`/`↓` di chuyển, `r` đếm lại |
| Groups | từng nhóm, những gì nhóm dùng chung và các tài khoản trong nhóm, cùng các tài khoản không thuộc nhóm nào | `enter` sửa, `n` tạo mới, `e` đổi tên, `x` xóa |
| Folders | các quy tắc [`ccam folder`](/features/folder) và quy tắc đang áp dụng ở đây, kể cả khi bạn vào thư mục qua liên kết tượng trưng (quy tắc mới được lưu với đường dẫn đã phân giải liên kết) | `n` dùng một tài khoản ở đây, `enter` thay đổi, `x` xóa |
| Extensions | những gì [`ccam ext`](/features/ext) hiển thị: mỗi tiện ích mở rộng hiện một lần, kèm các nhóm cung cấp tiện ích đó, `off:` các tài khoản chưa bật một plugin, các máy chủ riêng của tài khoản chỉ áp dụng cho thư mục này, `This folder's project`, và các vấn đề không thuộc tài khoản nào | `r` tải lại |
| Sign-ins | các máy chủ MCP mà từng tài khoản vẫn cần đăng nhập, kèm liên kết đăng nhập và trạng thái của liên kết đó (xem bên dưới) | `enter` mở liên kết, `o` mở mọi liên kết đang chờ, `p` dán URL chuyển hướng, `x` bỏ qua, `r` kiểm tra lại |
| Health | những gì [`ccam doctor`](/features/doctor) báo cáo, mỗi tài khoản một hộp (xem bên dưới) | `f` sửa hộp đang chọn, `F` sửa tất cả (`doctor --fix`), `↑`/`↓` di chuyển giữa các hộp |
| Settings | [mức ưu tiên](/docs/account-selection#priority) đang bật hay tắt, cách [chọn tài khoản theo mức sử dụng](/docs/account-selection#choosing-by-usage) và [`auto_switch`](/features/auto-switch) đang bật hay tắt (xem bên dưới) | `↑`/`↓` di chuyển, `enter` bật, tắt hoặc chọn |

`←`/`→` hoặc `Tab` để chuyển thẻ, `?` liệt kê các phím của thẻ hiện tại, `r` làm mới mức sử dụng (bỏ qua bộ nhớ đệm ngắn hạn và gia hạn các access token đã hết hạn) đồng thời tải lại các thẻ Agents, Tokens, Extensions, Sign-ins và Health, còn `q` hoặc `Esc` để thoát. Khi thoát hoặc khởi động một tài khoản, bảng điều khiển chờ lượt gia hạn đã gửi đi hoàn tất: máy chủ có thể đã thay refresh token, và chỉ phản hồi của máy chủ mới mang thông tin đăng nhập mới.

## Phím trên thẻ Accounts

| Phím | Tác dụng |
| --- | --- |
| `Enter` | Khởi động Claude Code bằng tài khoản đang chọn |
| `1`–`9` | Di chuyển tới tài khoản mang số đó; gõ nhanh `1` `2` để tới số 12. Chỉ `Enter` mới khởi động |
| `↑`/`↓`, `k`/`j` | Di chuyển |
| `n` | Khởi động tài khoản mà [`ccam next --auto`](/features/next) sẽ chọn ([cách chọn](/docs/account-selection#choosing-by-usage)) |
| `o` | Khởi động kèm tùy chọn: `--continue`, `--resume`, đối số khác, hoặc chạy thử |
| `u` | Chi tiết mức sử dụng: giới hạn 5 giờ, hàng tuần và theo mô hình cùng thời điểm đặt lại, tài khoản có còn lượt đặt lại giới hạn chưa dùng hay không, và các con số lấy từ đâu |
| `a` | Thêm tài khoản (trình hướng dẫn ở bên dưới) |
| `l` | Đăng nhập lại |
| `s` | Chọn nhóm cho tài khoản |
| `d` | Đặt làm tài khoản mặc định |
| `f` | Dùng tài khoản này trong thư mục hiện tại |
| `e` | Đổi tên tài khoản |
| `c` | Đặt hoặc xóa lệnh tắt của tài khoản |
| `p` | Đặt [mức ưu tiên](/docs/account-selection#priority) của tài khoản: từ 1 trở lên, số nhỏ hơn được dùng trước; để trống nếu không đặt. Mức ưu tiên chỉ có tác dụng khi đã bật trong [thẻ Settings](#the-settings-tab) |
| `x` | Xóa tài khoản (hỏi trước, chọn sẵn No) |

## Thẻ Health

Khi bạn mở, thẻ Health chạy các mục kiểm tra của [`ccam doctor`](/features/doctor) và vẽ cùng một giao diện: dòng đầu có một ký hiệu cho mỗi tài khoản, tiếp theo là mỗi tài khoản một hộp. Mỗi hàng trong hộp là một mục đã kiểm tra, đứng đầu là `Folder`, `Login` và `Share links`, đánh dấu `✔` ổn, `ℹ` thông tin, `⚠` cảnh báo hoặc `✘` lỗi, nên bạn thấy ngay tài khoản nào gặp vấn đề và ở chỗ nào. Các kết quả không thuộc tài khoản nào nằm trong hộp `General`.

```console
 ✘ personal   ⚠ work

 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

 4 problems; f repairs the selected box, F all of them (ccam doctor --fix).
```

`↑`/`↓` di chuyển từ hộp này sang hộp khác, và hộp đang chọn có viền màu nhấn. `f` chỉ sửa hộp đang chọn, giống như `ccam doctor --fix`: ở hộp của một tài khoản, phím này chỉ sửa riêng tài khoản đó, còn ở hộp `General` thì sửa các kết quả không thuộc tài khoản nào (đường dẫn plugin và lệnh tắt); mọi tài khoản khác chỉ được kiểm tra lại. Phím này hỏi trước (``Like `ccam doctor --fix`: missing links and group folders are made, and a real file where a link belongs is backed up first; where the group has its own copy, the account then sees the group's. Nothing is lost.``), và hộp nào không có gì để sửa thì chỉ báo `nothing to repair in <name>`. `F` sửa mọi thứ cùng lúc, như `ccam doctor --fix`, còn `r` kiểm tra lại.

## Thẻ Agents

Thẻ Agents hiển thị những gì [`ccam agents`](/features/agents) in ra: phiên chạy nền và phiên đang mở của mọi tài khoản, kèm tài khoản sở hữu từng phiên. Thẻ hỏi Claude Code của mọi tài khoản cùng lúc (`claude agents --json`, mỗi tài khoản chờ tối đa 15 giây) khi bạn mở thẻ lần đầu, khi nhấn `r`, sau khi dừng một phiên và sau khi cấu hình thay đổi. Trong lúc chờ, thẻ hiện `Asking every account's Claude Code for its sessions…` cho đến khi mọi tài khoản đã trả lời.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Background agents and open sessions of every account; enter attaches to one.

    Account   ID        Name   State          Folder      Started
 ❯  work      -         -      open (busy)    ~/code/web  now
    personal  49ec0028  probe  blocked, idle  ~/code/app  12m

 ✘ lab: could not list its sessions: exit status 1 'claude agents --json' is
   not available in this environment.

 enter to attach · x to stop · r to reload · ? for shortcuts
```

`State` cho biết trạng thái của phiên chạy nền và tiến trình của phiên đang làm gì, hoặc là `open` với phiên tương tác, giống trong `ccam agents`. Nếu không hỏi được một tài khoản, một dòng `✘` dưới danh sách sẽ hiện những gì Claude Code trả về, như `lab` ở trên, tài khoản đã tắt chế độ xem agent. Các phiên chạy nền đã kết thúc không được liệt kê (`ccam agents --all` thì có), và khi mọi tài khoản đã trả lời mà không có phiên nào, thẻ báo ``No sessions. Start one in the background with `ccam <account> --bg "…"`.`` Trên terminal hẹp, thẻ bỏ bớt cột `Started`, rồi `Name`, rồi `Folder`, và cắt bớt phần bên trái của các đường dẫn thư mục dài.

Nhấn `Enter` trên một phiên chạy nền sẽ đóng bảng điều khiển và mở phiên đó ngay trong terminal này bằng tài khoản của phiên, giống `ccam attach <id>`; bảng điều khiển không quay lại nữa (trong Claude Code, `←` đưa bạn tới chế độ xem agent, còn `Ctrl+Z` về shell). Phiên đang mở không có ID, nên với phiên này, `Enter` và `x` chỉ báo rằng cần chọn một phiên chạy nền. `x` hỏi trước, chọn sẵn `No, keep it`: ``It runs as personal. Like `ccam personal stop 49ec0028`, Claude Code stops it and keeps its conversation, which `ccam attach 49ec0028` opens again.`` Nếu bạn đồng ý, ccam chạy `claude stop <id>` bằng tài khoản đó, báo ``49ec0028 (personal) stopped; `ccam attach 49ec0028` opens it again`` hoặc lý do không dừng được, rồi đọc lại danh sách.

## Thẻ Tokens

Thẻ Tokens cho biết các tài khoản đã dùng bao nhiêu token trong mỗi giờ và chi phí tính theo giá API, để bạn thấy công việc diễn ra lúc nào và thay đổi ra sao qua các ngày. Thẻ này đếm cùng những yêu cầu như [`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens), từ các cuộc hội thoại có trên máy tính này: không tính claude.ai, cũng không tính chính những tài khoản đó trên máy tính khác.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Tokens sent and received per hour on this computer; cost at API list prices.

 Tokens per hour · all accounts · 24h 1.0B ($1,046) · 7d 6.7B ($5,180) · counted at 14:30

 246.5M │          █
        │          █▂                 ▂     ▆                                             ▁
        │    ▁▆    ██                 █▂  ▁ █                  ▄ ▁▅▅ ▂                   ▄█
        │    ███ ▄▅██▆   ▇            ██ ▇████               ▁▂█ ███▄█   ▁           ▃▅▁ ██
        │   ▂███▅█████▄ ▅█▇         ▃▇██▅█████▅ ▆▇█         ▃███▆█████▅ ▇█▅         ▄███▇██
      0 └─────────────────────────────────────────────────────────────────────────────────▲
                12:00       12-27       12:00       12-28       12:00       12-29

    Hour          Tokens       Cost     Sent  Received  From cache  Requests
 ❯  12-29 14:00   155.2M    $181.06   154.4M    878.4k         89%       460
    12-29 13:00   122.3M    $161.37   121.6M    683.2k         87%       362
    12-29 12:00    41.1M     $94.98    40.9M    195.2k         74%       120
   ↓ 141 more

 d for days · a for one account · r to count again · ? for shortcuts
```

Giờ mới nhất nằm bên phải biểu đồ và ở đầu bảng, còn `▲` đánh dấu giờ đang chọn. `Tokens` bằng `Sent` cộng `Received`. `Cost` là chi phí tính bằng đô la Mỹ theo bảng giá niêm yết của Claude API, một con số ước tính để so sánh: gói đăng ký không bị tính tiền theo con số này. `Sent` là mọi thứ một yêu cầu mang theo: đầu vào mới, phần đọc từ bộ nhớ đệm prompt và phần ghi vào đó; `From cache` là tỷ lệ được đọc từ bộ nhớ đệm này. `d` chuyển giữa xem theo giờ (30 ngày gần nhất) và theo ngày, còn `a` chuyển từ tất cả tài khoản sang từng tài khoản có token. `?` đại diện cho những yêu cầu không có gì cho biết thuộc tài khoản nào, và cho các tài khoản đã xóa. Trên terminal có ít hơn 22 dòng, bảng hiển thị mà không có biểu đồ.

Claude Code xóa các cuộc hội thoại cũ, sau 30 ngày trừ khi `cleanupPeriodDays` quy định khác, nên ccam giữ số liệu của từng giờ trong `~/.local/state/ccam/token-hours.json`: thời điểm, tên tài khoản, số đếm và chi phí, không bao giờ có nội dung của prompt hay câu trả lời. Lần đầu bạn mở thẻ, ccam đọc 30 ngày gần nhất, việc này có thể mất vài giây; sau đó, ccam chỉ đọc những gì mới có từ lần trước. ccam đếm khi bạn mở thẻ và khi bấm `r`, không có gì chạy nền, nên hãy mở thẻ ít nhất 30 ngày một lần để không bị hổng số liệu.

## Thẻ Sign-ins

Mỗi tài khoản giữ thông tin đăng nhập riêng vào các máy chủ MCP, nên một máy chủ mà năm tài khoản cùng nạp cần năm lần đăng nhập. Thẻ Sign-ins gom tất cả lên một màn hình và tự bắt đầu các bước đăng nhập cho bạn. Khi bạn mở thẻ, và khi nhấn `r`, ccam chạy `claude mcp list` dưới mọi tài khoản cùng lúc trong thư mục hiện tại (mỗi tài khoản chờ tối đa 60 giây) và giữ lại các máy chủ mà lệnh này báo là `Needs authentication`: máy chủ riêng của tài khoản, máy chủ dự án đã được chấp thuận của thư mục, máy chủ của plugin và các connector của claude.ai. Máy chủ mà một tài khoản chỉ nhận từ một nhóm dùng chiến lược mặc định `mcp_strategy = "flag"` không được liệt kê, vì ccam chỉ đưa chúng cho Claude Code khi khởi chạy một phiên, nên `claude mcp list` và `claude mcp login` không thấy chúng. Máy chủ của nhóm đã được chép vào `.claude.json` của tài khoản, khi dùng `mcp_strategy = "sync"` hoặc cho Remote Control, thì có trong danh sách ([dùng chung MCP](/features/mcp#how-it-works)).

Các dòng hiện ra dần khi từng tài khoản trả lời, bên dưới `Checking 3 accounts…`. Khi mọi tài khoản đã trả lời, ccam chạy `claude mcp login <server> --no-browser` dưới tài khoản của từng dòng, tối đa sáu dòng cùng lúc; các dòng còn lại hiện `queued` cho tới khi có chỗ trống.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 MCP servers each account still has to sign in to; open the links to sign in.

 ❯  personal  linear                                                          ✓ signed in
    personal  plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 3:41
    side      linear                ✗ the login ended without storing a token
    work      claude.ai Gmail       https://claude.ai/api/organizations/x/m…  open link
              sign in to claude.ai as me@work.example first
    work      plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 4:11

 enter open link · o open all · p paste redirect URL · x skip · r check again
```

Mỗi liên kết là một siêu liên kết trong terminal, đa số terminal mở bằng Ctrl+nhấp hoặc Cmd+nhấp. `Enter` mở liên kết đang chọn trong trình duyệt, còn `o` hỏi trước rồi mở mọi liên kết đang chờ; ccam không bao giờ tự mở tab trình duyệt. Claude Code chờ trình duyệt trong năm phút, và cột trạng thái đếm ngược thời gian đó. Khi hết giờ, ccam bắt đầu lại bước đăng nhập và dòng đó nhận một liên kết mới, chừng nào bảng điều khiển còn mở.

Sau khi bạn chấp thuận trong trình duyệt, dòng chuyển sang `✓ signed in`. ccam biết điều này nhờ token mà tài khoản đã lưu, chứ không dựa vào cách bước đăng nhập kết thúc. Một bước đăng nhập trước hết thu hồi token hiện có của máy chủ, nên ccam chỉ bắt đầu đăng nhập cho máy chủ mà tài khoản chưa có token, và kiểm tra lại điều đó ngay trước mỗi lần bắt đầu; nếu không đọc được thông tin đăng nhập của tài khoản, dòng đó thất bại thay vì bắt đầu đăng nhập. Một máy chủ mà tài khoản đã có token từ trước khi ccam bắt đầu bất kỳ bước đăng nhập nào cho nó, chẳng hạn khi địa chỉ của máy chủ đã đổi kể từ lúc token được lưu, sẽ không nhận liên kết: dòng của nó ghi `has a token already; sign in again with /mcp in Claude Code`.

Một dòng thất bại hiện `✗` và một dòng giải thích lý do. Ba lần hết giờ liên tiếp, mỗi lần xảy ra chưa tới hai phút rưỡi sau khi bắt đầu, cũng kết thúc dòng theo cách này. `x` bỏ qua một bước đăng nhập cho tới lần kiểm tra tiếp theo, còn `r` kiểm tra lại mọi tài khoản và bắt đầu lại các dòng đã thất bại hoặc đã bỏ qua.

Một connector của claude.ai đi kèm tài khoản Claude, nên các tài khoản cùng là một tài khoản Claude dùng chung một dòng connector. Liên kết của nó đăng nhập vào tài khoản claude.ai nào mà trình duyệt đang đăng nhập lúc đó, nên dòng này cho biết cần dùng tài khoản nào (`sign in to claude.ai as me@work.example first`), và `o` bỏ qua liên kết của connector: hãy mở từng liên kết bằng `Enter`. ccam không thấy được khi nào việc đăng nhập connector hoàn tất. Trạng thái đổi từ `open link` sang `opened` khi `Enter` đã mở liên kết, lần kiểm tra tiếp theo không còn liệt kê connector đã đăng nhập, và connector hoạt động từ lần khởi động Claude Code kế tiếp.

Trên máy bạn truy cập qua SSH, trình duyệt chạy trên một máy tính khác. Sau khi bạn chấp thuận, trình duyệt chuyển tới một địa chỉ `http://localhost:…/callback?code=…&state=…` không tải được, và thẻ hiện `On a remote machine, press p and paste the address from the browser after approving.` `p` nhận địa chỉ đó và chuyển cho bước đăng nhập đang chờ. Trước hết ccam kiểm tra địa chỉ có thuộc liên kết hiện tại của dòng đang chọn không, và từ chối địa chỉ của dòng khác hoặc của liên kết đã hết hạn bằng `this redirect URL belongs to another sign-in or an expired link`. Connector không có địa chỉ nào để dán.

Các bước đăng nhập vẫn tiếp tục khi bạn xem các thẻ khác. Chúng dừng khi bảng điều khiển đóng, kể cả khi bảng điều khiển nhường terminal để thêm tài khoản hoặc đăng nhập. Tài khoản không kiểm tra được sẽ có một dòng bên dưới danh sách, chẳng hạn `could not check: claude mcp list did not finish within 1m0s`. Khi không cần đăng nhập ở đâu cả, thẻ hiện `Every account is signed in to every MCP server it loads.`

## Thẻ Settings

Thẻ Settings chứa các lựa chọn áp dụng cho mọi tài khoản, không phải cho riêng một tài khoản. `↑`/`↓` di chuyển giữa sáu hàng của thẻ, còn `Enter` thay đổi hàng đang chọn. Mỗi thay đổi được lưu ngay vào `config.toml`, và dòng trạng thái cho biết điều gì đã đổi.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 How ccam chooses accounts and what it does at a usage limit.

 Priority
 ❯ [✔] Use priorities        lowest priority number first (p on Accounts)

 Choose accounts by
   (●) Most room now         the least 5-hour use, then weekly
   ( ) Weekly reset soonest  waste no weekly quota
   ( ) 5-hour reset soonest  waste no 5-hour quota
   ( ) Even weekly use       the most weekly quota left per day

 At a usage limit
   [ ] auto_switch           move a session to another account with room

 enter to change · ↑/↓ to move · ? for shortcuts
```

- `Use priorities` bật hoặc tắt `use_priority`. Bạn đặt số của từng tài khoản bằng `p` trên thẻ Accounts, và các số này chỉ có tác dụng khi hàng này đang bật ([Mức ưu tiên](/docs/account-selection#priority)). Dòng trạng thái báo `priority is on: the lowest number with room goes first` hoặc `priority is off: accounts are chosen by usage alone`.
- Bốn hàng dưới `Choose accounts by` là các [chiến lược](/docs/account-selection#choosing-by-usage); hàng được đánh dấu là chiến lược đang dùng. `Enter` trên một hàng khác sẽ chọn chiến lược đó và lưu thành `auto_strategy`: `Most room now` là `headroom`, `Weekly reset soonest` là `expiring-weekly`, `5-hour reset soonest` là `expiring` và `Even weekly use` là `balance`. Vì `headroom` là mặc định, chọn `Most room now` sẽ xóa `auto_strategy` khỏi tệp. Dòng trạng thái báo, chẳng hạn, `accounts are now chosen by weekly reset soonest (expiring-weekly)`. `Enter` trên hàng đã đánh dấu không ghi gì. Khi `config.toml` có một giá trị `auto_strategy` mà ccam không nhận ra, không hàng nào được đánh dấu, và chọn hàng nào cũng thay thế giá trị đó.
- `auto_switch` bật hoặc tắt cài đặt cùng tên (Linux và macOS). `Enter` tắt ngay. Khi bật, ccam hỏi trước, vì tính năng này chuyển phiên của bạn giữa các tài khoản, và bạn tự quyết định tính năng đó có phù hợp với điều khoản của Anthropic hay không ([chi tiết](/features/auto-switch#anthropic-s-terms)). Cài đặt áp dụng cho những phiên khởi động sau đó. Windows bỏ qua cài đặt này: hàng hiện mờ và ghi `ignored on Windows`, còn `Enter` cũng báo như vậy và không lưu gì.

## Thay đổi nhóm

Trên thẻ Groups, `Enter` mở trình chỉnh sửa: các mục ở bên trái, các tài khoản ở bên phải, `Tab` để chuyển qua lại, `Space` để bật hoặc tắt. Mục nào mà một trong các tài khoản đã nhận từ nhóm khác sẽ hiện mờ kèm lý do; tài khoản nào sẽ nhận một mục hai lần cũng vậy. Mỗi mục chỉ có thể đến từ một nhóm. `Enter` hiển thị kế hoạch:

```console
 ──────────────────────────────────────────────────────────────────────────────
  Groups of side

  ● side  +history (group team)
    ⎿  link     projects, history.jsonl: profiles/side → groups/team

  Do you want to apply this plan?
  ❯ 1. Yes
    2. No
```

Nếu một tệp khác với bản của nhóm, ccam hỏi trước cách xử lý (giữ bản của nhóm, dùng bản của tôi hoặc gộp lại). Sau đó thay đổi chạy trong nền bằng cùng mã nguồn với [`ccam group`](/features/share): cấu hình được lưu trước, dữ liệu của từng tài khoản được chuyển lần lượt, và bản gốc được đưa vào `.ccam-backup/`; tài khoản nào ngừng dùng chung MCP vẫn giữ các máy chủ của nhóm trong `.claude.json` của mình.

Thay đổi nào phải di chuyển dữ liệu của một tài khoản đang chạy sẽ bị từ chối kèm tên tài khoản đó, kể cả khi tài khoản khởi động lúc kế hoạch đang mở. Kế hoạch đã lỗi thời vì một tiến trình ccam khác vừa thay đổi các nhóm cũng bị từ chối với thông báo `the groups changed while this plan waited; nothing was moved, make the change again`. Trong lúc một tiến trình ccam khác đang thay đổi các nhóm, mọi thao tác thay đổi, đổi tên hay xóa mới đều báo `another ccam process is changing the groups right now`; sau một lần thay đổi dừng giữa chừng, các thao tác này phải chờ đến khi `F` trên thẻ Health (hoặc `ccam doctor --fix`) hoàn tất lần thay đổi đó.

## Thêm tài khoản

`a` mở trình hướng dẫn mà `ccam add` cũng dùng trên terminal:

1. Tên tài khoản.
2. Cách đăng nhập: gói đăng ký Claude ngay bây giờ (trong trình duyệt), [API key](/features/api), hoặc gói đăng ký Claude để sau.
3. Với API key: nơi ccam đọc key ở mỗi lần khởi động (`env:NAME` hoặc `command:COMMAND`), endpoint, cách gửi key và mô hình.
4. Các nhóm mà tài khoản tham gia, `default` được chọn sẵn (nếu chưa có nhóm nào: những gì nhóm `default` sẽ dùng chung).
5. Lệnh tắt, nếu bạn muốn.
6. Bản tóm tắt để xác nhận.

`Esc` quay lại một bước, còn ở bước đầu tiên thì đóng trình hướng dẫn.

## Xóa tài khoản

`x` hỏi trước khi làm bất cứ điều gì, chọn sẵn No, và cho biết việc xóa sẽ làm gì: `It is logged out first (its login is revoked), then its folder goes to ccam's trash; the groups' shared files stay.` Tài khoản API key thì không có thông tin đăng nhập nào để thu hồi, và khi một tài khoản khác giữ cùng thông tin đăng nhập, ccam không đăng xuất. Tài khoản đã nhập thì giữ lại thư mục: `It was imported, so its folder /home/me/.claude stays where it is: it leaves its groups first and keeps a copy of what they share, then ccam forgets it.`

## Màu sắc

Màu sắc đi theo vai trò màu trong giao diện terminal của Claude Code, nên ccam trông hài hòa khi đặt cạnh Claude Code; mỗi tên nhóm nhận một màu tính từ chính cái tên đó. ccam hỏi terminal màu nền để chọn chủ đề sáng hoặc tối. Bạn có thể tự đặt chủ đề ở đầu `config.toml`, phía trên `[[group]]`, `[[profile]]` hoặc `[[folder]]` đầu tiên:

```toml
theme = 'dark'   # auto (default), dark, light, dark-daltonized, light-daltonized, dark-ansi, light-ansi
```

Các chủ đề `-daltonized` dành cho người mù màu đỏ - lục, còn các chủ đề `-ansi` dùng 16 màu của chính terminal. `NO_COLOR` tắt màu.

## Sao chép những gì ~/.claude có thêm

Một số công cụ cài skill, plugin, hook hoặc máy chủ MCP của chúng vào `~/.claude` và `~/.claude.json`, nơi `claude` thông thường đọc được nhưng các tài khoản của ccam thì không. Mỗi lần bảng điều khiển mở, ccam so sánh các tệp đó với lần xem trước, chạy nền. Khi có thứ mới sẽ đến được các tài khoản, ccam hỏi một lần, ngay khi không còn hộp thoại nào khác đang mở:

```console
 ──────────────────────────────────────────────────────────────────────────────
  ~/.claude changed

  Since ccam last looked, ~/.claude gained:
    skills/        new: find-skills, review
    settings.json  adds hooks.SessionStart
    MCP servers    new: linear
  Copy them into every account (personal, work, side)?

  ❯ 1. Copy into every account
    2. No, skip these changes
```

- `1` sao chép chúng. Mỗi mục đi vào nhóm dùng chung mục đó, nên mọi thành viên của nhóm nhận được một lần, và vào thư mục của mọi tài khoản không nhận mục đó từ nhóm nào. Dòng trạng thái cho biết tài khoản nào đã nhận.
- `2` ghi nhận những gì `~/.claude` đang có và không sao chép gì: `skipped; ccam asks again when ~/.claude changes`.
- `Esc` đóng hộp thoại và không ghi nhận gì, nên lần mở bảng điều khiển sau ccam hỏi lại.

Lần đầu, ccam chưa có bản ghi nào, nên hộp thoại có tiêu đề `Copy from ~/.claude` và liệt kê những gì `~/.claude` có mà các tài khoản chưa có. Nếu không có gì thay đổi, bảng điều khiển không hỏi gì.

Những gì được sao chép: `settings.json`, `keybindings.json`, `CLAUDE.md`, các thư mục `agents`, `commands`, `skills`, `plugins`, `output-styles` và `rules`, cùng máy chủ MCP của người dùng trong `~/.claude.json`: tức các mục mà một [nhóm](/features/share) có thể dùng chung, không gồm lịch sử hội thoại. ccam không xóa những gì đã bị xóa khỏi `~/.claude`, và bỏ qua `hooks/`, `skills/synced/` cùng token đăng nhập.

- Tệp mà tài khoản đã sửa được giữ nguyên. ccam chỉ thay một tệp khi bản của tài khoản vẫn là bản ccam thấy lần trước trong `~/.claude`; nếu không, dòng trạng thái kết thúc bằng `1 file differs in the accounts and stays as it is`. `settings.json` và `keybindings.json` thì được gộp: khóa mới được thêm vào và giá trị riêng của tài khoản được ưu tiên. Đường dẫn trong các registry của plugin được trỏ về thư mục của nhóm hoặc của tài khoản.
- Một marketplace plugin (`plugins/marketplaces/<name>`) là một checkout duy nhất, nên ccam cập nhật nó trọn vẹn hoặc không cập nhật gì: chỉ khi tài khoản vẫn giữ toàn bộ marketplace đó đúng như bản ccam thấy lần trước trong `~/.claude`. Nếu tài khoản đã sửa bất kỳ tệp nào của marketplace, cả marketplace giữ nguyên như tài khoản đang có; nếu tài khoản thiếu một marketplace mà ccam đã thấy trước đó, ccam không sao chép phần nào của nó. Marketplace mới trong `~/.claude` được đưa đến mọi tài khoản.
- Tệp bị thay hoặc bị gộp trước tiên được sao chép vào `.ccam-backup/<time>/` trong thư mục của nhóm hoặc tài khoản đó.
- `.claude.json` của một tài khoản đang chạy không bị ghi khi Claude Code cũng có thể đang ghi: máy chủ MCP phải chờ, dòng trạng thái báo `MCP servers wait until no session runs in side`, và lần mở bảng điều khiển sau khi phiên kết thúc ccam sẽ hỏi lại.
- `~/.claude` và `~/.claude.json` chỉ được đọc. ccam lưu bản ghi của mình trong `~/.local/state/ccam/claude-home.json`.

## An toàn và các trường hợp đặc biệt

- Bảng điều khiển gọi cùng các hàm với các lệnh, nên mọi quy tắc vẫn giữ nguyên: hiện kế hoạch trước khi di chuyển dữ liệu, từ chối thao tác trên tài khoản đang chạy, có bản sao lưu, và token đăng nhập không bao giờ rời khỏi tài khoản.
- Bảng điều khiển không có chế độ chạy thử: `ccam --dry-run` không kèm tên tài khoản in ra cách tài khoản của thư mục này sẽ khởi động, còn `o` trên một tài khoản cho phép chạy thử riêng lần khởi động đó.
- Terminal được khôi phục trước khi Claude Code khởi động hoặc trước khi trang đăng nhập mở ra.
- Khi màn hình quá nhỏ cho một hộp thoại, bảng điều khiển bỏ bớt các hàng của thẻ trước; dòng dài được cắt bằng `…` thay vì xuống dòng. Trên màn hình thấp, bảng điều khiển bỏ tiếp các dòng trống và phần mô tả thẻ để dòng gợi ý phím luôn hiện. Dưới 40 cột hoặc 8 hàng, bảng điều khiển chỉ hiện `Too small: ccam needs 40x8 (now 36x7)`.
- Nhấn `Ctrl+C` trong lúc đang áp dụng một thay đổi, một lần xóa, cập nhật hay sửa chữa thì ccam chờ thao tác đó xong: dòng trạng thái báo `ccam quits when it is done.`
- Sau khi `U` đã cập nhật ccam, lời mời cập nhật không hiện lại khi bảng điều khiển quay về từ bước thêm tài khoản hoặc đăng nhập.

## Liên quan

- [Dùng chung giữa các tài khoản](/features/share)
- [Đổi tài khoản](/features/launch)
- [Thêm tài khoản](/features/accounts)
- [Mức sử dụng của mọi tài khoản](/features/usage)
