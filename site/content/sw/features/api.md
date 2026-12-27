---
title: "Akaunti za ufunguo wa API"
description: "ccam add --api huongeza akaunti ya ufunguo wa API kwa API ya Anthropic au gateway; ufunguo husomwa wakati wa kuanza kutoka kigezo au amri, bila kuhifadhiwa."
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

Akaunti ya ufunguo wa API huanzisha Claude Code kwa ufunguo wa API (API key) badala ya taarifa za kuingia za usajili wa Claude. Ufunguo unaweza kuwa wa API ya Anthropic au wa endpoint yoyote inayotumia muundo ule ule wa Messages, kama gateway ya LiteLLM au OpenRouter. ccam haihifadhi ufunguo. Huusoma kila akaunti inapoanza, kutoka kigezo cha mazingira au kutoka kwenye amri, kwa mfano ya kidhibiti cha nywila (password manager), na huukabidhi kwa mchakato huo wa Claude Code pekee.

## Jinsi ya kutumia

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

Akaunti ya ufunguo wa API hujiunga na vikundi kama akaunti nyingine yoyote (kwa chaguo-msingi kikundi cha `default`, kinachoshiriki mipangilio, `CLAUDE.md`, viendelezi na seva za MCP), na hutumika pamoja na njia fupi, `ccam folder` na `ccam ext`.

## Chaguo

| Chaguo | Inachofanya | Chaguo-msingi |
| --- | --- | --- |
| `--api` | Huongeza akaunti ya ufunguo wa API badala ya kuingia | imezimwa |
| `--key-from env:NAME` | Husoma ufunguo kutoka kigezo cha mazingira `NAME` | |
| `--key-from command:COMMAND` | Huendesha `COMMAND` (kwa `sh -c`, au kwenye Windows kama ilivyoandikwa ndani ya `cmd /d /s /c "…"`, alama za nukuu zikibaki) na hutumia mstari wa kwanza inaouchapisha | |
| `--base-url <url>` | Endpoint (`ANTHROPIC_BASE_URL`) | API ya Anthropic |
| `--auth api-key\|bearer` | Hutuma ufunguo kama `ANTHROPIC_API_KEY` (`x-api-key`) au kama `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`, ambayo gateway kwa kawaida huhitaji) | `api-key` |
| `--model <model>` | Model (`ANTHROPIC_MODEL`) | Chaguo-msingi la Claude Code |

Mipangilio huhifadhiwa katika `config.toml`:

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

## Jinsi inavyofanya kazi

Katika kila uanzishaji wa akaunti, baada ya ukaguzi wa kawaida na kabla Claude Code haijaanza:

