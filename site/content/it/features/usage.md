---
title: "L'utilizzo di ogni account"
description: "ccam usage mostra insieme i limiti di 5 ore, settimanali e per modello di ogni account Claude Code, e ccam statusline porta account e utilizzo in Claude Code."
updated: 2026-12-30
order: 3
translation: machine
sourceHash: "2df40c687862"
---

`ccam usage` mostra, per tutti gli account insieme, quanto hanno già usato di ciascun limite: il limite di 5 ore, il limite settimanale e il limite settimanale proprio di ogni modello (come Fable). Usalo prima di iniziare un'attività lunga, o quando Claude Code avvisa che un limite è vicino, per vedere quale account ha ancora margine. `ccam statusline` mostra il nome dell'account e il suo utilizzo nella riga di stato di Claude Code mentre lavori. Per i token e i costi stimati che stanno dietro all'utilizzo, `ccam ccusage` esegue [ccusage](https://ccusage.com) sulle conversazioni di tutti gli account ([sotto](#tokens-and-costs-ccam-ccusage)).

## Utilizzo

### Tutti gli account insieme

```sh
ccam usage
ccam u
```

`ccam usage`, o in breve `ccam u`, consulta tutti gli account e mostra quanto ciascuno ha usato di ogni limite. Non accetta argomenti; accetta però `--dry-run`, perché non modifica nulla tranne la propria cache.

```console
$ ccam usage
 1 personal  9h 36m ago (cached)
   5-hour   ░░░░░░░░░░░░░░░░░░░░   0%
   Weekly   ██████████████░░░░░░  70%  resets in 2d 16h
   Fable    ██░░░░░░░░░░░░░░░░░░  12%  resets in 2d 16h
 2 work      just now (cached)
   5-hour   █████░░░░░░░░░░░░░░░  24%  resets in 2h 29m
   Weekly   ████████░░░░░░░░░░░░  41%  resets in 3d 11h
   Fable    ███████████░░░░░░░░░  55%  resets in 5d 2h
 3 side      access token expired; `ccam side` renews it when it starts
→ Most headroom: personal   (open it with ccam next --auto)
```

Ogni account ha una riga con il suo numero, il nome e l'età dei dati; `(cached)` significa che i numeri vengono da un file salvato e non dall'endpoint. Sotto, una riga per ogni limite mostra una barra di 20 celle, la percentuale e il tempo che manca all'azzeramento della finestra: `5-hour`, `Weekly` (tutti i modelli), poi la finestra settimanale propria di ogni modello, come `Fable`. Una finestra che l'account non ha mostra `-`. Una percentuale diventa gialla all'80% e rossa al 100%. In un terminale tutti gli account compaiono subito come `fetching…`, e ccam disegna le righe di ciascuno appena risponde.

