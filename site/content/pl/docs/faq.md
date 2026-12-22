---
title: "Najczęściej zadawane pytania"
metaTitle: "FAQ ccam: kilka kont Claude Code"
description: "Odpowiedzi na pytania o ccam, konta Claude Code, limity użycia, współdzielenie, prywatność i obsługiwane systemy."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "8a178916aab6"
---

## Czy ccam to oficjalne narzędzie Anthropic?

Nie. ccam jest nieoficjalnym projektem open source: nie jest powiązany z Anthropic ani popierany przez Anthropic. Korzysta z ustawienia `CLAUDE_CONFIG_DIR`, które [opisuje dokumentacja Claude Code](https://code.claude.com/docs/en/env-vars) jako sposób na uruchamianie kilku kont równolegle.

## Czy wolno mi używać kilku kont Claude Code?

To zależy od warunków każdego konta, a w przypadku kont służbowych także od zasad twojej organizacji. Plany Pro i Max podlegają [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) Anthropic, plany Team i Enterprise [Commercial Terms](https://www.anthropic.com/legal/commercial-terms), a wszystkie plany [Usage Policy](https://www.anthropic.com/legal/aup). Przeczytaj je, zanim zaczniesz używać kilku kont. ccam nie podnosi, nie łączy ani nie ukrywa limitów konta: każde konto nadal zatrzymuje się na własnych. ccam przenosi pracę na inne z twoich kont, gdy o to poprosisz, albo sam po osiągnięciu limitu, jeśli włączysz [`auto_switch`](/features/auto-switch) (Linux i macOS). Zanim z tego skorzystasz, sprawdź, czy warunki twoich kont na to pozwalają; decyzja należy do ciebie.

**Miejsca w planach Team i Enterprise.** Automatyczny wybór konta (`ccam next`, `--fallback`, `ccam pick`, [`ccam agent`](/features/agent), klawisz `n` w panelu oraz [`auto_switch`](/features/auto-switch), jeśli go włączysz) przełącza też między miejscami w tej samej organizacji Claude Team lub Enterprise. Centrum pomocy Anthropic podaje: „Each seat on a Team plan is assigned to one named individual, and only that person may use it” (każde miejsce w planie Team jest przypisane do jednej, imiennie wskazanej osoby i tylko ona może z niego korzystać) oraz „Users can't route their work through another user's account to use that user's remaining usage” (użytkownicy nie mogą kierować swojej pracy przez konto innego użytkownika, żeby wykorzystać pozostały mu limit) ([plany Team](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); podobnie w przypadku [planów Enterprise](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)). Automatyczny wybór między miejscami może więc naruszać warunki Anthropic. Czy korzystać z niego w takiej sytuacji, decydujesz ty: zanim zaczniesz na nim polegać, skonsultuj to ze swoją organizacją i z Anthropic. Plany prywatne (Pro, Max) omawia poprzedni akapit.

## Czy ccam pozwala obejść limity użycia?

Nie. Żadne konto nie przekroczy własnego limitu: każde zachowuje swoje limity i na nich się zatrzymuje, a ccam ich nie podnosi, nie łączy ani nie ukrywa. ccam je pokazuje i pozwala kontynuować pracę na innym twoim koncie, gdy na jednym limit się wyczerpie; z włączonym `auto_switch` robi to sam (zobacz następne pytanie). Między miejscami jednej organizacji Team lub Enterprise kontynuowanie pracy na innym miejscu zużywa pozostały limit tego miejsca, a centrum pomocy Anthropic wyklucza to w przypadku miejsca innego użytkownika (zobacz wyżej „Miejsca w planach Team i Enterprise”).

## Czy ccam może sam przełączyć konto, gdy sesja osiągnie limit?

Tylko jeśli to włączysz. Przy `auto_switch = true` na początku `~/.config/ccam/config.toml` (Linux i macOS; domyślnie wyłączone, funkcja eksperymentalna) ccam reaguje, gdy Claude Code zatrzyma sesję interaktywną uruchomioną przez ccam na 5-godzinnym albo tygodniowym limicie lub na limicie modelu Opus, Sonnet czy Fable. Kończy wtedy sesję i kontynuuje rozmowę na innym twoim koncie, które ma zapas: na innym miejscu w tej samej organizacji Team lub Enterprise albo na innym planie prywatnym (Pro, Max). Nigdy nie przełącza przed osiągnięciem limitu, nigdy nie śledzi twojego użycia w tle i nigdy nie przenosi pracy z organizacji Team lub Enterprise ani do niej.

W planach z miejscami przenosi twoją pracę z jednego miejsca na drugie, co może naruszać warunki Anthropic (zobacz wyżej „Miejsca w planach Team i Enterprise”). W przypadku planów prywatnych warunki Anthropic nie odnoszą się do tego jednoznacznie: Consumer Terms zabraniają korzystania z usług „through automated or non-human means” (w sposób zautomatyzowany lub bez udziału człowieka), chyba że Anthropic wyraźnie na to pozwoli, a przeniesienie wysyła w twoim imieniu jedną wiadomość. Czy to włączyć, decydujesz ty.

Strona [`auto_switch`](/features/auto-switch) wymienia wszystkie warunki i opisuje, ile kosztuje przeniesienie.

## Jak używać dwóch kont Claude Code na jednym komputerze?

Daj każdemu kontu osobny folder konfiguracji przez `CLAUDE_CONFIG_DIR`. ccam robi to za ciebie: dodaj każde konto poleceniem `ccam add`, a potem uruchamiaj je przez `ccam personal` i `ccam work` albo skrótami o wybranych przez ciebie nazwach, na przykład `ccwork`. Krok po kroku prowadzi przez to strona [Pierwsza konfiguracja](/docs/quick-start), a [poradnik](/guides/multiple-claude-code-accounts) pokazuje też, jak zrobić to ręcznie.

## Jak kontynuować rozmowę na innym koncie?

Uruchom `ccam next --continue` w folderze projektu, a ostatnia rozmowa z tego folderu przejdzie na następne konto (`--auto` wybiera konto z największym zapasem). W Claude Code to samo dla bieżącej sesji robi `/ccam:switch` z [pluginu ccam](/docs/install#claude-code-plugin). Gdy oba konta współdzielą historię rozmów (`ccam group set default --add history` albo osobna grupa tylko dla nich: `ccam group add pair --items history --members work,side`), nowe konto otwiera dokładnie tę rozmowę; w przeciwnym razie Claude Code kopiuje ją do historii nowego konta. Dodaj `--brief`, żeby nowe konto zaczęło od krótkiego podsumowania zamiast całej rozmowy. Wszystkie opcje opisuje strona [Kontynuacja po osiągnięciu limitu](/features/next).

## Czy ccam widzi albo wysyła mój login?

ccam nigdy nie współdzieli ani nie kopiuje loginu Claude między kontami i nigdy nie kopiuje logowań do serwerów MCP. Token dostępu konta odczytuje tylko po to, żeby zapytać endpoint użycia Anthropic o użycie tego konta: na potrzeby `ccam usage`, panelu, `ccam doctor` i automatycznego wyboru (`ccam next --auto`, `ccam pick`, `ccam agent`, `--fallback` oraz `auto_switch`, gdy sesja osiągnie limit). Wygasły token odnawia tylko w panelu i przez `ccam usage --refresh`, a odnowienie loginu z pęku kluczy macOS zleca Claude Code. Przy `usage_source = "claude"` nigdzie nie wysyła tokena, a zapisany login (plik albo wpis w pęku kluczy macOS) odczytuje tylko po to, żeby sprawdzić, czy nadal działa. `ccam ext` i `ccam doctor` odczytują nazwy logowań MCP konta, nigdy ich tokeny. ccam nie ma telemetrii. Poza tymi zapytaniami jedyne żądanie, które wysyła z własnej inicjatywy, to sprawdzenie przez panel na GitHub, czy jest nowsze wydanie ccam; to żądanie nie zawiera niczego o tobie ani o twoich kontach.

## Jak zalogować się na zdalnym serwerze?

Uruchom `ccam add` lub `ccam login <name>` w sesji SSH jak zwykle. Claude Code czeka na logowanie na serwerze, więc przeglądarka na twoim komputerze trafia na stronę `http://localhost:<port>/callback?code=…`, która się nie wczytuje. Skopiuj ten adres z przeglądarki i wklej go do terminala: ccam przekaże go do Claude Code na serwerze, a ten dokończy logowanie. Adres zawiera jednorazowy kod, więc nikomu go nie udostępniaj.

## Gdzie są zapisane moje konta?

W `~/.local/share/ccam/profiles/<name>/`, w osobnym folderze dla każdego konta. W systemie macOS Claude Code przechowuje sam login w pęku kluczy, pod nazwą utworzoną na podstawie tego folderu, dlatego `ccam rename` zachowuje tam dawną nazwę folderu.

## Co się stanie z moim istniejącym ~/.claude?

Nic, chyba że uruchomisz `ccam import` lub `ccam migrate`. Import rejestruje folder tam, gdzie jest, więc zwykłe `claude` i `ccam <name>` nadal używają tego samego konta i ustawień. `ccam migrate` kopiuje jego ustawienia, `CLAUDE.md`, rozszerzenia i serwery MCP do współdzielonej grupy `default`, a sam folder tylko odczytuje.

## Jakie systemy obsługuje ccam?

Linux (Ubuntu, Debian, Fedora, Arch, Alpine i inne), macOS oraz Windows 10 i 11, natywnie lub w WSL. W systemie Windows współdzielenie plików takich jak `settings.json` wymaga Trybu dewelopera. Współdzielone foldery działają bez niego, ale wtedy pierwsze `ccam add` tworzy grupę `default` tylko z serwerami MCP i rozszerzeniami ([współdzielenie w systemie Windows](/features/share#on-windows)).

## Dlaczego serwer MCP jest widoczny tylko na jednym koncie?

Serwery dodane w trakcie sesji przez `claude mcp add` są zapisywane tylko dla tego konta, a bez `-s user` tylko dla bieżącego folderu. ccam poinformuje cię o tym przy następnym uruchomieniu konta, a `ccam mcp list` i `ccam ext` je pokazują; serwer przeniesiesz do współdzielonej grupy poleceniem `ccam mcp import <account> <server>`.

## Czy ccam spowalnia Claude Code?

Uruchomienie Claude Code przez ccam trwa około 4 milisekund dłużej, co zmierzono na laptopie skryptem `scripts/perf-check.sh`. ccam czyta jeden mały plik, sprawdza współdzielone linki, a potem zastępuje się procesem `claude`, więc domyślnie nie działa w trakcie pracy. Windows nie potrafi zastąpić procesu, więc tam ccam uruchamia Claude Code i czeka na jego zakończenie, nie robiąc nic więcej. Z włączonym `relay` lub `auto_switch` ccam w ten sam sposób działa dalej obok każdej sesji interaktywnej, żeby móc kontynuować rozmowę na innym koncie.

## Jak zaktualizować ccam?

Uruchom `ccam update`. Polecenie pobiera najnowsze wydanie, sprawdza jego sumę kontrolną i podmienia plik `ccam`; `ccam update --check` tylko informuje, czy jest nowsze wydanie. O nowszym wydaniu informuje też panel, a `U` instaluje je po zapytaniu o zgodę; ccam nigdy nie aktualizuje się sam. Jeśli ccam pochodzi z pakietu `.deb`, zainstaluj zamiast tego nowy `.deb` przez apt. Zobacz sekcję [Aktualizacja](/docs/install#update).

## Jak odinstalować ccam?

Uruchom `ccam uninstall`. Polecenie wypisuje, co zostanie usunięte, i najpierw pyta o zgodę, a potem usuwa wszystkie konta (wcześniej je wylogowując), polecenia skrótów, `~/.config/ccam`, `~/.local/share/ccam`, `~/.local/state/ccam` i polecenie `ccam`. Zaimportowany `~/.claude` zostaje, razem z kopią tego, co współdzielił w swoich grupach. Zobacz sekcję [Odinstalowanie](/docs/install#uninstall).
