---
title: "وكلاء فرعيون على حسابات أخرى"
description: "يشغّل ccam agent جزءًا من مهمة Claude Code بحساب آخر من حساباتك ويعيد إليك ردّ Claude، فتستهلك المهمة الطويلة الواحدة من استخدام عدة حسابات."
updated: 2026-12-04
order: 6
translation: machine
sourceHash: "d53780d88639"
---

يعمل الوكلاء الفرعيون في Claude Code نفسه بحساب الجلسة التي تشغّلهم، فيُحتسب ما يستهلكونه من استخدام ذلك الحساب. أما `ccam agent "<task>"` فيشغّل المهمة عبر `claude -p` في المجلد نفسه، لكن بحساب آخر من حساباتك، ثم يطبع آخر رد من Claude. وحين يُستدعى من جلسة Claude Code، يصبح بمنزلة وكيل فرعي يستهلك من استخدام حساب آخر، فتمضي المهمة الطويلة الواحدة أبعد مما يتيحه حساب الجلسة وحده.

## طريقة الاستخدام

يشغّل Claude Code هذا الأمر عبر أداة Bash. وإذا كان [المكوّن الإضافي لـ ccam](/docs/install#claude-code-plugin) مثبّتًا، فاطلبه بكلامك العادي، مثل: «استخدم حساباتي الأخرى لتنفيذ أجزاء من هذه المهمة»، أو اكتب ذلك في ملف CLAUDE.md. وتوجّه مهارة المكوّن الإضافي Claude Code إلى أن يشغّل كل وكيل في الخلفية، وأن يكتب له مهمة قائمة بذاتها، وأن يعطي كل وكيل يعدّل الملفات جزءًا منفصلًا من العمل أو شجرة عمل git منفصلة (git worktree).

### إسناد مهمة إلى وكيل

```sh
ccam agent "find why TestParse fails and fix it; reply with what you changed"
ccam agent --json < task.md
```

يشغّل `ccam agent "<task>"` المهمة عبر `claude -p` في هذا المجلد بحساب آخر، وينتظر حتى تنتهي. ويجمع ccam الكلمات التي تلي الخيارات في مهمة واحدة، فإن لم تكن هناك كلمات، قرأ المهمة من الإدخال القياسي، كما في السطر الثاني. ويذهب آخر رد من Claude إلى المخرج القياسي، أما الأسطر التي تبدأ بـ `ccam:` فتذهب إلى الخطأ القياسي، وتذكر الحساب والجلسة:

```console
$ ccam agent "summarize what internal/usage does"
ccam: agent runs as work (12% of its 5 hours used); session 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
internal/usage looks up the 5-hour and weekly usage of every account …
ccam: agent finished as work; follow up with: ccam agent --resume 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

أما `--json` فيطبع بدلًا من ذلك `{account, session_id, result, is_error, accounts}`، ويضم الحقل `accounts` كل حساب عملت به المهمة.

ورموز الخروج هي: رمز claude نفسه (`0` إذا أنهى الوكيل عمله)، و`75` (`EX_TEMPFAIL`) إذا لم يكن لدى أي حساب غير الحساب المستدعي هامش، و`1` للأخطاء الأخرى، كأن يحاول وكيلٌ تشغيل وكيل آخر.

**مقاعد Team وEnterprise.** يختار `ccam agent` الحساب بنفسه، وداخل مؤسسة واحدة في Claude Team أو Enterprise يشغّل المهمة على مقعد آخر من مقاعدها، وقد يخالف ذلك شروط Anthropic. اقرأ [الأسئلة الشائعة](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)، وتحقّق من الأمر مع مؤسستك ومع Anthropic قبل أن تعتمد عليه.

### اختيار النموذج

```sh
ccam agent --model opus -- "-v breaks the parser: find out why"
```

يحدد `--model` النموذج الذي يعمل به الوكيل، وعندها تدخل النافذة الأسبوعية لذلك النموذج في اختيار الحساب أيضًا. ودون هذا الخيار يستخدم الوكيل النموذج الافتراضي للحساب. وإذا بدأت المهمة بـ `-`، فضعها بعد `--` كي لا يقرأها ccam على أنها خيار.

### متابعة محادثة الوكيل

```sh
ccam agent --resume 7f3c9a2e-… "now add a test for it"
```

يتابع `--resume <id>` محادثة وكيل سابق بمهمة متابعة. والمعرّف هو معرّف الجلسة الذي يذكره أول سطر وآخر سطر من أسطر `ccam:` التي يطبعها الوكيل. ويشغّل ccam مهمة المتابعة في المجلد الذي عمل فيه الوكيل، بالحساب الذي شغّله إن كان لا يزال لديه هامش، وإلا فبحساب آخر ([كيف يعمل](#how-it-works)، الخطوة 5).

### تغيير الحساب الذي يشغّل المهمة

```sh
ccam agent --strategy expiring "…"
ccam agent --wait=1h "…"
```

يختار `ccam agent` الحساب بالطريقة التي يختار بها [`ccam pick`](/features/pick)، ويقبل الخيارات نفسها:

- `--max-usage <1-100>`: تتقدم الحسابات التي يقل استخدامها عن هذه القيمة. ودون هذا الخيار تسري قيمة `auto_max_usage`، وإلا فالقيمة 100.
- `--strategy headroom|expiring|balance`: [قاعدة الاختيار](/docs/account-selection#choosing-by-usage). ودون هذا الخيار تسري قيمة `auto_strategy`، وإلا فالاستراتيجية `headroom`.
- `--cross-org`: يسمح بتشغيل المهمة أيضًا بحسابات المؤسسات الأخرى. ودونه يقرر ذلك الإعداد `cross_org`، وهو معطّل ما لم تفعّله.
- `--wait[=<duration>]`: إذا لم يكن لدى أي حساب هامش، ينتظر حتى يُعاد ضبط أول حساب بدلًا من الخروج بالرمز 75، مدةً أقصاها 5 ساعات أو المدة التي تكتبها بعد `=`، كما في السطر الثاني.

### معاينة الاختيار

```sh
ccam --dry-run agent "…"
```

يطبع `--dry-run` الحساب الذي كان ccam سيختاره والأمر الذي كان سيشغّله، دون أن يشغّله فعلًا.

### تشغيل خطة كاملة على حسابات أخرى

تشغّل مهارة المكوّن الإضافي لـ ccam `/ccam:agent-driven-development` خطة تنفيذ على طريقة التطوير بالوكلاء الفرعيين في superpowers: منفّذ لكل مهمة، ومراجعة بعد كل مهمة، ومراجعة شاملة في النهاية؛ لكنها تبدأ كل واحد منها بـ `ccam agent`، فيتوزع استخدام الخطة على حساباتك الأخرى بدلًا من حساب الجلسة نفسه. ولإصلاح ما تجده المراجعة، تتابع الوكيل نفسه بـ `--resume`، فيحتفظ الوكيل بمحادثته. وإذا لم يكن لدى أي حساب هامش (رمز الخروج 75)، نفّذت ذلك العمل وحده بالوكيل الفرعي التابع للجلسة. ثبّت المكوّن الإضافي كما هو موضح في [المكوّن الإضافي لـ Claude Code](/docs/install#claude-code-plugin)، أو شغّل `/plugin update` إذا كان مثبّتًا لديك.

### مراقبة الوكلاء

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

يعرض `ccam agent --list` وكلاء آخر 24 ساعة، وأي وكيل لا يزال يعمل مهما مضى على بدئه، من الأحدث إلى الأقدم: الحساب، والحالة، ووقت البدء، والمهمة، وهي السطر الأول من المهمة التي أعطيتها، مقطوعًا عند 80 حرفًا.

```console
$ ccam agent --list
Account  State    Started  Task
work     running  3m ago   Task 4: add the --list flag to ccam agent
work     running  8m ago   Review task 3: spec compliance and code quality
side     moved    12m ago  Review task 3: spec compliance and code quality → work
side     done     42m ago  Task 3: record the title and the caller session
work     failed   1h ago   Task 2: print the agent state in a table
```

الحالات هي:

- `running`: الوكيل يعمل.
- `waiting`: بلغ حسابه حد الاستخدام وليس لدى حساب آخر هامش، فينتظر حتى يُعاد ضبط أحدها (`--wait`).
- `done`: أنهى عمله.
- `failed`: انتهى بخطأ، أو لم يبقَ حساب يمكن أن يتابع به.
- `moved`: بلغ حسابه حد الاستخدام وتابعت المحادثة بحساب آخر. ويُختم عمود المهمة بـ `→ <account>`، ويظهر التشغيل المتابع في صف مستقل، كصف `work` الثاني أعلاه.
- `stopped`: قوطع التشغيل، أو أُنهي `ccam agent` الذي يشغّله.

يقصر `--session <id>` القائمة على الوكلاء الذين بدأتهم جلسة Claude Code تلك، مهما مضى على بدئهم، ويمكن تكراره؛ و`$CLAUDE_CODE_SESSION_ID` هو معرّف الجلسة التي تشغّل الأمر. ويطبع `No agents for this session.` إذا لم يوجد وكلاء، ودون `--session` يطبع `No agents in the last 24 hours.` ويطبع `--json` قائمة كائنات (`[]` إذا لم يوجد وكلاء) بالمفاتيح `session_id` و`account` و`caller` و`caller_session` و`title` و`cwd` و`state` و`moved_to` و`started_at` و`ended_at` (وهذا الأخير فارغ ما دام الوكيل يعمل أو ينتظر، أو إذا أُنهي):

```json
[
  {
    "session_id": "7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f",
    "account": "work",
    "caller": "main",
    "caller_session": "c0ffee00-1111-4222-8333-444455556666",
    "title": "Task 4: add the --list flag to ccam agent",
    "cwd": "/home/me/project",
    "state": "running",
    "moved_to": "",
    "started_at": "2026-12-05T00:27:10Z",
    "ended_at": ""
  }
]
```

داخل Claude Code، يعرض المكوّن الإضافي `ccam-agents` القائمة نفسها لهذه الجلسة في لوحة بجانب المحادثة، ويعرض عدد الوكلاء العاملين في سطر الحالة؛ راجع [لوحة الوكلاء](/docs/install#agents-pane).

## كيف يعمل

1. **يُستبعد الحساب المستدعي.** لا يعمل الوكيل أبدًا بالحساب الذي يُستدعى منه `ccam agent` (حساب الجلسة إن كان ccam هو من شغّلها، وإلا فالحساب الذي يشير `CLAUDE_CONFIG_DIR` إلى مجلده، وإلا فالحساب الذي يشغّله ccam في هذا المجلد)، ولا بمجلد حساب آخر مسجَّل الدخول إلى حساب Claude نفسه، لأن الاثنين يتشاركان الحدود. ويبقى الوكيل في [مؤسسة](/docs/account-selection#staying-in-one-organization) الحساب المستدعي ما لم يقرر `--cross-org` غير ذلك.
2. **يختار كما يختار `ccam pick`.** يستعلم عن الاستخدام كما يفعل [`ccam pick`](/features/pick)، ويحصل الوكلاء الذين يبدؤون بفارق لا يزيد على دقيقتين على حسابات مختلفة، ما دام لدى عدد كافٍ من الحسابات هامش.
3. **يعمل بأذونات الجلسة، ولا يتجاوزها أبدًا.** لا يوجد في `claude -p` أحد يأذن باستخدام أداة، لذلك يأخذ الوكيل وضع الأذونات ومستوى الجهد من الجلسة التي استدعته. وإذا شغّلته من طرفية، يسري الوضع الافتراضي لـ Claude Code وقواعد الأذونات في إعداداتك. وليس في `ccam agent` أي خيار يمنح أذونات أوسع.
4. **عند بلوغ حد الاستخدام، تتواصل المحادثة على حساب آخر.** إذا بلغ حساب الوكيل حده، يسجّل ccam الحد كما كان سيفعل [خطاف المكوّن الإضافي](/features/usage#the-limit-record)، ثم يتابع المحادثة نفسها بالحساب صاحب أكبر هامش: ينسخها Claude Code إلى ذلك الحساب (`--resume <file> --fork-session`)، وتكون أول رسالة فيها «Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.» ويُجرَّب كل حساب مرة واحدة.
5. **تُدوَّن كل محادثة وكيل** في `~/.local/state/ccam/agent/<session id>.json` (وتبقى 30 يومًا): الحساب، والمجلد، وعنوان المهمة، والحساب وجلسة Claude Code اللذان استدعياه، وحالته، ووقت بدئه وانتهائه. وما دام الوكيل يعمل، يحتفظ `ccam agent` الخاص به بملف قفل، `<session id>.lock`، بجوار السجل؛ وبه يميّز `--list` الوكيل العامل من الذي أُنهي، ولا يقرأ مخرجات الوكيل. ويتابع `--resume <id>` المحادثة في مجلدها، بالحساب الذي شغّلها إن كان لا يزال لديه هامش، وإلا فبحساب آخر. ويستبعد [`ccam next --continue`](/features/next) محادثات الوكلاء، فيظل يتابع محادثاتك أنت.

## الأمان والحالات الخاصة

- لا يستطيع الوكيل أن يشغّل بدوره وكلاء آخرين: يميّزه ccam بالمتغير `CCAM_AGENT=1`، ويرفض `ccam agent` أن يعمل داخله.
- حين يتوقف `ccam agent` (بـ Ctrl+C، أو بإشارة، أو لأن Claude Code قاطع الأمر)، يتوقف الوكيل معه.
- لا يرى الوكيل المحادثة التي استدعته، بل يرى مهمته وحدها.
- إذا عدّل عدة وكلاء الملفات نفسها في وقت واحد، كتب كل منهم فوق عمل الآخر. فأعطِ كل وكيل جزءًا منفصلًا من المهمة، أو شجرة عمل git منفصلة.
- إذا انتقلت الجلسة المستدعية إلى حساب آخر ([`auto_switch`](/features/auto-switch))، توقف معها الوكلاء الذين شغّلتهم. لكن محادثاتهم تبقى، ويتابعها `--resume <id>`.
- لا يمكن أن تسمّي حسابًا جديدًا `agent`، لأن `agent` اسم أمر؛ أما الحساب الموجود بهذا الاسم فلا يزال يبدأ بالأمر `ccam run agent`.

## صفحات ذات صلة

- [كيف يختار ccam الحساب](/docs/account-selection)
- [اختيار حساب للسكربتات](/features/pick)
- [المتابعة عند بلوغ الحد](/features/next)
- [الجلسات الخلفية لكل الحسابات](/features/agents)
