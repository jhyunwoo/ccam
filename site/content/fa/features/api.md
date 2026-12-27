---
title: "حساب‌های کلید API"
description: "ccam add --api حسابی با کلید API برای API شرکت Anthropic یا یک درگاه اضافه می‌کند؛ کلید هنگام اجرا از یک متغیر یا فرمان خوانده می‌شود و هرگز ذخیره نمی‌شود."
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

حساب کلید API برای اجرای Claude Code، به‌جای ورود با اشتراک Claude، یک کلید API به کار می‌برد. کلید می‌تواند برای API شرکت Anthropic باشد یا برای هر نقطه پایانی دیگری که با همان قالب Messages کار می‌کند، مانند درگاه LiteLLM یا OpenRouter. ccam کلید را ذخیره نمی‌کند. هر بار که حساب اجرا می‌شود، کلید را از یک متغیر محیطی یا از فرمانی مانند مدیر گذرواژه می‌خواند و فقط به همان فرایند Claude Code می‌دهد.

## نحوه استفاده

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

حساب کلید API هم مثل هر حساب دیگری عضو گروه‌ها می‌شود (به‌طور پیش‌فرض گروه `default` که تنظیمات، `CLAUDE.md`، افزونه‌ها و سرورهای MCP را به اشتراک می‌گذارد) و با میان‌برها، `ccam folder` و `ccam ext` هم کار می‌کند.

## گزینه‌ها

| گزینه | کاری که انجام می‌دهد | پیش‌فرض |
| --- | --- | --- |
| `--api` | به‌جای ورود، حساب کلید API اضافه می‌کند | خاموش |
| `--key-from env:NAME` | کلید را از متغیر محیطی `NAME` می‌خواند | |
| `--key-from command:COMMAND` | `COMMAND` را اجرا می‌کند (با `sh -c`، یا در Windows همان‌طور که تایپ کرده‌اید درون `cmd /d /s /c "…"` و با حفظ نقل‌قول‌ها) و نخستین خطی را که چاپ کند به کار می‌برد | |
| `--base-url <url>` | نقطه پایانی (`ANTHROPIC_BASE_URL`) | API شرکت Anthropic |
| `--auth api-key\|bearer` | کلید را به شکل `ANTHROPIC_API_KEY` (`x-api-key`) یا `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`، که درگاه‌ها معمولاً همین را می‌خواهند) می‌فرستد | `api-key` |
| `--model <model>` | مدل (`ANTHROPIC_MODEL`) | مدل پیش‌فرض Claude Code |

این تنظیمات در `config.toml` ذخیره می‌شوند:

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

## سازوکار

هر بار که حساب اجرا می‌شود، ccam پس از بررسی‌های معمول و پیش از شروع Claude Code این کارها را انجام می‌دهد:

1. کلید را می‌خواند: برای `env:` از محیط، و برای `command:` با اجرای فرمان و مهلت ۳۰ ثانیه. فرمان می‌تواند در ترمینال گذرواژه بخواهد و خروجی خطایش هم به ترمینال می‌رود. اگر کلید خالی باشد، اجرا متوقف می‌شود و پیامی می‌گوید کلید کجا باید می‌بود.
2. همه متغیرهای به ارث رسیده‌ای را پاک می‌کند که تعیین می‌کنند Claude Code چطور وارد شود یا از کدام ارائه‌دهنده استفاده کند:
   - کلیدها و توکن‌ها: `ANTHROPIC_API_KEY`، `ANTHROPIC_AUTH_TOKEN`، `CLAUDE_CODE_OAUTH_TOKEN`، `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`، `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`؛
   - نقطه پایانی: `ANTHROPIC_BASE_URL`، `ANTHROPIC_UNIX_SOCKET`، `ANTHROPIC_MODEL`؛
   - متغیرهای انتخاب ارائه‌دهنده: `CLAUDE_CODE_USE_BEDROCK`، `CLAUDE_CODE_USE_VERTEX`، `CLAUDE_CODE_USE_FOUNDRY`، `CLAUDE_CODE_USE_ANTHROPIC_AWS`، `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`، `CLAUDE_CODE_USE_MANTLE`، `CLAUDE_CODE_USE_GATEWAY`.

   به این ترتیب کلیدی که برای کار دیگری در شل تنظیم کرده‌اید به این حساب نمی‌رسد، و ورود با اشتراک Claude هم بر کلید این حساب مقدم نمی‌شود.
