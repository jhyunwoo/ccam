---
title: "Polecenia skrótów"
description: "Nadaj kontu własne polecenie, na przykład ccwork, przez ccam shortcut, a linki w ~/.local/bin odtwórz poleceniem ccam shims install."
updated: 2026-11-29
order: 8
translation: machine
sourceHash: "c0028a6ba8c7"
---

Skrót to polecenie o wybranej przez ciebie nazwie, które uruchamia Claude Code jako jedno konto: `ccwork --resume` robi to samo co `ccam work --resume`. Skrót jest linkiem do ccam w `~/.local/bin`, więc działa w bash, zsh, skryptach i wszędzie tam, gdzie programy uruchamia się z `PATH`. Skróty są opcjonalne; utwórz je dla kont, które uruchamiasz często.

## Użycie

### Tworzenie skrótu

```sh
ccam shortcut work ccwork
ccam shortcut 2 ccside
ccam add side --shortcut ccside
```

`ccam shortcut work ccwork` tworzy polecenie `ccwork`, które uruchamia Claude Code jako `work`; `ccam shortcut 2 ccside` robi to samo dla konta o numerze 2. Przy dodawaniu konta `--shortcut` tworzy jego skrót w tym samym kroku:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Konto ma najwyżej jeden skrót, zapisany jako `shortcut` w `~/.config/ccam/config.toml`. Kreator `ccam add` pyta `Create a shortcut command for <name>? [y/N]`, a potem `Shortcut name [cc<name>]:`. Poza kreatorem `ccam add` tworzy skrót tylko z `--shortcut`. `ccam list` pokazuje skrót każdego konta albo `-`.

Nazwa musi spełniać te zasady, sprawdzane w podanej kolejności:

- ma od 1 do 64 znaków spośród `a-z`, `0-9`, `.`, `-` i `_` i zaczyna się literą lub cyfrą;
- nie jest `ccam`, `claude` ani poleceniem ccam, takim jak `run` czy `usage`;
- nie jest skrótem innego konta;
- nie jest istniejącym plikiem w `~/.local/bin`, chyba że to link utworzony przez ccam (na przykład własny skrót tego konta);
- nie jest nazwą innego pliku wykonywalnego w twoim `PATH`.

Te same zasady ccam sprawdza przy wczytywaniu `config.toml`. Jeśli ręcznie zmienisz skrót tak, że nie pasuje do wzorca, brzmi `claude` lub `ccam` albo używają go dwa konta, każde polecenie kończy się błędem wskazującym konto, dopóki tego nie poprawisz.

Z `--dry-run` polecenie `ccam shortcut` sprawdza nazwę i wypisuje `Would set the shortcut of work to ccwork.`, niczego nie zapisując ani nie tworząc linku.

### Wyświetlanie, zmiana nazwy i usuwanie skrótu

```sh
ccam shortcut work
ccam shortcut work ccw
ccam shortcut work --remove
```

`ccam shortcut work` bez polecenia pokazuje skrót konta. Gdy podasz nowe polecenie, ccam zmienia nazwę skrótu: usuwa stary link i tworzy nowy. `--remove` usuwa skrót i jego link. Z `--dry-run` ccam przy usuwaniu wypisuje `Would remove ccwork, the shortcut of work.` i niczego nie zmienia.

```console
$ ccam shortcut work ccw
✓ shortcut for work: ccw (was ccwork)
$ ccam shortcut work --remove
✓ ccw removed; work has no shortcut now
$ ccam shortcut work
work: none (add one with `ccam shortcut work ccwork`)
```

Jeśli podasz polecenie razem z `--remove`, ccam kończy działanie z błędem `give a command or --remove, not both`. Jeśli ustawisz nazwę, którą konto już ma, ccam wypisuje `work: ccwork (unchanged)` i odtwarza link, gdy go brakuje.

### Używanie skrótu

```sh
ccwork -p "summarise" --output-format json
```

Skrót przekazuje każdy argument do Claude Code, tak samo jak `ccam <name>` przekazuje wszystko, co stoi po nazwie. Dotyczy to także `--dry-run` i `--help`: aby podejrzeć uruchomienie, użyj `ccam --dry-run work`.

### Odtwarzanie linków

```sh
ccam shims install
```

