---
title: "ఖాతాల మధ్య మారడం"
description: "ccam <name>, ఖాతా నంబర్, ccwork వంటి షార్ట్‌కట్ లేదా డాష్‌బోర్డ్‌తో Claude Code ఏ ఖాతాగానైనా ప్రారంభించండి. ఆర్గ్యుమెంట్‌లు మార్పు లేకుండా claude కు వెళ్తాయి."
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

ఖాతా మారడం అంటే, మీకు కావాల్సిన ఖాతాగా Claude Code ను ప్రారంభించడమే: `ccam work`, `ccam 2`, `ccwork` వంటి షార్ట్‌కట్, లేదా డాష్‌బోర్డ్. పేరు తర్వాత ఉన్నదంతా మార్పు లేకుండా `claude` కు వెళ్తుంది. కాబట్టి మీరు `claude` అని టైప్ చేసే ప్రతిచోటా దీన్ని వాడవచ్చు: టెర్మినల్‌లో, స్క్రిప్ట్‌లో, పైప్‌తో ఇన్‌పుట్ ఇచ్చినప్పుడు. ఒక సెషన్ ముగిసే వరకు తన ఖాతాలోనే ఉంటుంది; సంభాషణను మరో ఖాతాకు తీసుకెళ్లాలంటే [పరిమితి వచ్చినప్పుడు కొనసాగించడం](/features/next) చూడండి.

## ఎలా వాడాలి

### ఖాతాను ప్రారంభించడం

```sh
ccam work
ccam 2
ccam run work
```

