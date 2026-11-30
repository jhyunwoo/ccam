---
title: "ccam के साथ Remote Control इस्तेमाल करना"
description: "ccam <name> rc से किसी भी अकाउंट का Remote Control शुरू करें, लागू विकल्प देखें, जानें कि ccam साझा MCP सर्वर कॉपी करना क्यों पूछता है, और समस्याएँ सुलझाएँ।"
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc` Claude Code का Remote Control `work` अकाउंट से शुरू करता है, ताकि आप इस कंप्यूटर के sessions को claude.ai/code या Claude मोबाइल ऐप से चला सकें। यह `claude rc` की तरह ही काम करता है, बस एक फ़र्क़ है: अगर अकाउंट MCP सर्वर साझा करता है, तो ccam एक बार पूछता है कि क्या उन्हें अकाउंट की `.claude.json` में कॉपी कर दिया जाए। वजह यह है कि Remote Control के sessions सर्वर सिर्फ़ इसी फ़ाइल से पढ़ते हैं।

## शुरू करना

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc` Remote Control को `work` अकाउंट से शुरू करता है, और `ccam 2 rc` उस अकाउंट से जिसका नंबर `ccam list` में 2 है। `remote-control`, `rc` का पूरा नाम है। [शॉर्टकट](/features/shortcuts) भी इसी तरह काम करता है: `ccwork rc` वही है जो `ccam work rc`। कमांड उस फ़ोल्डर में चलाएँ जिसमें आप काम करना चाहते हैं, फिर claude.ai/code या Claude ऐप खोलें। उसमें वही Claude अकाउंट साइन इन होना चाहिए जो `work` का है।

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

