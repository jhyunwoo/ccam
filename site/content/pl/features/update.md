---
title: "Aktualizacja ccam"
description: "ccam update sprawdza sumę SHA-256 i zastępuje ccam najnowszym wydaniem z GitHub; --check tylko informuje, a --version instaluje wskazane wydanie."
updated: 2026-11-29
order: 18
translation: machine
sourceHash: "528c176166d9"
---

`ccam update` pobiera wydanie ccam z GitHub, porównuje je z plikiem `checksums.txt` tego wydania i zastępuje działający plik binarny jedną zmianą nazwy. Przydaje się, gdy ccam pochodzi ze skryptu instalacyjnego albo z archiwum. [Panel](/features/dashboard) też przy każdym otwarciu pyta GitHub o najnowsze wydanie i proponuje je pod klawiszem `U`, który po potwierdzeniu wykonuje te same kroki. Pozostałe polecenia nigdy nie łączą się z GitHub, więc bez sieci działają tak samo.

## Użycie

### Instalowanie najnowszego wydania

```sh
ccam update
```

`ccam update` pyta GitHub o najnowsze wydanie, pobiera je, sprawdza i zastępuje nim ccam:

```console
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.4.0 → 0.5.0 (/home/you/.local/bin/ccam)
```

Jeśli nie ma nowszego wydania, ccam wypisuje `ccam 0.4.0 is up to date.` i niczego nie zmienia.

### Sprawdzanie, czy jest nowsze wydanie

```sh
ccam update --check
```

`--check` tylko informuje, czy istnieje nowsze wydanie, i niczego nie pobiera:

```console
$ ccam update --check
ccam 0.5.0 is available (you have 0.4.0). Run `ccam update`.
```

### Instalowanie wybranego wydania

```sh
ccam update --version v0.3.0
```

`--version` instaluje podane wydanie, nowsze lub starsze od tego, które masz, więc w ten sposób wracasz też do poprzedniej wersji. Tag musi mieć postać `vMAJOR.MINOR.PATCH`, opcjonalnie z przyrostkiem wersji przedpremierowej lub kompilacji; początkowe `v` można pominąć. Każda inna postać kończy się błędem, na przykład `--version takes a release tag such as v0.3.0, not "1.2"`. Jeśli podasz wersję, którą już masz, ccam wypisuje `ccam 0.4.0 is already installed.` Opcji `--check` i `--version` nie można używać razem.

### Podgląd aktualizacji

```sh
ccam --dry-run update
```

Z `--dry-run` ccam sprawdza najnowszy tag (chyba że `--version` podaje konkretny) i wykonuje te same sprawdzenia pliku binarnego, a potem, niczego nie pobierając, wypisuje, co zostałoby pobrane, sprawdzone i zastąpione:

```console
$ ccam --dry-run update
Would update ccam 0.4.0 → 0.5.0:
  download  https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
  verify    with https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/checksums.txt
  replace   /home/you/.local/bin/ccam
```

## Jak to działa

ccam sprawdza pobrany plik, zanim dotknie zainstalowanego pliku binarnego, a potem zastępuje go jedną zmianą nazwy. Ten kod w ogóle nie działa przy starcie Claude Code.

1. ccam znajduje działający plik binarny i rozwiązuje dowiązania symboliczne, aż dojdzie do jego rzeczywistej ścieżki. Zastępuje właśnie plik pod tą ścieżką.
2. Bez `--version` ccam wysyła żądanie `<releases>/latest`, nie podąża za przekierowaniem i odczytuje tag z nagłówka `Location` (`…/tag/v0.5.0`). Korzysta przy tym ze strony wydań, a nie z API GitHub, więc nie dotyczy go limit API wynoszący 60 żądań na godzinę. Na odpowiedź czeka najwyżej 10 sekund.
3. ccam sprawdza tag ścisłym wzorcem. Tag trafia do adresów pobierania i do wypisywanego polecenia powłoki, więc nie przejdzie nic, co zawiera `/`, `%`, spacje lub znaki specjalne powłoki. Potem ccam porównuje tag z działającą wersją; wersja przedpremierowa liczy się jako starsza od swojego wydania.
4. ccam rozstrzyga, czy w ogóle może zastąpić plik binarny (zobacz niżej).
5. ccam pobiera jednocześnie `ccam_<os>_<arch>.tar.gz` (w systemie Windows `ccam_windows_<arch>.zip`) i `checksums.txt`, z łącznym limitem 2 minut. Każdy pobierany plik może mieć najwyżej 256 MB.
6. Zanim stanie się cokolwiek innego, SHA-256 archiwum musi się zgadzać z odpowiednim wierszem w `checksums.txt`. Gdy tego wiersza brakuje albo suma kontrolna jest inna, aktualizacja zatrzymuje się z komunikatem `nothing was changed`.
7. ccam czyta archiwum i bierze pierwszy zwykły plik o nazwie `ccam` (z archiwum zip dla Windows `ccam.exe`). Foldery, linki i inne wpisy pomija, a plik binarny także może mieć najwyżej 256 MB.
8. ccam zapisuje nowy plik binarny do pliku tymczasowego `.ccam.tmp*` obok starego, z bitami uprawnień starego pliku, zrzuca go na dysk i zmienia jego nazwę tak, że zajmuje miejsce starego.

