---
title: "API key கணக்குகள்"
description: "ccam add --api, Anthropic API-க்கோ ஒரு gateway-க்கோ API key கணக்கைச் சேர்க்கும். தொடக்கத்தில் key-ஐ ஒரு மாறியிலிருந்தோ கட்டளையிலிருந்தோ படிக்கும்; சேமிக்காது."
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

API key கணக்கு, Claude சந்தா உள்நுழைவுக்குப் பதிலாக ஓர் API key கொண்டு Claude Code-ஐத் தொடங்கும். அந்த key Anthropic-இன் API-க்கானதாக இருக்கலாம்; அதே Messages வடிவத்தை ஏற்கும் வேறு எந்த endpoint-க்கானதாகவும் இருக்கலாம் (LiteLLM அல்லது OpenRouter gateway போன்றவை). ccam இந்த key-ஐச் சேமிப்பதில்லை. கணக்கு தொடங்கும் ஒவ்வொரு முறையும், ஒரு சூழல் மாறியிலிருந்தோ கடவுச்சொல் மேலாளர் போன்ற ஒரு கட்டளையிலிருந்தோ அதைப் படித்து, அந்த Claude Code process-க்கு மட்டுமே கொடுக்கும்.

## பயன்படுத்தும் முறை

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

மற்ற கணக்குகளைப் போலவே API key கணக்கும் குழுக்களில் சேரும் (இயல்பாக `default` குழுவில்; அது அமைப்புகள், `CLAUDE.md`, நீட்டிப்புகள், MCP சர்வர்களைப் பகிரும்). குறுக்குவழிகள், `ccam folder`, `ccam ext` ஆகியவையும் இதனுடன் வேலை செய்யும்.

## Options

| Option | என்ன செய்யும் | இயல்புநிலை |
| --- | --- | --- |
| `--api` | உள்நுழைவதற்குப் பதிலாக API key கணக்கைச் சேர்க்கும் | முடக்கம் |
| `--key-from env:NAME` | `NAME` என்ற சூழல் மாறியிலிருந்து key-ஐப் படிக்கும் | |
| `--key-from command:COMMAND` | `COMMAND`-ஐ இயக்கி (`sh -c` கொண்டு; Windows-இல், நீங்கள் தட்டச்சு செய்தபடியே, மேற்கோள் குறிகளுடன் `cmd /d /s /c "…"`-க்குள்), அது அச்சிடும் முதல் வரியைப் பயன்படுத்தும் | |
| `--base-url <url>` | endpoint (`ANTHROPIC_BASE_URL`) | Anthropic-இன் API |
| `--auth api-key\|bearer` | key-ஐ `ANTHROPIC_API_KEY` (`x-api-key`) ஆகவோ `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`; gateways பொதுவாக இதையே கேட்கும்) ஆகவோ அனுப்பும் | `api-key` |
| `--model <model>` | model (`ANTHROPIC_MODEL`) | Claude Code-இன் இயல்புநிலை |

ccam இந்த அமைப்புகளை `config.toml`-இல் சேமிக்கும்:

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

## இது எப்படி வேலை செய்கிறது

கணக்கின் ஒவ்வொரு தொடக்கத்திலும், வழக்கமான சரிபார்ப்புகள் முடிந்து Claude Code தொடங்குவதற்கு முன்:

