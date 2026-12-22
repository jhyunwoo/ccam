---
title: "Claude Code-Konto wechseln: ccam und andere Tools"
description: "Wie sich ccam von claude-swap, CCS, clausona, clauth, CAAM, cux und anderen Tools zum Kontowechsel in Claude Code unterscheidet und welcher Ansatz wozu passt."
updated: 2026-12-22
order: 2
translation: machine
sourceHash: "a67314a8758c"
---

Tools zum Wechseln von Claude Code-Konten verfolgen einen von zwei Ansätzen. Die meisten tauschen die Anmeldung im einzigen `~/.claude`-Ordner aus, sodass immer nur ein Konto aktiv ist. Andere, darunter ccam, geben jedem Konto mit `CLAUDE_CONFIG_DIR` einen eigenen Ordner. So bleibt jedes Konto angemeldet, und mehrere können gleichzeitig laufen. ccam ergänzt geteilte Einstellungen und MCP-Server und setzt ein Gespräch im Ordner eines anderen Kontos fort.

## Eine Anmeldung austauschen oder getrennte Ordner?

**Beim Austauschen der Anmeldung** gibt es nur einen Satz Einstellungen, MCP-Server und Verlauf, weil es nur einen Ordner gibt. Der Wechsel geht schnell, und eine laufende Sitzung kann die neue Anmeldung übernehmen. Aber es ist immer nur ein Konto aktiv, und zwar für alle Terminals und Editoren gleichzeitig.

Zum Austauschen hält das Tool eine Kopie der Anmeldung jedes anderen Kontos vor und schreibt sie bei Bedarf an ihren Platz. Claude Code ersetzt beim Erneuern einer Anmeldung deren Refresh-Token, deshalb muss jede gespeicherte Kopie mit den laufenden Sitzungen synchron bleiben. Konten, die nach einem Wechsel abgemeldet sind oder erneut `/login` brauchen, gehören zu den Problemen, die diese Projekte am häufigsten beheben.

