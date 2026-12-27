---
title: "API కీ ఖాతాలు"
description: "ccam add --api తో Anthropic API లేదా గేట్‌వే కోసం API కీ ఖాతాను జోడించండి. ccam కీని ప్రారంభంలో వేరియబుల్ నుంచో కమాండ్ నుంచో చదువుతుంది, ఎప్పుడూ నిల్వ చేయదు."
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

API కీ ఖాతా Claude Code ను Claude సబ్‌స్క్రిప్షన్ లాగిన్‌తో కాకుండా API కీతో ప్రారంభిస్తుంది. ఆ కీ Anthropic API కోసం కావచ్చు, లేదా అదే Messages ఫార్మాట్‌ను పాటించే ఏ ఎండ్‌పాయింట్ కోసమైనా కావచ్చు; ఉదాహరణకు LiteLLM లేదా OpenRouter గేట్‌వే. ccam కీని నిల్వ చేయదు. ఖాతా ప్రారంభమైన ప్రతిసారీ ఎన్విరాన్‌మెంట్ వేరియబుల్ నుంచి గానీ, పాస్‌వర్డ్ మేనేజర్ వంటి కమాండ్ నుంచి గానీ కీని చదివి, ఆ Claude Code ప్రాసెస్‌కు మాత్రమే అందిస్తుంది.

## ఎలా వాడాలి

```sh
ccam add api --api --key-from env:ANTHROPIC_KEY_WORK
ccam add gw --api --base-url https://llm.example.com --auth bearer \
  --model claude-sonnet-5-5 --key-from 'command:pass show llm/gateway-key'
ccam add mac --api --key-from 'command:security find-generic-password -s anthropic-api -w'
ccam gw -p "summarise the open issues"
ccam list
```

```console
$ ccam list
   #  Name      Shortcut  Email                   Groups   Last used
*  1  personal  -         me@example.com          default  2h ago
   2  gw        -         (API: llm.example.com)  default  -
```

API కీ ఖాతా కూడా మిగతా ఖాతాల్లాగే గ్రూప్‌లలో చేరుతుంది (డిఫాల్ట్‌గా `default` గ్రూప్‌లో; అది సెట్టింగ్‌లు, `CLAUDE.md`, ఎక్స్‌టెన్షన్లు, MCP సర్వర్లను షేర్ చేస్తుంది). షార్ట్‌కట్‌లు, `ccam folder`, `ccam ext` కూడా దానితో పనిచేస్తాయి.

## ఆప్షన్‌లు

| ఆప్షన్ | ఏం చేస్తుంది | డిఫాల్ట్ |
| --- | --- | --- |
| `--api` | లాగిన్ అవ్వడానికి బదులు API కీ ఖాతాను జోడిస్తుంది | ఆఫ్ |
| `--key-from env:NAME` | కీని `NAME` అనే ఎన్విరాన్‌మెంట్ వేరియబుల్ నుంచి చదువుతుంది | |
| `--key-from command:COMMAND` | `COMMAND` ను రన్ చేసి (`sh -c` తో; Windows లో అయితే మీరు టైప్ చేసినట్టే, కోట్స్‌తో సహా, `cmd /d /s /c "…"` లో), అది ప్రింట్ చేసే మొదటి లైన్‌ను కీగా వాడుతుంది | |
| `--base-url <url>` | ఎండ్‌పాయింట్ (`ANTHROPIC_BASE_URL`) | Anthropic API |
| `--auth api-key\|bearer` | కీని `ANTHROPIC_API_KEY` (`x-api-key`) గా గానీ, `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`; గేట్‌వేలు సాధారణంగా దీన్నే కోరతాయి) గా గానీ పంపుతుంది | `api-key` |
| `--model <model>` | మోడల్ (`ANTHROPIC_MODEL`) | Claude Code డిఫాల్ట్ |

ఈ సెట్టింగ్‌లు `config.toml` లో సేవ్ అవుతాయి:

