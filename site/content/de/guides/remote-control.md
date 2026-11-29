---
title: "Remote Control mit ccam nutzen"
description: "Remote Control von Claude Code mit ccam <name> rc unter jedem Konto starten: geltende Optionen, warum ccam MCP-Server kopieren will, Hilfe bei Problemen."
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc` startet Remote Control von Claude Code mit dem Konto `work`. Damit steuerst du Sitzungen auf diesem Computer von claude.ai/code oder der mobilen Claude-App aus. Das funktioniert wie `claude rc`, mit einem Unterschied: Teilt das Konto MCP-Server, fragt ccam einmal, ob es sie in die `.claude.json` des Kontos kopieren soll. Nur aus dieser Datei lesen Remote-Control-Sitzungen ihre Server.

## Starten

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc` startet Remote Control mit dem Konto `work`, `ccam 2 rc` mit dem Konto, das in `ccam list` die Nummer 2 hat. `remote-control` ist die lange Form von `rc`. Ein [Kurzbefehl](/features/shortcuts) funktioniert genauso: `ccwork rc` entspricht `ccam work rc`. Führe den Befehl in dem Ordner aus, in dem du arbeiten willst, und öffne dann claude.ai/code oder die Claude-App, angemeldet mit demselben Claude-Konto wie `work`.

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

