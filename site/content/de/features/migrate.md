---
title: "Eine vorhandene Einrichtung kopieren"
description: "ccam migrate kopiert die Einstellungen, CLAUDE.md, Erweiterungen und MCP-Server eines vorhandenen ~/.claude in eine ccam-Gruppe."
updated: 2026-12-15
order: 12
translation: machine
sourceHash: "0f97e5a6c58b"
---

Hast du Claude Code schon vor ccam benutzt, liegt deine Einrichtung in `~/.claude` und `~/.claude.json`. `ccam migrate` kopiert sie in eine Gruppe, sodass jedes Konto, das diese Elemente über die Gruppe teilt, mit der Einrichtung startet, die du schon hast. ccam liest den Quellordner nur, und einfaches `claude` funktioniert weiter wie bisher. Führe den Befehl einmal nach deinem ersten `ccam add` aus. Enthält `~/.claude.json` MCP-Server, weist das erste `ccam add` in einem Tipp darauf hin.

Danach beobachtet das [Dashboard](/features/dashboard#copying-what-claude-gained) `~/.claude` von selbst: Installiert ein Tool dort einen Skill, ein Plugin oder einen MCP-Server, bietet es an, das Neue in jedes Konto zu kopieren. `ccam migrate` bleibt der Weg, von Hand zu kopieren, Element für Element oder in eine Gruppe, die du nennst.

## Verwendung

### Mit der Checkliste kopieren

```sh
ccam migrate
```

`ccam migrate` kopiert aus `~/.claude` in die Gruppe `default`. In einem Terminal, ohne Elementoptionen und ohne `--yes`, zeigt ccam zuerst eine Checkliste:

```console
 Copy into group default

 From /home/me/.claude
 Choose what to copy (Space to toggle)
 ❯ [✔] MCP servers
   [✔] settings.json
   [✔] global CLAUDE.md
   [✔] skills, agents, commands, plugins
   [ ] conversation history

 space to toggle · enter to show the plan · esc to cancel
```

Die Leertaste (oder `x`) schaltet das Element unter dem Cursor um, die Pfeiltasten oder `j`/`k` bewegen den Cursor, Enter zeigt den Plan, und Esc, `q` oder Ctrl+C gibt `Cancelled.` aus. Elemente, für die die Quelle nichts enthält, sind mit `not found` markiert. Wählst du alles ab, gibt ccam `Nothing selected.` aus und beendet sich.

Dann gibt ccam den Plan aus und fragt, bevor es kopiert:

```console
$ ccam migrate --yes
Copy from /home/me/.claude into group default (/home/me/.local/share/ccam/groups/default):
  mcp         ~/.claude.json  new: fs, linear
              sign-ins        not copied (a sign-in works for one account only); sign in with /mcp: linear in personal, work
  settings    settings.json   new: 61 B
              not found, skipped: keybindings.json
  memory      CLAUDE.md       new: 11 B
  extensions  agents/         add 1 file the group lacks (6 B)
              skills/         add 1 file the group lacks (13 B)
              not found, skipped: commands/, plugins/, output-styles/, rules/
  Conversation history (projects/, history.jsonl) is not included; add --history to copy it.
✓ Copied into group default: 2 MCP servers, settings.json, CLAUDE.md, agents/, skills/
MCP sign-ins are not copied (a sign-in works for one account only). Sign in with /mcp to linear in personal, work.
Group default: personal, work
```

Eine Gruppe wirkt sich nur auf ihre eigenen Konten aus und nur auf die Elemente, die sie teilt. Deshalb nennt die Zusammenfassung die Konten der Gruppe. Teilt die Gruppe eines der kopierten Elemente nicht oder fehlen ihr manche Konten, gibt ccam die Befehle `ccam group set <group> --add <items>` und `ccam group join <group> <accounts>` aus, die das ändern.

### Den Plan vorab ansehen

```sh
ccam --dry-run migrate
```

`--dry-run` gibt den Plan aus und hält vor jeder Rückfrage und jedem Kopieren an. Die Checkliste erscheint trotzdem, sodass du dir eine Auswahl vorab ansehen kannst.

### Elemente ohne Checkliste wählen

```sh
ccam migrate --settings --mcp
ccam migrate --history --yes
```

Mit Elementoptionen kopiert ccam nur die genannten Elemente und zeigt keine Checkliste:

- `--settings`: `settings.json`;
- `--memory`: die globale `CLAUDE.md`;
- `--extensions`: `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/` und `rules/`;
- `--mcp`: die Benutzer-MCP-Server (`mcpServers` in `.claude.json`);
- `--history`: der Gesprächsverlauf (`projects/` und `history.jsonl`).

`-y` oder `--yes` kopiert ohne Rückfrage und behält bei einem Konflikt die Kopie der Gruppe. Gibst du keine Elementoptionen an und zeigt ccam keine Checkliste, weil kein Terminal vorhanden ist oder du `--yes` angegeben hast, kopiert es alles außer dem Gesprächsverlauf. Den lässt es standardmäßig weg, weil `projects/` groß werden kann.

### Aus einem anderen Ordner oder in eine andere Gruppe kopieren

```sh
ccam migrate ~/.claude-work --group work
```

Das Ordnerargument nennt den Claude Code-Ordner, aus dem ccam kopiert. Fehlt es, nimmt ccam `~/.claude`. `-g` oder `--group` nennt die Zielgruppe. Ohne die Option ist das `default`. Die Namen `on`, `off`, `local` und `none` lehnt ccam ab, zum Beispiel mit `"off" cannot be a group name`.

## So funktioniert es

ccam erstellt einen vollständigen Plan, bevor es irgendetwas kopiert: Es wählt die Elemente aus, liest die Quelle und die Gruppe und plant jeden Pfad. ccam schreibt erst, wenn du bestätigst.

1. **Die Quelle finden.** ccam lehnt einen Pfad ab, der fehlt, kein Ordner ist oder keinen bekannten Claude Code-Eintrag enthält. Geht es nur um MCP-Server, ist ein leeres oder fehlendes `~/.claude` in Ordnung, solange `~/.claude.json` Server enthält. ccam sucht die `.claude.json`, die zum Ordner gehört: darin, oder bei einem `~/.claude` ohne eigene Datei die `~/.claude.json` daneben. Dort legt Claude Code sie ab, wenn `CLAUDE_CONFIG_DIR` nicht gesetzt ist.
2. **Elemente Pfaden zuordnen.** Jeder Pfad stammt aus derselben Positivliste, die auch Gruppen verwenden. Die MCP-Server liest ccam aus `.claude.json`, indem es gezielt nach diesem einen Schlüssel sucht, statt die ganze Datei zu parsen.
3. **Kopieren, nie verschieben.** Dateien landen in `~/.local/share/ccam/groups/<group>/`, und zwar über eine temporäre Datei neben dem Ziel, die ccam anschließend umbenennt. So hinterlässt ein unterbrochener Kopiervorgang nie eine halbe Datei. MCP-Server schreibt ccam in die `mcp.json` der Gruppe, während es deren Sperre hält: Ein Server, den ein anderer ccam-Prozess in der Zwischenzeit hinzufügt, bleibt erhalten, und die Kopien, die für [Remote Control](/guides/remote-control) angelegt wurden, aktualisiert ccam danach.

Jedes Element ordnet einen Quellpfad einem Gruppenpfad zu:

<!-- motion:migrate-items -->

Die beiden Zeilen für den Verlauf sind gestrichelt, weil ccam sie nur mit `--history` kopiert. `.credentials.json` und `.claude.json` stehen auf der Liste der Dateien, die ccam nie teilt, und gelangen nie in die Gruppe: ccam bricht mit einem internen Fehler ab, falls eine davon je unter den Pfaden auftaucht, und beim Durchlaufen des Ordners überspringt es sie anhand des Namens.

Jeder Pfad bekommt einen Zustand, und genau den beschreibt jede Zeile des Plans:

<!-- motion:migrate-states -->

- **Fehlend**: nicht in der Quelle oder eine Datei, wo ein Ordner erwartet wird. Im Plan steht dafür pro Element einmal `not found, skipped`.
- **Verlinkt**: Der Quellpfad führt bereits auf die Kopie der Gruppe, zum Beispiel wenn die Quelle ein Profilordner von ccam ist.
- **Gleich**: Die Gruppe hat bereits denselben Inhalt.
- **Neu**: Der Gruppe fehlt der Pfad, also kopiert ccam ihn vollständig.
- **Zusammenführen**: ein Ordner auf beiden Seiten. ccam ergänzt nur die Dateien, die der Gruppe fehlen. Abweichende Dateien bleiben so, wie die Gruppe sie hat, und der Plan meldet `group copies kept`. Bei `plugins/` führt ccam die Register `installed_plugins.json` und `known_marketplaces.json` zusammen und schreibt die absoluten Plugin-Pfade so um, dass sie auf den Ordner der Gruppe zeigen.
- **Konflikt**: eine Datei auf beiden Seiten mit unterschiedlichem Inhalt. Du entscheidest pro Datei: `keep group`, `use mine` und zusätzlich `merge JSON` bei `.json`-Dateien (eine tiefe Zusammenführung, bei der die Gruppe bei widersprüchlichen Werten gewinnt) oder `merge by line` bei `history.jsonl`. Ein MCP-Server mit abweichender Definition ist ebenfalls ein Konflikt, mit `keep group` oder `use mine`. Die zuerst aufgeführte Wahl ist der Standard, wenn du Enter drückst. `--yes` behält immer die Kopie der Gruppe.

Die Checkliste funktioniert wie die von `ccam add`. Fehlende Elemente erkennt ccam, indem es die Pfade und die Liste der MCP-Server prüft.

### MCP-Anmeldungen

MCP-Server, die sich per OAuth anmelden, speichern ihre Tokens in der Anmeldedatei, in `.credentials.json` unter `mcpOAuth`, nicht in der Serverliste. ccam kopiert sie nicht. Eine kopierte Anmeldung enthält dasselbe Refresh-Token wie das Original, und der Server tauscht dieses Token bei der ersten Erneuerung aus: Jeder andere Inhaber, auch das Quell-`~/.claude`, ist dann bei diesem Server abgemeldet. Deshalb nennt die Zeile `sign-ins` des Plans für jeden kopierten Server, bei dem die Quelle angemeldet ist, die Konten der Gruppe, die sich selbst mit `/mcp` anmelden müssen, und die Zusammenfassung wiederholt das. Ein Eintrag ohne Token ist keine Anmeldung und wird nicht aufgeführt, ebenso wenig ein Konto, das schon eine eigene Anmeldung hat, oder ein Server, dessen Definition die Gruppe behält. ccam schreibt keine Anmeldedatei.

## Sicherheit und Sonderfälle

- ccam liest die Quelle nur. Es verschiebt, verlinkt oder ändert keine Datei darin und schreibt nie die Anmeldung der Quelle, auch nicht unter macOS, wo es sie unter Umständen aus dem Schlüsselbund liest.
- Bevor ccam eine Gruppendatei ersetzt, ob durch `use mine`, eine Zusammenführung oder neue MCP-Server in einer vorhandenen `mcp.json`, sichert es die Kopie der Gruppe in `<group>/.ccam-backup/<time>/`. Der Ordnername ist pro Lauf eindeutig, sodass zwei Läufe in derselben Sekunde sich nicht gegenseitig die Sicherungen überschreiben. Die Zusammenfassung gibt den Pfad aus.
- Mit `--yes` bleibt bei jedem Konflikt die Kopie der Gruppe erhalten, und ccam sagt dir, wie du stattdessen selbst wählst: Führe denselben Befehl ohne `--yes` aus.
- Würde sich nichts ändern, gibt ccam `Nothing to copy.` aus. Bleibt bei jedem Konflikt die Kopie der Gruppe, lautet die Meldung `Nothing to copy: the group keeps its own copies.`
- Scheitert ein Kopiervorgang mittendrin, bricht ccam mit `The source folder was not changed. Group files replaced so far are saved in` ab, gefolgt vom Sicherungsordner. Ein erneuter Aufruf kopiert die Dateien, die nicht vollständig kopiert wurden.
- Teilen mehrere Gruppen MCP, lauten die Befehle, die `ccam doctor`, `ccam ext` und `ccam mcp list` vorschlagen, `ccam migrate --mcp --group <a|b>`.
- Fehlt die Quelle, endet der Befehl mit `no Claude Code folder at <path>. Give the folder to copy from: ccam migrate <folder>`.

## Siehe auch

- [Zwischen Konten teilen](/features/share)
- [Prüfen und reparieren](/features/doctor)
- [Mehrere Claude Code-Konten auf einem Rechner nutzen](/guides/multiple-claude-code-accounts)
- [CLAUDE_CONFIG_DIR erklärt](/guides/claude-config-dir)
