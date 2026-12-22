---
title: "Skill và plugin"
metaTitle: "Skill và plugin ccam cho Claude Code"
description: "Cài các plugin Claude Code của ccam và xem từng skill, lệnh làm gì, khi nào nên dùng, cần nói gì với Claude để bắt đầu."
updated: 2026-12-22
order: 7
translation: machine
sourceHash: "834faec1b4ae"
---

`ccam` là lệnh bạn gõ trong terminal. Các plugin của ccam đưa lệnh này vào Claude Code, để bạn hỏi bằng lời thường: "tài khoản nào còn hạn mức?", "dùng các tài khoản khác của tôi cho việc này", "sao skill này không có ở đây?" Claude sẽ chạy đúng lệnh `ccam` thay bạn.

Có ba plugin. Hầu hết mọi người chỉ cần plugin đầu tiên.

| Plugin | Dùng để làm gì | Plugin thêm gì |
| --- | --- | --- |
| `ccam` | Làm việc với các tài khoản ngay trong Claude Code | skill `ccam`, `/ccam:usage`, `/ccam:switch`, `/ccam:ext`, `/ccam:agent-driven-development` và thông báo khi chạm giới hạn sử dụng |
| `ccam-agents` | Theo dõi các agent đang làm việc cho phiên của bạn | một pane cạnh cuộc hội thoại, `/ccam-agents` |
| `ccam-herdr` | Dùng ccam trong herdr hoặc ứng dụng Herdr | tên tài khoản trên thanh bên của herdr và trên các terminal của ứng dụng Herdr, cuộc hội thoại quay lại sau khi khởi động lại |

Skill là một bộ chỉ dẫn mà Claude đọc khi yêu cầu của bạn khớp với skill đó, nên bạn không cần nhớ tên skill. Lệnh bắt đầu bằng `/` thì bạn tự gõ. Claude cũng có thể tự chạy `/ccam:usage`, `/ccam:ext` và `/ccam:agent-driven-development` khi yêu cầu của bạn phù hợp. `/ccam:switch` chỉ chạy khi chính bạn gõ.

## Tôi cần cái nào?

