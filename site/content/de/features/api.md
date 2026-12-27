---
title: "API-Schlüssel-Konten"
description: "ccam add --api legt ein API-Schlüssel-Konto für Anthropic oder Gateways an. Der Schlüssel kommt beim Start aus Variable oder Befehl und wird nie gespeichert."
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

Ein API-Schlüssel-Konto startet Claude Code mit einem API-Schlüssel statt mit der Anmeldung eines Claude-Abos. Der Schlüssel kann für die API von Anthropic gelten oder für jeden Endpunkt, der dasselbe Messages-Format spricht, etwa ein LiteLLM- oder OpenRouter-Gateway. ccam speichert den Schlüssel nicht. Es liest ihn bei jedem Start des Kontos aus einer Umgebungsvariable oder über einen Befehl, etwa einen Passwortmanager, und gibt ihn nur an diesen einen Claude Code-Prozess weiter.

## Verwendung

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

Ein API-Schlüssel-Konto tritt Gruppen bei wie jedes andere Konto (standardmäßig der Gruppe `default`, die Einstellungen, `CLAUDE.md`, Erweiterungen und MCP-Server teilt) und funktioniert mit Kurzbefehlen, `ccam folder` und `ccam ext`.

## Optionen

| Option | Wirkung | Standard |
| --- | --- | --- |
| `--api` | Ein API-Schlüssel-Konto hinzufügen, statt sich anzumelden | aus |
| `--key-from env:NAME` | Den Schlüssel aus der Umgebungsvariable `NAME` lesen | |
| `--key-from command:COMMAND` | `COMMAND` ausführen (mit `sh -c` oder unter Windows wörtlich in `cmd /d /s /c "…"`, Anführungszeichen bleiben erhalten) und die erste ausgegebene Zeile verwenden | |
| `--base-url <url>` | Der Endpunkt (`ANTHROPIC_BASE_URL`) | Die API von Anthropic |
| `--auth api-key\|bearer` | Den Schlüssel als `ANTHROPIC_API_KEY` (`x-api-key`) oder als `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`, was Gateways meist erwarten) senden | `api-key` |
| `--model <model>` | Das Modell (`ANTHROPIC_MODEL`) | Standard von Claude Code |

Die Einstellungen stehen in `config.toml`:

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

## So funktioniert es

Bei jedem Start des Kontos, nach den üblichen Prüfungen und bevor Claude Code startet:

1. ccam liest den Schlüssel: bei `env:` aus der Umgebung, bei `command:` durch Ausführen des Befehls mit einem Timeout von 30 Sekunden. Ein Befehl kann im Terminal nach einem Passwort fragen. Auch seine Fehlerausgabe landet im Terminal. Ist der Schlüssel leer, bricht der Start mit einer Meldung ab, die nennt, wo ccam den Schlüssel erwartet hat.
2. Es entfernt jede geerbte Variable, die bestimmt, wie sich Claude Code anmeldet oder welchen Anbieter es verwendet:
   - die Schlüssel und Tokens: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`, `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`;
   - den Endpunkt: `ANTHROPIC_BASE_URL`, `ANTHROPIC_UNIX_SOCKET`, `ANTHROPIC_MODEL`;
   - die Anbieterschalter: `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_USE_ANTHROPIC_AWS`, `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`, `CLAUDE_CODE_USE_MANTLE`, `CLAUDE_CODE_USE_GATEWAY`.

   Ein Schlüssel, den du in deiner Shell für etwas anderes gesetzt hast, kann dieses Konto nicht erreichen, und eine Abo-Anmeldung kann keinen Vorrang vor seinem Schlüssel bekommen.
3. Es setzt `ANTHROPIC_BASE_URL` und `ANTHROPIC_MODEL`, wenn sie angegeben sind, und den Schlüssel als `ANTHROPIC_API_KEY` oder `ANTHROPIC_AUTH_TOKEN`.

Konten mit Abo-Anmeldung behalten wie bisher die Umgebung, die sie erben. In einer interaktiven Sitzung fragt Claude Code unter Umständen einmal, ob es den Schlüssel verwenden soll, den es in der Umgebung findet.

## Setup-Token-Konten

`claude setup-token` gibt ein langlebiges Token für ein Claude-Abo aus, für Computer, auf denen du dich nicht im Browser anmelden kannst. ccam kann ein Konto mit einem solchen Token starten:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

Wie einen API-Schlüssel speichert ccam das Token nicht. Es liest es bei jedem Start und gibt es als `CLAUDE_CODE_OAUTH_TOKEN` an dieses Claude Code weiter, nachdem es dieselben geerbten Variablen entfernt hat.

- Der Nutzungsendpunkt antwortet auf ein solches Token nicht. `ccam usage` zeigt, was Claude Code in der Statuszeile oder an einem Limit gemeldet hat, und bis dahin `usage not known yet`.
- Die automatische Auswahl nimmt das Konto nur, wenn seine 5-Stunden-Nutzung bekannt ist, und nur mit `--cross-org` oder `cross_org = true`, weil ccam nicht erkennen kann, zu wessen Abo das Token gehört. `auto_switch` verschiebt nie eine Sitzung zu diesem Konto oder von ihm weg.

## Sicherheit und Sonderfälle

- Der Schlüssel landet nie in `config.toml`, einem Cache oder einem Protokoll, und `ccam --dry-run gw` liest ihn nicht: Eine `command:`-Quelle führt ccam bei einem Probelauf nicht aus. Stattdessen zeigt der Probelauf den Endpunkt, das Modell und die Herkunft des Schlüssels:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  Eine geerbte Variable, die der Start entfernt, erscheint am Anfang als `env -u <name>`. Bei einer `env:`-Quelle mit leerer Variable schlägt der Probelauf fehl, wie es auch der Start täte.
- `ccam add --api` prüft eine `env:`-Quelle sofort und warnt, wenn die Variable leer ist. Eine `command:`-Quelle läuft erst beim Start.
- `ccam login` und `ccam logout` lehnen ein API-Schlüssel-Konto ab, da es keine Anmeldung hat. `ccam doctor` zeigt seinen Endpunkt und seine Schlüsselquelle und warnt, wenn eine `env:`-Variable leer ist.
- `ccam usage` zeigt dafür `no limits (API)`. `ccam next --auto`, `--fallback` und `ccam pick` wählen nur unter Abo-Konten, weil ein API-Schlüssel kein 5-Stunden- oder Wochenlimit hat, das sich vergleichen ließe.
- Eine geteilte `settings.json` mit einem `env`-Block oder `apiKeyHelper` gilt für jedes Konto der Gruppe, auch für API-Schlüssel-Konten. Halte Anbietereinstellungen aus geteilten Einstellungen heraus oder nimm das API-Schlüssel-Konto in eine Gruppe ohne `settings` auf.
- Ein Schlüssel oder Token bleibt bei seinem Konto: Startest du aus einer Sitzung dieses Kontos heraus ein anderes Konto, gibt ccam es nicht weiter.

## Siehe auch

- [Konten hinzufügen](/features/accounts)
- [Konten wechseln](/features/launch)
- [Befehlsreferenz](/docs/commands)
