---
title: "Server MCP condivisi"
description: "Tieni un solo elenco di server MCP per gruppo con ccam mcp add, add-json, list, remove e import, passato con --mcp-config o sincronizzato in ogni account."
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

Con `ccam mcp` aggiungi un server MCP una volta sola per tutti i tuoi account, e con `ccam mcp import` condividi con gli altri account un server che hai aggiunto durante una sessione. Claude Code salva i server MCP utente in `.claude.json`, lo stesso file che contiene il login dell'account, quindi quel file non si può condividere tra account. ccam tiene invece i server condivisi in un file del gruppo, `mcp.json`, e lo passa a ogni account del gruppo all'avvio.

## Utilizzo

`ccam mcp list` non modifica nulla e accetta `--dry-run`; `add`, `add-json`, `remove` e `import` la rifiutano senza cambiare niente. `-h` o `--help` dopo uno qualsiasi di questi comandi ne mostra l'aiuto.

### Aggiungere un server

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

`ccam mcp add <name> -- <command>` aggiunge un server locale (stdio): Claude Code esegue il comando che segue `--`, con i suoi argomenti. `-e` o `--env KEY=VALUE` passa a quel comando una variabile d'ambiente, e si può ripetere.

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

`--url` aggiunge un server remoto, che Claude Code raggiunge in rete. `--transport` stabilisce come: `http`, il valore predefinito, oppure `sse`. `--header 'Name: value'` invia un'intestazione HTTP con ogni richiesta, per esempio un token, e si può ripetere. `add` richiede un comando dopo `--` oppure `--url`; altrimenti fallisce con `a command to run (after --) or --url is required`. `--header` vale solo per i server `--url`, e `--env` solo per i server a comando.

Una modifica vale dal successivo avvio di ogni account; le sessioni in esecuzione tengono i server con cui sono partite:

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

Se aggiungi un nome che il gruppo ha già, ne sostituisci la definizione, e ccam stampa `updated` invece di `added`. I server arrivano a un account solo se l'account fa parte di quel gruppo e il gruppo condivide i server MCP (`ccam group set <group> --add mcp`); se il gruppo non li condivide, `add` te lo dice.

### Aggiungere un server da JSON

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

`ccam mcp add-json` accetta lo stesso JSON di `claude mcp add-json`. La definizione deve essere un oggetto con un `command` o un `url`.

### Scegliere il gruppo

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g` o `--group` mette il server in un altro gruppo. Senza questa opzione, `add`, `add-json` e `remove` usano l'unico gruppo tramite cui qualche account condivide i server MCP, altrimenti `default`. `import` usa sempre il gruppo tramite cui l'account condivide i server MCP, e `list` mostra tutti i gruppi, quindi su questi due `-g` non ha effetto.

### Elencare e rimuovere i server

```sh
ccam mcp list
ccam mcp remove ctx
```

`ccam mcp list` mostra i server di tutti i gruppi:

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

Sotto i gruppi indica ogni server che non arriva agli altri account:

- `only in account work: pg` per un server che un account ha aggiunto solo per sé;
- `only in account side, for /home/me/code/app only: notes` per un server aggiunto per una sola cartella (con `claude mcp add` senza opzioni, vedi sotto);
- `account work has its own …, used in its sessions in place of the group's` quando un server dell'account ha lo stesso nome di un server del gruppo;
- il `.mcp.json` di questa cartella, con gli account in cui aspetta l'approvazione (`waiting for approval in`);
- i server che sono `in no account, only in ~/.claude.json (plain claude's)`, con il comando [`ccam migrate --mcp`](/features/migrate) che li copia.

`ccam mcp remove ctx` toglie il server dal gruppo e dalle copie che gli avvii di Remote Control hanno creato nel `.claude.json` degli account.

### Condividere i server di un account

```sh
ccam mcp import work
ccam mcp import work gh --force
```

