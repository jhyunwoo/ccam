---
title: "ccam अपडेट करना"
description: "ccam update, SHA-256 जाँच के बाद ccam को GitHub की सबसे नई रिलीज़ से बदल देता है; --check सिर्फ़ बताता है और --version कोई चुना हुआ रिलीज़ टैग इंस्टॉल करता है।"
updated: 2026-11-29
order: 18
translation: machine
sourceHash: "528c176166d9"
---

`ccam update` GitHub से ccam की कोई रिलीज़ डाउनलोड करता है, रिलीज़ की `checksums.txt` से उसकी जाँच करता है और चल रही बाइनरी को एक ही rename में बदल देता है। अगर आपने ccam को इंस्टॉल स्क्रिप्ट से या किसी आर्काइव से इंस्टॉल किया है, तो अपडेट के लिए यही कमांड चलाएँ। [डैशबोर्ड](/features/dashboard) भी हर बार खुलते समय GitHub से सबसे नई रिलीज़ के बारे में पूछता है और उसे `U` से इंस्टॉल करने देता है; आपसे पूछने के बाद वह भी यही क़दम चलाता है। बाक़ी कोई भी कमांड GitHub से संपर्क नहीं करती, इसलिए इंटरनेट के बिना भी वे बिल्कुल वैसे ही काम करती हैं।

## इस्तेमाल कैसे करें

### सबसे नई रिलीज़ इंस्टॉल करना

```sh
ccam update
```

`ccam update` GitHub से पता करता है कि सबसे नई रिलीज़ कौन-सी है, फिर उसे डाउनलोड करता है, जाँचता है और ccam को बदल देता है:

```console
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.4.0 → 0.5.0 (/home/you/.local/bin/ccam)
```

अगर कोई नई रिलीज़ नहीं है, तो ccam `ccam 0.4.0 is up to date.` प्रिंट करता है और कुछ नहीं बदलता।

### नई रिलीज़ की जाँच करना

```sh
ccam update --check
```

`--check` केवल इतना बताता है कि कोई नई रिलीज़ है या नहीं, और कुछ भी डाउनलोड नहीं करता:

```console
$ ccam update --check
ccam 0.5.0 is available (you have 0.4.0). Run `ccam update`.
```

### कोई ख़ास रिलीज़ इंस्टॉल करना

```sh
ccam update --version v0.3.0
```

`--version` वही रिलीज़ इंस्टॉल करता है जिसका आप नाम देते हैं, चाहे वह आपके मौजूदा वर्ज़न से नई हो या पुरानी। इसलिए पिछले वर्ज़न पर लौटने का तरीक़ा भी यही है। टैग `vMAJOR.MINOR.PATCH` जैसा होना चाहिए; उसके बाद चाहें तो pre-release या build suffix भी हो सकता है, और शुरू का `v` छोड़ा जा सकता है। कुछ और देने पर कमांड इस तरह की त्रुटि के साथ विफल होती है: `--version takes a release tag such as v0.3.0, not "1.2"`। अगर आप वही वर्ज़न दें जो पहले से इंस्टॉल है, तो ccam `ccam 0.4.0 is already installed.` प्रिंट करता है। `--check` और `--version` एक साथ नहीं दिए जा सकते।

### अपडेट पहले से देखना

```sh
ccam --dry-run update
```

`--dry-run` के साथ ccam सबसे नया टैग पता करता है (जब तक `--version` कोई टैग न दे) और बाइनरी की वही जाँचें करता है। फिर कुछ भी डाउनलोड किए बिना बताता है कि वह क्या डाउनलोड करेगा, किस फ़ाइल से उसकी जाँच करेगा और किसे बदलेगा:

```console
$ ccam --dry-run update
Would update ccam 0.4.0 → 0.5.0:
  download  https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
  verify    with https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/checksums.txt
  replace   /home/you/.local/bin/ccam
```

## यह कैसे काम करता है

इंस्टॉल की गई बाइनरी को छूने से पहले ccam डाउनलोड की जाँच करता है, और बाइनरी को एक ही rename में बदलता है। Claude Code शुरू करते समय इस कोड का कोई हिस्सा नहीं चलता।

