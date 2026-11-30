---
title: "Usare Remote Control con ccam"
description: "Avvia Remote Control con qualsiasi account usando ccam <name> rc: quali opzioni valgono, perché ccam offre di copiare i server MCP e come risolvere i problemi."
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc` avvia Remote Control di Claude Code con l'account `work`, così puoi controllare le sessioni di questo computer da claude.ai/code o dall'app mobile di Claude. Funziona come `claude rc`, con una differenza: se l'account condivide dei server MCP, ccam chiede una volta se copiarli nel `.claude.json` dell'account, perché le sessioni di Remote Control leggono i server solo da quel file.

## Avviarlo

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc` avvia Remote Control con l'account `work`, e `ccam 2 rc` con l'account che ha il numero 2 in `ccam list`. `remote-control` è il nome lungo di `rc`. Una [scorciatoia](/features/shortcuts) funziona allo stesso modo: `ccwork rc` equivale a `ccam work rc`. Esegui il comando nella cartella in cui vuoi lavorare, poi apri claude.ai/code o l'app di Claude, dove devi aver fatto l'accesso con lo stesso account Claude di `work`.

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

Le opzioni che seguono `rc` arrivano a Remote Control così come sono: `--name laptop` dà un nome alla sessione mostrata in claude.ai/code, e `--spawn worktree` avvia ogni nuova sessione in un git worktree tutto suo ([Opzioni di Remote Control](#remote-control-options)).

```sh
ccam --dry-run work rc
```

Con `--dry-run` prima dell'account, ccam stampa il comando invece di eseguirlo ([Opzioni di ccam](#ccam-options-and-settings)).

## Opzioni

Qui entrano in gioco due tipi di opzioni: quelle di ccam, che vanno prima del nome dell'account o stanno nelle impostazioni di ccam, e quelle di Remote Control, che vanno dopo `rc` e arrivano a Claude Code invariate.

### Opzioni e impostazioni di ccam

| Opzione o impostazione | Cosa fa | Predefinito |
| --- | --- | --- |
| `--dry-run` (prima dell'account) | Stampa l'ambiente e il comando, più l'avviso sui server MCP se c'è. Non chiede nulla e non copia nulla | disattivato |
| `mcp_strategy = "sync"` in cima a `~/.config/ccam/config.toml` | Copia i server del gruppo in `.claude.json` prima di ogni avvio, che sia di Remote Control o no, così ccam non chiede mai nulla | `"flag"` |
| `ccam group leave <group> work` | Toglie l'account dal gruppo con cui condivide i server MCP. ccam copia i server del gruppo nel suo `.claude.json` come server propri, così Remote Control li trova e non c'è nessuna domanda; con `--fresh` l'account resta solo con i server che aveva già | in `default` |

Se l'account condivide i server MCP e nel suo `.claude.json` manca l'elenco attuale del gruppo, o ne è sparito un server copiato, ccam chiede `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`. Con `y` li copia; con `N` o Invio, Remote Control parte senza.

### Opzioni di Remote Control

Tutto quello che segue `rc` è per Claude Code. Queste sono le opzioni di `claude remote-control` in Claude Code 2.1.304; `ccam work rc --help` stampa l'elenco per la tua versione.

| Opzione | Cosa fa |
| --- | --- |
| `--name <name>` | Nome della sessione mostrato in claude.ai/code |
| `--remote-control-session-name-prefix <prefix>` | Prefisso dei nomi di sessione generati (predefinito: il nome host) |
| `-c`, `--continue` | Si ricollega alla sessione che Remote Control ha registrato per ultima in questa cartella, entro circa 4 ore |
| `--session-id <id>` | Si ricollega a una sessione specifica |
| `--permission-mode <mode>` | Modalità dei permessi delle nuove sessioni: `acceptEdits`, `auto`, `bypassPermissions`, `default`, `dontAsk` o `plan` |
| `--spawn <mode>` | `same-dir` (predefinito), `worktree` (un git worktree per sessione) o `session` (una sola sessione; Remote Control esce quando la sessione termina) |
| `--capacity <N>` | Numero massimo di sessioni contemporanee nelle modalità `same-dir` e `worktree` (predefinito 32) |
| `--[no-]create-session-in-dir` | All'avvio crea una prima sessione nella cartella corrente (attivo per impostazione predefinita) |
| `--[no-]chrome` | Claude in Chrome per le nuove sessioni (disattivato per impostazione predefinita) |
| `-d`, `--debug`, `--debug-file <path>`, `-v`, `--verbose` | Output di debug e output dettagliato |

ccam trova il comando di Claude Code come fa Claude Code stesso, saltando le opzioni insieme ai loro valori: per questo sia `ccam work rc --name laptop` sia `ccam work --model opus rc` avviano Remote Control. Un'opzione che ccam non conosce viene trattata come un'opzione senza valore, quindi per sicurezza metti `rc` subito dopo il nome dell'account.

## Cosa fa ccam

L'avvio segue il solito percorso ([Cambiare account](/features/launch)), con una sola differenza nel passaggio dei server MCP:

<!-- motion:launch-rc -->

1. Come a ogni avvio, ccam trova l'account, ne controlla i link di condivisione e individua il binario `claude`.
2. Vede che il comando è `rc` o `remote-control` e omette `--mcp-config`.
3. Se l'account condivide i server MCP, confronta il `mcp.json` del gruppo con il `sync-stamp` in `~/.local/state/ccam/mcp/work/` e controlla che ogni server del gruppo sia ancora in `.claude.json`. Se `.claude.json` contiene già i server attuali, o il gruppo non ne ha, passa direttamente al punto 6.
4. Altrimenti elenca i server che mancherebbero alle sessioni:

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. Con `y` salva un backup di `.claude.json`, prende il lock di Claude Code, aggiunge i server del gruppo a `mcpServers` e lascia gli altri server dell'account; se l'account ha un server suo con lo stesso nome di un server del gruppo, ccam tiene quello dell'account e lo segnala. Con `N`, senza un terminale o mentre l'account è in esecuzione, non cambia nulla e lo dice:

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. Registra la sessione, imposta `CLAUDE_CONFIG_DIR` sulla cartella dell'account e si sostituisce con `claude rc` tramite `exec`.

Da quel momento Remote Control resta in esecuzione come server. Ogni sessione che avvia per te è un processo figlio di quel server, quindi gira con l'account `work`: usa il login, le impostazioni e la cronologia delle conversazioni di `work` e consuma il limite di utilizzo di `work`. ccam considera l'account in esecuzione finché è attivo un server Remote Control avviato da ccam. Un server avviato con `claude remote-control` da solo conta solo quando ha delle sessioni: finché non ne ha, ccam non lo vede.

Il dry run mostra la differenza: un avvio normale passa i server del gruppo come argomento, Remote Control no.

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## Perché funziona così

**Remote Control non accetta `--mcp-config`.** Negli avvii normali ccam passa i server del gruppo a Claude Code con `--mcp-config=<path>` e non scrive mai nei file di Claude Code. `claude remote-control` però rifiuta quell'opzione prima del nome del comando e non la accetta nemmeno dopo, per questo nelle versioni di ccam precedenti alla 0.6.0 `ccam work rc` falliva con ogni account che condivideva i server MCP. Ora ccam omette l'opzione.

**Le sue sessioni leggono i server solo da `.claude.json`.** Le sessioni che Remote Control avvia non ereditano le opzioni della riga di comando, e l'unico posto in cui trovano i server MCP utente è il `.claude.json` dell'account. Quel file contiene anche i dati di login dell'account e lo stato di ogni cartella, quindi ccam non può collegarlo a una copia condivisa come fa con `settings.json`. Per dare alle sessioni l'elenco condiviso, l'unico modo è copiarci dentro i server.

**ccam chiede prima di scrivere.** Con la strategia predefinita (flag), ccam non tocca `.claude.json` all'avvio. Remote Control è l'unico avvio in cui deve scriverci, quindi prima chiede, poi conserva un backup e non tocca nient'altro che `mcpServers`. (Fuori dagli avvii, ci scrivono anche `ccam mcp import` e i cambi di gruppo con cui un account smette o ricomincia a condividere i server MCP, come indicano i loro piani.)

**Non scrive mentre l'account è in esecuzione.** Claude Code riscrive `.claude.json` durante una sessione, e una modifica fatta dall'esterno andrebbe persa o verrebbe sovrascritta. Per questo ccam salta la copia quando è in esecuzione una qualsiasi sessione dell'account, compresi un altro server Remote Control e Claude Code avviato senza ccam.

**Chiede una volta per ogni modifica.** Dopo una copia, `sync-stamp` contiene l'ora di modifica del `mcp.json` del gruppo. ccam chiede di nuovo solo quando quel file cambia, per esempio dopo `ccam mcp add`, o quando un server copiato è sparito da `.claude.json`. Se rispondi `N`, la copia non esiste ancora, quindi ccam chiede a ogni avvio di Remote Control.

**`ccam mcp` tiene aggiornate le copie.** Quando i nomi coincidono, una voce in `.claude.json` prevale su `--mcp-config`, quindi una copia vecchia nasconderebbe una definizione più recente anche negli avvii normali. Per questo `ccam mcp add`, `add-json`, `remove` e `import`, così come `ccam migrate`, aggiornano le copie di tutti gli account che non sono in esecuzione, e lo segnalano quando una copia cambia:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**Senza un terminale la risposta è no.** Remote Control parte spesso da uno script, da un servizio o con `nohup`, dove nessuno può rispondere. In quel caso ccam avvia Remote Control senza i server invece di restare in attesa.

## Problemi e soluzioni

### Nelle sessioni di Remote Control mancano i server MCP condivisi

Hai risposto `N` alla domanda, non c'era un terminale oppure l'account era in esecuzione. Ferma Remote Control, chiudi le altre sessioni dell'account e riesegui `ccam work rc` in un terminale, rispondendo `y`. Per non ricevere più la domanda, imposta `mcp_strategy = "sync"` in `~/.config/ccam/config.toml`. I server di una sessione non cambiano mentre la sessione è in corso, quindi dopo la copia avviane una nuova.

### "Account work is running, so its .claude.json is left alone"

Una sessione di `work` è ancora aperta: un normale `ccam work`, una scorciatoia o un altro server Remote Control. Chiudila e riesegui `ccam work rc`. Le sessioni di altri account non contano.

### ccam chiede ogni volta

Non hai ancora copiato i server. Rispondi `y` una volta, oppure imposta `mcp_strategy = "sync"`. Se in Remote Control non vuoi mai i server, fai smettere l'account di condividere i server MCP senza tenerli, con `ccam group leave default work --fresh`, oppure metti i server MCP in un gruppo a parte di cui l'account non fa parte. Un semplice `ccam group leave` copia i server del gruppo nel `.claude.json` dell'account, e così Remote Control li ha.

### `ccam work rc` fallisce subito con un errore su `--mcp-config`

Il tuo ccam è precedente alla 0.6.0 e passa `--mcp-config` a Remote Control: esegui `ccam update`. Con un ccam aggiornato, lo stesso errore significa che prima di `rc` c'era un'opzione sconosciuta con un valore, e ccam ha scambiato il valore per il comando. Metti `rc` subito dopo il nome dell'account.

### Una modifica fatta con `ccam mcp` non arriva a Remote Control

`ccam mcp add` e `remove` aggiornano le copie solo negli account che non sono in esecuzione, e lo segnalano: `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Ferma Remote Control e riavvialo: ccam vede che `mcp.json` è cambiato e chiede di nuovo.

### Viene usato un mio server al posto di quello del gruppo

Se l'account ha un server suo con lo stesso nome di un server del gruppo, la copia lo lascia dov'è e lo segnala: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`. Per usare quello del gruppo, rimuovi quello dell'account (`claude mcp remove -s user <name>`); per dare la tua versione a tutti gli account, spostala nel gruppo con `ccam mcp import work <server> --force`. I backup di `.claude.json` sono in `~/.local/state/ccam/mcp/work/backups/`, dove restano i cinque più recenti.

### Voglio rimuovere i server copiati

`ccam mcp remove <server>` toglie un server dal gruppo e da tutte le copie. Per tornare allo stato precedente alla copia, ripristina il backup più recente da `~/.local/state/ccam/mcp/work/backups/` quando nessuna sessione dell'account è in esecuzione.

### Remote Control chiede se dare fiducia alla cartella, oppure esce senza un terminale

La fiducia nelle cartelle viene salvata account per account in `.claude.json`, quindi una cartella a cui hai dato fiducia con `personal` è nuova per `work`. Esegui una volta `ccam work` in quella cartella e accetta, poi avvia lì Remote Control.

### "You must be logged in with a Claude account that has a subscription"

Remote Control richiede il login di un abbonamento Claude. Controlla l'email dell'account in `ccam list` e, se serve, rifai l'accesso con `ccam login work`.

### La sessione non compare sul telefono

Nell'app di Claude o su claude.ai/code hai fatto l'accesso con un altro account Claude. Confrontalo con l'email che `ccam list` mostra per `work`.

### ccam avvisa che un'altra sessione di Claude Code condivide la cronologia delle conversazioni in questa cartella

Nella stessa cartella è in esecuzione un altro account dello stesso gruppo di cronologia. Se le sessioni dei due account continuano la stessa conversazione, possono mescolarne la cronologia. Rispondi `y` solo se lavoreranno su conversazioni diverse, oppure avvia Remote Control in un'altra cartella.

## Pagine correlate

- [Cambiare account](/features/launch)
- [Server MCP condivisi](/features/mcp)
- [Condivisione tra account](/features/share)
- [Aggiungere account](/features/accounts)
