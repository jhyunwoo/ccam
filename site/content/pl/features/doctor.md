---
title: "Sprawdzanie i naprawa"
description: "ccam doctor sprawdza linki współdzielenia, uprawnienia plików, loginy i wersję Claude Code, a ccam doctor --fix naprawia to, co da się naprawić bezpiecznie."
updated: 2026-11-29
order: 17
translation: machine
sourceHash: "15b1b632c81d"
---

`ccam doctor` sprawdza instalację ccam: plik binarny Claude Code, folder, login i linki współdzielenia każdego konta, współdzielone serwery MCP, endpoint użycia oraz polecenia skrótów. `ccam doctor --fix` naprawia to, co da się naprawić bez utraty danych, a każdy plik, który zastępuje, najpierw przenosi do folderu kopii zapasowej. Uruchom sprawdzenie, gdy `ccam <name>` zatrzyma się z powodu problemu z linkiem współdzielenia, po ręcznym przywróceniu plików albo po aktualizacji Claude Code.

## Użycie

### Sprawdzenie wszystkiego

```sh
ccam doctor
```

`ccam doctor` wykonuje wszystkie sprawdzenia i niczego nie zmienia. Nie przyjmuje argumentów. Pierwszy wiersz pokazuje naraz znaczniki wszystkich kont, więc widzisz, gdzie są problemy, zanim przeczytasz cokolwiek więcej. Pod nim każde konto dostaje ramkę, a wyniki, które nie dotyczą żadnego konta (Claude Code, zmienne środowiskowe, pluginy, serwery MCP, skróty, reguły folderów, grupy i ustawienia, `auto_switch`), trafiają do ramki `General`. Tytuł ramki pokazuje najgorszy znacznik konta i liczbę problemów. Każdy wiersz w ramce to jeden sprawdzony obszar ze znacznikiem: `✔` w porządku, `ℹ` informacja, `⚠` ostrzeżenie, `✘` błąd. Zawsze najpierw są `Folder`, `Login` i `Share links`, w tej kolejności, a po nich pozostałe obszary. Folder bez problemów pokazuje `✔ Folder  OK`.

```console
$ ccam doctor
 ⚠ General   ✘ personal   ⚠ work

 ╭─ ⚠ General · 1 problem ───────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp              │
 ╰───────────────────────────────────────────────────────────────────────────╯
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

`ccam doctor --fix` repairs what it can.
```

W terminalu ramki dopasowują się do jego szerokości, długie komunikaty się zawijają, a ccam używa kolorów samego terminala (`NO_COLOR` je wyłącza). Ramka nigdy nie jest węższa niż 29 kolumn, więc w wąskim terminalu żadne słowo nie zostaje ucięte. Wynik przekierowany do potoku lub pliku nie ma kolorów, a komunikaty nie są zawijane ani obcinane, więc `ccam doctor | grep settings.json` znajdzie cały wiersz; każda ramka ma wtedy szerokość najdłuższego wiersza. Te same ramki pokazuje karta Health w panelu.

Kod wyjścia wynosi `1`, gdy co najmniej jeden wynik `✘` pozostaje nienaprawiony, a w przeciwnym razie `0`. Ostrzeżenia i informacje nigdy nie powodują niepowodzenia. Gdy sprawdzenie bez `--fix` kończy się niepowodzeniem, ccam wypisuje na koniec pusty wiersz i `` `ccam doctor --fix` repairs what it can. ``. Konfiguracja, której nie da się wczytać, też kończy się kodem `1` i błędem `ccam:`.

### Bezpieczna naprawa

```sh
ccam doctor --fix
```

