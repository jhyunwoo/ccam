---
title: "ccam सोबत Remote Control वापरणे"
description: "ccam <name> rc ने कोणत्याही खात्याने Claude Code Remote Control सुरू करा. लागू पर्याय, ccam शेअर केलेले MCP सर्व्हर कॉपी करायला का विचारते आणि अडचणींवर उपाय."
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc` हे `work` खात्याने Claude Code चे Remote Control सुरू करते. त्यामुळे या कॉम्प्युटरवरील सत्रे तुम्ही claude.ai/code वरून किंवा Claude मोबाइल ॲपमधून नियंत्रित करू शकता. हे `claude rc` सारखेच चालते, फरक एकच: खाते MCP सर्व्हर शेअर करत असेल, तर ते सर्व्हर खात्याच्या `.claude.json` मध्ये कॉपी करायचे का, असे ccam एकदा विचारते, कारण Remote Control ची सत्रे सर्व्हर फक्त त्याच फाइलमधून वाचतात.

## सुरू करा

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc` हे `work` खात्याने Remote Control सुरू करते, आणि `ccam 2 rc` हे `ccam list` मध्ये 2 क्रमांक असलेल्या खात्याने. `remote-control` हे `rc` चे लांब नाव आहे. [शॉर्टकट](/features/shortcuts) सुद्धा असाच चालतो: `ccwork rc` म्हणजेच `ccam work rc`. ज्या फोल्डरमध्ये काम करायचे आहे तिथे ही कमांड चालवा, आणि मग `work` च्याच Claude खात्याने साइन इन केलेले claude.ai/code किंवा Claude ॲप उघडा.

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

