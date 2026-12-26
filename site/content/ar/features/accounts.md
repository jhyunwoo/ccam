---
title: "إضافة الحسابات"
description: "أضف حسابات Claude Code بالأمر ccam add، وسجّل الدخول على جهاز بعيد، واستورد مجلداتك الحالية بالأمر ccam import، واعرض الحسابات وأعد تسميتها أو أزلها."
updated: 2026-12-26
order: 1
translation: machine
sourceHash: "710d1d1f0a06"
---

كل حساب في ccam مجلدُ إعدادات مستقل لـ Claude Code، له تسجيل دخوله الخاص. ينشئ `ccam add` حسابًا جديدًا ويسجّل الدخول إليه، أما `ccam import` فيسجّل في ccam مجلدًا موجودًا لديك، مثل `~/.claude`. وتشرح هذه الصفحة أيضًا كيف تعرض الحسابات وتعيد تسميتها وتزيلها.

## طريقة الاستخدام

حيثما يقبل أمرٌ `<name|number>`، تستطيع أن تكتب اسم الحساب أو رقم خانته (العمود `#` في `ccam list`). ولا يغيّر `ccam list` و`ccam completion` شيئًا، لذلك يقبلان `--dry-run`. أما الأوامر التي تغيّر الحسابات (`add` و`login` و`logout` و`use` و`rename` و`remove` و`import`) فترفضه بالرسالة `` --dry-run is not supported by `ccam add`; nothing was changed `` مع ذكر اسم الأمر.

### إضافة حساب

```sh
ccam add
```

إذا شغّلت `ccam add` في الطرفية دون خيارات، يفتح معالجًا يمر بهذه الخطوات:

1. اسم الحساب، إن لم تكن قد كتبته؛
2. طريقة تسجيل دخول الحساب: تسجيل الدخول إلى Claude الآن، أو مفتاح API، أو تسجيل الدخول إلى Claude لاحقًا؛
3. المجموعات التي ينضم إليها، وتكون `default` محددة مسبقًا (وإن لم توجد أي مجموعة بعد، يعرض ما ستشاركه المجموعة `default`)؛
4. `Create a shortcut command for work? [y/N]`؛
5. ملخص تؤكده.

ويعيدك `Esc` خطوة إلى الوراء. وبعد الملخص ينشئ ccam الحساب، وإذا اخترت تسجيل الدخول إلى Claude الآن، يشغّل `claude auth login` الذي يفتح صفحة تسجيل الدخول في متصفحك.

```sh
ccam add work --shortcut ccwork
ccam add side --no-login --group default --group team
```

يكفي أيٌّ من `--group` أو `--no-group` أو `--shortcut` أو `--no-login`، أو التشغيل دون طرفية (من أنبوب مثلًا)، لتخطي المعالج، وعندها يلزمك أن تذكر اسمًا. وهكذا يتعامل ccam مع كل خيار:

- `--shortcut <command>`: يتحقق ccam من اسم الأمر وفق [قواعد الأوامر المختصرة](/features/shortcuts) قبل أن ينشئ أي شيء، وينشئ الأمر في `~/.local/bin` في الخطوة الأخيرة. ودون هذا الخيار لا يُنشأ أمر مختصر.
- `--group <group>`: ينضم الحساب إلى هذه المجموعة بدلًا من `default`. كرّر الخيار لينضم إلى عدة مجموعات. وينشئ ccam المجموعة `default` إن لم تكن موجودة، لكنه يرفض أي مجموعة أخرى غير موجودة بعد ويحيلك إلى `ccam group add`.
- `--no-group`: لا ينضم الحساب إلى أي مجموعة، فلا يشارك شيئًا.
- `--no-login`: ينشئ ccam الحساب دون تسجيل الدخول. سجّل الدخول لاحقًا باستخدام `ccam login <name>`.
- `--api --key-from <source>`: يستخدم الحساب مفتاح API بدلًا من تسجيل الدخول إلى Claude ([حسابات مفاتيح API](/features/api)).