1. ccam key-ஐப் படிக்கும்: `env:` என்றால் சூழலிலிருந்து; `command:` என்றால் அந்தக் கட்டளையை இயக்கி, அதிகபட்சம் 30 வினாடிகள் காத்திருக்கும். கட்டளை டெர்மினலில் கடவுச்சொல் கேட்கலாம்; அதன் பிழை output-உம் டெர்மினலுக்கே வரும். key காலியாக இருந்தால், அது எங்கே இருக்க வேண்டும் என்று சொல்லும் செய்தியுடன் தொடக்கம் நின்றுவிடும்.
2. Claude Code எப்படி உள்நுழைகிறது, எந்த provider-ஐப் பயன்படுத்துகிறது என்பதைத் தீர்மானிக்கும் மாறிகள் சூழலில் ஏற்கெனவே இருந்தால், அவை அனைத்தையும் நீக்கும்:
   - keys, tokens: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`, `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`;
   - endpoint: `ANTHROPIC_BASE_URL`, `ANTHROPIC_UNIX_SOCKET`, `ANTHROPIC_MODEL`;
   - provider-ஐத் தேர்ந்தெடுக்கும் மாறிகள்: `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_USE_ANTHROPIC_AWS`, `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`, `CLAUDE_CODE_USE_MANTLE`, `CLAUDE_CODE_USE_GATEWAY`.

   இதனால் வேறொரு வேலைக்காக உங்கள் shell-இல் அமைத்த key இந்தக் கணக்கைச் சென்றடையாது; சந்தா உள்நுழைவும் இந்தக் கணக்கின் key-ஐவிட முன்னுரிமை பெறாது.
3. நீங்கள் கொடுத்திருந்தால் `ANTHROPIC_BASE_URL`, `ANTHROPIC_MODEL` இரண்டையும் அமைக்கும்; key-ஐ `ANTHROPIC_API_KEY` ஆகவோ `ANTHROPIC_AUTH_TOKEN` ஆகவோ அமைக்கும்.

சந்தா உள்நுழைவு உள்ள கணக்குகளுக்கு, முன்பு போலவே சூழலை ccam மாற்றாமல் அப்படியே அனுப்பும். interactive அமர்வில், சூழலில் கண்டுபிடிக்கும் key-ஐப் பயன்படுத்தலாமா என்று Claude Code ஒருமுறை கேட்கலாம்.

## Setup-token கணக்குகள்

`claude setup-token`, உலாவி மூலம் உள்நுழைய முடியாத கணினிகளுக்காக, ஒரு Claude சந்தாவுக்கான நீண்ட காலம் செல்லுபடியாகும் token-ஐ அச்சிடும். அப்படிப்பட்ட token கொண்டும் ஒரு கணக்கை ccam தொடங்க முடியும்:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

API key போலவே, ccam இந்த token-ஐயும் சேமிப்பதில்லை. ஒவ்வொரு தொடக்கத்திலும் அதைப் படித்து, மேலே சொன்ன அதே மாறிகளை நீக்கிய பிறகு, அந்த Claude Code-க்கு `CLAUDE_CODE_OAUTH_TOKEN` ஆகக் கொடுக்கும்.

- usage endpoint இப்படிப்பட்ட token-க்குப் பதில் தராது. Claude Code நிலை வரியிலோ வரம்பிலோ தெரிவித்ததை `ccam usage` காட்டும்; அதுவரை `usage not known yet` என்று காட்டும்.
- அதன் 5 மணி நேரப் பயன்பாடு தெரிந்தால் மட்டுமே, `--cross-org` அல்லது `cross_org = true` இருந்தால் மட்டுமே, தானியங்கித் தேர்வுகள் அந்தக் கணக்கை எடுக்கும்; அந்த token யாருடைய சந்தாவுக்குரியது என்பதை ccam அறிய முடியாது. `auto_switch` எந்த அமர்வையும் அந்தக் கணக்குக்கோ அதிலிருந்தோ நகர்த்தாது.

## பாதுகாப்பும் சிறப்புச் சூழல்களும்

- ccam key-ஐ `config.toml`-இலோ, cache-இலோ, log-இலோ ஒருபோதும் எழுதாது. `ccam --dry-run gw`-உம் அதைப் படிக்காது: dry run ஒரு `command:` மூலத்தை இயக்காது. அதற்குப் பதிலாக endpoint, model, key எங்கிருந்து வரும் என்பதை dry run காட்டும்:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  சூழலில் ஏற்கெனவே இருந்து தொடக்கம் நீக்கும் ஒவ்வொரு மாறியும், வரியின் தொடக்கத்தில் `env -u <name>` ஆகத் தெரியும். `env:` மூலத்தின் மாறி காலியாக இருந்தால், தொடக்கம் தோல்வியடைவது போலவே dry run-உம் தோல்வியடையும்.
- `ccam add --api` ஒரு `env:` மூலத்தை உடனே சரிபார்த்து, மாறி காலியாக இருந்தால் எச்சரிக்கும். `command:` மூலத்தையோ தொடக்கத்தின்போது மட்டுமே இயக்கும்.
- API key கணக்குக்கு உள்நுழைவு இல்லாததால், `ccam login`, `ccam logout` இரண்டும் அதை மறுக்கும். `ccam doctor` அதன் endpoint-ஐயும் key எங்கிருந்து வருகிறது என்பதையும் காட்டும்; `env:` மாறி காலியாக இருந்தால் எச்சரிக்கும்.
- `ccam usage` அதற்கு `no limits (API)` என்று காட்டும். API key-க்கு ஒப்பிடுவதற்கு 5 மணி நேர வரம்போ வாராந்திர வரம்போ இல்லை. அதனால் `ccam next --auto`, `--fallback`, `ccam pick` ஆகியவை சந்தாக் கணக்குகளுக்குள் மட்டுமே தேர்ந்தெடுக்கும்.
- பகிரப்பட்ட `settings.json`-இல் `env` பகுதியோ `apiKeyHelper`-ஓ இருந்தால், அது API key கணக்குகள் உட்படக் குழுவின் எல்லாக் கணக்குகளுக்கும் பொருந்தும். provider அமைப்புகளைப் பகிரப்பட்ட அமைப்புகளில் வைக்காதீர்கள்; அல்லது API key கணக்கை `settings`-ஐப் பகிராத குழுவில் வையுங்கள்.
- key-உம் token-உம் தன் கணக்கிடமே இருக்கும்: இந்தக் கணக்கின் அமர்வுக்குள்ளிருந்து இன்னொரு கணக்கைத் தொடங்கினால், ccam அதை அதற்குக் கொடுக்காது.

## தொடர்புடைய பக்கங்கள்

- [கணக்குகளைச் சேர்த்தல்](/features/accounts)
- [கணக்குகளுக்கு இடையே மாறுதல்](/features/launch)
- [கட்டளைக் குறிப்பு](/docs/commands)
