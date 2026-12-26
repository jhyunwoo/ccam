---
title: "Wybór konta dla skryptów"
description: "ccam pick wypisuje dla skryptu konto z największym zapasem, daje workerom uruchomionym razem różne konta i zwraca kod 75, gdy żadne nie ma zapasu."
updated: 2026-12-26
order: 13
translation: machine
sourceHash: "7a4df80bbca1"
---

`ccam pick` wypisuje nazwę zalogowanego konta z największym zapasem, żeby skrypt mógł uruchomić na nim Claude Code. Workery uruchomione jednocześnie dostają różne konta, dopóki wystarczająco wiele kont ma zapas, więc seria zadań `claude -p` rozkłada się na wszystkie konta, zamiast wyczerpywać jedno.

## Użycie

### Uruchamianie zadania na wybranym koncie

```sh
ccam "$(ccam pick)" -p "fix the failing tests"
```

`ccam pick` wypisuje tylko nazwę konta, więc `ccam "$(ccam pick)"` uruchamia Claude Code jako to konto. Kody wyjścia: `0` i nazwa na standardowym wyjściu, `75` (`EX_TEMPFAIL`), gdy żadne konto nie ma zapasu albo żadne nie jest zalogowane, oraz `1` przy innych błędach, na przykład przy nieprawidłowej opcji. W skrypcie sprawdzaj kod `75` albo każ zadaniu poczekać, dodając `--wait` (niżej).

**Miejsca w planach Team i Enterprise.** Automatyczny wybór konta (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, klawisz `n` w panelu oraz, jeśli go włączysz, [`auto_switch`](/features/auto-switch)) przełącza też między miejscami w tej samej organizacji Claude Team lub Enterprise, co może naruszać warunki Anthropic. Zanim zaczniesz na nim polegać, przeczytaj [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) i skonsultuj to ze swoją organizacją i z Anthropic.

### Rozkładanie równoległych zadań

```sh
for task in parse lint docs; do
  ccam "$(ccam pick)" -p "do the $task task" > "$task.json" &
done; wait
```

