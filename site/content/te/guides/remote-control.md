---
title: "ccam తో Remote Control వాడటం"
description: "ccam <name> rc తో ఏ ఖాతాగానైనా Claude Code Remote Control ప్రారంభించండి: పనిచేసే ఆప్షన్‌లు, MCP సర్వర్లను ccam ఎందుకు కాపీ చేయమంటుంది, సమస్యలకు పరిష్కారాలు."
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc` Claude Code Remote Control ను `work` ఖాతాగా ప్రారంభిస్తుంది. దాంతో ఈ కంప్యూటర్‌లోని సెషన్‌లను claude.ai/code నుంచి గానీ Claude మొబైల్ యాప్ నుంచి గానీ నియంత్రించవచ్చు. ఇది `claude rc` లాగే పనిచేస్తుంది. ఒక్కటే తేడా: ఖాతా MCP సర్వర్లను షేర్ చేస్తుంటే, వాటిని ఖాతా `.claude.json` లోకి కాపీ చేయాలా అని ccam ఒకసారి అడుగుతుంది. Remote Control సెషన్‌లు సర్వర్లను చదివే చోటు ఆ ఫైల్ ఒక్కటే కావడమే దీనికి కారణం.

## ప్రారంభించడం

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc` Remote Control ను `work` ఖాతాగా ప్రారంభిస్తుంది; `ccam 2 rc` అయితే `ccam list` లో 2వ నంబర్ ఉన్న ఖాతాగా. `rc` పూర్తి పేరు `remote-control`. [షార్ట్‌కట్](/features/shortcuts) కూడా ఇలాగే పనిచేస్తుంది: `ccwork rc` అంటే `ccam work rc`. మీరు పనిచేయాలనుకునే ఫోల్డర్‌లో ఈ కమాండ్ రన్ చేయండి. తర్వాత `work` కు ఉన్న Claude ఖాతాతోనే సైన్ ఇన్ చేసి claude.ai/code గానీ Claude యాప్ గానీ తెరవండి.

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

