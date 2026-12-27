---
title: "حسابات مفاتيح API"
description: "يضيف ccam add --api حسابًا بمفتاح API لواجهة Anthropic البرمجية أو لبوابة، ويقرأ المفتاح عند التشغيل من متغير أو من أمر، ولا يحفظه أبدًا."
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

يشغّل حساب مفتاح API برنامج Claude Code بمفتاح API بدلًا من تسجيل الدخول باشتراك Claude. ويمكن أن يكون المفتاح لواجهة Anthropic البرمجية (API) أو لأي نقطة نهاية تدعم صيغة Messages نفسها، مثل بوابة LiteLLM أو OpenRouter. ولا يحفظ ccam المفتاح، بل يقرؤه في كل مرة يبدأ فيها الحساب، من متغير بيئة أو من أمر كمدير كلمات المرور، ولا يسلّمه إلا لعملية Claude Code تلك.

## طريقة الاستخدام

```sh
ccam add api --api --key-from env:ANTHROPIC_KEY_WORK
ccam add gw --api --base-url https://llm.example.com --auth bearer \
  --model claude-sonnet-5-5 --key-from 'command:pass show llm/gateway-key'
ccam add mac --api --key-from 'command:security find-generic-password -s anthropic-api -w'
ccam gw -p "summarise the open issues"
ccam list
```

```console
$ ccam list
   #  Name      Shortcut  Email                   Groups   Last used
*  1  personal  -         me@example.com          default  2h ago
   2  gw        -         (API: llm.example.com)  default  -
```

وينضم حساب مفتاح API إلى المجموعات كأي حساب آخر (افتراضيًا إلى المجموعة `default` التي تشارك الإعدادات و`CLAUDE.md` والإضافات وخوادم MCP)، ويعمل مع الأوامر المختصرة و`ccam folder` و`ccam ext`.

## الخيارات

| الخيار | ما يفعله | القيمة الافتراضية |
| --- | --- | --- |
| `--api` | يضيف حساب مفتاح API بدلًا من تسجيل الدخول | معطّل |
| `--key-from env:NAME` | يقرأ المفتاح من متغير البيئة `NAME` | |
| `--key-from command:COMMAND` | يشغّل `COMMAND` (عبر `sh -c`، أو على Windows كما كتبته داخل `cmd /d /s /c "…"` مع الإبقاء على علامات الاقتباس) ويستخدم أول سطر يطبعه | |
| `--base-url <url>` | نقطة النهاية (`ANTHROPIC_BASE_URL`) | واجهة Anthropic البرمجية |
| `--auth api-key\|bearer` | يرسل المفتاح بوصفه `ANTHROPIC_API_KEY` (`x-api-key`) أو `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`، وهو ما تتوقعه البوابات عادةً) | `api-key` |
| `--model <model>` | النموذج (`ANTHROPIC_MODEL`) | النموذج الافتراضي في Claude Code |

وتُحفظ الإعدادات في `config.toml`:

```toml
[[profile]]
name = 'gw'
slot = 2

[profile.api]
base_url = 'https://llm.example.com'
key_from = 'command:pass show llm/gateway-key'
auth = 'bearer'
model = 'claude-sonnet-5-5'
```

## كيف يعمل

في كل تشغيل للحساب، بعد الفحوص المعتادة وقبل أن يبدأ Claude Code:

1. يقرأ ccam المفتاح: مع `env:` من البيئة، ومع `command:` بتشغيل الأمر بمهلة 30 ثانية. وقد يطلب الأمر كلمة مرور في الطرفية، ويذهب مخرج أخطائه إلى الطرفية أيضًا. وإذا كان المفتاح فارغًا، يتوقف التشغيل برسالة تذكر المكان الذي كان يُتوقع فيه المفتاح.
2. يزيل كل متغير موروث يحدد طريقة تسجيل Claude Code للدخول أو المزوّد الذي يستخدمه:
   - المفاتيح والرموز: `ANTHROPIC_API_KEY` و`ANTHROPIC_AUTH_TOKEN` و`CLAUDE_CODE_OAUTH_TOKEN` و`CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR` و`CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`؛
   - نقطة النهاية: `ANTHROPIC_BASE_URL` و`ANTHROPIC_UNIX_SOCKET` و`ANTHROPIC_MODEL`؛
   - متغيرات اختيار المزوّد: `CLAUDE_CODE_USE_BEDROCK` و`CLAUDE_CODE_USE_VERTEX` و`CLAUDE_CODE_USE_FOUNDRY` و`CLAUDE_CODE_USE_ANTHROPIC_AWS` و`CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD` و`CLAUDE_CODE_USE_MANTLE` و`CLAUDE_CODE_USE_GATEWAY`.

   فلا يصل إلى هذا الحساب مفتاح عيّنته في صدفتك لغرض آخر، ولا يتقدم تسجيل دخول باشتراك على مفتاحه.
