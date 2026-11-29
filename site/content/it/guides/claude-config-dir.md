---
title: "Come funziona CLAUDE_CONFIG_DIR"
description: "Cosa fa CLAUDE_CONFIG_DIR in Claude Code, cosa c'è nella cartella, dove macOS conserva il login e quali file si possono condividere tra account."
updated: 2026-11-29
order: 4
translation: machine
sourceHash: "e6982b4bbd14"
---

`CLAUDE_CONFIG_DIR` dice a Claude Code quale cartella usare al posto di `~/.claude`. Lì dentro c'è tutto ciò che riguarda un singolo account: login, impostazioni, server MCP, plugin e cronologia delle conversazioni. Se la fai puntare a cartelle diverse, ottieni account separati.

```sh
CLAUDE_CONFIG_DIR=~/.claude-work claude
```

## CLAUDE_CONFIG_DIR è supportata ufficialmente?

Sì. Claude Code la elenca tra le sue [variabili d'ambiente](https://code.claude.com/docs/en/env-vars) come modo per cambiare la cartella di configurazione, "useful for running multiple accounts side by side" (utile per usare più account in parallelo), e la sua [guida all'autenticazione](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts) la usa per accedere con più account. Puoi impostarla nella shell o nelle impostazioni utente, ma non nelle impostazioni di un progetto.

## Cosa c'è nella cartella?

Verificato con Claude Code 2.1.309:

| Percorso | Contenuto | Condivisibile |
| --- | --- | --- |
| `.credentials.json` | Token di login (Linux, Windows), token OAuth dei server MCP | No |
| `.claude.json` | Dati dell'account, server MCP utente, stato di ogni progetto | No (i server MCP si condividono a parte) |
| `settings.json` | Permessi, hook, modello, riga di stato, plugin | Sì |
| `CLAUDE.md` | Istruzioni globali | Sì |
| `agents/`, `commands/`, `skills/`, `plugins/` | Estensioni | Sì |
| `projects/` | Conversazioni in file `.jsonl`, memoria di ogni progetto | Sì |
| `history.jsonl` | Cronologia dei prompt | Sì |
| `sessions/`, `shell-snapshots/`, `cache/` e altri | Stato di esecuzione | No |

## Dove si inciampa più spesso?

**Senza `CLAUDE_CONFIG_DIR`, `.claude.json` non sta dentro `~/.claude`.** In quel caso Claude Code lo tiene in `~/.claude.json`, accanto alla cartella. Se inizi a usare `CLAUDE_CONFIG_DIR=~/.claude`, Claude Code cerca invece `~/.claude/.claude.json` e non trova il tuo account. `ccam import` risolve il problema collegando i due file. Se `~/.claude` ha già un suo `.claude.json`, rimasto da un'esecuzione precedente con `CLAUDE_CONFIG_DIR=~/.claude`, ccam lascia entrambi i file e lo segnala, perché solo tu sai qual è quello giusto.

**Su macOS il login sta nel Portachiavi, non nella cartella.** Claude Code lo salva con il nome `Claude Code-credentials`. Quando `CLAUDE_CONFIG_DIR` è impostata, al nome si aggiungono un `-` e le prime 8 cifre esadecimali dello SHA-256 del percorso della cartella, mentre il nome account dell'elemento nel Portachiavi è `$USER`. Cartelle diverse hanno quindi voci diverse nel Portachiavi, e una cartella spostata o rinominata perde il suo login: per questo su macOS `ccam rename` mantiene il nome della cartella. Se il Portachiavi rifiuta la scrittura, Claude Code ripiega su `.credentials.json` nella cartella, come descrive [la sua documentazione](https://code.claude.com/docs/en/authentication#credential-management).

**Non tutti gli accessi stanno nella cartella.** Un accesso a Claude Console senza chiave API viene salvato fuori dalla cartella, quindi con cartelle separate non puoi tenere distinti due accessi di questo tipo. I login di claude.ai e le chiavi API, invece, restano nella cartella di ciascun account.

## Dov'è la cartella su Windows?

Per impostazione predefinita è `%USERPROFILE%\.claude`. Il login sta nel file `.credentials.json` al suo interno, oppure, se Claude Code è configurato per usarla, in Gestione credenziali di Windows, con un nome ricavato dal percorso della cartella come su macOS. Per ogni account in più imposta `CLAUDE_CONFIG_DIR` su un'altra cartella, come su Linux e macOS.

## Le cartelle possono condividere file?

Sì, con i link simbolici: Claude Code legge e scrive attraverso un `settings.json` o una cartella `projects/` collegati, e il link resta al suo posto. L'eccezione sono i server MCP, che stanno in `.claude.json` insieme al login: per loro usa invece `--mcp-config`.

ccam si basa proprio su queste regole. Per sapere come collega le cartelle, leggi [Condivisione tra account](/features/share); per il quadro generale c'è [la guida all'uso di più account](/guides/multiple-claude-code-accounts).
