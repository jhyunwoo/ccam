---
title: "इतर खात्यांवरील subagents"
description: "ccam agent Claude Code च्या कामाचा एक भाग तुमच्या दुसऱ्या खात्याने चालवते आणि Claude चे उत्तर परत देते, त्यामुळे एका लांब कामाला अनेक खात्यांचा वापर मिळतो."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "9e994d2f3275"
---

Claude Code चे स्वतःचे subagents त्यांना सुरू करणाऱ्या सत्राच्याच खात्याने चालतात, त्यामुळे ते त्याच खात्याचा वापर खर्च करतात. `ccam agent "<task>"` एखादे काम त्याच फोल्डरमध्ये, तुमच्या दुसऱ्या खात्याने, `claude -p` वापरून चालवते आणि Claude चे शेवटचे उत्तर छापते. Claude Code सत्रातून चालवले तर ते दुसऱ्या खात्याचा वापर खर्च करणाऱ्या subagent सारखे काम करते. त्यामुळे सत्राच्या स्वतःच्या खात्याचा वापर जिथे संपला असता, त्यापुढेही एखादे लांब काम चालू राहू शकते. [herdr किंवा Herdr ॲप](/guides/herdr) मध्ये ते त्याऐवजी स्वतःच्या pane किंवा टर्मिनलमध्ये चालू शकते, जिथे तुम्ही त्याला काम करताना पाहता आणि त्याच्या permission prompts ना उत्तर देता ([herdr मध्ये](#in-herdr)).

## वापर

Claude Code ही कमांड आपल्या Bash tool मधून चालवते. [ccam plugin](/docs/install#claude-code-plugin) इन्स्टॉल असेल, तर Claude ला साध्या शब्दांत सांगा, उदाहरणार्थ "या कामाचे भाग माझ्या इतर खात्यांवर चालव", किंवा हेच तुमच्या CLAUDE.md मध्ये लिहा. plugin मधील skill Claude Code ला तीन गोष्टी सांगते: प्रत्येक agent पार्श्वभूमीत सुरू करायचा, इतर संदर्भाशिवाय समजेल असे काम लिहायचे, आणि फाइल्स बदलणाऱ्या agents ना कामाचा स्वतंत्र भाग किंवा स्वतंत्र git worktree द्यायचा.

### agent ला काम देणे

```sh
ccam agent "find why TestParse fails and fix it; reply with what you changed"
ccam agent --json < task.md
```

`ccam agent "<task>"` हे काम या फोल्डरमध्ये दुसऱ्या खात्याने `claude -p` वापरून चालवते, आणि ते पूर्ण होईपर्यंत वाट पाहते. पर्यायांनंतरचे सगळे शब्द जोडून एकच काम बनते. असे शब्द नसतील, तर दुसऱ्या ओळीप्रमाणे ccam काम standard input वरून वाचते. Claude चे शेवटचे उत्तर standard output वर जाते, आणि `ccam:` ने सुरू होणाऱ्या ओळी standard error वर जातात; या ओळी खाते आणि सत्र सांगतात:

```console
$ ccam agent "summarize what internal/usage does"
ccam: agent runs as work (12% of its 5 hours used); session 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
internal/usage looks up the 5-hour and weekly usage of every account …
ccam: agent finished as work; follow up with: ccam agent --resume 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

`--json` दिल्यास ccam त्याऐवजी `{account, session_id, result, is_error, accounts}` छापते. यातील `accounts` मध्ये, काम ज्या ज्या खात्यांनी चालले ती सगळी खाती असतात.

exit code असे असतात: claude चा स्वतःचा (agent पूर्ण झाला तर `0`); बोलावणाऱ्या खात्याशिवाय इतर कोणत्याही खात्यात जागा नसेल (`--pane` सह: कोणत्याच खात्यात जागा नसेल) तर `75` (`EX_TEMPFAIL`); आणि इतर त्रुटींसाठी `1`, उदाहरणार्थ एखाद्या agent ने दुसरा agent सुरू करण्याचा प्रयत्न केला तर.

**Team आणि Enterprise सीट्स.** `ccam agent` खाते स्वतःच निवडते. एकाच Claude Team किंवा Enterprise संस्थेत ते काम दुसऱ्या सीटवर चालवते, आणि यामुळे Anthropic च्या अटींचे उल्लंघन होऊ शकते. यावर अवलंबून राहण्याआधी [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) वाचा आणि तुमच्या संस्थेकडे व Anthropic कडे खात्री करून घ्या.

### मॉडेल निवडणे

```sh
ccam agent --model opus -- "-v breaks the parser: find out why"
```

agent कोणत्या मॉडेलवर चालेल ते `--model` ठरवते, आणि मग खाते निवडताना ccam त्या मॉडेलची साप्ताहिक window सुद्धा हिशोबात धरते. हा पर्याय नसेल तर agent खात्याचे डीफॉल्ट मॉडेल वापरतो. काम `-` ने सुरू होत असेल तर ते `--` नंतर लिहा, म्हणजे ccam त्याला पर्याय समजणार नाही.

### पुढचे काम सांगणे

```sh
ccam agent --resume 7f3c9a2e-… "now add a test for it"
```

`--resume <id>` आधीच्या agent चे संभाषण पुढच्या कामासह पुढे चालू ठेवते. id म्हणजे agent च्या पहिल्या आणि शेवटच्या `ccam:` ओळींवर दिलेले सत्र. ccam हे पुढचे काम agent ज्या फोल्डरमध्ये चालला त्याच फोल्डरमध्ये चालवते: ज्या खात्याने agent चालवला त्यात अजून जागा असेल तर त्याच खात्याने, नाहीतर दुसऱ्या खात्याने ([हे कसे काम करते](#how-it-works), पायरी 5).

### कोणते खाते चालवेल ते बदलणे

```sh
ccam agent --strategy expiring "…"
ccam agent --wait=1h "…"
```

`ccam agent` हे [`ccam pick`](/features/pick) प्रमाणेच खाते निवडते, आणि त्याचे पर्यायही तेच आहेत:

- `--max-usage <1-100>`: या वापराच्या खाली असलेली खाती आधी येतात. हा पर्याय नसेल तर `auto_max_usage` लागू होते, तेही नसेल तर 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: [निवडीचा नियम](/docs/account-selection#choosing-by-usage). हा पर्याय नसेल तर `auto_strategy` लागू होते, तेही नसेल तर `headroom`.
- `--cross-org`: इतर संस्थांच्या खात्यांनीही चालवा. हा पर्याय नसेल तर `cross_org` ठरवते, आणि तुम्ही ते सेट केले नसेल तर ते बंद असते.
- `--wait[=<duration>]`: कोणत्याही खात्यात जागा नसेल तर code 75 ने बाहेर पडण्याऐवजी पहिले खाते रीसेट होण्याची वाट पाहा: जास्तीत जास्त 5 तास, किंवा `=` नंतर तुम्ही दिलेल्या वेळेपर्यंत, जसे दुसऱ्या ओळीत.

### निवड आधी पाहणे

```sh
ccam --dry-run agent "…"
```

`--dry-run` हे ccam निवडणार असलेले खाते आणि चालवणार असलेली कमांड छापते, पण ती कमांड चालवत नाही.

### पूर्ण योजना इतर खात्यांवर चालवणे

ccam plugin मधील `/ccam:agent-driven-development` हे skill अंमलबजावणी योजना superpowers च्या subagent-driven development प्रमाणेच चालवते: प्रत्येक कामासाठी एक implementer, प्रत्येक कामानंतर एक रिव्ह्यू आणि शेवटी एक व्यापक रिव्ह्यू. फरक एवढाच की ते या सगळ्यांना `ccam agent` ने सुरू करते, त्यामुळे योजनेचा वापर सत्राच्या स्वतःच्या खात्यावर न जाता तुमच्या इतर खात्यांवर वाटला जातो. रिव्ह्यूमध्ये सापडलेले दोष दुरुस्त करण्यासाठी ते त्याच agent ला `--resume` ने पुढचे काम देते, त्यामुळे agent चे संभाषण तसेच राहते. कोणत्याही खात्यात जागा नसेल (exit code 75), तर तेवढे काम ते त्याऐवजी सत्राच्या स्वतःच्या subagent कडून करून घेते. plugin [Claude Code साठी plugin](/docs/install#claude-code-plugin) मध्ये सांगितल्याप्रमाणे इन्स्टॉल करा, किंवा ते आधीपासून असेल तर [अपडेट करा](/docs/skills#3-update-or-remove).

### agents वर लक्ष ठेवणे

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

`ccam agent --list` गेल्या 24 तासांतील agents दाखवते, आणि कितीही आधी सुरू झाला असला तरी जो अजून चालू आहे तोही; सर्वात नवे वर. प्रत्येक ओळीत खाते, स्थिती, केव्हा सुरू झाला आणि त्याचे काम असते. काम म्हणजे तुम्ही दिलेल्या कामाची पहिली ओळ, 80 अक्षरांपर्यंत कापलेली.

```console
$ ccam agent --list
Account  State               Started  Task
work     running pane w1:p4  3m ago   Task 4: add the --list flag to ccam agent
work     running             8m ago   Review task 3: spec compliance and code quality
side     moved               12m ago  Review task 3: spec compliance and code quality → work
side     done                42m ago  Task 3: record the title and the caller session
work     failed              1h ago   Task 2: print the agent state in a table
```

स्थिती अशा आहेत:

- `starting`: `--pane` ने सुरू केलेला agent pane मध्ये आपले Claude Code उघडत आहे आणि त्याने अजून कामाला सुरुवात केलेली नाही.
- `running`: agent काम करत आहे. herdr pane मधील किंवा Herdr ॲपच्या टर्मिनलमधील agent च्या स्थितीनंतर `pane <id>` दिसते, जसे वरील पहिल्या ओळीत.
- `waiting`: त्याचे खाते वापर मर्यादेला पोहोचले आहे आणि इतर कोणत्याही खात्यात जागा नाही, म्हणून तो एखादे खाते रीसेट होण्याची वाट पाहत आहे (`--wait`).
- `done`: तो पूर्ण झाला.
- `failed`: तो त्रुटीसह संपला, किंवा पुढे चालवायला एकही खाते उरले नाही.
- `moved`: त्याचे खाते वापर मर्यादेला पोहोचले आणि संभाषण दुसऱ्या खात्याने पुढे गेले. Task स्तंभ `→ <account>` ने संपतो, आणि पुढे चालणारा रन ही स्वतंत्र ओळ असते, जसे वरील दुसऱ्या `work` ओळीत.
- `stopped`: रन मध्येच थांबवला गेला, किंवा त्याचे `ccam agent` बंद (kill) केले गेले.

`--session <id>` यादी त्या Claude Code सत्राने सुरू केलेल्या agents पुरती मर्यादित करते, कितीही आधी सुरू झाले असले तरी, आणि ते एकापेक्षा जास्त वेळा देता येते; `$CLAUDE_CODE_SESSION_ID` हा ही कमांड चालवणाऱ्या सत्राचा id आहे. एकही agent नसेल तर ते `No agents for this session.` छापते, आणि `--session` शिवाय `No agents in the last 24 hours.` छापते. `--json` objects ची यादी छापते (एकही नसेल तर `[]`), ज्यात `session_id`, `account`, `caller`, `caller_session`, `title`, `cwd`, `state`, `moved_to`, `follows`, `pane`, `started_at` आणि `ended_at` या keys असतात (शेवटची key agent चालू असताना किंवा वाट पाहत असताना, किंवा तो kill केला गेला असेल तर रिकामी असते). `follows` हा त्या रनचा session id आहे जो हा रन पुढे चालवतो: वापर मर्यादेवर ज्या रनमधून तो पुढे गेला तो, किंवा `--resume` ने सांगितलेला; पहिल्या रनसाठी तो रिकामा असतो. `pane` हा `--pane` ने सुरू केलेल्या agent चा herdr pane किंवा Herdr ॲपचा टर्मिनल आहे, आणि इतर कोणत्याही agent साठी रिकामा असतो:

```json
[
  {
    "session_id": "7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f",
    "account": "work",
    "caller": "main",
    "caller_session": "c0ffee00-1111-4222-8333-444455556666",
    "title": "Task 4: add the --list flag to ccam agent",
    "cwd": "/home/me/project",
    "state": "running",
    "moved_to": "",
    "follows": "",
    "pane": "",
    "started_at": "2026-12-05T00:27:10Z",
    "ended_at": ""
  }
]
```

Claude Code मध्ये `ccam-agents` plugin या सत्राची ही यादी संभाषणाच्या बाजूच्या pane मध्ये एका tree सारखी दाखवते, ज्यात Claude Code चे स्वतःचे subagents असतात आणि जो रन दुसऱ्याला पुढे चालवतो तो त्याच्या खाली येतो, आणि चालू agents ची संख्या स्टेटस लाइनमध्ये दाखवते; [Agents pane](/docs/install#agents-pane) पाहा.

## herdr मध्ये

[herdr](https://github.com/ogulcancelik/herdr) हा कोडिंग agents साठी टर्मिनल multiplexer आहे, आणि Herdr ॲप हे त्यांना चालवण्यासाठीचे डेस्कटॉप ॲप आहे ([ccam सोबत herdr आणि Herdr ॲप वापरणे](/guides/herdr)). herdr च्या pane मधील किंवा Herdr ॲपच्या टर्मिनलमधील Claude Code सत्रातून `--pane` agent ला तुमच्या pane शेजारच्या नव्या pane मध्ये (Herdr ॲपमध्ये तुमच्या सत्राखालील सहायक टर्मिनलमध्ये) interactive Claude Code म्हणून चालवते, म्हणजे तुम्ही त्याला काम करताना पाहू शकता आणि त्याच्या permission prompts ना उत्तर देऊ शकता:

```sh
ccam agent --pane "review the parser change; reply with what is wrong"
ccam agent --pane --json < task.md
```

pane focus न घेता उघडतो, आणि herdr चा sidebar त्याला `claude · <account> · agent` असे नाव देतो; त्यासाठी [ccam-herdr plugin](/guides/herdr) लागत नाही. त्याच सत्रातील आणखी agents सर्वात नवीन उघडलेल्या agent pane च्या खाली रचले जातात, त्यामुळे तुमचा स्वतःचा pane फक्त एकदाच अरुंद होतो. Herdr ॲपमध्ये sidebar agent ला त्याच्या खात्याच्या नावाची सहायक ओळ म्हणून दाखवतो, आणि त्याला काम करताना पाहण्यासाठी तुम्ही त्या ओळीवर क्लिक करता. standard error च्या ओळी pane चे नाव सांगतात:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as side in herdr pane w1:p4; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in pane w1:p4 is waiting for you
The change drops the last token of every line …
ccam: agent finished as side; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

दुसरी ओळ तेव्हा येते जेव्हा agent एखाद्या permission prompt साठी थांबतो, आणि तिसरी ओळ agent चे शेवटचे उत्तर आहे. Herdr ॲपमध्ये पहिल्या दोन ओळींमध्ये pane ऐवजी टर्मिनलचे नाव असते.

- **खाते.** ccam ते [`ccam pick`](/features/pick) प्रमाणेच निवडते, वर सांगितलेल्याच पर्यायांसह, आणि ज्या सत्राने ते बोलावले त्याचे खातेही उमेदवार असते. तेच निवडले जाते तेव्हा standard error वर `(this session's account)` येते. त्याच Claude खात्यात लॉग इन असलेले इतर फोल्डर तरीही वगळलेले राहतात, तसेच इतर संस्थाही, तुम्ही `--cross-org` दिल्याशिवाय. `--pane` नसेल तर `ccam agent` अजूनही बोलावणाऱ्या खात्याने कधीच चालत नाही. agent ला बोलावणाऱ्या सत्राचा permission mode आणि effort मिळतो, त्याहून जास्त काही नाही, [खाली](#how-it-works) सांगितल्याप्रमाणे.
- **Permission prompts.** त्यांना तुम्ही pane मध्ये उत्तर देता. agent एखाद्यासाठी थांबला की herdr `ccam: agent on <account> needs you` ही सूचना दाखवते, आणि ccam `ccam: the agent in pane <pane> is waiting for you` छापते. Herdr ॲप सूचना दाखवण्याऐवजी टर्मिनलच्या टॅबवर तुमची गरज असल्याची खूण करते. agent ला बोलावणारे Claude Code तुमच्याऐवजी उत्तर देत नाही.
- **कामाबद्दलचे प्रश्न.** agent AskUserQuestion tool शिवाय चालतो, त्यामुळे असा प्रश्न तो आपल्या उत्तरात लिहितो, आणि ते उत्तर निकाल म्हणून बोलावणाऱ्या सत्राकडे परत जाते. ते सत्र `--resume` ने उत्तर देते.
- **तो संपतो तेव्हा.** ccam agent चे उत्तर पूर्ण होण्याची वाट पाहते, मग agent चे Claude Code बंद करते; agent ला थांबवण्यासाठी pane मध्ये Esc दाबणे हा शेवट नाही, त्यामुळे ccam त्याच्या पुढच्या उत्तराची वाट पाहत राहते. pane उघडा राहतो आणि त्यात agent कसा संपला याबद्दल ccam ची एक ओळ दिसते, मग agent चे शेवटचे उत्तर. आउटपुट `--pane` शिवायसारखेच असते, आणि `--json` pane ही जोडतो: `{account, session_id, result, is_error, accounts, pane}`. Herdr ॲपमध्ये agent ने उत्तर दिल्यानंतर, किंवा वापर मर्यादेवर तो पुढे गेल्यानंतर, ccam टर्मिनल काढून टाकते, आणि रन अयशस्वी झाला किंवा थांबवला असेल तर ते ठेवते, म्हणजे तुम्ही कारण टर्मिनलमध्ये वाचू शकता.
- **पुढचे काम सांगणे.** `ccam agent --pane --resume <id> "<follow-up>"` संभाषण त्याच pane मध्ये पुन्हा उघडते, तो अजून उघडा असेल आणि त्याचा शेल prompt वर असेल तर. तुम्ही pane बंद केला असेल किंवा त्यात दुसरा प्रोग्राम सुरू केला असेल, तर ccam त्याऐवजी नवा pane उघडते. agent संपल्यावर ccam herdr चा कोणताही pane बंद करत नाही. काम झाल्यावर pane `herdr pane close <pane>` ने बंद करा; ccam फक्त स्वतः उघडलेले pane हाताळते. Herdr ॲप पुढच्या कामासाठी नेहमी नवा टर्मिनल उघडते.
- **वापर मर्यादेवर** संभाषण दुसऱ्या खात्याने पुढे जाते, `--pane` शिवाय जसे जाते तसेच: pane चा शेल पुन्हा prompt वर आला असेल तर त्याच pane मध्ये, नाहीतर नव्या pane मध्ये (Herdr ॲपमध्ये नेहमी नव्या टर्मिनलमध्ये). `--wait` ने एखाद्या खात्याच्या रीसेटची वाट पाहिल्यानंतर संभाषण नेहमी नव्या pane मध्ये पुढे जाते, कारण तोपर्यंत तुम्ही जुना pane वापरला असू शकतो.
- **pane ccam सुरू करू शकत नाही तेव्हा (herdr).** ccam agent सुरू करण्यासाठी pane च्या शेलमध्ये एक छोटी `ccam` कमांड टाइप करते, त्यामुळे त्या शेलच्या `PATH` मध्ये `ccam` असणे आवश्यक आहे. pane ते सुरू करत नसेल, तर ccam या रनसाठी उघडलेला pane बंद करते (`--resume` ने पुन्हा वापरलेला pane उघडा राहतो), असे का झाले ते standard error वर सांगते आणि काम त्याऐवजी पार्श्वभूमीत चालवते. ccam pane मध्ये सुरू झाले पण herdr ला agent चे Claude Code ओळखता येत नसेल, तर ccam ते थांबवते, pane बंद करते आणि `1` ने बाहेर पडते. pane मधील ccam Claude Code चालण्यापूर्वी अयशस्वी झाले असेल, उदाहरणार्थ `claude` सापडले नसेल, तर pane त्या त्रुटीसह उघडा राहतो आणि ccam `1` ने बाहेर पडते. Herdr ॲप ccam पूर्ण पाथने, शेलशिवाय सुरू करते, त्यामुळे तिथे ccam कोणत्याही PATH मध्ये असण्याची गरज नाही. तिथल्या अपयशांचा शेवटही तसाच होतो: ज्या टर्मिनलने ccam सुरू केले नाही तो ccam काढून टाकते आणि काम पार्श्वभूमीत चालवते, आणि ज्या टर्मिनलमध्ये ccam किंवा Claude Code अयशस्वी झाले तो तुम्हाला वाचण्यासाठी राहतो.
- **herdr च्या बाहेर आणि Windows वर.** herdr च्या pane आणि Herdr ॲपच्या टर्मिनलच्या बाहेर `--pane` `2` ने बाहेर पडते. Windows वर ते agent पार्श्वभूमीत चालवते आणि हे standard error वर सांगते, कारण तिथे Claude Code फक्त kill करूनच संपवता येते.

[ccam plugin](/docs/install#claude-code-plugin) इन्स्टॉल असेल, तर त्याचे skill आणि `/ccam:agent-driven-development` Claude Code herdr किंवा Herdr ॲपमध्ये चालत असेल तेव्हा ते सुरू करत असलेल्या agents ना `--pane` जोडतात, आणि काम झाल्यावर स्वतः उघडलेले herdr pane बंद करतात (Herdr ॲपचा टर्मिनल ccam स्वतःच काढून टाकते). plugin आधीपासून असेल तर [अपडेट करा](/docs/skills#3-update-or-remove).

## हे कसे काम करते

1. **बोलावणारे खाते वगळले जाते.** ज्या खात्यातून `ccam agent` बोलावले जाते (ccam ने सुरू केलेल्या सत्राचे खाते, नाहीतर `CLAUDE_CONFIG_DIR` मध्ये ज्या फोल्डरचे नाव आहे त्याचे खाते, तेही नसेल तर हा फोल्डर जे खाते सुरू करतो ते), ते खाते agent कधीच चालवत नाही ([`--pane`](#in-herdr) चा अपवाद वगळता). त्याच Claude खात्यात लॉग इन असलेला दुसरा फोल्डरही नाही, कारण तो त्याच मर्यादा वाटून घेतो. `--cross-org` नसेल तर agent बोलावणाऱ्या खात्याच्या [संस्थेतच](/docs/account-selection#staying-in-one-organization) राहतो.
2. **निवड `ccam pick` सारखीच होते.** ccam [`ccam pick`](/features/pick) प्रमाणेच वापर विचारते, आणि एकमेकांपासून 2 मिनिटांच्या आत सुरू झालेल्या agents ना, जागा असलेली पुरेशी खाती असेपर्यंत, वेगवेगळी खाती मिळतात.
3. **agent सत्राच्याच परवानग्यांनी चालतो, त्याहून जास्त कधीच नाही.** `claude -p` मध्ये एखाद्या tool ला परवानगी द्यायला कोणीच नसते, म्हणून agent ला बोलावणाऱ्या सत्राचाच permission mode आणि effort मिळतो. टर्मिनलमधून चालवले तर Claude Code चा डीफॉल्ट mode आणि तुमच्या सेटिंग्जमधील परवानगीचे नियम लागू होतात. `ccam agent` मध्ये जास्त परवानगी देणारा कोणताही पर्याय नाही.
4. **वापर मर्यादा आली तरी संभाषण पुढे जाते.** agent चे खाते मर्यादेला पोहोचले की ccam ती मर्यादा [plugin hook](/features/usage#the-limit-record) नोंदवेल तशीच नोंदवते, आणि तेच संभाषण सर्वात जास्त जागा असलेल्या खात्याने पुढे चालू ठेवते. Claude Code ते संभाषण तिथे कॉपी करते (`--resume <file> --fork-session`), आणि पहिला संदेश असा असतो: "Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete." ccam प्रत्येक खाते एकदाच वापरून पाहते.
5. **agent चे प्रत्येक संभाषण नोंदवले जाते** `~/.local/state/ccam/agent/<session id>.json` मध्ये (30 दिवस): खाते, फोल्डर, कामाचे शीर्षक, ते बोलावणारे खाते आणि Claude Code सत्र, त्याची स्थिती, ते ज्या सत्राला पुढे चालवते ते सत्र (`follows`, ते दुसऱ्या रनमधून पुढे जात असेल तर), ते ज्या herdr pane मध्ये किंवा Herdr ॲपच्या टर्मिनलमध्ये चालते तो pane किंवा टर्मिनल (`--pane`), आणि ते केव्हा सुरू झाले व संपले. agent चालू असताना त्याचे `ccam agent` त्या नोंदीच्या शेजारी `<session id>.lock` ही lock फाइल धरून ठेवते; `--list` त्यावरूनच चालू असलेला agent आणि kill केलेला agent वेगळे ओळखते, आणि ते agent चे आउटपुट वाचत नाही. `--resume <id>` ते संभाषण त्याच्या फोल्डरमध्ये पुढे चालू ठेवते: ज्या खात्याने ते चालवले त्यात अजून जागा असेल तर त्याच खात्याने, नाहीतर दुसऱ्या खात्याने. [`ccam next --continue`](/features/next) agent ची संभाषणे वगळते, त्यामुळे ते तुमचीच संभाषणे पुढे चालू ठेवत राहते.

## सुरक्षितता आणि अपवादात्मक स्थिती

- agent स्वतःचे agents सुरू करू शकत नाही: ccam त्याच्यावर `CCAM_AGENT=1` ने खूण करते, आणि तिथे `ccam agent` चालायला नकार देते.
- `ccam agent` थांबवले (Ctrl+C, signal, किंवा Claude Code ने कमांड मध्येच थांबवली), तर agent सुद्धा थांबतो. `--pane` असेल तर त्यामुळे agent चे Claude Code बंद होते आणि त्याचा pane किंवा टर्मिनल उघडा राहतो.
- agent ला त्याला बोलावणारे संभाषण दिसत नाही; त्याला फक्त त्याचे काम दिसते.
- एकाच वेळी त्याच फाइल्स बदलणारे agents एकमेकांचे काम पुसून टाकतात. प्रत्येकाला कामाचा वेगळा भाग द्या, किंवा वेगळा git worktree द्या.
- बोलावणारे सत्र दुसऱ्या खात्यावर गेले ([`auto_switch`](/features/auto-switch)), तर त्याने सुरू केलेले agents त्याच्यासोबत थांबतात. त्यांची संभाषणे मात्र राहतात: `--resume <id>` ती पुढे चालू ठेवते.
- `agent` हे कमांडचे नाव आहे, त्यामुळे नवीन खात्याचे नाव `agent` ठेवता येत नाही; त्या नावाचे खाते आधीपासून असेल, तर ते अजूनही `ccam run agent` ने सुरू होते.

## संबंधित

- [ccam खाते कसे निवडते](/docs/account-selection)
- [स्क्रिप्टसाठी खाते निवडणे](/features/pick)
- [मर्यादेवर पुढे चालू ठेवणे](/features/next)
- [प्रत्येक खात्याची पार्श्वभूमीतील सत्रे](/features/agents)
