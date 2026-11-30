---
title: "शॉर्टकट कमांड"
description: "ccam shortcut से किसी अकाउंट को ccwork जैसी अपनी कमांड दें, और ccam shims install से ~/.local/bin के लिंक फिर से बनाएँ।"
updated: 2026-11-29
order: 8
translation: machine
sourceHash: "c0028a6ba8c7"
---

शॉर्टकट एक ऐसी कमांड है जिसका नाम आप ख़ुद रखते हैं और जो Claude Code को किसी एक अकाउंट से शुरू करती है: `ccwork --resume` वही करता है जो `ccam work --resume` करता है। शॉर्टकट `~/.local/bin` में ccam का एक लिंक है, इसलिए यह bash, zsh, स्क्रिप्ट और हर उस चीज़ में काम करता है जो `PATH` से प्रोग्राम चलाती है। शॉर्टकट बनाना ज़रूरी नहीं है; जिन अकाउंट्स को आप अक्सर शुरू करते हैं, उनके लिए बना लें।

## इस्तेमाल कैसे करें

### शॉर्टकट बनाना

```sh
ccam shortcut work ccwork
ccam shortcut 2 ccside
ccam add side --shortcut ccside
```

`ccam shortcut work ccwork` से `ccwork` कमांड बनती है, जो Claude Code को `work` अकाउंट से शुरू करती है; `ccam shortcut 2 ccside` यही काम नंबर 2 वाले अकाउंट के लिए करता है। अकाउंट जोड़ते समय `--shortcut` देने पर उसी क़दम में उसका शॉर्टकट भी बन जाता है:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

हर अकाउंट का ज़्यादा से ज़्यादा एक शॉर्टकट होता है, जो `~/.config/ccam/config.toml` में `shortcut` नाम से सेव रहता है। `ccam add` का विज़र्ड पहले `Create a shortcut command for <name>? [y/N]` पूछता है और फिर `Shortcut name [cc<name>]:`। विज़र्ड के बाहर `ccam add` शॉर्टकट तभी बनाता है जब आप `--shortcut` दें। `ccam list` हर अकाउंट का शॉर्टकट दिखाता है, और शॉर्टकट न हो तो `-`।

नाम के नियम, जिन्हें ccam इसी क्रम में जाँचता है:

- 1 से 64 कैरेक्टर, केवल `a-z`, `0-9`, `.`, `-` और `_`, और शुरुआत किसी अक्षर या अंक से;
- `ccam`, `claude` या `run`, `usage` जैसी कोई ccam कमांड नहीं;
- किसी दूसरे अकाउंट का शॉर्टकट नहीं;
- `~/.local/bin` में पहले से मौजूद कोई फ़ाइल नहीं, जब तक वह ccam का बनाया लिंक न हो (जैसे इसी अकाउंट का अपना शॉर्टकट);
- आपके `PATH` पर मौजूद किसी दूसरे executable का नाम नहीं।

लोड करते समय ccam `config.toml` को भी इन्हीं नियमों से जाँचता है। अगर आप हाथ से कोई शॉर्टकट ऐसे बदल दें कि वह pattern से मेल न खाए, `claude` या `ccam` हो, या दो अकाउंट्स में इस्तेमाल हो, तो जब तक आप उसे ठीक न करें, हर कमांड विफल होती है और संदेश में उस अकाउंट का नाम होता है।

`--dry-run` के साथ `ccam shortcut` नाम जाँचता है और `Would set the shortcut of work to ccwork.` प्रिंट करता है, लेकिन न कुछ सेव करता है, न कोई लिंक बनाता है।

### शॉर्टकट देखना, उसका नाम बदलना और उसे हटाना

```sh
ccam shortcut work
ccam shortcut work ccw
ccam shortcut work --remove
```

कमांड के बिना `ccam shortcut work` अकाउंट का शॉर्टकट दिखाता है। नई कमांड देने पर शॉर्टकट का नाम बदल जाता है: ccam पुराना लिंक मिटाकर नया बनाता है। `--remove` शॉर्टकट और उसका लिंक मिटा देता है। `--dry-run` के साथ हटाने की कमांड `Would remove ccwork, the shortcut of work.` प्रिंट करती है और कुछ नहीं बदलती।

