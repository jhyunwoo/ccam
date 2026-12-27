---
title: "Przełączanie kont Claude Code: ccam i inne narzędzia"
description: "ccam w porównaniu z Paradev, claude-swap, CCS, clausona, clauth, CAAM, cux i innymi przełącznikami kont Claude Code: funkcje, cena, szybkość, zastosowania."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "3ca94f6b28a7"
---

Narzędzia do przełączania kont Claude Code działają na jeden z dwóch sposobów. Większość podmienia login w jedynym folderze `~/.claude`, więc naraz aktywne jest tylko jedno konto. Inne, w tym ccam, dają każdemu kontu własny folder przez `CLAUDE_CONFIG_DIR`, więc wszystkie konta pozostają zalogowane i kilka może działać jednocześnie. ccam dodaje do tego współdzielone ustawienia i serwery MCP oraz kontynuację rozmowy w folderze innego konta. Paradev to aplikacja desktopowa do uruchamiania wielu agentów programistycznych, w której przełączanie kont jest jedną z funkcji.

Krótko: ccam pasuje najlepiej, jeśli używasz Claude Code w terminalu z kilkoma kontami i chcesz narzędzia darmowego, bez rejestracji i domyślnie bez niczego, co działa obok. Paradev pasuje lepiej, jeśli chcesz jednej aplikacji do Claude Code, Codex i innych agentów. Narzędzie podmieniające login pasuje, gdy działająca sesja ma zmienić konto, zanim osiągnie limit. Szczegóły są w sekcji [Co wybrać?](#which-one-fits).

## Podmiana loginu czy osobne foldery?

**Podmiana loginu** zachowuje jeden zestaw ustawień, serwerów MCP i historii, bo folder jest tylko jeden. Przełączanie jest szybkie, a działająca sesja może przejąć nowy login, choć najnowsze wersje Claude Code mogą wstrzymać tę sesję, dopóki nie potwierdzisz zmiany konta. Naraz aktywne jest jednak tylko jedno konto, i to we wszystkich terminalach i edytorach jednocześnie.

Żeby podmienić login, narzędzie przechowuje kopię loginu każdego pozostałego konta i wstawia ją na miejsce bieżącego. Claude Code przy każdym odnowieniu loginu wymienia w nim token odświeżania, więc każdą zapisaną kopię trzeba synchronizować z działającymi sesjami. Wylogowane konta i konieczność ponownego `/login` po przełączeniu to jedne z problemów, które te projekty poprawiają najczęściej.

**Osobne foldery** to sposób, który [opisuje dokumentacja Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Każde konto pozostaje zalogowane, a sesję służbową i prywatną możesz uruchomić równolegle. Każdy login zostaje we własnym folderze, gdzie Claude Code odnawia go jak zwykle. Ceną jest to, że każdy folder zaczyna z własnymi ustawieniami, serwerami MCP i historią, chyba że jakieś narzędzie je współdzieli.

## Porównanie narzędzi

Dane pochodzą z dokumentacji i kodu źródłowego każdego projektu według stanu na 2026-12-26. Żadnego z pozostałych narzędzi nie zainstalowano ani nie uruchomiono na potrzeby tej strony.

| Narzędzie | Podejście | Kilka kont naraz | Użycie 5-godzinne i tygodniowe | Po osiągnięciu limitu | Platformy |
| --- | --- | --- | --- | --- | --- |
| ccam | Osobne foldery | Tak | Tak, `ccam usage` | Powiadomienie na pulpicie, z pluginem ccam; `ccam next --auto --continue` przenosi rozmowę na konto z największym zapasem, ze współdzieloną historią lub bez niej; `/ccam:switch` przekazuje ją na wskazane konto albo na następne; opcjonalny `auto_switch` (Linux, macOS) przenosi ją sam; `ccam --fallback` uruchamia ponownie zadania `-p`; `ccam pick` rozdziela workery między konta | Linux, macOS, Windows |
| [Paradev](https://paradev.com) | Aplikacja desktopowa; folder na konto albo loginy w routerze Paradev | Tak | Tak, w aplikacji | Konta Local: nowi agenci startują na pierwszym koncie z zapasem według twojej kolejności, a w zatrzymanym czacie wybierasz **Switch account**; konta Managed: router próbuje je po kolei | macOS; Linux (eksperymentalnie) |
| [claude-swap](https://github.com/realiti4/claude-swap) | Podmienia login; osobne foldery z `cswap run` | Tak, z `cswap run` | Tak | `cswap auto` podmienia login po przekroczeniu progu (domyślnie 90%); działająca sesja trwa dalej po twoim potwierdzeniu albo bez pytania, jeśli wyłączysz to sprawdzenie | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Osobne foldery; lokalne proxy dla kont w puli | Tak | Częściowo: aplikacja na pasku menu macOS; dla kont proxy także polecenie i panel w przeglądarce | Konta dodane do proxy przejmują pracę od siebie nawzajem; konta z własnym folderem nie | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Osobne foldery | Tak | Tak | Trasy przed uruchomieniem `clausona run` wybierają konto z dostępnym limitem, mogą czekać na reset i przydzielają workerom różne konta; działająca sesja zostaje | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Podmienia login; osobne foldery z `clauth start` | Tak, z `clauth start` | Tak | Opcjonalny łańcuch kont zapasowych, który przełącza tuż przed limitem, dopóki działa jego aplikacja terminalowa lub demon | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Podmienia login albo używa izolowanych profili | Tak, z izolowanymi profilami | Tak | `caam run` ponawia nieinteraktywne polecenia na innym koncie | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Podmienia login i opakowuje `claude` | Nie, jedno aktywne konto | Tak | Podmienia login, uruchamia ponownie Claude Code i wznawia tę samą rozmowę | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Podmienia login | Nie | Tak | Opcjonalne przełączenie po przekroczeniu progu | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Podmienia login | Nie | Tak | Opcjonalne przełączenie przy 100% | macOS |

ccswap to fork claude-swap, który zarządza też loginami Codex. [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) i [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) również dają każdemu kontu własny folder. Kilka z tych narzędzi obsługuje też innych agentów programistycznych, takich jak Codex czy Gemini.

## Cena i licencja

| Narzędzie | Cena | Licencja | Rejestracja u twórcy |
| --- | --- | --- | --- |
| ccam | Za darmo, każda funkcja | MIT | Nie |
| Paradev | Plan Free: aplikacja desktopowa, wiersz poleceń i lokalne przestrzenie robocze, z kilkoma kontami. [Plany płatne](https://paradev.com/pricing): Pro $20 za użytkownika miesięcznie ($16 przy rozliczeniu rocznym) dodaje zdalny dostęp, aplikacje na telefon, automatyzacje i przestrzenie robocze w chmurze; Team $60 ($54 przy rozliczeniu rocznym); Ultra $200; Enterprise na zapytanie | MIT | Tak, przez GitHub lub Google, także w planie Free |
| claude-swap, CCS, clausona, clauth, CCSwitcher | Za darmo | MIT | Nie |
| CAAM | Za darmo | MIT z dodatkową klauzulą, która nie przyznaje żadnych praw OpenAI ani Anthropic | Nie |
| cux | Za darmo | GPL-3.0 | Nie |
| Claude Switcher | Za darmo | MIT według README; repozytorium nie ma pliku licencji | Nie |

Subskrypcje Claude opłacasz Anthropic w każdym przypadku. Żadne narzędzie z tej strony nie obejmuje użycia Claude.

## Funkcja po funkcji

„–” oznacza, że ani dokumentacja, ani kod źródłowy nie wskazują tej funkcji. Warunki podano w komórce.

| Funkcja | ccam | Paradev | claude-swap | CCS | clausona | clauth | CAAM | cux | CCSwitcher | Claude Switcher |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Kilka kont naraz | Tak | Tak | Tak | Tak | Tak | Tak | Tak | Nie | Nie | Nie |
| Sam przenosi działającą sesję | Opcjonalnie, po limicie (Linux, macOS) | Konta Managed, przez router | Opcjonalnie | Konta proxy | – | Opcjonalnie | Opcjonalnie, w tmux lub WezTerm | Tak | Opcjonalnie | Opcjonalnie |
| Przełącza działającą sesję przed limitem | Nie | – | Tak | – | – | Tak | – | Przy niższym progu | Tak | – |
| Ta sama rozmowa na następnym koncie | Tak, jako kopia bez współdzielonej historii | Tak | Tak | Ze współdzieloną historią | Ze współdzieloną historią | Tak | Ze współdzieloną historią | Tak | Tak | Tak |
| Ponownie uruchamia zadanie `claude -p` przy limicie | Tak | – | – | – | – | – | Tak | – | – | – |
| Wybiera konto z zapasem dla nowego agenta lub skryptu | Tak, według użycia | Tak, według twojej kolejności | Tak, przez zmianę loginu | Konta proxy | Tak, według użycia | Tak | Tak, według użycia | – | – | – |
| Wybór elementów, które konta współdzielą | Każdy element, osobno dla grupy | Stała lista | Ustawienia i historia | Ustawienia i historia | Historia | Wszystko albo nic | Rozszerzenia, element po elemencie | Jeden folder | Jeden folder | Jeden folder |
| Konto na folder projektu | Tak | – | Tak | – | Tak | – | Tak | Tak | – | – |
| Klucze API | Tak | Tak | Tak, nie z `cswap run` | Tak | Tak | Tak | Tak | – | – | – |
| Liczba tokenów lub koszty | Tokeny; koszty przez ccusage | Oba | Tokeny | Oba | Oba | Oba | Oba | Tokeny | Oba | – |
| Inni agenci programistyczni | Nie | Codex i wielu innych | Nie | Codex, Droid | Codex | Codex | Codex, Gemini i inni | – | Nie | Codex |
| Interfejs poza poleceniami | Panel w terminalu, pasek menu przez SwiftBar | Aplikacja desktopowa | Panel w terminalu, pasek menu | Panel w przeglądarce, pasek menu | Panel w terminalu | Panel w terminalu | Panele w terminalu i w przeglądarce | – | Pasek menu, widżety | Pasek menu |
| Tworzy git worktree dla każdego agenta | Tylko sesje Remote Control | Tak | Tylko sesje Remote Control | – | Z własnymi pluginami | – | – | – | – | – |
| Wyjście JSON dla skryptów | Tak | Tak | Tak | Tak | Tak | Tak | Tak | Niektóre polecenia | – | – |

## Co oferuje każde narzędzie i czy ma to ccam

| Narzędzie | Czym się wyróżnia | W ccam |
| --- | --- | --- |
| Paradev | Jedno okno dla wielu agentów: worktree na zadanie, diffy i pull requesty, przestrzenie robocze w chmurze, aplikacje na telefon, automatyzacje | Kilka kont, ich użycie, wspólna konfiguracja i historia: tak. Z telefonu: przez [Remote Control w Claude Code](/guides/remote-control). Worktree, diffy, przestrzenie robocze w chmurze i automatyzacje: nie |
| claude-swap | Przełącza przed limitem; osobne okno Claude Desktop dla każdego konta; eksport i import kont | Osobne okno Claude Desktop dla każdego konta przez `ccam desktop` (macOS, Windows; eksperymentalne). Przenosi sesję dopiero po limicie; bez eksportu |
| CCS | Modele zewnętrzne i lokalne, panel w przeglądarce, proxy rozkładające żądania | [Konta z kluczem API](/features/api) dla endpointów w formacie Anthropic, panel w terminalu; bez proxy |
| clausona | Trasy wybierające konto dla każdego uruchomienia, serwery MCP włączane i wyłączane osobno dla każdego konta, pluginy uruchamiające floty workerów | `ccam pick` i `ccam next --auto` wybierają według użycia, grupy decydują, kto dostaje serwery MCP, [`ccam agent`](/features/agent) uruchamia subagentów na innych kontach |
| clauth | Łańcuch kont zapasowych, przekazanie promptu innemu kontu z poziomu Claude Code, pytania o uprawnienia na telefonie | `auto_switch` po limicie, `ccam agent`; z telefonu przez Remote Control |
| CAAM | Wielu agentów, ponawianie `claude -p`, czasy odczekania i oceny kondycji kont, synchronizacja przez SSH | Ponawianie przez `--fallback` i zapis limitu, który pomija pełne konta; bez innych agentów, bez synchronizacji |
| cux | Samodzielnie kontynuuje zatrzymaną sesję, pula kont na projekt, ponawianie po błędach API | `auto_switch` i [jedno konto na folder](/features/folder); bez pul, bez ponawiania po błędach API |
| CCSwitcher, Claude Switcher | Użycie i przełączanie na pasku menu macOS | Użycie w terminalu, [panel](/features/dashboard) i pasek stanu Claude Code oraz pasek menu przez `ccam menubar`, który wymaga SwiftBar |

## Orca, T3 Code i cc-switch

Te trzy aplikacje desktopowe robią znacznie więcej niż przełączanie kont, dlatego nie ma ich w powyższych tabelach. Wszystkie są darmowe, na licencji MIT, i działają w systemach macOS, Windows i Linux. Informacje pochodzą z ich własnej dokumentacji i kodu źródłowego, stan na 26 grudnia 2026; żadnej nie zainstalowano ani nie uruchomiono.

- **[Orca](https://github.com/stablyai/orca)** uruchamia wiele rodzajów agentów w jednym oknie i ma aplikację na telefon. Każde dodane konto Claude dostaje własny folder, a wybór innego konta dotyczy nowych sesji. Pokazuje użycie wszystkich kont i może przy limicie przenieść sesję na następne; dokumentacja opisuje to dla Codex, a kod źródłowy obejmuje też Claude. Wysyła dane o użyciu pod losowymi identyfikatorami, chyba że to wyłączysz.
- **[T3 Code](https://github.com/pingdotgg/t3code)** steruje Claude Code, Codex i innymi agentami z komputera, przeglądarki lub telefonu. Dla drugiego konta Claude tworzysz folder, logujesz się w nim z `CLAUDE_CONFIG_DIR` i dodajesz go w ustawieniach. Rozmowa zostaje przy folderze, w którym się zaczęła, a automatycznego przełączania celowo nie ma. Wysyła część danych o użyciu, chyba że to wyłączysz.
- **[cc-switch](https://github.com/farion1231/cc-switch)** przełącza dostawcę i model, z których korzystają Claude Code, Codex i inne narzędzia. Przy kilku subskrypcjach Claude albo podmienia login naraz we wszystkich terminalach i edytorach, albo otwiera terminal we własnym folderze konta. Pokazuje pozostały limit i celowo nie zmienia konta, gdy któreś się wyczerpuje.

ccam zajmuje się tylko kontami, w terminalu, którego już używasz: współdzieli konfigurację element po elemencie, kontynuuje rozmowę na innym koncie i wybiera konta dla skryptów. Jeśli chcesz aplikacji wokół swoich agentów, wybierz Orca lub T3 Code; jeśli często zmieniasz dostawców i modele, cc-switch.

## Paradev czy ccam?

Paradev (dawniej Superset) to przestrzeń robocza, a ccam to program uruchamiający. Oba mogą dać każdemu kontu własny folder, pokazać 5-godzinne i tygodniowe użycie każdego konta, współdzielić ustawienia, rozszerzenia i serwery MCP oraz kontynuować rozmowę na innym koncie. Różnią się w tym, co następuje:

- **Gdzie pracujesz.** Kolejność kont w Paradev dotyczy agentów uruchamianych przez Paradev: w jego aplikacji, w jego terminalach lub z jego wiersza poleceń. ccam działa w dowolnym terminalu i w skryptach, także w systemie Windows.
- **Przy limicie.** Przy kontach Local Paradev uruchamia nowych agentów na pierwszym koncie z zapasem według twojej kolejności, a zatrzymany czat przenosisz sam. Przy kontach Managed jego router próbuje je po kolei. ccam wybiera według zapasu każdego konta, uruchamia ponownie zadania `claude -p` przez `--fallback` i sam przenosi zatrzymaną sesję, jeśli włączysz `auto_switch` (Linux, macOS).
- **Gdzie trafiają loginy.** Formularz dodawania konta w Paradev zaczyna od opcji **Managed**, która zapisuje login w routerze Paradev, żeby działał też w przestrzeniach roboczych w chmurze. Żądania Claude Code przechodzą wtedy przez ten router, według [notatek deweloperskich Paradev](https://github.com/ParadevAI/Paradev/blob/4e4809569259cf7e92ab67707d2b4f73b6a220aa/docs/agent-tooling.md), choć jego FAQ mówi, że Paradev nigdy nie przepuszcza wywołań modeli przez proxy. **Local** zachowuje login na twoim komputerze. W ccam login zawsze zostaje na twoim komputerze, a żądania trafiają prosto do endpointu konta.
- **Współdzielenie.** Paradev współdzieli stałą listę. W ccam wybierasz element po elemencie i konto po koncie.
- **Rejestracja i telemetria.** Paradev wymaga zalogowania i wysyła dane o użyciu, chyba że je wyłączysz. ccam nie ma ani jednego, ani drugiego.
- **Wszystko wokół agenta.** Worktree, diffy, pull requesty, przeglądarka, przestrzenie robocze w chmurze i aplikacje na telefon są w Paradev, a w ccam ich nie ma.

## Jak są zbudowane

| Narzędzie | Język | Podczas działania Claude Code | Kopiuje loginy między miejscami | Co konta mogą współdzielić |
| --- | --- | --- | --- | --- |
| ccam | Go, jeden statyczny plik binarny | Domyślnie nic: ccam zastępuje się procesem `claude` (w systemie Windows, gdzie to niemożliwe, czeka na zakończenie Claude Code); z włączonym `relay` lub `auto_switch` ccam działa dalej obok sesji interaktywnych, a z `--fallback` i `ccam agent` pozostaje procesem nadrzędnym | Nie | Grupy: każda określa współdzielone elementy i swoje konta; konto może należeć do kilku grup |
| Paradev | TypeScript, aplikacja desktopowa (Electron) | Aplikacja i jej usługa w tle; konta Managed dodają router Paradev | Konta Local: nie; konta Managed są przechowywane w routerze | Stała lista z `~/.claude`: ustawienia, `CLAUDE.md`, rozszerzenia, serwery MCP, historia |
| claude-swap | Python 3.12+, instalowany przez uv lub pipx | Nic przy `cswap run` (w systemie Windows czeka na Claude Code); `cswap auto` i aplikacja na pasku menu działają dalej | Tak, gdy podmienia login oraz do folderów z `cswap run` | Przy `cswap run`: ustawienia, `CLAUDE.md`, skille, polecenia, agenci i reguły razem, bez pluginów; historię można wyłączyć; serwery MCP kopiowane przy każdym uruchomieniu |
| CCS | Node.js 18+ lub Bun | CCS pozostaje procesem nadrzędnym; pule dodają lokalne proxy | Nie dla własnych folderów kont; pule mają własne loginy | Współdzielone albo lokalne, osobno dla każdego konta, historia w grupach kontekstu; serwery MCP kopiowane |
| clausona | TypeScript, Node.js 20+ | Zwykłe `claude` przechodzi przez funkcję powłoki; `clausona run` zostawia Node jako proces nadrzędny; po każdym zakończeniu działa w tle proces Node | Nie, ale sam odnawia tokeny nieużywanych kont, żeby odczytać ich użycie | Wszystko poza plikami należącymi do konta, z jednego konta głównego; rozmowy opcjonalnie; serwery dodane przez `claude mcp add` nie są współdzielone |
| clauth | Rust | Z `clauth start` clauth pozostaje procesem nadrzędnym; jego aplikacja terminalowa lub demon do automatycznego przełączania | Tak, gdy podmienia login | Całe `~/.claude` albo nic |
| CAAM | Go | Zależy od trybu; opcjonalny demon | Tak, w trybach sejfu i płytkim | Zależy od trybu: jeden folder, wybrane rozszerzenia albo wspólna historia z osobnymi ustawieniami |
| cux | Go | Wrapper pozostaje wokół `claude` | Tak | Wszystko: jeden folder |
| CCSwitcher, Claude Switcher | Aplikacje macOS (Swift, Python) | Aplikacja na pasku menu | Tak | Wszystko: jeden folder |

## Szybkość i rozmiar

Na potrzeby tej strony zmierzono tylko ccam. Pozostałe liczby publikuje każdy projekt i dotyczą one różnych rzeczy, więc nie tworzą rankingu narzędzi. Rozmiary pobrań dotyczą najnowszego wydania z 2026-12-26.

| Narzędzie | Opublikowana szybkość | Pobranie |
| --- | --- | --- |
| ccam | Około 4 ms dodane do każdego uruchomienia | 4–5 MB |
| Paradev | – | 240–275 MB |
| claude-swap | – | Pakiet Pythona; wymaga Pythona |
| CCS | – | Pakiet npm; wymaga Node.js lub Bun |
| clausona | Jedna dziesiąta sekundy lub więcej, gdy startuje sam clausona; zwykłe `claude` zwykle startuje z zapisanego w pamięci podręcznej skryptu, bez niego | 1,5 MB; wymaga Node.js |
| clauth | – | 21–30 MB |
| CAAM | Około 50 ms na podmianę loginu | 11–12 MB, skompresowane |
| cux | Około 2 sekundy na ponowne uruchomienie Claude Code na następnym koncie | 6,5–7 MB |
| CCSwitcher | – | 7,5 MB |
| Claude Switcher | – | 16 MB |

## Mocne strony ccam

### Loginy zostają tam, gdzie zapisał je Claude Code

ccam nigdy nie kopiuje loginu Claude z jednego miejsca w drugie. Login każdego konta zostaje we własnym folderze, a w systemie macOS w osobnym elemencie pęku kluczy tego folderu, i odnawia go sam Claude Code. Nie ma zapisanej kopii, która mogłaby się rozsynchronizować. Istniejący `~/.claude` zarejestrowany przez `ccam import` zachowuje element pęku kluczy, którego używa zwykłe `claude`, więc pozostaje zalogowany bez względu na sposób uruchomienia.

ccam odnawia wygasły token tylko w panelu i przez `ccam usage --refresh`. Dla loginu w pęku kluczy macOS na chwilę uruchamia Claude Code i każe mu odnowić token. Każdy inny login odnawia sam, z wyjątkiem zaimportowanego `~/.claude`: najpierw zakłada blokadę. Nie odnawia tokena, gdy konto działa, niezależnie od tego, jak uruchomiono Claude Code (także w sesjach w tle i ich demonie), ani gdy sam Claude Code właśnie odnawia ten login, więc nigdy nie wymienia tokena, którego używa działająca sesja.

### Domyślnie nic nie działa między tobą a Claude Code

ccam czyta jeden plik, sprawdza swoje linki i zastępuje się procesem `claude` (`exec`). Domyślnie w trakcie pracy nie działa żaden proces ccam, wrapper, proxy ani demon: standardowe wejście, sygnały i kod wyjścia należą do Claude Code, a jego żądania trafiają prosto do Anthropic. Windows nie potrafi zastąpić procesu, więc tam ccam uruchamia Claude Code w tej samej konsoli i czeka na jego kod wyjścia, nie robiąc nic więcej. Przy `relay = true` lub `auto_switch = true` ccam w ten sam sposób działa dalej obok sesji interaktywnych, żeby móc kontynuować rozmowę na innym koncie; żądania Claude Code nadal trafiają prosto do Anthropic.

Takie uruchomienie konta dodaje około 4 ms, poniżej 6 ms w 95. percentylu, przy szczytowym zużyciu pamięci 12 MB ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) z hyperfine, 300 uruchomień). Na tym samym laptopie samo uruchomienie interpretera Pythona trwa 13 ms, a Node.js 31 ms, zanim program cokolwiek zrobi.

### Grupy decydują, co jest współdzielone

Serwery MCP, `settings.json`, `CLAUDE.md`, rozszerzenia (agenci, polecenia, skille, pluginy) i historia rozmów to pięć osobnych elementów. Grupa określa, które elementy współdzieli i jakie konta do niej należą, więc dwa konta służbowe mogą współdzielić historię w grupie `work`, konto prywatne zachowuje własną, a wszystkie trzy korzystają z tych samych serwerów MCP przez `default`. `ccam group set work --add memory` aktualizuje wszystkie konta w grupie w jednym planie; [panel](/features/dashboard) robi to samo za pomocą pól wyboru i wyszarza element, który konto dostaje już z innej grupy.

- ccam przekazuje serwery MCP przy uruchomieniu przez `--mcp-config`, więc domyślnie uruchomienie nigdy nie dotyka `.claude.json`, pliku, który Claude Code zapisuje od nowa w trakcie działania. ccam zapisuje w nim tylko w krokach, które to zapowiadają, pod blokadą Claude Code i z kopią zapasową: dla Remote Control po zapytaniu, gdy konto opuszcza współdzielenie MCP lub do niego wraca, gdy `ccam mcp` zmienia serwery skopiowane tam wcześniej, gdy kopiujesz serwery z `~/.claude` oraz przy `ccam mcp import`. `ccam mcp add` dodaje serwer raz, dla całej grupy.
- Pozostałe elementy to linki do folderu grupy, więc zmiana wprowadzona na jednym koncie od razu pojawia się na pozostałych. Przy uruchomieniu ccam niczego nie kopiuje.
- Loginy, `.claude.json` i stan działających sesji nigdy nie są współdzielone.

### Każda zmiana jest najpierw pokazana i ma kopię zapasową

`ccam group` i `ccam migrate` wypisują plan i pytają, zanim cokolwiek przeniosą. Gdy plik konta różni się od kopii grupy, wybierasz: zachować wersję grupy, użyć swojej albo scalić JSON; wewnątrz folderów zostaje kopia grupy, a plan wymienia pliki, które się różnią. Oryginały trafiają do `.ccam-backup/<time>/`, a usunięte konto zostaje wylogowane i jego folder trafia do kosza. ccam podmienia pliki jedną operacją zmiany nazwy, więc przerwany zapis zostawia stary plik. `--dry-run` pokazuje, co zrobiłoby uruchomienie, współdzielenie, kopiowanie konfiguracji, skróty, aktualizacje i naprawy. `ccam doctor --fix` naprawia zepsute linki i uprawnienia.

### Ta sama rozmowa na następnym koncie

`ccam next --auto --continue` pyta naraz wszystkie konta o użycie, otwiera to z największym zapasem i kontynuuje rozmowę. Przy współdzielonej historii to ta sama rozmowa; bez niej Claude Code kopiuje ją na nowe konto (`--resume <file> --fork-session`), a ccam podaje, ile tokenów pierwsza odpowiedź przeczyta ponownie.

Gdy limit zatrzyma sesję, hook pluginu ccam pokazuje powiadomienie w terminalach, które je obsługują, a `/ccam:switch` przekazuje rozmowę dalej. Domyślnie to ty decydujesz, kiedy przełączyć konto. Z włączonym `auto_switch` (Linux, macOS) ccam sam przenosi sesję, ale dopiero gdy Claude Code zatrzyma ją na limicie, i tylko na konto tego samego rodzaju co to, które opuszcza: na inne miejsce w tej samej organizacji albo na inny plan prywatny ([szczegóły](/features/auto-switch)).

Nic nie śledzi twojego użycia w tle, a wybory według użycia domyślnie zostają w obrębie tej samej organizacji Team lub Enterprise albo wśród planów prywatnych, o ile ccam zna plany obu kont, więc firmowa rozmowa nie trafi przypadkiem na prywatne konto. Z `ccam statusline` pasek stanu podpowiada to polecenie, gdy konto dojdzie do 90%.

Skrypty nie mogą na ciebie czekać, więc `ccam --fallback work -p "…"` przełącza za nie: gdy konto osiągnie limit, to samo polecenie uruchamia się ponownie na koncie z największym zapasem, a na wyjście trafia tylko wynik przebiegu, który się zakończył. Błąd niezwiązany z limitem użycia ccam przekazuje bez zmian. Równoległym workerom `ccam pick` przydziela różne konta z zapasem, a oba polecenia kończą się kodem 75, gdy żadne konto nie ma już zapasu.

### Właściwe konto w każdym folderze

`ccam folder work ~/code/company` sprawia, że każde uruchomienie bez nazwy konta w tym folderze używa `work`, a pozostałe projekty nadal korzystają z konta domyślnego. To ustawienie znajduje się w tym samym `config.toml`, który czyta każde uruchomienie, więc nie kosztuje dodatkowego czasu.

### Jeden plik binarny, sprawdzane pobrania

ccam to statyczny plik binarny o rozmiarze około 12 MB dla systemów Linux, macOS i Windows, który nie wymaga instalowania żadnego środowiska uruchomieniowego. Skrypty instalacyjne (`install.sh`, `install.ps1`) i `ccam update` porównują każdy pobrany plik z sumami kontrolnymi SHA-256 wydania, a ccam nigdy nie aktualizuje się bez pytania. Nie ma telemetrii: wysyła tylko zapytania do Anthropic o użycie twoich kont (równolegle, z limitem czasu 3 sekund i 60-sekundową pamięcią podręczną), odnawia wygasłe loginy w panelu i przez `ccam usage --refresh`, przy otwarciu panelu sprawdza na GitHub, czy jest nowsze wydanie, i pobiera to, o co poprosisz. Przy `usage_source = "claude"` nawet zapytania o użycie przechodzą przez Claude Code, a ccam nie wysyła żadnego tokena.

## W czym inne narzędzia robią więcej

- Paradev to cała przestrzeń robocza: tworzy worktree, pokazuje diffy i pull requesty, uruchamia agentów w chmurze i ma aplikacje na telefon. ccam tylko uruchamia Claude Code.
- claude-swap, clauth i CCSwitcher potrafią podmienić login pod działającą sesją, zanim konto osiągnie limit, a cux domyślnie uruchamia sesję ponownie na następnym koncie. ccam przełącza przebiegi `-p` przez `--fallback`, a sesję interaktywną przenosi sam tylko z włączonym `auto_switch` (Linux, macOS) i dopiero wtedy, gdy Claude Code zatrzyma ją na limicie; w pozostałych przypadkach przenosisz ją ty, z pomocą powiadomienia przy limicie i `/ccam:switch`.
- W systemie Windows bez Trybu dewelopera ccam współdzieli foldery, ale nie pojedyncze pliki, takie jak `settings.json` (pierwsze `ccam add` współdzieli wtedy tylko serwery MCP i rozszerzenia); claude-swap i CCS w takiej sytuacji je kopiują.
- CCSwitcher, Claude Switcher, claude-swap i CCS mają własną aplikację na pasku menu macOS; menu ccam wymaga SwiftBar.
- Paradev, CCS, clausona, CAAM, clauth, ccswap i Claude Switcher zarządzają też Codex i innymi agentami programistycznymi.
- clausona potrafi też włączać i wyłączać serwery MCP osobno dla każdego konta (w ccam decydują o tym grupy), sama liczy lokalny koszt tokenów (ccam liczy tokeny przez `ccam tokens`, a koszty zostawia [ccusage](https://ccusage.com): `ccam ccusage`) i dostarcza pluginy Claude Code, które uruchamiają całe floty workerów w tmux i innych terminalach.
- CAAM, CCSwitcher i Claude Switcher instaluje się przez Homebrew, a clauth i CAAM podpisują sumy kontrolne swoich wydań. ccam też instaluje się przez Homebrew, a sumy kontrolne sprawdza bez podpisu.

## Co wybrać?

Żadne narzędzie nie jest najlepsze dla każdego. Do uruchamiania kilku kont Claude Code z terminala polecamy ccam, a ponieważ sami go tworzymy, sprawdź tabele pod kątem własnych potrzeb.

- **ccam**: konta obok siebie, jedna wspólna konfiguracja, ta sama rozmowa na następnym koncie i domyślnie nic, co działa obok Claude Code. Za darmo, bez rejestracji, w systemach Linux, macOS i Windows.
- **Paradev**: kilka rodzajów agentów w jednej aplikacji desktopowej, z worktree i przeglądem kodu, w systemie macOS. Za darmo do pracy lokalnej; zdalny dostęp, aplikacje na telefon i chmura są płatne.
- **claude-swap, clauth lub CCSwitcher**: działająca sesja, która zmienia konto przed limitem. claude-swap i clauth potrafią też uruchamiać konta obok siebie; CCSwitcher to aplikacja na pasku menu macOS z jednym aktywnym kontem.
- **CCS**: modele zewnętrzne i lokalne obok kont Claude oraz Codex.
- **clausona, clauth lub CAAM**: także konta Codex, zarządzane z terminala.
- **[Zwykłe aliasy powłoki](/compare/aliases)**: dwa konta bez niczego współdzielonego.

Czy wolno ci używać więcej niż jednego konta, zależy od warunków, które obowiązują każde z nich. Przeczytaj je, zanim zaczniesz.

**Miejsca w planach Team i Enterprise.** Automatyczny wybór konta (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, klawisz `n` w panelu oraz, jeśli go włączysz, [`auto_switch`](/features/auto-switch)) przełącza też między miejscami w tej samej organizacji Claude Team lub Enterprise, co może naruszać warunki Anthropic. Zanim zaczniesz na nim polegać, przeczytaj [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) i skonsultuj to ze swoją organizacją i z Anthropic.
