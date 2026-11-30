---
title: "Zwischen Konten teilen"
description: "ccam-Gruppen teilen MCP-Server, settings.json, CLAUDE.md, Erweiterungen und den Gesprächsverlauf zwischen Claude Code-Konten. Jede Anmeldung bleibt getrennt."
updated: 2026-11-29
order: 7
translation: machine
sourceHash: "737df85c56b7"
---

Jedes Konto behält seine eigene Anmeldung. Alles andere lässt sich über **Gruppen** teilen: Eine Gruppe legt fest, welche Elemente sie teilt und welche Konten dazugehören. ccam verlinkt die Dateien dieser Konten mit einem gemeinsamen Ordner, `~/.local/share/ccam/groups/<group>/`, sodass eine Änderung in einem Konto in allen erscheint.

## Was sich teilen lässt

| Element | Was geteilt wird |
| --- | --- |
| `mcp` | MCP-Server: die `mcp.json` der Gruppe, die Claude Code beim Start übergeben wird ([Geteilte MCP-Server](/features/mcp)) |
| `settings` | `settings.json`: Berechtigungen, Hooks, Modell, Statuszeile |
| `memory` | die globale `CLAUDE.md` |
| `extensions` | `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/`, `rules/` |
| `history` | Gesprächsverlauf: `projects/` und `history.jsonl`, damit ein anderes Konto ein Gespräch fortsetzen kann |

Dein erstes Konto legt die Gruppe `default` an, die alles außer dem Gesprächsverlauf teilt. Spätere Konten treten ihr bei, sofern du nichts anderes angibst. Teilt keine der Gruppen eines Kontos ein bestimmtes Element, bleibt es im eigenen Ordner des Kontos.

Die Anmeldedateien `.credentials.json` und `.claude.json` werden nie geteilt. ccam verlinkt nur Pfade aus einer festen Liste, und diese beiden stehen nicht darauf.

## Gruppen

Die häufigste Änderung: Damit du Gespräche aus einem Konto in einem anderen fortsetzen kannst, nimm den Verlauf in die Gruppe auf:

```sh
ccam group set default --add history
```

Danach teilen sich alle Konten in `default` einen Gesprächsverlauf. Ein Konto kann in mehreren Gruppen sein, aber jedes Element kommt nur aus einer Gruppe. Willst du den Verlauf nur zwischen `work` und `side` teilen und nicht mit deinen anderen Konten, lass ihn aus `default` heraus und gib den beiden eine eigene Gruppe. In `config.toml` sieht das so aus:

```toml
[[group]]
name = 'default'
items = ['mcp', 'settings', 'memory', 'extensions']
members = ['personal', 'work', 'side']

[[group]]
name = 'team'
items = ['history']
members = ['work', 'side']
```

`ccam share work` zeigt, was ein Konto teilt und über welche Gruppe. Im Tab **Groups** des [Dashboards](/features/dashboard) kannst du dasselbe ändern. Drücke auf einem Konto `s`, um seine Gruppen zu wählen.

## Verwendung

Konten gibst du über Namen oder Nummer an, Elemente als kommagetrennte Liste aus `mcp`, `settings`, `memory`, `extensions` und `history`. Beim Hinzufügen eines Kontos wählst du seine Gruppen mit `ccam add --group <group>` (mehrfach möglich) oder `--no-group` ([Konten hinzufügen](/features/accounts)).

### Gruppen anzeigen

```sh
ccam group
ccam group show default
ccam share work
```

`ccam group` (oder `ccam group list`) listet die Gruppen auf, was jede teilt und welche Konten dazugehören. `ccam group show default` zeigt zusätzlich den Ordner der Gruppe und ihre MCP-Server. `ccam share work` betrachtet das Ganze von der anderen Seite: was ein einzelnes Konto teilt und über welche Gruppe.

