---
title: "CLAUDE_CONFIG_DIR क्या है"
description: "Claude Code में CLAUDE_CONFIG_DIR क्या करता है, फ़ोल्डर में क्या रहता है, macOS लॉगिन कहाँ रखता है, और अकाउंट्स के बीच कौन-सी फ़ाइलें साझा हो सकती हैं।"
updated: 2026-11-29
order: 4
translation: machine
sourceHash: "e6982b4bbd14"
---

`CLAUDE_CONFIG_DIR` से Claude Code को पता चलता है कि `~/.claude` की जगह कौन-सा फ़ोल्डर इस्तेमाल करना है। अकाउंट से जुड़ी हर चीज़ वहीं रहती है: लॉगिन, सेटिंग्स, MCP सर्वर, plugins और बातचीत का इतिहास। इसे अलग-अलग फ़ोल्डरों पर सेट करें, तो आपको अलग-अलग अकाउंट मिल जाते हैं।

```sh
CLAUDE_CONFIG_DIR=~/.claude-work claude
```

## क्या CLAUDE_CONFIG_DIR आधिकारिक रूप से समर्थित है?

हाँ। Claude Code अपने [environment variables](https://code.claude.com/docs/en/env-vars) में इसे कॉन्फ़िगरेशन फ़ोल्डर बदलने का तरीका बताता है, और लिखता है कि यह "useful for running multiple accounts side by side" (कई अकाउंट साथ-साथ चलाने में काम का) है। उसकी [ऑथेंटिकेशन गाइड](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts) भी कई अकाउंट से लॉग इन करने के लिए इसी का इस्तेमाल करती है। इसे आप अपने shell में या user सेटिंग्स में सेट कर सकते हैं, लेकिन किसी प्रोजेक्ट की सेटिंग्स में नहीं।

## फ़ोल्डर में क्या-क्या रहता है?

Claude Code 2.1.309 के साथ जाँचा गया:

| पाथ | क्या रहता है | साझा हो सकता है |
| --- | --- | --- |
| `.credentials.json` | लॉगिन token (Linux, Windows), MCP OAuth token | नहीं |
| `.claude.json` | अकाउंट की जानकारी, user MCP सर्वर, हर प्रोजेक्ट की स्थिति | नहीं (MCP सर्वर अलग से) |
| `settings.json` | अनुमतियाँ, hooks, मॉडल, स्टेटस लाइन, plugins | हाँ |
| `CLAUDE.md` | ग्लोबल निर्देश | हाँ |
| `agents/`, `commands/`, `skills/`, `plugins/` | एक्सटेंशन | हाँ |
| `projects/` | `.jsonl` फ़ाइलों के रूप में बातचीत, हर प्रोजेक्ट की मेमोरी | हाँ |
| `history.jsonl` | prompt का इतिहास | हाँ |
| `sessions/`, `shell-snapshots/`, `cache/` और दूसरे | चलते समय की स्थिति | नहीं |

## लोग अक्सर कहाँ अटकते हैं?

**`CLAUDE_CONFIG_DIR` के बिना `.claude.json` फ़ाइल `~/.claude` के अंदर नहीं होती।** तब Claude Code उसे फ़ोल्डर के बगल में, `~/.claude.json` पर रखता है। अगर आप `CLAUDE_CONFIG_DIR=~/.claude` इस्तेमाल करने लगें, तो Claude Code उसकी जगह `~/.claude/.claude.json` ढूँढता है और उसे आपका अकाउंट नहीं मिलता। `ccam import` दोनों फ़ाइलों को लिंक करके यह मामला सँभाल लेता है। अगर `~/.claude` में पहले से अपनी एक `.claude.json` है, जो कभी `CLAUDE_CONFIG_DIR=~/.claude` के साथ चलाने पर बनी थी, तो ccam दोनों फ़ाइलों को वैसे ही छोड़ देता है और आपको बता देता है, क्योंकि सही फ़ाइल कौन-सी है, यह सिर्फ़ आप जानते हैं।

**macOS पर लॉगिन फ़ोल्डर में नहीं, कीचेन में रहता है।** Claude Code उसे `Claude Code-credentials` नाम से सेव करता है। `CLAUDE_CONFIG_DIR` सेट होने पर इस नाम के आख़िर में `-` और फ़ोल्डर पाथ के SHA-256 के पहले 8 हेक्स अंक भी जुड़ जाते हैं। कीचेन आइटम का अकाउंट नाम `$USER` होता है। इसलिए हर फ़ोल्डर की कीचेन एंट्री अलग होती है, और जिस फ़ोल्डर को कहीं और ले जाया जाए या जिसका नाम बदला जाए, उसका लॉगिन छूट जाता है। यही वजह है कि macOS पर `ccam rename` फ़ोल्डर का नाम नहीं बदलता। अगर कीचेन में लिखना न हो पाए, तो Claude Code फ़ोल्डर में `.credentials.json` का इस्तेमाल करता है, जैसा [उसके दस्तावेज़](https://code.claude.com/docs/en/authentication#credential-management) में बताया गया है।

**हर साइन-इन फ़ोल्डर में नहीं रहता।** API key के बिना किया गया Claude Console साइन-इन फ़ोल्डर के बाहर सेव होता है, इसलिए अलग-अलग फ़ोल्डर ऐसे दो साइन-इन को अलग नहीं रख पाते। claude.ai के लॉगिन और API key हर फ़ोल्डर में अलग रहते हैं।

## Windows पर फ़ोल्डर कहाँ होता है?

डिफ़ॉल्ट रूप से यह `%USERPROFILE%\.claude` होता है। लॉगिन इसके अंदर `.credentials.json` में रहता है। अगर Claude Code को Windows Credential Manager इस्तेमाल करने के लिए सेट किया गया है, तो लॉगिन वहाँ रहता है, और macOS की तरह उसका नाम भी फ़ोल्डर पाथ से बनता है। हर अतिरिक्त अकाउंट के लिए `CLAUDE_CONFIG_DIR` को किसी दूसरे फ़ोल्डर पर सेट करें, ठीक वैसे ही जैसे Linux और macOS पर करते हैं।

## क्या फ़ोल्डर आपस में फ़ाइलें साझा कर सकते हैं?

Symbolic link काम करते हैं: Claude Code लिंक की गई `settings.json` फ़ाइल या `projects/` फ़ोल्डर के ज़रिए पढ़ता-लिखता है और लिंक को बना रहने देता है। MCP सर्वर इसका अपवाद हैं, क्योंकि वे लॉगिन के साथ एक ही `.claude.json` में रहते हैं। उन्हें `--mcp-config` से दें।

ccam ठीक इन्हीं नियमों पर बना है। फ़ोल्डरों को ccam कैसे लिंक करता है, यह [अकाउंट्स के बीच साझा करना](/features/share) में देखें, और पूरी तस्वीर के लिए [कई अकाउंट की गाइड](/guides/multiple-claude-code-accounts) पढ़ें।
