---
title: "Mehrere Claude Code-Konten in VS Code"
description: "Gib jedem Ordner in der Claude Code-Erweiterung für VS Code ein eigenes Claude-Konto, mit einem VS Code-Profil pro ccam-Konto. Was dort geht und was nicht."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "8e72ac43ccec"
---

Die Claude Code-Erweiterung für VS Code nutzt `~/.claude`, egal welche Konten ccam hat. Mit einem VS Code-Profil pro Konto öffnet sich jeder Ordner mit seinem eigenen Konto:

- Zwei Fenster können gleichzeitig mit zwei Konten laufen.
- VS Code merkt sich das Profil eines Ordners, auch nach einem Neustart.
- Die Erweiterung nutzt die Anmeldung, die ccam schon hat. Du meldest dich nicht noch einmal an.

Im integrierten Terminal von VS Code brauchst du nichts davon: `ccam work` funktioniert dort wie in jedem Terminal.

## Einrichten

Das machst du einmal pro Konto. Das Beispiel verwendet das Konto `work` und den Ordner `~/code/company`.

**1. Finde den Ordner des Kontos.** `ccam list --json` gibt ihn als `dir` aus:

```console
$ ccam list --json | grep '"dir"'
    "dir": "/home/me/.local/share/ccam/profiles/work",
```

**2. Lege ein VS Code-Profil an.** Öffne die Befehlspalette, führe **Profiles: New Profile…** aus, nenne das Profil `work` und kopiere es aus dem Standardprofil, damit deine Erweiterungen und Einstellungen mitkommen.

**3. Verweise im Profil auf das Konto.** Führe in einem Fenster mit dem neuen Profil **Preferences: Open User Settings (JSON)** aus und füge Folgendes hinzu, mit dem Pfad aus Schritt 1:

```json
{
  "claudeCode.environmentVariables": [
    { "name": "CLAUDE_CONFIG_DIR", "value": "/home/me/.local/share/ccam/profiles/work" }
  ]
}
```

Gib den vollständigen Pfad an: Die Erweiterung ignoriert `~` und relative Pfade. Unter Windows verdoppelst du jeden Backslash: `"C:\\Users\\me\\.local\\share\\ccam\\profiles\\work"`.

**4. Öffne den Ordner mit dem Profil.**

```sh
code --profile work ~/code/company
```

`--profile` brauchst du nur beim ersten Mal. Danach öffnet VS Code diesen Ordner immer mit dem Profil `work`, egal wie du ihn öffnest.

**5. Prüfe das Konto.** Tippe im Claude Code-Bereich `/` ein und wähle **Status**. Dort steht, mit welchem Konto du angemeldet bist.

## Was dort funktioniert

| | In VS Code |
| --- | --- |
| Anmeldung | Die des Kontos, dieselbe wie bei `ccam work` |
| Geteilte Einstellungen, `CLAUDE.md`, Skills, Plugins und Gesprächsverlauf | Ja, sie sind in den Kontoordner verlinkt ([Teilen](/features/share)) |
| Geteilte MCP-Server | Erst, wenn ccam sie in die `.claude.json` des Kontos kopiert hat, siehe unten |
| Ein Gespräch in ein anderes Konto verschieben | Nein. Seit Version 2.1.347 [weigert](https://github.com/anthropics/claude-code/issues/117760) sich die Erweiterung, ein Gespräch unter einer anderen Anmeldung fortzusetzen. Sie bietet eine Kopie an |
| `auto_switch`, `relay`, `ccam folder` | Nein, sie wirken nur, wenn ccam Claude Code startet |
| [API-Schlüssel-Konten](/features/api) | Nein, ccam übergibt ihre Einstellungen beim Start von Claude Code |

**MCP-Server.** Normalerweise übergibt ccam geteilte Server, wenn es Claude Code startet, aber hier startet VS Code es. Setze `mcp_strategy = "sync"` ganz oben in `~/.config/ccam/config.toml` und schließ die VS Code-Fenster und Sitzungen dieses Kontos, denn ccam schreibt nicht in ein Konto, das gerade benutzt wird. Führe dann einmal `ccam work` aus: ccam kopiert die geteilten Server in die `.claude.json` des Kontos. Mach das auch jedes Mal, wenn du die geteilten Server geändert hast.

## Was du vermeiden solltest

- **Switch account in der Erweiterung.** Damit meldest du den Ordner selbst bei einem anderen Konto an, sodass auch `ccam work` dieses Konto nutzt. Öffne stattdessen einen Ordner mit einem anderen Profil.
- **`CLAUDE_CONFIG_DIR=… code <folder>`.** Es sieht aus, als würde es funktionieren. Aber jeder Ordner, den du später im selben VS Code öffnest, bekommt dieses Konto ebenfalls, und nach einem Neustart ist das Konto weg.
- **`claudeCode.claudeProcessWrapper`.** Mit einem Wrapper starten Sitzungen im Standard-Berechtigungsmodus, und die Erweiterung kann keine Sitzungen mehr löschen und das Terminal nicht mehr lesen.
- **Die `.vscode/settings.json` des Projekts.** Dort ignoriert VS Code `claudeCode.environmentVariables`.

Geprüft mit VS Code 1.151 und der Claude Code-Erweiterung 2.1.358 unter macOS.
