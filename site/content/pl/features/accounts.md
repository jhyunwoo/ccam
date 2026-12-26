---
title: "Dodawanie kont"
description: "Dodawaj konta Claude Code (ccam add), loguj się na zdalnej maszynie, rejestruj istniejące foldery (ccam import) oraz wyświetlaj, przemianowuj i usuwaj konta."
updated: 2026-12-26
order: 1
translation: machine
sourceHash: "710d1d1f0a06"
---

Każde konto ccam to osobny folder konfiguracji Claude Code z własnym loginem. `ccam add` tworzy konto i przeprowadza logowanie, a `ccam import` rejestruje folder, który już masz, na przykład `~/.claude`. Ta strona opisuje też wyświetlanie listy kont, zmianę ich nazw i usuwanie.

## Użycie

Gdy polecenie przyjmuje `<name|number>`, możesz podać nazwę konta albo jego numer slotu (kolumna `#` w `ccam list`). `ccam list` i `ccam completion` niczego nie zmieniają, więc przyjmują `--dry-run`. Polecenia, które zmieniają konta (`add`, `login`, `logout`, `use`, `rename`, `remove` i `import`), odrzucają tę opcję komunikatem `` --dry-run is not supported by `ccam add`; nothing was changed `` (z nazwą polecenia).

### Dodawanie konta

```sh
ccam add
```

`ccam add` uruchomione w terminalu bez opcji otwiera kreator. Kreator przechodzi przez te kroki:

1. nazwa konta, jeśli nie podasz jej w poleceniu;
2. sposób logowania: logowanie do Claude teraz, klucz API albo logowanie do Claude później;
3. grupy, do których konto dołączy, z zaznaczoną grupą `default` (jeśli nie ma jeszcze żadnych grup, kreator pokazuje, co będzie współdzielić grupa `default`);
4. `Create a shortcut command for work? [y/N]`;
5. podsumowanie do zatwierdzenia.

`Esc` cofa o jeden krok. Po zatwierdzeniu podsumowania ccam tworzy konto, a jeśli wybrano logowanie do Claude teraz, uruchamia `claude auth login`, które otwiera stronę logowania w przeglądarce.

```sh
ccam add work --shortcut ccwork
ccam add side --no-login --group default --group team
```

Z dowolną z opcji `--group`, `--no-group`, `--shortcut` lub `--no-login`, a także bez terminala (na przykład w potoku), ccam pomija kreator i wymaga podania nazwy. Poszczególne opcje działają tak:

- `--shortcut <command>`: zanim cokolwiek utworzy, ccam sprawdza nazwę polecenia według [zasad dla skrótów](/features/shortcuts), a samo polecenie tworzy w `~/.local/bin` w ostatnim kroku. Bez tej opcji skrót nie powstaje.
- `--group <group>`: konto dołącza do tej grupy zamiast do `default`. Powtórz opcję, żeby dołączyć do kilku grup. Brakującą grupę `default` ccam tworzy, ale każdą inną nieistniejącą jeszcze grupę odrzuca i odsyła do `ccam group add`.
- `--no-group`: konto nie dołącza do żadnej grupy i niczego nie współdzieli.
- `--no-login`: ccam tworzy konto bez logowania. Zaloguj się później przez `ccam login <name>`.
- `--api --key-from <source>`: konto używa klucza API zamiast loginu Claude ([Konta z kluczem API](/features/api)).

Nazwa konta ma od 1 do 32 znaków spośród `a-z`, `0-9`, `-` i `_` i zaczyna się literą lub cyfrą. Nie może składać się z samych cyfr, bo `ccam 2` oznacza slot 2. Nie może też być nazwą polecenia ccam (`add`, `list`, `ls`, `run`, `use`, `next`, `usage`, `u`, `share`, `mcp`, `login`, `logout`, `rename`, `remove`, `rm`, `import`, `migrate`, `doctor`, `shims`, `shortcut`, `completion`, `help`, `version`, `statusline`, `update`, `uninstall`, `folder`, `pick`, `ext`, `group`, `groups`, `hook`, `agent`, `agents`, `attach`, `ccusage`), dzięki czemu `ccam <name>` nigdy nie jest niejednoznaczne.

