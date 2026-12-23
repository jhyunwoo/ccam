---
title: "ccam के साथ herdr और Herdr ऐप इस्तेमाल करना"
description: "herdr या Herdr ऐप में ccam इस्तेमाल करें। देखें कि हर pane या टर्मिनल किस अकाउंट से चल रहा है, बातचीत वापस पाएँ, और काम दूसरे अकाउंट्स को दें।"
updated: 2026-12-23
order: 0
translation: machine
sourceHash: "068b2e3b14d8"
---

[herdr](https://github.com/ogulcancelik/herdr) और Herdr ऐप, दोनों एक ही स्क्रीन पर कई Claude Code session रखते हैं। ccam दोनों के साथ काम करता है, इसलिए हर session अपना अकाउंट बनाए रखता है। आपको तीन चीज़ें मिलती हैं:

- आप पहचान सकते हैं कि हर session किस अकाउंट से चल रहा है।
- दोबारा शुरू होने के बाद session उसी अकाउंट से, उसी बातचीत में लौट आता है।
- कोई session आपके दूसरे अकाउंट्स को काम दे सकता है, ऐसी विंडो में जहाँ आप उसे काम करते देखते हैं।

ccam के बिना इनमें से कुछ नहीं होता:

- हर session बस `claude` है, इसलिए अकाउंट्स को अलग पहचाना नहीं जा सकता।
- दोबारा शुरू होने के बाद herdr session को सादे `claude --resume` से खोलता है। यह अकाउंट के फ़ोल्डर की जगह `~/.claude` इस्तेमाल करता है, इसलिए बातचीत मिलती नहीं या ग़लत अकाउंट से खुलती है।
- दोबारा शुरू होने के बाद Herdr ऐप टर्मिनल को ख़ाली shell के रूप में वापस लाता है।
- किसी दूसरे अकाउंट को सौंपा गया काम आपकी नज़र से दूर चलता है।

## आप कौन-सा इस्तेमाल करते हैं?

ये दो अलग प्रोग्राम हैं।

| | herdr | Herdr ऐप |
| --- | --- | --- |
| यह क्या है | coding agents के लिए एक टर्मिनल multiplexer। इसकी कमांड `herdr` है। | एक डेस्कटॉप ऐप। इसका इंजन herdr-core है। इसकी कमांड `herdr-app` और `hc` हैं। |
| Claude Code चलता है | एक pane में | एक टर्मिनल (एक टैब) में |
| आप इसके अंदर तब होते हैं जब | `echo $HERDR_ENV` `1` प्रिंट करे | `echo $HC_TERMINAL_ID` `t1w` जैसा कोई पता प्रिंट करे |

अगर herdr किसी Herdr ऐप टर्मिनल के अंदर चलता है, तो ccam उसे herdr ही मानता है। जो चरण दोनों में एक जैसे हैं, यह पेज उन्हें एक ही बार देता है, और जो अलग हैं उन पर निशान लगा देता है।

उदाहरणों में दो अकाउंट हैं, `c2` और `c3`। अपने अकाउंट्स के नाम इस्तेमाल करें। `ccam list` उन्हें दिखाता है।

## इसे सेट अप करें

यह हर उस कंप्यूटर पर एक बार करें जहाँ herdr या Herdr ऐप चलता है, नीचे दिए क्रम में। जो session herdr या Herdr ऐप में नहीं है, उस पर इसका असर नहीं पड़ता, और चालू करने की कोई सेटिंग नहीं है।

### वर्ज़न जाँचें

shell में ये चलाएँ:

```sh
ccam --version
herdr status
hc --version
```

- **ccam 0.21.0 या उसके बाद का।** herdr के लिए 0.20.0 काफ़ी है। Herdr ऐप को 0.21.0 चाहिए। ccam का नवीनतम वर्ज़न पाने के लिए `ccam update` चलाएँ।
- **herdr 0.9.2 या उसके बाद का।** पुराना herdr वापस लाने की कमांड को अनदेखा कर देता है। `herdr status` दो वर्ज़न दिखाता है: client का, और `server:` के नीचे चल रहे server का। गिनती server के वर्ज़न की होती है। `herdr update` के बाद server के दोबारा शुरू होने तक दोनों अलग हो सकते हैं।
- **Herdr ऐप।** यह गाइड Herdr ऐप 0.1.21 और उसके इंजन herdr-core 0.1.23 के साथ जाँची गई है। `hc --version` herdr-core का वर्ज़न प्रिंट करता है।

जो आप इस्तेमाल करते हैं, सिर्फ़ उसकी लाइन चाहिए।

### पक्का करें कि pane को ccam मिल जाए

plugin के hooks `ccam hook herdr` चलाते हैं, और वापस लाने पर pane के नए shell में `ccam run …` चलता है। दोनों के लिए `ccam` उस shell के `PATH` में होना चाहिए जिसे herdr या Herdr ऐप शुरू करता है। नया pane या टर्मिनल खोलें और चलाएँ:

```sh
command -v ccam
```

यह एक पाथ प्रिंट करे, जैसे `/home/you/.local/bin/ccam`। अगर कुछ प्रिंट न हो, तो अपने shell की startup फ़ाइल, जैसे `~/.zshrc` या `~/.bashrc`, में ccam वाला फ़ोल्डर `PATH` में जोड़ें। install स्क्रिप्ट ccam को `~/.local/bin` में रखती है, और `go install` `~/go/bin` में। फिर नया pane खोलें: जो pane पहले से खुला है, वह अपना पुराना `PATH` रखता है।

Herdr ऐप में `herdr-core` या `hc` भी उसी `PATH` में होना चाहिए (`command -v hc`)। herdr को इससे ज़्यादा कुछ नहीं चाहिए, क्योंकि वह हर pane को बता देता है कि उसका अपना `herdr` कहाँ है।

### plugins इंस्टॉल करें

ccam से एक session शुरू करें, जैसे `ccam c2`, और Claude Code के अंदर plugins इंस्टॉल करें:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

```sh
/plugin install ccam --marketplace jhyunwoo/ccam
```

- `ccam-herdr` herdr के sidebar में या टर्मिनल के label में अकाउंट का नाम देता है, और वापस लाने की कमांड भेजता है। यह session शुरू होने पर और turn ख़त्म होने पर `ccam hook herdr` चलाता है।
- `ccam` काम अपने दूसरे अकाउंट्स को उनकी अपनी विंडो में देने के लिए है ([नीचे](#hand-work-to-your-other-accounts))। इसका skill Claude Code को बताता है कि यह कब और कैसे करना है। अगर आपको सिर्फ़ नाम और वापस लाना चाहिए, तो इसे छोड़ दें।

इन्हें एक बार इंस्टॉल करें। जो अकाउंट किसी ग्रुप के ज़रिए एक्सटेंशन साझा करते हैं, जैसे `default` ग्रुप करता है, वे सब इन्हें लोड करते हैं ([Claude Code plugin](/docs/install#claude-code-plugin))। कौन-से अकाउंट इन्हें लोड करते हैं, यह देखने के लिए shell में `ccam ext` चलाएँ:

```console
$ ccam ext
Plugins
                   c2       c3       c4
  ccam-herdr@ccam  default  default  -
  ccam@ccam        default  default  -
```

`default` जैसे ग्रुप के नाम का मतलब है कि अकाउंट plugin को उस ग्रुप से लोड करता है, और `account` का मतलब है कि अपने फ़ोल्डर से। `-` का मतलब है कि अकाउंट उसे लोड नहीं करता: उस अकाउंट को शुरू करें (`ccam c4`) और plugins वहाँ भी इंस्टॉल करें। `(off)` का मतलब है कि plugin इंस्टॉल है पर बंद है। उस अकाउंट के session में `/plugin` में इसे चालू करें।

जो session plugins इंस्टॉल करते समय पहले से चल रहा था, वह दोबारा शुरू होने तक उन्हें लोड न करे, ऐसा हो सकता है।

### herdr का Claude Code integration छोड़ दें

herdr का Claude Code के लिए अपना integration है (`herdr integration install claude`)। ccam के साथ इसे इस्तेमाल न करें। यह भी pane को फिर खोलता है, इसलिए दोनों कोशिश करेंगे। ccam की कमांड पहले चलती है। लेकिन जिस pane की जानकारी ccam ने अभी नहीं दी, जैसे वह pane जो अभी अपने पहले turn के ख़त्म होने का इंतज़ार कर रहा है, वह herdr के अपने `claude --resume` पर लौट जाता है। वह `~/.claude` के तहत खुलता है, हो सकता है ग़लत अकाउंट से।

यह integration एक `SessionStart` hook है जो `herdr-agent-state.sh` चलाता है। herdr इसे उस shell के Claude Code फ़ोल्डर में लिखता है जिससे आप इसे इंस्टॉल करते हैं। सादे shell से यह `~/.claude` है, जिसे सिर्फ़ सादा `claude` पढ़ता है, इसलिए वहाँ ccam के sessions को कोई नुकसान नहीं होता। ccam session के अंदर के shell से, जैसे Claude Code का अपना Bash tool, यह उस अकाउंट का फ़ोल्डर है। `ccam migrate` भी `~/.claude/settings.json` के साथ यह hook कॉपी कर देता है। इसे अपने अकाउंट्स में खोजने के लिए:

```sh
grep -l herdr-agent-state ~/.local/share/ccam/profiles/*/settings.json
```

यह जो फ़ाइलें प्रिंट करे, उनमें से हर एक integration को लोड करती है। उसे खोलें और `SessionStart` की वह एंट्री हटा दें जिसकी कमांड `herdr-agent-state.sh` चलाती है। जब फ़ाइल किसी ग्रुप के ज़रिए साझा हो, तो पाथ `~/.local/share/ccam/groups/` के अंदर का लिंक होता है, और बदलाव उस ग्रुप के हर अकाउंट पर लागू होता है। यह पैटर्न ccam के बनाए अकाउंट्स को कवर करता है। जिस अकाउंट को आपने `ccam import` से रजिस्टर किया, वह अपना पुराना फ़ोल्डर रखता है, जिसे `ccam list --json` दिखाता है।

### हर session ccam से शुरू करें

pane या टर्मिनल खोलें और Claude Code को हमेशा की तरह ccam से शुरू करें। herdr में, डिफ़ॉल्ट key के साथ, `ctrl+b` और फिर `v` या `-` pane को बाँटता है, और `ctrl+b` और फिर `c` टैब खोलता है।

```sh
ccam c2
ccam c3 --model opus
ccam "$(ccam pick)"
```

`ccam c2`, `c2` अकाउंट शुरू करता है। `ccam "$(ccam pick)"` सबसे ज़्यादा गुंजाइश वाला अकाउंट शुरू करता है, इसलिए एक के बाद एक खोले गए pane आपके अकाउंट्स में बँट जाते हैं ([स्क्रिप्ट के लिए अकाउंट चुनना](/features/pick))।

अकाउंट सिर्फ़ उसी session का होता है जिसे ccam शुरू करता है। सादा `claude` ccam का नहीं है, और ccam उसके लिए कुछ नहीं करता। इसमें Herdr ऐप के + मेन्यू का Claude टैब भी शामिल है, जो सादा `claude` शुरू करता है। Herdr ऐप में किसी टर्मिनल में `ccam c2` चलाएँ, या ऐसा टैब खोलें जो उसे आपके लिए शुरू करे:

```sh
herdr-app do tab.new --name c2 --folder "$PWD" --argv '["ccam","c2"]'
```

यह `c2` नाम का एक टैब खोलता है, मौजूदा फ़ोल्डर में, जो `ccam c2` चलाता है। अगर आप Claude Code से कहें कि वह आपके लिए दूसरा Claude Code खोले, तो ccam plugin का skill भी यही करता है, इसलिए नए session को एक अकाउंट मिलता है।

herdr में Claude Code को `herdr agent start --kind claude` से शुरू न करें। यह pane में सादा `claude` टाइप करता है, इसलिए उस session का कोई अकाउंट नहीं होता, और ccam उसके लिए न sidebar का नाम तय करता है, न वापस लाने की कमांड।

### जाँचें कि यह काम कर रहा है

pane या टर्मिनल में `ccam c2` शुरू करें, एक prompt भेजें, और जवाब आने तक रुकें।

- **herdr में,** sidebar में pane का नाम `claude` से बदलकर `claude · c2` हो जाता है।
- **Herdr ऐप में,** उस टर्मिनल में `hc get $HC_TERMINAL_ID` चलाएँ। इसे Claude Code के prompt से चलाने के लिए पहले `!` टाइप करें। output में `labels` के नीचे `"ccam.account":"c2"` होना चाहिए। साथ में `"keep":true` भी होना चाहिए, जो टर्मिनल को दोबारा शुरू होने के बाद लौटने के लिए चाहिए ([नीचे](#get-the-conversation-back-after-a-restart))।

herdr में वापस लाना आज़माने के लिए `herdr server stop` से उसका server बंद करें और `herdr` फिर चलाएँ। इससे herdr के हर pane का हर प्रोग्राम बंद हो जाता है, इसलिए यह तब करें जब वहाँ कुछ और न चल रहा हो। pane `ccam run c2 --resume …` के रूप में उसी बातचीत में खुलना चाहिए। `ctrl+b` और फिर `q` से detach करने पर कुछ बंद नहीं होता, इसलिए उसमें वापस लाने की ज़रूरत नहीं पड़ती। herdr agent pane फिर खोलता है, जब तक `~/.config/herdr/config.toml` इसे बंद न कर दे:

```toml
[session]
resume_agents_on_restore = false
```

अगर आपके पास यह लाइन है, तो इसे हटा दें। Herdr ऐप अपने इंजन के या कंप्यूटर के अगले रीस्टार्ट पर वापस लाता है।

अगर कुछ कम है, तो [समस्याएँ और समाधान](#problems-and-fixes) देखें।

## देखें कि session कौन-सा अकाउंट इस्तेमाल करता है

**herdr में** कुछ ही सेकंड में sidebar में pane का नाम `claude` से बदलकर `claude · c2` हो जाता है। यह वही टेक्स्ट है जो ccam टर्मिनल के शीर्षक में रखता है। Claude Code के बाहर निकलने पर herdr वह नाम हटा देता है।

**Herdr ऐप में** टर्मिनल को एक label मिलता है, `ccam.account=c2`। इसे देखने के लिए टर्मिनल में यह चलाएँ:

```sh
hc get $HC_TERMINAL_ID
```

आपके अपने session के लिए ऐप का sidebar अब भी टैब का नाम या Claude Code का शीर्षक दिखाता है, क्योंकि ऐप में किसी प्रोग्राम के लिए वहाँ अकाउंट का नाम रखने की जगह नहीं है। अकाउंट agents की सहायक पंक्तियों में दिखता है ([नीचे](#hand-work-to-your-other-accounts))। अगर session किसी दूसरे अकाउंट से आगे बढ़ता है, जैसे उपयोग सीमा पर, तो label भी उसके साथ बदल जाता है।

## दोबारा शुरू होने के बाद बातचीत वापस पाएँ

turn ख़त्म होने के बाद ccam herdr या Herdr ऐप को बताता है कि session को फिर कैसे खोलना है। दोबारा शुरू होने पर वह session के फ़ोल्डर में यह कमांड चलाता है:

```console
ccam run c2 --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

बातचीत `c2` अकाउंट से खुलती है, और आप वहीं लौट आते हैं जहाँ थे।

- **herdr में** यह तब होता है जब herdr दोबारा शुरू होता है। ccam ने जिन pane की जानकारी दी थी, उनमें से हर एक अपनी कमांड से फिर खुलता है।
- **Herdr ऐप में** यह तब होता है जब ऐप का इंजन दोबारा शुरू हो या कंप्यूटर रीबूट हो, और सिर्फ़ रखे गए टर्मिनल के लिए। रखा गया जो टर्मिनल ccam ने नहीं बताया, वह अपने फ़ोल्डर में ख़ाली shell के रूप में खुलता है। जो टर्मिनल रखा नहीं गया, वह वापस नहीं लाया जाता।

ऐप की विंडो में आप जो टर्मिनल खोलते हैं, वे रखे जाते हैं। किसी और तरीक़े से खोला गया टर्मिनल, जैसे मोबाइल ऐप से, शायद न रखा जाए। टर्मिनल रखा गया है या नहीं, यह `hc get $HC_TERMINAL_ID` दिखाता है, और यह उसे चालू कर देता है:

```sh
hc keep $HC_TERMINAL_ID
```

### वापस लाने पर क्या लौटता है

session वैसा ही लौट आता है जैसा था:

- **Permission mode और effort।** turn ख़त्म होते समय session जिस mode में था, उसमें Shift+Tab से बदला गया mode भी शामिल है, और उसका effort level। `default` भी लिखा जाता है, ताकि अकाउंट की `permissions.defaultMode` सेटिंग वापस लाए गए session को कोई दूसरा mode न दे दे।
- **शुरू करने के वे flags जो `--resume` वापस नहीं लाता।** session शुरू करते समय आपने जो flags दिए थे, जैसे `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` और tool व system prompt वाले flags। prompt, `--worktree` और बातचीत चुनने वाले flags छोड़ दिए जाते हैं। साझा MCP सर्वरों के लिए कमांड में किसी flag की ज़रूरत नहीं, क्योंकि `ccam run` उन्हें फिर जोड़ देता है।
- **`--no-auto-switch`।** इसके साथ शुरू किया गया session वापस लाए जाने के बाद भी [अपने अकाउंट पर](/features/auto-switch#keep-one-session-on-its-account) रहता है।
- **Bypass mode सिर्फ़ तब, जब session उसमें जा सकता था।** यह तब लौटता है जब session `bypassPermissions` mode में शुरू हुआ था (`--dangerously-skip-permissions` या `--permission-mode bypassPermissions`) या `--allow-dangerously-skip-permissions` के साथ। जो session इनके बिना शुरू हुआ था, वह बिना bypass के वापस लाया जाता है, बातचीत की फ़ाइल कुछ भी कहे। ccam यह Claude Code process के अपने शुरू करने के flags से पढ़ता है, hook के input, उसके environment variables या बातचीत की फ़ाइल से नहीं, क्योंकि session में चलने वाली कोई कमांड इन्हें नकली बना सकती है या बदल सकती है।
- **Windows पर कम चीज़ें लौटती हैं।** वहाँ ccam किसी दूसरे process के शुरू करने के flags नहीं पढ़ सकता, इसलिए कमांड में permission mode और effort होते हैं, पर शुरू करने का कोई flag नहीं और bypass कभी नहीं। Windows पर Herdr ऐप को label मिलता है, वापस लाना नहीं।

ccam कमांड उसी तरह बनाता है जैसे दूसरे अकाउंट पर जाने (hop) के लिए बनाता है (`relay`, `auto_switch`), इसलिए वापस लाना और अकाउंट बदलना, दोनों एक जैसे flags को एक जैसा बरतते हैं। अगर कोई flag वापस लाने की कमांड की सीमाएँ तोड़ता है (herdr में system prompt में `'`, या दोनों में 64 से ज़्यादा आर्ग्युमेंट), तो कमांड में सिर्फ़ mode, effort और `--no-auto-switch` रहते हैं।

## काम अपने दूसरे अकाउंट्स को दें

herdr या Herdr ऐप में चल रहे Claude Code session से `ccam agent --pane "<task>"` काम को अपनी एक अलग विंडो में interactive Claude Code के रूप में चलाता है, आपके किसी एक अकाउंट से। session का अपना अकाउंट भी वही हो सकता है। आप उसे काम करते देखते हैं, उसके permission prompts का जवाब देते हैं, और उसका जवाब आपके session को लौट जाता है।

यह कमांड आप शायद ही कभी ख़ुद टाइप करते हैं। `ccam` plugin इंस्टॉल हो, तो Claude Code से सादे शब्दों में कहें, जैसे "इस बदलाव को मेरे किसी दूसरे अकाउंट पर रिव्यू करो, और मुझे देखने दो"। plugin का skill Claude Code से agent को `--pane` के साथ शुरू करवाता है, herdr में भी और Herdr ऐप में भी। `/ccam:agent-driven-development` किसी योजना के हर काम के लिए यही करता है। इसके लिए `ccam-herdr` plugin की ज़रूरत नहीं है।

**herdr में** agent आपके बगल में एक नए pane में खुलता है, focus लिए बिना। sidebar उसे `claude · c3 · agent` नाम देता है। जब वह आपका इंतज़ार करता है, तो herdr notification दिखाता है। agent का काम पूरा होने पर भी pane खुला रहता है, और आगे का काम उसे दोबारा इस्तेमाल कर सकता है।

**Herdr ऐप में** agent आपके session के नीचे एक सहायक टर्मिनल में खुलता है। sidebar उसे अकाउंट के नाम वाली एक पंक्ति के रूप में दिखाता है, `c3`। अगर उस नाम का टर्मिनल पहले से खुला है, तो पंक्ति `c3-2` होती है।

- agent क्या कर रहा है यह देखने और उसके permission prompts का जवाब देने के लिए पंक्ति पर क्लिक करें।
- जब वह आपका इंतज़ार करता है, तो ऐप उसके टैब और space को ऐसा चिह्नित करता है कि उसे आपकी ज़रूरत है।
- जब वह जवाब दे चुका होता है, तो ccam उसे ख़त्म करता है और टर्मिनल हटा देता है, इसलिए पंक्ति चली जाती है। आपके session को जवाब मिल जाता है।
- उपयोग सीमा पर agent नए टर्मिनल में दूसरे अकाउंट से आगे बढ़ता है, और ccam पुराना हटा देता है।
- अगर run विफल हो या आप उसे रोकें, तो टर्मिनल रहता है, ताकि आप उसे `hc read <terminal>` से पढ़ सकें।
- `--resume` के साथ आगे का काम एक नया टर्मिनल खोलता है।

Herdr ऐप में आपका session ये लाइनें देखता है:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as c3 in Herdr terminal t5k; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in Herdr terminal t5k is waiting for you
The change drops the last token of every line …
ccam: agent finished as c3; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

agent के किसी permission prompt पर रुकने पर दूसरी लाइन आती है। herdr में ये दोनों लाइनें टर्मिनल की जगह pane का नाम बताती हैं: `ccam: agent runs as c3 in herdr pane w1:p4; session …` और `ccam: the agent in pane w1:p4 is waiting for you`।

अगर आप Claude Code से कहें कि वह दूसरा Claude Code शुरू करे, तो वह उसे ccam से शुरू करता है, `hc run … claude` से नहीं, ताकि agent को एक अकाउंट और ccam की सीमाएँ मिलें। Herdr ऐप में ccam सिर्फ़ उन्हीं टर्मिनल को छूता है जो उसने खोले। वह ऐप के इंजन को कभी रोकता या दोबारा शुरू नहीं करता। `--pane` पूरी तरह कैसे काम करता है, यह [herdr में](/features/agent#in-herdr) बताया गया है।

## सीमाएँ

- **पहला turn ख़त्म होने से पहले।** Claude Code बातचीत की फ़ाइल आपके पहले prompt के बाद लिखता है, और जो बातचीत मौजूद ही नहीं, उसे जारी नहीं किया जा सकता। इससे पहले दोबारा शुरू हो, तो session वापस नहीं आता। अकाउंट का label या sidebar का नाम पहले से मौजूद रहता है।
- **`/clear` के ठीक बाद।** नए session की अभी कोई बातचीत फ़ाइल नहीं होती, इसलिए अगला turn ख़त्म होने तक पहले वाली वापस लाने की कमांड बनी रहती है। बीच में दोबारा शुरू होने पर `/clear` से पहले वाली बातचीत खुलती है।
- **`claude -w` sessions।** Claude Code बातचीत को worktree के तहत रखता है, और वापस लाने की कमांड session के फ़ोल्डर में चलती है, इसलिए हो सकता है `--resume` उसे न ढूँढ़ पाए। `--worktree` flag साथ नहीं जाता।
- **ऐसा pane जिसमें Claude Code पहले बाहर निकल चुका है (herdr)।** हो सकता है herdr वह नाम छोड़ दे जो ऐसे pane में नया session शुरू होने पर भेजा जाता है। पहला turn ख़त्म होने पर नाम दिखने लगता है।
- **`--resume` या `--continue` से खोला गया session (herdr)।** ccam कमांड शुरू में भेज देता है, पर हो सकता है herdr ने तब तक Claude Code को पहचाना न हो और उसे ठुकरा दे। पहले turn के अंत में वह फिर भेजी जाती है। उससे पहले दोबारा शुरू होने पर pane वापस नहीं आता।
- **पुराना herdr।** 0.9.2 से पहले herdr वापस लाने की कमांड को अनदेखा करता है।
- **Herdr ऐप के टर्मिनलों को token देने से पहले बना टर्मिनल।** ऐसे टर्मिनल को label मिलता है, पर ccam उसके लिए वापस लाने के रिकॉर्ड पर साइन नहीं कर सकता। नया टर्मिनल खोलें।
- **वापस लाने के रिकॉर्ड का कोई और भेजने वाला (Herdr ऐप)।** अगर Claude Code या कोई और प्रोग्राम उसी session के लिए अपना वापस लाने का रिकॉर्ड भेजने लगे, तो सबसे आख़िरी रिकॉर्ड टिकता है। ccam हर turn के बाद एक भेजता है, इसलिए आम तौर पर ccam का ही रहता है।

ये बातें herdr 0.9.5 और herdr-core 0.1.23 के दस्तावेज़ और source पर आधारित हैं। हो सकता है दोनों में से कोई रिपोर्ट लेने का तरीक़ा बदल दे।

## समस्याएँ और समाधान

### हर session की शुरुआत और हर turn के अंत में hook की त्रुटि आती है

plugin आपके ccam से नया है, जो अभी `ccam hook herdr` को नहीं जानता (`ccam hook --help` दिखाता है कि आपके ccam में कौन-से hooks हैं)। `ccam update` चलाएँ।

### sidebar में अब भी `claude` दिखता है (herdr)

जाँचें कि pane में `echo $HERDR_ENV`, `1` प्रिंट करता है, कि session `ccam <name>` से शुरू हुआ था (सादा `claude` ccam का नहीं है), और कि अकाउंट plugin लोड करता है: `ccam ext` उसे दिखाता है। जिस pane में Claude Code पहले बाहर निकल चुका है, उसमें नाम पहला turn ख़त्म होने पर आता है ([सीमाएँ](#limits))।

### टर्मिनल में `ccam.account` label नहीं है (Herdr ऐप)

जाँचें कि `echo $HC_TERMINAL_ID` कोई पता प्रिंट करता है, कि session `ccam <name>` से शुरू हुआ था, + मेन्यू के Claude टैब से नहीं, और कि अकाउंट plugin लोड करता है (`ccam ext`)। label के लिए `herdr-core` या `hc` उस `PATH` में होना चाहिए जो Claude Code को दिखता है। ऐप के किसी टर्मिनल से ssh करके पहुँचे shell में `HC_TERMINAL_ID` होता है, पर हो सकता है ये दोनों न हों, और तब ccam कुछ नहीं करता।

### दोबारा शुरू होने के बाद pane ग़लत अकाउंट से खुला, या खुला ही नहीं (herdr)

बातचीत का कोई turn अभी पूरा नहीं हुआ था, या herdr 0.9.2 से पुराना है, या herdr के config में `resume_agents_on_restore = false` है ([ऊपर](#check-that-it-works)), या herdr के अपने Claude Code integration ने ऐसा pane खोला जिसकी जानकारी ccam ने अभी नहीं दी थी ([ऊपर](#leave-out-herdr-s-claude-code-integration))। हाथ से जारी रखने के लिए pane के फ़ोल्डर में `ccam c2 --resume` चलाएँ।

### दोबारा शुरू होने के बाद टर्मिनल ख़ाली shell है, या ग़ायब है (Herdr ऐप)

ख़ाली shell का मतलब है कि बातचीत का कोई turn अभी पूरा नहीं हुआ था, या टर्मिनल तब बना था जब ऐप टर्मिनलों को token नहीं देता था, या session ccam ने शुरू नहीं किया था। जो टर्मिनल ग़ायब है, वह रखा नहीं गया था: अगली बार `hc keep $HC_TERMINAL_ID` चलाएँ ([ऊपर](#get-the-conversation-back-after-a-restart))। हाथ से जारी रखने के लिए फ़ोल्डर में `ccam c2 --resume` चलाएँ।

### वापस लाए गए session में कोई flag नहीं है

कमांड में वे flags होते हैं जिनके साथ Claude Code process शुरू हुआ था। बाद में आपने जो flag सेट किया, जैसे `/add-dir` से, वह उनमें नहीं है। वापस लाने की कमांड की सीमाएँ तोड़ने वाली कमांड ([वापस लाने पर क्या लौटता है](#what-a-restore-brings-back) देखें) में सिर्फ़ mode और effort रहते हैं।

### `--pane needs herdr or the Herdr app`

जब `ccam agent --pane` herdr या Herdr ऐप के अंदर के किसी Claude Code session से नहीं चलता, तो वह exit code 2 के साथ और यही संदेश देकर बाहर निकलता है। session को किसी pane या टर्मिनल में शुरू करें। Herdr ऐप में `herdr-core` या `hc` का भी `PATH` में होना ज़रूरी है।

### एक सहायक टर्मिनल खुला रह गया (Herdr ऐप)

जो agent विफल हुआ या जिसे आपने रोका, उसका टर्मिनल ccam रहने देता है, ताकि आप वजह देख सकें। उसे `hc read t5k` से पढ़ें, और काम हो जाने पर `hc rm t5k` से हटा दें। जवाब मिलने के बाद, या जब agent उपयोग सीमा पर दूसरे अकाउंट से आगे बढ़ता है, तब ccam टर्मिनल ख़ुद हटा देता है।

### ccam टर्मिनल में agent शुरू नहीं कर पाया (Herdr ऐप)

ccam तीन में से एक बात कहता है:

- `herdr-core could not start the agent in a Herdr terminal (…)` या `the Herdr terminal did not start ccam`। किसी टर्मिनल में कुछ नहीं चला। ccam ने जो टर्मिनल खोला था उसे हटा देता है और उसकी जगह काम को background में चलाता है, जैसा `--pane` के बिना `ccam agent` करता है।
- `the agent's ccam in Herdr terminal t5k failed; see it with: hc read t5k`। ccam टर्मिनल में शुरू हुआ, पर Claude Code चलने से पहले ही विफल हो गया, जैसे `claude` नहीं मिला। ccam `1` के साथ बाहर निकलता है और टर्मिनल को रहने देता है, जो त्रुटि दिखाता है।
- `herdr-core did not see the agent's Claude Code start in Herdr terminal t5k, so ccam stopped it`। ccam `1` के साथ बाहर निकलता है और टर्मिनल को आपके पढ़ने के लिए रहने देता है।

## ccam क्या करता है

`ccam hook herdr` session की शुरुआत में और हर turn के अंत में चलता है। जिस session के सामने कोई नहीं बैठा (`claude -p`, background sessions), `ccam agent` के workers, subagent के turn, और ccam के शुरू न किए गए session के लिए यह रुक जाता है।

- **herdr में** यह नाम के लिए `herdr pane report-metadata … --display-agent "claude · c2"` चलाता है, और, जब बातचीत की फ़ाइल मौजूद हो और अकाउंट की हो, तब वापस लाने की कमांड के लिए `herdr pane report-agent-session … -- ccam run c2 --resume <id> …` चलाता है।
- **Herdr ऐप में** यह `hc label <terminal> ccam.account=c2` चलाता है, और उसी कमांड का वापस लाने का रिकॉर्ड Claude Code के टर्मिनल पर लिखता है। रिकॉर्ड पर टर्मिनल के अपने token से साइन किया जाता है, इसलिए ऐप उसे सिर्फ़ उसी टर्मिनल के अंदर के प्रोग्राम से लेता है।

`herdr` या `hc` की हर कॉल को 2 सेकंड मिलते हैं, हर विफलता अनदेखी की जाती है, और hook कभी कुछ प्रिंट नहीं करता, इसलिए प्रोग्राम का न होना या धीमा होना कभी hook की त्रुटि बनकर नहीं दिखता। यह सिर्फ़ नाम, label और वापस लाने की कमांड तय करता है। Claude Code के लिए ऐप जो स्थिति दिखाता है (working, idle, blocked), वह ऐप की अपनी ही रहती है: ccam उसे कभी रिपोर्ट नहीं करता। जब Claude Code बाहर निकलता है, तो दोनों वापस लाने की कमांड भूल जाते हैं। उसे हर turn में दोबारा भेजना बेनुकसान है, और इसी से ठुकराई गई रिपोर्ट को एक और मौक़ा मिलता है।

## संबंधित

- [अकाउंट स्विच करना](/features/launch)
- [दूसरे अकाउंट्स पर subagents: herdr में](/features/agent#in-herdr)
- [स्क्रिप्ट के लिए अकाउंट चुनना](/features/pick)
- [सीमा पर काम जारी रखना](/features/next)
- [ccam इंस्टॉल करें](/docs/install)