| Bạn muốn | Dùng |
| --- | --- |
| xem tài khoản nào còn hạn mức | [`/ccam:usage`](#ccam-usage-see-every-account-s-usage), hoặc hỏi Claude |
| làm tiếp cuộc hội thoại này trên tài khoản khác | [`/ccam:switch`](#ccam-switch-continue-on-another-account) |
| để các tài khoản khác của bạn làm từng phần của một tác vụ lớn | [skill `ccam`](#the-ccam-skill-ask-in-plain-words): "dùng các tài khoản khác của tôi cho việc này" |
| chạy một kế hoạch đã viết, có review sau mỗi tác vụ | [`/ccam:agent-driven-development`](#ccam-agent-driven-development-carry-out-a-plan) |
| tìm lý do một skill hoặc máy chủ MCP bị thiếu ở một tài khoản | [`/ccam:ext`](#ccam-ext-find-out-what-is-missing) |
| xem agent nào đang chạy, bằng tài khoản nào | [`ccam-agents`](#the-ccam-agents-plugin-watch-the-agents) |
| phân biệt các tài khoản trong herdr hoặc ứng dụng Herdr | [`ccam-herdr`](#the-ccam-herdr-plugin-names-and-restores) |

## Cài các plugin

Bạn cần cài ccam trước ([Cài đặt ccam](/docs/install)), và `ccam` phải nằm trong `PATH` mà Claude Code thấy được. Các lệnh dưới đây cần Claude Code 2.1.292 trở lên; `claude update` lấy phiên bản mới nhất.

### 1. Cài đặt

Khởi động Claude Code bằng ccam, chẳng hạn `ccam work`, rồi gõ dòng này ở prompt của Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Chỉ cài hai plugin còn lại nếu bạn muốn:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

```text
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Bạn cũng có thể cài từ shell. ccam chuyển mọi thứ sau tên tài khoản cho Claude Code:

```sh
ccam work plugin install ccam --marketplace jhyunwoo/ccam
```

Phiên đã mở sẵn có thể chưa nạp plugin cho đến khi bạn khởi động lại phiên đó.

### 2. Kiểm tra tài khoản nào đã có plugin

Mọi tài khoản dùng chung tiện ích mở rộng và `settings.json` qua một nhóm, như nhóm `default`, đều nạp plugin mà bạn chỉ cài một lần. `ccam ext` cho biết tài khoản nào có plugin:

```console
$ ccam ext
Plugins
             personal  work     side
  ccam@ccam  default   default  -
```

`default` nghĩa là tài khoản nhận plugin từ nhóm đó, còn `account` nghĩa là tài khoản có plugin trong thư mục riêng. `-` nghĩa là tài khoản chưa có plugin: hãy khởi động tài khoản đó (`ccam side`) và cài plugin ở đó nữa. `(off)` nghĩa là plugin đã cài nhưng đang tắt; hãy bật lại bằng `/plugin` trong một phiên của tài khoản đó.

### 3. Cập nhật hoặc gỡ

Để lấy phiên bản mới, gõ `/plugin`, mở plugin trên thẻ **Installed** rồi chọn **Update now**, hoặc chạy lệnh này trong shell:

```sh
ccam work plugin update ccam@ccam
```

Các plugin nằm cùng kho mã với ccam, và một skill mới có thể dùng một tùy chọn mới của ccam, nên hãy chạy cả `ccam update`.

Để gỡ plugin, gõ dòng này trong một phiên. Để tắt tạm, dùng thẻ **Installed**.

```text
/plugin uninstall ccam@ccam
```

Hãy khởi động lại phiên sau khi cập nhật. Các tài khoản dùng chung plugin qua nhóm cũng dùng chung những thay đổi này: những gì bạn cập nhật, tắt hoặc gỡ ở một tài khoản sẽ thay đổi ở tất cả.

## Skill ccam: hỏi bằng lời thường

Đây là skill bạn sẽ dùng nhiều nhất, và bạn không cần gọi nó. Claude đọc skill này khi bạn nói về tài khoản, giới hạn sử dụng hoặc việc chạy song song. Skill dạy Claude lệnh `ccam` nào trả lời câu hỏi của bạn, và lệnh nào Claude phải để bạn tự chạy.

**Dùng khi**

- bạn sắp bắt đầu một việc lớn và muốn biết tài khoản nào còn hạn mức cho việc đó;
- một tác vụ lớn đến mức dùng hết giới hạn 5 giờ của tài khoản này;
- bạn có nhiều việc độc lập, chẳng hạn sửa test ở ba package;
- bạn muốn một agent chưa thấy cuộc hội thoại của bạn cho ý kiến thứ hai về một thay đổi;
- một skill hoặc máy chủ MCP chạy được ở tài khoản này nhưng không chạy ở tài khoản khác.

**Nên nói**

```text
Which of my accounts has the most room right now?
```

```text
Use my other accounts for this: review internal/api, internal/db and internal/web
separately, then give me one list of problems.
```

```text
Have an agent on another account review my uncommitted changes. It should only read.
```

Với yêu cầu thứ hai và thứ ba, Claude khởi động agent bằng [`ccam agent`](/features/agent). Mỗi agent chạy bằng một tài khoản khác của bạn, trong cùng thư mục và cùng chế độ quyền với phiên của bạn, và mức sử dụng của agent tính vào tài khoản đó. Claude chờ câu trả lời của các agent rồi tổng hợp lại.

**Trước khi giao việc**

- **Cho phép agent thay đổi tệp.** Agent không thể hỏi bạn xin quyền. Ở chế độ quyền mặc định, agent đọc được nhưng không được sửa tệp hay chạy test. Nếu cần, hãy chuyển phiên của bạn sang `acceptEdits` hoặc `auto` trước bằng cách nhấn Shift+Tab. Ở `acceptEdits`, agent chỉ chạy những lệnh mà quy tắc `permissions.allow` của bạn cho phép.
- **Biết tài khoản nào giúp được.** ccam chỉ dùng tài khoản cùng loại: từ một seat Team hoặc Enterprise thì dùng các seat khác của cùng tổ chức; từ gói cá nhân thì dùng các gói cá nhân khác của bạn. Tài khoản API key không được dùng.
- **Xem điều khoản.** Chạy việc trên một seat khác có thể vi phạm điều khoản của Anthropic. Hãy đọc [câu hỏi thường gặp](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) trước.

Để Claude tự làm vậy mà không cần bạn nhắc mỗi lần, hãy viết vào `CLAUDE.md` của bạn:

```markdown
For big tasks, hand independent parts to my other accounts with `ccam agent`.
```

**Cần biết**

- Agent không thấy cuộc hội thoại của bạn. Claude viết cho agent một tác vụ tự đứng được, nên bạn nói càng rõ muốn gì thì kết quả càng tốt.
- Các agent cùng sửa một tệp cùng lúc sẽ ghi đè lên nhau. Hãy yêu cầu những phần không chồng lên nhau.
- Trong herdr và ứng dụng Herdr, mỗi agent mở trong một pane hoặc terminal riêng. Ở đó bạn trả lời được các câu hỏi về quyền của agent, và agent cũng có thể chạy bằng chính tài khoản bạn đang dùng.
- Giao việc tốn thêm thời gian và mức sử dụng riêng. Với tác vụ nhỏ, hãy để Claude tự làm.
- Skill bảo Claude gợi ý các lệnh đăng nhập hoặc di chuyển tệp, như `ccam add`, `ccam login` hay `ccam migrate`, thay vì tự chạy. Skill cũng dặn Claude không bao giờ bật [tự động đổi tài khoản](/features/auto-switch) thay bạn.

## /ccam:usage: xem mức sử dụng của mọi tài khoản

Claude tra cứu mức sử dụng 5 giờ và hàng tuần của mọi tài khoản, rồi cho bạn biết trong một hai câu: tài khoản nào còn nhiều hạn mức nhất, tài khoản nào gần chạm giới hạn và khi nào giới hạn đó đặt lại.

**Dùng khi** bạn muốn kiểm tra nhanh mà không rời cuộc hội thoại: trước một tác vụ dài, trước khi giao việc cho các tài khoản khác, hoặc khi các câu trả lời bắt đầu nhắc đến giới hạn.

```text
/ccam:usage
```

**Cần biết**

- Muốn xem bảng đầy đủ, gõ `! ccam usage` ở prompt của Claude Code hoặc chạy `ccam usage` trong shell. Cách này cũng dùng được khi đã chạm giới hạn, lúc Claude không còn viết được bản tóm tắt.
- Muốn lúc nào cũng thấy các con số, hãy đưa chúng lên [dòng trạng thái](/features/usage#usage-in-the-status-line).

## /ccam:switch: tiếp tục trên tài khoản khác

Chuyển cuộc hội thoại này sang tài khoản khác. Bạn làm tiếp từ chỗ đã dừng, với toàn bộ cuộc hội thoại.

**Dùng khi**

- tài khoản này đã chạm giới hạn hoặc sắp chạm, và bạn không muốn chờ đến lần đặt lại;
- bạn bắt đầu một cuộc hội thoại bằng nhầm tài khoản và muốn làm tiếp bằng tài khoản đúng. Bản gốc vẫn nằm ở tài khoản đầu tiên, trừ khi hai tài khoản dùng chung lịch sử.

```text
/ccam:switch
/ccam:switch side
```

Sau đó gõ `/exit` và chạy lệnh này trong cùng thư mục:

```sh
ccam next --continue
```

Nếu bạn không nêu tài khoản nào, ccam lấy tài khoản kế tiếp theo thứ tự, kể cả khi tài khoản đó gần đầy. Muốn chuyển sang tài khoản còn nhiều hạn mức nhất, hãy chạy lệnh này:

```sh
ccam next --auto --continue
```

**Cần biết**

- Lệnh này dùng được cả khi đã chạm giới hạn, vì lệnh kết thúc lượt trước khi gửi bất cứ thứ gì tới Claude.
- Chỉ bạn chạy được lệnh này. Claude không thể tự đổi tài khoản bằng lệnh này.
- Nếu tài khoản bạn nêu nằm ngoài tổ chức của cuộc hội thoại này, chẳng hạn một gói cá nhân khi bạn đang làm việc trên một seat Team, ccam sẽ hỏi lại trước khi chuyển.
- Với `relay = true` trong `config.toml`, ccam tự làm `/exit` và lệnh thứ hai thay bạn trên Linux và macOS ([Relay](/features/next#relay)).
- Với cuộc hội thoại rất dài, `ccam next --continue --brief` bắt đầu một cuộc hội thoại mới từ bản tóm tắt, tốn ít mức sử dụng của tài khoản kia hơn nhiều.

Plugin cũng báo cho bạn khi một phiên dừng ở giới hạn, bằng thông báo trên màn hình ở những terminal hỗ trợ. Xem [Tiếp tục khi chạm giới hạn](/features/next#inside-claude-code).

## /ccam:ext: tìm xem thiếu gì

Claude kiểm tra mỗi tài khoản nạp những skill, lệnh, plugin, máy chủ MCP và hook nào, và từng thứ đến từ đâu. Sau đó Claude cho bạn biết cái gì đang hỏng và lệnh nào sửa được.

**Dùng khi**

- một skill, lệnh hoặc máy chủ MCP chạy được ở tài khoản này nhưng không chạy ở tài khoản khác;
- bạn vừa cài một thứ và muốn biết tài khoản nào đã nhận được;
- một máy chủ MCP yêu cầu bạn đăng nhập lại ở một tài khoản.

```text
/ccam:ext
```

**Cần biết**

- Lệnh này chỉ xem. Muốn xem danh sách đầy đủ, chạy `ccam ext` trong shell. Để sửa các liên kết hỏng, chạy `ccam doctor --fix`; để dùng chung một máy chủ mà một tài khoản tự thêm, chạy `ccam mcp import <account> <server>`.
- [Tiện ích mở rộng theo từng tài khoản](/features/ext) giải thích từng cột và từng vấn đề mà lệnh có thể báo.

## /ccam:agent-driven-development: chạy một kế hoạch

Chạy một kế hoạch triển khai đã viết, từng tác vụ một, bằng các tài khoản khác của bạn. Với mỗi tác vụ, một agent viết code, test và commit, còn một agent khác review. Vấn đề quan trọng được sửa và review lại trước khi sang tác vụ kế tiếp, tối đa năm vòng. Vấn đề nhỏ, và những vấn đề còn lại sau đó, được ghi lại cho phần cuối, khi thêm một agent review toàn bộ branch.

**Dùng khi**

- bạn có một kế hoạch gồm nhiều tác vụ không phụ thuộc chặt vào nhau;
- công việc quá dài so với giới hạn của một tài khoản;
- bạn muốn mọi bước đều do một agent khác với agent đã viết code review.

**Dùng cách khác khi** chưa có kế hoạch (hãy nhờ Claude viết trước), thay đổi nhỏ, hoặc các tác vụ rối đến mức phải làm một lượt. Review sau mỗi tác vụ tốn nhiều mức sử dụng hơn làm tất cả trong một cuộc hội thoại.

**Cách dùng**

1. Có sẵn kế hoạch trong một tệp, trong một git repository đã có ít nhất một commit. Mỗi tác vụ cần một đề mục như `## Task 1: Add the parser`, với chữ `Task` bằng tiếng Anh. Bạn có thể nhờ Claude viết: `Write an implementation plan to docs/plan.md, with a heading "## Task N: …" for each task.`
2. Đọc kế hoạch và sửa lại. Sau đó Claude làm hết kế hoạch mà không hỏi ở từng bước.
3. Đặt chế độ quyền thành `acceptEdits`, `auto` hoặc `bypassPermissions` bằng cách nhấn Shift+Tab. Agent nhận cùng chế độ với phiên của bạn, và ở chế độ mặc định agent không được sửa tệp. Ở `acceptEdits`, các tài khoản còn cần quy tắc `permissions.allow` cho lệnh test và commit của bạn.
4. Khởi động:

```text
/ccam:agent-driven-development docs/plan.md
```

**Cần biết**

- Skill làm việc trong một git worktree riêng hoặc trên một branch, không phải `main`, trừ khi bạn đồng ý.
- Skill dừng lại và hỏi trước mọi việc không thể hoàn tác, liên quan đến bảo mật hoặc vượt ra ngoài branch của nó, như merge hay push lên branch dùng chung, và cả khi kế hoạch quá mơ hồ để làm theo. Mọi việc còn lại skill tự quyết. Cuối cùng skill liệt kê các quyết định đó và hỏi bạn muốn làm gì với branch.
- Tiến độ được lưu trong `.ccam/add/` trong repository của bạn, và git bỏ qua thư mục này. Để làm tiếp sau khi nghỉ, hãy gõ lại cùng lệnh trong cùng thư mục.
- Các tài khoản giúp được giống như với [skill `ccam`](#the-ccam-skill-ask-in-plain-words), và áp dụng cùng điều khoản.
- Khi không tài khoản nào khác còn hạn mức, subagent của chính phiên làm bước đó.
- Skill được phỏng theo một skill của plugin superpowers (subagent-driven development). Bạn không cần plugin đó.

## Plugin ccam-agents: theo dõi các agent

Mở một pane cạnh cuộc hội thoại, cho thấy các agent đang làm việc cho phiên này dưới dạng một cây: các agent trên những tài khoản khác của bạn, kèm tài khoản mà mỗi agent chạy, và các subagent của chính Claude Code. Mỗi dòng có trạng thái, thời gian đã chạy và tác vụ. Dòng trạng thái cho biết đang có bao nhiêu agent chạy.

**Dùng khi** bạn giao việc cho nhiều agent cùng lúc, hoặc chạy một kế hoạch, và muốn xem chuyện gì đang diễn ra mà không phải hỏi Claude.

```text
/ccam-agents
```

**Cần biết**

- Pane tự mở ở agent đầu tiên khi terminal rộng ít nhất 144 cột. Lệnh này mở pane ở mọi độ rộng.
- Plugin cần một phiên bản Claude Code hỗ trợ mod. Nếu không, `ccam agent --list` in ra các agent đã chạy trên những tài khoản khác của bạn.
- [Agents pane](/docs/install#agents-pane) giải thích các ký hiệu.

## Plugin ccam-herdr: tên tài khoản và khôi phục

Dành cho người chạy nhiều phiên song song trong herdr hoặc ứng dụng Herdr. Thanh bên của herdr cho thấy mỗi phiên chạy bằng tài khoản nào. Ứng dụng Herdr giữ tài khoản dưới dạng nhãn của terminal, mà `hc get $HC_TERMINAL_ID` in ra; thanh bên của ứng dụng không hiện nhãn này. Sau khi khởi động lại, phiên đã xong ít nhất một lượt quay lại với cùng tài khoản, trong cùng cuộc hội thoại (không áp dụng cho ứng dụng Herdr trên Windows).

**Dùng khi** bạn mở nhiều tài khoản cùng lúc trong herdr hoặc ứng dụng Herdr. Ngoài hai chương trình đó, plugin không làm gì.

Không có lệnh nào để gõ: plugin hoạt động từ phiên tiếp theo bạn khởi động bằng `ccam <name>`. [Dùng herdr và ứng dụng Herdr với ccam](/guides/herdr) nêu các phiên bản cần thiết và cách kiểm tra plugin đã chạy.

## Dùng kết hợp

**Trước một tác vụ lớn.** Gõ `/ccam:usage`. Nếu tài khoản này gần đầy, hãy bắt đầu việc ở tài khoản khác (`ccam side`), hoặc nhờ Claude chia việc cho các tài khoản khác của bạn.

**Chạm giới hạn giữa chừng.** Gõ `/ccam:switch`, rồi `/exit`, rồi chạy `ccam next --auto --continue`. Nếu muốn ccam làm hết những việc này thay bạn, hãy đọc về [tự động đổi tài khoản](/features/auto-switch) trước, kể cả điều khoản của Anthropic nói gì.

**Một tính năng làm cả ngày.** Nhờ Claude viết kế hoạch, đọc kế hoạch, rồi chạy `/ccam:agent-driven-development`. Khi đã cài `ccam-agents`, bạn theo dõi tiến độ ngay trong pane.

**Một máy chủ MCP mới mà chỉ một tài khoản có.** Gõ `/ccam:ext`, rồi chạy lệnh Claude gợi ý.

## Khi skill không phản ứng

1. Gõ `/` và tìm `ccam:` trong danh sách. Nếu không có gì, plugin chưa được nạp: chạy `ccam ext` trong shell và xem phần `Plugins`.
2. Khởi động lại phiên. Plugin cài hoặc cập nhật khi phiên đang mở có thể chưa được nạp.
3. Gõ `! ccam version` ở prompt của Claude Code. Nếu không tìm thấy lệnh, hãy thêm thư mục của ccam vào `PATH` ([Cài đặt ccam](/docs/install)) và khởi động lại Claude Code.
4. Nếu Claude tự làm trong khi bạn muốn các tài khoản khác làm, hãy nói rõ bằng tên: "dùng `ccam agent`". Bạn cũng có thể gõ `/ccam:ccam` để Claude đọc skill.
5. Chạy `ccam doctor`. Lệnh này tìm các liên kết, thông tin đăng nhập và đường dẫn plugin bị hỏng.