Każde `ccam pick` pamięta swój wybór przez 2 minuty, a kolejny wybór pomija to konto, dopóki inne mają zapas. Dlatego trzy zadania z przykładu startują na trzech różnych kontach, jeśli trzy konta mają zapas ([Jak to działa](#how-it-works)).

### Sprawdzanie, dlaczego wybrano konto

```sh
ccam pick --json
```

`--json` wypisuje konto, jego użycie 5-godzinne i tygodniowe, źródło liczb oraz powód wyboru:

```console
$ ccam pick --json
{
  "name": "work",
  "slot": 2,
  "email": "dev@company.com",
  "five_hour": { "percent": 12, "resets_at": "2026-10-20T15:10:00Z", "known": true },
  "weekly": { "percent": 41, "resets_at": "2026-10-24T09:00:00Z", "known": true },
  "source": "live",
  "reason": "12% of its 5 hours used, the least"
}
```

### Zmiana sposobu wyboru

```sh
ccam pick --model opus
ccam pick --max-usage 80 --strategy expiring
ccam pick --strategy balance
ccam pick --cross-org
```

- `--model <model>`: uwzględnia też tygodniowe okno tego modelu, na przykład `opus`, żeby do zadania na Opus nie trafiło konto, które wyczerpało już przydział na Opus.
- `--max-usage <1-100>`: pierwszeństwo mają konta z użyciem poniżej tej wartości. Bez tej opcji obowiązuje `auto_max_usage`, a jeśli go nie ustawiono, 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom` bierze konto z najmniejszym użyciem tygodniowym spośród kont, których użycie 5-godzinne jest najwyżej 3 punkty procentowe powyżej najniższego; `expiring` bierze konto z najbliższym resetem okna 5-godzinnego, `expiring-weekly` konto z najbliższym resetem okna tygodniowego, a `balance` konto, któremu zostało najwięcej tygodniowego limitu na każdy dzień, przy czym pierwszeństwo mają konta z mniejszą liczbą uruchomionych sesji. Bez tej opcji obowiązuje `auto_strategy`, a jeśli go nie ustawiono, `headroom`.
- `--cross-org`: wybiera też konta innych organizacji. Bez tej opcji decyduje `cross_org`, które jest wyłączone, dopóki go nie włączysz.

`ccam --dry-run pick` wybiera tak samo, ale nie zapisuje wyboru, więc następny wybór może wskazać to samo konto.

### Gdy żadne konto nie ma zapasu

```sh
ccam pick --wait=2h
ccam --fallback "$(ccam pick)" -p "…"
```

Z `--wait` ccam nie kończy działania z kodem 75, tylko czeka na reset pierwszego konta: najwyżej 5 godzin albo tyle, ile podasz. Wartość podaje się po `=`, więc `--wait 30m` ccam odrzuca z podpowiedzią `--wait takes its value after '=': --wait=30m`.

Jeśli konto osiągnie limit w trakcie zadania, `--fallback` przed nazwą konta uruchomi zadanie ponownie jako inne konto ([Ponowne uruchomienie po osiągnięciu limitu](/features/next#run-again-at-the-limit)).

## Jak to działa

1. ccam zbiera zalogowane konta z organizacji konta, które uruchomiłoby się w tym folderze (zobacz [organizacje](/docs/account-selection#staying-in-one-organization)). Konta z kluczem API i loginy Console nie mają limitów, więc ccam je pomija, podobnie jak folder zalogowany na to samo konto Claude co tamto konto.
2. Zakłada blokadę (`~/.local/state/ccam/picks.lock`), więc wybory uruchomione jednocześnie odbywają się jeden po drugim.
3. Sprawdza naraz użycie wszystkich kont, tak samo jak `ccam usage`, z 60-sekundową pamięcią podręczną. Okno, które Claude Code zgłosił jako pełne, liczy się jako 100% aż do resetu ([zapis limitu](/features/usage#the-limit-record)), więc konto, które właśnie osiągnęło limit, odpada, nawet jeśli zapisane liczby nadal pokazują zapas.
4. ccam najpierw odkłada na bok konta wybrane w ciągu ostatnich 2 minut przez `ccam pick`, przez `ccam agent` albo przez [`auto_switch`](/features/auto-switch), który przeniósł tam sesję (`~/.local/state/ccam/picks/<name>`; wybór z datą z przyszłości się nie liczy). Spośród pozostałych kont wybierają [zasady wyboru](/docs/account-selection#choosing-by-usage) z `ccam next --auto`: najpierw konta poniżej `auto_max_usage`, według strategii, i nigdy konto na poziomie 100%. Jeśli przez to ccam pominie konto, które zasady wybrałyby bez tego kroku, informuje o tym pole `reason` w `--json`: `30% of its 5 hours used; work was picked a moment ago`.
5. Jeśli wszystkie konta z zapasem wybrano niedawno, kolejne workery trafiają tam, gdzie na każdego zostaje najwięcej zapasu: ccam dzieli zapas konta (do `auto_max_usage`) przez liczbę workerów wysłanych na nie w ciągu ostatnich 2 minut, wliczając nowego. Przy zapasie 80, 80 i 40 punktów procentowych dziesięć workerów dzieli się na 4, 4 i 2.
6. ccam zapisuje wybór, zwalnia blokadę i dopiero wtedy wypisuje nazwę.

Okno 2 minut ma znaczenie, bo użycie nowego zadania pojawia się w liczbach z opóźnieniem. Bez niego pięć workerów uruchomionych razem widziałoby to samo konto jako konto z największym zapasem.

## Bezpieczeństwo i przypadki brzegowe

- `ccam pick` tylko odczytuje użycie i zapisuje czas wyboru. Nigdy nie odnawia tokenów ani nie odczytuje ich w większym zakresie niż `ccam usage`.
- Wybór nie rezerwuje konta. Po 2 minutach dwa skrypty nadal mogą wystartować na tym samym koncie; dzięki `--fallback` zadanie przetrwa, gdy to konto osiągnie limit.
- Podczas czekania z `--wait` ccam nie trzyma blokady, więc inne wybory odbywają się w tym czasie normalnie.
- `ccam pick` nie zwraca po prostu konta przypisanego do folderu przez [`ccam folder`](/features/folder): wybiera według użycia, a z konta folderu korzysta tylko po to, żeby ustalić, w której organizacji pozostać.

## Powiązane

- [Jak ccam wybiera konto](/docs/account-selection)
- [Ponowne uruchomienie po osiągnięciu limitu](/features/next#run-again-at-the-limit)
- [Subagenci na innych kontach](/features/agent)
- [Użycie wszystkich kont](/features/usage)
- [Konta z kluczem API](/features/api)