**Getrennte Ordner** sind die Methode, die [die Dokumentation von Claude Code beschreibt](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Jedes Konto bleibt angemeldet, und du kannst eine berufliche und eine private Sitzung nebeneinander laufen lassen. Jede Anmeldung bleibt in ihrem eigenen Ordner, wo Claude Code sie wie gewohnt erneuert. Der Preis: Jeder Ordner beginnt mit eigenen Einstellungen, eigenen MCP-Servern und eigenem Verlauf, sofern kein Tool sie teilt.

## Die Tools im Vergleich

Die Angaben stammen aus der Dokumentation und dem Quellcode der jeweiligen Projekte, Stand: 20. Oktober 2026 (clausona: v0.12.0-beta). „Nicht dokumentiert“ heißt, dass das Projekt nichts dazu sagt, nicht, dass die Funktion fehlt.

| Tool | Ansatz | Mehrere Konten gleichzeitig | 5-Stunden- und Wochennutzung | Wenn ein Limit erreicht ist | Plattformen |
| --- | --- | --- | --- | --- | --- |
| ccam | Getrennte Ordner | Ja | Ja, `ccam usage` | Eine Benachrichtigung in der Sitzung; `ccam next --auto --continue` oder `/ccam:switch` verschiebt das Gespräch zum Konto mit dem meisten Spielraum, mit oder ohne geteilten Verlauf; das optionale `auto_switch` (Linux, macOS) verschiebt es selbstständig; `ccam --fallback` wiederholt `-p`-Jobs; `ccam pick` verteilt Worker | Linux, macOS, Windows |
| [claude-swap](https://github.com/realiti4/claude-swap) | Tauscht die Anmeldung; getrennte Ordner mit `cswap run` | Ja, mit `cswap run` | Ja | `cswap auto` tauscht die Anmeldung ab einem Schwellenwert; die laufende Sitzung läuft weiter | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Getrennte Ordner | Ja | Teilweise | Konto-Pools reichen Anfragen über einen lokalen Proxy an das nächste Konto weiter | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Getrennte Ordner | Ja | Ja | Routen wählen vor jedem Lauf ein Konto mit freiem Kontingent, können auf einen Reset warten und verteilen unterschiedliche Konten an Worker | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Tauscht die Anmeldung; getrennte Ordner mit `clauth start` | Ja, mit `clauth start` | Ja | Wechselt entlang einer Fallback-Kette | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Tauscht die Anmeldung oder nutzt isolierte Profile | Ja, mit isolierten Profilen | Ja | `caam run` wiederholt nicht interaktive Befehle mit einem anderen Konto | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Tauscht die Anmeldung und legt sich als Wrapper um `claude` | Nein, ein aktives Konto | Ja | Tauscht die Anmeldung und setzt dasselbe Gespräch fort | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Tauscht die Anmeldung | Nein | Ja | Optionaler Wechsel ab einem Schwellenwert | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Tauscht die Anmeldung | Nein | Ja | Optionaler Wechsel bei 100 % | macOS |

ccswap ist ein Fork von claude-swap, der auch Codex-Anmeldungen verwaltet. [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) und [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) geben ebenfalls jedem Konto einen eigenen Ordner. Mehrere dieser Tools unterstützen auch andere Coding-Agenten wie Codex oder Gemini.

## Wie sie aufgebaut sind

| Tool | Geschrieben in | Während Claude Code läuft | Kopiert Anmeldungen hin und her | Was Konten teilen können |
| --- | --- | --- | --- | --- |
| ccam | Go, eine statische Binärdatei | Standardmäßig nichts: ccam ersetzt sich durch `claude` (unter Windows, wo das nicht geht, wartet es, bis Claude Code sich beendet); mit eingeschaltetem `relay` oder `auto_switch` läuft ccam neben interaktiven Sitzungen weiter | Nein | Gruppen: Jede nennt die Elemente, die sie teilt, und ihre Konten; ein Konto kann in mehreren sein |
| claude-swap | Python 3.12+, installiert mit uv oder pipx | Mit `cswap run` nichts; `cswap auto` und die Menüleisten-App laufen weiter | Ja, wenn es die Anmeldung tauscht | Mit `cswap run`: Einstellungen, `CLAUDE.md` und Erweiterungen zusammen, Verlauf optional; MCP-Server werden bei jedem Start kopiert |
| CCS | Node.js 18+ oder Bun | CCS bleibt als Elternprozess bestehen; Pools fügen einen lokalen Proxy hinzu | Nein bei den Kontoordnern; Pools verwalten eigene Anmeldungen | Pro Konto geteilt oder lokal, Verlauf in Kontextgruppen; MCP-Server werden kopiert |
| clausona | TypeScript, Node.js 20+ | Einfaches `claude` läuft über eine Shell-Funktion; `clausona run` behält Node als Elternprozess; nach jedem Beenden ein Node-Prozess im Hintergrund | Nein, erneuert aber selbst die Tokens ungenutzter Konten, um deren Nutzung zu lesen | Alles außer kontoeigenen Dateien, ausgehend von einem primären Konto; Verlauf optional; mit `claude mcp add` hinzugefügte Server werden nicht geteilt |
| clauth | Rust | clauth bleibt als Elternprozess bestehen | Ja, wenn es die Anmeldung tauscht | Das ganze `~/.claude` oder nichts |
| CAAM | Go | Hängt vom Modus ab; ein optionaler Daemon | Ja, im Vault-Modus | Durch den Modus festgelegt; MCP-Server werden bei jedem Start kopiert |
| cux | Go | Ein Wrapper bleibt um `claude` herum | Ja | Alles: ein Ordner |
| CCSwitcher, Claude Switcher | macOS-Apps (Swift, Python) | Die Menüleisten-App | Ja | Alles: ein Ordner |

## Was ccam gut macht

### Anmeldungen bleiben, wo Claude Code sie abgelegt hat

ccam kopiert nie eine Claude-Anmeldung von einem Ort an einen anderen. Die Anmeldung jedes Kontos bleibt in seinem eigenen Ordner, unter macOS im eigenen Schlüsselbundeintrag dieses Ordners, und Claude Code selbst erneuert sie. Es gibt keine gespeicherte Kopie, die aus dem Takt geraten kann. Ein vorhandenes `~/.claude`, das du mit `ccam import` registrierst, behält den Schlüsselbundeintrag, den einfaches `claude` verwendet, und bleibt so auf beiden Wegen angemeldet.

Ein abgelaufenes Token erneuert ccam nur im Dashboard und mit `ccam usage --refresh`. Bei einer Anmeldung im macOS-Schlüsselbund startet es Claude Code kurz und lässt das Token von Claude Code erneuern. Jede andere Anmeldung erneuert ccam selbst: Vorher setzt es eine Sperre und verweigert die Erneuerung, solange das Konto läuft, egal wie Claude Code gestartet wurde (auch Hintergrundsitzungen und ihr Daemon zählen), und solange Claude Code diese Anmeldung gerade selbst erneuert. So tauscht ccam nie ein Token unter einer laufenden Sitzung aus.

### Standardmäßig läuft nichts zwischen dir und Claude Code

ccam liest eine Datei, prüft seine Links und ersetzt sich durch `claude` (`exec`). Standardmäßig gibt es während der Arbeit keinen ccam-Prozess, keinen Wrapper, keinen Proxy und keinen Daemon: Standardeingabe, Signale und Exit-Code gehören Claude Code, und seine Anfragen gehen direkt an Anthropic. Windows kann einen Prozess nicht ersetzen. Dort startet ccam Claude Code in derselben Konsole, wartet auf den Exit-Code und tut sonst nichts. Mit `relay = true` oder `auto_switch = true` läuft ccam auf dieselbe Weise neben interaktiven Sitzungen weiter, damit es ein Gespräch in einem anderen Konto fortsetzen kann. Die Anfragen von Claude Code gehen trotzdem direkt an Anthropic.

Ein Konto so zu starten kostet etwa 4 ms, im 95. Perzentil unter 6 ms, bei 8 MB Spitzenspeicher ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) mit hyperfine, 300 Durchläufe). Auf demselben Laptop braucht allein der Start des Python-Interpreters 13 ms und der von Node.js 31 ms, bevor ein Programm überhaupt etwas tut.