`ccam shims install` tworzy każdy brakujący link skrótu i kieruje nieaktualne na plik binarny ccam, którym uruchamiasz to polecenie, na przykład po przeniesieniu ccam. Plik, który blokuje jeden skrót, nie zatrzymuje pozostałych. Polecenie nie przyjmuje argumentów i odrzuca `--dry-run` komunikatem `` ccam: --dry-run is not supported by `ccam shims install`; nothing was changed ``.

## Jak to działa

Zanim ccam zapisze nazwę skrótu, sprawdza ją w folderze bin i w każdym innym folderze z `PATH`:

<!-- motion:shortcuts-check -->

Nazwa przechodzi kolejno przez sprawdzenia. Obok każdego sprawdzenia widać nazwę, którą odrzuca: `Work` nie pasuje do wzorca, `run` jest poleceniem ccam, `ccside` należy do innego konta, `ccfile` to istniejący plik w `~/.local/bin`, a `git` przesłoniłby `/usr/bin/git`. ccam zapisuje nazwę i tworzy dla niej link tylko wtedy, gdy przejdzie ona wszystkie sprawdzenia.

1. ccam dopasowuje nazwę do `^[a-z0-9][a-z0-9._-]{0,63}$`, a potem porównuje ją z nazwami poleceń ccam i ze skrótami innych kont. Sprawdza `~/.local/bin/<name>`, a w każdym innym folderze z `PATH` odrzuca plik wykonywalny o tej nazwie, który nie jest linkiem do ccam.
2. ccam zapisuje `config.toml` przez plik tymczasowy, `fsync` i `rename`.
3. ccam usuwa link starego skrótu, ale tylko jeśli jest to link do ccam.
4. ccam przechodzi przez wszystkie skonfigurowane skróty w kolejności nazw i tworzy każdy brakujący link: dowiązanie symboliczne do rzeczywistej ścieżki pliku binarnego ccam. Plik, który blokuje jeden skrót, nie zatrzymuje pozostałych; komunikat o błędzie wymienia każdy taki skrót.

ccam zapisuje w `~/.local/state/ccam/shortcuts.json` każdy utworzony link i plik binarny, który ten link uruchamia. Link uznaje się za należący do ccam, gdy wskazuje ścieżkę ccam albo gdy link i ścieżka ccam prowadzą do tego samego pliku. Zapisany link, którego plik binarny od tamtej pory przeniesiono lub podmieniono (przeniesienie pliku binarnego ccam do innego folderu, ponowna instalacja), jest nieaktualny, więc ccam kieruje go na bieżący plik binarny ccam. Zapisany link do innej zainstalowanej kopii ccam zostaje bez zmian. Każde usuwanie i każde sprawdzenie przed nadpisaniem przechodzi przez te testy, więc ccam nie zmienia plików, których nie utworzył, takich jak twoja własna kopia ccam albo link utworzony przez ciebie.

Gdy uruchamiasz skrót, ccam potrzebuje tylko wpisanej nazwy:

<!-- motion:shortcuts-link -->

Powłoka znajduje `ccwork` w `PATH`, jądro podąża za linkiem i uruchamia plik binarny ccam, a nazwa, pod którą go uruchomiono (`argv[0]`), to nadal `ccwork`. Gdy ccam zostanie uruchomiony pod nazwą inną niż `ccam`, raz wczytuje `config.toml` i znajduje konto, którego `shortcut` ma tę nazwę. Potem wykonuje te same kroki co [`ccam <name>`](/features/launch), z już wczytaną konfiguracją, i przekazuje twoje argumenty do `claude` bez zmian.

Dlaczego dowiązanie symboliczne, a nie alias powłoki czy skrypt opakowujący? Dowiązanie działa w każdej powłoce i w skryptach, nie wymaga uruchamiania dodatkowej powłoki, co kosztowałoby około 1–2 ms, a uruchomienie nadal czyta jeden plik. `scripts/perf-check.sh` mierzy skrót narzędziem `hyperfine` i stosuje ten sam limit 10 ms (p95) co dla `ccam <name>`.

### W systemie Windows

