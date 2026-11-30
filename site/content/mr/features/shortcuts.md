---
title: "शॉर्टकट कमांड"
description: "ccam shortcut ने खात्याला ccwork सारखी स्वतःची कमांड द्या, आणि ccam shims install ने ~/.local/bin मधील लिंक पुन्हा तयार करा."
updated: 2026-11-29
order: 8
translation: machine
sourceHash: "c0028a6ba8c7"
---

शॉर्टकट म्हणजे तुम्ही स्वतः नाव दिलेली कमांड. ती एका ठरावीक खात्याने Claude Code सुरू करते: `ccwork --resume` आणि `ccam work --resume` एकच काम करतात. प्रत्यक्षात ती `~/.local/bin` मधील ccam ची लिंक असते, त्यामुळे ती bash, zsh, स्क्रिप्ट्स आणि `PATH` मधून प्रोग्राम चालवणाऱ्या इतर कशातही चालते. शॉर्टकट ऐच्छिक आहेत; तुम्ही वारंवार सुरू करता त्या खात्यांसाठी ते तयार करा.

## वापर

### शॉर्टकट तयार करणे

```sh
ccam shortcut work ccwork
ccam shortcut 2 ccside
ccam add side --shortcut ccside
```

`ccam shortcut work ccwork` ने `ccwork` ही नवी कमांड तयार होते; ती `work` खात्याने Claude Code सुरू करते. `ccam shortcut 2 ccside` हेच काम क्रमांक 2 असलेल्या खात्यासाठी करते. खाते जोडतानाच `--shortcut` दिल्यास त्याच वेळी शॉर्टकटही तयार होतो:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

एका खात्याला जास्तीत जास्त एक शॉर्टकट असतो, आणि तो `~/.config/ccam/config.toml` मध्ये `shortcut` म्हणून साठवला जातो. `ccam add` चा विझार्ड आधी `Create a shortcut command for <name>? [y/N]` आणि मग `Shortcut name [cc<name>]:` विचारतो. विझार्ड न वापरता `ccam add` फक्त `--shortcut` दिल्यावरच शॉर्टकट तयार करते. `ccam list` प्रत्येक खात्याचा शॉर्टकट दाखवते (शॉर्टकट नसेल तर `-`).

ccam नावाचे नियम या क्रमाने तपासते:

- `a-z`, `0-9`, `.`, `-` आणि `_` यांपासून बनलेली 1 ते 64 अक्षरे, आणि सुरुवात अक्षराने किंवा अंकाने;
- `ccam`, `claude` किंवा `run`, `usage` सारखी ccam ची कमांड नसावी;
- दुसऱ्या खात्याचा शॉर्टकट नसावा;
- `~/.local/bin` मध्ये आधीपासून असलेली फाइल नसावी; ती ccam ने तयार केलेली लिंक असेल (उदा. याच खात्याचा शॉर्टकट) तर मात्र चालते;
- तुमच्या `PATH` वरील दुसऱ्या executable चे नाव नसावे.

`config.toml` लोड होताना तीसुद्धा याच नियमांनी तपासली जाते. तुम्ही हाताने बदललेला शॉर्टकट pattern मध्ये बसत नसेल, `claude` किंवा `ccam` असेल, किंवा दोन खाती तो वापरत असतील, तर तुम्ही तो दुरुस्त करेपर्यंत प्रत्येक कमांड त्या खात्याचे नाव सांगणारा संदेश देऊन अयशस्वी होते.

`--dry-run` दिल्यास `ccam shortcut` नाव तपासते आणि काहीही सेव्ह किंवा लिंक न करता `Would set the shortcut of work to ccwork.` छापते.

### शॉर्टकट पाहणे, त्याचे नाव बदलणे आणि तो काढणे

```sh
ccam shortcut work
ccam shortcut work ccw
ccam shortcut work --remove
```

कमांड न देता `ccam shortcut work` चालवल्यास खात्याचा शॉर्टकट दिसतो. नवी कमांड दिल्यास शॉर्टकटचे नाव बदलते: ccam जुनी लिंक हटवते आणि नवी तयार करते. `--remove` शॉर्टकट आणि त्याची लिंक हटवते. `--dry-run` सह काढताना ccam `Would remove ccwork, the shortcut of work.` छापते आणि काहीही बदलत नाही.

