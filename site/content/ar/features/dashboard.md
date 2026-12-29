---
title: "لوحة التحكم"
description: "يفتح ccam في الطرفية لوحة تحكم بملء الشاشة تضم الحسابات والمجموعات وقواعد المجلدات والإضافات والفحوص، ويعرض خطة كل تغيير قبل تنفيذه."
updated: 2026-12-30
order: 10
translation: machine
sourceHash: "a910039104e5"
---

إذا شغّلت `ccam` دون وسائط وكان الإدخال القياسي والمخرج القياسي متصلين بطرفية، فتح لوحة تحكم بملء الشاشة؛ وإلا طبع ما يطبعه `ccam list`. تعرض اللوحة كل حساب مع استخدامه ومجموعاته، وتؤدي عمل الأوامر نفسها: التشغيل، والإضافة، وتسجيل الدخول، وتغيير المجموعات، وضبط قواعد المجلدات، وعرض الجلسات الخلفية، والفحص والإصلاح. وتُغلق اللوحة حين تشغّل حسابًا أو تتصل بجلسة خلفية، أما إضافة حساب أو تسجيل الدخول فيستعيران الطرفية لحظةً ثم تعود اللوحة.

```console
 ccam v0.14.0 · 3 accounts · 2 groups               ✔ default · ▸ this folder · • running

 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Your Claude accounts and their usage limits; enter launches the selected one.

 All accounts (2 of 3)  5-hour ████░░░░  48%   Weekly ██████░░  70%   Fable ████░░░░  49%
    # Account       5-hour        Weekly        Fable         Last  Groups
   1. personal ✔  ↻  72% 1h 40m    41% 3d 6h     88% 3d 6h    -     default
 ❯ 2. work      ▸•   25% 4h 12m   100% 22m       10% 5d 2h    -     default team
   3. side          ✘ not logged in                           -     no group

 enter to launch · n for most room · r to refresh · a to add · ? for shortcuts
```

