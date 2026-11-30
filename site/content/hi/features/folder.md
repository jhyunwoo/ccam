---
title: "फ़ोल्डर के हिसाब से अकाउंट"
description: "ccam folder किसी फ़ोल्डर और उसके सबफ़ोल्डरों का एक अकाउंट तय करता है, जो बिना अकाउंट नाम के Claude Code शुरू करने पर चलता है, जैसे कंपनी के कोड के लिए work।"
updated: 2026-11-29
order: 9
translation: machine
sourceHash: "c3c62f05b28d"
---

`ccam folder` किसी फ़ोल्डर के लिए अकाउंट तय करता है, जैसे कंपनी के कोड के लिए `work`: `ccam folder work ~/code/company` चलाने के बाद `~/code/company` या उसके किसी सबफ़ोल्डर में बिना अकाउंट नाम वाला हर लॉन्च Claude Code को `work` से शुरू करता है। उस फ़ोल्डर के बाहर पहले की तरह डिफ़ॉल्ट अकाउंट शुरू होता है। अगर आप अकाउंट का नाम देते हैं, `ccam personal` से या `ccpersonal` जैसे शॉर्टकट से, तो हमेशा वही अकाउंट शुरू होता है।

## इस्तेमाल कैसे करें

### फ़ोल्डर का अकाउंट तय करना

```sh
ccam folder work ~/code/company
ccam folder personal
```

`ccam folder work ~/code/company` से `~/code/company` और उसके नीचे के हर फ़ोल्डर का अकाउंट `work` हो जाता है। अकाउंट नाम या नंबर से दें, और फ़ोल्डर relative या absolute पाथ के रूप में। फ़ोल्डर न दें, जैसा दूसरी लाइन में है, तो ccam मौजूदा फ़ोल्डर लेता है। ccam फ़ोल्डर को उसके symbolic links सुलझाकर सेव करता है, और उसी फ़ोल्डर के लिए दोबारा अकाउंट तय करने पर पुराना अकाउंट बदल जाता है। `--dry-run` के साथ ccam बदलाव प्रिंट करता है, लेकिन सेव नहीं करता।

```console
$ ccam folder work ~/code/company
✓ /home/me/code/company → work
  ccam without an account name starts work here and in every folder below.
```

### फ़ोल्डर देखना

```sh
ccam folder
```

बिना आर्ग्युमेंट के `ccam folder` पहले उन फ़ोल्डरों की सूची दिखाता है जिनका अकाउंट तय है, फिर यह कि मौजूदा फ़ोल्डर में लॉन्च कौन-सा अकाउंट इस्तेमाल करेगा, और क्यों:

```console
$ cd ~/code/company/api && ccam folder
/home/me/code/company → work

Here (/home/me/code/company/api): work, set for /home/me/code/company
```

### फ़ोल्डर का अकाउंट हटाना

```sh
ccam folder --remove ~/code/company
```

`--remove` ठीक उसी फ़ोल्डर की एंट्री मिटाता है, या फ़ोल्डर न देने पर मौजूदा फ़ोल्डर की। जो सबफ़ोल्डर अपना अकाउंट केवल ऊपर के किसी फ़ोल्डर से पाता है, उसमें ccam उस ऊपर वाले फ़ोल्डर का नाम बताता है और कुछ नहीं हटाता।

### फ़ोल्डर में Claude Code शुरू करना

```sh
cd ~/code/company/api && ccam -p "summarise the open issues"
```

`~/code/company` के अंदर यह कमांड `work` अकाउंट से चलती है। ये लॉन्च फ़ोल्डर का अकाउंट इस्तेमाल करते हैं:

- `ccam -p "…"` और ऐसा हर लॉन्च जिसका पहला आर्ग्युमेंट Claude Code का कोई विकल्प हो
- बिना नाम के `ccam run`, और `ccam --dry-run`
- `ccam --fallback -p "…"` की पहली कोशिश
- डैशबोर्ड, यानी अकेला `ccam`, जो फ़ोल्डर के अकाउंट पर cursor रखकर खुलता है, तब भी जब आप symbolic link के रास्ते उस फ़ोल्डर तक पहुँचे हों

## यह कैसे काम करता है

हर फ़ोल्डर `~/.config/ccam/config.toml` में एक `[[folder]]` एंट्री है। यह वही फ़ाइल है जिसे हर लॉन्च वैसे भी पढ़ता है:

```toml
[[folder]]
path = '/home/me/code/company'
account = 'work'
```

1. `ccam folder` फ़ोल्डर को absolute पाथ में बदलता है, उसके symbolic links सुलझाता है और उसे सेव करता है। उसी फ़ोल्डर के लिए दोबारा अकाउंट तय करने पर पुराना अकाउंट बदल जाता है।
2. बिना नाम का लॉन्च फ़ोल्डर की एंट्री देखता है। कोई एंट्री न हो, तो वह सीधे डिफ़ॉल्ट अकाउंट ले लेता है।
3. वरना वह working directory की तुलना हर `path` से string के रूप में करता है। मेल तभी होता है जब working directory वही फ़ोल्डर हो या उसके नीचे का कोई फ़ोल्डर; ऐसा फ़ोल्डर कभी नहीं जिसका नाम बस उन्हीं अक्षरों से शुरू होता हो (`/code/company` में `/code/companyx` नहीं आता)। सबसे गहरी एंट्री की चलती है, इसलिए `~/code` का अकाउंट `personal` हो सकता है और `~/code/company` का `work`।
4. working directory जैसी है वैसी किसी एंट्री से मेल न खाए, तभी ccam उसके symbolic links सुलझाकर दोबारा तुलना करता है।
5. Windows और macOS पर तुलना बड़े-छोटे अक्षरों का फ़र्क नहीं करती, क्योंकि उनके file systems भी आम तौर पर यह फ़र्क नहीं करते।

ccam `config.toml` के अलावा कोई फ़ाइल नहीं पढ़ता, इसलिए किसी फ़ोल्डर के अंदर लॉन्च में मापने लायक कोई अतिरिक्त समय नहीं लगता (`hyperfine` से 300 बार मापने पर, एंट्री हों या न हों, 4.0 ms)।

## सुरक्षा और विशेष स्थितियाँ

- `ccam rename` फ़ोल्डर की एंट्री को नए नाम पर ले आता है, और `ccam remove` हटाए गए अकाउंट की एंट्री मिटा देता है।
- अगर किसी एंट्री का अकाउंट अब मौजूद नहीं है, तो उस फ़ोल्डर में बिना नाम वाला लॉन्च रुक जाता है: `<folder> is set to account "<name>", which does not exist. Change it with ccam folder`। `ccam doctor` ऐसी एंट्री की रिपोर्ट करता है, और उन एंट्री की भी जिनका फ़ोल्डर अब नहीं रहा।
- `ccam next` बारी या उपयोग के आधार पर चुनता है और फ़ोल्डरों को नहीं देखता।

## संबंधित

- [अकाउंट स्विच करना](/features/launch)
- [शॉर्टकट कमांड](/features/shortcuts)
- [अकाउंट जोड़ना](/features/accounts)
- [कमांड संदर्भ](/docs/commands)
