---
title: "Cài đặt ccam"
metaTitle: "Cài đặt ccam trên Linux, macOS và Windows"
description: "Cài ccam trên Linux, macOS hoặc Windows bằng một lệnh, Homebrew, gói .deb hoặc go install, rồi cập nhật bằng ccam update. Bạn cần cài Claude Code trước."
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

ccam khởi động Claude Code cho bạn, vì vậy hãy cài [Claude Code](https://docs.claude.com/en/docs/claude-code/overview) trước và kiểm tra xem lệnh `claude --version` đã chạy được chưa.

Trên Linux hoặc macOS, chạy lệnh sau trong terminal:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

Script tải bản phát hành dành cho hệ thống của bạn, kiểm tra mã băm SHA-256 rồi đặt `ccam` vào `~/.local/bin`. Đây cũng là nơi ccam tạo các lệnh tắt bạn chọn về sau, chẳng hạn `ccwork`. Nếu thư mục này chưa có trong `PATH`, script in ra dòng cần thêm vào `~/.bashrc` hoặc `~/.zshrc`.

Trên Windows, chạy lệnh sau trong PowerShell:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

Script tải `ccam_windows_<arch>.zip`, kiểm tra mã băm SHA-256 và đặt `ccam.exe` vào `%USERPROFILE%\.local\bin`, cũng là thư mục trình cài đặt Claude Code đặt `claude.exe` vào. Nếu thư mục này chưa có trong `PATH` của người dùng, script tự thêm vào và giữ nguyên các mục sẵn có như `%USERPROFILE%\bin`. Cài xong, hãy mở một terminal mới.

## Hệ điều hành được hỗ trợ

- Linux trên x86-64 và ARM64: Ubuntu, Debian, Fedora, Arch, Alpine và các bản phân phối khác. Tệp thực thi được biên dịch tĩnh, không cần thư viện phụ thuộc nào.
- macOS trên máy dùng chip Apple silicon và Intel.
- Windows 10 và 11 trên x86-64 và ARM64, trong PowerShell, Windows Terminal hoặc Git Bash:
  - Thư mục dùng chung hoạt động mà không cần Developer Mode.
  - Tệp dùng chung (`settings.json`, `CLAUDE.md`, `history.jsonl`) cần Developer Mode (Settings > System > For developers), vì Windows chỉ cho tạo liên kết tới tệp khi bật chế độ này hoặc khi có quyền quản trị viên; xem [dùng chung trên Windows](/features/share#on-windows).
  - Khi chưa bật Developer Mode, lần `ccam add` đầu tiên tạo nhóm `default` chỉ gồm máy chủ MCP và tiện ích mở rộng, kèm hướng dẫn thêm phần còn lại sau khi bạn bật chế độ này.
- Trong WSL, ccam hoạt động như trên mọi hệ thống Linux khác.

## Các cách cài đặt khác

**Homebrew.** Trên macOS và Linux:

```sh
brew install jhyunwoo/tap/ccam
```

Các lệnh tắt như `ccwork` vẫn được tạo trong `~/.local/bin`, nên thư mục này phải có trong `PATH` của bạn. Các lệnh tắt vẫn chạy được sau khi `brew upgrade`.

**Gói Debian và Ubuntu.** Tải `ccam_<version>_linux_amd64.deb` từ [trang phát hành](https://github.com/jhyunwoo/ccam/releases) rồi cài đặt:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

Gói này cài ccam vào `/usr/bin/ccam`.

**Từ mã nguồn.** Cần Go 1.26 trở lên:

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

Nếu bạn cài từ một thẻ phát hành (`@latest` hoặc `@vX.Y.Z`), ccam báo đúng phiên bản đó, và cả `ccam update` lẫn lời mời cập nhật trên bảng điều khiển đều dùng được. Bản dựng từ `@main`, hoặc từ một bản checkout cục bộ có commit mới hơn thẻ, báo phiên bản là `dev`, và `ccam update` từ chối cập nhật bản này trừ khi bạn truyền `--version`.

**Một phiên bản cụ thể.** Đặt biến `CCAM_VERSION`:

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## Tự động hoàn thành lệnh trong shell

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

Tính năng tự động hoàn thành áp dụng cho mọi lệnh và tùy chọn của `ccam`, kể cả tên tài khoản.

## Plugin cho Claude Code

Hãy cài plugin ccam để dùng ccam trọn vẹn nhất: thông báo và bản ghi giới hạn khi chạm giới hạn sử dụng, `/ccam:switch`, [tự động đổi tài khoản](/features/auto-switch) và việc Claude dùng [`ccam agent`](/features/agent) đều cần đến plugin này. Plugin còn dạy chính Claude Code cách dùng ccam: xem tài khoản nào còn hạn mức, dùng `ccam pick` để chạy song song các worker `claude -p` trên nhiều tài khoản, và dùng `ccam ext` để giải thích vì sao thiếu một skill hay máy chủ MCP. Cài plugin ngay trong Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Plugin thêm vào:

- một skill gợi ý các lệnh đăng nhập hoặc di chuyển tệp, nhưng không bao giờ tự chạy chúng;
- các lệnh `/ccam:usage`, `/ccam:ext` và `/ccam:switch`;
- skill `/ccam:agent-driven-development`, chạy các tác vụ của một kế hoạch cùng các lần review của chúng qua [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts), để mức sử dụng của kế hoạch rơi vào các tài khoản khác của bạn (nếu đã có plugin, hãy [cập nhật plugin](/docs/skills#3-update-or-remove));
- hai hook ([chi tiết](/features/next#inside-claude-code)). Hook thứ nhất hiện thông báo trên terminal khi một phiên dừng lại vì chạm giới hạn sử dụng; trên Linux và macOS, nếu bật [`auto_switch`](/features/auto-switch), sau đó ccam chuyển phiên đó sang một tài khoản khác còn hạn mức. Hook thứ hai cho phép `/ccam:switch [account]` chuyển cuộc hội thoại sang một tài khoản khác.

Các hook chạy `ccam`, nên lệnh này phải nằm trong `PATH` mà Claude Code thấy được. Bạn chỉ cần cài plugin một lần: mọi tài khoản dùng chung tiện ích mở rộng và `settings.json` qua một nhóm, như nhóm `default`, đều nạp plugin. `ccam ext` cho biết tài khoản nào nạp plugin.

[Skill và plugin](/docs/skills) giải thích từng skill và lệnh: skill hay lệnh đó làm gì, khi nào nên dùng và nên nói gì với Claude.

## Agents pane

Plugin `ccam-agents` thêm một pane cạnh cuộc hội thoại, cho thấy ai đang làm việc cho phiên này dưới dạng một cây, theo thứ tự các lần chạy được khởi động. Dòng đầu là phiên chính, kèm tài khoản của phiên khi một lần chạy [`ccam agent`](/features/agent#watching-agents) nêu tên tài khoản đó, trạng thái `working` hoặc `idle`, và số lần chạy theo từng trạng thái. Bên dưới là các lần chạy `ccam agent` mà phiên này đã khởi động và các subagent của chính Claude Code (công cụ Agent). Mỗi dòng có trạng thái (vòng quay khi đang chạy, rồi `✓` là xong, `✗` là lỗi, `■` là đã dừng), tài khoản với ccam agent, thời gian đã chạy và tác vụ. Một lần chạy tiếp nối lần chạy khác, như bằng tài khoản khác khi chạm giới hạn sử dụng hoặc qua `--resume`, nằm dưới lần chạy mà nó nối tiếp. Lần chạy đã tiếp tục khi chạm giới hạn hiện `↪`, còn phần tiếp nối của nó có tiêu đề `after limit` kèm tài khoản mới; lần làm tiếp bằng resume được đánh dấu `↻`. Trên pane rộng, mỗi dòng còn có một thanh thời gian trên trục chung. Khi số lần chạy đã xong nhiều hơn số dòng, những lần cũ nhất được gộp thành `… <n> earlier finished`. Dòng trạng thái hiện `ccam: <n> agent(s) running` khi còn lần chạy nào thuộc một trong hai loại đang chạy. Cài plugin này ngay trong Claude Code:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

Plugin cần một phiên bản Claude Code chạy được mod (đã thử với 2.1.336) và `ccam` nằm trong `PATH`; với một phiên bản ccam cũ hơn, pane báo `This needs a newer ccam: run ccam update.`, và nếu `ccam` không có trong `PATH`, pane báo `ccam was not found on the PATH.` Pane tự mở một lần, ở lần chạy đầu tiên của phiên thuộc một trong hai loại, và chỉ khi terminal rộng ít nhất 144 cột. `/ccam-agents` mở pane ở mọi độ rộng. Pane chỉ hiện các lần chạy của phiên này: agent của một phiên đã chuyển sang tiến trình khác, như [`auto_switch`](/features/auto-switch) và relay làm, thì không xuất hiện, teammate và workflow agent cũng vậy. Dòng của một subagent Claude Code tồn tại bao lâu thì tiến trình Claude Code còn bấy lâu, nên `/clear` vẫn giữ dòng đó, và dòng đó biến mất khi khởi động lại Claude Code.

## Kiểm tra cài đặt

```sh
ccam version
ccam doctor
```

`ccam doctor` kiểm tra xem có tìm thấy Claude Code không, và mọi thư mục tài khoản, liên kết, thông tin đăng nhập có ổn không. Tiếp theo, hãy làm theo phần [thiết lập ban đầu](/docs/quick-start).

## Cập nhật

```sh
ccam update --check
ccam update
```

`ccam update --check` chỉ cho biết đã có bản phát hành mới hơn hay chưa. `ccam update` tải bản phát hành cho hệ thống của bạn, đối chiếu mã băm SHA-256 với tệp `checksums.txt` của bản phát hành đó, rồi thay tệp `ccam` trong một bước. Nếu mã băm không khớp, ccam không thay đổi gì cả. Các lệnh tắt như `ccwork` là liên kết tới ccam, nên chúng chạy phiên bản mới ngay lập tức.

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

Bảng điều khiển (chạy `ccam` không kèm đối số trong terminal) cũng kiểm tra bản phát hành mới mỗi lần mở, và nếu có thì mời bạn cập nhật: nhấn `U` rồi xác nhận. Ngoài bảng điều khiển, không lệnh nào kiểm tra bản cập nhật, và ccam không bao giờ tự cập nhật khi chưa hỏi bạn. Để cài một bản phát hành cụ thể, kể cả bản cũ hơn, hãy truyền `--version`. `ccam --dry-run update` cho biết ccam sẽ tải gì về và thay tệp nào, nhưng không thay đổi gì cả.

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

Chạy lại script cài đặt cũng cập nhật bản ccam trong `~/.local/bin`. Nếu bạn biên dịch ccam bằng `go install` từ một thẻ phát hành, bạn có thể chạy `ccam update` hoặc chạy lại đúng lệnh `go install` đó.

**Windows.** `ccam update` tải tệp `.zip` dành cho Windows. Windows không cho thay một chương trình đang chạy, nên ccam đổi tên tệp thực thi cũ thành `ccam.exe.old` và lần cập nhật sau sẽ xóa tệp này; nếu vẫn còn phiên đang chạy từ một `ccam.exe.old` trước đó, tên mới là `ccam.exe.old-<time>`. Ngay sau đó, ccam làm mới các lệnh tắt là liên kết cứng (hard link). Chạy lại `install.ps1` cũng hoạt động như vậy, kể cả khi một phiên Claude Code vẫn đang chạy từ tệp thực thi cũ, và script in `OK 2 shortcuts now run the new ccam` khi làm mới các lệnh tắt là liên kết cứng.

**Homebrew.** Với bản ccam do Homebrew cài, `ccam update` để Homebrew lo việc cập nhật. Hãy cập nhật bằng:

```sh
brew upgrade ccam
```

**Gói Debian và Ubuntu.** `ccam update` không thay tệp `/usr/bin/ccam` do apt cài, mà in ra các bước sau. Tải `ccam_<version>_linux_amd64.deb` mới từ [trang phát hành](https://github.com/jhyunwoo/ccam/releases) rồi cài đè lên bản cũ:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## Gỡ cài đặt

`ccam uninstall` gỡ ccam cùng mọi thứ ccam đã tạo. Trước khi làm, lệnh này liệt kê những gì sẽ bị xóa và hỏi bạn:

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall` chỉ hiện danh sách đó và không xóa gì. Khi chạy không có tùy chọn này, `ccam uninstall` làm những việc sau:

- ccam xóa mọi tài khoản giống như `ccam remove`. Với tài khoản nằm trong các thư mục của ccam, ccam đăng xuất trước rồi xóa luôn thư mục, gồm cả lịch sử hội thoại và cài đặt.
- Thư mục `~/.claude` mà bạn đã [nhập](/docs/commands) vẫn ở nguyên chỗ để lệnh `claude` thông thường tiếp tục dùng. Nếu thư mục này thuộc một nhóm, thư mục nhận lại bản sao của mọi thứ từng dùng chung. Dòng trạng thái của ccam trong `settings.json` của thư mục nhường chỗ lại cho dòng trạng thái mà ccam đã bọc, nếu có. Nếu thư mục có plugin ccam, ccam in ra lệnh `/plugin uninstall` để bạn chạy trong Claude Code.
- ccam xóa các lệnh tắt, `~/.config/ccam`, `~/.local/share/ccam` (cùng thùng rác của ccam) và `~/.local/state/ccam`, sau cùng là chính lệnh `ccam`.

ccam từ chối gỡ khi còn tài khoản đang chạy; hãy thoát các phiên Claude Code của tài khoản đó trước. ccam để nguyên tệp `/usr/bin/ccam` do apt cài; hãy gỡ tệp này sau bằng `sudo apt remove ccam`. Bản do Homebrew cài cũng được để nguyên: `brew uninstall ccam`. Trên Windows, chương trình đang chạy không thể tự xóa chính mình, nên `ccam uninstall` kết thúc bằng cách in ra lệnh `Remove-Item` cho `ccam.exe`.
