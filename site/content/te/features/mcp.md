---
title: "షేర్ చేసిన MCP సర్వర్లు"
description: "ccam mcp add, add-json, list, remove, import తో ప్రతి గ్రూప్‌కు ఒకే MCP సర్వర్ల జాబితా. అది --mcp-config తో అందుతుంది లేదా ప్రతి ఖాతాలోకి సింక్ అవుతుంది."
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

MCP సర్వర్‌ను మీ అన్ని ఖాతాలకూ ఒకేసారి జోడించడానికి `ccam mcp` వాడండి. ఒక సెషన్ లోపల జోడించిన సర్వర్‌ను మిగతా ఖాతాలతో షేర్ చేయాలంటే `ccam mcp import` వాడండి. Claude Code యూజర్ MCP సర్వర్లను `.claude.json` లో ఉంచుతుంది. ఖాతా లాగిన్ కూడా అదే ఫైల్‌లో ఉంటుంది కాబట్టి, ఆ ఫైల్‌ను ఖాతాల మధ్య షేర్ చేయడం కుదరదు. అందుకే ccam షేర్ చేసిన సర్వర్లను `mcp.json` అనే గ్రూప్ ఫైల్‌లో ఉంచి, ప్రారంభ సమయంలో దాన్ని గ్రూప్‌లోని ప్రతి ఖాతాకూ అందిస్తుంది.

## ఎలా వాడాలి

`ccam mcp list` ఏదీ మార్చదు, `--dry-run` ను కూడా అంగీకరిస్తుంది. `add`, `add-json`, `remove`, `import` మాత్రం దాన్ని తిరస్కరిస్తాయి, ఏదీ మార్చవు. వీటిలో దేని తర్వాతైనా `-h` లేదా `--help` ఇస్తే ఆ కమాండ్ సహాయం కనిపిస్తుంది.

### సర్వర్‌ను జోడించడం

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

`ccam mcp add <name> -- <command>` లోకల్ (stdio) సర్వర్‌ను జోడిస్తుంది: `--` తర్వాత ఉన్న కమాండ్‌ను Claude Code దాని ఆర్గ్యుమెంట్‌లతో సహా రన్ చేస్తుంది. `-e` లేదా `--env KEY=VALUE` ఆ కమాండ్‌కు ఒక ఎన్విరాన్‌మెంట్ వేరియబుల్ ఇస్తుంది; దీన్ని ఎన్నిసార్లైనా ఇవ్వవచ్చు.

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

`--url` ఇస్తే, Claude Code నెట్‌వర్క్ మీదుగా చేరే రిమోట్ సర్వర్ జోడవుతుంది. ఎలా చేరాలో `--transport` నిర్ణయిస్తుంది: `http` (డిఫాల్ట్) లేదా `sse`. `--header 'Name: value'` ప్రతి రిక్వెస్ట్‌తో ఒక HTTP హెడర్‌ను పంపుతుంది, ఉదాహరణకు టోకెన్; దీన్నీ ఎన్నిసార్లైనా ఇవ్వవచ్చు. `add` కు `--` తర్వాత కమాండ్ గానీ `--url` గానీ కావాలి; రెండూ లేకపోతే `a command to run (after --) or --url is required` అని విఫలమవుతుంది. `--header` ఆప్షన్ `--url` సర్వర్లకు మాత్రమే, `--env` కమాండ్ సర్వర్లకు మాత్రమే పనిచేస్తాయి.

మార్పు ప్రతి ఖాతా తర్వాతి ప్రారంభం నుంచి అమల్లోకి వస్తుంది; నడుస్తున్న సెషన్‌లు తాము ప్రారంభమైనప్పటి సర్వర్లతోనే కొనసాగుతాయి:

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

గ్రూప్‌లో ఇప్పటికే ఉన్న పేరుతో జోడిస్తే పాత నిర్వచనం స్థానంలో కొత్తది వస్తుంది, `added` కు బదులు `updated` అని ప్రింట్ అవుతుంది. ఖాతా ఆ గ్రూప్‌లో ఉండి, ఆ గ్రూప్ MCP ను షేర్ చేస్తేనే (`ccam group set <group> --add mcp`) సర్వర్లు ఆ ఖాతాకు చేరతాయి. గ్రూప్ MCP ను షేర్ చేయకపోతే `add` ఆ విషయం చెబుతుంది.

