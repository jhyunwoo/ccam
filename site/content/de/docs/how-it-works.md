---
title: "So funktioniert ccam"
description: "Wie ccam jedes Claude Code-Konto in einem eigenen Ordner hält, Claude Code in etwa 4 ms startet, Dateien über Links teilt und die Nutzung aller Konten kennt."
updated: 2026-12-22
order: 3
translation: machine
sourceHash: "d1b119bdb5a0"
---

ccam ist ein Launcher. Es gibt jedem Konto einen eigenen Konfigurationsordner für Claude Code, startet Claude Code mit diesem Ordner und zieht sich dann zurück: Alles Weitere erledigt Claude Code wie gewohnt. Wenn du die wenigen beteiligten Bausteine kennst, kannst du vorhersagen, was ccam tut: welches Konto ein Befehl verwendet, was die Konten teilen, woher die Nutzungszahlen kommen und wann ccam noch läuft.

## Ein Konto ist ein Ordner

Claude Code speichert Anmeldung, Einstellungen und Gesprächsverlauf in einem Ordner, standardmäßig in `~/.claude`. Nennt `CLAUDE_CONFIG_DIR` einen anderen Ordner, nimmt Claude Code diesen. Ein ccam-Konto ist genau so ein Ordner: `~/.local/share/ccam/profiles/<name>/` bei einem Konto, das ccam angelegt hat, oder ein Ordner, den du mit `ccam import` an Ort und Stelle registriert hast, etwa `~/.claude`. Was in dem Ordner liegt, steht unter [CLAUDE_CONFIG_DIR erklärt](/guides/claude-config-dir).

Die Anmeldung bleibt, wo Claude Code sie abgelegt hat: in `.credentials.json` im Ordner oder unter macOS im Schlüsselbund, eingetragen unter dem Pfad des Ordners. ccam kopiert oder verschiebt nie eine Anmeldung. `~/.config/ccam/config.toml` führt die Konten, die Gruppen und die Ordnerregeln auf und ist die einzige Konfigurationsdatei, die ein Start liest.

## Claude Code starten

Ein Start durchläuft jedes Mal dieselben Schritte, von der Befehlszeile bis zu Claude Code:

<!-- motion:launch -->

