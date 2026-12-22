---
title: "Przełączanie kont Claude Code: ccam i inne narzędzia"
description: "Jak ccam wypada na tle claude-swap, CCS, clausona, clauth, CAAM, cux i innych narzędzi do przełączania kont Claude Code i które podejście do czego pasuje."
updated: 2026-12-22
order: 2
translation: machine
sourceHash: "a67314a8758c"
---

Narzędzia do przełączania kont Claude Code działają na jeden z dwóch sposobów. Większość podmienia login w jedynym folderze `~/.claude`, więc naraz aktywne jest tylko jedno konto. Inne, w tym ccam, dają każdemu kontu własny folder przez `CLAUDE_CONFIG_DIR`, więc wszystkie konta pozostają zalogowane i kilka może działać jednocześnie. ccam dodaje do tego współdzielone ustawienia i serwery MCP oraz kontynuację rozmowy w folderze innego konta.

## Podmiana loginu czy osobne foldery?

**Podmiana loginu** zachowuje jeden zestaw ustawień, serwerów MCP i historii, bo folder jest tylko jeden. Przełączanie jest szybkie, a działająca sesja może przejąć nowy login. Naraz aktywne jest jednak tylko jedno konto, i to we wszystkich terminalach i edytorach jednocześnie.

Żeby podmienić login, narzędzie przechowuje kopię loginu każdego pozostałego konta i wstawia ją na miejsce bieżącego. Claude Code przy każdym odnowieniu loginu wymienia w nim token odświeżania, więc każdą zapisaną kopię trzeba synchronizować z działającymi sesjami. Wylogowane konta i konieczność ponownego `/login` po przełączeniu to jedne z problemów, które te projekty poprawiają najczęściej.

