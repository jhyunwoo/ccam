---
title: "ccam सोबत herdr वापरणे"
description: "प्रत्येक herdr pane कोणत्या ccam खात्याने चालतो ते पाहा, आणि ccam-herdr plugin ने herdr पुन्हा सुरू झाल्यावर pane चे संभाषण त्याच खात्याने पुन्हा उघडा."
updated: 2026-12-14
order: 5
translation: machine
sourceHash: "981c7e79e4f9"
---

[herdr](https://github.com/ogulcancelik/herdr) हा कोडिंग agents साठी टर्मिनल multiplexer आहे. तुम्ही अनेक herdr pane मध्ये Claude Code चालवत असाल, प्रत्येक वेगळ्या ccam खात्याने, तर मदतीशिवाय दोन गोष्टी बिघडतात. sidebar प्रत्येक pane `claude` असा दाखवतो, त्यामुळे कोणता pane कोणते खाते वापरतो ते कळत नाही. आणि herdr चे Claude Code integration इन्स्टॉल केलेले असताना herdr पुन्हा सुरू होते तेव्हा ते प्रत्येक pane साध्या `claude --resume <id>` कमांडने उघडते. ती कमांड खात्याच्या फोल्डरऐवजी `~/.claude` वापरते, त्यामुळे संभाषण सापडत नाही किंवा चुकीच्या खात्याने उघडते.

`ccam-herdr` plugin या दोन्ही अडचणी दूर करते. ते herdr ला सांगते की प्रत्येक pane कोणत्या खात्याने चालतो (sidebar मध्ये `claude · work` दिसते) आणि ते संभाषण त्या खात्याने पुन्हा उघडणारी कमांड कोणती.

## ते सेट अप करा

तुम्हाला herdr 0.9.2 किंवा नंतरचे हवे, जे प्रोग्रामने पाठवलेली परत आणण्याची कमांड स्वीकारते, आणि `ccam hook herdr` असलेली ccam रिलीज हवी (0.20.0 किंवा नंतरची आवृत्ती). ccam ची नवीनतम आवृत्ती मिळवण्यासाठी `ccam update` चालवा, मग Claude Code मध्ये plugin इन्स्टॉल करा:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

plugin `SessionStart` आणि `Stop` साठी hooks जोडते, जे `ccam hook herdr` चालवतात, त्यामुळे Claude Code ला दिसणाऱ्या `PATH` मध्ये `ccam` असणे आवश्यक आहे. ते एकदाच इन्स्टॉल करा: जी खाती गटामार्फत एक्स्टेंशन्स शेअर करतात, जसे `default` गट करतो, ती सर्व ते लोड करतात, आणि कोणती खाती तसे करतात ते `ccam ext` दाखवते ([Claude Code plugin](/docs/install#claude-code-plugin)). इतर काहीही बदलत नाही: ते चालू करण्यासाठी कोणतीही सेटिंग नाही, आणि herdr च्या pane मध्ये नसलेल्या सत्रावर काहीही परिणाम होत नाही.

## pane मध्ये सत्रे सुरू करणे

ccam नेहमीप्रमाणे herdr च्या pane मध्ये चालवा:

```sh
ccam work
ccam side --model opus
ccam "$(ccam pick)"
```

`ccam work` हे `work` खाते सुरू करते. `ccam "$(ccam pick)"` सर्वात जास्त जागा असलेले खाते सुरू करते, त्यामुळे एकामागून एक उघडलेले pane तुमच्या खात्यांमध्ये वाटले जातात ([स्क्रिप्टसाठी खाते निवडणे](/features/pick)). काही सेकंदांत herdr च्या sidebar मधील pane चे नाव `claude` वरून `claude · work` होते, म्हणजे ccam टर्मिनलच्या शीर्षकात लिहिते तोच मजकूर. Claude Code बाहेर पडले की herdr ते नाव काढून टाकते.

## परत आणल्यावर काय परत येते

Claude चे उत्तर पूर्ण झाल्यानंतर herdr ला pane पुन्हा कसा उघडायचा ते माहीत असते. herdr पुन्हा सुरू केल्यावर ते pane च्या फोल्डरमध्ये, म्हणजे ज्या फोल्डरचे ते संभाषण आहे त्यात, ही कमांड चालवते:

```console
ccam run work --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

संभाषण `work` खात्याने उघडते, आणि सत्र होते तसेच परत येते:

- **Permission mode आणि effort.** उत्तर पूर्ण झाले तेव्हा सत्र ज्या mode मध्ये होते तो, तुम्ही Shift+Tab ने बदललेला mode धरून, आणि त्याचा effort level. `default` सुद्धा लिहिले जाते, म्हणजे खात्याची `permissions.defaultMode` सेटिंग परत आणलेल्या सत्राला दुसरा mode देत नाही.
- **सुरू करतानाचे flags जे `--resume` परत आणत नाही.** सत्र सुरू करताना तुम्ही दिलेले flags, जसे `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` आणि tool व system prompt चे flags. prompt, `--worktree` आणि संभाषण निवडणारे flags वगळले जातात. शेअर केलेल्या MCP सर्व्हरसाठी कमांडमध्ये कोणताही flag लागत नाही, कारण `ccam run` ते पुन्हा जोडते.
- **Bypass mode फक्त सत्र त्यात जाऊ शकत असेल तरच.** सत्र `bypassPermissions` mode मध्ये (`--dangerously-skip-permissions` किंवा `--permission-mode bypassPermissions`) किंवा `--allow-dangerously-skip-permissions` सह सुरू झाले असेल तर तो परत येतो. हे नसताना सुरू झालेले सत्र संभाषणाची फाइल काहीही म्हणत असली तरी bypass शिवाय परत आणले जाते. ccam हे Claude Code process च्या स्वतःच्या सुरू करतानाच्या flags मधून वाचते, hook च्या input मधून, त्याच्या environment variables मधून किंवा संभाषणाच्या फाइलमधून नाही, कारण सत्रात चालणारी एखादी कमांड ते खोटे बनवू किंवा बदलू शकते.
- **Windows वर कमी परत येते.** तिथे ccam दुसऱ्या process चे सुरू करतानाचे flags वाचू शकत नाही, त्यामुळे कमांडमध्ये permission mode आणि effort असतात, पण सुरू करतानाचे कोणतेही flag नसतात आणि bypass कधीच नसतो.

ccam ही कमांड दुसऱ्या खात्यावर जाण्यासाठी (`relay`, `auto_switch`) बनवते तशीच बनवते, त्यामुळे परत आणणे आणि खाते बदलणे सारख्याच flags ना सारखेच वागवतात. एखादा flag परत आणण्याच्या कमांडसाठी herdr च्या मर्यादा मोडत असेल (system prompt मधील `'`, किंवा 64 पेक्षा जास्त आर्ग्युमेंट्स), तर कमांडमध्ये फक्त mode आणि effort राहतात.

## मर्यादा

- **पहिले उत्तर पूर्ण होण्यापूर्वी.** Claude Code संभाषणाची फाइल तुमच्या पहिल्या prompt नंतर लिहिते, आणि जे संभाषण अस्तित्वातच नाही ते पुन्हा सुरू करता येत नाही. त्याआधी herdr पुन्हा सुरू झाले तर pane परत येत नाही. sidebar मधील नाव मात्र आधीच तिथे असते.
- **`/clear` नंतर लगेच.** नव्या सत्राची संभाषण फाइल अजून नसते, त्यामुळे पुढचे उत्तर पूर्ण होईपर्यंत herdr `/clear` आधीच्या संभाषणाची कमांड ठेवते. मधल्या काळात पुन्हा सुरू केले तर जुने संभाषण उघडते.
- **जिथे Claude Code आधी बाहेर पडले आहे असा pane.** अशा pane मध्ये नवे सत्र सुरू होताना पाठवलेले नाव herdr टाकून देऊ शकते. पहिले उत्तर पूर्ण झाल्यावर नाव दिसते.
- **`--resume` किंवा `--continue` ने उघडलेले सत्र.** ccam कमांड सुरुवातीला पाठवते, पण herdr ला अजून Claude Code दिसले नसेल आणि ते ती नाकारेल. पहिल्या उत्तराच्या शेवटी ती पुन्हा पाठवली जाते. त्याआधी पुन्हा सुरू केले तर pane परत येत नाही.
- **`claude -w` सत्रे.** Claude Code संभाषण worktree खाली साठवते, आणि herdr परत आणण्याची कमांड pane च्या फोल्डरमध्ये चालवते, त्यामुळे `--resume` ला ते कदाचित सापडणार नाही. `--worktree` flag पुढे नेला जात नाही.
- **जुने herdr.** 0.9.2 आधी herdr परत आणण्याच्या कमांडकडे दुर्लक्ष करते.

हे herdr 0.9.5 च्या दस्तऐवजीकरणावर आणि source वर आधारित आहे. herdr अहवाल कसे स्वीकारते ते बदलू शकते.

## Claude Code साठी herdr चे integration

ccam सोबत `herdr integration install claude` ची गरज नाही, आणि ते न ठेवणेच चांगले. दोन्ही pane पुन्हा उघडतील, आधी ccam ची कमांड. पण ज्या pane चा अहवाल ccam ने अजून दिलेला नाही, जसे पहिले उत्तर पूर्ण होण्याची वाट पाहणारा pane, तो herdr च्या स्वतःच्या `claude --resume` वर येईल, जे `~/.claude` खाली उघडते, कदाचित चुकीच्या खात्याने.

`herdr agent start --kind claude` pane च्या शेलमध्ये `claude` टाइप करते, त्यामुळे ते ccam मधून जात नाही: त्या pane ला ccam कडून खाते, sidebar मधील नाव किंवा परत आणण्याची कमांड काहीच मिळत नाही. त्याऐवजी एक pane उघडा आणि त्याच्या शेलमध्ये `ccam <name>` चालवा. एखाद्या pane मध्ये काम दुसऱ्या खात्याला द्यायचे असेल, तर `ccam agent --pane` वापरा ([खाली](#agents-on-other-accounts-in-a-pane)).

## pane मध्ये इतर खात्यांवरील agents

herdr च्या pane मधील Claude Code सत्रातून `ccam agent --pane "<task>"` ते काम तुमच्या pane शेजारच्या नव्या pane मध्ये interactive Claude Code म्हणून चालवते, तुमच्या एखाद्या खात्याने, सत्राचे स्वतःचे खातेही त्यात धरून. sidebar त्या pane ला `claude · <account> · agent` असे नाव देतो, agent च्या permission prompts ना तुम्ही pane मध्ये उत्तर देता, आणि तो तुमची वाट पाहत असेल तेव्हा herdr सूचना दाखवते. यासाठी फक्त herdr आणि ccam लागतात, `ccam-herdr` plugin नाही. ccam या pane साठी herdr ला परत आणण्याची कमांड देत नाही: herdr पुन्हा सुरू झाल्यानंतर `ccam agent --pane --resume <id>` संभाषण पुढे चालू ठेवते. ते कसे काम करते ते [herdr मध्ये](/features/agent#in-herdr) सांगितले आहे.

## ccam काय करते

`ccam hook herdr` सत्र सुरू होताना आणि प्रत्येक उत्तराच्या शेवटी चालते:

1. ते herdr च्या pane मध्ये चालते आहे का ते तपासते (`HERDR_ENV=1`, `HERDR_PANE_ID` आणि `HERDR_BIN_PATH` सेट आहेत). herdr च्या बाहेर ते काहीही वाचण्याआधी थांबते.
2. ज्या सत्रासमोर कोणी बसलेले नाही (`claude -p`, पार्श्वभूमीतील सत्रे), `ccam agent` चे workers (`ccam agent --pane` आपल्या pane चे sidebar मधील नाव स्वतःच ठरवते), subagent चे उत्तर, आणि ccam ने सुरू न केलेले सत्र यांच्यासाठी ते थांबते.
3. ते pane चे नाव herdr ला कळवते: `herdr pane report-metadata … --display-agent "claude · work"`.
4. संभाषणाची फाइल असेल आणि ती खात्याची असेल, तर ते सत्राचा mode, त्याचा effort आणि Claude Code process चे सुरू करतानाचे flags यांवरून परत आणण्याची कमांड बनवते, आणि ती herdr ला कळवते: `herdr pane report-agent-session … -- ccam run work --resume <id> …`.

ते herdr शी फक्त `herdr` प्रोग्रामद्वारे बोलते, प्रत्येक कॉलला 2 सेकंद देते, कोणतीही त्रुटी दुर्लक्षित करते, आणि कधीही काहीही छापत नाही, त्यामुळे herdr नसणे किंवा हळू असणे कधीही hook ची त्रुटी म्हणून दिसत नाही. ते फक्त नाव आणि परत आणण्याची कमांड ठरवते. agent ची स्थिती म्हणून herdr जे दाखवते (working, idle, blocked) ते अजूनही herdr चेच आहे, स्क्रीनवरून ठरवलेले. herdr ला Claude Code बाहेर पडल्याचे दिसले की ते दोन्ही काढून टाकते. herdr तोच अहवाल पुन्हा काहीही न बदलता स्वीकारते, त्यामुळे प्रत्येक उत्तराला तो पुन्हा पाठवणे निरुपद्रवी आहे आणि नाकारलेल्या अहवालाला दुसरी संधी अशीच मिळते.

## अडचणी आणि उपाय

### प्रत्येक सत्र सुरू होताना आणि प्रत्येक उत्तराच्या शेवटी hook ची त्रुटी येते

plugin तुमच्या ccam पेक्षा नवे आहे, जे `ccam hook herdr` अजून ओळखत नाही (`ccam hook --help` तुमच्या ccam मध्ये कोणते hooks आहेत ते दाखवते). `ccam update` चालवा.

### sidebar मध्ये अजूनही `claude` दिसते

pane मध्ये `echo $HERDR_ENV` `1` छापते का, सत्र `ccam <name>` ने सुरू केले का (साधे `claude` ccam चे नसते), आणि खाते plugin लोड करते का ते तपासा: `ccam ext` ते दाखवते. जिथे Claude Code आधी बाहेर पडले आहे अशा pane मध्ये पहिले उत्तर पूर्ण झाल्यावर नाव येते ([मर्यादा](#limits)).

### पुन्हा सुरू केल्यावर pane चुकीच्या खात्याने उघडला, किंवा उघडलाच नाही

संभाषणाचे अजून कोणतेही उत्तर पूर्ण झाले नव्हते, किंवा herdr 0.9.2 पेक्षा जुने आहे, किंवा herdr च्या स्वतःच्या Claude Code integration ने ccam ने अजून न कळवलेला pane उघडला ([वर](#the-herdr-integration-for-claude-code)). हाताने पुढे चालू ठेवण्यासाठी pane च्या फोल्डरमध्ये `ccam work --resume` चालवा.

### परत आणलेल्या सत्रात एखादा flag नाही

कमांडमध्ये Claude Code process ज्या flags सोबत सुरू झाले ते असतात. नंतर तुम्ही सेट केलेला flag, उदाहरणार्थ `/add-dir` ने, त्यात नसतो. herdr चे नियम मोडणारी कमांड ([परत आणल्यावर काय परत येते](#what-a-restore-brings-back) पाहा) फक्त mode आणि effort ठेवते.

## संबंधित

- [खाते बदलणे](/features/launch)
- [इतर खात्यांवरील subagents: herdr मध्ये](/features/agent#in-herdr)
- [स्क्रिप्टसाठी खाते निवडणे](/features/pick)
- [मर्यादेवर पुढे चालू ठेवणे](/features/next)
- [ccam इन्स्टॉल करा](/docs/install)
