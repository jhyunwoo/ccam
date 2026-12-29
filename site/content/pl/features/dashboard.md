---
title: "Panel"
description: "ccam w terminalu otwiera pełnoekranowy panel z kontami, grupami, regułami folderów, rozszerzeniami i sprawdzeniami; każda zmiana najpierw pokazuje plan."
updated: 2026-12-30
order: 10
translation: machine
sourceHash: "a910039104e5"
---

Polecenie `ccam` bez argumentów otwiera pełnoekranowy panel, o ile standardowe wejście i wyjście są podłączone do terminala; w przeciwnym razie wypisuje to samo co `ccam list`. Panel pokazuje użycie i grupy każdego konta, a przy tym robi to samo co polecenia: uruchamia konta, dodaje je i loguje, zmienia grupy, ustawia reguły folderów, wyświetla sesje w tle, sprawdza i naprawia. Uruchomienie konta albo podłączenie się do sesji w tle zamyka panel. Przy dodawaniu konta lub logowaniu panel na chwilę oddaje terminal, a potem do niego wraca.

```console
 ccam v0.14.0 · 3 accounts · 2 groups               ✔ default · ▸ this folder · • running

 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Your Claude accounts and their usage limits; enter launches the selected one.

 All accounts (2 of 3)  5-hour ████░░░░  48%   Weekly ██████░░  70%   Fable ████░░░░  49%
    # Account       5-hour        Weekly        Fable         Last  Groups
   1. personal ✔  ↻  72% 1h 40m    41% 3d 6h     88% 3d 6h    -     default
 ❯ 2. work      ▸•   25% 4h 12m   100% 22m       10% 5d 2h    -     default team
   3. side          ✘ not logged in                           -     no group

 enter to launch · n for most room · r to refresh · a to add · ? for shortcuts
```

