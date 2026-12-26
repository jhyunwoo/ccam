---
title: "अकाउंट जोड़ना"
description: "ccam add से Claude Code अकाउंट जोड़ें, रिमोट मशीन पर साइन इन करें, ccam import से मौजूदा फ़ोल्डर रजिस्टर करें, और अकाउंट्स की सूची देखें, नाम बदलें या हटाएँ।"
updated: 2026-12-26
order: 1
translation: machine
sourceHash: "710d1d1f0a06"
---

ccam का हर अकाउंट Claude Code का एक अलग कॉन्फ़िग फ़ोल्डर है, जिसका अपना लॉगिन होता है। `ccam add` नया अकाउंट बनाकर उसमें साइन इन करता है, और `ccam import` आपके पास पहले से मौजूद फ़ोल्डर, जैसे `~/.claude`, को रजिस्टर करता है। इस पेज में अकाउंट्स की सूची देखने, उनका नाम बदलने और उन्हें हटाने का तरीक़ा भी है।

## इस्तेमाल कैसे करें

जहाँ भी कोई कमांड `<name|number>` लेती है, वहाँ आप अकाउंट का नाम या उसका स्लॉट नंबर (`ccam list` का `#` कॉलम) दे सकते हैं। `ccam list` और `ccam completion` कुछ नहीं बदलतीं, इसलिए इनके साथ `--dry-run` दिया जा सकता है। अकाउंट बदलने वाली कमांड (`add`, `login`, `logout`, `use`, `rename`, `remove` और `import`) इसे `` --dry-run is not supported by `ccam add`; nothing was changed `` कहकर मना कर देती हैं; संदेश में उसी कमांड का नाम होता है।

### अकाउंट जोड़ना

```sh
ccam add
```

टर्मिनल में बिना किसी विकल्प के `ccam add` चलाने पर एक विज़र्ड खुलता है, जो ये चरण पूरे करवाता है:

1. अकाउंट का नाम, अगर आपने पहले से नहीं दिया;
2. अकाउंट कैसे साइन इन करेगा: अभी Claude लॉगिन, API key, या बाद में Claude लॉगिन;
3. किन ग्रुप में जुड़ना है, जिनमें `default` पहले से चुना रहता है (अगर अभी कोई ग्रुप नहीं है, तो विज़र्ड दिखाता है कि `default` ग्रुप क्या साझा करेगा);
4. `Create a shortcut command for work? [y/N]`;
5. पुष्टि के लिए सारांश।

`Esc` दबाने पर आप एक चरण पीछे चले जाते हैं। सारांश के बाद ccam अकाउंट बनाता है, और अगर आपने अभी Claude लॉगिन चुना था, तो `claude auth login` शुरू करता है, जो ब्राउज़र में साइन-इन पेज खोलता है।

```sh
ccam add work --shortcut ccwork
ccam add side --no-login --group default --group team
```

`--group`, `--no-group`, `--shortcut` या `--no-login` में से कोई भी विकल्प देने पर, या टर्मिनल के बिना चलाने पर (जैसे pipe से), विज़र्ड नहीं खुलता, और तब नाम देना ज़रूरी है। ccam हर विकल्प को ऐसे संभालता है:

- `--shortcut <command>`: कुछ भी बनाने से पहले ccam कमांड का नाम [शॉर्टकट के नियमों](/features/shortcuts) से जाँचता है, और सबसे आख़िरी चरण में `~/.local/bin` में कमांड बनाता है। इस विकल्प के बिना कोई शॉर्टकट नहीं बनता।
- `--group <group>`: अकाउंट `default` की जगह इस ग्रुप में जुड़ता है। कई ग्रुप में जोड़ने के लिए यह विकल्प दोहराएँ। `default` मौजूद न हो, तो ccam उसे बना देता है, लेकिन कोई दूसरा ग्रुप अभी मौजूद न हो, तो ccam मना कर देता है और `ccam group add` चलाने को कहता है।
- `--no-group`: अकाउंट किसी ग्रुप में नहीं जुड़ता और कुछ भी साझा नहीं करता।
- `--no-login`: ccam साइन इन किए बिना अकाउंट बनाता है। बाद में `ccam login <name>` से साइन इन करें।
- `--api --key-from <source>`: अकाउंट Claude लॉगिन की जगह API key इस्तेमाल करता है ([API key वाले अकाउंट](/features/api))।