**Osobne foldery** to sposób, który [opisuje dokumentacja Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Każde konto pozostaje zalogowane, a sesję służbową i prywatną możesz uruchomić równolegle. Każdy login zostaje we własnym folderze, gdzie Claude Code odnawia go jak zwykle. Ceną jest to, że każdy folder zaczyna z własnymi ustawieniami, serwerami MCP i historią, chyba że jakieś narzędzie je współdzieli.

## Porównanie narzędzi

Dane pochodzą z dokumentacji i kodu źródłowego każdego projektu według stanu na 2026-10-20 (clausona: v0.12.0-beta). „Nieudokumentowane” oznacza, że projekt o tym nie pisze, a nie że funkcji brakuje.

| Narzędzie | Podejście | Kilka kont naraz | Użycie 5-godzinne i tygodniowe | Po osiągnięciu limitu | Platformy |
| --- | --- | --- | --- | --- | --- |
| ccam | Osobne foldery | Tak | Tak, `ccam usage` | Powiadomienie w sesji; `ccam next --auto --continue` lub `/ccam:switch` przenosi rozmowę na konto z największym zapasem, ze współdzieloną historią lub bez niej; opcjonalny `auto_switch` (Linux, macOS) przenosi ją sam; `ccam --fallback` uruchamia ponownie zadania `-p`; `ccam pick` rozdziela workery między konta | Linux, macOS, Windows |
| [claude-swap](https://github.com/realiti4/claude-swap) | Podmienia login; osobne foldery z `cswap run` | Tak, z `cswap run` | Tak | `cswap auto` podmienia login po przekroczeniu progu; działająca sesja trwa dalej | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Osobne foldery | Tak | Częściowo | Pule kont przekazują żądania do następnego konta przez lokalne proxy | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Osobne foldery | Tak | Tak | Trasy przed każdym uruchomieniem wybierają konto z dostępnym limitem, mogą czekać na reset i przydzielają workerom różne konta | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Podmienia login; osobne foldery z `clauth start` | Tak, z `clauth start` | Tak | Przełącza kolejno po łańcuchu kont zapasowych | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Podmienia login albo używa izolowanych profili | Tak, z izolowanymi profilami | Tak | `caam run` ponawia nieinteraktywne polecenia na innym koncie | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Podmienia login i opakowuje `claude` | Nie, jedno aktywne konto | Tak | Podmienia login i wznawia tę samą rozmowę | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Podmienia login | Nie | Tak | Opcjonalne przełączenie po przekroczeniu progu | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Podmienia login | Nie | Tak | Opcjonalne przełączenie przy 100% | macOS |

ccswap to fork claude-swap, który zarządza też loginami Codex. [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) i [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) również dają każdemu kontu własny folder. Kilka z tych narzędzi obsługuje też innych agentów programistycznych, takich jak Codex czy Gemini.

## Jak są zbudowane

| Narzędzie | Język | Podczas działania Claude Code | Kopiuje loginy między miejscami | Co konta mogą współdzielić |
| --- | --- | --- | --- | --- |
| ccam | Go, jeden statyczny plik binarny | Domyślnie nic: ccam zastępuje się procesem `claude` (w systemie Windows, gdzie to niemożliwe, czeka na zakończenie Claude Code); z włączonym `relay` lub `auto_switch` ccam działa dalej obok sesji interaktywnych | Nie | Grupy: każda określa współdzielone elementy i swoje konta; konto może należeć do kilku grup |
| claude-swap | Python 3.12+, instalowany przez uv lub pipx | Nic przy `cswap run`; `cswap auto` i aplikacja na pasku menu działają dalej | Tak, gdy podmienia login | Przy `cswap run`: ustawienia, `CLAUDE.md` i rozszerzenia razem, historia opcjonalnie; serwery MCP kopiowane przy każdym uruchomieniu |
| CCS | Node.js 18+ lub Bun | CCS pozostaje procesem nadrzędnym; pule dodają lokalne proxy | Nie dla własnych folderów kont; pule mają własne loginy | Współdzielone albo lokalne, osobno dla każdego konta, historia w grupach kontekstu; serwery MCP kopiowane |
| clausona | TypeScript, Node.js 20+ | Zwykłe `claude` przechodzi przez funkcję powłoki; `clausona run` zostawia Node jako proces nadrzędny; po każdym zakończeniu działa w tle proces Node | Nie, ale sam odnawia tokeny nieużywanych kont, żeby odczytać ich użycie | Wszystko poza plikami należącymi do konta, z jednego konta głównego; historia opcjonalnie; serwery dodane przez `claude mcp add` nie są współdzielone |
| clauth | Rust | clauth pozostaje procesem nadrzędnym | Tak, gdy podmienia login | Całe `~/.claude` albo nic |
| CAAM | Go | Zależy od trybu; opcjonalny demon | Tak, w trybie sejfu | Zależy od trybu; serwery MCP kopiowane przy każdym uruchomieniu |
| cux | Go | Wrapper pozostaje wokół `claude` | Tak | Wszystko: jeden folder |
| CCSwitcher, Claude Switcher | Aplikacje macOS (Swift, Python) | Aplikacja na pasku menu | Tak | Wszystko: jeden folder |

## Mocne strony ccam

### Loginy zostają tam, gdzie zapisał je Claude Code

ccam nigdy nie kopiuje loginu Claude z jednego miejsca w drugie. Login każdego konta zostaje we własnym folderze, a w systemie macOS w osobnym elemencie pęku kluczy tego folderu, i odnawia go sam Claude Code. Nie ma zapisanej kopii, która mogłaby się rozsynchronizować. Istniejący `~/.claude` zarejestrowany przez `ccam import` zachowuje element pęku kluczy, którego używa zwykłe `claude`, więc pozostaje zalogowany bez względu na sposób uruchomienia.

ccam odnawia wygasły token tylko w panelu i przez `ccam usage --refresh`. Dla loginu w pęku kluczy macOS na chwilę uruchamia Claude Code i każe mu odnowić token. Każdy inny login odnawia sam: najpierw zakłada blokadę. Nie odnawia tokena, gdy konto działa, niezależnie od tego, jak uruchomiono Claude Code (także w sesjach w tle i ich demonie), ani gdy sam Claude Code właśnie odnawia ten login, więc nigdy nie wymienia tokena, którego używa działająca sesja.

### Domyślnie nic nie działa między tobą a Claude Code

ccam czyta jeden plik, sprawdza swoje linki i zastępuje się procesem `claude` (`exec`). Domyślnie w trakcie pracy nie działa żaden proces ccam, wrapper, proxy ani demon: standardowe wejście, sygnały i kod wyjścia należą do Claude Code, a jego żądania trafiają prosto do Anthropic. Windows nie potrafi zastąpić procesu, więc tam ccam uruchamia Claude Code w tej samej konsoli i czeka na jego kod wyjścia, nie robiąc nic więcej. Przy `relay = true` lub `auto_switch = true` ccam w ten sam sposób działa dalej obok sesji interaktywnych, żeby móc kontynuować rozmowę na innym koncie; żądania Claude Code nadal trafiają prosto do Anthropic.

Takie uruchomienie konta dodaje około 4 ms, poniżej 6 ms w 95. percentylu, przy szczytowym zużyciu pamięci 8 MB ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) z hyperfine, 300 uruchomień). Na tym samym laptopie samo uruchomienie interpretera Pythona trwa 13 ms, a Node.js 31 ms, zanim program cokolwiek zrobi.

