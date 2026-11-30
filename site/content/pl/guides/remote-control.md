---
title: "Remote Control z ccam"
description: "Remote Control z Claude Code na dowolnym koncie (ccam <name> rc): które opcje działają, dlaczego ccam proponuje kopię serwerów MCP i jak rozwiązać problemy."
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc` uruchamia Remote Control z Claude Code jako konto `work`, więc sesjami na tym komputerze możesz sterować z claude.ai/code albo z aplikacji mobilnej Claude. Działa jak `claude rc`, z jedną różnicą: jeśli konto współdzieli serwery MCP, ccam raz pyta, czy skopiować je do `.claude.json` konta, bo tylko z tego pliku sesje Remote Control odczytują serwery.

## Uruchamianie

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc` uruchamia Remote Control jako konto `work`, a `ccam 2 rc` jako konto o numerze 2 w `ccam list`. `remote-control` to długa nazwa `rc`. [Skrót](/features/shortcuts) działa tak samo: `ccwork rc` to to samo co `ccam work rc`. Uruchom polecenie w folderze, w którym chcesz pracować, a potem otwórz claude.ai/code albo aplikację Claude zalogowaną na to samo konto Claude co `work`.

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

Opcje po `rc` trafiają do Remote Control bez zmian: `--name laptop` nadaje nazwę sesji widocznej w claude.ai/code, a `--spawn worktree` uruchamia każdą nową sesję we własnym drzewie roboczym git ([opcje Remote Control](#remote-control-options)).

```sh
ccam --dry-run work rc
```

`--dry-run` przed nazwą konta wypisuje polecenie, zamiast je wykonać ([opcje ccam](#ccam-options-and-settings)).

## Opcje

Działają tu dwa rodzaje opcji: opcje ccam, które podaje się przed nazwą konta albo ustawia w konfiguracji ccam, oraz opcje Remote Control, które podaje się po `rc` i które trafiają do Claude Code bez zmian.

### Opcje i ustawienia ccam

| Opcja lub ustawienie | Działanie | Domyślnie |
| --- | --- | --- |
| `--dry-run` (przed nazwą konta) | Wypisuje środowisko i polecenie oraz komunikat o MCP, jeśli się pojawia. Nie zadaje pytania ani niczego nie kopiuje | wyłączone |
| `mcp_strategy = "sync"` na początku `~/.config/ccam/config.toml` | Przed każdym uruchomieniem, nie tylko Remote Control, kopiuje serwery grupy do `.claude.json`, więc pytanie nigdy się nie pojawia | `"flag"` |
| `ccam group leave <group> work` | Wyjmuje konto z grupy, która współdzieli z nim MCP. Serwery grupy trafiają do `.claude.json` konta jako jego własne, więc Remote Control je ma, a pytanie się nie pojawia; z `--fresh` konto zaczyna tylko z własnymi serwerami | w `default` |

Gdy konto współdzieli serwery MCP, a w jego `.claude.json` brakuje bieżącej listy grupy albo zniknął z niego skopiowany serwer, ccam pyta `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`. `y` je kopiuje; `N` lub Enter uruchamia Remote Control bez nich.

### Opcje Remote Control

Wszystko po `rc` należy do Claude Code. Oto opcje `claude remote-control` w Claude Code 2.1.304; listę dla twojej wersji wypisze `ccam work rc --help`.

| Opcja | Działanie |
| --- | --- |
| `--name <name>` | Nazwa sesji widoczna w claude.ai/code |
| `--remote-control-session-name-prefix <prefix>` | Prefiks generowanych nazw sesji (domyślnie nazwa hosta) |
| `-c`, `--continue` | Ponownie podłącza się do sesji, którą Remote Control ostatnio zapisał dla tego folderu, jeśli minęły najwyżej około 4 godziny |
| `--session-id <id>` | Ponownie podłącza się do wskazanej sesji |
| `--permission-mode <mode>` | Tryb uprawnień nowych sesji: `acceptEdits`, `auto`, `bypassPermissions`, `default`, `dontAsk` lub `plan` |
| `--spawn <mode>` | `same-dir` (domyślnie), `worktree` (osobne drzewo robocze git dla każdej sesji) lub `session` (jedna sesja; po jej zakończeniu Remote Control też się kończy) |
| `--capacity <N>` | Maksymalna liczba jednoczesnych sesji w trybach `same-dir` i `worktree` (domyślnie 32) |
| `--[no-]create-session-in-dir` | Tworzy przy starcie pierwszą sesję w bieżącym folderze (domyślnie włączone) |
| `--[no-]chrome` | Claude in Chrome w nowych sesjach (domyślnie wyłączone) |
| `-d`, `--debug`, `--debug-file <path>`, `-v`, `--verbose` | Wyjście diagnostyczne i szczegółowe |

ccam rozpoznaje polecenie Claude Code tak samo jak Claude Code: pomija opcje razem z ich wartościami, więc zarówno `ccam work rc --name laptop`, jak i `ccam work --model opus rc` uruchamiają Remote Control. Opcję, której nie zna, ccam traktuje jak opcję bez wartości, więc dla pewności podawaj `rc` zaraz po nazwie konta.

## Co robi ccam

Uruchomienie przebiega zwykłą drogą ([Przełączanie kont](/features/launch)), z jedną zmianą w kroku MCP:

<!-- motion:launch-rc -->

1. ccam znajduje konto, sprawdza jego linki współdzielenia i odnajduje `claude`, jak przy każdym uruchomieniu.
2. Rozpoznaje polecenie `rc` lub `remote-control` i pomija `--mcp-config`.
3. Jeśli konto współdzieli serwery MCP, porównuje `mcp.json` grupy z plikiem `sync-stamp` w `~/.local/state/ccam/mcp/work/` i sprawdza, czy każdy serwer grupy nadal jest w `.claude.json`. Gdy `.claude.json` ma już bieżące serwery albo grupa nie ma żadnych, przechodzi od razu do kroku 6.
4. W przeciwnym razie wymienia serwery, których zabrakłoby w sesjach:

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. Po `y` zapisuje kopię zapasową `.claude.json`, zakłada tę samą blokadę, której używa Claude Code, dodaje serwery grupy do `mcpServers` i zachowuje pozostałe serwery konta; jeśli konto ma własny serwer o tej samej nazwie co serwer grupy, ccam zostawia serwer konta i o tym informuje. Po `N`, bez terminala albo gdy konto działa, niczego nie zmienia i o tym informuje:

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. Zapisuje sesję, ustawia `CLAUDE_CONFIG_DIR` na folder konta i przez `exec` zastępuje się procesem `claude rc`.

Od tej chwili Remote Control działa jako serwer. Każda sesja, którą dla ciebie uruchamia, jest procesem potomnym tego serwera, więc działa jako `work`: z loginem, ustawieniami i historią rozmów `work` i w ramach limitu użycia `work`. Dopóki działa uruchomiony przez ccam serwer Remote Control, konto liczy się jako działające. Serwer uruchomiony zwykłym `claude remote-control` liczy się tylko wtedy, gdy ma sesje; serwera, który jeszcze żadnej nie ma, ccam nie widzi.

Różnicę widać w próbnym uruchomieniu. Zwykłe uruchomienie przekazuje serwery grupy jako argument, a Remote Control nie:

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## Dlaczego to tak działa

**Remote Control nie przyjmuje `--mcp-config`.** Przy zwykłych uruchomieniach ccam przekazuje serwery grupy do Claude Code jako `--mcp-config=<path>` i nigdy nie zapisuje plików Claude Code. `claude remote-control` odrzuca tę opcję przed nazwą swojego polecenia i nie przyjmuje jej także po niej, więc przed ccam 0.6.0 `ccam work rc` kończyło się błędem na każdym koncie, które współdzieliło serwery MCP. Teraz ccam pomija tę opcję.

**Sesje Remote Control odczytują serwery tylko z `.claude.json`.** Sesje uruchamiane przez Remote Control nie dziedziczą opcji z wiersza poleceń. Serwery MCP użytkownika znajdują wyłącznie w `.claude.json` konta. Ten plik przechowuje też dane logowania konta i stan poszczególnych folderów, więc ccam nie może zastąpić go linkiem do współdzielonej kopii, jak robi to z `settings.json`. Skopiowanie do niego serwerów to jedyny sposób, żeby sesje dostały współdzieloną listę.

**ccam pyta, zanim coś zapisze.** Przy domyślnej strategii, czyli przekazywaniu serwerów opcją, ccam nie zmienia `.claude.json` przy uruchomieniu. Remote Control to jedyne uruchomienie, przy którym musi tam coś zapisać, więc najpierw pyta, robi kopię zapasową i zmienia wyłącznie `mcpServers`. (Poza uruchomieniami zapisują tam też opuszczenie współdzielenia MCP lub dołączenie do niego oraz `ccam mcp import`, co zapowiadają ich plany.)

**Nie zapisuje, gdy konto działa.** Claude Code zapisuje `.claude.json` od nowa w trakcie sesji, więc zmiana wprowadzona z zewnątrz przepadłaby albo zostałaby nadpisana. Dlatego ccam pomija kopiowanie, gdy działa jakakolwiek sesja konta, w tym inny serwer Remote Control i Claude Code uruchomiony bez ccam.

**Pyta raz na każdą zmianę.** Po skopiowaniu `sync-stamp` przechowuje czas modyfikacji `mcp.json` grupy. ccam pyta ponownie dopiero wtedy, gdy ten plik się zmieni, na przykład po `ccam mcp add`, albo gdy skopiowany serwer zniknie z `.claude.json`. Po odpowiedzi `N` kopii wciąż nie ma, więc pytanie wraca przy każdym uruchomieniu Remote Control.

**`ccam mcp` aktualizuje kopie.** Przy kolizji nazw wpis w `.claude.json` ma pierwszeństwo przed `--mcp-config`, więc stara kopia przesłoniłaby nowszą definicję także przy zwykłych uruchomieniach. Dlatego `ccam mcp add`, `add-json`, `remove` i `import` oraz `ccam migrate` aktualizują kopie na każdym koncie, które nie działa, i informują, gdy kopia się zmieniła:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**Bez terminala odpowiedź brzmi „nie”.** Remote Control często działa ze skryptu, jako usługa albo przez `nohup`, gdzie nikt nie odpowie. ccam uruchamia wtedy Remote Control bez serwerów, zamiast czekać.

## Problemy i rozwiązania

### W sesjach Remote Control brakuje współdzielonych serwerów MCP

Na pytanie padła odpowiedź `N`, nie było terminala albo konto działało. Zatrzymaj Remote Control, zamknij pozostałe sesje konta i uruchom ponownie `ccam work rc` w terminalu, a potem odpowiedz `y`. Żeby pytanie więcej się nie pojawiało, ustaw `mcp_strategy = "sync"` w `~/.config/ccam/config.toml`. Serwery w trwającej sesji się nie zmieniają, więc po skopiowaniu zacznij nową sesję.

### „Account work is running, so its .claude.json is left alone”

Wciąż jest otwarta sesja `work`: zwykłe `ccam work`, skrót albo inny serwer Remote Control. Zakończ ją i uruchom ponownie `ccam work rc`. Sesje innych kont się nie liczą.

### ccam pyta za każdym razem

Serwery nie zostały jeszcze skopiowane. Odpowiedz raz `y` albo ustaw `mcp_strategy = "sync"`. Jeśli w ogóle nie chcesz tych serwerów w Remote Control, przestań współdzielić MCP z tym kontem, nie zachowując ich: `ccam group leave default work --fresh`, albo trzymaj MCP w osobnej grupie, do której to konto nie należy. Zwykłe `ccam group leave` kopiuje serwery grupy do `.claude.json` konta, więc Remote Control je ma.

### `ccam work rc` od razu kończy się błędem dotyczącym `--mcp-config`

Masz ccam starszy niż 0.6.0, który przekazuje `--mcp-config` do Remote Control. Uruchom `ccam update`. W aktualnym ccam ten sam błąd oznacza, że przed `rc` stała nieznana opcja z wartością, a ccam wziął tę wartość za polecenie; podaj `rc` zaraz po nazwie konta.

### Zmiana wprowadzona przez `ccam mcp` nie dociera do Remote Control

`ccam mcp add` i `remove` aktualizują kopie tylko na kontach, które nie działają, i o tym informują: `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Zatrzymaj Remote Control i uruchom go ponownie; ccam zauważy zmieniony `mcp.json` i znowu zapyta.

### Zamiast serwera grupy używany jest mój własny serwer

Jeśli konto ma własny serwer o tej samej nazwie co serwer grupy, ccam przy kopiowaniu zostawia go bez zmian i o tym informuje: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`. Żeby używać serwera grupy, usuń serwer konta (`claude mcp remove -s user <name>`); żeby dać swoją wersję wszystkim kontom, przenieś ją do grupy poleceniem `ccam mcp import work <server> --force`. Kopie zapasowe `.claude.json` są w `~/.local/state/ccam/mcp/work/backups/`, gdzie zostaje pięć najnowszych.

### Chcę usunąć skopiowane serwery

`ccam mcp remove <server>` usuwa serwer z grupy i ze wszystkich kopii. Żeby wrócić do stanu sprzed kopiowania, przywróć najnowszą kopię zapasową z `~/.local/state/ccam/mcp/work/backups/`, gdy nie działa żadna sesja konta.

### Remote Control pyta, czy ufać folderowi, albo bez terminala kończy działanie

Zaufanie do folderu jest zapisywane w `.claude.json` osobno dla każdego konta, więc folder zaufany na koncie `personal` jest dla `work` nowy. Uruchom raz `ccam work` w tym folderze i potwierdź zaufanie, a potem uruchom tam Remote Control.

### „You must be logged in with a Claude account that has a subscription”

Remote Control wymaga logowania subskrypcją Claude. Sprawdź adres e-mail konta w `ccam list` i w razie potrzeby zaloguj się ponownie przez `ccam login work`.

### Sesja nie pojawia się na telefonie

Aplikacja Claude lub claude.ai/code jest zalogowana na inne konto Claude. Porównaj adres e-mail tego konta z adresem, który `ccam list` pokazuje dla `work`.

### ccam ostrzega, że w tym folderze inna sesja Claude Code współdzieli historię rozmów

W tym samym folderze działa inne konto z tej samej grupy historii. Sesje obu kont kontynuujące tę samą rozmowę mogą pomieszać historię. Odpowiedz `y` tylko wtedy, gdy będą pracować nad różnymi rozmowami, albo uruchom Remote Control w innym folderze.

## Powiązane

- [Przełączanie kont](/features/launch)
- [Współdzielone serwery MCP](/features/mcp)
- [Współdzielenie między kontami](/features/share)
- [Dodawanie kont](/features/accounts)
