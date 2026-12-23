---
title: "اکاؤنٹ کی خودکار تبدیلی"
description: "auto_switch آن ہو تو ccam استعمال کی حد پر رکا ہوا Claude Code سیشن آپ کے کسی دوسرے اکاؤنٹ پر لے جاتا ہے جس میں گنجائش ہو، اور گفتگو وہیں جاری رکھتا ہے۔"
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

`auto_switch = true` کے ساتھ (Linux اور macOS)، جب Claude Code کسی سیشن کو استعمال کی حد پر روک دے تو ccam اس سیشن کو خود ہی کسی دوسرے اکاؤنٹ پر لے جاتا ہے، اور گفتگو وہاں آپ کی کسی کمانڈ کے بغیر جاری رہتی ہے۔ یہ سہولت ڈیفالٹ طور پر بند ہے اور ابھی تجرباتی ہے، اور اسے آن کرنا آپ کے پلان کی شرائط کے خلاف ہو سکتا ہے ([نیچے](#anthropic-s-terms))۔ اس کے بغیر آپ اکاؤنٹ خود `ccam next --continue` یا `/ccam:switch` سے بدلتے ہیں ([حد پر کام جاری رکھنا](/features/next))۔

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**Team اور Enterprise سیٹیں۔** Team اور Enterprise سیٹوں پر `auto_switch` آپ کا کام اسی تنظیم کی کسی دوسری سیٹ پر منتقل کرتا ہے، جو Anthropic کی شرائط کی خلاف ورزی ہو سکتی ہے۔ اس پر بھروسہ کرنے سے پہلے [عام سوالات](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) پڑھیں اور اپنی تنظیم اور Anthropic سے پوچھ لیں۔

## اسے آن کرنا

1. ہر اکاؤنٹ میں [ccam پلگ اِن](/docs/install#claude-code-plugin) آن کریں، اور Claude Code 2.1.214 یا اس کے بعد کا ورژن استعمال کریں، جو پلگ اِن کے ہُک کو اپنی پروسیس ID دیتا ہے (`CLAUDE_PID`)۔
2. [ڈیش بورڈ](/features/dashboard) میں Settings ٹیب کھولیں، `auto_switch` کو منتخب کریں، `Enter` دبائیں اور تصدیق کریں؛ یا یہ سیٹنگ خود `config.toml` میں سب سے اوپر لکھیں، پہلے `[[group]]`، `[[profile]]` یا `[[folder]]` سے بھی اوپر:

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. نئے سیشنز ccam سے شروع کریں: `ccam <name>`، کسی شارٹ کٹ یا ڈیش بورڈ سے۔ `auto_switch` [ریلے](/features/next#relay) کو بھی آن کر دیتا ہے، اس لیے ccam خود کو Claude Code سے بدلنے کے بجائے ہر انٹرایکٹو سیشن کے ساتھ ساتھ چلتا رہتا ہے۔ اس کے لیے ہر سیشن کے ساتھ ccam کا ایک پروسیس انتظار میں چلتا رہتا ہے۔
4. `ccam doctor` چلائیں۔ جب تک `auto_switch` آن ہو، یہ ان اکاؤنٹس کے بارے میں خبردار کرتا ہے جن میں ccam پلگ اِن نہیں، اور 2.1.214 سے پرانے Claude Code ورژنز کے بارے میں بھی؛ سیٹوں کے لیے یہ Anthropic کا سیٹ والا اصول بھی دہراتا ہے ([جانچ کی تفصیل](/features/doctor))۔

Windows پر یہ سیٹنگ نظر انداز ہوتی ہے، اور `ccam doctor` یہ بات بتا دیتا ہے۔ وہاں `relay = true` کے ساتھ `/ccam:switch` اور `/exit` اب بھی گفتگو کو دوسرے اکاؤنٹ پر لے جاتے ہیں۔

## حد پر کیا ہوتا ہے

1. Claude Code کی کوئی باری استعمال کی حد پر رک جاتی ہے۔ پلگ اِن کا ہُک گنجائش والا کوئی دوسرا اکاؤنٹ چنتا ہے اور Claude Code کو بند کر دیتا ہے۔
2. سیشن کے ساتھ ساتھ چلنے والا ccam ڈیسک ٹاپ اطلاع دکھاتا ہے (جن ٹرمینلز میں یہ سہولت ہو)، جیسے `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`
3. ccam اوپر والی مثال کی پہلی لائن پرنٹ کرتا ہے اور اس سیشن کے لیے چنے گئے اکاؤنٹ سے `ccam next --continue` چلاتا ہے۔ یہ کمانڈ باقی دو لائنیں پرنٹ کرتی ہے اور Claude Code کو سیشن کے آپشنز، اجازتوں کے موڈ، effort لیول اور ایجنٹ کے ساتھ شروع کرتی ہے، بالکل جیسے ریلے کرتا ہے۔
4. نیا سیشن ایک طے شدہ پیغام سے شروع ہوتا ہے؛ منتقلی آپ کی طرف سے بس یہی ایک پیغام بھیجتی ہے (`/ccam:switch` کے بعد ہونے والی منتقلی کچھ نہیں بھیجتی):

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

اگر حد کسی subagent کو لگی ہو تو پیغام اس کی جگہ یہ ہوتا ہے، کیونکہ subagents، ورک فلوز اور پس منظر میں چلنے والی کمانڈز پرانے سیشن کے ساتھ ہی رک گئی تھیں:

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

اگر نیا اکاؤنٹ بھی اپنی حد تک پہنچ جائے تو وہاں بھی یہی ہوتا ہے۔ حد کے ریکارڈ اس سلسلے کو کسی اکاؤنٹ پر اس کے ری سیٹ سے پہلے واپس جانے نہیں دیتے، اس لیے جب ہر اکاؤنٹ بھر جائے تو سیشن آخری اکاؤنٹ پر ہی رہتا ہے۔

شروع ہو چکی منتقلی روکنی ہو تو Claude Code کے بند ہوتے وقت Ctrl+C دبائیں: ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## ccam سیشن کب منتقل کرتا ہے

ccam سیشن صرف تب منتقل کرتا ہے جب یہ ساری شرطیں پوری ہوں:

1. سیشن ccam نے ٹرمینل میں [`--no-auto-switch`](#keep-one-session-on-its-account) کے بغیر شروع کیا ہو اور ccam اس کے ساتھ ساتھ چل رہا ہو۔ `auto_switch` آن کرنے کے بعد آپ جو انٹرایکٹو سیشنز شروع کریں، ان پر یہ شرط پوری ہوتی ہے۔ جو سیشن اس سے پہلے، یا ccam کے کسی پرانے ورژن کے تحت شروع ہوا ہو، اسے ایک اطلاع ملتی ہے جس کے آخر میں لکھا ہوتا ہے ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` بغیر نگرانی کے چلنے والے سیشنز (`-p` رنز اور بیک گراؤنڈ سیشنز)، `claude remote-control` اور ccam کے بغیر شروع کیا گیا Claude Code کبھی منتقل نہیں ہوتے۔
2. اکاؤنٹ میں ccam پلگ اِن آن ہو اور وہ Claude Code 2.1.214 یا اس کے بعد کا ورژن چلاتا ہو۔
3. Claude Code نے رد کی گئی درخواست، اس کے ری سیٹ کے وقت کے ساتھ، گفتگو میں لکھی ہو، اور وہ اس اکاؤنٹ کی 5 گھنٹے، ہفتہ وار، Opus، Sonnet یا Fable کی حد کی وجہ سے رد ہوئی ہو۔
   - جب کوئی Fable ماڈل اپنا ہفتہ وار کوٹا ختم کر چکا ہو تو Claude Code کہتا ہے `You've hit your Fable limit` یا `You're out of usage credits`، اور رد کی گئی درخواست میں Fable کے ہفتے کا ذکر ہوتا ہے۔ یہی Fable کی حد ہے، اور اگلے اکاؤنٹ کے اپنے Fable ہفتے میں گنجائش ہونی چاہیے۔
   - خرچ کی حد، کسی اور درخواست پر استعمال کے کریڈٹس کا ختم ہونا، کسی تنظیم کی لگائی ہوئی روک، سرور کی رکاوٹ اور کسی API key کی ریٹ لمٹ، ان میں سے کوئی بھی سیشن منتقل نہیں کرتا۔
   - کسی subagent یا ورک فلو ایجنٹ کی حد بھی شمار ہوتی ہے، چاہے مرکزی گفتگو صرف اس کا انتظار کر رہی ہو۔ اگر یہ Opus، Sonnet یا Fable کی ہفتہ وار حد ہو تو سیشن صرف تب منتقل ہوتا ہے جب گفتگو خود اسی ماڈل پر چل رہی ہو۔
4. ccam کو اکاؤنٹ کا پلان معلوم ہو، اس کی `.claude.json` سے یا اس ریکارڈ سے جو `ccam login` نے رکھا۔ ورنہ اطلاع کے آخر میں لکھا ہوتا ہے `ccam does not know personal's plan, so auto_switch leaves this session.`
5. سیشن Remote Control سے جڑا ہوا نہ ہو۔ دوسرے اکاؤنٹ پر جا کر یہ اس ایپ سے دوبارہ نہیں جڑے گا جس سے آپ اسے چلاتے ہیں، اس لیے سیشن وہیں رہتا ہے، اور اطلاع یہ بات بتا دیتی ہے۔
6. حد ری سیٹ ہونے میں 15 منٹ سے زیادہ باقی ہوں۔ اس سے کم انتظار ہو تو ccam سیشن Claude Code پر چھوڑ دیتا ہے: `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. حد لگنے کے بعد آپ نے کوئی پرامپٹ نہ لکھا ہو۔
8. کسی دوسرے اکاؤنٹ میں گنجائش ہو ([نیچے](#which-account-it-moves-to))۔

## سیشن کس اکاؤنٹ پر جاتا ہے

ccam اسی طرح چنتا ہے جیسے [`ccam next --auto`](/docs/account-selection#choosing-by-usage)، یعنی `auto_max_usage`، `auto_strategy` اور گفتگو کے ماڈل کو دیکھ کر، اور صرف ان اکاؤنٹس میں سے جو چھوڑے جانے والے اکاؤنٹ کی قسم کے ہوں: اسی Team یا Enterprise تنظیم کی کوئی دوسری سیٹ، یا کوئی دوسرا ذاتی پلان (Pro یا Max)۔ `cross_org` اور `--cross-org` یہاں لاگو نہیں ہوتے۔ اس کے علاوہ ضروری ہے کہ اکاؤنٹ ایسے لاگ اِن سے لاگ اِن ہو جس کی تجدید Claude Code کر سکے، اس کا پلان ccam کو معلوم ہو، اس کے استعمال کے کریڈٹس بند ہوں، اس نے Claude Code میں اس فولڈر پر بھروسہ کیا ہو، اور اگر گفتگو کسی ایجنٹ کے طور پر چل رہی ہو تو وہ یہ ایجنٹ بھی شیئر کرتا ہو۔ ساری شرطیں [ccam اکاؤنٹ کیسے چنتا ہے](/docs/account-selection#when-auto-switch-chooses) میں درج ہیں۔

جس ونڈو کا [حد کا ریکارڈ](/features/usage#the-limit-record) موجود ہو وہ بھری ہوئی مانی جاتی ہے، اور جس اکاؤنٹ پر پچھلے 2 منٹ میں کوئی دوسرا سیشن منتقل ہوا ہو، اس کی باری باقی اکاؤنٹس کے بعد آتی ہے۔

## جب کچھ منتقل نہیں ہوتا

جب کسی دوسرے اکاؤنٹ میں گنجائش نہ ہو تو کچھ منتقل نہیں ہوتا: Claude Code حد کو معمول کے مطابق سنبھالتا ہے، یعنی سیشن میں انتظار کرتا ہے یا اپنے آپشنز سامنے رکھتا ہے۔ اطلاع بتاتی ہے کہ کون سا اکاؤنٹ سب سے پہلے خالی ہوگا، مثلاً `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` سیٹوں کے لیے اطلاع میں لکھا ہوتا ہے `None of your other accounts in Acme has room now`۔

جب اوپر بتائی گئی آخری شرطیں گنجائش والے ہر اکاؤنٹ کو باہر کر دیں تو اطلاع اکاؤنٹ کا نام اور وجہ بتاتی ہے:

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

ہُک کو گفتگو کے کسی ایجنٹ کے طور پر چلنے کا پتا دو جگہوں سے چلتا ہے: `agent` سیٹنگ سے، یا اس اندراج سے جس میں ایجنٹ کا نام ہوتا ہے اور جسے Claude Code وقتاً فوقتاً اور سیشن ختم ہونے پر گفتگو میں لکھتا ہے۔ اگر اب تک ایجنٹ کا نام صرف سیشن کے `--agent` میں ہو، اور چنا گیا اکاؤنٹ ایجنٹس شیئر نہ کرتا ہو، تو `ccam next --continue` کچھ شروع نہیں کرتا اور نوٹ باقی رکھتا ہے، اور ایک دوسری ڈیسک ٹاپ اطلاع کہتی ہے: ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` اسٹینڈرڈ ایرر پر آنے والی غلطی میں یہ بھی لکھا ہوتا ہے: ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``۔

## ایک سیشن کو ایک ہی اکاؤنٹ پر رکھنا

منتقلی Claude Code کو دوبارہ شروع کرتی ہے، اور اس وقت چلنے والے ایجنٹس اور workflows رک جاتے ہیں۔ جس کام کو ایک ہی سیشن میں ایک ہی اکاؤنٹ پر رہنا ہو، جیسے کوئی لمبا سیکیورٹی اسکین، اس کے لیے سیشن `--no-auto-switch` کے ساتھ شروع کریں:

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

یہ آپشن اکاؤنٹ کے نام سے پہلے آتا ہے، اس لیے `ccwork` جیسا شارٹ کٹ اسے نہیں لے سکتا؛ اس کی جگہ `ccam --no-auto-switch work` استعمال کریں۔ یہ صرف اسی سیشن کے لیے ہے: باقی سیشنز کے لیے `auto_switch` آن رہتا ہے۔ آپ اسے پہلے سے چلتے ہوئے سیشن میں شامل نہیں کر سکتے: `/exit` لکھیں، پھر دوسری کمانڈ سے گفتگو دوبارہ شروع کریں۔

استعمال کی حد پر سیشن جہاں ہے وہیں رہتا ہے، اور اطلاع یہی بتاتی ہے: `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` پھر Claude Code حد کو خود سنبھالتا ہے؛ ورژن 2.1.234 سے وہ سیشن میں انتظار کرتا ہے اور 5 گھنٹے کی حد ری سیٹ ہونے کے بعد کام جاری رکھتا ہے، سوائے اس کے کہ سیشن Remote Control سے جڑا ہو: تب ری سیٹ کے بعد کوئی پرامپٹ بھیجیں۔ ccam حد کو معمول کے مطابق ریکارڈ کرتا ہے، اس لیے خودکار انتخاب اس وقت تک اس اکاؤنٹ کو چھوڑ دیتا ہے۔

آپ اب بھی `/ccam:switch` یا `ccam next --continue` سے گفتگو خود منتقل کر سکتے ہیں۔ `/ccam:switch` کے بعد ریلے نئے اکاؤنٹ پر بھی سیشن `--no-auto-switch` کے ساتھ شروع کرتا ہے؛ `ccam next --continue` اسے اس کے بغیر شروع کرتا ہے۔ `--no-auto-switch` اور `--fallback` ایک ساتھ کام نہیں کرتے۔

## منتقلی کی لاگت

- Claude Code دوبارہ شروع ہوتا ہے، جس میں چند سیکنڈ لگتے ہیں۔
- Claude کے پس منظر میں شروع کیے ہوئے شیلز، dev سرورز اور ایجنٹس پرانے سیشن کے ساتھ ہی رک جاتے ہیں۔
- نیا اکاؤنٹ اپنے پہلے جواب کے ساتھ پوری گفتگو دوبارہ پڑھتا ہے، جیسے [`ccam next --continue`](/features/next#continue) میں ہوتا ہے، اور ccam بتا دیتا ہے کہ گفتگو کتنی بڑی ہے۔ منتقلی کبھی [`--brief`](/features/next#brief) استعمال نہیں کرتی۔

## یہ کیا کبھی نہیں کرتا

`auto_switch` کبھی Claude Code کے حد بتانے سے پہلے اکاؤنٹ نہیں بدلتا، کبھی پس منظر میں آپ کے استعمال پر نظر نہیں رکھتا، اور کبھی کوئی لاگ اِن کاپی نہیں کرتا، نہ اس کی تجدید کرتا ہے، نہ اسے آگے دیتا ہے۔

## Anthropic کی شرائط

Team اور Enterprise سیٹوں پر `auto_switch` آپ کا کام اسی تنظیم کی کسی دوسری سیٹ پر منتقل کرتا ہے۔ Anthropic کے ہیلپ سینٹر میں لکھا ہے "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (Team پلان کی ہر سیٹ ایک نامزد فرد کو دی جاتی ہے، اور صرف وہی اسے استعمال کر سکتا ہے) اور "Users can't route their work through another user's account to use that user's remaining usage" (صارفین کسی دوسرے صارف کا باقی استعمال برتنے کے لیے اپنا کام اس کے اکاؤنٹ سے نہیں گزار سکتے) ([Team پلانز](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129)؛ [Enterprise پلانز](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0) کے لیے بھی یہی بات ہے)۔

ذاتی پلانز (Pro، Max) کے لیے Anthropic کی شرائط یہ نہیں بتاتیں کہ آپ کے اپنے اکاؤنٹس حد پر خود بخود ایک دوسرے کا کام سنبھال سکتے ہیں یا نہیں۔ [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) سروسز تک "through automated or non-human means, whether through a bot, script, or otherwise" (خودکار یا غیر انسانی ذرائع سے، چاہے بوٹ ہو، اسکرپٹ ہو یا کچھ اور) رسائی سے منع کرتی ہیں، جب تک Anthropic اس کی صاف اجازت نہ دے، اور منتقلی اوپر والے طے شدہ پیغامات میں سے ایک آپ کی طرف سے بھیجتی ہے۔ 12 نومبر 2026 سے نافذ [Usage Policy](https://www.anthropic.com/legal/aup) ممنوعہ کاموں میں "Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products" (ہماری پروڈکٹس میں رکھی گئی صلاحیتوں، پابندیوں یا حفاظتی حدود کو جان بوجھ کر بائی پاس کرنا یا ان میں مداخلت کرنا) بھی گنواتی ہے۔

ccam یہ دعویٰ نہیں کرتا کہ `auto_switch` ان شرائط کے مطابق ہے۔ اسے آن کرنا آپ کا فیصلہ ہے، اور خطرہ بھی آپ ہی کا ہے: اگر Anthropic سمجھے کہ شرائط توڑی گئی ہیں تو وہ کسی اکاؤنٹ کو، یا کسی Team یا Enterprise تنظیم کی رسائی کو، معطل کر سکتا ہے۔

## متعلقہ صفحات

- [حد پر کام جاری رکھنا](/features/next)
- [ccam اکاؤنٹ کیسے چنتا ہے](/docs/account-selection)
- [ہر اکاؤنٹ کا استعمال](/features/usage)
- [جانچ اور مرمت](/features/doctor)
