---
title: "Panel"
description: "ccam w terminalu otwiera pełnoekranowy panel z kontami, grupami, regułami folderów, rozszerzeniami i sprawdzeniami; każda zmiana najpierw pokazuje plan."
updated: 2026-11-29
order: 10
translation: machine
sourceHash: "6892c905c43c"
---

Polecenie `ccam` bez argumentów otwiera pełnoekranowy panel, o ile standardowe wejście i wyjście są podłączone do terminala; w przeciwnym razie wypisuje to samo co `ccam list`. Panel pokazuje użycie i grupy każdego konta, a przy tym robi to samo co polecenia: uruchamia konta, dodaje je i loguje, zmienia grupy, ustawia reguły folderów, wyświetla sesje w tle, sprawdza i naprawia. Uruchomienie konta albo podłączenie się do sesji w tle zamyka panel. Przy dodawaniu konta lub logowaniu panel na chwilę oddaje terminal, a potem do niego wraca.

```console
 ccam v0.14.0 · 3 accounts · 2 groups      ✔ default · ▸ this folder · • running

  Accounts   Agents   Groups   Folders   Extensions   Health    auto_switch off
 Your Claude accounts and their usage limits; enter launches the selected one.

    # Account       5-hour        Weekly        Fable         Last  Groups
   1. personal ✔  ↻  72% 1h 40m    41% 3d 6h     88% 3d 6h    -     default
 ❯ 2. work      ▸•   25% 4h 12m   100% 22m       10% 5d 2h    -     default team
   3. side          ✘ not logged in                           -     no group

 enter to launch · n for most room · r to refresh · a to add · ? for shortcuts
```

Wiersz pod nazwami kart jednym zdaniem wyjaśnia, do czego służy bieżąca karta. W szerszym terminalu karta Accounts pokazuje też adres e-mail każdego konta. Na każdej karcie koniec wiersza z kartami pokazuje, czy włączone jest [`auto_switch`](/features/auto-switch) (Linux i macOS; Windows je ignoruje). Gdy jest włączone, karta Health wymienia, czego mu jeszcze brakuje: Claude Code 2.1.214 lub nowszego oraz pluginu ccam włączonego na każdym koncie, które loguje się subskrypcją Claude.

Przy każdym otwarciu panel sprawdza w tle na GitHub, czy jest nowsze wydanie ccam. Pierwszy ekran nigdy na to nie czeka, a bez dostępu do sieci nic się nie pojawia. Gdy nowsze wydanie jest dostępne, poleca je wiersz pod tytułem:

```console
 ● ccam 0.10.2 is available (you have 0.10.1) · press U to update
```

`U` najpierw pyta o zgodę, a potem aktualizuje ccam tak samo jak [`ccam update`](/features/update): sprawdza sumy kontrolne SHA-256 wydania i podmienia ccam w jednym kroku. Otwarty panel to nadal stara wersja, więc zamknij go i uruchom `ccam` ponownie. Jeśli aktualizacji nie da się wykonać z panelu, na przykład gdy ccam zainstalowano z pakietu `.deb`, panel pokazuje tę samą wskazówkę co `ccam update` i nadal proponuje aktualizację.

Pierwszy ekran panel rysuje na podstawie samego `config.toml` w czasie znacznie krótszym niż 100 ms, a użycie uzupełnia, w miarę jak kolejne konta odpowiadają. Każdy limit ma osobną kolumnę: okno 5-godzinne, tygodniowe okno dla wszystkich modeli i osobne tygodniowe okno Fable; `-` oznacza, że konto nie ma takiego okna. Kolumna pokazuje procent użycia i czas do resetu okna (`1h 40m`, `3d 6h`), odliczany na bieżąco, dopóki panel jest otwarty. W terminalu o szerokości około 94 kolumn lub większej przed procentem pojawia się też pasek. Procent zmienia kolor na żółty przy 80% i na czerwony przy 100%. `↻` oznacza konto, które ma niewykorzystany reset limitu; może go użyć `/limit-reset` w Claude Code. ccam wie o nim tylko z tego, co Claude Code zapisał w folderze konta przy ostatnim uruchomieniu, o ile było to w ciągu ostatnich trzech dni. Konto bez tego znacznika może więc mieć taki reset, a panel nie potrafi powiedzieć, ile ich jest. Jeśli zapytanie o użycie się nie powiedzie, panel pokazuje przyciemnione wartości z pamięci podręcznej. Dla okna, które Claude Code zgłosił jako pełne, panel pokazuje 100% aż do resetu. Przy wygasłym tokenie dostępu widać blade `⚠ token expired` (Claude Code odnowi token przy następnym uruchomieniu, a `r` odnawia go od razu, jeśli konto nie działa, tak jak `ccam usage --refresh`). Z kolei `⚠ login expired` oznacza, że konto trzeba zalogować ponownie przez `ccam login`.

## Karty

| Karta | Co pokazuje | Klawisze |
| --- | --- | --- |
| Accounts | numer, nazwa, adres e-mail, użycie 5-godzinne, tygodniowe i Fable z czasem do każdego resetu, ostatnie użycie, grupy; `✔` konto domyślne, `▸` konto tego folderu, `•` działa (także Claude Code uruchomiony bez ccam: zwykłe `claude`, IDE, sesje w tle i ich demon), `↻` ma niewykorzystany reset limitu | poniżej |
| Agents | to, co wyświetla [`ccam agents`](/features/agents): sesje w tle i otwarte sesje wszystkich kont, z ich stanem, folderem i czasem startu (poniżej) | `enter` podłączenie (jak `ccam attach`), `x` zatrzymanie, `r` ponowne wczytanie |
| Groups | każda grupa, co współdzieli i jakie ma konta, a także konta spoza grup | `enter` edycja, `n` nowa grupa, `e` zmiana nazwy, `x` usunięcie |
| Folders | reguły [`ccam folder`](/features/folder) i reguła, która obowiązuje tutaj, także po wejściu do folderu przez dowiązanie symboliczne (nowe reguły ccam zapisuje z rozwiązanymi dowiązaniami) | `n` użycie konta w tym folderze, `enter` zmiana, `x` usunięcie |
| Extensions | to, co pokazuje [`ccam ext`](/features/ext): każde rozszerzenie raz, z grupami, z których pochodzi, `off:` z kontami, na których plugin nie jest włączony, własne serwery konta obowiązujące tylko w tym folderze, `This folder's project` oraz problemy, które nie dotyczą żadnego konta | `r` ponowne wczytanie |
| Health | wyniki [`ccam doctor`](/features/doctor), w osobnej ramce dla każdego konta (poniżej) | `f` naprawa zaznaczonej ramki, `F` naprawa wszystkiego (`doctor --fix`), `↑`/`↓` przejście między ramkami |

`←`/`→` lub `Tab` przełączają karty, a `?` wyświetla klawisze bieżącej karty. `r` odświeża użycie z pominięciem krótkotrwałej pamięci podręcznej, odnawia wygasłe tokeny dostępu i ponownie wczytuje karty Agents, Extensions i Health. `q` lub `Esc` zamyka panel. Przed zamknięciem panel czeka na odpowiedź na wysłane już odnowienie: serwer mógł wymienić token odświeżania, a ważny login jest tylko w tej odpowiedzi.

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
  Accounts   Agents   Groups   Folders   Extensions   Health    auto_switch off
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