### JSON నుంచి సర్వర్‌ను జోడించడం

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

`claude mcp add-json` తీసుకునే JSON నే `ccam mcp add-json` కూడా తీసుకుంటుంది. నిర్వచనం `command` లేదా `url` ఉన్న ఆబ్జెక్ట్ అయి ఉండాలి.

### గ్రూప్‌ను ఎంచుకోవడం

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g` లేదా `--group` సర్వర్‌ను వేరే గ్రూప్‌లో పెడుతుంది. ఈ ఆప్షన్ లేకపోతే, ఖాతాలు MCP ను షేర్ చేసుకునే గ్రూప్ ఒక్కటే ఉంటే `add`, `add-json`, `remove` దాన్నే వాడతాయి; లేకపోతే `default` ను వాడతాయి. `import` ఎప్పుడూ ఖాతా MCP ను షేర్ చేసుకునే గ్రూప్‌నే వాడుతుంది, `list` ప్రతి గ్రూప్‌నూ చూపిస్తుంది; కాబట్టి ఈ రెండింటిపై `-g` ప్రభావం ఉండదు.

### సర్వర్ల జాబితా చూడటం, తీసివేయడం

```sh
ccam mcp list
ccam mcp remove ctx
```

`ccam mcp list` ప్రతి గ్రూప్ సర్వర్లనూ చూపిస్తుంది:

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

గ్రూప్‌ల కింద, మిగతా ఖాతాలకు చేరని ప్రతి సర్వర్ పేరునూ చెబుతుంది:

- ఒక ఖాతా తన కోసమే జోడించుకున్న సర్వర్‌కు `only in account work: pg`;
- ఒకే ఫోల్డర్ కోసం జోడించిన సర్వర్‌కు `only in account side, for /home/me/code/app only: notes` (ఒట్టి `claude mcp add`; కింద చూడండి);
- ఖాతా సొంత సర్వర్‌కు గ్రూప్ సర్వర్ పేరే ఉన్నప్పుడు `account work has its own …, used in its sessions in place of the group's`;
- ఈ ఫోల్డర్‌లోని `.mcp.json`, అది ఆమోదం కోసం ఎదురుచూస్తున్న ఖాతాలతో (`waiting for approval in`);
- `in no account, only in ~/.claude.json (plain claude's)` అని చూపించే సర్వర్లు, వాటిని కాపీ చేసే [`ccam migrate --mcp`](/features/migrate) కమాండ్‌తో పాటు.

`ccam mcp remove ctx` ఆ సర్వర్‌ను గ్రూప్ నుంచి తీసేస్తుంది; Remote Control ప్రారంభించినప్పుడు ఖాతాల `.claude.json` లోకి వచ్చిన కాపీల నుంచి కూడా తీసేస్తుంది.

### ఖాతా సొంత సర్వర్లను షేర్ చేయడం

```sh
ccam mcp import work
ccam mcp import work gh --force
```

