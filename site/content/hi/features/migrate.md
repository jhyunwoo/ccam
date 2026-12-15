---
title: "मौजूदा सेटअप कॉपी करना"
description: "ccam migrate से मौजूदा ~/.claude की सेटिंग्स, CLAUDE.md, एक्सटेंशन और MCP सर्वर ccam के किसी ग्रुप में कॉपी करें।"
updated: 2026-12-15
order: 12
translation: machine
sourceHash: "0f97e5a6c58b"
---

अगर आप ccam से पहले Claude Code इस्तेमाल कर रहे थे, तो आपका सेटअप `~/.claude` और `~/.claude.json` में है। `ccam migrate` इसे एक साझा ग्रुप में कॉपी करता है, ताकि उस ग्रुप के ज़रिए ये आइटम साझा करने वाला हर अकाउंट आपके मौजूदा सेटअप के साथ शुरू हो। स्रोत फ़ोल्डर को ccam केवल पढ़ता है, और सीधे चलाया गया `claude` पहले की तरह काम करता रहता है। पहले `ccam add` के बाद इसे एक बार चलाएँ; अगर `~/.claude.json` में MCP सर्वर हैं, तो पहला `ccam add` अपने सुझाव में उनके नाम बताता है।

इसके बाद [डैशबोर्ड](/features/dashboard#copying-what-claude-gained) `~/.claude` पर ख़ुद नज़र रखता है: जब कोई टूल वहाँ skill, plugin या MCP सर्वर इंस्टॉल करता है, तो वह नई चीज़ें हर अकाउंट में कॉपी करने की पेशकश करता है। हाथ से कॉपी करने का तरीका `ccam migrate` ही रहता है, आइटम चुनकर या अपने बताए ग्रुप में।

## इस्तेमाल कैसे करें

### चेकलिस्ट से कॉपी करना

```sh
ccam migrate
```

`ccam migrate` आपका सेटअप `~/.claude` से `default` ग्रुप में कॉपी करता है। टर्मिनल पर, आइटम वाले विकल्पों और `--yes` के बिना, ccam पहले एक चेकलिस्ट दिखाता है:

```console
 Copy into group default

 From /home/me/.claude
 Choose what to copy (Space to toggle)
 ❯ [✔] MCP servers
   [✔] settings.json
   [✔] global CLAUDE.md
   [✔] skills, agents, commands, plugins
   [ ] conversation history

 space to toggle · enter to show the plan · esc to cancel
```

Space (या `x`) cursor वाले आइटम को चुनता या हटाता है, arrow keys या `j`/`k` से cursor चलता है, Enter योजना दिखाता है, और Esc, `q` या Ctrl+C दबाने पर `Cancelled.` प्रिंट होता है। जिन आइटम के लिए स्रोत में कुछ नहीं है, उन पर `not found` लिखा होता है। अगर आप सब कुछ हटा दें, तो ccam `Nothing selected.` प्रिंट करके रुक जाता है।

फिर ccam योजना प्रिंट करता है और कॉपी करने से पहले पूछता है:

```console
$ ccam migrate --yes
Copy from /home/me/.claude into group default (/home/me/.local/share/ccam/groups/default):
  mcp         ~/.claude.json  new: fs, linear
              sign-ins        not copied (a sign-in works for one account only); sign in with /mcp: linear in personal, work
  settings    settings.json   new: 61 B
              not found, skipped: keybindings.json
  memory      CLAUDE.md       new: 11 B
  extensions  agents/         add 1 file the group lacks (6 B)
              skills/         add 1 file the group lacks (13 B)
              not found, skipped: commands/, plugins/, output-styles/, rules/
  Conversation history (projects/, history.jsonl) is not included; add --history to copy it.
✓ Copied into group default: 2 MCP servers, settings.json, CLAUDE.md, agents/, skills/
MCP sign-ins are not copied (a sign-in works for one account only). Sign in with /mcp to linear in personal, work.
Group default: personal, work
```

ग्रुप का असर केवल उसके अपने अकाउंट्स पर होता है, और केवल उन आइटम पर जो वह साझा करता है, इसलिए सारांश में ग्रुप के अकाउंट्स की सूची होती है। अगर ग्रुप कॉपी किए गए किसी आइटम को साझा नहीं करता, या कुछ अकाउंट उसमें नहीं हैं, तो ccam वे `ccam group set <group> --add <items>` और `ccam group join <group> <accounts>` कमांड प्रिंट करता है जो इसे बदलती हैं।

### योजना पहले से देखना

```sh
ccam --dry-run migrate
```

`--dry-run` योजना प्रिंट करता है और कोई सवाल पूछने या कॉपी करने से पहले रुक जाता है। चेकलिस्ट तब भी दिखती है, इसलिए आप किसी चुनाव का नतीजा पहले से देख सकते हैं।

### चेकलिस्ट के बिना आइटम चुनना

```sh
ccam migrate --settings --mcp
ccam migrate --history --yes
```

आइटम वाले विकल्प केवल वही आइटम कॉपी करते हैं जिनका आप नाम लेते हैं, और तब ccam कोई चेकलिस्ट नहीं दिखाता:

- `--settings`: `settings.json`;
- `--memory`: ग्लोबल `CLAUDE.md`;
- `--extensions`: `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/` और `rules/`;
- `--mcp`: user MCP सर्वर (`.claude.json` में `mcpServers`);
- `--history`: बातचीत का इतिहास (`projects/` और `history.jsonl`)।

`-y` या `--yes` बिना पूछे कॉपी करता है, और टकराव होने पर ग्रुप की कॉपी रखता है। अगर आप कोई आइटम विकल्प नहीं देते और ccam चेकलिस्ट भी नहीं दिखाता, क्योंकि टर्मिनल नहीं है या आपने `--yes` दिया है, तो वह बातचीत के इतिहास को छोड़कर सब कुछ कॉपी करता है। इतिहास डिफ़ॉल्ट रूप से इसलिए छूटता है क्योंकि `projects/` बहुत बड़ा हो सकता है।

### किसी दूसरे फ़ोल्डर से या किसी दूसरे ग्रुप में कॉपी करना

```sh
ccam migrate ~/.claude-work --group work
```

फ़ोल्डर वाला आर्ग्युमेंट बताता है कि किस Claude Code फ़ोल्डर से कॉपी करना है; इसके बिना ccam `~/.claude` लेता है। `-g` या `--group` बताता है कि किस ग्रुप में कॉपी करना है; इसके बिना `default`। `on`, `off`, `local` और `none` नामों को ccam मना कर देता है, जैसे `"off" cannot be a group name` कहकर।

## यह कैसे काम करता है

कुछ भी कॉपी करने से पहले ccam पूरी योजना बना लेता है: वह आइटम चुनता है, स्रोत और ग्रुप को पढ़ता है, और हर पाथ की योजना बनाता है। आपकी पुष्टि से पहले ccam कुछ भी नहीं लिखता।

1. **स्रोत ढूँढना।** जो पाथ मौजूद नहीं है, फ़ोल्डर नहीं है, या जिसमें Claude Code की कोई जानी-पहचानी एंट्री नहीं है, उसे ccam नहीं मानता। केवल MCP सर्वरों के लिए ख़ाली या ग़ायब `~/.claude` भी चलेगा, बशर्ते `~/.claude.json` में सर्वर हों। ccam फ़ोल्डर की अपनी `.claude.json` ढूँढता है: फ़ोल्डर के अंदर, या ऐसे `~/.claude` के लिए जिसके अंदर यह फ़ाइल नहीं है, उसके बगल वाली `~/.claude.json`। `CLAUDE_CONFIG_DIR` सेट न हो, तो Claude Code यह फ़ाइल वहीं रखता है।
2. **आइटम को पाथ से जोड़ना।** हर पाथ उसी अनुमति-सूची से आता है जिसे ग्रुप इस्तेमाल करते हैं। ccam MCP सर्वरों को `.claude.json` से पूरी फ़ाइल parse करके नहीं, बल्कि उसी एक key को खोजकर पढ़ता है।
3. **कॉपी करना, कभी ले जाना नहीं।** फ़ाइलें `~/.local/share/ccam/groups/<group>/` में जाती हैं: पहले target के बगल में एक अस्थायी फ़ाइल बनती है, फिर ccam उसका नाम बदलता है, इसलिए बीच में रुकी कॉपी कभी अधूरी फ़ाइल नहीं छोड़ती। MCP सर्वर ग्रुप की `mcp.json` में जाते हैं, और लिखते समय ccam उसका lock लेता है: इस बीच कोई दूसरा ccam process कोई सर्वर जोड़ दे, तो वह भी बना रहता है, और [Remote Control](/guides/remote-control) के लिए बनी कॉपियाँ बाद में अपडेट होती हैं।

हर आइटम स्रोत के एक पाथ को ग्रुप के एक पाथ से जोड़ता है:

<!-- motion:migrate-items -->

इतिहास वाली दोनों पंक्तियाँ टूटी रेखा से दिखाई गई हैं, क्योंकि वे केवल `--history` देने पर कॉपी होती हैं। `.credentials.json` और `.claude.json` ccam की उन फ़ाइलों की सूची में हैं जो कभी साझा नहीं होतीं, और ये कभी ग्रुप तक नहीं पहुँचतीं: अगर इनमें से कोई कभी पाथों में दिख जाए, तो ccam आंतरिक त्रुटि के साथ रुक जाता है, और फ़ोल्डर में घूमते समय ccam इन्हें नाम से पहचानकर छोड़ देता है।

ccam हर पाथ को एक स्थिति देता है, और योजना की हर लाइन यही स्थिति बताती है:

<!-- motion:migrate-states -->

- **Missing** (ग़ायब): स्रोत में नहीं है, या जहाँ फ़ोल्डर होना चाहिए वहाँ फ़ाइल है। हर आइटम के लिए एक बार `not found, skipped` के रूप में दिखता है।
- **Linked** (लिंक किया हुआ): स्रोत का पाथ पहले से ग्रुप की कॉपी तक पहुँचता है, जैसे तब जब स्रोत ccam का ही कोई अकाउंट फ़ोल्डर हो।
- **Same** (एक जैसा): ग्रुप में हूबहू यही सामग्री पहले से है।
- **New** (नया): ग्रुप में यह नहीं है, इसलिए यह पूरा कॉपी होता है।
- **Merge** (मिलाना): दोनों तरफ़ एक फ़ोल्डर है। ccam केवल वे फ़ाइलें जोड़ता है जो ग्रुप में नहीं हैं; जो फ़ाइलें अलग हैं, वे ग्रुप में जैसी हैं वैसी रहती हैं, और योजना में `group copies kept` लिखा होता है। `plugins/` के लिए ccam रजिस्ट्री फ़ाइलें `installed_plugins.json` और `known_marketplaces.json` मिलाता है, और plugins के absolute पाथ बदलकर ग्रुप के फ़ोल्डर की ओर कर देता है।
- **Conflict** (टकराव): दोनों तरफ़ एक फ़ाइल है, लेकिन सामग्री अलग है। हर फ़ाइल के लिए आप चुनते हैं: `keep group`, `use mine`, और साथ में `.json` फ़ाइलों के लिए `merge JSON` (हर स्तर तक मिलाना, जिसमें टकराते मानों पर ग्रुप का मान रहता है) या `history.jsonl` के लिए `merge by line`। जिस MCP सर्वर की परिभाषा अलग है, वह भी टकराव है, जिसमें `keep group` या `use mine` चुनना होता है। सूची का पहला विकल्प डिफ़ॉल्ट है, जो Enter दबाने पर चुना जाता है; `--yes` हमेशा ग्रुप की कॉपी रखता है।

यह चेकलिस्ट उसी तरह की है जैसी `ccam add` इस्तेमाल करता है; ccam पाथ और MCP सर्वर सूची जाँचकर ग़ायब आइटम पर निशान लगाता है।

### MCP साइन-इन

OAuth से साइन इन करने वाले MCP सर्वर अपने tokens सर्वर सूची में नहीं, बल्कि लॉगिन फ़ाइल `.credentials.json` में `mcpOAuth` के नीचे रखते हैं। ccam इन्हें कॉपी नहीं करता। कॉपी किए गए साइन-इन में वही refresh token होता है जो मूल में है, और पहली बार renew होते ही सर्वर वह token बदल देता है: तब बाक़ी हर धारक, स्रोत `~/.claude` समेत, उस सर्वर से लॉग आउट हो जाता है। इसलिए कॉपी किए गए जिस सर्वर में स्रोत साइन इन है, उसके लिए योजना की `sign-ins` लाइन ग्रुप के उन अकाउंट्स की सूची देती है जिन्हें `/mcp` से ख़ुद साइन इन करना होगा, और सारांश यह बात दोहराता है। जिस एंट्री में token नहीं है, वह साइन-इन नहीं है और सूची में नहीं आती। वह अकाउंट भी सूची में नहीं आता जिसका अपना साइन-इन पहले से है, और न वह सर्वर जिसकी परिभाषा ग्रुप अपनी ही रखता है। ccam कोई लॉगिन फ़ाइल नहीं लिखता।

## सुरक्षा और विशेष स्थितियाँ

- ccam स्रोत को केवल पढ़ता है। वह उसकी किसी फ़ाइल को न कहीं ले जाता है, न लिंक करता है, न बदलता है, और स्रोत का लॉगिन कभी नहीं लिखता, macOS पर भी नहीं, जहाँ वह उसे कीचेन से पढ़ सकता है।
- ग्रुप की कोई फ़ाइल बदलने से पहले, चाहे `use mine` से, मिलाने से, या मौजूदा `mcp.json` में नए MCP सर्वर जुड़ने से, ccam ग्रुप की कॉपी `<group>/.ccam-backup/<time>/` में सेव करता है। हर बार चलाने पर फ़ोल्डर का नाम अलग होता है, इसलिए एक ही सेकंड में हुए दो runs भी एक-दूसरे के बैकअप के ऊपर नहीं लिखते। सारांश यह पाथ प्रिंट करता है।
- `--yes` के साथ हर टकराव में ग्रुप की कॉपी रहती है, और ccam बताता है कि ख़ुद चुनना हो तो क्या करें: वही कमांड `--yes` के बिना चलाएँ।
- अगर कुछ भी नहीं बदलेगा, तो ccam `Nothing to copy.` प्रिंट करता है; अगर हर टकराव में ग्रुप की कॉपी ही रहती है, तो `Nothing to copy: the group keeps its own copies.`
- अगर कॉपी बीच में विफल हो जाए, तो ccam `The source folder was not changed. Group files replaced so far are saved in` और उसके बाद बैकअप फ़ोल्डर बताकर रुक जाता है। कमांड दोबारा चलाने पर वे फ़ाइलें कॉपी हो जाती हैं जो पूरी तरह कॉपी नहीं हुई थीं।
- जब कई ग्रुप MCP साझा करते हैं, तो `ccam doctor`, `ccam ext` और `ccam mcp list` जो कमांड सुझाते हैं, वह `ccam migrate --mcp --group <a|b>` होती है।
- स्रोत मौजूद न हो, तो कमांड `no Claude Code folder at <path>. Give the folder to copy from: ccam migrate <folder>` के साथ ख़त्म होती है।

## संबंधित

- [अकाउंट्स के बीच साझा करना](/features/share)
- [जाँच और मरम्मत](/features/doctor)
- [एक कंप्यूटर पर कई Claude Code अकाउंट इस्तेमाल करें](/guides/multiple-claude-code-accounts)
- [CLAUDE_CONFIG_DIR क्या है](/guides/claude-config-dir)
