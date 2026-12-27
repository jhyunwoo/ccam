---
title: "API key वाले अकाउंट"
description: "ccam add --api से Anthropic API या किसी gateway के लिए API key वाला अकाउंट जोड़ें; key हर लॉन्च पर variable या कमांड से पढ़ी जाती है, कभी सेव नहीं होती।"
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

API key वाला अकाउंट Claude Code को Claude सब्सक्रिप्शन के लॉगिन की जगह API key से शुरू करता है। key Anthropic के API की हो सकती है, या किसी भी ऐसे endpoint की जो उसी Messages फ़ॉर्मैट में बात करता हो, जैसे LiteLLM या OpenRouter gateway। ccam key सेव नहीं करता। अकाउंट जब भी शुरू होता है, ccam key को किसी environment variable से या password manager जैसी किसी कमांड से पढ़ता है, और केवल उसी Claude Code process को देता है।

## इस्तेमाल कैसे करें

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

API key वाला अकाउंट भी बाक़ी अकाउंट्स की तरह ग्रुप में जुड़ता है (डिफ़ॉल्ट रूप से `default` ग्रुप में, जो सेटिंग्स, `CLAUDE.md`, एक्सटेंशन और MCP सर्वर साझा करता है), और शॉर्टकट, `ccam folder` और `ccam ext` के साथ भी काम करता है।

## विकल्प

| विकल्प | यह क्या करता है | डिफ़ॉल्ट |
| --- | --- | --- |
| `--api` | लॉग इन करने की जगह API key वाला अकाउंट जोड़ता है | बंद |
| `--key-from env:NAME` | key को environment variable `NAME` से पढ़ता है | |
| `--key-from command:COMMAND` | `COMMAND` चलाता है (`sh -c` से, या Windows पर `cmd /d /s /c "…"` में ठीक वैसे जैसे टाइप किया हो, quotes समेत) और उसकी प्रिंट की हुई पहली लाइन इस्तेमाल करता है | |
| `--base-url <url>` | endpoint (`ANTHROPIC_BASE_URL`) | Anthropic का API |
| `--auth api-key\|bearer` | key को `ANTHROPIC_API_KEY` (`x-api-key`) के रूप में भेजता है, या `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`, जो gateways आम तौर पर माँगते हैं) के रूप में | `api-key` |
| `--model <model>` | मॉडल (`ANTHROPIC_MODEL`) | Claude Code का डिफ़ॉल्ट |

ये सेटिंग्स `config.toml` में सेव होती हैं:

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

## यह कैसे काम करता है

अकाउंट के हर लॉन्च पर, सामान्य जाँचों के बाद और Claude Code शुरू होने से पहले:

