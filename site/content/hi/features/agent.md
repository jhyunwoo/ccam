---
title: "दूसरे अकाउंट्स पर subagents"
description: "ccam agent, Claude Code के किसी task का एक हिस्सा आपके दूसरे अकाउंट से चलाकर Claude का जवाब लौटाता है, ताकि एक लंबा task कई अकाउंट्स के उपयोग से पूरा हो।"
updated: 2026-12-05
order: 6
translation: machine
sourceHash: "94f5f6eb73bb"
---

Claude Code के अपने subagents उसी अकाउंट से चलते हैं जिससे उन्हें शुरू करने वाला session चल रहा है, इसलिए वे उसी अकाउंट का उपयोग ख़र्च करते हैं। `ccam agent "<task>"` उसी फ़ोल्डर में `claude -p` से कोई task आपके किसी दूसरे अकाउंट से चलाता है और Claude का आख़िरी जवाब प्रिंट करता है। Claude Code के किसी session से बुलाने पर यह ऐसे subagent की तरह काम करता है जो किसी दूसरे अकाउंट का उपयोग ख़र्च करता है। इसलिए session के अपने अकाउंट का उपयोग ख़त्म हो जाने के बाद भी लंबा task चलता रह सकता है।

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

Exit codes: claude का अपना code (agent पूरा होने पर `0`); जब बुलाने वाले अकाउंट के अलावा किसी अकाउंट में गुंजाइश न हो, तो `75` (`EX_TEMPFAIL`); और दूसरी त्रुटियों के लिए `1`, जैसे जब कोई agent दूसरा agent शुरू करने की कोशिश करे।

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
- `--strategy headroom|expiring|balance`: [चुनने का नियम](/docs/account-selection#choosing-by-usage)। इसके बिना `auto_strategy` लागू होता है, और वह भी न हो, तो `headroom`।
- `--cross-org`: दूसरे संगठनों के अकाउंट्स से भी task चलाने देता है। इसके बिना `cross_org` तय करता है, और जब तक आप इसे सेट न करें, यह बंद रहता है।
- `--wait[=<duration>]`: जब किसी भी अकाउंट में गुंजाइश न हो, तो exit code 75 के साथ बाहर निकलने की जगह तब तक इंतज़ार करता है जब तक उनमें से पहला अकाउंट रीसेट न हो जाए: ज़्यादा से ज़्यादा 5 घंटे, या उतनी देर जितनी आप `=` के बाद दें, जैसे दूसरी लाइन में।

### चुनाव पहले से देखना

```sh
ccam --dry-run agent "…"
```

`--dry-run` बताता है कि ccam कौन-सा अकाउंट चुनता और कौन-सी कमांड चलाता, पर कमांड चलाता नहीं।

### पूरी योजना दूसरे अकाउंट्स पर चलाना

ccam plugin का skill `/ccam:agent-driven-development` implementation plan को उसी तरह चलाता है जैसे superpowers की subagent-driven development: हर task के लिए एक implementer, हर task के बाद एक review और आख़िर में एक व्यापक review। फ़र्क़ यह है कि यह इन सबको `ccam agent` से शुरू करता है, इसलिए योजना का उपयोग session के अपने अकाउंट की जगह आपके दूसरे अकाउंट्स पर बँटता है। review में जो मिलता है उसे ठीक कराने के लिए यह उसी agent को `--resume` से आगे का काम देता है, ताकि agent की बातचीत बनी रहे। जब किसी भी अकाउंट में गुंजाइश न हो (exit code 75), तो यह उस एक काम को session के अपने subagent से करवाता है। plugin को [Claude Code के लिए plugin](/docs/install#claude-code-plugin) में बताए तरीक़े से इंस्टॉल करें, या पहले से है तो `/plugin update` चलाएँ।

### agents पर नज़र रखना

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

`ccam agent --list` पिछले 24 घंटों के agents दिखाता है, और ऐसा कोई भी agent जो अब भी चल रहा हो, चाहे वह कितनी भी देर पहले शुरू हुआ हो। सूची नए से पुराने के क्रम में होती है और हर agent की ये चीज़ें दिखाती है: अकाउंट, स्थिति, कब शुरू हुआ और उसका task, जो आपके दिए task की पहली लाइन है और 80 अक्षरों पर कटी होती है।

```console
$ ccam agent --list
Account  State    Started  Task
work     running  3m ago   Task 4: add the --list flag to ccam agent
work     running  8m ago   Review task 3: spec compliance and code quality
side     moved    12m ago  Review task 3: spec compliance and code quality → work
side     done     42m ago  Task 3: record the title and the caller session
work     failed   1h ago   Task 2: print the agent state in a table
```

स्थितियाँ ये हैं:

- `running`: agent काम कर रहा है।
- `waiting`: उसका अकाउंट उपयोग सीमा तक पहुँच गया और किसी दूसरे अकाउंट में गुंजाइश नहीं है, इसलिए वह किसी अकाउंट के रीसेट होने का इंतज़ार करता है (`--wait`)।
- `done`: agent पूरा हो गया।
- `failed`: वह त्रुटि के साथ रुका, या आगे चलाने के लिए कोई अकाउंट नहीं बचा।
- `moved`: उसका अकाउंट उपयोग सीमा तक पहुँच गया और बातचीत किसी दूसरे अकाउंट से आगे बढ़ी। task वाला कॉलम `→ <account>` पर ख़त्म होता है, और जो run आगे चलता है वह अपनी अलग लाइन होता है, जैसे ऊपर की दूसरी `work` लाइन।
- `stopped`: run को बीच में रोका गया, या उसके `ccam agent` को kill कर दिया गया।

`--session <id>` सूची को सिर्फ़ उन agents तक सीमित करता है जो उस Claude Code session ने शुरू किए, चाहे कितनी भी देर पहले, और इसे एक से ज़्यादा बार दिया जा सकता है; `$CLAUDE_CODE_SESSION_ID` उस session का id है जो कमांड चला रहा है। कोई agent न हो, तो यह `No agents for this session.` प्रिंट करता है, और `--session` के बिना `No agents in the last 24 hours.` प्रिंट करता है। `--json` objects की एक सूची प्रिंट करता है (कोई agent न हो तो `[]`), जिसकी keys `session_id`, `account`, `caller`, `caller_session`, `title`, `cwd`, `state`, `moved_to`, `follows`, `started_at` और `ended_at` हैं (आख़िरी key तब ख़ाली रहती है जब agent चल रहा हो या इंतज़ार कर रहा हो, या उसे kill किया गया हो)। `follows` उस run का session id है जिसे यह run आगे बढ़ाता है: वह run जिससे यह उपयोग सीमा पर आगे गया, या जिसे `--resume` ने बताया; पहले run के लिए यह ख़ाली रहती है:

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

Claude Code के अंदर `ccam-agents` plugin इसी session की यह सूची बातचीत के बगल के pane में tree के रूप में दिखाता है, जिसमें Claude Code के अपने subagents भी होते हैं और जो run किसी दूसरे को आगे बढ़ाता है वह उसके नीचे आता है; स्टेटस लाइन में चल रहे agents की संख्या दिखती है; [Agents pane](/docs/install#agents-pane) देखें।

## यह कैसे काम करता है

1. **बुलाने वाला अकाउंट शामिल नहीं होता।** जिस अकाउंट से `ccam agent` बुलाया गया है (ccam से शुरू हुए session का अकाउंट, नहीं तो वह अकाउंट जिसके फ़ोल्डर का नाम `CLAUDE_CONFIG_DIR` में है, वह भी न हो तो वह अकाउंट जो इस फ़ोल्डर में शुरू होता है), वह agent कभी नहीं चलाता। उसी Claude अकाउंट में लॉग इन कोई दूसरा फ़ोल्डर भी नहीं चलाता, क्योंकि वह उसी की सीमाएँ साझा करता है। जब तक `--cross-org` कुछ और न कहे, agent बुलाने वाले अकाउंट के [संगठन](/docs/account-selection#staying-in-one-organization) में ही रहता है।
2. **चुनाव `ccam pick` की तरह होता है।** ccam उपयोग उसी तरह पता करता है जैसे [`ccam pick`](/features/pick) करता है, और जब तक काफ़ी अकाउंट्स में गुंजाइश है, एक-दूसरे से 2 मिनट के भीतर शुरू हुए agents को अलग-अलग अकाउंट मिलते हैं।
3. **यह session की अनुमतियों से चलता है, उससे ज़्यादा कभी नहीं।** `claude -p` में किसी टूल को अनुमति देने के लिए कोई मौजूद नहीं होता, इसलिए agent को वही permission mode और effort मिलता है जो उसे बुलाने वाले session का है। टर्मिनल से चलाने पर Claude Code का डिफ़ॉल्ट mode और आपकी सेटिंग्स के permission नियम लागू होते हैं। `ccam agent` में ऐसा कोई विकल्प नहीं है जो इससे ज़्यादा अनुमति दे।
4. **उपयोग सीमा पर बातचीत दूसरे अकाउंट पर चली जाती है।** जब agent का अकाउंट अपनी सीमा तक पहुँचता है, तो ccam सीमा को उसी तरह दर्ज करता है जैसे [plugin का hook](/features/usage#the-limit-record) करता, और वही बातचीत सबसे ज़्यादा गुंजाइश वाले अकाउंट से जारी रखता है: Claude Code बातचीत को वहाँ कॉपी करता है (`--resume <file> --fork-session`), और पहला संदेश यह होता है: "Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete." ccam हर अकाउंट को एक ही बार आज़माता है।
5. **agent की हर बातचीत दर्ज होती है:** `~/.local/state/ccam/agent/<session id>.json` में (30 दिन तक): अकाउंट, फ़ोल्डर, task का title, उसे बुलाने वाला अकाउंट और Claude Code session, उसकी स्थिति, वह session जिसे वह आगे बढ़ाता है (`follows`, जब वह किसी दूसरे run से आगे चलता है), और वह कब शुरू और ख़त्म हुआ। agent के चलते समय उसका `ccam agent` रिकॉर्ड के बगल में एक lock फ़ाइल, `<session id>.lock`, पकड़े रखता है; `--list` इसी से पहचानता है कि agent चल रहा है या kill हो चुका है, और वह agent का output नहीं पढ़ता। `--resume <id>` उसे उसी फ़ोल्डर में आगे बढ़ाता है: अगर चलाने वाले अकाउंट में अब भी गुंजाइश हो, तो उसी से; नहीं तो किसी दूसरे अकाउंट से। [`ccam next --continue`](/features/next) agents की बातचीत को छोड़ देता है, इसलिए वह आपकी अपनी बातचीत ही जारी रखता है।

## सुरक्षा और विशेष स्थितियाँ

- कोई agent अपने agents शुरू नहीं कर सकता: ccam उस पर `CCAM_AGENT=1` का निशान लगाता है, और वहाँ `ccam agent` चलने से मना कर देता है।
- `ccam agent` को रोकने पर (Ctrl+C से, किसी signal से, या Claude Code के कमांड को बीच में रोकने पर) agent भी रुक जाता है।
- agent को वह बातचीत नहीं दिखती जिससे उसे बुलाया गया, सिर्फ़ उसका task दिखता है।
- एक ही समय पर एक ही फ़ाइलें बदलने वाले agents एक-दूसरे का काम मिटा देते हैं। हर agent को task का अलग हिस्सा या अलग git worktree दें।
- जब बुलाने वाला session किसी दूसरे अकाउंट पर चला जाता है ([`auto_switch`](/features/auto-switch)), तो उसके शुरू किए agents भी उसके साथ रुक जाते हैं। उनकी बातचीत बनी रहती है: `--resume <id>` उसे आगे बढ़ाता है।
- `agent` एक कमांड का नाम है, इसलिए किसी नए अकाउंट का नाम `agent` नहीं रखा जा सकता; इस नाम का पहले से मौजूद अकाउंट अब भी `ccam run agent` से शुरू होता है।

## संबंधित

- [ccam अकाउंट कैसे चुनता है](/docs/account-selection)
- [स्क्रिप्ट के लिए अकाउंट चुनना](/features/pick)
- [सीमा पर काम जारी रखना](/features/next)
- [हर अकाउंट के background sessions](/features/agents)
