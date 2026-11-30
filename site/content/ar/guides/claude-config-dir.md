---
title: "شرح CLAUDE_CONFIG_DIR"
description: "ما الذي يفعله CLAUDE_CONFIG_DIR في Claude Code، وما الذي يُحفظ في المجلد، وأين يحفظ macOS تسجيل الدخول، وأي الملفات يمكن مشاركتها بين الحسابات."
updated: 2026-11-29
order: 4
translation: machine
sourceHash: "e6982b4bbd14"
---

يحدد `CLAUDE_CONFIG_DIR` لـ Claude Code المجلد الذي يستخدمه بدلًا من `~/.claude`. وفي هذا المجلد كل ما يخص الحساب: تسجيل الدخول، والإعدادات، وخوادم MCP، والمكوّنات الإضافية، وسجل المحادثات. فإذا وجّهته إلى مجلدات مختلفة، حصلت على حسابات منفصلة.

```sh
CLAUDE_CONFIG_DIR=~/.claude-work claude
```

## هل CLAUDE_CONFIG_DIR مدعوم رسميًا؟

نعم. يذكره Claude Code ضمن [متغيرات البيئة](https://code.claude.com/docs/en/env-vars) بوصفه طريقة لتغيير مجلد الإعدادات، «مفيدة لتشغيل عدة حسابات جنبًا إلى جنب»، ويستخدمه [دليل المصادقة](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts) لتسجيل الدخول بعدة حسابات. ويمكنك ضبطه في الصدفة أو في إعدادات المستخدم، لكن لا يمكنك ضبطه في إعدادات المشروع.

## ما الذي يحويه المجلد؟

تحققنا من ذلك على Claude Code 2.1.309:

| المسار | المحتوى | قابل للمشاركة |
| --- | --- | --- |
| `.credentials.json` | رموز تسجيل الدخول (Linux وWindows)، ورموز OAuth لخوادم MCP | لا |
| `.claude.json` | تفاصيل الحساب، وخوادم MCP على مستوى المستخدم، وحالة كل مشروع | لا (أما خوادم MCP فتُشارَك بطريقة منفصلة) |
| `settings.json` | الأذونات والخطافات والنموذج وسطر الحالة والمكوّنات الإضافية | نعم |
| `CLAUDE.md` | التعليمات العامة | نعم |
| `agents/`، `commands/`، `skills/`، `plugins/` | الإضافات | نعم |
| `projects/` | المحادثات في ملفات `.jsonl`، وذاكرة كل مشروع | نعم |
| `history.jsonl` | سجل المطالبات | نعم |
| `sessions/` و`shell-snapshots/` و`cache/` وغيرها | حالة التشغيل | لا |

## ما المزالق الشائعة؟

**دون `CLAUDE_CONFIG_DIR` لا يكون `.claude.json` داخل `~/.claude`.** بل يحفظه Claude Code حينها في `~/.claude.json`، بجانب المجلد. فإذا بدأت تستخدم `CLAUDE_CONFIG_DIR=~/.claude`، بحث Claude Code عن `~/.claude/.claude.json` بدلًا منه ولم يجد حسابك. ويعالج `ccam import` ذلك بربط الملفين. وإذا كان في `~/.claude` ملف `.claude.json` خاص به من تشغيل سابق بـ `CLAUDE_CONFIG_DIR=~/.claude`، ترك ccam الملفين كليهما وأخبرك بذلك، لأنك وحدك تعرف أيهما الصحيح.

**على macOS يكون تسجيل الدخول في سلسلة المفاتيح، لا في المجلد.** يحفظه Claude Code باسم `Claude Code-credentials`. وإذا كان `CLAUDE_CONFIG_DIR` مضبوطًا، انتهى الاسم أيضًا بـ `-` تليها أول 8 خانات ست عشرية من تجزئة SHA-256 لمسار المجلد. واسم الحساب في عنصر سلسلة المفاتيح هو `$USER`. لذلك يحصل كل مجلد على مدخل مستقل في سلسلة المفاتيح، والمجلد الذي يُنقل أو تُغيَّر تسميته يفقد تسجيل دخوله؛ ولهذا يُبقي `ccam rename` اسم المجلد كما هو على macOS. وإذا رفضت سلسلة المفاتيح الكتابة، لجأ Claude Code إلى `.credentials.json` داخل المجلد، كما [يصف توثيقه](https://code.claude.com/docs/en/authentication#credential-management).

**ليس كل تسجيل دخول محفوظًا في المجلد.** فتسجيل الدخول إلى Claude Console دون مفتاح API يُحفظ خارجه، لذا لا تستطيع المجلدات المنفصلة أن تفصل بين تسجيلَي دخول من هذا النوع. أما تسجيلات الدخول إلى claude.ai ومفاتيح API فتُحفظ لكل مجلد على حدة.

## أين يوجد المجلد على Windows؟

يكون المجلد افتراضيًا `%USERPROFILE%\.claude`. ويكون تسجيل الدخول في `.credentials.json` داخله، أو في Credential Manager على Windows إذا ضُبط Claude Code لاستخدامه، تحت اسم مشتق من مسار المجلد كما على macOS. واضبط `CLAUDE_CONFIG_DIR` على مجلد آخر لكل حساب إضافي، بالطريقة نفسها المتبعة على Linux وmacOS.

## هل تستطيع المجلدات مشاركة الملفات؟

تعمل الروابط الرمزية: يقرأ Claude Code ملف `settings.json` أو مجلد `projects/` ويكتب فيهما حتى لو كانا رابطين، ويُبقي الرابط كما هو. والاستثناء خوادم MCP، لأنها تتقاسم `.claude.json` مع تسجيل الدخول؛ فمرّرها بـ `--mcp-config` بدلًا من ذلك.

وعلى هذه القواعد بالضبط يقوم ccam. راجع [المشاركة](/features/share) لترى كيف يربط المجلدات، و[دليل الحسابات المتعددة](/guides/multiple-claude-code-accounts) لترى الصورة الأشمل.
