---
title: "Máy chủ MCP dùng chung"
description: "Giữ một danh sách máy chủ MCP cho mỗi nhóm bằng ccam mcp add, add-json, list, remove và import, truyền qua --mcp-config hoặc đồng bộ vào từng tài khoản."
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

Dùng `ccam mcp` để thêm một máy chủ MCP một lần cho mọi tài khoản, và `ccam mcp import` để các tài khoản khác dùng chung một máy chủ bạn đã thêm trong một phiên. Claude Code giữ máy chủ MCP cấp người dùng trong `.claude.json`, cũng là tệp chứa thông tin đăng nhập của tài khoản, nên tệp này không thể dùng chung giữa các tài khoản. Thay vào đó, ccam giữ các máy chủ dùng chung trong một tệp của nhóm, `mcp.json`, và trao tệp này cho mọi tài khoản trong nhóm khi khởi động.

## Cách dùng

`ccam mcp list` không thay đổi gì và chấp nhận `--dry-run`; `add`, `add-json`, `remove` và `import` thì từ chối tùy chọn này và không thay đổi gì. Thêm `-h` hoặc `--help` sau bất kỳ lệnh nào trong số đó để xem trợ giúp của lệnh.

### Thêm máy chủ

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

`ccam mcp add <name> -- <command>` thêm một máy chủ cục bộ (stdio): Claude Code chạy lệnh đứng sau `--`, cùng các đối số của lệnh. `-e` hoặc `--env KEY=VALUE` truyền một biến môi trường cho lệnh đó và có thể lặp lại.

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

`--url` thêm một máy chủ từ xa mà Claude Code kết nối qua mạng. `--transport` chọn cách kết nối: `http` (mặc định) hoặc `sse`. `--header 'Name: value'` gửi kèm một header HTTP với mỗi yêu cầu, chẳng hạn một token, và có thể lặp lại. `add` cần một lệnh sau `--` hoặc `--url`; nếu thiếu cả hai, lệnh thất bại với `a command to run (after --) or --url is required`. `--header` chỉ áp dụng cho máy chủ dùng `--url`, còn `--env` chỉ áp dụng cho máy chủ chạy bằng lệnh.

Thay đổi có hiệu lực từ lần khởi động kế tiếp của mỗi tài khoản; các phiên đang chạy giữ nguyên những máy chủ đã có lúc khởi động:

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

Nếu bạn thêm một tên mà nhóm đã có, định nghĩa cũ được thay thế và ccam in `updated` thay vì `added`. Máy chủ chỉ đến được một tài khoản khi tài khoản đó thuộc nhóm và nhóm dùng chung MCP (`ccam group set <group> --add mcp`); nếu nhóm không dùng chung MCP, `add` báo cho bạn biết.

### Thêm máy chủ từ JSON

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

`ccam mcp add-json` nhận cùng định dạng JSON với `claude mcp add-json`. Định nghĩa phải là một object có `command` hoặc `url`.

### Chọn nhóm

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g` hoặc `--group` đặt máy chủ vào một nhóm khác. Nếu không có tùy chọn này và chỉ có đúng một nhóm mà các tài khoản dùng chung MCP qua đó, `add`, `add-json` và `remove` dùng nhóm ấy; nếu không, các lệnh này dùng `default`. `import` luôn dùng nhóm mà tài khoản dùng chung MCP qua đó, còn `list` hiện mọi nhóm, nên `-g` không ảnh hưởng đến hai lệnh này.

### Liệt kê và xóa máy chủ

```sh
ccam mcp list
ccam mcp remove ctx
```

`ccam mcp list` hiện các máy chủ của mọi nhóm:

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

Bên dưới các nhóm, lệnh này nêu tên mọi máy chủ không đến được các tài khoản khác:

- `only in account work: pg` cho máy chủ mà một tài khoản tự thêm cho riêng mình;
- `only in account side, for /home/me/code/app only: notes` cho máy chủ được thêm cho một thư mục (bằng `claude mcp add` thông thường, xem bên dưới);
- `account work has its own …, used in its sessions in place of the group's` khi máy chủ riêng của một tài khoản trùng tên với máy chủ của nhóm;
- `.mcp.json` của thư mục hiện tại, kèm dòng `waiting for approval in` nêu các tài khoản chưa phê duyệt tệp này;
- các máy chủ `in no account, only in ~/.claude.json (plain claude's)`, kèm lệnh [`ccam migrate --mcp`](/features/migrate) để sao chép chúng.

`ccam mcp remove ctx` xóa máy chủ khỏi nhóm, và khỏi các bản sao mà những lần khởi động Remote Control đã tạo trong `.claude.json` của các tài khoản.

### Dùng chung máy chủ riêng của một tài khoản

