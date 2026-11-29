---
title: "Prüfen und reparieren"
description: "Geteilte Links, Dateiberechtigungen, Anmeldungen und die Claude Code-Version mit ccam doctor prüfen und mit ccam doctor --fix gefahrlos reparieren."
updated: 2026-11-29
order: 17
translation: machine
sourceHash: "15b1b632c81d"
---

`ccam doctor` prüft deine ccam-Installation: die Binärdatei von Claude Code, Ordner, Anmeldung und geteilte Links jedes Kontos, die geteilten MCP-Server, den Nutzungs-Endpunkt und deine Kurzbefehle. `ccam doctor --fix` repariert, was sich ohne Datenverlust reparieren lässt, und verschiebt jede Datei, die es ersetzt, vorher in einen Sicherungsordner. Führe den Befehl aus, wenn `ccam <name>` wegen eines Problems mit geteilten Links abbricht, wenn du Dateien von Hand wiederhergestellt hast oder wenn du Claude Code aktualisiert hast.

## Verwendung

### Alles prüfen

```sh
ccam doctor
```

`ccam doctor` führt alle Prüfungen aus und ändert nichts. Der Befehl erwartet keine Argumente. Die erste Zeile markiert alle Konten auf einmal, sodass du siehst, wo die Probleme liegen, bevor du irgendetwas anderes liest. Darunter bekommt jedes Konto einen Kasten. Befunde, die zu keinem Konto gehören (Claude Code, Umgebungsvariablen, Plugins, MCP-Server, Kurzbefehle, Ordnerregeln, Gruppen und Einstellungen, `auto_switch`), landen in einem Kasten `General`. Im Titel eines Kastens stehen das schlechteste Zeichen des Kontos und die Zahl seiner Probleme. Jede Zeile darin steht für einen geprüften Bereich, immer zuerst `Folder`, `Login` und `Share links` in dieser Reihenfolge, dann alle weiteren, jeweils mit einem Zeichen: `✔` in Ordnung, `ℹ` Information, `⚠` Warnung, `✘` Fehler. Ein Ordner ohne Probleme zeigt `✔ Folder  OK`.

```console
$ ccam doctor
 ⚠ General   ✘ personal   ⚠ work

 ╭─ ⚠ General · 1 problem ───────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp              │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

`ccam doctor --fix` repairs what it can.
```

Im Terminal passen sich die Kästen der Breite des Terminals an, lange Meldungen werden umbrochen, und ccam verwendet die Farben des Terminals (`NO_COLOR` schaltet sie ab). Ein Kasten ist nie schmaler als 29 Spalten, damit auch in einem schmalen Terminal kein Wort abgeschnitten wird. Leitest du die Ausgabe in eine Pipe oder Datei um, hat sie keine Farben, und ccam bricht keine Meldung um und kürzt keine. So findet `ccam doctor | grep settings.json` die ganze Zeile. Jeder Kasten ist dann so breit wie die längste Zeile. Der Tab Health im Dashboard zeigt dieselben Kästen.

Der Exit-Code ist `1`, wenn mindestens ein `✘`-Befund ungelöst bleibt, sonst `0`. Warnungen und Informationen lassen den Lauf nie fehlschlagen. Schlägt der Lauf ohne `--fix` fehl, endet die Ausgabe mit einer Leerzeile und `` `ccam doctor --fix` repairs what it can. ``. Lässt sich die Konfiguration nicht laden, endet der Befehl ebenfalls mit `1` und einem `ccam:`-Fehler.

### Reparieren, was sich gefahrlos reparieren lässt

```sh
ccam doctor --fix
```

