---
title: "سرورهای MCP مشترک"
description: "با ccam mcp add، add-json، list، remove و import برای هر گروه یک فهرست سرور MCP نگه دارید که با --mcp-config به حساب‌ها می‌رسد یا در هر حساب همگام می‌شود."
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

با `ccam mcp` یک سرور MCP را یک بار برای همه حساب‌هایتان اضافه کنید و با `ccam mcp import` سروری را که درون یک نشست اضافه کرده‌اید با حساب‌های دیگر به اشتراک بگذارید. Claude Code سرورهای MCP کاربر را در `.claude.json` نگه می‌دارد، همان فایلی که ورود حساب هم در آن است؛ پس این فایل را نمی‌شود بین حساب‌ها به اشتراک گذاشت. ccam به‌جای آن، سرورهای مشترک را در فایل `mcp.json` گروه نگه می‌دارد و هنگام اجرا آن را به همه حساب‌های گروه می‌دهد.

## نحوه استفاده

`ccam mcp list` چیزی را تغییر نمی‌دهد و `--dry-run` را می‌پذیرد؛ `add`، `add-json`، `remove` و `import` این گزینه را نمی‌پذیرند و چیزی را تغییر نمی‌دهند. `-h` یا `--help` بعد از هر کدام، راهنمای همان فرمان را نشان می‌دهد.

### افزودن سرور

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

`ccam mcp add <name> -- <command>` یک سرور محلی (stdio) اضافه می‌کند: Claude Code فرمانی را که بعد از `--` آمده، همراه با آرگومان‌هایش، اجرا می‌کند. `-e` یا `--env KEY=VALUE` یک متغیر محیطی به آن فرمان می‌دهد و می‌توان آن را تکرار کرد.

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

`--url` سرور راه دوری اضافه می‌کند که Claude Code از راه شبکه به آن وصل می‌شود. `--transport` نحوه اتصال را تعیین می‌کند: `http` که پیش‌فرض است، یا `sse`. `--header 'Name: value'` با هر درخواست یک هدر HTTP، مثلاً یک توکن، می‌فرستد و می‌توان آن را تکرار کرد. `add` یا به فرمانی بعد از `--` نیاز دارد یا به `--url`؛ وگرنه با `a command to run (after --) or --url is required` شکست می‌خورد. `--header` فقط برای سرورهای `--url` است و `--env` فقط برای سرورهای فرمانی.

هر تغییر از اجرای بعدی هر حساب اعمال می‌شود؛ نشست‌های در حال اجرا همان سرورهایی را نگه می‌دارند که با آن‌ها شروع شده‌اند:

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

اگر نامی را اضافه کنید که گروه از قبل دارد، تعریفش جایگزین می‌شود و عبارت `updated` به‌جای `added` چاپ می‌شود. سرورها فقط وقتی به حسابی می‌رسند که حساب عضو آن گروه باشد و گروه MCP را به اشتراک بگذارد (`ccam group set <group> --add mcp`)؛ اگر گروه چنین نکند، `add` همین را می‌گوید.

### افزودن سرور از روی JSON

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

`ccam mcp add-json` همان قالب JSON را می‌پذیرد که `claude mcp add-json`. تعریف باید یک شیء با `command` یا `url` باشد.

### انتخاب گروه

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g` یا `--group` سرور را در گروه دیگری می‌گذارد. بدون آن، اگر فقط یک گروه باشد که حساب‌ها MCP را از راه آن به اشتراک می‌گذارند، `add`، `add-json` و `remove` همان را به کار می‌برند، وگرنه `default` را. `import` همیشه گروهی را به کار می‌برد که حساب MCP را از راه آن به اشتراک می‌گذارد و `list` همه گروه‌ها را نشان می‌دهد، پس `-g` روی این دو اثری ندارد.

### فهرست کردن و حذف سرورها

```sh
ccam mcp list
ccam mcp remove ctx
```

`ccam mcp list` سرورهای همه گروه‌ها را نشان می‌دهد:

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

زیر گروه‌ها، هر سروری را نام می‌برد که به حساب‌های دیگر نمی‌رسد:

- `only in account work: pg` برای سروری که حسابی برای خودش اضافه کرده است؛
- `only in account side, for /home/me/code/app only: notes` برای سروری که فقط برای یک پوشه اضافه شده است (`claude mcp add` معمولی؛ پایین‌تر را ببینید)؛
- `account work has its own …, used in its sessions in place of the group's` وقتی سرور خود یک حساب هم‌نام یکی از سرورهای گروه باشد؛
- `.mcp.json` همین پوشه، همراه با حساب‌هایی که هنوز تأییدش نکرده‌اند (`waiting for approval in`)؛
- سرورهایی که `in no account, only in ~/.claude.json (plain claude's)` هستند، همراه با فرمان [`ccam migrate --mcp`](/features/migrate) که آن‌ها را کپی می‌کند.

