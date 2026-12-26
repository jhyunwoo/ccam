---
title: "ccam انسٹال کریں"
metaTitle: "ccam کو Linux، macOS اور Windows پر انسٹال کریں"
description: "ccam کو Linux، macOS یا Windows پر ایک کمانڈ، Homebrew، .deb یا go install سے انسٹال اور ccam update سے اپ ڈیٹ کریں۔ پہلے Claude Code انسٹال ہونا ضروری ہے۔"
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

ccam آپ کے لیے Claude Code شروع کرتا ہے، اس لیے پہلے [Claude Code](https://docs.claude.com/en/docs/claude-code/overview) انسٹال کریں اور دیکھ لیں کہ `claude --version` چلتا ہے۔

Linux یا macOS پر ٹرمینل میں یہ چلائیں:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

اسکرپٹ آپ کے سسٹم کے لیے ریلیز ڈاؤن لوڈ کرتا ہے، اس کا SHA-256 چیک سم جانچتا ہے اور `ccam` کو `~/.local/bin` میں رکھ دیتا ہے۔ بعد میں آپ جو شارٹ کٹ کمانڈز چنیں گے، جیسے `ccwork`، ccam انہیں بھی اسی فولڈر میں بناتا ہے۔ اگر یہ فولڈر آپ کے `PATH` میں نہ ہو تو اسکرپٹ وہ لائن دکھا دیتا ہے جو `~/.bashrc` یا `~/.zshrc` میں شامل کرنی ہے۔

Windows پر یہ PowerShell میں چلائیں:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

یہ `ccam_windows_<arch>.zip` ڈاؤن لوڈ کرتا ہے، اس کا SHA-256 چیک سم جانچتا ہے اور `ccam.exe` کو `%USERPROFILE%\.local\bin` میں رکھتا ہے۔ Claude Code کا انسٹالر بھی `claude.exe` اسی فولڈر میں رکھتا ہے۔ اگر یہ فولڈر ابھی آپ کے یوزر `PATH` میں نہ ہو تو اسکرپٹ اسے شامل کر دیتا ہے اور `%USERPROFILE%\bin` جیسے اندراجات کو نہیں چھیڑتا۔ اس کے بعد نیا ٹرمینل کھولیں۔

## معاون سسٹمز

- x86-64 اور ARM64 پر Linux: Ubuntu، Debian، Fedora، Arch، Alpine اور دوسری ڈسٹری بیوشنز۔ بائنری اسٹیٹک ہے، اسے کسی اور پیکیج کی ضرورت نہیں۔
- Apple silicon اور Intel پر macOS۔
- x86-64 اور ARM64 پر Windows 10 اور 11، PowerShell، Windows Terminal یا Git Bash میں:
  - شیئر کیے گئے فولڈرز Developer Mode کے بغیر بھی کام کرتے ہیں۔
  - شیئر کی گئی فائلوں (`settings.json`، `CLAUDE.md`، `history.jsonl`) کے لیے Developer Mode ضروری ہے (Settings > System > For developers)، کیونکہ Windows فائلوں کے لنک صرف اسی موڈ میں، یا ایڈمنسٹریٹر کو، بنانے دیتا ہے؛ دیکھیں [Windows پر شیئرنگ](/features/share#on-windows)۔
  - Developer Mode کے بغیر پہلا `ccam add` صرف MCP سرورز اور ایکسٹینشنز کے ساتھ `default` گروپ بناتا ہے، اور بتا دیتا ہے کہ Developer Mode آن ہونے کے بعد باقی چیزیں کیسے شامل کریں۔
- WSL کے اندر ccam ویسے ہی کام کرتا ہے جیسے کسی بھی دوسرے Linux سسٹم پر۔

## انسٹال کرنے کے دوسرے طریقے

**Homebrew۔** macOS اور Linux پر:

```sh
brew install jhyunwoo/tap/ccam
```

`ccwork` جیسے شارٹ کٹس پھر بھی `~/.local/bin` میں بنتے ہیں، اس لیے یہ فولڈر آپ کے `PATH` میں ہونا چاہیے۔ `brew upgrade` کے بعد بھی وہ چلتے رہتے ہیں۔

**Debian اور Ubuntu پیکیج۔** [ریلیزز کے صفحے](https://github.com/jhyunwoo/ccam/releases) سے `ccam_<version>_linux_amd64.deb` ڈاؤن لوڈ کر کے انسٹال کریں:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

یہ پیکیج `/usr/bin/ccam` انسٹال کرتا ہے۔

**سورس سے۔** Go 1.26 یا اس سے نئے ورژن کے ساتھ:

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

اگر آپ کوئی ریلیز ٹیگ (`@latest` یا `@vX.Y.Z`) انسٹال کریں تو ccam وہی ورژن بتاتا ہے، اور `ccam update` اور ڈیش بورڈ کی اپ ڈیٹ والی پیشکش دونوں کام کرتے ہیں۔ `@main` سے، یا کسی ٹیگ کے بعد کی کمٹس والے لوکل checkout سے بنی بائنری اپنا ورژن `dev` بتاتی ہے، اور `ccam update` اسے تب تک اپ ڈیٹ نہیں کرتا جب تک آپ `--version` نہ دیں۔

**کوئی خاص ورژن۔** `CCAM_VERSION` سیٹ کریں:

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## شیل کمپلیشن

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

کمپلیشن `ccam` کی ہر کمانڈ اور ہر آپشن پر کام کرتی ہے، اور اکاؤنٹس کے نام بھی مکمل کرتی ہے۔

## Claude Code پلگ اِن

ccam سے پورا فائدہ اٹھانے کے لیے ccam پلگ اِن انسٹال کریں۔ استعمال کی حد پر اطلاع اور حد کا ریکارڈ، `/ccam:switch`، [اکاؤنٹ کی خودکار تبدیلی](/features/auto-switch) اور Claude کا [`ccam agent`](/features/agent) استعمال کرنا، ان سب کے لیے یہی پلگ اِن چاہیے۔ یہ خود Claude Code کو بھی ccam استعمال کرنا سکھاتا ہے: کس اکاؤنٹ میں گنجائش ہے یہ دیکھنا، `ccam pick` سے مختلف اکاؤنٹس پر متوازی `claude -p` ورکرز شروع کرنا، اور `ccam ext` سے یہ بتانا کہ کوئی اسکل یا MCP سرور کیوں غائب ہے۔ اسے Claude Code کے اندر انسٹال کریں:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

پلگ اِن یہ چیزیں شامل کرتا ہے:

- ایک اسکل، جو لاگ اِن کرنے یا فائلیں منتقل کرنے والی کمانڈز تجویز تو کرتی ہے مگر خود کبھی نہیں چلاتی؛
- کمانڈز `/ccam:usage`، `/ccam:ext` اور `/ccam:switch`؛
- اسکل `/ccam:agent-driven-development`، جو پلان کے کام اور ان کے جائزے [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts) سے چلاتی ہے، تاکہ پلان کا استعمال آپ کے دوسرے اکاؤنٹس پر پڑے (اگر آپ کے پاس پلگ اِن پہلے سے ہے تو [اسے اپ ڈیٹ کریں](/docs/skills#3-update-or-remove))؛
- دو ہُکس ([تفصیل](/features/next#inside-claude-code))۔ جب کوئی سیشن استعمال کی حد پر رک جائے تو پہلا ہُک ٹرمینل میں اطلاع دکھاتا ہے؛ اگر Linux یا macOS پر [`auto_switch`](/features/auto-switch) آن ہو تو ccam پھر اس سیشن کو کسی ایسے دوسرے اکاؤنٹ پر لے جاتا ہے جس میں گنجائش ہو۔ دوسرے ہُک کی بدولت `/ccam:switch [account]` گفتگو کسی دوسرے اکاؤنٹ کے حوالے کر سکتا ہے۔

ہُکس `ccam` چلاتے ہیں، اس لیے اسے اس `PATH` میں ہونا چاہیے جو Claude Code کو نظر آتا ہے۔ پلگ اِن ایک بار انسٹال کرنا کافی ہے: جو اکاؤنٹس کسی گروپ کے ذریعے ایکسٹینشنز اور `settings.json` شیئر کرتے ہیں، جیسے `default` گروپ کے اکاؤنٹس، وہ سب اسے لوڈ کر لیتے ہیں۔ کون سے اکاؤنٹس اسے لوڈ کرتے ہیں، یہ `ccam ext` دکھاتا ہے۔

[اسکلز اور پلگ اِنز](/docs/skills) میں ہر اسکل اور کمانڈ کی وضاحت ہے: وہ کیا کرتی ہے، کب استعمال کریں اور Claude سے کیا کہیں۔

## ایجنٹس پین

`ccam-agents` پلگ اِن گفتگو کے ساتھ ایک پین شامل کرتا ہے۔ یہ پین دکھاتا ہے کہ اس سیشن کے لیے کون کام کر رہا ہے، ایک ٹری کی صورت میں، اسی ترتیب سے جس میں رنز شروع ہوئے۔ پہلی لائن مرکزی سیشن کی ہے: اگر کسی [`ccam agent`](/features/agent#watching-agents) رن نے اس کا اکاؤنٹ بتایا ہو تو اکاؤنٹ کے ساتھ، پھر `working` یا `idle`، اور حالت کے لحاظ سے رنز کی گنتی۔ اس کے نیچے وہ `ccam agent` رنز ہیں جو اس سیشن نے شروع کیے اور Claude Code کے اپنے subagents (Agent ٹول) ہیں۔ ہر قطار میں اس کی حالت ہوتی ہے (چلتے وقت اسپنر، پھر `✓` مکمل، `✗` ناکام، `■` روکا گیا)، ccam ایجنٹ کا اکاؤنٹ، کتنی دیر سے چل رہا ہے اور اس کا کام۔ جو رن کسی دوسرے رن کے بعد آگے چلتا ہے، چاہے حد پر کسی دوسرے اکاؤنٹ سے یا `--resume` سے، وہ اس رن کے نیچے لٹکتا ہے جسے وہ آگے بڑھا رہا ہے۔ جو رن حد پر آگے چلا اس پر `↪` ہوتا ہے، اور اس کے آگے چلنے والے رن کا عنوان `after limit` اور نیا اکاؤنٹ ہوتا ہے؛ resume پر `↻` کا نشان لگتا ہے۔ چوڑے پین میں ہر قطار میں ایک مشترکہ محور پر ٹائم بار بھی ہوتا ہے۔ ختم ہو چکے رنز قطاروں سے زیادہ ہو جائیں تو سب سے پرانے `… <n> earlier finished` میں سمٹ جاتے ہیں۔ جب تک دونوں میں سے کسی بھی قسم کا کوئی رن چل رہا ہو، اسٹیٹس لائن میں `ccam: <n> agent(s) running` لکھا ہوتا ہے۔ اسے Claude Code کے اندر انسٹال کریں:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

اس کے لیے ایسا Claude Code ورژن چاہیے جو mods چلاتا ہو (2.1.336 کے ساتھ آزمایا گیا) اور `PATH` میں `ccam` ہونا چاہیے۔ ccam پرانا ہو تو پین `This needs a newer ccam: run ccam update.` کہتا ہے، اور `PATH` میں `ccam` نہ ہو تو `ccam was not found on the PATH.` کہتا ہے۔ پین اس سیشن کے پہلے رن پر، کسی بھی قسم کے، ایک بار خود کھلتا ہے، اور صرف تب جب ٹرمینل کم از کم 144 کالم چوڑا ہو۔ `/ccam-agents` اسے کسی بھی چوڑائی پر کھول دیتا ہے۔ یہ صرف اس سیشن کے رنز دکھاتا ہے: جو سیشن کسی دوسرے پروسیس میں چلا گیا، جیسا [`auto_switch`](/features/auto-switch) اور relay کرتے ہیں، اس کے ایجنٹس نظر نہیں آتے، اور teammates یا workflow agents بھی نہیں۔ Claude Code کے subagent کی قطار اتنی دیر رہتی ہے جتنی دیر Claude Code پروسیس چلتا ہے، اس لیے `/clear` اسے رکھتا ہے، اور Claude Code دوبارہ شروع کرنے پر وہ ختم ہو جاتی ہے۔

## انسٹالیشن جانچیں

```sh
ccam version
ccam doctor
```

`ccam doctor` جانچتا ہے کہ Claude Code مل رہا ہے اور ہر اکاؤنٹ کا فولڈر، لنک اور لاگ اِن ٹھیک ہے۔ اس کے بعد [ابتدائی سیٹ اپ](/docs/quick-start) پر آگے بڑھیں۔

## اپ ڈیٹ کرنا

```sh
ccam update --check
ccam update
```

`ccam update --check` صرف یہ بتاتا ہے کہ کوئی نئی ریلیز آئی ہے یا نہیں۔ `ccam update` آپ کے سسٹم کے لیے ریلیز ڈاؤن لوڈ کرتا ہے، اس کا SHA-256 چیک سم ریلیز کی `checksums.txt` سے ملاتا ہے اور پھر `ccam` فائل کو ایک ہی قدم میں بدل دیتا ہے۔ چیک سم نہ ملے تو کچھ نہیں بدلتا۔ `ccwork` جیسے شارٹ کٹس ccam ہی کے لنک ہیں، اس لیے وہ فوراً نیا ورژن چلانے لگتے ہیں۔

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

ڈیش بورڈ (ٹرمینل میں بغیر آرگیومنٹس کے `ccam`) بھی ہر بار کھلنے پر نئی ریلیز دیکھتا ہے اور اگر کوئی ہو تو اسے انسٹال کرنے کی پیشکش کرتا ہے: `U` دبائیں اور تصدیق کریں۔ کوئی اور کمانڈ اپ ڈیٹس نہیں دیکھتی، اور ccam آپ سے پوچھے بغیر کبھی اپ ڈیٹ نہیں ہوتا۔ کوئی خاص ریلیز انسٹال کرنی ہو، چاہے وہ پرانی ہی کیوں نہ ہو، تو `--version` دیں۔ `ccam --dry-run update` کچھ بدلے بغیر دکھاتا ہے کہ کیا ڈاؤن لوڈ ہوگا اور کیا بدلا جائے گا۔

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

انسٹال اسکرپٹ دوبارہ چلانے سے بھی `~/.local/bin` والی کاپی اپ ڈیٹ ہو جاتی ہے۔ اگر آپ نے ccam کسی ریلیز ٹیگ سے `go install` کے ذریعے بنایا تھا تو `ccam update` چلائیں یا وہی `go install` کمانڈ دوبارہ چلا دیں۔

**Windows۔** `ccam update` Windows والی `.zip` ڈاؤن لوڈ کرتا ہے۔ Windows پر چلتا ہوا پروگرام بدلا نہیں جا سکتا، اس لیے اپ ڈیٹ پرانی بائنری کا نام بدل کر `ccam.exe.old` کر دیتی ہے، جسے اگلی اپ ڈیٹ حذف کر دیتی ہے؛ اگر کوئی سیشن ابھی کسی پچھلی `ccam.exe.old` سے چل رہا ہو تو نام `ccam.exe.old-<time>` رکھا جاتا ہے۔ جو شارٹ کٹس ہارڈ لنک ہیں وہ اس کے فوراً بعد نئے بن جاتے ہیں۔ `install.ps1` دوبارہ چلانا بھی اسی طرح کام کرتا ہے، چاہے کوئی Claude Code سیشن ابھی پرانی بائنری سے چل رہا ہو، اور ہارڈ لنک والے شارٹ کٹس نئے بنانے پر یہ `OK 2 shortcuts now run the new ccam` پرنٹ کرتا ہے۔

**Homebrew۔** Homebrew کے انسٹال کیے ہوئے ccam کو `ccam update` نہیں چھیڑتا اور یہ کام Homebrew پر چھوڑ دیتا ہے۔ اسے یوں اپ ڈیٹ کریں:

```sh
brew upgrade ccam
```

**Debian اور Ubuntu پیکیج۔** apt کے انسٹال کیے ہوئے `/usr/bin/ccam` کو `ccam update` نہیں بدلتا، بلکہ اس کی جگہ یہ مراحل دکھا دیتا ہے: [ریلیزز کے صفحے](https://github.com/jhyunwoo/ccam/releases) سے نئی `ccam_<version>_linux_amd64.deb` ڈاؤن لوڈ کریں اور پرانی کے اوپر انسٹال کر دیں:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## اَن انسٹال کرنا

`ccam uninstall` چلانے سے ccam اور اس کی بنائی ہوئی ہر چیز ہٹ جاتی ہے۔ پہلے یہ فہرست دکھاتا ہے کہ کیا کچھ ہٹے گا، پھر آپ سے پوچھتا ہے:

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall` صرف یہ فہرست دکھاتا ہے اور کچھ نہیں ہٹاتا۔ اس کے بغیر `ccam uninstall` یہ کرتا ہے:

- ہر اکاؤنٹ اسی طرح ہٹتا ہے جیسے `ccam remove` ہٹاتا ہے۔ ccam کے فولڈرز میں موجود اکاؤنٹ پہلے لاگ آؤٹ ہوتا ہے، پھر اپنے فولڈر سمیت حذف ہو جاتا ہے، اور اس کے ساتھ اس کی گفتگو کی ہسٹری اور سیٹنگز بھی۔
- جو `~/.claude` فولڈر آپ نے [امپورٹ کیا تھا](/docs/commands) وہ سادہ `claude` کے لیے اپنی جگہ پر رہتا ہے۔ اگر وہ کسی گروپ میں ہو تو اسے ہر شیئر کی ہوئی چیز کی کاپی واپس مل جاتی ہے۔ اس کی `settings.json` سے ccam کی اسٹیٹس لائن ہٹ جاتی ہے، اور اگر ccam نے کوئی اسٹیٹس لائن لپیٹ رکھی تھی تو وہ واپس آ جاتی ہے۔ اگر اس میں ccam پلگ اِن ہو تو ccam وہ `/plugin uninstall` کمانڈ پرنٹ کرتا ہے جو آپ کو Claude Code میں چلانی ہے۔
- شارٹ کٹ کمانڈز، `~/.config/ccam`، `~/.local/share/ccam` (ccam کے ٹریش سمیت) اور `~/.local/state/ccam` حذف ہو جاتے ہیں، اور آخر میں خود `ccam` کمانڈ۔

اگر کوئی اکاؤنٹ چل رہا ہو تو ccam آگے نہیں بڑھتا؛ پہلے اس کے Claude Code سیشنز بند کریں۔ apt کا انسٹال کیا ہوا `/usr/bin/ccam` باقی رہتا ہے؛ اسے بعد میں `sudo apt remove ccam` سے ہٹائیں۔ Homebrew کا انسٹال کیا ہوا ccam بھی باقی رہتا ہے: `brew uninstall ccam`۔ Windows پر چلتا ہوا پروگرام خود کو حذف نہیں کر سکتا، اس لیے `ccam uninstall` آخر میں `ccam.exe` ہٹانے والی `Remove-Item` کمانڈ پرنٹ کر دیتا ہے۔
