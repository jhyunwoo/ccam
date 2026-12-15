---
title: "نسخ إعداد موجود"
description: "انسخ من مجلد ~/.claude الموجود إعداداته وملف CLAUDE.md والإضافات وخوادم MCP إلى مجموعة في ccam باستخدام ccam migrate."
updated: 2026-12-15
order: 12
translation: machine
sourceHash: "0f97e5a6c58b"
---

إذا كنت قد استخدمت Claude Code قبل ccam، فإعدادك موجود في `~/.claude` و`~/.claude.json`. وينسخه `ccam migrate` إلى مجموعة مشاركة، فيبدأ كل حساب يشارك تلك العناصر عبر المجموعة بالإعداد الذي لديك بالفعل. ويكتفي ccam بقراءة مجلد المصدر، فيواصل `claude` العادي العمل كما كان. شغّله مرة واحدة بعد أول `ccam add`؛ وإذا كانت في `~/.claude.json` خوادم MCP، يذكرها أول `ccam add` في تلميحه.

وبعد ذلك تراقب [لوحة التحكم](/features/dashboard#copying-what-claude-gained) المجلد `~/.claude` بنفسها: فعندما تثبّت أداة مهارة أو مكوّنًا إضافيًا أو خادم MCP فيه، تعرض نسخ الجديد إلى كل حساب. ويبقى `ccam migrate` الطريقة التي تنسخ بها يدويًا، عنصرًا عنصرًا أو إلى مجموعة تسمّيها.

## طريقة الاستخدام

### النسخ باستخدام قائمة الاختيار

```sh
ccam migrate
```

ينسخ `ccam migrate` من `~/.claude` إلى المجموعة `default`. وإذا شغّلته في طرفية دون خيارات العناصر ودون `--yes`، يعرض ccam أولًا قائمة اختيار:

```console
 Copy into group default

 From /home/me/.claude
 Choose what to copy (Space to toggle)
 ❯ [✔] MCP servers
   [✔] settings.json
   [✔] global CLAUDE.md
   [✔] skills, agents, commands, plugins
   [ ] conversation history

 space to toggle · enter to show the plan · esc to cancel
```

يبدّل مفتاح المسافة (أو `x`) حالة العنصر الذي تحت المؤشر، وتتنقل بين العناصر بمفاتيح الأسهم أو `j`/`k`، ويعرض Enter الخطة، أما Esc أو `q` أو Ctrl+C فيطبع `Cancelled.`. وتحمل العناصر التي ليس لها شيء في المصدر العلامة `not found`. وإذا ألغيت تحديد كل شيء، يطبع ccam `Nothing selected.` ويتوقف.

ثم يطبع ccam الخطة ويسألك قبل أن ينسخ:

```console
$ ccam migrate --yes
Copy from /home/me/.claude into group default (/home/me/.local/share/ccam/groups/default):
  mcp         ~/.claude.json  new: fs, linear
              sign-ins        not copied (a sign-in works for one account only); sign in with /mcp: linear in personal, work
  settings    settings.json   new: 61 B
              not found, skipped: keybindings.json
  memory      CLAUDE.md       new: 11 B
  extensions  agents/         add 1 file the group lacks (6 B)
              skills/         add 1 file the group lacks (13 B)
              not found, skipped: commands/, plugins/, output-styles/, rules/
  Conversation history (projects/, history.jsonl) is not included; add --history to copy it.
✓ Copied into group default: 2 MCP servers, settings.json, CLAUDE.md, agents/, skills/
MCP sign-ins are not copied (a sign-in works for one account only). Sign in with /mcp to linear in personal, work.
Group default: personal, work
```

لا تؤثر المجموعة إلا في حساباتها، ولا تمس من العناصر إلا ما تشاركه، لذا يسرد الملخص حسابات المجموعة. وإذا كانت المجموعة لا تشارك أحد العناصر المنسوخة، أو كانت بعض الحسابات خارجها، يطبع ccam الأمرين `ccam group set <group> --add <items>` و`ccam group join <group> <accounts>` اللذين يغيّران ذلك.

### معاينة الخطة

```sh
ccam --dry-run migrate
```

يطبع `--dry-run` الخطة ويتوقف قبل أي سؤال أو نسخ. وتظل قائمة الاختيار تظهر، فتستطيع معاينة اختيار معيّن.

### اختيار العناصر دون قائمة الاختيار

```sh
ccam migrate --settings --mcp
ccam migrate --history --yes
```

لا تنسخ خيارات العناصر إلا ما تذكره من عناصر، ولا يعرض ccam معها قائمة الاختيار:

- `--settings`: `settings.json`؛
- `--memory`: ملف `CLAUDE.md` العام؛
- `--extensions`: `agents/` و`commands/` و`skills/` و`plugins/` و`output-styles/` و`rules/`؛
- `--mcp`: خوادم MCP على مستوى المستخدم (`mcpServers` في `.claude.json`)؛
- `--history`: سجل المحادثات (`projects/` و`history.jsonl`).

وينسخ `-y` أو `--yes` دون أن يسأل، ويحتفظ بنسخة المجموعة عند أي تعارض. وإذا لم تذكر خيارات عناصر ولم يعرض ccam قائمة الاختيار، لعدم وجود طرفية أو لأنك أعطيت `--yes`، ينسخ كل شيء ما عدا سجل المحادثات، الذي يُستبعد افتراضيًا لأن `projects/` قد يكون كبيرًا.

### النسخ من مجلد آخر أو إلى مجموعة أخرى

```sh
ccam migrate ~/.claude-work --group work
```

يحدد وسيط المجلد مجلد Claude Code الذي تنسخ منه، ودونه يستخدم ccam `~/.claude`. ويحدد `-g` أو `--group` المجموعة التي تنسخ إليها، ودونه تكون `default`. وتُرفض الأسماء `on` و`off` و`local` و`none` برسالة مثل `"off" cannot be a group name`.

## كيف يعمل

يبني ccam خطة كاملة قبل أن ينسخ أي شيء: يختار العناصر، ويقرأ المصدر والمجموعة، ويخطط لكل مسار. ولا يُكتب شيء حتى تؤكد.

1. **إيجاد المصدر.** يرفض ccam المسار غير الموجود، أو الذي ليس مجلدًا، أو الذي لا يحوي أي مدخل معروف من مدخلات Claude Code. وإذا كان النسخ لخوادم MCP وحدها، فلا بأس بأن يكون `~/.claude` فارغًا أو غير موجود ما دامت في `~/.claude.json` خوادم. ويجد ccam ملف `.claude.json` الذي يخص المجلد: داخله، أو بجانبه (`~/.claude.json`) إذا كان المصدر `~/.claude` وليس في داخله ملف كهذا، فهناك يحفظه Claude Code حين لا يكون `CLAUDE_CONFIG_DIR` معيّنًا.
2. **ربط العناصر بالمسارات.** يأتي كل مسار من قائمة السماح نفسها التي تستخدمها المجموعات. وتُقرأ خوادم MCP من `.claude.json` بالبحث عن ذلك المفتاح وحده بدلًا من تحليل الملف كاملًا.
3. **النسخ دون النقل أبدًا.** تذهب الملفات إلى `~/.local/share/ccam/groups/<group>/` عبر ملف مؤقت بجانب الهدف تُعاد تسميته بعد ذلك، فلا يترك النسخ المقاطَع ملفًا ناقصًا أبدًا. وتذهب خوادم MCP إلى ملف المجموعة `mcp.json` تحت قفله: فيبقى الخادم الذي تضيفه عملية ccam أخرى في هذه الأثناء، وتُحدَّث بعد ذلك النسخ التي أُنشئت لأجل [Remote Control](/guides/remote-control).

يربط كل عنصر مسارًا واحدًا في المصدر بمسار واحد في المجموعة:

<!-- motion:migrate-items -->

صفّا السجل مرسومان بخط متقطع لأنهما لا يُنسخان إلا مع `--history`. أما `.credentials.json` و`.claude.json` فمدرجان في قائمة ccam للملفات التي لا تُشارَك أبدًا، فلا يصلان إلى المجموعة: يتوقف ccam بخطأ داخلي إذا ظهر أحدهما بين المسارات يومًا، ويتخطاهما ccam باسميهما وهو يمر على المجلد.

ويعطي ccam كل مسار حالة، وهي ما يصفه كل سطر في الخطة:

<!-- motion:migrate-states -->

- **Missing** (مفقود): غير موجود في المصدر، أو ملف في مكان يُتوقع فيه مجلد. ويُذكر مرة واحدة لكل عنصر بالصيغة `not found, skipped`.
- **Linked** (مربوط): مسار المصدر يؤدي بالفعل إلى نسخة المجموعة، كأن يكون المصدر مجلد حساب في ccam.
- **Same** (مطابق): في المجموعة محتوى مطابق بالفعل.
- **New** (جديد): لا تملكه المجموعة، فيُنسخ كاملًا.
- **Merge** (دمج): مجلد موجود في الجهتين. لا يضيف ccam إلا الملفات التي تنقص المجموعة؛ أما الملفات المختلفة فتبقى كما هي في المجموعة، وتقول الخطة `group copies kept`. وفي `plugins/` يُدمج السجلّان `installed_plugins.json` و`known_marketplaces.json`، وتُعاد كتابة المسارات المطلقة للمكوّنات الإضافية لتشير إلى مجلد المجموعة.
- **Conflict** (تعارض): ملف موجود في الجهتين بمحتوى مختلف. وتختار لكل ملف: `keep group` أو `use mine`، ويُضاف إليهما `merge JSON` لملفات `.json` (دمج عميق تفوز فيه قيمة المجموعة عند التعارض) أو `merge by line` للملف `history.jsonl`. وخادم MCP الذي يختلف تعريفه تعارضٌ أيضًا، وخياراه `keep group` أو `use mine`. والخيار الأول في القائمة هو الافتراضي حين تضغط Enter؛ ويحتفظ `--yes` دائمًا بنسخة المجموعة.

وقائمة الاختيار من النوع نفسه الذي يستخدمه `ccam add`، ويعلّم ccam العناصر المفقودة بفحص المسارات وقائمة خوادم MCP.

### تسجيلات الدخول إلى خوادم MCP

تحفظ خوادم MCP التي تسجّل الدخول عبر OAuth رموزها في ملف تسجيل الدخول، `.credentials.json` تحت `mcpOAuth`، لا في قائمة الخوادم، ولا ينسخها ccam. فتسجيل الدخول المنسوخ يحمل رمز التحديث نفسه الذي يحمله الأصل، ويبدّل الخادم هذا الرمز عند أول تجديد، فيُخرَج من تسجيل الدخول إلى ذلك الخادم كل حامل آخر له، بما في ذلك المصدر `~/.claude`. لذلك يسرد سطر `sign-ins` في الخطة، لكل خادم منسوخ سجّل المصدر الدخول إليه، حسابات المجموعة التي يجب أن تسجّل الدخول بنفسها باستخدام `/mcp`، ويكرر الملخص ذلك. والمدخل الذي ليس فيه رمز لا يُعد تسجيل دخول ولا يُذكر، ولا يُذكر كذلك الحساب الذي له تسجيل دخول خاص به بالفعل، ولا الخادم الذي تحتفظ المجموعة بتعريفه. ولا يُكتب أي ملف تسجيل دخول.

## الأمان والحالات الخاصة

- يكتفي ccam بقراءة المصدر: فلا يُنقل أي ملف فيه ولا يُربط ولا يُغيَّر، ولا يُكتب تسجيل دخول المصدر أبدًا، حتى على macOS حيث قد يُقرأ من سلسلة المفاتيح.
- قبل أن يُستبدل ملف في المجموعة، بالخيار `use mine` أو بدمج أو بإضافة خوادم MCP جديدة إلى ملف `mcp.json` موجود، تُحفظ نسخة المجموعة في `<group>/.ccam-backup/<time>/`. واسم المجلد فريد في كل تشغيل، فلا يكتب أي من تشغيلين في الثانية نفسها فوق النسخ الاحتياطية للآخر. ويطبع الملخص المسار.
- مع `--yes` تحتفظ كل التعارضات بنسخة المجموعة، ويخبرك ccam كيف تختار بنفسك: شغّل الأمر نفسه دون `--yes`.
- إذا لم يكن هناك ما يتغير، يطبع ccam `Nothing to copy.`؛ وإذا احتفظت كل التعارضات بنسخة المجموعة، يطبع `Nothing to copy: the group keeps its own copies.`
- إذا فشل النسخ في منتصفه، يتوقف ccam بالرسالة `The source folder was not changed. Group files replaced so far are saved in` متبوعة بمجلد النسخة الاحتياطية. وإذا شغّلته مرة أخرى، نسخ الملفات التي لم يكتمل نسخها.
- إذا كانت عدة مجموعات تشارك MCP، تأتي الأوامر التي يقترحها `ccam doctor` و`ccam ext` و`ccam mcp list` بالصيغة `ccam migrate --mcp --group <a|b>`.
- إذا كان المصدر غير موجود، ينتهي الأمر بالرسالة `no Claude Code folder at <path>. Give the folder to copy from: ccam migrate <folder>`.

## صفحات ذات صلة

- [المشاركة بين الحسابات](/features/share)
- [الفحص والإصلاح](/features/doctor)
- [استخدام عدة حسابات Claude Code على حاسوب واحد](/guides/multiple-claude-code-accounts)
- [شرح CLAUDE_CONFIG_DIR](/guides/claude-config-dir)
