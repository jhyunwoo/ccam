---
title: "ماذا تفعل عندما يبلغ Claude Code حد الاستخدام"
description: "انتظر إعادة ضبط الحد أو تابع المحادثة نفسها فورًا على حساب Claude Code آخر. شرح خطوة بخطوة لطريقة عمل حد الخمس ساعات والحد الأسبوعي."
updated: 2026-11-29
order: 2
translation: machine
sourceHash: "3c9d6f6f4f66"
---

إذا بلغ حسابٌ حدَّ الاستخدام (ويسمّيه كثيرون حد معدّل الطلبات، أو rate limit)، فأمامك خياران: أن تنتظر حتى يُعاد ضبط الحد، أو أن تتابع المحادثة نفسها الآن على حساب آخر تملكه. ومع ccam لا يتطلب الخيار الثاني إلا أمرًا واحدًا: `ccam next --auto --continue`.

## ما الحدود التي يفرضها Claude Code؟

في خطتي Pro وMax، يخضع Claude Code [لحد جلسة مدته 5 ساعات ولحد أسبوعي](https://support.claude.com/en/articles/11145838-using-claude-code-with-your-pro-or-max-plan). والحدّان مشتركان مع Claude على الويب وفي التطبيقات، ويُحتسب الاستخدام عليهما في آنٍ واحد. وحين ينفد أحدهما، [يعرض Claude Code رسالة](https://code.claude.com/docs/en/errors#youve-hit-your-session-limit) مثل «You've hit your session limit · resets 3:45pm». ولا يفيد تغيير النموذج، لأن الحدود تشمل كل النماذج.

## الخيار الأول: انتظر إعادة الضبط

إن كان لديك حساب واحد، فانتظر. فالإصدارات الحديثة من Claude Code [تنتظر في الجلسة المفتوحة](https://code.claude.com/docs/en/interactive-mode#wait-for-a-usage-limit-to-reset) وتتابع المهمة من تلقاء نفسها بعد إعادة ضبط الحد. ويعرض `/usage` داخل Claude Code مقدار ما استهلكته من حدود خطتك.

## الخيار الثاني: تابع على حساب آخر الآن

إن كان لديك حساب ثانٍ، فبوسعك متابعة المحادثة نفسها فورًا. أعدّ ذلك مرة واحدة:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work
ccam group set default --add history
ccam statusline install
```

صار سطر الحالة يعرض الحساب واستخدامه في نافذة الخمس ساعات وأنت تعمل، فلا يفاجئك بلوغ الحد.

وحين تبلغ الحد، اخرج من Claude Code (`/exit`)، ثم شغّل:

```sh
ccam usage
```

```console
 1 personal  just now
   5-hour   ████████████████████ 100%  resets in 22m
   Weekly   ██████████████░░░░░░  68%  resets in 1d 9h
 2 work      just now
   5-hour   ██░░░░░░░░░░░░░░░░░░   8%  resets in 4h 12m
   Weekly   ████░░░░░░░░░░░░░░░░  19%  resets in 5d 2h
→ Most headroom: work   (open it with ccam next --auto)
```

افتح المحادثة في الحساب صاحب أكبر هامش:

```sh
ccam next --auto --continue
```

يبدأ Claude Code بالحساب `work` ومعه أحدث محادثة في المجلد الحالي، بكل ما قيل فيها حتى الآن. ولأنك شاركت السجل (`ccam group set default --add history` أعلاه)، يعمل الحسابان على المحادثة نفسها؛ ودون هذه المشاركة ينسخ Claude Code المحادثة إلى `work`، ويخبرك ccam بعدد الرموز (tokens) التي سيعيد الرد الأول قراءتها.

وإذا ثبّتّ [المكوّن الإضافي لـ ccam](/docs/install#claude-code-plugin) في Claude Code، عرضت الجلسة التي تتوقف عند حدها إشعارًا وسجّلت أن النافذة امتلأت، فلا يختار `ccam next --auto` ذلك الحساب مرة أخرى قبل إعادة ضبطه. ويدوّن `/ccam:switch` (أو `/ccam:switch work`) المحادثة لـ `ccam next --continue`، فيتابع تلك المحادثة بعينها.

**مقاعد Team وEnterprise.** يتنقّل الاختيار التلقائي للحساب (`ccam next` و`--fallback` و`ccam pick` و`ccam agent` والمفتاح `n` في لوحة التحكم، و[`auto_switch`](/features/auto-switch) بعد أن تفعّله) أيضًا بين مقاعد المؤسسة نفسها في Claude Team أو Enterprise، وقد يخالف ذلك شروط Anthropic. اقرأ [الأسئلة الشائعة](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)، وتحقّق من الأمر مع مؤسستك ومع Anthropic قبل أن تعتمد عليه.

## هل يبدّل ccam الحسابات تلقائيًا؟

لا يفعل ذلك إلا إذا فعّلته بنفسك.

- في الوضع الافتراضي لا يبقى ccam قيد التشغيل وأنت تعمل: يشغّل Claude Code ويستبدل نفسه به، فتقرر أنت متى تبدّل. ويختار `ccam next --auto` الحساب صاحب أكبر هامش، داخل مؤسسة Team أو Enterprise واحدة أو بين الخطط الشخصية ([كيف يختار ccam](/docs/account-selection#choosing-by-usage)).
- إذا ضبطت `relay = true` في `config.toml`، بقي ccam قيد التشغيل بجانب الجلسة بدلًا من ذلك، فيتابع `/ccam:switch` المحادثة من تلقاء نفسه، محتفظًا بخيارات الجلسة ووضع الأذونات ومستوى الجهد والوكيل؛ وقبل أن ينقل المحادثة إلى حساب في مؤسسة أخرى، يسألك ccam.
- إذا ضبطت `auto_switch = true` (على Linux وmacOS؛ ميزة تجريبية)، أجرى ccam التبديل بنفسه أيضًا: حين يوقف Claude Code الجلسة عند حدها ويكون لدى حساب آخر من النوع نفسه هامش، يُنهي ccam الجلسة ويتابع المحادثة هناك ([الشروط والتكاليف](/features/auto-switch)).

وتبدّل أدوات أخرى تسجيل الدخول في الجلسة الجارية بدلًا من ذلك؛ وتشرح صفحة [ccam وأدوات تبديل الحسابات الأخرى](/compare/account-switchers) الفرق.

## أمور ينبغي مراعاتها

- شغّل `ccam next --continue` في المجلد نفسه الذي كنت تعمل فيه، لأن المحادثات تُحفظ حسب مجلد المشروع.
- تجنّب تشغيل حسابين على المحادثة نفسها في الوقت نفسه، وسينبّهك ccam إن حاولت.
- إذا لم يكن السجل مشتركًا، نُسخت المحادثة إلى الحساب الآخر ومضت كل نسخة في طريقها؛ وتبقى نقاط الاستعادة التي يسترجع منها `/rewind` الشيفرة مع الحساب الأول.
- قد تستهلك الرسالة الأولى على الحساب الجديد من حده أكثر من المعتاد، لأن ذلك الحساب لم يخزّن المحادثة في ذاكرته المؤقتة بعد. ويبدأ `ccam next --continue --brief` الحساب الجديد بملخص قصير بدلًا من ذلك.
- يتوقف السماح لك بالتبديل بين الحسابات بهذه الطريقة على الشروط التي تسري على كل حساب.

وتجد كل الخيارات في [استخدام كل الحسابات](/features/usage) و[المتابعة عند بلوغ الحد](/features/next).
