---
title: "Współdzielenie między kontami"
description: "Grupy ccam współdzielą serwery MCP, settings.json, CLAUDE.md, rozszerzenia i historię rozmów między kontami Claude Code, a każdy login pozostaje osobny."
updated: 2026-11-29
order: 7
translation: machine
sourceHash: "737df85c56b7"
---

Każde konto ma własny login. Całą resztę można współdzielić przez **grupy**. Grupa określa, jakie elementy współdzieli i które konta do niej należą, a ccam tworzy dla plików tych kont linki do jednego folderu, `~/.local/share/ccam/groups/<group>/`, więc zmiana wprowadzona na jednym koncie pojawia się na wszystkich.

## Co można współdzielić

| Element | Co jest współdzielone |
| --- | --- |
| `mcp` | serwery MCP: `mcp.json` grupy, przekazywany do Claude Code przy starcie ([Współdzielone serwery MCP](/features/mcp)) |
| `settings` | `settings.json`: uprawnienia, hooki, model, pasek stanu |
| `memory` | globalny `CLAUDE.md` |
| `extensions` | `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/`, `rules/` |
| `history` | historia rozmów: `projects/` i `history.jsonl`, żeby inne konto mogło kontynuować rozmowę |

Pierwsze konto tworzy grupę `default`, która współdzieli wszystko oprócz historii rozmów, a kolejne konta do niej dołączają, chyba że zdecydujesz inaczej. Jeśli żadna z grup konta nie współdzieli danego elementu, element zostaje we własnym folderze konta.

Pliki logowania `.credentials.json` i `.claude.json` nigdy nie są współdzielone. ccam tworzy linki tylko dla ścieżek ze stałej listy, a tych dwóch na niej nie ma.

## Grupy

Najczęstsza zmiana to dodanie historii do grupy, żeby rozmowy z jednego konta dało się kontynuować na innym:

```sh
ccam group set default --add history
```

Od tej chwili wszystkie konta w `default` współdzielą jedną historię rozmów. Konto może należeć do kilku grup, ale każdy element pochodzi tylko z jednej grupy. Żeby współdzielić historię między `work` i `side`, ale nie z pozostałymi kontami, nie dodawaj historii do `default` i utwórz dla tych dwóch kont osobną grupę. W `config.toml` taka konfiguracja wygląda tak:

```toml
[[group]]
name = 'default'
items = ['mcp', 'settings', 'memory', 'extensions']
members = ['personal', 'work', 'side']

[[group]]
name = 'team'
items = ['history']
members = ['work', 'side']
```

`ccam share work` pokazuje, co konto współdzieli i przez którą grupę. Te same zmiany wprowadzisz na karcie **Groups** [panelu](/features/dashboard): naciśnij `s` na koncie, żeby wybrać jego grupy.

## Użycie

Konta wskazujesz nazwą lub numerem, a elementy podajesz jako listę rozdzieloną przecinkami, złożoną z `mcp`, `settings`, `memory`, `extensions` i `history`. Przy dodawaniu konta jego grupy wybierasz przez `ccam add --group <group>` (opcję można powtarzać) albo `--no-group` ([Dodawanie kont](/features/accounts)).

### Przeglądanie grup

```sh
ccam group
ccam group show default
ccam share work
```

`ccam group` (lub `ccam group list`) wyświetla grupy, a przy każdej to, co współdzieli, i jej konta. `ccam group show default` pokazuje dodatkowo folder grupy i jej serwery MCP. `ccam share work` pokazuje to z drugiej strony: co współdzieli jedno konto i przez którą grupę.

```console
$ ccam group
Group    Shares                          Accounts
default  mcp settings memory extensions  personal, work, side
team     history                         work, side

$ ccam share work
Sharing for work
  mcp         MCP servers                        group default
  settings    settings.json                      group default
  memory      global CLAUDE.md                   group default
  extensions  agents, commands, skills, plugins  group default
  history     conversation history               group team
Groups: default, team. Change them with `ccam group`.
```

### Tworzenie grupy

```sh
ccam group add team --items history --members work,side
```