Pierwsze dodane konto staje się kontem domyślnym. Bez `--group` nowe konto dołącza do grupy `default`. Tworzy ją pierwsze konto, a grupa współdzieli serwery MCP, ustawienia, `CLAUDE.md` i rozszerzenia; zobacz [Współdzielenie między kontami](/features/share). W systemie Windows linki do plików da się tworzyć tylko w Trybie dewelopera. Bez niego pierwsze konto tworzy `default` tylko z `mcp` i `extensions` i informuje o tym (`Note: files can be linked on Windows only in Developer Mode (Settings > System > For developers), so group default shares only mcp, extensions. …`), a ccam odrzuca `--group` z grupą, która współdzieli ustawienia, pamięć lub historię.

### Logowanie na zdalnej maszynie

Przez SSH może zawieść ta część `claude auth login`, która dzieje się w przeglądarce. Claude Code odbiera wynik logowania przez serwer zwrotny (callback) na zdalnej maszynie (`http://localhost:<port>/callback`), ale przeglądarka, w której kończysz logowanie, działa na twoim komputerze. Tam ten adres prowadzi donikąd i przeglądarka pokazuje błąd, na przykład `ERR_CONNECTION_REFUSED`. Adres nadal zawiera jednorazowy kod, więc ccam może go dostarczyć:

<!-- motion:accounts-relay -->

ccam nie przekazuje terminala bezpośrednio do Claude Code. Podłącza standardowe wejście Claude Code do potoku i kopiuje do niego każdy wpisany wiersz, więc kod wklejony po monicie `Paste code here` nadal dociera do Claude Code. Gdy wiersz jest adresem zwrotnym, ccam przyjmuje go tylko wtedy, gdy hostem jest `localhost`, `127.0.0.1` lub `[::1]`, podano port, ścieżka to `/callback` i są obecne zarówno `code`, jak i `state`; `http://` można pominąć. ccam wysyła wtedy na serwerze żądanie pod ten adres, z 10-sekundowym limitem czasu i bez podążania za przekierowaniami, tak jak zrobiłaby to przeglądarka. Żądanie trafia do serwera zwrotnego, na którym czeka `claude auth login` (linia przerywana na diagramie). Claude Code odbiera kod i zapisuje login, w systemie Linux w pliku `.credentials.json` w folderze konta. Wklejony wiersz nigdy nie sprawi, że ccam połączy się z innym hostem.

Zanim logowanie się zacznie, ccam wypisuje:

```text
On a remote machine? If your browser ends up on an http://localhost:…/callback page that does not load, paste that address here.
```

Gdy się uda, wypisuje `→ Passed the sign-in to Claude Code on this machine.`

Gdy logowanie czeka na dane w terminalu, ccam wyłącza echo i tryb liniowy terminala, a zamiast każdego wpisanego znaku pokazuje `*`, więc ani wklejony kod, ani adres zwrotny nie pojawiają się na ekranie. Edycję wiersza ccam obsługuje sam: `Enter` wysyła wiersz, `Backspace` usuwa jeden znak, a `Ctrl+D` w pustym wierszu kończy wprowadzanie. Terminal wraca do poprzednich ustawień po zakończeniu logowania, a także po `Ctrl+C`, `SIGTERM` lub `SIGHUP`, które nadal kończą ccam. Gdy standardowe wejście i standardowe wyjście błędów nie są terminalem, ccam kopiuje wiersze na bieżąco.

### Rejestrowanie istniejącego folderu

```sh
ccam import
ccam import ~/.claude-ops --name ops
```

`ccam import` nie tworzy nowego folderu, tylko rejestruje istniejący tam, gdzie jest, jako `dir` w `config.toml`. Nigdy go nie przenosi ani nie kopiuje: skopiowany token odświeżania sprawiłby, że kopie wylogowywałyby się nawzajem.

Bez podanego folderu szuka niezarejestrowanych folderów `~/.claude` i `~/.claude-*` i pyta o każdy z nich; `-y` lub `--yes` importuje bez pytania wszystkie znalezione foldery. Nazwa pochodzi od folderu (`~/.claude` to `main`, `~/.claude-work` to `work`, `~/.claude-2` to `acct2`). Jeśli ccam nie potrafi ustalić nazwy albo jest ona zajęta, wypisuje folder razem z poleceniem z `--name`, które trzeba uruchomić. Znaleziony folder, którego import się nie uda, ccam zgłasza jako `Skipped <path>: <reason>`, a pozostałe importuje.

