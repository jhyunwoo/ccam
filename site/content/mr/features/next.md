---
title: "मर्यादेवर पुढे चालू ठेवणे"
description: "खाते वापर मर्यादेला पोहोचले की ccam next --continue संभाषण दुसऱ्या खात्यावर नेते, /ccam:switch ते पुढे सोपवते आणि --fallback -p रन पुन्हा चालवते."
updated: 2026-12-15
order: 4
translation: machine
sourceHash: "35e434494015"
---

वापर मर्यादेमुळे Claude Code थांबले की तुम्ही रीसेटची वाट पाहू शकता, किंवा लगेच तुमच्या दुसऱ्या खात्याने काम पुढे चालू ठेवू शकता. यासाठी ccam मध्ये चार मार्ग आहेत:

- `ccam next --continue` या फोल्डरमधील शेवटचे संभाषण दुसऱ्या खात्याने उघडते, दोन्ही खाती इतिहास शेअर करत असोत वा नसोत ([खाली](#continue)). नुसते `ccam next` पुढच्या खात्याने नवीन सत्र उघडते.
- Claude Code मध्ये, मर्यादेमुळे सत्र थांबले की [ccam plugin](#inside-claude-code) तुम्हाला तसे सांगते, आणि `/ccam:switch` संभाषण दुसऱ्या खात्याकडे सोपवते.
- [आपोआप खाते बदलणे](/features/auto-switch) चालू असेल (Linux आणि macOS), तर Claude Code ने मर्यादेवर थांबवलेले interactive सत्र ccam स्वतःच दुसऱ्या खात्यावर हलवते.
- `claude -p` चालवणाऱ्या स्क्रिप्टसाठी `ccam --fallback` तीच कमांड दुसऱ्या खात्याने पुन्हा चालवते ([खाली](#run-again-at-the-limit)).

## वापर

### पुढच्या खात्यावर जाणे

```sh
ccam next
```

`ccam next` पुढच्या खात्याने Claude Code चे नवीन सत्र सुरू करते. पुढचे खाते म्हणजे क्रमांकाच्या क्रमाने, किंवा `use_priority = true` असेल तर [प्राधान्याच्या](/docs/account-selection#priority) क्रमाने, तुम्ही शेवटी वापरलेल्या खात्यानंतर येणारे लॉग इन असलेले खाते. ccam हा बदल standard error वर `→ <from> → <to>` असा छापते, आणि मग `ccam <name>` प्रमाणेच नवीन खात्याने Claude Code सुरू करते. `<from>` म्हणजे तुम्ही शेवटी वापरलेले खाते; `--continue` असेल तर संभाषण ज्या खात्याचे आहे ते खाते.

**Team आणि Enterprise सीट्स.** ccam आपोआप खाते निवडते तेव्हा (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, डॅशबोर्डमधील `n` आणि तुम्ही चालू केल्यानंतर [`auto_switch`](/features/auto-switch)) ते एकाच Claude Team किंवा Enterprise संस्थेतील एका सीटवरून दुसऱ्या सीटवरही जाते. यामुळे Anthropic च्या अटींचे उल्लंघन होऊ शकते. यावर अवलंबून राहण्याआधी [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) वाचा आणि तुमच्या संस्थेकडे व Anthropic कडे खात्री करून घ्या.

### सर्वात जास्त जागा असलेले खाते निवडणे

```sh
ccam next --auto
ccam next --auto --max-usage 80
ccam next --auto --strategy balance
```

`--auto` हे `ccam usage` प्रमाणेच सगळ्या खात्यांचा वापर एकाच वेळी विचारते, आणि 100% वर असलेली खाती वगळून सर्वात जास्त जागा असलेले लॉग इन खाते निवडते ([कसे](/docs/account-selection#choosing-by-usage)). अशा वेळी `→` ओळ निवडीचे कारणही सांगते. खात्यांचा क्रम कसा लागतो ते हे दोन पर्याय बदलतात:

- `--max-usage <1-100>`: या वापराच्या खाली असलेली खाती आधी येतात; बाकीची खाती फक्त त्याखाली एकही खाते नसेल तेव्हाच. हा पर्याय नसेल तर `config.toml` मधील `auto_max_usage` लागू होते, तेही नसेल तर 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom` सर्वात कमी 5 तासांच्या वापरापासून 3 अंकांच्या आत असलेल्या खात्यांपैकी सर्वात कमी साप्ताहिक वापराचे खाते घेते, `expiring` ज्याची 5 तासांची window सर्वात आधी रीसेट होते ते खाते, `expiring-weekly` ज्याचा आठवडा सर्वात आधी रीसेट होतो ते खाते, आणि `balance` दिवसाला सर्वात जास्त साप्ताहिक कोटा शिल्लक असलेले खाते ([पद्धती](/docs/account-selection#choosing-by-usage)). हा पर्याय नसेल तर `auto_strategy` लागू होते, तेही नसेल तर `headroom`.

```sh
ccam next --auto --cross-org
ccam next --auto --wait
```

- `--cross-org`: दुसऱ्या संस्थेची खातीही निवडा. हा पर्याय नसेल आणि `cross_org = true` नसेल, तर ccam तुम्ही सोडत असलेल्या खात्याच्या संस्थेतच राहते ([संस्था](/docs/account-selection#staying-in-one-organization)).
- `--wait[=<duration>]`: कोणत्याही खात्यात जागा नसेल तर code 75 ने बाहेर पडण्याऐवजी पहिले खाते रीसेट होण्याची वाट पाहा. ccam जास्तीत जास्त 5 तास, किंवा तुम्ही दिलेल्या वेळेपर्यंत (`--wait=2h`) वाट पाहते. मूल्य `=` नंतर लिहायचे: `--wait 2h` दिले तर ccam ते नाकारते आणि `--wait takes its value after '=': --wait=2h` अशी सूचना देते ([तपशील](/docs/account-selection#when-no-account-has-room)).

हे चारही पर्याय फक्त `--auto` सोबतच चालतात.

### संभाषण पुढे चालू ठेवणे

```sh
ccam next --continue
ccam next -c --auto
ccam next -c --brief
```

`--continue` (`-c`) नवीन सत्राऐवजी या फोल्डरमधील शेवटचे संभाषण नवीन खात्यावर उघडते, दोन्ही खाती इतिहास शेअर करत असोत वा नसोत. `--auto` सोबत दिले तर संभाषण सर्वात जास्त जागा असलेल्या खात्यावर जाते. ccam संभाषण कसे शोधते आणि दुसऱ्या खात्यावर कसे नेते, ते खालच्या [`--continue`](#continue) भागात दिले आहे.

`--brief` फक्त `--continue` सोबतच चालते. यात नवीन खाते संपूर्ण संभाषण पुन्हा उघडत नाही, तर मागच्या संभाषणाचा ccam ने लिहिलेला सारांश घेऊन नवे संभाषण सुरू करते. त्यामुळे नवीन खात्याला संपूर्ण संभाषण पुन्हा वाचावे लागत नाही ([`--brief`](#brief)).

### Claude Code ला पर्याय देणे

```sh
ccam next -c --auto --dsp
ccam next -c --auto -- --model opus
```

`--dsp` Claude Code ला `--dangerously-skip-permissions` सह सुरू करते, जणू तो पर्याय तुम्ही `--` नंतर दिला असता. `ccam <name>` नावानंतरचे सगळे जसेच्या तसे पुढे देते, पण `ccam next` आपले आर्ग्युमेंट्स स्वतः वाचते. म्हणून `--model` सारखे Claude Code चे इतर पर्याय `--` नंतर लिहा; ccam ते न बदलता `claude` ला देते. `--continue` असेल तर `--resume` चे आर्ग्युमेंट्स त्यांच्या आधी येतात. `--` लिहिले नाही तर ccam `ccam: unknown flag: --model` असे सांगून थांबते.

### निवड आधी पाहणे

```sh
ccam --dry-run next --auto
```

`--dry-run` हे `→ <from> → <to>` आणि ccam चालवणार असलेली कमांड लाइन छापते. ते Claude Code सुरू करत नाही आणि सुरू केल्याची नोंदही करत नाही, त्यामुळे आळीपाळी पुढे सरकत नाही. सोबत `--continue` असेल, तर कोणते संभाषण पुढे चालू ठेवले जाईल तेही ते सांगते:

```console
$ ccam --dry-run next --auto --continue
→ personal → work (12% of its 5 hours used, the least)
  continuing "Fix the flaky tests" (about 182k tokens); work does not share personal's history, so Claude Code copies it into work
CLAUDE_CONFIG_DIR=/home/you/.local/share/ccam/profiles/work CCAM_PROFILE=work /usr/local/bin/claude --resume /home/you/.local/share/ccam/profiles/personal/projects/-home-you-code-app/4f1c….jsonl --fork-session
```

## हे कसे काम करते

ccam मधून Claude Code सुरू केले की ccam ती वेळ `~/.local/state/ccam/last-used/<name>` मध्ये लिहिते. तुम्ही शेवटी कोणते खाते वापरले ते `ccam next` या फाइल्स वाचून ठरवते.

1. ccam वापरता येणारे लॉगिन असलेल्या खात्यांची यादी करते. असे लॉगिन म्हणजे `.credentials.json` मध्ये, किंवा macOS वर Keychain मध्ये, असलेले Claude लॉगिन; ते पूर्णपणे कालबाह्य झालेले नसावे आणि Claude Code ने काढून टाकलेले नसावे. API key वापरणाऱ्या खात्यांना प्लॅनच्या मर्यादा नसतात, म्हणून ccam ती कधीच निवडत नाही.
2. `--auto` नसेल तर ccam आळीपाळीने निवडते: तुम्ही शेवटी वापरलेल्या खात्यानंतर, क्रमांकाच्या क्रमाने येणारे पुढचे लॉग इन असलेले खाते घेते; `use_priority = true` असेल तर प्राधान्याच्या क्रमाने, मग क्रमांकानुसार. `--continue` असेल तर सुरुवात संभाषण असलेल्या खात्यापासून होते, आणि `cross_org = true` नसेल तर ccam त्याच खात्याच्या संस्थेत राहते.
3. `--auto` असेल तर ccam `ccam usage` प्रमाणेच सगळ्या खात्यांचा वापर एकाच वेळी विचारते, आणि सर्वात जास्त जागा असलेले खाते घेते; `use_priority = true` असेल तर, जागा असलेल्या खात्यांपैकी फक्त सर्वात कमी प्राधान्य संख्या असलेली खाती विचारात घेतली जातात. 100% वर असलेली खाती, दुसऱ्या संस्थेची खाती (`--cross-org` नसेल तर) आणि त्याच Claude खात्यात लॉग इन असलेले फोल्डर ccam यातून वगळते.
4. मग ccam निवडलेले खाते अगदी `ccam <name>` प्रमाणेच सुरू करते: खात्याच्या लिंक तपासते, MCP शेअरिंग लागू करते, सत्राची नोंद करते आणि स्वतःच्या जागी Claude Code चालवते ([खाते बदलणे](/features/launch)).

हे दोन्ही नियम, ते बदलणाऱ्या सेटिंग्जसह (`auto_max_usage`, `auto_strategy`, `cross_org`, `use_priority`), [ccam खाते कसे निवडते](/docs/account-selection) मध्ये टप्प्याटप्प्याने समजावले आहेत. कोणत्याही खात्यात जागा नसेल तेव्हा काय होते तेही तिथे आहे: ccam code 75 ने बाहेर पडते, किंवा `--wait` असेल तर पहिल्या रीसेटची वाट पाहते.

### --continue

1. ccam प्रत्येक खात्यात या फोल्डरचे शेवटचे संभाषण शोधते: `projects/<folder>/` मधील `<session>.jsonl` फाइल्सपैकी ज्या फाइलमध्ये सर्वात नवीन prompt किंवा उत्तर आहे ती. इथे फोल्डरचे नाव Claude Code ठेवते तसेच असते: कामाच्या फोल्डरचा पाथ, लिंक सोडवून, आणि अक्षर किंवा अंक नसलेले प्रत्येक चिन्ह `-` ने बदलून. ज्या सत्रांत prompt किंवा उत्तर नाही ती सत्रे ccam वगळते, उदाहरणार्थ फक्त `/mcp`, `/usage` किंवा `/status` चालवलेले सत्र, किंवा रिकामी फाइल. एखाद्या सत्राने नोंद ठेवली असेल (वापर मर्यादेमुळे किंवा `/ccam:switch` मुळे, खाली पाहा) आणि त्यानंतर 2 मिनिटांहून जास्त वेळाने कोणत्याही संभाषणात prompt किंवा उत्तर आले नसेल, तर ccam त्याऐवजी नेमके तेच सत्र वापरते. `/exit` करताना Claude Code ज्या ओळी लिहिते त्या यात मोजल्या जात नाहीत.
2. संभाषण ज्या खात्याचे आहे त्या खात्यावरून तुम्ही निघता, आणि ccam नवीन खाते वर सांगितल्याप्रमाणेच निवडते: `cross_org = true` (किंवा `--auto` सोबत `--cross-org`) नसेल तर त्याच संस्थेतून. तो इतिहास अनेक खाती शेअर करत असतील, तर खात्यांच्या `.claude.json` नुसार (`lastSessionId`) हे संभाषण शेवटी ज्या खात्याने चालवले, त्या खात्याचे ते मानले जाते; नाहीतर शेवटी वापरलेल्या खात्याचे.
3. नवीन खाते तो इतिहास शेअर करत असेल (तोच गट फोल्डर), तर ccam `claude --resume <session id>` सुरू करते, म्हणजे नेमके तेच संभाषण (`--continue` ने फोल्डरमधील जे सर्वात नवीन असेल ते उघडले असते).
4. नाहीतर ccam `claude --resume <the conversation's file> --fork-session` सुरू करते: Claude Code संपूर्ण संभाषण नवीन session ID सह नवीन खात्याच्या स्वतःच्या इतिहासात कॉपी करते, आणि मूळ संभाषण आहे तसेच राहते. त्यानंतर नवीन खात्यातील `--continue` ला ते सापडते.
5. तुम्ही `--` नंतर `--agent` दिला नसेल, तर संभाषण ज्या agent म्हणून चालते तो agent सुद्धा ccam पुढे देते. हा agent म्हणजे फोल्डरच्या `.claude/settings.local.json` किंवा `.claude/settings.json` मधील, किंवा खात्याच्या `settings.json` मधील `agent` सेटिंग; ती नसेल तर संभाषणातील शेवटची `agent-setting` ओळ ज्याचे नाव सांगते तो agent. संभाषण कॉपी करताना (पायरी 4) Claude Code agent परत आणत नाही; त्यामुळे Claude Code आपल्या डीफॉल्ट agent म्हणून, सगळ्या tools सह, पुढे गेले असते. नवीन खाते जुन्या खात्याचे agents, plugins आणि सेटिंग्ज शेअर करत नसेल (म्हणजे गटामार्फत तेच `agents` आणि `plugins` फोल्डर आणि तीच `settings.json` नसेल), तर ccam बदलाबद्दलच्या ओळीनंतर आणखी एक ओळ जोडते: `work does not share personal's agents, plugins and settings, so it may not have agent "reviewer" or may define it differently: the conversation may go on without that agent's tool limits`.

संभाषण किती मोठे आहे ते ccam सांगते, कारण नवीन खाते पहिले उत्तर देताना ते सगळे पुन्हा वाचते. prompt cache दोन संस्थांमध्ये कधीच शेअर होत नाही, आणि प्रत्येक वैयक्तिक प्लॅनची स्वतःची वेगळी संस्था असते. म्हणून दोन्ही खाती वेगवेगळ्या संस्थांची असतील, तर ccam `prompt caches are not shared between organizations, so the first reply reads it all again` असेही जोडते. जुने खाते ज्या MCP सर्व्हरमध्ये साइन इन आहे त्यांपैकी काहींमध्ये नवीन खाते साइन इन नसेल, तर ccam त्यांची नावे सांगते: `work is not signed in to MCP servers that personal is signed in to: linear (sign in with /mcp there; sign-ins are not shared)`. गटात `history` शेअर केले तर ही कॉपी टळते, संभाषण एकच राहते, आणि `/rewind` ज्या checkpoints वरून कोड परत आणते ते (`file-history/`) सुद्धा शेअर होतात.

### --brief

`--continue` संपूर्ण संभाषण पुन्हा उघडते, आणि नवीन खाते पहिले उत्तर देताना ते सगळे पुन्हा वाचते. `ccam next --continue --brief` त्याऐवजी नवीन संभाषण सुरू करते. त्याची सुरुवात जुन्या संभाषणाच्या सारांशाने होते, आणि हा सारांश ccam कोणत्याही मॉडेलला न विचारता स्वतः लिहिते:

```console
$ ccam next --auto --continue --brief
→ personal → work (12% of its 5 hours used, the least)
  starting a new conversation with ccam's summary of "Fix the flaky tests" instead of resuming it (about 182k tokens)
  summary (6k characters): /home/you/.local/state/ccam/brief/4f1c….md
```

सारांशात पुढील गोष्टी याच क्रमाने असतात, पण सांगण्यासारखे काही असेल तरच:

1. संभाषणाचे शीर्षक;
2. पूर्ण संभाषण असलेल्या फाइलचा पाथ, म्हणजे एखादा तपशील हवा असेल तेव्हा Claude त्यात शोधू शकेल;
3. तुमची पहिली विनंती, विनंत्या चारपेक्षा जास्त असतील तर;
4. Claude Code ने शेवटच्या वेळी संभाषण compact करताना लिहिलेला सारांश;
5. तुमच्या शेवटच्या चार विनंत्या, `!` कमांड आणि स्लॅश कमांड तुम्ही टाइप केल्या होत्या तशाच;
6. Claude चे शेवटचे उत्तर;
7. कामांची यादी (todo list);
8. Claude ने सर्वात शेवटी बदललेल्या 10 फाइल्स;
9. फोल्डरचे `git status --short --branch`, 800 अक्षरांपर्यंत.

कामांच्या यादीत जास्तीत जास्त 10 कामे राहतात: ccam आधी पूर्ण झालेली कामे काढते, मग सगळ्यात लांबच्या पुढच्या पायऱ्या; त्यामुळे चालू पायरी आणि तिच्या लगेच पुढच्या पायऱ्या राहतात. लांब भाग ccam मधोमध कापते, आणि संपूर्ण सारांश 16,000 अक्षरांच्या आत राहतो.

ccam हा सारांश `~/.local/state/ccam/brief/<session>.md` म्हणून साठवते; ही फाइल फक्त तुम्हीच वाचू शकता. पुढच्या `--brief` च्या वेळी ccam 7 दिवसांपेक्षा जुने सारांश काढून टाकते. Claude Code एका prompt ने सुरू होते, आणि त्या prompt मध्ये उल्लेख केलेली फाइल जोडते: `Read @"<the summary>", the summary ccam wrote of my earlier Claude Code conversation, which is not loaded here. Then reply with one or two sentences on where the work stands, and wait for my next message.` तुम्ही `--` नंतर prompt दिला, तर तो शेवटच्या वाक्याची जागा घेतो (`Then: <your prompt>`), आणि `--` नंतरचे तुमचे इतर पर्याय त्यानंतर येतात.

Claude Code फाइलचा उल्लेख `"` वर संपवते आणि `#` वर कापते. म्हणून सारांशाच्या पाथमध्ये यांपैकी एखादे चिन्ह असेल, तर ccam कामाच्या फोल्डरपासूनचा relative पाथ वापरून त्याचा उल्लेख करते. त्या पाथमध्येही असे चिन्ह असेल, तर prompt फक्त फाइलचे नाव सांगतो, आणि Claude ती फाइल आपल्या Read tool ने वाचते. फाइल कामाच्या फोल्डरच्या बाहेर असल्यामुळे Read tool आधी परवानगी विचारते (Manual mode मधील `-p` रनमध्ये Claude Code फाइल वाचू देत नाही, आणि Claude सारांशाशिवाय पुढे जाते).

`ccam --dry-run next --continue --brief` सारांश छापते आणि काहीच साठवत नाही. जुने संभाषण आहे तसेच राहते, आणि नवीन संभाषणाला फक्त सारांशात असलेलेच माहीत असते. म्हणून इथवर कसे पोहोचलात याच्या प्रत्येक तपशीलापेक्षा पुढचे काम जास्त महत्त्वाचे असेल, तर `--brief` वापरा. `--continue` शिवाय ccam `--brief works with --continue` असे सांगून थांबते. ccam ला संभाषण वाचता आले नाही, किंवा त्यात सारांश करण्यासारखे काहीच सापडले नाही, तर ते थांबते आणि `--brief` शिवाय `ccam next --continue` चालवल्यास संपूर्ण संभाषण पुन्हा उघडते असे सांगते. [relay](#relay) आणि [`auto_switch`](#auto-switch) नेहमी संपूर्ण संभाषणच पुन्हा उघडतात. Claude Code चा स्वतःचा `--brief` पर्याय त्याच्या इतर पर्यायांप्रमाणेच `--` नंतर लिहा.

## Claude Code मध्ये

[ccam plugin](/docs/install#claude-code-plugin) दोन hooks जोडते (Claude Code 2.1.78 किंवा नंतरची आवृत्ती):

- Claude चे उत्तर वापर मर्यादेमुळे थांबले की पहिला hook संभाषणाची नोंद करतो, आणि desktop सूचना दाखवू शकणाऱ्या टर्मिनलमध्ये (iTerm2, WezTerm, Windows Terminal, kitty, Ghostty) अशी सूचना दाखवतो: ``ccam: work hit its 5-hour limit (resets 3:45pm). `ccam next --continue` continues the conversation on another account.``

  Claude Code वापर मर्यादा मानत असलेला प्रत्येक संदेश हा hook ओळखतो: 5 तासांची, साप्ताहिक, साधी आणि मॉडेलची मर्यादा (`You've hit your session limit`, `You've hit your limit`, आणि मॉडेलच्या मुभेसाठी `You've reached your …`), usage credits आणि खर्चाच्या मर्यादा, आणि खाते थांबवणारी संस्था.

  Claude Code ने नाकारलेली विनंती संभाषणात लिहिली असेल, तर hook भरलेली window तिच्या रीसेटपर्यंत नोंदवूनही ठेवतो ([मर्यादेची नोंद](/features/usage#the-limit-record)). संस्थेने लावलेला थांबा मात्र hook नोंदवत नाही, कारण संस्थेचे admins तो कधीही उठवू शकतात. सर्व्हरचे थोड्या वेळाचे throttling किंवा API key ची rate limit ही वापर मर्यादा नाही, म्हणून hook त्यांना हात लावत नाही; कोणी समोर नसताना चालणाऱ्या सत्रांनाही (`-p` रन आणि पार्श्वभूमीतील सत्रे) नाही. मुख्य संभाषण फक्त त्याची वाट पाहत असले तरी, subagent किंवा workflow agent वापर मर्यादेवर थांबला तर तो त्याच्या सत्राचाच थांबा मानला जातो. Claude Code ती नाकारलेली विनंती सत्राच्या `subagents` फोल्डरमधील त्या agent च्या स्वतःच्या फाइलमध्ये लिहिते, आणि hook ती तिथून वाचतो. अनेक agents एकाच वेळी थांबले, तर सत्रासाठी एकच नोंद आणि एकच सूचना येते.

  Claude Code 2.1.234 आणि नंतरच्या आवृत्त्या सत्रातच थांबून राहतात, आणि 5 तासांची मर्यादा रीसेट झाली की आपोआप पुढे सुरू होतात. सूचना तुम्हाला त्याऐवजी खाते बदलण्याचा पर्याय देते, आणि [`auto_switch`](/features/auto-switch) चालू असेल (Linux आणि macOS), तर दुसऱ्या खात्यात जागा असताना ccam स्वतः खाते बदलते. काम पुढे घेऊ शकेल असे दुसरे खाते नसेल, म्हणजे त्याच Team किंवा Enterprise संस्थेचे दुसरे खाते नसेल किंवा दुसरा वैयक्तिक प्लॅन नसेल (`cross_org` चालू असेल तर इतर कोणतेही Claude खाते चालते), तर सूचनेचा शेवट त्याऐवजी `You have no other personal plans, so ccam cannot move this conversation.` किंवा `You have no other accounts in Acme, so ccam cannot move this conversation.` असा होतो.
- `/ccam:switch [account]` संभाषणाची नोंद करते, आणि कोणतीही विनंती न पाठवता तिथेच थांबते. मग `/exit` टाइप करा आणि `ccam next --continue` चालवा, म्हणजे संभाषण तुम्ही नाव दिलेल्या खात्यावर (किंवा पुढच्या खात्यावर) पुढे चालू होईल. अजून एकही संभाषण नसलेल्या सत्रात ही कमांड पुढे चालू ठेवण्यासारखे काहीच नाही असे सांगते. ती फक्त तुम्ही टाइप केल्यावरच चालते: plugin 0.3.2 पासून Claude `/ccam:switch` चालवू शकत नाही, आणि Claude ने शेड्यूल केलेले काम (CronCreate, ScheduleWakeup किंवा `.claude/scheduled_tasks.json`) ही कमांड Claude ला साध्या मजकुराच्या रूपात देते.

  तुम्ही नाव दिलेले खाते संभाषणाच्या संस्थेबाहेरचे असेल (दुसऱ्या Team किंवा Enterprise संस्थेची सीट, सीटच्या जागी वैयक्तिक प्लॅन किंवा उलट, किंवा कोणत्याही बाजूला API key खाते), तर `cross_org` काहीही सांगो, `ccam next --continue` आधी विचारते: `ccam: /ccam:switch named home, a personal plan, but this conversation is on work, a Claude Team seat in Acme. Move it to home? [y/N]`. तुम्ही खात्याचे नाव दिले नाही तर ccam स्वतः खाते निवडते, आणि `cross_org = true` असेल तर ते दुसऱ्या संस्थेचेही असू शकते. अशा खात्यावर नेण्यापूर्वीही ccam हाच प्रश्न विचारते: `ccam: the account picked for /ccam:switch is home, a personal plan, …`. फक्त `y` किंवा `yes` दिले तरच संभाषण हलते; Linux आणि macOS वर प्रश्नापूर्वी टाइप केलेल्या कळा ccam आधी टाकून देते. इतर कोणतेही उत्तर दिले, किंवा विचारायला टर्मिनलच नसेल, तर संभाषण आणि नोंद आहेत तिथेच राहतात: ``the conversation stays on work, a Claude Team seat in Acme: it moves to home, a personal plan, only when you answer yes on a terminal. `ccam next --continue` asks again, and `ccam work --resume <session id>` continues it as work`` (ccam ने स्वतः खाते निवडले असेल, तर `ccam next --continue` पुन्हा निवड करते). आपोआप होणाऱ्या निवडींप्रमाणेच, ज्या खात्याची संस्था ccam ला ओळखता येत नाही ते कोणत्याही खात्याशी जुळते.

ही नोंद `~/.local/state/ccam/handoff/<account>/<session>.json` मध्ये राहते, प्रत्येक सत्रासाठी एक फाइल. त्यामुळे एकाच खात्याची दोन सत्रे एकमेकांची नोंद कधीच पुसून टाकत नाहीत. ccam नोंद 12 तास ठेवते, आणि पुढचे सत्र सुरू होणार असताना एकदाच वापरते; सुरू करणे अयशस्वी झाले तर ती पुढच्या प्रयत्नासाठी राहते. नोंद सत्र ज्या फोल्डरमध्ये सुरू झाले त्याच फोल्डरची असते, Claude Code च्या शेलमध्ये `cd` केले तरीही. `ccam rename` नोंदीतील नावे अद्ययावत करते. नोंदीत नाव असलेले खाते त्यानंतर काढून टाकले असेल, तर ccam तसे सांगते आणि नेहमीप्रमाणे खाते निवडते.

### Relay

`config.toml` च्या सुरुवातीला `relay = true` असेल, तर ccam स्वतःच्या जागी Claude Code न चालवता interactive सत्रांसोबत चालू राहते, आणि `/ccam:switch` नंतर त्या सत्राचे संभाषण स्वतःच पुढे चालू ठेवते (दुसऱ्या सत्राने ठेवलेल्या नोंदीवर ते काहीच करत नाही): hook Claude Code बंद करतो, आणि ccam त्या सत्राच्या नोंदीसह `ccam next --continue` चालवते. खात्याचे नाव दिले नसेल तर संभाषणाचे मॉडेल हिशोबात धरून ccam सर्वात जास्त जागा असलेले खाते घेते. `cross_org = true` मुळे ते दुसऱ्या संस्थेचे खाते ठरत असेल, तर संभाषण तिथे हलवण्यापूर्वी ccam वरचा प्रश्न विचारते. Windows वर hook Claude Code बंद करू शकत नाही: `/exit` टाइप करा, म्हणजे ccam संभाषण पुढे चालू ठेवेल. संभाषणाच्या संस्थेबाहेरच्या खात्यासाठीही hook Claude Code बंद करत नाही. तो `ccam: type /exit; ccam then asks whether to continue this conversation on home, a personal plan (work is a Claude Team seat in Acme).` असे सांगतो, आणि तुम्ही `/exit` टाइप केल्यावर ccam वरचा प्रश्न विचारते. यासाठी प्रत्येक सत्रामागे वाट पाहणारी एक ccam process लागते, म्हणूनच relay डीफॉल्टनुसार बंद असतो.

संभाषण पुन्हा उघडल्याने ज्या गोष्टी परत येत नाहीत, त्या relay ने पुढे नेलेल्या सत्रात कायम राहतात: `--add-dir`, `--mcp-config`, tools च्या याद्या, `--settings`, `--plugin-dir` आणि system prompt चे पर्याय यांसारखे पर्याय, संभाषणाचा permission mode, सत्राचा effort level आणि संभाषण ज्या agent म्हणून चालते तो agent ([`--continue`](#continue) पाहा). `--model` आणि `--name` Claude Code स्वतःच संभाषणातून परत आणते. बाकी सगळ्यांची (`--worktree`, `--debug`, `--remote-control`, ccam ला माहीत नसलेले पर्याय) नावे ccam `ccam: not carried over: …` या ओळीत सांगते. हा बदल शेअर केलेल्या इतिहासाबद्दलचा प्रश्न कधीच विचारत नाही, आणि तो चालू असताना तुम्ही टाइप केलेले ccam टाकून देते. तो एकच प्रश्न विचारतो, आणि तोही दुसऱ्या संस्थेच्या खात्यावर जाण्यापूर्वीच.

`/ccam:switch` ने सांगितल्याप्रमाणेच Claude Code बंद झाले, तरच relay संभाषण पुढे चालू ठेवतो. तुम्ही आधीच `/exit` टाइप केले, Claude Code बंद होत असताना Ctrl+C दाबले, किंवा ccam ला hangup किंवा दुसरा signal मिळाला, तर नाही; टर्मिनलच बंद झाला असेल तरीही नाही. अशा वेळी नोंद राहते, आणि नंतर `ccam next --continue` संभाषण पुढे चालू ठेवते. ccam च्या जुन्या आवृत्तीच्या relay खाली सुरू झालेले सत्र, किंवा कोणी समोर नसताना चालणारे सत्र (`-p` रन आणि पार्श्वभूमीतील सत्रे), hook बंद करत नाही; त्याऐवजी अशा सत्राला `/exit` चा संदेश मिळतो. `claude remote-control` relay शिवाय चालते.

### `auto_switch`

`config.toml` च्या सुरुवातीला `auto_switch = true` असेल (Linux आणि macOS), तर ccam हा बदल स्वतः करते: Claude Code ने interactive सत्र वापर मर्यादेवर थांबवले आणि त्याच प्रकारच्या दुसऱ्या खात्यात जागा असली की plugin चा hook Claude Code बंद करतो, आणि `/ccam:switch` नंतर [relay](#relay) करतो तसेच ccam संभाषण त्या खात्यावर पुढे चालू ठेवते. हे वैशिष्ट्य डीफॉल्टनुसार बंद आणि प्रायोगिक आहे, आणि ते चालू केल्याने [तुमच्या प्लॅनच्या अटींचे](/features/auto-switch#anthropic-s-terms) उल्लंघन होऊ शकते. ते कसे चालू करायचे, ते सत्र केव्हा हलवते, सत्र हलवण्याची किंमत काय, ते काय कधीच करत नाही, आणि Anthropic च्या अटी काय सांगतात, हे [आपोआप खाते बदलणे](/features/auto-switch) मध्ये दिले आहे.

## मर्यादेवर पुन्हा चालवणे

`ccam next` थांबलेल्या interactive सत्रासाठी आहे. स्क्रिप्टमधले किंवा शेड्यूल केलेल्या कामातले `claude -p` सारखा non-interactive रन तुमची वाट पाहू शकत नाही. म्हणून खात्याच्या नावाआधी `--fallback` दिले की ccam त्या रनसाठी खाते बदलते:

```sh
ccam --fallback work -p "fix the failing tests" --output-format json
ccam --fallback -p "summarise" < notes.txt
ccam run --fallback work -p "review the diff"
```

दुसऱ्या ओळीप्रमाणे खात्याचे नाव दिले नाही, तर पहिला प्रयत्न फोल्डरच्या खात्याने किंवा डीफॉल्ट खात्याने होतो. `ccam run --fallback work` हे `ccam --fallback work` चे लांब रूप आहे.

```console
$ ccam --fallback personal -p "summarise" < notes.txt
ccam: personal reached its usage limit; running the command again as work
Summary: …
```

1. `--fallback` फक्त `-p` किंवा `--print` सोबतच चालते; नाहीतर ccam थांबते आणि `ccam next --auto --continue` वापरायला सांगते.
2. pipe मधून येणारे standard input ccam एकदाच, 10 MiB पर्यंत, वाचते आणि प्रत्येक प्रयत्नाला देते. Claude Code प्रमाणेच ccam इनपुट सुरू होण्याची जास्तीत जास्त 3 सेकंद वाट पाहते (`--input-format stream-json` असेल तेव्हा सोडून). pipe उघडा राहिला पण त्यातून काहीच आले नाही, तर रनला इनपुट मिळत नाही, आणि ccam तसे standard error वर नोंदवते.
3. ccam `exec` न करता `claude` child process म्हणून सुरू करते, त्याचे standard output रोखून धरते, आणि standard error जसे येईल तसे पुढे जाऊ देते.
4. `claude` 0 ने बाहेर पडले, किंवा दुसऱ्या कारणाने अयशस्वी झाले, तर ccam रोखून धरलेला आउटपुट आणि exit code न बदलता पुढे देते. signal मुळे संपलेल्या रनचेही (128 पेक्षा मोठा exit code) असेच होते: त्याला थांबायला सांगितले होते, म्हणून ccam तो पुन्हा चालवत नाही.
5. Claude Code च्या संदेशात वापर मर्यादा असे म्हटले असेल ([hook](#inside-claude-code) ओळखतो त्यांपैकी कोणताही वापर मर्यादेचा संदेश, `--output-format json` किंवा `stream-json` आउटपुटमध्येही), किंवा खात्याच्या वापरात त्याची 5 तासांची, साप्ताहिक किंवा `--model` ची window 100% वर दिसत असेल (मर्यादेची नोंदही धरून), तर ccam ते अपयश वापर मर्यादेमुळे आले असे मानते.
6. मग ccam त्या प्रयत्नाचा आउटपुट टाकून देते, आणि तीच कमांड लॉग इन असलेल्या दुसऱ्या खात्याने चालवते: आधी `--auto` जे खाते निवडेल ते ([कसे](/docs/account-selection#choosing-by-usage)), मग ज्यांचा वापर विचारता येत नाही ती खाती, क्रमांकाच्या क्रमाने (`use_priority = true` असेल तर आधी प्राधान्यानुसार). 100% वर असलेली खाती ccam वगळते, API key लॉगिन असलेली खाती कधीच वापरत नाही, आणि प्रत्येक खाते जास्तीत जास्त एकदाच वापरून पाहते.
7. आर्ग्युमेंट्समध्ये `-c`, `--continue`, `-r` किंवा `--resume` असेल, तर ccam फक्त तोच इतिहास शेअर करणाऱ्या गटातील खाती वापरून पाहते, म्हणजे संभाषण सापडू शकते.
8. `--auto` प्रमाणेच ccam फक्त त्याच संस्थेची खाती वापरून पाहते (`cross_org = true` असेल तर हे बंधन राहत नाही).

ccam पुढचे खाते `--auto` च्याच नियमांनी निवडते (`auto_max_usage`, `auto_strategy`, `--model` ची window). एकही खाते उरले नाही, तर ccam शेवटच्या प्रयत्नाचा आउटपुट छापते, लॉग इन असलेल्या कोणत्याही खात्यात जागा उरली नाही असे सांगते, आणि code 75 ने बाहेर पडते. खात्याच्या नावाआधी `--wait` असेल (`ccam --fallback --wait=2h work -p …`), तर ccam त्याऐवजी पहिले खाते रीसेट होण्याची वाट पाहते, आणि मग प्रत्येक खाते पुन्हा वापरून पाहू शकते. ccam नेहमी आधी किमान एकदा वाट पाहते, त्यामुळे नुकतेच मर्यादेला पोहोचलेले खाते ते लगेच पुन्हा चालवत नाही. दिलेला कालावधी प्रत्येक वेळच्या वाट पाहण्याला नव्हे, तर रनच्या एकूण वाट पाहण्याला लागू होतो. तो मधे जागा ठेवून लिहिला (`--wait 30m`), तर ccam तो `ccam next` प्रमाणेच त्याच सूचनेसह नाकारते. Claude Code च्या आर्ग्युमेंट्सआधी `--` लिहिणे इतर कोणत्याही सुरुवातीसारखेच चालते (`ccam --fallback work -- -p …`). `ccam --dry-run --fallback work -p …` पहिल्या प्रयत्नाची कमांड छापते.

तुम्ही [`auto_switch`](/features/auto-switch) चालू केले नसेल, तर interactive सत्रांचे खाते आपोआप बदलत नाही. `ccam statusline install` केले असेल, तर 5 तासांचा किंवा साप्ताहिक वापर 90% ला पोहोचला की स्टेटस लाइनमध्ये `→ ccam next --auto --continue` येते; मात्र ccam तुमची स्वतःची स्टेटस लाइन कमांड wrap करत असेल, तर ही सूचना येत नाही ([प्रत्येक खात्याचा वापर](/features/usage)).

## सुरक्षितता आणि अपवादात्मक स्थिती

- लॉगिन नसलेली खाती ccam कधीच निवडत नाही. लॉग इन असलेले दुसरे खाते नसेल, तर नुसते `ccam next` `no logged-in account other than <name>` असे सांगून थांबते.
- `--continue` दिले आणि फोल्डरमध्ये एकही संभाषण नसेल, तर `no account has a conversation in <folder> to continue` असे दिसते.
- `--auto` सह संस्थेच्या नियमामुळे एकही खाते उरले नाही, तर `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others `` असे दिसते.
- `--auto` सह एकही खाते लॉग इन नसेल, तर `no logged-in account to pick` दिसते. प्रत्येक खाते भरलेले असेल किंवा त्याचा वापर माहीत नसेल, तर `` no account with known usage and headroom (see `ccam usage`) `` दिसते. दोन्ही वेळा exit code 75 असतो.
- `--max-usage`, `--strategy`, `--wait` आणि `--cross-org` फक्त `--auto` सोबतच चालतात, आणि 1-100 च्या बाहेरचे मूल्य किंवा अज्ञात पद्धत ccam नाकारते.
- fork करताना फक्त संभाषणाची प्रत बनते, खात्याच्या इतर गोष्टींची नाही: इतिहास शेअर केलेला नसेल, तर मूळ खात्याच्या `file-history/` मधील checkpoints नवीन खात्यात येत नाहीत.
- `--dry-run` असतानाही `--auto` नेटवर्कवर विनंत्या पाठवते. ते फक्त वाचते; token फाइल्समध्ये कधीच लिहीत नाही.
- निवडलेले खाते `ccam <name>` च्याच मार्गाने सुरू होते, त्यामुळे त्याच तपासण्या लागू होतात. तोच इतिहास शेअर करणारे दुसरे Claude Code सत्र या फोल्डरमध्ये आधीच चालू असेल तेव्हा येणारा इशाराही यात आहे.
- Claude Code प्रत्यक्ष सुरू झाले तरच ccam `last-used` लिहिते. `--dry-run` त्याला हात लावत नाही, त्यामुळे dry run ने आळीपाळी पुढे सरकत नाही.
- प्रयत्न संपेपर्यंत `--fallback` standard output रोखून धरते, त्यामुळे `--output-format stream-json` सारखा टप्प्याटप्प्याने येणारा आउटपुट शेवटी एकदम येतो. `stream-json` इनपुट टप्प्याटप्प्याने पाठवणारा आणि पुढचे पाठवण्यापूर्वी उत्तरांची वाट पाहणारा client `--fallback` वापरू शकत नाही. मर्यादा येण्यापूर्वी पहिल्या प्रयत्नाने बदललेल्या फाइल्स बदललेल्याच राहतात; पुढचा प्रयत्न prompt पुन्हा सुरुवातीपासून चालवतो.

## संबंधित

- [ccam खाते कसे निवडते](/docs/account-selection)
- [आपोआप खाते बदलणे](/features/auto-switch)
- [प्रत्येक खात्याचा वापर](/features/usage)
- [खात्यांमधील शेअरिंग](/features/share)
- [Claude Code वापर मर्यादेला पोहोचल्यावर काय करायचे](/guides/usage-limit-workflow)
