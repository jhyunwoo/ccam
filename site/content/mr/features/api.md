---
title: "API key खाती"
description: "ccam add --api Anthropic च्या API साठी किंवा gateway साठी API key खाते जोडते. ccam key कधीच साठवत नाही; खाते सुरू होताना ती variable किंवा कमांडमधून वाचते."
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

API key खाते Claude subscription च्या लॉगिनऐवजी API key ने Claude Code सुरू करते. ही key Anthropic च्या API साठी असू शकते, किंवा तोच Messages फॉरमॅट समजणाऱ्या कोणत्याही endpoint साठी (उदा. LiteLLM किंवा OpenRouter gateway). ccam key साठवत नाही. खाते सुरू होताना दर वेळी ccam ती environment variable मधून किंवा password manager सारख्या कमांडमधून वाचते, आणि फक्त त्या Claude Code process ला देते.

## वापर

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

API key खाते इतर खात्यांप्रमाणेच गटांमध्ये सामील होते (डीफॉल्टनुसार `default` गटात; हा गट सेटिंग्ज, `CLAUDE.md`, एक्स्टेंशन्स आणि MCP सर्व्हर शेअर करतो). शॉर्टकट, `ccam folder` आणि `ccam ext` सुद्धा त्याच्यासोबत चालतात.

## पर्याय

| पर्याय | काय करतो | डीफॉल्ट |
| --- | --- | --- |
| `--api` | लॉग इन करण्याऐवजी API key खाते जोडा | बंद |
| `--key-from env:NAME` | key `NAME` या environment variable मधून वाचा | |
| `--key-from command:COMMAND` | `COMMAND` चालवा (`sh -c` ने, किंवा Windows वर `cmd /d /s /c "…"` मध्ये जशी टाइप केली तशी, quotes तसेच ठेवून) आणि ती छापत असलेली पहिली ओळ वापरा | |
| `--base-url <url>` | endpoint (`ANTHROPIC_BASE_URL`) | Anthropic चा API |
| `--auth api-key\|bearer` | key `ANTHROPIC_API_KEY` (`x-api-key`) म्हणून किंवा `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`; gateways ना सहसा हेच हवे असते) म्हणून पाठवा | `api-key` |
| `--model <model>` | मॉडेल (`ANTHROPIC_MODEL`) | Claude Code चे डीफॉल्ट मॉडेल |

ccam या सेटिंग्ज `config.toml` मध्ये साठवते:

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

## हे कसे काम करते

खाते प्रत्येक वेळी सुरू होताना, नेहमीच्या तपासण्या झाल्यावर आणि Claude Code सुरू होण्याआधी ccam हे करते:

