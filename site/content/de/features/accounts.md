---
title: "Konten hinzufügen"
description: "Claude Code-Konten mit ccam add anlegen, über SSH anmelden, vorhandene Ordner mit ccam import registrieren und Konten auflisten, umbenennen oder entfernen."
updated: 2026-12-26
order: 1
translation: machine
sourceHash: "710d1d1f0a06"
---

Jedes ccam-Konto ist ein eigener Claude Code-Konfigurationsordner mit eigener Anmeldung. `ccam add` legt ein Konto an und meldet es an, und `ccam import` registriert einen Ordner, den du schon hast, etwa `~/.claude`. Außerdem erfährst du hier, wie du Konten auflistest, umbenennst und entfernst.

## Verwendung

Wo ein Befehl `<name|number>` erwartet, kannst du den Kontonamen oder die Slot-Nummer angeben (die Spalte `#` in `ccam list`). `ccam list` und `ccam completion` ändern nichts und akzeptieren deshalb `--dry-run`. Die Befehle, die Konten ändern (`add`, `login`, `logout`, `use`, `rename`, `remove` und `import`), lehnen die Option mit `` --dry-run is not supported by `ccam add`; nothing was changed `` ab, jeweils mit dem Namen des Befehls.

### Ein Konto hinzufügen

```sh
ccam add
```

`ccam add` ohne Optionen öffnet in einem Terminal einen Assistenten. Er führt dich durch diese Schritte:

1. den Kontonamen, falls du keinen angegeben hast;
2. die Art der Anmeldung: jetzt mit einer Claude-Anmeldung, mit einem API-Schlüssel oder später mit einer Claude-Anmeldung;
3. die Gruppen, denen das Konto beitreten soll, wobei `default` schon angehakt ist (gibt es noch keine Gruppen, zeigt er, was die Gruppe `default` teilen wird);
4. `Create a shortcut command for work? [y/N]`;
5. eine Zusammenfassung zum Bestätigen.

Mit `Esc` gehst du einen Schritt zurück. Nach der Zusammenfassung legt ccam das Konto an. Hast du die sofortige Claude-Anmeldung gewählt, startet ccam danach `claude auth login`, das die Anmeldeseite in deinem Browser öffnet.

```sh
ccam add work --shortcut ccwork
ccam add side --no-login --group default --group team
```

Jede der Optionen `--group`, `--no-group`, `--shortcut` oder `--no-login` überspringt den Assistenten, ebenso ein Aufruf ohne Terminal (zum Beispiel aus einer Pipe). Dann ist ein Name Pflicht. Die Optionen wirken so:

- `--shortcut <command>`: ccam prüft den Befehlsnamen nach den [Regeln für Kurzbefehle](/features/shortcuts), bevor es irgendetwas anlegt, und legt den Befehl als letzten Schritt in `~/.local/bin` an. Ohne diese Option entsteht kein Kurzbefehl.
- `--group <group>`: Das Konto tritt dieser Gruppe statt `default` bei. Wiederhole die Option, um mehreren Gruppen beizutreten. Fehlt `default`, legt ccam die Gruppe an. Jede andere Gruppe, die es noch nicht gibt, lehnt ccam dagegen ab und verweist auf `ccam group add`.
- `--no-group`: Das Konto tritt keiner Gruppe bei und teilt nichts.
- `--no-login`: ccam legt das Konto an, ohne es anzumelden. Die Anmeldung holst du später mit `ccam login <name>` nach.
- `--api --key-from <source>`: Das Konto verwendet einen API-Schlüssel statt einer Claude-Anmeldung ([API-Schlüssel-Konten](/features/api)).

