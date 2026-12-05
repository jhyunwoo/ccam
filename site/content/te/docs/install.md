---
title: "ccam ఇన్‌స్టాల్ చేయడం"
metaTitle: "Linux, macOS, Windows లో ccam ఇన్‌స్టాల్ చేయడం"
description: "Linux, macOS, Windows లో ccam ను ఒకే కమాండ్‌తో, .deb ప్యాకేజీతో లేదా go install తో ఇన్‌స్టాల్ చేసి ccam update తో అప్‌డేట్ చేయండి. ముందు Claude Code ఉండాలి."
updated: 2026-12-04
order: 1
translation: machine
sourceHash: "c014ef268f76"
---

ccam మీకోసం Claude Code ను ప్రారంభిస్తుంది. కాబట్టి ముందుగా [Claude Code](https://docs.claude.com/en/docs/claude-code/overview) ఇన్‌స్టాల్ చేసి, `claude --version` పనిచేస్తోందో చూసుకోండి.

Linux లేదా macOS లో టెర్మినల్ తెరిచి ఇది రన్ చేయండి:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

ఈ స్క్రిప్ట్ మీ సిస్టమ్‌కు తగిన రిలీజ్‌ను డౌన్‌లోడ్ చేసి, దాని SHA-256 చెక్‌సమ్‌ను సరిచూసి, `ccam` ను `~/.local/bin` లో పెడుతుంది. మీరు తర్వాత ఎంచుకునే `ccwork` వంటి షార్ట్‌కట్ కమాండ్‌లను కూడా ccam ఇదే ఫోల్డర్‌లో సృష్టిస్తుంది. ఈ ఫోల్డర్ మీ `PATH` లో లేకపోతే, `~/.bashrc` లేదా `~/.zshrc` లో చేర్చాల్సిన లైన్‌ను స్క్రిప్ట్ ప్రింట్ చేస్తుంది.

Windows లో అయితే PowerShell లో ఇది రన్ చేయండి:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

ఇది `ccam_windows_<arch>.zip` ను డౌన్‌లోడ్ చేసి, SHA-256 చెక్‌సమ్‌ను సరిచూసి, `ccam.exe` ను `%USERPROFILE%\.local\bin` లో పెడుతుంది. Claude Code ఇన్‌స్టాలర్ `claude.exe` ను పెట్టేది కూడా ఇదే ఫోల్డర్‌లో. ఈ ఫోల్డర్ మీ యూజర్ `PATH` లో ఇంకా లేకపోతే స్క్రిప్ట్ దాన్ని చేరుస్తుంది; `%USERPROFILE%\bin` వంటి ఎంట్రీలను మాత్రం అలాగే ఉంచుతుంది. ఆ తర్వాత కొత్త టెర్మినల్ తెరవండి.

## మద్దతు ఉన్న సిస్టమ్‌లు

- x86-64, ARM64 లపై Linux: Ubuntu, Debian, Fedora, Arch, Alpine తో పాటు ఇతర డిస్ట్రిబ్యూషన్లు. బైనరీ స్టాటిక్‌గా ఉంటుంది, దానికి ఎలాంటి డిపెండెన్సీలూ అక్కర్లేదు.
- Apple silicon, Intel లపై macOS.
- x86-64, ARM64 లపై Windows 10, 11. PowerShell, Windows Terminal, Git Bash లలో ఏదైనా వాడవచ్చు:
  - షేర్ చేసిన ఫోల్డర్లు Developer Mode లేకుండానే పనిచేస్తాయి.
  - షేర్ చేసిన ఫైళ్లకు (`settings.json`, `CLAUDE.md`, `history.jsonl`) Developer Mode (Settings > System > For developers) కావాలి. Windows లో ఫైళ్లకు లింక్‌లు సృష్టించే అనుమతి ఆ మోడ్‌కు, లేదా అడ్మినిస్ట్రేటర్‌కు మాత్రమే ఉంటుంది. వివరాలకు [Windows లో షేరింగ్](/features/share#on-windows) చూడండి.
  - Developer Mode లేకపోతే మొదటి `ccam add` కమాండ్ `default` గ్రూప్‌ను MCP సర్వర్లు, ఎక్స్‌టెన్షన్లతో మాత్రమే సృష్టిస్తుంది. Developer Mode ఆన్ చేశాక మిగతావాటిని ఎలా చేర్చాలో కూడా చెబుతుంది.
- WSL లోపల ccam మామూలు Linux సిస్టమ్‌లో లాగానే పనిచేస్తుంది.

## ఇన్‌స్టాల్ చేయడానికి ఇతర మార్గాలు

**Debian, Ubuntu ప్యాకేజీ.** [రిలీజ్‌ల పేజీ](https://github.com/jhyunwoo/ccam/releases) నుంచి `ccam_<version>_linux_amd64.deb` డౌన్‌లోడ్ చేసి ఇలా ఇన్‌స్టాల్ చేయండి:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

ఈ ప్యాకేజీ `/usr/bin/ccam` ను ఇన్‌స్టాల్ చేస్తుంది.

**సోర్స్ నుంచి.** Go 1.26 గానీ అంతకంటే కొత్త వెర్షన్ గానీ ఉంటే:

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

రిలీజ్ ట్యాగ్‌ను (`@latest` లేదా `@vX.Y.Z`) ఇన్‌స్టాల్ చేస్తే ccam ఆ వెర్షన్‌నే చూపిస్తుంది. `ccam update`, డాష్‌బోర్డ్ చూపించే అప్‌డేట్ ఆఫర్ రెండూ పనిచేస్తాయి. `@main` నుంచి గానీ, ట్యాగ్ తర్వాత కమిట్‌లు ఉన్న లోకల్ చెక్‌అవుట్ నుంచి గానీ చేసిన బిల్డ్ తన వెర్షన్‌ను `dev` అని చూపిస్తుంది. మీరు `--version` ఇస్తే తప్ప, అలాంటి బిల్డ్‌ను `ccam update` అప్‌డేట్ చేయదు.

**ఒక నిర్దిష్ట వెర్షన్.** `CCAM_VERSION` సెట్ చేయండి:

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## షెల్ కంప్లీషన్

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
```

```powershell
ccam completion powershell >> $PROFILE
```

ప్రతి `ccam` కమాండ్‌కు, ప్రతి ఆప్షన్‌కు కంప్లీషన్ పనిచేస్తుంది. ఖాతా పేర్లు కూడా పూర్తవుతాయి.

## Claude Code ప్లగిన్

ccam ను పూర్తిగా వాడుకోవాలంటే ccam ప్లగిన్ ఇన్‌స్టాల్ చేయండి. వినియోగ పరిమితి వచ్చినప్పుడు వచ్చే నోటిఫికేషన్, పరిమితి రికార్డ్, `/ccam:switch`, [ఆటోమేటిక్‌గా ఖాతా మారడం](/features/auto-switch), Claude [`ccam agent`](/features/agent) ను వాడటం, ఇవన్నీ ఈ ప్లగిన్ మీదే ఆధారపడతాయి. ccam ను ఎలా వాడాలో ఇది Claude Code కు కూడా నేర్పిస్తుంది: ఏ ఖాతాలో అవకాశం ఉందో చూడటం, `ccam pick` తో వేర్వేరు ఖాతాలపై సమాంతర `claude -p` వర్కర్లను ప్రారంభించడం, కనిపించని స్కిల్ లేదా MCP సర్వర్ గురించి `ccam ext` తో వివరించడం. Claude Code లోపల దీన్ని ఇన్‌స్టాల్ చేయండి:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

ఇది వీటిని చేరుస్తుంది:

- లాగిన్ చేసే, ఫైళ్లను తరలించే కమాండ్‌లను సూచించే ఒక స్కిల్. ఆ కమాండ్‌లను అది తానుగా ఎప్పుడూ రన్ చేయదు;
- `/ccam:usage`, `/ccam:ext`, `/ccam:switch` కమాండ్‌లు;
- `/ccam:agent-driven-development` స్కిల్. ఇది ఒక ప్లాన్‌లోని పనులను, వాటి రివ్యూలను [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts) ద్వారా రన్ చేస్తుంది; దాంతో ప్లాన్ వినియోగం మీ ఇతర ఖాతాలపై పడుతుంది (ప్లగిన్ ఇప్పటికే ఉంటే `/plugin update` తో అప్‌డేట్ చేయండి);
- రెండు హుక్‌లు ([వివరాలు](/features/next#inside-claude-code)). సెషన్ వినియోగ పరిమితి దగ్గర ఆగిపోతే మొదటిది టెర్మినల్ నోటిఫికేషన్ చూపిస్తుంది; Linux, macOS లలో [`auto_switch`](/features/auto-switch) ఆన్‌లో ఉంటే, ఆ తర్వాత ccam ఆ సెషన్‌ను అవకాశం ఉన్న మరో ఖాతాకు తరలిస్తుంది. రెండోది `/ccam:switch [account]` తో సంభాషణను మరో ఖాతాకు అప్పగించేలా చేస్తుంది.

హుక్‌లు `ccam` ను రన్ చేస్తాయి, కాబట్టి Claude Code చూసే `PATH` లో అది ఉండాలి. ప్లగిన్‌ను ఒక్కసారి ఇన్‌స్టాల్ చేస్తే చాలు: `default` గ్రూప్‌లాగా ఒక గ్రూప్‌లో ఎక్స్‌టెన్షన్లను, `settings.json` ను షేర్ చేసుకునే ఖాతాలన్నీ దాన్ని లోడ్ చేస్తాయి. ఏయే ఖాతాలు ప్లగిన్‌ను లోడ్ చేస్తున్నాయో `ccam ext` చూపిస్తుంది.

## ఏజెంట్ల పేన్

`ccam-agents` ప్లగిన్ సంభాషణ పక్కన ఒక పేన్‌ను చేరుస్తుంది. ఈ సెషన్ ప్రారంభించిన [`ccam agent`](/features/agent#watching-agents) రన్‌లను అది జాబితాగా చూపిస్తుంది: ప్రతిదాని స్థితి, అది నడుస్తున్న ఖాతా, ఎంతసేపటి నుంచి నడుస్తోంది, దాని పని. వినియోగ పరిమితి దగ్గర మరో ఖాతాగా కొనసాగిన రన్‌లో మొదటి భాగం `moved` గా, `→ <account>` తో కనిపిస్తుంది; పూర్తయిన రన్‌లు మసకగా కనిపిస్తాయి. ఏవైనా ఏజెంట్లు నడుస్తున్నంత సేపు స్టేటస్ లైన్‌లో `ccam: <n> agent(s) running` కనిపిస్తుంది. దీన్ని Claude Code లోపల ఇన్‌స్టాల్ చేయండి:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

దీనికి మోడ్స్‌ను రన్ చేయగల Claude Code వెర్షన్ (2.1.336 తో పరీక్షించాం), `PATH` లో `ccam` కావాలి. పాత ccam ఉంటే పేన్ `This needs a newer ccam: run ccam update.` అని చూపిస్తుంది; `PATH` లో `ccam` లేకపోతే `ccam was not found on the PATH.` అని చూపిస్తుంది. ఈ సెషన్‌లో మొదటి ఏజెంట్ ప్రారంభమైనప్పుడు, టెర్మినల్ కనీసం 144 కాలమ్‌ల వెడల్పు ఉంటేనే, పేన్ ఒక్కసారి తనంతట తానే తెరుచుకుంటుంది. `/ccam-agents` ఏ వెడల్పులోనైనా దాన్ని తెరుస్తుంది. ఇది ఈ సెషన్ ఏజెంట్లను మాత్రమే చూపిస్తుంది: [`auto_switch`](/features/auto-switch), రిలే చేసేట్టు సెషన్ మరో ప్రాసెస్‌కు తరలితే, ఆ సెషన్ ఏజెంట్లు ఇందులో కనిపించవు.

## ఇన్‌స్టాలేషన్‌ను తనిఖీ చేయండి

```sh
ccam version
ccam doctor
```

Claude Code దొరుకుతోందా, ప్రతి ఖాతా ఫోల్డర్, లింక్, లాగిన్ సరిగా ఉన్నాయా అని `ccam doctor` తనిఖీ చేస్తుంది. ఇక [మొదటి సెటప్](/docs/quick-start) తో కొనసాగండి.

## అప్‌డేట్

```sh
ccam update --check
ccam update
```

`ccam update --check` కొత్త రిలీజ్ ఉందో లేదో మాత్రమే చెబుతుంది. `ccam update` మీ సిస్టమ్‌కు తగిన రిలీజ్‌ను డౌన్‌లోడ్ చేసి, దాని SHA-256 చెక్‌సమ్‌ను ఆ రిలీజ్‌లోని `checksums.txt` తో సరిపోలుస్తుంది. తర్వాత `ccam` ఫైల్‌ను ఒకే దశలో మార్చేస్తుంది. చెక్‌సమ్ సరిపోలకపోతే ఏదీ మారదు. `ccwork` వంటి షార్ట్‌కట్‌లు ccam కు లింక్‌లే కాబట్టి అవి వెంటనే కొత్త వెర్షన్‌ను నడుపుతాయి.

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

డాష్‌బోర్డ్ (టెర్మినల్‌లో ఆర్గ్యుమెంట్‌లు లేకుండా `ccam`) కూడా తెరిచిన ప్రతిసారీ కొత్త రిలీజ్ కోసం చూస్తుంది. కొత్తది ఉంటే ఇన్‌స్టాల్ చేయమంటారా అని అడుగుతుంది: `U` నొక్కి నిర్ధారించండి. వేరే ఏ కమాండ్ అప్‌డేట్‌ల కోసం చూడదు, మిమ్మల్ని అడగకుండా ccam ఎప్పుడూ అప్‌డేట్ కాదు. ఒక నిర్దిష్ట రిలీజ్‌ను, పాతదైనా సరే, ఇన్‌స్టాల్ చేయాలంటే `--version` ఇవ్వండి. ఏది డౌన్‌లోడ్ అవుతుందో, ఏది మారుతుందో `ccam --dry-run update` ఏమీ మార్చకుండా చూపిస్తుంది.

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

ఇన్‌స్టాల్ స్క్రిప్ట్‌ను మళ్లీ రన్ చేసినా `~/.local/bin` లోని కాపీ అప్‌డేట్ అవుతుంది. ccam ను రిలీజ్ ట్యాగ్ నుంచి `go install` తో బిల్డ్ చేసి ఉంటే, `ccam update` గానీ అదే `go install` కమాండ్ గానీ మళ్లీ రన్ చేయవచ్చు.

**Windows.** `ccam update` Windows కోసం `.zip` ను డౌన్‌లోడ్ చేస్తుంది. Windows లో నడుస్తున్న ప్రోగ్రామ్‌ను మార్చడం కుదరదు. అందుకే పాత బైనరీకి `ccam.exe.old` అని పేరు మారుతుంది, తర్వాతి అప్‌డేట్ దాన్ని తొలగిస్తుంది. అంతకుముందటి `ccam.exe.old` నుంచి ఇంకా ఏదైనా సెషన్ నడుస్తుంటే, పేరు `ccam.exe.old-<time>` అవుతుంది. హార్డ్ లింక్‌లుగా ఉన్న షార్ట్‌కట్‌లు ఆ వెంటనే కొత్త బైనరీకి మళ్లీ లింక్ అవుతాయి. పాత బైనరీ నుంచి Claude Code సెషన్ ఇంకా నడుస్తున్నా సరే, `install.ps1` ను మళ్లీ రన్ చేసినా ఇలాగే జరుగుతుంది. హార్డ్ లింక్ షార్ట్‌కట్‌లను మళ్లీ లింక్ చేసినప్పుడు అది `OK 2 shortcuts now run the new ccam` అని ప్రింట్ చేస్తుంది.

**Debian, Ubuntu ప్యాకేజీ.** apt ఇన్‌స్టాల్ చేసిన `/usr/bin/ccam` ను `ccam update` మార్చదు; దానికి బదులుగా ఈ దశలను ప్రింట్ చేస్తుంది. [రిలీజ్‌ల పేజీ](https://github.com/jhyunwoo/ccam/releases) నుంచి కొత్త `ccam_<version>_linux_amd64.deb` డౌన్‌లోడ్ చేసి, పాతదానిపైనే ఇన్‌స్టాల్ చేయండి:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## అన్‌ఇన్‌స్టాల్

`ccam uninstall` ccam ను, అది సృష్టించిన ప్రతిదాన్నీ తొలగిస్తుంది. ఏవేవి పోతాయో ముందుగా జాబితా చూపించి, మిమ్మల్ని అడుగుతుంది:

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall` ఆ జాబితాను మాత్రమే చూపిస్తుంది, ఏదీ తొలగించదు. అది లేకుండా రన్ చేస్తే `ccam uninstall` ఇలా చేస్తుంది:

- `ccam remove` చేసినట్టే ప్రతి ఖాతాను తీసివేస్తుంది. ccam ఫోల్డర్లలో ఉన్న ఖాతా ముందుగా లాగ్ అవుట్ అవుతుంది. తర్వాత దాని ఫోల్డర్, సంభాషణ చరిత్ర, సెట్టింగ్‌లతో సహా తొలగిపోతుంది.
- మీరు [ఇంపోర్ట్ చేసిన](/docs/commands) `~/.claude` ఫోల్డర్ సాధారణ `claude` కోసం ఉన్నచోటే ఉంటుంది. ఆ ఫోల్డర్ ఏదైనా గ్రూప్‌లో ఉంటే, తాను షేర్ చేసిన ప్రతిదాని కాపీ దానికి తిరిగి వస్తుంది. దాని `settings.json` లోని ccam స్టేటస్ లైన్ స్థానంలో, ccam తనలో చుట్టుకున్న పాత స్టేటస్ లైన్ (ఏదైనా ఉంటే) తిరిగి వస్తుంది. ఆ ఫోల్డర్‌లో ccam ప్లగిన్ ఉంటే, Claude Code లో రన్ చేయాల్సిన `/plugin uninstall` కమాండ్‌ను ccam ప్రింట్ చేస్తుంది.
- షార్ట్‌కట్ కమాండ్‌లు, `~/.config/ccam`, `~/.local/share/ccam` (ccam ట్రాష్‌తో సహా), `~/.local/state/ccam` తొలగిపోతాయి. చివరగా `ccam` కమాండ్ కూడా పోతుంది.

ఏదైనా ఖాతా నడుస్తుంటే ccam అన్‌ఇన్‌స్టాల్ చేయదు; ముందు ఆ ఖాతా Claude Code సెషన్‌లను మూసేయండి. apt ఇన్‌స్టాల్ చేసిన `/usr/bin/ccam` అలాగే ఉంటుంది; దాన్ని తర్వాత `sudo apt remove ccam` తో తీసేయండి. Windows లో నడుస్తున్న ప్రోగ్రామ్ తనను తాను తొలగించుకోలేదు. అందుకే `ccam uninstall` చివర్లో `ccam.exe` ను తొలగించే `Remove-Item` కమాండ్‌ను ప్రింట్ చేస్తుంది.
