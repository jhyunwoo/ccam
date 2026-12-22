---
title: "डैशबोर्ड"
description: "टर्मिनल में ccam पूरी स्क्रीन का डैशबोर्ड खोलता है: अकाउंट, ग्रुप, फ़ोल्डर के नियम, एक्सटेंशन और जाँचें। हर बदलाव से पहले उसकी योजना दिखती है।"
updated: 2026-12-22
order: 10
translation: machine
sourceHash: "0d72b4ad7953"
---

standard input और output टर्मिनल हों, तो बिना आर्ग्युमेंट के `ccam` चलाने पर पूरी स्क्रीन का डैशबोर्ड खुलता है। वरना ccam वही सूची प्रिंट करता है जो `ccam list` देता है। डैशबोर्ड में हर अकाउंट अपने उपयोग और ग्रुप के साथ दिखता है, और कमांड वाले सारे काम यहीं से हो जाते हैं: Claude Code शुरू करना, अकाउंट जोड़ना, लॉग इन करना, ग्रुप बदलना, फ़ोल्डर के नियम तय करना, background sessions देखना, जाँचना और ठीक करना। कोई अकाउंट शुरू करते ही, या किसी background session से जुड़ते ही, डैशबोर्ड बंद हो जाता है। अकाउंट जोड़ते या लॉग इन करते समय वह थोड़ी देर के लिए टर्मिनल छोड़ देता है और काम पूरा होते ही लौट आता है।

```console
 ccam v0.14.0 · 3 accounts · 2 groups               ✔ default · ▸ this folder · • running

  Accounts   Agents   Groups   Folders   Extensions   Sign-ins   Health   Settings   auto_switch off
 Your Claude accounts and their usage limits; enter launches the selected one.

 All accounts (2 of 3)  5-hour ████░░░░  48%   Weekly ██████░░  70%   Fable ████░░░░  49%
    # Account       5-hour        Weekly        Fable         Last  Groups
   1. personal ✔  ↻  72% 1h 40m    41% 3d 6h     88% 3d 6h    -     default
 ❯ 2. work      ▸•   25% 4h 12m   100% 22m       10% 5d 2h    -     default team
   3. side          ✘ not logged in                           -     no group

 enter to launch · n for most room · r to refresh · a to add · ? for shortcuts
```

