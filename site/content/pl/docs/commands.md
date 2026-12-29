---
title: "Opis poleceń"
metaTitle: "Opis poleceń ccam"
description: "Wszystkie polecenia i opcje ccam, od ccam add i ccam <name> po ccam usage, ccam next i ccam doctor."
updated: 2026-12-30
order: 5
translation: machine
sourceHash: "ca733840b25d"
---

Żeby zobaczyć, co polecenie by zrobiło, ale go nie wykonywać, dodaj przed nim `--dry-run`, na przykład `ccam --dry-run work`. Opcja działa przy uruchamianiu Claude Code (`ccam <name>`, `ccam run`, `ccam next`, `ccam agent`, `ccam attach`, `ccam ccusage`) oraz z `group`, `migrate`, `folder`, `shortcut`, `pick`, `config`, `update`, `uninstall` i `doctor --fix`. Polecenia, które tylko odczytują dane, takie jak `list`, `usage`, `share` i `ext`, przyjmują ją, ale i tak niczego nie zmieniają. Pozostałe, w tym `group rename`, odrzucają ją, zamiast się wykonać.

<!-- commands -->

## Dodawanie i usuwanie kont

- `ccam add` otwiera kreator: nazwa, logowanie, grupy i skrót.
- `ccam add work --group default --group team` dodaje `work` bez kreatora i dołącza je do obu grup.
- `ccam add side --shortcut ccside` tworzy też polecenie `ccside`, które uruchamia `side`.
- `ccam add ci --no-login` tworzy `ci` bez logowania; zaloguj się później przez `ccam login ci`.
- `ccam add gw --api --base-url https://llm.example.com --auth bearer --key-from env:GW_KEY` dodaje konto, które zamiast loginu Claude używa klucza API. ccam odczytuje klucz przy każdym uruchomieniu i nigdy go nie zapisuje ([Konta z kluczem API](/features/api)).
- `ccam add ci --token-from env:CLAUDE_TOKEN_CI` dodaje konto, które loguje się tokenem z `claude setup-token`, odczytywanym przy każdym uruchomieniu w ten sam sposób ([Konta z tokenem setup-token](/features/api#setup-token-accounts)).
- `ccam login --expired` loguje po kolei każde konto, którego login przestał działać, także te, których login usunął Claude Code.
- `ccam logout side` wylogowuje `side`, a jeśli razem z loginem znikną logowania do serwerów MCP, najpierw pyta o zgodę.
- `ccam rename work job` zmienia nazwę `work` na `job`. W systemie macOS folder zachowuje dawną nazwę, bo pęk kluczy przechowuje login pod ścieżką folderu.
- `ccam remove side` pyta o zgodę, wylogowuje konto zarządzane (takie, którego folder utworzył ccam, w odróżnieniu od konta zarejestrowanego przez `ccam import`), chyba że inne konto ma ten sam login, i przenosi jego folder do `~/.local/share/ccam/trash`. Usunięcie zaimportowanego konta wyjmuje je z grup, a w folderze konta zostaje kopia każdego współdzielonego elementu.
- `ccam import ~/.claude-old --name old` rejestruje istniejący folder jako `old` bez przenoszenia go; ccam nigdy nie przenosi ani nie kopiuje loginu.

`ccam import` bez podanego folderu szuka `~/.claude` i `~/.claude-*` i pyta o każdy z nich; folder, którego nie udało się zarejestrować, pojawia się jako `Skipped <path>: <reason>`, a pozostałe zostają zarejestrowane. Jeśli nazwa folderu jest już zajęta, zaimportuj go osobno poleceniem `ccam import <folder> --name <name>`.

`ccam rename`, `ccam remove` i polecenia `ccam group` nie zmieniają konta, dopóki Claude Code działa jako to konto, niezależnie od tego, jak go uruchomiono (także w sesji w tle). Najpierw zakończ sesję. Polecenia te odmawiają też działania, gdy zmiana grup nie została dokończona: ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.

`ccam list --json` wypisuje wszystkie konta z numerem (slotem), skrótem, adresem e-mail i folderem. Tablica `groups` wymienia grupy konta, a obiekt `share` przypisuje każdemu elementowi (`mcp`, `settings`, `memory`, `extensions`, `history`) grupę, z której pochodzi, albo `local`.

## Uruchamianie Claude Code

`ccam <name|number> [arguments]` uruchamia Claude Code jako to konto. ccam nie odczytuje argumentów po nazwie: przekazuje je do `claude` w tej samej kolejności, a standardowe wejście, kod wyjścia i sygnały działają dokładnie tak jak w samym `claude`. `--` po nazwie jest opcjonalne.

`ccam` z argumentami, ale bez nazwy konta, na przykład `ccam -p "summarise"`, używa konta ustawionego dla bieżącego folderu, a jeśli takiego nie ma, konta domyślnego:

- `ccam folder work ~/code/company` ustawia `work` jako konto w `~/code/company` i we wszystkich folderach poniżej.
- `ccam folder` wyświetla te foldery i konto używane w bieżącym folderze.
- `ccam folder --remove ~/code/company` usuwa wpis tego folderu.
- `ccam use work` ustawia `work` jako konto domyślne.

`--fallback` przed nazwą konta, jak w `ccam --fallback work -p "fix the tests"`, służy do przebiegów `-p`/`--print`. Gdy konto osiągnie limit użycia, ccam uruchamia to samo polecenie ponownie jako zalogowane konto z największym zapasem i wypisuje tylko wyjście przebiegu, który się zakończył. Zobacz [Konta według folderu](/features/folder) i [Ponowne uruchomienie po osiągnięciu limitu](/features/next#run-again-at-the-limit).

`--no-auto-switch` przed nazwą konta, jak w `ccam --no-auto-switch work`, pozostawia tę sesję na jej koncie po osiągnięciu limitu użycia, podczas gdy `auto_switch = true` przenosi pozostałe. Zobacz [Pozostawienie jednej sesji na jej koncie](/features/auto-switch#keep-one-session-on-its-account).

Skrót taki jak `ccwork` uruchamia swoje konto w ten sam sposób: `ccwork --resume` robi to samo co `ccam work --resume`. Zobacz [Skróty](/docs/commands#shortcuts) poniżej.

## Skróty

- `ccam shortcut work ccwork` tworzy dla `work` skrót `ccwork` albo zmienia nazwę istniejącego.
- `ccam shortcut work` pokazuje skrót.
- `ccam shortcut work --remove` usuwa skrót.

Skrót to polecenie o wybranej przez ciebie nazwie, które uruchamia Claude Code jako jedno konto. Tak jak `ccam work`, skrót przekazuje każdy argument do Claude Code bez zmian, więc `ccwork --resume` i `ccwork -p "hi"` działają zgodnie z oczekiwaniami. Technicznie to link do ccam w `~/.local/bin`.

Skróty są opcjonalne. Kreator `ccam add` pyta, czy utworzyć skrót, `ccam add <name> --shortcut <command>` tworzy go bez pytania, a `ccam list` pokazuje skrót każdego konta albo `-`, gdy konto go nie ma.

Nazwy mogą zawierać znaki a-z, 0-9, `.`, `-` i `_`. Nazwa nie może być poleceniem ccam, skrótem innego konta ani nazwą innego programu w `PATH`; nie może też być plikiem w `~/.local/bin`, którego nie utworzył ccam, na przykład twoją własną kopią ccam albo linkiem do niego. Jeśli skrót ustawiony ręcznie w `config.toml` łamie te zasady, nazywa się `claude` lub `ccam` albo jest przypisany dwóm kontom, `config.toml` nie da się wczytać, a komunikat wskazuje konto.

`ccam rename` zachowuje nazwę skrótu, a `ccam remove` usuwa skrót razem z kontem. `ccam shims install` odtwarza linki wszystkich kont, na przykład po przeniesieniu ccam; plik, który blokuje jeden skrót, nie wstrzymuje pozostałych.

## Użycie i przełączanie

- `ccam usage` (albo `ccam u`) pokazuje 5-godzinne i tygodniowe użycie wszystkich kont. `--watch` odświeża widok co 60 sekund, `--json` wypisuje dane dla skryptów, a `--source claude` zleca sprawdzenie samemu Claude Code, więc ccam nie wysyła żadnego tokena. `--usable-first` wyświetla najpierw konta z zapasem.
- `ccam usage import` przejmuje użycie zmierzone na innym komputerze ([Użycie z innego komputera](/features/usage#usage-from-another-computer)).
- `ccam tokens` liczy tokeny wysłane i odebrane w ciągu ostatnich 24 godzin, osobno dla każdego konta i każdego promptu, oraz ile to kosztowało według cen API ([`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens)).
- `ccam next --continue` kontynuuje ostatnią rozmowę z tego folderu na następnym koncie, a z `--brief` jako nową rozmowę, która zaczyna się od podsumowania poprzedniej.
- `ccam next --auto` uruchamia konto z największym zapasem. `--max-usage 80` daje pierwszeństwo kontom poniżej 80%, a `--wait` czeka na reset, gdy żadne konto nie ma zapasu.
- `ccam next -c --auto --dsp` robi jedno i drugie i uruchamia Claude Code z `--dangerously-skip-permissions`.
- `ccam pick` wypisuje dla skryptu konto z największym zapasem, a `ccam "$(ccam pick)" -p "…"` uruchamia na nim workera.
- `ccam agent "…"` uruchamia zadanie jako inne konto, jak subagent, a `ccam agent --resume <id> "…"` kontynuuje rozmowę z tym agentem.
- `ccam agents` wyświetla sesje w tle wszystkich kont, a `ccam attach 49ec0028` otwiera jedną z nich (po identyfikatorze lub nazwie) jako konto, które ją uruchomiło.
- `ccam ccusage claude daily` pokazuje przez ccusage tokeny i koszty Claude Code ze wszystkich kont, a `ccam ccusage -a work blocks --active` bieżący 5-godzinny blok jednego konta.

**Miejsca w planach Team i Enterprise.** Automatyczny wybór konta (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, klawisz `n` w panelu oraz, jeśli go włączysz, [`auto_switch`](/features/auto-switch)) przełącza też między miejscami w tej samej organizacji Claude Team lub Enterprise, co może naruszać warunki Anthropic. Zanim zaczniesz na nim polegać, przeczytaj [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) i skonsultuj to ze swoją organizacją i z Anthropic.

- `next --auto`, `--fallback`, `ccam pick` i `ccam agent` wybierają w ten sam sposób ([Jak ccam wybiera konto](/docs/account-selection)): najpierw spośród kont poniżej `auto_max_usage` (`config.toml`, domyślnie 100), według `auto_strategy` (`headroom`, `expiring`, `expiring-weekly` lub `balance`; ustawia ją karta Settings w panelu), z uwzględnieniem tygodniowego okna modelu podanego w `--model`. Nigdy nie wybierają konta na poziomie 100% (okno, które Claude Code zgłosił jako pełne, liczy się jako 100% aż do resetu) ani konta z kluczem API i nie wychodzą poza organizację konta, od którego zaczynają (`--cross-org` albo `cross_org = true` poszerza wybór). Przy `use_priority = true` pierwsze są konta z najniższym numerem `priority`, które jeszcze mają zapas ([Priorytet](/docs/account-selection#priority)).
- `--wait` przyjmuje wartość po `=` (`--wait=2h`); wartość podaną po spacji ccam odrzuca i podpowiada poprawny zapis. Gdy nie da się wybrać żadnego konta, te polecenia kończą się kodem 75, a z `--wait` czekają na reset pierwszego konta.
- `ccam next --continue` przenosi rozmowę nawet między kontami, które nie współdzielą historii: Claude Code kopiuje ją wtedy na nowe konto. Z `--brief` nowe konto zaczyna zamiast tego nową rozmowę od podsumowania poprzedniej, które ccam pisze bez użycia modelu ([`--brief`](/features/next#brief)).
- W odróżnieniu od `ccam <name>` polecenie `ccam next` odczytuje własne opcje, więc opcje Claude Code podaje się po `--`; bez tego ccam zatrzymuje się z błędem `unknown flag`.
- `ccam agent` uruchamia zadanie przez `claude -p` w tym folderze jako konto inne niż to, z którego go wywołano, w trybie uprawnień i z poziomem wysiłku sesji wywołującej, a potem wypisuje ostatnią odpowiedź Claude. Gdy to konto osiągnie limit, rozmowa toczy się dalej na kolejnym ([Subagenci na innych kontach](/features/agent)). W herdr lub aplikacji Herdr `--pane` uruchamia zadanie zamiast tego jako interaktywną sesję Claude Code w nowym panelu lub terminalu i może użyć także konta wywołującego ([W herdr](/features/agent#in-herdr)).
- W Claude Code polecenie pluginu `/ccam:switch [account]` przekazuje rozmowę dalej, a hooki pluginu uruchamiają `ccam hook`.
- Przy `auto_switch = true` w `config.toml` (Linux i macOS; domyślnie wyłączone) hook limitu kończy też sesję interaktywną uruchomioną przez ccam i kontynuuje ją na innym koncie z zapasem, ale tylko na koncie tego samego rodzaju: na innym miejscu w tej samej organizacji albo na innym planie prywatnym ([`auto_switch`](/features/auto-switch)).

Zobacz też strony [Kontynuacja po osiągnięciu limitu](/features/next), [Wybór konta dla skryptów](/features/pick), [Subagenci na innych kontach](/features/agent) i [Sesje w tle wszystkich kont](/features/agents).

## Ustawienia

- `ccam config` wyświetla wszystkie ustawienia i ich wartości, a `ccam config --help` opisuje każde z nich.
- `ccam config set auto_max_usage 80` zmienia ustawienie, po sprawdzeniu wartości.
- `ccam config set work.auto false` wyłącza `work` z automatycznego wyboru; `ccam work` nadal je uruchamia.
- `ccam config set work.slot 1` zmienia numer konta `work`. Zajęty numer zostaje zamieniony.
- `ccam config unset auto_max_usage` przywraca ustawieniu wartość domyślną.

Ustawienia jednego konta zapisuje się jako `<account>.<setting>`: `auto`, `max_usage`, `priority` i `slot`. `ccam config get <setting>` wypisuje jedną wartość dla skryptu, a `ccam config path` – lokalizację `config.toml`. Co robią ustawienia automatycznego wyboru, opisuje strona [Jak ccam wybiera konto](/docs/account-selection#settings).

## Pasek menu i Claude Desktop

- `ccam menubar install` umieszcza użycie wszystkich kont na pasku menu systemu macOS za pomocą [SwiftBar](https://github.com/swiftbar/SwiftBar) (`brew install swiftbar`). Z menu można też otworzyć Claude Code jako wybrane konto, ustawić konto domyślne oraz wyłączać i włączać dla konta automatyczny wybór. `ccam menubar uninstall` usuwa pasek.
- `ccam desktop work` otwiera osobne okno Claude Desktop dla `work`, obok zwykłego okna i okien innych kont. `ccam desktop` wyświetla okna, a `ccam desktop work --delete` usuwa folder jednego z nich.

`ccam desktop` jest eksperymentalne i działa w systemach macOS i Windows. Każde okno to zainstalowana aplikacja uruchomiona z własnym folderem danych przez `--user-data-dir`. Anthropic nie opisuje tej opcji dla Claude Desktop, więc późniejsza wersja może jej nie przyjmować. W każdym oknie zaloguj się raz: ccam nie kopiuje loginu i nie sprawdza, na które konto się logujesz. Zwykły Claude Desktop i jego dane nie są odczytywane ani zmieniane. W systemie Windows aplikacja musi być zainstalowana dla jednego użytkownika, a zamknięte okno działa dalej, dopóki nie wybierzesz **File**, a potem **Exit**.

## Współdzielenie

- `ccam group` wyświetla grupy, ich konta i to, co każda z nich współdzieli.
- `ccam group add team --items history --members work,side` tworzy grupę `team`, która współdzieli historię rozmów między `work` i `side`.
- `ccam group set default --add history` sprawia, że wszystkie konta w `default` zaczynają współdzielić historię.
- `ccam group join team personal` dodaje `personal` do `team`.
- `ccam group leave team side --fresh` wyjmuje `side` z `team`; dzięki `--fresh` konto zaczyna bez elementów grupy, a nie z ich kopią.
- `ccam share work` pokazuje, co współdzieli `work` i przez którą grupę.

Grupa współdzieli elementy między swoimi kontami; konto może należeć do kilku grup, ale każdy element pochodzi tylko z jednej z nich. Zobacz [współdzielenie między kontami](/features/share).

## Kopiowanie istniejącej konfiguracji

- `ccam migrate` kopiuje `~/.claude` do grupy `default`.
- `ccam --dry-run migrate` pokazuje plan i niczego nie kopiuje.
- `ccam migrate ~/.claude-work --group work --settings --mcp` kopiuje do grupy `work` tylko `settings.json` i serwery MCP z `~/.claude-work`.
- `ccam migrate --history --yes` kopiuje bez pytania tylko historię rozmów.

`ccam migrate` kopiuje `settings.json`, `CLAUDE.md`, rozszerzenia i serwery MCP użytkownika z folderu Claude Code do grupy, żeby dostało je każde konto, które współdzieli te elementy. Sam folder ccam tylko odczytuje.

- `--settings`, `--memory`, `--extensions`, `--mcp` i `--history` kopiują tylko wskazane elementy. Bez nich w terminalu pojawia się lista wyboru, na której zaznaczone jest wszystko oprócz historii rozmów; poza terminalem ccam kopiuje wszystko oprócz historii rozmów.
- `--mcp` działa też wtedy, gdy `~/.claude` jest pusty albo go nie ma, ale `~/.claude.json` zawiera serwery.
- `-g` lub `--group` wybiera grupę.
- `-y` lub `--yes` kopiuje bez pytania, a gdy plik się różni, zachowuje kopię grupy.

ccam nie kopiuje logowań do serwerów MCP, bo skopiowane logowanie wylogowałoby pozostałe konta, które z niego korzystają; plan wymienia konta, które trzeba zalogować przez `/mcp`. Zobacz [kopiowanie istniejącej konfiguracji](/features/migrate).

## Serwery MCP

- `ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code` dodaje dla wszystkich kont grupy serwer, który uruchamia polecenie.
- `ccam mcp add docs --url https://mcp.example.com/mcp --header "Authorization: Bearer $TOKEN"` dodaje serwer zdalny z nagłówkiem wysyłanym przy każdym żądaniu.
- `ccam mcp add-json db '{"type":"stdio","command":"db-mcp"}'` dodaje serwer na podstawie JSON-a w formacie, który przyjmuje `claude mcp add-json`.
- `ccam mcp list` wyświetla serwery wszystkich grup oraz te, które ma tylko jedno konto.
- `ccam mcp import work gh` przenosi do grupy serwer `gh`, który ma tylko `work`.
- `ccam mcp remove fs` usuwa serwer z grupy.

`ccam mcp import <account>` przenosi do grupy konta serwery, które ma tylko to konto, także te dodane tylko dla jednego folderu (zwykłym `claude mcp add`); od tej pory ładują się one w każdym folderze. ccam pomija serwer, którego nazwy grupa używa już dla innej definicji; dodaj `--force`, żeby zastąpić kopię w grupie, a ccam najpierw zrobi jej kopię zapasową.

## Konserwacja

- `ccam doctor` sprawdza konfigurację ccam i niczego nie zmienia; `ccam doctor --fix` naprawia to, co da się naprawić bezpiecznie, i robi przy tym kopie zapasowe ([Sprawdzanie i naprawa](/features/doctor)).
- `ccam statusline install` dodaje nazwę konta i jego użycie do paska stanu Claude Code.
- `ccam ext` pokazuje skille, polecenia, serwery MCP i hooki wszystkich kont oraz problemy, przez które nie dają się załadować.
- `ccam shims install` odtwarza linki skrótów.
- `ccam update` instaluje najnowsze wydanie ccam, a `ccam update --check` tylko informuje, czy jest nowsze.
- `ccam uninstall` usuwa wszystkie konta, foldery ccam i sam ccam.
- `ccam version`, `ccam -v` i `ccam --version` wypisują wersję.
- `ccam completion bash` wypisuje skrypt uzupełniania dla bash; `zsh`, `fish` i `powershell` działają tak samo.

Zanim `ccam update` podmieni ccam, sprawdza sumę kontrolną SHA-256 wydania, a `--version v0.2.0` instaluje konkretne wydanie. ccam zainstalowany z pakietu `.deb` aktualizujesz zamiast tego przez apt. Zobacz sekcję [Aktualizacja](/docs/install#update).

`ccam uninstall` wypisuje, co usunie, i najpierw pyta o zgodę: wszystkie konta (tak jak `ccam remove`), polecenia skrótów, foldery ccam i polecenie `ccam`. Zaimportowany folder zostaje na swoim miejscu. Zobacz sekcję [Odinstalowanie](/docs/install#uninstall).

## Pliki

| Ścieżka | Zawartość |
| --- | --- |
| `~/.config/ccam/config.toml` | Konta, grupy i ustawienia (`theme`, `usage_source`, `relay`, `auto_switch`, `cross_org` …). Ustawienia umieszcza się na początku pliku, przed pierwszym `[[group]]`, `[[profile]]` lub `[[folder]]`: ustawienie pod tabelą należy do tej tabeli, więc ccam ostrzega o nim przy każdym uruchomieniu i w `ccam doctor`, a polecenia zapisujące konfigurację odmawiają działania, dopóki go nie przeniesiesz. Gdy ccam zapisuje plik, zachowuje komentarze nad ustawieniami, tabelami i kontami oraz po nich; także te przemianowywanego konta lub grupy; komentarze usuwanego konta przepadają, tak samo jak komentarze wewnątrz wartości zapisanej w wielu wierszach |
| `~/.local/share/ccam/profiles/<name>/` | `CLAUDE_CONFIG_DIR` każdego konta |
| `~/.local/share/ccam/desktop/<name>/` | Folder danych okna Claude Desktop każdego konta |
| `~/.local/share/ccam/groups/<group>/` | Współdzielone ustawienia, serwery MCP, rozszerzenia i historia |
| `~/.local/state/ccam/` | Pamięć podręczna użycia, zapisy limitów, blokady, notatki i inne dane stanu (zobacz listę pod tabelą) |
| `~/.local/bin/<shortcut>` | Polecenia skrótów, takie jak `ccwork`, czyli linki do ccam |

Folder stanu zawiera:

- pamięć podręczną użycia i zapisy limitów (`usage/<name>.json`, `usage/<name>.limit.json`);
- czasy ostatniego użycia;
- znaczniki sesji i blokady (`locks/`);
- skróty utworzone przez ccam (`shortcuts.json`);
- niedokończoną zmianę grup (`group-change.json`);
- to, co `~/.claude` i `~/.claude.json` zawierały podczas ostatniego sprawdzenia przez ccam, żeby panel proponował tylko to, co zmieniło się od tamtej pory (`claude-home.json`);
- notatki zostawiane przez `/ccam:switch` i hook limitu (`handoff/<account>/<session>.json`);
- informację, kiedy `ccam pick`, `ccam agent` lub `auto_switch` ostatnio wybrał każde konto (`picks/<name>`; wybór liczy się przez 2 minuty);
- informację, kiedy rozmowa przeszła na inne konto i na które, przechowywaną przez 180 dni (`moves/<session id>`);
- tokeny z każdej godziny, które pokazuje [karta Tokens](/features/dashboard#the-tokens-tab) w panelu (`token-hours.json`);
- podsumowania `--brief`, przechowywane przez 7 dni (`brief/<session>.md`);
- rozmowy prowadzone przez `ccam agent`, przechowywane przez 30 dni (`agent/<session id>.json`).

Ustawienie `XDG_CONFIG_HOME`, `XDG_DATA_HOME` lub `XDG_STATE_HOME` zmienia położenie tych folderów. W systemie Windows `~` to `%USERPROFILE%`, a skróty to pliki `<shortcut>.exe`.
