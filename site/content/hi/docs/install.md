---
title: "ccam इंस्टॉल करें"
metaTitle: "Linux, macOS और Windows पर ccam इंस्टॉल करें"
description: "ccam को Linux, macOS या Windows पर एक कमांड, Homebrew, .deb या go install से इंस्टॉल करें और ccam update से अपडेट करें। पहले Claude Code इंस्टॉल होना चाहिए।"
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

ccam आपके लिए Claude Code शुरू करता है, इसलिए पहले [Claude Code](https://docs.claude.com/en/docs/claude-code/overview) इंस्टॉल करें और देख लें कि `claude --version` चलता है।

Linux या macOS पर टर्मिनल में यह कमांड चलाएँ:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

स्क्रिप्ट आपके सिस्टम के लिए रिलीज़ डाउनलोड करती है, उसका SHA-256 checksum जाँचती है और `ccam` को `~/.local/bin` में रख देती है। बाद में आप `ccwork` जैसी जो शॉर्टकट कमांड चुनेंगे, ccam उन्हें भी इसी फ़ोल्डर में बनाएगा। अगर यह फ़ोल्डर आपके `PATH` में नहीं है, तो स्क्रिप्ट वह लाइन दिखा देती है जिसे `~/.bashrc` या `~/.zshrc` में जोड़ना है।

Windows पर PowerShell में यह चलाएँ:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

यह स्क्रिप्ट `ccam_windows_<arch>.zip` डाउनलोड करती है, उसका SHA-256 checksum जाँचती है और `ccam.exe` को `%USERPROFILE%\.local\bin` में रखती है। Claude Code का installer भी `claude.exe` को इसी फ़ोल्डर में रखता है। अगर यह फ़ोल्डर अभी आपके user `PATH` में नहीं है, तो स्क्रिप्ट उसे जोड़ देती है और `%USERPROFILE%\bin` जैसी बाक़ी एंट्रियों को नहीं छेड़ती। इसके बाद नया टर्मिनल खोलें।

## समर्थित सिस्टम

- x86-64 और ARM64 पर Linux: Ubuntu, Debian, Fedora, Arch, Alpine और दूसरे डिस्ट्रीब्यूशन। बाइनरी static है और उसे किसी dependency की ज़रूरत नहीं होती।
- Apple silicon और Intel पर macOS।
- x86-64 और ARM64 पर Windows 10 और 11, PowerShell, Windows Terminal या Git Bash में:
  - साझा फ़ोल्डर Developer Mode के बिना भी काम करते हैं।
  - साझा फ़ाइलों (`settings.json`, `CLAUDE.md`, `history.jsonl`) के लिए Developer Mode (Settings > System > For developers) चालू होना चाहिए, क्योंकि Windows में फ़ाइलों के लिंक या तो इसी मोड में बन सकते हैं, या administrator बना सकता है। ज़्यादा जानकारी के लिए [Windows पर साझा करना](/features/share#on-windows) देखें।
  - Developer Mode के बिना पहला `ccam add` ऐसा `default` ग्रुप बनाता है जिसमें सिर्फ़ MCP सर्वर और एक्सटेंशन होते हैं, और बताता है कि Developer Mode चालू करने के बाद बाक़ी चीज़ें कैसे जोड़ें।
- WSL के अंदर ccam ठीक वैसे ही काम करता है जैसे किसी दूसरे Linux सिस्टम पर।

## इंस्टॉल करने के दूसरे तरीक़े

**Homebrew।** macOS और Linux पर:

```sh
brew install jhyunwoo/tap/ccam
```

`ccwork` जैसे शॉर्टकट तब भी `~/.local/bin` में ही बनते हैं, इसलिए वह फ़ोल्डर आपके `PATH` में होना चाहिए। `brew upgrade` के बाद भी वे चलते रहते हैं।

**Debian और Ubuntu पैकेज।** [रिलीज़ पेज](https://github.com/jhyunwoo/ccam/releases) से `ccam_<version>_linux_amd64.deb` डाउनलोड करके इंस्टॉल करें:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

यह पैकेज `/usr/bin/ccam` इंस्टॉल करता है।

**सोर्स से।** Go 1.26 या उससे नए वर्ज़न के साथ:

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

रिलीज़ टैग (`@latest` या `@vX.Y.Z`) से इंस्टॉल करने पर ccam वही वर्ज़न बताता है, `ccam update` भी काम करता है, और डैशबोर्ड में अपडेट का सुझाव भी आता है। `@main` से, या किसी टैग के बाद के commits वाले local checkout से बना build अपना वर्ज़न `dev` बताता है, और जब तक आप `--version` न दें, `ccam update` ऐसे build को अपडेट करने से मना कर देता है।

**कोई ख़ास वर्ज़न।** `CCAM_VERSION` सेट करें:

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## Shell completion चालू करें

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

Completion हर `ccam` कमांड, विकल्प और अकाउंट के नाम के लिए काम करता है।

## Claude Code के लिए plugin

ccam का पूरा फ़ायदा उठाने के लिए ccam plugin इंस्टॉल करें। उपयोग सीमा पर मिलने वाला notification और सीमा का रिकॉर्ड, `/ccam:switch`, [अकाउंट का अपने-आप स्विच होना](/features/auto-switch) और Claude का [`ccam agent`](/features/agent) इस्तेमाल करना, ये सब इसी plugin पर निर्भर हैं। साथ ही, यह ख़ुद Claude Code को ccam इस्तेमाल करना सिखाता है: किस अकाउंट में गुंजाइश है यह देखना, `ccam pick` से अलग-अलग अकाउंट्स पर समानांतर `claude -p` workers शुरू करना, और `ccam ext` से यह समझाना कि कोई skill या MCP सर्वर क्यों नहीं मिल रहा। इसे Claude Code के अंदर इंस्टॉल करें:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

यह plugin ये चीज़ें जोड़ता है:

- एक skill, जो लॉग इन करने वाली या फ़ाइलें दूसरी जगह ले जाने वाली कमांड सुझाता है, पर उन्हें कभी ख़ुद नहीं चलाता;
- `/ccam:usage`, `/ccam:ext` और `/ccam:switch` कमांड;
- skill `/ccam:agent-driven-development`, जो किसी implementation plan के tasks और उनके reviews [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts) से चलाता है, ताकि योजना का उपयोग आपके दूसरे अकाउंट्स पर पड़े (अगर plugin पहले से इंस्टॉल है, तो [उसे अपडेट करें](/docs/skills#3-update-or-remove));
- दो hooks ([विवरण](/features/next#inside-claude-code))। जब कोई session उपयोग सीमा पर रुकता है, तो पहला hook टर्मिनल में notification दिखाता है; Linux और macOS पर [`auto_switch`](/features/auto-switch) चालू हो, तो इसके बाद ccam उस session को गुंजाइश वाले किसी दूसरे अकाउंट पर ले जाता है। दूसरा hook `/ccam:switch [account]` से बातचीत को किसी दूसरे अकाउंट को सौंपने देता है।

ये hooks `ccam` चलाते हैं, इसलिए ccam उस `PATH` में होना चाहिए जो Claude Code को दिखता है। plugin एक ही बार इंस्टॉल करें: जो अकाउंट किसी ग्रुप के ज़रिए एक्सटेंशन और `settings.json` साझा करते हैं, जैसे `default` ग्रुप वाले अकाउंट, वे सब इसे लोड कर लेते हैं। कौन-से अकाउंट इसे लोड करते हैं, यह `ccam ext` बताता है।

[Skills और plugins](/docs/skills) में हर skill और कमांड के बारे में है: वह क्या करती है, कब इस्तेमाल करें और Claude से क्या कहें।

## Agents pane

`ccam-agents` plugin बातचीत के बगल में एक pane जोड़ता है, जो दिखाता है कि इस session के लिए कौन काम कर रहा है। यह एक tree है, जिसमें runs उसी क्रम में हैं जिसमें शुरू हुए। पहली लाइन main session की है: उसमें `working` या `idle` दिखता है और स्थिति के हिसाब से runs की गिनती, और जब कोई [`ccam agent`](/features/agent#watching-agents) run उसका अकाउंट बता दे, तब वह अकाउंट भी। उसके नीचे इस session के शुरू किए `ccam agent` runs और Claude Code के अपने subagents (Agent tool) हैं। हर एक के साथ उसकी स्थिति दिखती है (चलते समय spinner, फिर `✓` पूरा, `✗` विफल, `■` रोका गया), ccam agent के लिए अकाउंट, वह कितनी देर से चल रहा है और उसका task। जो run किसी दूसरे run के बाद चलता है, चाहे उपयोग सीमा पर दूसरे अकाउंट से या `--resume` से, वह उसी run के नीचे आता है जिसे वह आगे बढ़ाता है। जो run सीमा पर आगे गया, उस पर `↪` दिखता है, और उसका अगला हिस्सा नए अकाउंट के साथ `after limit` शीर्षक से दिखता है; resume पर `↻` का निशान होता है। चौड़े pane में हर लाइन पर एक साझा axis पर time bar भी होती है। पूरे हो चुके runs लाइनों से ज़्यादा हो जाएँ, तो सबसे पुराने `… <n> earlier finished` में समेट दिए जाते हैं। जब तक दोनों में से किसी भी तरह का कोई run चल रहा हो, स्टेटस लाइन में `ccam: <n> agent(s) running` दिखता है। इसे Claude Code के अंदर इंस्टॉल करें:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

इसके लिए ऐसा Claude Code वर्ज़न चाहिए जो mods चलाता हो (2.1.336 पर जाँचा गया) और `PATH` में `ccam` होना चाहिए; ccam पुराना हो तो pane `This needs a newer ccam: run ccam update.` कहता है, और `PATH` में `ccam` न हो तो `ccam was not found on the PATH.` कहता है। pane इस session के पहले run पर (किसी भी तरह के) एक बार अपने-आप खुलता है, और सिर्फ़ तब जब टर्मिनल कम से कम 144 columns चौड़ा हो। `/ccam-agents` उसे किसी भी चौड़ाई पर खोलता है। यह सिर्फ़ इसी session के runs दिखाता है: जो session किसी दूसरे process पर चला गया, जैसा [`auto_switch`](/features/auto-switch) और relay में होता है, उसके agents नहीं दिखते, और teammates या workflow agents भी नहीं दिखते। Claude Code के subagent की लाइन उतनी देर रहती है जितनी देर Claude Code process चलता है, इसलिए `/clear` उसे रखता है, और Claude Code दोबारा शुरू करने पर वह हट जाती है।

## इंस्टॉलेशन जाँचें

```sh
ccam version
ccam doctor
```

`ccam doctor` जाँचता है कि Claude Code मिल रहा है और हर अकाउंट फ़ोल्डर, लिंक और लॉगिन ठीक है। इसके बाद [पहला सेटअप](/docs/quick-start) करें।

## अपडेट करें

```sh
ccam update --check
ccam update
```

`ccam update --check` सिर्फ़ यह बताता है कि कोई नई रिलीज़ आई है या नहीं। `ccam update` आपके सिस्टम के लिए रिलीज़ डाउनलोड करता है, रिलीज़ की `checksums.txt` से उसका SHA-256 checksum मिलाता है और फिर `ccam` फ़ाइल को एक ही क़दम में बदल देता है। checksum मेल न खाए, तो कुछ भी नहीं बदलता। `ccwork` जैसे शॉर्टकट ccam के लिंक हैं, इसलिए वे तुरंत नया वर्ज़न चलाने लगते हैं।

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

डैशबोर्ड (टर्मिनल में बिना आर्ग्युमेंट के `ccam`) भी हर बार खुलते समय नई रिलीज़ की जाँच करता है, और नई रिलीज़ हो तो उसे इंस्टॉल करने का सुझाव देता है: `U` दबाएँ और पुष्टि करें। इसके अलावा कोई कमांड अपडेट की जाँच नहीं करती, और ccam बिना पूछे कभी अपडेट नहीं होता। कोई ख़ास रिलीज़ इंस्टॉल करनी हो, चाहे वह पुरानी ही क्यों न हो, तो `--version` दें। `ccam --dry-run update` कुछ भी बदले बिना दिखाता है कि क्या डाउनलोड होगा और क्या बदला जाएगा।

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

इंस्टॉल स्क्रिप्ट दोबारा चलाने से भी `~/.local/bin` वाली कॉपी अपडेट हो जाती है। अगर आपने ccam किसी रिलीज़ टैग से `go install` के ज़रिए बनाया था, तो `ccam update` चलाएँ या वही `go install` कमांड फिर से चलाएँ।

**Windows।** `ccam update` Windows के लिए `.zip` डाउनलोड करता है। Windows पर चलते हुए प्रोग्राम की फ़ाइल बदली नहीं जा सकती, इसलिए ccam पुरानी बाइनरी का नाम बदलकर `ccam.exe.old` कर देता है, और अगला अपडेट उसे मिटा देता है। अगर किसी पुराने `ccam.exe.old` से कोई session अब भी चल रहा हो, तो नया नाम `ccam.exe.old-<time>` होता है। hard link वाले शॉर्टकट इसके तुरंत बाद नए सिरे से बन जाते हैं। `install.ps1` दोबारा चलाने पर भी यही होता है, तब भी जब पुरानी बाइनरी से कोई Claude Code session चल रहा हो; hard link वाले शॉर्टकट नए सिरे से बनाने पर यह `OK 2 shortcuts now run the new ccam` दिखाता है।

**Homebrew।** Homebrew से इंस्टॉल हुए ccam को `ccam update` ख़ुद नहीं बदलता, यह काम Homebrew पर छोड़ देता है। उसे इस तरह अपडेट करें:

```sh
brew upgrade ccam
```

**Debian और Ubuntu पैकेज।** apt से इंस्टॉल हुए `/usr/bin/ccam` को `ccam update` नहीं बदलता, बल्कि ये क़दम बता देता है: [रिलीज़ पेज](https://github.com/jhyunwoo/ccam/releases) से नया `ccam_<version>_linux_amd64.deb` डाउनलोड करें और उसे पुराने पैकेज के ऊपर इंस्टॉल करें:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## अनइंस्टॉल करें

`ccam uninstall` ccam को और उसकी बनाई हर चीज़ को हटा देता है। पहले यह बताता है कि क्या-क्या हटेगा, फिर आपसे पूछता है:

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall` सिर्फ़ यह सूची दिखाता है और कुछ नहीं हटाता। इसके बिना चलाने पर `ccam uninstall` ये काम करता है:

- हर अकाउंट उसी तरह हटता है जैसे `ccam remove` से हटता है। जो अकाउंट ccam के फ़ोल्डरों में है, वह पहले लॉग आउट होता है, फिर ccam उसका फ़ोल्डर मिटा देता है, और उसके साथ उसकी बातचीत का इतिहास और सेटिंग्स भी मिट जाती हैं।
- आपका [import किया हुआ](/docs/commands) `~/.claude` फ़ोल्डर अपनी जगह पर रहता है, ताकि सीधे चलाया गया `claude` उसे इस्तेमाल करता रहे। अगर वह किसी ग्रुप में है, तो उसने जो कुछ साझा किया था, उस सबकी कॉपी उसे वापस मिल जाती है। उसकी `settings.json` में ccam की स्टेटस लाइन हट जाती है और उसकी जगह वह स्टेटस लाइन लौट आती है जिसे ccam ने wrap किया था, अगर ऐसी कोई थी। अगर उसमें ccam plugin है, तो ccam वह `/plugin uninstall` कमांड दिखा देता है जिसे Claude Code में चलाना है।
- शॉर्टकट कमांड, `~/.config/ccam`, `~/.local/share/ccam` (ccam के trash फ़ोल्डर समेत) और `~/.local/state/ccam` भी मिट जाते हैं, और आख़िर में ख़ुद `ccam` कमांड भी।

कोई अकाउंट चल रहा हो, तो ccam अनइंस्टॉल करने से मना कर देता है; पहले उस अकाउंट के Claude Code sessions बंद करें। apt से इंस्टॉल हुआ `/usr/bin/ccam` नहीं हटता; उसे बाद में `sudo apt remove ccam` से हटाएँ। Homebrew से इंस्टॉल हुआ ccam भी नहीं हटता: `brew uninstall ccam` चलाएँ। Windows पर चलता हुआ प्रोग्राम ख़ुद को मिटा नहीं सकता, इसलिए `ccam uninstall` आख़िर में `ccam.exe` हटाने के लिए `Remove-Item` कमांड दिखाता है।
