---
title: "साझा MCP सर्वर"
description: "ccam mcp add, add-json, list, remove और import से हर ग्रुप के MCP सर्वरों की एक सूची रखें, जो --mcp-config से दी जाती है या हर अकाउंट में sync होती है।"
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

`ccam mcp` से आप कोई MCP सर्वर एक बार में अपने सभी अकाउंट्स के लिए जोड़ सकते हैं, और `ccam mcp import` से किसी एक session के अंदर जोड़ा गया सर्वर बाक़ी अकाउंट्स के साथ साझा कर सकते हैं। Claude Code user MCP सर्वरों को `.claude.json` में रखता है, यानी उसी फ़ाइल में जिसमें अकाउंट का लॉगिन रहता है, इसलिए यह फ़ाइल अकाउंट्स के बीच साझा नहीं हो सकती। इसकी जगह ccam साझा सर्वर ग्रुप की `mcp.json` फ़ाइल में रखता है और लॉन्च के समय यही फ़ाइल ग्रुप के हर अकाउंट को देता है।

## इस्तेमाल कैसे करें

`ccam mcp list` कुछ नहीं बदलता और `--dry-run` के साथ भी चलता है; `add`, `add-json`, `remove` और `import` इसे मना कर देते हैं और कुछ नहीं बदलते। इनमें से किसी के भी बाद `-h` या `--help` देने पर उसकी help दिखती है।

### सर्वर जोड़ना

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

`ccam mcp add <name> -- <command>` एक local (stdio) सर्वर जोड़ता है: Claude Code `--` के बाद वाली कमांड उसके आर्ग्युमेंट के साथ चलाता है। `-e` या `--env KEY=VALUE` उस कमांड को एक environment variable देता है, और इसे कई बार दिया जा सकता है।

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

`--url` एक remote सर्वर जोड़ता है, जिस तक Claude Code नेटवर्क पर पहुँचता है। कैसे पहुँचे, यह `--transport` तय करता है: `http` (डिफ़ॉल्ट) या `sse`। `--header 'Name: value'` हर request के साथ एक HTTP header भेजता है, जैसे कोई token, और इसे भी कई बार दिया जा सकता है। `add` को या तो `--` के बाद कोई कमांड चाहिए या `--url`; दोनों न हों, तो वह `a command to run (after --) or --url is required` कहकर विफल हो जाता है। `--header` केवल `--url` वाले सर्वरों पर लागू होता है, और `--env` केवल कमांड वाले सर्वरों पर।

बदलाव हर अकाउंट के अगले लॉन्च से लागू होता है; चल रहे sessions उन्हीं सर्वरों के साथ चलते रहते हैं जिनके साथ वे शुरू हुए थे:

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

ग्रुप में पहले से मौजूद नाम दोबारा जोड़ने पर उसकी परिभाषा बदल जाती है, और ccam `added` की जगह `updated` प्रिंट करता है। सर्वर किसी अकाउंट तक तभी पहुँचते हैं जब वह अकाउंट उस ग्रुप में हो और ग्रुप MCP साझा करता हो (`ccam group set <group> --add mcp`); अगर ग्रुप MCP साझा नहीं करता, तो `add` यह बता देता है।

### JSON से सर्वर जोड़ना

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

`ccam mcp add-json` वही JSON लेता है जो `claude mcp add-json` लेता है। परिभाषा एक ऐसा object होनी चाहिए जिसमें `command` या `url` हो।

### ग्रुप चुनना

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g` या `--group` से सर्वर किसी दूसरे ग्रुप में जाता है। इसके बिना `add`, `add-json` और `remove` उस ग्रुप को इस्तेमाल करते हैं जिसके ज़रिए कोई अकाउंट MCP साझा करता है, अगर ऐसा एक ही ग्रुप हो; वरना `default` को। `import` हमेशा वही ग्रुप इस्तेमाल करता है जिसके ज़रिए अकाउंट MCP साझा करता है, और `list` सभी ग्रुप दिखाता है, इसलिए इन पर `-g` का कोई असर नहीं होता।

### सर्वरों की सूची देखना और उन्हें हटाना

```sh
ccam mcp list
ccam mcp remove ctx
```

`ccam mcp list` हर ग्रुप के सर्वर दिखाता है:

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

ग्रुपों के नीचे वह हर ऐसे सर्वर का नाम बताता है जो बाक़ी अकाउंट्स तक नहीं पहुँचता:

- `only in account work: pg`: ऐसा सर्वर जो किसी अकाउंट ने केवल अपने लिए जोड़ा;
- `only in account side, for /home/me/code/app only: notes`: ऐसा सर्वर जो केवल एक फ़ोल्डर के लिए जोड़ा गया (बिना विकल्प के `claude mcp add`, नीचे देखें);
- `account work has its own …, used in its sessions in place of the group's`: जब किसी अकाउंट के अपने सर्वर का नाम ग्रुप के किसी सर्वर जैसा हो;
- इस फ़ोल्डर की `.mcp.json`, उन अकाउंट्स के साथ जिनमें वह मंज़ूरी का इंतज़ार कर रही है (`waiting for approval in`);
- ऐसे सर्वर जो `in no account, only in ~/.claude.json (plain claude's)` हैं, साथ में वह [`ccam migrate --mcp`](/features/migrate) कमांड जो उन्हें कॉपी करती है।

