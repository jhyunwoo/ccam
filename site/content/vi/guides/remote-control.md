---
title: "Dùng Remote Control với ccam"
description: "Chạy Remote Control bằng tài khoản bất kỳ với ccam <name> rc: tùy chọn nào áp dụng, vì sao ccam đề nghị sao chép máy chủ MCP dùng chung, và cách sửa sự cố."
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc` khởi động Remote Control của Claude Code bằng tài khoản `work`, để bạn điều khiển các phiên trên máy tính này từ claude.ai/code hoặc ứng dụng Claude trên điện thoại. Lệnh này chạy giống `claude rc`, chỉ khác một điểm: nếu tài khoản dùng chung máy chủ MCP, ccam hỏi một lần xem có sao chép các máy chủ đó vào `.claude.json` của tài khoản không, vì đó là nơi duy nhất mà phiên Remote Control đọc danh sách máy chủ.

## Khởi động

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc` khởi động Remote Control bằng tài khoản `work`, còn `ccam 2 rc` bằng tài khoản mang số 2 trong `ccam list`. `remote-control` là tên đầy đủ của `rc`. [Lệnh tắt](/features/shortcuts) cũng dùng được theo cách này: `ccwork rc` chính là `ccam work rc`. Chạy lệnh trong thư mục bạn muốn làm việc, rồi mở claude.ai/code hoặc ứng dụng Claude, đăng nhập bằng cùng tài khoản Claude với `work`.

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

