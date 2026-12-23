---
title: "التبديل التلقائي"
description: "إذا فعّلت auto_switch، ينقل ccam جلسة Claude Code التي توقفت عند حد الاستخدام إلى حساب آخر من حساباتك لديه هامش، ويتابع المحادثة هناك."
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

إذا ضبطت `auto_switch = true` (على Linux وmacOS)، ينقل ccam الجلسة بنفسه إلى حساب آخر حين يوقفها Claude Code عند حد الاستخدام، فتتواصل المحادثة هناك دون أي أمر منك. والميزة معطّلة افتراضيًا وتجريبية، وتفعيلها قد يخالف شروط خطتك ([انظر أدناه](#anthropic-s-terms)). ودونها تبدّل الحساب بنفسك باستخدام `ccam next --continue` أو `/ccam:switch` ([المتابعة عند بلوغ الحد](/features/next)).

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**مقاعد Team وEnterprise.** في مقاعد Team وEnterprise ينقل `auto_switch` عملك إلى مقعد آخر في المؤسسة نفسها، وقد يخالف ذلك شروط Anthropic. اقرأ [الأسئلة الشائعة](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)، وتحقّق من الأمر مع مؤسستك ومع Anthropic قبل أن تعتمد عليه.

## تفعيل الميزة

1. فعّل [المكوّن الإضافي لـ ccam](/docs/install#claude-code-plugin) في كل حساب، واستخدم Claude Code 2.1.214 أو أحدث، إذ يمرّر هذا الإصدار معرّف عمليته إلى خطاف المكوّن الإضافي (`CLAUDE_PID`).
2. في [لوحة التحكم](/features/dashboard)، افتح تبويب Settings، وحدّد `auto_switch`، واضغط `Enter` وأكّد؛ أو أضف الإعداد بنفسك في أعلى `config.toml`، فوق أول `[[group]]` أو `[[profile]]` أو `[[folder]]`:

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. ابدأ الجلسات الجديدة عبر ccam: بالأمر `ccam <name>`، أو بأمر مختصر، أو من لوحة التحكم. إذ يفعّل الإعداد `auto_switch` [الترحيل](/features/next#relay)، فيبقى ccam قيد التشغيل بجانب كل جلسة تفاعلية بدلًا من أن يستبدل نفسه بـ Claude Code. ويكلّف ذلك عملية ccam منتظرة لكل جلسة.
4. شغّل `ccam doctor`. فما دام `auto_switch` مفعّلًا، يحذّرك من الحسابات التي ليس فيها المكوّن الإضافي لـ ccam، ومن إصدارات Claude Code الأقدم من 2.1.214، ويذكّرك بقاعدة Anthropic الخاصة بالمقاعد إن كانت حساباتك مقاعد ([الفحوص](/features/doctor)).

وعلى Windows يُتجاهل هذا الإعداد، ويخبرك `ccam doctor` بذلك. لكن إذا ضبطت هناك `relay = true`، يظل `/ccam:switch` ثم `/exit` ينقلان المحادثة إلى حساب آخر.

## ما يحدث عند بلوغ الحد

1. يوقف Claude Code دورًا في المحادثة عند حد الاستخدام، فيختار خطاف المكوّن الإضافي حسابًا آخر لديه هامش ويُنهي Claude Code.
2. يعرض ccam، الذي يعمل بجانب الجلسة، إشعارًا على سطح المكتب في الطرفيات التي تدعم ذلك، مثل `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`
3. يطبع ccam السطر الأول من المثال السابق، ويشغّل `ccam next --continue` لتلك الجلسة بالحساب المختار. فيطبع هذا الأمر السطرين الآخرين، ويبدأ Claude Code بخيارات الجلسة ووضع الأذونات ومستوى الجهد والوكيل، كما يفعل الترحيل.
4. تبدأ الجلسة الجديدة برسالة ثابتة، وهي الرسالة الوحيدة التي يرسلها النقل نيابة عنك (أما النقل بعد `/ccam:switch` فلا يرسل شيئًا):

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

وإذا كان وكيل فرعي هو الذي بلغ الحد، تكون الرسالة هذه بدلًا من تلك، لأن الوكلاء الفرعيين وسير العمل (workflows) والأوامر الخلفية توقفت مع الجلسة القديمة:

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

وإذا بلغ الحساب الجديد حده هو أيضًا، يتكرر الأمر نفسه هناك. وتمنع سجلات الحدود سلسلةَ النقل هذه من العودة إلى حساب قبل إعادة ضبطه، لذا إذا امتلأت كل الحسابات، تبقى الجلسة على آخرها.

ولإيقاف نقل بدأ، اضغط Ctrl+C في أثناء إغلاق Claude Code: ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## متى ينقل ccam الجلسة

لا ينقل ccam الجلسة إلا إذا تحققت كل الشروط التالية:

1. أن يكون ccam قد بدأ الجلسة في طرفية دون [`--no-auto-switch`](#keep-one-session-on-its-account)، ولا يزال يعمل بجانبها. وهذا شأن الجلسات التفاعلية التي تبدؤها بعد تفعيل `auto_switch`. أما الجلسة التي بدأت قبل ذلك، أو تحت إصدار أقدم من ccam، فيصلها إشعار ينتهي بـ ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` ولا تُنقل أبدًا الجلسات التي تعمل دون إشراف (تشغيلات `-p` والجلسات الخلفية)، ولا `claude remote-control`، ولا Claude Code الذي بدأ دون ccam.
2. أن يكون المكوّن الإضافي لـ ccam مفعّلًا في الحساب، وأن يعمل فيه Claude Code 2.1.214 أو أحدث.
3. أن يكون Claude Code قد كتب الطلب المرفوض في المحادثة، مع موعد إعادة الضبط، لحد الخمس ساعات أو الحد الأسبوعي أو حد Opus أو Sonnet أو Fable في ذلك الحساب.
   - إذا استنفد نموذج Fable حصته الأسبوعية، يقول Claude Code `You've hit your Fable limit` أو `You're out of usage credits`، ويذكر الطلب المرفوض أسبوع Fable. فهذا هو حد Fable، ويحتاج الحساب التالي إلى هامش في أسبوع Fable الخاص به.
   - لا تنقل الجلسةَ أبدًا هذه الحالات: حد الإنفاق، ونفاد أرصدة الاستخدام في أي طلب آخر، والإيقاف الذي تفرضه مؤسسة، وتقييد الخادم، وحد معدّل الطلبات لمفتاح API.
   - يُحتسب حد الوكيل الفرعي أو وكيل سير العمل، حتى لو كانت المحادثة الرئيسية لا تفعل سوى انتظاره. وإذا كان حدًّا أسبوعيًا لـ Opus أو Sonnet أو Fable، فلا تُنقل الجلسة إلا إذا كانت المحادثة نفسها تعمل بذلك النموذج.
4. أن يعرف ccam خطة الحساب، من ملف `.claude.json` فيه أو مما دوّنه `ccam login`. وإلا ينتهي الإشعار بـ `ccam does not know personal's plan, so auto_switch leaves this session.`
5. ألا تكون الجلسة متصلة بـ Remote Control. فلو انتقلت إلى حساب آخر لما عادت إلى الاتصال بالتطبيق الذي توجّهها منه، لذا تبقى حيث هي، ويذكر الإشعار ذلك.
6. أن يكون موعد إعادة ضبط الحد بعد أكثر من 15 دقيقة من الآن. فإن كان الانتظار أقصر، يترك ccam الجلسة لـ Claude Code: `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. ألا تكون قد كتبت أي مطالبة منذ بلوغ الحد.
8. أن يكون لدى حساب آخر هامش ([انظر أدناه](#which-account-it-moves-to)).

## إلى أي حساب تنتقل الجلسة

يختار ccam كما يختار [`ccam next --auto`](/docs/account-selection#choosing-by-usage)، مراعيًا `auto_max_usage` و`auto_strategy` ونموذج المحادثة، من بين الحسابات التي من نوع الحساب الذي تغادره: مقعد آخر في مؤسسة Team أو Enterprise نفسها، أو خطة شخصية أخرى (Pro أو Max). ولا يسري هنا `cross_org` ولا `--cross-org`. ويجب كذلك أن يكون لدى الحساب تسجيل دخول يستطيع Claude Code تجديده، وأن تكون خطته معروفة لـ ccam، وأرصدة الاستخدام فيه معطّلة، وأن يكون هذا المجلد موثوقًا لديه في Claude Code، وأن يشارك الوكيل نفسه إذا كانت المحادثة تعمل بوكيل. وتسرد صفحة [كيف يختار ccam الحساب](/docs/account-selection#when-auto-switch-chooses) كل الشروط.

والنافذة التي لها [سجل حد](/features/usage#the-limit-record) تُعد ممتلئة، والحساب الذي انتقلت إليه جلسة أخرى خلال الدقيقتين الأخيرتين يأتي بعد الحسابات الأخرى.

## حين لا يُنقل شيء

إذا لم يكن لدى أي حساب آخر هامش، لا يُنقل شيء: يتعامل Claude Code مع الحد كالمعتاد، فينتظر في الجلسة أو يعرض خياراته. ويذكر الإشعار الحساب الذي يتحرر أولًا، مثلًا `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` وفي المقاعد يقول `None of your other accounts in Acme has room now`.

وإذا استبعدت آخر شروط الحساب المذكورة أعلاه كل حساب لديه هامش، يذكر الإشعار الحساب والسبب:

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

ويعرف الخطاف أن المحادثة تعمل بوكيل من الإعداد `agent`، أو من الصف الذي يذكر الوكيل ويكتبه Claude Code في المحادثة بين حين وآخر وعند انتهاء الجلسة. فإن لم يكن يذكر الوكيلَ حتى الآن إلا الخيار `--agent` في الجلسة، وكان الحساب المختار لا يشارك الوكلاء، لا يبدأ `ccam next --continue` أي شيء ويُبقي الملاحظة، ويظهر إشعار ثانٍ على سطح المكتب يقول ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` وتضيف رسالة الخطأ على الخطأ القياسي: ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``.

## إبقاء جلسة على حساب واحد

يعيد النقل تشغيل Claude Code، فتتوقف الوكلاء وسير العمل (workflows) الجارية في تلك اللحظة. وإذا كان عملك يجب أن يبقى في جلسة واحدة على حساب واحد، مثل فحص أمني طويل، فابدأ الجلسة بـ `--no-auto-switch`:

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

يأتي الخيار قبل اسم الحساب، لذا لا يقبله أمر مختصر مثل `ccwork`؛ استخدم `ccam --no-auto-switch work` بدلًا منه. وهو يسري على تلك الجلسة وحدها: يبقى `auto_switch` مفعّلًا للجلسات الأخرى. ولا يمكنك إضافته إلى جلسة تعمل بالفعل: اكتب `/exit`، ثم استأنف المحادثة بالأمر الثاني.

وعند بلوغ حد الاستخدام تبقى الجلسة حيث هي، ويذكر الإشعار ذلك: `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` وعندئذ يتعامل Claude Code مع الحد بنفسه؛ فمن الإصدار 2.1.234 ينتظر في الجلسة ويتابع بعد إعادة ضبط حد الخمس ساعات، إلا إذا كانت الجلسة متصلة بـ Remote Control: فأرسل حينئذ مطالبة بعد إعادة الضبط. ويسجّل ccam الحد كالمعتاد، لذا تتخطى الاختيارات التلقائية هذا الحساب حتى ذلك الحين.

ولا يزال بإمكانك نقل المحادثة بنفسك بـ `/ccam:switch` أو `ccam next --continue`. فبعد `/ccam:switch` يبدأ الترحيل الجلسة على الحساب الجديد بـ `--no-auto-switch` أيضًا، أما `ccam next --continue` فيبدؤها دونه. ولا يعمل `--no-auto-switch` و`--fallback` معًا.

## كلفة النقل

- يُعاد تشغيل Claude Code، وهذا يستغرق بضع ثوانٍ.
- تتوقف مع الجلسة القديمة الصدفات الخلفية وخوادم التطوير والوكلاء التي شغّلها Claude.
- يقرأ الحساب الجديد المحادثة كلها من جديد مع أول رد له، كما مع [`ccam next --continue`](/features/next#continue)، ويذكر ccam حجمها. ولا يستخدم النقل [`--brief`](/features/next#brief) أبدًا.

## ما لا تفعله الميزة أبدًا

لا يبدّل `auto_switch` أبدًا الحساب قبل أن يُبلغ Claude Code عن بلوغ حد، ولا يراقب استخدامك في الخلفية، ولا ينسخ تسجيل الدخول ولا يجدّده ولا يمرّره إلى غيره.

## شروط Anthropic

في مقاعد Team وEnterprise ينقل `auto_switch` عملك إلى مقعد آخر في المؤسسة نفسها. ويقول مركز المساعدة لدى Anthropic: «Each seat on a Team plan is assigned to one named individual, and only that person may use it» (يُخصَّص كل مقعد في خطة Team لشخص واحد محدد بالاسم، ولا يجوز لغيره استخدامه)، و«Users can't route their work through another user's account to use that user's remaining usage» (لا يجوز للمستخدمين تمرير عملهم عبر حساب مستخدم آخر للاستفادة مما تبقى من استخدامه) ([خطط Team](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129)؛ والأمر نفسه في [خطط Enterprise](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)).

أما الخطط الشخصية (Pro وMax)، فلا تذكر شروط Anthropic هل يجوز لحساباتك أن يتولى أحدها العمل عن الآخر تلقائيًا عند بلوغ الحد. وتحظر [شروط المستهلك](https://www.anthropic.com/legal/consumer-terms) الوصول إلى الخدمات «through automated or non-human means, whether through a bot, script, or otherwise» (بوسائل آلية أو غير بشرية، سواء عبر روبوت أو سكربت أو غير ذلك) ما لم تأذن Anthropic بذلك صراحةً، والنقل يرسل نيابة عنك إحدى الرسالتين الثابتتين المذكورتين أعلاه. وتدرج [سياسة الاستخدام](https://www.anthropic.com/legal/aup)، السارية منذ 12 نوفمبر 2026، بين ما تحظره: «Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products» (التحايل عمدًا على القدرات أو القيود أو الضوابط المعتمدة في منتجاتنا أو التدخل فيها).

ولا يدّعي ccam أن `auto_switch` يتوافق مع هذه الشروط. فقرار تفعيله لك، وكذلك تبعته: فقد تعلّق Anthropic حسابًا، أو وصول مؤسسة Team أو Enterprise، إذا رأت أن الشروط قد خولفت.

## صفحات ذات صلة

- [المتابعة عند بلوغ الحد](/features/next)
- [كيف يختار ccam الحساب](/docs/account-selection)
- [استخدام كل الحسابات](/features/usage)
- [الفحص والإصلاح](/features/doctor)
