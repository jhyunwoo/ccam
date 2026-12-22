---
title: "Skills und Plugins"
metaTitle: "Skills und Plugins von ccam für Claude Code"
description: "Installiere die Claude Code-Plugins von ccam und sieh, was jeder Skill und Befehl tut, wann du ihn brauchst und was du zu Claude sagst, um ihn zu starten."
updated: 2026-12-22
order: 7
translation: machine
sourceHash: "834faec1b4ae"
---

`ccam` ist ein Befehl, den du in einem Terminal eingibst. Seine Plugins bringen ihn in Claude Code, sodass du in einfachen Worten fragen kannst: „Welches Konto hat noch Spielraum?“, „Nutze meine anderen Konten dafür“, „Warum fehlt dieser Skill hier?“ Claude führt dann den passenden `ccam`-Befehl für dich aus.

Es gibt drei Plugins. Die meisten brauchen nur das erste.

| Plugin | Wofür es da ist | Was es hinzufügt |
| --- | --- | --- |
| `ccam` | Mit deinen Konten aus Claude Code heraus arbeiten | der `ccam`-Skill, `/ccam:usage`, `/ccam:switch`, `/ccam:ext`, `/ccam:agent-driven-development` und eine Benachrichtigung bei einem Nutzungslimit |
| `ccam-agents` | Die Agenten beobachten, die für deine Sitzung arbeiten | ein Bereich neben dem Gespräch, `/ccam-agents` |
| `ccam-herdr` | ccam in herdr oder der Herdr-App nutzen | Kontonamen in der Seitenleiste von herdr und an den Terminals der Herdr-App, Gespräche, die nach einem Neustart zurückkommen |

Ein Skill ist eine Sammlung von Anweisungen, die Claude liest, wenn deine Anfrage dazu passt. Du musst dir seinen Namen also nicht merken. Was mit `/` beginnt, tippst du selbst. Claude kann `/ccam:usage`, `/ccam:ext` und `/ccam:agent-driven-development` auch von sich aus starten, wenn deine Anfrage passt. `/ccam:switch` läuft nur, wenn du es selbst eingibst.

## Was brauche ich?

