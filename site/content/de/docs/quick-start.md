---
title: "Ersteinrichtung"
metaTitle: "Einrichtung: Claude Code-Konten anlegen und wechseln"
description: "ccam einrichten: Claude Code-Konten hinzufügen, Einstellungen übernehmen, Kurzbefehle wie ccwork anlegen, das Plugin einschalten und die Nutzung prüfen."
updated: 2026-12-26
order: 2
translation: machine
sourceHash: "a786d54356d8"
---

Diese Seite führt dich von der frischen Installation bis zu Konten, zwischen denen du mit einem einzigen Wort wechselst. [Installiere zuerst ccam](/docs/install). ccam setzt Claude Code voraus. Nutzt du Claude Code schon, lies vor dem Start den Abschnitt [Du nutzt schon ~/.claude?](#already-using-claude) am Ende dieser Seite.

## 1. Das erste Konto hinzufügen

```sh
ccam add
```

Der Assistent fragt nach einem Namen wie `personal` oder `work`, danach, welche Elemente das Konto mit deinen anderen Konten teilen soll, und ob er einen Kurzbefehl anlegen soll (siehe Schritt 3). Dann startet er `claude auth login`. Das öffnet den Browser, in dem du dich anmeldest. Auf einem entfernten Rechner kann dein Browser auf einer Seite `http://localhost:…/callback` landen, die nicht lädt. Füge diese Adresse dann im Terminal ein, und ccam schließt die Anmeldung ab. Sobald die Anmeldung fertig ist, siehst du:

```console
✓ personal (me@example.com) added
  no shortcut (add one with `ccam shortcut personal ccpersonal`)
```

## 2. Vorhandene Einstellungen übernehmen

Hast du Claude Code schon benutzt, liegen deine Einstellungen, `CLAUDE.md` und Erweiterungen in `~/.claude` und deine MCP-Server in `~/.claude.json`. Nach dem ersten Konto bietet dir der Assistent an, sie in die geteilte Gruppe `default` zu kopieren, damit jedes Konto sie bekommt. Hast du abgelehnt oder das Konto ohne den Assistenten hinzugefügt, führe den Befehl selbst aus:

```sh
ccam migrate
```

In beiden Fällen zeigt dir ccam vorher, was es kopiert, und fragt nach. Es liest `~/.claude` nur, kopiert nie eine Anmeldung und lässt den Gesprächsverlauf weg, außer du gibst `--history` an. Details findest du unter [Eine vorhandene Einrichtung kopieren](/features/share#copy-an-existing-setup).

## 3. Das zweite Konto hinzufügen

```sh
ccam add work
```

Den Namen hast du schon auf der Befehlszeile angegeben, deshalb überspringt der Assistent diese Frage und zeigt gleich die Gruppen, denen das Konto beitreten kann. `default` ist schon angehakt. Gib dem Konto diesmal einen eigenen Kurzbefehl, etwa `ccwork`, damit du es mit einem Wort starten kannst. Nach den Gruppen fragt der Assistent:

```console
 Create a shortcut command for work? [y/N]
 A command such as ccwork that opens Claude Code as this account.
```

Drücke `y` und tippe einen Namen ein, oder übernimm mit Enter den Vorschlag:

```console
 Shortcut name [ccwork]: █
 a-z, 0-9, '.', '-' and '_'; Enter alone uses ccwork
```

Melde dich dann im Browser mit dem anderen Konto an. ccam bestätigt das Konto und seinen Kurzbefehl:

```console
✓ work (work@example.com) added
  shortcut: ccwork
```

## 4. Konten wechseln

`ccam work` startet Claude Code mit dem Konto work. Hast du die Frage nach dem Kurzbefehl übersprungen, kannst du jederzeit einen anlegen:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Jeder dieser Befehle startet jetzt Claude Code mit dem Konto work (`2` ist seine Nummer in `ccam list`):

```sh
ccwork
ccam work
ccam 2
```

`ccam` allein öffnet das [Dashboard](/features/dashboard): Wähle ein Konto mit den Pfeiltasten oder über seine Nummer und drücke Enter. Alle Wege, ein Konto zu starten, findest du unter [Konten wechseln](/features/launch).

Alles nach dem Kurzbefehl oder dem Kontonamen geht unverändert an Claude Code. Du nutzt also weiter die Optionen, die du kennst:

```sh
ccwork --resume
ccam work -p "fix the failing test" --output-format json
cat error.log | ccwork -p "what caused this?"
```

## 5. Plugin und Statuszeile einrichten

Zwei weitere Schritte machen dir den Umgang mit Nutzungslimits leichter. Installiere zuerst das ccam-Plugin in Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Das Plugin benachrichtigt dich, wenn eine Sitzung an einem Nutzungslimit anhält, und hält das Limit fest, damit ccam dieses Konto nicht zu früh wieder wählt. Außerdem bringt es `/ccam:switch` mit und lässt Claude mit `ccam agent` Teile einer Aufgabe an deine anderen Konten abgeben. Du installierst es nur einmal: Die Gruppe `default` teilt Erweiterungen und `settings.json`, also bekommt jedes Konto darin das Plugin. `ccam ext` zeigt, welche Konten es laden. [Skills und Plugins](/docs/skills) erklärt, wofür jeder Skill und jeder Befehl gut ist.

Zeig dann den Kontonamen und seine Nutzung in der Statuszeile von Claude Code an:

```sh
ccam statusline install
```

Die Statuszeile zeigt jetzt zum Beispiel `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h` (einen Balken und die Zeit bis zum Reset für jedes Limit), und ein Limit kommt nicht mehr überraschend.

## 6. Festlegen, was geteilt wird

Standardmäßig teilen die Konten über die Gruppe `default` ihre MCP-Server, `settings.json`, die globale `CLAUDE.md` und ihre Erweiterungen (Agenten, Befehle, Skills und Plugins). Den Gesprächsverlauf teilen sie nicht. Nimm ihn in die Gruppe auf, wenn du Gespräche kontoübergreifend fortsetzen willst:

```sh
ccam group set default --add history
```

Bevor ccam etwas ändert, zeigt es für jedes Konto, was es verschieben wird. Details findest du unter [Zwischen Konten teilen](/features/share).

## 7. Nutzung prüfen und am Limit weitermachen

```sh
ccam usage
ccam next --continue
```

`ccam usage` zeigt die 5-Stunden- und die Wochennutzung aller Konten ([Nutzung aller Konten](/features/usage)). Erreicht ein Konto sein Limit, öffnet `ccam next --continue` dasselbe Gespräch mit dem nächsten Konto, und `/ccam:switch` erledigt das direkt in Claude Code ([Am Limit weitermachen](/features/next)). Unter Linux und macOS kann der [automatische Kontowechsel](/features/auto-switch) den Wechsel für dich übernehmen. Bei einer langen Aufgabe kann Claude außerdem mit [`ccam agent`](/features/agent) Teile davon an deine anderen Konten abgeben.

## Du nutzt schon ~/.claude?

Registriere den Ordner, statt dich neu anzumelden:

```sh
ccam import
```

Der Ordner bleibt, wo er ist, und einfaches `claude` funktioniert weiter wie bisher.
