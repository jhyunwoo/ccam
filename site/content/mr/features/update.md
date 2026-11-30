---
title: "ccam अपडेट करणे"
description: "ccam update SHA-256 तपासणीनंतर ccam च्या जागी GitHub वरील नवीनतम रिलीज ठेवते; --check फक्त कळवते आणि --version सांगितलेला रिलीज tag इन्स्टॉल करते."
updated: 2026-11-29
order: 18
translation: machine
sourceHash: "528c176166d9"
---

`ccam update` GitHub वरून ccam चे रिलीज डाउनलोड करते, ते रिलीजमधील `checksums.txt` शी जुळवून तपासते, आणि चालू बायनरी एकाच rename ने बदलते. तुम्ही ccam इन्स्टॉल स्क्रिप्टने किंवा archive मधून इन्स्टॉल केले असेल तर हे वापरा. [डॅशबोर्ड](/features/dashboard) सुद्धा प्रत्येक वेळी उघडताना GitHub ला नवीनतम रिलीज विचारतो, आणि ते `U` ने घेण्याचा पर्याय देतो; ही कळ दाबल्यावर डॅशबोर्ड आधी विचारतो आणि मग हेच टप्पे चालवतो. इतर कमांड्स GitHub शी कधीच संपर्क करत नाहीत, त्यामुळे ऑफलाइन असतानाही त्या तशाच चालतात.

## वापर

### नवीनतम रिलीज इन्स्टॉल करणे

```sh
ccam update
```

`ccam update` GitHub ला नवीनतम रिलीज विचारते, ते डाउनलोड करते, तपासते आणि ccam बदलते:

```console
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.4.0 → 0.5.0 (/home/you/.local/bin/ccam)
```

नवीन रिलीज नसेल तर ccam `ccam 0.4.0 is up to date.` छापते आणि काहीही बदलत नाही.

### नवीन रिलीज आले आहे का ते पाहणे

```sh
ccam update --check
```

`--check` फक्त नवीन रिलीज आले आहे का ते सांगते, आणि काहीही डाउनलोड करत नाही:

```console
$ ccam update --check
ccam 0.5.0 is available (you have 0.4.0). Run `ccam update`.
```

### ठरावीक रिलीज इन्स्टॉल करणे

```sh
ccam update --version v0.3.0
```

`--version` तुम्ही सांगितलेले रिलीज इन्स्टॉल करते, मग ते तुमच्याकडच्या आवृत्तीपेक्षा नवे असो वा जुने. त्यामुळे आधीच्या आवृत्तीवर परत जायचे असेल तरी हाच मार्ग आहे. tag `vMAJOR.MINOR.PATCH` सारखा असावा; त्याला pre-release किंवा build suffix जोडता येतो, आणि सुरुवातीचा `v` वगळला तरी चालतो. इतर काहीही दिल्यास कमांड अयशस्वी होते, उदा. `--version takes a release tag such as v0.3.0, not "1.2"`. तुमच्याकडे आधीच असलेली आवृत्ती दिली तर ccam `ccam 0.4.0 is already installed.` छापते. `--check` आणि `--version` एकत्र वापरता येत नाहीत.

### अपडेट आधी पाहणे

```sh
ccam --dry-run update
```

`--dry-run` दिल्यास ccam नवीनतम tag शोधते (`--version` ने tag दिला नसेल तर) आणि बायनरीवर त्याच तपासण्या चालवते. मग काहीही डाउनलोड न करता, ते काय डाउनलोड करेल, कशाशी तपासेल आणि काय बदलेल ते छापते:

```console
$ ccam --dry-run update
Would update ccam 0.4.0 → 0.5.0:
  download  https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
  verify    with https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/checksums.txt
  replace   /home/you/.local/bin/ccam
```

## हे कसे काम करते

इन्स्टॉल केलेल्या बायनरीला हात लावण्याआधी ccam डाउनलोड केलेली फाइल तपासते, आणि बायनरी एकाच rename ने बदलते. Claude Code सुरू करताना यातला कोणताही कोड चालत नाही.

