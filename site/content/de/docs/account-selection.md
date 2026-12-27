---
title: "Wie ccam ein Konto wählt"
description: "Nennst du kein Konto, wählt ccam eines nach Ordner, reihum oder nach Nutzung. Die Regeln hinter ccam next, --fallback, ccam pick, ccam agent und auto_switch."
updated: 2026-12-27
order: 4
translation: machine
sourceHash: "c9b799d5ac8f"
---

Nennst du ein Konto, etwa mit `ccam work` oder einem Kurzbefehl wie `ccwork`, startet ccam genau dieses Konto. Bei jedem anderen Start wählt ccam für dich, und zwar nach einer von drei Regeln: nach dem Ordner, in dem du bist, reihum oder danach, wie viel jedes Konto von seinen Limits schon verbraucht hat. Diese Seite erklärt die drei Regeln, welcher Befehl welche Regel verwendet, welche Prioritäten du Konten geben kannst und welche Konten nie gewählt werden.

## Welche Befehle für dich wählen

| Befehl | Wie er wählt | Andere Organisationen |
| --- | --- | --- |
| `ccam -p "…"`, `ccam run`, `ccam --dry-run` | Das Konto des Ordners, sonst das Standardkonto ([unten](#starting-without-an-account-name)) | Keine Wahl: Das Konto steht fest |
| `ccam next` | Das Konto nach dem zuletzt verwendeten ([reihum](#taking-turns)) | Ja; mit `--continue` nur mit `cross_org = true` |
| `ccam next --auto`, `n` im Dashboard | Das Konto mit dem meisten Spielraum ([nach Nutzung](#choosing-by-usage)) | Nur mit `--cross-org` oder `cross_org = true` |
| `ccam --fallback` | Das Konto, das du nennst, oder das des Ordners; erreicht es sein Limit, das nächste nach Nutzung ([Details](/features/next#run-again-at-the-limit)) | Nur mit `cross_org = true` |
| `ccam pick` | Nach Nutzung; gleichzeitig gestartete Worker bekommen verschiedene Konten ([Details](#spreading-parallel-work)) | Nur mit `--cross-org` oder `cross_org = true` |
| `ccam agent` | Nach Nutzung, nie das aufrufende Konto, außer mit `--pane` ([In herdr](/features/agent#in-herdr)) | Nur mit `--cross-org` oder `cross_org = true` |
| [`auto_switch`](/features/auto-switch) | Nach Nutzung, mit weiteren Bedingungen ([Details](#when-auto-switch-chooses)) | Nie |
| `/ccam:switch` mit `relay = true` | Das Konto, das du nennst, sonst nach Nutzung | Fragt dich vorher |

**Team- und Enterprise-Plätze.** Die automatische Kontoauswahl (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, `n` im Dashboard und, sobald du es einschaltest, [`auto_switch`](/features/auto-switch)) wechselt auch zwischen Plätzen derselben Claude Team- oder Enterprise-Organisation, was gegen die Bedingungen von Anthropic verstoßen kann. Lies die [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) und kläre das mit deiner Organisation und mit Anthropic, bevor du dich darauf verlässt.

## Start ohne Kontonamen

Ein Start ohne Kontonamen verwendet:

1. das Konto, das mit [`ccam folder`](/features/folder) für den aktuellen Ordner festgelegt ist oder für den nächstgelegenen Ordner darüber;
2. sonst das Standardkonto, das du mit `ccam use` festlegst;
3. gibt es kein Standardkonto, das Konto mit der niedrigsten Nummer in `ccam list`.

Diese Starts nennen kein Konto: `ccam -p "…"` und jeder andere Start, dessen erstes Argument eine Option für Claude Code ist, `ccam run` und `ccam --dry-run` ohne weitere Angaben sowie der erste Versuch von `ccam --fallback -p "…"`. Das Dashboard (`ccam` allein) öffnet sich mit dem Cursor auf diesem Konto.

`ccam next` achtet nicht auf Ordner. `ccam pick` nutzt das Konto des Ordners nur, um zu wissen, in welcher Organisation es bleiben soll.

## Reihum

Einfaches `ccam next` geht die Konten reihum in der Reihenfolge ihrer Nummern durch. Jeder Start über ccam schreibt seinen Zeitpunkt nach `~/.local/state/ccam/last-used/<name>`, daher weiß ccam, welches Konto du zuletzt verwendet hast. Von diesem Konto aus geht ccam die Nummern aufwärts durch, springt vom letzten Konto zurück an den Anfang und nimmt das erste Konto, das angemeldet ist:

<!-- motion:next-rotate -->

`work` wurde zuletzt gestartet, also beginnt die Suche danach. `side` hat keine Anmeldung und wird übersprungen. Gewählt wird `lab`. Wäre auch `lab` abgemeldet gewesen, wäre die Suche wieder bei `personal` angekommen (`% len` im Diagramm).

- Reihum landet ccam nie bei dem Konto, von dem du kommst. Gibt es kein anderes angemeldetes Konto, bricht ccam mit `no logged-in account other than <name>` ab.
- Die Nutzung spielt dabei keine Rolle, daher kann die Wahl auf ein Konto fallen, das sein Limit schon erreicht hat. `--auto` vermeidet das.
- Mit `--continue` beginnt die Suche bei dem Konto, dem das Gespräch gehört, und überspringt Konten einer anderen Organisation, außer bei `cross_org = true` ([unten](#staying-in-one-organization)).
- Ein Probelauf (`ccam --dry-run next`) vermerkt keinen Start und rückt die Reihenfolge daher nicht weiter.
- Sind [Prioritäten](#priority) eingeschaltet, geht die Suche zuerst nach Priorität und unter Konten gleicher Priorität nach Nummer.

## Wahl nach Nutzung

`ccam next --auto`, `n` im Dashboard, `--fallback`, `ccam pick`, `ccam agent`, `auto_switch` und das Relay wählen das Konto mit dem meisten Spielraum, also das, bei dem von den Limits am meisten übrig ist. ccam fragt die Nutzung aller Kandidaten gleichzeitig ab, wie es auch [`ccam usage`](/features/usage) tut, und beurteilt jedes Konto nach seinem 5-Stunden-Fenster und seinem Wochenfenster. Ist ein Modell angegeben (`--model` für Claude Code, `ccam pick` oder `ccam agent`), zählt auch das eigene Wochenfenster dieses Modells (`opus`, `sonnet`, `haiku` oder `fable` im Namen). Das Relay und `auto_switch` berücksichtigen das Modell, mit dem das Gespräch läuft. Tippst du `ccam next --continue --auto` selbst, gib das Modell nach `--` an (`-- --model opus`), damit es mitzählt.

ccam teilt die Konten in drei Stufen ein:

<!-- motion:next-auto -->

1. **Spielraum**: Jedes Fenster liegt unter `auto_max_usage` (Standard 100). Unter diesen Konten wählt die Strategie.
2. **Darüber**: unter 100 %, aber bei oder über `auto_max_usage`. Diese Konten kommen nur zum Zug, wenn kein Konto Spielraum hat. Dann wählt die Strategie `headroom`. Wird Arbeit auf die Konten verteilt, kommt ein gerade erst gewähltes Konto zuletzt an die Reihe, auch wenn dafür eines über `auto_max_usage` genommen wird ([unten](#spreading-parallel-work)).
3. **Voll**: ein Fenster bei 100 % oder eine 5-Stunden-Nutzung, die ccam nicht kennt. Solche Konten werden nie gewählt. Nur `--fallback` und `ccam agent`, wenn es nach einem Limit weitermacht, probieren Konten mit unbekannter Nutzung als letzte aus.

Die Strategie wählst du im [Dashboard](/features/dashboard) im Tab Settings; das Dashboard speichert sie als `auto_strategy` in `config.toml`. `--strategy` überschreibt sie für einen einzelnen Befehl:

| Strategie | Wählt | Geeignet für |
| --- | --- | --- |
| `headroom` (Standard) | Unter den Konten, deren 5-Stunden-Nutzung höchstens 3 Punkte über der niedrigsten liegt, das mit der geringsten Wochennutzung. Ein Konto bei 12 % schlägt eines bei 10 %, wenn von seiner Woche weniger verbraucht ist, eines bei 14 % aber nicht | Möglichst viel Spielraum im Moment |
| `expiring` | Das Konto, dessen 5-Stunden-Fenster am frühesten zurückgesetzt wird | 5-Stunden-Kontingent aufbrauchen, bevor es ungenutzt verfällt |
| `expiring-weekly` | Das Konto, dessen Wochenfenster am frühesten zurückgesetzt wird. Ein Konto mit unbekanntem Wochen-Reset kommt zuletzt, und die 5-Stunden-Nutzung entscheidet bei Gleichstand | Wochenkontingent aufbrauchen, bevor es ungenutzt verfällt |
| `balance` | Das Konto mit dem meisten verbleibenden Wochenkontingent pro Tag bis zum Reset seiner Woche; jede laufende ccam-Sitzung wird ihm angerechnet | Wochenkontingente gleichmäßig auf mehrere Sitzungen verteilen |

Für die Zahlen gelten die Regeln von `ccam usage`: ccam verwendet Zahlen wieder, die jünger als 60 Sekunden sind, und beurteilt ein Konto, das nicht antwortet oder dessen Zugriffstoken abgelaufen ist, nach seinen gespeicherten Zahlen. Ein gespeichertes Fenster, dessen Reset schon vorbei ist, zählt als 0 %. Mit der Standardquelle `live` hat die Abfrage jedes Kontos 3 Sekunden Zeit, und die Wahl erneuert nie eine Anmeldung. Mit `usage_source = "claude"` fragt Claude Code die Zahlen selbst ab (bis zu 20 Sekunden, kurz vor Ablauf des Tokens bis zu 50) und erneuert das Token beim Start.

Ein Fenster, in dem Claude Code eine Anfrage abgelehnt hat, zählt bis zu seinem Reset als 100 %, egal, was die Zahlen zeigen: Das [ccam-Plugin](/docs/install#claude-code-plugin) hält das Limit fest ([der Limit-Eintrag](/features/usage#the-limit-record)). Ein Konto, das gerade sein Limit erreicht hat, wird also vor dem Reset nicht wieder gewählt, auch wenn seine gespeicherten Zahlen alt sind. Früher endet das nur, wenn eine Nutzungsabfrage mindestens 5 Minuten nach dem Limit in diesem Fenster wieder Spielraum zeigt, etwa nach einem Limit-Reset (`/limit-reset` in Claude Code).

Anders als die Wahl reihum kann `--auto` das zuletzt verwendete Konto wählen, wenn es noch den meisten Spielraum hat.

## Priorität

Du kannst ccam sagen, welche Konten zuerst verwendet werden sollen. Gib einem Konto eine Priorität, eine ganze Zahl ab 1: Eine niedrigere Zahl wird zuerst verwendet. Prioritäten zählen nur, solange `use_priority = true` gilt, du kannst sie also ausschalten, ohne sie zu verlieren. Im [Dashboard](/features/dashboard) legt `p` im Tab Accounts die Priorität des ausgewählten Kontos fest, und `Use priorities` im Tab Settings schaltet Prioritäten ein und aus; oder bearbeite `config.toml`:

```toml
use_priority = true

[[profile]]
name = "personal"
slot = 1
priority = 1   # used first

[[profile]]
name = "work"
slot = 2
priority = 2
```

- **Wahl nach Nutzung**: Von den Konten mit Spielraum (unter 100 %, mit bekannter 5-Stunden-Nutzung) kommen nur die mit der niedrigsten Prioritätszahl in Frage. Ein Konto wird verwendet, bis es voll ist, auch über `auto_max_usage` hinaus; `auto_max_usage` und die Strategie wählen dann unter Konten gleicher Priorität, wie oben. Sind alle Konten mit der niedrigsten Zahl voll, kommt die nächste Zahl an die Reihe.
- **Reihum**: Einfaches `ccam next` geht die Konten in der Reihenfolge ihrer Priorität durch, dann nach Nummer.
- Konten ohne Priorität kommen nach allen Konten, die eine haben.
- Hat die Priorität die Wahl entschieden, nennt die Begründung das: `priority 1; 60% of its 5 hours used, the least`.
- `--fallback` probiert Konten mit unbekannter Nutzung in derselben Reihenfolge als letzte aus.
- Parallele Arbeit wird weiterhin verteilt: Ein Konto, das in den letzten 2 Minuten gewählt wurde, kommt zuletzt, egal, welche Priorität es hat.

## Konten, die nie gewählt werden

`ccam next`, `--auto`, `--fallback`, `ccam pick`, `ccam agent` und `auto_switch` lassen diese Konten aus:

- Konten ohne funktionierende Anmeldung: nie angemeldet, abgemeldet oder mit einer vollständig abgelaufenen Anmeldung (das behebt `ccam login <name>`);
- Konten, die du mit `ccam config set <name>.auto false` oder mit `t` im Tab Accounts des Dashboards herausgenommen hast. `ccam <name>` startet sie weiterhin, und `auto_switch` verschiebt ihre eigenen Sitzungen an einem Limit trotzdem weg;
- Konten mit API-Schlüssel, auch Console-Anmeldungen, weil sie keine Tariflimits haben ([API-Schlüssel-Konten](/features/api));
- bei der Wahl nach Nutzung Konten bei 100 % und Konten, deren 5-Stunden-Nutzung unbekannt ist (siehe aber die Stufe „Voll“ oben);
- Konten, die ein Token von `claude setup-token` verwenden, es sei denn, du erlaubst andere Organisationen, weil ccam nicht erkennen kann, zu wessen Abo das Token gehört ([Setup-Token-Konten](/features/api#setup-token-accounts));
- bei `ccam agent` das aufrufende Konto, außer mit `--pane` ([In herdr](/features/agent#in-herdr)).

`n` im Dashboard und die letzte Zeile von `ccam usage` schauen nur auf die Nutzungszahlen und prüfen die Anmeldung nicht. Sie können also ein Konto nennen, dessen Anmeldung abgelaufen ist. `ccam next --auto` überspringt es.

## In einer Organisation bleiben

Die Wahl nach Nutzung und `ccam next --continue` bleiben bei Konten derselben Art wie dem, das du verlässt: Plätze derselben Claude Team- oder Enterprise-Organisation oder private Tarife (Pro und Max). Arbeit aus einem Firmenkonto geht also nicht in einem privaten weiter und umgekehrt. Welches Konto du verlässt, hängt vom Befehl ab: bei `--continue` das Konto des Gesprächs, bei `ccam next --auto` das zuletzt verwendete, bei `ccam pick` das Konto des Ordners, bei `ccam agent` das aufrufende Konto und im Dashboard das Konto unter dem Cursor.

- Die Organisation jedes Kontos kennt ccam aus dessen `.claude.json` oder, wenn diese Datei nichts dazu sagt, aus dem, was `ccam login` festgehalten hat. Ein Konto, dessen Organisation ccam nicht erkennt, passt zu jedem Konto.
- Zwei Ordner, die beim selben Claude-Konto angemeldet sind, teilen sich dessen Limits. Deshalb übernimmt nie einer vom anderen, auch nicht mit `cross_org`.
- Mit `--cross-org` oder `cross_org = true` in `config.toml` wählt ccam auch in anderen Organisationen. `--fallback` und `n` im Dashboard richten sich nur nach `cross_org = true`.
- `auto_switch` verlässt die Organisation nie, egal, was `cross_org` festlegt.
- Nach `/ccam:switch` wartet ein Wechsel in eine andere Organisation immer auf dein Ja ([Details](/features/next#inside-claude-code)).

Lässt diese Regel für eine Wahl nach Nutzung kein Konto übrig, meldet ccam das: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.

## Parallele Arbeit verteilen

Bis die Nutzung eines neuen Jobs in den Zahlen auftaucht, dauert es eine Weile. Gleichzeitig gestartete Worker sähen deshalb alle dasselbe Konto als das mit dem meisten Spielraum. `ccam pick` und `ccam agent` vermerken jede Wahl in `~/.local/state/ccam/picks/<name>` und stellen Konten, die in den letzten 2 Minuten gewählt wurden, hinter die anderen. So bekommen gleichzeitig gestartete Worker verschiedene Konten, solange genug Konten Spielraum haben. Wurden alle Konten mit Spielraum kürzlich gewählt, werden weitere Worker nach dem verbleibenden Spielraum der Konten verteilt, wobei die kürzliche Wahl mitzählt ([So funktioniert es](/features/pick#how-it-works)). `auto_switch` vermerkt seine Wechsel auf dieselbe Weise.

ccam wählt immer nur für einen Aufruf auf einmal und hält dabei eine Sperre (`~/.local/state/ccam/picks.lock`). So sehen zwei gleichzeitig startende Skripte, was das jeweils andere gewählt hat. Eine Wahl reserviert das Konto nicht. Gib einem Job, der ein Limit überstehen muss, `--fallback` mit. Auch die Strategie `balance` verteilt Sitzungen, weil jede laufende Sitzung ihrem Konto angerechnet wird.

## Wie auto_switch wählt

[`auto_switch`](/features/auto-switch) wählt wie `--auto` nach Nutzung (`auto_max_usage`, `auto_strategy` und das Modell des Gesprächs), und zwar unter Konten derselben Art wie dem, das es verlässt. Zusätzlich muss das Konto:

- eine Anmeldung haben, die Claude Code erneuern kann;
- nicht beim selben Claude-Konto angemeldet sein wie das verlassene Konto;
- keinen API-Schlüssel verwenden;
- einen Tarif haben, den ccam kennt;
- kein eingeschaltetes Nutzungsguthaben haben, soweit die eigene Nutzungsabfrage von ccam das zeigt;
- diesem Ordner in Claude Code vertraut haben;
- die Agenten des verlassenen Kontos teilen, wenn das Gespräch mit einem Agenten läuft: Die Ordner `agents` und `plugins` und die `settings.json` müssen jeweils genau dieselben sein (über eine Gruppe) oder in beiden fehlen.

Ein Konto, zu dem eine andere Sitzung in den letzten 2 Minuten gewechselt ist, kommt nach den anderen. Die Wahl muss innerhalb von etwa 6 Sekunden fallen. Dauern die Nutzungsabfragen länger, bleibt die Sitzung, wo sie ist. Mit `usage_source = "claude"` entscheidet `auto_switch` allein nach gespeicherten Zahlen. Ob Nutzungsguthaben eingeschaltet ist, kann ccam dann nicht erkennen, und es geht davon aus, dass es ausgeschaltet ist.

## Wenn kein Konto Spielraum hat

Findet die Wahl nach Nutzung nichts, beendet sich ccam mit Code 75 (`EX_TEMPFAIL`), damit ein Skript „später noch einmal versuchen“ von einem Fehler unterscheiden kann. Die Wahl reihum endet dagegen mit `no logged-in account other than <name>` und Code 1. Ist kein Konto angemeldet, meldet ccam `no logged-in account to pick`. Sind alle Konten voll oder ist ihre Nutzung unbekannt, meldet es `` no account with known usage and headroom (see `ccam usage`) ``.

Mit `--wait` warten `ccam next --auto`, `ccam pick` und `ccam agent` stattdessen. ccam wartet, bis das Fenster des ersten vollen Kontos zurückgesetzt wird (30 Sekunden nach dem Reset, wenn die Nutzungsabfrage schon das neue Fenster zeigt), gibt `ccam: no account has room; waiting until 15:10` aus und wählt erneut. Sagt kein Konto, wann es zurückgesetzt wird, sieht ccam nach 10 Minuten wieder nach. `--wait` allein wartet bis zu 5 Stunden. Mit `--wait=2h` legst du die Grenze selbst fest, der Wert steht dabei nach `=`. Wird bis dahin nichts frei, beendet sich ccam mit 75. `--fallback` wartet genauso, wenn `--wait` vor dem Kontonamen steht ([Details](/features/next#run-again-at-the-limit)).

`auto_switch` wartet nie: Hat kein anderes Konto Spielraum, behandelt Claude Code das Limit wie gewohnt ([was du dann siehst](/features/auto-switch#when-nothing-moves)).

## Einstellungen

Einstellungen für alle Konten gehören an den Anfang von `config.toml`, vor das erste `[[group]]`, `[[profile]]` oder `[[folder]]`. Steht eine Einstellung weiter unten, gehört sie zu der Tabelle darüber: ccam warnt bei jedem Start davor, und Befehle, die die Konfiguration speichern, verweigern das Speichern, bis du sie nach oben verschiebst. `ccam config set <setting> <value>` ändert eine Einstellung, ohne dass du die Datei öffnest.

```toml
# ~/.config/ccam/config.toml
auto_max_usage = 80        # keep 20% of each account for interactive work
auto_max_weekly = 97       # a line of its own for the weekly windows
auto_strategy = "expiring" # or "headroom" (the default), "expiring-weekly" or "balance"
cross_org = false          # true: --auto, pick and agent may choose in other organizations
use_priority = true        # each account's priority = N counts (lower first)
```

| Einstellung | Für einen einzelnen Befehl | Standard |
| --- | --- | --- |
| `auto_max_usage` | `--max-usage <1-100>` | 100 |
| `auto_max_weekly` | keine | keine: `auto_max_usage` gilt für jedes Fenster |
| `max_usage` eines Kontos | `--max-usage <1-100>` | keine: `auto_max_usage` gilt |
| `auto` eines Kontos | keine | `true` |
| `auto_strategy` | `--strategy headroom\|expiring\|expiring-weekly\|balance` oder der Tab Settings des Dashboards | `headroom` |
| `cross_org` | `--cross-org` | `false` |
| `use_priority` | keine | `false` |

## Siehe auch

- [Am Limit weitermachen](/features/next)
- [Automatischer Kontowechsel](/features/auto-switch)
- [Nutzung aller Konten](/features/usage)
- [Ein Konto für Skripte wählen](/features/pick)
- [Subagenten mit anderen Konten](/features/agent)