`ccam import ~/.claude-ops --name ops` rejestruje ten jeden folder jako `ops`; bez `--name` nazwa pochodzi od folderu, jak wyżej. `--name` działa tylko razem z folderem, więc `ccam import --name ops` zostaje odrzucone komunikatem `--name needs a folder: ccam import <folder> --name ops`.

ccam najpierw zadaje wszystkie pytania, potem ponownie wczytuje `config.toml` i rejestruje foldery, więc zmiany zapisane w międzyczasie przez inne polecenia ccam nie przepadają. Wiersze `✓` pojawiają się dopiero po zapisie.

Bez `CLAUDE_CONFIG_DIR` Claude Code trzyma `.claude.json` w folderze domowym, obok `~/.claude`. Dlatego gdy importujesz `~/.claude`, który nie ma własnego `.claude.json`, ccam tworzy link `~/.claude/.claude.json` wskazujący na `~/.claude.json`. Zwykłe `claude` i `ccam main` widzą wtedy to samo konto.

Jeśli `~/.claude` ma własny `.claude.json` obok `~/.claude.json`, ccam zostawia oba i o tym informuje. `ccam main` używałby wtedy pliku wewnętrznego, a zwykłe `claude` zewnętrznego, więc dane logowania i serwery MCP byłyby rozdzielone. Żeby został jeden, zastąp wewnętrzny plik linkiem (zgłasza to także [doctor](/features/doctor)).

Gdy folder ma ten sam login co już zarejestrowane konto (bo jest kopią), ccam o tym informuje: to konto, które pierwsze odnowi login, wyloguje drugie, więc przed użyciem uruchom `ccam login <name>`.

Zaimportowane konta nie należą do żadnej grupy, dopóki nie dodasz ich do którejś (`ccam group join <group> <name>`), i nie dostają skrótu.

### Lista kont i konto domyślne

```sh
ccam list
ccam list --json
ccam use 2
```

`ccam list` (albo `ccam ls`) pokazuje slot, nazwę, skrót, adres e-mail, grupy i ostatnie użycie, a przed kontem domyślnym stawia `*`. Adres e-mail to ten, na który folder jest zalogowany teraz (według jego `.claude.json`); gdy różni się od adresu zapisanego przez ccam, zapisany adres pojawia się za nim jako `(was …)`:

```console
$ ccam list
   #  Name      Shortcut  Email             Groups        Last used
*  1  work      ccwork    user@example.com  default team  -
   2  personal  -         me@side.dev       default       -
```

```console
$ ccam list
   #  Name      Shortcut  Email                                     Groups   Last used
*  1  work      ccwork    other@company.com (was work@example.com)  default  2m ago
```

Gdy konta należą do więcej niż jednej organizacji, `ccam list` dodaje kolumnę `Organization` (plany prywatne mają w niej `personal`).

`ccam list --json` wypisuje konta w formacie JSON dla skryptów. Każde konto to obiekt z polami `slot`, `shortcut`, `name`, `email` (bieżącego loginu, jak w tabeli), `default`, `dir`, `last_used` (pomijane, gdy konto nigdy nie było uruchomione), `groups`, `share`, `plan` i `org`. `share` przypisuje każdemu elementowi (`mcp`, `settings`, `memory`, `extensions`, `history`) grupę, z której pochodzi, albo `"local"`.

`ccam use 2` ustawia konto ze slotu 2 jako domyślne, czyli to, które startuje, gdy nie podasz nazwy konta, a dla [folderu](/features/folder) nie ustawiono konta. Zmienia tylko `default` w `config.toml` i nie przyjmuje opcji.

### Ponowne logowanie i wylogowanie

```sh
ccam login work
ccam login --expired
```

