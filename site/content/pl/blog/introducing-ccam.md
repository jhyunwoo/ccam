---
title: "Przedstawiamy ccam"
description: "Dlaczego powstał ccam, co daje osobom z kilkoma kontami Claude Code i jak udaje mu się nie przeszkadzać w pracy."
updated: 2026-11-29
order: 1
translation: machine
sourceHash: "1c216080e7ca"
---

ccam to małe narzędzie wiersza poleceń dla osób, które na jednym komputerze używają więcej niż jednego konta Claude Code: prywatnego i służbowego albo kilku kont do jednego długiego projektu.

## Problem

Claude Code obsługuje kilka kont przez [`CLAUDE_CONFIG_DIR`](/guides/claude-config-dir): jeden folder na konto. W praktyce każdy folder jest samotną wyspą. Ustawienia, `CLAUDE.md`, serwery MCP, agentów i skille trzeba konfigurować od nowa w każdym folderze i ręcznie pilnować ich zgodności. Rozmowy zostają tam, gdzie się zaczęły. A o tym, że konto osiągnęło limit użycia, dowiadujesz się dopiero wtedy, gdy próbujesz z niego skorzystać.

## Co robi ccam

- `ccam add` tworzy folder, uruchamia logowanie i, jeśli chcesz, nadaje kontu skrót o wybranej przez ciebie nazwie, na przykład `ccwork`.
- `ccam work` i `ccwork` uruchamiają Claude Code jako to konto i przekazują każdy argument bez zmian.
- Serwery MCP, ustawienia, `CLAUDE.md` i rozszerzenia są współdzielone przez linki, z osobnym wyborem dla każdego elementu i każdego konta. Loginy nigdy nie są współdzielone.
- `ccam usage` pokazuje 5-godzinne i tygodniowe użycie wszystkich kont, a `ccam next --continue` kontynuuje rozmowę na następnym koncie.

## Nie przeszkadza w pracy

Narzędzie, które uruchamiasz przed każdą sesją, nie powinno kosztować niczego, co da się odczuć. ccam czyta jeden plik konfiguracji, sprawdza każdy współdzielony link jednym lub dwoma wywołaniami systemowymi, a potem zastępuje się procesem `claude`. Dodaje około 4 milisekund i domyślnie nie działa w trakcie pracy.

Ostrożnie obchodzi się też z plikami. Przed każdą zmianą współdzielenia ccam wypisuje plan, a oryginały zachowuje w folderze kopii zapasowych. `ccam doctor` sprawdza linki, uprawnienia i loginy oraz naprawia to, co da się bezpiecznie naprawić.

## Wypróbuj

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add
```

Strona [Pierwsza konfiguracja](/docs/quick-start) prowadzi przez dodanie dwóch kont, a poradnik [Kilka kont Claude Code na jednym komputerze](/guides/multiple-claude-code-accounts) wyjaśnia to podejście z ccam i bez niego.

ccam jest nieoficjalnym projektem open source: nie jest powiązany z Anthropic ani popierany przez Anthropic. Czy wolno ci używać więcej niż jednego konta, zależy od warunków, które obowiązują każde z nich. Uwagi i tłumaczenia chętnie przyjmiemy na [GitHub](https://github.com/jhyunwoo/ccam).
