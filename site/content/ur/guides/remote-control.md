---
title: "ccam کے ساتھ Remote Control استعمال کرنا"
description: "ccam <name> rc سے کسی بھی اکاؤنٹ میں Claude Code کا Remote Control چلائیں: لاگو آپشنز، ccam شیئر شدہ MCP سرورز کاپی کرنے کا کیوں پوچھتا ہے، اور مسائل کا حل۔"
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc` سے Claude Code کا Remote Control `work` اکاؤنٹ میں شروع ہوتا ہے، اور پھر آپ اس کمپیوٹر پر چلنے والے سیشنز claude.ai/code یا Claude کی موبائل ایپ سے کنٹرول کر سکتے ہیں۔ یہ بالکل `claude rc` کی طرح کام کرتا ہے، فرق صرف ایک ہے: اگر اکاؤنٹ MCP سرورز شیئر کرتا ہو تو ccam ایک بار پوچھتا ہے کہ کیا انہیں اکاؤنٹ کی `.claude.json` میں کاپی کر دیا جائے۔ وجہ یہ ہے کہ Remote Control کے سیشنز سرورز صرف اسی فائل سے پڑھتے ہیں۔

## اسے شروع کریں

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc` سے Remote Control `work` اکاؤنٹ میں شروع ہوتا ہے، اور `ccam 2 rc` سے اس اکاؤنٹ میں جس کا نمبر `ccam list` میں 2 ہے۔ `rc` کا پورا نام `remote-control` ہے۔ [شارٹ کٹ](/features/shortcuts) بھی اسی طرح کام کرتا ہے: `ccwork rc` وہی ہے جو `ccam work rc`۔ کمانڈ اس فولڈر میں چلائیں جس میں کام کرنا ہے، پھر claude.ai/code یا Claude ایپ کھولیں۔ وہاں وہی Claude اکاؤنٹ سائن اِن ہونا چاہیے جس سے `work` لاگ اِن ہے۔

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

