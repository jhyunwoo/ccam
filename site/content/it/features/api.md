---
title: "Account con chiave API"
description: "ccam add --api aggiunge un account con chiave API per l'API di Anthropic o un gateway; ccam legge la chiave all'avvio da variabile o comando, senza salvarla."
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

Un account con chiave API avvia Claude Code con una chiave API invece che con il login di un abbonamento Claude. La chiave può essere quella dell'API di Anthropic o di qualsiasi endpoint che usi lo stesso formato Messages, come un gateway LiteLLM o OpenRouter. ccam non salva la chiave: la legge a ogni avvio dell'account, da una variabile d'ambiente o da un comando, per esempio quello di un gestore di password, e la passa solo a quel processo di Claude Code.

## Utilizzo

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

Un account con chiave API entra nei gruppi come qualsiasi altro account (per impostazione predefinita nel gruppo `default`, che condivide impostazioni, `CLAUDE.md`, estensioni e server MCP) e funziona con le scorciatoie, con `ccam folder` e con `ccam ext`.

## Opzioni

| Opzione | Cosa fa | Predefinito |
| --- | --- | --- |
| `--api` | Aggiunge un account con chiave API invece di fare il login | disattivata |
| `--key-from env:NAME` | Legge la chiave dalla variabile d'ambiente `NAME` | |
| `--key-from command:COMMAND` | Esegue `COMMAND` (con `sh -c` oppure, su Windows, come se lo digitassi in `cmd /d /s /c "…"`, virgolette comprese) e usa la prima riga che stampa | |
| `--base-url <url>` | L'endpoint (`ANTHROPIC_BASE_URL`) | l'API di Anthropic |
| `--auth api-key\|bearer` | Invia la chiave come `ANTHROPIC_API_KEY` (`x-api-key`) oppure come `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`, la forma che di solito vogliono i gateway) | `api-key` |
| `--model <model>` | Il modello (`ANTHROPIC_MODEL`) | quello predefinito di Claude Code |

ccam salva queste impostazioni in `config.toml`:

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

## Come funziona

A ogni avvio dell'account, dopo i soliti controlli e prima che Claude Code parta:

1. ccam legge la chiave: con `env:` dall'ambiente, con `command:` eseguendo il comando, che ha 30 secondi di tempo. Il comando può chiederti una password nel terminale, dove finisce anche il suo output di errore. Se la chiave è vuota, l'avvio si ferma con un messaggio che indica dove ccam si aspettava di trovarla.
2. Toglie ogni variabile ereditata che decide come Claude Code si autentica o quale provider usa:
   - le chiavi e i token: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`, `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`;
   - l'endpoint: `ANTHROPIC_BASE_URL`, `ANTHROPIC_UNIX_SOCKET`, `ANTHROPIC_MODEL`;
   - i selettori del provider: `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_USE_ANTHROPIC_AWS`, `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`, `CLAUDE_CODE_USE_MANTLE`, `CLAUDE_CODE_USE_GATEWAY`.

   Così una chiave che hai impostato nella shell per altri scopi non arriva a questo account, e il login di un abbonamento non può avere la precedenza sulla sua chiave.
3. Imposta `ANTHROPIC_BASE_URL` e `ANTHROPIC_MODEL`, se li hai indicati, e la chiave come `ANTHROPIC_API_KEY` o `ANTHROPIC_AUTH_TOKEN`.

Gli account con il login di un abbonamento continuano a ricevere l'ambiente ereditato senza modifiche. In una sessione interattiva Claude Code può chiederti, una sola volta, se usare la chiave che trova nell'ambiente.

## Account con setup-token

`claude setup-token` stampa un token di lunga durata per un abbonamento Claude, pensato per i computer su cui non puoi accedere con un browser. ccam può avviare un account con un token del genere:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

Come per una chiave API, ccam non salva il token. Lo legge a ogni avvio e lo passa a quel Claude Code come `CLAUDE_CODE_OAUTH_TOKEN`, dopo aver tolto le stesse variabili ereditate.

- L'endpoint dell'utilizzo non risponde a un token di questo tipo. `ccam usage` mostra ciò che Claude Code ha riportato nella riga di stato o a un limite, e `usage not known yet` finché non ha nulla.
- Le scelte automatiche prendono l'account solo quando il suo utilizzo su 5 ore è noto, e solo con `--cross-org` o `cross_org = true`, perché ccam non può sapere di chi sia l'abbonamento a cui appartiene il token. `auto_switch` non sposta mai una sessione da o verso questo account.

## Sicurezza e casi limite

- La chiave non finisce mai in `config.toml`, in una cache o in un log, e `ccam --dry-run gw` non la legge, perché un dry run non esegue una sorgente `command:`. Il dry run mostra invece l'endpoint, il modello e da dove arriva la chiave:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  All'inizio della riga, ogni variabile ereditata che l'avvio toglie compare come `env -u <name>`. Con una sorgente `env:` la cui variabile è vuota, il dry run fallisce come fallirebbe l'avvio.
- `ccam add --api` controlla subito una sorgente `env:` e ti avvisa se la variabile è vuota; una sorgente `command:`, invece, viene eseguita solo all'avvio.
- `ccam login` e `ccam logout` rifiutano un account con chiave API, perché non ha un login. `ccam doctor` ne mostra l'endpoint e la sorgente della chiave, e avvisa quando una variabile `env:` è vuota.
- Per questo account `ccam usage` mostra `no limits (API)`. `ccam next --auto`, `--fallback` e `ccam pick` scelgono solo tra gli account con abbonamento, perché una chiave API non ha un limite di 5 ore o settimanale da confrontare.
- Un `settings.json` condiviso con un blocco `env` o con `apiKeyHelper` vale per tutti gli account del gruppo, compresi quelli con chiave API. Tieni le impostazioni del provider fuori dalle impostazioni condivise, oppure metti l'account con chiave API in un gruppo senza `settings`.
- Una chiave o un token restano con il loro account: quando da una sessione di questo account ne avvii un altro, ccam non li passa.

## Pagine correlate

- [Aggiungere account](/features/accounts)
- [Cambiare account](/features/launch)
- [Riferimento dei comandi](/docs/commands)
