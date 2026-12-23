---
title: "التبديل بين الحسابات"
description: "شغّل Claude Code بأي حساب عبر ccam <name> أو رقم الحساب أو أمر مختصر مثل ccwork أو لوحة التحكم، وتصل الوسائط إلى claude دون تغيير."
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

تبدّل الحساب بأن تشغّل Claude Code بالحساب الذي تريده: `ccam work`، أو `ccam 2`، أو أمر مختصر مثل `ccwork`، أو لوحة التحكم. ويصل كل ما يأتي بعد الاسم إلى `claude` دون تغيير، فاستخدمه حيثما كنت ستكتب `claude`: في الطرفية، أو في سكربت، أو مع إدخال يصله عبر أنبوب. وتبقى الجلسة على حسابها حتى تنتهي؛ ولنقل محادثة إلى حساب آخر، راجع [المتابعة عند بلوغ الحد](/features/next).

## طريقة الاستخدام

### تشغيل حساب

```sh
ccam work
ccam 2
ccam run work
```

يشغّل `ccam work` برنامج Claude Code بالحساب `work`، ويشغّل `ccam 2` الحساب الذي رقمه 2 في `ccam list`. و`ccam run work` هو الصيغة الطويلة لـ `ccam work`، أما `ccam run` دون اسم فيشغّل حساب المجلد أو الحساب الافتراضي ([انظر أدناه](#without-an-account-name)). ولا يجوز أن يكون اسم الحساب اسمَ أمر من أوامر ccam، مثل `add` أو `list` أو `run` أو `usage`، فلا يلتبس `ccam <word>` أبدًا.

### تمرير الوسائط إلى Claude Code

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

لا يقرأ ccam الوسائط التي تأتي بعد اسم الحساب، بل يمرّرها إلى `claude` بالترتيب نفسه. فيشغّل `ccam work --resume` الأمر `claude --resume` بالحساب `work`، ويعرض `ccam work --help` مساعدة Claude Code. ووضع `--` بعد الاسم اختياري. ويتصرف الإدخال القياسي ورمز الخروج والإشارات كما لو شغّلت `claude` مباشرة، فتستطيع أن تمرّر إليه إدخالًا عبر أنبوب وأن تشغّله من السكربتات.

ولا يقرأ ccam خياراته هو إلا قبل اسم الحساب، وهي: `--dry-run` و`--fallback` (انظر أدناه)، و`--no-auto-switch` الذي [يبقي الجلسة على حسابها](/features/auto-switch#keep-one-session-on-its-account) حين يكون `auto_switch` مفعّلًا، و`-v` أو `--version` إذا جاء وسيطًا أول، فيطبع `ccam <version>`، و`-h` أو `--help` الذي يعرض مساعدة ccam كما يعرضها `ccam --help` أو `ccam run --help`. أما بعد الاسم فكل وسيط يخص Claude Code، ومن ذلك `--dry-run` و`--help`.

### الأوامر المختصرة

الأمر المختصر أمر مستقل لحساب واحد، مثل `ccwork` للحساب `work`. ويعرض عليك `ccam add` إنشاءه، ويضيفه `ccam shortcut` لاحقًا:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

بعد ذلك يفعل `ccwork --resume` ما يفعله `ccam work --resume`. وتشرح صفحة [الأوامر المختصرة](/features/shortcuts) إعادة التسمية والإزالة وما يخص Windows.

### لوحة التحكم

يفتح `ccam` دون وسائط [لوحة التحكم](/features/dashboard) إذا كان الإدخال القياسي والمخرج القياسي متصلين بطرفية، وإلا طبع `ccam list`. انتقل إلى حساب (بالأسهم، أو بكتابة رقمه) واضغط `Enter` لتشغيله؛ ويشغّل `n` الحساب صاحب أكبر هامش، ويعرض `o` الخيارات `--continue` أو `--resume` أو وسائط أخرى. وتُغلق لوحة التحكم قبل أن يبدأ Claude Code، فتعود الطرفية إلى حالتها أولًا.

### دون اسم حساب

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

إذا بدأ الوسيط الأول بـ `-` ولم يكن من خيارات ccam نفسه، يختار ccam الحساب نيابة عنك ويمرّر كل الوسائط إلى Claude Code. فيستخدم الحساب المعيّن للمجلد الحالي بالأمر [`ccam folder`](/features/folder)، وإلا فالحساب الافتراضي: الذي عيّنته بالأمر `ccam use`، أو الحساب صاحب أصغر رقم إن لم تعيّن حسابًا ([التفاصيل](/docs/account-selection#starting-without-an-account-name)).

ويجعل `ccam use work` الحساب `work` افتراضيًا. أما `ccam folder work ~/code/company` فيجعل `work` حسابَ ذلك المجلد وكل المجلدات التي تحته، أيًّا كان الحساب الافتراضي.

### معاينة التشغيل

```sh
ccam --dry-run work -p "fix the tests"
```

يطبع `--dry-run` الأمر الذي كان ccam سيشغّله، ثم يخرج دون أن يبدأ Claude Code. ويعمل بالصيغ `ccam --dry-run work` و`ccam run --dry-run work` و`ccam --dry-run` (لحساب المجلد أو الحساب الافتراضي)، ويجوز أن يأتي `--dry-run` و`--fallback` بأي ترتيب.

ويطبع التشغيل التجريبي سطرًا واحدًا تستطيع لصقه في الصدفة، أو في PowerShell على Windows. ويبدأ السطر بما يغيّره التشغيل في البيئة: دائمًا `CLAUDE_CONFIG_DIR` و`CCAM_PROFILE`، و`env -u <name>` لكل متغير يُسقطه (مثل `CCAM_RELAY` إن كان موروثًا)، وفي [حسابات مفاتيح API](/features/api) نقطة النهاية والنموذج ومصدر المفتاح (`ANTHROPIC_API_KEY="$WORK_KEY"`)، لا المفتاح نفسه أبدًا:

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

ويعيد سطر PowerShell المتغيرات إلى ما كانت عليه بعد انتهائه، كما يفعل `VAR=x cmd` في الصدفة، ويسلّم Claude Code سطر أوامره عبر `Start-Process`، فيشغّله Windows PowerShell 5.1 وPowerShell 7 بالطريقة نفسها. وإذا ضبط التشغيل متغيرًا على قيمة فارغة، يأتي تحته سطر `#` ينبّه إلى أن إصدارات PowerShell السابقة لـ 7.5 تحذف مثل هذا المتغير بدلًا من أن تضبطه على قيمة فارغة. وإذا كان `claude.cmd` مثبّتًا عبر npm، يشغّل السطر أمر `cmd.exe` الذي سيستخدمه التشغيل ([انظر أدناه](#safety-and-edge-cases))، والوسيط الذي سيرفضه التشغيل هناك يُفشل التشغيل التجريبي أيضًا.

### إعادة التشغيل عند بلوغ الحد

```sh
ccam --fallback work -p "fix the tests"
```

الخيار `--fallback` مخصص لتشغيلات `-p` و`--print`. فإذا بلغ الحساب حد الاستخدام، يشغّل ccam الأمر نفسه مرة أخرى بالحساب المسجَّل دخوله صاحب أكبر هامش، ولا يمرّر إلا مخرجات التشغيل الذي اكتمل ([كيف يقرر](/features/next#run-again-at-the-limit)). ودون `-p` يتوقف ccam ويحيلك إلى `ccam next --auto --continue`.

## كيف يعمل

يضيف التشغيل نحو 4 ms قبل أن يبدأ Claude Code. فيقرأ ccam الملف `~/.config/ccam/config.toml`، ويجد الحساب، ويفحص الروابط بين مجلد الحساب ومجموعاته، ويضيف خوادم MCP التابعة للمجموعة، ويدوّن الجلسة، ثم يستبدل نفسه بـ `claude` بعد أن يضبط `CLAUDE_CONFIG_DIR` على مجلد الحساب و`CCAM_PROFILE` على اسمه. ولا يبقى شيء من ccam قيد التشغيل، إلا إذا فعّلت `relay` أو [`auto_switch`](/features/auto-switch). وتشرح صفحة [كيف يعمل ccam](/docs/how-it-works#starting-claude-code) كل خطوة بالتفصيل.

### Remote Control

يشغّل `ccam work rc` (أو `ccam work remote-control`) ميزة Remote Control في Claude Code بالحساب `work`. ولا تقرأ جلسات Remote Control خوادم MCP إلا من ملف `.claude.json` في الحساب، لذلك إذا كان الحساب يشارك خوادم MCP، يعرض عليك ccam أن ينسخها إلى ذلك الملف أولًا ([استخدام Remote Control مع ccam](/guides/remote-control)).

## الأمان والحالات الخاصة

- إذا كان أحد المتغيرات `CLAUDE_CODE_OAUTH_TOKEN` أو `ANTHROPIC_API_KEY` أو `ANTHROPIC_AUTH_TOKEN` معيّنًا في الصدفة، فقد يستخدم Claude Code ذلك المفتاح أو الرمز بدلًا من تسجيل دخول الحساب نفسه، لذلك يحذّرك ccam على الخطأ القياسي قبل أن يبدأ (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`). ويكتفي بقراءة هذه المتغيرات، أما [حساب مفتاح API](/features/api) فيمسحها.
- إذا كان الاسم أو الرقم غير معروف، يتوقف ccam بالرسالة `no account "<name>"` ويحيلك إلى `ccam list`. وإن لم يكن لديك أي حساب، يطلب منك أن تضيف واحدًا بالأمر `ccam add <name>`.
- إذا صار مسار مشترك ملفًا عاديًا أو أصبح يشير إلى مكان خاطئ، يتوقف ccam بالرسالة `stopped because of share link problems:`، ويسرد المشكلات، ويطلب منك تشغيل `ccam doctor --fix`. فهو لا ينقل أي بيانات في مسار التشغيل.
- إذا كانت في المجلد نفسه جلسة Claude Code أخرى تعمل وتتشارك سجل المحادثات مع هذا الحساب (المجموعة نفسها)، يحذّرك ccam من أن السجل قد يختلط ويسألك `Run anyway? [y/N]`. ويُطابَق المجلد بعد حل الروابط الرمزية. ودون طرفية (والإدخال القياسي القادم من `/dev/null` لا يُعد طرفية)، أو عند التشغيل من مهمة في الخلفية، يعرض التحذير ويتابع. أما تشغيل `-p` الجديد فيبدأ محادثة خاصة به ولا يصله تحذير، ولا تُفحص أصلًا `--version` و`--help` والأوامر الفرعية التي لا تفتح محادثة، مثل `mcp` أو `auth` أو `plugin`.
- يتخطى `--dry-run` مزامنة MCP، وإشعار الخادم الجديد، وملاحظة `mcp list`، وفحص السجل، وعلامة الجلسة، وعنوان الطرفية، ووقت آخر استخدام، ولا يستدعي exec. لكنه يظل يفحص روابط المشاركة، وينشئ الرابط الناقص كما يفعل التشغيل العادي.
- إذا شغّلت `ccam work rc` والحساب `work` يعمل بالفعل، يترك ccam ملف `.claude.json` دون تغيير، ويخبرك بذلك، ويبدأ Remote Control دون خوادم المجموعة؛ فشغّله مرة أخرى بعد انتهاء الجلسة لتُنسخ الخوادم. ومع `--dry-run` يطبع الرسالة لكنه لا يسأل ولا ينسخ.
- إذا ضبطت `mcp_strategy = "sync"` وفشلت المزامنة، يطبع ccam `ccam: MCP sync failed (launching anyway): …` ويبدأ Claude Code بالخوادم التي كانت لديه.
- على Windows، يعمل `claude.cmd` الذي ثبّته npm داخل `cmd.exe`، ويوضع مساره الكامل وكل وسيط بين علامتي اقتباس، كي لا يقرأ `cmd.exe` أيًّا منها على أنه جزء من صياغته (`&` و`%PATH%`). والوسيط الذي فيه فاصل أسطر لا يمكن تمريره بهذه الطريقة فيُرفض، مع نصيحة بتثبيت إصدار Claude Code الأصلي.

## صفحات ذات صلة

- [الأوامر المختصرة](/features/shortcuts)
- [الحسابات حسب المجلد](/features/folder)
- [لوحة التحكم](/features/dashboard)
- [كيف يعمل ccam](/docs/how-it-works)
- [استخدام Remote Control مع ccam](/guides/remote-control)
- [مرجع الأوامر](/docs/commands)