`--fix` führt dieselben Prüfungen aus und repariert dann, was ohne Datenverlust geht: Dateien, die es ersetzt, kommen vorher in einen Sicherungsordner, und jede Reparatur ist unter [So funktioniert es](#how-it-works) beschrieben. Jeder reparierte Befund endet mit `→ fixed` und zählt nicht mehr als Problem:

```console
$ ccam doctor --fix
 ✔ General   ✔ personal   ⚠ work

 ╭─ ✔ General ───────────────────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp → fixed      │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✔ personal ──────────────────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700) → fixed        │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600) →   │
 │                fixed                                                      │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link → fixed     │
 │ ℹ              settings.json differed from the group's copy, which it now │
 │                uses; this account's copy is in                            │
 │                /home/me/.local/share/ccam/profiles/personal/.ccam-        │
 │                backup/20261023-212553/settings.json                       │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯
```

### Eine Reparatur vorab ansehen

```sh
ccam --dry-run doctor --fix
```

Mit `--dry-run` führt ccam alle Prüfungen aus, repariert aber nichts, auch nicht mit `--fix`. Die Ausgabe enthält die Befunde von `ccam doctor` und dazu, was `--fix` beiseitelegen würde:

```text
ℹ settings.json differs from the group's copy: --fix would use the group's, and move this account's copy to /home/me/.local/share/ccam/profiles/personal/.ccam-backup/20261023-212543/settings.json
```

## So funktioniert es

Die Prüfungen laufen in einer festen Reihenfolge, und die Befunde erscheinen in einem Kasten pro Konto. ccam lädt `~/.config/ccam/config.toml` und führt die Prüfungen aus. Jeder Befund nennt das Konto, zu dem er gehört, und den geprüften Bereich. Danach ordnet ccam die Befunde den Kästen zu. Ein Probelauf repariert nie etwas, auch nicht mit `--fix`.

<!-- motion:doctor-checks -->

Der mittlere Block läuft einmal pro Konto. Die Prüfungen und was `--fix` jeweils tut:

1. **Claude Code-Version**. Sucht die Binärdatei `claude` auf demselben Weg wie ein Start und führt `claude --version` aus. Eine fehlende Binärdatei, ein `claude_bin`, das keine ausführbare Datei ist, oder ein fehlschlagendes `--version` ist ein Fehler. Keine Reparatur.
2. **Zugangsdaten in der Umgebung**. Warnt, wenn `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` oder `ANTHROPIC_AUTH_TOKEN` gesetzt ist: Jedes Konto, das aus dieser Shell startet, erbt die Variable, und Claude Code zieht sie der eigenen Anmeldung des Kontos vor. Keine Reparatur: Entferne die Variable selbst.
3. **Ordner**. Ein fehlender Kontoordner ist ein Fehler und beendet die Prüfungen dieses Kontos. Sind Berechtigungsbits für die Gruppe oder für andere gesetzt, ist das eine Warnung. `--fix` führt `chmod 0700` aus. Ein importiertes `~/.claude` mit einer eigenen `.claude.json` neben `~/.claude.json` ergibt eine Information: `ccam main` und einfaches `claude` führen dann getrennte Anmeldedaten und MCP-Server. Windows kennt keine Berechtigungsbits, deshalb entfallen dort diese Prüfung und die `0600`-Prüfung weiter unten. Den Ordner in deinem Benutzerprofil schützt seine Zugriffsliste.
4. **Anmeldedatei**. ccam prüft `.credentials.json` mit `lstat`. Ein symbolischer Link ist ein Fehler, weil jedes Konto ein eigenes Token haben muss. Diesen Fehler repariert ccam nicht. Ein anderer Modus als `0600` ist eine Warnung. `--fix` führt `chmod 0600` aus.

   Danach liest ccam die Anmeldung (unter macOS zuerst aus dem Schlüsselbund). Fehlt die Anmeldung oder steht in der Anmeldedatei keine, gibt es eine Warnung mit Verweis auf `ccam login <name>`. Ein abgelaufenes Refresh-Token oder eine Anmeldung, die Claude Code gelöscht hat, nachdem der Server sie abgelehnt hatte, ergibt den Fehler `` login expired → `ccam login <name>` ``. Ein abgelaufenes Zugriffstoken ist nur eine Information, weil Claude Code es beim nächsten Start erneuert. Eine Anmeldung in der Windows-Anmeldeinformationsverwaltung ist ebenfalls eine Information, da ccam sie nicht lesen kann. Bei einer gültigen Anmeldung stehen die E-Mail-Adresse, mit der der Ordner gerade angemeldet ist, und der Tarif dabei (`login valid (dev@company.com, Claude Team · Acme)`). Nichts davon repariert ccam selbst. `ccam login --expired` meldet jedes Konto neu an, bei dem das nötig ist.
5. **Geteilte Links**. Vergleicht jeden Pfad, den ein Element teilen kann, mit den Gruppen des Kontos und verwendet dafür nur `lstat` und `readlink`. Gemeldet werden fünf Fälle: ein fehlender Link, ein Link, der woandershin zeigt, eine echte Datei an der Stelle eines Links, ein übrig gebliebener Link für ein Element, das inzwischen lokal ist, und ein korrekter Link, dessen Gruppenordner fehlt (`the group folder it links to is missing (…), so Claude Code cannot save there (ccam doctor --fix makes it)`; ein Start prüft das nicht). Ein fehlender Link und ein fehlender Gruppenordner sind Warnungen, die übrigen Fälle Fehler.

   ccam meldet auch ein Zurückkopieren aus der Gruppe, das auf halbem Weg abgebrochen ist: `--fix` setzt eine vollständige, bereitgelegte Kopie an ihren Platz. Hat ein Start den Pfad inzwischen neu angelegt, nennt ccam stattdessen den Ordner mit der vollständigen Kopie, damit du das selbst klären kannst. Pfade, die in einer späteren ccam-Version zu einem Element hinzugekommen sind (`file-history/`, `tasks/` und `paste-cache/` beim Verlauf, `keybindings.json` bei den Einstellungen), sind nur eine Warnung, solange das Konto noch eine eigene Kopie hat: `is not shared with the group yet (ccam doctor --fix shares it; if the group has its own copy, that one is kept and this one backed up)`. Ihretwegen bricht ein Start nie ab.
6. **Unbekannte Einträge**. Listet Namen auf der obersten Ebene des Kontoordners auf, die ccam nicht kennt, als Hinweis darauf, dass sich die Ordnerstruktur von Claude Code geändert hat. Nur eine Information.
7. **Plugin-Pfade**. Plugin-Register (`installed_plugins.json`, `known_marketplaces.json`) speichern absolute Pfade. Pfade im `plugins/` einer Gruppe, die durch den Ordner eines bestimmten Kontos führen, gehen kaputt, sobald dieses Konto entfernt oder umbenannt wird. `--fix` schreibt sie auf den Gruppenordner um, in einem einzigen atomaren Schreibvorgang der Registerdatei.
8. **MCP-Server**. Lädt die `mcp.json` jeder Gruppe einmal. Eine Datei, die sich nicht lesen lässt, ist ein Fehler, ein Server mit ungültiger Definition eine Warnung. Server in der `~/.claude.json` von einfachem `claude`, die kein Konto lädt, ergeben eine Warnung mit dem Befehl `ccam migrate --mcp`, der sie kopiert (mit `--group <a|b>`, wenn mehrere Gruppen MCP teilen). Server, die nur ein Konto einer Gruppe hat, ergeben eine Information mit dem Befehl `ccam mcp import`, der sie teilt. Ist ein Konto bei MCP-Servern nicht angemeldet, bei denen andere Konten angemeldet sind, bekommt es eine Warnung, sich mit `/mcp` anzumelden (ccam kopiert nie Anmeldungen). Keine Reparatur.
9. **Antwortformat der Nutzungsabfrage**. Fragt den Nutzungs-Endpunkt ohne Cache für ein Konto nach dem anderen ab, bis eines antwortet, alles innerhalb eines einzigen Timeouts von 4 Sekunden. Mit `usage_source = "claude"` fragt ccam stattdessen Claude Code für ein Konto. Lässt sich die Antwort nicht mehr auswerten, warnt ccam, dass `ccam usage` auf den Cache der Statuszeile ausweicht. Hat kein Konto geantwortet, meldet ccam das als Information (`could not check the usage response format: …`). Das ist die einzige Prüfung, die das Netzwerk nutzt.
10. **Kurzbefehle**. Nur wenn ein Konto einen Kurzbefehl hat. Fehlende Links in `~/.local/bin` sind eine Warnung, ebenso Kurzbefehle, die ccam angelegt hat und die noch eine ältere, inzwischen ersetzte oder verschobene ccam-Version starten (`shortcuts in <bin> that run another ccam (one replaced or moved): …`). `--fix` legt Links nur dann an oder erneuert sie, wenn ccam sie selbst angelegt und in `~/.local/state/ccam/shortcuts.json` vermerkt hat. Andere Dateien fasst es nie an. Die Warnung endet nur dann mit `→ fixed`, wenn ccam jeden dieser Links anlegen konnte. Klappt das bei einem nicht, steht der Grund dabei. Ein Kurzbefehl, der ein anderes, noch installiertes ccam startet, funktioniert. `ccam doctor` führt ihn deshalb nur als Information auf, und `--fix` richtet ihn auf diese ccam-Binärdatei aus. Ein bin-Ordner, der nicht im `PATH` liegt, ist eine Warnung und wird nicht repariert.
11. **Ordner**. Nur wenn es Einträge von [`ccam folder`](/features/folder) gibt. Ein Eintrag, dessen Konto nicht existiert, ist ein Fehler, ein Eintrag, dessen Ordner verschwunden ist, eine Warnung. Beides repariert ccam nicht, weil das Entfernen eines Eintrags ändern würde, welches Konto dort startet.
12. **Gruppen und Einstellungen**. Warnungen gibt es für ein Gruppenmitglied, das kein Konto ist, für ein Konto, dessen Name inzwischen ein ccam-Befehl ist (starte es mit `ccam run <name>` oder benenne es um), für ein unbekanntes `theme` oder `usage_source` und für Zeilen in `config.toml`, die ccam nicht liest. Letzteres ist meist eine Einstellung, die unter einer Tabelle `[[group]]`, `[[profile]]` oder `[[folder]]` steht und dadurch zu dieser Tabelle gehört (`config.toml line 43: relay is read as part of the [profile.login] table above it; settings for all accounts go above the first [[group]], [[profile]] or [[folder]]`). Befehle, die die Konfiguration ändern, laufen erst wieder, wenn das behoben ist. Keine Reparatur.
13. **Anmeldungen**. Liest aus der `.claude.json` jedes Ordners, mit welchem Konto er angemeldet ist. Ist ein Ordner inzwischen mit einem anderen Konto angemeldet als dem, das `ccam login` vermerkt hat (zum Beispiel nach `/login` in einer Sitzung), ist das eine Warnung. Bei einem Konto ohne solchen Vermerk, etwa einem importierten oder einem, das eine ältere ccam-Version angelegt hat, vergleicht ccam die gespeicherte E-Mail-Adresse. Ebenfalls eine Warnung ist ein Ordner, der mit demselben Claude-Konto angemeldet ist wie ein anderer: Die beiden teilen sich ihre Nutzungslimits. Enthält ein Ordner dasselbe Anmeldetoken wie ein anderer, weil er kopiert wurde (auch das `~/.claude` von einfachem `claude` zählt dazu), ist das ein Fehler, denn der Ordner, der das Token zuerst erneuert, meldet den anderen ab. Führe `ccam login <name>` aus, damit der Ordner ein eigenes bekommt. Keine Reparatur.
14. **`auto_switch`**. Nur bei `auto_switch = true`. Eine Information im Kasten `General` erklärt, was `auto_switch` tut, und verlinkt auf [die Beschreibung](/features/auto-switch). Für jeden Tarif mit Plätzen unter den Konten (Claude Team, Claude Enterprise) nennt eine Zeile die betroffenen Konten, sagt, dass `auto_switch` eine Sitzung zwischen Plätzen einer Organisation verschiebt, zitiert die Regel von Anthropic zu Plätzen mit dem Link zum Hilfe-Center und überlässt dir die Entscheidung. Claude Code-Versionen vor 2.1.214, die Hooks ihren Prozess (`CLAUDE_PID`) nicht mitteilen, ergeben dort eine Warnung, weil sich dann keine Sitzung verschieben lässt.

    Ein Konto ohne ccam-Plugin oder mit ausgeschaltetem Plugin bekommt in seinem eigenen Kasten eine Warnung mit dem Befehl, der das in Claude Code behebt: `auto_switch is on, but work does not have the ccam plugin, so its sessions are not moved. In Claude Code as work: /plugin install ccam --marketplace jhyunwoo/ccam` (oder `/plugin enable ccam@ccam`). Konten mit API-Schlüssel bleiben außen vor. Unter Windows gibt es nur die Zeile `auto_switch is ignored on Windows; with relay = true, /ccam:switch followed by /exit still moves a conversation to another account.` Keine Reparatur.

Noch vor den Konten prüft ccam, ob eine **Gruppenänderung** auf halbem Weg stehen geblieben ist. Das ist ein Fehler im Kasten `General`: ``the last group change stopped halfway (ccam doctor --fix finishes it; noted in ~/.local/state/ccam/group-change.json)``. `--fix` schließt sie in der geplanten Reihenfolge ab, mit den Antworten, die du zu ihren Konflikten gegeben hast. Bis dahin beginnt keine andere Gruppenänderung, kein Umbenennen und kein Entfernen. Bis sie abgeschlossen ist, legt ccam für die beteiligten Konten nur fehlende Links an. Lässt sie sich nicht abschließen, weist der Fehler darauf hin, dass du mit dem Löschen dieser Datei den Rest der Änderung aufgibst.

`ccam --dry-run doctor --fix` zeigt die Reihenfolge (`--fix finishes it in its order (b, a, c), with the answers given to its conflicts`) und was der Teil jedes Kontos beiseitelegen würde. Eine Gruppenänderung, die ein anderer ccam-Prozess gerade ausführt, ist eine Information, und solange sie läuft, repariert `--fix` keine geteilten Links (`its share links are not repaired while another ccam changes the groups; …`). Während `--fix` repariert, hält es die Sperre `~/.local/state/ccam/group-change.lock`, und nach dem Abschluss einer Änderung liest es `config.toml` neu ein.

### Geteilte Links reparieren

Beim Start legt ccam einen fehlenden Link sofort an, bricht aber bei allem ab, was Daten kosten könnte, und verweist hierher:

```console
$ ccam work
ccam: stopped because of share link problems:
  /home/me/.local/share/ccam/profiles/work/CLAUDE.md: set to shared but is a real file, not a link
Repair them with `ccam doctor --fix`, then run again
```

Bei jedem Problem mit geteilten Links plant `--fix` das Teilen des Kontos neu, mit den aktuellen Einstellungen als altem und neuem Zustand zugleich, und führt den Plan aus. ccam leitet jeden Schritt aus dem ab, was auf der Festplatte liegt, und kommt so zum selben Plan wie eine Änderung mit `ccam group`. Die Reparatur folgt also denselben Regeln wie der Beitritt zu einer Gruppe.

<!-- motion:doctor-repair -->

Hier ist `settings.json` eine echte Datei. Weil die Gruppe bereits eine andere `settings.json` hat, greift beim Konflikt die Standardwahl `keep group`: Die Kopie der Gruppe bleibt. Die Datei des Kontos wandert nach `.ccam-backup/<time>/settings.json` im Kontoordner, und ccam verlinkt den Pfad mit der Gruppe. `--fix` meldet das: `settings.json differed from the group's copy, which it now uses; this account's copy is in …`. Weitere Fälle:

- Hat die Gruppe noch keine Kopie, wandert die Datei des Kontos in die Gruppe und wird ihr erster Inhalt.
- Bei einem Ordner wandern Dateien, die der Gruppe fehlen, in die Gruppe. Dateien, die mit der Kopie der Gruppe übereinstimmen, löscht ccam. Abweichende kommen in die Sicherung, und ein Hinweis nennt sie (`projects: 1 file differs from the group's copy (-w/memory/MEMORY.md); the group's is kept, the account's stays in …`).
- Einen fehlenden Gruppenordner legt ccam zuerst an.
- Bei `history.jsonl` ist die Standardwahl `merge by line`: erst die Zeilen der Gruppe, dann deine neuen. Die bisherige Kopie der Gruppe sichert ccam in `.ccam-backup/<time>/group/`.
- Einen Link auf eine andere Gruppe ersetzt ccam. Ein Link auf einen Ordner außerhalb von ccam kommt in die Sicherung, und ist die Gruppe leer, wird sein Inhalt zu ihrem ersten Inhalt.
- Einen übrig gebliebenen Link für ein Element, das inzwischen lokal ist, entfernt ccam, und das Konto bekommt eine Kopie des Gruppeninhalts.

Abgesehen vom Entfernen von Links und vom Löschen von Dateien, die mit der Kopie der Gruppe übereinstimmen, verschiebt jeder Schritt Daten in die Gruppe oder in den Sicherungsordner. Dabei geht nichts verloren.

## Sicherheit und Sonderfälle

- Ein einfaches `ccam doctor` ändert nie etwas. Wenn du in Skripten sichergehen willst, kombiniere `--dry-run` mit `--fix`.
- Läuft ein Konto, egal wie Claude Code gestartet wurde, legt `doctor --fix` dafür nur fehlende Links und fehlende Gruppenordner an. Dabei geht nichts verloren. Bleibt danach noch etwas zu tun, hängt es `` is running; quit Claude Code there, then run `ccam doctor --fix` again to repair the rest `` an, denn die Sitzung schreibt weiter in die Dateien, die eine Reparatur verschieben würde.
- Schlägt die Reparatur der geteilten Links fehl, meldet ccam für dieses Konto `could not repair share links: <error>` und überspringt dort die Prüfung auf unbekannte Einträge. Die anderen Konten prüft ccam trotzdem.
- Bricht eine Änderung mit `ccam group` auf halbem Weg ab, sind die neuen Gruppen schon gespeichert, und die Änderung ist in `~/.local/state/ccam/group-change.json` vermerkt. ccam fordert dich auf, sie mit `ccam doctor --fix` abzuschließen. Der Befehl führt den Rest aus, MCP-Schritte eingeschlossen.
- Eine `.credentials.json`, die ein symbolischer Link ist, eine abgelaufene Anmeldung und Zugangsdaten in Umgebungsvariablen meldet ccam, ändert sie aber nie.
- Umgeschriebene Plugin-Register schreibt ccam atomar, kopiert sie aber nicht nach `.ccam-backup/`.

## Siehe auch

- [Zwischen Konten teilen](/features/share)
- [Eine vorhandene Einrichtung kopieren](/features/migrate)
- [Befehlsreferenz](/docs/commands)