Kontonamen sind 1 bis 32 Zeichen lang, bestehen aus `a-z`, `0-9`, `-` und `_` und beginnen mit einem Buchstaben oder einer Ziffer. Ein Name darf nicht nur aus Ziffern bestehen, weil `ccam 2` Slot 2 bedeutet. Er darf auch kein ccam-Befehl sein (`add`, `list`, `ls`, `run`, `use`, `next`, `usage`, `u`, `share`, `mcp`, `login`, `logout`, `rename`, `remove`, `rm`, `import`, `migrate`, `doctor`, `shims`, `shortcut`, `completion`, `help`, `version`, `statusline`, `update`, `uninstall`, `folder`, `pick`, `ext`, `group`, `groups`, `hook`, `agent`, `agents`, `attach`, `ccusage`), damit `ccam <name>` nie mehrdeutig ist.

Das erste Konto, das du hinzufügst, wird zum Standardkonto. Ohne `--group` tritt ein neues Konto der Gruppe `default` bei. Das erste Konto legt diese Gruppe an und teilt darin MCP-Server, Einstellungen, `CLAUDE.md` und Erweiterungen (siehe [Zwischen Konten teilen](/features/share)). Unter Windows lassen sich Dateien nur im Entwicklermodus verlinken. Ohne ihn legt das erste Konto `default` nur mit `mcp` und `extensions` an und weist darauf hin (`Note: files can be linked on Windows only in Developer Mode (Settings > System > For developers), so group default shares only mcp, extensions. …`). Außerdem lehnt ccam dann `--group` mit einer Gruppe ab, die Einstellungen, CLAUDE.md oder den Gesprächsverlauf teilt.

### Auf einem entfernten Rechner anmelden

Über SSH kann der Browser-Teil von `claude auth login` scheitern. Claude Code wartet auf dem entfernten Rechner mit einem Callback-Server auf die Anmeldung (`http://localhost:<port>/callback`), aber der Browser, in dem du die Anmeldung abschließt, läuft auf deinem Computer. Dort führt die Adresse ins Leere, und der Browser zeigt einen Fehler wie `ERR_CONNECTION_REFUSED`. Die Adresse enthält aber den Einmalcode, und den kann ccam zustellen:

<!-- motion:accounts-relay -->

ccam überlässt dein Terminal nicht Claude Code. Es verbindet die Standardeingabe von Claude Code mit einer Pipe und kopiert jede Zeile hinein, die du tippst. So kommt auch ein Code an, den du bei der Aufforderung `Paste code here` von Claude Code einfügst. Ist eine Zeile eine Callback-Adresse, nimmt ccam sie nur an, wenn der Host `localhost`, `127.0.0.1` oder `[::1]` ist, ein Port angegeben ist, der Pfad `/callback` lautet und sowohl `code` als auch `state` vorhanden sind. `http://` darf fehlen. Dann ruft ccam diese Adresse auf dem Server auf, so wie es der Browser getan hätte: mit einem Timeout von 10 Sekunden und ohne Weiterleitungen zu folgen. Die Anfrage erreicht den Callback-Server des wartenden `claude auth login` (die gestrichelte Linie im Diagramm). Claude Code erhält den Code und speichert die Anmeldung, unter Linux in `.credentials.json` im Kontoordner. Eine eingefügte Zeile kann ccam nie dazu bringen, einen anderen Host anzusprechen.

Bevor die Anmeldung beginnt, gibt ccam Folgendes aus:

```text
On a remote machine? If your browser ends up on an http://localhost:…/callback page that does not load, paste that address here.
```

Bei Erfolg meldet ccam `→ Passed the sign-in to Claude Code on this machine.`

Während die Anmeldung in einem Terminal auf eine Eingabe wartet, schaltet ccam das Echo und den Zeilenmodus des Terminals aus und zeigt für jedes getippte Zeichen ein `*`. So erscheint ein eingefügter Code oder eine Callback-Adresse nicht auf dem Bildschirm. Die Zeilenbearbeitung übernimmt ccam selbst: `Enter` sendet die Zeile, `Backspace` löscht ein Zeichen, und `Ctrl+D` in einer leeren Zeile beendet die Eingabe. ccam stellt das Terminal wieder her, sobald die Anmeldung endet, und ebenso bei `Ctrl+C`, `SIGTERM` oder `SIGHUP`, die ccam wie gewohnt beenden. Sind Standardeingabe und Standardfehlerausgabe kein Terminal, kopiert ccam die Zeilen so, wie sie kommen.

