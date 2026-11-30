---
title: "کپی کردن پیکربندی موجود"
description: "تنظیمات، CLAUDE.md، افزونه‌ها و سرورهای MCP یک ~/.claude موجود را با ccam migrate در یک گروه ccam کپی کنید."
updated: 2026-11-29
order: 12
translation: machine
sourceHash: "3b3b25c50335"
---

اگر پیش از ccam از Claude Code استفاده می‌کردید، پیکربندی‌تان در `~/.claude` و `~/.claude.json` است. `ccam migrate` آن را در یک گروه اشتراک کپی می‌کند تا هر حسابی که این موارد را از راه گروه به اشتراک می‌گذارد، با همان پیکربندی‌ای شروع کند که از قبل دارید. پوشه مبدأ فقط خوانده می‌شود و `claude` معمولی مثل قبل کار می‌کند. این فرمان را یک بار بعد از نخستین `ccam add` اجرا کنید؛ اگر `~/.claude.json` سرور MCP داشته باشد، نخستین `ccam add` در نکته‌ای که نشان می‌دهد نام آن‌ها را می‌برد.

## نحوه استفاده

### کپی کردن با فهرست انتخاب

```sh
ccam migrate
```

`ccam migrate` از `~/.claude` در گروه `default` کپی می‌کند. در ترمینال، اگر نه گزینه‌ای برای موارد داده باشید و نه `--yes`، ccam اول یک فهرست انتخاب نشان می‌دهد:

```console
 Copy into group default

 From /home/me/.claude
 Choose what to copy (Space to toggle)
 ❯ [✔] MCP servers
   [✔] settings.json
   [✔] global CLAUDE.md
   [✔] skills, agents, commands, plugins
   [ ] conversation history

 space to toggle · enter to show the plan · esc to cancel
```

Space (یا `x`) علامت مورد زیر مکان‌نما را می‌زند یا برمی‌دارد، کلیدهای جهت‌نما یا `j`/`k` مکان‌نما را جابه‌جا می‌کنند، Enter برنامه را نشان می‌دهد و Esc، `q` یا Ctrl+C پیام `Cancelled.` را چاپ می‌کند. مواردی که مبدأ چیزی برایشان ندارد با `not found` مشخص می‌شوند. اگر علامت همه موارد را بردارید، ccam پیام `Nothing selected.` را چاپ می‌کند و متوقف می‌شود.

بعد ccam برنامه را چاپ می‌کند و پیش از کپی از شما می‌پرسد:

```console
$ ccam migrate --yes
Copy from /home/me/.claude into group default (/home/me/.local/share/ccam/groups/default):
  mcp         ~/.claude.json  new: fs, linear
              sign-ins        not copied (a sign-in works for one account only); sign in with /mcp: linear in personal, work
  settings    settings.json   new: 61 B
              not found, skipped: keybindings.json
  memory      CLAUDE.md       new: 11 B
  extensions  agents/         add 1 file the group lacks (6 B)
              skills/         add 1 file the group lacks (13 B)
              not found, skipped: commands/, plugins/, output-styles/, rules/
  Conversation history (projects/, history.jsonl) is not included; add --history to copy it.
✓ Copied into group default: 2 MCP servers, settings.json, CLAUDE.md, agents/, skills/
MCP sign-ins are not copied (a sign-in works for one account only). Sign in with /mcp to linear in personal, work.
Group default: personal, work
```

هر گروه فقط روی حساب‌های خودش و فقط روی مواردی که به اشتراک می‌گذارد اثر دارد؛ برای همین خلاصه پایانی حساب‌های گروه را فهرست می‌کند. اگر گروه یکی از موارد کپی‌شده را به اشتراک نگذارد، یا بعضی حساب‌ها عضو آن نباشند، ccam فرمان‌های `ccam group set <group> --add <items>` و `ccam group join <group> <accounts>` را چاپ می‌کند که این وضع را تغییر می‌دهند.

### پیش‌نمایش برنامه

```sh
ccam --dry-run migrate
```

`--dry-run` برنامه را چاپ می‌کند و پیش از هر پرسش یا کپی متوقف می‌شود. فهرست انتخاب باز هم نمایش داده می‌شود تا بتوانید یک انتخاب را پیش‌نمایش کنید.

### انتخاب موارد بدون فهرست انتخاب

```sh
ccam migrate --settings --mcp
ccam migrate --history --yes
```

گزینه‌های مورد فقط مواردی را کپی می‌کنند که نام می‌برید و ccam فهرست انتخابی نشان نمی‌دهد:

- `--settings`: `settings.json`؛
- `--memory`: فایل سراسری `CLAUDE.md`؛
- `--extensions`: `agents/`، `commands/`، `skills/`، `plugins/`، `output-styles/` و `rules/`؛
- `--mcp`: سرورهای MCP کاربر (`mcpServers` در `.claude.json`)؛
- `--history`: تاریخچه گفتگو (`projects/` و `history.jsonl`).

