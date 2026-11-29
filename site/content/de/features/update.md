---
title: "ccam aktualisieren"
description: "ccam update ersetzt ccam nach einer SHA-256-Prüfung durch das neueste GitHub-Release. --check meldet nur, --version installiert ein bestimmtes Release-Tag."
updated: 2026-11-29
order: 18
translation: machine
sourceHash: "528c176166d9"
---

`ccam update` lädt ein ccam-Release von GitHub herunter, prüft es anhand der `checksums.txt` des Releases und ersetzt die laufende Binärdatei mit einem einzigen Umbenennen. Der Befehl ist für dich gedacht, wenn du ccam mit dem Installationsskript oder aus einem Archiv installiert hast. Auch das [Dashboard](/features/dashboard) fragt bei jedem Öffnen bei GitHub nach dem neuesten Release und bietet es über die Taste `U` an. Nach einer Rückfrage laufen dann dieselben Schritte ab. Alle anderen Befehle nehmen nie Kontakt zu GitHub auf und funktionieren deshalb offline genauso.

## Verwendung

### Das neueste Release installieren

```sh
ccam update
```

`ccam update` fragt GitHub nach dem neuesten Release, lädt es herunter, prüft es und ersetzt ccam:

```console
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.4.0 → 0.5.0 (/home/you/.local/bin/ccam)
```

Gibt es kein neueres Release, meldet ccam `ccam 0.4.0 is up to date.` und ändert nichts.

### Prüfen, ob es ein neueres Release gibt

```sh
ccam update --check
```

`--check` sagt nur, ob es ein neueres Release gibt, und lädt nichts herunter:

```console
$ ccam update --check
ccam 0.5.0 is available (you have 0.4.0). Run `ccam update`.
```

### Ein bestimmtes Release installieren

```sh
ccam update --version v0.3.0
```

`--version` installiert das Release, das du nennst, egal ob es neuer oder älter ist als die installierte Version. Damit kannst du also auch zu einer früheren Version zurückkehren. Das Tag muss die Form `vMAJOR.MINOR.PATCH` haben, optional mit einer Endung für eine Vorabversion oder einen Build. Das führende `v` darfst du weglassen. Alles andere lehnt ccam ab, zum Beispiel mit `--version takes a release tag such as v0.3.0, not "1.2"`. Nennst du die Version, die du schon hast, meldet ccam `ccam 0.4.0 is already installed.` `--check` und `--version` lassen sich nicht zusammen verwenden.

### Ein Update vorab ansehen

```sh
ccam --dry-run update
```

Mit `--dry-run` ermittelt ccam das neueste Tag (sofern `--version` keines nennt) und führt an der Binärdatei dieselben Prüfungen aus wie sonst. Dann gibt es aus, was es herunterladen, prüfen und ersetzen würde, lädt aber nichts herunter:

```console
$ ccam --dry-run update
Would update ccam 0.4.0 → 0.5.0:
  download  https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
  verify    with https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/checksums.txt
  replace   /home/you/.local/bin/ccam
```

## So funktioniert es

ccam prüft den Download, bevor es die installierte Binärdatei anfasst, und ersetzt sie dann mit einem einzigen Umbenennen. Beim Start von Claude Code läuft nichts von diesem Code.

1. ccam sucht die laufende Binärdatei und löst symbolische Links bis zu ihrem echten Pfad auf. Ersetzt wird die Datei unter genau diesem Pfad.
2. Ohne `--version` ruft ccam `<releases>/latest` ab, folgt der Weiterleitung aber nicht, sondern liest das Tag aus dem Header `Location` (`…/tag/v0.5.0`). Weil das über die Release-Seite läuft und nicht über die GitHub-API, gilt deren Limit von 60 Anfragen pro Stunde hier nicht. Nach 10 Sekunden bricht die Abfrage ab.
3. ccam prüft das Tag gegen ein strenges Muster. Ein Tag landet in Download-URLs und in einem ausgegebenen Shell-Befehl, deshalb kommt nichts mit `/`, `%`, Leerzeichen oder Shell-Sonderzeichen durch. Danach vergleicht ccam das Tag mit der laufenden Version. Eine Vorabversion gilt dabei als älter als das zugehörige Release.
4. ccam entscheidet, ob es die Binärdatei überhaupt ersetzen darf (siehe unten).
5. ccam lädt `ccam_<os>_<arch>.tar.gz` (unter Windows `ccam_windows_<arch>.zip`) und `checksums.txt` gleichzeitig herunter und gibt beiden zusammen 2 Minuten Zeit. Jeder Download ist auf 256 MB begrenzt.
6. Bevor irgendetwas anderes passiert, muss die SHA-256-Prüfsumme des Archivs mit seiner Zeile in `checksums.txt` übereinstimmen. Fehlt die Zeile oder weicht die Prüfsumme ab, bricht das Update mit `nothing was changed` ab.
7. ccam liest das Archiv und nimmt die erste reguläre Datei namens `ccam` (aus dem Windows-Zip `ccam.exe`). Ordner, Links und andere Einträge ignoriert es, und auch die Binärdatei darf höchstens 256 MB groß sein.
8. ccam schreibt die neue Binärdatei in eine temporäre Datei `.ccam.tmp*` neben der alten und übernimmt deren Berechtigungsbits. Sobald die Datei vollständig auf der Festplatte liegt, benennt ccam sie über die alte um.

