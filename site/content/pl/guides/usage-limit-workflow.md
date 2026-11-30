---
title: "Co zrobić, gdy Claude Code osiągnie limit użycia"
description: "Poczekaj na reset albo od razu kontynuuj tę samą rozmowę na innym koncie Claude Code. Jak działają 5-godzinny i tygodniowy limit, krok po kroku."
updated: 2026-11-29
order: 2
translation: machine
sourceHash: "3c9d6f6f4f66"
---

Gdy konto osiągnie limit użycia (często nazywany rate limitem), masz dwa wyjścia: poczekać, aż limit się zresetuje, albo od razu kontynuować tę samą rozmowę na innym swoim koncie. Z ccam to drugie wymaga jednego polecenia: `ccam next --auto --continue`.

## Jakie limity ma Claude Code?

W planach Pro i Max Claude Code ma [5-godzinny limit sesji i tygodniowy limit](https://support.claude.com/en/articles/11145838-using-claude-code-with-your-pro-or-max-plan). Oba są wspólne z Claude w przeglądarce i w aplikacjach, a użycie liczy się do obu naraz. Gdy jeden się wyczerpie, Claude Code [wyświetla komunikat](https://code.claude.com/docs/en/errors#youve-hit-your-session-limit) w rodzaju „You've hit your session limit · resets 3:45pm”. Zmiana modelu nic nie da, bo limity obejmują wszystkie modele.

## Sposób 1: poczekaj na reset

Jeśli masz jedno konto, poczekaj. Nowsze wersje Claude Code [czekają w otwartej sesji](https://code.claude.com/docs/en/interactive-mode#wait-for-a-usage-limit-to-reset) i same wznawiają zadanie, gdy limit się zresetuje. `/usage` w Claude Code pokazuje, jaka część limitów twojego planu jest już wykorzystana.

## Sposób 2: kontynuuj od razu na innym koncie

Jeśli masz drugie konto, możesz od razu kontynuować tę samą rozmowę. Wystarczy raz to skonfigurować:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work
ccam group set default --add history
ccam statusline install
```

Podczas pracy pasek stanu pokazuje teraz konto i jego 5-godzinne użycie, więc limit cię nie zaskoczy.

Po osiągnięciu limitu wyjdź z Claude Code (`/exit`) i uruchom:

```sh
ccam usage
```

```console
 1 personal  just now
   5-hour   ████████████████████ 100%  resets in 22m
   Weekly   ██████████████░░░░░░  68%  resets in 1d 9h
 2 work      just now
   5-hour   ██░░░░░░░░░░░░░░░░░░   8%  resets in 4h 12m
   Weekly   ████░░░░░░░░░░░░░░░░  19%  resets in 5d 2h
→ Most headroom: work   (open it with ccam next --auto)
```

Otwórz rozmowę na koncie z największym zapasem:

```sh
ccam next --auto --continue
```

Claude Code uruchamia się jako `work` z najnowszą rozmową z bieżącego folderu, razem ze wszystkim, co w niej dotąd padło. Dzięki współdzielonej historii (`ccam group set default --add history` powyżej) oba konta pracują nad tą samą rozmową; bez niej Claude Code kopiuje rozmowę do `work`, a ccam podaje, ile tokenów pierwsza odpowiedź musi przeczytać ponownie.

Z [pluginem ccam](/docs/install#claude-code-plugin) w Claude Code, gdy sesja zatrzyma się na limicie, pojawia się powiadomienie, a plugin zapisuje, które okno jest pełne, więc `ccam next --auto` nie wybierze tego konta ponownie przed resetem. `/ccam:switch` (albo `/ccam:switch work`) zostawia notatkę o rozmowie dla `ccam next --continue`, więc to polecenie kontynuuje właśnie tę rozmowę.

**Miejsca w planach Team i Enterprise.** Automatyczny wybór konta (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, klawisz `n` w panelu oraz, jeśli go włączysz, [`auto_switch`](/features/auto-switch)) przełącza też między miejscami w tej samej organizacji Claude Team lub Enterprise, co może naruszać warunki Anthropic. Zanim zaczniesz na nim polegać, przeczytaj [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) i skonsultuj to ze swoją organizacją i z Anthropic.

## Czy ccam przełącza konta automatycznie?

Tylko jeśli to włączysz.

- Domyślnie ccam nie działa w trakcie pracy: uruchamia Claude Code i zastępuje się jego procesem, więc to ty decydujesz, kiedy przełączyć konto. `ccam next --auto` wybiera konto z największym zapasem w obrębie jednej organizacji Team lub Enterprise albo spośród planów prywatnych ([jak ccam wybiera](/docs/account-selection#choosing-by-usage)).
- Przy `relay = true` w `config.toml` ccam zamiast tego działa obok sesji, więc `/ccam:switch` sam kontynuuje rozmowę i zachowuje opcje sesji, tryb uprawnień, poziom wysiłku i agenta; zanim przeniesie rozmowę na konto innej organizacji, ccam pyta cię o zgodę.
- Przy `auto_switch = true` (Linux i macOS; funkcja eksperymentalna) ccam także sam wykonuje przełączenie: gdy Claude Code zatrzyma sesję na limicie, a inne konto tego samego rodzaju ma zapas, ccam kończy sesję i kontynuuje rozmowę na tamtym koncie ([warunki i koszty](/features/auto-switch)).

Niektóre inne narzędzia zamiast tego podmieniają login działającej sesji; różnicę wyjaśnia strona [ccam i inne narzędzia do przełączania kont](/compare/account-switchers).

## O czym pamiętać

- Uruchamiaj `ccam next --continue` w tym samym folderze, w którym trwała praca; rozmowy są zapisywane osobno dla każdego folderu projektu.
- Nie prowadź jednej rozmowy na dwóch kontach jednocześnie. ccam ostrzeże cię, jeśli spróbujesz.
- Bez współdzielonej historii Claude Code kopiuje rozmowę na drugie konto i od tej chwili obie kopie toczą się osobno; punkty kontrolne, z których `/rewind` przywraca kod, zostają na pierwszym koncie.
- Pierwsza wiadomość na nowym koncie może zużyć więcej limitu niż zwykle, bo to konto nie ma jeszcze rozmowy w pamięci podręcznej. `ccam next --continue --brief` zaczyna zamiast tego od krótkiego podsumowania.
- Czy wolno ci tak przełączać się między kontami, zależy od warunków, które obowiązują każde konto.

Wszystkie opcje opisują strony [Użycie wszystkich kont](/features/usage) i [Kontynuacja po osiągnięciu limitu](/features/next).