```console
$ ccam group
Group    Shares                          Accounts
default  mcp settings memory extensions  personal, work, side
team     history                         work, side

$ ccam share work
Sharing for work
  mcp         MCP servers                        group default
  settings    settings.json                      group default
  memory      global CLAUDE.md                   group default
  extensions  agents, commands, skills, plugins  group default
  history     conversation history               group team
Groups: default, team. Change them with `ccam group`.
```

### Eine Gruppe anlegen

```sh
ccam group add team --items history --members work,side
```

`ccam group add` legt eine Gruppe an, die die mit `--items` angegebenen Elemente zwischen den mit `--members` angegebenen Konten teilt. `--members` kannst du weglassen und Konten später mit `ccam group join` hinzufügen. Die Kopien dieser Elemente wandern aus den Konten in den Ordner der Gruppe: Die erste Kopie füllt ihn, die übrigen werden damit zusammengeführt, und jede abweichende Datei bleibt in der Sicherung des jeweiligen Kontos ([Wenn ein Konto anfängt zu teilen](#when-an-account-starts-sharing)). Mit `--from <account>` bestimmst du, wessen Kopie zuerst hineinkommt. Ohne die Option kommt zuerst das Standardkonto, dann folgen die übrigen nach Nummer.

### Ändern, was eine Gruppe teilt

```sh
ccam group set default --add history
ccam group set default --remove history --fresh
ccam group set team --items history,memory --from work
```

Mit `--add` beginnen alle Konten der Gruppe, die Elemente zu teilen, mit `--remove` hören sie damit auf. Beide Optionen lassen sich zusammen angeben. `--items` setzt stattdessen die ganze Liste und lässt sich mit keiner der beiden kombinieren. Ein Konto, das ein Element nicht mehr teilt, behält eine Kopie des Gruppeninhalts. Mit `--fresh` beginnt es ohne Kopie (ein importierter Ordner behält trotzdem eine). `--from` funktioniert wie bei `ccam group add`.

### Konten aufnehmen und herausnehmen

```sh
ccam group join team personal
ccam group join team personal --replace
ccam group leave team side
```

`ccam group join team personal` nimmt `personal` in `team` auf. Ab dann teilt das Konto die Elemente der Gruppe. Bekommt ein Konto eines dieser Elemente schon aus einer anderen Gruppe, lehnt ccam ab. `--replace` nimmt es vorher aus jener Gruppe heraus. `ccam group leave team side` nimmt `side` heraus: Das Konto behält eine Kopie der Elemente der Gruppe, MCP-Server eingeschlossen, oder beginnt mit `--fresh` ohne sie ([Wenn ein Konto aufhört zu teilen](#when-an-account-stops-sharing)). Beide Befehle akzeptieren auch mehrere Konten auf einmal.

### Eine Gruppe umbenennen und entfernen

```sh
ccam group rename team pair
ccam group remove pair --leave
```

`ccam group rename team pair` benennt die Gruppe nur in der Konfiguration um, verschoben wird also nichts. `ccam group remove pair --leave` nimmt die Konten der Gruppe heraus, jedes mit einer Kopie der geteilten Elemente, und entfernt dann die Gruppe. Ohne `--leave` lehnt ccam eine Gruppe ab, die noch Konten hat ([Details](#renaming-removing-and-the-old-format)).

### Pläne, Rückfragen und Probeläufe

```sh
ccam --dry-run group set default --add history
```

Jeder Befehl, der Daten verschiebt, gibt einen Plan aus, fragt bei jeder Datei nach, die von der Kopie der Gruppe abweicht, und fragt `Proceed? [y/N]`, bevor er etwas ändert:

```console
$ ccam group set default --add history
Plan (paths in /home/me/.local/share/ccam):
personal: +history (group default)
  move     projects, history.jsonl: profiles/personal → groups/default (first content of the group)
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/personal → groups/default
work: +history (group default)
  merge    new files in projects: profiles/work → groups/default
  conflict profiles/work/history.jsonl ↔ groups/default/history.jsonl: merge by line
  back up  projects, history.jsonl: profiles/work → profiles/work/.ccam-backup/20261023-213057
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/work → groups/default
  Note: projects: 1 file differs from the group's copy (-home-me-code-app/s1.jsonl); the group's is kept, the account's stays in profiles/work/.ccam-backup/20261023-213057/projects
Proceed? [y/N]
```

`--dry-run` gibt den Plan aus und ändert nichts. `ccam group rename`, das ohnehin nichts verschiebt, lehnt die Option ab. `--prefer group|mine|merge` entscheidet jeden Konflikt auf dieselbe Weise, statt nachzufragen. `-y` oder `--yes` führt den Befehl ohne Rückfrage aus. Konflikte entscheidet dann `--prefer` oder der Standard der jeweiligen Datei ([Konflikte](#how-it-works)).

## Wenn ein Konto anfängt zu teilen

Wenn ein Konto anfängt, ein Element zu teilen (es tritt einer Gruppe bei, oder seine Gruppe nimmt das Element auf), geht ccam so vor:

1. ccam gibt einen Plan aus, der jede Datei nennt, die es für die einzelnen Konten verschieben, kopieren oder verlinken wird, und fragt, bevor es beginnt.
2. Es verschiebt die Dateien des Kontos in den Gruppenordner, wenn die Gruppe noch leer ist, oder ergänzt die Dateien, die der Gruppe noch fehlen.
3. Weicht dieselbe Datei auf beiden Seiten ab, fragt es, ob die Version der Gruppe bleiben, deine übernommen oder das JSON zusammengeführt werden soll.
4. Dein Original bewahrt es in `.ccam-backup/<time>/` im Kontoordner auf.
5. Es ersetzt das Original durch einen Link auf die Gruppe.

Gesprächsdateien sind nach ihrer Sitzungs-ID benannt, deshalb lassen sich die Verläufe mehrerer Konten ohne Konflikte zusammenführen.

ccam ändert ein Konto nicht, solange Claude Code mit diesem Konto läuft, egal wie es gestartet wurde (Hintergrundsitzungen eingeschlossen), denn die Sitzung schreibt weiter in die Dateien, die gerade verschoben werden. Beende sie also zuerst. Direkt vor dem Speichern prüft ccam noch einmal und bemerkt so auch eine Sitzung, die gestartet wurde, während ccam auf deine Antwort gewartet hat.

## Wenn ein Konto aufhört zu teilen

```sh
ccam group leave team work
ccam group set default --remove history
```

`ccam group leave team work` nimmt ein Konto aus einer Gruppe heraus, und `ccam group set default --remove history` sorgt dafür, dass eine ganze Gruppe ein Element nicht mehr teilt. In beiden Fällen entfernt ccam den Link, und das Konto bekommt eine eigene Kopie des aktuellen Gruppeninhalts. Die MCP-Server der Gruppe kommen in seine eigene `.claude.json`, neben die Server, die es selbst hat. Mit `--fresh` beginnt es stattdessen leer. Der Plan listet dann die MCP-Server auf, die nicht mehr geladen werden. Ein importierter Ordner wie `~/.claude` behält immer eine Kopie. Für die anderen Konten behält die Gruppe ihren Inhalt.

## Eine vorhandene Einrichtung kopieren

Hast du Claude Code schon vor ccam benutzt, liegen deine Einstellungen in `~/.claude` und deine MCP-Server in `~/.claude.json`. `ccam migrate` kopiert sie in eine Gruppe, sodass jedes Konto, das diese Elemente teilt, sie bekommt:

```sh
ccam migrate
```

ccam zeigt, was es kopieren wird, und fragt vorher nach. `~/.claude` liest es nur, eine Anmeldung kopiert es nie, und den Gesprächsverlauf kopiert es nur mit `--history`. Checkliste, Optionen und MCP-Anmeldungen beschreibt [Eine vorhandene Einrichtung kopieren](/features/migrate).

## MCP-Server

Claude Code speichert MCP-Server zusammen mit der Anmeldung in `.claude.json`, deshalb lässt sich diese Datei nicht teilen. ccam hält die Server einer Gruppe stattdessen in deren `mcp.json` und startet Claude Code mit `--mcp-config=<group>/mcp.json`:

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp list
```

Ein Server, den du in einer Sitzung mit `claude mcp add` hinzufügst, bleibt in diesem Konto. Beim nächsten Start des Kontos nennt ccam ihn zusammen mit dem Befehl, der ihn in die Gruppe verschiebt (`ccam mcp import work gh`). Server, die sich per OAuth anmelden, speichern ihre Anmeldung in den Anmeldedaten des jeweiligen Kontos. Melde dich deshalb in jedem Konto einmal mit `/mcp` an. Die Befehle, die Strategie `sync` und Remote Control beschreibt [Geteilte MCP-Server](/features/mcp).

## Zwei Konten im selben Ordner

Konten, die den Gesprächsverlauf teilen, schreiben in dieselben Dateien. Startest du eine zweite Claude Code-Sitzung in einem Ordner, in dem schon ein anderes Konto derselben Gruppe läuft, warnt ccam dich und fragt, ob du fortfahren willst.

## So funktioniert es

Die beteiligten Dateien:

- `~/.config/ccam/config.toml`: die Einträge `[[group]]` mit `name`, `items`, `members` und, wenn der Ordner anders heißt, `dir`.
- `~/.local/share/ccam/profiles/<name>/`: das `CLAUDE_CONFIG_DIR` des Kontos.
- `~/.local/share/ccam/groups/<folder>/`: die geteilten Kopien.

Beim Lesen von `config.toml` löst ccam die Gruppen jedes Kontos in einen Ordner pro Element auf. Bei fünf Konten dauert das etwa 25 µs, ein Start liest also weiterhin nur `config.toml`. Eine Konfiguration, in der ein Konto ein Element aus zwei Gruppen bekäme, gilt als Fehler, und nichts startet, bis er behoben ist.

Jede Änderung läuft über eine Kopie der Konfiguration:

1. Der Befehl bearbeitet die Kopie und prüft dabei die Regeln.
2. ccam vergleicht alt und neu und erstellt für jedes Konto, dessen Elemente sich ändern, einen Plan. Die Pläne entstehen nacheinander, und jeder sieht, was die früheren in die Gruppenordner legen werden. So verschiebt nur das erste Konto seine Kopie hinein. Die erste Kopie der Gruppe kommt, in dieser Reihenfolge, aus dem Gruppenordner (wenn er schon eine hat), aus dem Konto von `--from`, aus dem Standardkonto und dann aus den übrigen Konten nach Nummer.
3. ccam lehnt ab, wenn eines dieser Konten läuft, egal wie Claude Code gestartet wurde (``work is running; quit Claude Code there first, then change the groups (`ccam agents` lists the sessions)``), und unter Windows ohne Entwicklermodus, wenn eine Datei einen Link bräuchte.
4. ccam löst Konflikte (per Rückfrage oder mit `--prefer`), gibt den Plan aus und bittet um Bestätigung.
5. Direkt vor dem Speichern prüft ccam noch einmal. Wurde ein Konto gestartet, während ccam auf deine Antworten wartete, bricht die Änderung ab. Dasselbe gilt, wenn ein anderer ccam-Prozess inzwischen dieselben Gruppen geändert hat (`the groups changed while this plan waited; nothing was moved, make the change again`). ccam speichert die neue Konfiguration, bevor sich irgendetwas bewegt, und vermerkt die Änderung in `~/.local/state/ccam/group-change.json`. Bleibt ein Schritt auf halbem Weg stehen, bleibt auch der Vermerk: `ccam doctor --fix` führt die Änderung in ihrer Reihenfolge zu Ende, mit den Antworten, die du gegeben hast, MCP-Schritte eingeschlossen. Bis dahin beginnt keine andere Gruppenänderung (``the last group change stopped halfway; finish it with `ccam doctor --fix` first``).
6. Zuerst laufen die MCP-Schritte. Nehmen Konten Erweiterungen aus einer Gruppe heraus, richtet ccam die Plugin-Listen der Gruppe überall dort auf den Gruppenordner aus, wo ihre Pfade durch den Ordner eines Kontos führen (`group plugin lists:` im Plan). Dann laufen die Pläne der Reihe nach. Jeder Schritt verschiebt Daten in die Gruppe oder in den Sicherungsordner. Nur Dateien, die mit der Kopie der Gruppe identisch sind, löscht ccam, statt sie zu sichern.

ccam führt eine Positivliste der Pfade, die jedes Element abdeckt. Was nicht darauf steht, kann nie in eine Gruppe gelangen. Außerdem führt ccam `.credentials.json` und `.claude.json` ausdrücklich als nie geteilt und bricht mit einem internen Fehler ab, falls eine der beiden jemals in der Liste auftaucht. Das Element `mcp` hat keine Pfade: Die Serverliste steckt in `.claude.json`, deshalb läuft das [Teilen von MCP-Servern](/features/mcp) über die `mcp.json` der Gruppe.

Das passiert mit einem einzelnen Ordner, `projects/`, wenn `side` anfängt, den Verlauf zu teilen, und die Gruppe schon Inhalt hat:

<!-- motion:share-on -->

Hat die Gruppe unter diesem Pfad noch nichts, ist das Konto das erste, das ihn teilt, und sein Ordner wandert unverändert dorthin. Andernfalls kommt jede Datei, die der Gruppe fehlt, in die Gruppe. Dateien, die es auf beiden Seiten gibt, bleiben im Ordner des Kontos, sodass die Version der Gruppe erhalten bleibt. Dateien, die mit denen der Gruppe identisch sind, löscht ccam, und der Plan nennt die abweichenden (`Note: projects: 1 file differs from the group's copy (…); the group's is kept, the account's stays in …`).

Danach kommt der Ordner des Kontos nach `.ccam-backup/<time>/` im Kontoordner, und ein Link tritt an seine Stelle. Ist der Eintrag der Gruppe selbst ein Link auf den Eintrag des beitretenden Kontos, ersetzt der Inhalt des Kontos diesen Link in der Gruppe. Gesprächsdateien sind nach ihrer Sitzungs-ID benannt, daher lassen sich die Verläufe mehrerer Konten ohne Kollisionen zusammenführen. Die Register in `plugins/` speichern absolute Pfade, die durch den Kontoordner führen. ccam richtet sie auf den Ordner der Gruppe aus und führt die Einträge des Kontos mit einem Register zusammen, das die Gruppe bereits hat.

Beim Austritt läuft es umgekehrt:

<!-- motion:share-off -->

ccam kopiert den aktuellen Inhalt der Gruppe zuerst nach `.ccam-backup/incomplete-<name>` im Kontoordner und ersetzt den Link erst, wenn die Kopie vollständig ist. Bricht das Kopieren ab, bleibt der Link, wo er ist, und `ccam doctor --fix` kopiert erneut (der Plan eines solchen Abschlusses zeigt `restore <entry>: … (copied back from the group before a stop)`). Für die anderen Konten behält die Gruppe ihren Inhalt.

- ccam entfernt den Link nur, wenn er noch genauso in den Gruppenordner zeigt wie beim Erstellen des Plans. Ein Pfad, der sich seitdem geändert hat, etwa eine echte Datei an der Stelle des Links, bleibt, wie er ist, und die Änderung bricht ab.
- Mit `--fresh` entfällt die Kopie.
- Ein Konto, das ein Element in eine Gruppe verschiebt, deren Ordner noch leer ist, nimmt eine Kopie dessen mit, was es gesehen hat, und behält so seine Dateien. Diese Kopie entsteht in `<group>/.ccam-incomplete-<name>`, bis sie vollständig ist.
- Ein Konto, das MCP nicht mehr teilt, behält die Server der Gruppe: Sie kommen in seine eigene `.claude.json` (mit Sicherung), außer wenn das Konto schon einen Server gleichen Namens hat. Dieser bleibt, wie er ist. Mit `--fresh` listet der Plan stattdessen die Server auf, die nicht mehr geladen werden. Tritt das Konto wieder bei, entfernt ccam die Kopien, die niemand geändert hat.
- Verlässt ein Konto `extensions`, richtet ccam außerdem die Plugin-Listen der Gruppe auf den Gruppenordner aus, wo ihre Pfade durch den Ordner des austretenden Kontos führten. Für die anderen Konten führen die umgeschriebenen Pfade zu denselben Plugins.

Gibt es eine einzelne Datei auf beiden Seiten mit unterschiedlichem Inhalt, ist das ein Konflikt:

<!-- motion:share-conflict -->

Bei einzelnen Dateien wie `settings.json` entscheidest du. In Ordnern bleibt die Kopie der Gruppe, und der Plan nennt die abweichenden Dateien. Welche Auswahl du hast, hängt von der Datei ab, die erste ist jeweils der Standard:

| Datei | Auswahl |
| --- | --- |
| `history.jsonl` | `merge by line`, `keep group`, `use mine` |
| Andere `.json`-Dateien | `keep group`, `use mine`, `merge JSON` |
| Alle anderen | `keep group`, `use mine` |

`merge JSON` führt Objekte rekursiv zusammen, vereint Arrays ohne Duplikate und behält den Wert der Gruppe, wenn beide Seiten denselben Schlüssel unterschiedlich setzen. Für die anderen Konten ändert sich also nichts. Jede Wahl außer `keep group` sichert zuerst die Kopie der Gruppe in `.ccam-backup/<time>/group/` des Kontos. Deine eigene Datei kommt immer in die Sicherung.

Bei jedem Start gleicht ccam jeden Pfad der Liste mit den Gruppen des Kontos ab und verwendet dafür nur `lstat` und `readlink`. Einen fehlenden Link legt es sofort an. Bei einer echten Datei, wo ein Link hingehört, einem Link an die falsche Stelle oder einem veralteten Link bricht ccam den Start ab und verweist auf `ccam doctor --fix`.

### Umbenennen, Entfernen und das alte Format

- `ccam group rename` ändert nur die Konfiguration. Der Ordner behält seinen Namen, und die Gruppe vermerkt ihn als `dir`. So wird nichts verschoben, und nichts kann verloren gehen.
- `ccam group remove` lehnt eine Gruppe mit Konten ab, es sei denn, du gibst `--leave` an. Dann behält jedes Konto eine Kopie, und der Ordner kommt nach `~/.local/share/ccam/trash/`, sofern keine andere Gruppe ihn verwendet.
- Vor den Gruppen stand in `config.toml` pro Konto eine Tabelle `[profile.share]`. ccam liest dieses Format als Gruppen, ohne etwas zu verschieben. Beim ersten Speichern schreibt es das neue Format und behält die alte Datei als `config.toml.bak`. Elemente, die dieselben Konten teilen, werden zu einer Gruppe, die nach dem Ordner benannt ist. Die übrigen bekommen Namen wie `default-history` und verwenden weiter denselben Ordner.

### Unter Windows

Windows legt symbolische Links nur im Entwicklermodus (Einstellungen > System > Für Entwickler) oder für Administratoren an. Ohne dieses Recht wird ein geteilter Ordner zu einer Verzeichnisverbindung (Junction), die für Claude Code genauso funktioniert. Eine geteilte Datei (`settings.json`, `CLAUDE.md`, `history.jsonl`) kann nur ein symbolischer Link sein. Gruppenänderungen, die einen solchen Link bräuchten, lehnt ccam deshalb ab, bevor sich etwas bewegt. Aus demselben Grund legt das erste `ccam add` dort die Gruppe `default` nur mit `mcp` und `extensions` an und weist darauf hin. `ccam add --group` mit einer Gruppe, die Einstellungen, CLAUDE.md oder den Gesprächsverlauf teilt, lehnt ccam ab.

## Wenn etwas kaputtgeht

```sh
ccam doctor
ccam doctor --fix
```

Ist ein geteilter Pfad zu einer gewöhnlichen Datei geworden, etwa weil du eine Sicherung von Hand zurückgespielt hast, bricht ccam vor dem Start von Claude Code ab und verweist auf `ccam doctor --fix`. Die Reparatur verlinkt den Pfad wieder mit der Gruppe: Hat die Gruppe noch keine Kopie, wird die Datei zur Kopie der Gruppe. Andernfalls behält die Gruppe ihre eigene, und deine kommt in eine Sicherung, die `--fix` nennt. Eine Gruppenänderung, die auf halbem Weg stehen geblieben ist, schließt `ccam doctor --fix` ebenfalls ab ([Prüfen und reparieren](/features/doctor)).

## Sicherheit und Sonderfälle

- **Laufende Konten.** ccam lehnt eine Änderung ab, solange Claude Code mit einem der betroffenen Konten läuft, weil die Sitzung weiter in diese Dateien schreibt, egal ob ccam sie gestartet hat oder nicht (einfaches `claude`, eine IDE, Hintergrundsitzungen). Direkt vor dem Speichern prüft ccam das erneut. Verlassen und Beitreten betreffen nur das genannte Konto. Beim Verlassen von `extensions` schreibt ccam außerdem Pfade in den Plugin-Listen der Gruppe um, ohne zu ändern, worauf sie für die anderen Konten zeigen. `--dry-run` gibt den Plan trotzdem aus.
- **Sicherungen.** Jeder Plan bekommt einen eigenen Ordner `.ccam-backup/<time>/` im Kontoordner. ccam löscht diese Ordner nie.
- **Deine eigenen Links.** Ist ein Pfad schon ein Link, den du selbst angelegt hast, etwa auf ein Dotfiles-Repository, und ist die Gruppe leer, kopiert ccam das Ziel des Links in die Gruppe und verschiebt den Link selbst in die Sicherung. Das Ziel bleibt unberührt.
- **Importierte Ordner.** Ein Konto, das mit `ccam import` an Ort und Stelle registriert wurde (etwa `~/.claude`), ändert sich auch an Ort und Stelle, sodass einfaches `claude` die Änderung ebenfalls sieht. Der Plan weist darauf hin. Verlässt es eine Gruppe, behält es immer eine Kopie, auch mit `--fresh`, und `ccam remove` nimmt es auf diese Weise aus seinen Gruppen, bevor ccam die Registrierung aufhebt. Solange es in einer Gruppe ist, liegen seine geteilten Dateien im Gruppenordner. Entferne also das Konto (oder verlasse die Gruppen), bevor du `~/.local/share/ccam` löschst.
- **Zwei Konten in einem Ordner.** Konten, die den Verlauf teilen, schreiben in dieselben Dateien. Startet ein zweites in einem Ordner, in dem schon eines läuft, warnt ccam und fragt nach.
- **Änderungen von Hand.** Steht in `members` ein Name, der zu keinem Konto gehört, ignoriert ccam ihn, und `ccam doctor` meldet ihn. `local`, `on`, `off` und `none` sind als Gruppennamen nicht erlaubt.

## Siehe auch

- [Geteilte MCP-Server](/features/mcp)
- [Eine vorhandene Einrichtung kopieren](/features/migrate)
- [Das Dashboard](/features/dashboard)
- [So funktioniert ccam](/docs/how-it-works)
- [Befehlsreferenz](/docs/commands)
