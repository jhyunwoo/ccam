---
title: "شیئر کیے گئے MCP سرورز"
description: "ccam mcp add، add-json، list، remove اور import سے ہر گروپ کے MCP سرورز کی ایک فہرست رکھیں، جو --mcp-config سے ملتی ہے یا ہر اکاؤنٹ میں سنک ہوتی ہے۔"
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

کوئی MCP سرور اپنے تمام اکاؤنٹس کے لیے ایک ہی بار شامل کرنا ہو تو `ccam mcp` استعمال کریں، اور کسی ایک سیشن میں شامل کیا گیا سرور باقی اکاؤنٹس کے ساتھ شیئر کرنا ہو تو `ccam mcp import`۔ Claude Code یوزر MCP سرورز `.claude.json` میں رکھتا ہے، یعنی اسی فائل میں جس میں اکاؤنٹ کا لاگ اِن ہوتا ہے، اس لیے یہ فائل اکاؤنٹس کے درمیان شیئر نہیں ہو سکتی۔ ccam اس کے بجائے شیئر کیے گئے سرورز ایک گروپ فائل `mcp.json` میں رکھتا ہے اور لانچ کے وقت یہ فائل گروپ کے ہر اکاؤنٹ کو دیتا ہے۔

## استعمال کا طریقہ

`ccam mcp list` کچھ نہیں بدلتا اور `--dry-run` قبول کرتا ہے؛ `add`، `add-json`، `remove` اور `import` اسے رد کرتے ہیں اور کچھ نہیں بدلتے۔ ان میں سے کسی کے بعد `-h` یا `--help` لکھیں تو اس کی ہیلپ نظر آتی ہے۔

### سرور شامل کرنا

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

`ccam mcp add <name> -- <command>` ایک لوکل (stdio) سرور شامل کرتا ہے: Claude Code `--` کے بعد والی کمانڈ اس کے آرگیومنٹس کے ساتھ چلاتا ہے۔ `-e` یا `--env KEY=VALUE` اس کمانڈ کو ایک انوائرنمنٹ ویری ایبل دیتا ہے، اور ایک سے زیادہ بار دیا جا سکتا ہے۔

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

`--url` ایک ریموٹ سرور شامل کرتا ہے جس تک Claude Code نیٹ ورک پر پہنچتا ہے۔ کس طرح پہنچے، یہ `--transport` طے کرتا ہے: `http` (ڈیفالٹ) یا `sse`۔ `--header 'Name: value'` ہر درخواست کے ساتھ ایک HTTP ہیڈر بھیجتا ہے، جیسے کوئی ٹوکن، اور ایک سے زیادہ بار دیا جا سکتا ہے۔ `add` کو یا تو `--` کے بعد کمانڈ چاہیے یا `--url`؛ دونوں نہ ہوں تو وہ `a command to run (after --) or --url is required` کہہ کر ناکام ہو جاتا ہے۔ `--header` صرف `--url` والے سرورز پر لاگو ہوتا ہے، اور `--env` صرف کمانڈ والے سرورز پر۔

تبدیلی ہر اکاؤنٹ کے اگلے لانچ سے لاگو ہوتی ہے؛ چلتے ہوئے سیشنز وہی سرورز رکھتے ہیں جن کے ساتھ وہ شروع ہوئے تھے:

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

اگر گروپ میں اس نام کا سرور پہلے سے ہو تو اس کی تعریف بدل جاتی ہے اور `added` کے بجائے `updated` پرنٹ ہوتا ہے۔ سرورز کسی اکاؤنٹ تک صرف تب پہنچتے ہیں جب وہ اکاؤنٹ اس گروپ میں ہو اور گروپ MCP شیئر کرتا ہو (`ccam group set <group> --add mcp`)؛ اگر گروپ MCP شیئر نہ کرتا ہو تو `add` یہ بات بتا دیتا ہے۔

### JSON سے سرور شامل کرنا

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

`ccam mcp add-json` وہی JSON لیتا ہے جو `claude mcp add-json` لیتا ہے۔ تعریف ایک آبجیکٹ ہونی چاہیے جس میں `command` یا `url` ہو۔

