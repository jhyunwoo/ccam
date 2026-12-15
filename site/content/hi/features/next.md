---
title: "सीमा पर काम जारी रखना"
description: "अकाउंट की उपयोग सीमा पूरी होने पर ccam next --continue बातचीत दूसरे अकाउंट पर ले जाता है, /ccam:switch उसे आगे सौंपता है और --fallback -p jobs फिर चलाता है।"
updated: 2026-12-15
order: 4
translation: machine
sourceHash: "35e434494015"
---

जब उपयोग सीमा की वजह से Claude Code रुक जाए, तो आप रीसेट का इंतज़ार कर सकते हैं, या अपने किसी दूसरे अकाउंट से तुरंत काम जारी रख सकते हैं। ccam इसके चार तरीक़े देता है:

- `ccam next --continue` इस फ़ोल्डर की आख़िरी बातचीत दूसरे अकाउंट में खोलता है, चाहे दोनों अकाउंट इतिहास साझा करते हों या नहीं ([नीचे देखें](#continue))। सिर्फ़ `ccam next` अगले अकाउंट में नया session खोलता है।
- Claude Code के अंदर, सीमा की वजह से session रुकते ही [ccam plugin](#inside-claude-code) आपको बता देता है, और `/ccam:switch` बातचीत को आगे सौंप देता है।
- [अपने-आप स्विच](/features/auto-switch) चालू होने पर (Linux और macOS), जिस interactive session को Claude Code सीमा पर रोक देता है, उसे ccam ख़ुद दूसरे अकाउंट पर ले जाता है।
- `claude -p` चलाने वाली स्क्रिप्ट के लिए `ccam --fallback` वही कमांड दूसरे अकाउंट से फिर चलाता है ([नीचे देखें](#run-again-at-the-limit))।

## इस्तेमाल कैसे करें

### अगले अकाउंट पर स्विच करना

```sh
ccam next
```

`ccam next` अगले अकाउंट से Claude Code का नया session शुरू करता है। अगला अकाउंट वह है जो नंबर के क्रम में, या `use_priority = true` हो तो [प्राथमिकता](/docs/account-selection#priority) के क्रम में, आपके पिछली बार इस्तेमाल किए अकाउंट के बाद आता है और लॉग इन है। ccam यह स्विच standard error पर `→ <from> → <to>` के रूप में प्रिंट करता है, फिर नए अकाउंट से Claude Code उसी तरह शुरू करता है जैसे `ccam <name>` करता है। `<from>` वह अकाउंट है जिसे आपने पिछली बार इस्तेमाल किया था; `--continue` के साथ यह वह अकाउंट है जिसकी बातचीत है।

**Team और Enterprise सीटें।** अपने-आप होने वाले चुनाव (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, डैशबोर्ड का `n` और, चालू करने के बाद, [`auto_switch`](/features/auto-switch)) एक ही Claude Team या Enterprise संगठन की सीटों के बीच भी स्विच करते हैं, और यह Anthropic की शर्तों का उल्लंघन हो सकता है। इस पर भरोसा करने से पहले [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) पढ़ें और अपने संगठन और Anthropic से पूछ लें।

### सबसे ज़्यादा गुंजाइश वाला अकाउंट चुनना

```sh
ccam next --auto
ccam next --auto --max-usage 80
ccam next --auto --strategy balance
```

`--auto` सभी अकाउंट्स का उपयोग एक साथ पता करता है, जैसे `ccam usage` करता है, और सबसे ज़्यादा गुंजाइश वाला लॉग इन अकाउंट चुनता है; 100% वाले अकाउंट छोड़ दिए जाते हैं ([कैसे](/docs/account-selection#choosing-by-usage))। तब `→` वाली लाइन चुनाव का कारण भी बताती है। अकाउंट्स किस क्रम में देखे जाएँ, यह दो विकल्पों से बदलता है:

- `--max-usage <1-100>`: जिन अकाउंट्स का उपयोग इस मान से कम है, वे पहले आते हैं; बाक़ी तभी आते हैं जब कोई भी अकाउंट इससे नीचे न हो। यह विकल्प न दें, तो `config.toml` का `auto_max_usage` लागू होता है, और वह भी न हो, तो 100।
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom` पहले वे अकाउंट देखता है जिनका 5 घंटे का उपयोग सबसे कम वाले से 3 प्रतिशत अंक के भीतर है, और उनमें से सबसे कम साप्ताहिक उपयोग वाला अकाउंट लेता है; `expiring` वह अकाउंट लेता है जिसकी 5 घंटे की विंडो सबसे पहले रीसेट होती है; `expiring-weekly` वह अकाउंट लेता है जिसका हफ़्ता सबसे पहले रीसेट होता है; और `balance` वह, जिसके पास हर दिन के हिसाब से सबसे ज़्यादा साप्ताहिक कोटा बचा है ([strategies](/docs/account-selection#choosing-by-usage))। यह विकल्प न दें, तो `auto_strategy` लागू होता है, और वह भी न हो, तो `headroom`।

```sh
ccam next --auto --cross-org
ccam next --auto --wait
```

- `--cross-org`: दूसरे संगठन के अकाउंट भी चुने जा सकते हैं। इसके बिना ccam उसी संगठन के भीतर रहता है जिसका अकाउंट आप छोड़ रहे हैं, जब तक `cross_org = true` न हो ([संगठन](/docs/account-selection#staying-in-one-organization))।
- `--wait[=<duration>]`: जब किसी भी अकाउंट में गुंजाइश न हो, तो exit code 75 के साथ बाहर निकलने की जगह ccam तब तक इंतज़ार करता है जब तक उनमें से पहला अकाउंट रीसेट न हो जाए। वह ज़्यादा से ज़्यादा 5 घंटे रुकता है, या उतनी देर जितनी आप दें (`--wait=2h`)। मान `=` के बाद आता है: `--wait 2h` लिखने पर ccam `--wait takes its value after '=': --wait=2h` सुझाकर मना कर देता है ([विवरण](/docs/account-selection#when-no-account-has-room))।

ये चारों विकल्प सिर्फ़ `--auto` के साथ काम करते हैं।

### बातचीत जारी रखना

```sh
ccam next --continue
ccam next -c --auto
ccam next -c --brief
```

`--continue` (`-c`) नए session की जगह इस फ़ोल्डर की आख़िरी बातचीत नए अकाउंट में खोलता है, चाहे दोनों अकाउंट इतिहास साझा करते हों या नहीं। `--auto` के साथ बातचीत सबसे ज़्यादा गुंजाइश वाले अकाउंट पर जाती है। ccam बातचीत कैसे ढूँढता है और उसे कैसे ले जाता है, यह नीचे [`--continue`](#continue) में बताया गया है।

`--brief` सिर्फ़ `--continue` के साथ काम करता है। तब नया अकाउंट पूरी बातचीत resume नहीं करता, बल्कि पिछली बातचीत के उस सारांश से नई बातचीत शुरू करता है जो ccam लिखता है। इसलिए उसे पूरी बातचीत दोबारा नहीं पढ़नी पड़ती ([`--brief`](#brief))।

### Claude Code को विकल्प देना

```sh
ccam next -c --auto --dsp
ccam next -c --auto -- --model opus
```

`--dsp` Claude Code को `--dangerously-skip-permissions` के साथ शुरू करता है, मानो आपने वह विकल्प `--` के बाद दिया हो। `ccam <name>` नाम के बाद का सब कुछ आगे भेज देता है, पर `ccam next` अपने आर्ग्युमेंट ख़ुद पढ़ता है। इसलिए Claude Code के बाक़ी विकल्प, जैसे `--model`, `--` के बाद आते हैं, और ccam उन्हें बिना बदले `claude` को दे देता है; `--continue` के साथ `--resume` वाले आर्ग्युमेंट उनसे पहले आते हैं। `--` न लगाने पर ccam `ccam: unknown flag: --model` कहकर रुक जाता है।

### चुनाव पहले से देखना

```sh
ccam --dry-run next --auto
```

`--dry-run` के साथ ccam `→ <from> → <to>` और वह कमांड लाइन प्रिंट करता है जो वह चलाता। यह न Claude Code शुरू करता है, न लॉन्च दर्ज करता है, इसलिए बारी आगे नहीं बढ़ती। साथ में `--continue` भी हो, तो यह भी बताता है कि कौन-सी बातचीत जारी रखी जाती:

```console
$ ccam --dry-run next --auto --continue
→ personal → work (12% of its 5 hours used, the least)
  continuing "Fix the flaky tests" (about 182k tokens); work does not share personal's history, so Claude Code copies it into work
CLAUDE_CONFIG_DIR=/home/you/.local/share/ccam/profiles/work CCAM_PROFILE=work /usr/local/bin/claude --resume /home/you/.local/share/ccam/profiles/personal/projects/-home-you-code-app/4f1c….jsonl --fork-session
```

## यह कैसे काम करता है

ccam से होने वाला हर लॉन्च अपना समय `~/.local/state/ccam/last-used/<name>` में लिखता है, और `ccam next` इन्हीं फ़ाइलों से जानता है कि आपने पिछली बार कौन-सा अकाउंट इस्तेमाल किया था।

1. ccam उन अकाउंट्स की सूची बनाता है जिनका लॉगिन काम करता है: `.credentials.json` में, या macOS पर कीचेन में, रखा ऐसा Claude लॉगिन जो न पूरी तरह एक्सपायर हुआ हो, न Claude Code ने हटाया हो। API key इस्तेमाल करने वाले अकाउंट्स पर प्लान की कोई सीमा नहीं होती, इसलिए वे कभी नहीं चुने जाते।
2. `--auto` के बिना ccam बारी-बारी से चुनता है: पिछली बार इस्तेमाल हुए अकाउंट के बाद से शुरू करके नंबर के क्रम में अगला लॉग इन अकाउंट लेता है; `use_priority = true` के साथ प्राथमिकता के क्रम में, फिर नंबर के क्रम में। `--continue` के साथ वह उस अकाउंट से शुरू करता है जिसमें बातचीत है, और उसी के संगठन में रहता है, जब तक `cross_org = true` न हो।
3. `--auto` के साथ ccam सभी अकाउंट्स का उपयोग एक साथ पता करता है, जैसे `ccam usage` करता है, और सबसे ज़्यादा गुंजाइश वाला अकाउंट लेता है; `use_priority = true` के साथ सिर्फ़ वे अकाउंट देखे जाते हैं जिनका प्राथमिकता नंबर सबसे छोटा है और जिनमें अब भी गुंजाइश है। वह 100% वाले अकाउंट, दूसरे संगठन के अकाउंट (जब तक `--cross-org` न हो) और उसी Claude अकाउंट में लॉग इन फ़ोल्डर छोड़ देता है।
4. इसके बाद ccam चुने गए अकाउंट को ठीक वैसे ही शुरू करता है जैसे `ccam <name>` करता: अकाउंट के लिंक जाँचता है, MCP साझा करने की सेटिंग लागू करता है, session दर्ज करता है और ख़ुद को Claude Code से बदल देता है ([अकाउंट स्विच करना](/features/launch))।

[ccam अकाउंट कैसे चुनता है](/docs/account-selection) दोनों नियम क़दम-दर-क़दम समझाता है। वहीं इन्हें बदलने वाली सेटिंग्स (`auto_max_usage`, `auto_strategy`, `cross_org`, `use_priority`) भी हैं, और यह भी कि जब किसी भी अकाउंट में गुंजाइश न हो, तो क्या होता है: ccam exit code 75 के साथ बाहर निकलता है, या `--wait` के साथ पहले रीसेट का इंतज़ार करता है।

### --continue

1. ccam हर अकाउंट में इस फ़ोल्डर की आख़िरी बातचीत ढूँढता है: `projects/<folder>/` की `<session>.jsonl` फ़ाइलों में से वह, जिसमें सबसे नया prompt या जवाब हो। यहाँ फ़ोल्डर का नाम working directory से उसी तरह बनता है जैसे Claude Code बनाता है: links resolve किए जाते हैं, और अक्षर या अंक के अलावा हर कैरेक्टर `-` में बदल जाता है। ccam उन sessions को छोड़ देता है जिनमें कोई prompt या जवाब नहीं है, जैसे ऐसा session जिसने सिर्फ़ `/mcp`, `/usage` या `/status` चलाया हो, या कोई ख़ाली फ़ाइल। अगर किसी session ने नोट छोड़ा है (उपयोग सीमा पर या `/ccam:switch` से, नीचे देखें) और उसके 2 मिनट से ज़्यादा बाद किसी भी बातचीत में कोई prompt या जवाब नहीं है, तो ccam ठीक वही session लेता है; Claude Code `/exit` पर जो पंक्तियाँ लिखता है, वे गिनी नहीं जातीं।
2. बातचीत जिस अकाउंट की है, आप उसी से स्विच करते हैं, और नया अकाउंट ऊपर बताए तरीक़े से चुना जाता है: उसी संगठन के भीतर, जब तक `cross_org = true` (या `--auto` के साथ `--cross-org`) न हो। अगर कई अकाउंट वह इतिहास साझा करते हैं, तो बातचीत उस अकाउंट की मानी जाती है जिसकी `.claude.json` बताती है कि उसने यह बातचीत आख़िरी बार चलाई (`lastSessionId`); नहीं तो उस अकाउंट की जो आख़िरी बार इस्तेमाल हुआ।
3. अगर नया अकाउंट वह इतिहास साझा करता है (वही ग्रुप फ़ोल्डर), तो ccam `claude --resume <session id>` शुरू करता है, यानी ठीक वही बातचीत (`--continue` फ़ोल्डर की सबसे नई बातचीत खोल देता, चाहे वह कोई भी हो)।
4. नहीं तो ccam `claude --resume <the conversation's file> --fork-session` शुरू करता है: Claude Code पूरी बातचीत को नए session ID के साथ नए अकाउंट के अपने इतिहास में कॉपी करता है, और मूल बातचीत जैसी थी वैसी रहती है। इसके बाद नए अकाउंट का `--continue` उसे ढूँढ लेता है।
5. जब तक आप `--` के बाद `--agent` न दें, ccam वह agent भी साथ ले जाता है जिसके रूप में बातचीत चल रही है। यह फ़ोल्डर की `.claude/settings.local.json` या `.claude/settings.json` की, या अकाउंट की `settings.json` की `agent` सेटिंग से तय होता है; वह न हो, तो उस agent से जिसका नाम बातचीत की आख़िरी `agent-setting` पंक्ति में है। बातचीत कॉपी करते समय (चरण 4) Claude Code agent को वापस नहीं लाता; तब वह डिफ़ॉल्ट agent की तरह, सभी टूल्स के साथ, आगे बढ़ता। अगर नया अकाउंट पुराने अकाउंट के agents, plugins और सेटिंग्स साझा नहीं करता (यानी ग्रुप के ज़रिए वही `agents` और `plugins` फ़ोल्डर और वही `settings.json`), तो ccam स्विच वाली लाइन के बाद एक और लाइन जोड़ता है: `work does not share personal's agents, plugins and settings, so it may not have agent "reviewer" or may define it differently: the conversation may go on without that agent's tool limits`।

ccam बताता है कि बातचीत कितनी बड़ी है, क्योंकि नया अकाउंट अपने पहले जवाब के साथ उसे पूरा दोबारा पढ़ता है। prompt caches कभी संगठनों के बीच साझा नहीं होते, और हर व्यक्तिगत प्लान अपने-आप में एक अलग संगठन है। इसलिए जब दोनों अकाउंट अलग-अलग संगठनों के हों, तो ccam `prompt caches are not shared between organizations, so the first reply reads it all again` जोड़ता है। अगर पुराना अकाउंट ऐसे MCP सर्वरों में साइन इन है जिनमें नया अकाउंट नहीं है, तो ccam उनके नाम बताता है: `work is not signed in to MCP servers that personal is signed in to: linear (sign in with /mcp there; sign-ins are not shared)`। ग्रुप में `history` साझा करने से कॉपी की ज़रूरत नहीं पड़ती और बातचीत एक ही रहती है; साथ में वे checkpoints भी साझा होते हैं जिनसे `/rewind` कोड वापस लाता है (`file-history/`)।

### --brief

`--continue` पूरी बातचीत resume करता है, और नया अकाउंट अपने पहले जवाब के साथ उसे पूरा दोबारा पढ़ता है। `ccam next --continue --brief` इसकी जगह पुरानी बातचीत के सारांश से नई बातचीत शुरू करता है। यह सारांश ccam किसी मॉडल से पूछे बिना ख़ुद लिखता है:

```console
$ ccam next --auto --continue --brief
→ personal → work (12% of its 5 hours used, the least)
  starting a new conversation with ccam's summary of "Fix the flaky tests" instead of resuming it (about 182k tokens)
  summary (6k characters): /home/you/.local/state/ccam/brief/4f1c….md
```

सारांश में ये चीज़ें इसी क्रम में होती हैं, और सिर्फ़ तब जब उनके बारे में कुछ कहने को हो:

1. बातचीत का शीर्षक;
2. उसके transcript का पाथ, ताकि किसी ब्योरे की ज़रूरत पड़ने पर Claude उसमें खोज सके;
3. आपका पहला अनुरोध, अगर कुल अनुरोध चार से ज़्यादा थे;
4. वह सारांश जो Claude Code ने बातचीत को पिछली बार compact करते समय लिखा था;
5. आपके आख़िरी चार अनुरोध, जिनमें `!` कमांड और slash commands वैसे ही रहते हैं जैसे आपने टाइप किए थे;
6. Claude का आख़िरी जवाब;
7. todo सूची;
8. वे 10 फ़ाइलें जिन्हें Claude ने सबसे आख़िर में बदला;
9. फ़ोल्डर का `git status --short --branch`, 800 कैरेक्टर तक।

todo सूची में ज़्यादा से ज़्यादा 10 आइटम रहते हैं: पहले पूरे हो चुके आइटम हटते हैं, फिर वे चरण जो सबसे बाद में आने हैं, ताकि मौजूदा चरण और उसके ठीक बाद वाले चरण बने रहें। लंबे हिस्से बीच से काटे जाते हैं, और पूरा सारांश 16,000 कैरेक्टर से छोटा रहता है।

ccam इसे `~/.local/state/ccam/brief/<session>.md` में सेव करता है, जिसे सिर्फ़ आप पढ़ सकते हैं, और अगला `--brief` 7 दिन से पुराने सारांश हटा देता है। Claude Code एक prompt के साथ शुरू होता है और उसमें बताई गई फ़ाइल जोड़ लेता है: `Read @"<the summary>", the summary ccam wrote of my earlier Claude Code conversation, which is not loaded here. Then reply with one or two sentences on where the work stands, and wait for my next message.` `--` के बाद दिया गया आपका prompt आख़िरी वाक्य की जगह ले लेता है (`Then: <your prompt>`), और `--` के बाद के आपके दूसरे विकल्प उसके बाद आते हैं।

Claude Code किसी mention को `"` पर ख़त्म मान लेता है और `#` पर काट देता है। इसलिए अगर सारांश के पाथ में इनमें से कोई चिह्न हो, तो ccam working directory के हिसाब से उसका relative पाथ mention करता है। अगर उस पाथ में भी ऐसा चिह्न हो, तो ccam prompt में सिर्फ़ फ़ाइल का नाम लिखता है, और Claude उसे अपने Read टूल से पढ़ता है। यह टूल पहले अनुमति माँगता है, क्योंकि फ़ाइल working directories से बाहर है (Manual mode में चल रहे `-p` run में Claude Code फ़ाइल पढ़ने से मना कर देता है, और Claude सारांश के बिना आगे बढ़ता है)।

`ccam --dry-run next --continue --brief` सारांश प्रिंट करता है और कुछ सेव नहीं करता। पुरानी बातचीत जैसी थी वैसी रहती है, और नई बातचीत को सिर्फ़ उतना पता होता है जितना सारांश में है। इसलिए `--brief` तब इस्तेमाल करें जब आगे का काम ज़्यादा अहम हो, और यहाँ तक पहुँचने का हर ब्योरा उतना ज़रूरी न हो। `--continue` के बिना ccam `--brief works with --continue` कहकर रुक जाता है। अगर ccam बातचीत पढ़ नहीं पाता या उसमें सारांश लायक़ कुछ नहीं मिलता, तो वह रुक जाता है और बताता है कि `--brief` के बिना `ccam next --continue` पूरी बातचीत resume करता है। [relay](#relay) और [`auto_switch`](#auto-switch) हमेशा पूरी बातचीत resume करते हैं। Claude Code का अपना `--brief` विकल्प, उसके दूसरे विकल्पों की तरह, `--` के बाद आता है।

## Claude Code के अंदर

[ccam plugin](/docs/install#claude-code-plugin) दो hooks जोड़ता है (इनके लिए Claude Code 2.1.78 या उसके बाद का वर्ज़न चाहिए):

- जब कोई turn उपयोग सीमा पर रुकता है, तो पहला hook बातचीत को नोट कर लेता है, और जिन टर्मिनलों में desktop notification की सुविधा है (iTerm2, WezTerm, Windows Terminal, kitty, Ghostty), उनमें notification दिखाता है: ``ccam: work hit its 5-hour limit (resets 3:45pm). `ccam next --continue` continues the conversation on another account.``

  Claude Code जिन संदेशों को उपयोग सीमा मानता है, यह hook उन सबको पहचानता है: 5 घंटे की, साप्ताहिक, सामान्य और मॉडल वाली सीमाएँ (`You've hit your session limit`, `You've hit your limit`, और किसी मॉडल के हिस्से के लिए `You've reached your …`), usage credits और ख़र्च की सीमाएँ, और ऐसा संगठन जिसने अकाउंट रोक दिया हो।

  जब Claude Code मना हुई request बातचीत में लिख देता है, तो hook भरी हुई विंडो को उसके रीसेट तक दर्ज भी कर लेता है ([सीमा का रिकॉर्ड](/features/usage#the-limit-record))। संगठन की लगाई रोक इसका अपवाद है, क्योंकि उसके admins उसे कभी भी हटा सकते हैं। सर्वर का थोड़ी देर का throttle या किसी API key की rate limit उपयोग सीमा नहीं है, इसलिए hook उन्हें अनदेखा करता है। बिना निगरानी वाले sessions (`-p` runs और background sessions) को भी वह अनदेखा करता है। अगर कोई subagent या workflow agent उपयोग सीमा पर रुकता है, तो hook इसे उसके session का रुकना मानता है, तब भी जब मुख्य बातचीत बस उसका इंतज़ार कर रही हो: Claude Code मना हुई request को session के `subagents` फ़ोल्डर में उस agent की अपनी फ़ाइल में लिखता है, और hook उसे वहीं से पढ़ता है। जब कई agents एक साथ रुकते हैं, तो session को एक ही नोट और एक ही notification मिलता है।

  Claude Code 2.1.234 और उसके बाद के वर्ज़न session में इंतज़ार भी करते हैं, और 5 घंटे वाला रीसेट होते ही अपने-आप काम जारी रखते हैं; notification आपको इसकी जगह स्विच करने का विकल्प देता है। [`auto_switch`](/features/auto-switch) चालू हो (Linux और macOS), तो किसी दूसरे अकाउंट में गुंजाइश होने पर ccam आपके लिए स्विच कर देता है। जब कोई दूसरा अकाउंट काम नहीं सँभाल सकता, क्योंकि उसी Team या Enterprise संगठन का कोई दूसरा अकाउंट नहीं है, या कोई दूसरा व्यक्तिगत प्लान नहीं है (`cross_org` चालू हो, तो कोई भी दूसरा Claude अकाउंट सँभाल सकता है), तो notification के आख़िर में इसकी जगह `You have no other personal plans, so ccam cannot move this conversation.` या `You have no other accounts in Acme, so ccam cannot move this conversation.` आता है।
- `/ccam:switch [account]` बातचीत को नोट करता है और कोई request भेजे जाने से पहले ही turn ख़त्म कर देता है। फिर `/exit` टाइप करें और `ccam next --continue` चलाएँ, ताकि बातचीत आपके बताए अकाउंट पर (या अगले अकाउंट पर) जारी रहे। जिस session में अभी कोई बातचीत नहीं है, उसमें यह बताता है कि जारी रखने को कुछ नहीं है। यह कमांड सिर्फ़ तब चलती है जब आप ख़ुद इसे टाइप करें: plugin 0.3.2 से Claude `/ccam:switch` नहीं चला सकता, और Claude की शेड्यूल की हुई job (CronCreate, ScheduleWakeup या `.claude/scheduled_tasks.json`) इसे Claude को सादे टेक्स्ट के रूप में देती है।

  अगर आपका बताया अकाउंट बातचीत के संगठन से बाहर है (किसी दूसरे Team या Enterprise संगठन की सीट, सीट की जगह व्यक्तिगत प्लान या इसका उल्टा, या किसी भी तरफ़ API key वाला अकाउंट), तो `cross_org` चाहे जो कहे, `ccam next --continue` पहले पूछता है: `ccam: /ccam:switch named home, a personal plan, but this conversation is on work, a Claude Team seat in Acme. Move it to home? [y/N]`। जब आप कोई नाम नहीं देते, तो `cross_org = true` होने पर ccam ख़ुद भी किसी दूसरे संगठन का अकाउंट चुन सकता है; ऐसे अकाउंट पर ले जाने से पहले भी वह यही पूछता है: `ccam: the account picked for /ccam:switch is home, a personal plan, …`। बातचीत सिर्फ़ `y` या `yes` पर जाती है; Linux और macOS पर सवाल आने से पहले दबाई गई कुंजियाँ ccam पहले ही हटा देता है। कोई दूसरा जवाब हो, या पूछने के लिए टर्मिनल ही न हो, तो बातचीत और नोट वहीं रहते हैं जहाँ हैं: ``the conversation stays on work, a Claude Team seat in Acme: it moves to home, a personal plan, only when you answer yes on a terminal. `ccam next --continue` asks again, and `ccam work --resume <session id>` continues it as work`` (अगर अकाउंट ccam ने चुना था, तो `ccam next --continue` फिर से चुनता है)। अपने-आप होने वाले चुनावों की तरह, जिस अकाउंट का संगठन ccam नहीं पहचान पाता, उसे हर संगठन से मेल खाता माना जाता है।

हर session का नोट अलग फ़ाइल `~/.local/state/ccam/handoff/<account>/<session>.json` में रहता है, ताकि एक अकाउंट के दो sessions कभी एक-दूसरे का नोट न मिटाएँ। ccam नोट को 12 घंटे तक रखता है और अगला session शुरू होते समय उसे एक ही बार इस्तेमाल करता है; अगर लॉन्च विफल हो जाए, तो नोट अगली कोशिश के लिए बचा रहता है। नोट उसी फ़ोल्डर का होता है जिसमें session शुरू हुआ था, भले ही Claude Code के shell में बाद में `cd` किया गया हो। `ccam rename` उसमें लिखे नाम अपडेट करता है; अगर नोट में लिखा अकाउंट इस बीच हटाया जा चुका है, तो ccam यह बताता है और हमेशा की तरह अकाउंट चुनता है।

### Relay

`config.toml` में सबसे ऊपर `relay = true` हो, तो ccam ख़ुद को Claude Code से बदलने की जगह interactive sessions के साथ-साथ चलता रहता है, और `/ccam:switch` के बाद उस session की बातचीत अपने-आप जारी रखता है (किसी दूसरे session के छोड़े नोट पर यह कुछ नहीं करता): hook Claude Code को बंद करता है, और ccam उस session के नोट के साथ `ccam next --continue` चलाता है। अगर किसी अकाउंट का नाम नहीं दिया गया, तो ccam बातचीत के मॉडल को ध्यान में रखकर सबसे ज़्यादा गुंजाइश वाला अकाउंट लेता है। अगर `cross_org = true` है और इस वजह से चुना गया अकाउंट किसी दूसरे संगठन का निकलता है, तो बातचीत वहाँ ले जाने से पहले ccam ऊपर वाला सवाल पूछता है। Windows पर hook Claude Code को बंद नहीं कर सकता: `/exit` टाइप करें, तो ccam बातचीत जारी रखेगा। बातचीत के संगठन से बाहर के अकाउंट के लिए भी hook Claude Code को बंद नहीं करता, बल्कि `ccam: type /exit; ccam then asks whether to continue this conversation on home, a personal plan (work is a Claude Team seat in Acme).` दिखाता है, और आपके `/exit` टाइप करने के बाद ccam ऊपर वाला सवाल पूछता है। इसके लिए हर session के साथ एक ccam process इंतज़ार में रहता है, इसीलिए यह सुविधा डिफ़ॉल्ट रूप से बंद है।

relay से आगे बढ़ा session वे चीज़ें बनाए रखता है जो बातचीत resume करने से वापस नहीं आतीं: `--add-dir`, `--mcp-config`, टूल की सूचियाँ, `--settings`, `--plugin-dir` और system prompt वाले विकल्प, बातचीत का permission mode, session का effort level, और वह agent जिसके रूप में बातचीत चल रही है ([`--continue`](#continue) देखें)। `--model` और `--name` को Claude Code ख़ुद बातचीत से वापस ले आता है। बाक़ी सब (`--worktree`, `--debug`, `--remote-control`, और ऐसे विकल्प जिन्हें ccam नहीं जानता) ccam `ccam: not carried over: …` में गिना देता है। स्विच के दौरान ccam साझा इतिहास वाला सवाल कभी नहीं पूछता, और उस बीच आपने जो टाइप किया, उसे छोड़ देता है; स्विच में इकलौता सवाल वही है जो दूसरे संगठन के अकाउंट पर जाने से पहले आता है।

relay बातचीत तभी जारी रखता है जब Claude Code उसी तरह बंद हुआ हो जैसे `/ccam:switch` ने कहा था। अगर आपने पहले ही `/exit` टाइप कर दिया, Claude Code के बंद होते समय Ctrl+C दबाया, ccam को hangup या कोई दूसरा signal मिला, या टर्मिनल ही बंद हो गया, तो relay बातचीत जारी नहीं रखता। तब नोट बना रहता है, और `ccam next --continue` उसे बाद में जारी रखता है। ccam के किसी पुराने वर्ज़न के relay में शुरू हुए session को, या बिना निगरानी वाले session (`-p` runs और background sessions) को hook बंद नहीं करता; उसे इसकी जगह `/exit` वाला संदेश मिलता है। `claude remote-control` बिना relay के चलता है।

### `auto_switch`

अगर `config.toml` में सबसे ऊपर `auto_switch = true` है (Linux और macOS) और Claude Code किसी interactive session को उपयोग सीमा पर रोकता है, तो उसी तरह के किसी दूसरे अकाउंट में गुंजाइश होने पर ccam ख़ुद session को उस अकाउंट पर ले जाता है: plugin का hook Claude Code को बंद करता है, और ccam बातचीत वहाँ उसी तरह जारी रखता है जैसे `/ccam:switch` के बाद [relay](#relay) रखता है। यह सुविधा प्रायोगिक है और डिफ़ॉल्ट रूप से बंद रहती है। इसे चालू करना [आपके प्लान की शर्तों](/features/auto-switch#anthropic-s-terms) का उल्लंघन हो सकता है। इसे कैसे चालू करें, यह session को कब दूसरे अकाउंट पर ले जाता है, ऐसे स्विच की क्या क़ीमत है, यह क्या कभी नहीं करता और Anthropic की शर्तें क्या कहती हैं, यह सब [अकाउंट का अपने-आप स्विच होना](/features/auto-switch) में है।

## सीमा पर फिर से चलाना

`ccam next` रुक चुके interactive session के लिए है। non-interactive run, जैसे किसी स्क्रिप्ट या शेड्यूल की गई job में चल रहा `claude -p`, आपका इंतज़ार नहीं कर सकता। इसलिए अकाउंट के नाम से पहले `--fallback` देने पर ccam उसके लिए ख़ुद स्विच कर देता है:

```sh
ccam --fallback work -p "fix the failing tests" --output-format json
ccam --fallback -p "summarise" < notes.txt
ccam run --fallback work -p "review the diff"
```

अकाउंट का नाम न हो, जैसे दूसरी लाइन में, तो पहली कोशिश फ़ोल्डर के अकाउंट या डिफ़ॉल्ट अकाउंट से चलती है। `ccam run --fallback work`, `ccam --fallback work` का पूरा रूप है।

```console
$ ccam --fallback personal -p "summarise" < notes.txt
ccam: personal reached its usage limit; running the command again as work
Summary: …
```

1. `--fallback` सिर्फ़ `-p` या `--print` के साथ काम करता है; नहीं तो ccam रुक जाता है और `ccam next --auto --continue` चलाने को कहता है।
2. ccam pipe से आया standard input (10 MiB तक) एक ही बार पढ़ता है और हर कोशिश को देता है। Claude Code की तरह ccam भी input शुरू होने के लिए ज़्यादा से ज़्यादा 3 सेकंड रुकता है (`--input-format stream-json` के साथ नहीं); अगर pipe खुला रहे पर कुछ न भेजे, तो run को कोई input नहीं मिलता और ccam standard error पर यह बात लिख देता है।
3. ccam `exec` की जगह `claude` को child process के रूप में शुरू करता है, उसका standard output रोककर रखता है, और standard error को जैसे-जैसे आता है, आगे देता जाता है।
4. जब `claude` exit code 0 के साथ बाहर निकलता है, या किसी दूसरी वजह से विफल होता है, तो ccam रोका गया output और exit code बिना बदले आगे दे देता है। signal से रुके run (128 से बड़ा exit code) के साथ भी यही होता है: उसे रुकने को कहा गया था, इसलिए ccam उसे फिर नहीं चलाता।
5. ccam विफलता को उपयोग सीमा तब मानता है जब Claude Code का संदेश यही कहे (यानी [hook](#inside-claude-code) के पहचाने उपयोग सीमा वाले संदेशों में से कोई भी, चाहे वह `--output-format json` या `stream-json` output के अंदर हो), या जब अकाउंट का उपयोग उसकी 5 घंटे, साप्ताहिक या `--model` वाली विंडो को 100% पर दिखाए (सीमा के रिकॉर्ड समेत)।
6. तब ccam उस कोशिश का output छोड़ देता है और वही कमांड किसी दूसरे लॉग इन अकाउंट से चलाता है: पहले वह अकाउंट जिसे `--auto` चुनता ([कैसे](/docs/account-selection#choosing-by-usage)), फिर नंबर के क्रम में वे अकाउंट जिनका उपयोग पता नहीं किया जा सकता (`use_priority = true` हो तो पहले प्राथमिकता के क्रम में)। वह 100% वाले अकाउंट छोड़ देता है, API key वाले अकाउंट कभी नहीं आज़माता, और हर अकाउंट को ज़्यादा से ज़्यादा एक बार आज़माता है।
7. अगर आर्ग्युमेंट में `-c`, `--continue`, `-r` या `--resume` हो, तो ccam सिर्फ़ उसी इतिहास वाले ग्रुप के अकाउंट आज़माता है, ताकि बातचीत मिल सके।
8. `--auto` की तरह, ccam सिर्फ़ उसी संगठन के अकाउंट आज़माता है (`cross_org = true` यह पाबंदी हटा देता है)।

अगला अकाउंट `--auto` वाले नियमों से ही चुना जाता है (`auto_max_usage`, `auto_strategy`, `--model` वाली विंडो)। जब कोई अकाउंट नहीं बचता, तो ccam आख़िरी कोशिश का output प्रिंट करता है, बताता है कि किसी लॉग इन अकाउंट में गुंजाइश नहीं बची, और exit code 75 के साथ बाहर निकलता है। अकाउंट के नाम से पहले `--wait` हो (`ccam --fallback --wait=2h work -p …`), तो ccam इसकी जगह सबसे पहले होने वाले रीसेट का इंतज़ार करता है, और फिर सभी अकाउंट दोबारा आज़मा सकता है। वह हमेशा पहले कम से कम एक बार रुकता है, ताकि जो अकाउंट अभी-अभी सीमा तक पहुँचा है, वह तुरंत फिर न चले। दिया गया समय पूरे run के कुल इंतज़ार की सीमा है, हर बार के इंतज़ार की नहीं। space के साथ लिखने पर (`--wait 30m`) ccam वही सुझाव देकर मना कर देता है जो `ccam next` देता है। Claude Code के आर्ग्युमेंट से पहले `--` लगाना हर लॉन्च की तरह यहाँ भी काम करता है (`ccam --fallback work -- -p …`)। `ccam --dry-run --fallback work -p …` पहली कोशिश की कमांड प्रिंट करता है।

जब तक आप [`auto_switch`](/features/auto-switch) चालू न करें, interactive sessions अपने-आप स्विच नहीं होते। `ccam statusline install` के बाद, 5 घंटे या साप्ताहिक उपयोग 90% तक पहुँचते ही स्टेटस लाइन में `→ ccam next --auto --continue` जुड़ जाता है, बशर्ते वह आपकी अपनी स्टेटस लाइन कमांड को wrap न कर रही हो ([हर अकाउंट का उपयोग](/features/usage))।

## सुरक्षा और विशेष स्थितियाँ

- ccam बिना लॉगिन वाले अकाउंट कभी नहीं चुनता। अगर कोई दूसरा लॉग इन अकाउंट नहीं है, तो विकल्पों के बिना चलाया गया `ccam next` `no logged-in account other than <name>` कहकर रुक जाता है।
- `--continue` हो और फ़ोल्डर में कोई बातचीत न हो, तो: `no account has a conversation in <folder> to continue`।
- `--auto` के साथ, जब संगठन वाले नियम के बाद कोई अकाउंट नहीं बचता: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``।
- `--auto` हो और कोई अकाउंट लॉग इन न हो: `no logged-in account to pick`। जब हर अकाउंट भरा हो या उसका उपयोग पता न हो: `` no account with known usage and headroom (see `ccam usage`) ``। दोनों हालात में exit code 75 होता है।
- `--max-usage`, `--strategy`, `--wait` और `--cross-org` सिर्फ़ `--auto` के साथ काम करते हैं, और ccam 1-100 से बाहर का मान या अनजान strategy नहीं मानता।
- fork सिर्फ़ बातचीत कॉपी करता है, अकाउंट की बाक़ी स्थिति नहीं: जब तक इतिहास साझा न हो, मूल अकाउंट के `file-history/` के checkpoints साथ नहीं आते।
- `--auto`, `--dry-run` के साथ भी नेटवर्क requests भेजता है। यह सिर्फ़ पढ़ता है और token फ़ाइलें कभी नहीं लिखता।
- चुना गया अकाउंट उसी रास्ते से शुरू होता है जिससे `ccam <name>`, इसलिए वही सारी जाँचें लागू होती हैं। इनमें वह चेतावनी भी शामिल है जो तब आती है जब इसी फ़ोल्डर में वही इतिहास साझा करने वाला कोई दूसरा Claude Code session पहले से चल रहा हो।
- `last-used` तभी लिखा जाता है जब Claude Code सच में शुरू होता है। `--dry-run` इसे नहीं छूता, इसलिए dry run से बारी आगे नहीं बढ़ती।
- `--fallback` किसी कोशिश के ख़त्म होने तक standard output रोककर रखता है, इसलिए `--output-format stream-json` जैसा streaming output आख़िर में एक साथ आता है। जो client `stream-json` input stream करता है और आगे भेजने से पहले जवाबों का इंतज़ार करता है, वह `--fallback` इस्तेमाल नहीं कर सकता। सीमा तक पहुँचने से पहले पहली कोशिश ने जो फ़ाइलें बदलीं, वे बदली ही रहती हैं; अगली कोशिश prompt को शुरू से चलाती है।

## संबंधित

- [ccam अकाउंट कैसे चुनता है](/docs/account-selection)
- [अकाउंट का अपने-आप स्विच होना](/features/auto-switch)
- [हर अकाउंट का उपयोग](/features/usage)
- [अकाउंट्स के बीच साझा करना](/features/share)
- [Claude Code की उपयोग सीमा पूरी होने पर क्या करें](/guides/usage-limit-workflow)
