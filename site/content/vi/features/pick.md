---
title: "Chọn tài khoản cho script"
description: "ccam pick in tài khoản còn nhiều hạn mức nhất cho script, cho worker chạy cùng lúc nhận tài khoản khác nhau, và thoát với mã 75 khi tất cả đã hết hạn mức."
updated: 2026-12-26
order: 13
translation: machine
sourceHash: "7a4df80bbca1"
---

`ccam pick` in tên tài khoản đã đăng nhập còn nhiều hạn mức nhất, để script khởi động Claude Code bằng tài khoản đó. Khi nhiều worker khởi động cùng lúc, mỗi worker nhận một tài khoản khác nhau, miễn là còn đủ tài khoản còn hạn mức; nhờ vậy một loạt tác vụ `claude -p` được trải ra trên các tài khoản của bạn thay vì vắt kiệt một tài khoản.

## Cách dùng

### Chạy tác vụ trên tài khoản được chọn

```sh
ccam "$(ccam pick)" -p "fix the failing tests"
```

`ccam pick` chỉ in tên tài khoản, nên `ccam "$(ccam pick)"` khởi động Claude Code bằng tài khoản đó. Mã thoát: `0` kèm một tên trên đầu ra chuẩn, `75` (`EX_TEMPFAIL`) khi không tài khoản nào còn hạn mức hoặc không tài khoản nào đã đăng nhập, `1` cho các lỗi khác như cờ sai. Trong script, hãy kiểm tra mã `75`, hoặc để tác vụ chờ bằng `--wait` (xem bên dưới).

**Seat của gói Team và Enterprise.** Tính năng tự động chọn tài khoản (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, phím `n` trên bảng điều khiển, và cả [`auto_switch`](/features/auto-switch) khi bạn bật) cũng chuyển qua lại giữa các seat của cùng một tổ chức Claude Team hoặc Enterprise. Việc này có thể vi phạm điều khoản của Anthropic. Hãy đọc [Câu hỏi thường gặp](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) và xác nhận lại với tổ chức của bạn cũng như với Anthropic trước khi dựa vào tính năng này.

### Chia các tác vụ chạy song song

```sh
for task in parse lint docs; do
  ccam "$(ccam pick)" -p "do the $task task" > "$task.json" &
done; wait
```

