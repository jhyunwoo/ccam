---
title: "Kurzbefehle"
description: "Mit ccam shortcut bekommt ein Konto einen eigenen Befehl wie ccwork, und ccam shims install legt die Links in ~/.local/bin neu an."
updated: 2026-11-29
order: 8
translation: machine
sourceHash: "c0028a6ba8c7"
---

Ein Kurzbefehl ist ein Befehl mit einem Namen deiner Wahl, der Claude Code mit einem bestimmten Konto startet: `ccwork --resume` macht dasselbe wie `ccam work --resume`. Er ist ein Link auf ccam in `~/.local/bin` und funktioniert deshalb in bash, zsh, Skripten und überall sonst, wo Programme aus dem `PATH` gestartet werden. Kurzbefehle sind optional. Leg einen für die Konten an, die du oft startest.

## Verwendung

### Einen Kurzbefehl anlegen

```sh
ccam shortcut work ccwork
ccam shortcut 2 ccside
ccam add side --shortcut ccside
```

`ccam shortcut work ccwork` legt den Befehl `ccwork` an, der Claude Code mit dem Konto `work` startet. `ccam shortcut 2 ccside` macht dasselbe für das Konto mit der Nummer 2. Beim Hinzufügen eines Kontos legt `--shortcut` den Kurzbefehl gleich mit an:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Ein Konto hat höchstens einen Kurzbefehl. Er steht als `shortcut` in `~/.config/ccam/config.toml`. Der Assistent von `ccam add` fragt `Create a shortcut command for <name>? [y/N]` und danach `Shortcut name [cc<name>]:`. Außerhalb des Assistenten legt `ccam add` nur mit `--shortcut` einen an. `ccam list` zeigt den Kurzbefehl jedes Kontos oder `-`.

Für den Namen gelten diese Regeln, die ccam in dieser Reihenfolge prüft:

- 1 bis 64 Zeichen aus `a-z`, `0-9`, `.`, `-` und `_`, beginnend mit einem Buchstaben oder einer Ziffer;
- nicht `ccam`, `claude` oder ein ccam-Befehl wie `run` oder `usage`;
- nicht der Kurzbefehl eines anderen Kontos;
- keine vorhandene Datei in `~/.local/bin`, es sei denn, sie ist ein Link, den ccam angelegt hat (etwa der eigene Kurzbefehl dieses Kontos);
- nicht der Name eines anderen Programms in deinem `PATH`.

Beim Laden prüft ccam `config.toml` nach denselben Regeln. Änderst du einen Kurzbefehl von Hand so, dass er nicht zum Muster passt, `claude` oder `ccam` heißt oder von zwei Konten verwendet wird, bricht jeder Befehl mit einer Meldung ab, die das Konto nennt, bis du das behebst.

Mit `--dry-run` prüft `ccam shortcut` den Namen und gibt `Would set the shortcut of work to ccwork.` aus, ohne etwas zu speichern oder zu verlinken.

### Einen Kurzbefehl anzeigen, umbenennen und entfernen

```sh
ccam shortcut work
ccam shortcut work ccw
ccam shortcut work --remove
```

`ccam shortcut work` ohne Befehlsnamen zeigt den Kurzbefehl des Kontos. Gibst du einen neuen Namen an, benennt ccam den Kurzbefehl um: Es löscht den alten Link und legt den neuen an. `--remove` löscht den Kurzbefehl samt Link. Mit `--dry-run` gibt das Entfernen `Would remove ccwork, the shortcut of work.` aus und ändert nichts.

```console
$ ccam shortcut work ccw
✓ shortcut for work: ccw (was ccwork)
$ ccam shortcut work --remove
✓ ccw removed; work has no shortcut now
$ ccam shortcut work
work: none (add one with `ccam shortcut work ccwork`)
```

Gibst du einen Befehlsnamen und `--remove` zusammen an, bricht ccam mit `give a command or --remove, not both` ab. Setzt du den Namen, den ein Konto schon hat, erscheint `work: ccwork (unchanged)`, und ccam legt den Link neu an, falls er fehlt.

### Einen Kurzbefehl verwenden

```sh
ccwork -p "summarise" --output-format json
```

Ein Kurzbefehl gibt jedes Argument an Claude Code weiter, genau wie `ccam <name>` alles nach dem Namen weitergibt. Das gilt auch für `--dry-run` und `--help`: Willst du einen Start vorab ansehen, nimm `ccam --dry-run work`.

### Die Links neu anlegen

```sh
ccam shims install
```

