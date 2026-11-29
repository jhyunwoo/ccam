---
title: "Geteilte MCP-Server"
description: "Eine Liste von MCP-Servern pro Gruppe mit ccam mcp add, add-json, list, remove und import, per --mcp-config übergeben oder in jedes Konto synchronisiert."
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

Mit `ccam mcp` fügst du einen MCP-Server einmal für alle deine Konten hinzu, und mit `ccam mcp import` teilst du einen Server, den du in einer Sitzung hinzugefügt hast, mit den anderen Konten. Claude Code speichert Benutzer-MCP-Server in `.claude.json`, derselben Datei, die auch die Anmeldung des Kontos enthält. Deshalb lässt sich diese Datei nicht zwischen Konten teilen. ccam hält geteilte Server stattdessen in einer Gruppendatei, `mcp.json`, und übergibt sie beim Start an jedes Konto der Gruppe.

## Verwendung

`ccam mcp list` ändert nichts und akzeptiert `--dry-run`. `add`, `add-json`, `remove` und `import` lehnen die Option ab und ändern nichts. `-h` oder `--help` nach einem dieser Befehle zeigt seine Hilfe.

### Einen Server hinzufügen

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

`ccam mcp add <name> -- <command>` fügt einen lokalen Server (stdio) hinzu: Claude Code führt den Befehl nach `--` mit seinen Argumenten aus. `-e` oder `--env KEY=VALUE` gibt diesem Befehl eine Umgebungsvariable mit und lässt sich mehrfach angeben.

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

`--url` fügt einen entfernten Server hinzu, den Claude Code über das Netzwerk erreicht. `--transport` legt fest, wie: `http` (Standard) oder `sse`. `--header 'Name: value'` sendet bei jeder Anfrage einen HTTP-Header mit, etwa ein Token, und lässt sich mehrfach angeben. `add` braucht entweder einen Befehl nach `--` oder `--url` und bricht sonst mit `a command to run (after --) or --url is required` ab. `--header` gilt nur für `--url`-Server, `--env` nur für Server mit Befehl.

Eine Änderung gilt ab dem nächsten Start jedes Kontos. Laufende Sitzungen behalten die Server, mit denen sie gestartet sind:

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

Fügst du einen Namen hinzu, den die Gruppe schon hat, ersetzt das dessen Definition, und es erscheint `updated` statt `added`. Server erreichen ein Konto nur, wenn es in dieser Gruppe ist und die Gruppe MCP teilt (`ccam group set <group> --add mcp`). Teilt die Gruppe MCP nicht, weist `add` darauf hin.

### Einen Server aus JSON hinzufügen

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

`ccam mcp add-json` akzeptiert dasselbe JSON wie `claude mcp add-json`. Die Definition muss ein Objekt mit `command` oder `url` sein.

### Die Gruppe wählen

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g` oder `--group` legt den Server in eine andere Gruppe. Ohne die Option nehmen `add`, `add-json` und `remove` die Gruppe, über die Konten MCP teilen, falls es genau eine solche gibt, sonst `default`. `import` verwendet immer die Gruppe, über die das Konto MCP teilt, und `list` zeigt jede Gruppe. An beiden ändert `-g` also nichts.

### Server auflisten und entfernen

```sh
ccam mcp list
ccam mcp remove ctx
```

`ccam mcp list` zeigt die Server aller Gruppen:

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

Unter den Gruppen nennt der Befehl jeden Server, der die anderen Konten nicht erreicht:

- `only in account work: pg` für einen Server, den ein Konto nur für sich hinzugefügt hat;
- `only in account side, for /home/me/code/app only: notes` für einen, der nur für einen Ordner hinzugefügt wurde (einfaches `claude mcp add`, siehe unten);
- `account work has its own …, used in its sessions in place of the group's`, wenn ein eigener Server eines Kontos den Namen eines Gruppenservers trägt;
- die `.mcp.json` dieses Ordners mit den Konten, in denen ihre Freigabe noch aussteht (`waiting for approval in`);
- Server, die `in no account, only in ~/.claude.json (plain claude's)` sind, zusammen mit dem Befehl [`ccam migrate --mcp`](/features/migrate), der sie kopiert.

`ccam mcp remove ctx` entfernt den Server aus der Gruppe und aus den Kopien, die Starts für Remote Control in der `.claude.json` der Konten angelegt haben.

### Die eigenen Server eines Kontos teilen

```sh
ccam mcp import work
ccam mcp import work gh --force
```