### Grupy decydują, co jest współdzielone

Serwery MCP, `settings.json`, `CLAUDE.md`, rozszerzenia (agenci, polecenia, skille, pluginy) i historia rozmów to pięć osobnych elementów. Grupa określa, które elementy współdzieli i jakie konta do niej należą, więc dwa konta służbowe mogą współdzielić historię w grupie `work`, konto prywatne zachowuje własną, a wszystkie trzy korzystają z tych samych serwerów MCP przez `default`. `ccam group set work --add memory` aktualizuje wszystkie konta w grupie w jednym planie; [panel](/features/dashboard) robi to samo za pomocą pól wyboru i wyszarza element, który konto dostaje już z innej grupy.

- ccam przekazuje serwery MCP przy uruchomieniu przez `--mcp-config`, więc domyślnie uruchomienie nigdy nie dotyka `.claude.json`, pliku, który Claude Code zapisuje od nowa w trakcie działania. ccam zapisuje w nim tylko w krokach, które to zapowiadają, pod blokadą Claude Code i z kopią zapasową: dla Remote Control po zapytaniu, gdy konto opuszcza współdzielenie MCP lub do niego wraca, oraz przy `ccam mcp import`. `ccam mcp add` dodaje serwer raz, dla całej grupy.
- Pozostałe elementy to linki do folderu grupy, więc zmiana wprowadzona na jednym koncie od razu pojawia się na pozostałych. Przy uruchomieniu ccam niczego nie kopiuje.
- Loginy, `.claude.json` i stan działających sesji nigdy nie są współdzielone.

### Każda zmiana jest najpierw pokazana i ma kopię zapasową

`ccam group` i `ccam migrate` wypisują plan i pytają, zanim cokolwiek przeniosą. Gdy plik konta różni się od kopii grupy, wybierasz: zachować wersję grupy, użyć swojej albo scalić JSON; wewnątrz folderów zostaje kopia grupy, a plan wymienia pliki, które się różnią. Oryginały trafiają do `.ccam-backup/<time>/`, a usunięte konto zostaje wylogowane i jego folder trafia do kosza. ccam podmienia pliki jedną operacją zmiany nazwy, więc przerwany zapis zostawia stary plik. `--dry-run` pokazuje, co zrobiłoby uruchomienie, współdzielenie, kopiowanie konfiguracji, skróty, aktualizacje i naprawy. `ccam doctor --fix` naprawia zepsute linki i uprawnienia.

### Ta sama rozmowa na następnym koncie

`ccam next --auto --continue` pyta naraz wszystkie konta o użycie, otwiera to z największym zapasem i kontynuuje rozmowę. Przy współdzielonej historii to ta sama rozmowa; bez niej Claude Code kopiuje ją na nowe konto (`--resume <file> --fork-session`), a ccam podaje, ile tokenów pierwsza odpowiedź przeczyta ponownie.

Gdy limit zatrzyma sesję, hook pluginu ccam pokazuje powiadomienie, a `/ccam:switch` przekazuje rozmowę dalej. Domyślnie to ty decydujesz, kiedy przełączyć konto. Z włączonym `auto_switch` (Linux, macOS) ccam sam przenosi sesję, ale dopiero gdy Claude Code zatrzyma ją na limicie, i tylko na konto tego samego rodzaju co to, które opuszcza: na inne miejsce w tej samej organizacji albo na inny plan prywatny ([szczegóły](/features/auto-switch)).

Nic nie śledzi twojego użycia w tle, a automatyczne wybory domyślnie nigdy nie przenoszą pracy z organizacji Team lub Enterprise ani do niej, więc firmowa rozmowa nie trafi przypadkiem na prywatne konto. Gdy konto dojdzie do 90%, pasek stanu podpowiada to polecenie.

Skrypty nie mogą na ciebie czekać, więc `ccam --fallback work -p "…"` przełącza za nie: gdy konto osiągnie limit, to samo polecenie uruchamia się ponownie na koncie z największym zapasem, a na wyjście trafia tylko wynik przebiegu, który się zakończył. Błąd niezwiązany z limitem użycia ccam przekazuje bez zmian. Równoległym workerom `ccam pick` przydziela różne konta z zapasem, a oba polecenia kończą się kodem 75, gdy żadne konto nie ma już zapasu.

