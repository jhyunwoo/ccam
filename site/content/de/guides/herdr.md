---
title: "herdr mit ccam nutzen"
description: "Mit dem Plugin ccam-herdr siehst du, unter welchem ccam-Konto jedes herdr-Pane läuft, und öffnest sein Gespräch nach einem Neustart mit demselben Konto wieder."
updated: 2026-12-14
order: 5
translation: machine
sourceHash: "981c7e79e4f9"
---

[herdr](https://github.com/ogulcancelik/herdr) ist ein Terminal-Multiplexer für Coding-Agenten. Wenn du Claude Code in mehreren herdr-Panes ausführst, jeweils mit einem anderen ccam-Konto, gehen ohne Hilfe zwei Dinge schief. Die Seitenleiste zeigt jedes Pane als `claude`, du erkennst also nicht, welches Konto ein Pane verwendet. Und wenn herdr mit installierter Claude Code-Integration neu startet, öffnet es jedes Pane mit einem einfachen `claude --resume <id>`. Das nutzt `~/.claude` statt des Kontoordners, sodass das Gespräch nicht gefunden wird oder sich unter dem falschen Konto öffnet.

Das Plugin `ccam-herdr` behebt beides. Es teilt herdr mit, unter welchem Konto jedes Pane läuft (die Seitenleiste zeigt `claude · work`), und mit welchem Befehl sich das Gespräch unter diesem Konto wieder öffnen lässt.

## Einrichten

Du brauchst herdr 0.9.2 oder neuer, das einen Wiederherstellungsbefehl von einem Programm annimmt, und ein ccam-Release mit `ccam hook herdr` (0.20.0 oder neuer). Führe `ccam update` aus, um das neueste ccam zu bekommen, und installiere dann das Plugin in Claude Code:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Das Plugin ergänzt Hooks für `SessionStart` und `Stop`, die `ccam hook herdr` ausführen. `ccam` muss also im `PATH` liegen, den Claude Code sieht. Installiere es einmal: Konten, die Erweiterungen über eine Gruppe teilen, wie es die Gruppe `default` tut, laden es alle, und `ccam ext` zeigt, welche Konten das sind ([Claude Code-Plugin](/docs/install#claude-code-plugin)). Sonst ändert sich nichts: Es gibt keine Einstellung, um es einzuschalten, und eine Sitzung außerhalb eines herdr-Panes bleibt unberührt.

## Sitzungen in Panes starten

Führe ccam in einem herdr-Pane wie gewohnt aus:

```sh
ccam work
ccam side --model opus
ccam "$(ccam pick)"
```

`ccam work` startet das Konto `work`. `ccam "$(ccam pick)"` startet das Konto mit dem meisten Spielraum, sodass sich nacheinander geöffnete Panes auf deine Konten verteilen ([Ein Konto für Skripte wählen](/features/pick)). Innerhalb weniger Sekunden ändert sich der Name des Panes in der Seitenleiste von herdr von `claude` zu `claude · work`, derselbe Text, den ccam in den Terminaltitel schreibt. herdr entfernt den Namen, wenn Claude Code beendet wird.

## Was eine Wiederherstellung zurückbringt

Nach dem Ende einer Runde weiß herdr, wie es das Pane wieder öffnet. Wenn du herdr neu startest, führt es diesen Befehl im Ordner des Panes aus, also in dem Ordner, zu dem das Gespräch gehört:

```console
ccam run work --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

Das Gespräch öffnet sich als `work`, und die Sitzung kommt so zurück, wie sie war:

- **Berechtigungsmodus und Effort-Stufe.** Der Modus, in dem die Sitzung am Ende der Runde war, auch ein Modus, den du mit Shift+Tab gewechselt hast, und ihre Effort-Stufe. `default` wird ebenfalls ausgeschrieben, damit die Einstellung `permissions.defaultMode` des Kontos der wiederhergestellten Sitzung keinen anderen Modus gibt.
- **Startoptionen, die `--resume` nicht zurückbringt.** Die Optionen, die du beim Start der Sitzung angegeben hast, etwa `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` sowie die Optionen für Tools und System-Prompt. Der Prompt, `--worktree` und die Optionen, die ein Gespräch auswählen, fehlen im Befehl. Die geteilten MCP-Server brauchen keine Option im Befehl, weil `ccam run` sie wieder ergänzt.
- **Bypass nur, wenn die Sitzung ihn aktivieren konnte.** Er kommt zurück, wenn die Sitzung im Modus `bypassPermissions` gestartet wurde (`--dangerously-skip-permissions` oder `--permission-mode bypassPermissions`) oder mit `--allow-dangerously-skip-permissions`. Eine Sitzung, die ohne diese Optionen gestartet wurde, wird ohne Bypass wiederhergestellt, was auch immer die Gesprächsdatei sagt. ccam liest das aus den Startoptionen des Claude Code-Prozesses selbst, nicht aus der Eingabe des Hooks, seinen Umgebungsvariablen oder der Gesprächsdatei. Ein Befehl in der Sitzung könnte sie fälschen oder ändern.
- **Unter Windows kommt weniger zurück.** ccam kann dort die Startoptionen eines anderen Prozesses nicht lesen, daher enthält der Befehl den Berechtigungsmodus und die Effort-Stufe, aber keine Startoptionen und nie Bypass.

ccam baut den Befehl so, wie es das bei einem Wechsel zu einem anderen Konto tut (`relay`, `auto_switch`), sodass eine Wiederherstellung und ein Wechsel dieselben Optionen gleich behandeln. Verstößt eine Option gegen die Grenzen, die herdr für einen Wiederherstellungsbefehl setzt (ein `'` in einem System-Prompt oder mehr als 64 Argumente), behält der Befehl nur Modus und Effort-Stufe.

## Einschränkungen

- **Bevor die erste Runde endet.** Claude Code schreibt die Gesprächsdatei nach deinem ersten Prompt, und ein Gespräch, das nicht existiert, lässt sich nicht fortsetzen. Ein herdr-Neustart davor stellt das Pane nicht wieder her. Der Name in der Seitenleiste ist schon da.
- **Direkt nach `/clear`.** Die neue Sitzung hat noch keine Gesprächsdatei, daher behält herdr den Befehl des Gesprächs vor `/clear`, bis die nächste Runde endet. Ein Neustart dazwischen öffnet das alte Gespräch.
- **Ein Pane, in dem Claude Code schon einmal beendet wurde.** herdr verwirft unter Umständen den Namen, der beim Start einer neuen Sitzung in einem solchen Pane gesendet wird. Der Name erscheint, nachdem die erste Runde endet.
- **Eine Sitzung, die mit `--resume` oder `--continue` geöffnet wurde.** ccam sendet den Befehl beim Start, aber herdr hat Claude Code womöglich noch nicht bemerkt und lehnt ihn ab. Das Ende der ersten Runde sendet ihn erneut. Ein Neustart davor stellt das Pane nicht wieder her.
- **`claude -w`-Sitzungen.** Claude Code legt das Gespräch unter dem Worktree ab, und herdr führt den Wiederherstellungsbefehl im Ordner des Panes aus, sodass `--resume` es womöglich nicht findet. Die Option `--worktree` wird nicht übernommen.
- **Ältere herdr-Versionen.** Vor 0.9.2 ignoriert herdr den Wiederherstellungsbefehl.

Das entspricht der Dokumentation und dem Quellcode von herdr 0.9.5. herdr kann ändern, wie es Meldungen entgegennimmt.

## Die herdr-Integration für Claude Code

Mit ccam brauchst du `herdr integration install claude` nicht, und es bleibt besser weg. Beide würden ein Pane wieder öffnen, wobei der Befehl von ccam zuerst greift. Ein Pane, das ccam noch nicht gemeldet hat, etwa eines, das noch auf das Ende seiner ersten Runde wartet, würde aber auf den eigenen `claude --resume` von herdr zurückfallen. Der öffnet unter `~/.claude`, womöglich mit dem falschen Konto.

`herdr agent start --kind claude` tippt `claude` in die Shell des Panes, läuft also nicht über ccam: Dieses Pane hat von ccam kein Konto, keinen Namen in der Seitenleiste und keinen Wiederherstellungsbefehl. Öffne stattdessen ein Pane und führe `ccam <name>` in dessen Shell aus. Um in einem Pane eine Aufgabe an ein anderes Konto abzugeben, nutze `ccam agent --pane` ([unten](#agents-on-other-accounts-in-a-pane)).

## Agenten mit anderen Konten in einem Pane

Aus einer Claude Code-Sitzung in einem herdr-Pane führt `ccam agent --pane "<task>"` die Aufgabe als interaktive Claude Code-Sitzung in einem neuen Pane neben deinem aus, mit einem deiner Konten, auch dem der Sitzung selbst. Die Seitenleiste nennt das Pane `claude · <account> · agent`, die Berechtigungsabfragen des Agenten beantwortest du im Pane, und herdr zeigt eine Benachrichtigung, wenn er auf dich wartet. Dafür brauchst du nur herdr und ccam, nicht das Plugin `ccam-herdr`. ccam gibt herdr für diese Panes keinen Wiederherstellungsbefehl: Nach einem herdr-Neustart setzt `ccam agent --pane --resume <id>` das Gespräch fort. [In herdr](/features/agent#in-herdr) beschreibt, wie das funktioniert.

## Was ccam tut

`ccam hook herdr` läuft beim Start einer Sitzung und am Ende jeder Runde:

1. Es prüft, ob es in einem herdr-Pane läuft (`HERDR_ENV=1`, `HERDR_PANE_ID` und `HERDR_BIN_PATH` gesetzt). Außerhalb von herdr bricht es ab, bevor es etwas liest.
2. Es bricht ab bei einer Sitzung, vor der niemand sitzt (`claude -p`, Hintergrundsitzungen), bei `ccam agent`-Workern (`ccam agent --pane` setzt den Namen seines Panes in der Seitenleiste selbst), bei der Runde eines Subagenten und bei einer Sitzung, die nicht von ccam gestartet wurde.
3. Es meldet herdr den Namen des Panes: `herdr pane report-metadata … --display-agent "claude · work"`.
4. Existiert die Gesprächsdatei und gehört sie zum Konto, baut es den Wiederherstellungsbefehl aus dem Modus der Sitzung, ihrer Effort-Stufe und den Startoptionen des Claude Code-Prozesses und meldet ihn: `herdr pane report-agent-session … -- ccam run work --resume <id> …`.

Es spricht nur über das Programm `herdr` mit herdr, gibt jedem Aufruf 2 Sekunden Zeit, ignoriert jeden Fehler und gibt nie etwas aus. Ein fehlendes oder langsames herdr zeigt sich deshalb nie als Hook-Fehler. Es setzt nur den Namen und den Wiederherstellungsbefehl. Was herdr als Zustand des Agenten anzeigt (arbeitet, im Leerlauf, blockiert), bleibt Sache von herdr und stammt vom Bildschirm. Sieht herdr, dass Claude Code beendet wird, verwirft es beides. herdr nimmt dieselbe Meldung erneut an, ohne etwas zu ändern. Sie in jeder Runde zu wiederholen schadet also nicht, und so bekommt eine abgelehnte Meldung einen neuen Versuch.

## Probleme und Lösungen

### Bei jedem Sitzungsstart und Rundenende erscheint ein Hook-Fehler

Das Plugin ist neuer als dein ccam, das `ccam hook herdr` noch nicht kennt (`ccam hook --help` zeigt die Hooks deines ccam). Führe `ccam update` aus.

### Die Seitenleiste zeigt weiterhin `claude`

Prüfe, ob `echo $HERDR_ENV` im Pane `1` ausgibt, ob du die Sitzung mit `ccam <name>` gestartet hast (ein einfaches `claude` gehört nicht zu ccam) und ob das Konto das Plugin lädt: `ccam ext` listet es auf. In einem Pane, in dem Claude Code schon einmal beendet wurde, erscheint der Name, wenn die erste Runde endet ([Einschränkungen](#limits)).

### Nach einem Neustart öffnete sich das Pane mit dem falschen Konto oder gar nicht

Das Gespräch hatte noch keine beendete Runde, oder herdr ist älter als 0.9.2, oder die eigene Claude Code-Integration von herdr hat ein Pane wieder geöffnet, das ccam noch nicht gemeldet hatte ([oben](#the-herdr-integration-for-claude-code)). Um von Hand weiterzumachen, führe `ccam work --resume` im Ordner des Panes aus.

### In der wiederhergestellten Sitzung fehlt eine Option

Der Befehl enthält die Optionen, mit denen der Claude Code-Prozess gestartet wurde. Eine Option, die du später gesetzt hast, etwa mit `/add-dir`, gehört nicht dazu. Ein Befehl, der gegen die Regeln von herdr verstößt (siehe [Was eine Wiederherstellung zurückbringt](#what-a-restore-brings-back)), behält nur Modus und Effort-Stufe.

## Siehe auch

- [Konten wechseln](/features/launch)
- [Subagenten mit anderen Konten: in herdr](/features/agent#in-herdr)
- [Ein Konto für Skripte wählen](/features/pick)
- [Am Limit weitermachen](/features/next)
- [ccam installieren](/docs/install)