अकाउंट का नाम 1 से 32 कैरेक्टर का होता है। इसमें `a-z`, `0-9`, `-` और `_` आ सकते हैं, और नाम किसी अक्षर या अंक से शुरू होना चाहिए। नाम में सिर्फ़ अंक नहीं हो सकते, क्योंकि `ccam 2` का मतलब स्लॉट 2 है। नाम कोई ccam कमांड भी नहीं हो सकता (`add`, `list`, `ls`, `run`, `use`, `next`, `usage`, `u`, `share`, `mcp`, `login`, `logout`, `rename`, `remove`, `rm`, `import`, `migrate`, `doctor`, `shims`, `shortcut`, `completion`, `help`, `version`, `statusline`, `update`, `uninstall`, `folder`, `pick`, `ext`, `group`, `groups`, `hook`, `agent`, `agents`, `attach`, `ccusage`), ताकि `ccam <name>` का मतलब कभी अस्पष्ट न रहे।

आपका जोड़ा हुआ पहला अकाउंट डिफ़ॉल्ट अकाउंट बन जाता है। `--group` के बिना हर नया अकाउंट `default` ग्रुप में जुड़ता है। यह ग्रुप पहले अकाउंट के साथ बनता है और MCP सर्वर, सेटिंग्स, `CLAUDE.md` और एक्सटेंशन साझा करता है; [अकाउंट्स के बीच साझा करना](/features/share) देखें। Windows पर फ़ाइलों के लिंक सिर्फ़ Developer Mode में बन सकते हैं। Developer Mode के बिना पहले अकाउंट के साथ बनने वाला `default` ग्रुप सिर्फ़ `mcp` और `extensions` साझा करता है, और ccam यह बात बता भी देता है (`Note: files can be linked on Windows only in Developer Mode (Settings > System > For developers), so group default shares only mcp, extensions. …`)। ऐसे में ccam `--group` के साथ ऐसा कोई ग्रुप नहीं लेता जो सेटिंग्स, मेमोरी या इतिहास साझा करता हो।

### रिमोट मशीन पर साइन इन करना

SSH पर काम करते समय `claude auth login` का ब्राउज़र वाला हिस्सा अटक सकता है। Claude Code रिमोट मशीन पर एक callback सर्वर (`http://localhost:<port>/callback`) पर साइन-इन का इंतज़ार करता है, लेकिन साइन-इन पूरा करने वाला ब्राउज़र आपके कंप्यूटर पर चलता है। वहाँ उस पते पर कुछ नहीं चल रहा होता, इसलिए ब्राउज़र `ERR_CONNECTION_REFUSED` जैसी त्रुटि दिखाता है। फिर भी इस पते में एक बार इस्तेमाल होने वाला कोड मौजूद रहता है, इसलिए ccam उसे Claude Code तक पहुँचा सकता है:

<!-- motion:accounts-relay -->

ccam आपका टर्मिनल Claude Code को नहीं सौंपता। वह Claude Code के standard input को एक pipe से जोड़ता है और आपकी टाइप की हुई हर लाइन उसमें कॉपी करता है, इसलिए Claude Code के `Paste code here` prompt पर पेस्ट किया गया कोड भी उस तक पहुँच जाता है। अगर कोई लाइन callback पता है, तो ccam उसे सिर्फ़ तब मानता है जब host `localhost`, `127.0.0.1` या `[::1]` हो, पोर्ट दिया गया हो, पाथ `/callback` हो, और उसमें `code` व `state` दोनों हों; `http://` छोड़ा जा सकता है। इसके बाद ccam रिमोट मशीन पर ही वह पता खोलता है, ठीक वैसे जैसे ब्राउज़र खोलता: 10 सेकंड के timeout के साथ, और redirects फ़ॉलो किए बिना। यह request इंतज़ार कर रहे `claude auth login` के callback सर्वर तक पहुँचती है (आरेख में डैश वाली लाइन)। Claude Code कोड पाकर लॉगिन सेव कर लेता है; Linux पर यह अकाउंट फ़ोल्डर की `.credentials.json` में सेव होता है। पेस्ट की गई किसी भी लाइन के कारण ccam किसी दूसरे host से नहीं जुड़ता।

लॉगिन शुरू होने से पहले ccam यह संदेश दिखाता है:

