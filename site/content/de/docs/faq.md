---
title: "Häufig gestellte Fragen"
metaTitle: "ccam-FAQ: mehrere Claude Code-Konten"
description: "Antworten zu ccam, Claude Code-Konten, Nutzungslimits, Teilen, Datenschutz und unterstützten Systemen."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "8a178916aab6"
---

## Ist ccam ein offizielles Tool von Anthropic?

Nein. ccam ist ein inoffizielles Open-Source-Projekt, steht in keiner Verbindung zu Anthropic und wird von Anthropic weder unterstützt noch empfohlen. Es nutzt die Einstellung `CLAUDE_CONFIG_DIR`, mit der laut [Dokumentation von Claude Code](https://code.claude.com/docs/en/env-vars) mehrere Konten nebeneinander laufen können.

## Darf ich mehrere Claude Code-Konten nutzen?

Das hängt von den Bedingungen des jeweiligen Kontos ab und bei beruflichen Konten von den Richtlinien deiner Organisation: Für Pro und Max gelten die [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) von Anthropic, für Team und Enterprise die [Commercial Terms](https://www.anthropic.com/legal/commercial-terms) und für alle die [Usage Policy](https://www.anthropic.com/legal/aup). Prüfe sie, bevor du mehrere Konten nutzt. ccam erhöht die Limits eines Kontos nicht, legt sie nicht zusammen und verbirgt sie nicht. Jedes Konto hält weiterhin an seinen eigenen Limits an. ccam verschiebt deine Arbeit auf ein anderes deiner Konten, wenn du darum bittest, oder von selbst an einem Limit, wenn du [`auto_switch`](/features/auto-switch) einschaltest (Linux und macOS). Prüfe vorher, ob das für deine Konten erlaubt ist. Die Entscheidung liegt bei dir.

**Team- und Enterprise-Plätze.** Die automatische Kontoauswahl (`ccam next`, `--fallback`, `ccam pick`, [`ccam agent`](/features/agent), `n` im Dashboard und [`auto_switch`](/features/auto-switch), wenn du es einschaltest) wechselt auch zwischen Plätzen derselben Claude Team- oder Enterprise-Organisation. Im Hilfe-Center von Anthropic heißt es: „Each seat on a Team plan is assigned to one named individual, and only that person may use it“ (jeder Platz in einem Team-Tarif ist einer namentlich benannten Person zugewiesen, und nur diese Person darf ihn nutzen) und „Users can't route their work through another user's account to use that user's remaining usage“ (niemand darf seine Arbeit über das Konto einer anderen Person laufen lassen, um deren verbleibende Nutzung zu verbrauchen) ([Team-Tarife](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); ebenso für [Enterprise-Tarife](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)). Die automatische Auswahl zwischen Plätzen kann daher gegen die Bedingungen von Anthropic verstoßen. Ob du sie dort nutzt, entscheidest du: Kläre das mit deiner Organisation und mit Anthropic, bevor du dich darauf verlässt. Für private Tarife (Pro, Max) gilt der Absatz darüber.

## Umgeht ccam Nutzungslimits?

Nicht über das eigene Limit eines Kontos hinaus: Jedes Konto behält seine Limits und hält an ihnen an, und ccam erhöht sie nicht, legt sie nicht zusammen und verbirgt sie nicht. ccam zeigt sie an und lässt dich mit einem anderen deiner Konten weitermachen, wenn eines erschöpft ist. Mit eingeschaltetem `auto_switch` tut es das von selbst (siehe die nächste Frage). Zwischen Plätzen einer Team- oder Enterprise-Organisation verbraucht das Weitermachen auf einem anderen Platz dessen verbleibende Nutzung, und genau das schließt das Hilfe-Center von Anthropic für den Platz einer anderen Person aus (siehe Team- und Enterprise-Plätze oben).

## Kann ccam das Konto von selbst wechseln, wenn eine Sitzung ihr Limit erreicht?

Nur wenn du es einschaltest. Mit `auto_switch = true` ganz oben in `~/.config/ccam/config.toml` (Linux und macOS; standardmäßig aus und experimentell) gilt: Hält Claude Code eine interaktive Sitzung, die ccam gestartet hat, an einem 5-Stunden-, Wochen-, Opus-, Sonnet- oder Fable-Limit an, beendet ccam die Sitzung und setzt das Gespräch mit einem anderen deiner Konten fort, das noch Spielraum hat: einem anderen Platz derselben Team- oder Enterprise-Organisation oder einem anderen privaten Tarif (Pro, Max). ccam wechselt nie vor dem Limit, überwacht deine Nutzung nie im Hintergrund und verschiebt Arbeit nie aus einer Team- oder Enterprise-Organisation heraus oder in eine hinein.

Bei Plätzen verschiebt ccam deine Arbeit von einem Platz auf einen anderen, was gegen die Bedingungen von Anthropic verstoßen kann (siehe Team- und Enterprise-Plätze oben). Für private Tarife regeln die Bedingungen von Anthropic die Frage nicht eindeutig: Die Consumer Terms verbieten den Zugriff auf die Dienste „through automated or non-human means“ (über automatisierte oder nicht menschliche Mittel), sofern Anthropic ihn nicht ausdrücklich erlaubt. Ein Wechsel sendet aber eine Nachricht in deinem Namen. Ob du die Funktion einschaltest, entscheidest du.

Unter [`auto_switch`](/features/auto-switch) stehen alle Bedingungen und was ein Wechsel kostet.

## Wie nutze ich zwei Claude Code-Konten auf einem Rechner?

Gib jedem Konto mit `CLAUDE_CONFIG_DIR` einen eigenen Konfigurationsordner. ccam erledigt das für dich: Führe `ccam add` für jedes Konto aus und starte die Konten dann mit `ccam personal` und `ccam work` oder mit Kurzbefehlen, die du selbst benennst, etwa `ccwork`. Die [Ersteinrichtung](/docs/quick-start) führt dich Schritt für Schritt hindurch, und die [Anleitung](/guides/multiple-claude-code-accounts) zeigt auch, wie es von Hand geht.

## Wie setze ich ein Gespräch mit einem anderen Konto fort?

Führe im Ordner `ccam next --continue` aus: Das nimmt das letzte Gespräch des Ordners ins nächste Konto mit (`--auto` für das Konto mit dem meisten Spielraum). In Claude Code macht `/ccam:switch` aus dem [ccam-Plugin](/docs/install#claude-code-plugin) dasselbe für die Sitzung, in der du gerade bist. Teilen die beiden Konten den Gesprächsverlauf (`ccam group set default --add history` oder eine eigene Gruppe: `ccam group add pair --items history --members work,side`), öffnet das neue Konto genau dieses Gespräch. Andernfalls kopiert Claude Code es in den Verlauf des neuen Kontos. Mit `--brief` beginnt das neue Konto mit einer kurzen Zusammenfassung statt mit dem ganzen Gespräch. Alle Optionen findest du unter [Am Limit weitermachen](/features/next).

## Sieht oder sendet ccam meine Anmeldung?

ccam teilt oder kopiert deine Claude-Anmeldung nie zwischen Konten und kopiert nie die Anmeldungen bei MCP-Servern. Das Zugriffstoken eines Kontos liest ccam nur, um beim Nutzungs-Endpunkt von Anthropic die Nutzung dieses Kontos abzufragen: für `ccam usage`, das Dashboard, `ccam doctor` und die automatische Auswahl (`ccam next --auto`, `ccam pick`, `ccam agent`, `--fallback` und `auto_switch`, wenn eine Sitzung ihr Limit erreicht). Ein abgelaufenes Token erneuert es nur im Dashboard und mit `ccam usage --refresh`, und eine Anmeldung im Schlüsselbund von macOS lässt es von Claude Code erneuern. Mit `usage_source = "claude"` sendet es nirgendwohin ein Token und liest die gespeicherte Anmeldung (die Datei oder den Eintrag im Schlüsselbund von macOS) nur, um festzustellen, ob sie noch gültig ist. `ccam ext` und `ccam doctor` lesen die Namen der MCP-Anmeldungen eines Kontos, nie deren Tokens. ccam hat keine Telemetrie. Abgesehen von diesen Abfragen stellt es von sich aus nur eine einzige Anfrage: Das Dashboard fragt bei GitHub nach einem neueren ccam-Release, und diese Anfrage enthält nichts über dich oder deine Konten.

## Wie melde ich mich auf einem entfernten Server an?

Führe `ccam add` oder `ccam login <name>` wie gewohnt in der SSH-Sitzung aus. Claude Code wartet auf dem Server auf die Anmeldung, deshalb landet der Browser auf deinem Computer auf einer Seite `http://localhost:<port>/callback?code=…`, die nicht lädt. Kopiere diese Adresse aus dem Browser und füge sie im Terminal ein: ccam gibt sie an Claude Code auf dem Server weiter, und Claude Code schließt die Anmeldung ab. Die Adresse enthält einen Einmalcode, gib sie also nicht weiter.

## Wo werden meine Konten gespeichert?

In `~/.local/share/ccam/profiles/<name>/`, ein Ordner pro Konto. Unter macOS speichert Claude Code die Anmeldung selbst im Schlüsselbund, unter einem Namen, der von diesem Ordner abgeleitet ist. Deshalb behält `ccam rename` dort den alten Ordnernamen bei.

## Was passiert mit meinem vorhandenen ~/.claude?

Nichts, solange du nicht `ccam import` oder `ccam migrate` ausführst. Der Import registriert den Ordner dort, wo er liegt, sodass einfaches `claude` und `ccam <name>` weiter dasselbe Konto und dieselben Einstellungen verwenden. `ccam migrate` kopiert seine Einstellungen, `CLAUDE.md`, Erweiterungen und MCP-Server in die geteilte Gruppe `default` und liest den Ordner dabei nur.

## Welche Systeme unterstützt ccam?

Linux (Ubuntu, Debian, Fedora, Arch, Alpine und andere), macOS sowie Windows 10 und 11, nativ oder in WSL. Unter Windows brauchst du zum Teilen von Dateien wie `settings.json` den Entwicklermodus. Geteilte Ordner funktionieren auch ohne ihn. Dann legt das erste `ccam add` die Gruppe `default` aber nur mit MCP-Servern und Erweiterungen an ([Teilen unter Windows](/features/share#on-windows)).

## Warum erscheint ein MCP-Server nur in einem Konto?

Server, die du in einer Sitzung mit `claude mcp add` hinzufügst, speichert Claude Code nur für dieses Konto, und ohne `-s user` sogar nur für den aktuellen Ordner. ccam weist dich beim nächsten Start des Kontos darauf hin, und `ccam mcp list` und `ccam ext` zeigen solche Server an. Mit `ccam mcp import <account> <server>` verschiebst du den Server in die geteilte Gruppe.

## Macht ccam Claude Code langsamer?

Ein Start von Claude Code über ccam dauert etwa 4 Millisekunden länger, gemessen mit `scripts/perf-check.sh` auf einem Laptop. ccam liest eine kleine Datei, prüft die geteilten Links und ersetzt sich dann durch `claude`. Standardmäßig läuft es also nicht, während du arbeitest. Windows kann einen Prozess nicht ersetzen, deshalb startet ccam dort Claude Code, wartet darauf und tut sonst nichts. Mit eingeschaltetem `relay` oder `auto_switch` läuft ccam auf dieselbe Weise neben jeder interaktiven Sitzung weiter, damit es das Gespräch in einem anderen Konto fortsetzen kann.

## Wie aktualisiere ich ccam?

Führe `ccam update` aus. Der Befehl lädt das neueste Release herunter, prüft seine Prüfsumme und ersetzt die Datei `ccam`. `ccam update --check` sagt dir nur, ob es ein neueres Release gibt. Auch das Dashboard zeigt an, wenn es ein neueres Release gibt, und `U` installiert es nach einer Rückfrage. Von sich aus aktualisiert sich ccam nie. Hast du das `.deb`-Paket installiert, installiere stattdessen das neue `.deb` mit apt. Siehe [Aktualisieren](/docs/install#update).

## Wie deinstalliere ich ccam?

Führe `ccam uninstall` aus. Der Befehl listet auf, was entfernt wird, und fragt zuerst nach. Dann entfernt er jedes Konto (nachdem er es abgemeldet hat), die Kurzbefehle, `~/.config/ccam`, `~/.local/share/ccam`, `~/.local/state/ccam` und den Befehl `ccam`. Ein importiertes `~/.claude` bleibt erhalten, mit einer Kopie dessen, was es in seinen Gruppen geteilt hat. Siehe [Installation](/docs/install#uninstall).
