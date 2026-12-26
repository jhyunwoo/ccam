---
title: "ccam installieren"
metaTitle: "ccam unter Linux, macOS und Windows installieren"
description: "ccam unter Linux, macOS oder Windows per Befehl, Homebrew, .deb oder go install installieren, mit ccam update aktualisieren. Vorher Claude Code installieren."
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

ccam startet Claude Code für dich. Installiere deshalb zuerst [Claude Code](https://docs.claude.com/en/docs/claude-code/overview) und prüfe, ob `claude --version` funktioniert.

Unter Linux oder macOS führst du diesen Befehl im Terminal aus:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

Das Skript lädt das Release für dein System herunter, prüft die SHA-256-Prüfsumme und legt `ccam` in `~/.local/bin` ab. In diesem Ordner legt ccam später auch die Kurzbefehle an, die du dir aussuchst, etwa `ccwork`. Liegt der Ordner nicht in deinem `PATH`, gibt das Skript die Zeile aus, die du in `~/.bashrc` oder `~/.zshrc` einträgst.

Unter Windows führst du diesen Befehl in PowerShell aus:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

Das Skript lädt `ccam_windows_<arch>.zip` herunter, prüft die SHA-256-Prüfsumme und legt `ccam.exe` in `%USERPROFILE%\.local\bin` ab, also in denselben Ordner, in den das Installationsprogramm von Claude Code `claude.exe` legt. Steht dieser Ordner noch nicht in deinem Benutzer-`PATH`, trägt das Skript ihn ein und lässt vorhandene Einträge wie `%USERPROFILE%\bin` unverändert. Öffne danach ein neues Terminal.

## Unterstützte Systeme

- Linux auf x86-64 und ARM64: Ubuntu, Debian, Fedora, Arch, Alpine und andere Distributionen. Die Binärdatei ist statisch gelinkt und hat keine Abhängigkeiten.
- macOS auf Apple Silicon und Intel.
- Windows 10 und 11 auf x86-64 und ARM64, in PowerShell, Windows Terminal oder Git Bash:
  - Geteilte Ordner funktionieren ohne Entwicklermodus.
  - Geteilte Dateien (`settings.json`, `CLAUDE.md`, `history.jsonl`) brauchen den Entwicklermodus (Einstellungen > System > Für Entwickler). Links auf Dateien darf unter Windows sonst nur ein Administrator anlegen. Mehr dazu unter [Teilen unter Windows](/features/share#on-windows).
  - Ohne Entwicklermodus legt das erste `ccam add` die Gruppe `default` nur mit MCP-Servern und Erweiterungen an und erklärt, wie du den Rest hinzufügst, sobald der Entwicklermodus aktiv ist.
- In WSL funktioniert ccam wie auf jedem anderen Linux-System.

## Andere Installationswege

**Homebrew.** Unter macOS und Linux:

```sh
brew install jhyunwoo/tap/ccam
```

Kurzbefehle wie `ccwork` legt ccam weiterhin in `~/.local/bin` an, deshalb muss dieser Ordner in deinem `PATH` liegen. Nach `brew upgrade` funktionieren sie weiter.

**Paket für Debian und Ubuntu.** Lade `ccam_<version>_linux_amd64.deb` von der [Release-Seite](https://github.com/jhyunwoo/ccam/releases) herunter und installiere es:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

Das Paket installiert `/usr/bin/ccam`.

**Aus dem Quellcode.** Mit Go 1.26 oder neuer:

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

Installierst du ein Release-Tag (`@latest` oder `@vX.Y.Z`), meldet ccam diese Version, und sowohl `ccam update` als auch das Update-Angebot im Dashboard funktionieren. Ein Build von `@main` oder von einem lokalen Checkout mit Commits nach einem Tag meldet `dev`. Einen solchen Build lehnt `ccam update` ab, außer du gibst `--version` an.

**Eine bestimmte Version.** Setze `CCAM_VERSION`:

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## Shell-Vervollständigung

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

Die Vervollständigung kennt jeden Befehl und jede Option von `ccam`, auch die Kontonamen.

## Claude Code-Plugin

Mit dem ccam-Plugin holst du am meisten aus ccam heraus: Die Benachrichtigung und der Limit-Eintrag am Nutzungslimit, `/ccam:switch`, der [automatische Kontowechsel](/features/auto-switch) und Claudes Aufrufe von [`ccam agent`](/features/agent) brauchen es alle. Außerdem bringt das Plugin Claude Code bei, selbst mit ccam zu arbeiten: nachzusehen, welches Konto noch Spielraum hat, mit `ccam pick` parallele `claude -p`-Worker mit verschiedenen Konten zu starten und mit `ccam ext` zu erklären, warum ein Skill oder MCP-Server fehlt. Installiere es in Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Das Plugin bringt Folgendes mit:

- einen Skill, der Befehle zum Anmelden oder zum Verschieben von Dateien vorschlägt, sie aber nie selbst ausführt;
- die Befehle `/ccam:usage`, `/ccam:ext` und `/ccam:switch`;
- den Skill `/ccam:agent-driven-development`, der die Aufgaben eines Plans und ihre Reviews über [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts) ausführt, sodass die Nutzung des Plans bei deinen anderen Konten landet (hast du das Plugin schon, [aktualisiere es](/docs/skills#3-update-or-remove));
- zwei Hooks ([Details](/features/next#inside-claude-code)). Der eine zeigt eine Benachrichtigung im Terminal, wenn eine Sitzung an einem Nutzungslimit anhält. Unter Linux und macOS verschiebt ccam die Sitzung dann bei eingeschaltetem [`auto_switch`](/features/auto-switch) in ein anderes Konto mit Spielraum. Der andere sorgt dafür, dass `/ccam:switch [account]` das Gespräch an ein anderes Konto übergeben kann.

Die Hooks rufen `ccam` auf, deshalb muss ccam in dem `PATH` liegen, den Claude Code sieht. Du installierst das Plugin nur einmal: Alle Konten, die Erweiterungen und `settings.json` über eine Gruppe teilen, wie es die Gruppe `default` tut, laden es. `ccam ext` zeigt, welche Konten es laden.

[Skills und Plugins](/docs/skills) erklärt jeden Skill und jeden Befehl: was er tut, wann du ihn brauchst und was du zu Claude sagst.

## Agenten-Bereich

Das Plugin `ccam-agents` fügt neben dem Gespräch einen Bereich hinzu, der zeigt, wer für diese Sitzung arbeitet: als ein Baum in der Reihenfolge, in der die Läufe gestartet wurden. Die erste Zeile ist die Hauptsitzung, mit ihrem Konto, sobald ein [`ccam agent`](/features/agent#watching-agents)-Lauf es nennt, mit `working` oder `idle` und mit der Zahl der Läufe pro Zustand. Darunter stehen die `ccam agent`-Läufe, die diese Sitzung gestartet hat, und die eigenen Subagenten von Claude Code (das Agent-Tool). Jede Zeile zeigt den Zustand (einen Spinner, solange der Lauf läuft, danach `✓` für erledigt, `✗` für fehlgeschlagen und `■` für gestoppt), bei einem ccam-Agenten das Konto, wie lange der Lauf schon läuft und seine Aufgabe. Ein Lauf, der einen anderen fortsetzt, hängt unter dem Lauf, auf den er folgt. Das gilt für den Wechsel auf ein anderes Konto an einem Nutzungslimit ebenso wie für `--resume`. Der Lauf, der an einem Limit weitergemacht hat, zeigt `↪`, seine Fortsetzung heißt `after limit` und nennt das neue Konto; ein Resume ist mit `↻` markiert. In einem breiten Bereich hat jede Zeile außerdem einen Zeitbalken auf einer gemeinsamen Achse. Gibt es mehr beendete Läufe als Zeilen, werden die ältesten zu `… <n> earlier finished` zusammengefasst. Die Statuszeile zeigt `ccam: <n> agent(s) running`, solange ein Lauf einer der beiden Arten läuft. Installiere das Plugin in Claude Code:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

Es braucht eine Claude Code-Version, die Mods ausführt (getestet mit 2.1.336), und `ccam` im `PATH`. Mit einem älteren ccam meldet der Bereich `This needs a newer ccam: run ccam update.`, und ohne `ccam` im `PATH` meldet er `ccam was not found on the PATH.` Der Bereich öffnet sich einmal von selbst, beim ersten Lauf einer der beiden Arten in dieser Sitzung, und nur, wenn das Terminal mindestens 144 Spalten breit ist. `/ccam-agents` öffnet ihn bei jeder Breite. Er zeigt nur die Läufe dieser Sitzung: Agenten einer Sitzung, die in einen anderen Prozess gewechselt ist, wie es bei [`auto_switch`](/features/auto-switch) und Relay geschieht, erscheinen nicht, ebenso wenig Teammates oder Workflow-Agenten. Die Zeile eines Claude Code-Subagenten bleibt so lange bestehen wie der Claude Code-Prozess: `/clear` behält sie, und wenn Claude Code neu gestartet wird, ist sie weg.

## Installation prüfen

```sh
ccam version
ccam doctor
```

`ccam doctor` prüft, ob ccam Claude Code findet und ob alle Kontoordner, Links und Anmeldungen in Ordnung sind. Weiter geht es mit der [Ersteinrichtung](/docs/quick-start).

## Aktualisieren

```sh
ccam update --check
ccam update
```

`ccam update --check` sagt dir nur, ob es ein neueres Release gibt. `ccam update` lädt das Release für dein System herunter, prüft die SHA-256-Prüfsumme anhand der `checksums.txt` des Releases und ersetzt dann die Datei `ccam` in einem Schritt. Stimmt die Prüfsumme nicht, ändert ccam nichts. Kurzbefehle wie `ccwork` sind Links auf ccam und starten deshalb sofort die neue Version.

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

Auch das Dashboard (`ccam` ohne Argumente, in einem Terminal) sucht bei jedem Öffnen nach einem neuen Release und bietet es an, wenn es eines gibt: Drücke `U` und bestätige. Kein anderer Befehl sucht nach Updates, und ccam aktualisiert sich nie, ohne zu fragen. Ein bestimmtes Release, auch ein älteres, installierst du mit `--version`. `ccam --dry-run update` zeigt, was heruntergeladen und ersetzt würde, ohne etwas zu ändern.

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

Führst du das Installationsskript noch einmal aus, aktualisiert es die Kopie in `~/.local/bin` ebenfalls. Hast du ccam mit `go install` aus einem Release-Tag gebaut, kannst du `ccam update` oder denselben `go install`-Befehl erneut ausführen.

**Windows.** `ccam update` lädt die `.zip` für Windows herunter. Ein laufendes Programm lässt sich unter Windows nicht ersetzen, deshalb benennt ccam die alte Binärdatei in `ccam.exe.old` um, und das nächste Update löscht sie. Läuft noch eine Sitzung aus einer früheren `ccam.exe.old`, heißt die Datei stattdessen `ccam.exe.old-<time>`. Kurzbefehle, die Hardlinks sind, erneuert ccam gleich danach. Ein erneuter Aufruf von `install.ps1` funktioniert genauso, auch während noch eine Claude Code-Sitzung mit der alten Binärdatei läuft. Erneuert das Skript dabei Kurzbefehle mit Hardlinks, gibt es `OK 2 shortcuts now run the new ccam` aus.

**Homebrew.** Ein von Homebrew installiertes ccam ersetzt `ccam update` nicht selbst, sondern überlässt es Homebrew. Aktualisiere es so:

```sh
brew upgrade ccam
```

**Paket für Debian und Ubuntu.** `ccam update` ersetzt kein `/usr/bin/ccam`, das apt installiert hat, und gibt stattdessen diese Schritte aus: Lade das neue `ccam_<version>_linux_amd64.deb` von der [Release-Seite](https://github.com/jhyunwoo/ccam/releases) herunter und installiere es über das alte:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## Deinstallieren

`ccam uninstall` entfernt ccam und alles, was ccam angelegt hat. Vorher listet der Befehl auf, was wegkommt, und fragt nach:

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall` zeigt nur diese Liste und entfernt nichts. Ohne diese Option geht `ccam uninstall` so vor:

- ccam entfernt jedes Konto so, wie es `ccam remove` tut: Liegt ein Konto in den Ordnern von ccam, meldet ccam es zuerst ab und löscht es dann mit seinem Ordner, also auch mit Gesprächsverlauf und Einstellungen.
- Ein `~/.claude`-Ordner, den du [importiert](/docs/commands) hast, bleibt, wo er ist, damit einfaches `claude` ihn weiter nutzen kann. Ist er in einer Gruppe, bekommt er eine Kopie von allem zurück, was er geteilt hat. In seiner `settings.json` macht die ccam-Statuszeile wieder der Statuszeile Platz, die ccam umschlossen hatte, falls es eine gab. Hat er das ccam-Plugin, gibt ccam den Befehl `/plugin uninstall` aus, den du in Claude Code ausführst.
- ccam löscht die Kurzbefehle, `~/.config/ccam`, `~/.local/share/ccam` (samt dem Papierkorb von ccam) und `~/.local/state/ccam`, zum Schluss auch den Befehl `ccam` selbst.

Solange ein Konto läuft, verweigert ccam die Deinstallation. Beende zuerst die Claude Code-Sitzungen dieses Kontos. Ein `/usr/bin/ccam`, das apt installiert hat, bleibt erhalten. Entferne es danach mit `sudo apt remove ccam`. Auch ein ccam, das Homebrew installiert hat, bleibt erhalten: `brew uninstall ccam`. Unter Windows kann sich ein laufendes Programm nicht selbst löschen, deshalb gibt `ccam uninstall` am Ende den Befehl `Remove-Item` für `ccam.exe` aus.
