---
title: "Condivisione tra account"
description: "Con i gruppi di ccam, gli account Claude Code condividono server MCP, settings.json, CLAUDE.md, estensioni e cronologia delle conversazioni, ma non i login."
updated: 2026-11-29
order: 7
translation: machine
sourceHash: "737df85c56b7"
---

Ogni account tiene il proprio login. Tutto il resto si può condividere con i **gruppi**: un gruppo indica quali elementi condivide e quali account ne fanno parte, e ccam collega i file di ciascuno di quegli account a un'unica cartella, `~/.local/share/ccam/groups/<group>/`. Così una modifica fatta in un account compare in tutti gli altri.

## Cosa si può condividere

| Elemento | Cosa viene condiviso |
| --- | --- |
| `mcp` | i server MCP: il `mcp.json` del gruppo, che Claude Code riceve all'avvio ([Server MCP condivisi](/features/mcp)) |
| `settings` | `settings.json`: permessi, hook, modello, riga di stato |
| `memory` | il `CLAUDE.md` globale |
| `extensions` | `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/`, `rules/` |
| `history` | la cronologia delle conversazioni: `projects/` e `history.jsonl`, così un altro account può continuare una conversazione |

Il primo account che aggiungi crea il gruppo `default`, che condivide tutto tranne la cronologia delle conversazioni, e gli account successivi ci entrano, a meno che tu non decida diversamente. Se nessuno dei gruppi di un account condivide un elemento, quell'elemento resta nella cartella dell'account.

I file di login `.credentials.json` e `.claude.json` non vengono mai condivisi: ccam collega solo i percorsi di un elenco fisso, e questi due non ci sono.

## Gruppi

La modifica più comune è aggiungere la cronologia al gruppo, così puoi continuare in un account le conversazioni iniziate in un altro:

```sh
ccam group set default --add history
```

Da quel momento tutti gli account di `default` condividono un'unica cronologia delle conversazioni. Un account può far parte di più gruppi, ma ogni elemento arriva da un solo gruppo. Per condividere la cronologia tra `work` e `side` ma non con gli altri account, lascia la cronologia fuori da `default` e dai ai due un gruppo tutto loro. In `config.toml` questa configurazione si presenta così:

```toml
[[group]]
name = 'default'
items = ['mcp', 'settings', 'memory', 'extensions']
members = ['personal', 'work', 'side']

[[group]]
name = 'team'
items = ['history']
members = ['work', 'side']
```

`ccam share work` mostra cosa condivide un account e tramite quale gruppo. Le stesse modifiche si fanno anche dalla scheda **Groups** della [dashboard](/features/dashboard): premi `s` su un account per sceglierne i gruppi.

## Utilizzo

Gli account si indicano per nome o per numero, gli elementi come elenco separato da virgole di `mcp`, `settings`, `memory`, `extensions` e `history`. Quando aggiungi un account, ne scegli i gruppi con `ccam add --group <group>` (ripetibile) o con `--no-group` ([Aggiungere account](/features/accounts)).

### Vedere i gruppi

```sh
ccam group
ccam group show default
ccam share work
```

`ccam group` (o `ccam group list`) elenca i gruppi, con cosa condivide ciascuno e quali account ne fanno parte. `ccam group show default` aggiunge la cartella del gruppo e i suoi server MCP. `ccam share work` guarda dal lato opposto: cosa condivide un singolo account, e tramite quale gruppo.

```console
$ ccam group
Group    Shares                          Accounts
default  mcp settings memory extensions  personal, work, side
team     history                         work, side

$ ccam share work
Sharing for work
  mcp         MCP servers                        group default
  settings    settings.json                      group default
  memory      global CLAUDE.md                   group default
  extensions  agents, commands, skills, plugins  group default
  history     conversation history               group team
Groups: default, team. Change them with `ccam group`.
```

### Creare un gruppo

```sh
ccam group add team --items history --members work,side
```

