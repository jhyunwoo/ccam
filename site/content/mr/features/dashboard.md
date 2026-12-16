---
title: "डॅशबोर्ड"
description: "टर्मिनलवर ccam चालवले की खाती, गट, फोल्डरचे नियम, एक्स्टेंशन्स आणि तपासण्या दाखवणारा पूर्ण स्क्रीन डॅशबोर्ड उघडतो. प्रत्येक बदल आधी आपली योजना दाखवतो."
updated: 2026-12-16
order: 10
translation: machine
sourceHash: "3d97219dea37"
---

standard input आणि output टर्मिनल असतील तर आर्ग्युमेंटशिवाय चालवलेले `ccam` पूर्ण स्क्रीन डॅशबोर्ड उघडते. नसतील तर ते `ccam list` छापते. डॅशबोर्डमध्ये प्रत्येक खाते त्याच्या वापरासह आणि गटांसह दिसते, आणि कमांड्सने होणारी कामे इथूनच करता येतात: खाते सुरू करणे, जोडणे, लॉग इन करणे, गट बदलणे, फोल्डरचे नियम ठरवणे, पार्श्वभूमीतील सत्रांची यादी पाहणे, तपासणे आणि दुरुस्त करणे. खाते सुरू केले किंवा पार्श्वभूमीतील सत्र उघडले की डॅशबोर्ड बंद होतो. खाते जोडताना किंवा लॉग इन करताना तो थोडा वेळ टर्मिनल त्या कामासाठी सोडतो आणि ते संपले की परत येतो.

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