| Du willst | Nimm |
| --- | --- |
| sehen, welches Konto Spielraum hat | [`/ccam:usage`](#ccam-usage-see-every-account-s-usage) oder frag Claude |
| dieses Gespräch auf einem anderen Konto fortsetzen | [`/ccam:switch`](#ccam-switch-continue-on-another-account) |
| Teile einer großen Aufgabe von deinen anderen Konten erledigen lassen | [der `ccam`-Skill](#the-ccam-skill-ask-in-plain-words): „Nutze meine anderen Konten dafür“ |
| einen geschriebenen Plan abarbeiten, mit einem Review nach jeder Aufgabe | [`/ccam:agent-driven-development`](#ccam-agent-driven-development-carry-out-a-plan) |
| herausfinden, warum in einem Konto ein Skill oder MCP-Server fehlt | [`/ccam:ext`](#ccam-ext-find-out-what-is-missing) |
| sehen, welche Agenten laufen und mit welchem Konto | [`ccam-agents`](#the-ccam-agents-plugin-watch-the-agents) |
| deine Konten in herdr oder der Herdr-App auseinanderhalten | [`ccam-herdr`](#the-ccam-herdr-plugin-names-and-restores) |

## Die Plugins installieren

Du brauchst zuerst ccam selbst ([ccam installieren](/docs/install)), und `ccam` muss im `PATH` liegen, den Claude Code sieht. Die folgenden Befehle brauchen Claude Code 2.1.292 oder neuer; `claude update` holt die neueste Version.

### 1. Installieren

Starte Claude Code mit ccam, zum Beispiel mit `ccam work`, und gib an dessen Prompt Folgendes ein:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Die anderen beiden installierst du nur, wenn du sie willst:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

```text
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Du kannst auch aus einer Shell installieren. ccam reicht alles nach dem Kontonamen an Claude Code weiter:

```sh
ccam work plugin install ccam --marketplace jhyunwoo/ccam
```

Eine Sitzung, die schon offen war, lädt das Plugin womöglich erst, wenn du sie neu startest.

### 2. Prüfen, welche Konten es haben

Konten, die Erweiterungen und `settings.json` über eine Gruppe teilen, wie es die Gruppe `default` tut, laden alle ein Plugin, das du einmal installiert hast. `ccam ext` zeigt, wer es hat:

```console
$ ccam ext
Plugins
             personal  work     side
  ccam@ccam  default   default  -
```

`default` heißt, dass das Konto das Plugin aus dieser Gruppe bekommt, und `account`, dass es im eigenen Ordner des Kontos liegt. `-` heißt, dass das Konto das Plugin nicht hat: Starte dieses Konto (`ccam side`) und installiere es dort ebenfalls. `(off)` heißt, dass es installiert, aber ausgeschaltet ist; schalte es mit `/plugin` in einer Sitzung dieses Kontos wieder ein.

### 3. Aktualisieren oder entfernen

Für eine neue Version gib `/plugin` ein, öffne das Plugin auf dem Tab **Installed** und wähle **Update now**. Oder führe in einer Shell aus:

```sh
ccam work plugin update ccam@ccam
```

Die Plugins stammen aus demselben Repository wie ccam, und ein neuer Skill kann eine neue ccam-Option nutzen. Führe deshalb auch `ccam update` aus.

Um ein Plugin zu entfernen, gib das hier in einer Sitzung ein. Willst du es nur eine Weile ausschalten, nimm den Tab **Installed**.

```text
/plugin uninstall ccam@ccam
```

Starte die Sitzung nach einem Update neu. Konten, die das Plugin über eine Gruppe teilen, teilen auch diese Änderungen: Was du in einem von ihnen aktualisierst, ausschaltest oder entfernst, ändert sich für alle.

## Der ccam-Skill: einfach in eigenen Worten fragen

Diesen Skill nutzt du am häufigsten, und du rufst ihn nicht auf. Claude liest ihn, wenn du über deine Konten, ein Nutzungslimit oder parallele Arbeit sprichst. Er bringt Claude bei, welcher `ccam`-Befehl deine Frage beantwortet und welche es dir überlassen muss.

**Einsetzen, wenn**

- du gleich etwas Großes beginnst und wissen willst, welches Konto dafür Spielraum hat;
- eine Aufgabe so groß ist, dass sie das 5-Stunden-Limit dieses Kontos aufbrauchen würde;
- du mehrere unabhängige Aufgaben hast, etwa Tests, die in drei Paketen zu reparieren sind;
- du eine zweite Meinung zu einer Änderung von einem Agenten haben willst, der dein Gespräch nicht kennt;
- ein Skill oder MCP-Server in einem Konto funktioniert, in einem anderen aber nicht.

**Was du sagst**

```text
Which of my accounts has the most room right now?
```

```text
Use my other accounts for this: review internal/api, internal/db and internal/web
separately, then give me one list of problems.
```

```text
Have an agent on another account review my uncommitted changes. It should only read.
```

Bei der zweiten und dritten Anfrage startet Claude Agenten mit [`ccam agent`](/features/agent). Jeder läuft als eines deiner anderen Konten, im selben Ordner und mit demselben Berechtigungsmodus wie deine Sitzung, und seine Nutzung geht auf das Konto dieses Agenten. Claude wartet auf die Antworten und fasst sie zusammen.

**Bevor du Arbeit abgibst**

- **Agenten Änderungen erlauben.** Ein Agent kann dich nicht um Erlaubnis fragen. Im Standard-Berechtigungsmodus kann er lesen, aber keine Dateien ändern und keine Tests ausführen. Soll er das dürfen, stelle deine Sitzung zuerst mit Shift+Tab auf `acceptEdits` oder `auto`. Unter `acceptEdits` führt ein Agent nur die Befehle aus, die deine `permissions.allow`-Regeln erlauben.
- **Wissen, welche Konten helfen können.** ccam nutzt nur Konten derselben Art: Von einem Team- oder Enterprise-Platz aus sind es andere Plätze derselben Organisation, von einem privaten Tarif aus deine anderen privaten Tarife. API-Schlüssel-Konten werden nicht verwendet.
- **Die Bedingungen prüfen.** Arbeit auf einem anderen Platz auszuführen, kann gegen die Bedingungen von Anthropic verstoßen. Lies zuerst die [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts).

Damit Claude das tut, ohne dass du jedes Mal darum bittest, schreib es in deine `CLAUDE.md`:

```markdown
For big tasks, hand independent parts to my other accounts with `ccam agent`.
```

**Gut zu wissen**

- Ein Agent sieht dein Gespräch nicht. Claude schreibt ihm eine Aufgabe, die für sich allein verständlich ist. Je klarer du also sagst, was du willst, desto besser wird das Ergebnis.
- Agenten, die gleichzeitig dieselbe Datei ändern, überschreiben sich gegenseitig. Bitte um Teile, die sich nicht überschneiden.
- In herdr und der Herdr-App öffnet sich jeder Agent in einem eigenen Pane oder Terminal. Dort kannst du seine Berechtigungsabfragen beantworten, und er kann auch mit dem Konto laufen, das du gerade nutzt.
- Arbeit abzugeben kostet selbst etwas Zeit und Nutzung. Bei einer kleinen Aufgabe lass Claude sie direkt erledigen.
- Befehle, die anmelden oder Dateien verschieben, wie `ccam add`, `ccam login` oder `ccam migrate`, lässt der Skill Claude nur vorschlagen, statt sie auszuführen. Außerdem sagt er Claude, den [automatischen Kontowechsel](/features/auto-switch) nie für dich einzuschalten.

## /ccam:usage: die Nutzung aller Konten sehen

Claude fragt die 5-Stunden- und die Wochennutzung aller deiner Konten ab und sagt dir in ein bis zwei Sätzen, welches Konto den meisten Spielraum hat, welche nah an einem Limit sind und wann dieses Limit zurückgesetzt wird.

**Einsetzen, wenn** du schnell nachsehen willst, ohne das Gespräch zu verlassen: vor einer langen Aufgabe, bevor du Arbeit an andere Konten abgibst oder wenn Antworten ein Limit erwähnen.

```text
/ccam:usage
```

**Gut zu wissen**

- Die vollständige Tabelle bekommst du, wenn du `! ccam usage` am Prompt von Claude Code eingibst oder `ccam usage` in einer Shell ausführst. Das funktioniert auch am Limit, wenn Claude keine Zusammenfassung mehr schreiben kann.
- Willst du die Zahlen immer im Blick haben, setze sie in die [Statuszeile](/features/usage#usage-in-the-status-line).

## /ccam:switch: auf einem anderen Konto weitermachen

Übergibt dieses Gespräch an ein anderes Konto. Du machst dort weiter, wo du aufgehört hast, mit dem ganzen Gespräch.

**Einsetzen, wenn**

- dieses Konto sein Limit erreicht hat oder gleich erreicht und du nicht auf den Reset warten willst;
- du ein Gespräch mit dem falschen Konto begonnen hast und mit dem richtigen weitermachen willst. Das Original bleibt im ersten Konto, es sei denn, die beiden Konten teilen ihren Verlauf.

```text
/ccam:switch
/ccam:switch side
```

Gib dann `/exit` ein und führe im selben Ordner aus:

```sh
ccam next --continue
```

Hast du kein Konto genannt, nimmt ccam das nächste in der Reihenfolge, auch wenn es fast voll ist. Um zu dem mit dem meisten Spielraum zu wechseln, führe stattdessen aus:

```sh
ccam next --auto --continue
```

**Gut zu wissen**

- Es funktioniert auch am Limit, weil es die Runde beendet, bevor etwas an Claude gesendet wird.
- Nur du kannst es ausführen. Claude kann mit diesem Befehl nicht von selbst das Konto wechseln.
- ccam fragt vorher nach, wenn das genannte Konto außerhalb der Organisation dieses Gesprächs liegt, zum Beispiel ein privater Tarif, während du auf einem Team-Platz arbeitest.
- Mit `relay = true` in `config.toml` erledigt ccam unter Linux und macOS das `/exit` und den zweiten Befehl für dich ([Relay](/features/next#relay)).
- Bei einem sehr langen Gespräch startet `ccam next --continue --brief` ein neues aus einer Zusammenfassung, was das andere Konto viel weniger kostet.

Das Plugin sagt dir außerdem Bescheid, wenn eine Sitzung an einem Limit anhält, in Terminals, die das unterstützen, mit einer Desktop-Benachrichtigung. Siehe [Am Limit weitermachen](/features/next#inside-claude-code).

## /ccam:ext: herausfinden, was fehlt

Claude prüft, welche Skills, Befehle, Plugins, MCP-Server und Hooks jedes Konto lädt und woher jedes davon stammt. Dann sagt es dir, was kaputt ist und welcher Befehl es behebt.

**Einsetzen, wenn**

- ein Skill, Befehl oder MCP-Server in einem Konto funktioniert, in einem anderen aber nicht;
- du gerade etwas installiert hast und wissen willst, welche Konten es bekommen haben;
- ein MCP-Server dich in einem Konto bittet, dich erneut anzumelden.

```text
/ccam:ext
```

**Gut zu wissen**

- Der Befehl schaut nur nach. Die vollständige Liste bekommst du mit `ccam ext` in einer Shell. Um kaputte Links zu reparieren, führe `ccam doctor --fix` aus; um einen Server zu teilen, den ein Konto selbst hinzugefügt hat, führe `ccam mcp import <account> <server>` aus.
- [Erweiterungen untersuchen](/features/ext) erklärt jede Spalte und jedes Problem, das gemeldet werden kann.

## /ccam:agent-driven-development: einen Plan abarbeiten

Arbeitet einen geschriebenen Implementierungsplan Aufgabe für Aufgabe ab und nutzt dafür deine anderen Konten. Für jede Aufgabe schreibt ein Agent den Code, testet und committet ihn, und ein anderer Agent prüft ihn im Review. Wichtige Probleme werden behoben und erneut geprüft, bevor die nächste Aufgabe beginnt, in bis zu fünf Runden. Kleine Probleme und alle, die danach noch offen sind, werden für das Ende vermerkt, wenn ein weiterer Agent den ganzen Branch prüft.

**Einsetzen, wenn**

- du einen Plan mit mehreren Aufgaben hast, die nicht eng voneinander abhängen;
- die Arbeit für das Limit eines Kontos zu lang ist;
- jeder Schritt von einem Agenten geprüft werden soll, der ihn nicht geschrieben hat.

**Etwas anderes passt besser, wenn** es noch keinen Plan gibt (bitte Claude, zuerst einen zu schreiben), die Änderung klein ist oder die Aufgaben so verflochten sind, dass sie in einem Zug erledigt werden müssen. Ein Review nach jeder Aufgabe kostet mehr Nutzung, als alles in einem Gespräch zu erledigen.

**So gehst du vor**

1. Lege einen Plan in einer Datei bereit, in einem Git-Repository mit mindestens einem Commit. Jede Aufgabe braucht eine Überschrift wie `## Task 1: Add the parser`, mit dem englischen Wort `Task`. Du kannst Claude darum bitten: `Write an implementation plan to docs/plan.md, with a heading "## Task N: …" for each task.`
2. Lies den Plan und korrigiere ihn. Danach arbeitet Claude ihn ab, ohne bei jedem Schritt nachzufragen.
3. Stelle den Berechtigungsmodus mit Shift+Tab auf `acceptEdits`, `auto` oder `bypassPermissions`. Agenten bekommen denselben Modus wie deine Sitzung, und im Standardmodus dürfen sie keine Dateien ändern. Unter `acceptEdits` brauchen die Konten außerdem `permissions.allow`-Regeln für deine Test- und Commit-Befehle.
4. Starte es:

```text
/ccam:agent-driven-development docs/plan.md
```

**Gut zu wissen**

- Es arbeitet in einem eigenen Git-Worktree oder auf einem Branch, nicht auf `main`, es sei denn, du stimmst dem zu.
- Es hält an und fragt nach, bevor etwas geschieht, das sich nicht rückgängig machen lässt, die Sicherheit betrifft oder über seinen Branch hinausreicht, etwa ein Merge oder ein Push auf einen geteilten Branch. Auch wenn der Plan zu unklar ist, um ihm zu folgen, fragt es nach. Alles andere entscheidet es selbst. Am Ende listet es diese Entscheidungen auf und fragt, was mit dem Branch geschehen soll.
- Der Fortschritt liegt in `.ccam/add/` in deinem Repository, das Git ignoriert. Um nach einer Pause weiterzumachen, gib im selben Ordner denselben Befehl noch einmal ein.
- Es können dieselben Konten helfen wie beim [`ccam`-Skill](#the-ccam-skill-ask-in-plain-words), und es gelten dieselben Bedingungen.
- Hat kein anderes Konto Spielraum, übernimmt stattdessen der eigene Subagent der Sitzung diesen einen Schritt.
- Es ist einem Skill des superpowers-Plugins (subagent-driven development) nachempfunden. Dieses Plugin brauchst du nicht.

## Das Plugin ccam-agents: die Agenten beobachten

Öffnet neben dem Gespräch einen Bereich, der die Agenten, die für diese Sitzung arbeiten, als Baum zeigt: Agenten auf deinen anderen Konten, jeweils mit dem Konto, als das sie laufen, und die eigenen Subagenten von Claude Code. Jeder hat seinen Status, seine Laufzeit und seine Aufgabe. Die Statuszeile zeigt, wie viele laufen.

**Einsetzen, wenn** du Arbeit an mehrere Agenten gleichzeitig abgibst oder einen Plan abarbeitest und sehen willst, was gerade passiert, ohne Claude zu fragen.

```text
/ccam-agents
```

**Gut zu wissen**

- Der Bereich öffnet sich beim ersten Agenten von selbst, wenn das Terminal mindestens 144 Spalten breit ist. Der Befehl öffnet ihn bei jeder Breite.
- Er braucht eine Claude Code-Version, die Mods unterstützt. Ohne sie gibt `ccam agent --list` die Agenten aus, die auf deinen anderen Konten gelaufen sind.
- [Agenten-Bereich](/docs/install#agents-pane) erklärt die Symbole.

## Das Plugin ccam-herdr: Namen und Wiederherstellung

Für alle, die mehrere Sitzungen nebeneinander in herdr oder der Herdr-App ausführen. Die Seitenleiste von herdr zeigt, mit welchem Konto jede Sitzung läuft. Die Herdr-App speichert das Konto als Label am Terminal, das `hc get $HC_TERMINAL_ID` ausgibt; ihre Seitenleiste zeigt es nicht. Nach einem Neustart kommt eine Sitzung, die mindestens eine Runde abgeschlossen hat, mit demselben Konto im selben Gespräch zurück (nicht in der Herdr-App unter Windows).

**Einsetzen, wenn** du mehrere Konten gleichzeitig in herdr oder der Herdr-App offen hast. Außerhalb dieser beiden Programme tut es nichts.

Es gibt keinen Befehl zum Eintippen: Es wirkt ab der nächsten Sitzung, die du mit `ccam <name>` startest. [herdr und die Herdr-App mit ccam nutzen](/guides/herdr) nennt die nötigen Versionen und eine Prüfung, ob es funktioniert.

## Alles zusammen

**Vor einer großen Aufgabe.** Gib `/ccam:usage` ein. Ist dieses Konto fast voll, starte die Arbeit auf einem anderen (`ccam side`) oder bitte Claude, die Arbeit auf deine anderen Konten zu verteilen.

**Ein Limit mitten in der Arbeit.** Gib `/ccam:switch` ein, dann `/exit`, und führe `ccam next --auto --continue` aus. Soll ccam das alles für dich erledigen, lies zuerst über den [automatischen Kontowechsel](/features/auto-switch), auch was die Bedingungen von Anthropic dazu sagen.

**Ein Feature, das den ganzen Tag dauert.** Bitte Claude um einen Plan, lies ihn und führe dann `/ccam:agent-driven-development` aus. Ist `ccam-agents` installiert, kannst du den Fortschritt im Bereich verfolgen.

**Ein neuer MCP-Server, den nur ein Konto hat.** Gib `/ccam:ext` ein und führe dann den Befehl aus, den Claude vorschlägt.

## Wenn ein Skill nicht reagiert

1. Gib `/` ein und suche in der Liste nach `ccam:`. Steht dort nichts, ist das Plugin nicht geladen: Führe `ccam ext` in einer Shell aus und sieh dir den Teil `Plugins` an.
2. Starte die Sitzung neu. Ein Plugin, das während der Sitzung installiert oder aktualisiert wurde, ist womöglich noch nicht geladen.
3. Gib `! ccam version` am Prompt von Claude Code ein. Wird der Befehl nicht gefunden, füge den Ordner von ccam zu deinem `PATH` hinzu ([ccam installieren](/docs/install)) und starte Claude Code neu.
4. Erledigt Claude die Arbeit selbst, obwohl deine anderen Konten sie übernehmen sollten, sag es beim Namen: „Nutze `ccam agent`“. Du kannst auch `/ccam:ccam` eingeben, damit Claude den Skill liest.
5. Führe `ccam doctor` aus. Es findet kaputte Links, Anmeldungen und Plugin-Pfade.
