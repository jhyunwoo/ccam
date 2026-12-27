---
title: "Asusan API key"
description: "ccam add --api yana ƙara asusun API key don API na Anthropic ko gateway; ccam yana karanta key ɗin a farawa daga variable ko umarni, ba ya ajiye shi."
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

Asusun API key yana fara Claude Code da API key maimakon shigar Claude ta tsarin biyan kuɗi. Key ɗin zai iya kasancewa na API na Anthropic, ko na kowane endpoint da ke amfani da tsarin Messages iri ɗaya, kamar gateway na LiteLLM ko OpenRouter. ccam ba ya ajiye key ɗin. Yana karanta shi duk lokacin da asusun ya fara, daga environment variable ko daga umarni kamar password manager, sannan ya miƙa shi ga wannan process na Claude Code kaɗai.

## Amfani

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

Asusun API key yana shiga rukunoni kamar kowane asusu (ta tsohuwa rukunin `default`, wanda ke raba saituna, `CLAUDE.md`, extensions da sabobin MCP), kuma yana aiki da gajerun umarni, `ccam folder` da `ccam ext`.

## Zaɓuɓɓuka

| Zaɓi | Abin da yake yi | Tsoho |
| --- | --- | --- |
| `--api` | Ƙara asusun API key maimakon shiga | a kashe |
| `--key-from env:NAME` | Karanta key ɗin daga environment variable `NAME` | |
| `--key-from command:COMMAND` | Gudanar da `COMMAND` (da `sh -c`, ko a Windows kamar yadda aka rubuta shi a cikin `cmd /d /s /c "…"`, alamomin zance suna nan yadda suke), sannan a yi amfani da layin farko da ya buga | |
| `--base-url <url>` | Endpoint ɗin (`ANTHROPIC_BASE_URL`) | API na Anthropic |
| `--auth api-key\|bearer` | Aika key ɗin a matsayin `ANTHROPIC_API_KEY` (`x-api-key`) ko `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`, wanda gateways suka fi buƙata) | `api-key` |
| `--model <model>` | Model ɗin (`ANTHROPIC_MODEL`) | Model ɗin tsoho na Claude Code |

ccam yana ajiye saitunan a `config.toml`:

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

## Yadda yake aiki

A kowace farawar asusun, bayan dubawar da aka saba yi, kafin Claude Code ya fara aiki:

1. ccam yana karanta key ɗin: `env:` daga environment, `command:` kuma ta gudanar da umarnin da iyakar lokaci ta daƙiƙa 30. Umarnin zai iya tambayar kalmar sirri a terminal; saƙonnin kuskurensa ma suna zuwa terminal. Idan key ɗin ba shi da komai, farawar tana tsayawa da saƙon da ke faɗin inda ake sa ran samun key ɗin.
2. Yana cire duk wani variable da aka gada wanda ke zaɓar yadda Claude Code ke shiga, ko wane mai samar da model (provider) yake amfani da shi:
   - keys da tokens: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`, `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`;
   - endpoint: `ANTHROPIC_BASE_URL`, `ANTHROPIC_UNIX_SOCKET`, `ANTHROPIC_MODEL`;
   - maɓallan zaɓin provider: `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_USE_ANTHROPIC_AWS`, `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`, `CLAUDE_CODE_USE_MANTLE`, `CLAUDE_CODE_USE_GATEWAY`.

   Ta haka key da ka saita a shell ɗinka don wani abu dabam ba zai iya kaiwa wannan asusun ba, kuma shiga ta tsarin biyan kuɗi ba za ta iya rinjayar key ɗinsa ba.
3. Yana saita `ANTHROPIC_BASE_URL` da `ANTHROPIC_MODEL` idan an ba da su, da kuma key ɗin a matsayin `ANTHROPIC_API_KEY` ko `ANTHROPIC_AUTH_TOKEN`.

Asusan da ke shiga ta tsarin biyan kuɗi suna riƙe environment ɗin da suka gada, kamar da. A zaman mu'amala, Claude Code zai iya tambaya sau ɗaya ko ya yi amfani da key ɗin da ya samu a environment.

## Asusan setup-token

`claude setup-token` yana buga token mai tsawon rai na tsarin biyan kuɗi na Claude, don kwamfutocin da ba za ka iya shiga da burauza a cikinsu ba. ccam zai iya fara asusu da irin wannan token:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

Kamar API key, ccam ba ya ajiye token ɗin. Yana karanta shi a kowace farawa, ya miƙa wa wannan Claude Code a matsayin `CLAUDE_CODE_OAUTH_TOKEN`, bayan ya cire variables ɗin da aka gada iri ɗaya.

- Endpoint na amfani ba ya amsa irin wannan token. `ccam usage` yana nuna abin da Claude Code ya ruwaito a layin matsayi ko a iyaka, da `usage not known yet` har sai hakan ya faru.
- Zaɓin atomatik yana ɗaukar asusun ne kawai idan an san amfaninsa na awa 5, kuma sai tare da `--cross-org` ko `cross_org = true`, domin ccam ba zai iya sanin tsarin biyan kuɗin wane ne token ɗin ba. `auto_switch` ba ya taɓa matsar da zama zuwa gare shi ko daga gare shi.

## Tsaro da yanayi na musamman

- ccam ba ya taɓa rubuta key ɗin a `config.toml`, a cache ko a log, kuma `ccam --dry-run gw` ba ya karanta shi: dry run ba ya gudanar da tushen `command:`. Maimakon haka, dry run yana nuna endpoint ɗin, model ɗin da inda key ɗin ke fitowa:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  Variable da aka gada wanda farawar ke cirewa yana bayyana kamar `env -u <name>` a farkon layin. Da tushen `env:` wanda variable ɗinsa ba shi da komai, dry run ɗin yana gazawa kamar yadda farawar za ta gaza.
- `ccam add --api` yana duba tushen `env:` nan take, kuma yana gargaɗi idan variable ɗin ba shi da komai; tushen `command:` kuwa ba ya gudana sai lokacin farawa.
- `ccam login` da `ccam logout` suna ƙin asusun API key, domin ba shi da shiga. `ccam doctor` yana nuna endpoint ɗinsa da tushen key ɗinsa, kuma yana gargaɗi idan variable na `env:` ba shi da komai.
- `ccam usage` yana nuna `no limits (API)` a layinsa. `ccam next --auto`, `--fallback` da `ccam pick` suna zaɓa daga asusan tsarin biyan kuɗi kaɗai, domin API key ba shi da iyakar awa 5 ko ta mako da za a kwatanta.
- `settings.json` da ake rabawa, mai sashen `env` ko `apiKeyHelper`, yana aiki ga kowane asusu a rukunin, har da asusan API key. Ka bar saitunan provider a wajen saitunan da ake rabawa, ko ka saka asusun API key a rukunin da ba ya raba `settings`.
- Key ko token yana zama da asusunsa: idan ka fara wani asusu daga cikin zaman wannan, ccam ba ya miƙa shi.

## Masu alaƙa

- [Ƙara asusai](/features/accounts)
- [Sauya asusai](/features/launch)
- [Bayanin umarnai](/docs/commands)