`rc` کے بعد لکھے آپشنز جوں کے توں Remote Control کو ملتے ہیں: `--name laptop` اس سیشن کا نام رکھتا ہے جو claude.ai/code میں نظر آتا ہے، اور `--spawn worktree` ہر نیا سیشن اس کے اپنے git worktree میں شروع کرتا ہے ([Remote Control کے آپشنز](#remote-control-options))۔

```sh
ccam --dry-run work rc
```

اکاؤنٹ سے پہلے `--dry-run` لکھیں تو ccam کمانڈ چلانے کے بجائے صرف اسے پرنٹ کرتا ہے ([ccam کے آپشنز](#ccam-options-and-settings))۔

## آپشنز

یہاں دو طرح کے آپشنز ملتے ہیں۔ ccam کے اپنے آپشنز اکاؤنٹ کے نام سے پہلے لکھے جاتے ہیں یا ccam کی سیٹنگز میں رہتے ہیں۔ Remote Control کے آپشنز `rc` کے بعد آتے ہیں اور جوں کے توں Claude Code تک پہنچتے ہیں۔

### ccam کے آپشنز اور سیٹنگز

| آپشن یا سیٹنگ | کام | ڈیفالٹ |
| --- | --- | --- |
| `--dry-run` (اکاؤنٹ سے پہلے) | انوائرنمنٹ اور کمانڈ پرنٹ کرتا ہے، اور MCP کا نوٹس ہو تو وہ بھی۔ نہ کچھ پوچھتا ہے، نہ کاپی کرتا ہے | بند |
| `~/.config/ccam/config.toml` میں سب سے اوپر `mcp_strategy = "sync"` | ہر لانچ سے پہلے گروپ کے سرورز `.claude.json` میں کاپی کرتا ہے، چاہے Remote Control ہو یا نہیں، اس لیے ccam کبھی کچھ نہیں پوچھتا | `"flag"` |
| `ccam group leave <group> work` | اکاؤنٹ کو اس گروپ سے نکالتا ہے جس کے ساتھ وہ MCP شیئر کرتا ہے۔ گروپ کے سرورز اکاؤنٹ کی `.claude.json` میں اس کے اپنے سرورز بن کر کاپی ہو جاتے ہیں، اس لیے Remote Control کو مل جاتے ہیں اور ccam کچھ نہیں پوچھتا؛ `--fresh` کے ساتھ اکاؤنٹ صرف اپنے سرورز سے شروع ہوتا ہے | `default` میں |

اگر اکاؤنٹ MCP سرورز شیئر کرتا ہو اور اس کی `.claude.json` میں گروپ کی تازہ فہرست نہ ہو، یا کاپی کیا ہوا کوئی سرور اس میں سے غائب ہو گیا ہو، تو ccam پوچھتا ہے: `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`۔ `y` پر سرورز کاپی ہو جاتے ہیں؛ `N` یا Enter پر Remote Control ان کے بغیر شروع ہوتا ہے۔

### Remote Control کے آپشنز

`rc` کے بعد کی ہر چیز Claude Code کی ہے۔ نیچے Claude Code 2.1.304 میں `claude remote-control` کے آپشنز ہیں؛ آپ کے ورژن کی فہرست `ccam work rc --help` پرنٹ کرتا ہے۔

| آپشن | کام |
| --- | --- |
| `--name <name>` | claude.ai/code میں نظر آنے والا سیشن کا نام |
| `--remote-control-session-name-prefix <prefix>` | خود بننے والے سیشن ناموں کا سابقہ (ڈیفالٹ: ہوسٹ کا نام) |
| `-c`، `--continue` | اس سیشن سے دوبارہ جڑتا ہے جو Remote Control نے اس فولڈر کے لیے آخری بار ریکارڈ کیا تھا، اگر وہ تقریباً 4 گھنٹے کے اندر کا ہو |
| `--session-id <id>` | کسی خاص سیشن سے دوبارہ جڑتا ہے |
| `--permission-mode <mode>` | نئے سیشنز کا اجازتوں کا موڈ: `acceptEdits`، `auto`، `bypassPermissions`، `default`، `dontAsk` یا `plan` |
| `--spawn <mode>` | `same-dir` (ڈیفالٹ)، `worktree` (ہر سیشن کا اپنا git worktree) یا `session` (ایک ہی سیشن؛ وہ ختم ہو تو Remote Control بھی بند ہو جاتا ہے) |
| `--capacity <N>` | `same-dir` اور `worktree` موڈ میں ایک ساتھ چلنے والے سیشنز کی زیادہ سے زیادہ تعداد (ڈیفالٹ 32) |
| `--[no-]create-session-in-dir` | شروع ہوتے ہی موجودہ فولڈر میں پہلا سیشن بناتا ہے (ڈیفالٹ: آن) |
| `--[no-]chrome` | نئے سیشنز میں Claude in Chrome (ڈیفالٹ: بند) |
| `-d`، `--debug`، `--debug-file <path>`، `-v`، `--verbose` | ڈیبگ اور تفصیلی آؤٹ پٹ |

ccam بھی Claude Code کی کمانڈ اسی طرح پڑھتا ہے جیسے Claude Code خود پڑھتا ہے، یعنی آپشنز کو ان کی قدروں سمیت چھوڑتا جاتا ہے۔ اسی لیے `ccam work rc --name laptop` اور `ccam work --model opus rc` دونوں Remote Control شروع کرتے ہیں۔ جس آپشن کو ccam نہیں پہچانتا، اسے وہ بغیر قدر کا آپشن سمجھتا ہے؛ اس لیے احتیاطاً `rc` اکاؤنٹ کے نام کے فوراً بعد لکھیں۔

## ccam کیا کرتا ہے

لانچ کے مراحل وہی ہیں جو ہمیشہ ہوتے ہیں ([اکاؤنٹ بدلنا](/features/launch))، بس MCP والے مرحلے میں ایک فرق ہے:

<!-- motion:launch-rc -->

1. ccam اکاؤنٹ ڈھونڈتا ہے، اس کے شیئر لنکس جانچتا ہے اور `claude` کا راستہ معلوم کرتا ہے، جیسے ہر لانچ میں کرتا ہے۔
2. وہ دیکھتا ہے کہ کمانڈ `rc` یا `remote-control` ہے، اس لیے `--mcp-config` شامل نہیں کرتا۔
3. اگر اکاؤنٹ MCP سرورز شیئر کرتا ہو تو ccam گروپ کی `mcp.json` کو `~/.local/state/ccam/mcp/work/` میں رکھے `sync-stamp` سے ملاتا ہے، اور دیکھتا ہے کہ گروپ کا ہر سرور اب بھی `.claude.json` میں موجود ہے یا نہیں۔ اگر `.claude.json` میں پہلے سے تازہ سرورز ہوں، یا گروپ کے پاس کوئی سرور ہی نہ ہو، تو وہ سیدھا قدم 6 پر چلا جاتا ہے۔
4. ورنہ وہ ان سرورز کے نام بتاتا ہے جو سیشنز کو نہیں ملیں گے:

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. `y` پر ccam پہلے `.claude.json` کا بیک اپ بناتا ہے، پھر Claude Code کا اپنا لاک لے کر گروپ کے سرورز `mcpServers` میں شامل کرتا ہے، اور اکاؤنٹ کے باقی سرورز رہنے دیتا ہے۔ اگر اکاؤنٹ کا اپنا کوئی سرور گروپ کے کسی سرور کا ہم نام ہو تو ccam اکاؤنٹ والا سرور رکھتا ہے اور یہ بات بتا دیتا ہے۔ `N` پر، ٹرمینل نہ ہونے پر، یا اکاؤنٹ کے چلتے ہوئے وہ کچھ نہیں بدلتا اور یہی بتاتا ہے:

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. وہ سیشن ریکارڈ کرتا ہے، `CLAUDE_CONFIG_DIR` کو اکاؤنٹ فولڈر پر سیٹ کرتا ہے اور `exec` کے ذریعے خود کو `claude rc` سے بدل دیتا ہے۔

اس کے بعد Remote Control ایک سرور کی طرح چلتا رہتا ہے۔ وہ آپ کے لیے جو بھی سیشن شروع کرتا ہے، وہ اسی پروسیس کا چائلڈ ہوتا ہے، اس لیے `work` اکاؤنٹ میں چلتا ہے: `work` کے لاگ اِن، سیٹنگز اور گفتگو کی ہسٹری کے ساتھ، اور اس کا خرچ `work` کی استعمال کی حد میں گنا جاتا ہے۔ جب تک ccam کا شروع کیا ہوا Remote Control سرور چل رہا ہو، ccam اکاؤنٹ کو چلتا ہوا مانتا ہے۔ سادہ `claude remote-control` سے شروع ہونے والا سرور صرف تب گنا جاتا ہے جب اس میں سیشنز ہوں؛ جس سرور میں ابھی کوئی سیشن نہیں، اسے ccam دیکھ نہیں سکتا۔

ڈرائی رن میں یہ فرق صاف نظر آتا ہے۔ عام لانچ گروپ کے سرورز ایک آرگیومنٹ میں ساتھ لے جاتا ہے، Remote Control نہیں لے جاتا:

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## یہ اس طرح کیوں کام کرتا ہے

**Remote Control آپشن `--mcp-config` قبول نہیں کرتا۔** عام لانچ میں ccam گروپ کے سرورز `--mcp-config=<path>` کی صورت میں Claude Code کو دیتا ہے اور Claude Code کی فائلوں میں کبھی کچھ نہیں لکھتا۔ `claude remote-control` یہ آپشن نہ اپنی کمانڈ کے نام سے پہلے مانتا ہے، نہ بعد میں۔ اسی لیے ccam 0.6.0 سے پہلے، MCP سرورز شیئر کرنے والے ہر اکاؤنٹ میں `ccam work rc` ناکام ہو جاتا تھا۔ اب ccam یہ آپشن شامل ہی نہیں کرتا۔

**اس کے سیشنز سرورز صرف `.claude.json` سے پڑھتے ہیں۔** Remote Control کے شروع کیے ہوئے سیشنز کو کمانڈ لائن کے آپشنز نہیں ملتے۔ یوزر MCP سرورز انہیں صرف ایک جگہ ملتے ہیں: اکاؤنٹ کی `.claude.json` میں۔ اسی فائل میں اکاؤنٹ کے لاگ اِن کی تفصیلات اور ہر فولڈر کی حالت بھی ہوتی ہے، اس لیے ccam اسے `settings.json` کی طرح کسی شیئر شدہ کاپی سے لنک نہیں کر سکتا۔ سیشنز تک شیئر شدہ فہرست پہنچانے کا ایک ہی طریقہ ہے: سرورز اس فائل میں کاپی کیے جائیں۔

**ccam لکھنے سے پہلے پوچھتا ہے۔** ڈیفالٹ فلیگ والی حکمتِ عملی میں ccam لانچ کے وقت `.claude.json` کو ہاتھ نہیں لگاتا۔ Remote Control واحد لانچ ہے جس میں ccam کو وہاں لکھنا پڑتا ہے، اس لیے وہ پہلے پوچھتا ہے، بیک اپ رکھتا ہے اور `mcpServers` کے سوا کسی چیز کو نہیں چھیڑتا۔ (لانچ کے علاوہ MCP شیئرنگ چھوڑنا یا اس میں شامل ہونا اور `ccam mcp import` بھی وہاں لکھتے ہیں، اور ان کے منصوبوں میں یہ بات لکھی ہوتی ہے۔)

**اکاؤنٹ چل رہا ہو تو ccam کچھ نہیں لکھتا۔** سیشن کے دوران Claude Code اپنی `.claude.json` کو بار بار نئے سرے سے لکھتا ہے، اس لیے باہر سے کی گئی تبدیلی یا تو ضائع ہو جاتی یا اس پر کچھ اور لکھ دیا جاتا۔ اسی لیے اکاؤنٹ کا کوئی بھی سیشن چل رہا ہو تو ccam کاپی نہیں کرتا، چاہے وہ کوئی دوسرا Remote Control سرور ہو یا ccam کے بغیر شروع کیا گیا Claude Code۔

**ہر تبدیلی پر ccam ایک ہی بار پوچھتا ہے۔** کاپی کے بعد `sync-stamp` میں گروپ کی `mcp.json` میں آخری ترمیم کا وقت محفوظ ہو جاتا ہے۔ ccam دوبارہ تبھی پوچھتا ہے جب یہ فائل بدلے، مثلاً `ccam mcp add` کے بعد، یا جب کاپی کیا ہوا کوئی سرور `.claude.json` سے غائب ہو جائے۔ اگر آپ `N` کہیں تو کاپی بنتی ہی نہیں، اس لیے ccam ہر Remote Control لانچ پر پوچھتا رہتا ہے۔

**`ccam mcp` کاپیوں کو تازہ رکھتا ہے۔** نام ٹکرائیں تو `.claude.json` کے اندراج کو `--mcp-config` پر ترجیح ملتی ہے، اس لیے پرانی کاپی عام لانچ میں بھی نئی تعریف کو چھپا دیتی۔ اسی لیے `ccam mcp add`، `add-json`، `remove` اور `import`، اور `ccam migrate` ہر اس اکاؤنٹ کی کاپی اپ ڈیٹ کرتے ہیں جو چل نہ رہا ہو، اور کاپی بدلے تو بتا بھی دیتے ہیں:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**ٹرمینل نہ ہو تو جواب "نہیں" مانا جاتا ہے۔** Remote Control اکثر کسی اسکرپٹ، سروس یا `nohup` سے چلتا ہے، جہاں جواب دینے والا کوئی نہیں ہوتا۔ ایسے میں ccam انتظار کرنے کے بجائے سرورز کے بغیر شروع کر دیتا ہے۔

## مسائل اور ان کا حل

### Remote Control کے سیشنز میں شیئر کیے گئے MCP سرورز نہیں ملتے

یا تو سوال کا جواب `N` دیا گیا، یا ٹرمینل نہیں تھا، یا اکاؤنٹ چل رہا تھا۔ Remote Control روکیں، اکاؤنٹ کے دوسرے سیشنز بند کریں اور ٹرمینل میں `ccam work rc` دوبارہ چلائیں؛ اس بار `y` جواب دیں۔ یہ سوال آئندہ نہ آئے، اس کے لیے `~/.config/ccam/config.toml` میں `mcp_strategy = "sync"` لکھ دیں۔ چلتے سیشن کے سرورز اس کے دوران نہیں بدلتے، اس لیے کاپی کے بعد نیا سیشن شروع کریں۔

### "Account work is running, so its .claude.json is left alone"

`work` کا کوئی سیشن ابھی کھلا ہے: عام `ccam work`، کوئی شارٹ کٹ، یا کوئی دوسرا Remote Control سرور۔ اسے بند کر کے `ccam work rc` دوبارہ چلائیں۔ دوسرے اکاؤنٹس کے سیشنز اس میں شمار نہیں ہوتے۔

### ccam ہر بار پوچھتا ہے

آپ نے ابھی تک سرورز کاپی نہیں کیے۔ ایک بار `y` جواب دیں، یا `mcp_strategy = "sync"` لکھ دیں۔ اگر آپ Remote Control میں یہ سرورز کبھی نہیں چاہتے تو اکاؤنٹ کی MCP شیئرنگ سرورز رکھے بغیر ختم کریں: `ccam group leave default work --fresh` چلائیں، یا MCP کو ایک الگ گروپ میں رکھیں جس میں یہ اکاؤنٹ شامل نہ ہو۔ سادہ `ccam group leave` گروپ کے سرورز اکاؤنٹ کی `.claude.json` میں کاپی کر دیتا ہے، اس لیے Remote Control کو وہ مل جاتے ہیں۔

### `ccam work rc` فوراً `--mcp-config` والی غلطی دے کر رک جاتا ہے

آپ کا ccam ورژن 0.6.0 سے پرانا ہے اور Remote Control کو `--mcp-config` دے دیتا ہے۔ `ccam update` چلائیں۔ نئے ccam میں یہی غلطی آئے تو اس کا مطلب ہے کہ `rc` سے پہلے کوئی ایسا نامعلوم آپشن آیا جس کے ساتھ قدر بھی تھی، اور ccam نے اس قدر کو کمانڈ سمجھ لیا؛ `rc` کو اکاؤنٹ کے نام کے فوراً بعد لکھیں۔

### `ccam mcp` سے کی گئی تبدیلی Remote Control تک نہیں پہنچتی

`ccam mcp add` اور `remove` صرف ان اکاؤنٹس کی کاپیاں اپ ڈیٹ کرتے ہیں جو چل نہ رہے ہوں، اور یہ بات بتا بھی دیتے ہیں: `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Remote Control روک کر دوبارہ شروع کریں؛ ccam بدلی ہوئی `mcp.json` دیکھ کر پھر پوچھے گا۔

### گروپ کے سرور کی جگہ میرا اپنا سرور استعمال ہو رہا ہے

اگر اکاؤنٹ کا اپنا کوئی سرور گروپ کے کسی سرور کا ہم نام ہو تو کاپی کرتے وقت ccam اسے اپنی جگہ رہنے دیتا ہے اور یہ بات بتا دیتا ہے: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`۔ گروپ والا سرور استعمال کرنا ہو تو اکاؤنٹ والا ہٹا دیں (`claude mcp remove -s user <name>`)؛ اپنا ورژن ہر اکاؤنٹ کو دینا ہو تو اسے `ccam mcp import work <server> --force` سے گروپ میں منتقل کریں۔ `.claude.json` کے بیک اپ `~/.local/state/ccam/mcp/work/backups/` میں رہتے ہیں، جہاں سب سے نئے پانچ بیک اپ رکھے جاتے ہیں۔

### میں کاپی کیے ہوئے سرورز ہٹانا چاہتا ہوں

`ccam mcp remove <server>` سرور کو گروپ سے بھی ہٹاتا ہے اور ہر کاپی سے بھی۔ کاپی سے پہلے کی حالت پر لوٹنا ہو تو `~/.local/state/ccam/mcp/work/backups/` سے سب سے نیا بیک اپ بحال کریں، لیکن تب جب اکاؤنٹ کا کوئی سیشن نہ چل رہا ہو۔

### Remote Control فولڈر پر بھروسے کا پوچھتا ہے، یا ٹرمینل کے بغیر بند ہو جاتا ہے

کن فولڈرز پر بھروسہ ہے، یہ ہر اکاؤنٹ اپنی `.claude.json` میں الگ رکھتا ہے۔ اس لیے جس فولڈر پر آپ نے `personal` میں بھروسہ کیا تھا، وہ `work` کے لیے نیا ہے۔ اس فولڈر میں ایک بار `ccam work` چلائیں اور بھروسہ قبول کریں، پھر وہاں Remote Control شروع کریں۔

### "You must be logged in with a Claude account that has a subscription"

Remote Control کے لیے Claude سبسکرپشن والا لاگ اِن ضروری ہے۔ `ccam list` میں اکاؤنٹ کی ای میل دیکھیں، اور ضرورت ہو تو `ccam login work` سے دوبارہ سائن اِن کریں۔

### سیشن فون پر نظر نہیں آتا

Claude ایپ یا claude.ai/code میں کوئی دوسرا Claude اکاؤنٹ سائن اِن ہے۔ اسے اس ای میل سے ملا کر دیکھیں جو `ccam list` میں `work` کے سامنے لکھی ہے۔

### ccam خبردار کرتا ہے کہ اس فولڈر میں ایک اور Claude Code سیشن گفتگو کی ہسٹری شیئر کر رہا ہے

اسی ہسٹری گروپ کا کوئی دوسرا اکاؤنٹ اسی فولڈر میں چل رہا ہے۔ اگر دونوں اکاؤنٹس کے سیشنز ایک ہی گفتگو آگے بڑھائیں تو ہسٹری گڈمڈ ہو سکتی ہے۔ `y` صرف تب کہیں جب دونوں الگ الگ گفتگو پر کام کریں گے، ورنہ Remote Control کسی دوسرے فولڈر میں شروع کریں۔

## متعلقہ صفحات

- [اکاؤنٹ بدلنا](/features/launch)
- [شیئر کیے گئے MCP سرورز](/features/mcp)
- [اکاؤنٹس کے درمیان شیئرنگ](/features/share)
- [اکاؤنٹس شامل کرنا](/features/accounts)
