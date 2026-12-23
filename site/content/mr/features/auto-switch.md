---
title: "आपोआप खाते बदलणे"
description: "auto_switch चालू असेल तर वापर मर्यादेवर थांबलेले Claude Code सत्र ccam जागा असलेल्या तुमच्या दुसऱ्या खात्यावर हलवते आणि संभाषण तिथे पुढे चालू ठेवते."
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

`auto_switch = true` असेल (Linux आणि macOS), तर Claude Code ने एखादे सत्र वापर मर्यादेवर थांबवले की ccam ते सत्र स्वतःच दुसऱ्या खात्यावर हलवते, आणि तुम्ही कोणतीही कमांड न देता संभाषण तिथे पुढे चालू राहते. हे वैशिष्ट्य डीफॉल्टनुसार बंद आणि प्रायोगिक आहे, आणि ते चालू केल्याने तुमच्या प्लॅनच्या अटींचे उल्लंघन होऊ शकते ([खाली](#anthropic-s-terms)). ते चालू नसेल तर खाते तुम्हाला स्वतः `ccam next --continue` किंवा `/ccam:switch` ने बदलावे लागते ([मर्यादेवर पुढे चालू ठेवणे](/features/next)).

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**Team आणि Enterprise सीट्स.** Team आणि Enterprise सीट्सवर `auto_switch` तुमचे काम त्याच संस्थेच्या दुसऱ्या सीटवर हलवते, आणि यामुळे Anthropic च्या अटींचे उल्लंघन होऊ शकते. यावर अवलंबून राहण्याआधी [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) वाचा आणि तुमच्या संस्थेकडे व Anthropic कडे खात्री करून घ्या.

## हे कसे चालू करायचे

1. प्रत्येक खात्यात [ccam plugin](/docs/install#claude-code-plugin) चालू करा, आणि Claude Code 2.1.214 किंवा नंतरची आवृत्ती वापरा. या आवृत्तीपासून Claude Code आपला process ID plugin च्या hook ला देते (`CLAUDE_PID`).
2. [डॅशबोर्डमध्ये](/features/dashboard) Settings टॅब उघडा, `auto_switch` निवडा, `Enter` दाबा आणि पुष्टी करा; किंवा ही सेटिंग तुम्हीच `config.toml` च्या सुरुवातीला, पहिल्या `[[group]]`, `[[profile]]` किंवा `[[folder]]` च्या वर जोडा:

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. नवीन सत्रे ccam मधूनच सुरू करा: `ccam <name>`, शॉर्टकट किंवा डॅशबोर्ड. `auto_switch` [relay](/features/next#relay) सुद्धा चालू करते, त्यामुळे ccam स्वतःच्या जागी Claude Code न चालवता प्रत्येक interactive सत्रासोबत चालू राहते. यासाठी प्रत्येक सत्रामागे वाट पाहणारी एक ccam process लागते.
4. `ccam doctor` चालवा. `auto_switch` चालू असताना ते ccam plugin नसलेल्या खात्यांबद्दल आणि 2.1.214 पेक्षा जुन्या Claude Code आवृत्त्यांबद्दल इशारा देते, आणि सीट्ससाठी Anthropic चा सीटबद्दलचा नियम पुन्हा सांगते ([तपासण्या](/features/doctor)).

Windows वर ccam ही सेटिंग विचारात घेत नाही, आणि `ccam doctor` तसे सांगते. तिथे `relay = true` असेल, तर `/ccam:switch` आणि `/exit` ने संभाषण अजूनही दुसऱ्या खात्यावर नेता येते.

## मर्यादा आल्यावर काय होते

1. Claude Code वापर मर्यादेमुळे Claude चे उत्तर मध्येच थांबवते. plugin चा hook जागा असलेले दुसरे खाते निवडतो आणि Claude Code बंद करतो.
2. desktop सूचना दाखवू शकणाऱ्या टर्मिनलमध्ये, सत्रासोबत चालू असलेले ccam `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).` अशी सूचना दाखवते.
3. ccam वरच्या उदाहरणातील पहिली ओळ छापते, आणि निवडलेल्या खात्याने त्या सत्रासाठी `ccam next --continue` चालवते. ही कमांड उरलेल्या दोन ओळी छापते, आणि relay प्रमाणेच सत्राचे पर्याय, permission mode, effort level आणि agent कायम ठेवून Claude Code सुरू करते.
4. नवीन सत्र एका ठरलेल्या संदेशाने सुरू होते. सत्र हलवताना ccam तुमच्या वतीने पाठवत असलेला हा एकमेव संदेश आहे (`/ccam:switch` नंतर सत्र हलवताना ccam काहीच पाठवत नाही):

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

मर्यादा subagent ला लागली असेल, तर त्याऐवजी हा संदेश जातो, कारण त्या वेळी चालू असलेले subagents, workflows आणि पार्श्वभूमीतील कमांड जुन्या सत्रासोबतच थांबलेले असतात:

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

नवीन खातेही मर्यादेला पोहोचले, तर तिथेही असेच होते. मर्यादेच्या नोंदींमुळे ही साखळी एखाद्या खात्यावर त्याच्या रीसेटपूर्वी परत जात नाही. म्हणून सगळी खाती भरली की सत्र शेवटच्या खात्यावरच राहते.

सुरू झालेला बदल थांबवायचा असेल, तर Claude Code बंद होत असताना Ctrl+C दाबा: ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## ccam सत्र केव्हा हलवते

पुढील सगळ्या अटी पूर्ण झाल्या तरच ccam सत्र हलवते:

1. सत्र ccam ने टर्मिनलमध्ये [`--no-auto-switch`](#keep-one-session-on-its-account) शिवाय सुरू केलेले असावे, आणि ccam त्याच्यासोबत चालू असावे. `auto_switch` चालू केल्यानंतर तुम्ही सुरू केलेल्या interactive सत्रांसाठी ही अट पूर्ण होते. त्याआधी, किंवा ccam च्या जुन्या आवृत्तीखाली सुरू झालेल्या सत्राला मिळणाऱ्या सूचनेच्या शेवटी ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` असते. कोणी समोर नसताना चालणारी सत्रे (`-p` रन आणि पार्श्वभूमीतील सत्रे), `claude remote-control` आणि ccam शिवाय सुरू केलेले Claude Code ccam कधीच हलवत नाही.
2. खात्यात ccam plugin चालू असावे, आणि ते खाते Claude Code 2.1.214 किंवा नंतरची आवृत्ती चालवत असावे.
3. त्या खात्याच्या 5 तासांच्या, साप्ताहिक, Opus, Sonnet किंवा Fable मर्यादेमुळे नाकारलेली विनंती, ती मर्यादा रीसेट होण्याच्या वेळेसह, Claude Code ने संभाषणात लिहिलेली असावी.
   - Fable मॉडेलने आपली साप्ताहिक मुभा संपवली की Claude Code `You've hit your Fable limit` किंवा `You're out of usage credits` असे सांगते, आणि नाकारलेल्या विनंतीत Fable चा आठवडा नमूद असतो. हीच Fable मर्यादा आहे. अशा वेळी पुढच्या खात्याच्या स्वतःच्या Fable आठवड्यात जागा असावी लागते.
   - खर्चाची मर्यादा, इतर कोणत्याही विनंतीवर usage credits संपणे, संस्थेने लावलेला थांबा, सर्व्हरचे throttling आणि API key ची rate limit यांमुळे सत्र कधीच हलत नाही.
   - मुख्य संभाषण फक्त त्याची वाट पाहत असले तरी, subagent किंवा workflow agent ला लागलेली मर्यादाही धरली जाते. ती Opus, Sonnet किंवा Fable ची साप्ताहिक मर्यादा असेल, तर संभाषण स्वतः त्याच मॉडेलवर चालत असेल तरच सत्र हलते.
4. खात्याचा प्लॅन ccam ला माहीत असावा, त्याच्या `.claude.json` मधून किंवा `ccam login` ने नोंदवलेल्या माहितीतून. तो माहीत नसेल तर सूचनेच्या शेवटी `ccam does not know personal's plan, so auto_switch leaves this session.` असते.
5. सत्र Remote Control ला जोडलेले नसावे. दुसऱ्या खात्यावर गेलेले सत्र, तुम्ही ते ज्या app मधून चालवता त्या app ला पुन्हा जोडले जात नाही. म्हणून असे सत्र आहे तिथेच राहते, आणि सूचना तसे सांगते.
6. मर्यादा आतापासून 15 मिनिटांपेक्षा जास्त वेळाने रीसेट होणार असावी. यापेक्षा कमी वेळ थांबायचे असेल, तर ccam सत्र Claude Code वरच सोडते: `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. मर्यादा आल्यापासून तुम्ही कोणताही prompt टाइप केलेला नसावा.
8. दुसऱ्या खात्यात जागा असावी ([खाली](#which-account-it-moves-to)).

## सत्र कोणत्या खात्यावर जाते

ccam [`ccam next --auto`](/docs/account-selection#choosing-by-usage) प्रमाणेच निवड करते, आणि `auto_max_usage`, `auto_strategy` व संभाषणाचे मॉडेल हिशोबात धरते. मात्र निवड तुम्ही सोडत असलेल्या खात्याच्याच प्रकारच्या खात्यांमधून होते: त्याच Team किंवा Enterprise संस्थेची दुसरी सीट, किंवा दुसरा वैयक्तिक प्लॅन (Pro किंवा Max). `cross_org` आणि `--cross-org` इथे लागू होत नाहीत. शिवाय ते खाते Claude Code ला नूतनीकरण करता येईल अशा लॉगिनने लॉग इन असावे, त्याचा प्लॅन ccam ला माहीत असावा, त्यावर usage credits बंद असावेत, त्या खात्याने Claude Code मध्ये या फोल्डरवर विश्वास दाखवलेला असावा, आणि संभाषण agent म्हणून चालत असेल तर तो agent त्या खात्याकडेही असावा. सगळ्या अटी [ccam खाते कसे निवडते](/docs/account-selection#when-auto-switch-chooses) मध्ये दिल्या आहेत.

[मर्यादेची नोंद](/features/usage#the-limit-record) असलेली window भरलेली मानली जाते, आणि मागच्या 2 मिनिटांत दुसरे सत्र ज्या खात्यावर गेले, ते खाते इतरांच्या नंतर येते.

## काहीच हलत नाही तेव्हा

दुसऱ्या कोणत्याही खात्यात जागा नसेल, तर काहीच हलत नाही: Claude Code मर्यादा नेहमीसारखीच हाताळते, म्हणजे सत्रात थांबून राहते किंवा आपले पर्याय दाखवते. कोणते खाते सर्वात आधी मोकळे होते ते सूचना सांगते, उदाहरणार्थ `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` सीट्ससाठी ती `None of your other accounts in Acme has room now` असे सांगते.

खात्याबद्दलच्या शेवटच्या अटींमुळे जागा असलेले प्रत्येक खाते वगळले गेले, तर सूचना खात्याचे नाव आणि कारण सांगते:

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

संभाषण agent म्हणून चालते हे hook ला `agent` सेटिंगवरून कळते. Claude Code वेळोवेळी आणि सत्र संपताना संभाषणात agent चे नाव असलेली ओळ लिहिते; त्या ओळीवरूनही ते कळते. आतापर्यंत फक्त सत्राच्या `--agent` मध्येच agent चे नाव असेल, आणि निवडलेले खाते agents शेअर करत नसेल, तर `ccam next --continue` काहीच सुरू करत नाही आणि नोंद तशीच ठेवते. मग दुसरी desktop सूचना ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` असे सांगते. standard error वरच्या त्रुटीत आणखी हे असते: ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``.

## एक सत्र त्याच्याच खात्यावर ठेवणे

सत्र हलवताना Claude Code पुन्हा सुरू होते, आणि त्या क्षणी चालू असलेले agents आणि workflows बंद पडतात. जे काम एकाच खात्यावरील एकाच सत्रात राहणे गरजेचे आहे, जसे एखादा लांब security scan, त्यासाठी सत्र `--no-auto-switch` सह सुरू करा:

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

हा पर्याय खात्याच्या नावाआधी लिहावा लागतो, त्यामुळे `ccwork` सारखा शॉर्टकट तो घेऊ शकत नाही; त्याऐवजी `ccam --no-auto-switch work` वापरा. तो फक्त त्याच सत्राला लागू होतो: इतर सत्रांसाठी `auto_switch` चालूच राहते. आधीच चालू असलेल्या सत्राला तो जोडता येत नाही: `/exit` टाइप करा, मग दुसऱ्या कमांडने संभाषण पुन्हा सुरू करा.

वापर मर्यादा आल्यावर सत्र आहे तिथेच राहते, आणि सूचना तसे सांगते: `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` मग Claude Code मर्यादा स्वतः हाताळते; आवृत्ती 2.1.234 पासून ते सत्रातच थांबून राहते आणि 5 तासांची मर्यादा रीसेट झाली की पुढे सुरू होते. सत्र Remote Control ला जोडलेले असेल तर मात्र तसे होत नाही: तेव्हा रीसेटनंतर एक prompt पाठवा. ccam मर्यादेची नोंद नेहमीप्रमाणे करते, त्यामुळे तोपर्यंत आपोआप होणाऱ्या निवडी हे खाते वगळतात.

तरीही तुम्ही `/ccam:switch` किंवा `ccam next --continue` ने संभाषण स्वतः हलवू शकता. `/ccam:switch` नंतर relay नव्या खात्यावरचे सत्रही `--no-auto-switch` सह सुरू करते; `ccam next --continue` ते त्याशिवाय सुरू करते. `--no-auto-switch` आणि `--fallback` एकत्र चालत नाहीत.

## सत्र हलवण्याची किंमत

- Claude Code पुन्हा सुरू होते, आणि याला काही सेकंद लागतात.
- Claude ने सुरू केलेले पार्श्वभूमीतील शेल, dev सर्व्हर आणि agents जुन्या सत्रासोबतच थांबतात.
- [`ccam next --continue`](/features/next#continue) प्रमाणेच नवीन खाते पहिले उत्तर देताना संपूर्ण संभाषण पुन्हा वाचते, आणि ते किती मोठे आहे ते ccam सांगते. सत्र हलवताना ccam [`--brief`](/features/next#brief) कधीच वापरत नाही.

## हे काय कधीच करत नाही

Claude Code ने मर्यादा कळवण्याआधी `auto_switch` कधीच खाते बदलत नाही, पार्श्वभूमीत तुमच्या वापरावर कधीच लक्ष ठेवत नाही, आणि लॉगिन कधीच कॉपी करत नाही, त्याचे नूतनीकरण करत नाही किंवा ते पुढे देत नाही.

## Anthropic च्या अटी

Team आणि Enterprise सीट्सवर `auto_switch` तुमचे काम त्याच संस्थेच्या दुसऱ्या सीटवर हलवते. Anthropic च्या मदत केंद्रानुसार Team प्लॅनची प्रत्येक सीट एका ठरावीक व्यक्तीची असते आणि फक्त तीच व्यक्ती ती वापरू शकते; तसेच दुसऱ्याचा उरलेला वापर घेण्यासाठी त्याच्या खात्यातून काम चालवता येत नाही: "Each seat on a Team plan is assigned to one named individual, and only that person may use it" आणि "Users can't route their work through another user's account to use that user's remaining usage" ([Team प्लॅन](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); [Enterprise प्लॅनसाठीही](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0) असेच).

वैयक्तिक प्लॅनसाठी (Pro, Max), मर्यादा आल्यावर तुमची स्वतःची खाती आपोआप एकमेकांचे काम पुढे घेऊ शकतात की नाही, हे Anthropic च्या अटींमध्ये सांगितलेले नाही. [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) नुसार, Anthropic ने स्पष्ट परवानगी दिल्याशिवाय सेवा स्वयंचलित मार्गाने वापरता येत नाहीत ("through automated or non-human means, whether through a bot, script, or otherwise"), आणि सत्र हलवताना ccam वरच्या ठरलेल्या संदेशांपैकी एक तुमच्या वतीने पाठवते. 12 नोव्हेंबर 2026 पासून लागू असलेली [Usage Policy](https://www.anthropic.com/legal/aup) ज्या गोष्टींना मनाई करते, त्यांत उत्पादनांमधील बंधने जाणूनबुजून टाळणेही आहे: "Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products".

`auto_switch` या अटींचे पालन करते, असा ccam चा दावा नाही. ते चालू करायचे की नाही हा निर्णय तुमचा, आणि त्याची जोखीमही तुमचीच: अटींचे उल्लंघन झाले असे Anthropic ला वाटले, तर Anthropic एखादे खाते, किंवा Team किंवा Enterprise संस्थेचा प्रवेश, निलंबित करू शकते.

## संबंधित

- [मर्यादेवर पुढे चालू ठेवणे](/features/next)
- [ccam खाते कसे निवडते](/docs/account-selection)
- [प्रत्येक खात्याचा वापर](/features/usage)
- [तपासणी आणि दुरुस्ती](/features/doctor)