Wiersz pod nazwami kart jednym zdaniem wyjaśnia, do czego służy bieżąca karta. W szerszym terminalu karta Accounts pokazuje też adres e-mail każdego konta. W terminalu o szerokości około 92 kolumn lub większej koniec wiersza z kartami pokazuje na każdej karcie, czy włączone jest [`auto_switch`](/features/auto-switch) (Linux i macOS; Windows je ignoruje); włącza je lub wyłącza [karta Settings](#the-settings-tab). Gdy jest włączone, karta Health wymienia, czego mu jeszcze brakuje: Claude Code 2.1.214 lub nowszego oraz pluginu ccam włączonego na każdym koncie, które loguje się subskrypcją Claude. Gdy [priorytety](/docs/account-selection#priority) są włączone, wiersz z kartami mówi też `priority on`, jeśli jest na to miejsce, a karta Accounts dodaje kolumnę `Prio` (`-` oznacza brak). Gdy konta wybiera [strategia](/docs/account-selection#choosing-by-usage) inna niż domyślna, wiersz z kartami podaje jej nazwę, jeśli jest na to miejsce: `by weekly reset`, `by 5-hour reset` lub `by balance`. W wąskim terminalu znika najpierw `priority on`, potem strategia.

Przy każdym otwarciu panel sprawdza w tle na GitHub, czy jest nowsze wydanie ccam. Pierwszy ekran nigdy na to nie czeka, a bez dostępu do sieci nic się nie pojawia. Gdy nowsze wydanie jest dostępne, poleca je wiersz pod tytułem:

```console
 ● ccam 0.10.2 is available (you have 0.10.1) · press U to update
```

`U` najpierw pyta o zgodę, a potem aktualizuje ccam tak samo jak [`ccam update`](/features/update): sprawdza sumy kontrolne SHA-256 wydania i podmienia ccam w jednym kroku. Otwarty panel to nadal stara wersja, więc zamknij go i uruchom `ccam` ponownie. Jeśli aktualizacji nie da się wykonać z panelu, na przykład gdy ccam zainstalowano z pakietu `.deb`, panel pokazuje tę samą wskazówkę co `ccam update` i nadal proponuje aktualizację.

Pierwszy ekran panel rysuje na podstawie samego `config.toml` w czasie znacznie krótszym niż 100 ms, a użycie uzupełnia, w miarę jak kolejne konta odpowiadają. Każdy limit ma osobną kolumnę: okno 5-godzinne, tygodniowe okno dla wszystkich modeli i osobne tygodniowe okno Fable; `-` oznacza, że konto nie ma takiego okna. Kolumna pokazuje procent użycia i czas do resetu okna (`1h 40m`, `3d 6h`), odliczany na bieżąco, dopóki panel jest otwarty. W terminalu o szerokości około 94 kolumn lub większej przed procentem pojawia się też pasek. Procent zmienia kolor na żółty przy 80% i na czerwony przy 100%. `↻` oznacza konto, które ma niewykorzystany reset limitu; może go użyć `/limit-reset` w Claude Code. ccam wie o nim tylko z tego, co Claude Code zapisał w folderze konta przy ostatnim uruchomieniu, o ile było to w ciągu ostatnich trzech dni. Konto bez tego znacznika może więc mieć taki reset, a panel nie potrafi powiedzieć, ile ich jest. Jeśli zapytanie o użycie się nie powiedzie, panel pokazuje przyciemnione wartości z pamięci podręcznej. Dla okna, które Claude Code zgłosił jako pełne, panel pokazuje 100% aż do resetu.

Konto z wygasłym tokenem dostępu, co zdarza się po kilku godzinach bez użycia, pokazuje najpierw przyciemnione wartości z pamięci podręcznej. ccam w tym czasie odnawia token, tak jak [`ccam usage --refresh`](/features/usage#expired-logins), a potem pokazuje bieżące wartości. Jeśli token nie dał się odnowić, wartości pozostają przyciemnione, a gdy ich nie ma, widać blade `⚠ token expired`. Na przykład poza pękiem kluczy macOS ccam nie odnawia loginu działającego konta. Gdy ten sam login znajduje się też w folderze innego konta, ccam odnawia go tylko po naciśnięciu `r`, bo odnowienie wylogowuje to drugie konto. `⚠ login expired` oznacza, że konto trzeba zalogować ponownie przez `ccam login`.

Przy dwóch lub więcej kontach wiersz nad tabelą pokazuje, jaka część limitów wszystkich kont jest wykorzystana: dla każdego okna to średni procent kont, które je zgłaszają, przy czym konto na limicie liczy się jako 100%. `All accounts (2 of 3)` oznacza, że jedno konto nie ma danych (jeszcze się wczytuje, jest wylogowane albo używa klucza API); Fable uwzględnia tylko konta, które mają okno Fable. W terminalu węższym niż około 75 kolumn ten wiersz pokazuje procenty bez pasków, a poniżej około 62 kolumn zaczyna się od `All (2 of 3)`. Gdy konta nie mieszczą się na ekranie, ten wiersz i nagłówki kolumn zostają nad nimi, a `↑ 2 more` i `↓ 1 more` liczą konta poza widokiem.

## Karty

| Karta | Co pokazuje | Klawisze |
| --- | --- | --- |
| Accounts | numer, nazwa, adres e-mail, użycie 5-godzinne, tygodniowe i Fable z czasem do każdego resetu, ostatnie użycie, grupy; `✔` konto domyślne, `▸` konto tego folderu, `•` działa (także Claude Code uruchomiony bez ccam: zwykłe `claude`, IDE, sesje w tle i ich demon), `↻` ma niewykorzystany reset limitu | poniżej |
| Agents | to, co wyświetla [`ccam agents`](/features/agents): sesje w tle i otwarte sesje wszystkich kont, z ich stanem, folderem i czasem startu (poniżej) | `enter` podłączenie (jak `ccam attach`), `x` zatrzymanie, `r` ponowne wczytanie |
| Tokens | tokeny wysłane i odebrane w każdej godzinie lub każdego dnia, dla wszystkich kont albo dla jednego, na wykresie i w tabeli (poniżej) | `d` godziny lub dni, `a` następne konto, `↑`/`↓` ruch, `r` ponowne liczenie |
| Groups | każda grupa, co współdzieli i jakie ma konta, a także konta spoza grup | `enter` edycja, `n` nowa grupa, `e` zmiana nazwy, `x` usunięcie |
| Folders | reguły [`ccam folder`](/features/folder) i reguła, która obowiązuje tutaj, także po wejściu do folderu przez dowiązanie symboliczne (nowe reguły ccam zapisuje z rozwiązanymi dowiązaniami) | `n` użycie konta w tym folderze, `enter` zmiana, `x` usunięcie |
| Extensions | to, co pokazuje [`ccam ext`](/features/ext): każde rozszerzenie raz, z grupami, z których pochodzi, `off:` z kontami, na których plugin nie jest włączony, własne serwery konta obowiązujące tylko w tym folderze, `This folder's project` oraz problemy, które nie dotyczą żadnego konta | `r` ponowne wczytanie |
| Sign-ins | serwery MCP, do których każde konto musi się jeszcze zalogować, z linkiem do logowania i jego stanem (poniżej) | `enter` otwarcie linku, `o` otwarcie wszystkich oczekujących linków, `p` wklejenie adresu URL przekierowania, `x` pominięcie, `r` ponowne sprawdzenie |
| Health | wyniki [`ccam doctor`](/features/doctor), w osobnej ramce dla każdego konta (poniżej) | `f` naprawa zaznaczonej ramki, `F` naprawa wszystkiego (`doctor --fix`), `↑`/`↓` przejście między ramkami |
| Settings | czy [priorytety](/docs/account-selection#priority) są włączone, jak konta są [wybierane według użycia](/docs/account-selection#choosing-by-usage) i czy [`auto_switch`](/features/auto-switch) jest włączone (poniżej) | `↑`/`↓` przejście, `enter` włączenie lub wyłączenie albo wybór |

`←`/`→` lub `Tab` przełączają karty, a `?` wyświetla klawisze bieżącej karty. `r` odświeża użycie z pominięciem krótkotrwałej pamięci podręcznej, odnawia wygasłe tokeny dostępu i ponownie wczytuje karty Agents, Tokens, Extensions, Sign-ins i Health. `q` lub `Esc` zamyka panel. Przed zamknięciem panelu lub uruchomieniem konta panel czeka na odpowiedź na wysłane już odnowienie: serwer mógł wymienić token odświeżania, a ważny login jest tylko w tej odpowiedzi.

## Klawisze na karcie Accounts

| Klawisz | Działanie |
| --- | --- |
| `Enter` | Uruchamia Claude Code jako zaznaczone konto |
| `1`–`9` | Przechodzi do konta o tym numerze; żeby wybrać 12, wpisz szybko `1` `2`. Konto uruchamia dopiero `Enter` |
| `↑`/`↓`, `k`/`j` | Przesuwa zaznaczenie |
| `n` | Uruchamia konto, które wybrałoby [`ccam next --auto`](/features/next) ([zasady wyboru](/docs/account-selection#choosing-by-usage)) |
| `o` | Uruchamia z opcjami: `--continue`, `--resume`, innymi argumentami albo jako próbne uruchomienie |
| `u` | Szczegóły użycia: okna 5-godzinne, tygodniowe i okna modeli z czasem resetu, informacja, czy konto ma niewykorzystany reset limitu, oraz skąd pochodzą liczby |
| `a` | Dodaje konto (kreator opisany niżej) |
| `l` | Loguje konto ponownie |
| `s` | Wybiera grupy konta |
| `d` | Ustawia konto jako domyślne |
| `f` | Przypisuje konto do bieżącego folderu |
| `e` | Zmienia nazwę konta |
| `c` | Ustawia lub usuwa polecenie skrótu konta |
| `p` | Ustawia [priorytet](/docs/account-selection#priority) konta: 1 lub więcej, niższa liczba jest używana wcześniej; puste oznacza brak. Priorytety liczą się tylko wtedy, gdy są włączone na [karcie Settings](#the-settings-tab) |
| `x` | Usuwa konto (najpierw pyta, z zaznaczonym No) |

## Karta Health

Po otwarciu karta Health wykonuje sprawdzenia [`ccam doctor`](/features/doctor) i rysuje ten sam widok: najpierw wiersz ze znacznikami wszystkich kont, a pod nim ramkę dla każdego konta. Każdy wiersz ramki to jeden sprawdzony obszar (najpierw `Folder`, `Login` i `Share links`) ze znacznikiem `✔` (w porządku), `ℹ` (informacja), `⚠` (ostrzeżenie) lub `✘` (błąd). Od razu widać więc, które konto ma problem i gdzie. Wyniki, które nie dotyczą żadnego konta, trafiają do ramki `General`.

```console
 ✘ personal   ⚠ work

 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

 4 problems; f repairs the selected box, F all of them (ccam doctor --fix).
```

`↑`/`↓` przechodzą między ramkami, a zaznaczoną ramkę panel rysuje kolorem akcentu. `f` naprawia tylko zaznaczoną ramkę, tak jak zrobiłby to `ccam doctor --fix`: w ramce konta naprawia wyłącznie to konto, a w ramce `General` wyniki niezwiązane z żadnym kontem (ścieżki pluginów i skróty). Pozostałe konta panel tylko sprawdza ponownie. Przed naprawą pyta o zgodę (``Like `ccam doctor --fix`: missing links and group folders are made, and a real file where a link belongs is backed up first; where the group has its own copy, the account then sees the group's. Nothing is lost.``), a dla ramki, w której nie ma czego naprawiać, wyświetla tylko `nothing to repair in <name>`. `F` naprawia wszystko naraz, jak `ccam doctor --fix`, a `r` sprawdza wszystko jeszcze raz.

## Karta Agents

Karta Agents pokazuje to, co wypisuje [`ccam agents`](/features/agents): sesje w tle i otwarte sesje wszystkich kont, każdą z kontem, do którego należy. Panel odpytuje naraz Claude Code wszystkich kont (`claude agents --json`, z limitem czasu 15 sekund dla każdego konta) przy pierwszym otwarciu karty, po `r`, po zatrzymaniu sesji i po zmianie konfiguracji. Dopóki nie odpowiedzą wszystkie konta, karta wyświetla `Asking every account's Claude Code for its sessions…`.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Background agents and open sessions of every account; enter attaches to one.

    Account   ID        Name   State          Folder      Started
 ❯  work      -         -      open (busy)    ~/code/web  now
    personal  49ec0028  probe  blocked, idle  ~/code/app  12m

 ✘ lab: could not list its sessions: exit status 1 'claude agents --json' is
   not available in this environment.

 enter to attach · x to stop · r to reload · ? for shortcuts
```

`State` to stan sesji w tle i to, co robi jej proces, albo `open` dla sesji interaktywnej, tak jak w `ccam agents`. Jeśli konta nie da się odpytać, pod listą pojawia się wiersz `✘` z odpowiedzią Claude Code, jak przy koncie `lab` powyżej, które ma wyłączony widok agentów. Zakończonych sesji w tle karta nie pokazuje (wyświetla je `ccam agents --all`). Gdy wszystkie konta odpowiedziały i żadne nie ma sesji, karta wyświetla ``No sessions. Start one in the background with `ccam <account> --bg "…"`.`` W wąskim terminalu karta ukrywa kolejno `Started`, `Name` i `Folder`, a długie ścieżki folderów skraca od lewej.

`Enter` na sesji w tle zamyka panel i otwiera tę sesję w bieżącym terminalu jako jej konto, tak jak `ccam attach <id>`. Panel już nie wraca (w Claude Code `←` przechodzi do widoku agentów, a `Ctrl+Z` do powłoki). Otwarta sesja nie ma identyfikatora, więc `Enter` i `x` informują tylko, że potrzebna jest sesja w tle. `x` najpierw pyta, z zaznaczonym `No, keep it`: ``It runs as personal. Like `ccam personal stop 49ec0028`, Claude Code stops it and keeps its conversation, which `ccam attach 49ec0028` opens again.`` Po potwierdzeniu ccam uruchamia `claude stop <id>` jako to konto, wyświetla ``49ec0028 (personal) stopped; `ccam attach 49ec0028` opens it again`` albo powód niepowodzenia i wczytuje listę od nowa.

## Karta Tokens

Karta Tokens pokazuje, ile tokenów konta zużyły w każdej godzinie i ile to kosztowało według cen API, dzięki czemu widzisz, kiedy toczyła się praca i jak zmienia się ona z dnia na dzień. Liczy te same żądania co [`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens), na podstawie rozmów zapisanych na tym komputerze: bez claude.ai i bez tych samych kont na innym komputerze.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Tokens sent and received per hour on this computer; cost at API list prices.

 Tokens per hour · all accounts · 24h 1.0B ($1,046) · 7d 6.7B ($5,180) · counted at 14:30

 246.5M │          █
        │          █▂                 ▂     ▆                                             ▁
        │    ▁▆    ██                 █▂  ▁ █                  ▄ ▁▅▅ ▂                   ▄█
        │    ███ ▄▅██▆   ▇            ██ ▇████               ▁▂█ ███▄█   ▁           ▃▅▁ ██
        │   ▂███▅█████▄ ▅█▇         ▃▇██▅█████▅ ▆▇█         ▃███▆█████▅ ▇█▅         ▄███▇██
      0 └─────────────────────────────────────────────────────────────────────────────────▲
                12:00       12-27       12:00       12-28       12:00       12-29

    Hour          Tokens       Cost     Sent  Received  From cache  Requests
 ❯  12-29 14:00   155.2M    $181.06   154.4M    878.4k         89%       460
    12-29 13:00   122.3M    $161.37   121.6M    683.2k         87%       362
    12-29 12:00    41.1M     $94.98    40.9M    195.2k         74%       120
   ↓ 141 more

 d for days · a for one account · r to count again · ? for shortcuts
```

Najnowsza godzina jest po prawej stronie wykresu i na górze tabeli, a `▲` wskazuje zaznaczoną. `Tokens` to `Sent` plus `Received`. `Cost` to koszt tych tokenów w dolarach amerykańskich według cen katalogowych Claude API, czyli szacunek do porównań: subskrypcja nie jest według niego rozliczana. `Sent` to wszystko, co niesie żądanie: nowe dane wejściowe, to, co odczytano z pamięci podręcznej promptów, i to, co do niej zapisano; `From cache` to część, która została z niej odczytana. `d` przełącza między godzinami (ostatnie 30 dni) a dniami, a `a` przechodzi od wszystkich kont do kolejnych kont, które mają tokeny. `?` oznacza żądania, których konta nic nie wskazuje, oraz usunięte konta. W terminalu mającym mniej niż 22 wiersze tabela wyświetla się bez wykresu.

Claude Code usuwa stare rozmowy – po 30 dniach, chyba że `cleanupPeriodDays` stanowi inaczej – dlatego ccam przechowuje liczby z każdej godziny w `~/.local/state/ccam/token-hours.json`: czasy, nazwy kont, liczniki i koszty, nigdy treść promptu ani odpowiedzi. Przy pierwszym otwarciu karty ccam odczytuje ostatnie 30 dni, co może potrwać kilka sekund; później tylko to, co przybyło od ostatniego razu. Liczy, gdy otwierasz kartę i po naciśnięciu `r`, a w tle nic nie działa, więc otwieraj kartę co najmniej raz na 30 dni, żeby nie powstała luka.

## Karta Sign-ins

Każde konto ma własne logowania do serwerów MCP, więc serwer, który wczytuje pięć kont, wymaga pięciu logowań. Karta Sign-ins zbiera je wszystkie na jednym ekranie i sama je uruchamia. Gdy otworzysz kartę lub naciśniesz `r`, ccam uruchamia `claude mcp list` jednocześnie jako każde konto w bieżącym folderze, z limitem czasu 60 sekund dla każdego konta, i zostawia serwery, które polecenie oznacza jako `Needs authentication`: własne serwery konta, zatwierdzone serwery projektu z tego folderu, serwery pluginów i konektory claude.ai. Serwery, które konto dostaje wyłącznie od grupy z domyślną strategią `mcp_strategy = "flag"`, nie trafiają na listę, bo ccam przekazuje je Claude Code dopiero przy uruchamianiu sesji, a ani `claude mcp list`, ani `claude mcp login` ich nie widzą. Serwery grupy skopiowane do pliku `.claude.json` konta, przy `mcp_strategy = "sync"` albo na potrzeby Remote Control, są na liście ([współdzielenie MCP](/features/mcp#how-it-works)).

Wiersze pojawiają się w miarę, jak konta odpowiadają, pod napisem `Checking 3 accounts…`. Gdy odpowiedzą wszystkie, ccam uruchamia dla każdego wiersza `claude mcp login <server> --no-browser` jako jego konto, najwyżej sześć naraz; pozostałe wiersze pokazują `queued`, dopóki nie zwolni się miejsce.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 MCP servers each account still has to sign in to; open the links to sign in.

 ❯  personal  linear                                                          ✓ signed in
    personal  plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 3:41
    side      linear                ✗ the login ended without storing a token
    work      claude.ai Gmail       https://claude.ai/api/organizations/x/m…  open link
              sign in to claude.ai as me@work.example first
    work      plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 4:11

 enter open link · o open all · p paste redirect URL · x skip · r check again
```

Każdy link jest hiperłączem terminala, które większość terminali otwiera przez Ctrl+kliknięcie lub Cmd+kliknięcie. `Enter` otwiera zaznaczony link w przeglądarce, a `o` najpierw pyta, a potem otwiera wszystkie oczekujące linki; ccam nigdy sam nie otwiera karty przeglądarki. Claude Code czeka na przeglądarkę pięć minut, a stan odlicza ten czas. Gdy czas minie, ccam uruchamia logowanie od nowa i wiersz dostaje nowy link – i tak przez cały czas, gdy panel jest otwarty.

Po zatwierdzeniu w przeglądarce wiersz zmienia się na `✓ signed in`. ccam rozpoznaje to po tokenie zapisanym przez konto, a nie po tym, jak zakończyło się logowanie. Logowanie najpierw unieważnia istniejący token serwera, dlatego ccam uruchamia je tylko dla serwera, do którego konto nie ma tokena, i sprawdza to ponownie tuż przed każdym uruchomieniem; jeśli nie może odczytać logowań konta, wiersz kończy się błędem. Serwer, do którego konto ma już token, zanim ccam uruchomi dla niego jakiekolwiek logowanie, na przykład gdy adres serwera zmienił się od zapisania tokena, nie dostaje linku: jego wiersz pokazuje `has a token already; sign in again with /mcp in Claude Code`.

Wiersz z błędem pokazuje `✗` i jedną linijkę z przyczyną. Tak samo kończą wiersz trzy przekroczenia limitu czasu z rzędu, jeśli każde nastąpiło wcześniej niż dwie i pół minuty po starcie. `x` pomija logowanie do następnego sprawdzenia, a `r` ponownie sprawdza wszystkie konta i znów uruchamia wiersze z błędem oraz pominięte.

Konektor claude.ai należy do konta Claude, więc konta będące tym samym kontem Claude mają jeden wspólny wiersz konektora. Jego link loguje na to konto claude.ai, na które przeglądarka jest w danej chwili zalogowana, dlatego wiersz podaje, którego użyć (`sign in to claude.ai as me@work.example first`), a `o` pomija linki konektorów: każdy otwórz klawiszem `Enter`. ccam nie widzi, kiedy logowanie do konektora się kończy. Stan zmienia się z `open link` na `opened`, gdy `Enter` otworzy link; następne sprawdzenie nie pokazuje już konektora, do którego się zalogowano, a konektor działa od następnego startu Claude Code.

Na maszynie, z którą łączysz się przez SSH, przeglądarka działa na innym komputerze. Po zatwierdzeniu przechodzi na adres `http://localhost:…/callback?code=…&state=…`, który się nie wczytuje, a karta pokazuje `On a remote machine, press p and paste the address from the browser after approving.` `p` przyjmuje ten adres i przekazuje go oczekującemu logowaniu. Najpierw ccam sprawdza, czy adres należy do bieżącego linku zaznaczonego wiersza, a adres z innego wiersza lub z wygasłego linku odrzuca komunikatem `this redirect URL belongs to another sign-in or an expired link`. Konektor nie ma adresu do wklejenia.

Logowania trwają, gdy przeglądasz inne karty. Zatrzymują się, gdy panel się zamyka, także wtedy, gdy oddaje terminal, żeby dodać konto lub się zalogować. Konto, którego nie udało się sprawdzić, dostaje linijkę pod listą, na przykład `could not check: claude mcp list did not finish within 1m0s`. Gdy żadne logowanie nie jest potrzebne, karta pokazuje `Every account is signed in to every MCP server it loads.`

## Karta Settings

Karta Settings zawiera wybory, które dotyczą wszystkich kont, a nie jednego. `↑`/`↓` przechodzą między jej sześcioma wierszami, a `Enter` zmienia wiersz pod kursorem. Każda zmiana jest od razu zapisywana w `config.toml`, a pasek stanu mówi, co się zmieniło.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 How ccam chooses accounts and what it does at a usage limit.

 Priority
 ❯ [✔] Use priorities        lowest priority number first (p on Accounts)

 Choose accounts by
   (●) Most room now         the least 5-hour use, then weekly
   ( ) Weekly reset soonest  waste no weekly quota
   ( ) 5-hour reset soonest  waste no 5-hour quota
   ( ) Even weekly use       the most weekly quota left per day

 At a usage limit
   [ ] auto_switch           move a session to another account with room

 enter to change · ↑/↓ to move · ? for shortcuts
```

- `Use priorities` włącza lub wyłącza `use_priority`. Numer konta ustawiasz klawiszem `p` na karcie Accounts, a numery liczą się tylko wtedy, gdy ten wiersz jest włączony ([Priorytet](/docs/account-selection#priority)). Pasek stanu mówi `priority is on: the lowest number with room goes first` albo `priority is off: accounts are chosen by usage alone`.
- Cztery wiersze pod `Choose accounts by` to [strategie](/docs/account-selection#choosing-by-usage), a oznaczona jest ta, która obowiązuje. `Enter` na innym wierszu wybiera ją i zapisuje jako `auto_strategy`: `Most room now` to `headroom`, `Weekly reset soonest` to `expiring-weekly`, `5-hour reset soonest` to `expiring`, a `Even weekly use` to `balance`. Ponieważ `headroom` jest wartością domyślną, wybór `Most room now` usuwa `auto_strategy` z pliku. Pasek stanu mówi na przykład `accounts are now chosen by weekly reset soonest (expiring-weekly)`. `Enter` na oznaczonym wierszu niczego nie zapisuje. Gdy `config.toml` zawiera `auto_strategy`, którego ccam nie zna, żaden wiersz nie jest oznaczony, a wybór dowolnego wiersza go zastępuje.
- `auto_switch` włącza lub wyłącza ustawienie o tej samej nazwie (Linux i macOS). `Enter` wyłącza je od razu. Włączenie najpierw pyta o potwierdzenie, bo ccam przenosi wtedy sesje między kontami, a to, czy jest to zgodne z warunkami Anthropic, decydujesz ty ([szczegóły](/features/auto-switch#anthropic-s-terms)). Ustawienie obowiązuje w sesjach uruchomionych od tej chwili. Windows je ignoruje: wiersz jest przyciemniony i pokazuje `ignored on Windows`, a `Enter` mówi o tym i niczego nie zapisuje.

## Zmiana grup

Na karcie Groups `Enter` otwiera edytor: po lewej są elementy, po prawej konta, `Tab` przełącza między nimi, a `Space` zaznacza i odznacza. Element, który któreś z kont dostaje już z innej grupy, jest wyszarzony, a obok widać powód; tak samo wygląda konto, które dostałoby jakiś element dwa razy. Każdy element może pochodzić tylko z jednej grupy. `Enter` pokazuje plan:

```console
 ──────────────────────────────────────────────────────────────────────────────
  Groups of side

  ● side  +history (group team)
    ⎿  link     projects, history.jsonl: profiles/side → groups/team

  Do you want to apply this plan?
  ❯ 1. Yes
    2. No
```

Jeśli plik różni się od kopii w grupie, ccam najpierw pyta, co zrobić (zachować wersję grupy, użyć swojej albo scalić). Potem zmiana wykonuje się w tle tym samym kodem co [`ccam group`](/features/share): ccam najpierw zapisuje konfigurację, potem po kolei przenosi dane każdego konta, a oryginały odkłada do `.ccam-backup/`. Konto, które przestaje współdzielić MCP, zachowuje serwery grupy w swoim `.claude.json`.

ccam odrzuca zmianę, która przeniosłaby dane działającego konta, i podaje nazwę tego konta, nawet jeśli konto wystartowało dopiero po otwarciu planu. Odrzuca też plan, który się zdezaktualizował, bo w międzyczasie inny proces ccam zmienił grupy: `the groups changed while this plan waited; nothing was moved, make the change again`. Dopóki inny proces ccam zmienia grupy, każda nowa zmiana, zmiana nazwy czy usunięcie kończy się komunikatem `another ccam process is changing the groups right now`. Po zmianie, która zatrzymała się w połowie, te operacje czekają, aż `F` na karcie Health (albo `ccam doctor --fix`) ją dokończy.

## Dodawanie konta

`a` otwiera ten sam kreator, którego `ccam add` używa w terminalu:

1. Nazwa konta.
2. Sposób logowania: subskrypcja Claude od razu (w przeglądarce), [klucz API](/features/api) albo subskrypcja Claude później.
3. Dla klucza API: skąd ccam pobiera klucz przy każdym uruchomieniu (`env:NAME` lub `command:COMMAND`), endpoint, sposób wysyłania klucza i model.
4. Grupy, do których konto dołączy, z zaznaczoną grupą `default` (a jeśli nie ma jeszcze żadnej grupy: co będzie współdzielić grupa `default`).
5. Polecenie skrótu, jeśli chcesz je mieć.
6. Podsumowanie do zatwierdzenia.

`Esc` cofa o jeden krok, a na pierwszym kroku zamyka kreator.

## Usuwanie konta

`x` pyta, zanim cokolwiek się stanie (domyślnie zaznaczone jest No), i wyjaśnia, co zrobi usunięcie: `It is logged out first (its login is revoked), then its folder goes to ccam's trash; the groups' shared files stay.` Konto z kluczem API nie ma loginu do unieważnienia, a konto, którego login ma też inne konto, nie zostaje wylogowane. Zaimportowane konto zachowuje swój folder: `It was imported, so its folder /home/me/.claude stays where it is: it leaves its groups first and keeps a copy of what they share, then ccam forgets it.`

## Kolory

Kolory odpowiadają rolom z terminalowego interfejsu Claude Code, więc ccam dobrze do niego pasuje; nazwy grup dostają kolor wyliczony z nazwy. ccam pyta terminal o kolor tła i na tej podstawie wybiera jasny lub ciemny motyw. Motyw możesz też ustawić ręcznie na początku `config.toml`, przed pierwszym `[[group]]`, `[[profile]]` lub `[[folder]]`:

```toml
theme = 'dark'   # auto (default), dark, light, dark-daltonized, light-daltonized, dark-ansi, light-ansi
```

Motywy `-daltonized` są przeznaczone dla osób z daltonizmem czerwono-zielonym, a motywy `-ansi` korzystają z 16 kolorów samego terminala. `NO_COLOR` wyłącza kolory.

## Kopiowanie tego, co przybyło w ~/.claude

Niektóre narzędzia instalują swoje skille, pluginy, hooki lub serwery MCP w `~/.claude` i `~/.claude.json`. Zwykłe `claude` je czyta, ale konta ccam nie. Przy każdym otwarciu panelu ccam porównuje w tle te pliki z tym, co widział poprzednio. Gdy do kont trafiłoby coś nowego, pyta o to jednokrotnie, gdy nie jest otwarte żadne inne okno dialogowe:

```console
 ──────────────────────────────────────────────────────────────────────────────
  ~/.claude changed

  Since ccam last looked, ~/.claude gained:
    skills/        new: find-skills, review
    settings.json  adds hooks.SessionStart
    MCP servers    new: linear
  Copy them into every account (personal, work, side)?

  ❯ 1. Copy into every account
    2. No, skip these changes
```

- `1` kopiuje te zmiany. Każdy element trafia do grupy, która go współdzieli, więc wszyscy jej członkowie dostają go raz, oraz do folderu każdego konta, które nie dostaje tego elementu z żadnej grupy. Pasek stanu mówi, które konta go dostały.
- `2` zapisuje, co `~/.claude` zawiera teraz, i niczego nie kopiuje: `skipped; ccam asks again when ~/.claude changes`.
- `Esc` zamyka okno i niczego nie zapisuje, więc następny panel zapyta ponownie.

Za pierwszym razem ccam nie ma jeszcze zapisu, więc okno nosi tytuł `Copy from ~/.claude` i wymienia to, co jest w `~/.claude`, a czego brakuje kontom. Jeśli nic by się nie zmieniło, panel o nic nie pyta.

Co jest kopiowane: `settings.json`, `keybindings.json`, `CLAUDE.md`, foldery `agents`, `commands`, `skills`, `plugins`, `output-styles` i `rules` oraz serwery MCP użytkownika z `~/.claude.json`, czyli elementy, które może współdzielić [grupa](/features/share), bez historii rozmów. ccam nie usuwa tego, co usunięto z `~/.claude`, i pomija `hooks/`, `skills/synced/` oraz tokeny logowania.

- Plik, który zmieniło konto, zostaje bez zmian. ccam zastępuje plik tylko wtedy, gdy kopia konta jest jeszcze tą, którą ccam widział ostatnio w `~/.claude`; w przeciwnym razie pasek stanu kończy się komunikatem `1 file differs in the accounts and stays as it is`. Pliki `settings.json` i `keybindings.json` są natomiast scalane: nowe klucze są dodawane, a wartości konta mają pierwszeństwo. Ścieżki w rejestrach pluginów wskazują na folder grupy lub konta.
- Marketplace pluginów (`plugins/marketplaces/<name>`) to jedno repozytorium, więc ccam aktualizuje go w całości albo wcale: tylko gdy konto nadal ma go w całości w takim stanie, w jakim ccam ostatnio widział go w `~/.claude`. Jeśli konto zmieniło którykolwiek z jego plików, cały marketplace zostaje taki, jaki jest na koncie; jeśli konto nie ma marketplace'u, który ccam widział wcześniej, nic z niego nie jest kopiowane. Nowy w `~/.claude` marketplace trafia na każde konto.
- Plik, który jest zastępowany lub scalany, trafia najpierw do `.ccam-backup/<time>/` w folderze tej grupy lub tego konta.
- Plik `.claude.json` działającego konta nie jest zapisywany, gdy Claude Code może go zapisywać jednocześnie: serwery MCP czekają, pasek stanu mówi `MCP servers wait until no session runs in side`, a następny panel po zakończeniu sesji zapyta ponownie.
- `~/.claude` i `~/.claude.json` są tylko odczytywane. Swój zapis ccam trzyma w `~/.local/state/ccam/claude-home.json`.

## Bezpieczeństwo i przypadki brzegowe

- Panel wywołuje te same funkcje co polecenia, więc obowiązują w nim wszystkie ich zasady: plan przed przeniesieniem danych, odmowa dla działających kont, kopie zapasowe i tokeny logowania, które nigdy nie opuszczają konta.
- Panel nie ma próbnego uruchomienia: `ccam --dry-run` bez nazwy wypisuje, jak uruchomiłoby się konto tego folderu, a `o` na koncie proponuje próbne uruchomienie tego jednego startu.
- Zanim wystartuje Claude Code albo otworzy się logowanie, panel przywraca terminal do zwykłego stanu.
- Gdy okno dialogowe nie mieści się na ekranie, najpierw znikają wiersze karty; zbyt długie wiersze panel obcina znakiem `…`, zamiast je zawijać. Na niskim ekranie w następnej kolejności znikają puste wiersze i opis karty, dzięki czemu wiersz z podpowiedziami klawiszy pozostaje widoczny. Poniżej 40 kolumn lub 8 wierszy panel pokazuje tylko `Too small: ccam needs 40x8 (now 36x7)`.
- Po naciśnięciu `Ctrl+C` w trakcie zmiany, usuwania, aktualizacji lub naprawy panel czeka, aż operacja się zakończy; wiersz stanu pokazuje wtedy `ccam quits when it is done.`
- Po aktualizacji ccam klawiszem `U` propozycja aktualizacji nie pojawia się ponownie, gdy panel wraca z dodawania konta lub logowania.

## Powiązane

- [Współdzielenie między kontami](/features/share)
- [Przełączanie kont](/features/launch)
- [Dodawanie kont](/features/accounts)
- [Użycie wszystkich kont](/features/usage)
