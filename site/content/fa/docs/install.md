---
title: "نصب ccam"
metaTitle: "نصب ccam روی Linux، macOS و Windows"
description: "ccam را روی Linux، macOS یا Windows با یک فرمان، Homebrew، فایل .deb یا go install نصب و با ccam update به‌روز کنید. پیش از آن Claude Code را نصب کنید."
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

ccam خودش Claude Code را برایتان اجرا می‌کند؛ پس اول [Claude Code](https://docs.claude.com/en/docs/claude-code/overview) را نصب کنید و مطمئن شوید `claude --version` کار می‌کند.

در Linux یا macOS این فرمان را در ترمینال اجرا کنید:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

اسکریپت نسخه مخصوص سیستم شما را دانلود می‌کند، checksum SHA-256 آن را بررسی می‌کند و `ccam` را در `~/.local/bin` می‌گذارد. ccam فرمان‌های میان‌بری را هم که بعداً انتخاب می‌کنید، مثل `ccwork`، در همین پوشه می‌سازد. اگر این پوشه در `PATH` شما نباشد، اسکریپت خطی را چاپ می‌کند که باید به `~/.bashrc` یا `~/.zshrc` اضافه کنید.

در Windows این فرمان را در PowerShell اجرا کنید:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

این فرمان `ccam_windows_<arch>.zip` را دانلود می‌کند، checksum SHA-256 آن را بررسی می‌کند و `ccam.exe` را در `%USERPROFILE%\.local\bin` می‌گذارد؛ همان پوشه‌ای که نصب‌کننده Claude Code فایل `claude.exe` را در آن قرار می‌دهد. اگر این پوشه هنوز در `PATH` کاربری شما نباشد، اسکریپت آن را اضافه می‌کند و به ورودی‌هایی مثل `%USERPROFILE%\bin` دست نمی‌زند. بعد از آن یک ترمینال تازه باز کنید.

## سیستم‌های پشتیبانی‌شده

- Linux روی x86-64 و ARM64: Ubuntu، Debian، Fedora، Arch، Alpine و توزیع‌های دیگر. فایل اجرایی ایستا (static) است و هیچ وابستگی‌ای ندارد.
- macOS روی Apple silicon و Intel.
- Windows 10 و 11 روی x86-64 و ARM64، در PowerShell، Windows Terminal یا Git Bash:
  - پوشه‌های مشترک بدون Developer Mode هم کار می‌کنند.
  - فایل‌های مشترک (`settings.json`، `CLAUDE.md`، `history.jsonl`) به Developer Mode نیاز دارند (Settings > System > For developers)، چون در Windows فقط در این حالت، یا با دسترسی مدیر سیستم، می‌توان به فایل‌ها پیوند ساخت؛ [اشتراک‌گذاری در Windows](/features/share#on-windows) را ببینید.
  - بدون Developer Mode، نخستین `ccam add` گروه `default` را فقط با سرورهای MCP و افزونه‌ها می‌سازد و توضیح می‌دهد که بعد از روشن کردن Developer Mode بقیه موارد را چطور اضافه کنید.
- در WSL، ccam درست مثل هر سیستم Linux دیگری کار می‌کند.

## روش‌های دیگر نصب

**Homebrew.** در macOS و Linux:

```sh
brew install jhyunwoo/tap/ccam
```

میان‌برهایی مثل `ccwork` همچنان در `~/.local/bin` ساخته می‌شوند، پس این پوشه باید در `PATH` شما باشد. بعد از `brew upgrade` هم کار می‌کنند.

**بسته Debian و Ubuntu.** فایل `ccam_<version>_linux_amd64.deb` را از [صفحه نسخه‌ها](https://github.com/jhyunwoo/ccam/releases) دانلود و نصب کنید:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

این بسته `/usr/bin/ccam` را نصب می‌کند.

**از کد منبع.** با Go 1.26 یا جدیدتر:

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

اگر از برچسب انتشار (`@latest` یا `@vX.Y.Z`) نصب کنید، ccam همان نسخه را گزارش می‌کند و `ccam update` و پیشنهاد به‌روزرسانی در داشبورد کار می‌کنند. اگر از `@main` بسازید، یا از checkout محلی‌ای که بعد از برچسب commit تازه دارد، ccam نسخه‌اش را `dev` گزارش می‌کند و `ccam update` آن را به‌روز نمی‌کند، مگر اینکه `--version` بدهید.

**نسخه‌ای مشخص.** متغیر `CCAM_VERSION` را تنظیم کنید:

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## تکمیل خودکار در شل

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

تکمیل خودکار برای همه فرمان‌ها و گزینه‌های `ccam` کار می‌کند، از جمله نام حساب‌ها.

## پلاگین Claude Code

برای اینکه از ccam بیشترین بهره را ببرید، پلاگین ccam را نصب کنید: اعلان و ثبت سقف مصرف هنگام رسیدن به سقف، `/ccam:switch`، [جابه‌جایی خودکار حساب](/features/auto-switch) و استفاده Claude از [`ccam agent`](/features/agent) همه به این پلاگین وابسته‌اند. پلاگین به خود Claude Code هم یاد می‌دهد از ccam استفاده کند: بررسی کند کدام حساب ظرفیت دارد، با `ccam pick` کارگرهای موازی `claude -p` را روی حساب‌های مختلف راه بیندازد و با `ccam ext` توضیح دهد چرا یک مهارت یا سرور MCP در دسترس نیست. آن را درون Claude Code نصب کنید:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

پلاگین این موارد را اضافه می‌کند:

- مهارتی که فرمان‌های ورود به حساب یا جابه‌جایی فایل‌ها را پیشنهاد می‌دهد، اما هرگز خودش اجرایشان نمی‌کند؛
- فرمان‌های `/ccam:usage`، `/ccam:ext` و `/ccam:switch`؛
- مهارت `/ccam:agent-driven-development` که کارهای یک طرح و بازبینی‌های آن‌ها را با [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts) اجرا می‌کند تا مصرف طرح روی حساب‌های دیگرتان بیفتد (اگر پلاگین را از قبل دارید، [به‌روزش کنید](/docs/skills#3-update-or-remove))؛
- دو هوک ([جزئیات](/features/next#inside-claude-code)). اولی وقتی نشستی در سقف مصرف متوقف شود، در ترمینال اعلان نشان می‌دهد؛ در Linux و macOS، اگر [`auto_switch`](/features/auto-switch) روشن باشد، ccam پس از آن نشست را به حساب دیگری که ظرفیت دارد منتقل می‌کند. با هوک دوم، `/ccam:switch [account]` می‌تواند گفتگو را به حساب دیگری بسپارد.

هوک‌ها `ccam` را اجرا می‌کنند؛ پس Claude Code باید آن را در `PATH` خودش پیدا کند. پلاگین را فقط یک بار نصب کنید: همه حساب‌هایی که افزونه‌ها و `settings.json` را در یک گروه به اشتراک می‌گذارند (مثل گروه `default`) آن را بارگذاری می‌کنند. `ccam ext` نشان می‌دهد کدام حساب‌ها آن را بارگذاری می‌کنند.

[مهارت‌ها و پلاگین‌ها](/docs/skills) توضیح می‌دهد هر مهارت و هر فرمان چه می‌کند، کی باید از آن استفاده کرد و به Claude چه باید گفت.

## پنل عامل‌ها

پلاگین `ccam-agents` کنار گفتگو پنلی اضافه می‌کند که نشان می‌دهد چه کسانی برای این نشست کار می‌کنند، به شکل یک درخت و به ترتیب شروع اجراها. خط اول نشست اصلی است، با حسابش وقتی اجرایی از [`ccam agent`](/features/agent#watching-agents) آن را نام ببرد، با `working` یا `idle`، و شمار اجراها به تفکیک وضعیت. زیر آن، اجراهای `ccam agent` که این نشست راه انداخته و subagentهای خود Claude Code (ابزار Agent) قرار دارند، هر کدام با وضعیتش (تا وقتی اجرا می‌شود یک spinner، بعد `✓` انجام‌شده، `✗` ناموفق، `■` متوقف‌شده)، حساب برای عامل ccam، مدت اجرا و کارش. اجرایی که بعد از اجرای دیگری ادامه پیدا می‌کند، چه با حساب دیگری در سقف مصرف و چه با `--resume`، زیر اجرایی می‌آید که دنبالش را می‌گیرد. اجرایی که در سقف ادامه پیدا کرده `↪` دارد و ادامه‌اش با عنوان `after limit` و حساب تازه نشان داده می‌شود؛ ادامه با resume با `↻` علامت می‌خورد. در پنل پهن، هر ردیف یک نوار زمانی روی محور مشترک هم دارد. وقتی اجراهای تمام‌شده از تعداد ردیف‌ها بیشتر شوند، قدیمی‌ترین‌ها در `… <n> earlier finished` جمع می‌شوند. تا وقتی اجرایی از هر دو نوع در حال اجراست، خط وضعیت `ccam: <n> agent(s) running` را نشان می‌دهد. آن را درون Claude Code نصب کنید:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

این پلاگین به نسخه‌ای از Claude Code نیاز دارد که mod اجرا کند (با 2.1.336 آزمایش شده) و به `ccam` در `PATH`. اگر ccam قدیمی باشد، پنل می‌گوید `This needs a newer ccam: run ccam update.` و اگر `ccam` در `PATH` نباشد، می‌گوید `ccam was not found on the PATH.` پنل فقط یک بار و خودکار، هنگام نخستین اجرا از هر دو نوع در این نشست، باز می‌شود و آن هم فقط وقتی که عرض ترمینال دست‌کم ۱۴۴ ستون باشد. `/ccam-agents` آن را در هر عرضی باز می‌کند. پنل فقط اجراهای همین نشست را نشان می‌دهد: عامل‌های نشستی که به فرایند دیگری منتقل شده باشد، مثل [`auto_switch`](/features/auto-switch) و relay، نمایش داده نمی‌شوند و هم‌تیمی‌ها (teammate) و عامل‌های workflow هم نمی‌آیند. ردیف یک subagent در Claude Code تا وقتی فرایند Claude Code هست می‌ماند؛ پس `/clear` آن را نگه می‌دارد و با راه‌اندازی دوباره Claude Code از بین می‌رود.

## بررسی نصب

```sh
ccam version
ccam doctor
```

`ccam doctor` بررسی می‌کند که Claude Code پیدا شود و همه پوشه‌های حساب، پیوندها و ورودها درست باشند. بعد سراغ [راه‌اندازی اولیه](/docs/quick-start) بروید.

## به‌روزرسانی

```sh
ccam update --check
ccam update
```

`ccam update --check` فقط می‌گوید نسخه جدیدتری منتشر شده است یا نه. `ccam update` نسخه مخصوص سیستم شما را دانلود می‌کند، checksum SHA-256 آن را با فایل `checksums.txt` همان انتشار مقایسه می‌کند و بعد فایل `ccam` را در یک گام جایگزین می‌کند. اگر checksum مطابقت نداشته باشد، هیچ چیز تغییر نمی‌کند. میان‌برهایی مثل `ccwork` پیوندهایی به ccam هستند، پس از همان لحظه نسخه جدید را اجرا می‌کنند.

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

داشبورد (`ccam` بدون آرگومان، در ترمینال) هم هر بار که باز می‌شود دنبال نسخه جدید می‌گردد و اگر پیدا کند، آن را پیشنهاد می‌دهد: `U` را بزنید و تأیید کنید. هیچ فرمان دیگری به‌روزرسانی‌ها را بررسی نمی‌کند و ccam هرگز بدون پرسیدن به‌روز نمی‌شود. برای نصب نسخه‌ای خاص، حتی نسخه‌ای قدیمی‌تر، `--version` را بدهید. `ccam --dry-run update` بدون تغییر دادن چیزی نشان می‌دهد چه چیزی دانلود و جایگزین می‌شود.

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

اجرای دوباره اسکریپت نصب هم نسخه موجود در `~/.local/bin` را به‌روز می‌کند. اگر ccam را با `go install` از یک برچسب انتشار ساخته‌اید، می‌توانید `ccam update` را اجرا کنید یا همان فرمان `go install` را دوباره بزنید.

**Windows.** `ccam update` فایل `.zip` مخصوص Windows را دانلود می‌کند. در Windows نمی‌شود برنامه‌ای را که در حال اجراست جایگزین کرد؛ برای همین نام فایل اجرایی قدیمی به `ccam.exe.old` تغییر می‌کند و به‌روزرسانی بعدی آن را پاک می‌کند. اگر نشستی هنوز از یک `ccam.exe.old` قدیمی‌تر در حال اجرا باشد، نام فایل `ccam.exe.old-<time>` می‌شود. میان‌برهایی که پیوند سخت (hard link) هستند بلافاصله بعد از آن تازه می‌شوند. اجرای دوباره `install.ps1` هم همین‌طور کار می‌کند، حتی وقتی نشستی از Claude Code هنوز با فایل اجرایی قدیمی در حال اجراست، و وقتی میان‌برهای پیوند سخت را تازه می‌کند، `OK 2 shortcuts now run the new ccam` را چاپ می‌کند.

**Homebrew.** اگر ccam را Homebrew نصب کرده باشد، `ccam update` کار را به خود Homebrew می‌سپارد. با این فرمان به‌روزش کنید:

```sh
brew upgrade ccam
```

**بسته Debian و Ubuntu.** `ccam update` فایل `/usr/bin/ccam` را که apt نصب کرده است جایگزین نمی‌کند و به‌جای آن همین گام‌ها را چاپ می‌کند. فایل `ccam_<version>_linux_amd64.deb` جدید را از [صفحه نسخه‌ها](https://github.com/jhyunwoo/ccam/releases) دانلود کنید و روی نسخه قبلی نصب کنید:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## حذف نصب

`ccam uninstall` خود ccam و هر چه را ساخته است حذف می‌کند. اول فهرست چیزهایی را که حذف می‌شوند نشان می‌دهد و تأیید می‌خواهد:

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall` فقط همین فهرست را نشان می‌دهد و چیزی را حذف نمی‌کند. `ccam uninstall` بدون این گزینه این کارها را انجام می‌دهد:

- هر حساب درست مثل `ccam remove` حذف می‌شود. ccam اول از حسابی که در پوشه‌های خودش است خارج می‌شود و بعد آن را همراه با پوشه‌اش پاک می‌کند؛ یعنی تاریخچه گفتگو و تنظیمات آن حساب هم پاک می‌شود.
- اگر پوشه `~/.claude` را [با import در ccam ثبت کرده باشید](/docs/commands)، سر جایش می‌ماند تا `claude` معمولی همچنان از آن استفاده کند. اگر عضو گروهی باشد، نسخه‌ای از همه چیزهایی که به اشتراک می‌گذاشت به خود پوشه برمی‌گردد. خط وضعیت ccam از `settings.json` آن برداشته می‌شود و اگر ccam خط وضعیت دیگری را در بر گرفته بود، همان خط وضعیت برمی‌گردد. اگر پلاگین ccam را داشته باشد، ccam فرمان `/plugin uninstall` را چاپ می‌کند تا آن را در Claude Code اجرا کنید.
- فرمان‌های میان‌بر، `~/.config/ccam`، `~/.local/share/ccam` (همراه با سطل زباله ccam) و `~/.local/state/ccam` پاک می‌شوند و در آخر خود فرمان `ccam`.

تا وقتی حسابی در حال اجراست، ccam حذف را شروع نمی‌کند؛ اول نشست‌های Claude Code آن حساب را ببندید. فایل `/usr/bin/ccam` که apt نصب کرده است باقی می‌ماند؛ بعد از آن با `sudo apt remove ccam` حذفش کنید. نسخه‌ای که Homebrew نصب کرده است هم باقی می‌ماند: `brew uninstall ccam`. در Windows برنامه در حال اجرا نمی‌تواند خودش را پاک کند، برای همین `ccam uninstall` در پایان فرمان `Remove-Item` را برای `ccam.exe` چاپ می‌کند.
