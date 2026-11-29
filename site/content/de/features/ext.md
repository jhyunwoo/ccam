---
title: "Erweiterungen untersuchen"
description: "ccam ext zeigt, welche Skills, Befehle, Plugins, MCP-Server und Hooks jedes Konto lädt, woher sie stammen und was nicht funktioniert."
updated: 2026-11-29
order: 16
translation: machine
sourceHash: "9f5705204b5f"
---

`ccam ext` beantwortet die Frage: „Warum funktioniert dieser Skill (oder MCP-Server) im einen Konto, im anderen aber nicht?“ Der Befehl zeigt für jedes Konto, welche Erweiterungen Claude Code lädt und woher jede stammt: aus einer Gruppe, aus dem eigenen Ordner des Kontos oder aus dem Projekt, in dem du gerade bist. Unter der Tabelle führt er auf, was verhindert, dass eine Erweiterung so geladen wird, wie du es erwartest. Dabei ändert er nichts.

## Verwendung

```sh
ccam ext
ccam ext work
```

`ccam ext` zeigt alle Konten nebeneinander, `ccam ext work` nur das Konto `work` (über Namen oder Nummer):

```console
$ ccam ext
Skills
          personal   work
  half    account !  -
  review  -          default

Commands
          personal  work
  deploy  default   default

MCP servers
       personal   work
  ctx  default !  default

Hooks (commands per event)
              personal     work
  PreToolUse  1 (default)  1 (default)

This project (/home/me/code/app):
  commands: ship
  MCP servers: fs

Sources: a group name (shared), account (its own folder), local (its own, for this folder only), - (not loaded); (off): installed, not turned on.
! personal: MCP server ctx is defined differently in group default's mcp.json and .claude.json
! personal: half: no SKILL.md, so Claude Code does not load it
```

Jede Zelle nennt, woher das Element in diesem Konto stammt: die Gruppe (`default`), `account`, wenn es im eigenen Ordner des Kontos liegt, `local` bei einem MCP-Server, den das Konto nur für diesen Ordner hat, oder `-`, wenn das Konto es nicht hat. Ist ein Plugin installiert, aber nicht eingeschaltet, steht hinter seiner Quelle `(off)`. `!` markiert ein Element mit einem Problem, das unter der Tabelle erklärt wird. Probleme, die zu keinem Konto gehören, etwa Server, die nur das einfache `claude` hat, stehen ohne Namen am Ende.

```sh
ccam ext --json
```

`--json` gibt denselben Bericht für Skripte aus (`accounts`, das Projekt, `problems`). MCP-Server, die Claude Code über das Netzwerk erreicht, sind darin mit `remote` gekennzeichnet. Gibt es noch keine Konten, enthält der Bericht `accounts: []`.

## Was der Befehl liest

| Art | Wo | Angezeigte Quelle |
| --- | --- | --- |
| Skills | jeder Ordner in `skills/` mit einer `SKILL.md` | die Gruppe, auf die `skills/` verweist, oder `account` |
| Befehle, Agenten | `.md`-Dateien unter `commands/` und `agents/`, Unterordner als `folder/name` | die Gruppe oder `account` |
| Plugins | `plugins/installed_plugins.json`, ein- oder ausgeschaltet über `enabledPlugins` in den Einstellungen des Kontos und des Projekts; ein Plugin, das nur für ein Projekt installiert ist, erscheint nur in diesem Projekt | die Gruppe oder `account`; `(off)`, wenn es nicht eingeschaltet ist |
| MCP-Server | die `mcp.json` der Gruppe (wenn MCP geteilt wird), die `.claude.json` des Kontos (seine eigenen Server und die, die es nur für diesen Ordner hat) und die Server seiner Plugins als `plugin:<plugin>:<server>` | die Gruppe, `account` oder `local` |
| Hooks | `hooks` in `settings.json`, pro Ereignis gezählt | die Gruppe oder `account` |
| Dieses Projekt | `.claude/skills`, `.claude/commands`, `.claude/agents`, `.claude/settings.json`, `.claude/settings.local.json` und `.mcp.json` im aktuellen Ordner | einmal aufgeführt; vertraut ein Konto dem Ordner noch nicht, meldet ccam für die Server aus der `.mcp.json` ein Problem |