1. ccam liest `config.toml` und findet das Konto über seinen Namen oder seine Nummer. Ohne Namen nimmt es das Konto des Ordners oder das Standardkonto ([Wie ccam ein Konto wählt](/docs/account-selection#starting-without-an-account-name)).
2. Dann sucht es das Programm `claude`. Den Pfad merkt es sich in `~/.local/state/ccam/claude-path`, zusammen mit der Änderungszeit der Datei und einem Hash von `PATH`. Erst wenn sich eines davon ändert, durchsucht ccam `PATH` erneut. Mit `claude_bin` in `config.toml` gibst du einen eigenen Pfad an (`~/` wird aufgelöst). Ist dieser keine ausführbare Datei, bricht der Start mit `claude_bin X is not an executable file. Check claude_bin in config.toml` ab, bevor irgendetwas geschrieben wird. Ein `claude`, das in Wahrheit ccam selbst ist, lehnt ccam ab, weil es sich sonst endlos selbst aufrufen würde.
3. Es prüft die Links zwischen dem Kontoordner und seinen Gruppen, mit ein oder zwei Systemaufrufen pro Element. Einen fehlenden Link legt es sofort an. Bei allem, was Daten kosten könnte, bricht ccam den Start ab und verweist auf `ccam doctor --fix`.
4. Es fügt die MCP-Server der Gruppe als ein einziges Argument `--mcp-config=<path>` vor deinen eigenen Argumenten ein ([Geteilte MCP-Server](/features/mcp)).
5. ccam vermerkt die Sitzung in `~/.local/state/ccam/locks/profile-<name>/`, damit andere ccam-Befehle wissen, dass das Konto läuft. Läuft im selben Ordner schon eine andere Sitzung, die den Gesprächsverlauf dieses Kontos teilt, warnt es. Lässt sich der Vermerk nicht schreiben, startet Claude Code trotzdem: `ccam: could not mark the session as running (…); starting Claude Code anyway`. Ob ein Konto läuft, erkennt ccam außerdem an den eigenen Einträgen von Claude Code im Kontoordner. So sieht es auch Claude Code, das ohne ccam gestartet wurde: einfaches `claude`, eine IDE oder Hintergrundsitzungen.
6. Zum Schluss setzt es den Terminaltitel auf `claude · <name>`, schreibt die Startzeit nach `~/.local/state/ccam/last-used/<name>` und ersetzt sich per `exec` durch `claude`.

Beim Start von Claude Code zeigt `CLAUDE_CONFIG_DIR` auf den Kontoordner, und `CCAM_PROFILE` enthält den Kontonamen. Geerbte Werte dieser Variablen entfernt ccam vorher, ebenso ein geerbtes `CCAM_RELAY`. Für ein mit `ccam import` registriertes `~/.claude` setzt es unter macOS und Windows außerdem `CLAUDE_SECURESTORAGE_CONFIG_DIR` auf einen leeren Wert. So verwenden das Konto und einfaches `claude` dieselbe gespeicherte Anmeldung (im Schlüsselbund oder in der Anmeldeinformationsverwaltung).

Weil sich ccam durch `claude` ersetzt, bleibt es nicht im Speicher: Tastatureingaben, Signale und der Exit-Code gehören allein Claude Code, und die Argumente kommen genau so an, wie du sie getippt hast, nie über einen Shell-String. Windows kennt kein `exec`. Dort startet ccam `claude.exe` als Kindprozess mit derselben Umgebung, denselben Argumenten und derselben Konsole, wartet, bis der Prozess endet, und beendet sich mit seinem Exit-Code. Ctrl+C erreicht Claude Code direkt über die Konsole, deshalb ignoriert ccam es, während es wartet.

Was nach einer Sitzung zu tun ist, erledigt ccam erst beim nächsten Start. Erst dann bemerkt es zum Beispiel einen MCP-Server, den du mit `claude mcp add` hinzugefügt hast.

Ein Kurzbefehl wie `ccwork` nimmt denselben Weg. ccam erkennt ihn an dem Namen, unter dem es gestartet wurde, und `ccam <name>` am ersten Argument. Nur ein ccam-Befehl wie `ccam usage` durchläuft den vollständigen Befehlsparser von ccam:

<!-- motion:launch-route -->

ccam verzögert den Start von Claude Code um etwa 4 ms. Erlaubt sind 10 ms, und `scripts/perf-check.sh` prüft, dass ccam dieses Budget einhält. Wie lange jeder Schritt dauert, zeigt `CCAM_TRACE=1`:

```console
$ CCAM_TRACE=1 ccam --dry-run work >/dev/null
ccam trace: start                 2.830ms (total 2.830ms)
ccam trace: load config           0.397ms (total 3.227ms)
ccam trace: prepare               0.112ms (total 3.339ms)
ccam trace: check links           0.238ms (total 3.578ms)
ccam trace: prelaunch             0.083ms (total 3.661ms)
```

## Teilen über Gruppen

Eine Gruppe teilt ausgewählte Elemente zwischen ihren Konten über einen Ordner, `~/.local/share/ccam/groups/<group>/`. In jedem Konto ist ein geteiltes Element ein Link auf die Kopie der Gruppe, sodass eine Änderung in einem Konto in allen erscheint. Teilen lassen sich MCP-Server, `settings.json`, die globale `CLAUDE.md`, Erweiterungen (Agenten, Befehle, Skills, Plugins, Ausgabestile und Regeln) und der Gesprächsverlauf. Dein erstes Konto legt die Gruppe `default` an, die alles außer dem Gesprächsverlauf teilt.

Die Anmeldedateien `.credentials.json` und `.claude.json` werden nie geteilt: ccam verlinkt nur Pfade aus einer festen Liste, und diese beiden stehen nicht darauf. Bevor ccam etwas verschiebt, zeigt es einen Plan und sichert, was es ersetzt. Alles Weitere über Gruppen erklärt [Zwischen Konten teilen](/features/share).

## Woher die Nutzungszahlen kommen

`ccam usage` fragt den Nutzungs-Endpunkt von Anthropic für alle Konten gleichzeitig ab, jedes mit seiner eigenen Anmeldung, und wartet pro Konto höchstens 3 Sekunden. Zahlen, die jünger als 60 Sekunden sind, verwendet es wieder. Antwortet ein Konto nicht, zeigt ccam die zuletzt gespeicherten Zahlen, auch die, die die Statuszeile während deiner Arbeit gespeichert hat. Mit `usage_source = "claude"` fragt Claude Code die Zahlen selbst ab, und ccam sendet kein Token.

Hält Claude Code eine Sitzung an einem Nutzungslimit an, vermerkt das ccam-Plugin, welches Zeitfenster voll war und wann es zurückgesetzt wird. Bis dahin zählt dieses Fenster als 100 %, egal, was die anderen Zahlen zeigen, es sei denn, eine Nutzungsabfrage mindestens 5 Minuten nach dem Limit zeigt dort wieder Spielraum. So wählt ccam das Konto nicht zu früh wieder. Quellen, Cache und Limit-Eintrag beschreibt [Nutzung aller Konten](/features/usage).

## Das Claude Code-Plugin

Das [ccam-Plugin](/docs/install#claude-code-plugin) verbindet Claude Code mit ccam:

- Ein Hook läuft, wenn eine Antwort an einem Nutzungslimit abbricht. Er zeigt eine Benachrichtigung, hält das Limit fest und notiert das Gespräch, damit `ccam next --continue` genau dieses Gespräch fortsetzt. Ist [`auto_switch`](/features/auto-switch) eingeschaltet, stößt er auch den Wechsel zu einem anderen Konto an.
- `/ccam:switch` notiert das Gespräch und beendet die laufende Antwort, damit du es mit einem anderen Konto fortsetzen kannst ([Am Limit weitermachen](/features/next#inside-claude-code)).
- `/ccam:usage` und `/ccam:ext` zeigen die Nutzung und die Erweiterungen aller Konten direkt in Claude Code.
- Ein Skill bringt Claude den Umgang mit ccam bei: welches Konto Spielraum hat, wie [`ccam agent`](/features/agent) Arbeit von einem anderen Konto erledigen lässt und wann die Einstellungen von ccam besser unangetastet bleiben.

Ohne das Plugin funktioniert alles andere auch, aber in einer interaktiven Sitzung erfährt ccam von einem Limit nur über die Nutzungszahlen. `--fallback` und `ccam agent` lesen das Limit weiterhin aus der Ausgabe von Claude Code.

## Wann ccam weiterläuft

Standardmäßig läuft von ccam nichts, während du arbeitest: Es ersetzt sich durch Claude Code. Weiter läuft es nur in diesen Fällen:

- mit `relay = true` oder `auto_switch = true` (Linux und macOS) neben jeder interaktiven Sitzung, damit es das Gespräch nach `/ccam:switch` oder an einem Limit mit einem anderen Konto fortsetzen kann ([Relay](/features/next#relay));
- mit `--fallback`, das `claude -p` als Kindprozess ausführt, um den Befehl bei Bedarf mit einem anderen Konto zu wiederholen ([Am Limit erneut ausführen](/features/next#run-again-at-the-limit));
- bei `ccam agent`, das `claude -p` mit einem anderen Konto ausführt und die Antwort von Claude ausgibt;
- unter Windows, das kein `exec` kennt, solange es auf das Ende von Claude Code wartet.

## Was ccam nie tut

- Es läuft nie im Hintergrund und beobachtet nie deine Nutzung. `auto_switch` greift erst ein, nachdem Claude Code eine Sitzung an ihrem Limit angehalten hat.
- Es kopiert, teilt oder übergibt nie eine Anmeldung und kopiert nie die Anmeldungen bei MCP-Servern. Ein abgelaufenes Zugriffstoken erneuert es nur im Dashboard und mit `ccam usage --refresh`, und auch dann nur für Konten, die gerade nicht laufen. Eine Anmeldung im macOS-Schlüsselbund erneuert Claude Code, das ccam dafür kurz startet.
- Es verschiebt keine Dateien eines Kontos, solange Claude Code mit diesem Konto läuft: Gruppenänderungen, Umbenennen und Entfernen lehnt es ab, bis du die Sitzung beendest.
- Es hat keine Telemetrie. Von sich aus stellt es nur zwei Arten von Anfragen: Nutzungsabfragen mit der eigenen Anmeldung jedes Kontos und die Prüfung im Dashboard, ob es auf GitHub ein neueres ccam-Release gibt.

## Dateien von ccam

- `~/.config/ccam/config.toml`: Konten, Gruppen, Ordnerregeln und Einstellungen.
- `~/.local/share/ccam/profiles/<name>/`: der Claude Code-Ordner jedes Kontos.
- `~/.local/share/ccam/groups/<group>/`: was jede Gruppe teilt.
- `~/.local/state/ccam/`: Nutzungs-Caches und Limit-Einträge, Startzeiten, Sitzungsmarkierungen, Notizen für `ccam next --continue` und weitere Zustandsdaten.
- `~/.local/state/ccam/claude-home.json`: was ccam zuletzt von `~/.claude` und `~/.claude.json` gesehen hat, damit das Dashboard nur anbietet, was sich seitdem geändert hat.
- `~/.local/bin/<shortcut>`: Kurzbefehle, also Links auf ccam.

Mit `XDG_CONFIG_HOME`, `XDG_DATA_HOME` und `XDG_STATE_HOME` verlegst du diese Ordner. Die [Befehlsreferenz](/docs/commands#files) führt jede Datei auf.

## Siehe auch

- [Wie ccam ein Konto wählt](/docs/account-selection)
- [Konten wechseln](/features/launch)
- [Zwischen Konten teilen](/features/share)
- [CLAUDE_CONFIG_DIR erklärt](/guides/claude-config-dir)
