---
title: "Ispezionare le estensioni"
description: "ccam ext mostra skill, comandi, plugin, server MCP e hook caricati da ogni account, da dove arriva ciascuno e cosa non funziona."
updated: 2026-11-29
order: 16
translation: machine
sourceHash: "9f5705204b5f"
---

`ccam ext` risponde alla domanda: "Perché questa skill (o questo server MCP) funziona in un account e nell'altro no?". Per ogni account elenca le estensioni che Claude Code carica e da dove arriva ciascuna: da un gruppo di condivisione, dalla cartella dell'account o dal progetto in cui ti trovi. Sotto la tabella indica cosa impedisce a un'estensione di caricarsi come ti aspetti. Non modifica nulla.

## Utilizzo

```sh
ccam ext
ccam ext work
```

`ccam ext` mostra tutti gli account affiancati, `ccam ext work` solo `work` (indicato per nome o per numero):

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

Ogni cella indica la provenienza di quell'elemento in quell'account: il gruppo di condivisione (`default`), `account` se l'elemento si trova nella cartella dell'account, `local` per un server MCP che l'account ha solo per questa cartella, oppure `-` se l'account non ce l'ha. Un plugin installato ma non attivato mostra `(off)` dopo la provenienza. `!` segnala un elemento con un problema, spiegato sotto la tabella; i problemi che non riguardano un account in particolare, come i server che ha soltanto `claude` da solo, compaiono per ultimi, senza nome.

```sh
ccam ext --json
```

`--json` stampa lo stesso report per gli script (`accounts`, il progetto, `problems`), con `remote` sui server MCP che Claude Code raggiunge in rete. Se non ci sono account, stampa il report con `accounts: []`.

## Cosa legge

| Tipo | Dove | Provenienza mostrata |
| --- | --- | --- |
| Skill | ogni cartella in `skills/` che contiene un `SKILL.md` | il gruppo a cui punta il link `skills/`, oppure `account` |
| Comandi, agenti | i file `.md` in `commands/` e `agents/`, con le sottocartelle nella forma `folder/name` | il gruppo, oppure `account` |
| Plugin | `plugins/installed_plugins.json`, con i plugin attivati o disattivati da `enabledPlugins` nelle impostazioni dell'account e del progetto; un plugin installato per un solo progetto compare solo in quel progetto | il gruppo, oppure `account`; `(off)` se non è attivato |
| Server MCP | il `mcp.json` del gruppo (quando i server MCP sono condivisi), il `.claude.json` dell'account (i suoi server e quelli che ha solo per questa cartella) e i server dei suoi plugin, nella forma `plugin:<plugin>:<server>` | il gruppo, `account` o `local` |
| Hook | `hooks` in `settings.json`, contati per evento | il gruppo, oppure `account` |
| Questo progetto | `.claude/skills`, `.claude/commands`, `.claude/agents`, `.claude/settings.json`, `.claude/settings.local.json` e `.mcp.json` nella cartella corrente | elencati una volta sola; per un account che non ha dato fiducia alla cartella, i server di `.mcp.json` compaiono tra i problemi |

## Problemi che segnala

- **Link interrotti**: un link in `skills/`, `commands/` o `agents/` la cui destinazione non esiste più, oppure una cartella condivisa (`skills`, `commands`, `agents`, `plugins`) che punta a una posizione inesistente (la ripari con `ccam doctor --fix`, che ricrea la cartella del gruppo se manca).
- **Una cartella di skill senza `SKILL.md`**: Claude Code la salta.
- **Un server MCP definito in modo diverso in due posti**: nel `mcp.json` del gruppo e nel `.claude.json` dell'account, oppure in uno dei due e nel `.mcp.json` del progetto. Due definizioni identiche (come quelle che scrive `mcp_strategy = "sync"`) non sono un problema. Per spostare nel gruppo un server dell'account, usa `ccam mcp import <account> <server>`.
- **Un `installed_plugins.json` che non è JSON valido**, un plugin che `enabledPlugins` non nomina e un plugin la cui cartella manca.
- **Server caricati da un solo account**: un server presente solo nel `.claude.json` di questo account, che gli altri account del suo gruppo non caricano, e uno nell'ambito locale dell'account per questa cartella (quello che crea `claude mcp add` senza `-s user`). Per ciascuno compare il comando `ccam mcp import` che lo condivide. Per i server del `~/.claude.json` di `claude` da solo che nessun account carica compare invece il comando `ccam migrate --mcp`.
- **Un server di progetto in attesa di approvazione**: l'account non ha ancora dato fiducia alla cartella, quindi Claude Code chiederà conferma una volta, e fino ad allora i server del `.mcp.json` del progetto restano in attesa. Il problema indica dove approvarli: `"enabledMcpjsonServers"` nel `settings.json` degli account del gruppo che condivide le impostazioni, oppure in quello di questo account. La fiducia data al worktree principale di un repository git vale anche per gli altri suoi worktree.
- **Accessi e connettori**: un server MCP che in questo account richiede l'accesso mentre un altro account l'ha già fatto (un accesso vale per un solo account; accedi con `/mcp`), e i connettori di claude.ai che un altro account ha usato e questo no.

## Sicurezza e casi limite

- `ccam ext` non modifica nulla e non fa richieste di rete. Legge i nomi dei server e il numero degli hook, mai i valori di `env` o delle intestazioni nelle definizioni MCP. Per controllare gli accessi legge i nomi degli accessi MCP nel login di ogni account (su macOS dal Portachiavi), mai i token, e solo per gli account che caricano un server caricato anche da un altro account.
- Mostra quello che c'è sul disco. Un server bloccato dalle impostazioni gestite compare comunque; un plugin disattivato nelle impostazioni mostra `(off)`.
- Eseguilo nella cartella del progetto per includere la cartella `.claude` e il `.mcp.json` di quel progetto.

## Pagine correlate

- [Condivisione tra account](/features/share)
- [Server MCP condivisi](/features/mcp)
- [Controllare e riparare](/features/doctor)
