---
title: "موجودہ سیٹ اپ کاپی کرنا"
description: "ccam migrate سے پہلے سے موجود ~/.claude کی سیٹنگز، CLAUDE.md، ایکسٹینشنز اور MCP سرورز کسی ccam گروپ میں کاپی کریں۔"
updated: 2026-11-29
order: 12
translation: machine
sourceHash: "3b3b25c50335"
---

اگر آپ ccam سے پہلے Claude Code استعمال کرتے تھے تو آپ کا سیٹ اپ `~/.claude` اور `~/.claude.json` میں ہے۔ `ccam migrate` اسے ایک شیئر گروپ میں کاپی کرتا ہے، اس لیے جو اکاؤنٹ بھی اس گروپ کے ذریعے یہ آئٹمز شیئر کرتا ہے، وہ آپ کے موجودہ سیٹ اپ کے ساتھ شروع ہوتا ہے۔ ccam سورس فولڈر کو صرف پڑھتا ہے، اور سادہ `claude` پہلے کی طرح کام کرتا رہتا ہے۔ اپنے پہلے `ccam add` کے بعد اسے ایک بار چلائیں؛ اگر `~/.claude.json` میں MCP سرورز ہوں تو پہلا `ccam add` اپنے مشورے میں ان کے نام بھی بتا دیتا ہے۔

## استعمال کا طریقہ

### چیک لسٹ کے ساتھ کاپی کرنا

```sh
ccam migrate
```

`ccam migrate` آپ کا سیٹ اپ `~/.claude` سے `default` گروپ میں کاپی کرتا ہے۔ اگر آپ اسے ٹرمینل پر چلائیں اور نہ کوئی آئٹم آپشن دیں نہ `--yes`، تو ccam پہلے ایک چیک لسٹ دکھاتا ہے:

```console
 Copy into group default

 From /home/me/.claude
 Choose what to copy (Space to toggle)
 ❯ [✔] MCP servers
   [✔] settings.json
   [✔] global CLAUDE.md
   [✔] skills, agents, commands, plugins
   [ ] conversation history

 space to toggle · enter to show the plan · esc to cancel
```

Space (یا `x`) کرسر والے آئٹم کو چنتا یا ہٹاتا ہے، ایرو کیز یا `j`/`k` سے کرسر چلتا ہے، Enter منصوبہ دکھاتا ہے، اور Esc، `q` یا Ctrl+C سے `Cancelled.` پرنٹ ہوتا ہے۔ جن آئٹمز کے لیے سورس میں کچھ نہ ہو، ان پر `not found` لکھا ہوتا ہے۔ اگر آپ سب کچھ ہٹا دیں تو ccam `Nothing selected.` پرنٹ کر کے رک جاتا ہے۔

پھر ccam منصوبہ پرنٹ کرتا ہے اور کاپی کرنے سے پہلے پوچھتا ہے:

```console
$ ccam migrate --yes
Copy from /home/me/.claude into group default (/home/me/.local/share/ccam/groups/default):
  mcp         ~/.claude.json  new: fs, linear
              sign-ins        not copied (a sign-in works for one account only); sign in with /mcp: linear in personal, work
  settings    settings.json   new: 61 B
              not found, skipped: keybindings.json
  memory      CLAUDE.md       new: 11 B
  extensions  agents/         add 1 file the group lacks (6 B)
              skills/         add 1 file the group lacks (13 B)
              not found, skipped: commands/, plugins/, output-styles/, rules/
  Conversation history (projects/, history.jsonl) is not included; add --history to copy it.
✓ Copied into group default: 2 MCP servers, settings.json, CLAUDE.md, agents/, skills/
MCP sign-ins are not copied (a sign-in works for one account only). Sign in with /mcp to linear in personal, work.
Group default: personal, work
```

گروپ کا اثر صرف اس کے اپنے اکاؤنٹس پر، اور صرف ان آئٹمز پر ہوتا ہے جو وہ شیئر کرتا ہے، اس لیے خلاصے میں گروپ کے اکاؤنٹس کی فہرست ہوتی ہے۔ اگر گروپ کاپی کیے گئے آئٹمز میں سے کوئی شیئر نہ کرتا ہو، یا کچھ اکاؤنٹس اس میں نہ ہوں، تو ccam وہ `ccam group set <group> --add <items>` اور `ccam group join <group> <accounts>` کمانڈز پرنٹ کرتا ہے جن سے یہ بدلا جا سکتا ہے۔

