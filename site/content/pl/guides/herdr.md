---
title: "herdr z ccam"
description: "Zobacz, jako które konto ccam działa każdy panel herdr, i otwórz rozmowę panelu jako to samo konto po ponownym uruchomieniu herdr, dzięki pluginowi ccam-herdr."
updated: 2026-12-14
order: 5
translation: machine
sourceHash: "981c7e79e4f9"
---

[herdr](https://github.com/ogulcancelik/herdr) to multiplekser terminala dla agentów kodujących. Jeśli uruchamiasz Claude Code w kilku panelach herdr, każdy jako inne konto ccam, bez pomocy pojawiają się dwa problemy. Pasek boczny pokazuje każdy panel jako `claude`, więc nie wiesz, którego konta używa dany panel. A gdy herdr uruchamia się ponownie z zainstalowaną integracją z Claude Code, otwiera każdy panel zwykłym poleceniem `claude --resume <id>`. To polecenie używa `~/.claude` zamiast folderu konta, więc rozmowa nie zostaje znaleziona albo otwiera się na złym koncie.

Plugin `ccam-herdr` naprawia oba problemy. Mówi herdr, jako które konto działa każdy panel (pasek boczny pokazuje `claude · work`), oraz podaje polecenie, które otwiera rozmowę ponownie jako to konto.

## Konfiguracja

Potrzebujesz herdr w wersji 0.9.2 lub nowszej, która przyjmuje polecenie przywracania od programu, oraz wydania ccam z `ccam hook herdr` (0.20.0 lub nowszego). Uruchom `ccam update`, by dostać najnowszy ccam, a potem zainstaluj plugin w Claude Code:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Plugin dodaje hooki dla `SessionStart` i `Stop`, które uruchamiają `ccam hook herdr`, więc Claude Code musi widzieć `ccam` w `PATH`. Wystarczy zainstalować go raz: konta, które współdzielą rozszerzenia przez grupę (tak jak grupa `default`), ładują go wszystkie, a `ccam ext` pokazuje, które konta to robią ([plugin Claude Code](/docs/install#claude-code-plugin)). Nic więcej się nie zmienia: nie ma ustawienia, które go włącza, a sesja poza panelem herdr nie jest dotknięta.

## Uruchamianie sesji w panelach

Uruchamiaj ccam w panelu herdr jak zwykle:

```sh
ccam work
ccam side --model opus
ccam "$(ccam pick)"
```

`ccam work` uruchamia konto `work`. `ccam "$(ccam pick)"` uruchamia konto z największym zapasem, więc panele otwierane jeden po drugim rozkładają się na twoje konta ([Wybór konta dla skryptów](/features/pick)). W ciągu kilku sekund nazwa panelu na pasku bocznym herdr zmienia się z `claude` na `claude · work`, czyli ten sam tekst, który ccam wstawia do tytułu terminala. herdr usuwa nazwę, gdy Claude Code zakończy działanie.

## Co wraca przy przywracaniu

Po zakończeniu tury herdr wie, jak ponownie otworzyć panel. Gdy uruchomisz herdr ponownie, uruchamia on to polecenie w folderze panelu, czyli w folderze, do którego należy rozmowa:

```console
ccam run work --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

Rozmowa otwiera się jako `work`, a sesja wraca taka, jaka była:

- **Tryb uprawnień i poziom wysiłku.** Tryb, w którym była sesja po zakończeniu tury, w tym tryb zmieniony przez Shift+Tab, oraz jej poziom wysiłku. `default` też jest zapisywany, więc ustawienie `permissions.defaultMode` konta nie nadaje przywróconej sesji innego trybu.
- **Opcje startowe, których `--resume` nie przywraca.** Opcje podane przy uruchamianiu sesji, takie jak `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` oraz opcje narzędzi i promptu systemowego. Pomijane są prompt, `--worktree` i opcje wybierające rozmowę. Współdzielone serwery MCP nie potrzebują opcji w poleceniu, bo `ccam run` dodaje je ponownie.
- **Tryb bypass tylko wtedy, gdy sesja mogła do niego wejść.** Wraca, jeśli sesja została uruchomiona w trybie `bypassPermissions` (`--dangerously-skip-permissions` albo `--permission-mode bypassPermissions`) albo z `--allow-dangerously-skip-permissions`. Sesja uruchomiona bez nich jest przywracana bez trybu bypass, cokolwiek mówi plik rozmowy. ccam odczytuje to z opcji startowych samego procesu Claude Code, a nie z danych wejściowych hooka, jego zmiennych środowiskowych ani pliku rozmowy, które polecenie działające w sesji mogłoby podrobić lub zmienić.
- **W systemie Windows wraca mniej.** ccam nie może tam odczytać opcji startowych innego procesu, więc polecenie zawiera tryb uprawnień i poziom wysiłku, ale żadnych opcji startowych i nigdy trybu bypass.

ccam buduje to polecenie tak samo jak przy przełączeniu na inne konto (`relay`, `auto_switch`), więc przywracanie i przełączenie traktują te same opcje tak samo. Jeśli jakaś opcja przekracza limity herdr dla polecenia przywracania (znak `'` w prompcie systemowym albo ponad 64 argumenty), polecenie zachowuje tylko tryb uprawnień i poziom wysiłku.

## Ograniczenia

- **Zanim skończy się pierwsza tura.** Claude Code zapisuje plik rozmowy po twoim pierwszym prompcie, a rozmowy, której nie ma, nie można kontynuować. Jeśli herdr uruchomi się ponownie wcześniej, panel nie zostanie przywrócony. Nazwa na pasku bocznym jest już widoczna.
- **Zaraz po `/clear`.** Nowa sesja nie ma jeszcze pliku rozmowy, więc herdr zachowuje polecenie rozmowy sprzed `/clear` do końca następnej tury. Ponowne uruchomienie w tym czasie otwiera starą rozmowę.
- **Panel, w którym Claude Code wcześniej się zakończył.** herdr może pominąć nazwę dla paska bocznego, wysyłaną przy starcie nowej sesji w takim panelu. Nazwa pojawia się po zakończeniu pierwszej tury.
- **Sesja otwarta z `--resume` lub `--continue`.** ccam wysyła polecenie na początku, ale herdr może jeszcze nie zauważyć Claude Code i je odrzucić. Koniec pierwszej tury wysyła je ponownie. Ponowne uruchomienie przed tym momentem nie przywróci panelu.
- **Sesje `claude -w`.** Claude Code przechowuje rozmowę pod worktree, a herdr uruchamia polecenie przywracania w folderze panelu, więc `--resume` może jej nie znaleźć. Opcja `--worktree` nie jest przenoszona.
- **Starsze wersje herdr.** W wersjach starszych niż 0.9.2 herdr ignoruje polecenie przywracania.

Opisane zachowanie wynika z dokumentacji i kodu źródłowego herdr 0.9.5. herdr może zmienić sposób przyjmowania raportów.

## Integracja herdr z Claude Code

Z ccam nie potrzebujesz polecenia `herdr integration install claude` i lepiej je pominąć. Oba otwierają panel ponownie, najpierw z poleceniem ccam. Ale panel, którego ccam jeszcze nie zgłosił, na przykład taki, który wciąż czeka na koniec pierwszej tury, wraca do własnego polecenia herdr, `claude --resume`, które otwiera rozmowę pod `~/.claude`, być może jako złe konto.

`herdr agent start --kind claude` wpisuje `claude` w powłoce panelu, więc nie przechodzi przez ccam: taki panel nie ma od ccam konta, nazwy na pasku bocznym ani polecenia przywracania. Zamiast tego otwórz panel i uruchom w jego powłoce `ccam <name>`. Aby przekazać zadanie innemu kontu w panelu, użyj `ccam agent --pane` ([niżej](#agents-on-other-accounts-in-a-pane)).

## Agenci na innych kontach w panelu

Z sesji Claude Code w panelu herdr `ccam agent --pane "<task>"` uruchamia zadanie jako interaktywną sesję Claude Code w nowym panelu obok twojego, jako jedno z twoich kont, w tym konto samej sesji. Pasek boczny nazywa ten panel `claude · <account> · agent`, na prompty uprawnień agenta odpowiadasz w tym panelu, a herdr pokazuje powiadomienie, gdy agent czeka na ciebie. Potrzebne są do tego tylko herdr i ccam, bez pluginu `ccam-herdr`. ccam nie daje herdr polecenia przywracania dla tych paneli: po ponownym uruchomieniu herdr rozmowę kontynuuje `ccam agent --pane --resume <id>`. [W herdr](/features/agent#in-herdr) opisuje, jak to działa.

## Co robi ccam

`ccam hook herdr` działa na początku sesji i na końcu każdej tury:

1. Sprawdza, czy działa w panelu herdr (ustawione `HERDR_ENV=1`, `HERDR_PANE_ID` i `HERDR_BIN_PATH`). Poza herdr kończy działanie, zanim cokolwiek odczyta.
2. Kończy działanie dla sesji nienadzorowanych (`claude -p`, sesje w tle), dla workerów `ccam agent` (`ccam agent --pane` sam ustawia nazwę swojego panelu na pasku bocznym), dla tury subagenta i dla sesji, której nie uruchomił ccam.
3. Zgłasza herdr nazwę panelu: `herdr pane report-metadata … --display-agent "claude · work"`.
4. Jeśli plik rozmowy istnieje i należy do konta, buduje polecenie przywracania z trybu sesji, jej poziomu wysiłku i opcji startowych procesu Claude Code, po czym je zgłasza: `herdr pane report-agent-session … -- ccam run work --resume <id> …`.

Komunikuje się z herdr wyłącznie przez program `herdr`, daje każdemu wywołaniu 2 sekundy, ignoruje każdy błąd i niczego nie wypisuje, więc brakujący albo wolny herdr nigdy nie objawia się błędem hooka. Ustawia tylko nazwę i polecenie przywracania. To, co herdr pokazuje jako stan agenta (working, idle, blocked), nadal należy do samego herdr i pochodzi z ekranu. Gdy herdr zobaczy, że Claude Code się zakończył, usuwa jedno i drugie. herdr przyjmuje ten sam raport ponownie bez żadnej zmiany, więc powtarzanie go co turę jest nieszkodliwe i właśnie tak odrzucony raport dostaje kolejną szansę.

## Problemy i rozwiązania

### Błąd hooka przy każdym starcie sesji i końcu tury

Plugin jest nowszy niż twój ccam, który jeszcze nie zna `ccam hook herdr` (`ccam hook --help` pokazuje hooki, które ma twój ccam). Uruchom `ccam update`.

### Pasek boczny nadal pokazuje `claude`

Sprawdź, czy `echo $HERDR_ENV` wypisuje w panelu `1`, czy sesję uruchomiono przez `ccam <name>` (zwykłe `claude` nie jest uruchomieniem ccam) i czy konto ładuje plugin: `ccam ext` go wymienia. W panelu, w którym Claude Code wcześniej się zakończył, nazwa pojawia się po zakończeniu pierwszej tury ([Ograniczenia](#limits)).

### Po ponownym uruchomieniu panel otworzył się na złym koncie albo wcale

Rozmowa nie miała jeszcze zakończonej tury, albo herdr jest starszy niż 0.9.2, albo integracja herdr z Claude Code otworzyła ponownie panel, którego ccam jeszcze nie zgłosił ([wyżej](#the-herdr-integration-for-claude-code)). Aby kontynuować ręcznie, uruchom `ccam work --resume` w folderze panelu.

### W przywróconej sesji brakuje opcji

Polecenie zawiera opcje, z którymi uruchomiono proces Claude Code. Opcja ustawiona później, na przykład przez `/add-dir`, nie jest jedną z nich. Polecenie, które łamie reguły herdr (zobacz [Co wraca przy przywracaniu](#what-a-restore-brings-back)), zachowuje tylko tryb uprawnień i poziom wysiłku.

## Powiązane

- [Przełączanie kont](/features/launch)
- [Subagenci na innych kontach: w herdr](/features/agent#in-herdr)
- [Wybór konta dla skryptów](/features/pick)
- [Kontynuacja po osiągnięciu limitu](/features/next)
- [Instalacja ccam](/docs/install)
