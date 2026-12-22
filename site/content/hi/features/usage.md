---
title: "हर अकाउंट का उपयोग"
description: "ccam usage हर Claude Code अकाउंट की 5 घंटे की, साप्ताहिक और मॉडल वाली सीमाएँ एक साथ दिखाता है; ccam statusline अकाउंट और उसका उपयोग Claude Code में दिखाता है।"
updated: 2026-12-22
order: 3
translation: machine
sourceHash: "280466733786"
---

`ccam usage` सभी अकाउंट्स के लिए एक साथ दिखाता है कि हर सीमा का कितना हिस्सा इस्तेमाल हो चुका है: 5 घंटे की सीमा, साप्ताहिक सीमा और हर मॉडल की अपनी साप्ताहिक सीमा (जैसे Fable)। कोई लंबा काम शुरू करने से पहले, या जब Claude Code बताए कि कोई सीमा पास है, इसे चलाकर देख लें कि किस अकाउंट में गुंजाइश बची है। `ccam statusline` काम करते समय Claude Code की स्टेटस लाइन में अकाउंट का नाम और उसका उपयोग दिखाता है। इस उपयोग के पीछे के tokens और अनुमानित लागत जानने के लिए `ccam ccusage` हर अकाउंट की बातचीत पर [ccusage](https://ccusage.com) चलाता है ([नीचे देखें](#tokens-and-costs-ccam-ccusage))।

## इस्तेमाल कैसे करें

### सभी अकाउंट एक साथ

```sh
ccam usage
ccam u
```

`ccam usage`, या छोटे रूप में `ccam u`, हर अकाउंट का उपयोग पता करता है और दिखाता है कि उसने हर सीमा का कितना हिस्सा इस्तेमाल किया है। यह कोई आर्ग्युमेंट नहीं लेता। अपने cache के सिवा यह कुछ नहीं बदलता, इसलिए इसके साथ `--dry-run` भी दिया जा सकता है।

```console
$ ccam usage
 1 personal  9h 36m ago (cached)
   5-hour   ░░░░░░░░░░░░░░░░░░░░   0%
   Weekly   ██████████████░░░░░░  70%  resets in 2d 16h
   Fable    ██░░░░░░░░░░░░░░░░░░  12%  resets in 2d 16h
 2 work      just now (cached)
   5-hour   █████░░░░░░░░░░░░░░░  24%  resets in 2h 29m
   Weekly   ████████░░░░░░░░░░░░  41%  resets in 3d 11h
   Fable    ███████████░░░░░░░░░  55%  resets in 5d 2h
 3 side      access token expired; `ccam side` renews it when it starts
→ Most headroom: personal   (open it with ccam next --auto)
```

हर अकाउंट की एक लाइन होती है, जिसमें उसका नंबर, नाम और यह लिखा होता है कि उसकी संख्याएँ कितनी पुरानी हैं। `(cached)` का मतलब है कि संख्याएँ endpoint से नहीं, बल्कि सेव की गई फ़ाइल से आई हैं। इसके नीचे हर सीमा की एक लाइन होती है, जिसमें 20 खानों की पट्टी, प्रतिशत और विंडो रीसेट होने तक बचा समय दिखता है: `5-hour`, `Weekly` (सभी मॉडल), फिर हर मॉडल की अपनी साप्ताहिक विंडो, जैसे `Fable`। जो विंडो अकाउंट में नहीं है, उसकी जगह `-` दिखता है। प्रतिशत 80% पर पीला और 100% पर लाल हो जाता है। टर्मिनल में सभी अकाउंट शुरू में एक साथ `fetching…` के रूप में दिखते हैं, और जैसे-जैसे कोई अकाउंट जवाब देता है, उसकी लाइनें बनती जाती हैं।

अगर Claude Code ने कोई request इसलिए मना कर दी कि कोई विंडो भर चुकी थी, तो वह विंडो रीसेट होने तक 100% दिखती है। अपवाद सिर्फ़ तब है जब सीमा के कम से कम 5 मिनट बाद हुई जाँच उस विंडो में फिर से गुंजाइश दिखाए ([सीमा का रिकॉर्ड](#the-limit-record))।

जो अकाउंट लॉग इन नहीं है, उस पर `not logged in → ccam login <name>` दिखता है, और API key वाले अकाउंट पर `no limits (API)`। एक्सपायर हुए लॉगिन के बारे में [नीचे](#expired-logins) पढ़ें।

आख़िरी लाइन सिर्फ़ तब दिखती है जब आपके पास एक से ज़्यादा अकाउंट हों। उसमें उस अकाउंट का नाम होता है जिसे [`ccam next --auto`](/features/next) खोलता, और यह अकाउंट लगभग उन्हीं नियमों से चुना जाता है: `auto_max_usage`, `auto_strategy`, `use_priority = true` हो तो [प्राथमिकताएँ](/docs/account-selection#priority), चल रहे sessions और पिछली बार इस्तेमाल हुए अकाउंट का संगठन। जिस अकाउंट की कोई विंडो 100% पर हो, उसका नाम यहाँ कभी नहीं आता ([ccam अकाउंट कैसे चुनता है](/docs/account-selection#choosing-by-usage))। `ccam next --auto` से उलट, यह लाइन लॉगिन नहीं जाँचती, इसलिए इसमें ऐसे अकाउंट का नाम भी आ सकता है जिसका लॉगिन एक्सपायर हो चुका है। डिफ़ॉल्ट `headroom` strategy में यह लाइन `→ Most headroom: <name>` होती है; `expiring`, `expiring-weekly` या `balance` में, या जब किसी प्राथमिकता ने चुनाव तय किया हो, यह कारण भी बताती है, जैसे `→ next --auto picks personal: its 5-hour window resets first, in 1h 12m (40% of its 5 hours used)`। सीमा आने पर उस अकाउंट से काम आगे बढ़ाने के लिए [सीमा पर काम जारी रखना](/features/next) और [अकाउंट का अपने-आप स्विच होना](/features/auto-switch) देखें।

### संख्याओं पर नज़र रखना

```sh
ccam usage --watch
ccam usage --watch=10
```

`--watch` हर 60 सेकंड पर रिपोर्ट फिर से बनाता है, जब तक आप Ctrl+C न दबाएँ; `--watch=10` यही काम हर 10 सेकंड पर करता है। 0 या उससे कम मान का मतलब भी 60 है। मान `=` के बाद आता है: `--watch 10` लिखने पर ccam मना कर देता है और सही रूप सुझाता है।

### ब्योरा और JSON

```sh
ccam usage -v
ccam usage --json
```

`-v` (`--verbose`) हर अकाउंट के नीचे एक `source:` लाइन जोड़ता है, जो बताती है कि उसकी संख्याएँ कहाँ से आईं: usage endpoint से, Claude Code से, स्टेटस लाइन से, सेव की गई फ़ाइल से, या Claude Code की बताई उपयोग सीमा से। जब सीमा का रिकॉर्ड संख्याओं पर हावी हो जाता है, तो उसके बाद `Weekly full: Claude Code reported the usage limit 1h 0m ago, so 100% until the reset` जैसी एक लाइन आती है।

`--json` स्क्रिप्ट के लिए रिपोर्ट JSON में प्रिंट करता है: `name`, `slot`, `status`, `limits` (अकाउंट में usage credits चालू हों, तो `credits` के साथ), `source`, `at`, `error`, और जब सीमा का रिकॉर्ड किसी विंडो को 100% कर देता है, तब `limited` और `limited_windows` भी। कोई अकाउंट न हो, तो यह `[]` प्रिंट करता है।

### संख्याओं का स्रोत चुनना

```sh
ccam usage --source cache
ccam usage --source claude
ccam usage --no-cache
```

`--source` तय करता है कि ccam संख्याएँ कैसे लाए:

- `live` हर अकाउंट का अपना लॉगिन इस्तेमाल करके usage endpoint से पूछता है। जब तक `config.toml` में `usage_source` कुछ और न कहे, यही डिफ़ॉल्ट है।
- `claude` में उपयोग Claude Code ख़ुद पता करता है, इसलिए ccam कोई token नहीं भेजता ([नीचे देखें](#usage-from-claude-code-itself))।
- `cache` सिर्फ़ सेव की गई संख्याएँ दिखाता है और नेटवर्क पर कोई request नहीं भेजता।

कोई दूसरा मान देने पर `--source must be live, claude or cache` त्रुटि आती है। 60 सेकंड से कम पुरानी जाँच का नतीजा ccam दोबारा इस्तेमाल करता है और नई request नहीं भेजता। `--no-cache` फिर भी दोबारा पूछता है, सिवाय उस अकाउंट के जिसे endpoint ने बहुत ज़्यादा requests के बाद रुकने को कहा है ([संख्याएँ कहाँ से आती हैं](#where-the-numbers-come-from))।

### Claude Code से ही उपयोग जानना

`config.toml` में सबसे ऊपर, यानी पहले `[[group]]`, `[[profile]]` या `[[folder]]` से भी ऊपर, `usage_source = "claude"` लिखा हो, या आप `--source claude` दें, तो ccam लॉगिन token पढ़ता ही नहीं। हर अकाउंट के लिए वह अकाउंट के फ़ोल्डर में `claude -p --input-format stream-json --output-format stream-json --verbose --safe-mode --no-session-persistence` शुरू करता है और standard input पर Claude Code की `get_usage` request भेजता है (Claude Code 2.1.270 या उसके बाद का वर्ज़न)। Claude Code अपने लॉगिन से उपयोग पता करता है और 5 घंटे, साप्ताहिक और मॉडल वाली विंडो के साथ जवाब देता है।

`--safe-mode` की वजह से अकाउंट के hooks, MCP सर्वर और plugins शुरू नहीं होते, और कोई session सेव नहीं होता। हर अकाउंट के लिए Claude Code को एक बार शुरू करना पड़ता है (लगभग एक सेकंड), इसलिए यह स्रोत `live` से धीमा है। ccam सभी अकाउंट्स से एक साथ पूछता है, हर अकाउंट के लिए 20 सेकंड का timeout रहता है, और 60 सेकंड वाला cache हमेशा की तरह लागू होता है।

जिस लॉगिन का access token एक्सपायर हो चुका है, या 5 मिनट के भीतर एक्सपायर होने वाला है, उसे 50 सेकंड मिलते हैं। वजह यह है कि Claude Code शुरू होते समय token renew करता है, और बीच में कटे renewal से लॉगिन खो सकता है। अगर ccam किसी जाँच को बीच में छोड़ता है, तो वह ऐसे renewal को 5 सेकंड और देता है और फिर SIGTERM भेजकर Claude Code से बंद होने को कहता है; इस पर Claude Code शुरू किया हुआ renewal पूरा करने के लिए 2 सेकंड और रुकता है (Windows में SIGTERM नहीं है, इसलिए वहाँ ccam process को सीधे ख़त्म कर देता है)।

जो लॉगिन पूरी तरह एक्सपायर हो चुका है, उस पर Claude Code शुरू किए बिना ही `` login expired → `ccam login <name>` `` दिखता है। Claude Code इस request को प्रायोगिक मानता है, इसलिए अगर वह जवाब देना बंद कर दे, तो ccam सेव की गई संख्याएँ दिखाता है और `ccam doctor` इसकी सूचना देता है। जब Claude Code जवाब देता है कि उसकी अपनी जाँच विफल हो गई, तो ccam सेव की गई संख्याओं के साथ `the usage endpoint gave Claude Code no usage (it may be refusing lookups for now)` दिखाता है; वह इसे बिना सीमा वाला प्लान नहीं मान लेता।

`--dry-run` के साथ ccam Claude Code शुरू नहीं करता, क्योंकि Claude Code अकाउंट के फ़ोल्डर में लिखता है; उसकी जगह वह सेव की गई संख्याएँ दिखाता है। `usage_source` में `live` या `claude` दिया जा सकता है; `cache` सिर्फ़ `--source` का विकल्प है।

## एक्सपायर हुए लॉगिन

access token कुछ घंटे चलता है, और Claude Code शुरू होते समय उसे renew कर लेता है। `ccam usage` आपके लिए उसे renew नहीं करता, क्योंकि जब कोई Claude Code session उसी लॉगिन को इस्तेमाल कर रहा हो, तब renew करने से वह session साइन आउट हो सकता है। जिस अकाउंट का access token एक्सपायर हो चुका है, उस पर ``access token expired; `ccam <name>` renews it when it starts`` दिखता है, और अगर उसकी सेव की गई संख्याएँ हैं, तो यह लाइन उनके ऊपर आती है। अकाउंट को एक बार `ccam <name>` से शुरू करें, तो Claude Code token renew कर देगा, या `--refresh` दें। [डैशबोर्ड](/features/dashboard) एक्सपायर हुए tokens को वैसे ही renew करता है जैसे `--refresh` करता है। कोई लॉगिन पूरी तरह एक्सपायर भी हो सकता है: उसका refresh token एक्सपायर हो गया हो, या सर्वर के मना करने पर Claude Code ने उसे हटा दिया हो। ऐसे लॉगिन पर `` login expired → `ccam login <name>` `` दिखता है, और उसके लिए नया लॉगिन चाहिए।

```sh
ccam usage --refresh
```

`--refresh` एक्सपायर हुए access tokens renew करता है। macOS कीचेन में रखे लॉगिन को Claude Code renew करता है, जिसे ccam अकाउंट के फ़ोल्डर में कुछ देर के लिए शुरू करता है; इसलिए यह चल रहे और import किए गए अकाउंट्स के लिए भी काम करता है और आम तौर पर कुछ सेकंड लेता है (ज़्यादा से ज़्यादा 50)। बाक़ी हर लॉगिन को ccam ख़ुद renew करता है, लेकिन सिर्फ़ उन अकाउंट्स के लिए जिनका कोई Claude Code session नहीं चल रहा, चाहे वह session किसी भी तरह शुरू हुआ हो, और import किए गए `~/.claude` में कभी नहीं; इसमें 30 सेकंड तक लग सकते हैं ([tokens renew करना](#renewing-tokens))। इसे `--dry-run` के साथ नहीं चलाया जा सकता, क्योंकि यह लॉगिन tokens दोबारा लिखता है: `--dry-run cannot be combined with --refresh, which rewrites login tokens`।

## स्टेटस लाइन में उपयोग

```sh
ccam statusline install
```

इसके बाद Claude Code स्टेटस लाइन में अकाउंट का नाम और उसका उपयोग दिखाता है, जैसे:

```text
[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h
```

हर विंडो की 8 cells की एक bar होती है, जो cell के आठवें हिस्सों में भरती है, फिर उसका प्रतिशत और `↻` के बाद रीसेट होने तक बचा समय (`42m`, `1h52m`, `4d3h`)। bar और प्रतिशत 70% से नीचे हरे, 70% से पीले और 90% से लाल होते हैं; `NO_COLOR` सेट हो, तो इनमें कोई रंग नहीं होता। `Fable` अकाउंट की Fable साप्ताहिक सीमा है। यह उन संख्याओं से ली जाती है जो ccam ने उस अकाउंट के लिए सेव की हैं (स्टेटस लाइन usage endpoint से कभी नहीं पूछती), और सिर्फ़ तब दिखती है जब उन संख्याओं में वह शामिल हो और उसका रीसेट अभी न बीता हो। वे संख्याएँ एक घंटे से ज़्यादा पुरानी हों, तो ccam उसे धुंधला कर देता है, जब तक [सीमा का रिकॉर्ड](#the-limit-record) उसे 100% पर न रोके हुए हो; `NO_COLOR` में भी धुंधलापन रहता है, ताकि पुरानी संख्या ताज़ा न लगे। उपयोग 90% या उससे ज़्यादा होने पर लाइन `→ ccam next --auto --continue` भी सुझाती है, बशर्ते वह आपकी अपनी स्टेटस लाइन कमांड को wrap न कर रही हो। अगर किसी अकाउंट में पहले से स्टेटस लाइन कमांड है, तो ccam उसे बनाए रखता है और उसके आगे अकाउंट का नाम जोड़ देता है। स्टेटस लाइन अपनी संख्याएँ सेव भी करती है, और endpoint जवाब न दे, तो `ccam usage` इन्हीं का इस्तेमाल करता है ([स्टेटस लाइन से संख्याएँ जुटाना](#the-status-line-collector))।

`ccam statusline install` कोई विकल्प नहीं लेता। यह हर अकाउंट की `settings.json` में `ccam statusline` कमांड लिख देता है। वह कमांड standard input से Claude Code की स्टेटस लाइन वाला JSON पढ़ती है, और उसका इकलौता विकल्प `--wrap <command>` है: पहले से मौजूद कोई स्टेटस लाइन कमांड, जिसके output की पहली लाइन के आगे अकाउंट का नाम लगता है। दोनों कमांड `--dry-run` को `` --dry-run is not supported by `ccam statusline`; nothing was changed `` कहकर मना कर देती हैं।

## Tokens और लागत: `ccam ccusage`

`ccam usage` दिखाता है कि किसी अकाउंट ने हर सीमा का कितना हिस्सा इस्तेमाल किया है। [ccusage](https://ccusage.com) इसकी जगह Claude Code के बातचीत वाले logs में tokens और अनुमानित लागत गिनता है। अकेले चलाने पर वह Claude Code के logs सिर्फ़ `~/.claude` और `~/.config/claude` में ढूँढता है (या उन फ़ोल्डरों में जिनके नाम `CLAUDE_CONFIG_DIR` में हों)। इसलिए ccam के अकाउंट्स में से उसे सिर्फ़ वही अकाउंट दिखता है जो `~/.claude` में उसी जगह import किया गया हो। `ccam ccusage` उसे इस तरह चलाता है कि `CLAUDE_CONFIG_DIR` में बातचीत वाले हर अकाउंट का फ़ोल्डर हो, इसलिए एक ही रिपोर्ट में सब अकाउंट आ जाते हैं:

```sh
ccam ccusage
ccam ccusage daily --breakdown
ccam ccusage claude monthly --json
```

सिर्फ़ `ccam ccusage` चलाने पर सभी अकाउंट्स की ccusage वाली दैनिक रिपोर्ट प्रिंट होती है। ccam पहले अपने विकल्प पढ़ता है, और जो पहला आर्ग्युमेंट ccam का विकल्प नहीं है, वहाँ से आगे सब कुछ वैसे ही ccusage को जाता है जैसा आपने टाइप किया। `daily --breakdown` हर मॉडल की लागत अलग से जोड़ता है, और `claude monthly --json` सिर्फ़ Claude Code की रिपोर्ट, महीने के हिसाब से, JSON में देता है। `ccam ccusage -- --help` ccusage की अपनी help दिखाता है। ccam सिर्फ़ एक आर्ग्युमेंट बदल सकता है: `bun x` और `npx` के लिए `--config` (नीचे देखें)।

```sh
ccam ccusage -a work blocks --active
ccam ccusage -a work,side weekly
```

`-a` (`--account`) रिपोर्ट को आपके बताए अकाउंट्स तक सीमित करता है। अकाउंट नाम या नंबर से दें, कॉमा से अलग करके या विकल्प दोहराकर। `blocks --active` मौजूदा 5 घंटे का block दिखाता है, और हर अकाउंट का block अलग होता है, इसलिए इसके लिए एक ही अकाउंट का नाम दें।

अगर `ccusage` इंस्टॉल है, तो ccam उसे चलाता है; नहीं तो `bun x ccusage`, और वह भी न हो, तो `npx ccusage@latest`। आख़िरी दोनों ccusage को npm से लाते हैं। ये आपके मौजूदा फ़ोल्डर में नहीं, बल्कि ccam के अपने फ़ोल्डर (`~/.local/state/ccam/ccusage`) में शुरू होते हैं, ताकि मौजूदा फ़ोल्डर का कोई प्रोजेक्ट अपने `node_modules/.bin`, अपनी `package.json` के `bin` या अपनी `.npmrc` की रजिस्ट्री से यह तय न कर सके कि क्या चलेगा। `ccam --dry-run ccusage` कमांड चलाता नहीं, बल्कि उसे उस फ़ोल्डर में ले जाने वाले `cd` के साथ प्रिंट करता है। इनमें से कोई भी उपलब्ध न हो, तो ccam Node.js, Bun या ccusage इंस्टॉल करने को कहता है। Linux और macOS पर ccusage, ccam की जगह ले लेता है; Windows पर ccam उसके ख़त्म होने का इंतज़ार करता है और उसी के exit code के साथ बाहर निकलता है। WSL में ccam, Windows drive पर रखे `ccusage`, `bun` या `npx` को छोड़ देता है, क्योंकि वे Windows प्रोग्राम की तरह चलते और उन्हें अकाउंट फ़ोल्डर नहीं मिलते।

- रिपोर्ट में वे अकाउंट आते हैं जिनके फ़ोल्डर में बातचीत है (यानी `projects` फ़ोल्डर)। जो बातचीत अकाउंट किसी ग्रुप के ज़रिए साझा करते हैं, वह एक ही बार गिनी जाती है।
- `-a` के साथ, जो अकाउंट किसी ग्रुप के ज़रिए अपना इतिहास साझा करता है, उसके साथ पूरे ग्रुप की बातचीत रिपोर्ट में आ जाती है, और ccam बताता है कि किन अकाउंट्स की: `ccam: work shares its conversation history with personal, so the report counts their conversations too`।
- जब तक आप किसी एक टूल का नाम न दें, ccusage अपने ढूँढे दूसरे कोडिंग टूल (जैसे Codex) की रिपोर्ट भी देता है। `ccam ccusage claude daily` सिर्फ़ Claude Code की रिपोर्ट देता है।
- ccam के ज़रिए चलने पर ccusage अपनी सेटिंग्स (`ccusage.json`) सिर्फ़ `./.ccusage` और अकाउंट फ़ोल्डरों से पढ़ता है। कोई दूसरी फ़ाइल देनी हो, तो `--config` से दें: `ccam ccusage daily --config ~/.config/claude/ccusage.json`। `bun x` और `npx` ccam के अपने फ़ोल्डर में शुरू होते हैं, इसलिए अगर `./.ccusage/ccusage.json` मौजूद है और आपने कोई फ़ाइल नहीं दी, तो ccam वह फ़ाइल `--config` के ज़रिए उन्हें दे देता है, और relative `--config` को भी पूरे पाथ में बदलकर देता है। ccusage बाक़ी relative पाथ, जैसे `--pi-path`, ccam के फ़ोल्डर के हिसाब से पढ़ता है, इसलिए उन्हें पूरे पाथ के साथ दें।
- जिस फ़ोल्डर के पाथ में कॉमा हो, उसे ccusage दो फ़ोल्डर समझ लेता, इसलिए ccam उसे मना कर देता है और अकाउंट का नाम बताता है। ऐसे अकाउंट को `-a` से बाहर रखें।
- `ccusage` ccam की एक कमांड है, इसलिए ccusage नाम का अकाउंट `ccam run ccusage` से शुरू होता है; `ccam doctor` भी यह बताता है।

## यह कैसे काम करता है

### संख्याएँ कहाँ से आती हैं

संख्याएँ तीन जगहों से आती हैं:

- Anthropic का usage endpoint (`GET https://api.anthropic.com/api/oauth/usage`), जिसे ccam हर अकाउंट के अपने लॉगिन से बुलाता है। इसका कोई सार्वजनिक दस्तावेज़ नहीं है और यह बदल सकता है; इसका फ़ॉर्मैट बदलने पर `ccam doctor` आपको बताता है।
- वे मान जो Claude Code अपनी स्टेटस लाइन कमांड को देता है, और जिन्हें `ccam statusline` सेव करता है।
- `usage_source = "claude"` होने पर Claude Code की अपनी जाँच ([ऊपर देखें](#usage-from-claude-code-itself))।

ccam सभी अकाउंट्स की जाँच एक साथ, लेकिन हर अकाउंट के लिए अलग-अलग करता है, और जैसे ही कोई अकाउंट जवाब देता है, उसकी लाइनें फिर से बना देता है। कनेक्ट होने में 2 सेकंड तक लग सकते हैं, और हर अकाउंट को कुल 3 सेकंड मिलते हैं। जो अकाउंट विफल हो जाए या समय पर जवाब न दे, उसकी सेव की गई संख्याएँ दिखती हैं, इसलिए एक धीमा अकाउंट बाक़ियों को कभी नहीं रोकता। ccam redirects फ़ॉलो नहीं करता, क्योंकि redirect से token किसी और जगह पहुँच जाता। किसी भी जवाब का वह ज़्यादा से ज़्यादा 1 MB ही पढ़ता है।

<!-- motion:usage-fetch -->

`personal` और `work` समय पर जवाब देते हैं, इसलिए उनकी ताज़ा संख्याएँ दिखती हैं। `side` को 3 सेकंड से ज़्यादा लगते हैं, इसलिए ccam उसकी सेव की गई संख्याएँ दिखाता है। इसके बाद ccam हर अकाउंट का एक block बनाता है और वह अकाउंट चुनता है जिसका नाम आख़िरी लाइन में आता है।

किसी एक अकाउंट के लिए ccam ये जाँचें इसी क्रम में करता है:

<!-- motion:usage-cache -->

1. `--source cache` होने पर ccam सीधे सेव की गई संख्याओं पर जाता है।
2. `--no-cache` न हो, तो ccam `~/.local/state/ccam/usage/<name>.json` में रखा 60 सेकंड से कम पुराना live नतीजा इस्तेमाल करता है, और उसे अभी के समय के हिसाब से परखता है: जो विंडो इस बीच रीसेट हो चुकी है, वह 0% दिखाती है, और जिस फ़ाइल का समय घड़ी से आगे है, वह ताज़ा नहीं मानी जाती। इसलिए `ccam usage` को लगातार दो बार चलाने पर हर अकाउंट के लिए एक ही request जाती है।
3. ccam `.credentials.json` (या macOS कीचेन) से लॉगिन का सिर्फ़ `claudeAiOauth` हिस्सा पढ़ता है, और उसे बदलता नहीं। सब्सक्रिप्शन वाला लॉगिन न हो, तो `not logged in` दिखता है, या अगर `.claude.json` में API key है, तो `no limits (API)`। जिस लॉगिन का refresh token एक्सपायर हो चुका है, या जिसे Claude Code ने हटा दिया है, उस पर `` login expired → `ccam login <name>` `` दिखता है और उसकी जाँच नहीं होती।
4. ccam एक्सपायर हुआ access token इस्तेमाल नहीं करता। `--refresh` के बिना अकाउंट अपनी सेव की गई संख्याओं के साथ ``access token expired; `ccam <name>` renews it when it starts`` दिखाता है।
5. नहीं तो ccam endpoint को बुलाता है। ccam 401 या 403 को एक्सपायर हुआ लॉगिन मानता है (`login expired: authentication failed (401)`), और कोई दूसरा status या ऐसा जवाब जिसे वह पढ़ न सके, त्रुटि मानता है; दोनों हालात में सेव की गई संख्याएँ दिखती हैं। Ctrl+C से रुकी जाँच `cancelled` दिखाती है। 429 का मतलब है कि endpoint को इस अकाउंट के लिए बहुत ज़्यादा requests मिल चुकी हैं: ccam `<name>.pause` में दोबारा पूछने का समय लिखता है (`Retry-After`, नहीं तो 5 मिनट, ज़्यादा से ज़्यादा एक घंटा), सेव की गई संख्याओं के साथ `rate limited by the usage endpoint; asking again after 15:10` दिखाता है, और तब तक उस अकाउंट के लिए endpoint को नहीं बुलाता, `--no-cache` के साथ भी नहीं। तुरंत दोबारा पूछने से rate limit बस और लंबी हो जाती।
6. ccam सही जवाब को जाँच के समय के साथ `<name>.json` में लिखता है।

सेव की गई संख्याओं के लिए ccam सबसे नई सेव की गई जाँच लेता है (`<name>.json`, या Claude Code की जाँचों से बनी `<name>.claude.json`)। अगर `<name>.statusline.json` उसके बाद लिखी गई है, तो ccam उसकी 5 घंटे और साप्ताहिक विंडो को जाँच वाली संख्याओं के ऊपर रख देता है। मॉडल वाली विंडो स्टेटस लाइन में नहीं होतीं, इसलिए वे वैसी ही रहती हैं जैसी जाँच ने सेव की थीं। संख्याएँ सेव होने के बाद जो विंडो रीसेट हो चुकी है, वह 0% दिखाती है, क्योंकि पुराना प्रतिशत अब सही नहीं रहा। इसी वजह से उदाहरण में `personal` बिना रीसेट समय के `0%` दिखाता है।

endpoint दो फ़ॉर्मैट में जवाब देता है। नए फ़ॉर्मैट में एक `limits` array होता है, जिसमें `session` (5 घंटे), `weekly_all` और `weekly_scoped` (हर मॉडल के लिए) entries होती हैं। पुराने फ़ॉर्मैट में `five_hour`, `seven_day`, `seven_day_opus` और `seven_day_sonnet` objects होते हैं। ccam दोनों पढ़ता है: `limits` array को प्राथमिकता मिलती है, और जो उसमें नहीं है, वह ccam पुराने objects से लेता है। जिस जवाब में कोई सीमा ही न हो, उसे ccam बदला हुआ फ़ॉर्मैट मानता है, और `ccam doctor` आपको इसकी सूचना देता है।

### सीमा का रिकॉर्ड

जब Claude Code किसी turn को उपयोग सीमा पर रोकता है, तो [ccam plugin](/docs/install#claude-code-plugin) का hook बातचीत से वह request पढ़ता है जो मना हुई थी: कौन-सी विंडो भरी थी (5 घंटे, साप्ताहिक, Opus, Sonnet या Fable) और वह कब रीसेट होगी। hook यह जानकारी `~/.local/state/ccam/usage/<name>.limit.json` में लिखता है। ccam इस रिकॉर्ड को बाक़ी हर स्रोत से मिली जानकारी के ऊपर रखता है: इसमें दर्ज हर विंडो अपने रीसेट तक 100% मानी जाती है, सेव की गई संख्याएँ चाहे जितनी पुरानी या कम हों। इसलिए `ccam next --auto`, `ccam pick`, `--fallback` और [`auto_switch`](/features/auto-switch) उससे पहले उस अकाउंट को दोबारा नहीं चुनते।

कोई सीमा अपने रीसेट समय से पहले भी ख़त्म हो सकती है, जैसे जब आप limit reset इस्तेमाल करते हैं (Claude Code में `/limit-reset`)। इसलिए अगर सीमा के 5 मिनट या उससे ज़्यादा बाद usage endpoint की कोई जाँच (ccam की हो या Claude Code की) उस विंडो को 100% से नीचे दिखाए, तो उस विंडो के लिए यह जाँच रिकॉर्ड पर भारी पड़ती है। स्टेटस लाइन की संख्याएँ यहाँ नहीं गिनी जातीं। 5 मिनट का यह अंतर इसलिए रखा गया है कि जिस अकाउंट की request अभी-अभी मना हुई है, वह ऐसी संख्याओं के आधार पर फिर से न चुना जाए जिनमें सीमा अभी दिखी ही नहीं।

जब और कुछ पता न हो, तो अकाउंट पर सिर्फ़ रिकॉर्ड की जानकारी दिखती है (`-v` के साथ `source: the usage limit Claude Code reported`)। बिना निगरानी वाले sessions (`-p` runs और background sessions) के लिए hook कोई रिकॉर्ड नहीं लिखता, हालाँकि `ccam agent` अपने runs की सीमाएँ ख़ुद दर्ज करता है। संगठन की लगाई रोक का भी रिकॉर्ड नहीं बनता (जैसे जब संगठन का उपयोग ख़त्म हो गया हो या संगठन के किसी ग्रुप की सीमा $0 हो), क्योंकि उसके admins उसे कभी भी हटा सकते हैं। किसी दूसरे Claude अकाउंट में `ccam login` करने पर रिकॉर्ड हट जाता है; फ़ाइल मिटाने से भी वह हट जाता है।

### tokens renew करना

refresh tokens बदलते रहते हैं: एक को renew करने पर नया refresh token मिलता है और पुराना बेकार हो जाता है। अगर Claude Code उसी अकाउंट से चल रहा हो और उसी दौरान ccam लॉगिन renew कर दे, तो वह session साइन आउट हो जाएगा। इसलिए `ccam usage` tokens सिर्फ़ पढ़ता है, कभी लिखता नहीं, जब तक आप `--refresh` न दें।

ccam macOS कीचेन में कभी नहीं लिखता। वहाँ के एक्सपायर हुए लॉगिन के लिए वह अकाउंट के फ़ोल्डर में Claude Code शुरू करता है, उसी request के साथ जो [ऊपर](#usage-from-claude-code-itself) बताई है: Claude Code शुरू होते समय अपने locks के साथ लॉगिन renew करता है, इसलिए अकाउंट के चल रहे sessions साइन इन बने रहते हैं। फिर ccam renew हुए token से usage endpoint से पूछता है। एक लॉगिन का एक समय में एक ही renewal चलता है, और तब तक `ccam rename`, `remove` और `logout` मना करते हैं। Ctrl+C के बाद, शुरू हो चुके renewal को 5 सेकंड और मिलते हैं, उसके बाद ccam Claude Code से बाहर निकलने को कहता है। उसके बाद भी लॉगिन एक्सपायर रहे, तो अकाउंट पर `token not renewed: still expired after running Claude Code` दिखता है।

`.credentials.json` वाले लॉगिन के लिए ccam:

1. `ccam import` से उसी जगह रजिस्टर हुए अकाउंट्स के लिए मना कर देता है, क्योंकि सीधे चलाया गया `claude` ccam की जानकारी के बिना वही लॉगिन इस्तेमाल कर सकता है;
2. lock फ़ाइल `~/.local/state/ccam/locks/profile-<name>.refresh.lock` लेता है, ताकि दो ccam processes कभी एक ही token को renew न करें। जब तक यह lock किसी दूसरे process के पास है, अकाउंट पर `token not renewed: another ccam process is using this login right now (a refresh, rename, remove or logout)` दिखता है। `ccam rename`, `remove` और `logout` भी यही lock लेते हैं, और renewal चलते समय मना कर देते हैं;
3. lock मिलने के बाद, अगर अकाउंट का कोई session चल रहा है, तो मना कर देता है, चाहे वह session किसी भी तरह शुरू हुआ हो (ccam से, सीधे `claude` से, किसी IDE से, या background session और उसके पीछे चलने वाले daemon से, जो लॉगिन ख़ुद renew करता है); और अगर किसी दूसरे process ने token पहले ही renew कर दिया है, तो request नहीं भेजता;
4. जब तक अकाउंट फ़ोल्डर में Claude Code के अपने renewal locks (`.oauth_refresh.lock`, `<folder>.lock`) मौजूद हैं, कुछ नहीं भेजता, क्योंकि उस समय Claude Code ख़ुद वह लॉगिन renew कर रहा होता है;
5. refresh token को token endpoint पर भेजता है और जवाब के लिए 30 सेकंड तक रुकता है, यानी उतना ही समय जितना Claude Code अपने renewals को देता है। भेजी जा चुकी request को ccam बीच में कभी नहीं रोकता, Ctrl+C पर भी नहीं: हो सकता है सर्वर refresh token बदल चुका हो, और नया लॉगिन सिर्फ़ उसके जवाब में आता है। Ctrl+C या hangup बाक़ी जाँचें रोक देता है, और जवाब सेव होते ही ccam बाहर निकल जाता है (Ctrl+C के बाद exit code 130 के साथ);
6. Claude Code का write lock (`.storage-write.lock`) लेकर सेव करता है, और `.credentials.json` में, वह उस समय जैसी भी हो, सिर्फ़ token वाले fields बदलता है: इस बीच Claude Code ने जो लिखा (जैसे कोई MCP साइन-इन), वह बना रहता है; इस बीच Claude Code ने जो लॉगिन renew किया, वही रखा जाता है; और logout कभी पलटा नहीं जाता। अगर जवाब में नए refresh token की उम्र दी हो, तो ccam उसे Claude Code की तरह `refreshTokenExpiresAt` में रखता है।

जो refresh पूरा नहीं हो पाता, उसका कारण अकाउंट की लाइन पर या उसकी सेव की गई संख्याओं के ऊपर दिखता है: जैसे `token not renewed: a session is running`, या अगर request भेजी गई पर उसका जवाब इस्तेमाल या सेव न हो सका, तो `login may be lost: …`, साथ में यह सलाह कि अगर इसके बाद Claude Code लॉग इन करने को कहे, तो `ccam login <name>` चलाएँ।

### स्टेटस लाइन से संख्याएँ जुटाना

Claude Code स्टेटस लाइन कमांड चलाता है और pipe से उसे एक JSON document देता है। ccam उसमें से मॉडल का नाम और `rate_limits` पढ़ता है:

<!-- motion:usage-statusline -->

1. ccam अकाउंट को `CCAM_PROFILE` से पहचानता है, जिसे वह Claude Code शुरू करते समय सेट करता है; यह न हो, तो `CLAUDE_CONFIG_DIR` को अकाउंट फ़ोल्डरों से मिलाकर।
2. ccam `rate_limits.five_hour` और `rate_limits.seven_day` पढ़ता है। API key वाले अकाउंट्स के JSON में, और session के पहले जवाब से पहले, rate limits नहीं होतीं; तब कुछ सेव नहीं होता।
3. ccam `~/.local/state/ccam/usage/<name>.statusline.json` लिखता है। endpoint जवाब न दे, तो `ccam usage` इसी फ़ाइल को इस्तेमाल करता है।
4. ccam `[name] model  5h <bar> N% ↻<left>  7d <bar> N% ↻<left>` प्रिंट करता है। model पता न हो, तो उसे छोड़ दिया जाता है, और जिस विंडो का उपयोग पता न हो, उसे भी; सेव की गई संख्याओं में Fable विंडो हो (और उसका रीसेट न बीता हो), तो उनके बाद `Fable <bar> N% ↻<left>` जुड़ता है, और जिस विंडो का आगे का रीसेट पता न हो, उसका `↻` वाला हिस्सा छोड़ दिया जाता है। `--wrap` होने पर वह आपकी कमांड को उसी input के साथ `sh -c` से चलाता है और उसका output वैसे ही प्रिंट करता है जैसे Claude Code स्टेटस लाइन दिखाता है: हर वह लाइन जो ख़ाली नहीं है, और पहली लाइन के आगे `[name]`। जो कमांड विफल हो जाए, उसकी जगह सिर्फ़ अकाउंट का नाम दिखता है। Windows पर ccam कमांड को उसी तरह चलाता है जैसे Claude Code चलाता है: Git Bash इंस्टॉल हो, तो उससे, नहीं तो PowerShell से।
5. जब 5 घंटे या साप्ताहिक उपयोग 90% या उससे ज़्यादा हो और कोई दूसरा अकाउंट मौजूद हो, तो पंक्ति के नीचे दूसरी लाइन में `→ ccam next --auto --continue` दिखता है, जैसे `[work] Opus  5h ███████▌ 93% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`। wrap की गई कमांड के output में ऐसा सुझाव नहीं जुड़ता।

wrap की गई कमांड की अपनी कोई समय-सीमा नहीं है: Claude Code स्टेटस लाइन कमांड को 10 मिनट देता है और नया अपडेट शुरू होते ही पिछला run रोक देता है, इसलिए धीमी कमांड वैसे ही दिखती है जैसे ccam के बिना दिखती। जब Claude Code ccam को बंद करता है, तो कमांड भी बंद हो जाती है (Linux और macOS पर उसके शुरू किए हर process के साथ)।

`ccam statusline install` हर अकाउंट की `settings.json` में `statusLine` लिखता है और उस object की बाक़ी keys, जैसे `padding`, `refreshInterval` और `hideVimModeIndicator`, बनाए रखता है। अगर किसी अकाउंट में पहले से स्टेटस लाइन कमांड है, तो ccam उसे `--wrap '<old command>'` के रूप में रखता है; Windows पर `--wrap-base64 <base64>` के रूप में, जिसे किसी भी shell में quotes की ज़रूरत नहीं पड़ती। अगर स्टेटस लाइन पहले से ccam चलाती है (किसी दूसरे पाथ से, या उस तरह quote की हुई जैसे किसी पुराने वर्ज़न ने लिखा था), तो ccam उसे wrap करने की जगह बदल देता है, और वह जिस कमांड को wrap करती है, उसे बनाए रखता है।

Windows पर ccam अपना पाथ forward slashes के साथ और home फ़ोल्डर के लिए `~` लगाकर लिखता है (`~/.local/bin/ccam.exe statusline`), जिसे Git Bash और PowerShell दोनों समझते हैं। जिस पाथ को quotes की ज़रूरत हो, उसे ccam Claude Code के shell के हिसाब से पूरा लिखता है: Git Bash के लिए `'…'`, PowerShell के लिए `& '…'`। ग्रुप के ज़रिए साझा `settings.json` अपने लिंक से एक ही बार लिखी जाती है, इसलिए ग्रुप के हर अकाउंट को यह बदलाव मिल जाता है। कमांड दोबारा चलाने पर, जो फ़ाइलें पहले से ccam इस्तेमाल करती हैं, उनके लिए `(already set)` प्रिंट होता है।

## सुरक्षा और विशेष स्थितियाँ

- जब तक आप `--refresh` न दें, `ccam usage` token फ़ाइल कभी नहीं बदलता। access token एक्सपायर हो जाए, तो अकाउंट को एक बार `ccam <name>` से चलाएँ; Claude Code उसे renew कर देगा। पूरी तरह एक्सपायर हुए लॉगिन के लिए `ccam login <name>` चलाना होगा।
- `--refresh` चल रहे अकाउंट (तब भी जब Claude Code ccam के बिना शुरू हुआ हो) या import किए गए अकाउंट की लॉगिन फ़ाइल को कभी नहीं छूता, और कीचेन वाले लॉगिन Claude Code पर छोड़ देता है। जो refresh मना हो जाता है, उसके लिए सेव की गई संख्याएँ और कारण दिखते हैं (`token not renewed: …`)।
- usage endpoint का कोई सार्वजनिक दस्तावेज़ नहीं है और यह बदल सकता है। ऐसा होने पर भी आपको सेव की गई संख्याएँ दिखती रहती हैं, और `ccam doctor` फ़ॉर्मैट के बदलाव की सूचना देता है।
- न सेव की गई संख्याएँ हों, न जवाब मिले, तो अकाउंट की लाइन पर `lookup failed:` और कारण दिखता है, जैसे `--source cache` के साथ `no saved usage`।
- cache फ़ाइलों में सिर्फ़ प्रतिशत और रीसेट समय रहते हैं, tokens कभी नहीं।

## संबंधित

- [ccam अकाउंट कैसे चुनता है](/docs/account-selection)
- [सीमा पर काम जारी रखना](/features/next)
- [अकाउंट का अपने-आप स्विच होना](/features/auto-switch)
- [Claude Code की उपयोग सीमा पूरी होने पर क्या करें](/guides/usage-limit-workflow)
- [कमांड संदर्भ](/docs/commands)
