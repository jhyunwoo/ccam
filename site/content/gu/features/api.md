---
title: "API key એકાઉન્ટ"
description: "ccam add --api Anthropic ના API કે gateway માટે API key એકાઉન્ટ ઉમેરે છે. key ક્યારેય સેવ થતી નથી: દરેક લૉન્ચ વખતે ccam તેને variable કે કમાન્ડમાંથી વાંચે છે."
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

API key એકાઉન્ટ Claude subscription ના લૉગિનને બદલે API key વડે Claude Code શરૂ કરે છે. આ key Anthropic ના API ની હોઈ શકે, અથવા LiteLLM કે OpenRouter ના gateway જેવા, એ જ Messages ફૉર્મેટ સમજતા કોઈ પણ endpoint ની. ccam key સેવ કરતું નથી. એકાઉન્ટ શરૂ થાય ત્યારે દર વખતે તે key ને environment variable માંથી કે password manager જેવા કોઈ કમાન્ડમાંથી વાંચે છે, અને ફક્ત એ Claude Code process ને જ આપે છે.

## ઉપયોગ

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

API key એકાઉન્ટ પણ બીજાં એકાઉન્ટની જેમ ગ્રુપમાં જોડાય છે. ડિફૉલ્ટ રીતે તે `default` ગ્રુપમાં જાય છે, જે સેટિંગ્સ, `CLAUDE.md`, એક્સટેન્શન્સ અને MCP સર્વર શેર કરે છે. શૉર્ટકટ, `ccam folder` અને `ccam ext` પણ તેની સાથે કામ કરે છે.

## ઓપ્શન

| ઓપ્શન | શું કરે છે | ડિફૉલ્ટ |
| --- | --- | --- |
| `--api` | લૉગિન કરવાને બદલે API key એકાઉન્ટ ઉમેરે છે | બંધ |
| `--key-from env:NAME` | key ને environment variable `NAME` માંથી વાંચે છે | |
| `--key-from command:COMMAND` | `COMMAND` ચલાવે છે અને તે જે પહેલી લાઇન છાપે તેને key તરીકે વાપરે છે. કમાન્ડ `sh -c` વડે ચાલે છે; Windows પર તમે લખ્યો હોય એમ જ quotes સહિત `cmd /d /s /c "…"` ની અંદર ચાલે છે | |
| `--base-url <url>` | endpoint (`ANTHROPIC_BASE_URL`) | Anthropic નો API |
| `--auth api-key\|bearer` | key ને `ANTHROPIC_API_KEY` (`x-api-key`) તરીકે મોકલે છે, અથવા `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`) તરીકે. gateways સામાન્ય રીતે આ બીજી રીત માગે છે | `api-key` |
| `--model <model>` | મૉડલ (`ANTHROPIC_MODEL`) | Claude Code નું ડિફૉલ્ટ |

આ સેટિંગ્સ `config.toml` માં સેવ થાય છે:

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

## કેવી રીતે કામ કરે છે

એકાઉન્ટ દર વખતે લૉન્ચ થાય ત્યારે, સામાન્ય તપાસ પૂરી થયા પછી અને Claude Code શરૂ થાય તે પહેલાં, ccam આ પગલાં લે છે:

