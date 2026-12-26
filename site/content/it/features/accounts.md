---
title: "Aggiungere account"
description: "Aggiungi account Claude Code con ccam add, accedi da una macchina remota, registra le cartelle esistenti con ccam import, elenca, rinomina e rimuovi account."
updated: 2026-12-26
order: 1
translation: machine
sourceHash: "710d1d1f0a06"
---

Ogni account di ccam è una cartella di configurazione di Claude Code a sé, con il proprio login. `ccam add` crea un account ed esegue il login, mentre `ccam import` registra una cartella che hai già, come `~/.claude`. Questa pagina spiega anche come elencare, rinominare e rimuovere gli account.

## Utilizzo

Quando un comando accetta `<name|number>`, puoi indicare il nome dell'account o il suo numero di slot (la colonna `#` di `ccam list`). `ccam list` e `ccam completion` non modificano nulla, quindi accettano `--dry-run`. I comandi che modificano gli account (`add`, `login`, `logout`, `use`, `rename`, `remove` e `import`) lo rifiutano con `` --dry-run is not supported by `ccam add`; nothing was changed `` (con il nome del comando usato).

### Aggiungere un account

```sh
ccam add
```

In un terminale e senza opzioni, `ccam add` apre una procedura guidata con questi passi:

1. il nome dell'account, se non l'hai già indicato;
2. come accede l'account: con un login di Claude subito, con una chiave API o con un login di Claude più tardi;
3. a quali gruppi unirsi, con `default` già selezionato (se non esiste ancora nessun gruppo, mostra cosa condividerà il gruppo `default`);
4. `Create a shortcut command for work? [y/N]`;
5. un riepilogo da confermare.

`Esc` torna al passo precedente. Dopo il riepilogo, ccam crea l'account e, se hai scelto il login di Claude subito, avvia `claude auth login`, che apre la pagina di accesso nel browser.

```sh
ccam add work --shortcut ccwork
ccam add side --no-login --group default --group team
```

Con una qualsiasi tra `--group`, `--no-group`, `--shortcut` e `--no-login`, oppure senza un terminale (per esempio da una pipe), la procedura guidata non parte e il nome diventa obbligatorio. ccam tratta ogni opzione così:

- `--shortcut <command>`: prima di creare qualsiasi cosa, ccam verifica il nome del comando secondo le [regole delle scorciatoie](/features/shortcuts), e crea il comando in `~/.local/bin` come ultimo passo. Senza questa opzione non crea nessuna scorciatoia.
- `--group <group>`: l'account entra in questo gruppo invece che in `default`. Ripeti l'opzione per farlo entrare in più gruppi. ccam crea `default` se non esiste, ma rifiuta qualsiasi altro gruppo che non esista ancora e rimanda a `ccam group add`.
- `--no-group`: l'account non entra in nessun gruppo e non condivide nulla.
- `--no-login`: ccam crea l'account senza fare il login. Potrai accedere in seguito con `ccam login <name>`.
- `--api --key-from <source>`: l'account usa una chiave API invece di un login di Claude ([Account con chiave API](/features/api)).

I nomi degli account sono lunghi da 1 a 32 caratteri, scelti tra `a-z`, `0-9`, `-` e `_`, e iniziano con una lettera o una cifra. Un nome non può essere composto solo da cifre, perché `ccam 2` indica lo slot 2. Non può nemmeno coincidere con un comando di ccam (`add`, `list`, `ls`, `run`, `use`, `next`, `usage`, `u`, `share`, `mcp`, `login`, `logout`, `rename`, `remove`, `rm`, `import`, `migrate`, `doctor`, `shims`, `shortcut`, `completion`, `help`, `version`, `statusline`, `update`, `uninstall`, `folder`, `pick`, `ext`, `group`, `groups`, `hook`, `agent`, `agents`, `attach`, `ccusage`), così `ccam <name>` non è mai ambiguo.

