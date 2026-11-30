---
title: "CLAUDE_CONFIG_DIR wyjaśnione"
description: "Co robi CLAUDE_CONFIG_DIR w Claude Code, co jest zapisane w tym folderze, gdzie macOS przechowuje login i które pliki można współdzielić między kontami."
updated: 2026-11-29
order: 4
translation: machine
sourceHash: "e6982b4bbd14"
---

`CLAUDE_CONFIG_DIR` wskazuje Claude Code folder, którego ma używać zamiast `~/.claude`. Trafia do niego wszystko, co dotyczy konta: login, ustawienia, serwery MCP, pluginy i historia rozmów. Gdy wskażesz różne foldery, dostaniesz osobne konta.

```sh
CLAUDE_CONFIG_DIR=~/.claude-work claude
```

## Czy Claude Code oficjalnie obsługuje CLAUDE_CONFIG_DIR?

Tak. Claude Code wymienia tę zmienną wśród swoich [zmiennych środowiskowych](https://code.claude.com/docs/en/env-vars) jako sposób na zmianę folderu konfiguracji, „przydatny do uruchamiania kilku kont równolegle”, a [przewodnik po uwierzytelnianiu](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts) używa jej do logowania na kilka kont. Zmienną możesz ustawić w powłoce lub w ustawieniach użytkownika, ale nie w ustawieniach projektu.

## Co jest w folderze?

Sprawdzono w Claude Code 2.1.309:

| Ścieżka | Zawartość | Można współdzielić |
| --- | --- | --- |
| `.credentials.json` | Tokeny logowania (Linux, Windows), tokeny OAuth serwerów MCP | Nie |
| `.claude.json` | Dane konta, serwery MCP użytkownika, stan poszczególnych projektów | Nie (serwery MCP osobno) |
| `settings.json` | Uprawnienia, hooki, model, pasek stanu, pluginy | Tak |
| `CLAUDE.md` | Globalne instrukcje | Tak |
| `agents/`, `commands/`, `skills/`, `plugins/` | Rozszerzenia | Tak |
| `projects/` | Rozmowy jako pliki `.jsonl`, pamięć poszczególnych projektów | Tak |
| `history.jsonl` | Historia promptów | Tak |
| `sessions/`, `shell-snapshots/`, `cache/` i inne | Stan w czasie działania | Nie |

## Co często zaskakuje?

**Bez `CLAUDE_CONFIG_DIR` plik `.claude.json` nie znajduje się w `~/.claude`.** Claude Code przechowuje go wtedy w `~/.claude.json`, obok folderu. Jeśli zaczniesz używać `CLAUDE_CONFIG_DIR=~/.claude`, Claude Code będzie szukać `~/.claude/.claude.json` i nie znajdzie twojego konta. `ccam import` rozwiązuje ten problem, łącząc oba pliki linkiem. Jeśli `~/.claude` ma już własny `.claude.json`, pozostały po wcześniejszym uruchomieniu z `CLAUDE_CONFIG_DIR=~/.claude`, ccam zostawia oba pliki i o tym informuje, bo tylko ty wiesz, który jest właściwy.

**W systemie macOS login jest w pęku kluczy, a nie w folderze.** Claude Code zapisuje go pod nazwą `Claude Code-credentials`. Gdy ustawiona jest zmienna `CLAUDE_CONFIG_DIR`, na końcu nazwy pojawia się jeszcze `-` i pierwsze 8 cyfr szesnastkowych hasha SHA-256 ścieżki folderu. Nazwa konta w tym elemencie pęku kluczy to `$USER`. Osobne foldery dostają więc osobne wpisy w pęku kluczy, a folder przeniesiony lub przemianowany traci login; dlatego w systemie macOS `ccam rename` zachowuje nazwę folderu. Jeśli pęk kluczy odmówi zapisu, Claude Code zapisuje login w pliku `.credentials.json` w folderze, jak opisuje [dokumentacja Claude Code](https://code.claude.com/docs/en/authentication#credential-management).

**Nie każde logowanie jest zapisane w folderze.** Logowanie do Claude Console bez klucza API trafia poza folder, więc osobne foldery nie rozdzielą dwóch takich logowań. Loginy claude.ai i klucze API są przechowywane osobno dla każdego folderu.

## Gdzie jest folder w systemie Windows?

Domyślnie to `%USERPROFILE%\.claude`. Login jest w pliku `.credentials.json` w tym folderze albo, jeśli Claude Code jest tak skonfigurowany, w Menedżerze poświadczeń Windows, pod nazwą utworzoną ze ścieżki folderu, tak jak w systemie macOS. Dla każdego dodatkowego konta ustaw `CLAUDE_CONFIG_DIR` na inny folder, tak samo jak w systemach Linux i macOS.

## Czy foldery mogą współdzielić pliki?

Tak, przez dowiązania symboliczne: Claude Code czyta i zapisuje `settings.json` lub folder `projects/` przez link i nie zastępuje go zwykłym plikiem. Wyjątkiem są serwery MCP, bo znajdują się w tym samym pliku `.claude.json` co login; przekazuj je zamiast tego przez `--mcp-config`.

ccam opiera się właśnie na tych zasadach. Jak ccam łączy foldery linkami, opisuje strona [Współdzielenie między kontami](/features/share), a szerszy obraz daje [poradnik o kilku kontach](/guides/multiple-claude-code-accounts).