### Gruppen bestimmen, was geteilt wird

MCP-Server, `settings.json`, `CLAUDE.md`, Erweiterungen (Agenten, Befehle, Skills, Plugins) und der Gesprächsverlauf sind fünf getrennte Elemente. Eine Gruppe nennt die Elemente, die sie teilt, und die Konten, die zu ihr gehören. So können zwei berufliche Konten den Verlauf in einer Gruppe `work` teilen, während ein privates Konto seinen eigenen behält, und alle drei teilen über `default` dieselben MCP-Server. `ccam group set work --add memory` ändert alle Konten der Gruppe in einem Plan. Das [Dashboard](/features/dashboard) macht dasselbe mit Kontrollkästchen und graut ein Element aus, das ein Konto schon aus einer anderen Gruppe bekommt.

- MCP-Server übergibt ccam beim Start mit `--mcp-config`. Die Datei `.claude.json`, die Claude Code während einer Sitzung neu schreibt, rührt ein Start deshalb standardmäßig nie an. ccam schreibt dort nur in Schritten, die das ankündigen, unter der Sperre von Claude Code und mit einer Sicherung: für Remote Control nach einer Rückfrage, wenn ein Konto das Teilen von MCP beendet oder wieder aufnimmt, und bei `ccam mcp import`. `ccam mcp add` fügt einen Server einmal für die ganze Gruppe hinzu.
- Die übrigen Elemente sind Links in den Gruppenordner, sodass eine Änderung in einem Konto sofort in den anderen sichtbar ist. Beim Start kopiert ccam nichts.
- Anmeldungen, `.claude.json` und den Laufzeitzustand teilt ccam nie.