Il primo account che aggiungi diventa l'account predefinito. Senza `--group`, un nuovo account entra nel gruppo `default`. Il primo account crea il gruppo, che condivide server MCP, impostazioni, `CLAUDE.md` ed estensioni; vedi [Condivisione tra account](/features/share). Su Windows i file si possono collegare solo in Modalità sviluppatore. Senza questa modalità, il primo account crea `default` con i soli `mcp` ed `extensions` e lo segnala (`Note: files can be linked on Windows only in Developer Mode (Settings > System > For developers), so group default shares only mcp, extensions. …`), e ccam rifiuta `--group` con un gruppo che condivide impostazioni, memoria o cronologia.

### Accedere da una macchina remota

Tramite SSH, la parte di `claude auth login` che passa dal browser può non funzionare. Claude Code aspetta l'accesso su un server di callback che gira sulla macchina remota (`http://localhost:<port>/callback`), ma il browser che completa l'accesso è sul tuo computer: lì quell'indirizzo non porta da nessuna parte e il browser mostra un errore come `ERR_CONNECTION_REFUSED`. L'indirizzo contiene comunque il codice monouso, quindi ccam può inoltrarlo:

<!-- motion:accounts-relay -->

ccam non cede il tuo terminale a Claude Code. Collega lo standard input di Claude Code a una pipe e ci copia ogni riga che digiti, così anche un codice incollato al prompt `Paste code here` di Claude Code arriva a destinazione. Quando una riga è un indirizzo di callback, ccam lo accetta solo se l'host è `localhost`, `127.0.0.1` o `[::1]`, se c'è una porta, se il percorso è `/callback` e se sono presenti sia `code` sia `state`; `http://` si può omettere. Poi ccam richiede quell'indirizzo sul server, con un timeout di 10 secondi e senza seguire i reindirizzamenti, proprio come avrebbe fatto il browser. La richiesta raggiunge il server di callback del `claude auth login` in attesa (la linea tratteggiata nel diagramma). Claude Code riceve il codice e salva il login, che su Linux finisce in `.credentials.json` nella cartella dell'account. Una riga incollata non può mai portare ccam a contattare un altro host.

Prima che inizi il login, ccam stampa:

```text
On a remote machine? If your browser ends up on an http://localhost:…/callback page that does not load, paste that address here.
```

Se l'inoltro riesce, stampa `→ Passed the sign-in to Claude Code on this machine.`

Mentre il login aspetta un input da un terminale, ccam disattiva l'eco e la modalità di riga del terminale e mostra un `*` per ogni carattere che digiti, così un codice o un indirizzo di callback incollato non compare sullo schermo. La modifica della riga la gestisce ccam stesso: `Enter` invia la riga, `Backspace` cancella un carattere e `Ctrl+D` su una riga vuota chiude l'input. Il terminale torna com'era quando il login finisce, e anche con `Ctrl+C`, `SIGTERM` o `SIGHUP`, che continuano a terminare ccam. Se standard input e standard error non sono un terminale, le righe vengono copiate così come arrivano.

### Registrare una cartella che hai già

```sh
ccam import
ccam import ~/.claude-ops --name ops
```

`ccam import` registra una cartella dove si trova, come `dir` in `config.toml`, invece di crearne una nuova. Non la sposta e non la copia mai: con un refresh token copiato, le copie si disconnetterebbero a vicenda.

Se non indichi una cartella, cerca le cartelle `~/.claude` e `~/.claude-*` non ancora registrate e chiede conferma per ciascuna; con `-y` o `--yes` importa senza chiedere tutte quelle che trova. I nomi derivano dalla cartella (`~/.claude` diventa `main`, `~/.claude-work` diventa `work`, `~/.claude-2` diventa `acct2`). Se ccam non riesce a ricavare un nome, o il nome è già occupato, elenca la cartella insieme al comando con `--name` da eseguire. Se una delle cartelle trovate non si può importare, ccam la segnala come `Skipped <path>: <reason>` e importa le altre.

