---
title: "ccam इन्स्टॉल करा"
metaTitle: "Linux, macOS आणि Windows वर ccam इन्स्टॉल करा"
description: "Linux, macOS किंवा Windows वर ccam एका कमांडने, Homebrew, .deb किंवा go install ने इन्स्टॉल करा आणि ccam update ने अपडेट करा. आधी Claude Code इन्स्टॉल असावे."
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

ccam Claude Code सुरू करून देते, म्हणून आधी [Claude Code](https://docs.claude.com/en/docs/claude-code/overview) इन्स्टॉल करा आणि `claude --version` चालते का ते तपासा.

Linux किंवा macOS वर टर्मिनलमध्ये हे चालवा:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

ही स्क्रिप्ट तुमच्या सिस्टमसाठीचे रिलीज डाउनलोड करते, त्याचा SHA-256 checksum तपासते आणि `ccam` बायनरी `~/.local/bin` मध्ये ठेवते. नंतर तुम्ही निवडलेल्या `ccwork` सारख्या शॉर्टकट कमांडही ccam याच फोल्डरमध्ये तयार करते. हा फोल्डर तुमच्या `PATH` मध्ये नसेल, तर `~/.bashrc` किंवा `~/.zshrc` मध्ये कोणती ओळ जोडायची ते स्क्रिप्ट छापते.

Windows वर हे PowerShell मध्ये चालवा:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

ही स्क्रिप्ट `ccam_windows_<arch>.zip` डाउनलोड करून त्याचा SHA-256 checksum तपासते आणि `ccam.exe` फाइल `%USERPROFILE%\.local\bin` मध्ये ठेवते. Claude Code चा installer `claude.exe` याच फोल्डरमध्ये ठेवतो. हा फोल्डर तुमच्या user `PATH` मध्ये अजून नसेल, तर स्क्रिप्ट तो जोडते आणि `%USERPROFILE%\bin` सारख्या नोंदी आहेत तशाच ठेवते. त्यानंतर नवीन टर्मिनल उघडा.

## समर्थित सिस्टम

- x86-64 आणि ARM64 वरील Linux: Ubuntu, Debian, Fedora, Arch, Alpine आणि इतर distributions. बायनरी static आहे आणि तिच्यासाठी इतर काहीही इन्स्टॉल करावे लागत नाही.
- Apple silicon आणि Intel वरील macOS.
- x86-64 आणि ARM64 वरील Windows 10 आणि 11, PowerShell, Windows Terminal किंवा Git Bash मध्ये:
  - शेअर केलेले फोल्डर Developer Mode शिवायही चालतात.
  - शेअर केलेल्या फाइल्ससाठी (`settings.json`, `CLAUDE.md`, `history.jsonl`) Developer Mode (Settings > System > For developers) लागतो, कारण Windows फक्त याच मोडमध्ये, किंवा administrator ला, फाइल्सच्या लिंक तयार करू देते. [Windows वर शेअरिंग](/features/share#on-windows) पाहा.
  - Developer Mode नसेल तर पहिले `ccam add` फक्त MCP सर्व्हर आणि एक्स्टेंशन्स शेअर करणारा `default` गट तयार करते, आणि Developer Mode चालू झाल्यावर बाकीचे कसे जोडायचे ते सांगते.
- WSL मध्ये ccam इतर कोणत्याही Linux सिस्टमसारखेच चालते.

## इन्स्टॉल करण्याचे इतर मार्ग

**Homebrew.** macOS आणि Linux वर:

```sh
brew install jhyunwoo/tap/ccam
```

`ccwork` सारखे शॉर्टकट तरीही `~/.local/bin` मध्येच तयार होतात, म्हणून तो फोल्डर तुमच्या `PATH` मध्ये असायला हवा. `brew upgrade` नंतरही ते चालत राहतात.

**Debian आणि Ubuntu पॅकेज.** [रिलीज पानावरून](https://github.com/jhyunwoo/ccam/releases) `ccam_<version>_linux_amd64.deb` डाउनलोड करा आणि इन्स्टॉल करा:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

हे पॅकेज `/usr/bin/ccam` इन्स्टॉल करते.

**सोर्समधून.** Go 1.26 किंवा त्यापेक्षा नवीन आवृत्ती असेल तर:

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

रिलीज tag (`@latest` किंवा `@vX.Y.Z`) इन्स्टॉल केला तर ccam तीच आवृत्ती सांगते, आणि `ccam update` व डॅशबोर्डमधील अपडेटचा पर्याय दोन्ही चालतात. `@main` चा build, किंवा tag नंतरचे commits असलेल्या local checkout चा build, आपली आवृत्ती `dev` सांगतो. अशा build ला `--version` दिल्याशिवाय `ccam update` अपडेट करत नाही.

**ठरावीक आवृत्ती.** `CCAM_VERSION` सेट करा:

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## शेल completion

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

completion `ccam` च्या प्रत्येक कमांड आणि पर्यायासाठी चालते, आणि खात्यांची नावेही पूर्ण करते.

## Claude Code साठी plugin

ccam चा पुरेपूर फायदा घेण्यासाठी ccam plugin इन्स्टॉल करा. वापर मर्यादेवर येणारी सूचना आणि मर्यादेची नोंद, `/ccam:switch`, [आपोआप खाते बदलणे](/features/auto-switch) आणि Claude ने [`ccam agent`](/features/agent) वापरणे, हे सगळे याच plugin वर अवलंबून आहे. हे plugin Claude Code ला स्वतः ccam वापरायलाही शिकवते: कोणत्या खात्यात जागा आहे ते तपासणे, `ccam pick` ने वेगवेगळ्या खात्यांवर समांतर `claude -p` workers सुरू करणे, आणि एखादे skill किंवा MCP सर्व्हर का दिसत नाही ते `ccam ext` ने समजावून सांगणे. ते Claude Code मध्येच इन्स्टॉल करा:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

हे plugin पुढील गोष्टी जोडते:

- एक skill: ते लॉग इन करणाऱ्या किंवा फाइल्स हलवणाऱ्या कमांड सुचवते, पण त्या कधीच स्वतः चालवत नाही;
- `/ccam:usage`, `/ccam:ext` आणि `/ccam:switch` या कमांड;
- `/ccam:agent-driven-development` हे skill: ते योजनेतील कामे आणि त्यांचे रिव्ह्यू [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts) मधून चालवते, त्यामुळे योजनेचा वापर तुमच्या इतर खात्यांवर जातो (plugin आधीपासून असेल तर [अपडेट करा](/docs/skills#3-update-or-remove));
- दोन hooks ([तपशील](/features/next#inside-claude-code)). सत्र वापर मर्यादेवर थांबले की पहिला hook टर्मिनलमध्ये सूचना दाखवतो; Linux आणि macOS वर [`auto_switch`](/features/auto-switch) चालू असेल, तर त्यानंतर ccam ते सत्र जागा असलेल्या दुसऱ्या खात्यावर हलवते. दुसऱ्या hook मुळे `/ccam:switch [account]` ने संभाषण दुसऱ्या खात्याकडे सोपवता येते.

हे hooks `ccam` चालवतात, म्हणून Claude Code ला दिसणाऱ्या `PATH` मध्ये ccam असायला हवे. plugin एकदाच इन्स्टॉल करा: एक्स्टेंशन्स आणि `settings.json` गटामार्फत शेअर करणारी सर्व खाती ते लोड करतात, आणि `default` गट नेमके हेच शेअर करतो. plugin कोणती खाती लोड करतात ते `ccam ext` दाखवते.

[Skills आणि plugins](/docs/skills) मध्ये प्रत्येक skill आणि कमांड काय करते, ती केव्हा वापरायची आणि Claude ला काय सांगायचे ते सांगितले आहे.

## Agents pane

`ccam-agents` plugin संभाषणाच्या बाजूला एक pane जोडते, जो या सत्रासाठी कोण काम करत आहे ते एका tree मध्ये दाखवतो, रन जसे सुरू झाले त्या क्रमाने. पहिली ओळ मुख्य सत्राची असते: [`ccam agent`](/features/agent#watching-agents) चा एखादा रन त्याचे खाते सांगतो तेव्हा ते खाते, `working` किंवा `idle`, आणि रन्सची स्थितीनुसार संख्या. त्याखाली या सत्राने सुरू केलेले `ccam agent` रन आणि Claude Code चे स्वतःचे subagents (Agent टूल) असतात, प्रत्येकासमोर त्याची स्थिती (चालू असताना spinner, मग `✓` पूर्ण, `✗` अयशस्वी, `■` थांबवलेले), ccam agent साठी खाते, तो किती वेळ चालला आणि त्याचे काम. जो रन दुसऱ्या रननंतर पुढे जातो, म्हणजे वापर मर्यादेवर दुसऱ्या खात्याने किंवा `--resume` ने, तो ज्या रनला पुढे चालवतो त्याच्या खाली लटकतो. मर्यादेवर जो रन पुढे गेला त्यावर `↪` दिसते, आणि त्याच्या पुढच्या रनचे शीर्षक `after limit` आणि नवीन खाते असे असते; resume ला `↻` चे चिन्ह असते. रुंद pane मध्ये प्रत्येक ओळीला समान अक्षावर एक time bar देखील असतो. पूर्ण झालेले रन ओळींपेक्षा जास्त झाले की सर्वात जुने `… <n> earlier finished` मध्ये आटोपले जातात. दोन्हींपैकी कोणताही रन चालू असताना स्टेटस लाइनमध्ये `ccam: <n> agent(s) running` दिसते. ते Claude Code मध्येच इन्स्टॉल करा:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

यासाठी mods चालवणारी Claude Code आवृत्ती (2.1.336 वर तपासलेली) आणि `PATH` मध्ये `ccam` लागते. ccam जुने असेल तर pane `This needs a newer ccam: run ccam update.` असे सांगतो, आणि `PATH` मध्ये `ccam` नसेल तर `ccam was not found on the PATH.` असे सांगतो. pane या सत्राच्या पहिल्या रनवेळी (कोणत्याही प्रकारच्या) एकदाच आपोआप उघडतो, आणि तेही फक्त टर्मिनल किमान 144 columns रुंद असेल तेव्हाच. `/ccam-agents` तो कोणत्याही रुंदीला उघडतो. pane फक्त या सत्राचे रन दाखवतो: [`auto_switch`](/features/auto-switch) आणि relay करतात तसे दुसऱ्या process मध्ये गेलेल्या सत्राचे agents दिसत नाहीत, तसेच teammates किंवा workflow agents ही दिसत नाहीत. Claude Code subagent ची ओळ Claude Code process जोपर्यंत चालू असते तोपर्यंत राहते, म्हणून `/clear` ने ती राहते, आणि Claude Code पुन्हा सुरू केल्यावर ती जाते.

## इन्स्टॉलेशन तपासा

```sh
ccam version
ccam doctor
```

Claude Code सापडते का, आणि प्रत्येक खात्याचा फोल्डर, लिंक आणि लॉगिन व्यवस्थित आहे का, हे `ccam doctor` तपासते. यानंतर [पहिला सेटअप](/docs/quick-start) करा.

## अपडेट

```sh
ccam update --check
ccam update
```

`ccam update --check` फक्त नवीन रिलीज आले आहे का ते सांगते. `ccam update` तुमच्या सिस्टमसाठीचे रिलीज डाउनलोड करते, त्याचा SHA-256 checksum रिलीजमधील `checksums.txt` शी जुळवून पाहते आणि मग `ccam` फाइल एकाच टप्प्यात बदलते. checksum जुळला नाही तर काहीच बदलत नाही. `ccwork` सारखे शॉर्टकट ccam च्या लिंक असतात, त्यामुळे ते लगेच नवीन आवृत्ती चालवतात.

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

डॅशबोर्डही (टर्मिनलमध्ये आर्ग्युमेंटशिवाय चालवलेले `ccam`) प्रत्येक वेळी उघडताना नवीन रिलीज तपासतो, आणि ते असेल तर अपडेट करायचे का ते विचारतो: `U` दाबा आणि होकार द्या. इतर कोणतीही कमांड अपडेट तपासत नाही, आणि ccam तुम्हाला विचारल्याशिवाय कधीच अपडेट होत नाही. एखादे ठरावीक रिलीज, अगदी जुने रिलीजसुद्धा, इन्स्टॉल करायचे असेल तर `--version` द्या. काहीही न बदलता काय डाउनलोड होईल आणि कोणती फाइल बदलेल, ते `ccam --dry-run update` दाखवते.

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

इन्स्टॉल स्क्रिप्ट पुन्हा चालवली तरी `~/.local/bin` मधील प्रत अपडेट होते. ccam रिलीज tag वरून `go install` ने बनवले असेल, तर `ccam update` चालवा किंवा तीच `go install` कमांड पुन्हा चालवा.

**Windows.** `ccam update` Windows साठीची `.zip` डाउनलोड करते. Windows वर चालू असलेला प्रोग्राम बदलता येत नाही, म्हणून ccam जुन्या बायनरीचे नाव बदलून `ccam.exe.old` करते, आणि पुढचे अपडेट ही फाइल हटवते. आधीच्या `ccam.exe.old` वरून एखादे सत्र अजून चालू असेल, तर जुन्या बायनरीला `ccam.exe.old-<time>` हे नाव मिळते. hard link असलेले शॉर्टकट ccam त्यानंतर लगेच नवे करते. `install.ps1` पुन्हा चालवले तरी असेच होते, जुन्या बायनरीवरून Claude Code सत्र चालू असतानाही. hard link असलेले शॉर्टकट नवे करताना ही स्क्रिप्ट `OK 2 shortcuts now run the new ccam` छापते.

**Homebrew.** Homebrew ने इन्स्टॉल केलेले ccam `ccam update` स्वतः बदलत नाही, ते Homebrew वर सोडते. ते असे अपडेट करा:

```sh
brew upgrade ccam
```

**Debian आणि Ubuntu पॅकेज.** apt ने इन्स्टॉल केलेली `/usr/bin/ccam` फाइल `ccam update` बदलत नाही; त्याऐवजी ते पुढच्या पायऱ्या छापते. [रिलीज पानावरून](https://github.com/jhyunwoo/ccam/releases) नवीन `ccam_<version>_linux_amd64.deb` डाउनलोड करा आणि जुन्या पॅकेजवरच इन्स्टॉल करा:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## अनइन्स्टॉल

`ccam uninstall` ccam आणि त्याने तयार केलेले सगळे काढून टाकते. आधी काय काय जाणार आहे त्याची यादी दाखवते आणि मग विचारते:

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall` फक्त ती यादी दाखवते आणि काहीच काढत नाही. dry run शिवाय चालवले की `ccam uninstall` हे करते:

- `ccam remove` प्रमाणेच प्रत्येक खाते काढून टाकते. ccam च्या फोल्डरमधील खाते आधी लॉग आउट करते आणि मग त्याच्या फोल्डरसह हटवते, म्हणजे त्याचा संभाषण इतिहास आणि सेटिंग्जही जातात.
- तुम्ही [इम्पोर्ट केलेला](/docs/commands) `~/.claude` फोल्डर साध्या `claude` साठी आहे तिथेच राहतो. तो एखाद्या गटात असेल, तर त्याने शेअर केलेल्या प्रत्येक गोष्टीची प्रत त्याला परत मिळते. ccam ने आधीची स्टेटस लाइन wrap केली असेल, तर त्याच्या `settings.json` मध्ये ccam च्या स्टेटस लाइनऐवजी ती आधीची स्टेटस लाइन परत येते. त्यात ccam plugin असेल, तर Claude Code मध्ये चालवायची `/plugin uninstall` कमांड ccam छापते.
- शॉर्टकट कमांड, `~/.config/ccam`, `~/.local/share/ccam` (ccam च्या trash सह) आणि `~/.local/state/ccam` हटवते, आणि सर्वात शेवटी `ccam` कमांड स्वतः.

एखादे खाते चालू असेल तर ccam नकार देते; आधी त्या खात्याची Claude Code सत्रे बंद करा. apt ने इन्स्टॉल केलेली `/usr/bin/ccam` तशीच राहते; ती नंतर `sudo apt remove ccam` ने काढा. Homebrew ने इन्स्टॉल केलेले ccam सुद्धा तसेच राहते: `brew uninstall ccam` चालवा. Windows वर चालू असलेला प्रोग्राम स्वतःला हटवू शकत नाही, म्हणून `ccam uninstall` शेवटी `ccam.exe` साठीची `Remove-Item` कमांड छापते.