`ccam group add` tworzy grupę, która współdzieli elementy podane w `--items` między kontami podanymi w `--members`. `--members` można pominąć i dodać konta później przez `ccam group join`. Kopie tych elementów z kont trafiają do folderu grupy: pierwsza kopia go wypełnia, a pozostałe są do niego scalane, przy czym każdy różniący się plik zostaje w kopii zapasowej konta ([Gdy konto zaczyna współdzielić](#when-an-account-starts-sharing)). `--from <account>` wybiera, czyja kopia trafia do grupy jako pierwsza; bez tej opcji pierwsze jest konto domyślne, a po nim pozostałe według numerów.

### Zmiana tego, co grupa współdzieli

```sh
ccam group set default --add history
ccam group set default --remove history --fresh
ccam group set team --items history,memory --from work
```

Po `--add` każde konto w grupie zaczyna współdzielić podane elementy, a po `--remove` przestaje; obie opcje można podać razem. `--items` ustawia zamiast tego całą listę i nie można jej z nimi łączyć. Konto, które przestaje współdzielić element, zachowuje kopię zawartości grupy, a z `--fresh` zaczyna bez niej (zaimportowany folder i tak ją zachowuje). `--from` działa tak samo jak w `ccam group add`.

### Dodawanie i wyjmowanie kont

```sh
ccam group join team personal
ccam group join team personal --replace
ccam group leave team side
```

`ccam group join team personal` dodaje `personal` do `team`, więc to konto zaczyna współdzielić elementy grupy. Konto, które dostaje już któryś z tych elementów z innej grupy, ccam odrzuca; `--replace` najpierw wyjmuje je z tamtej grupy. `ccam group leave team side` wyjmuje `side` z grupy: konto zachowuje kopię elementów grupy, łącznie z serwerami MCP, a z `--fresh` zaczyna bez nich ([Gdy konto przestaje współdzielić](#when-an-account-stops-sharing)). Oba polecenia przyjmują kilka kont naraz.

### Zmiana nazwy i usuwanie grupy

```sh
ccam group rename team pair
ccam group remove pair --leave
```

`ccam group rename team pair` zmienia nazwę grupy tylko w konfiguracji, więc nic się nie przenosi. `ccam group remove pair --leave` wyjmuje konta z grupy, każde z kopią jej elementów, a potem usuwa grupę. Bez `--leave` grupy, która ma jeszcze konta, nie da się usunąć ([szczegóły](#renaming-removing-and-the-old-format)).

### Plany, pytania i próbne uruchomienia

```sh
ccam --dry-run group set default --add history
```

Każde polecenie, które przenosi dane, wypisuje plan, pyta o każdy plik różniący się od kopii grupy, a zanim cokolwiek zmieni, zadaje pytanie `Proceed? [y/N]`:

```console
$ ccam group set default --add history
Plan (paths in /home/me/.local/share/ccam):
personal: +history (group default)
  move     projects, history.jsonl: profiles/personal → groups/default (first content of the group)
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/personal → groups/default
work: +history (group default)
  merge    new files in projects: profiles/work → groups/default
  conflict profiles/work/history.jsonl ↔ groups/default/history.jsonl: merge by line
  back up  projects, history.jsonl: profiles/work → profiles/work/.ccam-backup/20261023-213057
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/work → groups/default
  Note: projects: 1 file differs from the group's copy (-home-me-code-app/s1.jsonl); the group's is kept, the account's stays in profiles/work/.ccam-backup/20261023-213057/projects
Proceed? [y/N]
```

`--dry-run` wypisuje plan i niczego nie zmienia; `ccam group rename`, które niczego nie przenosi, tej opcji nie przyjmuje. `--prefer group|mine|merge` rozstrzyga wszystkie konflikty tak samo, bez pytania. `-y` lub `--yes` wykonuje zmianę bez pytania, a konflikty rozstrzyga wtedy `--prefer` albo domyślny wybór dla każdego pliku ([konflikty](#how-it-works)).

## Gdy konto zaczyna współdzielić

Gdy konto zaczyna współdzielić element (dołącza do grupy albo jego grupa dodaje ten element), ccam:

1. wypisuje plan wszystkich plików, które przeniesie, skopiuje lub zlinkuje dla każdego konta, i pyta, zanim zacznie;
2. przenosi pliki konta do folderu grupy, jeśli grupa jest jeszcze pusta, albo dodaje pliki, których grupa jeszcze nie ma;
3. gdy ten sam plik się różni, pyta, czy zachować wersję grupy, użyć twojej, czy scalić JSON;
4. zachowuje twój oryginał w `.ccam-backup/<time>/` w folderze konta;
5. zastępuje oryginał linkiem do grupy.

Nazwy plików rozmów pochodzą od identyfikatora sesji, więc historie z kilku kont łączą się bez konfliktów.

ccam nie zmienia konta, gdy Claude Code działa jako to konto, bez względu na sposób uruchomienia (także w sesjach w tle), bo sesja cały czas zapisuje do przenoszonych plików. Najpierw ją zakończ. ccam sprawdza to ponownie tuż przed zapisem, więc wychwytuje też sesję, która wystartowała, gdy ccam czekał na twoją odpowiedź.

## Gdy konto przestaje współdzielić

```sh
ccam group leave team work
ccam group set default --remove history
```

`ccam group leave team work` wyjmuje jedno konto z grupy, a `ccam group set default --remove history` sprawia, że cała grupa przestaje współdzielić element. W obu przypadkach link znika, a konto dostaje własną kopię bieżącej zawartości grupy; serwery MCP grupy trafiają do `.claude.json` konta, obok serwerów, które konto już ma. Dodaj `--fresh`, żeby zamiast tego zacząć od zera; plan wymienia wtedy serwery MCP, które przestaną się ładować. Zaimportowany folder, taki jak `~/.claude`, zawsze zachowuje kopię. Grupa zachowuje swoją zawartość dla pozostałych kont.

## Kopiowanie istniejącej konfiguracji

Jeśli Claude Code działał u ciebie już przed ccam, ustawienia są w `~/.claude`, a serwery MCP w `~/.claude.json`. `ccam migrate` kopiuje je do grupy, więc dostaje je każde konto, które współdzieli te elementy:

```sh
ccam migrate
```

ccam pokazuje, co skopiuje, i najpierw pyta. `~/.claude` tylko odczytuje, nigdy nie kopiuje loginu, a historię rozmów kopiuje tylko z `--history`. Listę wyboru, opcje i logowania MCP opisuje strona [Kopiowanie istniejącej konfiguracji](/features/migrate).

## Serwery MCP

Claude Code przechowuje serwery MCP w `.claude.json` razem z loginem, więc tego pliku nie można współdzielić. Dlatego ccam trzyma serwery grupy w jej pliku `mcp.json` i uruchamia Claude Code z `--mcp-config=<group>/mcp.json`:

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp list
```

Serwer dodany w trakcie sesji przez `claude mcp add` zostaje na tym koncie. Przy następnym uruchomieniu konta ccam podaje nazwę serwera i polecenie, które przeniesie go do grupy (`ccam mcp import work gh`). Serwery logujące się przez OAuth trzymają logowanie w loginie każdego konta, więc zaloguj się do nich raz na każdym koncie przez `/mcp`. Polecenia, strategię `sync` i Remote Control opisuje strona [Współdzielone serwery MCP](/features/mcp).

## Dwa konta w tym samym folderze

Konta, które współdzielą historię rozmów, zapisują do tych samych plików. Jeśli uruchomisz drugą sesję Claude Code w folderze, w którym działa już inne konto z tej samej grupy, ccam ostrzeże cię i zapyta, czy kontynuować.

## Jak to działa

Pliki, których to dotyczy:

- `~/.config/ccam/config.toml`: wpisy `[[group]]` z polami `name`, `items`, `members` oraz `dir`, gdy nazwa folderu jest inna.
- `~/.local/share/ccam/profiles/<name>/`: `CLAUDE_CONFIG_DIR` konta.
- `~/.local/share/ccam/groups/<folder>/`: współdzielone kopie.

Przy odczycie `config.toml` ccam zamienia grupy każdego konta na jeden folder dla każdego elementu. Przy pięciu kontach zajmuje to około 25 µs, więc uruchomienie nadal czyta tylko `config.toml`. Konfiguracja, w której konto dostawałoby element z dwóch grup, jest błędem i dopóki jej nie poprawisz, nic się nie uruchomi.

Każda zmiana działa na kopii konfiguracji:

1. Polecenie zmienia kopię i przy tym sprawdza zasady.
2. ccam porównuje stary i nowy stan i dla każdego konta, którego elementy się zmieniają, buduje plan. Plany powstają jeden po drugim i każdy widzi, co poprzednie umieszczą w folderach grup, więc swoją kopię wnosi tylko pierwsze konto. Pierwsza kopia grupy pochodzi, w tej kolejności: z folderu grupy (jeśli już ją ma), z konta `--from`, z konta domyślnego, a potem z pozostałych kont według numerów.
3. ccam odmawia, jeśli któreś z tych kont działa, bez względu na to, jak uruchomiono Claude Code (``work is running; quit Claude Code there first, then change the groups (`ccam agents` lists the sessions)``), a w systemie Windows bez Trybu dewelopera także wtedy, gdy plik wymagałby linku.
4. ccam rozstrzyga konflikty (pytając albo według `--prefer`), wypisuje plan i prosi o potwierdzenie.
5. Tuż przed zapisem ccam sprawdza wszystko ponownie. Jeśli jakieś konto wystartowało, gdy ccam czekał na twoje odpowiedzi, zmiana się zatrzymuje. Zatrzymuje się też, jeśli w międzyczasie inny proces ccam zmienił te same grupy (`the groups changed while this plan waited; nothing was moved, make the change again`). ccam zapisuje nową konfigurację, zanim cokolwiek przeniesie, i notuje zmianę w `~/.local/state/ccam/group-change.json`. Jeśli któryś krok zatrzyma się w połowie, notatka zostaje: `ccam doctor --fix` kończy zmianę w jej kolejności, z twoimi odpowiedziami, łącznie z krokami MCP, a do tego czasu nie da się rozpocząć żadnej innej zmiany grup (``the last group change stopped halfway; finish it with `ccam doctor --fix` first``).
6. Najpierw wykonują się kroki MCP. Gdy konta wyjmują z grupy rozszerzenia, ccam przestawia listy pluginów grupy na folder grupy wszędzie tam, gdzie ich ścieżki prowadzą przez folder konta (`group plugin lists:` w planie). Potem plany wykonują się po kolei. Każdy krok przenosi dane do grupy albo do folderu kopii zapasowej; tylko pliki identyczne z kopią grupy ccam usuwa, zamiast przenosić je do kopii zapasowej.

ccam ma listę dozwolonych ścieżek, które obejmuje każdy element. Nic spoza tej listy nie może trafić do grupy. ccam wymienia też `.credentials.json` i `.claude.json` jako pliki, których nigdy się nie współdzieli, i zatrzymuje się z błędem wewnętrznym, jeśli któryś z nich kiedykolwiek pojawi się na liście. Element `mcp` nie ma ścieżek: lista serwerów jest w `.claude.json`, więc [współdzielenie MCP](/features/mcp) działa przez `mcp.json` grupy.

Oto, co dzieje się z jednym folderem, `projects/`, gdy `side` zaczyna współdzielić historię, a grupa ma już zawartość:

<!-- motion:share-on -->

Jeśli grupa nie ma jeszcze niczego pod tą ścieżką, konto współdzieli ją jako pierwsze i jego folder trafia tam w całości. W przeciwnym razie ccam przenosi do grupy każdy plik, którego grupa nie ma, a pliki istniejące po obu stronach zostają w folderze konta, więc zachowana zostaje wersja grupy. ccam usuwa pliki identyczne z plikami grupy, a plan wymienia te, które się różnią (`Note: projects: 1 file differs from the group's copy (…); the group's is kept, the account's stays in …`).

Następnie folder konta trafia do `.ccam-backup/<time>/` w folderze konta, a na jego miejscu pojawia się link. Jeśli wpis grupy sam jest linkiem do wpisu dołączającego konta, zawartość konta trafia do grupy w miejsce tego linku. Nazwy plików rozmów pochodzą od identyfikatora sesji, więc historie z kilku kont łączą się bez kolizji. Rejestry w `plugins/` przechowują ścieżki bezwzględne prowadzące przez folder konta; ccam przestawia je na folder grupy i scala wpisy konta z rejestrem, który grupa już ma.

Opuszczenie grupy przebiega odwrotnie:

<!-- motion:share-off -->

ccam najpierw kopiuje bieżącą zawartość grupy do `.ccam-backup/incomplete-<name>` w folderze konta i zastępuje link dopiero wtedy, gdy kopia jest kompletna. Jeśli kopiowanie się przerwie, link zostaje na miejscu, a `ccam doctor --fix` kopiuje ponownie (plan takiego dokończenia pokazuje `restore <entry>: … (copied back from the group before a stop)`). Grupa zachowuje swoją zawartość dla pozostałych kont.

- ccam usuwa link tylko wtedy, gdy nadal wskazuje do folderu grup tak samo jak w chwili tworzenia planu. Ścieżka, która od tego czasu się zmieniła, na przykład zwykły plik w miejscu linku, zostaje bez zmian, a zmiana się zatrzymuje.
- Z `--fresh` ccam pomija kopiowanie.
- Konto, które przenosi element do grupy z jeszcze pustym folderem, wnosi kopię tego, co widziało, więc zachowuje swoje pliki. ccam przygotowuje tę kopię w `<group>/.ccam-incomplete-<name>`, dopóki nie będzie kompletna.
- Konto, które przestaje współdzielić MCP, zachowuje serwery grupy: trafiają do `.claude.json` konta (z kopią zapasową), chyba że konto ma już serwer o tej samej nazwie, który wtedy zostaje bez zmian. Z `--fresh` plan wymienia zamiast tego serwery, które przestaną się ładować. Ponowne dołączenie usuwa kopie, których nikt nie zmienił.
- Opuszczenie `extensions` przestawia też listy pluginów grupy na folder grupy tam, gdzie ich ścieżki prowadziły przez folder opuszczającego konta; dla pozostałych kont przepisane ścieżki prowadzą do tych samych pluginów.

Pojedynczy plik, który istnieje po obu stronach z różną zawartością, to konflikt:

<!-- motion:share-conflict -->

O pojedynczych plikach, takich jak `settings.json`, decydujesz ty; wewnątrz folderów zostaje kopia grupy, a plan wymienia pliki, które się różnią. Dostępne wybory zależą od pliku, a pierwszy z nich jest domyślny:

| Plik | Wybory |
| --- | --- |
| `history.jsonl` | `merge by line`, `keep group`, `use mine` |
| Inne pliki `.json` | `keep group`, `use mine`, `merge JSON` |
| Wszystkie pozostałe | `keep group`, `use mine` |

`merge JSON` scala obiekty rekurencyjnie, łączy tablice bez duplikatów i zachowuje wartość grupy, gdy obie strony ustawiają ten sam klucz inaczej, więc pozostałe konta nie widzą żadnej zmiany. Każdy wybór oprócz `keep group` najpierw zapisuje kopię grupy w `.ccam-backup/<time>/group/` konta. Twój własny plik zawsze trafia do kopii zapasowej.

Przy każdym uruchomieniu ccam porównuje każdą ścieżkę z listy z grupami konta, używając tylko `lstat` i `readlink`. Brakujący link tworzy od razu. Gdy zamiast linku jest zwykły plik, gdy link prowadzi w złe miejsce albo gdy jest nieaktualny, ccam zatrzymuje uruchomienie i odsyła do `ccam doctor --fix`.

### Zmiana nazwy, usuwanie i stary format

- `ccam group rename` zmienia tylko konfigurację. Folder zachowuje swoją nazwę, a ccam zapisuje ją w grupie jako `dir`, więc nic się nie przenosi i nic nie może zginąć.
- `ccam group remove` nie usuwa grupy, która ma konta, chyba że dodasz `--leave`. Każde konto zachowuje wtedy kopię, a folder trafia do `~/.local/share/ccam/trash/`, o ile nie używa go inna grupa.
- Zanim pojawiły się grupy, `config.toml` przechowywał tabelę `[profile.share]` dla każdego konta. ccam odczytuje ten format jako grupy, niczego nie przenosząc. Przy pierwszym zapisie konfiguracji ccam używa nowego formatu, a stary plik zachowuje jako `config.toml.bak`. Elementy współdzielone przez te same konta stają się jedną grupą nazwaną od folderu; pozostałe dostają nazwy takie jak `default-history` i dalej używają tego samego folderu.

### W systemie Windows

Windows tworzy dowiązania symboliczne tylko w Trybie dewelopera (Ustawienia > System > Dla deweloperów) albo dla administratora. Bez tego uprawnienia współdzielony folder staje się punktem połączenia katalogu, który dla Claude Code działa tak samo. Współdzielony plik (`settings.json`, `CLAUDE.md`, `history.jsonl`) może być tylko dowiązaniem symbolicznym, więc ccam odrzuca zmianę grupy, która go wymaga, zanim cokolwiek przeniesie. Z tego samego powodu pierwsze `ccam add` tworzy tam grupę `default` tylko z `mcp` i `extensions` i o tym informuje, a ccam odrzuca `ccam add --group` z grupą, która współdzieli ustawienia, pamięć lub historię.

## Gdy coś się zepsuje

```sh
ccam doctor
ccam doctor --fix
```

Jeśli współdzielona ścieżka stała się zwykłym plikiem, na przykład po ręcznym przywróceniu kopii zapasowej, ccam zatrzymuje się przed uruchomieniem Claude Code i odsyła do `ccam doctor --fix`. Naprawa ponownie łączy tę ścieżkę z grupą: plik staje się kopią grupy, gdy grupa nie ma własnej; w przeciwnym razie grupa zachowuje swoją kopię, a twój plik trafia do kopii zapasowej, którą `--fix` wskazuje. Zmianę grup, która zatrzymała się w połowie, także kończy `ccam doctor --fix` ([Sprawdzanie i naprawa](/features/doctor)).

## Bezpieczeństwo i przypadki brzegowe

- **Działające konta.** ccam odrzuca zmianę, gdy Claude Code działa jako jedno z kont, których pliki przenosi, bo sesja cały czas zapisuje do tych plików, bez względu na to, czy uruchomił ją ccam (zwykłe `claude`, IDE, sesje w tle). ccam powtarza sprawdzenie tuż przed zapisem. Opuszczenie grupy i dołączenie do niej dotyczą tylko wskazanego konta; opuszczenie `extensions` przepisuje też ścieżki w listach pluginów grupy, ale dla pozostałych kont prowadzą one tam, gdzie wcześniej. `--dry-run` nadal wypisuje plan.
- **Kopie zapasowe.** Każdy plan dostaje własny folder `.ccam-backup/<time>/` w folderze konta. ccam nigdy ich nie usuwa.
- **Twoje własne linki.** Jeśli ścieżka jest już linkiem utworzonym przez ciebie, na przykład do repozytorium dotfiles, a grupa jest pusta, ccam kopiuje cel linku do grupy, a sam link przenosi do kopii zapasowej. Cel pozostaje nietknięty.
- **Zaimportowane foldery.** Zmiany obejmują bezpośrednio folder konta zarejestrowanego przez `ccam import` bez przenoszenia (na przykład `~/.claude`), więc zmianę widzi też zwykłe `claude`; plan o tym informuje. Gdy takie konto opuszcza grupę, zawsze zachowuje kopię, nawet z `--fresh`, i właśnie w ten sposób `ccam remove` wyjmuje je z jego grup, zanim usunie konto z konfiguracji. Dopóki konto jest w grupie, jego współdzielone pliki znajdują się w folderze grupy, więc usuń konto (albo opuść grupy), zanim usuniesz `~/.local/share/ccam`.
- **Dwa konta w jednym folderze.** Konta, które współdzielą historię, zapisują do tych samych plików. Gdy drugie z nich startuje w folderze, w którym jedno już działa, ccam ostrzega i pyta.
- **Ręczne zmiany.** Jeśli `members` zawiera nazwę, która nie jest kontem, ccam ją pomija, a `ccam doctor` ją zgłasza. Nazwy `local`, `on`, `off` i `none` nie mogą być nazwami grup.

## Powiązane

- [Współdzielone serwery MCP](/features/mcp)
- [Kopiowanie istniejącej konfiguracji](/features/migrate)
- [Panel](/features/dashboard)
- [Jak działa ccam](/docs/how-it-works)
- [Opis poleceń](/docs/commands)
