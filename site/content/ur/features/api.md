---
title: "API key اکاؤنٹس"
description: "ccam add --api سے Anthropic کے API یا کسی گیٹ وے کے لیے API key اکاؤنٹ شامل کریں؛ کلید ہر لانچ پر کسی ویری ایبل یا کمانڈ سے پڑھی جاتی ہے، کبھی محفوظ نہیں ہوتی۔"
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

API key اکاؤنٹ Claude Code کو Claude سبسکرپشن کے لاگ اِن کے بجائے API key سے شروع کرتا ہے۔ یہ کلید Anthropic کے API کی ہو سکتی ہے، یا کسی بھی ایسے اینڈ پوائنٹ کی جو وہی Messages فارمیٹ سمجھتا ہو، جیسے LiteLLM یا OpenRouter کا گیٹ وے۔ ccam کلید محفوظ نہیں کرتا، بلکہ اکاؤنٹ جب بھی شروع ہو، اسے کسی انوائرنمنٹ ویری ایبل سے یا کسی کمانڈ سے، مثلاً پاس ورڈ مینیجر سے، پڑھ کر صرف اسی Claude Code پروسیس کو دیتا ہے۔

## استعمال کا طریقہ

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

API key اکاؤنٹ بھی باقی اکاؤنٹس کی طرح گروپس میں شامل ہوتا ہے (ڈیفالٹ طور پر `default` گروپ میں، جو سیٹنگز، `CLAUDE.md`، ایکسٹینشنز اور MCP سرورز شیئر کرتا ہے)، اور شارٹ کٹس، `ccam folder` اور `ccam ext` کے ساتھ بھی کام کرتا ہے۔

## آپشنز

| آپشن | یہ کیا کرتا ہے | ڈیفالٹ |
| --- | --- | --- |
| `--api` | لاگ اِن کرنے کے بجائے API key اکاؤنٹ شامل کرتا ہے | بند |
| `--key-from env:NAME` | کلید انوائرنمنٹ ویری ایبل `NAME` سے پڑھتا ہے | |
| `--key-from command:COMMAND` | `COMMAND` چلاتا ہے (`sh -c` سے، اور Windows پر `cmd /d /s /c "…"` کے اندر بالکل اسی طرح جیسے ٹائپ کی گئی ہو، کوٹیشن مارکس سمیت) اور اس کی پرنٹ کی ہوئی پہلی لائن کو کلید مانتا ہے | |
| `--base-url <url>` | اینڈ پوائنٹ (`ANTHROPIC_BASE_URL`) | Anthropic کا API |
| `--auth api-key\|bearer` | کلید `ANTHROPIC_API_KEY` (`x-api-key`) میں رکھ کر بھیجتا ہے، یا `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`، جو گیٹ ویز عموماً مانگتے ہیں) میں | `api-key` |
| `--model <model>` | ماڈل (`ANTHROPIC_MODEL`) | Claude Code کا ڈیفالٹ |

یہ سیٹنگز `config.toml` میں محفوظ ہوتی ہیں:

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

## یہ کیسے کام کرتا ہے

اکاؤنٹ کے ہر لانچ پر، معمول کی جانچ کے بعد اور Claude Code شروع ہونے سے پہلے:

1. ccam کلید پڑھتا ہے: `env:` ہو تو انوائرنمنٹ سے، اور `command:` ہو تو کمانڈ چلا کر، جسے 30 سیکنڈ کی مہلت ملتی ہے۔ کمانڈ ٹرمینل پر پاس ورڈ مانگ سکتی ہے، اور اس کا ایرر آؤٹ پٹ بھی ٹرمینل پر آتا ہے۔ کلید خالی ہو تو لانچ رک جاتا ہے، اور پیغام بتاتا ہے کہ کلید کہاں ملنی چاہیے تھی۔
2. پھر وہ انوائرنمنٹ میں پہلے سے موجود وہ سب ویری ایبلز ہٹا دیتا ہے جن سے طے ہوتا ہے کہ Claude Code کیسے سائن اِن کرے یا کون سا پرووائیڈر استعمال کرے:
   - کلیدیں اور ٹوکنز: `ANTHROPIC_API_KEY`، `ANTHROPIC_AUTH_TOKEN`، `CLAUDE_CODE_OAUTH_TOKEN`، `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`، `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`؛
   - اینڈ پوائنٹ: `ANTHROPIC_BASE_URL`، `ANTHROPIC_UNIX_SOCKET`، `ANTHROPIC_MODEL`؛
   - پرووائیڈر چننے والے ویری ایبلز: `CLAUDE_CODE_USE_BEDROCK`، `CLAUDE_CODE_USE_VERTEX`، `CLAUDE_CODE_USE_FOUNDRY`، `CLAUDE_CODE_USE_ANTHROPIC_AWS`، `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`، `CLAUDE_CODE_USE_MANTLE`، `CLAUDE_CODE_USE_GATEWAY`۔

   یوں آپ کے شیل میں کسی اور کام کے لیے سیٹ کی گئی کلید اس اکاؤنٹ تک نہیں پہنچ سکتی، اور کسی سبسکرپشن لاگ اِن کو اس اکاؤنٹ کی کلید پر ترجیح نہیں مل سکتی۔