```text
On a remote machine? If your browser ends up on an http://localhost:…/callback page that does not load, paste that address here.
```

सफल होने पर यह `→ Passed the sign-in to Claude Code on this machine.` दिखाता है।

जब तक लॉगिन टर्मिनल पर input का इंतज़ार करता है, ccam टर्मिनल का echo और line mode बंद रखता है और आपके टाइप किए हर कैरेक्टर की जगह `*` दिखाता है, ताकि पेस्ट किया गया कोड या callback पता स्क्रीन पर न दिखे। लाइन की एडिटिंग ccam ख़ुद संभालता है: `Enter` लाइन भेजता है, `Backspace` एक कैरेक्टर मिटाता है, और ख़ाली लाइन पर `Ctrl+D` input ख़त्म करता है। लॉगिन ख़त्म होने पर टर्मिनल पहले जैसा हो जाता है। `Ctrl+C`, `SIGTERM` या `SIGHUP` अब भी ccam को बंद करते हैं, और तब भी टर्मिनल पहले जैसा हो जाता है। अगर standard input और standard error टर्मिनल नहीं हैं, तो लाइनें जैसे आती हैं वैसे ही कॉपी होती हैं।

### पहले से मौजूद फ़ोल्डर रजिस्टर करना

```sh
ccam import
ccam import ~/.claude-ops --name ops
```

`ccam import` नया फ़ोल्डर नहीं बनाता, बल्कि मौजूदा फ़ोल्डर को उसी जगह पर `config.toml` में `dir` के रूप में रजिस्टर करता है। यह फ़ोल्डर को न कभी दूसरी जगह ले जाता है, न उसकी कॉपी बनाता है: refresh token की कॉपी बनने पर दोनों कॉपियाँ एक-दूसरे को लॉग आउट कर देतीं।

फ़ोल्डर का आर्ग्युमेंट न देने पर यह बिना रजिस्टर हुए `~/.claude` और `~/.claude-*` फ़ोल्डर ढूँढता है और हर एक के बारे में पूछता है; `-y` या `--yes` देने पर मिले हुए सारे फ़ोल्डर बिना पूछे import हो जाते हैं। नाम फ़ोल्डर से बनता है (`~/.claude` से `main`, `~/.claude-work` से `work`, `~/.claude-2` से `acct2`)। अगर ccam नाम नहीं बना पाता, या वह नाम पहले से लिया हुआ है, तो फ़ोल्डर के साथ वह `--name` कमांड भी दिखाता है जो आपको चलानी है। जो फ़ोल्डर import नहीं हो पाता, उसके लिए `Skipped <path>: <reason>` दिखता है, और बाक़ी फ़ोल्डर import हो जाते हैं।

`ccam import ~/.claude-ops --name ops` सिर्फ़ उसी फ़ोल्डर को `ops` नाम से रजिस्टर करता है; `--name` न दें, तो नाम ऊपर बताए तरीक़े से फ़ोल्डर से बनता है। `--name` सिर्फ़ फ़ोल्डर के साथ काम करता है, इसलिए `ccam import --name ops` चलाने पर `--name needs a folder: ccam import <folder> --name ops` त्रुटि आती है।

ccam पहले अपने सारे सवाल पूछ लेता है, फिर `config.toml` दोबारा लोड करके फ़ोल्डर रजिस्टर करता है, ताकि इस बीच दूसरी ccam कमांड के सेव किए बदलाव बने रहें। `✓` वाली लाइनें सेव होने के बाद आती हैं।

`CLAUDE_CONFIG_DIR` सेट न हो, तो Claude Code `.claude.json` को आपके home फ़ोल्डर में `~/.claude` के बगल में रखता है। इसलिए जब आप ऐसा `~/.claude` import करते हैं जिसकी अपनी `.claude.json` नहीं है, तो ccam `~/.claude/.claude.json` पर `~/.claude.json` का लिंक बना देता है। इसके बाद सीधे चलाया गया `claude` और `ccam main`, दोनों एक ही अकाउंट देखते हैं।

अगर `~/.claude.json` के अलावा `~/.claude` की अपनी `.claude.json` भी है, तो ccam दोनों को जैसा है वैसा छोड़ देता है और यह बात बता देता है। तब `ccam main` अंदर वाली फ़ाइल इस्तेमाल करेगा और सीधा `claude` बाहर वाली, यानी दोनों के लॉगिन विवरण और MCP सर्वर अलग-अलग रहेंगे। एक ही फ़ाइल रखनी हो, तो अंदर वाली फ़ाइल की जगह लिंक बना दें ([doctor](/features/doctor) भी इसकी सूचना देता है)।

