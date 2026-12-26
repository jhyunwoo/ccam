---
title: "Ein Konto für Skripte wählen"
description: "ccam pick nennt Skripten das Konto mit dem meisten Spielraum, verteilt gleichzeitige Worker auf mehrere Konten und endet mit 75, wenn keines Spielraum hat."
updated: 2026-12-26
order: 13
translation: machine
sourceHash: "7a4df80bbca1"
---

`ccam pick` gibt den Namen des angemeldeten Kontos mit dem meisten Spielraum aus, damit ein Skript Claude Code damit starten kann. Gleichzeitig gestartete Worker bekommen jeweils ein anderes Konto, solange genug Konten Spielraum haben. So verteilt sich ein Stapel von `claude -p`-Jobs auf deine Konten, statt ein einzelnes aufzubrauchen.

## Verwendung

### Einen Job mit dem gewählten Konto starten

```sh
ccam "$(ccam pick)" -p "fix the failing tests"
```

`ccam pick` gibt nur den Namen des Kontos aus, daher startet `ccam "$(ccam pick)"` Claude Code mit diesem Konto. Exit-Codes: `0` mit einem Namen auf der Standardausgabe, `75` (`EX_TEMPFAIL`), wenn kein Konto Spielraum hat oder keines angemeldet ist, und `1` bei anderen Fehlern wie einer ungültigen Option. Prüfe in einem Skript auf `75`, oder lass den Job mit `--wait` warten (siehe unten).

**Team- und Enterprise-Plätze.** Die automatische Kontoauswahl (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, `n` im Dashboard und, sobald du es einschaltest, [`auto_switch`](/features/auto-switch)) wechselt auch zwischen Plätzen derselben Claude Team- oder Enterprise-Organisation, was gegen die Bedingungen von Anthropic verstoßen kann. Lies die [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) und kläre das mit deiner Organisation und mit Anthropic, bevor du dich darauf verlässt.

### Parallele Jobs verteilen

```sh
for task in parse lint docs; do
  ccam "$(ccam pick)" -p "do the $task task" > "$task.json" &
done; wait
```