`-y` یا `--yes` بدون پرسش کپی می‌کند و در تعارض‌ها نسخه گروه را نگه می‌دارد. اگر هیچ گزینه موردی ندهید و ccam هم فهرست انتخاب نشان ندهد، چون ترمینالی در کار نیست یا `--yes` داده‌اید، همه چیز جز تاریخچه گفتگو کپی می‌شود؛ تاریخچه به‌طور پیش‌فرض کنار گذاشته می‌شود، چون `projects/` ممکن است بزرگ باشد.

### کپی از پوشه‌ای دیگر یا در گروهی دیگر

```sh
ccam migrate ~/.claude-work --group work
```

آرگومان پوشه، پوشه Claude Code مبدأ را تعیین می‌کند؛ بدون آن، ccam از `~/.claude` کپی می‌کند. `-g` یا `--group` گروه مقصد را تعیین می‌کند؛ بدون آن، `default`. `--group on` هم به معنای `default` است و `--group off` و `--group local` با پیام `--group takes a group name, not "off"` رد می‌شوند.

## سازوکار

ccam پیش از کپی هر چیزی برنامه کاملی می‌سازد: موارد را انتخاب می‌کند، مبدأ و گروه را می‌خواند و برای هر مسیر برنامه می‌ریزد. تا تأیید نکنید، چیزی نوشته نمی‌شود.

1. **پیدا کردن مبدأ.** ccam مسیری را که وجود ندارد، پوشه نیست یا هیچ ورودی شناخته‌شده‌ای از Claude Code ندارد نمی‌پذیرد. اگر فقط سرورهای MCP را بخواهید، `~/.claude` خالی یا ناموجود هم اشکالی ندارد، به شرطی که `~/.claude.json` سرور داشته باشد. ccam فایل `.claude.json` همان پوشه را پیدا می‌کند: درون خود پوشه، یا برای `~/.claude` که چنین فایلی در خودش ندارد، `~/.claude.json` کنار آن. وقتی `CLAUDE_CONFIG_DIR` تنظیم نشده باشد، Claude Code این فایل را همان‌جا نگه می‌دارد.
2. **نگاشت موارد به مسیرها.** همه مسیرها از فهرست مسیرهای مجاز می‌آیند؛ گروه‌ها هم همین فهرست را به کار می‌برند. سرورهای MCP با جستجوی همان یک کلید از `.claude.json` خوانده می‌شوند، نه با تجزیه کل فایل.
3. **کپی، نه انتقال.** فایل‌ها از راه یک فایل موقت کنار مقصد به `~/.local/share/ccam/groups/<group>/` می‌روند و بعد نام آن فایل موقت عوض می‌شود؛ پس کپی نیمه‌کاره هیچ‌وقت فایل ناقصی به جا نمی‌گذارد. سرورهای MCP زیر قفل `mcp.json` گروه در آن نوشته می‌شوند: سروری که فرایند دیگری از ccam در این فاصله اضافه کند حفظ می‌شود، و کپی‌هایی که برای [Remote Control](/guides/remote-control) ساخته شده‌اند پس از آن به‌روز می‌شوند.

هر مورد یک مسیر مبدأ را به یک مسیر در گروه نگاشت می‌کند:

<!-- motion:migrate-items -->

دو ردیف تاریخچه خط‌چین‌اند، چون فقط با `--history` کپی می‌شوند. `.credentials.json` و `.claude.json` در فهرست فایل‌هایی‌اند که ccam هرگز به اشتراک نمی‌گذارد و هیچ‌وقت به گروه نمی‌رسند: اگر یکی از آن‌ها روزی میان مسیرها پیدا شود، ccam با خطای داخلی متوقف می‌شود، و پیمایش پوشه هم از روی نامشان از آن‌ها می‌گذرد.

ccam به هر مسیر وضعیتی می‌دهد و هر خط برنامه همین وضعیت را شرح می‌دهد:

<!-- motion:migrate-states -->

