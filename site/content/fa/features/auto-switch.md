---
title: "جابه‌جایی خودکار حساب"
description: "با روشن بودن auto_switch، ccam نشست Claude Code را که در سقف مصرف متوقف شده به حساب دیگری که ظرفیت دارد می‌برد و گفتگو را همان‌جا ادامه می‌دهد."
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

با `auto_switch = true` (در Linux و macOS)، وقتی Claude Code نشستی را در سقف مصرف متوقف می‌کند، ccam خودش آن نشست را به حساب دیگری می‌برد و گفتگو بی‌آنکه فرمانی بدهید همان‌جا ادامه پیدا می‌کند. این قابلیت به‌طور پیش‌فرض خاموش و هنوز آزمایشی است و روشن کردنش ممکن است شرایط طرح شما را نقض کند ([پایین‌تر](#anthropic-s-terms)). بدون آن، خودتان با `ccam next --continue` یا `/ccam:switch` حساب را عوض می‌کنید ([ادامه کار هنگام رسیدن به سقف](/features/next)).

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**صندلی‌های Team و Enterprise.** روی صندلی‌های Team و Enterprise، `auto_switch` کار شما را به صندلی دیگری از همان سازمان می‌برد و این ممکن است شرایط Anthropic را نقض کند. پیش از آنکه به آن تکیه کنید، [پرسش‌های متداول](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) را بخوانید و موضوع را با سازمانتان و Anthropic در میان بگذارید.

## روشن کردن

1. [پلاگین ccam](/docs/install#claude-code-plugin) را در همه حساب‌ها روشن کنید و از Claude Code 2.1.214 یا جدیدتر استفاده کنید؛ این نسخه‌ها شناسه فرایند خود را به هوک پلاگین می‌دهند (`CLAUDE_PID`).
2. در [داشبورد](/features/dashboard) زبانه Settings را باز کنید، `auto_switch` را انتخاب کنید، `Enter` را بزنید و تأیید کنید؛ یا خودتان تنظیم را در بالای `config.toml` اضافه کنید، بالاتر از نخستین `[[group]]`، `[[profile]]` یا `[[folder]]`:

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. نشست‌های تازه را از راه ccam باز کنید: با `ccam <name>`، یک میان‌بر یا داشبورد. `auto_switch` [رله](/features/next#relay) را هم روشن می‌کند؛ پس ccam به‌جای اینکه جای خود را به Claude Code بدهد، کنار هر نشست تعاملی در حال اجرا می‌ماند. هزینه‌اش یک فرایند ccam منتظر به ازای هر نشست است.
4. `ccam doctor` را اجرا کنید. تا وقتی `auto_switch` روشن است، درباره حساب‌هایی که پلاگین ccam ندارند و نسخه‌های Claude Code قدیمی‌تر از 2.1.214 هشدار می‌دهد و اگر حساب‌ها صندلی سازمانی باشند، قاعده Anthropic درباره صندلی‌ها را یادآوری می‌کند ([بررسی‌ها](/features/doctor)).

در Windows، ccam این تنظیم را نادیده می‌گیرد و `ccam doctor` هم همین را می‌گوید. آنجا با `relay = true` همچنان می‌توانید با `/ccam:switch` و `/exit` گفتگو را به حساب دیگری ببرید.

## هنگام رسیدن به سقف چه می‌شود

1. Claude Code نوبتی از گفتگو را در سقف مصرف متوقف می‌کند. هوک پلاگین حساب دیگری را که ظرفیت دارد انتخاب می‌کند و Claude Code را می‌بندد.
2. ccam که کنار نشست در حال اجراست، در ترمینال‌هایی که اعلان دسکتاپ را پشتیبانی می‌کنند اعلانی نشان می‌دهد، مثل `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`
3. ccam خط اول نمونه بالا را چاپ می‌کند و `ccam next --continue` را برای همان نشست با حساب انتخاب‌شده اجرا می‌کند. این فرمان دو خط دیگر را چاپ می‌کند و Claude Code را با گزینه‌ها، حالت مجوز، سطح تلاش و عامل همان نشست اجرا می‌کند، درست مثل رله.
4. نشست تازه با پیامی ثابت شروع می‌شود. این تنها پیامی است که جابه‌جایی از طرف شما می‌فرستد (جابه‌جایی پس از `/ccam:switch` هیچ پیامی نمی‌فرستد):

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

اگر یک subagent به سقف رسیده باشد، به‌جای آن این پیام می‌آید، چون subagentها، workflowها و فرمان‌های پس‌زمینه همراه نشست قبلی متوقف شده‌اند:

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

اگر حساب تازه هم به سقفش برسد، همین اتفاق آنجا هم می‌افتد. ثبت‌های سقف مصرف نمی‌گذارند این زنجیره پیش از بازنشانی به حسابی برگردد؛ پس وقتی همه حساب‌ها پر باشند، نشست روی آخرین حساب می‌ماند.

اگر جابه‌جایی شروع شده باشد و بخواهید متوقفش کنید، وقتی Claude Code دارد بسته می‌شود Ctrl+C را بزنید: ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## ccam چه وقت نشست را جابه‌جا می‌کند

ccam فقط وقتی نشستی را جابه‌جا می‌کند که همه این شرط‌ها برقرار باشند:

1. ccam نشست را در ترمینال، بدون [`--no-auto-switch`](#keep-one-session-on-its-account)، راه انداخته باشد و کنارش در حال اجرا بماند. این شرط برای نشست‌های تعاملی‌ای برقرار است که پس از روشن کردن `auto_switch` باز می‌کنید. نشستی که پیش از آن یا با نسخه قدیمی‌تری از ccam باز شده باشد، اعلانی می‌گیرد که با این جمله تمام می‌شود: ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` نشست‌های بدون حضور کاربر (اجراهای `-p` و نشست‌های پس‌زمینه)، `claude remote-control` و Claude Code اجراشده بدون ccam هرگز جابه‌جا نمی‌شوند.
2. پلاگین ccam در حساب روشن باشد و حساب با Claude Code 2.1.214 یا جدیدتر اجرا شود.
3. Claude Code درخواست ردشده را همراه با زمان بازنشانی‌اش در گفتگو نوشته باشد و این درخواست به سقف ۵ ساعته، هفتگی، Opus، Sonnet یا Fable همان حساب مربوط باشد.
   - وقتی یک مدل Fable سهمیه هفتگی‌اش را تمام کرده باشد، Claude Code پیام `You've hit your Fable limit` یا `You're out of usage credits` را نشان می‌دهد و درخواست ردشده هفته Fable را نام می‌برد. این همان سقف Fable است و حساب بعدی باید در هفته Fable خودش ظرفیت داشته باشد.
   - سقف هزینه، تمام شدن اعتبار مصرف در هر درخواست دیگر، توقفی که سازمان تعیین کرده، محدودسازی کوتاه سرور و محدودیت نرخ کلید API هرگز نشست را جابه‌جا نمی‌کنند.
   - سقفی که subagent یا عامل workflow به آن برسد هم شمرده می‌شود، حتی وقتی گفتگوی اصلی فقط منتظر آن است. اگر این سقف، سقف هفتگی Opus، Sonnet یا Fable باشد، نشست فقط وقتی جابه‌جا می‌شود که خود گفتگو با همان مدل اجرا شود.
4. ccam طرح حساب را بداند، از `.claude.json` آن یا از آنچه `ccam login` ثبت کرده است. اگر نداند، اعلان با `ccam does not know personal's plan, so auto_switch leaves this session.` تمام می‌شود.
5. نشست به Remote Control وصل نباشد. نشست با حساب دیگر دوباره به برنامه‌ای که از آن کنترلش می‌کنید وصل نمی‌شد؛ پس سر جایش می‌ماند و اعلان هم همین را می‌گوید.
6. سقف بیش از ۱۵ دقیقه دیگر بازنشانی شود. اگر انتظار کوتاه‌تر باشد، ccam نشست را به Claude Code می‌سپارد: `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. پس از رسیدن به سقف، پرامپتی تایپ نکرده باشید.
8. حساب دیگری ظرفیت داشته باشد ([پایین‌تر](#which-account-it-moves-to)).

## نشست به کدام حساب می‌رود

ccam مثل [`ccam next --auto`](/docs/account-selection#choosing-by-usage) انتخاب می‌کند، با `auto_max_usage`، `auto_strategy` و مدل گفتگو، آن هم فقط از میان حساب‌های هم‌نوع با حسابی که از آن می‌روید: صندلی دیگری از همان سازمان Team یا Enterprise، یا طرح شخصی دیگری (Pro یا Max). `cross_org` و `--cross-org` اینجا اثری ندارند. علاوه بر این، حساب مقصد باید با ورودی وارد شده باشد که Claude Code بتواند تمدیدش کند، طرحی داشته باشد که ccam آن را می‌شناسد، اعتبار مصرفش خاموش باشد، در Claude Code به این پوشه اعتماد کرده باشد و اگر گفتگو در قالب یک عامل اجرا می‌شود، آن عامل در هر دو حساب مشترک باشد. صفحه [ccam چگونه حساب را انتخاب می‌کند](/docs/account-selection#when-auto-switch-chooses) همه شرط‌ها را فهرست می‌کند.

پنجره‌ای که [ثبت سقف مصرف](/features/usage#the-limit-record) دارد پر شمرده می‌شود، و حسابی که نشست دیگری در ۲ دقیقه گذشته به آن رفته است پس از بقیه می‌آید.

## وقتی چیزی جابه‌جا نمی‌شود

وقتی هیچ حساب دیگری ظرفیت نداشته باشد، چیزی جابه‌جا نمی‌شود: Claude Code مثل همیشه خودش با سقف کنار می‌آید، یعنی در نشست منتظر می‌ماند یا گزینه‌هایش را پیشنهاد می‌دهد. اعلان می‌گوید کدام حساب زودتر از همه آزاد می‌شود، برای نمونه `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` برای صندلی‌ها می‌گوید `None of your other accounts in Acme has room now`.

اگر شرط‌های دیگری که حساب مقصد باید داشته باشد همه حساب‌های دارای ظرفیت را کنار بگذارند، اعلان حساب و دلیل را نام می‌برد:

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

هوک از تنظیم `agent` می‌فهمد که گفتگو در قالب یک عامل اجرا می‌شود، یا از سطری که نام عامل را دارد و Claude Code گاه‌به‌گاه و هنگام پایان نشست در گفتگو می‌نویسد. اگر تا آن لحظه فقط `--agent` نشست نام عامل را آورده باشد و حساب انتخاب‌شده عامل‌ها را به اشتراک نگذارد، `ccam next --continue` چیزی را اجرا نمی‌کند و یادداشت را نگه می‌دارد، و اعلان دسکتاپ دومی می‌گوید ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` خطایی که در خطای استاندارد چاپ می‌شود این را هم اضافه می‌کند: ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``.

## نگه داشتن یک نشست روی یک حساب

جابه‌جایی Claude Code را دوباره راه‌اندازی می‌کند و عامل‌ها و workflowهایی که در آن لحظه در حال اجرا هستند متوقف می‌شوند. برای کاری که باید در یک نشست و روی یک حساب بماند، مثل یک اسکن امنیتی طولانی، نشست را با `--no-auto-switch` شروع کنید:

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

این گزینه پیش از نام حساب می‌آید، پس میان‌بری مثل `ccwork` نمی‌تواند آن را بگیرد؛ به جای آن `ccam --no-auto-switch work` را به کار ببرید. این گزینه فقط برای همان نشست برقرار است: `auto_switch` برای بقیه روشن می‌ماند. نمی‌توانید آن را به نشستی که در حال اجراست اضافه کنید: `/exit` را تایپ کنید و سپس گفتگو را با فرمان دوم از سر بگیرید.

هنگام رسیدن به سقف مصرف، نشست همان‌جا که هست می‌ماند و اعلان هم همین را می‌گوید: `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` سپس Claude Code خودش با سقف کنار می‌آید؛ از نسخه 2.1.234 به بعد در نشست منتظر می‌ماند و پس از بازنشانی سقف ۵ ساعته ادامه می‌دهد، مگر اینکه نشست به Remote Control وصل باشد: در این صورت پس از بازنشانی یک پرامپت بفرستید. ccam سقف را مثل همیشه ثبت می‌کند، پس انتخاب‌های خودکار تا آن زمان از این حساب می‌گذرند.

همچنان می‌توانید خودتان با `/ccam:switch` یا `ccam next --continue` گفتگو را جابه‌جا کنید. پس از `/ccam:switch`، رله نشست را روی حساب تازه هم با `--no-auto-switch` شروع می‌کند؛ `ccam next --continue` آن را بدون این گزینه شروع می‌کند. `--no-auto-switch` و `--fallback` با هم کار نمی‌کنند.

## هزینه جابه‌جایی

- Claude Code دوباره راه‌اندازی می‌شود و این چند ثانیه طول می‌کشد.
- شل‌های پس‌زمینه، سرورهای توسعه و عامل‌هایی که Claude راه انداخته بود همراه نشست قبلی متوقف می‌شوند.
- حساب تازه با نخستین پاسخش کل گفتگو را دوباره می‌خواند، درست مثل [`ccam next --continue`](/features/next#continue)، و ccam می‌گوید گفتگو چقدر بزرگ است. جابه‌جایی هرگز از [`--brief`](/features/next#brief) استفاده نمی‌کند.

## کارهایی که هرگز نمی‌کند

`auto_switch` هرگز پیش از آنکه Claude Code رسیدن به سقف را گزارش کند حساب را عوض نمی‌کند، هرگز مصرف شما را در پس‌زمینه زیر نظر نمی‌گیرد و هرگز ورودی را کپی، تمدید یا به جای دیگری منتقل نمی‌کند.

## شرایط Anthropic

روی صندلی‌های Team و Enterprise، `auto_switch` کار شما را به صندلی دیگری از همان سازمان می‌برد. مرکز راهنمای Anthropic می‌گوید «Each seat on a Team plan is assigned to one named individual, and only that person may use it» (هر صندلی طرح Team به یک فرد مشخص داده می‌شود و فقط همان شخص می‌تواند از آن استفاده کند) و «Users can't route their work through another user's account to use that user's remaining usage» (کاربران نمی‌توانند کارشان را با حساب کاربر دیگری پیش ببرند تا از سهمیه باقی‌مانده او استفاده کنند) ([طرح‌های Team](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129)؛ و همین‌طور برای [طرح‌های Enterprise](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)).

برای طرح‌های شخصی (Pro و Max)، شرایط Anthropic روشن نمی‌کند که حساب‌های خودتان می‌توانند هنگام رسیدن به سقف خودکار جای یکدیگر را بگیرند یا نه. [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) دسترسی به خدمات را «through automated or non-human means, whether through a bot, script, or otherwise» (با ابزارهای خودکار یا غیرانسانی، چه با ربات، چه با اسکریپت و چه به هر روش دیگر) ممنوع می‌کند، مگر اینکه Anthropic صراحتاً اجازه دهد؛ و جابه‌جایی یکی از پیام‌های ثابت بالا را از طرف شما می‌فرستد. [Usage Policy](https://www.anthropic.com/legal/aup) که از ۱۲ نوامبر ۲۰۲۶ لازم‌الاجراست، «Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products» (دور زدن عمدی قابلیت‌ها، محدودیت‌ها یا سازوکارهای حفاظتی محصولات ما، یا اختلال عمدی در آن‌ها) را در فهرست کارهای ممنوع آورده است.

ccam ادعا نمی‌کند که `auto_switch` با این شرایط سازگار است. روشن کردنش تصمیم خود شماست و خطرش هم با خودتان است: اگر Anthropic به این نتیجه برسد که شرایط نقض شده است، ممکن است حسابی را، یا دسترسی یک سازمان Team یا Enterprise را، معلق کند.

## مطالب مرتبط

- [ادامه کار هنگام رسیدن به سقف](/features/next)
- [ccam چگونه حساب را انتخاب می‌کند](/docs/account-selection)
- [مصرف همه حساب‌ها](/features/usage)
- [بررسی و تعمیر](/features/doctor)