```console
$ ccam shortcut work ccw
✓ shortcut for work: ccw (was ccwork)
$ ccam shortcut work --remove
✓ ccw removed; work has no shortcut now
$ ccam shortcut work
work: none (add one with `ccam shortcut work ccwork`)
```

कमांड आणि `--remove` एकत्र दिल्यास ccam `give a command or --remove, not both` असे सांगून थांबते. खात्याला आधीपासून असलेलेच नाव पुन्हा दिल्यास ccam `work: ccwork (unchanged)` छापते, आणि लिंक नसेल तर ती पुन्हा तयार करते.

### शॉर्टकट वापरणे

```sh
ccwork -p "summarise" --output-format json
```

`ccam <name>` नावानंतरचे आर्ग्युमेंट्स जसे Claude Code ला देते, तसेच शॉर्टकट प्रत्येक आर्ग्युमेंट Claude Code ला देतो. यात `--dry-run` आणि `--help` सुद्धा येतात. सुरू करण्याआधी काय होईल ते पाहायचे असेल तर `ccam --dry-run work` वापरा.

### लिंक पुन्हा तयार करणे

```sh
ccam shims install
```

`ccam shims install` नसलेली प्रत्येक शॉर्टकट लिंक तयार करते, आणि जुन्या झालेल्या लिंक ही कमांड चालवणाऱ्या ccam बायनरीकडे वळवते. उदा. तुम्ही ccam दुसरीकडे हलवल्यानंतर हे उपयोगी पडते. एखाद्या शॉर्टकटच्या जागी आधीच फाइल असली तरी बाकीचे शॉर्टकट थांबत नाहीत. या कमांडला आर्ग्युमेंट लागत नाहीत, आणि `--dry-run` दिल्यास ती `` ccam: --dry-run is not supported by `ccam shims install`; nothing was changed `` असे सांगून नाकारते.

## हे कसे काम करते

शॉर्टकटचे नाव सेव्ह करण्याआधी ccam ते bin फोल्डर आणि `PATH` वरील इतर प्रत्येक फोल्डरशी जुळवून तपासते:

<!-- motion:shortcuts-check -->

नाव एकामागून एक तपासण्यांमधून खाली जाते. प्रत्येक तपासणीशेजारी ती नाकारत असलेले एक नाव दिले आहे: `Work` pattern मध्ये बसत नाही, `run` ही ccam ची कमांड आहे, `ccside` दुसऱ्या खात्याचा शॉर्टकट आहे, `ccfile` ही `~/.local/bin` मध्ये आधीपासून असलेली फाइल आहे, आणि `git` हे नाव दिल्यास `/usr/bin/git` झाकले जाईल. सगळ्या तपासण्या पार करणारे नावच सेव्ह होते आणि त्याची लिंक तयार होते.

1. ccam नाव आधी `^[a-z0-9][a-z0-9._-]{0,63}$` शी जुळवते, मग ccam च्या स्वतःच्या कमांड्सच्या नावांशी आणि इतर खात्यांच्या शॉर्टकटशी. ते `~/.local/bin/<name>` तपासते, आणि `PATH` वरील इतर प्रत्येक फोल्डरमध्ये त्या नावाची, ccam ची लिंक नसलेली executable फाइल असेल तर नाव नाकारते.
2. ccam `config.toml` तात्पुरती फाइल, `fsync` आणि `rename` वापरून सेव्ह करते.
3. ccam जुन्या शॉर्टकटची लिंक हटवते, पण ती ccam ची लिंक असेल तरच.
4. config मधील प्रत्येक शॉर्टकट ccam नावाच्या क्रमाने पाहते आणि नसलेली प्रत्येक लिंक तयार करते. ही लिंक ccam बायनरीच्या खऱ्या पाथकडे जाणारी symbolic link असते. एखाद्या शॉर्टकटच्या जागी फाइल असली तरी बाकीचे शॉर्टकट थांबत नाहीत; त्रुटीमध्ये अशा प्रत्येक शॉर्टकटचे नाव येते.

