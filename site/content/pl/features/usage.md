---
title: "Użycie wszystkich kont"
description: "ccam usage pokazuje naraz limity 5-godzinne, tygodniowe i modeli dla każdego konta Claude Code, a ccam statusline wyświetla konto i jego użycie w Claude Code."
updated: 2026-12-30
order: 3
translation: machine
sourceHash: "2df40c687862"
---

`ccam usage` pokazuje naraz dla wszystkich kont, jaka część każdego limitu jest już wykorzystana: 5-godzinnego limitu, tygodniowego limitu i osobnego tygodniowego limitu każdego modelu (na przykład Fable). Przydaje się przed rozpoczęciem długiego zadania albo wtedy, gdy Claude Code ostrzega, że limit jest blisko: od razu widać, które konto ma jeszcze zapas. `ccam statusline` wyświetla podczas pracy nazwę konta i jego użycie na pasku stanu Claude Code. Tokeny i szacowane koszty, z których bierze się to użycie, pokazuje `ccam ccusage`: uruchamia [ccusage](https://ccusage.com) dla rozmów wszystkich kont ([niżej](#tokens-and-costs-ccam-ccusage)).

## Użycie

### Wszystkie konta naraz

```sh
ccam usage
ccam u
```

`ccam usage`, w skrócie `ccam u`, sprawdza wszystkie konta i pokazuje, jaką część każdego limitu wykorzystało każde z nich. Nie przyjmuje argumentów, ale akceptuje `--dry-run`, bo nie zmienia niczego poza własną pamięcią podręczną.

```console
$ ccam usage
 1 personal  9h 36m ago (cached)
   5-hour   ░░░░░░░░░░░░░░░░░░░░   0%
   Weekly   ██████████████░░░░░░  70%  resets in 2d 16h
   Fable    ██░░░░░░░░░░░░░░░░░░  12%  resets in 2d 16h
 2 work      just now (cached)
   5-hour   █████░░░░░░░░░░░░░░░  24%  resets in 2h 29m
   Weekly   ████████░░░░░░░░░░░░  41%  resets in 3d 11h
   Fable    ███████████░░░░░░░░░  55%  resets in 5d 2h
 3 side      access token expired; `ccam side` renews it when it starts
→ Most headroom: personal   (open it with ccam next --auto)
```

Każde konto ma wiersz ze swoim numerem, nazwą i informacją, jak stare są jego liczby; `(cached)` oznacza, że liczby pochodzą z zapisanego pliku, a nie z endpointu. Pod nim każdy limit ma własny wiersz z 20-segmentowym paskiem, procentem i czasem do resetu okna: `5-hour`, `Weekly` (wszystkie modele), a potem osobne tygodniowe okno każdego modelu, na przykład `Fable`. Zamiast okna, którego konto nie ma, widać `-`. Procent zmienia kolor na żółty przy 80% i na czerwony przy 100%. W terminalu wszystkie konta pojawiają się od razu jako `fetching…`, a ccam rysuje wiersze konta, gdy tylko ono odpowie.

Jeśli Claude Code odrzucił żądanie, bo okno było pełne, ccam pokazuje dla tego okna 100% aż do resetu, chyba że sprawdzenie wykonane co najmniej 5 minut po limicie znów pokaże w nim zapas ([zapis limitu](#the-limit-record)).

Przy niezalogowanym koncie widać `not logged in → ccam login <name>`, a przy koncie z kluczem API `no limits (API)`. Wygasłe loginy opisano [niżej](#expired-logins).

Ostatni wiersz, widoczny tylko wtedy, gdy masz więcej niż jedno konto, wskazuje konto, które otworzyłby [`ccam next --auto`](/features/next), według niemal tych samych zasad: `auto_max_usage`, `auto_strategy`, [priorytety](/docs/account-selection#priority) przy `use_priority = true`, uruchomione sesje i organizacja ostatnio używanego konta; nigdy nie wskazuje konta z oknem na poziomie 100% ([Jak ccam wybiera konto](/docs/account-selection#choosing-by-usage)). W odróżnieniu od `ccam next --auto` nie sprawdza loginu, więc może wskazać konto, którego login wygasł. Przy domyślnej strategii `headroom` wiersz brzmi `→ Most headroom: <name>`; przy `expiring`, `expiring-weekly` lub `balance` albo gdy o wyborze zdecydował priorytet, podaje powód, na przykład `→ next --auto picks personal: its 5-hour window resets first, in 1h 12m (40% of its 5 hours used)`. Jak przejść na to konto po osiągnięciu limitu, opisują strony [Kontynuacja po osiągnięciu limitu](/features/next) i [Automatyczne przełączanie kont](/features/auto-switch).

### Śledzenie liczb na bieżąco

```sh
ccam usage --watch
ccam usage --watch=10
```

`--watch` rysuje raport od nowa co 60 sekund, aż naciśniesz Ctrl+C, a `--watch=10` co 10 sekund. Wartość 0 lub mniejsza też oznacza 60. Wartość podaje się po `=`: ccam odrzuca `--watch 10` i podpowiada poprawny zapis.

### Konta z zapasem na początku

```sh
ccam usage --usable-first
```

`--usable-first` wyświetla najpierw konta z zapasem, potem te na limicie, zaczynając od tego, które najszybciej znów będzie dostępne, a na końcu konta z nieznanym użyciem. Bez tej opcji konta są ułożone według numerów.

Wiersz tygodniowy kończy się napisem `ahead of pace`, gdy konto zużyło co najmniej o 15 punktów więcej ze swojego tygodnia, niż wynosi upłynięta część tygodnia. W pierwszej dobie tygodnia napis się nie pojawia.

### Szczegóły i JSON

```sh
ccam usage -v
ccam usage --json
```

`-v` (`--verbose`) dodaje pod każdym kontem wiersz `source:` z informacją, skąd pochodzą jego liczby (endpoint użycia, Claude Code, pasek stanu, zapisany plik albo limit użycia zgłoszony przez Claude Code). Gdy zapis limitu zastępuje liczby, pojawia się po nim wiersz taki jak `Weekly full: Claude Code reported the usage limit 1h 0m ago, so 100% until the reset`.

`--json` wypisuje raporty w formacie JSON dla skryptów: `name`, `slot`, `status`, `limits` (z `credits`, gdy konto ma włączone kredyty użycia), `source`, `at`, `error` oraz `limited` i `limited_windows`, gdy zapis limitu ustawia okna na 100%. Bez kont wypisuje `[]`.

### Wybór źródła liczb

```sh
ccam usage --source cache
ccam usage --source claude
ccam usage --no-cache
```

`--source` określa, skąd ccam bierze liczby:

- `live` pyta endpoint użycia, korzystając z loginu każdego konta. To wartość domyślna, chyba że `usage_source` w `config.toml` ustawia inną.
- `claude` zleca sprawdzenie użycia samemu Claude Code, więc ccam nie wysyła żadnego tokena ([niżej](#usage-from-claude-code-itself)).
- `cache` pokazuje tylko zapisane liczby i nie wysyła żadnych żądań sieciowych.

Każda inna wartość kończy się błędem `--source must be live, claude or cache`. Wynik sprawdzenia sprzed mniej niż 60 sekund ccam wykorzystuje ponownie, zamiast pytać od nowa; `--no-cache` mimo to pyta od nowa, z wyjątkiem konta, któremu endpoint kazał czekać po zbyt wielu zapytaniach ([Skąd pochodzą liczby](#where-the-numbers-come-from)).

### Użycie sprawdzane przez sam Claude Code

Przy `usage_source = "claude"` na początku `config.toml` (przed pierwszym `[[group]]`, `[[profile]]` lub `[[folder]]`) albo z `--source claude` ccam w ogóle nie odczytuje tokena logowania. Dla każdego konta uruchamia w jego folderze `claude -p --input-format stream-json --output-format stream-json --verbose --safe-mode --no-session-persistence` i wysyła na standardowe wejście żądanie `get_usage`, które obsługuje Claude Code 2.1.270 lub nowszy. Claude Code sprawdza użycie z własnym loginem i odpowiada danymi okna 5-godzinnego, tygodniowego i okien modeli.

Dzięki `--safe-mode` hooki, serwery MCP i pluginy konta się nie uruchamiają, a żadna sesja nie zostaje zapisana. Każde konto wymaga jednego uruchomienia Claude Code (około sekundy), więc to źródło jest wolniejsze niż `live`. ccam pyta wszystkie konta naraz, każde z limitem czasu 20 sekund, a 60-sekundowa pamięć podręczna działa jak zwykle.

Login, którego token dostępu wygasł albo wygaśnie w ciągu 5 minut, dostaje 50 sekund, bo Claude Code odnawia go przy starcie, a przerwane odnowienie może skończyć się utratą loginu. Jeśli ccam zrezygnuje z zapytania, daje takiemu odnowieniu jeszcze 5 sekund, a potem prosi Claude Code o zakończenie sygnałem SIGTERM; po nim Claude Code czeka jeszcze 2 sekundy na rozpoczęte odnowienie (Windows nie ma SIGTERM, więc tam ccam po prostu kończy proces).

Przy loginie, który całkowicie wygasł, ccam pokazuje `` login expired → `ccam login <name>` `` i nie uruchamia Claude Code. Claude Code oznacza to żądanie jako eksperymentalne, więc jeśli przestanie na nie odpowiadać, ccam pokaże zapisane liczby, a `ccam doctor` zgłosi problem. Gdy Claude Code odpowie, że jego własne sprawdzenie się nie udało, ccam pokazuje zapisane liczby z komunikatem `the usage endpoint gave Claude Code no usage (it may be refusing lookups for now)`, a nie plan bez limitów.

Z `--dry-run` ccam nie uruchamia Claude Code, bo Claude Code zapisuje w folderze konta; zamiast tego pokazuje zapisane liczby. `usage_source` przyjmuje `live` lub `claude`; `cache` jest dostępne tylko jako wartość `--source`.

### Użycie z innego komputera

```sh
ccam usage --json | ssh laptop ccam usage import - --hold 10m
```

Gdy kilka komputerów używa tych samych kont, jeden z nich może sprawdzać użycie dla wszystkich. `ccam usage import` odczytuje wyjście `ccam usage --json` z pliku albo ze standardowego wejścia, gdy podasz `-`, i dopasowuje konta według e-maila i organizacji. Żaden login nie jest odczytywany ani wysyłany. `--hold 10m` na 10 minut (najwyżej na godzinę) powstrzymuje komputer odbierający przed samodzielnym sprawdzaniem tych kont; `--hold 0` kończy to wstrzymanie. Wyjście starsze niż godzina jest odrzucane, a limit zgłoszony przez Claude Code na komputerze odbierającym pozostaje w mocy.

## Wygasłe loginy

Token dostępu jest ważny kilka godzin, a Claude Code odnawia go przy starcie. `ccam usage` nie odnawia go za ciebie, bo odnowienie loginu, którego właśnie używa sesja Claude Code, mogłoby tę sesję wylogować. Konto z wygasłym tokenem dostępu pokazuje ``access token expired; `ccam <name>` renews it when it starts`` (nad zapisanymi liczbami, jeśli takie są). Wystarczy raz uruchomić je przez `ccam <name>`, a Claude Code odnowi token, albo podać `--refresh`. [Panel](/features/dashboard) odnawia wygasłe tokeny tak jak `--refresh`. Gdy login całkowicie wygaśnie, bo wygasł jego token odświeżania albo Claude Code usunął go po tym, jak serwer go odrzucił, konto pokazuje `` login expired → `ccam login <name>` `` i trzeba zalogować się ponownie.

```sh
ccam usage --refresh
```

`--refresh` odnawia wygasłe tokeny dostępu. Login przechowywany w pęku kluczy macOS odnawia Claude Code, który ccam na chwilę uruchamia w folderze konta, więc działa to także dla kont działających i zaimportowanych, a zwykle trwa kilka sekund (najwyżej 50). Każdy inny login ccam odnawia sam, ale tylko dla kont bez działającej sesji Claude Code, niezależnie od tego, jak ją uruchomiono, i nigdy w zaimportowanym `~/.claude`; może to potrwać do 30 sekund ([Odnawianie tokenów](#renewing-tokens)). Nie da się go połączyć z `--dry-run`, bo nadpisuje tokeny logowania: `--dry-run cannot be combined with --refresh, which rewrites login tokens`.

## Użycie na pasku stanu

```sh
ccam statusline install
```

Od tej chwili Claude Code pokazuje na pasku stanu nazwę konta i jego użycie, na przykład:

```text
[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h
```

Każde okno ma pasek z 8 komórek, wypełnianych co jedną ósmą komórki, a potem procent i, po `↻`, czas do resetu (`42m`, `1h52m`, `4d3h`). Pasek i procent są zielone poniżej 70%, żółte od 70% i czerwone od 90%; przy ustawionym `NO_COLOR` nie mają koloru. `Fable` to tygodniowy limit Fable konta, wzięty z liczb, które ccam zapisał dla tego konta (pasek stanu nigdy nie pyta endpointu użycia); pojawia się tylko wtedy, gdy te liczby go zawierają, a jego reset jeszcze nie minął. ccam przyciemnia go, gdy liczby mają ponad godzinę, chyba że [zapis limitu](#the-limit-record) trzyma go na 100%; przyciemnienie zostaje przy `NO_COLOR`, żeby stara liczba nie wyglądała na aktualną. Od 90% pasek podpowiada też `→ ccam next --auto --continue`, chyba że opakowuje twoje własne polecenie paska stanu. Jeśli konto ma już polecenie paska stanu, ccam je zachowuje i dopisuje nazwę konta przed jego wynikiem. Pasek stanu zapisuje też swoje liczby, z których `ccam usage` korzysta, gdy endpoint nie odpowiada ([zbieranie danych z paska stanu](#the-status-line-collector)).

`ccam statusline install` nie przyjmuje opcji. Zapisuje polecenie `ccam statusline` w `settings.json` każdego konta. To polecenie odczytuje JSON paska stanu Claude Code ze standardowego wejścia, a jego jedyna opcja to `--wrap <command>`: istniejące polecenie paska stanu, przed którego pierwszym wierszem wyniku pojawi się nazwa konta. Oba polecenia odrzucają `--dry-run` komunikatem `` --dry-run is not supported by `ccam statusline`; nothing was changed ``.

## Tokeny i koszty: `ccam ccusage`

`ccam usage` pokazuje, jaką część każdego limitu wykorzystało konto. [ccusage](https://ccusage.com) liczy co innego: tokeny i szacowane koszty w logach rozmów Claude Code. Uruchomione samodzielnie szuka logów Claude Code tylko w `~/.claude` i `~/.config/claude` (albo w folderach wskazanych przez `CLAUDE_CONFIG_DIR`), więc spośród kont ccam widzi tylko to, które zaimportowano bez przenoszenia, czyli `~/.claude`. `ccam ccusage` uruchamia je z `CLAUDE_CONFIG_DIR` ustawionym na foldery wszystkich kont, które mają rozmowy, więc jeden raport obejmuje je wszystkie:

```sh
ccam ccusage
ccam ccusage daily --breakdown
ccam ccusage claude monthly --json
```

Samo `ccam ccusage` wypisuje dzienny raport ccusage dla wszystkich kont. ccam najpierw odczytuje własne opcje, a od pierwszego innego argumentu wszystko przekazuje do ccusage tak, jak to wpiszesz: `daily --breakdown` dodaje koszt w podziale na modele, a `claude monthly --json` obejmuje tylko Claude Code, w podziale na miesiące, w formacie JSON. `ccam ccusage -- --help` pokazuje pomoc samego ccusage. Jedyny argument, który ccam może zmienić, to `--config` dla `bun x` i `npx` (niżej).

```sh
ccam ccusage -a work blocks --active
ccam ccusage -a work,side weekly
```

`-a` (`--account`) ogranicza raport do wskazanych kont (nazwą lub numerem); kilka kont podaj po przecinku albo powtórz opcję. `blocks --active` pokazuje bieżący 5-godzinny blok, a każde konto ma własny, więc podaj przy nim jedno konto.

Gdy Bun jest w `PATH`, ccam uruchamia `bun x --bun ccusage`: Bun uruchamia zainstalowane przez ciebie `ccusage` albo pobiera je z npm, bez startowania Node.js. Bez Bun ccam uruchamia `ccusage`, jeśli jest zainstalowane, w przeciwnym razie `npx ccusage@latest`, które je pobiera. Bun i `npx` startują we własnym folderze ccam (`~/.local/state/ccam/ccusage`), a nie w folderze, w którym jesteś, więc znajdujący się tam projekt nie może podmienić tego, co uruchamiają, przez swój `node_modules/.bin`, `bin` w swoim `package.json` ani rejestr w swoim `.npmrc`. `ccam --dry-run ccusage`, zamiast uruchamiać polecenie, wypisuje je razem z `cd` do tego folderu. Gdy żadne z nich nie jest dostępne, ccam radzi zainstalować Node.js, Bun albo ccusage. W systemach Linux i macOS ccusage zastępuje proces ccam; w systemie Windows ccam czeka na jego zakończenie i kończy pracę z jego kodem wyjścia. W WSL ccam pomija `ccusage`, `bun` lub `npx` leżące na dysku Windows, bo uruchomiłyby się jako programy Windows bez dostępu do folderów kont; gdy `ccusage` z Windows jest tam pierwsze, ccam uruchamia to zainstalowane w systemie Linux albo pozwala Bun je pobrać.

- Raport obejmuje konta, których foldery zawierają rozmowy (folder `projects`). Rozmowa, którą konta współdzielą przez grupę, liczy się raz.
- Z `-a` konto, które współdzieli historię przez grupę, wnosi do raportu rozmowy całej grupy, a ccam informuje, czyje: `ccam: work shares its conversation history with personal, so the report counts their conversations too`.
- ccusage uwzględnia też inne znalezione narzędzia do programowania, takie jak Codex, chyba że wskażesz jedno: `ccam ccusage claude daily` obejmuje tylko Claude Code.
- Gdy uruchamia je ccam, ccusage czyta swoje ustawienia (`ccusage.json`) tylko z `./.ccusage` i z folderów kont. `--config` wskazuje inny plik: `ccam ccusage daily --config ~/.config/claude/ccusage.json`. Ponieważ Bun i `npx` startują we własnym folderze ccam, ccam przekazuje im `./.ccusage/ccusage.json` przez `--config`, gdy ten plik istnieje, a ty nie wskazujesz innego. Względną ścieżkę w `--config` zamienia na pełną. Inne ścieżki względne, takie jak `--pi-path`, ccusage odczytuje wtedy względem folderu ccam, więc podawaj je w całości.
- Folder, którego ścieżka zawiera przecinek, ccusage odczytałoby jako dwa foldery, więc ccam go odrzuca i podaje nazwę konta; pomiń to konto przez `-a`.
- `ccusage` jest poleceniem ccam, więc konto o nazwie ccusage uruchomisz przez `ccam run ccusage`; `ccam doctor` o tym przypomina.

## Tokeny według promptów: `ccam tokens`

```sh
ccam tokens
ccam tokens --hours 72 --limit 0
ccam tokens -a work --json
```

`ccam tokens` liczy tokeny wysłane i odebrane w ciągu ostatnich 24 godzin, najpierw dla każdego konta, a potem dla każdego z 25 ostatnich promptów, na podstawie rozmów zapisanych na tym komputerze. `--hours` sięga dalej wstecz, `--limit` ustawia, ile promptów wypisać (0 oznacza same sumy), a `-a` ogranicza wynik do jednego konta. Pokazuje liczby, czasy, modele i nazwy folderów projektów, ale nigdy treści promptu ani odpowiedzi. Nie potrzebuje żadnego innego programu; raporty według dni, tygodni lub miesięcy pokaże `ccam ccusage`. [Karta Tokens](/features/dashboard#the-tokens-tab) w panelu pokazuje tokeny w każdej godzinie i każdego dnia, dzięki czemu widać trend w czasie.

`COST` to koszt tokenów w dolarach amerykańskich według cen katalogowych Claude API, liczony żądanie po żądaniu: dane wejściowe, odczyty z pamięci podręcznej, zapisy do niej i dane wyjściowe po cenie modelu, który odpowiedział. To szacunek do porównań; subskrypcja nie jest według niego rozliczana. `+` po kwocie oznacza, że pominięto żądania do modelu, którego ceny ccam nie zna, a `-` – że pominięto wszystkie. Ceny są dołączone do ccam, więc ceny nowych modeli pojawiają się po `ccam update`.

Gdy konta współdzielą historię, ccam kieruje się kontem, które Claude Code zapisał w rozmowie, i własną notatką o każdej rozmowie, którą przeniósł. Żądania, których konta nie wskazuje żadne z nich, są wypisane jako `?`. Rozmowa wznowiona ręcznie jako inne konto nadal liczy się dla konta, od którego się zaczęła.

## Jak to działa

### Skąd pochodzą liczby

Liczby pochodzą z trzech źródeł:

- Endpoint użycia Anthropic, `GET https://api.anthropic.com/api/oauth/usage`, wywoływany z własnym loginem każdego konta. Nie jest publicznie udokumentowany i może się zmienić; `ccam doctor` poinformuje cię, gdy zmieni się jego format.
- Wartości, które Claude Code przekazuje poleceniu paska stanu, a `ccam statusline` zapisuje.
- Sprawdzenie wykonywane przez sam Claude Code, przy `usage_source = "claude"` ([wyżej](#usage-from-claude-code-itself)).

ccam sprawdza wszystkie konta naraz, każde osobnym zapytaniem, i odświeża wiersze konta, gdy tylko ono odpowie. Nawiązanie połączenia może trwać najwyżej 2 sekundy, a każde konto ma łącznie 3 sekundy. Konto, którego zapytanie się nie powiedzie lub które nie odpowie na czas, pokazuje zapisane liczby, więc jedno wolne konto nigdy nie wstrzymuje pozostałych. ccam nie podąża za przekierowaniami, bo przekierowanie wysłałoby token gdzie indziej, i odczytuje najwyżej 1 MB odpowiedzi.

<!-- motion:usage-fetch -->

`personal` i `work` odpowiadają na czas i pokazują aktualne liczby. Na odpowiedź `side` trzeba czekać dłużej niż 3 sekundy, więc ccam pokazuje zamiast tego jego zapisane liczby. Potem ccam rysuje blok dla każdego konta i wybiera konto wskazane w ostatnim wierszu.

Dla każdego konta ccam wykonuje po kolei te sprawdzenia:

<!-- motion:usage-cache -->

1. Z `--source cache` przechodzi od razu do zapisanych liczb.
2. Jeśli nie ustawiono `--no-cache`, ccam używa wyniku z `~/.local/state/ccam/usage/<name>.json` (pobranego z endpointu), o ile zmierzono go mniej niż 60 sekund temu, i ocenia go według bieżącego czasu: okno, które się w międzyczasie zresetowało, pokazuje 0%, a plik z datą późniejszą niż wskazanie zegara nie liczy się jako świeży. Dwa uruchomienia `ccam usage` pod rząd kosztują jedno zapytanie na konto.
3. ccam odczytuje login z `.credentials.json` (albo z pęku kluczy macOS), niczego w nim nie zmieniając, i to tylko część `claudeAiOauth`. Brak loginu subskrypcji oznacza `not logged in`, a gdy `.claude.json` zawiera klucz API, `no limits (API)`. Przy loginie, którego token odświeżania wygasł albo który Claude Code usunął, konto pokazuje `` login expired → `ccam login <name>` ``, a ccam go nie sprawdza.
4. ccam nie używa wygasłego tokena dostępu. Bez `--refresh` konto pokazuje zapisane liczby z komunikatem ``access token expired; `ccam <name>` renews it when it starts``.
5. W przeciwnym razie ccam wywołuje endpoint. Kod 401 lub 403 oznacza wygasły login (`login expired: authentication failed (401)`), a każdy inny status lub odpowiedź, której nie da się odczytać, to błąd; w obu przypadkach ccam pokazuje zapisane liczby. Zapytanie przerwane przez Ctrl+C kończy się komunikatem `cancelled`. Kod 429 oznacza, że endpoint dostał zbyt wiele zapytań dla tego konta: ccam zapisuje `<name>.pause` z czasem następnego zapytania (`Retry-After` albo 5 minut, najwyżej godzina), pokazuje zapisane liczby z komunikatem `rate limited by the usage endpoint; asking again after 15:10` i do tego czasu nie wywołuje endpointu dla tego konta, nawet z `--no-cache`. Natychmiastowe ponowienie tylko przedłużyłoby blokadę.
6. Poprawną odpowiedź ccam zapisuje w `<name>.json` razem z czasem pomiaru.

Jako zapisane liczby ccam bierze wynik najnowszego zachowanego sprawdzenia (`<name>.json` albo `<name>.claude.json` ze sprawdzeń przez Claude Code), a gdy `<name>.statusline.json` zapisano później, nakłada na nie 5-godzinne i tygodniowe okno z paska stanu; okna modeli, których pasek stanu nie zna, zostają takie, jakie zapisało sprawdzenie. Okno, które zresetowało się od zapisania liczb, pokazuje 0%, bo stary procent już nie obowiązuje. Dlatego `personal` w przykładzie pokazuje `0%` bez czasu resetu.

Endpoint odpowiada w dwóch formatach. Nowszy ma tablicę `limits` z wpisami `session` (5-godzinny), `weekly_all` i `weekly_scoped` (dla poszczególnych modeli). Starszy ma obiekty `five_hour`, `seven_day`, `seven_day_opus` i `seven_day_sonnet`. ccam odczytuje oba: tablica `limits` ma pierwszeństwo, a stare obiekty uzupełniają to, czego w niej brakuje. Odpowiedź bez żadnych limitów ccam traktuje jako zmianę formatu, o której informuje `ccam doctor`.

### Zapis limitu

Gdy Claude Code zatrzyma turę na limicie użycia, hook [pluginu ccam](/docs/install#claude-code-plugin) odczytuje z rozmowy odrzucone żądanie: które okno było pełne (5-godzinne, tygodniowe, Opus, Sonnet lub Fable) i kiedy się resetuje. Zapisuje to w `~/.local/state/ccam/usage/<name>.limit.json`. ccam nakłada ten zapis na wszystko, co wie, niezależnie od źródła: każde okno z zapisu liczy się jako 100% aż do swojego resetu, bez względu na to, jak stare lub niskie są zapisane liczby. Dzięki temu `ccam next --auto`, `ccam pick`, `--fallback` i [`auto_switch`](/features/auto-switch) nie wybiorą tego konta ponownie przed resetem.

Limit może się skończyć przed czasem resetu, na przykład gdy użyjesz resetu limitu (`/limit-reset` w Claude Code). Dlatego gdy sprawdzenie endpointu użycia (przez ccam albo przez Claude Code) wykonane co najmniej 5 minut po limicie pokazuje to okno poniżej 100%, w tym oknie liczy się to sprawdzenie, a nie zapis. Pasek stanu się tu nie liczy. Dzięki tym 5 minutom konto, któremu przed chwilą odrzucono żądanie, nie zostanie znowu wybrane na podstawie liczb, w których limitu jeszcze nie widać.

Gdy nic więcej nie wiadomo, konto pokazuje sam zapis (z `-v`: `source: the usage limit Claude Code reported`). Hook nie tworzy zapisu dla sesji nienadzorowanych (przebiegów `-p` i sesji w tle), choć `ccam agent` zapisuje limity, na które trafiają jego własne przebiegi. Nie tworzy go też dla zatrzymania ustawionego przez organizację (na przykład gdy skończyło się jej użycie albo limit grupy wynosi $0), które jej administratorzy mogą zdjąć w każdej chwili. `ccam login` na inne konto Claude usuwa zapis; usunięcie pliku też go kasuje.

### Odnawianie tokenów

Tokeny odświeżania podlegają rotacji: odnowienie daje nowy token odświeżania i unieważnia stary. Gdyby ccam odnowił login w czasie, gdy Claude Code działa jako to samo konto, ta sesja zostałaby wylogowana. Dlatego `ccam usage` tokeny tylko odczytuje i nigdy ich nie zapisuje, chyba że podasz `--refresh`.

ccam nigdy nie zapisuje w pęku kluczy macOS. Dla wygasłego loginu z pęku kluczy uruchamia Claude Code w folderze konta z żądaniem opisanym [wyżej](#usage-from-claude-code-itself): Claude Code odnawia login przy starcie, pod własnymi blokadami, więc działające sesje konta pozostają zalogowane. Potem ccam pyta endpoint użycia z odnowionym tokenem. Jednocześnie trwa tylko jedno odnowienie danego loginu, a `ccam rename`, `remove` i `logout` w tym czasie odmawiają działania. Po Ctrl+C rozpoczęte odnowienie dostaje jeszcze 5 sekund, zanim ccam poprosi Claude Code o zakończenie. Jeśli login nadal jest wygasły, konto pokazuje `token not renewed: still expired after running Claude Code`.

Dla loginu z `.credentials.json` ccam:

1. odmawia odnowienia dla kont, których foldery `ccam import` zarejestrował bez przenoszenia, bo zwykłe `claude` może korzystać z tego loginu bez wiedzy ccam;
2. zakłada plik blokady `~/.local/state/ccam/locks/profile-<name>.refresh.lock`, żeby dwa procesy ccam nigdy nie odnawiały tego samego tokena jednocześnie; dopóki blokada jest założona, konto pokazuje `token not renewed: another ccam process is using this login right now (a refresh, rename, remove or logout)`. `ccam rename`, `remove` i `logout` też ją zakładają i odmawiają działania, gdy trwa odnawianie;
3. po założeniu blokady odmawia odnowienia, jeśli działa jakakolwiek sesja tego konta, bez względu na to, jak ją uruchomiono: przez ccam, zwykłe `claude`, IDE albo jako sesję w tle (wraz z obsługującym ją demonem, który sam odnawia login); pomija też zapytanie, jeśli inny proces już odnowił token;
4. niczego nie wysyła, dopóki Claude Code trzyma w folderze konta własne blokady odnawiania (`.oauth_refresh.lock`, `<folder>.lock`), bo oznacza to, że Claude Code właśnie odnawia ten login;
5. wysyła token odświeżania do endpointu tokenów i czeka na odpowiedź do 30 sekund, czyli tyle, ile Claude Code daje własnym odnowieniom. Wysłanego żądania nic nie przerywa, nawet Ctrl+C: serwer mógł już wymienić token odświeżania, a nowy login jest tylko w jego odpowiedzi. Ctrl+C lub rozłączenie terminala kończy pozostałe zapytania, a ccam kończy pracę (z kodem 130 po Ctrl+C), gdy tylko zapisze odpowiedź;
6. zapisuje wynik pod blokadą zapisu Claude Code (`.storage-write.lock`) i zmienia tylko pola tokenów w `.credentials.json` w jego aktualnej postaci: to, co Claude Code w międzyczasie zapisał (na przykład logowanie do serwera MCP), zostaje, login odnowiony w międzyczasie przez Claude Code zostaje zachowany, a wylogowania ccam nigdy nie cofa. Gdy odpowiedź podaje czas ważności nowego tokena odświeżania, ccam zapisuje go jako `refreshTokenExpiresAt`, tak jak robi to Claude Code.

Gdy odnowienie się nie powiedzie, ccam podaje przyczynę w wierszu konta albo nad jego zapisanymi liczbami, na przykład `token not renewed: a session is running` albo `login may be lost: …`, gdy żądanie zostało wysłane, ale jego odpowiedzi nie dało się użyć ani zapisać. W tym drugim przypadku ccam radzi uruchomić `ccam login <name>`, jeśli Claude Code poprosi potem o zalogowanie.

### Zbieranie danych z paska stanu

Claude Code uruchamia polecenie paska stanu i przekazuje mu potokiem dokument JSON. ccam odczytuje z niego nazwę modelu i `rate_limits`:

<!-- motion:usage-statusline -->

1. ccam rozpoznaje konto po `CCAM_PROFILE`, które sam ustawia przy uruchamianiu Claude Code, a w przeciwnym razie po dopasowaniu `CLAUDE_CONFIG_DIR` do folderów kont.
2. ccam odczytuje `rate_limits.five_hour` i `rate_limits.seven_day`. Dla kont z kluczem API oraz przed pierwszą odpowiedzią w sesji JSON nie zawiera limitów; wtedy ccam niczego nie zapisuje.
3. ccam zapisuje `~/.local/state/ccam/usage/<name>.statusline.json`. `ccam usage` korzysta z tego pliku, gdy endpoint nie odpowiada.
4. ccam wypisuje `[name] model  5h <bar> N% ↻<left>  7d <bar> N% ↻<left>`. Model pomija, gdy jest nieznany, a okno – gdy nie zna jego użycia; po nich dopisuje `Fable <bar> N% ↻<left>`, gdy zapisane liczby zawierają to okno (z resetem, który jeszcze nie minął). Część z `↻` znika, gdy okno nie ma znanego resetu w przyszłości. Z `--wrap` uruchamia twoje polecenie przez `sh -c` z tym samym wejściem i wypisuje jego wynik tak, jak Claude Code pokazuje pasek stanu: każdy niepusty wiersz, z `[name]` przed pierwszym. Gdy polecenie zawiedzie, pasek pokazuje samą nazwę konta. W systemie Windows ccam uruchamia polecenie tak jak Claude Code: przez Git Bash, jeśli jest zainstalowany, a w przeciwnym razie przez PowerShell.
5. Gdy 5-godzinne lub tygodniowe użycie wynosi co najmniej 90% i istnieje inne konto, drugi wiersz, pod pierwszym, pokazuje podpowiedź `→ ccam next --auto --continue`, na przykład `[work] Opus  5h ███████▌ 93% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`. Do wyniku opakowanego polecenia ccam takiej podpowiedzi nie dodaje.

Opakowane polecenie nie ma własnego limitu czasu: Claude Code daje poleceniu paska stanu 10 minut i przerywa przebieg, gdy zaczyna się nowsza aktualizacja, więc wolne polecenie zachowuje się tak samo jak bez ccam. Gdy Claude Code kończy ccam, kończy się też to polecenie (w systemach Linux i macOS razem ze wszystkimi procesami, które uruchomiło).

`ccam statusline install` zapisuje `statusLine` w `settings.json` każdego konta i zachowuje pozostałe klucze obiektu, takie jak `padding`, `refreshInterval` i `hideVimModeIndicator`. Gdy konto ma już polecenie paska stanu, ccam zachowuje je jako `--wrap '<old command>'`, a w systemie Windows jako `--wrap-base64 <base64>`, które w żadnej z dwóch powłok nie wymaga cudzysłowów. Jeśli pasek stanu już uruchamia ccam (z innej ścieżki albo w cudzysłowach w stylu starszej wersji), ccam zastępuje go, zamiast opakowywać, i zachowuje opakowane przez niego polecenie.

W systemie Windows ccam zapisuje swoją ścieżkę ze zwykłymi ukośnikami i z `~` zamiast folderu domowego (`~/.local/bin/ccam.exe statusline`), co rozumieją zarówno Git Bash, jak i PowerShell. Ścieżkę, która wymaga cudzysłowów, ccam zapisuje w pełnej postaci dla powłoki używanej przez Claude Code: `'…'` dla Git Bash, `& '…'` dla PowerShell. `settings.json` współdzielony przez grupę ccam zapisuje raz, przez jego link, więc dostaje go każde konto w grupie. Ponowne uruchomienie wypisuje `(already set)` dla plików, które już korzystają z ccam.

## Bezpieczeństwo i przypadki brzegowe

- `ccam usage` nigdy nie zmienia pliku z tokenami, chyba że podasz `--refresh`. Gdy token dostępu wygaśnie, uruchom konto raz przez `ccam <name>`, a Claude Code go odnowi. Login, który całkowicie wygasł, wymaga `ccam login <name>`.
- `--refresh` nigdy nie rusza pliku logowania działającego konta (nawet gdy Claude Code uruchomiono bez ccam) ani zaimportowanego, a loginy z pęku kluczy zostawia Claude Code. Gdy odnowienie zostanie odrzucone, konto pokazuje zapisane liczby i przyczynę (`token not renewed: …`).
- Endpoint użycia nie jest publicznie udokumentowany i może się zmienić. Wtedy nadal widzisz zapisane liczby, a `ccam doctor` zgłasza zmianę formatu.
- Gdy nie ma ani zapisanych liczb, ani odpowiedzi, wiersz konta pokazuje `lookup failed:` i przyczynę, na przykład `no saved usage` przy `--source cache`.
- Pliki pamięci podręcznej zawierają tylko procenty i czasy resetu, nigdy tokeny.

## Powiązane

- [Jak ccam wybiera konto](/docs/account-selection)
- [Kontynuacja po osiągnięciu limitu](/features/next)
- [Automatyczne przełączanie kont](/features/auto-switch)
- [Co zrobić, gdy Claude Code osiągnie limit użycia](/guides/usage-limit-workflow)
- [Opis poleceń](/docs/commands)