1. ccam चालू बायनरी शोधते, आणि symbolic links सोडवून तिचा खरा पाथ काढते. बदलली जाते ती याच खऱ्या पाथवरची फाइल.
2. `--version` दिले नसेल तर ccam `<releases>/latest` ची विनंती पाठवते, पण redirect पाळत नाही, आणि `Location` header मधून tag वाचते (`…/tag/v0.5.0`). ccam यासाठी GitHub API ऐवजी releases पान वापरते, त्यामुळे API ची तासाला 60 विनंत्यांची मर्यादा लागू होत नाही. 10 सेकंदांत उत्तर आले नाही तर ही चौकशी थांबते.
3. ccam tag एका काटेकोर pattern शी जुळवून तपासते. tag डाउनलोडच्या URLs मध्ये आणि छापलेल्या shell कमांडमध्ये जातो, म्हणून `/`, `%`, spaces किंवा shell ची विशेष अक्षरे असलेले काहीही ccam पुढे जाऊ देत नाही. मग ccam त्याची चालू आवृत्तीशी तुलना करते; pre-release त्याच्या रिलीजच्या आधीचे मानले जाते.
4. बायनरी बदलण्याची मुळात परवानगी आहे का, ते ccam ठरवते (खाली पाहा).
5. ccam `ccam_<os>_<arch>.tar.gz` (Windows वर `ccam_windows_<arch>.zip`) आणि `checksums.txt` एकाच वेळी डाउनलोड करते; दोन्हींना मिळून 2 मिनिटे मिळतात. प्रत्येक डाउनलोडची कमाल मर्यादा 256 MB आहे.
6. पुढचे काहीही होण्याआधी archive चा SHA-256 `checksums.txt` मधील त्याच्या ओळीशी जुळायलाच हवा. ओळ नसेल किंवा checksum वेगळा असेल, तर अपडेट `nothing was changed` असे सांगून थांबते.
7. ccam archive वाचते, आणि त्यातली `ccam` नावाची पहिली साधी फाइल घेते (Windows च्या zip मधून `ccam.exe`). फोल्डर, लिंक आणि इतर नोंदींकडे ते दुर्लक्ष करते, आणि बायनरीलाही 256 MB ची कमाल मर्यादा असते.
8. ccam नवी बायनरी जुन्या बायनरीशेजारी `.ccam.tmp*` या तात्पुरत्या फाइलमध्ये, जुन्या फाइलच्या permission bits सह लिहिते. मग ती फाइल डिस्कवर पक्की करते (flush) आणि rename करून जुन्या फाइलच्या जागी ठेवते.

mirror साठी किंवा चाचण्यांसाठी `CCAM_RELEASES_URL` हा environment variable `https://github.com/jhyunwoo/ccam/releases` ची जागा घेतो. त्याची रचनाही तशीच असायला हवी: `<url>/latest` हे `<url>/tag/<tag>` कडे redirect करते, आणि assets `<url>/download/<tag>/<asset>` वर असतात.

tag शोधण्यापासून rename पर्यंतची संपूर्ण प्रक्रिया:

<!-- motion:update-pipeline -->

archive आणि `checksums.txt` समांतर डाउनलोड होतात, आणि checksum जुळेपर्यंत ccam काहीही लिहीत नाही. rename atomic असतो, त्यामुळे crash झाला किंवा डिस्क भरली तरी जुनी किंवा नवी यांपैकी एक पूर्ण बायनरी राहते, अर्धवट बायनरी कधीच नाही. `~/.local/bin/ccwork` सारख्या शॉर्टकट कमांड्स ccam बायनरीच्या symbolic links असतात, त्यामुळे काहीही न बदलता त्या नवी आवृत्ती चालवतात.

Windows वर चालू प्रोग्रामची फाइल बदलता किंवा हटवता येत नाही, फक्त तिचे नाव बदलता येते. म्हणून ccam नवी बायनरी `ccam.exe.new` मध्ये लिहिते, चालू `ccam.exe` चे नाव `ccam.exe.old` करते, आणि नव्या फाइलचे नाव `ccam.exe` करते. शेवटचा टप्पा अयशस्वी झाला, तर ccam जुन्या बायनरीला तिचे मूळ नाव परत देते. पुढचे अपडेट हटवता येतील तितक्या `ccam.exe.old` फाइल्स हटवते. आधीच्या `ccam.exe.old` वरून एखादे सत्र अजून चालू असेल, तर चालू बायनरीचे नाव त्याऐवजी `ccam.exe.old-<time>` होते. symbolic link ऐवजी hard link असलेले शॉर्टकट ([शॉर्टकट कमांड](/features/shortcuts)) ccam त्यानंतर लगेच नवे करते, त्यामुळे तेही नवी आवृत्ती चालवतात. यात फक्त आत्ता बदललेल्या बायनरीच्याच नाही, तर ccam ने तयार केलेल्या, ccam च्या कोणत्याही जुन्या आवृत्तीच्या hard links चा समावेश होतो.