```console
$ ccam shortcut work ccw
✓ shortcut for work: ccw (was ccwork)
$ ccam shortcut work --remove
✓ ccw removed; work has no shortcut now
$ ccam shortcut work
work: none (add one with `ccam shortcut work ccwork`)
```

कमांड और `--remove` एक साथ देने पर ccam `give a command or --remove, not both` कहकर रुक जाता है। अगर आप अकाउंट को वही नाम दें जो उसके पास पहले से है, तो ccam `work: ccwork (unchanged)` प्रिंट करता है, और लिंक ग़ायब हो तो उसे फिर से बना देता है।

### शॉर्टकट इस्तेमाल करना

```sh
ccwork -p "summarise" --output-format json
```

शॉर्टकट हर आर्ग्युमेंट Claude Code को आगे भेज देता है, ठीक वैसे ही जैसे `ccam <name>` नाम के बाद के आर्ग्युमेंट भेजता है। इनमें `--dry-run` और `--help` भी शामिल हैं: लॉन्च पहले से देखने के लिए `ccam --dry-run work` इस्तेमाल करें।

### लिंक फिर से बनाना

```sh
ccam shims install
```

`ccam shims install` हर ग़ायब शॉर्टकट लिंक बनाता है। पुराने पड़ चुके लिंक (जैसे ccam को दूसरी जगह ले जाने के बाद) वह उस ccam बाइनरी की ओर मोड़ देता है जिससे आप यह कमांड चला रहे हैं। किसी एक शॉर्टकट के रास्ते में कोई फ़ाइल हो, तो भी बाक़ी शॉर्टकट बनते रहते हैं। यह कमांड कोई आर्ग्युमेंट नहीं लेती और `--dry-run` को `` ccam: --dry-run is not supported by `ccam shims install`; nothing was changed `` कहकर मना कर देती है।

## यह कैसे काम करता है

शॉर्टकट का नाम सेव करने से पहले ccam उसे bin फ़ोल्डर और `PATH` के बाक़ी सभी फ़ोल्डरों से मिलाकर जाँचता है:

<!-- motion:shortcuts-check -->

नाम क्रम से हर जाँच से गुज़रता है। हर जाँच के बगल में एक ऐसा नाम है जिसे वह जाँच नहीं मानती: `Work` pattern से मेल नहीं खाता, `run` ccam की कमांड है, `ccside` किसी दूसरे अकाउंट का है, `ccfile` नाम की फ़ाइल `~/.local/bin` में पहले से है, और `git` नाम `/usr/bin/git` को छिपा देता। जो नाम हर जाँच पास कर ले, केवल वही सेव होता है और उसी का लिंक बनता है।

1. ccam नाम को `^[a-z0-9][a-z0-9._-]{0,63}$` से मिलाता है, फिर ccam की अपनी कमांडों के नामों और दूसरे अकाउंट्स के शॉर्टकट से। वह `~/.local/bin/<name>` को देखता है, और `PATH` के बाक़ी हर फ़ोल्डर में उस नाम की ऐसी executable फ़ाइल मिलने पर मना कर देता है जो ccam का लिंक नहीं है।
2. ccam `config.toml` को एक अस्थायी फ़ाइल, `fsync` और `rename` के ज़रिए सेव करता है।
3. ccam पुराने शॉर्टकट का लिंक मिटाता है, लेकिन तभी जब वह ccam का लिंक हो।
4. ccam कॉन्फ़िग के सभी शॉर्टकट नाम के क्रम में देखता है और हर ग़ायब लिंक बनाता है: ccam बाइनरी के असली पाथ का symbolic link। किसी एक शॉर्टकट के रास्ते में कोई फ़ाइल हो, तो भी बाक़ी शॉर्टकट बनते हैं; त्रुटि संदेश ऐसे हर शॉर्टकट का नाम बताता है।

