---
title: "Przełączanie kont"
description: "Uruchamiaj Claude Code jako dowolne konto: przez ccam <name>, numer konta, skrót taki jak ccwork albo panel. Argumenty trafiają do claude bez zmian."
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

Konto przełączasz, uruchamiając Claude Code jako wybrane konto: przez `ccam work`, `ccam 2`, skrót taki jak `ccwork` albo panel. Wszystko po nazwie trafia do `claude` bez zmian, więc używaj ccam wszędzie tam, gdzie zwykle wpisujesz `claude`: w terminalu, w skrypcie albo z danymi przekazanymi potokiem. Sesja zostaje na swoim koncie, dopóki się nie zakończy; jak przenieść rozmowę na inne konto, opisuje strona [Kontynuacja po osiągnięciu limitu](/features/next).

## Użycie

### Uruchamianie konta

```sh
ccam work
ccam 2
ccam run work
```

`ccam work` uruchamia Claude Code jako konto `work`, a `ccam 2` jako konto z numerem 2 w `ccam list`. `ccam run work` to długa forma `ccam work`; `ccam run` bez nazwy uruchamia konto przypisane do folderu albo konto domyślne ([niżej](#without-an-account-name)). Nazwy kont nie mogą być nazwami poleceń ccam, takimi jak `add`, `list`, `run` czy `usage`, więc `ccam <word>` nigdy nie jest niejednoznaczne.

### Przekazywanie argumentów do Claude Code

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

ccam nie odczytuje argumentów podanych po nazwie konta. Przekazuje je do `claude` w tej samej kolejności, więc `ccam work --resume` uruchamia `claude --resume` jako `work`, a `ccam work --help` pokazuje pomoc Claude Code. `--` po nazwie jest opcjonalne. Standardowe wejście, kod wyjścia i sygnały działają tak samo jak w `claude`, więc możesz przekazywać dane potokiem i uruchamiać ccam ze skryptów.

Własne opcje ccam odczytuje tylko przed nazwą konta. Są to `--dry-run` i `--fallback` (opisane niżej), `--no-auto-switch`, która przy włączonym `auto_switch` [pozostawia sesję na jej koncie](/features/auto-switch#keep-one-session-on-its-account), `-v` lub `--version` jako pierwszy argument, które wypisuje `ccam <version>`, oraz `-h` lub `--help`, które pokazuje pomoc ccam, gdy wpiszesz `ccam --help` lub `ccam run --help`. Po nazwie każdy argument należy do Claude Code, także `--dry-run` i `--help`.

### Polecenia skrótów

Skrót to osobne polecenie dla jednego konta, na przykład `ccwork` dla `work`. `ccam add` proponuje jego utworzenie, a `ccam shortcut` pozwala dodać go później:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

`ccwork --resume` robi wtedy to samo co `ccam work --resume`. Zmianę nazwy, usuwanie i skróty w systemie Windows opisuje strona [Polecenia skrótów](/features/shortcuts).

### Panel

`ccam` bez argumentów otwiera [panel](/features/dashboard), gdy standardowe wejście i wyjście są terminalem, a w przeciwnym razie wypisuje `ccam list`. Przejdź do konta (strzałkami albo wpisując jego numer) i naciśnij `Enter`, żeby je uruchomić; `n` uruchamia konto z największym zapasem, a `o` proponuje `--continue`, `--resume` lub inne argumenty. Panel zamyka się przed startem Claude Code, więc terminal najpierw wraca do normalnego stanu.

### Bez nazwy konta

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

Jeśli pierwszy argument zaczyna się od `-` i nie jest własną opcją ccam, konto wybiera za ciebie ccam i przekazuje do Claude Code wszystkie argumenty. Używa konta ustawionego dla bieżącego folderu przez [`ccam folder`](/features/folder), a jeśli takiego nie ma, konta domyślnego: ustawionego przez `ccam use` albo, gdy żadnego nie ustawiono, konta z najniższym numerem ([szczegóły](/docs/account-selection#starting-without-an-account-name)).

`ccam use work` ustawia `work` jako konto domyślne. `ccam folder work ~/code/company` przypisuje `work` do tego folderu i wszystkich jego podfolderów, niezależnie od konta domyślnego.

### Podgląd uruchomienia

```sh
ccam --dry-run work -p "fix the tests"
```

`--dry-run` wypisuje polecenie, które ccam by uruchomił, i kończy działanie bez startu Claude Code. Możesz jej użyć w postaci `ccam --dry-run work`, `ccam run --dry-run work` i `ccam --dry-run` (dla konta folderu albo domyślnego), a `--dry-run` i `--fallback` mogą wystąpić w dowolnej kolejności.

Próbne uruchomienie wypisuje jeden wiersz, który można wkleić do powłoki, a w systemie Windows do PowerShell. Wiersz zaczyna się od zmian w środowisku: zawsze `CLAUDE_CONFIG_DIR` i `CCAM_PROFILE`, `env -u <name>` dla każdej usuwanej zmiennej (na przykład odziedziczonej `CCAM_RELAY`), a dla [konta z kluczem API](/features/api) także jego endpoint, model i źródło klucza (`ANTHROPIC_API_KEY="$WORK_KEY"`), ale nigdy sam klucz:

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

Wiersz dla PowerShell przywraca potem poprzednie wartości zmiennych, tak jak `VAR=x cmd` w powłoce, i przekazuje Claude Code jego wiersz poleceń przez `Start-Process`, więc Windows PowerShell 5.1 i PowerShell 7 wykonują go tak samo. Gdy uruchomienie ustawia zmienną na pustą wartość, pod spodem pojawia się wiersz `#` z uwagą, że PowerShell starszy niż 7.5 nie ustawia takiej zmiennej, tylko ją usuwa. Przy `claude.cmd` zainstalowanym przez npm wiersz uruchamia to samo polecenie `cmd.exe`, którego użyłoby zwykłe uruchomienie ([niżej](#safety-and-edge-cases)), a argument, który uruchomienie by tam odrzuciło, powoduje błąd także w próbnym uruchomieniu.

### Ponowne uruchomienie po osiągnięciu limitu

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback` służy do przebiegów z `-p` i `--print`. Gdy konto osiągnie limit użycia, ccam uruchamia to samo polecenie ponownie jako zalogowane konto z największym zapasem i przekazuje dalej tylko wyjście przebiegu, który się zakończył ([jak ccam decyduje](/features/next#run-again-at-the-limit)). Bez `-p` ccam się zatrzymuje i odsyła do `ccam next --auto --continue`.

## Jak to działa

Uruchomienie przez ccam opóźnia start Claude Code o około 4 ms. ccam odczytuje `~/.config/ccam/config.toml`, znajduje konto, sprawdza linki między folderem konta a jego grupami, dodaje serwery MCP grupy, zapisuje sesję i zastępuje się procesem `claude` z `CLAUDE_CONFIG_DIR` ustawionym na folder konta i `CCAM_PROFILE` ustawionym na jego nazwę. Żaden proces ccam nie działa dalej, chyba że włączysz `relay` lub [`auto_switch`](/features/auto-switch). Każdy krok opisuje strona [Jak działa ccam](/docs/how-it-works#starting-claude-code).

### Remote Control

`ccam work rc` (albo `ccam work remote-control`) uruchamia Remote Control Claude Code jako `work`. Sesje Remote Control odczytują serwery MCP tylko z `.claude.json` konta, więc gdy konto współdzieli serwery MCP, ccam najpierw proponuje ich skopiowanie do tego pliku ([Remote Control z ccam](/guides/remote-control)).

## Bezpieczeństwo i przypadki brzegowe

- Gdy w powłoce ustawiono `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` lub `ANTHROPIC_AUTH_TOKEN`, Claude Code może użyć tego klucza lub tokena zamiast loginu konta, więc przed startem ccam ostrzega o tym na standardowym wyjściu błędów (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`). ccam tylko odczytuje te zmienne, a [konto z kluczem API](/features/api) je czyści.
- Przy nieznanej nazwie lub numerze ccam zatrzymuje się z komunikatem `no account "<name>"` i odsyła do `ccam list`. Gdy nie ma żadnych kont, ccam prosi o dodanie konta przez `ccam add <name>`.
- Jeśli współdzielona ścieżka stała się zwykłym plikiem albo wskazuje niewłaściwe miejsce, ccam zatrzymuje się z komunikatem `stopped because of share link problems:`, wymienia problemy i prosi o uruchomienie `ccam doctor --fix`. Podczas uruchamiania nie przenosi żadnych danych.
- Jeśli w tym samym folderze działa inna sesja Claude Code, która współdzieli historię rozmów z tym kontem (ta sama grupa), ccam ostrzega, że historie mogą się pomieszać, i pyta `Run anyway? [y/N]`. ccam porównuje foldery po rozwiązaniu dowiązań symbolicznych. Bez terminala (standardowe wejście z `/dev/null` liczy się jako brak terminala) albo w zadaniu działającym w tle ccam pokazuje ostrzeżenie i działa dalej. Nowy przebieg `-p` zaczyna własną rozmowę, więc ostrzeżenia nie ma; ccam w ogóle nie sprawdza `--version`, `--help` ani podpoleceń, które nie otwierają rozmowy, takich jak `mcp`, `auth` czy `plugin`.
- `--dry-run` pomija synchronizację MCP, informację o nowych serwerach, uwagę o `mcp list`, sprawdzenie historii, znacznik sesji, tytuł i czas ostatniego użycia, a także nie wywołuje exec. Nadal sprawdza linki współdzielenia i tworzy brakujący link, tak jak zwykłe uruchomienie.
- Gdy `work` już działa, `ccam work rc` nie zmienia `.claude.json`, informuje o tym i uruchamia Remote Control bez serwerów grupy; żeby je skopiować, uruchom polecenie ponownie po zakończeniu sesji. Z `--dry-run` wypisuje komunikat, ale ani nie pyta, ani nie kopiuje.
- Przy `mcp_strategy = "sync"`, gdy synchronizacja się nie powiedzie, ccam wypisuje `ccam: MCP sync failed (launching anyway): …`, a Claude Code startuje z serwerami, które miał wcześniej.
- W systemie Windows ccam uruchamia `claude.cmd` zainstalowany przez npm w `cmd.exe` z pełną ścieżką, a każdy argument ujmuje w cudzysłów, żeby `cmd.exe` nie odczytał żadnego z nich jako własnej składni (`&`, `%PATH%`). Argumentu z podziałem wiersza nie da się tak przekazać, więc ccam go odrzuca i radzi zainstalować natywną wersję Claude Code.

## Powiązane

- [Polecenia skrótów](/features/shortcuts)
- [Konta według folderu](/features/folder)
- [Panel](/features/dashboard)
- [Jak działa ccam](/docs/how-it-works)
- [Remote Control z ccam](/guides/remote-control)
- [Opis poleceń](/docs/commands)
