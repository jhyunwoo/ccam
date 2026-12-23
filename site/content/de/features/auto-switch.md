---
title: "Automatischer Kontowechsel"
description: "Mit auto_switch verschiebt ccam eine Claude Code-Sitzung am Nutzungslimit in ein anderes deiner Konten mit Spielraum und setzt das Gespräch dort fort."
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

Mit `auto_switch = true` (Linux und macOS) verschiebt ccam eine Sitzung von selbst in ein anderes Konto, wenn Claude Code sie an einem Nutzungslimit anhält. Das Gespräch geht dort weiter, ohne dass du einen Befehl eingeben musst. Die Funktion ist standardmäßig aus und experimentell, und wenn du sie einschaltest, kann das gegen die Bedingungen deines Tarifs verstoßen ([siehe unten](#anthropic-s-terms)). Ohne sie wechselst du selbst, mit `ccam next --continue` oder `/ccam:switch` ([Am Limit weitermachen](/features/next)).

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**Team- und Enterprise-Plätze.** Auf Team- und Enterprise-Plätzen verschiebt `auto_switch` deine Arbeit auf einen anderen Platz derselben Organisation, was gegen die Bedingungen von Anthropic verstoßen kann. Lies die [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) und kläre das mit deiner Organisation und mit Anthropic ab, bevor du dich darauf verlässt.

## Einschalten

1. Schalte das [ccam-Plugin](/docs/install#claude-code-plugin) in jedem Konto ein und verwende Claude Code 2.1.214 oder neuer. Ab dieser Version übergibt Claude Code dem Hook des Plugins seine Prozess-ID (`CLAUDE_PID`).
2. Öffne im [Dashboard](/features/dashboard) den Tab Settings, wähle `auto_switch`, drücke `Enter` und bestätige, oder trage die Einstellung selbst am Anfang von `config.toml` ein, vor dem ersten `[[group]]`, `[[profile]]` oder `[[folder]]`:

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. Starte neue Sitzungen über ccam: mit `ccam <name>`, einem Kurzbefehl oder über das Dashboard. `auto_switch` schaltet das [Relay](/features/next#relay) ein. ccam läuft also neben jeder interaktiven Sitzung weiter, statt sich durch Claude Code zu ersetzen. Das kostet einen wartenden ccam-Prozess pro Sitzung.
4. Führe `ccam doctor` aus. Solange `auto_switch` eingeschaltet ist, warnt der Befehl vor Konten ohne das ccam-Plugin und vor Claude Code-Versionen älter als 2.1.214. Für Plätze wiederholt er außerdem die Platzregel von Anthropic ([Prüfungen](/features/doctor)).

Unter Windows ignoriert ccam die Einstellung, und `ccam doctor` weist darauf hin. Dort verschieben `/ccam:switch` und `/exit` mit `relay = true` ein Gespräch weiterhin in ein anderes Konto.

## Was an einem Limit passiert

1. Claude Code bricht eine Antwort an einem Nutzungslimit ab. Der Hook des Plugins wählt ein anderes Konto mit Spielraum und beendet Claude Code.
2. ccam läuft neben der Sitzung weiter und zeigt in Terminals, die das unterstützen, eine Desktop-Benachrichtigung, etwa `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`
3. ccam gibt die erste Zeile des Beispiels oben aus und führt `ccam next --continue` für diese Sitzung mit dem gewählten Konto aus. Dieser Befehl gibt die anderen beiden Zeilen aus und startet Claude Code mit den Optionen, dem Berechtigungsmodus, der Effort-Stufe und dem Agenten der Sitzung, so wie es das Relay tut.
4. Die neue Sitzung beginnt mit einer festen Nachricht. Das ist die einzige Nachricht, die ein Wechsel in deinem Namen sendet (ein Wechsel nach `/ccam:switch` sendet nichts):

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

Hat ein Subagent das Limit erreicht, lautet die Nachricht stattdessen so, denn Subagenten, Workflows und Hintergrundbefehle endeten mit der alten Sitzung:

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

Erreicht auch das neue Konto sein Limit, passiert dort dasselbe. Die Limit-Einträge verhindern, dass die Kette vor dessen Reset zu einem früheren Konto zurückkehrt. Sind alle Konten voll, bleibt die Sitzung deshalb beim letzten.

Um einen begonnenen Wechsel abzubrechen, drücke Ctrl+C, während Claude Code sich beendet: ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## Wann ccam eine Sitzung verschiebt

ccam verschiebt eine Sitzung nur, wenn alle diese Bedingungen erfüllt sind:

1. ccam hat die Sitzung in einem Terminal gestartet, ohne [`--no-auto-switch`](#keep-one-session-on-its-account), und läuft neben ihr weiter. Das gilt für die interaktiven Sitzungen, die du startest, nachdem du `auto_switch` eingeschaltet hast. Eine Sitzung, die vorher oder unter einem älteren ccam gestartet wurde, bekommt eine Benachrichtigung, die mit ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` endet. Unbeaufsichtigte Sitzungen (`-p`-Durchläufe und Hintergrundsitzungen), `claude remote-control` und Claude Code, das ohne ccam gestartet wurde, verschiebt ccam nie.
2. Das Konto hat das ccam-Plugin eingeschaltet und verwendet Claude Code 2.1.214 oder neuer.
3. Claude Code hat die abgelehnte Anfrage mit dem Zeitpunkt des Resets in das Gespräch geschrieben, und zwar für das 5-Stunden-, Wochen-, Opus-, Sonnet- oder Fable-Limit dieses Kontos.
   - Hat ein Fable-Modell sein Wochenkontingent aufgebraucht, meldet Claude Code `You've hit your Fable limit` oder `You're out of usage credits`, und die abgelehnte Anfrage nennt die Fable-Woche. Das ist das Fable-Limit, und das nächste Konto braucht Spielraum in seiner eigenen Fable-Woche.
   - Ein Ausgabenlimit, aufgebrauchtes Nutzungsguthaben bei jeder anderen Anfrage, eine Sperre durch eine Organisation, eine Drosselung durch den Server und das Ratenlimit eines API-Schlüssels verschieben nie eine Sitzung.
   - Das Limit eines Subagenten oder Workflow-Agenten zählt, auch wenn das Hauptgespräch nur auf ihn wartet. Ist es ein wöchentliches Opus-, Sonnet- oder Fable-Limit, verschiebt ccam die Sitzung nur, wenn das Gespräch selbst mit diesem Modell läuft.
4. ccam kennt den Tarif des Kontos, aus seiner `.claude.json` oder aus dem, was `ccam login` festgehalten hat. Sonst endet die Benachrichtigung mit `ccam does not know personal's plan, so auto_switch leaves this session.`
5. Die Sitzung ist nicht mit Remote Control verbunden. Mit einem anderen Konto würde sie sich nicht wieder mit der App verbinden, von der aus du sie steuerst. Sie bleibt deshalb, wo sie ist, und die Benachrichtigung weist darauf hin.
6. Das Limit wird erst in mehr als 15 Minuten zurückgesetzt. Bei einer kürzeren Wartezeit überlässt ccam die Sitzung Claude Code: `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. Du hast seit dem Limit keinen Prompt eingegeben.
8. Ein anderes Konto hat Spielraum ([siehe unten](#which-account-it-moves-to)).

## Zu welchem Konto ccam wechselt

ccam wählt wie [`ccam next --auto`](/docs/account-selection#choosing-by-usage), mit `auto_max_usage`, `auto_strategy` und dem Modell des Gesprächs, und zwar unter Konten derselben Art wie das, das du verlässt: einem anderen Platz derselben Team- oder Enterprise-Organisation oder einem anderen privaten Tarif (Pro oder Max). `cross_org` und `--cross-org` gelten hier nicht. Außerdem braucht das Konto eine Anmeldung, die Claude Code erneuern kann, und einen Tarif, den ccam kennt. Sein Nutzungsguthaben muss ausgeschaltet sein, und es muss diesem Ordner in Claude Code schon vertraut haben. Läuft das Gespräch mit einem Agenten, muss das Konto auch diesen Agenten teilen. [Wie ccam ein Konto wählt](/docs/account-selection#when-auto-switch-chooses) listet alle Bedingungen auf.

Ein Fenster mit einem [Limit-Eintrag](/features/usage#the-limit-record) zählt als voll, und ein Konto, zu dem eine andere Sitzung in den letzten 2 Minuten gewechselt ist, kommt nach den anderen an die Reihe.

## Wenn nichts verschoben wird

Hat kein anderes Konto Spielraum, verschiebt ccam nichts: Claude Code behandelt das Limit wie gewohnt, wartet in der Sitzung oder bietet seine Optionen an. Die Benachrichtigung nennt das Konto, das als Erstes wieder frei wird, zum Beispiel `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` Bei Plätzen heißt es `None of your other accounts in Acme has room now`.

Scheitert jedes Konto mit Spielraum an einer der zuletzt genannten Bedingungen, nennt die Benachrichtigung das Konto und den Grund:

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

Dass ein Gespräch mit einem Agenten läuft, erfährt der Hook aus der Einstellung `agent` oder aus der Zeile mit dem Namen des Agenten, die Claude Code von Zeit zu Zeit und beim Ende der Sitzung in das Gespräch schreibt. Nennt ihn bisher nur das `--agent` der Sitzung und teilt das gewählte Konto die Agenten nicht, startet `ccam next --continue` nichts und behält die Notiz. Eine zweite Desktop-Benachrichtigung meldet dann ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` Die Fehlermeldung auf der Standardfehlerausgabe ergänzt: ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``.

## Eine Sitzung in ihrem Konto halten

Ein Wechsel startet Claude Code neu, und die Agenten und Workflows, die in diesem Moment laufen, brechen ab. Für Arbeit, die in einer Sitzung und in einem Konto bleiben muss, etwa einen langen Sicherheitsscan, starte die Sitzung mit `--no-auto-switch`:

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

Die Option steht vor dem Kontonamen, ein Kurzbefehl wie `ccwork` kann sie also nicht annehmen; verwende stattdessen `ccam --no-auto-switch work`. Sie gilt nur für diese Sitzung: Für die anderen bleibt `auto_switch` an. Einer Sitzung, die schon läuft, kannst du sie nicht hinzufügen: Gib `/exit` ein und setze das Gespräch dann mit dem zweiten Befehl fort.

An einem Nutzungslimit bleibt die Sitzung, wo sie ist, und die Benachrichtigung sagt das: `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` Claude Code behandelt das Limit dann selbst; ab Version 2.1.234 wartet es in der Sitzung und macht nach dem Reset eines 5-Stunden-Limits weiter, es sei denn, die Sitzung ist mit Remote Control verbunden: Dann sende nach dem Reset einen Prompt. ccam vermerkt das Limit wie gewohnt, sodass die automatische Auswahl das Konto bis dahin überspringt.

Du kannst das Gespräch weiterhin selbst mit `/ccam:switch` oder `ccam next --continue` verschieben. Nach `/ccam:switch` startet das Relay die Sitzung im neuen Konto ebenfalls mit `--no-auto-switch`; `ccam next --continue` startet sie ohne. `--no-auto-switch` und `--fallback` funktionieren nicht zusammen.

## Was ein Wechsel kostet

- Claude Code startet neu, was ein paar Sekunden dauert.
- Die Hintergrund-Shells, Entwicklungsserver und Agenten, die Claude gestartet hat, enden mit der alten Sitzung.
- Das neue Konto liest mit seiner ersten Antwort das ganze Gespräch noch einmal, wie bei [`ccam next --continue`](/features/next#continue), und ccam sagt dir, wie groß es ist. Ein Wechsel verwendet nie [`--brief`](/features/next#brief).

## Was die Funktion nie tut

`auto_switch` wechselt nie, bevor Claude Code ein Limit meldet, beobachtet deine Nutzung nie im Hintergrund und kopiert, erneuert oder übergibt nie eine Anmeldung.

## Die Bedingungen von Anthropic

Auf Team- und Enterprise-Plätzen verschiebt `auto_switch` deine Arbeit auf einen anderen Platz derselben Organisation. Im Hilfe-Center von Anthropic ([Team-Tarife](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); ebenso für [Enterprise-Tarife](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)) heißt es: „Each seat on a Team plan is assigned to one named individual, and only that person may use it“ (jeder Platz in einem Team-Tarif ist einer namentlich benannten Person zugewiesen, und nur diese Person darf ihn nutzen) und „Users can't route their work through another user's account to use that user's remaining usage“ (niemand darf seine Arbeit über das Konto einer anderen Person laufen lassen, um deren verbleibende Nutzung zu verbrauchen).

Für private Tarife (Pro, Max) sagen die Bedingungen von Anthropic nicht, ob deine eigenen Konten an einem Limit automatisch füreinander einspringen dürfen. Die [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) verbieten den Zugriff auf die Dienste „through automated or non-human means, whether through a bot, script, or otherwise“ (über automatisierte oder nicht menschliche Mittel, ob durch einen Bot, ein Skript oder auf andere Weise), sofern Anthropic ihn nicht ausdrücklich erlaubt. Ein Wechsel sendet aber in deinem Namen eine der festen Nachrichten von oben. Die [Usage Policy](https://www.anthropic.com/legal/aup), die seit dem 12. November 2026 gilt, zählt „Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products“ (Funktionen, Beschränkungen oder Schutzmechanismen in unseren Produkten absichtlich umgehen oder stören) zu den Dingen, die sie verbietet.

ccam behauptet nicht, dass `auto_switch` diese Bedingungen einhält. Ob du die Funktion einschaltest, entscheidest du, und das Risiko trägst du ebenfalls: Anthropic kann ein Konto oder den Zugang einer Team- oder Enterprise-Organisation sperren, wenn es die Bedingungen für verletzt hält.

## Siehe auch

- [Am Limit weitermachen](/features/next)
- [Wie ccam ein Konto wählt](/docs/account-selection)
- [Nutzung aller Konten](/features/usage)
- [Prüfen und reparieren](/features/doctor)
