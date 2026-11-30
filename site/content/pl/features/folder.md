---
title: "Konta według folderu"
description: "ccam folder sprawia, że folder i wszystko pod nim używają jednego konta, gdy uruchamiasz Claude Code bez nazwy konta, na przykład work dla kodu firmy."
updated: 2026-11-29
order: 9
translation: machine
sourceHash: "c3c62f05b28d"
---

`ccam folder` przypisuje konto do folderu, na przykład `work` do kodu firmy. Po `ccam folder work ~/code/company` każde uruchomienie bez nazwy konta w `~/code/company` lub jego podfolderach uruchamia Claude Code jako `work`. Poza tym folderem jak dotąd uruchamia się konto domyślne. Gdy podasz nazwę konta, jak w `ccam personal`, albo użyjesz skrótu takiego jak `ccpersonal`, ccam zawsze uruchamia właśnie to konto.

## Użycie

### Ustawianie konta folderu

```sh
ccam folder work ~/code/company
ccam folder personal
```

`ccam folder work ~/code/company` ustawia `work` jako konto dla `~/code/company` i wszystkich folderów poniżej. Konto podaj nazwą lub numerem, a folder jako ścieżkę względną lub bezwzględną; bez folderu, jak w drugim wierszu, ccam używa bieżącego. ccam zapisuje folder z rozwiązanymi dowiązaniami symbolicznymi, a jeśli ustawisz folder jeszcze raz, nowe konto zastąpi poprzednie. Z `--dry-run` ccam wypisuje zmianę, ale jej nie zapisuje.

```console
$ ccam folder work ~/code/company
✓ /home/me/code/company → work
  ccam without an account name starts work here and in every folder below.
```

### Przeglądanie folderów

```sh
ccam folder
```

`ccam folder` bez argumentów wyświetla foldery, które mają przypisane konto, a potem konto, którego ccam użyłby w bieżącym folderze, i powód tego wyboru:

```console
$ cd ~/code/company/api && ccam folder
/home/me/code/company → work

Here (/home/me/code/company/api): work, set for /home/me/code/company
```

### Usuwanie konta folderu

```sh
ccam folder --remove ~/code/company
```

`--remove` usuwa wpis dokładnie tego folderu, a jeśli żadnego nie podasz, bieżącego. W podfolderze, który tylko dziedziczy konto po folderze nadrzędnym, ccam wskazuje folder nadrzędny i niczego nie usuwa.

### Uruchamianie Claude Code w folderze

```sh
cd ~/code/company/api && ccam -p "summarise the open issues"
```

W `~/code/company` to polecenie działa jako `work`. Konta folderu używają te uruchomienia:

- `ccam -p "…"` i każde inne uruchomienie, którego pierwszy argument jest opcją dla Claude Code
- `ccam run` bez nazwy oraz `ccam --dry-run`
- `ccam --fallback -p "…"` przy pierwszej próbie
- panel, czyli samo `ccam`, który startuje z kursorem na koncie folderu, nawet gdy trafiasz do folderu przez dowiązanie symboliczne

## Jak to działa

Każdy folder to jeden wpis `[[folder]]` w `~/.config/ccam/config.toml`, czyli w pliku, który ccam i tak czyta przy każdym uruchomieniu:

```toml
[[folder]]
path = '/home/me/code/company'
account = 'work'
```

1. `ccam folder` zamienia folder na ścieżkę bezwzględną z rozwiązanymi dowiązaniami symbolicznymi i ją zapisuje. Ponowne ustawienie folderu zastępuje jego konto.
2. Przy uruchomieniu bez nazwy ccam sprawdza wpisy folderów. Gdy nie ma żadnych wpisów, od razu bierze konto domyślne.
3. W przeciwnym razie porównuje folder roboczy z każdym `path` jako ciągi znaków. Pasuje sam folder albo folder poniżej, nigdy folder, którego nazwa tylko zaczyna się od tych samych liter (`/code/company` nie obejmuje `/code/companyx`). Wygrywa najgłębszy wpis, więc `~/code` może używać konta `personal`, a `~/code/company` konta `work`.
4. Dopiero gdy folder roboczy w podanej postaci do niczego nie pasuje, ccam rozwiązuje jego dowiązania symboliczne i porównuje jeszcze raz.
5. W systemach Windows i macOS porównanie ignoruje wielkość liter, tak jak zwykle robią to ich systemy plików.

Poza `config.toml` ccam nie czyta żadnego pliku, więc uruchomienie w folderze nie dodaje mierzalnego czasu (4,0 ms z wpisami i bez nich, `hyperfine`, 300 przebiegów).

## Bezpieczeństwo i przypadki brzegowe

- `ccam rename` przenosi wpisy folderów na nową nazwę, a `ccam remove` usuwa wpisy usuniętego konta.
- Wpis, którego konto już nie istnieje, zatrzymuje w tym folderze uruchomienie bez nazwy: `<folder> is set to account "<name>", which does not exist. Change it with ccam folder`. `ccam doctor` zgłasza takie wpisy oraz wpisy, których folderu już nie ma.
- `ccam next` wybiera po kolei albo według użycia i nie bierze pod uwagę folderów.

## Powiązane

- [Przełączanie kont](/features/launch)
- [Polecenia skrótów](/features/shortcuts)
- [Dodawanie kont](/features/accounts)
- [Opis poleceń](/docs/commands)
