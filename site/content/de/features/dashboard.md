---
title: "Das Dashboard"
description: "ccam öffnet im Terminal ein Dashboard im Vollbild mit Konten, Gruppen, Ordnerregeln, Erweiterungen und Prüfungen. Jede Änderung zeigt zuerst ihren Plan."
updated: 2026-12-30
order: 10
translation: machine
sourceHash: "a910039104e5"
---

Rufst du `ccam` ohne Argumente auf und sind Standardein- und -ausgabe ein Terminal, öffnet sich ein Dashboard im Vollbild. Andernfalls gibt ccam die Liste von `ccam list` aus. Das Dashboard zeigt alle Konten mit ihrer Nutzung und ihren Gruppen und kann, was auch die Befehle können: Claude Code starten, Konten hinzufügen, anmelden, Gruppen ändern, Ordnerregeln festlegen, Hintergrundsitzungen auflisten, prüfen und reparieren. Startest du ein Konto oder verbindest du dich mit einer Hintergrundsitzung, schließt sich das Dashboard. Beim Hinzufügen eines Kontos und bei der Anmeldung gibt es das Terminal kurz ab und kehrt danach zurück.

```console
 ccam v0.14.0 · 3 accounts · 2 groups               ✔ default · ▸ this folder · • running

 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Your Claude accounts and their usage limits; enter launches the selected one.

 All accounts (2 of 3)  5-hour ████░░░░  48%   Weekly ██████░░  70%   Fable ████░░░░  49%
    # Account       5-hour        Weekly        Fable         Last  Groups
   1. personal ✔  ↻  72% 1h 40m    41% 3d 6h     88% 3d 6h    -     default
 ❯ 2. work      ▸•   25% 4h 12m   100% 22m       10% 5d 2h    -     default team
   3. side          ✘ not logged in                           -     no group

 enter to launch · n for most room · r to refresh · a to add · ? for shortcuts
```