### पॅकेजने इन्स्टॉल केलेले ccam

`.deb` मधून इन्स्टॉल केलेली ccam ची प्रत apt सांभाळते. apt ला न कळवता ती बदलली, तर package database आणि प्रत्यक्ष फाइल यांचा मेळ राहणार नाही. म्हणून डाउनलोड करण्याआधी ccam बायनरी कोणाच्या ताब्यात आहे ते तपासते:

<!-- motion:update-managed -->

1. `/usr/bin`, `/bin`, `/usr/sbin` किंवा `/sbin` मधील बायनरी पॅकेजने सांभाळलेली मानली जाते.
2. बायनरी इतरत्र असेल, `dpkg` इन्स्टॉल असेल आणि `dpkg -S <path>` यशस्वी झाले, तर तीही पॅकेजने सांभाळलेली मानली जाते.
3. नाहीतर तिथे लिहिता येते का ते पाहण्यासाठी ccam बायनरीशेजारी `.ccam-update-*` ही तात्पुरती फाइल तयार करते आणि काढून टाकते.

बायनरी पॅकेजने सांभाळलेली असेल तर ccam थांबते आणि apt ने अपडेट करण्याच्या पायऱ्या छापते:

```console
$ ccam update
ccam: /usr/bin/ccam was installed by a package, so `ccam update` leaves it alone.
To update the .deb, download ccam_0.5.0_linux_amd64.deb from https://github.com/jhyunwoo/ccam/releases/tag/v0.5.0 and run:
  sudo apt install ./ccam_0.5.0_linux_amd64.deb
Or install a copy in ~/.local/bin with the install script:
  curl -fsSL https://ccam.dev/install.sh | sh
```

Linux सोडून इतर सिस्टम्सवर ccam फक्त इन्स्टॉल स्क्रिप्टची ओळ छापते: Windows वर `irm https://ccam.dev/install.ps1 | iex`. फोल्डरमध्ये लिहिता येत नसेल, तर ccam इन्स्टॉल स्क्रिप्ट पुन्हा चालवायला सुचवते; ती स्क्रिप्ट ccam `~/.local/bin` मध्ये इन्स्टॉल करते.

## सुरक्षितता आणि अपवादात्मक स्थिती

- development build आपली आवृत्ती `dev` अशी सांगतो, आणि त्याच्याशी तुलना करायला कोणतेही रिलीज नसते. म्हणून `ccam update` आणि `ccam update --check` अशा build वर चालत नाहीत. `ccam update --version vX.Y.Z` मात्र त्याच्या जागी रिलीज इन्स्टॉल करते. `go install` ने बनवलेल्या builds साठी [ccam इन्स्टॉल करा](/docs/install#other-ways-to-install) पाहा.
- डाउनलोड अयशस्वी झाले, तुमच्या platform साठीची asset फाइल रिलीजमध्ये नसली, किंवा checksum जुळला नाही, तर इन्स्टॉल केलेली बायनरी आहे तशीच राहते.
- अस्तित्वात नसलेले रिलीज दिल्यास `there is no release <tag>` अशी त्रुटी येते. GitHub ने HTTP 403 किंवा 429 देऊन नकार दिला, तर हे बहुधा rate limit मुळे असल्याचे ccam सांगते आणि थोड्या वेळाने पुन्हा प्रयत्न करायला सांगते.
- `--check` फक्त वाचते. बायनरी पॅकेजने सांभाळलेली आहे का, किंवा तिच्यात लिहिता येते का, हे ते तपासत नाही.
- आधीच्या आवृत्तीवर परत जायचे असेल तर जुना tag देऊन `--version` वापरा.

## संबंधित

- [ccam इन्स्टॉल करा](/docs/install)
- [कमांड संदर्भ](/docs/commands)
- [वारंवार विचारले जाणारे प्रश्न](/docs/faq)