1. ccam husoma ufunguo: `env:` kutoka kwenye mazingira, `command:` kwa kuendesha amri yenye muda wa kusubiri usiozidi sekunde 30. Amri inaweza kuomba nywila kwenye terminal; matokeo yake ya hitilafu (error output) nayo huenda kwenye terminal. Ufunguo ukiwa mtupu, uanzishaji husimama kwa ujumbe unaosema ufunguo ulitarajiwa kutoka wapi.
2. Huondoa kila kigezo kilichorithiwa kinachoamua jinsi Claude Code inavyoingia au mtoa huduma inayemtumia:
   - funguo na tokeni: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`, `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`;
   - endpoint: `ANTHROPIC_BASE_URL`, `ANTHROPIC_UNIX_SOCKET`, `ANTHROPIC_MODEL`;
   - swichi za mtoa huduma: `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_USE_ANTHROPIC_AWS`, `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`, `CLAUDE_CODE_USE_MANTLE`, `CLAUDE_CODE_USE_GATEWAY`.

   Ufunguo uliowekwa kwenye shell yako kwa ajili ya kazi nyingine hauwezi kuifikia akaunti hii, na taarifa za kuingia za usajili wa Claude haziwezi kupewa kipaumbele kuliko ufunguo wake.
3. Huweka `ANTHROPIC_BASE_URL` na `ANTHROPIC_MODEL` vikiwa vimetolewa, na ufunguo kama `ANTHROPIC_API_KEY` au `ANTHROPIC_AUTH_TOKEN`.

Akaunti zinazoingia kwa usajili wa Claude hubaki na mazingira zinayoyarithi, kama awali. Katika kipindi shirikishi, Claude Code inaweza kuuliza mara moja tu kama itumie ufunguo inaoupata katika mazingira.

## Akaunti za setup-token

`claude setup-token` huchapisha tokeni ya muda mrefu ya usajili wa Claude, kwa kompyuta ambazo huwezi kuingia kwa kivinjari. ccam inaweza kuanzisha akaunti kwa tokeni kama hiyo:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

Kama ilivyo kwa ufunguo wa API, ccam haihifadhi tokeni. Huisoma kila inapoanzisha akaunti na kuipitisha kwa Claude Code hiyo kama `CLAUDE_CODE_OAUTH_TOKEN`, baada ya kuondoa vigezo vile vile vilivyorithiwa.

- Endpoint ya matumizi haijibu tokeni ya aina hii. `ccam usage` huonyesha kile ambacho Claude Code iliripoti kwenye mstari wa hali au kwenye kikomo, na `usage not known yet` hadi hapo.
- Uchaguzi wa kiotomatiki huichukua akaunti hiyo tu matumizi yake ya saa 5 yakijulikana, na tu kwa `--cross-org` au `cross_org = true`, kwa kuwa ccam haiwezi kujua tokeni hiyo ni ya usajili wa nani. `auto_switch` haihamishi kamwe kipindi kwenda kwa akaunti hiyo wala kutoka kwake.

## Usalama na hali maalum

- Ufunguo hauandikwi kamwe katika `config.toml`, cache wala log, na `ccam --dry-run gw` haiusomi: chanzo cha `command:` hakiendeshwi katika uendeshaji wa majaribio. Badala yake, uendeshaji wa majaribio huonyesha endpoint, model na mahali ufunguo unapotoka:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  Kigezo kilichorithiwa ambacho uanzishaji hukiondoa huonekana kama `env -u <name>` mwanzoni. Kwa chanzo cha `env:` ambacho kigezo chake ni tupu, uendeshaji wa majaribio hushindwa kama uanzishaji ungeshindwa.
- `ccam add --api` hukagua chanzo cha `env:` papo hapo na huonya ikiwa kigezo ni tupu; chanzo cha `command:` hakiendeshwi hadi wakati wa uanzishaji.
- `ccam login` na `ccam logout` hukataa akaunti ya ufunguo wa API, kwa kuwa haina taarifa za kuingia. `ccam doctor` huonyesha endpoint yake na chanzo cha ufunguo, na huonya kigezo cha `env:` kikiwa tupu.
- `ccam usage` huonyesha `no limits (API)` kwa akaunti hiyo. `ccam next --auto`, `--fallback` na `ccam pick` huchagua kati ya akaunti zinazoingia kwa usajili wa Claude pekee, kwa sababu ufunguo wa API hauna kikomo cha saa 5 wala cha wiki cha kulinganisha.
- `settings.json` inayoshirikiwa yenye sehemu ya `env` au `apiKeyHelper` hutumika kwa kila akaunti katika kikundi, akaunti za ufunguo wa API zikiwemo. Weka mipangilio ya mtoa huduma nje ya mipangilio inayoshirikiwa, au weka akaunti ya ufunguo wa API katika kikundi kisicho na `settings`.
- Ufunguo au tokeni hubaki na akaunti yake: ukianzisha akaunti nyingine kutoka ndani ya kipindi cha akaunti hii, ccam haiupitishi.

## Zinazohusiana

- [Kuongeza akaunti](/features/accounts)
- [Kubadili akaunti](/features/launch)
- [Marejeo ya amri](/docs/commands)