### منصوبے کا پیش منظر

```sh
ccam --dry-run migrate
```

`--dry-run` منصوبہ پرنٹ کرتا ہے اور کوئی سوال پوچھنے یا کاپی کرنے سے پہلے رک جاتا ہے۔ چیک لسٹ پھر بھی آتی ہے، اس لیے آپ کسی بھی انتخاب کا پیش منظر دیکھ سکتے ہیں۔

### چیک لسٹ کے بغیر آئٹمز چننا

```sh
ccam migrate --settings --mcp
ccam migrate --history --yes
```

آئٹم آپشنز صرف وہی آئٹمز کاپی کرتے ہیں جن کا آپ نام لیں، اور تب ccam چیک لسٹ نہیں دکھاتا:

- `--settings`: `settings.json`؛
- `--memory`: گلوبل `CLAUDE.md`؛
- `--extensions`: `agents/`، `commands/`، `skills/`، `plugins/`، `output-styles/` اور `rules/`؛
- `--mcp`: یوزر MCP سرورز (`.claude.json` میں `mcpServers`)؛
- `--history`: گفتگو کی ہسٹری (`projects/` اور `history.jsonl`)۔

`-y` یا `--yes` کچھ پوچھے بغیر کاپی کرتا ہے، اور ٹکراؤ ہو تو گروپ کی کاپی رکھتا ہے۔ اگر آپ کوئی آئٹم آپشن نہ دیں اور ccam چیک لسٹ بھی نہ دکھائے، کیونکہ ٹرمینل نہیں یا آپ نے `--yes` دیا ہے، تو وہ گفتگو کی ہسٹری کے سوا سب کچھ کاپی کرتا ہے؛ ہسٹری ڈیفالٹ طور پر شامل نہیں ہوتی، کیونکہ `projects/` بہت بڑا ہو سکتا ہے۔

### کسی دوسرے فولڈر سے یا کسی دوسرے گروپ میں کاپی کرنا

```sh
ccam migrate ~/.claude-work --group work
```

فولڈر والا آرگیومنٹ بتاتا ہے کہ کس Claude Code فولڈر سے کاپی کرنا ہے؛ یہ نہ دیں تو ccam `~/.claude` لیتا ہے۔ `-g` یا `--group` بتاتا ہے کہ کس گروپ میں کاپی کرنا ہے؛ یہ نہ دیں تو `default`۔ `--group on` کا مطلب بھی `default` ہے، جبکہ `--group off` اور `--group local` رد ہو جاتے ہیں اور ccam کہتا ہے: `--group takes a group name, not "off"`۔

## یہ کیسے کام کرتا ہے

کچھ بھی کاپی کرنے سے پہلے ccam پورا منصوبہ بنا لیتا ہے: آئٹمز چنتا ہے، سورس اور گروپ دونوں کو پڑھتا ہے، اور ہر راستے کا منصوبہ بناتا ہے۔ جب تک آپ تصدیق نہ کریں، کچھ نہیں لکھا جاتا۔

1. **سورس ڈھونڈنا۔** اگر راستہ موجود نہ ہو، فولڈر نہ ہو، یا اس میں Claude Code کا کوئی جانا پہچانا اندراج نہ ہو، تو ccam انکار کر دیتا ہے۔ صرف MCP سرورز کاپی کرنے ہوں تو خالی یا غیر موجود `~/.claude` بھی چل جاتا ہے، بشرطیکہ `~/.claude.json` میں سرورز ہوں۔ ccam اس فولڈر کی اپنی `.claude.json` ڈھونڈتا ہے: فولڈر کے اندر، یا اگر `~/.claude` کے اندر یہ فائل نہ ہو تو اس کے برابر والی `~/.claude.json`۔ جب `CLAUDE_CONFIG_DIR` سیٹ نہ ہو تو Claude Code یہ فائل وہیں رکھتا ہے۔
2. **آئٹمز کو راستوں سے جوڑنا۔** ہر راستہ اسی اجازت شدہ فہرست سے آتا ہے جو گروپس استعمال کرتے ہیں۔ ccam MCP سرورز کو `.claude.json` سے پوری فائل پارس کیے بغیر، صرف اسی ایک کلید کو ڈھونڈ کر پڑھتا ہے۔
3. **صرف کاپی، منتقلی کبھی نہیں۔** فائلیں `~/.local/share/ccam/groups/<group>/` میں اس طرح جاتی ہیں کہ پہلے ہدف کے ساتھ ایک عارضی فائل لکھی جاتی ہے اور پھر اس کا نام بدلا جاتا ہے، اس لیے بیچ میں رکی ہوئی کاپی کبھی ادھوری فائل نہیں چھوڑتی۔ MCP سرورز گروپ کی `mcp.json` میں اس کے لاک کے تحت جاتے ہیں: اس دوران کوئی دوسرا ccam پروسیس کوئی سرور شامل کرے تو وہ بھی برقرار رہتا ہے، اور [Remote Control](/guides/remote-control) کے لیے بنائی گئی کاپیاں بعد میں اپ ڈیٹ ہو جاتی ہیں۔