Jedes `ccam pick` merkt sich seine Wahl 2 Minuten lang, und die nächste Wahl lässt dieses Konto aus, solange andere Spielraum haben. Die drei Jobs oben starten daher mit drei verschiedenen Konten, wenn drei Konten Spielraum haben ([So funktioniert es](#how-it-works)).

### Sehen, warum ein Konto gewählt wurde

```sh
ccam pick --json
```

`--json` gibt das Konto aus, seine 5-Stunden- und Wochennutzung, die Herkunft der Zahlen und den Grund für die Wahl:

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

### Ändern, wie gewählt wird

```sh
ccam pick --model opus
ccam pick --max-usage 80 --strategy expiring
ccam pick --strategy balance
ccam pick --cross-org
```

- `--model <model>`: zählt auch das Wochenfenster dieses Modells mit, etwa `opus`, damit ein Konto, das sein Opus-Kontingent aufgebraucht hat, nicht für einen Opus-Job gewählt wird.
- `--max-usage <1-100>`: Konten unter dieser Nutzung kommen zuerst. Ohne die Option gilt `auto_max_usage`, sonst 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom` nimmt unter den Konten, deren 5-Stunden-Nutzung höchstens 3 Punkte über der niedrigsten liegt, das mit der geringsten Wochennutzung, `expiring` das mit dem frühesten 5-Stunden-Reset, `expiring-weekly` das mit dem frühesten Wochen-Reset und `balance` das mit dem meisten verbleibenden Wochenkontingent pro Tag, wobei Konten mit weniger laufenden Sitzungen zuerst kommen. Ohne die Option gilt `auto_strategy`, sonst `headroom`.
- `--cross-org`: wählt auch Konten anderer Organisationen. Ohne die Option entscheidet `cross_org`, und das ist aus, solange du es nicht setzt.

`ccam --dry-run pick` wählt genauso, vermerkt die Wahl aber nicht. Die nächste Wahl kann also auf dasselbe Konto fallen.

### Wenn kein Konto Spielraum hat

```sh
ccam pick --wait=2h
ccam --fallback "$(ccam pick)" -p "…"
```

`--wait` wartet, bis das erste Konto zurückgesetzt wird, statt sich mit Code 75 zu beenden, höchstens 5 Stunden oder so lange, wie du angibst. Der Wert steht nach `=`: `--wait 30m` lehnt ccam mit dem Hinweis `--wait takes its value after '=': --wait=30m` ab.

Erreicht das Konto während des Jobs sein Limit, führt `--fallback` vor dem Kontonamen den Job mit einem anderen Konto erneut aus ([Am Limit erneut ausführen](/features/next#run-again-at-the-limit)).

## So funktioniert es

1. ccam listet die angemeldeten Konten in der Organisation des Kontos auf, das dieser Ordner starten würde (siehe [Organisationen](/docs/account-selection#staying-in-one-organization)). API-Schlüssel-Konten und Console-Anmeldungen haben keine Limits und fallen weg, ebenso ein Ordner, der beim selben Claude-Konto angemeldet ist wie dieses Konto.
2. Es nimmt eine Sperre (`~/.local/state/ccam/picks.lock`), damit gleichzeitige Aufrufe nacheinander wählen.
3. Es fragt die Nutzung aller Konten gleichzeitig ab, genau wie `ccam usage`, mit dem 60-Sekunden-Cache. Ein Fenster, das Claude Code als voll gemeldet hat, zählt bis zu seinem Reset als 100 % ([der Limit-Eintrag](/features/usage#the-limit-record)). Ein Konto, das gerade sein Limit erreicht hat, fällt also heraus, auch wenn seine gespeicherten Zahlen noch Spielraum zeigen.
4. ccam lässt zunächst Konten aus, die in den letzten 2 Minuten gewählt wurden, ob von `ccam pick`, von `ccam agent` oder von [`auto_switch`](/features/auto-switch), das eine Sitzung dorthin verschoben hat (`~/.local/state/ccam/picks/<name>`; eine Wahl mit einem Zeitstempel in der Zukunft zählt nicht). Unter den übrigen wählen die [Auswahlregeln](/docs/account-selection#choosing-by-usage) von `ccam next --auto`: zuerst Konten unter `auto_max_usage`, nach der Strategie, nie ein Konto bei 100 %. Überspringt ccam dadurch das Konto, das die Regeln sonst wählen würden, steht das in `reason` der Ausgabe von `--json`: `30% of its 5 hours used; work was picked a moment ago`.
5. Wurden alle Konten mit Spielraum kürzlich gewählt, gehen weitere Worker dorthin, wo für jeden am meisten Spielraum bleibt: ccam teilt den Spielraum eines Kontos (bis `auto_max_usage`) durch die Zahl der Worker, die in den letzten 2 Minuten dorthin geschickt wurden, den neuen mitgezählt. Bei 80, 80 und 40 Prozentpunkten Spielraum verteilen sich zehn Worker im Verhältnis 4, 4 und 2.
6. ccam vermerkt die Wahl, gibt die Sperre frei und gibt dann den Namen aus.

Das 2-Minuten-Fenster ist wichtig, weil die Nutzung eines neuen Jobs eine Weile braucht, bis sie in den Zahlen auftaucht: Ohne dieses Fenster sähen fünf gleichzeitig gestartete Worker alle dasselbe Konto als das mit dem meisten Spielraum.

## Sicherheit und Sonderfälle

- `ccam pick` liest nur die Nutzung und schreibt den Zeitpunkt der Wahl. Tokens liest es nur so weit wie `ccam usage`, und es erneuert sie nie.
- Eine Wahl reserviert das Konto nicht. Nach 2 Minuten können zwei Skripte trotzdem mit demselben Konto starten. Mit `--fallback` geht es weiter, wenn dieses Konto sein Limit erreicht.
- Ein Aufruf, der mit `--wait` wartet, hält keine Sperre. Andere Aufrufe können in der Zwischenzeit wählen.
- `ccam pick` gibt nicht einfach das Konto zurück, das mit [`ccam folder`](/features/folder) für den Ordner festgelegt ist: Es wählt nach Nutzung und nutzt das Konto des Ordners nur, um zu wissen, in welcher Organisation es bleiben soll.

## Siehe auch

- [Wie ccam ein Konto wählt](/docs/account-selection)
- [Am Limit erneut ausführen](/features/next#run-again-at-the-limit)
- [Subagenten mit anderen Konten](/features/agent)
- [Nutzung aller Konten](/features/usage)
- [API-Schlüssel-Konten](/features/api)
