---
title: "कमांड संदर्भ"
metaTitle: "ccam कमांड संदर्भ"
description: "ccam की हर कमांड और हर विकल्प, ccam add और ccam <name> से लेकर ccam usage, ccam next और ccam doctor तक।"
updated: 2026-12-27
order: 5
translation: machine
sourceHash: "f980f020b5f4"
---

कोई कमांड क्या करेगी, यह उसे चलाए बिना देखना हो, तो उसके आगे `--dry-run` लगाएँ, जैसे `ccam --dry-run work`। यह Claude Code शुरू करने वाली कमांड (`ccam <name>`, `ccam run`, `ccam next`, `ccam agent`, `ccam attach`, `ccam ccusage`) के साथ काम करता है, और `group`, `migrate`, `folder`, `shortcut`, `pick`, `config`, `update`, `uninstall` और `doctor --fix` के साथ भी। सिर्फ़ पढ़ने वाली कमांड (जैसे `list`, `usage`, `share` और `ext`) इसके साथ भी चल जाती हैं, और वैसे भी कुछ नहीं बदलतीं। बाक़ी कमांड, `group rename` समेत, इसके साथ चलने से मना कर देती हैं।

<!-- commands -->

## अकाउंट जोड़ना और हटाना

- `ccam add` विज़र्ड खोलता है: नाम, साइन-इन, ग्रुप और शॉर्टकट।
- `ccam add work --group default --group team` विज़र्ड के बिना `work` जोड़ता है और उसे दोनों ग्रुप में रखता है।
- `ccam add side --shortcut ccside` साथ में `ccside` कमांड भी बनाता है, जो `side` शुरू करती है।
- `ccam add ci --no-login` साइन इन किए बिना `ci` बनाता है; बाद में `ccam login ci` से साइन इन करें।
- `ccam add gw --api --base-url https://llm.example.com --auth bearer --key-from env:GW_KEY` ऐसा अकाउंट जोड़ता है जो Claude लॉगिन की जगह API key इस्तेमाल करता है। ccam हर लॉन्च पर key पढ़ता है और उसे कभी सेव नहीं करता ([API key वाले अकाउंट](/features/api))।
- `ccam add ci --token-from env:CLAUDE_TOKEN_CI` ऐसा अकाउंट जोड़ता है जो `claude setup-token` से मिले token से साइन इन करता है; यह token भी इसी तरह हर लॉन्च पर पढ़ा जाता है ([Setup-token वाले अकाउंट](/features/api#setup-token-accounts))।
- `ccam login --expired` एक-एक करके हर उस अकाउंट में साइन इन करता है जिसका लॉगिन अब काम नहीं करता, उन लॉगिन समेत जिन्हें Claude Code ने मिटा दिया है।
- `ccam logout side`, `side` को लॉग आउट करता है, और अगर लॉगिन के साथ MCP साइन-इन भी जाने वाले हों, तो पहले पूछता है।
- `ccam rename work job`, `work` का नाम बदलकर `job` कर देता है। macOS पर फ़ोल्डर का नाम नहीं बदलता, क्योंकि लॉगिन कीचेन में फ़ोल्डर के पाथ के नाम से रखा जाता है।
- `ccam remove side` पहले पूछता है, फिर ccam के बनाए अकाउंट को लॉग आउट करता है (यानी जिसका फ़ोल्डर ccam ने बनाया था, `ccam import` से रजिस्टर किया गया अकाउंट नहीं), बशर्ते वही लॉगिन किसी दूसरे अकाउंट के पास न हो। इसके बाद वह अकाउंट का फ़ोल्डर `~/.local/share/ccam/trash` में ले जाता है। import किया गया अकाउंट हटाने पर ccam उसे उसके ग्रुप से निकालता है और हर साझा आइटम की एक कॉपी उसके फ़ोल्डर में छोड़ देता है।
- `ccam import ~/.claude-old --name old` आपके पहले से मौजूद फ़ोल्डर को उसी जगह `old` नाम से रजिस्टर करता है; ccam किसी लॉगिन को न कभी कहीं और ले जाता है, न कॉपी करता है।

फ़ोल्डर बताए बिना चलाने पर `ccam import` `~/.claude` और `~/.claude-*` ढूँढता है और हर एक के बारे में पूछता है। जो फ़ोल्डर रजिस्टर न हो सके, उसके लिए `Skipped <path>: <reason>` दिखता है, और बाक़ी रजिस्टर हो जाते हैं। अगर किसी फ़ोल्डर का नाम पहले से लिया जा चुका है, तो उस फ़ोल्डर को अलग से `ccam import <folder> --name <name>` से import करें।

जब तक Claude Code किसी अकाउंट से चल रहा है, चाहे वह किसी भी तरह शुरू हुआ हो (background sessions भी), तब तक `ccam rename`, `ccam remove` और `ccam group` कमांड उस अकाउंट को बदलने से मना करती हैं। पहले session से बाहर निकलें। ग्रुप का कोई बदलाव अधूरा हो, तब भी ये कमांड मना करती हैं: ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``।

`ccam list --json` हर अकाउंट को उसके स्लॉट, शॉर्टकट, ईमेल और फ़ोल्डर के साथ प्रिंट करता है। उसकी `groups` array में अकाउंट के ग्रुप होते हैं, और `share` object हर आइटम (`mcp`, `settings`, `memory`, `extensions`, `history`) के सामने वह ग्रुप बताता है जिससे वह आइटम आता है, या `local`।

## Claude Code शुरू करना

`ccam <name|number> [arguments]` उस अकाउंट से Claude Code शुरू करता है। नाम के बाद वाले आर्ग्युमेंट ccam पढ़ता नहीं; वह उन्हें उसी क्रम में `claude` को दे देता है, और standard input, exit code और signals ठीक वैसे ही काम करते हैं जैसे सीधे `claude` चलाने पर। नाम के बाद `--` लगाना ज़रूरी नहीं है।

आर्ग्युमेंट के साथ लेकिन अकाउंट के नाम के बिना चलाया गया `ccam`, जैसे `ccam -p "summarise"`, मौजूदा फ़ोल्डर के लिए तय अकाउंट इस्तेमाल करता है, और ऐसा अकाउंट न हो, तो डिफ़ॉल्ट अकाउंट:

- `ccam folder work ~/code/company` के बाद `~/code/company` और उसके नीचे के हर फ़ोल्डर में `work` अकाउंट इस्तेमाल होता है।
- `ccam folder` ऐसे फ़ोल्डरों की सूची और मौजूदा फ़ोल्डर में इस्तेमाल होने वाला अकाउंट दिखाता है।
- `ccam folder --remove ~/code/company` उस फ़ोल्डर की एंट्री हटाता है।
- `ccam use work`, `work` को डिफ़ॉल्ट अकाउंट बनाता है।

अकाउंट के नाम से पहले लगने वाला `--fallback`, जैसे `ccam --fallback work -p "fix the tests"`, `-p`/`--print` वाले runs के लिए है। अकाउंट अपनी उपयोग सीमा तक पहुँच जाए, तो ccam वही कमांड लॉग इन किए हुए उस अकाउंट से दोबारा चलाता है जिसमें सबसे ज़्यादा गुंजाइश है, और सिर्फ़ उस run का output प्रिंट करता है जो पूरा हुआ। [फ़ोल्डर के हिसाब से अकाउंट](/features/folder) और [सीमा पर फिर से चलाना](/features/next#run-again-at-the-limit) देखें।

अकाउंट के नाम से पहले `--no-auto-switch`, जैसे `ccam --no-auto-switch work`, उपयोग सीमा पर उस session को उसके अकाउंट पर ही रखता है, जबकि `auto_switch = true` बाक़ी sessions को दूसरे अकाउंट पर ले जाता है। [एक session को एक ही अकाउंट पर रखना](/features/auto-switch#keep-one-session-on-its-account) देखें।

`ccwork` जैसा शॉर्टकट भी अपना अकाउंट इसी तरह शुरू करता है: `ccwork --resume` वही करता है जो `ccam work --resume`। नीचे [शॉर्टकट](/docs/commands#shortcuts) देखें।

## शॉर्टकट

- `ccam shortcut work ccwork`, `work` के लिए `ccwork` शॉर्टकट बनाता है, या उसके मौजूदा शॉर्टकट का नाम बदल देता है।
- `ccam shortcut work` उसे दिखाता है।
- `ccam shortcut work --remove` उसे मिटा देता है।

शॉर्टकट ऐसी कमांड है जिसका नाम आप ख़ुद रखते हैं और जो किसी एक अकाउंट से Claude Code शुरू करती है। `ccam work` की तरह यह भी हर आर्ग्युमेंट बिना बदले Claude Code को देती है, इसलिए `ccwork --resume` और `ccwork -p "hi"` ठीक वैसे ही चलते हैं जैसा आप सोचते हैं। असल में यह `~/.local/bin` में ccam का एक लिंक है।

शॉर्टकट ज़रूरी नहीं हैं। `ccam add` का विज़र्ड पूछता है कि शॉर्टकट बनाना है या नहीं, `ccam add <name> --shortcut <command>` बिना पूछे बना देता है, और `ccam list` हर अकाउंट का शॉर्टकट दिखाता है, या शॉर्टकट न हो, तो `-`।

नाम में सिर्फ़ a-z, 0-9, `.`, `-` और `_` चलते हैं। नाम ccam की कोई कमांड, किसी दूसरे अकाउंट का शॉर्टकट या आपके `PATH` पर किसी दूसरे प्रोग्राम का नाम नहीं हो सकता। `~/.local/bin` की ऐसी फ़ाइल का नाम भी नहीं, जिसे ccam ने नहीं बनाया, जैसे ccam की आपकी अपनी कॉपी या लिंक। अगर `config.toml` में हाथ से बदला गया कोई शॉर्टकट इन नियमों को तोड़ता है, `claude` या `ccam` है, या दो अकाउंट्स को दिया गया है, तो `config.toml` लोड नहीं होती, और त्रुटि में उस अकाउंट का नाम आता है।

`ccam rename` शॉर्टकट का नाम नहीं बदलता, और `ccam remove` अकाउंट के साथ उसका शॉर्टकट भी मिटा देता है। `ccam shims install` सभी अकाउंट्स के लिंक फिर से बनाता है (जैसे ccam को कहीं और ले जाने के बाद)। किसी एक शॉर्टकट की जगह पर कोई फ़ाइल हो, तो बाक़ी शॉर्टकट फिर भी बन जाते हैं।

## उपयोग और स्विच करना

- `ccam usage` (या `ccam u`) हर अकाउंट का 5 घंटे और साप्ताहिक उपयोग दिखाता है। `--watch` इसे हर 60 सेकंड में फिर से बनाता है, `--json` इसे स्क्रिप्ट के लिए प्रिंट करता है, और `--source claude` उपयोग पता करने का काम Claude Code को सौंप देता है, ताकि ccam कोई token न भेजे। `--usable-first` गुंजाइश वाले अकाउंट्स को सबसे ऊपर रखता है।
- `ccam usage import` वह उपयोग ले लेता है जो किसी दूसरे कंप्यूटर ने नापा था ([दूसरे कंप्यूटर का उपयोग](/features/usage#usage-from-another-computer))।
- `ccam tokens` पिछले 24 घंटों में हर अकाउंट और हर prompt के भेजे और पाए tokens गिनता है ([`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens))।
- `ccam next --continue` इस फ़ोल्डर की पिछली बातचीत अगले अकाउंट पर जारी रखता है; `--brief` के साथ, पिछली बातचीत के सारांश से शुरू होने वाली नई बातचीत के रूप में।
- `ccam next --auto` सबसे ज़्यादा गुंजाइश वाला अकाउंट शुरू करता है। `--max-usage 80` उन अकाउंट्स को तरजीह देता है जिनका उपयोग 80% से कम है, और किसी भी अकाउंट में गुंजाइश न हो, तो `--wait` रीसेट का इंतज़ार करता है।
- `ccam next -c --auto --dsp` दोनों काम करता है, और Claude Code को `--dangerously-skip-permissions` के साथ शुरू करता है।
- `ccam pick` स्क्रिप्ट के लिए सबसे ज़्यादा गुंजाइश वाले अकाउंट का नाम प्रिंट करता है, और `ccam "$(ccam pick)" -p "…"` उस अकाउंट पर एक worker शुरू करता है।
- `ccam agent "…"` किसी दूसरे अकाउंट से एक काम चलाता है, subagent की तरह, और `ccam agent --resume <id> "…"` उसी agent से आगे का काम करवाता है।
- `ccam agents` हर अकाउंट के background sessions की सूची दिखाता है, और `ccam attach 49ec0028` किसी session को उसकी ID या नाम से, उसे शुरू करने वाले अकाउंट से खोलता है।
- `ccam ccusage claude daily` ccusage से सभी अकाउंट्स में Claude Code के tokens और लागत की रिपोर्ट देता है, और `ccam ccusage -a work blocks --active` एक अकाउंट का मौजूदा 5 घंटे वाला block दिखाता है।

**Team और Enterprise सीटें।** अपने-आप होने वाले चुनाव (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, डैशबोर्ड का `n` और, चालू करने के बाद, [`auto_switch`](/features/auto-switch)) एक ही Claude Team या Enterprise संगठन की सीटों के बीच भी स्विच करते हैं, और यह Anthropic की शर्तों का उल्लंघन हो सकता है। इस पर भरोसा करने से पहले [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) पढ़ें और अपने संगठन और Anthropic से पूछ लें।

- `next --auto`, `--fallback`, `ccam pick` और `ccam agent` एक ही तरीके से चुनते हैं ([ccam अकाउंट कैसे चुनता है](/docs/account-selection)): पहले वे अकाउंट जो `auto_max_usage` (`config.toml`, डिफ़ॉल्ट 100) से नीचे हैं, फिर `auto_strategy` (`headroom`, `expiring`, `expiring-weekly` या `balance`; डैशबोर्ड का Settings टैब इसे सेट करता है) के हिसाब से, और `--model` की साप्ताहिक विंडो भी गिनी जाती है। ये कभी 100% वाला अकाउंट नहीं चुनते (जिस विंडो को Claude Code ने भरी हुई बताया, वह रीसेट तक 100% गिनी जाती है), न API key वाला लॉगिन, और उसी संगठन के अंदर रहते हैं जिसके अकाउंट से शुरुआत हुई (दूसरे संगठनों में भी देखने के लिए `--cross-org` या `cross_org = true`)। `use_priority = true` हो, तो सबसे छोटे `priority` नंबर वाले अकाउंट, जिनमें अब भी गुंजाइश है, पहले आते हैं ([प्राथमिकता](/docs/account-selection#priority))।
- `--wait` अपना मान `=` के बाद लेता है (`--wait=2h`); बीच में space देकर लिखने पर ccam एक संकेत के साथ मना कर देता है। जब कोई अकाउंट चुना न जा सके, तो ये कमांड exit code 75 के साथ बाहर निकलती हैं, या `--wait` होने पर सबसे पहले होने वाले रीसेट का इंतज़ार करती हैं।
- `ccam next --continue` उन अकाउंट्स के बीच भी बातचीत आगे ले जाता है जो इतिहास साझा नहीं करते: तब Claude Code उसे नए अकाउंट में कॉपी कर देता है। `--brief` के साथ नया अकाउंट इसकी जगह एक नई बातचीत शुरू करता है, जिसकी शुरुआत पिछली बातचीत के उस सारांश से होती है जिसे ccam बिना किसी मॉडल के लिखता है ([`--brief`](/features/next#brief))।
- `ccam <name>` से अलग, `ccam next` अपने विकल्प ख़ुद पढ़ता है, इसलिए Claude Code के विकल्प `--` के बाद लिखें; उसके बिना ccam `unknown flag` के साथ रुक जाता है।
- `ccam agent` इसी फ़ोल्डर में `claude -p` से एक काम चलाता है, लेकिन बुलाने वाले अकाउंट से नहीं, किसी दूसरे अकाउंट से। permission mode और effort बुलाने वाले session वाले ही रहते हैं, और आख़िर में Claude का आख़िरी जवाब प्रिंट होता है। उस अकाउंट की सीमा आने पर बातचीत किसी और अकाउंट पर आगे बढ़ती है ([दूसरे अकाउंट्स पर subagents](/features/agent))। herdr या Herdr ऐप के अंदर `--pane` इसके बजाय काम को नए pane या टर्मिनल में interactive Claude Code के रूप में चलाता है, और बुलाने वाले अकाउंट को भी इस्तेमाल कर सकता है ([herdr में](/features/agent#in-herdr))।
- Claude Code के अंदर plugin का `/ccam:switch [account]` बातचीत को आगे सौंपता है, और plugin के hooks `ccam hook` चलाते हैं।
- `config.toml` में `auto_switch = true` हो (Linux और macOS; डिफ़ॉल्ट रूप से बंद), तो सीमा वाला hook ccam के शुरू किए interactive session को ख़त्म करके गुंजाइश वाले किसी दूसरे अकाउंट पर जारी भी रखता है, लेकिन सिर्फ़ उसी तरह के अकाउंट पर: उसी संगठन की दूसरी सीट, या कोई दूसरा व्यक्तिगत प्लान ([`auto_switch`](/features/auto-switch))।

[सीमा पर काम जारी रखना](/features/next), [स्क्रिप्ट के लिए अकाउंट चुनना](/features/pick), [दूसरे अकाउंट्स पर subagents](/features/agent) और [हर अकाउंट के background sessions](/features/agents) देखें।

## सेटिंग्स

- `ccam config` हर सेटिंग और उसका मान दिखाता है, और `ccam config --help` हर एक को समझाता है।
- `ccam config set auto_max_usage 80` मान जाँचने के बाद एक सेटिंग बदलता है।
- `ccam config set work.auto false` `work` को अपने-आप होने वाले चुनावों से बाहर रखता है; `ccam work` फिर भी उसे शुरू करता है।
- `ccam config set work.slot 1` `work` का नंबर बदलता है। जो नंबर पहले से इस्तेमाल में है, उसे आपस में बदल दिया जाता है।
- `ccam config unset auto_max_usage` किसी सेटिंग को उसके डिफ़ॉल्ट पर लौटा देता है।

एक अकाउंट की सेटिंग्स `<account>.<setting>` के रूप में लिखी जाती हैं: `auto`, `max_usage`, `priority` और `slot`। `ccam config get <setting>` स्क्रिप्ट के लिए एक मान प्रिंट करता है, और `ccam config path` बताता है कि `config.toml` कहाँ है। अपने-आप चुनाव वाली सेटिंग्स क्या करती हैं, यह [ccam अकाउंट कैसे चुनता है](/docs/account-selection#settings) में है।

## मेन्यू बार और Claude Desktop

- `ccam menubar install` [SwiftBar](https://github.com/swiftbar/SwiftBar) (`brew install swiftbar`) के ज़रिए हर अकाउंट का उपयोग macOS के मेन्यू बार में रख देता है। मेन्यू से Claude Code किसी अकाउंट के रूप में खोला जा सकता है, डिफ़ॉल्ट अकाउंट तय किया जा सकता है, और किसी अकाउंट के लिए अपने-आप होने वाले चुनाव बंद और चालू किए जा सकते हैं। `ccam menubar uninstall` इसे हटा देता है।
- `ccam desktop work` `work` के लिए Claude Desktop की एक विंडो खोलता है, आपकी सामान्य विंडो और बाक़ी अकाउंट्स की विंडो के बगल में। `ccam desktop` विंडो की सूची दिखाता है, और `ccam desktop work --delete` किसी एक का फ़ोल्डर मिटा देता है।

`ccam desktop` प्रायोगिक है और macOS और Windows पर काम करता है। हर विंडो इंस्टॉल किया हुआ वही ऐप है, जिसे `--user-data-dir` से उसके अपने डेटा फ़ोल्डर पर शुरू किया जाता है। Anthropic Claude Desktop के लिए इस विकल्प का दस्तावेज़ नहीं देता, इसलिए आगे का कोई वर्ज़न इसे मानना बंद कर सकता है। हर विंडो में एक बार साइन इन करें: ccam कोई लॉगिन कॉपी नहीं करता और यह नहीं जाँचता कि आप किस अकाउंट में साइन इन कर रहे हैं। आपका सामान्य Claude Desktop और उसका डेटा न पढ़ा जाता है, न बदला जाता है। Windows पर ऐप हर यूज़र के लिए अलग इंस्टॉल किया हुआ होना चाहिए, और बंद की गई विंडो तब तक चलती रहती है जब तक आप **File** और फिर **Exit** न चुनें।

## साझा करना

- `ccam group` ग्रुप की सूची दिखाता है: हर ग्रुप क्या साझा करता है और उसमें कौन-से अकाउंट हैं।
- `ccam group add team --items history --members work,side` `team` ग्रुप बनाता है, जो `work` और `side` के बीच बातचीत का इतिहास साझा करता है।
- `ccam group set default --add history` से `default` का हर अकाउंट इतिहास साझा करने लगता है।
- `ccam group join team personal`, `personal` को `team` में जोड़ता है।
- `ccam group leave team side --fresh`, `side` को `team` से निकालता है; `--fresh` के साथ अकाउंट ग्रुप के आइटम की कॉपी के बिना, ख़ाली शुरू होता है।
- `ccam share work` दिखाता है कि `work` क्या साझा करता है, और किस ग्रुप के ज़रिए।

ग्रुप अपने अकाउंट्स के बीच आइटम साझा करता है। एक अकाउंट कई ग्रुप में हो सकता है, लेकिन हर आइटम सिर्फ़ एक ग्रुप से आता है। [अकाउंट्स के बीच साझा करना](/features/share) देखें।

## मौजूदा सेटअप कॉपी करना

- `ccam migrate`, `~/.claude` को `default` ग्रुप में कॉपी करता है।
- `ccam --dry-run migrate` योजना दिखाता है और कुछ कॉपी नहीं करता।
- `ccam migrate ~/.claude-work --group work --settings --mcp` `~/.claude-work` से सिर्फ़ `settings.json` और MCP सर्वर `work` ग्रुप में कॉपी करता है।
- `ccam migrate --history --yes` बिना पूछे सिर्फ़ बातचीत का इतिहास कॉपी करता है।

`ccam migrate` किसी Claude Code फ़ोल्डर से `settings.json`, `CLAUDE.md`, एक्सटेंशन और user MCP सर्वर एक ग्रुप में कॉपी करता है, ताकि ये आइटम साझा करने वाले हर अकाउंट को ये मिल जाएँ। ccam उस फ़ोल्डर को सिर्फ़ पढ़ता है।

- `--settings`, `--memory`, `--extensions`, `--mcp` और `--history` सिर्फ़ वही आइटम कॉपी करते हैं जिनका आप नाम लेते हैं। इनके बिना, टर्मिनल में एक चेकलिस्ट से आप चुन सकते हैं, जिसमें बातचीत के इतिहास के अलावा सब कुछ पहले से चुना रहता है; टर्मिनल न हो, तो बातचीत के इतिहास के अलावा सब कुछ कॉपी होता है।
- `--mcp` तब भी काम करता है जब `~/.claude` ख़ाली हो या मौजूद न हो, लेकिन `~/.claude.json` में सर्वर हों।
- `-g` या `--group` ग्रुप चुनता है।
- `-y` या `--yes` बिना पूछे कॉपी करता है, और कोई फ़ाइल अलग हो, तो ग्रुप वाली कॉपी रखता है।

MCP साइन-इन कॉपी नहीं होते, क्योंकि कॉपी किया गया साइन-इन उसे रखने वाले बाक़ी अकाउंट्स को लॉग आउट कर देता है; योजना में उन अकाउंट्स के नाम होते हैं जिन्हें `/mcp` से साइन इन करना है। [मौजूदा सेटअप कॉपी करना](/features/migrate) देखें।

## MCP सर्वर

- `ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code` ग्रुप के हर अकाउंट के लिए ऐसा सर्वर जोड़ता है जो एक कमांड चलाता है।
- `ccam mcp add docs --url https://mcp.example.com/mcp --header "Authorization: Bearer $TOKEN"` एक remote सर्वर जोड़ता है, जिसकी हर request के साथ एक header जाता है।
- `ccam mcp add-json db '{"type":"stdio","command":"db-mcp"}'` उसी JSON से सर्वर जोड़ता है जो `claude mcp add-json` लेता है।
- `ccam mcp list` हर ग्रुप के सर्वर दिखाता है, और वे भी जो सिर्फ़ एक अकाउंट के पास हैं।
- `ccam mcp import work gh` उस `gh` सर्वर को, जो सिर्फ़ `work` के पास है, उसके ग्रुप में ले जाता है।
- `ccam mcp remove fs` ग्रुप से एक सर्वर हटाता है।

`ccam mcp import <account>` उस अकाउंट के अपने सर्वर उसके ग्रुप में ले जाता है, उनमें वे सर्वर भी शामिल हैं जो सिर्फ़ एक फ़ोल्डर के लिए हैं (बिना विकल्प के `claude mcp add` से जोड़े गए); इसके बाद वे हर फ़ोल्डर में लोड होते हैं। जिस सर्वर का नाम ग्रुप में किसी दूसरी परिभाषा के लिए पहले से इस्तेमाल हो रहा है, उसे ccam छोड़ देता है। ग्रुप की कॉपी बदलनी हो, तो `--force` जोड़ें; ccam उसका बैकअप पहले बना लेता है।

## रखरखाव

- `ccam doctor` ccam के सेटअप की जाँच करता है और कुछ नहीं बदलता; `ccam doctor --fix` बैकअप रखते हुए वह सब ठीक करता है जो सुरक्षित रूप से ठीक हो सकता है ([जाँच और मरम्मत](/features/doctor))।
- `ccam statusline install` Claude Code की स्टेटस लाइन में अकाउंट का नाम और उसका उपयोग दिखाता है।
- `ccam ext` हर अकाउंट के skills, commands, MCP सर्वर और hooks दिखाता है, और वे समस्याएँ भी जिनकी वजह से वे लोड नहीं होते।
- `ccam shims install` शॉर्टकट के लिंक फिर से बनाता है।
- `ccam update` ccam की सबसे नई रिलीज़ इंस्टॉल करता है, और `ccam update --check` सिर्फ़ बताता है कि नई रिलीज़ है या नहीं।
- `ccam uninstall` हर अकाउंट, ccam के फ़ोल्डर और ख़ुद ccam को हटा देता है।
- `ccam version`, `ccam -v` और `ccam --version` वर्ज़न प्रिंट करते हैं।
- `ccam completion bash` bash के लिए completion स्क्रिप्ट प्रिंट करता है; `zsh`, `fish` और `powershell` भी इसी तरह काम करते हैं।

ccam को बदलने से पहले `ccam update` रिलीज़ का SHA-256 checksum जाँचता है, और `--version v0.2.0` कोई ख़ास रिलीज़ इंस्टॉल करता है। `.deb` पैकेज से इंस्टॉल किया गया ccam इसकी जगह apt से अपडेट होता है। [अपडेट](/docs/install#update) देखें।

`ccam uninstall` पहले बताता है कि क्या-क्या हटेगा, और पूछता है: हर अकाउंट (उसी तरह जैसे `ccam remove` हटाता है), शॉर्टकट कमांड, ccam के फ़ोल्डर और `ccam` कमांड। import किया गया फ़ोल्डर अपनी जगह रहता है। [अनइंस्टॉल](/docs/install#uninstall) देखें।

## फ़ाइलें

| पाथ | क्या रहता है |
| --- | --- |
| `~/.config/ccam/config.toml` | अकाउंट, ग्रुप और सेटिंग्स (`theme`, `usage_source`, `relay`, `auto_switch`, `cross_org` …)। सेटिंग्स सबसे ऊपर लिखें, यानी पहले `[[group]]`, `[[profile]]` या `[[folder]]` से ऊपर: किसी टेबल के नीचे लिखी सेटिंग उसी टेबल की मानी जाती है, इसलिए ccam हर लॉन्च पर और `ccam doctor` में उस पर चेतावनी देता है, और जब तक उसे ऊपर न ले जाया जाए, कॉन्फ़िग सेव करने वाली कमांड मना करती हैं। ccam फ़ाइल सेव करता है, तो सेटिंग्स, टेबल और अकाउंट के ऊपर और बाद के comments रखता है; जिस अकाउंट या ग्रुप का आप नाम बदलते हैं, उसके comments भी रखे जाते हैं; जिस अकाउंट को आप हटाते हैं, उसके comments हट जाते हैं, और कई लाइनों में फैले मान के अंदर के comments भी हट जाते हैं। |
| `~/.local/share/ccam/profiles/<name>/` | हर अकाउंट का `CLAUDE_CONFIG_DIR` |
| `~/.local/share/ccam/desktop/<name>/` | हर अकाउंट की Claude Desktop विंडो का डेटा फ़ोल्डर |
| `~/.local/share/ccam/groups/<group>/` | साझा सेटिंग्स, MCP सर्वर, एक्सटेंशन और इतिहास |
| `~/.local/state/ccam/` | उपयोग की cache, सीमा के रिकॉर्ड, locks, नोट और बाक़ी स्थिति (टेबल के नीचे की सूची देखें) |
| `~/.local/bin/<shortcut>` | `ccwork` जैसी शॉर्टकट कमांड, जो ccam के लिंक हैं |

state फ़ोल्डर में ये रहते हैं:

- उपयोग की cache और सीमा के रिकॉर्ड (`usage/<name>.json`, `usage/<name>.limit.json`);
- आख़िरी इस्तेमाल के समय;
- session के निशान और locks (`locks/`);
- ccam के बनाए शॉर्टकट (`shortcuts.json`);
- ग्रुप का अधूरा बदलाव (`group-change.json`);
- ccam ने आख़िरी बार `~/.claude` और `~/.claude.json` में क्या देखा था, ताकि डैशबोर्ड सिर्फ़ वही सुझाए जो उसके बाद बदला है (`claude-home.json`);
- `/ccam:switch` और सीमा वाले hook के छोड़े नोट (`handoff/<account>/<session>.json`);
- `ccam pick`, `ccam agent` या `auto_switch` ने हर अकाउंट को आख़िरी बार कब चुना (`picks/<name>`; एक चुनाव 2 मिनट तक गिना जाता है);
- कोई बातचीत कब किसी दूसरे अकाउंट पर गई और किस पर, जो 180 दिन रखा जाता है (`moves/<session id>`);
- `--brief` के सारांश, जो 7 दिन रखे जाते हैं (`brief/<session>.md`);
- `ccam agent` की चलाई बातचीत, जो 30 दिन रखी जाती हैं (`agent/<session id>.json`)।

`XDG_CONFIG_HOME`, `XDG_DATA_HOME` या `XDG_STATE_HOME` सेट करने पर ये फ़ोल्डर दूसरी जगह बनते हैं। Windows पर `~` का मतलब `%USERPROFILE%` है, और शॉर्टकट `<shortcut>.exe` होते हैं।
