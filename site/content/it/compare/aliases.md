---
title: "ccam a confronto con gli alias della shell"
description: "Gli alias della shell con CLAUDE_CONFIG_DIR e ccam a confronto, funzione per funzione, per usare più account Claude Code."
updated: 2026-10-26
order: 1
translation: machine
sourceHash: "c30d84bceba0"
---

Un alias della shell per ogni account è il modo più semplice per usare più account Claude Code. ccam fa la stessa cosa dietro le quinte, e in più aggiunge la condivisione, il cambio di account e il controllo dell'utilizzo.

## La configurazione con gli alias

Aggiungi a `~/.bashrc` o `~/.zshrc` una riga per ogni account in più, apri un nuovo terminale ed esegui l'alias una volta per fare il login:

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

`claude` resta il tuo primo account e `claude-work` avvia il secondo. È il metodo che [descrive la documentazione di Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts).

## La configurazione con ccam

Installa ccam e aggiungi l'account, in questo esempio con un comando scorciatoia tutto suo:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add work --shortcut ccwork
```

`ccam work` e `ccwork` avviano l'account, ed entrambi funzionano anche negli script.

## A confronto

| | Alias della shell | ccam |
| --- | --- | --- |
| Login separati | Sì | Sì |
| Configurazione di ogni account | Modificare `~/.bashrc` e fare il login | `ccam add` |
| Funziona negli script e in altri programmi | No, gli alias esistono solo nella shell | Sì, `ccam work` e le scorciatoie come `ccwork` sono comandi veri e propri |
| Impostazioni, `CLAUDE.md` ed estensioni condivisi | Da copiare o collegare a mano | Sì, a scelta per ogni elemento, con backup |
| Server MCP condivisi | A mano, account per account | Una volta sola con `ccam mcp add` |
| Continuare una conversazione su un altro account | No | `ccam next --continue` |
| Utilizzo di tutti gli account | No | `ccam usage` |
| Scegliere l'account con più margine | No | `ccam next --auto` |
| Rieseguire un job `-p` con un altro account quando arriva al limite | No | `ccam --fallback` |
| Un account per ogni cartella di progetto | No | `ccam folder` |
| Nome dell'account nella riga di stato | No | `ccam statusline install` |
| Riparare i link danneggiati | A mano | `ccam doctor --fix` |
| Software aggiuntivo | Nessuno | Un solo binario statico |

Scegli gli alias se hai due account e non vuoi che condividano nulla. Scegli ccam se vuoi che gli account funzionino come un'unica configurazione. Puoi anche partire con gli alias e passare a ccam più tardi: `ccam import` registra le cartelle `~/.claude-*` che hai già, lasciandole dove sono.

[Usare più account Claude Code su un solo computer](/guides/multiple-claude-code-accounts) spiega passo passo entrambi gli approcci, e [ccam e gli altri strumenti per cambiare account](/compare/account-switchers) confronta ccam con gli strumenti che scambiano un unico login.
