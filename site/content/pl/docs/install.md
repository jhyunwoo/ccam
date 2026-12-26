---
title: "Instalacja ccam"
metaTitle: "Instalacja ccam w systemach Linux, macOS i Windows"
description: "Zainstaluj ccam w systemie Linux, macOS lub Windows: poleceniem, przez Homebrew, .deb albo go install, i aktualizuj przez ccam update. Wymaga Claude Code."
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

ccam uruchamia Claude Code za ciebie, więc najpierw zainstaluj [Claude Code](https://docs.claude.com/en/docs/claude-code/overview) i sprawdź, czy działa `claude --version`.

W systemie Linux lub macOS uruchom w terminalu:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

Skrypt pobiera wydanie dla twojego systemu, sprawdza jego sumę kontrolną SHA-256 i umieszcza `ccam` w `~/.local/bin`. W tym samym folderze ccam tworzy później wybrane przez ciebie polecenia skrótów, takie jak `ccwork`. Jeśli tego folderu nie ma w `PATH`, skrypt wypisze wiersz, który trzeba dodać do `~/.bashrc` lub `~/.zshrc`.

W systemie Windows uruchom w PowerShell:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

Skrypt pobiera `ccam_windows_<arch>.zip`, sprawdza jego sumę kontrolną SHA-256 i umieszcza `ccam.exe` w `%USERPROFILE%\.local\bin`, czyli w tym samym folderze, do którego instalator Claude Code zapisuje `claude.exe`. Jeśli tego folderu nie ma jeszcze w `PATH` użytkownika, skrypt go dodaje, a wpisy takie jak `%USERPROFILE%\bin` zostawia bez zmian. Potem otwórz nowy terminal.

## Obsługiwane systemy

- Linux na x86-64 i ARM64: Ubuntu, Debian, Fedora, Arch, Alpine i inne dystrybucje. Plik binarny jest statyczny i nie ma żadnych zależności.
- macOS na procesorach Apple silicon i Intel.
- Windows 10 i 11 na x86-64 i ARM64, w PowerShell, Windows Terminal lub Git Bash:
  - Współdzielone foldery działają bez Trybu dewelopera.
  - Współdzielone pliki (`settings.json`, `CLAUDE.md`, `history.jsonl`) wymagają Trybu dewelopera (Ustawienia > System > Dla deweloperów), bo Windows pozwala tworzyć linki do plików tylko w tym trybie albo administratorowi; zobacz [współdzielenie w systemie Windows](/features/share#on-windows).
  - Bez Trybu dewelopera pierwsze `ccam add` tworzy grupę `default` wyłącznie z serwerami MCP i rozszerzeniami, a potem podpowiada, jak dodać resztę, gdy włączysz ten tryb.
- W WSL ccam działa tak samo jak w każdym innym systemie Linux.

## Inne sposoby instalacji

**Homebrew.** W systemach macOS i Linux:

```sh
brew install jhyunwoo/tap/ccam
```

Skróty takie jak `ccwork` nadal powstają w `~/.local/bin`, więc ten folder musi być w `PATH`. Po `brew upgrade` działają dalej.

**Pakiet dla Debiana i Ubuntu.** Pobierz `ccam_<version>_linux_amd64.deb` ze [strony wydań](https://github.com/jhyunwoo/ccam/releases) i zainstaluj go:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

Pakiet instaluje `/usr/bin/ccam`.

**Ze źródeł.** Potrzebujesz Go 1.26 lub nowszego:

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

Gdy instalujesz tag wydania (`@latest` lub `@vX.Y.Z`), ccam podaje tę wersję, a `ccam update` i propozycja aktualizacji w panelu działają. Wersja zbudowana z `@main` albo z lokalnej kopii repozytorium z commitami nowszymi niż tag zgłasza się jako `dev`, a `ccam update` odmawia jej aktualizacji, chyba że podasz `--version`.

**Konkretna wersja.** Ustaw `CCAM_VERSION`:

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## Uzupełnianie w powłoce

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

Uzupełnianie obejmuje wszystkie polecenia i opcje `ccam`, łącznie z nazwami kont.

## Plugin dla Claude Code

Zainstaluj plugin ccam, żeby w pełni korzystać z ccam. Zależą od niego: powiadomienie o limicie użycia i zapis tego limitu, `/ccam:switch`, [automatyczne przełączanie](/features/auto-switch) oraz to, że Claude może sam korzystać z [`ccam agent`](/features/agent). Dzięki pluginowi także sam Claude Code umie posługiwać się ccam: sprawdza, które konto ma zapas, przez `ccam pick` uruchamia równoległe workery `claude -p` na różnych kontach, a przez `ccam ext` wyjaśnia, dlaczego brakuje skilla lub serwera MCP. Zainstaluj go w Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Plugin dodaje:

- skill, który proponuje polecenia logujące lub przenoszące pliki, ale nigdy sam ich nie uruchamia;
- polecenia `/ccam:usage`, `/ccam:ext` i `/ccam:switch`;
- skill `/ccam:agent-driven-development`, który uruchamia zadania planu i ich przeglądy przez [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts), więc użycie planu trafia na twoje pozostałe konta (jeśli masz już plugin, [zaktualizuj go](/docs/skills#3-update-or-remove));
- dwa hooki ([szczegóły](/features/next#inside-claude-code)). Pierwszy pokazuje powiadomienie w terminalu, gdy sesja zatrzyma się na limicie użycia; w systemach Linux i macOS przy włączonym [`auto_switch`](/features/auto-switch) ccam przenosi wtedy sesję na inne konto, które ma zapas. Drugi pozwala przekazać rozmowę innemu kontu poleceniem `/ccam:switch [account]`.

Hooki uruchamiają `ccam`, więc ccam musi być w `PATH`, który widzi Claude Code. Plugin wystarczy zainstalować raz: ładują go wszystkie konta, które współdzielą przez grupę rozszerzenia i `settings.json`, tak jak konta w grupie `default`. `ccam ext` pokazuje, które konta go ładują.

[Skille i pluginy](/docs/skills) wyjaśniają każdy skill i polecenie: co robi, kiedy go użyć i co powiedzieć Claude.

## Panel agentów

Plugin `ccam-agents` dodaje obok rozmowy panel, który pokazuje, kto pracuje dla tej sesji, jako jedno drzewo w kolejności uruchamiania. Pierwszy wiersz to główna sesja: z kontem, gdy nazwie je uruchomienie [`ccam agent`](/features/agent#watching-agents), ze stanem `working` lub `idle` i z liczbą uruchomień według stanu. Pod nim są uruchomienia `ccam agent`, które zaczęła ta sesja, i subagenci Claude Code (narzędzie Agent), każdy ze stanem (wskaźnik postępu, gdy działa, potem `✓` – zakończony, `✗` – błąd, `■` – zatrzymany), kontem w przypadku agenta ccam, czasem działania i zadaniem. Uruchomienie, które działa dalej po innym – jako inne konto na limicie użycia albo przez `--resume` – wisi pod uruchomieniem, które kontynuuje. Uruchomienie, które przeszło dalej na limicie, ma `↪`, jego kontynuacja nosi tytuł `after limit` z nowym kontem, a wznowienie jest oznaczone `↻`. Na szerokim panelu każdy wiersz ma też pasek czasu na wspólnej osi. Gdy zakończonych uruchomień jest więcej niż wierszy, najstarsze zwijają się do `… <n> earlier finished`. Pasek stanu pokazuje `ccam: <n> agent(s) running`, dopóki działa jakiekolwiek uruchomienie któregokolwiek rodzaju. Zainstaluj go w Claude Code:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

Wymaga wersji Claude Code, która obsługuje mods (testowano z 2.1.336), i `ccam` w `PATH`. Ze starszym ccam panel wypisuje `This needs a newer ccam: run ccam update.`, a bez `ccam` w `PATH` – `ccam was not found on the PATH.` Panel otwiera się sam tylko raz, przy pierwszym uruchomieniu tej sesji, któregokolwiek rodzaju, i tylko gdy terminal ma co najmniej 144 kolumny szerokości. `/ccam-agents` otwiera go przy każdej szerokości. Panel pokazuje wyłącznie uruchomienia tej sesji: agentów sesji, która przeszła do innego procesu, jak przy [`auto_switch`](/features/auto-switch) i relay, na liście nie ma, podobnie jak teammates i agentów workflow. Wiersz subagenta Claude Code trwa tak długo, jak proces Claude Code, więc `/clear` go zostawia, a po ponownym uruchomieniu Claude Code znika.

## Sprawdzenie instalacji

```sh
ccam version
ccam doctor
```

`ccam doctor` sprawdza, czy ccam znajduje Claude Code i czy wszystkie foldery kont, linki i loginy są w porządku. Następny krok to [pierwsza konfiguracja](/docs/quick-start).

## Aktualizacja

```sh
ccam update --check
ccam update
```

`ccam update --check` tylko informuje, czy jest nowsze wydanie. `ccam update` pobiera wydanie dla twojego systemu, porównuje jego sumę kontrolną SHA-256 z plikiem `checksums.txt` tego wydania, a potem w jednym kroku podmienia plik `ccam`. Jeśli suma kontrolna się nie zgadza, nic się nie zmienia. Skróty takie jak `ccwork` są linkami do ccam, więc od razu uruchamiają nową wersję.

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

Panel (`ccam` bez argumentów, w terminalu) też sprawdza przy każdym otwarciu, czy jest nowe wydanie, a jeśli jest, proponuje aktualizację: naciśnij `U` i potwierdź. Żadne inne polecenie nie sprawdza aktualizacji, a ccam nigdy nie aktualizuje się bez pytania. Aby zainstalować konkretne wydanie, także starsze, podaj `--version`. `ccam --dry-run update` pokazuje, co zostałoby pobrane i podmienione, niczego nie zmieniając.

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

Kopię w `~/.local/bin` aktualizuje też ponowne uruchomienie skryptu instalacyjnego. Jeśli ccam pochodzi z `go install` z tagu wydania, możesz uruchomić `ccam update` albo jeszcze raz to samo polecenie `go install`.

**Windows.** `ccam update` pobiera plik `.zip` dla systemu Windows. W systemie Windows nie da się podmienić działającego programu, więc stary plik binarny dostaje nazwę `ccam.exe.old`, a następna aktualizacja go usuwa. Jeśli z wcześniejszego `ccam.exe.old` wciąż działa jakaś sesja, nowa nazwa to `ccam.exe.old-<time>`. Zaraz potem ccam odnawia skróty, które są dowiązaniami twardymi. Ponowne uruchomienie `install.ps1` działa tak samo, nawet gdy sesja Claude Code wciąż korzysta ze starego pliku binarnego, a gdy skrypt odnawia skróty będące dowiązaniami twardymi, wypisuje `OK 2 shortcuts now run the new ccam`.

**Homebrew.** `ccam update` zostawia aktualizację ccam zainstalowanego przez Homebrew samemu Homebrew. Zaktualizuj go poleceniem:

```sh
brew upgrade ccam
```

**Pakiet dla Debiana i Ubuntu.** `ccam update` nie podmienia `/usr/bin/ccam` zainstalowanego przez apt, tylko wypisuje poniższe kroki. Pobierz nowy `ccam_<version>_linux_amd64.deb` ze [strony wydań](https://github.com/jhyunwoo/ccam/releases) i zainstaluj go w miejsce starego:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## Odinstalowanie

`ccam uninstall` usuwa ccam razem ze wszystkim, co utworzył. Najpierw wypisuje, co zniknie, i pyta o zgodę:

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall` tylko pokazuje tę listę i niczego nie usuwa. Bez tej opcji `ccam uninstall` robi kolejno to:

- ccam usuwa każde konto tak jak `ccam remove`: konto w folderach ccam najpierw wylogowuje, a potem usuwa razem z folderem, czyli także z historią rozmów i ustawieniami.
- [Zaimportowany](/docs/commands) folder `~/.claude` zostaje na miejscu, żeby dalej działało zwykłe `claude`. Jeśli należy do grupy, dostaje z powrotem kopię wszystkiego, co współdzielił. Pasek stanu ccam w jego `settings.json` ustępuje miejsca paskowi stanu, który ccam opakowywał, o ile taki był. Jeśli folder ma plugin ccam, ccam wypisuje polecenie `/plugin uninstall`, które trzeba uruchomić w Claude Code.
- ccam usuwa polecenia skrótów, `~/.config/ccam`, `~/.local/share/ccam` (razem z koszem ccam) i `~/.local/state/ccam`, a na koniec samo polecenie `ccam`.

Dopóki któreś konto jest uruchomione, ccam odmawia odinstalowania; najpierw zamknij sesje Claude Code tego konta. `/usr/bin/ccam` zainstalowany przez apt zostaje; usuń go potem poleceniem `sudo apt remove ccam`. Zostaje też ccam zainstalowany przez Homebrew: `brew uninstall ccam`. W systemie Windows działający program nie może usunąć sam siebie, więc `ccam uninstall` kończy pracę, wypisując polecenie `Remove-Item` dla `ccam.exe`.
