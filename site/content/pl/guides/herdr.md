---
title: "herdr i aplikacja Herdr z ccam"
description: "Używaj ccam w herdr lub aplikacji Herdr: sprawdź konto każdego panelu lub terminala, odzyskaj rozmowy po restarcie i przekazuj pracę innym kontom."
updated: 2026-12-23
order: 0
translation: machine
sourceHash: "068b2e3b14d8"
---

[herdr](https://github.com/ogulcancelik/herdr) i aplikacja Herdr umieszczają kilka sesji Claude Code na jednym ekranie. ccam działa z obiema, więc każda sesja zachowuje własne konto. Dostajesz trzy rzeczy:

- Widzisz, jako które konto działa każda sesja.
- Po restarcie sesja wraca jako to samo konto, w tej samej rozmowie.
- Sesja może przekazać zadanie twoim innym kontom, w oknie, w którym obserwujesz jego pracę.

Bez ccam nic z tego się nie dzieje:

- Każda sesja to po prostu `claude`, więc nie odróżnisz kont.
- Po restarcie herdr otwiera sesję zwykłym `claude --resume`. To polecenie używa `~/.claude` zamiast folderu konta, więc rozmowa nie zostaje znaleziona albo otwiera się na złym koncie.
- Po restarcie aplikacja Herdr przywraca terminal jako pustą powłokę.
- Zadanie przekazane innemu kontu działa poza twoim wzrokiem.

## Z którego korzystasz?

To dwa różne programy.

| | herdr | aplikacja Herdr |
| --- | --- | --- |
| Czym jest | Multiplekser terminala dla agentów kodujących. Jego polecenie to `herdr`. | Aplikacja desktopowa. Jej silnik to herdr-core. Jej polecenia to `herdr-app` i `hc`. |
| Claude Code działa w | panelu | terminalu (karcie) |
| Jesteś w środku, gdy | `echo $HERDR_ENV` wypisuje `1` | `echo $HC_TERMINAL_ID` wypisuje adres, na przykład `t1w` |

Jeśli herdr działa wewnątrz terminala aplikacji Herdr, ccam traktuje go jak herdr. Ta strona podaje kroki wspólne dla obu tylko raz i oznacza te, które się różnią.

W przykładach są dwa konta, `c2` i `c3`. Użyj własnych nazw kont. `ccam list` je pokazuje.

## Konfiguracja

Zrób to raz na każdym komputerze, na którym działa herdr lub aplikacja Herdr, w podanej kolejności. Sesja poza herdr i aplikacją Herdr nie jest dotknięta i nie ma ustawienia do włączenia.

### Sprawdzenie wersji

Uruchom to w powłoce:

```sh
ccam --version
herdr status
hc --version
```

- **ccam 0.21.0 lub nowszy.** Dla herdr wystarczy 0.20.0. Aplikacja Herdr wymaga 0.21.0. Uruchom `ccam update`, by dostać najnowszy ccam.
- **herdr 0.9.2 lub nowszy.** Starszy herdr ignoruje polecenie przywracania. `herdr status` pokazuje dwie wersje: klienta i działającego serwera pod `server:`. Liczy się wersja serwera. Po `herdr update` obie mogą się różnić do restartu serwera.
- **Aplikacja Herdr.** Ten poradnik sprawdzono z aplikacją Herdr 0.1.21 i jej silnikiem, herdr-core 0.1.23. `hc --version` wypisuje wersję herdr-core.

Potrzebujesz tylko punktu dla programu, którego używasz.

### Upewnij się, że panele znajdują ccam

Hooki pluginu uruchamiają `ccam hook herdr`, a przywracanie uruchamia `ccam run …` w nowej powłoce w panelu. Oba wymagają `ccam` w `PATH` powłoki, którą uruchamia herdr lub aplikacja Herdr. Otwórz nowy panel lub terminal i uruchom:

```sh
command -v ccam
```

Powinno to wypisać ścieżkę, na przykład `/home/you/.local/bin/ccam`. Jeśli nic nie wypisze, dodaj folder z ccam do `PATH` w pliku startowym powłoki, takim jak `~/.zshrc` lub `~/.bashrc`. Skrypt instalacyjny umieszcza ccam w `~/.local/bin`, a `go install` w `~/go/bin`. Potem otwórz nowy panel: panel otwarty wcześniej zachowuje stary `PATH`.

W aplikacji Herdr w tym `PATH` musi też być `herdr-core` lub `hc` (`command -v hc`). herdr nie potrzebuje niczego więcej, bo sam mówi każdemu panelowi, gdzie jest jego `herdr`.

### Instalacja pluginów

Uruchom sesję przez ccam, na przykład `ccam c2`, i zainstaluj pluginy w Claude Code:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

```sh
/plugin install ccam --marketplace jhyunwoo/ccam
```

- `ccam-herdr` nadaje nazwę konta na pasku bocznym herdr lub w etykiecie terminala i wysyła polecenie przywracania. Uruchamia `ccam hook herdr` na początku sesji i na końcu tury.
- `ccam` służy do przekazywania pracy innym kontom w osobnym oknie ([niżej](#hand-work-to-your-other-accounts)). Jego skill mówi Claude Code, kiedy i jak to robić. Pomiń go, jeśli chcesz tylko nazwę i przywracanie.

Zainstaluj je raz. Konta, które współdzielą rozszerzenia przez grupę, tak jak grupa `default`, ładują je wszystkie ([plugin Claude Code](/docs/install#claude-code-plugin)). Aby zobaczyć, które konta je ładują, uruchom `ccam ext` w powłoce:

```console
$ ccam ext
Plugins
                   c2       c3       c4
  ccam-herdr@ccam  default  default  -
  ccam@ccam        default  default  -
```

Nazwa grupy, taka jak `default`, oznacza, że konto ładuje plugin z tej grupy, a `account` – z własnego folderu. `-` oznacza, że konto go nie ładuje: uruchom to konto (`ccam c4`) i zainstaluj pluginy także na nim. `(off)` oznacza, że plugin jest zainstalowany, ale wyłączony. Włącz go w `/plugin` w sesji tego konta.

Sesja, która już działała w chwili instalacji pluginów, może ich nie załadować do ponownego uruchomienia.

### Pomiń integrację herdr z Claude Code

herdr ma własną integrację z Claude Code (`herdr integration install claude`). Nie używaj jej z ccam. Też otwiera panele ponownie, więc próbowałyby obie. Polecenie ccam idzie pierwsze. Ale panel, którego ccam jeszcze nie zgłosił, na przykład taki, który wciąż czeka na koniec pierwszej tury, wraca do własnego `claude --resume` herdr. Otwiera ono rozmowę pod `~/.claude`, być może jako złe konto.

Integracja to hook `SessionStart`, który uruchamia `herdr-agent-state.sh`. herdr zapisuje go w folderze Claude Code powłoki, z której go instalujesz. Ze zwykłej powłoki jest to `~/.claude`, który czyta tylko zwykłe `claude`, więc tam nie szkodzi sesjom ccam. Z powłoki wewnątrz sesji ccam, na przykład z narzędzia Bash samego Claude Code, jest to folder tego konta. `ccam migrate` kopiuje hook razem z `~/.claude/settings.json`. Aby go znaleźć na kontach:

```sh
grep -l herdr-agent-state ~/.local/share/ccam/profiles/*/settings.json
```

Każdy plik, który to wypisze, ładuje integrację. Otwórz go i usuń wpis `SessionStart`, którego polecenie uruchamia `herdr-agent-state.sh`. Gdy plik jest współdzielony przez grupę, ścieżka jest linkiem do `~/.local/share/ccam/groups/`, a zmiana dotyczy każdego konta w tej grupie. Ten wzorzec obejmuje konta utworzone przez ccam. Konto zarejestrowane przez `ccam import` zachowuje swój dotychczasowy folder, który pokazuje `ccam list --json`.

### Uruchamianie każdej sesji przez ccam

Otwórz panel lub terminal i uruchom Claude Code przez ccam, jak zwykle. W herdr, z domyślnymi klawiszami, `ctrl+b`, a potem `v` lub `-` dzieli panel, a `ctrl+b`, a potem `c` otwiera kartę.

```sh
ccam c2
ccam c3 --model opus
ccam "$(ccam pick)"
```

`ccam c2` uruchamia konto `c2`. `ccam "$(ccam pick)"` uruchamia konto z największym zapasem, więc panele otwierane jeden po drugim rozkładają się na twoje konta ([Wybór konta dla skryptów](/features/pick)).

Konto ma tylko sesja uruchomiona przez ccam. Zwykłe `claude` nie jest uruchomieniem ccam i ccam nic dla niego nie robi. Dotyczy to też karty Claude w menu + aplikacji Herdr, która uruchamia zwykłe `claude`. W aplikacji Herdr uruchom `ccam c2` w terminalu albo otwórz kartę, która zrobi to za ciebie:

```sh
herdr-app do tab.new --name c2 --folder "$PWD" --argv '["ccam","c2"]'
```

Otwiera to kartę o nazwie `c2`, w bieżącym folderze, która uruchamia `ccam c2`. Jeśli poprosisz Claude Code, by otworzył inny Claude Code, robi to samo skill pluginu ccam, więc nowa sesja ma konto.

W herdr nie uruchamiaj Claude Code przez `herdr agent start --kind claude`. Wpisuje ono zwykłe `claude` w panelu, więc ta sesja nie ma konta, a ccam nie ustawia dla niej nazwy na pasku bocznym ani polecenia przywracania.

### Sprawdzenie, czy działa

Uruchom `ccam c2` w panelu lub terminalu, wyślij jeden prompt i poczekaj na odpowiedź.

- **W herdr** nazwa panelu na pasku bocznym zmienia się z `claude` na `claude · c2`.
- **W aplikacji Herdr** uruchom w tym terminalu `hc get $HC_TERMINAL_ID`. Wpisz najpierw `!`, by uruchomić je z promptu Claude Code. Wyjście powinno zawierać `"ccam.account":"c2"` w `labels`. Powinno też zawierać `"keep":true`, którego terminal potrzebuje, by wrócić po restarcie ([niżej](#get-the-conversation-back-after-a-restart)).

Aby wypróbować przywracanie w herdr, zatrzymaj jego serwer przez `herdr server stop` i uruchom `herdr` ponownie. Kończy to każdy program w każdym panelu herdr, więc rób to, gdy nic innego tam nie działa. Panel powinien otworzyć się jako `ccam run c2 --resume …` w tej samej rozmowie. Odłączenie przez `ctrl+b`, a potem `q` niczego nie zatrzymuje, więc nie wymaga przywracania. herdr otwiera panele agentów ponownie, chyba że `~/.config/herdr/config.toml` to wyłącza:

```toml
[session]
resume_agents_on_restore = false
```

Jeśli masz ten wiersz, usuń go. Aplikacja Herdr przywraca przy następnym restarcie swojego silnika lub komputera.

Jeśli czegoś brakuje, zobacz [Problemy i rozwiązania](#problems-and-fixes).

## Sprawdzanie, jako które konto działa sesja

**W herdr** nazwa panelu na pasku bocznym zmienia się z `claude` na `claude · c2` w ciągu kilku sekund. To ten sam tekst, który ccam wstawia do tytułu terminala. herdr usuwa nazwę, gdy Claude Code zakończy działanie.

**W aplikacji Herdr** terminal dostaje etykietę `ccam.account=c2`. Uruchom to w terminalu, by ją zobaczyć:

```sh
hc get $HC_TERMINAL_ID
```

Pasek boczny aplikacji nadal pokazuje dla twojej własnej sesji nazwę karty lub tytuł Claude Code, bo aplikacja nie ma miejsca, w którym program mógłby tam umieścić nazwę konta. Konto widać w wierszach pomocniczych agentów ([niżej](#hand-work-to-your-other-accounts)). Jeśli sesja przejdzie na inne konto, na przykład na limicie użycia, etykieta zmienia się razem z nią.

## Odzyskiwanie rozmowy po restarcie

Po zakończeniu tury ccam mówi herdr lub aplikacji Herdr, jak ponownie otworzyć sesję. Gdy ta uruchomi się ponownie, wykonuje w folderze sesji to polecenie:

```console
ccam run c2 --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

Rozmowa otwiera się jako `c2` i toczy się dalej od tego samego miejsca.

- **W herdr** dzieje się to przy ponownym uruchomieniu herdr. Każdy panel zgłoszony przez ccam otwiera się ponownie swoim poleceniem.
- **W aplikacji Herdr** dzieje się to przy ponownym uruchomieniu silnika aplikacji lub restarcie komputera i tylko dla zachowanego terminala. Zachowany terminal, o którym ccam nie powiadomił, otwiera się ponownie jako pusta powłoka w swoim folderze. Terminal, który nie jest zachowany, nie jest przywracany.

Terminale otwierane w oknie aplikacji są zachowywane. Terminal otwarty w inny sposób, na przykład z aplikacji mobilnej, może nie być. `hc get $HC_TERMINAL_ID` pokazuje, czy terminal jest zachowany, a to włącza zachowywanie:

```sh
hc keep $HC_TERMINAL_ID
```

### Co wraca przy przywracaniu

Sesja wraca taka, jaka była:

- **Tryb uprawnień i poziom wysiłku.** Tryb, w którym była sesja po zakończeniu tury, w tym tryb zmieniony przez Shift+Tab, oraz jej poziom wysiłku. `default` też jest zapisywany, więc ustawienie `permissions.defaultMode` konta nie nadaje przywróconej sesji innego trybu.
- **Opcje startowe, których `--resume` nie przywraca.** Opcje podane przy uruchamianiu sesji, takie jak `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` oraz opcje narzędzi i promptu systemowego. Pomijane są prompt, `--worktree` i opcje wybierające rozmowę. Współdzielone serwery MCP nie potrzebują opcji w poleceniu, bo `ccam run` dodaje je ponownie.
- **`--no-auto-switch`.** Sesja uruchomiona z tą opcją także po przywróceniu zostaje [na swoim koncie](/features/auto-switch#keep-one-session-on-its-account).
- **Tryb bypass tylko wtedy, gdy sesja mogła do niego wejść.** Wraca, jeśli sesja została uruchomiona w trybie `bypassPermissions` (`--dangerously-skip-permissions` albo `--permission-mode bypassPermissions`) albo z `--allow-dangerously-skip-permissions`. Sesja uruchomiona bez nich jest przywracana bez trybu bypass, cokolwiek mówi plik rozmowy. ccam odczytuje to z opcji startowych samego procesu Claude Code, a nie z danych wejściowych hooka, jego zmiennych środowiskowych ani pliku rozmowy, które polecenie działające w sesji mogłoby podrobić lub zmienić.
- **W systemie Windows wraca mniej.** ccam nie może tam odczytać opcji startowych innego procesu, więc polecenie zawiera tryb uprawnień i poziom wysiłku, ale żadnych opcji startowych i nigdy trybu bypass. Aplikacja Herdr w systemie Windows dostaje etykietę, ale nie przywracanie.

ccam buduje to polecenie tak samo jak przy przełączeniu na inne konto (`relay`, `auto_switch`), więc przywracanie i przełączenie traktują te same opcje tak samo. Jeśli opcja przekracza limity polecenia przywracania (znak `'` w prompcie systemowym w herdr albo ponad 64 argumenty w obu), polecenie zachowuje tylko tryb uprawnień, poziom wysiłku i `--no-auto-switch`.

## Przekazywanie pracy innym kontom

Z sesji Claude Code w herdr lub aplikacji Herdr `ccam agent --pane "<task>"` uruchamia zadanie jako interaktywną sesję Claude Code we własnym oknie, jako jedno z twoich kont. Może to być też konto samej sesji. Obserwujesz jego pracę, odpowiadasz na jego prompty uprawnień, a jego odpowiedź wraca do twojej sesji.

Rzadko wpisujesz to polecenie samodzielnie. Gdy masz zainstalowany plugin `ccam`, poproś Claude Code zwykłymi słowami, na przykład „przejrzyj tę zmianę na jednym z moich innych kont i pozwól mi obserwować”. Skill pluginu sprawia, że Claude Code uruchamia agenta z `--pane`, w herdr i w aplikacji Herdr. `/ccam:agent-driven-development` robi to dla każdego zadania planu. Plugin `ccam-herdr` nie jest do tego potrzebny.

**W herdr** agent otwiera się w nowym panelu obok twojego, bez przejmowania fokusu. Pasek boczny nazywa go `claude · c3 · agent`. herdr pokazuje powiadomienie, gdy agent czeka na ciebie. Panel zostaje otwarty, gdy agent skończy, a kontynuacja może go użyć ponownie.

**W aplikacji Herdr** agent otwiera się w terminalu pomocniczym pod twoją sesją. Pasek boczny pokazuje go jako wiersz nazwany od konta, `c3`. Jeśli terminal o tej nazwie jest już otwarty, wiersz nazywa się `c3-2`.

- Kliknij wiersz, by zobaczyć, co robi agent, i odpowiedzieć na jego prompty uprawnień.
- Gdy agent czeka na ciebie, aplikacja oznacza jego kartę i space jako wymagające twojej uwagi.
- Gdy agent odpowie, ccam kończy go i usuwa terminal, więc wiersz znika. Twoja sesja dostaje odpowiedź.
- Na limicie użycia agent przechodzi na inne konto w nowym terminalu, a ccam usuwa stary.
- Jeśli uruchomienie się nie powiedzie albo zostanie zatrzymane, terminal zostaje, więc można go odczytać przez `hc read <terminal>`.
- Kontynuacja z `--resume` otwiera nowy terminal.

W aplikacji Herdr twoja sesja widzi takie wiersze:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as c3 in Herdr terminal t5k; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in Herdr terminal t5k is waiting for you
The change drops the last token of every line …
ccam: agent finished as c3; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

Drugi wiersz pojawia się, gdy agent zatrzymuje się na prompcie uprawnień. W herdr te dwa wiersze podają panel zamiast terminala: `ccam: agent runs as c3 in herdr pane w1:p4; session …` i `ccam: the agent in pane w1:p4 is waiting for you`.

Jeśli poprosisz Claude Code, by uruchomił inny Claude Code, robi to przez ccam, a nie przez `hc run … claude`, więc agent dostaje konto i podlega limitom ccam. W aplikacji Herdr ccam dotyka tylko terminali, które sam otworzył. Nigdy nie zatrzymuje ani nie restartuje silnika aplikacji. [W herdr](/features/agent#in-herdr) opisuje w całości, jak działa `--pane`.

## Ograniczenia

- **Zanim skończy się pierwsza tura.** Claude Code zapisuje plik rozmowy po twoim pierwszym prompcie, a rozmowy, której nie ma, nie można kontynuować. Restart wcześniej nie przywraca sesji. Etykieta konta lub nazwa na pasku bocznym już jest.
- **Zaraz po `/clear`.** Nowa sesja nie ma jeszcze pliku rozmowy, więc wcześniejsze polecenie przywracania zostaje do końca następnej tury. Restart w tym czasie otwiera rozmowę sprzed `/clear`.
- **Sesje `claude -w`.** Claude Code przechowuje rozmowę pod worktree, a polecenie przywracania działa w folderze sesji, więc `--resume` może jej nie znaleźć. Opcja `--worktree` nie jest przenoszona.
- **Panel, w którym Claude Code wcześniej się zakończył (herdr).** herdr może pominąć nazwę dla paska bocznego, wysyłaną przy starcie nowej sesji w takim panelu. Nazwa pojawia się po zakończeniu pierwszej tury.
- **Sesja otwarta z `--resume` lub `--continue` (herdr).** ccam wysyła polecenie na początku, ale herdr może jeszcze nie zauważyć Claude Code i je odrzucić. Koniec pierwszej tury wysyła je ponownie. Ponowne uruchomienie przed tym momentem nie przywróci panelu.
- **Starsze wersje herdr.** W wersjach starszych niż 0.9.2 herdr ignoruje polecenie przywracania.
- **Terminal utworzony, zanim aplikacja Herdr zaczęła nadawać terminalom token.** Taki terminal dostaje etykietę, ale ccam nie może podpisać dla niego zapisu przywracania. Otwórz nowy terminal.
- **Inny nadawca zapisów przywracania (aplikacja Herdr).** Jeśli Claude Code lub inny program zacznie wysyłać własny zapis przywracania dla tej samej sesji, wygrywa najnowszy. ccam wysyła zapis po każdej turze, więc zwykle zostaje ten od ccam.

Opisane zachowanie wynika z dokumentacji i kodu źródłowego herdr 0.9.5 i herdr-core 0.1.23. Każdy z nich może zmienić sposób przyjmowania raportów.

## Problemy i rozwiązania

### Błąd hooka przy każdym starcie sesji i końcu tury

Plugin jest nowszy niż twój ccam, który jeszcze nie zna `ccam hook herdr` (`ccam hook --help` pokazuje hooki, które ma twój ccam). Uruchom `ccam update`.

### Pasek boczny nadal pokazuje `claude` (herdr)

Sprawdź, czy `echo $HERDR_ENV` wypisuje w panelu `1`, czy sesję uruchomiono przez `ccam <name>` (zwykłe `claude` nie jest uruchomieniem ccam) i czy konto ładuje plugin: `ccam ext` go wymienia. W panelu, w którym Claude Code wcześniej się zakończył, nazwa pojawia się po zakończeniu pierwszej tury ([Ograniczenia](#limits)).

### Terminal nie ma etykiety `ccam.account` (aplikacja Herdr)

Sprawdź, czy `echo $HC_TERMINAL_ID` wypisuje adres, czy sesję uruchomiono przez `ccam <name>`, a nie z karty Claude w menu +, i czy konto ładuje plugin (`ccam ext`). Etykieta wymaga `herdr-core` lub `hc` w `PATH`, który widzi Claude Code. Powłoka otwarta przez ssh z terminala aplikacji ma `HC_TERMINAL_ID`, ale może nie mieć żadnego z nich, i wtedy ccam nic nie robi.

### Po restarcie panel otworzył się na złym koncie albo wcale (herdr)

Rozmowa nie miała jeszcze zakończonej tury, albo herdr jest starszy niż 0.9.2, albo w konfiguracji herdr jest `resume_agents_on_restore = false` ([wyżej](#check-that-it-works)), albo integracja herdr z Claude Code otworzyła ponownie panel, którego ccam jeszcze nie zgłosił ([wyżej](#leave-out-herdr-s-claude-code-integration)). Aby kontynuować ręcznie, uruchom `ccam c2 --resume` w folderze panelu.

### Po restarcie terminal jest pustą powłoką albo zniknął (aplikacja Herdr)

Pusta powłoka oznacza, że rozmowa nie miała jeszcze zakończonej tury, że terminal utworzono, zanim aplikacja zaczęła nadawać terminalom token, albo że sesji nie uruchomił ccam. Terminal, który zniknął, nie był zachowany: następnym razem uruchom `hc keep $HC_TERMINAL_ID` ([wyżej](#get-the-conversation-back-after-a-restart)). Aby kontynuować ręcznie, uruchom `ccam c2 --resume` w folderze.

### W przywróconej sesji brakuje opcji

Polecenie zawiera opcje, z którymi uruchomiono proces Claude Code. Opcja ustawiona później, na przykład przez `/add-dir`, nie jest jedną z nich. Polecenie, które przekracza limity polecenia przywracania (zobacz [Co wraca przy przywracaniu](#what-a-restore-brings-back)), zachowuje tylko tryb uprawnień i poziom wysiłku.

### `--pane needs herdr or the Herdr app`

`ccam agent --pane` kończy się kodem 2 i tym komunikatem, gdy nie działa z sesji Claude Code wewnątrz herdr lub aplikacji Herdr. Uruchom sesję w panelu lub terminalu. W aplikacji Herdr `herdr-core` lub `hc` musi też być w `PATH`.

### Terminal pomocniczy nadal jest otwarty (aplikacja Herdr)

ccam zostawia terminal agenta, który zakończył się błędem lub został zatrzymany, żeby można było zobaczyć dlaczego. Odczytaj go przez `hc read t5k`, a gdy skończysz, usuń przez `hc rm t5k`. ccam sam usuwa terminal po odpowiedzi albo gdy agent przechodzi na inne konto na limicie użycia.

### ccam nie mógł uruchomić agenta w terminalu (aplikacja Herdr)

ccam podaje jedną z trzech rzeczy:

- `herdr-core could not start the agent in a Herdr terminal (…)` lub `the Herdr terminal did not start ccam`. Nic nie działało w terminalu. ccam usuwa terminal, który otworzył, i zamiast tego uruchamia zadanie w tle, tak jak `ccam agent` bez `--pane`.
- `the agent's ccam in Herdr terminal t5k failed; see it with: hc read t5k`. ccam wystartował w terminalu, ale zakończył się błędem, zanim Claude Code się uruchomił, na przykład dlatego, że nie znaleziono `claude`. ccam kończy się kodem `1` i zostawia terminal, w którym widać błąd.
- `herdr-core did not see the agent's Claude Code start in Herdr terminal t5k, so ccam stopped it`. ccam kończy się kodem `1` i zostawia terminal do odczytania.

## Co robi ccam

`ccam hook herdr` działa na początku sesji i na końcu każdej tury. Kończy działanie dla sesji, przy której nikt nie siedzi (`claude -p`, sesje w tle), dla workerów `ccam agent`, dla tury subagenta i dla sesji, której nie uruchomił ccam.

- **W herdr** uruchamia `herdr pane report-metadata … --display-agent "claude · c2"` dla nazwy oraz, gdy plik rozmowy istnieje i należy do konta, `herdr pane report-agent-session … -- ccam run c2 --resume <id> …` dla polecenia przywracania.
- **W aplikacji Herdr** uruchamia `hc label <terminal> ccam.account=c2` i zapisuje do terminala Claude Code zapis przywracania z tym samym poleceniem. Zapis jest podpisany własnym tokenem terminala, więc aplikacja przyjmuje go tylko od programu działającego w tym terminalu.

Każde wywołanie `herdr` lub `hc` dostaje 2 sekundy, każdy błąd jest ignorowany, a hook niczego nie wypisuje, więc brakujący albo wolny program nigdy nie objawia się błędem hooka. Ustawia tylko nazwę, etykietę i polecenie przywracania. Stan, który aplikacja pokazuje dla Claude Code (working, idle, blocked), nadal należy do niej: ccam nigdy go nie zgłasza. Gdy Claude Code się zakończy, oba zapominają polecenie przywracania. Wysyłanie go ponownie co turę jest nieszkodliwe i właśnie tak odrzucony raport dostaje kolejną szansę.

## Powiązane

- [Przełączanie kont](/features/launch)
- [Subagenci na innych kontach: w herdr](/features/agent#in-herdr)
- [Wybór konta dla skryptów](/features/pick)
- [Kontynuacja po osiągnięciu limitu](/features/next)
- [Instalacja ccam](/docs/install)