يتكون اسم الحساب من 1 إلى 32 حرفًا من `a-z` و`0-9` و`-` و`_`، ويبدأ بحرف أو رقم. ولا يجوز أن يكون أرقامًا فقط، لأن `ccam 2` يعني الخانة 2. ولا يجوز كذلك أن يكون اسم أمر من أوامر ccam (`add` و`list` و`ls` و`run` و`use` و`next` و`usage` و`u` و`share` و`mcp` و`login` و`logout` و`rename` و`remove` و`rm` و`import` و`migrate` و`doctor` و`shims` و`shortcut` و`completion` و`help` و`version` و`statusline` و`update` و`uninstall` و`folder` و`pick` و`ext` و`group` و`groups` و`hook` و`agent` و`agents` و`attach` و`ccusage`)، فلا يلتبس `ccam <name>` بأمر أبدًا.

يصبح أول حساب تضيفه الحساب الافتراضي. ودون `--group` ينضم الحساب الجديد إلى المجموعة `default`، التي ينشئها الحساب الأول لتشارك خوادم MCP والإعدادات و`CLAUDE.md` والإضافات؛ راجع [المشاركة بين الحسابات](/features/share). وعلى Windows لا يمكن ربط الملفات إلا في وضع المطوّر (Developer Mode)، فدونه ينشئ الحساب الأول `default` بالعنصرين `mcp` و`extensions` وحدهما ويخبرك بذلك (`Note: files can be linked on Windows only in Developer Mode (Settings > System > For developers), so group default shares only mcp, extensions. …`)، ويرفض ccam الخيار `--group` مع أي مجموعة تشارك الإعدادات أو الذاكرة أو سجل المحادثات.

### تسجيل الدخول على جهاز بعيد

عبر SSH قد يتعطل الجزء الذي يجري في المتصفح من `claude auth login`، إذ ينتظر Claude Code إتمام تسجيل الدخول على خادم استدعاء (callback) في الجهاز البعيد (`http://localhost:<port>/callback`)، أما المتصفح الذي يُتم تسجيل الدخول فيعمل على حاسوبك، وهناك لا يقود هذا العنوان إلى أي مكان، فيعرض المتصفح خطأً مثل `ERR_CONNECTION_REFUSED`. لكن العنوان لا يزال يحمل الرمز الصالح لمرة واحدة، فيستطيع ccam أن يوصله:

<!-- motion:accounts-relay -->

لا يسلّم ccam طرفيتك إلى Claude Code، بل يصل الإدخال القياسي لـ Claude Code بأنبوب وينسخ إليه كل سطر تكتبه، فيصل الرمز الذي تلصقه عند مطالبة `Paste code here` في Claude Code كالمعتاد. وإذا كان السطر عنوان استدعاء، لا يقبله ccam إلا إذا كان المضيف `localhost` أو `127.0.0.1` أو `[::1]`، وكان المنفذ مذكورًا، والمسار `/callback`، والمعاملان `code` و`state` موجودين معًا؛ ويجوز أن تحذف `http://`. ثم يطلب ccam هذا العنوان من الخادم بمهلة 10 ثوانٍ ودون اتباع إعادة التوجيه، تمامًا كما كان المتصفح سيفعل. ويصل الطلب إلى خادم الاستدعاء الذي ينتظر عنده `claude auth login` (الخط المتقطع في المخطط)، فيتسلّم Claude Code الرمز ويحفظ تسجيل الدخول، وعلى Linux يحفظه في `.credentials.json` داخل مجلد الحساب. ولا يستطيع سطر ملصوق أن يجعل ccam يتصل بمضيف آخر أبدًا.

ويطبع ccam ما يلي قبل أن يبدأ تسجيل الدخول:

```text
On a remote machine? If your browser ends up on an http://localhost:…/callback page that does not load, paste that address here.
```

وعند النجاح يطبع `→ Passed the sign-in to Claude Code on this machine.`

وما دام تسجيل الدخول ينتظر إدخالًا من طرفية، يوقف ccam صدى الطرفية ووضع السطر، ويعرض `*` مكان كل حرف تكتبه، فلا يظهر على الشاشة الرمز أو عنوان الاستدعاء الذي تلصقه. ويتولى ccam تحرير السطر بنفسه: يرسل `Enter` السطر، ويمحو `Backspace` حرفًا واحدًا، وينهي `Ctrl+D` على سطر فارغ الإدخال. وتعود الطرفية إلى حالتها عند انتهاء تسجيل الدخول، وكذلك عند `Ctrl+C` أو `SIGTERM` أو `SIGHUP`، وكلها تُنهي ccam كالمعتاد. وإذا لم يكن الإدخال القياسي والخطأ القياسي متصلين بطرفية، تُنسخ الأسطر كما تصل.

