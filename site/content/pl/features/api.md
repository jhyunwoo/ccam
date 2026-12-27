---
title: "Konta z kluczem API"
description: "ccam add --api dodaje konto z kluczem do API Anthropic lub bramy. ccam pobiera klucz przy starcie ze zmiennej albo polecenia i nigdy go nie zapisuje."
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

Konto z kluczem API uruchamia Claude Code z kluczem API, a nie z loginem subskrypcji Claude. Może to być klucz do API Anthropic albo do dowolnego endpointu, który obsługuje ten sam format Messages, na przykład do bramy LiteLLM lub OpenRouter. ccam nie przechowuje klucza. Pobiera go przy każdym starcie konta ze zmiennej środowiskowej albo z polecenia, na przykład z menedżera haseł, i przekazuje wyłącznie temu jednemu procesowi Claude Code.

## Użycie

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

Konto z kluczem API dołącza do grup jak każde inne konto (domyślnie do grupy `default`, która współdzieli ustawienia, `CLAUDE.md`, rozszerzenia i serwery MCP) i działa ze skrótami, z `ccam folder` i z `ccam ext`.

## Opcje

| Opcja | Co robi | Domyślnie |
| --- | --- | --- |
| `--api` | Dodaje konto z kluczem API zamiast logowania | wyłączone |
| `--key-from env:NAME` | Pobiera klucz ze zmiennej środowiskowej `NAME` | |
| `--key-from command:COMMAND` | Uruchamia `COMMAND` (przez `sh -c`, a w systemie Windows dosłownie w `cmd /d /s /c "…"`, z zachowaniem cudzysłowów) i bierze pierwszy wypisany wiersz | |
| `--base-url <url>` | Endpoint (`ANTHROPIC_BASE_URL`) | API Anthropic |
| `--auth api-key\|bearer` | Wysyła klucz jako `ANTHROPIC_API_KEY` (`x-api-key`) albo jako `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`, którego zwykle oczekują bramy) | `api-key` |
| `--model <model>` | Model (`ANTHROPIC_MODEL`) | domyślny model Claude Code |

Ustawienia trafiają do `config.toml`:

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

## Jak to działa

Przy każdym uruchomieniu konta, po zwykłych sprawdzeniach i przed startem Claude Code:

1. ccam pobiera klucz: dla `env:` ze środowiska, a dla `command:` przez uruchomienie polecenia z limitem czasu 30 sekund. Polecenie może poprosić w terminalu o hasło, a jego wyjście błędów też trafia do terminala. Jeśli klucz jest pusty, ccam przerywa uruchomienie i wskazuje, skąd miał pochodzić klucz.
2. Usuwa każdą odziedziczoną zmienną, która decyduje o tym, jak Claude Code się loguje i którego dostawcy używa:
   - klucze i tokeny: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`, `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`;
   - endpoint: `ANTHROPIC_BASE_URL`, `ANTHROPIC_UNIX_SOCKET`, `ANTHROPIC_MODEL`;
   - przełączniki dostawcy: `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_USE_ANTHROPIC_AWS`, `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`, `CLAUDE_CODE_USE_MANTLE`, `CLAUDE_CODE_USE_GATEWAY`.

   Dzięki temu klucz ustawiony w powłoce do innych celów nie trafi do tego konta, a login subskrypcji nie przesłoni klucza konta.
3. Ustawia `ANTHROPIC_BASE_URL` i `ANTHROPIC_MODEL`, jeśli je podano, a klucz jako `ANTHROPIC_API_KEY` lub `ANTHROPIC_AUTH_TOKEN`.

Konta z loginem subskrypcji dostają odziedziczone środowisko bez zmian, tak jak dotąd. W sesji interaktywnej Claude Code może raz zapytać, czy użyć klucza, który znalazł w środowisku.

## Konta z tokenem setup-token

`claude setup-token` wypisuje długotrwały token subskrypcji Claude, przeznaczony dla komputerów, na których nie można zalogować się w przeglądarce. ccam może uruchomić konto z takim tokenem:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

Tak jak klucza API, ccam nie zapisuje tokena. Odczytuje go przy każdym uruchomieniu i przekazuje temu Claude Code jako `CLAUDE_CODE_OAUTH_TOKEN`, po usunięciu tych samych odziedziczonych zmiennych.

- Endpoint użycia nie odpowiada na taki token. `ccam usage` pokazuje to, co Claude Code zgłosił na pasku stanu lub przy limicie, a do tego czasu `usage not known yet`.
- Automatyczny wybór bierze takie konto pod uwagę tylko wtedy, gdy znane jest jego użycie 5-godzinne, i tylko z `--cross-org` lub `cross_org = true`, bo ccam nie wie, czyja to subskrypcja. `auto_switch` nigdy nie przenosi sesji na to konto ani z niego.

## Bezpieczeństwo i przypadki brzegowe

- ccam nigdy nie zapisuje klucza w `config.toml`, w pamięci podręcznej ani w logu, a `ccam --dry-run gw` go nie odczytuje: próbne uruchomienie nie wykonuje źródła `command:`. Zamiast klucza pokazuje endpoint, model i to, skąd klucz pochodzi:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  Każda odziedziczona zmienna, którą ccam usuwa przy uruchomieniu, pojawia się na początku jako `env -u <name>`. Jeśli źródłem jest `env:`, a zmienna jest pusta, próbne uruchomienie kończy się błędem, tak samo jak prawdziwe.
- `ccam add --api` od razu sprawdza źródło `env:` i ostrzega, jeśli zmienna jest pusta; źródło `command:` ccam uruchamia dopiero przy starcie konta.
- `ccam login` i `ccam logout` odrzucają konto z kluczem API, bo takie konto nie ma loginu. `ccam doctor` pokazuje jego endpoint i źródło klucza oraz ostrzega, gdy zmienna `env:` jest pusta.
- `ccam usage` pokazuje przy nim `no limits (API)`. `ccam next --auto`, `--fallback` i `ccam pick` wybierają tylko spośród kont z subskrypcją, bo klucz API nie ma 5-godzinnego ani tygodniowego limitu, który dałoby się porównać.
- Współdzielony `settings.json` z blokiem `env` albo z `apiKeyHelper` obowiązuje na każdym koncie w grupie, także na kontach z kluczem API. Trzymaj ustawienia dostawcy poza współdzielonymi ustawieniami albo umieść konto z kluczem API w grupie bez `settings`.
- Klucz lub token zostaje przy swoim koncie: gdy z sesji tego konta uruchamiasz inne konto, ccam go nie przekazuje dalej.

## Powiązane

- [Dodawanie kont](/features/accounts)
- [Przełączanie kont](/features/launch)
- [Opis poleceń](/docs/commands)
