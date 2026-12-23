---
title: "ఆటోమేటిక్ ఖాతా మార్పు"
description: "auto_switch ఆన్‌లో ఉంటే, వినియోగ పరిమితి దగ్గర ఆగిన Claude Code సెషన్‌ను ccam అవకాశం ఉన్న మీ మరో ఖాతాకు తరలించి, సంభాషణను అక్కడ కొనసాగిస్తుంది."
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

`auto_switch = true` పెడితే (Linux, macOS), Claude Code ఒక సెషన్‌ను వినియోగ పరిమితి దగ్గర ఆపినప్పుడు ccam దాన్ని తానే మరో ఖాతాకు తరలిస్తుంది; మీరు ఏ కమాండ్ ఇవ్వకుండానే సంభాషణ అక్కడ కొనసాగుతుంది. ఇది డిఫాల్ట్‌గా ఆఫ్‌లో ఉంటుంది, ఇంకా ప్రయోగ దశలో ఉంది; దీన్ని ఆన్ చేస్తే మీ ప్లాన్ నిబంధనలను ఉల్లంఘించినట్టు కావచ్చు ([కింద](#anthropic-s-terms) చూడండి). ఇది ఆఫ్‌లో ఉంటే `ccam next --continue` లేదా `/ccam:switch` తో మీరే ఖాతా మారాలి ([పరిమితి వచ్చినప్పుడు కొనసాగించడం](/features/next)).

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**Team, Enterprise సీట్లు.** Team, Enterprise సీట్లలో `auto_switch` మీ పనిని అదే సంస్థలోని మరో సీటుకు తరలిస్తుంది. ఇది Anthropic నిబంధనలకు విరుద్ధం కావచ్చు. దీనిపై ఆధారపడే ముందు [తరచుగా అడిగే ప్రశ్నలు](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) చదవండి, మీ సంస్థను, Anthropic ను అడిగి నిర్ధారించుకోండి.

## ఆన్ చేయడం

1. ప్రతి ఖాతాలో [ccam ప్లగిన్](/docs/install#claude-code-plugin) ఆన్ చేయండి. Claude Code 2.1.214 లేదా తర్వాతి వెర్షన్ వాడండి; ఈ వెర్షన్ నుంచే Claude Code తన ప్రాసెస్ ID ని (`CLAUDE_PID`) ప్లగిన్ హుక్‌కు అందిస్తుంది.
2. [డాష్‌బోర్డ్](/features/dashboard) లో Settings ట్యాబ్ తెరిచి, `auto_switch` ను ఎంచుకుని, `Enter` నొక్కి నిర్ధారించండి; లేదా `config.toml` పైభాగంలో, మొదటి `[[group]]`, `[[profile]]` లేదా `[[folder]]` కంటే ముందు, ఈ సెట్టింగ్‌ను మీరే చేర్చండి:

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. కొత్త సెషన్‌లను ccam తోనే ప్రారంభించండి: `ccam <name>` తో, షార్ట్‌కట్‌తో లేదా డాష్‌బోర్డ్ నుంచి. `auto_switch` [రిలేను](/features/next#relay) కూడా ఆన్ చేస్తుంది. దాంతో ccam తన స్థానంలో Claude Code ను నడపకుండా, ప్రతి ఇంటరాక్టివ్ సెషన్‌తో పాటే నడుస్తూ ఉంటుంది. దీనికి ఒక్కో సెషన్‌కు ఎదురుచూస్తూ ఉండే ఒక ccam ప్రాసెస్ ఖర్చవుతుంది.
4. `ccam doctor` రన్ చేయండి. `auto_switch` ఆన్‌లో ఉన్నంతసేపు ఈ కమాండ్ ccam ప్లగిన్ లేని ఖాతాల గురించి, 2.1.214 కంటే పాత Claude Code వెర్షన్‌ల గురించి హెచ్చరిస్తుంది; సీట్లు ఉంటే Anthropic సీటు నియమాన్ని మళ్లీ గుర్తుచేస్తుంది ([తనిఖీలు](/features/doctor)).

Windows లో ccam ఈ సెట్టింగ్‌ను పట్టించుకోదు, `ccam doctor` ఆ విషయం చెబుతుంది. అక్కడ `relay = true` పెడితే, `/ccam:switch`, `/exit` తో సంభాషణను మరో ఖాతాకు ఇప్పటికీ తరలించవచ్చు.

## పరిమితి వచ్చినప్పుడు ఏం జరుగుతుంది

1. Claude Code ఒక టర్న్‌ను వినియోగ పరిమితి దగ్గర ఆపుతుంది. ప్లగిన్ హుక్ అవకాశం ఉన్న మరో ఖాతాను ఎంచుకుని, Claude Code ను ముగిస్తుంది.
2. సెషన్‌తో పాటు నడుస్తున్న ccam డెస్క్‌టాప్ నోటిఫికేషన్‌లకు మద్దతు ఉన్న టెర్మినల్‌లలో ఇలాంటి నోటిఫికేషన్ చూపిస్తుంది: `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`
3. ccam పై ఉదాహరణలోని మొదటి లైన్‌ను ప్రింట్ చేసి, ఆ సెషన్ కోసం ఎంచుకున్న ఖాతాగా `ccam next --continue` ను రన్ చేస్తుంది. ఆ కమాండ్ మిగతా రెండు లైన్‌లను ప్రింట్ చేసి, రిలే లాగే సెషన్ ఆప్షన్‌లు, అనుమతి మోడ్, effort స్థాయి, ఏజెంట్‌తో Claude Code ను ప్రారంభిస్తుంది.
4. కొత్త సెషన్ ముందే నిర్ణయించిన ఒక సందేశంతో మొదలవుతుంది. తరలింపు మీ తరఫున పంపే సందేశం ఇదొక్కటే (`/ccam:switch` తర్వాత జరిగే తరలింపు ఏదీ పంపదు):

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

సబ్‌ఏజెంట్లు, వర్క్‌ఫ్లోలు, బ్యాక్‌గ్రౌండ్ కమాండ్‌లు పాత సెషన్‌తో పాటే ఆగిపోయాయి కాబట్టి, పరిమితిని చేరింది సబ్‌ఏజెంట్ అయితే దానికి బదులు ఈ సందేశం వస్తుంది:

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

కొత్త ఖాతా కూడా పరిమితిని చేరితే, అక్కడా ఇదే జరుగుతుంది. పరిమితి రికార్డ్‌ల వల్ల ఈ తరలింపులు ఇంకా రీసెట్ కాని ఖాతాకు మళ్లీ వెనక్కి రావు. అందువల్ల ఖాతాలన్నీ నిండిపోతే, సెషన్ చివరి ఖాతాలోనే ఉంటుంది.

మొదలైన తరలింపును ఆపాలంటే, Claude Code మూసుకుంటుండగా Ctrl+C నొక్కండి: ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## ccam సెషన్‌ను ఎప్పుడు తరలిస్తుంది

కింది షరతులన్నీ నెరవేరినప్పుడే ccam సెషన్‌ను తరలిస్తుంది:

1. ccam ఆ సెషన్‌ను [`--no-auto-switch`](#keep-one-session-on-its-account) లేకుండా టెర్మినల్‌లో ప్రారంభించి, దానితో పాటే నడుస్తూ ఉండాలి. `auto_switch` ఆన్ చేశాక మీరు ప్రారంభించే ఇంటరాక్టివ్ సెషన్‌లకు ఇది వర్తిస్తుంది. అంతకుముందు మొదలైన సెషన్‌కు, లేదా పాత ccam కింద మొదలైన సెషన్‌కు వచ్చే నోటిఫికేషన్ చివర ఇలా ఉంటుంది: ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` ఎవరూ పర్యవేక్షించని సెషన్‌లను (`-p` రన్‌లు, బ్యాక్‌గ్రౌండ్ సెషన్‌లు), `claude remote-control` ను, ccam లేకుండా ప్రారంభించిన Claude Code ను ccam ఎప్పుడూ తరలించదు.
2. ఖాతాలో ccam ప్లగిన్ ఆన్‌లో ఉండాలి, Claude Code 2.1.214 లేదా తర్వాతి వెర్షన్ నడుస్తూ ఉండాలి.
3. ఆ ఖాతా 5 గంటల, వారపు, Opus, Sonnet లేదా Fable పరిమితి వల్ల తిరస్కరణకు గురైన రిక్వెస్ట్‌ను, రీసెట్ సమయంతో సహా, Claude Code సంభాషణలో రాసి ఉండాలి.
   - Fable మోడల్ తన వారపు కోటాను వాడేసినప్పుడు Claude Code `You've hit your Fable limit` లేదా `You're out of usage credits` అని చెబుతుంది; తిరస్కరించిన రిక్వెస్ట్‌లో Fable వారం పేరు ఉంటుంది. ఇదే Fable పరిమితి. తర్వాతి ఖాతాకు తన సొంత Fable వారంలో అవకాశం ఉండాలి.
   - ఖర్చు పరిమితి, వేరే ఏ రిక్వెస్ట్‌లోనైనా వినియోగ క్రెడిట్‌లు అయిపోవడం, సంస్థ విధించిన ఆపివేత, సర్వర్ రిక్వెస్ట్‌లను నెమ్మదింపజేయడం, API కీ రేట్ లిమిట్ వల్ల సెషన్ ఎప్పుడూ తరలదు.
   - సబ్‌ఏజెంట్ గానీ వర్క్‌ఫ్లో ఏజెంట్ గానీ చేరిన పరిమితి కూడా లెక్కలోకి వస్తుంది, ప్రధాన సంభాషణ దాని కోసం ఎదురుచూస్తూ మాత్రమే ఉన్నా సరే. అది వారపు Opus, Sonnet లేదా Fable పరిమితి అయితే, ప్రధాన సంభాషణే ఆ మోడల్‌తో నడుస్తుంటేనే సెషన్ తరలుతుంది.
4. ఖాతా ప్లాన్ ఏదో ccam కు తెలిసి ఉండాలి; ఆ వివరం ఖాతా `.claude.json` నుంచి గానీ, `ccam login` నమోదు చేసిన దాని నుంచి గానీ వస్తుంది. తెలియకపోతే నోటిఫికేషన్ చివర `ccam does not know personal's plan, so auto_switch leaves this session.` వస్తుంది.
5. సెషన్ Remote Control కు కనెక్ట్ అయి ఉండకూడదు. మరో ఖాతాగా మారితే, మీరు దాన్ని నడిపే యాప్‌కు సెషన్ మళ్లీ కనెక్ట్ అవ్వదు. అందుకే అలాంటి సెషన్ అక్కడే ఉంటుంది; నోటిఫికేషన్ ఆ విషయం చెబుతుంది.
6. పరిమితి రీసెట్ కావడానికి ఇంకా 15 నిమిషాల కంటే ఎక్కువ సమయం ఉండాలి. అంతకంటే తక్కువ నిరీక్షణ అయితే ccam సెషన్‌ను Claude Code కే వదిలేస్తుంది: `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. పరిమితి వచ్చాక మీరు ఏ ప్రాంప్ట్‌నూ టైప్ చేసి ఉండకూడదు.
8. మరో ఖాతాలో అవకాశం ఉండాలి ([కింద](#which-account-it-moves-to) చూడండి).

## ఏ ఖాతాకు తరలిస్తుంది

[`ccam next --auto`](/docs/account-selection#choosing-by-usage) లాగే ccam కూడా `auto_max_usage`, `auto_strategy`, సంభాషణ మోడల్‌ను బట్టి ఖాతాను ఎంచుకుంటుంది; కానీ మీరు వదిలే ఖాతా రకానికి చెందిన ఖాతాల్లో మాత్రమే: అదే Team లేదా Enterprise సంస్థలోని మరో సీటు, లేదా మరో వ్యక్తిగత ప్లాన్ (Pro లేదా Max). ఇక్కడ `cross_org`, `--cross-org` వర్తించవు. ఆ ఖాతా Claude Code పునరుద్ధరించగల లాగిన్‌తో లాగిన్ అయి ఉండాలి, దాని ప్లాన్ ccam కు తెలిసి ఉండాలి, వినియోగ క్రెడిట్‌లు ఆఫ్‌లో ఉండాలి, Claude Code లో ఈ ఫోల్డర్‌ను నమ్మదగినదిగా ఆమోదించి ఉండాలి. సంభాషణ ఒక ఏజెంట్‌గా నడుస్తుంటే, ఆ ఏజెంట్‌ను కూడా షేర్ చేసుకుని ఉండాలి. ప్రతి షరతూ [ccam ఖాతాను ఎలా ఎంచుకుంటుంది](/docs/account-selection#when-auto-switch-chooses) పేజీలో ఉంది.

[పరిమితి రికార్డ్](/features/usage#the-limit-record) ఉన్న విండోను ccam నిండినదిగానే లెక్కిస్తుంది. గత 2 నిమిషాల్లో వేరే సెషన్ తరలి వెళ్లిన ఖాతా మిగతావాటి తర్వాతే వస్తుంది.

## ఏదీ తరలనప్పుడు

వేరే ఏ ఖాతాలోనూ అవకాశం లేకపోతే ఏదీ తరలదు: Claude Code ఎప్పటిలాగే పరిమితిని చూసుకుంటుంది, అంటే సెషన్‌లోనే ఎదురుచూస్తుంది, లేదా తన ఆప్షన్‌లను చూపిస్తుంది. ఏ ఖాతాలో ముందుగా మళ్లీ అవకాశం వస్తుందో నోటిఫికేషన్ చెబుతుంది, ఉదాహరణకు `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` సీట్లకు అయితే `None of your other accounts in Acme has room now` అని చెబుతుంది.

పైన చెప్పిన చివరి షరతుల వల్ల అవకాశం ఉన్న ఖాతాలన్నీ పక్కకు పోతే, నోటిఫికేషన్ ఆ ఖాతా పేరును, కారణాన్ని చెబుతుంది:

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

సంభాషణ ఒక ఏజెంట్‌గా నడుస్తోందని హుక్ రెండు చోట్ల నుంచి తెలుసుకుంటుంది: `agent` సెట్టింగ్ నుంచి, లేదా Claude Code సంభాషణలో అప్పుడప్పుడు, సెషన్ ముగిసినప్పుడు రాసే, ఏజెంట్ పేరున్న వరుస నుంచి. ఇప్పటిదాకా సెషన్ `--agent` మాత్రమే ఏజెంట్ పేరు చెబుతూ ఉండి, ఎంచుకున్న ఖాతా ఏజెంట్లను షేర్ చేసుకోకపోతే, `ccam next --continue` ఏదీ ప్రారంభించదు, నోట్‌ను అలాగే ఉంచుతుంది. అప్పుడు రెండో డెస్క్‌టాప్ నోటిఫికేషన్ ఇలా చెబుతుంది: ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` స్టాండర్డ్ ఎర్రర్‌లోని ఎర్రర్ సందేశం దీనికి ఇంకా ఇలా చేరుస్తుంది: ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``.

## ఒక సెషన్‌ను దాని ఖాతాలోనే ఉంచడం

తరలింపులో Claude Code మళ్లీ ప్రారంభమవుతుంది, ఆ సమయంలో రన్ అవుతున్న ఏజెంట్లు, వర్క్‌ఫ్లోలు ఆగిపోతాయి. సుదీర్ఘమైన సెక్యూరిటీ స్కాన్ లాంటి, ఒకే ఖాతాలో ఒకే సెషన్‌లో ఉండాల్సిన పని కోసం, సెషన్‌ను `--no-auto-switch` తో ప్రారంభించండి:

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

ఈ ఆప్షన్ ఖాతా పేరుకు ముందు రావాలి, కాబట్టి `ccwork` లాంటి షార్ట్‌కట్ దాన్ని తీసుకోలేదు; దానికి బదులు `ccam --no-auto-switch work` వాడండి. ఇది ఆ సెషన్‌కు మాత్రమే వర్తిస్తుంది: మిగతా వాటికి `auto_switch` ఆన్‌లోనే ఉంటుంది. ఇప్పటికే రన్ అవుతున్న సెషన్‌కు దీన్ని చేర్చలేరు: `/exit` టైప్ చేసి, రెండో కమాండ్‌తో సంభాషణను తిరిగి తెరవండి.

వినియోగ పరిమితి వచ్చినప్పుడు సెషన్ ఉన్న చోటే ఉంటుంది, నోటిఫికేషన్ ఆ విషయం చెబుతుంది: `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` ఆ తర్వాత పరిమితిని Claude Code తానే చూసుకుంటుంది; వెర్షన్ 2.1.234 నుంచి అది సెషన్‌లోనే ఎదురుచూసి, 5 గంటల రీసెట్ తర్వాత కొనసాగుతుంది. అయితే సెషన్ Remote Control కు కనెక్ట్ అయి ఉంటే అలా కొనసాగదు: అప్పుడు రీసెట్ తర్వాత ఒక ప్రాంప్ట్ పంపండి. ccam ఎప్పటిలాగే పరిమితిని నమోదు చేస్తుంది, కాబట్టి అప్పటివరకు ఆటోమేటిక్ ఎంపికలు ఈ ఖాతాను దాటవేస్తాయి.

`/ccam:switch` లేదా `ccam next --continue` తో సంభాషణను మీరే ఇంకా తరలించవచ్చు. `/ccam:switch` తర్వాత రిలే కొత్త ఖాతాలో కూడా సెషన్‌ను `--no-auto-switch` తో ప్రారంభిస్తుంది; `ccam next --continue` అది లేకుండా ప్రారంభిస్తుంది. `--no-auto-switch`, `--fallback` కలిసి పనిచేయవు.

## తరలింపుకు అయ్యే ఖర్చు

- Claude Code మళ్లీ ప్రారంభమవుతుంది; దానికి కొన్ని సెకన్లు పడుతుంది.
- Claude ప్రారంభించిన బ్యాక్‌గ్రౌండ్ షెల్‌లు, డెవ్ సర్వర్లు, ఏజెంట్లు పాత సెషన్‌తో పాటే ఆగిపోతాయి.
- [`ccam next --continue`](/features/next#continue) లోలాగే, కొత్త ఖాతా తన మొదటి జవాబుతో సంభాషణ మొత్తాన్ని మళ్లీ చదువుతుంది; సంభాషణ ఎంత పెద్దదో ccam చెబుతుంది. తరలింపు ఎప్పుడూ [`--brief`](/features/next#brief) ను వాడదు.

## ఇది ఎప్పుడూ చేయనివి

Claude Code పరిమితిని నివేదించకముందు `auto_switch` ఎప్పుడూ ఖాతా మారదు. బ్యాక్‌గ్రౌండ్‌లో మీ వినియోగాన్ని గమనిస్తూ ఉండదు. లాగిన్‌ను కాపీ చేయదు, పునరుద్ధరించదు, ఎవరికీ అందించదు.

## Anthropic నిబంధనలు

Team, Enterprise సీట్లలో `auto_switch` మీ పనిని అదే సంస్థలోని మరో సీటుకు తరలిస్తుంది. Anthropic హెల్ప్ సెంటర్ ఇలా చెబుతుంది: "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (Team ప్లాన్‌లోని ప్రతి సీటును పేరున్న ఒక్క వ్యక్తికే కేటాయిస్తారు, ఆ వ్యక్తి మాత్రమే దాన్ని వాడవచ్చు), "Users can't route their work through another user's account to use that user's remaining usage" (మరో యూజర్‌కు మిగిలిన వినియోగాన్ని వాడుకోవడానికి, యూజర్లు తమ పనిని ఆ యూజర్ ఖాతా గుండా మళ్లించకూడదు) ([Team ప్లాన్‌లు](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); [Enterprise ప్లాన్‌లకు](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0) కూడా ఇదే వర్తిస్తుంది).

వ్యక్తిగత ప్లాన్‌ల (Pro, Max) విషయంలో, పరిమితి వచ్చినప్పుడు మీ సొంత ఖాతాలు ఒకదాని పనిని మరొకటి ఆటోమేటిక్‌గా అందుకోవచ్చో లేదో Anthropic నిబంధనలు చెప్పవు. Anthropic స్పష్టంగా అనుమతిస్తే తప్ప, సేవలను "through automated or non-human means, whether through a bot, script, or otherwise" (బాట్, స్క్రిప్ట్ లేదా మరే విధంగానైనా, ఆటోమేటెడ్ లేదా మనిషి కాని మార్గాల్లో) వాడటాన్ని [వినియోగదారుల నిబంధనలు (Consumer Terms)](https://www.anthropic.com/legal/consumer-terms) నిషేధిస్తాయి; తరలింపు పైన ఉన్న ముందే నిర్ణయించిన సందేశాల్లో ఒకదాన్ని మీ తరఫున పంపుతుంది. నవంబర్ 12, 2026 నుంచి అమలులో ఉన్న [వినియోగ విధానం (Usage Policy)](https://www.anthropic.com/legal/aup) తాను నిషేధించే వాటిలో "Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products" (మా ఉత్పత్తుల్లో ఏర్పాటు చేసిన సామర్థ్యాలు, ఆంక్షలు, రక్షణలను కావాలని దాటవేయడం లేదా వాటికి అడ్డుపడటం) ను కూడా చేర్చింది.

`auto_switch` ఈ నిబంధనలకు లోబడి ఉంటుందని ccam చెప్పడం లేదు. దీన్ని ఆన్ చేయాలో వద్దో మీరే నిర్ణయించుకోవాలి, ఆ రిస్క్ కూడా మీదే: నిబంధనలను ఉల్లంఘించారని Anthropic భావిస్తే, ఒక ఖాతాను గానీ, Team లేదా Enterprise సంస్థ యాక్సెస్‌ను గానీ నిలిపివేయవచ్చు.

## సంబంధిత పేజీలు

- [పరిమితి వచ్చినప్పుడు కొనసాగించడం](/features/next)
- [ccam ఖాతాను ఎలా ఎంచుకుంటుంది](/docs/account-selection)
- [అన్ని ఖాతాల వినియోగం](/features/usage)
- [తనిఖీ చేయడం, సరిచేయడం](/features/doctor)
