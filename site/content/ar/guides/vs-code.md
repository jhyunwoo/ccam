---
title: "عدة حسابات Claude Code في VS Code"
description: "امنح كل مجلد حساب Claude خاصًا به في إضافة Claude Code لبرنامج VS Code، بملف تعريف VS Code واحد لكل حساب في ccam، واعرف ما يعمل هناك وما لا يعمل."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "8e72ac43ccec"
---

تستخدم إضافة Claude Code لبرنامج VS Code المجلد `~/.claude` أيًّا كانت الحسابات الموجودة في ccam. وإذا أنشأت ملف تعريف في VS Code لكل حساب، فُتح كل مجلد بحسابه:

- يمكن أن تعمل نافذتان بحسابين في الوقت نفسه.
- يتذكر VS Code ملف تعريف المجلد، حتى بعد إعادة التشغيل.
- تستخدم الإضافة تسجيل الدخول الموجود أصلًا لدى ccam، فلا تسجّل الدخول مرة أخرى.

أما في الطرفية المدمجة في VS Code فلا تحتاج إلى شيء من هذا: يعمل `ccam work` هناك كما يعمل في أي طرفية.

## الإعداد

افعل هذا مرة واحدة لكل حساب. يستخدم المثال الحساب `work` والمجلد `~/code/company`.

**1. اعثر على مجلد الحساب.** يطبعه `ccam list --json` في الحقل `dir`:

```console
$ ccam list --json | grep '"dir"'
    "dir": "/home/me/.local/share/ccam/profiles/work",
```

**2. أنشئ ملف تعريف في VS Code.** افتح لوحة الأوامر (Command Palette)، وشغّل **Profiles: New Profile…**، وسمّه `work`، وانسخ من ملف التعريف Default كي تنتقل معه إضافاتك وإعداداتك.

**3. وجّه ملف التعريف إلى الحساب.** في نافذة تستخدم ملف التعريف الجديد، شغّل **Preferences: Open User Settings (JSON)** وأضف ما يلي، مع المسار من الخطوة 1:

```json
{
  "claudeCode.environmentVariables": [
    { "name": "CLAUDE_CONFIG_DIR", "value": "/home/me/.local/share/ccam/profiles/work" }
  ]
}
```

اكتب المسار كاملًا، فالإضافة تتجاهل `~` والمسارات النسبية. وعلى Windows ضاعف كل شرطة مائلة عكسية: `"C:\\Users\\me\\.local\\share\\ccam\\profiles\\work"`.

**4. افتح المجلد بملف التعريف.**

```sh
code --profile work ~/code/company
```

لا تحتاج إلى `--profile` إلا في المرة الأولى. وبعدها يفتح VS Code ذلك المجلد بملف التعريف `work` مهما كانت طريقة فتحك له.

**5. تحقق من الحساب.** في لوحة Claude Code، اكتب `/` واختر **Status**، فيظهر الحساب المسجَّل دخولك به.

## ما يعمل هناك

| | في VS Code |
| --- | --- |
| تسجيل الدخول | الخاص بالحساب، وهو نفسه في `ccam work` |
| الإعدادات المشتركة و`CLAUDE.md` والمهارات والمكوّنات الإضافية وسجل المحادثات | نعم، فهي مربوطة داخل مجلد الحساب ([المشاركة](/features/share)) |
| خوادم MCP المشتركة | فقط بعد أن ينسخها ccam إلى ملف الحساب `.claude.json`، كما هو موضح أدناه |
| نقل محادثة إلى حساب آخر | لا. منذ الإصدار 2.1.347 [ترفض](https://github.com/anthropics/claude-code/issues/117760) الإضافة متابعة محادثة بتسجيل دخول آخر، وتعرض نسخة منها |
| `auto_switch` و`relay` و`ccam folder` | لا، فهي تعمل حين يشغّل ccam برنامج Claude Code |
| [حسابات API](/features/api) | لا، فإن ccam يمرّر إعداداتها حين يشغّل Claude Code |

**خوادم MCP.** يمرّر ccam الخوادم المشتركة عادةً حين يشغّل Claude Code، أما هنا فالذي يشغّله هو VS Code. ضع `mcp_strategy = "sync"` في أعلى `~/.config/ccam/config.toml` وأغلق نوافذ VS Code وجلسات ذلك الحساب، لأن ccam لا يكتب في حساب قيد الاستخدام. ثم شغّل `ccam work` مرة واحدة، فينسخ ccam الخوادم المشتركة إلى ملف الحساب `.claude.json`. وكرّر ذلك بعد أن تغيّر الخوادم المشتركة.

## ما ينبغي تجنبه

- **Switch account في الإضافة.** يسجّل هذا الأمر دخول المجلد نفسه إلى حساب آخر، فيستخدم `ccam work` ذلك الحساب أيضًا. افتح المجلد بملف تعريف آخر بدلًا من ذلك.
- **`CLAUDE_CONFIG_DIR=… code <folder>`.** يبدو أنه يعمل، لكن كل مجلد تفتحه لاحقًا في VS Code نفسه يحصل على ذلك الحساب أيضًا، وبعد إعادة التشغيل يختفي الحساب.
- **`claudeCode.claudeProcessWrapper`.** مع برنامج مغلِّف (wrapper) تبدأ الجلسات بوضع الأذونات الافتراضي، ولا تعود الإضافة قادرة على حذف الجلسات أو قراءة الطرفية.
- **ملف `.vscode/settings.json` في المشروع.** يتجاهل VS Code الإعداد `claudeCode.environmentVariables` فيه.

جرى التحقق مع VS Code 1.151 وإضافة Claude Code 2.1.358 على macOS.
