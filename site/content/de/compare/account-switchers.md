---
title: "Claude Code-Konto wechseln: ccam und andere Tools"
description: "ccam im Vergleich mit Paradev, claude-swap, CCS, clausona, clauth, CAAM, cux und anderen Tools zum Kontowechsel in Claude Code: Funktionen, Preis, Tempo."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "3ca94f6b28a7"
---

Tools zum Wechseln von Claude Code-Konten verfolgen einen von zwei Ansätzen. Die meisten tauschen die Anmeldung im einzigen `~/.claude`-Ordner aus, sodass immer nur ein Konto aktiv ist. Andere, darunter ccam, geben jedem Konto mit `CLAUDE_CONFIG_DIR` einen eigenen Ordner. So bleibt jedes Konto angemeldet, und mehrere können gleichzeitig laufen. ccam ergänzt geteilte Einstellungen und MCP-Server und setzt ein Gespräch im Ordner eines anderen Kontos fort. Paradev ist eine Desktop-App, in der du viele Coding-Agenten betreibst; der Kontowechsel ist eine ihrer Funktionen.

Kurz gesagt: ccam passt am besten, wenn du Claude Code mit mehreren Konten im Terminal nutzt und es kostenlos, ohne Registrierung und standardmäßig ohne mitlaufende Prozesse haben willst. Paradev passt besser, wenn du eine App für Claude Code, Codex und andere Agenten möchtest. Ein Tool, das die Anmeldung austauscht, passt, wenn eine laufende Sitzung das Konto wechseln soll, bevor sie das Limit erreicht. Details dazu stehen unter [Was passt zu dir?](#which-one-fits).

## Eine Anmeldung austauschen oder getrennte Ordner?

**Beim Austauschen der Anmeldung** gibt es nur einen Satz Einstellungen, MCP-Server und Verlauf, weil es nur einen Ordner gibt. Der Wechsel geht schnell, und eine laufende Sitzung kann die neue Anmeldung übernehmen. Neuere Versionen von Claude Code halten die Sitzung allerdings unter Umständen an, bis du den Kontowechsel bestätigst. Aber es ist immer nur ein Konto aktiv, und zwar für alle Terminals und Editoren gleichzeitig.

Zum Austauschen hält das Tool eine Kopie der Anmeldung jedes anderen Kontos vor und schreibt sie bei Bedarf an ihren Platz. Claude Code ersetzt beim Erneuern einer Anmeldung deren Refresh-Token, deshalb muss jede gespeicherte Kopie mit den laufenden Sitzungen synchron bleiben. Konten, die nach einem Wechsel abgemeldet sind oder erneut `/login` brauchen, gehören zu den Problemen, die diese Projekte am häufigsten beheben.

**Getrennte Ordner** sind die Methode, die [die Dokumentation von Claude Code beschreibt](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Jedes Konto bleibt angemeldet, und du kannst eine berufliche und eine private Sitzung nebeneinander laufen lassen. Jede Anmeldung bleibt in ihrem eigenen Ordner, wo Claude Code sie wie gewohnt erneuert. Der Preis: Jeder Ordner beginnt mit eigenen Einstellungen, eigenen MCP-Servern und eigenem Verlauf, sofern kein Tool sie teilt.

## Die Tools im Vergleich

Die Angaben stammen aus der Dokumentation und dem Quellcode der jeweiligen Projekte, Stand: 26. Dezember 2026. Keines der anderen Tools wurde für diese Seite installiert oder ausgeführt.

| Tool | Ansatz | Mehrere Konten gleichzeitig | 5-Stunden- und Wochennutzung | Wenn ein Limit erreicht ist | Plattformen |
| --- | --- | --- | --- | --- | --- |
| ccam | Getrennte Ordner | Ja | Ja, `ccam usage` | Eine Desktop-Benachrichtigung, mit dem ccam-Plugin; `ccam next --auto --continue` verschiebt das Gespräch zum Konto mit dem meisten Spielraum, mit oder ohne geteilten Verlauf; `/ccam:switch` gibt es an das Konto weiter, das du nennst, oder an das nächste; das optionale `auto_switch` (Linux, macOS) verschiebt es selbstständig; `ccam --fallback` wiederholt `-p`-Jobs; `ccam pick` verteilt Worker | Linux, macOS, Windows |
| [Paradev](https://paradev.com) | Desktop-App; ein Ordner pro Konto oder Anmeldungen im Router von Paradev | Ja | Ja, in der App | Local-Konten: Neue Agenten starten auf dem ersten Konto in deiner Reihenfolge, das Spielraum hat, und in einem angehaltenen Chat wählst du **Switch account**; Managed-Konten: Der Router probiert sie der Reihe nach durch | macOS; Linux (experimentell) |
| [claude-swap](https://github.com/realiti4/claude-swap) | Tauscht die Anmeldung; getrennte Ordner mit `cswap run` | Ja, mit `cswap run` | Ja | `cswap auto` tauscht die Anmeldung ab einem Schwellenwert (standardmäßig 90 %); die laufende Sitzung läuft weiter, sobald du bestätigst, oder ohne Rückfrage, wenn du diese Prüfung ausschaltest | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Getrennte Ordner; ein lokaler Proxy für gepoolte Konten | Ja | Teilweise: die macOS-Menüleisten-App; für Proxy-Konten auch ein Befehl und das Web-Dashboard | Konten, die dem Proxy hinzugefügt wurden, springen füreinander ein; Konten mit eigenem Ordner nicht | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Getrennte Ordner | Ja | Ja | Routen wählen ein Konto mit freiem Kontingent, bevor `clausona run` startet, können auf einen Reset warten und verteilen unterschiedliche Konten an Worker; eine laufende Sitzung bleibt bestehen | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Tauscht die Anmeldung; getrennte Ordner mit `clauth start` | Ja, mit `clauth start` | Ja | Optionale Fallback-Kette, die kurz vor dem Limit wechselt, solange seine Terminal-App oder sein Daemon läuft | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Tauscht die Anmeldung oder nutzt isolierte Profile | Ja, mit isolierten Profilen | Ja | `caam run` wiederholt nicht interaktive Befehle mit einem anderen Konto | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Tauscht die Anmeldung und legt sich als Wrapper um `claude` | Nein, ein aktives Konto | Ja | Tauscht die Anmeldung, startet Claude Code neu und setzt dasselbe Gespräch fort | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Tauscht die Anmeldung | Nein | Ja | Optionaler Wechsel ab einem Schwellenwert | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Tauscht die Anmeldung | Nein | Ja | Optionaler Wechsel bei 100 % | macOS |

ccswap ist ein Fork von claude-swap, der auch Codex-Anmeldungen verwaltet. [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) und [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) geben ebenfalls jedem Konto einen eigenen Ordner. Mehrere dieser Tools unterstützen auch andere Coding-Agenten wie Codex oder Gemini.

## Preis und Lizenz

| Tool | Preis | Lizenz | Registrierung beim Hersteller |
| --- | --- | --- | --- |
| ccam | Kostenlos, alle Funktionen | MIT | Nein |
| Paradev | Free-Tarif: Desktop-App, Kommandozeile und lokale Workspaces, mit mehreren Konten. [Kostenpflichtige Tarife](https://paradev.com/pricing): Pro $20 pro Nutzer und Monat ($16 bei jährlicher Abrechnung) ergänzt Fernzugriff, Smartphone-Apps, Automatisierungen und Cloud-Workspaces; Team $60 ($54 bei jährlicher Abrechnung); Ultra $200; Enterprise auf Anfrage | MIT | Ja, mit GitHub oder Google, auch im Free-Tarif |
| claude-swap, CCS, clausona, clauth, CCSwitcher | Kostenlos | MIT | Nein |
| CAAM | Kostenlos | MIT mit einer Zusatzklausel, die OpenAI und Anthropic keine Rechte einräumt | Nein |
| cux | Kostenlos | GPL-3.0 | Nein |
| Claude Switcher | Kostenlos | MIT laut README; im Repository gibt es keine Lizenzdatei | Nein |

Deine Claude-Abos bezahlst du in jedem Fall bei Anthropic. Kein Tool auf dieser Seite enthält Claude-Nutzung.

## Funktion für Funktion

„–“ bedeutet, dass weder die Dokumentation noch der Quellcode die Funktion zeigen. Bedingungen stehen in der Zelle.

| Funktion | ccam | Paradev | claude-swap | CCS | clausona | clauth | CAAM | cux | CCSwitcher | Claude Switcher |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Mehrere Konten gleichzeitig | Ja | Ja | Ja | Ja | Ja | Ja | Ja | Nein | Nein | Nein |
| Verschiebt eine laufende Sitzung selbstständig | Optional, am Limit (Linux, macOS) | Managed-Konten, über seinen Router | Optional | Proxy-Konten | – | Optional | Optional, in tmux oder WezTerm | Ja | Optional | Optional |
| Wechselt eine laufende Sitzung vor dem Limit | Nein | – | Ja | – | – | Ja | – | Mit niedrigerem Schwellenwert | Ja | – |
| Dasselbe Gespräch im nächsten Konto | Ja, als Kopie ohne geteilten Verlauf | Ja | Ja | Mit geteiltem Verlauf | Mit geteiltem Verlauf | Ja | Mit geteiltem Verlauf | Ja | Ja | Ja |
| Wiederholt einen `claude -p`-Job am Limit | Ja | – | – | – | – | – | Ja | – | – | – |
| Wählt ein Konto mit Spielraum für einen neuen Agenten oder ein Skript | Ja, nach Nutzung | Ja, in deiner Reihenfolge | Ja, durch Ändern der Anmeldung | Proxy-Konten | Ja, nach Nutzung | Ja | Ja, nach Nutzung | – | – | – |
| Festlegen, welche Elemente Konten teilen | Jedes Element, pro Gruppe | Feste Liste | Einstellungen und Verlauf | Einstellungen und Verlauf | Verlauf | Alles oder nichts | Erweiterungen, einzeln | Ein Ordner | Ein Ordner | Ein Ordner |
| Konto pro Projektordner | Ja | – | Ja | – | Ja | – | Ja | Ja | – | – |
| API-Schlüssel | Ja | Ja | Ja, nicht mit `cswap run` | Ja | Ja | Ja | Ja | – | – | – |
| Token-Zahlen oder Kosten | Tokens; Kosten über ccusage | Beides | Tokens | Beides | Beides | Beides | Beides | Tokens | Beides | – |
| Andere Coding-Agenten | Nein | Codex und viele weitere | Nein | Codex, Droid | Codex | Codex | Codex, Gemini und weitere | – | Nein | Codex |
| Oberfläche neben Befehlen | Terminal-Dashboard, Menüleiste über SwiftBar | Desktop-App | Terminal-Dashboard, Menüleiste | Web-Dashboard, Menüleiste | Terminal-Dashboard | Terminal-Dashboard | Terminal- und Web-Dashboards | – | Menüleiste, Widgets | Menüleiste |
| Legt pro Agent einen Git-Worktree an | Nur Remote Control-Sitzungen | Ja | Nur Remote Control-Sitzungen | – | Mit seinen Plugins | – | – | – | – | – |
| JSON-Ausgabe für Skripte | Ja | Ja | Ja | Ja | Ja | Ja | Ja | Einige Befehle | – | – |

## Was jedes Tool bietet und ob ccam es hat

| Tool | Wodurch es auffällt | In ccam |
| --- | --- | --- |
| Paradev | Ein Fenster für viele Agenten: ein Worktree pro Aufgabe, Diffs und Pull Requests, Cloud-Workspaces, Smartphone-Apps, Automatisierungen | Mehrere Konten, ihre Nutzung, geteilte Einrichtung und geteilter Verlauf: ja. Vom Smartphone: mit [Remote Control von Claude Code](/guides/remote-control). Worktrees, Diffs, Cloud-Workspaces und Automatisierungen: nein |
| claude-swap | Wechselt vor dem Limit; ein Claude Desktop-Fenster pro Konto; Export und Import von Konten | Ein Claude Desktop-Fenster pro Konto mit `ccam desktop` (macOS, Windows; experimentell). Verschiebt eine Sitzung erst nach dem Limit; kein Export |
| CCS | Modelle von Drittanbietern und lokale Modelle, ein Web-Dashboard, ein Proxy, der Anfragen verteilt | [API-Schlüssel-Konten](/features/api) für Endpunkte im Format von Anthropic, ein Terminal-Dashboard; kein Proxy |
| clausona | Routen, die pro Lauf ein Konto wählen, MCP-Server pro Konto ein- oder ausgeschaltet, Plugins, die ganze Flotten von Workern betreiben | `ccam pick` und `ccam next --auto` wählen nach Nutzung, Gruppen bestimmen, wer die MCP-Server bekommt, [`ccam agent`](/features/agent) führt Subagenten auf anderen Konten aus |
| clauth | Eine Fallback-Kette, einen Prompt aus Claude Code heraus an ein anderes Konto übergeben, Berechtigungsfragen auf dem Smartphone | `auto_switch` nach dem Limit, `ccam agent`; auf dem Smartphone mit Remote Control |
| CAAM | Viele Agenten, Wiederholungen von `claude -p`, Cooldowns und Health-Scores, Sync über SSH | Wiederholungen mit `--fallback` und ein Limit-Eintrag, der volle Konten überspringt; keine anderen Agenten, kein Sync |
| cux | Setzt eine angehaltene Sitzung selbstständig fort, ein Pool von Konten pro Projekt, Wiederholungen nach API-Fehlern | `auto_switch` und [ein Konto pro Ordner](/features/folder); keine Pools, keine Wiederholungen nach API-Fehlern |
| CCSwitcher, Claude Switcher | Nutzung und Wechsel in der macOS-Menüleiste | Nutzung im Terminal, im [Dashboard](/features/dashboard) und in der Statuszeile von Claude Code sowie in der Menüleiste mit `ccam menubar` (setzt SwiftBar voraus) |

## Orca, T3 Code und cc-switch

Diese drei Desktop-Apps können weit mehr als Konten wechseln, deshalb stehen sie nicht in den Tabellen oben. Alle sind kostenlos, stehen unter der MIT-Lizenz und laufen unter macOS, Windows und Linux. Die Angaben stammen aus ihrer eigenen Dokumentation und ihrem Quellcode, Stand 26. Dezember 2026; keine wurde installiert oder ausgeführt.

- **[Orca](https://github.com/stablyai/orca)** führt viele Arten von Agenten in einem Fenster aus und hat eine Handy-App. Jedes Claude-Konto, das du hinzufügst, bekommt einen eigenen Ordner, und die Wahl eines anderen Kontos gilt für neue Sitzungen. Orca zeigt die Nutzung aller Konten und kann eine Sitzung an einem Limit ins nächste verschieben; die Dokumentation beschreibt das für Codex, und der Quellcode deckt auch Claude ab. Orca sendet Nutzungsdaten unter zufälligen Kennungen, solange du das nicht abschaltest.
- **[T3 Code](https://github.com/pingdotgg/t3code)** steuert Claude Code, Codex und andere Agenten vom Desktop, vom Browser oder vom Handy aus. Für ein zweites Claude-Konto legst du einen Ordner an, meldest dich dort mit `CLAUDE_CONFIG_DIR` an und fügst ihn in den Einstellungen hinzu. Ein Gespräch bleibt bei dem Ordner, in dem es begonnen hat, und einen automatischen Kontowechsel gibt es bewusst nicht. T3 Code sendet einige Nutzungsdaten, solange du das nicht abschaltest.
- **[cc-switch](https://github.com/farion1231/cc-switch)** wechselt den Anbieter und das Modell, die Claude Code, Codex und andere Tools verwenden. Bei mehreren Claude-Abos tauscht es entweder die Anmeldung für alle Terminals und Editoren auf einmal aus oder öffnet ein Terminal im eigenen Ordner eines Kontos. Es zeigt das verbleibende Kontingent und wechselt absichtlich nicht das Konto, wenn eines zur Neige geht.

ccam kümmert sich nur um die Konten, in dem Terminal, das du schon benutzt: Es teilt die Einrichtung Eintrag für Eintrag, setzt ein Gespräch mit einem anderen Konto fort und wählt Konten für Skripte aus. Für eine App rund um deine Agenten nimm Orca oder T3 Code; wenn du oft Anbieter und Modelle wechselst, cc-switch.

## Paradev oder ccam?

Paradev (früher Superset) ist ein Workspace, ccam ein Launcher. Beide können jedem Konto einen eigenen Ordner geben, die 5-Stunden- und die Wochennutzung jedes Kontos zeigen, Einstellungen, Erweiterungen und MCP-Server teilen und ein Gespräch als anderes Konto fortsetzen. In diesen Punkten unterscheiden sie sich:

- **Wo du arbeitest.** Die Kontoreihenfolge von Paradev gilt für Agenten, die über Paradev gestartet werden: in seiner App, in seinen Terminals oder mit seiner Kommandozeile. ccam arbeitet in jedem Terminal und in Skripten, auch unter Windows.
- **Am Limit.** Bei Local-Konten startet Paradev neue Agenten auf dem ersten Konto in deiner Reihenfolge, das Spielraum hat, und einen angehaltenen Chat verschiebst du selbst. Bei Managed-Konten probiert sein Router sie der Reihe nach durch. ccam wählt danach, wie viel Spielraum jedes Konto hat, wiederholt `claude -p`-Jobs mit `--fallback` und verschiebt eine angehaltene Sitzung selbstständig, wenn du `auto_switch` einschaltest (Linux, macOS).
- **Wohin Anmeldungen gehen.** Das Formular von Paradev zum Hinzufügen eines Kontos steht zunächst auf **Managed**. Das speichert die Anmeldung im Router von Paradev, damit sie auch in Cloud-Workspaces funktioniert. Die Anfragen von Claude Code laufen dann laut den [Entwicklernotizen von Paradev](https://github.com/ParadevAI/Paradev/blob/4e4809569259cf7e92ab67707d2b4f73b6a220aa/docs/agent-tooling.md) über diesen Router, obwohl in der FAQ steht, dass Paradev Modellaufrufe nie über einen Proxy leitet. **Local** behält die Anmeldung auf deinem Computer. Bei ccam bleibt eine Anmeldung immer auf deinem Computer, und Anfragen gehen direkt an den Endpunkt des Kontos.
- **Teilen.** Paradev teilt eine feste Liste. In ccam wählst du Element für Element und Konto für Konto.
- **Registrierung und Telemetrie.** Paradev verlangt eine Anmeldung und sendet Nutzungsdaten, sofern du das nicht ausschaltest. ccam hat beides nicht.
- **Alles rund um den Agenten.** Worktrees, Diffs, Pull Requests, ein Browser, Cloud-Workspaces und Smartphone-Apps gibt es in Paradev, nicht in ccam.

## Wie sie aufgebaut sind

| Tool | Geschrieben in | Während Claude Code läuft | Kopiert Anmeldungen hin und her | Was Konten teilen können |
| --- | --- | --- | --- | --- |
| ccam | Go, eine statische Binärdatei | Standardmäßig nichts: ccam ersetzt sich durch `claude` (unter Windows, wo das nicht geht, wartet es, bis Claude Code sich beendet); mit eingeschaltetem `relay` oder `auto_switch` läuft ccam neben interaktiven Sitzungen weiter, und mit `--fallback` und `ccam agent` bleibt es als Elternprozess bestehen | Nein | Gruppen: Jede nennt die Elemente, die sie teilt, und ihre Konten; ein Konto kann in mehreren sein |
| Paradev | TypeScript, eine Desktop-App (Electron) | Die App und ihr Hintergrunddienst; Managed-Konten fügen den Router von Paradev hinzu | Local-Konten: nein; Managed-Konten liegen im Router | Eine feste Liste aus `~/.claude`: Einstellungen, `CLAUDE.md`, Erweiterungen, MCP-Server, Verlauf |
| claude-swap | Python 3.12+, installiert mit uv oder pipx | Mit `cswap run` nichts (unter Windows wartet es auf Claude Code); `cswap auto` und die Menüleisten-App laufen weiter | Ja, wenn es die Anmeldung tauscht und in die Ordner von `cswap run` | Mit `cswap run`: Einstellungen, `CLAUDE.md`, Skills, Befehle, Agenten und Regeln zusammen, keine Plugins; der Verlauf lässt sich abschalten; MCP-Server werden bei jedem Start kopiert |
| CCS | Node.js 18+ oder Bun | CCS bleibt als Elternprozess bestehen; Pools fügen einen lokalen Proxy hinzu | Nein bei den Kontoordnern; Pools verwalten eigene Anmeldungen | Pro Konto geteilt oder lokal, Verlauf in Kontextgruppen; MCP-Server werden kopiert |
| clausona | TypeScript, Node.js 20+ | Einfaches `claude` läuft über eine Shell-Funktion; `clausona run` behält Node als Elternprozess; nach jedem Beenden ein Node-Prozess im Hintergrund | Nein, erneuert aber selbst die Tokens ungenutzter Konten, um deren Nutzung zu lesen | Alles außer kontoeigenen Dateien, ausgehend von einem primären Konto; Gespräche optional; mit `claude mcp add` hinzugefügte Server werden nicht geteilt |
| clauth | Rust | Mit `clauth start` bleibt clauth als Elternprozess bestehen; für den automatischen Wechsel läuft seine Terminal-App oder ein Daemon | Ja, wenn es die Anmeldung tauscht | Das ganze `~/.claude` oder nichts |
| CAAM | Go | Hängt vom Modus ab; ein optionaler Daemon | Ja, im Vault- und im Shallow-Modus | Hängt vom Modus ab: ein Ordner, ausgewählte Erweiterungen oder geteilter Verlauf bei getrennten Einstellungen |
| cux | Go | Ein Wrapper bleibt um `claude` herum | Ja | Alles: ein Ordner |
| CCSwitcher, Claude Switcher | macOS-Apps (Swift, Python) | Die Menüleisten-App | Ja | Alles: ein Ordner |

## Tempo und Größe

Nur ccam wurde für diese Seite gemessen. Die übrigen Angaben stammen von den Projekten selbst und messen Unterschiedliches, deshalb ergeben sie keine Rangfolge der Tools. Die Downloadgrößen sind die des neuesten Releases am 26. Dezember 2026.

| Tool | Veröffentlichtes Tempo | Download |
| --- | --- | --- |
| ccam | Etwa 4 ms zusätzlich bei jedem Start | 4 bis 5 MB |
| Paradev | – | 240 bis 275 MB |
| claude-swap | – | Python-Paket; braucht Python |
| CCS | – | npm-Paket; braucht Node.js oder Bun |
| clausona | Eine Zehntelsekunde oder mehr, wenn clausona selbst startet; einfaches `claude` startet meist ohne es aus einem Skript im Cache | 1,5 MB; braucht Node.js |
| clauth | – | 21 bis 30 MB |
| CAAM | Etwa 50 ms, um eine Anmeldung zu wechseln | 11 bis 12 MB, komprimiert |
| cux | Etwa 2 Sekunden, um Claude Code im nächsten Konto neu zu starten | 6,5 bis 7 MB |
| CCSwitcher | – | 7,5 MB |
| Claude Switcher | – | 16 MB |

## Was ccam gut macht

### Anmeldungen bleiben, wo Claude Code sie abgelegt hat

ccam kopiert nie eine Claude-Anmeldung von einem Ort an einen anderen. Die Anmeldung jedes Kontos bleibt in seinem eigenen Ordner, unter macOS im eigenen Schlüsselbundeintrag dieses Ordners, und Claude Code selbst erneuert sie. Es gibt keine gespeicherte Kopie, die aus dem Takt geraten kann. Ein vorhandenes `~/.claude`, das du mit `ccam import` registrierst, behält den Schlüsselbundeintrag, den einfaches `claude` verwendet, und bleibt so auf beiden Wegen angemeldet.

Ein abgelaufenes Token erneuert ccam nur im Dashboard und mit `ccam usage --refresh`. Bei einer Anmeldung im macOS-Schlüsselbund startet es Claude Code kurz und lässt das Token von Claude Code erneuern. Jede andere Anmeldung erneuert ccam selbst, außer in einem importierten `~/.claude`: Vorher setzt es eine Sperre und verweigert die Erneuerung, solange das Konto läuft, egal wie Claude Code gestartet wurde (auch Hintergrundsitzungen und ihr Daemon zählen), und solange Claude Code diese Anmeldung gerade selbst erneuert. So tauscht ccam nie ein Token unter einer laufenden Sitzung aus.

### Standardmäßig läuft nichts zwischen dir und Claude Code

ccam liest eine Datei, prüft seine Links und ersetzt sich durch `claude` (`exec`). Standardmäßig gibt es während der Arbeit keinen ccam-Prozess, keinen Wrapper, keinen Proxy und keinen Daemon: Standardeingabe, Signale und Exit-Code gehören Claude Code, und seine Anfragen gehen direkt an Anthropic. Windows kann einen Prozess nicht ersetzen. Dort startet ccam Claude Code in derselben Konsole, wartet auf den Exit-Code und tut sonst nichts. Mit `relay = true` oder `auto_switch = true` läuft ccam auf dieselbe Weise neben interaktiven Sitzungen weiter, damit es ein Gespräch in einem anderen Konto fortsetzen kann. Die Anfragen von Claude Code gehen trotzdem direkt an Anthropic.

Ein Konto so zu starten kostet etwa 4 ms, im 95. Perzentil unter 6 ms, bei 12 MB Spitzenspeicher ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) mit hyperfine, 300 Durchläufe). Auf demselben Laptop braucht allein der Start des Python-Interpreters 13 ms und der von Node.js 31 ms, bevor ein Programm überhaupt etwas tut.

### Gruppen bestimmen, was geteilt wird

MCP-Server, `settings.json`, `CLAUDE.md`, Erweiterungen (Agenten, Befehle, Skills, Plugins) und der Gesprächsverlauf sind fünf getrennte Elemente. Eine Gruppe nennt die Elemente, die sie teilt, und die Konten, die zu ihr gehören. So können zwei berufliche Konten den Verlauf in einer Gruppe `work` teilen, während ein privates Konto seinen eigenen behält, und alle drei teilen über `default` dieselben MCP-Server. `ccam group set work --add memory` ändert alle Konten der Gruppe in einem Plan. Das [Dashboard](/features/dashboard) macht dasselbe mit Kontrollkästchen und graut ein Element aus, das ein Konto schon aus einer anderen Gruppe bekommt.

- MCP-Server übergibt ccam beim Start mit `--mcp-config`. Die Datei `.claude.json`, die Claude Code während einer Sitzung neu schreibt, rührt ein Start deshalb standardmäßig nie an. ccam schreibt dort nur in Schritten, die das ankündigen, unter der Sperre von Claude Code und mit einer Sicherung: für Remote Control nach einer Rückfrage, wenn ein Konto das Teilen von MCP beendet oder wieder aufnimmt, wenn `ccam mcp` Server ändert, die dorthin kopiert wurden, wenn du Server aus `~/.claude` kopierst, und bei `ccam mcp import`. `ccam mcp add` fügt einen Server einmal für die ganze Gruppe hinzu.
- Die übrigen Elemente sind Links in den Gruppenordner, sodass eine Änderung in einem Konto sofort in den anderen sichtbar ist. Beim Start kopiert ccam nichts.
- Anmeldungen, `.claude.json` und den Laufzeitzustand teilt ccam nie.

### Jede Änderung wird erst gezeigt und gesichert

`ccam group` und `ccam migrate` zeigen einen Plan und fragen nach, bevor sie etwas verschieben. Unterscheidet sich eine Datei zwischen einem Konto und seiner Gruppe, entscheidest du: die Kopie der Gruppe behalten, deine verwenden oder das JSON zusammenführen. In Ordnern bleibt die Kopie der Gruppe, und der Plan nennt die abweichenden Dateien. Originale kommen nach `.ccam-backup/<time>/`. Ein entferntes Konto meldet ccam ab und verschiebt seinen Ordner in einen Papierkorbordner. Dateien ersetzt ccam mit einer einzigen Umbenennung, sodass ein unterbrochener Schreibvorgang die alte Datei hinterlässt. `--dry-run` zeigt, was Starten, Teilen, Migrieren, Kurzbefehle, Updates und Reparaturen tun würden. `ccam doctor --fix` repariert kaputte Links und Berechtigungen.

### Dasselbe Gespräch im nächsten Konto

`ccam next --auto --continue` fragt alle Konten gleichzeitig nach ihrer Nutzung, öffnet das mit dem meisten Spielraum und setzt das Gespräch fort. Mit geteiltem Verlauf ist es dasselbe Gespräch. Ohne geteilten Verlauf kopiert Claude Code es in das neue Konto (`--resume <file> --fork-session`), und ccam sagt dir, wie viele Tokens die erste Antwort erneut liest.

Hält ein Limit eine Sitzung an, zeigt der Hook des ccam-Plugins in Terminals, die das unterstützen, eine Benachrichtigung, und `/ccam:switch` gibt das Gespräch weiter. Standardmäßig entscheidest du, wann gewechselt wird. Mit eingeschaltetem `auto_switch` (Linux, macOS) verschiebt ccam die Sitzung selbst, aber erst, nachdem Claude Code sie an einem Limit angehalten hat, und nur zu einem Konto derselben Art wie dem bisherigen: einem anderen Platz derselben Organisation oder einem anderen privaten Tarif ([Details](/features/auto-switch)).

Nichts überwacht deine Nutzung im Hintergrund, und standardmäßig bleiben Entscheidungen nach Nutzung innerhalb derselben Team- oder Enterprise-Organisation oder unter privaten Tarifen, solange ccam die Tarife beider Konten kennt. Ein Firmengespräch landet also nicht versehentlich in einem privaten Konto. Mit `ccam statusline` schlägt die Statuszeile den Befehl vor, sobald ein Konto 90 % erreicht.

Skripte können nicht auf dich warten, deshalb wechselt `ccam --fallback work -p "…"` für sie: Erreicht das Konto sein Limit, führt ccam denselben Befehl erneut mit dem Konto aus, das den meisten Spielraum hat, und gibt nur die Ausgabe des Durchlaufs aus, der zu Ende gelaufen ist. Einen Fehler, der kein Nutzungslimit ist, gibt ccam unverändert weiter. Für parallele Worker gibt `ccam pick` jedem ein anderes Konto mit Spielraum, und beide Befehle beenden sich mit Code 75, wenn kein Konto mehr Spielraum hat.

### Das richtige Konto in jedem Ordner

`ccam folder work ~/code/company` sorgt dafür, dass jeder Start ohne Kontonamen in diesem Ordner `work` verwendet, während deine übrigen Projekte beim Standardkonto bleiben. Die Einstellung steht in derselben `config.toml`, die jeder Start ohnehin liest, und kostet deshalb keine Zeit.

### Eine Binärdatei, geprüfte Downloads

ccam ist eine statische Binärdatei von etwa 12 MB für Linux, macOS und Windows, ohne Laufzeitumgebung, die du installieren müsstest. Die Installationsskripte (`install.sh`, `install.ps1`) und `ccam update` prüfen jeden Download anhand der SHA-256-Prüfsummen des Releases, und ccam aktualisiert sich nie, ohne zu fragen. Telemetrie gibt es nicht: Die einzigen Anfragen sind Nutzungsabfragen bei Anthropic für deine Konten, parallel mit 3 Sekunden Timeout und 60 Sekunden Cache, Erneuerungen abgelaufener Anmeldungen im Dashboard und mit `ccam usage --refresh`, die Prüfung des Dashboards bei GitHub auf ein neueres Release beim Öffnen und die Downloads, die du anforderst. Mit `usage_source = "claude"` laufen sogar die Nutzungsabfragen über Claude Code, und ccam sendet kein Token.

## Wo andere Tools mehr können

- Paradev ist ein ganzer Workspace: Es legt Worktrees an, zeigt Diffs und Pull Requests, führt Agenten in der Cloud aus und hat Smartphone-Apps. ccam führt nur Claude Code aus.
- claude-swap, clauth und CCSwitcher können die Anmeldung unter einer laufenden Sitzung wechseln, bevor das Konto sein Limit erreicht, und cux startet die Sitzung standardmäßig im nächsten Konto neu. ccam wechselt `-p`-Durchläufe mit `--fallback` und verschiebt eine interaktive Sitzung nur dann selbst, wenn `auto_switch` eingeschaltet ist (Linux, macOS), und erst, nachdem Claude Code sie an einem Limit angehalten hat. Sonst verschiebst du sie selbst, mit einer Benachrichtigung am Limit und `/ccam:switch`.
- Unter Windows ohne Entwicklermodus teilt ccam Ordner, aber keine einzelnen Dateien wie `settings.json` (das erste `ccam add` teilt dann nur MCP-Server und Erweiterungen). claude-swap und CCS kopieren solche Dateien dort stattdessen.
- CCSwitcher, Claude Switcher, claude-swap und CCS haben eine eigene macOS-Menüleisten-App; das Menü von ccam braucht SwiftBar.
- Paradev, CCS, clausona, CAAM, clauth, ccswap und Claude Switcher verwalten auch Codex und andere Coding-Agenten.
- clausona schaltet außerdem MCP-Server pro Konto ein und aus (bei ccam bestimmt das die Gruppe), erfasst lokale Token-Kosten selbst (ccam zählt Tokens mit `ccam tokens` und überlässt die Kosten [ccusage](https://ccusage.com): `ccam ccusage`) und bringt Claude Code-Plugins mit, die ganze Flotten von Workern in tmux und anderen Terminals betreiben.
- CAAM, CCSwitcher und Claude Switcher lassen sich mit Homebrew installieren, und clauth und CAAM signieren die Prüfsummen ihrer Releases. ccam installierst du ebenfalls mit Homebrew, und es prüft Prüfsummen ohne Signatur.

## Was passt zu dir?

Kein Tool ist für alle das beste. Für den Betrieb mehrerer Claude Code-Konten im Terminal empfehlen wir ccam. Wir entwickeln es selbst, prüfe die Tabellen also an deinen eigenen Anforderungen.

- **ccam**: Konten nebeneinander, eine gemeinsame Einrichtung, dasselbe Gespräch im nächsten Konto und standardmäßig nichts, was neben Claude Code mitläuft. Kostenlos, ohne Registrierung, unter Linux, macOS und Windows.
- **Paradev**: mehrere Arten von Agenten in einer Desktop-App, mit Worktrees und Code-Review, unter macOS. Kostenlos für lokale Arbeit; Fernzugriff, Smartphone-Apps und die Cloud sind kostenpflichtig.
- **claude-swap, clauth oder CCSwitcher**: eine laufende Sitzung, die das Konto vor dem Limit wechselt. claude-swap und clauth können Konten auch nebeneinander betreiben; CCSwitcher ist eine macOS-Menüleisten-App mit einem aktiven Konto.
- **CCS**: Modelle von Drittanbietern und lokale Modelle neben deinen Claude-Konten sowie Codex.
- **clausona, clauth oder CAAM**: auch Codex-Konten, verwaltet aus einem Terminal.
- **[Einfache Shell-Aliase](/compare/aliases)**: zwei Konten, bei denen nichts geteilt wird.

Ob du mehr als ein Konto nutzen darfst, hängt von den Bedingungen ab, die für das jeweilige Konto gelten. Lies diese Bedingungen, bevor du anfängst.

**Team- und Enterprise-Plätze.** Die automatische Kontoauswahl (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, `n` im Dashboard und, sobald du es einschaltest, [`auto_switch`](/features/auto-switch)) wechselt auch zwischen Plätzen derselben Claude Team- oder Enterprise-Organisation. Das kann gegen die Bedingungen von Anthropic verstoßen. Lies die [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) und kläre das mit deiner Organisation und mit Anthropic, bevor du dich darauf verlässt.