`ccam group add` crea un gruppo che condivide gli elementi indicati con `--items` tra gli account indicati con `--members`. Puoi omettere `--members` e aggiungere gli account più tardi con `ccam group join`. Gli account spostano nella cartella del gruppo le loro copie di quegli elementi: la prima copia la riempie, le altre si uniscono al suo contenuto, e ogni file diverso resta nel backup dell'account ([Quando un account inizia a condividere](#when-an-account-starts-sharing)). Con `--from <account>` scegli quale copia entra per prima; senza, viene prima l'account predefinito, poi gli altri in ordine di numero.

### Cambiare cosa condivide un gruppo

```sh
ccam group set default --add history
ccam group set default --remove history --fresh
ccam group set team --items history,memory --from work
```

Con `--add` tutti gli account del gruppo iniziano a condividere gli elementi, con `--remove` smettono; le due opzioni si possono usare insieme. `--items` invece imposta l'intero elenco e non si combina con le altre due. Un account che smette di condividere un elemento tiene una copia del contenuto del gruppo, oppure con `--fresh` riparte senza (una cartella importata ne tiene comunque una). `--from` funziona come per `ccam group add`.

### Aggiungere e togliere account

```sh
ccam group join team personal
ccam group join team personal --replace
ccam group leave team side
```

`ccam group join team personal` mette `personal` nel gruppo `team`: da quel momento l'account condivide gli elementi del gruppo. Se un account riceve già uno di quegli elementi da un altro gruppo, ccam lo rifiuta; con `--replace` lo toglie prima da quel gruppo. `ccam group leave team side` fa uscire `side`, che tiene una copia degli elementi del gruppo, server MCP compresi, oppure con `--fresh` riparte senza ([Quando un account smette di condividere](#when-an-account-stops-sharing)). Entrambi i comandi accettano più account alla volta.

### Rinominare e rimuovere un gruppo

```sh
ccam group rename team pair
ccam group remove pair --leave
```

