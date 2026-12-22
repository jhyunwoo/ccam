---
title: "الإعداد الأولي"
metaTitle: "الإعداد الأولي: أضف حسابات Claude Code وبدّل بينها"
description: "أعدّ ccam من البداية: أضف حسابات Claude Code، وانقل إليها إعداداتك، وامنح كلًّا منها أمرًا مختصرًا مثل ccwork، وفعّل المكوّن الإضافي، وتابع الاستخدام."
updated: 2026-12-22
order: 2
translation: machine
sourceHash: "7582b43ac07f"
---

ترافقك هذه الصفحة من التثبيت الأول حتى تصبح لديك حسابات تبدّل بينها بكلمة واحدة. [ثبّت ccam](/docs/install) أولًا، فهو يحتاج إلى Claude Code. وإذا كنت تستخدم Claude Code بالفعل، فاقرأ [هل تستخدم ~/.claude بالفعل؟](#already-using-claude) في آخر هذه الصفحة قبل أن تبدأ.

## 1. أضف حسابك الأول

```sh
ccam add
```

يسألك المعالج عن اسم للحساب مثل `personal` أو `work`، وعن العناصر التي يشاركها مع حساباتك الأخرى، وهل تريد إنشاء أمر مختصر (راجع الخطوة 3). ثم يشغّل `claude auth login`، فيفتح المتصفح لتسجّل الدخول. وعلى جهاز بعيد، قد ينتهي بك المتصفح إلى صفحة `http://localhost:…/callback` لا تُحمَّل؛ الصق عنوانها في الطرفية، فيُكمل ccam تسجيل الدخول. وعند اكتمال تسجيل الدخول ترى:

```console
✓ personal (me@example.com) added
  no shortcut (add one with `ccam shortcut personal ccpersonal`)
```

## 2. انقل إعداداتك الحالية

إذا كنت قد استخدمت Claude Code من قبل، فإعداداتك و`CLAUDE.md` وإضافاتك موجودة في `~/.claude`، وخوادم MCP في `~/.claude.json`. انسخها إلى المجموعة المشتركة `default` لتصل إلى كل الحسابات:

```sh
ccam migrate
```

يعرض ccam ما سينسخه ويسألك قبل أن يبدأ. ويكتفي بقراءة `~/.claude` دون أن يغيّر فيه شيئًا، ولا ينسخ أي تسجيل دخول أبدًا، ولا يشمل سجل المحادثات إلا إذا أضفت `--history`. وتجد التفاصيل في [نسخ إعداد موجود](/features/share#copy-an-existing-setup).

## 3. أضف الحساب الثاني

```sh
ccam add work
```

يتخطى المعالج سؤال الاسم لأنك كتبته في سطر الأوامر، ويعرض المجموعات التي يمكن أن ينضم إليها الحساب، وتكون `default` محددة. وامنح الحساب هذه المرة أمرًا مختصرًا خاصًا به، مثل `ccwork`، لتشغّله بكلمة واحدة. وبعد المجموعات يسأل المعالج:

```console
 Create a shortcut command for work? [y/N]
 A command such as ccwork that opens Claude Code as this account.
```

اضغط `y`، ثم اكتب اسمًا، أو اضغط Enter لتستخدم الاسم المقترح:

```console
 Shortcut name [ccwork]: █
 a-z, 0-9, '.', '-' and '_'; Enter alone uses ccwork
```

ثم سجّل الدخول بالحساب الآخر في المتصفح. ويؤكد ccam إضافة الحساب وأمره المختصر:

```console
✓ work (work@example.com) added
  shortcut: ccwork
```

## 4. بدّل بين الحسابات

يشغّل `ccam work` برنامج Claude Code بالحساب work. وإذا تخطيت سؤال الأمر المختصر، فأضف أمرًا مختصرًا متى شئت:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

وصار كل أمر من هذه الأوامر يشغّل Claude Code بالحساب work (`2` هو رقمه في `ccam list`):

```sh
ccwork
ccam work
ccam 2
```

وإذا شغّلت `ccam` وحده فتح [لوحة التحكم](/features/dashboard): انتقل إلى الحساب بمفاتيح الأسهم أو برقمه، ثم اضغط Enter. وتعرض صفحة [التبديل بين الحسابات](/features/launch) كل طرق تشغيل الحساب.

ويصل كل ما يأتي بعد الأمر المختصر أو اسم الحساب إلى Claude Code دون تغيير، فتواصل استخدام الخيارات التي تعرفها:

```sh
ccwork --resume
ccam work -p "fix the failing test" --output-format json
cat error.log | ccwork -p "what caused this?"
```

## 5. فعّل المكوّن الإضافي وسطر الحالة

وبقيت خطوتان تسهّلان التعامل مع حدود الاستخدام. أولًا، ثبّت المكوّن الإضافي لـ ccam من داخل Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

يخبرك المكوّن إذا توقفت جلسة عند حد الاستخدام، ويسجّل الحد حتى لا يختار ccam ذلك الحساب مرة أخرى قبل الأوان، ويضيف `/ccam:switch`، ويتيح لـ Claude أن يسلّم أجزاء من المهمة إلى حساباتك الأخرى باستخدام `ccam agent`. ويكفي أن تثبّته مرة واحدة، إذ تشارك المجموعة `default` الإضافات و`settings.json`، فيصل المكوّن إلى كل حساب فيها. ويعرض `ccam ext` الحسابات التي تحمّله. ويشرح [المهارات والمكوّنات الإضافية](/docs/skills) فائدة كل مهارة وكل أمر.

ثم اعرض اسم الحساب واستخدامه في سطر الحالة في Claude Code:

```sh
ccam statusline install
```

يصبح سطر الحالة مثلًا `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h` (شريط ووقت إعادة ضبط لكل حد)، فلا يفاجئك بلوغ الحد.

## 6. اختر ما تتشاركه الحسابات

تتشارك الحسابات افتراضيًا عبر المجموعة `default` خوادمَ MCP و`settings.json` وملف `CLAUDE.md` العام والإضافات (الوكلاء والأوامر والمهارات والمكوّنات الإضافية). أما سجل المحادثات فلا يُشارَك، فأضفه إلى المجموعة إن أردت أن تتابع المحادثات من حساب إلى آخر:

```sh
ccam group set default --add history
```

ويعرض ccam ما سينقله لكل حساب قبل أن يغيّر أي شيء. وتجد التفاصيل في [المشاركة بين الحسابات](/features/share).

## 7. تابع الاستخدام وواصل العمل عند بلوغ الحد

```sh
ccam usage
ccam next --continue
```

يعرض `ccam usage` استخدام كل حساب في نافذة الخمس ساعات وفي الأسبوع ([استخدام كل الحسابات](/features/usage)). وإذا بلغ حساب حده، فتح `ccam next --continue` المحادثة نفسها بالحساب التالي، وفعل `/ccam:switch` ذلك من داخل Claude Code ([المتابعة عند بلوغ الحد](/features/next)). وعلى Linux وmacOS يستطيع [التبديل التلقائي](/features/auto-switch) أن يتولى هذا الانتقال عنك. وفي المهام الطويلة، يستطيع Claude أيضًا أن يسلّم أجزاء منها إلى حساباتك الأخرى باستخدام [`ccam agent`](/features/agent).

## هل تستخدم ~/.claude بالفعل؟

سجّل المجلد في ccam بدلًا من أن تسجّل الدخول من جديد:

```sh
ccam import
```

يبقى المجلد في مكانه، ويواصل `claude` العادي العمل كما كان.