### Właściwe konto w każdym folderze

`ccam folder work ~/code/company` sprawia, że każde uruchomienie bez nazwy konta w tym folderze używa `work`, a pozostałe projekty nadal korzystają z konta domyślnego. To ustawienie znajduje się w tym samym `config.toml`, który czyta każde uruchomienie, więc nie kosztuje dodatkowego czasu.

### Jeden plik binarny, sprawdzane pobrania

ccam to statyczny plik binarny o rozmiarze około 10 MB dla systemów Linux, macOS i Windows, który nie wymaga instalowania żadnego środowiska uruchomieniowego. Skrypty instalacyjne (`install.sh`, `install.ps1`) i `ccam update` porównują każdy pobrany plik z sumami kontrolnymi SHA-256 wydania, a ccam nigdy nie aktualizuje się bez pytania. Nie ma telemetrii: wysyła tylko zapytania do Anthropic o użycie twoich kont (równolegle, z limitem czasu 3 sekund i 60-sekundową pamięcią podręczną), przy otwarciu panelu sprawdza na GitHub, czy jest nowsze wydanie, i pobiera to, o co poprosisz. Przy `usage_source = "claude"` nawet zapytania o użycie przechodzą przez Claude Code, a ccam nie wysyła żadnego tokena.

## W czym inne narzędzia robią więcej

- claude-swap, clauth, cux, CAAM i CCSwitcher potrafią same przełączyć działającą sesję interaktywną, gdy konto przekroczy próg użycia. ccam przełącza przebiegi `-p` przez `--fallback`, a sesję interaktywną przenosi sam tylko z włączonym `auto_switch` (Linux, macOS) i dopiero wtedy, gdy Claude Code zatrzyma ją na limicie; w pozostałych przypadkach przenosisz ją ty, z pomocą powiadomienia przy limicie i `/ccam:switch`.
- W systemie Windows bez Trybu dewelopera ccam współdzieli foldery, ale nie pojedyncze pliki, takie jak `settings.json` (pierwsze `ccam add` współdzieli wtedy tylko serwery MCP i rozszerzenia); claude-swap i CCS w takiej sytuacji je kopiują.
- CCSwitcher, Claude Switcher i claude-swap pokazują użycie na pasku menu macOS.
- CCS, clausona, CAAM, clauth, ccswap i Claude Switcher zarządzają też Codex i innymi agentami programistycznymi.
- clausona potrafi też włączać i wyłączać rozszerzenia osobno dla każdego konta (`ccam ext` w ccam tylko je pokazuje), sama liczy lokalny koszt tokenów (ccam zostawia to [ccusage](https://ccusage.com): `ccam ccusage`) i dostarcza pluginy Claude Code, które uruchamiają całe floty workerów w tmux i innych terminalach.
- CAAM, CCSwitcher i Claude Switcher instaluje się przez Homebrew, a clauth i CAAM podpisują sumy kontrolne swoich wydań. ccam instaluje się własnym skryptem, z pakietu `.deb` albo przez `go install`, a sumy kontrolne sprawdza bez podpisu.

## Co wybrać?

Wybierz narzędzie, które podmienia login, jeśli używasz jednego konta naraz albo chcesz, żeby działająca sesja zmieniała konto bez ponownego uruchamiania, nawet zanim osiągnie limit. Wybierz ccam, jeśli pracujesz w systemie Linux, macOS lub Windows i chcesz mieć konta działające równolegle, jedną wspólną konfigurację i tę samą rozmowę na następnym koncie. Domyślnie obok Claude Code nie działa wtedy nic więcej. Jeśli niczego nie musisz współdzielić, wystarczą [zwykłe aliasy powłoki](/compare/aliases).

Czy wolno ci używać więcej niż jednego konta, zależy od warunków, które obowiązują każde z nich. Przeczytaj je, zanim zaczniesz.

**Miejsca w planach Team i Enterprise.** Automatyczny wybór konta (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, klawisz `n` w panelu oraz, jeśli go włączysz, [`auto_switch`](/features/auto-switch)) przełącza też między miejscami w tej samej organizacji Claude Team lub Enterprise, co może naruszać warunki Anthropic. Zanim zaczniesz na nim polegać, przeczytaj [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) i skonsultuj to ze swoją organizacją i z Anthropic.
