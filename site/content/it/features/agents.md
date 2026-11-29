---
title: "Sessioni in background di ogni account"
description: "ccam agents elenca in una sola tabella gli agenti in background e le sessioni aperte di Claude Code di tutti i tuoi account; ccam attach ne apre una per ID."
updated: 2026-11-29
order: 14
translation: machine
sourceHash: "39ba698776aa"
---

Claude Code tiene le sessioni in background (`claude --bg`, la vista degli agenti) separate per account: `claude agents` mostra solo le sessioni dell'account con cui è in esecuzione. `ccam agents` interroga tutti gli account contemporaneamente e le elenca insieme, mentre `ccam attach <id|name>` apre una sessione in background con l'account che l'ha avviata, qualunque sia.

## Utilizzo

### Avviare una sessione in background

```sh
ccam work --bg "fix the flaky test"
```

`--bg` è un'opzione di Claude Code, che ccam inoltra come qualsiasi altro argomento dopo il nome dell'account: la sessione gira quindi in background con l'account `work`.

### Elencare le sessioni di tutti gli account

```sh
ccam agents
ccam agents --all
ccam agents --json
```

`ccam agents` interroga tutti gli account insieme e ne mostra le sessioni in un'unica tabella, dalla più recente:

```console
$ ccam agents
Account   ID        Name   State           Folder      Started
work      -         -      open (busy)     ~/code/web  just now
personal  49ec0028  probe  blocked, idle   ~/code/app  12m ago
Open a background session with `ccam attach <id>`.
```

`State` riporta lo stato della sessione in background (`working`, `blocked`, `done`, `failed`, `stopped`) e cosa sta facendo il suo processo (`busy`, `waiting`, `idle`); una sessione interattiva aperta mostra `open`.

Con `--all` compaiono anche le sessioni in background terminate, fallite o fermate. `--json` stampa le sessioni in JSON per gli script, ciascuna con il campo `account`, che indica l'account a cui appartiene.

### Aprire una sessione

```sh
ccam attach 49ec0028
ccam attach 49ec
ccam attach probe
```

`ccam attach <id|name>` apre una sessione in background con l'account che l'ha avviata. Basta un prefisso univoco dell'ID, come nella seconda riga. Una parola che non è il prefisso di un ID viene invece confrontata con i nomi delle sessioni, senza distinguere tra maiuscole e minuscole, come nella terza.

Tutto quello che segue l'ID arriva invariato a `claude attach`, opzioni comprese: `ccam attach 49ec --dry-run` passa `--dry-run` a Claude Code. Se invece vuoi stampare il comando, metti `--dry-run` prima dell'ID (`ccam --dry-run attach 49ec` oppure `ccam attach --dry-run 49ec`).

## Come funziona

1. Per ogni account, ccam esegue `claude agents --json` (con `--all`, se l'hai indicata) con la `CLAUDE_CONFIG_DIR` di quell'account. Le esecuzioni partono in parallelo, ciascuna con un timeout di 15 secondi. Il comando legge l'elenco delle sessioni dell'account e non avvia il servizio in background di Claude Code.
2. ccam aggiunge a ogni voce il nome dell'account e ordina l'elenco per ora di avvio, dalla più recente. Un account che non risponde viene segnalato sullo standard error e lasciato fuori, e alla fine ccam esce con codice 1, così uno script non scambia un errore per un elenco vuoto.
3. `ccam attach` cerca `jobs/<id>` nella cartella di ogni account, dove Claude Code tiene una sessione in background, ed esegue `claude attach <id>` con quell'account, nello stesso modo in cui `ccam <name>` avvia Claude Code. ccam confronta con i nomi delle sessioni ogni parola che non è il prefisso di un ID, senza distinguere tra maiuscole e minuscole; una parola che sembra un ID non viene mai scambiata per un nome.

## Sicurezza e casi limite

- Gli ID delle sessioni in background appartengono a un solo account: `claude attach` eseguito con un altro account non li trova, ed è proprio questo il problema che `ccam attach` risolve.
- Se le sessioni di due account hanno in comune un prefisso dell'ID o una parola del nome, `ccam attach` le elenca e ti chiede un ID o un nome più lungo.
- ccam passa a Claude Code i server MCP condivisi con `--mcp-config=<file>`, in un unico argomento che `claude agents` e `claude attach` accettano; quando si riavviano, le sessioni in background continuano a usare quel file.
- Il servizio in background di un account con chiave API prende la chiave dalla shell che lo ha avviato. Avvia quindi tramite ccam la prima sessione in background di un account del genere (`ccam gw --bg …`), così il servizio riceve la chiave.

## Pagine correlate

- [Cambiare account](/features/launch)
- [Scegliere un account per gli script](/features/pick)
- [La dashboard](/features/dashboard)