अगर फ़ोल्डर में वही लॉगिन है जो किसी रजिस्टर्ड अकाउंट में है (यानी फ़ोल्डर कॉपी किया गया है), तो ccam यह बता देता है: जो पहले लॉगिन renew करेगा, वह दूसरे को लॉग आउट कर देगा। इसलिए इस्तेमाल करने से पहले `ccam login <name>` चलाएँ।

import किए गए अकाउंट तब तक किसी ग्रुप में नहीं होते जब तक आप उन्हें ख़ुद न जोड़ें (`ccam group join <group> <name>`), और उनके लिए कोई शॉर्टकट नहीं बनता।

### अकाउंट्स की सूची देखना और डिफ़ॉल्ट चुनना

```sh
ccam list
ccam list --json
ccam use 2
```

`ccam list` (या `ccam ls`) हर अकाउंट का स्लॉट, नाम, शॉर्टकट, ईमेल, ग्रुप और आख़िरी इस्तेमाल का समय दिखाता है; डिफ़ॉल्ट अकाउंट के आगे `*` लगा होता है। ईमेल वह है जिससे फ़ोल्डर अभी लॉग इन है (उसकी `.claude.json` से)। अगर यह ccam के दर्ज किए ईमेल से अलग है, तो दर्ज किया गया ईमेल उसके बाद `(was …)` के रूप में दिखता है:

```console
$ ccam list
   #  Name      Shortcut  Email             Groups        Last used
*  1  work      ccwork    user@example.com  default team  -
   2  personal  -         me@side.dev       default       -
```

```console
$ ccam list
   #  Name      Shortcut  Email                                     Groups   Last used
*  1  work      ccwork    other@company.com (was work@example.com)  default  2m ago
```

जब अकाउंट एक से ज़्यादा संगठनों के हों, तो `ccam list` एक `Organization` कॉलम भी जोड़ता है (व्यक्तिगत प्लान के लिए उसमें `personal` लिखा होता है)।

`ccam list --json` स्क्रिप्ट के लिए अकाउंट्स को JSON में दिखाता है। हर अकाउंट एक object होता है, जिसमें `slot`, `shortcut`, `name`, `email` (टेबल की तरह मौजूदा लॉगिन का), `default`, `dir`, `last_used` (जो अकाउंट कभी शुरू नहीं हुआ, उसमें यह नहीं होता), `groups`, `share`, `plan` और `org` होते हैं। `share` हर आइटम (`mcp`, `settings`, `memory`, `extensions`, `history`) के लिए बताता है कि वह किस ग्रुप से आता है, या `"local"` है।

`ccam use 2` स्लॉट 2 वाले अकाउंट को डिफ़ॉल्ट बनाता है। डिफ़ॉल्ट अकाउंट तब शुरू होता है जब आप कोई अकाउंट नाम नहीं देते और मौजूदा [फ़ोल्डर](/features/folder) के लिए भी कोई अकाउंट तय नहीं है। यह कमांड `config.toml` में सिर्फ़ `default` बदलती है और कोई विकल्प नहीं लेती।

### दोबारा साइन इन करना और लॉग आउट करना

```sh
ccam login work
ccam login --expired
```