ccam अपना बनाया हर लिंक `~/.local/state/ccam/shortcuts.json` में दर्ज करता है, साथ में यह भी कि वह लिंक कौन-सी बाइनरी चलाता है। कोई लिंक ccam का अपना तब माना जाता है जब वह ccam के पाथ पर ले जाता हो, या जब लिंक और ccam का पाथ आख़िर में एक ही फ़ाइल तक पहुँचते हों। दर्ज किए गए जिस लिंक की बाइनरी तब से कहीं और चली गई हो या बदल गई हो (ccam बाइनरी किसी दूसरे फ़ोल्डर में गई, या ccam दोबारा इंस्टॉल हुआ), वह पुराना माना जाता है, और ccam उसे इस ccam बाइनरी की ओर मोड़ देता है। दर्ज किया गया जो लिंक ccam की किसी दूसरी इंस्टॉल की हुई कॉपी पर ले जाता है, उसे ccam जैसा है वैसा छोड़ देता है। कुछ भी हटाने या किसी फ़ाइल के ऊपर लिखने से पहले ccam हर बार ये जाँचें करता है, इसलिए वह उन फ़ाइलों को नहीं छूता जो उसने नहीं बनाईं, जैसे ccam की आपकी अपनी कॉपी या आपका ख़ुद बनाया लिंक।

जब आप शॉर्टकट चलाते हैं, तो ccam को बस आपका टाइप किया हुआ नाम चाहिए:

<!-- motion:shortcuts-link -->

shell `PATH` पर `ccwork` ढूँढता है, kernel लिंक के सहारे ccam बाइनरी तक पहुँचकर उसे शुरू करता है, और जिस नाम से उसे शुरू किया गया (`argv[0]`), वह अब भी `ccwork` ही होता है। `ccam` के अलावा किसी भी नाम से शुरू होने पर ccam `config.toml` एक बार लोड करता है और वह अकाउंट ढूँढता है जिसका `shortcut` यही नाम है। फिर वह पहले से लोड किए कॉन्फ़िग के साथ वही क़दम उठाता है जो [`ccam <name>`](/features/launch) उठाता है, और आपके आर्ग्युमेंट बिना छुए `claude` को दे देता है।

shell alias या wrapper स्क्रिप्ट की जगह symlink क्यों: symlink हर shell में और स्क्रिप्ट में काम करता है, इससे एक अतिरिक्त shell शुरू नहीं करना पड़ता, जिसमें लगभग 1 से 2 ms लगते, और लॉन्च अब भी केवल एक फ़ाइल पढ़ता है। `scripts/perf-check.sh` `hyperfine` से शॉर्टकट को मापता है, और उस पर भी वही 10 ms (p95) की सीमा लागू है जो `ccam <name>` पर।

### Windows पर

Windows पर शॉर्टकट `%USERPROFILE%\.local\bin` में `ccwork.exe` होता है। अकाउंट ढूँढने से पहले ccam नाम से `.exe` हटा देता है (बड़े-छोटे अक्षरों का फ़र्क किए बिना), इसलिए `ccwork`, `ccwork.exe` और `CCWORK.EXE` तीनों `work` को शुरू करते हैं। ccam पहले symbolic link बनाता है, जिसकी अनुमति Windows केवल Developer Mode में या administrator को देता है। यह अधिकार न हो, तो वह hard link बनाता है: उसी `ccam.exe` फ़ाइल का दूसरा नाम, जिसके लिए किसी विशेष अधिकार की ज़रूरत नहीं होती। hard link ccam का अपना तब माना जाता है जब वह `ccam.exe` वाली ही फ़ाइल हो।

hard link हमेशा वही फ़ाइल चलाता है जिससे वह बना था, इसलिए जब `ccam update` `ccam.exe` की जगह नई फ़ाइल रखता है, तो वह hard link वाले हर शॉर्टकट को नया कर देता है और `✓ shortcut ccwork renewed` प्रिंट करता है। `install.ps1` दोबारा चलाने पर `ccam shims install` के ज़रिए यही होता है (`OK 2 shortcuts now run the new ccam`)। `ccam shims install` और `ccam doctor --fix` भी ऐसे हर शॉर्टकट के साथ यही करते हैं जो ccam के किसी पुराने वर्ज़न की कॉपी हो। नाम की जाँच दूसरे `PATH` फ़ोल्डरों में `PATHEXT` के हर extension (`.exe`, `.cmd` वग़ैरह) के साथ `<name>` ढूँढती है।

