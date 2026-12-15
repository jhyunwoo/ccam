---
title: "Am Limit weitermachen"
description: "Am Nutzungslimit nimmt ccam next --continue das Gespräch in ein anderes Konto mit, /ccam:switch gibt es weiter und --fallback wiederholt -p-Jobs."
updated: 2026-12-15
order: 4
translation: machine
sourceHash: "35e434494015"
---

Hält ein Nutzungslimit Claude Code an, kannst du auf den Reset warten oder sofort mit einem anderen deiner Konten weitermachen. ccam bietet dir dafür vier Wege:

- `ccam next --continue` öffnet das letzte Gespräch dieses Ordners mit einem anderen Konto, ob die beiden Konten den Verlauf teilen oder nicht ([siehe unten](#continue)). Einfaches `ccam next` öffnet eine neue Sitzung mit dem nächsten Konto.
- In Claude Code benachrichtigt dich das [ccam-Plugin](#inside-claude-code), wenn ein Limit eine Sitzung anhält, und `/ccam:switch` gibt das Gespräch weiter.
- Mit eingeschaltetem [automatischem Kontowechsel](/features/auto-switch) (Linux und macOS) verschiebt ccam eine interaktive Sitzung von selbst, wenn Claude Code sie an einem Nutzungslimit anhält.
- Für Skripte, die `claude -p` ausführen, führt `ccam --fallback` den Befehl mit einem anderen Konto erneut aus ([siehe unten](#run-again-at-the-limit)).

## Verwendung

### Zum nächsten Konto wechseln

```sh
ccam next
```

`ccam next` startet eine neue Claude Code-Sitzung mit dem nächsten Konto, also mit dem ersten angemeldeten Konto nach dem zuletzt verwendeten, in der Reihenfolge der Nummern oder, bei `use_priority = true`, nach [Priorität](/docs/account-selection#priority). ccam gibt den Wechsel als `→ <from> → <to>` auf der Standardfehlerausgabe aus und startet Claude Code dann mit dem neuen Konto, genau wie `ccam <name>`. `<from>` ist das zuletzt verwendete Konto oder, mit `--continue`, das Konto, zu dem das Gespräch gehört.

**Team- und Enterprise-Plätze.** Die automatische Kontoauswahl (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, `n` im Dashboard und, sobald du es einschaltest, [`auto_switch`](/features/auto-switch)) wechselt auch zwischen Plätzen derselben Claude Team- oder Enterprise-Organisation, was gegen die Bedingungen von Anthropic verstoßen kann. Lies die [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) und kläre das mit deiner Organisation und mit Anthropic ab, bevor du dich darauf verlässt.

### Das Konto mit dem meisten Spielraum wählen

```sh
ccam next --auto
ccam next --auto --max-usage 80
ccam next --auto --strategy balance
```

`--auto` fragt die Nutzung aller Konten gleichzeitig ab, wie `ccam usage`, und wählt das angemeldete Konto mit dem meisten Spielraum. Konten bei 100 % überspringt es ([wie das funktioniert](/docs/account-selection#choosing-by-usage)). Die `→`-Zeile nennt dann den Grund für die Wahl. Zwei Optionen ändern, wie ccam die Konten ordnet:

- `--max-usage <1-100>`: Konten unter dieser Nutzung kommen zuerst, die anderen nur, wenn keines darunter liegt. Ohne die Option gilt `auto_max_usage` aus `config.toml`, sonst 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom` nimmt unter den Konten, deren 5-Stunden-Nutzung höchstens 3 Prozentpunkte über der niedrigsten liegt, das mit der geringsten Wochennutzung. `expiring` nimmt das Konto, dessen 5-Stunden-Fenster als Erstes zurückgesetzt wird, `expiring-weekly` das Konto, dessen Woche als Erstes zurückgesetzt wird, und `balance` das mit dem meisten verbleibenden Wochenkontingent pro Tag ([Strategien](/docs/account-selection#choosing-by-usage)). Ohne die Option gilt `auto_strategy`, sonst `headroom`.

```sh
ccam next --auto --cross-org
ccam next --auto --wait
```

- `--cross-org`: Auch Konten einer anderen Organisation wählen. Ohne die Option bleibt ccam in der Organisation des Kontos, von dem du wechselst, außer bei `cross_org = true` ([Organisationen](/docs/account-selection#staying-in-one-organization)).
- `--wait[=<duration>]`: Hat kein Konto Spielraum, auf den ersten Reset warten, statt sich mit Code 75 zu beenden. ccam wartet höchstens 5 Stunden oder so lange, wie du angibst (`--wait=2h`). Der Wert steht nach `=`: `--wait 2h` lehnt ccam mit dem Hinweis `--wait takes its value after '=': --wait=2h` ab ([Details](/docs/account-selection#when-no-account-has-room)).

Diese vier Optionen funktionieren nur zusammen mit `--auto`.

### Das Gespräch fortsetzen

```sh
ccam next --continue
ccam next -c --auto
ccam next -c --brief
```

`--continue` (`-c`) öffnet im neuen Konto das letzte Gespräch dieses Ordners statt einer neuen Sitzung, ob die beiden Konten den Verlauf teilen oder nicht. Zusammen mit `--auto` geht das Gespräch an das Konto mit dem meisten Spielraum. Wie ccam das Gespräch findet und mitnimmt, erklärt der Abschnitt [`--continue`](#continue) weiter unten.

`--brief` funktioniert nur mit `--continue`. Statt das ganze Gespräch fortzusetzen, beginnt das neue Konto ein neues Gespräch mit einer Zusammenfassung, die ccam vom letzten schreibt. So muss das neue Konto nicht alles noch einmal lesen ([`--brief`](#brief)).

### Optionen an Claude Code übergeben

```sh
ccam next -c --auto --dsp
ccam next -c --auto -- --model opus
```

`--dsp` startet Claude Code mit `--dangerously-skip-permissions`, als hättest du diese Option hinter `--` angegeben. Anders als `ccam <name>`, das alles nach dem Namen weitergibt, liest `ccam next` seine Argumente selbst. Die übrigen Optionen von Claude Code, etwa `--model`, gehören deshalb hinter `--`, und ccam übergibt sie unverändert an `claude`. Mit `--continue` stehen die `--resume`-Argumente davor. Ohne das `--` bricht ccam mit `ccam: unknown flag: --model` ab.

### Die Wahl vorab prüfen

```sh
ccam --dry-run next --auto
```

`--dry-run` gibt `→ <from> → <to>` und die Befehlszeile aus, die ccam ausführen würde. Dabei startet Claude Code nicht, und ccam erfasst keinen Start, sodass die Reihenfolge nicht weiterrückt. Zusammen mit `--continue` sagt ccam außerdem, welches Gespräch es fortsetzen würde:

```console
$ ccam --dry-run next --auto --continue
→ personal → work (12% of its 5 hours used, the least)
  continuing "Fix the flaky tests" (about 182k tokens); work does not share personal's history, so Claude Code copies it into work
CLAUDE_CONFIG_DIR=/home/you/.local/share/ccam/profiles/work CCAM_PROFILE=work /usr/local/bin/claude --resume /home/you/.local/share/ccam/profiles/personal/projects/-home-you-code-app/4f1c….jsonl --fork-session
```

## So funktioniert es

Jeder Start über ccam schreibt seine Uhrzeit nach `~/.local/state/ccam/last-used/<name>`. Aus diesen Dateien liest `ccam next`, welches Konto du zuletzt verwendet hast.

1. ccam listet die Konten mit einer funktionierenden Anmeldung auf: einer Claude-Anmeldung in `.credentials.json` oder unter macOS im Schlüsselbund, die weder vollständig abgelaufen ist noch von Claude Code gelöscht wurde. Konten mit API-Schlüssel haben keine Tariflimits und kommen nie in Frage.
2. Ohne `--auto` geht ccam der Reihe nach vor: Es beginnt nach dem zuletzt verwendeten Konto und nimmt das nächste angemeldete Konto in der Reihenfolge der Nummern; bei `use_priority = true` in der Reihenfolge der Priorität, dann nach Nummer. Mit `--continue` beginnt es bei dem Konto, zu dem das Gespräch gehört, und bleibt in dessen Organisation, außer bei `cross_org = true`.
3. Mit `--auto` fragt ccam die Nutzung aller Konten gleichzeitig ab, wie `ccam usage`, und nimmt das Konto mit dem meisten Spielraum; bei `use_priority = true` kommen nur die Konten mit der niedrigsten Prioritätszahl in Frage, die noch Spielraum haben. Konten bei 100 %, Konten einer anderen Organisation (außer mit `--cross-org`) und Ordner, die beim selben Claude-Konto angemeldet sind, fallen heraus.
4. Dann startet ccam das gewählte Konto genau so, wie es `ccam <name>` tun würde: Es prüft die Links des Kontos, richtet die geteilten MCP-Server ein, registriert die Sitzung und ersetzt sich durch Claude Code ([Konten wechseln](/features/launch)).

[Wie ccam ein Konto wählt](/docs/account-selection) erklärt beide Regeln Schritt für Schritt, mit den Einstellungen, die sie verändern (`auto_max_usage`, `auto_strategy`, `cross_org`, `use_priority`). Dort steht auch, was passiert, wenn kein Konto Spielraum hat: ccam beendet sich mit Code 75 oder wartet mit `--wait` auf den ersten Reset.

### --continue

1. ccam sucht in allen Konten nach dem letzten Gespräch dieses Ordners, und zwar unter den `<session>.jsonl`-Dateien in `projects/<folder>/` nach der mit dem neuesten Prompt oder der neuesten Antwort. Der Ordnername ist dabei der Arbeitsordner mit aufgelösten Links, in dem jedes Zeichen außer Buchstaben und Ziffern zu `-` wird, so wie Claude Code ihn benennt. Sitzungen, in denen es weder einen Prompt noch eine Antwort gibt (etwa eine Sitzung, die nur `/mcp`, `/usage` oder `/status` ausgeführt hat), überspringt ccam, ebenso leere Dateien. Hat eine Sitzung eine Notiz hinterlassen (bei einem Nutzungslimit oder durch `/ccam:switch`, siehe unten) und hat kein Gespräch mehr als 2 Minuten danach noch einen Prompt oder eine Antwort, nimmt ccam stattdessen genau diese Sitzung. Die Zeilen, die Claude Code bei `/exit` schreibt, zählen dabei nicht.
2. Das Konto, zu dem das Gespräch gehört, ist das Konto, von dem du wechselst. Das neue Konto wählt ccam wie oben, innerhalb derselben Organisation, außer bei `cross_org = true` (oder `--cross-org` mit `--auto`). Teilen sich mehrere Konten diesen Verlauf, gehört das Gespräch dem Konto, dessen `.claude.json` angibt, dass es das Gespräch zuletzt geführt hat (`lastSessionId`), sonst dem zuletzt verwendeten.
3. Teilt das neue Konto diesen Verlauf (derselbe Gruppenordner), startet ccam `claude --resume <session id>`, also genau dieses Gespräch (`--continue` würde das jeweils neueste Gespräch im Ordner öffnen).
4. Sonst startet ccam `claude --resume <the conversation's file> --fork-session`: Claude Code kopiert das ganze Gespräch unter einer neuen Sitzungs-ID in den eigenen Verlauf des neuen Kontos, und das Original bleibt unverändert. Ab dann findet `--continue` im neuen Konto das Gespräch.
5. Sofern du nach `--` kein `--agent` angibst, übergibt ccam auch den Agenten, mit dem das Gespräch läuft: die Einstellung `agent` aus `.claude/settings.local.json` oder `.claude/settings.json` des Ordners oder aus der `settings.json` des Kontos, sonst den Agenten, den die letzte `agent-setting`-Zeile des Gesprächs nennt. Claude Code stellt den Agenten nicht wieder her, wenn es ein Gespräch kopiert (Schritt 4), und würde mit seinem Standard-Agenten weitermachen, also mit allen Werkzeugen. Teilt das neue Konto die Agenten, Plugins und Einstellungen des alten nicht (dieselben Ordner `agents` und `plugins` und dieselbe `settings.json`, über eine Gruppe), ergänzt ccam nach der Zeile über den Wechsel: `work does not share personal's agents, plugins and settings, so it may not have agent "reviewer" or may define it differently: the conversation may go on without that agent's tool limits`.

ccam sagt dir, wie groß das Gespräch ist, denn das neue Konto liest es mit seiner ersten Antwort komplett noch einmal. Prompt-Caches werden nie zwischen Organisationen geteilt, und jeder private Tarif ist eine eigene Organisation. Gehören die beiden Konten zu verschiedenen Organisationen, ergänzt ccam deshalb `prompt caches are not shared between organizations, so the first reply reads it all again`. Ist das alte Konto bei MCP-Servern angemeldet, bei denen das neue es nicht ist, nennt ccam sie: `work is not signed in to MCP servers that personal is signed in to: linear (sign in with /mcp there; sign-ins are not shared)`. Teilt eine Gruppe `history`, entfällt die Kopie. Dann gibt es nur ein einziges Gespräch, und auch die Checkpoints, aus denen `/rewind` Code wiederherstellt (`file-history/`), werden geteilt.

### --brief

`--continue` setzt das ganze Gespräch fort, und das neue Konto liest es mit seiner ersten Antwort komplett noch einmal. `ccam next --continue --brief` beginnt stattdessen ein neues Gespräch, ausgehend von einer Zusammenfassung, die ccam vom alten schreibt, ohne dafür ein Modell zu fragen:

```console
$ ccam next --auto --continue --brief
→ personal → work (12% of its 5 hours used, the least)
  starting a new conversation with ccam's summary of "Fix the flaky tests" instead of resuming it (about 182k tokens)
  summary (6k characters): /home/you/.local/state/ccam/brief/4f1c….md
```

Die Zusammenfassung enthält, in dieser Reihenfolge und nur, wo es etwas zu sagen gibt:

1. den Titel des Gesprächs;
2. den Pfad seines Transkripts, in dem Claude suchen kann, wenn es ein Detail braucht;
3. deine erste Anfrage, wenn es mehr als vier gab;
4. die Zusammenfassung, die Claude Code beim letzten Komprimieren des Gesprächs geschrieben hat;
5. deine letzten vier Anfragen, mit `!`-Befehlen und Slash-Befehlen so, wie du sie getippt hast;
6. Claudes letzte Antwort;
7. die Todo-Liste;
8. die 10 Dateien, die Claude zuletzt geändert hat;
9. `git status --short --branch` des Ordners, bis zu 800 Zeichen.

Von der Todo-Liste bleiben höchstens 10 Einträge: Zuerst fallen erledigte Einträge weg, dann die Schritte, die am weitesten in der Zukunft liegen, sodass der aktuelle Schritt und die nächsten erhalten bleiben. Lange Teile kürzt ccam in der Mitte, und die ganze Zusammenfassung bleibt unter 16.000 Zeichen.

ccam speichert sie als `~/.local/state/ccam/brief/<session>.md`, nur für dich lesbar, und das nächste `--brief` löscht Zusammenfassungen, die älter als 7 Tage sind. Claude Code startet mit einem einzigen Prompt und hängt die Datei an, die darin erwähnt wird: `Read @"<the summary>", the summary ccam wrote of my earlier Claude Code conversation, which is not loaded here. Then reply with one or two sentences on where the work stands, and wait for my next message.` Einen Prompt, den du nach `--` angibst, setzt ccam an die Stelle des letzten Satzes (`Then: <your prompt>`), und deine anderen Optionen nach `--` folgen ihm.

Claude Code beendet eine Erwähnung an einem `"` und schneidet sie an einem `#` ab. Enthält der Pfad der Zusammenfassung eines dieser Zeichen, erwähnt ccam die Datei deshalb mit ihrem Pfad relativ zum Arbeitsordner. Enthält auch dieser Pfad eines, nennt der Prompt die Datei nur, und Claude liest sie mit seinem Read-Werkzeug. Dieses Werkzeug fragt vorher nach, weil die Datei außerhalb der Arbeitsordner liegt (in einem `-p`-Durchlauf im manuellen Modus verweigert Claude Code das Lesen, und Claude macht ohne die Zusammenfassung weiter).

`ccam --dry-run next --continue --brief` gibt die Zusammenfassung aus und speichert nichts. Das alte Gespräch bleibt unverändert, und das neue weiß nur, was in der Zusammenfassung steht. Nimm `--brief` also, wenn dir die Aufgabe wichtiger ist als jedes Detail des Wegs dorthin. Ohne `--continue` bricht ccam mit `--brief works with --continue` ab. Kann ccam das Gespräch nicht lesen oder findet es darin nichts zum Zusammenfassen, bricht es ebenfalls ab und weist darauf hin, dass `ccam next --continue` ohne `--brief` das ganze Gespräch fortsetzt. Das [Relay](#relay) und [`auto_switch`](#auto-switch) setzen immer das ganze Gespräch fort. Die eigene Option `--brief` von Claude Code gehört wie seine anderen Optionen hinter `--`.

## In Claude Code

Das [ccam-Plugin](/docs/install#claude-code-plugin) fügt zwei Hooks hinzu (Claude Code 2.1.78 oder neuer):

- Bricht eine Antwort an einem Nutzungslimit ab, legt der Hook eine Notiz zum Gespräch an und zeigt in Terminals, die das unterstützen (iTerm2, WezTerm, Windows Terminal, kitty, Ghostty), eine Desktop-Benachrichtigung: ``ccam: work hit its 5-hour limit (resets 3:45pm). `ccam next --continue` continues the conversation on another account.``

  Er kennt jede Meldung, die Claude Code als Nutzungslimit zählt: das 5-Stunden-, das Wochen-, das allgemeine und die Modelllimits (`You've hit your session limit`, `You've hit your limit`, `You've reached your …` für das Kontingent eines Modells), Nutzungsguthaben und Ausgabenlimits sowie eine Organisation, die das Konto gestoppt hat.

  Hat Claude Code die abgelehnte Anfrage in das Gespräch geschrieben, hält der Hook außerdem das volle Fenster bis zu seinem Reset fest ([der Limit-Eintrag](/features/usage#the-limit-record)). Ausgenommen ist eine Sperre durch eine Organisation, denn die können deren Admins jederzeit aufheben. Eine kurze Drosselung durch den Server oder das Ratenlimit eines API-Schlüssels ist kein Nutzungslimit, und der Hook lässt sie ebenso unbeachtet wie unbeaufsichtigte Sitzungen (`-p`-Durchläufe und Hintergrundsitzungen). Hält ein Subagent oder Workflow-Agent an einem Nutzungslimit an, zählt das, als hätte seine Sitzung angehalten, auch wenn das Hauptgespräch nur auf ihn wartet: Claude Code schreibt die abgelehnte Anfrage in die eigene Datei des Agenten im Ordner `subagents` der Sitzung, und der Hook liest sie dort. Halten mehrere Agenten gleichzeitig an, bekommt die Sitzung nur eine Notiz und eine Benachrichtigung.

  Claude Code 2.1.234 und neuer wartet außerdem in der Sitzung und macht nach dem Reset des 5-Stunden-Limits von selbst weiter. Die Benachrichtigung lässt dir die Wahl, stattdessen zu wechseln. Mit eingeschaltetem [`auto_switch`](/features/auto-switch) (Linux und macOS) wechselt ccam für dich, wenn ein anderes Konto Spielraum hat. Darf kein anderes Konto übernehmen, weil kein anderes Konto zur selben Team- oder Enterprise-Organisation gehört oder keines ein anderer privater Tarif ist (mit eingeschaltetem `cross_org` darf es jedes andere Claude-Konto), endet die Benachrichtigung stattdessen mit `You have no other personal plans, so ccam cannot move this conversation.` oder `You have no other accounts in Acme, so ccam cannot move this conversation.`
- `/ccam:switch [account]` legt eine Notiz zum Gespräch an und beendet die Runde, bevor eine Anfrage hinausgeht: Tippe `/exit` und führe dann `ccam next --continue` aus, um das Gespräch mit dem genannten Konto (oder dem nächsten) fortzusetzen. In einer Sitzung, die noch kein Gespräch hat, meldet der Befehl, dass es nichts fortzusetzen gibt. Auslösen kannst nur du ihn mit deiner Eingabe: Ab Plugin-Version 0.3.2 kann Claude `/ccam:switch` nicht ausführen, und ein Job, den Claude plant (CronCreate, ScheduleWakeup oder `.claude/scheduled_tasks.json`), reicht ihn als reinen Text an Claude weiter.

  Liegt das genannte Konto außerhalb der Organisation des Gesprächs (ein Platz einer anderen Team- oder Enterprise-Organisation, ein privater Tarif statt eines Platzes oder umgekehrt oder ein API-Schlüssel-Konto auf einer der beiden Seiten), fragt `ccam next --continue` zuerst nach, egal, was `cross_org` festlegt: `ccam: /ccam:switch named home, a personal plan, but this conversation is on work, a Claude Team seat in Acme. Move it to home? [y/N]`. Dieselbe Frage kommt, wenn du kein Konto nennst und ccam selbst eines wählt, das wegen `cross_org = true` aus einer anderen Organisation stammen darf: `ccam: the account picked for /ccam:switch is home, a personal plan, …`. Nur `y` oder `yes` verschiebt das Gespräch. Unter Linux und macOS verwirft ccam vorher alle Tasten, die vor der Frage getippt wurden. Jede andere Antwort lässt das Gespräch und die Notiz, wo sie sind, ebenso ein fehlendes Terminal zum Fragen: ``the conversation stays on work, a Claude Team seat in Acme: it moves to home, a personal plan, only when you answer yes on a terminal. `ccam next --continue` asks again, and `ccam work --resume <session id>` continues it as work`` (hat ccam das Konto selbst gewählt, wählt `ccam next --continue` neu). Wie bei der automatischen Auswahl passt ein Konto, dessen Organisation ccam nicht erkennt, zu jedem anderen.

Die Notiz liegt in `~/.local/state/ccam/handoff/<account>/<session>.json`, eine Datei pro Sitzung, sodass sich zwei Sitzungen eines Kontos nie gegenseitig überschreiben. ccam bewahrt sie 12 Stunden auf und verwendet sie einmal, kurz bevor die nächste Sitzung startet. Schlägt der Start fehl, bleibt sie für den nächsten Versuch liegen. Sie gehört zu dem Ordner, in dem die Sitzung gestartet wurde, auch nach einem `cd` in der Shell von Claude Code. `ccam rename` passt die Namen darin an. Wurde das Konto, das sie nennt, inzwischen entfernt, weist ccam darauf hin und wählt wie gewohnt.

### Relay

Mit `relay = true` am Anfang von `config.toml` läuft ccam neben interaktiven Sitzungen weiter, statt sich durch Claude Code zu ersetzen. Nach `/ccam:switch` setzt es das Gespräch dieser Sitzung dann von selbst fort (auf eine Notiz, die eine andere Sitzung hinterlassen hat, reagiert es nicht): Der Hook beendet Claude Code, und ccam führt `ccam next --continue` mit der Notiz dieser Sitzung aus. Ohne genanntes Konto nimmt es das mit dem meisten Spielraum und berücksichtigt dabei das Modell des Gesprächs. Darf das wegen `cross_org = true` ein Konto einer anderen Organisation sein, stellt ccam die Frage von oben, bevor es das Gespräch dorthin verschiebt. Unter Windows kann der Hook Claude Code nicht beenden: Tippe `/exit`, dann setzt ccam das Gespräch fort. Auch für ein Konto außerhalb der Organisation des Gesprächs beendet der Hook Claude Code nicht, sondern meldet `ccam: type /exit; ccam then asks whether to continue this conversation on home, a personal plan (work is a Claude Team seat in Acme).`, und ccam stellt die Frage von oben, sobald du `/exit` getippt hast. Das kostet einen wartenden ccam-Prozess pro Sitzung, deshalb ist das Relay standardmäßig aus.

Die weitergeführte Sitzung behält, was das Fortsetzen eines Gesprächs nicht wiederherstellt: Optionen wie `--add-dir`, `--mcp-config`, die Werkzeuglisten, `--settings`, `--plugin-dir` und die Optionen für den Systemprompt, den Berechtigungsmodus des Gesprächs, die Effort-Stufe der Sitzung und den Agenten, mit dem das Gespräch läuft (siehe [`--continue`](#continue)). `--model` und `--name` stellt Claude Code selbst aus dem Gespräch wieder her. Alles andere (`--worktree`, `--debug`, `--remote-control`, Optionen, die ccam nicht kennt) nennt ccam in `ccam: not carried over: …`. Der Wechsel stellt nie die Frage zum geteilten Verlauf, und was du währenddessen tippst, verwirft er. Seine einzige Frage ist die vor einem Konto einer anderen Organisation.

Das Relay setzt das Gespräch nur fort, wenn Claude Code so endete, wie `/ccam:switch` es verlangt hat. Das ist nicht der Fall, wenn du vorher `/exit` getippt oder beim Beenden Ctrl+C gedrückt hast, wenn ccam einen Hangup oder ein anderes Signal bekommen hat oder wenn das Terminal weg ist. Die Notiz bleibt dann liegen, und `ccam next --continue` setzt das Gespräch später fort. Eine Sitzung, die unter dem Relay einer älteren ccam-Version gestartet wurde, oder eine unbeaufsichtigte Sitzung (`-p`-Durchläufe und Hintergrundsitzungen) beendet der Hook nicht. Sie bekommt stattdessen die Meldung mit `/exit`. `claude remote-control` läuft ohne Relay.

### `auto_switch`

Mit `auto_switch = true` am Anfang von `config.toml` (Linux und macOS) übernimmt ccam den Wechsel selbst, wenn Claude Code eine interaktive Sitzung an einem Nutzungslimit anhält und ein anderes Konto derselben Art Spielraum hat: Der Hook des Plugins beendet Claude Code, und ccam setzt das Gespräch dort fort, so wie das [Relay](#relay) nach `/ccam:switch`. Die Funktion ist standardmäßig aus und experimentell. Wenn du sie einschaltest, kann das gegen die [Bedingungen deines Tarifs](/features/auto-switch#anthropic-s-terms) verstoßen. [Automatischer Kontowechsel](/features/auto-switch) erklärt, wie du sie einschaltest, wann sie eine Sitzung verschiebt, was ein Wechsel kostet, was sie nie tut und was die Bedingungen von Anthropic sagen.

## Am Limit erneut ausführen

`ccam next` ist für eine interaktive Sitzung gedacht, die angehalten hat. Ein nicht interaktiver Durchlauf, also `claude -p` in einem Skript oder einem geplanten Job, kann nicht auf dich warten. Mit `--fallback` vor dem Kontonamen wechselt ccam für ihn:

```sh
ccam --fallback work -p "fix the failing tests" --output-format json
ccam --fallback -p "summarise" < notes.txt
ccam run --fallback work -p "review the diff"
```

Ohne Kontonamen, wie in der zweiten Zeile, läuft der erste Versuch mit dem Konto des Ordners oder dem Standardkonto. `ccam run --fallback work` ist die Langform von `ccam --fallback work`.

```console
$ ccam --fallback personal -p "summarise" < notes.txt
ccam: personal reached its usage limit; running the command again as work
Summary: …
```

1. `--fallback` funktioniert nur zusammen mit `-p` oder `--print`. Sonst bricht ccam ab und verweist auf `ccam next --auto --continue`.
2. Standardeingabe aus einer Pipe liest ccam einmal, bis zu 10 MiB, und gibt sie jedem Versuch mit. Wie Claude Code wartet ccam höchstens 3 Sekunden darauf, dass sie beginnt (außer mit `--input-format stream-json`). Bleibt eine Pipe offen, sendet aber nichts, bekommt der Durchlauf keine Eingabe, und ccam vermerkt das auf der Standardfehlerausgabe.
3. ccam startet `claude` als Kindprozess statt mit `exec`, hält seine Standardausgabe zurück und reicht die Standardfehlerausgabe sofort durch.
4. Endet `claude` mit 0 oder schlägt es aus einem anderen Grund fehl, gibt ccam die zurückgehaltene Ausgabe und den Exit-Code unverändert weiter. Das gilt auch für einen Durchlauf, den ein Signal beendet hat (ein Exit-Code über 128): Er sollte aufhören und wird nicht wiederholt.
5. Ein Fehlschlag zählt als Nutzungslimit, wenn die Meldung von Claude Code das sagt (mit einer der Nutzungslimit-Meldungen, die der [Hook](#inside-claude-code) kennt, auch in einer Ausgabe mit `--output-format json` oder `stream-json`) oder wenn die Nutzung des Kontos sein 5-Stunden-, Wochen- oder `--model`-Fenster bei 100 % zeigt (ein Limit-Eintrag eingeschlossen).
6. Dann verwirft ccam die Ausgabe dieses Versuchs und führt denselben Befehl mit einem anderen angemeldeten Konto aus: zuerst mit dem, das `--auto` wählen würde ([wie das funktioniert](/docs/account-selection#choosing-by-usage)), danach mit Konten, deren Nutzung sich nicht abfragen lässt, in der Reihenfolge der Nummern (bei `use_priority = true` zuerst nach Priorität). Konten bei 100 % überspringt ccam, Konten mit API-Schlüssel versucht es nie, und jedes Konto kommt höchstens einmal an die Reihe.
7. Stehen `-c`, `--continue`, `-r` oder `--resume` unter den Argumenten, versucht ccam nur Konten derselben Verlaufsgruppe, damit sich das Gespräch finden lässt.
8. ccam versucht nur Konten derselben Organisation, wie bei `--auto` (`cross_org = true` hebt das auf).

Das nächste Konto wählt ccam nach denselben Regeln wie `--auto` (`auto_max_usage`, `auto_strategy`, das `--model`-Fenster). Ist kein Konto mehr übrig, gibt ccam die Ausgabe des letzten Versuchs aus, meldet, dass kein angemeldetes Konto mehr Spielraum hat, und beendet sich mit Code 75. Mit `--wait` vor dem Kontonamen (`ccam --fallback --wait=2h work -p …`) wartet es stattdessen, bis das erste Konto zurückgesetzt wird, und kann danach jedes Konto erneut versuchen. Dabei wartet es immer mindestens einmal, bevor es weitermacht, damit ein Konto, das gerade sein Limit erreicht hat, nicht sofort wieder läuft. Die Dauer begrenzt die gesamte Wartezeit des Durchlaufs, nicht jede einzelne Wartezeit. Schreibst du den Wert mit Leerzeichen (`--wait 30m`), lehnt ccam die Option mit demselben Hinweis ab wie bei `ccam next`. Ein führendes `--` vor den Argumenten für Claude Code funktioniert wie bei jedem Start (`ccam --fallback work -- -p …`). `ccam --dry-run --fallback work -p …` gibt den Befehl des ersten Versuchs aus.

Interaktive Sitzungen wechselt ccam nicht von selbst, außer du schaltest [`auto_switch`](/features/auto-switch) ein. Mit `ccam statusline install` ergänzt die Statuszeile den Hinweis `→ ccam next --auto --continue`, sobald die 5-Stunden- oder Wochennutzung 90 % erreicht, außer sie umschließt einen eigenen Statuszeilenbefehl von dir ([Nutzung aller Konten](/features/usage)).

## Sicherheit und Sonderfälle

- Konten ohne Anmeldung wählt ccam nie. Gibt es kein anderes angemeldetes Konto, bricht einfaches `ccam next` mit `no logged-in account other than <name>` ab.
- Mit `--continue` und ohne Gespräch im Ordner: `no account has a conversation in <folder> to continue`.
- Mit `--auto`, wenn die Organisationsregel kein Konto übrig lässt: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.
- Mit `--auto` und ohne angemeldetes Konto: `no logged-in account to pick`. Ist jedes Konto voll oder seine Nutzung unbekannt: `` no account with known usage and headroom (see `ccam usage`) ``. Beides endet mit Exit-Code 75.
- `--max-usage`, `--strategy`, `--wait` und `--cross-org` funktionieren nur mit `--auto`. Einen Wert außerhalb von 1 bis 100 oder eine unbekannte Strategie lehnt ccam ab.
- Ein Fork kopiert das Gespräch, nicht den übrigen Zustand des Kontos: Checkpoints aus `file-history/` des ursprünglichen Kontos kommen nur mit, wenn der Verlauf geteilt wird.
- `--auto` stellt auch mit `--dry-run` Netzwerkanfragen. Es liest dabei nur und schreibt nie Token-Dateien.
- Das gewählte Konto startet auf demselben Weg wie bei `ccam <name>`, daher gelten dieselben Prüfungen. Dazu gehört die Warnung, wenn in diesem Ordner schon eine andere Claude Code-Sitzung mit demselben Verlauf läuft.
- `last-used` schreibt ccam erst, wenn Claude Code tatsächlich startet. `--dry-run` lässt die Datei unverändert, ein Probelauf rückt die Reihenfolge also nicht weiter.
- `--fallback` hält die Standardausgabe zurück, bis ein Versuch endet. Eine gestreamte Ausgabe wie `--output-format stream-json` kommt deshalb am Ende in einem Stück an. Ein Client, der `stream-json`-Eingaben streamt und auf Antworten wartet, bevor er mehr sendet, kann `--fallback` nicht nutzen. Dateien, die der erste Versuch vor dem Limit geändert hat, bleiben geändert. Der nächste Versuch beginnt mit dem Prompt von vorn.

## Siehe auch

- [Wie ccam ein Konto wählt](/docs/account-selection)
- [Automatischer Kontowechsel](/features/auto-switch)
- [Nutzung aller Konten](/features/usage)
- [Zwischen Konten teilen](/features/share)
- [Was tun, wenn Claude Code sein Nutzungslimit erreicht](/guides/usage-limit-workflow)