`ccam mcp remove ctx` सर्वर को ग्रुप से हटाता है, और उन कॉपियों से भी जो Remote Control वाले लॉन्च ने अकाउंट्स की `.claude.json` में बनाई थीं।

### किसी अकाउंट के अपने सर्वर साझा करना

```sh
ccam mcp import work
ccam mcp import work gh --force
```

जो सर्वर केवल `work` के पास हैं (केवल एक फ़ोल्डर वाले सर्वर भी), `ccam mcp import work` उन्हें उस ग्रुप में ले जाता है जिसके ज़रिए यह अकाउंट MCP साझा करता है, और बैकअप लेकर अकाउंट की `.claude.json` से हटा देता है। जिस सर्वर का नाम ग्रुप में किसी दूसरी परिभाषा के लिए पहले से इस्तेमाल हो रहा है, उसे ccam छोड़ देता है। `--force` देने पर ccam पुरानी `mcp.json` सेव करके ग्रुप की परिभाषा बदल देता है, और `--keep-local` देने पर एंट्री अकाउंट की `.claude.json` में ही रहने देता है ([कैसे](#leaving-and-joining))।

## यह कैसे काम करता है

इसमें ये फ़ाइलें शामिल हैं:

- `~/.local/share/ccam/groups/<group>/mcp.json`: साझा सर्वर, `{"mcpServers": {…}}` के रूप में, यानी उसी फ़ॉर्मैट में जिसे `--mcp-config` पढ़ता है। ccam इसे एक अस्थायी फ़ाइल और rename के ज़रिए, mode `0600` के साथ लिखता है, क्योंकि सर्वर की एंट्री में अक्सर API keys होती हैं। लिखते समय ccam हमेशा lock `<group>/.mcp.json.lock` लेता है, इसलिए अगर दो `ccam mcp add` कमांड एक साथ चलें, तो भी दोनों के सर्वर बने रहते हैं।
- `~/.local/share/ccam/profiles/<name>/.claude.json`: Claude Code की अपनी फ़ाइल, जिसमें अकाउंट के सर्वर होते हैं। ccam इसमें केवल `mcpServers` का मान पढ़ता है, उसी एक key को खोजकर, और लॉन्च के रास्ते में पूरी फ़ाइल कभी parse नहीं करता।
- `~/.local/state/ccam/mcp/<name>/`: `seen` फ़ाइल, `sync-stamp` (ccam की लिखी हर कॉपी के hash के साथ, ताकि वह पहचान सके कि कौन-सी कॉपी किसी ने नहीं बदली और कौन-सी आपने बदली है), `sync-checked` (sync strategy ने पिछली बार क्या देखा), `kept` (MCP साझा करना छोड़ते समय अकाउंट ने कौन-से सर्वर रखे) और `.claude.json` के बैकअप।

दो strategies हैं, जिन्हें `~/.config/ccam/config.toml` में `mcp_strategy` से चुना जाता है। डिफ़ॉल्ट flag strategy है:

<!-- motion:mcp-flag -->

1. ccam अकाउंट का MCP ग्रुप ढूँढता है और एक `stat` से जाँचता है कि ग्रुप की `mcp.json` मौजूद है; उसे parse नहीं करता।
2. ccam `--mcp-config=<path>` को `claude` के ठीक बाद, आपके अपने आर्ग्युमेंट से पहले रखता है, इसलिए आपके अपने `--mcp-config` या `--strict-mcp-config` उसके ऊपर लागू होते रहते हैं।
3. ccam जाँचता है कि पिछले लॉन्च के बाद अकाउंट की `.claude.json` बदली है या नहीं, और बदली हो तभी उसके सर्वर parse करता है।
4. ccam ख़ुद को Claude Code से बदल देता है (`exec`)।

यह आर्ग्युमेंट `claude` के ठीक बाद, आपके आर्ग्युमेंट से पहले आता है:

<!-- motion:launch-mcp -->

पाथ `--mcp-config=<path>` के रूप में एक ही आर्ग्युमेंट में जाता है, दो आर्ग्युमेंट में बँटकर नहीं। Claude Code का `--mcp-config` कई मान लेता है, इसलिए `claude --mcp-config a.json "prompt"` में prompt को दूसरी कॉन्फ़िग फ़ाइल समझ लिया जाता और कमांड `MCP config file not found` के साथ विफल हो जाती। एक आर्ग्युमेंट वाले रूप में यह समस्या नहीं आती, इसलिए उसके बाद दिया गया prompt या subcommand ठीक काम करता है। ccam आर्ग्युमेंट में से Claude Code का subcommand उसी तरह पढ़ता है जैसे Claude Code पढ़ता है, यानी विकल्पों को उनके मानों समेत छोड़ते हुए। जहाँ Claude Code यह flag नहीं मानता, वहाँ ccam इसे नहीं जोड़ता: `remote-control` या `rc` के लिए (नीचे देखें), सबसे पहले दी गई background-session कमांड (`attach`, `logs`, `stop`, `kill`, `respawn`, `rm`) के लिए, और `ccam work mcp list`, `get` और `remove` के लिए। इन तीनों में ccam इसकी जगह standard error पर ग्रुप के सर्वरों के नाम बताता है:

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

बाक़ी हर subcommand और हर session में यह flag रहता है। Claude Code अकाउंट के अपने सर्वरों के साथ `--mcp-config` वाले सर्वर भी लोड करता है; नाम टकराने पर `.claude.json` वाली एंट्री की चलती है। flag strategy `.claude.json` में केवल इन मौक़ों पर लिखती है: Remote Control के लिए, जब कोई अकाउंट MCP साझा करना छोड़ता है या फिर से शुरू करता है ([नीचे](#leaving-and-joining)), और `ccam mcp import` के लिए।

`claude remote-control` (`rc`) कोई `--mcp-config` नहीं लेता, और उसके sessions सर्वर केवल `.claude.json` से पढ़ते हैं। `ccam work rc` के लिए ccam flag नहीं जोड़ता, और टर्मिनल पर पूछता है कि क्या ग्रुप के सर्वर बैकअप के साथ `.claude.json` में कॉपी कर दिए जाएँ, जैसा `sync` strategy करती है। जब तक कॉपी न बने, ccam हर बार पूछता है; उसके बाद तभी दोबारा पूछता है जब ग्रुप की `mcp.json` बदले या कोई कॉपी किया गया सर्वर ग़ायब हो जाए ([Remote Control](/guides/remote-control#what-ccam-does))। नाम टकराने पर ऐसी कॉपी `--mcp-config` पर भारी पड़ती है, इसलिए `ccam mcp add`, `add-json`, `remove` और `import` ग्रुप के दूसरे अकाउंट्स में रखी कॉपियों को भी अपडेट करते हैं:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

`✓ Updated` वाली लाइन तभी दिखती है जब कोई कॉपी बदली हो। ccam के किसी पुराने वर्ज़न की बनाई कॉपी भी इसी तरह अपडेट हो जाती है, और `ccam migrate` के बाद वाली कॉपी भी।

session के अंदर `claude mcp add` से जोड़ा गया सर्वर केवल उसी अकाउंट की `.claude.json` में जाता है। बिना विकल्प के `claude mcp add` local scope इस्तेमाल करता है: सर्वर केवल उसी अकाउंट के लिए, उसी एक फ़ोल्डर में लोड होता है (`-s user` देने पर वह अकाउंट के हर फ़ोल्डर में मिलता है)। ccam यह बदलाव होते समय नहीं देख सकता, क्योंकि तब तक Claude Code ccam process की जगह ले चुका होता है, इसलिए वह अगले लॉन्च पर जाँचता है। `seen` फ़ाइल में `.claude.json` के बदलने का समय और पहले बताए जा चुके सर्वरों के नाम रहते हैं। समय अलग हो, तो ccam नामों की तुलना ग्रुप से करता है और हर नए सर्वर के लिए एक बार सुझाव प्रिंट करता है, आपके जवाब का इंतज़ार किए बिना। यह दोनों strategies में होता है:

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

अगर अकाउंट के किसी अपने सर्वर का नाम ग्रुप के किसी सर्वर जैसा हो, तो सुझाव उसका नाम भी बताता है, क्योंकि उस अकाउंट के sessions में अकाउंट वाले सर्वर की ही चलती है।

`mcp_strategy = "sync"` होने पर सर्वर `claude mcp list` और `/mcp` में साधारण user सर्वरों की तरह दिखते हैं, और ccam लॉन्च से पहले उन्हें हर अकाउंट की `.claude.json` में लिखता है:

<!-- motion:mcp-sync -->

1. ccam ग्रुप की `mcp.json` के बदलने के समय की तुलना `sync-stamp` से करता है, और अकाउंट की `.claude.json` की तुलना उससे जो उसने पिछली बार देखा था। दोनों में से कुछ न बदला हो, तो आगे कुछ नहीं होता। वरना वह यह भी जाँचता है कि ग्रुप का हर सर्वर अब भी `.claude.json` में है, और ग़ायब हुई कॉपी वापस रख देता है (`put back group default's MCP servers that were gone from account work's .claude.json: ctx`)।
2. वह Claude Code का अपना lock लेता है, यानी फ़ाइल के बगल में `mkdir` से बना फ़ोल्डर `.claude.json.lock`। वह 2 सेकंड तक इंतज़ार करता है, और 10 सेकंड से पुराने lock को बेकार मान लेता है, जैसा Claude Code की lock library करती है।
3. वह मौजूदा `.claude.json` को state फ़ोल्डर के `backups/` में सेव करता है और सबसे नए 5 बैकअप रखता है।
4. वह ग्रुप का हर सर्वर `mcpServers` में सेट करता है, पहले लिखे गए वे सर्वर हटाता है जो अब ग्रुप में नहीं हैं, और कुछ बदला हो तभी फ़ाइल को उसके मूल mode के साथ atomically लिखता है। वह केवल अपनी लिखी उन कॉपियों को बदलता या हटाता है जिन्हें तब से किसी ने नहीं बदला। अगर अकाउंट के पास ग्रुप के किसी सर्वर के नाम वाला अपना सर्वर है, तो ccam अकाउंट वाला सर्वर रखता है और एक बार यह बता देता है: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`।
5. वह हर कॉपी के hash के साथ नया stamp दर्ज करता है, और Claude Code `--mcp-config` के बिना शुरू होता है।

अगर अकाउंट का कोई session चल रहा हो, चाहे Claude Code किसी भी तरह शुरू हुआ हो, तो ccam `ccam: account work is already running, skipping MCP sync` कहकर sync छोड़ देता है, क्योंकि चलते समय Claude Code `.claude.json` को दोबारा लिखता रहता है। sync विफल हो, तो ccam `ccam: MCP sync failed (launching anyway): …` प्रिंट करता है और फिर भी लॉन्च करता है।

### ग्रुप छोड़ना और फिर से जुड़ना

जो अकाउंट MCP साझा करना बंद करता है (`ccam group leave`, `ccam group set --remove mcp`, `ccam group remove --leave`), उसके पास ग्रुप के सर्वर बने रहते हैं: योजना उन्हें बैकअप के साथ उसकी `.claude.json` में कॉपी करती है, और उसी नाम वाले उसके अपने सर्वर जैसे हैं वैसे रहते हैं। `--fresh` के साथ उसे कोई सर्वर नहीं मिलता, और योजना उन सर्वरों की सूची देती है जो अब लोड नहीं होंगे। जब वह उन सर्वरों वाले ग्रुप में फिर से जुड़ता है, तो रखी गई जिन कॉपियों को किसी ने नहीं बदला, वे हट जाती हैं, ताकि ग्रुप में बाद में हुए बदलाव उस तक पहुँचें।

`ccam mcp import` किसी अकाउंट के अपने सर्वर उसके ग्रुप में ले जाता है:

<!-- motion:mcp-import -->

ccam अकाउंट के सभी सर्वर पढ़ता है, उसके अपने भी और केवल एक फ़ोल्डर वाले भी, और हर एक की तुलना ग्रुप के उसी नाम वाले सर्वर से करता है; इसमें keys का क्रम और spacing नहीं गिने जाते। फ़ोल्डर वाला सर्वर ग्रुप का सर्वर बनकर हर फ़ोल्डर में मिलने लगता है (`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`); अगर एक ही नाम की दो अलग फ़ोल्डर वाली परिभाषाएँ हों, तो ccam मना कर देता है। plugin के सर्वर इसमें नहीं आते, क्योंकि उन्हें plugin ख़ुद लाता है। जो सर्वर ग्रुप में नहीं है, या उसी परिभाषा के साथ है, वह कॉपी हो जाता है। अलग परिभाषा वाले सर्वर को ccam छोड़ देता है, क्योंकि बाक़ी सभी अकाउंट ग्रुप वाली परिभाषा ही इस्तेमाल करते हैं:

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

`--force` के साथ ccam पहले पिछली `mcp.json` को ग्रुप फ़ोल्डर के अंदर `.ccam-backup/<time>/mcp.json` में सेव करता है, फिर ग्रुप का सर्वर बदल देता है। फिर ccam कॉपी हो चुकी एंट्री अकाउंट की `.claude.json` से हटाता है: अकाउंट की अपनी और फ़ोल्डर वाली, दोनों एक ही बार में लिखकर, उसी lock को लेकर और state फ़ोल्डर में बैकअप लेने के बाद। फ़ाइल पढ़ने से लेकर इन एंट्री के हटने तक ccam ग्रुप की `mcp.json` को lock रखता है, ताकि इस बीच कोई ग्रुप से सर्वर न हटा दे। ऐसा करना ज़रूरी है, क्योंकि नाम टकराने पर अकाउंट की एंट्री की ही चलती। `--keep-local` के साथ एंट्री अकाउंट की `.claude.json` में ही रहती हैं।

## सुरक्षा और विशेष स्थितियाँ

- **साइन-इन।** जो सर्वर OAuth से साइन इन करते हैं, वे अपने tokens सर्वर सूची में नहीं, बल्कि हर अकाउंट की `.credentials.json` (`mcpOAuth`) में रखते हैं, इसलिए सर्वर साझा करने से उसका साइन-इन साझा नहीं होता। हर अकाउंट में एक बार `/mcp` से साइन इन करें। ccam कभी साइन-इन कॉपी नहीं करता, और [`ccam migrate`](/features/migrate) भी नहीं: कॉपी किया गया refresh token बाक़ी हर धारक को लॉग आउट कर देता है। [`ccam ext`](/features/ext) और `ccam doctor` उन सर्वरों के नाम बताते हैं जिनमें कोई अकाउंट साइन इन नहीं है जबकि दूसरा अकाउंट है, और `ccam next --continue` बताता है कि नए अकाउंट में कौन-से साइन-इन नहीं हैं। ग्रुप को कभी कोई लॉगिन फ़ाइल नहीं मिलती।
- **चल रहे अकाउंट।** `import` ग्रुप में कॉपी तो कर देता है, लेकिन चल रहे अकाउंट की अपनी एंट्री नहीं छूता और यह बता देता है; session ख़त्म होने के बाद इसे दोबारा चलाएँ। sync चल रहे अकाउंट्स को छोड़ देता है। दोनों ccam के बिना शुरू हुए Claude Code sessions को भी पहचान लेते हैं।
- **Remote Control के लिए बनी कॉपियाँ।** चल रहे अकाउंट की कॉपी को ccam नहीं छूता: `Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` `mcp_strategy = "sync"` के साथ कुछ भी अपडेट करने की ज़रूरत नहीं होती, क्योंकि हर लॉन्च sync करता है।
- **ख़राब फ़ाइलें।** अगर `.claude.json` सही JSON नहीं है, तो sync उसे नहीं छूता और त्रुटि बताता है। अगर 2 सेकंड में lock न मिले, तो ccam `could not lock … (Claude Code is writing the file)` बताता है।
- **MCP साझा न करने वाले अकाउंट।** `import` मना कर देता है और कहता है कि पहले अकाउंट को MCP साझा करने वाले किसी ग्रुप में डालें (`ccam group join <group> side`)।
- **ग्रुप के नाम।** `-g` केवल ग्रुप का नाम लेता है; यह नाम `groups/` के नीचे एक फ़ोल्डर बनता है, इसलिए ccam `../x` जैसे नाम नहीं मानता।

## संबंधित

- [अकाउंट्स के बीच साझा करना](/features/share)
- [मौजूदा सेटअप कॉपी करना](/features/migrate)
- [ccam के साथ Remote Control इस्तेमाल करना](/guides/remote-control)
- [कमांड संदर्भ](/docs/commands)
