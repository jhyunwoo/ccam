---
title: "خوادم MCP المشتركة"
description: "احتفظ بقائمة واحدة من خوادم MCP لكل مجموعة باستخدام ccam mcp add وadd-json وlist وremove وimport، وتُمرَّر بالخيار --mcp-config أو تُزامَن في كل حساب."
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

استخدم `ccam mcp` لتضيف خادم MCP مرة واحدة لكل حساباتك، و`ccam mcp import` لتشارك مع الحسابات الأخرى خادمًا أضفته داخل جلسة واحدة. يحفظ Claude Code خوادم MCP على مستوى المستخدم في `.claude.json`، وهو الملف نفسه الذي يحمل تسجيل دخول الحساب، لذا لا يمكن مشاركة هذا الملف بين الحسابات. فيحفظ ccam الخوادم المشتركة بدلًا من ذلك في ملف للمجموعة، `mcp.json`، ويسلّمه إلى كل حساب في المجموعة عند التشغيل.

## طريقة الاستخدام

لا يغيّر `ccam mcp list` شيئًا ويقبل `--dry-run`؛ أما `add` و`add-json` و`remove` و`import` فترفضه ولا تغيّر شيئًا. ويعرض `-h` أو `--help` بعد أي منها مساعدةَ ذلك الأمر.

### إضافة خادم

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

يضيف `ccam mcp add <name> -- <command>` خادمًا محليًا (stdio): يشغّل Claude Code الأمر الذي يأتي بعد `--` مع وسائطه. ويعطي `-e` أو `--env KEY=VALUE` ذلك الأمر متغير بيئة، ويمكن تكراره.

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

ويضيف `--url` خادمًا بعيدًا يصل إليه Claude Code عبر الشبكة، ويحدد `--transport` طريقة الاتصال: `http` وهي الافتراضية، أو `sse`. ويرسل `--header 'Name: value'` ترويسة HTTP مع كل طلب، كرمز مصادقة مثلًا، ويمكن تكراره. ويحتاج `add` إلى أمر بعد `--` أو إلى `--url`، وإلا يفشل بالرسالة `a command to run (after --) or --url is required`. ولا ينطبق `--header` إلا على خوادم `--url`، ولا ينطبق `--env` إلا على الخوادم التي تعمل بأمر.

يسري التغيير من التشغيل التالي لكل حساب، أما الجلسات قيد التشغيل فتحتفظ بالخوادم التي بدأت بها:

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

وإضافة اسم موجود بالفعل في المجموعة تستبدل تعريفه، ويطبع الأمر عندها `updated` بدلًا من `added`. ولا تصل الخوادم إلى حساب إلا إذا كان في تلك المجموعة وكانت المجموعة تشارك MCP (`ccam group set <group> --add mcp`)؛ وإذا لم تكن تشاركه، ينبّهك `add` إلى ذلك.

### إضافة خادم من JSON

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

يقبل `ccam mcp add-json` صيغة JSON نفسها التي يقبلها `claude mcp add-json`. ويجب أن يكون التعريف كائنًا فيه `command` أو `url`.

### اختيار المجموعة

```sh
ccam mcp add tools -g team -- tools-mcp
```

يضع `-g` أو `--group` الخادم في مجموعة أخرى. ودونه تستخدم `add` و`add-json` و`remove` المجموعة الوحيدة التي يشارك عبرها حساب ما MCP، وإلا فالمجموعة `default`. أما `import` فيستخدم دائمًا المجموعة التي يشارك الحساب عبرها MCP، ويعرض `list` كل المجموعات، لذا لا يغيّر `-g` شيئًا فيهما.

### سرد الخوادم وإزالتها

```sh
ccam mcp list
ccam mcp remove ctx
```

يعرض `ccam mcp list` خوادم كل المجموعات:

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

وتحت المجموعات يذكر كل خادم لا يصل إلى الحسابات الأخرى:

