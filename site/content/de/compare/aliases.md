---
title: "ccam im Vergleich mit Shell-Aliasen"
description: "Shell-Aliase mit CLAUDE_CONFIG_DIR und ccam im Vergleich, Funktion für Funktion: zwei Wege, mehrere Claude Code-Konten zu betreiben."
updated: 2026-10-26
order: 1
translation: machine
sourceHash: "c30d84bceba0"
---

Ein Shell-Alias pro Konto ist der einfachste Weg, mehrere Claude Code-Konten zu betreiben. ccam macht im Kern dasselbe und bringt dazu das Teilen, den Kontowechsel und den Überblick über die Nutzung mit.

## Die Einrichtung mit Aliasen

Füge für jedes weitere Konto eine Zeile in `~/.bashrc` oder `~/.zshrc` ein, öffne ein neues Terminal und führe den Alias einmal aus, um dich anzumelden:

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

`claude` bleibt dein erstes Konto, und `claude-work` startet das zweite. Diese Methode beschreibt [die Dokumentation von Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts).

## Die Einrichtung mit ccam

Installiere ccam und füge das Konto hinzu, hier gleich mit einem eigenen Kurzbefehl:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add work --shortcut ccwork
```

`ccam work` und `ccwork` starten das Konto, und beide funktionieren auch in Skripten.

## Gegenüberstellung

| | Shell-Alias | ccam |
| --- | --- | --- |
| Getrennte Anmeldungen | Ja | Ja |
| Einrichtung pro Konto | `~/.bashrc` bearbeiten, anmelden | `ccam add` |
| Funktioniert in Skripten und anderen Programmen | Nein, Aliase gibt es nur in der Shell | Ja, `ccam work` und Kurzbefehle wie `ccwork` sind echte Befehle |
| Geteilte Einstellungen, `CLAUDE.md`, Erweiterungen | Von Hand kopieren oder verlinken | Ja, pro Element wählbar, mit Sicherungen |
| Geteilte MCP-Server | Von Hand, für jedes Konto | Einmal `ccam mcp add` |
| Gespräch in einem anderen Konto fortsetzen | Nein | `ccam next --continue` |
| Nutzung aller Konten | Nein | `ccam usage` |
| Konto mit dem meisten Spielraum wählen | Nein | `ccam next --auto` |
| Einen `-p`-Job am Limit mit einem anderen Konto wiederholen | Nein | `ccam --fallback` |
| Ein eigenes Konto pro Projektordner | Nein | `ccam folder` |
| Kontoname in der Statuszeile | Nein | `ccam statusline install` |
| Kaputte Links reparieren | Von Hand | `ccam doctor --fix` |
| Zusätzliche Software | Keine | Eine statische Binärdatei |

Nimm Aliase, wenn du zwei Konten hast und zwischen ihnen nichts teilen willst. Nimm ccam, wenn sich die Konten wie eine gemeinsame Einrichtung anfühlen sollen. Du kannst auch mit Aliasen anfangen und später zu ccam wechseln: `ccam import` registriert vorhandene `~/.claude-*`-Ordner dort, wo sie liegen.

[Mehrere Konten auf einem Rechner nutzen](/guides/multiple-claude-code-accounts) erklärt beide Wege Schritt für Schritt, und [ccam und andere Tools zum Kontowechsel](/compare/account-switchers) vergleicht ccam mit Tools, die eine einzige Anmeldung austauschen.
