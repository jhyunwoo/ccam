---
title: "جابه‌جایی بین حساب‌ها"
description: "Claude Code را با هر حسابی اجرا کنید: با ccam <name>، شماره حساب، میان‌بری مثل ccwork یا داشبورد. آرگومان‌ها بدون تغییر به claude می‌رسند."
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

برای جابه‌جایی بین حساب‌ها، Claude Code را با حسابی که می‌خواهید اجرا کنید: با `ccam work`، `ccam 2`، میان‌بری مثل `ccwork` یا داشبورد. هر چه بعد از نام بیاید بدون تغییر به `claude` می‌رسد؛ پس هر جا که `claude` را تایپ می‌کردید از آن استفاده کنید: در ترمینال، در اسکریپت یا با ورودی‌ای که با pipe می‌دهید. هر نشست تا پایانش روی همان حساب می‌ماند؛ برای بردن گفتگو به حساب دیگر، [ادامه کار هنگام رسیدن به سقف](/features/next) را ببینید.

## نحوه استفاده

### اجرای یک حساب

```sh
ccam work
ccam 2
ccam run work
```

`ccam work` برنامه Claude Code را با حساب `work` اجرا می‌کند و `ccam 2` با حسابی که در `ccam list` شماره ۲ دارد. `ccam run work` شکل کامل `ccam work` است؛ `ccam run` بدون نام، حساب پوشه یا حساب پیش‌فرض را اجرا می‌کند ([پایین‌تر](#without-an-account-name)). نام حساب نمی‌تواند نام یکی از فرمان‌های ccam باشد، مثل `add`، `list`، `run` یا `usage`؛ برای همین `ccam <word>` هیچ‌وقت دوپهلو نیست.

### فرستادن آرگومان به Claude Code

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

ccam آرگومان‌های بعد از نام حساب را نمی‌خواند و آن‌ها را به همان ترتیب به `claude` می‌دهد؛ پس `ccam work --resume` فرمان `claude --resume` را با حساب `work` اجرا می‌کند و `ccam work --help` راهنمای Claude Code را نشان می‌دهد. گذاشتن `--` بعد از نام اختیاری است. ورودی استاندارد، کد خروج و سیگنال‌ها همان رفتار `claude` را دارند؛ پس می‌توانید ورودی را با pipe بدهید و فرمان را از اسکریپت اجرا کنید.

ccam گزینه‌های خودش را فقط پیش از نام حساب می‌خواند: `--dry-run` و `--fallback` (پایین‌تر)، `--no-auto-switch` که وقتی `auto_switch` روشن است [نشست را روی حسابش نگه می‌دارد](/features/auto-switch#keep-one-session-on-its-account)، `-v` یا `--version` در جای نخستین آرگومان، که `ccam <version>` را چاپ می‌کند، و `-h` یا `--help` که راهنمای ccam را به شکل `ccam --help` یا `ccam run --help` نشان می‌دهد. بعد از نام، همه آرگومان‌ها مال Claude Code هستند، حتی `--dry-run` و `--help`.

### فرمان‌های میان‌بر

میان‌بر فرمانی مخصوص یک حساب است، مثل `ccwork` برای `work`. `ccam add` ساختن آن را پیشنهاد می‌دهد و با `ccam shortcut` می‌توانید بعداً هم میان‌بر اضافه کنید:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

از آن به بعد `ccwork --resume` همان کار `ccam work --resume` را می‌کند. تغییر نام، حذف و نکته‌های Windows در [فرمان‌های میان‌بر](/features/shortcuts) آمده است.

### داشبورد

اگر ورودی و خروجی استاندارد ترمینال باشند، `ccam` بدون آرگومان [داشبورد](/features/dashboard) را باز می‌کند؛ در غیر این صورت خروجی `ccam list` را چاپ می‌کند. روی حسابی بروید (با کلیدهای جهت‌نما یا با تایپ شماره‌اش) و `Enter` را بزنید تا اجرا شود؛ `n` حسابی را اجرا می‌کند که بیشترین ظرفیت را دارد و `o` گزینه‌های `--continue`، `--resume` یا آرگومان‌های دیگر را پیشنهاد می‌دهد. داشبورد پیش از شروع Claude Code بسته می‌شود تا ترمینال اول به حالت عادی برگردد.

### بدون نام حساب

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

اگر نخستین آرگومان با `-` شروع شود و از گزینه‌های خود ccam نباشد، ccam حساب را برایتان انتخاب می‌کند و همه آرگومان‌ها را به Claude Code می‌دهد. از حسابی استفاده می‌کند که با [`ccam folder`](/features/folder) برای پوشه فعلی تعیین شده است، وگرنه از حساب پیش‌فرض: حسابی که با `ccam use` تعیین کرده‌اید، یا اگر تعیین نکرده باشید، حسابی که کوچک‌ترین شماره را دارد ([جزئیات](/docs/account-selection#starting-without-an-account-name)).

`ccam use work` حساب `work` را پیش‌فرض می‌کند. `ccam folder work ~/code/company` حساب `work` را برای آن پوشه و همه زیرپوشه‌هایش تعیین می‌کند، حساب پیش‌فرض هر چه باشد.

### پیش‌نمایش اجرا

```sh
ccam --dry-run work -p "fix the tests"
```

`--dry-run` فرمانی را که ccam اجرا می‌کرد چاپ می‌کند و بدون اجرای Claude Code بیرون می‌آید. به شکل‌های `ccam --dry-run work`، `ccam run --dry-run work` و `ccam --dry-run` (برای حساب پوشه یا حساب پیش‌فرض) کار می‌کند و ترتیب `--dry-run` و `--fallback` اهمیتی ندارد.

اجرای آزمایشی یک خط چاپ می‌کند که می‌توانید آن را در شل، یا در Windows در PowerShell، بچسبانید. این خط با تغییراتی شروع می‌شود که اجرا در محیط می‌دهد: همیشه `CLAUDE_CONFIG_DIR` و `CCAM_PROFILE`، `env -u <name>` برای متغیری که حذف می‌شود (مثل `CCAM_RELAY` به‌ارث‌رسیده)، و برای [حساب کلید API](/features/api)، نقطه پایانی، مدل و منبع کلید (`ANTHROPIC_API_KEY="$WORK_KEY"`)، اما هرگز خود کلید:

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

خط PowerShell متغیرها را بعد از اجرا به حالت قبل برمی‌گرداند، همان کاری که `VAR=x cmd` در شل می‌کند، و خط فرمان Claude Code را با `Start-Process` به آن می‌دهد؛ پس Windows PowerShell 5.1 و PowerShell 7 آن را یکسان اجرا می‌کنند. اگر اجرا متغیری را با مقدار خالی تنظیم کند، یک خط `#` زیر آن توضیح می‌دهد که PowerShell پیش از 7.5 چنین متغیری را به‌جای خالی گذاشتن حذف می‌کند. برای `claude.cmd` که npm نصب کرده است، این خط همان فرمان `cmd.exe` را اجرا می‌کند که اجرای واقعی به کار می‌برد ([پایین‌تر](#safety-and-edge-cases))، و اگر اجرای واقعی آرگومانی را آنجا نپذیرد، اجرای آزمایشی هم با همان آرگومان شکست می‌خورد.

### اجرای دوباره هنگام رسیدن به سقف

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback` برای اجراهای `-p` و `--print` است. وقتی حساب به سقف مصرفش برسد، ccam همان فرمان را دوباره با حساب واردشده‌ای اجرا می‌کند که بیشترین ظرفیت را دارد و فقط خروجی اجرایی را که تا آخر پیش رفته است منتقل می‌کند ([چطور تصمیم می‌گیرد](/features/next#run-again-at-the-limit)). بدون `-p`، ccam متوقف می‌شود و شما را به `ccam next --auto --continue` ارجاع می‌دهد.

## سازوکار

اجرا با ccam حدود ۴ میلی‌ثانیه به زمان شروع Claude Code اضافه می‌کند. ccam فایل `~/.config/ccam/config.toml` را می‌خواند، حساب را پیدا می‌کند، پیوندهای میان پوشه حساب و گروه‌هایش را بررسی می‌کند، سرورهای MCP گروه را اضافه می‌کند، نشست را ثبت می‌کند و در پایان، با `CLAUDE_CONFIG_DIR` برابر با پوشه حساب و `CCAM_PROFILE` برابر با نام آن، جای خود را به `claude` می‌دهد. هیچ بخشی از ccam در حال اجرا نمی‌ماند، مگر اینکه `relay` یا [`auto_switch`](/features/auto-switch) را روشن کنید. صفحه [ccam چگونه کار می‌کند](/docs/how-it-works#starting-claude-code) همه گام‌ها را یکی‌یکی توضیح می‌دهد.

### Remote Control

`ccam work rc` (یا `ccam work remote-control`) قابلیت Remote Control در Claude Code را با حساب `work` اجرا می‌کند. نشست‌های Remote Control سرورهای MCP را فقط از `.claude.json` خود حساب می‌خوانند؛ برای همین اگر حساب سرورهای MCP را به اشتراک بگذارد، ccam پیشنهاد می‌دهد اول آن‌ها را به همان فایل کپی کند ([استفاده از Remote Control با ccam](/guides/remote-control)).

## ایمنی و موارد خاص

- اگر در شل یکی از متغیرهای `CLAUDE_CODE_OAUTH_TOKEN`، `ANTHROPIC_API_KEY` یا `ANTHROPIC_AUTH_TOKEN` تنظیم شده باشد، ممکن است Claude Code به‌جای ورود خود حساب از همان کلید یا توکن استفاده کند؛ برای همین ccam پیش از اجرا در خطای استاندارد هشدار می‌دهد (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`). ccam این متغیرها را فقط می‌خواند؛ اما [حساب کلید API](/features/api) آن‌ها را پاک می‌کند.
- نام یا شماره ناشناخته با `no account "<name>"` متوقف می‌شود و شما را به `ccam list` ارجاع می‌دهد. اگر هیچ حسابی نداشته باشید، ccam از شما می‌خواهد با `ccam add <name>` حسابی اضافه کنید.
- اگر مسیری مشترک به فایل معمولی تبدیل شده باشد یا به جای اشتباهی اشاره کند، ccam با `stopped because of share link problems:` متوقف می‌شود، مشکلات را فهرست می‌کند و از شما می‌خواهد `ccam doctor --fix` را اجرا کنید. ccam هنگام اجرای حساب داده‌ای را جابه‌جا نمی‌کند.
- اگر نشست دیگری از Claude Code که تاریخچه گفتگو را با این حساب به اشتراک می‌گذارد (عضو همان گروه) در همین پوشه در حال اجرا باشد، ccam هشدار می‌دهد که تاریخچه‌ها ممکن است در هم بیامیزند و می‌پرسد `Run anyway? [y/N]`. ccam پوشه‌ها را پس از دنبال کردن پیوندهای نمادین مقایسه می‌کند. بدون ترمینال (ورودی استاندارد از `/dev/null` هم ترمینال به شمار نمی‌آید) یا در کاری که در پس‌زمینه اجرا می‌شود، فقط هشدار را نشان می‌دهد و ادامه می‌دهد. اجرای تازه `-p` گفتگوی مخصوص خودش را شروع می‌کند و هشداری نمی‌گیرد؛ `--version`، `--help` و زیرفرمان‌هایی که گفتگویی باز نمی‌کنند، مثل `mcp`، `auth` یا `plugin`، اصلاً بررسی نمی‌شوند.
- `--dry-run` از همگام‌سازی MCP، اعلام سرور تازه، یادداشت `mcp list`، بررسی تاریخچه، نشانگر نشست، عنوان ترمینال و زمان آخرین استفاده می‌گذرد و exec نمی‌کند. با این حال پیوندهای اشتراک را بررسی می‌کند و پیوندی را که نیست، مثل یک اجرای عادی، می‌سازد.
- اگر `work` در حال اجرا باشد، `ccam work rc` به `.claude.json` دست نمی‌زند، این را اعلام می‌کند و Remote Control را بدون سرورهای گروه اجرا می‌کند؛ برای کپی کردن آن‌ها، بعد از بسته شدن نشست دوباره اجرایش کنید. با `--dry-run` پیام را چاپ می‌کند، اما نه می‌پرسد و نه کپی می‌کند.
- با `mcp_strategy = "sync"`، اگر همگام‌سازی شکست بخورد، `ccam: MCP sync failed (launching anyway): …` چاپ می‌شود و Claude Code با همان سرورهایی که از قبل داشت اجرا می‌شود.
- در Windows، `claude.cmd` که npm نصب کرده است در `cmd.exe` اجرا می‌شود و ccam مسیر کامل آن و همه آرگومان‌ها را داخل نقل‌قول می‌گذارد تا `cmd.exe` هیچ‌کدام را جزو نحو خودش (`&`، `%PATH%`) نخواند. آرگومانی را که شکست خط دارد نمی‌توان این‌طور فرستاد؛ ccam آن را نمی‌پذیرد و پیشنهاد می‌کند نسخه بومی Claude Code را نصب کنید.

## مطالب مرتبط

- [فرمان‌های میان‌بر](/features/shortcuts)
- [حساب‌ها بر اساس پوشه](/features/folder)
- [داشبورد](/features/dashboard)
- [ccam چگونه کار می‌کند](/docs/how-it-works)
- [استفاده از Remote Control با ccam](/guides/remote-control)
- [مرجع فرمان‌ها](/docs/commands)