ہر آئٹم سورس کے ایک راستے کو گروپ کے ایک راستے سے جوڑتا ہے:

<!-- motion:migrate-items -->

ہسٹری والی دونوں قطاریں ٹوٹی لکیروں سے بنی ہیں، کیونکہ وہ صرف `--history` کے ساتھ کاپی ہوتی ہیں۔ `.credentials.json` اور `.claude.json` ان فائلوں کی فہرست میں ہیں جنہیں ccam کبھی شیئر نہیں کرتا، اور یہ کبھی گروپ تک نہیں پہنچتیں: اگر ان میں سے کوئی کبھی راستوں میں نظر آ جائے تو ccam اندرونی غلطی کے ساتھ رک جاتا ہے، اور فولڈر میں فائلیں دیکھتے ہوئے انہیں ان کے نام سے پہچان کر چھوڑ دیتا ہے۔

ccam ہر راستے کو ایک حالت دیتا ہے، اور منصوبے کی ہر لائن یہی حالت بیان کرتی ہے:

<!-- motion:migrate-states -->

- **غائب** (Missing): سورس میں موجود نہیں، یا جہاں فولڈر ہونا چاہیے وہاں فائل ہے۔ ہر آئٹم کے لیے ایک بار `not found, skipped` کی صورت میں لکھا جاتا ہے۔
- **لنک شدہ** (Linked): سورس کا راستہ پہلے ہی گروپ کی کاپی تک پہنچتا ہے، مثلاً جب سورس ccam کا کوئی پروفائل فولڈر ہو۔
- **یکساں** (Same): گروپ میں بالکل یہی مواد پہلے سے ہے۔
- **نیا** (New): گروپ میں یہ نہیں، اس لیے پورا کاپی ہوتا ہے۔
- **ملانا** (Merge): دونوں طرف فولڈر ہے۔ ccam صرف وہ فائلیں شامل کرتا ہے جو گروپ میں نہیں؛ جو فائلیں مختلف ہوں وہ گروپ والی حالت میں رہتی ہیں اور منصوبے میں `group copies kept` لکھا آتا ہے۔ `plugins/` کے لیے رجسٹریاں `installed_plugins.json` اور `known_marketplaces.json` ملا دی جاتی ہیں، اور پلگ اِنز کے مکمل راستے دوبارہ لکھے جاتے ہیں تاکہ وہ گروپ کے فولڈر کی طرف جائیں۔
- **ٹکراؤ** (Conflict): دونوں طرف ایک فائل ہے مگر مواد مختلف ہے۔ آپ ہر فائل کے لیے چنتے ہیں: `keep group`، `use mine`، اور ساتھ `.json` فائلوں کے لیے `merge JSON` (ہر سطح تک ملانا، جس میں ٹکرانے والی قدروں پر گروپ کی قدر رہتی ہے) یا `history.jsonl` کے لیے `merge by line`۔ جس MCP سرور کی تعریف مختلف ہو، وہ بھی ٹکراؤ ہے، اور اس کے لیے `keep group` یا `use mine` ہوتا ہے۔ فہرست کا پہلا انتخاب ڈیفالٹ ہے، جو Enter دبانے پر لگتا ہے؛ `--yes` ہمیشہ گروپ کی کاپی رکھتا ہے۔

یہ چیک لسٹ اسی طرح کی ہے جیسی `ccam add` استعمال کرتا ہے؛ ccam راستے اور MCP سرورز کی فہرست جانچ کر غائب آئٹمز پر نشان لگاتا ہے۔