### تسجيل مجلد موجود لديك

```sh
ccam import
ccam import ~/.claude-ops --name ops
```

يسجّل `ccam import` المجلد في مكانه، بوصفه `dir` في `config.toml`، بدلًا من إنشاء مجلد جديد. ولا ينقله ولا ينسخه أبدًا: فلو نُسخ رمز التحديث، لأخرجت كل نسخة الأخرى من تسجيل الدخول.

ودون وسيط مجلد، يبحث عن مجلدات `~/.claude` و`~/.claude-*` غير المسجلة ويسألك عن كل منها، أما `-y` أو `--yes` فيستورد كل مجلد يجده دون سؤال. ويُشتق الاسم من المجلد (`~/.claude` يصبح `main`، و`~/.claude-work` يصبح `work`، و`~/.claude-2` يصبح `acct2`). وإذا لم يستطع ccam اشتقاق اسم، أو كان الاسم لحساب آخر، يذكر المجلد مع أمر `--name` الذي تشغّله. والمجلد الذي يجده ثم يفشل استيراده يظهر في الرسالة `Skipped <path>: <reason>`، وتُستورد المجلدات الأخرى.

ويسجّل `ccam import ~/.claude-ops --name ops` ذلك المجلد وحده باسم `ops`، ودون `--name` يُشتق الاسم من المجلد كما سبق. ولا يعمل `--name` إلا مع مجلد، لذا يُرفض `ccam import --name ops` بالرسالة `--name needs a folder: ccam import <folder> --name ops`.

يطرح ccam كل أسئلته أولًا، ثم يعيد تحميل `config.toml` ويسجّل المجلدات، فتبقى التغييرات التي حفظتها أوامر ccam الأخرى في هذه الأثناء. وتظهر أسطر `✓` بعد الحفظ.

ودون `CLAUDE_CONFIG_DIR` يحفظ Claude Code الملف `.claude.json` في مجلد المنزل بجوار `~/.claude`. لذلك إذا استوردت `~/.claude` ولم يكن فيه ملف `.claude.json` خاص به، ينشئ ccam الرابط `~/.claude/.claude.json` الذي يشير إلى `~/.claude.json`، فيرى `claude` العادي و`ccam main` الحساب نفسه.

وإذا كان في `~/.claude` ملف `.claude.json` خاص به بجوار `~/.claude.json`، يترك ccam الملفين كما هما وينبّهك. فسيستخدم `ccam main` الملف الداخلي، و`claude` العادي الملف الخارجي، وتبقى بيانات تسجيل الدخول وخوادم MCP في كل منهما منفصلة عن الآخر. وإن أردت ملفًا واحدًا، فاستبدل الملف الداخلي برابط (ويُبلغ عن ذلك [doctor](/features/doctor) أيضًا).

وإذا كان المجلد يحمل تسجيل الدخول نفسه الذي يحمله حساب مسجَّل (أي إنه مجلد منسوخ)، ينبّهك ccam: فأيّ الحسابين جدّد تسجيل الدخول أولًا أخرج الآخر منه، لذا شغّل `ccam login <name>` قبل أن تستخدمه.

ولا تنتمي الحسابات المستوردة إلى أي مجموعة حتى تضيفها إلى إحداها (`ccam group join <group> <name>`)، ولا يُنشأ لها أمر مختصر.

### عرض الحسابات واختيار الحساب الافتراضي

```sh
ccam list
ccam list --json
ccam use 2
```

يعرض `ccam list` (أو `ccam ls`) الخانة والاسم والأمر المختصر والبريد الإلكتروني والمجموعات ووقت آخر استخدام، مع `*` قبل الحساب الافتراضي. والبريد المعروض هو الذي سُجّل به دخول المجلد الآن (من ملف `.claude.json` فيه)، وإذا اختلف عن البريد الذي دوّنه ccam، يأتي البريد المدوَّن بعده بالصيغة `(was …)`:

```console
$ ccam list
   #  Name      Shortcut  Email             Groups        Last used
*  1  work      ccwork    user@example.com  default team  -
   2  personal  -         me@side.dev       default       -
```

```console
$ ccam list
   #  Name      Shortcut  Email                                     Groups   Last used
*  1  work      ccwork    other@company.com (was work@example.com)  default  2m ago
```

