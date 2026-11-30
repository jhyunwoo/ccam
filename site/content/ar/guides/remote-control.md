---
title: "استخدام Remote Control مع ccam"
description: "شغّل Remote Control في Claude Code بأي حساب عبر ccam <name> rc، واعرف الخيارات التي تسري، ولماذا يعرض ccam نسخ خوادم MCP المشتركة، وكيف تحل المشكلات."
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

يشغّل `ccam work rc` ميزة Remote Control في Claude Code بالحساب `work`، فتتحكم في الجلسات التي تعمل على هذا الحاسوب من claude.ai/code أو من تطبيق Claude على الهاتف. ويعمل مثل `claude rc` باستثناء فرق واحد: إذا كان الحساب يشارك خوادم MCP، يسألك ccam مرة واحدة هل ينسخها إلى ملف الحساب `.claude.json`، لأن هذا الملف هو المكان الوحيد الذي تقرأ منه جلسات Remote Control الخوادم.

## تشغيله

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

يشغّل `ccam work rc` ميزة Remote Control بالحساب `work`، ويشغّلها `ccam 2 rc` بالحساب الذي يحمل الرقم 2 في `ccam list`. و`remote-control` هو الاسم الطويل لـ `rc`. ويعمل [الأمر المختصر](/features/shortcuts) بالطريقة نفسها: `ccwork rc` هو `ccam work rc`. شغّل الأمر في المجلد الذي تريد العمل فيه، ثم افتح claude.ai/code أو تطبيق Claude وأنت مسجّل الدخول بحساب Claude نفسه الذي يستخدمه `work`.

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

