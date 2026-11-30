---
title: "शेअर केलेले MCP सर्व्हर"
description: "ccam mcp add, add-json, list, remove आणि import ने प्रत्येक गटासाठी MCP सर्व्हरची एकच यादी ठेवा; ती --mcp-config ने दिली जाते किंवा प्रत्येक खात्यात sync होते."
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

सगळ्या खात्यांसाठी एकदाच MCP सर्व्हर जोडायला `ccam mcp` वापरा, आणि एका सत्रात जोडलेला सर्व्हर इतर खात्यांशी शेअर करायला `ccam mcp import`. Claude Code user MCP सर्व्हर `.claude.json` मध्ये ठेवते, आणि खात्याचे लॉगिनही याच फाइलमध्ये असते. त्यामुळे ही फाइल खात्यांमध्ये शेअर करता येत नाही. म्हणून ccam शेअर केलेले सर्व्हर `mcp.json` या गटाच्या फाइलमध्ये ठेवते, आणि Claude Code सुरू करताना ती गटातील प्रत्येक खात्याला देते.

## वापर

`ccam mcp list` काहीही बदलत नाही आणि `--dry-run` स्वीकारते. `add`, `add-json`, `remove` आणि `import` हा पर्याय नाकारतात आणि काहीही बदलत नाहीत. यांपैकी कोणत्याही कमांडनंतर `-h` किंवा `--help` दिल्यास तिची मदत दिसते.

### सर्व्हर जोडणे

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

`ccam mcp add <name> -- <command>` स्थानिक (stdio) सर्व्हर जोडते: `--` नंतरची कमांड तिच्या आर्ग्युमेंट्ससह Claude Code चालवते. `-e` किंवा `--env KEY=VALUE` त्या कमांडला environment variable देते, आणि हा पर्याय अनेकदा देता येतो.

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

`--url` रिमोट सर्व्हर जोडते; Claude Code त्याच्यापर्यंत नेटवर्कवरून पोहोचते. कसे पोहोचायचे ते `--transport` ठरवते: `http` (डीफॉल्ट) किंवा `sse`. `--header 'Name: value'` प्रत्येक विनंतीसोबत HTTP header पाठवते, उदा. token, आणि हा पर्यायही अनेकदा देता येतो. `add` ला `--` नंतर कमांड किंवा `--url` यांपैकी एक लागतेच; नाहीतर ते `a command to run (after --) or --url is required` असे सांगून अयशस्वी होते. `--header` फक्त `--url` सर्व्हरना लागू होते, आणि `--env` फक्त कमांड चालवणाऱ्या सर्व्हरना.

बदल प्रत्येक खाते पुढच्या वेळी सुरू होईल तेव्हापासून लागू होतो; चालू सत्रे सुरू होताना मिळालेले सर्व्हरच वापरत राहतात:

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

गटात आधीच असलेले नाव पुन्हा जोडल्यास त्याची व्याख्या बदलते, आणि ccam `added` ऐवजी `updated` छापते. खाते त्या गटात असेल आणि गट MCP शेअर करत असेल (`ccam group set <group> --add mcp`) तरच सर्व्हर त्या खात्यापर्यंत पोहोचतात; गट MCP शेअर करत नसेल तर `add` तसे सांगते.

### JSON वरून सर्व्हर जोडणे

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

`ccam mcp add-json` ला `claude mcp add-json` सारखाच JSON चालतो. व्याख्या `command` किंवा `url` असलेला object असायला हवी.

### गट निवडणे

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g` किंवा `--group` सर्व्हर दुसऱ्या गटात ठेवते. हा पर्याय न दिल्यास, खाती ज्या गटामार्फत MCP शेअर करतात असा एकच गट असेल तर `add`, `add-json` आणि `remove` तो गट वापरतात; नाहीतर `default`. `import` नेहमी खाते ज्या गटामार्फत MCP शेअर करते तोच गट वापरते, आणि `list` प्रत्येक गट दाखवते, त्यामुळे या दोघांवर `-g` चा परिणाम होत नाही.

### सर्व्हरची यादी पाहणे आणि सर्व्हर काढणे

```sh
ccam mcp list
ccam mcp remove ctx
```

`ccam mcp list` प्रत्येक गटाचे सर्व्हर दाखवते:

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

गटांच्या खाली ते इतर खात्यांपर्यंत न पोहोचणारा प्रत्येक सर्व्हर सांगते:

- खात्याने फक्त स्वतःसाठी जोडलेल्या सर्व्हरसाठी `only in account work: pg`;
- एकाच फोल्डरसाठी जोडलेल्या सर्व्हरसाठी (साधे `claude mcp add`, खाली पाहा) `only in account side, for /home/me/code/app only: notes`;
- खात्याच्या स्वतःच्या सर्व्हरचे नाव गटातील सर्व्हरसारखेच असेल तेव्हा `account work has its own …, used in its sessions in place of the group's`;
- या फोल्डरची `.mcp.json`, आणि ती ज्या खात्यांच्या मंजुरीची वाट पाहत आहे ती खाती (`waiting for approval in`);
- `in no account, only in ~/.claude.json (plain claude's)` असलेले सर्व्हर, आणि त्यांना कॉपी करणारी [`ccam migrate --mcp`](/features/migrate) कमांड.