Skrót to `ccwork.exe` w `%USERPROFILE%\.local\bin`, a ccam przed wyszukaniem odcina `.exe` (bez względu na wielkość liter), więc `ccwork`, `ccwork.exe` i `CCWORK.EXE` uruchamiają `work`. ccam najpierw tworzy dowiązanie symboliczne, na które Windows pozwala w Trybie dewelopera albo administratorowi. Bez tego uprawnienia tworzy dowiązanie twarde: drugą nazwę tego samego pliku `ccam.exe`, która nie wymaga żadnych uprawnień. Dowiązanie twarde uznaje się za należące do ccam, gdy jest tym samym plikiem co `ccam.exe`.

Dowiązanie twarde zawsze uruchamia plik, z którego powstało, więc gdy `ccam update` wstawia nowy plik w miejsce `ccam.exe`, odnawia każdy skrót będący dowiązaniem twardym i wypisuje `✓ shortcut ccwork renewed`. Ponowne uruchomienie `install.ps1` robi to samo przez `ccam shims install` (`OK 2 shortcuts now run the new ccam`). Tak samo działają `ccam shims install` i `ccam doctor --fix` dla każdego skrótu, który jest kopią starszej wersji ccam. Sprawdzenie nazwy szuka w pozostałych folderach `PATH` nazwy `<name>` z każdym rozszerzeniem z `PATHEXT` (`.exe`, `.cmd` i tak dalej).

Skrót wpisuj w powłoce (PowerShell, cmd.exe, Git Bash). Dowiązanie symboliczne otwarte z Eksploratora plików, okna Uruchamianie albo przez `Start-Process` startuje jako zwykłe `ccam`, które zamiast konta otwiera panel.

## Bezpieczeństwo i przypadki brzegowe

- **Link, którego nie używa żadne konto.** Jeśli link do ccam w `~/.local/bin` ma nazwę, której nie używa żadne konto, na przykład po ręcznej edycji `shortcut` w `config.toml`, ccam nie przechodzi na konto domyślne. Zatrzymuje się z komunikatem `` ccam: ccold is not the shortcut of any account (see `ccam list`, `ccam shortcut`) ``. Ustaw nazwę ponownie przez `ccam shortcut` albo usuń link.
- **Istniejące pliki.** ccam nigdy nie zastępuje pliku, którego nie utworzył. `ccam shims install` zgłasza `<path> already exists and is not a ccam link, so it was left alone` i mimo to tworzy pozostałe linki. `ccam add` i `ccam import` wypisują wtedy `shortcut: ccwork (not created; see above)`.
- **Przeniesiony plik binarny ccam.** Po przeniesieniu pliku binarnego ccam linki utworzone przez ccam wskazują ścieżkę, która już nie istnieje. `ccam shims install` (albo `ccam doctor --fix`) kieruje je na plik binarny ccam, którym uruchamiasz to polecenie.
- **Zmiana nazwy i usuwanie.** `ccam rename` zachowuje nazwę skrótu, a link dalej działa, bo wskazuje na ccam, a ccam szuka nazwy w `config.toml`. `ccam remove` usuwa link konta. `ccam shortcut <account> <new>` usuwa stary link, zanim utworzy nowy.
- **PATH.** Gdy ccam tworzy link, a `~/.local/bin` nie ma w twoim `PATH`, wypisuje `Note: /home/me/.local/bin is not in PATH. Add it to ~/.bashrc or ~/.zshrc:`, a pod spodem wiersz `export PATH=...` do dodania. W systemie Windows wypisuje zamiast tego wiersz PowerShell, który dodaje folder do `PATH` twojego użytkownika.
- **Późniejsze sprawdzanie.** `ccam doctor` zgłasza `missing shortcuts in /home/me/.local/bin: ccwork` oraz skróty uruchamiające starszą wersję ccam i ostrzega, gdy folderu nie ma w `PATH`. `ccam doctor --fix` tworzy brakujące linki i odnawia nieaktualne, a `→ fixed` wypisuje tylko przy tych, które utworzył. Skrót, który uruchamia inny, nadal zainstalowany ccam, działa, więc `ccam doctor` wymienia go tylko informacyjnie. `ccam doctor --fix` kieruje go na plik binarny ccam, którym uruchamiasz to polecenie, a `ccam add` i `ccam import` pokazują go jako ``shortcut: ccwork (runs another ccam, <path>; `ccam doctor --fix` points it at this one)``.

## Powiązane

- [Przełączanie kont](/features/launch)
- [Dodawanie kont](/features/accounts)
- [Opis poleceń](/docs/commands#shortcuts)
- [Instalacja ccam](/docs/install)
