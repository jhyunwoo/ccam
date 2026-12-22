---
title: "Jak działa ccam"
description: "Jak ccam trzyma każde konto Claude Code w osobnym folderze, uruchamia Claude Code w około 4 ms, współdzieli pliki przez linki i zna użycie każdego konta."
updated: 2026-12-22
order: 3
translation: machine
sourceHash: "d1b119bdb5a0"
---

ccam to program uruchamiający. Daje każdemu kontu własny folder konfiguracji Claude Code, uruchamia Claude Code z tym folderem i na tym kończy swoją rolę: całą resztą Claude Code zajmuje się jak zwykle. Gdy znasz tych kilka elementów, łatwiej przewidzisz, co zrobi ccam: którego konta użyje polecenie, co konta współdzielą, skąd biorą się liczby użycia i kiedy ccam nadal działa.

## Konto to folder

Claude Code trzyma login, ustawienia i historię rozmów w jednym folderze: domyślnie w `~/.claude`, a w innym, jeśli wskazuje go `CLAUDE_CONFIG_DIR`. Konto ccam to właśnie taki folder: `~/.local/share/ccam/profiles/<name>/` dla konta utworzonego przez ccam albo istniejący folder zarejestrowany bez przenoszenia poleceniem `ccam import`, na przykład `~/.claude`. Co zawiera taki folder, opisuje strona [CLAUDE_CONFIG_DIR wyjaśnione](/guides/claude-config-dir).

Login zostaje tam, gdzie zapisał go Claude Code: w pliku `.credentials.json` w tym folderze, a w systemie macOS w pęku kluczy, pod ścieżką folderu. ccam nigdy nie kopiuje ani nie przenosi loginu. Plik `~/.config/ccam/config.toml` zawiera listę kont, grup i reguł folderów; to jedyny plik konfiguracji, który ccam czyta przy uruchomieniu.

## Uruchamianie Claude Code

Każde uruchomienie, od wiersza poleceń aż do Claude Code, przebiega tak samo:

<!-- motion:launch -->

