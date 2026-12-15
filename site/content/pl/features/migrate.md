---
title: "Kopiowanie istniejącej konfiguracji"
description: "Skopiuj ustawienia, CLAUDE.md, rozszerzenia i serwery MCP z istniejącego ~/.claude do grupy ccam poleceniem ccam migrate."
updated: 2026-12-15
order: 12
translation: machine
sourceHash: "0f97e5a6c58b"
---

Jeśli Claude Code działał u ciebie już przed ccam, cała konfiguracja jest w `~/.claude` i `~/.claude.json`. `ccam migrate` kopiuje ją do grupy współdzielenia, więc każde konto, które współdzieli te elementy przez grupę, startuje z konfiguracją, którą już masz. Folder źródłowy ccam tylko odczytuje, a zwykłe `claude` działa jak dotąd. Uruchom to polecenie raz, po pierwszym `ccam add`. Jeśli w `~/.claude.json` są serwery MCP, pierwsze `ccam add` wymienia je we wskazówce.

Potem [panel](/features/dashboard#copying-what-claude-gained) sam obserwuje `~/.claude`: gdy narzędzie zainstaluje tam skill, plugin lub serwer MCP, proponuje skopiowanie nowych rzeczy do każdego konta. `ccam migrate` pozostaje sposobem na kopiowanie ręczne, element po elemencie lub do wskazanej grupy.

## Użycie

### Kopiowanie z listą wyboru

```sh
ccam migrate
```

`ccam migrate` kopiuje z `~/.claude` do grupy `default`. W terminalu, gdy nie podasz opcji elementów ani `--yes`, ccam najpierw pokazuje listę wyboru:

```console
 Copy into group default

 From /home/me/.claude
 Choose what to copy (Space to toggle)
 ❯ [✔] MCP servers
   [✔] settings.json
   [✔] global CLAUDE.md
   [✔] skills, agents, commands, plugins
   [ ] conversation history

 space to toggle · enter to show the plan · esc to cancel
```

Spacja (lub `x`) zaznacza i odznacza element pod kursorem, strzałki lub `j`/`k` przesuwają kursor, Enter pokazuje plan, a Esc, `q` lub Ctrl+C anuluje z komunikatem `Cancelled.`. Elementy, dla których w źródle nic nie ma, mają oznaczenie `not found`. Jeśli odznaczysz wszystko, ccam wypisuje `Nothing selected.` i kończy działanie.

Potem ccam wypisuje plan i pyta, zanim cokolwiek skopiuje:

```console
$ ccam migrate --yes
Copy from /home/me/.claude into group default (/home/me/.local/share/ccam/groups/default):
  mcp         ~/.claude.json  new: fs, linear
              sign-ins        not copied (a sign-in works for one account only); sign in with /mcp: linear in personal, work
  settings    settings.json   new: 61 B
              not found, skipped: keybindings.json
  memory      CLAUDE.md       new: 11 B
  extensions  agents/         add 1 file the group lacks (6 B)
              skills/         add 1 file the group lacks (13 B)
              not found, skipped: commands/, plugins/, output-styles/, rules/
  Conversation history (projects/, history.jsonl) is not included; add --history to copy it.
✓ Copied into group default: 2 MCP servers, settings.json, CLAUDE.md, agents/, skills/
MCP sign-ins are not copied (a sign-in works for one account only). Sign in with /mcp to linear in personal, work.
Group default: personal, work
```

Grupa działa tylko na własne konta i tylko na elementy, które współdzieli, dlatego podsumowanie wymienia konta grupy. Gdy grupa nie współdzieli któregoś ze skopiowanych elementów albo nie należą do niej niektóre konta, ccam wypisuje polecenia `ccam group set <group> --add <items>` i `ccam group join <group> <accounts>`, które to zmieniają.

### Podgląd planu

```sh
ccam --dry-run migrate
```

`--dry-run` wypisuje plan i kończy działanie, zanim ccam o cokolwiek zapyta lub cokolwiek skopiuje. Lista wyboru nadal się pojawia, więc możesz podejrzeć plan dla wybranych elementów.

### Wybór elementów bez listy

```sh
ccam migrate --settings --mcp
ccam migrate --history --yes
```

Opcje elementów kopiują tylko te elementy, które podasz, a ccam nie pokazuje listy wyboru:

- `--settings`: `settings.json`;
- `--memory`: globalny `CLAUDE.md`;
- `--extensions`: `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/` i `rules/`;
- `--mcp`: serwery MCP użytkownika (`mcpServers` w `.claude.json`);
- `--history`: historia rozmów (`projects/` i `history.jsonl`).

`-y` lub `--yes` kopiuje bez pytania, a przy konflikcie zachowuje kopię grupy. Gdy nie podasz opcji elementów, a ccam nie pokaże listy wyboru, bo nie działa w terminalu albo podano `--yes`, kopiuje wszystko oprócz historii rozmów. Historię domyślnie pomija, bo folder `projects/` bywa duży.

### Kopiowanie z innego folderu lub do innej grupy

```sh
ccam migrate ~/.claude-work --group work
```

Argument z folderem wskazuje folder Claude Code, z którego ccam kopiuje; bez niego ccam używa `~/.claude`. `-g` lub `--group` wskazuje grupę docelową; bez tej opcji jest nią `default`. ccam odrzuca nazwy `on`, `off`, `local` i `none`, na przykład komunikatem `"off" cannot be a group name`.

## Jak to działa

Zanim ccam cokolwiek skopiuje, buduje kompletny plan: wybiera elementy, odczytuje źródło i grupę, a potem planuje każdą ścieżkę. Dopóki nie potwierdzisz, ccam niczego nie zapisuje.

1. **Szukanie źródła.** ccam odrzuca ścieżkę, która nie istnieje, nie jest folderem albo nie zawiera żadnego znanego wpisu Claude Code. Gdy kopiujesz same serwery MCP, pusty lub brakujący `~/.claude` nie przeszkadza, o ile w `~/.claude.json` są serwery. ccam szuka pliku `.claude.json`, który należy do folderu: najpierw w jego wnętrzu, a dla `~/.claude` bez takiego pliku w środku bierze `~/.claude.json` znajdujący się obok. Właśnie tam Claude Code przechowuje ten plik, gdy `CLAUDE_CONFIG_DIR` nie jest ustawione.
2. **Przypisanie elementów do ścieżek.** Każda ścieżka pochodzi z tej samej listy dozwolonych ścieżek, której używają grupy. Serwery MCP ccam odczytuje z `.claude.json`, wyszukując ten jeden klucz, zamiast parsować cały plik.
3. **Kopiowanie, nigdy przenoszenie.** Pliki trafiają do `~/.local/share/ccam/groups/<group>/` przez plik tymczasowy obok celu, któremu ccam potem zmienia nazwę, więc przerwane kopiowanie nigdy nie zostawia niepełnego pliku. Serwery MCP trafiają do `mcp.json` grupy pod blokadą tego pliku: serwer, który w międzyczasie doda inny proces ccam, nie ginie, a kopie zrobione dla [Remote Control](/guides/remote-control) ccam aktualizuje na koniec.

Każdy element łączy jedną ścieżkę źródłową z jedną ścieżką w grupie:

<!-- motion:migrate-items -->

Dwa wiersze historii mają przerywaną linię, bo ccam kopiuje je tylko z `--history`. `.credentials.json` i `.claude.json` są na liście plików, których ccam nigdy nie współdzieli, więc nigdy nie trafiają do grupy: jeśli któryś z nich kiedykolwiek pojawi się wśród ścieżek, ccam zatrzymuje się z błędem wewnętrznym, a przeglądając folder, pomija je po nazwie.

ccam nadaje każdej ścieżce stan i właśnie ten stan opisuje każdy wiersz planu:

<!-- motion:migrate-states -->

- **Missing** (brak): ścieżki nie ma w źródle albo jest plikiem tam, gdzie powinien być folder. Plan wymienia takie ścieżki raz dla każdego elementu, jako `not found, skipped`.
- **Linked** (połączona): ścieżka źródłowa już prowadzi do kopii grupy, na przykład gdy źródłem jest folder profilu ccam.
- **Same** (taka sama): grupa ma już identyczną zawartość.
- **New** (nowa): grupa jej nie ma, więc ccam kopiuje ją w całości.
- **Merge** (scalanie): folder istnieje po obu stronach. ccam dodaje tylko pliki, których grupa nie ma; pliki, które się różnią, zostają w wersji grupy, a plan wypisuje `group copies kept`. W `plugins/` ccam scala rejestry `installed_plugins.json` i `known_marketplaces.json` i przepisuje bezwzględne ścieżki pluginów tak, żeby wskazywały folder grupy.
- **Conflict** (konflikt): plik istnieje po obu stronach i ma inną zawartość. Decydujesz osobno o każdym pliku: `keep group` lub `use mine`, a do tego `merge JSON` dla plików `.json` (głębokie scalanie, w którym przy sprzecznych wartościach wygrywa grupa) albo `merge by line` dla `history.jsonl`. Serwer MCP o innej definicji to także konflikt, z wyborem `keep group` lub `use mine`. Pierwszy wymieniony wybór jest domyślny, gdy naciśniesz Enter; `--yes` zawsze zachowuje kopię grupy.

Lista wyboru działa tak samo jak w `ccam add`; brakujące elementy ccam oznacza, sprawdzając ścieżki i listę serwerów MCP.

### Logowania do serwerów MCP

Serwery MCP, które logują się przez OAuth, przechowują tokeny w pliku logowania, w `.credentials.json` pod kluczem `mcpOAuth`, a nie na liście serwerów. ccam ich nie kopiuje. Skopiowane logowanie ma ten sam token odświeżania co oryginał, a serwer wymienia ten token przy pierwszym odnowieniu. Wtedy serwer wylogowuje każdego innego posiadacza tokena, łącznie ze źródłowym `~/.claude`. Dlatego przy każdym kopiowanym serwerze, do którego źródło jest zalogowane, wiersz `sign-ins` w planie wymienia konta grupy, które muszą zalogować się same przez `/mcp`, a podsumowanie to powtarza. Wpis bez tokena nie jest logowaniem, więc plan go nie wymienia. Pomija też konto, które ma już własne logowanie, i serwer, którego definicję zachowuje grupa. ccam nie zapisuje żadnego pliku logowania.

## Bezpieczeństwo i przypadki brzegowe

- ccam tylko odczytuje źródło. Żadnego pliku w nim nie przenosi, nie zastępuje linkiem ani nie zmienia i nigdy nie zapisuje loginu źródła, także w systemie macOS, gdzie login bywa odczytywany z pęku kluczy.
- Zanim ccam zastąpi plik grupy (przez `use mine`, scalanie albo nowe serwery MCP w istniejącym `mcp.json`), zapisuje kopię grupy w `<group>/.ccam-backup/<time>/`. Nazwa tego folderu jest inna przy każdym uruchomieniu, więc dwa uruchomienia w tej samej sekundzie nie nadpisują sobie kopii zapasowych. Podsumowanie wypisuje ścieżkę.
- Z `--yes` każdy konflikt kończy się zachowaniem kopii grupy, a ccam podpowiada, jak wybrać inaczej: uruchomić to samo polecenie bez `--yes`.
- Jeśli nic by się nie zmieniło, ccam wypisuje `Nothing to copy.`, a jeśli każdy konflikt zachowuje kopię grupy, `Nothing to copy: the group keeps its own copies.`
- Jeśli kopiowanie przerwie się w połowie, ccam zatrzymuje się z komunikatem `The source folder was not changed. Group files replaced so far are saved in` i ścieżką folderu kopii zapasowej. Gdy uruchomisz polecenie ponownie, ccam skopiuje pliki, których wcześniej nie skopiował w całości.
- Gdy MCP współdzieli kilka grup, polecenia podpowiadane przez `ccam doctor`, `ccam ext` i `ccam mcp list` mają postać `ccam migrate --mcp --group <a|b>`.
- Gdy źródła nie ma, ccam kończy działanie komunikatem `no Claude Code folder at <path>. Give the folder to copy from: ccam migrate <folder>`.

## Powiązane

- [Współdzielenie między kontami](/features/share)
- [Sprawdzanie i naprawa](/features/doctor)
- [Kilka kont Claude Code na jednym komputerze](/guides/multiple-claude-code-accounts)
- [CLAUDE_CONFIG_DIR wyjaśnione](/guides/claude-config-dir)
