---
title: "कमांड संदर्भ"
metaTitle: "ccam कमांड संदर्भ"
description: "ccam add आणि ccam <name> पासून ccam usage, ccam next आणि ccam doctor पर्यंत, ccam च्या सगळ्या कमांड्स आणि त्यांचे पर्याय."
updated: 2026-12-27
order: 5
translation: machine
sourceHash: "f980f020b5f4"
---

कमांड प्रत्यक्ष न चालवता ती काय करेल ते पाहायचे असेल, तर कमांडच्या आधी `--dry-run` लिहा, उदाहरणार्थ `ccam --dry-run work`. Claude Code सुरू करताना (`ccam <name>`, `ccam run`, `ccam next`, `ccam agent`, `ccam attach`, `ccam ccusage`) आणि `group`, `migrate`, `folder`, `shortcut`, `pick`, `config`, `update`, `uninstall` आणि `doctor --fix` सोबत हे चालते. `list`, `usage`, `share` आणि `ext` सारख्या फक्त वाचणाऱ्या कमांड्स हा पर्याय स्वीकारतात, आणि तशाही त्या काहीच बदलत नाहीत. `group rename` सह बाकीच्या कमांड्स हा पर्याय दिला तर चालत नाहीत, तो नाकारतात.

<!-- commands -->

## खाती जोडणे आणि काढणे