1. ccam czyta `config.toml` i znajduje konto po nazwie lub numerze. Bez nazwy bierze konto przypisane do folderu albo konto domyślne ([Jak ccam wybiera konto](/docs/account-selection#starting-without-an-account-name)).
2. Znajduje plik wykonywalny `claude`. Ścieżkę zapamiętuje w `~/.local/state/ccam/claude-path` razem z czasem modyfikacji pliku i hashem `PATH`, więc przeszukuje `PATH` ponownie tylko wtedy, gdy któreś z nich się zmieni. Własną ścieżkę podasz w `claude_bin` w `config.toml` (`~/` zostaje rozwinięte). Jeśli nie prowadzi ona do pliku wykonywalnego, ccam przerywa uruchomienie z komunikatem `claude_bin X is not an executable file. Check claude_bin in config.toml`, zanim cokolwiek zapisze. Jeśli `claude` okazuje się samym ccam, ccam go odrzuca, bo uruchamiałby sam siebie w pętli.
3. Sprawdza linki między folderem konta a jego grupami, jednym lub dwoma wywołaniami systemowymi na element. Brakujący link tworzy od razu. Wszystko, co mogłoby skończyć się utratą danych, zatrzymuje uruchomienie i odsyła do `ccam doctor --fix`.
4. Dodaje serwery MCP grupy jako jeden argument `--mcp-config=<path>`, przed twoimi argumentami ([Współdzielone serwery MCP](/features/mcp)).
5. Zapisuje sesję w `~/.local/state/ccam/locks/profile-<name>/`, żeby inne polecenia ccam wiedziały, że konto działa, i ostrzega, gdy w tym samym folderze działa już inna sesja, która współdzieli historię rozmów tego konta. Jeśli zapisu nie da się utworzyć, ccam i tak uruchamia Claude Code: `ccam: could not mark the session as running (…); starting Claude Code anyway`. Sprawdzając, czy konto działa, ccam czyta też własne zapisy Claude Code w folderze konta, więc widzi również Claude Code uruchomiony bez ccam: zwykłe `claude`, IDE i sesje w tle.
6. Ustawia tytuł terminala na `claude · <name>`, zapisuje czas uruchomienia w `~/.local/state/ccam/last-used/<name>` i przez `exec` zastępuje się procesem `claude`.

Claude Code startuje z `CLAUDE_CONFIG_DIR` wskazującym folder konta i `CCAM_PROFILE` z nazwą konta. ccam czyści odziedziczone wartości tych zmiennych, a także odziedziczony `CCAM_RELAY`. W przypadku `~/.claude` zarejestrowanego przez `ccam import` ustawia też w systemach macOS i Windows pustą wartość `CLAUDE_SECURESTORAGE_CONFIG_DIR`, żeby konto i zwykłe `claude` korzystały z tego samego zapisanego loginu (w pęku kluczy albo w Menedżerze poświadczeń).

Ponieważ ccam zastępuje się procesem `claude`, nie zostaje w pamięci. Naciśnięcia klawiszy, sygnały i kod wyjścia należą do samego Claude Code, a argumenty docierają do niego dokładnie w takiej postaci, w jakiej je wpisano, i nigdy nie przechodzą przez powłokę jako jeden ciąg znaków. Windows nie ma `exec`, więc tam ccam uruchamia `claude.exe` jako proces potomny z tym samym środowiskiem, argumentami i konsolą, czeka na jego zakończenie i kończy działanie z jego kodem wyjścia. Ctrl+C trafia do Claude Code prosto z konsoli, więc w czasie czekania ccam je ignoruje.

Pracę po zakończeniu sesji, na przykład wykrycie serwera MCP dodanego przez `claude mcp add`, ccam wykonuje przy następnym uruchomieniu.

Skrót taki jak `ccwork` przechodzi tę samą drogę. ccam rozpoznaje go po nazwie, pod którą go uruchomiono, a `ccam <name>` po pierwszym argumencie. Przez pełny parser poleceń ccam przechodzą tylko polecenia ccam, takie jak `ccam usage`:

<!-- motion:launch-route -->

Przed startem Claude Code ccam dodaje około 4 ms, a budżet, którego pilnuje `scripts/perf-check.sh`, wynosi 10 ms. Aby zobaczyć, ile trwa każdy krok, ustaw `CCAM_TRACE=1`:

```console
$ CCAM_TRACE=1 ccam --dry-run work >/dev/null
ccam trace: start                 2.830ms (total 2.830ms)
ccam trace: load config           0.397ms (total 3.227ms)
ccam trace: prepare               0.112ms (total 3.339ms)
ccam trace: check links           0.238ms (total 3.578ms)
ccam trace: prelaunch             0.083ms (total 3.661ms)
```

## Współdzielenie przez grupy

Grupa współdzieli wybrane elementy między swoimi kontami przez jeden folder, `~/.local/share/ccam/groups/<group>/`. Kopia współdzielonego elementu na każdym koncie jest linkiem do kopii grupy, więc zmiana wprowadzona na jednym koncie pojawia się na wszystkich. Współdzielić można serwery MCP, `settings.json`, globalny `CLAUDE.md`, rozszerzenia (agentów, polecenia, skille, pluginy, style wyjścia i reguły) oraz historię rozmów. Pierwsze konto tworzy grupę `default`, która współdzieli wszystko oprócz historii rozmów.

Pliki logowania `.credentials.json` i `.claude.json` nigdy nie są współdzielone: ccam tworzy linki tylko dla ścieżek ze stałej listy, a tych dwóch na niej nie ma. Zanim cokolwiek przeniesie, ccam pokazuje plan i zachowuje kopię zapasową tego, co zastępuje. Wszystko o grupach znajdziesz na stronie [Współdzielenie między kontami](/features/share).

## Skąd biorą się liczby użycia

`ccam usage` pyta endpoint użycia Anthropic o wszystkie konta naraz, dla każdego używając jego własnego loginu, i czeka na każde konto najwyżej 3 sekundy. Liczb młodszych niż 60 sekund ccam używa ponownie. Gdy konto nie odpowiada, ccam pokazuje ostatnie zapisane liczby, także te, które w trakcie twojej pracy zapisał pasek stanu. Przy `usage_source = "claude"` liczby sprawdza sam Claude Code, a ccam nie wysyła żadnego tokena.

Gdy Claude Code zatrzyma sesję na limicie użycia, plugin ccam zapisuje, które okno było pełne i kiedy się resetuje. Do tego czasu to okno liczy się jako 100%, bez względu na pozostałe liczby, chyba że sprawdzenie użycia wykonane co najmniej 5 minut po limicie znów pokaże w nim zapas. Dzięki temu ccam nie wybierze tego konta ponownie zbyt wcześnie. Źródła liczb, pamięć podręczną i zapis limitu opisuje strona [Użycie wszystkich kont](/features/usage).

## Plugin dla Claude Code

[Plugin ccam](/docs/install#claude-code-plugin) łączy Claude Code z ccam:

- Hook uruchamia się, gdy tura zatrzyma się na limicie użycia. Pokazuje powiadomienie, zapisuje limit i zostawia notatkę o rozmowie, żeby `ccam next --continue` kontynuowało właśnie tę rozmowę. Gdy włączony jest [`auto_switch`](/features/auto-switch), rozpoczyna też przenoszenie na inne konto.
- `/ccam:switch` zostawia notatkę o rozmowie i kończy turę, żeby można było kontynuować ją jako inne konto ([Kontynuacja po osiągnięciu limitu](/features/next#inside-claude-code)).
- `/ccam:usage` i `/ccam:ext` pokazują w Claude Code użycie i rozszerzenia wszystkich kont.
- Skill podpowiada Claude, jak korzystać z ccam: które konto ma zapas, jak zlecić pracę innemu kontu przez [`ccam agent`](/features/agent) i kiedy nie zmieniać ustawień ccam.

Bez pluginu wszystko inne działa, ale o limicie w sesji interaktywnej ccam dowiaduje się tylko z liczb użycia. `--fallback` i `ccam agent` nadal odczytują limit z wyjścia samego Claude Code.

## Kiedy ccam działa dalej

Domyślnie, gdy pracujesz, żadna część ccam nie działa: ccam zastępuje się procesem Claude Code. Działa dalej tylko w tych przypadkach:

- przy `relay = true` lub `auto_switch = true` (Linux i macOS) obok każdej sesji interaktywnej, żeby po `/ccam:switch` albo na limicie kontynuować rozmowę jako inne konto ([Tryb relay](/features/next#relay));
- z opcją `--fallback`, która uruchamia `claude -p` jako proces potomny, żeby móc uruchomić polecenie ponownie jako inne konto ([Ponowne uruchomienie po osiągnięciu limitu](/features/next#run-again-at-the-limit));
- przy poleceniu `ccam agent`, które uruchamia `claude -p` jako inne konto i wypisuje odpowiedź Claude;
- w systemie Windows, który nie ma `exec`: dopóki czeka na zakończenie Claude Code.

## Czego ccam nigdy nie robi

- Nigdy nie działa w tle i nie śledzi twojego użycia. `auto_switch` działa dopiero wtedy, gdy Claude Code zatrzyma sesję na limicie.
- Nigdy nie kopiuje, nie współdzieli ani nie przekazuje loginu i nigdy nie kopiuje logowań do serwerów MCP. Wygasły token dostępu odnawia tylko w panelu i przez `ccam usage --refresh`, i tylko dla kont, które nie działają. Login w pęku kluczy macOS odnawia Claude Code, który ccam na chwilę uruchamia.
- Nie przenosi plików konta, gdy Claude Code działa jako to konto: dopóki nie zakończysz sesji, odrzuca zmiany grup, zmiany nazw i usuwanie kont.
- Nie ma telemetrii. Z własnej inicjatywy wysyła tylko zapytania o użycie, każde z loginem danego konta, a panel sprawdza na GitHub, czy jest nowsze wydanie ccam.

## Pliki ccam

- `~/.config/ccam/config.toml`: konta, grupy, reguły folderów i ustawienia.
- `~/.local/share/ccam/profiles/<name>/`: folder Claude Code każdego konta.
- `~/.local/share/ccam/groups/<group>/`: to, co współdzieli każda grupa.
- `~/.local/state/ccam/`: pamięć podręczna użycia i zapisy limitów, czasy uruchomień, znaczniki sesji, notatki dla `ccam next --continue` i inne dane stanu.
- `~/.local/state/ccam/claude-home.json`: to, co ccam ostatnio widział w `~/.claude` i `~/.claude.json`, żeby panel proponował tylko to, co zmieniło się od tamtej pory.
- `~/.local/bin/<shortcut>`: polecenia skrótów, czyli linki do ccam.

Zmienne `XDG_CONFIG_HOME`, `XDG_DATA_HOME` i `XDG_STATE_HOME` zmieniają położenie tych folderów. Wszystkie pliki wymienia [opis poleceń](/docs/commands#files).

## Powiązane

- [Jak ccam wybiera konto](/docs/account-selection)
- [Przełączanie kont](/features/launch)
- [Współdzielenie między kontami](/features/share)
- [CLAUDE_CONFIG_DIR wyjaśnione](/guides/claude-config-dir)
