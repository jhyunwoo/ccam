---
title: "एक्सटेंशन की जाँच"
description: "ccam ext दिखाता है कि हर अकाउंट कौन-से skills, commands, plugins, MCP सर्वर और hooks लोड करता है, हर एक कहाँ से आता है, और क्या टूटा हुआ है।"
updated: 2026-11-29
order: 16
translation: machine
sourceHash: "9f5705204b5f"
---

`ccam ext` इस सवाल का जवाब देता है: "यह skill (या MCP सर्वर) एक अकाउंट में काम करता है, दूसरे में क्यों नहीं?" हर अकाउंट के लिए यह बताता है कि Claude Code कौन-से एक्सटेंशन लोड करता है और हर एक कहाँ से आता है: किसी साझा ग्रुप से, अकाउंट के अपने फ़ोल्डर से, या उस प्रोजेक्ट से जिसमें आप हैं। टेबल के नीचे वे कारण दिखते हैं जिनकी वजह से कोई एक्सटेंशन आपकी उम्मीद के मुताबिक़ लोड नहीं होता। यह कमांड कुछ नहीं बदलती।

## इस्तेमाल कैसे करें

```sh
ccam ext
ccam ext work
```

`ccam ext` सभी अकाउंट्स को साथ-साथ दिखाता है, और `ccam ext work` केवल `work` को (नाम या नंबर से):

```console
$ ccam ext
Skills
          personal   work
  half    account !  -
  review  -          default

Commands
          personal  work
  deploy  default   default

MCP servers
       personal   work
  ctx  default !  default

Hooks (commands per event)
              personal     work
  PreToolUse  1 (default)  1 (default)

This project (/home/me/code/app):
  commands: ship
  MCP servers: fs

Sources: a group name (shared), account (its own folder), local (its own, for this folder only), - (not loaded); (off): installed, not turned on.
! personal: MCP server ctx is defined differently in group default's mcp.json and .claude.json
! personal: half: no SKILL.md, so Claude Code does not load it
```

टेबल का हर खाना बताता है कि उस अकाउंट में वह आइटम कहाँ से आता है: साझा ग्रुप (`default`); `account`, जब आइटम अकाउंट के अपने फ़ोल्डर में हो; `local`, उस MCP सर्वर के लिए जो अकाउंट में केवल इसी फ़ोल्डर के लिए है; या `-`, जब अकाउंट में वह आइटम न हो। जो plugin इंस्टॉल है लेकिन चालू नहीं, उसके स्रोत के बाद `(off)` दिखता है। `!` उस आइटम पर लगता है जिसमें कोई समस्या है, और उस समस्या का ब्योरा टेबल के नीचे मिलता है। जो समस्याएँ किसी अकाउंट की नहीं हैं, जैसे ऐसे सर्वर जो केवल सीधे चलाए गए `claude` के पास हैं, वे सबसे आख़िर में बिना किसी नाम के आती हैं।

```sh
ccam ext --json
```

`--json` स्क्रिप्ट के लिए यही रिपोर्ट प्रिंट करता है (`accounts`, प्रोजेक्ट, `problems`), और जिन MCP सर्वरों तक Claude Code नेटवर्क पर पहुँचता है, उन पर `remote` लगा होता है। कोई अकाउंट न हो, तो यह `accounts: []` वाली रिपोर्ट प्रिंट करता है।

## यह क्या पढ़ता है

| प्रकार | कहाँ से | दिखाया गया स्रोत |
| --- | --- | --- |
| Skills | `skills/` का हर फ़ोल्डर जिसमें `SKILL.md` हो | वह ग्रुप जहाँ `skills/` का लिंक जाता है, या `account` |
| Commands, agents | `commands/` और `agents/` के नीचे की `.md` फ़ाइलें; सबफ़ोल्डर `folder/name` के रूप में | ग्रुप, या `account` |
| Plugins | `plugins/installed_plugins.json`; कौन-सा चालू है और कौन-सा बंद, यह अकाउंट और प्रोजेक्ट की सेटिंग्स में `enabledPlugins` तय करता है; किसी एक प्रोजेक्ट के लिए इंस्टॉल किया गया plugin केवल उसी प्रोजेक्ट में दिखता है | ग्रुप, या `account`; चालू न हो तो `(off)` |
| MCP सर्वर | ग्रुप की `mcp.json` (जब MCP साझा हो), अकाउंट की `.claude.json` (उसके अपने सर्वर, और वे जो उसके पास केवल इस फ़ोल्डर के लिए हैं), और उसके plugins के सर्वर, `plugin:<plugin>:<server>` के रूप में | ग्रुप, `account` या `local` |
| Hooks | `settings.json` में `hooks`, हर event के हिसाब से गिने हुए | ग्रुप, या `account` |
| यह प्रोजेक्ट | मौजूदा फ़ोल्डर में `.claude/skills`, `.claude/commands`, `.claude/agents`, `.claude/settings.json`, `.claude/settings.local.json` और `.mcp.json` | एक बार दिखाया जाता है; जिस अकाउंट ने फ़ोल्डर पर भरोसा नहीं किया है, उसके लिए `.mcp.json` के सर्वरों पर समस्या दिखती है |