3. يعيّن `ANTHROPIC_BASE_URL` و`ANTHROPIC_MODEL` إذا حُددا، ويضع المفتاح في `ANTHROPIC_API_KEY` أو `ANTHROPIC_AUTH_TOKEN`.

أما الحسابات التي تسجّل الدخول باشتراك فتحتفظ بالبيئة التي ترثها كما كانت. وفي الجلسة التفاعلية قد يسألك Claude Code مرة واحدة هل يستخدم المفتاح الذي يجده في البيئة.

## حسابات setup-token

يطبع `claude setup-token` رمزًا طويل الأمد لاشتراك Claude، للحواسيب التي لا تستطيع تسجيل الدخول فيها بمتصفح. ويستطيع ccam تشغيل حساب بمثل هذا الرمز:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

وكما في مفتاح API، لا يخزّن ccam الرمز. بل يقرؤه عند كل تشغيل ويمرره إلى ذلك Claude Code بوصفه `CLAUDE_CODE_OAUTH_TOKEN`، بعد إزالة متغيرات البيئة الموروثة نفسها.

- لا ترد نقطة نهاية الاستخدام على مثل هذا الرمز. فيعرض `ccam usage` ما أبلغ به Claude Code في سطر الحالة أو عند بلوغ حد، و`usage not known yet` إلى أن يحدث ذلك.
- لا يأخذ الاختيار التلقائي هذا الحساب إلا إذا كان استخدام الخمس ساعات فيه معروفًا، ومع `--cross-org` أو `cross_org = true` فقط، لأن ccam لا يعرف اشتراك من هو هذا الرمز. ولا ينقل `auto_switch` جلسة إليه ولا منه أبدًا.

## الأمان والحالات الخاصة

- لا يُكتب المفتاح أبدًا في `config.toml` ولا في ذاكرة مؤقتة ولا في سجل، ولا يقرؤه `ccam --dry-run gw`، إذ لا يشغّل التشغيلُ التجريبي مصدرًا من نوع `command:`. بل يعرض التشغيل التجريبي نقطة النهاية والنموذج ومصدر المفتاح:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  ويظهر المتغير الموروث الذي يزيله التشغيل في البداية بالصيغة `env -u <name>`. وإذا كان المصدر `env:` ومتغيره فارغًا، يفشل التشغيل التجريبي كما كان التشغيل سيفشل.
- يتحقق `ccam add --api` من مصدر `env:` فورًا وينبّهك إذا كان المتغير فارغًا؛ أما مصدر `command:` فلا يُشغَّل إلا عند تشغيل الحساب.
- يرفض `ccam login` و`ccam logout` حساب مفتاح API لأنه ليس له تسجيل دخول. ويعرض `ccam doctor` نقطة نهايته ومصدر مفتاحه، وينبّهك إذا كان متغير `env:` فارغًا.
- يعرض `ccam usage` لهذا الحساب `no limits (API)`. ولا يختار `ccam next --auto` و`--fallback` و`ccam pick` إلا من بين حسابات الاشتراك، لأن مفتاح API لا يخضع لحد الخمس ساعات ولا للحد الأسبوعي، فليس فيه ما يُقارَن.
- ملف `settings.json` المشترك الذي فيه كتلة `env` أو `apiKeyHelper` يسري على كل حسابات المجموعة، ومنها حسابات مفاتيح API. لذا أبقِ إعدادات المزوّد خارج الإعدادات المشتركة، أو ضع حساب مفتاح API في مجموعة لا تشارك `settings`.
- يبقى المفتاح أو الرمز مع حسابه: فإذا شغّلت حسابًا آخر من داخل جلسة هذا الحساب، فلا يمرره ccam إليه.

## صفحات ذات صلة

- [إضافة الحسابات](/features/accounts)
- [التبديل بين الحسابات](/features/launch)
- [مرجع الأوامر](/docs/commands)
