---
title: "दूसरे अकाउंट्स पर subagents"
description: "ccam agent, Claude Code के किसी task का एक हिस्सा आपके दूसरे अकाउंट से चलाकर Claude का जवाब लौटाता है, ताकि एक लंबा task कई अकाउंट्स के उपयोग से पूरा हो।"
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "9e994d2f3275"
---

Claude Code के अपने subagents उसी अकाउंट से चलते हैं जिससे उन्हें शुरू करने वाला session चल रहा है, इसलिए वे उसी अकाउंट का उपयोग ख़र्च करते हैं। `ccam agent "<task>"` उसी फ़ोल्डर में `claude -p` से कोई task आपके किसी दूसरे अकाउंट से चलाता है और Claude का आख़िरी जवाब प्रिंट करता है। Claude Code के किसी session से बुलाने पर यह ऐसे subagent की तरह काम करता है जो किसी दूसरे अकाउंट का उपयोग ख़र्च करता है। इसलिए session के अपने अकाउंट का उपयोग ख़त्म हो जाने के बाद भी लंबा task चलता रह सकता है। [herdr या Herdr ऐप](/guides/herdr) के अंदर यह इसके बजाय अपने ही pane या टर्मिनल में चल सकता है, जहाँ आप इसे काम करते देखते हैं और इसके permission prompts का जवाब देते हैं ([herdr में](#in-herdr))।

## इस्तेमाल कैसे करें

Claude Code इसे अपने Bash टूल से चलाता है। [ccam plugin](/docs/install#claude-code-plugin) इंस्टॉल हो, तो इसके लिए सीधे शब्दों में कहें, जैसे "इस task के अलग-अलग हिस्सों के लिए मेरे दूसरे अकाउंट इस्तेमाल करो", या यही बात अपनी CLAUDE.md में लिख दें। plugin का skill Claude Code को बताता है कि हर agent को background में शुरू करे, ऐसा task लिखे जो अपने-आप में पूरा हो, और फ़ाइलें बदलने वाले agents को उनका अलग हिस्सा या अलग git worktree दे।

### agent को task देना

```sh
ccam agent "find why TestParse fails and fix it; reply with what you changed"
ccam agent --json < task.md
```

`ccam agent "<task>"` इस फ़ोल्डर में `claude -p` से task को किसी दूसरे अकाउंट से चलाता है और उसके पूरा होने तक इंतज़ार करता है। विकल्पों के बाद के सभी शब्द मिलकर एक task बनते हैं; अगर ऐसे शब्द न हों, तो ccam task को standard input से पढ़ता है, जैसे दूसरी लाइन में। Claude का आख़िरी जवाब standard output पर जाता है, और `ccam:` से शुरू होने वाली लाइनें standard error पर जाती हैं, जिनमें अकाउंट और session का नाम होता है:

```console
$ ccam agent "summarize what internal/usage does"
ccam: agent runs as work (12% of its 5 hours used); session 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
internal/usage looks up the 5-hour and weekly usage of every account …
ccam: agent finished as work; follow up with: ccam agent --resume 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

`--json` इसकी जगह `{account, session_id, result, is_error, accounts}` प्रिंट करता है, जिसमें `accounts` उन सभी अकाउंट्स की सूची है जिनसे task चला।

Exit codes: claude का अपना code (agent पूरा होने पर `0`); जब बुलाने वाले अकाउंट के अलावा किसी अकाउंट में गुंजाइश न हो (`--pane` के साथ, जब किसी भी अकाउंट में न हो), तो `75` (`EX_TEMPFAIL`); और दूसरी त्रुटियों के लिए `1`, जैसे जब कोई agent दूसरा agent शुरू करने की कोशिश करे।

**Team और Enterprise सीटें।** `ccam agent` अकाउंट ख़ुद चुनता है। एक ही Claude Team या Enterprise संगठन के भीतर यह task किसी दूसरी सीट पर चलाता है, और यह Anthropic की शर्तों का उल्लंघन हो सकता है। इस पर भरोसा करने से पहले [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) पढ़ें और अपने संगठन और Anthropic से पूछ लें।

### मॉडल चुनना

```sh
ccam agent --model opus -- "-v breaks the parser: find out why"
```

`--model` तय करता है कि agent किस मॉडल से चलेगा, और तब अकाउंट चुनते समय उस मॉडल की साप्ताहिक विंडो भी गिनी जाती है। इसके बिना agent अकाउंट का डिफ़ॉल्ट मॉडल इस्तेमाल करता है। अगर task `-` से शुरू होता है, तो उसे `--` के बाद लिखें, ताकि ccam उसे विकल्प न समझे।

### उसी agent को आगे का काम देना

```sh
ccam agent --resume 7f3c9a2e-… "now add a test for it"
```

`--resume <id>` किसी पिछले agent की बातचीत को एक नए task के साथ आगे बढ़ाता है। id वही session है जिसका नाम agent की पहली और आख़िरी `ccam:` लाइन में आता है। ccam यह नया task उसी फ़ोल्डर में चलाता है जिसमें agent चला था। अकाउंट वही रहता है जिसने उसे चलाया था, अगर उसमें अब भी गुंजाइश हो; नहीं तो ccam कोई दूसरा अकाउंट लेता है ([यह कैसे काम करता है](#how-it-works), चरण 5)।

### task चलाने वाला अकाउंट बदलना

```sh
ccam agent --strategy expiring "…"
ccam agent --wait=1h "…"
```

`ccam agent` अकाउंट उसी तरह चुनता है जैसे [`ccam pick`](/features/pick) चुनता है, और वही विकल्प लेता है:

- `--max-usage <1-100>`: जिन अकाउंट्स का उपयोग इस मान से कम है, वे पहले आते हैं। इसके बिना `auto_max_usage` लागू होता है, और वह भी न हो, तो 100।
- `--strategy headroom|expiring|expiring-weekly|balance`: [चुनने का नियम](/docs/account-selection#choosing-by-usage)। इसके बिना `auto_strategy` लागू होता है, और वह भी न हो, तो `headroom`।
- `--cross-org`: दूसरे संगठनों के अकाउंट्स से भी task चलाने देता है। इसके बिना `cross_org` तय करता है, और जब तक आप इसे सेट न करें, यह बंद रहता है।
- `--wait[=<duration>]`: जब किसी भी अकाउंट में गुंजाइश न हो, तो exit code 75 के साथ बाहर निकलने की जगह तब तक इंतज़ार करता है जब तक उनमें से पहला अकाउंट रीसेट न हो जाए: ज़्यादा से ज़्यादा 5 घंटे, या उतनी देर जितनी आप `=` के बाद दें, जैसे दूसरी लाइन में।

### चुनाव पहले से देखना

```sh
ccam --dry-run agent "…"
```

`--dry-run` बताता है कि ccam कौन-सा अकाउंट चुनता और कौन-सी कमांड चलाता, पर कमांड चलाता नहीं।

### पूरी योजना दूसरे अकाउंट्स पर चलाना

ccam plugin का skill `/ccam:agent-driven-development` implementation plan को उसी तरह चलाता है जैसे superpowers की subagent-driven development: हर task के लिए एक implementer, हर task के बाद एक review और आख़िर में एक व्यापक review। फ़र्क़ यह है कि यह इन सबको `ccam agent` से शुरू करता है, इसलिए योजना का उपयोग session के अपने अकाउंट की जगह आपके दूसरे अकाउंट्स पर बँटता है। review में जो मिलता है उसे ठीक कराने के लिए यह उसी agent को `--resume` से आगे का काम देता है, ताकि agent की बातचीत बनी रहे। जब किसी भी अकाउंट में गुंजाइश न हो (exit code 75), तो यह उस एक काम को session के अपने subagent से करवाता है। plugin को [Claude Code के लिए plugin](/docs/install#claude-code-plugin) में बताए तरीक़े से इंस्टॉल करें, या पहले से है तो [उसे अपडेट करें](/docs/skills#3-update-or-remove)।

### agents पर नज़र रखना

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

`ccam agent --list` पिछले 24 घंटों के agents दिखाता है, और ऐसा कोई भी agent जो अब भी चल रहा हो, चाहे वह कितनी भी देर पहले शुरू हुआ हो। सूची नए से पुराने के क्रम में होती है और हर agent की ये चीज़ें दिखाती है: अकाउंट, स्थिति, कब शुरू हुआ और उसका task, जो आपके दिए task की पहली लाइन है और 80 अक्षरों पर कटी होती है।

```console
$ ccam agent --list
Account  State               Started  Task
work     running pane w1:p4  3m ago   Task 4: add the --list flag to ccam agent
work     running             8m ago   Review task 3: spec compliance and code quality
side     moved               12m ago  Review task 3: spec compliance and code quality → work
side     done                42m ago  Task 3: record the title and the caller session
work     failed              1h ago   Task 2: print the agent state in a table
```

स्थितियाँ ये हैं:

- `starting`: `--pane` से शुरू किया गया agent अपना Claude Code pane में खोल रहा है और अभी task पर नहीं लगा।
- `running`: agent काम कर रहा है। herdr pane या Herdr ऐप के टर्मिनल में चलने वाले agent की स्थिति के बाद `pane <id>` दिखता है, जैसे ऊपर की पहली लाइन में।
- `waiting`: उसका अकाउंट उपयोग सीमा तक पहुँच गया और किसी दूसरे अकाउंट में गुंजाइश नहीं है, इसलिए वह किसी अकाउंट के रीसेट होने का इंतज़ार करता है (`--wait`)।
- `done`: agent पूरा हो गया।
- `failed`: वह त्रुटि के साथ रुका, या आगे चलाने के लिए कोई अकाउंट नहीं बचा।
- `moved`: उसका अकाउंट उपयोग सीमा तक पहुँच गया और बातचीत किसी दूसरे अकाउंट से आगे बढ़ी। task वाला कॉलम `→ <account>` पर ख़त्म होता है, और जो run आगे चलता है वह अपनी अलग लाइन होता है, जैसे ऊपर की दूसरी `work` लाइन।
- `stopped`: run को बीच में रोका गया, या उसके `ccam agent` को kill कर दिया गया।

`--session <id>` सूची को सिर्फ़ उन agents तक सीमित करता है जो उस Claude Code session ने शुरू किए, चाहे कितनी भी देर पहले, और इसे एक से ज़्यादा बार दिया जा सकता है; `$CLAUDE_CODE_SESSION_ID` उस session का id है जो कमांड चला रहा है। कोई agent न हो, तो यह `No agents for this session.` प्रिंट करता है, और `--session` के बिना `No agents in the last 24 hours.` प्रिंट करता है। `--json` objects की एक सूची प्रिंट करता है (कोई agent न हो तो `[]`), जिसकी keys `session_id`, `account`, `caller`, `caller_session`, `title`, `cwd`, `state`, `moved_to`, `follows`, `pane`, `started_at` और `ended_at` हैं (आख़िरी key तब ख़ाली रहती है जब agent चल रहा हो या इंतज़ार कर रहा हो, या उसे kill किया गया हो)। `follows` उस run का session id है जिसे यह run आगे बढ़ाता है: वह run जिससे यह उपयोग सीमा पर आगे गया, या जिसे `--resume` ने बताया; पहले run के लिए यह ख़ाली रहती है। `pane`, `--pane` से शुरू किए गए agent का herdr pane या Herdr ऐप का टर्मिनल है, और बाक़ी सबके लिए ख़ाली रहती है:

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

Claude Code के अंदर `ccam-agents` plugin इसी session की यह सूची बातचीत के बगल के pane में tree के रूप में दिखाता है, जिसमें Claude Code के अपने subagents भी होते हैं और जो run किसी दूसरे को आगे बढ़ाता है वह उसके नीचे आता है; स्टेटस लाइन में चल रहे agents की संख्या दिखती है; [Agents pane](/docs/install#agents-pane) देखें।

## herdr में

[herdr](https://github.com/ogulcancelik/herdr) coding agents के लिए एक टर्मिनल multiplexer है, और Herdr ऐप उन्हें चलाने के लिए एक डेस्कटॉप ऐप है ([ccam के साथ herdr और Herdr ऐप इस्तेमाल करना](/guides/herdr))। herdr के pane या Herdr ऐप के टर्मिनल में चल रहे Claude Code session से `--pane` agent को आपके pane के बगल में नए pane में (Herdr ऐप में आपके session के नीचे एक सहायक टर्मिनल में) interactive Claude Code के रूप में चलाता है, ताकि आप उसे काम करते देख सकें और उसके permission prompts का जवाब दे सकें:

```sh
ccam agent --pane "review the parser change; reply with what is wrong"
ccam agent --pane --json < task.md
```

pane बिना focus लिए खुलता है, और herdr का sidebar उसे `claude · <account> · agent` नाम देता है; इसके लिए [ccam-herdr plugin](/guides/herdr) की ज़रूरत नहीं है। उसी session के और agents सबसे नए खुले agent pane के नीचे जुड़ते जाते हैं, इसलिए आपका अपना pane सिर्फ़ एक बार संकरा होता है। Herdr ऐप में sidebar agent को उसके अकाउंट के नाम वाली एक सहायक पंक्ति के रूप में दिखाता है, और उसे काम करते देखने के लिए आप उस पंक्ति पर क्लिक करते हैं। standard error की लाइनें pane का नाम बताती हैं:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as side in herdr pane w1:p4; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in pane w1:p4 is waiting for you
The change drops the last token of every line …
ccam: agent finished as side; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

दूसरी लाइन तब आती है जब agent किसी permission prompt पर रुकता है, और तीसरी agent का आख़िरी जवाब है। Herdr ऐप में पहली दो लाइनें pane की जगह टर्मिनल का नाम बताती हैं।

- **अकाउंट।** ccam इसे उसी तरह चुनता है जैसे [`ccam pick`](/features/pick) चुनता है, ऊपर बताए वही विकल्पों के साथ, और बुलाने वाले session का अकाउंट भी उम्मीदवार होता है। जब वही चुना जाता है, तो standard error में `(this session's account)` आता है। उसी Claude अकाउंट में लॉग इन दूसरे फ़ोल्डर अब भी बाहर रहते हैं, और दूसरे संगठन भी, जब तक आप `--cross-org` न दें। `--pane` के बिना `ccam agent` अब भी बुलाने वाले अकाउंट से कभी नहीं चलता। agent को बुलाने वाले session का permission mode और effort मिलता है, इससे ज़्यादा कुछ नहीं, जैसा [नीचे](#how-it-works) बताया है।
- **Permission prompts।** इनका जवाब आप pane में देते हैं। जब agent किसी पर रुकता है, तो herdr यह notification दिखाता है: `ccam: agent on <account> needs you`, और ccam `ccam: the agent in pane <pane> is waiting for you` प्रिंट करता है। Herdr ऐप notification दिखाने की जगह टर्मिनल के टैब को ऐसा चिह्नित करता है कि उसे आपकी ज़रूरत है। agent को बुलाने वाला Claude Code आपकी जगह जवाब नहीं देता।
- **task के बारे में सवाल।** agent AskUserQuestion टूल के बिना चलता है, इसलिए ऐसा सवाल वह अपने जवाब में लिख देता है, जो नतीजे के रूप में बुलाने वाले session के पास लौटता है। वह session `--resume` से जवाब देता है।
- **जब यह ख़त्म होता है।** ccam agent का turn ख़त्म होने का इंतज़ार करता है, फिर agent का Claude Code बंद कर देता है; agent को रोकने के लिए pane में Esc दबाना ख़त्म होना नहीं है, इसलिए ccam उसके अगले जवाब का इंतज़ार करता रहता है। pane खुला रहता है और उसमें ccam की एक लाइन दिखती है कि agent कैसे ख़त्म हुआ, फिर agent का आख़िरी जवाब। output वही है जो `--pane` के बिना होता है, और `--json` में pane भी जुड़ जाता है: `{account, session_id, result, is_error, accounts, pane}`। Herdr ऐप में ccam टर्मिनल को तब हटा देता है जब agent जवाब दे चुका हो, या उपयोग सीमा पर आगे बढ़ चुका हो, और विफल या रोके गए run के बाद उसे रहने देता है, ताकि आप टर्मिनल में वजह पढ़ सकें।
- **आगे का काम देना।** `ccam agent --pane --resume <id> "<follow-up>"` बातचीत को उसी pane में फिर खोलता है, अगर वह pane अब भी खुला हो और उसका shell prompt पर हो। अगर आपने pane बंद कर दिया हो या उसमें कोई दूसरा प्रोग्राम चला दिया हो, तो ccam उसकी जगह नया pane खोलता है। agent के ख़त्म होने पर ccam herdr का कोई pane बंद नहीं करता। pane से काम हो जाए, तो उसे `herdr pane close <pane>` से बंद करें; ccam सिर्फ़ उन्हीं pane को संभालता है जो उसने खोले। Herdr ऐप आगे के काम के लिए हमेशा नया टर्मिनल खोलता है।
- **उपयोग सीमा पर** बातचीत दूसरे अकाउंट से आगे बढ़ती है, जैसे `--pane` के बिना बढ़ती है: उसी pane में, अगर उसका shell फिर prompt पर लौट आया हो, नहीं तो नए pane में (Herdr ऐप में हमेशा नए टर्मिनल में)। `--wait` से किसी अकाउंट के रीसेट होने का इंतज़ार करने के बाद बातचीत हमेशा नए pane में आगे बढ़ती है, क्योंकि इस बीच आपने पुराना pane इस्तेमाल किया हो सकता है।
- **जब pane ccam शुरू न कर पाए (herdr)।** ccam agent को pane के shell में एक छोटी `ccam` कमांड टाइप करके शुरू करता है, इसलिए `ccam` उस shell के `PATH` में होना चाहिए। अगर pane उसे शुरू नहीं करता, तो ccam इस run के लिए खोला गया pane बंद कर देता है (जो pane `--resume` ने दोबारा इस्तेमाल किया था, वह खुला रहता है), standard error पर वजह बताता है और task को background में चला देता है। अगर ccam pane में शुरू हो गया पर herdr agent के Claude Code को पहचानता नहीं, तो ccam उसे रोक देता है, pane बंद कर देता है और `1` के साथ बाहर निकलता है। अगर pane में ccam, Claude Code चलने से पहले ही विफल हो गया, जैसे `claude` नहीं मिला, तो pane उस त्रुटि के साथ खुला रहता है और ccam `1` के साथ बाहर निकलता है। Herdr ऐप ccam को उसके पूरे path से शुरू करता है, बिना shell के, इसलिए वहाँ ccam का किसी PATH में होना ज़रूरी नहीं। उसकी विफलताएँ उन्हीं तरीक़ों से ख़त्म होती हैं: जिस टर्मिनल ने ccam शुरू नहीं किया, उसे हटा दिया जाता है और task background में चलता है, और जिस टर्मिनल में ccam या Claude Code विफल हुआ, वह आपके पढ़ने के लिए रहता है।
- **herdr के बाहर और Windows पर।** herdr के pane और Herdr ऐप के टर्मिनल के बाहर `--pane` `2` के साथ बाहर निकलता है। Windows पर यह agent को background में चलाता है और standard error पर यह बता देता है, क्योंकि वहाँ Claude Code को सिर्फ़ kill करके ही ख़त्म किया जा सकता है।

[ccam plugin](/docs/install#claude-code-plugin) इंस्टॉल हो, तो उसका skill और `/ccam:agent-driven-development` जब भी Claude Code herdr या Herdr ऐप के अंदर चलता है, अपने शुरू किए agents में `--pane` जोड़ देते हैं, और काम पूरा होने पर अपने खोले herdr pane बंद कर देते हैं (Herdr ऐप का टर्मिनल ccam ख़ुद हटा देता है)। plugin पहले से है तो [उसे अपडेट करें](/docs/skills#3-update-or-remove)।

## यह कैसे काम करता है

1. **बुलाने वाला अकाउंट शामिल नहीं होता।** जिस अकाउंट से `ccam agent` बुलाया गया है (ccam से शुरू हुए session का अकाउंट, नहीं तो वह अकाउंट जिसके फ़ोल्डर का नाम `CLAUDE_CONFIG_DIR` में है, वह भी न हो तो वह अकाउंट जो इस फ़ोल्डर में शुरू होता है), वह agent कभी नहीं चलाता (सिवाय [`--pane`](#in-herdr) के)। उसी Claude अकाउंट में लॉग इन कोई दूसरा फ़ोल्डर भी नहीं चलाता, क्योंकि वह उसी की सीमाएँ साझा करता है। जब तक `--cross-org` कुछ और न कहे, agent बुलाने वाले अकाउंट के [संगठन](/docs/account-selection#staying-in-one-organization) में ही रहता है।
2. **चुनाव `ccam pick` की तरह होता है।** ccam उपयोग उसी तरह पता करता है जैसे [`ccam pick`](/features/pick) करता है, और जब तक काफ़ी अकाउंट्स में गुंजाइश है, एक-दूसरे से 2 मिनट के भीतर शुरू हुए agents को अलग-अलग अकाउंट मिलते हैं।
3. **यह session की अनुमतियों से चलता है, उससे ज़्यादा कभी नहीं।** `claude -p` में किसी टूल को अनुमति देने के लिए कोई मौजूद नहीं होता, इसलिए agent को वही permission mode और effort मिलता है जो उसे बुलाने वाले session का है। टर्मिनल से चलाने पर Claude Code का डिफ़ॉल्ट mode और आपकी सेटिंग्स के permission नियम लागू होते हैं। `ccam agent` में ऐसा कोई विकल्प नहीं है जो इससे ज़्यादा अनुमति दे।
4. **उपयोग सीमा पर बातचीत दूसरे अकाउंट पर चली जाती है।** जब agent का अकाउंट अपनी सीमा तक पहुँचता है, तो ccam सीमा को उसी तरह दर्ज करता है जैसे [plugin का hook](/features/usage#the-limit-record) करता, और वही बातचीत सबसे ज़्यादा गुंजाइश वाले अकाउंट से जारी रखता है: Claude Code बातचीत को वहाँ कॉपी करता है (`--resume <file> --fork-session`), और पहला संदेश यह होता है: "Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete." ccam हर अकाउंट को एक ही बार आज़माता है।
5. **agent की हर बातचीत दर्ज होती है:** `~/.local/state/ccam/agent/<session id>.json` में (30 दिन तक): अकाउंट, फ़ोल्डर, task का title, उसे बुलाने वाला अकाउंट और Claude Code session, उसकी स्थिति, वह session जिसे वह आगे बढ़ाता है (`follows`, जब वह किसी दूसरे run से आगे चलता है), वह herdr pane या Herdr ऐप का टर्मिनल जिसमें वह चलता है (`--pane`), और वह कब शुरू और ख़त्म हुआ। agent के चलते समय उसका `ccam agent` रिकॉर्ड के बगल में एक lock फ़ाइल, `<session id>.lock`, पकड़े रखता है; `--list` इसी से पहचानता है कि agent चल रहा है या kill हो चुका है, और वह agent का output नहीं पढ़ता। `--resume <id>` उसे उसी फ़ोल्डर में आगे बढ़ाता है: अगर चलाने वाले अकाउंट में अब भी गुंजाइश हो, तो उसी से; नहीं तो किसी दूसरे अकाउंट से। [`ccam next --continue`](/features/next) agents की बातचीत को छोड़ देता है, इसलिए वह आपकी अपनी बातचीत ही जारी रखता है।

## सुरक्षा और विशेष स्थितियाँ

- कोई agent अपने agents शुरू नहीं कर सकता: ccam उस पर `CCAM_AGENT=1` का निशान लगाता है, और वहाँ `ccam agent` चलने से मना कर देता है।
- `ccam agent` को रोकने पर (Ctrl+C से, किसी signal से, या Claude Code के कमांड को बीच में रोकने पर) agent भी रुक जाता है। `--pane` के साथ इससे agent का Claude Code बंद हो जाता है और उसका pane या टर्मिनल खुला रह जाता है।
- agent को वह बातचीत नहीं दिखती जिससे उसे बुलाया गया, सिर्फ़ उसका task दिखता है।
- एक ही समय पर एक ही फ़ाइलें बदलने वाले agents एक-दूसरे का काम मिटा देते हैं। हर agent को task का अलग हिस्सा या अलग git worktree दें।
- जब बुलाने वाला session किसी दूसरे अकाउंट पर चला जाता है ([`auto_switch`](/features/auto-switch)), तो उसके शुरू किए agents भी उसके साथ रुक जाते हैं। उनकी बातचीत बनी रहती है: `--resume <id>` उसे आगे बढ़ाता है।
- `agent` एक कमांड का नाम है, इसलिए किसी नए अकाउंट का नाम `agent` नहीं रखा जा सकता; इस नाम का पहले से मौजूद अकाउंट अब भी `ccam run agent` से शुरू होता है।

## संबंधित

- [ccam अकाउंट कैसे चुनता है](/docs/account-selection)
- [स्क्रिप्ट के लिए अकाउंट चुनना](/features/pick)
- [सीमा पर काम जारी रखना](/features/next)
- [हर अकाउंट के background sessions](/features/agents)