يشرح السطر الذي تحت أسماء التبويبات، في جملة واحدة، الغرض من التبويب الحالي. وفي الطرفية الأعرض يعرض تبويب Accounts البريد الإلكتروني لكل حساب أيضًا. وإذا بلغ عرض الطرفية نحو 92 عمودًا أو أكثر، ترى في آخر سطر التبويبات، أيًّا كان التبويب، هل [`auto_switch`](/features/auto-switch) مفعّل (على Linux وmacOS؛ أما Windows فيتجاهله)؛ ويفعّله [تبويب Settings](#the-settings-tab) أو يوقفه. وحين يكون مفعّلًا، يسرد تبويب Health ما ينقصه بعد: Claude Code 2.1.214 أو أحدث، والمكوّن الإضافي لـ ccam مفعّلًا في كل حساب يسجّل الدخول باشتراك Claude. وما دامت [الأولويات](/docs/account-selection#priority) مفعّلة، يعرض سطر التبويبات أيضًا `priority on` حيث يتسع المكان، ويضيف تبويب Accounts عمودًا اسمه `Prio` (والرمز `-` لمن لا أولوية له). وحين تُختار الحسابات وفق [استراتيجية](/docs/account-selection#choosing-by-usage) غير الافتراضية، يذكرها سطر التبويبات حيث يتسع المكان: `by weekly reset` أو `by 5-hour reset` أو `by balance`. وإذا ضاقت الطرفية، يسقط `priority on` أولًا ثم الاستراتيجية.

وفي كل مرة تُفتح فيها اللوحة، تسأل GitHub في الخلفية هل يوجد إصدار أحدث من ccam. ولا ينتظر الإطار الأول الجواب أبدًا، وإن لم تكن متصلًا بالإنترنت فلا يظهر شيء. وإذا وُجد إصدار أحدث، أوصى به سطر تحت العنوان:

```console
 ● ccam 0.10.2 is available (you have 0.10.1) · press U to update
```

يسألك `U` أولًا، ثم يحدّث ccam كما يفعل [`ccam update`](/features/update): يتحقق من الإصدار بمجاميع التحقق SHA-256، ثم يستبدل ccam في خطوة واحدة. لكن اللوحة المفتوحة أمامك لا تزال من الإصدار القديم، فاخرج منها وشغّل `ccam` من جديد. وإذا تعذّر التحديث من هنا، كما في نسخة ccam المثبّتة من حزمة `.deb`، عرضت اللوحة النصيحة نفسها التي يعرضها `ccam update`، وبقي سطر التحديث ظاهرًا.

يُرسم الإطار الأول من `config.toml` وحده في أقل بكثير من 100 ms، ثم تمتلئ أرقام الاستخدام كلما ردّ حساب. لكل حد عمود: نافذة الخمس ساعات، والنافذة الأسبوعية لكل النماذج، والنافذة الأسبوعية الخاصة بـ Fable؛ وتعني `-` أن الحساب ليست له هذه النافذة. يعرض العمود النسبة المستهلكة والوقت الباقي حتى إعادة ضبط النافذة (`1h 40m`، `3d 6h`)، ويتناقص هذا الوقت ما دامت اللوحة مفتوحة؛ وإذا بلغ عرض الطرفية نحو 94 عمودًا أو أكثر، رُسم شريط أمام النسبة أيضًا. ويتحول لون النسبة إلى الأصفر عند 80% وإلى الأحمر عند 100%. وتميّز العلامة `↻` الحساب الذي يملك إعادة ضبط للحد لم يستخدمها بعد، وهي ما يستعمله الأمر `/limit-reset` في Claude Code. ولا يعرف ccam ذلك إلا مما حفظه Claude Code في مجلد الحساب آخر مرة عمل فيه خلال الأيام الثلاثة الماضية، فقد يملك حساب بلا علامة إعادة ضبط مع ذلك، ولا تستطيع اللوحة أن تعرف كم يملك منها. وإذا فشل استعلام، ظهرت القيم المحفوظة في الذاكرة المؤقتة باهتة. والنافذة التي أبلغ Claude Code بامتلائها تبقى 100% حتى يُعاد ضبطها.

الحساب الذي انتهت صلاحية رمز الوصول فيه، كما يحدث بعد بضع ساعات دون استخدام، تظهر قيمه المحفوظة في الذاكرة المؤقتة باهتة في البداية؛ وفي هذه الأثناء يجدّد ccam الرمز، كما يفعل [`ccam usage --refresh`](/features/usage#expired-logins)، ثم يعرض القيم الحالية. وإذا تعذّر تجديد الرمز، بقيت القيم باهتة، أو ظهرت العلامة الخافتة `⚠ token expired` إن لم تكن هناك قيم. وخارج سلسلة المفاتيح في macOS، مثلًا، لا يجدّد ccam تسجيل دخول حساب يعمل. وإذا كان مجلد حساب آخر يحمل تسجيل الدخول نفسه، فلا يجدّده ccam إلا حين تضغط `r`، لأن التجديد يُخرج الحساب الآخر من تسجيل الدخول. وتعني `⚠ login expired` أن الحساب يحتاج إلى `ccam login`.

وإذا كان لديك حسابان أو أكثر، فإن السطر الذي فوق الجدول يعرض مقدار ما استُخدم من حدود كل الحسابات: لكل نافذة، متوسط نسب الحسابات التي تبلّغ عنها، ويُحسب الحساب الذي بلغ حدّه 100%. وتعني `All accounts (2 of 3)` أن حسابًا واحدًا لا بيانات له (ما زال قيد التحميل، أو سُجّل خروجه، أو هو حساب مفتاح API)؛ أما Fable فتُحتسب فيه الحسابات التي لها نافذة Fable فقط. وإذا ضاقت الطرفية عن نحو 75 عمودًا، عرض هذا السطر نسبه بلا أشرطة، وإذا ضاقت عن نحو 62 عمودًا بدأ بـ `All (2 of 3)`. وإذا لم تتسع الشاشة لكل الحسابات، بقي هذا السطر وعناوين الأعمدة فوقها، وعدّت `↑ 2 more` و`↓ 1 more` الحسابات الخارجة عن العرض.

## التبويبات

| التبويب | ما يعرضه | المفاتيح |
| --- | --- | --- |
| Accounts | الرقم والاسم والبريد الإلكتروني، واستخدام الخمس ساعات والاستخدام الأسبوعي واستخدام Fable مع الوقت الباقي حتى كل إعادة ضبط، وآخر استخدام، والمجموعات؛ `✔` الحساب الافتراضي، و`▸` حساب هذا المجلد، و`•` قيد التشغيل (ويشمل Claude Code الذي بدأ دون ccam: `claude` العادي، وبيئات التطوير، والجلسات الخلفية والعملية التي تديرها)، و`↻` يملك إعادة ضبط للحد لم يستخدمها | في الأسفل |
| Agents | ما يسرده [`ccam agents`](/features/agents): الجلسات الخلفية والجلسات المفتوحة لكل الحسابات، مع حالتها ومجلدها ووقت بدئها (انظر أدناه) | `enter` للاتصال بالجلسة (مثل `ccam attach`)، و`x` لإيقافها، و`r` لإعادة التحميل |
| Tokens | الرموز المرسلة والمستقبَلة في كل ساعة أو كل يوم، لكل الحسابات أو لحساب واحد، في رسم بياني وجدول (انظر أدناه) | `d` للساعات أو الأيام، و`a` للحساب التالي، و`↑`/`↓` للتنقل، و`r` لإعادة العدّ |
| Groups | كل مجموعة وما تشاركه وحساباتها، والحسابات التي لا تنتمي إلى أي مجموعة | `enter` للتعديل، و`n` لمجموعة جديدة، و`e` لإعادة التسمية، و`x` للإزالة |
| Folders | قواعد [`ccam folder`](/features/folder) والقاعدة السارية هنا، حتى لو وصلت إلى المجلد عبر رابط رمزي (تُحفظ القواعد الجديدة بمساراتها الحقيقية بعد حلّ الروابط) | `n` لاستخدام حساب هنا، و`enter` للتغيير، و`x` للإزالة |
| Extensions | ما يعرضه [`ccam ext`](/features/ext): كل إضافة مرة واحدة مع المجموعات التي تأتي منها، و`off:` للحسابات التي لم يُفعَّل فيها مكوّن إضافي ما، وخوادم الحساب الخاصة التي تسري على هذا المجلد وحده، و`This folder's project`، والمشكلات التي لا تخص أي حساب | `r` لإعادة التحميل |
| Sign-ins | خوادم MCP التي ما زال على كل حساب أن يسجّل الدخول إليها، مع رابط تسجيل الدخول وحالته (انظر أدناه) | `enter` لفتح الرابط، و`o` لفتح كل الروابط المنتظِرة، و`p` للصق عنوان إعادة التوجيه، و`x` للتخطي، و`r` لإعادة الفحص |
| Health | ما يُبلغ عنه [`ccam doctor`](/features/doctor)، في مربع لكل حساب (انظر أدناه) | `f` لإصلاح المربع المحدد، و`F` لإصلاح الكل (`doctor --fix`)، و`↑`/`↓` للتنقل بين المربعات |
| Settings | هل [الأولويات](/docs/account-selection#priority) مفعّلة، وكيف [تُختار الحسابات حسب الاستخدام](/docs/account-selection#choosing-by-usage)، وهل [`auto_switch`](/features/auto-switch) مفعّل (انظر أدناه) | `↑`/`↓` للتنقل، و`enter` للتفعيل أو الإيقاف أو الاختيار |

تنتقل بين التبويبات بـ `←`/`→` أو `Tab`، ويسرد `?` مفاتيح التبويب الحالي. ويحدّث `r` أرقام الاستخدام متجاوزًا الذاكرة المؤقتة القصيرة ومجدّدًا رموز الوصول المنتهية، ويعيد تحميل تبويبات Agents وTokens وExtensions وSign-ins وHealth. ويُخرجك `q` أو `Esc` من اللوحة، لكن الخروج أو تشغيل حساب ينتظر أي تجديد أُرسل بالفعل: فربما استبدل الخادم رمز التحديث، ولا يحمل تسجيل الدخول الجديد إلا ردّه.

## مفاتيح تبويب Accounts

| المفتاح | ما يفعله |
| --- | --- |
| `Enter` | يشغّل Claude Code بالحساب المحدد |
| `1`–`9` | ينتقل إلى الحساب الذي يحمل هذا الرقم؛ اكتب `1` ثم `2` بسرعة لتصل إلى 12. ولا يشغّل الحساب إلا `Enter` |
| `↑`/`↓`، `k`/`j` | يتنقل بين الحسابات |
| `n` | يشغّل الحساب الذي سيختاره [`ccam next --auto`](/features/next) ([كيف يختاره](/docs/account-selection#choosing-by-usage)) |
| `o` | يشغّل الحساب بخيارات: `--continue` أو `--resume` أو وسائط أخرى، أو تشغيلًا تجريبيًا |
| `u` | يعرض تفاصيل الاستخدام: نوافذ الخمس ساعات والأسبوع والنماذج مع مواعيد إعادة ضبطها، وهل يملك الحساب إعادة ضبط للحد لم يستخدمها، ومن أين تأتي الأرقام |
| `a` | يضيف حسابًا (بالمعالج الموصوف أدناه) |
| `l` | يسجّل الدخول من جديد |
| `s` | يختار مجموعات الحساب |
| `d` | يجعله الحساب الافتراضي |
| `f` | يستخدمه في المجلد الحالي |
| `e` | يعيد تسميته |
| `c` | يعيّن أمره المختصر أو يزيله |
| `p` | يعيّن [أولويته](/docs/account-selection#priority): 1 أو أكثر، والرقم الأقل يُستخدم أولًا؛ ويُترك فارغًا لإزالتها. ولا تُحتسب الأولويات إلا ما دامت مفعّلة في [تبويب Settings](#the-settings-tab) |
| `x` | يزيله (يسألك أولًا، والخيار No محدد مسبقًا) |

## تبويب Health

حين تفتح تبويب Health، يجري فحوص [`ccam doctor`](/features/doctor) ويرسم العرض نفسه: سطرًا أول فيه علامة لكل حساب، ثم مربعًا لكل حساب. ويمثّل كل صف في المربع مجالًا واحدًا شمله الفحص، وأولها `Folder` ثم `Login` ثم `Share links`، وأمام كل صف علامة: `✔` سليم، و`ℹ` معلومة، و`⚠` تحذير، و`✘` خطأ. وهكذا ترى فورًا أي حساب فيه مشكلة وأين. أما النتائج التي لا تخص أي حساب فتذهب إلى مربع `General`.

```console
 ✘ personal   ⚠ work

 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

 4 problems; f repairs the selected box, F all of them (ccam doctor --fix).
```

تنتقل بين المربعات بـ `↑`/`↓`، ويظهر المربع المحدد بإطار بلون التمييز. ويُصلح `f` المربع المحدد وحده، كما كان `ccam doctor --fix` سيصلحه: في مربع حساب يُصلح ذلك الحساب فقط، وفي مربع `General` يُصلح النتائج التي لا تخص أي حساب (مسارات المكوّنات الإضافية والأوامر المختصرة)؛ أما بقية الحسابات فيُعاد فحصها فحسب. ويسألك قبل أن يبدأ (``Like `ccam doctor --fix`: missing links and group folders are made, and a real file where a link belongs is backed up first; where the group has its own copy, the account then sees the group's. Nothing is lost.``)، والمربع الذي ليس فيه ما يُصلح يكتفي بالرسالة `nothing to repair in <name>`. ويُصلح `F` كل شيء دفعة واحدة مثل `ccam doctor --fix`، ويعيد `r` الفحص.

## تبويب Agents

يعرض تبويب Agents ما يطبعه [`ccam agents`](/features/agents): الجلسات الخلفية والجلسات المفتوحة لكل الحسابات، مع الحساب الذي تتبعه كل جلسة. ويسأل Claude Code في كل الحسابات دفعة واحدة (`claude agents --json`، بمهلة 15 ثانية لكل حساب) عند أول فتح للتبويب، وعند الضغط على `r`، وبعد إيقاف جلسة، وبعد أي تغيير في الإعدادات، ويعرض `Asking every account's Claude Code for its sessions…` حتى تردّ كلها.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Background agents and open sessions of every account; enter attaches to one.

    Account   ID        Name   State          Folder      Started
 ❯  work      -         -      open (busy)    ~/code/web  now
    personal  49ec0028  probe  blocked, idle  ~/code/app  12m

 ✘ lab: could not list its sessions: exit status 1 'claude agents --json' is
   not available in this environment.

 enter to attach · x to stop · r to reload · ? for shortcuts
```

يبيّن العمود `State` حالة الجلسة الخلفية وما تفعله عمليتها، أو `open` للجلسة التفاعلية، كما في `ccam agents`. وإذا تعذّر الاستعلام من حساب، ظهر تحت القائمة سطر `✘` ينقل ما قاله Claude Code، مثل `lab` أعلاه الذي عُطّل فيه عرض الوكلاء. ولا تظهر الجلسات الخلفية المنتهية (يسردها `ccam agents --all`)، وإذا ردّت كل الحسابات ولم تكن لأي منها جلسة، عرض التبويب ``No sessions. Start one in the background with `ccam <account> --bg "…"`.`` وفي الطرفية الضيقة يُسقط التبويب `Started` ثم `Name` ثم `Folder`، ويقتطع مسارات المجلدات الطويلة من اليسار.

إذا ضغطت `Enter` على جلسة خلفية، أُغلقت لوحة التحكم وفُتحت الجلسة في هذه الطرفية بحسابها، كما يفعل `ccam attach <id>`، ولا تعود اللوحة بعدها (في Claude Code ينقلك `←` إلى عرض الوكلاء، و`Ctrl+Z` إلى الصدفة). أما الجلسة المفتوحة فليس لها معرّف، لذا يكتفي `Enter` و`x` معها بالتنبيه إلى أن المطلوب جلسة خلفية. ويسألك `x` أولًا، والخيار `No, keep it` محدد: ``It runs as personal. Like `ccam personal stop 49ec0028`, Claude Code stops it and keeps its conversation, which `ccam attach 49ec0028` opens again.`` فإن وافقت، شغّل ccam الأمر `claude stop <id>` بذلك الحساب، وعرض ``49ec0028 (personal) stopped; `ccam attach 49ec0028` opens it again`` أو سبب تعذّر الإيقاف، ثم قرأ القائمة من جديد.

## تبويب Tokens

يعرض تبويب Tokens عدد الرموز (tokens) التي استخدمتها الحسابات في كل ساعة وما تكلفه بأسعار API، فترى متى جرى العمل وكيف يتغير على مدى الأيام. وهو يحسب الطلبات نفسها التي يحسبها [`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens)، من المحادثات الموجودة على هذا الحاسوب: فلا يشمل claude.ai، ولا الحسابات نفسها على حاسوب آخر.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Tokens sent and received per hour on this computer; cost at API list prices.

 Tokens per hour · all accounts · 24h 1.0B ($1,046) · 7d 6.7B ($5,180) · counted at 14:30

 246.5M │          █
        │          █▂                 ▂     ▆                                             ▁
        │    ▁▆    ██                 █▂  ▁ █                  ▄ ▁▅▅ ▂                   ▄█
        │    ███ ▄▅██▆   ▇            ██ ▇████               ▁▂█ ███▄█   ▁           ▃▅▁ ██
        │   ▂███▅█████▄ ▅█▇         ▃▇██▅█████▅ ▆▇█         ▃███▆█████▅ ▇█▅         ▄███▇██
      0 └─────────────────────────────────────────────────────────────────────────────────▲
                12:00       12-27       12:00       12-28       12:00       12-29

    Hour          Tokens       Cost     Sent  Received  From cache  Requests
 ❯  12-29 14:00   155.2M    $181.06   154.4M    878.4k         89%       460
    12-29 13:00   122.3M    $161.37   121.6M    683.2k         87%       362
    12-29 12:00    41.1M     $94.98    40.9M    195.2k         74%       120
   ↓ 141 more

 d for days · a for one account · r to count again · ? for shortcuts
```

تقع أحدث ساعة على يمين الرسم البياني وفي أعلى الجدول، وتميّز `▲` الساعة المحددة. و`Tokens` هو مجموع `Sent` و`Received`. و`Cost` هو ما تكلفه هذه الرموز بالدولار الأمريكي وفق أسعار القائمة لـ Claude API، وهو تقدير للمقارنة: فلا يُحاسَب به اشتراك. أما `Sent` فهو كل ما يحمله الطلب: المدخلات الجديدة، وما يُقرأ من الذاكرة المؤقتة للمطالبات وما يُكتب فيها؛ و`From cache` هو النسبة التي قُرئت منها. ويبدّل `d` بين الساعات (آخر 30 يومًا) والأيام، وينتقل `a` من كل الحسابات إلى كل حساب له رموز. وتمثل `?` الطلبات التي لا يدل شيء على حسابها، والحسابات المُزالة. وفي طرفية تقل صفوفها عن 22 صفًا يظهر الجدول دون الرسم البياني.

يحذف Claude Code المحادثات القديمة، بعد 30 يومًا ما لم يحدد `cleanupPeriodDays` غير ذلك، لذا يحتفظ ccam بأرقام كل ساعة في `~/.local/state/ccam/token-hours.json`: الأوقات وأسماء الحسابات والأعداد والتكاليف، ولا يحتفظ أبدًا بنص مطالبة أو رد. وفي أول مرة تفتح فيها التبويب، يقرأ ccam آخر 30 يومًا، وقد يستغرق ذلك بضع ثوانٍ؛ وبعدها لا يقرأ إلا ما استجد منذ ذلك الحين. وهو يعدّ حين تفتح التبويب وعند الضغط على `r`، ولا يعمل شيء في الخلفية، فافتح التبويب مرة كل 30 يومًا على الأقل حتى لا تبقى فجوة.

## تبويب Sign-ins

لكل حساب تسجيلات دخوله الخاصة إلى خوادم MCP، فالخادم الذي تحمّله خمسة حسابات يحتاج إلى خمسة تسجيلات دخول. ويجمعها تبويب Sign-ins كلها في شاشة واحدة ويبدؤها نيابةً عنك. فحين تفتح التبويب، وعند الضغط على `r`، يشغّل ccam الأمر `claude mcp list` بكل الحسابات دفعة واحدة في المجلد الحالي، بمهلة 60 ثانية لكل حساب، ويحتفظ بالخوادم التي يُبلغ عنها بالحالة `Needs authentication`: خوادم الحساب الخاصة، وخوادم المشروع المعتمدة في المجلد، وخوادم المكوّنات الإضافية، وموصلات claude.ai. أما الخوادم التي لا يحصل عليها الحساب إلا من مجموعة بالإعداد الافتراضي `mcp_strategy = "flag"` فلا تظهر في القائمة، لأن ccam لا يسلّمها إلى Claude Code إلا عند تشغيل جلسة، فلا يراها `claude mcp list` ولا `claude mcp login`. وفي المقابل تظهر في القائمة خوادم المجموعة المنسوخة إلى ملف `.claude.json` الخاص بالحساب، مع `mcp_strategy = "sync"` أو من أجل Remote Control ([مشاركة MCP](/features/mcp#how-it-works)).

تظهر الصفوف كلما ردّ حساب، تحت `Checking 3 accounts…`. وحين تردّ كل الحسابات، يشغّل ccam الأمر `claude mcp login <server> --no-browser` بحساب كل صف، ستة في وقت واحد؛ ويظهر على البقية `queued` حتى يفرغ مكان.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 MCP servers each account still has to sign in to; open the links to sign in.

 ❯  personal  linear                                                          ✓ signed in
    personal  plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 3:41
    side      linear                ✗ the login ended without storing a token
    work      claude.ai Gmail       https://claude.ai/api/organizations/x/m…  open link
              sign in to claude.ai as me@work.example first
    work      plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 4:11

 enter open link · o open all · p paste redirect URL · x skip · r check again
```

كل رابط هنا رابط تشعبي في الطرفية، تفتحه معظم الطرفيات بـ Ctrl+click أو Cmd+click. ويفتح `Enter` الرابط المحدد في المتصفح، أما `o` فيسألك أولًا ثم يفتح كل الروابط المنتظِرة؛ ولا يفتح ccam أي علامة تبويب في المتصفح من تلقاء نفسه. وينتظر Claude Code المتصفح خمس دقائق، وتعدّ الحالة هذا الوقت تنازليًا. فإذا انقضى، بدأ ccam تسجيل الدخول من جديد وحصل الصف على رابط جديد، ما دامت اللوحة مفتوحة.

بعد أن توافق في المتصفح، يتحول الصف إلى `✓ signed in`. ويعرف ccam ذلك من الرمز الذي خزّنه الحساب، لا من الطريقة التي انتهى بها تسجيل الدخول. ولأن تسجيل الدخول يُلغي أولًا الرمز الموجود لدى الخادم، لا يبدؤه ccam إلا لخادم ليس للحساب رمز له، ويتحقق من ذلك مجددًا قبيل كل بدء؛ وإذا تعذّرت عليه قراءة تسجيلات دخول الحساب، فشل الصف بدلًا من ذلك. أما الخادم الذي يملك الحساب رمزًا له قبل أن يبدأ ccam أي تسجيل دخول إليه، كأن يكون عنوان الخادم قد تغيّر منذ تخزين الرمز، فلا يحصل على رابط، بل يعرض صفه: `has a token already; sign in again with /mcp in Claude Code`.

يعرض الصف الفاشل `✗` وسطرًا واحدًا يذكر السبب. وينتهي الصف بالطريقة نفسها بعد ثلاث مرات متتالية تنتهي فيها المهلة، كل منها بعد أقل من دقيقتين ونصف من بدئها. ويتخطى `x` تسجيل الدخول حتى الفحص التالي، ويعيد `r` فحص كل الحسابات ويبدأ الصفوف الفاشلة والمتخطاة من جديد.

يأتي موصل claude.ai مع حساب Claude، لذا تتشارك الحسابات التي هي حساب Claude نفسه صفًا واحدًا للموصل. ويسجّل رابطه الدخول بأي حساب claude.ai يكون المتصفح مسجّلًا الدخول به في تلك اللحظة، لذا يذكر الصف الحساب الذي ينبغي استخدامه (`sign in to claude.ai as me@work.example first`)، ولا يفتح `o` روابط الموصلات: افتح كلًّا منها بـ `Enter`. ولا يستطيع ccam أن يرى اكتمال تسجيل الدخول إلى موصل. فتتغير الحالة من `open link` إلى `opened` بعد أن يفتحه `Enter`، ولا يسرد الفحص التالي الموصل الذي سُجّل الدخول إليه، ويعمل الموصل بدءًا من التشغيل التالي لـ Claude Code.

على جهاز تصل إليه عبر SSH، يعمل المتصفح على حاسوب آخر. فبعد أن توافق، ينتقل المتصفح إلى عنوان `http://localhost:…/callback?code=…&state=…` لا يُحمَّل، ويعرض التبويب `On a remote machine, press p and paste the address from the browser after approving.` فيأخذ `p` ذلك العنوان ويمرّره إلى تسجيل الدخول المنتظِر. ويتحقق ccam أولًا من أن العنوان يخص الرابط الحالي للصف المحدد، ويرفض العنوان الآتي من صف آخر أو من رابط منتهي الصلاحية بالرسالة `this redirect URL belongs to another sign-in or an expired link`. وليس للموصل عنوان يُلصق.

تستمر تسجيلات الدخول في العمل وأنت تنظر في التبويبات الأخرى. وتتوقف حين تُغلق اللوحة، وكذلك حين تسلّم الطرفية لإضافة حساب أو لتسجيل الدخول. والحساب الذي تعذّر فحصه يظهر له سطر تحت القائمة، مثل `could not check: claude mcp list did not finish within 1m0s`. وإذا لم يكن هناك ما يحتاج إلى تسجيل دخول، عرض التبويب `Every account is signed in to every MCP server it loads.`

## تبويب Settings

يضم تبويب Settings الخيارات التي تسري على كل الحسابات لا على حساب واحد. وتنتقل بين صفوفه الستة بـ `↑`/`↓`، ويغيّر `Enter` الصف الذي عليه المؤشر. ويُحفظ كل تغيير في `config.toml` فورًا، ويذكر سطر الحالة ما تغيّر.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 How ccam chooses accounts and what it does at a usage limit.

 Priority
 ❯ [✔] Use priorities        lowest priority number first (p on Accounts)

 Choose accounts by
   (●) Most room now         the least 5-hour use, then weekly
   ( ) Weekly reset soonest  waste no weekly quota
   ( ) 5-hour reset soonest  waste no 5-hour quota
   ( ) Even weekly use       the most weekly quota left per day

 At a usage limit
   [ ] auto_switch           move a session to another account with room

 enter to change · ↑/↓ to move · ? for shortcuts
```

- يفعّل `Use priorities` الإعداد `use_priority` أو يوقفه. وتعيّن رقم الحساب بالمفتاح `p` في تبويب Accounts، ولا تُحتسب الأرقام إلا ما دام هذا الإعداد مفعّلًا ([الأولوية](/docs/account-selection#priority)). ويقول سطر الحالة `priority is on: the lowest number with room goes first` أو `priority is off: accounts are chosen by usage alone`.
- الصفوف الأربعة تحت `Choose accounts by` هي [الاستراتيجيات](/docs/account-selection#choosing-by-usage)، والصف المعلَّم هو المستخدم. والضغط على `Enter` في صف آخر يختاره ويحفظه باسم `auto_strategy`: فالصف `Most room now` قيمته `headroom`، والصف `Weekly reset soonest` قيمته `expiring-weekly`، والصف `5-hour reset soonest` قيمته `expiring`، والصف `Even weekly use` قيمته `balance`. ولأن `headroom` هي القيمة الافتراضية، فاختيار `Most room now` يزيل `auto_strategy` من الملف. ويقول سطر الحالة مثلًا `accounts are now chosen by weekly reset soonest (expiring-weekly)`. أما `Enter` على الصف المعلَّم فلا يكتب شيئًا. وإذا احتوى `config.toml` على قيمة `auto_strategy` لا يعرفها ccam، فلا يُعلَّم أي صف، ويستبدلها اختيار أي صف.
- يفعّل `auto_switch` الإعداد الذي يحمل الاسم نفسه أو يوقفه (على Linux وmacOS). ويوقفه `Enter` فورًا، أما عند التفعيل فيسألك أولًا لأنه ينقل جلساتك بين الحسابات، ومدى توافق ذلك مع شروط Anthropic قرار يعود إليك ([التفاصيل](/features/auto-switch#anthropic-s-terms)). ويسري على الجلسات التي تبدأ بعد ذلك. أما Windows فيتجاهل الإعداد: يظهر الصف باهتًا ويقول `ignored on Windows`، ويكتفي `Enter` بالتنبيه إلى ذلك ولا يحفظ شيئًا.

## تغيير المجموعات

في تبويب Groups يفتح `Enter` المحرّر: العناصر على اليسار والحسابات على اليمين، وتنتقل بينهما بـ `Tab` وتبدّل التحديد بـ `Space`. ويظهر باللون الرمادي، مع ذكر السبب، كل عنصر يحصل عليه أحد الحسابات أصلًا من مجموعة أخرى، وكذلك كل حساب سيحصل على عنصر مرتين؛ فالعنصر لا يأتي إلا من مجموعة واحدة. ثم يعرض `Enter` الخطة:

```console
 ──────────────────────────────────────────────────────────────────────────────
  Groups of side

  ● side  +history (group team)
    ⎿  link     projects, history.jsonl: profiles/side → groups/team

  Do you want to apply this plan?
  ❯ 1. Yes
    2. No
```

إذا اختلف ملف عن نسخة المجموعة، سألك ccam أولًا ماذا يفعل (الإبقاء على نسخة المجموعة، أو استخدام نسختك، أو الدمج). ثم يجري التغيير في الخلفية بالشيفرة نفسها التي يستخدمها [`ccam group`](/features/share): تُحفظ الإعدادات أولًا، ثم تُنقل بيانات كل حساب بالترتيب، وتذهب الملفات الأصلية إلى `.ccam-backup/`؛ والحساب الذي يترك مشاركة MCP يحتفظ بخوادم المجموعة في ملفه `.claude.json`.

ويُرفض كل تغيير سينقل بيانات حساب قيد التشغيل، مع ذكر اسم الحساب، حتى لو بدأ الحساب بعد فتح الخطة. وتُرفض كذلك الخطة التي تقادمت لأن عملية ccam أخرى غيّرت المجموعات، بالرسالة `the groups changed while this plan waited; nothing was moved, make the change again`. وما دامت عملية ccam أخرى تغيّر المجموعات، يُقابَل أي تغيير جديد أو إعادة تسمية أو إزالة بالرسالة `another ccam process is changing the groups right now`؛ وبعد تغيير توقف في منتصفه، تنتظر هذه العمليات حتى يُكمله `F` في تبويب Health (أو `ccam doctor --fix`).

## إضافة حساب

يفتح `a` المعالج نفسه الذي يستخدمه `ccam add` في الطرفية:

1. اسم الحساب.
2. طريقة تسجيل الدخول: باشتراك Claude الآن (في المتصفح)، أو [بمفتاح API](/features/api)، أو باشتراك Claude لاحقًا.
3. لمفتاح API: من أين يقرأ ccam المفتاح عند كل تشغيل (`env:NAME` أو `command:COMMAND`)، ونقطة النهاية، وطريقة إرسال المفتاح، والنموذج.
4. المجموعات التي ينضم إليها الحساب، و`default` محددة مسبقًا (وإن لم تكن هناك مجموعات بعد، فما الذي ستشاركه المجموعة `default`).
5. أمر مختصر، إن أردته.
6. ملخص تؤكده.

يعيدك `Esc` خطوة إلى الوراء، وفي الخطوة الأولى يغلق المعالج.

## إزالة حساب

يسألك `x` قبل أن يحدث أي شيء، والخيار No محدد، ويشرح ما تفعله الإزالة: `It is logged out first (its login is revoked), then its folder goes to ccam's trash; the groups' shared files stay.` وليس لحساب مفتاح API تسجيل دخول يُلغى، وإذا كان حساب آخر يحمل تسجيل الدخول نفسه فلا يُسجَّل خروجه. أما الحساب المستورد فيحتفظ بمجلده: `It was imported, so its folder /home/me/.claude stays where it is: it leaves its groups first and keeps a copy of what they share, then ccam forgets it.`

## الألوان

تتبع الألوان أدوار الألوان في واجهة Claude Code الطرفية، فيبدو ccam منسجمًا معه حين يعمل بجانبه؛ وتأخذ كل مجموعة لونًا مشتقًا من اسمها. ويسأل ccam الطرفية عن لون خلفيتها ليختار سمة فاتحة أو داكنة. ولتختار السمة بنفسك، اكتبها في أعلى `config.toml`، فوق أول `[[group]]` أو `[[profile]]` أو `[[folder]]`:

```toml
theme = 'dark'   # auto (default), dark, light, dark-daltonized, light-daltonized, dark-ansi, light-ansi
```

السمات `-daltonized` مخصصة لعمى اللونين الأحمر والأخضر، والسمات `-ansi` تستخدم ألوان الطرفية نفسها، وعددها 16 لونًا. ويوقف `NO_COLOR` الألوان كلها.

## نسخ ما أضيف إلى ~/.claude

تثبّت بعض الأدوات مهاراتها ومكوّناتها الإضافية وخطافاتها وخوادم MCP في `~/.claude` و`~/.claude.json`، فيقرؤها `claude` العادي ولا تقرؤها حسابات ccam. وفي كل مرة تُفتح فيها لوحة التحكم، يقارن ccam هذين الملفين في الخلفية بما رآه في المرة السابقة. وإذا وُجد ما سيصل جديدًا إلى الحسابات، سألك مرة واحدة حين لا يكون أي حوار آخر مفتوحًا:

```console
 ──────────────────────────────────────────────────────────────────────────────
  ~/.claude changed

  Since ccam last looked, ~/.claude gained:
    skills/        new: find-skills, review
    settings.json  adds hooks.SessionStart
    MCP servers    new: linear
  Copy them into every account (personal, work, side)?

  ❯ 1. Copy into every account
    2. No, skip these changes
```

- `1` ينسخها. يذهب كل عنصر إلى المجموعة التي تشاركه، فيحصل عليه كل أعضائها مرة واحدة، وإلى مجلد كل حساب لا يحصل على العنصر من أي مجموعة. ويذكر سطر الحالة الحسابات التي حصلت عليه.
- `2` يسجّل ما يحتويه `~/.claude` الآن ولا ينسخ شيئًا: `skipped; ccam asks again when ~/.claude changes`.
- `Esc` يغلق الحوار ولا يسجّل شيئًا، فتسأل لوحة التحكم التالية مرة أخرى.

في المرة الأولى لا يكون لدى ccam سجل بعد، فيحمل الحوار العنوان `Copy from ~/.claude` ويسرد ما في `~/.claude` وتفتقر إليه الحسابات. وإذا لم يتغير شيء، فلا تسأل لوحة التحكم عن شيء.

ما ينسخه: `settings.json` و`keybindings.json` و`CLAUDE.md` والمجلدات `agents` و`commands` و`skills` و`plugins` و`output-styles` و`rules`، وخوادم MCP الخاصة بالمستخدم في `~/.claude.json`: أي العناصر التي تستطيع [المجموعة](/features/share) مشاركتها، من دون سجل المحادثات. ولا يحذف ما أُزيل من `~/.claude`، ويستثني `hooks/` و`skills/synced/` ورموز تسجيل الدخول.

- الملف الذي غيّره حساب يبقى كما هو. ولا يستبدل ccam ملفًا إلا ما دامت نسخة الحساب هي التي رآها ccam آخر مرة في `~/.claude`؛ وإلا انتهى سطر الحالة بالعبارة `1 file differs in the accounts and stays as it is`. أما `settings.json` و`keybindings.json` فيُدمجان بدلًا من ذلك: تُضاف المفاتيح الجديدة وتُقدَّم قيم الحساب نفسه. وتُوجَّه المسارات في سجلات المكوّنات الإضافية إلى مجلد المجموعة أو الحساب.
- marketplace للمكوّنات الإضافية (`plugins/marketplaces/<name>`) نسخة واحدة، لذا يحدّثه ccam كاملًا أو لا يحدّثه: فقط ما دام الحساب يحتفظ به كله كما رآه ccam آخر مرة في `~/.claude`. فإذا غيّر الحساب أي ملف منه بقي marketplace كله كما هو عنده، وإذا كان الحساب يفتقد marketplace رآه ccam من قبل فلا يُنسخ منه شيء. أما marketplace الجديد في `~/.claude` فيصل إلى كل حساب.
- الملف الذي يُستبدل أو يُدمج يُنسخ أولًا إلى `.ccam-backup/<time>/` في مجلد تلك المجموعة أو ذلك الحساب.
- لا يُكتب ملف `.claude.json` لحساب قيد التشغيل ما دام Claude Code قد يكتب فيه أيضًا: فتنتظر خوادم MCP الخاصة به، ويقول سطر الحالة `MCP servers wait until no session runs in side`، وتسأل لوحة التحكم التالية بعد انتهاء الجلسة مرة أخرى.
- يُقرأ `~/.claude` و`~/.claude.json` فقط ولا يُكتب فيهما. ويحتفظ ccam بسجله في `~/.local/state/ccam/claude-home.json`.

## الأمان والحالات الخاصة

- تستدعي لوحة التحكم الدوال نفسها التي تستدعيها الأوامر، فتسري كل القواعد: خطة قبل نقل أي بيانات، ورفض المساس بالحسابات قيد التشغيل، ونسخ احتياطية، ورموز تسجيل دخول لا تغادر حسابها أبدًا.
- ليس في لوحة التحكم تشغيل تجريبي: يطبع `ccam --dry-run` دون اسم الطريقة التي سيبدأ بها حساب هذا المجلد، ويتيح `o` على أي حساب تشغيلًا تجريبيًا لذلك التشغيل وحده.
- تُعاد الطرفية إلى حالتها قبل أن يبدأ Claude Code أو تُفتح صفحة تسجيل الدخول.
- إذا ضاقت الشاشة عن مربع حوار، سقطت صفوف التبويب أولًا، وتُقتطع الأسطر بـ `…` بدل أن تلتف. وفي الشاشة القصيرة تسقط بعدها الأسطر الفارغة ووصف التبويب، ليبقى سطر تلميحات المفاتيح ظاهرًا. وإذا قلّ العرض عن 40 عمودًا أو الارتفاع عن 8 صفوف، لم تعرض اللوحة إلا `Too small: ccam needs 40x8 (now 36x7)`.
- إذا ضغطت `Ctrl+C` في أثناء تطبيق تغيير أو إزالة أو تحديث أو إصلاح، انتظر ccam حتى ينتهي، وكتب في سطر الحالة `ccam quits when it is done.`
- بعد تحديث ccam بالمفتاح `U`، لا يعود عرض التحديث إلى الظهور حين ترجع اللوحة من إضافة حساب أو من تسجيل الدخول.

## صفحات ذات صلة

- [المشاركة بين الحسابات](/features/share)
- [التبديل بين الحسابات](/features/launch)
- [إضافة الحسابات](/features/accounts)
- [استخدام كل الحسابات](/features/usage)