- `ccam add` विझार्ड उघडते: नाव, साइन-इन, गट आणि शॉर्टकट.
- `ccam add work --group default --group team` विझार्डशिवाय `work` जोडते आणि ते दोन्ही गटांमध्ये ठेवते.
- `ccam add side --shortcut ccside` खाते जोडण्यासोबतच `side` सुरू करणारी `ccside` ही कमांडही तयार करते.
- `ccam add ci --no-login` साइन इन न करता `ci` तयार करते; नंतर `ccam login ci` ने साइन इन करा.
- `ccam add gw --api --base-url https://llm.example.com --auth bearer --key-from env:GW_KEY` Claude लॉगिनऐवजी API key वापरणारे खाते जोडते. ccam प्रत्येक सुरुवातीला key वाचते आणि ती कधीच साठवत नाही ([API key खाती](/features/api)).
- `ccam add ci --token-from env:CLAUDE_TOKEN_CI` `claude setup-token` च्या token ने साइन इन करणारे खाते जोडते; ते token त्याचप्रमाणे प्रत्येक सुरुवातीला वाचले जाते ([Setup-token खाती](/features/api#setup-token-accounts)).
- `ccam login --expired` ज्या खात्यांचे लॉगिन आता चालत नाही (Claude Code ने काढून टाकलेले लॉगिनही यात येतात), त्या प्रत्येक खात्यात एकामागून एक साइन इन करते.
- `ccam logout side` `side` ला लॉग आउट करते, आणि लॉगिनसोबत MCP साइन-इनही जाणार असतील तर आधी विचारते.
- `ccam rename work job` `work` चे नाव `job` करते. macOS वर फोल्डरचे नाव तसेच राहते, कारण Keychain लॉगिन फोल्डरच्या पाथखाली ठेवते.
- `ccam remove side` आधी विचारते. खाते व्यवस्थापित असेल (म्हणजे त्याचा फोल्डर ccam ने तयार केला असेल, `ccam import` ने नोंदवलेला नसेल) तर ते लॉग आउट करते, पण दुसऱ्या खात्याकडे तेच लॉगिन असेल तर नाही. मग त्याचा फोल्डर `~/.local/share/ccam/trash` मध्ये हलवते. इम्पोर्ट केलेले खाते काढले तर ते त्याच्या गटांमधून बाहेर पडते, आणि शेअर केलेल्या प्रत्येक आयटमची प्रत त्याच्या फोल्डरमध्ये राहते.
- `ccam import ~/.claude-old --name old` तुमच्याकडे आधीपासून असलेला फोल्डर आहे त्या जागीच `old` या नावाने नोंदवते; ccam कधीच लॉगिन हलवत किंवा कॉपी करत नाही.

फोल्डर न देता `ccam import` चालवले तर ते `~/.claude` आणि `~/.claude-*` शोधते आणि प्रत्येकाबद्दल विचारते. एखादा फोल्डर नोंदवता आला नाही तर ccam `Skipped <path>: <reason>` असे कळवते, आणि बाकीचे फोल्डर नोंदवते. एखाद्या फोल्डरचे नाव आधीच वापरात असेल, तर तो फोल्डर `ccam import <folder> --name <name>` ने स्वतंत्रपणे इम्पोर्ट करा.

एखाद्या खात्याने Claude Code चालू असताना, ते कसेही सुरू केलेले असो (पार्श्वभूमीतील सत्रांसह), `ccam rename`, `ccam remove` आणि `ccam group` कमांड्स ते खाते बदलायला नकार देतात. आधी ते सत्र बंद करा. गटातील बदल अपूर्ण असतानाही त्या नकार देतात: ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.

`ccam list --json` प्रत्येक खाते त्याचा क्रमांक, शॉर्टकट, ईमेल आणि फोल्डरसह छापते. त्यातील `groups` ॲरेमध्ये खात्याचे गट असतात, आणि `share` ऑब्जेक्ट प्रत्येक आयटम (`mcp`, `settings`, `memory`, `extensions`, `history`) कोणत्या गटातून येतो ते सांगतो; गटातून येत नसेल तर `local`.

## Claude Code सुरू करणे

`ccam <name|number> [arguments]` त्या खात्याने Claude Code सुरू करते. नावानंतरचे आर्ग्युमेंट ccam वाचत नाही; ते त्याच क्रमाने `claude` ला देते, आणि standard input, exit code आणि signals अगदी `claude` प्रमाणेच वागतात. नावानंतर `--` लिहिणे ऐच्छिक आहे.

खात्याचे नाव न देता फक्त आर्ग्युमेंट देऊन `ccam` चालवले (उदा. `ccam -p "summarise"`), तर ते सध्याच्या फोल्डरसाठी ठरवलेले खाते वापरते; असे खाते नसेल तर डीफॉल्ट खाते:

- `ccam folder work ~/code/company` हे `~/code/company` आणि त्याखालच्या प्रत्येक फोल्डरसाठी `work` हे खाते ठरवते.
- `ccam folder` असे फोल्डर आणि सध्याच्या फोल्डरमध्ये वापरले जाणारे खाते दाखवते.
- `ccam folder --remove ~/code/company` त्या फोल्डरची नोंद काढते.
- `ccam use work` `work` ला डीफॉल्ट खाते करते.

`ccam --fallback work -p "fix the tests"` प्रमाणे खात्याच्या नावाआधी लिहिलेले `--fallback` हे `-p`/`--print` रनसाठी आहे. खाते वापर मर्यादेला पोहोचले की ccam तीच कमांड लॉग इन असलेल्या आणि सर्वात जास्त जागा असलेल्या खात्याने पुन्हा चालवते, आणि पूर्ण झालेल्या रनचेच आउटपुट छापते. [फोल्डरनुसार खाती](/features/folder) आणि [मर्यादेवर पुन्हा चालवणे](/features/next#run-again-at-the-limit) पाहा.

`ccam --no-auto-switch work` प्रमाणे खात्याच्या नावाआधी लिहिलेले `--no-auto-switch`, `auto_switch = true` इतर सत्रे हलवत असताना, ते सत्र वापर मर्यादा आल्यावर त्याच्याच खात्यावर ठेवते. [एक सत्र त्याच्याच खात्यावर ठेवणे](/features/auto-switch#keep-one-session-on-its-account) पाहा.

`ccwork` सारखा शॉर्टकटही त्याचे खाते याच पद्धतीने सुरू करतो: `ccwork --resume` आणि `ccam work --resume` एकच काम करतात. खालचा [शॉर्टकट](/docs/commands#shortcuts) विभाग पाहा.

## शॉर्टकट

- `ccam shortcut work ccwork` `work` साठी `ccwork` हा शॉर्टकट तयार करते, किंवा आधी शॉर्टकट असेल तर त्याचे नाव बदलते.
- `ccam shortcut work` तो दाखवते.
- `ccam shortcut work --remove` तो काढून टाकते.

शॉर्टकट म्हणजे तुम्ही स्वतः नाव दिलेली, एका खात्याने Claude Code सुरू करणारी कमांड. `ccam work` प्रमाणेच तो प्रत्येक आर्ग्युमेंट जसाच्या तसा Claude Code ला देतो, त्यामुळे `ccwork --resume` आणि `ccwork -p "hi"` अपेक्षेप्रमाणे चालतात. प्रत्यक्षात शॉर्टकट ही `~/.local/bin` मधील ccam ची लिंक असते.

शॉर्टकट ऐच्छिक आहेत. `ccam add` चा विझार्ड शॉर्टकट तयार करायचा का ते विचारतो, `ccam add <name> --shortcut <command>` न विचारता तो तयार करते, आणि `ccam list` प्रत्येक खात्याचा शॉर्टकट दाखवते (शॉर्टकट नसेल तर `-`).

नावात a-z, 0-9, `.`, `-` आणि `_` ही अक्षरे वापरता येतात. नाव ccam ची कमांड, दुसऱ्या खात्याचा शॉर्टकट किंवा तुमच्या `PATH` वरील दुसऱ्या प्रोग्रामचे नाव असू शकत नाही. ccam ने तयार न केलेल्या `~/.local/bin` मधील फाइलचे नावही चालत नाही (उदा. ccam ची तुमची स्वतःची प्रत किंवा लिंक). `config.toml` मध्ये हाताने बदललेला शॉर्टकट हे नियम मोडत असेल, `claude` किंवा `ccam` असेल, किंवा दोन खात्यांना दिलेला असेल, तर `config.toml` लोड होत नाही आणि ccam त्या खात्याचे नाव सांगते.

`ccam rename` शॉर्टकटचे नाव तसेच ठेवते, आणि `ccam remove` खात्यासोबत शॉर्टकटही काढून टाकते. `ccam shims install` सगळ्या खात्यांच्या लिंक पुन्हा तयार करते; उदाहरणार्थ, ccam हलवल्यानंतर हे उपयोगी पडते. एखाद्या शॉर्टकटच्या जागी आधीच दुसरी फाइल असली तरी इतर शॉर्टकट तयार होतात.

## वापर आणि खाते बदलणे

- `ccam usage` (किंवा `ccam u`) प्रत्येक खात्याचा 5 तासांचा आणि साप्ताहिक वापर दाखवते. `--watch` दर 60 सेकंदांनी तो पुन्हा दाखवते, `--json` स्क्रिप्टसाठी छापते, आणि `--source claude` वापराची माहिती Claude Code ला आणू देते, त्यामुळे ccam कोणतेही token पाठवत नाही. `--usable-first` जागा असलेली खाती आधी दाखवते.
- `ccam usage import` दुसऱ्या कॉम्प्युटरने मोजलेला वापर घेते ([दुसऱ्या कॉम्प्युटरवरील वापर](/features/usage#usage-from-another-computer)).
- `ccam tokens` गेल्या 24 तासांत प्रत्येक खात्याने आणि प्रत्येक prompt ने पाठवलेले व मिळवलेले token मोजते ([`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens)).
- `ccam next --continue` या फोल्डरमधील शेवटचे संभाषण पुढच्या खात्याने पुढे चालू ठेवते; `--brief` दिले तर शेवटच्या संभाषणाच्या सारांशावरून नवे संभाषण सुरू होते.
- `ccam next --auto` सर्वात जास्त जागा असलेले खाते सुरू करते. `--max-usage 80` 80% पेक्षा कमी वापर असलेल्या खात्यांना प्राधान्य देते, आणि कोणत्याच खात्यात जागा नसेल तर `--wait` रीसेटची वाट पाहते.
- `ccam next -c --auto --dsp` दोन्ही करते, आणि Claude Code ला `--dangerously-skip-permissions` सह सुरू करते.
- `ccam pick` स्क्रिप्टसाठी सर्वात जास्त जागा असलेले खाते छापते, आणि `ccam "$(ccam pick)" -p "…"` त्या खात्यावर worker सुरू करते.
- `ccam agent "…"` subagent प्रमाणे दुसऱ्या खात्याने काम चालवते, आणि `ccam agent --resume <id> "…"` त्याच agent ला पुढचे काम सांगते.
- `ccam agents` प्रत्येक खात्याची पार्श्वभूमीतील सत्रे दाखवते, आणि `ccam attach 49ec0028` त्यांपैकी एखादे सत्र (ID किंवा नाव देऊन) ते सुरू करणाऱ्या खात्याने उघडते.
- `ccam ccusage claude daily` ccusage वापरून सगळ्या खात्यांमधील Claude Code चे tokens आणि खर्च दाखवते, आणि `ccam ccusage -a work blocks --active` एका खात्याचा चालू 5 तासांचा ब्लॉक दाखवते.

**Team आणि Enterprise सीट्स.** ccam आपोआप खाते निवडते तेव्हा (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, डॅशबोर्डमधील `n` आणि तुम्ही चालू केल्यानंतर [`auto_switch`](/features/auto-switch)) एकाच Claude Team किंवा Enterprise संस्थेतील एका सीटवरून दुसऱ्या सीटवरही जाते. यामुळे Anthropic च्या अटींचे उल्लंघन होऊ शकते. यावर अवलंबून राहण्याआधी [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) वाचा आणि तुमच्या संस्थेकडे व Anthropic कडे खात्री करून घ्या.

- `next --auto`, `--fallback`, `ccam pick` आणि `ccam agent` एकाच पद्धतीने खाते निवडतात ([ccam खाते कसे निवडते](/docs/account-selection)): आधी `auto_max_usage` (`config.toml`, डीफॉल्ट 100) पेक्षा कमी वापर असलेली खाती, `auto_strategy` (`headroom`, `expiring`, `expiring-weekly` किंवा `balance`; डॅशबोर्डमधील Settings टॅब ती ठरवतो) नुसार, आणि `--model` ची साप्ताहिक window सुद्धा मोजून. 100% वर असलेले खाते (Claude Code ने भरलेली म्हणून नोंदवलेली window रीसेट होईपर्यंत 100% धरली जाते) किंवा API key लॉगिन या कमांड्स कधीच निवडत नाहीत, आणि ज्या खात्यावरून सुरुवात केली त्याच्याच संस्थेत राहतात (त्यापलीकडे पाहायचे असेल तर `--cross-org` किंवा `cross_org = true`). `use_priority = true` असेल तर, जागा असलेल्या खात्यांपैकी सर्वात कमी `priority` संख्या असलेली खाती आधी येतात ([प्राधान्य](/docs/account-selection#priority)).
- `--wait` चे मूल्य `=` नंतर लिहा (`--wait=2h`); मध्ये जागा सोडून लिहिले तर ccam सूचना देऊन ते नाकारते. एकही खाते निवडता येत नसेल तर या कमांड्स 75 कोडने बाहेर पडतात, किंवा `--wait` असेल तर पहिले खाते रीसेट होईपर्यंत वाट पाहतात.
- इतिहास शेअर न करणाऱ्या खात्यांमध्येही `ccam next --continue` संभाषण पुढे नेते: अशा वेळी Claude Code ते नव्या खात्यात कॉपी करते. `--brief` दिले तर नवे खाते त्याऐवजी शेवटच्या संभाषणाच्या सारांशावरून नवे संभाषण सुरू करते; हा सारांश ccam मॉडेल न वापरता लिहिते ([`--brief`](/features/next#brief)).
- `ccam <name>` च्या उलट, `ccam next` स्वतःचे पर्याय वाचते, म्हणून Claude Code चे पर्याय `--` नंतर लिहा; असे न लिहिल्यास ccam `unknown flag` असे सांगून थांबते.
- `ccam agent` दिलेले काम या फोल्डरमध्ये `claude -p` ने चालवते. ज्या खात्यातून ते बोलावले ते सोडून दुसरे खाते हे काम करते, आणि बोलावणाऱ्या सत्राचाच permission mode व effort वापरते. शेवटी ccam Claude चे शेवटचे उत्तर छापते. त्या खात्याची मर्यादा आली की संभाषण आणखी दुसऱ्या खात्यावर पुढे चालू राहते ([इतर खात्यांवरील subagents](/features/agent)). herdr किंवा Herdr ॲपमध्ये `--pane` त्याऐवजी ते काम नव्या pane किंवा टर्मिनलमध्ये interactive Claude Code म्हणून चालवते, आणि बोलावणारे खातेही वापरू शकते ([herdr मध्ये](/features/agent#in-herdr)).
- Claude Code मध्ये plugin ची `/ccam:switch [account]` कमांड संभाषण दुसऱ्या खात्याकडे सोपवते, आणि plugin चे hooks `ccam hook` चालवतात.
- `config.toml` मध्ये `auto_switch = true` असेल (Linux आणि macOS; डीफॉल्टनुसार बंद), तर मर्यादेचा hook ccam ने सुरू केलेले interactive सत्र संपवतो आणि ते जागा असलेल्या दुसऱ्या खात्यावर पुढे चालू ठेवतो. पण फक्त त्याच प्रकारच्या खात्यावर: त्याच संस्थेची दुसरी सीट, किंवा दुसरा वैयक्तिक प्लॅन ([`auto_switch`](/features/auto-switch)).

[मर्यादेवर पुढे चालू ठेवणे](/features/next), [स्क्रिप्टसाठी खाते निवडणे](/features/pick), [इतर खात्यांवरील subagents](/features/agent) आणि [प्रत्येक खात्याची पार्श्वभूमीतील सत्रे](/features/agents) पाहा.

## सेटिंग्ज

- `ccam config` प्रत्येक सेटिंग आणि तिचे मूल्य दाखवते, आणि `ccam config --help` प्रत्येकीचा अर्थ सांगते.
- `ccam config set auto_max_usage 80` मूल्य तपासून सेटिंग बदलते.
- `ccam config set work.auto false` `work` ला आपोआप होणाऱ्या निवडीतून वगळते; `ccam work` ने ते तरीही सुरू होते.
- `ccam config set work.slot 1` `work` चा क्रमांक बदलते. वापरात असलेला क्रमांक दिला तर दोघांचे क्रमांक अदलाबदल होतात.
- `ccam config unset auto_max_usage` सेटिंग पुन्हा डीफॉल्टवर आणते.

एका खात्याची सेटिंग्ज `<account>.<setting>` अशी लिहितात: `auto`, `max_usage`, `priority` आणि `slot`. `ccam config get <setting>` स्क्रिप्टसाठी एकच मूल्य छापते, आणि `ccam config path` `config.toml` कुठे आहे ते छापते. आपोआप निवडीची सेटिंग्ज काय करतात ते [ccam खाते कसे निवडते](/docs/account-selection#settings) मध्ये आहे.

## Menu bar आणि Claude Desktop

- `ccam menubar install` [SwiftBar](https://github.com/swiftbar/SwiftBar) द्वारे (`brew install swiftbar`) प्रत्येक खात्याचा वापर macOS menu bar मध्ये ठेवते. त्या मेनूमधून तुम्ही Claude Code एखाद्या खात्याने उघडू शकता, डीफॉल्ट खाते ठरवू शकता आणि एखाद्या खात्यासाठी आपोआप निवड बंद व चालू करू शकता. `ccam menubar uninstall` ते काढून टाकते.
- `ccam desktop work` `work` साठी Claude Desktop ची स्वतंत्र window उघडते, तुमच्या नेहमीच्या window च्या आणि इतर खात्यांच्या windows शेजारी. `ccam desktop` windows ची यादी दाखवते, आणि `ccam desktop work --delete` एखाद्या window चा फोल्डर हटवते.

`ccam desktop` प्रायोगिक आहे आणि macOS व Windows वर चालते. प्रत्येक window म्हणजे इन्स्टॉल केलेले ॲपच, `--user-data-dir` ने स्वतःच्या data फोल्डरवर सुरू केलेले. Anthropic ने Claude Desktop साठी हा पर्याय दस्तऐवजीकृत केलेला नाही, त्यामुळे नंतरची आवृत्ती तो स्वीकारणे बंद करू शकते. प्रत्येक window मध्ये एकदा साइन इन करा: ccam कोणतेही लॉगिन कॉपी करत नाही आणि तुम्ही कोणत्या खात्यात साइन इन करता ते तपासत नाही. तुमचे नेहमीचे Claude Desktop आणि त्याचा data वाचला किंवा बदलला जात नाही. Windows वर ॲप प्रत्येक वापरकर्त्यासाठी स्वतंत्रपणे इन्स्टॉल केलेले असले पाहिजे, आणि बंद केलेली window चालूच राहते, जोपर्यंत तुम्ही **File** आणि नंतर **Exit** निवडत नाही.

## शेअरिंग

- `ccam group` गट, प्रत्येक गट काय शेअर करतो आणि त्यातील खाती दाखवते.
- `ccam group add team --items history --members work,side` `work` आणि `side` मध्ये संभाषण इतिहास शेअर करणारा `team` गट तयार करते.
- `ccam group set default --add history` नंतर `default` मधील प्रत्येक खाते इतिहास शेअर करू लागते.
- `ccam group join team personal` `personal` ला `team` मध्ये घेते.
- `ccam group leave team side --fresh` `side` ला `team` मधून बाहेर काढते; `--fresh` असल्यामुळे ते खाते गटातील आयटमच्या प्रतीऐवजी त्यांच्याशिवाय सुरू होते.
- `ccam share work` हे `work` काय शेअर करते आणि ते कोणत्या गटामार्फत, हे दाखवते.

गट आपल्या खात्यांमध्ये आयटम शेअर करतो. एक खाते अनेक गटांमध्ये असू शकते, पण प्रत्येक आयटम फक्त एकाच गटातून येतो. [खात्यांमधील शेअरिंग](/features/share) पाहा.

## आधीचा सेटअप कॉपी करणे

- `ccam migrate` हे `~/.claude` मधील गोष्टी `default` गटात कॉपी करते.
- `ccam --dry-run migrate` योजना दाखवते आणि काहीही कॉपी करत नाही.
- `ccam migrate ~/.claude-work --group work --settings --mcp` `~/.claude-work` मधील फक्त `settings.json` आणि MCP सर्व्हर `work` गटात कॉपी करते.
- `ccam migrate --history --yes` न विचारता फक्त संभाषण इतिहास कॉपी करते.

`ccam migrate` Claude Code च्या फोल्डरमधील `settings.json`, `CLAUDE.md`, एक्स्टेंशन्स आणि वापरकर्ता-स्तरावरचे MCP सर्व्हर एका गटात कॉपी करते, त्यामुळे ते आयटम शेअर करणाऱ्या प्रत्येक खात्याला ते मिळतात. ccam तो फोल्डर फक्त वाचते, बदलत नाही.

- `--settings`, `--memory`, `--extensions`, `--mcp` आणि `--history` फक्त तुम्ही सांगितलेले आयटम कॉपी करतात. हे पर्याय नसतील तर टर्मिनलवर एक चेकलिस्ट दिसते आणि त्यातून तुम्ही निवड करू शकता; त्यात संभाषण इतिहास सोडून सगळे आधीच निवडलेले असते. टर्मिनल नसेल तर संभाषण इतिहास सोडून सगळे कॉपी होते.
- `~/.claude` रिकामा असेल किंवा नसेल, पण `~/.claude.json` मध्ये सर्व्हर असतील, तरीही `--mcp` चालते.
- `-g` किंवा `--group` गट निवडते.
- `-y` किंवा `--yes` न विचारता कॉपी करते, आणि एखादी फाइल वेगळी असेल तर गटाची प्रत ठेवते.

ccam MCP साइन-इन कॉपी करत नाही, कारण कॉपी केलेल्या साइन-इनमुळे तेच साइन-इन असलेले इतर लॉग आउट होतात. `/mcp` ने कोणत्या खात्यांना साइन इन करावे लागेल ते योजना सांगते. [आधीचा सेटअप कॉपी करणे](/features/migrate) पाहा.

## MCP सर्व्हर

- `ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code` कमांड चालवणारा सर्व्हर गटातील प्रत्येक खात्यासाठी जोडते.
- `ccam mcp add docs --url https://mcp.example.com/mcp --header "Authorization: Bearer $TOKEN"` प्रत्येक विनंतीसोबत हेडर पाठवणारा रिमोट सर्व्हर जोडते.
- `ccam mcp add-json db '{"type":"stdio","command":"db-mcp"}'` `claude mcp add-json` स्वीकारते त्याच JSON वरून सर्व्हर जोडते.
- `ccam mcp list` प्रत्येक गटाचे सर्व्हर, आणि फक्त एकाच खात्याकडे असलेले सर्व्हर दाखवते.
- `ccam mcp import work gh` फक्त `work` कडे असलेला `gh` सर्व्हर त्याच्या गटात हलवते.
- `ccam mcp remove fs` सर्व्हर गटातून काढते.

`ccam mcp import <account>` फक्त त्या खात्याकडे असलेले सर्व्हर, एकाच फोल्डरपुरते असलेले (नुसत्या `claude mcp add` ने जोडलेले) सर्व्हरसुद्धा, त्याच्या गटात हलवते; त्यानंतर ते प्रत्येक फोल्डरमध्ये लोड होतात. गटात त्याच नावाचा पण वेगळ्या व्याख्येचा सर्व्हर आधीच असेल, तर ccam तो सर्व्हर वगळते. गटाची प्रत बदलायची असेल तर `--force` द्या; ccam आधी त्या प्रतीचा बॅकअप घेते.

## देखभाल

- `ccam doctor` ccam चा सेटअप तपासते आणि काहीही बदलत नाही; `ccam doctor --fix` जे सुरक्षितपणे दुरुस्त करता येते ते बॅकअप ठेवून दुरुस्त करते ([तपासणी आणि दुरुस्ती](/features/doctor)).
- `ccam statusline install` Claude Code च्या स्टेटस लाइनमध्ये खात्याचे नाव आणि त्याचा वापर दाखवते.
- `ccam ext` प्रत्येक खात्याचे skills, कमांड्स, MCP सर्व्हर आणि hooks दाखवते, आणि ते लोड होऊ न देणाऱ्या अडचणीही दाखवते.
- `ccam shims install` शॉर्टकटच्या लिंक पुन्हा तयार करते.
- `ccam update` ccam चे नवीनतम रिलीज इन्स्टॉल करते, आणि `ccam update --check` फक्त नवे रिलीज आहे का ते सांगते.
- `ccam uninstall` प्रत्येक खाते, ccam चे फोल्डर आणि ccam स्वतःलाही काढून टाकते.
- `ccam version`, `ccam -v` आणि `ccam --version` आवृत्ती छापतात.
- `ccam completion bash` bash साठी completion स्क्रिप्ट छापते; `zsh`, `fish` आणि `powershell` साठीही असेच चालते.

ccam बदलण्याआधी `ccam update` रिलीजचा SHA-256 checksum तपासते, आणि `--version v0.2.0` ठरावीक रिलीज इन्स्टॉल करते. `.deb` पॅकेजमधून इन्स्टॉल केलेले ccam त्याऐवजी apt ने अपडेट होते. [अपडेट](/docs/install#update) पाहा.

`ccam uninstall` काय काढणार ते आधी दाखवते आणि विचारते: `ccam remove` प्रमाणे प्रत्येक खाते, शॉर्टकट कमांड्स, ccam चे फोल्डर आणि `ccam` कमांड. इम्पोर्ट केलेला फोल्डर जागीच राहतो. [अनइन्स्टॉल](/docs/install#uninstall) पाहा.

## फाइल्स

| पाथ | काय असते |
| --- | --- |
| `~/.config/ccam/config.toml` | खाती, गट आणि सेटिंग्ज (`theme`, `usage_source`, `relay`, `auto_switch`, `cross_org` …). सेटिंग्ज सुरुवातीला, पहिल्या `[[group]]`, `[[profile]]` किंवा `[[folder]]` च्या वर लिहा: टेबलखाली लिहिलेली सेटिंग त्या टेबलचा भाग बनते, म्हणून ccam प्रत्येक सुरुवातीला आणि `ccam doctor` मध्ये तिच्याबद्दल इशारा देते, आणि ती हलवेपर्यंत config सेव्ह करणाऱ्या कमांड्स चालत नाहीत. ccam ही फाइल सेव्ह करते तेव्हा सेटिंग्ज, टेबल आणि खाती यांच्या वरच्या आणि नंतरच्या कमेंट्स ती ठेवते; तुम्ही नाव बदललेल्या खात्याच्या किंवा गटाच्या कमेंट्सही ती ठेवते; तुम्ही काढलेल्या खात्याच्या कमेंट्स जातात, तसेच अनेक ओळींच्या व्हॅल्यूमधल्या कमेंट्सही जातात |
| `~/.local/share/ccam/profiles/<name>/` | प्रत्येक खात्याचा `CLAUDE_CONFIG_DIR` |
| `~/.local/share/ccam/desktop/<name>/` | प्रत्येक खात्याच्या Claude Desktop window चा data फोल्डर |
| `~/.local/share/ccam/groups/<group>/` | शेअर केलेली सेटिंग्ज, MCP सर्व्हर, एक्स्टेंशन्स आणि इतिहास |
| `~/.local/state/ccam/` | वापराची cache, मर्यादेच्या नोंदी, locks, सत्रांच्या नोंदी आणि इतर स्थिती (टेबलखालची यादी पाहा) |
| `~/.local/bin/<shortcut>` | `ccwork` सारख्या शॉर्टकट कमांड्स, म्हणजे ccam च्या लिंक |

स्थितीच्या फोल्डरमध्ये हे असते:

- वापराची cache आणि मर्यादेच्या नोंदी (`usage/<name>.json`, `usage/<name>.limit.json`);
- शेवटच्या वापराच्या वेळा;
- सत्रांच्या खुणा आणि locks (`locks/`);
- ccam ने तयार केलेले शॉर्टकट (`shortcuts.json`);
- पूर्ण न झालेला गट बदल (`group-change.json`);
- ccam ने शेवटी पाहिले तेव्हा `~/.claude` आणि `~/.claude.json` मध्ये काय होते, म्हणजे डॅशबोर्ड त्यानंतर फक्त जे बदलले तेच सुचवतो (`claude-home.json`);
- `/ccam:switch` आणि मर्यादेचा hook मागे ठेवतात त्या नोंदी (`handoff/<account>/<session>.json`);
- `ccam pick`, `ccam agent` किंवा `auto_switch` ने प्रत्येक खाते शेवटचे कधी निवडले ते (`picks/<name>`; एखादी निवड 2 मिनिटे ग्राह्य धरली जाते);
- संभाषण दुसऱ्या खात्यावर कधी आणि कोणत्या खात्यावर गेले ते, 180 दिवस ठेवले जाते (`moves/<session id>`);
- 7 दिवस ठेवले जाणारे `--brief` चे सारांश (`brief/<session>.md`);
- 30 दिवस ठेवली जाणारी, `ccam agent` ने चालवलेली संभाषणे (`agent/<session id>.json`).

`XDG_CONFIG_HOME`, `XDG_DATA_HOME` किंवा `XDG_STATE_HOME` सेट केले तर हे फोल्डर कुठे असतात ते बदलते. Windows वर `~` म्हणजे `%USERPROFILE%`, आणि शॉर्टकट `<shortcut>.exe` असतात.