## यह कौन-सी समस्याएँ बताता है

- **टूटे लिंक**: `skills/`, `commands/` या `agents/` में ऐसा लिंक जिसका target अब नहीं है, या ऐसा साझा फ़ोल्डर (`skills`, `commands`, `agents`, `plugins`) जिसका लिंक ऐसी जगह जाता है जो अब मौजूद नहीं (इसे `ccam doctor --fix` से ठीक करें, जो ग़ायब ग्रुप फ़ोल्डर फिर से बना देता है)।
- **`SKILL.md` के बिना skill फ़ोल्डर**: Claude Code उसे छोड़ देता है।
- **दो जगह अलग-अलग परिभाषा वाला MCP सर्वर**: ग्रुप की `mcp.json` और अकाउंट की `.claude.json` में, या इनमें से किसी एक और प्रोजेक्ट की `.mcp.json` में। दोनों जगह हूबहू एक जैसी परिभाषा (जैसी `mcp_strategy = "sync"` लिखता है) कोई समस्या नहीं है। अकाउंट का अपना सर्वर `ccam mcp import <account> <server>` से ग्रुप में ले जाएँ।
- **`installed_plugins.json` जो सही JSON नहीं है**, ऐसा plugin जिसका नाम `enabledPlugins` में नहीं है, और ऐसा plugin जिसका फ़ोल्डर ग़ायब है।
- **केवल एक अकाउंट में लोड होने वाले सर्वर**: ऐसा सर्वर जो केवल इस अकाउंट की `.claude.json` में है और जिसे उसके ग्रुप के बाक़ी अकाउंट लोड नहीं करते, और ऐसा सर्वर जो इस फ़ोल्डर के लिए अकाउंट के local scope में है (`claude mcp add` यही करता है, जब तक `-s user` न दिया जाए)। हर एक के साथ वह `ccam mcp import` कमांड दिखती है जो उसे साझा करती है। सीधे चलाए गए `claude` की `~/.claude.json` में मौजूद जिन सर्वरों को कोई अकाउंट लोड नहीं करता, उनके साथ `ccam migrate --mcp` कमांड दिखती है।
- **मंज़ूरी का इंतज़ार करता प्रोजेक्ट सर्वर**: अकाउंट ने अभी तक फ़ोल्डर पर भरोसा नहीं किया है, इसलिए Claude Code एक बार पूछता है, और तब तक प्रोजेक्ट की `.mcp.json` के सर्वर इंतज़ार करते हैं। समस्या का संदेश बताता है कि इन्हें कहाँ मंज़ूरी दें: `"enabledMcpjsonServers"` में, सेटिंग्स साझा करने वाले ग्रुप के अकाउंट्स की या इसी अकाउंट की `settings.json` में। git repository के main worktree पर दिया गया भरोसा उसके बाक़ी worktrees पर भी लागू होता है।
- **साइन-इन और connectors**: ऐसा MCP सर्वर जिसमें इस अकाउंट को साइन इन करना है जबकि कोई दूसरा अकाउंट उसमें साइन इन है (साइन-इन केवल एक अकाउंट के लिए काम करता है; `/mcp` से साइन इन करें), और claude.ai के ऐसे connectors जिन्हें किसी दूसरे अकाउंट ने इस्तेमाल किया है, लेकिन इसने नहीं।

## सुरक्षा और विशेष स्थितियाँ

- `ccam ext` कुछ नहीं बदलता और नेटवर्क पर कोई request नहीं भेजता। वह सर्वरों के नाम और hooks की गिनती पढ़ता है, MCP परिभाषाओं में `env` या headers के मान कभी नहीं। साइन-इन की जाँच के लिए वह हर अकाउंट के लॉगिन में MCP साइन-इन के नाम पढ़ता है (macOS पर कीचेन से), tokens कभी नहीं, और यह भी केवल उन अकाउंट्स के लिए जो कोई ऐसा सर्वर लोड करते हैं जिसे कोई दूसरा अकाउंट भी लोड करता है।
- यह वही दिखाता है जो डिस्क पर है। managed settings से रोका गया सर्वर भी दिखता है, और सेटिंग्स में बंद किए गए plugin के आगे `(off)` लिखा आता है।
- किसी प्रोजेक्ट का `.claude` फ़ोल्डर और `.mcp.json` भी शामिल करने के लिए इसे उसी प्रोजेक्ट के फ़ोल्डर में चलाएँ।

## संबंधित

- [अकाउंट्स के बीच साझा करना](/features/share)
- [साझा MCP सर्वर](/features/mcp)
- [जाँच और मरम्मत](/features/doctor)