Các tùy chọn đặt sau `rc` được chuyển nguyên vẹn cho Remote Control: `--name laptop` đặt tên cho phiên hiện trong claude.ai/code, còn `--spawn worktree` khởi động mỗi phiên mới trong một git worktree riêng ([tùy chọn của Remote Control](#remote-control-options)).

```sh
ccam --dry-run work rc
```

`--dry-run` đặt trước tên tài khoản in lệnh ra thay vì chạy lệnh ([tùy chọn của ccam](#ccam-options-and-settings)).

## Tùy chọn

Ở đây có hai loại tùy chọn: tùy chọn của riêng ccam, đặt trước tên tài khoản hoặc nằm trong cài đặt của ccam, và tùy chọn của Remote Control, đặt sau `rc` và đến tay Claude Code nguyên vẹn.

### Tùy chọn và cài đặt của ccam

| Tùy chọn hoặc cài đặt | Tác dụng | Mặc định |
| --- | --- | --- |
| `--dry-run` (trước tên tài khoản) | In biến môi trường và lệnh, cùng thông báo về MCP nếu có. Không hỏi và không sao chép gì | tắt |
| `mcp_strategy = "sync"` ở đầu `~/.config/ccam/config.toml` | Sao chép máy chủ của nhóm vào `.claude.json` trước mỗi lần khởi động, dù có phải Remote Control hay không, nên không bao giờ phải hỏi | `"flag"` |
| `ccam group leave <group> work` | Đưa tài khoản ra khỏi nhóm đang dùng chung MCP với tài khoản đó. Máy chủ của nhóm được sao chép vào `.claude.json` của tài khoản thành máy chủ riêng, nên Remote Control có đủ máy chủ và không cần hỏi gì; với `--fresh`, tài khoản bắt đầu chỉ với các máy chủ riêng vốn có | trong `default` |

Khi tài khoản dùng chung máy chủ MCP mà `.claude.json` của tài khoản chưa có danh sách hiện tại của nhóm, hoặc một máy chủ đã sao chép không còn trong đó, ccam hỏi `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`. Chọn `y` để sao chép; chọn `N` hoặc nhấn Enter thì khởi động mà không có các máy chủ đó.

### Tùy chọn của Remote Control

Mọi thứ sau `rc` thuộc về Claude Code. Dưới đây là các tùy chọn của `claude remote-control` trong Claude Code 2.1.304; `ccam work rc --help` in ra danh sách cho phiên bản bạn đang dùng.

| Tùy chọn | Tác dụng |
| --- | --- |
| `--name <name>` | Tên phiên hiện trong claude.ai/code |
| `--remote-control-session-name-prefix <prefix>` | Tiền tố cho tên phiên tự sinh (mặc định: tên máy) |
| `-c`, `--continue` | Kết nối lại với phiên mà Remote Control ghi nhận gần nhất cho thư mục này, trong vòng khoảng 4 giờ |
| `--session-id <id>` | Kết nối lại với một phiên cụ thể |
| `--permission-mode <mode>` | Chế độ quyền cho phiên mới: `acceptEdits`, `auto`, `bypassPermissions`, `default`, `dontAsk` hoặc `plan` |
| `--spawn <mode>` | `same-dir` (mặc định), `worktree` (mỗi phiên một git worktree) hoặc `session` (một phiên duy nhất, thoát khi phiên kết thúc) |
| `--capacity <N>` | Số phiên chạy đồng thời tối đa ở chế độ `same-dir` và `worktree` (mặc định 32) |
| `--[no-]create-session-in-dir` | Tạo sẵn phiên đầu tiên trong thư mục hiện tại khi khởi động (mặc định bật) |
| `--[no-]chrome` | Bật Claude in Chrome cho phiên mới (mặc định tắt) |
| `-d`, `--debug`, `--debug-file <path>`, `-v`, `--verbose` | Đầu ra gỡ lỗi và đầu ra chi tiết |

ccam đọc lệnh của Claude Code giống như chính Claude Code: bỏ qua các tùy chọn cùng giá trị đi kèm, nên cả `ccam work rc --name laptop` lẫn `ccam work --model opus rc` đều khởi động Remote Control. Tùy chọn nào ccam không biết thì được coi là không có giá trị; để chắc chắn, hãy đặt `rc` ngay sau tên tài khoản.

## ccam làm gì

Lần khởi động đi theo các bước thường lệ ([Đổi tài khoản](/features/launch)), chỉ khác ở bước MCP:

<!-- motion:launch-rc -->

1. ccam tìm tài khoản, kiểm tra các liên kết dùng chung của tài khoản và xác định đường dẫn tới `claude`, như mọi lần khởi động khác.
2. Thấy lệnh là `rc` hoặc `remote-control`, ccam bỏ `--mcp-config` ra.
3. Nếu tài khoản dùng chung máy chủ MCP, ccam so sánh `mcp.json` của nhóm với `sync-stamp` trong `~/.local/state/ccam/mcp/work/`, và kiểm tra xem mọi máy chủ của nhóm có còn trong `.claude.json` không. Khi `.claude.json` đã có đủ các máy chủ hiện tại, hoặc nhóm không có máy chủ nào, ccam đi thẳng tới bước 6.
4. Nếu không, ccam nêu tên các máy chủ mà các phiên sẽ thiếu:

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. Khi bạn chọn `y`, ccam lưu một bản sao lưu của `.claude.json`, lấy khóa tệp mà chính Claude Code dùng, thêm máy chủ của nhóm vào `mcpServers` và giữ nguyên các máy chủ khác của tài khoản. Nếu tài khoản có máy chủ riêng trùng tên với một máy chủ của nhóm, ccam giữ máy chủ của tài khoản và báo cho bạn biết. Khi bạn chọn `N`, khi không có terminal, hoặc khi tài khoản đang chạy, ccam không thay đổi gì và cũng báo cho bạn biết:

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. ccam ghi nhận phiên, đặt `CLAUDE_CONFIG_DIR` thành thư mục của tài khoản rồi tự thay mình bằng `claude rc` qua `exec`.

Sau đó Remote Control tiếp tục chạy như một máy chủ. Mỗi phiên mà Remote Control khởi động cho bạn là tiến trình con của tiến trình đó, nên phiên chạy bằng tài khoản `work`: dùng thông tin đăng nhập, cài đặt và lịch sử hội thoại của `work`, và được tính vào giới hạn sử dụng của `work`. Khi một máy chủ Remote Control do ccam khởi động còn chạy, ccam coi tài khoản đó là đang chạy. Máy chủ khởi động bằng `claude remote-control` thông thường chỉ được tính khi đã có phiên; ccam không nhìn thấy máy chủ chưa có phiên nào.

Lần chạy thử cho thấy rõ điểm khác biệt. Lần khởi động bình thường mang máy chủ của nhóm theo dưới dạng đối số, còn Remote Control thì không:

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## Vì sao lại như vậy

**Remote Control không nhận `--mcp-config`.** Với các lần khởi động bình thường, ccam đưa máy chủ của nhóm cho Claude Code qua `--mcp-config=<path>` và không bao giờ ghi vào tệp của Claude Code. `claude remote-control` từ chối tùy chọn này khi đặt trước tên lệnh, và đặt sau tên lệnh cũng không được, nên trước ccam 0.6.0, `ccam work rc` thất bại với mọi tài khoản dùng chung máy chủ MCP. Giờ ccam bỏ tùy chọn này ra.

**Phiên của Remote Control chỉ đọc máy chủ từ `.claude.json`.** Các phiên do Remote Control khởi động không kế thừa tùy chọn từ dòng lệnh. Nơi duy nhất các phiên này tìm thấy máy chủ MCP cấp người dùng là `.claude.json` của tài khoản. Tệp này còn chứa thông tin đăng nhập của tài khoản và trạng thái theo từng thư mục, nên ccam không thể liên kết tệp này tới một bản dùng chung như với `settings.json`. Sao chép máy chủ vào tệp này là cách duy nhất để các phiên có danh sách dùng chung.

**ccam hỏi trước khi ghi.** Với chiến lược cờ mặc định, ccam không đụng tới `.claude.json` khi khởi động. Remote Control là lần khởi động duy nhất ccam buộc phải ghi vào đó, nên ccam hỏi trước, giữ một bản sao lưu và không đụng tới gì ngoài `mcpServers`. (Ngoài lúc khởi động, việc rời hoặc tham gia dùng chung MCP và `ccam mcp import` cũng ghi vào tệp này, như kế hoạch của các thao tác này đã nêu.)

**ccam không ghi khi tài khoản đang chạy.** Claude Code ghi lại `.claude.json` trong suốt phiên, nên thay đổi từ bên ngoài sẽ bị mất hoặc bị ghi đè. Vì thế ccam bỏ qua bước sao chép khi tài khoản có bất kỳ phiên nào đang chạy, kể cả một máy chủ Remote Control khác hay Claude Code khởi động không qua ccam.

**Mỗi thay đổi ccam chỉ hỏi một lần.** Sau khi sao chép, `sync-stamp` lưu thời điểm `mcp.json` của nhóm được sửa đổi. ccam chỉ hỏi lại khi tệp đó thay đổi, chẳng hạn sau `ccam mcp add`, hoặc khi một máy chủ đã sao chép không còn trong `.claude.json`. Nếu bạn trả lời `N` thì chưa có bản sao nào, nên lần khởi động Remote Control nào ccam cũng hỏi.

**`ccam mcp` giữ các bản sao luôn mới.** Khi trùng tên, mục trong `.claude.json` được ưu tiên hơn `--mcp-config`, nên một bản sao cũ sẽ che mất định nghĩa mới hơn, kể cả ở các lần khởi động bình thường. Vì vậy `ccam mcp add`, `add-json`, `remove` và `import`, cùng `ccam migrate`, cập nhật bản sao của mọi tài khoản không đang chạy, và báo khi có bản sao thay đổi:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**Không có terminal thì câu trả lời là không.** Remote Control thường chạy từ script, từ một dịch vụ hoặc qua `nohup`, nơi không ai trả lời được. Khi đó ccam khởi động luôn mà không có các máy chủ, thay vì chờ.

## Sự cố và cách khắc phục

### Phiên Remote Control thiếu các máy chủ MCP dùng chung

Bạn đã trả lời `N`, không có terminal, hoặc tài khoản đang chạy. Hãy dừng Remote Control, đóng các phiên khác của tài khoản, rồi chạy lại `ccam work rc` trong terminal và trả lời `y`. Muốn không bị hỏi nữa, đặt `mcp_strategy = "sync"` trong `~/.config/ccam/config.toml`. Danh sách máy chủ của một phiên không thay đổi khi phiên đang chạy, nên sau khi sao chép, hãy bắt đầu một phiên mới.

### "Account work is running, so its .claude.json is left alone"

Một phiên của `work` vẫn đang mở: một lần `ccam work` bình thường, một lệnh tắt, hoặc một máy chủ Remote Control khác. Hãy thoát phiên đó rồi chạy lại `ccam work rc`. Phiên do tài khoản khác chạy thì không tính.

### Lần nào ccam cũng hỏi

Bạn chưa sao chép các máy chủ. Hãy trả lời `y` một lần, hoặc đặt `mcp_strategy = "sync"`. Nếu bạn không bao giờ muốn có các máy chủ đó trong Remote Control, hãy ngừng dùng chung MCP với tài khoản mà không giữ lại máy chủ: `ccam group leave default work --fresh`, hoặc đưa MCP vào một nhóm riêng mà tài khoản không tham gia. Lệnh `ccam group leave` không kèm tùy chọn thì sao chép máy chủ của nhóm vào `.claude.json` của tài khoản, nên Remote Control vẫn có các máy chủ này.

### `ccam work rc` thất bại ngay với lỗi về `--mcp-config`

ccam của bạn cũ hơn 0.6.0 và vẫn truyền `--mcp-config` cho Remote Control. Hãy chạy `ccam update`. Với ccam bản hiện tại, cùng lỗi này nghĩa là có một tùy chọn lạ kèm giá trị đứng trước `rc`, và ccam đã nhầm giá trị đó là lệnh; hãy đặt `rc` ngay sau tên tài khoản.

### Thay đổi bằng `ccam mcp` không đến được Remote Control

`ccam mcp add` và `remove` chỉ cập nhật bản sao ở những tài khoản không đang chạy, và có báo rõ: `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Hãy dừng Remote Control rồi khởi động lại; ccam thấy `mcp.json` đã thay đổi và sẽ hỏi lại.

### Máy chủ riêng của tôi được dùng thay cho máy chủ của nhóm

Nếu tài khoản có máy chủ riêng trùng tên với một máy chủ của nhóm, bước sao chép để nguyên máy chủ đó và báo: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`. Muốn dùng máy chủ của nhóm, hãy gỡ máy chủ của tài khoản (`claude mcp remove -s user <name>`); muốn đưa phiên bản của bạn cho mọi tài khoản, hãy chuyển máy chủ vào nhóm bằng `ccam mcp import work <server> --force`. Bản sao lưu của `.claude.json` nằm trong `~/.local/state/ccam/mcp/work/backups/`, thư mục này giữ năm bản mới nhất.

### Tôi muốn gỡ các máy chủ đã sao chép

`ccam mcp remove <server>` gỡ máy chủ khỏi nhóm và khỏi mọi bản sao. Muốn trở về trạng thái trước khi sao chép, hãy khôi phục bản sao lưu mới nhất từ `~/.local/state/ccam/mcp/work/backups/` trong lúc tài khoản không có phiên nào đang chạy.

### Remote Control hỏi có tin cậy thư mục không, hoặc thoát khi không có terminal

Trạng thái tin cậy thư mục được lưu riêng cho từng tài khoản trong `.claude.json`, nên một thư mục bạn đã tin cậy khi dùng `personal` vẫn là thư mục mới với `work`. Hãy chạy `ccam work` một lần trong thư mục đó và chấp nhận, rồi khởi động Remote Control ở đó.

### "You must be logged in with a Claude account that has a subscription"

Remote Control cần đăng nhập bằng tài khoản Claude có gói đăng ký. Hãy kiểm tra email của tài khoản trong `ccam list`, và đăng nhập lại bằng `ccam login work` nếu cần.

### Phiên không hiện trên điện thoại

Ứng dụng Claude hoặc claude.ai/code đang đăng nhập bằng một tài khoản Claude khác. Hãy so với email mà `ccam list` hiển thị cho `work`.

### ccam cảnh báo có một phiên Claude Code khác đang dùng chung lịch sử hội thoại trong thư mục này

Một tài khoản khác trong cùng nhóm dùng chung lịch sử đang chạy trong cùng thư mục. Nếu phiên của cả hai tài khoản cùng làm tiếp một cuộc hội thoại, lịch sử có thể bị lẫn lộn. Chỉ trả lời `y` nếu hai bên sẽ làm việc trên các cuộc hội thoại khác nhau; nếu không, hãy khởi động Remote Control ở thư mục khác.

## Liên quan

- [Đổi tài khoản](/features/launch)
- [Máy chủ MCP dùng chung](/features/mcp)
- [Dùng chung giữa các tài khoản](/features/share)
- [Thêm tài khoản](/features/accounts)