- **ناموجود**: در مبدأ نیست، یا جایی که پوشه انتظار می‌رود فایل است. برای هر مورد یک بار با `not found, skipped` فهرست می‌شود.
- **پیوندشده**: مسیر مبدأ از قبل به نسخه گروه می‌رسد، مثلاً وقتی مبدأ پوشه حسابی از ccam باشد.
- **یکسان**: گروه از قبل همین محتوا را دارد.
- **تازه**: گروه آن را ندارد، پس به‌طور کامل کپی می‌شود.
- **ادغام**: پوشه‌ای در هر دو طرف. ccam فقط فایل‌هایی را اضافه می‌کند که گروه ندارد؛ فایل‌های متفاوت همان‌طور که در گروه هستند می‌مانند و برنامه `group copies kept` را نشان می‌دهد. برای `plugins/`، رجیستری‌های `installed_plugins.json` و `known_marketplaces.json` ادغام می‌شوند و مسیرهای مطلق پلاگین‌ها طوری بازنویسی می‌شوند که به پوشه گروه اشاره کنند.
- **تعارض**: فایلی در هر دو طرف با محتوای متفاوت. برای هر فایل خودتان انتخاب می‌کنید: `keep group`، `use mine`، و علاوه بر این‌ها `merge JSON` برای فایل‌های `.json` (ادغام عمیقی که در مقدارهای ناسازگار، گروه برنده است) یا `merge by line` برای `history.jsonl`. اگر تعریف یک سرور MCP فرق داشته باشد، آن هم تعارض است و گزینه‌هایش `keep group` یا `use mine` است. اگر Enter بزنید، نخستین گزینه فهرست انتخاب می‌شود؛ `--yes` همیشه نسخه گروه را نگه می‌دارد.

فهرست انتخاب از همان نوعی است که `ccam add` به کار می‌برد؛ ccam موارد ناموجود را با بررسی مسیرها و فهرست سرورهای MCP مشخص می‌کند.

### ورودهای MCP

اگر سرور MCP با OAuth وارد شود، توکن‌هایش را در فایل ورود، یعنی `.credentials.json` زیر `mcpOAuth`، نگه می‌دارد، نه در فهرست سرورها. ccam این توکن‌ها را کپی نمی‌کند. ورود کپی‌شده همان توکن تمدید ورود اصلی را دارد و سرور در نخستین تمدید این توکن را عوض می‌کند: در نتیجه همه دارندگان دیگر، از جمله `~/.claude` مبدأ، از آن سرور خارج می‌شوند. برای همین، برای هر سرور کپی‌شده‌ای که مبدأ به آن وارد شده، خط `sign-ins` در برنامه حساب‌هایی از گروه را فهرست می‌کند که باید خودشان با `/mcp` وارد شوند، و خلاصه پایانی هم همین را تکرار می‌کند. ورودی‌ای که توکن ندارد ورود شمرده نمی‌شود و در فهرست نمی‌آید؛ حسابی که از قبل ورود خودش را دارد و سروری که گروه تعریف خودش را برایش نگه می‌دارد هم فهرست نمی‌شوند. هیچ فایل ورودی نوشته نمی‌شود.

## ایمنی و موارد خاص

- مبدأ فقط خوانده می‌شود. هیچ فایلی در آن جابه‌جا، پیوند یا تغییر داده نمی‌شود و ccam هرگز در ورود مبدأ نمی‌نویسد، حتی در macOS که ممکن است ورود از Keychain خوانده شود.
- پیش از اینکه فایلی از گروه جایگزین شود، چه با `use mine`، چه با ادغام و چه با افزودن سرورهای MCP تازه به یک `mcp.json` موجود، نسخه گروه در `<group>/.ccam-backup/<time>/` ذخیره می‌شود. نام این پوشه برای هر اجرا یکتاست، پس دو اجرا در یک ثانیه نسخه‌های پشتیبان یکدیگر را رونویسی نمی‌کنند. خلاصه پایانی مسیر آن را چاپ می‌کند.
- با `--yes` در همه تعارض‌ها نسخه گروه می‌ماند و ccam می‌گوید چطور خودتان انتخاب کنید: همان فرمان را بدون `--yes` اجرا کنید.
- اگر چیزی تغییر نکند، ccam پیام `Nothing to copy.` را چاپ می‌کند؛ و اگر در همه تعارض‌ها نسخه گروه بماند، `Nothing to copy: the group keeps its own copies.` را.
- اگر کپی نیمه‌کاره شکست بخورد، ccam با `The source folder was not changed. Group files replaced so far are saved in` و بعد از آن مسیر پوشه پشتیبان متوقف می‌شود. اجرای دوباره فرمان، فایل‌هایی را که کامل کپی نشده‌اند کپی می‌کند.
- اگر چند گروه MCP را به اشتراک بگذارند، فرمانی که `ccam doctor`، `ccam ext` و `ccam mcp list` پیشنهاد می‌کنند به شکل `ccam migrate --mcp --group <a|b>` است.
- اگر مبدأ وجود نداشته باشد، فرمان با `no Claude Code folder at <path>. Give the folder to copy from: ccam migrate <folder>` تمام می‌شود.

## مطالب مرتبط

- [اشتراک‌گذاری بین حساب‌ها](/features/share)
- [بررسی و تعمیر](/features/doctor)
- [استفاده از چند حساب Claude Code روی یک رایانه](/guides/multiple-claude-code-accounts)
- [توضیح CLAUDE_CONFIG_DIR](/guides/claude-config-dir)