`rc` తర్వాత ఇచ్చే ఆప్షన్‌లు మార్పు లేకుండా Remote Control కు వెళ్తాయి: `--name laptop` claude.ai/code లో కనిపించే సెషన్‌కు పేరు పెడుతుంది; `--spawn worktree` ప్రతి కొత్త సెషన్‌ను దాని సొంత git worktree లో ప్రారంభిస్తుంది ([Remote Control ఆప్షన్‌లు](#remote-control-options)).

```sh
ccam --dry-run work rc
```

ఖాతా పేరుకు ముందు `--dry-run` పెడితే కమాండ్‌ను రన్ చేయకుండా ప్రింట్ మాత్రమే చేస్తుంది ([ccam ఆప్షన్‌లు](#ccam-options-and-settings)).

## ఆప్షన్‌లు

ఇక్కడ రెండు రకాల ఆప్షన్‌లు కలుస్తాయి. ఒకటి ccam సొంత ఆప్షన్‌లు: ఇవి ఖాతా పేరుకు ముందు వస్తాయి, లేదా ccam సెట్టింగ్‌లలో ఉంటాయి. రెండోది Remote Control ఆప్షన్‌లు: ఇవి `rc` తర్వాత వస్తాయి, మార్పు లేకుండా Claude Code కు చేరుతాయి.

### ccam ఆప్షన్‌లు, సెట్టింగ్‌లు

| ఆప్షన్ లేదా సెట్టింగ్ | ఏం చేస్తుంది | డిఫాల్ట్ |
| --- | --- | --- |
| `--dry-run` (ఖాతా పేరుకు ముందు) | ఎన్విరాన్‌మెంట్‌ను, కమాండ్‌ను, MCP నోటీసు ఉంటే దాన్నీ ప్రింట్ చేస్తుంది. ఏమీ అడగదు, కాపీ చేయదు | ఆఫ్ |
| `~/.config/ccam/config.toml` పైభాగంలో `mcp_strategy = "sync"` | Remote Control అయినా కాకపోయినా, ప్రతి ప్రారంభానికి ముందు గ్రూప్ సర్వర్లను `.claude.json` లోకి కాపీ చేస్తుంది. దాంతో ఎప్పుడూ ఏమీ అడగదు | `"flag"` |
| `ccam group leave <group> work` | ఖాతాకు MCP ని షేర్ చేస్తున్న గ్రూప్ నుంచి ఖాతాను బయటకు తీస్తుంది. గ్రూప్ సర్వర్లు ఖాతా సొంత సర్వర్లుగా దాని `.claude.json` లోకి కాపీ అవుతాయి. దాంతో Remote Control కు అవి అందుతాయి, ఏమీ అడగదు; `--fresh` తో అయితే ఖాతా సొంత సర్వర్లతో మాత్రమే మొదలవుతుంది | `default` లో ఉంటుంది |

ఖాతా MCP సర్వర్లను షేర్ చేస్తూ, దాని `.claude.json` లో గ్రూప్ ప్రస్తుత జాబితా లేకపోయినా, కాపీ చేసిన సర్వర్ ఏదైనా అందులోంచి పోయినా, ccam `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]` అని అడుగుతుంది. `y` నొక్కితే కాపీ చేస్తుంది; `N` గానీ Enter గానీ నొక్కితే అవి లేకుండానే ప్రారంభిస్తుంది.

### Remote Control ఆప్షన్‌లు

`rc` తర్వాత ఉన్నదంతా Claude Code కే చెందుతుంది. Claude Code 2.1.304 లో `claude remote-control` ఆప్షన్‌లు ఇవి; మీ వెర్షన్‌లోని జాబితాను `ccam work rc --help` ప్రింట్ చేస్తుంది.

| ఆప్షన్ | ఏం చేస్తుంది |
| --- | --- |
| `--name <name>` | claude.ai/code లో కనిపించే సెషన్ పేరు |
| `--remote-control-session-name-prefix <prefix>` | ఆటోమేటిక్‌గా తయారయ్యే సెషన్ పేర్ల ముందు చేర్చే ప్రిఫిక్స్ (డిఫాల్ట్: హోస్ట్ పేరు) |
| `-c`, `--continue` | సుమారు 4 గంటల లోపు అయితే, ఈ ఫోల్డర్‌కు Remote Control చివరిగా రికార్డ్ చేసిన సెషన్‌కు మళ్లీ కనెక్ట్ అవుతుంది |
| `--session-id <id>` | ఒక నిర్దిష్ట సెషన్‌కు మళ్లీ కనెక్ట్ అవుతుంది |
| `--permission-mode <mode>` | కొత్త సెషన్‌ల అనుమతి మోడ్: `acceptEdits`, `auto`, `bypassPermissions`, `default`, `dontAsk` లేదా `plan` |
| `--spawn <mode>` | `same-dir` (డిఫాల్ట్), `worktree` (ఒక్కో సెషన్‌కు ఒక్కో git worktree) లేదా `session` (ఒకే సెషన్; అది ముగియగానే ఆగిపోతుంది) |
| `--capacity <N>` | `same-dir`, `worktree` మోడ్‌లలో ఒకేసారి నడిచే సెషన్‌ల గరిష్ఠ సంఖ్య (డిఫాల్ట్ 32) |
| `--[no-]create-session-in-dir` | ప్రారంభంలోనే ప్రస్తుత ఫోల్డర్‌లో మొదటి సెషన్‌ను సృష్టిస్తుంది (డిఫాల్ట్‌గా ఆన్) |
| `--[no-]chrome` | కొత్త సెషన్‌లకు Claude in Chrome (డిఫాల్ట్‌గా ఆఫ్) |
| `-d`, `--debug`, `--debug-file <path>`, `-v`, `--verbose` | డీబగ్, వివరణాత్మక అవుట్‌పుట్ |

Claude Code తన కమాండ్‌ను ఎలా చదువుతుందో ccam కూడా అలాగే చదువుతుంది: ఆప్షన్‌లను వాటి విలువలతో సహా దాటవేస్తుంది. అందుకే `ccam work rc --name laptop`, `ccam work --model opus rc` రెండూ Remote Control నే ప్రారంభిస్తాయి. ccam కు తెలియని ఆప్షన్‌ను విలువ లేని ఆప్షన్‌గా లెక్కిస్తుంది; కాబట్టి సురక్షితంగా ఉండాలంటే `rc` ను ఖాతా పేరు తర్వాత వెంటనే పెట్టండి.

## ccam ఏం చేస్తుంది

ప్రారంభం మామూలుగానే జరుగుతుంది ([ఖాతాల మధ్య మారడం](/features/launch)); MCP దశలో మాత్రం ఒక మార్పు ఉంటుంది:

<!-- motion:launch-rc -->

1. ఏ ప్రారంభంలోనైనా చేసినట్టే, ccam ఖాతాను కనుగొని, దాని షేర్ లింక్‌లను తనిఖీ చేసి, `claude` ఎక్కడ ఉందో గుర్తిస్తుంది.
2. కమాండ్ `rc` లేదా `remote-control` అని గమనించి, `--mcp-config` ను వదిలేస్తుంది.
3. ఖాతా MCP సర్వర్లను షేర్ చేస్తుంటే, గ్రూప్ `mcp.json` ను `~/.local/state/ccam/mcp/work/` లోని `sync-stamp` తో పోల్చి చూస్తుంది; ప్రతి గ్రూప్ సర్వర్ ఇంకా `.claude.json` లో ఉందో లేదో కూడా తనిఖీ చేస్తుంది. `.claude.json` లో ఇప్పటికే ప్రస్తుత సర్వర్లు ఉన్నా, గ్రూప్‌లో అసలు సర్వర్లే లేకపోయినా నేరుగా 6వ దశకు వెళ్తుంది.
4. లేకపోతే, సెషన్‌లకు అందకుండా పోయే సర్వర్ల పేర్లు చెబుతుంది:

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. `y` అని జవాబిస్తే `.claude.json` బ్యాకప్ సేవ్ చేసి, Claude Code సొంత లాక్ తీసుకుని, గ్రూప్ సర్వర్లను `mcpServers` లో చేరుస్తుంది; ఖాతాలోని మిగతా సర్వర్లను అలాగే ఉంచుతుంది. గ్రూప్ సర్వర్ పేరుతోనే ఖాతాకు సొంత సర్వర్ ఉంటే, ccam ఖాతా సర్వర్‌నే ఉంచి ఆ సంగతి చెబుతుంది. `N` అన్నా, టెర్మినల్ లేకపోయినా, ఖాతా రన్ అవుతున్నా ఏదీ మార్చదు; ఆ విషయం ఇలా చెబుతుంది:

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. సెషన్‌ను రికార్డ్ చేసి, `CLAUDE_CONFIG_DIR` ను ఖాతా ఫోల్డర్‌కు సెట్ చేసి, `exec` తో తన స్థానంలో `claude rc` ను నడుపుతుంది.

ఆ తర్వాత Remote Control ఒక సర్వర్‌గా రన్ అవుతూ ఉంటుంది. మీ కోసం అది ప్రారంభించే ప్రతి సెషన్ ఆ ప్రాసెస్‌కు చైల్డ్ ప్రాసెస్. కాబట్టి ఆ సెషన్ `work` గానే నడుస్తుంది: `work` లాగిన్, సెట్టింగ్‌లు, సంభాషణ చరిత్రతో; దాని వాడకం కూడా `work` వినియోగ పరిమితిలోకే లెక్కకు వస్తుంది. ccam ప్రారంభించిన Remote Control సర్వర్ రన్ అవుతున్నంత సేపు ccam ఆ ఖాతాను రన్ అవుతున్నట్టే భావిస్తుంది. సాధారణ `claude remote-control` తో ప్రారంభించిన సర్వర్ మాత్రం దానికి సెషన్‌లు ఉన్నప్పుడే లెక్కలోకి వస్తుంది; ఇంకా ఒక్క సెషన్ కూడా లేని సర్వర్ ccam కు కనిపించదు.

డ్రై రన్‌లో ఈ తేడా కనిపిస్తుంది. మామూలు ప్రారంభం గ్రూప్ సర్వర్లను ఒక ఆర్గ్యుమెంట్‌గా తీసుకెళ్తుంది, Remote Control తీసుకెళ్లదు:

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## ఇది ఇలా ఎందుకు పనిచేస్తుంది

**Remote Control `--mcp-config` తీసుకోదు.** మామూలు ప్రారంభాల్లో ccam గ్రూప్ సర్వర్లను `--mcp-config=<path>` గా Claude Code కు అందిస్తుంది; Claude Code ఫైళ్లలో ccam ఎప్పుడూ రాయదు. కానీ `claude remote-control` ఈ ఆప్షన్‌ను కమాండ్ పేరుకు ముందు ఇస్తే తిరస్కరిస్తుంది, తర్వాత ఇచ్చినా ఒప్పుకోదు. అందుకే ccam 0.6.0 కంటే ముందు, MCP సర్వర్లను షేర్ చేసే ప్రతి ఖాతాకూ `ccam work rc` విఫలమయ్యేది. ఇప్పుడు ccam ఆ ఆప్షన్‌ను వదిలేస్తుంది.

**దాని సెషన్‌లు సర్వర్లను `.claude.json` నుంచి మాత్రమే చదువుతాయి.** Remote Control ప్రారంభించే సెషన్‌లకు కమాండ్ లైన్ ఆప్షన్‌లు అందవు. యూజర్ MCP సర్వర్లు వాటికి దొరికే చోటు ఒక్కటే: ఖాతా `.claude.json`. ఆ ఫైల్‌లో ఖాతా లాగిన్ వివరాలు, ఫోల్డర్ వారీ స్థితి కూడా ఉంటాయి. కాబట్టి `settings.json` లాగా దాన్ని షేర్ చేసిన కాపీకి ccam లింక్ చేయలేదు. షేర్ చేసిన జాబితాను సెషన్‌లకు అందించాలంటే సర్వర్లను అందులోకి కాపీ చేయడం ఒక్కటే దారి.

**రాసే ముందు ccam అడుగుతుంది.** డిఫాల్ట్ flag వ్యూహంలో ccam ప్రారంభ సమయంలో `.claude.json` జోలికి వెళ్లదు. అక్కడ రాయాల్సి వచ్చే ప్రారంభం Remote Control ఒక్కటే. అందుకే ముందుగా అడుగుతుంది, బ్యాకప్ ఉంచుతుంది, `mcpServers` తప్ప మరేదీ ముట్టుకోదు. (ప్రారంభాలు కాకుండా, MCP షేరింగ్ నుంచి బయటకు రావడం లేదా అందులో చేరడం, `ccam mcp import` కూడా అక్కడ రాస్తాయి; వాటి ప్రణాళికల్లో ఆ సంగతి ఉంటుంది.)

**ఖాతా రన్ అవుతున్నప్పుడు ccam రాయదు.** సెషన్ జరుగుతున్నంత సేపు Claude Code `.claude.json` ను మళ్లీ మళ్లీ రాస్తుంది. బయటి నుంచి చేసిన మార్పు పోవచ్చు, లేదా Claude Code దాని మీదుగా తిరిగి రాసేయవచ్చు. అందుకే ఖాతాకు చెందిన ఏ సెషన్ రన్ అవుతున్నా ccam కాపీని దాటవేస్తుంది; మరో Remote Control సర్వర్, ccam లేకుండా ప్రారంభించిన Claude Code కూడా ఇందులోకి వస్తాయి.

**ఒక మార్పుకు ఒకసారే అడుగుతుంది.** కాపీ చేశాక, గ్రూప్ `mcp.json` చివరిగా మారిన సమయం `sync-stamp` లో ఉంటుంది. ఆ ఫైల్ మారినప్పుడు (ఉదాహరణకు `ccam mcp add` తర్వాత), లేదా కాపీ చేసిన సర్వర్ `.claude.json` నుంచి పోయినప్పుడు మాత్రమే ccam మళ్లీ అడుగుతుంది. మీరు `N` అంటే కాపీ ఇంకా జరగలేదు కాబట్టి, ప్రతి Remote Control ప్రారంభంలోనూ అడుగుతుంది.

**`ccam mcp` కాపీలను తాజాగా ఉంచుతుంది.** పేర్లు ఒకటే అయితే `--mcp-config` కంటే `.claude.json` లోని ఎంట్రీకే ప్రాధాన్యం. కాబట్టి పాత కాపీ ఉంటే మామూలు ప్రారంభాల్లో కూడా కొత్త నిర్వచనం కనిపించకుండా పోతుంది. అందుకే `ccam mcp add`, `add-json`, `remove`, `import`, `ccam migrate` రన్ అవ్వని ప్రతి ఖాతాలోని కాపీలను అప్‌డేట్ చేస్తాయి; ఏదైనా కాపీ మారితే ఆ సంగతి చెబుతాయి:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**టెర్మినల్ లేకపోతే జవాబు "వద్దు" అనే.** Remote Control తరచుగా స్క్రిప్ట్ నుంచి, సర్వీస్ నుంచి లేదా `nohup` తో రన్ అవుతుంది; అక్కడ జవాబు ఇవ్వడానికి ఎవరూ ఉండరు. అప్పుడు ccam ఎదురుచూడకుండా సర్వర్లు లేకుండానే ప్రారంభిస్తుంది.

## సమస్యలు, పరిష్కారాలు

### Remote Control సెషన్‌లలో షేర్ చేసిన MCP సర్వర్లు లేవు

ప్రశ్నకు `N` అని జవాబిచ్చారు, లేదా టెర్మినల్ లేదు, లేదా ఖాతా రన్ అవుతోంది. Remote Control ను ఆపి, ఖాతా ఇతర సెషన్‌లను మూసేసి, టెర్మినల్‌లో `ccam work rc` మళ్లీ రన్ చేయండి; `y` అని జవాబివ్వండి. ఇక అడగకూడదంటే `~/.config/ccam/config.toml` లో `mcp_strategy = "sync"` పెట్టండి. నడుస్తున్న సెషన్‌లోని సర్వర్లు ఆ సెషన్ ముగిసేదాకా మారవు; కాబట్టి కాపీ అయ్యాక కొత్త సెషన్ ప్రారంభించండి.

### "Account work is running, so its .claude.json is left alone"

`work` సెషన్ ఒకటి ఇంకా తెరిచే ఉంది: మామూలు `ccam work` గానీ, షార్ట్‌కట్ గానీ, మరో Remote Control సర్వర్ గానీ. దాన్ని మూసేసి `ccam work rc` మళ్లీ రన్ చేయండి. వేరే ఖాతా నడుపుతున్న సెషన్‌లు లెక్కలోకి రావు.

### ccam ప్రతిసారీ అడుగుతోంది

మీరు ఇంకా సర్వర్లను కాపీ చేయలేదు. ఒకసారి `y` అనండి, లేదా `mcp_strategy = "sync"` పెట్టండి. Remote Control లో ఆ సర్వర్లు ఎప్పటికీ వద్దనుకుంటే, వాటిని ఉంచుకోకుండా ఆ ఖాతాతో MCP షేరింగ్ ఆపేయండి: `ccam group leave default work --fresh`. లేదా MCP ని ఈ ఖాతా లేని ప్రత్యేక గ్రూప్‌లో ఉంచండి. ఒట్టి `ccam group leave` అయితే గ్రూప్ సర్వర్లను ఖాతా `.claude.json` లోకి కాపీ చేస్తుంది, దాంతో Remote Control కు అవి అందుతాయి.

### `ccam work rc` వెంటనే `--mcp-config` గురించి ఎర్రర్‌తో విఫలమవుతోంది

మీ ccam 0.6.0 కంటే పాతది, Remote Control కు `--mcp-config` పంపుతోంది. `ccam update` రన్ చేయండి. తాజా ccam లో కూడా ఇదే ఎర్రర్ వస్తే, విలువ ఉన్న తెలియని ఆప్షన్ ఏదో `rc` కంటే ముందు వచ్చిందని, ccam ఆ విలువనే కమాండ్ అనుకుందని అర్థం; `rc` ను ఖాతా పేరు తర్వాత వెంటనే పెట్టండి.

### `ccam mcp` తో చేసిన మార్పు Remote Control కు చేరడం లేదు

`ccam mcp add`, `remove` రన్ అవ్వని ఖాతాల్లోని కాపీలను మాత్రమే అప్‌డేట్ చేస్తాయి; మిగతావాటి గురించి ఇలా చెబుతాయి: `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Remote Control ను ఆపి మళ్లీ ప్రారంభించండి; మారిన `mcp.json` ను గమనించి ccam మళ్లీ అడుగుతుంది.

### గ్రూప్ సర్వర్‌కు బదులు నా సొంత సర్వర్ వాడుకలోకి వస్తోంది

గ్రూప్ సర్వర్ పేరుతోనే ఖాతాకు సొంత సర్వర్ ఉంటే, కాపీ దాన్ని అలాగే వదిలేసి ఆ సంగతి చెబుతుంది: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`. గ్రూప్ సర్వర్‌నే వాడాలంటే ఖాతా సర్వర్‌ను తీసేయండి (`claude mcp remove -s user <name>`). మీ వెర్షన్‌నే అన్ని ఖాతాలకూ ఇవ్వాలంటే `ccam mcp import work <server> --force` తో దాన్ని గ్రూప్‌లోకి తరలించండి. `.claude.json` బ్యాకప్‌లు `~/.local/state/ccam/mcp/work/backups/` లో ఉంటాయి; ccam అక్కడ తాజా ఐదు బ్యాకప్‌లను మాత్రమే ఉంచుతుంది.

### కాపీ చేసిన సర్వర్లను తీసేయాలి

`ccam mcp remove <server>` ఒక సర్వర్‌ను గ్రూప్ నుంచి, ప్రతి కాపీ నుంచీ తీసేస్తుంది. కాపీకి ముందున్న స్థితికి వెళ్లాలంటే, ఖాతా సెషన్ ఏదీ రన్ కానప్పుడు `~/.local/state/ccam/mcp/work/backups/` లోని తాజా బ్యాకప్‌ను తిరిగి పెట్టండి.

### ఫోల్డర్‌ను నమ్మాలా అని Remote Control అడుగుతోంది, లేదా టెర్మినల్ లేకుండా ఆగిపోతోంది

ఫోల్డర్‌ను నమ్మదగినదిగా ఆమోదించిన సంగతి ఒక్కో ఖాతా `.claude.json` లో విడిగా నిల్వ అవుతుంది. కాబట్టి `personal` గా మీరు ఆమోదించిన ఫోల్డర్ `work` కు కొత్తదే. ఆ ఫోల్డర్‌లో `ccam work` ఒకసారి రన్ చేసి ఆమోదించండి, తర్వాత అక్కడ Remote Control ప్రారంభించండి.

### "You must be logged in with a Claude account that has a subscription"

Remote Control కు Claude సబ్‌స్క్రిప్షన్ ఉన్న లాగిన్ కావాలి. `ccam list` లో ఖాతా ఈమెయిల్ సరిచూసుకోండి; అవసరమైతే `ccam login work` తో మళ్లీ సైన్ ఇన్ చేయండి.

### ఫోన్‌లో సెషన్ కనిపించడం లేదు

Claude యాప్‌లో గానీ claude.ai/code లో గానీ వేరే Claude ఖాతాతో సైన్ ఇన్ అయి ఉన్నారు. `work` కు `ccam list` చూపించే ఈమెయిల్‌తో దాన్ని పోల్చి చూడండి.

### ఈ ఫోల్డర్‌లో మరో Claude Code సెషన్ సంభాషణ చరిత్రను షేర్ చేస్తోందని ccam హెచ్చరిస్తోంది

అదే చరిత్ర గ్రూప్‌లోని మరో ఖాతా ఇదే ఫోల్డర్‌లో రన్ అవుతోంది. రెండు ఖాతాల నుంచీ ఒకే సంభాషణను కొనసాగించే సెషన్‌లు చరిత్రను కలగాపులగం చేయవచ్చు. అవి వేర్వేరు సంభాషణల మీద పనిచేస్తాయని ఖచ్చితంగా తెలిస్తేనే `y` అనండి; లేదంటే Remote Control ను మరో ఫోల్డర్‌లో ప్రారంభించండి.

## సంబంధిత పేజీలు

- [ఖాతాల మధ్య మారడం](/features/launch)
- [షేర్ చేసిన MCP సర్వర్లు](/features/mcp)
- [ఖాతాల మధ్య షేరింగ్](/features/share)
- [ఖాతాలను జోడించడం](/features/accounts)
