---
title: "Konten nach Ordner"
description: "Mit ccam folder nutzt ein Ordner samt Unterordnern ein festes Konto, wenn du Claude Code ohne Kontonamen startest, etwa work für den Code deiner Firma."
updated: 2026-11-29
order: 9
translation: machine
sourceHash: "c3c62f05b28d"
---

`ccam folder` legt das Konto für einen Ordner fest, etwa `work` für den Code deiner Firma: Nach `ccam folder work ~/code/company` läuft Claude Code in `~/code/company` und allen Unterordnern mit dem Konto `work`, sobald du es ohne Kontonamen startest. Außerhalb davon startet wie bisher das Standardkonto. Nennst du ein Konto, mit `ccam personal` oder einem Kurzbefehl wie `ccpersonal`, startet immer dieses Konto.

## Verwendung

### Das Konto eines Ordners festlegen

```sh
ccam folder work ~/code/company
ccam folder personal
```

`ccam folder work ~/code/company` macht `work` zum Konto für `~/code/company` und jeden Ordner darunter. Das Konto gibst du über Namen oder Nummer an, den Ordner als relativen oder absoluten Pfad. Ohne Ordner, wie in der zweiten Zeile, nimmt ccam den aktuellen. ccam speichert den Ordner mit aufgelösten symbolischen Links. Legst du einen Ordner erneut fest, ersetzt das sein Konto. Mit `--dry-run` gibt ccam die Änderung aus, ohne sie zu speichern.

```console
$ ccam folder work ~/code/company
✓ /home/me/code/company → work
  ccam without an account name starts work here and in every folder below.
```

### Die Ordner anzeigen

```sh
ccam folder
```

`ccam folder` ohne Argumente listet die Ordner auf, denen ein Konto zugeordnet ist, und danach, welches Konto ein Start im aktuellen Ordner verwenden würde und warum:

```console
$ cd ~/code/company/api && ccam folder
/home/me/code/company → work

Here (/home/me/code/company/api): work, set for /home/me/code/company
```

### Die Zuordnung eines Ordners entfernen

```sh
ccam folder --remove ~/code/company
```

`--remove` löscht den Eintrag für genau diesen Ordner oder, wenn du keinen angibst, für den aktuellen. In einem Unterordner, der sein Konto nur von einem übergeordneten Ordner erbt, nennt ccam den übergeordneten Ordner und entfernt nichts.

### Claude Code im Ordner starten

```sh
cd ~/code/company/api && ccam -p "summarise the open issues"
```

Innerhalb von `~/code/company` läuft das mit dem Konto `work`. Diese Starts verwenden das Konto des Ordners:

- `ccam -p "…"` und jeder andere Start, dessen erstes Argument eine Option für Claude Code ist
- `ccam run` ohne Namen und `ccam --dry-run`
- `ccam --fallback -p "…"` beim ersten Versuch
- das Dashboard (`ccam` allein), das mit dem Cursor auf dem Konto des Ordners startet, auch wenn du den Ordner über einen symbolischen Link erreicht hast

## So funktioniert es

Jeder Ordner ist ein Eintrag `[[folder]]` in `~/.config/ccam/config.toml`, der Datei, die ohnehin jeder Start liest:

```toml
[[folder]]
path = '/home/me/code/company'
account = 'work'
```

1. `ccam folder` wandelt den Ordner in einen absoluten Pfad mit aufgelösten symbolischen Links um und speichert ihn. Legst du einen Ordner erneut fest, ersetzt das sein Konto.
2. Ein Start ohne Namen sieht sich die Ordnereinträge an. Gibt es keine, nimmt er sofort das Standardkonto.
3. Andernfalls vergleicht er den Arbeitsordner als Zeichenkette mit jedem `path`: Es passt der Ordner selbst oder ein Ordner darunter, nie ein Ordner, der nur mit denselben Buchstaben beginnt (`/code/company` umfasst nicht `/code/companyx`). Der tiefste Eintrag gewinnt. So kann `~/code` zu `personal` gehören, während `~/code/company` zu `work` gehört.
4. Nur wenn der Arbeitsordner in der vorliegenden Form zu keinem Eintrag passt, löst ccam seine symbolischen Links auf und vergleicht erneut.
5. Unter Windows und macOS ignoriert der Vergleich Groß- und Kleinschreibung, wie es auch deren Dateisysteme meist tun.

ccam liest keine Datei außer `config.toml`, daher kostet ein Start in einem zugeordneten Ordner keine messbare Zeit (4,0 ms mit oder ohne Einträge, `hyperfine`, 300 Durchläufe).

## Sicherheit und Sonderfälle

- `ccam rename` überträgt die Ordnereinträge auf den neuen Namen, und `ccam remove` löscht die Einträge des entfernten Kontos.
- Gibt es das Konto eines Eintrags nicht mehr, bricht ein Start ohne Namen in diesem Ordner ab: `<folder> is set to account "<name>", which does not exist. Change it with ccam folder`. `ccam doctor` meldet solche Einträge und auch Einträge, deren Ordner verschwunden ist.
- `ccam next` wählt reihum oder nach Nutzung und achtet nicht auf Ordner.

## Siehe auch

- [Konten wechseln](/features/launch)
- [Kurzbefehle](/features/shortcuts)
- [Konten hinzufügen](/features/accounts)
- [Befehlsreferenz](/docs/commands)