ccam ने तयार केलेली प्रत्येक लिंक, आणि प्रत्येक लिंक कोणती बायनरी चालवते, याची नोंद `~/.local/state/ccam/shortcuts.json` मध्ये असते. लिंक ccam च्या पाथकडे जात असेल, किंवा लिंक आणि ccam चा पाथ शेवटी एकाच फाइलकडे जात असतील, तर ती लिंक ccam ची स्वतःची मानली जाते. नोंदवलेल्या लिंकची बायनरी नंतर हलवली किंवा बदलली गेली असेल (ccam बायनरी दुसऱ्या फोल्डरमध्ये हलवली, पुन्हा इन्स्टॉल केले), तर ती लिंक जुनी ठरते, आणि ccam ती या ccam बायनरीकडे वळवते. ccam च्या दुसऱ्या इन्स्टॉल केलेल्या प्रतीकडे जाणारी नोंदवलेली लिंक मात्र आहे तशीच राहते. काढताना आणि overwrite करण्याआधीची प्रत्येक तपासणी या चाचण्यांमधून जाते. त्यामुळे ccam ने तयार न केलेल्या फाइल्सना (उदा. तुमची स्वतःची ccam ची प्रत किंवा तुम्ही स्वतः केलेली लिंक) ccam हात लावत नाही.

शॉर्टकट चालवल्यावर ccam ला फक्त तुम्ही टाइप केलेले नाव लागते:

<!-- motion:shortcuts-link -->

shell ला `PATH` वर `ccwork` सापडते, kernel लिंकचा माग घेऊन ccam बायनरी सुरू करतो, आणि ती ज्या नावाने सुरू झाली ते नाव (`argv[0]`) तरीही `ccwork` च असते. `ccam` सोडून दुसऱ्या कोणत्याही नावाने सुरू झाल्यास ccam `config.toml` एकदा लोड करते आणि `shortcut` म्हणून हेच नाव असलेले खाते शोधते. मग आधीच लोड झालेल्या config सह ते [`ccam <name>`](/features/launch) सारखेच टप्पे पार पाडते, आणि तुमचे आर्ग्युमेंट्स जसेच्या तसे `claude` ला देते.

shell alias किंवा wrapper script ऐवजी symbolic link का? symbolic link प्रत्येक shell मध्ये आणि स्क्रिप्ट्समध्ये चालते, जादा shell सुरू करावा लागत नाही (त्याला सुमारे 1 ते 2 ms लागले असते), आणि Claude Code सुरू करताना ccam तरीही एकच फाइल वाचते. `scripts/perf-check.sh` शॉर्टकटचा वेळ `hyperfine` ने मोजते, आणि त्याला `ccam <name>` प्रमाणेच 10 ms (p95) ची मर्यादा असते.

### Windows वर

Windows वर शॉर्टकट म्हणजे `%USERPROFILE%\.local\bin` मधील `ccwork.exe`. खाते शोधण्याआधी ccam शेवटचे `.exe` काढून टाकते (अक्षरे लहान असोत वा मोठी), त्यामुळे `ccwork`, `ccwork.exe` आणि `CCWORK.EXE` तिन्ही `work` सुरू करतात. ccam आधी symbolic link तयार करते; Windows ती Developer Mode मध्ये किंवा administrator लाच तयार करू देते. हा अधिकार नसेल तर ccam hard link तयार करते: त्याच `ccam.exe` फाइलचे दुसरे नाव, ज्यासाठी कोणत्याही विशेष अधिकाराची गरज नसते. hard link आणि `ccam.exe` एकच फाइल असेल तर ती hard link ccam ची स्वतःची मानली जाते.

hard link नेहमी ज्या फाइलपासून ती तयार झाली तीच फाइल चालवते. म्हणून `ccam update` `ccam.exe` च्या जागी नवी फाइल ठेवते तेव्हा hard link असलेला प्रत्येक शॉर्टकट नवा करते आणि `✓ shortcut ccwork renewed` छापते. `install.ps1` पुन्हा चालवल्यावर `ccam shims install` मार्फत हेच होते (`OK 2 shortcuts now run the new ccam`). ccam च्या जुन्या आवृत्तीची प्रत असलेल्या कोणत्याही शॉर्टकटसाठी `ccam shims install` आणि `ccam doctor --fix` सुद्धा हेच करतात. नावाची तपासणी इतर `PATH` फोल्डर्समध्ये `PATHEXT` मधील प्रत्येक extension सह (`.exe`, `.cmd` वगैरे) `<name>` शोधते.

