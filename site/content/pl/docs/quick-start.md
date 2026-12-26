---
title: "Pierwsza konfiguracja"
metaTitle: "Pierwsza konfiguracja: przełączanie kont Claude Code"
description: "Skonfiguruj ccam od zera: dodaj konta Claude Code, przenieś ustawienia, nadaj kontom skróty takie jak ccwork, włącz plugin i sprawdzaj użycie."
updated: 2026-12-26
order: 2
translation: machine
sourceHash: "a786d54356d8"
---

Ta strona przeprowadzi cię od świeżej instalacji do kont, między którymi przełączasz się jednym słowem. Najpierw [zainstaluj ccam](/docs/install); do działania potrzebuje Claude Code. Jeśli już korzystasz z Claude Code, przed rozpoczęciem przeczytaj sekcję [Używasz już ~/.claude?](#already-using-claude) na końcu tej strony.

## 1. Dodaj pierwsze konto

```sh
ccam add
```

Kreator pyta o nazwę, na przykład `personal` lub `work`, o to, co konto ma współdzielić z pozostałymi kontami, i o to, czy utworzyć polecenie skrótu (zobacz krok 3). Potem uruchamia `claude auth login`, które otwiera stronę logowania w przeglądarce. Gdy pracujesz na zdalnej maszynie, przeglądarka może trafić na stronę `http://localhost:…/callback`, która się nie wczytuje; wklej wtedy ten adres do terminala, a ccam dokończy logowanie. Po zalogowaniu zobaczysz:

```console
✓ personal (me@example.com) added
  no shortcut (add one with `ccam shortcut personal ccpersonal`)
```

## 2. Przenieś dotychczasowe ustawienia

Jeśli korzystasz już z Claude Code, ustawienia, `CLAUDE.md` i rozszerzenia masz w `~/.claude`, a serwery MCP w `~/.claude.json`. Po dodaniu pierwszego konta kreator proponuje skopiowanie ich do współdzielonej grupy `default`, żeby dostało je każde konto. Jeśli odmówisz albo dodasz konto bez kreatora, uruchom polecenie samodzielnie:

```sh
ccam migrate
```

W obu przypadkach ccam pokazuje, co skopiuje, i najpierw pyta o zgodę. `~/.claude` tylko odczytuje, nigdy nie kopiuje loginu, a historię rozmów pomija, chyba że dodasz `--history`. Szczegóły opisuje sekcja [Kopiowanie istniejącej konfiguracji](/features/share#copy-an-existing-setup).

## 3. Dodaj drugie konto

```sh
ccam add work
```

Kreator pomija pytanie o nazwę, bo podano ją w wierszu poleceń, i pokazuje grupy do wyboru z zaznaczoną grupą `default`. Tym razem nadaj kontu własne polecenie skrótu, na przykład `ccwork`, żeby uruchamiać je jednym słowem. Po wyborze grup kreator pyta:

```console
 Create a shortcut command for work? [y/N]
 A command such as ccwork that opens Claude Code as this account.
```

Naciśnij `y`, a potem wpisz nazwę albo naciśnij Enter, żeby użyć proponowanej:

```console
 Shortcut name [ccwork]: █
 a-z, 0-9, '.', '-' and '_'; Enter alone uses ccwork
```

Następnie zaloguj się w przeglądarce na drugie konto. ccam potwierdza dodanie konta i jego skrót:

```console
✓ work (work@example.com) added
  shortcut: ccwork
```

## 4. Przełączaj konta

`ccam work` uruchamia Claude Code jako konto work. Skrót, którego nie utworzono w kreatorze, możesz dodać w każdej chwili:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Teraz każde z tych poleceń uruchamia Claude Code jako konto work (`2` to jego numer w `ccam list`):

```sh
ccwork
ccam work
ccam 2
```

Samo `ccam` otwiera [panel](/features/dashboard): przejdź do konta strzałkami albo wpisz jego numer, a potem naciśnij Enter. Wszystkie sposoby uruchamiania konta opisuje strona [Przełączanie kont](/features/launch).

Wszystko, co wpiszesz po skrócie lub nazwie konta, trafia do Claude Code bez zmian, więc nadal używasz znanych opcji:

```sh
ccwork --resume
ccam work -p "fix the failing test" --output-format json
cat error.log | ccwork -p "what caused this?"
```

## 5. Włącz plugin i pasek stanu

Dwa kolejne kroki ułatwiają pracę z limitami użycia. Najpierw zainstaluj plugin ccam w Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Plugin informuje, gdy sesja zatrzyma się na limicie użycia, i zapisuje ten limit, żeby ccam nie wybrał tego konta ponownie zbyt wcześnie. Dodaje też `/ccam:switch` i pozwala Claude przekazywać części zadania innym twoim kontom przez `ccam agent`. Wystarczy zainstalować go raz: grupa `default` współdzieli rozszerzenia i `settings.json`, więc plugin trafia do każdego konta w tej grupie. `ccam ext` pokazuje, które konta go ładują. [Skille i pluginy](/docs/skills) wyjaśniają, do czego służy każdy skill i polecenie.

Potem dodaj nazwę konta i jego użycie do paska stanu Claude Code:

```sh
ccam statusline install
```

Pasek stanu pokazuje teraz na przykład `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h` (pasek i czas do resetu dla każdego limitu), więc limit cię nie zaskoczy.

## 6. Wybierz, co współdzielić

Domyślnie konta współdzielą przez grupę `default` serwery MCP, `settings.json`, globalny `CLAUDE.md` i rozszerzenia (agenci, polecenia, skille i pluginy). Historii rozmów nie współdzielą. Dodaj ją do grupy, jeśli chcesz kontynuować rozmowy na innych kontach:

```sh
ccam group set default --add history
```

Zanim cokolwiek zmieni, ccam pokazuje, co przeniesie na każdym koncie. Szczegóły znajdziesz na stronie [Współdzielenie między kontami](/features/share).

## 7. Sprawdzaj użycie i pracuj dalej mimo limitu

```sh
ccam usage
ccam next --continue
```

`ccam usage` pokazuje 5-godzinne i tygodniowe użycie wszystkich kont ([Użycie wszystkich kont](/features/usage)). Gdy konto osiągnie limit, `ccam next --continue` otwiera tę samą rozmowę na następnym koncie, a `/ccam:switch` robi to samo z poziomu Claude Code ([Kontynuacja po osiągnięciu limitu](/features/next)). W systemach Linux i macOS przeniesienie może wykonać za ciebie [automatyczne przełączanie](/features/auto-switch). Części długiego zadania Claude może też przekazać innym twoim kontom przez [`ccam agent`](/features/agent).

## Używasz już ~/.claude?

Zarejestruj ten folder, zamiast logować się od nowa:

```sh
ccam import
```

Folder zostaje na swoim miejscu, a zwykłe `claude` działa tak jak wcześniej.