टॅबच्या नावांखालची ओळ सध्याचा टॅब कशासाठी आहे ते एका वाक्यात सांगते. टर्मिनल जास्त रुंद असेल तर Accounts टॅबमध्ये प्रत्येक खात्याचा ईमेलही दिसतो. टर्मिनल सुमारे 100 स्तंभ किंवा त्याहून रुंद असेल तर, कोणत्याही टॅबवर असलात तरी टॅबच्या ओळीच्या शेवटी [`auto_switch`](/features/auto-switch) चालू आहे की नाही ते दिसते (Linux आणि macOS; Windows वर त्याचा काही परिणाम होत नाही); [Settings टॅब](#the-settings-tab) ते चालू किंवा बंद करतो. ते चालू असेल तर त्याला अजून काय लागते त्याची यादी Health टॅब दाखवतो: Claude Code 2.1.214 किंवा त्यानंतरची आवृत्ती, आणि Claude subscription ने साइन इन करणाऱ्या प्रत्येक खात्यात चालू केलेले ccam plugin. [प्राधान्ये](/docs/account-selection#priority) चालू असताना, जागा असेल तिथे टॅबच्या ओळीत `priority on` असेही दिसते, आणि Accounts टॅबमध्ये `Prio` स्तंभ येतो (प्राधान्य नसेल तर `-`). खाती डीफॉल्टव्यतिरिक्त इतर [पद्धतीने](/docs/account-selection#choosing-by-usage) निवडली जात असतील तर, जागा असेल तिथे टॅबची ओळ ती पद्धत सांगते: `by weekly reset`, `by 5-hour reset` किंवा `by balance`. टर्मिनल अरुंद असेल तर आधी `priority on` गळते, मग पद्धतीचे नाव.

डॅशबोर्ड उघडताना प्रत्येक वेळी पार्श्वभूमीत GitHub ला ccam चे नवे रिलीज आले आहे का ते विचारतो. पहिली फ्रेम या उत्तराची कधीच वाट पाहत नाही, आणि तुम्ही ऑफलाइन असाल तर काहीच दिसत नाही. नवे रिलीज असेल तर शीर्षकाखालची एक ओळ ते घ्यायला सुचवते:

```console
 ● ccam 0.10.2 is available (you have 0.10.1) · press U to update
```

`U` दाबले की डॅशबोर्ड आधी विचारतो आणि मग [`ccam update`](/features/update) प्रमाणेच अपडेट करतो: ccam रिलीज त्याच्या SHA-256 checksums शी जुळवून तपासते आणि एकाच टप्प्यात जुन्या ccam ची जागा नव्याला देते. तुम्ही पाहत असलेला डॅशबोर्ड मात्र जुन्याच आवृत्तीचा असतो, म्हणून त्यातून बाहेर पडून `ccam` पुन्हा सुरू करा. इथून अपडेट करता येत नसेल, उदाहरणार्थ `.deb` पॅकेजमधून इन्स्टॉल केलेल्या ccam साठी, तर डॅशबोर्ड `ccam update` सारखाच सल्ला दाखवतो आणि अपडेटची सूचना तशीच ठेवतो.

पहिली फ्रेम फक्त `config.toml` वाचून 100 ms पेक्षा खूपच कमी वेळात तयार होते. प्रत्येक खात्याचे उत्तर येईल तसतसा त्याचा वापर भरत जातो. प्रत्येक मर्यादेचा स्वतंत्र स्तंभ असतो: 5 तासांची window, सगळ्या मॉडेल्सची साप्ताहिक window आणि Fable ची स्वतःची साप्ताहिक window. `-` म्हणजे त्या खात्याला अशी window नाही. स्तंभात वापरलेली टक्केवारी आणि window रीसेट व्हायला उरलेला वेळ (`1h 40m`, `3d 6h`) दिसतो, आणि डॅशबोर्ड उघडा असेपर्यंत हा वेळ कमी होत जातो. टर्मिनल सुमारे 94 स्तंभ किंवा त्याहून रुंद असेल तर टक्केवारीच्या आधी एक पट्टीही दिसते. टक्केवारी 80% ला पिवळी आणि 100% ला लाल होते. `↻` खूण असलेल्या खात्याकडे मर्यादा-रीसेटची न वापरलेली संधी असते; ती Claude Code मधील `/limit-reset` ने वापरता येते. Claude Code त्या खात्याच्या फोल्डरमध्ये शेवटचे चालले तेव्हा (तेही गेल्या तीन दिवसांत) त्याने जे साठवले, त्यावरूनच ccam ला हे कळते. त्यामुळे खूण नसलेल्या खात्याकडेही अशी संधी असू शकते, आणि त्या किती आहेत ते डॅशबोर्डला सांगता येत नाही. वापराची चौकशी अयशस्वी झाली तर cache मधले आकडे फिक्या रंगात दिसतात. Claude Code ने भरलेली म्हणून नोंदवलेली window रीसेट होईपर्यंत 100% दाखवते. access token कालबाह्य झाले असेल तर फिक्या अक्षरात `⚠ token expired` दिसते. Claude Code पुढच्या वेळी सुरू होताना त्याचे नूतनीकरण करते, आणि चालू नसलेल्या खात्यासाठी `r` हे नूतनीकरण `ccam usage --refresh` प्रमाणे आत्ताच करते. `⚠ login expired` दिसले तर मात्र त्या खात्यासाठी `ccam login` चालवावे लागते.

दोन किंवा अधिक खाती असतील तर टेबलच्या वरची ओळ सगळ्या खात्यांच्या मर्यादांपैकी किती वापरली गेली ते दाखवते: प्रत्येक window साठी, ती window नोंदवणाऱ्या खात्यांची सरासरी टक्केवारी, आणि मर्यादेवर पोहोचलेले खाते 100% धरले जाते. `All accounts (2 of 3)` म्हणजे एका खात्याचा डेटा नाही (अजून लोड होत आहे, लॉग आउट आहे, किंवा API key वापरते); Fable मध्ये फक्त Fable window असलेली खातीच मोजली जातात. सुमारे 75 स्तंभांपेक्षा अरुंद टर्मिनलमध्ये ही ओळ टक्केवारी पट्ट्यांशिवाय दाखवते, आणि सुमारे 62 स्तंभांखाली ती `All (2 of 3)` ने सुरू होते. सगळी खाती स्क्रीनवर मावत नसतील तर ही ओळ आणि स्तंभांची शीर्षके त्यांच्या वर तशीच राहतात, आणि `↑ 2 more` व `↓ 1 more` दिसत नसलेली खाती मोजतात.

## टॅब

| टॅब | काय दिसते | कळा |
| --- | --- | --- |
| Accounts | क्रमांक, नाव, ईमेल, 5 तासांचा, साप्ताहिक आणि Fable चा वापर आणि प्रत्येक रीसेटपर्यंतचा वेळ, शेवटचा वापर, गट; `✔` डीफॉल्ट खाते, `▸` या फोल्डरचे खाते, `•` चालू असलेले खाते (ccam शिवाय सुरू केलेले Claude Code सुद्धा: नुसते `claude`, IDE, पार्श्वभूमीतील सत्रे आणि त्यांचा daemon), `↻` मर्यादा-रीसेटची न वापरलेली संधी असलेले खाते | खाली पाहा |
| Agents | [`ccam agents`](/features/agents) दाखवते ती यादी: प्रत्येक खात्याची पार्श्वभूमीतील आणि उघडी सत्रे, त्यांची स्थिती, फोल्डर आणि सुरू झाल्याची वेळ (खाली पाहा) | `enter` सत्र उघडा (`ccam attach` प्रमाणे), `x` थांबवा, `r` पुन्हा लोड करा |
| Groups | प्रत्येक गट, तो काय शेअर करतो आणि त्यातली खाती, तसेच कोणत्याही गटात नसलेली खाती | `enter` संपादित करा, `n` नवा गट, `e` नाव बदला, `x` काढा |
| Folders | [`ccam folder`](/features/folder) चे नियम आणि इथे लागू होणारा नियम, तुम्ही symbolic link मधून या फोल्डरमध्ये आला असलात तरी (नवे नियम लिंक उलगडून खऱ्या पाथसह साठवले जातात) | `n` इथे एखादे खाते वापरा, `enter` बदला, `x` काढा |
| Extensions | [`ccam ext`](/features/ext) दाखवते ते: प्रत्येक एक्स्टेंशन एकदाच, ते ज्या गटांमधून येते त्यांसह; `off:` नंतर plugin चालू नसलेली खाती; फक्त या फोल्डरला लागू होणारे खात्याचे स्वतःचे सर्व्हर; `This folder's project`; आणि कोणत्याही खात्याशी संबंधित नसलेल्या अडचणी | `r` पुन्हा लोड करा |
| Sign-ins | प्रत्येक खात्याला अजून ज्या MCP सर्व्हरमध्ये साइन इन करायचे आहे ते, साइन-इनची लिंक आणि तिची स्थिती यांसह (खाली पाहा) | `enter` लिंक उघडा, `o` वाट पाहणाऱ्या सगळ्या लिंक उघडा, `p` redirect URL पेस्ट करा, `x` वगळा, `r` पुन्हा तपासा |
| Health | [`ccam doctor`](/features/doctor) जे सांगते ते, प्रत्येक खात्यासाठी एका चौकटीत (खाली पाहा) | `f` निवडलेली चौकट दुरुस्त करा, `F` सगळे दुरुस्त करा (`doctor --fix`), `↑`/`↓` एका चौकटीतून दुसरीत जा |
| Settings | [प्राधान्ये](/docs/account-selection#priority) चालू आहेत की नाही, खाती [वापरानुसार कशी निवडली जातात](/docs/account-selection#choosing-by-usage) आणि [`auto_switch`](/features/auto-switch) चालू आहे की नाही (खाली पाहा) | `↑`/`↓` वर-खाली जा, `enter` चालू किंवा बंद करा, किंवा निवडा |

`←`/`→` किंवा `Tab` ने टॅब बदलतो, आणि `?` सध्याच्या टॅबवरील कळांची यादी दाखवते. `r` थोड्या वेळाची cache बाजूला ठेवून वापर ताजा करते, कालबाह्य access tokens चे नूतनीकरण करते, आणि Agents, Extensions, Sign-ins आणि Health टॅब पुन्हा लोड करते. `q` किंवा `Esc` ने डॅशबोर्डमधून बाहेर पडता येते. आधीच पाठवलेली नूतनीकरणाची विनंती पूर्ण होईपर्यंत डॅशबोर्ड बंद होत नाही: सर्व्हरने refresh token बदलले असू शकते, आणि नवे लॉगिन फक्त सर्व्हरच्या उत्तरातच असते.

## Accounts टॅबवरील कळा

| कळ | काय होते |
| --- | --- |
| `Enter` | निवडलेल्या खात्याने Claude Code सुरू करा |
| `1`–`9` | त्या क्रमांकाच्या खात्यावर जा; 12 साठी `1` `2` पटकन टाइप करा. खाते फक्त `Enter` नेच सुरू होते |
| `↑`/`↓`, `k`/`j` | वर-खाली जा |
| `n` | [`ccam next --auto`](/features/next) जे खाते निवडेल ते सुरू करा ([ते कसे निवडते](/docs/account-selection#choosing-by-usage)) |
| `o` | पर्यायांसह सुरू करा: `--continue`, `--resume`, इतर आर्ग्युमेंट, किंवा dry run |
| `u` | वापराचा तपशील: 5 तासांची, साप्ताहिक आणि मॉडेलच्या windows आणि त्यांचे रीसेट, खात्याकडे मर्यादा-रीसेटची न वापरलेली संधी आहे का, आणि आकडे कुठून आले |
| `a` | खाते जोडा (खाली दिलेला विझार्ड) |
| `l` | पुन्हा लॉग इन करा |
| `s` | खात्याचे गट निवडा |
| `d` | ते डीफॉल्ट खाते करा |
| `f` | सध्याच्या फोल्डरमध्ये ते वापरा |
| `e` | त्याचे नाव बदला |
| `c` | त्याची शॉर्टकट कमांड सेट करा किंवा काढा |
| `p` | त्याचे [प्राधान्य](/docs/account-selection#priority) ठरवा: 1 किंवा जास्त, कमी संख्या आधी वापरली जाते; प्राधान्य नको असेल तर रिकामे ठेवा. प्राधान्ये फक्त [Settings टॅबमध्ये](#the-settings-tab) चालू असतानाच मोजली जातात |
| `x` | ते काढून टाका (आधी विचारते, आणि No निवडलेले असते) |

## Health टॅब

Health टॅब उघडला की तो [`ccam doctor`](/features/doctor) च्या तपासण्या चालवतो आणि तेच दृश्य दाखवतो: पहिल्या ओळीत प्रत्येक खात्यासाठी एक खूण, आणि मग प्रत्येक खात्याची एक चौकट. चौकटीतली प्रत्येक ओळ म्हणजे तपासलेले एक क्षेत्र. सुरुवातीला `Folder`, `Login` आणि `Share links` असतात, आणि प्रत्येक ओळीवर खूण असते: `✔` ठीक, `ℹ` माहिती, `⚠` इशारा किंवा `✘` त्रुटी. त्यामुळे कोणत्या खात्यात आणि कुठे अडचण आहे ते एका नजरेत कळते. कोणत्याही खात्याशी संबंधित नसलेले निष्कर्ष `General` चौकटीत जातात.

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

`↑`/`↓` ने एका चौकटीतून दुसऱ्या चौकटीत जाता येते, आणि निवडलेल्या चौकटीची कडा ठळक रंगात दिसते. `f` फक्त निवडलेली चौकट, `ccam doctor --fix` करेल त्याच पद्धतीने, दुरुस्त करते: खात्याच्या चौकटीवर फक्त ते खाते, आणि `General` चौकटीवर कोणत्याही खात्याचे नसलेले निष्कर्ष (plugin चे पाथ आणि शॉर्टकट). बाकीची खाती फक्त पुन्हा तपासली जातात. दुरुस्तीआधी डॅशबोर्ड विचारतो (``Like `ccam doctor --fix`: missing links and group folders are made, and a real file where a link belongs is backed up first; where the group has its own copy, the account then sees the group's. Nothing is lost.``), आणि दुरुस्त करण्यासारखे काहीच नसेल तर ती चौकट फक्त `nothing to repair in <name>` असे सांगते. `F` हे `ccam doctor --fix` प्रमाणे सगळे एकाच वेळी दुरुस्त करते, आणि `r` पुन्हा तपासते.

## Agents टॅब

[`ccam agents`](/features/agents) जे छापते तेच Agents टॅब दाखवतो: प्रत्येक खात्याची पार्श्वभूमीतील सत्रे आणि उघडी सत्रे, आणि प्रत्येक सत्र कोणत्या खात्याचे आहे ते. तुम्ही टॅब पहिल्यांदा उघडता तेव्हा, `r` दाबल्यावर, एखादे सत्र थांबवल्यानंतर आणि config बदलल्यानंतर तो सगळ्या खात्यांच्या Claude Code ला एकाच वेळी विचारतो (`claude agents --json`, प्रत्येकाला जास्तीत जास्त 15 सेकंद). सगळ्यांचे उत्तर येईपर्यंत `Asking every account's Claude Code for its sessions…` असे दिसते.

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

`State` मध्ये पार्श्वभूमीतील सत्राची स्थिती आणि त्याची process काय करत आहे ते दिसते. interactive सत्रासाठी तिथे `open` असते, अगदी `ccam agents` प्रमाणे. एखाद्या खात्याकडून सत्रांची माहिती मिळाली नाही, तर यादीखालच्या `✘` ओळीत Claude Code ने काय सांगितले ते दिसते. वरचे `lab` हे याचे उदाहरण आहे: त्या खात्याचा agent view बंद आहे. पूर्ण झालेली पार्श्वभूमीतील सत्रे इथे दिसत नाहीत (ती `ccam agents --all` दाखवते). सगळ्या खात्यांनी उत्तर दिले आणि एकाचेही सत्र नसेल, तर टॅबवर ``No sessions. Start one in the background with `ccam <account> --bg "…"`.`` असे दिसते. अरुंद टर्मिनलवर टॅब आधी `Started`, मग `Name` आणि मग `Folder` स्तंभ लपवतो, आणि फोल्डरचे लांब पाथ डावीकडून कापतो.

पार्श्वभूमीतील सत्रावर `Enter` दाबले की डॅशबोर्ड बंद होतो, आणि `ccam attach <id>` प्रमाणे ते सत्र त्याच्या खात्याने याच टर्मिनलमध्ये उघडते. त्यानंतर डॅशबोर्ड परत येत नाही (Claude Code मध्ये `←` ने त्याच्या agent view वर आणि `Ctrl+Z` ने शेलमध्ये जाता येते). उघड्या सत्राला ID नसतो, म्हणून त्यावर `Enter` किंवा `x` दाबले तर डॅशबोर्ड फक्त यासाठी पार्श्वभूमीतील सत्र लागते, एवढेच सांगतो. `x` आधी विचारते, आणि तिथे `No, keep it` निवडलेले असते: ``It runs as personal. Like `ccam personal stop 49ec0028`, Claude Code stops it and keeps its conversation, which `ccam attach 49ec0028` opens again.`` होकार दिला तर ccam त्या खात्याने `claude stop <id>` चालवते, ``49ec0028 (personal) stopped; `ccam attach 49ec0028` opens it again`` असे सांगते किंवा थांबवता आले नाही तर त्याचे कारण सांगते, आणि यादी पुन्हा वाचते.

## Sign-ins टॅब

प्रत्येक खाते MCP सर्व्हरमधील आपले साइन-इन स्वतंत्रपणे ठेवते, त्यामुळे जो सर्व्हर पाच खाती लोड करतात त्याला पाच साइन-इन लागतात. Sign-ins टॅब ते सगळे एकाच स्क्रीनवर दाखवतो आणि तुमच्यासाठी सुरूही करतो. तुम्ही टॅब उघडता तेव्हा आणि `r` दाबल्यावर ccam सध्याच्या फोल्डरमध्ये सगळ्या खात्यांनी एकाच वेळी `claude mcp list` चालवते, प्रत्येकाला 60 सेकंदांचा timeout देऊन, आणि त्यात `Needs authentication` असे दिसणारे सर्व्हर ठेवते: खात्याचे स्वतःचे सर्व्हर, फोल्डरचे मंजूर केलेले प्रकल्प सर्व्हर, plugin सर्व्हर आणि claude.ai connectors. डीफॉल्ट `mcp_strategy = "flag"` असलेल्या गटातूनच खात्याला मिळणारे सर्व्हर यादीत येत नाहीत, कारण ccam ते Claude Code ला फक्त सत्र सुरू करतानाच देते, आणि `claude mcp list` आणि `claude mcp login` यांना ते दिसत नाहीत. `mcp_strategy = "sync"` मुळे किंवा Remote Control साठी खात्याच्या `.claude.json` मध्ये कॉपी केलेले गटाचे सर्व्हर मात्र यादीत येतात ([MCP शेअर करणे](/features/mcp#how-it-works)).

प्रत्येक खात्याचे उत्तर येईल तशा ओळी `Checking 3 accounts…` खाली दिसू लागतात. सगळ्या खात्यांचे उत्तर आल्यावर ccam प्रत्येक ओळीसाठी त्या खात्याने `claude mcp login <server> --no-browser` चालवते, एका वेळी सहा; बाकीच्या ओळींवर जागा मोकळी होईपर्यंत `queued` दिसते.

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

प्रत्येक लिंक ही टर्मिनलमधील hyperlink आहे, जी बहुतेक टर्मिनलमध्ये Ctrl+click किंवा Cmd+click ने उघडते. `Enter` निवडलेली लिंक ब्राउझरमध्ये उघडते, आणि `o` आधी विचारते, मग वाट पाहणाऱ्या सगळ्या लिंक उघडते; ccam स्वतःहून ब्राउझरमध्ये कोणताही टॅब उघडत नाही. Claude Code ब्राउझरसाठी पाच मिनिटे थांबते, आणि स्थितीच्या जागी हा वेळ उलट मोजला जातो. वेळ संपली की ccam साइन-इन पुन्हा सुरू करते आणि त्या ओळीला नवी लिंक मिळते; डॅशबोर्ड उघडा असेपर्यंत असे होत राहते.

तुम्ही ब्राउझरमध्ये मंजुरी दिल्यावर ओळ `✓ signed in` होते. ccam हे खात्याने साठवलेल्या token वरून ओळखते, लॉगिन कसे संपले त्यावरून नाही. लॉगिन सुरुवातीलाच सर्व्हरचे आधीचे token रद्द करते, म्हणून ज्या सर्व्हरसाठी खात्याकडे token नाही त्याच सर्व्हरसाठी ccam लॉगिन सुरू करते, आणि प्रत्येक वेळी सुरू करण्याच्या अगदी आधी हे पुन्हा तपासते; खात्याची साइन-इन माहिती वाचता आली नाही तर त्याऐवजी ती ओळ अयशस्वी होते. ccam ने एखाद्या सर्व्हरसाठी कोणतेही लॉगिन सुरू करण्याआधीच खात्याकडे त्याचे token असेल, जसे token साठवल्यानंतर सर्व्हरचा पत्ता बदलला असेल तेव्हा होते, तर त्या सर्व्हरला लिंक मिळत नाही: त्याच्या ओळीवर `has a token already; sign in again with /mcp in Claude Code` दिसते.

अयशस्वी ओळीवर `✗` आणि कारण सांगणारी एक ओळ दिसते. प्रत्येकी सुरू झाल्यापासून अडीच मिनिटांच्या आत असे लागोपाठ तीन timeout झाले तरीही ओळ अशाच प्रकारे संपते. `x` एखादे साइन-इन पुढच्या तपासणीपर्यंत वगळते, आणि `r` सगळी खाती पुन्हा तपासते आणि अयशस्वी आणि वगळलेल्या ओळी पुन्हा सुरू करते.

claude.ai connector Claude खात्यासोबत येतो, त्यामुळे जी खाती प्रत्यक्षात एकच Claude खाते आहेत त्यांची connector ची ओळ एकच असते. त्याची लिंक त्या क्षणी ब्राउझर ज्या claude.ai खात्यात साइन इन असेल त्याच खात्यात साइन इन करते, म्हणून कोणते खाते वापरायचे ते ओळ सांगते (`sign in to claude.ai as me@work.example first`), आणि `o` connectors च्या लिंक उघडत नाही: प्रत्येक लिंक `Enter` ने उघडा. connector चे साइन-इन पूर्ण झाले की नाही हे ccam ला दिसत नाही. `Enter` ने लिंक उघडल्यावर स्थिती `open link` वरून `opened` होते, साइन इन झालेला connector पुढच्या तपासणीत यादीत येत नाही, आणि Claude Code पुढच्या वेळी सुरू झाल्यापासून तो connector काम करतो.

SSH ने तुम्ही ज्या मशीनवर पोहोचता, तिथे ब्राउझर दुसऱ्या कॉम्प्युटरवर चालतो. मंजुरी दिल्यावर ब्राउझर `http://localhost:…/callback?code=…&state=…` अशा पत्त्यावर जातो जो उघडत नाही, आणि टॅबमध्ये `On a remote machine, press p and paste the address from the browser after approving.` असे दिसते. `p` तो पत्ता घेऊन वाट पाहणाऱ्या लॉगिनला देते. ccam आधी तपासते की तो पत्ता निवडलेल्या ओळीच्या सध्याच्या लिंकचाच आहे, आणि दुसऱ्या ओळीचा किंवा कालबाह्य लिंकचा पत्ता `this redirect URL belongs to another sign-in or an expired link` असे सांगून नाकारते. connector साठी पेस्ट करण्यासारखा पत्ता नसतो.

तुम्ही इतर टॅब पाहत असतानाही साइन-इन चालू राहतात. डॅशबोर्ड बंद झाल्यावर ते थांबतात, खाते जोडण्यासाठी किंवा लॉग इन करण्यासाठी डॅशबोर्ड टर्मिनल सोपवतो तेव्हाही. ज्या खात्याची तपासणी होऊ शकली नाही त्याच्यासाठी यादीखाली एक ओळ येते, जसे `could not check: claude mcp list did not finish within 1m0s`. कुठेच साइन-इनची गरज नसेल तर टॅबमध्ये `Every account is signed in to every MCP server it loads.` असे दिसते.

## Settings टॅब

Settings टॅबमध्ये अशा निवडी आहेत ज्या एका खात्याला नाही, तर सगळ्या खात्यांना लागू होतात. `↑`/`↓` ने त्याच्या सहा ओळींमध्ये फिरता येते आणि cursor असलेली ओळ `Enter` बदलते. प्रत्येक बदल लगेच `config.toml` मध्ये सेव्ह होतो, आणि काय बदलले ते स्टेटस लाइन सांगते.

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

- `Use priorities` ही ओळ `use_priority` चालू किंवा बंद करते. खात्याची प्राधान्य संख्या तुम्ही Accounts टॅबवर `p` ने ठरवता, आणि ही ओळ चालू असतानाच ती संख्या मोजली जाते ([प्राधान्य](/docs/account-selection#priority)). स्टेटस लाइन `priority is on: the lowest number with room goes first` किंवा `priority is off: accounts are chosen by usage alone` असे सांगते.
- `Choose accounts by` खालच्या चार ओळी म्हणजे [पद्धती](/docs/account-selection#choosing-by-usage); खूण केलेली पद्धत वापरात आहे. दुसऱ्या ओळीवर `Enter` दाबले की ती पद्धत निवडली जाते आणि `auto_strategy` म्हणून सेव्ह होते: `Most room now` म्हणजे `headroom`, `Weekly reset soonest` म्हणजे `expiring-weekly`, `5-hour reset soonest` म्हणजे `expiring` आणि `Even weekly use` म्हणजे `balance`. `headroom` डीफॉल्ट असल्यामुळे `Most room now` निवडले की फाइलमधून `auto_strategy` निघून जाते. स्टेटस लाइन उदाहरणार्थ `accounts are now chosen by weekly reset soonest (expiring-weekly)` असे सांगते. खूण केलेल्या ओळीवर `Enter` दाबले तर काहीच लिहिले जात नाही. `config.toml` मध्ये ccam ला माहीत नसलेले `auto_strategy` असेल, तर कोणत्याही ओळीवर खूण नसते, आणि कोणतीही ओळ निवडली की ते बदलले जाते.
- `auto_switch` ही ओळ त्याच नावाची सेटिंग चालू किंवा बंद करते (Linux आणि macOS). `Enter` ने ती लगेच बंद होते. ती चालू करताना आधी विचारले जाते, कारण ती तुमची सत्रे एका खात्यातून दुसऱ्या खात्यात हलवते, आणि ते Anthropic च्या अटींशी जुळते की नाही हा निर्णय तुमचा आहे ([तपशील](/features/auto-switch#anthropic-s-terms)). ती तेव्हापासून सुरू होणाऱ्या सत्रांना लागू होते. Windows वर या सेटिंगचा काही परिणाम होत नाही: ओळ फिक्या रंगात दिसते आणि तिच्यावर `ignored on Windows` असे लिहिलेले असते, आणि `Enter` दाबले तर तसे सांगितले जाते आणि काहीच सेव्ह होत नाही.

## गट बदलणे

Groups टॅबवर `Enter` दाबले की संपादक उघडतो: डावीकडे आयटम, उजवीकडे खाती. `Tab` ने बाजू बदलता येते आणि `Space` ने निवड चालू-बंद होते. एखाद्या खात्याला आधीच दुसऱ्या गटातून मिळणारा आयटम कारणासह राखाडी दिसतो. एखादा आयटम दोनदा मिळेल असे खातेही राखाडी दिसते, कारण एक आयटम एकाच गटातून येऊ शकतो. `Enter` दाबले की योजना दिसते:

```console
 ──────────────────────────────────────────────────────────────────────────────
  Groups of side

  ● side  +history (group team)
    ⎿  link     projects, history.jsonl: profiles/side → groups/team

  Do you want to apply this plan?
  ❯ 1. Yes
    2. No
```

एखादी फाइल गटातील प्रतीपेक्षा वेगळी असेल, तर काय करायचे ते ccam आधी विचारते (गटाची ठेवा, माझी वापरा किंवा दोन्ही एकत्र करा). मग बदल पार्श्वभूमीत [`ccam group`](/features/share) सारख्याच कोडने चालतो: आधी config सेव्ह होते, मग प्रत्येक खात्याचा डेटा क्रमाने हलतो, आणि मूळ फाइल्स `.ccam-backup/` मध्ये जातात. MCP शेअरिंगमधून बाहेर पडणारे खाते गटाचे सर्व्हर आपल्या `.claude.json` मध्ये ठेवते.

योजना उघडी असताना खाते सुरू झाले असले तरीही, चालू असलेल्या खात्याचा डेटा हलवावा लागेल असा बदल ccam त्या खात्याचे नाव सांगून नाकारते. दुसऱ्या ccam process ने गट बदलल्यामुळे जुनी झालेली योजनाही ccam `the groups changed while this plan waited; nothing was moved, make the change again` असे सांगून नाकारते. दुसरी ccam process गट बदलत असताना नवा बदल, नाव बदलणे किंवा खाते काढणे यांपैकी काहीही केले, तर `another ccam process is changing the groups right now` असा संदेश येतो. एखादा बदल अर्ध्यावर थांबला असेल, तर Health टॅबवरील `F` (किंवा `ccam doctor --fix`) तो पूर्ण करेपर्यंत ही कामे थांबून राहतात.

## खाते जोडणे

`a` दाबले की टर्मिनलवर `ccam add` वापरते तोच विझार्ड उघडतो:

1. खात्याचे नाव.
2. साइन इन कसे करायचे: आत्ताच Claude subscription ने (ब्राउझरमध्ये), [API key](/features/api) ने, किंवा नंतर Claude subscription ने.
3. API key असेल तर: प्रत्येक सुरुवातीला ccam ती key कुठून वाचेल (`env:NAME` किंवा `command:COMMAND`), endpoint, key कशी पाठवायची आणि मॉडेल.
4. कोणत्या गटांमध्ये सामील व्हायचे; `default` आधीच निवडलेला असतो (अजून एकही गट नसेल तर `default` गट काय शेअर करेल ते).
5. हवी असल्यास शॉर्टकट कमांड.
6. खात्री करण्यासाठी सारांश.

`Esc` एक पायरी मागे नेते, आणि पहिल्या पायरीवर विझार्ड बंद करते.

## खाते काढून टाकणे

`x` काहीही करण्याआधी विचारते (No निवडलेले असते), आणि खाते काढल्यावर काय होईल ते सांगते: `It is logged out first (its login is revoked), then its folder goes to ccam's trash; the groups' shared files stay.` API key खात्याला रद्द करण्यासारखे लॉगिनच नसते, आणि दुसऱ्या खात्याकडे तेच लॉगिन असेल तर खाते लॉग आउट होत नाही. इम्पोर्ट केलेल्या खात्याचा फोल्डर जागीच राहतो: `It was imported, so its folder /home/me/.claude stays where it is: it leaves its groups first and keeps a copy of what they share, then ccam forgets it.`

## रंग

रंगांची योजना Claude Code च्या टर्मिनल UI सारखीच आहे: तिथे ज्या कामासाठी जो रंग, तोच इथेही. त्यामुळे ccam त्याच्या शेजारी परके वाटत नाही. गटांना त्यांच्या नावावरून रंग मिळतो. ccam टर्मिनलला त्याच्या पार्श्वभूमीचा रंग विचारते आणि त्यानुसार लाइट किंवा डार्क थीम निवडते. थीम स्वतः ठरवायची असेल तर ती `config.toml` च्या सुरुवातीला, पहिल्या `[[group]]`, `[[profile]]` किंवा `[[folder]]` च्या वर लिहा:

```toml
theme = 'dark'   # auto (default), dark, light, dark-daltonized, light-daltonized, dark-ansi, light-ansi
```

`-daltonized` थीम लाल-हिरवा रंग ओळखण्यात अडचण असणाऱ्यांसाठी आहेत, आणि `-ansi` थीम टर्मिनलचेच 16 रंग वापरतात. `NO_COLOR` रंग बंद करते.

## ~/.claude मध्ये आलेले नवे कॉपी करणे

काही टूल्स त्यांचे skills, plugins, hooks किंवा MCP सर्व्हर `~/.claude` आणि `~/.claude.json` मध्ये इन्स्टॉल करतात. साधे `claude` ते वाचते, पण ccam ची खाती वाचत नाहीत. डॅशबोर्ड उघडल्यावर प्रत्येक वेळी ccam पार्श्वभूमीत या फाइल्सची तुलना मागच्या वेळी पाहिलेल्या स्थितीशी करते. खात्यांपर्यंत पोहोचेल असे काही नवे आढळले, तर दुसरा कोणताही डायलॉग उघडा नसताना ते एकदा विचारते:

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

- `1` ते कॉपी करते. प्रत्येक आयटम तो शेअर करणाऱ्या गटाकडे जातो, त्यामुळे त्या गटाच्या सर्व सदस्यांना तो एकदाच मिळतो. जे खाते तो आयटम कोणत्याही गटातून घेत नाही, त्याच्या फोल्डरमध्येही तो जातो. कोणत्या खात्यांना तो मिळाला ते स्टेटस लाइन सांगते.
- `2` आत्ता `~/.claude` मध्ये काय आहे त्याची नोंद करते आणि काहीही कॉपी करत नाही: `skipped; ccam asks again when ~/.claude changes`.
- `Esc` डायलॉग बंद करते आणि कसलीही नोंद करत नाही, त्यामुळे पुढचा डॅशबोर्ड पुन्हा विचारतो.

पहिल्यांदा ccam कडे कोणतीही नोंद नसते, म्हणून डायलॉगचे शीर्षक `Copy from ~/.claude` असते आणि खात्यांमध्ये नसलेल्या पण `~/.claude` मध्ये असलेल्या गोष्टी त्यात दिसतात. काहीच बदलणार नसेल, तर डॅशबोर्ड काहीही विचारत नाही.

ते काय कॉपी करते: `settings.json`, `keybindings.json`, `CLAUDE.md`, `agents`, `commands`, `skills`, `plugins`, `output-styles` आणि `rules` हे फोल्डर, आणि `~/.claude.json` मधील user MCP सर्व्हर. म्हणजे [गट](/features/share) जे शेअर करू शकतो ते आयटम, संभाषण इतिहासाशिवाय. `~/.claude` मधून काढून टाकलेले ते डिलीट करत नाही, आणि `hooks/`, `skills/synced/` व लॉगिन token वगळते.

- खात्याने बदललेली फाइल तशीच राहते. खात्यातील प्रत ccam ने `~/.claude` मध्ये शेवटची पाहिलेली प्रतच असेल, तेव्हाच ccam फाइल बदलते. नाहीतर स्टेटस लाइनच्या शेवटी `1 file differs in the accounts and stays as it is` येते. `settings.json` आणि `keybindings.json` बदलण्याऐवजी एकत्र केल्या जातात: नवे keys जोडले जातात आणि खात्याच्या स्वतःच्या व्हॅल्यू टिकतात. plugin registries मधील पाथ गटाच्या किंवा खात्याच्या फोल्डरकडे वळवले जातात.
- plugin marketplace (`plugins/marketplaces/<name>`) हा एकच checkout असतो, म्हणून ccam तो पूर्ण अपडेट करते किंवा मुळीच करत नाही: फक्त खात्यात तो पूर्णपणे तसाच असेल जसा ccam ने `~/.claude` मध्ये शेवटचा पाहिला, तेव्हाच. खात्याने त्याची कोणतीही फाइल बदलली असेल, तर संपूर्ण marketplace खात्यात आहे तसाच राहतो; ccam ने आधी पाहिलेला marketplace खात्यात नसेल, तर त्याचे काहीच कॉपी केले जात नाही. `~/.claude` मध्ये नवा आलेला marketplace प्रत्येक खात्याला मिळतो.
- बदललेली किंवा एकत्र केलेली फाइल आधी त्या गटाच्या किंवा खात्याच्या फोल्डरमधील `.ccam-backup/<time>/` मध्ये कॉपी होते.
- चालू असलेल्या खात्याची `.claude.json` Claude Code ही लिहू शकत असताना लिहिली जात नाही: त्याचे MCP सर्व्हर थांबतात, स्टेटस लाइन `MCP servers wait until no session runs in side` सांगते, आणि सत्र संपल्यानंतरचा पुढचा डॅशबोर्ड पुन्हा विचारतो.
- `~/.claude` आणि `~/.claude.json` फक्त वाचल्या जातात. ccam आपली नोंद `~/.local/state/ccam/claude-home.json` मध्ये ठेवते.

## सुरक्षितता आणि अपवादात्मक स्थिती

- डॅशबोर्ड कमांड्ससारखीच फंक्शन्स वापरतो, त्यामुळे सगळे नियम इथेही लागू होतात: डेटा हलण्याआधी योजना, चालू खात्यांसाठी नकार, बॅकअप, आणि लॉगिन tokens कधीच खात्याबाहेर न जाणे.
- डॅशबोर्डमध्ये dry run नाही: नाव न देता `ccam --dry-run` चालवले तर या फोल्डरचे खाते कसे सुरू होईल ते ccam छापते, आणि खात्यावर `o` दाबले तर फक्त त्या एका सुरुवातीचा dry run निवडता येतो.
- Claude Code सुरू होण्याआधी किंवा लॉगिन उघडण्याआधी डॅशबोर्ड टर्मिनल पूर्वस्थितीत आणतो.
- डायलॉगसाठी स्क्रीन लहान पडली तर आधी टॅबच्या ओळी कमी होतात; लांब ओळी पुढच्या ओळीवर न जाता `…` लावून कापल्या जातात. स्क्रीनची उंची कमी असेल तर त्यानंतर रिकाम्या ओळी आणि टॅबचे वर्णनही लपते, त्यामुळे कळांची सूचना देणारी ओळ दिसत राहते. 40 स्तंभ किंवा 8 ओळींपेक्षा लहान स्क्रीनवर डॅशबोर्ड फक्त `Too small: ccam needs 40x8 (now 36x7)` दाखवतो.
- बदल, खाते काढणे, अपडेट किंवा दुरुस्ती चालू असताना `Ctrl+C` दाबले तर डॅशबोर्ड ते काम पूर्ण होईपर्यंत वाट पाहतो: स्टेटस लाइनमध्ये `ccam quits when it is done.` असे दिसते.
- `U` ने ccam अपडेट केल्यानंतर, खाते जोडून किंवा लॉग इन करून डॅशबोर्डवर परत आलात तरी अपडेटची सूचना पुन्हा दिसत नाही.

## संबंधित

- [खात्यांमधील शेअरिंग](/features/share)
- [खाते बदलणे](/features/launch)
- [खाती जोडणे](/features/accounts)
- [प्रत्येक खात्याचा वापर](/features/usage)