ويضيف `ccam list` العمود `Organization` إذا كانت الحسابات تنتمي إلى أكثر من مؤسسة (وتظهر الخطط الشخصية بالقيمة `personal`).

ويطبع `ccam list --json` الحسابات بصيغة JSON للسكربتات. فكل حساب كائن فيه `slot` و`shortcut` و`name` و`email` (بريد تسجيل الدخول الحالي، كما في الجدول) و`default` و`dir` و`last_used` (ويُحذف إن لم يُشغَّل الحساب قط) و`groups` و`share` و`plan` و`org`. ويقرن `share` كل عنصر (`mcp` و`settings` و`memory` و`extensions` و`history`) بالمجموعة التي يأتي منها، أو بالقيمة `"local"`.

ويجعل `ccam use 2` الحساب ذا الخانة 2 افتراضيًا، أي إنه يصبح الحساب الذي يبدأ حين لا تذكر اسم حساب ولم تعيّن [للمجلد](/features/folder) حسابًا. ولا يغيّر هذا الأمر إلا `default` في `config.toml`، ولا يأخذ أي خيارات.

### إعادة تسجيل الدخول وتسجيل الخروج

```sh
ccam login work
ccam login --expired
```

يعيد `ccam login work` تسجيل دخول الحساب الموجود `work` بالطريقة التي يتبعها `ccam add` ([كيف يعمل](#how-it-works)، الخطوتان 5 و6). ولا يأخذ Claude Code البريد الإلكتروني إلا تلميحًا لصفحة تسجيل الدخول، فقد تجد نفسك مسجّلًا الدخول بحساب Claude غير الذي كان من قبل. لذلك يقارن ccam تسجيل الدخول الجديد بما في `[profile.login]` وينبّهك (`ccam: this login is other@company.com, but work was dev@company.com before.`)، ثم يحتفظ بتسجيل الدخول الجديد ويخبرك كيف تتراجع عنه: ``To undo it, run `ccam login work` again and sign in as dev@company.com.``

وتسجيل الدخول إلى حساب Claude آخر يحذف أيضًا [سجل الحد](/features/usage#the-limit-record) لهذا الحساب، لأن تلك الحدود كانت للحساب السابق. وإذا كان حساب ccam آخر مسجّلًا الدخول إلى حساب Claude نفسه، يحذّرك ccam من أن الحسابين يتشاركان حدود الاستخدام.

ويسجّل `ccam login --expired` الدخول، حسابًا بعد حساب، لكل حساب لم يُسجَّل دخوله قط أو انتهى تسجيل دخوله: إما لانتهاء صلاحية رمز التحديث، وإما لأن Claude Code مسح تسجيل الدخول بعد أن رفضه الخادم. وقبل أن يُفتح المتصفح أول مرة، يتحقق من إمكان حفظ `config.toml`. و`--expired` هو الخيار الوحيد للأمر `ccam login`.

```sh
ccam logout side
```

يشغّل `ccam logout side` الأمر `claude auth logout` داخل الحساب ويمسح البريد الإلكتروني المحفوظ، أما بيانات تسجيل الدخول المدوّنة فتبقى ليُقارَن بها تسجيل الدخول التالي. ويُبطل Claude Code تسجيل الدخول ويحذف ما يحفظه للحساب، ومنه تسجيلات الدخول إلى خوادم MCP. لذلك يحذّرك ccam ويسألك أولًا في الحالات الآتية:

- إذا كان تسجيل الدخول يحمل تسجيلات دخول إلى خوادم MCP؛
- إذا كان الحساب قيد التشغيل (فيُسجَّل خروج جلساته أيضًا)؛
- إذا كان مجلد حساب آخر يحمل تسجيل الدخول نفسه (مجلد منسوخ)، فتسجيل الخروج يُبطله هو أيضًا.

مثلًا:

```console
$ ccam logout side
Logging out also removes side's MCP server sign-ins (linear); sign in to them again with /mcp.
Log out side? [y/N]
```

ويسجّل `-y` أو `--yes` الخروج دون سؤال. ولتسجيل الدخول بحساب Claude آخر يكفي `ccam login <name>` وحده، وهو يُبقي تسجيلات الدخول إلى خوادم MCP.

### إعادة تسمية الحسابات وإزالتها

```sh
ccam rename side personal
ccam remove personal
```

يغيّر `ccam rename side personal` اسم الحساب `side` إلى `personal`. فينتقل إلى الاسم الجديد مجلدُه، والحالةُ التي يحفظها ccam باسمه، وملاحظاتُ جلساته؛ ويبقى الحساب افتراضيًا إن كان كذلك، ويحتفظ أمره المختصر باسمه ويظل يعمل. ولا يأخذ هذا الأمر أي خيارات.

أما `ccam remove personal` فيسألك أولًا، ثم يسجّل خروج الحساب إن كان ccam هو من أنشأ مجلده، وينقل المجلد إلى مجلد المهملات `~/.local/share/ccam/trash/`، ويحذف الأمر المختصر للحساب. ويزيل `-y` أو `--yes` الحساب دون سؤال. والحساب الذي سجّلته باستخدام `ccam import` يحتفظ بمجلده وتسجيل دخوله ([الأمان والحالات الخاصة](#safety-and-edge-cases)).

ويرفض الأمران العمل ما دام Claude Code يعمل بالحساب. وتسرد فقرة [إعادة التسمية والإزالة](#rename-and-remove) ما ينتقل، وبأي ترتيب، ومتى يحتفظ المجلد باسمه القديم.

### الإكمال التلقائي في الصدفة

```sh
ccam completion zsh > "${fpath[1]}/_ccam"
```

يطبع `ccam completion zsh` سكربت إكمال تلقائي لـ zsh يُكمل أسماء الحسابات أيضًا، ويحفظه المثال في أول مجلد من `fpath` في zsh. ويعمل `bash` و`fish` و`powershell` بالطريقة نفسها، ومع أي صدفة أخرى يفشل الأمر بالرسالة `only bash, zsh, fish and powershell are supported`.

## كيف يعمل

تمر إضافة الحساب بهذا الترتيب: إنشاء مجلده، ثم ضمّه إلى مجموعاته، ثم حفظ الإعدادات، ثم تسجيل الدخول، ثم إنشاء الأمر المختصر. فعندما تشغّل `ccam add work --shortcut ccwork`، يتخذ ccam هذه الخطوات:

<!-- motion:accounts-add -->

1. يتحقق ccam من الاسم والأمر المختصر قبل أن ينشئ أي شيء.
2. ينشئ ccam المجلد `~/.local/share/ccam/profiles/work/` بالأذونات `0700`، ويعطي الحساب أصغر رقم خانة شاغر، فيُعاد استخدام رقم الحساب المُزال. ويصبح الحساب الأول هو الافتراضي.
3. ينضم الحساب إلى مجموعاته (`default` ما لم يقرر `--group` أو `--no-group` غير ذلك، والحساب الأول هو من ينشئ `default`)، ويربط ccam المجلد الجديد الفارغ بها، فيربط مثلًا `settings.json` بالملف `groups/default/settings.json`. وإذا فشل ذلك يُزال المجلد الجديد، لأن بقاءه سيُفشل كل محاولة لاحقة بالرسالة `folder already exists`.
4. يُحفظ الحساب في `~/.config/ccam/config.toml` عبر ملف مؤقت ثم `fsync` ثم `rename`، فلا يترك أي انهيار ملف إعدادات مكتوبًا نصفه.
5. يشغّل ccam الأمر `claude auth login` بعد أن يضبط `CLAUDE_CONFIG_DIR` على مجلد الحساب، ويمرّر `--email` بآخر بريد للحساب لتكون صفحة تسجيل الدخول معبّأة. وإذا فشل تسجيل الدخول يبقى الحساب، ويطبع ccam الخطأ ويطلب منك تشغيل `ccam login work` لاحقًا.
6. يقرأ ccam المفتاح `oauthAccount` من `profiles/work/.claude.json`: البريد الإلكتروني، ومعرّفَي الحساب والمؤسسة، واسم المؤسسة، والخطة (`claude_max` و`claude_team` …). وقد يبلغ حجم هذا الملف عدة ميغابايتات، لذلك يبحث ccam عن هذا المفتاح وحده بدلًا من تحليل الملف كله، ثم يحفظ هذه التفاصيل في `[profile.login]` داخل `config.toml`.
7. يربط ccam المسار `~/.local/bin/ccwork` بملف ccam التنفيذي، الذي يبحث عند بدئه عن `argv[0]` في `config.toml`، ويدوّن الرابط في `~/.local/state/ccam/shortcuts.json`. وإذا تعذّر إنشاء الرابط يُضاف الحساب رغم ذلك، ويذكر ccam السبب (`Could not create shortcuts: …`)، ويعرض الملخص `shortcut: ccwork (not created; see above)`.

قد يستغرق تسجيل الدخول دقائق، وقد تحفظ عملية ccam أخرى الإعدادات في أثنائه. لذلك تعيد الأوامر التي تنتظر تحميل `config.toml`، وتطبّق عليه تغييرها الوحيد (البريد الإلكتروني هنا)، ثم تحفظه. وللسبب نفسه يعيد `ccam remove` التحميل بعد سؤاله.

### إعادة التسمية والإزالة

يعمل `ccam rename` و`ccam remove` على مجلد الحساب، وعلى ما يحفظه ccam باسم الحساب في أماكن أخرى، وهو:

- `~/.local/state/ccam/last-used/<name>`؛
- `~/.local/state/ccam/mcp/<name>`؛
- ملفات الاستخدام المحفوظة مؤقتًا `~/.local/state/ccam/usage/<name>.json` و`<name>.statusline.json`؛
- سجل الحد `<name>.limit.json`؛
- ملاحظات الجلسات في `~/.local/state/ccam/handoff/<name>/`.

ويتعامل `ccam remove work` معها بهذا الترتيب:

<!-- motion:accounts-remove -->

1. يرفض `ccam remove` أولًا إذا كان الحساب قيد التشغيل، ثم يسألك، ثم يتحقق مرة أخرى بعد إجابتك (فيكتشف أي جلسة بدأت والسؤال مفتوح).
2. يتحقق من إمكان حفظ `config.toml` قبل أن يغيّر أي شيء.
3. إذا كان الحساب يشارك الإضافات، يعيد ccam كتابة الملفين `installed_plugins.json` و`known_marketplaces.json` في المجموعة، لأن Claude Code يحفظ مسارات مطلقة للمكوّنات الإضافية قد تمر عبر مجلد هذا الحساب.
4. بعد ذلك يُسجَّل خروج الحساب المُدار (الذي أنشأ ccam مجلده، بخلاف الحساب المسجَّل باستخدام `ccam import`): يُشغَّل `claude auth logout` في مجلده، فلا يبقى تسجيل دخول صالح ينتظر في مجلد المهملات (أو، على macOS، في عنصر من سلسلة المفاتيح يحمل اسم المجلد، وكان سيرثه أي حساب لاحق بالاسم نفسه). وتُتخطّى هذه الخطوة لحساب مفتاح API، وكذلك إذا كان مجلد حساب آخر يحمل تسجيل الدخول نفسه، لأن تسجيل الخروج سيُبطله أيضًا. وإذا فشل تسجيل الخروج، يُبلَّغ عن ذلك وتمضي الإزالة.
5. ينقل ccam المجلد إلى `~/.local/share/ccam/trash/<name>-<time>/`، ويُحذف الحساب من `config.toml`، وتُحذف المسارات السابقة كي لا يرثها حساب لاحق بالاسم نفسه، ويُزال رابط الأمر المختصر: `✓ side removed (folder moved to /home/you/.local/share/ccam/trash/side-20261023-212306; logged out first)`.

وإذا تعذّر حفظ `config.toml` في النهاية، يعود المجلد من مجلد المهملات. ولاستعادة حساب أزلته، أعِد مجلده من مجلد المهملات ثم سجّل الدخول من جديد.

أما `ccam rename` فيعيد تسمية المجلد، ويعيد كتابة مسارات المكوّنات الإضافية في مجلد `plugins/` داخله لتشير إلى المجلد الجديد بدل القديم. وينقل المسارات السابقة إلى الاسم الجديد، ويُبقي الحساب افتراضيًا إن كان كذلك. ويحدّث أيضًا ملاحظات الجلسات، فيظل `ccam next --continue` يجدها. ويحتفظ الأمر المختصر باسمه. وإذا فشلت إعادة كتابة مسارات المكوّنات الإضافية، أو تعذّر حفظ `config.toml`، يستعيد المجلد اسمه القديم.

وعلى macOS، وعلى Windows حين يحفظ Claude Code تسجيلات الدخول في Credential Manager، يحتفظ المجلد نفسه باسمه القديم، لأن تسجيل الدخول وتسجيلات الدخول إلى خوادم MCP محفوظة تحت مسار المجلد، ونقل المجلد سيُخرج الحساب من تسجيل الدخول. فتدوّن الإعدادات حينها المجلد في الحقل `folder` بجوار الاسم الجديد، ويطبع ccam الرسالة `its folder stays …: the macOS Keychain keeps the login under the folder's path`.

## الأمان والحالات الخاصة

- يرفض `ccam rename` و`ccam remove` العمل ما دام الحساب قيد التشغيل، بالرسالة ``work is running; quit its Claude Code sessions first (`ccam agents` lists them, `ccam work stop <id>` ends a background one)``، لأن الجلسة تظل تكتب في المجلد. ويشمل هذا الفحص Claude Code أيًّا كانت طريقة تشغيله: عبر ccam، أو `claude` العادي، أو بيئة تطوير (IDE)، أو الجلسات الخلفية والخدمة الخلفية (daemon) التي تديرها.
- يرفض `ccam rename` و`ccam remove` و`ccam logout` العمل ما دامت عملية ccam أخرى تجدّد تسجيل الدخول ذاك أو تغيّره: ``another ccam process is using the login of work right now (a refresh, rename, remove or logout); try again in a moment``.
- إذا كانت عملية ccam أخرى تغيّر المجموعات، يرفض `ccam rename` و`ccam remove` العمل بالرسالة `another ccam process is changing the groups right now; try again when it is done`؛ وإذا توقف تغيير سابق في منتصفه، فبالرسالة ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.
- عند تشغيل `ccam remove` على حساب مستورد، يبقى المجلد وتسجيل دخوله كما هما ليستخدمهما `claude` العادي. وإذا كان الحساب في مجموعات، يغادرها أولًا كما يفعل `ccam group leave`: يصبح كل عنصر مشترك نسخةً من نسخة المجموعة داخل المجلد، وتنتقل خوادم MCP التابعة للمجموعة إلى ملف `.claude.json` فيه. ثم يُلغى تسجيل الحساب: `✓ main unregistered (folder ... left in place; it left its groups with a copy of what they share)`. وتنتقل النسخ الاحتياطية التي أنشأها ccam من ملف `.claude.json` إلى `<folder>/.ccam-backup/mcp-<time>`، وإذا تعذّر نقلها تبقى في `~/.local/state/ccam/mcp/<name>/backups` وتذكر الرسالة ذلك. ولا يُنقل مجلدك `~/.claude` إلى مجلد المهملات.
- لا يمكن أن يشترك حسابان في مجلد واحد: فإذا ذكر `config.toml` مجلدًا واحدًا مرتين، فشل تحميله.
- يرفض `ccam add` أي اسم يوجد مجلده بالفعل في `profiles/`، ويحيلك إلى `ccam import`. وعلى macOS يتوقف أيضًا إذا كانت سلسلة المفاتيح لا تزال تحفظ تسجيل دخول أو تسجيلات دخول إلى خوادم MCP لمسار المجلد الجديد، تركها إصدار أقدم من ccam، ويذكر أمر `security delete-generic-password` الذي يزيلها. وإذا تعذّر حفظ `config.toml`، يُزال المجلد الجديد مرة أخرى.
- يرفض `ccam import` المجلد المسجّل من قبل، والمسار الذي ليس مجلدًا، والاسم الذي يحمله حساب آخر. ويحذّرك ccam أيضًا إذا كان المجلد نسخة من `~/.claude` (بتسجيل الدخول نفسه)، حتى لو لم يكن `~/.claude` نفسه مسجّلًا.
- يسألك `ccam logout` أولًا إذا كان الحساب قيد التشغيل، أما `ccam login` فلا يتحقق من ذلك.
- إذا تعذّر على ccam تمرير تسجيل الدخول إلى Claude Code، بعد انتهاء تسجيل الدخول مثلًا، يطبع `ccam: could not pass the sign-in to Claude Code:` مع السبب. وإن كان الخطأ من HTTP فالأرجح أن الرمز انتهت صلاحيته؛ ابدأ تسجيل الدخول من جديد.

## صفحات ذات صلة

- [الإعداد الأولي](/docs/quick-start)
- [التبديل بين الحسابات](/features/launch)
- [الأوامر المختصرة](/features/shortcuts)
- [المشاركة بين الحسابات](/features/share)
- [حسابات مفاتيح API](/features/api)