Optionen nach `rc` gehen unverändert an Remote Control: `--name laptop` gibt der Sitzung den Namen, unter dem sie in claude.ai/code erscheint, und `--spawn worktree` startet jede neue Sitzung in einem eigenen git-Worktree ([Optionen von Remote Control](#remote-control-options)).

```sh
ccam --dry-run work rc
```

`--dry-run` vor dem Konto gibt den Befehl aus, statt ihn auszuführen ([Optionen von ccam](#ccam-options-and-settings)).

## Optionen

Hier kommen zwei Arten von Optionen zusammen: die von ccam, die vor dem Kontonamen oder in den Einstellungen von ccam stehen, und die von Remote Control, die nach `rc` stehen und unverändert bei Claude Code ankommen.

### Optionen und Einstellungen von ccam

| Option oder Einstellung | Was sie bewirkt | Standard |
| --- | --- | --- |
| `--dry-run` (vor dem Konto) | Gibt Umgebung und Befehl aus, dazu den MCP-Hinweis, falls es einen gibt. Fragt nicht und kopiert nichts | aus |
| `mcp_strategy = "sync"` ganz oben in `~/.config/ccam/config.toml` | Kopiert die Server der Gruppe vor jedem Start in `.claude.json`, ob mit Remote Control oder ohne, sodass nie eine Frage kommt | `"flag"` |
| `ccam group leave <group> work` | Nimmt das Konto aus der Gruppe, über die es MCP teilt. Die Server der Gruppe landen als eigene Server in seiner `.claude.json`, sodass Remote Control sie hat und ccam nichts fragt. Mit `--fresh` beginnt das Konto nur mit seinen eigenen Servern | in `default` |

Teilt das Konto MCP-Server und fehlt in seiner `.claude.json` die aktuelle Liste der Gruppe oder ein schon kopierter Server, fragt ccam `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`. `y` kopiert die Server, `N` oder Enter startet ohne sie.

### Optionen von Remote Control

Alles nach `rc` gehört Claude Code. Das sind die Optionen von `claude remote-control` in Claude Code 2.1.304. `ccam work rc --help` zeigt die Liste für deine Version.

| Option | Was sie bewirkt |
| --- | --- |
| `--name <name>` | Name der Sitzung, wie er in claude.ai/code erscheint |
| `--remote-control-session-name-prefix <prefix>` | Präfix für automatisch erzeugte Sitzungsnamen (Standard: der Hostname) |
| `-c`, `--continue` | Wieder mit der Sitzung verbinden, die Remote Control zuletzt für diesen Ordner gespeichert hat, innerhalb von etwa 4 Stunden |
| `--session-id <id>` | Wieder mit einer bestimmten Sitzung verbinden |
| `--permission-mode <mode>` | Berechtigungsmodus für neue Sitzungen: `acceptEdits`, `auto`, `bypassPermissions`, `default`, `dontAsk` oder `plan` |
| `--spawn <mode>` | `same-dir` (Standard), `worktree` (ein git-Worktree pro Sitzung) oder `session` (eine einzige Sitzung; Remote Control beendet sich mit ihr) |
| `--capacity <N>` | Höchstzahl gleichzeitiger Sitzungen in den Modi `same-dir` und `worktree` (Standard: 32) |
| `--[no-]create-session-in-dir` | Beim Start eine erste Sitzung im aktuellen Ordner anlegen (Standard: an) |
| `--[no-]chrome` | Claude in Chrome für neue Sitzungen (Standard: aus) |
| `-d`, `--debug`, `--debug-file <path>`, `-v`, `--verbose` | Debug- und ausführliche Ausgabe |

ccam erkennt den Befehl von Claude Code auf dieselbe Weise wie Claude Code selbst und überspringt dabei Optionen samt ihren Werten. Deshalb starten `ccam work rc --name laptop` und `ccam work --model opus rc` beide Remote Control. Eine Option, die ccam nicht kennt, behandelt es als Option ohne Wert. Schreib `rc` deshalb sicherheitshalber direkt hinter den Kontonamen.

## Was ccam dabei tut

Der Start läuft wie gewohnt ab ([Konten wechseln](/features/launch)), nur der MCP-Schritt ist anders:

<!-- motion:launch-rc -->

1. ccam sucht das Konto, prüft seine geteilten Links und ermittelt `claude`, wie bei jedem Start.
2. Es erkennt, dass der Befehl `rc` oder `remote-control` lautet, und lässt `--mcp-config` weg.
3. Teilt das Konto MCP-Server, vergleicht ccam die `mcp.json` der Gruppe mit dem `sync-stamp` in `~/.local/state/ccam/mcp/work/` und prüft, ob jeder Server der Gruppe noch in `.claude.json` steht. Enthält `.claude.json` bereits die aktuellen Server oder hat die Gruppe keine, springt ccam direkt zu Schritt 6.
4. Andernfalls nennt es die Server, die den Sitzungen fehlen würden:

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. Bei `y` sichert es `.claude.json`, nimmt die Sperre von Claude Code, ergänzt die Server der Gruppe in `mcpServers` und lässt die übrigen Server des Kontos stehen. Hat das Konto einen eigenen Server mit demselben Namen wie ein Server der Gruppe, behält ccam den des Kontos und weist darauf hin. Bei `N`, ohne Terminal oder während das Konto läuft, ändert es nichts und meldet das:

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. Es vermerkt die Sitzung, setzt `CLAUDE_CONFIG_DIR` auf den Kontoordner und ersetzt sich per `exec` durch `claude rc`.

Remote Control läuft danach als Server weiter. Jede Sitzung, die Remote Control für dich startet, ist ein Kindprozess dieses Servers und läuft deshalb mit dem Konto `work`: mit der Anmeldung, den Einstellungen und dem Gesprächsverlauf von `work`, und sie verbraucht das Nutzungslimit von `work`. Solange ein Remote-Control-Server läuft, den ccam gestartet hat, gilt das Konto für ccam als laufend. Ein Server, der mit einfachem `claude remote-control` gestartet wurde, zählt nur, solange er Sitzungen hat. Einen Server, der noch keine Sitzungen hat, kann ccam nicht sehen.

Der Probelauf zeigt den Unterschied: Ein normaler Start übergibt die Server der Gruppe als Argument, Remote Control nicht:

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## Warum das so funktioniert

**Remote Control akzeptiert kein `--mcp-config`.** Bei normalen Starts übergibt ccam die Server der Gruppe als `--mcp-config=<path>` an Claude Code und schreibt nie in die Dateien von Claude Code. `claude remote-control` lehnt diese Option vor seinem Befehlsnamen ab und akzeptiert sie auch danach nicht. Deshalb schlug `ccam work rc` vor ccam 0.6.0 bei jedem Konto fehl, das MCP-Server teilte. Heute lässt ccam die Option weg.

**Die Sitzungen lesen Server nur aus `.claude.json`.** Die Sitzungen, die Remote Control startet, erben keine Optionen von der Befehlszeile. Benutzer-MCP-Server finden sie nur in der `.claude.json` des Kontos. Diese Datei enthält aber auch die Anmeldedaten des Kontos und den Zustand pro Ordner, deshalb kann ccam sie nicht wie `settings.json` mit einer geteilten Kopie verlinken. Die Server hineinzukopieren ist der einzige Weg, den Sitzungen die geteilte Liste mitzugeben.

**ccam fragt, bevor es schreibt.** Mit der standardmäßigen Flag-Strategie lässt ccam `.claude.json` beim Start in Ruhe. Remote Control ist der einzige Start, bei dem es dort schreiben muss. Deshalb fragt es vorher, legt eine Sicherung an und ändert nichts außer `mcpServers`. (Außerhalb von Starts schreiben auch `ccam mcp import` und jede Änderung, mit der ein Konto MCP zu teilen beginnt oder aufhört, in diese Datei. Ihre Pläne weisen darauf hin.)

**Während das Konto läuft, schreibt ccam nicht.** Claude Code schreibt `.claude.json` während einer Sitzung neu, und eine Änderung von außen ginge verloren oder würde überschrieben. Darum lässt ccam die Kopie aus, solange irgendeine Sitzung des Kontos läuft, auch ein anderer Remote-Control-Server oder ein Claude Code, das ohne ccam gestartet wurde.

**ccam fragt einmal pro Änderung.** Nach einer Kopie enthält `sync-stamp` die Änderungszeit der `mcp.json` der Gruppe. ccam fragt erst wieder, wenn sich diese Datei ändert, zum Beispiel nach `ccam mcp add`, oder wenn ein kopierter Server aus `.claude.json` verschwunden ist. Antwortest du `N`, gibt es noch keine Kopie, und ccam fragt bei jedem Start von Remote Control erneut.

**`ccam mcp` hält die Kopien aktuell.** Bei gleichem Namen gewinnt ein Eintrag in `.claude.json` gegen `--mcp-config`. Eine alte Kopie würde also auch bei normalen Starts eine neuere Definition verdecken. Deshalb aktualisieren `ccam mcp add`, `add-json`, `remove` und `import` sowie `ccam migrate` die Kopien aller Konten, die gerade nicht laufen, und melden, wenn sich eine Kopie geändert hat:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**Ohne Terminal lautet die Antwort Nein.** Remote Control läuft oft aus einem Skript, als Dienst oder über `nohup`, wo niemand antworten kann. ccam startet dann ohne die Server, statt zu warten.

## Probleme und Lösungen

### In Remote-Control-Sitzungen fehlen die geteilten MCP-Server

Du hast die Frage mit `N` beantwortet, es gab kein Terminal, oder das Konto lief gerade. Beende Remote Control, schließ die anderen Sitzungen des Kontos, führe `ccam work rc` in einem Terminal erneut aus und antworte mit `y`. Wenn du nicht mehr gefragt werden willst, setze `mcp_strategy = "sync"` in `~/.config/ccam/config.toml`. Die Server einer laufenden Sitzung ändern sich nicht. Starte nach dem Kopieren also eine neue Sitzung.

### „Account work is running, so its .claude.json is left alone“

Eine Sitzung von `work` ist noch offen: ein normales `ccam work`, ein Kurzbefehl oder ein anderer Remote-Control-Server. Beende sie und führe `ccam work rc` erneut aus. Sitzungen anderer Konten zählen nicht.

### ccam fragt jedes Mal

Du hast die Server noch nicht kopiert. Antworte einmal mit `y` oder setze `mcp_strategy = "sync"`. Willst du die Server in Remote Control nie haben, beende das Teilen von MCP für das Konto, ohne die Server zu behalten: `ccam group leave default work --fresh`. Oder leg MCP in eine eigene Gruppe, in der das Konto nicht ist. Ein einfaches `ccam group leave` kopiert die Server der Gruppe dagegen in die `.claude.json` des Kontos, und dann hat Remote Control sie.

### `ccam work rc` bricht sofort mit einem Fehler zu `--mcp-config` ab

Dein ccam ist älter als 0.6.0 und übergibt `--mcp-config` an Remote Control. Führe `ccam update` aus. Bei einem aktuellen ccam bedeutet derselbe Fehler, dass vor `rc` eine unbekannte Option mit Wert stand und ccam den Wert für den Befehl gehalten hat. Schreib `rc` direkt hinter den Kontonamen.

### Eine Änderung mit `ccam mcp` kommt bei Remote Control nicht an

`ccam mcp add` und `remove` aktualisieren Kopien nur in Konten, die nicht laufen, und weisen darauf hin: `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Beende Remote Control und starte es neu. ccam erkennt die geänderte `mcp.json` und fragt erneut.

### Statt des Servers der Gruppe wird mein eigener verwendet

Hat das Konto einen eigenen Server mit demselben Namen wie ein Server der Gruppe, lässt ccam ihn beim Kopieren stehen und weist darauf hin: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`. Willst du den Server der Gruppe verwenden, entferne den des Kontos (`claude mcp remove -s user <name>`). Soll deine Version für alle Konten gelten, verschiebe sie mit `ccam mcp import work <server> --force` in die Gruppe. Die fünf neuesten Sicherungen von `.claude.json` bewahrt ccam in `~/.local/state/ccam/mcp/work/backups/` auf.

### Ich möchte die kopierten Server wieder entfernen

`ccam mcp remove <server>` entfernt einen Server aus der Gruppe und aus jeder Kopie. Um zum Stand vor dem Kopieren zurückzukehren, stelle die neueste Sicherung aus `~/.local/state/ccam/mcp/work/backups/` wieder her, während keine Sitzung des Kontos läuft.

### Remote Control fragt, ob du dem Ordner vertraust, oder beendet sich ohne Terminal

Ob du einem Ordner vertraust, speichert Claude Code pro Konto in `.claude.json`. Ein Ordner, dem du mit dem Konto `personal` vertraut hast, ist für `work` also neu. Führe in diesem Ordner einmal `ccam work` aus und bestätige, dann starte Remote Control dort.

### „You must be logged in with a Claude account that has a subscription“

Remote Control braucht eine Anmeldung mit einem Claude-Abo. Prüfe die E-Mail-Adresse des Kontos in `ccam list` und melde dich bei Bedarf mit `ccam login work` neu an.

### Die Sitzung erscheint nicht auf dem Smartphone

Die Claude-App oder claude.ai/code ist mit einem anderen Claude-Konto angemeldet. Vergleiche es mit der E-Mail-Adresse, die `ccam list` für `work` anzeigt.

### ccam warnt, dass eine andere Claude Code-Sitzung in diesem Ordner den Gesprächsverlauf teilt

Ein anderes Konto aus derselben Verlaufsgruppe läuft im selben Ordner. Setzen Sitzungen beider Konten dasselbe Gespräch fort, kann der Verlauf durcheinandergeraten. Antworte nur dann mit `y`, wenn sie an verschiedenen Gesprächen arbeiten, oder starte Remote Control in einem anderen Ordner.

## Siehe auch

- [Konten wechseln](/features/launch)
- [Geteilte MCP-Server](/features/mcp)
- [Zwischen Konten teilen](/features/share)
- [Konten hinzufügen](/features/accounts)