### Einen vorhandenen Ordner registrieren

```sh
ccam import
ccam import ~/.claude-ops --name ops
```

`ccam import` registriert einen Ordner dort, wo er liegt, als `dir` in `config.toml`, statt einen neuen anzulegen. Den Ordner verschiebt oder kopiert ccam dabei nie: Mit einem kopierten Refresh-Token würden sich die Kopien gegenseitig abmelden.

Ohne Ordnerargument sucht der Befehl nach nicht registrierten Ordnern `~/.claude` und `~/.claude-*` und fragt bei jedem nach. Mit `-y` oder `--yes` importiert er jeden gefundenen Ordner ohne Rückfrage. Die Namen leitet ccam aus dem Ordner ab (`~/.claude` wird zu `main`, `~/.claude-work` zu `work`, `~/.claude-2` zu `acct2`). Gelingt das nicht oder ist der Name schon vergeben, listet ccam den Ordner zusammen mit dem passenden `--name`-Befehl auf. Scheitert der Import eines gefundenen Ordners, meldet ccam `Skipped <path>: <reason>` und importiert die übrigen.

`ccam import ~/.claude-ops --name ops` registriert genau diesen Ordner als `ops`. Ohne `--name` ergibt sich der Name wie oben aus dem Ordner. `--name` funktioniert nur zusammen mit einem Ordner, deshalb lehnt ccam `ccam import --name ops` mit `--name needs a folder: ccam import <folder> --name ops` ab.

ccam stellt zuerst alle Fragen, lädt dann `config.toml` neu und registriert erst danach die Ordner. So bleiben Änderungen erhalten, die andere ccam-Befehle in der Zwischenzeit gespeichert haben. Die `✓`-Zeilen erscheinen nach dem Speichern.

Ohne `CLAUDE_CONFIG_DIR` legt Claude Code `.claude.json` in deinem Home-Ordner neben `~/.claude` ab. Importierst du `~/.claude` und hat der Ordner keine eigene `.claude.json`, legt ccam deshalb den Link `~/.claude/.claude.json` auf `~/.claude.json` an. Einfaches `claude` und `ccam main` sehen dann dasselbe Konto.

Hat `~/.claude` neben `~/.claude.json` eine eigene `.claude.json`, lässt ccam beide stehen und weist darauf hin. `ccam main` würde die innere Datei verwenden und einfaches `claude` die äußere, sodass Anmeldedaten und MCP-Server getrennt blieben. Willst du nur eine behalten, ersetze die innere Datei durch einen Link ([doctor](/features/doctor) meldet das ebenfalls).

Enthält der Ordner dieselbe Anmeldung wie ein registriertes Konto (ein kopierter Ordner), weist ccam darauf hin: Das Konto, das die Anmeldung zuerst erneuert, meldet das andere ab. Führe deshalb `ccam login <name>` aus, bevor du das Konto verwendest.

Importierte Konten gehören zu keiner Gruppe, bis du sie einer hinzufügst (`ccam group join <group> <name>`), und ccam legt für sie keinen Kurzbefehl an.

### Konten auflisten und das Standardkonto festlegen

```sh
ccam list
ccam list --json
ccam use 2
```

`ccam list` (oder `ccam ls`) zeigt Slot, Name, Kurzbefehl, E-Mail-Adresse, Gruppen und letzte Verwendung, mit `*` vor dem Standardkonto. Die E-Mail-Adresse ist die, mit der der Ordner gerade angemeldet ist (aus seiner `.claude.json`). Weicht sie von der ab, die ccam festgehalten hat, folgt die festgehaltene als `(was …)`:

```console
$ ccam list
   #  Name      Shortcut  Email             Groups        Last used
*  1  work      ccwork    user@example.com  default team  -
   2  personal  -         me@side.dev       default       -
```

```console
$ ccam list
   #  Name      Shortcut  Email                                     Groups   Last used
*  1  work      ccwork    other@company.com (was work@example.com)  default  2m ago
```

