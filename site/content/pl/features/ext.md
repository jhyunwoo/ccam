---
title: "Sprawdzanie rozszerzeń"
description: "ccam ext pokazuje skille, polecenia, pluginy, serwery MCP i hooki, które ładuje każde konto, skąd pochodzi każdy z nich i co nie działa."
updated: 2026-11-29
order: 16
translation: machine
sourceHash: "9f5705204b5f"
---

`ccam ext` odpowiada na pytanie: „Dlaczego ten skill (albo serwer MCP) działa na jednym koncie, a na drugim nie?”. Dla każdego konta wyświetla rozszerzenia, które ładuje Claude Code, i źródło każdego z nich: grupę współdzielenia, własny folder konta albo projekt, w którym jesteś. Pod tabelą wymienia to, co nie pozwala rozszerzeniu załadować się tak, jak oczekujesz. Niczego nie zmienia.

## Użycie

```sh
ccam ext
ccam ext work
```

`ccam ext` pokazuje wszystkie konta obok siebie, a `ccam ext work` tylko konto `work` (podane nazwą lub numerem):

```console
$ ccam ext
Skills
          personal   work
  half    account !  -
  review  -          default

Commands
          personal  work
  deploy  default   default

MCP servers
       personal   work
  ctx  default !  default

Hooks (commands per event)
              personal     work
  PreToolUse  1 (default)  1 (default)

This project (/home/me/code/app):
  commands: ship
  MCP servers: fs

Sources: a group name (shared), account (its own folder), local (its own, for this folder only), - (not loaded); (off): installed, not turned on.
! personal: MCP server ctx is defined differently in group default's mcp.json and .claude.json
! personal: half: no SKILL.md, so Claude Code does not load it
```

Każda komórka podaje źródło elementu na danym koncie: grupę współdzielenia (`default`), `account`, gdy element znajduje się we własnym folderze konta, `local` przy serwerze MCP, który konto ma tylko dla tego folderu, albo `-`, gdy konto go nie ma. Przy pluginie, który jest zainstalowany, ale niewłączony, po źródle widać `(off)`. `!` oznacza element z problemem, który opisuje tekst pod tabelą. Problemy, które nie należą do żadnego konta, na przykład serwery, które ma tylko zwykłe `claude`, są na końcu, bez nazwy konta.

```sh
ccam ext --json
```

`--json` wypisuje ten sam raport dla skryptów (`accounts`, projekt, `problems`), a serwery MCP, z którymi Claude Code łączy się przez sieć, mają pole `remote`. Gdy nie ma żadnych kont, raport zawiera `accounts: []`.

## Co odczytuje

| Rodzaj | Skąd | Pokazywane źródło |
| --- | --- | --- |
| Skille | każdy folder w `skills/`, w którym jest `SKILL.md` | grupa, do której prowadzi link `skills/`, albo `account` |
| Polecenia, agenci | pliki `.md` w `commands/` i `agents/`, a pliki z podfolderów jako `folder/name` | grupa albo `account` |
| Pluginy | `plugins/installed_plugins.json`, włączane i wyłączane przez `enabledPlugins` w ustawieniach konta i projektu; plugin zainstalowany tylko dla jednego projektu pojawia się tylko w tym projekcie | grupa albo `account`; `(off)`, gdy plugin nie jest włączony |
| Serwery MCP | `mcp.json` grupy (gdy MCP jest współdzielone), `.claude.json` konta (jego własne serwery i te, które ma tylko dla tego folderu) oraz serwery jego pluginów jako `plugin:<plugin>:<server>` | grupa, `account` albo `local` |
| Hooki | `hooks` w `settings.json`, liczone osobno dla każdego zdarzenia | grupa albo `account` |
| Ten projekt | `.claude/skills`, `.claude/commands`, `.claude/agents`, `.claude/settings.json`, `.claude/settings.local.json` i `.mcp.json` w bieżącym folderze | wymienione raz; jeśli konto nie oznaczyło folderu jako zaufanego, przy serwerach z `.mcp.json` pojawia się problem |

## Zgłaszane problemy

- **Uszkodzone linki**: link w `skills/`, `commands/` lub `agents/`, którego cel zniknął, albo współdzielony folder (`skills`, `commands`, `agents`, `plugins`), który prowadzi do nieistniejącego miejsca (naprawisz to przez `ccam doctor --fix`, które odtwarza brakujący folder grupy).
- **Folder skilla bez `SKILL.md`**: Claude Code go pomija.
- **Serwer MCP zdefiniowany inaczej w dwóch miejscach**: w `mcp.json` grupy i w `.claude.json` konta albo w jednym z nich i w `.mcp.json` projektu. Identyczne definicje w obu miejscach (takie zapisuje `mcp_strategy = "sync"`) nie są problemem. Własny serwer konta przeniesiesz do grupy poleceniem `ccam mcp import <account> <server>`.
- **`installed_plugins.json`, który nie jest poprawnym JSON-em**, plugin, którego nie wymienia `enabledPlugins`, oraz plugin, którego folderu brakuje.
- **Serwery, które ładuje tylko jedno konto**: serwer, który jest tylko w `.claude.json` tego konta, więc inne konta z jego grupy go nie ładują, oraz serwer w zakresie lokalnym konta dla tego folderu (tak działa `claude mcp add` bez `-s user`). Przy każdym z nich ccam podaje polecenie `ccam mcp import`, które udostępnia go grupie. Przy serwerach z `~/.claude.json` zwykłego `claude`, których nie ładuje żadne konto, podaje polecenie `ccam migrate --mcp`.
- **Serwer projektu czekający na zatwierdzenie**: konto nie oznaczyło jeszcze folderu jako zaufanego, więc Claude Code raz o to zapyta, a do tego czasu serwery z `.mcp.json` projektu czekają. Opis problemu podaje, gdzie je zatwierdzić: w `"enabledMcpjsonServers"` w `settings.json` kont z grupy ustawień albo tego konta. Zaufanie nadane głównemu drzewu roboczemu repozytorium git obejmuje też jego pozostałe drzewa robocze.
- **Logowania i konektory**: serwer MCP, który na tym koncie wymaga zalogowania, choć inne konto jest do niego zalogowane (logowanie działa tylko na jednym koncie; zaloguj się przez `/mcp`), oraz konektory claude.ai, których użyło inne konto, a to jeszcze nie.

## Bezpieczeństwo i przypadki brzegowe

- `ccam ext` niczego nie zmienia i nie wysyła żadnych zapytań sieciowych. Odczytuje nazwy serwerów i liczbę hooków, nigdy wartości `env` ani nagłówków z definicji MCP. Żeby sprawdzić logowania, czyta nazwy logowań MCP w loginie każdego konta (w systemie macOS z pęku kluczy), nigdy tokeny, i tylko dla kont, których serwer ładuje też inne konto.
- Pokazuje to, co jest na dysku. Serwer zablokowany przez ustawienia zarządzane nadal się pojawia, a plugin wyłączony w ustawieniach ma oznaczenie `(off)`.
- Uruchom polecenie w folderze projektu, żeby uwzględnić folder `.claude` tego projektu i jego `.mcp.json`.

## Powiązane

- [Współdzielenie między kontami](/features/share)
- [Współdzielone serwery MCP](/features/mcp)
- [Sprawdzanie i naprawa](/features/doctor)
