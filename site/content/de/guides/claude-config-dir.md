---
title: "CLAUDE_CONFIG_DIR erklärt"
description: "Was CLAUDE_CONFIG_DIR in Claude Code bewirkt, was im Ordner liegt, wo macOS die Anmeldung speichert und welche Dateien sich Konten teilen können."
updated: 2026-11-29
order: 4
translation: machine
sourceHash: "e6982b4bbd14"
---

`CLAUDE_CONFIG_DIR` sagt Claude Code, welchen Ordner es statt `~/.claude` verwenden soll. Dort liegt alles, was zu einem Konto gehört: die Anmeldung, die Einstellungen, MCP-Server, Plugins und der Gesprächsverlauf. Zeigt die Variable auf verschiedene Ordner, hast du getrennte Konten.

```sh
CLAUDE_CONFIG_DIR=~/.claude-work claude
```

## Wird CLAUDE_CONFIG_DIR offiziell unterstützt?

Ja. Claude Code führt die Variable unter seinen [Umgebungsvariablen](https://code.claude.com/docs/en/env-vars) als Weg auf, den Konfigurationsordner zu ändern, „nützlich, um mehrere Konten nebeneinander zu betreiben“, und die [Anleitung zur Authentifizierung](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts) verwendet sie für die Anmeldung mit mehreren Konten. Du kannst sie in deiner Shell oder in den Benutzereinstellungen setzen, aber nicht in den Einstellungen eines Projekts.

## Was liegt in dem Ordner?

Geprüft mit Claude Code 2.1.309:

| Pfad | Inhalt | Teilbar |
| --- | --- | --- |
| `.credentials.json` | Anmeldetokens (Linux, Windows), OAuth-Tokens für MCP | Nein |
| `.claude.json` | Kontodaten, Benutzer-MCP-Server, Zustand pro Projekt | Nein (MCP-Server separat) |
| `settings.json` | Berechtigungen, Hooks, Modell, Statuszeile, Plugins | Ja |
| `CLAUDE.md` | Globale Anweisungen | Ja |
| `agents/`, `commands/`, `skills/`, `plugins/` | Erweiterungen | Ja |
| `projects/` | Gespräche als `.jsonl`-Dateien, Gedächtnis pro Projekt | Ja |
| `history.jsonl` | Prompt-Verlauf | Ja |
| `sessions/`, `shell-snapshots/`, `cache/` und weitere | Laufzeitzustand | Nein |

## Typische Stolperfallen

**Ohne `CLAUDE_CONFIG_DIR` liegt `.claude.json` nicht in `~/.claude`.** Claude Code legt die Datei dann unter `~/.claude.json` ab, neben dem Ordner. Setzt du später `CLAUDE_CONFIG_DIR=~/.claude`, sucht Claude Code stattdessen nach `~/.claude/.claude.json` und findet dein Konto nicht. `ccam import` löst das, indem es die beiden Dateien verlinkt. Hat `~/.claude` aus einem früheren Start mit `CLAUDE_CONFIG_DIR=~/.claude` schon eine eigene `.claude.json`, lässt ccam beide Dateien, wie sie sind, und weist darauf hin, denn nur du weißt, welche die richtige ist.

**Unter macOS liegt die Anmeldung im Schlüsselbund, nicht im Ordner.** Claude Code speichert sie unter dem Namen `Claude Code-credentials`. Ist `CLAUDE_CONFIG_DIR` gesetzt, endet der Name zusätzlich auf `-` und die ersten 8 Hexadezimalziffern des SHA-256-Hashes des Ordnerpfads. Im Feld „Account“ des Schlüsselbundeintrags steht `$USER`. Getrennte Ordner bekommen deshalb getrennte Schlüsselbundeinträge, und ein Ordner, der verschoben oder umbenannt wird, verliert seine Anmeldung. Darum behält `ccam rename` unter macOS den Ordnernamen bei. Verweigert der Schlüsselbund das Schreiben, weicht Claude Code auf `.credentials.json` im Ordner aus, wie [seine Dokumentation](https://code.claude.com/docs/en/authentication#credential-management) beschreibt.

**Nicht jede Anmeldung liegt im Ordner.** Claude Code speichert eine Anmeldung bei der Claude Console ohne API-Schlüssel außerhalb des Ordners. Zwei solche Anmeldungen lassen sich mit getrennten Ordnern also nicht auseinanderhalten. Anmeldungen über claude.ai und API-Schlüssel speichert es dagegen pro Ordner.

## Wo liegt der Ordner unter Windows?

Standardmäßig unter `%USERPROFILE%\.claude`. Die Anmeldung steht in `.credentials.json` in diesem Ordner oder, wenn Claude Code so eingestellt ist, in der Windows-Anmeldeinformationsverwaltung, unter einem Namen, der wie unter macOS aus dem Ordnerpfad abgeleitet wird. Setze `CLAUDE_CONFIG_DIR` für jedes weitere Konto auf einen anderen Ordner, genau wie unter Linux und macOS.

## Können Ordner Dateien teilen?

Mit symbolischen Links klappt das: Claude Code liest und schreibt über eine verlinkte `settings.json` oder einen verlinkten Ordner `projects/` und lässt den Link bestehen. MCP-Server sind die Ausnahme, weil sie zusammen mit der Anmeldung in `.claude.json` stehen. Übergib sie stattdessen mit `--mcp-config`.

Genau auf diesen Regeln baut ccam auf. Wie es Ordner verlinkt, steht unter [Zwischen Konten teilen](/features/share). Das Gesamtbild zeigt [die Anleitung zu mehreren Konten](/guides/multiple-claude-code-accounts).
