---
title: "VS Code में कई Claude Code अकाउंट"
description: "VS Code के Claude Code एक्सटेंशन में हर फ़ोल्डर को उसका अपना Claude अकाउंट दें: हर ccam अकाउंट के लिए एक VS Code प्रोफ़ाइल। वहाँ क्या चलता है, क्या नहीं।"
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "8e72ac43ccec"
---

VS Code का Claude Code एक्सटेंशन `~/.claude` इस्तेमाल करता है, चाहे ccam में कोई भी अकाउंट हों। हर अकाउंट के लिए एक VS Code प्रोफ़ाइल बना दें, तो हर फ़ोल्डर अपने अकाउंट के साथ खुलता है:

- दो विंडो में एक ही समय पर दो अकाउंट चल सकते हैं।
- VS Code हर फ़ोल्डर की प्रोफ़ाइल याद रखता है, दोबारा शुरू होने के बाद भी।
- एक्सटेंशन वही लॉगिन इस्तेमाल करता है जो ccam के पास पहले से है। आपको दोबारा साइन इन नहीं करना पड़ता।

VS Code के अपने टर्मिनल में इसकी कोई ज़रूरत नहीं: वहाँ `ccam work` वैसे ही चलता है जैसे किसी भी टर्मिनल में।

## इसे सेट करें

यह हर अकाउंट के लिए एक बार करें। उदाहरण में अकाउंट `work` और फ़ोल्डर `~/code/company` है।

**1. अकाउंट का फ़ोल्डर पता करें।** `ccam list --json` उसे `dir` के रूप में प्रिंट करता है:

```console
$ ccam list --json | grep '"dir"'
    "dir": "/home/me/.local/share/ccam/profiles/work",
```

**2. VS Code प्रोफ़ाइल बनाएँ।** Command Palette खोलें, **Profiles: New Profile…** चलाएँ, नाम `work` रखें और Default प्रोफ़ाइल से कॉपी करें, ताकि आपके एक्सटेंशन और सेटिंग्स भी साथ आ जाएँ।

**3. प्रोफ़ाइल को अकाउंट से जोड़ें।** नई प्रोफ़ाइल वाली विंडो में **Preferences: Open User Settings (JSON)** चलाएँ और चरण 1 वाले पाथ के साथ यह जोड़ें:

```json
{
  "claudeCode.environmentVariables": [
    { "name": "CLAUDE_CONFIG_DIR", "value": "/home/me/.local/share/ccam/profiles/work" }
  ]
}
```

पूरा पाथ लिखें: एक्सटेंशन `~` और relative पाथ को अनदेखा करता है। Windows पर हर backslash को दो बार लिखें: `"C:\\Users\\me\\.local\\share\\ccam\\profiles\\work"`।

**4. फ़ोल्डर को इस प्रोफ़ाइल से खोलें।**

```sh
code --profile work ~/code/company
```

`--profile` की ज़रूरत सिर्फ़ पहली बार होती है। उसके बाद आप फ़ोल्डर को किसी भी तरह खोलें, VS Code उसे `work` प्रोफ़ाइल से ही खोलता है।

**5. अकाउंट जाँचें।** Claude Code पैनल में `/` टाइप करें और **Status** चुनें। वहाँ वह अकाउंट दिखता है जिससे आप साइन इन हैं।

## वहाँ क्या काम करता है

| | VS Code में |
| --- | --- |
| लॉगिन | अकाउंट का अपना, वही जो `ccam work` में है |
| साझा सेटिंग्स, `CLAUDE.md`, skills, plugins और बातचीत का इतिहास | हाँ, ये अकाउंट के फ़ोल्डर में लिंक होते हैं ([साझा करना](/features/share)) |
| साझा MCP सर्वर | सिर्फ़ तब, जब ccam उन्हें अकाउंट की `.claude.json` में कॉपी कर दे, नीचे देखें |
| बातचीत को दूसरे अकाउंट में ले जाना | नहीं। वर्ज़न 2.1.347 से एक्सटेंशन किसी दूसरे साइन-इन से बातचीत जारी रखने से [मना करता है](https://github.com/anthropics/claude-code/issues/117760); उसकी जगह वह कॉपी बनाने का विकल्प देता है |
| `auto_switch`, `relay`, `ccam folder` | नहीं, ये तब काम करते हैं जब Claude Code को ccam शुरू करता है |
| [API अकाउंट](/features/api) | नहीं, इनकी सेटिंग्स ccam तब देता है जब वह Claude Code शुरू करता है |

**MCP सर्वर।** आम तौर पर ccam साझा सर्वर Claude Code शुरू करते समय देता है, और यहाँ Claude Code को VS Code शुरू करता है। `~/.config/ccam/config.toml` में सबसे ऊपर `mcp_strategy = "sync"` लिखें और उस अकाउंट की VS Code विंडो और sessions बंद करें, क्योंकि ccam इस्तेमाल हो रहे अकाउंट में नहीं लिखता। फिर एक बार `ccam work` चलाएँ: ccam साझा सर्वर अकाउंट की `.claude.json` में कॉपी कर देता है। साझा सर्वर बदलने के बाद भी यही करें।

## किन चीज़ों से बचें

- **एक्सटेंशन में Switch account।** यह फ़ोल्डर को ही दूसरे अकाउंट में साइन इन कर देता है, इसलिए `ccam work` भी वही अकाउंट इस्तेमाल करने लगता है। इसकी जगह फ़ोल्डर को दूसरी प्रोफ़ाइल से खोलें।
- **`CLAUDE_CONFIG_DIR=… code <folder>`।** लगता है कि यह काम कर रहा है। लेकिन उसी VS Code में आप बाद में जो भी फ़ोल्डर खोलते हैं, उसे भी वही अकाउंट मिलता है, और दोबारा शुरू करने पर वह अकाउंट नहीं रहता।
- **`claudeCode.claudeProcessWrapper`।** wrapper के साथ sessions डिफ़ॉल्ट permission mode में शुरू होते हैं, और एक्सटेंशन न sessions मिटा पाता है, न टर्मिनल पढ़ पाता है।
- **प्रोजेक्ट की `.vscode/settings.json`।** VS Code वहाँ `claudeCode.environmentVariables` को अनदेखा करता है।

macOS पर VS Code 1.151 और Claude Code एक्सटेंशन 2.1.358 के साथ जाँचा गया।