`rc` नंतरचे पर्याय जसेच्या तसे Remote Control कडे जातात: `--name laptop` claude.ai/code मध्ये दिसणाऱ्या सत्राला नाव देते, आणि `--spawn worktree` प्रत्येक नवे सत्र त्याच्या स्वतःच्या git worktree मध्ये सुरू करते ([Remote Control चे पर्याय](#remote-control-options)).

```sh
ccam --dry-run work rc
```

खात्याच्या नावाआधी `--dry-run` दिले तर ccam कमांड चालवण्याऐवजी ती फक्त छापते ([ccam चे पर्याय](#ccam-options-and-settings)).

## पर्याय

इथे दोन प्रकारचे पर्याय एकत्र येतात. ccam चे स्वतःचे पर्याय खात्याच्या नावाआधी लिहितात किंवा ccam च्या सेटिंग्जमध्ये ठेवतात. Remote Control चे पर्याय `rc` नंतर लिहितात, आणि ते जसेच्या तसे Claude Code कडे जातात.

### ccam चे पर्याय आणि सेटिंग्ज

| पर्याय किंवा सेटिंग | काय करते | डीफॉल्ट |
| --- | --- | --- |
| `--dry-run` (खात्याच्या नावाआधी) | environment आणि कमांड छापते, आणि MCP बद्दलची सूचना असेल तर तीही. काहीही विचारत नाही आणि कॉपीही करत नाही | बंद |
| `~/.config/ccam/config.toml` च्या सुरुवातीला `mcp_strategy = "sync"` | Remote Control असो वा नसो, प्रत्येक सुरुवातीआधी गटाचे सर्व्हर `.claude.json` मध्ये कॉपी करते, त्यामुळे कधीच काही विचारले जात नाही | `"flag"` |
| `ccam group leave <group> work` | खात्यासोबत MCP शेअर करणाऱ्या गटातून ते खाते बाहेर काढते. गटाचे सर्व्हर खात्याच्या `.claude.json` मध्ये त्याचे स्वतःचे म्हणून कॉपी होतात, त्यामुळे Remote Control ला ते मिळतात आणि काही विचारले जात नाही; `--fresh` दिले तर खाते फक्त स्वतःच्या सर्व्हरसह सुरू होते | `default` मध्ये |

खाते MCP सर्व्हर शेअर करत असेल आणि त्याच्या `.claude.json` मध्ये गटाची सध्याची यादी नसेल, किंवा कॉपी केलेला एखादा सर्व्हर त्यातून गेला असेल, तर ccam `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]` असे विचारते. `y` दिले तर सर्व्हर कॉपी होतात; `N` किंवा Enter दिले तर Remote Control त्यांच्याशिवाय सुरू होते.

### Remote Control चे पर्याय

`rc` नंतरचे सगळे Claude Code चे असते. खाली Claude Code 2.1.304 मधील `claude remote-control` चे पर्याय दिले आहेत. तुमच्या आवृत्तीची यादी `ccam work rc --help` छापते.

| पर्याय | काय करते |
| --- | --- |
| `--name <name>` | claude.ai/code मध्ये दिसणारे सत्राचे नाव |
| `--remote-control-session-name-prefix <prefix>` | आपोआप बनणाऱ्या सत्र-नावांचा उपसर्ग (डीफॉल्ट: होस्टचे नाव) |
| `-c`, `--continue` | या फोल्डरसाठी Remote Control ने शेवटी नोंदवलेल्या सत्राशी पुन्हा जोडणी, साधारण 4 तासांच्या आत |
| `--session-id <id>` | ठरावीक सत्राशी पुन्हा जोडणी |
| `--permission-mode <mode>` | नव्या सत्रांसाठी permission mode: `acceptEdits`, `auto`, `bypassPermissions`, `default`, `dontAsk` किंवा `plan` |
| `--spawn <mode>` | `same-dir` (डीफॉल्ट), `worktree` (प्रत्येक सत्रासाठी एक git worktree) किंवा `session` (एकच सत्र; ते संपले की Remote Control बंद होते) |
| `--capacity <N>` | `same-dir` आणि `worktree` मोडमध्ये एकाच वेळी चालणाऱ्या सत्रांची कमाल संख्या (डीफॉल्ट 32) |
| `--[no-]create-session-in-dir` | सुरू होतानाच सध्याच्या फोल्डरमध्ये पहिले सत्र तयार करणे (डीफॉल्ट: चालू) |
| `--[no-]chrome` | नव्या सत्रांसाठी Claude in Chrome (डीफॉल्ट: बंद) |
| `-d`, `--debug`, `--debug-file <path>`, `-v`, `--verbose` | डीबग आणि सविस्तर आउटपुट |

Claude Code ज्या पद्धतीने कमांड वाचते त्याच पद्धतीने ccam ती वाचते: पर्याय त्यांच्या मूल्यांसह बाजूला ठेवून. त्यामुळे `ccam work rc --name laptop` आणि `ccam work --model opus rc` दोन्ही Remote Control सुरू करतात. ccam ला माहीत नसलेला पर्याय मूल्य नसलेला पर्याय मानला जातो; म्हणून खात्रीसाठी `rc` खात्याच्या नावानंतर लगेच लिहा.

## ccam काय करते

Remote Control सुरू करतानाही नेहमीच्याच पायऱ्या होतात ([खाते बदलणे](/features/launch)). फरक फक्त MCP च्या पायरीत असतो:

<!-- motion:launch-rc -->

1. इतर कोणत्याही सुरुवातीप्रमाणे ccam खाते शोधते, त्याच्या शेअर लिंक तपासते आणि `claude` कुठे आहे ते ठरवते.
2. कमांड `rc` किंवा `remote-control` आहे हे ओळखून ccam `--mcp-config` वगळते.
3. खाते MCP सर्व्हर शेअर करत असेल, तर ccam गटाची `mcp.json` आणि `~/.local/state/ccam/mcp/work/` मधील `sync-stamp` यांची तुलना करते, आणि गटाचा प्रत्येक सर्व्हर अजून `.claude.json` मध्ये आहे का ते तपासते. `.claude.json` मध्ये आधीच सध्याचे सर्व्हर असतील, किंवा गटाकडे एकही सर्व्हर नसेल, तर ccam थेट 6 व्या पायरीवर जाते.
4. नाहीतर सत्रांना कोणते सर्व्हर मिळणार नाहीत ते सांगते:

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. `y` दिले तर ccam `.claude.json` चा बॅकअप ठेवते, Claude Code चाच lock घेते, गटाचे सर्व्हर `mcpServers` मध्ये जोडते आणि खात्याचे इतर सर्व्हर तसेच ठेवते. गटातील एखाद्या सर्व्हरच्याच नावाचा खात्याचा स्वतःचा सर्व्हर असेल, तर ccam खात्याचा सर्व्हर ठेवते आणि तसे सांगते. `N` दिले, टर्मिनल नसेल, किंवा खाते चालू असेल, तर ccam काहीही बदलत नाही आणि तसे सांगते:

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. ccam सत्राची नोंद करते, `CLAUDE_CONFIG_DIR` खात्याच्या फोल्डरवर सेट करते, आणि `exec` वापरून स्वतःच्या जागी `claude rc` चालवते.

त्यानंतर Remote Control सर्व्हर म्हणून चालू राहते. Remote Control सुरू करत असलेले प्रत्येक सत्र त्या process ची child process असते, म्हणून प्रत्येक सत्र `work` खात्यानेच चालते: `work` चे लॉगिन, सेटिंग्ज आणि संभाषण इतिहास वापरून, आणि त्याचा वापर `work` च्या वापर मर्यादेत मोजला जातो. ccam ने सुरू केलेला Remote Control सर्व्हर चालू असेपर्यंत ccam ते खाते चालू आहे असे मानते. नुसत्या `claude remote-control` ने सुरू केलेला सर्व्हर त्याच्याकडे सत्रे असतील तेव्हाच गणला जातो; अजून एकही सत्र नसलेला असा सर्व्हर ccam ला दिसत नाही.

dry run मध्ये हा फरक दिसतो. नेहमीच्या सुरुवातीत गटाचे सर्व्हर आर्ग्युमेंट म्हणून दिले जातात, Remote Control मध्ये नाही:

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## हे असे का चालते

**Remote Control ला `--mcp-config` चालत नाही.** नेहमीच्या सुरुवातीला ccam गटाचे सर्व्हर Claude Code ला `--mcp-config=<path>` म्हणून देते, आणि Claude Code च्या फाइल्समध्ये कधीच लिहीत नाही. `claude remote-control` हा पर्याय कमांडच्या नावाआधी दिला तर नाकारते, आणि नावानंतर दिला तरी स्वीकारत नाही. त्यामुळे ccam 0.6.0 च्या आधी MCP सर्व्हर शेअर करणाऱ्या प्रत्येक खात्यासाठी `ccam work rc` अयशस्वी होत असे. आता ccam हा पर्याय वगळते.

**त्याची सत्रे सर्व्हर फक्त `.claude.json` मधून वाचतात.** Remote Control सुरू करत असलेल्या सत्रांना कमांड लाइनवरचे पर्याय मिळत नाहीत. वापरकर्ता-स्तरावरचे MCP सर्व्हर त्यांना फक्त खात्याच्या `.claude.json` मध्येच सापडतात. त्याच फाइलमध्ये खात्याचा लॉगिन तपशील आणि प्रत्येक फोल्डरची स्थितीही असते, म्हणून `settings.json` प्रमाणे ccam ती शेअर केलेल्या प्रतीशी लिंक करू शकत नाही. सत्रांना शेअर केलेली यादी देण्याचा एकमेव मार्ग म्हणजे सर्व्हर त्या फाइलमध्ये कॉपी करणे.

**लिहिण्याआधी ccam विचारते.** डीफॉल्ट flag पद्धतीत ccam खाते सुरू करताना `.claude.json` ला हात लावत नाही. Remote Control हीच एक सुरुवात अशी आहे जिथे ccam ला त्या फाइलमध्ये लिहावे लागते, म्हणून ते आधी विचारते, बॅकअप ठेवते, आणि `mcpServers` सोडून दुसऱ्या कशालाही हात लावत नाही. (खाते सुरू करण्याव्यतिरिक्त, MCP शेअरिंगमधून बाहेर पडणे किंवा त्यात सामील होणे आणि `ccam mcp import` सुद्धा तिथे लिहितात; त्यांच्या योजनांमध्ये तसे सांगितलेले असते.)

**खाते चालू असताना ccam लिहीत नाही.** सत्र चालू असताना Claude Code `.claude.json` पुन्हा पुन्हा लिहिते, त्यामुळे बाहेरून केलेला बदल हरवेल किंवा त्यावर दुसरे लिहिले जाईल. म्हणूनच खात्याचे कोणतेही सत्र चालू असेल, मग तो दुसरा Remote Control सर्व्हर असो किंवा ccam शिवाय सुरू केलेले Claude Code, तर ccam कॉपी करणे टाळते.

**प्रत्येक बदलामागे ccam एकदाच विचारते.** कॉपी झाल्यावर `sync-stamp` मध्ये गटाची `mcp.json` शेवटची कधी बदलली ती वेळ साठवलेली असते. ती फाइल बदलली, उदाहरणार्थ `ccam mcp add` नंतर, किंवा कॉपी केलेला एखादा सर्व्हर `.claude.json` मधून गेला, तरच ccam पुन्हा विचारते. तुम्ही `N` उत्तर दिले तर अजून कॉपीच झालेली नसते, म्हणून प्रत्येक वेळी Remote Control सुरू करताना ते विचारते.

**`ccam mcp` प्रती ताज्या ठेवते.** नावे सारखी असतील तर `.claude.json` मधील नोंदीला `--mcp-config` पेक्षा प्राधान्य मिळते, त्यामुळे जुनी प्रत नेहमीच्या सुरुवातीतही नवी व्याख्या झाकून टाकेल. म्हणून `ccam mcp add`, `add-json`, `remove` आणि `import`, तसेच `ccam migrate`, चालू नसलेल्या प्रत्येक खात्याच्या प्रती अपडेट करतात, आणि एखादी प्रत बदलली तर तसे सांगतात:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**टर्मिनल नसेल तर उत्तर 'नाही' धरले जाते.** Remote Control अनेकदा स्क्रिप्ट, सर्व्हिस किंवा `nohup` मधून चालते, जिथे उत्तर द्यायला कोणीच नसते. अशा वेळी ccam वाट न पाहता सर्व्हरशिवाय Remote Control सुरू करते.

## अडचणी आणि उपाय

### Remote Control सत्रांमध्ये शेअर केलेले MCP सर्व्हर नाहीत

प्रश्नाला `N` उत्तर दिले होते, टर्मिनल नव्हता, किंवा खाते चालू होते. Remote Control थांबवा, खात्याची इतर सत्रे बंद करा, आणि टर्मिनलमध्ये `ccam work rc` पुन्हा चालवा; या वेळी `y` उत्तर द्या. हा प्रश्न पुन्हा नको असेल तर `~/.config/ccam/config.toml` मध्ये `mcp_strategy = "sync"` सेट करा. चालू सत्रातील सर्व्हर ते सत्र चालू असेपर्यंत बदलत नाहीत, म्हणून कॉपीनंतर नवे सत्र सुरू करा.

### "Account work is running, so its .claude.json is left alone"

`work` चे एखादे सत्र अजून उघडे आहे: नेहमीचे `ccam work`, शॉर्टकट, किंवा दुसरा Remote Control सर्व्हर. ते बंद करा आणि `ccam work rc` पुन्हा चालवा. दुसऱ्या खात्याने चालवलेली सत्रे यात मोजली जात नाहीत.

### ccam प्रत्येक वेळी विचारते

तुम्ही अजून सर्व्हर कॉपी केलेले नाहीत. एकदा `y` उत्तर द्या, किंवा `mcp_strategy = "sync"` सेट करा. Remote Control मध्ये हे सर्व्हर कधीच नको असतील, तर ते न ठेवता खात्यासोबत MCP शेअर करणे बंद करा: `ccam group leave default work --fresh`. किंवा MCP साठी वेगळा गट ठेवा आणि त्यात हे खाते घेऊ नका. नुसते `ccam group leave` गटाचे सर्व्हर खात्याच्या `.claude.json` मध्ये कॉपी करते, त्यामुळे Remote Control ला ते मिळतात.

### `ccam work rc` लगेच `--mcp-config` बद्दलच्या त्रुटीसह अयशस्वी होते

तुमचे ccam 0.6.0 पेक्षा जुने आहे आणि ते Remote Control ला `--mcp-config` देते. `ccam update` चालवा. नव्या ccam मध्येही हीच त्रुटी आली, तर याचा अर्थ `rc` च्या आधी मूल्य असलेला एखादा अनोळखी पर्याय आला, आणि ccam ने ते मूल्यच कमांड समजले. `rc` खात्याच्या नावानंतर लगेच लिहा.

### `ccam mcp` ने केलेला बदल Remote Control पर्यंत पोहोचत नाही

`ccam mcp add` आणि `remove` फक्त चालू नसलेल्या खात्यांमधील प्रती अपडेट करतात, आणि तसे सांगतात: `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Remote Control थांबवा आणि पुन्हा सुरू करा; ccam ला बदललेली `mcp.json` दिसते आणि ते पुन्हा विचारते.

### गटाच्या सर्व्हरऐवजी माझा स्वतःचा सर्व्हर वापरला जातो

गटातील सर्व्हरच्याच नावाचा खात्याचा स्वतःचा सर्व्हर असेल, तर कॉपी करताना ccam तो तसाच ठेवते आणि तसे सांगते: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`. गटाचा सर्व्हर वापरायचा असेल तर खात्याचा सर्व्हर काढा (`claude mcp remove -s user <name>`). तुमची आवृत्ती सगळ्या खात्यांना द्यायची असेल तर `ccam mcp import work <server> --force` ने ती गटात हलवा. `.claude.json` चे बॅकअप `~/.local/state/ccam/mcp/work/backups/` मध्ये असतात; तिथे सगळ्यात नवे पाच बॅकअप राहतात.

### कॉपी केलेले सर्व्हर काढायचे आहेत

`ccam mcp remove <server>` सर्व्हर गटातून आणि प्रत्येक प्रतीतून काढते. कॉपीच्या आधीची स्थिती परत हवी असेल, तर खात्याचे एकही सत्र चालू नसताना `~/.local/state/ccam/mcp/work/backups/` मधील सगळ्यात नवा बॅकअप परत ठेवा.

### Remote Control फोल्डरवर विश्वास ठेवायचा का ते विचारते, किंवा टर्मिनल नसताना बंद होते

फोल्डरवरचा विश्वास प्रत्येक खात्याच्या `.claude.json` मध्ये वेगळा साठवला जातो, त्यामुळे `personal` खात्याने विश्वास दाखवलेला फोल्डर `work` साठी नवा असतो. त्या फोल्डरमध्ये एकदा `ccam work` चालवा आणि होकार द्या, मग तिथे Remote Control सुरू करा.

### "You must be logged in with a Claude account that has a subscription"

Remote Control ला Claude subscription चे लॉगिन लागते. `ccam list` मध्ये खात्याचा ईमेल तपासा, आणि गरज असेल तर `ccam login work` ने पुन्हा साइन इन करा.

### सत्र फोनवर दिसत नाही

Claude ॲप किंवा claude.ai/code दुसऱ्याच Claude खात्याने साइन इन आहे. `ccam list` मध्ये `work` साठी दिसणाऱ्या ईमेलशी ते जुळवून पाहा.

### या फोल्डरमध्ये दुसरे Claude Code सत्र संभाषण इतिहास शेअर करत असल्याचा इशारा ccam देते

त्याच इतिहास गटातील दुसरे खाते याच फोल्डरमध्ये चालू आहे. दोन्ही खात्यांमधून एकच संभाषण पुढे चालवणाऱ्या सत्रांमुळे इतिहासात गोंधळ होऊ शकतो. ती सत्रे वेगवेगळ्या संभाषणांवर काम करणार असतील तरच `y` उत्तर द्या, नाहीतर Remote Control दुसऱ्या फोल्डरमध्ये सुरू करा.

## संबंधित

- [खाते बदलणे](/features/launch)
- [शेअर केलेले MCP सर्व्हर](/features/mcp)
- [खात्यांमधील शेअरिंग](/features/share)
- [खाती जोडणे](/features/accounts)