## Gemeldete Probleme

- **Defekte Links**: ein Link in `skills/`, `commands/` oder `agents/`, dessen Ziel nicht mehr existiert, oder ein geteilter Ordner (`skills`, `commands`, `agents`, `plugins`), der ins Leere zeigt. Das reparierst du mit `ccam doctor --fix`, das einen fehlenden Gruppenordner neu anlegt.
- **Ein Skill-Ordner ohne `SKILL.md`**: Claude Code überspringt ihn.
- **Ein MCP-Server, der an zwei Stellen verschieden definiert ist**: in der `mcp.json` der Gruppe und in der `.claude.json` des Kontos oder in einer dieser Dateien und in der `.mcp.json` des Projekts. Gleiche Definitionen an beiden Stellen, wie sie `mcp_strategy = "sync"` schreibt, sind kein Problem. Den eigenen Server eines Kontos verschiebst du mit `ccam mcp import <account> <server>` in die Gruppe.
- **Eine `installed_plugins.json`, die kein gültiges JSON ist**, ein Plugin, das in `enabledPlugins` nicht vorkommt, und ein Plugin, dessen Ordner fehlt.
- **Server, die nur ein Konto lädt**: ein Server, der nur in der `.claude.json` dieses Kontos steht und den die anderen Konten seiner Gruppe nicht laden, und ein Server im lokalen Geltungsbereich des Kontos für diesen Ordner (dort landet er mit `claude mcp add`, wenn du nicht `-s user` angibst). Zu jedem nennt ccam den passenden Befehl `ccam mcp import`, mit dem du ihn teilst. Für Server in der `~/.claude.json` des einfachen `claude`, die kein Konto lädt, nennt es den Befehl `ccam migrate --mcp`.
- **Ein Projektserver, der auf Freigabe wartet**: Das Konto vertraut dem Ordner noch nicht. Claude Code fragt deshalb einmal nach, und bis dahin warten die Server aus der `.mcp.json` des Projekts. Die Meldung sagt dir, wo du sie freigibst: mit `"enabledMcpjsonServers"` in der `settings.json` der Konten, mit denen dieses Konto seine Einstellungen über eine Gruppe teilt, oder in seiner eigenen. Hast du dem Haupt-Worktree eines Git-Repositorys vertraut, gilt das auch für seine übrigen Worktrees.
- **Anmeldungen und Konnektoren**: ein MCP-Server, bei dem sich dieses Konto noch anmelden muss, während ein anderes Konto dort schon angemeldet ist (eine Anmeldung gilt immer nur für ein Konto; melde dich mit `/mcp` an), und claude.ai-Konnektoren, die ein anderes Konto verwendet hat, dieses aber noch nicht.

## Sicherheit und Sonderfälle

- `ccam ext` ändert nichts und stellt keine Netzwerkanfragen. Der Befehl liest Servernamen und zählt Hooks, liest aber nie die Werte von `env` oder von Headern in MCP-Definitionen. Für die Prüfung der Anmeldungen liest er aus den Anmeldedaten jedes Kontos (unter macOS aus dem Schlüsselbund) nur die Namen der MCP-Anmeldungen, nie die Tokens, und auch das nur bei Konten, die einen Server laden, den auch ein anderes Konto lädt.
- ccam zeigt, was auf der Festplatte liegt. Ein Server, den verwaltete Einstellungen blockieren, erscheint trotzdem. Ein in den Einstellungen ausgeschaltetes Plugin zeigt `(off)`.
- Führe den Befehl im Projektordner aus, damit er auch den `.claude`-Ordner und die `.mcp.json` dieses Projekts berücksichtigt.

## Siehe auch

- [Zwischen Konten teilen](/features/share)
- [Geteilte MCP-Server](/features/mcp)
- [Prüfen und reparieren](/features/doctor)
