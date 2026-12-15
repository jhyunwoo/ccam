---
title: "المتابعة عند بلوغ الحد"
description: "حين يبلغ حساب حد الاستخدام، ينقل ccam next --continue المحادثة إلى حساب آخر، ويسلّمها /ccam:switch من داخل Claude Code، ويعيد --fallback تشغيل مهام -p."
updated: 2026-12-15
order: 4
translation: machine
sourceHash: "35e434494015"
---

حين يتوقف Claude Code عند حد الاستخدام، تستطيع أن تنتظر إعادة الضبط، أو أن تتابع فورًا بحساب آخر من حساباتك. ويقدم لك ccam أربع طرق للمتابعة:

- يفتح `ccam next --continue` آخر محادثة في هذا المجلد بحساب آخر، سواء تشارك الحسابان السجل أم لا ([انظر أدناه](#continue)). أما `ccam next` وحده فيفتح جلسة جديدة بالحساب التالي.
- داخل Claude Code، يخبرك [المكوّن الإضافي لـ ccam](#inside-claude-code) حين يوقف الحد جلسةً، ويسلّم `/ccam:switch` المحادثة إلى حساب آخر.
- إذا فعّلت [التبديل التلقائي](/features/auto-switch) (على Linux وmacOS)، ينقل ccam بنفسه الجلسة التفاعلية التي يوقفها Claude Code عند حدها.
- في السكربتات التي تشغّل `claude -p`، يعيد `ccam --fallback` تشغيل الأمر بحساب آخر ([انظر أدناه](#run-again-at-the-limit)).

## طريقة الاستخدام

### التبديل إلى الحساب التالي

```sh
ccam next
```

يبدأ `ccam next` جلسة Claude Code جديدة بالحساب التالي، أي الحساب المسجَّل دخوله الذي يلي آخر حساب استخدمته بترتيب الأرقام، أو بترتيب [الأولوية](/docs/account-selection#priority) حين يكون `use_priority = true`. ويطبع ccam التبديل بالصيغة `→ <from> → <to>` على الخطأ القياسي، ثم يشغّل Claude Code بالحساب الجديد كما يفعل `ccam <name>`. و`<from>` هو آخر حساب استخدمته، أو مع `--continue` الحساب الذي تنتمي إليه المحادثة.

**مقاعد Team وEnterprise.** يتنقّل الاختيار التلقائي للحساب (`ccam next` و`--fallback` و`ccam pick` و`ccam agent` والمفتاح `n` في لوحة التحكم، و[`auto_switch`](/features/auto-switch) بعد أن تفعّله) أيضًا بين مقاعد المؤسسة نفسها في Claude Team أو Enterprise، وقد يخالف ذلك شروط Anthropic. اقرأ [الأسئلة الشائعة](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)، وتحقّق من الأمر مع مؤسستك ومع Anthropic قبل أن تعتمد عليه.

### اختيار الحساب صاحب أكبر هامش

```sh
ccam next --auto
ccam next --auto --max-usage 80
ccam next --auto --strategy balance
```

يستعلم `--auto` عن استخدام كل الحسابات دفعة واحدة، كما يفعل `ccam usage`، ويختار الحساب المسجَّل دخوله صاحب أكبر هامش، متخطيًا الحسابات التي بلغت 100% ([الطريقة](/docs/account-selection#choosing-by-usage)). ويذكر سطر `→` حينها سبب الاختيار. ويغيّر خياران طريقة ترتيبه للحسابات:

- `--max-usage <1-100>`: تتقدم الحسابات التي استخدامها دون هذه القيمة، ولا تُختار البقية إلا إذا لم يكن أي حساب دونها. ودون هذا الخيار يسري `auto_max_usage` في `config.toml`، وإلا فالقيمة 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: تأخذ `headroom` صاحب أقل استخدام أسبوعي من بين الحسابات التي لا يزيد استخدامها في نافذة الخمس ساعات على أدنى استخدام فيها بأكثر من 3 نقاط، وتأخذ `expiring` الحساب الذي يُعاد ضبط نافذة الخمس ساعات فيه أولًا، وتأخذ `expiring-weekly` الحساب الذي يُعاد ضبط أسبوعه أولًا، وتأخذ `balance` الحساب صاحب أكبر حصة أسبوعية متبقية لكل يوم ([الاستراتيجيات](/docs/account-selection#choosing-by-usage)). ودون هذا الخيار يسري `auto_strategy`، وإلا فالاستراتيجية `headroom`.

```sh
ccam next --auto --cross-org
ccam next --auto --wait
```

- `--cross-org`: يختار أيضًا من حسابات مؤسسة أخرى. ودونه يبقى ccam في مؤسسة الحساب الذي تنتقل منه، ما لم يكن `cross_org = true` ([المؤسسات](/docs/account-selection#staying-in-one-organization)).
- `--wait[=<duration>]`: إذا لم يكن لدى أي حساب هامش، ينتظر حتى يُعاد ضبط أولها بدلًا من الخروج بالرمز 75. وينتظر ccam 5 ساعات على الأكثر، أو المدة التي تحددها (`--wait=2h`). وتأتي القيمة بعد `=`، فيُرفض `--wait 2h` مع التلميح `--wait takes its value after '=': --wait=2h` ([التفاصيل](/docs/account-selection#when-no-account-has-room)).

ولا تعمل هذه الخيارات الأربعة إلا مع `--auto`.

### متابعة المحادثة

```sh
ccam next --continue
ccam next -c --auto
ccam next -c --brief
```

يفتح `--continue` (`-c`) آخر محادثة في هذا المجلد بالحساب الجديد بدلًا من جلسة جديدة، سواء تشارك الحسابان السجل أم لا. ومع `--auto` تنتقل المحادثة إلى الحساب صاحب أكبر هامش. ويشرح قسم [`--continue`](#continue) أدناه كيف يجد ccam المحادثة وكيف ينقلها.

ولا يعمل `--brief` إلا مع `--continue`. فبدلًا من استئناف المحادثة كلها، يبدأ الحساب الجديد محادثة جديدة من ملخص يكتبه ccam للمحادثة الأخيرة، فلا يقرأ المحادثة كلها من جديد ([`--brief`](#brief)).

### تمرير الخيارات إلى Claude Code

```sh
ccam next -c --auto --dsp
ccam next -c --auto -- --model opus
```

يشغّل `--dsp` الأمر Claude Code بالخيار `--dangerously-skip-permissions`، كأنك أعطيته بعد `--`. بخلاف `ccam <name>` الذي يمرّر كل ما يأتي بعد الاسم، يقرأ `ccam next` وسائطه بنفسه. لذلك توضع خيارات Claude Code الأخرى، مثل `--model`، بعد `--`، فيمرّرها ccam إلى `claude` دون تغيير؛ ومع `--continue` تأتي وسائط `--resume` قبلها. ودون `--` يتوقف ccam بالرسالة `ccam: unknown flag: --model`.

### معاينة الاختيار

```sh
ccam --dry-run next --auto
```

يطبع `--dry-run` السطر `→ <from> → <to>` وسطر الأوامر الذي كان ccam سيشغّله، دون أن يبدأ Claude Code أو يدوّن تشغيلًا، فلا يتقدم التناوب. وإذا أضفت `--continue`، يذكر أيضًا المحادثة التي كان سيتابعها:

```console
$ ccam --dry-run next --auto --continue
→ personal → work (12% of its 5 hours used, the least)
  continuing "Fix the flaky tests" (about 182k tokens); work does not share personal's history, so Claude Code copies it into work
CLAUDE_CONFIG_DIR=/home/you/.local/share/ccam/profiles/work CCAM_PROFILE=work /usr/local/bin/claude --resume /home/you/.local/share/ccam/profiles/personal/projects/-home-you-code-app/4f1c….jsonl --fork-session
```

## كيف يعمل

يكتب كل تشغيل عبر ccam وقته في `~/.local/state/ccam/last-used/<name>`، ويقرأ `ccam next` هذه الملفات ليعرف آخر حساب استخدمته.

1. يحصر ccam الحسابات التي لديها تسجيل دخول صالح: تسجيل دخول إلى Claude في `.credentials.json`، أو في سلسلة المفاتيح على macOS، لم تنتهِ صلاحيته تمامًا ولم يمسحه Claude Code. أما الحسابات التي تستخدم مفتاح API فليست لها حدود خطة، ولا تُختار أبدًا.
2. دون `--auto` يعتمد ccam التناوب: يبدأ بعد آخر حساب استخدمته، ويأخذ الحساب المسجَّل دخوله التالي بترتيب الأرقام؛ ومع `use_priority = true` بترتيب الأولوية ثم بالرقم. ومع `--continue` يبدأ من الحساب الذي يحمل المحادثة ويبقى في مؤسسته، ما لم يكن `cross_org = true`.
3. مع `--auto` يستعلم ccam عن استخدام كل الحسابات دفعة واحدة، كما يفعل `ccam usage`، ويأخذ الحساب صاحب أكبر هامش؛ ومع `use_priority = true` لا يُنظر إلا في الحسابات التي لها أقل رقم أولوية وما زال لديها هامش. ويستبعد الحسابات التي بلغت 100%، وحسابات المؤسسات الأخرى (ما لم تحدد `--cross-org`)، والمجلدات المسجَّل دخولها إلى حساب Claude نفسه.
4. ثم يشغّل ccam الحساب المختار تمامًا كما يفعل `ccam <name>`: يفحص روابط الحساب، ويطبّق مشاركة خوادم MCP، ويدوّن الجلسة، ويستبدل نفسه بـ Claude Code ([التبديل بين الحسابات](/features/launch)).

وتشرح صفحة [كيف يختار ccam الحساب](/docs/account-selection) القاعدتين خطوة بخطوة، مع الإعدادات التي تغيّرهما (`auto_max_usage` و`auto_strategy` و`cross_org` و`use_priority`)، وما يحدث حين لا يكون لدى أي حساب هامش: يخرج ccam بالرمز 75، أو ينتظر أول إعادة ضبط إذا حددت `--wait`.

### --continue

1. يبحث ccam عن آخر محادثة في هذا المجلد في كل الحسابات: فمن بين ملفات `<session>.jsonl` في `projects/<folder>/` (واسم المجلد هنا هو مجلد العمل بعد حل الروابط، وقد تحوّل فيه كل محرف ليس حرفًا أو رقمًا إلى `-`، كما يسمّيه Claude Code)، يختار الملف الذي فيه أحدث مطالبة أو رد. وتُتخطى الجلسات التي ليس فيها شيء من ذلك، كالجلسة التي لم تشغّل سوى `/mcp` أو `/usage` أو `/status`، أو الملف الفارغ. وإذا تركت جلسة ملاحظة (عند حد استخدام أو بعد `/ccam:switch`، انظر أدناه) ولم تحتوِ أي محادثة على مطالبة أو رد بعدها بأكثر من دقيقتين، تُستخدم تلك الجلسة بعينها بدلًا من ذلك؛ ولا تُحتسب الصفوف التي يكتبها Claude Code عند `/exit`.
2. الحساب الذي تنتمي إليه المحادثة هو الحساب الذي تنتقل منه، ويُختار الحساب الجديد كما سبق، داخل المؤسسة نفسها ما لم يكن `cross_org = true` (أو `--cross-org` مع `--auto`). وإذا تشاركت عدة حسابات ذلك السجل، تنتمي المحادثة إلى الحساب الذي يذكر ملف `.claude.json` فيه أنه آخر من شغّلها (`lastSessionId`)، وإلا فإلى آخر حساب استُخدم.
3. إذا كان الحساب الجديد يشارك ذلك السجل (مجلد المجموعة نفسه)، يشغّل ccam الأمر `claude --resume <session id>`، أي تلك المحادثة بعينها (فالخيار `--continue` كان سيفتح أحدث محادثة في المجلد أيًّا كانت).
4. وإلا يشغّل `claude --resume <the conversation's file> --fork-session`: فينسخ Claude Code المحادثة كلها، بمعرّف جلسة جديد، إلى سجل الحساب الجديد، وتبقى المحادثة الأصلية كما هي. ومن ذلك الحين يجدها `--continue` في الحساب الجديد.
5. ما لم تحدد `--agent` بعد `--`، يمرّر ccam أيضًا الوكيل الذي تعمل به المحادثة: قيمة الإعداد `agent` في `.claude/settings.local.json` أو `.claude/settings.json` في المجلد، أو في `settings.json` في الحساب، وإلا فالوكيل الذي يذكره آخر صف `agent-setting` في المحادثة. إذ لا يستعيد Claude Code الوكيل حين ينسخ محادثة (الخطوة 4)، بل يتابع بوكيله الافتراضي، بكل الأدوات. وإذا كان الحساب الجديد لا يشارك الحساب القديم وكلاءه ومكوّناته الإضافية وإعداداته (أي مجلدي `agents` و`plugins` وملف `settings.json` نفسها، عبر مجموعة)، يضيف ccam بعد سطر النقل سطرًا يقول: `work does not share personal's agents, plugins and settings, so it may not have agent "reviewer" or may define it differently: the conversation may go on without that agent's tool limits`.

ويذكر ccam حجم المحادثة، لأن الحساب الجديد يقرؤها كلها من جديد مع أول رد له. ولا تُشارَك ذاكرة المطالبات المؤقتة (prompt cache) بين المؤسسات أبدًا، وكل خطة شخصية مؤسسة قائمة بذاتها، لذلك إذا انتمى الحسابان إلى مؤسستين مختلفتين، يضيف ccam `prompt caches are not shared between organizations, so the first reply reads it all again`. وإذا كان الحساب القديم مسجّلًا الدخول إلى خوادم MCP لم يسجّل الحساب الجديد الدخول إليها، يذكرها ccam: `work is not signed in to MCP servers that personal is signed in to: linear (sign in with /mcp there; sign-ins are not shared)`. ومشاركة `history` في مجموعة تُغني عن النسخ، وتُبقي محادثة واحدة، وتشارك أيضًا نقاط الاستعادة التي يستعيد منها `/rewind` الشيفرة (`file-history/`).

### --brief

يستأنف `--continue` المحادثة كلها، فيقرؤها الحساب الجديد كلها من جديد مع أول رد له. أما `ccam next --continue --brief` فيبدأ محادثة جديدة من ملخص يكتبه ccam للمحادثة القديمة دون أن يستعين بأي نموذج:

```console
$ ccam next --auto --continue --brief
→ personal → work (12% of its 5 hours used, the least)
  starting a new conversation with ccam's summary of "Fix the flaky tests" instead of resuming it (about 182k tokens)
  summary (6k characters): /home/you/.local/state/ccam/brief/4f1c….md
```

ويحتوي الملخص على البنود التالية بهذا الترتيب، ويُسقط منها ما ليس فيه ما يُذكر:

1. عنوان المحادثة؛
2. مسار نصها الكامل، ليبحث فيه Claude حين يحتاج إلى تفصيل؛
3. طلبك الأول، إن كانت طلباتك أكثر من أربعة؛
4. الملخص الذي كتبه Claude Code حين ضغط المحادثة آخر مرة؛
5. آخر أربعة طلبات لك، مع أوامر `!` وأوامر الشرطة المائلة كما كتبتها؛
6. آخر رد من Claude؛
7. قائمة المهام؛
8. آخر 10 ملفات غيّرها Claude؛
9. مخرجات `git status --short --branch` للمجلد، حتى 800 حرف.

ولا تحتفظ قائمة المهام بأكثر من 10 بنود: تُحذف البنود المنجزة أولًا، ثم أبعد الخطوات، فتبقى الخطوة الحالية والخطوات التي تليها. وتُقتطع الأجزاء الطويلة من وسطها، ويبقى الملخص كله دون 16,000 حرف.

ويحفظه ccam في `~/.local/state/ccam/brief/<session>.md`، ولا يستطيع قراءته أحد غيرك، ويحذف `--brief` التالي الملخصات التي مضى عليها أكثر من 7 أيام. ويبدأ Claude Code بمطالبة واحدة، ويُرفق الملف الذي تشير إليه المطالبة: `Read @"<the summary>", the summary ccam wrote of my earlier Claude Code conversation, which is not loaded here. Then reply with one or two sentences on where the work stands, and wait for my next message.` وإذا كتبت مطالبة بعد `--`، تحل محل الجملة الأخيرة (`Then: <your prompt>`)، وتأتي بعدها خياراتك الأخرى التي بعد `--`.

وينهي Claude Code الإشارة إلى الملف (بالرمز @) عند `"` ويقطعها عند `#`، لذلك إذا احتوى مسار الملخص أحدهما، يشير ccam إليه بمساره النسبي من مجلد العمل؛ وإذا احتوى هذا المسار أحدهما أيضًا، تذكر المطالبة اسم الملف، فيقرؤه Claude بأداة Read، التي تطلب الإذن أولًا لأن الملف خارج مجلدات العمل (وفي تشغيل `-p` بالوضع اليدوي Manual، يرفض Claude Code القراءة ويتابع Claude دون الملخص).

ويطبع `ccam --dry-run next --continue --brief` الملخص ولا يحفظ شيئًا. وتبقى المحادثة القديمة كما هي، ولا تعرف المحادثة الجديدة إلا ما في الملخص، لذا استخدم `--brief` حين تهمّك المهمة أكثر من كل تفاصيل الطريق الذي أوصلك إليها. ودون `--continue` يتوقف ccam بالرسالة `--brief works with --continue`؛ وإذا تعذّر عليه قراءة المحادثة أو لم يجد فيها ما يلخّصه، يتوقف ويخبرك أن `ccam next --continue` دون `--brief` يستأنفها كاملة. أما [الترحيل](#relay) و[`auto_switch`](#auto-switch) فيستأنفان المحادثة كاملة دائمًا. ويوضع خيار `--brief` الخاص بـ Claude Code نفسه بعد `--`، مثل خياراته الأخرى.

## داخل Claude Code

يضيف [المكوّن الإضافي لـ ccam](/docs/install#claude-code-plugin) خطافين (يتطلبان Claude Code 2.1.78 أو أحدث):

- حين يتوقف دور في المحادثة عند حد الاستخدام، يدوّن الخطاف المحادثة ويعرض إشعارًا على سطح المكتب في الطرفيات التي تدعم ذلك (iTerm2 وWezTerm وWindows Terminal وkitty وGhostty): ``ccam: work hit its 5-hour limit (resets 3:45pm). `ccam next --continue` continues the conversation on another account.``

  ويعرف الخطاف كل رسالة يعدّها Claude Code حدًّا للاستخدام: حد الخمس ساعات، والحد الأسبوعي، والحد العام، وحدود النماذج (`You've hit your session limit` و`You've hit your limit` و`You've reached your …` لحصة نموذج)، وأرصدة الاستخدام وحدود الإنفاق، وإيقاف المؤسسة للحساب.

  وإذا كتب Claude Code الطلب المرفوض في المحادثة، يسجّل الخطاف أيضًا النافذة الممتلئة حتى يُعاد ضبطها ([سجل الحد](/features/usage#the-limit-record))، إلا إذا كان الإيقاف من المؤسسة، لأن مسؤوليها يستطيعون رفعه في أي وقت. أما التقييد القصير من الخادم أو حد معدّل الطلبات لمفتاح API فليسا حدًّا للاستخدام، فيتركهما الخطاف، وكذلك الجلسات التي تعمل دون إشراف (تشغيلات `-p` والجلسات الخلفية). والوكيل الفرعي أو وكيل سير العمل (workflow) الذي يتوقف عند حد الاستخدام يُحتسب توقفه توقفًا لجلسته، حتى لو كانت المحادثة الرئيسية لا تفعل سوى انتظاره: إذ يكتب Claude Code ذلك الطلب المرفوض في ملف الوكيل نفسه داخل مجلد `subagents` للجلسة، ويقرؤه الخطاف من هناك. وإذا توقف عدة وكلاء في وقت واحد، تحصل الجلسة على ملاحظة واحدة وإشعار واحد.

  ويبقى Claude Code 2.1.234 وما بعده كذلك منتظرًا في الجلسة، ثم يتابع بنفسه بعد إعادة ضبط نافذة الخمس ساعات؛ أما الإشعار فيمنحك خيار التبديل بدلًا من الانتظار، وإذا كان [`auto_switch`](/features/auto-switch) مفعّلًا (على Linux وmacOS)، يبدّل ccam نيابة عنك حين يكون لدى حساب آخر هامش. وإذا لم يكن هناك حساب آخر يجوز أن يتولى المحادثة، لأنه لا حساب آخر ينتمي إلى مؤسسة Team أو Enterprise نفسها، أو لا خطة شخصية أخرى (ومع تفعيل `cross_org` يجوز ذلك لأي حساب Claude آخر)، ينتهي الإشعار بدلًا من ذلك بـ `You have no other personal plans, so ccam cannot move this conversation.` أو `You have no other accounts in Acme, so ccam cannot move this conversation.`
- يدوّن `/ccam:switch [account]` المحادثة وينهي الدور قبل إرسال أي طلب: اكتب `/exit`، ثم شغّل `ccam next --continue` لتتابع المحادثة بالحساب الذي سمّيته (أو بالحساب التالي). وفي جلسة ليس فيها محادثة بعد، يخبرك أنه لا يوجد ما يُتابَع. ولا يشغّله إلا ما تكتبه أنت: فمنذ الإصدار 0.3.2 من المكوّن الإضافي لا يستطيع Claude تشغيل `/ccam:switch`، والمهمة التي يجدولها Claude (CronCreate أو ScheduleWakeup أو `.claude/scheduled_tasks.json`) تمرّره إلى Claude نصًّا عاديًا.

  وإذا كان الحساب الذي تسمّيه خارج مؤسسة المحادثة (مقعدًا في مؤسسة Team أو Enterprise أخرى، أو خطة شخصية بدل مقعد أو العكس، أو حساب مفتاح API في أي من الطرفين)، يسألك `ccam next --continue` أولًا، أيًّا كانت قيمة `cross_org`: `ccam: /ccam:switch named home, a personal plan, but this conversation is on work, a Claude Team seat in Acme. Move it to home? [y/N]`. ويسأل السؤال نفسه قبل الانتقال إلى حساب يختاره بنفسه حين لا تسمّي حسابًا، إذ يتيح له `cross_org = true` أن يأخذه من مؤسسة أخرى: `ccam: the account picked for /ccam:switch is home, a personal plan, …`. ولا ينقل المحادثة إلا الجواب `y` أو `yes`، وعلى Linux وmacOS تُهمل أولًا المفاتيح التي كُتبت قبل السؤال. وأي جواب آخر، أو غياب طرفية يُطرح فيها السؤال، يُبقي المحادثة والملاحظة في مكانهما: ``the conversation stays on work, a Claude Team seat in Acme: it moves to home, a personal plan, only when you answer yes on a terminal. `ccam next --continue` asks again, and `ccam work --resume <session id>` continues it as work`` (وإذا كان ccam قد اختار الحساب بنفسه، يختار `ccam next --continue` من جديد). وكما في الاختيارات التلقائية، يُعد الحساب الذي لا يعرف ccam مؤسسته مناسبًا لأي مؤسسة.

وتُحفظ الملاحظة في `~/.local/state/ccam/handoff/<account>/<session>.json`، ملفًا لكل جلسة، فلا تكتب جلستان لحساب واحد فوق ملاحظة إحداهما الأخرى أبدًا. وتبقى 12 ساعة وتُستخدم مرة واحدة، حين توشك الجلسة التالية أن تبدأ؛ وإذا فشل التشغيل، تبقى للمحاولة التالية. وتنتمي الملاحظة إلى المجلد الذي بدأت فيه الجلسة، حتى بعد `cd` في صدفة Claude Code. ويحدّث `ccam rename` الأسماء فيها؛ وإذا كان الحساب الذي تذكره قد أُزيل منذ ذلك الحين، ينبّهك ccam ويختار كالمعتاد.

### الترحيل

إذا ضبطت `relay = true` في أعلى `config.toml`، يبقى ccam قيد التشغيل بجانب الجلسات التفاعلية بدلًا من أن يستبدل نفسه بـ Claude Code، وبعد `/ccam:switch` يتابع محادثة تلك الجلسة بنفسه (ولا يتصرف بناءً على ملاحظة تركتها جلسة أخرى): يُنهي الخطاف Claude Code، ويشغّل ccam الأمر `ccam next --continue` بملاحظة تلك الجلسة. وإن لم تسمِّ حسابًا، يأخذ الحساب صاحب أكبر هامش، آخذًا نموذج المحادثة في الحسبان، وإذا سمح `cross_org = true` بأن يكون هذا الحساب من مؤسسة أخرى، يطرح السؤال السابق قبل أن ينقل المحادثة إليه. وعلى Windows لا يستطيع الخطاف إنهاء Claude Code: اكتب `/exit`، فيتابع ccam المحادثة. ولا يُنهيه الخطاف كذلك إذا كان الحساب خارج مؤسسة المحادثة، بل يقول `ccam: type /exit; ccam then asks whether to continue this conversation on home, a personal plan (work is a Claude Team seat in Acme).`، ثم يطرح ccam السؤال السابق بعد أن تكتب `/exit`. ويكلّف ذلك عملية ccam منتظرة لكل جلسة، ولهذا يكون الترحيل معطّلًا افتراضيًا.

وتحتفظ الجلسة المرحَّلة بما لا يستعيده استئناف المحادثة: خيارات مثل `--add-dir` و`--mcp-config` وقوائم الأدوات و`--settings` و`--plugin-dir` وخيارات موجّه النظام (system prompt)، ووضع الأذونات في المحادثة، ومستوى الجهد في الجلسة، والوكيل الذي تعمل به المحادثة (راجع [`--continue`](#continue)). أما `--model` و`--name` فيستعيدهما Claude Code نفسه من المحادثة. وكل ما عدا ذلك (`--worktree` و`--debug` و`--remote-control` والخيارات التي لا يعرفها ccam) يُذكر في `ccam: not carried over: …`. ولا يطرح التبديل أبدًا سؤال السجل المشترك، ويُهمل ما كتبته في أثناء عمله؛ وسؤاله الوحيد هو السؤال الذي يسبق الانتقال إلى حساب من مؤسسة أخرى.

ولا يتابع الترحيل المحادثة إلا إذا انتهى Claude Code بالطريقة التي طلبها `/ccam:switch`: لا إذا كتبت `/exit` قبل ذلك، أو ضغطت Ctrl+C في أثناء إنهائه، أو تلقى ccam إشارة قطع الاتصال (hangup) أو أي إشارة أخرى، ولا إذا اختفت الطرفية. وعندها تبقى الملاحظة، فيتابع `ccam next --continue` المحادثة لاحقًا. والجلسة التي بدأت تحت ترحيل إصدار أقدم من ccam، أو التي تعمل دون إشراف (تشغيلات `-p` والجلسات الخلفية)، لا يُنهيها الخطاف، بل تصلها رسالة `/exit` بدلًا من ذلك. ويعمل `claude remote-control` دون ترحيل.

### `auto_switch`

إذا ضبطت `auto_switch = true` في أعلى `config.toml` (على Linux وmacOS)، ينقل ccam الجلسة بنفسه حين يوقف Claude Code جلسة تفاعلية عند حد الاستخدام ويكون لدى حساب آخر من النوع نفسه هامش: يُنهي خطاف المكوّن الإضافي Claude Code، ويتابع ccam المحادثة هناك كما يفعل [الترحيل](#relay) بعد `/ccam:switch`. والميزة معطّلة افتراضيًا وتجريبية، وتفعيلها قد يخالف [شروط خطتك](/features/auto-switch#anthropic-s-terms). وتشرح صفحة [التبديل التلقائي](/features/auto-switch) كيف تفعّلها، ومتى تنقل الجلسة، وما كلفة النقل، وما لا تفعله أبدًا، وما تقوله شروط Anthropic.

## إعادة التشغيل عند بلوغ الحد

صُمّم `ccam next` للجلسة التفاعلية التي توقفت. أما التشغيل غير التفاعلي، مثل `claude -p` في سكربت أو مهمة مجدولة، فلا يستطيع انتظارك، لذلك يتيح `--fallback` قبل اسم الحساب لـ ccam أن يبدّل الحساب نيابة عنه:

```sh
ccam --fallback work -p "fix the failing tests" --output-format json
ccam --fallback -p "summarise" < notes.txt
ccam run --fallback work -p "review the diff"
```

ودون اسم حساب، كما في السطر الثاني، تعمل المحاولة الأولى بحساب المجلد أو بالحساب الافتراضي. و`ccam run --fallback work` هو الصيغة الطويلة لـ `ccam --fallback work`.

```console
$ ccam --fallback personal -p "summarise" < notes.txt
ccam: personal reached its usage limit; running the command again as work
Summary: …
```

1. لا يعمل `--fallback` إلا مع `-p` أو `--print`، وإلا يتوقف ccam ويحيلك إلى `ccam next --auto --continue`.
2. يُقرأ الإدخال القياسي القادم عبر أنبوب مرة واحدة، حتى 10 MiB، ويُعطى لكل محاولة. وينتظر ccam بدء وصوله 3 ثوانٍ على الأكثر، كما يفعل Claude Code (إلا مع `--input-format stream-json`)؛ وإذا بقي الأنبوب مفتوحًا دون أن يرسل شيئًا، يعمل التشغيل دون إدخال، ويذكر ccam ذلك على الخطأ القياسي.
3. يشغّل ccam الأمر `claude` عمليةً فرعية بدلًا من `exec`، ويحبس مخرجه القياسي، ويمرّر الخطأ القياسي كما يصل.
4. إذا خرج `claude` بالرمز 0، أو فشل لسبب آخر، يمرّر ccam المخرجات المحبوسة ورمز الخروج دون تغيير. وكذلك التشغيل الذي أنهته إشارة (رمز خروج أكبر من 128): فقد طُلب منه التوقف، ولا يُعاد تشغيله.
5. يُعد الفشل بلوغًا لحد الاستخدام إذا قالت ذلك رسالة Claude Code، أي رسالة من رسائل حد الاستخدام التي يعرفها [الخطاف](#inside-claude-code)، حتى داخل مخرجات `--output-format json` أو `stream-json`، أو إذا أظهر استخدام الحساب أن نافذة الخمس ساعات أو الأسبوع أو نافذة `--model` بلغت 100% (بما في ذلك سجل الحد).
6. عندها تُهمل مخرجات تلك المحاولة، ويعمل الأمر نفسه بحساب آخر مسجَّل دخوله: الحساب الذي كان `--auto` سيختاره ([الطريقة](/docs/account-selection#choosing-by-usage))، ثم الحسابات التي يتعذر الاستعلام عن استخدامها، بترتيب الأرقام (بحسب الأولوية أولًا حين يكون `use_priority = true`). وتُتخطى الحسابات التي بلغت 100%، ولا تُجرَّب أبدًا الحسابات التي تسجّل الدخول بمفتاح API، ولا يُجرَّب أي حساب أكثر من مرة.
7. إذا كان بين الوسائط `-c` أو `--continue` أو `-r` أو `--resume`، لا تُجرَّب إلا الحسابات التي في مجموعة السجل نفسها، كي يمكن العثور على المحادثة.
8. لا تُجرَّب إلا حسابات المؤسسة نفسها، كما مع `--auto` (ويرفع `cross_org = true` هذا القيد).

ويُختار الحساب التالي بقواعد `--auto` نفسها (`auto_max_usage` و`auto_strategy` ونافذة `--model`). وإذا لم يبقَ أي حساب، يطبع ccam مخرجات المحاولة الأخيرة، ويخبرك أنه لم يعد لدى أي حساب مسجَّل دخوله هامش، ويخرج بالرمز 75. ومع `--wait` قبل اسم الحساب (`ccam --fallback --wait=2h work -p …`) ينتظر بدلًا من ذلك حتى يُعاد ضبط أول حساب، ثم قد يجرّب كل الحسابات من جديد؛ وينتظر دائمًا مرة واحدة على الأقل قبل ذلك، فلا يُعاد فورًا تشغيل حساب بلغ حده للتو. وتحدد المدة إجمالي وقت الانتظار في التشغيل، لا مدة كل انتظار على حدة. وإذا كتبتها بمسافة (`--wait 30m`)، تُرفض مع التلميح نفسه الذي يعرضه `ccam next`. ويعمل `--` في بداية وسائط Claude Code كما في أي تشغيل (`ccam --fallback work -- -p …`). ويطبع `ccam --dry-run --fallback work -p …` أمر المحاولة الأولى.

ولا تُبدَّل الجلسات التفاعلية تلقائيًا ما لم تفعّل [`auto_switch`](/features/auto-switch). ومع `ccam statusline install` يضيف سطر الحالة `→ ccam next --auto --continue` حين يبلغ استخدام الخمس ساعات أو الأسبوع 90%، ما لم يكن يغلّف أمر سطر حالة خاصًا بك ([استخدام كل الحسابات](/features/usage)).

## الأمان والحالات الخاصة

- لا تُختار الحسابات غير المسجَّل دخولها أبدًا. وإن لم يكن هناك حساب آخر مسجَّل دخوله، يتوقف `ccam next` وحده بالرسالة `no logged-in account other than <name>`.
- مع `--continue` وعدم وجود محادثة في المجلد: `no account has a conversation in <folder> to continue`.
- مع `--auto`، إذا لم تُبقِ قاعدة المؤسسة أي حساب: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.
- مع `--auto` وعدم وجود حساب مسجَّل دخوله: `no logged-in account to pick`. وإذا كانت كل الحسابات ممتلئة أو استخدامها غير معروف: `` no account with known usage and headroom (see `ccam usage`) ``. وتنتهي الحالتان برمز الخروج 75.
- لا تعمل `--max-usage` و`--strategy` و`--wait` و`--cross-org` إلا مع `--auto`، وتُرفض أي قيمة خارج النطاق 1-100 أو أي استراتيجية غير معروفة.
- ينسخ التفريع المحادثة وحدها، لا بقية حالة الحساب: فنقاط الاستعادة في `file-history/` للحساب الأصلي لا تنتقل معها ما لم يكن السجل مشتركًا.
- يرسل `--auto` طلبات عبر الشبكة حتى مع `--dry-run`. لكنه يقرأ فقط، ولا يكتب في ملفات الرموز أبدًا.
- يبدأ الحساب المختار بالمسار نفسه الذي يسلكه `ccam <name>`، فتنطبق الفحوص نفسها، ومنها التحذير حين تكون في هذا المجلد جلسة Claude Code أخرى تعمل وتتشارك السجل نفسه.
- لا يُكتب `last-used` إلا حين يبدأ Claude Code فعلًا. ولا يمسه `--dry-run`، فلا يتقدم التناوب بالتشغيل التجريبي.
- يحبس `--fallback` المخرج القياسي حتى تنتهي المحاولة، لذا تصل المخرجات المتدفقة، مثل `--output-format stream-json`، دفعة واحدة في النهاية. والعميل الذي يرسل إدخال `stream-json` متدفقًا وينتظر الردود قبل أن يرسل المزيد لا يستطيع استخدام `--fallback`. والملفات التي غيّرتها المحاولة الأولى قبل بلوغ الحد تبقى متغيرة، وتبدأ المحاولة التالية المطالبة من جديد.

## صفحات ذات صلة

- [كيف يختار ccam الحساب](/docs/account-selection)
- [التبديل التلقائي](/features/auto-switch)
- [استخدام كل الحسابات](/features/usage)
- [المشاركة بين الحسابات](/features/share)
- [ماذا تفعل عندما يبلغ Claude Code حد الاستخدام](/guides/usage-limit-workflow)
