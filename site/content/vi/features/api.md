---
title: "Tài khoản API key"
description: "ccam add --api thêm tài khoản API key cho API của Anthropic hoặc một gateway; key được đọc lúc khởi động từ một biến hoặc một lệnh, không bao giờ được lưu."
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

Tài khoản API key khởi động Claude Code bằng một API key thay vì thông tin đăng nhập của gói đăng ký Claude. Key có thể dùng cho API của Anthropic hoặc cho bất kỳ endpoint nào dùng cùng định dạng Messages, chẳng hạn gateway LiteLLM hay OpenRouter. ccam không lưu key. Mỗi lần tài khoản khởi động, ccam đọc key từ một biến môi trường hoặc từ một lệnh, chẳng hạn trình quản lý mật khẩu, và chỉ giao key cho đúng tiến trình Claude Code đó.

## Cách dùng

```sh
ccam add api --api --key-from env:ANTHROPIC_KEY_WORK
ccam add gw --api --base-url https://llm.example.com --auth bearer \
  --model claude-sonnet-5-5 --key-from 'command:pass show llm/gateway-key'
ccam add mac --api --key-from 'command:security find-generic-password -s anthropic-api -w'
ccam gw -p "summarise the open issues"
ccam list
```

```console
$ ccam list
   #  Name      Shortcut  Email                   Groups   Last used
*  1  personal  -         me@example.com          default  2h ago
   2  gw        -         (API: llm.example.com)  default  -
```

Tài khoản API key tham gia nhóm như mọi tài khoản khác (mặc định là nhóm `default`, nhóm dùng chung cài đặt, `CLAUDE.md`, tiện ích mở rộng và máy chủ MCP), và dùng được với lệnh tắt, `ccam folder` và `ccam ext`.

## Tùy chọn

| Tùy chọn | Tác dụng | Mặc định |
| --- | --- | --- |
| `--api` | Thêm tài khoản API key thay vì đăng nhập | tắt |
| `--key-from env:NAME` | Đọc key từ biến môi trường `NAME` | |
| `--key-from command:COMMAND` | Chạy `COMMAND` (bằng `sh -c`, hoặc trên Windows như khi gõ trong `cmd /d /s /c "…"`, giữ nguyên dấu nháy) và dùng dòng đầu tiên lệnh in ra | |
| `--base-url <url>` | Endpoint (`ANTHROPIC_BASE_URL`) | API của Anthropic |
| `--auth api-key\|bearer` | Gửi key dưới dạng `ANTHROPIC_API_KEY` (`x-api-key`) hoặc `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`, dạng gateway thường cần) | `api-key` |
| `--model <model>` | Mô hình (`ANTHROPIC_MODEL`) | Mặc định của Claude Code |

Các thiết lập được lưu trong `config.toml`:

```toml
[[profile]]
name = 'gw'
slot = 2

[profile.api]
base_url = 'https://llm.example.com'
key_from = 'command:pass show llm/gateway-key'
auth = 'bearer'
model = 'claude-sonnet-5-5'
```

## Cách hoạt động

Ở mỗi lần khởi động tài khoản, sau các bước kiểm tra thông thường và trước khi Claude Code khởi động:

