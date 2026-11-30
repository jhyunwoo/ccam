---
title: "Sesje w tle wszystkich kont"
description: "ccam agents pokazuje w jednej tabeli agentów w tle i otwarte sesje Claude Code ze wszystkich kont, a ccam attach otwiera wybraną sesję po identyfikatorze."
updated: 2026-11-29
order: 14
translation: machine
sourceHash: "39ba698776aa"
---

Claude Code przechowuje sesje w tle (`claude --bg`, widok agentów) osobno dla każdego konta, więc `claude agents` pokazuje tylko sesje konta, na którym właśnie działa. `ccam agents` pyta wszystkie konta naraz i pokazuje ich sesje razem, a `ccam attach <id|name>` otwiera sesję w tle jako to konto, które ją uruchomiło.

## Użycie

### Uruchamianie sesji w tle

```sh
ccam work --bg "fix the flaky test"
```

`--bg` to opcja samego Claude Code. ccam przekazuje ją dalej jak każdy argument po nazwie konta, więc sesja działa w tle jako `work`.

### Sesje wszystkich kont

```sh
ccam agents
ccam agents --all
ccam agents --json
```

`ccam agents` pyta wszystkie konta naraz i wyświetla ich sesje w jednej tabeli, od najnowszych:

```console
$ ccam agents
Account   ID        Name   State           Folder      Started
work      -         -      open (busy)     ~/code/web  just now
personal  49ec0028  probe  blocked, idle   ~/code/app  12m ago
Open a background session with `ccam attach <id>`.
```

Kolumna `State` pokazuje stan sesji w tle (`working`, `blocked`, `done`, `failed`, `stopped`) i to, co robi jej proces (`busy`, `waiting`, `idle`); otwarta sesja interaktywna ma stan `open`.

`--all` wyświetla też sesje w tle, które się zakończyły, nie powiodły się albo zostały zatrzymane. `--json` wypisuje sesje jako JSON dla skryptów, każdą z polem `account`, czyli kontem, do którego należy.

### Otwieranie sesji

```sh
ccam attach 49ec0028
ccam attach 49ec
ccam attach probe
```

`ccam attach <id|name>` otwiera sesję w tle jako konto, które ją uruchomiło. Wystarczy jednoznaczny prefiks identyfikatora, jak w drugim wierszu. Słowo, które nie jest prefiksem identyfikatora, ccam porównuje z nazwami sesji bez względu na wielkość liter, jak w trzecim wierszu.

Wszystko po identyfikatorze trafia bez zmian do `claude attach`, łącznie z opcjami: `ccam attach 49ec --dry-run` przekazuje `--dry-run` do Claude Code. Jeśli chcesz zamiast tego wypisać polecenie, umieść `--dry-run` przed identyfikatorem (`ccam --dry-run attach 49ec` lub `ccam attach --dry-run 49ec`).

## Jak to działa

1. Dla każdego konta ccam uruchamia równolegle `claude agents --json` (z `--all`, jeśli ją podasz) z `CLAUDE_CONFIG_DIR` tego konta, każde wywołanie z limitem czasu 15 sekund. Polecenie czyta własną listę sesji konta i nie uruchamia usługi Claude Code działającej w tle.
2. Do każdego wpisu ccam dodaje nazwę konta i sortuje listę według czasu uruchomienia, od najnowszych. Konto, które nie odpowiada, ccam wymienia na standardowym wyjściu błędów i pomija, a potem kończy działanie z kodem 1, żeby skrypt nie wziął błędu za pustą listę.
3. `ccam attach` szuka `jobs/<id>` w folderze każdego konta, bo tam Claude Code trzyma sesję w tle, i uruchamia `claude attach <id>` jako to konto, tak samo jak `ccam <name>` uruchamia Claude Code. Słowo, które nie jest prefiksem identyfikatora, ccam porównuje z nazwami sesji bez względu na wielkość liter, a słowa, które wygląda jak identyfikator, nigdy nie bierze za nazwę.

## Bezpieczeństwo i przypadki brzegowe

- Identyfikatory sesji w tle należą do jednego konta: `claude attach` uruchomione jako inne konto ich nie znajdzie. Właśnie ten problem rozwiązuje `ccam attach`.
- Jeśli sesje na dwóch kontach mają wspólny prefiks identyfikatora albo słowo w nazwie, `ccam attach` wymienia je i prosi o dłuższy identyfikator lub nazwę.
- ccam przekazuje współdzielone serwery MCP do Claude Code przez `--mcp-config=<file>` w jednym argumencie, który `claude agents` i `claude attach` przyjmują; po restarcie sesje w tle nadal używają tego pliku.
- Usługa w tle konta z kluczem API bierze klucz z powłoki, która ją uruchomiła. Dlatego pierwszą sesję w tle takiego konta uruchom przez ccam (`ccam gw --bg …`), żeby usługa dostała klucz.

## Powiązane

- [Przełączanie kont](/features/launch)
- [Wybór konta dla skryptów](/features/pick)
- [Panel](/features/dashboard)
