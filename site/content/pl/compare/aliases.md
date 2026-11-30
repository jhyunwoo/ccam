---
title: "ccam w porównaniu z aliasami powłoki"
description: "Porównanie funkcja po funkcji: aliasy powłoki ustawiające CLAUDE_CONFIG_DIR i ccam jako sposoby na uruchamianie kilku kont Claude Code."
updated: 2026-10-26
order: 1
translation: machine
sourceHash: "c30d84bceba0"
---

Osobny alias powłoki dla każdego konta to najprostszy sposób na kilka kont Claude Code. ccam pod maską robi to samo, a do tego dodaje współdzielenie, przełączanie i śledzenie użycia.

## Konfiguracja z aliasami

Dodaj do `~/.bashrc` lub `~/.zshrc` po jednym wierszu dla każdego dodatkowego konta, otwórz nowy terminal i uruchom raz alias, żeby się zalogować:

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

`claude` pozostaje twoim pierwszym kontem, a `claude-work` uruchamia drugie. Ten sposób [opisuje dokumentacja Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts).

## Konfiguracja z ccam

Zainstaluj ccam i dodaj konto, tutaj od razu z własnym poleceniem skrótu:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add work --shortcut ccwork
```

`ccam work` i `ccwork` uruchamiają to konto i oba działają też w skryptach.

## Zestawienie

| | Alias powłoki | ccam |
| --- | --- | --- |
| Osobne loginy | Tak | Tak |
| Konfiguracja każdego konta | Edycja `~/.bashrc`, logowanie | `ccam add` |
| Działa w skryptach i innych programach | Nie, aliasy istnieją tylko w powłoce | Tak, `ccam work` i skróty takie jak `ccwork` to prawdziwe polecenia |
| Współdzielone ustawienia, `CLAUDE.md`, rozszerzenia | Ręczne kopiowanie lub linkowanie | Tak, osobno dla każdego elementu, z kopiami zapasowymi |
| Współdzielone serwery MCP | Ręcznie, na każdym koncie | Raz, przez `ccam mcp add` |
| Kontynuacja rozmowy na innym koncie | Nie | `ccam next --continue` |
| Użycie wszystkich kont | Nie | `ccam usage` |
| Wybór konta z największym zapasem | Nie | `ccam next --auto` |
| Ponowne uruchomienie zadania `-p` na innym koncie po osiągnięciu limitu | Nie | `ccam --fallback` |
| Konto dla każdego folderu projektu | Nie | `ccam folder` |
| Nazwa konta na pasku stanu | Nie | `ccam statusline install` |
| Naprawa zepsutych linków | Ręcznie | `ccam doctor --fix` |
| Dodatkowe oprogramowanie | Brak | Jeden statyczny plik binarny |

Wybierz aliasy, jeśli masz dwa konta i nie chcesz niczego między nimi współdzielić. Wybierz ccam, jeśli chcesz, żeby konta działały jak jedna spójna konfiguracja. Możesz zacząć od aliasów i przejść na ccam później: `ccam import` rejestruje istniejące foldery `~/.claude-*` tam, gdzie są.

Poradnik [Kilka kont Claude Code na jednym komputerze](/guides/multiple-claude-code-accounts) wyjaśnia oba podejścia krok po kroku, a strona [ccam i inne narzędzia do przełączania kont](/compare/account-switchers) porównuje ccam z narzędziami, które podmieniają jeden login.