1. key वाचते: `env:` असेल तर environment मधून, आणि `command:` असेल तर 30 सेकंदांच्या timeout सह कमांड चालवून. कमांड टर्मिनलवर password विचारू शकते, आणि तिचा error output सुद्धा टर्मिनलवरच येतो. key रिकामी असेल तर Claude Code सुरू होत नाही, आणि key कुठे अपेक्षित होती ते सांगणारा संदेश येतो.
2. Claude Code कसे साइन इन करते किंवा कोणता provider वापरते हे ठरवणारे, वारशाने आलेले सगळे variables काढून टाकते:
   - keys आणि tokens: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`, `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`;
   - endpoint: `ANTHROPIC_BASE_URL`, `ANTHROPIC_UNIX_SOCKET`, `ANTHROPIC_MODEL`;
   - provider निवडणारे switches: `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_USE_ANTHROPIC_AWS`, `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`, `CLAUDE_CODE_USE_MANTLE`, `CLAUDE_CODE_USE_GATEWAY`.

   त्यामुळे तुमच्या shell मध्ये दुसऱ्या कामासाठी सेट केलेली key या खात्यापर्यंत पोहोचत नाही, आणि subscription लॉगिनला या खात्याच्या key पेक्षा प्राधान्य मिळू शकत नाही.
3. दिले असतील तर `ANTHROPIC_BASE_URL` आणि `ANTHROPIC_MODEL` सेट करते, आणि key `ANTHROPIC_API_KEY` किंवा `ANTHROPIC_AUTH_TOKEN` मध्ये ठेवते.

subscription लॉगिन असलेल्या खात्यांना वारशाने आलेले environment आधीसारखेच मिळते. interactive सत्रात environment मध्ये सापडलेली key वापरायची का, असे Claude Code एकदा विचारू शकते.

## Setup-token खाती

`claude setup-token` Claude subscription साठी दीर्घकाळ चालणारा token छापते, ज्या कॉम्प्युटरवर तुम्ही ब्राउझरने साइन इन करू शकत नाही त्यांच्यासाठी. ccam असा token वापरून खाते सुरू करू शकते:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

API key प्रमाणेच ccam हे token साठवत नाही. ते प्रत्येक सुरुवातीला वाचते आणि तेच वारशाने आलेले variables काढून टाकल्यानंतर त्या Claude Code ला `CLAUDE_CODE_OAUTH_TOKEN` म्हणून देते.

- वापराचा endpoint अशा token ला उत्तर देत नाही. `ccam usage` स्टेटस लाइनमध्ये किंवा मर्यादेवर Claude Code ने जे कळवले तेच दाखवते, आणि तोपर्यंत `usage not known yet` दाखवते.
- आपोआप होणाऱ्या निवडी हे खाते फक्त तेव्हाच घेतात जेव्हा त्याचा 5 तासांचा वापर माहीत असतो, आणि तेही फक्त `--cross-org` किंवा `cross_org = true` असेल तरच, कारण ते token कोणाच्या subscription चे आहे ते ccam ला समजत नाही. `auto_switch` कोणतेही सत्र या खात्याकडे किंवा या खात्यावरून कधीच हलवत नाही.

## सुरक्षितता आणि अपवादात्मक स्थिती

- ccam key कधीच `config.toml` मध्ये, cache मध्ये किंवा log मध्ये लिहीत नाही, आणि `ccam --dry-run gw` ती वाचतही नाही: dry run `command:` स्रोत चालवत नाही. त्याऐवजी dry run endpoint, मॉडेल आणि key कुठून येते ते दाखवतो:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  सुरू करताना काढून टाकला जाणारा, वारशाने आलेला variable ओळीच्या सुरुवातीला `env -u <name>` असा दिसतो. `env:` स्रोतातील variable रिकामा असेल, तर प्रत्यक्ष सुरू करताना जसे अयशस्वी होईल तसाच dry run सुद्धा अयशस्वी होतो.
- `ccam add --api` हे `env:` स्रोत लगेच तपासते, आणि variable रिकामा असेल तर इशारा देते. `command:` स्रोत मात्र ccam खाते सुरू होतानाच चालवते.
- API key खात्याला लॉगिन नसते, म्हणून `ccam login` आणि `ccam logout` असे खाते नाकारतात. `ccam doctor` त्याचा endpoint आणि key चा स्रोत दाखवते, आणि `env:` variable रिकामा असेल तर इशारा देते.
- `ccam usage` अशा खात्यासाठी `no limits (API)` दाखवते. `ccam next --auto`, `--fallback` आणि `ccam pick` फक्त subscription खात्यांमधूनच निवडतात, कारण API key ला तुलना करण्यासारखी 5 तासांची किंवा साप्ताहिक मर्यादा नसते.
- `env` block किंवा `apiKeyHelper` असलेली शेअर केलेली `settings.json` गटातील API key खात्यांसह प्रत्येक खात्याला लागू होते. provider च्या सेटिंग्ज शेअर केलेल्या सेटिंग्जमध्ये ठेवू नका, किंवा API key खाते `settings` शेअर न करणाऱ्या गटात ठेवा.
- key आणि token आपापल्या खात्यातच राहतात: या खात्याच्या सत्रातून दुसरे खाते सुरू केले, तर ccam त्यांना पुढे देत नाही.

## संबंधित

- [खाती जोडणे](/features/accounts)
- [खाते बदलणे](/features/launch)
- [कमांड संदर्भ](/docs/commands)