`ccam mcp remove ctx` सर्व्हर गटातून काढते, आणि Remote Control सुरू करताना खात्यांच्या `.claude.json` मध्ये झालेल्या प्रतींमधूनही काढते.

### खात्याचे स्वतःचे सर्व्हर शेअर करणे

```sh
ccam mcp import work
ccam mcp import work gh --force
```

`ccam mcp import work` फक्त `work` कडे असलेले सर्व्हर, एकाच फोल्डरसाठी असलेल्या सर्व्हरसह, हे खाते ज्या गटामार्फत MCP शेअर करते त्या गटात हलवते, आणि बॅकअप घेऊन ते त्याच्या `.claude.json` मधून काढते. गटात त्याच नावाचा पण वेगळ्या व्याख्येचा सर्व्हर आधीच असेल, तर ccam तो सर्व्हर वगळते. `--force` त्याऐवजी जुनी `mcp.json` सेव्ह करून गटाची व्याख्या बदलते, आणि `--keep-local` खात्याच्या `.claude.json` मधील नोंदी तशाच ठेवते ([कसे](#leaving-and-joining)).

## हे कसे काम करते

यात गुंतलेल्या फाइल्स:

- `~/.local/share/ccam/groups/<group>/mcp.json`: शेअर केलेले सर्व्हर, `{"mcpServers": {…}}` या रूपात, म्हणजे `--mcp-config` वाचतो त्याच फॉरमॅटमध्ये. सर्व्हरच्या नोंदींमध्ये अनेकदा API keys असतात, म्हणून ccam ही फाइल तात्पुरती फाइल आणि rename वापरून `0600` mode ने लिहिते, आणि तेही फक्त `<group>/.mcp.json.lock` हा lock घेऊनच. त्यामुळे एकाच वेळी चाललेल्या दोन `ccam mcp add` कमांड्सनी जोडलेले दोन्ही सर्व्हर टिकतात.
- `~/.local/share/ccam/profiles/<name>/.claude.json`: खात्याचे सर्व्हर असलेली Claude Code ची स्वतःची फाइल. ccam यातील फक्त `mcpServers` चे मूल्य वाचते, तीच एक key शोधून, आणि Claude Code सुरू करताना संपूर्ण फाइल कधीच parse करत नाही.
- `~/.local/state/ccam/mcp/<name>/`: `seen` फाइल, `sync-stamp` (ccam ने लिहिलेल्या प्रत्येक प्रतीच्या hash सह, म्हणजे कोणीही न बदललेली प्रत आणि तुम्ही बदललेली प्रत यातला फरक ccam ला कळतो), `sync-checked` (sync पद्धतीने शेवटी काय पाहिले), `kept` (MCP शेअरिंग सोडताना खात्याने ठेवलेले सर्व्हर) आणि `.claude.json` चे बॅकअप.

यासाठी दोन पद्धती आहेत, आणि त्यांपैकी कोणती वापरायची ते `~/.config/ccam/config.toml` मधील `mcp_strategy` ठरवते. डीफॉल्ट पद्धत म्हणजे flag पद्धत:

<!-- motion:mcp-flag -->

1. ccam खात्याचा MCP गट शोधते, आणि गटाची `mcp.json` आहे की नाही हे एका `stat` ने तपासते, फाइल parse न करता.
2. ccam `--mcp-config=<path>` हे `claude` च्या लगेच नंतर, तुमच्या आर्ग्युमेंट्सच्या आधी ठेवते. त्यामुळे तुम्ही दिलेले `--mcp-config` किंवा `--strict-mcp-config` त्यावर लागू होतातच.
3. मागच्या वेळेपासून खात्याची `.claude.json` बदलली आहे का ते ccam तपासते, आणि बदलली असेल तरच तिचे सर्व्हर parse करते.
4. ccam स्वतःच्या जागी Claude Code चालवते (`exec`).

हा आर्ग्युमेंट `claude` च्या लगेच नंतर, तुमच्या आर्ग्युमेंट्सच्या आधी जातो:

<!-- motion:launch-mcp -->

ccam हा पाथ दोन आर्ग्युमेंट्स म्हणून नाही, तर `--mcp-config=<path>` या एकाच आर्ग्युमेंटच्या रूपात देते. Claude Code चा `--mcp-config` एकापेक्षा जास्त मूल्ये स्वीकारतो, त्यामुळे `claude --mcp-config a.json "prompt"` मध्ये prompt दुसरी config फाइल समजला जाईल आणि `MCP config file not found` अशी त्रुटी येईल. एका आर्ग्युमेंटच्या रूपामुळे हे टळते, आणि त्यानंतर दिलेला prompt किंवा subcommand व्यवस्थित चालतो. Claude Code चा subcommand ccam आर्ग्युमेंट्समधून Claude Code प्रमाणेच ओळखते, म्हणजे पर्याय आणि त्यांची मूल्ये वगळून. Claude Code जिथे हा flag नाकारते तिथे ccam तो देत नाही: `remote-control` किंवा `rc` साठी (खाली पाहा), सुरुवातीलाच दिलेल्या पार्श्वभूमीतील सत्राच्या कमांडसाठी (`attach`, `logs`, `stop`, `kill`, `respawn`, `rm`), आणि `ccam work mcp list`, `get` आणि `remove` साठी. या शेवटच्या तिघांसाठी ccam त्याऐवजी गटाच्या सर्व्हरची नावे standard error वर सांगते:

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

बाकी प्रत्येक subcommand आणि प्रत्येक सत्राला हा flag मिळतो. Claude Code खात्याच्या स्वतःच्या सर्व्हरसोबत `--mcp-config` मधील सर्व्हरही लोड करते; नाव सारखे असल्यास `.claude.json` मधील नोंद ग्राह्य धरली जाते. flag पद्धत `.claude.json` फक्त या वेळी लिहिते: Remote Control साठी, खाते MCP शेअरिंग सोडते किंवा त्यात पुन्हा सामील होते तेव्हा ([खाली](#leaving-and-joining)), आणि `ccam mcp import` साठी.

`claude remote-control` (`rc`) ला `--mcp-config` चालत नाही, आणि त्याची सत्रे सर्व्हर फक्त `.claude.json` मधून वाचतात. `ccam work rc` साठी ccam हा flag देत नाही. टर्मिनल असेल तर, गटाचे सर्व्हर `.claude.json` मध्ये कॉपी करायचे का ते ccam विचारते, आणि `sync` पद्धतीप्रमाणेच आधी बॅकअप घेते. प्रत तयार होईपर्यंत ते विचारत राहते; त्यानंतर गटाची `mcp.json` बदलली किंवा कॉपी केलेला एखादा सर्व्हर नाहीसा झाला तरच पुन्हा विचारते ([Remote Control](/guides/remote-control#what-ccam-does)). नाव सारखे असल्यास अशी प्रत `--mcp-config` वर वरचढ ठरते, म्हणून `ccam mcp add`, `add-json`, `remove` आणि `import` गटातील इतर खात्यांकडच्या प्रतीही अपडेट करतात:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

`✓ Updated` ही ओळ एखादी प्रत बदलली तरच दिसते. ccam च्या जुन्या आवृत्तीने तयार केलेली प्रत, आणि `ccam migrate` नंतरची प्रत, याच प्रकारे अद्ययावत होते.

सत्रात `claude mcp add` ने जोडलेला सर्व्हर फक्त त्या खात्याच्या `.claude.json` मध्ये जातो. साधे `claude mcp add` local scope वापरते: तो सर्व्हर फक्त त्या एका खात्यासाठी, त्या एका फोल्डरमध्ये लोड होतो (`-s user` दिल्यास तो खात्याला प्रत्येक फोल्डरमध्ये मिळतो). हे घडत असताना ccam ला दिसू शकत नाही, कारण तोपर्यंत Claude Code ने ccam process ची जागा घेतलेली असते. म्हणून ccam पुढच्या वेळी खाते सुरू करताना तपासते. `seen` फाइलमध्ये `.claude.json` शेवटची बदलल्याची वेळ आणि आधीच कळवलेल्या सर्व्हरची नावे असतात. वेळ वेगळी असेल तर ccam ती नावे गटाशी जुळवून पाहते, आणि प्रत्येक नव्या सर्व्हरसाठी एकदा सूचना छापते. यासाठी ते तुमच्या इनपुटची वाट पाहत नाही, आणि हे दोन्ही पद्धतींमध्ये होते:

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

खात्याच्या स्वतःच्या एखाद्या सर्व्हरचे नाव गटातील सर्व्हरसारखेच असेल, तर सूचनेत त्याचेही नाव येते, कारण त्या खात्याच्या सत्रांत खात्याचा सर्व्हर ग्राह्य धरला जातो.

`mcp_strategy = "sync"` असेल तर सर्व्हर `claude mcp list` आणि `/mcp` मध्ये साध्या user सर्व्हरसारखे दिसतात. यासाठी ccam Claude Code सुरू करण्याआधी ते प्रत्येक खात्याच्या `.claude.json` मध्ये लिहिते:

<!-- motion:mcp-sync -->

1. ccam गटाच्या `mcp.json` ची बदलाची वेळ `sync-stamp` शी, आणि खात्याच्या `.claude.json` ची वेळ मागच्या वेळी पाहिलेल्या वेळेशी जुळवते. दोन्हीपैकी काहीच बदलले नसेल तर पुढे काहीच होत नाही. नाहीतर गटातील प्रत्येक सर्व्हर अजूनही `.claude.json` मध्ये आहे का तेही ccam तपासते, आणि नाहीशी झालेली प्रत परत ठेवते (`put back group default's MCP servers that were gone from account work's .claude.json: ctx`).
2. ते Claude Code चाच lock घेते: फाइलशेजारचा `.claude.json.lock` हा फोल्डर, `mkdir` ने तयार केलेला. ते 2 सेकंदांपर्यंत वाट पाहते, आणि Claude Code ची lock library करते तसे 10 सेकंदांपेक्षा जुना lock शिळा मानते.
3. सध्याची `.claude.json` state फोल्डरमधील `backups/` मध्ये सेव्ह करते, आणि सर्वात नवे 5 बॅकअप ठेवते.
4. गटातील प्रत्येक सर्व्हर `mcpServers` मध्ये सेट करते, आधी लिहिलेले पण आता गटात नसलेले सर्व्हर काढते, आणि काही बदलले असेल तरच फाइल तिच्या मूळ mode सह atomically लिहिते. ccam फक्त स्वतः लिहिलेल्या आणि त्यानंतर कोणीही न बदललेल्या प्रतीच बदलते किंवा काढते. खात्याकडे गटातील सर्व्हरच्याच नावाचा स्वतःचा सर्व्हर असेल, तर ccam खात्याचा सर्व्हर ठेवते आणि एकदा तसे सांगते: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`.
5. प्रत्येक प्रतीच्या hash सह नवा stamp नोंदवते, आणि Claude Code `--mcp-config` शिवाय सुरू होते.

Claude Code कसेही सुरू केलेले असो, खात्याचे एखादे सत्र चालू असेल तर ccam `ccam: account work is already running, skipping MCP sync` असे सांगून sync वगळते, कारण Claude Code चालू असताना `.claude.json` पुन्हा लिहिते. sync अयशस्वी झाले तर ccam `ccam: MCP sync failed (launching anyway): …` छापते आणि तरीही Claude Code सुरू करते.

### गट सोडणे आणि पुन्हा सामील होणे

MCP शेअर करणे थांबवणारे खाते (`ccam group leave`, `ccam group set --remove mcp`, `ccam group remove --leave`) गटाचे सर्व्हर ठेवते: योजना ते सर्व्हर बॅकअप घेऊन त्याच्या `.claude.json` मध्ये कॉपी करते, आणि त्याच नावांचे खात्याचे स्वतःचे सर्व्हर तसेच राहतात. `--fresh` दिल्यास खात्याला एकही सर्व्हर मिळत नाही, आणि लोड होणे थांबणाऱ्या सर्व्हरची यादी योजना देते. ते खाते हे सर्व्हर असलेल्या गटात पुन्हा सामील झाले की ccam कोणीही न बदललेल्या जपलेल्या प्रती काढते, म्हणजे गटात नंतर झालेले बदल त्या खात्यापर्यंत पोहोचतात.

`ccam mcp import` खात्याचे स्वतःचे सर्व्हर त्याच्या गटात हलवते:

<!-- motion:mcp-import -->

ccam खात्याचे सर्व्हर वाचते, म्हणजे त्याचे स्वतःचे आणि फक्त एका फोल्डरसाठी असलेले, आणि प्रत्येक सर्व्हर गटातील त्याच नावाच्या सर्व्हरशी जुळवते. जुळवताना ccam keys चा क्रम आणि मोकळी जागा (spacing) विचारात घेत नाही. एका फोल्डरपुरता असलेला सर्व्हर गटाचा, प्रत्येक फोल्डरसाठीचा सर्व्हर बनतो (`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`); एकाच नावाच्या दोन वेगळ्या फोल्डर-व्याख्या असतील तर ccam नकार देते. plugin चे सर्व्हर ccam import साठी सुचवत नाही, कारण ते plugin सोबतच येतात. गटात नसलेला, किंवा गटात त्याच व्याख्येने असलेला सर्व्हर कॉपी होतो. वेगळी व्याख्या असलेला सर्व्हर ccam वगळते, कारण बाकीची सगळी खाती गटाचीच व्याख्या वापरतात:

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

`--force` दिल्यास ccam आधी जुनी `mcp.json` गटाच्या फोल्डरमधील `.ccam-backup/<time>/mcp.json` मध्ये सेव्ह करते, आणि मग गटाचा सर्व्हर बदलते. मग ccam कॉपी झालेल्या नोंदी खात्याच्या `.claude.json` मधून काढते: खात्याच्या स्वतःच्या आणि फोल्डरच्या नोंदी एकाच लेखनात, त्याच lock खाली, आणि state फोल्डरमध्ये बॅकअप घेऊन. गटाची `mcp.json` वाचल्यापासून त्या नोंदी काढेपर्यंत ccam ती फाइल lock करून ठेवते, त्यामुळे मधल्या वेळात कोणीही गटातून तो सर्व्हर काढू शकत नाही. हे आवश्यक आहे, कारण नाव सारखे असल्यास खात्याची नोंद गटाच्या नोंदीवर वरचढ ठरेल. `--keep-local` दिल्यास नोंदी खात्याच्या `.claude.json` मध्ये तशाच राहतात.

## सुरक्षितता आणि अपवादात्मक स्थिती

- **साइन-इन्स.** OAuth ने साइन इन करणारे सर्व्हर आपले tokens सर्व्हरच्या यादीत नाही, तर प्रत्येक खात्याच्या `.credentials.json` मध्ये (`mcpOAuth`) ठेवतात. त्यामुळे सर्व्हर शेअर केला तरी त्याचे साइन-इन शेअर होत नाही. प्रत्येक खात्यात `/mcp` ने एकदा साइन इन करा. ccam साइन-इन्स कधीच कॉपी करत नाही, आणि [`ccam migrate`](/features/migrate) सुद्धा नाही: refresh token कॉपी केले तर ते token असलेले बाकीचे सगळे लॉग आउट होतात. दुसरे खाते साइन इन असताना हे खाते ज्या सर्व्हरमध्ये साइन इन नाही, त्या सर्व्हरची नावे [`ccam ext`](/features/ext) आणि `ccam doctor` सांगतात, आणि नव्या खात्यात कोणती साइन-इन्स नाहीत ते `ccam next --continue` सांगते. गटाला कधीच लॉगिन फाइल मिळत नाही.
- **चालू खाती.** `import` गटात कॉपी करते, पण चालू असलेल्या खात्याच्या स्वतःच्या नोंदी तशाच ठेवते आणि तसे सांगते; सत्र संपल्यानंतर ते पुन्हा चालवा. sync चालू खाती वगळते. ccam शिवाय सुरू झालेली Claude Code सत्रेही या दोघांना ओळखता येतात.
- **Remote Control साठीच्या प्रती.** चालू असलेल्या खात्याच्या प्रतीला ccam हात लावत नाही: `Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` `mcp_strategy = "sync"` असेल तर काहीच अपडेट करावे लागत नाही, कारण प्रत्येक वेळी Claude Code सुरू करताना sync होते.
- **बिघडलेल्या फाइल्स.** `.claude.json` वैध JSON नसेल तर sync तिला हात लावत नाही आणि त्रुटी सांगते. 2 सेकंदांत lock घेता आला नाही तर ccam `could not lock … (Claude Code is writing the file)` असे कळवते.
- **MCP शेअर न करणारी खाती.** `import` नकार देते, आणि आधी ते खाते MCP शेअर करणाऱ्या गटात घालायला सांगते (`ccam group join <group> side`).
- **गटांची नावे.** `-g` ला फक्त गटाचे नाव चालते. ते नाव `groups/` खाली फोल्डर बनते, म्हणून ccam `../x` सारखी नावे नाकारते.

## संबंधित

- [खात्यांमधील शेअरिंग](/features/share)
- [आधीचा सेटअप कॉपी करणे](/features/migrate)
- [ccam सोबत Remote Control वापरणे](/guides/remote-control)
- [कमांड संदर्भ](/docs/commands)