`ccam shims install` legt jeden fehlenden Kurzbefehl-Link an und richtet veraltete auf die ccam-Binärdatei aus, mit der du den Befehl ausführst, etwa nachdem du ccam verschoben hast. Steht einem Kurzbefehl eine Datei im Weg, hält das die anderen nicht auf. Der Befehl erwartet keine Argumente und lehnt `--dry-run` mit `` ccam: --dry-run is not supported by `ccam shims install`; nothing was changed `` ab.

## So funktioniert es

Bevor ccam einen Kurzbefehl speichert, prüft es den Namen gegen den bin-Ordner und jeden anderen Ordner im `PATH`:

<!-- motion:shortcuts-check -->

Der Name durchläuft die Prüfungen der Reihe nach. Neben jeder Prüfung steht ein Name, den sie ablehnt: `Work` passt nicht zum Muster, `run` ist ein ccam-Befehl, `ccside` gehört einem anderen Konto, `ccfile` ist eine vorhandene Datei in `~/.local/bin`, und `git` würde `/usr/bin/git` verdecken. Nur einen Namen, der alle Prüfungen besteht, speichert und verlinkt ccam.

1. ccam prüft den Namen gegen `^[a-z0-9][a-z0-9._-]{0,63}$`, dann gegen die eigenen Befehlsnamen von ccam und die Kurzbefehle der anderen Konten. Es sieht sich `~/.local/bin/<name>` an und lehnt in jedem anderen Ordner im `PATH` eine ausführbare Datei dieses Namens ab, die kein Link auf ccam ist.
2. ccam speichert `config.toml` über eine temporäre Datei, `fsync` und `rename`.
3. ccam löscht den Link des alten Kurzbefehls, aber nur, wenn er ein Link auf ccam ist.
4. ccam geht alle konfigurierten Kurzbefehle in der Reihenfolge ihrer Namen durch und legt jeden fehlenden Link an, als symbolischen Link auf den echten Pfad der ccam-Binärdatei. Eine Datei, die einem Kurzbefehl im Weg steht, hält die anderen nicht auf. Die Fehlermeldung nennt jede davon.

ccam vermerkt jeden Link, den es anlegt, und die Binärdatei, die er ausführt, in `~/.local/state/ccam/shortcuts.json`. ccam betrachtet einen Link als seinen eigenen, wenn er auf den ccam-Pfad zeigt oder wenn Link und ccam-Pfad auf dieselbe Datei führen. Ein vermerkter Link, dessen Binärdatei seitdem verschoben oder ersetzt wurde (etwa weil die ccam-Binärdatei in einen anderen Ordner verschoben oder neu installiert wurde), ist veraltet, und ccam richtet ihn auf diese ccam-Binärdatei aus. Ein vermerkter Link auf eine andere installierte Kopie von ccam bleibt, wie er ist. Jedes Entfernen und jede Prüfung vor dem Überschreiben läuft über diese Tests. So fasst ccam keine Dateien an, die es nicht selbst angelegt hat, etwa deine eigene Kopie von ccam oder einen Link, den du selbst gesetzt hast.

Wenn du einen Kurzbefehl ausführst, braucht ccam nur den Namen, den du getippt hast:

<!-- motion:shortcuts-link -->

Die Shell findet `ccwork` im `PATH`, der Kernel folgt dem Link und startet die ccam-Binärdatei, und der Name, unter dem sie gestartet wurde (`argv[0]`), ist weiterhin `ccwork`. Wird ccam unter einem anderen Namen als `ccam` gestartet, lädt es `config.toml` einmal und sucht das Konto, dessen `shortcut` so heißt. Dann durchläuft es mit der bereits geladenen Konfiguration dieselben Schritte wie [`ccam <name>`](/features/launch) und gibt deine Argumente unverändert an `claude` weiter.

Warum ein symbolischer Link und kein Shell-Alias oder Wrapper-Skript? Ein symbolischer Link funktioniert in jeder Shell und in Skripten. Er erspart den Start einer zusätzlichen Shell, der etwa 1 bis 2 ms kosten würde, und der Start liest weiterhin nur eine Datei. `scripts/perf-check.sh` misst einen Kurzbefehl mit `hyperfine` gegen dieselbe Grenze von 10 ms (p95) wie `ccam <name>`.

### Unter Windows

