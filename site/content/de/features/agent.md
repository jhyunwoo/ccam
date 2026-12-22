---
title: "Subagenten mit anderen Konten"
description: "ccam agent gibt einen Teil einer Claude Code-Aufgabe an ein anderes Konto ab und liefert Claudes Antwort. So teilen sich mehrere Konten eine lange Aufgabe."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "9e994d2f3275"
---

Die eingebauten Subagenten von Claude Code laufen mit dem Konto der Sitzung, die sie startet, und verbrauchen deshalb dessen Nutzung. `ccam agent "<task>"` dagegen führt eine Aufgabe mit `claude -p` im selben Ordner aus, aber mit einem anderen deiner Konten. Danach gibt der Befehl Claudes letzte Antwort aus. Ruft eine Claude Code-Sitzung den Befehl auf, arbeitet er wie ein Subagent, der die Nutzung eines anderen Kontos verbraucht. So kann eine lange Aufgabe auch dann weitergehen, wenn das Konto der Sitzung selbst schon am Limit wäre. In [herdr oder der Herdr-App](/guides/herdr) kann er stattdessen in einem eigenen Pane oder Terminal laufen, wo du ihm zusiehst und seine Berechtigungsabfragen beantwortest ([In herdr](#in-herdr)).

## Verwendung

Claude Code ruft den Befehl über sein Bash-Werkzeug auf. Ist das [ccam-Plugin](/docs/install#claude-code-plugin) installiert, genügt eine Bitte in normalen Worten, etwa „nutze meine anderen Konten für Teile dieser Aufgabe“. Du kannst das auch in deine CLAUDE.md schreiben. Der Skill des Plugins weist Claude Code an, jeden Agenten im Hintergrund zu starten, jede Aufgabe in sich geschlossen zu formulieren und Agenten, die Dateien bearbeiten, einen eigenen Teil oder einen eigenen git-Worktree zu geben.

### Einem Agenten eine Aufgabe geben

```sh
ccam agent "find why TestParse fails and fix it; reply with what you changed"
ccam agent --json < task.md
```

`ccam agent "<task>"` lässt ein anderes Konto die Aufgabe mit `claude -p` in diesem Ordner ausführen und wartet, bis sie fertig ist. Alle Wörter nach den Optionen setzt ccam zu einer Aufgabe zusammen. Gibt es keine, liest ccam die Aufgabe aus der Standardeingabe, wie in der zweiten Zeile. Claudes letzte Antwort geht auf die Standardausgabe. Die Zeilen, die mit `ccam:` beginnen, gehen auf die Standardfehlerausgabe und nennen das Konto und die Sitzung:

```console
$ ccam agent "summarize what internal/usage does"
ccam: agent runs as work (12% of its 5 hours used); session 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
internal/usage looks up the 5-hour and weekly usage of every account …
ccam: agent finished as work; follow up with: ccam agent --resume 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

Mit `--json` gibt der Befehl stattdessen `{account, session_id, result, is_error, accounts}` aus. Dabei listet `accounts` jedes Konto auf, mit dem die Aufgabe gelaufen ist.

Exit-Codes: der eigene Exit-Code von claude (`0`, wenn der Agent fertig geworden ist), `75` (`EX_TEMPFAIL`), wenn kein Konto außer dem aufrufenden Spielraum hat (mit `--pane`, wenn überhaupt kein Konto welchen hat), und `1` bei anderen Fehlern, etwa wenn ein Agent einen weiteren Agenten starten will.

**Team- und Enterprise-Plätze.** `ccam agent` wählt das Konto selbst. Innerhalb einer Claude Team- oder Enterprise-Organisation führt der Befehl die Aufgabe auf einem anderen Platz aus, was gegen die Bedingungen von Anthropic verstoßen kann. Lies die [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) und kläre das mit deiner Organisation und mit Anthropic ab, bevor du dich darauf verlässt.

### Das Modell wählen

```sh
ccam agent --model opus -- "-v breaks the parser: find out why"
```

`--model` legt das Modell fest, mit dem der Agent arbeitet. Bei der Wahl des Kontos zählt dann auch das Wochenfenster dieses Modells. Ohne die Option verwendet der Agent das Standardmodell des Kontos. Beginnt die Aufgabe mit `-`, schreib sie hinter `--`, damit ccam sie nicht für eine Option hält.

### Eine Folgeaufgabe geben

```sh
ccam agent --resume 7f3c9a2e-… "now add a test for it"
```

`--resume <id>` setzt das Gespräch eines früheren Agenten mit einer Folgeaufgabe fort. Die ID ist die Sitzung, die der Agent in seiner ersten und letzten `ccam:`-Zeile nennt. ccam führt die Folgeaufgabe in dem Ordner aus, in dem der Agent lief. Dafür nimmt ccam wieder das Konto des Agenten, solange dieses noch Spielraum hat, sonst ein anderes ([So funktioniert es](#how-it-works), Schritt 5).

### Die Kontowahl beeinflussen

```sh
ccam agent --strategy expiring "…"
ccam agent --wait=1h "…"
```

`ccam agent` wählt das Konto so wie [`ccam pick`](/features/pick) und versteht dieselben Optionen:

- `--max-usage <1-100>`: Konten unter dieser Nutzung kommen zuerst. Ohne die Option gilt `auto_max_usage`, sonst 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: die [Auswahlregel](/docs/account-selection#choosing-by-usage). Ohne die Option gilt `auto_strategy`, sonst `headroom`.
- `--cross-org`: Der Agent darf auch mit Konten anderer Organisationen laufen. Ohne die Option entscheidet `cross_org`, und das ist aus, solange du es nicht setzt.
- `--wait[=<duration>]`: Hat kein Konto Spielraum, wartet ccam, bis das erste Konto zurückgesetzt wird, statt sich mit Code 75 zu beenden. Es wartet höchstens 5 Stunden oder so lange, wie du nach `=` angibst (siehe die zweite Zeile).

### Die Wahl vorab prüfen

```sh
ccam --dry-run agent "…"
```

`--dry-run` gibt aus, welches Konto ccam wählen und welchen Befehl es ausführen würde, startet aber nichts.

### Einen ganzen Plan mit anderen Konten ausführen

Der Skill `/ccam:agent-driven-development` des ccam-Plugins führt einen Implementierungsplan so aus wie die „subagent-driven development“ von superpowers: mit einem Implementierer für jede Aufgabe, einem Review nach jeder Aufgabe und einem umfassenden Review am Ende. Er startet aber jeden dieser Schritte mit `ccam agent`, sodass die Nutzung des Plans auf deine anderen Konten verteilt wird statt auf das Konto der Sitzung. Um zu beheben, was ein Review findet, setzt er denselben Agenten mit `--resume` fort, damit der Agent sein Gespräch behält. Hat kein Konto Spielraum (Exit-Code 75), erledigt er genau diese eine Aufgabe stattdessen mit dem eigenen Subagenten der Sitzung. Installiere das Plugin wie unter [Claude Code-Plugin](/docs/install#claude-code-plugin) beschrieben, oder [aktualisiere es](/docs/skills#3-update-or-remove), wenn du es schon hast.

### Agenten beobachten

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

`ccam agent --list` zeigt die Agenten der letzten 24 Stunden und jeden, der noch läuft, egal wie lange er schon gestartet ist, die neuesten zuerst: das Konto, den Zustand, wann der Agent gestartet ist, und seine Aufgabe. Das ist die erste Zeile der Aufgabe, die du gegeben hast, auf 80 Zeichen gekürzt.

```console
$ ccam agent --list
Account  State               Started  Task
work     running pane w1:p4  3m ago   Task 4: add the --list flag to ccam agent
work     running             8m ago   Review task 3: spec compliance and code quality
side     moved               12m ago  Review task 3: spec compliance and code quality → work
side     done                42m ago  Task 3: record the title and the caller session
work     failed              1h ago   Task 2: print the agent state in a table
```

Es gibt diese Zustände:

- `starting`: Ein Agent, der mit `--pane` gestartet wurde, öffnet gerade seine Claude Code-Sitzung im Pane und hat die Aufgabe noch nicht übernommen.
- `running`: Der Agent arbeitet. Bei einem Agenten in einem herdr-Pane oder einem Terminal der Herdr-App steht nach dem Zustand `pane <id>`, wie in der ersten Zeile oben.
- `waiting`: Sein Konto hat das Nutzungslimit erreicht und kein anderes hat Spielraum, deshalb wartet er auf den Reset eines Kontos (`--wait`).
- `done`: Er ist fertig geworden.
- `failed`: Er ist mit einem Fehler beendet worden, oder es war kein Konto mehr übrig, mit dem er weitermachen konnte.
- `moved`: Sein Konto hat das Nutzungslimit erreicht, und das Gespräch ging mit einem anderen Konto weiter. Die Spalte der Aufgabe endet auf `→ <account>`, und der Lauf, der weitergeht, hat eine eigene Zeile, wie die zweite `work`-Zeile oben.
- `stopped`: Der Lauf wurde unterbrochen, oder sein `ccam agent` wurde beendet.

`--session <id>` beschränkt die Liste auf die Agenten, die diese Claude Code-Sitzung gestartet hat, egal wie lange das her ist. Die Option lässt sich mehrfach angeben, und `$CLAUDE_CODE_SESSION_ID` ist die ID der Sitzung, die den Befehl ausführt. Gibt es keine Agenten, gibt der Befehl `No agents for this session.` aus, ohne `--session` `No agents in the last 24 hours.` `--json` gibt eine Liste von Objekten aus (`[]`, wenn es keine gibt) mit den Schlüsseln `session_id`, `account`, `caller`, `caller_session`, `title`, `cwd`, `state`, `moved_to`, `follows`, `pane`, `started_at` und `ended_at` (leer, solange der Agent läuft oder wartet, oder wenn er beendet wurde). `follows` ist die Sitzungs-ID des Laufs, den dieser fortsetzt: der Lauf, von dem er an einem Nutzungslimit weitergemacht hat, oder der, den `--resume` genannt hat. Bei einem ersten Lauf ist es leer. `pane` ist das herdr-Pane oder das Terminal der Herdr-App eines Agenten, der mit `--pane` gestartet wurde, und bei jedem anderen leer:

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

In Claude Code zeigt das Plugin `ccam-agents` diese Liste für diese Sitzung in einem Bereich neben dem Gespräch, als Baum mit den eigenen Subagenten von Claude Code und mit jedem Lauf, der einen anderen fortsetzt, darunter, dazu die Zahl der laufenden Agenten in der Statuszeile; siehe [Agenten-Bereich](/docs/install#agents-pane).

## In herdr

[herdr](https://github.com/ogulcancelik/herdr) ist ein Terminal-Multiplexer für Coding-Agenten, und die Herdr-App ist eine Desktop-App, in der sie laufen ([herdr und die Herdr-App mit ccam nutzen](/guides/herdr)). Aus einer Claude Code-Sitzung in einem herdr-Pane oder einem Terminal der Herdr-App führt `--pane` den Agenten als interaktive Claude Code-Sitzung in einem neuen Pane neben deinem aus (in der Herdr-App in einem Hilfsterminal unter deiner Sitzung), sodass du ihm bei der Arbeit zusehen und seine Berechtigungsabfragen beantworten kannst:

```sh
ccam agent --pane "review the parser change; reply with what is wrong"
ccam agent --pane --json < task.md
```

Das Pane öffnet sich, ohne den Fokus zu übernehmen, und die Seitenleiste von herdr nennt es `claude · <account> · agent`; dafür ist das [ccam-herdr-Plugin](/guides/herdr) nicht nötig. Weitere Agenten derselben Sitzung stapeln sich unter dem neuesten offenen Agenten-Pane, sodass dein eigenes Pane nur einmal schmaler wird. In der Herdr-App zeigt die Seitenleiste den Agenten als Hilfszeile, die nach seinem Konto benannt ist, und du klickst auf die Zeile, um ihm zuzusehen. Die Zeilen auf der Standardfehlerausgabe nennen das Pane:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as side in herdr pane w1:p4; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in pane w1:p4 is waiting for you
The change drops the last token of every line …
ccam: agent finished as side; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

Die zweite Zeile erscheint, wenn der Agent wegen einer Berechtigungsabfrage anhält, und die dritte ist die letzte Antwort des Agenten. In der Herdr-App nennen die ersten beiden Zeilen das Terminal statt des Panes.

- **Das Konto.** ccam wählt es wie [`ccam pick`](/features/pick), mit denselben Optionen wie oben, und auch das Konto der aufrufenden Sitzung kommt infrage. Ist es das gewählte, steht auf der Standardfehlerausgabe `(this session's account)`. Andere Ordner, die beim selben Claude-Konto angemeldet sind, bleiben weiterhin außen vor, ebenso andere Organisationen, solange du nicht `--cross-org` angibst. Ohne `--pane` läuft `ccam agent` weiterhin nie mit dem aufrufenden Konto. Der Agent bekommt den Berechtigungsmodus und die Effort-Stufe der aufrufenden Sitzung und nichts darüber hinaus, wie [unten](#how-it-works) beschrieben.
- **Berechtigungsabfragen.** Du beantwortest sie im Pane. Hält der Agent für eine an, zeigt herdr die Benachrichtigung `ccam: agent on <account> needs you`, und ccam gibt `ccam: the agent in pane <pane> is waiting for you` aus. Die Herdr-App zeigt keine Benachrichtigung, sondern weist am Tab des Terminals darauf hin, dass du gebraucht wirst. Die Claude Code-Sitzung, die den Agenten aufgerufen hat, antwortet nicht an deiner Stelle.
- **Fragen zur Aufgabe.** Der Agent läuft ohne das Werkzeug AskUserQuestion und schreibt eine solche Frage deshalb in seine Antwort, die als Ergebnis an die aufrufende Sitzung zurückgeht. Diese Sitzung antwortet mit `--resume`.
- **Wenn er endet.** ccam wartet, bis die Runde des Agenten endet, und beendet dann die Claude Code-Sitzung des Agenten. Esc im Pane zu drücken, um den Agenten zu unterbrechen, ist kein Ende, ccam wartet also weiter auf seine nächste Antwort. Das Pane bleibt offen und zeigt eine Zeile von ccam dazu, wie der Agent geendet hat, danach die letzte Antwort des Agenten. Die Ausgabe ist dieselbe wie ohne `--pane`, und `--json` ergänzt das Pane: `{account, session_id, result, is_error, accounts, pane}`. In der Herdr-App entfernt ccam das Terminal, sobald der Agent geantwortet hat oder an einem Nutzungslimit weitergemacht hat, und lässt es nach einem fehlgeschlagenen oder angehaltenen Lauf stehen, damit du im Terminal nachlesen kannst, warum.
- **Eine Folgeaufgabe geben.** `ccam agent --pane --resume <id> "<follow-up>"` öffnet das Gespräch im selben Pane wieder, wenn dieses Pane noch offen ist und seine Shell am Prompt wartet. Hast du das Pane geschlossen oder darin ein anderes Programm gestartet, öffnet ccam stattdessen ein neues Pane. ccam schließt kein herdr-Pane, wenn der Agent endet. Schließe eines mit `herdr pane close <pane>`, wenn du damit fertig bist; ccam kümmert sich nur um Panes, die es selbst geöffnet hat. Die Herdr-App öffnet für eine Folgeaufgabe immer ein neues Terminal.
- **Am Nutzungslimit** geht das Gespräch mit einem anderen Konto weiter, wie es auch ohne `--pane` geschieht: im selben Pane, sobald dessen Shell wieder am Prompt wartet, sonst in einem neuen Pane (in der Herdr-App immer in einem neuen Terminal). Hat `--wait` darauf gewartet, dass ein Konto zurückgesetzt wird, geht es immer in einem neuen Pane weiter, weil du das alte in der Zwischenzeit benutzt haben könntest.
- **Wenn das Pane ccam nicht starten kann (herdr).** ccam startet den Agenten, indem es einen kurzen `ccam`-Befehl in die Shell des Panes tippt, also muss `ccam` im `PATH` dieser Shell liegen. Startet das Pane ihn nicht, schließt ccam das Pane, das es für diesen Lauf geöffnet hat (ein Pane, das `--resume` wiederverwendet hat, bleibt offen), nennt den Grund auf der Standardfehlerausgabe und führt die Aufgabe stattdessen im Hintergrund aus. Ist ccam im Pane gestartet, erkennt herdr die Claude Code-Sitzung des Agenten aber nicht, beendet ccam sie, schließt das Pane und endet mit `1`. Schlägt ccam im Pane fehl, bevor Claude Code läuft, zum Beispiel weil `claude` nicht gefunden wurde, bleibt das Pane mit diesem Fehler offen, und ccam endet mit `1`. Die Herdr-App startet ccam über seinen vollständigen Pfad, ohne Shell, sodass ccam dort in keinem PATH liegen muss. Dort enden Fehler genauso: Das Terminal, das ccam nicht gestartet hat, wird entfernt und die Aufgabe läuft im Hintergrund, und ein Terminal, in dem ccam oder Claude Code fehlgeschlagen ist, bleibt zum Nachlesen stehen.
- **Außerhalb von herdr und unter Windows.** `--pane` außerhalb eines herdr-Panes und eines Terminals der Herdr-App endet mit `2`. Unter Windows führt es den Agenten im Hintergrund aus und sagt das auf der Standardfehlerausgabe, weil sich Claude Code dort nur durch Abbrechen des Prozesses beenden lässt.

Ist das [ccam-Plugin](/docs/install#claude-code-plugin) installiert, ergänzen sein Skill und `/ccam:agent-driven-development` bei den Agenten, die sie starten, `--pane`, sobald Claude Code in herdr oder der Herdr-App läuft, und schließen die herdr-Panes, die sie geöffnet haben, wenn sie damit fertig sind (ccam entfernt ein Terminal der Herdr-App selbst). Hast du das Plugin schon, [aktualisiere es](/docs/skills#3-update-or-remove).

## So funktioniert es

1. **Das aufrufende Konto bleibt außen vor.** Das Konto, aus dem `ccam agent` aufgerufen wird (das Konto der Sitzung, die ccam gestartet hat, sonst das Konto, dessen Ordner `CLAUDE_CONFIG_DIR` nennt, sonst das Konto, das ccam in diesem Ordner starten würde), führt den Agenten nie aus, außer mit [`--pane`](#in-herdr). Auch ein anderer Ordner, der beim selben Claude-Konto angemeldet ist und damit dieselben Limits hat, führt ihn nie aus. Der Agent bleibt in der [Organisation](/docs/account-selection#staying-in-one-organization) des aufrufenden Kontos, sofern `--cross-org` nichts anderes festlegt.
2. **Die Wahl läuft wie bei `ccam pick`.** ccam fragt die Nutzung so ab wie [`ccam pick`](/features/pick). Agenten, die im Abstand von weniger als 2 Minuten starten, bekommen verschiedene Konten, solange genug Konten Spielraum haben.
3. **Der Agent hat die Berechtigungen der Sitzung, nie mehr.** In `claude -p` ist niemand da, der ein Werkzeug erlauben könnte. Deshalb bekommt der Agent den Berechtigungsmodus und die Effort-Stufe der Sitzung, die ihn aufgerufen hat. Rufst du den Befehl direkt in einem Terminal auf, gelten der Standardmodus von Claude Code und die Berechtigungsregeln aus deinen Einstellungen. `ccam agent` hat keine Option, die mehr erlaubt.
4. **Am Nutzungslimit geht das Gespräch weiter.** Erreicht das Konto des Agenten sein Limit, hält ccam das Limit fest, wie es der [Plugin-Hook](/features/usage#the-limit-record) tun würde, und setzt dasselbe Gespräch mit dem Konto fort, das den meisten Spielraum hat. Claude Code kopiert das Gespräch dorthin (`--resume <file> --fork-session`), und die erste Nachricht dort lautet: „Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.“ Jedes Konto kommt nur einmal an die Reihe.
5. **ccam speichert jedes Agenten-Gespräch** 30 Tage lang in `~/.local/state/ccam/agent/<session id>.json`: das Konto, den Ordner, den Titel der Aufgabe, das Konto und die Claude Code-Sitzung, die den Agenten aufgerufen haben, seinen Zustand, die Sitzung, die er fortsetzt (`follows`, wenn er von einem anderen Lauf aus weitermacht), das herdr-Pane oder das Terminal der Herdr-App, in dem er läuft (`--pane`), sowie Start und Ende. Solange der Agent läuft, hält sein `ccam agent` neben dem Eintrag eine Sperrdatei, `<session id>.lock`. Daran erkennt `--list` einen laufenden Agenten und unterscheidet ihn von einem, der beendet wurde. Die Ausgabe des Agenten liest es dafür nicht. `--resume <id>` setzt das Gespräch in seinem Ordner fort: mit dem Konto, mit dem es lief, solange dieses noch Spielraum hat, sonst mit einem anderen. [`ccam next --continue`](/features/next) lässt Agenten-Gespräche aus und setzt deshalb weiterhin deine eigenen Gespräche fort.

## Sicherheit und Sonderfälle

- Ein Agent kann keine eigenen Agenten starten: ccam kennzeichnet ihn mit `CCAM_AGENT=1`, und dort lehnt `ccam agent` jeden Aufruf ab.
- Bricht `ccam agent` ab, ob durch Ctrl+C, ein Signal oder weil Claude Code den Befehl unterbricht, endet auch der Agent. Mit `--pane` beendet das die Claude Code-Sitzung des Agenten und lässt sein Pane oder Terminal offen.
- Der Agent sieht nicht das Gespräch, aus dem er aufgerufen wurde, sondern nur seine Aufgabe.
- Agenten, die gleichzeitig dieselben Dateien bearbeiten, überschreiben sich gegenseitig die Arbeit. Gib jedem einen eigenen Teil der Aufgabe oder einen eigenen git-Worktree.
- Wechselt die aufrufende Sitzung zu einem anderen Konto ([`auto_switch`](/features/auto-switch)), enden die Agenten, die sie gestartet hat, mit ihr. Ihre Gespräche bleiben erhalten: `--resume <id>` setzt sie fort.
- `agent` ist ein Befehlsname, deshalb kann kein neues Konto `agent` heißen. Ein bestehendes Konto dieses Namens startest du weiterhin mit `ccam run agent`.

## Siehe auch

- [Wie ccam ein Konto wählt](/docs/account-selection)
- [Ein Konto für Skripte wählen](/features/pick)
- [Am Limit weitermachen](/features/next)
- [Hintergrundsitzungen aller Konten](/features/agents)
