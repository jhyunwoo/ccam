---
title: "اکاؤنٹ بدلنا"
description: "ccam <name>، اکاؤنٹ کے نمبر، ccwork جیسے شارٹ کٹ یا ڈیش بورڈ سے کسی بھی اکاؤنٹ میں Claude Code شروع کریں۔ نام کے بعد کے آرگیومنٹس جوں کے توں claude کو جاتے ہیں۔"
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

اکاؤنٹ بدلنے کا مطلب ہے Claude Code کو اسی اکاؤنٹ سے شروع کرنا جو آپ چاہتے ہیں: `ccam work`، `ccam 2`، `ccwork` جیسا کوئی شارٹ کٹ، یا ڈیش بورڈ۔ نام کے بعد آپ جو کچھ لکھیں وہ جوں کا توں `claude` کو جاتا ہے، اس لیے ccam کو ہر اس جگہ استعمال کریں جہاں آپ `claude` لکھتے: ٹرمینل میں، اسکرپٹ میں یا pipe سے آنے والے اِن پٹ کے ساتھ۔ سیشن ختم ہونے تک اپنے ہی اکاؤنٹ پر رہتا ہے؛ گفتگو کسی دوسرے اکاؤنٹ پر لے جانی ہو تو [حد پر کام جاری رکھنا](/features/next) دیکھیں۔

## استعمال کا طریقہ

### اکاؤنٹ شروع کرنا

```sh
ccam work
ccam 2
ccam run work
```