`ccam login work` loguje istniejące konto `work` od nowa, tak jak robi to `ccam add` ([Jak to działa](#how-it-works), kroki 5 i 6). Claude Code traktuje adres e-mail tylko jako podpowiedź dla strony logowania, więc może się zdarzyć, że zalogujesz się na inne konto Claude niż wcześniej. ccam porównuje nowy login z `[profile.login]` i informuje o różnicy (`ccam: this login is other@company.com, but work was dev@company.com before.`). Nowy login zostaje, a ccam podpowiada, jak cofnąć zmianę: ``To undo it, run `ccam login work` again and sign in as dev@company.com.``

Zalogowanie na inne konto Claude usuwa też [zapis limitu](/features/usage#the-limit-record) konta, bo dotyczył limitów poprzedniego konta Claude. Gdy inne konto ccam jest zalogowane na to samo konto Claude, ccam ostrzega, że oba mają wspólne limity użycia.

`ccam login --expired` loguje po kolei każde konto, które nigdy nie było zalogowane albo którego login wygasł: wygasł jego token odświeżania albo Claude Code usunął login, gdy serwer go odrzucił. Zanim otworzy pierwszą przeglądarkę, sprawdza, czy da się zapisać `config.toml`. `--expired` to jedyna opcja `ccam login`.

```sh
ccam logout side
```

`ccam logout side` uruchamia na koncie `claude auth logout` i czyści zapisany adres e-mail; zapis loginu zostaje, więc kolejne logowanie jest z nim porównywane. Claude Code unieważnia login i usuwa wszystko, co przechowuje dla konta, w tym logowania do serwerów MCP. Dlatego ccam najpierw ostrzega i pyta o zgodę, gdy:

- login obejmuje logowania do serwerów MCP;
- konto jest uruchomione (jego sesje też zostaną wylogowane);
- folder innego konta ma ten sam login (skopiowany folder), który wylogowanie też unieważni.

Na przykład:

```console
$ ccam logout side
Logging out also removes side's MCP server sign-ins (linear); sign in to them again with /mcp.
Log out side? [y/N]
```

`-y` lub `--yes` wylogowuje bez pytania. Żeby zalogować się na inne konto Claude, wystarczy samo `ccam login <name>`, które zachowuje logowania do serwerów MCP.

### Zmiana nazwy i usuwanie kont

```sh
ccam rename side personal
ccam remove personal
```

`ccam rename side personal` zmienia nazwę konta `side` na `personal`. Polecenie nie przyjmuje opcji. Folder konta, stan, który ccam przechowuje pod jego nazwą, i notatki sesji przechodzą pod nową nazwę. Jeśli konto było domyślne, nadal nim jest, a jego polecenie skrótu zachowuje swoją nazwę i dalej działa.

`ccam remove personal` najpierw pyta o zgodę. Potem wylogowuje konto, jeśli jego folder utworzył ccam, przenosi folder do kosza w `~/.local/share/ccam/trash/` i usuwa skrót konta. `-y` lub `--yes` usuwa bez pytania. Konto zarejestrowane przez `ccam import` zachowuje folder i login ([Bezpieczeństwo i przypadki brzegowe](#safety-and-edge-cases)).

Oba polecenia odmawiają działania, dopóki Claude Code jest uruchomiony jako to konto. Sekcja [Zmiana nazwy i usuwanie](#rename-and-remove) wymienia, co ccam przenosi, w jakiej kolejności i kiedy folder zachowuje starą nazwę.

### Uzupełnianie w powłoce

```sh
ccam completion zsh > "${fpath[1]}/_ccam"
```

`ccam completion zsh` wypisuje skrypt uzupełniania dla zsh, który uzupełnia też nazwy kont; przykład zapisuje go w pierwszym folderze z listy `fpath` powłoki zsh. `bash`, `fish` i `powershell` działają tak samo, a dla każdej innej powłoki polecenie kończy się błędem `only bash, zsh, fish and powershell are supported`.

## Jak to działa

Dodanie konta to kolejno: utworzenie folderu, dołączenie do grup, zapis konfiguracji, logowanie i utworzenie skrótu. Po uruchomieniu `ccam add work --shortcut ccwork` ccam wykonuje te kroki:

<!-- motion:accounts-add -->

1. Zanim cokolwiek utworzy, ccam sprawdza nazwę i skrót.
2. ccam tworzy `~/.local/share/ccam/profiles/work/` z uprawnieniami `0700` i nadaje kontu najniższy wolny numer slotu, więc numer usuniętego konta zostaje użyty ponownie. Pierwsze konto staje się domyślnym.
3. Konto dołącza do swoich grup (do `default`, chyba że `--group` lub `--no-group` mówi inaczej; pierwsze konto tworzy `default`), a ccam podłącza do nich nowy, pusty folder linkami, na przykład `settings.json` do `groups/default/settings.json`. Jeśli to się nie uda, ccam usuwa nowy folder, bo pozostawiony blokowałby każdą kolejną próbę błędem `folder already exists`.
4. ccam zapisuje konto w `~/.config/ccam/config.toml` przez plik tymczasowy, `fsync` i `rename`, więc awaria nigdy nie zostawi do połowy zapisanej konfiguracji.
5. ccam uruchamia `claude auth login` z `CLAUDE_CONFIG_DIR` ustawionym na folder konta, a w `--email` podaje ostatni adres e-mail konta, żeby strona logowania była już wypełniona. Jeśli logowanie się nie powiedzie, konto zostaje, a ccam wypisuje błąd i radzi uruchomić później `ccam login work`.
6. ccam odczytuje `oauthAccount` z `profiles/work/.claude.json`: adres e-mail, identyfikatory konta i organizacji, nazwę organizacji i plan (`claude_max`, `claude_team` …). Ten plik może mieć kilka megabajtów, więc ccam wyszukuje w nim ten jeden klucz, zamiast parsować całość. Odczytane dane zapisuje w `[profile.login]` w `config.toml`.
7. ccam tworzy link `~/.local/bin/ccwork` do pliku binarnego ccam, który przy starcie szuka `argv[0]` w `config.toml`, i zapisuje ten link w `~/.local/state/ccam/shortcuts.json`. Jeśli linku nie da się utworzyć, konto i tak zostaje dodane, ccam podaje przyczynę (`Could not create shortcuts: …`), a podsumowanie pokazuje `shortcut: ccwork (not created; see above)`.

Logowanie może trwać kilka minut, a w tym czasie inny proces ccam może zapisać konfigurację. Dlatego polecenia, które czekają, wczytują `config.toml` ponownie, nanoszą jedną zmianę (tutaj adres e-mail) i zapisują plik. Z tego samego powodu `ccam remove` wczytuje konfigurację ponownie po pytaniu.

### Zmiana nazwy i usuwanie

`ccam rename` i `ccam remove` działają na folderze konta i na tym, co ccam przechowuje pod nazwą konta w innych miejscach. Są to:

- `~/.local/state/ccam/last-used/<name>`;
- `~/.local/state/ccam/mcp/<name>`;
- pliki pamięci podręcznej użycia `~/.local/state/ccam/usage/<name>.json` i `<name>.statusline.json`;
- zapis limitu `<name>.limit.json`;
- notatki sesji w `~/.local/state/ccam/handoff/<name>/`.

`ccam remove work` obsługuje je w tej kolejności:

<!-- motion:accounts-remove -->

1. Jeśli konto jest uruchomione, `ccam remove` od razu odmawia działania. W przeciwnym razie pyta o zgodę i po odpowiedzi sprawdza jeszcze raz (tak wychwytuje sesję uruchomioną w czasie, gdy pytanie czekało na odpowiedź).
2. Zanim cokolwiek zmieni, sprawdza, czy da się zapisać `config.toml`.
3. Jeśli konto współdzieli rozszerzenia, ccam przepisuje `installed_plugins.json` i `known_marketplaces.json` grupy, bo Claude Code przechowuje bezwzględne ścieżki pluginów, które mogą prowadzić przez folder tego konta.
4. Następnie ccam wylogowuje konto zarządzane (takie, którego folder utworzył ccam, w odróżnieniu od konta zarejestrowanego przez `ccam import`): uruchamia `claude auth logout` w jego folderze, żeby w koszu nie czekał działający login (ani, w systemie macOS, element pęku kluczy nazwany od folderu, który odziedziczyłoby późniejsze konto o tej samej nazwie). ccam pomija ten krok przy koncie z kluczem API oraz wtedy, gdy folder innego konta ma ten sam login, bo wylogowanie unieważniłoby i jego. Nieudane wylogowanie ccam zgłasza, ale nie przerywa usuwania.
5. ccam przenosi folder do `~/.local/share/ccam/trash/<name>-<time>/`, usuwa konto z `config.toml`, kasuje wymienione ścieżki, żeby późniejsze konto o tej samej nazwie ich nie odziedziczyło, i usuwa link skrótu: `✓ side removed (folder moved to /home/you/.local/share/ccam/trash/side-20261023-212306; logged out first)`.

Jeśli mimo wszystko nie da się zapisać `config.toml`, folder wraca z kosza. Aby odzyskać usunięte konto, przenieś jego folder z kosza z powrotem i zaloguj się ponownie.

`ccam rename` zmienia nazwę folderu i przepisuje ścieżki pluginów w jego `plugins/` ze starego folderu na nowy. Przenosi wymienione ścieżki pod nową nazwę, a konto domyślne pozostaje domyślnym. Aktualizuje też notatki sesji, więc `ccam next --continue` nadal je znajduje. Polecenie skrótu zachowuje swoją nazwę. Jeśli przepisanie ścieżek pluginów się nie powiedzie albo nie da się zapisać `config.toml`, folder wraca do starej nazwy.

W systemie macOS, a także w systemie Windows, gdy Claude Code przechowuje loginy w Menedżerze poświadczeń, sam folder zachowuje starą nazwę. Login i logowania do serwerów MCP są tam zapisane pod ścieżką folderu, więc przeniesiony folder zostałby wylogowany. W konfiguracji ccam zapisuje wtedy folder jako `folder` obok nowej nazwy, a ccam wyświetla `its folder stays …: the macOS Keychain keeps the login under the folder's path`.

## Bezpieczeństwo i przypadki brzegowe

- `ccam rename` i `ccam remove` nie działają, dopóki konto jest uruchomione, i wyświetlają komunikat ``work is running; quit its Claude Code sessions first (`ccam agents` lists them, `ccam work stop <id>` ends a background one)``, bo sesja wciąż zapisuje do folderu. Sprawdzenie obejmuje Claude Code bez względu na sposób uruchomienia: przez ccam, zwykłe `claude`, IDE, sesje w tle i ich demona.
- `ccam rename`, `ccam remove` i `ccam logout` odmawiają działania, gdy inny proces ccam właśnie odnawia lub zmienia ten login: ``another ccam process is using the login of work right now (a refresh, rename, remove or logout); try again in a moment``.
- Gdy inny proces ccam właśnie zmienia grupy, `ccam rename` i `ccam remove` odmawiają działania z komunikatem `another ccam process is changing the groups right now; try again when it is done`, a po zmianie przerwanej w połowie z komunikatem ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.
- `ccam remove` dla zaimportowanego konta zachowuje folder i jego login, żeby działało zwykłe `claude`. Jeśli konto należy do grup, najpierw je opuszcza tak jak przy `ccam group leave`: każdy współdzielony element staje się w folderze kopią wersji z grupy, a serwery MCP grupy trafiają do jego `.claude.json`. Potem konto zostaje wyrejestrowane: `✓ main unregistered (folder ... left in place; it left its groups with a copy of what they share)`. Kopie zapasowe jego `.claude.json` utworzone przez ccam trafiają do `<folder>/.ccam-backup/mcp-<time>`; jeśli nie da się ich przenieść, zostają w `~/.local/state/ccam/mcp/<name>/backups`, o czym informuje komunikat. Twój `~/.claude` nie trafia do kosza.
- Dwa konta nie mogą mieć tego samego folderu: `config.toml`, w którym jeden folder występuje dwa razy, nie wczyta się.
- `ccam add` odrzuca nazwę, której folder już istnieje w `profiles/`, i odsyła do `ccam import`. W systemie macOS zatrzymuje się też, gdy pęk kluczy nadal przechowuje login lub logowania do serwerów MCP dla ścieżki nowego folderu, pozostawione przez starszą wersję ccam, i podaje polecenie `security delete-generic-password`, które je usuwa. Jeśli nie da się zapisać `config.toml`, ccam z powrotem usuwa nowy folder.
- `ccam import` odrzuca folder, który jest już zarejestrowany, ścieżkę, która nie jest folderem, i zajętą nazwę. ccam ostrzega też, gdy folder jest kopią `~/.claude` (ma ten sam login), nawet jeśli sam `~/.claude` nie jest zarejestrowany.
- `ccam logout` pyta o zgodę, gdy konto jest uruchomione; `ccam login` tego nie sprawdza.
- Jeśli ccam nie może przekazać logowania do Claude Code, na przykład gdy logowanie już się zakończyło, wypisuje `ccam: could not pass the sign-in to Claude Code:` z przyczyną. Błąd HTTP zwykle oznacza, że kod wygasł; zacznij logowanie od nowa.

## Powiązane

- [Pierwsza konfiguracja](/docs/quick-start)
- [Przełączanie kont](/features/launch)
- [Polecenia skrótów](/features/shortcuts)
- [Współdzielenie między kontami](/features/share)
- [Konta z kluczem API](/features/api)
