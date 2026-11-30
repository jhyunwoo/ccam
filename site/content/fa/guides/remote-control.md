---
title: "استفاده از Remote Control با ccam"
description: "Remote Control در Claude Code را با هر حسابی و با ccam <name> rc اجرا کنید: گزینه‌ها، دلیل پیشنهاد کپی سرورهای MCP مشترک و رفع مشکلات."
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc` قابلیت Remote Control در Claude Code را با حساب `work` اجرا می‌کند تا بتوانید نشست‌های این رایانه را از claude.ai/code یا اپلیکیشن موبایل Claude کنترل کنید. کارش مثل `claude rc` است، با یک تفاوت: اگر حساب سرورهای MCP مشترک داشته باشد، ccam یک بار می‌پرسد که آن‌ها را در `.claude.json` حساب کپی کند یا نه، چون نشست‌های Remote Control سرورها را فقط از همین فایل می‌خوانند.

## اجرا کردن

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc` قابلیت Remote Control را با حساب `work` اجرا می‌کند و `ccam 2 rc` با حسابی که در `ccam list` شماره ۲ را دارد. `remote-control` نام کامل `rc` است. [میان‌بر](/features/shortcuts) هم همین‌طور کار می‌کند: `ccwork rc` همان `ccam work rc` است. فرمان را در پوشه‌ای اجرا کنید که می‌خواهید در آن کار کنید، بعد claude.ai/code یا اپلیکیشن Claude را باز کنید. آنجا باید با همان حساب Claude وارد شده باشید که `work` با آن وارد شده است.

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