3. اگر `ANTHROPIC_BASE_URL` و `ANTHROPIC_MODEL` داده شده باشند، آن‌ها را تنظیم می‌کند و کلید را در `ANTHROPIC_API_KEY` یا `ANTHROPIC_AUTH_TOKEN` می‌گذارد.

حساب‌هایی که با اشتراک Claude وارد شده‌اند، مثل قبل همان محیطی را نگه می‌دارند که به ارث می‌برند. در نشست تعاملی، Claude Code ممکن است یک بار بپرسد کلیدی را که در محیط پیدا کرده به کار ببرد یا نه.

## حساب‌های setup-token

`claude setup-token` توکنی بلندمدت برای اشتراک Claude چاپ می‌کند، برای رایانه‌هایی که نمی‌توانید در آن‌ها با مرورگر وارد شوید. ccam می‌تواند حسابی را با چنین توکنی اجرا کند:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

مثل کلید API، ccam توکن را ذخیره نمی‌کند. آن را در هر اجرا می‌خواند و پس از پاک کردن همان متغیرهای به ارث رسیده، با نام `CLAUDE_CODE_OAUTH_TOKEN` به همان Claude Code می‌دهد.

- نقطه پایانی مصرف به چنین توکنی پاسخ نمی‌دهد. `ccam usage` آنچه را Claude Code در خط وضعیت یا هنگام رسیدن به سقف گزارش کرده نشان می‌دهد، و تا آن وقت `usage not known yet`.
- انتخاب خودکار این حساب را فقط وقتی در نظر می‌گیرد که مصرف ۵ ساعته‌اش معلوم باشد، و فقط با `--cross-org` یا `cross_org = true`، چون ccam نمی‌داند توکن اشتراک چه کسی است. `auto_switch` هیچ‌وقت نشستی را به آن یا از آن جابه‌جا نمی‌کند.

## ایمنی و موارد خاص

- کلید هرگز در `config.toml`، حافظه نهان یا فایل گزارش نوشته نمی‌شود و `ccam --dry-run gw` هم آن را نمی‌خواند، چون اجرای آزمایشی منبع `command:` را اجرا نمی‌کند. اجرای آزمایشی به‌جای کلید، نقطه پایانی، مدل و منبع کلید را نشان می‌دهد:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  متغیر به ارث رسیده‌ای که اجرا پاکش می‌کند، در ابتدای خط به شکل `env -u <name>` دیده می‌شود. اگر منبع `env:` باشد و متغیرش خالی، اجرای آزمایشی هم مثل اجرای واقعی شکست می‌خورد.
- `ccam add --api` منبع `env:` را همان لحظه بررسی می‌کند و اگر متغیر خالی باشد هشدار می‌دهد؛ اما فرمان منبع `command:` پیش از اجرای حساب فراخوانده نمی‌شود.
- `ccam login` و `ccam logout` حساب کلید API را نمی‌پذیرند، چون چنین حسابی ورودی ندارد. `ccam doctor` نقطه پایانی و منبع کلید آن را نشان می‌دهد و اگر متغیر `env:` خالی باشد هشدار می‌دهد.
- `ccam usage` برای این حساب `no limits (API)` نشان می‌دهد. `ccam next --auto`، `--fallback` و `ccam pick` فقط از میان حساب‌هایی انتخاب می‌کنند که با اشتراک Claude وارد شده‌اند، چون کلید API سقف ۵ ساعته یا هفتگی ندارد که بشود مقایسه‌اش کرد.
- `settings.json` مشترکی که بخش `env` یا `apiKeyHelper` داشته باشد، روی همه حساب‌های گروه، از جمله حساب‌های کلید API، اعمال می‌شود. تنظیمات ارائه‌دهنده را در تنظیمات مشترک نگذارید، یا حساب کلید API را در گروهی بگذارید که `settings` را به اشتراک نمی‌گذارد.
- کلید یا توکن پیش حساب خودش می‌ماند: وقتی از درون نشست این حساب، حساب دیگری را اجرا کنید، ccam آن را به آن حساب نمی‌دهد.

## مطالب مرتبط

- [افزودن حساب‌ها](/features/accounts)
- [جابه‌جایی بین حساب‌ها](/features/launch)
- [مرجع فرمان‌ها](/docs/commands)