Gehören die Konten zu mehr als einer Organisation, ergänzt `ccam list` die Spalte `Organization` (private Tarife zeigen dort `personal`).

`ccam list --json` gibt die Konten als JSON für Skripte aus. Jedes Konto ist ein Objekt mit `slot`, `shortcut`, `name`, `email` (die der aktuellen Anmeldung, wie in der Tabelle), `default`, `dir`, `last_used` (fehlt, wenn das Konto nie gestartet wurde), `groups`, `share`, `plan` und `org`. `share` ordnet jedem Element (`mcp`, `settings`, `memory`, `extensions`, `history`) die Gruppe zu, aus der es kommt, oder `"local"`.

`ccam use 2` macht das Konto mit Slot 2 zum Standardkonto, also zu dem Konto, das startet, wenn du keinen Kontonamen angibst und für den [Ordner](/features/folder) kein Konto festgelegt ist. Der Befehl ändert nur `default` in `config.toml` und hat keine Optionen.

### Erneut anmelden und abmelden

```sh
ccam login work
ccam login --expired
```

`ccam login work` meldet das vorhandene Konto `work` erneut an, so wie es `ccam add` tut ([So funktioniert es](#how-it-works), Schritte 5 und 6). Claude Code nutzt die E-Mail-Adresse nur als Vorschlag für die Anmeldeseite. Du kannst also am Ende bei einem anderen Claude-Konto angemeldet sein als vorher. ccam vergleicht die neue Anmeldung mit `[profile.login]` und weist dich darauf hin (`ccam: this login is other@company.com, but work was dev@company.com before.`). ccam behält die neue Anmeldung und sagt dir, wie du sie rückgängig machst: ``To undo it, run `ccam login work` again and sign in as dev@company.com.``

Eine Anmeldung bei einem anderen Claude-Konto verwirft außerdem den [Limit-Eintrag](/features/usage#the-limit-record) des Kontos, denn diese Limits gehörten zum anderen Konto. Ist ein anderes ccam-Konto beim selben Claude-Konto angemeldet, warnt ccam, dass sich die beiden ihre Nutzungslimits teilen.

`ccam login --expired` meldet nacheinander jedes Konto an, das nie angemeldet war oder dessen Anmeldung abgelaufen ist. Abgelaufen heißt: Das Refresh-Token ist abgelaufen, oder Claude Code hat die Anmeldung gelöscht, nachdem der Server sie abgelehnt hat. Bevor sich der erste Browser öffnet, prüft ccam, ob sich `config.toml` speichern lässt. `--expired` ist die einzige Option von `ccam login`.

```sh
ccam logout side
```

`ccam logout side` führt `claude auth logout` im Konto aus und löscht die gespeicherte E-Mail-Adresse. Der Anmeldeeintrag bleibt, damit ccam die nächste Anmeldung damit vergleichen kann. Claude Code widerruft die Anmeldung und löscht alles, was es für das Konto speichert, auch die Anmeldungen bei MCP-Servern. Deshalb warnt ccam dich und fragt vorher nach, wenn:

- die Anmeldung MCP-Anmeldungen enthält;
- das Konto läuft (dann werden auch seine Sitzungen abgemeldet);
- der Ordner eines anderen Kontos dieselbe Anmeldung enthält (ein kopierter Ordner), denn die Abmeldung widerruft sie auch dort.

Zum Beispiel:

```console
$ ccam logout side
Logging out also removes side's MCP server sign-ins (linear); sign in to them again with /mcp.
Log out side? [y/N]
```

Mit `-y` oder `--yes` meldet ccam ohne Rückfrage ab. Willst du dich mit einem anderen Claude-Konto anmelden, genügt `ccam login <name>` allein, und die MCP-Anmeldungen bleiben erhalten.

### Konten umbenennen und entfernen

```sh
ccam rename side personal
ccam remove personal
```

`ccam rename side personal` gibt dem Konto `side` den Namen `personal`. Der Ordner, der Zustand, den ccam unter dem Kontonamen ablegt, und die Sitzungsnotizen ziehen zum neuen Namen um. War das Konto das Standardkonto, bleibt es das. Der Kurzbefehl behält seinen eigenen Namen und funktioniert weiter. Der Befehl hat keine Optionen.

`ccam remove personal` fragt zuerst nach. Hat ccam den Ordner des Kontos selbst angelegt, meldet es das Konto danach ab. Dann verschiebt ccam den Ordner in den Papierkorb unter `~/.local/share/ccam/trash/` und löscht den Kurzbefehl des Kontos. Mit `-y` oder `--yes` entfernt ccam das Konto ohne Rückfrage. Ein mit `ccam import` registriertes Konto behält seinen Ordner und seine Anmeldung ([Sicherheit und Sonderfälle](#safety-and-edge-cases)).

Beide Befehle brechen ab, solange Claude Code mit dem Konto läuft. Was in welcher Reihenfolge umzieht und wann der Ordner seinen alten Namen behält, steht unter [Umbenennen und entfernen](#rename-and-remove).

### Shell-Vervollständigung

```sh
ccam completion zsh > "${fpath[1]}/_ccam"
```

`ccam completion zsh` gibt ein Vervollständigungsskript für zsh aus, das auch Kontonamen ergänzt. Das Beispiel speichert es im ersten Ordner von `fpath`. Mit `bash`, `fish` und `powershell` funktioniert es genauso. Jede andere Shell lehnt ccam mit `only bash, zsh, fish and powershell are supported` ab.

## So funktioniert es

Beim Hinzufügen eines Kontos legt ccam den Ordner an, lässt das Konto seinen Gruppen beitreten, speichert die Konfiguration, meldet das Konto an und legt den Kurzbefehl an, in genau dieser Reihenfolge. Bei `ccam add work --shortcut ccwork` geht ccam so vor:

<!-- motion:accounts-add -->

1. ccam prüft den Namen und den Kurzbefehl, bevor es irgendetwas anlegt.
2. ccam legt `~/.local/share/ccam/profiles/work/` mit den Zugriffsrechten `0700` an und gibt dem Konto die niedrigste freie Slot-Nummer, sodass die Nummer eines entfernten Kontos wieder vergeben wird. Das erste Konto wird zum Standardkonto.
3. Das Konto tritt seinen Gruppen bei (`default`, sofern `--group` oder `--no-group` nichts anderes festlegt; das erste Konto legt `default` an), und ccam verlinkt den neuen, leeren Ordner mit ihnen, zum Beispiel `settings.json` mit `groups/default/settings.json`. Schlägt das fehl, entfernt ccam den neuen Ordner wieder, weil ein übrig gebliebener Ordner jeden weiteren Versuch mit `folder already exists` blockieren würde.
4. ccam speichert das Konto in `~/.config/ccam/config.toml`, und zwar über eine temporäre Datei, `fsync` und `rename`. So hinterlässt ein Absturz nie eine halb geschriebene Konfiguration.
5. ccam setzt `CLAUDE_CONFIG_DIR` auf den Kontoordner, startet `claude auth login` und übergibt mit `--email` die letzte E-Mail-Adresse des Kontos, damit die Anmeldeseite schon ausgefüllt ist. Schlägt die Anmeldung fehl, bleibt das Konto bestehen. ccam gibt den Fehler aus und rät dir, später `ccam login work` auszuführen.
6. ccam liest `oauthAccount` aus `profiles/work/.claude.json`: die E-Mail-Adresse, die Konto- und Organisations-IDs, den Namen der Organisation und den Tarif (`claude_max`, `claude_team` …). Diese Datei kann mehrere Megabyte groß sein, deshalb sucht ccam nur nach diesem einen Schlüssel, statt die ganze Datei zu parsen. Die Angaben speichert ccam in `[profile.login]` in `config.toml`.
7. ccam verlinkt `~/.local/bin/ccwork` mit der ccam-Binärdatei, die beim Start `argv[0]` in `config.toml` nachschlägt, und hält den Link in `~/.local/state/ccam/shortcuts.json` fest. Lässt sich der Link nicht anlegen, fügt ccam das Konto trotzdem hinzu und nennt den Grund (`Could not create shortcuts: …`). Die Zusammenfassung zeigt dann `shortcut: ccwork (not created; see above)`.

Eine Anmeldung kann Minuten dauern, und in der Zwischenzeit kann ein anderer ccam-Prozess die Konfiguration speichern. Befehle, die warten, laden `config.toml` deshalb neu, übernehmen nur ihre eigene Änderung (hier die E-Mail-Adresse) und speichern dann. Aus demselben Grund lädt `ccam remove` die Konfiguration nach der Rückfrage neu.

### Umbenennen und entfernen

`ccam rename` und `ccam remove` betreffen den Ordner des Kontos und alles, was ccam an anderen Stellen unter dem Namen des Kontos ablegt. Das sind:

- `~/.local/state/ccam/last-used/<name>`;
- `~/.local/state/ccam/mcp/<name>`;
- die Nutzungscaches `~/.local/state/ccam/usage/<name>.json` und `<name>.statusline.json`;
- der Limit-Eintrag `<name>.limit.json`;
- die Sitzungsnotizen in `~/.local/state/ccam/handoff/<name>/`.

`ccam remove work` geht dabei in dieser Reihenfolge vor:

<!-- motion:accounts-remove -->

1. Läuft das Konto, bricht `ccam remove` sofort ab. Sonst fragt es nach und prüft nach deiner Antwort noch einmal. So fällt auch eine Sitzung auf, die gestartet wurde, während die Frage offen war.
2. Bevor ccam etwas ändert, prüft es, ob sich `config.toml` speichern lässt.
3. Teilt das Konto Erweiterungen, schreibt ccam die Dateien `installed_plugins.json` und `known_marketplaces.json` der Gruppe neu. Claude Code speichert darin nämlich absolute Plugin-Pfade, die durch den Ordner dieses Kontos führen können.
4. Als Nächstes meldet ccam ein verwaltetes Konto ab (eines, dessen Ordner ccam angelegt hat, im Gegensatz zu einem mit `ccam import` registrierten): `claude auth logout` läuft in seinem Ordner. So wartet keine gültige Anmeldung im Papierkorb (oder unter macOS in einem nach dem Ordner benannten Schlüsselbundeintrag, den ein späteres Konto mit diesem Namen erben würde). Das entfällt bei einem API-Schlüssel-Konto und dann, wenn der Ordner eines anderen Kontos dieselbe Anmeldung enthält, denn die Abmeldung würde sie dort ebenfalls widerrufen. Schlägt die Abmeldung fehl, meldet ccam das und entfernt das Konto trotzdem.
5. ccam verschiebt den Ordner nach `~/.local/share/ccam/trash/<name>-<time>/`, entfernt das Konto aus `config.toml`, löscht die genannten Pfade, damit ein späteres Konto mit demselben Namen sie nicht erbt, und entfernt den Link des Kurzbefehls: `✓ side removed (folder moved to /home/you/.local/share/ccam/trash/side-20261023-212306; logged out first)`.

Lässt sich `config.toml` am Ende doch nicht speichern, holt ccam den Ordner aus dem Papierkorb zurück. Ein entferntes Konto stellst du wieder her, indem du den Ordner aus dem Papierkorb zurückverschiebst und dich erneut anmeldest.

`ccam rename` benennt den Ordner um und schreibt die Plugin-Pfade unter `plugins/` vom alten auf den neuen Ordner um. Die oben genannten Pfade ziehen auf den neuen Namen um, und ein Standardkonto bleibt das Standardkonto. Außerdem passt ccam die Sitzungsnotizen an, damit `ccam next --continue` sie weiterhin findet. Der Kurzbefehl behält seinen Namen. Schlägt das Umschreiben der Plugins fehl oder lässt sich `config.toml` nicht speichern, benennt ccam den Ordner zurück.

Unter macOS behält der Ordner selbst seinen alten Namen, ebenso unter Windows, wenn Claude Code Anmeldungen in der Anmeldeinformationsverwaltung speichert. Die Anmeldung und die MCP-Anmeldungen sind dort nämlich unter dem Pfad des Ordners gespeichert, und ein verschobener Ordner wäre abgemeldet. Die Konfiguration hält den Ordner dann als `folder` neben dem neuen Namen fest, und ccam meldet `its folder stays …: the macOS Keychain keeps the login under the folder's path`.

## Sicherheit und Sonderfälle

- `ccam rename` und `ccam remove` brechen ab, solange das Konto läuft, und melden ``work is running; quit its Claude Code sessions first (`ccam agents` lists them, `ccam work stop <id>` ends a background one)``, weil die Sitzung weiter in den Ordner schreibt. Die Prüfung erkennt Claude Code unabhängig davon, wie es gestartet wurde: über ccam, als einfaches `claude`, aus einer IDE und als Hintergrundsitzung samt Daemon.
- `ccam rename`, `ccam remove` und `ccam logout` brechen ab, solange ein anderer ccam-Prozess diese Anmeldung erneuert oder ändert: ``another ccam process is using the login of work right now (a refresh, rename, remove or logout); try again in a moment``.
- Läuft in einem anderen ccam-Prozess gerade eine Gruppenänderung, brechen `ccam rename` und `ccam remove` mit `another ccam process is changing the groups right now; try again when it is done` ab. Ist eine Gruppenänderung auf halbem Weg stehen geblieben, lautet die Meldung ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.
- Bei einem importierten Konto behält `ccam remove` den Ordner und seine Anmeldung, damit einfaches `claude` sie weiter nutzen kann. Ist das Konto in Gruppen, verlässt es diese zuerst wie bei `ccam group leave`: Jedes geteilte Element wird im Ordner zu einer Kopie dessen, was die Gruppe hat, und die MCP-Server der Gruppe kommen in seine `.claude.json`. Danach hebt ccam die Registrierung auf: `✓ main unregistered (folder ... left in place; it left its groups with a copy of what they share)`. Die Sicherungen, die ccam von seiner `.claude.json` angelegt hat, ziehen nach `<folder>/.ccam-backup/mcp-<time>` um. Lassen sie sich nicht verschieben, bleiben sie in `~/.local/state/ccam/mcp/<name>/backups`, und die Meldung weist darauf hin. Dein `~/.claude` landet nicht im Papierkorb.
- Zwei Konten können nicht denselben Ordner haben: Eine `config.toml`, die einen Ordner zweimal nennt, lässt sich nicht laden.
- `ccam add` lehnt einen Namen ab, dessen Ordner in `profiles/` schon existiert, und verweist auf `ccam import`. Unter macOS bricht es außerdem ab, wenn der Schlüsselbund für den Pfad des neuen Ordners noch eine Anmeldung oder MCP-Anmeldungen enthält, die eine ältere ccam-Version dort hinterlassen hat, und nennt den Befehl `security delete-generic-password`, der sie entfernt. Lässt sich `config.toml` nicht speichern, entfernt ccam den neuen Ordner wieder.
- `ccam import` lehnt einen schon registrierten Ordner, einen Pfad, der kein Ordner ist, und einen vergebenen Namen ab. Außerdem warnt ccam, wenn der Ordner eine Kopie von `~/.claude` ist (dieselbe Anmeldung), auch wenn `~/.claude` selbst nicht registriert ist.
- `ccam logout` fragt nach, wenn das Konto läuft. `ccam login` prüft das nicht.
- Erreicht ccam beim Weiterreichen der Anmeldung Claude Code nicht, zum Beispiel weil die Anmeldung schon beendet ist, gibt es `ccam: could not pass the sign-in to Claude Code:` mit dem Grund aus. Ein HTTP-Fehler bedeutet meist, dass der Code abgelaufen ist. Starte die Anmeldung dann neu.

## Siehe auch

- [Ersteinrichtung](/docs/quick-start)
- [Konten wechseln](/features/launch)
- [Kurzbefehle](/features/shortcuts)
- [Zwischen Konten teilen](/features/share)
- [API-Schlüssel-Konten](/features/api)