`rc` के बाद के विकल्प बिना बदले Remote Control तक पहुँचते हैं: `--name laptop` उस session को नाम देता है जो claude.ai/code में दिखता है, और `--spawn worktree` हर नया session उसके अपने git worktree में शुरू करता है ([Remote Control के विकल्प](#remote-control-options))।

```sh
ccam --dry-run work rc
```

अकाउंट से पहले `--dry-run` लगाने पर ccam कमांड चलाने की जगह उसे प्रिंट करता है ([ccam के विकल्प](#ccam-options-and-settings))।

## विकल्प

यहाँ दो तरह के विकल्प मिलते हैं: ccam के अपने, जो अकाउंट के नाम से पहले लगते हैं या ccam की सेटिंग्स में रहते हैं, और Remote Control के, जो `rc` के बाद लगते हैं और बिना बदले Claude Code तक पहुँचते हैं।

### ccam के विकल्प और सेटिंग्स

| विकल्प या सेटिंग | क्या करता है | डिफ़ॉल्ट |
| --- | --- | --- |
| `--dry-run` (अकाउंट से पहले) | environment और कमांड प्रिंट करता है, और MCP वाली सूचना भी, अगर हो। न कुछ पूछता है, न कॉपी करता है | बंद |
| `~/.config/ccam/config.toml` में सबसे ऊपर `mcp_strategy = "sync"` | हर लॉन्च से पहले, Remote Control हो या न हो, ग्रुप के सर्वर `.claude.json` में कॉपी करता है, इसलिए कभी कुछ नहीं पूछा जाता | `"flag"` |
| `ccam group leave <group> work` | अकाउंट को उस ग्रुप से निकालता है जिसके साथ वह MCP साझा करता है। ग्रुप के सर्वर उसकी `.claude.json` में उसके अपने सर्वर बनकर कॉपी हो जाते हैं, इसलिए Remote Control को वे मिल जाते हैं और कुछ नहीं पूछा जाता; `--fresh` के साथ अकाउंट सिर्फ़ अपने सर्वरों से शुरू होता है | `default` में |

जब अकाउंट MCP सर्वर साझा करता है और उसकी `.claude.json` में ग्रुप की मौजूदा सूची नहीं है, या कॉपी किया गया कोई सर्वर उसमें से हट गया है, तो ccam पूछता है: `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`। `y` उन्हें कॉपी करता है; `N` या Enter उनके बिना शुरू करता है।

### Remote Control के विकल्प

`rc` के बाद का सब कुछ Claude Code का है। नीचे Claude Code 2.1.304 में `claude remote-control` के विकल्प दिए गए हैं; आपके वर्ज़न की सूची `ccam work rc --help` प्रिंट करता है।

| विकल्प | क्या करता है |
| --- | --- |
| `--name <name>` | claude.ai/code में दिखने वाले session का नाम |
| `--remote-control-session-name-prefix <prefix>` | अपने-आप बनने वाले session नामों का prefix (डिफ़ॉल्ट: host का नाम) |
| `-c`, `--continue` | इस फ़ोल्डर के लिए Remote Control ने आख़िरी बार जो session दर्ज किया था, उससे फिर जुड़ता है, अगर वह लगभग 4 घंटे के अंदर का हो |
| `--session-id <id>` | किसी ख़ास session से फिर जुड़ता है |
| `--permission-mode <mode>` | नए sessions का permission mode: `acceptEdits`, `auto`, `bypassPermissions`, `default`, `dontAsk` या `plan` |
| `--spawn <mode>` | `same-dir` (डिफ़ॉल्ट), `worktree` (हर session का अपना git worktree) या `session` (एक ही session, जिसके ख़त्म होते ही Remote Control भी बंद हो जाता है) |
| `--capacity <N>` | `same-dir` और `worktree` mode में एक साथ चलने वाले sessions की अधिकतम संख्या (डिफ़ॉल्ट 32) |
| `--[no-]create-session-in-dir` | शुरू होते ही मौजूदा फ़ोल्डर में पहला session बनाता है (डिफ़ॉल्ट: चालू) |
| `--[no-]chrome` | नए sessions के लिए Claude in Chrome (डिफ़ॉल्ट: बंद) |
| `-d`, `--debug`, `--debug-file <path>`, `-v`, `--verbose` | debug और ज़्यादा विस्तार वाला output |

ccam Claude Code की कमांड को वैसे ही पढ़ता है जैसे Claude Code पढ़ता है, यानी विकल्पों को उनके मानों समेत छोड़ते हुए। इसलिए `ccam work rc --name laptop` और `ccam work --model opus rc`, दोनों Remote Control शुरू करते हैं। जिस विकल्प को ccam नहीं पहचानता, उसे वह बिना मान वाला विकल्प मानता है; इसलिए सुरक्षित रहने के लिए `rc` को अकाउंट के नाम के ठीक बाद लिखें।

## ccam क्या करता है

लॉन्च आम रास्ते से ही होता है ([अकाउंट स्विच करना](/features/launch)), बस MCP वाले क़दम में एक बदलाव है:

<!-- motion:launch-rc -->

1. ccam अकाउंट ढूँढता है, उसके साझा लिंक जाँचता है और `claude` का पाथ तय करता है, जैसे किसी भी लॉन्च में।
2. वह देखता है कि कमांड `rc` या `remote-control` है, और `--mcp-config` नहीं जोड़ता।
3. अगर अकाउंट MCP सर्वर साझा करता है, तो वह ग्रुप की `mcp.json` को `~/.local/state/ccam/mcp/work/` में रखे `sync-stamp` से मिलाता है, और जाँचता है कि ग्रुप का हर सर्वर अब भी `.claude.json` में है। अगर `.claude.json` में पहले से मौजूदा सर्वर हैं, या ग्रुप में कोई सर्वर नहीं है, तो वह सीधे चरण 6 पर जाता है।
4. वरना वह उन सर्वरों के नाम बताता है जो sessions को नहीं मिलेंगे:

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. `y` पर वह `.claude.json` का बैकअप सेव करता है, Claude Code का अपना lock लेता है, ग्रुप के सर्वर `mcpServers` में जोड़ता है और अकाउंट के बाक़ी सर्वर रहने देता है। अगर अकाउंट के पास ग्रुप के किसी सर्वर के नाम वाला अपना सर्वर है, तो ccam अकाउंट वाला सर्वर रखता है और यह बता देता है। `N` पर, टर्मिनल न होने पर, या अकाउंट के चलते रहने पर वह कुछ नहीं बदलता और यह बात बताता है:

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. वह session दर्ज करता है, `CLAUDE_CONFIG_DIR` को अकाउंट फ़ोल्डर पर सेट करता है और `exec` से ख़ुद को `claude rc` से बदल देता है।

इसके बाद Remote Control एक सर्वर की तरह चलता रहता है। वह आपके लिए जो भी session शुरू करता है, वह उसी process का child होता है, इसलिए `work` अकाउंट से चलता है: `work` के लॉगिन, सेटिंग्स और बातचीत के इतिहास के साथ, और उसका उपयोग `work` की उपयोग सीमा में गिना जाता है। ccam का शुरू किया Remote Control सर्वर जब तक चल रहा है, ccam अकाउंट को चलता हुआ मानता है। सीधे `claude remote-control` से शुरू हुआ सर्वर तभी गिना जाता है जब उसमें sessions हों; जिस सर्वर में अभी कोई session नहीं है, उसे ccam देख नहीं पाता।

dry run में यह फ़र्क़ दिखता है। सामान्य लॉन्च में ग्रुप के सर्वर आर्ग्युमेंट के रूप में जाते हैं, Remote Control में नहीं:

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## यह इस तरह क्यों काम करता है

**Remote Control `--mcp-config` नहीं लेता।** सामान्य लॉन्च में ccam ग्रुप के सर्वर Claude Code को `--mcp-config=<path>` के रूप में देता है और Claude Code की फ़ाइलों में कभी नहीं लिखता। `claude remote-control` अपनी कमांड के नाम से पहले यह विकल्प मना कर देता है, और नाम के बाद भी इसे स्वीकार नहीं करता। इसलिए ccam 0.6.0 से पहले, MCP सर्वर साझा करने वाले हर अकाउंट के लिए `ccam work rc` विफल हो जाता था। अब ccam यह विकल्प नहीं जोड़ता।

**उसके sessions सर्वर सिर्फ़ `.claude.json` से पढ़ते हैं।** Remote Control जो sessions शुरू करता है, उन्हें कमांड लाइन के विकल्प विरासत में नहीं मिलते। user MCP सर्वर उन्हें सिर्फ़ एक जगह मिलते हैं: अकाउंट की `.claude.json` में। इसी फ़ाइल में अकाउंट के लॉगिन का विवरण और हर फ़ोल्डर की स्थिति भी रहती है, इसलिए ccam इसे `settings.json` की तरह किसी साझा कॉपी से लिंक नहीं कर सकता। sessions को साझा सूची देने का अकेला तरीका यही है कि सर्वर इस फ़ाइल में कॉपी किए जाएँ।

**लिखने से पहले ccam पूछता है।** डिफ़ॉल्ट flag strategy में ccam लॉन्च के समय `.claude.json` को नहीं छूता। Remote Control अकेला ऐसा लॉन्च है जिसमें उसे वहाँ लिखना पड़ता है, इसलिए वह पहले पूछता है, बैकअप रखता है, और `mcpServers` के अलावा कुछ नहीं छूता। (लॉन्च के अलावा, MCP साझा करना छोड़ने या उसमें शामिल होने पर और `ccam mcp import` भी वहाँ लिखते हैं, जैसा उनकी योजनाओं में बताया जाता है।)

**अकाउंट चल रहा हो, तो ccam नहीं लिखता।** session के दौरान Claude Code `.claude.json` को दोबारा लिखता रहता है, इसलिए बाहर से किया गया बदलाव खो जाता या उस पर कुछ और लिख दिया जाता। इसी वजह से अकाउंट का कोई भी session चल रहा हो, तो ccam कॉपी नहीं करता, चाहे वह कोई दूसरा Remote Control सर्वर हो या ccam के बिना शुरू हुआ Claude Code।

**हर बदलाव पर एक ही बार पूछता है।** कॉपी के बाद `sync-stamp` में ग्रुप की `mcp.json` के बदलने का समय दर्ज रहता है। ccam दोबारा तभी पूछता है जब वह फ़ाइल बदले, जैसे `ccam mcp add` के बाद, या जब कॉपी किया गया कोई सर्वर `.claude.json` से हट गया हो। अगर आप `N` जवाब देते हैं, तो कोई कॉपी नहीं बनती, इसलिए ccam हर Remote Control लॉन्च पर पूछता है।

**`ccam mcp` कॉपियों को अप-टू-डेट रखता है।** नाम टकराने पर `.claude.json` की एंट्री `--mcp-config` पर भारी पड़ती है, इसलिए कोई पुरानी कॉपी सामान्य लॉन्च में भी नई परिभाषा को छिपा देती। इसी कारण `ccam mcp add`, `add-json`, `remove` और `import`, और `ccam migrate` हर उस अकाउंट की कॉपी अपडेट करते हैं जो नहीं चल रहा, और कोई कॉपी बदलने पर यह बताते हैं:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**टर्मिनल न हो, तो जवाब "नहीं" माना जाता है।** Remote Control अक्सर किसी स्क्रिप्ट, service या `nohup` से चलता है, जहाँ जवाब देने वाला कोई नहीं होता। तब ccam इंतज़ार करने की जगह सर्वरों के बिना शुरू हो जाता है।

## समस्याएँ और समाधान

### Remote Control के sessions में साझा MCP सर्वर नहीं हैं

सवाल का जवाब `N` दिया गया था, टर्मिनल नहीं था, या अकाउंट चल रहा था। Remote Control रोकें, अकाउंट के दूसरे sessions बंद करें, और टर्मिनल में `ccam work rc` फिर से चलाकर `y` जवाब दें। आगे से पूछा न जाए, इसके लिए `~/.config/ccam/config.toml` में `mcp_strategy = "sync"` सेट करें। चलते हुए session के सर्वर बीच में नहीं बदलते, इसलिए कॉपी के बाद नया session शुरू करें।

### "Account work is running, so its .claude.json is left alone"

`work` का कोई session अब भी खुला है: सामान्य `ccam work`, कोई शॉर्टकट या कोई दूसरा Remote Control सर्वर। उससे बाहर निकलें और `ccam work rc` फिर से चलाएँ। दूसरे अकाउंट के चलाए sessions इसमें नहीं गिने जाते।

### ccam हर बार पूछता है

आपने अभी तक सर्वर कॉपी नहीं किए हैं। एक बार `y` जवाब दें, या `mcp_strategy = "sync"` सेट करें। अगर आप Remote Control में ये सर्वर कभी नहीं चाहते, तो उन्हें रखे बिना अकाउंट के साथ MCP साझा करना बंद करें: `ccam group leave default work --fresh`, या MCP को एक अलग ग्रुप में रखें जिसमें यह अकाउंट न हो। सिर्फ़ `ccam group leave` चलाने पर ग्रुप के सर्वर अकाउंट की `.claude.json` में कॉपी हो जाते हैं, और Remote Control को वे मिल जाते हैं।

### `ccam work rc` तुरंत `--mcp-config` वाली त्रुटि के साथ विफल हो जाता है

आपका ccam 0.6.0 से पुराना है और Remote Control को `--mcp-config` भेजता है। `ccam update` चलाएँ। मौजूदा ccam में यही त्रुटि आए, तो इसका मतलब है कि `rc` से पहले मान वाला कोई अनजान विकल्प था और ccam ने उस मान को कमांड समझ लिया। `rc` को अकाउंट के नाम के ठीक बाद लिखें।

### `ccam mcp` से किया गया बदलाव Remote Control तक नहीं पहुँचता

`ccam mcp add` और `remove` सिर्फ़ उन्हीं अकाउंट्स की कॉपी अपडेट करते हैं जो नहीं चल रहे, और यह बताते भी हैं: `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Remote Control रोककर फिर से शुरू करें; ccam बदली हुई `mcp.json` देखकर फिर से पूछेगा।

### ग्रुप के सर्वर की जगह मेरा अपना सर्वर इस्तेमाल होता है

अगर अकाउंट के पास ग्रुप के किसी सर्वर के नाम वाला अपना सर्वर है, तो कॉपी करते समय ccam उसे वैसे ही छोड़ देता है और यह बताता है: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`। ग्रुप वाला सर्वर इस्तेमाल करना हो, तो अकाउंट वाला हटा दें (`claude mcp remove -s user <name>`)। अपना वर्ज़न हर अकाउंट को देना हो, तो उसे `ccam mcp import work <server> --force` से ग्रुप में ले जाएँ। `.claude.json` के बैकअप `~/.local/state/ccam/mcp/work/backups/` में रहते हैं, जहाँ सबसे नए पाँच बैकअप रखे जाते हैं।

### मुझे कॉपी किए गए सर्वर हटाने हैं

`ccam mcp remove <server>` सर्वर को ग्रुप से भी हटाता है और हर कॉपी से भी। कॉपी से पहले वाली हालत में लौटना हो, तो जब अकाउंट का कोई session न चल रहा हो, तब `~/.local/state/ccam/mcp/work/backups/` से सबसे नया बैकअप वापस रख दें।

### Remote Control फ़ोल्डर पर भरोसा करने के बारे में पूछता है, या टर्मिनल के बिना बंद हो जाता है

फ़ोल्डर पर भरोसा हर अकाउंट की `.claude.json` में अलग से दर्ज होता है, इसलिए जिस फ़ोल्डर पर आपने `personal` से भरोसा जताया था, वह `work` के लिए नया है। उस फ़ोल्डर में एक बार `ccam work` चलाकर भरोसे को मंज़ूरी दें, फिर वहाँ Remote Control शुरू करें।

### "You must be logged in with a Claude account that has a subscription"

Remote Control के लिए Claude सब्सक्रिप्शन वाला लॉगिन चाहिए। `ccam list` में अकाउंट का ईमेल देखें, और ज़रूरत हो तो `ccam login work` से फिर से साइन इन करें।

### session फ़ोन पर नहीं दिखता

Claude ऐप या claude.ai/code किसी दूसरे Claude अकाउंट से साइन इन है। उसे उस ईमेल से मिलाएँ जो `ccam list` में `work` के लिए दिखता है।

### ccam चेतावनी देता है कि इस फ़ोल्डर में कोई दूसरा Claude Code session बातचीत का इतिहास साझा करता है

इतिहास साझा करने वाले उसी ग्रुप का कोई दूसरा अकाउंट इसी फ़ोल्डर में चल रहा है। अगर दोनों अकाउंट्स के sessions एक ही बातचीत आगे बढ़ाएँ, तो इतिहास आपस में गड़बड़ा सकता है। `y` तभी दें जब वे अलग-अलग बातचीत पर काम करेंगे, वरना Remote Control किसी दूसरे फ़ोल्डर में शुरू करें।

## संबंधित

- [अकाउंट स्विच करना](/features/launch)
- [साझा MCP सर्वर](/features/mcp)
- [अकाउंट्स के बीच साझा करना](/features/share)
- [अकाउंट जोड़ना](/features/accounts)