`ccam import ~/.claude-ops --name ops` registra solo quella cartella, come `ops`; senza `--name`, il nome deriva dalla cartella come sopra. `--name` funziona solo insieme a una cartella, quindi `ccam import --name ops` viene rifiutato con `--name needs a folder: ccam import <folder> --name ops`.

ccam fa prima tutte le domande, poi ricarica `config.toml` e registra le cartelle, così le modifiche salvate nel frattempo da altri comandi ccam non vanno perse. Le righe `✓` compaiono dopo il salvataggio.

Senza `CLAUDE_CONFIG_DIR`, Claude Code tiene `.claude.json` nella tua cartella home, accanto a `~/.claude`. Per questo, quando importi `~/.claude` e la cartella non ha un `.claude.json` suo, ccam crea il link `~/.claude/.claude.json` che punta a `~/.claude.json`. Così `claude` da solo e `ccam main` vedono lo stesso account.

Se invece `~/.claude` ha un proprio `.claude.json` oltre a `~/.claude.json`, ccam li lascia entrambi e lo segnala. `ccam main` userebbe quello interno e `claude` da solo quello esterno, quindi dati del login e server MCP resterebbero separati. Per tenerne uno solo, sostituisci il file interno con un link (lo segnala anche [doctor](/features/doctor)).

Quando la cartella contiene lo stesso login di un account già registrato (una cartella copiata), ccam lo segnala: chi rinnova il login per primo disconnette l'altro, quindi esegui `ccam login <name>` prima di usarla.

Gli account importati non fanno parte di nessun gruppo finché non li aggiungi a uno (`ccam group join <group> <name>`), e ccam non crea scorciatoie per loro.

### Elencare gli account e scegliere quello predefinito

```sh
ccam list
ccam list --json
ccam use 2
```

`ccam list` (o `ccam ls`) mostra slot, nome, scorciatoia, email, gruppi e ultimo uso, con `*` davanti all'account predefinito. L'email è quella con cui la cartella ha il login in questo momento (letta dal suo `.claude.json`); se è diversa da quella registrata da ccam, quest'ultima compare dopo, come `(was …)`:

```console
$ ccam list
   #  Name      Shortcut  Email             Groups        Last used
*  1  work      ccwork    user@example.com  default team  -
   2  personal  -         me@side.dev       default       -
```

```console
$ ccam list
   #  Name      Shortcut  Email                                     Groups   Last used
*  1  work      ccwork    other@company.com (was work@example.com)  default  2m ago
```

Quando gli account appartengono a più di un'organizzazione, `ccam list` aggiunge una colonna `Organization` (per i piani personali mostra `personal`).