`ccam work` Claude Code ను `work` ఖాతాగా ప్రారంభిస్తుంది. `ccam 2` అయితే `ccam list` లో 2వ నంబర్ ఖాతాను ప్రారంభిస్తుంది. `ccam work` కు పూర్తి రూపం `ccam run work`; పేరు లేకుండా `ccam run` ఇస్తే ఫోల్డర్ ఖాతానో, డిఫాల్ట్ ఖాతానో ప్రారంభిస్తుంది ([కింద](#without-an-account-name) చూడండి). ఖాతా పేర్లు `add`, `list`, `run`, `usage` వంటి ccam కమాండ్ పేర్లు కాలేవు, కాబట్టి `ccam <word>` ఎప్పుడూ అయోమయంగా ఉండదు.

### Claude Code కు ఆర్గ్యుమెంట్‌లు పంపడం

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

ఖాతా పేరు తర్వాతి ఆర్గ్యుమెంట్‌లను ccam చదవదు; వాటిని అదే క్రమంలో `claude` కు అందిస్తుంది. అందువల్ల `ccam work --resume` అంటే `work` ఖాతాగా `claude --resume` రన్ చేయడమే, `ccam work --help` Claude Code సహాయాన్ని చూపిస్తుంది. పేరు తర్వాత `--` పెట్టడం ఐచ్ఛికం. స్టాండర్డ్ ఇన్‌పుట్, ఎగ్జిట్ కోడ్, సిగ్నల్‌లు అన్నీ `claude` తో ఉన్నట్టే పనిచేస్తాయి; కాబట్టి పైప్‌తో ఇన్‌పుట్ ఇవ్వవచ్చు, స్క్రిప్ట్‌ల నుంచి రన్ చేయవచ్చు.

ccam తన సొంత ఆప్షన్‌లను ఖాతా పేరుకు ముందు మాత్రమే చదువుతుంది: `--dry-run`, `--fallback` (కింద చూడండి); `auto_switch` ఆన్‌లో ఉన్నప్పుడు [సెషన్‌ను దాని ఖాతాలోనే ఉంచే](/features/auto-switch#keep-one-session-on-its-account) `--no-auto-switch`; మొదటి ఆర్గ్యుమెంట్‌గా ఇస్తే `ccam <version>` ను ప్రింట్ చేసే `-v` లేదా `--version`; `ccam --help` లేదా `ccam run --help` లాగే ccam సహాయాన్ని చూపించే `-h` లేదా `--help`. పేరు తర్వాత ఉన్న ప్రతి ఆర్గ్యుమెంట్ Claude Code కే చెందుతుంది; `--dry-run`, `--help` కూడా.

### షార్ట్‌కట్ కమాండ్‌లు

షార్ట్‌కట్ అంటే ఒక ఖాతా కోసమే ఉన్న సొంత కమాండ్, ఉదాహరణకు `work` కోసం `ccwork`. `ccam add` షార్ట్‌కట్ సృష్టించాలా అని అడుగుతుంది; తర్వాత కావాలంటే `ccam shortcut` తో చేర్చుకోవచ్చు:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

ఆ తర్వాత `ccam work --resume` చేసే పనినే `ccwork --resume` కూడా చేస్తుంది. పేరు మార్చడం, తీసివేయడం, Windows వివరాలు [షార్ట్‌కట్ కమాండ్‌లు](/features/shortcuts) పేజీలో ఉన్నాయి.

### డాష్‌బోర్డ్

స్టాండర్డ్ ఇన్‌పుట్, అవుట్‌పుట్ టెర్మినల్ అయినప్పుడు ఆర్గ్యుమెంట్‌లు లేని `ccam` [డాష్‌బోర్డ్](/features/dashboard) ను తెరుస్తుంది; లేకపోతే `ccam list` ను ప్రింట్ చేస్తుంది. ఖాతా మీదికి వెళ్లి (బాణం కీలతో, లేదా దాని నంబర్ టైప్ చేసి) `Enter` నొక్కితే అది ప్రారంభమవుతుంది. `n` ఎక్కువ అవకాశం ఉన్న ఖాతాను ప్రారంభిస్తుంది; `o` నొక్కితే `--continue`, `--resume` లేదా ఇతర ఆర్గ్యుమెంట్‌లు ఇవ్వవచ్చు. Claude Code ప్రారంభమయ్యే ముందే డాష్‌బోర్డ్ మూసుకుంటుంది, కాబట్టి టెర్మినల్ ముందుగా మామూలు స్థితికి వస్తుంది.

### ఖాతా పేరు లేకుండా

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

మొదటి ఆర్గ్యుమెంట్ `-` తో మొదలై, అది ccam సొంత ఫ్లాగ్ కాకపోతే, ccam మీకోసం ఖాతాను ఎంచుకుని అన్ని ఆర్గ్యుమెంట్‌లనూ Claude Code కు అందిస్తుంది. ప్రస్తుత ఫోల్డర్‌కు [`ccam folder`](/features/folder) తో ఖాతా సెట్ చేసి ఉంటే దాన్నే వాడుతుంది; లేకపోతే డిఫాల్ట్ ఖాతాను వాడుతుంది. డిఫాల్ట్ అంటే `ccam use` తో సెట్ చేసిన ఖాతా, మీరు ఏదీ సెట్ చేయకపోతే అతి చిన్న నంబర్ ఉన్న ఖాతా ([వివరాలు](/docs/account-selection#starting-without-an-account-name)).

`ccam use work` కమాండ్ `work` ను డిఫాల్ట్ ఖాతాగా చేస్తుంది. `ccam folder work ~/code/company` అయితే, డిఫాల్ట్ ఏదైనా సరే, ఆ ఫోల్డర్‌కు, దాని కింది ప్రతి ఫోల్డర్‌కూ `work` నే ఖాతాగా చేస్తుంది.

### ప్రారంభాన్ని ముందుగా చూడటం

```sh
ccam --dry-run work -p "fix the tests"
```

`--dry-run` ఇస్తే ccam తాను రన్ చేయబోయే కమాండ్‌ను ప్రింట్ చేసి, Claude Code ను ప్రారంభించకుండానే నిష్క్రమిస్తుంది. ఇది `ccam --dry-run work`, `ccam run --dry-run work`, `ccam --dry-run` (ఫోల్డర్ ఖాతా లేదా డిఫాల్ట్ ఖాతా కోసం) రూపాల్లో పనిచేస్తుంది. `--dry-run`, `--fallback` ఏ క్రమంలోనైనా రావచ్చు.

డ్రై రన్ షెల్‌లో, Windows లో అయితే PowerShell లో, నేరుగా పేస్ట్ చేయగల ఒకే లైన్‌ను ప్రింట్ చేస్తుంది. ఆ లైన్ మొదట్లో, ప్రారంభ సమయంలో ఎన్విరాన్‌మెంట్‌లో ఏమేం మారుతుందో ఉంటుంది: `CLAUDE_CONFIG_DIR`, `CCAM_PROFILE` ఎప్పుడూ ఉంటాయి; తీసేసే వేరియబుల్‌కు (ఉదాహరణకు పేరెంట్ ప్రాసెస్ నుంచి వచ్చిన `CCAM_RELAY`) `env -u <name>` ఉంటుంది; [API కీ ఖాతా](/features/api) అయితే దాని ఎండ్‌పాయింట్, మోడల్, కీ ఎక్కడి నుంచి వస్తుందో (`ANTHROPIC_API_KEY="$WORK_KEY"`) ఉంటాయి. కీ మాత్రం ఎప్పుడూ ఉండదు:

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

షెల్‌లో `VAR=x cmd` చేసినట్టే, PowerShell లైన్ కూడా పని అయ్యాక వేరియబుల్స్‌ను పాత విలువలకు తెస్తుంది. Claude Code కు కమాండ్ లైన్‌ను `Start-Process` తో అందిస్తుంది, కాబట్టి Windows PowerShell 5.1, PowerShell 7 రెండూ దాన్ని ఒకేలా రన్ చేస్తాయి. ప్రారంభ సమయంలో ఏదైనా వేరియబుల్ ఖాళీ విలువకు సెట్ అయితే, 7.5 కంటే పాత PowerShell అలాంటి వేరియబుల్‌ను తొలగిస్తుందని దాని కింద ఒక `#` లైన్ చెబుతుంది. npm ఇన్‌స్టాల్ చేసిన `claude.cmd` అయితే, ప్రారంభంలో ccam వాడే `cmd.exe` కమాండ్‌నే ఆ లైన్ రన్ చేస్తుంది ([కింద](#safety-and-edge-cases) చూడండి); ప్రారంభంలో ccam తిరస్కరించే ఆర్గ్యుమెంట్ ఉంటే డ్రై రన్ కూడా విఫలమవుతుంది.

### పరిమితి వద్ద మళ్లీ రన్ చేయడం

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback` ఆప్షన్ `-p`, `--print` రన్‌ల కోసమే. ఖాతా వినియోగ పరిమితిని చేరితే, లాగిన్ అయి ఉన్న ఖాతాల్లో ఎక్కువ అవకాశం ఉన్న ఖాతాగా ccam అదే కమాండ్‌ను మళ్లీ రన్ చేస్తుంది; పూర్తయిన రన్ అవుట్‌పుట్‌ను మాత్రమే బయటకు పంపుతుంది ([ఎలా నిర్ణయిస్తుంది](/features/next#run-again-at-the-limit)). `-p` లేకపోతే ccam ఆగిపోయి, `ccam next --auto --continue` ను సూచిస్తుంది.

## ఇది ఎలా పనిచేస్తుంది

ccam వల్ల Claude Code మొదలవడానికి దాదాపు 4 ms అదనంగా పడుతుంది. ccam `~/.config/ccam/config.toml` ను చదివి, ఖాతాను కనుగొని, ఖాతా ఫోల్డర్‌కు, దాని గ్రూప్‌లకు మధ్య లింక్‌లను తనిఖీ చేస్తుంది. గ్రూప్ MCP సర్వర్లను చేర్చి, సెషన్‌ను నమోదు చేసి, తన స్థానంలో `claude` ను నడుపుతుంది; అప్పుడు `CLAUDE_CONFIG_DIR` ఖాతా ఫోల్డర్‌కు, `CCAM_PROFILE` ఖాతా పేరుకు సెట్ అయి ఉంటాయి. `relay` గానీ [`auto_switch`](/features/auto-switch) గానీ ఆన్ చేస్తే తప్ప ccam లో ఏదీ నడుస్తూ ఉండదు. ఒక్కో దశ వివరాలు [ccam ఎలా పనిచేస్తుంది](/docs/how-it-works#starting-claude-code) లో ఉన్నాయి.

### Remote Control

`ccam work rc` (లేదా `ccam work remote-control`) Claude Code Remote Control ను `work` ఖాతాగా ప్రారంభిస్తుంది. Remote Control సెషన్‌లు MCP సర్వర్లను ఖాతా సొంత `.claude.json` నుంచి మాత్రమే చదువుతాయి. అందుకే ఖాతా MCP సర్వర్లను షేర్ చేస్తుంటే, ccam ముందుగా వాటిని అక్కడికి కాపీ చేయమంటారా అని అడుగుతుంది ([ccam తో Remote Control వాడటం](/guides/remote-control)).

## భద్రత, ప్రత్యేక సందర్భాలు

- షెల్‌లో `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` లేదా `ANTHROPIC_AUTH_TOKEN` సెట్ అయి ఉంటే, Claude Code ఖాతా సొంత లాగిన్‌కు బదులు ఆ కీనో టోకెన్‌నో వాడవచ్చు. అందుకే ప్రారంభించే ముందు ccam స్టాండర్డ్ ఎర్రర్‌లో హెచ్చరిస్తుంది (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`). ccam ఆ వేరియబుల్స్‌ను చదువుతుంది తప్ప మార్చదు; [API కీ ఖాతా](/features/api) మాత్రం వాటిని తుడిచేస్తుంది.
- తెలియని పేరు లేదా నంబర్ ఇస్తే `no account "<name>"` అని ఆగిపోయి, `ccam list` ను సూచిస్తుంది. ఒక్క ఖాతా కూడా లేకపోతే, `ccam add <name>` తో ఒకటి జోడించమని ccam అడుగుతుంది.
- షేర్ చేసిన పాత్ మామూలు ఫైల్‌గా మారిపోయినా, తప్పు చోటును సూచిస్తున్నా, ccam `stopped because of share link problems:` అని ఆగి, ఆ సమస్యల జాబితా చూపించి, `ccam doctor --fix` రన్ చేయమని చెబుతుంది. ప్రారంభ సమయంలో ccam డేటాను తరలించదు.
- ఈ ఖాతాతో సంభాషణ చరిత్రను షేర్ చేసుకునే (అదే గ్రూప్‌లోని) మరో Claude Code సెషన్ అదే ఫోల్డర్‌లో నడుస్తుంటే, చరిత్ర కలగలిసిపోవచ్చని ccam హెచ్చరించి `Run anyway? [y/N]` అని అడుగుతుంది. సింబాలిక్ లింక్‌లు చూపే అసలు పాత్‌లతోనే ఫోల్డర్లను పోలుస్తుంది. టెర్మినల్ లేకపోతే (`/dev/null` నుంచి వచ్చే స్టాండర్డ్ ఇన్‌పుట్‌ను కూడా టెర్మినల్ లేనట్టే లెక్కిస్తుంది), లేదా బ్యాక్‌గ్రౌండ్ జాబ్ నుంచి రన్ చేస్తే, హెచ్చరిక చూపించి కొనసాగుతుంది. కొత్త `-p` రన్ తనకంటూ ఒక సంభాషణ మొదలుపెడుతుంది, దానికి హెచ్చరిక రాదు. `--version`, `--help`, సంభాషణ తెరవని `mcp`, `auth`, `plugin` వంటి సబ్‌కమాండ్‌లను అసలు తనిఖీ చేయదు.
- `--dry-run` ఇవన్నీ దాటేస్తుంది: MCP సింక్, కొత్త సర్వర్ నోటీసు, `mcp list` నోట్, చరిత్ర తనిఖీ, సెషన్ మార్కర్, టైటిల్, చివరి వాడకం సమయం; exec కూడా చేయదు. అయినా షేర్ లింక్‌లను తనిఖీ చేస్తుంది, మామూలు ప్రారంభంలాగే లేని లింక్‌ను సృష్టిస్తుంది.
- `work` ఇప్పటికే నడుస్తుండగా `ccam work rc` రన్ చేస్తే, `.claude.json` ను ముట్టుకోకుండా ఆ విషయం చెప్పి, గ్రూప్ సర్వర్లు లేకుండానే Remote Control ను ప్రారంభిస్తుంది; వాటిని కాపీ చేయాలంటే సెషన్ ముగిశాక మళ్లీ రన్ చేయండి. `--dry-run` తో అయితే సందేశం ప్రింట్ చేస్తుంది, కానీ అడగదు, కాపీ చేయదు.
- `mcp_strategy = "sync"` ఉన్నప్పుడు సింక్ విఫలమైతే `ccam: MCP sync failed (launching anyway): …` అని ప్రింట్ చేస్తుంది; Claude Code తన దగ్గర ఇప్పటికే ఉన్న సర్వర్లతో ప్రారంభమవుతుంది.
- Windows లో npm ఇన్‌స్టాల్ చేసిన `claude.cmd` ఫైల్ `cmd.exe` లో నడుస్తుంది. ccam దాని పూర్తి పాత్‌ను, ప్రతి ఆర్గ్యుమెంట్‌నూ కోట్స్‌లో పెడుతుంది, దాంతో `cmd.exe` వాటిలో దేన్నీ తన సొంత సింటాక్స్‌గా (`&`, `%PATH%`) చదవదు. లైన్ బ్రేక్ ఉన్న ఆర్గ్యుమెంట్‌ను ఇలా పంపడం కుదరదు, కాబట్టి ccam దాన్ని తిరస్కరించి, నేటివ్ Claude Code ఇన్‌స్టాల్ చేసుకోమని సలహా ఇస్తుంది.

## సంబంధిత పేజీలు

- [షార్ట్‌కట్ కమాండ్‌లు](/features/shortcuts)
- [ఫోల్డర్ వారీగా ఖాతాలు](/features/folder)
- [డాష్‌బోర్డ్](/features/dashboard)
- [ccam ఎలా పనిచేస్తుంది](/docs/how-it-works)
- [ccam తో Remote Control వాడటం](/guides/remote-control)
- [కమాండ్ రిఫరెన్స్](/docs/commands)