### MCP سائن اِن

جو MCP سرورز OAuth سے سائن اِن کرتے ہیں، وہ اپنے ٹوکنز سرورز کی فہرست میں نہیں بلکہ لاگ اِن فائل میں رکھتے ہیں: `.credentials.json` میں `mcpOAuth` کے تحت۔ ccam انہیں کاپی نہیں کرتا۔ کاپی کیے گئے سائن اِن میں وہی ریفریش ٹوکن ہوتا ہے جو اصل میں ہے، اور سرور پہلی تجدید پر یہ ٹوکن بدل دیتا ہے: تب اسے رکھنے والے باقی سب، سورس `~/.claude` سمیت، اس سرور سے لاگ آؤٹ ہو جاتے ہیں۔ اس لیے کاپی کیا گیا جو سرور سورس میں سائن اِن ہو، اس کے لیے منصوبے کی `sign-ins` لائن گروپ کے ان اکاؤنٹس کے نام بتاتی ہے جنہیں `/mcp` سے خود سائن اِن کرنا ہوگا، اور خلاصہ یہ بات دہراتا ہے۔ ٹوکن کے بغیر اندراج سائن اِن نہیں، اس لیے فہرست میں نہیں آتا؛ نہ وہ اکاؤنٹ آتا ہے جس کا اپنا سائن اِن پہلے سے ہو، اور نہ وہ سرور جس کی تعریف گروپ اپنی رکھتا ہے۔ کوئی لاگ اِن فائل نہیں لکھی جاتی۔

## حفاظت اور خاص صورتیں

- ccam سورس کو صرف پڑھتا ہے۔ اس کی کوئی فائل منتقل، لنک یا تبدیل نہیں ہوتی، اور سورس کے لاگ اِن میں کبھی کچھ نہیں لکھا جاتا، macOS پر بھی نہیں، جہاں لاگ اِن Keychain سے پڑھا جا سکتا ہے۔
- گروپ کی کوئی فائل بدلنے سے پہلے، چاہے `use mine` سے، ملانے سے، یا موجودہ `mcp.json` میں نئے MCP سرورز سے، گروپ کی کاپی `<group>/.ccam-backup/<time>/` میں محفوظ ہو جاتی ہے۔ ہر بار چلانے پر فولڈر کا نام الگ ہوتا ہے، اس لیے ایک ہی سیکنڈ میں دو بار چلانے سے بھی ایک کا بیک اپ دوسرے کے بیک اپ پر نہیں لکھا جاتا۔ خلاصہ یہ راستہ پرنٹ کرتا ہے۔
- `--yes` کے ساتھ ہر ٹکراؤ میں گروپ کی کاپی رہتی ہے، اور ccam بتاتا ہے کہ خود چننا ہو تو کیا کریں: یہی کمانڈ `--yes` کے بغیر چلائیں۔
- اگر کچھ بھی نہ بدلتا ہو تو ccam `Nothing to copy.` پرنٹ کرتا ہے؛ اور اگر ہر ٹکراؤ میں گروپ کی کاپی رہے تو `Nothing to copy: the group keeps its own copies.`
- اگر کاپی بیچ میں ناکام ہو جائے تو ccam `The source folder was not changed. Group files replaced so far are saved in` اور اس کے بعد بیک اپ فولڈر کا راستہ لکھ کر رک جاتا ہے۔ کمانڈ دوبارہ چلانے سے وہ فائلیں کاپی ہو جاتی ہیں جو پوری کاپی نہیں ہوئی تھیں۔
- جب کئی گروپس MCP شیئر کرتے ہوں تو `ccam doctor`، `ccam ext` اور `ccam mcp list` جو کمانڈ تجویز کرتے ہیں وہ `ccam migrate --mcp --group <a|b>` ہوتی ہے۔
- سورس موجود نہ ہو تو کمانڈ `no Claude Code folder at <path>. Give the folder to copy from: ccam migrate <folder>` پر ختم ہوتی ہے۔

## متعلقہ صفحات

- [اکاؤنٹس کے درمیان شیئرنگ](/features/share)
- [جانچ اور مرمت](/features/doctor)
- [ایک کمپیوٹر پر Claude Code کے کئی اکاؤنٹس چلائیں](/guides/multiple-claude-code-accounts)
- [CLAUDE_CONFIG_DIR کی وضاحت](/guides/claude-config-dir)
