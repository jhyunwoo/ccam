---
title: "Współdzielone serwery MCP"
description: "Jedna lista serwerów MCP na grupę dzięki ccam mcp add, add-json, list, remove i import, przekazywana przez --mcp-config lub synchronizowana z każdym kontem."
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

Przez `ccam mcp` dodasz serwer MCP raz dla wszystkich kont, a przez `ccam mcp import` udostępnisz pozostałym kontom serwer dodany w trakcie sesji na jednym z nich. Claude Code przechowuje serwery MCP użytkownika w `.claude.json`, tym samym pliku, w którym jest login konta, więc tego pliku nie można współdzielić między kontami. Dlatego ccam przechowuje współdzielone serwery w pliku grupy, `mcp.json`, i przy uruchomieniu przekazuje go każdemu kontu z grupy.

## Użycie

`ccam mcp list` niczego nie zmienia i przyjmuje `--dry-run`; `add`, `add-json`, `remove` i `import` tę opcję odrzucają i niczego nie zmieniają. `-h` lub `--help` po dowolnym z tych poleceń pokazuje jego pomoc.

### Dodawanie serwera

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

`ccam mcp add <name> -- <command>` dodaje serwer lokalny (stdio): Claude Code uruchamia polecenie podane po `--` razem z jego argumentami. `-e` lub `--env KEY=VALUE` przekazuje temu poleceniu zmienną środowiskową; opcję można powtarzać.

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

`--url` dodaje serwer zdalny, z którym Claude Code łączy się przez sieć. `--transport` określa sposób połączenia: `http` (domyślnie) albo `sse`. `--header 'Name: value'` wysyła z każdym żądaniem nagłówek HTTP, na przykład z tokenem; tę opcję też można powtarzać. `add` wymaga polecenia po `--` albo `--url`, a bez nich kończy się błędem `a command to run (after --) or --url is required`. `--header` dotyczy tylko serwerów z `--url`, a `--env` tylko serwerów uruchamianych poleceniem.

Zmiana obowiązuje od następnego uruchomienia każdego konta; działające sesje zachowują serwery, z którymi wystartowały:

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

Jeśli dodasz nazwę, którą grupa już ma, ccam zastępuje jej definicję i wypisuje `updated` zamiast `added`. Serwery docierają do konta tylko wtedy, gdy konto należy do tej grupy, a grupa współdzieli MCP (`ccam group set <group> --add mcp`); jeśli grupa tego nie robi, `add` o tym informuje.

### Dodawanie serwera z definicji JSON

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

`ccam mcp add-json` przyjmuje ten sam JSON co `claude mcp add-json`. Definicja musi być obiektem z polem `command` lub `url`.

### Wybór grupy

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g` lub `--group` umieszcza serwer w innej grupie. Bez tej opcji `add`, `add-json` i `remove` używają jedynej grupy, przez którą jakieś konto współdzieli MCP, a jeśli takich grup jest więcej lub nie ma żadnej, grupy `default`. `import` zawsze używa grupy, przez którą konto współdzieli MCP, a `list` pokazuje wszystkie grupy, więc `-g` nie ma na nie wpływu.

### Wyświetlanie i usuwanie serwerów

```sh
ccam mcp list
ccam mcp remove ctx
```

`ccam mcp list` pokazuje serwery wszystkich grup:

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

Pod grupami wymienia każdy serwer, który nie dociera do pozostałych kont:

- `only in account work: pg` przy serwerze, który konto dodało tylko dla siebie;
- `only in account side, for /home/me/code/app only: notes` przy serwerze dodanym dla jednego folderu (zwykłe `claude mcp add`, zobacz niżej);
- `account work has its own …, used in its sessions in place of the group's`, gdy własny serwer konta ma nazwę serwera grupy;
- `.mcp.json` tego folderu i konta, w których czeka on na zatwierdzenie (`waiting for approval in`);
- serwery oznaczone jako `in no account, only in ~/.claude.json (plain claude's)`, wraz z poleceniem [`ccam migrate --mcp`](/features/migrate), które je kopiuje.

`ccam mcp remove ctx` usuwa serwer z grupy, a także z kopii, które uruchomienia Remote Control utworzyły w plikach `.claude.json` kont.