`ccam mcp remove ctx` سرور را از گروه حذف می‌کند، و همین‌طور از کپی‌هایی که اجراهای Remote Control در `.claude.json` حساب‌ها ساخته‌اند.

### اشتراک سرورهای خود یک حساب

```sh
ccam mcp import work
ccam mcp import work gh --force
```

`ccam mcp import work` سرورهایی را که فقط `work` دارد، از جمله سرورهایی که فقط برای یک پوشه دارد، به گروهی منتقل می‌کند که این حساب MCP را از راه آن به اشتراک می‌گذارد، و پس از گرفتن نسخه پشتیبان، آن‌ها را از `.claude.json` حساب حذف می‌کند. سروری که گروه نامش را برای تعریف دیگری به کار برده باشد کنار گذاشته می‌شود. `--force` به‌جای آن، پس از ذخیره `mcp.json` قدیمی، تعریف گروه را جایگزین می‌کند و `--keep-local` ورودی‌ها را در `.claude.json` حساب باقی می‌گذارد ([چطور](#leaving-and-joining)).

## سازوکار

فایل‌های مربوط:

- `~/.local/share/ccam/groups/<group>/mcp.json`: سرورهای مشترک به شکل `{"mcpServers": {…}}`، همان قالبی که `--mcp-config` می‌خواند. این فایل از راه یک فایل موقت و تغییر نام، با حالت `0600` نوشته می‌شود، چون ورودی‌های سرور اغلب کلید API دارند، و فقط زیر قفل `<group>/.mcp.json.lock`؛ پس اگر دو فرمان `ccam mcp add` هم‌زمان اجرا شوند، سرورهای هر دو حفظ می‌شوند.
- `~/.local/share/ccam/profiles/<name>/.claude.json`: فایل خود Claude Code که سرورهای حساب در آن است. ccam فقط مقدار `mcpServers` آن را می‌خواند و برای این کار فقط دنبال همین یک کلید می‌گردد؛ در مسیر اجرا هرگز کل فایل را تجزیه نمی‌کند.
- `~/.local/state/ccam/mcp/<name>/`: فایل `seen`، فایل `sync-stamp` (با هشی از هر کپی که ccam نوشته، تا کپی دست‌نخورده را از کپی‌ای که شما ویرایش کرده‌اید تشخیص دهد)، `sync-checked` (آخرین چیزی که راهبرد همگام‌سازی دیده)، `kept` (سرورهایی که حساب هنگام کنار گذاشتن اشتراک MCP نگه داشته) و نسخه‌های پشتیبان `.claude.json`.

دو راهبرد وجود دارد که `mcp_strategy` در `~/.config/ccam/config.toml` یکی از آن‌ها را تعیین می‌کند. پیش‌فرض، راهبرد پرچم است:

<!-- motion:mcp-flag -->

1. ccam گروه MCP حساب را پیدا می‌کند و با یک `stat`، بی‌آنکه `mcp.json` گروه را تجزیه کند، بررسی می‌کند که این فایل وجود دارد.
2. ccam آرگومان `--mcp-config=<path>` را درست بعد از `claude` و پیش از آرگومان‌های شما می‌گذارد، پس `--mcp-config` یا `--strict-mcp-config` خودتان همچنان روی آن اعمال می‌شوند.
3. ccam بررسی می‌کند `.claude.json` حساب از اجرای قبلی تغییر کرده است یا نه، و فقط در آن صورت سرورهایش را تجزیه می‌کند.
4. ccam جای خود را به Claude Code می‌دهد (`exec`).

آرگومان درست بعد از `claude` و پیش از آرگومان‌های شما می‌آید:

<!-- motion:launch-mcp -->

ccam مسیر را در قالب یک آرگومان، `--mcp-config=<path>`، می‌دهد، نه دو آرگومان. `--mcp-config` در Claude Code چند مقدار می‌گیرد، پس `claude --mcp-config a.json "prompt"` پرامپت را فایل پیکربندی دوم فرض می‌کرد و با `MCP config file not found` شکست می‌خورد. شکل یک‌آرگومانی جلوی این را می‌گیرد، پس پرامپت یا زیرفرمانی که بعد از آن بیاید درست کار می‌کند. ccam زیرفرمان Claude Code را همان‌طور از آرگومان‌ها تشخیص می‌دهد که خود Claude Code، یعنی از گزینه‌ها همراه با مقدارشان می‌گذرد، و هر جا Claude Code این پرچم را نپذیرد آن را نمی‌گذارد: برای `remote-control` یا `rc` (پایین‌تر)، برای فرمان نشست پس‌زمینه‌ای که اول بیاید (`attach`، `logs`، `stop`، `kill`، `respawn`، `rm`) و برای `ccam work mcp list`، `get` و `remove`. برای این سه، ccam به‌جای آن سرورهای گروه را در خطای استاندارد نام می‌برد:

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

همه زیرفرمان‌های دیگر و همه نشست‌ها این پرچم را دارند. Claude Code سرورهای `--mcp-config` را علاوه بر سرورهای خود حساب بارگذاری می‌کند؛ اگر نام‌ها یکی باشند، ورودی `.claude.json` برنده است. راهبرد پرچم فقط در این موارد در `.claude.json` می‌نویسد: برای Remote Control، وقتی حسابی اشتراک MCP را کنار می‌گذارد یا دوباره به آن می‌پیوندد ([پایین‌تر](#leaving-and-joining))، و برای `ccam mcp import`.

`claude remote-control` (`rc`) گزینه `--mcp-config` را نمی‌پذیرد و نشست‌هایش سرورها را فقط از `.claude.json` می‌خوانند. برای `ccam work rc`، ccam این پرچم را نمی‌گذارد و اگر در ترمینال باشید، می‌پرسد سرورهای گروه را با نسخه پشتیبان در `.claude.json` کپی کند یا نه، همان کاری که راهبرد `sync` می‌کند. تا کپی‌ای ساخته نشده این را می‌پرسد و بعد از آن فقط وقتی دوباره می‌پرسد که `mcp.json` گروه تغییر کند یا یکی از سرورهای کپی‌شده از بین رفته باشد ([Remote Control](/guides/remote-control#what-ccam-does)). چون چنین کپی‌ای در صورت یکی بودن نام‌ها بر `--mcp-config` برتری دارد، `ccam mcp add`، `add-json`، `remove` و `import` کپی‌هایی را هم که حساب‌های دیگر گروه دارند به‌روز می‌کنند:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

خط `✓ Updated` فقط وقتی نمایش داده می‌شود که کپی‌ای تغییر کرده باشد. کپی‌ای که نسخه قدیمی‌تری از ccam ساخته و کپی‌ای که پس از `ccam migrate` مانده هم به همین شکل به‌روز می‌شوند.

سروری که درون یک نشست با `claude mcp add` اضافه شود فقط در `.claude.json` همان حساب قرار می‌گیرد. `claude mcp add` معمولی از دامنه local استفاده می‌کند: سرور فقط برای همان حساب و فقط در همان پوشه بارگذاری می‌شود (`-s user` آن را در همه پوشه‌ها در دسترس آن حساب می‌گذارد). ccam نمی‌تواند این را در همان لحظه ببیند، چون Claude Code پیش‌تر جای فرایند ccam را گرفته است؛ برای همین در اجرای بعدی بررسی می‌کند. فایل `seen` زمان تغییر `.claude.json` و نام سرورهایی را که قبلاً گزارش شده‌اند نگه می‌دارد. اگر زمان فرق کند، ccam نام‌ها را با گروه مقایسه می‌کند و برای هر سرور تازه یک بار، بی‌آنکه منتظر ورودی بماند، راهنمایی چاپ می‌کند؛ در هر دو راهبرد:

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

این راهنما سرور خود حساب را هم که هم‌نام یکی از سرورهای گروه است نام می‌برد، چون در نشست‌های آن حساب، سرور خود حساب برنده است.

با `mcp_strategy = "sync"`، سرورها در `claude mcp list` و `/mcp` مثل سرورهای معمولی کاربر دیده می‌شوند و ccam پیش از اجرا آن‌ها را در `.claude.json` هر حساب می‌نویسد:

<!-- motion:mcp-sync -->

1. ccam زمان تغییر `mcp.json` گروه را با `sync-stamp` مقایسه می‌کند و `.claude.json` حساب را با آخرین چیزی که دیده بود. اگر هیچ‌کدام تغییر نکرده باشد، کار دیگری انجام نمی‌شود. وگرنه بررسی می‌کند همه سرورهای گروه هنوز در `.claude.json` باشند و هر کپی‌ای را که از بین رفته برمی‌گرداند (`put back group default's MCP servers that were gone from account work's .claude.json: ctx`).
2. قفل خود Claude Code را می‌گیرد، یعنی پوشه `.claude.json.lock` کنار فایل که با `mkdir` ساخته می‌شود. حداکثر ۲ ثانیه صبر می‌کند و قفل قدیمی‌تر از ۱۰ ثانیه را رهاشده در نظر می‌گیرد، همان‌طور که کتابخانه قفل Claude Code می‌کند.
3. `.claude.json` فعلی را در `backups/` درون پوشه وضعیت ذخیره می‌کند و ۵ نسخه آخر را نگه می‌دارد.
4. همه سرورهای گروه را در `mcpServers` می‌گذارد، سرورهایی را که قبلاً نوشته و گروه دیگر ندارد حذف می‌کند و فقط اگر چیزی تغییر کرده باشد، فایل را به شکل اتمی و با همان حالت اصلی‌اش می‌نویسد. فقط کپی‌هایی را تغییر می‌دهد یا حذف می‌کند که خودش نوشته و از آن پس کسی به آن‌ها دست نزده است. اگر حساب سروری از خودش با همان نام یکی از سرورهای گروه داشته باشد، ccam سرور حساب را نگه می‌دارد و یک بار این را می‌گوید: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`.
5. نشانه تازه را با هش هر کپی ثبت می‌کند و Claude Code بدون `--mcp-config` شروع می‌شود.

اگر نشستی از آن حساب در حال اجرا باشد، هر طور هم که Claude Code شروع شده باشد، ccam همگام‌سازی را انجام نمی‌دهد و `ccam: account work is already running, skipping MCP sync` را نشان می‌دهد، چون Claude Code هنگام اجرا `.claude.json` را بازنویسی می‌کند. اگر همگام‌سازی شکست بخورد، `ccam: MCP sync failed (launching anyway): …` چاپ می‌شود و اجرا با این حال ادامه پیدا می‌کند.

### کنار گذاشتن اشتراک و پیوستن دوباره

حسابی که اشتراک MCP را کنار می‌گذارد (`ccam group leave`، `ccam group set --remove mcp`، `ccam group remove --leave`) سرورهای گروه را نگه می‌دارد: برنامه آن‌ها را با نسخه پشتیبان در `.claude.json` حساب کپی می‌کند و سرورهای خود حساب که همان نام‌ها را دارند دست‌نخورده می‌مانند. با `--fresh` هیچ سروری به حساب نمی‌رسد و برنامه سرورهایی را فهرست می‌کند که دیگر بارگذاری نمی‌شوند. وقتی حساب دوباره به گروهی بپیوندد که این سرورها را دارد، کپی‌های نگه‌داشته‌ای که کسی تغییرشان نداده حذف می‌شوند تا ویرایش‌های بعدی گروه به حساب برسد.

`ccam mcp import` سرورهای خود یک حساب را به گروهش منتقل می‌کند:

<!-- motion:mcp-import -->

ccam سرورهای حساب را می‌خواند، چه سرورهای خودش و چه سرورهایی که فقط برای یک پوشه دارد، و هر کدام را با سرور هم‌نامش در گروه مقایسه می‌کند؛ ترتیب کلیدها و فاصله‌ها در این مقایسه اهمیتی ندارند. سرور یک پوشه به سرور گروه برای همه پوشه‌ها تبدیل می‌شود (`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`)؛ اگر یک نام برای دو پوشه دو تعریف متفاوت داشته باشد، ccam آن را نمی‌پذیرد. سرورهای پلاگین پیشنهاد نمی‌شوند، چون خود پلاگین آن‌ها را می‌آورد. سروری که گروه ندارد یا با همان تعریف دارد کپی می‌شود. سروری که تعریفش فرق دارد کنار گذاشته می‌شود، چون همه حساب‌های دیگر تعریف گروه را به کار می‌برند:

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

با `--force` سرور گروه جایگزین می‌شود و `mcp.json` قبلی پیش از آن در `.ccam-backup/<time>/mcp.json` درون پوشه گروه ذخیره می‌شود. بعد ccam ورودی‌های کپی‌شده را از `.claude.json` حساب حذف می‌کند: ورودی‌های خود حساب و ورودی‌های پوشه را یک‌جا، زیر همان قفل و پس از گرفتن نسخه پشتیبان در پوشه وضعیت. ccam از لحظه خواندن `mcp.json` گروه تا حذف این ورودی‌ها آن را قفل نگه می‌دارد تا در این فاصله کسی سرور را از گروه حذف نکند. این کار لازم است، چون اگر نام‌ها یکی باشند، ورودی حساب بر ورودی گروه برتری دارد. با `--keep-local`، ورودی‌ها در `.claude.json` حساب می‌مانند.

## ایمنی و موارد خاص

- **ورودها.** سرورهایی که با OAuth وارد می‌شوند توکن‌هایشان را در `.credentials.json` هر حساب (`mcpOAuth`) نگه می‌دارند، نه در فهرست سرورها؛ پس اشتراک یک سرور، ورود آن را مشترک نمی‌کند. در هر حساب یک بار با `/mcp` وارد شوید. ccam هرگز ورودها را کپی نمی‌کند و [`ccam migrate`](/features/migrate) هم کپی نمی‌کند: توکن تمدیدی که کپی شود، ورود همه دارندگان دیگرش را باطل می‌کند. [`ccam ext`](/features/ext) و `ccam doctor` سرورهایی را نام می‌برند که حسابی واردشان نشده ولی حساب دیگری وارد شده است، و `ccam next --continue` می‌گوید حساب تازه کدام‌ها را ندارد. هیچ فایل ورودی هرگز به گروه نمی‌رسد.
- **حساب‌های در حال اجرا.** `import` سرورها را در گروه کپی می‌کند، اما به ورودی‌های خود حسابی که در حال اجراست دست نمی‌زند و این را می‌گوید؛ بعد از پایان نشست دوباره اجرایش کنید. همگام‌سازی از حساب‌های در حال اجرا می‌گذرد. هر دو، نشست‌های Claude Code را که بدون ccam شروع شده‌اند هم تشخیص می‌دهند.
- **کپی‌های Remote Control.** ccam به کپی حسابی که در حال اجراست دست نمی‌زند: `Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` با `mcp_strategy = "sync"` نیازی به به‌روزرسانی نیست، چون هر اجرا خودش همگام‌سازی می‌کند.
- **فایل‌های خراب.** اگر `.claude.json` یک JSON معتبر نباشد، همگام‌سازی به آن دست نمی‌زند و خطا را گزارش می‌کند. اگر قفل در ۲ ثانیه گرفته نشود، ccam پیام `could not lock … (Claude Code is writing the file)` را گزارش می‌کند.
- **حساب‌هایی که MCP را به اشتراک نمی‌گذارند.** `import` کار را رد می‌کند و می‌گوید اول حساب را به گروهی ببرید که MCP را به اشتراک می‌گذارد (`ccam group join <group> side`).
- **نام گروه.** `-g` فقط نام گروه می‌گیرد؛ این نام به پوشه‌ای زیر `groups/` تبدیل می‌شود، پس نام‌هایی مانند `../x` پذیرفته نمی‌شوند.

## مطالب مرتبط

- [اشتراک‌گذاری بین حساب‌ها](/features/share)
- [کپی کردن پیکربندی موجود](/features/migrate)
- [استفاده از Remote Control با ccam](/guides/remote-control)
- [مرجع فرمان‌ها](/docs/commands)
