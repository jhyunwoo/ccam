---
title: "Mehrere Claude Code-Konten auf einem Rechner nutzen"
description: "Mehrere Claude Code-Konten parallel betreiben: mit CLAUDE_CONFIG_DIR, von Hand per Shell-Alias oder automatisch mit ccam, und zwischen ihnen wechseln."
updated: 2026-12-05
order: 1
translation: machine
sourceHash: "c43b5d54d15c"
---

Gib jedem Konto einen eigenen Konfigurationsordner. Claude Code liest den Ordner aus der Umgebungsvariable `CLAUDE_CONFIG_DIR`, und jeder Ordner hat seine eigene Anmeldung, eigene Einstellungen und einen eigenen Verlauf. So bleibt jedes Konto angemeldet, und du kannst mehrere gleichzeitig nutzen. Einrichten kannst du das von Hand mit einem Shell-Alias, oder du überlässt es ccam.

## Wie richte ich das von Hand ein?

Genau diesen Weg beschreibt [die Dokumentation von Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Füge für jedes zusätzliche Konto eine Zeile in `~/.bashrc` oder `~/.zshrc` ein:

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

Öffne ein neues Terminal und führe `claude-work` aus. Weil der Ordner neu ist, fordert Claude Code dich zur Anmeldung auf. Ab dann ist `claude` dein erstes Konto und `claude-work` das zweite.

Unter Windows ohne WSL erledigt das eine PowerShell-Funktion in deinem Profil (`notepad $PROFILE`):

```powershell
function claude-work { $env:CLAUDE_CONFIG_DIR = "$HOME\.claude-work"; try { claude @args } finally { Remove-Item Env:CLAUDE_CONFIG_DIR } }
```

## Was fehlt beim Ansatz mit Aliasen?

Für zwei Konten klappt das gut. Ein paar Dinge solltest du aber wissen:

- Jeder Ordner beginnt leer: keine Einstellungen, keine `CLAUDE.md`, keine MCP-Server, keine Agenten oder Skills. Was du brauchst, kopierst oder verlinkst du selbst, und die Kopien hältst du auch selbst synchron.
- Aliase gibt es nur in interaktiven Shells. Skripte, Makefiles und andere Programme sehen sie nicht.
- MCP-Server stehen in `.claude.json`, gleich neben der Anmeldung, und lassen sich deshalb nicht einfach zwischen Ordnern verlinken.
- Gespräche bleiben in dem Konto, in dem sie begonnen haben. In einem anderen Konto kannst du sie nicht fortsetzen.
- Nichts zeigt dir die Nutzung aller Konten auf einmal.

## Kann ich das Konto stattdessen mit /login wechseln?

Ja, wenn du nur ab und zu wechselst. `/login` in Claude Code [wechselt das Konto](https://code.claude.com/docs/en/quickstart) des Ordners, in dem du gerade arbeitest. Dann ist immer nur ein Konto angemeldet: Du meldest dich bei jedem Wechsel neu an und kannst nicht zwei Konten nebeneinander nutzen. Mit getrennten Ordnern hast du beide Probleme nicht.

## Wie richte ich das mit ccam ein?

ccam automatisiert dieselbe Idee und ergänzt, was fehlt:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work --shortcut ccwork
```

Jetzt starten `ccam personal` und `ccam work` die beiden Konten, ebenso `ccwork`, der Kurzbefehl, den du dem Konto work gegeben hast. Weil das echte Programme sind und keine Aliase, funktionieren sie auch in Skripten. Mit `ccam` allein wählst du ein Konto aus einer Liste, und mit `ccam use work` machst du eines zum Standard.

Einstellungen, `CLAUDE.md`, MCP-Server und Erweiterungen sind von Anfang an geteilt. `ccam next --continue` setzt ein Gespräch im anderen Konto fort. Schaltest du den geteilten Gesprächsverlauf ein, arbeiten beide Konten am selben Gespräch statt an einer Kopie. `ccam usage` zeigt die 5-Stunden- und die Wochennutzung aller Konten auf einmal.

Nutzt du schon `~/.claude`, führe `ccam import` aus, statt das Konto noch einmal hinzuzufügen, oder `ccam migrate`, um seine Einstellungen, MCP-Server und Erweiterungen in die geteilte Gruppe `default` zu kopieren.

## Woran erkenne ich, welches Konto läuft?

In Claude Code zeigt `/status`, mit welchem Konto du angemeldet bist. Mit ccam führst du einmal `ccam statusline install` aus. Danach zeigt die Statuszeile ständig den Kontonamen und seine Nutzung, zum Beispiel `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`.

## Funktioniert das unter Windows und WSL?

Claude Code läuft [nativ unter Windows und in WSL](https://code.claude.com/docs/en/setup). `CLAUDE_CONFIG_DIR` funktioniert in beiden Umgebungen. Unter nativem Windows genügen also der Alias oder die PowerShell-Funktion von oben. Auch ccam läuft nativ unter Windows: Installiere es in PowerShell mit `irm https://ccam.dev/install.ps1 | iex` oder in WSL mit dem Befehl für Linux. Kurzbefehle heißen dort `ccwork.exe`, und um Dateien wie `settings.json` zu teilen, brauchst du den Entwicklermodus ([ccam installieren](/docs/install)).

## Fehlerbehebung

**Claude Code fragt jedes Mal nach der Anmeldung.** Beim ersten Start in einem neuen Ordner fragt es immer. Fragt es danach weiter, ist die Anmeldung abgelaufen oder wurde gelöscht: Führe `ccam login work` aus (oder starte den Alias einmal und melde dich an).

**Ein MCP-Server erscheint nur in einem Konto.** Server, die du in einer Sitzung mit `claude mcp add` hinzufügst, gehören zu diesem Konto und ohne `-s user` sogar nur zu diesem Ordner. Mit `ccam mcp import work <server>` holst du einen solchen Server in alle Konten.

**Die Einstellungen unterscheiden sich zwischen den Konten.** `ccam share work` zeigt, was das Konto teilt und über welche Gruppe. `ccam group join default work` zeigt dir, was sich ändern wird, und lässt das Konto danach alles teilen, was `default` teilt. `ccam doctor --fix` repariert kaputte Links und sichert vorher jede Datei, die es ändert.

**Zwei Konten öffnen dasselbe Gespräch.** Arbeite nicht gleichzeitig mit zwei Konten am selben Gespräch. ccam warnt dich, wenn du es versuchst.

## Welchen Weg soll ich wählen?

Für zwei Konten, die nichts teilen, reicht ein Alias. Willst du Einstellungen und MCP-Server teilen, mehr Konten nutzen, die Nutzung auf einen Blick sehen oder Gespräche in einem anderen Konto fortsetzen, nimmt dir ccam die Verwaltungsarbeit ab. Der [Vergleich mit Aliasen](/compare/aliases) stellt die Unterschiede gegenüber, und [ccam und andere Tools zum Kontowechsel](/compare/account-switchers) behandelt Tools, die stattdessen eine einzige Anmeldung austauschen.

Ob du mehr als ein Konto nutzen darfst, hängt von den Bedingungen ab, die für das jeweilige Konto gelten. Lies diese Bedingungen, bevor du anfängst.

**Team- und Enterprise-Plätze.** Die automatische Kontoauswahl (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, `n` im Dashboard und, sobald du es einschaltest, [`auto_switch`](/features/auto-switch)) wechselt auch zwischen Plätzen derselben Claude Team- oder Enterprise-Organisation. Das kann gegen die Bedingungen von Anthropic verstoßen. Lies die [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) und kläre das mit deiner Organisation und mit Anthropic, bevor du dich darauf verlässt.
