---
title: "Dùng chung giữa các tài khoản"
description: "Nhóm ccam cho các tài khoản Claude Code dùng chung máy chủ MCP, settings.json, CLAUDE.md, tiện ích mở rộng và lịch sử hội thoại, còn đăng nhập luôn tách riêng."
updated: 2026-11-29
order: 7
translation: machine
sourceHash: "737df85c56b7"
---

Mỗi tài khoản giữ thông tin đăng nhập riêng. Mọi thứ khác đều có thể dùng chung qua **nhóm**: mỗi nhóm nêu những mục được dùng chung và những tài khoản thuộc nhóm, rồi ccam liên kết tệp của từng tài khoản đó tới một thư mục duy nhất, `~/.local/share/ccam/groups/<group>/`. Nhờ vậy, thay đổi ở một tài khoản cũng có ở mọi tài khoản còn lại.

## Những gì có thể dùng chung

| Mục | Nội dung dùng chung |
| --- | --- |
| `mcp` | Máy chủ MCP: tệp `mcp.json` của nhóm, được truyền cho Claude Code khi khởi động ([Máy chủ MCP dùng chung](/features/mcp)) |
| `settings` | `settings.json`: quyền, hook, mô hình, dòng trạng thái |
| `memory` | `CLAUDE.md` toàn cục |
| `extensions` | `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/`, `rules/` |
| `history` | lịch sử hội thoại: `projects/` và `history.jsonl`, để tài khoản khác tiếp tục được cuộc hội thoại |

Tài khoản đầu tiên của bạn tạo nhóm `default`, nhóm này dùng chung mọi thứ trừ lịch sử hội thoại, và các tài khoản thêm sau đều vào nhóm này trừ khi bạn chọn khác. Nếu không nhóm nào của một tài khoản dùng chung một mục, mục đó nằm lại trong thư mục riêng của tài khoản.

Hai tệp đăng nhập `.credentials.json` và `.claude.json` không bao giờ được dùng chung. ccam chỉ liên kết những đường dẫn có trong một danh sách cố định, và hai tệp này không nằm trong đó.

## Nhóm

Thay đổi hay gặp nhất là để một tài khoản tiếp tục được cuộc hội thoại bắt đầu ở tài khoản khác. Muốn vậy, hãy thêm lịch sử vào nhóm:

```sh
ccam group set default --add history
```

Sau đó, mọi tài khoản trong `default` dùng chung một lịch sử hội thoại. Một tài khoản có thể thuộc nhiều nhóm, nhưng mỗi mục chỉ đến từ một nhóm. Để `work` và `side` dùng chung lịch sử mà các tài khoản khác thì không, hãy để lịch sử ngoài `default` và cho hai tài khoản này một nhóm riêng. Trong `config.toml`, thiết lập đó trông như sau:

```toml
[[group]]
name = 'default'
items = ['mcp', 'settings', 'memory', 'extensions']
members = ['personal', 'work', 'side']

[[group]]
name = 'team'
items = ['history']
members = ['work', 'side']
```

`ccam share work` cho biết một tài khoản dùng chung những gì và qua nhóm nào. Thẻ **Groups** trên [bảng điều khiển](/features/dashboard) làm được những thay đổi tương tự; nhấn `s` trên một tài khoản để chọn nhóm cho tài khoản đó.

## Cách dùng

Bạn chỉ định tài khoản bằng tên hoặc số thứ tự, và các mục bằng một danh sách phân tách bằng dấu phẩy gồm `mcp`, `settings`, `memory`, `extensions` và `history`. Khi thêm tài khoản, bạn chọn nhóm cho tài khoản bằng `ccam add --group <group>` (lặp lại được) hoặc `--no-group` ([Thêm tài khoản](/features/accounts)).

### Xem các nhóm

```sh
ccam group
ccam group show default
ccam share work
```

`ccam group` (hoặc `ccam group list`) liệt kê các nhóm, những gì mỗi nhóm dùng chung và các tài khoản trong nhóm. `ccam group show default` hiện thêm thư mục và các máy chủ MCP của nhóm. `ccam share work` nhìn từ phía ngược lại: một tài khoản dùng chung những gì, và qua nhóm nào.

