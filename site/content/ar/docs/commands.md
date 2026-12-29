---
title: "مرجع الأوامر"
metaTitle: "مرجع أوامر ccam"
description: "كل أوامر ccam وخياراتها، من ccam add وccam <name> إلى ccam usage وccam next وccam doctor."
updated: 2026-12-30
order: 5
translation: machine
sourceHash: "ca733840b25d"
---

ضع `--dry-run` قبل أي أمر لترى ما سيفعله دون أن يفعله، مثل `ccam --dry-run work`. ويعمل ذلك عند تشغيل Claude Code (`ccam <name>` و`ccam run` و`ccam next` و`ccam agent` و`ccam attach` و`ccam ccusage`)، ومع `group` و`migrate` و`folder` و`shortcut` و`pick` و`config` و`update` و`uninstall` و`doctor --fix`. أما الأوامر التي تقرأ فقط، مثل `list` و`usage` و`share` و`ext`، فتقبله ولا تغيّر شيئًا في كل الأحوال. وترفضه بقية الأوامر بدلًا من أن تعمل، ومنها `group rename`.

<!-- commands -->

## إضافة الحسابات وإزالتها

- يفتح `ccam add` المعالج: الاسم، وتسجيل الدخول، والمجموعات، والأمر المختصر.
- يضيف `ccam add work --group default --group team` الحساب `work` دون المعالج ويضعه في المجموعتين.
- ينشئ `ccam add side --shortcut ccside` أيضًا الأمر `ccside` الذي يشغّل `side`.
- ينشئ `ccam add ci --no-login` الحساب `ci` دون تسجيل الدخول؛ سجّل الدخول لاحقًا بـ `ccam login ci`.
- يضيف `ccam add gw --api --base-url https://llm.example.com --auth bearer --key-from env:GW_KEY` حسابًا يستخدم مفتاح API بدلًا من تسجيل دخول Claude. يقرأ ccam المفتاح عند كل تشغيل ولا يخزّنه أبدًا ([حسابات مفاتيح API](/features/api)).
- يضيف `ccam add ci --token-from env:CLAUDE_TOKEN_CI` حسابًا يسجّل الدخول برمز من `claude setup-token`، ويقرأ ccam الرمز عند كل تشغيل بالطريقة نفسها ([حسابات setup-token](/features/api#setup-token-accounts)).
- يسجّل `ccam login --expired` دخول كل حساب لم يعد تسجيل دخوله يعمل، واحدًا تلو الآخر، بما في ذلك تسجيلات الدخول التي مسحها Claude Code.
- يسجّل `ccam logout side` خروج `side`، ويسألك أولًا إذا كانت تسجيلات الدخول إلى خوادم MCP ستذهب مع تسجيل الدخول.
- يعيد `ccam rename work job` تسمية `work` إلى `job`. وعلى macOS يحتفظ المجلد باسمه، لأن سلسلة المفاتيح تحفظ تسجيل الدخول تحت مسار المجلد.
- يسألك `ccam remove side` أولًا، ثم يسجّل خروج الحساب المُدار (الذي أنشأ ccam مجلده، لا الذي سُجّل بـ `ccam import`) ما لم يكن حساب آخر يحمل تسجيل الدخول نفسه، وينقل مجلده إلى `~/.local/share/ccam/trash`. أما إزالة الحساب المستورد فتُخرجه من مجموعاته وتترك في مجلده نسخة من كل عنصر مشترك.
- يسجّل `ccam import ~/.claude-old --name old` مجلدًا موجودًا لديك باسم `old` في مكانه؛ فلا ينقل ccam أي تسجيل دخول ولا ينسخه أبدًا.

ويبحث `ccam import` دون مجلد عن `~/.claude` و`~/.claude-*` ويسألك عن كل واحد منها؛ والمجلد الذي يفشل استيراده يُذكر بالرسالة `Skipped <path>: <reason>`، وتُسجَّل البقية. وإذا كان اسم مجلد ما يحمله حساب آخر بالفعل، فاستورد ذلك المجلد وحده بـ `ccam import <folder> --name <name>`.

ترفض `ccam rename` و`ccam remove` وأوامر `ccam group` تغيير حساب ما دام Claude Code يعمل به، أيًّا كانت طريقة تشغيله (بما في ذلك الجلسات الخلفية)، فأنهِ الجلسة أولًا. وترفض كذلك العمل ما دام تغيير في المجموعات لم يكتمل: ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.

ويطبع `ccam list --json` كل حساب مع رقمه وأمره المختصر وبريده الإلكتروني ومجلده. وتسرد المصفوفة `groups` مجموعات الحساب، ويربط الكائن `share` كل عنصر (`mcp` و`settings` و`memory` و`extensions` و`history`) بالمجموعة التي يأتي منها، أو بـ `local`.

## تشغيل Claude Code

يشغّل الأمر `ccam <name|number> [arguments]` برنامج Claude Code بذلك الحساب. ولا يقرأ ccam الوسائط التي بعد الاسم، بل يمررها إلى `claude` بالترتيب نفسه، ويسلك الإدخال القياسي ورمز الخروج والإشارات تمامًا كما مع `claude` نفسه. أما `--` بعد الاسم فاختياري.

وإذا شغّلت `ccam` بوسائط دون اسم حساب، مثل `ccam -p "summarise"`، استخدم ccam الحساب المعيّن للمجلد الحالي، وإلا فالحساب الافتراضي:

- يجعل `ccam folder work ~/code/company` الحساب `work` حسابَ المجلد `~/code/company` وكل مجلد تحته.
- يسرد `ccam folder` هذه المجلدات والحساب المستخدم في المجلد الحالي.
- يزيل `ccam folder --remove ~/code/company` مدخل ذلك المجلد.
- يجعل `ccam use work` الحساب `work` الحسابَ الافتراضي.

والخيار `--fallback` قبل اسم الحساب، كما في `ccam --fallback work -p "fix the tests"`، مخصص لتشغيلات `-p`/`--print`: فحين يبلغ الحساب حد الاستخدام، يعيد ccam تشغيل الأمر نفسه بالحساب المسجَّل دخوله صاحب أكبر هامش، ولا يطبع إلا مخرجات التشغيل الذي اكتمل. راجع [الحسابات حسب المجلد](/features/folder) و[إعادة التشغيل عند بلوغ الحد](/features/next#run-again-at-the-limit).

والخيار `--no-auto-switch` قبل اسم الحساب، كما في `ccam --no-auto-switch work`، يبقي تلك الجلسة على حسابها عند بلوغ حد الاستخدام، بينما ينقل `auto_switch = true` الجلسات الأخرى. راجع [إبقاء جلسة على حساب واحد](/features/auto-switch#keep-one-session-on-its-account).

ويشغّل الأمر المختصر مثل `ccwork` حسابه بالطريقة نفسها: يفعل `ccwork --resume` ما يفعله `ccam work --resume`. راجع [الأوامر المختصرة](/docs/commands#shortcuts) أدناه.

## الأوامر المختصرة

- ينشئ `ccam shortcut work ccwork` الأمر المختصر `ccwork` للحساب `work`، أو يعيد تسمية أمره الحالي.
- يعرضه `ccam shortcut work`.
- يحذفه `ccam shortcut work --remove`.

الأمر المختصر أمر تسمّيه بنفسك ويشغّل Claude Code بحساب واحد. ومثل `ccam work`، يمرر كل الوسائط إلى Claude Code دون تغيير، فيعمل `ccwork --resume` و`ccwork -p "hi"` كما تتوقع. وهو رابط إلى ccam في `~/.local/bin`.

الأوامر المختصرة اختيارية: يسألك معالج `ccam add` هل تريد إنشاء أمر مختصر، وينشئه `ccam add <name> --shortcut <command>` دون سؤال، ويعرض `ccam list` الأمر المختصر لكل حساب، أو `-` إن لم يكن له أمر.

تتكون الأسماء من الأحرف a-z و0-9 و`.` و`-` و`_`. ولا يجوز أن يكون الاسم أمرًا من أوامر ccam، ولا أمرًا مختصرًا لحساب آخر، ولا اسم برنامج آخر في `PATH`، ولا ملفًا في `~/.local/bin` لم ينشئه ccam، كنسختك الخاصة من ccam أو رابطك إليه. وإذا عدّلت أمرًا مختصرًا يدويًا في `config.toml` فخالف هذه القواعد، أو كان `claude` أو `ccam`، أو أُعطي لحسابين، فشل تحميل `config.toml` مع ذكر اسم الحساب.

يُبقي `ccam rename` اسم الأمر المختصر كما هو، ويحذف `ccam remove` الأمر المختصر مع الحساب. ويعيد `ccam shims install` إنشاء روابط كل الحسابات، بعد نقل ccam مثلًا؛ والملف الذي يعترض أمرًا مختصرًا واحدًا لا يوقف البقية.

## الاستخدام والتبديل

- يعرض `ccam usage` (أو `ccam u`) استخدام الخمس ساعات والاستخدام الأسبوعي لكل الحسابات. ويعيد `--watch` رسمه كل 60 ثانية، ويطبعه `--json` للسكربتات، ويترك `--source claude` جلب الأرقام لـ Claude Code، فلا يرسل ccam أي رمز. ويضع `--usable-first` الحسابات التي لها هامش أولًا.
- يأخذ `ccam usage import` الاستخدام الذي قاسه حاسوب آخر ([الاستخدام من حاسوب آخر](/features/usage#usage-from-another-computer)).
- يحسب `ccam tokens` الرموز (tokens) التي أرسلها كل حساب وكل مطالبة واستقبلتها في آخر 24 ساعة، وما تكلفه بأسعار API ([`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens)).
- يتابع `ccam next --continue` آخر محادثة في هذا المجلد بالحساب التالي؛ ومع `--brief` يبدؤها محادثةً جديدة من ملخص للمحادثة الأخيرة.
- يشغّل `ccam next --auto` الحساب صاحب أكبر هامش. ويفضّل `--max-usage 80` الحسابات التي تحت 80%، وينتظر `--wait` إعادة الضبط إذا لم يكن لدى أي حساب هامش.
- يجمع `ccam next -c --auto --dsp` الأمرين، ويشغّل Claude Code بالخيار `--dangerously-skip-permissions`.
- يطبع `ccam pick` للسكربت الحساب صاحب أكبر هامش، ويشغّل `ccam "$(ccam pick)" -p "…"` عاملًا عليه.
- يشغّل `ccam agent "…"` مهمة بحساب آخر، مثل وكيل فرعي، ويتابع `ccam agent --resume <id> "…"` عمل ذلك الوكيل.
- يسرد `ccam agents` الجلسات الخلفية لكل الحسابات، ويفتح `ccam attach 49ec0028` إحداها، بمعرّفها أو اسمها، بالحساب الذي بدأها.
- يعرض `ccam ccusage claude daily` باستخدام ccusage تقريرًا عن رموز Claude Code (tokens) وتكاليفه في كل الحسابات، ويعرض `ccam ccusage -a work blocks --active` كتلة الخمس ساعات الحالية لحساب واحد.

**مقاعد Team وEnterprise.** يتنقّل الاختيار التلقائي للحساب (`ccam next` و`--fallback` و`ccam pick` و`ccam agent` والمفتاح `n` في لوحة التحكم، و[`auto_switch`](/features/auto-switch) بعد أن تفعّله) أيضًا بين مقاعد المؤسسة نفسها في Claude Team أو Enterprise، وقد يخالف ذلك شروط Anthropic. اقرأ [الأسئلة الشائعة](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts)، وتحقّق من الأمر مع مؤسستك ومع Anthropic قبل أن تعتمد عليه.

- تختار `next --auto` و`--fallback` و`ccam pick` و`ccam agent` بالطريقة نفسها ([كيف يختار ccam الحساب](/docs/account-selection)): الحسابات التي تحت `auto_max_usage` أولًا (`config.toml`، والقيمة الافتراضية 100)، وفق `auto_strategy` (`headroom` أو `expiring` أو `expiring-weekly` أو `balance`؛ ويحدده تبويب Settings في لوحة التحكم)، مع احتساب النافذة الأسبوعية للنموذج المحدد في `--model`. ولا تختار أبدًا حسابًا بلغ 100% (والنافذة التي أبلغ Claude Code بامتلائها تُحتسب 100% حتى إعادة ضبطها) ولا تسجيل دخول بمفتاح API، وتبقى داخل مؤسسة الحساب الذي تبدأ منه (استخدم `--cross-org` أو `cross_org = true` لتبحث أبعد من ذلك). ومع `use_priority = true` تأتي أولًا الحسابات ذات أدنى رقم `priority` ما دام لها هامش ([الأولوية](/docs/account-selection#priority)).
- يأخذ `--wait` قيمته بعد `=` (`--wait=2h`)؛ وإذا كتبته بمسافة رُفض مع تلميح. وإذا لم يكن هناك حساب يمكن اختياره، خرجت هذه الأوامر بالرمز 75، أو انتظرت، مع `--wait`، أول حساب يُعاد ضبطه.
- ينقل `ccam next --continue` المحادثة حتى بين حسابات لا تتشارك السجل: إذ ينسخها Claude Code حينها إلى الحساب الجديد. ومع `--brief` يبدأ الحساب الجديد محادثة جديدة بدلًا من ذلك، من ملخص يكتبه ccam للمحادثة الأخيرة دون الاستعانة بنموذج ([`--brief`](/features/next#brief)).
- خلافًا لـ `ccam <name>`، يقرأ `ccam next` خياراته بنفسه، فتأتي خيارات Claude Code بعد `--`؛ ودونها يتوقف ccam بالرسالة `unknown flag`.
- يشغّل `ccam agent` مهمة بـ `claude -p` في هذا المجلد بحساب غير الذي استُدعي منه، بوضع الأذونات ومستوى الجهد اللذين تستخدمهما الجلسة المستدعية، ويطبع آخر رد لـ Claude. وإذا بلغ ذلك الحساب حده، استمرت المحادثة بحساب آخر ([وكلاء فرعيون على حسابات أخرى](/features/agent)). وداخل herdr أو تطبيق Herdr، يشغّل `--pane` المهمة بدلًا من ذلك بوصفها Claude Code تفاعليًا في لوح جديد أو طرفية جديدة، ويجوز أن يستخدم الحساب المستدعي أيضًا ([في herdr](/features/agent#in-herdr)).
- داخل Claude Code، يسلّم الأمر `/ccam:switch [account]` من المكوّن الإضافي المحادثةَ إلى حساب آخر، و`ccam hook` هو ما تشغّله خطافاته.
- إذا ضبطت `auto_switch = true` في `config.toml` (على Linux وmacOS؛ معطّل افتراضيًا)، أنهى خطاف الحد أيضًا الجلسة التفاعلية التي شغّلها ccam وتابعها على حساب آخر لديه هامش، لكن من النوع نفسه فقط: مقعد آخر في المؤسسة نفسها، أو خطة شخصية أخرى ([`auto_switch`](/features/auto-switch)).

راجع [المتابعة عند بلوغ الحد](/features/next) و[اختيار حساب للسكربتات](/features/pick) و[وكلاء فرعيون على حسابات أخرى](/features/agent) و[الجلسات الخلفية لكل الحسابات](/features/agents).

## الإعدادات

- يسرد `ccam config` كل إعداد وقيمته، ويشرح `ccam config --help` كل واحد منها.
- يغيّر `ccam config set auto_max_usage 80` إعدادًا بعد التحقق من القيمة.
- يُخرج `ccam config set work.auto false` الحساب `work` من الاختيار التلقائي؛ ويظل `ccam work` يشغّله.
- يغيّر `ccam config set work.slot 1` رقم `work`. وإذا كان الرقم مستخدمًا فيُبدَّل.
- يعيد `ccam config unset auto_max_usage` الإعداد إلى قيمته الافتراضية.

تُكتب إعدادات الحساب الواحد بالصيغة `<account>.<setting>`: `auto` و`max_usage` و`priority` و`slot`. ويطبع `ccam config get <setting>` قيمة واحدة لسكربت، ويطبع `ccam config path` مكان `config.toml`. وما تفعله إعدادات الاختيار التلقائي مشروح في [كيف يختار ccam الحساب](/docs/account-selection#settings).

## شريط القوائم وClaude Desktop

- يضع `ccam menubar install` استخدام كل الحسابات في شريط القوائم على macOS، عبر [SwiftBar](https://github.com/swiftbar/SwiftBar) (`brew install swiftbar`). وتفتح القائمة أيضًا Claude Code بحساب تختاره، وتضبط الحساب الافتراضي، وتوقف الاختيار التلقائي لحساب أو تشغّله. ويزيله `ccam menubar uninstall`.
- يفتح `ccam desktop work` نافذة Claude Desktop للحساب `work`، بجانب نافذتك المعتادة ونوافذ حساباتك الأخرى. ويسرد `ccam desktop` النوافذ، ويحذف `ccam desktop work --delete` مجلد إحداها.

`ccam desktop` تجريبي ويعمل على macOS وWindows. وكل نافذة هي التطبيق المثبّت، مشغّلًا على مجلد بيانات خاص به بالخيار `--user-data-dir`. ولا توثّق Anthropic هذا الخيار لـ Claude Desktop، فقد يتوقف إصدار لاحق عن قبوله. سجّل الدخول مرة واحدة في كل نافذة: فلا ينسخ ccam أي تسجيل دخول ولا يتحقق من الحساب الذي تسجّل به. أما Claude Desktop المعتاد وبياناته فلا يقرؤهما ccam ولا يغيّرهما. وعلى Windows يجب تثبيت التطبيق لكل مستخدم، وتظل النافذة المغلقة تعمل حتى تختار **File** ثم **Exit**.

## المشاركة

- يسرد `ccam group` المجموعات، وما تشاركه كل منها، وحساباتها.
- ينشئ `ccam group add team --items history --members work,side` المجموعة `team` التي تشارك سجل المحادثات بين `work` و`side`.
- يجعل `ccam group set default --add history` كل حساب في `default` يبدأ مشاركة السجل.
- يضع `ccam group join team personal` الحساب `personal` في `team`.
- يُخرج `ccam group leave team side --fresh` الحساب `side` من `team`؛ ومع `--fresh` يبدأ دون عناصر المجموعة بدلًا من نسخة منها.
- يعرض `ccam share work` ما يشاركه `work`، وعبر أي مجموعة.

تشارك المجموعة عناصر بين حساباتها؛ وقد ينتمي الحساب إلى عدة مجموعات، لكن كل عنصر لا يأتي إلا من مجموعة واحدة. راجع [المشاركة بين الحسابات](/features/share).

## نسخ إعداد موجود

- ينسخ `ccam migrate` محتوى `~/.claude` إلى المجموعة `default`.
- يعرض `ccam --dry-run migrate` الخطة ولا ينسخ شيئًا.
- ينسخ `ccam migrate ~/.claude-work --group work --settings --mcp` الملف `settings.json` وخوادم MCP فقط من `~/.claude-work` إلى المجموعة `work`.
- ينسخ `ccam migrate --history --yes` سجل المحادثات فقط، دون أن يسأل.

ينسخ `ccam migrate` الملف `settings.json` و`CLAUDE.md` والإضافات وخوادم MCP على مستوى المستخدم من مجلد Claude Code إلى مجموعة، فتحصل عليها كل الحسابات التي تشارك هذه العناصر. أما المجلد المصدر فيُقرأ فقط ولا يُغيَّر.

- تنسخ `--settings` و`--memory` و`--extensions` و`--mcp` و`--history` العناصر التي تذكرها فقط. ودونها تتيح لك قائمة اختيار في الطرفية أن تختار، وكل شيء فيها محدد ما عدا سجل المحادثات؛ وخارج الطرفية يُنسخ كل شيء ما عدا سجل المحادثات.
- يعمل `--mcp` أيضًا حين يكون `~/.claude` فارغًا أو غير موجود لكن في `~/.claude.json` خوادم.
- يختار `-g` أو `--group` المجموعة.
- ينسخ `-y` أو `--yes` دون سؤال، ويحتفظ بنسخة المجموعة حين يختلف ملف.

ولا تُنسخ تسجيلات الدخول إلى خوادم MCP، لأن تسجيل الدخول المنسوخ يسجّل خروج الحسابات الأخرى التي تحمله؛ وتذكر الخطة الحسابات التي عليها تسجيل الدخول بـ `/mcp`. راجع [نسخ إعداد موجود](/features/migrate).

## خوادم MCP

- يضيف `ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code` خادمًا يشغّل أمرًا، لكل حسابات المجموعة.
- يضيف `ccam mcp add docs --url https://mcp.example.com/mcp --header "Authorization: Bearer $TOKEN"` خادمًا بعيدًا، مع ترويسة تُرسل في كل طلب.
- يضيف `ccam mcp add-json db '{"type":"stdio","command":"db-mcp"}'` خادمًا من JSON بالصيغة التي يقبلها `claude mcp add-json`.
- يسرد `ccam mcp list` خوادم كل مجموعة، والخوادم التي لا يملكها إلا حساب واحد.
- ينقل `ccam mcp import work gh` الخادم `gh` الذي لا يملكه إلا `work` إلى مجموعته.
- يزيل `ccam mcp remove fs` خادمًا من المجموعة.

ينقل `ccam mcp import <account>` الخوادم التي لا يملكها إلا ذلك الحساب إلى مجموعته، ومنها الخوادم المخصصة لمجلد واحد (بـ `claude mcp add` العادي)، فتُحمَّل بعد ذلك في كل مجلد. ويُتخطى الخادم الذي تستخدم المجموعة اسمه لتعريف مختلف؛ أضف `--force` لتستبدل نسخة المجموعة، ويحفظ ccam منها نسخة احتياطية أولًا.

## الصيانة

- يفحص `ccam doctor` إعداد ccam ولا يغيّر شيئًا؛ ويُصلح `ccam doctor --fix` ما يمكن إصلاحه بأمان، مع نسخ احتياطية ([الفحص والإصلاح](/features/doctor)).
- يضع `ccam statusline install` اسم الحساب واستخدامه في سطر الحالة في Claude Code.
- يعرض `ccam ext` المهارات والأوامر وخوادم MCP والخطافات في كل حساب، والمشكلات التي تمنع تحميلها.
- يعيد `ccam shims install` إنشاء روابط الأوامر المختصرة.
- يثبّت `ccam update` أحدث إصدار من ccam، ويكتفي `ccam update --check` بإخبارك هل يوجد إصدار أحدث.
- يزيل `ccam uninstall` كل الحسابات ومجلدات ccam وccam نفسه.
- تطبع `ccam version` و`ccam -v` و`ccam --version` رقم الإصدار.
- يطبع `ccam completion bash` سكربت الإكمال التلقائي لـ bash، ويعمل `zsh` و`fish` و`powershell` بالطريقة نفسها.

يتحقق `ccam update` من مجموع التحقق SHA-256 للإصدار قبل أن يستبدل ccam، ويثبّت `--version v0.2.0` إصدارًا بعينه. أما نسخة ccam المثبّتة من حزمة `.deb` فتُحدَّث بـ apt بدلًا من ذلك. راجع [التحديث](/docs/install#update).

يسرد `ccam uninstall` ما سيزيله ويسألك أولًا: كل الحسابات كما يفعل `ccam remove`، والأوامر المختصرة، ومجلدات ccam، والأمر `ccam`. ويبقى المجلد المستورد في مكانه. راجع [إلغاء التثبيت](/docs/install#uninstall).

## الملفات

| المسار | المحتوى |
| --- | --- |
| `~/.config/ccam/config.toml` | الحسابات والمجموعات والإعدادات (`theme` و`usage_source` و`relay` و`auto_switch` و`cross_org` …). تُكتب الإعدادات في الأعلى، فوق أول `[[group]]` أو `[[profile]]` أو `[[folder]]`: فالإعداد الذي تحت جدول ينتمي إلى ذلك الجدول، لذا ينبّه ccam إليه عند كل تشغيل وفي `ccam doctor`، وترفض الأوامر التي تحفظ الإعدادات العمل حتى يُنقل. وعندما يحفظ ccam الملف، يُبقي التعليقات التي فوق الإعدادات والجداول والحسابات وبعدها؛ وكذلك تعليقات الحساب أو المجموعة التي تعيد تسميتها؛ أما تعليقات الحساب الذي تحذفه فتُحذف، وكذلك التعليقات داخل قيمة تمتد على عدة أسطر |
| `~/.local/share/ccam/profiles/<name>/` | مجلد `CLAUDE_CONFIG_DIR` لكل حساب |
| `~/.local/share/ccam/desktop/<name>/` | مجلد بيانات نافذة Claude Desktop لكل حساب |
| `~/.local/share/ccam/groups/<group>/` | الإعدادات وخوادم MCP والإضافات والسجل المشتركة |
| `~/.local/state/ccam/` | الذاكرة المؤقتة للاستخدام، وسجلات الحدود، والأقفال، والملاحظات، وغيرها من بيانات الحالة (انظر القائمة تحت الجدول) |
| `~/.local/bin/<shortcut>` | الأوامر المختصرة مثل `ccwork`، وهي روابط إلى ccam |

يحوي مجلد الحالة:

- الذاكرة المؤقتة للاستخدام وسجلات الحدود (`usage/<name>.json` و`usage/<name>.limit.json`)؛
- أوقات آخر استخدام؛
- علامات الجلسات والأقفال (`locks/`)؛
- الأوامر المختصرة التي أنشأها ccam (`shortcuts.json`)؛
- تغيير المجموعات الذي لم يكتمل (`group-change.json`)؛
- ما كان في `~/.claude` و`~/.claude.json` حين نظر ccam فيهما آخر مرة، فلا تعرض اللوحة إلا ما تغيّر بعده (`claude-home.json`)؛
- الملاحظات التي يتركها `/ccam:switch` وخطاف الحد (`handoff/<account>/<session>.json`)؛
- آخر مرة اختار فيها `ccam pick` أو `ccam agent` أو `auto_switch` كل حساب (`picks/<name>`؛ ويبقى الاختيار محسوبًا مدة دقيقتين)؛
- وقت انتقال المحادثة إلى حساب آخر، والحساب الذي انتقلت إليه، وتُحفظ 180 يومًا (`moves/<session id>`)؛
- رموز كل ساعة التي يعرضها [تبويب Tokens](/features/dashboard#the-tokens-tab) في لوحة التحكم (`token-hours.json`)؛
- ملخصات `--brief`، وتُحفظ 7 أيام (`brief/<session>.md`)؛
- المحادثات التي شغّلها `ccam agent`، وتُحفظ 30 يومًا (`agent/<session id>.json`).

ويغيّر ضبط `XDG_CONFIG_HOME` أو `XDG_DATA_HOME` أو `XDG_STATE_HOME` أماكن هذه المجلدات. وعلى Windows يعني `~` المجلد `%USERPROFILE%`، والأوامر المختصرة ملفات `<shortcut>.exe`.