Unter den Tab-Namen steht in einem Satz, wofür der aktuelle Tab da ist. In einem breiteren Terminal zeigt der Tab Accounts außerdem die E-Mail-Adresse jedes Kontos. Ist das Terminal etwa 92 Spalten breit oder breiter, siehst du am Ende der Tab-Zeile auf jedem Tab, ob [`auto_switch`](/features/auto-switch) eingeschaltet ist (Linux und macOS; Windows ignoriert die Einstellung); im [Tab Settings](#the-settings-tab) schaltest du sie ein oder aus. Ist es eingeschaltet, listet der Tab Health auf, was dafür noch fehlt: Claude Code 2.1.214 oder neuer und das eingeschaltete ccam-Plugin in jedem Konto, das sich mit einem Claude-Abo anmeldet. Solange [Prioritäten](/docs/account-selection#priority) eingeschaltet sind, steht in der Tab-Zeile außerdem `priority on`, wo Platz ist, und der Tab Accounts hat eine Spalte `Prio` (`-` für keine). Wählt ccam Konten nach einer anderen [Strategie](/docs/account-selection#choosing-by-usage) als der Standardstrategie, nennt die Tab-Zeile sie, wo Platz ist: `by weekly reset`, `by 5-hour reset` oder `by balance`. Ein schmales Terminal lässt zuerst `priority on` weg, dann die Strategie.

Bei jedem Öffnen fragt das Dashboard im Hintergrund bei GitHub nach, ob es ein neueres ccam-Release gibt. Das erste Bild wartet nie auf die Antwort, und ohne Internetverbindung erscheint einfach nichts. Gibt es eines, weist eine Zeile unter dem Titel darauf hin:

```console
 ● ccam 0.10.2 is available (you have 0.10.1) · press U to update
```

`U` fragt zuerst nach und aktualisiert dann genauso wie [`ccam update`](/features/update): ccam prüft das Release anhand seiner SHA-256-Prüfsummen und ersetzt sich in einem Schritt durch die neue Version. Das geöffnete Dashboard läuft danach noch in der alten Version. Beende es also und starte `ccam` neu. Lässt sich das Update hier nicht ausführen, etwa bei einer Kopie von ccam aus dem `.deb`-Paket, zeigt das Dashboard denselben Hinweis wie `ccam update` und behält das Angebot bei.

Das erste Bild zeichnet ccam allein anhand von `config.toml`, und zwar in deutlich unter 100 ms. Die Nutzung erscheint, sobald das jeweilige Konto antwortet. Jedes Limit hat eine eigene Spalte: das 5-Stunden-Fenster, das Wochenfenster für alle Modelle und das eigene Wochenfenster von Fable. `-` heißt, dass das Konto dieses Fenster nicht hat. Jede Spalte zeigt, wie viel Prozent verbraucht sind und wie lange es bis zum Reset des Fensters dauert (`1h 40m`, `3d 6h`). Die Zeit zählt herunter, solange das Dashboard offen ist. Ab etwa 94 Spalten Terminalbreite steht vor dem Prozentwert zusätzlich ein Balken. Ein Prozentwert wird bei 80 % gelb und bei 100 % rot. `↻` markiert ein Konto mit einem ungenutzten Limit-Reset, den `/limit-reset` in Claude Code einlösen kann. Das weiß ccam nur aus dem, was Claude Code bei seinem letzten Lauf im Ordner des Kontos gespeichert hat, und nur, wenn dieser Lauf höchstens drei Tage zurückliegt. Ein Konto ohne die Markierung kann also trotzdem einen Limit-Reset haben, und wie viele es sind, sieht das Dashboard nicht. Schlägt eine Abfrage fehl, erscheinen die zwischengespeicherten Werte abgeblendet. Ein Fenster, das Claude Code als voll gemeldet hat, steht bis zu seinem Reset auf 100 %.

Ein Konto, dessen Zugriffstoken abgelaufen ist, wie es nach ein paar Stunden ohne Nutzung geschieht, zeigt zuerst seine zwischengespeicherten Werte abgeblendet. ccam erneuert das Token währenddessen, so wie [`ccam usage --refresh`](/features/usage#expired-logins), und zeigt dann die aktuellen Werte. Ließ sich das Token nicht erneuern, bleiben die Werte abgeblendet, oder es erscheint ein blasses `⚠ token expired`, wenn es keine gibt. Außerhalb des macOS-Schlüsselbunds erneuert ccam zum Beispiel die Anmeldung eines laufenden Kontos nicht. Liegt dieselbe Anmeldung im Ordner eines anderen Kontos, erneuert ccam sie nur, wenn du `r` drückst, weil die Erneuerung das andere Konto abmeldet. `⚠ login expired` bedeutet, dass das Konto `ccam login` braucht.

Ab zwei Konten zeigt die Zeile über der Tabelle, wie viel der Limits aller Konten verbraucht ist: je Fenster der Mittelwert der Prozentwerte der Konten, die es melden, wobei ein Konto am Limit als 100 % zählt. `All accounts (2 of 3)` heißt, dass ein Konto keine Daten hat (lädt noch, abgemeldet oder ein API-Schlüssel). Fable zählt nur die Konten, die ein Fable-Fenster haben. In einem Terminal, das schmaler als etwa 75 Spalten ist, stehen die Prozentwerte in dieser Zeile ohne Balken, und unter etwa 62 Spalten beginnt sie mit `All (2 of 3)`. Passen nicht alle Konten auf den Bildschirm, bleiben diese Zeile und die Spaltenköpfe über ihnen stehen, und `↑ 2 more` und `↓ 1 more` zählen die Konten außerhalb des sichtbaren Bereichs.

## Tabs

| Tab | Was er zeigt | Tasten |
| --- | --- | --- |
| Accounts | Nummer, Name, E-Mail-Adresse, Nutzung für 5 Stunden, Woche und Fable jeweils mit der Zeit bis zum Reset, letzte Verwendung, Gruppen; `✔` Standardkonto, `▸` Konto dieses Ordners, `•` läuft (auch Claude Code, das ohne ccam gestartet wurde: einfaches `claude`, eine IDE, Hintergrundsitzungen und ihr Daemon), `↻` hat einen ungenutzten Limit-Reset | siehe unten |
| Agents | was [`ccam agents`](/features/agents) auflistet: die Hintergrundsitzungen und offenen Sitzungen aller Konten mit Zustand, Ordner und Startzeit (siehe unten) | `enter` verbinden (wie `ccam attach`), `x` anhalten, `r` neu laden |
| Tokens | die gesendeten und empfangenen Tokens pro Stunde oder pro Tag, aller Konten oder eines einzelnen, als Diagramm und Tabelle (siehe unten) | `d` Stunden oder Tage, `a` nächstes Konto, `↑`/`↓` bewegen, `r` neu zählen |
| Groups | jede Gruppe mit dem, was sie teilt, und ihren Konten, dazu die Konten ohne Gruppe | `enter` bearbeiten, `n` neu, `e` umbenennen, `x` entfernen |
| Folders | die Regeln von [`ccam folder`](/features/folder) und die Regel, die hier gilt, auch wenn du den Ordner über einen symbolischen Link erreicht hast (neue Regeln speichert ccam mit aufgelösten Links) | `n` hier ein Konto verwenden, `enter` ändern, `x` entfernen |
| Extensions | was [`ccam ext`](/features/ext) zeigt: jede Erweiterung einmal mit den Gruppen, aus denen sie kommt, unter `off:` die Konten, in denen ein Plugin nicht eingeschaltet ist, die eigenen Server eines Kontos, die nur für diesen Ordner gelten, `This folder's project` und Probleme, die zu keinem Konto gehören | `r` neu laden |
| Sign-ins | die MCP-Server, bei denen sich jedes Konto noch anmelden muss, mit Anmeldelink und Status (siehe unten) | `enter` Link öffnen, `o` alle wartenden Links öffnen, `p` Weiterleitungs-URL einfügen, `x` überspringen, `r` erneut prüfen |
| Health | was [`ccam doctor`](/features/doctor) meldet, als ein Kasten pro Konto (siehe unten) | `f` ausgewählten Kasten reparieren, `F` alles reparieren (`doctor --fix`), `↑`/`↓` zwischen Kästen wechseln |
| Settings | ob [Prioritäten](/docs/account-selection#priority) eingeschaltet sind, wie Konten [nach Nutzung gewählt](/docs/account-selection#choosing-by-usage) werden und ob [`auto_switch`](/features/auto-switch) eingeschaltet ist (siehe unten) | `↑`/`↓` bewegen, `enter` ein- oder ausschalten oder wählen |

Mit `←`/`→` oder `Tab` wechselst du den Tab, und `?` listet die Tasten des aktuellen Tabs auf. `r` fragt die Nutzung neu ab, ohne den kurzen Cache zu verwenden, erneuert abgelaufene Zugriffstokens und lädt die Tabs Agents, Tokens, Extensions, Sign-ins und Health neu. `q` oder `Esc` beendet das Dashboard. Vor dem Beenden und vor dem Start eines Kontos wartet es noch auf eine bereits gesendete Erneuerung: Der Server hat das Refresh-Token womöglich schon ersetzt, und die gültige Anmeldung steckt dann nur in seiner Antwort.

## Tasten im Tab Accounts

| Taste | Was sie tut |
| --- | --- |
| `Enter` | Claude Code mit dem ausgewählten Konto starten |
| `1`–`9` | Zum Konto mit dieser Nummer springen; für 12 schnell `1` `2` tippen. Starten kann nur `Enter` |
| `↑`/`↓`, `k`/`j` | Auswahl bewegen |
| `n` | Das Konto starten, das [`ccam next --auto`](/features/next) wählen würde ([so wählt es](/docs/account-selection#choosing-by-usage)) |
| `o` | Mit Optionen starten: `--continue`, `--resume`, andere Argumente oder ein Probelauf |
| `u` | Nutzungsdetails: 5-Stunden-, Wochen- und Modellfenster mit ihren Resets, ob das Konto einen ungenutzten Limit-Reset hat und woher die Zahlen kommen |
| `a` | Konto hinzufügen (mit dem Assistenten, siehe unten) |
| `l` | Erneut anmelden |
| `s` | Gruppen des Kontos wählen |
| `d` | Zum Standardkonto machen |
| `f` | Im aktuellen Ordner verwenden |
| `e` | Umbenennen |
| `c` | Kurzbefehl festlegen oder entfernen |
| `p` | [Priorität](/docs/account-selection#priority) festlegen: 1 oder mehr, eine niedrigere Zahl wird zuerst verwendet; leer für keine. Prioritäten zählen nur, solange sie im [Tab Settings](#the-settings-tab) eingeschaltet sind |
| `x` | Entfernen (fragt vorher nach, No ist vorausgewählt) |

## Der Tab Health

Beim Öffnen führt der Tab Health die Prüfungen von [`ccam doctor`](/features/doctor) aus und zeigt dieselbe Ansicht: oben eine Zeile mit einem Zeichen pro Konto, darunter einen Kasten pro Konto. Jede Zeile in einem Kasten steht für einen geprüften Bereich, zuerst `Folder`, `Login` und `Share links`. Das Zeichen davor zeigt das Ergebnis: `✔` in Ordnung, `ℹ` Information, `⚠` Warnung, `✘` Fehler. So siehst du auf einen Blick, welches Konto wo ein Problem hat. Befunde, die zu keinem Konto gehören, landen in einem Kasten `General`.

```console
 ✘ personal   ⚠ work

 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

 4 problems; f repairs the selected box, F all of them (ccam doctor --fix).
```

Mit `↑`/`↓` springst du von Kasten zu Kasten. Der ausgewählte Kasten hat einen Rahmen in der Akzentfarbe. `f` repariert nur den ausgewählten Kasten, so wie `ccam doctor --fix` es tun würde: im Kasten eines Kontos nur dieses Konto, im Kasten `General` die Befunde, die zu keinem Konto gehören (Plugin-Pfade und Kurzbefehle). Alle anderen Konten prüft ccam nur neu. Vorher fragt ccam nach (``Like `ccam doctor --fix`: missing links and group folders are made, and a real file where a link belongs is backed up first; where the group has its own copy, the account then sees the group's. Nothing is lost.``). In einem Kasten, in dem es nichts zu reparieren gibt, steht nur `nothing to repair in <name>`. `F` repariert alles auf einmal wie `ccam doctor --fix`, und `r` prüft erneut.

## Der Tab Agents

Der Tab Agents zeigt dasselbe wie [`ccam agents`](/features/agents): die Hintergrundsitzungen und offenen Sitzungen aller Konten, jeweils mit dem Konto, zu dem sie gehören. Dazu fragt er das Claude Code aller Konten gleichzeitig ab (`claude agents --json`, jeweils mit einem Timeout von 15 Sekunden), und zwar beim ersten Öffnen des Tabs, bei `r`, nach dem Anhalten einer Sitzung und nach einer Änderung an der Konfiguration. Bis alle geantwortet haben, steht dort `Asking every account's Claude Code for its sessions…`.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Background agents and open sessions of every account; enter attaches to one.

    Account   ID        Name   State          Folder      Started
 ❯  work      -         -      open (busy)    ~/code/web  now
    personal  49ec0028  probe  blocked, idle  ~/code/app  12m

 ✘ lab: could not list its sessions: exit status 1 'claude agents --json' is
   not available in this environment.

 enter to attach · x to stop · r to reload · ? for shortcuts
```

`State` zeigt wie bei `ccam agents` den Zustand einer Hintergrundsitzung und was ihr Prozess gerade tut, bei einer interaktiven Sitzung `open`. Lässt sich ein Konto nicht abfragen, steht unter der Liste eine `✘`-Zeile mit der Meldung von Claude Code, wie oben bei `lab`, dessen Agent-Ansicht ausgeschaltet ist. Beendete Hintergrundsitzungen fehlen in der Liste (`ccam agents --all` zeigt sie an). Haben alle Konten geantwortet und keines hat eine Sitzung, meldet der Tab ``No sessions. Start one in the background with `ccam <account> --bg "…"`.`` In einem schmalen Terminal blendet der Tab zuerst `Started` aus, dann `Name`, dann `Folder`, und lange Ordnerpfade kürzt er von links.

`Enter` auf einer Hintergrundsitzung schließt das Dashboard und öffnet die Sitzung in diesem Terminal mit ihrem Konto, so wie `ccam attach <id>`. Das Dashboard kommt danach nicht zurück (in Claude Code führt `←` zur Agent-Ansicht und `Ctrl+Z` zur Shell). Eine offene Sitzung hat keine ID, deshalb melden `Enter` und `x` dort nur, dass sie eine Hintergrundsitzung brauchen. `x` fragt vorher nach, `No, keep it` ist vorausgewählt: ``It runs as personal. Like `ccam personal stop 49ec0028`, Claude Code stops it and keeps its conversation, which `ccam attach 49ec0028` opens again.`` Bestätigst du, führt ccam `claude stop <id>` mit diesem Konto aus, meldet ``49ec0028 (personal) stopped; `ccam attach 49ec0028` opens it again`` oder den Grund, warum es nicht geklappt hat, und liest die Liste neu ein.

## Der Tab Tokens

Der Tab Tokens zeigt, wie viele Tokens die Konten in jeder Stunde verbraucht haben und was sie zu API-Preisen kosten. So siehst du, wann gearbeitet wurde und wie sich das über die Tage verändert. Er zählt dieselben Anfragen wie [`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens), aus den Gesprächen auf diesem Computer: nicht claude.ai und auch nicht dieselben Konten auf einem anderen Computer.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Tokens sent and received per hour on this computer; cost at API list prices.

 Tokens per hour · all accounts · 24h 1.0B ($1,046) · 7d 6.7B ($5,180) · counted at 14:30

 246.5M │          █
        │          █▂                 ▂     ▆                                             ▁
        │    ▁▆    ██                 █▂  ▁ █                  ▄ ▁▅▅ ▂                   ▄█
        │    ███ ▄▅██▆   ▇            ██ ▇████               ▁▂█ ███▄█   ▁           ▃▅▁ ██
        │   ▂███▅█████▄ ▅█▇         ▃▇██▅█████▅ ▆▇█         ▃███▆█████▅ ▇█▅         ▄███▇██
      0 └─────────────────────────────────────────────────────────────────────────────────▲
                12:00       12-27       12:00       12-28       12:00       12-29

    Hour          Tokens       Cost     Sent  Received  From cache  Requests
 ❯  12-29 14:00   155.2M    $181.06   154.4M    878.4k         89%       460
    12-29 13:00   122.3M    $161.37   121.6M    683.2k         87%       362
    12-29 12:00    41.1M     $94.98    40.9M    195.2k         74%       120
   ↓ 141 more

 d for days · a for one account · r to count again · ? for shortcuts
```

Die neueste Stunde steht im Diagramm rechts und in der Tabelle oben, und `▲` markiert die ausgewählte. `Tokens` ist `Sent` plus `Received`. `Cost` ist, was sie in US-Dollar zu den Listenpreisen der Claude API kosten, eine Schätzung zum Vergleichen: Ein Abo wird danach nicht abgerechnet. `Sent` ist alles, was eine Anfrage mitschickt: neue Eingabe, was aus dem Prompt-Cache gelesen und was in ihn geschrieben wird. `From cache` ist der Anteil, der aus ihm gelesen wurde. `d` wechselt zwischen Stunden (die letzten 30 Tage) und Tagen, und `a` wechselt von allen Konten der Reihe nach zu jedem Konto, das Tokens hat. `?` steht für Anfragen, deren Konto sich nirgends ablesen lässt, und für entfernte Konten. In einem Terminal mit weniger als 22 Zeilen erscheint die Tabelle ohne das Diagramm.

Claude Code löscht alte Gespräche, nach 30 Tagen, sofern `cleanupPeriodDays` nichts anderes festlegt. Deshalb bewahrt ccam die Zahlen jeder Stunde in `~/.local/state/ccam/token-hours.json` auf: Zeiten, Kontonamen, Zählwerte und Kosten, nie den Text eines Prompts oder einer Antwort. Beim ersten Öffnen des Tabs liest ccam die letzten 30 Tage, was einige Sekunden dauern kann; danach nur noch, was seitdem dazugekommen ist. Gezählt wird beim Öffnen des Tabs und bei `r`, und nichts läuft im Hintergrund. Öffne den Tab also mindestens alle 30 Tage einmal, damit keine Lücke entsteht.

## Der Tab Sign-ins

Jedes Konto hat seine eigenen Anmeldungen bei MCP-Servern. Ein Server, den fünf Konten laden, braucht also fünf Anmeldungen. Der Tab Sign-ins zeigt sie alle auf einem Bildschirm und startet sie für dich. Beim Öffnen des Tabs und bei `r` führt ccam `claude mcp list` mit allen Konten gleichzeitig im aktuellen Ordner aus, jeweils mit einem Timeout von 60 Sekunden, und behält die Server, die als `Needs authentication` gemeldet werden: die eigenen Server des Kontos, die genehmigten Projektserver des Ordners, Plugin-Server und claude.ai-Konnektoren. Server, die ein Konto nur über eine Gruppe mit dem Standard `mcp_strategy = "flag"` bekommt, fehlen in der Liste. ccam übergibt sie Claude Code erst beim Start einer Sitzung, deshalb sehen `claude mcp list` und `claude mcp login` sie nicht. Gruppenserver, die in die `.claude.json` des Kontos kopiert wurden, mit `mcp_strategy = "sync"` oder für Remote Control, stehen in der Liste ([Teilen von MCP-Servern](/features/mcp#how-it-works)).

Die Zeilen erscheinen unter `Checking 3 accounts…`, sobald das jeweilige Konto antwortet. Haben alle Konten geantwortet, führt ccam für jede Zeile `claude mcp login <server> --no-browser` mit ihrem Konto aus, sechs gleichzeitig. Die übrigen Zeilen zeigen `queued`, bis ein Platz frei wird.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 MCP servers each account still has to sign in to; open the links to sign in.

 ❯  personal  linear                                                          ✓ signed in
    personal  plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 3:41
    side      linear                ✗ the login ended without storing a token
    work      claude.ai Gmail       https://claude.ai/api/organizations/x/m…  open link
              sign in to claude.ai as me@work.example first
    work      plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 4:11

 enter open link · o open all · p paste redirect URL · x skip · r check again
```

Jeder Link ist ein Terminal-Hyperlink, den die meisten Terminals mit Strg+Klick oder Cmd+Klick öffnen. `Enter` öffnet den ausgewählten Link im Browser, `o` fragt nach und öffnet dann alle wartenden Links. Von sich aus öffnet ccam keinen Browser-Tab. Claude Code wartet fünf Minuten auf den Browser, und der Status zählt diese Zeit herunter. Ist sie abgelaufen, startet ccam die Anmeldung neu, und die Zeile bekommt einen neuen Link, solange das Dashboard offen bleibt.

Sobald du im Browser zugestimmt hast, wechselt die Zeile auf `✓ signed in`. ccam erkennt das am Token, das das Konto gespeichert hat, nicht daran, wie die Anmeldung endete. Eine Anmeldung widerruft zuerst das vorhandene Token des Servers. Deshalb startet ccam sie nur für einen Server, für den das Konto noch kein Token hat, und prüft das direkt vor jedem Start noch einmal. Kann ccam die Anmeldungen des Kontos nicht lesen, schlägt die Zeile stattdessen fehl. Hat das Konto schon ein Token für einen Server, bevor ccam überhaupt eine Anmeldung dafür startet, etwa weil sich die Adresse des Servers geändert hat, seit das Token gespeichert wurde, bekommt der Server keinen Link: Seine Zeile zeigt `has a token already; sign in again with /mcp in Claude Code`.

Eine fehlgeschlagene Zeile zeigt `✗` und eine Zeile mit dem Grund. Drei Timeouts hintereinander, jeweils weniger als zweieinhalb Minuten nach dem Start, beenden die Zeile ebenfalls so. `x` überspringt eine Anmeldung bis zur nächsten Prüfung, und `r` prüft alle Konten erneut und startet die fehlgeschlagenen und übersprungenen Zeilen neu.

Ein claude.ai-Konnektor gehört zum Claude-Konto. Konten, die dasselbe Claude-Konto sind, teilen sich deshalb eine Konnektor-Zeile. Sein Link meldet das claude.ai-Konto an, bei dem der Browser in diesem Moment angemeldet ist. Darum nennt die Zeile das richtige Konto (`sign in to claude.ai as me@work.example first`), und `o` lässt Konnektor-Links aus: Öffne jeden einzeln mit `Enter`. ccam kann nicht sehen, wann eine Konnektor-Anmeldung abgeschlossen ist. Der Status wechselt von `open link` zu `opened`, sobald `Enter` den Link geöffnet hat, die nächste Prüfung listet einen angemeldeten Konnektor nicht mehr auf, und der Konnektor funktioniert ab dem nächsten Start von Claude Code.

Auf einem Rechner, den du über SSH erreichst, läuft der Browser auf einem anderen Computer. Nach deiner Zustimmung landet er auf einer Adresse `http://localhost:…/callback?code=…&state=…`, die nicht lädt, und der Tab meldet `On a remote machine, press p and paste the address from the browser after approving.` `p` nimmt diese Adresse entgegen und gibt sie an die wartende Anmeldung weiter. ccam prüft zuerst, ob die Adresse zum aktuellen Link der ausgewählten Zeile gehört. Eine Adresse aus einer anderen Zeile oder von einem abgelaufenen Link weist es mit `this redirect URL belongs to another sign-in or an expired link` zurück. Ein Konnektor hat keine Adresse zum Einfügen.

Die Anmeldungen laufen weiter, während du dir andere Tabs ansiehst. Sie enden, wenn sich das Dashboard schließt, auch dann, wenn es das Terminal abgibt, damit du ein Konto hinzufügen oder dich anmelden kannst. Ein Konto, das sich nicht prüfen ließ, bekommt eine Zeile unter der Liste, etwa `could not check: claude mcp list did not finish within 1m0s`. Braucht nichts eine Anmeldung, meldet der Tab `Every account is signed in to every MCP server it loads.`

## Der Tab Settings

Der Tab Settings fasst die Einstellungen zusammen, die für alle Konten gelten und nicht für ein einzelnes. Mit `↑`/`↓` wechselst du zwischen seinen sechs Zeilen, und `Enter` ändert die Zeile unter dem Cursor. ccam speichert jede Änderung sofort in `config.toml`, und die Statuszeile nennt, was sich geändert hat.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 How ccam chooses accounts and what it does at a usage limit.

 Priority
 ❯ [✔] Use priorities        lowest priority number first (p on Accounts)

 Choose accounts by
   (●) Most room now         the least 5-hour use, then weekly
   ( ) Weekly reset soonest  waste no weekly quota
   ( ) 5-hour reset soonest  waste no 5-hour quota
   ( ) Even weekly use       the most weekly quota left per day

 At a usage limit
   [ ] auto_switch           move a session to another account with room

 enter to change · ↑/↓ to move · ? for shortcuts
```

- `Use priorities` schaltet `use_priority` ein oder aus. Die Nummer eines Kontos legst du mit `p` im Tab Accounts fest, und die Nummern zählen nur, solange diese Zeile eingeschaltet ist ([Priorität](/docs/account-selection#priority)). Die Statuszeile meldet `priority is on: the lowest number with room goes first` oder `priority is off: accounts are chosen by usage alone`.
- Die vier Zeilen unter `Choose accounts by` sind die [Strategien](/docs/account-selection#choosing-by-usage); die markierte wird verwendet. `Enter` auf einer anderen Zeile wählt sie und speichert sie als `auto_strategy`: `Most room now` ist `headroom`, `Weekly reset soonest` ist `expiring-weekly`, `5-hour reset soonest` ist `expiring` und `Even weekly use` ist `balance`. Da `headroom` der Standard ist, entfernt die Wahl von `Most room now` die `auto_strategy` aus der Datei. Die Statuszeile meldet zum Beispiel `accounts are now chosen by weekly reset soonest (expiring-weekly)`. `Enter` auf der markierten Zeile schreibt nichts. Enthält `config.toml` eine `auto_strategy`, die ccam nicht kennt, ist keine Zeile markiert, und die Wahl einer beliebigen Zeile ersetzt sie.
- `auto_switch` schaltet die gleichnamige Einstellung ein oder aus (Linux und macOS). `Enter` schaltet sie sofort aus. Das Einschalten fragt vorher nach, weil ccam dann deine Sitzungen zwischen Konten verschiebt. Ob das zu den Bedingungen von Anthropic passt, entscheidest du ([Details](/features/auto-switch#anthropic-s-terms)). Die Einstellung gilt für Sitzungen, die danach starten. Windows ignoriert sie: Die Zeile ist abgeblendet und zeigt `ignored on Windows`, und `Enter` weist darauf hin und speichert nichts.

## Gruppen ändern

Im Tab Groups öffnet `Enter` den Editor: links die Elemente, rechts die Konten. Mit `Tab` wechselst du die Seite, mit `Space` schaltest du einen Eintrag um. Ein Element, das eines der Konten schon aus einer anderen Gruppe bekommt, ist ausgegraut und mit dem Grund versehen, ebenso ein Konto, das ein Element doppelt bekäme: Jedes Element kann nur aus einer Gruppe kommen. `Enter` zeigt den Plan:

```console
 ──────────────────────────────────────────────────────────────────────────────
  Groups of side

  ● side  +history (group team)
    ⎿  link     projects, history.jsonl: profiles/side → groups/team

  Do you want to apply this plan?
  ❯ 1. Yes
    2. No
```

Weicht eine Datei von der Kopie der Gruppe ab, fragt ccam zuerst, was passieren soll (die Kopie der Gruppe behalten, deine verwenden oder beide zusammenführen). Danach läuft die Änderung im Hintergrund mit demselben Code wie [`ccam group`](/features/share): ccam speichert zuerst die Konfiguration, verschiebt dann der Reihe nach die Daten jedes Kontos und legt die Originale in `.ccam-backup/` ab. Ein Konto, das MCP nicht mehr mit der Gruppe teilt, behält deren Server in seiner `.claude.json`.

Würde eine Änderung die Daten eines laufenden Kontos verschieben, lehnt ccam sie ab und nennt das Konto, auch wenn es erst gestartet wurde, während der Plan offen war. Ist ein Plan veraltet, weil ein anderer ccam-Prozess inzwischen die Gruppen geändert hat, lehnt ccam ihn mit `the groups changed while this plan waited; nothing was moved, make the change again` ab. Solange ein anderer ccam-Prozess die Gruppen ändert, melden eine neue Änderung, das Umbenennen und das Entfernen `another ccam process is changing the groups right now`. Ist eine Änderung auf halbem Weg stehen geblieben, warten diese Aktionen, bis `F` im Tab Health (oder `ccam doctor --fix`) die Änderung abgeschlossen hat.

## Ein Konto hinzufügen

`a` öffnet denselben Assistenten, den `ccam add` in einem Terminal verwendet:

1. Der Name des Kontos.
2. Wie es sich anmeldet: jetzt mit einem Claude-Abo (im Browser), mit einem [API-Schlüssel](/features/api) oder später mit einem Claude-Abo.
3. Bei einem API-Schlüssel: woher ccam den Schlüssel bei jedem Start liest (`env:NAME` oder `command:COMMAND`), der Endpunkt, wie der Schlüssel gesendet wird, und das Modell.
4. Die Gruppen, denen das Konto beitreten soll, wobei `default` schon angehakt ist (gibt es noch keine Gruppen, legst du hier fest, was die Gruppe `default` teilen soll).
5. Ein Kurzbefehl, falls du einen möchtest.
6. Eine Zusammenfassung zum Bestätigen.

`Esc` geht einen Schritt zurück. Im ersten Schritt schließt es den Assistenten.

## Ein Konto entfernen

`x` fragt nach, bevor irgendetwas passiert (No ist vorausgewählt), und erklärt, was das Entfernen bewirkt: `It is logged out first (its login is revoked), then its folder goes to ccam's trash; the groups' shared files stay.` Ein Konto mit API-Schlüssel hat keine Anmeldung, die widerrufen werden müsste, und verwendet ein anderes Konto dieselbe Anmeldung, meldet ccam das Konto nicht ab. Ein importiertes Konto behält seinen Ordner: `It was imported, so its folder /home/me/.claude stays where it is: it leaves its groups first and keeps a copy of what they share, then ccam forgets it.`

## Farben

Die Farben folgen den Farbrollen der Terminaloberfläche von Claude Code, damit ccam daneben nicht wie ein Fremdkörper wirkt. Gruppennamen bekommen eine Farbe, die sich aus dem Namen ergibt. ccam fragt das Terminal nach seiner Hintergrundfarbe und wählt danach ein helles oder dunkles Design. Du kannst das Design auch selbst festlegen, ganz oben in `config.toml`, vor dem ersten `[[group]]`, `[[profile]]` oder `[[folder]]`:

```toml
theme = 'dark'   # auto (default), dark, light, dark-daltonized, light-daltonized, dark-ansi, light-ansi
```

Die `-daltonized`-Designs sind für Menschen mit Rot-Grün-Sehschwäche gedacht, die `-ansi`-Designs verwenden die 16 Farben des Terminals selbst. `NO_COLOR` schaltet die Farben ab.

## Kopieren, was ~/.claude dazubekommen hat

Manche Tools installieren ihre Skills, Plugins, Hooks oder MCP-Server in `~/.claude` und `~/.claude.json`. Dort liest sie einfaches `claude`, die Konten von ccam aber nicht. Bei jedem Öffnen des Dashboards vergleicht ccam im Hintergrund diese Dateien mit dem Stand vom letzten Mal. Würde etwas Neues in die Konten gelangen, fragt es einmal nach, sobald kein anderer Dialog offen ist:

```console
 ──────────────────────────────────────────────────────────────────────────────
  ~/.claude changed

  Since ccam last looked, ~/.claude gained:
    skills/        new: find-skills, review
    settings.json  adds hooks.SessionStart
    MCP servers    new: linear
  Copy them into every account (personal, work, side)?

  ❯ 1. Copy into every account
    2. No, skip these changes
```

- `1` kopiert die Änderungen. Jedes Element geht in die Gruppe, die es teilt, sodass alle ihre Mitglieder es einmal bekommen, und in den Ordner jedes Kontos, das das Element aus keiner Gruppe erhält. Die Statuszeile nennt, welche Konten es bekommen haben.
- `2` vermerkt, was `~/.claude` jetzt enthält, und kopiert nichts: `skipped; ccam asks again when ~/.claude changes`.
- `Esc` schließt den Dialog und vermerkt nichts, sodass das nächste Dashboard wieder fragt.

Beim ersten Mal hat ccam noch keinen Vermerk. Der Dialog heißt dann `Copy from ~/.claude` und listet auf, was `~/.claude` hat und den Konten fehlt. Würde sich nichts ändern, fragt das Dashboard nichts.

Kopiert werden `settings.json`, `keybindings.json`, `CLAUDE.md`, die Ordner `agents`, `commands`, `skills`, `plugins`, `output-styles` und `rules` sowie die MCP-Server auf Benutzerebene aus `~/.claude.json`: die Elemente, die eine [Gruppe](/features/share) teilen kann, ohne Gesprächsverlauf. Was aus `~/.claude` entfernt wurde, löscht ccam nicht, und `hooks/`, `skills/synced/` und Anmelde-Tokens lässt es aus.

- Eine Datei, die ein Konto geändert hat, bleibt unverändert. ccam ersetzt eine Datei nur, solange die Kopie im Konto noch die ist, die ccam zuletzt in `~/.claude` gesehen hat. Sonst endet die Statuszeile mit `1 file differs in the accounts and stays as it is`. `settings.json` und `keybindings.json` werden stattdessen zusammengeführt: Neue Schlüssel kommen hinzu, und die eigenen Werte des Kontos haben Vorrang. Pfade in den Plugin-Registern zeigen auf den Ordner der Gruppe oder des Kontos.
- Ein Plugin-Marketplace (`plugins/marketplaces/<name>`) ist ein einziger Checkout, deshalb aktualisiert ccam ihn ganz oder gar nicht: nur solange das Konto noch alles so hat, wie ccam es zuletzt in `~/.claude` gesehen hat. Hat das Konto eine seiner Dateien geändert, bleibt der ganze Marketplace so, wie das Konto ihn hat. Fehlt dem Konto ein Marketplace, den ccam schon einmal gesehen hat, wird nichts davon kopiert. Ein neuer Marketplace in `~/.claude` erreicht jedes Konto.
- Eine Datei, die ersetzt oder zusammengeführt wird, kopiert ccam zuvor nach `.ccam-backup/<time>/` im Ordner der jeweiligen Gruppe oder des jeweiligen Kontos.
- Die `.claude.json` eines laufenden Kontos schreibt ccam nicht, solange auch Claude Code sie schreiben könnte: Ihre MCP-Server warten, die Statuszeile meldet `MCP servers wait until no session runs in side`, und das nächste Dashboard nach dem Ende der Sitzung fragt erneut.
- `~/.claude` und `~/.claude.json` werden nur gelesen. ccam führt seinen Vermerk in `~/.local/state/ccam/claude-home.json`.

## Sicherheit und Sonderfälle

- Das Dashboard ruft dieselben Funktionen auf wie die Befehle, deshalb gelten alle Regeln: erst ein Plan, dann werden Daten verschoben; keine Änderungen an laufenden Konten; Sicherungen; Anmeldetokens, die ein Konto nie verlassen.
- Das Dashboard selbst hat keinen Probelauf: `ccam --dry-run` ohne Namen gibt aus, wie das Konto dieses Ordners starten würde, und `o` auf einem Konto bietet einen Probelauf für genau diesen einen Start an.
- Bevor Claude Code startet oder sich die Anmeldung öffnet, stellt ccam das Terminal wieder her.
- Ist der Bildschirm für einen Dialog zu klein, fallen zuerst die Zeilen des Tabs weg. Zu lange Zeilen kürzt ccam mit `…`, statt sie umzubrechen. Bei geringer Höhe fallen als Nächstes Leerzeilen und die Tab-Beschreibung weg, damit die Zeile mit den Tastenhinweisen sichtbar bleibt. Unter 40 Spalten oder 8 Zeilen zeigt das Dashboard nur noch `Too small: ccam needs 40x8 (now 36x7)`.
- Drückst du `Ctrl+C`, während eine Änderung, ein Entfernen, ein Update oder eine Reparatur läuft, wartet das Dashboard, bis sie fertig ist. Die Statuszeile meldet dann `ccam quits when it is done.`
- Hat `U` ccam aktualisiert, erscheint das Angebot nicht wieder, wenn das Dashboard nach dem Hinzufügen eines Kontos oder nach einer Anmeldung zurückkehrt.

## Siehe auch

- [Zwischen Konten teilen](/features/share)
- [Konten wechseln](/features/launch)
- [Konten hinzufügen](/features/accounts)
- [Nutzung aller Konten](/features/usage)