```console
$ ccam group
Group    Shares                          Accounts
default  mcp settings memory extensions  personal, work, side
team     history                         work, side

$ ccam share work
Sharing for work
  mcp         MCP servers                        group default
  settings    settings.json                      group default
  memory      global CLAUDE.md                   group default
  extensions  agents, commands, skills, plugins  group default
  history     conversation history               group team
Groups: default, team. Change them with `ccam group`.
```

### Tạo nhóm

```sh
ccam group add team --items history --members work,side
```

`ccam group add` tạo một nhóm để các tài khoản nêu trong `--members` dùng chung những mục nêu trong `--items`. Bạn có thể bỏ `--members` và thêm tài khoản sau bằng `ccam group join`. ccam chuyển bản các mục đó của từng tài khoản vào thư mục nhóm: bản đầu tiên trở thành nội dung ban đầu của nhóm, các bản còn lại được gộp vào, và tệp nào khác nhau thì được giữ trong bản sao lưu của tài khoản ([Khi một tài khoản bắt đầu dùng chung](#when-an-account-starts-sharing)). `--from <account>` chọn bản của tài khoản nào vào trước; nếu không có tùy chọn này, bản của tài khoản mặc định vào trước, rồi đến các tài khoản khác theo số thứ tự.

### Thay đổi những gì nhóm dùng chung

```sh
ccam group set default --add history
ccam group set default --remove history --fresh
ccam group set team --items history,memory --from work
```

`--add` cho mọi tài khoản trong nhóm bắt đầu dùng chung các mục, còn `--remove` cho các tài khoản ngừng dùng chung; bạn có thể dùng cả hai cùng lúc. `--items` thì đặt lại toàn bộ danh sách và không kết hợp được với hai tùy chọn kia. Tài khoản ngừng dùng chung một mục vẫn giữ một bản sao nội dung của nhóm; với `--fresh`, tài khoản bắt đầu lại mà không có bản sao đó (thư mục đã nhập vẫn giữ một bản). `--from` hoạt động như với `ccam group add`.

### Thêm và đưa tài khoản ra khỏi nhóm

```sh
ccam group join team personal
ccam group join team personal --replace
ccam group leave team side
```

`ccam group join team personal` đưa `personal` vào `team`, để tài khoản này bắt đầu dùng chung các mục của nhóm. Nếu tài khoản đã nhận một trong các mục đó từ nhóm khác, lệnh bị từ chối; `--replace` đưa tài khoản ra khỏi nhóm kia trước. `ccam group leave team side` đưa `side` ra: tài khoản này giữ một bản sao các mục của nhóm, kể cả máy chủ MCP, hoặc với `--fresh` thì bắt đầu lại mà không có chúng ([Khi một tài khoản ngừng dùng chung](#when-an-account-stops-sharing)). Cả hai lệnh đều nhận nhiều tài khoản cùng lúc.

### Đổi tên và xóa nhóm

```sh
ccam group rename team pair
ccam group remove pair --leave
```

`ccam group rename team pair` chỉ đổi tên nhóm trong cấu hình, nên không có gì bị di chuyển. `ccam group remove pair --leave` đưa các tài khoản ra khỏi nhóm, mỗi tài khoản giữ một bản sao các mục của mình, rồi xóa nhóm; nếu không có `--leave`, ccam từ chối xóa nhóm vẫn còn tài khoản ([chi tiết](#renaming-removing-and-the-old-format)).

### Kế hoạch, câu hỏi và chạy thử

```sh
ccam --dry-run group set default --add history
```

Mọi lệnh di chuyển dữ liệu đều in kế hoạch, hỏi về từng tệp khác với bản của nhóm, và hỏi `Proceed? [y/N]` trước khi thay đổi bất cứ thứ gì:

```console
$ ccam group set default --add history
Plan (paths in /home/me/.local/share/ccam):
personal: +history (group default)
  move     projects, history.jsonl: profiles/personal → groups/default (first content of the group)
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/personal → groups/default
work: +history (group default)
  merge    new files in projects: profiles/work → groups/default
  conflict profiles/work/history.jsonl ↔ groups/default/history.jsonl: merge by line
  back up  projects, history.jsonl: profiles/work → profiles/work/.ccam-backup/20261023-213057
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/work → groups/default
  Note: projects: 1 file differs from the group's copy (-home-me-code-app/s1.jsonl); the group's is kept, the account's stays in profiles/work/.ccam-backup/20261023-213057/projects
Proceed? [y/N]
```

`--dry-run` in kế hoạch và không thay đổi gì; riêng `ccam group rename` vốn không di chuyển gì nên từ chối tùy chọn này. `--prefer group|mine|merge` giải quyết mọi xung đột theo cùng một cách thay vì hỏi. `-y` hoặc `--yes` chạy mà không hỏi, và khi đó xung đột được xử lý theo `--prefer`, hoặc theo lựa chọn mặc định của từng tệp ([xung đột](#how-it-works)).

## Khi một tài khoản bắt đầu dùng chung

Khi một tài khoản bắt đầu dùng chung một mục (tài khoản vào một nhóm, hoặc nhóm của tài khoản thêm mục đó), ccam:

1. in kế hoạch gồm mọi tệp sẽ di chuyển, sao chép hoặc liên kết cho từng tài khoản, và hỏi bạn trước khi bắt đầu;
2. chuyển các tệp của tài khoản vào thư mục nhóm nếu nhóm còn trống, hoặc thêm những tệp nhóm chưa có;
3. khi cùng một tệp mà nội dung khác nhau, hỏi bạn muốn giữ bản của nhóm, dùng bản của bạn hay gộp JSON;
4. giữ bản gốc của bạn trong `.ccam-backup/<time>/` bên trong thư mục tài khoản;
5. thay bản gốc bằng một liên kết tới nhóm.

Tệp hội thoại được đặt tên theo ID phiên, nên lịch sử từ nhiều tài khoản gộp lại mà không xung đột.

ccam không thay đổi một tài khoản khi Claude Code đang chạy bằng tài khoản đó, dù được khởi động theo cách nào (kể cả phiên chạy nền), vì phiên vẫn tiếp tục ghi vào những tệp đang được di chuyển. Hãy thoát phiên trước. ccam kiểm tra lại ngay trước khi lưu, nên cũng phát hiện được phiên khởi động trong lúc ccam đang chờ bạn trả lời.

## Khi một tài khoản ngừng dùng chung

```sh
ccam group leave team work
ccam group set default --remove history
```

`ccam group leave team work` đưa một tài khoản ra khỏi nhóm, còn `ccam group set default --remove history` cho cả nhóm ngừng dùng chung một mục. Dù theo cách nào, liên kết cũng được gỡ và tài khoản nhận một bản sao riêng của nội dung hiện có trong nhóm; các máy chủ MCP của nhóm được đưa vào `.claude.json` của chính tài khoản, bên cạnh các máy chủ riêng của tài khoản. Thêm `--fresh` nếu muốn bắt đầu từ trạng thái trống; khi đó kế hoạch liệt kê các máy chủ MCP sẽ không còn được nạp. Thư mục đã nhập như `~/.claude` luôn giữ một bản sao. Nhóm vẫn giữ nội dung của mình cho các tài khoản khác.

## Sao chép thiết lập hiện có

Nếu bạn đã dùng Claude Code trước khi có ccam, cài đặt của bạn nằm trong `~/.claude` và máy chủ MCP nằm trong `~/.claude.json`. `ccam migrate` sao chép những thứ này vào một nhóm, để mọi tài khoản dùng chung các mục đó đều có:

```sh
ccam migrate
```

ccam cho bạn xem những gì sẽ sao chép và hỏi trước. ccam chỉ đọc `~/.claude`, không bao giờ sao chép thông tin đăng nhập, và chỉ sao chép lịch sử hội thoại khi có `--history`. Trang [Sao chép thiết lập hiện có](/features/migrate) trình bày danh sách chọn, các tùy chọn và thông tin đăng nhập máy chủ MCP.

## Máy chủ MCP

Claude Code lưu máy chủ MCP trong `.claude.json`, chung với thông tin đăng nhập, nên tệp này không thể dùng chung. Vì vậy ccam giữ các máy chủ của nhóm trong `mcp.json` của nhóm và khởi động Claude Code với `--mcp-config=<group>/mcp.json`:

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp list
```

Máy chủ bạn thêm trong một phiên bằng `claude mcp add` chỉ nằm trong tài khoản đó; ở lần khởi động kế tiếp của tài khoản, ccam nêu tên máy chủ kèm lệnh chuyển máy chủ đó sang nhóm (`ccam mcp import work gh`). Với máy chủ đăng nhập bằng OAuth, phần đăng nhập máy chủ được lưu cùng thông tin đăng nhập của từng tài khoản, nên bạn cần đăng nhập một lần ở mỗi tài khoản bằng `/mcp`. Trang [Máy chủ MCP dùng chung](/features/mcp) trình bày các lệnh, chiến lược `sync` và Remote Control.

## Hai tài khoản trong cùng một thư mục

Các tài khoản dùng chung lịch sử hội thoại ghi vào cùng các tệp. Nếu bạn khởi động phiên Claude Code thứ hai trong một thư mục mà một tài khoản khác cùng nhóm đang chạy, ccam cảnh báo và hỏi bạn có muốn tiếp tục không.

## Cách hoạt động

Các tệp liên quan:

- `~/.config/ccam/config.toml`: các mục `[[group]]`, gồm `name`, `items`, `members` và, khi tên thư mục khác tên nhóm, `dir`.
- `~/.local/share/ccam/profiles/<name>/`: `CLAUDE_CONFIG_DIR` của tài khoản.
- `~/.local/share/ccam/groups/<folder>/`: các bản dùng chung.

Khi đọc `config.toml`, ccam quy các nhóm của mỗi tài khoản về một thư mục cho mỗi mục. Bước này mất khoảng 25 µs với năm tài khoản, nên mỗi lần khởi động vẫn chỉ đọc `config.toml`. Cấu hình nào khiến một tài khoản nhận cùng một mục từ hai nhóm thì bị coi là lỗi, và không gì khởi động được cho đến khi bạn sửa.

Mọi thay đổi đều làm trên một bản sao của cấu hình:

1. Lệnh sửa bản sao, và các quy tắc được kiểm tra ngay trên bản sao đó.
2. ccam so sánh cấu hình cũ và mới, rồi lập kế hoạch cho từng tài khoản có mục thay đổi. Các kế hoạch được lập lần lượt, kế hoạch sau thấy được những gì các kế hoạch trước sẽ đưa vào thư mục nhóm, nên chỉ tài khoản đầu tiên chuyển bản của mình vào. Bản đầu tiên của nhóm lấy từ, theo thứ tự: thư mục nhóm (nếu đã có), tài khoản nêu trong `--from`, tài khoản mặc định, rồi các tài khoản khác theo số thứ tự.
3. ccam từ chối nếu một trong các tài khoản đó đang chạy, dù Claude Code được khởi động theo cách nào (``work is running; quit Claude Code there first, then change the groups (`ccam agents` lists the sessions)``), và trên Windows chưa bật Developer Mode thì từ chối nếu có tệp cần đến liên kết.
4. ccam giải quyết xung đột (bằng cách hỏi bạn, hoặc theo `--prefer`), in kế hoạch và xin bạn xác nhận.
5. Ngay trước khi lưu, ccam kiểm tra lại. Nếu có tài khoản khởi động trong lúc ccam chờ bạn trả lời, thay đổi dừng lại; thay đổi cũng dừng nếu trong lúc đó một tiến trình ccam khác đã sửa chính các nhóm này (`the groups changed while this plan waited; nothing was moved, make the change again`). ccam lưu cấu hình mới trước khi di chuyển bất cứ thứ gì, và ghi chú thay đổi vào `~/.local/state/ccam/group-change.json`. Nếu một bước dừng giữa chừng, ghi chú này vẫn còn: `ccam doctor --fix` hoàn tất thay đổi theo đúng thứ tự, với những câu trả lời bạn đã đưa, kể cả các bước MCP, và trước khi hoàn tất thì không thay đổi nhóm nào khác bắt đầu được (``the last group change stopped halfway; finish it with `ccam doctor --fix` first``).
6. Các bước MCP chạy trước. Khi các tài khoản đưa tiện ích mở rộng ra khỏi một nhóm, ccam trỏ danh sách plugin của nhóm về thư mục nhóm ở mọi chỗ có đường dẫn đi qua thư mục của một tài khoản (`group plugin lists:` trong kế hoạch). Sau đó các kế hoạch chạy theo thứ tự. Bước nào cũng chuyển dữ liệu vào nhóm hoặc vào thư mục sao lưu; chỉ những tệp giống hệt bản của nhóm mới bị xóa thay vì sao lưu.

ccam giữ một danh sách cho phép gồm các đường dẫn thuộc từng mục. Thứ gì không có trong danh sách này thì không bao giờ vào được nhóm. ccam còn ghi rõ `.credentials.json` và `.claude.json` là không bao giờ dùng chung, và dừng với lỗi nội bộ nếu một trong hai tệp này lọt vào danh sách. Mục `mcp` không có đường dẫn nào: danh sách máy chủ nằm bên trong `.claude.json`, nên [dùng chung MCP](/features/mcp) hoạt động qua `mcp.json` của nhóm.

Sơ đồ dưới đây cho thấy điều gì xảy ra với một thư mục, `projects/`, khi `side` bắt đầu dùng chung lịch sử trong lúc nhóm đã có nội dung:

<!-- motion:share-on -->

Nếu nhóm chưa có gì ở đường dẫn đó, tài khoản là tài khoản đầu tiên dùng chung đường dẫn này và thư mục của tài khoản được chuyển nguyên trạng sang đó. Nếu không, từng tệp nhóm còn thiếu được chuyển vào nhóm, còn những tệp có ở cả hai bên vẫn nằm lại trong thư mục của tài khoản, nhờ vậy bản của nhóm được giữ nguyên. Tệp giống hệt bản của nhóm thì bị xóa, và kế hoạch nêu tên những tệp khác nhau (`Note: projects: 1 file differs from the group's copy (…); the group's is kept, the account's stays in …`).

Sau đó thư mục của tài khoản được chuyển vào `.ccam-backup/<time>/` bên trong thư mục tài khoản, và một liên kết thế chỗ. Nếu bản thân mục của nhóm là một liên kết trỏ tới mục tương ứng của chính tài khoản đang tham gia, nội dung của tài khoản được đưa vào nhóm thế chỗ liên kết đó. Tệp hội thoại được đặt tên theo ID phiên, nên lịch sử từ nhiều tài khoản gộp lại mà không đụng nhau. Các tệp đăng ký trong `plugins/` lưu đường dẫn tuyệt đối đi qua thư mục tài khoản; ccam trỏ các đường dẫn này về thư mục của nhóm và gộp các mục của tài khoản vào tệp đăng ký mà nhóm đã có.

Khi rời nhóm, quá trình liên kết diễn ra theo chiều ngược lại:

<!-- motion:share-off -->

Trước tiên ccam sao chép nội dung hiện có của nhóm vào `.ccam-backup/incomplete-<name>` trong thư mục tài khoản, và chỉ thay liên kết khi bản sao đã hoàn chỉnh. Nếu quá trình sao chép dừng giữa chừng, liên kết vẫn ở nguyên chỗ và `ccam doctor --fix` sao chép lại (kế hoạch của lần hoàn tất như vậy hiện `restore <entry>: … (copied back from the group before a stop)`). Nhóm vẫn giữ nội dung của mình cho các tài khoản khác.

- ccam chỉ gỡ liên kết nếu liên kết vẫn trỏ vào thư mục các nhóm như lúc lập kế hoạch. Đường dẫn nào đã thay đổi kể từ đó, chẳng hạn một tệp thật nằm ở chỗ của liên kết, được để nguyên và thay đổi dừng lại.
- Với `--fresh`, ccam bỏ qua bước sao chép.
- Tài khoản chuyển một mục sang nhóm có thư mục còn trống thì mang theo bản sao những gì mình đang thấy, nên vẫn giữ được các tệp của mình. Bản sao đó được chuẩn bị trong `<group>/.ccam-incomplete-<name>` cho đến khi hoàn chỉnh.
- Tài khoản ngừng dùng chung MCP vẫn giữ các máy chủ của nhóm: các máy chủ này được đưa vào `.claude.json` của chính tài khoản (có giữ bản sao lưu), trừ khi tài khoản đã có máy chủ cùng tên, khi đó máy chủ của tài khoản được giữ nguyên. Với `--fresh` thì khác: kế hoạch chỉ liệt kê các máy chủ sẽ không còn được nạp. Khi tham gia lại, ccam xóa những bản sao chưa ai sửa.
- Rời `extensions` cũng trỏ danh sách plugin của nhóm về thư mục nhóm ở những chỗ đường dẫn từng đi qua thư mục của tài khoản đang rời; với các tài khoản khác, đường dẫn mới vẫn dẫn tới đúng các plugin cũ.

Một tệp đơn lẻ có ở cả hai bên nhưng nội dung khác nhau là một xung đột:

<!-- motion:share-conflict -->

Với các tệp đơn lẻ như `settings.json`, bạn là người chọn; còn bên trong thư mục thì bản của nhóm được giữ, và kế hoạch nêu tên những tệp khác nhau. Các lựa chọn tùy theo tệp, và lựa chọn đầu tiên là mặc định:

| Tệp | Lựa chọn |
| --- | --- |
| `history.jsonl` | `merge by line`, `keep group`, `use mine` |
| Các tệp `.json` khác | `keep group`, `use mine`, `merge JSON` |
| Mọi tệp khác | `keep group`, `use mine` |

`merge JSON` gộp đệ quy các object, nối các mảng mà không để trùng lặp, và giữ giá trị của nhóm khi hai bên đặt cùng một khóa khác nhau, để các tài khoản khác không thấy thay đổi gì. Mọi lựa chọn trừ `keep group` đều lưu bản của nhóm vào `.ccam-backup/<time>/group/` của tài khoản trước. Tệp của chính bạn luôn được đưa vào bản sao lưu.

Ở mỗi lần khởi động, ccam đối chiếu từng đường dẫn trong danh sách với các nhóm của tài khoản, chỉ bằng `lstat` và `readlink`. Liên kết nào thiếu thì được tạo ngay. Một tệp thật nằm ở chỗ lẽ ra là liên kết, một liên kết trỏ sai chỗ, hoặc một liên kết đã lỗi thời đều khiến ccam dừng khởi động và chỉ bạn đến `ccam doctor --fix`.

### Đổi tên, xóa nhóm và định dạng cũ

- `ccam group rename` chỉ thay đổi cấu hình. Thư mục giữ nguyên tên và nhóm ghi tên đó vào `dir`, nên không có gì bị di chuyển và cũng không có gì có thể mất.
- `ccam group remove` từ chối xóa nhóm còn tài khoản, trừ khi bạn thêm `--leave`. Khi đó mỗi tài khoản giữ một bản sao, và thư mục nhóm được chuyển vào `~/.local/share/ccam/trash/`, trừ khi một nhóm khác đang dùng thư mục này.
- Trước khi có nhóm, `config.toml` lưu một bảng `[profile.share]` cho mỗi tài khoản. ccam đọc định dạng đó thành các nhóm mà không di chuyển gì. Ở lần lưu đầu tiên, ccam ghi theo định dạng mới và giữ tệp cũ thành `config.toml.bak`. Những mục được cùng các tài khoản dùng chung trở thành một nhóm mang tên thư mục; các mục còn lại nhận tên như `default-history` và vẫn dùng thư mục cũ.

### Trên Windows

Windows chỉ cho tạo liên kết tượng trưng khi bật Developer Mode (Settings > System > For developers) hoặc khi có quyền quản trị viên. Nếu không có quyền đó, thư mục dùng chung được tạo thành directory junction, và với Claude Code thì hoạt động không khác gì. Tệp dùng chung (`settings.json`, `CLAUDE.md`, `history.jsonl`) chỉ có thể là liên kết tượng trưng, nên thay đổi nhóm nào cần đến loại liên kết này đều bị từ chối trước khi có gì bị di chuyển. Cũng vì vậy, lần `ccam add` đầu tiên trên Windows tạo nhóm `default` chỉ với `mcp` và `extensions` và báo cho bạn biết, còn `ccam add --group` vào một nhóm dùng chung mục settings, memory hoặc history thì bị từ chối.

## Khi có sự cố

```sh
ccam doctor
ccam doctor --fix
```

Nếu một đường dẫn dùng chung đã thành tệp thông thường, chẳng hạn sau khi bạn tự tay khôi phục một bản sao lưu, ccam dừng lại trước khi khởi động Claude Code và chỉ bạn đến `ccam doctor --fix`. Lệnh sửa này liên kết đường dẫn với nhóm trở lại: tệp trở thành bản của nhóm nếu nhóm chưa có bản nào; nếu nhóm đã có thì nhóm giữ bản của mình, còn bản của bạn được đưa vào một bản sao lưu mà `--fix` nêu tên. Thay đổi nhóm bị dừng giữa chừng cũng được `ccam doctor --fix` hoàn tất ([Kiểm tra và sửa chữa](/features/doctor)).

## An toàn và các trường hợp đặc biệt

- **Tài khoản đang chạy.** ccam từ chối thay đổi khi Claude Code đang chạy bằng một trong các tài khoản cần di chuyển, vì phiên vẫn tiếp tục ghi vào các tệp đó, dù ccam có khởi động phiên hay không (lệnh `claude` thông thường, IDE, phiên chạy nền). ccam kiểm tra lại lần nữa ngay trước khi lưu. Rời và tham gia nhóm chỉ ảnh hưởng đến tài khoản được nêu tên; rời `extensions` còn ghi lại đường dẫn trong danh sách plugin của nhóm, nhưng không đổi ý nghĩa của chúng với các tài khoản khác. `--dry-run` vẫn in kế hoạch.
- **Bản sao lưu.** Mỗi kế hoạch có thư mục `.ccam-backup/<time>/` riêng trong thư mục tài khoản. ccam không bao giờ xóa các thư mục này.
- **Liên kết bạn tự tạo.** Nếu một đường dẫn đã là liên kết do bạn tạo, chẳng hạn trỏ tới một kho dotfiles, và nhóm còn trống, ccam sao chép đích của liên kết vào nhóm và chuyển chính liên kết vào bản sao lưu. Đích của liên kết không bị động đến.
- **Thư mục đã nhập.** Tài khoản đăng ký tại chỗ bằng `ccam import` (như `~/.claude`) thay đổi ngay tại chỗ, nên lệnh `claude` thông thường cũng thấy thay đổi; kế hoạch cũng nói rõ như vậy. Khi rời nhóm, tài khoản này luôn giữ một bản sao, kể cả với `--fresh`, và `ccam remove` cũng đưa tài khoản ra khỏi các nhóm theo cách đó rồi mới hủy đăng ký tài khoản. Trong thời gian thuộc một nhóm, các tệp dùng chung của tài khoản nằm trong thư mục nhóm, nên hãy xóa tài khoản (hoặc rời các nhóm) trước khi xóa `~/.local/share/ccam`.
- **Hai tài khoản trong một thư mục.** Các tài khoản dùng chung lịch sử ghi vào cùng các tệp. Khi tài khoản thứ hai khởi động trong thư mục đang có một tài khoản chạy, ccam cảnh báo và hỏi bạn.
- **Sửa tay.** Nếu `members` có một tên không phải tài khoản, ccam bỏ qua tên đó và `ccam doctor` báo lại. Không thể đặt tên nhóm là `local`, `on`, `off` hay `none`.

## Liên quan

- [Máy chủ MCP dùng chung](/features/mcp)
- [Sao chép thiết lập hiện có](/features/migrate)
- [Bảng điều khiển](/features/dashboard)
- [Cách ccam hoạt động](/docs/how-it-works)
- [Tham chiếu lệnh](/docs/commands)