تصل الخيارات التي بعد `rc` إلى Remote Control دون تغيير: يسمّي `--name laptop` الجلسة التي تظهر في claude.ai/code، ويبدأ `--spawn worktree` كل جلسة جديدة في شجرة عمل git خاصة بها ([خيارات Remote Control](#remote-control-options)).

```sh
ccam --dry-run work rc
```

ويطبع `--dry-run` قبل اسم الحساب الأمرَ بدلًا من تشغيله ([خيارات ccam](#ccam-options-and-settings)).

## الخيارات

يلتقي هنا نوعان من الخيارات: خيارات ccam، وتأتي قبل اسم الحساب أو تُكتب في إعدادات ccam، وخيارات Remote Control، وتأتي بعد `rc` وتصل إلى Claude Code دون تغيير.

### خيارات ccam وإعداداته

| الخيار أو الإعداد | ما يفعله | القيمة الافتراضية |
| --- | --- | --- |
| `--dry-run` (قبل اسم الحساب) | يطبع البيئة والأمر، وتنبيه MCP إن وُجد. لا يسأل ولا ينسخ | معطّل |
| `mcp_strategy = "sync"` في أعلى `~/.config/ccam/config.toml` | ينسخ خوادم المجموعة إلى `.claude.json` قبل كل تشغيل، لـ Remote Control أو لغيره، فلا يُطرح أي سؤال أبدًا | `"flag"` |
| `ccam group leave <group> work` | يُخرج الحساب من المجموعة التي تشاركه MCP. وتُنسخ خوادم المجموعة إلى ملفه `.claude.json` على أنها خوادمه، فتتوفر لـ Remote Control ولا يُطرح أي سؤال؛ ومع `--fresh` يبدأ الحساب بخوادمه الخاصة وحدها | ضمن `default` |

إذا كان الحساب يشارك خوادم MCP وكان ملفه `.claude.json` يفتقد القائمة الحالية للمجموعة، أو اختفى منه خادم منسوخ، سألك ccam: `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`. فإن أجبت `y` نسخها، وإن أجبت `N` أو ضغطت Enter بدأ دونها.

### خيارات Remote Control

كل ما يأتي بعد `rc` يخص Claude Code. وهذه خيارات `claude remote-control` في Claude Code 2.1.304؛ ويطبع `ccam work rc --help` قائمة إصدارك أنت.

| الخيار | ما يفعله |
| --- | --- |
| `--name <name>` | اسم الجلسة الذي يظهر في claude.ai/code |
| `--remote-control-session-name-prefix <prefix>` | بادئة أسماء الجلسات التي تُولَّد تلقائيًا (الافتراضي: اسم المضيف) |
| `-c`، `--continue` | يعيد الاتصال بآخر جلسة سجّلها Remote Control لهذا المجلد، خلال نحو 4 ساعات |
| `--session-id <id>` | يعيد الاتصال بجلسة محددة |
| `--permission-mode <mode>` | وضع الأذونات للجلسات الجديدة: `acceptEdits` أو `auto` أو `bypassPermissions` أو `default` أو `dontAsk` أو `plan` |
| `--spawn <mode>` | `same-dir` (الافتراضي)، أو `worktree` (شجرة عمل git لكل جلسة)، أو `session` (جلسة واحدة، ويخرج عند انتهائها) |
| `--capacity <N>` | الحد الأقصى لعدد الجلسات المتزامنة في وضعي `same-dir` و`worktree` (الافتراضي 32) |
| `--[no-]create-session-in-dir` | ينشئ جلسة أولى في المجلد الحالي عند البدء (مفعّل افتراضيًا) |
| `--[no-]chrome` | يفعّل Claude in Chrome للجلسات الجديدة (معطّل افتراضيًا) |
| `-d`، `--debug`، `--debug-file <path>`، `-v`، `--verbose` | مخرجات التصحيح والمخرجات المفصّلة |

يقرأ ccam أمر Claude Code كما يقرؤه Claude Code، متخطيًا الخيارات مع قيمها، فيشغّل كل من `ccam work rc --name laptop` و`ccam work --model opus rc` ميزة Remote Control. أما الخيار الذي لا يعرفه ccam فيُعامَل كأنه بلا قيمة؛ لذا ضع `rc` مباشرة بعد اسم الحساب احتياطًا.

## ما يفعله ccam

يسلك التشغيل الطريق المعتاد ([التبديل بين الحسابات](/features/launch)) مع تغيير واحد في خطوة MCP:

<!-- motion:launch-rc -->

1. يجد ccam الحساب، ويفحص روابط مشاركته، ويحدد مكان `claude`، كما في أي تشغيل.
2. يرى أن الأمر `rc` أو `remote-control`، فلا يضيف `--mcp-config`.
3. إذا كان الحساب يشارك خوادم MCP، قارن ملف المجموعة `mcp.json` بالملف `sync-stamp` في `~/.local/state/ccam/mcp/work/`، وتحقق من أن كل خوادم المجموعة لا تزال في `.claude.json`. فإن كان `.claude.json` يحوي الخوادم الحالية بالفعل، أو لم تكن للمجموعة خوادم، انتقل مباشرة إلى الخطوة 6.
4. وإلا ذكر الخوادم التي ستفتقدها الجلسات:

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. إذا أجبت `y`، حفظ نسخة احتياطية من `.claude.json`، وأخذ قفل Claude Code نفسه، وأضاف خوادم المجموعة إلى `mcpServers` مع الإبقاء على خوادم الحساب الأخرى؛ وإذا كان للحساب خادم خاص يحمل اسم أحد خوادم المجموعة، أبقى ccam خادم الحساب وأخبرك بذلك. أما إذا أجبت `N`، أو لم تكن هناك طرفية، أو كان الحساب قيد التشغيل، فلا يغيّر شيئًا ويخبرك بذلك:

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. يدوّن الجلسة، ويضبط `CLAUDE_CONFIG_DIR` على مجلد الحساب، ثم يستبدل نفسه بـ `claude rc` عبر `exec`.

بعد ذلك يظل Remote Control يعمل خادمًا. وكل جلسة يبدؤها لك عملية فرعية منه، فتعمل بالحساب `work`: بتسجيل دخول `work` وإعداداته وسجل محادثاته، ويُحتسب استخدامها من حد استخدام `work`. ويعدّ ccam الحساب قيد التشغيل ما دام خادم Remote Control الذي شغّله يعمل. أما الخادم الذي بدأ بـ `claude remote-control` العادي فلا يُحتسب إلا ما دامت فيه جلسات؛ إذ لا يستطيع ccam أن يرى خادمًا لم تبدأ فيه أي جلسة بعد.

ويُظهر التشغيل التجريبي الفرق: التشغيل العادي يحمل خوادم المجموعة في وسيط، أما Remote Control فلا:

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## لماذا يعمل بهذه الطريقة

**لا يقبل Remote Control الخيار `--mcp-config`.** في التشغيل العادي يسلّم ccam خوادم المجموعة إلى Claude Code بصيغة `--mcp-config=<path>`، ولا يكتب في ملفات Claude Code أبدًا. لكن `claude remote-control` يرفض هذا الخيار قبل اسم أمره ولا يقبله بعده، لذا كان `ccam work rc` قبل ccam 0.6.0 يفشل مع كل حساب يشارك خوادم MCP. والآن لا يضيف ccam هذا الخيار.

**لا تقرأ جلساته الخوادم إلا من `.claude.json`.** لا ترث الجلسات التي يبدؤها Remote Control خيارات سطر الأوامر، والمكان الوحيد الذي تجد فيه خوادم MCP على مستوى المستخدم هو ملف الحساب `.claude.json`. ويحفظ هذا الملف أيضًا تفاصيل تسجيل دخول الحساب وحالة كل مجلد، فلا يستطيع ccam ربطه بنسخة مشتركة كما يفعل مع `settings.json`. لذا لا سبيل إلى إعطاء الجلسات القائمة المشتركة إلا بنسخ الخوادم إليه.

**يسأل ccam قبل أن يكتب.** مع الاستراتيجية الافتراضية flag لا يمس ccam الملف `.claude.json` عند التشغيل. وRemote Control هو التشغيل الوحيد الذي يضطر فيه إلى الكتابة هناك، لذا يسأل أولًا، ويحتفظ بنسخة احتياطية، ولا يمس إلا `mcpServers`. (وخارج التشغيل، يكتب هناك أيضًا ترك مشاركة MCP أو الانضمام إليها و`ccam mcp import`، كما تذكر خططها.)

**لا يكتب والحساب قيد التشغيل.** يعيد Claude Code كتابة `.claude.json` أثناء الجلسة، فيضيع أي تغيير يأتي من الخارج أو يُكتب فوقه. لهذا يتخطى ccam النسخ إذا كانت أي جلسة للحساب تعمل، بما في ذلك خادم Remote Control آخر وClaude Code الذي بدأ دون ccam.

**يسأل مرة واحدة لكل تغيير.** بعد النسخ يحفظ `sync-stamp` وقت تعديل ملف المجموعة `mcp.json`، ولا يعود ccam إلى السؤال إلا إذا تغيّر ذلك الملف، بعد `ccam mcp add` مثلًا، أو إذا اختفى خادم منسوخ من `.claude.json`. وإذا أجبت بـ `N` فلا نسخة بعد، فيسألك عند كل تشغيل لـ Remote Control.

**يُبقي `ccam mcp` النسخ محدّثة.** إذا تعارضت الأسماء غلب المدخل الذي في `.claude.json` على `--mcp-config`، فتحجب النسخة القديمة التعريف الأحدث حتى في التشغيل العادي. لذلك تحدّث `ccam mcp add` و`add-json` و`remove` و`import`، ومعها `ccam migrate`، نسخ كل حساب لا يعمل، وتخبرك حين تتغير نسخة:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**دون طرفية يكون الجواب لا.** كثيرًا ما يعمل Remote Control من سكربت أو خدمة أو `nohup`، حيث لا أحد يجيب. فيبدأ ccam حينها دون الخوادم بدلًا من الانتظار.

## المشكلات وحلولها

### خوادم MCP المشتركة غائبة عن جلسات Remote Control

إما أنك أجبت بـ `N`، أو لم تكن هناك طرفية، أو كان الحساب قيد التشغيل. أوقف Remote Control، وأغلق جلسات الحساب الأخرى، ثم شغّل `ccam work rc` من جديد في طرفية وأجب بـ `y`. ولكي لا تُسأل بعد ذلك، اضبط `mcp_strategy = "sync"` في `~/.config/ccam/config.toml`. ولا تتغير خوادم الجلسة ما دامت تعمل، فابدأ جلسة جديدة بعد النسخ.

### «Account work is running, so its .claude.json is left alone»

لا تزال جلسة للحساب `work` مفتوحة: `ccam work` عادي، أو أمر مختصر، أو خادم Remote Control آخر. اخرج منها ثم شغّل `ccam work rc` من جديد. ولا تُحتسب الجلسات التي يشغّلها حساب آخر.

### يسأل ccam في كل مرة

لم تنسخ الخوادم بعد. أجب بـ `y` مرة واحدة، أو اضبط `mcp_strategy = "sync"`. وإذا كنت لا تريد الخوادم في Remote Control أبدًا، فأوقف مشاركة MCP مع الحساب دون الاحتفاظ بها: `ccam group leave default work --fresh`، أو اجعل MCP في مجموعة مستقلة لا ينتمي إليها الحساب. أما `ccam group leave` وحده فينسخ خوادم المجموعة إلى ملف الحساب `.claude.json`، فتتوفر لـ Remote Control.

### يفشل `ccam work rc` فورًا بخطأ عن `--mcp-config`

نسختك من ccam أقدم من 0.6.0 وتمرر `--mcp-config` إلى Remote Control. شغّل `ccam update`. أما مع إصدار حديث من ccam، فالخطأ نفسه يعني أن خيارًا مجهولًا له قيمة جاء قبل `rc`، فظن ccam أن القيمة هي الأمر؛ ضع `rc` مباشرة بعد اسم الحساب.

### التغيير الذي أجريته بـ `ccam mcp` لا يصل إلى Remote Control

لا يحدّث `ccam mcp add` و`remove` النسخ إلا في الحسابات التي لا تعمل، ويخبرانك بذلك: `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` أوقف Remote Control ثم شغّله من جديد، فيرى ccam أن `mcp.json` تغيّر ويسألك مرة أخرى.

### يُستخدم خادمي الخاص بدلًا من خادم المجموعة

إذا كان للحساب خادم خاص يحمل اسم أحد خوادم المجموعة، تركه النسخ في مكانه وأخبرك بذلك: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`. ولتستخدم خادم المجموعة، أزِل خادم الحساب (`claude mcp remove -s user <name>`)؛ ولتعطي نسختك لكل الحسابات، انقلها إلى المجموعة بـ `ccam mcp import work <server> --force`. والنسخ الاحتياطية من `.claude.json` موجودة في `~/.local/state/ccam/mcp/work/backups/`، الذي يحتفظ بأحدث خمس منها.

### أريد إزالة الخوادم المنسوخة

يزيل `ccam mcp remove <server>` الخادم من المجموعة ومن كل نسخة. وللعودة إلى الحالة التي سبقت النسخ، استعد أحدث نسخة احتياطية من `~/.local/state/ccam/mcp/work/backups/` في وقت لا تعمل فيه أي جلسة للحساب.

### يسأل Remote Control هل تثق بالمجلد، أو يخرج حين لا توجد طرفية

تُحفظ الثقة بالمجلدات لكل حساب على حدة في `.claude.json`، فالمجلد الذي وثقت به بالحساب `personal` جديد على `work`. شغّل `ccam work` مرة في ذلك المجلد واقبل، ثم ابدأ Remote Control هناك.

### «You must be logged in with a Claude account that has a subscription»

يحتاج Remote Control إلى تسجيل دخول باشتراك Claude. تحقّق من البريد الإلكتروني للحساب في `ccam list`، وسجّل الدخول من جديد بـ `ccam login work` إن لزم.

### لا تظهر الجلسة على الهاتف

تطبيق Claude أو claude.ai/code مسجّل الدخول بحساب Claude مختلف. قارنه بالبريد الإلكتروني الذي يعرضه `ccam list` للحساب `work`.

### ينبّه ccam إلى أن جلسة Claude Code أخرى تتشارك سجل المحادثات في هذا المجلد

يعمل في المجلد نفسه حساب آخر من مجموعة السجل نفسها. وإذا تابعت جلستان المحادثة نفسها من الحسابين، فقد يختلط السجل. لا تُجب بـ `y` إلا إذا كانت الجلستان ستعملان على محادثات مختلفة، أو ابدأ Remote Control في مجلد آخر.

## صفحات ذات صلة

- [التبديل بين الحسابات](/features/launch)
- [خوادم MCP المشتركة](/features/mcp)
- [المشاركة بين الحسابات](/features/share)
- [إضافة الحسابات](/features/accounts)