Die Umgebungsvariable `CCAM_RELEASES_URL` ersetzt `https://github.com/jhyunwoo/ccam/releases`, etwa für einen Mirror oder für Tests. Die Adresse muss genauso aufgebaut sein: `<url>/latest` leitet auf `<url>/tag/<tag>` weiter, und die Dateien eines Releases liegen unter `<url>/download/<tag>/<asset>`.

Der ganze Ablauf, von der Abfrage des Tags bis zum Umbenennen:

<!-- motion:update-pipeline -->

ccam lädt das Archiv und `checksums.txt` parallel herunter und schreibt nichts, bevor die Prüfsumme stimmt. Das Umbenennen ist atomar: Nach einem Absturz oder bei voller Festplatte bleibt entweder die alte oder die neue Binärdatei zurück, nie eine halbe. Kurzbefehle wie `~/.local/bin/ccwork` sind symbolische Links auf die ccam-Binärdatei und führen deshalb ohne weiteres Zutun die neue Version aus.

Unter Windows lässt sich die Datei eines laufenden Programms weder ersetzen noch löschen, nur umbenennen. ccam schreibt die neue Binärdatei deshalb nach `ccam.exe.new`, benennt das laufende `ccam.exe` in `ccam.exe.old` um und dann die neue Datei in `ccam.exe`. Schlägt der letzte Schritt fehl, bekommt die alte Binärdatei ihren Namen zurück. Das nächste Update löscht die `ccam.exe.old`-Dateien, die sich löschen lassen. Läuft noch eine Sitzung aus einem früheren `ccam.exe.old`, wird die laufende Binärdatei stattdessen zu `ccam.exe.old-<time>`. Kurzbefehle, die Hardlinks statt symbolischer Links sind ([Kurzbefehle](/features/shortcuts)), erneuert ccam direkt danach, damit auch sie die neue Version ausführen. Das gilt für Hardlinks auf jede ältere ccam-Version, die ccam angelegt hat, nicht nur auf die gerade ersetzte Binärdatei.

### Über einen Paketmanager installiert

Eine aus dem `.deb` installierte Kopie von ccam gehört apt. Würde ccam sie an apt vorbei ersetzen, passte die Paketdatenbank nicht mehr zur Datei. Vor dem Download prüft ccam deshalb, wem die Binärdatei gehört:

<!-- motion:update-managed -->

1. Eine Binärdatei in `/usr/bin`, `/bin`, `/usr/sbin` oder `/sbin` gilt als vom Paketmanager verwaltet.
2. Liegt sie woanders, gilt sie ebenfalls als vom Paketmanager verwaltet, wenn `dpkg` installiert ist und `dpkg -S <path>` erfolgreich ist.
3. Andernfalls legt ccam neben der Binärdatei eine temporäre Datei `.ccam-update-*` an und löscht sie wieder, um sicherzugehen, dass es dort schreiben darf.

Bei einer Binärdatei aus einem Paket bricht ccam ab und gibt die Schritte für apt aus:

```console
$ ccam update
ccam: /usr/bin/ccam was installed by a package, so `ccam update` leaves it alone.
To update the .deb, download ccam_0.5.0_linux_amd64.deb from https://github.com/jhyunwoo/ccam/releases/tag/v0.5.0 and run:
  sudo apt install ./ccam_0.5.0_linux_amd64.deb
Or install a copy in ~/.local/bin with the install script:
  curl -fsSL https://ccam.dev/install.sh | sh
```

Auf anderen Systemen als Linux erscheint nur die Zeile mit dem Installationsskript, unter Windows also `irm https://ccam.dev/install.ps1 | iex`. Ist der Ordner nicht beschreibbar, schlägt ccam vor, das Installationsskript erneut auszuführen. Das Skript installiert ccam in `~/.local/bin`.

## Sicherheit und Sonderfälle

- Ein Entwicklungs-Build meldet als Version `dev` und hat kein Release, mit dem er sich vergleichen ließe. `ccam update` und `ccam update --check` lehnen ihn deshalb ab. Mit `ccam update --version vX.Y.Z` installierst du ein Release darüber. Zu Builds mit `go install` siehe [ccam installieren](/docs/install#other-ways-to-install).
- Ein fehlgeschlagener Download, eine fehlende Datei für deine Plattform oder eine abweichende Prüfsumme lassen die installierte Binärdatei unverändert.
- Für ein Release, das es nicht gibt, meldet ccam `there is no release <tag>`. Lehnt GitHub mit HTTP 403 oder 429 ab, vermutet ccam ein Rate-Limit und bittet dich, es später noch einmal zu versuchen.
- `--check` liest nur. Ob die Binärdatei von einem Paketmanager verwaltet wird oder beschreibbar ist, prüft es nicht.
- Mit `--version` und einem älteren Tag kehrst du zu einer früheren Version zurück.

## Siehe auch

- [ccam installieren](/docs/install)
- [Befehlsreferenz](/docs/commands)
- [Häufig gestellte Fragen](/docs/faq)