گزینه‌های بعد از `rc` بدون تغییر به Remote Control می‌رسند: `--name laptop` برای نشستی که در claude.ai/code نشان داده می‌شود نام می‌گذارد و `--spawn worktree` هر نشست تازه را در git worktree جداگانه‌ای شروع می‌کند ([گزینه‌های Remote Control](#remote-control-options)).

```sh
ccam --dry-run work rc
```

`--dry-run` پیش از نام حساب، فرمان را به‌جای اجرا چاپ می‌کند ([گزینه‌های ccam](#ccam-options-and-settings)).

## گزینه‌ها

اینجا دو نوع گزینه کنار هم می‌آیند: گزینه‌های خود ccam که پیش از نام حساب می‌آیند یا در تنظیمات ccam تعریف می‌شوند، و گزینه‌های Remote Control که بعد از `rc` می‌آیند و بدون تغییر به Claude Code می‌رسند.

### گزینه‌ها و تنظیمات ccam

| گزینه یا تنظیم | کاری که انجام می‌دهد | پیش‌فرض |
| --- | --- | --- |
| `--dry-run` (پیش از نام حساب) | محیط و فرمان را، و اگر اعلان MCP باشد آن را هم، چاپ می‌کند. نه چیزی می‌پرسد و نه چیزی کپی می‌کند | خاموش |
| `mcp_strategy = "sync"` در بالای `~/.config/ccam/config.toml` | پیش از هر اجرا، چه Remote Control باشد چه نه، سرورهای گروه را در `.claude.json` کپی می‌کند تا هیچ‌وقت چیزی پرسیده نشود | `"flag"` |
| `ccam group leave <group> work` | حساب را از گروهی که MCP را با آن به اشتراک می‌گذارد بیرون می‌آورد. سرورهای گروه در `.claude.json` حساب کپی می‌شوند و سرورهای خودش می‌شوند؛ پس Remote Control آن‌ها را دارد و چیزی پرسیده نمی‌شود؛ با `--fresh` حساب فقط با سرورهای خودش شروع می‌کند | عضو `default` |

اگر حساب سرورهای MCP را به اشتراک بگذارد و `.claude.json` آن فهرست فعلی گروه را نداشته باشد، یا سروری که قبلاً کپی شده بود از آن حذف شده باشد، ccam می‌پرسد `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`. با `y` سرورها کپی می‌شوند؛ با `N` یا Enter، اجرا بدون آن‌ها شروع می‌شود.

### گزینه‌های Remote Control

هر چه بعد از `rc` بیاید مال Claude Code است. این‌ها گزینه‌های `claude remote-control` در Claude Code 2.1.304 هستند؛ `ccam work rc --help` فهرست گزینه‌های نسخه شما را چاپ می‌کند.

| گزینه | کاری که انجام می‌دهد |
| --- | --- |
| `--name <name>` | نام نشستی که در claude.ai/code نشان داده می‌شود |
| `--remote-control-session-name-prefix <prefix>` | پیشوند نام نشست‌هایی که خودکار ساخته می‌شوند (پیش‌فرض: نام میزبان) |
| `-c`، `--continue` | وصل شدن دوباره به آخرین نشستی که Remote Control برای این پوشه ثبت کرده است، تا حدود ۴ ساعت بعد |
| `--session-id <id>` | وصل شدن دوباره به نشستی مشخص |
| `--permission-mode <mode>` | حالت مجوز نشست‌های تازه: `acceptEdits`، `auto`، `bypassPermissions`، `default`، `dontAsk` یا `plan` |
| `--spawn <mode>` | `same-dir` (پیش‌فرض)، `worktree` (یک git worktree برای هر نشست) یا `session` (یک نشست، که با پایانش برنامه هم خارج می‌شود) |
| `--capacity <N>` | بیشترین تعداد نشست‌های هم‌زمان در حالت `same-dir` و `worktree` (پیش‌فرض ۳۲) |
| `--[no-]create-session-in-dir` | ساختن نخستین نشست در پوشه فعلی هنگام شروع (پیش‌فرض روشن) |
| `--[no-]chrome` | Claude in Chrome برای نشست‌های تازه (پیش‌فرض خاموش) |
| `-d`، `--debug`، `--debug-file <path>`، `-v`، `--verbose` | خروجی اشکال‌زدایی و مفصل |

ccam فرمان Claude Code را همان‌طور می‌خواند که خود Claude Code می‌خواند و از گزینه‌ها همراه با مقدارشان می‌گذرد؛ پس `ccam work rc --name laptop` و `ccam work --model opus rc` هر دو Remote Control را اجرا می‌کنند. ccam فرض می‌کند گزینه‌ای که نمی‌شناسد مقداری ندارد؛ برای اطمینان، `rc` را درست بعد از نام حساب بگذارید.

## کاری که ccam انجام می‌دهد

اجرا همان مسیر همیشگی را طی می‌کند ([جابه‌جایی بین حساب‌ها](/features/launch))، با یک تفاوت در گام MCP:

<!-- motion:launch-rc -->

1. ccam مثل هر اجرای دیگری حساب را پیدا می‌کند، پیوندهای اشتراکش را بررسی می‌کند و مسیر `claude` را مشخص می‌کند.
2. می‌بیند فرمان `rc` یا `remote-control` است و `--mcp-config` را اضافه نمی‌کند.
3. اگر حساب سرورهای MCP را به اشتراک بگذارد، `mcp.json` گروه را با `sync-stamp` در `~/.local/state/ccam/mcp/work/` مقایسه می‌کند و بررسی می‌کند که همه سرورهای گروه هنوز در `.claude.json` هستند. اگر `.claude.json` از قبل سرورهای فعلی را داشته باشد یا گروه هیچ سروری نداشته باشد، مستقیم به گام ۶ می‌رود.
4. در غیر این صورت، سرورهایی را که نشست‌ها از دست می‌دادند نام می‌برد:

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. با `y` از `.claude.json` نسخه پشتیبان می‌گیرد، قفل خود Claude Code را در اختیار می‌گیرد، سرورهای گروه را به `mcpServers` اضافه می‌کند و سرورهای دیگر حساب را نگه می‌دارد؛ اگر حساب سروری هم‌نام با یکی از سرورهای گروه داشته باشد، ccam سرور حساب را نگه می‌دارد و این را اعلام می‌کند. با `N`، بدون ترمینال، یا وقتی حساب در حال اجراست، چیزی را تغییر نمی‌دهد و همین را می‌گوید:

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. نشست را ثبت می‌کند، `CLAUDE_CONFIG_DIR` را برابر با پوشه حساب می‌گذارد و با `exec` جای خودش را به `claude rc` می‌دهد.

از آن پس Remote Control در نقش سرور به کارش ادامه می‌دهد. هر نشستی که برای شما شروع می‌کند فرزند همان فرایند است و در نتیجه با حساب `work` اجرا می‌شود: با ورود، تنظیمات و تاریخچه گفتگوی `work`، و مصرفش از سقف مصرف `work` کم می‌شود. تا وقتی سرور Remote Control که ccam اجرا کرده است کار می‌کند، ccam حساب را در حال اجرا می‌داند. سروری که با `claude remote-control` معمولی اجرا شده باشد فقط تا وقتی نشستی دارد به شمار می‌آید؛ ccam سروری را که هنوز نشستی ندارد نمی‌بیند.

اجرای آزمایشی تفاوت را نشان می‌دهد. اجرای معمولی سرورهای گروه را به شکل آرگومان می‌فرستد و Remote Control نه:

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## چرا این‌طور کار می‌کند

**Remote Control گزینه `--mcp-config` را نمی‌پذیرد.** در اجراهای معمولی، ccam سرورهای گروه را به شکل `--mcp-config=<path>` به Claude Code می‌دهد و هرگز در فایل‌های Claude Code چیزی نمی‌نویسد. `claude remote-control` این گزینه را پیش از نام فرمان رد می‌کند و بعد از آن هم نمی‌پذیرد؛ به همین دلیل پیش از ccam 0.6.0، `ccam work rc` برای هر حسابی که سرورهای MCP مشترک داشت شکست می‌خورد. حالا ccam این گزینه را اضافه نمی‌کند.

**نشست‌های آن سرورها را فقط از `.claude.json` می‌خوانند.** نشست‌هایی که Remote Control شروع می‌کند گزینه‌های خط فرمان را به ارث نمی‌برند. تنها جایی که سرورهای MCP کاربر را پیدا می‌کنند، `.claude.json` حساب است. این فایل اطلاعات ورود حساب و وضعیت هر پوشه را هم نگه می‌دارد، پس ccam نمی‌تواند آن را مثل `settings.json` به نسخه‌ای مشترک پیوند دهد. کپی کردن سرورها در این فایل تنها راه رساندن فهرست مشترک به نشست‌هاست.

**ccam پیش از نوشتن می‌پرسد.** با راهبرد پیش‌فرض، یعنی راهبرد پرچم، ccam هنگام اجرا به `.claude.json` دست نمی‌زند. Remote Control تنها اجرایی است که ccam باید در آن فایل بنویسد؛ پس اول می‌پرسد، نسخه پشتیبان نگه می‌دارد و به چیزی جز `mcpServers` دست نمی‌زند. (بیرون از اجرا، ترک کردن اشتراک MCP یا پیوستن به آن و `ccam mcp import` هم، همان‌طور که در برنامه‌شان می‌گویند، در این فایل می‌نویسند.)

**وقتی حساب در حال اجراست، چیزی نمی‌نویسد.** Claude Code در طول نشست `.claude.json` را بازنویسی می‌کند و تغییری که از بیرون داده شود از بین می‌رود یا رونویسی می‌شود. به همین دلیل اگر هر نشستی از حساب در حال اجرا باشد، از جمله سرور Remote Control دیگری یا Claude Code که بدون ccam اجرا شده است، ccam کپی نمی‌کند.

**برای هر تغییر فقط یک بار می‌پرسد.** پس از کپی، `sync-stamp` زمان تغییر `mcp.json` گروه را نگه می‌دارد. ccam فقط وقتی دوباره می‌پرسد که این فایل تغییر کند، مثلاً پس از `ccam mcp add`، یا سروری که کپی شده بود از `.claude.json` حذف شده باشد. اگر `N` را بزنید، هنوز کپی‌ای وجود ندارد و ccam در هر اجرای Remote Control دوباره می‌پرسد.

**`ccam mcp` کپی‌ها را به‌روز نگه می‌دارد.** وقتی نام‌ها یکی باشند، مدخل `.claude.json` بر `--mcp-config` مقدم است؛ پس کپی قدیمی در اجراهای معمولی هم تعریف تازه‌تر را پنهان می‌کرد. به همین دلیل `ccam mcp add`، `add-json`، `remove`، `import` و `ccam migrate` کپی‌های همه حساب‌هایی را که در حال اجرا نیستند به‌روز می‌کنند و اگر کپی‌ای تغییر کند، اعلامش می‌کنند:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**بدون ترمینال، پاسخ «نه» است.** Remote Control اغلب از اسکریپت، سرویس یا `nohup` اجرا می‌شود که کسی آنجا نیست تا پاسخ دهد. در این حالت ccam به‌جای منتظر ماندن، بدون سرورها شروع می‌کند.

## مشکلات و راه‌حل‌ها

### سرورهای MCP مشترک در نشست‌های Remote Control نیستند

به پرسش `N` پاسخ داده شده، ترمینالی در کار نبوده یا حساب در حال اجرا بوده است. Remote Control را متوقف کنید، نشست‌های دیگر حساب را ببندید و `ccam work rc` را دوباره در ترمینال اجرا کنید و `y` را بزنید. برای اینکه دیگر پرسیده نشود، `mcp_strategy = "sync"` را در `~/.config/ccam/config.toml` تنظیم کنید. سرورهای یک نشست تا پایان آن تغییر نمی‌کنند، پس پس از کپی، نشست تازه‌ای شروع کنید.

### «Account work is running, so its .claude.json is left alone»

یکی از نشست‌های `work` هنوز باز است: یک `ccam work` معمولی، یک میان‌بر یا سرور Remote Control دیگری. از آن خارج شوید و `ccam work rc` را دوباره اجرا کنید. نشست‌هایی که حساب دیگری اجرا می‌کند به شمار نمی‌آیند.

### ccam هر بار می‌پرسد

هنوز سرورها را کپی نکرده‌اید. یک بار `y` را بزنید یا `mcp_strategy = "sync"` را تنظیم کنید. اگر هیچ‌وقت سرورها را در Remote Control نمی‌خواهید، اشتراک MCP را برای این حساب بدون نگه داشتن سرورها قطع کنید: `ccam group leave default work --fresh`؛ یا MCP را در گروه جداگانه‌ای نگه دارید که این حساب عضوش نیست. `ccam group leave` بدون گزینه، سرورهای گروه را در `.claude.json` حساب کپی می‌کند تا Remote Control آن‌ها را داشته باشد.

### `ccam work rc` بلافاصله با خطایی درباره `--mcp-config` شکست می‌خورد

ccam شما قدیمی‌تر از 0.6.0 است و `--mcp-config` را به Remote Control می‌دهد. `ccam update` را اجرا کنید. با ccam به‌روز، همین خطا یعنی گزینه‌ای ناشناخته با مقدار پیش از `rc` آمده و ccam آن مقدار را به‌جای فرمان گرفته است؛ `rc` را درست بعد از نام حساب بگذارید.

### تغییری که با `ccam mcp` داده‌ام به Remote Control نمی‌رسد

`ccam mcp add` و `remove` فقط کپی‌های حساب‌هایی را به‌روز می‌کنند که در حال اجرا نیستند و همین را هم می‌گویند: `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Remote Control را متوقف و دوباره اجرا کنید؛ ccam تغییر `mcp.json` را می‌بیند و دوباره می‌پرسد.

### به‌جای سرور گروه، سرور خودم به کار می‌رود

اگر حساب سروری هم‌نام با یکی از سرورهای گروه داشته باشد، کپی آن را دست‌نخورده می‌گذارد و همین را اعلام می‌کند: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`. برای استفاده از سرور گروه، سرور حساب را حذف کنید (`claude mcp remove -s user <name>`)؛ برای اینکه نسخه خودتان به همه حساب‌ها برسد، آن را با `ccam mcp import work <server> --force` به گروه ببرید. نسخه‌های پشتیبان `.claude.json` در `~/.local/state/ccam/mcp/work/backups/` هستند و پنج نسخه آخر آنجا می‌مانند.

### می‌خواهم سرورهای کپی‌شده را حذف کنم

`ccam mcp remove <server>` سرور را از گروه و از همه کپی‌ها حذف می‌کند. برای بازگشت به وضعیت پیش از کپی، وقتی هیچ نشستی از حساب در حال اجرا نیست، تازه‌ترین نسخه پشتیبان را از `~/.local/state/ccam/mcp/work/backups/` بازگردانید.

### Remote Control می‌پرسد به پوشه اعتماد دارید یا نه، یا بدون ترمینال خارج می‌شود

اعتماد به پوشه برای هر حساب جداگانه در `.claude.json` ذخیره می‌شود؛ پس پوشه‌ای که با `personal` به آن اعتماد کرده‌اید برای `work` تازه است. یک بار `ccam work` را در آن پوشه اجرا کنید و اعتماد را بپذیرید، بعد Remote Control را آنجا اجرا کنید.

### «You must be logged in with a Claude account that has a subscription»

Remote Control به ورود با اشتراک Claude نیاز دارد. ایمیل حساب را در `ccam list` بررسی کنید و اگر لازم بود، با `ccam login work` دوباره وارد شوید.

### نشست روی گوشی دیده نمی‌شود

اپلیکیشن Claude یا claude.ai/code با حساب Claude دیگری وارد شده است. آن را با ایمیلی که `ccam list` برای `work` نشان می‌دهد مقایسه کنید.

### ccam هشدار می‌دهد که نشست دیگری از Claude Code در این پوشه تاریخچه گفتگوی مشترک دارد

حساب دیگری از همان گروه تاریخچه در همین پوشه در حال اجراست. اگر هر دو حساب یک گفتگو را ادامه دهند، تاریخچه ممکن است به هم بریزد. فقط اگر قرار است روی گفتگوهای جداگانه کار کنند `y` را بزنید، یا Remote Control را در پوشه دیگری اجرا کنید.

## مطالب مرتبط

- [جابه‌جایی بین حساب‌ها](/features/launch)
- [سرورهای MCP مشترک](/features/mcp)
- [اشتراک‌گذاری بین حساب‌ها](/features/share)
- [افزودن حساب‌ها](/features/accounts)
