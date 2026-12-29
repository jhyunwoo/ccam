---
title: "Tham chiếu lệnh"
metaTitle: "Tham chiếu lệnh ccam"
description: "Mọi lệnh và tùy chọn của ccam, từ ccam add và ccam <name> đến ccam usage, ccam next và ccam doctor."
updated: 2026-12-30
order: 5
translation: machine
sourceHash: "ca733840b25d"
---

Đặt `--dry-run` trước một lệnh để xem lệnh đó sẽ làm gì mà không thực sự làm, ví dụ `ccam --dry-run work`. Tùy chọn này dùng được khi khởi động Claude Code (`ccam <name>`, `ccam run`, `ccam next`, `ccam agent`, `ccam attach`, `ccam ccusage`) và với `group`, `migrate`, `folder`, `shortcut`, `pick`, `config`, `update`, `uninstall` và `doctor --fix`. Các lệnh chỉ đọc, như `list`, `usage`, `share` và `ext`, vẫn nhận tùy chọn này và vốn dĩ không thay đổi gì. Các lệnh còn lại, kể cả `group rename`, từ chối chạy khi có tùy chọn này.

<!-- commands -->

## Thêm và xóa tài khoản

- `ccam add` mở trình hướng dẫn: tên, đăng nhập, nhóm và lệnh tắt.
- `ccam add work --group default --group team` thêm `work` mà không qua trình hướng dẫn và đưa tài khoản vào cả hai nhóm.
- `ccam add side --shortcut ccside` tạo thêm lệnh `ccside` để khởi động `side`.
- `ccam add ci --no-login` tạo `ci` mà không đăng nhập; bạn đăng nhập sau bằng `ccam login ci`.
- `ccam add gw --api --base-url https://llm.example.com --auth bearer --key-from env:GW_KEY` thêm một tài khoản dùng API key thay cho đăng nhập Claude. ccam đọc key ở mỗi lần khởi động và không bao giờ lưu lại ([Tài khoản API key](/features/api)).
- `ccam add ci --token-from env:CLAUDE_TOKEN_CI` thêm một tài khoản đăng nhập bằng token từ `claude setup-token`, cũng được đọc ở mỗi lần khởi động theo cách tương tự ([Tài khoản setup-token](/features/api#setup-token-accounts)).
- `ccam login --expired` lần lượt đăng nhập lại mọi tài khoản có thông tin đăng nhập không còn dùng được, kể cả những thông tin đăng nhập mà Claude Code đã xóa.
- `ccam logout side` đăng xuất `side`, và hỏi trước nếu thông tin đăng nhập máy chủ MCP cũng mất theo.
- `ccam rename work job` đổi tên `work` thành `job`. Trên macOS, thư mục vẫn giữ tên cũ, vì Chuỗi khóa (Keychain) lưu thông tin đăng nhập theo đường dẫn thư mục.
- `ccam remove side` hỏi trước, đăng xuất tài khoản nếu đó là tài khoản được quản lý (thư mục do ccam tạo, khác với tài khoản đăng ký bằng `ccam import`) và không có tài khoản nào khác giữ cùng thông tin đăng nhập, rồi chuyển thư mục vào `~/.local/share/ccam/trash`. Khi xóa một tài khoản đã nhập, ccam đưa tài khoản ra khỏi các nhóm và để lại trong thư mục tài khoản một bản sao của từng mục dùng chung.
- `ccam import ~/.claude-old --name old` đăng ký một thư mục có sẵn với tên `old`, ngay tại chỗ; ccam không bao giờ di chuyển hay sao chép thông tin đăng nhập.

Khi không kèm thư mục, `ccam import` tìm `~/.claude` và `~/.claude-*` rồi hỏi bạn về từng thư mục. Thư mục nào lỗi thì được báo là `Skipped <path>: <reason>`, các thư mục còn lại vẫn được đăng ký. Nếu tên của một thư mục trùng với tài khoản đã có, hãy nhập riêng thư mục đó bằng `ccam import <folder> --name <name>`.

`ccam rename`, `ccam remove` và các lệnh `ccam group` từ chối thay đổi một tài khoản khi Claude Code đang chạy bằng tài khoản đó, bất kể khởi động theo cách nào (kể cả phiên chạy nền). Hãy thoát phiên đó trước. Các lệnh này cũng từ chối khi một lần thay đổi nhóm còn dang dở: ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.

`ccam list --json` in ra mọi tài khoản kèm số thứ tự (slot), lệnh tắt, email và thư mục. Mảng `groups` liệt kê các nhóm của tài khoản, còn đối tượng `share` cho biết mỗi mục (`mcp`, `settings`, `memory`, `extensions`, `history`) lấy từ nhóm nào, hoặc là `local`.

## Khởi động Claude Code

`ccam <name|number> [arguments]` khởi động Claude Code bằng tài khoản đó. ccam không đọc các đối số sau tên tài khoản mà chuyển chúng cho `claude` theo đúng thứ tự, và đầu vào chuẩn, mã thoát cũng như tín hiệu đều hoạt động y như khi chạy chính `claude`. Dấu `--` sau tên tài khoản là không bắt buộc.

Khi `ccam` nhận đối số mà không có tên tài khoản, chẳng hạn `ccam -p "summarise"`, lệnh dùng tài khoản đã đặt cho thư mục hiện tại; nếu thư mục chưa được đặt thì dùng tài khoản mặc định:

- `ccam folder work ~/code/company` đặt `work` làm tài khoản bên trong `~/code/company` và mọi thư mục con bên dưới.
- `ccam folder` liệt kê các thư mục đó và tài khoản đang dùng ở thư mục hiện tại.
- `ccam folder --remove ~/code/company` xóa mục của thư mục đó.
- `ccam use work` đặt `work` làm tài khoản mặc định.

`--fallback` đặt trước tên tài khoản, như trong `ccam --fallback work -p "fix the tests"`, dành cho các lần chạy `-p`/`--print`. Khi tài khoản chạm giới hạn sử dụng, ccam chạy lại đúng lệnh đó bằng tài khoản đã đăng nhập còn nhiều hạn mức nhất, và chỉ in đầu ra của lần chạy đã hoàn tất. Xem [Tài khoản theo thư mục](/features/folder) và [Chạy lại khi chạm giới hạn](/features/next#run-again-at-the-limit).

`--no-auto-switch` đặt trước tên tài khoản, như trong `ccam --no-auto-switch work`, giữ phiên đó ở lại tài khoản của nó khi chạm giới hạn sử dụng, trong khi `auto_switch = true` vẫn chuyển các phiên khác. Xem [Giữ một phiên ở lại tài khoản của nó](/features/auto-switch#keep-one-session-on-its-account).

Lệnh tắt như `ccwork` khởi động tài khoản tương ứng theo cùng cách: `ccwork --resume` làm đúng việc của `ccam work --resume`. Xem [Lệnh tắt](/docs/commands#shortcuts) bên dưới.

## Lệnh tắt

- `ccam shortcut work ccwork` tạo lệnh tắt `ccwork` cho `work`, hoặc đổi tên lệnh tắt hiện có.
- `ccam shortcut work` hiển thị lệnh tắt đó.
- `ccam shortcut work --remove` xóa lệnh tắt.

Lệnh tắt là một lệnh do bạn tự đặt tên để khởi động Claude Code bằng một tài khoản. Giống `ccam work`, lệnh tắt chuyển nguyên vẹn mọi đối số cho Claude Code, nên `ccwork --resume` và `ccwork -p "hi"` chạy đúng như bạn mong đợi. Thực chất, lệnh tắt là một liên kết tới ccam trong `~/.local/bin`.

Lệnh tắt không bắt buộc. Trình hướng dẫn của `ccam add` hỏi bạn có muốn tạo không, `ccam add <name> --shortcut <command>` tạo luôn mà không hỏi, và `ccam list` hiển thị lệnh tắt của từng tài khoản, hoặc `-` nếu tài khoản chưa có.

Tên chỉ dùng các ký tự a-z, 0-9, `.`, `-` và `_`. Tên không được trùng với một lệnh của ccam, lệnh tắt của tài khoản khác hay tên một chương trình khác trong `PATH`, cũng không được trùng với một tệp trong `~/.local/bin` mà ccam không tạo ra, chẳng hạn bản sao hoặc liên kết ccam của riêng bạn. Nếu một lệnh tắt sửa tay trong `config.toml` vi phạm các quy tắc này, là `claude` hoặc `ccam`, hoặc được gán cho hai tài khoản, `config.toml` sẽ không tải được và thông báo lỗi nêu tên tài khoản đó.

`ccam rename` giữ nguyên tên lệnh tắt, còn `ccam remove` xóa lệnh tắt cùng với tài khoản. `ccam shims install` tạo lại liên kết của mọi tài khoản, chẳng hạn sau khi bạn di chuyển ccam; một tệp chắn chỗ của một lệnh tắt không cản việc tạo các lệnh tắt khác.

## Mức sử dụng và đổi tài khoản

- `ccam usage` (hoặc `ccam u`) hiển thị mức sử dụng 5 giờ và hàng tuần của mọi tài khoản. `--watch` vẽ lại sau mỗi 60 giây, `--json` in kết quả cho script, còn `--source claude` để Claude Code tự tra cứu, nên ccam không gửi token nào. `--usable-first` xếp các tài khoản còn hạn mức lên đầu.
- `ccam usage import` nhận mức sử dụng do một máy tính khác đã đo ([Mức sử dụng từ máy tính khác](/features/usage#usage-from-another-computer)).
- `ccam tokens` đếm số token mà từng tài khoản và từng prompt đã gửi và nhận trong 24 giờ qua, cùng chi phí tính theo giá API ([`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens)).
- `ccam next --continue` làm tiếp cuộc hội thoại gần nhất của thư mục này bằng tài khoản kế tiếp; với `--brief`, tài khoản kế tiếp bắt đầu một cuộc hội thoại mới từ bản tóm tắt của cuộc hội thoại trước.
- `ccam next --auto` khởi động tài khoản còn nhiều hạn mức nhất. `--max-usage 80` ưu tiên các tài khoản dưới 80%, còn `--wait` chờ đến lần đặt lại khi không tài khoản nào còn hạn mức.
- `ccam next -c --auto --dsp` làm cả hai việc và khởi động Claude Code với `--dangerously-skip-permissions`.
- `ccam pick` in tên tài khoản còn nhiều hạn mức nhất cho script, và `ccam "$(ccam pick)" -p "…"` khởi động một worker trên tài khoản đó.
- `ccam agent "…"` chạy một tác vụ bằng tài khoản khác, như một subagent, và `ccam agent --resume <id> "…"` gửi tiếp yêu cầu cho agent đó.
- `ccam agents` liệt kê các phiên chạy nền của mọi tài khoản, và `ccam attach 49ec0028` mở một phiên theo ID hoặc tên, bằng chính tài khoản đã khởi động phiên đó.
- `ccam ccusage claude daily` dùng ccusage báo cáo token và chi phí Claude Code trên mọi tài khoản, còn `ccam ccusage -a work blocks --active` hiển thị khối 5 giờ hiện tại của một tài khoản.

**Seat của gói Team và Enterprise.** Tính năng tự động chọn tài khoản (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, phím `n` trên bảng điều khiển, và cả [`auto_switch`](/features/auto-switch) khi bạn bật) cũng chuyển qua lại giữa các seat của cùng một tổ chức Claude Team hoặc Enterprise. Việc này có thể vi phạm điều khoản của Anthropic. Hãy đọc [Câu hỏi thường gặp](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) và xác nhận lại với tổ chức của bạn cũng như với Anthropic trước khi dựa vào tính năng này.

- `next --auto`, `--fallback`, `ccam pick` và `ccam agent` chọn theo cùng một cách ([Cách ccam chọn tài khoản](/docs/account-selection)): ưu tiên tài khoản dưới `auto_max_usage` (`config.toml`, mặc định 100), xếp theo `auto_strategy` (`headroom`, `expiring`, `expiring-weekly` hoặc `balance`; thẻ Settings của bảng điều khiển đặt giá trị này), có tính cả giới hạn hàng tuần của mô hình chỉ định bằng `--model`. Các lệnh này không bao giờ chọn tài khoản đã ở mức 100% (giới hạn nào Claude Code báo đã đầy thì được tính là 100% cho đến khi đặt lại) hay tài khoản đăng nhập bằng API key, và chỉ chọn trong tổ chức của tài khoản xuất phát (dùng `--cross-org` hoặc `cross_org = true` để tìm rộng hơn). Khi `use_priority = true`, những tài khoản có số `priority` thấp nhất mà vẫn còn hạn mức được chọn trước ([Mức ưu tiên](/docs/account-selection#priority)).
- `--wait` nhận giá trị sau dấu `=` (`--wait=2h`); nếu tách bằng dấu cách, ccam từ chối và đưa ra gợi ý. Khi không chọn được tài khoản nào, các lệnh này thoát với mã 75, hoặc nếu có `--wait` thì chờ đến khi tài khoản đầu tiên đặt lại giới hạn.
- `ccam next --continue` mang được cuộc hội thoại sang cả giữa các tài khoản không dùng chung lịch sử: khi đó Claude Code sao chép cuộc hội thoại vào tài khoản mới. Với `--brief` thì khác: tài khoản mới bắt đầu một cuộc hội thoại mới từ bản tóm tắt cuộc hội thoại trước, do ccam tự viết mà không cần mô hình nào ([`--brief`](/features/next#brief)).
- Khác với `ccam <name>`, `ccam next` tự đọc các tùy chọn của mình, nên tùy chọn của Claude Code phải đặt sau `--`; nếu thiếu dấu này, ccam dừng với lỗi `unknown flag`.
- `ccam agent` chạy một tác vụ bằng `claude -p` trong thư mục này, bằng một tài khoản khác với tài khoản đang gọi lệnh, theo chế độ quyền và mức effort của phiên gọi, rồi in câu trả lời cuối cùng của Claude. Khi tài khoản đó chạm giới hạn, cuộc hội thoại tiếp tục trên một tài khoản khác ([Subagent trên các tài khoản khác](/features/agent)). Trong herdr hoặc ứng dụng Herdr, `--pane` chạy tác vụ như một Claude Code tương tác trong một pane hoặc terminal mới thay vào đó, và có thể dùng cả tài khoản gọi lệnh ([Trong herdr](/features/agent#in-herdr)).
- Bên trong Claude Code, `/ccam:switch [account]` của plugin chuyển cuộc hội thoại sang tài khoản khác, còn `ccam hook` là lệnh mà các hook của plugin gọi.
- Với `auto_switch = true` trong `config.toml` (Linux và macOS; mặc định tắt), hook giới hạn còn kết thúc phiên tương tác do ccam khởi động và làm tiếp phiên đó trên một tài khoản khác còn hạn mức, nhưng chỉ với tài khoản cùng loại: một seat khác của cùng tổ chức, hoặc một gói cá nhân khác ([`auto_switch`](/features/auto-switch)).

Xem [Tiếp tục khi chạm giới hạn](/features/next), [Chọn tài khoản cho script](/features/pick), [Subagent trên các tài khoản khác](/features/agent) và [Phiên chạy nền của mọi tài khoản](/features/agents).

## Cài đặt

- `ccam config` liệt kê mọi cài đặt cùng giá trị của chúng, còn `ccam config --help` giải thích từng cài đặt.
- `ccam config set auto_max_usage 80` đổi một cài đặt, sau khi kiểm tra giá trị.
- `ccam config set work.auto false` loại `work` khỏi các lần tự động chọn; `ccam work` vẫn khởi động tài khoản này.
- `ccam config set work.slot 1` đổi số thứ tự của `work`. Nếu số đó đang có tài khoản khác dùng, hai tài khoản hoán đổi số cho nhau.
- `ccam config unset auto_max_usage` đưa một cài đặt về mặc định.

Cài đặt của một tài khoản được viết là `<account>.<setting>`: `auto`, `max_usage`, `priority` và `slot`. `ccam config get <setting>` in một giá trị cho script, còn `ccam config path` in vị trí của `config.toml`. Các cài đặt cho việc tự động chọn có tác dụng gì thì nằm ở [Cách ccam chọn tài khoản](/docs/account-selection#settings).

## Thanh menu và Claude Desktop

- `ccam menubar install` đưa mức sử dụng của mọi tài khoản lên thanh menu macOS, thông qua [SwiftBar](https://github.com/swiftbar/SwiftBar) (`brew install swiftbar`). Từ menu này bạn cũng mở Claude Code bằng một tài khoản, đặt tài khoản mặc định, và tắt hoặc bật việc tự động chọn cho một tài khoản. `ccam menubar uninstall` gỡ menu này.
- `ccam desktop work` mở một cửa sổ Claude Desktop cho `work`, bên cạnh cửa sổ thường của bạn và các cửa sổ của những tài khoản khác. `ccam desktop` liệt kê các cửa sổ, còn `ccam desktop work --delete` xóa thư mục của một cửa sổ.

`ccam desktop` còn đang thử nghiệm và chạy trên macOS và Windows. Mỗi cửa sổ là ứng dụng đã cài, khởi động trên một thư mục dữ liệu riêng bằng `--user-data-dir`. Anthropic không ghi tùy chọn này trong tài liệu của Claude Desktop, nên một phiên bản sau có thể không nhận nó nữa. Hãy đăng nhập một lần ở mỗi cửa sổ: ccam không sao chép thông tin đăng nhập và không kiểm tra bạn đăng nhập vào tài khoản nào. Claude Desktop thường của bạn và dữ liệu của nó không bị đọc hay thay đổi. Trên Windows, ứng dụng phải được cài cho từng người dùng, và một cửa sổ đã đóng vẫn tiếp tục chạy cho đến khi bạn chọn **File**, rồi **Exit**.

## Dùng chung

- `ccam group` liệt kê các nhóm, những gì mỗi nhóm dùng chung và các tài khoản trong nhóm.
- `ccam group add team --items history --members work,side` tạo nhóm `team` để dùng chung lịch sử hội thoại giữa `work` và `side`.
- `ccam group set default --add history` cho mọi tài khoản trong `default` bắt đầu dùng chung lịch sử.
- `ccam group join team personal` đưa `personal` vào `team`.
- `ccam group leave team side --fresh` đưa `side` ra khỏi `team`; với `--fresh`, tài khoản bắt đầu lại mà không có các mục của nhóm, thay vì giữ một bản sao.
- `ccam share work` cho biết `work` dùng chung những gì và qua nhóm nào.

Một nhóm dùng chung các mục giữa những tài khoản trong nhóm; một tài khoản có thể thuộc nhiều nhóm, nhưng mỗi mục chỉ đến từ một nhóm. Xem [dùng chung giữa các tài khoản](/features/share).

## Sao chép thiết lập hiện có

- `ccam migrate` sao chép `~/.claude` vào nhóm `default`.
- `ccam --dry-run migrate` hiển thị kế hoạch và không sao chép gì.
- `ccam migrate ~/.claude-work --group work --settings --mcp` chỉ sao chép `settings.json` và các máy chủ MCP của `~/.claude-work` vào nhóm `work`.
- `ccam migrate --history --yes` chỉ sao chép lịch sử hội thoại, không hỏi lại.

`ccam migrate` sao chép `settings.json`, `CLAUDE.md`, tiện ích mở rộng và máy chủ MCP cấp người dùng từ một thư mục Claude Code vào một nhóm, để mọi tài khoản dùng chung các mục đó đều có chúng. ccam chỉ đọc thư mục nguồn, không sửa gì trong đó.

- `--settings`, `--memory`, `--extensions`, `--mcp` và `--history` chỉ sao chép những mục bạn nêu. Nếu không có các tùy chọn này, trên terminal bạn chọn trong một danh sách, với mọi mục trừ lịch sử hội thoại đã được đánh dấu sẵn; ở những nơi khác, mọi mục trừ lịch sử hội thoại đều được sao chép.
- `--mcp` vẫn hoạt động khi `~/.claude` trống hoặc không tồn tại nhưng `~/.claude.json` có máy chủ.
- `-g` hoặc `--group` chọn nhóm.
- `-y` hoặc `--yes` sao chép mà không hỏi, và giữ bản của nhóm khi có tệp khác nhau.

ccam không sao chép thông tin đăng nhập máy chủ MCP, vì bản sao sẽ làm những nơi khác đang giữ thông tin đó bị đăng xuất; kế hoạch nêu tên các tài khoản cần đăng nhập bằng `/mcp`. Xem [sao chép thiết lập hiện có](/features/migrate).

## Máy chủ MCP

- `ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code` thêm một máy chủ chạy bằng lệnh cho mọi tài khoản trong nhóm.
- `ccam mcp add docs --url https://mcp.example.com/mcp --header "Authorization: Bearer $TOKEN"` thêm một máy chủ từ xa, kèm một header gửi theo mỗi yêu cầu.
- `ccam mcp add-json db '{"type":"stdio","command":"db-mcp"}'` thêm máy chủ từ đoạn JSON giống như đoạn mà `claude mcp add-json` nhận.
- `ccam mcp list` liệt kê máy chủ của mọi nhóm, cùng những máy chủ chỉ một tài khoản có.
- `ccam mcp import work gh` chuyển máy chủ `gh` mà chỉ `work` có vào nhóm của tài khoản này.
- `ccam mcp remove fs` gỡ một máy chủ khỏi nhóm.

`ccam mcp import <account>` chuyển các máy chủ mà chỉ tài khoản đó có vào nhóm của tài khoản, kể cả những máy chủ chỉ dành cho một thư mục (thêm bằng `claude mcp add` thông thường); sau đó các máy chủ này được nạp ở mọi thư mục. Máy chủ nào trùng tên với một định nghĩa khác đã có trong nhóm sẽ bị bỏ qua; thêm `--force` để thay bản của nhóm, và ccam sao lưu bản đó trước.

## Bảo trì

- `ccam doctor` kiểm tra thiết lập của ccam và không thay đổi gì; `ccam doctor --fix` sửa những gì sửa được an toàn, có sao lưu ([Kiểm tra và sửa chữa](/features/doctor)).
- `ccam statusline install` đưa tên tài khoản và mức sử dụng của tài khoản lên dòng trạng thái của Claude Code.
- `ccam ext` hiển thị skill, lệnh, máy chủ MCP và hook của mọi tài khoản, cùng những vấn đề khiến chúng không nạp được.
- `ccam shims install` tạo lại các liên kết lệnh tắt.
- `ccam update` cài bản phát hành ccam mới nhất, còn `ccam update --check` chỉ cho biết đã có bản mới hơn hay chưa.
- `ccam uninstall` xóa mọi tài khoản, các thư mục của ccam và chính ccam.
- `ccam version`, `ccam -v` và `ccam --version` in ra phiên bản.
- `ccam completion bash` in script tự động hoàn thành lệnh cho bash; `zsh`, `fish` và `powershell` cũng dùng theo cách đó.

`ccam update` kiểm tra mã băm SHA-256 của bản phát hành trước khi thay ccam, còn `--version v0.2.0` cài một bản phát hành cụ thể. Nếu ccam được cài từ gói `.deb`, hãy cập nhật bằng apt. Xem [cập nhật](/docs/install#update).

`ccam uninstall` liệt kê những gì sẽ xóa và hỏi trước: mọi tài khoản (xóa giống như `ccam remove`), các lệnh tắt, các thư mục của ccam và lệnh `ccam`. Thư mục đã nhập vẫn nằm nguyên chỗ cũ. Xem [gỡ cài đặt](/docs/install#uninstall).

## Tệp

| Đường dẫn | Nội dung |
| --- | --- |
| `~/.config/ccam/config.toml` | Tài khoản, nhóm và cài đặt (`theme`, `usage_source`, `relay`, `auto_switch`, `cross_org` …). Cài đặt phải nằm ở đầu tệp, phía trên `[[group]]`, `[[profile]]` hoặc `[[folder]]` đầu tiên: cài đặt nằm dưới một bảng thì thuộc về bảng đó, nên ccam cảnh báo ở mỗi lần khởi động và trong `ccam doctor`, còn các lệnh lưu cấu hình từ chối chạy cho đến khi bạn dời cài đặt đó lên. Khi ccam lưu tệp, các chú thích phía trên và phía sau cài đặt, bảng và tài khoản được giữ lại; kể cả của tài khoản hoặc nhóm bạn đổi tên; chú thích của tài khoản bị xóa sẽ mất, chú thích nằm trong một giá trị trải trên nhiều dòng cũng vậy |
| `~/.local/share/ccam/profiles/<name>/` | `CLAUDE_CONFIG_DIR` của từng tài khoản |
| `~/.local/share/ccam/desktop/<name>/` | Thư mục dữ liệu của cửa sổ Claude Desktop của từng tài khoản |
| `~/.local/share/ccam/groups/<group>/` | Cài đặt, máy chủ MCP, tiện ích mở rộng và lịch sử dùng chung |
| `~/.local/state/ccam/` | Bộ nhớ đệm mức sử dụng, bản ghi giới hạn, khóa, ghi chú và các trạng thái khác (xem danh sách bên dưới bảng) |
| `~/.local/bin/<shortcut>` | Các lệnh tắt như `ccwork`, là liên kết tới ccam |

Thư mục trạng thái chứa:

- bộ nhớ đệm mức sử dụng và bản ghi giới hạn (`usage/<name>.json`, `usage/<name>.limit.json`);
- thời điểm dùng gần nhất;
- các tệp đánh dấu phiên và khóa (`locks/`);
- các lệnh tắt mà ccam đã tạo (`shortcuts.json`);
- lần thay đổi nhóm chưa hoàn tất (`group-change.json`);
- những gì `~/.claude` và `~/.claude.json` có ở lần ccam xem gần nhất, để bảng điều khiển chỉ đề xuất những gì đã thay đổi kể từ đó (`claude-home.json`);
- các ghi chú mà `/ccam:switch` và hook giới hạn để lại (`handoff/<account>/<session>.json`);
- thời điểm `ccam pick`, `ccam agent` hoặc `auto_switch` chọn mỗi tài khoản gần nhất (`picks/<name>`; mỗi lượt chọn có hiệu lực trong 2 phút);
- thời điểm một cuộc hội thoại chuyển sang tài khoản khác và sang tài khoản nào, giữ trong 180 ngày (`moves/<session id>`);
- số token của từng giờ mà [thẻ Tokens](/features/dashboard#the-tokens-tab) của bảng điều khiển hiển thị (`token-hours.json`);
- các bản tóm tắt của `--brief`, giữ trong 7 ngày (`brief/<session>.md`);
- các cuộc hội thoại mà `ccam agent` đã chạy, giữ trong 30 ngày (`agent/<session id>.json`).

Biến `XDG_CONFIG_HOME`, `XDG_DATA_HOME` hoặc `XDG_STATE_HOME` thay đổi vị trí các thư mục này. Trên Windows, `~` là `%USERPROFILE%` và lệnh tắt có dạng `<shortcut>.exe`.