`ccam list --json` stampa gli account in JSON, per gli script. Ogni account è un oggetto con `slot`, `shortcut`, `name`, `email` (quella del login attuale, come nella tabella), `default`, `dir`, `last_used` (assente se l'account non è mai stato avviato), `groups`, `share`, `plan` e `org`. `share` associa ogni elemento (`mcp`, `settings`, `memory`, `extensions`, `history`) al gruppo da cui proviene, oppure a `"local"`.

`ccam use 2` rende predefinito l'account nello slot 2, cioè quello che parte quando non indichi un nome e per la [cartella](/features/folder) in cui ti trovi non è impostato un account. Modifica solo `default` in `config.toml` e non accetta opzioni.

### Rifare il login e disconnettersi

```sh
ccam login work
ccam login --expired
```

`ccam login work` rifà il login dell'account esistente `work`, come fa `ccam add` ([Come funziona](#how-it-works), passi 5 e 6). Claude Code usa l'email solo come suggerimento per la pagina di login, quindi potresti ritrovarti con il login in un account Claude diverso da prima; ccam confronta il nuovo login con `[profile.login]` e te lo segnala (`ccam: this login is other@company.com, but work was dev@company.com before.`). Tiene il nuovo login e ti spiega come annullarlo: ``To undo it, run `ccam login work` again and sign in as dev@company.com.``

Un login in un altro account Claude cancella anche la [registrazione del limite](/features/usage#the-limit-record) dell'account, perché quei limiti erano dell'altro account Claude. Quando un altro account ccam ha il login nello stesso account Claude, ccam avverte che i due condividono i limiti di utilizzo.

`ccam login --expired` fa il login, uno dopo l'altro, in tutti gli account che non l'hanno mai fatto o il cui login è scaduto: il refresh token è scaduto, oppure Claude Code ha cancellato il login dopo un rifiuto del server. Prima di aprire il primo browser, controlla che `config.toml` si possa salvare. `--expired` è l'unica opzione di `ccam login`.

```sh
ccam logout side
```

`ccam logout side` esegue `claude auth logout` nell'account e cancella l'email salvata; la registrazione del login resta, così ccam la usa per verificare il login successivo. Claude Code revoca il login ed elimina ciò che conserva per l'account, compresi gli accessi ai server MCP. Per questo ccam ti avvisa e chiede conferma quando:

- il login contiene accessi a server MCP;
- l'account è in esecuzione (anche le sue sessioni vengono disconnesse);
- la cartella di un altro account contiene lo stesso login (una cartella copiata), che il logout revoca a sua volta.

Per esempio:

```console
$ ccam logout side
Logging out also removes side's MCP server sign-ins (linear); sign in to them again with /mcp.
Log out side? [y/N]
```

Con `-y` o `--yes` il logout avviene senza domande. Per passare a un altro account Claude basta `ccam login <name>`, che mantiene gli accessi MCP.

### Rinominare e rimuovere gli account

```sh
ccam rename side personal
ccam remove personal
```

`ccam rename side personal` dà all'account `side` il nome `personal`. La cartella, lo stato che ccam conserva sotto il nome dell'account e le note di sessione passano al nuovo nome; se l'account era quello predefinito, lo resta, e il suo comando scorciatoia mantiene il proprio nome e continua a funzionare. Il comando non accetta opzioni.

`ccam remove personal` chiede prima conferma. Poi, se la cartella l'ha creata ccam, disconnette l'account; infine sposta la cartella nel cestino in `~/.local/share/ccam/trash/` ed elimina la scorciatoia dell'account. Con `-y` o `--yes` la rimozione avviene senza domande. Un account registrato con `ccam import` mantiene la propria cartella e il login ([Sicurezza e casi limite](#safety-and-edge-cases)).

Entrambi i comandi si rifiutano di procedere mentre Claude Code è in esecuzione con quell'account. [Rinomina e rimozione](#rename-and-remove) elenca cosa viene spostato, in quale ordine e quando la cartella mantiene il vecchio nome.

### Completamento nella shell

```sh
ccam completion zsh > "${fpath[1]}/_ccam"
```

`ccam completion zsh` stampa uno script di completamento per zsh che completa anche i nomi degli account; l'esempio lo salva nella prima cartella del `fpath` di zsh. `bash`, `fish` e `powershell` funzionano allo stesso modo, mentre con qualsiasi altra shell il comando fallisce con `only bash, zsh, fish and powershell are supported`.

## Come funziona

Aggiungere un account vuol dire, in quest'ordine: crearne la cartella, unirlo ai suoi gruppi, salvare la configurazione, fare il login e creare la scorciatoia. Quando esegui `ccam add work --shortcut ccwork`, ccam segue questi passi:

<!-- motion:accounts-add -->

1. ccam controlla il nome e la scorciatoia prima di creare qualsiasi cosa.
2. ccam crea `~/.local/share/ccam/profiles/work/` con permessi `0700` e assegna all'account il numero di slot libero più basso, così il numero di un account rimosso viene riutilizzato. Il primo account diventa quello predefinito.
3. L'account entra nei suoi gruppi (`default`, salvo diversa indicazione di `--group` o `--no-group`; il primo account crea `default`) e ccam collega ai gruppi la nuova cartella vuota, per esempio `settings.json` a `groups/default/settings.json`. Se questo passo fallisce, ccam rimuove la nuova cartella, perché una cartella rimasta bloccherebbe ogni nuovo tentativo con `folder already exists`.
4. ccam salva l'account in `~/.config/ccam/config.toml` passando da un file temporaneo, `fsync` e `rename`, così un crash non lascia mai una configurazione scritta a metà.
5. ccam avvia `claude auth login` con `CLAUDE_CONFIG_DIR` impostata sulla cartella dell'account e con `--email` seguito dall'ultima email dell'account, così la pagina di login è già compilata. Se il login non riesce, l'account resta: ccam stampa l'errore e ti dice di eseguire `ccam login work` più tardi.
6. ccam legge `oauthAccount` da `profiles/work/.claude.json`: l'email, gli ID dell'account e dell'organizzazione, il nome dell'organizzazione e il piano (`claude_max`, `claude_team` …). Quel file può pesare diversi megabyte, quindi ccam cerca solo quella chiave invece di analizzare tutto il file. Questi dati finiscono in `[profile.login]` dentro `config.toml`.
7. ccam collega `~/.local/bin/ccwork` al binario di ccam, che all'avvio cerca `argv[0]` in `config.toml`, e registra il link in `~/.local/state/ccam/shortcuts.json`. Se il link non si può creare, l'account viene aggiunto lo stesso: ccam spiega il motivo (`Could not create shortcuts: …`) e il riepilogo mostra `shortcut: ccwork (not created; see above)`.

Un login può richiedere minuti, e nel frattempo un altro processo ccam potrebbe salvare la configurazione. Per questo i comandi che restano in attesa ricaricano `config.toml`, applicano solo la modifica che li riguarda (qui, l'email) e salvano. Per lo stesso motivo, `ccam remove` ricarica la configurazione dopo la sua domanda.

### Rinomina e rimozione

`ccam rename` e `ccam remove` agiscono sulla cartella dell'account e su ciò che ccam conserva altrove con il nome dell'account, cioè:

- `~/.local/state/ccam/last-used/<name>`;
- `~/.local/state/ccam/mcp/<name>`;
- le cache dell'utilizzo `~/.local/state/ccam/usage/<name>.json` e `<name>.statusline.json`;
- la registrazione del limite `<name>.limit.json`;
- le note di sessione in `~/.local/state/ccam/handoff/<name>/`.

`ccam remove work` li gestisce in quest'ordine:

<!-- motion:accounts-remove -->

1. Se l'account è in esecuzione, `ccam remove` si rifiuta subito; altrimenti chiede conferma e, dopo la risposta, ricontrolla (così si accorge di una sessione avviata mentre la domanda era aperta).
2. Prima di modificare qualsiasi cosa, controlla che `config.toml` si possa salvare.
3. Se l'account condivide le estensioni, ccam riscrive i file `installed_plugins.json` e `known_marketplaces.json` del gruppo, perché in quei file Claude Code salva percorsi assoluti dei plugin, che possono passare per la cartella di questo account.
4. Poi ccam disconnette l'account, se è gestito (cioè se ccam ne ha creato la cartella, a differenza di un account registrato con `ccam import`): esegue `claude auth logout` nella sua cartella, così nel cestino non resta un login funzionante (né, su macOS, in un elemento del Portachiavi con il nome della cartella, che un futuro account con lo stesso nome erediterebbe). Questo passo viene saltato per un account con chiave API e quando la cartella di un altro account contiene lo stesso login, che il logout revocherebbe a sua volta. Se il logout non riesce, ccam lo segnala e la rimozione prosegue.
5. ccam sposta la cartella in `~/.local/share/ccam/trash/<name>-<time>/`, toglie l'account da `config.toml`, elimina i percorsi elencati sopra, così un futuro account con lo stesso nome non li eredita, e rimuove il link della scorciatoia: `✓ side removed (folder moved to /home/you/.local/share/ccam/trash/side-20261023-212306; logged out first)`.

Se alla fine `config.toml` non si può salvare, ccam rimette la cartella al suo posto. Per recuperare un account rimosso, riporta la cartella fuori dal cestino e rifai il login.

`ccam rename` rinomina la cartella e, nel suo `plugins/`, riscrive i percorsi dei plugin dalla vecchia cartella alla nuova. Sposta i percorsi elencati sopra sul nuovo nome, e l'account resta quello predefinito se lo era già. Aggiorna anche le note di sessione, così `ccam next --continue` le trova ancora. Il comando scorciatoia mantiene il suo nome. Se la riscrittura dei plugin fallisce, o `config.toml` non si può salvare, ccam ridà alla cartella il nome di prima.

Su macOS, e su Windows quando Claude Code conserva i login in Gestione credenziali, la cartella stessa mantiene il vecchio nome: il login e gli accessi MCP sono salvati sotto il percorso della cartella, e una cartella spostata perderebbe il login. La configurazione registra allora la cartella come `folder` accanto al nuovo nome, e ccam scrive `its folder stays …: the macOS Keychain keeps the login under the folder's path`.

## Sicurezza e casi limite

- `ccam rename` e `ccam remove` si rifiutano di procedere mentre l'account è in esecuzione, con ``work is running; quit its Claude Code sessions first (`ccam agents` lists them, `ccam work stop <id>` ends a background one)``, perché la sessione continua a scrivere nella cartella. Il controllo riconosce Claude Code comunque sia stato avviato: tramite ccam, con `claude` da solo, da un IDE, e anche le sessioni in background con il loro daemon.
- `ccam rename`, `ccam remove` e `ccam logout` si rifiutano anche mentre un altro processo ccam rinnova o modifica quel login: ``another ccam process is using the login of work right now (a refresh, rename, remove or logout); try again in a moment``.
- Mentre un altro processo ccam sta modificando i gruppi, `ccam rename` e `ccam remove` si rifiutano con `another ccam process is changing the groups right now; try again when it is done`; se una modifica si è interrotta a metà, con ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.
- Su un account importato, `ccam remove` mantiene la cartella e il suo login, così `claude` da solo continua a usarli. Se l'account fa parte di gruppi, prima li lascia come farebbe `ccam group leave`: ogni elemento condiviso diventa, nella cartella, una copia di quello del gruppo, e i server MCP del gruppo finiscono nel suo `.claude.json`. Poi ccam ne annulla la registrazione: `✓ main unregistered (folder ... left in place; it left its groups with a copy of what they share)`. I backup del suo `.claude.json` creati da ccam vengono spostati in `<folder>/.ccam-backup/mcp-<time>`; se non si possono spostare, restano in `~/.local/state/ccam/mcp/<name>/backups` e il messaggio lo dice. La tua `~/.claude` non finisce nel cestino.
- Due account non possono avere la stessa cartella: un `config.toml` che indica due volte la stessa cartella non si carica.
- `ccam add` rifiuta un nome la cui cartella esiste già in `profiles/` e rimanda a `ccam import`. Su macOS si ferma anche quando il Portachiavi contiene ancora, per il percorso della nuova cartella, un login o degli accessi MCP lasciati da una versione precedente di ccam, e indica il comando `security delete-generic-password` che li rimuove. Se `config.toml` non si può salvare, ccam rimuove di nuovo la cartella appena creata.
- `ccam import` rifiuta una cartella già registrata, un percorso che non è una cartella e un nome già in uso. ccam avverte anche quando la cartella è una copia di `~/.claude` (lo stesso login), anche se `~/.claude` stessa non è registrata.
- `ccam logout` chiede conferma quando l'account è in esecuzione; `ccam login` non fa questo controllo.
- Se l'inoltro non riesce a raggiungere Claude Code, per esempio perché il login è già terminato, ccam stampa `ccam: could not pass the sign-in to Claude Code:` con il motivo. Un errore HTTP di solito significa che il codice è scaduto: avvia di nuovo il login.

## Pagine correlate

- [Prima configurazione](/docs/quick-start)
- [Cambiare account](/features/launch)
- [Comandi scorciatoia](/features/shortcuts)
- [Condivisione tra account](/features/share)
- [Account con chiave API](/features/api)