3. آخر میں، اگر اینڈ پوائنٹ اور ماڈل دیے گئے ہوں تو وہ `ANTHROPIC_BASE_URL` اور `ANTHROPIC_MODEL` سیٹ کرتا ہے، اور کلید کو `ANTHROPIC_API_KEY` یا `ANTHROPIC_AUTH_TOKEN` میں رکھتا ہے۔

سبسکرپشن لاگ اِن والے اکاؤنٹس کو انوائرنمنٹ پہلے کی طرح جوں کا توں ملتا ہے۔ انٹرایکٹو سیشن میں Claude Code ایک بار پوچھ سکتا ہے کہ انوائرنمنٹ میں ملنے والی کلید استعمال کرے یا نہیں۔

## Setup-token اکاؤنٹس

`claude setup-token` Claude سبسکرپشن کا ایک طویل مدت والا ٹوکن پرنٹ کرتا ہے، ان کمپیوٹرز کے لیے جہاں آپ براؤزر سے سائن اِن نہیں کر سکتے۔ ccam ایسے ٹوکن سے بھی اکاؤنٹ شروع کر سکتا ہے:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

API key کی طرح ccam ٹوکن بھی محفوظ نہیں کرتا۔ وہ اسے ہر لانچ پر پڑھتا ہے، وہی انوائرنمنٹ ویری ایبلز ہٹانے کے بعد اسے اس Claude Code کو `CLAUDE_CODE_OAUTH_TOKEN` کے طور پر دیتا ہے۔

- استعمال کا اینڈ پوائنٹ ایسے ٹوکن کا جواب نہیں دیتا۔ `ccam usage` وہی دکھاتا ہے جو Claude Code نے اسٹیٹس لائن میں یا حد پر بتایا ہو، اور اس سے پہلے `usage not known yet`۔
- خودکار انتخاب اس اکاؤنٹ کو صرف تب لیتا ہے جب اس کا 5 گھنٹے کا استعمال معلوم ہو، اور صرف `--cross-org` یا `cross_org = true` کے ساتھ، کیونکہ ccam نہیں جان سکتا کہ ٹوکن کس کی سبسکرپشن کا ہے۔ `auto_switch` کسی سیشن کو اس اکاؤنٹ پر یا اس سے کبھی منتقل نہیں کرتا۔

## حفاظت اور خاص صورتیں

- کلید کبھی `config.toml`، کسی کیش یا کسی لاگ میں نہیں لکھی جاتی، اور `ccam --dry-run gw` بھی اسے نہیں پڑھتا: ڈرائی رن میں `command:` والا ذریعہ چلایا ہی نہیں جاتا۔ اس کے بجائے ڈرائی رن اینڈ پوائنٹ، ماڈل اور کلید کا ذریعہ دکھاتا ہے:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  جو پہلے سے موجود ویری ایبل لانچ ہٹا دیتا ہے، وہ شروع میں `env -u <name>` کی صورت میں نظر آتا ہے۔ اگر `env:` والے ذریعے کا ویری ایبل خالی ہو تو ڈرائی رن بھی اسی طرح ناکام ہوتا ہے جیسے لانچ ہوتا۔
- اکاؤنٹ شامل کرتے وقت `ccam add --api` فوراً جانچ لیتا ہے کہ `env:` والا ویری ایبل خالی تو نہیں، اور خالی ہو تو خبردار کرتا ہے؛ `command:` والا ذریعہ لانچ سے پہلے نہیں چلتا۔
- `ccam login` اور `ccam logout` API key اکاؤنٹ کے لیے انکار کر دیتے ہیں، کیونکہ اس کا کوئی لاگ اِن ہوتا ہی نہیں۔ `ccam doctor` اس کا اینڈ پوائنٹ اور کلید کا ذریعہ دکھاتا ہے، اور اگر کوئی `env:` ویری ایبل خالی ہو تو خبردار کرتا ہے۔
- `ccam usage` ایسے اکاؤنٹ کے لیے `no limits (API)` دکھاتا ہے۔ `ccam next --auto`، `--fallback` اور `ccam pick` صرف سبسکرپشن والے اکاؤنٹس میں سے چنتے ہیں، کیونکہ API key کی کوئی 5 گھنٹے یا ہفتہ وار حد نہیں ہوتی جس سے موازنہ ہو سکے۔
- اگر شیئر کی گئی `settings.json` میں `env` بلاک یا `apiKeyHelper` ہو تو وہ گروپ کے ہر اکاؤنٹ پر لاگو ہوتی ہے، API key اکاؤنٹس پر بھی۔ پرووائیڈر کی سیٹنگز شیئر کی گئی سیٹنگز سے باہر رکھیں، یا API key اکاؤنٹ کو ایسے گروپ میں رکھیں جو `settings` شیئر نہ کرتا ہو۔
- کلید یا ٹوکن اپنے اکاؤنٹ کے ساتھ ہی رہتا ہے: اس اکاؤنٹ کے سیشن کے اندر سے کوئی دوسرا اکاؤنٹ شروع کریں تو ccam اسے آگے نہیں دیتا۔

## متعلقہ صفحات

- [اکاؤنٹس شامل کرنا](/features/accounts)
- [اکاؤنٹ بدلنا](/features/launch)
- [کمانڈز کا حوالہ](/docs/commands)