`ccam login work` मौजूदा अकाउंट `work` में उसी तरह दोबारा साइन इन करता है जैसे `ccam add` करता है ([यह कैसे काम करता है](#how-it-works), चरण 5 और 6)। Claude Code ईमेल को लॉगिन पेज के लिए सिर्फ़ एक संकेत मानता है, इसलिए हो सकता है कि आप पहले वाले से अलग किसी Claude अकाउंट में साइन इन हो जाएँ। ccam नए लॉगिन को `[profile.login]` से मिलाता है और ऐसा होने पर बता देता है (`ccam: this login is other@company.com, but work was dev@company.com before.`)। वह नया लॉगिन रखता है और यह भी बताता है कि इसे कैसे पलटें: ``To undo it, run `ccam login work` again and sign in as dev@company.com.``

किसी दूसरे Claude अकाउंट में लॉग इन करने पर इस अकाउंट का [सीमा का रिकॉर्ड](/features/usage#the-limit-record) भी हट जाता है, क्योंकि वे सीमाएँ पिछले Claude अकाउंट की थीं। अगर कोई दूसरा ccam अकाउंट भी उसी Claude अकाउंट में लॉग इन है, तो ccam चेतावनी देता है कि दोनों की उपयोग सीमाएँ साझा हैं।

`ccam login --expired` उन सभी अकाउंट्स में एक-एक करके लॉग इन करता है जिनमें कभी लॉग इन नहीं हुआ या जिनका लॉगिन एक्सपायर हो चुका है, यानी refresh token एक्सपायर हो गया या सर्वर के मना करने पर Claude Code ने लॉगिन हटा दिया। पहला ब्राउज़र खुलने से पहले यह जाँच लेता है कि `config.toml` सेव हो सकता है। `ccam login` का इकलौता विकल्प `--expired` है।

```sh
ccam logout side
```

`ccam logout side` अकाउंट में `claude auth logout` चलाता है और सेव किया हुआ ईमेल हटा देता है। लॉगिन का रिकॉर्ड बना रहता है, ताकि अगला लॉगिन उससे मिलाया जा सके। Claude Code लॉगिन को revoke करता है और अकाउंट के लिए रखी हर चीज़ मिटा देता है, जिसमें MCP सर्वरों के साइन-इन भी शामिल हैं। इसलिए इन स्थितियों में ccam पहले चेतावनी देता है और पूछता है:

- लॉगिन में MCP साइन-इन मौजूद हों;
- अकाउंट चल रहा हो (उसके sessions भी साइन आउट हो जाएँगे);
- किसी दूसरे अकाउंट के फ़ोल्डर में वही लॉगिन हो (कॉपी किया गया फ़ोल्डर), क्योंकि logout उसे भी revoke कर देगा।

उदाहरण:

```console
$ ccam logout side
Logging out also removes side's MCP server sign-ins (linear); sign in to them again with /mcp.
Log out side? [y/N]
```

`-y` या `--yes` देने पर बिना पूछे लॉग आउट हो जाता है। किसी दूसरे Claude अकाउंट से लॉग इन करना हो, तो सिर्फ़ `ccam login <name>` काफ़ी है, और इससे MCP साइन-इन बने रहते हैं।

### अकाउंट का नाम बदलना और उसे हटाना

```sh
ccam rename side personal
ccam remove personal
```

`ccam rename side personal` अकाउंट `side` का नाम बदलकर `personal` कर देता है। उसका फ़ोल्डर, उसके नाम से ccam की रखी जानकारी और उसके session नोट नए नाम पर चले जाते हैं। अगर वह डिफ़ॉल्ट अकाउंट था, तो डिफ़ॉल्ट ही रहता है। उसकी शॉर्टकट कमांड का नाम नहीं बदलता, और वह पहले की तरह काम करती रहती है। यह कमांड कोई विकल्प नहीं लेती।

`ccam remove personal` पहले पुष्टि माँगता है। फिर, अगर अकाउंट का फ़ोल्डर ccam ने बनाया था, तो वह अकाउंट को लॉग आउट करता है, फ़ोल्डर को `~/.local/share/ccam/trash/` वाले trash में ले जाता है और अकाउंट का शॉर्टकट मिटा देता है। `-y` या `--yes` देने पर यह बिना पूछे हटा देता है। `ccam import` से रजिस्टर किए गए अकाउंट का फ़ोल्डर और लॉगिन बने रहते हैं ([सुरक्षा और विशेष स्थितियाँ](#safety-and-edge-cases))।

जब तक उस अकाउंट से Claude Code चल रहा है, ये दोनों कमांड नहीं चलतीं। क्या-क्या किस क्रम में दूसरी जगह जाता है, और फ़ोल्डर का पुराना नाम कब बना रहता है, यह [नाम बदलना और हटाना](#rename-and-remove) में बताया गया है।

### Shell completion चालू करना

```sh
ccam completion zsh > "${fpath[1]}/_ccam"
```

`ccam completion zsh` zsh के लिए completion स्क्रिप्ट दिखाता है, जो अकाउंट के नाम भी पूरे करती है; ऊपर का उदाहरण इसे zsh के `fpath` के पहले फ़ोल्डर में सेव करता है। `bash`, `fish` और `powershell` भी इसी तरह काम करते हैं, और किसी दूसरे shell के लिए `only bash, zsh, fish and powershell are supported` त्रुटि आती है।

## यह कैसे काम करता है

अकाउंट जोड़ते समय ये काम इसी क्रम में होते हैं: फ़ोल्डर बनता है, अकाउंट अपने ग्रुप में जुड़ता है, कॉन्फ़िग सेव होता है, साइन इन होता है और शॉर्टकट बनता है। `ccam add work --shortcut ccwork` चलाने पर ccam ये चरण पूरे करता है:

<!-- motion:accounts-add -->

1. कुछ भी बनाने से पहले ccam नाम और शॉर्टकट जाँचता है।
2. ccam `~/.local/share/ccam/profiles/work/` को mode `0700` के साथ बनाता है और अकाउंट को सबसे छोटा ख़ाली स्लॉट नंबर देता है, इसलिए हटाए गए अकाउंट का नंबर फिर काम आ जाता है। पहला अकाउंट डिफ़ॉल्ट बनता है।
3. अकाउंट अपने ग्रुप में जुड़ता है (`--group` या `--no-group` कुछ और न कहे, तो `default` में; `default` ग्रुप पहले अकाउंट के साथ बनता है), और ccam नए, ख़ाली फ़ोल्डर को उन ग्रुप से लिंक करता है, जैसे `settings.json` को `groups/default/settings.json` से। यह चरण विफल हो, तो ccam नया फ़ोल्डर हटा देता है, क्योंकि बचा हुआ फ़ोल्डर हर अगली कोशिश को `folder already exists` कहकर रोक देता।
4. अकाउंट `~/.config/ccam/config.toml` में सेव होता है: पहले एक अस्थायी फ़ाइल लिखी जाती है, फिर `fsync` और `rename` होते हैं, ताकि crash होने पर भी आधा लिखा कॉन्फ़िग कभी न बचे।
5. ccam `CLAUDE_CONFIG_DIR` को अकाउंट फ़ोल्डर पर सेट करके `claude auth login` शुरू करता है, और अकाउंट के पिछले ईमेल के साथ `--email` भी देता है, ताकि लॉगिन पेज पर ईमेल पहले से भरा रहे। लॉगिन विफल हो, तब भी अकाउंट बना रहता है; ccam त्रुटि दिखाता है और बाद में `ccam login work` चलाने को कहता है।
6. ccam `profiles/work/.claude.json` से `oauthAccount` पढ़ता है: ईमेल, अकाउंट और संगठन के ID, संगठन का नाम और प्लान (`claude_max`, `claude_team` …)। यह फ़ाइल कई मेगाबाइट की हो सकती है, इसलिए ccam पूरी फ़ाइल parse करने की जगह सिर्फ़ यही एक key ढूँढता है। ये विवरण ccam `config.toml` के `[profile.login]` में रखता है।
7. ccam `~/.local/bin/ccwork` को ccam बाइनरी से लिंक करता है, जो शुरू होते समय `config.toml` में `argv[0]` ढूँढती है, और इस लिंक को `~/.local/state/ccam/shortcuts.json` में दर्ज करता है। लिंक न बन पाए, तब भी अकाउंट जुड़ जाता है; ccam कारण बताता है (`Could not create shortcuts: …`) और सारांश में `shortcut: ccwork (not created; see above)` दिखता है।

लॉगिन में कई मिनट लग सकते हैं, और इस बीच कोई दूसरा ccam process कॉन्फ़िग सेव कर सकता है। इसलिए इंतज़ार करने वाली कमांड `config.toml` को दोबारा लोड करती हैं, सिर्फ़ अपना एक बदलाव (यहाँ, ईमेल) लागू करती हैं और फिर सेव करती हैं। इसी वजह से `ccam remove` भी पुष्टि का सवाल पूछने के बाद कॉन्फ़िग दोबारा लोड करता है।

### नाम बदलना और हटाना

`ccam rename` और `ccam remove` अकाउंट के फ़ोल्डर के साथ-साथ उन चीज़ों पर भी काम करते हैं जो ccam अकाउंट के नाम से दूसरी जगहों पर रखता है:

- `~/.local/state/ccam/last-used/<name>`;
- `~/.local/state/ccam/mcp/<name>`;
- उपयोग की cache फ़ाइलें `~/.local/state/ccam/usage/<name>.json` और `<name>.statusline.json`;
- सीमा का रिकॉर्ड `<name>.limit.json`;
- `~/.local/state/ccam/handoff/<name>/` में session के नोट।

`ccam remove work` इन्हें इस क्रम में संभालता है:

<!-- motion:accounts-remove -->

1. अकाउंट चल रहा हो, तो `ccam remove` शुरू में ही मना कर देता है। नहीं तो यह पुष्टि माँगता है और आपके जवाब के बाद फिर से जाँचता है, ताकि सवाल खुला रहने के दौरान शुरू हुआ session भी पकड़ में आ जाए।
2. कुछ भी बदलने से पहले यह जाँचता है कि `config.toml` सेव हो सकता है।
3. अगर अकाउंट एक्सटेंशन साझा करता है, तो ccam ग्रुप की `installed_plugins.json` और `known_marketplaces.json` फिर से लिखता है, क्योंकि Claude Code इनमें plugins के absolute पाथ रखता है, जो इस अकाउंट के फ़ोल्डर से होकर जा सकते हैं।
4. इसके बाद managed अकाउंट लॉग आउट होता है, यानी वह अकाउंट जिसका फ़ोल्डर ccam ने बनाया था, न कि `ccam import` से रजिस्टर किया गया अकाउंट। उसके फ़ोल्डर में `claude auth logout` चलता है, ताकि कोई चालू लॉगिन trash में पड़ा न रहे (और macOS पर फ़ोल्डर के नाम वाले कीचेन आइटम में भी नहीं, जो बाद में उसी नाम के अकाउंट को विरासत में मिल जाता)। API key वाले अकाउंट के लिए ccam यह चरण छोड़ देता है। जब किसी दूसरे अकाउंट के फ़ोल्डर में वही लॉगिन हो, तब भी यह चरण नहीं होता, क्योंकि logout उसे भी revoke कर देता। logout विफल हो, तो ccam यह बताता है और हटाने का काम जारी रखता है।
5. ccam फ़ोल्डर को `~/.local/share/ccam/trash/<name>-<time>/` में ले जाता है, अकाउंट को `config.toml` से हटाता है, ऊपर दिए पाथ मिटा देता है ताकि बाद में उसी नाम का अकाउंट इन्हें विरासत में न पाए, और शॉर्टकट लिंक हटा देता है: `✓ side removed (folder moved to /home/you/.local/share/ccam/trash/side-20261023-212306; logged out first)`।

अगर आख़िर में `config.toml` सेव न हो पाए, तो ccam फ़ोल्डर को trash से वापस ले आता है। हटाया गया अकाउंट वापस चाहिए, तो उसका फ़ोल्डर trash से वापस ले आएँ और फिर से लॉग इन करें।

`ccam rename` फ़ोल्डर का नाम बदलता है और उसके `plugins/` में plugin पाथ को पुराने फ़ोल्डर से नए फ़ोल्डर पर बदल देता है। ऊपर दिए पाथ नए नाम पर चले जाते हैं, और अगर अकाउंट डिफ़ॉल्ट था, तो डिफ़ॉल्ट ही रहता है। यह session के नोट भी अपडेट करता है, ताकि `ccam next --continue` उन्हें ढूँढ सके। शॉर्टकट कमांड का नाम नहीं बदलता। plugin पाथ बदलना विफल हो, या `config.toml` सेव न हो पाए, तो ccam फ़ोल्डर का पुराना नाम लौटा देता है।

macOS पर, और Windows पर भी अगर Claude Code लॉगिन Credential Manager में रखता हो, फ़ोल्डर का अपना नाम पुराना ही रहता है। वजह यह है कि लॉगिन और MCP साइन-इन फ़ोल्डर के पाथ के नाम से रखे जाते हैं, और फ़ोल्डर की जगह बदलते ही वह लॉग आउट हो जाता। ऐसे में कॉन्फ़िग नए नाम के साथ फ़ोल्डर को `folder` के रूप में दर्ज करता है, और ccam बताता है: `its folder stays …: the macOS Keychain keeps the login under the folder's path`।

## सुरक्षा और विशेष स्थितियाँ

- अकाउंट चल रहा हो, तो `ccam rename` और `ccam remove` ``work is running; quit its Claude Code sessions first (`ccam agents` lists them, `ccam work stop <id>` ends a background one)`` कहकर मना कर देते हैं, क्योंकि session उस फ़ोल्डर में लिखता रहता है। यह जाँच Claude Code को पकड़ लेती है, चाहे वह किसी भी तरह शुरू हुआ हो: ccam से, सीधे `claude` से, किसी IDE से, या background sessions और उनके daemon के रूप में।
- जब कोई दूसरा ccam process उस लॉगिन को renew कर रहा हो या बदल रहा हो, तब `ccam rename`, `ccam remove` और `ccam logout` नहीं चलते: ``another ccam process is using the login of work right now (a refresh, rename, remove or logout); try again in a moment``।
- किसी दूसरे ccam process में ग्रुप का बदलाव चल रहा हो, तो `ccam rename` और `ccam remove` `another ccam process is changing the groups right now; try again when it is done` कहकर मना करते हैं; और अगर कोई बदलाव बीच में रुक गया था, तो ``the last group change stopped halfway; finish it with `ccam doctor --fix` first`` कहकर।
- import किए गए अकाउंट पर `ccam remove` चलाने से उसका फ़ोल्डर और लॉगिन बने रहते हैं, ताकि सीधा `claude` चलता रहे। अगर अकाउंट किसी ग्रुप में है, तो वह पहले उसी तरह ग्रुप छोड़ता है जैसे `ccam group leave` से: हर साझा आइटम की जगह फ़ोल्डर में ग्रुप वाले आइटम की कॉपी आ जाती है, और ग्रुप के MCP सर्वर उसकी `.claude.json` में चले जाते हैं। इसके बाद उसका रजिस्ट्रेशन हटता है: `✓ main unregistered (folder ... left in place; it left its groups with a copy of what they share)`। ccam ने उसकी `.claude.json` के जो बैकअप बनाए थे, वे `<folder>/.ccam-backup/mcp-<time>` में चले जाते हैं; अगर वे वहाँ न जा सकें, तो `~/.local/state/ccam/mcp/<name>/backups` में रहते हैं और संदेश में यह बताया जाता है। आपका `~/.claude` trash में नहीं जाता।
- दो अकाउंट एक ही फ़ोल्डर इस्तेमाल नहीं कर सकते: जिस `config.toml` में एक फ़ोल्डर दो बार लिखा हो, वह लोड ही नहीं होता।
- अगर `profiles/` में उस नाम का फ़ोल्डर पहले से है, तो `ccam add` वह नाम स्वीकार नहीं करता और `ccam import` इस्तेमाल करने को कहता है। macOS पर यह तब भी रुक जाता है जब कीचेन में नए फ़ोल्डर के पाथ के लिए ccam के किसी पुराने वर्ज़न का छोड़ा हुआ लॉगिन या MCP साइन-इन अब भी मौजूद हो; तब यह उन्हें हटाने वाली `security delete-generic-password` कमांड बताता है। `config.toml` सेव न हो पाए, तो ccam नया फ़ोल्डर फिर से हटा देता है।
- `ccam import` पहले से रजिस्टर्ड फ़ोल्डर, ऐसा पाथ जो फ़ोल्डर न हो, और पहले से लिया हुआ नाम नहीं लेता। अगर फ़ोल्डर `~/.claude` की कॉपी है (यानी उसमें वही लॉगिन है), तो ccam चेतावनी भी देता है, चाहे `~/.claude` ख़ुद रजिस्टर्ड न हो।
- अकाउंट चल रहा हो, तो `ccam logout` पहले पूछता है; `ccam login` यह जाँच नहीं करता।
- अगर ccam साइन-इन को Claude Code तक नहीं पहुँचा पाता, जैसे लॉगिन ख़त्म हो जाने के बाद, तो वह कारण के साथ `ccam: could not pass the sign-in to Claude Code:` दिखाता है। HTTP त्रुटि का मतलब आमतौर पर यह होता है कि कोड एक्सपायर हो गया; लॉगिन फिर से शुरू करें।

## संबंधित

- [पहला सेटअप](/docs/quick-start)
- [अकाउंट स्विच करना](/features/launch)
- [शॉर्टकट कमांड](/features/shortcuts)
- [अकाउंट्स के बीच साझा करना](/features/share)
- [API key वाले अकाउंट](/features/api)
