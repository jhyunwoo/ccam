---
title: "फोल्डरनुसार खाती"
description: "ccam folder मुळे, खात्याचे नाव न देता Claude Code सुरू केल्यास एखादा फोल्डर आणि त्याखालचे सगळे फोल्डर एकच खाते वापरतात, उदा. कंपनीच्या कोडसाठी work."
updated: 2026-11-29
order: 9
translation: machine
sourceHash: "c3c62f05b28d"
---

`ccam folder` एखाद्या फोल्डरसाठी खाते ठरवते, उदा. तुमच्या कंपनीच्या कोडसाठी `work`. `ccam folder work ~/code/company` चालवल्यानंतर `~/code/company` मध्ये किंवा त्याच्या सबफोल्डर्समध्ये खात्याचे नाव न देता Claude Code सुरू केल्यास ते `work` खात्याने सुरू होते. त्या फोल्डरबाहेर आधीसारखेच डीफॉल्ट खाते सुरू होते. `ccam personal` ने किंवा `ccpersonal` सारख्या शॉर्टकटने खात्याचे नाव दिल्यास नेहमी तेच खाते सुरू होते.

## वापर

### फोल्डरचे खाते ठरवणे

```sh
ccam folder work ~/code/company
ccam folder personal
```

`ccam folder work ~/code/company` हे `~/code/company` आणि त्याखालच्या प्रत्येक फोल्डरसाठी `work` खाते ठरवते. खाते नावाने किंवा क्रमांकाने द्या, आणि फोल्डर relative किंवा absolute पाथने. दुसऱ्या ओळीप्रमाणे फोल्डर न दिल्यास ccam सध्याचा फोल्डर वापरते. ccam फोल्डरचा पाथ symbolic links सोडवून सेव्ह करते, आणि तोच फोल्डर पुन्हा सेट केल्यास त्याचे खाते बदलते. `--dry-run` दिल्यास ccam बदल सेव्ह न करता फक्त छापते.

```console
$ ccam folder work ~/code/company
✓ /home/me/code/company → work
  ccam without an account name starts work here and in every folder below.
```

### फोल्डर पाहणे

```sh
ccam folder
```

आर्ग्युमेंट न देता `ccam folder` चालवल्यास खाते ठरवलेल्या फोल्डरची यादी दिसते. त्यानंतर सध्याच्या फोल्डरमध्ये Claude Code सुरू केल्यास कोणते खाते वापरले जाईल, आणि का, तेही दिसते:

```console
$ cd ~/code/company/api && ccam folder
/home/me/code/company → work

Here (/home/me/code/company/api): work, set for /home/me/code/company
```

### फोल्डरचे खाते काढणे

```sh
ccam folder --remove ~/code/company
```

`--remove` नेमक्या त्याच फोल्डरची नोंद हटवते; फोल्डर न दिल्यास सध्याच्या फोल्डरची. खाते फक्त वरच्या फोल्डरकडून मिळालेल्या सबफोल्डरमध्ये हे चालवल्यास ccam त्या वरच्या फोल्डरचे नाव सांगते आणि काहीही काढत नाही.

### फोल्डरमध्ये Claude Code सुरू करणे

```sh
cd ~/code/company/api && ccam -p "summarise the open issues"
```

`~/code/company` च्या आत ही कमांड `work` खात्याने चालते. खालील प्रकारे सुरू केल्यास ccam फोल्डरचे खाते वापरते:

- `ccam -p "…"` आणि पहिला आर्ग्युमेंट Claude Code चा पर्याय असलेली इतर कोणतीही कमांड
- नाव न देता `ccam run`, आणि `ccam --dry-run`
- `ccam --fallback -p "…"` चा पहिला प्रयत्न
- डॅशबोर्ड, म्हणजे नुसते `ccam`: तुम्ही symbolic link मधून त्या फोल्डरमध्ये आला असाल तरीही तो फोल्डरच्या खात्यावर cursor ठेवून उघडतो

## हे कसे काम करते

प्रत्येक फोल्डर म्हणजे `~/.config/ccam/config.toml` मधील एक `[[folder]]` नोंद. Claude Code सुरू करताना ccam ही फाइल तशीही वाचतेच:

```toml
[[folder]]
path = '/home/me/code/company'
account = 'work'
```

1. `ccam folder` फोल्डरचे symbolic links सोडवून absolute पाथ काढते आणि तो सेव्ह करते. तोच फोल्डर पुन्हा सेट केल्यास त्याचे खाते बदलते.
2. नाव न देता Claude Code सुरू करताना ccam फोल्डरच्या नोंदी पाहते. एकही नोंद नसेल तर ते लगेच डीफॉल्ट खाते घेते.
3. नाहीतर ते working directory प्रत्येक `path` शी string म्हणून जुळवते. तोच फोल्डर किंवा त्याखालचा फोल्डर जुळतो, पण फक्त त्याच अक्षरांनी सुरू होणारा फोल्डर कधीच जुळत नाही (`/code/company` मध्ये `/code/companyx` येत नाही). सर्वात खोल असलेली नोंद ग्राह्य धरली जाते, त्यामुळे `~/code` साठी `personal` आणि `~/code/company` साठी `work` असे ठरवता येते.
4. working directory जशी आहे तशी कशाशीच जुळली नाही, तरच ccam तिचे symbolic links सोडवते आणि पुन्हा तुलना करते.
5. Windows आणि macOS वर ही तुलना लहान-मोठ्या अक्षरांतला फरक पाहत नाही, कारण त्यांच्या file systems सहसा तसेच वागतात.

ccam `config.toml` शिवाय दुसरी कोणतीही फाइल वाचत नाही, त्यामुळे फोल्डरच्या आत Claude Code सुरू केल्याने मोजता येईल इतका जादा वेळ लागत नाही (नोंदी असोत वा नसोत 4.0 ms, `hyperfine`, 300 वेळा चालवून).

## सुरक्षितता आणि अपवादात्मक स्थिती

- `ccam rename` फोल्डरच्या नोंदी नव्या नावावर नेते, आणि `ccam remove` काढलेल्या खात्याच्या नोंदी हटवते.
- नोंदीतील खाते आता अस्तित्वात नसेल, तर त्या फोल्डरमध्ये नाव न देता Claude Code सुरू होत नाही: `<folder> is set to account "<name>", which does not exist. Change it with ccam folder`. अशा नोंदी, आणि ज्यांचा फोल्डरच आता नाही अशा नोंदी, `ccam doctor` दाखवते.
- `ccam next` आळीपाळीने किंवा वापरानुसार निवडते, आणि फोल्डरकडे पाहत नाही.

## संबंधित

- [खाते बदलणे](/features/launch)
- [शॉर्टकट कमांड](/features/shortcuts)
- [खाती जोडणे](/features/accounts)
- [कमांड संदर्भ](/docs/commands)
