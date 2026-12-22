---
title: "Subagenci na innych kontach"
description: "ccam agent uruchamia część zadania Claude Code jako inne twoje konto i zwraca odpowiedź Claude, więc jedno długie zadanie korzysta z limitów kilku kont."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "9e994d2f3275"
---

Wbudowani subagenci Claude Code działają jako to samo konto co sesja, która ich uruchomiła, więc zużywają limit użycia tego konta. `ccam agent "<task>"` uruchamia zadanie przez `claude -p` w tym samym folderze, ale jako inne twoje konto, i wypisuje ostatnią odpowiedź Claude. Wywołany z sesji Claude Code działa jak subagent, który zużywa limit innego konta. Dzięki temu jedno długie zadanie może trwać dalej nawet wtedy, gdy kontu samej sesji zabrakłoby już limitu. W [herdr lub aplikacji Herdr](/guides/herdr) agent może zamiast tego działać we własnym panelu lub terminalu, gdzie obserwujesz jego pracę i odpowiadasz na jego prompty uprawnień ([W herdr](#in-herdr)).

## Użycie

Claude Code uruchamia to polecenie swoim narzędziem Bash. Gdy masz zainstalowany [plugin ccam](/docs/install#claude-code-plugin), poproś o to zwykłymi słowami, na przykład „użyj moich innych kont do części tego zadania”, albo zapisz taką prośbę w CLAUDE.md. Skill pluginu każe Claude Code uruchamiać każdego agenta w tle, pisać zadanie zrozumiałe bez dodatkowego kontekstu i dawać agentom, którzy edytują pliki, osobną część pracy albo osobny git worktree.

### Zlecanie zadania agentowi

```sh
ccam agent "find why TestParse fails and fix it; reply with what you changed"
ccam agent --json < task.md
```

`ccam agent "<task>"` uruchamia zadanie przez `claude -p` w tym folderze jako inne konto i czeka, aż się zakończy. Słowa podane po opcjach składają się na jedno zadanie; gdy ich nie ma, ccam czyta zadanie ze standardowego wejścia, jak w drugim wierszu. Ostatnia odpowiedź Claude trafia na standardowe wyjście, a na standardowe wyjście błędów trafiają wiersze zaczynające się od `ccam:`, które podają konto i sesję:

```console
$ ccam agent "summarize what internal/usage does"
ccam: agent runs as work (12% of its 5 hours used); session 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
internal/usage looks up the 5-hour and weekly usage of every account …
ccam: agent finished as work; follow up with: ccam agent --resume 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

`--json` wypisuje zamiast tego `{account, session_id, result, is_error, accounts}`, gdzie `accounts` wymienia wszystkie konta, na których działało zadanie.

Kody wyjścia: własny kod claude (`0`, gdy agent skończył pracę), `75` (`EX_TEMPFAIL`), gdy żadne konto poza wywołującym nie ma zapasu (przy `--pane` – gdy zapasu nie ma żadne konto), i `1` przy innych błędach, na przykład gdy agent próbuje uruchomić kolejnego agenta.

**Miejsca w planach Team i Enterprise.** `ccam agent` sam wybiera konto. W obrębie jednej organizacji Claude Team lub Enterprise uruchamia zadanie na innym miejscu, co może naruszać warunki Anthropic. Zanim zaczniesz na tym polegać, przeczytaj [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) i skonsultuj to ze swoją organizacją i z Anthropic.

### Wybór modelu

```sh
ccam agent --model opus -- "-v breaks the parser: find out why"
```

`--model` ustawia model, na którym działa agent, a przy wyborze konta liczy się wtedy także tygodniowe okno tego modelu. Bez tej opcji agent używa domyślnego modelu konta. Jeśli zadanie zaczyna się od `-`, podaj je po `--`, żeby ccam nie odczytał go jako opcji.

### Kontynuacja rozmowy z agentem

```sh
ccam agent --resume 7f3c9a2e-… "now add a test for it"
```

`--resume <id>` kontynuuje rozmowę wcześniejszego agenta kolejnym zadaniem. Identyfikator sesji znajdziesz w pierwszym i ostatnim wierszu `ccam:` agenta. ccam uruchamia kolejne zadanie w folderze, w którym działał agent, jako to samo konto, jeśli wciąż ma ono zapas, a w przeciwnym razie jako inne ([Jak to działa](#how-it-works), krok 5).

### Zmiana wyboru konta

```sh
ccam agent --strategy expiring "…"
ccam agent --wait=1h "…"
```

`ccam agent` wybiera konto tak samo jak [`ccam pick`](/features/pick) i przyjmuje te same opcje:

- `--max-usage <1-100>`: konta poniżej tego użycia mają pierwszeństwo. Bez tej opcji obowiązuje `auto_max_usage`, a gdy go nie ustawiono, 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: [zasada wyboru](/docs/account-selection#choosing-by-usage). Bez tej opcji obowiązuje `auto_strategy`, a gdy go nie ustawiono, `headroom`.
- `--cross-org`: agent może działać także jako konta innych organizacji. Bez tej opcji decyduje `cross_org`, które jest wyłączone, dopóki go nie ustawisz.
- `--wait[=<duration>]`: gdy żadne konto nie ma zapasu, ccam czeka na reset pierwszego z nich, zamiast kończyć działanie z kodem 75. Czeka najwyżej 5 godzin albo tyle, ile podasz po `=`, jak w drugim wierszu.

### Podgląd wyboru

```sh
ccam --dry-run agent "…"
```

`--dry-run` wypisuje konto, które ccam by wybrał, i polecenie, które by uruchomił, ale niczego nie uruchamia.

### Wykonanie całego planu na innych kontach

Skill `/ccam:agent-driven-development` z pluginu ccam wykonuje plan implementacji tak jak subagent-driven development z superpowers: osobny agent implementujący dla każdego zadania, przegląd po każdym zadaniu i szeroki przegląd na końcu. Każdego z nich uruchamia jednak przez `ccam agent`, więc użycie planu rozkłada się na twoje pozostałe konta, a nie obciąża konta samej sesji. Aby poprawić to, co wykryje przegląd, wznawia tego samego agenta przez `--resume`, dzięki czemu agent zachowuje swoją rozmowę. Gdy żadne konto nie ma zapasu (kod wyjścia 75), tę jedną pracę wykonuje własny subagent sesji. Zainstaluj plugin według opisu w [Plugin dla Claude Code](/docs/install#claude-code-plugin) albo, jeśli już go masz, [zaktualizuj go](/docs/skills#3-update-or-remove).

### Podgląd agentów

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

`ccam agent --list` pokazuje agentów z ostatnich 24 godzin oraz każdego, który wciąż działa, bez względu na to, kiedy się zaczął, od najnowszego: konto, stan, czas rozpoczęcia i zadanie, czyli pierwszy wiersz podanego zadania, obcięty do 80 znaków.

```console
$ ccam agent --list
Account  State               Started  Task
work     running pane w1:p4  3m ago   Task 4: add the --list flag to ccam agent
work     running             8m ago   Review task 3: spec compliance and code quality
side     moved               12m ago  Review task 3: spec compliance and code quality → work
side     done                42m ago  Task 3: record the title and the caller session
work     failed              1h ago   Task 2: print the agent state in a table
```

Stany:

- `starting`: agent uruchomiony z `--pane` otwiera w panelu swojego Claude Code i nie zabrał się jeszcze do zadania;
- `running`: agent pracuje. Agent w panelu herdr lub w terminalu aplikacji Herdr pokazuje po stanie `pane <id>`, jak w pierwszym wierszu powyżej;
- `waiting`: jego konto osiągnęło limit użycia i żadne inne nie ma zapasu, więc czeka na reset któregoś z nich (`--wait`);
- `done`: agent skończył pracę;
- `failed`: zakończył się błędem albo nie zostało konto, jako które mógłby działać dalej;
- `moved`: jego konto osiągnęło limit użycia, a rozmowa przeszła na inne konto. Kolumna zadania kończy się na `→ <account>`, a uruchomienie, które działa dalej, jest osobnym wierszem, jak drugi wiersz `work` powyżej;
- `stopped`: uruchomienie przerwano albo zabito jego `ccam agent`.

`--session <id>` ogranicza listę do agentów uruchomionych przez tę sesję Claude Code, bez względu na to, jak dawno, i można go podać więcej niż raz; `$CLAUDE_CODE_SESSION_ID` to identyfikator sesji, która uruchamia polecenie. Gdy nie ma agentów, wypisuje `No agents for this session.`, a bez `--session` – `No agents in the last 24 hours.` `--json` wypisuje listę obiektów (`[]`, gdy agentów nie ma) z kluczami `session_id`, `account`, `caller`, `caller_session`, `title`, `cwd`, `state`, `moved_to`, `follows`, `pane`, `started_at` i `ended_at` (puste, gdy agent działa lub czeka albo gdy go zabito). `follows` to identyfikator sesji uruchomienia, które to uruchomienie kontynuuje: tego, z którego przeszło dalej na limicie użycia, albo tego, które wskazało `--resume`; przy pierwszym uruchomieniu jest puste. `pane` to panel herdr albo terminal aplikacji Herdr agenta uruchomionego z `--pane`, a dla każdego innego agenta jest puste:

```json
[
  {
    "session_id": "7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f",
    "account": "work",
    "caller": "main",
    "caller_session": "c0ffee00-1111-4222-8333-444455556666",
    "title": "Task 4: add the --list flag to ccam agent",
    "cwd": "/home/me/project",
    "state": "running",
    "moved_to": "",
    "follows": "",
    "pane": "",
    "started_at": "2026-12-05T00:27:10Z",
    "ended_at": ""
  }
]
```

W Claude Code plugin `ccam-agents` pokazuje tę listę dla bieżącej sesji w panelu obok rozmowy, jako drzewo z własnymi subagentami Claude Code i z każdym uruchomieniem, które kontynuuje inne, zawieszonym pod nim, a liczbę działających agentów na pasku stanu; zobacz [Panel agentów](/docs/install#agents-pane).

## W herdr

[herdr](https://github.com/ogulcancelik/herdr) to multiplekser terminala dla agentów kodujących, a aplikacja Herdr to aplikacja desktopowa do ich uruchamiania ([herdr i aplikacja Herdr z ccam](/guides/herdr)). Z sesji Claude Code w panelu herdr lub terminalu aplikacji Herdr `--pane` uruchamia agenta jako interaktywną sesję Claude Code w nowym panelu obok twojego (w aplikacji Herdr w terminalu pomocniczym pod twoją sesją), więc możesz patrzeć, jak pracuje, i odpowiadać na jego prompty uprawnień:

```sh
ccam agent --pane "review the parser change; reply with what is wrong"
ccam agent --pane --json < task.md
```

Panel otwiera się bez przejmowania fokusu, a pasek boczny herdr nazywa go `claude · <account> · agent`; nie potrzeba do tego [pluginu ccam-herdr](/guides/herdr). Kolejni agenci z tej samej sesji układają się pod najnowszym otwartym panelem agenta, więc twój własny panel zwęża się tylko raz. W aplikacji Herdr pasek boczny pokazuje agenta jako wiersz pomocniczy nazwany od jego konta, a kliknięcie wiersza pozwala go obserwować. Wiersze na standardowym wyjściu błędów podają panel:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as side in herdr pane w1:p4; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in pane w1:p4 is waiting for you
The change drops the last token of every line …
ccam: agent finished as side; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

Drugi wiersz pojawia się, gdy agent zatrzymuje się na prompcie uprawnień, a trzeci to ostatnia odpowiedź agenta. W aplikacji Herdr pierwsze dwa wiersze podają terminal zamiast panelu.

- **Konto.** ccam wybiera je tak jak [`ccam pick`](/features/pick), z tymi samymi opcjami co wyżej, a kandydatem jest też konto sesji, która go wywołała. Gdy to ono zostanie wybrane, standardowe wyjście błędów mówi `(this session's account)`. Inne foldery zalogowane na to samo konto Claude nadal odpadają, tak samo inne organizacje, chyba że podasz `--cross-org`. Bez `--pane` `ccam agent` nadal nigdy nie działa jako konto, które go wywołało. Agent dostaje tryb uprawnień i poziom wysiłku sesji wywołującej i nic więcej, jak [niżej](#how-it-works).
- **Prompty uprawnień.** Odpowiadasz na nie w panelu. Gdy agent zatrzymuje się na którymś z nich, herdr pokazuje powiadomienie `ccam: agent on <account> needs you`, a ccam wypisuje `ccam: the agent in pane <pane> is waiting for you`. Aplikacja Herdr zamiast powiadomienia oznacza kartę terminala jako wymagającą ciebie. Sesja Claude Code, która wywołała agenta, nie odpowiada za ciebie.
- **Pytania o zadanie.** Agent działa bez narzędzia AskUserQuestion, więc takie pytanie zapisuje w odpowiedzi, która wraca do sesji wywołującej jako wynik. Ta sesja odpowiada przez `--resume`.
- **Zakończenie.** ccam czeka, aż tura agenta się skończy, po czym kończy działanie Claude Code, w którym pracuje agent; naciśnięcie Esc w panelu, by przerwać agenta, nie jest zakończeniem, więc ccam dalej czeka na jego następną odpowiedź. Panel zostaje otwarty i pokazuje wiersz od ccam o tym, jak agent się zakończył, a potem ostatnią odpowiedź agenta. Wyjście jest takie samo jak bez `--pane`, a `--json` dodaje panel: `{account, session_id, result, is_error, accounts, pane}`. W aplikacji Herdr ccam usuwa terminal, gdy agent odpowie albo przejdzie na inne konto na limicie użycia, a po nieudanym lub zatrzymanym uruchomieniu zostawia go, żeby można było przeczytać w terminalu, dlaczego.
- **Kontynuacja.** `ccam agent --pane --resume <id> "<follow-up>"` otwiera rozmowę ponownie w tym samym panelu, gdy panel jest jeszcze otwarty, a jego powłoka czeka na polecenie. Gdy zamkniesz panel albo uruchomisz w nim inny program, ccam otwiera zamiast tego nowy panel. ccam nie zamyka panelu herdr, gdy agent się zakończy. Zamknij go przez `herdr pane close <pane>`, gdy już go nie potrzebujesz; ccam zajmuje się tylko panelami, które sam otworzył. Aplikacja Herdr zawsze otwiera nowy terminal dla kontynuacji.
- **Na limicie użycia** rozmowa przechodzi na inne konto, tak jak bez `--pane`: w tym samym panelu, gdy jego powłoka znów czeka na polecenie, a w przeciwnym razie w nowym (w aplikacji Herdr zawsze w nowym terminalu). Gdy opcja `--wait` poczekała na reset konta, rozmowa zawsze toczy się dalej w nowym panelu, bo stary panel mógł w międzyczasie zostać przez ciebie użyty.
- **Gdy panel nie może uruchomić ccam (herdr).** ccam uruchamia agenta, wpisując krótkie polecenie `ccam` w powłoce panelu, więc `ccam` musi być w `PATH` tej powłoki. Gdy panel go nie uruchomi, ccam zamyka panel otwarty na potrzeby tego uruchomienia (panel użyty ponownie przez `--resume` zostaje otwarty), podaje powód na standardowym wyjściu błędów i zamiast tego uruchamia zadanie w tle. Gdy ccam wystartował w panelu, ale herdr nie rozpoznaje Claude Code agenta, ccam go zatrzymuje, zamyka panel i kończy się kodem `1`. Gdy ccam w panelu zakończył się błędem, zanim Claude Code się uruchomił, na przykład dlatego, że nie znaleziono `claude`, panel zostaje otwarty z tym błędem, a ccam kończy się kodem `1`. Aplikacja Herdr uruchamia ccam przez jego pełną ścieżkę, bez powłoki, więc ccam nie musi tam być w żadnym PATH. Jej błędy kończą się tak samo: terminal, który nie uruchomił ccam, jest usuwany, a zadanie działa w tle, natomiast terminal, w którym ccam lub Claude Code zakończył się błędem, zostaje do odczytania.
- **Poza herdr i w systemie Windows.** `--pane` poza panelem herdr i terminalem aplikacji Herdr kończy się kodem `2`. W systemie Windows uruchamia agenta w tle i mówi o tym na standardowym wyjściu błędów, bo tamtejszy Claude Code można zakończyć tylko przez zabicie procesu.

Gdy masz zainstalowany [plugin ccam](/docs/install#claude-code-plugin), jego skill i `/ccam:agent-driven-development` dodają `--pane` do agentów, których uruchamiają, ilekroć Claude Code działa w herdr lub aplikacji Herdr, i zamykają otwarte przez siebie panele herdr, gdy skończą z nimi pracę (terminal aplikacji Herdr usuwa sam ccam). Jeśli masz już plugin, [zaktualizuj go](/docs/skills#3-update-or-remove).

## Jak to działa

1. **Konto wywołujące odpada.** Agent nigdy nie działa jako konto, z którego wywołano `ccam agent` (konto sesji uruchomionej przez ccam, a w przeciwnym razie konto folderu wskazanego przez `CLAUDE_CONFIG_DIR`, a gdy i tego nie ma, konto, które ccam uruchomiłby w tym folderze), z wyjątkiem [`--pane`](#in-herdr). Nie działa też jako inny folder zalogowany na to samo konto Claude, bo taki folder ma z nim wspólne limity. Agent zostaje w [organizacji](/docs/account-selection#staying-in-one-organization) konta wywołującego, chyba że podasz `--cross-org`.
2. **Wybór działa jak w `ccam pick`.** ccam sprawdza użycie tak samo jak [`ccam pick`](/features/pick), a agenci uruchomieni w odstępie do 2 minut od siebie dostają różne konta, dopóki wystarczająco wiele kont ma zapas.
3. **Agent działa z uprawnieniami sesji, nigdy większymi.** W `claude -p` nie ma nikogo, kto zezwoliłby na użycie narzędzia, więc agent dostaje tryb uprawnień i poziom wysiłku sesji, która go wywołała. Gdy uruchomisz go z terminala, obowiązuje domyślny tryb Claude Code i reguły uprawnień z twoich ustawień. `ccam agent` nie ma opcji, która dawałaby więcej uprawnień.
4. **Na limicie użycia rozmowa przechodzi na inne konto.** Gdy konto agenta osiągnie limit, ccam zapisuje go tak, jak zrobiłby to [hook pluginu](/features/usage#the-limit-record), i kontynuuje tę samą rozmowę jako konto z największym zapasem. Claude Code kopiuje ją tam (`--resume <file> --fork-session`), a pierwsza wiadomość brzmi: „Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.” ccam próbuje każdego konta tylko raz.
5. **ccam zapisuje każdą rozmowę agenta** w `~/.local/state/ccam/agent/<session id>.json` i przechowuje ją przez 30 dni: konto, folder, tytuł zadania, konto i sesję Claude Code, które go wywołały, stan, sesję, którą kontynuuje (`follows`, gdy działa dalej po innym uruchomieniu), panel herdr lub terminal aplikacji Herdr, w którym działa (`--pane`), oraz czas rozpoczęcia i zakończenia. Dopóki agent działa, jego `ccam agent` trzyma obok zapisu plik blokady `<session id>.lock`; dzięki niemu `--list` odróżnia działającego agenta od zabitego i nie czyta wyjścia agenta. `--resume <id>` kontynuuje rozmowę w jej folderze jako konto, które ją prowadziło, jeśli wciąż ma ono zapas, a w przeciwnym razie jako inne. [`ccam next --continue`](/features/next) pomija rozmowy agentów, więc nadal kontynuuje twoje rozmowy.

## Bezpieczeństwo i przypadki brzegowe

- Agent nie może uruchamiać własnych agentów: ccam oznacza go zmienną `CCAM_AGENT=1`, a w takim procesie `ccam agent` odmawia działania.
- Zatrzymanie `ccam agent` (Ctrl+C, sygnał albo przerwanie polecenia przez Claude Code) zatrzymuje też agenta. Z `--pane` kończy to Claude Code agenta i zostawia jego panel lub terminal otwarty.
- Agent nie widzi rozmowy, z której go wywołano, tylko swoje zadanie.
- Agenci, którzy jednocześnie edytują te same pliki, nadpisują sobie nawzajem pracę. Daj każdemu osobną część zadania albo osobny git worktree.
- Gdy sesja wywołująca przenosi się na inne konto ([`auto_switch`](/features/auto-switch)), uruchomieni przez nią agenci zatrzymują się razem z nią. Ich rozmowy zostają: `--resume <id>` je kontynuuje.
- `agent` jest nazwą polecenia, więc żadne nowe konto nie może nazywać się `agent`; istniejące konto o tej nazwie nadal uruchomisz przez `ccam run agent`.

## Powiązane

- [Jak ccam wybiera konto](/docs/account-selection)
- [Wybór konta dla skryptów](/features/pick)
- [Kontynuacja po osiągnięciu limitu](/features/next)
- [Sesje w tle wszystkich kont](/features/agents)
