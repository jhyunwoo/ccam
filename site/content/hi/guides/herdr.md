---
title: "ccam के साथ herdr इस्तेमाल करना"
description: "देखें कि हर herdr pane किस ccam अकाउंट से चल रहा है, और ccam-herdr plugin से herdr दोबारा शुरू होने पर pane की बातचीत उसी अकाउंट से फिर खोलें।"
updated: 2026-12-14
order: 5
translation: machine
sourceHash: "981c7e79e4f9"
---

[herdr](https://github.com/ogulcancelik/herdr) coding agents के लिए एक टर्मिनल multiplexer है। अगर आप कई herdr pane में Claude Code चलाते हैं, हर एक अलग ccam अकाउंट से, तो बिना मदद के दो चीज़ें बिगड़ती हैं। sidebar हर pane को `claude` दिखाता है, इसलिए पता नहीं चलता कि कौन-सा pane किस अकाउंट से चल रहा है। और जब herdr अपने Claude Code integration के इंस्टॉल रहते दोबारा शुरू होता है, तो वह हर pane को सादे `claude --resume <id>` से खोलता है। यह अकाउंट के फ़ोल्डर की जगह `~/.claude` इस्तेमाल करता है, इसलिए बातचीत मिलती नहीं या ग़लत अकाउंट से खुलती है।

`ccam-herdr` plugin दोनों समस्याएँ ठीक करता है। वह herdr को बताता है कि हर pane किस अकाउंट से चल रहा है (sidebar में `claude · work` दिखता है), और वह कमांड भी जो बातचीत को उसी अकाउंट से फिर खोलती है।

## इसे सेट अप करें

आपको herdr 0.9.2 या उसके बाद का वर्ज़न चाहिए, जो किसी प्रोग्राम से भेजी गई वापस लाने की कमांड मान लेता है, और ccam की ऐसी रिलीज़ चाहिए जिसमें `ccam hook herdr` हो (0.20.0 या उसके बाद का वर्ज़न)। ccam का नवीनतम वर्ज़न पाने के लिए `ccam update` चलाएँ, फिर Claude Code के अंदर plugin इंस्टॉल करें:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

plugin `SessionStart` और `Stop` के लिए hooks जोड़ता है, जो `ccam hook herdr` चलाते हैं, इसलिए `ccam` उस `PATH` में होना चाहिए जो Claude Code को दिखता है। इसे एक बार इंस्टॉल करें: जो अकाउंट किसी ग्रुप के ज़रिए एक्सटेंशन साझा करते हैं, जैसे `default` ग्रुप करता है, वे सब इसे लोड करते हैं, और `ccam ext` दिखाता है कि कौन-से अकाउंट ऐसा करते हैं ([Claude Code plugin](/docs/install#claude-code-plugin))। इसके अलावा कुछ नहीं बदलता: इसे चालू करने की कोई सेटिंग नहीं है, और जो session herdr के pane में नहीं है, उस पर इसका असर नहीं पड़ता।

## pane में session शुरू करना

ccam को herdr के pane में हमेशा की तरह चलाएँ:

```sh
ccam work
ccam side --model opus
ccam "$(ccam pick)"
```

`ccam work`, `work` अकाउंट शुरू करता है। `ccam "$(ccam pick)"` सबसे ज़्यादा गुंजाइश वाला अकाउंट शुरू करता है, इसलिए एक के बाद एक खोले गए pane आपके अकाउंट्स में बँट जाते हैं ([स्क्रिप्ट के लिए अकाउंट चुनना](/features/pick))। कुछ ही सेकंड में herdr के sidebar में pane का नाम `claude` से बदलकर `claude · work` हो जाता है, यानी वही टेक्स्ट जो ccam टर्मिनल के शीर्षक में रखता है। Claude Code के बाहर निकलने पर herdr वह नाम हटा देता है।

## वापस लाने पर क्या लौटता है

turn ख़त्म होने के बाद herdr जानता है कि pane को फिर कैसे खोलना है। herdr दोबारा शुरू होता है, तो वह pane के फ़ोल्डर में, यानी उस फ़ोल्डर में जिसकी वह बातचीत है, यह कमांड चलाता है:

```console
ccam run work --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

बातचीत `work` अकाउंट से खुलती है, और session वैसा ही लौट आता है जैसा था:

- **Permission mode और effort।** turn ख़त्म होते समय session जिस mode में था, उसमें Shift+Tab से बदला गया mode भी शामिल है, और उसका effort level। `default` भी लिखा जाता है, ताकि अकाउंट की `permissions.defaultMode` सेटिंग वापस लाए गए session को कोई दूसरा mode न दे दे।
- **शुरू करने के वे flags जो `--resume` वापस नहीं लाता।** session शुरू करते समय आपने जो flags दिए थे, जैसे `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` और tool व system prompt वाले flags। prompt, `--worktree` और बातचीत चुनने वाले flags छोड़ दिए जाते हैं। साझा MCP सर्वरों के लिए कमांड में किसी flag की ज़रूरत नहीं, क्योंकि `ccam run` उन्हें फिर जोड़ देता है।
- **Bypass mode सिर्फ़ तब, जब session उसमें जा सकता था।** यह तब लौटता है जब session `bypassPermissions` mode में शुरू हुआ था (`--dangerously-skip-permissions` या `--permission-mode bypassPermissions`) या `--allow-dangerously-skip-permissions` के साथ। जो session इनके बिना शुरू हुआ था, वह बिना bypass के वापस लाया जाता है, बातचीत की फ़ाइल कुछ भी कहे। ccam यह Claude Code process के अपने शुरू करने के flags से पढ़ता है, hook के input, उसके environment variables या बातचीत की फ़ाइल से नहीं, क्योंकि session में चलने वाली कोई कमांड इन्हें नकली बना सकती है या बदल सकती है।
- **Windows पर कम चीज़ें लौटती हैं।** वहाँ ccam किसी दूसरे process के शुरू करने के flags नहीं पढ़ सकता, इसलिए कमांड में permission mode और effort होते हैं, पर शुरू करने का कोई flag नहीं और bypass कभी नहीं।

ccam कमांड उसी तरह बनाता है जैसे दूसरे अकाउंट पर जाने (hop) के लिए बनाता है (`relay`, `auto_switch`), इसलिए वापस लाना और अकाउंट बदलना, दोनों एक जैसे flags को एक जैसा बरतते हैं। अगर कोई flag वापस लाने की कमांड के लिए herdr की सीमाएँ तोड़ता है (system prompt में `'`, या 64 से ज़्यादा आर्ग्युमेंट), तो कमांड में सिर्फ़ mode और effort रहते हैं।

## सीमाएँ

- **पहला turn ख़त्म होने से पहले।** Claude Code बातचीत की फ़ाइल आपके पहले prompt के बाद लिखता है, और जो बातचीत मौजूद ही नहीं, उसे जारी नहीं किया जा सकता। इससे पहले herdr दोबारा शुरू हो, तो pane वापस नहीं आता। sidebar का नाम पहले से मौजूद रहता है।
- **`/clear` के ठीक बाद।** नए session की अभी कोई बातचीत फ़ाइल नहीं होती, इसलिए अगला turn ख़त्म होने तक herdr `/clear` से पहले वाली बातचीत की कमांड रखे रहता है। बीच में दोबारा शुरू होने पर पुरानी बातचीत खुलती है।
- **ऐसा pane जिसमें Claude Code पहले बाहर निकल चुका है।** हो सकता है herdr वह नाम छोड़ दे जो ऐसे pane में नया session शुरू होने पर भेजा जाता है। पहला turn ख़त्म होने पर नाम दिखने लगता है।
- **`--resume` या `--continue` से खोला गया session।** ccam कमांड शुरू में भेज देता है, पर हो सकता है herdr ने तब तक Claude Code को पहचाना न हो और उसे ठुकरा दे। पहले turn के अंत में वह फिर भेजी जाती है। उससे पहले दोबारा शुरू होने पर pane वापस नहीं आता।
- **`claude -w` sessions।** Claude Code बातचीत को worktree के तहत रखता है, और herdr वापस लाने की कमांड pane के फ़ोल्डर में चलाता है, इसलिए हो सकता है `--resume` उसे न ढूँढ़ पाए। `--worktree` flag साथ नहीं जाता।
- **पुराना herdr।** 0.9.2 से पहले herdr वापस लाने की कमांड को अनदेखा करता है।

ये बातें herdr 0.9.5 के दस्तावेज़ और source पर आधारित हैं। हो सकता है herdr रिपोर्ट लेने का तरीक़ा बदल दे।

## Claude Code के लिए herdr का integration

ccam के साथ `herdr integration install claude` की ज़रूरत नहीं है, और उसे न रखना ही बेहतर है। दोनों pane को फिर खोलेंगे, पहले ccam की कमांड। लेकिन जिस pane की जानकारी ccam ने अभी herdr को नहीं दी, जैसे वह pane जो अभी अपने पहले turn के ख़त्म होने का इंतज़ार कर रहा है, वह herdr के अपने `claude --resume` पर लौट जाएगा, जो `~/.claude` के तहत खुलता है, हो सकता है ग़लत अकाउंट से।

`herdr agent start --kind claude` pane के shell में `claude` टाइप करता है, इसलिए वह ccam से होकर नहीं गुज़रता: उस pane में ccam की ओर से न कोई अकाउंट होता है, न sidebar का नाम, न वापस लाने की कमांड। इसके बजाय एक pane खोलें और उसके shell में `ccam <name>` चलाएँ। किसी pane में काम दूसरे अकाउंट को देने के लिए `ccam agent --pane` इस्तेमाल करें ([नीचे](#agents-on-other-accounts-in-a-pane))।

## pane में दूसरे अकाउंट्स पर agents

herdr के pane में चल रहे Claude Code session से `ccam agent --pane "<task>"` काम को आपके pane के बगल में नए pane में interactive Claude Code के रूप में चलाता है, आपके किसी अकाउंट से, session का अपना अकाउंट भी इसमें शामिल है। sidebar pane का नाम `claude · <account> · agent` रखता है, agent के permission prompts का जवाब आप pane में देते हैं, और जब वह आपका इंतज़ार करता है तो herdr notification दिखाता है। इसके लिए सिर्फ़ herdr और ccam चाहिए, `ccam-herdr` plugin नहीं। ccam इन pane के लिए herdr को कोई वापस लाने की कमांड नहीं देता: herdr दोबारा शुरू होने के बाद `ccam agent --pane --resume <id>` बातचीत को जारी रखता है। यह कैसे काम करता है, यह [herdr में](/features/agent#in-herdr) बताया गया है।

## ccam क्या करता है

`ccam hook herdr` session की शुरुआत में और हर turn के अंत में चलता है:

1. यह जाँचता है कि वह herdr के pane में चल रहा है (`HERDR_ENV=1`, `HERDR_PANE_ID` और `HERDR_BIN_PATH` सेट हैं)। herdr के बाहर वह कुछ भी पढ़ने से पहले रुक जाता है।
2. जिस session के सामने कोई नहीं बैठा (`claude -p`, background sessions), `ccam agent` के workers (`ccam agent --pane` अपने pane का sidebar नाम ख़ुद तय करता है), subagent के turn, और ccam के शुरू न किए गए session के लिए यह रुक जाता है।
3. यह pane का नाम herdr को बताता है: `herdr pane report-metadata … --display-agent "claude · work"`।
4. अगर बातचीत की फ़ाइल मौजूद है और अकाउंट की है, तो यह session के mode, उसके effort और Claude Code process के शुरू करने के flags से वापस लाने की कमांड बनाता है, और उसे herdr को बता देता है: `herdr pane report-agent-session … -- ccam run work --resume <id> …`।

यह herdr से सिर्फ़ `herdr` प्रोग्राम के ज़रिए बात करता है, हर कॉल को 2 सेकंड देता है, हर विफलता अनदेखी करता है, और कभी कुछ प्रिंट नहीं करता, इसलिए herdr का न होना या धीमा होना कभी hook की त्रुटि बनकर नहीं दिखता। यह सिर्फ़ नाम और वापस लाने की कमांड तय करता है। agent की स्थिति के रूप में herdr जो दिखाता है (working, idle, blocked), वह अब भी herdr की अपनी है, स्क्रीन से। जब herdr देखता है कि Claude Code बाहर निकल गया, तो वह दोनों हटा देता है। herdr वही रिपोर्ट दोबारा बिना कुछ बदले ले लेता है, इसलिए हर turn में उसे दोहराना बेनुकसान है, और इसी से ठुकराई गई रिपोर्ट को एक और मौक़ा मिलता है।

## समस्याएँ और समाधान

### हर session की शुरुआत और हर turn के अंत में hook की त्रुटि आती है

plugin आपके ccam से नया है, जो अभी `ccam hook herdr` को नहीं जानता (`ccam hook --help` दिखाता है कि आपके ccam में कौन-से hooks हैं)। `ccam update` चलाएँ।

### sidebar में अब भी `claude` दिखता है

जाँचें कि pane में `echo $HERDR_ENV`, `1` प्रिंट करता है, कि session `ccam <name>` से शुरू हुआ था (सादा `claude` ccam का नहीं है), और कि अकाउंट plugin लोड करता है: `ccam ext` उसे दिखाता है। जिस pane में Claude Code पहले बाहर निकल चुका है, उसमें नाम पहला turn ख़त्म होने पर आता है ([सीमाएँ](#limits))।

### दोबारा शुरू होने के बाद pane ग़लत अकाउंट से खुला, या खुला ही नहीं

बातचीत का कोई turn अभी पूरा नहीं हुआ था, या herdr 0.9.2 से पुराना है, या herdr के अपने Claude Code integration ने ऐसा pane खोला जिसकी जानकारी ccam ने अभी नहीं दी थी ([ऊपर](#the-herdr-integration-for-claude-code))। हाथ से जारी रखने के लिए pane के फ़ोल्डर में `ccam work --resume` चलाएँ।

### वापस लाए गए session में कोई flag नहीं है

कमांड में वे flags होते हैं जिनके साथ Claude Code process शुरू हुआ था। बाद में आपने जो flag सेट किया, जैसे `/add-dir` से, वह उनमें नहीं है। herdr के नियम तोड़ने वाली कमांड ([वापस लाने पर क्या लौटता है](#what-a-restore-brings-back) देखें) में सिर्फ़ mode और effort रहते हैं।

## संबंधित

- [अकाउंट स्विच करना](/features/launch)
- [दूसरे अकाउंट्स पर subagents: herdr में](/features/agent#in-herdr)
- [स्क्रिप्ट के लिए अकाउंट चुनना](/features/pick)
- [सीमा पर काम जारी रखना](/features/next)
- [ccam इंस्टॉल करें](/docs/install)
