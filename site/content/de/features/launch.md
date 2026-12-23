---
title: "Konten wechseln"
description: "Claude Code mit jedem Konto starten: mit ccam <name>, der Kontonummer, einem Kurzbefehl wie ccwork oder dem Dashboard. Argumente gehen unverändert an claude."
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

Du wechselst das Konto, indem du Claude Code mit dem Konto startest, das du brauchst: mit `ccam work`, `ccam 2`, einem Kurzbefehl wie `ccwork` oder über das Dashboard. Alles nach dem Namen geht unverändert an `claude`. Du kannst ccam also überall verwenden, wo du sonst `claude` tippst: im Terminal, in einem Skript oder mit Eingaben aus einer Pipe. Eine Sitzung bleibt bis zu ihrem Ende beim selben Konto. Wie du ein Gespräch in ein anderes Konto mitnimmst, steht unter [Am Limit weitermachen](/features/next).

## Verwendung

### Ein Konto starten

```sh
ccam work
ccam 2
ccam run work
```

`ccam work` startet Claude Code mit dem Konto `work`, und `ccam 2` startet das Konto mit der Nummer 2 in `ccam list`. `ccam run work` ist die Langform von `ccam work`. `ccam run` ohne Namen startet das Konto des Ordners oder das Standardkonto ([siehe unten](#without-an-account-name)). Kontonamen dürfen keine ccam-Befehlsnamen wie `add`, `list`, `run` oder `usage` sein, deshalb ist `ccam <word>` nie mehrdeutig.

### Argumente an Claude Code übergeben

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

ccam liest die Argumente nach dem Kontonamen nicht, sondern übergibt sie in derselben Reihenfolge an `claude`. `ccam work --resume` führt also `claude --resume` mit dem Konto `work` aus, und `ccam work --help` zeigt die Hilfe von Claude Code. Ein `--` nach dem Namen ist optional. Standardeingabe, Exit-Code und Signale verhalten sich wie bei `claude`. Du kannst also Eingaben per Pipe übergeben und ccam in Skripten aufrufen.

Seine eigenen Optionen liest ccam nur vor dem Kontonamen: `--dry-run` und `--fallback` (siehe unten), `--no-auto-switch`, das [die Sitzung in ihrem Konto hält](/features/auto-switch#keep-one-session-on-its-account), wenn `auto_switch` an ist, `-v` oder `--version` als erstes Argument, das `ccam <version>` ausgibt, sowie `-h` oder `--help`, die als `ccam --help` oder `ccam run --help` die Hilfe von ccam zeigen. Nach dem Namen gehört jedes Argument Claude Code, auch `--dry-run` und `--help`.

### Kurzbefehle

Ein Kurzbefehl ist ein eigener Befehl für ein Konto, etwa `ccwork` für `work`. `ccam add` bietet an, einen anzulegen, und mit `ccam shortcut` legst du später einen an:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Danach macht `ccwork --resume` dasselbe wie `ccam work --resume`. Umbenennen, Entfernen und Windows behandelt die Seite [Kurzbefehle](/features/shortcuts).

### Das Dashboard

`ccam` ohne Argumente öffnet das [Dashboard](/features/dashboard), wenn Standardeingabe und -ausgabe ein Terminal sind, und gibt sonst `ccam list` aus. Wähle ein Konto aus (mit den Pfeiltasten oder indem du seine Nummer tippst) und drücke `Enter`, um es zu starten. `n` startet das Konto mit dem meisten Spielraum, und `o` bietet `--continue`, `--resume` oder andere Argumente an. Das Dashboard schließt sich, bevor Claude Code startet, sodass das Terminal schon wiederhergestellt ist.

### Ohne Kontonamen

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

Beginnt das erste Argument mit `-` und ist keine der eigenen Optionen von ccam, wählt ccam das Konto für dich und übergibt alle Argumente an Claude Code. Dafür nimmt ccam das Konto, das mit [`ccam folder`](/features/folder) für den aktuellen Ordner festgelegt ist, sonst das Standardkonto: das mit `ccam use` festgelegte Konto oder, wenn du keines festgelegt hast, das Konto mit der niedrigsten Nummer ([Details](/docs/account-selection#starting-without-an-account-name)).

`ccam use work` macht `work` zum Standardkonto. `ccam folder work ~/code/company` legt `work` als Konto für diesen Ordner und alle Ordner darunter fest, unabhängig vom Standardkonto.

### Einen Start vorab prüfen

```sh
ccam --dry-run work -p "fix the tests"
```

Mit `--dry-run` gibt ccam den Befehl aus, den es ausführen würde, und beendet sich, ohne Claude Code zu starten. Das funktioniert mit `ccam --dry-run work`, `ccam run --dry-run work` und `ccam --dry-run` (für das Konto des Ordners oder das Standardkonto). `--dry-run` und `--fallback` dürfen in beliebiger Reihenfolge stehen.

Der Probelauf gibt eine Zeile aus, die du in eine Shell einfügen kannst, unter Windows in PowerShell. Sie beginnt mit dem, was der Start an der Umgebung ändert: immer `CLAUDE_CONFIG_DIR` und `CCAM_PROFILE`, `env -u <name>` für jede Variable, die er entfernt (etwa ein geerbtes `CCAM_RELAY`), und bei einem [API-Schlüssel-Konto](/features/api) Endpunkt, Modell und Herkunft des Schlüssels (`ANTHROPIC_API_KEY="$WORK_KEY"`), nie aber den Schlüssel selbst:

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

Die PowerShell-Zeile stellt die Variablen danach wieder her, wie es `VAR=x cmd` in einer Shell tut, und übergibt Claude Code seine Befehlszeile über `Start-Process`. So führen Windows PowerShell 5.1 und PowerShell 7 sie gleich aus. Setzt ein Start eine Variable auf einen leeren Wert, weist eine `#`-Zeile darunter darauf hin, dass PowerShell vor 7.5 eine solche Variable stattdessen entfernt. Bei einem von npm installierten `claude.cmd` führt die Zeile denselben `cmd.exe`-Befehl aus wie der Start ([siehe unten](#safety-and-edge-cases)), und ein Argument, das der Start dort ablehnen würde, lässt auch den Probelauf scheitern.

### Am Limit erneut ausführen

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback` ist für Durchläufe mit `-p` und `--print` gedacht. Erreicht das Konto sein Nutzungslimit, führt ccam denselben Befehl erneut aus, und zwar mit dem angemeldeten Konto, das den meisten Spielraum hat. Weitergereicht wird nur die Ausgabe des Durchlaufs, der fertig geworden ist ([wie ccam entscheidet](/features/next#run-again-at-the-limit)). Ohne `-p` bricht ccam ab und verweist auf `ccam next --auto --continue`.

## So funktioniert es

Ein Start kostet etwa 4 ms, bevor Claude Code losläuft. ccam liest `~/.config/ccam/config.toml`, findet das Konto, prüft die Links zwischen dem Kontoordner und seinen Gruppen, fügt die MCP-Server der Gruppe hinzu, erfasst die Sitzung und ersetzt sich dann durch `claude`. Dabei zeigt `CLAUDE_CONFIG_DIR` auf den Kontoordner, und `CCAM_PROFILE` enthält den Kontonamen. Danach läuft von ccam nichts mehr weiter, es sei denn, du schaltest `relay` oder [`auto_switch`](/features/auto-switch) ein. [So funktioniert ccam](/docs/how-it-works#starting-claude-code) geht jeden Schritt einzeln durch.

### Remote Control

`ccam work rc` (oder `ccam work remote-control`) startet Remote Control von Claude Code mit dem Konto `work`. Remote-Control-Sitzungen lesen MCP-Server nur aus der `.claude.json` des Kontos. Teilt das Konto MCP-Server, bietet ccam deshalb an, sie vorher dorthin zu kopieren ([Remote Control mit ccam nutzen](/guides/remote-control)).

## Sicherheit und Sonderfälle

- Ist in der Shell `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` oder `ANTHROPIC_AUTH_TOKEN` gesetzt, kann Claude Code diesen Schlüssel oder dieses Token statt der eigenen Anmeldung des Kontos verwenden. ccam warnt dich deshalb vor dem Start auf der Standardfehlerausgabe (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`). ccam liest die Variablen nur. Ein [API-Schlüssel-Konto](/features/api) entfernt sie dagegen.
- Bei einem unbekannten Namen oder einer unbekannten Nummer bricht ccam mit `no account "<name>"` ab und verweist auf `ccam list`. Gibt es noch gar kein Konto, bittet ccam dich, mit `ccam add <name>` eines hinzuzufügen.
- Ist ein geteilter Pfad zu einer gewöhnlichen Datei geworden oder zeigt er auf die falsche Stelle, bricht ccam mit `stopped because of share link problems:` ab, listet die Probleme auf und bittet dich, `ccam doctor --fix` auszuführen. Beim Start selbst verschiebt ccam keine Daten.
- Läuft im selben Ordner eine andere Claude Code-Sitzung, die den Gesprächsverlauf mit diesem Konto teilt (dieselbe Gruppe), warnt ccam, dass sich der Verlauf vermischen kann, und fragt `Run anyway? [y/N]`. Den Ordner vergleicht ccam mit aufgelösten symbolischen Links. Ohne Terminal (Standardeingabe aus `/dev/null` zählt als keins) oder aus einem Hintergrundjob zeigt ccam nur die Warnung und macht weiter. Ein neuer `-p`-Durchlauf beginnt ein eigenes Gespräch und bekommt keine Warnung. `--version`, `--help` und Unterbefehle, die kein Gespräch öffnen, etwa `mcp`, `auth` oder `plugin`, prüft ccam gar nicht.
- `--dry-run` überspringt die MCP-Synchronisierung, den Hinweis auf neue Server, den Hinweis zu `mcp list`, die Verlaufsprüfung, die Sitzungsmarkierung, den Titel und die Zeit der letzten Verwendung und führt kein exec aus. Die geteilten Links prüft der Probelauf trotzdem und legt einen fehlenden Link an wie ein normaler Start.
- Läuft `work` schon, lässt `ccam work rc` die `.claude.json` unverändert, weist darauf hin und startet Remote Control ohne die Server der Gruppe. Führe den Befehl nach dem Ende der Sitzung noch einmal aus, um sie zu kopieren. Mit `--dry-run` gibt er die Meldung aus, fragt aber nicht und kopiert nichts.
- Mit `mcp_strategy = "sync"` gibt eine fehlgeschlagene Synchronisierung `ccam: MCP sync failed (launching anyway): …` aus, und Claude Code startet mit den Servern, die es schon hatte.
- Unter Windows läuft ein `claude.cmd`, das npm installiert hat, in `cmd.exe` mit seinem vollständigen Pfad, und jedes Argument steht in Anführungszeichen, damit `cmd.exe` keines davon als eigene Syntax liest (`&`, `%PATH%`). Ein Argument mit Zeilenumbruch lässt sich so nicht übergeben: ccam lehnt es ab und rät, das native Claude Code zu installieren.

## Siehe auch

- [Kurzbefehle](/features/shortcuts)
- [Konten nach Ordner](/features/folder)
- [Das Dashboard](/features/dashboard)
- [So funktioniert ccam](/docs/how-it-works)
- [Remote Control mit ccam nutzen](/guides/remote-control)
- [Befehlsreferenz](/docs/commands)
