---
title: "Befehlsreferenz"
metaTitle: "ccam-Befehlsreferenz"
description: "Alle Befehle und Optionen von ccam, von ccam add und ccam <name> bis zu ccam usage, ccam next und ccam doctor."
updated: 2026-12-30
order: 5
translation: machine
sourceHash: "ca733840b25d"
---

Setze `--dry-run` vor einen Befehl, um zu sehen, was er tun würde, ohne dass er es tut, zum Beispiel `ccam --dry-run work`. Das geht beim Starten von Claude Code (`ccam <name>`, `ccam run`, `ccam next`, `ccam agent`, `ccam attach`, `ccam ccusage`) und bei `group`, `migrate`, `folder`, `shortcut`, `pick`, `config`, `update`, `uninstall` und `doctor --fix`. Befehle, die nur lesen, etwa `list`, `usage`, `share` und `ext`, nehmen die Option an und ändern ohnehin nichts. Alle übrigen lehnen sie ab und laufen dann gar nicht, auch `group rename`.

<!-- commands -->

## Konten hinzufügen und entfernen

- `ccam add` öffnet den Assistenten: Name, Anmeldung, Gruppen und Kurzbefehl.
- `ccam add work --group default --group team` fügt `work` ohne Assistenten hinzu und nimmt es in beide Gruppen auf.
- `ccam add side --shortcut ccside` legt zusätzlich den Befehl `ccside` an, der `side` startet.
- `ccam add ci --no-login` legt `ci` an, ohne dich anzumelden. Die Anmeldung holst du später mit `ccam login ci` nach.
- `ccam add gw --api --base-url https://llm.example.com --auth bearer --key-from env:GW_KEY` fügt ein Konto hinzu, das statt einer Claude-Anmeldung einen API-Schlüssel verwendet. ccam liest den Schlüssel bei jedem Start und speichert ihn nie ([API-Schlüssel-Konten](/features/api)).
- `ccam add ci --token-from env:CLAUDE_TOKEN_CI` fügt ein Konto hinzu, das sich mit einem Token von `claude setup-token` anmeldet. ccam liest es bei jedem Start auf dieselbe Weise ([Setup-Token-Konten](/features/api#setup-token-accounts)).
- `ccam login --expired` meldet nacheinander jedes Konto neu an, dessen Anmeldung nicht mehr funktioniert, auch solche, die Claude Code gelöscht hat.
- `ccam logout side` meldet `side` ab und fragt vorher nach, wenn dabei auch Anmeldungen bei MCP-Servern wegfallen.
- `ccam rename work job` benennt `work` in `job` um. Unter macOS behält der Ordner seinen Namen, weil der Schlüsselbund die Anmeldung unter dem Pfad des Ordners speichert.
- `ccam remove side` fragt nach, meldet ein verwaltetes Konto ab (eines, dessen Ordner ccam angelegt hat, im Gegensatz zu einem mit `ccam import` registrierten), sofern kein anderes Konto dieselbe Anmeldung verwendet, und verschiebt seinen Ordner nach `~/.local/share/ccam/trash`. Ein importiertes Konto wird beim Entfernen aus seinen Gruppen genommen und behält in seinem Ordner eine Kopie jedes geteilten Elements.
- `ccam import ~/.claude-old --name old` registriert einen vorhandenen Ordner als `old`, und zwar dort, wo er liegt. ccam verschiebt oder kopiert nie eine Anmeldung.

`ccam import` ohne Ordner sucht nach `~/.claude` und `~/.claude-*` und fragt bei jedem Fund nach. Klappt es bei einem Ordner nicht, meldet ccam `Skipped <path>: <reason>` und registriert die übrigen. Ist der Name eines Ordners schon vergeben, importiere diesen Ordner einzeln mit `ccam import <folder> --name <name>`.

`ccam rename`, `ccam remove` und die `ccam group`-Befehle ändern kein Konto, solange Claude Code mit diesem Konto läuft, egal wie es gestartet wurde (auch Hintergrundsitzungen zählen). Beende zuerst die Sitzung. Ebenso lehnen sie ab, solange eine Gruppenänderung nicht abgeschlossen ist: ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.

`ccam list --json` gibt alle Konten aus, jeweils mit Nummer, Kurzbefehl, E-Mail-Adresse und Ordner. Das Array `groups` listet die Gruppen des Kontos auf, und das Objekt `share` ordnet jedem Element (`mcp`, `settings`, `memory`, `extensions`, `history`) die Gruppe zu, aus der es kommt, oder `local`.

## Claude Code starten

`ccam <name|number> [arguments]` startet Claude Code mit diesem Konto. ccam wertet die Argumente nach dem Namen nicht aus, sondern gibt sie in derselben Reihenfolge an `claude` weiter. Standardeingabe, Exit-Code und Signale verhalten sich genau wie bei `claude` selbst. Ein `--` nach dem Namen ist optional.

`ccam` mit Argumenten, aber ohne Kontonamen, etwa `ccam -p "summarise"`, verwendet das Konto, das für den aktuellen Ordner festgelegt ist, sonst das Standardkonto:

- `ccam folder work ~/code/company` legt `work` als Konto für `~/code/company` und alle Unterordner fest.
- `ccam folder` listet diese Ordner auf und zeigt, welches Konto im aktuellen Ordner gilt.
- `ccam folder --remove ~/code/company` entfernt den Eintrag für diesen Ordner.
- `ccam use work` macht `work` zum Standardkonto.

`--fallback` vor dem Kontonamen, wie in `ccam --fallback work -p "fix the tests"`, ist für Durchläufe mit `-p`/`--print` gedacht. Erreicht das Konto sein Nutzungslimit, führt ccam denselben Befehl erneut mit dem angemeldeten Konto aus, das den meisten Spielraum hat, und gibt nur die Ausgabe des Durchlaufs aus, der zu Ende gelaufen ist. Siehe [Konten nach Ordner](/features/folder) und [Am Limit erneut ausführen](/features/next#run-again-at-the-limit).

`--no-auto-switch` vor dem Kontonamen, wie in `ccam --no-auto-switch work`, hält diese Sitzung an einem Nutzungslimit in ihrem Konto, während `auto_switch = true` die anderen verschiebt. Siehe [Eine Sitzung in ihrem Konto halten](/features/auto-switch#keep-one-session-on-its-account).

Ein Kurzbefehl wie `ccwork` startet sein Konto auf dieselbe Weise: `ccwork --resume` tut dasselbe wie `ccam work --resume`. Siehe [Kurzbefehle](/docs/commands#shortcuts) weiter unten.

## Kurzbefehle

- `ccam shortcut work ccwork` legt den Kurzbefehl `ccwork` für `work` an oder benennt den vorhandenen um.
- `ccam shortcut work` zeigt ihn an.
- `ccam shortcut work --remove` löscht ihn.

Ein Kurzbefehl ist ein Befehl mit einem Namen deiner Wahl, der Claude Code mit einem bestimmten Konto startet. Wie `ccam work` gibt er jedes Argument unverändert an Claude Code weiter, sodass `ccwork --resume` und `ccwork -p "hi"` wie erwartet funktionieren. Technisch ist er ein Link auf ccam in `~/.local/bin`.

Kurzbefehle sind optional. Der Assistent von `ccam add` fragt, ob du einen anlegen willst, `ccam add <name> --shortcut <command>` legt einen ohne Nachfrage an, und `ccam list` zeigt den Kurzbefehl jedes Kontos oder `-`, wenn es keinen hat.

Namen bestehen aus den Zeichen a-z, 0-9, `.`, `-` und `_`. Ein Name darf weder ein ccam-Befehl noch der Kurzbefehl eines anderen Kontos noch der Name eines anderen Programms in deinem `PATH` sein, und auch keine Datei in `~/.local/bin`, die ccam nicht angelegt hat, etwa deine eigene Kopie von ccam oder ein Link darauf. Steht in `config.toml` ein von Hand eingetragener Kurzbefehl, der gegen diese Regeln verstößt, `claude` oder `ccam` heißt oder zwei Konten zugewiesen ist, lässt sich `config.toml` nicht laden. Die Fehlermeldung nennt das Konto.

`ccam rename` behält den Namen des Kurzbefehls bei, und `ccam remove` löscht den Kurzbefehl zusammen mit dem Konto. `ccam shims install` legt die Links aller Konten neu an, etwa nachdem du ccam verschoben hast. Steht eine Datei einem Kurzbefehl im Weg, hält das die anderen nicht auf.

## Nutzung und Kontowechsel

- `ccam usage` (oder `ccam u`) zeigt die 5-Stunden- und die Wochennutzung aller Konten. `--watch` aktualisiert die Anzeige alle 60 Sekunden, `--json` gibt sie für Skripte aus, und mit `--source claude` fragt Claude Code die Nutzung ab, sodass ccam kein Token sendet. `--usable-first` stellt die Konten mit Spielraum an den Anfang.
- `ccam usage import` übernimmt die Nutzung, die ein anderer Computer gemessen hat ([Nutzung von einem anderen Computer](/features/usage#usage-from-another-computer)).
- `ccam tokens` zählt die Tokens, die jedes Konto und jeder Prompt in den letzten 24 Stunden gesendet und empfangen haben, und was sie zu API-Preisen kosten ([`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens)).
- `ccam next --continue` setzt das letzte Gespräch dieses Ordners mit dem nächsten Konto fort, mit `--brief` als neues Gespräch, das mit einer Zusammenfassung des letzten beginnt.
- `ccam next --auto` startet das Konto mit dem meisten Spielraum. `--max-usage 80` bevorzugt Konten unter 80 %, und `--wait` wartet auf einen Reset, wenn kein Konto mehr Spielraum hat.
- `ccam next -c --auto --dsp` macht beides und startet Claude Code mit `--dangerously-skip-permissions`.
- `ccam pick` gibt für ein Skript das Konto mit dem meisten Spielraum aus, und `ccam "$(ccam pick)" -p "…"` startet damit einen Worker.
- `ccam agent "…"` führt eine Aufgabe wie ein Subagent mit einem anderen Konto aus, und mit `ccam agent --resume <id> "…"` machst du mit diesem Agenten weiter.
- `ccam agents` listet die Hintergrundsitzungen aller Konten auf, und `ccam attach 49ec0028` öffnet eine davon anhand ihrer ID oder ihres Namens mit dem Konto, das sie gestartet hat.
- `ccam ccusage claude daily` wertet mit ccusage die Tokens und Kosten von Claude Code über alle Konten aus, und `ccam ccusage -a work blocks --active` zeigt den aktuellen 5-Stunden-Block eines einzelnen Kontos.

**Team- und Enterprise-Plätze.** Die automatische Kontoauswahl (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, `n` im Dashboard und, sobald du es einschaltest, [`auto_switch`](/features/auto-switch)) wechselt auch zwischen Plätzen derselben Claude Team- oder Enterprise-Organisation. Das kann gegen die Bedingungen von Anthropic verstoßen. Lies die [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) und kläre das mit deiner Organisation und mit Anthropic, bevor du dich darauf verlässt.

- `next --auto`, `--fallback`, `ccam pick` und `ccam agent` wählen auf dieselbe Weise ([Wie ccam ein Konto wählt](/docs/account-selection)): zuerst unter `auto_max_usage` (`config.toml`, Standard 100), nach `auto_strategy` (`headroom`, `expiring`, `expiring-weekly` oder `balance`; im Tab Settings des Dashboards legst du sie fest) und unter Berücksichtigung des Wochenfensters von `--model`. Ein Konto bei 100 % wählen sie nie (ein Fenster, das Claude Code als voll gemeldet hat, zählt bis zu seinem Reset als 100 %), ebenso wenig eine Anmeldung per API-Schlüssel, und sie bleiben in der Organisation des Kontos, von dem sie ausgehen (mit `--cross-org` oder `cross_org = true` suchen sie darüber hinaus). Mit `use_priority = true` kommen die Konten mit der niedrigsten `priority`-Zahl, die noch Spielraum haben, zuerst ([Priorität](/docs/account-selection#priority)).
- `--wait` erwartet seinen Wert nach `=` (`--wait=2h`). Schreibst du ihn mit Leerzeichen, lehnt ccam die Option mit einem Hinweis ab. Lässt sich kein Konto wählen, beenden sich die Befehle mit Code 75 oder warten mit `--wait`, bis das erste Konto zurückgesetzt wird.
- `ccam next --continue` nimmt ein Gespräch auch zwischen Konten mit, die keinen Verlauf teilen: Claude Code kopiert es dann in das neue Konto. Mit `--brief` beginnt das neue Konto stattdessen ein neues Gespräch mit einer Zusammenfassung des letzten, die ccam ohne Modell schreibt ([`--brief`](/features/next#brief)).
- Anders als `ccam <name>` wertet `ccam next` eigene Optionen aus, deshalb gehören Optionen von Claude Code hinter `--`. Ohne diesen Trenner bricht ccam mit `unknown flag` ab.
- `ccam agent` führt eine Aufgabe mit `claude -p` in diesem Ordner aus, und zwar mit einem anderen Konto als dem, aus dem es aufgerufen wird, im Berechtigungsmodus und mit der Effort-Stufe der aufrufenden Sitzung. Danach gibt der Befehl die letzte Antwort von Claude aus. Erreicht dieses Konto sein Limit, geht das Gespräch mit einem weiteren Konto weiter ([Subagenten mit anderen Konten](/features/agent)). In herdr oder der Herdr-App führt `--pane` die Aufgabe stattdessen als interaktive Claude Code-Sitzung in einem neuen Pane oder Terminal aus und darf auch das aufrufende Konto verwenden ([In herdr](/features/agent#in-herdr)).
- In Claude Code gibt `/ccam:switch [account]` aus dem Plugin ein Gespräch an ein anderes Konto weiter, und `ccam hook` ist der Befehl, den die Hooks des Plugins ausführen.
- Mit `auto_switch = true` in `config.toml` (Linux und macOS; standardmäßig aus) beendet der Limit-Hook außerdem eine interaktive Sitzung, die ccam gestartet hat, und setzt sie mit einem anderen Konto fort, das noch Spielraum hat, aber nur mit einem Konto derselben Art: einem anderen Platz derselben Organisation oder einem anderen privaten Tarif ([`auto_switch`](/features/auto-switch)).

Siehe [Am Limit weitermachen](/features/next), [Ein Konto für Skripte wählen](/features/pick), [Subagenten mit anderen Konten](/features/agent) und [Hintergrundsitzungen aller Konten](/features/agents).

## Einstellungen

- `ccam config` listet alle Einstellungen mit ihren Werten auf, und `ccam config --help` erklärt jede einzelne.
- `ccam config set auto_max_usage 80` ändert eine Einstellung, nachdem es den Wert geprüft hat.
- `ccam config set work.auto false` nimmt `work` aus den automatischen Auswahlen heraus; `ccam work` startet es weiterhin.
- `ccam config set work.slot 1` ändert die Nummer von `work`. Eine bereits vergebene Nummer wird getauscht.
- `ccam config unset auto_max_usage` setzt eine Einstellung auf ihren Standard zurück.

Einstellungen eines einzelnen Kontos schreibst du als `<account>.<setting>`: `auto`, `max_usage`, `priority` und `slot`. `ccam config get <setting>` gibt für ein Skript einen einzelnen Wert aus, und `ccam config path` gibt aus, wo `config.toml` liegt. Was die Einstellungen für die automatische Auswahl bewirken, steht unter [Wie ccam ein Konto wählt](/docs/account-selection#settings).

## Menüleiste und Claude Desktop

- `ccam menubar install` zeigt die Nutzung aller Konten in der macOS-Menüleiste, über [SwiftBar](https://github.com/swiftbar/SwiftBar) (`brew install swiftbar`). Über das Menü öffnest du außerdem Claude Code mit einem Konto, legst das Standardkonto fest und schaltest die automatische Auswahl für ein Konto aus und wieder ein. `ccam menubar uninstall` entfernt die Anzeige.
- `ccam desktop work` öffnet ein Claude Desktop-Fenster für `work`, neben deinem normalen und denen deiner anderen Konten. `ccam desktop` listet die Fenster auf, und `ccam desktop work --delete` löscht den Ordner eines Fensters.

`ccam desktop` ist experimentell und funktioniert unter macOS und Windows. Jedes Fenster ist die installierte App, gestartet mit einem eigenen Datenordner über `--user-data-dir`. Anthropic dokumentiert diese Option für Claude Desktop nicht, deshalb kann eine spätere Version sie ablehnen. Melde dich in jedem Fenster einmal an: ccam kopiert keine Anmeldung und prüft nicht, bei welchem Konto du dich anmeldest. Dein normales Claude Desktop und seine Daten liest und ändert ccam nicht. Unter Windows muss die App pro Benutzer installiert sein, und ein geschlossenes Fenster läuft weiter, bis du **File** und dann **Exit** wählst.

## Teilen

- `ccam group` listet die Gruppen auf, jeweils mit dem, was sie teilen, und ihren Konten.
- `ccam group add team --items history --members work,side` legt die Gruppe `team` an, die den Gesprächsverlauf zwischen `work` und `side` teilt.
- `ccam group set default --add history` lässt alle Konten in `default` ab jetzt den Verlauf teilen.
- `ccam group join team personal` nimmt `personal` in `team` auf.
- `ccam group leave team side --fresh` nimmt `side` aus `team` heraus. Mit `--fresh` beginnt das Konto ohne die Elemente der Gruppe statt mit einer Kopie davon.
- `ccam share work` zeigt, was `work` teilt und über welche Gruppe.

Eine Gruppe teilt Elemente zwischen ihren Konten. Ein Konto kann in mehreren Gruppen sein, aber jedes Element kommt nur aus einer Gruppe. Siehe [Zwischen Konten teilen](/features/share).

## Eine vorhandene Einrichtung kopieren

- `ccam migrate` kopiert `~/.claude` in die Gruppe `default`.
- `ccam --dry-run migrate` zeigt den Plan und kopiert nichts.
- `ccam migrate ~/.claude-work --group work --settings --mcp` kopiert nur `settings.json` und die MCP-Server aus `~/.claude-work` in die Gruppe `work`.
- `ccam migrate --history --yes` kopiert nur den Gesprächsverlauf, ohne nachzufragen.

`ccam migrate` kopiert `settings.json`, `CLAUDE.md`, Erweiterungen und Benutzer-MCP-Server aus einem Claude Code-Ordner in eine Gruppe, sodass jedes Konto, das diese Elemente teilt, sie bekommt. Den Ordner selbst liest ccam nur.

- `--settings`, `--memory`, `--extensions`, `--mcp` und `--history` kopieren nur die genannten Elemente. Ohne diese Optionen wählst du im Terminal aus einer Checkliste, in der alles außer dem Gesprächsverlauf angehakt ist. Außerhalb eines Terminals kopiert ccam alles außer dem Gesprächsverlauf.
- `--mcp` funktioniert auch, wenn `~/.claude` leer ist oder fehlt, `~/.claude.json` aber Server enthält.
- `-g` oder `--group` wählt die Gruppe.
- `-y` oder `--yes` kopiert ohne Nachfrage und behält bei abweichenden Dateien die Kopie der Gruppe.

Anmeldungen bei MCP-Servern kopiert ccam nicht, weil eine kopierte Anmeldung die anderen Inhaber abmeldet. Der Plan nennt die Konten, die sich selbst mit `/mcp` anmelden müssen. Siehe [Eine vorhandene Einrichtung kopieren](/features/migrate).

## MCP-Server

- `ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code` fügt für alle Konten der Gruppe einen Server hinzu, der einen Befehl ausführt.
- `ccam mcp add docs --url https://mcp.example.com/mcp --header "Authorization: Bearer $TOKEN"` fügt einen entfernten Server hinzu und schickt bei jeder Anfrage einen Header mit.
- `ccam mcp add-json db '{"type":"stdio","command":"db-mcp"}'` fügt einen Server aus demselben JSON hinzu, das auch `claude mcp add-json` annimmt.
- `ccam mcp list` listet die Server aller Gruppen auf und dazu die, die nur ein einzelnes Konto hat.
- `ccam mcp import work gh` verschiebt den Server `gh`, den nur `work` hat, in dessen Gruppe.
- `ccam mcp remove fs` entfernt einen Server aus der Gruppe.

`ccam mcp import <account>` verschiebt die Server, die nur dieses Konto hat, in seine Gruppe, auch solche, die es nur für einen Ordner hat (einfaches `claude mcp add`). Diese lädt Claude Code danach in jedem Ordner. Verwendet die Gruppe den Namen eines Servers bereits für eine andere Definition, überspringt ccam ihn. Mit `--force` ersetzt du die Kopie der Gruppe, die ccam vorher sichert.

## Wartung

- `ccam doctor` prüft die Einrichtung von ccam und ändert nichts. `ccam doctor --fix` repariert, was sich gefahrlos reparieren lässt, mit Sicherungen ([Prüfen und reparieren](/features/doctor)).
- `ccam statusline install` bringt den Kontonamen und seine Nutzung in die Statuszeile von Claude Code.
- `ccam ext` zeigt die Skills, Befehle, MCP-Server und Hooks aller Konten und die Probleme, die verhindern, dass sie geladen werden.
- `ccam shims install` legt die Links der Kurzbefehle neu an.
- `ccam update` installiert das neueste ccam-Release, und `ccam update --check` sagt nur, ob es ein neueres gibt.
- `ccam uninstall` entfernt alle Konten, die Ordner von ccam und ccam selbst.
- `ccam version`, `ccam -v` und `ccam --version` geben die Version aus.
- `ccam completion bash` gibt ein Vervollständigungsskript für bash aus. `zsh`, `fish` und `powershell` funktionieren genauso.

`ccam update` prüft die SHA-256-Prüfsumme des Releases, bevor es ccam ersetzt, und `--version v0.2.0` installiert ein bestimmtes Release. Eine Kopie von ccam aus dem `.deb`-Paket aktualisierst du stattdessen mit apt. Siehe [Aktualisieren](/docs/install#update).

`ccam uninstall` listet auf, was es entfernt, und fragt zuerst nach: jedes Konto so wie `ccam remove`, die Kurzbefehle, die Ordner von ccam und den Befehl `ccam`. Ein importierter Ordner bleibt, wo er ist. Siehe [Deinstallieren](/docs/install#uninstall).

## Dateien

| Pfad | Inhalt |
| --- | --- |
| `~/.config/ccam/config.toml` | Konten, Gruppen und Einstellungen (`theme`, `usage_source`, `relay`, `auto_switch`, `cross_org` …). Einstellungen gehören an den Anfang, vor das erste `[[group]]`, `[[profile]]` oder `[[folder]]`: Eine Einstellung unter einer Tabelle gehört zu dieser Tabelle. ccam warnt dann bei jedem Start und in `ccam doctor` davor, und Befehle, die die Konfiguration speichern, laufen erst wieder, wenn die Einstellung verschoben ist. Wenn ccam die Datei speichert, behält es die Kommentare über und nach Einstellungen, Tabellen und Konten; auch die eines Kontos oder einer Gruppe, die du umbenennst; die Kommentare eines Kontos, das du entfernst, entfallen, ebenso Kommentare innerhalb eines Werts, der sich über mehrere Zeilen erstreckt |
| `~/.local/share/ccam/profiles/<name>/` | Das `CLAUDE_CONFIG_DIR` jedes Kontos |
| `~/.local/share/ccam/desktop/<name>/` | Der Datenordner des Claude Desktop-Fensters jedes Kontos |
| `~/.local/share/ccam/groups/<group>/` | Geteilte Einstellungen, MCP-Server, Erweiterungen und Verlauf |
| `~/.local/state/ccam/` | Nutzungscache, Limit-Einträge, Sperren, Notizen und weiterer Zustand (siehe die Liste unter der Tabelle) |
| `~/.local/bin/<shortcut>` | Kurzbefehle wie `ccwork`, Links auf ccam |

Im Zustandsordner liegen:

- der Nutzungscache und die Limit-Einträge (`usage/<name>.json`, `usage/<name>.limit.json`);
- die Zeitpunkte der letzten Verwendung;
- Sitzungsmarkierungen und Sperren (`locks/`);
- die Kurzbefehle, die ccam angelegt hat (`shortcuts.json`);
- eine nicht abgeschlossene Gruppenänderung (`group-change.json`);
- was `~/.claude` und `~/.claude.json` enthielten, als ccam zuletzt nachgesehen hat, sodass das Dashboard nur anbietet, was sich seitdem geändert hat (`claude-home.json`);
- die Notizen, die `/ccam:switch` und der Limit-Hook hinterlassen (`handoff/<account>/<session>.json`);
- wann `ccam pick`, `ccam agent` oder `auto_switch` jedes Konto zuletzt gewählt haben (`picks/<name>`; eine Wahl zählt 2 Minuten lang);
- wann ein Gespräch zu einem anderen Konto gewechselt ist und zu welchem, 180 Tage lang aufbewahrt (`moves/<session id>`);
- die Tokens jeder Stunde, die der [Tab Tokens](/features/dashboard#the-tokens-tab) des Dashboards zeigt (`token-hours.json`);
- die Zusammenfassungen von `--brief`, 7 Tage lang aufbewahrt (`brief/<session>.md`);
- die Gespräche, die `ccam agent` geführt hat, 30 Tage lang aufbewahrt (`agent/<session id>.json`).

Mit `XDG_CONFIG_HOME`, `XDG_DATA_HOME` oder `XDG_STATE_HOME` legst du fest, wo diese Ordner liegen. Unter Windows steht `~` für `%USERPROFILE%`, und Kurzbefehle heißen `<shortcut>.exe`.