`ccam mcp import work` sposta i server che ha solo `work`, compresi quelli che ha per una sola cartella, nel gruppo tramite cui l'account condivide i server MCP, e dopo un backup li toglie dal suo `.claude.json`. Un server con un nome che il gruppo usa già per una definizione diversa viene saltato. `--force` invece sostituisce la definizione del gruppo, dopo aver salvato il vecchio `mcp.json`, e `--keep-local` lascia le voci nel `.claude.json` dell'account ([come funziona](#leaving-and-joining)).

## Come funziona

I file coinvolti:

- `~/.local/share/ccam/groups/<group>/mcp.json`: i server condivisi, `{"mcpServers": {…}}`, nel formato che legge `--mcp-config`. ccam lo scrive passando da un file temporaneo e da una rinomina, con permessi `0600`, perché le voci dei server contengono spesso chiavi API, e solo tenendo il lock `<group>/.mcp.json.lock`, così due comandi `ccam mcp add` eseguiti nello stesso momento conservano entrambi i loro server.
- `~/.local/share/ccam/profiles/<name>/.claude.json`: il file di Claude Code con i server dell'account. ccam ne legge solo il valore `mcpServers`, cercando quell'unica chiave, e durante l'avvio non analizza mai il file intero.
- `~/.local/state/ccam/mcp/<name>/`: il file `seen`, il `sync-stamp` (con un hash di ogni copia scritta da ccam, per distinguere una copia che nessuno ha toccato da una che hai modificato tu), `sync-checked` (ciò che la strategia sync ha visto l'ultima volta), `kept` (i server che l'account ha tenuto quando ha smesso di condividere i server MCP) e i backup di `.claude.json`.

Le strategie sono due, e si scelgono con `mcp_strategy` in `~/.config/ccam/config.toml`. Quella predefinita è la strategia flag:

<!-- motion:mcp-flag -->

1. ccam trova il gruppo MCP dell'account e verifica con un solo `stat` che il `mcp.json` del gruppo esista, senza analizzarlo.
2. ccam mette `--mcp-config=<path>` subito dopo `claude`, prima dei tuoi argomenti, così le tue opzioni `--mcp-config` o `--strict-mcp-config` continuano a valere in aggiunta.
3. ccam controlla se il `.claude.json` dell'account è cambiato dall'ultimo avvio, e solo in quel caso ne analizza i server.
4. ccam si sostituisce con Claude Code (`exec`).

L'argomento va subito dopo `claude`, prima dei tuoi:

<!-- motion:launch-mcp -->

ccam passa il percorso come un solo argomento, `--mcp-config=<path>`, e non come due. L'opzione `--mcp-config` di Claude Code accetta più valori, quindi `claude --mcp-config a.json "prompt"` leggerebbe il prompt come secondo file di configurazione e fallirebbe con `MCP config file not found`. La forma con un solo argomento evita il problema, e un prompt o un sottocomando che la segue funziona. ccam ricava il sottocomando di Claude Code dagli argomenti come fa Claude Code stesso, saltando le opzioni insieme ai loro valori, e omette l'opzione dove Claude Code la rifiuta: per `remote-control` o `rc` (vedi sotto), per un comando delle sessioni in background indicato per primo (`attach`, `logs`, `stop`, `kill`, `respawn`, `rm`) e per `ccam work mcp list`, `get` e `remove`. Per questi ultimi tre, ccam indica invece i server del gruppo sullo standard error:

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

Tutti gli altri sottocomandi e tutte le sessioni ricevono l'opzione. Claude Code carica i server di `--mcp-config` in aggiunta a quelli dell'account; se due server hanno lo stesso nome, vince la voce in `.claude.json`. La strategia flag scrive `.claude.json` solo per Remote Control, quando un account smette di condividere i server MCP o ricomincia a farlo ([sotto](#leaving-and-joining)), e per `ccam mcp import`.

`claude remote-control` (`rc`) non accetta `--mcp-config`, e le sue sessioni leggono i server solo da `.claude.json`. Per `ccam work rc`, ccam omette l'opzione e, in un terminale, chiede se copiare i server del gruppo in `.claude.json`, con un backup, come fa la strategia `sync`. Lo chiede finché non esiste una copia, poi di nuovo solo quando il `mcp.json` del gruppo cambia o sparisce un server copiato ([Remote Control](/guides/remote-control#what-ccam-does)). Dato che una copia del genere vince su `--mcp-config` in caso di nomi uguali, `ccam mcp add`, `add-json`, `remove` e `import` aggiornano le copie che hanno gli altri account del gruppo:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

La riga `✓ Updated` compare solo quando una copia è cambiata. Allo stesso modo ccam aggiorna una copia creata da una versione precedente di ccam, e aggiorna le copie anche dopo `ccam migrate`.

Un server aggiunto durante una sessione con `claude mcp add` finisce solo nel `.claude.json` di quell'account. `claude mcp add` senza opzioni usa l'ambito locale: il server si carica solo per quell'account e solo in quella cartella (`-s user` lo rende disponibile all'account in ogni cartella). ccam non può accorgersene nel momento in cui succede, perché Claude Code ha già preso il posto del processo di ccam, quindi controlla all'avvio successivo. Il file `seen` contiene l'ora di modifica di `.claude.json` e i nomi dei server già segnalati. Quando l'ora è diversa, ccam confronta i nomi con quelli del gruppo e stampa un suggerimento, una sola volta, per ogni nuovo server, senza aspettare input, con entrambe le strategie:

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

Il suggerimento indica anche un server dell'account che ha lo stesso nome di un server del gruppo, perché nelle sessioni di quell'account vince il suo.

Con `mcp_strategy = "sync"`, i server compaiono in `claude mcp list` e in `/mcp` come normali server utente, e ccam li scrive nel `.claude.json` di ogni account prima dell'avvio:

<!-- motion:mcp-sync -->

1. ccam confronta l'ora di modifica del `mcp.json` del gruppo con `sync-stamp`, e il `.claude.json` dell'account con ciò che ha visto l'ultima volta. Se nessuno dei due è cambiato, non fa altro. Altrimenti controlla anche che ogni server del gruppo sia ancora in `.claude.json`, e rimette le copie sparite (`put back group default's MCP servers that were gone from account work's .claude.json: ctx`).
2. Prende il lock di Claude Code stesso, la cartella `.claude.json.lock` accanto al file, creata con `mkdir`. Aspetta fino a 2 secondi e considera scaduto un lock più vecchio di 10 secondi, come fa la libreria di lock di Claude Code.
3. Salva il `.claude.json` attuale in `backups/`, nella cartella di stato, e conserva i 5 backup più recenti.
4. Imposta ogni server del gruppo in `mcpServers`, rimuove i server che aveva scritto in precedenza e che il gruppo non ha più, e scrive il file in modo atomico con i suoi permessi originali, ma solo se qualcosa è cambiato. Modifica o rimuove solo le copie che ha scritto e che nessuno ha toccato nel frattempo. Se l'account ha un proprio server con lo stesso nome di un server del gruppo, ccam tiene quello dell'account e lo segnala una volta: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`.
5. Registra il nuovo stamp con un hash di ogni copia, e Claude Code parte senza `--mcp-config`.

Quando una sessione dell'account è in esecuzione, in qualunque modo sia stato avviato Claude Code, ccam salta la sincronizzazione e stampa `ccam: account work is already running, skipping MCP sync`, perché Claude Code riscrive `.claude.json` mentre è in esecuzione. Se la sincronizzazione fallisce, ccam stampa `ccam: MCP sync failed (launching anyway): …` e avvia comunque Claude Code.

### Uscire e rientrare

Un account che smette di condividere i server MCP (`ccam group leave`, `ccam group set --remove mcp`, `ccam group remove --leave`) tiene i server del gruppo: il piano li copia nel suo `.claude.json`, con un backup, e i server dell'account con gli stessi nomi restano. Con `--fresh` non ne riceve nessuno, e il piano elenca i server che smettono di caricarsi. Quando l'account rientra in un gruppo che ha quei server, ccam rimuove le copie tenute che nessuno ha modificato, così le modifiche successive del gruppo gli arrivano.

`ccam mcp import` sposta i server di un account nel suo gruppo:

<!-- motion:mcp-import -->

ccam legge i server dell'account, sia quelli suoi sia quelli che ha per una sola cartella, e confronta ciascuno con il server del gruppo che ha lo stesso nome, ignorando l'ordine delle chiavi e gli spazi. Un server di cartella diventa un server del gruppo valido in ogni cartella (`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`); un nome definito in modo diverso in due cartelle viene rifiutato. I server dei plugin non vengono proposti, perché li porta il plugin. ccam copia un server che il gruppo non ha, o che ha con la stessa definizione. Se invece la definizione è diversa, lo salta, perché la definizione del gruppo è quella che usano tutti gli altri account:

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

Con `--force` ccam sostituisce il server del gruppo, dopo aver salvato il `mcp.json` precedente in `.ccam-backup/<time>/mcp.json`, dentro la cartella del gruppo. Fatta la copia, ccam rimuove le voci copiate dal `.claude.json` dell'account, sia quelle dell'account sia quelle della cartella, con un'unica scrittura, sotto lo stesso lock e dopo un backup nella cartella di stato. ccam tiene bloccato il `mcp.json` del gruppo da quando lo legge finché quelle voci non sono rimosse, così nel frattempo nessuno può togliere il server dal gruppo. Serve perché, a parità di nome, la voce dell'account vincerebbe su quella del gruppo. Con `--keep-local`, le voci restano nel `.claude.json` dell'account.

## Sicurezza e casi limite

- **Accessi.** I server che accedono con OAuth tengono i loro token nel `.credentials.json` di ciascun account (`mcpOAuth`), non nell'elenco dei server, quindi condividere un server non ne condivide l'accesso. Accedi una volta per account con `/mcp`. ccam non copia mai gli accessi, e non lo fa nemmeno [`ccam migrate`](/features/migrate): un refresh token copiato disconnette tutti gli altri che lo usano. [`ccam ext`](/features/ext) e `ccam doctor` indicano i server a cui un account non ha fatto l'accesso mentre un altro sì, e `ccam next --continue` dice quali mancano al nuovo account. Il gruppo non riceve mai un file di login.
- **Account in esecuzione.** `import` copia nel gruppo ma lascia al loro posto le voci di un account in esecuzione, e lo segnala; rieseguilo quando la sessione è finita. La sincronizzazione salta gli account in esecuzione. Entrambi riconoscono anche le sessioni di Claude Code avviate senza ccam.
- **Copie per Remote Control.** ccam non tocca la copia di un account in esecuzione: `Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Con `mcp_strategy = "sync"` non c'è niente da aggiornare, perché ogni avvio sincronizza.
- **File danneggiati.** Se `.claude.json` non è un JSON valido, la sincronizzazione non lo tocca e segnala l'errore. Se non riesce a prendere il lock entro 2 secondi, ccam segnala `could not lock … (Claude Code is writing the file)`.
- **Account che non condividono i server MCP.** `import` si rifiuta e ti chiede di mettere prima l'account in un gruppo che condivide i server MCP (`ccam group join <group> side`).
- **Nomi dei gruppi.** `-g` accetta solo un nome di gruppo, che diventa una cartella sotto `groups/`; per questo nomi come `../x` vengono rifiutati.

## Pagine correlate

- [Condivisione tra account](/features/share)
- [Copiare una configurazione esistente](/features/migrate)
- [Usare Remote Control con ccam](/guides/remote-control)
- [Riferimento dei comandi](/docs/commands)
