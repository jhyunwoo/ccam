---
title: "تثبيت ccam"
metaTitle: "تثبيت ccam على Linux وmacOS وWindows"
description: "ثبّت ccam على Linux أو macOS أو Windows بأمر واحد أو عبر Homebrew أو بحزمة .deb أو بالأمر go install، وحدّثه بالأمر ccam update. يجب تثبيت Claude Code أولًا."
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

يشغّل ccam برنامج Claude Code نيابةً عنك، لذا ثبّت [Claude Code](https://docs.claude.com/en/docs/claude-code/overview) أولًا، وتأكد من أن الأمر `claude --version` يعمل.

على Linux أو macOS، شغّل هذا الأمر في الطرفية:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

ينزّل السكربت الإصدار المناسب لنظامك، ويفحص مجموع التحقق SHA-256 له، ثم يضع `ccam` في `~/.local/bin`. وفي هذا المجلد نفسه ينشئ ccam لاحقًا الأوامر المختصرة التي تختارها، مثل `ccwork`. وإذا لم يكن المجلد ضمن `PATH` لديك، يطبع السكربت السطر الذي تضيفه إلى `~/.bashrc` أو `~/.zshrc`.

وعلى Windows، شغّل هذا الأمر في PowerShell:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

ينزّل السكربت الملف `ccam_windows_<arch>.zip`، ويفحص مجموع التحقق SHA-256 له، ثم يضع `ccam.exe` في `%USERPROFILE%\.local\bin`، وهو المجلد الذي يضع فيه مثبّت Claude Code الملف `claude.exe`. وإذا لم يكن هذا المجلد بعدُ ضمن `PATH` على مستوى المستخدم، يضيفه السكربت ويترك المدخلات الأخرى، مثل `%USERPROFILE%\bin`، على حالها. افتح طرفية جديدة بعد ذلك.

## الأنظمة المدعومة

- Linux على x86-64 وARM64: Ubuntu وDebian وFedora وArch وAlpine وغيرها من التوزيعات. الملف التنفيذي مبني بربط ثابت (static)، فلا يحتاج إلى أي تبعيات.
- macOS على معالجات Apple silicon وIntel.
- Windows 10 و11 على x86-64 وARM64، في PowerShell أو Windows Terminal أو Git Bash:
  - تعمل المجلدات المشتركة دون وضع المطوّر (Developer Mode).
  - أما الملفات المشتركة (`settings.json` و`CLAUDE.md` و`history.jsonl`) فتحتاج إلى وضع المطوّر (الإعدادات > النظام > للمطورين)، لأن Windows لا يسمح بإنشاء روابط إلى الملفات إلا في هذا الوضع أو لحساب مسؤول؛ راجع [المشاركة على Windows](/features/share#on-windows).
  - دون وضع المطوّر، ينشئ أول `ccam add` المجموعة `default` بخوادم MCP والإضافات فقط، ويخبرك كيف تضيف البقية بعد أن تفعّل وضع المطوّر.
- داخل WSL، يعمل ccam كما يعمل على أي نظام Linux آخر.

## طرق أخرى للتثبيت

**Homebrew.** على macOS وLinux:

```sh
brew install jhyunwoo/tap/ccam
```

تُنشأ الأوامر المختصرة مثل `ccwork` في `~/.local/bin` هنا أيضًا، لذا يجب أن يكون هذا المجلد ضمن `PATH` لديك. وتظل تعمل بعد `brew upgrade`.

**حزمة Debian وUbuntu.** نزّل `ccam_<version>_linux_amd64.deb` من [صفحة الإصدارات](https://github.com/jhyunwoo/ccam/releases) ثم ثبّتها:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

تثبّت الحزمة الملف `/usr/bin/ccam`.

**من الشيفرة المصدرية.** باستخدام Go 1.26 أو أحدث:

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

إذا ثبّتَّه من وسم إصدار (`@latest` أو `@vX.Y.Z`)، يحمل ccam رقم ذلك الإصدار، فيعمل معه `ccam update` واقتراح التحديث في لوحة التحكم. أما ما تبنيه من `@main`، أو من نسخة محلية فيها إيداعات (commits) بعد الوسم، فيحمل الإصدار `dev`، ويرفض `ccam update` تحديثه ما لم تمرّر `--version`.

**إصدار بعينه.** عيّن المتغير `CCAM_VERSION`:

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## الإكمال التلقائي في الصدفة

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

يشمل الإكمال التلقائي كل أوامر `ccam` وخياراته، ومنها أسماء الحسابات.

## المكوّن الإضافي لـ Claude Code

ثبّت المكوّن الإضافي لـ ccam لتستفيد من ccam إلى أقصى حد: فعليه يعتمد الإشعار وسجل الحد عند بلوغ حد الاستخدام، والأمر `/ccam:switch`، و[التبديل التلقائي](/features/auto-switch)، واستخدام Claude للأمر [`ccam agent`](/features/agent). ويعلّم المكوّن أيضًا Claude Code نفسه كيف يستخدم ccam: أن يعرف أي حساب لا يزال لديه هامش، وأن يشغّل عمّال `claude -p` متوازيين على حسابات مختلفة باستخدام `ccam pick`، وأن يشرح سبب غياب مهارة أو خادم MCP باستخدام `ccam ext`. ثبّته من داخل Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

ويضيف المكوّن:

- مهارة تقترح الأوامر التي تسجّل الدخول أو تنقل الملفات، لكنها لا تشغّلها أبدًا؛
- الأوامر `/ccam:usage` و`/ccam:ext` و`/ccam:switch`؛
- المهارة `/ccam:agent-driven-development` التي تشغّل مهام الخطة ومراجعاتها عبر [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts)، فيقع استخدام الخطة على حساباتك الأخرى (وإذا كان المكوّن مثبّتًا لديك، [فحدّثه](/docs/skills#3-update-or-remove))؛
- خطافين ([التفاصيل](/features/next#inside-claude-code)). يعرض الأول إشعارًا في الطرفية عندما تتوقف جلسة عند حد الاستخدام؛ وعلى Linux وmacOS، إذا كان [`auto_switch`](/features/auto-switch) مفعّلًا، ينقل ccam بعدها الجلسة إلى حساب آخر لديه هامش. ويتيح الثاني للأمر `/ccam:switch [account]` أن يسلّم المحادثة إلى حساب آخر.

تشغّل الخطافات الأمر `ccam`، لذا يجب أن يكون ضمن `PATH` الذي يراه Claude Code. ويكفي أن تثبّت المكوّن مرة واحدة: فكل الحسابات التي تتشارك الإضافات و`settings.json` عبر مجموعة، كما في المجموعة `default`، تحمّله. ويعرض `ccam ext` الحسابات التي تحمّله.

يشرح [المهارات والمكوّنات الإضافية](/docs/skills) كل مهارة وكل أمر: ما الذي يفعله، ومتى تستخدمه، وماذا تقول لـ Claude.

## لوحة الوكلاء

يضيف المكوّن الإضافي `ccam-agents` لوحة بجانب المحادثة تعرض من يعمل لصالح هذه الجلسة، في شجرة واحدة بترتيب بدء التشغيلات. السطر الأول هو الجلسة الرئيسية، ومعه حسابها بعد أن يسمّيه تشغيل [`ccam agent`](/features/agent#watching-agents)، والحالة `working` أو `idle`، وأعداد التشغيلات بحسب الحالة. وتحته تشغيلات `ccam agent` التي بدأتها هذه الجلسة، والوكلاء الفرعيون في Claude Code نفسه (أداة Agent)، ولكل منها حالته (مؤشر دوّار ما دام يعمل، ثم `✓` للمنتهي و`✗` للفاشل و`■` للمتوقف)، والحساب إذا كان وكيل ccam، ومدة تشغيله، ومهمته. والتشغيل الذي يتابع تشغيلًا آخر، بحساب آخر عند بلوغ حد الاستخدام أو عبر `--resume`، يظهر تحت التشغيل الذي يتابعه. ويظهر `↪` على التشغيل الذي تابع عند بلوغ الحد، ويكون عنوان متابعته `after limit` مع الحساب الجديد؛ ويُعلَّم الاستئناف بـ `↻`. وفي اللوحة العريضة يكون لكل صف أيضًا شريط زمني على محور مشترك. وإذا زاد عدد التشغيلات المنتهية على عدد الصفوف، تُطوى الأقدم منها في `… <n> earlier finished`. ويعرض سطر الحالة `ccam: <n> agent(s) running` ما دام أي تشغيل من النوعين يعمل. ثبّته من داخل Claude Code:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

يحتاج إلى إصدار من Claude Code يشغّل mods (جُرّب مع 2.1.336) وإلى `ccam` ضمن `PATH`؛ فإذا كان ccam أقدم، تعرض اللوحة `This needs a newer ccam: run ccam update.`، وإذا لم يكن `ccam` ضمن `PATH` تعرض `ccam was not found on the PATH.` وتُفتح اللوحة من تلقاء نفسها مرة واحدة، عند أول تشغيل من أي نوع في هذه الجلسة، وفقط إذا كان عرض الطرفية 144 عمودًا على الأقل. ويفتحها `/ccam-agents` بأي عرض. وهي تعرض تشغيلات هذه الجلسة وحدها: فلا يظهر وكلاء جلسة انتقلت إلى عملية أخرى، كما يحدث مع [`auto_switch`](/features/auto-switch) والترحيل، ولا يظهر أعضاء الفريق (teammates) ولا وكلاء سير العمل (workflow agents). ويبقى صف الوكيل الفرعي في Claude Code ما دامت عملية Claude Code قائمة، فيحتفظ به `/clear`، ويزول عند إعادة تشغيل Claude Code.

## التحقق من التثبيت

```sh
ccam version
ccam doctor
```

يتحقق `ccam doctor` من وجود Claude Code، ومن سلامة كل مجلد حساب وكل رابط وكل تسجيل دخول. ثم انتقل إلى [الإعداد الأولي](/docs/quick-start).

## التحديث

```sh
ccam update --check
ccam update
```

يكتفي `ccam update --check` بإخبارك هل صدر إصدار أحدث. أما `ccam update` فينزّل الإصدار المناسب لنظامك، ويطابق مجموع التحقق SHA-256 له مع ملف `checksums.txt` المرفق بالإصدار، ثم يستبدل الملف `ccam` في خطوة واحدة. وإذا لم يتطابق المجموع، لا يتغير شيء. والأوامر المختصرة مثل `ccwork` روابط إلى ccam، فتشغّل الإصدار الجديد فورًا.

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

وتبحث لوحة التحكم (`ccam` دون وسائط، في الطرفية) أيضًا عن إصدار جديد كلما فُتحت، وإذا وجدته عرضته عليك: اضغط `U` ثم أكّد. ولا يبحث أي أمر آخر عن تحديثات، ولا يحدّث ccam نفسه أبدًا دون أن يسألك. ولتثبيت إصدار بعينه، حتى لو كان أقدم، مرّر `--version`. ويعرض `ccam --dry-run update` ما سيُنزَّل وما سيُستبدَل دون أن يغيّر شيئًا.

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

وإذا شغّلت سكربت التثبيت مرة أخرى، حدّث أيضًا النسخة الموجودة في `~/.local/bin`. وإذا بنيت ccam باستخدام `go install` من وسم إصدار، فيمكنك تشغيل `ccam update` أو إعادة أمر `go install` نفسه.

**Windows.** ينزّل `ccam update` ملف `.zip` المخصص لـ Windows. ولا يمكن استبدال برنامج قيد التشغيل على Windows، لذا يغيّر ccam اسم الملف التنفيذي القديم إلى `ccam.exe.old`، ويحذفه التحديث التالي؛ وإذا كانت جلسة لا تزال تعمل من ملف `ccam.exe.old` أقدم، يصبح الاسم `ccam.exe.old-<time>`. ثم تُجدَّد فورًا الأوامر المختصرة المنشأة بروابط صلبة (hard links). وإذا شغّلت `install.ps1` مرة أخرى عمل بالطريقة نفسها، حتى لو كانت جلسة Claude Code لا تزال تعمل من الملف التنفيذي القديم، ويطبع `OK 2 shortcuts now run the new ccam` حين يجدّد الأوامر المختصرة المنشأة بروابط صلبة.

**Homebrew.** إذا ثبّت Homebrew برنامج ccam، يترك `ccam update` تحديثه لـ Homebrew. حدّثه بهذا الأمر:

```sh
brew upgrade ccam
```

**حزمة Debian وUbuntu.** لا يستبدل `ccam update` الملف `/usr/bin/ccam` الذي ثبّته apt، بل يطبع هذه الخطوات بدلًا من ذلك: نزّل الحزمة الجديدة `ccam_<version>_linux_amd64.deb` من [صفحة الإصدارات](https://github.com/jhyunwoo/ccam/releases) وثبّتها فوق القديمة:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## إلغاء التثبيت

يزيل `ccam uninstall` برنامج ccam وكل ما أنشأه. ويعرض أولًا قائمة بما سيُزال، ثم يسألك:

```sh
ccam --dry-run uninstall
ccam uninstall
```

يكتفي `ccam --dry-run uninstall` بعرض تلك القائمة ولا يزيل شيئًا. أما `ccam uninstall` دون هذا الخيار فيفعل ما يلي:

- يُزال كل حساب كما يفعل `ccam remove`. فالحساب الموجود في مجلدات ccam يُسجَّل خروجه أولًا، ثم يُحذف مع مجلده، ومعه سجل محادثاته وإعداداته أيضًا.
- أما مجلد `~/.claude` الذي [استوردته](/docs/commands) فيبقى في مكانه ليستخدمه `claude` العادي. وإذا كان في مجموعة، يستعيد نسخة من كل ما كان يشاركه. وإذا كان ccam قد غلّف سطر حالة سابقًا في ملف `settings.json` للمجلد، يعود ذلك السطر ليحل محل سطر حالة ccam. وإذا كان المكوّن الإضافي لـ ccam مثبّتًا فيه، يطبع ccam الأمر `/plugin uninstall` لتشغّله في Claude Code.
- تُحذف الأوامر المختصرة و`~/.config/ccam` و`~/.local/share/ccam` (ومعه مجلد المهملات في ccam) و`~/.local/state/ccam`، ثم الأمر `ccam` نفسه.

ويرفض ccam إلغاء التثبيت ما دام أحد الحسابات قيد التشغيل؛ فأغلق جلسات Claude Code التي تعمل به أولًا. أما `/usr/bin/ccam` الذي ثبّته apt فيبقى؛ أزله بعد ذلك بالأمر `sudo apt remove ccam`. ويبقى كذلك ما ثبّته Homebrew: `brew uninstall ccam`. وعلى Windows لا يستطيع البرنامج قيد التشغيل أن يحذف نفسه، لذا ينتهي `ccam uninstall` بطباعة أمر `Remove-Item` الذي يحذف `ccam.exe`.
