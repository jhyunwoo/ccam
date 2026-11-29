---
title: "ccam stellt sich vor"
description: "Warum es ccam gibt, was es für alle mit mehreren Claude Code-Konten tut und wie es dir dabei nicht in die Quere kommt."
updated: 2026-11-29
order: 1
translation: machine
sourceHash: "1c216080e7ca"
---

ccam ist ein kleines Kommandozeilentool für alle, die auf demselben Computer mehr als ein Claude Code-Konto nutzen: etwa ein privates und ein berufliches Konto oder mehrere Konten für ein langes Projekt.

## Das Problem

Claude Code kann über [`CLAUDE_CONFIG_DIR`](/guides/claude-config-dir) mit mehreren Konten arbeiten: ein Ordner pro Konto. In der Praxis ist aber jeder Ordner eine Insel. Einstellungen, `CLAUDE.md`, MCP-Server, Agenten und Skills richtest du in jedem Ordner neu ein und hältst sie von Hand auf demselben Stand. Ein Gespräch bleibt in dem Ordner, in dem es begonnen hat. Und dass ein Konto sein Nutzungslimit erreicht hat, merkst du erst, wenn du es benutzen willst.

## Was ccam macht

- `ccam add` legt den Ordner an, startet die Anmeldung und gibt dem Konto auf Wunsch einen Kurzbefehl mit einem Namen deiner Wahl, etwa `ccwork`.
- `ccam work` und `ccwork` starten Claude Code mit diesem Konto und reichen jedes Argument unverändert weiter.
- MCP-Server, Einstellungen, `CLAUDE.md` und Erweiterungen teilt ccam über Links, Element für Element und Konto für Konto. Anmeldungen teilt es nie.
- `ccam usage` zeigt die 5-Stunden- und die Wochennutzung aller Konten, und mit `ccam next --continue` machst du im nächsten Konto mit dem Gespräch weiter.

## Steht dir nicht im Weg

Ein Tool, das du vor jeder Sitzung startest, sollte dich nichts kosten, was du merkst. ccam liest eine Konfigurationsdatei, prüft die geteilten Links mit jeweils ein oder zwei Systemaufrufen und ersetzt sich dann durch `claude`. Das kostet etwa 4 Millisekunden, und standardmäßig läuft ccam nicht, während du arbeitest.

Mit deinen Dateien geht ccam ebenso vorsichtig um. Bevor es etwas am Teilen ändert, zeigt es einen Plan, und die Originale bewahrt es in einem Sicherungsordner auf. `ccam doctor` prüft Links, Berechtigungen und Anmeldungen und repariert, was sich gefahrlos reparieren lässt.

## Ausprobieren

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add
```

Wie du zwei Konten hinzufügst, zeigt dir die [Ersteinrichtung](/docs/quick-start) Schritt für Schritt. Die Anleitung [Mehrere Claude Code-Konten auf einem Rechner nutzen](/guides/multiple-claude-code-accounts) erklärt den Ansatz mit und ohne ccam.

ccam ist Open Source und inoffiziell: Es steht in keiner Verbindung zu Anthropic und wird von Anthropic weder unterstützt noch empfohlen. Ob du mehr als ein Konto nutzen darfst, hängt von den Bedingungen ab, die für das jeweilige Konto gelten. Feedback und Übersetzungen sind auf [GitHub](https://github.com/jhyunwoo/ccam) willkommen.