1. key વાંચે છે: `env:` હોય તો environment માંથી, અને `command:` હોય તો 30 સેકન્ડના timeout સાથે કમાન્ડ ચલાવીને. કમાન્ડ ટર્મિનલ પર password માગી શકે છે, અને તેનું error output પણ ટર્મિનલ પર જ આવે છે. key ખાલી મળે તો લૉન્ચ અટકી જાય છે, અને સંદેશ જણાવે છે કે key ક્યાંથી મળવાની હતી.
2. વારસામાં મળેલા જે variables નક્કી કરે છે કે Claude Code કેવી રીતે સાઇન ઇન કરે કે કયો provider વાપરે, તે બધા દૂર કરે છે:
   - key અને token: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`, `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`;
   - endpoint: `ANTHROPIC_BASE_URL`, `ANTHROPIC_UNIX_SOCKET`, `ANTHROPIC_MODEL`;
   - provider પસંદ કરતા switches: `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_USE_ANTHROPIC_AWS`, `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`, `CLAUDE_CODE_USE_MANTLE`, `CLAUDE_CODE_USE_GATEWAY`.

   તેથી તમારા શેલમાં બીજા કોઈ કામ માટે સેટ કરેલી key આ એકાઉન્ટ સુધી પહોંચી શકતી નથી, અને subscription ના લૉગિનને આ એકાઉન્ટની key કરતાં અગ્રતા મળી શકતી નથી.
3. `ANTHROPIC_BASE_URL` અને `ANTHROPIC_MODEL` આપ્યાં હોય તો તે સેટ કરે છે, અને key ને `ANTHROPIC_API_KEY` કે `ANTHROPIC_AUTH_TOKEN` તરીકે મૂકે છે.

subscription ના લૉગિનવાળાં એકાઉન્ટ પહેલાંની જેમ જ વારસામાં મળેલું environment જેમ છે તેમ રાખે છે. interactive સેશનમાં Claude Code એક વાર પૂછી શકે છે કે environment માં મળેલી key વાપરવી કે નહીં.

## Setup-token એકાઉન્ટ

`claude setup-token` Claude subscription માટે લાંબા સમય ચાલતો ટોકન છાપે છે, એવાં કમ્પ્યુટર માટે જ્યાં તમે બ્રાઉઝરથી સાઇન ઇન કરી શકતા નથી. ccam આવા ટોકનથી એકાઉન્ટ શરૂ કરી શકે છે:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

API key ની જેમ જ ccam ટોકન સેવ કરતું નથી. તે દરેક લૉન્ચ વખતે તેને વાંચે છે, અને એ જ વારસામાં મળેલા variables દૂર કર્યા પછી તેને એ Claude Code ને `CLAUDE_CODE_OAUTH_TOKEN` તરીકે આપે છે.

- usage endpoint આવા ટોકનનો જવાબ આપતું નથી. `ccam usage` સ્ટેટસ લાઇનમાં કે મર્યાદાએ Claude Code એ જે જણાવ્યું હોય તે બતાવે છે, અને ત્યાં સુધી `usage not known yet`.
- આપમેળે થતી પસંદગી આ એકાઉન્ટ ત્યારે જ લે છે જ્યારે તેનો 5 કલાકનો વપરાશ જાણીતો હોય, અને ફક્ત `--cross-org` કે `cross_org = true` સાથે, કારણ કે ટોકન કોના subscription નું છે તે ccam જાણી શકતું નથી. `auto_switch` કોઈ સેશનને આ એકાઉન્ટ પર કે તેના પરથી ક્યારેય ખસેડતું નથી.

## સલામતી અને ખાસ કિસ્સા

- key ક્યારેય `config.toml`, કૅશ કે log માં લખાતી નથી, અને `ccam --dry-run gw` તેને વાંચતું પણ નથી: dry run `command:` સ્રોતને ચલાવતું નથી. તેને બદલે dry run endpoint, મૉડલ અને key ક્યાંથી આવે છે તે બતાવે છે:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  લૉન્ચ જે વારસામાં મળેલો variable દૂર કરે, તે શરૂઆતમાં `env -u <name>` તરીકે દેખાય છે. `env:` સ્રોતનો variable ખાલી હોય, તો dry run પણ લૉન્ચની જેમ જ નિષ્ફળ જાય છે.
- `ccam add --api` `env:` સ્રોતને તરત તપાસે છે, અને variable ખાલી હોય તો ચેતવણી આપે છે. `command:` સ્રોત લૉન્ચ થાય ત્યાં સુધી ચાલતો નથી.
- API key એકાઉન્ટનું કોઈ લૉગિન હોતું નથી, તેથી `ccam login` અને `ccam logout` તેને નકારે છે. `ccam doctor` તેનું endpoint અને key નો સ્રોત બતાવે છે, અને `env:` variable ખાલી હોય ત્યારે ચેતવણી આપે છે.
- `ccam usage` તેના માટે `no limits (API)` બતાવે છે. `ccam next --auto`, `--fallback` અને `ccam pick` ફક્ત subscription વાળાં એકાઉન્ટમાંથી પસંદ કરે છે, કારણ કે API key માં સરખામણી કરવા જેવી કોઈ 5 કલાકની કે સાપ્તાહિક મર્યાદા નથી.
- શેર કરેલી `settings.json` માં `env` block કે `apiKeyHelper` હોય, તો તે API key એકાઉન્ટ સહિત ગ્રુપના દરેક એકાઉન્ટને લાગુ પડે છે. provider નાં સેટિંગ્સ શેર કરેલાં સેટિંગ્સમાં ન મૂકો, અથવા API key એકાઉન્ટને `settings` વગરના ગ્રુપમાં રાખો.
- key કે ટોકન પોતાના એકાઉન્ટ સાથે જ રહે છે: આ એકાઉન્ટના સેશનની અંદરથી તમે બીજું એકાઉન્ટ શરૂ કરો, તો ccam તેને આગળ આપતું નથી.

## સંબંધિત

- [એકાઉન્ટ ઉમેરવાં](/features/accounts)
- [એકાઉન્ટ સ્વિચ કરવું](/features/launch)
- [કમાન્ડ સંદર્ભ](/docs/commands)