Zmienna środowiskowa `CCAM_RELEASES_URL` zastępuje adres `https://github.com/jhyunwoo/ccam/releases` na potrzeby serwera lustrzanego lub testów. Pod nowym adresem musi być ten sam układ: `<url>/latest` przekierowuje do `<url>/tag/<tag>`, a pliki wydań znajdują się pod `<url>/download/<tag>/<asset>`.

Cały proces, od sprawdzenia tagu do zmiany nazwy:

<!-- motion:update-pipeline -->

ccam pobiera archiwum i `checksums.txt` równolegle i niczego nie zapisuje, dopóki suma kontrolna się nie zgadza. Zmiana nazwy jest atomowa, więc po awarii albo przy zapełnionym dysku zostaje albo stary plik binarny, albo nowy, nigdy połowa pliku. Polecenia skrótów, takie jak `~/.local/bin/ccwork`, są dowiązaniami symbolicznymi do pliku binarnego ccam, więc bez żadnych zmian uruchamiają nową wersję.

W systemie Windows pliku działającego programu nie da się zastąpić ani usunąć, można tylko zmienić jego nazwę. Dlatego ccam zapisuje nowy plik binarny jako `ccam.exe.new`, zmienia nazwę działającego `ccam.exe` na `ccam.exe.old`, a nowego pliku na `ccam.exe`. Jeśli ostatni krok się nie uda, ccam przywraca staremu plikowi binarnemu dawną nazwę. Następna aktualizacja usuwa te pliki `ccam.exe.old`, które da się usunąć; jeśli jakaś sesja nadal działa z wcześniejszego `ccam.exe.old`, działający plik binarny dostaje zamiast tego nazwę `ccam.exe.old-<time>`. Skróty, które są dowiązaniami twardymi, a nie symbolicznymi ([Polecenia skrótów](/features/shortcuts)), ccam odnawia zaraz potem, więc one też uruchamiają nową wersję. Dotyczy to utworzonych przez ccam dowiązań twardych do każdej starszej wersji ccam, a nie tylko do właśnie zastąpionego pliku binarnego.

### Instalacje z menedżera pakietów

Kopia ccam zainstalowana z pakietu `.deb` należy do apt. Gdyby ccam podmienił ją bez wiedzy apt, baza pakietów przestałaby się zgadzać z plikiem. Dlatego przed pobraniem ccam sprawdza, do kogo należy plik binarny:

<!-- motion:update-managed -->

1. Plik binarny w `/usr/bin`, `/bin`, `/usr/sbin` lub `/sbin` ccam traktuje jako zarządzany przez menedżer pakietów.
2. W innych miejscach ccam też traktuje plik jako zarządzany przez menedżer pakietów, jeśli `dpkg` jest zainstalowany, a `dpkg -S <path>` kończy się powodzeniem.
3. W pozostałych przypadkach ccam tworzy i usuwa tymczasowy plik `.ccam-update-*` obok pliku binarnego, żeby upewnić się, że może tam zapisywać.

Gdy plik binarny jest zarządzany przez menedżer pakietów, ccam zatrzymuje się i wypisuje kroki dla apt:

```console
$ ccam update
ccam: /usr/bin/ccam was installed by a package, so `ccam update` leaves it alone.
To update the .deb, download ccam_0.5.0_linux_amd64.deb from https://github.com/jhyunwoo/ccam/releases/tag/v0.5.0 and run:
  sudo apt install ./ccam_0.5.0_linux_amd64.deb
Or install a copy in ~/.local/bin with the install script:
  curl -fsSL https://ccam.dev/install.sh | sh
```

W systemach innych niż Linux ccam wypisuje tylko wiersz ze skryptem instalacyjnym, w systemie Windows `irm https://ccam.dev/install.ps1 | iex`. Gdy w folderze nie da się zapisywać, ccam proponuje ponowne uruchomienie skryptu instalacyjnego, który instaluje ccam w `~/.local/bin`.

## Bezpieczeństwo i przypadki brzegowe

- Kompilacja deweloperska podaje wersję `dev` i nie ma wydania, z którym można by ją porównać, więc `ccam update` i `ccam update --check` odmawiają działania. `ccam update --version vX.Y.Z` instaluje w jej miejsce wybrane wydanie. Kompilacje utworzone przez `go install` opisuje strona [Instalacja ccam](/docs/install#other-ways-to-install).
- Gdy pobieranie się nie uda, dla twojej platformy brakuje pliku wydania albo suma kontrolna się nie zgadza, zainstalowany plik binarny zostaje bez zmian.
- Dla nieistniejącego wydania ccam zgłasza błąd `there is no release <tag>`. Gdy GitHub odmawia z kodem HTTP 403 lub 429, ccam informuje, że to prawdopodobnie limit liczby zapytań, i prosi, żeby spróbować ponownie później.
- `--check` tylko odczytuje dane. Nie sprawdza, czy plik binarny jest zarządzany przez menedżer pakietów ani czy da się go zapisać.
- `--version` ze starszym tagiem pozwala wrócić do poprzedniej wersji.

## Powiązane

- [Instalacja ccam](/docs/install)
- [Opis poleceń](/docs/commands)
- [Najczęściej zadawane pytania](/docs/faq)