Mỗi lần `ccam pick` ghi nhớ lựa chọn của mình trong 2 phút, và lần chọn kế tiếp bỏ qua tài khoản đó khi các tài khoản khác vẫn còn hạn mức. Vì vậy, ba tác vụ ở trên khởi động trên ba tài khoản khác nhau nếu có ba tài khoản còn hạn mức ([Cách hoạt động](#how-it-works)).

### Xem vì sao một tài khoản được chọn

```sh
ccam pick --json
```

`--json` in tài khoản, mức sử dụng 5 giờ và hàng tuần của tài khoản, nguồn của các con số và lý do tài khoản được chọn:

```console
$ ccam pick --json
{
  "name": "work",
  "slot": 2,
  "email": "dev@company.com",
  "five_hour": { "percent": 12, "resets_at": "2026-10-20T15:10:00Z", "known": true },
  "weekly": { "percent": 41, "resets_at": "2026-10-24T09:00:00Z", "known": true },
  "source": "live",
  "reason": "12% of its 5 hours used, the least"
}
```

### Thay đổi cách chọn

```sh
ccam pick --model opus
ccam pick --max-usage 80 --strategy expiring
ccam pick --strategy balance
ccam pick --cross-org
```

- `--model <model>`: tính thêm giới hạn hàng tuần của mô hình đó, chẳng hạn `opus`, để tài khoản đã dùng hết hạn mức Opus không bị chọn cho một tác vụ Opus.
- `--max-usage <1-100>`: các tài khoản có mức sử dụng dưới ngưỡng này được ưu tiên. Nếu không có tùy chọn này, ccam dùng `auto_max_usage`, hoặc 100 nếu chưa đặt.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom` lấy tài khoản có mức sử dụng hàng tuần thấp nhất trong số các tài khoản có mức sử dụng 5 giờ cách mức thấp nhất không quá 3 điểm, `expiring` lấy tài khoản có giới hạn 5 giờ đặt lại sớm nhất, `expiring-weekly` lấy tài khoản có giới hạn hàng tuần đặt lại sớm nhất, còn `balance` lấy tài khoản còn nhiều hạn mức hàng tuần nhất tính trên mỗi ngày, ưu tiên tài khoản có ít phiên đang chạy hơn. Nếu không có tùy chọn này, ccam dùng `auto_strategy`, hoặc `headroom` nếu chưa đặt.
- `--cross-org`: chọn cả tài khoản thuộc tổ chức khác. Nếu không có tùy chọn này, `cross_org` quyết định, và thiết lập này mặc định tắt.

`ccam --dry-run pick` chọn theo cùng cách nhưng không ghi lại lựa chọn, nên lần chọn kế tiếp có thể chọn lại đúng tài khoản đó.

### Khi không tài khoản nào còn hạn mức

```sh
ccam pick --wait=2h
ccam --fallback "$(ccam pick)" -p "…"
```

`--wait` chờ đến khi tài khoản đầu tiên được đặt lại thay vì thoát với mã 75, tối đa 5 giờ hoặc theo thời gian bạn chỉ định. Giá trị phải viết sau dấu `=`: `--wait 30m` bị từ chối kèm gợi ý `--wait takes its value after '=': --wait=30m`.

Nếu tài khoản chạm giới hạn giữa chừng, `--fallback` đặt trước tên tài khoản sẽ chạy lại tác vụ bằng một tài khoản khác ([Chạy lại khi chạm giới hạn](/features/next#run-again-at-the-limit)).

## Cách hoạt động

1. ccam liệt kê các tài khoản đã đăng nhập (tài khoản API key và tài khoản đăng nhập bằng Console không có giới hạn nên bị loại) thuộc tổ chức của tài khoản mà thư mục này sẽ khởi động (xem [tổ chức](/docs/account-selection#staying-in-one-organization)); thư mục nào đăng nhập vào cùng tài khoản Claude với tài khoản đó cũng bị loại.
2. ccam lấy một khóa (`~/.local/state/ccam/picks.lock`), để các lần chọn chạy cùng lúc diễn ra lần lượt.
3. ccam tra cứu mức sử dụng của mọi tài khoản cùng lúc, giống như `ccam usage`, với bộ nhớ đệm 60 giây. Giới hạn nào Claude Code đã báo là đầy thì được tính là 100% cho đến khi đặt lại ([bản ghi giới hạn](/features/usage#the-limit-record)), nên tài khoản vừa chạm giới hạn bị loại ra dù số liệu đã lưu vẫn cho thấy còn hạn mức.
4. Các tài khoản vừa được chọn trong 2 phút gần nhất, qua `ccam pick`, `ccam agent` hoặc do [`auto_switch`](/features/auto-switch) chuyển một phiên sang (`~/.local/state/ccam/picks/<name>`; lần chọn có dấu thời gian ở tương lai không được tính), bị loại ra trước, rồi [quy tắc chọn](/docs/account-selection#choosing-by-usage) của `ccam next --auto` chọn trong số còn lại: ưu tiên tài khoản dưới `auto_max_usage`, theo chiến lược, và không bao giờ chọn tài khoản ở 100%. Nếu bước này bỏ qua tài khoản mà các quy tắc lẽ ra đã chọn, trường `reason` của `--json` cho biết: `30% of its 5 hours used; work was picked a moment ago`.
5. Nếu mọi tài khoản còn hạn mức đều vừa được chọn, các worker tiếp theo được đưa đến nơi còn nhiều hạn mức nhất cho mỗi worker: ccam lấy phần hạn mức còn lại của tài khoản (tính đến `auto_max_usage`) chia cho số worker được đưa đến đó trong 2 phút gần nhất, kể cả worker mới. Với 80, 80 và 40 điểm hạn mức còn lại, mười worker được chia thành 4, 4 và 2.
6. ccam ghi lại lựa chọn và nhả khóa, rồi in tên tài khoản.

Thời hạn 2 phút này quan trọng vì mức sử dụng của một tác vụ mới phải một lúc sau mới hiện trong các con số: nếu không có thời hạn này, năm worker khởi động cùng lúc đều sẽ thấy cùng một tài khoản là tài khoản còn nhiều hạn mức nhất.

## An toàn và các trường hợp đặc biệt

- `ccam pick` chỉ đọc mức sử dụng và ghi thời điểm chọn; lệnh này không bao giờ gia hạn hay đọc token ngoài những gì `ccam usage` vẫn làm.
- ccam không giữ chỗ tài khoản đã chọn. Sau 2 phút, hai script vẫn có thể khởi động trên cùng một tài khoản; hãy dùng `--fallback` để chạy tiếp khi tài khoản đó chạm giới hạn.
- Chờ bằng `--wait` không giữ khóa, nên trong lúc đó các lần chọn khác vẫn diễn ra.
- `ccam pick` không đơn giản trả về tài khoản đã gán cho thư mục bằng [`ccam folder`](/features/folder): lệnh này chọn theo mức sử dụng, và chỉ dùng tài khoản của thư mục để biết cần ở lại trong tổ chức nào.

## Liên quan

- [Cách ccam chọn tài khoản](/docs/account-selection)
- [Chạy lại khi chạm giới hạn](/features/next#run-again-at-the-limit)
- [Subagent trên các tài khoản khác](/features/agent)
- [Mức sử dụng của mọi tài khoản](/features/usage)
- [Tài khoản API key](/features/api)