`--fix` wykonuje te same sprawdzenia, a potem naprawia to, co może, bez utraty danych: pliki, które zastępuje, najpierw trafiają do folderu kopii zapasowej, a każdą naprawę opisuje sekcja [Jak to działa](#how-it-works). Każdy naprawiony wynik kończy się `→ fixed` i przestaje się liczyć jako problem:

```console
$ ccam doctor --fix
 ✔ General   ✔ personal   ⚠ work

 ╭─ ✔ General ───────────────────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp → fixed      │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✔ personal ──────────────────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700) → fixed        │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600) →   │
 │                fixed                                                      │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link → fixed     │
 │ ℹ              settings.json differed from the group's copy, which it now │
 │                uses; this account's copy is in                            │
 │                /home/me/.local/share/ccam/profiles/personal/.ccam-        │
 │                backup/20261023-212553/settings.json                       │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯
```

### Podgląd naprawy

```sh
ccam --dry-run doctor --fix
```

Z opcją `--dry-run` ccam wykonuje wszystkie sprawdzenia, ale niczego nie naprawia, nawet gdy podasz `--fix`. Wypisuje wyniki `ccam doctor` i dodaje, co przy `--fix` trafiłoby do kopii zapasowej:

```text
ℹ settings.json differs from the group's copy: --fix would use the group's, and move this account's copy to /home/me/.local/share/ccam/profiles/personal/.ccam-backup/20261023-212543/settings.json
```

## Jak to działa

Sprawdzenia wykonują się w stałej kolejności, a wyniki trafiają do osobnej ramki dla każdego konta. ccam wczytuje `~/.config/ccam/config.toml` i uruchamia sprawdzenia; każdy wynik wskazuje konto, do którego należy, i sprawdzony obszar, a ccam grupuje wyniki w ramki. Próbne uruchomienie nigdy niczego nie naprawia, nawet z `--fix`.

<!-- motion:doctor-checks -->

Środkowy blok wykonuje się raz dla każdego konta. Oto sprawdzenia i to, co przy każdym z nich robi `--fix`:

1. **Wersja Claude Code**. Odnajduje plik binarny `claude` tak samo jak przy uruchamianiu konta i wykonuje `claude --version`. Brak pliku binarnego, `claude_bin`, który nie jest plikiem wykonywalnym, albo nieudane `--version` to błąd. Bez naprawy.
2. **Dane uwierzytelniające w środowisku**. Ostrzega, gdy ustawiona jest zmienna `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` lub `ANTHROPIC_AUTH_TOKEN`: dziedziczy ją każde konto uruchomione z tej powłoki, a Claude Code przedkłada ją nad własny login konta. Bez naprawy; usuń zmienną samodzielnie.
3. **Folder**. Brak folderu konta to błąd, który kończy sprawdzanie tego konta. Uprawnienia z ustawionymi bitami grupy lub pozostałych użytkowników to ostrzeżenie; `--fix` wykonuje `chmod 0700`. Zaimportowany `~/.claude` z własnym `.claude.json` obok `~/.claude.json` to informacja: `ccam main` i zwykłe `claude` mają wtedy osobne dane logowania i osobne serwery MCP. Windows nie ma bitów uprawnień, więc ccam pomija tam to sprawdzenie i opisane niżej sprawdzenie `0600`; folder w profilu użytkownika chroni jego lista kontroli dostępu.
4. **Plik logowania**. ccam sprawdza `.credentials.json` przez `lstat`. Dowiązanie symboliczne to błąd, bo każde konto musi mieć własny token, i ccam go nie naprawia. Tryb inny niż `0600` to ostrzeżenie; `--fix` wykonuje `chmod 0600`.

   Następnie ccam odczytuje login (w systemie macOS najpierw z pęku kluczy). Brak loginu albo plik logowania bez loginu to ostrzeżenie, które odsyła do `ccam login <name>`. Wygasły token odświeżania albo login, który Claude Code usunął, gdy serwer go odrzucił, to błąd `` login expired → `ccam login <name>` ``; wygasły token dostępu to tylko informacja, bo Claude Code odnowi go przy następnym uruchomieniu. Login przechowywany w Menedżerze poświadczeń Windows to informacja, bo ccam nie potrafi go odczytać. Przy ważnym loginie widać adres e-mail, na który folder jest teraz zalogowany, oraz plan (`login valid (dev@company.com, Claude Team · Acme)`). Niczego z tego ccam nie naprawia; `ccam login --expired` loguje każde konto, które tego potrzebuje.
5. **Linki współdzielenia**. Porównuje z grupami konta każdą ścieżkę, którą może współdzielić jakiś element, i używa przy tym wyłącznie `lstat` i `readlink`. Zgłasza pięć rodzajów problemów: brakujący link, link wskazujący gdzie indziej, zwykły plik tam, gdzie powinien być link, link pozostały po elemencie, który jest teraz lokalny, oraz poprawny link, którego folder grupy nie istnieje (`the group folder it links to is missing (…), so Claude Code cannot save there (ccam doctor --fix makes it)`; uruchomienie konta tego nie sprawdza). Brakujący link i brakujący folder grupy to ostrzeżenia, pozostałe przypadki to błędy.

   ccam zgłasza też przerwane w połowie kopiowanie z grupy z powrotem do konta: `--fix` wstawia na miejsce kompletną, przygotowaną wcześniej kopię, ale jeśli od tamtej pory uruchomienie konta utworzyło ścieżkę na nowo, podaje folder z kompletną kopią, żeby dało się to uporządkować ręcznie. Ścieżki dodane do elementu w nowszej wersji ccam (`file-history/`, `tasks/` i `paste-cache/` w historii, `keybindings.json` w ustawieniach) dają tylko ostrzeżenie, dopóki konto ma jeszcze własną kopię: `is not shared with the group yet (ccam doctor --fix shares it; if the group has its own copy, that one is kept and this one backed up)`. Uruchomienie nigdy się z ich powodu nie zatrzymuje.
6. **Nieznane wpisy**. Wymienia nazwy na najwyższym poziomie folderu konta, których ccam nie zna, jako wskazówkę, że zmienił się układ folderu Claude Code. Tylko informacja.
7. **Ścieżki pluginów**. Rejestry pluginów (`installed_plugins.json`, `known_marketplaces.json`) przechowują ścieżki bezwzględne. W `plugins/` każdej grupy ścieżki prowadzące przez folder jednego konta przestają działać, gdy to konto zostanie usunięte lub zmieni nazwę. `--fix` przepisuje je na folder grupy jednym atomowym zapisem pliku rejestru.
8. **Serwery MCP**. Wczytuje raz `mcp.json` każdej grupy. Plik, którego nie da się odczytać, to błąd; serwer z nieprawidłową definicją to ostrzeżenie. Serwery w `~/.claude.json` zwykłego `claude`, których nie ładuje żadne konto, dają ostrzeżenie z poleceniem `ccam migrate --mcp`, które je kopiuje (z `--group <a|b>`, gdy MCP współdzieli kilka grup). Serwery, które ma tylko jedno konto grupy, dają informację z poleceniem `ccam mcp import`, które udostępnia je całej grupie. Konto niezalogowane do serwerów MCP, do których zalogowały się inne konta, dostaje ostrzeżenie z prośbą o zalogowanie się przez `/mcp` (ccam nigdy nie kopiuje logowań). Bez naprawy.
9. **Format odpowiedzi o użyciu**. Pyta endpoint użycia o kolejne konta, z pominięciem pamięci podręcznej, aż któreś odpowie; na wszystkie zapytania ma łącznie 4 sekundy. Przy `usage_source = "claude"` zamiast tego pyta Claude Code o jedno konto. Jeśli odpowiedzi nie da się już przetworzyć, ostrzega, że `ccam usage` korzysta zastępczo z pamięci podręcznej paska stanu; gdy nie odpowiedziało żadne konto, podaje to jako informację (`could not check the usage response format: …`). To jedyne sprawdzenie, które korzysta z sieci.
10. **Skróty**. Tylko gdy któreś konto ma skrót. Brakujące linki w `~/.local/bin` to ostrzeżenie; tak samo skróty utworzone przez ccam, które wciąż uruchamiają starszą, podmienioną lub przeniesioną wersję ccam (`shortcuts in <bin> that run another ccam (one replaced or moved): …`). `--fix` tworzy i odnawia wyłącznie linki, które ccam utworzył i zapisał w `~/.local/state/ccam/shortcuts.json`, i nigdy nie zmienia innych plików. Ostrzeżenie kończy się `→ fixed` tylko wtedy, gdy udało się utworzyć każdy z tych linków; jeśli któregoś się nie dało, ccam dopisuje przyczynę. Skrót, który uruchamia inny, wciąż zainstalowany ccam, działa, więc `ccam doctor` wymienia go tylko jako informację; `--fix` kieruje go na bieżący plik binarny ccam. Folder bin spoza `PATH` to ostrzeżenie, którego ccam nie naprawia.
11. **Foldery**. Tylko gdy istnieją wpisy [`ccam folder`](/features/folder). Wpis, którego konto nie istnieje, to błąd, a wpis, którego folderu już nie ma, to ostrzeżenie. ccam nie naprawia żadnego z nich, bo usunięcie wpisu zmieniłoby to, które konto się tam uruchamia.
12. **Grupy i ustawienia**. Ostrzeżenia dotyczą członka grupy, który nie jest kontem, konta, którego nazwa stała się w międzyczasie poleceniem ccam (uruchamiaj je przez `ccam run <name>` albo zmień mu nazwę), nieznanej wartości `theme` lub `usage_source` oraz wierszy `config.toml`, których ccam nie odczytuje. Te ostatnie to zwykle ustawienie umieszczone pod tabelą `[[group]]`, `[[profile]]` lub `[[folder]]`, przez co staje się ono częścią tej tabeli (`config.toml line 43: relay is read as part of the [profile.login] table above it; settings for all accounts go above the first [[group]], [[profile]] or [[folder]]`); dopóki tego nie poprawisz, polecenia zmieniające konfigurację odmawiają działania. Bez naprawy.
13. **Loginy**. Odczytuje z `.claude.json` każdego folderu, na jakie konto jest zalogowany. Folder zalogowany teraz na inne konto niż to, które zapisało `ccam login` (na przykład po `/login` w trakcie sesji), to ostrzeżenie; jeśli konto nie ma zapisu logowania, bo na przykład zostało zaimportowane albo utworzone przez starszą wersję ccam, ccam porównuje zapisany adres e-mail. Folder zalogowany na to samo konto Claude co inny folder to także ostrzeżenie: oba mają wtedy wspólne limity użycia. Folder z tym samym tokenem logowania co inny, czyli skopiowany folder (także `~/.claude` zwykłego `claude`), to błąd, bo ten, który pierwszy odnowi token, wyloguje drugi; uruchom `ccam login <name>`, żeby dać mu własny login. Bez naprawy.
14. **`auto_switch`**. Tylko gdy ustawiono `auto_switch = true`. Informacja w ramce `General` wyjaśnia, co robi `auto_switch`, i prowadzi do [opisu tej funkcji](/features/auto-switch). Dla każdego planu z miejscami wśród kont (Claude Team, Claude Enterprise) osobny wiersz wymienia te konta, wyjaśnia, że `auto_switch` przenosi sesję między miejscami jednej organizacji, przytacza zasadę Anthropic dotyczącą miejsc z linkiem do centrum pomocy i zostawia decyzję tobie. Wersje Claude Code starsze niż 2.1.214, które nie przekazują hookom swojego procesu (`CLAUDE_PID`), dają tam ostrzeżenie, bo wtedy żadnej sesji nie da się przenieść.

    Konto bez pluginu ccam albo z wyłączonym pluginem dostaje we własnej ramce ostrzeżenie z poleceniem, które naprawia to w Claude Code: `auto_switch is on, but work does not have the ccam plugin, so its sessions are not moved. In Claude Code as work: /plugin install ccam --marketplace jhyunwoo/ccam` (albo `/plugin enable ccam@ccam`). ccam pomija konta z kluczem API. W systemie Windows jedyny wiersz to `auto_switch is ignored on Windows; with relay = true, /ccam:switch followed by /exit still moves a conversation to another account.` Bez naprawy.

Zanim ccam sprawdzi konta, zgłasza w ramce `General` błąd, jeśli **zmiana grup** zatrzymała się w połowie: ``the last group change stopped halfway (ccam doctor --fix finishes it; noted in ~/.local/state/ccam/group-change.json)``. `--fix` kończy ją w zaplanowanej kolejności, z odpowiedziami udzielonymi wcześniej przy jej konfliktach; do tego czasu nie da się rozpocząć żadnej innej zmiany grup, zmiany nazwy ani usunięcia konta. Dopóki zmiana nie zostanie dokończona, ccam tylko tworzy brakujące linki kont, których dotyczy. Jeśli nie da się jej dokończyć, komunikat błędu mówi, że usunięcie tego pliku oznacza rezygnację z reszty zmiany.

`ccam --dry-run doctor --fix` pokazuje kolejność (`--fix finishes it in its order (b, a, c), with the answers given to its conflicts`) i to, co część zmiany przypadająca na każde konto odłożyłaby do kopii zapasowej. Zmiana grup, którą właśnie wykonuje inny proces ccam, to informacja, a dopóki trwa, `--fix` nie naprawia żadnych linków współdzielenia (`its share links are not repaired while another ccam changes the groups; …`). Podczas naprawy `--fix` trzyma blokadę `~/.local/state/ccam/group-change.lock`, a po dokończeniu zmiany ponownie wczytuje `config.toml`.

### Naprawa linków współdzielenia

Przy uruchamianiu konta ccam od razu tworzy brakujący link, ale zatrzymuje się przy wszystkim, co mogłoby skończyć się utratą danych, i odsyła tutaj:

```console
$ ccam work
ccam: stopped because of share link problems:
  /home/me/.local/share/ccam/profiles/work/CLAUDE.md: set to shared but is a real file, not a link
Repair them with `ccam doctor --fix`, then run again
```

Przy każdym problemie z linkami współdzielenia `--fix` planuje współdzielenie konta od nowa, przyjmując jego bieżące ustawienia jednocześnie za stan dotychczasowy i docelowy, a potem wykonuje ten plan. ccam wyprowadza każdy krok z tego, co jest na dysku, więc powstaje taki sam plan, jaki dałaby zmiana przez `ccam group`, a naprawa podlega tym samym zasadom co dołączenie do grupy.

<!-- motion:doctor-repair -->

W tym przykładzie `settings.json` jest zwykłym plikiem. Grupa ma już inny `settings.json`, więc konflikt rozstrzyga domyślny wybór, `keep group`, i zostaje kopia grupy. Plik konta trafia do `.ccam-backup/<time>/settings.json` w folderze konta, a ccam tworzy w tym miejscu link do grupy. `--fix` informuje o tym komunikatem `settings.json differed from the group's copy, which it now uses; this account's copy is in …`. Inne przypadki:

- Jeśli grupa nie ma jeszcze kopii, ccam przenosi do niej plik konta, który staje się jej pierwszą zawartością.
- Z folderu ccam przenosi do grupy pliki, których grupa nie ma. ccam usuwa pliki identyczne z kopią grupy, a te, które się różnią, trafiają do kopii zapasowej i są wymienione w notatce (`projects: 1 file differs from the group's copy (-w/memory/MEMORY.md); the group's is kept, the account's stays in …`).
- Brakujący folder grupy ccam tworzy na samym początku.
- Dla `history.jsonl` domyślny wybór to `merge by line`: najpierw wiersze grupy, potem twoje nowe. Poprzednia kopia grupy trafia do `.ccam-backup/<time>/group/`.
- ccam zastępuje link do innej grupy. Link do folderu spoza ccam trafia do kopii zapasowej, a jego zawartość zasila grupę, jeśli ta jest pusta.
- ccam usuwa link pozostały po elemencie, który jest teraz lokalny, a konto dostaje kopię zawartości grupy.

Poza usuwaniem linków i plików identycznych z kopią grupy każdy krok przenosi dane do grupy albo do folderu kopii zapasowej. Nic nie ginie.

## Bezpieczeństwo i przypadki brzegowe

- Samo `ccam doctor` nigdy niczego nie zmienia. W skryptach, dla pewności, używaj `--dry-run` razem z `--fix`.
- Dla działającego konta, niezależnie od tego, jak uruchomiono Claude Code, `doctor --fix` tylko tworzy brakujące linki i brakujące foldery grup, co niczego nie niszczy. Gdy zostaje coś więcej, dopisuje `` is running; quit Claude Code there, then run `ccam doctor --fix` again to repair the rest ``, bo sesja wciąż zapisuje pliki, które naprawa by przeniosła.
- Jeśli naprawa współdzielenia się nie powiedzie, ccam zgłasza dla tego konta `could not repair share links: <error>` i pomija sprawdzenie jego nieznanych wpisów. Pozostałe konta sprawdza dalej.
- Jeśli zmiana przez `ccam group` zatrzyma się w połowie, nowe grupy są już zapisane, a zmiana jest odnotowana w `~/.local/state/ccam/group-change.json`; ccam każe ją dokończyć poleceniem `ccam doctor --fix`, które wykonuje resztę, łącznie z krokami MCP.
- ccam zgłasza dowiązany symbolicznie `.credentials.json`, wygasły login i dane uwierzytelniające w środowisku, ale nigdy ich nie zmienia.
- ccam zapisuje przepisane rejestry pluginów atomowo, ale nie kopiuje ich do `.ccam-backup/`.

## Powiązane

- [Współdzielenie między kontami](/features/share)
- [Kopiowanie istniejącej konfiguracji](/features/migrate)
- [Opis poleceń](/docs/commands)