### Współdzielenie własnych serwerów konta

```sh
ccam mcp import work
ccam mcp import work gh --force
```

`ccam mcp import work` przenosi serwery, które ma tylko `work`, także te dostępne tylko w jednym folderze, do grupy, przez którą konto współdzieli MCP, a potem usuwa je z `.claude.json` konta, wcześniej robiąc kopię zapasową. Serwer, którego nazwy grupa używa już dla innej definicji, ccam pomija. `--force` zamiast tego zastępuje definicję grupy, a stary `mcp.json` najpierw zapisuje; `--keep-local` zostawia wpisy w `.claude.json` konta ([jak to działa](#leaving-and-joining)).

## Jak to działa

Pliki, których to dotyczy:

- `~/.local/share/ccam/groups/<group>/mcp.json`: współdzielone serwery, `{"mcpServers": {…}}`, w formacie, który czyta `--mcp-config`. ccam zapisuje go przez plik tymczasowy i zmianę nazwy, z uprawnieniami `0600`, bo wpisy serwerów często zawierają klucze API, i tylko pod blokadą `<group>/.mcp.json.lock`, więc dwa polecenia `ccam mcp add` uruchomione naraz zachowują oba swoje serwery.
- `~/.local/share/ccam/profiles/<name>/.claude.json`: własny plik Claude Code z serwerami konta. ccam odczytuje z niego tylko wartość `mcpServers`, wyszukując ten jeden klucz, i na ścieżce uruchamiania nigdy nie parsuje całego pliku.
- `~/.local/state/ccam/mcp/<name>/`: plik `seen`, `sync-stamp` (z hashem każdej kopii zapisanej przez ccam, żeby odróżnić kopię, której nikt nie zmienił, od kopii edytowanej przez ciebie), `sync-checked` (co strategia sync widziała ostatnio), `kept` (serwery, które konto zachowało, gdy przestało współdzielić MCP) oraz kopie zapasowe `.claude.json`.

Są dwie strategie, które ustawia `mcp_strategy` w `~/.config/ccam/config.toml`. Domyślna jest strategia flagi:

<!-- motion:mcp-flag -->

1. ccam znajduje grupę MCP konta i jednym wywołaniem `stat` sprawdza, czy `mcp.json` grupy istnieje, bez parsowania go.
2. ccam wstawia `--mcp-config=<path>` zaraz po `claude`, przed twoimi argumentami, więc twoje własne `--mcp-config` lub `--strict-mcp-config` nadal działają i nakładają się na flagę ccam.
3. ccam sprawdza, czy `.claude.json` konta zmienił się od ostatniego uruchomienia, i tylko wtedy parsuje jego serwery.
4. ccam zastępuje się procesem Claude Code (`exec`).

Argument trafia zaraz po `claude`, przed twoje argumenty:

<!-- motion:launch-mcp -->

ccam przekazuje ścieżkę jako jeden argument, `--mcp-config=<path>`, a nie jako dwa. `--mcp-config` w Claude Code przyjmuje kilka wartości, więc `claude --mcp-config a.json "prompt"` odczytałoby prompt jako drugi plik konfiguracji i zakończyło się błędem `MCP config file not found`. Forma jednoargumentowa tego unika, więc prompt lub podpolecenie po niej działa. ccam odczytuje podpolecenie Claude Code z argumentów tak samo jak Claude Code, pomijając opcje razem z ich wartościami, i nie dodaje flagi tam, gdzie Claude Code ją odrzuca: przy `remote-control` lub `rc` (niżej), przy poleceniu sesji w tle podanym na początku (`attach`, `logs`, `stop`, `kill`, `respawn`, `rm`) oraz przy `ccam work mcp list`, `get` i `remove`. Przy tych trzech ccam zamiast tego wymienia serwery grupy na standardowym wyjściu błędów:

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

Każde inne podpolecenie i każda sesja dostają flagę. Claude Code wczytuje serwery z `--mcp-config` oprócz własnych serwerów konta; przy kolizji nazw wygrywa wpis w `.claude.json`. Strategia flagi zapisuje `.claude.json` tylko na potrzeby Remote Control, gdy konto przestaje współdzielić MCP lub znów zaczyna ([niżej](#leaving-and-joining)), oraz przy `ccam mcp import`.

`claude remote-control` (`rc`) nie przyjmuje `--mcp-config`, a jego sesje czytają serwery tylko z `.claude.json`. Przy `ccam work rc` ccam pomija flagę i, jeśli działa w terminalu, pyta, czy skopiować serwery grupy do `.claude.json`, z kopią zapasową, tak jak robi to strategia `sync`. Pyta, dopóki nie powstanie kopia, a potem ponownie dopiero wtedy, gdy zmieni się `mcp.json` grupy albo zniknie skopiowany serwer ([Remote Control](/guides/remote-control#what-ccam-does)). Ponieważ taka kopia przy kolizji nazw wygrywa z `--mcp-config`, `ccam mcp add`, `add-json`, `remove` i `import` aktualizują kopie przechowywane przez inne konta grupy:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

Wiersz `✓ Updated` pojawia się tylko wtedy, gdy kopia się zmieniła. W ten sam sposób ccam aktualizuje kopię utworzoną przez starszą wersję ccam oraz kopię po `ccam migrate`.

Serwer dodany w trakcie sesji przez `claude mcp add` trafia tylko do `.claude.json` tego konta. Zwykłe `claude mcp add` używa zakresu lokalnego: serwer ładuje się dla tego jednego konta w tym jednym folderze (`-s user` udostępnia go kontu we wszystkich folderach). ccam nie widzi tego w chwili, gdy to się dzieje, bo Claude Code już zastąpił proces ccam, więc sprawdza to przy następnym uruchomieniu. Plik `seen` przechowuje czas modyfikacji `.claude.json` i nazwy serwerów, które już zgłoszono. Gdy czas się różni, ccam porównuje nazwy z grupą i przy obu strategiach raz wypisuje wskazówkę dla każdego nowego serwera, nie czekając na odpowiedź:

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

Wskazówka wymienia też własny serwer konta o nazwie serwera grupy, bo w sesjach konta wygrywa jego własny serwer.

Przy `mcp_strategy = "sync"` serwery pojawiają się w `claude mcp list` i `/mcp` jako zwykłe serwery użytkownika, a ccam przed uruchomieniem zapisuje je w `.claude.json` każdego konta:

<!-- motion:mcp-sync -->

1. ccam porównuje czas modyfikacji `mcp.json` grupy z `sync-stamp`, a `.claude.json` konta z tym, co widział ostatnio. Jeśli nic się nie zmieniło, na tym koniec. W przeciwnym razie sprawdza też, czy każdy serwer grupy nadal jest w `.claude.json`, i przywraca kopię, która zniknęła (`put back group default's MCP servers that were gone from account work's .claude.json: ctx`).
2. Zakłada blokadę samego Claude Code, czyli folder `.claude.json.lock` obok pliku, tworzony przez `mkdir`. Czeka do 2 sekund i traktuje blokadę starszą niż 10 sekund jako porzuconą, tak jak biblioteka blokad Claude Code.
3. Zapisuje bieżący `.claude.json` w `backups/` w folderze stanu i zachowuje 5 najnowszych kopii.
4. Ustawia każdy serwer grupy w `mcpServers`, usuwa wcześniej zapisane przez siebie serwery, których grupa już nie ma, i zapisuje plik atomowo, z jego pierwotnymi uprawnieniami, ale tylko wtedy, gdy coś się zmieniło. Zmienia lub usuwa wyłącznie te zapisane przez siebie kopie, których od tamtej pory nikt nie zmienił. Jeśli konto ma własny serwer o tej samej nazwie co serwer grupy, ccam zachowuje serwer konta i raz o tym informuje: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`.
5. Zapisuje nowy znacznik z hashem każdej kopii, a Claude Code startuje bez `--mcp-config`.

Gdy działa sesja konta, bez względu na to, jak uruchomiono Claude Code, ccam pomija synchronizację z komunikatem `ccam: account work is already running, skipping MCP sync`, bo Claude Code w trakcie działania przepisuje `.claude.json`. Gdy synchronizacja się nie uda, ccam wypisuje `ccam: MCP sync failed (launching anyway): …` i mimo to uruchamia konto.

### Opuszczanie i dołączanie

Konto, które przestaje współdzielić MCP (`ccam group leave`, `ccam group set --remove mcp`, `ccam group remove --leave`), zachowuje serwery grupy: plan kopiuje je do jego `.claude.json`, z kopią zapasową, a jego własne serwery o tych samych nazwach zostają. Z `--fresh` konto nie dostaje żadnych, a plan wymienia serwery, które przestaną się ładować. Gdy konto ponownie dołączy do grupy, która ma te serwery, ccam usuwa zachowane kopie, których nikt nie zmienił, więc późniejsze zmiany w grupie znów do niego docierają.

`ccam mcp import` przenosi własne serwery konta do jego grupy:

<!-- motion:mcp-import -->

ccam odczytuje serwery konta, jego własne i te dostępne tylko w jednym folderze, i porównuje każdy z serwerem grupy o tej samej nazwie, ignorując kolejność kluczy i odstępy. Serwer folderu staje się serwerem grupy dla każdego folderu (`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`); jedną nazwę z dwiema różnymi definicjami w folderach ccam odrzuca. Serwerów pluginów nie proponuje, bo dostarcza je plugin. Serwer, którego grupa nie ma albo ma z tą samą definicją, ccam kopiuje. Serwer z inną definicją pomija, bo definicji grupy używają wszystkie pozostałe konta:

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

Z `--force` ccam zastępuje serwer grupy, a poprzedni `mcp.json` najpierw zapisuje w `.ccam-backup/<time>/mcp.json` w folderze grupy. Następnie ccam usuwa skopiowane wpisy z `.claude.json` konta, własne i folderowe, w jednym zapisie, pod tą samą blokadą i po wykonaniu kopii zapasowej w folderze stanu. ccam trzyma `mcp.json` grupy zablokowany od chwili odczytania pliku aż do usunięcia tych wpisów, więc nikt w międzyczasie nie usunie serwera z grupy. Jest to potrzebne, bo przy kolizji nazw wpis konta wygrałby z wpisem grupy. Z `--keep-local` wpisy zostają w `.claude.json` konta.

## Bezpieczeństwo i przypadki brzegowe

- **Logowania.** Serwery logujące się przez OAuth trzymają tokeny w `.credentials.json` każdego konta (`mcpOAuth`), a nie na liście serwerów, więc współdzielenie serwera nie współdzieli logowania. Zaloguj się raz na każdym koncie przez `/mcp`. ccam nigdy nie kopiuje logowań; [`ccam migrate`](/features/migrate) też tego nie robi, bo skopiowany token odświeżania wylogowuje wszystkich pozostałych posiadaczy. [`ccam ext`](/features/ext) i `ccam doctor` wymieniają serwery, do których konto nie jest zalogowane, choć inne konto jest, a `ccam next --continue` podaje, których logowań brakuje nowemu kontu. Grupa nigdy nie dostaje pliku logowania.
- **Działające konta.** `import` kopiuje do grupy, ale zostawia własne wpisy działającego konta i o tym informuje; uruchom polecenie ponownie po zakończeniu sesji. Synchronizacja pomija działające konta. Oba mechanizmy wykrywają też sesje Claude Code uruchomione bez ccam.
- **Kopie dla Remote Control.** Kopia działającego konta pozostaje nietknięta: `Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Przy `mcp_strategy = "sync"` nie trzeba niczego aktualizować, bo każde uruchomienie synchronizuje serwery.
- **Uszkodzone pliki.** Jeśli `.claude.json` nie jest poprawnym JSON-em, synchronizacja zostawia go bez zmian i zgłasza błąd. Jeśli w ciągu 2 sekund nie da się założyć blokady, ccam zgłasza `could not lock … (Claude Code is writing the file)`.
- **Konta, które nie współdzielą MCP.** `import` odmawia i każe najpierw dodać konto do grupy, która współdzieli MCP (`ccam group join <group> side`).
- **Nazwy grup.** `-g` przyjmuje tylko nazwę grupy, która staje się nazwą folderu w `groups/`, więc nazwy takie jak `../x` ccam odrzuca.

## Powiązane

- [Współdzielenie między kontami](/features/share)
- [Kopiowanie istniejącej konfiguracji](/features/migrate)
- [Remote Control z ccam](/guides/remote-control)
- [Opis poleceń](/docs/commands)
