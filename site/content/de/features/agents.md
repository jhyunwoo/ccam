---
title: "Hintergrundsitzungen aller Konten"
description: "ccam agents listet die Hintergrundsitzungen und offenen Claude Code-Sitzungen aller deiner Konten in einer Tabelle. ccam attach öffnet eine davon über ihre ID."
updated: 2026-11-29
order: 14
translation: machine
sourceHash: "39ba698776aa"
---

Claude Code verwaltet Hintergrundsitzungen (`claude --bg`, Agent-Ansicht) pro Konto: `claude agents` zeigt nur die Sitzungen des Kontos, mit dem es läuft. `ccam agents` fragt alle Konten gleichzeitig ab und listet die Sitzungen gemeinsam auf, und `ccam attach <id|name>` öffnet eine Hintergrundsitzung mit genau dem Konto, das sie gestartet hat.

## Verwendung

### Eine Hintergrundsitzung starten

```sh
ccam work --bg "fix the flaky test"
```

`--bg` ist eine Option von Claude Code selbst. ccam reicht sie wie jedes Argument nach dem Kontonamen weiter, sodass die Sitzung mit dem Konto `work` im Hintergrund läuft.

### Die Sitzungen aller Konten auflisten

```sh
ccam agents
ccam agents --all
ccam agents --json
```

`ccam agents` fragt alle Konten gleichzeitig ab und listet ihre Sitzungen in einer Tabelle auf, die neuesten zuerst:

```console
$ ccam agents
Account   ID        Name   State           Folder      Started
work      -         -      open (busy)     ~/code/web  just now
personal  49ec0028  probe  blocked, idle   ~/code/app  12m ago
Open a background session with `ccam attach <id>`.
```

`State` zeigt den Zustand der Hintergrundsitzung (`working`, `blocked`, `done`, `failed`, `stopped`) und was ihr Prozess gerade tut (`busy`, `waiting`, `idle`). Eine offene interaktive Sitzung zeigt `open`.

`--all` listet auch Hintergrundsitzungen auf, die fertig, fehlgeschlagen oder angehalten sind. `--json` gibt die Sitzungen für Skripte als JSON aus, jede mit dem `account`, zu dem sie gehört.

### Eine Sitzung öffnen

```sh
ccam attach 49ec0028
ccam attach 49ec
ccam attach probe
```

`ccam attach <id|name>` öffnet eine Hintergrundsitzung mit dem Konto, das sie gestartet hat. Ein eindeutiges Präfix der ID genügt, wie in der zweiten Zeile. Ein Wort, das kein ID-Präfix ist, gleicht ccam mit den Namen der Sitzungen ab, ohne auf Groß- und Kleinschreibung zu achten, wie in der dritten Zeile.

Alles nach der ID geht unverändert an `claude attach`, Optionen eingeschlossen: `ccam attach 49ec --dry-run` reicht `--dry-run` an Claude Code weiter. Willst du stattdessen den Befehl sehen, setze `--dry-run` vor die ID (`ccam --dry-run attach 49ec` oder `ccam attach --dry-run 49ec`).

## So funktioniert es

1. Für jedes Konto führt ccam `claude agents --json` aus (mit `--all`, wenn du es angibst), mit dem `CLAUDE_CONFIG_DIR` des Kontos, parallel und jeweils mit einem Timeout von 15 Sekunden. Dabei liest Claude Code nur die Sitzungsliste des Kontos und startet seinen Hintergrunddienst nicht.
2. Jeder Eintrag bekommt den Namen des Kontos, und ccam sortiert die Liste nach Startzeit, die neueste zuerst. Ein Konto, das nicht antwortet, nennt ccam auf der Standardfehlerausgabe und lässt es aus. ccam beendet sich dann mit Code 1, damit ein Skript einen Fehler nicht für eine leere Liste hält.
3. `ccam attach` sucht im Ordner jedes Kontos nach `jobs/<id>`, wo Claude Code eine Hintergrundsitzung ablegt, und führt `claude attach <id>` mit diesem Konto aus, so wie `ccam <name>` Claude Code startet. Ein Wort, das kein ID-Präfix ist, gleicht ccam mit den Sitzungsnamen ab, ohne auf Groß- und Kleinschreibung zu achten. Ein Wort, das wie eine ID aussieht, hält ccam nie für einen Namen.

## Sicherheit und Sonderfälle

- Die IDs von Hintergrundsitzungen gehören zu einem Konto: Ein `claude attach` mit einem anderen Konto findet sie nicht. Genau dieses Problem löst `ccam attach`.
- Haben Sitzungen in zwei Konten dasselbe ID-Präfix oder dasselbe Wort im Namen, listet `ccam attach` sie auf und bittet um eine längere ID oder einen längeren Namen.
- ccam übergibt seine geteilten MCP-Server mit `--mcp-config=<file>` als ein einziges Argument an Claude Code, und diese Form akzeptieren `claude agents` und `claude attach`. Hintergrundsitzungen verwenden diese Datei weiter, wenn sie neu starten.
- Der Hintergrunddienst eines API-Schlüssel-Kontos nimmt seinen Schlüssel aus der Shell, die ihn gestartet hat. Starte die erste Hintergrundsitzung eines solchen Kontos deshalb über ccam (`ccam gw --bg …`), damit der Dienst den Schlüssel hat.

## Siehe auch

- [Konten wechseln](/features/launch)
- [Ein Konto für Skripte wählen](/features/pick)
- [Das Dashboard](/features/dashboard)
