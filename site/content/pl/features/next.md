---
title: "Kontynuacja po osiągnięciu limitu"
description: "Gdy konto osiągnie limit użycia, ccam next --continue przenosi rozmowę na inne konto, /ccam:switch ją przekazuje, a --fallback ponawia zadania -p."
updated: 2026-12-15
order: 4
translation: machine
sourceHash: "35e434494015"
---

Gdy limit użycia zatrzyma Claude Code, możesz poczekać na reset albo od razu pracować dalej na innym ze swoich kont. ccam daje cztery sposoby, żeby pracować dalej:

- `ccam next --continue` otwiera ostatnią rozmowę z tego folderu na innym koncie, niezależnie od tego, czy oba konta współdzielą historię ([niżej](#continue)). Samo `ccam next` otwiera nową sesję na następnym koncie.
- W Claude Code [plugin ccam](#inside-claude-code) informuje, gdy limit zatrzyma sesję, a `/ccam:switch` przekazuje rozmowę dalej.
- Gdy włączysz [automatyczne przełączanie](/features/auto-switch) (Linux i macOS), ccam sam przenosi sesję interaktywną, którą Claude Code zatrzymał na limicie.
- W skryptach, które uruchamiają `claude -p`, `ccam --fallback` uruchamia polecenie ponownie na innym koncie ([niżej](#run-again-at-the-limit)).

## Użycie

### Przełączenie na następne konto

```sh
ccam next
```

`ccam next` uruchamia nową sesję Claude Code na następnym koncie, czyli na pierwszym zalogowanym koncie po ostatnio używanym, w kolejności numerów albo, przy `use_priority = true`, w kolejności [priorytetów](/docs/account-selection#priority). ccam wypisuje przełączenie jako `→ <from> → <to>` na standardowe wyjście błędów, a potem uruchamia Claude Code jako nowe konto tak samo jak `ccam <name>`. `<from>` to ostatnio używane konto, a z `--continue` konto, do którego należy rozmowa.

**Miejsca w planach Team i Enterprise.** Automatyczny wybór konta (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, klawisz `n` w panelu oraz, jeśli go włączysz, [`auto_switch`](/features/auto-switch)) przełącza też między miejscami w tej samej organizacji Claude Team lub Enterprise, co może naruszać warunki Anthropic. Zanim zaczniesz na nim polegać, przeczytaj [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) i skonsultuj to ze swoją organizacją i z Anthropic.

### Wybór konta z największym zapasem

```sh
ccam next --auto
ccam next --auto --max-usage 80
ccam next --auto --strategy balance
```

`--auto` sprawdza naraz użycie wszystkich kont, tak jak `ccam usage`, i wybiera zalogowane konto z największym zapasem, pomijając konta na poziomie 100% ([jak to działa](/docs/account-selection#choosing-by-usage)). Wiersz `→` podaje wtedy powód wyboru. Kolejność kont zmieniają dwie opcje:

- `--max-usage <1-100>`: konta poniżej tego użycia mają pierwszeństwo, a pozostałe wchodzą w grę dopiero wtedy, gdy żadne nie jest poniżej progu. Bez tej opcji obowiązuje `auto_max_usage` z `config.toml`, a gdy go nie ustawiono, 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom` wybiera konto z najmniejszym tygodniowym użyciem spośród kont, których 5-godzinne użycie mieści się w 3 punktach procentowych od najniższego, `expiring` konto, którego 5-godzinne okno zresetuje się najwcześniej, `expiring-weekly` konto, którego tydzień zresetuje się najwcześniej, a `balance` konto, któremu zostało najwięcej tygodniowego limitu w przeliczeniu na dzień ([strategie](/docs/account-selection#choosing-by-usage)). Bez tej opcji obowiązuje `auto_strategy`, a gdy go nie ustawiono, `headroom`.

```sh
ccam next --auto --cross-org
ccam next --auto --wait
```

- `--cross-org`: bierze pod uwagę także konta innej organizacji. Bez tej opcji ccam zostaje w organizacji konta, z którego się przełączasz, chyba że ustawiono `cross_org = true` ([organizacje](/docs/account-selection#staying-in-one-organization)).
- `--wait[=<duration>]`: gdy żadne konto nie ma zapasu, czeka na reset pierwszego z nich, zamiast kończyć pracę z kodem 75. ccam czeka najwyżej 5 godzin albo tyle, ile podasz (`--wait=2h`). Wartość podaje się po `=`: ccam odrzuca `--wait 2h` z podpowiedzią `--wait takes its value after '=': --wait=2h` ([szczegóły](/docs/account-selection#when-no-account-has-room)).

Te cztery opcje działają tylko razem z `--auto`.

### Kontynuacja rozmowy

```sh
ccam next --continue
ccam next -c --auto
ccam next -c --brief
```

`--continue` (`-c`) zamiast nowej sesji otwiera na nowym koncie ostatnią rozmowę z tego folderu, niezależnie od tego, czy oba konta współdzielą historię. Razem z `--auto` rozmowa trafia na konto z największym zapasem. Jak ccam znajduje rozmowę i ją przenosi, wyjaśnia sekcja [`--continue`](#continue) niżej.

`--brief` działa tylko z `--continue`. Zamiast wznawiać całą rozmowę, nowe konto zaczyna nową od podsumowania, które ccam pisze na podstawie poprzedniej, więc nie musi czytać jej całej od nowa ([`--brief`](#brief)).

### Przekazywanie opcji do Claude Code

```sh
ccam next -c --auto --dsp
ccam next -c --auto -- --model opus
```

`--dsp` uruchamia Claude Code z `--dangerously-skip-permissions`, tak jakby ta opcja została podana po `--`. W odróżnieniu od `ccam <name>`, które przekazuje dalej wszystko po nazwie, `ccam next` sam odczytuje swoje argumenty. Dlatego pozostałe opcje Claude Code, takie jak `--model`, podaje się po `--`, a ccam przekazuje je do `claude` bez zmian; z `--continue` przed nimi stoją argumenty `--resume`. Bez `--` ccam zatrzymuje się z komunikatem `ccam: unknown flag: --model`.

### Podgląd wyboru

```sh
ccam --dry-run next --auto
```

`--dry-run` wypisuje `→ <from> → <to>` i wiersz polecenia, który ccam by uruchomił, ale nie uruchamia Claude Code ani nie zapisuje uruchomienia, więc kolejka kont się nie przesuwa. Razem z `--continue` podaje też, którą rozmowę by kontynuował:

```console
$ ccam --dry-run next --auto --continue
→ personal → work (12% of its 5 hours used, the least)
  continuing "Fix the flaky tests" (about 182k tokens); work does not share personal's history, so Claude Code copies it into work
CLAUDE_CONFIG_DIR=/home/you/.local/share/ccam/profiles/work CCAM_PROFILE=work /usr/local/bin/claude --resume /home/you/.local/share/ccam/profiles/personal/projects/-home-you-code-app/4f1c….jsonl --fork-session
```

## Jak to działa

Przy każdym uruchomieniu ccam zapisuje jego czas w `~/.local/state/ccam/last-used/<name>`, a `ccam next` odczytuje te pliki, żeby ustalić, którego konta używano ostatnio.

1. ccam zbiera konta z działającym loginem: loginem Claude w `.credentials.json` (w systemie macOS w pęku kluczy), który nie wygasł całkowicie i którego Claude Code nie usunął. Konta z kluczem API nie mają limitów planu, więc ccam nigdy ich nie wybiera.
2. Bez `--auto` ccam wybiera konta po kolei: zaczyna od konta po ostatnio używanym i bierze następne zalogowane konto w kolejności numerów; przy `use_priority = true` – w kolejności priorytetów, a potem numerów. Z `--continue` zaczyna od konta, do którego należy rozmowa, i zostaje w jego organizacji, chyba że ustawiono `cross_org = true`.
3. Z `--auto` ccam sprawdza naraz użycie wszystkich kont, tak jak `ccam usage`, i bierze konto z największym zapasem; przy `use_priority = true` rozważa tylko konta z najniższym numerem priorytetu, które nadal mają zapas. Pomija konta na poziomie 100%, konta innej organizacji (chyba że podano `--cross-org`) i foldery zalogowane na to samo konto Claude.
4. Potem ccam uruchamia wybrane konto dokładnie tak jak `ccam <name>`: sprawdza linki konta, stosuje współdzielenie serwerów MCP, rejestruje sesję i zastępuje się procesem Claude Code ([Przełączanie kont](/features/launch)).

Strona [Jak ccam wybiera konto](/docs/account-selection) wyjaśnia krok po kroku obie zasady, ustawienia, które je zmieniają (`auto_max_usage`, `auto_strategy`, `cross_org`, `use_priority`), i to, co się dzieje, gdy żadne konto nie ma zapasu: ccam kończy pracę z kodem 75, a z `--wait` czeka na pierwszy reset.

### --continue

1. ccam szuka ostatniej rozmowy z tego folderu na wszystkich kontach: spośród plików `<session>.jsonl` w `projects/<folder>/` wybiera ten z najnowszym promptem lub odpowiedzią. Nazwa folderu to ścieżka folderu roboczego (po rozwiązaniu linków), w której każdy znak poza literą i cyfrą zamieniono na `-`, tak jak robi to Claude Code. ccam pomija sesje bez promptu i odpowiedzi, na przykład sesję, która tylko uruchomiła `/mcp`, `/usage` lub `/status`, albo pusty plik. Jeśli sesja zostawiła notatkę (przy limicie użycia lub po `/ccam:switch`, zobacz niżej) i żadna rozmowa nie ma promptu ani odpowiedzi późniejszych od niej o ponad 2 minuty, ccam bierze właśnie tę sesję; wiersze, które Claude Code zapisuje przy `/exit`, się nie liczą.
2. Konto, do którego należy rozmowa, jest kontem, z którego się przełączasz, a nowe konto ccam wybiera jak wyżej, w tej samej organizacji, chyba że ustawiono `cross_org = true` (albo podano `--cross-org` razem z `--auto`). Gdy kilka kont współdzieli tę historię, rozmowa należy do konta, którego `.claude.json` wskazuje, że prowadziło ją jako ostatnie (`lastSessionId`), a w przeciwnym razie do ostatnio używanego.
3. Jeśli nowe konto współdzieli tę historię (ten sam folder grupy), ccam uruchamia `claude --resume <session id>`, czyli dokładnie tę rozmowę (`--continue` otworzyłoby po prostu najnowszą rozmowę w folderze).
4. W przeciwnym razie uruchamia `claude --resume <the conversation's file> --fork-session`: Claude Code kopiuje całą rozmowę pod nowym identyfikatorem sesji do własnej historii nowego konta, a oryginał pozostaje bez zmian. Od tej chwili `--continue` na nowym koncie ją znajduje.
5. Jeśli nie podasz `--agent` po `--`, ccam przekazuje też agenta, którego używa rozmowa: z ustawienia `agent` w `.claude/settings.local.json` lub `.claude/settings.json` folderu albo w `settings.json` konta, a jeśli go tam nie ma, agenta wskazanego w ostatnim wierszu `agent-setting` rozmowy. Claude Code nie przywraca agenta, gdy kopiuje rozmowę (krok 4), więc kontynuowałby ją z domyślnym agentem i wszystkimi narzędziami. Gdy nowe konto nie współdzieli agentów, pluginów i ustawień starego (tych samych folderów `agents` i `plugins` oraz `settings.json`, przez grupę), ccam dodaje pod wierszem o przeniesieniu jeszcze jeden: `work does not share personal's agents, plugins and settings, so it may not have agent "reviewer" or may define it differently: the conversation may go on without that agent's tool limits`.

ccam podaje rozmiar rozmowy, bo nowe konto czyta ją całą od nowa przy pierwszej odpowiedzi. Pamięć podręczna promptów nigdy nie jest współdzielona między organizacjami, a każdy plan prywatny to osobna organizacja, więc gdy konta należą do różnych organizacji, ccam dodaje `prompt caches are not shared between organizations, so the first reply reads it all again`. Gdy stare konto jest zalogowane do serwerów MCP, do których nowe nie jest, ccam je wymienia: `work is not signed in to MCP servers that personal is signed in to: linear (sign in with /mcp there; sign-ins are not shared)`. Współdzielenie `history` w grupie pozwala uniknąć kopii i zachować jedną rozmowę, a obejmuje też punkty kontrolne, z których `/rewind` przywraca kod (`file-history/`).

### --brief

`--continue` wznawia całą rozmowę, a nowe konto czyta ją całą od nowa przy pierwszej odpowiedzi. `ccam next --continue --brief` zaczyna natomiast nową rozmowę od podsumowania starej, które ccam pisze sam, bez pytania modelu:

```console
$ ccam next --auto --continue --brief
→ personal → work (12% of its 5 hours used, the least)
  starting a new conversation with ccam's summary of "Fix the flaky tests" instead of resuming it (about 182k tokens)
  summary (6k characters): /home/you/.local/state/ccam/brief/4f1c….md
```

Podsumowanie zawiera, w tej kolejności i tylko wtedy, gdy jest coś do powiedzenia:

1. tytuł rozmowy;
2. ścieżkę do jej zapisu, żeby Claude mógł go przeszukać, gdy potrzebuje szczegółów;
3. twoją pierwszą prośbę, jeśli było ich więcej niż cztery;
4. podsumowanie, które Claude Code napisał przy ostatnim kompaktowaniu rozmowy;
5. twoje ostatnie cztery prośby, z poleceniami `!` i poleceniami z ukośnikiem w takiej postaci, w jakiej je wpisano;
6. ostatnią odpowiedź Claude;
7. listę zadań (todo);
8. 10 plików, które Claude zmienił ostatnio;
9. `git status --short --branch` folderu, do 800 znaków.

Lista zadań zachowuje najwyżej 10 pozycji: najpierw odpadają ukończone, potem kroki najbardziej odległe, więc bieżący krok i kolejne zostają. ccam skraca długie części w środku, a całe podsumowanie ma mniej niż 16 000 znaków.

ccam zapisuje je jako `~/.local/state/ccam/brief/<session>.md` z prawem odczytu tylko dla ciebie, a kolejne `--brief` usuwa podsumowania starsze niż 7 dni. Claude Code startuje z jednym promptem i dołącza wskazany w nim plik: `Read @"<the summary>", the summary ccam wrote of my earlier Claude Code conversation, which is not loaded here. Then reply with one or two sentences on where the work stands, and wait for my next message.` Prompt podany po `--` zastępuje ostatnie zdanie (`Then: <your prompt>`), a pozostałe opcje podane po `--` następują po nim.

Claude Code kończy wzmiankę na znaku `"` i ucina ją na `#`, więc gdy ścieżka podsumowania zawiera któryś z nich, ccam podaje ją względem folderu roboczego. Gdy i ta ścieżka go zawiera, prompt tylko wymienia plik, a Claude czyta go narzędziem Read, które najpierw pyta o zgodę, bo plik leży poza folderami roboczymi (w przebiegu `-p` w trybie Manual Claude Code odmawia odczytu i Claude kontynuuje bez podsumowania).

`ccam --dry-run next --continue --brief` wypisuje podsumowanie i niczego nie zapisuje. Stara rozmowa pozostaje bez zmian, a nowa wie tylko to, co zawiera podsumowanie, więc używaj `--brief`, gdy liczy się samo zadanie, a nie każdy szczegół drogi do niego. Bez `--continue` ccam zatrzymuje się z komunikatem `--brief works with --continue`; gdy nie może odczytać rozmowy albo nie znajduje w niej nic do podsumowania, zatrzymuje się i informuje, że `ccam next --continue` bez `--brief` wznowi ją w całości. [Tryb relay](#relay) i [`auto_switch`](#auto-switch) zawsze wznawiają całą rozmowę. Własną opcję `--brief` Claude Code podaje się po `--`, jak inne jego opcje.

## W Claude Code

[Plugin ccam](/docs/install#claude-code-plugin) dodaje dwa hooki (Claude Code 2.1.78 lub nowszy):

- Gdy tura zatrzyma się na limicie użycia, hook zapisuje notatkę o rozmowie i pokazuje powiadomienie na pulpicie w terminalach, które je obsługują (iTerm2, WezTerm, Windows Terminal, kitty, Ghostty): ``ccam: work hit its 5-hour limit (resets 3:45pm). `ccam next --continue` continues the conversation on another account.``

  Hook rozpoznaje każdy komunikat, który Claude Code traktuje jako limit użycia: limity 5-godzinne, tygodniowe, ogólne i limity modeli (`You've hit your session limit`, `You've hit your limit`, `You've reached your …` dla przydziału modelu), kredyty użycia i limity wydatków, a także zatrzymanie konta przez organizację.

  Gdy Claude Code zapisze odrzucone żądanie w rozmowie, hook zapisuje też, że okno jest pełne aż do resetu ([zapis limitu](/features/usage#the-limit-record)). Wyjątkiem jest zatrzymanie ustawione przez organizację, które jej administratorzy mogą zdjąć w każdej chwili. Ani krótkie dławienie po stronie serwera, ani limit liczby żądań klucza API nie są limitem użycia, więc hook je pomija, podobnie jak sesje nienadzorowane (przebiegi `-p` i sesje w tle). Gdy subagent lub agent przepływu pracy zatrzyma się na limicie użycia, liczy się to jako zatrzymanie jego sesji, nawet gdy główna rozmowa tylko na niego czeka: Claude Code zapisuje odrzucone żądanie we własnym pliku agenta w folderze `subagents` sesji, a hook odczytuje je stamtąd. Gdy kilku agentów zatrzyma się jednocześnie, sesja dostaje jedną notatkę i jedno powiadomienie.

  Od wersji 2.1.234 Claude Code czeka też w sesji i po resecie 5-godzinnego limitu sam kontynuuje pracę; powiadomienie pozwala ci zamiast tego przełączyć konto, a przy włączonym [`auto_switch`](/features/auto-switch) (Linux i macOS) ccam przełącza za ciebie, gdy inne konto ma zapas. Gdy żadne inne konto nie może przejąć rozmowy, bo żadne nie należy do tej samej organizacji Team lub Enterprise albo żadne nie jest innym planem prywatnym (przy włączonym `cross_org` może to być dowolne inne konto Claude), powiadomienie kończy się zamiast tego tekstem `You have no other personal plans, so ccam cannot move this conversation.` lub `You have no other accounts in Acme, so ccam cannot move this conversation.`
- `/ccam:switch [account]` zapisuje notatkę o rozmowie i kończy turę, zanim zostanie wysłane jakiekolwiek żądanie: wpisz `/exit`, a potem uruchom `ccam next --continue`, żeby kontynuować rozmowę na wskazanym koncie (albo na następnym). W sesji, która nie ma jeszcze rozmowy, polecenie informuje, że nie ma czego kontynuować. Działa tylko wtedy, gdy wpiszesz je ręcznie: od wersji 0.3.2 pluginu Claude nie może uruchomić `/ccam:switch`, a zadanie zaplanowane przez Claude (CronCreate, ScheduleWakeup lub `.claude/scheduled_tasks.json`) przekazuje je Claude jako zwykły tekst.

  Gdy wskazane konto jest spoza organizacji rozmowy (miejsce w innej organizacji Team lub Enterprise, plan prywatny zamiast miejsca lub odwrotnie albo konto z kluczem API po którejkolwiek stronie), `ccam next --continue` najpierw pyta, bez względu na `cross_org`: `ccam: /ccam:switch named home, a personal plan, but this conversation is on work, a Claude Team seat in Acme. Move it to home? [y/N]`. Tak samo pyta, zanim przeniesie rozmowę na konto, które wybrał sam, gdy nie wskazano żadnego (`cross_org = true` pozwala mu sięgnąć do innej organizacji): `ccam: the account picked for /ccam:switch is home, a personal plan, …`. Rozmowę przenosi tylko odpowiedź `y` lub `yes`; w systemach Linux i macOS ccam najpierw odrzuca klawisze wciśnięte przed pytaniem. Każda inna odpowiedź albo brak terminala, w którym można zapytać, zostawia rozmowę i notatkę tam, gdzie są: ``the conversation stays on work, a Claude Team seat in Acme: it moves to home, a personal plan, only when you answer yes on a terminal. `ccam next --continue` asks again, and `ccam work --resume <session id>` continues it as work`` (po automatycznym wyborze `ccam next --continue` wybiera ponownie). Tak jak przy automatycznych wyborach, konto, którego organizacji ccam nie potrafi ustalić, pasuje do każdej.

Notatka trafia do `~/.local/state/ccam/handoff/<account>/<session>.json`, po jednym pliku na sesję, więc dwie sesje jednego konta nigdy nie nadpisują sobie notatek. ccam przechowuje ją przez 12 godzin i używa raz, tuż przed startem następnej sesji; nieudane uruchomienie zostawia ją na kolejną próbę. Należy do folderu, w którym sesja się zaczęła, nawet po `cd` w powłoce Claude Code. `ccam rename` aktualizuje zapisane w niej nazwy; jeśli wskazane w niej konto zostało w międzyczasie usunięte, ccam o tym informuje i wybiera konto jak zwykle.

### Tryb relay

Przy `relay = true` na początku `config.toml` ccam działa dalej obok sesji interaktywnych, zamiast zastępować się procesem Claude Code, a po `/ccam:switch` sam kontynuuje rozmowę tej sesji (na notatkę zostawioną przez inną sesję nie reaguje): hook kończy Claude Code, a ccam uruchamia `ccam next --continue` z notatką tej sesji. Gdy nie wskazano konta, wybiera to z największym zapasem, z uwzględnieniem modelu rozmowy, a jeśli `cross_org = true` pozwala, by było to konto innej organizacji, zadaje opisane wyżej pytanie, zanim przeniesie tam rozmowę. W systemie Windows hook nie może zakończyć Claude Code: wpisz `/exit`, a ccam kontynuuje rozmowę. Hook nie kończy Claude Code także wtedy, gdy wskazane konto jest spoza organizacji rozmowy: wyświetla `ccam: type /exit; ccam then asks whether to continue this conversation on home, a personal plan (work is a Claude Team seat in Acme).`, a ccam zadaje opisane wyżej pytanie, gdy wpiszesz `/exit`. Kosztuje to jeden czekający proces ccam na sesję, dlatego tryb relay jest domyślnie wyłączony.

Sesja przekazana w trybie relay zachowuje to, czego samo wznowienie rozmowy nie przywraca: opcje takie jak `--add-dir`, `--mcp-config`, listy narzędzi, `--settings`, `--plugin-dir` i opcje promptu systemowego, tryb uprawnień rozmowy, poziom wysiłku sesji i agenta, którego używa rozmowa (zobacz [`--continue`](#continue)). `--model` i `--name` przywraca z rozmowy sam Claude Code. Wszystko inne (`--worktree`, `--debug`, `--remote-control`, opcje, których ccam nie zna) ccam wymienia w komunikacie `ccam: not carried over: …`. Przy przełączeniu ccam nigdy nie pyta o współdzieloną historię, a to, co wpiszesz w jego trakcie, przepada; jedyne pytanie pada przed przeniesieniem na konto innej organizacji.

Tryb relay kontynuuje rozmowę tylko wtedy, gdy Claude Code zakończył się tak, jak poprosiło o to `/ccam:switch`. Nie kontynuuje jej, gdy najpierw wpiszesz `/exit`, naciśniesz Ctrl+C w trakcie zamykania albo ccam dostanie sygnał rozłączenia lub inny sygnał, ani wtedy, gdy terminala już nie ma. Notatka zostaje wtedy na miejscu, a `ccam next --continue` kontynuuje rozmowę później. Sesji uruchomionej w trybie relay starszej wersji ccam ani sesji nienadzorowanej (przebiegi `-p` i sesje w tle) hook nie kończy; zamiast tego wyświetla komunikat o `/exit`. `claude remote-control` działa bez trybu relay.

### `auto_switch`

Przy `auto_switch = true` na początku `config.toml` (Linux i macOS) ccam sam przenosi rozmowę, gdy Claude Code zatrzyma sesję interaktywną na limicie użycia, a inne konto tego samego rodzaju ma zapas: hook pluginu kończy Claude Code, a ccam kontynuuje rozmowę na tamtym koncie tak, jak robi to [tryb relay](#relay) po `/ccam:switch`. Funkcja jest domyślnie wyłączona i eksperymentalna, a jej włączenie może naruszać [warunki twojego planu](/features/auto-switch#anthropic-s-terms). Jak ją włączyć, kiedy przenosi sesję, ile kosztuje przeniesienie, czego nigdy nie robi i co mówią warunki Anthropic, wyjaśnia strona [Automatyczne przełączanie kont](/features/auto-switch).

## Ponowne uruchomienie po osiągnięciu limitu

`ccam next` służy do sesji interaktywnej, która się zatrzymała. Przebieg nieinteraktywny, czyli `claude -p` w skrypcie albo w zaplanowanym zadaniu, nie może na ciebie czekać, więc `--fallback` przed nazwą konta pozwala ccam przełączyć konto za niego:

```sh
ccam --fallback work -p "fix the failing tests" --output-format json
ccam --fallback -p "summarise" < notes.txt
ccam run --fallback work -p "review the diff"
```

Bez nazwy konta, jak w drugim wierszu, pierwsza próba działa na koncie folderu albo na koncie domyślnym. `ccam run --fallback work` to długa forma `ccam --fallback work`.

```console
$ ccam --fallback personal -p "summarise" < notes.txt
ccam: personal reached its usage limit; running the command again as work
Summary: …
```

1. `--fallback` działa tylko razem z `-p` lub `--print`; w przeciwnym razie ccam zatrzymuje się i odsyła do `ccam next --auto --continue`.
2. ccam odczytuje standardowe wejście z potoku raz, do 10 MiB, i przekazuje je każdej próbie. Tak jak Claude Code, czeka najwyżej 3 sekundy, aż dane zaczną napływać (z wyjątkiem `--input-format stream-json`); jeśli potok pozostaje otwarty, ale nic nie wysyła, przebieg nie dostaje danych wejściowych, a ccam odnotowuje to na standardowym wyjściu błędów.
3. ccam uruchamia `claude` jako proces potomny zamiast przez `exec`, wstrzymuje jego standardowe wyjście, a standardowe wyjście błędów przepuszcza na bieżąco.
4. Gdy `claude` zakończy się kodem 0 albo zawiedzie z innego powodu, ccam przekazuje dalej bez zmian wstrzymane wyjście i kod wyjścia. Tak samo jest z przebiegiem zakończonym sygnałem (kod wyjścia powyżej 128): ktoś poprosił o jego zatrzymanie, więc ccam nie uruchamia go ponownie.
5. ccam uznaje błąd za limit użycia, gdy wskazuje na to komunikat Claude Code (dowolny z komunikatów o limicie użycia, które zna [hook](#inside-claude-code), także wewnątrz wyjścia `--output-format json` lub `stream-json`) albo gdy użycie konta pokazuje okno 5-godzinne, tygodniowe lub okno modelu z `--model` na poziomie 100% (z uwzględnieniem zapisu limitu).
6. Wtedy ccam odrzuca wyjście tej próby i uruchamia to samo polecenie na innym zalogowanym koncie: najpierw na tym, które wybrałoby `--auto` ([jak](/docs/account-selection#choosing-by-usage)), potem na kontach, których użycia nie da się sprawdzić, w kolejności numerów (przy `use_priority = true` najpierw według priorytetu). ccam pomija konta na poziomie 100%, nigdy nie próbuje kont logujących się kluczem API i każdego konta próbuje najwyżej raz.
7. Gdy wśród argumentów jest `-c`, `--continue`, `-r` lub `--resume`, ccam próbuje tylko kont z tej samej grupy historii, żeby dało się znaleźć rozmowę.
8. ccam próbuje tylko kont z tej samej organizacji, tak jak przy `--auto` (`cross_org = true` znosi to ograniczenie).

Następne konto ccam wybiera według tych samych zasad co `--auto` (`auto_max_usage`, `auto_strategy`, okno modelu z `--model`). Gdy nie zostaje już żadne konto, ccam wypisuje wyjście ostatniej próby, informuje, że żadne zalogowane konto nie ma już zapasu, i kończy pracę z kodem 75. Z `--wait` przed nazwą konta (`ccam --fallback --wait=2h work -p …`) czeka zamiast tego na reset pierwszego konta, a potem może ponownie spróbować każdego konta; zawsze najpierw odczekuje co najmniej raz, żeby konto, które dopiero co trafiło na limit, nie zostało od razu uruchomione ponownie. Podany czas ogranicza łączny czas czekania całego przebiegu, a nie każdego oczekiwania z osobna. Zapis ze spacją (`--wait 30m`) ccam odrzuca z tą samą podpowiedzią co w `ccam next`. Początkowe `--` przed argumentami Claude Code działa tak jak przy każdym uruchomieniu (`ccam --fallback work -- -p …`). `ccam --dry-run --fallback work -p …` wypisuje polecenie pierwszej próby.

ccam nie przełącza samoczynnie sesji interaktywnych, chyba że włączysz [`auto_switch`](/features/auto-switch). Po `ccam statusline install` pasek stanu dopisuje `→ ccam next --auto --continue`, gdy 5-godzinne lub tygodniowe użycie osiągnie 90%, chyba że opakowuje twoje własne polecenie paska stanu ([Użycie wszystkich kont](/features/usage)).

## Bezpieczeństwo i przypadki brzegowe

- ccam nigdy nie wybiera kont bez loginu. Gdy nie ma innego zalogowanego konta, samo `ccam next` zatrzymuje się z komunikatem `no logged-in account other than <name>`.
- Z `--continue`, gdy w folderze nie ma rozmowy: `no account has a conversation in <folder> to continue`.
- Z `--auto`, gdy zasada organizacji nie zostawia żadnego konta: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.
- Z `--auto`, gdy nie ma żadnego zalogowanego konta: `no logged-in account to pick`. Gdy każde konto jest pełne albo jego użycie jest nieznane: `` no account with known usage and headroom (see `ccam usage`) ``. Oba przypadki kończą się kodem wyjścia 75.
- `--max-usage`, `--strategy`, `--wait` i `--cross-org` działają tylko z `--auto`, a wartość spoza zakresu 1-100 lub nieznana strategia zostaje odrzucona.
- Rozwidlenie (fork) kopiuje rozmowę, ale nie pozostały stan konta: punkty kontrolne z `file-history/` pierwotnego konta nie są przenoszone, chyba że historia jest współdzielona.
- `--auto` wysyła żądania sieciowe nawet z `--dry-run`. Tylko odczytuje dane i nigdy nie zapisuje plików z tokenami.
- Wybrane konto uruchamia się tą samą ścieżką co `ccam <name>`, więc obowiązują te same sprawdzenia, łącznie z ostrzeżeniem, gdy w tym folderze działa już inna sesja Claude Code współdzieląca tę samą historię.
- ccam zapisuje `last-used` tylko wtedy, gdy Claude Code faktycznie wystartuje. `--dry-run` go nie zmienia, więc próbne uruchomienie nie przesuwa kolejki kont.
- `--fallback` wstrzymuje standardowe wyjście do końca próby, więc wyjście strumieniowe, takie jak `--output-format stream-json`, dociera w całości na końcu. Klient, który przesyła strumieniem wejście `stream-json` i przed wysłaniem kolejnych danych czeka na odpowiedzi, nie może korzystać z `--fallback`. Pliki zmienione przez pierwszą próbę przed trafieniem na limit pozostają zmienione; następna próba zaczyna prompt od nowa.

## Powiązane

- [Jak ccam wybiera konto](/docs/account-selection)
- [Automatyczne przełączanie kont](/features/auto-switch)
- [Użycie wszystkich kont](/features/usage)
- [Współdzielenie między kontami](/features/share)
- [Co zrobić, gdy Claude Code osiągnie limit użycia](/guides/usage-limit-workflow)