### گروپ چننا

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g` یا `--group` سرور کو کسی دوسرے گروپ میں رکھتا ہے۔ یہ نہ دیں تو `add`، `add-json` اور `remove` وہ گروپ استعمال کرتے ہیں جس کے ذریعے کوئی اکاؤنٹ MCP شیئر کرتا ہے، بشرطیکہ ایسا ایک ہی گروپ ہو؛ ورنہ `default`۔ `import` ہمیشہ وہ گروپ استعمال کرتا ہے جس کے ذریعے اکاؤنٹ MCP شیئر کرتا ہے، اور `list` ہر گروپ دکھاتا ہے، اس لیے ان دونوں پر `-g` کا کوئی اثر نہیں ہوتا۔

### سرورز کی فہرست دیکھنا اور سرور ہٹانا

```sh
ccam mcp list
ccam mcp remove ctx
```

`ccam mcp list` ہر گروپ کے سرورز دکھاتا ہے:

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

گروپس کے نیچے یہ ہر اس سرور کا نام لیتا ہے جو باقی اکاؤنٹس تک نہیں پہنچتا:

- `only in account work: pg`، اس سرور کے لیے جو کسی اکاؤنٹ نے صرف اپنے لیے شامل کیا ہو؛
- `only in account side, for /home/me/code/app only: notes`، اس سرور کے لیے جو کسی ایک فولڈر کے لیے شامل کیا گیا ہو (سادہ `claude mcp add`، نیچے دیکھیں)؛
- `account work has its own …, used in its sessions in place of the group's`، جب کسی اکاؤنٹ کے اپنے سرور کا نام گروپ کے کسی سرور جیسا ہو؛
- اس فولڈر کی `.mcp.json`، ان اکاؤنٹس کے ناموں کے ساتھ جن میں یہ ابھی منظوری کی منتظر ہے (`waiting for approval in`)؛
- وہ سرورز جو کسی اکاؤنٹ میں نہیں بلکہ صرف ccam کے بغیر چلنے والے Claude Code کی فائل میں ہیں (`in no account, only in ~/.claude.json (plain claude's)`)، اور ساتھ [`ccam migrate --mcp`](/features/migrate) والی وہ کمانڈ جو انہیں کاپی کرتی ہے۔

`ccam mcp remove ctx` سرور کو گروپ سے ہٹاتا ہے، اور ان کاپیوں سے بھی جو Remote Control والے لانچوں نے اکاؤنٹس کی `.claude.json` میں بنائی تھیں۔

### اکاؤنٹ کے اپنے سرورز شیئر کرنا

```sh
ccam mcp import work
ccam mcp import work gh --force
```