Se Claude Code ha rifiutato una richiesta perché una finestra era piena, quella finestra resta al 100% fino all'azzeramento, a meno che una consultazione fatta almeno 5 minuti dopo il limite non mostri che c'è di nuovo margine ([la registrazione del limite](#the-limit-record)).

Un account senza login mostra `not logged in → ccam login <name>`, e un account con chiave API mostra `no limits (API)`. Per i login scaduti, vedi [sotto](#expired-logins).

L'ultima riga, che compare solo se hai più di un account, indica l'account che aprirebbe [`ccam next --auto`](/features/next), secondo regole quasi identiche: `auto_max_usage`, `auto_strategy`, le [priorità](/docs/account-selection#priority) con `use_priority = true`, le sessioni in esecuzione e l'organizzazione dell'account usato per ultimo, e mai un account con una finestra al 100% ([Come ccam sceglie un account](/docs/account-selection#choosing-by-usage)). A differenza di `ccam next --auto`, non controlla il login, quindi può indicare un account con il login scaduto. Con la strategia predefinita `headroom` la riga dice `→ Most headroom: <name>`; con `expiring`, `expiring-weekly` o `balance`, o quando una priorità ha deciso la scelta, riporta il motivo, per esempio `→ next --auto picks personal: its 5-hour window resets first, in 1h 12m (40% of its 5 hours used)`. Per continuare con quell'account quando arrivi a un limite, vedi [Continuare al limite](/features/next) e [Cambio automatico di account](/features/auto-switch).

### Tenere d'occhio i numeri

```sh
ccam usage --watch
ccam usage --watch=10
```

`--watch` ridisegna il report ogni 60 secondi finché non premi Ctrl+C, e `--watch=10` ogni 10 secondi. Anche un valore pari a 0 o inferiore vale 60. Il valore va dopo `=`: `--watch 10` viene rifiutato con un suggerimento.

### Prima gli account con margine

```sh
ccam usage --usable-first
```

`--usable-first` elenca per primi gli account con margine, poi quelli a un limite, a partire da quello che torna utilizzabile prima, poi quelli con utilizzo sconosciuto. Senza questa opzione gli account sono in ordine di numero.

Una riga settimanale termina con `ahead of pace` quando l'account ha usato almeno 15 punti in più della sua settimana rispetto alla parte di settimana già trascorsa. Nel primo giorno della settimana non compare.

### Dettagli e JSON

```sh
ccam usage -v
ccam usage --json
```

`-v` (`--verbose`) aggiunge sotto ogni account una riga `source:` che dice da dove vengono i suoi numeri (l'endpoint di utilizzo, Claude Code, la riga di stato, un file salvato o il limite di utilizzo segnalato da Claude Code). Quando una registrazione del limite prevale sui numeri, segue una riga come `Weekly full: Claude Code reported the usage limit 1h 0m ago, so 100% until the reset`.

`--json` stampa i report in JSON, per gli script: `name`, `slot`, `status`, `limits` (con `credits` quando l'account ha i crediti di utilizzo attivi), `source`, `at`, `error`, più `limited` e `limited_windows` quando una registrazione del limite porta delle finestre al 100%. Senza account stampa `[]`.

### Scegliere da dove vengono i numeri

```sh
ccam usage --source cache
ccam usage --source claude
ccam usage --no-cache
```

`--source` stabilisce come ccam ottiene i numeri:

- `live` interroga l'endpoint di utilizzo con il login di ciascun account. È il valore predefinito, a meno che `usage_source` in `config.toml` non indichi altro.
- `claude` fa consultare l'utilizzo a Claude Code, quindi ccam non invia alcun token ([sotto](#usage-from-claude-code-itself)).
- `cache` mostra solo i numeri salvati e non fa nessuna richiesta di rete.

Qualsiasi altro valore fallisce con `--source must be live, claude or cache`. ccam riusa una consultazione fatta da meno di 60 secondi invece di ripetere la richiesta; `--no-cache` la ripete comunque, tranne per un account a cui l'endpoint, dopo troppe richieste, ha detto di aspettare ([Da dove vengono i numeri](#where-the-numbers-come-from)).

### L'utilizzo letto da Claude Code stesso

Con `usage_source = "claude"` in cima a `config.toml` (sopra il primo `[[group]]`, `[[profile]]` o `[[folder]]`), oppure con `--source claude`, ccam non legge affatto il token di login. Per ogni account avvia `claude -p --input-format stream-json --output-format stream-json --verbose --safe-mode --no-session-persistence` nella cartella dell'account e invia sullo standard input la richiesta `get_usage` di Claude Code (Claude Code 2.1.270 o successivo). Claude Code consulta l'utilizzo con il proprio login e risponde con le finestre di 5 ore, settimanale e per modello.

`--safe-mode` impedisce che partano gli hook, i server MCP e i plugin dell'account, e nessuna sessione viene salvata. Ogni account richiede un avvio di Claude Code (circa un secondo), quindi questa fonte è più lenta di `live`. ccam interroga tutti gli account insieme, ciascuno con un timeout di 20 secondi, e la cache di 60 secondi vale come al solito.

Se il token di accesso di un login è scaduto o scade entro 5 minuti, il timeout sale a 50 secondi: Claude Code rinnova il token mentre si avvia, e un rinnovo interrotto può far perdere il login. Se ccam rinuncia a una consultazione, a un rinnovo del genere concede altri 5 secondi e poi chiede a Claude Code di uscire con SIGTERM; Claude Code aspetta allora altri 2 secondi per un rinnovo già iniziato (Windows non ha SIGTERM, quindi lì il processo viene terminato).

Un login scaduto del tutto mostra `` login expired → `ccam login <name>` `` senza avviare Claude Code. Claude Code contrassegna la richiesta come sperimentale: se smette di rispondere, ccam mostra i numeri salvati e `ccam doctor` lo segnala. Quando Claude Code risponde che la sua consultazione è fallita, ccam mostra i numeri salvati con `the usage endpoint gave Claude Code no usage (it may be refusing lookups for now)`, e non un piano senza limiti.

Con `--dry-run`, ccam non avvia Claude Code, perché Claude Code scrive nella cartella dell'account: mostra invece i numeri salvati. `usage_source` accetta `live` o `claude`; `cache` è solo un valore di `--source`.

### Utilizzo da un altro computer

```sh
ccam usage --json | ssh laptop ccam usage import - --hold 10m
```

Quando più computer usano gli stessi account, uno di loro può consultare l'utilizzo per tutti. `ccam usage import` legge l'output di `ccam usage --json` da un file, o dallo standard input con `-`, e abbina gli account per email e organizzazione. Nessun login viene letto o inviato. `--hold 10m` impedisce per 10 minuti al computer che riceve di consultare da sé quegli account (al massimo per un'ora); `--hold 0` annulla il blocco. Un output più vecchio di un'ora viene rifiutato, e un limite segnalato da Claude Code sul computer che riceve resta valido.

## Login scaduti

Un token di accesso dura qualche ora, e Claude Code lo rinnova quando si avvia. `ccam usage` non lo rinnova al posto tuo, perché rinnovare un login mentre una sessione di Claude Code lo sta usando potrebbe disconnettere quella sessione. Un account con il token di accesso scaduto mostra ``access token expired; `ccam <name>` renews it when it starts``, sopra gli eventuali numeri salvati: avvialo una volta con `ccam <name>` e Claude Code rinnoverà il token, oppure passa `--refresh`. La [dashboard](/features/dashboard) rinnova i token scaduti come fa `--refresh`. Un login scaduto del tutto, perché è scaduto il refresh token o perché Claude Code lo ha cancellato dopo un rifiuto del server, mostra `` login expired → `ccam login <name>` `` e richiede un nuovo login.

```sh
ccam usage --refresh
```

`--refresh` rinnova i token di accesso scaduti. Un login salvato nel Portachiavi di macOS lo rinnova Claude Code, che ccam avvia per un momento nella cartella dell'account: funziona quindi anche per gli account in esecuzione e importati, e di solito richiede pochi secondi (al massimo 50). Ogni altro login lo rinnova ccam da sé, ma solo per gli account che non hanno una sessione di Claude Code in esecuzione, comunque sia stata avviata, e mai in una `~/.claude` importata; può richiedere fino a 30 secondi ([Rinnovare i token](#renewing-tokens)). Non si può combinare con `--dry-run`, perché riscrive i token di login: `--dry-run cannot be combined with --refresh, which rewrites login tokens`.

## L'utilizzo nella riga di stato

```sh
ccam statusline install
```

Da quel momento Claude Code mostra il nome dell'account e il suo utilizzo nella riga di stato, per esempio:

```text
[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h
```

Ogni finestra ha una barra di 8 celle, riempita a ottavi di cella, poi la sua percentuale e, dopo `↻`, il tempo che manca all'azzeramento (`42m`, `1h52m`, `4d3h`). La barra e la percentuale sono verdi sotto il 70%, gialle dal 70% e rosse dal 90%; con `NO_COLOR` impostata non hanno colore. `Fable` è il limite settimanale di Fable dell'account, ricavato dai numeri che ccam ha salvato per l'account (la riga di stato non interroga mai l'endpoint di utilizzo); compare solo quando quei numeri lo includono e il suo azzeramento non è ancora passato. ccam lo attenua quando quei numeri hanno più di un'ora, a meno che la [registrazione del limite](#the-limit-record) non lo tenga al 100%; l'attenuazione resta anche con `NO_COLOR`, così un numero vecchio non sembra attuale. Dal 90% in su la riga suggerisce anche `→ ccam next --auto --continue`, a meno che non incorpori un tuo comando per la riga di stato. Se un account ha già un comando per la riga di stato, ccam lo mantiene e ci mette davanti il nome dell'account. La riga di stato salva anche i suoi numeri, che `ccam usage` usa quando l'endpoint non risponde ([il raccoglitore della riga di stato](#the-status-line-collector)).

`ccam statusline install` non accetta opzioni. Scrive il comando `ccam statusline` nel `settings.json` di ogni account. Quel comando legge dallo standard input il JSON che Claude Code passa alla riga di stato, e ha una sola opzione, `--wrap <command>`, che indica un comando per la riga di stato già esistente: ccam mette il nome dell'account davanti alla prima riga del suo output. Entrambi rifiutano `--dry-run` con `` --dry-run is not supported by `ccam statusline`; nothing was changed ``.

## Token e costi: `ccam ccusage`

`ccam usage` mostra quanta parte di ogni limite ha usato un account. [ccusage](https://ccusage.com), invece, conta i token e i costi stimati nei log delle conversazioni di Claude Code. Da solo cerca questi log soltanto in `~/.claude` e `~/.config/claude` (o nelle cartelle indicate da `CLAUDE_CONFIG_DIR`), quindi l'unico account di ccam che riesce a vedere è uno importato dov'è, in `~/.claude`. `ccam ccusage` lo esegue con `CLAUDE_CONFIG_DIR` impostata sulle cartelle di tutti gli account che hanno conversazioni, così un solo report li copre tutti:

```sh
ccam ccusage
ccam ccusage daily --breakdown
ccam ccusage claude monthly --json
```

`ccam ccusage` da solo stampa il report giornaliero di ccusage su tutti gli account. ccam legge prima le proprie opzioni; dal primo argomento che non è suo in poi, tutto passa a ccusage così come l'hai digitato: `daily --breakdown` aggiunge il costo per modello, e `claude monthly --json` riguarda solo Claude Code, mese per mese, in JSON. `ccam ccusage -- --help` mostra l'aiuto di ccusage stesso. L'unico argomento che ccam può modificare è `--config`, per `bun x` e `npx` (vedi sotto).

```sh
ccam ccusage -a work blocks --active
ccam ccusage -a work,side weekly
```

`-a` (`--account`) limita il report agli account che indichi, per nome o per numero, separati da virgole o ripetendo l'opzione. `blocks --active` mostra il blocco di 5 ore in corso, e ogni account ha il suo, quindi in quel caso indica un solo account.

Con Bun nel `PATH`, ccam esegue `bun x --bun ccusage`: Bun esegue il `ccusage` che hai installato, oppure lo scarica da npm, senza avviare Node.js. Senza Bun, ccam esegue `ccusage` se è installato, altrimenti `npx ccusage@latest`, che lo scarica. Bun e `npx` partono nella cartella di ccam (`~/.local/state/ccam/ccusage`), non in quella in cui ti trovi, così un progetto che sta lì non può decidere cosa eseguono tramite il suo `node_modules/.bin`, un `bin` nel suo `package.json` o un registry nel suo `.npmrc`. `ccam --dry-run ccusage` stampa il comando che eseguirebbe, compreso il `cd` in quella cartella, invece di eseguirlo. Se nessuno dei tre è disponibile, ti dice di installare Node.js, Bun o ccusage. Su Linux e macOS ccusage prende il posto di ccam; su Windows ccam lo aspetta ed esce con il suo codice di uscita. In WSL, ccam salta un `ccusage`, `bun` o `npx` che si trova su un'unità Windows, perché verrebbe eseguito come programma Windows, senza vedere le cartelle degli account; quando lì viene per primo un `ccusage` di Windows, ccam avvia quello installato in Linux, oppure lascia che Bun ne scarichi uno.

- Il report copre gli account la cui cartella contiene conversazioni (una cartella `projects`). Una conversazione che più account condividono tramite un gruppo conta una volta sola.
- Con `-a`, un account che condivide la cronologia tramite un gruppo porta con sé le conversazioni di tutto il gruppo, e ccam dice di chi sono: `ccam: work shares its conversation history with personal, so the report counts their conversations too`.
- ccusage riporta anche gli altri strumenti di programmazione che trova, come Codex, a meno che tu non ne indichi uno: `ccam ccusage claude daily` riguarda solo Claude Code.
- Quando lo esegue ccam, ccusage legge le sue impostazioni (`ccusage.json`) solo da `./.ccusage` e dalle cartelle degli account. Con `--config` indichi un altro file: `ccam ccusage daily --config ~/.config/claude/ccusage.json`. Dato che Bun e `npx` partono nella cartella di ccam, ccam passa loro `./.ccusage/ccusage.json` con `--config` quando quel file esiste e tu non ne indichi nessuno, e trasforma un `--config` relativo in un percorso completo. Gli altri percorsi relativi, come `--pi-path`, ccusage li legge allora a partire dalla cartella di ccam, quindi scrivili per intero.
- ccusage leggerebbe come due cartelle una cartella il cui percorso contiene una virgola, quindi ccam la rifiuta e indica l'account; usa `-a` per lasciare fuori quell'account.
- `ccusage` è un comando di ccam, quindi un account chiamato ccusage si avvia con `ccam run ccusage`; `ccam doctor` lo segnala.

## Token per prompt: `ccam tokens`

```sh
ccam tokens
ccam tokens --hours 72 --limit 0
ccam tokens -a work --json
```

`ccam tokens` conta i token inviati e ricevuti nelle ultime 24 ore, prima per account e poi per ciascuno degli ultimi 25 prompt, a partire dalle conversazioni presenti su questo computer. `--hours` guarda più indietro, `--limit` imposta quanti prompt elencare (0 per i soli totali) e `-a` si limita a un account. Mostra numeri, orari, modelli e nomi delle cartelle dei progetti, mai il testo di un prompt o di una risposta. Non richiede nessun altro programma; per i report per giorno, settimana o mese usa `ccam ccusage`. La [scheda Tokens](/features/dashboard#the-tokens-tab) della dashboard mostra i token per ora e per giorno, per seguire l'andamento nel tempo.

`COST` è quanto sono costati i token in dollari statunitensi ai prezzi di listino dell'API di Claude, richiesta per richiesta: input, letture dalla cache, scritture nella cache e output al prezzo del modello che ha risposto. È una stima da usare per confronto; un abbonamento non viene fatturato in base a essa. Un `+` dopo l'importo significa che sono escluse le richieste a un modello di cui ccam non conosce il prezzo, e `-` che lo sono tutte. I prezzi arrivano con ccam, quindi `ccam update` porta quelli dei modelli nuovi.

Quando gli account condividono la cronologia, ccam si basa sull'account che Claude Code ha scritto nella conversazione e sulla propria nota di ogni conversazione che ha spostato. Le richieste il cui account non risulta da nessuna delle due vengono elencate come `?`. Una conversazione che riprendi a mano con un altro account conta comunque per l'account con cui era iniziata.

## Come funziona

### Da dove vengono i numeri

I numeri arrivano da tre fonti:

- L'endpoint di utilizzo di Anthropic, `GET https://api.anthropic.com/api/oauth/usage`, chiamato con il login di ciascun account. Non è documentato pubblicamente e potrebbe cambiare; `ccam doctor` ti avvisa quando cambia formato.
- I valori che Claude Code passa al comando della riga di stato e che `ccam statusline` salva.
- La consultazione fatta da Claude Code stesso, con `usage_source = "claude"` ([sopra](#usage-from-claude-code-itself)).

ccam interroga tutti gli account contemporaneamente, ciascuno con una consultazione separata, e ridisegna le righe di un account appena risponde. La connessione può richiedere 2 secondi, e ogni account ha in tutto 3 secondi. Un account che fallisce o non risponde in tempo mostra i suoi numeri salvati, così un account lento non blocca mai gli altri. ccam non segue i reindirizzamenti, perché un reindirizzamento manderebbe il token da un'altra parte, e di una risposta legge al massimo 1 MB.

<!-- motion:usage-fetch -->

`personal` e `work` rispondono in tempo e mostrano numeri aggiornati. `side` impiega più di 3 secondi, quindi ccam mostra i suoi numeri salvati. Poi ccam disegna un blocco per account e sceglie l'account da indicare nell'ultima riga.

Per ogni singolo account, ccam fa questi controlli, in ordine:

<!-- motion:usage-cache -->

1. Con `--source cache`, passa direttamente ai numeri salvati.
2. Senza `--no-cache`, usa il risultato dell'endpoint salvato in `~/.local/state/ccam/usage/<name>.json` se è stato misurato meno di 60 secondi fa, e lo valuta rispetto all'ora attuale: una finestra che nel frattempo si è azzerata mostra 0%, e un file con una data nel futuro non conta come recente. Eseguire `ccam usage` due volte di fila costa una sola richiesta per account.
3. ccam legge il login da `.credentials.json` (o dal Portachiavi di macOS) senza modificarlo, e si limita alla parte `claudeAiOauth`. Senza un login con abbonamento l'account risulta `not logged in`, oppure `no limits (API)` quando `.claude.json` contiene una chiave API. Un login con il refresh token scaduto, o cancellato da Claude Code, mostra `` login expired → `ccam login <name>` `` e non viene consultato.
4. Un token di accesso scaduto non viene usato. Senza `--refresh`, l'account mostra i numeri salvati con ``access token expired; `ccam <name>` renews it when it starts``.
5. Altrimenti ccam chiama l'endpoint. Un 401 o un 403 conta come login scaduto (`login expired: authentication failed (401)`), mentre qualsiasi altro stato o una risposta che ccam non riesce a leggere conta come errore; in entrambi i casi si ripiega sui numeri salvati. Una consultazione interrotta con Ctrl+C dice `cancelled`. Un 429 significa che l'endpoint ha ricevuto troppe richieste per questo account: ccam scrive in `<name>.pause` quando chiedere di nuovo (`Retry-After`, oppure 5 minuti, al massimo un'ora), mostra i numeri salvati con `rate limited by the usage endpoint; asking again after 15:10` e fino ad allora non chiama l'endpoint per quell'account, nemmeno con `--no-cache`. Richiedere subito non farebbe che prolungare il limite di frequenza.
6. ccam scrive una risposta valida in `<name>.json`, insieme all'ora in cui l'ha misurata.

Per i numeri salvati, ccam prende la consultazione salvata più recente (`<name>.json`, oppure `<name>.claude.json` per le consultazioni di Claude Code) e, se `<name>.statusline.json` è stato scritto dopo, ci sovrappone le finestre di 5 ore e settimanale della riga di stato; le finestre per modello, che la riga di stato non ha, restano come le ha salvate la consultazione. Una finestra che si è azzerata dopo il salvataggio dei numeri mostra 0%, perché la vecchia percentuale non vale più. Per questo `personal`, nell'esempio, mostra `0%` senza orario di azzeramento.

L'endpoint ha due formati di risposta. Quello più recente ha un array `limits` con le voci `session` (5 ore), `weekly_all` e `weekly_scoped` (per modello). Quello più vecchio ha gli oggetti `five_hour`, `seven_day`, `seven_day_opus` e `seven_day_sonnet`. ccam li legge entrambi: prevale l'array `limits`, e i vecchi oggetti completano ciò che l'array non copre. Una risposta senza alcun limite conta come cambio di formato, e `ccam doctor` te lo segnala.

### La registrazione del limite

Quando Claude Code ferma un turno a un limite di utilizzo, l'hook del [plugin di ccam](/docs/install#claude-code-plugin) legge dalla conversazione la richiesta rifiutata: quale finestra era piena (5 ore, settimanale, Opus, Sonnet o Fable) e quando si azzera. Scrive queste informazioni in `~/.local/state/ccam/usage/<name>.limit.json`. ccam sovrappone la registrazione a tutto ciò che sa, da qualsiasi fonte: ogni finestra registrata conta come 100% fino al suo azzeramento, per quanto vecchi o bassi siano i numeri salvati, così `ccam next --auto`, `ccam pick`, `--fallback` e [`auto_switch`](/features/auto-switch) non scelgono di nuovo l'account prima di allora.

Un limite può finire prima dell'orario di azzeramento, per esempio quando usi un azzeramento del limite (`/limit-reset` in Claude Code). Per questo, se una consultazione dell'endpoint di utilizzo, fatta da ccam o da Claude Code almeno 5 minuti dopo il limite, mostra quella finestra sotto il 100%, prevale sulla registrazione per quella finestra. La riga di stato non conta. I 5 minuti servono a evitare che un account appena rifiutato venga scelto di nuovo in base a numeri che ancora non mostrano il limite.

Se ccam non sa nient'altro, l'account mostra solo la registrazione (`source: the usage limit Claude Code reported` con `-v`). L'hook non scrive registrazioni per le sessioni non presidiate (esecuzioni `-p` e sessioni in background), anche se `ccam agent` registra i limiti raggiunti dalle proprie esecuzioni, né per un blocco impostato da un'organizzazione (per esempio quando ha esaurito l'utilizzo o il limite di un gruppo è $0), che i suoi amministratori possono togliere in qualsiasi momento. Un `ccam login` in un altro account Claude cancella la registrazione; anche eliminare il file la cancella.

### Rinnovare i token

I refresh token ruotano: quando ne rinnovi uno ottieni un nuovo refresh token, e quello vecchio smette di valere. Se ccam rinnovasse il login mentre Claude Code è in esecuzione con lo stesso account, quella sessione verrebbe disconnessa. Per questo `ccam usage` legge i token ma non li scrive mai, a meno che tu non passi `--refresh`.

ccam non scrive mai nel Portachiavi di macOS. Per un login scaduto lì, avvia Claude Code nella cartella dell'account con la richiesta descritta [sopra](#usage-from-claude-code-itself): Claude Code rinnova il login mentre si avvia, con i propri lock, così le sessioni in esecuzione dell'account restano connesse. Poi ccam interroga l'endpoint di utilizzo con il token rinnovato. Un login può avere un solo rinnovo alla volta, e nel frattempo `ccam rename`, `remove` e `logout` si rifiutano di procedere. Dopo Ctrl+C, un rinnovo già iniziato ha altri 5 secondi prima che ccam chieda a Claude Code di uscire. Se dopo tutto questo il login risulta ancora scaduto, l'account mostra `token not renewed: still expired after running Claude Code`.

Per un login in `.credentials.json`, ccam:

1. rifiuta gli account registrati sul posto con `ccam import`, perché `claude` da solo potrebbe usare quel login a insaputa di ccam;
2. prende un file di lock, `~/.local/state/ccam/locks/profile-<name>.refresh.lock`, così due processi ccam non rinnovano mai entrambi lo stesso token; finché il lock è occupato, l'account mostra `token not renewed: another ccam process is using this login right now (a refresh, rename, remove or logout)`. Anche `ccam rename`, `remove` e `logout` prendono questo lock, e si rifiutano di procedere mentre è in corso un rinnovo;
3. con il lock acquisito, si rifiuta se è in esecuzione una sessione dell'account, comunque sia stata avviata (tramite ccam, con `claude` da solo, da un IDE, oppure una sessione in background e il daemon che la gestisce, che rinnova il login da sé), e salta la richiesta se un altro processo ha già rinnovato il token;
4. non invia nulla finché Claude Code tiene i propri lock di rinnovo nella cartella dell'account (`.oauth_refresh.lock`, `<folder>.lock`): vuol dire che Claude Code sta rinnovando quel login proprio in quel momento;
5. invia il refresh token all'endpoint dei token e aspetta la risposta fino a 30 secondi, lo stesso tempo che Claude Code concede ai propri rinnovi. Una volta inviata, la richiesta non viene mai interrotta, nemmeno con Ctrl+C: il server potrebbe aver già ruotato il refresh token, e il nuovo login arriva solo con la sua risposta. Ctrl+C o un hangup terminano le altre consultazioni, e ccam esce (con 130 dopo Ctrl+C) una volta salvata la risposta;
6. salva tenendo il lock di scrittura di Claude Code (`.storage-write.lock`) e modifica solo i campi del token in `.credentials.json`, così com'è in quel momento: ciò che Claude Code ha scritto nel frattempo (un accesso MCP) resta, un login che Claude Code ha rinnovato nel frattempo viene mantenuto, e un logout non viene mai annullato. Quando la risposta indica la durata del nuovo refresh token, ccam la salva come `refreshTokenExpiresAt`, come fa Claude Code.

Un rinnovo che non va a buon fine spiega il motivo, sulla riga dell'account o sopra i suoi numeri salvati: per esempio `token not renewed: a session is running`, oppure `login may be lost: …` quando una richiesta è partita ma la sua risposta non si è potuta usare o salvare, con il consiglio di eseguire `ccam login <name>` se poi Claude Code ti chiede di fare il login.

### Il raccoglitore della riga di stato

Claude Code esegue il comando della riga di stato e gli passa tramite pipe un documento JSON, da cui ccam legge il nome del modello e `rate_limits`:

<!-- motion:usage-statusline -->

1. ccam ricava l'account da `CCAM_PROFILE`, che imposta quando avvia Claude Code, oppure confrontando `CLAUDE_CONFIG_DIR` con le cartelle degli account.
2. ccam legge `rate_limits.five_hour` e `rate_limits.seven_day`. Il JSON non contiene limiti per gli account con chiave API, né prima della prima risposta della sessione; in quei casi non viene salvato nulla.
3. ccam scrive `~/.local/state/ccam/usage/<name>.statusline.json`, che `ccam usage` usa quando l'endpoint non risponde.
4. ccam stampa `[name] model  5h <bar> N% ↻<left>  7d <bar> N% ↻<left>`. Il modello viene omesso quando non è noto, e una finestra viene omessa quando il suo utilizzo non è noto; `Fable <bar> N% ↻<left>` li segue quando i numeri salvati hanno quella finestra (con un azzeramento non ancora passato), e la parte con `↻` viene omessa quando per una finestra non si conosce un azzeramento futuro. Con `--wrap`, esegue il tuo comando tramite `sh -c` con lo stesso input e ne stampa l'output come Claude Code mostra una riga di stato: tutte le righe non vuote, con `[name]` davanti alla prima. Se il comando fallisce, compare solo il nome dell'account. Su Windows esegue il comando come fa Claude Code: con Git Bash se è installato, altrimenti con PowerShell.
5. Quando l'utilizzo su 5 ore o quello settimanale arriva al 90% o oltre e c'è un altro account, una seconda riga sotto la prima mostra `→ ccam next --auto --continue`, per esempio `[work] Opus  5h ███████▌ 93% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`. L'output di un comando incorporato non riceve questo suggerimento.

Il comando incorporato non ha un limite di tempo proprio: Claude Code concede a un comando della riga di stato 10 minuti e interrompe un'esecuzione quando ne inizia una più recente, quindi un comando lento si comporta come farebbe senza ccam. Quando Claude Code termina ccam, termina anche il comando (su Linux e macOS insieme a tutti i processi che ha avviato).

`ccam statusline install` scrive `statusLine` nel `settings.json` di ogni account e mantiene le altre chiavi dell'oggetto, come `padding`, `refreshInterval` e `hideVimModeIndicator`. Quando un account ha già un comando per la riga di stato, ccam lo conserva come `--wrap '<old command>'`; su Windows come `--wrap-base64 <base64>`, che non richiede virgolette in nessuna delle due shell. Se la riga di stato esegue già ccam (da un altro percorso, o tra virgolette come la scriveva una versione precedente), ccam la sostituisce invece di incorporarla, e conserva il comando che quella incorporava.

Su Windows ccam scrive il proprio percorso con le barre normali e `~` per la cartella home (`~/.local/bin/ccam.exe statusline`), una forma che capiscono sia Git Bash sia PowerShell. Un percorso che richiede virgolette lo scrive per intero, nel formato della shell usata da Claude Code: `'…'` per Git Bash, `& '…'` per PowerShell. Un `settings.json` condiviso tramite un gruppo viene scritto una volta sola, attraverso il suo link, così lo ricevono tutti gli account del gruppo. Se riesegui il comando, stampa `(already set)` per i file che usano già ccam.

## Sicurezza e casi limite

- `ccam usage` non modifica mai un file di token, a meno che tu non passi `--refresh`. Quando un token di accesso è scaduto, avvia l'account una volta con `ccam <name>` e Claude Code lo rinnova. Un login scaduto del tutto richiede `ccam login <name>`.
- `--refresh` non tocca mai il file di login di un account in esecuzione (nemmeno quando Claude Code è stato avviato senza ccam) o importato, e lascia a Claude Code i login nel Portachiavi. Un rinnovo rifiutato mostra i numeri salvati e il motivo (`token not renewed: …`).
- L'endpoint di utilizzo non è documentato pubblicamente e potrebbe cambiare. Se succede, vedi comunque i numeri salvati, e `ccam doctor` segnala il cambio di formato.
- Senza numeri salvati e senza risposta, la riga dell'account mostra `lookup failed:` e il motivo, per esempio `no saved usage` con `--source cache`.
- I file di cache contengono solo percentuali e orari di azzeramento, mai token.

## Pagine correlate

- [Come ccam sceglie un account](/docs/account-selection)
- [Continuare al limite](/features/next)
- [Cambio automatico di account](/features/auto-switch)
- [Cosa fare quando Claude Code raggiunge il limite di utilizzo](/guides/usage-limit-workflow)
- [Riferimento dei comandi](/docs/commands)