`ccam group rename team pair` rinomina il gruppo solo nella configurazione, quindi non si sposta nulla. `ccam group remove pair --leave` fa uscire gli account del gruppo, ognuno con una copia degli elementi, e poi rimuove il gruppo; senza `--leave`, ccam si rifiuta di rimuovere un gruppo che ha ancora account ([dettagli](#renaming-removing-and-the-old-format)).

### Piani, domande e dry run

```sh
ccam --dry-run group set default --add history
```

Ogni comando che sposta dati stampa un piano, chiede cosa fare di ogni file diverso dalla copia del gruppo e, prima di cambiare qualsiasi cosa, chiede `Proceed? [y/N]`:

```console
$ ccam group set default --add history
Plan (paths in /home/me/.local/share/ccam):
personal: +history (group default)
  move     projects, history.jsonl: profiles/personal → groups/default (first content of the group)
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/personal → groups/default
work: +history (group default)
  merge    new files in projects: profiles/work → groups/default
  conflict profiles/work/history.jsonl ↔ groups/default/history.jsonl: merge by line
  back up  projects, history.jsonl: profiles/work → profiles/work/.ccam-backup/20261023-213057
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/work → groups/default
  Note: projects: 1 file differs from the group's copy (-home-me-code-app/s1.jsonl); the group's is kept, the account's stays in profiles/work/.ccam-backup/20261023-213057/projects
Proceed? [y/N]
```

`--dry-run` stampa il piano e non cambia nulla; `ccam group rename`, che non sposta niente, la rifiuta. `--prefer group|mine|merge` risolve tutti i conflitti allo stesso modo, senza chiedere. `-y` o `--yes` procede senza domande, e allora i conflitti seguono `--prefer` oppure la scelta predefinita di ogni file ([conflitti](#how-it-works)).

## Quando un account inizia a condividere

Quando un account inizia a condividere un elemento (perché entra in un gruppo, o perché il suo gruppo aggiunge quell'elemento), ccam:

1. stampa un piano con ogni file che sposterà, copierà o collegherà per ciascun account, e chiede conferma prima di iniziare;
2. sposta i file dell'account nella cartella del gruppo se il gruppo è ancora vuoto, altrimenti aggiunge i file che il gruppo non ha ancora;
3. se lo stesso file è diverso nelle due copie, chiede se tenere la versione del gruppo, usare la tua o unire il JSON;
4. conserva l'originale in `.ccam-backup/<time>/`, dentro la cartella dell'account;
5. sostituisce l'originale con un link al gruppo.

I file delle conversazioni prendono il nome dall'ID della sessione, quindi le cronologie di più account si uniscono senza conflitti.

ccam non modifica un account mentre Claude Code è in esecuzione con quell'account, in qualunque modo sia stato avviato (sessioni in background comprese), perché la sessione continua a scrivere nei file che ccam sta spostando. Chiudi prima la sessione. ccam ricontrolla subito prima di salvare, così si accorge anche di una sessione partita mentre aspettava la tua risposta.

## Quando un account smette di condividere

```sh
ccam group leave team work
ccam group set default --remove history
```

`ccam group leave team work` toglie un account da un gruppo, mentre `ccam group set default --remove history` fa smettere un intero gruppo di condividere un elemento. In entrambi i casi ccam rimuove il link e l'account riceve una copia tutta sua del contenuto attuale del gruppo; i server MCP del gruppo finiscono nel `.claude.json` dell'account, accanto ai server che aveva già. Per ripartire invece da zero, aggiungi `--fresh`: il piano elenca allora i server MCP che smettono di caricarsi. Una cartella importata come `~/.claude` tiene sempre una copia. Il gruppo conserva il suo contenuto per gli altri account.

## Copiare una configurazione esistente

Se usavi Claude Code prima di ccam, le tue impostazioni sono in `~/.claude` e i server MCP in `~/.claude.json`. `ccam migrate` li copia in un gruppo, così li ricevono tutti gli account che condividono quegli elementi:

```sh
ccam migrate
```

ccam mostra cosa copierà e chiede conferma prima di farlo. Si limita a leggere `~/.claude`, non copia mai un login e copia la cronologia delle conversazioni solo con `--history`. [Copiare una configurazione esistente](/features/migrate) spiega la checklist, le opzioni e gli accessi ai server MCP.

## Server MCP

Claude Code salva i server MCP in `.claude.json`, insieme al login, quindi quel file non si può condividere. ccam tiene invece i server di un gruppo nel suo `mcp.json` e avvia Claude Code con `--mcp-config=<group>/mcp.json`:

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp list
```

Un server che aggiungi durante una sessione con `claude mcp add` resta in quell'account; al successivo avvio dell'account, ccam lo segnala insieme al comando che lo sposta nel gruppo (`ccam mcp import work gh`). I server che accedono con OAuth salvano l'accesso nel login di ciascun account, quindi accedi una volta per account con `/mcp`. [Server MCP condivisi](/features/mcp) spiega i comandi, la strategia `sync` e Remote Control.

## Due account nella stessa cartella

Gli account che condividono la cronologia delle conversazioni scrivono negli stessi file. Se avvii una seconda sessione di Claude Code in una cartella in cui è già in esecuzione un altro account dello stesso gruppo, ccam ti avvisa e chiede se continuare.

## Come funziona

I file coinvolti:

- `~/.config/ccam/config.toml`: le voci `[[group]]`, con `name`, `items`, `members` e, quando il nome della cartella è diverso, `dir`.
- `~/.local/share/ccam/profiles/<name>/`: la `CLAUDE_CONFIG_DIR` dell'account.
- `~/.local/share/ccam/groups/<folder>/`: le copie condivise.

Quando legge `config.toml`, ccam ricava dai gruppi di ogni account una cartella per ciascun elemento. Con cinque account ci vogliono circa 25 µs, quindi un avvio continua a leggere solo `config.toml`. Una configurazione in cui un account riceverebbe lo stesso elemento da due gruppi è un errore, e non parte nulla finché non la correggi.

Una modifica lavora su una copia della configurazione:

1. Il comando modifica la copia, che controlla il rispetto delle regole.
2. ccam confronta la configurazione vecchia con quella nuova e prepara un piano per ogni account i cui elementi cambiano. I piani vengono preparati uno dopo l'altro, e ognuno sa cosa metteranno nelle cartelle dei gruppi quelli precedenti, così solo il primo account sposta lì la propria copia. La prima copia del gruppo arriva, in quest'ordine: dalla cartella del gruppo (se ne ha già una), dall'account `--from`, dall'account predefinito, poi dagli altri account in ordine di numero.
3. ccam si rifiuta di procedere se uno di quegli account è in esecuzione, in qualunque modo sia stato avviato Claude Code (``work is running; quit Claude Code there first, then change the groups (`ccam agents` lists the sessions)``), e, su Windows senza Modalità sviluppatore, se un file richiederebbe un link.
4. ccam risolve i conflitti (chiedendo a te, o con `--prefer`), stampa il piano e chiede conferma.
5. Subito prima di salvare, ccam ricontrolla. Se un account è partito mentre ccam aspettava le tue risposte, la modifica si ferma; si ferma anche se nel frattempo un altro processo ccam ha cambiato gli stessi gruppi (`the groups changed while this plan waited; nothing was moved, make the change again`). ccam salva la nuova configurazione prima di spostare qualsiasi cosa e annota la modifica in `~/.local/state/ccam/group-change.json`. Se un passaggio si interrompe a metà, la nota resta: `ccam doctor --fix` completa la modifica nel suo ordine, con le risposte che avevi dato, passaggi MCP compresi, e fino ad allora non parte nessun'altra modifica ai gruppi (``the last group change stopped halfway; finish it with `ccam doctor --fix` first``).
6. ccam esegue per primi i passaggi MCP. Quando degli account tolgono le estensioni da un gruppo, ccam fa puntare gli elenchi dei plugin del gruppo alla cartella del gruppo, ovunque i loro percorsi passino per la cartella di un account (`group plugin lists:` nel piano). Poi esegue i piani in ordine. Ogni passaggio sposta i dati nel gruppo o nella cartella di backup; solo i file identici alla copia del gruppo vengono eliminati invece di finire nel backup.

ccam tiene un elenco dei percorsi consentiti per ogni elemento, e ciò che non vi compare non può mai arrivare a un gruppo. In più, ccam indica espressamente `.credentials.json` e `.claude.json` come file da non condividere mai, e si ferma con un errore interno se uno dei due compare nell'elenco. L'elemento `mcp` non ha percorsi: l'elenco dei server si trova dentro `.claude.json`, quindi la [condivisione dei server MCP](/features/mcp) passa per il `mcp.json` del gruppo.

Ecco cosa succede a una cartella, `projects/`, quando `side` inizia a condividere la cronologia e il gruppo ha già dei contenuti:

<!-- motion:share-on -->

Se il gruppo non ha ancora nulla in quel percorso, l'account è il primo a condividerlo e ccam sposta lì la sua cartella così com'è. Altrimenti sposta nel gruppo ogni file che il gruppo non ha, mentre i file presenti da entrambe le parti restano nella cartella dell'account, così il gruppo mantiene la sua versione. I file identici a quelli del gruppo vengono eliminati, e il piano indica quelli diversi (`Note: projects: 1 file differs from the group's copy (…); the group's is kept, the account's stays in …`).

La cartella dell'account passa poi in `.ccam-backup/<time>/`, dentro la cartella dell'account, e al suo posto compare un link. Se la voce del gruppo è a sua volta un link alla voce dell'account che sta entrando, è il contenuto dell'account a prenderne il posto nel gruppo. I file delle conversazioni prendono il nome dall'ID della sessione, quindi le cronologie di più account si uniscono senza scontri. I registri di `plugins/` salvano percorsi assoluti che passano per la cartella dell'account: ccam li fa puntare alla cartella del gruppo e unisce le voci dell'account a un registro che il gruppo ha già.

Uscire da un gruppo inverte il link:

<!-- motion:share-off -->

Per prima cosa ccam copia il contenuto attuale del gruppo in `.ccam-backup/incomplete-<name>`, nella cartella dell'account, e sostituisce il link solo quando la copia è completa. Se la copia si interrompe, il link resta al suo posto e `ccam doctor --fix` ripete la copia (il piano di questo completamento mostra `restore <entry>: … (copied back from the group before a stop)`). Il gruppo conserva il suo contenuto per gli altri account.

- ccam rimuove il link solo se punta ancora nella cartella dei gruppi come quando ha preparato il piano. Un percorso cambiato nel frattempo, per esempio un file vero dove c'era il link, resta com'è e la modifica si ferma.
- Con `--fresh`, ccam salta la copia.
- Un account che sposta un elemento in un gruppo la cui cartella è ancora vuota porta con sé una copia di ciò che vedeva, così mantiene i suoi file. La copia viene preparata in `<group>/.ccam-incomplete-<name>` finché non è completa.
- Un account che smette di condividere i server MCP mantiene quelli del gruppo: finiscono nel suo `.claude.json` (con un backup), tranne quando l'account ha già un server con lo stesso nome, che resta com'è. Con `--fresh`, invece, il piano elenca i server che smettono di caricarsi. Se l'account rientra, ccam rimuove le copie che nessuno ha modificato.
- Quando un account smette di condividere `extensions`, ccam fa anche puntare gli elenchi dei plugin del gruppo alla cartella del gruppo, là dove i loro percorsi passavano per la cartella dell'account che esce; per gli altri account, i percorsi riscritti portano agli stessi plugin.

Un singolo file presente da entrambe le parti con contenuti diversi è un conflitto:

<!-- motion:share-conflict -->

Per i file singoli come `settings.json` scegli tu; dentro le cartelle resta la copia del gruppo, e il piano indica i file diversi. Le scelte possibili dipendono dal file, e la prima è quella predefinita:

| File | Scelte |
| --- | --- |
| `history.jsonl` | `merge by line`, `keep group`, `use mine` |
| Altri file `.json` | `keep group`, `use mine`, `merge JSON` |
| Tutti gli altri | `keep group`, `use mine` |

`merge JSON` unisce gli oggetti in modo ricorsivo, unisce gli array senza duplicati e, quando le due parti danno valori diversi alla stessa chiave, tiene quello del gruppo, così gli altri account non vedono cambiamenti. Ogni scelta tranne `keep group` salva prima la copia del gruppo nella cartella `.ccam-backup/<time>/group/` dell'account. Il tuo file finisce sempre nel backup.

A ogni avvio ccam confronta ogni percorso dell'elenco con i gruppi dell'account, usando solo `lstat` e `readlink`. Se manca un link, lo crea sul momento. Un file vero dove dovrebbe esserci un link, un link che punta nel posto sbagliato o un link obsoleto fermano l'avvio e rimandano a `ccam doctor --fix`.

### Rinomina, rimozione e vecchio formato

- `ccam group rename` cambia solo la configurazione. La cartella mantiene il suo nome, che il gruppo registra come `dir`, quindi non si sposta nulla e non si può perdere nulla.
- `ccam group remove` rifiuta un gruppo che ha ancora account, a meno che tu non aggiunga `--leave`. In quel caso ogni account tiene una copia, e la cartella finisce in `~/.local/share/ccam/trash/`, se nessun altro gruppo la usa.
- Prima dei gruppi, `config.toml` conteneva una tabella `[profile.share]` per ogni account. ccam legge quel formato come se fossero gruppi, senza spostare nulla. Al primo salvataggio scrive il nuovo formato e conserva il vecchio file come `config.toml.bak`. Gli elementi condivisi dagli stessi account diventano un unico gruppo con il nome della cartella; gli altri ricevono nomi come `default-history` e continuano a usare la stessa cartella.

### Su Windows

Windows crea link simbolici solo in Modalità sviluppatore (Impostazioni > Sistema > Per sviluppatori) o per un amministratore. Senza questo diritto, una cartella condivisa diventa una giunzione di directory, che per Claude Code funziona allo stesso modo. Un file condiviso (`settings.json`, `CLAUDE.md`, `history.jsonl`) invece può essere solo un link simbolico, quindi ccam rifiuta una modifica ai gruppi che ne richiede uno prima di spostare qualsiasi cosa. Per lo stesso motivo, su Windows il primo `ccam add` crea il gruppo `default` con i soli `mcp` ed `extensions`, e lo segnala, mentre `ccam add --group` verso un gruppo che condivide impostazioni, memoria o cronologia viene rifiutato.

## Quando qualcosa si rompe

```sh
ccam doctor
ccam doctor --fix
```

Se un percorso condiviso è diventato un file normale, per esempio dopo che hai ripristinato un backup a mano, ccam si ferma prima di avviare Claude Code e rimanda a `ccam doctor --fix`. La riparazione ricollega il percorso al gruppo: il file diventa la copia del gruppo se il gruppo non ne ha una; altrimenti il gruppo tiene la sua, e la tua finisce in un backup che `--fix` ti indica. Anche una modifica ai gruppi rimasta a metà la completa `ccam doctor --fix` ([Controllare e riparare](/features/doctor)).

## Sicurezza e casi limite

- **Account in esecuzione.** ccam rifiuta una modifica mentre Claude Code è in esecuzione con uno degli account di cui sposta i file, perché la sessione continua a scrivere in quei file, che l'abbia avviata ccam o no (`claude` da solo, un IDE, le sessioni in background). Il controllo si ripete subito prima di salvare. Uscire da un gruppo o entrarci riguarda solo l'account indicato; smettere di condividere `extensions` riscrive anche i percorsi negli elenchi dei plugin del gruppo, senza cambiare a cosa portano per gli altri. `--dry-run` stampa comunque il piano.
- **Backup.** Ogni piano ha la sua cartella `.ccam-backup/<time>/` nella cartella dell'account. ccam non le elimina mai.
- **I tuoi link.** Se un percorso è già un link creato da te, per esempio verso un repository di dotfile, e il gruppo è vuoto, ccam copia nel gruppo la destinazione del link e sposta il link nel backup. La destinazione resta intatta.
- **Cartelle importate.** Un account registrato dove si trova con `ccam import` (come `~/.claude`) cambia sul posto, quindi anche `claude` da solo vede la modifica; il piano lo dice. Quando esce da un gruppo tiene sempre una copia, anche con `--fresh`, e `ccam remove` lo fa uscire dai gruppi proprio così prima di dimenticare l'account. Finché fa parte di un gruppo, i suoi file condivisi stanno nella cartella del gruppo: rimuovi l'account (o fallo uscire dai gruppi) prima di eliminare `~/.local/share/ccam`.
- **Due account in una cartella.** Gli account che condividono la cronologia scrivono negli stessi file. Quando un secondo account parte in una cartella in cui un altro è già in esecuzione, ccam avvisa e chiede conferma.
- **Modifiche a mano.** Se `members` elenca un nome che non è un account, ccam lo ignora e `ccam doctor` lo segnala. `local`, `on`, `off` e `none` non si possono usare come nomi di gruppo.

## Pagine correlate

- [Server MCP condivisi](/features/mcp)
- [Copiare una configurazione esistente](/features/migrate)
- [La dashboard](/features/dashboard)
- [Come funziona ccam](/docs/how-it-works)
- [Riferimento dei comandi](/docs/commands)