جو سرورز صرف `work` کے پاس ہیں، ان سمیت جو اس کے پاس صرف کسی ایک فولڈر کے لیے ہیں، `ccam mcp import work` انہیں اس گروپ میں منتقل کر دیتا ہے جس کے ذریعے یہ اکاؤنٹ MCP شیئر کرتا ہے، اور بیک اپ لینے کے بعد اس کی `.claude.json` سے ہٹا دیتا ہے۔ اگر گروپ اسی نام کو کسی مختلف تعریف کے لیے پہلے سے استعمال کر رہا ہو تو وہ سرور چھوڑ دیا جاتا ہے۔ `--force` اس کے بجائے پرانی `mcp.json` محفوظ کر کے گروپ کی تعریف بدل دیتا ہے، اور `--keep-local` اندراجات کو اکاؤنٹ کی `.claude.json` میں رہنے دیتا ہے ([کیسے](#leaving-and-joining))۔

## یہ کیسے کام کرتا ہے

اس میں یہ فائلیں شامل ہیں:

- `~/.local/share/ccam/groups/<group>/mcp.json`: شیئر کیے گئے سرورز، `{"mcpServers": {…}}` کی شکل میں، یعنی اسی فارمیٹ میں جو `--mcp-config` پڑھتا ہے۔ ccam یہ فائل پہلے ایک عارضی فائل میں لکھتا ہے اور پھر اس کا نام بدلتا ہے، اور موڈ `0600` رکھتا ہے، کیونکہ سرورز کے اندراجات میں اکثر API keys ہوتی ہیں۔ وہ یہ فائل صرف `<group>/.mcp.json.lock` لاک کے تحت لکھتا ہے، تاکہ ایک ہی وقت میں چلنے والی دو `ccam mcp add` کمانڈز کے سرورز دونوں محفوظ رہیں۔
- `~/.local/share/ccam/profiles/<name>/.claude.json`: Claude Code کی اپنی فائل، جس میں اکاؤنٹ کے سرورز ہوتے ہیں۔ ccam اس میں سے صرف `mcpServers` کی قدر پڑھتا ہے، فائل میں بس اسی ایک کلید کو ڈھونڈ کر، اور لانچ کے دوران کبھی پوری فائل پارس نہیں کرتا۔
- `~/.local/state/ccam/mcp/<name>/`: `seen` فائل، `sync-stamp` (ccam کی لکھی ہوئی ہر کاپی کے ہیش کے ساتھ، تاکہ وہ پہچان سکے کہ کون سی کاپی کسی نے نہیں بدلی اور کس میں آپ نے ترمیم کی)، `sync-checked` (سنک والی حکمتِ عملی نے آخری بار کیا دیکھا تھا)، `kept` (وہ سرورز جو اکاؤنٹ نے MCP شیئرنگ چھوڑتے وقت رکھ لیے) اور `.claude.json` کے بیک اپس۔

دو حکمتِ عملیاں ہیں، جنہیں `~/.config/ccam/config.toml` میں `mcp_strategy` سے چنا جاتا ہے۔ ڈیفالٹ فلیگ والی حکمتِ عملی ہے:

<!-- motion:mcp-flag -->

1. ccam اکاؤنٹ کا MCP گروپ ڈھونڈتا ہے اور ایک `stat` سے جانچ لیتا ہے کہ گروپ کی `mcp.json` موجود ہے، اسے پارس کیے بغیر۔
2. ccam آرگیومنٹ `--mcp-config=<path>` کو `claude` کے فوراً بعد اور آپ کے اپنے آرگیومنٹس سے پہلے رکھتا ہے، اس لیے آپ کے اپنے `--mcp-config` یا `--strict-mcp-config` اس کے اوپر پھر بھی لاگو ہوتے ہیں۔
3. ccam جانچتا ہے کہ پچھلے لانچ کے بعد اکاؤنٹ کی `.claude.json` بدلی ہے یا نہیں، اور صرف بدلی ہو تو اس کے سرورز پارس کرتا ہے۔
4. ccam خود کو Claude Code سے بدل دیتا ہے (`exec`)۔

یہ آرگیومنٹ `claude` کے فوراً بعد آتا ہے، آپ کے آرگیومنٹس سے پہلے:

<!-- motion:launch-mcp -->

راستہ ایک ہی آرگیومنٹ `--mcp-config=<path>` کی صورت میں جاتا ہے، دو الگ آرگیومنٹس کی صورت میں نہیں۔ Claude Code کا `--mcp-config` کئی قدریں لیتا ہے، اس لیے `claude --mcp-config a.json "prompt"` پرامپٹ کو دوسری کنفیگ فائل سمجھ کر پڑھتا اور `MCP config file not found` کے ساتھ ناکام ہو جاتا۔ ایک آرگیومنٹ والی شکل میں یہ مسئلہ نہیں ہوتا، اس لیے اس کے بعد پرامپٹ یا ذیلی کمانڈ ٹھیک کام کرتی ہے۔ ccam آرگیومنٹس میں سے Claude Code کی ذیلی کمانڈ اسی طرح پڑھتا ہے جیسے Claude Code پڑھتا ہے، یعنی آپشنز کو ان کی قدروں سمیت چھوڑ کر، اور جہاں Claude Code یہ فلیگ قبول نہیں کرتا وہاں اسے نہیں لگاتا: `remote-control` یا `rc` کے لیے (نیچے دیکھیں)، شروع میں لکھی گئی بیک گراؤنڈ سیشن کی کسی کمانڈ (`attach`، `logs`، `stop`، `kill`، `respawn`، `rm`) کے لیے، اور `ccam work mcp list`، `get` اور `remove` کے لیے۔ ان تین کے لیے ccam اس کے بجائے اسٹینڈرڈ ایرر پر گروپ کے سرورز کے نام بتا دیتا ہے:

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

باقی ہر ذیلی کمانڈ اور ہر سیشن کو یہ فلیگ ملتا ہے۔ Claude Code اکاؤنٹ کے اپنے سرورز کے علاوہ `--mcp-config` والے سرورز بھی لوڈ کرتا ہے؛ اگر دونوں میں ایک ہی نام ہو تو `.claude.json` والے اندراج کو ترجیح ملتی ہے۔ فلیگ والی حکمتِ عملی `.claude.json` میں صرف ان صورتوں میں لکھتی ہے: Remote Control کے لیے، جب کوئی اکاؤنٹ MCP شیئرنگ چھوڑے یا اس میں دوبارہ شامل ہو ([نیچے](#leaving-and-joining))، اور `ccam mcp import` کے لیے۔

`claude remote-control` (`rc`) کوئی `--mcp-config` نہیں لیتا، اور اس کے سیشنز سرورز صرف `.claude.json` سے پڑھتے ہیں۔ `ccam work rc` کے لیے ccam فلیگ نہیں لگاتا، اور ٹرمینل پر پوچھتا ہے کہ گروپ کے سرورز بیک اپ کے ساتھ `.claude.json` میں کاپی کر دیے جائیں یا نہیں، جیسے `sync` حکمتِ عملی کرتی ہے۔ جب تک کاپی نہ بن جائے، ccam ہر بار پوچھتا ہے؛ اس کے بعد صرف تب دوبارہ پوچھتا ہے جب گروپ کی `mcp.json` بدلے یا کاپی کیا گیا کوئی سرور غائب ہو جائے ([Remote Control](/guides/remote-control#what-ccam-does))۔ چونکہ نام ایک جیسا ہونے پر ایسی کاپی کو `--mcp-config` پر ترجیح ملتی ہے، اس لیے `ccam mcp add`، `add-json`، `remove` اور `import` گروپ کے دوسرے اکاؤنٹس کے پاس موجود یہ کاپیاں بھی اپ ڈیٹ کرتے ہیں:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

`✓ Updated` والی لائن صرف تب آتی ہے جب کوئی کاپی بدلی ہو۔ ccam کے کسی پرانے ورژن کی بنائی ہوئی کاپی بھی اسی طرح اپ ڈیٹ ہوتی ہے، اور `ccam migrate` کے بعد کی کاپی بھی۔

سیشن کے اندر `claude mcp add` سے شامل کیا گیا سرور صرف اسی اکاؤنٹ کی `.claude.json` میں جاتا ہے۔ سادہ `claude mcp add` لوکل اسکوپ استعمال کرتا ہے: سرور صرف اسی اکاؤنٹ میں اور صرف اسی فولڈر میں لوڈ ہوتا ہے (`-s user` سے وہ اکاؤنٹ کے ہر فولڈر میں دستیاب ہو جاتا ہے)۔ ccam یہ تبدیلی ہوتے وقت نہیں دیکھ سکتا، کیونکہ تب تک ccam پروسیس کی جگہ Claude Code چل رہا ہوتا ہے، اس لیے ccam اگلے لانچ پر جانچتا ہے۔ `seen` فائل میں `.claude.json` میں آخری تبدیلی کا وقت ہوتا ہے، اور ان سرورز کے نام جن کی اطلاع پہلے دی جا چکی ہے۔ اگر وقت مختلف ہو تو ccam ناموں کا گروپ سے موازنہ کرتا ہے اور ہر نئے سرور کے لیے ایک بار، کسی اِن پٹ کا انتظار کیے بغیر، ایک مشورہ پرنٹ کرتا ہے؛ یہ دونوں حکمتِ عملیوں میں ہوتا ہے:

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

یہ مشورہ اکاؤنٹ کے اس اپنے سرور کا نام بھی لیتا ہے جس کا نام گروپ کے کسی سرور جیسا ہو، کیونکہ اکاؤنٹ کے سیشنز میں اسی کو ترجیح ملتی ہے۔

`mcp_strategy = "sync"` کے ساتھ سرورز `claude mcp list` اور `/mcp` میں عام یوزر سرورز کی طرح نظر آتے ہیں، اور ccam لانچ سے پہلے انہیں ہر اکاؤنٹ کی `.claude.json` میں لکھ دیتا ہے:

<!-- motion:mcp-sync -->

1. ccam گروپ کی `mcp.json` میں آخری تبدیلی کے وقت کا `sync-stamp` سے موازنہ کرتا ہے، اور اکاؤنٹ کی `.claude.json` کا اس حالت سے جو اس نے پچھلی بار دیکھی تھی۔ اگر دونوں میں سے کچھ نہ بدلا ہو تو آگے کچھ نہیں ہوتا۔ ورنہ وہ یہ بھی جانچتا ہے کہ گروپ کا ہر سرور اب بھی `.claude.json` میں ہے، اور جو کاپی غائب ہو اسے واپس رکھ دیتا ہے (`put back group default's MCP servers that were gone from account work's .claude.json: ctx`)۔
2. وہ Claude Code کا اپنا لاک لیتا ہے، یعنی فائل کے ساتھ والا فولڈر `.claude.json.lock`، جو `mkdir` سے بنتا ہے۔ وہ زیادہ سے زیادہ 2 سیکنڈ انتظار کرتا ہے اور 10 سیکنڈ سے پرانے لاک کو بے کار مانتا ہے، جیسے Claude Code کی لاک لائبریری بھی مانتی ہے۔
3. وہ موجودہ `.claude.json` کو اسٹیٹ فولڈر میں `backups/` کے اندر محفوظ کرتا ہے اور سب سے نئے 5 بیک اپس رکھتا ہے۔
4. وہ `mcpServers` میں گروپ کا ہر سرور لکھتا ہے، اپنے پہلے لکھے ہوئے وہ سرورز ہٹاتا ہے جو اب گروپ میں نہیں، اور فائل کو اس کے اصل موڈ کے ساتھ ایک ہی قدم میں لکھتا ہے، اور یہ بھی صرف تب جب کچھ بدلا ہو۔ وہ صرف اپنی لکھی ہوئی ان کاپیوں کو بدلتا یا ہٹاتا ہے جنہیں بعد میں کسی نے نہیں بدلا۔ اگر اکاؤنٹ کے پاس گروپ کے کسی سرور کے نام کا اپنا سرور ہو تو ccam اکاؤنٹ والا سرور رکھتا ہے اور ایک بار یہ بتا دیتا ہے: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`۔
5. وہ ہر کاپی کے ہیش کے ساتھ نیا اسٹیمپ درج کرتا ہے، اور Claude Code `--mcp-config` کے بغیر شروع ہوتا ہے۔

اگر اکاؤنٹ کا کوئی سیشن چل رہا ہو، Claude Code چاہے کسی بھی طرح شروع ہوا ہو، تو سنک نہیں ہوتا اور `ccam: account work is already running, skipping MCP sync` پرنٹ ہوتا ہے، کیونکہ Claude Code چلتے ہوئے `.claude.json` دوبارہ لکھتا رہتا ہے۔ سنک ناکام ہو جائے تو `ccam: MCP sync failed (launching anyway): …` پرنٹ ہوتا ہے اور لانچ پھر بھی ہو جاتا ہے۔

### شیئرنگ چھوڑنا اور دوبارہ شامل ہونا

جو اکاؤنٹ MCP شیئر کرنا بند کرے (`ccam group leave`، `ccam group set --remove mcp`، `ccam group remove --leave`)، وہ گروپ کے سرورز اپنے پاس رکھتا ہے: منصوبہ انہیں بیک اپ کے ساتھ اس کی `.claude.json` میں کاپی کر دیتا ہے، اور انہی ناموں والے اس کے اپنے سرورز جوں کے توں رہتے ہیں۔ `--fresh` کے ساتھ اسے کوئی سرور نہیں ملتا، اور منصوبہ ان سرورز کی فہرست دیتا ہے جو لوڈ ہونا بند ہو جائیں گے۔ جب وہ دوبارہ ایسے گروپ میں شامل ہو جس میں یہ سرورز ہوں، تو رکھی ہوئی وہ کاپیاں ہٹ جاتی ہیں جنہیں کسی نے نہیں بدلا، تاکہ گروپ میں بعد کی ترمیمیں اس تک پہنچ سکیں۔

`ccam mcp import` اکاؤنٹ کے اپنے سرورز اس کے گروپ میں منتقل کرتا ہے:

<!-- motion:mcp-import -->

ccam اکاؤنٹ کے سرورز پڑھتا ہے، اس کے اپنے بھی اور وہ بھی جو اس کے پاس صرف کسی ایک فولڈر کے لیے ہیں، اور ہر ایک کا گروپ میں اسی نام کے سرور سے موازنہ کرتا ہے، کلیدوں کی ترتیب اور خالی جگہوں کو نظر انداز کر کے۔ کسی ایک فولڈر کا سرور گروپ میں جا کر ہر فولڈر کا سرور بن جاتا ہے (`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`)؛ اگر ایک ہی نام کی دو مختلف فولڈر تعریفیں ہوں تو ccam انکار کر دیتا ہے۔ پلگ اِنز کے سرورز پیش نہیں کیے جاتے، کیونکہ انہیں پلگ اِن خود لاتا ہے۔ جو سرور گروپ میں نہ ہو، یا اسی تعریف کے ساتھ ہو، وہ کاپی ہو جاتا ہے۔ مختلف تعریف والا سرور چھوڑ دیا جاتا ہے، کیونکہ باقی ہر اکاؤنٹ گروپ والی تعریف ہی استعمال کرتا ہے:

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

`--force` کے ساتھ گروپ کا سرور بدل دیا جاتا ہے، اور پچھلی `mcp.json` پہلے گروپ فولڈر کے اندر `.ccam-backup/<time>/mcp.json` میں محفوظ ہو جاتی ہے۔ پھر ccam کاپی کیے گئے اندراجات اکاؤنٹ کی `.claude.json` سے ہٹاتا ہے: اکاؤنٹ کے اپنے اور فولڈر والے، دونوں ایک ہی بار لکھ کر، اسی لاک کے تحت اور اسٹیٹ فولڈر میں بیک اپ لینے کے بعد۔ ccam گروپ کی `mcp.json` پڑھنے سے لے کر ان اندراجات کے ہٹنے تک اس فائل کو لاک رکھتا ہے، تاکہ اس دوران کوئی اس سرور کو گروپ سے نہ ہٹا دے۔ یہ اس لیے ضروری ہے کہ نام ایک جیسا ہو تو اکاؤنٹ کے اندراج کو گروپ کے اندراج پر ترجیح ملتی ہے۔ `--keep-local` کے ساتھ اندراجات اکاؤنٹ کی `.claude.json` میں ہی رہتے ہیں۔

## حفاظت اور خاص صورتیں

- **سائن اِن۔** جو سرورز OAuth سے سائن اِن کرتے ہیں، ان کے ٹوکنز سرورز کی فہرست میں نہیں بلکہ ہر اکاؤنٹ کی `.credentials.json` (`mcpOAuth`) میں رہتے ہیں، اس لیے سرور شیئر کرنے سے اس کا سائن اِن شیئر نہیں ہوتا۔ ہر اکاؤنٹ میں ایک بار `/mcp` سے سائن اِن کریں۔ ccam کبھی سائن اِن کاپی نہیں کرتا، اور [`ccam migrate`](/features/migrate) بھی نہیں: کاپی کیا گیا ریفریش ٹوکن اسے رکھنے والے باقی سب کو لاگ آؤٹ کر دیتا ہے۔ [`ccam ext`](/features/ext) اور `ccam doctor` ان سرورز کے نام بتاتے ہیں جن میں کوئی اکاؤنٹ سائن اِن نہیں جبکہ دوسرا اکاؤنٹ سائن اِن ہے، اور `ccam next --continue` بتاتا ہے کہ نئے اکاؤنٹ میں کون سے سائن اِن نہیں ہیں۔ گروپ کو کبھی کوئی لاگ اِن فائل نہیں ملتی۔
- **چلتے ہوئے اکاؤنٹس۔** `import` سرورز گروپ میں کاپی کر دیتا ہے، مگر چلتے ہوئے اکاؤنٹ کے اپنے اندراجات نہیں چھیڑتا اور یہ بات بتا دیتا ہے؛ سیشن ختم ہونے کے بعد اسے دوبارہ چلائیں۔ سنک چلتے ہوئے اکاؤنٹس کو چھوڑ دیتا ہے۔ دونوں ccam کے بغیر شروع کیے گئے Claude Code سیشنز بھی پہچان لیتے ہیں۔
- **Remote Control کے لیے کاپیاں۔** چلتے ہوئے اکاؤنٹ کی کاپی کو ہاتھ نہیں لگایا جاتا: `Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` `mcp_strategy = "sync"` کے ساتھ کچھ اپ ڈیٹ کرنے کی ضرورت نہیں پڑتی، کیونکہ ہر لانچ پر سنک ہوتا ہے۔
- **خراب فائلیں۔** اگر `.claude.json` درست JSON نہ ہو تو سنک اسے نہیں چھیڑتا اور غلطی بتا دیتا ہے۔ اگر 2 سیکنڈ میں لاک نہ مل سکے تو ccam بتاتا ہے: `could not lock … (Claude Code is writing the file)`۔
- **MCP شیئر نہ کرنے والے اکاؤنٹس۔** `import` انکار کر دیتا ہے اور کہتا ہے کہ پہلے اکاؤنٹ کو MCP شیئر کرنے والے کسی گروپ میں ڈالیں (`ccam group join <group> side`)۔
- **گروپس کے نام۔** `-g` صرف گروپ کا نام لیتا ہے؛ یہ نام `groups/` کے اندر ایک فولڈر بنتا ہے، اس لیے `../x` جیسے نام رد ہو جاتے ہیں۔

## متعلقہ صفحات

- [اکاؤنٹس کے درمیان شیئرنگ](/features/share)
- [موجودہ سیٹ اپ کاپی کرنا](/features/migrate)
- [ccam کے ساتھ Remote Control استعمال کرنا](/guides/remote-control)
- [کمانڈز کا حوالہ](/docs/commands)
