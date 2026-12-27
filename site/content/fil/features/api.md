---
title: "Mga API key account"
description: "Nagdadagdag ang ccam add --api ng API key account (API ng Anthropic o gateway); binabasa ang key sa pagsisimula mula sa variable o command, at hindi iniimbak."
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

Sinisimulan ng API key account ang Claude Code gamit ang API key sa halip na login ng Claude subscription. Puwedeng para sa API ng Anthropic ang key, o para sa anumang endpoint na gumagamit ng parehong Messages format, gaya ng LiteLLM o OpenRouter gateway. Hindi iniimbak ng ccam ang key. Binabasa nito ang key tuwing magsisimula ang account, mula sa environment variable o sa command gaya ng password manager, at sa Claude Code process na iyon lang nito ibinibigay.

## Paggamit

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

Sumasali sa mga group ang API key account gaya ng ibang account (bilang default, sa group na `default`, na nagshe-share ng settings, `CLAUDE.md`, mga extension at MCP server), at gumagana ito sa mga shortcut, `ccam folder` at `ccam ext`.

## Mga option

| Option | Ano ang ginagawa nito | Default |
| --- | --- | --- |
| `--api` | Magdagdag ng API key account sa halip na mag-log in | off |
| `--key-from env:NAME` | Basahin ang key mula sa environment variable na `NAME` | |
| `--key-from command:COMMAND` | Patakbuhin ang `COMMAND` (gamit ang `sh -c`, o sa Windows, gaya ng pagkaka-type sa loob ng `cmd /d /s /c "…"`, kasama ang mga quote) at gamitin ang unang linyang ipi-print nito | |
| `--base-url <url>` | Ang endpoint (`ANTHROPIC_BASE_URL`) | Ang API ng Anthropic |
| `--auth api-key\|bearer` | Ipadala ang key bilang `ANTHROPIC_API_KEY` (`x-api-key`) o bilang `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`, na karaniwang hinihingi ng mga gateway) | `api-key` |
| `--model <model>` | Ang model (`ANTHROPIC_MODEL`) | Default ng Claude Code |

Naka-store ang settings sa `config.toml`:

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

## Paano ito gumagana

Sa bawat pagsisimula ng account, pagkatapos ng karaniwang mga pagsusuri at bago magsimula ang Claude Code:

1. Binabasa ng ccam ang key: mula sa environment kapag `env:`, at sa pagpapatakbo ng command na may 30 segundong timeout kapag `command:`. Puwedeng humingi ng password ang command sa terminal; sa terminal din napupunta ang error output nito. Kapag walang laman ang key, humihinto ang pagsisimula na may mensaheng nagsasabi kung saan inaasahan ang key.
2. Inaalis nito ang bawat minanang variable na nagtatakda kung paano magsa-sign in ang Claude Code o kung aling provider ang gagamitin nito:
   - ang mga key at token: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`, `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`;
   - ang endpoint: `ANTHROPIC_BASE_URL`, `ANTHROPIC_UNIX_SOCKET`, `ANTHROPIC_MODEL`;
   - ang mga switch ng provider: `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_USE_ANTHROPIC_AWS`, `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`, `CLAUDE_CODE_USE_MANTLE`, `CLAUDE_CODE_USE_GATEWAY`.

   Kaya hindi makakarating sa account na ito ang key na itinakda mo sa shell para sa ibang bagay, at hindi rin mauuna sa key nito ang isang subscription login.
3. Itinatakda nito ang `ANTHROPIC_BASE_URL` at `ANTHROPIC_MODEL` kapag ibinigay, at ang key bilang `ANTHROPIC_API_KEY` o `ANTHROPIC_AUTH_TOKEN`.

Gaya ng dati, nananatili ang minanang environment ng mga account na may subscription login. Sa isang interactive session, puwedeng magtanong nang isang beses ang Claude Code kung gagamitin ang key na nakita nito sa environment.

## Mga setup-token account

Nagpi-print ang `claude setup-token` ng pangmatagalang token para sa isang Claude subscription, para sa mga computer na hindi ka makakapag-sign in gamit ang browser. Puwedeng simulan ng ccam ang isang account gamit ang ganoong token:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

Gaya ng sa API key, hindi iniimbak ng ccam ang token. Binabasa nito ito sa bawat pagsisimula at ipinapasa sa Claude Code na iyon bilang `CLAUDE_CODE_OAUTH_TOKEN`, matapos alisin ang parehong mga minanang variable.

- Hindi sumasagot ang usage endpoint sa ganoong token. Ipinapakita ng `ccam usage` ang iniulat ng Claude Code sa status line o sa limit, at `usage not known yet` hanggang doon.
- Kinukuha lang ng mga awtomatikong pagpili ang account kapag alam ang 5-oras na usage nito, at kapag may `--cross-org` o `cross_org = true` lang, dahil hindi masasabi ng ccam kung kaninong subscription ang token. Hindi kailanman inililipat ng `auto_switch` ang isang session papunta o mula rito.

## Kaligtasan at mga espesyal na kaso

- Hindi kailanman isinusulat ang key sa `config.toml`, sa cache o sa log, at hindi ito binabasa ng `ccam --dry-run gw`: hindi pinapatakbo ng dry run ang source na `command:`. Ipinapakita na lang ng dry run ang endpoint, ang model at kung saan galing ang key:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  Lumalabas sa simula bilang `env -u <name>` ang minanang variable na inaalis ng pagsisimula. Kapag `env:` ang source at walang laman ang variable nito, pumapalya ang dry run gaya ng pagpalya ng mismong pagsisimula.
- Agad na sinusuri ng `ccam add --api` ang source na `env:` at nagbababala ito kapag walang laman ang variable; hindi pinapatakbo ang source na `command:` hangga't hindi nagsisimula ang account.
- Tinatanggihan ng `ccam login` at `ccam logout` ang API key account, dahil wala itong login. Ipinapakita ng `ccam doctor` ang endpoint nito at kung saan galing ang key, at nagbababala ito kapag walang laman ang variable ng `env:`.
- `no limits (API)` ang ipinapakita ng `ccam usage` para rito. Sa mga subscription account lang pumipili ang `ccam next --auto`, `--fallback` at `ccam pick`, dahil walang 5-oras o lingguhang limit ang API key na maikukumpara.
- Nalalapat sa bawat account sa group, pati sa mga API key account, ang shared na `settings.json` na may `env` block o `apiKeyHelper`. Huwag isama sa shared na settings ang mga setting ng provider, o ilagay ang API key account sa group na walang `settings`.
- Nananatili sa account nito ang key o token: kapag nagsimula ka ng ibang account mula sa loob ng session ng account na ito, hindi ito ipinapasa ng ccam.

## Kaugnay

- [Pagdaragdag ng mga account](/features/accounts)
- [Pag-switch ng account](/features/launch)
- [Sanggunian ng mga command](/docs/commands)