शॉर्टकट किसी shell में टाइप करें (PowerShell, cmd.exe, Git Bash)। Explorer, Run dialog या `Start-Process` से खोला गया symbolic link अकेले `ccam` की तरह शुरू होता है, जो अकाउंट की जगह डैशबोर्ड खोल देता है।

## सुरक्षा और विशेष स्थितियाँ

- **ऐसा लिंक जो किसी अकाउंट का नहीं।** अगर `~/.local/bin` में ccam के किसी लिंक का नाम कोई अकाउंट इस्तेमाल नहीं करता, जैसे `config.toml` में `shortcut` को हाथ से बदलने के बाद, तो ccam डिफ़ॉल्ट अकाउंट पर नहीं जाता। वह `` ccam: ccold is not the shortcut of any account (see `ccam list`, `ccam shortcut`) `` कहकर रुक जाता है। `ccam shortcut` से नाम फिर से सेट करें, या लिंक मिटा दें।
- **पहले से मौजूद फ़ाइलें।** जो फ़ाइल ccam ने नहीं बनाई, उसे वह कभी नहीं बदलता। `ccam shims install` `<path> already exists and is not a ccam link, so it was left alone` बताता है और फिर भी बाक़ी लिंक बना देता है। ऐसे में `ccam add` और `ccam import` `shortcut: ccwork (not created; see above)` प्रिंट करते हैं।
- **दूसरी जगह ले जाई गई ccam बाइनरी।** अगर आप ccam बाइनरी को कहीं और ले जाएँ, तो ccam के बनाए लिंक ऐसे पाथ पर ले जाते हैं जो अब मौजूद नहीं है। `ccam shims install` (या `ccam doctor --fix`) उन्हें उस ccam बाइनरी की ओर मोड़ देता है जिससे आप कमांड चला रहे हैं।
- **नाम बदलना और हटाना।** `ccam rename` के बाद भी शॉर्टकट का नाम वही रहता है और लिंक काम करता रहता है, क्योंकि लिंक ccam पर ले जाता है और ccam नाम `config.toml` में ढूँढता है। `ccam remove` अकाउंट का लिंक मिटा देता है। `ccam shortcut <account> <new>` नया लिंक बनाने से पहले पुराना मिटा देता है।
- **PATH।** लिंक बनाते समय अगर `~/.local/bin` आपके `PATH` पर नहीं है, तो ccam `Note: /home/me/.local/bin is not in PATH. Add it to ~/.bashrc or ~/.zshrc:` प्रिंट करता है, और उसके बाद वह `export PATH=...` लाइन जिसे आपको जोड़ना है। Windows पर वह इसकी जगह PowerShell की वह लाइन प्रिंट करता है जो फ़ोल्डर को आपके user `PATH` में जोड़ती है।
- **बाद में जाँचना।** `ccam doctor` `missing shortcuts in /home/me/.local/bin: ccwork` बताता है, ccam का पुराना वर्ज़न चलाने वाले शॉर्टकट भी बताता है, और फ़ोल्डर `PATH` पर न हो तो चेतावनी देता है। `ccam doctor --fix` ग़ायब लिंक बनाता है और पुराने लिंक नए करता है, और `→ fixed` केवल उन्हीं के लिए कहता है जो उसने बनाए। जो शॉर्टकट किसी ऐसे दूसरे ccam को चलाता है जो अब भी इंस्टॉल है, वह काम करता है, इसलिए `ccam doctor` उसे केवल जानकारी के तौर पर दिखाता है; `ccam doctor --fix` उसे उस ccam बाइनरी की ओर मोड़ देता है जिससे आप कमांड चला रहे हैं, और `ccam add` व `ccam import` उसके लिए ``shortcut: ccwork (runs another ccam, <path>; `ccam doctor --fix` points it at this one)`` दिखाते हैं।

## संबंधित

- [अकाउंट स्विच करना](/features/launch)
- [अकाउंट जोड़ना](/features/accounts)
- [कमांड संदर्भ](/docs/commands#shortcuts)
- [ccam इंस्टॉल करें](/docs/install)
