---
title: "الأوامر المختصرة"
description: "امنح الحساب أمرًا خاصًا به مثل ccwork باستخدام ccam shortcut، وأعد إنشاء الروابط في ~/.local/bin باستخدام ccam shims install."
updated: 2026-11-29
order: 8
translation: machine
sourceHash: "c0028a6ba8c7"
---

الأمر المختصر أمر تسمّيه بنفسك ويشغّل Claude Code بحساب واحد: فالأمر `ccwork --resume` يفعل ما يفعله `ccam work --resume`. وهو رابط إلى ccam في `~/.local/bin`، لذا يعمل في bash وzsh والسكربتات وفي أي شيء آخر يشغّل البرامج من `PATH`. والأوامر المختصرة اختيارية، فأنشئها للحسابات التي تشغّلها كثيرًا.

## طريقة الاستخدام

### إنشاء أمر مختصر

```sh
ccam shortcut work ccwork
ccam shortcut 2 ccside
ccam add side --shortcut ccside
```

ينشئ `ccam shortcut work ccwork` الأمر `ccwork` الذي يشغّل Claude Code بالحساب `work`، ويفعل `ccam shortcut 2 ccside` الشيء نفسه للحساب رقم 2. وعند إضافة حساب، ينشئ `--shortcut` أمره المختصر في الخطوة نفسها:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

للحساب أمر مختصر واحد على الأكثر، ويُحفظ في المفتاح `shortcut` داخل `~/.config/ccam/config.toml`. ويسأل معالج `ccam add` السؤال `Create a shortcut command for <name>? [y/N]` ثم `Shortcut name [cc<name>]:`. وخارج المعالج لا ينشئ `ccam add` أمرًا مختصرًا إلا مع `--shortcut`. ويعرض `ccam list` الأمر المختصر لكل حساب، أو `-` إن لم يكن له أمر.

قواعد الاسم، وتُفحص بهذا الترتيب:

- من 1 إلى 64 حرفًا من `a-z` و`0-9` و`.` و`-` و`_`، ويبدأ بحرف أو رقم؛
- ليس `ccam` ولا `claude` ولا أمرًا من أوامر ccam مثل `run` أو `usage`؛
- ليس أمرًا مختصرًا لحساب آخر؛
- ليس ملفًا موجودًا في `~/.local/bin`، ما لم يكن رابطًا أنشأه ccam (مثل الأمر المختصر لهذا الحساب نفسه)؛
- ليس اسم ملف تنفيذي آخر في `PATH` لديك.

ويُفحص `config.toml` بالقواعد نفسها عند تحميله. فإذا عدّلت أمرًا مختصرًا يدويًا فخالف النمط، أو صار `claude` أو `ccam`، أو استخدمه حسابان، يفشل كل أمر برسالة تذكر الحساب حتى تصلحه.

ومع `--dry-run` يتحقق `ccam shortcut` من الاسم ويطبع `Would set the shortcut of work to ccwork.` دون أن يحفظ أو يربط أي شيء.

### عرض الأمر المختصر وإعادة تسميته وإزالته

```sh
ccam shortcut work
ccam shortcut work ccw
ccam shortcut work --remove
```

إذا لم تذكر أمرًا، يعرض `ccam shortcut work` الأمر المختصر للحساب. وإذا أعطيته أمرًا جديدًا أعاد تسمية الأمر المختصر: يحذف ccam الرابط القديم وينشئ الجديد. ويحذف `--remove` الأمر المختصر ورابطه. ومع `--dry-run` تطبع الإزالة `Would remove ccwork, the shortcut of work.` ولا تغيّر شيئًا.

```console
$ ccam shortcut work ccw
✓ shortcut for work: ccw (was ccwork)
$ ccam shortcut work --remove
✓ ccw removed; work has no shortcut now
$ ccam shortcut work
work: none (add one with `ccam shortcut work ccwork`)
```

وإذا أعطيت أمرًا و`--remove` معًا، يتوقف ccam بالرسالة `give a command or --remove, not both`. وإذا عيّنت الاسم الذي يحمله الحساب بالفعل، يطبع `work: ccwork (unchanged)` ويعيد إنشاء رابطه إن كان مفقودًا.

### استخدام الأمر المختصر

```sh
ccwork -p "summarise" --output-format json
```

يمرّر الأمر المختصر كل الوسائط إلى Claude Code، كما يفعل `ccam <name>` بما يأتي بعد الاسم. ويشمل ذلك `--dry-run` و`--help`، فإن أردت معاينة التشغيل فاستخدم `ccam --dry-run work`.

### إعادة إنشاء الروابط

```sh
ccam shims install
```