1. ccam चल रही बाइनरी ढूँढता है और symbolic links सुलझाकर उसका असली पाथ निकालता है। ccam उसी असली पाथ वाली फ़ाइल को बदलता है।
2. `--version` न दिया हो, तो ccam `<releases>/latest` पर request भेजता है, लेकिन redirect पर आगे नहीं जाता, और `Location` header (`…/tag/v0.5.0`) से टैग पढ़ लेता है। यह तरीक़ा GitHub API की जगह releases पेज इस्तेमाल करता है, इसलिए API की 60 requests प्रति घंटे वाली सीमा यहाँ लागू नहीं होती। टैग की यह खोज ज़्यादा से ज़्यादा 10 सेकंड चलती है।
3. ccam टैग को एक सख़्त pattern से जाँचता है। टैग डाउनलोड के URLs में भी जाता है और प्रिंट होने वाली shell कमांड में भी, इसलिए `/`, `%`, spaces या shell के ख़ास अक्षरों वाला कोई टैग आगे नहीं जा पाता। फिर ccam टैग की तुलना चल रहे वर्ज़न से करता है; इस तुलना में pre-release को उसकी रिलीज़ से पुराना माना जाता है।
4. ccam तय करता है कि वह बाइनरी को बदल भी सकता है या नहीं (नीचे देखें)।
5. ccam `ccam_<os>_<arch>.tar.gz` (Windows पर `ccam_windows_<arch>.zip`) और `checksums.txt` को एक साथ डाउनलोड करता है, और दोनों के लिए मिलाकर 2 मिनट का समय होता है। हर डाउनलोड ज़्यादा से ज़्यादा 256 MB का हो सकता है।
6. आगे कुछ भी होने से पहले आर्काइव का SHA-256 `checksums.txt` में उसकी लाइन से मेल खाना चाहिए। लाइन न मिले या checksum अलग निकले, तो अपडेट `nothing was changed` के साथ रुक जाता है।
7. ccam आर्काइव पढ़ता है और उसमें `ccam` नाम की पहली साधारण फ़ाइल लेता है (Windows की zip से `ccam.exe`)। फ़ोल्डर, लिंक और बाक़ी एंट्री को वह अनदेखा करता है, और बाइनरी भी ज़्यादा से ज़्यादा 256 MB की हो सकती है।
8. ccam नई बाइनरी को पुरानी के बगल में एक अस्थायी फ़ाइल `.ccam.tmp*` में लिखता है। इस फ़ाइल को पुरानी फ़ाइल के permission bits मिलते हैं, फिर वह डिस्क पर flush होती है और rename होकर पुरानी फ़ाइल की जगह ले लेती है।

mirror या टेस्ट के लिए आप environment variable `CCAM_RELEASES_URL` से `https://github.com/jhyunwoo/ccam/releases` की जगह कोई दूसरा पता दे सकते हैं। उसकी बनावट भी वैसी ही होनी चाहिए: `<url>/latest` से `<url>/tag/<tag>` पर redirect हो, और रिलीज़ की फ़ाइलें `<url>/download/<tag>/<asset>` पर मिलें।

टैग की खोज से लेकर rename तक की पूरी प्रक्रिया:

<!-- motion:update-pipeline -->

आर्काइव और `checksums.txt` समानांतर डाउनलोड होते हैं, और checksum मेल खाने तक ccam कुछ नहीं लिखता। rename atomic है, इसलिए crash हो या डिस्क भर जाए, तो या तो पुरानी बाइनरी बचती है या नई, आधी-अधूरी कभी नहीं। `~/.local/bin/ccwork` जैसी शॉर्टकट कमांड ccam बाइनरी के symlinks हैं, इसलिए उनमें कुछ बदले बिना वे नया वर्ज़न चलाने लगती हैं।

Windows पर चल रहे प्रोग्राम की फ़ाइल न बदली जा सकती है, न मिटाई जा सकती है; उसका केवल नाम बदला जा सकता है। इसलिए ccam नई बाइनरी `ccam.exe.new` में लिखता है, चल रही `ccam.exe` का नाम बदलकर `ccam.exe.old` करता है, और फिर नई फ़ाइल का नाम `ccam.exe` कर देता है। आख़िरी क़दम विफल हो, तो ccam पुरानी बाइनरी का नाम वापस पहले जैसा कर देता है। अगला अपडेट वे `ccam.exe.old` फ़ाइलें मिटा देता है जिन्हें वह मिटा सकता है। अगर किसी पुरानी `ccam.exe.old` से कोई session अब भी चल रहा हो, तो चल रही बाइनरी को इसकी जगह `ccam.exe.old-<time>` नाम मिलता है। जो शॉर्टकट symbolic link नहीं, बल्कि hard link हैं ([शॉर्टकट कमांड](/features/shortcuts)), उन्हें ccam इसके तुरंत बाद नया कर देता है, ताकि वे भी नया वर्ज़न चलाएँ। इसमें ccam के बनाए वे सभी hard links आते हैं जो ccam के किसी भी पुराने वर्ज़न के हैं, केवल अभी बदली गई बाइनरी के नहीं।

