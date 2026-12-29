---
title: "Nutzung aller Konten"
description: "ccam usage zeigt die 5-Stunden-, Wochen- und Modelllimits aller Claude Code-Konten auf einmal, und ccam statusline bringt Konto und Nutzung in Claude Code."
updated: 2026-12-30
order: 3
translation: machine
sourceHash: "2df40c687862"
---

`ccam usage` zeigt für alle Konten auf einmal, wie viel von jedem Limit verbraucht ist: vom 5-Stunden-Limit, vom Wochenlimit und vom eigenen Wochenlimit jedes Modells (etwa Fable). Ruf den Befehl auf, bevor du eine lange Aufgabe beginnst oder wenn Claude Code meldet, dass ein Limit naht. So siehst du, welches Konto noch Spielraum hat. `ccam statusline` zeigt den Kontonamen und seine Nutzung in der Statuszeile von Claude Code, während du arbeitest. Für die Tokens und geschätzten Kosten hinter der Nutzung wertet `ccam ccusage` mit [ccusage](https://ccusage.com) die Gespräche aller Konten aus ([siehe unten](#tokens-and-costs-ccam-ccusage)).

## Verwendung

### Alle Konten auf einmal

```sh
ccam usage
ccam u
```

`ccam usage`, kurz `ccam u`, fragt alle Konten ab und zeigt, wie viel jedes von seinen Limits verbraucht hat. Der Befehl erwartet keine Argumente und akzeptiert `--dry-run`, weil er außer seinem eigenen Cache nichts ändert.

```console
$ ccam usage
 1 personal  9h 36m ago (cached)
   5-hour   ░░░░░░░░░░░░░░░░░░░░   0%
   Weekly   ██████████████░░░░░░  70%  resets in 2d 16h
   Fable    ██░░░░░░░░░░░░░░░░░░  12%  resets in 2d 16h
 2 work      just now (cached)
   5-hour   █████░░░░░░░░░░░░░░░  24%  resets in 2h 29m
   Weekly   ████████░░░░░░░░░░░░  41%  resets in 3d 11h
   Fable    ███████████░░░░░░░░░  55%  resets in 5d 2h
 3 side      access token expired; `ccam side` renews it when it starts
→ Most headroom: personal   (open it with ccam next --auto)
```

Jedes Konto bekommt eine Zeile mit Nummer, Name und dem Alter seiner Zahlen. `(cached)` heißt, dass die Zahlen aus einer gespeicherten Datei stammen und nicht vom Endpunkt. Darunter steht pro Limit eine Zeile mit einem Balken aus 20 Zellen, dem Prozentwert und der Zeit bis zum Reset des Zeitfensters: `5-hour`, `Weekly` (alle Modelle) und danach das eigene Wochenfenster jedes Modells, etwa `Fable`. Ein Fenster, das das Konto nicht hat, zeigt `-`. Ab 80 % wird ein Prozentwert gelb, bei 100 % rot. Im Terminal erscheint jedes Konto sofort mit `fetching…`, und seine Zeilen folgen, sobald es antwortet.

Hat Claude Code eine Anfrage abgelehnt, weil ein Fenster voll war, zeigt dieses Fenster bis zum Reset 100 %. Ausnahme: Eine Abfrage mindestens 5 Minuten nach dem Limit zeigt darin wieder Spielraum ([der Limit-Eintrag](#the-limit-record)).

Ein nicht angemeldetes Konto zeigt `not logged in → ccam login <name>`, ein API-Schlüssel-Konto `no limits (API)`. Um abgelaufene Anmeldungen geht es [weiter unten](#expired-logins).

Die letzte Zeile erscheint nur, wenn du mehr als ein Konto hast. Sie nennt das Konto, das [`ccam next --auto`](/features/next) öffnen würde, und folgt dabei fast denselben Regeln: `auto_max_usage`, `auto_strategy`, [Prioritäten](/docs/account-selection#priority) bei `use_priority = true`, die laufenden Sitzungen und die Organisation des zuletzt verwendeten Kontos. Ein Konto mit einem Fenster bei 100 % nennt sie nie ([Wie ccam ein Konto wählt](/docs/account-selection#choosing-by-usage)). Anders als `ccam next --auto` prüft sie die Anmeldung nicht und kann deshalb ein Konto nennen, dessen Anmeldung abgelaufen ist. Mit der Standardstrategie `headroom` lautet sie `→ Most headroom: <name>`. Mit `expiring`, `expiring-weekly` oder `balance` oder wenn eine Priorität die Wahl entschieden hat, nennt sie den Grund, etwa `→ next --auto picks personal: its 5-hour window resets first, in 1h 12m (40% of its 5 hours used)`. Wie du am Limit mit diesem Konto weiterarbeitest, steht unter [Am Limit weitermachen](/features/next) und [Automatischer Kontowechsel](/features/auto-switch).

### Die Zahlen beobachten

```sh
ccam usage --watch
ccam usage --watch=10
```

`--watch` zeichnet den Bericht alle 60 Sekunden neu, bis du Ctrl+C drückst, `--watch=10` alle 10 Sekunden. Ein Wert von 0 oder weniger bedeutet ebenfalls 60. Der Wert steht nach `=`: `--watch 10` lehnt ccam mit einem Hinweis ab.

### Konten mit Spielraum zuerst

```sh
ccam usage --usable-first
```

`--usable-first` listet zuerst die Konten mit Spielraum auf, dann die an einem Limit, angefangen bei dem, das am frühesten wieder nutzbar ist, und zuletzt die, deren Nutzung unbekannt ist. Ohne die Option stehen die Konten in der Reihenfolge ihrer Nummern.

Eine Wochenzeile endet mit `ahead of pace`, wenn das Konto mindestens 15 Punkte mehr von seiner Woche verbraucht hat, als dem bereits vergangenen Teil der Woche entspricht. Am ersten Tag der Woche erscheint der Hinweis nicht.

### Details und JSON

```sh
ccam usage -v
ccam usage --json
```

`-v` (`--verbose`) fügt unter jedem Konto eine Zeile `source:` hinzu. Sie sagt, woher die Zahlen stammen: vom Nutzungs-Endpunkt, von Claude Code, aus der Statuszeile, aus einer gespeicherten Datei oder aus dem Nutzungslimit, das Claude Code gemeldet hat. Überschreibt ein Limit-Eintrag die Zahlen, folgt eine Zeile wie `Weekly full: Claude Code reported the usage limit 1h 0m ago, so 100% until the reset`.

`--json` gibt die Berichte als JSON für Skripte aus: `name`, `slot`, `status`, `limits` (mit `credits`, wenn das Konto Nutzungsguthaben eingeschaltet hat), `source`, `at`, `error` sowie `limited` und `limited_windows`, wenn ein Limit-Eintrag Fenster auf 100 % setzt. Ohne Konten gibt der Befehl `[]` aus.

### Festlegen, woher die Zahlen kommen

```sh
ccam usage --source cache
ccam usage --source claude
ccam usage --no-cache
```

`--source` bestimmt, wie ccam an die Zahlen kommt:

- `live` fragt den Nutzungs-Endpunkt mit der Anmeldung des jeweiligen Kontos ab. Das ist der Standard, sofern `usage_source` in `config.toml` nichts anderes festlegt.
- `claude` lässt Claude Code die Nutzung abfragen, sodass ccam kein Token sendet ([siehe unten](#usage-from-claude-code-itself)).
- `cache` zeigt nur die gespeicherten Zahlen und stellt keine Netzwerkanfrage.

Jeden anderen Wert lehnt ccam mit `--source must be live, claude or cache` ab. Eine Abfrage, die jünger als 60 Sekunden ist, verwendet ccam wieder, statt neu zu fragen. `--no-cache` fragt trotzdem neu, außer bei einem Konto, das der Endpunkt nach zu vielen Anfragen zum Warten aufgefordert hat ([Woher die Zahlen kommen](#where-the-numbers-come-from)).

### Nutzung über Claude Code selbst

Mit `usage_source = "claude"` am Anfang von `config.toml` (vor dem ersten `[[group]]`, `[[profile]]` oder `[[folder]]`) oder mit `--source claude` liest ccam das Anmeldetoken überhaupt nicht. Stattdessen startet es für jedes Konto `claude -p --input-format stream-json --output-format stream-json --verbose --safe-mode --no-session-persistence` im Ordner des Kontos und schickt die Anfrage `get_usage` von Claude Code über die Standardeingabe (Claude Code 2.1.270 oder neuer). Claude Code fragt die Nutzung mit seiner eigenen Anmeldung ab und antwortet mit dem 5-Stunden-, dem Wochen- und den Modellfenstern.

`--safe-mode` verhindert, dass Hooks, MCP-Server und Plugins des Kontos starten, und Claude Code speichert keine Sitzung. Jedes Konto braucht einen Start von Claude Code (etwa eine Sekunde), daher ist diese Quelle langsamer als `live`. ccam fragt die Konten gleichzeitig ab, jedes mit einem Timeout von 20 Sekunden, und der 60-Sekunden-Cache gilt wie gewohnt.

Ist das Zugriffstoken einer Anmeldung abgelaufen oder läuft es in den nächsten 5 Minuten ab, bekommt die Abfrage 50 Sekunden. Claude Code erneuert das Token nämlich beim Start, und eine abgebrochene Erneuerung kann die Anmeldung kosten. Gibt ccam eine Abfrage auf, gibt es einer solchen Erneuerung noch 5 Sekunden und bittet Claude Code dann mit SIGTERM, sich zu beenden. Darauf wartet Claude Code noch 2 Sekunden auf eine begonnene Erneuerung (Windows kennt kein SIGTERM, dort wird der Prozess beendet).

Eine vollständig abgelaufene Anmeldung zeigt `` login expired → `ccam login <name>` ``, ohne dass ccam Claude Code startet. Claude Code kennzeichnet die Anfrage als experimentell. Antwortet es nicht mehr darauf, zeigt ccam die gespeicherten Zahlen, und `ccam doctor` meldet das Problem. Antwortet Claude Code, dass seine eigene Abfrage fehlgeschlagen ist, zeigt ccam die gespeicherten Zahlen mit `the usage endpoint gave Claude Code no usage (it may be refusing lookups for now)` und nicht etwa einen Tarif ohne Limits.

Mit `--dry-run` startet ccam Claude Code nicht, denn Claude Code schreibt in den Ordner des Kontos. Stattdessen zeigt ccam die gespeicherten Zahlen. `usage_source` akzeptiert `live` oder `claude`. `cache` gibt es nur als Wert von `--source`.

### Nutzung von einem anderen Computer

```sh
ccam usage --json | ssh laptop ccam usage import - --hold 10m
```

Wenn mehrere Computer dieselben Konten verwenden, kann einer von ihnen die Nutzung für alle abfragen. `ccam usage import` liest die Ausgabe von `ccam usage --json` aus einer Datei oder mit `-` aus der Standardeingabe und ordnet die Konten über E-Mail-Adresse und Organisation zu. Es wird keine Anmeldung gelesen oder gesendet. `--hold 10m` hält den empfangenden Computer 10 Minuten lang davon ab, diese Konten selbst abzufragen (höchstens eine Stunde); `--hold 0` hebt das auf. Eine Ausgabe, die älter als eine Stunde ist, lehnt ccam ab, und ein Limit, das Claude Code auf dem empfangenden Computer gemeldet hat, bleibt bestehen.

## Abgelaufene Anmeldungen

Ein Zugriffstoken gilt ein paar Stunden, und Claude Code erneuert es beim Start. `ccam usage` erneuert es nicht für dich, denn wenn ccam eine Anmeldung erneuert, während eine Claude Code-Sitzung sie nutzt, kann das die Sitzung abmelden. Ein Konto mit abgelaufenem Zugriffstoken zeigt ``access token expired; `ccam <name>` renews it when it starts``, über seinen gespeicherten Zahlen, falls es welche gibt. Starte es einmal mit `ccam <name>`, dann erneuert Claude Code das Token, oder gib `--refresh` an. Das [Dashboard](/features/dashboard) erneuert abgelaufene Tokens so wie `--refresh`. Eine Anmeldung kann auch vollständig ablaufen, wenn ihr Refresh-Token abläuft oder Claude Code sie löscht, nachdem der Server sie abgelehnt hat. Dann zeigt das Konto `` login expired → `ccam login <name>` `` und braucht eine neue Anmeldung.

```sh
ccam usage --refresh
```

`--refresh` erneuert abgelaufene Zugriffstokens. Eine Anmeldung im macOS-Schlüsselbund erneuert Claude Code, das ccam dafür kurz im Ordner des Kontos startet. Das funktioniert deshalb auch für laufende und importierte Konten und dauert meist ein paar Sekunden (höchstens 50). Jede andere Anmeldung erneuert ccam selbst, aber nur für Konten ohne laufende Claude Code-Sitzung, egal wie diese Sitzung gestartet wurde, und nie in einem importierten `~/.claude`. Das kann bis zu 30 Sekunden dauern ([Tokens erneuern](#renewing-tokens)). Mit `--dry-run` lässt sich die Option nicht kombinieren, weil sie Anmeldetokens neu schreibt: `--dry-run cannot be combined with --refresh, which rewrites login tokens`.

## Nutzung in der Statuszeile

```sh
ccam statusline install
```

Danach zeigt Claude Code den Kontonamen und seine Nutzung in der Statuszeile, zum Beispiel:

```text
[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h
```

Jedes Fenster hat einen Balken aus 8 Zellen, der in Achteln einer Zelle gefüllt wird, dann seinen Prozentwert und nach `↻` die Zeit bis zum Reset (`42m`, `1h52m`, `4d3h`). Balken und Prozentwert sind unter 70 % grün, ab 70 % gelb und ab 90 % rot; ist `NO_COLOR` gesetzt, haben sie keine Farbe. `Fable` ist das Fable-Wochenlimit des Kontos. Es stammt aus den Zahlen, die ccam für das Konto gespeichert hat (die Statuszeile fragt den Nutzungsendpunkt nie ab), und erscheint nur, wenn diese Zahlen es enthalten und sein Reset noch nicht vorbei ist. ccam dimmt es, wenn die Zahlen älter als eine Stunde sind, außer der [Limit-Eintrag](#the-limit-record) hält es bei 100 %. Unter `NO_COLOR` bleibt das Dimmen bestehen, damit eine alte Zahl nicht aktuell aussieht. Ab 90 % schlägt die Zeile außerdem `→ ccam next --auto --continue` vor, außer sie umschließt einen eigenen Statuszeilenbefehl von dir. Hat ein Konto schon einen Statuszeilenbefehl, behält ccam ihn und stellt den Kontonamen voran. Die Statuszeile speichert außerdem ihre Zahlen, und `ccam usage` greift darauf zurück, wenn der Endpunkt nicht antwortet ([der Statuszeilen-Sammler](#the-status-line-collector)).

`ccam statusline install` hat keine Optionen. Er schreibt den Befehl `ccam statusline` in die `settings.json` jedes Kontos. Dieser Befehl liest das Statuszeilen-JSON von Claude Code aus der Standardeingabe, und seine einzige Option ist `--wrap <command>`: ein vorhandener Statuszeilenbefehl, vor dessen erste Ausgabezeile ccam den Kontonamen setzt. Beide lehnen `--dry-run` mit `` --dry-run is not supported by `ccam statusline`; nothing was changed `` ab.

## Tokens und Kosten: `ccam ccusage`

`ccam usage` zeigt, wie viel ein Konto von jedem Limit verbraucht hat. [ccusage](https://ccusage.com) zählt dagegen die Tokens und geschätzten Kosten in den Gesprächsprotokollen von Claude Code. Für sich allein sucht ccusage diese Protokolle nur in `~/.claude` und `~/.config/claude` (oder in den Ordnern, die `CLAUDE_CONFIG_DIR` nennt). Von den ccam-Konten sieht ccusage also nur eines, das direkt unter `~/.claude` importiert wurde. `ccam ccusage` setzt `CLAUDE_CONFIG_DIR` auf die Ordner aller Konten, die Gespräche haben, und startet dann ccusage. So erfasst ein einziger Bericht alle Konten:

```sh
ccam ccusage
ccam ccusage daily --breakdown
ccam ccusage claude monthly --json
```

`ccam ccusage` allein gibt den Tagesbericht von ccusage über alle Konten aus. ccam liest zuerst seine eigenen Optionen. Ab dem ersten anderen Argument geht alles so an ccusage, wie du es getippt hast. `daily --breakdown` ergänzt die Kosten pro Modell, und `claude monthly --json` zeigt nur Claude Code, nach Monaten und als JSON. `ccam ccusage -- --help` zeigt die Hilfe von ccusage selbst. Das einzige Argument, das ccam verändern kann, ist `--config`, für `bun x` und `npx` (siehe unten).

```sh
ccam ccusage -a work blocks --active
ccam ccusage -a work,side weekly
```

`-a` (`--account`) beschränkt den Bericht auf die Konten, die du nennst, mit Namen oder Nummer, durch Kommas getrennt oder mehrfach angegeben. `blocks --active` zeigt den aktuellen 5-Stunden-Block, und den hat jedes Konto für sich. Nenne dafür also ein einziges Konto.

Liegt Bun im `PATH`, führt ccam `bun x --bun ccusage` aus: Bun führt das `ccusage` aus, das du installiert hast, oder lädt es von npm, ohne Node.js zu starten. Ohne Bun führt ccam `ccusage` aus, wenn es installiert ist, sonst `npx ccusage@latest`, das es herunterlädt. Bun und `npx` starten im eigenen Ordner von ccam (`~/.local/state/ccam/ccusage`) und nicht in dem Ordner, in dem du gerade bist. So kann ein Projekt dort nicht über sein `node_modules/.bin`, ein `bin` in seiner `package.json` oder eine Registry in seiner `.npmrc` bestimmen, was ausgeführt wird. `ccam --dry-run ccusage` gibt den Befehl samt `cd` in diesen Ordner aus, statt ihn auszuführen. Ist keines der drei verfügbar, rät ccam dir, Node.js, Bun oder ccusage zu installieren. Unter Linux und macOS tritt ccusage an die Stelle von ccam. Unter Windows wartet ccam auf ccusage und endet mit dessen Exit-Code. Unter WSL überspringt ccam ein `ccusage`, `bun` oder `npx` auf einem Windows-Laufwerk, denn das liefe als Windows-Programm ohne Zugriff auf die Kontoordner. Steht dort ein `ccusage` von Windows an erster Stelle, startet ccam das unter Linux installierte oder lässt Bun eines holen.

- Der Bericht umfasst die Konten, deren Ordner Gespräche enthalten (einen Ordner `projects`). Ein Gespräch, das mehrere Konten über eine Gruppe teilen, zählt nur einmal.
- Mit `-a` bringt ein Konto, das seinen Verlauf über eine Gruppe teilt, die Gespräche der ganzen Gruppe mit, und ccam sagt, von welchen Konten: `ccam: work shares its conversation history with personal, so the report counts their conversations too`.
- ccusage erfasst auch andere Coding-Tools, die es findet, etwa Codex, sofern du keines davon nennst: `ccam ccusage claude daily` zeigt nur Claude Code.
- Während ccam es ausführt, liest ccusage seine Einstellungen (`ccusage.json`) nur aus `./.ccusage` und den Kontoordnern. Mit `--config` nennst du eine andere Datei: `ccam ccusage daily --config ~/.config/claude/ccusage.json`. Weil Bun und `npx` im Ordner von ccam starten, übergibt ccam ihnen `./.ccusage/ccusage.json` mit `--config`, wenn diese Datei existiert und du keine nennst, und macht aus einem relativen `--config` einen vollständigen Pfad. Andere relative Pfade, etwa `--pi-path`, sucht ccusage dann im Ordner von ccam. Gib sie deshalb vollständig an.
- ccusage würde einen Ordner, dessen Pfad ein Komma enthält, als zwei Ordner lesen. ccam lehnt ihn deshalb ab und nennt das Konto. Lass dieses Konto mit `-a` weg.
- `ccusage` ist ein ccam-Befehl, deshalb startet ein Konto namens ccusage nur mit `ccam run ccusage`. `ccam doctor` weist darauf hin.

## Tokens pro Prompt: `ccam tokens`

```sh
ccam tokens
ccam tokens --hours 72 --limit 0
ccam tokens -a work --json
```

`ccam tokens` zählt die Tokens, die in den letzten 24 Stunden gesendet und empfangen wurden, zuerst je Konto und dann für jeden der letzten 25 Prompts, aus den Gesprächen auf diesem Computer. `--hours` blickt weiter zurück, `--limit` legt fest, wie viele Prompts es auflistet (0 für nur die Summen), und `-a` beschränkt die Ausgabe auf ein Konto. Es zeigt Zahlen, Zeiten, Modelle und die Namen von Projektordnern, nie den Text eines Prompts oder einer Antwort. Es braucht kein weiteres Programm; für Berichte nach Tag, Woche oder Monat nimmst du `ccam ccusage`. Der [Tab Tokens](/features/dashboard#the-tokens-tab) des Dashboards zeigt die Tokens pro Stunde und pro Tag, damit du den Verlauf über die Zeit siehst.

`COST` ist, was die Tokens in US-Dollar zu den Listenpreisen der Claude API kosten, Anfrage für Anfrage: Eingabe, Cache-Lesezugriffe, Cache-Schreibzugriffe und Ausgabe zum Preis des Modells, das geantwortet hat. Das ist eine Schätzung zum Vergleichen; ein Abo wird danach nicht abgerechnet. Ein `+` hinter dem Betrag bedeutet, dass Anfragen an ein Modell fehlen, dessen Preis ccam nicht kennt, und `-`, dass es alle sind. Die Preise werden mit ccam ausgeliefert, daher bringt `ccam update` die Preise neuer Modelle.

Teilen Konten ihren Verlauf, richtet sich ccam nach dem Konto, das Claude Code in das Gespräch geschrieben hat, und nach seiner eigenen Notiz zu jedem Gespräch, das es verschoben hat. Anfragen, bei denen keine von beiden das Konto nennt, stehen als `?` in der Liste. Ein Gespräch, das du von Hand mit einem anderen Konto fortsetzt, zählt weiterhin für das Konto, mit dem es begonnen hat.

## So funktioniert es

### Woher die Zahlen kommen

Die Zahlen kommen aus drei Quellen:

- Vom Nutzungs-Endpunkt von Anthropic, `GET https://api.anthropic.com/api/oauth/usage`, den ccam mit der eigenen Anmeldung jedes Kontos aufruft. Er ist nicht öffentlich dokumentiert und kann sich ändern. `ccam doctor` meldet es, wenn sich sein Format ändert.
- Aus den Werten, die Claude Code an seinen Statuszeilenbefehl übergibt und die `ccam statusline` speichert.
- Aus der Abfrage durch Claude Code selbst, mit `usage_source = "claude"` ([siehe oben](#usage-from-claude-code-itself)).

ccam fragt alle Konten gleichzeitig ab, jedes in einer eigenen Abfrage, und zeichnet die Zeilen eines Kontos neu, sobald es antwortet. Der Verbindungsaufbau darf 2 Sekunden dauern, und jedes Konto bekommt insgesamt 3 Sekunden. Ein Konto, das fehlschlägt oder nicht rechtzeitig antwortet, zeigt seine gespeicherten Zahlen, sodass ein langsames Konto nie die anderen aufhält. ccam folgt keinen Weiterleitungen, weil eine Weiterleitung das Token an eine andere Stelle schicken würde, und liest höchstens 1 MB einer Antwort.

<!-- motion:usage-fetch -->

`personal` und `work` antworten rechtzeitig und zeigen aktuelle Zahlen. `side` braucht länger als 3 Sekunden, deshalb zeigt ccam stattdessen seine gespeicherten Zahlen. Dann zeichnet ccam einen Block pro Konto und wählt das Konto, das in der letzten Zeile steht.

Für jedes Konto prüft ccam der Reihe nach:

<!-- motion:usage-cache -->

1. Mit `--source cache` nimmt ccam direkt die gespeicherten Zahlen.
2. Ohne `--no-cache` verwendet ccam ein Live-Ergebnis in `~/.local/state/ccam/usage/<name>.json`, das vor weniger als 60 Sekunden gemessen wurde. Dabei rechnet ccam mit der aktuellen Uhrzeit: Ein Fenster, das seitdem zurückgesetzt wurde, zeigt 0 %, und eine Datei mit einem Datum in der Zukunft gilt nicht als frisch. Rufst du `ccam usage` zweimal hintereinander auf, kostet das also nur eine Anfrage pro Konto.
3. ccam liest die Anmeldung aus `.credentials.json` (oder dem macOS-Schlüsselbund), ohne sie zu ändern, und davon nur den Teil `claudeAiOauth`. Ohne Abo-Anmeldung lautet das Ergebnis `not logged in` oder, wenn `.claude.json` einen API-Schlüssel enthält, `no limits (API)`. Eine Anmeldung, deren Refresh-Token abgelaufen ist oder die Claude Code gelöscht hat, zeigt `` login expired → `ccam login <name>` ``, und ccam fragt sie nicht ab.
4. Ein abgelaufenes Zugriffstoken verwendet ccam nicht. Ohne `--refresh` zeigt das Konto seine gespeicherten Zahlen mit ``access token expired; `ccam <name>` renews it when it starts``.
5. Sonst ruft ccam den Endpunkt auf. Ein 401 oder 403 zählt als abgelaufene Anmeldung (`login expired: authentication failed (401)`), jeder andere Status oder eine unlesbare Antwort als Fehler. In beiden Fällen zeigt ccam die gespeicherten Zahlen. Eine mit Ctrl+C abgebrochene Abfrage meldet `cancelled`. Ein 429 bedeutet, dass der Endpunkt zu viele Anfragen für dieses Konto bekommen hat: ccam schreibt `<name>.pause` mit dem Zeitpunkt der nächsten Anfrage (`Retry-After`, sonst 5 Minuten, höchstens eine Stunde), zeigt die gespeicherten Zahlen mit `rate limited by the usage endpoint; asking again after 15:10` und ruft den Endpunkt für dieses Konto bis dahin nicht auf, auch nicht mit `--no-cache`. Sofort neu zu fragen würde das Ratenlimit nur verlängern.
6. Eine gültige Antwort schreibt ccam mit dem Messzeitpunkt nach `<name>.json`.

Für gespeicherte Zahlen nimmt ccam die neueste gespeicherte Abfrage (`<name>.json` oder `<name>.claude.json` aus den Abfragen über Claude Code). Wurde `<name>.statusline.json` danach geschrieben, legt ccam das 5-Stunden- und das Wochenfenster der Statuszeile darüber. Die Modellfenster kennt die Statuszeile nicht. Sie bleiben so, wie die Abfrage sie gespeichert hat. Ein Fenster, das seit dem Speichern zurückgesetzt wurde, zeigt 0 %, weil der alte Prozentwert nicht mehr gilt. Deshalb zeigt `personal` im Beispiel `0%` ohne Zeit bis zum Reset.

Der Endpunkt kennt zwei Antwortformate. Das neuere hat ein Array `limits` mit den Einträgen `session` (5 Stunden), `weekly_all` und `weekly_scoped` (pro Modell). Das ältere hat die Objekte `five_hour`, `seven_day`, `seven_day_opus` und `seven_day_sonnet`. ccam liest beide: Das Array `limits` hat Vorrang, und die alten Objekte ergänzen, was es nicht abdeckt. Eine Antwort ganz ohne Limits meldet ccam als geändertes Format, und `ccam doctor` weist dich darauf hin.

### Der Limit-Eintrag

Bricht Claude Code eine Antwort an einem Nutzungslimit ab, liest der Hook des [ccam-Plugins](/docs/install#claude-code-plugin) die abgelehnte Anfrage aus dem Gespräch: welches Fenster voll war (5 Stunden, Woche, Opus, Sonnet oder Fable) und wann es zurückgesetzt wird. Das schreibt er nach `~/.local/state/ccam/usage/<name>.limit.json`. ccam legt diesen Eintrag über alles, was es aus anderen Quellen weiß: Jedes Fenster darin zählt bis zu seinem Reset als 100 %, egal wie alt oder niedrig die gespeicherten Zahlen sind. So wählen `ccam next --auto`, `ccam pick`, `--fallback` und [`auto_switch`](/features/auto-switch) das Konto bis dahin nicht wieder.

Ein Limit kann auch früher enden als angekündigt, zum Beispiel wenn du einen Limit-Reset einlöst (`/limit-reset` in Claude Code). Deshalb hat eine Abfrage des Nutzungs-Endpunkts, ob durch ccam oder durch Claude Code, für ein Fenster Vorrang vor dem Eintrag, wenn sie mindestens 5 Minuten nach dem Limit stattfand und das Fenster unter 100 % zeigt. Die Statuszeile zählt dabei nicht. Die 5 Minuten verhindern, dass ccam ein gerade abgelehntes Konto anhand von Zahlen wieder wählt, die das Limit noch nicht zeigen.

Weiß ccam sonst nichts, zeigt das Konto allein den Eintrag (`source: the usage limit Claude Code reported` mit `-v`). Für unbeaufsichtigte Sitzungen (`-p`-Durchläufe und Hintergrundsitzungen) schreibt der Hook keinen Eintrag. `ccam agent` hält die Limits, an die seine eigenen Durchläufe stoßen, aber selbst fest. Auch wenn eine Organisation die Nutzung sperrt (zum Beispiel, weil ihr Kontingent aufgebraucht ist oder das Limit einer Gruppe bei 0 $ liegt), schreibt der Hook keinen Eintrag, denn die Admins können diese Sperre jederzeit aufheben. `ccam login` bei einem anderen Claude-Konto verwirft den Eintrag, und wenn du die Datei löschst, ist er ebenfalls weg.

### Tokens erneuern

Refresh-Tokens rotieren: Wer eines erneuert, bekommt ein neues Refresh-Token, und das alte wird ungültig. Würde ccam die Anmeldung erneuern, während Claude Code mit demselben Konto läuft, wäre diese Sitzung danach abgemeldet. Deshalb liest `ccam usage` Tokens nur und schreibt sie nie, außer du gibst `--refresh` an.

ccam schreibt nie in den macOS-Schlüsselbund. Bei einer abgelaufenen Anmeldung dort startet es Claude Code im Ordner des Kontos mit der [oben](#usage-from-claude-code-itself) beschriebenen Anfrage: Claude Code erneuert die Anmeldung beim Start unter seinen eigenen Sperren, sodass laufende Sitzungen des Kontos angemeldet bleiben. Danach fragt ccam den Nutzungs-Endpunkt mit dem erneuerten Token ab. Es läuft immer nur eine Erneuerung einer Anmeldung, und `ccam rename`, `remove` und `logout` brechen währenddessen ab. Nach Ctrl+C bekommt eine bereits begonnene Erneuerung noch 5 Sekunden, bevor ccam Claude Code bittet, sich zu beenden. Ist die Anmeldung danach noch abgelaufen, zeigt das Konto `token not renewed: still expired after running Claude Code`.

Bei einer Anmeldung in `.credentials.json` geht ccam so vor:

1. ccam lehnt Konten ab, die mit `ccam import` an Ort und Stelle registriert wurden, denn einfaches `claude` kann diese Anmeldung nutzen, ohne dass ccam davon weiß.
2. Es nimmt eine Sperrdatei, `~/.local/state/ccam/locks/profile-<name>.refresh.lock`, damit nie zwei ccam-Prozesse dasselbe Token erneuern. Solange ein anderer Prozess sie hält, zeigt das Konto `token not renewed: another ccam process is using this login right now (a refresh, rename, remove or logout)`. `ccam rename`, `remove` und `logout` nehmen die Sperre ebenfalls und brechen ab, solange eine Erneuerung läuft.
3. Unter der Sperre bricht ccam ab, wenn eine Sitzung des Kontos läuft, egal wie sie gestartet wurde: über ccam, mit einfachem `claude`, aus einer IDE oder als Hintergrundsitzung samt dem Daemon dahinter, der die Anmeldung selbst erneuert. Hat ein anderer Prozess das Token schon erneuert, lässt es die Anfrage aus.
4. Solange Claude Code seine eigenen Erneuerungssperren im Kontoordner hält (`.oauth_refresh.lock`, `<folder>.lock`), sendet ccam nichts: Dann erneuert Claude Code diese Anmeldung gerade selbst.
5. ccam sendet das Refresh-Token an den Token-Endpunkt und wartet bis zu 30 Sekunden auf die Antwort, so lange, wie Claude Code seinen eigenen Erneuerungen Zeit gibt. Eine gesendete Anfrage bricht ccam nie ab, auch nicht bei Ctrl+C: Der Server hat das Refresh-Token vielleicht schon rotiert, und nur seine Antwort enthält die neue Anmeldung. Ctrl+C oder ein Hangup beendet die übrigen Abfragen, und ccam beendet sich (nach Ctrl+C mit 130), sobald die Antwort gespeichert ist.
6. ccam speichert unter der Schreibsperre von Claude Code (`.storage-write.lock`) und ändert nur die Token-Felder von `.credentials.json` in ihrem dann aktuellen Stand. Was Claude Code inzwischen geschrieben hat (etwa eine MCP-Anmeldung), bleibt erhalten, ebenso eine Anmeldung, die Claude Code inzwischen erneuert hat. Eine Abmeldung macht ccam nie rückgängig. Nennt die Antwort die Lebensdauer des neuen Refresh-Tokens, speichert ccam sie wie Claude Code als `refreshTokenExpiresAt`.

Klappt eine Erneuerung nicht, steht der Grund in der Kontozeile oder über den gespeicherten Zahlen, zum Beispiel `token not renewed: a session is running`. Wurde eine Anfrage gesendet, konnte ccam die Antwort aber nicht verwenden oder speichern, steht dort `login may be lost: …`, zusammen mit dem Rat, `ccam login <name>` auszuführen, falls Claude Code dich danach zur Anmeldung auffordert.

### Der Statuszeilen-Sammler

Claude Code führt den Statuszeilenbefehl aus und übergibt ihm per Pipe ein JSON-Dokument. ccam liest daraus den Modellnamen und `rate_limits`:

<!-- motion:usage-statusline -->

1. ccam erkennt das Konto an `CCAM_PROFILE`, das ccam beim Start von Claude Code setzt, oder sonst, indem es `CLAUDE_CONFIG_DIR` mit den Kontoordnern vergleicht.
2. ccam liest `rate_limits.five_hour` und `rate_limits.seven_day`. Bei API-Schlüssel-Konten oder vor der ersten Antwort der Sitzung enthält das JSON keine Ratenlimits. Dann speichert ccam nichts.
3. ccam schreibt `~/.local/state/ccam/usage/<name>.statusline.json`. `ccam usage` verwendet die Datei, wenn der Endpunkt nicht antwortet.
4. ccam gibt `[name] model  5h <bar> N% ↻<left>  7d <bar> N% ↻<left>` aus. Das Modell entfällt, wenn es unbekannt ist, und ein Fenster entfällt, wenn seine Nutzung unbekannt ist. Danach folgt `Fable <bar> N% ↻<left>`, wenn die gespeicherten Zahlen dieses Fenster haben (mit einem Reset, der noch nicht vorbei ist). Der Teil mit `↻` entfällt, wenn ein Fenster keinen bekannten Reset in der Zukunft hat. Mit `--wrap` führt es deinen Befehl über `sh -c` mit derselben Eingabe aus und gibt dessen Ausgabe so aus, wie Claude Code eine Statuszeile zeigt: jede nicht leere Zeile, mit `[name]` vor der ersten. Schlägt der Befehl fehl, erscheint nur der Kontoname. Unter Windows führt ccam den Befehl so aus wie Claude Code: mit Git Bash, wenn es installiert ist, sonst mit PowerShell.
5. Liegt die 5-Stunden- oder Wochennutzung bei 90 % oder mehr und gibt es ein weiteres Konto, zeigt eine zweite Zeile darunter `→ ccam next --auto --continue`, zum Beispiel `[work] Opus  5h ███████▌ 93% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`. Die Ausgabe eines umschlossenen Befehls bekommt keinen solchen Hinweis.

Der umschlossene Befehl hat kein eigenes Zeitlimit: Claude Code gibt einem Statuszeilenbefehl 10 Minuten und bricht ihn ab, sobald eine neuere Aktualisierung beginnt. Ein langsamer Befehl verhält sich also so wie ohne ccam. Beendet Claude Code ccam, endet auch der Befehl (unter Linux und macOS samt allen Prozessen, die er gestartet hat).

`ccam statusline install` schreibt `statusLine` in die `settings.json` jedes Kontos und behält die übrigen Schlüssel des Objekts, etwa `padding`, `refreshInterval` und `hideVimModeIndicator`. Hat ein Konto schon einen Statuszeilenbefehl, behält ccam ihn als `--wrap '<old command>'` bei, unter Windows als `--wrap-base64 <base64>`, das in keiner der beiden Shells Anführungszeichen braucht. Führt die Statuszeile schon ccam aus (aus einem anderen Pfad oder so in Anführungszeichen, wie eine ältere Version sie geschrieben hat), ersetzt ccam sie, statt sie zu umschließen, und behält den Befehl, den sie umschließt.

Unter Windows schreibt ccam den Pfad zu ccam mit Schrägstrichen und `~` für den Home-Ordner (`~/.local/bin/ccam.exe statusline`). Das verstehen Git Bash und PowerShell gleichermaßen. Einen Pfad, der Anführungszeichen braucht, setzt ccam vollständig so in Anführungszeichen, wie es die Shell von Claude Code erwartet: `'…'` für Git Bash, `& '…'` für PowerShell. Eine über eine Gruppe geteilte `settings.json` schreibt ccam einmal über ihren Link, sodass jedes Konto der Gruppe die Einstellung bekommt. Ein erneuter Aufruf gibt `(already set)` für Dateien aus, die ccam schon verwenden.

## Sicherheit und Sonderfälle

- `ccam usage` ändert nie eine Token-Datei, außer du gibst `--refresh` an. Ist ein Zugriffstoken abgelaufen, starte das Konto einmal mit `ccam <name>`, dann erneuert Claude Code es. Eine vollständig abgelaufene Anmeldung braucht `ccam login <name>`.
- `--refresh` fasst nie die Anmeldedatei eines laufenden Kontos an (auch nicht, wenn Claude Code ohne ccam gestartet wurde) und nie die eines importierten Kontos. Anmeldungen im Schlüsselbund überlässt es Claude Code. Eine abgelehnte Erneuerung zeigt die gespeicherten Zahlen und den Grund (`token not renewed: …`).
- Der Nutzungs-Endpunkt ist nicht öffentlich dokumentiert und kann sich ändern. Passiert das, siehst du weiterhin gespeicherte Zahlen, und `ccam doctor` meldet die Formatänderung.
- Gibt es weder gespeicherte Zahlen noch eine Antwort, zeigt die Kontozeile `lookup failed:` und den Grund, zum Beispiel `no saved usage` mit `--source cache`.
- Die Cache-Dateien enthalten nur Prozentwerte und Reset-Zeiten, nie Tokens.

## Siehe auch

- [Wie ccam ein Konto wählt](/docs/account-selection)
- [Am Limit weitermachen](/features/next)
- [Automatischer Kontowechsel](/features/auto-switch)
- [Was tun, wenn Claude Code sein Nutzungslimit erreicht](/guides/usage-limit-workflow)
- [Befehlsreferenz](/docs/commands)
