---
title: "हर अकाउंट के background sessions"
description: "ccam agents आपके सभी अकाउंट्स के Claude Code background agents और खुले sessions एक ही टेबल में दिखाता है, और ccam attach किसी एक को उसके ID से खोलता है।"
updated: 2026-11-29
order: 14
translation: machine
sourceHash: "39ba698776aa"
---

Claude Code background sessions (`claude --bg`, agent view) हर अकाउंट में अलग रखता है: `claude agents` केवल उस अकाउंट के sessions दिखाता है जिससे वह चल रहा है। `ccam agents` सभी अकाउंट्स से एक साथ पूछकर सबके sessions एक ही जगह दिखाता है, और `ccam attach <id|name>` किसी background session को उसी अकाउंट से खोलता है जिसने उसे शुरू किया था।

## इस्तेमाल कैसे करें

### background session शुरू करना

```sh
ccam work --bg "fix the flaky test"
```

`--bg` Claude Code का अपना विकल्प है। अकाउंट नाम के बाद आने वाले हर आर्ग्युमेंट की तरह ccam इसे भी आगे भेज देता है, इसलिए session background में `work` अकाउंट से चलता है।

### हर अकाउंट के sessions की सूची देखना

```sh
ccam agents
ccam agents --all
ccam agents --json
```

`ccam agents` सभी अकाउंट्स से एक साथ पूछता है और उनके sessions एक ही टेबल में दिखाता है, सबसे नया सबसे ऊपर:

```console
$ ccam agents
Account   ID        Name   State           Folder      Started
work      -         -      open (busy)     ~/code/web  just now
personal  49ec0028  probe  blocked, idle   ~/code/app  12m ago
Open a background session with `ccam attach <id>`.
```

`State` में background session की स्थिति (`working`, `blocked`, `done`, `failed`, `stopped`) होती है, और यह भी कि उसका process क्या कर रहा है (`busy`, `waiting`, `idle`); खुले interactive session में `open` दिखता है।

`--all` उन background sessions को भी दिखाता है जो पूरे हो चुके हैं, विफल हुए हैं या रोक दिए गए हैं। `--json` स्क्रिप्ट के लिए sessions को JSON में प्रिंट करता है, और हर session के साथ वह `account` भी होता है जिसका वह session है।

### session खोलना

```sh
ccam attach 49ec0028
ccam attach 49ec
ccam attach probe
```

`ccam attach <id|name>` किसी background session को उसी अकाउंट से खोलता है जिसने उसे शुरू किया था। ID का बस इतना शुरुआती हिस्सा काफ़ी है जो किसी दूसरे ID से न मिलता हो, जैसा दूसरी लाइन में है। जो शब्द किसी ID का शुरुआती हिस्सा नहीं है, उसे ccam बड़े-छोटे अक्षरों का फ़र्क किए बिना session के नामों से मिलाता है, जैसा तीसरी लाइन में है।

ID के बाद का सब कुछ, flags समेत, बिना बदले `claude attach` को जाता है: `ccam attach 49ec --dry-run` में `--dry-run` Claude Code को मिलता है। अगर आप कमांड केवल प्रिंट करना चाहते हैं, तो `--dry-run` को ID से पहले रखें (`ccam --dry-run attach 49ec` या `ccam attach --dry-run 49ec`)।

## यह कैसे काम करता है

1. ccam हर अकाउंट के लिए, उसके `CLAUDE_CONFIG_DIR` के साथ, `claude agents --json` चलाता है (`--all` दिया हो तो उसके साथ)। ये सब समानांतर चलते हैं, और हर एक के लिए 15 सेकंड का timeout होता है। इससे केवल अकाउंट की अपनी session सूची पढ़ी जाती है; Claude Code की background service शुरू नहीं होती।
2. हर एंट्री के साथ अकाउंट का नाम जुड़ता है, और सूची शुरू होने के समय के हिसाब से छँटती है, सबसे नई सबसे ऊपर। जो अकाउंट जवाब नहीं देता, उसका नाम standard error पर आता है और वह सूची में नहीं आता; तब ccam exit code 1 के साथ बाहर निकलता है, ताकि कोई स्क्रिप्ट विफलता को ख़ाली सूची न समझ ले।
3. `ccam attach` हर अकाउंट के फ़ोल्डर में `jobs/<id>` ढूँढता है, जहाँ Claude Code background session रखता है, और `claude attach <id>` को उसी अकाउंट से चलाता है, ठीक वैसे जैसे `ccam <name>` Claude Code शुरू करता है। जो शब्द किसी ID का शुरुआती हिस्सा नहीं है, उसे ccam बड़े-छोटे अक्षरों का फ़र्क किए बिना session के नामों से मिलाता है; जो शब्द ID जैसा दिखता है, उसे वह कभी नाम नहीं मानता।

## सुरक्षा और विशेष स्थितियाँ

- background session का ID एक ही अकाउंट का होता है: किसी दूसरे अकाउंट से चलाया गया `claude attach` उसे नहीं ढूँढ पाता, और `ccam attach` यही समस्या सुलझाता है।
- अगर दो अकाउंट्स के sessions के ID का शुरुआती हिस्सा या नाम का कोई शब्द एक जैसा हो, तो `ccam attach` उनकी सूची दिखाता है और लंबा ID या नाम माँगता है।
- ccam अपने साझा MCP सर्वर Claude Code को एक ही आर्ग्युमेंट `--mcp-config=<file>` में देता है, जिसे `claude agents` और `claude attach` मान लेते हैं; background sessions दोबारा शुरू होने पर भी वही फ़ाइल इस्तेमाल करते रहते हैं।
- API key वाले अकाउंट की background service अपनी key उसी shell से लेती है जिसने उसे शुरू किया। ऐसे अकाउंट का पहला background session ccam से शुरू करें (`ccam gw --bg …`), ताकि service के पास key रहे।

## संबंधित

- [अकाउंट स्विच करना](/features/launch)
- [स्क्रिप्ट के लिए अकाउंट चुनना](/features/pick)
- [डैशबोर्ड](/features/dashboard)