- `only in account work: pg` للخادم الذي أضافه حساب لنفسه؛
- `only in account side, for /home/me/code/app only: notes` للخادم الذي أُضيف لمجلد واحد (بالأمر `claude mcp add` العادي، انظر أدناه)؛
- `account work has its own …, used in its sessions in place of the group's` إذا كان لخادم يملكه الحساب اسمُ خادم من خوادم المجموعة؛
- ملف `.mcp.json` في هذا المجلد، مع الحسابات التي ينتظر موافقتها (`waiting for approval in`)؛
- الخوادم الموجودة `in no account, only in ~/.claude.json (plain claude's)`، مع الأمر [`ccam migrate --mcp`](/features/migrate) الذي ينسخها.

ويزيل `ccam mcp remove ctx` الخادم من المجموعة، ومن النسخ التي أنشأتها عمليات تشغيل Remote Control في ملفات `.claude.json` للحسابات.

### مشاركة خوادم الحساب الخاصة

```sh
ccam mcp import work
ccam mcp import work gh --force
```

ينقل `ccam mcp import work` الخوادم التي لا يملكها إلا `work`، ومنها الخوادم التي لديه لمجلد واحد فقط، إلى المجموعة التي يشارك عبرها MCP، ثم يزيلها من ملفه `.claude.json` بعد حفظ نسخة احتياطية. ويُتخطّى الخادم الذي تستخدم المجموعة اسمه بالفعل لتعريف مختلف. أما `--force` فيستبدل تعريف المجموعة بدلًا من ذلك بعد حفظ ملف `mcp.json` القديم، ويُبقي `--keep-local` المدخلات في ملف الحساب `.claude.json` ([الطريقة](#leaving-and-joining)).

## كيف يعمل

الملفات المعنية:

- `~/.local/share/ccam/groups/<group>/mcp.json`: الخوادم المشتركة، بالصيغة `{"mcpServers": {…}}` التي يقرؤها `--mcp-config`. ويُكتب عبر ملف مؤقت ثم إعادة تسمية، بالأذونات `0600` لأن مدخلات الخوادم كثيرًا ما تحمل مفاتيح API، ولا يُكتب إلا تحت القفل `<group>/.mcp.json.lock`، فإذا شُغّل أمران `ccam mcp add` في الوقت نفسه احتفظ كل منهما بخوادمه.
- `~/.local/share/ccam/profiles/<name>/.claude.json`: ملف Claude Code نفسه، وفيه خوادم الحساب. ولا يقرأ ccam منه إلا قيمة `mcpServers`، بالبحث عن هذا المفتاح وحده، ولا يحلل الملف كاملًا أبدًا في مسار التشغيل.
- `~/.local/state/ccam/mcp/<name>/`: الملف `seen`، و`sync-stamp` (مع تجزئة لكل نسخة كتبها ccam، ليميّز النسخة التي لم يغيّرها أحد من نسخة عدّلتها أنت)، و`sync-checked` (آخر ما رأته استراتيجية المزامنة)، و`kept` (الخوادم التي احتفظ بها الحساب حين توقف عن مشاركة MCP)، والنسخ الاحتياطية من `.claude.json`.

هناك استراتيجيتان تحددهما قيمة `mcp_strategy` في `~/.config/ccam/config.toml`، والافتراضية هي استراتيجية الخيار (flag):

<!-- motion:mcp-flag -->

1. يجد ccam مجموعة MCP للحساب، ويتحقق باستدعاء `stat` واحد من وجود ملف المجموعة `mcp.json`، دون أن يحلله.
2. يضع ccam `--mcp-config=<path>` بعد `claude` مباشرة وقبل وسائطك، فيظل `--mcp-config` أو `--strict-mcp-config` الذي تمرره أنت ساريًا فوقه.
3. يتحقق ccam هل تغيّر ملف الحساب `.claude.json` منذ التشغيل السابق، ولا يحلل خوادمه إلا عندئذ.
4. يستبدل ccam نفسه بـ Claude Code (`exec`).

ويأتي الوسيط بعد `claude` مباشرة، قبل وسائطك:

<!-- motion:launch-mcp -->

يُمرَّر المسار وسيطًا واحدًا، `--mcp-config=<path>`، لا وسيطين. فالخيار `--mcp-config` في Claude Code يقبل عدة قيم، لذا كان `claude --mcp-config a.json "prompt"` سيقرأ المطالبة على أنها ملف إعداد ثانٍ ويفشل بالرسالة `MCP config file not found`. والصيغة ذات الوسيط الواحد تتجنب ذلك، فتعمل المطالبة أو الأمر الفرعي الذي يأتي بعدها. ويقرأ ccam الأمر الفرعي لـ Claude Code من الوسائط كما يقرؤه Claude Code، متخطيًا الخيارات مع قيمها، ويحذف الخيار حيث يرفضه Claude Code: مع `remote-control` أو `rc` (أدناه)، ومع أوامر الجلسات الخلفية حين تأتي أولًا (`attach` و`logs` و`stop` و`kill` و`respawn` و`rm`)، ومع `ccam work mcp list` و`get` و`remove`. وفي هذه الثلاثة الأخيرة يذكر ccam خوادم المجموعة على الخطأ القياسي بدلًا من ذلك:

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

وتحتفظ كل الأوامر الفرعية الأخرى وكل الجلسات بالخيار. ويحمّل Claude Code خوادم `--mcp-config` إضافةً إلى خوادم الحساب نفسه، وعند تطابق الأسماء يفوز المدخل الموجود في `.claude.json`. ولا تكتب استراتيجية الخيار في `.claude.json` إلا لأجل Remote Control، وحين يتوقف حساب عن مشاركة MCP أو يعود إليها ([أدناه](#leaving-and-joining))، ولأجل `ccam mcp import`.

لا يقبل `claude remote-control` (`rc`) الخيار `--mcp-config`، ولا تقرأ جلساته الخوادم إلا من `.claude.json`. لذا يحذف ccam الخيار مع `ccam work rc`، ويسألك في الطرفية هل ينسخ خوادم المجموعة إلى `.claude.json` مع حفظ نسخة احتياطية، كما تفعل استراتيجية `sync`. ويظل يسأل حتى توجد نسخة، ثم لا يسأل مجددًا إلا بعد أن يتغير ملف المجموعة `mcp.json` أو يختفي خادم منسوخ ([Remote Control](/guides/remote-control#what-ccam-does)). ولأن هذه النسخة تفوز على `--mcp-config` عند تطابق الأسماء، يحدّث `ccam mcp add` و`add-json` و`remove` و`import` النسخ التي تحملها الحسابات الأخرى في المجموعة:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

ولا يظهر السطر `✓ Updated` إلا إذا تغيّرت نسخة. وبالطريقة نفسها تُحدَّث النسخة التي أنشأها إصدار أقدم من ccam، وتُحدَّث النسخ كذلك بعد `ccam migrate`.

أما الخادم الذي يُضاف داخل جلسة باستخدام `claude mcp add` فلا يصل إلا إلى ملف `.claude.json` لذلك الحساب. ويستخدم `claude mcp add` العادي النطاق المحلي (local)، فيُحمَّل الخادم لذلك الحساب وحده وفي ذلك المجلد وحده (ويجعله `-s user` متاحًا للحساب في كل المجلدات). ولا يستطيع ccam أن يرى ذلك لحظة حدوثه، لأن Claude Code يكون قد حل محل عملية ccam، لذا يتحقق منه عند التشغيل التالي. ويحفظ الملف `seen` وقت تعديل `.claude.json` وأسماء الخوادم التي سبق الإبلاغ عنها. فإذا اختلف الوقت، يقارن ccam الأسماء بالمجموعة ويطبع تلميحًا لكل خادم جديد مرة واحدة، دون انتظار أي إدخال، في الاستراتيجيتين كلتيهما:

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

ويذكر التلميح أيضًا الخادم الذي يملكه الحساب ويحمل اسم خادم من خوادم المجموعة، لأن خادم الحساب هو الذي يفوز في جلساته.

وإذا ضبطت `mcp_strategy = "sync"`، ظهرت الخوادم في `claude mcp list` وفي `/mcp` بوصفها خوادم مستخدم عادية، وكتبها ccam في ملف `.claude.json` لكل حساب قبل التشغيل:

<!-- motion:mcp-sync -->

1. يقارن ccam وقت تعديل ملف المجموعة `mcp.json` بما في `sync-stamp`، وملف الحساب `.claude.json` بآخر ما رآه. فإن لم يتغير أي منهما، لا يحدث شيء آخر. وإلا يتحقق أيضًا من أن كل خوادم المجموعة لا تزال في `.claude.json`، ويعيد أي نسخة اختفت (`put back group default's MCP servers that were gone from account work's .claude.json: ctx`).
2. يأخذ قفل Claude Code نفسه، وهو المجلد `.claude.json.lock` بجانب الملف، وينشئه بالأمر `mkdir`. وينتظر ثانيتين على الأكثر، ويعدّ القفل الذي مضى عليه أكثر من 10 ثوانٍ قفلًا مهجورًا، كما تفعل مكتبة الأقفال في Claude Code.
3. يحفظ ملف `.claude.json` الحالي في `backups/` داخل مجلد الحالة، ويحتفظ بأحدث 5 نسخ.
4. يضع كل خوادم المجموعة في `mcpServers`، ويزيل الخوادم التي كتبها من قبل ولم تعد في المجموعة، ويكتب الملف كتابة ذرّية بأذوناته الأصلية، ولا يفعل ذلك إلا إذا تغيّر شيء. ولا يغيّر أو يزيل إلا النسخ التي كتبها ولم يغيّرها أحد منذ ذلك الحين. وإذا كان لدى الحساب خادم خاص يحمل اسم خادم في المجموعة، يحتفظ ccam بخادم الحساب وينبّهك مرة واحدة: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`.
5. يسجّل الطابع الجديد مع تجزئة لكل نسخة، ويبدأ Claude Code دون `--mcp-config`.

وتُتخطّى المزامنة، مع الرسالة `ccam: account work is already running, skipping MCP sync`، إذا كانت جلسة للحساب قيد التشغيل، أيًّا كانت طريقة تشغيل Claude Code، لأن Claude Code يعيد كتابة `.claude.json` وهو يعمل. وإذا فشلت المزامنة، يطبع ccam `ccam: MCP sync failed (launching anyway): …` ويواصل التشغيل رغم ذلك.

### المغادرة والانضمام

الحساب الذي يتوقف عن مشاركة MCP (`ccam group leave` أو `ccam group set --remove mcp` أو `ccam group remove --leave`) يحتفظ بخوادم المجموعة: تنسخها الخطة إلى ملفه `.claude.json` مع نسخة احتياطية، وتبقى خوادمه الخاصة التي تحمل الأسماء نفسها. ومع `--fresh` لا يحصل على أي منها، وتسرد الخطة الخوادم التي لن تُحمَّل بعد الآن. وحين ينضم من جديد إلى مجموعة فيها تلك الخوادم، تُزال النسخ المحفوظة التي لم يغيّرها أحد، فتصل إليه تعديلات المجموعة اللاحقة.

وينقل `ccam mcp import` خوادم الحساب الخاصة إلى مجموعته:

<!-- motion:mcp-import -->

يقرأ ccam خوادم الحساب، الخاصة منها وتلك التي لديه لمجلد واحد فقط، ويقارن كلًّا منها بخادم المجموعة الذي يحمل الاسم نفسه، متجاهلًا ترتيب المفاتيح والمسافات. فيصبح خادم المجلد خادمًا للمجموعة في كل المجلدات (`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`)؛ أما الاسم الواحد الذي له تعريفان مختلفان في مجلدين فيُرفض. ولا تُعرض خوادم المكوّنات الإضافية، لأن المكوّن الإضافي نفسه يجلبها. ويُنسخ الخادم الذي لا تملكه المجموعة أو تملكه بالتعريف نفسه. أما الخادم المختلف فيُتخطّى، لأن تعريف المجموعة هو ما تستخدمه كل الحسابات الأخرى:

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

ومع `--force` يُستبدل خادم المجموعة، بعد أن يُحفظ ملف `mcp.json` السابق أولًا في `.ccam-backup/<time>/mcp.json` داخل مجلد المجموعة. ثم يزيل ccam المدخلات المنسوخة من ملف الحساب `.claude.json`، الخاصة منها ومدخلات المجلد، في عملية كتابة واحدة، تحت القفل نفسه وبعد حفظ نسخة احتياطية في مجلد الحالة. ويُبقي ccam ملف المجموعة `mcp.json` مقفلًا من لحظة قراءته حتى تُزال تلك المدخلات، فلا يستطيع أحد إزالة الخادم من المجموعة في هذه الأثناء. وهذا ضروري لأن مدخل الحساب كان سيفوز على مدخل المجموعة عند تطابق الأسماء. ومع `--keep-local` تبقى المدخلات في ملف الحساب `.claude.json`.

## الأمان والحالات الخاصة

- **تسجيلات الدخول.** الخوادم التي تسجّل الدخول عبر OAuth تحفظ رموزها في ملف `.credentials.json` لكل حساب (`mcpOAuth`)، لا في قائمة الخوادم، لذا لا تعني مشاركة الخادم مشاركة تسجيل الدخول إليه. سجّل الدخول مرة في كل حساب باستخدام `/mcp`. ولا ينسخ ccam تسجيلات الدخول أبدًا، ولا يفعل ذلك [`ccam migrate`](/features/migrate) أيضًا، لأن رمز التحديث المنسوخ يُخرج كل حامل آخر له من تسجيل الدخول. ويذكر [`ccam ext`](/features/ext) و`ccam doctor` الخوادم التي لم يسجّل حساب الدخول إليها بينما سجّل حساب آخر، ويخبرك `ccam next --continue` بالخوادم التي تنقص الحساب الجديد. ولا تتلقى المجموعة أي ملف تسجيل دخول أبدًا.
- **الحسابات قيد التشغيل.** ينسخ `import` إلى المجموعة، لكنه يترك مدخلات الحساب قيد التشغيل في مكانها وينبّهك إلى ذلك؛ فشغّله مرة أخرى بعد انتهاء الجلسة. وتتخطى المزامنة الحسابات قيد التشغيل. ويكتشف كلاهما أيضًا جلسات Claude Code التي بدأت دون ccam.
- **النسخ المعدّة لـ Remote Control.** لا تُمس نسخة الحساب قيد التشغيل: `Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` وإذا ضبطت `mcp_strategy = "sync"` فلا شيء يحتاج إلى تحديث، لأن كل تشغيل يُجري المزامنة.
- **الملفات التالفة.** إذا لم يكن `.claude.json` ملف JSON صالحًا، تتركه المزامنة دون مساس وتبلّغ عن الخطأ. وإذا تعذّر أخذ القفل خلال ثانيتين، يبلّغ ccam عن `could not lock … (Claude Code is writing the file)`.
- **الحسابات التي لا تشارك MCP.** يرفض `import` العمل، ويطلب منك أن تضع الحساب أولًا في مجموعة تشارك MCP (`ccam group join <group> side`).
- **أسماء المجموعات.** لا يقبل `-g` إلا اسم مجموعة؛ فالاسم يصبح مجلدًا تحت `groups/`، ولذلك تُرفض أسماء مثل `../x`.

## صفحات ذات صلة

- [المشاركة بين الحسابات](/features/share)
- [نسخ إعداد موجود](/features/migrate)
- [استخدام Remote Control مع ccam](/guides/remote-control)
- [مرجع الأوامر](/docs/commands)