टैब के नामों के नीचे वाली लाइन एक वाक्य में बताती है कि मौजूदा टैब किस काम का है। टर्मिनल ज़्यादा चौड़ा हो, तो Accounts टैब में हर अकाउंट का ईमेल भी दिखता है। लगभग 100 कॉलम या उससे चौड़े टर्मिनल पर, हर टैब में टैब वाली लाइन के आख़िर में दिखता है कि [`auto_switch`](/features/auto-switch) चालू है या नहीं (Linux और macOS पर; Windows इसे अनदेखा करता है); [Settings टैब](#the-settings-tab) इसे चालू या बंद करता है। यह चालू हो, तो Health टैब बताता है कि इसके लिए अभी क्या बाक़ी है: Claude Code 2.1.214 या उसके बाद का वर्ज़न, और Claude सब्सक्रिप्शन से साइन इन करने वाले हर अकाउंट में चालू ccam plugin। जब तक [प्राथमिकताएँ](/docs/account-selection#priority) चालू हैं, जहाँ जगह हो वहाँ टैब वाली लाइन में `priority on` भी दिखता है, और Accounts टैब में `Prio` नाम का एक कॉलम जुड़ जाता है (`-` यानी कोई प्राथमिकता नहीं)। जब अकाउंट किसी ऐसी [strategy](/docs/account-selection#choosing-by-usage) से चुने जाते हैं जो डिफ़ॉल्ट नहीं है, तो जहाँ जगह हो वहाँ टैब वाली लाइन उसका नाम बताती है: `by weekly reset`, `by 5-hour reset` या `by balance`। टर्मिनल तंग हो, तो वह सबसे पहले `priority on` हटाता है, फिर strategy।

हर बार खुलते समय डैशबोर्ड background में GitHub से पूछता है कि ccam की कोई नई रिलीज़ आई है या नहीं। पहली स्क्रीन इस जवाब का इंतज़ार नहीं करती, और आप ऑफ़लाइन हों, तो कुछ नहीं दिखता। नई रिलीज़ मिलने पर शीर्षक के नीचे एक लाइन उसे इंस्टॉल करने का सुझाव देती है:

```console
 ● ccam 0.10.2 is available (you have 0.10.1) · press U to update
```

`U` दबाने पर डैशबोर्ड पहले पूछता है, फिर ठीक [`ccam update`](/features/update) की तरह अपडेट करता है: रिलीज़ को उसके SHA-256 checksums से मिलाकर जाँचता है और एक ही क़दम में ccam की जगह नई रिलीज़ रख देता है। आप जिस डैशबोर्ड में हैं, वह अब भी पुराना वर्ज़न है, इसलिए उससे बाहर निकलकर `ccam` फिर से शुरू करें। अगर अपडेट यहाँ से नहीं हो सकता, जैसे `.deb` पैकेज से इंस्टॉल किए गए ccam में, तो डैशबोर्ड वही सलाह दिखाता है जो `ccam update` देता है, और अपडेट का सुझाव बना रहता है।

पहली स्क्रीन सिर्फ़ `config.toml` पढ़कर 100 ms से काफ़ी कम समय में बन जाती है। फिर जैसे-जैसे अकाउंट जवाब देते हैं, उनके उपयोग के आँकड़े भरते जाते हैं। हर सीमा का अपना कॉलम है: 5 घंटे की विंडो, सभी मॉडल की साप्ताहिक विंडो और Fable की अपनी साप्ताहिक विंडो। `-` का मतलब है कि अकाउंट में ऐसी कोई विंडो नहीं है। कॉलम में इस्तेमाल हुआ प्रतिशत और विंडो के रीसेट होने तक बचा समय (`1h 40m`, `3d 6h`) दिखता है, और डैशबोर्ड खुला रहने तक यह समय घटता रहता है। लगभग 94 कॉलम या उससे चौड़े टर्मिनल पर प्रतिशत के आगे एक पट्टी भी बनती है। प्रतिशत 80% पर पीला और 100% पर लाल हो जाता है। `↻` बताता है कि अकाउंट के पास एक limit reset बचा है, जिसे Claude Code के `/limit-reset` से इस्तेमाल किया जा सकता है। यह बात ccam को सिर्फ़ उस जानकारी से पता चलती है जो Claude Code ने पिछले तीन दिनों में उस अकाउंट के फ़ोल्डर में आख़िरी बार चलते समय सेव की थी। इसलिए जिस अकाउंट पर यह निशान नहीं है, उसके पास भी limit reset हो सकता है, और डैशबोर्ड यह नहीं बता सकता कि कितने हैं। उपयोग की जाँच विफल हो जाए, तो cache में रखे मान हल्के रंग में दिखते हैं। जिस विंडो को Claude Code ने भरी हुई बताया है, वह अपने रीसेट तक 100% दिखाती है।

जिस अकाउंट का access token एक्सपायर हो चुका है, जैसा कुछ घंटे इस्तेमाल न करने पर हो जाता है, उस पर पहले उसके cache में रखे मान हल्के रंग में दिखते हैं। इस बीच ccam token renew करता है, जैसे [`ccam usage --refresh`](/features/usage#expired-logins) करता है, और फिर ताज़ा मान दिखाता है। अगर token renew न हो सका, तो मान हल्के रंग में ही रहते हैं, या कोई मान न हो तो हल्के रंग में `⚠ token expired` दिखता है। उदाहरण के लिए, macOS कीचेन के बाहर ccam चल रहे अकाउंट का लॉगिन renew नहीं करता। जब किसी दूसरे अकाउंट के फ़ोल्डर में वही लॉगिन हो, तो ccam उसे तभी renew करता है जब आप `r` दबाएँ, क्योंकि renewal से दूसरा अकाउंट लॉग आउट हो जाता है। `⚠ login expired` का मतलब है कि अकाउंट को `ccam login` चाहिए।

दो या ज़्यादा अकाउंट हों, तो टेबल के ऊपर वाली लाइन दिखाती है कि सभी अकाउंट्स की सीमाओं का कितना हिस्सा इस्तेमाल हुआ है: हर विंडो के लिए उसे रिपोर्ट करने वाले अकाउंट्स का औसत प्रतिशत, जिसमें सीमा पर पहुँचा अकाउंट 100% गिना जाता है। `All accounts (2 of 3)` का मतलब है कि एक अकाउंट का डेटा नहीं है (अभी लोड हो रहा है, लॉग आउट है, या API key वाला है)। Fable में सिर्फ़ वे अकाउंट गिने जाते हैं जिनमें Fable की विंडो है। लगभग 75 कॉलम से तंग टर्मिनल पर यह लाइन प्रतिशत बिना पट्टी के दिखाती है, और लगभग 62 कॉलम से नीचे यह `All (2 of 3)` से शुरू होती है। जब सारे अकाउंट स्क्रीन पर न समा पाएँ, तब यह लाइन और कॉलम के शीर्षक उनके ऊपर बने रहते हैं, और `↑ 2 more` तथा `↓ 1 more` नज़र से बाहर के अकाउंट गिनते हैं।

## टैब

| टैब | क्या दिखाता है | कुंजियाँ |
| --- | --- | --- |
| Accounts | नंबर, नाम, ईमेल, 5 घंटे, साप्ताहिक और Fable का उपयोग और हर रीसेट तक बचा समय, आख़िरी इस्तेमाल, ग्रुप; `✔` डिफ़ॉल्ट, `▸` इस फ़ोल्डर का अकाउंट, `•` चल रहा है (ccam के बिना शुरू हुआ Claude Code भी: सीधे चलाया गया `claude`, कोई IDE, background sessions और उनका daemon), `↻` के पास बिना इस्तेमाल हुआ limit reset है | नीचे देखें |
| Agents | वही जो [`ccam agents`](/features/agents) दिखाता है: हर अकाउंट के background sessions और खुले sessions, उनकी स्थिति, फ़ोल्डर और शुरू होने के समय के साथ (नीचे देखें) | `enter` session से जुड़ें (`ccam attach` की तरह), `x` रोकें, `r` फिर से लोड करें |
| Groups | हर ग्रुप, वह क्या साझा करता है और उसके अकाउंट, और वे अकाउंट जो किसी ग्रुप में नहीं हैं | `enter` बदलें, `n` नया ग्रुप, `e` नाम बदलें, `x` हटाएँ |
| Folders | [`ccam folder`](/features/folder) के नियम और उनमें से यहाँ लागू होने वाला नियम, तब भी जब आप इस फ़ोल्डर तक symbolic link से पहुँचे हों (नए नियम लिंक को असली पाथ में बदलकर सेव होते हैं) | `n` यहाँ कोई अकाउंट इस्तेमाल करें, `enter` बदलें, `x` हटाएँ |
| Extensions | वही जो [`ccam ext`](/features/ext) दिखाता है: हर एक्सटेंशन एक बार, उन ग्रुप के साथ जिनसे वह आता है; `off:` के बाद वे अकाउंट जिनमें वह plugin चालू नहीं है; अकाउंट के अपने वे सर्वर जो सिर्फ़ इस फ़ोल्डर पर लागू होते हैं; `This folder's project`; और वे समस्याएँ जो किसी अकाउंट की नहीं हैं | `r` फिर से लोड करें |
| Sign-ins | वे MCP सर्वर जिनमें हर अकाउंट को अभी साइन इन करना है, साइन-इन लिंक और उसकी स्थिति के साथ (नीचे देखें) | `enter` लिंक खोलें, `o` इंतज़ार कर रहे सभी लिंक खोलें, `p` redirect URL पेस्ट करें, `x` छोड़ें, `r` फिर से जाँचें |
| Health | वही जो [`ccam doctor`](/features/doctor) बताता है, हर अकाउंट का एक बॉक्स (नीचे देखें) | `f` चुना हुआ बॉक्स ठीक करें, `F` सब ठीक करें (`doctor --fix`), `↑`/`↓` एक बॉक्स से दूसरे पर जाएँ |
| Settings | [प्राथमिकताएँ](/docs/account-selection#priority) चालू हैं या नहीं, अकाउंट [उपयोग के हिसाब से कैसे चुने जाते हैं](/docs/account-selection#choosing-by-usage), और [`auto_switch`](/features/auto-switch) चालू है या नहीं (नीचे देखें) | `↑`/`↓` ऊपर-नीचे जाएँ, `enter` चालू या बंद करें, या चुनें |

`←`/`→` या `Tab` से टैब बदलते हैं, और `?` मौजूदा टैब की कुंजियाँ दिखाता है। `r` उपयोग के आँकड़े ताज़ा करता है: थोड़ी देर वाली cache को छोड़कर फिर से पूछता है और एक्सपायर हुए access token renew करता है। साथ ही वह Agents, Extensions, Sign-ins और Health टैब दोबारा लोड करता है। `q` या `Esc` से डैशबोर्ड बंद होता है। अगर token renew करने की request पहले ही जा चुकी है, तो डैशबोर्ड बंद होने से पहले, और किसी अकाउंट को शुरू करने से पहले भी, उसके जवाब का इंतज़ार करता है: हो सकता है सर्वर ने refresh token बदल दिया हो, और नया लॉगिन सिर्फ़ उसी जवाब में होता है।

## Accounts टैब की कुंजियाँ

| कुंजी | क्या करती है |
| --- | --- |
| `Enter` | चुने हुए अकाउंट से Claude Code शुरू करें |
| `1`–`9` | उस नंबर वाले अकाउंट पर जाएँ; 12 के लिए जल्दी-जल्दी `1` `2` टाइप करें। शुरू सिर्फ़ `Enter` से होता है |
| `↑`/`↓`, `k`/`j` | ऊपर-नीचे जाएँ |
| `n` | वह अकाउंट शुरू करें जिसे [`ccam next --auto`](/features/next) चुनता ([कैसे](/docs/account-selection#choosing-by-usage)) |
| `o` | विकल्पों के साथ शुरू करें: `--continue`, `--resume`, दूसरे आर्ग्युमेंट या dry run |
| `u` | उपयोग का ब्योरा: 5 घंटे, साप्ताहिक और मॉडल वाली विंडो और उनके रीसेट, अकाउंट के पास बिना इस्तेमाल हुआ limit reset है या नहीं, और आँकड़े कहाँ से आए |
| `a` | अकाउंट जोड़ें (नीचे बताया गया विज़र्ड) |
| `l` | फिर से लॉग इन करें |
| `s` | अकाउंट के ग्रुप चुनें |
| `d` | इसे डिफ़ॉल्ट अकाउंट बनाएँ |
| `f` | इसे मौजूदा फ़ोल्डर में इस्तेमाल करें |
| `e` | नाम बदलें |
| `c` | शॉर्टकट कमांड सेट करें या हटाएँ |
| `p` | अकाउंट की [प्राथमिकता](/docs/account-selection#priority) सेट करें: 1 या उससे बड़ी संख्या, छोटा नंबर पहले इस्तेमाल होता है; खाली का मतलब कोई प्राथमिकता नहीं। प्राथमिकताएँ सिर्फ़ तब गिनी जाती हैं जब वे [Settings टैब](#the-settings-tab) में चालू हों |
| `x` | अकाउंट हटाएँ (पहले पूछता है, और No पहले से चुना रहता है) |

## Health टैब

Health टैब खुलते ही [`ccam doctor`](/features/doctor) की जाँचें चलाता है और नतीजे उसी रूप में दिखाता है: सबसे ऊपर एक लाइन, जिसमें हर अकाउंट का एक निशान होता है, और उसके नीचे हर अकाउंट का एक बॉक्स। बॉक्स की हर पंक्ति एक जाँचा गया हिस्सा है, सबसे पहले `Folder`, `Login` और `Share links`। हर पंक्ति पर एक निशान होता है: `✔` ठीक है, `ℹ` जानकारी, `⚠` चेतावनी या `✘` त्रुटि। इससे एक नज़र में दिख जाता है कि किस अकाउंट में समस्या है और कहाँ। जो नतीजे किसी अकाउंट के नहीं हैं, वे `General` बॉक्स में जाते हैं।

```console
 ✘ personal   ⚠ work

 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

 4 problems; f repairs the selected box, F all of them (ccam doctor --fix).
```

`↑`/`↓` से एक बॉक्स से दूसरे पर जाते हैं, और चुने हुए बॉक्स का बॉर्डर हाइलाइट रंग में होता है। `f` सिर्फ़ चुने हुए बॉक्स को ठीक करता है, वैसे ही जैसे `ccam doctor --fix` करता: किसी अकाउंट के बॉक्स पर सिर्फ़ उसी अकाउंट को, और `General` बॉक्स पर उन नतीजों को जो किसी अकाउंट के नहीं हैं (plugin पाथ और शॉर्टकट)। बाक़ी अकाउंट सिर्फ़ दोबारा जाँचे जाते हैं। ठीक करने से पहले डैशबोर्ड पूछता है (``Like `ccam doctor --fix`: missing links and group folders are made, and a real file where a link belongs is backed up first; where the group has its own copy, the account then sees the group's. Nothing is lost.``), और जिस बॉक्स में ठीक करने को कुछ नहीं है, वहाँ बस `nothing to repair in <name>` दिखता है। `F` सब कुछ एक साथ ठीक करता है, `ccam doctor --fix` की तरह, और `r` दोबारा जाँच करता है।

## Agents टैब

Agents टैब वही दिखाता है जो [`ccam agents`](/features/agents) प्रिंट करता है: हर अकाउंट के background sessions और खुले sessions, और यह कि हर session किस अकाउंट का है। टैब पहली बार खोलने पर, `r` दबाने पर, किसी session को रोकने के बाद और कॉन्फ़िग बदलने के बाद, डैशबोर्ड सभी अकाउंट्स के Claude Code से एक साथ पूछता है (`claude agents --json`, हर एक का timeout 15 सेकंड)। जब तक सबका जवाब न आ जाए, टैब में `Asking every account's Claude Code for its sessions…` दिखता है।

```console
  Accounts   Agents   Groups   Folders   Extensions   Sign-ins   Health   Settings   auto_switch off
 Background agents and open sessions of every account; enter attaches to one.

    Account   ID        Name   State          Folder      Started
 ❯  work      -         -      open (busy)    ~/code/web  now
    personal  49ec0028  probe  blocked, idle  ~/code/app  12m

 ✘ lab: could not list its sessions: exit status 1 'claude agents --json' is
   not available in this environment.

 enter to attach · x to stop · r to reload · ? for shortcuts
```

`State` बताता है कि background session किस स्थिति में है और उसका process क्या कर रहा है। interactive session के लिए वहाँ `open` लिखा होता है, ठीक `ccam agents` की तरह। जिस अकाउंट से जानकारी नहीं मिल पाती, उसके लिए सूची के नीचे `✘` वाली लाइन में वह दिखता है जो Claude Code ने कहा, जैसे ऊपर `lab` के लिए, जिसका agent view बंद है। पूरे हो चुके background sessions सूची में नहीं आते (`ccam agents --all` उन्हें भी दिखाता है)। अगर सभी अकाउंट्स ने जवाब दे दिया और किसी में कोई session नहीं है, तो टैब में ``No sessions. Start one in the background with `ccam <account> --bg "…"`.`` दिखता है। कम चौड़े टर्मिनल पर टैब पहले `Started`, फिर `Name` और फिर `Folder` कॉलम हटाता है, और लंबे फ़ोल्डर पाथ को बाईं ओर से छोटा कर देता है।

किसी background session पर `Enter` दबाने से डैशबोर्ड बंद हो जाता है और वह session इसी टर्मिनल में अपने अकाउंट से खुल जाता है, जैसे `ccam attach <id>` से खुलता है। इसके बाद डैशबोर्ड वापस नहीं आता (Claude Code में `←` उसके agent view पर ले जाता है और `Ctrl+Z` shell पर)। खुले session की कोई ID नहीं होती, इसलिए उस पर `Enter` और `x` बस यह बताते हैं कि इसके लिए background session चाहिए। `x` पहले पूछता है, और `No, keep it` पहले से चुना रहता है: ``It runs as personal. Like `ccam personal stop 49ec0028`, Claude Code stops it and keeps its conversation, which `ccam attach 49ec0028` opens again.`` हाँ कहने पर ccam उसी अकाउंट से `claude stop <id>` चलाता है, फिर ``49ec0028 (personal) stopped; `ccam attach 49ec0028` opens it again`` दिखाता है या बताता है कि session क्यों नहीं रुका, और सूची दोबारा पढ़ता है।

## Sign-ins टैब

हर अकाउंट MCP सर्वरों में अपना अलग साइन-इन रखता है, इसलिए जिस सर्वर को पाँच अकाउंट लोड करते हैं, उसके लिए पाँच साइन-इन चाहिए। Sign-ins टैब ये सब एक ही स्क्रीन पर दिखाता है और इन्हें आपके लिए शुरू भी करता है। टैब खोलने पर और `r` दबाने पर ccam मौजूदा फ़ोल्डर में सभी अकाउंट्स से एक साथ `claude mcp list` चलाता है, हर एक का timeout 60 सेकंड, और वे सर्वर रख लेता है जिन्हें यह `Needs authentication` बताता है: अकाउंट के अपने सर्वर, फ़ोल्डर के मंज़ूर किए गए प्रोजेक्ट सर्वर, plugin सर्वर और claude.ai connectors। जो सर्वर अकाउंट को सिर्फ़ डिफ़ॉल्ट `mcp_strategy = "flag"` वाले किसी ग्रुप से मिलते हैं, वे सूची में नहीं आते, क्योंकि ccam उन्हें Claude Code को सिर्फ़ session लॉन्च करते समय देता है, और `claude mcp list` और `claude mcp login` उन्हें नहीं देखते। ग्रुप के जो सर्वर अकाउंट की `.claude.json` में कॉपी होते हैं, `mcp_strategy = "sync"` के साथ या Remote Control के लिए, वे सूची में आते हैं ([MCP साझा करना](/features/mcp#how-it-works))।

जैसे-जैसे अकाउंट्स जवाब देते हैं, `Checking 3 accounts…` के नीचे पंक्तियाँ आती जाती हैं। सभी अकाउंट्स का जवाब आ जाने के बाद ccam हर पंक्ति के लिए उसी अकाउंट से `claude mcp login <server> --no-browser` चलाता है, एक बार में छह; बाक़ी पंक्तियों में जगह ख़ाली होने तक `queued` दिखता है।

```console
  Accounts   Agents   Groups   Folders   Extensions   Sign-ins   Health   Settings   auto_switch off
 MCP servers each account still has to sign in to; open the links to sign in.

 ❯  personal  linear                                                          ✓ signed in
    personal  plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 3:41
    side      linear                ✗ the login ended without storing a token
    work      claude.ai Gmail       https://claude.ai/api/organizations/x/m…  open link
              sign in to claude.ai as me@work.example first
    work      plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 4:11

 enter open link · o open all · p paste redirect URL · x skip · r check again
```

हर लिंक टर्मिनल का hyperlink है, जिसे ज़्यादातर टर्मिनल Ctrl+click या Cmd+click से खोलते हैं। `Enter` चुना हुआ लिंक ब्राउज़र में खोलता है, और `o` पहले पूछता है, फिर इंतज़ार कर रहे सभी लिंक खोलता है; ccam अपने-आप ब्राउज़र में कोई टैब नहीं खोलता। Claude Code ब्राउज़र का पाँच मिनट इंतज़ार करता है, और स्थिति वाला हिस्सा यह समय उलटी गिनती में दिखाता है। समय ख़त्म होने पर ccam साइन-इन फिर से शुरू करता है और पंक्ति को नया लिंक मिलता है, जब तक डैशबोर्ड खुला रहे।

ब्राउज़र में मंज़ूरी देने के बाद पंक्ति `✓ signed in` हो जाती है। ccam यह अकाउंट के सेव किए हुए token से पहचानता है, इस बात से नहीं कि लॉगिन कैसे ख़त्म हुआ। लॉगिन सबसे पहले सर्वर का मौजूदा token रद्द करता है, इसलिए ccam लॉगिन सिर्फ़ उसी सर्वर के लिए शुरू करता है जिसका token अकाउंट के पास नहीं है, और हर बार शुरू करने से ठीक पहले यह फिर से जाँचता है; अगर वह अकाउंट के साइन-इन नहीं पढ़ पाता, तो पंक्ति विफल हो जाती है। अगर ccam के किसी सर्वर के लिए कोई लॉगिन शुरू करने से पहले ही अकाउंट के पास उसका token हो, जैसे तब जब token सेव होने के बाद सर्वर का पता बदल गया हो, तो उस सर्वर को कोई लिंक नहीं मिलता: उसकी पंक्ति में `has a token already; sign in again with /mcp in Claude Code` दिखता है।

विफल हुई पंक्ति में `✗` और वजह बताने वाली एक लाइन दिखती है। लगातार तीन timeout, जिनमें से हर एक अपने शुरू होने के ढाई मिनट के अंदर हुआ हो, भी पंक्ति को इसी तरह ख़त्म कर देते हैं। `x` किसी साइन-इन को अगली जाँच तक छोड़ देता है, और `r` सभी अकाउंट्स को फिर से जाँचता है और विफल हुई या छोड़ी गई पंक्तियाँ फिर से शुरू करता है।

claude.ai connector Claude अकाउंट के साथ आता है, इसलिए जो अकाउंट्स असल में एक ही Claude अकाउंट हैं, उनकी connector वाली पंक्ति एक ही होती है। उसका लिंक उसी claude.ai अकाउंट में साइन इन करता है जिसमें उस समय ब्राउज़र साइन इन है, इसलिए पंक्ति बताती है कि कौन-सा अकाउंट इस्तेमाल करना है (`sign in to claude.ai as me@work.example first`), और `o` connectors के लिंक नहीं खोलता: हर एक को `Enter` से खोलें। ccam यह नहीं देख सकता कि connector का साइन-इन पूरा हुआ या नहीं। `Enter` से लिंक खुलने के बाद स्थिति `open link` से `opened` हो जाती है, अगली जाँच में साइन इन हो चुका connector सूची में नहीं आता, और connector Claude Code की अगली शुरुआत से काम करता है।

जिस मशीन तक आप SSH से पहुँचते हैं, उस पर ब्राउज़र किसी दूसरे कंप्यूटर पर चलता है। मंज़ूरी देने के बाद ब्राउज़र `http://localhost:…/callback?code=…&state=…` जैसे पते पर जाता है जो खुलता नहीं, और टैब में `On a remote machine, press p and paste the address from the browser after approving.` दिखता है। `p` वह पता लेकर इंतज़ार कर रहे लॉगिन को दे देता है। ccam पहले जाँचता है कि पता चुनी हुई पंक्ति के मौजूदा लिंक का ही है, और किसी दूसरी पंक्ति या एक्सपायर हुए लिंक का पता `this redirect URL belongs to another sign-in or an expired link` कहकर मना कर देता है। connector के पास पेस्ट करने के लिए कोई पता नहीं होता।

जब आप दूसरे टैब देख रहे होते हैं, तब भी साइन-इन चलते रहते हैं। डैशबोर्ड बंद होने पर ये रुक जाते हैं, तब भी जब डैशबोर्ड अकाउंट जोड़ने या लॉग इन करने के लिए टर्मिनल सौंपता है। जिस अकाउंट की जाँच नहीं हो पाई, उसके लिए सूची के नीचे एक लाइन आती है, जैसे `could not check: claude mcp list did not finish within 1m0s`। जब किसी साइन-इन की ज़रूरत नहीं होती, तो टैब में `Every account is signed in to every MCP server it loads.` दिखता है।

## Settings टैब

Settings टैब में वे चुनाव हैं जो किसी एक अकाउंट पर नहीं, हर अकाउंट पर लागू होते हैं। `↑`/`↓` इसकी छह पंक्तियों के बीच जाते हैं और `Enter` कर्सर वाली पंक्ति को बदलता है। हर बदलाव उसी समय `config.toml` में सेव हो जाता है, और स्टेटस लाइन बताती है कि क्या बदला।

```console
  Accounts   Agents   Groups   Folders   Extensions   Sign-ins   Health   Settings   auto_switch off
 How ccam chooses accounts and what it does at a usage limit.

 Priority
 ❯ [✔] Use priorities        lowest priority number first (p on Accounts)

 Choose accounts by
   (●) Most room now         the least 5-hour use, then weekly
   ( ) Weekly reset soonest  waste no weekly quota
   ( ) 5-hour reset soonest  waste no 5-hour quota
   ( ) Even weekly use       the most weekly quota left per day

 At a usage limit
   [ ] auto_switch           move a session to another account with room

 enter to change · ↑/↓ to move · ? for shortcuts
```

- `Use priorities` से `use_priority` चालू या बंद होता है। अकाउंट का नंबर आप Accounts टैब में `p` से सेट करते हैं, और ये नंबर तभी गिने जाते हैं जब यह चालू हो ([प्राथमिकता](/docs/account-selection#priority))। स्टेटस लाइन `priority is on: the lowest number with room goes first` या `priority is off: accounts are chosen by usage alone` कहती है।
- `Choose accounts by` के नीचे की चार पंक्तियाँ [strategies](/docs/account-selection#choosing-by-usage) हैं, और निशान वाली पंक्ति इस्तेमाल में है। किसी दूसरी पंक्ति पर `Enter` उसे चुनता है और `auto_strategy` के रूप में सेव करता है: `Most room now` यानी `headroom`, `Weekly reset soonest` यानी `expiring-weekly`, `5-hour reset soonest` यानी `expiring` और `Even weekly use` यानी `balance`। `headroom` डिफ़ॉल्ट है, इसलिए `Most room now` चुनने पर फ़ाइल से `auto_strategy` हट जाता है। स्टेटस लाइन, जैसे, `accounts are now chosen by weekly reset soonest (expiring-weekly)` कहती है। निशान वाली पंक्ति पर `Enter` कुछ नहीं लिखता। अगर `config.toml` में ऐसा `auto_strategy` हो जिसे ccam नहीं जानता, तो किसी भी पंक्ति पर निशान नहीं होता, और कोई भी पंक्ति चुनने से वह बदल जाता है।
- `auto_switch` इसी नाम की सेटिंग को चालू या बंद करता है (Linux और macOS)। `Enter` इसे तुरंत बंद कर देता है। चालू करने से पहले यह पूछता है, क्योंकि यह आपके sessions को अकाउंट्स के बीच ले जाता है, और यह Anthropic की शर्तों के अनुरूप है या नहीं, यह आपका फ़ैसला है ([ब्योरा](/features/auto-switch#anthropic-s-terms))। यह उसके बाद शुरू होने वाले sessions पर लागू होता है। Windows इस सेटिंग को अनदेखा करता है: पंक्ति हल्के रंग में दिखती है और उस पर `ignored on Windows` लिखा होता है, और `Enter` यही बताता है और कुछ सेव नहीं करता।

## ग्रुप बदलना

Groups टैब पर `Enter` से एडिटर खुलता है: बाईं ओर आइटम, दाईं ओर अकाउंट। `Tab` से एक तरफ़ से दूसरी तरफ़ जाते हैं और `Space` से किसी चीज़ को चुनते या हटाते हैं। अगर किसी अकाउंट को कोई आइटम पहले से दूसरे ग्रुप से मिल रहा है, तो वह आइटम धूसर दिखता है और साथ में वजह लिखी होती है। जिस अकाउंट को कोई आइटम दो बार मिलता, वह भी इसी तरह धूसर दिखता है, क्योंकि एक आइटम सिर्फ़ एक ग्रुप से आ सकता है। `Enter` दबाने पर योजना दिखती है:

```console
 ──────────────────────────────────────────────────────────────────────────────
  Groups of side

  ● side  +history (group team)
    ⎿  link     projects, history.jsonl: profiles/side → groups/team

  Do you want to apply this plan?
  ❯ 1. Yes
    2. No
```

अगर कोई फ़ाइल ग्रुप की कॉपी से अलग है, तो ccam पहले पूछता है कि क्या करना है (ग्रुप वाली रखें, मेरी इस्तेमाल करें या दोनों को मिलाएँ)। फिर बदलाव background में उसी कोड से चलता है जिससे [`ccam group`](/features/share) चलता है: पहले कॉन्फ़िग सेव होता है, फिर हर अकाउंट का डेटा बारी-बारी से अपनी नई जगह जाता है, और मूल फ़ाइलें `.ccam-backup/` में चली जाती हैं। जो अकाउंट MCP साझा करना छोड़ता है, उसकी `.claude.json` में ग्रुप के सर्वर बने रहते हैं।

जिस बदलाव से किसी चल रहे अकाउंट का डेटा अपनी जगह से हटता, उसे ccam उस अकाउंट का नाम बताकर मना कर देता है, भले ही वह अकाउंट योजना खुली रहने के दौरान शुरू हुआ हो। अगर इस बीच किसी दूसरे ccam process ने ग्रुप बदल दिए और योजना पुरानी पड़ गई, तो ccam उसे `the groups changed while this plan waited; nothing was moved, make the change again` कहकर मना कर देता है। जब कोई दूसरा ccam process ग्रुप बदल रहा हो, तब नया बदलाव, नाम बदलना या हटाना `another ccam process is changing the groups right now` दिखाता है। अगर कोई बदलाव आधे में रुक गया था, तो ये काम तब तक रुके रहते हैं जब तक Health टैब पर `F` (या `ccam doctor --fix`) उसे पूरा न कर दे।

## अकाउंट जोड़ना

`a` वही विज़र्ड खोलता है जो टर्मिनल में `ccam add` चलाने पर खुलता है:

1. अकाउंट का नाम।
2. साइन-इन का तरीका: अभी Claude सब्सक्रिप्शन से (ब्राउज़र में), [API key](/features/api) से, या Claude सब्सक्रिप्शन से बाद में।
3. API key के लिए: हर लॉन्च पर ccam key कहाँ से पढ़े (`env:NAME` या `command:COMMAND`), endpoint, key किस तरह भेजी जाए, और मॉडल।
4. किन ग्रुप में शामिल होना है; `default` पहले से चुना रहता है (अगर अभी कोई ग्रुप नहीं है, तो यहाँ दिखता है कि `default` ग्रुप क्या साझा करेगा)।
5. शॉर्टकट कमांड, अगर आप चाहें।
6. पुष्टि के लिए सारांश।

`Esc` एक क़दम पीछे ले जाता है, और पहले क़दम पर विज़र्ड बंद कर देता है।

## अकाउंट हटाना

`x` कुछ भी करने से पहले पूछता है, और No पहले से चुना रहता है। साथ ही वह बताता है कि हटाने पर क्या होगा: `It is logged out first (its login is revoked), then its folder goes to ccam's trash; the groups' shared files stay.` API key वाले अकाउंट में रद्द करने लायक कोई लॉगिन नहीं होता, और अगर वही लॉगिन किसी दूसरे अकाउंट के पास भी है, तो ccam अकाउंट को लॉग आउट नहीं करता। import किए गए अकाउंट का फ़ोल्डर बना रहता है: `It was imported, so its folder /home/me/.claude stays where it is: it leaves its groups first and keeps a copy of what they share, then ccam forgets it.`

## रंग

ccam रंगों का इस्तेमाल उसी तरह करता है जैसे Claude Code का टर्मिनल UI, इसलिए दोनों साथ में मेल खाते हैं। हर ग्रुप के नाम का रंग उसके नाम से तय होता है। ccam टर्मिनल से उसका background रंग पूछता है और उसी हिसाब से लाइट या डार्क थीम चुनता है। थीम ख़ुद चुननी हो, तो उसे `config.toml` में सबसे ऊपर लिखें, यानी पहले `[[group]]`, `[[profile]]` या `[[folder]]` से ऊपर:

```toml
theme = 'dark'   # auto (default), dark, light, dark-daltonized, light-daltonized, dark-ansi, light-ansi
```

`-daltonized` थीम उन लोगों के लिए हैं जिन्हें लाल और हरे रंग में फ़र्क़ करने में दिक़्क़त होती है, और `-ansi` थीम टर्मिनल के अपने 16 रंग इस्तेमाल करती हैं। `NO_COLOR` से रंग बंद हो जाते हैं।

## ~/.claude में जुड़ी चीज़ें कॉपी करना

कुछ टूल अपने skills, plugins, hooks या MCP सर्वर `~/.claude` और `~/.claude.json` में इंस्टॉल करते हैं। सीधे चलाया गया `claude` उन्हें पढ़ लेता है, पर ccam के अकाउंट्स नहीं पढ़ते। डैशबोर्ड हर बार खुलने पर ccam background में इन फ़ाइलों की तुलना उस रिकॉर्ड से करता है जो उसने पिछली बार देखा था। अगर अकाउंट्स तक कोई नई चीज़ पहुँचनी हो, तो कोई और डायलॉग खुला न होने पर ccam एक बार पूछता है:

```console
 ──────────────────────────────────────────────────────────────────────────────
  ~/.claude changed

  Since ccam last looked, ~/.claude gained:
    skills/        new: find-skills, review
    settings.json  adds hooks.SessionStart
    MCP servers    new: linear
  Copy them into every account (personal, work, side)?

  ❯ 1. Copy into every account
    2. No, skip these changes
```

- `1` इन्हें कॉपी करता है। हर आइटम उस ग्रुप में जाता है जो उसे साझा करता है, इसलिए उसके सभी सदस्यों को वह एक बार मिलता है। साथ ही वह हर उस अकाउंट के फ़ोल्डर में जाता है जिसे यह आइटम किसी ग्रुप से नहीं मिलता। स्टेटस लाइन बताती है कि किन अकाउंट्स को यह मिला।
- `2` यह नोट कर लेता है कि अभी `~/.claude` में क्या है और कुछ भी कॉपी नहीं करता: `skipped; ccam asks again when ~/.claude changes`।
- `Esc` डायलॉग बंद कर देता है और कुछ नोट नहीं करता, इसलिए अगला डैशबोर्ड दोबारा पूछता है।

पहली बार ccam के पास कोई रिकॉर्ड नहीं होता, इसलिए डायलॉग का शीर्षक `Copy from ~/.claude` होता है और उसमें वह सब आता है जो `~/.claude` में है पर अकाउंट्स में नहीं। अगर कुछ भी बदलने वाला न हो, तो डैशबोर्ड कुछ नहीं पूछता।

ccam ये कॉपी करता है: `settings.json`, `keybindings.json`, `CLAUDE.md`, फ़ोल्डर `agents`, `commands`, `skills`, `plugins`, `output-styles` और `rules`, और `~/.claude.json` के user MCP सर्वर। यानी वे आइटम जिन्हें कोई [ग्रुप](/features/share) साझा कर सकता है, बातचीत के इतिहास के बिना। जो चीज़ `~/.claude` से हटा दी गई, उसे ccam मिटाता नहीं है, और `hooks/`, `skills/synced/` और लॉगिन tokens को छोड़ देता है।

- अकाउंट ने जो फ़ाइल बदली है, वह जैसी है वैसी रहती है। ccam फ़ाइल तभी बदलता है जब अकाउंट की कॉपी वही हो जो ccam ने `~/.claude` में आख़िरी बार देखी थी; वरना स्टेटस लाइन `1 file differs in the accounts and stays as it is` पर ख़त्म होती है। `settings.json` और `keybindings.json` को बदलने की जगह मिलाया जाता है: नई keys जुड़ जाती हैं और अकाउंट की अपनी values बनी रहती हैं। plugin रजिस्ट्री के पाथ ग्रुप या अकाउंट के फ़ोल्डर की ओर कर दिए जाते हैं।
- plugin marketplace (`plugins/marketplaces/<name>`) एक ही checkout है, इसलिए ccam उसे या तो पूरा अपडेट करता है या बिल्कुल नहीं: सिर्फ़ तब, जब अकाउंट के पास अब भी वह पूरा वैसा ही हो जैसा ccam ने उसे आख़िरी बार `~/.claude` में देखा था। अगर अकाउंट ने उसकी कोई भी फ़ाइल बदली है, तो पूरा marketplace वैसा ही रहता है जैसा अकाउंट के पास है; अगर अकाउंट के पास ऐसा कोई marketplace नहीं है जो ccam ने पहले देखा था, तो उसका कुछ भी कॉपी नहीं होता। `~/.claude` में नया आया marketplace हर अकाउंट तक पहुँचता है।
- जो फ़ाइल बदली या मिलाई जाती है, उसे पहले उस ग्रुप या अकाउंट के फ़ोल्डर में `.ccam-backup/<time>/` में कॉपी किया जाता है।
- चल रहे अकाउंट की `.claude.json` तब नहीं लिखी जाती जब Claude Code भी उसे लिख सकता हो: उसके MCP सर्वर रुके रहते हैं, स्टेटस लाइन `MCP servers wait until no session runs in side` कहती है, और session ख़त्म होने के बाद अगला डैशबोर्ड दोबारा पूछता है।
- `~/.claude` और `~/.claude.json` को ccam केवल पढ़ता है। अपना रिकॉर्ड वह `~/.local/state/ccam/claude-home.json` में रखता है।

## सुरक्षा और विशेष स्थितियाँ

- डैशबोर्ड वही functions बुलाता है जो कमांड बुलाती हैं, इसलिए हर नियम यहाँ भी लागू होता है: डेटा की जगह बदलने से पहले योजना, चल रहे अकाउंट्स के लिए मनाही, बैकअप, और लॉगिन token जो कभी अपने अकाउंट से बाहर नहीं जाते।
- डैशबोर्ड का अपना कोई dry run नहीं है: बिना नाम के `ccam --dry-run` प्रिंट करता है कि इस फ़ोल्डर का अकाउंट कैसे शुरू होता, और किसी अकाउंट पर `o` दबाने से उस एक लॉन्च का dry run चुना जा सकता है।
- Claude Code शुरू करने या लॉगिन खोलने से पहले डैशबोर्ड टर्मिनल को पहले जैसी हालत में लौटा देता है।
- स्क्रीन किसी dialog के लिए छोटी पड़े, तो सबसे पहले टैब की पंक्तियाँ हटती हैं। लंबी लाइनें अगली लाइन में नहीं जातीं, बल्कि `…` के साथ कट जाती हैं। कम ऊँचाई वाली स्क्रीन पर इसके बाद ख़ाली लाइनें और टैब का विवरण हटते हैं, ताकि कुंजियों के संकेत वाली लाइन दिखती रहे। 40 कॉलम या 8 पंक्तियों से कम जगह में डैशबोर्ड बस `Too small: ccam needs 40x8 (now 36x7)` दिखाता है।
- कोई बदलाव, हटाना, अपडेट या मरम्मत लागू हो रही हो, तो `Ctrl+C` उसके पूरा होने का इंतज़ार करता है, और स्टेटस लाइन में `ccam quits when it is done.` दिखता है।
- `U` से ccam अपडेट हो जाने के बाद, अकाउंट जोड़कर या लॉग इन करके डैशबोर्ड पर लौटने पर अपडेट का सुझाव दोबारा नहीं दिखता।

## संबंधित

- [अकाउंट्स के बीच साझा करना](/features/share)
- [अकाउंट स्विच करना](/features/launch)
- [अकाउंट जोड़ना](/features/accounts)
- [हर अकाउंट का उपयोग](/features/usage)
