---
title: "इतर खात्यांवरील subagents"
description: "ccam agent Claude Code च्या कामाचा एक भाग तुमच्या दुसऱ्या खात्याने चालवते आणि Claude चे उत्तर परत देते, त्यामुळे एका लांब कामाला अनेक खात्यांचा वापर मिळतो."
updated: 2026-12-05
order: 6
translation: machine
sourceHash: "94f5f6eb73bb"
---

Claude Code चे स्वतःचे subagents त्यांना सुरू करणाऱ्या सत्राच्याच खात्याने चालतात, त्यामुळे ते त्याच खात्याचा वापर खर्च करतात. `ccam agent "<task>"` एखादे काम त्याच फोल्डरमध्ये, तुमच्या दुसऱ्या खात्याने, `claude -p` वापरून चालवते आणि Claude चे शेवटचे उत्तर छापते. Claude Code सत्रातून चालवले तर ते दुसऱ्या खात्याचा वापर खर्च करणाऱ्या subagent सारखे काम करते. त्यामुळे सत्राच्या स्वतःच्या खात्याचा वापर जिथे संपला असता, त्यापुढेही एखादे लांब काम चालू राहू शकते.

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

exit code असे असतात: claude चा स्वतःचा (agent पूर्ण झाला तर `0`); बोलावणाऱ्या खात्याशिवाय इतर कोणत्याही खात्यात जागा नसेल तर `75` (`EX_TEMPFAIL`); आणि इतर त्रुटींसाठी `1`, उदाहरणार्थ एखाद्या agent ने दुसरा agent सुरू करण्याचा प्रयत्न केला तर.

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
- `--strategy headroom|expiring|balance`: [निवडीचा नियम](/docs/account-selection#choosing-by-usage). हा पर्याय नसेल तर `auto_strategy` लागू होते, तेही नसेल तर `headroom`.
- `--cross-org`: इतर संस्थांच्या खात्यांनीही चालवा. हा पर्याय नसेल तर `cross_org` ठरवते, आणि तुम्ही ते सेट केले नसेल तर ते बंद असते.
- `--wait[=<duration>]`: कोणत्याही खात्यात जागा नसेल तर code 75 ने बाहेर पडण्याऐवजी पहिले खाते रीसेट होण्याची वाट पाहा: जास्तीत जास्त 5 तास, किंवा `=` नंतर तुम्ही दिलेल्या वेळेपर्यंत, जसे दुसऱ्या ओळीत.

### निवड आधी पाहणे

```sh
ccam --dry-run agent "…"
```

`--dry-run` हे ccam निवडणार असलेले खाते आणि चालवणार असलेली कमांड छापते, पण ती कमांड चालवत नाही.

### पूर्ण योजना इतर खात्यांवर चालवणे

ccam plugin मधील `/ccam:agent-driven-development` हे skill अंमलबजावणी योजना superpowers च्या subagent-driven development प्रमाणेच चालवते: प्रत्येक कामासाठी एक implementer, प्रत्येक कामानंतर एक रिव्ह्यू आणि शेवटी एक व्यापक रिव्ह्यू. फरक एवढाच की ते या सगळ्यांना `ccam agent` ने सुरू करते, त्यामुळे योजनेचा वापर सत्राच्या स्वतःच्या खात्यावर न जाता तुमच्या इतर खात्यांवर वाटला जातो. रिव्ह्यूमध्ये सापडलेले दोष दुरुस्त करण्यासाठी ते त्याच agent ला `--resume` ने पुढचे काम देते, त्यामुळे agent चे संभाषण तसेच राहते. कोणत्याही खात्यात जागा नसेल (exit code 75), तर तेवढे काम ते त्याऐवजी सत्राच्या स्वतःच्या subagent कडून करून घेते. plugin [Claude Code साठी plugin](/docs/install#claude-code-plugin) मध्ये सांगितल्याप्रमाणे इन्स्टॉल करा, किंवा ते आधीपासून असेल तर `/plugin update` चालवा.

### agents वर लक्ष ठेवणे

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

`ccam agent --list` गेल्या 24 तासांतील agents दाखवते, आणि कितीही आधी सुरू झाला असला तरी जो अजून चालू आहे तोही; सर्वात नवे वर. प्रत्येक ओळीत खाते, स्थिती, केव्हा सुरू झाला आणि त्याचे काम असते. काम म्हणजे तुम्ही दिलेल्या कामाची पहिली ओळ, 80 अक्षरांपर्यंत कापलेली.

```console
$ ccam agent --list
Account  State    Started  Task
work     running  3m ago   Task 4: add the --list flag to ccam agent
work     running  8m ago   Review task 3: spec compliance and code quality
side     moved    12m ago  Review task 3: spec compliance and code quality → work
side     done     42m ago  Task 3: record the title and the caller session
work     failed   1h ago   Task 2: print the agent state in a table
```

स्थिती अशा आहेत:

- `running`: agent काम करत आहे.
- `waiting`: त्याचे खाते वापर मर्यादेला पोहोचले आहे आणि इतर कोणत्याही खात्यात जागा नाही, म्हणून तो एखादे खाते रीसेट होण्याची वाट पाहत आहे (`--wait`).
- `done`: तो पूर्ण झाला.
- `failed`: तो त्रुटीसह संपला, किंवा पुढे चालवायला एकही खाते उरले नाही.
- `moved`: त्याचे खाते वापर मर्यादेला पोहोचले आणि संभाषण दुसऱ्या खात्याने पुढे गेले. Task स्तंभ `→ <account>` ने संपतो, आणि पुढे चालणारा रन ही स्वतंत्र ओळ असते, जसे वरील दुसऱ्या `work` ओळीत.
- `stopped`: रन मध्येच थांबवला गेला, किंवा त्याचे `ccam agent` बंद (kill) केले गेले.

`--session <id>` यादी त्या Claude Code सत्राने सुरू केलेल्या agents पुरती मर्यादित करते, कितीही आधी सुरू झाले असले तरी, आणि ते एकापेक्षा जास्त वेळा देता येते; `$CLAUDE_CODE_SESSION_ID` हा ही कमांड चालवणाऱ्या सत्राचा id आहे. एकही agent नसेल तर ते `No agents for this session.` छापते, आणि `--session` शिवाय `No agents in the last 24 hours.` छापते. `--json` objects ची यादी छापते (एकही नसेल तर `[]`), ज्यात `session_id`, `account`, `caller`, `caller_session`, `title`, `cwd`, `state`, `moved_to`, `follows`, `started_at` आणि `ended_at` या keys असतात (शेवटची key agent चालू असताना किंवा वाट पाहत असताना, किंवा तो kill केला गेला असेल तर रिकामी असते). `follows` हा त्या रनचा session id आहे जो हा रन पुढे चालवतो: वापर मर्यादेवर ज्या रनमधून तो पुढे गेला तो, किंवा `--resume` ने सांगितलेला; पहिल्या रनसाठी तो रिकामा असतो:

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
    "started_at": "2026-12-05T00:27:10Z",
    "ended_at": ""
  }
]
```

Claude Code मध्ये `ccam-agents` plugin या सत्राची ही यादी संभाषणाच्या बाजूच्या pane मध्ये एका tree सारखी दाखवते, ज्यात Claude Code चे स्वतःचे subagents असतात आणि जो रन दुसऱ्याला पुढे चालवतो तो त्याच्या खाली येतो, आणि चालू agents ची संख्या स्टेटस लाइनमध्ये दाखवते; [Agents pane](/docs/install#agents-pane) पाहा.

## हे कसे काम करते

1. **बोलावणारे खाते वगळले जाते.** ज्या खात्यातून `ccam agent` बोलावले जाते (ccam ने सुरू केलेल्या सत्राचे खाते, नाहीतर `CLAUDE_CONFIG_DIR` मध्ये ज्या फोल्डरचे नाव आहे त्याचे खाते, तेही नसेल तर हा फोल्डर जे खाते सुरू करतो ते), ते खाते agent कधीच चालवत नाही. त्याच Claude खात्यात लॉग इन असलेला दुसरा फोल्डरही नाही, कारण तो त्याच मर्यादा वाटून घेतो. `--cross-org` नसेल तर agent बोलावणाऱ्या खात्याच्या [संस्थेतच](/docs/account-selection#staying-in-one-organization) राहतो.
2. **निवड `ccam pick` सारखीच होते.** ccam [`ccam pick`](/features/pick) प्रमाणेच वापर विचारते, आणि एकमेकांपासून 2 मिनिटांच्या आत सुरू झालेल्या agents ना, जागा असलेली पुरेशी खाती असेपर्यंत, वेगवेगळी खाती मिळतात.
3. **agent सत्राच्याच परवानग्यांनी चालतो, त्याहून जास्त कधीच नाही.** `claude -p` मध्ये एखाद्या tool ला परवानगी द्यायला कोणीच नसते, म्हणून agent ला बोलावणाऱ्या सत्राचाच permission mode आणि effort मिळतो. टर्मिनलमधून चालवले तर Claude Code चा डीफॉल्ट mode आणि तुमच्या सेटिंग्जमधील परवानगीचे नियम लागू होतात. `ccam agent` मध्ये जास्त परवानगी देणारा कोणताही पर्याय नाही.
4. **वापर मर्यादा आली तरी संभाषण पुढे जाते.** agent चे खाते मर्यादेला पोहोचले की ccam ती मर्यादा [plugin hook](/features/usage#the-limit-record) नोंदवेल तशीच नोंदवते, आणि तेच संभाषण सर्वात जास्त जागा असलेल्या खात्याने पुढे चालू ठेवते. Claude Code ते संभाषण तिथे कॉपी करते (`--resume <file> --fork-session`), आणि पहिला संदेश असा असतो: "Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete." ccam प्रत्येक खाते एकदाच वापरून पाहते.
5. **agent चे प्रत्येक संभाषण नोंदवले जाते** `~/.local/state/ccam/agent/<session id>.json` मध्ये (30 दिवस): खाते, फोल्डर, कामाचे शीर्षक, ते बोलावणारे खाते आणि Claude Code सत्र, त्याची स्थिती, ते ज्या सत्राला पुढे चालवते ते सत्र (`follows`, ते दुसऱ्या रनमधून पुढे जात असेल तर), आणि ते केव्हा सुरू झाले व संपले. agent चालू असताना त्याचे `ccam agent` त्या नोंदीच्या शेजारी `<session id>.lock` ही lock फाइल धरून ठेवते; `--list` त्यावरूनच चालू असलेला agent आणि kill केलेला agent वेगळे ओळखते, आणि ते agent चे आउटपुट वाचत नाही. `--resume <id>` ते संभाषण त्याच्या फोल्डरमध्ये पुढे चालू ठेवते: ज्या खात्याने ते चालवले त्यात अजून जागा असेल तर त्याच खात्याने, नाहीतर दुसऱ्या खात्याने. [`ccam next --continue`](/features/next) agent ची संभाषणे वगळते, त्यामुळे ते तुमचीच संभाषणे पुढे चालू ठेवत राहते.

## सुरक्षितता आणि अपवादात्मक स्थिती

- agent स्वतःचे agents सुरू करू शकत नाही: ccam त्याच्यावर `CCAM_AGENT=1` ने खूण करते, आणि तिथे `ccam agent` चालायला नकार देते.
- `ccam agent` थांबवले (Ctrl+C, signal, किंवा Claude Code ने कमांड मध्येच थांबवली), तर agent सुद्धा थांबतो.
- agent ला त्याला बोलावणारे संभाषण दिसत नाही; त्याला फक्त त्याचे काम दिसते.
- एकाच वेळी त्याच फाइल्स बदलणारे agents एकमेकांचे काम पुसून टाकतात. प्रत्येकाला कामाचा वेगळा भाग द्या, किंवा वेगळा git worktree द्या.
- बोलावणारे सत्र दुसऱ्या खात्यावर गेले ([`auto_switch`](/features/auto-switch)), तर त्याने सुरू केलेले agents त्याच्यासोबत थांबतात. त्यांची संभाषणे मात्र राहतात: `--resume <id>` ती पुढे चालू ठेवते.
- `agent` हे कमांडचे नाव आहे, त्यामुळे नवीन खात्याचे नाव `agent` ठेवता येत नाही; त्या नावाचे खाते आधीपासून असेल, तर ते अजूनही `ccam run agent` ने सुरू होते.

## संबंधित

- [ccam खाते कसे निवडते](/docs/account-selection)
- [स्क्रिप्टसाठी खाते निवडणे](/features/pick)
- [मर्यादेवर पुढे चालू ठेवणे](/features/next)
- [प्रत्येक खात्याची पार्श्वभूमीतील सत्रे](/features/agents)