Ein Kurzbefehl ist `ccwork.exe` in `%USERPROFILE%\.local\bin`. ccam entfernt vor der Suche das `.exe` (ohne auf Groß- und Kleinschreibung zu achten), sodass `ccwork`, `ccwork.exe` und `CCWORK.EXE` alle `work` starten. Zuerst versucht ccam, einen symbolischen Link anzulegen, was Windows im Entwicklermodus oder Administratoren erlaubt. Ohne dieses Recht legt es einen Hardlink an: einen zweiten Namen für dieselbe Datei `ccam.exe`, der keine besonderen Rechte braucht. Einen Hardlink betrachtet ccam als seinen eigenen, wenn er dieselbe Datei ist wie `ccam.exe`.

Ein Hardlink führt immer die Datei aus, aus der er angelegt wurde. Setzt `ccam update` eine neue Datei an die Stelle von `ccam.exe`, erneuert es deshalb jeden Kurzbefehl, der ein Hardlink ist, und gibt `✓ shortcut ccwork renewed` aus. Ein erneuter Aufruf von `install.ps1` tut dasselbe über `ccam shims install` (`OK 2 shortcuts now run the new ccam`), ebenso `ccam shims install` und `ccam doctor --fix` für jeden Kurzbefehl, der eine Kopie einer älteren ccam-Version ist. Die Namensprüfung sucht in den anderen `PATH`-Ordnern nach `<name>` mit jeder Endung aus `PATHEXT` (`.exe`, `.cmd` und so weiter).

Tippe einen Kurzbefehl in einer Shell ein (PowerShell, cmd.exe, Git Bash). Ein symbolischer Link, den du aus dem Explorer, dem Dialog „Ausführen“ oder mit `Start-Process` öffnest, startet als einfaches `ccam` und öffnet statt des Kontos das Dashboard.

## Sicherheit und Sonderfälle

- **Ein Link, zu dem kein Konto gehört.** Hat ein Link auf ccam in `~/.local/bin` einen Namen, den kein Konto verwendet, etwa nachdem du `shortcut` in `config.toml` von Hand geändert hast, weicht ccam nicht auf das Standardkonto aus. Es bricht mit `` ccam: ccold is not the shortcut of any account (see `ccam list`, `ccam shortcut`) `` ab. Setze den Namen mit `ccam shortcut` neu oder lösche den Link.
- **Vorhandene Dateien.** ccam ersetzt nie eine Datei, die es nicht selbst angelegt hat. `ccam shims install` meldet `<path> already exists and is not a ccam link, so it was left alone` und legt die anderen Links trotzdem an. `ccam add` und `ccam import` geben in diesem Fall `shortcut: ccwork (not created; see above)` aus.
- **Eine verschobene ccam-Binärdatei.** Verschiebst du die ccam-Binärdatei, zeigen die Links, die ccam angelegt hat, auf einen Pfad, den es nicht mehr gibt. `ccam shims install` (oder `ccam doctor --fix`) richtet sie auf die ccam-Binärdatei aus, mit der du den Befehl ausführst.
- **Umbenennen und Entfernen.** `ccam rename` behält den Namen des Kurzbefehls bei, und der Link funktioniert weiter, weil er auf ccam zeigt und ccam den Namen in `config.toml` nachschlägt. `ccam remove` löscht den Link des Kontos. `ccam shortcut <account> <new>` löscht den alten Link, bevor es den neuen anlegt.
- **PATH.** Legt ccam einen Link an und liegt `~/.local/bin` nicht in deinem `PATH`, gibt es `Note: /home/me/.local/bin is not in PATH. Add it to ~/.bashrc or ~/.zshrc:` aus, gefolgt von der Zeile `export PATH=...`, die du ergänzen musst. Unter Windows gibt es stattdessen die PowerShell-Zeile aus, die den Ordner zu deinem Benutzer-`PATH` hinzufügt.
- **Später prüfen.** `ccam doctor` meldet `missing shortcuts in /home/me/.local/bin: ccwork` sowie Kurzbefehle, die eine ältere ccam-Version ausführen, und warnt, wenn der Ordner nicht im `PATH` liegt. `ccam doctor --fix` legt die fehlenden Links an, erneuert die veralteten und meldet `→ fixed` nur für die, die es angelegt hat. Ein Kurzbefehl, der ein anderes, noch installiertes ccam ausführt, funktioniert. `ccam doctor` führt ihn daher nur als Information auf. `ccam doctor --fix` richtet ihn auf die ccam-Binärdatei aus, mit der du den Befehl ausführst, und `ccam add` und `ccam import` zeigen ihn als ``shortcut: ccwork (runs another ccam, <path>; `ccam doctor --fix` points it at this one)``.

## Siehe auch

- [Konten wechseln](/features/launch)
- [Konten hinzufügen](/features/accounts)
- [Befehlsreferenz](/docs/commands#shortcuts)
- [ccam installieren](/docs/install)