`ccam work` اکاؤنٹ `work` سے Claude Code شروع کرتا ہے، اور `ccam 2` وہ اکاؤنٹ شروع کرتا ہے جس کا `ccam list` میں نمبر 2 ہے۔ `ccam work` کی لمبی شکل `ccam run work` ہے؛ نام کے بغیر `ccam run` فولڈر کا اکاؤنٹ یا ڈیفالٹ اکاؤنٹ شروع کرتا ہے ([نیچے](#without-an-account-name))۔ اکاؤنٹ کا نام `add`، `list`، `run` یا `usage` جیسا کسی ccam کمانڈ کا نام نہیں ہو سکتا، اس لیے `ccam <word>` کبھی مبہم نہیں ہوتا۔

### Claude Code کو آرگیومنٹس دینا

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

اکاؤنٹ کے نام کے بعد والے آرگیومنٹس ccam نہیں پڑھتا، بلکہ انہیں اسی ترتیب سے `claude` کو دے دیتا ہے۔ یوں `ccam work --resume` سے `work` اکاؤنٹ میں `claude --resume` چلتا ہے، اور `ccam work --help` Claude Code کی ہیلپ دکھاتا ہے۔ نام کے بعد `--` لکھنا اختیاری ہے۔ اسٹینڈرڈ اِن پٹ، ایگزٹ کوڈ اور سگنلز ویسے ہی کام کرتے ہیں جیسے `claude` کے ساتھ، اس لیے آپ pipe سے اِن پٹ بھیج سکتے ہیں اور اسکرپٹس سے بھی چلا سکتے ہیں۔

ccam اپنے آپشنز صرف اکاؤنٹ کے نام سے پہلے پڑھتا ہے: `--dry-run` اور `--fallback` (نیچے دیکھیں)؛ `--no-auto-switch`، جو `auto_switch` آن ہونے پر [سیشن کو اس کے اکاؤنٹ پر رکھتا ہے](/features/auto-switch#keep-one-session-on-its-account)؛ پہلے آرگیومنٹ کے طور پر `-v` یا `--version`، جو `ccam <version>` پرنٹ کرتا ہے؛ اور `-h` یا `--help`، جو `ccam --help` یا `ccam run --help` کی طرح ccam کی ہیلپ دکھاتا ہے۔ نام کے بعد ہر آرگیومنٹ Claude Code کا ہے، `--dry-run` اور `--help` بھی۔

### شارٹ کٹ کمانڈز

شارٹ کٹ کسی ایک اکاؤنٹ کی اپنی الگ کمانڈ ہوتی ہے، جیسے `work` کے لیے `ccwork`۔ `ccam add` اسے بنانے کی پیشکش کرتا ہے، اور بعد میں آپ `ccam shortcut` سے بھی بنا سکتے ہیں:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

اس کے بعد `ccwork --resume` وہی کرتا ہے جو `ccam work --resume` کرتا ہے۔ نام بدلنے، ہٹانے اور Windows کی تفصیل [شارٹ کٹ کمانڈز](/features/shortcuts) میں ہے۔

### ڈیش بورڈ

جب اسٹینڈرڈ اِن پٹ اور آؤٹ پٹ ٹرمینل ہوں تو بغیر آرگیومنٹس کے `ccam` [ڈیش بورڈ](/features/dashboard) کھولتا ہے، ورنہ `ccam list` پرنٹ کرتا ہے۔ کسی اکاؤنٹ پر جائیں (ایرو کیز سے، یا اس کا نمبر لکھ کر) اور اسے شروع کرنے کے لیے `Enter` دبائیں؛ `n` سب سے زیادہ گنجائش والا اکاؤنٹ شروع کرتا ہے، اور `o` سے آپ `--continue`، `--resume` یا دوسرے آرگیومنٹس چن سکتے ہیں۔ Claude Code شروع ہونے سے پہلے ڈیش بورڈ بند ہو جاتا ہے، اس لیے ٹرمینل پہلے اپنی اصل حالت میں آ جاتا ہے۔

### اکاؤنٹ کے نام کے بغیر

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

جب پہلا آرگیومنٹ `-` سے شروع ہو اور ccam کا اپنا کوئی فلیگ نہ ہو تو ccam اکاؤنٹ خود چن لیتا ہے اور سارے آرگیومنٹس Claude Code کو دے دیتا ہے۔ اگر موجودہ فولڈر کے لیے [`ccam folder`](/features/folder) سے کوئی اکاؤنٹ مقرر ہو تو وہی چلتا ہے، ورنہ ڈیفالٹ اکاؤنٹ: `ccam use` سے مقرر کیا گیا اکاؤنٹ، یا اگر آپ نے کوئی مقرر نہیں کیا تو سب سے کم نمبر والا اکاؤنٹ ([تفصیل](/docs/account-selection#starting-without-an-account-name))۔

`ccam use work` سے `work` ڈیفالٹ اکاؤنٹ بن جاتا ہے۔ `ccam folder work ~/code/company` سے `work` اس فولڈر اور اس کے اندر کے ہر فولڈر کا اکاؤنٹ بن جاتا ہے، ڈیفالٹ چاہے کوئی بھی ہو۔

### لانچ کا پیش منظر

```sh
ccam --dry-run work -p "fix the tests"
```

`--dry-run` وہ کمانڈ پرنٹ کرتا ہے جو ccam چلاتا، اور Claude Code شروع کیے بغیر ختم ہو جاتا ہے۔ یہ `ccam --dry-run work`، `ccam run --dry-run work` اور `ccam --dry-run` (فولڈر کے اکاؤنٹ یا ڈیفالٹ اکاؤنٹ کے لیے)، تینوں صورتوں میں کام کرتا ہے، اور `--dry-run` اور `--fallback` کسی بھی ترتیب سے لکھے جا سکتے ہیں۔

ڈرائی رن ایک ایسی لائن پرنٹ کرتا ہے جسے آپ شیل میں، یا Windows پر PowerShell میں، پیسٹ کر سکیں۔ لائن کے شروع میں وہ تبدیلیاں ہوتی ہیں جو لانچ انوائرنمنٹ میں کرتا ہے: `CLAUDE_CONFIG_DIR` اور `CCAM_PROFILE` ہمیشہ؛ ہٹائے جانے والے ویری ایبل کے لیے `env -u <name>` (جیسے انوائرنمنٹ میں پہلے سے موجود `CCAM_RELAY`)؛ اور [API key اکاؤنٹ](/features/api) کے لیے اس کا اینڈ پوائنٹ، اس کا ماڈل اور یہ کہ کلید کہاں سے آتی ہے (`ANTHROPIC_API_KEY="$WORK_KEY"`)، مگر خود کلید کبھی نہیں:

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

PowerShell والی لائن بعد میں ویری ایبلز کو پہلے جیسا کر دیتی ہے، جیسے شیل میں `VAR=x cmd` کرتا ہے، اور Claude Code کو اس کی کمانڈ لائن `Start-Process` کے ذریعے دیتی ہے، اس لیے Windows PowerShell 5.1 اور PowerShell 7 دونوں اسے ایک ہی طرح چلاتے ہیں۔ جب لانچ کسی ویری ایبل کو خالی قدر دیتا ہے تو اس کے نیچے ایک `#` لائن بتاتی ہے کہ 7.5 سے پہلے کا PowerShell ایسے ویری ایبل کو خالی چھوڑنے کے بجائے ہٹا دیتا ہے۔ npm سے انسٹال ہونے والے `claude.cmd` کے لیے لائن وہی `cmd.exe` کمانڈ چلاتی ہے جو لانچ استعمال کرتا ([نیچے](#safety-and-edge-cases))، اور جو آرگیومنٹ لانچ وہاں قبول نہ کرتا، اس پر ڈرائی رن بھی ناکام ہو جاتا ہے۔

### حد پر دوبارہ چلانا

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback` صرف `-p` اور `--print` والے رنز کے لیے ہے۔ جب اکاؤنٹ اپنی استعمال کی حد تک پہنچ جائے تو ccam وہی کمانڈ اس لاگ اِن اکاؤنٹ سے دوبارہ چلاتا ہے جس میں سب سے زیادہ گنجائش ہو، اور آگے صرف اسی رن کا آؤٹ پٹ دیتا ہے جو مکمل ہوا ([یہ کیسے فیصلہ کرتا ہے](/features/next#run-again-at-the-limit))۔ `-p` کے بغیر ccam رک جاتا ہے اور `ccam next --auto --continue` چلانے کو کہتا ہے۔

## یہ کیسے کام کرتا ہے

ccam سے لانچ کرنے پر Claude Code شروع ہونے میں تقریباً 4 ms زیادہ لگتے ہیں۔ اس دوران ccam `~/.config/ccam/config.toml` پڑھتا ہے، اکاؤنٹ ڈھونڈتا ہے، اکاؤنٹ فولڈر اور اس کے گروپس کے درمیان لنکس جانچتا ہے، گروپ کے MCP سرورز شامل کرتا ہے، سیشن ریکارڈ کرتا ہے اور پھر خود کو `claude` سے بدل دیتا ہے۔ اس وقت `CLAUDE_CONFIG_DIR` اکاؤنٹ فولڈر پر اور `CCAM_PROFILE` اکاؤنٹ کے نام پر سیٹ ہوتا ہے۔ اس کے بعد ccam کا کچھ بھی چلتا نہیں رہتا، جب تک آپ `relay` یا [`auto_switch`](/features/auto-switch) آن نہ کریں۔ ہر مرحلے کی تفصیل [ccam کیسے کام کرتا ہے](/docs/how-it-works#starting-claude-code) میں ہے۔

### Remote Control

`ccam work rc` (یا `ccam work remote-control`) اکاؤنٹ `work` میں Claude Code کا Remote Control شروع کرتا ہے۔ Remote Control سیشنز MCP سرورز صرف اکاؤنٹ کی `.claude.json` سے پڑھتے ہیں، اس لیے جب اکاؤنٹ MCP سرورز شیئر کرتا ہو تو ccam پہلے انہیں وہاں کاپی کرنے کی پیشکش کرتا ہے ([ccam کے ساتھ Remote Control استعمال کرنا](/guides/remote-control))۔

## حفاظت اور خاص صورتیں

- اگر شیل میں `CLAUDE_CODE_OAUTH_TOKEN`، `ANTHROPIC_API_KEY` یا `ANTHROPIC_AUTH_TOKEN` سیٹ ہو تو Claude Code اکاؤنٹ کے اپنے لاگ اِن کے بجائے وہ کلید یا ٹوکن استعمال کر سکتا ہے، اس لیے ccam شروع کرنے سے پہلے اسٹینڈرڈ ایرر پر خبردار کر دیتا ہے (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`)۔ ccam یہ ویری ایبلز صرف پڑھتا ہے؛ [API key اکاؤنٹ](/features/api) کے لیے انہیں صاف کر دیتا ہے۔
- نامعلوم نام یا نمبر پر ccam `no account "<name>"` کے ساتھ رک جاتا ہے اور `ccam list` دیکھنے کو کہتا ہے۔ اگر کوئی اکاؤنٹ ہی نہ ہو تو یہ `ccam add <name>` سے ایک اکاؤنٹ شامل کرنے کو کہتا ہے۔
- اگر کوئی شیئر کیا گیا راستہ عام فائل بن گیا ہو یا غلط جگہ سے لنک ہو تو ccam `stopped because of share link problems:` کے ساتھ رک جاتا ہے، مسائل کی فہرست دیتا ہے اور `ccam doctor --fix` چلانے کو کہتا ہے۔ لانچ کے دوران یہ کوئی ڈیٹا منتقل نہیں کرتا۔
- اگر اسی فولڈر میں کوئی ایسا Claude Code سیشن چل رہا ہو جو اس اکاؤنٹ کے ساتھ گفتگو کی ہسٹری شیئر کرتا ہے (ایک ہی گروپ)، تو ccam خبردار کرتا ہے کہ ہسٹری آپس میں مل سکتی ہے اور پوچھتا ہے `Run anyway? [y/N]`۔ فولڈرز کا موازنہ سمبولک لنکس کو ان کے اصل راستے میں بدل کر ہوتا ہے۔ اگر ٹرمینل نہ ہو (`/dev/null` سے آنے والا اسٹینڈرڈ اِن پٹ بھی ٹرمینل نہیں مانا جاتا)، یا کمانڈ پس منظر میں چلنے والی کسی job سے چلی ہو، تو ccam انتباہ دکھا کر آگے بڑھ جاتا ہے۔ نیا `-p` رن اپنی الگ گفتگو شروع کرتا ہے، اس لیے اسے کوئی انتباہ نہیں ملتا؛ `--version`، `--help` اور گفتگو نہ کھولنے والی ذیلی کمانڈز، جیسے `mcp`، `auth` یا `plugin`، جانچی ہی نہیں جاتیں۔
- `--dry-run` کے ساتھ ccam یہ سب چھوڑ دیتا ہے: MCP سنک، نئے سرور کی اطلاع، `mcp list` والا نوٹ، ہسٹری کی جانچ، سیشن کا نشان، ٹرمینل کا عنوان اور آخری استعمال کا وقت؛ اور exec بھی نہیں کرتا۔ شیئر لنکس یہ پھر بھی جانچتا ہے، اور کوئی لنک غائب ہو تو عام لانچ کی طرح اسے بنا دیتا ہے۔
- اگر `work` پہلے سے چل رہا ہو تو `ccam work rc` اس کی `.claude.json` کو نہیں چھیڑتا، یہ بات بتا دیتا ہے، اور Remote Control کو گروپ کے سرورز کے بغیر شروع کرتا ہے؛ سرورز کاپی کرنے کے لیے سیشن بند ہونے کے بعد اسے دوبارہ چلائیں۔ `--dry-run` کے ساتھ یہ پیغام تو پرنٹ کرتا ہے مگر نہ کچھ پوچھتا ہے نہ کاپی کرتا ہے۔
- `mcp_strategy = "sync"` کے ساتھ اگر سنک ناکام ہو جائے تو ccam `ccam: MCP sync failed (launching anyway): …` پرنٹ کرتا ہے اور Claude Code انہی سرورز کے ساتھ شروع ہوتا ہے جو اس کے پاس پہلے سے تھے۔
- Windows پر npm کا انسٹال کیا ہوا `claude.cmd` چلانے کے لیے ccam `cmd.exe` استعمال کرتا ہے؛ اس کا پورا راستہ اور ہر آرگیومنٹ کوٹس میں بند ہوتا ہے تاکہ `cmd.exe` ان میں سے کسی کو اپنا syntax نہ سمجھے (`&`، `%PATH%`)۔ لائن بریک والا آرگیومنٹ اس طرح نہیں بھیجا جا سکتا، اس لیے ccam اسے قبول نہیں کرتا اور Claude Code کا نیٹو ورژن انسٹال کرنے کا مشورہ دیتا ہے۔

## متعلقہ صفحات

- [شارٹ کٹ کمانڈز](/features/shortcuts)
- [فولڈر کے حساب سے اکاؤنٹس](/features/folder)
- [ڈیش بورڈ](/features/dashboard)
- [ccam کیسے کام کرتا ہے](/docs/how-it-works)
- [ccam کے ساتھ Remote Control استعمال کرنا](/guides/remote-control)
- [کمانڈز کا حوالہ](/docs/commands)