ينشئ `ccam shims install` كل رابط مفقود لأمر مختصر، ويوجّه الروابط القديمة إلى ملف ccam التنفيذي الذي تشغّله به، بعد أن تنقل ccam مثلًا. والملف الذي يعترض أمرًا مختصرًا واحدًا لا يوقف الأوامر الأخرى. ولا يأخذ هذا الأمر أي وسائط، ويرفض `--dry-run` بالرسالة `` ccam: --dry-run is not supported by `ccam shims install`; nothing was changed ``.

## كيف يعمل

قبل أن يحفظ ccam اسم أمر مختصر، يفحصه في مجلد bin وفي كل مجلد آخر في `PATH`:

<!-- motion:shortcuts-check -->

يمر الاسم بالفحوص واحدًا تلو الآخر، وبجانب كل فحص اسم يرفضه: لا يطابق `Work` النمط، و`run` أمر من أوامر ccam، و`ccside` يخص حسابًا آخر، و`ccfile` ملف موجود في `~/.local/bin`، و`git` كان سيحجب `/usr/bin/git`. ولا يُحفظ ويُربط إلا الاسم الذي يجتاز كل الفحوص.

1. يطابق ccam الاسم مع `^[a-z0-9][a-z0-9._-]{0,63}$`، ثم يقارنه بأسماء أوامر ccam نفسه وبالأوامر المختصرة للحسابات الأخرى. وينظر في `~/.local/bin/<name>`، ويرفض في كل مجلد آخر في `PATH` أي ملف تنفيذي بهذا الاسم لا يكون رابطًا إلى ccam.
2. يحفظ ccam الملف `config.toml` عبر ملف مؤقت، ثم `fsync` و`rename`.
3. يحذف ccam رابط الأمر المختصر القديم، بشرط أن يكون رابطًا إلى ccam.
4. يمر ccam على كل الأوامر المختصرة المعرّفة بترتيب أسمائها، وينشئ كل رابط مفقود، وهو رابط رمزي إلى المسار الحقيقي لملف ccam التنفيذي. والملف الذي يعترض أمرًا مختصرًا واحدًا لا يوقف الأوامر الأخرى، وتذكر رسالة الخطأ كلًّا منها.

ويسجّل ccam كل رابط ينشئه، والملف التنفيذي الذي يشغّله كل رابط، في `~/.local/state/ccam/shortcuts.json`. ويُعد الرابط تابعًا لـ ccam إذا أشار إلى مسار ccam، أو إذا أدى الرابط ومسار ccam إلى الملف نفسه. أما الرابط المسجَّل الذي نُقل ملفه التنفيذي أو استُبدل منذ ذلك الحين (كأن نُقل ملف ccam التنفيذي إلى مجلد آخر، أو أُعيد تثبيته) فيُعد قديمًا، فيوجّهه ccam إلى ملف ccam التنفيذي الحالي. والرابط المسجَّل الذي يشير إلى نسخة أخرى مثبّتة من ccam يُترك كما هو. وتمر كل عملية إزالة وكل فحص قبل الكتابة فوق ملف بهذه الاختبارات، فلا يمس ccam الملفات التي لم ينشئها، مثل نسختك الخاصة من ccam أو رابط أنشأته بنفسك.

وحين تشغّل أمرًا مختصرًا، لا يحتاج ccam إلا إلى الاسم الذي كتبته:

<!-- motion:shortcuts-link -->

تجد الصدفة `ccwork` في `PATH`، وتتبع النواة الرابط فتشغّل ملف ccam التنفيذي، ويظل الاسم الذي شُغّل به (`argv[0]`) هو `ccwork`. وحين يُشغَّل ccam بأي اسم غير `ccam`، يحمّل `config.toml` مرة واحدة ويبحث عن الحساب الذي تساوي قيمة `shortcut` فيه ذلك الاسم. ثم يتبع الخطوات نفسها التي يتبعها [`ccam <name>`](/features/launch) والإعداد محمَّل بالفعل، ويمرّر وسائطك إلى `claude` دون أي تغيير.

لماذا رابط رمزي وليس اسمًا مستعارًا في الصدفة أو سكربتًا مغلِّفًا؟ لأن الرابط الرمزي يعمل في كل صدفة وفي السكربتات، ويتجنب تشغيل صدفة إضافية كانت ستكلّف نحو 1 إلى 2 ms، ويظل التشغيل يقرأ ملفًا واحدًا. ويقيس `scripts/perf-check.sh` الأمر المختصر باستخدام `hyperfine` مقابل الحد نفسه الذي يخضع له `ccam <name>`، وهو 10 ms (p95).

### على Windows

الأمر المختصر هنا هو الملف `ccwork.exe` في `%USERPROFILE%\.local\bin`، ويحذف ccam اللاحقة `.exe` (دون تمييز بين الأحرف الكبيرة والصغيرة) قبل البحث، لذا يشغّل كل من `ccwork` و`ccwork.exe` و`CCWORK.EXE` الحساب `work`. ويحاول ccam أولًا إنشاء رابط رمزي، وهو ما يسمح به Windows في وضع المطوّر (Developer Mode) أو لحساب مسؤول. ودون هذا الحق ينشئ رابطًا صلبًا (hard link)، أي اسمًا ثانيًا للملف `ccam.exe` نفسه لا يحتاج إلى أي صلاحية. ويُعد الرابط الصلب تابعًا لـ ccam إذا كان هو نفسه الملف `ccam.exe`.