### पैकेज मैनेजर से हुए इंस्टॉल

`.deb` से इंस्टॉल हुई ccam की कॉपी apt के ज़िम्मे होती है। apt को बताए बिना उसे बदल दिया जाए, तो apt का पैकेज डेटाबेस उस फ़ाइल से मेल नहीं खाएगा। इसलिए डाउनलोड से पहले ccam जाँचता है कि बाइनरी किसकी है:

<!-- motion:update-managed -->

1. `/usr/bin`, `/bin`, `/usr/sbin` या `/sbin` में रखी बाइनरी को ccam पैकेज मैनेजर से इंस्टॉल हुई मानता है।
2. किसी और जगह पर, अगर `dpkg` इंस्टॉल है और `dpkg -S <path>` सफल होता है, तो ccam उस बाइनरी को भी पैकेज मैनेजर से इंस्टॉल हुई मानता है।
3. वरना ccam बाइनरी के बगल में एक अस्थायी `.ccam-update-*` फ़ाइल बनाकर हटा देता है, ताकि पक्का हो जाए कि वह वहाँ लिख सकता है।

अगर बाइनरी पैकेज मैनेजर से इंस्टॉल हुई है, तो ccam रुक जाता है और apt से अपडेट करने के क़दम प्रिंट करता है:

```console
$ ccam update
ccam: /usr/bin/ccam was installed by a package, so `ccam update` leaves it alone.
To update the .deb, download ccam_0.5.0_linux_amd64.deb from https://github.com/jhyunwoo/ccam/releases/tag/v0.5.0 and run:
  sudo apt install ./ccam_0.5.0_linux_amd64.deb
Or install a copy in ~/.local/bin with the install script:
  curl -fsSL https://ccam.dev/install.sh | sh
```

Linux के अलावा दूसरे सिस्टम पर केवल इंस्टॉल स्क्रिप्ट वाली लाइन प्रिंट होती है; Windows पर यह `irm https://ccam.dev/install.ps1 | iex` है। अगर फ़ोल्डर में लिखने की अनुमति न हो, तो ccam इंस्टॉल स्क्रिप्ट दोबारा चलाने का सुझाव देता है, जो ccam को `~/.local/bin` में इंस्टॉल करती है।

## सुरक्षा और विशेष स्थितियाँ

- development build अपना वर्ज़न `dev` बताता है और उसके पास तुलना के लिए कोई रिलीज़ नहीं होती, इसलिए ऐसे build पर `ccam update` और `ccam update --check` नहीं चलते। `ccam update --version vX.Y.Z` उसके ऊपर कोई रिलीज़ इंस्टॉल कर देता है। `go install` से बने builds के लिए [ccam इंस्टॉल करें](/docs/install#other-ways-to-install) देखें।
- डाउनलोड विफल हो, आपके प्लेटफ़ॉर्म की फ़ाइल रिलीज़ में न हो, या checksum मेल न खाए, तो इंस्टॉल की गई बाइनरी जैसी थी वैसी ही रहती है।
- जो रिलीज़ मौजूद नहीं है, उसके लिए कमांड `there is no release <tag>` कहकर विफल हो जाती है। अगर GitHub HTTP 403 या 429 के साथ मना कर दे, तो ccam बताता है कि शायद यह rate limit है, और कुछ देर बाद फिर कोशिश करने को कहता है।
- `--check` केवल पढ़ता है। वह यह नहीं जाँचता कि बाइनरी पैकेज मैनेजर से इंस्टॉल हुई है या उसमें लिखा जा सकता है।
- पिछले वर्ज़न पर लौटना हो, तो `--version` के साथ पुराना टैग दें।

## संबंधित

- [ccam इंस्टॉल करें](/docs/install)
- [कमांड संदर्भ](/docs/commands)
- [अक्सर पूछे जाने वाले प्रश्न](/docs/faq)