```toml
[[profile]]
name = 'gw'
slot = 2

[profile.api]
base_url = 'https://llm.example.com'
key_from = 'command:pass show llm/gateway-key'
auth = 'bearer'
model = 'claude-sonnet-5-5'
```

## ఇది ఎలా పనిచేస్తుంది

ఖాతా ప్రారంభమైన ప్రతిసారీ, మామూలు తనిఖీలు అయ్యాక, Claude Code ప్రారంభమయ్యే ముందు:

1. ccam కీని చదువుతుంది: `env:` అయితే ఎన్విరాన్‌మెంట్ నుంచి; `command:` అయితే ఆ కమాండ్‌ను 30 సెకన్ల టైమ్‌అవుట్‌తో రన్ చేసి. కమాండ్ టెర్మినల్‌లో పాస్‌వర్డ్ అడగవచ్చు; దాని ఎర్రర్ అవుట్‌పుట్ కూడా టెర్మినల్‌కే వస్తుంది. కీ ఖాళీగా ఉంటే ప్రారంభం ఆగిపోతుంది; కీ ఎక్కడ ఉండాలో సందేశం చెబుతుంది.
2. Claude Code ఎలా సైన్ ఇన్ అవుతుందో, ఏ ప్రొవైడర్‌ను వాడుతుందో నిర్ణయించే వేరియబుల్స్ పేరెంట్ ప్రాసెస్ నుంచి వస్తే, ccam వాటన్నింటినీ తీసేస్తుంది:
   - కీలు, టోకెన్‌లు: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`, `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`;
   - ఎండ్‌పాయింట్: `ANTHROPIC_BASE_URL`, `ANTHROPIC_UNIX_SOCKET`, `ANTHROPIC_MODEL`;
   - ప్రొవైడర్ స్విచ్‌లు: `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_USE_ANTHROPIC_AWS`, `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`, `CLAUDE_CODE_USE_MANTLE`, `CLAUDE_CODE_USE_GATEWAY`.

   దాంతో వేరే పని కోసం మీ షెల్‌లో సెట్ చేసిన కీ ఈ ఖాతాకు చేరదు; ఈ ఖాతా కీ కంటే సబ్‌స్క్రిప్షన్ లాగిన్‌కు ప్రాధాన్యం రాదు.
3. ఇచ్చి ఉంటే `ANTHROPIC_BASE_URL`, `ANTHROPIC_MODEL` ను సెట్ చేస్తుంది; కీని `ANTHROPIC_API_KEY` గా గానీ `ANTHROPIC_AUTH_TOKEN` గా గానీ సెట్ చేస్తుంది.

సబ్‌స్క్రిప్షన్ లాగిన్ ఉన్న ఖాతాలకు పేరెంట్ ప్రాసెస్ నుంచి వచ్చిన ఎన్విరాన్‌మెంట్ ఎప్పటిలాగే ఉంటుంది. ఇంటరాక్టివ్ సెషన్‌లో, ఎన్విరాన్‌మెంట్‌లో కనిపించిన కీని వాడాలా అని Claude Code ఒక్కసారి అడగవచ్చు.

## Setup-token ఖాతాలు

`claude setup-token` ఒక Claude సబ్‌స్క్రిప్షన్ కోసం ఎక్కువ కాలం పనిచేసే టోకెన్‌ను ప్రింట్ చేస్తుంది; బ్రౌజర్‌తో సైన్ ఇన్ చేయలేని కంప్యూటర్ల కోసం ఇది. అలాంటి టోకెన్‌తో కూడా ccam ఒక ఖాతాను ప్రారంభించగలదు:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

API కీ లాగానే, ccam ఈ టోకెన్‌ను నిల్వ చేయదు. ప్రతి ప్రారంభంలో చదివి, అవే పేరెంట్ వేరియబుల్స్‌ను తీసేసిన తర్వాత, ఆ Claude Code కు `CLAUDE_CODE_OAUTH_TOKEN` గా అందిస్తుంది.

- వినియోగ ఎండ్‌పాయింట్ అలాంటి టోకెన్‌కు జవాబివ్వదు. `ccam usage` స్టేటస్ లైన్‌లో, లేదా పరిమితి వద్ద Claude Code నివేదించినదాన్ని చూపిస్తుంది; అప్పటిదాకా `usage not known yet` అని చూపిస్తుంది.
- ఆటోమేటిక్ ఎంపికలు ఆ ఖాతాను 5 గంటల వినియోగం తెలిసినప్పుడు మాత్రమే, అది కూడా `--cross-org` తో లేదా `cross_org = true` ఉంటేనే తీసుకుంటాయి; ఎందుకంటే ఆ టోకెన్ ఎవరి సబ్‌స్క్రిప్షన్‌దో ccam కు తెలియదు. `auto_switch` ఏ సెషన్‌నూ ఆ ఖాతాకు గానీ, ఆ ఖాతా నుంచి గానీ తరలించదు.

## భద్రత, ప్రత్యేక సందర్భాలు

- ccam కీని `config.toml` లో గానీ, కాష్‌లో గానీ, లాగ్‌లో గానీ ఎప్పుడూ రాయదు. `ccam --dry-run gw` కూడా కీని చదవదు: డ్రై రన్‌లో `command:` మూలం రన్ కాదు. కీకి బదులు అది ఎండ్‌పాయింట్‌ను, మోడల్‌ను, కీ ఎక్కడి నుంచి వస్తుందో చూపిస్తుంది:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  ప్రారంభంలో ccam తీసేసే వేరియబుల్ ఏదైనా పేరెంట్ ప్రాసెస్ నుంచి వస్తే, అది లైన్ మొదట్లో `env -u <name>` గా కనిపిస్తుంది. `env:` మూలంలోని వేరియబుల్ ఖాళీగా ఉంటే, ప్రారంభం విఫలమయ్యేట్టే డ్రై రన్ కూడా విఫలమవుతుంది.
- `env:` మూలాన్ని `ccam add --api` వెంటనే తనిఖీ చేసి, వేరియబుల్ ఖాళీగా ఉంటే హెచ్చరిస్తుంది; `command:` మూలాన్ని మాత్రం ప్రారంభం వరకు రన్ చేయదు.
- API కీ ఖాతాకు లాగిన్ ఉండదు కాబట్టి `ccam login`, `ccam logout` దాన్ని తిరస్కరిస్తాయి. `ccam doctor` దాని ఎండ్‌పాయింట్‌ను, కీ మూలాన్ని చూపిస్తుంది; `env:` వేరియబుల్ ఖాళీగా ఉంటే హెచ్చరిస్తుంది.
- `ccam usage` అలాంటి ఖాతాకు `no limits (API)` అని చూపిస్తుంది. API కీకి పోల్చడానికి 5 గంటల పరిమితి గానీ వారపు పరిమితి గానీ ఉండదు. అందుకే `ccam next --auto`, `--fallback`, `ccam pick` సబ్‌స్క్రిప్షన్ ఖాతాల్లో నుంచే ఎంచుకుంటాయి.
- షేర్ చేసిన `settings.json` లో `env` బ్లాక్ గానీ `apiKeyHelper` గానీ ఉంటే, అది API కీ ఖాతాలతో సహా గ్రూప్‌లోని ప్రతి ఖాతాకూ వర్తిస్తుంది. ప్రొవైడర్ సెట్టింగ్‌లను షేర్ చేసిన సెట్టింగ్‌లలో పెట్టకండి, లేదా API కీ ఖాతాను `settings` లేని గ్రూప్‌లో ఉంచండి.
- కీ లేదా టోకెన్ తన ఖాతాకే పరిమితం: ఈ ఖాతా సెషన్ లోపల నుంచి మరో ఖాతాను ప్రారంభిస్తే, ccam దాన్ని ఆ ఖాతాకు అందించదు.

## సంబంధిత పేజీలు

- [ఖాతాలను జోడించడం](/features/accounts)
- [ఖాతాల మధ్య మారడం](/features/launch)
- [కమాండ్ రిఫరెన్స్](/docs/commands)