`ccam mcp import work` కమాండ్ `work` ఖాతాలో మాత్రమే ఉన్న సర్వర్లను (ఒకే ఫోల్డర్ కోసం ఉన్నవాటితో సహా) ఆ ఖాతా MCP ను షేర్ చేసుకునే గ్రూప్‌లోకి తరలిస్తుంది. ఆ తర్వాత బ్యాకప్ తీసుకుని, వాటిని ఖాతా `.claude.json` నుంచి తీసేస్తుంది. గ్రూప్‌లో అదే పేరుతో వేరే నిర్వచనం ఉన్న సర్వర్‌ను ccam దాటవేస్తుంది. `--force` ఇస్తే, పాత `mcp.json` ను సేవ్ చేసి గ్రూప్ నిర్వచనాన్నే మార్చేస్తుంది. `--keep-local` ఇస్తే ఎంట్రీలు ఖాతా `.claude.json` లోనే ఉంటాయి ([ఎలా](#leaving-and-joining)).

## ఇది ఎలా పనిచేస్తుంది

ఇందులో పాల్గొనే ఫైళ్లు:

- `~/.local/share/ccam/groups/<group>/mcp.json`: షేర్ చేసిన సర్వర్లు, `--mcp-config` చదివే `{"mcpServers": {…}}` ఫార్మాట్‌లో. సర్వర్ ఎంట్రీల్లో తరచుగా API కీలు ఉంటాయి కాబట్టి, ccam ఈ ఫైల్‌ను `0600` మోడ్‌తో, ముందు తాత్కాలిక ఫైల్‌లో రాసి తర్వాత పేరు మార్చే పద్ధతిలో రాస్తుంది. అది కూడా `<group>/.mcp.json.lock` లాక్ తీసుకున్నాకే; దాంతో ఒకేసారి రన్ అయిన రెండు `ccam mcp add` కమాండ్‌లూ తమ సర్వర్లను కోల్పోవు.
- `~/.local/share/ccam/profiles/<name>/.claude.json`: ఖాతా సర్వర్లు ఉండే Claude Code సొంత ఫైల్. ccam ఆ ఒక్క కీ కోసం ఫైల్‌ను స్కాన్ చేసి, దాని `mcpServers` విలువను మాత్రమే చదువుతుంది; ప్రారంభ సమయంలో ఫైల్ మొత్తాన్ని ఎప్పుడూ పార్స్ చేయదు.
- `~/.local/state/ccam/mcp/<name>/`: `seen` ఫైల్; `sync-stamp` (ccam రాసిన ప్రతి కాపీ హాష్‌తో; దాంతో ఎవరూ మార్చని కాపీని మీరు మార్చిన కాపీ నుంచి వేరుగా గుర్తించగలదు); `sync-checked` (sync వ్యూహం చివరిగా చూసినది); `kept` (MCP షేరింగ్ నుంచి బయటకు వచ్చినప్పుడు ఖాతా ఉంచుకున్న సర్వర్లు); `.claude.json` బ్యాకప్‌లు.

`~/.config/ccam/config.toml` లోని `mcp_strategy` తో రెండు వ్యూహాల్లో ఒకదాన్ని ఎంచుకోవచ్చు. డిఫాల్ట్ flag వ్యూహం:

<!-- motion:mcp-flag -->

1. ccam ఖాతా MCP గ్రూప్‌ను కనుగొని, గ్రూప్ `mcp.json` ఉందో లేదో ఒక్క `stat` తో తనిఖీ చేస్తుంది; ఫైల్‌ను పార్స్ చేయదు.
2. ccam `--mcp-config=<path>` ను `claude` తర్వాత వెంటనే, మీ ఆర్గ్యుమెంట్‌లకు ముందు పెడుతుంది. అందువల్ల మీరు ఇచ్చే `--mcp-config` లేదా `--strict-mcp-config` దాని పైన ఎప్పటిలాగే వర్తిస్తాయి.
3. చివరి ప్రారంభం తర్వాత ఖాతా `.claude.json` మారిందో లేదో ccam చూస్తుంది; మారితేనే దాని సర్వర్లను పార్స్ చేస్తుంది.
4. ccam తన స్థానంలో Claude Code ను నడుపుతుంది (`exec`).

ఈ ఆర్గ్యుమెంట్ `claude` తర్వాత వెంటనే, మీ ఆర్గ్యుమెంట్‌లకు ముందు వస్తుంది:

<!-- motion:launch-mcp -->

పాత్ రెండు ఆర్గ్యుమెంట్‌లుగా కాకుండా `--mcp-config=<path>` అనే ఒకే ఆర్గ్యుమెంట్‌గా వెళ్తుంది. Claude Code లో `--mcp-config` అనేక విలువలను తీసుకుంటుంది. అందువల్ల `claude --mcp-config a.json "prompt"` అని ఇస్తే, Claude Code ప్రాంప్ట్‌ను రెండో కాన్ఫిగ్ ఫైల్‌గా చదివి `MCP config file not found` అని విఫలమవుతుంది. ఒకే ఆర్గ్యుమెంట్ రూపంలో ఈ సమస్య ఉండదు; దాని తర్వాత వచ్చే ప్రాంప్ట్ గానీ సబ్‌కమాండ్ గానీ సరిగ్గా పనిచేస్తాయి. Claude Code లాగే ccam కూడా ఆప్షన్‌లను వాటి విలువలతో సహా దాటవేస్తూ, ఆర్గ్యుమెంట్‌ల నుంచి సబ్‌కమాండ్‌ను గుర్తిస్తుంది. Claude Code ఈ ఫ్లాగ్‌ను తిరస్కరించే చోట్ల ccam దాన్ని వదిలేస్తుంది: `remote-control` లేదా `rc` (కింద చూడండి), మొదటగా ఇచ్చిన బ్యాక్‌గ్రౌండ్ సెషన్ కమాండ్ (`attach`, `logs`, `stop`, `kill`, `respawn`, `rm`), `ccam work mcp list`, `get`, `remove`. చివరి మూడింటికి ccam బదులుగా గ్రూప్ సర్వర్ల పేర్లను స్టాండర్డ్ ఎర్రర్‌లో చెబుతుంది:

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

మిగతా ప్రతి సబ్‌కమాండ్‌కూ, ప్రతి సెషన్‌కూ ఫ్లాగ్ ఉంటుంది. Claude Code ఖాతా సొంత సర్వర్లతో పాటు `--mcp-config` సర్వర్లను కూడా లోడ్ చేస్తుంది; పేర్లు ఒకటే అయితే `.claude.json` లోని ఎంట్రీకే ప్రాధాన్యం. flag వ్యూహం `.claude.json` లో రాసేది ఈ సందర్భాల్లోనే: Remote Control కోసం, ఖాతా MCP షేరింగ్ నుంచి బయటకు వచ్చినప్పుడు లేదా మళ్లీ చేరినప్పుడు ([కింద](#leaving-and-joining)), `ccam mcp import` కోసం.

`--mcp-config` ఆప్షన్‌ను `claude remote-control` (`rc`) తీసుకోదు; దాని సెషన్‌లు సర్వర్లను `.claude.json` నుంచి మాత్రమే చదువుతాయి. `ccam work rc` కు ccam ఫ్లాగ్‌ను వదిలేస్తుంది. టెర్మినల్‌లో అయితే, `sync` వ్యూహంలాగే బ్యాకప్ ఉంచి, గ్రూప్ సర్వర్లను `.claude.json` లోకి కాపీ చేయాలా అని అడుగుతుంది. కాపీ ఏర్పడే వరకు ప్రతిసారీ అడుగుతుంది; ఆ తర్వాత గ్రూప్ `mcp.json` మారినప్పుడో, కాపీ చేసిన సర్వర్ పోయినప్పుడో మాత్రమే మళ్లీ అడుగుతుంది ([Remote Control](/guides/remote-control#what-ccam-does)). పేర్లు ఒకటే అయితే అలాంటి కాపీకి `--mcp-config` కంటే ప్రాధాన్యం ఉంటుంది. అందుకే `ccam mcp add`, `add-json`, `remove`, `import` గ్రూప్‌లోని ఇతర ఖాతాల దగ్గర ఉన్న కాపీలను కూడా అప్‌డేట్ చేస్తాయి:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

ఏదైనా కాపీ మారినప్పుడే `✓ Updated` లైన్ కనిపిస్తుంది. ccam పాత వెర్షన్ సృష్టించిన కాపీ, `ccam migrate` తర్వాత ఉన్న కాపీ కూడా ఇలాగే తాజాగా మారతాయి.

సెషన్ లోపల `claude mcp add` తో జోడించిన సర్వర్ ఆ ఖాతా `.claude.json` లో మాత్రమే చేరుతుంది. ఒట్టి `claude mcp add` లోకల్ స్కోప్‌ను వాడుతుంది: ఆ సర్వర్ ఆ ఒక్క ఖాతాకు, ఆ ఒక్క ఫోల్డర్‌లోనే లోడ్ అవుతుంది (`-s user` ఇస్తే ఆ ఖాతాకు ప్రతి ఫోల్డర్‌లోనూ అందుతుంది). ఇది జరిగే సమయానికి ccam ప్రాసెస్ స్థానంలో Claude Code నడుస్తూ ఉంటుంది. అందుకే ccam దీన్ని అప్పటికప్పుడు గమనించలేకపోతుంది; తర్వాతి ప్రారంభంలో తనిఖీ చేస్తుంది. `seen` ఫైల్‌లో `.claude.json` మార్పు సమయం, ఇప్పటికే చెప్పిన సర్వర్ పేర్లు ఉంటాయి. ఆ సమయం మారితే ccam పేర్లను గ్రూప్‌తో పోల్చి, ప్రతి కొత్త సర్వర్‌కు ఒక్కసారి సూచన ప్రింట్ చేస్తుంది; మీ ఇన్‌పుట్ కోసం ఆగదు. రెండు వ్యూహాల్లోనూ ఇలాగే జరుగుతుంది:

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

ఖాతా సెషన్‌లలో ఖాతా సొంత సర్వర్‌కే ప్రాధాన్యం. అందుకే గ్రూప్ సర్వర్ పేరే ఉన్న ఖాతా సొంత సర్వర్‌ను కూడా సూచన పేర్కొంటుంది.

`mcp_strategy = "sync"` అయితే సర్వర్లు `claude mcp list` లో, `/mcp` లో మామూలు యూజర్ సర్వర్లుగా కనిపిస్తాయి; ప్రారంభానికి ముందు ccam వాటిని ప్రతి ఖాతా `.claude.json` లో రాస్తుంది:

<!-- motion:mcp-sync -->

1. ccam గ్రూప్ `mcp.json` మార్పు సమయాన్ని `sync-stamp` తో, ఖాతా `.claude.json` ను తాను చివరిగా చూసినదానితో పోలుస్తుంది. రెండూ మారకపోతే ఇంకేమీ జరగదు. ఏదైనా మారితే, ప్రతి గ్రూప్ సర్వర్ ఇంకా `.claude.json` లో ఉందో లేదో కూడా చూసి, పోయిన కాపీని తిరిగి పెడుతుంది (`put back group default's MCP servers that were gone from account work's .claude.json: ctx`).
2. Claude Code సొంత లాక్‌ను తీసుకుంటుంది: ఫైల్ పక్కన `mkdir` తో సృష్టించే `.claude.json.lock` ఫోల్డర్. Claude Code లాక్ లైబ్రరీ లాగే గరిష్ఠంగా 2 సెకన్లు వేచి ఉంటుంది, 10 సెకన్ల కంటే పాత లాక్‌ను కాలం చెల్లినదిగా పరిగణిస్తుంది.
3. ప్రస్తుత `.claude.json` ను స్టేట్ ఫోల్డర్‌లోని `backups/` లో సేవ్ చేస్తుంది; అన్నిటికంటే కొత్తవైన 5 బ్యాకప్‌లను ఉంచుతుంది.
4. ప్రతి గ్రూప్ సర్వర్‌ను `mcpServers` లో పెడుతుంది; తాను ముందు రాసి, ఇప్పుడు గ్రూప్‌లో లేని సర్వర్లను తీసేస్తుంది. ఏదైనా మారినప్పుడే ఫైల్‌ను దాని అసలు మోడ్‌తో, ఒకే దశలో (అటామిక్‌గా) రాస్తుంది. తాను రాసిన తర్వాత ఎవరూ మార్చని కాపీలను మాత్రమే మారుస్తుంది లేదా తీసేస్తుంది. గ్రూప్ సర్వర్ పేరుతోనే ఖాతాకు సొంత సర్వర్ ఉంటే, ccam ఖాతా సర్వర్‌నే ఉంచి ఆ విషయం ఒక్కసారి చెబుతుంది: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`.
5. ప్రతి కాపీ హాష్‌తో కొత్త స్టాంప్‌ను నమోదు చేస్తుంది. Claude Code `--mcp-config` లేకుండా ప్రారంభమవుతుంది.

Claude Code నడుస్తున్నంతసేపు `.claude.json` ను మళ్లీ మళ్లీ రాస్తుంది. అందుకే ఖాతా సెషన్ ఏదైనా నడుస్తుంటే, Claude Code ను ఎలా ప్రారంభించినా సరే, ccam సింక్‌ను దాటవేసి `ccam: account work is already running, skipping MCP sync` అని చెబుతుంది. సింక్ విఫలమైతే `ccam: MCP sync failed (launching anyway): …` అని ప్రింట్ చేసి, అయినా ప్రారంభిస్తుంది.

### బయటకు రావడం, మళ్లీ చేరడం

MCP షేరింగ్ ఆపే ఖాతా (`ccam group leave`, `ccam group set --remove mcp`, `ccam group remove --leave`) గ్రూప్ సర్వర్లను ఉంచుకుంటుంది: ప్రణాళికలో భాగంగా ccam బ్యాకప్ తీసుకుని, వాటిని ఆ ఖాతా `.claude.json` లోకి కాపీ చేస్తుంది; అదే పేర్లతో ఉన్న ఖాతా సొంత సర్వర్లు అలాగే ఉంటాయి. `--fresh` ఇస్తే ఖాతాకు ఏ సర్వర్ రాదు; లోడ్ కావడం ఆగిపోయే సర్వర్లను ప్రణాళిక చూపిస్తుంది. ఆ సర్వర్లు ఉన్న గ్రూప్‌లో ఖాతా మళ్లీ చేరినప్పుడు, ఉంచుకున్న కాపీల్లో ఎవరూ మార్చనివి తొలగిపోతాయి. దాంతో ఆ తర్వాత గ్రూప్‌లో జరిగే మార్పులు ఆ ఖాతాకు చేరతాయి.

`ccam mcp import` ఖాతా సొంత సర్వర్లను దాని గ్రూప్‌లోకి తరలిస్తుంది:

<!-- motion:mcp-import -->

ccam ఖాతా సర్వర్లను, అంటే దాని సొంత సర్వర్లను, ఒకే ఫోల్డర్ కోసం ఉన్నవాటిని చదువుతుంది. ఒక్కోదాన్ని గ్రూప్‌లో అదే పేరుతో ఉన్న సర్వర్‌తో పోలుస్తుంది; కీల క్రమాన్ని, ఖాళీలను పట్టించుకోదు. ఫోల్డర్ సర్వర్ ప్రతి ఫోల్డర్‌లో పనిచేసే గ్రూప్ సర్వర్ అవుతుంది (`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`). ఒకే పేరుకు రెండు వేర్వేరు ఫోల్డర్ నిర్వచనాలు ఉంటే ccam తిరస్కరిస్తుంది. ప్లగిన్ సర్వర్లను ప్లగినే తెస్తుంది కాబట్టి, వాటిని తరలించమని ccam సూచించదు. గ్రూప్‌లో లేని సర్వర్, లేదా అదే నిర్వచనంతో గ్రూప్‌లో ఉన్న సర్వర్ కాపీ అవుతుంది. మిగతా ఖాతాలన్నీ వాడేది గ్రూప్ నిర్వచనమే కాబట్టి, నిర్వచనం వేరుగా ఉన్నదాన్ని ccam దాటవేస్తుంది:

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

`--force` ఇస్తే ccam ముందుగా పాత `mcp.json` ను గ్రూప్ ఫోల్డర్‌లోని `.ccam-backup/<time>/mcp.json` లో సేవ్ చేసి, ఆ తర్వాత గ్రూప్ సర్వర్‌ను మార్చేస్తుంది. ఆపై స్టేట్ ఫోల్డర్‌లో బ్యాకప్ తీసుకుని, అదే లాక్ కింద, కాపీ చేసిన ఎంట్రీలను (సొంతవీ, ఫోల్డర్‌వీ కలిపి ఒకేసారి) ఖాతా `.claude.json` నుంచి తీసేస్తుంది. ఫైల్‌ను చదివినప్పటి నుంచి ఆ ఎంట్రీలు తొలగిపోయే వరకు ccam గ్రూప్ `mcp.json` ను లాక్ చేసే ఉంచుతుంది; దాంతో ఈ మధ్యలో ఎవరూ ఆ సర్వర్‌ను గ్రూప్ నుంచి తీసేయలేరు. పేర్లు ఒకటే అయితే గ్రూప్ ఎంట్రీ కంటే ఖాతా ఎంట్రీకే ప్రాధాన్యం ఉంటుంది కాబట్టి ఈ జాగ్రత్త అవసరం. `--keep-local` ఇస్తే ఎంట్రీలు ఖాతా `.claude.json` లోనే ఉంటాయి.

## భద్రత, ప్రత్యేక సందర్భాలు

- **సైన్-ఇన్‌లు.** OAuth తో సైన్ ఇన్ అయ్యే సర్వర్లు తమ టోకెన్‌లను సర్వర్ జాబితాలో కాకుండా ప్రతి ఖాతా `.credentials.json` (`mcpOAuth`) లో ఉంచుతాయి. అందుకే సర్వర్‌ను షేర్ చేసినా దాని సైన్-ఇన్ షేర్ కాదు; ప్రతి ఖాతాలో ఒక్కసారి `/mcp` తో సైన్ ఇన్ చేయండి. ccam సైన్-ఇన్‌లను ఎప్పుడూ కాపీ చేయదు, [`ccam migrate`](/features/migrate) కూడా చేయదు: రిఫ్రెష్ టోకెన్‌ను కాపీ చేస్తే, అదే టోకెన్ ఉన్న మిగతా అన్ని చోట్లా లాగ్ అవుట్ అవుతుంది. మరో ఖాతా సైన్ ఇన్ అయి ఉండి, ఈ ఖాతా సైన్ ఇన్ కాని సర్వర్లను [`ccam ext`](/features/ext), `ccam doctor` చూపిస్తాయి. కొత్త ఖాతాలో ఏ సైన్-ఇన్‌లు లేవో `ccam next --continue` చెబుతుంది. గ్రూప్‌కు లాగిన్ ఫైల్ ఎప్పుడూ చేరదు.
- **నడుస్తున్న ఖాతాలు.** `import` సర్వర్లను గ్రూప్‌కు కాపీ చేస్తుంది, కానీ నడుస్తున్న ఖాతా సొంత ఎంట్రీలను అలాగే వదిలి ఆ విషయం చెబుతుంది; సెషన్ ముగిశాక మళ్లీ రన్ చేయండి. సింక్ నడుస్తున్న ఖాతాలను దాటవేస్తుంది. ccam లేకుండా ప్రారంభించిన Claude Code సెషన్‌లను కూడా ఈ రెండూ గుర్తిస్తాయి.
- **Remote Control కోసం కాపీలు.** నడుస్తున్న ఖాతా కాపీని ccam ముట్టుకోదు: `Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` `mcp_strategy = "sync"` అయితే ప్రతి ప్రారంభంలోనూ సింక్ జరుగుతుంది కాబట్టి, అప్‌డేట్ చేయాల్సింది ఏమీ ఉండదు.
- **పాడైన ఫైళ్లు.** `.claude.json` సరైన JSON కాకపోతే సింక్ దాన్ని ముట్టుకోకుండా ఎర్రర్‌ను చెబుతుంది. 2 సెకన్లలో లాక్ దొరకకపోతే ccam `could not lock … (Claude Code is writing the file)` అని చెబుతుంది.
- **MCP ను షేర్ చేయని ఖాతాలు.** అలాంటి ఖాతాను `import` తిరస్కరిస్తుంది; ముందుగా ఆ ఖాతాను MCP ను షేర్ చేసే గ్రూప్‌లో చేర్చమని చెబుతుంది (`ccam group join <group> side`).
- **గ్రూప్ పేర్లు.** `-g` గ్రూప్ పేరును మాత్రమే తీసుకుంటుంది. ఆ పేరు `groups/` కింద ఫోల్డర్ పేరు అవుతుంది కాబట్టి, `../x` వంటి పేర్లను ccam తిరస్కరిస్తుంది.

## సంబంధిత పేజీలు

- [ఖాతాల మధ్య షేరింగ్](/features/share)
- [ఉన్న సెటప్‌ను కాపీ చేయడం](/features/migrate)
- [ccam తో Remote Control వాడటం](/guides/remote-control)
- [కమాండ్ రిఫరెన్స్](/docs/commands)