`ccam mcp import work` verschiebt die Server, die nur `work` hat (auch die nur für einen Ordner), in die Gruppe, über die das Konto MCP teilt, und entfernt sie nach einer Sicherung aus seiner `.claude.json`. Einen Server, dessen Namen die Gruppe schon für eine andere Definition verwendet, überspringt ccam. `--force` ersetzt stattdessen die Definition der Gruppe, nachdem ccam die alte `mcp.json` gesichert hat, und `--keep-local` lässt die Einträge in der `.claude.json` des Kontos stehen ([wie das abläuft](#leaving-and-joining)).

## So funktioniert es

Die beteiligten Dateien:

- `~/.local/share/ccam/groups/<group>/mcp.json`: die geteilten Server, `{"mcpServers": {…}}`, also das Format, das `--mcp-config` liest. ccam schreibt die Datei über eine temporäre Datei und ein Umbenennen, mit Modus `0600`, weil Servereinträge oft API-Schlüssel enthalten, und nur unter der Sperre `<group>/.mcp.json.lock`. So behalten auch zwei gleichzeitig ausgeführte `ccam mcp add`-Befehle beide ihre Server.
- `~/.local/share/ccam/profiles/<name>/.claude.json`: die eigene Datei von Claude Code mit den Servern des Kontos. ccam liest daraus nur den Wert `mcpServers`, indem es gezielt nach diesem einen Schlüssel sucht, und parst beim Start nie die ganze Datei.
- `~/.local/state/ccam/mcp/<name>/`: die Datei `seen`, `sync-stamp` (mit einem Hash jeder Kopie, die ccam geschrieben hat, damit es eine unveränderte Kopie von einer bearbeiteten unterscheiden kann), `sync-checked` (was die Strategie sync zuletzt gesehen hat), `kept` (die Server, die das Konto behalten hat, als es aufgehört hat, MCP zu teilen) und Sicherungen von `.claude.json`.

Es gibt zwei Strategien, festgelegt mit `mcp_strategy` in `~/.config/ccam/config.toml`. Standard ist die Flag-Strategie:

<!-- motion:mcp-flag -->

1. ccam findet die MCP-Gruppe des Kontos und prüft mit einem einzigen `stat`, ob die `mcp.json` der Gruppe existiert, ohne sie zu parsen.
2. ccam setzt `--mcp-config=<path>` direkt hinter `claude`, vor deine eigenen Argumente, sodass dein eigenes `--mcp-config` oder `--strict-mcp-config` zusätzlich gilt.
3. ccam prüft, ob sich die `.claude.json` des Kontos seit dem letzten Start geändert hat, und parst nur dann ihre Server.
4. ccam ersetzt sich durch Claude Code (`exec`).

Das Argument steht direkt hinter `claude`, vor deinen eigenen:

<!-- motion:launch-mcp -->

ccam übergibt den Pfad als ein einziges Argument, `--mcp-config=<path>`, nicht als zwei. `--mcp-config` von Claude Code akzeptiert mehrere Werte, daher würde `claude --mcp-config a.json "prompt"` den Prompt als zweite Konfigurationsdatei lesen und mit `MCP config file not found` fehlschlagen. Die Form mit einem Argument vermeidet das, sodass danach ein Prompt oder Unterbefehl funktioniert. ccam liest den Unterbefehl von Claude Code so aus den Argumenten, wie Claude Code es tut, und überspringt dabei Optionen samt ihren Werten. Wo Claude Code die Option ablehnt, lässt ccam sie weg: bei `remote-control` oder `rc` (siehe unten), bei einem Befehl für Hintergrundsitzungen, der als Erstes steht (`attach`, `logs`, `stop`, `kill`, `respawn`, `rm`), und bei `ccam work mcp list`, `get` und `remove`. Bei diesen dreien nennt ccam die Server der Gruppe stattdessen auf der Standardfehlerausgabe:

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

Jeder andere Unterbefehl und jede Sitzung behält die Option. Claude Code lädt die Server aus `--mcp-config` zusätzlich zu den eigenen des Kontos. Bei gleichem Namen gewinnt der Eintrag in `.claude.json`. Die Flag-Strategie schreibt `.claude.json` nur für Remote Control, wenn ein Konto aufhört, MCP zu teilen, oder wieder damit anfängt ([unten](#leaving-and-joining)), und für `ccam mcp import`.

`claude remote-control` (`rc`) akzeptiert kein `--mcp-config`, und seine Sitzungen lesen Server nur aus `.claude.json`. Bei `ccam work rc` lässt ccam die Option weg und fragt in einem Terminal, ob es die Server der Gruppe mit Sicherung in `.claude.json` kopieren soll, wie es die Strategie `sync` tut. ccam fragt, bis eine Kopie existiert, und danach erst wieder, wenn sich die `mcp.json` der Gruppe ändert oder ein kopierter Server fehlt ([Remote Control](/guides/remote-control#what-ccam-does)). Weil eine solche Kopie bei gleichem Namen über `--mcp-config` gewinnt, aktualisieren `ccam mcp add`, `add-json`, `remove` und `import` die Kopien, die andere Konten der Gruppe haben:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

Die Zeile `✓ Updated` erscheint nur, wenn sich eine Kopie geändert hat. Eine Kopie, die eine ältere ccam-Version angelegt hat, aktualisiert ccam auf dieselbe Weise, ebenso eine Kopie aus `ccam migrate`.

Ein Server, den du in einer Sitzung mit `claude mcp add` hinzufügst, landet nur in der `.claude.json` dieses Kontos. Einfaches `claude mcp add` verwendet den lokalen Geltungsbereich: Claude Code lädt den Server nur für dieses eine Konto in diesem einen Ordner (`-s user` macht ihn für das Konto in jedem Ordner verfügbar). ccam bekommt das nicht mit, wenn es passiert, weil Claude Code den ccam-Prozess bereits ersetzt hat. Deshalb prüft ccam beim nächsten Start. Die Datei `seen` enthält die Änderungszeit von `.claude.json` und die bereits gemeldeten Servernamen. Weicht die Zeit ab, vergleicht ccam die Namen mit der Gruppe und gibt für jeden neuen Server einmal einen Hinweis aus, ohne auf eine Eingabe zu warten, und zwar bei beiden Strategien:

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

Der Hinweis nennt auch einen eigenen Server eines Kontos, der den Namen eines Gruppenservers trägt, denn in den Sitzungen des Kontos gewinnt der Server des Kontos.

Mit `mcp_strategy = "sync"` erscheinen die Server in `claude mcp list` und `/mcp` als gewöhnliche Benutzer-Server, und ccam schreibt sie vor dem Start in die `.claude.json` jedes Kontos:

<!-- motion:mcp-sync -->

1. ccam vergleicht die Änderungszeit der `mcp.json` der Gruppe mit `sync-stamp` und die der `.claude.json` des Kontos mit dem, was es zuletzt gesehen hat. Hat sich keine von beiden geändert, passiert nichts weiter. Andernfalls prüft es zusätzlich, ob jeder Gruppenserver noch in `.claude.json` steht, und stellt eine verschwundene Kopie wieder her (`put back group default's MCP servers that were gone from account work's .claude.json: ctx`).
2. Es holt sich dieselbe Sperre, die auch Claude Code verwendet: den Ordner `.claude.json.lock` neben der Datei, angelegt mit `mkdir`. Es wartet bis zu 2 Sekunden und behandelt eine Sperre, die älter als 10 Sekunden ist, als verwaist, wie es auch die Sperrbibliothek von Claude Code tut.
3. Es sichert die aktuelle `.claude.json` in `backups/` im Zustandsordner und behält die neuesten 5.
4. Es setzt jeden Gruppenserver in `mcpServers`, entfernt Server, die es früher geschrieben hat und die die Gruppe nicht mehr hat, und schreibt die Datei atomar mit ihrem ursprünglichen Modus, aber nur, wenn sich etwas geändert hat. Dabei ändert oder entfernt es nur Kopien, die es selbst geschrieben hat und die seitdem niemand geändert hat. Hat das Konto einen eigenen Server mit demselben Namen wie ein Gruppenserver, behält ccam den Server des Kontos und weist einmal darauf hin: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`.
5. Es speichert den neuen Stempel mit einem Hash jeder Kopie, und Claude Code startet ohne `--mcp-config`.

Läuft eine Sitzung des Kontos, egal wie Claude Code gestartet wurde, überspringt ccam die Synchronisierung mit `ccam: account work is already running, skipping MCP sync`, weil Claude Code `.claude.json` neu schreibt, solange es läuft. Schlägt die Synchronisierung fehl, gibt ccam `ccam: MCP sync failed (launching anyway): …` aus und startet trotzdem.

### Verlassen und Beitreten

Ein Konto, das MCP nicht mehr teilt (`ccam group leave`, `ccam group set --remove mcp`, `ccam group remove --leave`), behält die Server der Gruppe: Der Plan kopiert sie mit Sicherung in seine `.claude.json`, und seine eigenen Server gleichen Namens bleiben, wie sie sind. Mit `--fresh` bekommt es keine, und der Plan listet die Server auf, die nicht mehr geladen werden. Tritt es wieder einer Gruppe bei, die diese Server hat, entfernt ccam die behaltenen Kopien, die niemand geändert hat, damit spätere Änderungen der Gruppe das Konto erreichen.

`ccam mcp import` verschiebt die eigenen Server eines Kontos in seine Gruppe:

<!-- motion:mcp-import -->

ccam liest die Server des Kontos, seine eigenen und die, die es nur für einen Ordner hat, und vergleicht jeden mit dem gleichnamigen Server der Gruppe. Die Reihenfolge der Schlüssel und Leerzeichen spielen dabei keine Rolle. Ein Ordnerserver wird zu einem Gruppenserver für jeden Ordner (`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`). Einen Namen mit zwei verschiedenen Ordnerdefinitionen lehnt ccam ab. Server aus Plugins bietet ccam nicht an, da das Plugin sie mitbringt. Einen Server, den die Gruppe nicht hat oder mit derselben Definition hat, kopiert ccam. Einen abweichenden überspringt es, weil alle anderen Konten die Definition der Gruppe verwenden:

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

Mit `--force` ersetzt ccam den Server der Gruppe und sichert vorher die bisherige `mcp.json` in `.ccam-backup/<time>/mcp.json` im Gruppenordner. Danach entfernt ccam die kopierten Einträge aus der `.claude.json` des Kontos, die eigenen und die des Ordners in einem einzigen Schreibvorgang, unter derselben Sperre und nach einer Sicherung im Zustandsordner. ccam hält die `mcp.json` der Gruppe vom Lesen der Datei an gesperrt, bis diese Einträge entfernt sind, damit niemand den Server zwischendurch aus der Gruppe entfernt. Das ist nötig, weil bei gleichem Namen der Eintrag des Kontos über den der Gruppe gewinnen würde. Mit `--keep-local` bleiben die Einträge in der `.claude.json` des Kontos.

## Sicherheit und Sonderfälle

- **Anmeldungen.** Server, die sich per OAuth anmelden, speichern ihre Tokens in der `.credentials.json` jedes Kontos (`mcpOAuth`), nicht in der Serverliste. Wer einen Server teilt, teilt also nicht dessen Anmeldung. Melde dich in jedem Konto einmal mit `/mcp` an. ccam kopiert nie Anmeldungen, und [`ccam migrate`](/features/migrate) tut es auch nicht: Ein kopiertes Refresh-Token meldet jeden anderen Inhaber ab. [`ccam ext`](/features/ext) und `ccam doctor` nennen die Server, bei denen ein Konto nicht angemeldet ist, ein anderes aber schon, und `ccam next --continue` sagt, welche Anmeldungen dem neuen Konto fehlen. Die Gruppe bekommt nie eine Anmeldedatei.
- **Laufende Konten.** `import` kopiert in die Gruppe, lässt aber die eigenen Einträge eines laufenden Kontos stehen und weist darauf hin. Führe den Befehl nach dem Ende der Sitzung erneut aus. Die Synchronisierung überspringt laufende Konten. Beide erkennen auch Claude Code-Sitzungen, die ohne ccam gestartet wurden.
- **Kopien für Remote Control.** Die Kopie eines laufenden Kontos bleibt unberührt: `Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Mit `mcp_strategy = "sync"` muss nichts aktualisiert werden, weil jeder Start synchronisiert.
- **Beschädigte Dateien.** Ist `.claude.json` kein gültiges JSON, lässt die Synchronisierung die Datei unberührt und meldet den Fehler. Lässt sich die Sperre nicht innerhalb von 2 Sekunden nehmen, meldet ccam `could not lock … (Claude Code is writing the file)`.
- **Konten, die MCP nicht teilen.** `import` lehnt ab und rät dir, das Konto zuerst in eine Gruppe aufzunehmen, die MCP teilt (`ccam group join <group> side`).
- **Gruppennamen.** `-g` akzeptiert nur einen Gruppennamen. Daraus wird ein Ordner unter `groups/`, deshalb lehnt ccam Namen wie `../x` ab.

## Siehe auch

- [Zwischen Konten teilen](/features/share)
- [Eine vorhandene Einrichtung kopieren](/features/migrate)
- [Remote Control mit ccam nutzen](/guides/remote-control)
- [Befehlsreferenz](/docs/commands)