### Jede Änderung wird erst gezeigt und gesichert

`ccam group` und `ccam migrate` zeigen einen Plan und fragen nach, bevor sie etwas verschieben. Unterscheidet sich eine Datei zwischen einem Konto und seiner Gruppe, entscheidest du: die Kopie der Gruppe behalten, deine verwenden oder das JSON zusammenführen. In Ordnern bleibt die Kopie der Gruppe, und der Plan nennt die abweichenden Dateien. Originale kommen nach `.ccam-backup/<time>/`. Ein entferntes Konto meldet ccam ab und verschiebt seinen Ordner in einen Papierkorbordner. Dateien ersetzt ccam mit einer einzigen Umbenennung, sodass ein unterbrochener Schreibvorgang die alte Datei hinterlässt. `--dry-run` zeigt, was Starten, Teilen, Migrieren, Kurzbefehle, Updates und Reparaturen tun würden. `ccam doctor --fix` repariert kaputte Links und Berechtigungen.

### Dasselbe Gespräch im nächsten Konto

`ccam next --auto --continue` fragt alle Konten gleichzeitig nach ihrer Nutzung, öffnet das mit dem meisten Spielraum und setzt das Gespräch fort. Mit geteiltem Verlauf ist es dasselbe Gespräch. Ohne geteilten Verlauf kopiert Claude Code es in das neue Konto (`--resume <file> --fork-session`), und ccam sagt dir, wie viele Tokens die erste Antwort erneut liest.

Hält ein Limit eine Sitzung an, zeigt der Hook des ccam-Plugins eine Benachrichtigung, und `/ccam:switch` gibt das Gespräch weiter. Standardmäßig entscheidest du, wann gewechselt wird. Mit eingeschaltetem `auto_switch` (Linux, macOS) verschiebt ccam die Sitzung selbst, aber erst, nachdem Claude Code sie an einem Limit angehalten hat, und nur zu einem Konto derselben Art wie dem bisherigen: einem anderen Platz derselben Organisation oder einem anderen privaten Tarif ([Details](/features/auto-switch)).

Nichts überwacht deine Nutzung im Hintergrund, und standardmäßig verschieben automatische Entscheidungen nie Arbeit aus einer Team- oder Enterprise-Organisation heraus oder in eine hinein. Ein Firmengespräch landet also nie versehentlich in einem privaten Konto. Sobald ein Konto 90 % erreicht, schlägt die Statuszeile den Befehl vor.

Skripte können nicht auf dich warten, deshalb wechselt `ccam --fallback work -p "…"` für sie: Erreicht das Konto sein Limit, führt ccam denselben Befehl erneut mit dem Konto aus, das den meisten Spielraum hat, und gibt nur die Ausgabe des Durchlaufs aus, der zu Ende gelaufen ist. Einen Fehler, der kein Nutzungslimit ist, gibt ccam unverändert weiter. Für parallele Worker gibt `ccam pick` jedem ein anderes Konto mit Spielraum, und beide Befehle beenden sich mit Code 75, wenn kein Konto mehr Spielraum hat.

### Das richtige Konto in jedem Ordner

`ccam folder work ~/code/company` sorgt dafür, dass jeder Start ohne Kontonamen in diesem Ordner `work` verwendet, während deine übrigen Projekte beim Standardkonto bleiben. Die Einstellung steht in derselben `config.toml`, die jeder Start ohnehin liest, und kostet deshalb keine Zeit.

### Eine Binärdatei, geprüfte Downloads