1. ccam đọc key: với `env:` thì từ môi trường, với `command:` thì bằng cách chạy lệnh và chờ tối đa 30 giây. Lệnh có thể hỏi mật khẩu trên terminal; đầu ra lỗi của lệnh cũng hiện trên terminal. Nếu key rỗng, ccam dừng khởi động với thông báo cho biết lẽ ra key phải lấy từ đâu.
2. ccam xóa mọi biến kế thừa từ môi trường có tác dụng chọn cách Claude Code đăng nhập hoặc nhà cung cấp mà Claude Code dùng:
   - các key và token: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`, `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`;
   - endpoint: `ANTHROPIC_BASE_URL`, `ANTHROPIC_UNIX_SOCKET`, `ANTHROPIC_MODEL`;
   - các công tắc chọn nhà cung cấp: `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_USE_ANTHROPIC_AWS`, `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`, `CLAUDE_CODE_USE_MANTLE`, `CLAUDE_CODE_USE_GATEWAY`.

   Nhờ vậy, key bạn đặt trong shell cho việc khác không lọt vào tài khoản này, và thông tin đăng nhập của gói đăng ký không thể được ưu tiên hơn key của tài khoản.
3. ccam đặt `ANTHROPIC_BASE_URL` và `ANTHROPIC_MODEL` nếu bạn đã cấu hình, và đặt key vào `ANTHROPIC_API_KEY` hoặc `ANTHROPIC_AUTH_TOKEN`.

Tài khoản đăng nhập bằng gói đăng ký vẫn giữ môi trường kế thừa như trước. Trong phiên tương tác, Claude Code có thể hỏi một lần xem có dùng key tìm thấy trong môi trường hay không.

## Tài khoản setup-token

`claude setup-token` in ra một token dài hạn cho gói đăng ký Claude, dành cho những máy tính không đăng nhập được bằng trình duyệt. ccam có thể khởi động một tài khoản bằng token như vậy:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

Giống API key, ccam không lưu token. ccam đọc token ở mỗi lần khởi động và giao cho Claude Code đó qua biến `CLAUDE_CODE_OAUTH_TOKEN`, sau khi xóa cùng các biến kế thừa như trên.

- Endpoint mức sử dụng không trả lời với loại token này. `ccam usage` hiển thị những gì Claude Code đã báo trên dòng trạng thái hoặc khi chạm giới hạn, và `usage not known yet` cho đến lúc đó.
- Tính năng tự động chọn chỉ lấy tài khoản này khi đã biết mức sử dụng 5 giờ của nó, và chỉ với `--cross-org` hoặc `cross_org = true`, vì ccam không biết token đó thuộc gói đăng ký của ai. `auto_switch` không bao giờ chuyển phiên sang hay ra khỏi tài khoản này.

## An toàn và các trường hợp đặc biệt

- Key không bao giờ được ghi vào `config.toml`, bộ nhớ đệm hay nhật ký, và `ccam --dry-run gw` không đọc key: lần chạy thử không chạy nguồn `command:`. Thay vào đó, lần chạy thử hiện endpoint, mô hình và nơi lấy key:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  Biến kế thừa mà lần khởi động sẽ xóa hiện dưới dạng `env -u <name>` ở đầu dòng. Với nguồn `env:` có biến rỗng, lần chạy thử thất bại giống như lần khởi động thật.
- `ccam add --api` kiểm tra nguồn `env:` ngay lập tức và cảnh báo nếu biến rỗng; nguồn `command:` thì chỉ được chạy khi khởi động.
- `ccam login` và `ccam logout` từ chối tài khoản API key, vì tài khoản này không có thông tin đăng nhập. `ccam doctor` hiện endpoint và nguồn key của tài khoản, và cảnh báo khi biến `env:` rỗng.
- `ccam usage` hiện `no limits (API)` cho tài khoản này. `ccam next --auto`, `--fallback` và `ccam pick` chỉ chọn trong các tài khoản dùng gói đăng ký, vì API key không có giới hạn 5 giờ hay giới hạn hàng tuần để so sánh.
- `settings.json` dùng chung mà có khối `env` hoặc `apiKeyHelper` sẽ áp dụng cho mọi tài khoản trong nhóm, kể cả tài khoản API key. Hãy để thiết lập nhà cung cấp ngoài phần cài đặt dùng chung, hoặc đưa tài khoản API key vào một nhóm không có `settings`.
- Key hoặc token luôn ở lại với tài khoản của nó: khi bạn khởi động một tài khoản khác từ bên trong phiên của tài khoản này, ccam không chuyển key hay token đó sang.

## Liên quan

- [Thêm tài khoản](/features/accounts)
- [Đổi tài khoản](/features/launch)
- [Tham chiếu lệnh](/docs/commands)