शॉर्टकट shell मध्ये टाइप करा (PowerShell, cmd.exe, Git Bash). Explorer, Run dialog किंवा `Start-Process` मधून उघडलेली symbolic link साधे `ccam` म्हणून सुरू होते, आणि खात्याऐवजी डॅशबोर्ड उघडते.

## सुरक्षितता आणि अपवादात्मक स्थिती

- **कोणत्याही खात्याची नसलेली लिंक.** `~/.local/bin` मधील ccam च्या लिंकचे नाव कोणतेच खाते वापरत नसेल (उदा. तुम्ही `config.toml` मधील `shortcut` हाताने बदलल्यानंतर), तर ccam डीफॉल्ट खाते वापरत नाही. ते `` ccam: ccold is not the shortcut of any account (see `ccam list`, `ccam shortcut`) `` असे सांगून थांबते. `ccam shortcut` ने नाव पुन्हा सेट करा, किंवा ती लिंक हटवा.
- **आधीपासून असलेल्या फाइल्स.** ccam ने तयार न केलेली फाइल ccam कधीच बदलत नाही. `ccam shims install` `<path> already exists and is not a ccam link, so it was left alone` असे कळवते आणि तरीही बाकीच्या लिंक तयार करते. अशा वेळी `ccam add` आणि `ccam import` `shortcut: ccwork (not created; see above)` छापतात.
- **हलवलेली ccam बायनरी.** ccam बायनरी हलवल्यास ccam ने तयार केलेल्या लिंक आता अस्तित्वात नसलेल्या पाथकडे जातात. `ccam shims install` (किंवा `ccam doctor --fix`) त्या लिंक ही कमांड चालवणाऱ्या ccam बायनरीकडे वळवते.
- **नाव बदलणे आणि काढणे.** `ccam rename` शॉर्टकटचे नाव तेच ठेवते, आणि लिंक चालत राहते, कारण ती ccam कडे जाते आणि ccam ते नाव `config.toml` मध्ये शोधते. `ccam remove` खात्याची लिंक हटवते. `ccam shortcut <account> <new>` नवी लिंक तयार करण्याआधी जुनी हटवते.
- **PATH.** ccam लिंक तयार करताना `~/.local/bin` तुमच्या `PATH` वर नसेल, तर ते `Note: /home/me/.local/bin is not in PATH. Add it to ~/.bashrc or ~/.zshrc:` छापते, आणि त्याखाली जोडायची `export PATH=...` ओळ देते. Windows वर त्याऐवजी ते फोल्डर तुमच्या user `PATH` मध्ये जोडणारी PowerShell ओळ छापते.
- **नंतर तपासणे.** `ccam doctor` `missing shortcuts in /home/me/.local/bin: ccwork` आणि ccam ची जुनी आवृत्ती चालवणारे शॉर्टकट दाखवते, आणि फोल्डर `PATH` वर नसेल तर इशारा देते. `ccam doctor --fix` नसलेल्या लिंक तयार करते आणि जुन्या लिंक नव्या करते, आणि `→ fixed` फक्त स्वतः तयार केलेल्या लिंकसाठीच सांगते. अजूनही इन्स्टॉल असलेले दुसरे ccam चालवणारा शॉर्टकट चालतो, म्हणून `ccam doctor` तो फक्त माहितीसाठी दाखवते. `ccam doctor --fix` तो शॉर्टकट ही कमांड चालवणाऱ्या ccam बायनरीकडे वळवते, आणि `ccam add` व `ccam import` तो ``shortcut: ccwork (runs another ccam, <path>; `ccam doctor --fix` points it at this one)`` असा दाखवतात.

## संबंधित

- [खाते बदलणे](/features/launch)
- [खाती जोडणे](/features/accounts)
- [कमांड संदर्भ](/docs/commands#shortcuts)
- [ccam इन्स्टॉल करा](/docs/install)
