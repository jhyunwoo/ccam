---
title: "herdr und die Herdr-App mit ccam nutzen"
description: "Nutze ccam in herdr oder der Herdr-App. Sieh, welches Konto jedes Pane nutzt, hol Gespräche nach einem Neustart zurück und gib Arbeit an andere Konten ab."
updated: 2026-12-23
order: 0
translation: machine
sourceHash: "068b2e3b14d8"
---

[herdr](https://github.com/ogulcancelik/herdr) und die Herdr-App zeigen beide mehrere Claude Code-Sitzungen auf einem Bildschirm. ccam funktioniert mit beiden, sodass jede Sitzung ihr eigenes Konto behält. Du bekommst drei Dinge:

- Du erkennst, mit welchem Konto jede Sitzung läuft.
- Nach einem Neustart kommt eine Sitzung mit demselben Konto zurück, im selben Gespräch.
- Eine Sitzung kann eine Aufgabe an deine anderen Konten abgeben, in einem Fenster, in dem du ihr bei der Arbeit zusiehst.

Ohne ccam bekommst du nichts davon:

- Jede Sitzung ist einfach `claude`, du kannst die Konten also nicht unterscheiden.
- Nach einem Neustart öffnet herdr eine Sitzung mit einem einfachen `claude --resume`. Das nutzt `~/.claude` statt des Kontoordners, sodass das Gespräch nicht gefunden wird oder sich unter dem falschen Konto öffnet.
- Nach einem Neustart bringt die Herdr-App ein Terminal als leere Shell zurück.
- Eine Aufgabe, die an ein anderes Konto abgegeben wird, läuft außer Sicht.

## Welches von beiden nutzt du?

Es sind zwei verschiedene Programme.

| | herdr | Herdr-App |
| --- | --- | --- |
| Was es ist | Ein Terminal-Multiplexer für Coding-Agenten. Der Befehl dazu ist `herdr`. | Eine Desktop-App. Die Engine dahinter ist herdr-core. Die Befehle sind `herdr-app` und `hc`. |
| Claude Code läuft in | einem Pane | einem Terminal (einem Tab) |
| Du bist drin, wenn | `echo $HERDR_ENV` den Wert `1` ausgibt | `echo $HC_TERMINAL_ID` eine Adresse wie `t1w` ausgibt |

Läuft herdr in einem Terminal der Herdr-App, behandelt ccam es als herdr. Diese Seite nennt die Schritte, die gleich sind, nur einmal und kennzeichnet die, die sich unterscheiden.

Die Beispiele nutzen zwei Konten, `c2` und `c3`. Nimm deine eigenen Kontonamen; `ccam list` zeigt sie.

## Einrichten

Mach das einmal auf jedem Computer, auf dem herdr oder die Herdr-App läuft, in der Reihenfolge unten. Eine Sitzung außerhalb von herdr und der Herdr-App bleibt unberührt, und es gibt keine Einstellung zum Einschalten.

### Versionen prüfen

Führe das in einer Shell aus:

```sh
ccam --version
herdr status
hc --version
```

- **ccam 0.21.0 oder neuer.** Für herdr reicht 0.20.0. Die Herdr-App braucht 0.21.0. Führe `ccam update` aus, um die neueste Version zu bekommen.
- **herdr 0.9.2 oder neuer.** Ältere Versionen von herdr ignorieren den Wiederherstellungsbefehl. `herdr status` zeigt zwei Versionen, die des Clients und die des laufenden Servers unter `server:`. Maßgeblich ist die des Servers. Nach `herdr update` können beide voneinander abweichen, bis der Server neu startet.
- **Die Herdr-App.** Diese Anleitung wurde mit Herdr-App 0.1.21 und ihrer Engine herdr-core 0.1.23 geprüft. `hc --version` gibt die Version von herdr-core aus.

Du brauchst nur die Zeile für das Programm, das du nutzt.

### Sicherstellen, dass Panes ccam finden

Die Hooks des Plugins führen `ccam hook herdr` aus, und eine Wiederherstellung führt `ccam run …` in einer neuen Shell im Pane aus. Beides setzt voraus, dass `ccam` im `PATH` der Shell liegt, die herdr oder die Herdr-App startet. Öffne ein neues Pane oder Terminal und führe aus:

```sh
command -v ccam
```

Es sollte einen Pfad ausgeben, etwa `/home/you/.local/bin/ccam`. Gibt es nichts aus, ergänze den Ordner, in dem ccam liegt, im `PATH` in der Startdatei deiner Shell, etwa `~/.zshrc` oder `~/.bashrc`. Das Installationsskript legt ccam in `~/.local/bin` ab, `go install` in `~/go/bin`. Öffne danach ein neues Pane: Ein bereits geöffnetes behält seinen alten `PATH`.

In der Herdr-App müssen außerdem `herdr-core` oder `hc` in diesem `PATH` liegen (`command -v hc`). herdr braucht nichts weiter, weil es jedem Pane mitteilt, wo sein eigenes `herdr` liegt.

### Die Plugins installieren

Starte eine Sitzung mit ccam, zum Beispiel `ccam c2`, und installiere die Plugins in Claude Code:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

```sh
/plugin install ccam --marketplace jhyunwoo/ccam
```

- `ccam-herdr` nennt das Konto in der Seitenleiste von herdr oder im Label des Terminals und sendet den Wiederherstellungsbefehl. Es führt `ccam hook herdr` aus, wenn eine Sitzung startet und wenn eine Runde endet.
- `ccam` dient dazu, Arbeit in einem eigenen Fenster an deine anderen Konten abzugeben ([unten](#hand-work-to-your-other-accounts)). Sein Skill sagt Claude Code, wann und wie es das tut. Lass es weg, wenn du nur den Namen und die Wiederherstellung willst.

Installiere sie einmal. Konten, die Erweiterungen über eine Gruppe teilen, wie es die Gruppe `default` tut, laden sie alle ([Claude Code-Plugin](/docs/install#claude-code-plugin)). Welche Konten sie laden, zeigt `ccam ext` in einer Shell:

```console
$ ccam ext
Plugins
                   c2       c3       c4
  ccam-herdr@ccam  default  default  -
  ccam@ccam        default  default  -
```

Ein Gruppenname wie `default` bedeutet, dass das Konto das Plugin aus dieser Gruppe lädt, und `account`, dass es aus dem eigenen Ordner kommt. `-` bedeutet, dass das Konto es nicht lädt: Starte dieses Konto (`ccam c4`) und installiere die Plugins auch dort. `(off)` bedeutet, dass das Plugin installiert, aber ausgeschaltet ist. Schalte es in `/plugin` in einer Sitzung dieses Kontos ein.

Eine Sitzung, die schon lief, als du die Plugins installiert hast, lädt sie womöglich erst nach einem erneuten Start.

### Die Claude Code-Integration von herdr weglassen

herdr hat eine eigene Integration für Claude Code (`herdr integration install claude`). Nutze sie nicht zusammen mit ccam. Sie öffnet Panes ebenfalls wieder, es würden also beide versuchen. Der Befehl von ccam greift zuerst. Ein Pane, das ccam noch nicht gemeldet hat, etwa eines, das noch auf das Ende seiner ersten Runde wartet, fällt aber auf das eigene `claude --resume` von herdr zurück. Das öffnet unter `~/.claude`, womöglich mit dem falschen Konto.

Die Integration ist ein `SessionStart`-Hook, der `herdr-agent-state.sh` ausführt. herdr schreibt ihn in den Claude Code-Ordner der Shell, aus der du sie installierst. Aus einer einfachen Shell ist das `~/.claude`, das nur ein einfaches `claude` liest, sodass sie den Sitzungen von ccam dort nicht schadet. Aus einer Shell in einer ccam-Sitzung, etwa dem Bash-Tool von Claude Code, ist es der Ordner dieses Kontos. Auch `ccam migrate` kopiert den Hook zusammen mit `~/.claude/settings.json`. So findest du ihn in deinen Konten:

```sh
grep -l herdr-agent-state ~/.local/share/ccam/profiles/*/settings.json
```

Jede Datei, die das ausgibt, lädt die Integration. Öffne sie und lösche den Eintrag `SessionStart`, dessen Befehl `herdr-agent-state.sh` ausführt. Wird die Datei über eine Gruppe geteilt, ist der Pfad ein Link nach `~/.local/share/ccam/groups/`, und die Änderung gilt für jedes Konto dieser Gruppe. Das Muster erfasst die Konten, die ccam angelegt hat. Ein Konto, das du mit `ccam import` registriert hast, behält seinen bisherigen Ordner, den `ccam list --json` zeigt.

### Jede Sitzung mit ccam starten

Öffne ein Pane oder ein Terminal und starte Claude Code wie gewohnt mit ccam. In herdr teilt `ctrl+b` und dann `v` oder `-` mit den Standardtasten das Pane, und `ctrl+b` und dann `c` öffnet einen Tab.

```sh
ccam c2
ccam c3 --model opus
ccam "$(ccam pick)"
```

`ccam c2` startet das Konto `c2`. `ccam "$(ccam pick)"` startet das Konto mit dem meisten Spielraum, sodass sich nacheinander geöffnete Panes auf deine Konten verteilen ([Ein Konto für Skripte wählen](/features/pick)).

Nur eine Sitzung, die ccam startet, hat ein Konto. Ein einfaches `claude` gehört nicht zu ccam, und ccam tut dafür nichts. Dazu zählt auch der Claude-Tab im +-Menü der Herdr-App, der ein einfaches `claude` startet. Führe in der Herdr-App `ccam c2` in einem Terminal aus oder öffne einen Tab, der es für dich startet:

```sh
herdr-app do tab.new --name c2 --folder "$PWD" --argv '["ccam","c2"]'
```

Das öffnet einen Tab namens `c2` im aktuellen Ordner, der `ccam c2` ausführt. Bittest du Claude Code, eine weitere Claude Code-Sitzung für dich zu öffnen, tut der Skill des ccam-Plugins dasselbe, sodass die neue Sitzung ein Konto hat.

Starte Claude Code in herdr nicht mit `herdr agent start --kind claude`. Es tippt ein einfaches `claude` ins Pane, die Sitzung hat also kein Konto, und ccam setzt dafür weder einen Namen in der Seitenleiste noch einen Wiederherstellungsbefehl.

### Prüfen, ob es funktioniert

Starte `ccam c2` in einem Pane oder Terminal, sende einen Prompt und warte auf die Antwort.

- **In herdr** ändert sich der Name des Panes in der Seitenleiste von `claude` zu `claude · c2`.
- **In der Herdr-App** führst du in diesem Terminal `hc get $HC_TERMINAL_ID` aus. Tippe vorher `!`, um es aus dem Prompt von Claude Code auszuführen. Die Ausgabe sollte unter `labels` den Eintrag `"ccam.account":"c2"` enthalten. Außerdem sollte `"keep":true` darin stehen, das ein Terminal braucht, um nach einem Neustart zurückzukommen ([unten](#get-the-conversation-back-after-a-restart)).

Um eine Wiederherstellung in herdr auszuprobieren, beende den Server mit `herdr server stop` und führe `herdr` erneut aus. Das beendet jedes Programm in jedem Pane von herdr, tu es also nur, wenn dort nichts anderes läuft. Das Pane sollte als `ccam run c2 --resume …` im selben Gespräch wieder öffnen. Das Trennen mit `ctrl+b` und dann `q` beendet nichts und braucht daher keine Wiederherstellung. herdr öffnet Agent-Panes wieder, es sei denn, `~/.config/herdr/config.toml` schaltet das aus:

```toml
[session]
resume_agents_on_restore = false
```

Entferne diese Zeile, falls du sie hast. Die Herdr-App stellt beim nächsten Neustart ihrer Engine oder des Computers wieder her.

Fehlt etwas, siehe [Probleme und Lösungen](#problems-and-fixes).

## Sehen, welches Konto eine Sitzung nutzt

**In herdr** ändert sich der Name des Panes in der Seitenleiste innerhalb weniger Sekunden von `claude` zu `claude · c2`. Es ist derselbe Text, den ccam in den Terminaltitel schreibt. herdr entfernt den Namen, wenn Claude Code beendet wird.

**In der Herdr-App** bekommt das Terminal ein Label, `ccam.account=c2`. Führe das im Terminal aus, um es zu sehen:

```sh
hc get $HC_TERMINAL_ID
```

Die Seitenleiste der App zeigt für deine eigene Sitzung weiterhin den Tab-Namen oder den Titel von Claude Code, weil die App kein Feld hat, in das ein Programm dort einen Kontonamen schreiben kann. Das Konto steht in den Hilfszeilen der Agenten ([unten](#hand-work-to-your-other-accounts)). Macht die Sitzung mit einem anderen Konto weiter, zum Beispiel an einem Nutzungslimit, ändert sich das Label mit.

## Das Gespräch nach einem Neustart zurückbekommen

Nach dem Ende einer Runde teilt ccam herdr oder der Herdr-App mit, wie sich die Sitzung wieder öffnen lässt. Beim Neustart führt das Programm diesen Befehl im Ordner der Sitzung aus:

```console
ccam run c2 --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

Das Gespräch öffnet sich als `c2`, und du bist wieder da, wo du warst.

- **In herdr** passiert das, wenn herdr neu startet. Jedes Pane, das ccam gemeldet hat, öffnet sich mit seinem Befehl wieder.
- **In der Herdr-App** passiert das, wenn die Engine der App neu startet oder der Computer neu hochfährt, und nur bei einem Terminal, das beibehalten wird. Ein beibehaltenes Terminal, das ccam nicht gemeldet hat, öffnet sich als leere Shell in seinem Ordner wieder. Ein Terminal, das nicht beibehalten wird, wird nicht wiederhergestellt.

Terminals, die du im Fenster der App öffnest, werden beibehalten. Eines, das auf anderem Weg geöffnet wurde, etwa aus der mobilen App, vielleicht nicht. `hc get $HC_TERMINAL_ID` zeigt, ob ein Terminal beibehalten wird, und das hier schaltet es ein:

```sh
hc keep $HC_TERMINAL_ID
```

### Was eine Wiederherstellung zurückbringt

Die Sitzung kommt so zurück, wie sie war:

- **Berechtigungsmodus und Effort-Stufe.** Der Modus, in dem die Sitzung am Ende der Runde war, auch ein Modus, den du mit Shift+Tab gewechselt hast, und ihre Effort-Stufe. `default` wird ebenfalls ausgeschrieben, damit die Einstellung `permissions.defaultMode` des Kontos der wiederhergestellten Sitzung keinen anderen Modus gibt.
- **Startoptionen, die `--resume` nicht zurückbringt.** Die Optionen, die du beim Start der Sitzung angegeben hast, etwa `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` sowie die Optionen für Tools und System-Prompt. Der Prompt, `--worktree` und die Optionen, die ein Gespräch auswählen, fehlen im Befehl. Die geteilten MCP-Server brauchen keine Option im Befehl, weil `ccam run` sie wieder ergänzt.
- **`--no-auto-switch`.** Eine Sitzung, die du damit gestartet hast, bleibt auch nach der Wiederherstellung [in ihrem Konto](/features/auto-switch#keep-one-session-on-its-account).
- **Bypass nur, wenn die Sitzung ihn aktivieren konnte.** Er kommt zurück, wenn die Sitzung im Modus `bypassPermissions` gestartet wurde (`--dangerously-skip-permissions` oder `--permission-mode bypassPermissions`) oder mit `--allow-dangerously-skip-permissions`. Eine Sitzung, die ohne diese Optionen gestartet wurde, wird ohne Bypass wiederhergestellt, was auch immer die Gesprächsdatei sagt. ccam liest das aus den Startoptionen des Claude Code-Prozesses selbst, nicht aus der Eingabe des Hooks, seinen Umgebungsvariablen oder der Gesprächsdatei. Ein Befehl in der Sitzung könnte sie fälschen oder ändern.
- **Unter Windows kommt weniger zurück.** ccam kann dort die Startoptionen eines anderen Prozesses nicht lesen, daher enthält der Befehl den Berechtigungsmodus und die Effort-Stufe, aber keine Startoptionen und nie Bypass. Die Herdr-App unter Windows bekommt das Label und keine Wiederherstellung.

ccam baut den Befehl so, wie es das bei einem Wechsel zu einem anderen Konto tut (`relay`, `auto_switch`), sodass eine Wiederherstellung und ein Wechsel dieselben Optionen gleich behandeln. Verstößt eine Option gegen die Grenzen für einen Wiederherstellungsbefehl (ein `'` in einem System-Prompt in herdr oder mehr als 64 Argumente in einem von beiden), behält der Befehl nur Modus, Effort-Stufe und `--no-auto-switch`.

## Arbeit an deine anderen Konten abgeben

Aus einer Claude Code-Sitzung in herdr oder der Herdr-App führt `ccam agent --pane "<task>"` die Aufgabe als interaktive Claude Code-Sitzung in einem eigenen Fenster aus, mit einem deiner Konten. Es kann auch das Konto der Sitzung selbst sein. Du siehst dem Agenten bei der Arbeit zu, beantwortest seine Berechtigungsabfragen, und seine Antwort geht an deine Sitzung zurück.

Diesen Befehl tippst du selten selbst. Ist das Plugin `ccam` installiert, bitte Claude Code in normalen Worten darum, zum Beispiel: „Prüfe diese Änderung mit einem meiner anderen Konten, und lass mich zusehen“. Der Skill des Plugins bringt Claude Code dazu, den Agenten mit `--pane` zu starten, in herdr wie in der Herdr-App. `/ccam:agent-driven-development` tut das für jede Aufgabe eines Plans. Das Plugin `ccam-herdr` brauchst du dafür nicht.

**In herdr** öffnet sich der Agent in einem neuen Pane neben deinem, ohne den Fokus zu übernehmen. Die Seitenleiste nennt es `claude · c3 · agent`. herdr zeigt eine Benachrichtigung, wenn der Agent auf dich wartet. Das Pane bleibt offen, wenn der Agent fertig ist, und eine Folgeaufgabe kann es wiederverwenden.

**In der Herdr-App** öffnet sich der Agent in einem Hilfsterminal unter deiner Sitzung. Die Seitenleiste zeigt es als Zeile, die nach dem Konto benannt ist, `c3`. Ist schon ein Terminal mit diesem Namen offen, heißt die Zeile `c3-2`.

- Klicke auf die Zeile, um zu sehen, was der Agent tut, und um seine Berechtigungsabfragen zu beantworten.
- Wartet er auf dich, weist die App an seinem Tab und seinem Space darauf hin, dass du gebraucht wirst.
- Hat er geantwortet, beendet ccam ihn und entfernt das Terminal, sodass die Zeile verschwindet. Deine Sitzung bekommt die Antwort.
- An einem Nutzungslimit macht der Agent mit einem anderen Konto in einem neuen Terminal weiter, und ccam entfernt das alte.
- Schlägt der Lauf fehl oder brichst du ihn ab, bleibt das Terminal, damit du es mit `hc read <terminal>` lesen kannst.
- Eine Folgeaufgabe mit `--resume` öffnet ein neues Terminal.

Deine Sitzung sieht in der Herdr-App diese Zeilen:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as c3 in Herdr terminal t5k; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in Herdr terminal t5k is waiting for you
The change drops the last token of every line …
ccam: agent finished as c3; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

Die zweite Zeile erscheint, wenn der Agent wegen einer Berechtigungsabfrage anhält. In herdr nennen diese beiden Zeilen das Pane statt des Terminals: `ccam: agent runs as c3 in herdr pane w1:p4; session …` und `ccam: the agent in pane w1:p4 is waiting for you`.

Bittest du Claude Code, eine weitere Claude Code-Sitzung zu starten, startet es sie über ccam und nicht mit `hc run … claude`, sodass der Agent ein Konto und die Grenzen bekommt, die ccam setzt. In der Herdr-App fasst ccam nur Terminals an, die es selbst geöffnet hat. Es hält die Engine der App nie an und startet sie nie neu. [In herdr](/features/agent#in-herdr) beschreibt ausführlich, wie `--pane` funktioniert.

## Einschränkungen

- **Bevor die erste Runde endet.** Claude Code schreibt die Gesprächsdatei nach deinem ersten Prompt, und ein Gespräch, das nicht existiert, lässt sich nicht fortsetzen. Ein Neustart davor stellt die Sitzung nicht wieder her. Das Label des Kontos oder der Name in der Seitenleiste ist schon da.
- **Direkt nach `/clear`.** Die neue Sitzung hat noch keine Gesprächsdatei, daher bleibt der frühere Wiederherstellungsbefehl, bis die nächste Runde endet. Ein Neustart dazwischen öffnet das Gespräch von vor `/clear`.
- **`claude -w`-Sitzungen.** Claude Code legt das Gespräch unter dem Worktree ab, und der Wiederherstellungsbefehl läuft im Ordner der Sitzung, sodass `--resume` es womöglich nicht findet. Die Option `--worktree` wird nicht übernommen.
- **Ein Pane, in dem Claude Code schon einmal beendet wurde (herdr).** herdr verwirft unter Umständen den Namen für die Seitenleiste, der beim Start einer neuen Sitzung in einem solchen Pane gesendet wird. Der Name erscheint, nachdem die erste Runde endet.
- **Eine Sitzung, die mit `--resume` oder `--continue` geöffnet wurde (herdr).** ccam sendet den Befehl beim Start, aber herdr hat Claude Code womöglich noch nicht bemerkt und lehnt ihn ab. Das Ende der ersten Runde sendet ihn erneut. Ein Neustart davor stellt das Pane nicht wieder her.
- **Ältere herdr-Versionen.** Vor 0.9.2 ignoriert herdr den Wiederherstellungsbefehl.
- **Ein Terminal, das entstand, bevor die Herdr-App Terminals ein Token gab.** Ein solches Terminal bekommt das Label, aber ccam kann keinen Wiederherstellungseintrag dafür signieren. Öffne ein neues Terminal.
- **Ein anderer Absender von Wiederherstellungseinträgen (Herdr-App).** Fängt Claude Code oder ein anderes Programm an, für dieselbe Sitzung einen eigenen Wiederherstellungseintrag zu senden, gilt der neueste. ccam sendet nach jeder Runde einen, sodass meist der von ccam bleibt.

Das entspricht der Dokumentation und dem Quellcode von herdr 0.9.5 und herdr-core 0.1.23. Beide können ändern, wie sie Meldungen entgegennehmen.

## Probleme und Lösungen

### Bei jedem Sitzungsstart und Rundenende erscheint ein Hook-Fehler

Das Plugin ist neuer als dein ccam, das `ccam hook herdr` noch nicht kennt (`ccam hook --help` zeigt die Hooks deines ccam). Führe `ccam update` aus.

### Die Seitenleiste zeigt weiterhin `claude` (herdr)

Prüfe, ob `echo $HERDR_ENV` im Pane `1` ausgibt, ob du die Sitzung mit `ccam <name>` gestartet hast (ein einfaches `claude` gehört nicht zu ccam) und ob das Konto das Plugin lädt: `ccam ext` listet es auf. In einem Pane, in dem Claude Code schon einmal beendet wurde, erscheint der Name, wenn die erste Runde endet ([Einschränkungen](#limits)).

### Das Terminal hat kein Label `ccam.account` (Herdr-App)

Prüfe, ob `echo $HC_TERMINAL_ID` eine Adresse ausgibt, ob du die Sitzung mit `ccam <name>` gestartet hast und nicht über den Claude-Tab im +-Menü und ob das Konto das Plugin lädt (`ccam ext`). Für das Label müssen `herdr-core` oder `hc` im `PATH` liegen, den Claude Code sieht. Eine Shell, die du per ssh aus einem Terminal der App erreicht hast, hat `HC_TERMINAL_ID`, aber womöglich keines von beiden, und dann tut ccam nichts.

### Nach einem Neustart öffnete sich das Pane mit dem falschen Konto oder gar nicht (herdr)

Das Gespräch hatte noch keine beendete Runde, oder herdr ist älter als 0.9.2, oder `resume_agents_on_restore = false` steht in der Konfiguration von herdr ([oben](#check-that-it-works)), oder die eigene Claude Code-Integration von herdr hat ein Pane wieder geöffnet, das ccam noch nicht gemeldet hatte ([oben](#leave-out-herdr-s-claude-code-integration)). Um von Hand weiterzumachen, führe `ccam c2 --resume` im Ordner des Panes aus.

### Nach einem Neustart ist das Terminal eine leere Shell oder verschwunden (Herdr-App)

Eine leere Shell bedeutet: Das Gespräch hatte noch keine beendete Runde, oder das Terminal entstand, bevor die App Terminals ein Token gab, oder ccam hat die Sitzung nicht gestartet. Ein Terminal, das verschwunden ist, wurde nicht beibehalten: Führe beim nächsten Mal `hc keep $HC_TERMINAL_ID` aus ([oben](#get-the-conversation-back-after-a-restart)). Um von Hand weiterzumachen, führe `ccam c2 --resume` im Ordner aus.

### In der wiederhergestellten Sitzung fehlt eine Option

Der Befehl enthält die Optionen, mit denen der Claude Code-Prozess gestartet wurde. Eine Option, die du später gesetzt hast, etwa mit `/add-dir`, gehört nicht dazu. Ein Befehl, der gegen die Grenzen für einen Wiederherstellungsbefehl verstößt (siehe [Was eine Wiederherstellung zurückbringt](#what-a-restore-brings-back)), behält nur Modus und Effort-Stufe.

### `--pane needs herdr or the Herdr app`

`ccam agent --pane` endet mit Code 2 und dieser Meldung, wenn es nicht aus einer Claude Code-Sitzung in herdr oder der Herdr-App läuft. Starte die Sitzung in einem Pane oder Terminal. In der Herdr-App müssen außerdem `herdr-core` oder `hc` im `PATH` liegen.

### Ein Hilfsterminal blieb offen (Herdr-App)

ccam behält das Terminal eines Agenten, der fehlgeschlagen ist oder den du angehalten hast, damit du siehst, warum. Lies es mit `hc read t5k` und entferne es mit `hc rm t5k`, wenn du fertig bist. Nach einer Antwort oder wenn der Agent an einem Nutzungslimit mit einem anderen Konto weitermacht, entfernt ccam das Terminal selbst.

### ccam konnte den Agenten nicht in einem Terminal starten (Herdr-App)

ccam gibt eine von drei Meldungen aus:

- `herdr-core could not start the agent in a Herdr terminal (…)` oder `the Herdr terminal did not start ccam`. In keinem Terminal lief etwas. ccam entfernt das Terminal, das es geöffnet hat, und führt die Aufgabe stattdessen im Hintergrund aus, wie es `ccam agent` ohne `--pane` tut.
- `the agent's ccam in Herdr terminal t5k failed; see it with: hc read t5k`. ccam ist im Terminal gestartet, aber fehlgeschlagen, bevor Claude Code lief, zum Beispiel weil `claude` nicht gefunden wurde. ccam endet mit `1` und lässt das Terminal stehen, das den Fehler zeigt.
- `herdr-core did not see the agent's Claude Code start in Herdr terminal t5k, so ccam stopped it`. ccam endet mit `1` und lässt das Terminal zum Lesen stehen.

## Was ccam tut

`ccam hook herdr` läuft beim Start einer Sitzung und am Ende jeder Runde. Es bricht ab bei einer Sitzung, vor der niemand sitzt (`claude -p`, Hintergrundsitzungen), bei `ccam agent`-Workern, bei der Runde eines Subagenten und bei einer Sitzung, die ccam nicht gestartet hat.

- **In herdr** führt es `herdr pane report-metadata … --display-agent "claude · c2"` für den Namen aus und, wenn die Gesprächsdatei existiert und zum Konto gehört, `herdr pane report-agent-session … -- ccam run c2 --resume <id> …` für den Wiederherstellungsbefehl.
- **In der Herdr-App** führt es `hc label <terminal> ccam.account=c2` aus und schreibt einen Wiederherstellungseintrag für denselben Befehl in das Terminal von Claude Code. Der Eintrag ist mit dem eigenen Token des Terminals signiert, sodass die App ihn nur von einem Programm in diesem Terminal annimmt.

Jeder Aufruf von `herdr` oder `hc` bekommt 2 Sekunden Zeit, jeder Fehler wird ignoriert, und der Hook gibt nie etwas aus, sodass sich ein fehlendes oder langsames Programm nie als Hook-Fehler zeigt. Er setzt nur den Namen, das Label und den Wiederherstellungsbefehl. Den Zustand, der für Claude Code angezeigt wird (arbeitet, im Leerlauf, blockiert), bestimmen herdr und die App weiter selbst: ccam meldet ihn nie. Wenn Claude Code beendet wird, vergessen beide den Wiederherstellungsbefehl. Ihn in jeder Runde erneut zu senden schadet nicht, und so bekommt eine abgelehnte Meldung einen neuen Versuch.

## Siehe auch

- [Konten wechseln](/features/launch)
- [Subagenten mit anderen Konten: in herdr](/features/agent#in-herdr)
- [Ein Konto für Skripte wählen](/features/pick)
- [Am Limit weitermachen](/features/next)
- [ccam installieren](/docs/install)