ccam ist eine statische Binärdatei von etwa 10 MB für Linux, macOS und Windows, ohne Laufzeitumgebung, die du installieren müsstest. Die Installationsskripte (`install.sh`, `install.ps1`) und `ccam update` prüfen jeden Download anhand der SHA-256-Prüfsummen des Releases, und ccam aktualisiert sich nie, ohne zu fragen. Telemetrie gibt es nicht: Die einzigen Anfragen sind Nutzungsabfragen bei Anthropic für deine Konten, parallel mit 3 Sekunden Timeout und 60 Sekunden Cache, die Prüfung des Dashboards bei GitHub auf ein neueres Release beim Öffnen und die Downloads, die du anforderst. Mit `usage_source = "claude"` laufen sogar die Nutzungsabfragen über Claude Code, und ccam sendet kein Token.

## Wo andere Tools mehr können

- claude-swap, clauth, cux, CAAM und CCSwitcher können eine laufende interaktive Sitzung selbstständig wechseln, sobald ein Konto eine Nutzungsschwelle überschreitet. ccam wechselt `-p`-Durchläufe mit `--fallback` und verschiebt eine interaktive Sitzung nur dann selbst, wenn `auto_switch` eingeschaltet ist (Linux, macOS), und erst, nachdem Claude Code sie an einem Limit angehalten hat. Sonst verschiebst du sie selbst, mit einer Benachrichtigung am Limit und `/ccam:switch`.
- Unter Windows ohne Entwicklermodus teilt ccam Ordner, aber keine einzelnen Dateien wie `settings.json` (das erste `ccam add` teilt dann nur MCP-Server und Erweiterungen). claude-swap und CCS kopieren solche Dateien dort stattdessen.
- CCSwitcher, Claude Switcher und claude-swap zeigen die Nutzung in der Menüleiste von macOS.
- CCS, clausona, CAAM, clauth, ccswap und Claude Switcher verwalten auch Codex und andere Coding-Agenten.
- clausona schaltet außerdem Erweiterungen pro Konto ein und aus (bei ccam zeigt `ccam ext` sie nur an), erfasst lokale Token-Kosten selbst (ccam überlässt das [ccusage](https://ccusage.com): `ccam ccusage`) und bringt Claude Code-Plugins mit, die ganze Flotten von Workern in tmux und anderen Terminals betreiben.
- CAAM, CCSwitcher und Claude Switcher lassen sich mit Homebrew installieren, und clauth und CAAM signieren die Prüfsummen ihrer Releases. ccam installierst du mit seinem Skript, einem `.deb` oder `go install`, und es prüft Prüfsummen ohne Signatur.

## Was passt zu dir?

Nimm ein Tool, das die Anmeldung austauscht, wenn du jeweils nur ein Konto nutzt oder eine laufende Sitzung das Konto ohne Neustart wechseln soll, auch schon bevor sie das Limit erreicht. Nimm ccam, wenn du Konten nebeneinander nutzen, eine gemeinsame Einrichtung haben und dasselbe Gespräch im nächsten Konto fortsetzen willst, ohne dass standardmäßig etwas neben Claude Code mitläuft, und das unter Linux, macOS oder Windows. Musst du nichts teilen, reichen [einfache Shell-Aliase](/compare/aliases).

Ob du mehr als ein Konto nutzen darfst, hängt von den Bedingungen ab, die für das jeweilige Konto gelten. Lies diese Bedingungen, bevor du anfängst.

**Team- und Enterprise-Plätze.** Die automatische Kontoauswahl (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, `n` im Dashboard und, sobald du es einschaltest, [`auto_switch`](/features/auto-switch)) wechselt auch zwischen Plätzen derselben Claude Team- oder Enterprise-Organisation. Das kann gegen die Bedingungen von Anthropic verstoßen. Lies die [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) und kläre das mit deiner Organisation und mit Anthropic, bevor du dich darauf verlässt.