```sh
ccam mcp import work
ccam mcp import work gh --force
```

`ccam mcp import work` chuyển các máy chủ chỉ `work` có, kể cả những máy chủ chỉ dành cho một thư mục, vào nhóm mà tài khoản này dùng chung MCP qua đó, rồi xóa các máy chủ này khỏi `.claude.json` của tài khoản sau khi sao lưu. Máy chủ nào có tên mà nhóm đã dùng cho một định nghĩa khác thì bị bỏ qua. `--force` thì thay định nghĩa của nhóm, sau khi lưu lại `mcp.json` cũ, còn `--keep-local` giữ các mục trong `.claude.json` của tài khoản ([cách hoạt động](#leaving-and-joining)).

## Cách hoạt động

Các tệp liên quan:

- `~/.local/share/ccam/groups/<group>/mcp.json`: các máy chủ dùng chung, dạng `{"mcpServers": {…}}`, đúng định dạng mà `--mcp-config` đọc. ccam ghi tệp này qua một tệp tạm rồi đổi tên, với quyền `0600` vì mục máy chủ thường chứa API key, và chỉ ghi khi đang giữ khóa `<group>/.mcp.json.lock`, nhờ vậy hai lệnh `ccam mcp add` chạy cùng lúc đều giữ được máy chủ của mình.
- `~/.local/share/ccam/profiles/<name>/.claude.json`: tệp của chính Claude Code, chứa các máy chủ của tài khoản. ccam chỉ đọc giá trị `mcpServers` bằng cách quét tìm đúng khóa đó, và không bao giờ phân tích toàn bộ tệp trong quá trình khởi động.
- `~/.local/state/ccam/mcp/<name>/`: tệp `seen`, `sync-stamp` (kèm giá trị băm của từng bản sao ccam đã ghi, để phân biệt bản sao chưa ai đổi với bản bạn đã sửa), `sync-checked` (những gì chiến lược sync thấy lần gần nhất), `kept` (các máy chủ tài khoản giữ lại khi thôi dùng chung MCP) và các bản sao lưu của `.claude.json`.

Có hai chiến lược, đặt bằng `mcp_strategy` trong `~/.config/ccam/config.toml`. Mặc định là chiến lược cờ (flag):

<!-- motion:mcp-flag -->

1. ccam tìm nhóm MCP của tài khoản và kiểm tra bằng một lời gọi `stat` xem `mcp.json` của nhóm có tồn tại không, mà không phân tích tệp.
2. ccam đặt `--mcp-config=<path>` ngay sau `claude`, trước các đối số của bạn, nên `--mcp-config` hay `--strict-mcp-config` của riêng bạn vẫn được áp dụng thêm bên trên.
3. ccam kiểm tra xem `.claude.json` của tài khoản có thay đổi từ lần khởi động trước không, và chỉ khi có thay đổi mới phân tích các máy chủ trong đó.
4. ccam tự thay mình bằng Claude Code (`exec`).

Đối số được đặt ngay sau `claude`, trước các đối số của bạn:

<!-- motion:launch-mcp -->

Đường dẫn được truyền dưới dạng một đối số duy nhất, `--mcp-config=<path>`, chứ không tách làm hai. `--mcp-config` của Claude Code nhận nhiều giá trị, nên `claude --mcp-config a.json "prompt"` sẽ đọc prompt thành tệp cấu hình thứ hai và thất bại với `MCP config file not found`. Dạng một đối số tránh được lỗi này, nên prompt hay lệnh con đứng sau vẫn hoạt động. ccam đọc lệnh con của Claude Code từ các đối số theo đúng cách Claude Code đọc, bỏ qua các tùy chọn cùng giá trị của chúng, và bỏ cờ này ở những chỗ Claude Code không chấp nhận: với `remote-control` hoặc `rc` (xem bên dưới), với lệnh phiên chạy nền đứng đầu (`attach`, `logs`, `stop`, `kill`, `respawn`, `rm`), và với `ccam work mcp list`, `get` và `remove`. Với ba lệnh sau cùng, ccam nêu tên các máy chủ của nhóm trên đầu ra lỗi chuẩn:

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

Mọi lệnh con khác và mọi phiên đều giữ cờ này. Claude Code nạp các máy chủ trong `--mcp-config` bên cạnh máy chủ riêng của tài khoản; nếu trùng tên, mục trong `.claude.json` được ưu tiên. Chiến lược cờ chỉ ghi vào `.claude.json` cho Remote Control, khi một tài khoản thôi hoặc quay lại dùng chung MCP ([bên dưới](#leaving-and-joining)), và cho `ccam mcp import`.

`claude remote-control` (`rc`) không nhận `--mcp-config`, và các phiên của lệnh này chỉ đọc máy chủ từ `.claude.json`. Với `ccam work rc`, ccam bỏ cờ này; nếu đang chạy trong terminal, ccam hỏi bạn có muốn sao chép các máy chủ của nhóm vào `.claude.json` không (kèm bản sao lưu), giống chiến lược `sync`. ccam hỏi cho đến khi đã có bản sao, sau đó chỉ hỏi lại khi `mcp.json` của nhóm thay đổi hoặc một máy chủ đã sao chép biến mất ([Remote Control](/guides/remote-control#what-ccam-does)). Vì bản sao như vậy được ưu tiên hơn `--mcp-config` khi trùng tên, `ccam mcp add`, `add-json`, `remove` và `import` cập nhật các bản sao mà những tài khoản khác trong nhóm đang giữ:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

Dòng `✓ Updated` chỉ xuất hiện khi có bản sao thay đổi. Bản sao do phiên bản ccam cũ hơn tạo ra cũng được cập nhật theo cách này, bản sao sau `ccam migrate` cũng vậy.

Máy chủ thêm trong một phiên bằng `claude mcp add` chỉ nằm trong `.claude.json` của tài khoản đó. `claude mcp add` không kèm tùy chọn dùng phạm vi local: máy chủ chỉ được nạp cho đúng tài khoản đó trong đúng thư mục đó (`-s user` giúp tài khoản dùng được máy chủ ở mọi thư mục). ccam không thấy được thay đổi này ngay lúc đó, vì Claude Code đã thay thế tiến trình ccam, nên ccam kiểm tra ở lần khởi động kế tiếp. Tệp `seen` giữ thời điểm sửa đổi của `.claude.json` và tên các máy chủ đã báo. Khi thời điểm này khác đi, ccam so các tên với nhóm và in gợi ý một lần cho mỗi máy chủ mới, không chờ bạn nhập gì, với cả hai chiến lược:

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

Gợi ý này cũng nêu tên máy chủ riêng của tài khoản trùng tên với máy chủ của nhóm, vì trong các phiên của tài khoản, máy chủ riêng được ưu tiên.

Với `mcp_strategy = "sync"`, các máy chủ hiện trong `claude mcp list` và `/mcp` như máy chủ người dùng thông thường, và ccam ghi chúng vào `.claude.json` của từng tài khoản trước khi khởi động:

<!-- motion:mcp-sync -->

1. ccam so thời điểm sửa đổi của `mcp.json` của nhóm với `sync-stamp`, và so `.claude.json` của tài khoản với những gì đã thấy lần gần nhất. Nếu cả hai đều không đổi, ccam không làm gì thêm. Nếu có thay đổi, ccam còn kiểm tra xem mọi máy chủ của nhóm có còn trong `.claude.json` không, và đặt lại bản sao nào đã mất (`put back group default's MCP servers that were gone from account work's .claude.json: ctx`).
2. ccam lấy khóa của chính Claude Code, tức thư mục `.claude.json.lock` cạnh tệp, được tạo bằng `mkdir`. ccam chờ tối đa 2 giây và coi khóa cũ hơn 10 giây là khóa bỏ quên, giống thư viện khóa của Claude Code.
3. ccam lưu `.claude.json` hiện tại vào `backups/` trong thư mục trạng thái và giữ 5 bản mới nhất.
4. ccam đặt mọi máy chủ của nhóm vào `mcpServers`, xóa những máy chủ mình từng ghi mà nhóm không còn, và chỉ khi có thay đổi mới ghi tệp, theo kiểu nguyên tử và giữ quyền gốc của tệp. ccam chỉ đổi hoặc xóa những bản sao do chính mình ghi mà chưa ai sửa kể từ đó. Nếu tài khoản có máy chủ riêng trùng tên với máy chủ của nhóm, ccam giữ máy chủ của tài khoản và báo một lần: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`.
5. ccam ghi lại dấu thời gian mới kèm giá trị băm của từng bản sao, và Claude Code khởi động không kèm `--mcp-config`.

Khi tài khoản đang có một phiên chạy, dù Claude Code được khởi động theo cách nào, ccam bỏ qua bước đồng bộ và báo `ccam: account work is already running, skipping MCP sync`, vì Claude Code ghi lại `.claude.json` trong lúc chạy. Nếu đồng bộ thất bại, ccam in `ccam: MCP sync failed (launching anyway): …` và vẫn khởi động.

### Rời và tham gia nhóm

Tài khoản thôi dùng chung MCP (`ccam group leave`, `ccam group set --remove mcp`, `ccam group remove --leave`) vẫn giữ các máy chủ của nhóm: kế hoạch sao chép chúng vào `.claude.json` của tài khoản, kèm bản sao lưu, còn các máy chủ riêng cùng tên của tài khoản được giữ nguyên. Với `--fresh`, tài khoản không nhận máy chủ nào, và kế hoạch liệt kê các máy chủ sẽ không còn được nạp. Khi tài khoản quay lại một nhóm có các máy chủ đó, những bản sao đã giữ mà chưa ai sửa sẽ bị xóa, để các thay đổi sau này của nhóm đến được tài khoản.

`ccam mcp import` chuyển máy chủ riêng của một tài khoản vào nhóm của tài khoản đó:

<!-- motion:mcp-import -->

ccam đọc các máy chủ của tài khoản, gồm máy chủ riêng và máy chủ chỉ dành cho một thư mục, rồi so từng máy chủ với máy chủ cùng tên của nhóm, bỏ qua thứ tự khóa và khoảng trắng. Máy chủ của một thư mục trở thành máy chủ của nhóm cho mọi thư mục (`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`); một tên có hai định nghĩa thư mục khác nhau thì bị từ chối. Máy chủ của plugin không được đưa vào, vì plugin đã tự mang theo. Máy chủ mà nhóm chưa có, hoặc có với cùng định nghĩa, được sao chép. Máy chủ có định nghĩa khác thì bị bỏ qua, vì định nghĩa của nhóm là thứ mọi tài khoản khác đang dùng:

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

Với `--force`, ccam thay máy chủ của nhóm, sau khi lưu `mcp.json` trước đó vào `.ccam-backup/<time>/mcp.json` bên trong thư mục nhóm. Sau đó ccam xóa các mục đã sao chép khỏi `.claude.json` của tài khoản, cả mục riêng lẫn mục của thư mục, trong một lần ghi, dưới cùng khóa đó và sau khi sao lưu vào thư mục trạng thái. ccam khóa `mcp.json` của nhóm từ lúc đọc tệp cho đến khi các mục đó được xóa, để không ai xóa máy chủ khỏi nhóm ở giữa chừng. Cần làm vậy vì khi trùng tên, mục của tài khoản sẽ được ưu tiên hơn mục của nhóm. Với `--keep-local`, các mục vẫn ở lại trong `.claude.json` của tài khoản.

## An toàn và các trường hợp đặc biệt

- **Đăng nhập.** Máy chủ đăng nhập bằng OAuth giữ token trong `.credentials.json` của từng tài khoản (`mcpOAuth`), không phải trong danh sách máy chủ, nên dùng chung một máy chủ không có nghĩa là dùng chung thông tin đăng nhập vào máy chủ đó. Hãy đăng nhập một lần ở mỗi tài khoản bằng `/mcp`. ccam không bao giờ sao chép thông tin đăng nhập máy chủ MCP, và [`ccam migrate`](/features/migrate) cũng vậy: refresh token bị sao chép sẽ đăng xuất mọi nơi khác đang giữ token đó. [`ccam ext`](/features/ext) và `ccam doctor` nêu tên những máy chủ mà một tài khoản chưa đăng nhập trong khi tài khoản khác đã đăng nhập, còn `ccam next --continue` cho biết tài khoản mới còn thiếu những máy chủ nào. Nhóm không bao giờ nhận tệp đăng nhập nào.
- **Tài khoản đang chạy.** `import` vẫn sao chép vào nhóm nhưng để nguyên các mục riêng của tài khoản đang chạy và báo cho bạn; hãy chạy lại sau khi phiên kết thúc. Đồng bộ bỏ qua các tài khoản đang chạy. Cả hai đều phát hiện được phiên Claude Code khởi động không qua ccam.
- **Bản sao cho Remote Control.** Bản sao của tài khoản đang chạy không bị động đến: `Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Với `mcp_strategy = "sync"` thì không cần cập nhật gì, vì lần khởi động nào cũng đồng bộ.
- **Tệp hỏng.** Nếu `.claude.json` không phải JSON hợp lệ, bước đồng bộ để nguyên tệp và báo lỗi. Nếu không lấy được khóa trong 2 giây, ccam báo `could not lock … (Claude Code is writing the file)`.
- **Tài khoản không dùng chung MCP.** `import` từ chối và nhắc bạn đưa tài khoản vào một nhóm dùng chung MCP trước (`ccam group join <group> side`).
- **Tên nhóm.** `-g` chỉ nhận tên nhóm; tên này trở thành một thư mục bên dưới `groups/`, nên những tên như `../x` bị từ chối.

## Liên quan

- [Dùng chung giữa các tài khoản](/features/share)
- [Sao chép thiết lập hiện có](/features/migrate)
- [Dùng Remote Control với ccam](/guides/remote-control)
- [Tham chiếu lệnh](/docs/commands)
