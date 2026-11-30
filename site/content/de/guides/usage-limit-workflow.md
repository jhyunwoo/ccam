---
title: "Was tun, wenn Claude Code sein Nutzungslimit erreicht"
description: "Auf den Reset warten oder dasselbe Gespräch sofort in einem anderen Claude Code-Konto fortsetzen. 5-Stunden- und Wochenlimit Schritt für Schritt erklärt."
updated: 2026-11-29
order: 2
translation: machine
sourceHash: "3c9d6f6f4f66"
---

Erreicht ein Konto sein Nutzungslimit (oft auch Rate Limit genannt), hast du zwei Möglichkeiten: warten, bis das Limit zurückgesetzt wird, oder dasselbe Gespräch sofort in einem anderen deiner Konten fortsetzen. Mit ccam braucht der zweite Weg nur einen Befehl: `ccam next --auto --continue`.

## Welche Limits hat Claude Code?

In den Tarifen Pro und Max hat Claude Code ein [5-Stunden-Sitzungslimit und ein Wochenlimit](https://support.claude.com/en/articles/11145838-using-claude-code-with-your-pro-or-max-plan). Beide Limits teilst du dir mit Claude im Web und in den Apps, und jede Nutzung zählt gleichzeitig für beide. Ist eines davon aufgebraucht, [zeigt Claude Code eine Meldung](https://code.claude.com/docs/en/errors#youve-hit-your-session-limit) wie „You've hit your session limit · resets 3:45pm“. Ein anderes Modell hilft nicht weiter, weil die Limits für alle Modelle gelten.

## Möglichkeit 1: auf den Reset warten

Hast du nur ein Konto, musst du warten. Aktuelle Versionen von Claude Code [warten in der offenen Sitzung](https://code.claude.com/docs/en/interactive-mode#wait-for-a-usage-limit-to-reset) und setzen die Aufgabe von selbst fort, sobald das Limit zurückgesetzt ist. `/usage` in Claude Code zeigt, wie viel du von den Limits deines Tarifs schon verbraucht hast.

## Möglichkeit 2: sofort mit einem anderen Konto weitermachen

Hast du ein zweites Konto, kannst du dasselbe Gespräch sofort fortsetzen. Dafür richtest du einmalig Folgendes ein:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work
ccam group set default --add history
ccam statusline install
```

Die Statuszeile zeigt dir jetzt beim Arbeiten das Konto und seine 5-Stunden-Nutzung, damit dich ein Limit nicht überrascht.

Ist das Limit erreicht, beende Claude Code (`/exit`) und führe dann Folgendes aus:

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

Öffne das Gespräch im Konto mit dem meisten Spielraum:

```sh
ccam next --auto --continue
```

Claude Code startet mit dem Konto `work` und dem neuesten Gespräch des aktuellen Ordners, samt allem, was bisher gesagt wurde. Weil die Konten den Verlauf teilen (`ccam group set default --add history` oben), arbeiten beide am selben Gespräch. Ohne geteilten Verlauf kopiert Claude Code das Gespräch nach `work`, und ccam sagt dir, wie viele Tokens die erste Antwort erneut lesen muss.

Ist das [ccam-Plugin](/docs/install#claude-code-plugin) in Claude Code installiert, zeigt es eine Benachrichtigung, sobald eine Sitzung an ihrem Limit anhält, und vermerkt das volle Fenster. So wählt `ccam next --auto` dieses Konto vor dem Reset nicht noch einmal. `/ccam:switch` (oder `/ccam:switch work`) merkt das Gespräch für `ccam next --continue` vor, damit genau dieses Gespräch weitergeht.

**Team- und Enterprise-Plätze.** Die automatische Kontoauswahl (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, `n` im Dashboard und, sobald du es einschaltest, [`auto_switch`](/features/auto-switch)) wechselt auch zwischen Plätzen derselben Claude Team- oder Enterprise-Organisation. Das kann gegen die Bedingungen von Anthropic verstoßen. Lies die [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) und kläre das mit deiner Organisation und mit Anthropic, bevor du dich darauf verlässt.

## Wechselt ccam das Konto automatisch?

Nur wenn du es einschaltest.

- Standardmäßig läuft ccam nicht, während du arbeitest: Es startet Claude Code und ersetzt sich dabei selbst durch diesen Prozess. Wann gewechselt wird, entscheidest also du. `ccam next --auto` wählt das Konto mit dem meisten Spielraum, innerhalb einer Team- oder Enterprise-Organisation oder unter den privaten Tarifen ([so wählt ccam](/docs/account-selection#choosing-by-usage)).
- Mit `relay = true` in `config.toml` läuft ccam stattdessen neben der Sitzung weiter. Dann setzt `/ccam:switch` das Gespräch von selbst fort und übernimmt dabei Optionen, Berechtigungsmodus, Effort-Stufe und Agent der Sitzung. Bevor ccam das Gespräch in ein Konto einer anderen Organisation verschiebt, fragt es dich.
- Mit `auto_switch = true` (Linux und macOS; experimentell) wechselt ccam auch selbst: Hält Claude Code die Sitzung an ihrem Limit an und hat ein anderes Konto derselben Art noch Spielraum, beendet ccam die Sitzung und setzt das Gespräch dort fort ([Bedingungen und Kosten](/features/auto-switch)).

Manche anderen Tools tauschen stattdessen die Anmeldung einer laufenden Sitzung aus. [ccam und andere Tools zum Kontowechsel](/compare/account-switchers) erklärt den Unterschied.

## Was du beachten solltest

- Führe `ccam next --continue` im selben Ordner aus, in dem du gearbeitet hast, denn Claude Code speichert Gespräche pro Projektordner.
- Lass nicht zwei Konten gleichzeitig am selben Gespräch arbeiten. ccam warnt dich, wenn du es versuchst.
- Ohne geteilten Verlauf kopiert Claude Code das Gespräch in das andere Konto, und die beiden Kopien gehen danach getrennte Wege. Die Checkpoints, aus denen `/rewind` Code wiederherstellt, bleiben beim ersten Konto.
- Die erste Nachricht im neuen Konto kann mehr von dessen Limit verbrauchen als sonst, weil dieses Konto das Gespräch noch nicht im Cache hat. Mit `ccam next --continue --brief` startet das neue Konto stattdessen mit einer kurzen Zusammenfassung.
- Ob du so zwischen Konten wechseln darfst, hängt von den Bedingungen ab, die für das jeweilige Konto gelten.

Alle Optionen findest du unter [Nutzung aller Konten](/features/usage) und [Am Limit weitermachen](/features/next).