1. ccam key पढ़ता है: `env:` हो तो environment से, `command:` हो तो कमांड को 30 सेकंड के timeout के साथ चलाकर। कमांड टर्मिनल पर password माँग सकती है; उसके त्रुटि संदेश भी टर्मिनल पर ही आते हैं। key ख़ाली हो, तो लॉन्च रुक जाता है, और संदेश बताता है कि key कहाँ से मिलनी थी।
2. वह environment से आए हर उस variable को हटा देता है जो तय करता है कि Claude Code कैसे साइन इन करेगा या कौन-सा provider इस्तेमाल करेगा:
   - keys और tokens: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`, `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`;
   - endpoint: `ANTHROPIC_BASE_URL`, `ANTHROPIC_UNIX_SOCKET`, `ANTHROPIC_MODEL`;
   - provider चुनने वाले switches: `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_USE_ANTHROPIC_AWS`, `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`, `CLAUDE_CODE_USE_MANTLE`, `CLAUDE_CODE_USE_GATEWAY`।

   इसलिए आपके shell में किसी और काम के लिए सेट की गई key इस अकाउंट तक नहीं पहुँच सकती, और कोई सब्सक्रिप्शन लॉगिन इसकी key की जगह नहीं ले सकता।
3. अगर `ANTHROPIC_BASE_URL` और `ANTHROPIC_MODEL` दिए गए हों, तो वह इन्हें सेट करता है, और key को `ANTHROPIC_API_KEY` या `ANTHROPIC_AUTH_TOKEN` में रखता है।

सब्सक्रिप्शन लॉगिन वाले अकाउंट्स पहले की तरह वही environment पाते हैं जो उन्हें शुरू करने वाले shell से मिलता है। interactive session में Claude Code एक बार पूछ सकता है कि environment में मिली key इस्तेमाल करे या नहीं।

## Setup-token वाले अकाउंट

`claude setup-token` Claude सब्सक्रिप्शन के लिए एक लंबे समय तक चलने वाला token प्रिंट करता है, उन कंप्यूटरों के लिए जहाँ आप ब्राउज़र से साइन इन नहीं कर सकते। ccam ऐसे token से भी अकाउंट शुरू कर सकता है:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

API key की तरह ccam token को सेव नहीं करता। वह उसे हर लॉन्च पर पढ़ता है, वही inherited variables हटाने के बाद उसे उस Claude Code को `CLAUDE_CODE_OAUTH_TOKEN` के रूप में देता है।

- usage endpoint ऐसे token का जवाब नहीं देता। `ccam usage` वही दिखाता है जो Claude Code ने स्टेटस लाइन में या सीमा पर बताया था, और तब तक `usage not known yet`।
- अपने-आप होने वाले चुनाव इस अकाउंट को सिर्फ़ तब लेते हैं जब इसका 5 घंटे का उपयोग पता हो, और सिर्फ़ `--cross-org` या `cross_org = true` के साथ, क्योंकि ccam नहीं जान सकता कि token किसका सब्सक्रिप्शन है। `auto_switch` किसी session को इस अकाउंट पर या इससे कभी नहीं ले जाता।

## सुरक्षा और विशेष स्थितियाँ

- ccam key को कभी `config.toml`, किसी cache या log में नहीं लिखता, और `ccam --dry-run gw` उसे पढ़ता भी नहीं: dry run में `command:` वाला स्रोत नहीं चलता। इसकी जगह dry run endpoint, मॉडल और यह दिखाता है कि key कहाँ से आती है:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  environment से आया कोई variable लॉन्च में हटना हो, तो वह शुरुआत में `env -u <name>` बनकर दिखता है। `env:` स्रोत का variable ख़ाली हो, तो dry run भी वैसे ही विफल होता है जैसे लॉन्च होता।
- `ccam add --api` `env:` स्रोत को तुरंत जाँचता है और variable ख़ाली हो तो चेतावनी देता है; `command:` स्रोत लॉन्च तक नहीं चलता।
- `ccam login` और `ccam logout` API key वाले अकाउंट पर नहीं चलते, क्योंकि उसका कोई लॉगिन नहीं होता। `ccam doctor` उसका endpoint और key का स्रोत दिखाता है, और `env:` वाला variable ख़ाली हो तो चेतावनी देता है।
- `ccam usage` ऐसे अकाउंट के लिए `no limits (API)` दिखाता है। `ccam next --auto`, `--fallback` और `ccam pick` केवल सब्सक्रिप्शन वाले अकाउंट्स में से चुनते हैं, क्योंकि API key की कोई 5 घंटे या साप्ताहिक सीमा नहीं होती जिससे तुलना की जा सके।
- अगर साझा `settings.json` में `env` block या `apiKeyHelper` है, तो वह ग्रुप के हर अकाउंट पर लागू होता है, API key वाले अकाउंट्स पर भी। provider की सेटिंग्स साझा सेटिंग्स से बाहर रखें, या API key वाले अकाउंट को ऐसे ग्रुप में रखें जो `settings` साझा नहीं करता।
- key या token अपने अकाउंट के साथ ही रहता है: इस अकाउंट के किसी session के अंदर से आप कोई दूसरा अकाउंट शुरू करें, तो ccam उसे आगे नहीं देता।

## संबंधित

- [अकाउंट जोड़ना](/features/accounts)
- [अकाउंट स्विच करना](/features/launch)
- [कमांड संदर्भ](/docs/commands)
