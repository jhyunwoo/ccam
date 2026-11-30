---
title: "الحسابات حسب المجلد"
description: "يربط ccam folder مجلدًا وكل ما تحته بحساب واحد يُستخدم حين تشغّل Claude Code دون اسم حساب، مثل الحساب work لشيفرة شركتك."
updated: 2026-11-29
order: 9
translation: machine
sourceHash: "c3c62f05b28d"
---

يحدد `ccam folder` الحساب الذي يستخدمه مجلد ما، مثل `work` لشيفرة شركتك: فبعد `ccam folder work ~/code/company`، يبدأ Claude Code بالحساب `work` في كل تشغيل دون اسم حساب داخل `~/code/company` أو مجلداته الفرعية. وخارج هذا المجلد يبدأ الحساب الافتراضي كما كان. أما إذا ذكرت اسم حساب، بالأمر `ccam personal` أو بأمر مختصر مثل `ccpersonal`، فيبدأ ذلك الحساب دائمًا.

## طريقة الاستخدام

### تعيين حساب لمجلد

```sh
ccam folder work ~/code/company
ccam folder personal
```

يجعل `ccam folder work ~/code/company` الحساب `work` حسابًا للمجلد `~/code/company` ولكل مجلد تحته. حدد الحساب بالاسم أو بالرقم، والمجلد بمسار نسبي أو مطلق؛ وإذا لم تذكر مجلدًا، كما في السطر الثاني، يستخدم ccam المجلد الحالي. ويحفظ ccam المجلد بعد حل روابطه الرمزية، وتعيين مجلد من جديد يستبدل حسابه. ومع `--dry-run` يطبع ccam التغيير دون أن يحفظه.

```console
$ ccam folder work ~/code/company
✓ /home/me/code/company → work
  ccam without an account name starts work here and in every folder below.
```

### عرض المجلدات

```sh
ccam folder
```

إذا شغّلت `ccam folder` دون وسائط، يسرد المجلدات التي لها حساب، ثم الحساب الذي سيستخدمه التشغيل في المجلد الحالي، وسبب ذلك:

```console
$ cd ~/code/company/api && ccam folder
/home/me/code/company → work

Here (/home/me/code/company/api): work, set for /home/me/code/company
```

### إزالة حساب المجلد

```sh
ccam folder --remove ~/code/company
```

يحذف `--remove` مدخل ذلك المجلد بعينه، أو مدخل المجلد الحالي إذا لم تذكر مجلدًا. وفي المجلد الفرعي الذي يرث حسابه من مجلد أب فحسب، يذكر ccam المجلد الأب ولا يزيل شيئًا.

### تشغيل Claude Code في المجلد

```sh
cd ~/code/company/api && ccam -p "summarise the open issues"
```

داخل `~/code/company` يعمل هذا الأمر بالحساب `work`. وتستخدم عمليات التشغيل التالية حساب المجلد:

- `ccam -p "…"` وأي تشغيل آخر يكون وسيطه الأول خيارًا من خيارات Claude Code
- `ccam run` دون اسم، و`ccam --dry-run`
- `ccam --fallback -p "…"` في محاولته الأولى
- لوحة التحكم، أي `ccam` وحده، وتبدأ والمؤشر على حساب المجلد، حتى لو وصلت إلى المجلد عبر رابط رمزي

## كيف يعمل

كل مجلد مدخلٌ واحد من نوع `[[folder]]` في `~/.config/ccam/config.toml`، وهو الملف الذي يقرؤه كل تشغيل على أي حال:

```toml
[[folder]]
path = '/home/me/code/company'
account = 'work'
```

1. يحوّل `ccam folder` المجلد إلى مسار مطلق بعد حل روابطه الرمزية، ثم يحفظه. وتعيين مجلد من جديد يستبدل حسابه.
2. ينظر التشغيل الذي لا يُذكر فيه اسم إلى مدخلات المجلدات، فإن لم توجد مدخلات أخذ الحساب الافتراضي فورًا.
3. وإلا يقارن مجلد العمل الحالي بكل `path` بوصفهما نصّين: المجلد نفسه أو مجلد تحته، وليس أبدًا مجلدًا يبدأ بالأحرف نفسها فحسب (فالمدخل `/code/company` لا يشمل `/code/companyx`). ويفوز المدخل الأعمق، لذا يمكن أن يكون `~/code` للحساب `personal` بينما `~/code/company` للحساب `work`.
4. لا يحل ccam الروابط الرمزية في مجلد العمل ويقارن من جديد إلا إذا لم يطابق أي مدخل كما هو.
5. على Windows وmacOS تتجاهل المقارنة الفرق بين الأحرف الكبيرة والصغيرة، كما تفعل أنظمة الملفات فيهما عادةً.

ولا يُقرأ أي ملف غير `config.toml`، لذا لا يضيف التشغيل داخل مجلد وقتًا يمكن قياسه (4.0 ms مع المدخلات أو دونها، بقياس `hyperfine` على 300 تشغيل).

## الأمان والحالات الخاصة

- ينقل `ccam rename` مدخلات المجلدات إلى الاسم الجديد، ويحذف `ccam remove` مدخلات الحساب الذي أزلته.
- المدخل الذي لم يعد حسابه موجودًا يوقف أي تشغيل دون اسم في ذلك المجلد: `<folder> is set to account "<name>", which does not exist. Change it with ccam folder`. ويبلّغ `ccam doctor` عن هذه المدخلات، وعن المدخلات التي اختفى مجلدها.
- أما `ccam next` فيختار بالتناوب أو حسب الاستخدام، ولا ينظر إلى المجلدات.

## صفحات ذات صلة

- [التبديل بين الحسابات](/features/launch)
- [الأوامر المختصرة](/features/shortcuts)
- [إضافة الحسابات](/features/accounts)
- [مرجع الأوامر](/docs/commands)