والرابط الصلب يشغّل دائمًا الملف الذي أُنشئ منه، لذا حين يضع `ccam update` ملفًا جديدًا مكان `ccam.exe`، يجدّد كل أمر مختصر قائم على رابط صلب ويطبع `✓ shortcut ccwork renewed`. وإذا أعدت تشغيل `install.ps1` فعل الشيء نفسه عبر `ccam shims install` (`OK 2 shortcuts now run the new ccam`)، وكذلك يفعل `ccam shims install` و`ccam doctor --fix` مع أي أمر مختصر هو نسخة من إصدار أقدم من ccam. ويبحث فحص الاسم في مجلدات `PATH` الأخرى عن `<name>` مع كل لاحقة في `PATHEXT` (`.exe` و`.cmd` وغيرهما).

واكتب الأمر المختصر في صدفة (PowerShell أو cmd.exe أو Git Bash). أما الرابط الرمزي الذي يُفتح من مستكشف الملفات أو من نافذة «تشغيل» أو عبر `Start-Process` فيعمل بوصفه `ccam` العادي، فيفتح لوحة التحكم بدلًا من الحساب.

## الأمان والحالات الخاصة

- **رابط لا يخص أي حساب.** إذا كان في `~/.local/bin` رابط إلى ccam باسم لا يستخدمه أي حساب، بعد أن عدّلت `shortcut` في `config.toml` يدويًا مثلًا، فلا يلجأ ccam إلى الحساب الافتراضي، بل يتوقف بالرسالة `` ccam: ccold is not the shortcut of any account (see `ccam list`, `ccam shortcut`) ``. عيّن الاسم من جديد باستخدام `ccam shortcut`، أو احذف الرابط.
- **الملفات الموجودة.** لا يستبدل ccam أبدًا ملفًا لم ينشئه. فيبلّغ `ccam shims install` عن `<path> already exists and is not a ccam link, so it was left alone` ويواصل إنشاء الروابط الأخرى. وفي هذه الحالة يطبع `ccam add` و`ccam import` الرسالة `shortcut: ccwork (not created; see above)`.
- **نقل ملف ccam التنفيذي.** إذا نقلت ملف ccam التنفيذي، تشير الروابط التي أنشأها ccam إلى مسار لم يعد موجودًا. ويوجّهها `ccam shims install` (أو `ccam doctor --fix`) إلى ملف ccam التنفيذي الذي تشغّله به.
- **إعادة التسمية والإزالة.** يُبقي `ccam rename` اسم الأمر المختصر، ويظل الرابط يعمل لأنه يشير إلى ccam، وccam يبحث عن الاسم في `config.toml`. ويحذف `ccam remove` رابط الحساب. أما `ccam shortcut <account> <new>` فيحذف الرابط القديم قبل أن ينشئ الجديد.
- **PATH.** إذا أنشأ ccam رابطًا ولم يكن `~/.local/bin` ضمن `PATH` لديك، يطبع `Note: /home/me/.local/bin is not in PATH. Add it to ~/.bashrc or ~/.zshrc:` متبوعًا بسطر `export PATH=...` الذي تضيفه. أما على Windows فيطبع بدلًا من ذلك سطر PowerShell الذي يضيف المجلد إلى `PATH` على مستوى المستخدم.
- **الفحص لاحقًا.** يبلّغ `ccam doctor` عن `missing shortcuts in /home/me/.local/bin: ccwork`، وعن الأوامر المختصرة التي تشغّل إصدارًا أقدم من ccam، وينبّهك إذا لم يكن المجلد ضمن `PATH`. وينشئ `ccam doctor --fix` الروابط المفقودة ويجدّد القديمة، ولا يقول `→ fixed` إلا عن الروابط التي أنشأها. أما الأمر المختصر الذي يشغّل نسخة أخرى من ccam لا تزال مثبّتة فيعمل، لذا يذكره `ccam doctor` للعلم فقط؛ ويوجّهه `ccam doctor --fix` إلى ملف ccam التنفيذي الذي تشغّله به، ويعرضه `ccam add` و`ccam import` هكذا: ``shortcut: ccwork (runs another ccam, <path>; `ccam doctor --fix` points it at this one)``.

## صفحات ذات صلة

- [التبديل بين الحسابات](/features/launch)
- [إضافة الحسابات](/features/accounts)
- [مرجع الأوامر](/docs/commands#shortcuts)
- [تثبيت ccam](/docs/install)
