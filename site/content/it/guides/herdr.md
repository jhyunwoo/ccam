---
title: "Usare herdr e l'app Herdr con ccam"
description: "Usa ccam in herdr o nell'app Herdr. Vedi quale account usa ogni pannello, ritrova le conversazioni dopo un riavvio e dai lavoro ad altri account."
updated: 2026-12-14
order: 0
translation: machine
sourceHash: "1cadc7d6865d"
---

[herdr](https://github.com/ogulcancelik/herdr) e l'app Herdr mettono più sessioni di Claude Code su un solo schermo. ccam funziona con entrambi, così ogni sessione mantiene il proprio account. Ottieni tre cose:

- Puoi capire con quale account gira ogni sessione.
- Dopo un riavvio, una sessione torna con lo stesso account, nella stessa conversazione.
- Una sessione può dare un'attività ai tuoi altri account, in una finestra dove la vedi lavorare.

Senza ccam non succede niente di tutto questo:

- Ogni sessione è semplicemente `claude`, quindi non puoi distinguere gli account.
- Dopo un riavvio, herdr riapre una sessione con un semplice `claude --resume`. Questo usa `~/.claude` invece della cartella dell'account, quindi la conversazione non viene trovata oppure si apre con l'account sbagliato.
- Dopo un riavvio, l'app Herdr riporta un terminale come una shell vuota.
- Un'attività data a un altro account gira fuori dalla tua vista.

## Quale dei due usi?

Sono due programmi diversi.

| | herdr | App Herdr |
| --- | --- | --- |
| Cos'è | Un multiplexer di terminale per agenti di programmazione. Il suo comando è `herdr`. | Un'app desktop. Il suo motore è herdr-core. I suoi comandi sono `herdr-app` e `hc`. |
| Claude Code gira in | Un pannello | Un terminale (una scheda) |
| Sei al suo interno quando | `echo $HERDR_ENV` stampa `1` | `echo $HC_TERMINAL_ID` stampa un indirizzo come `t1w` |

Se herdr gira dentro un terminale dell'app Herdr, ccam lo tratta come herdr. Questa pagina riporta una volta sola i passaggi che sono uguali e segna quelli che differiscono.

Gli esempi usano due account, `c2` e `c3`. Usa i nomi dei tuoi account; `ccam list` li mostra.

## Configurarlo

Ti serve una versione di ccam successiva alla 0.20.0 e, in più, una delle due cose seguenti: herdr 0.9.2 o successivo, oppure l'app Herdr (verificato con l'app Herdr 0.1.21). Esegui `ccam update` per avere l'ultimo ccam. Poi installa il plugin dentro Claude Code:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Il plugin esegue `ccam hook herdr` quando parte una sessione e quando finisce un turno. Per questo `ccam` deve trovarsi nel `PATH` che vede Claude Code.

Installa il plugin una volta sola. Lo caricano tutti gli account che condividono le estensioni tramite un gruppo, come fa il gruppo `default`. `ccam ext` mostra quali sono ([plugin per Claude Code](/docs/install#claude-code-plugin)).

Non c'è nessuna impostazione da attivare. Una sessione che non è in herdr né nell'app Herdr non ne risente.

Per dare lavoro ad altri account, installa anche il plugin `ccam`. La sua skill dice a Claude Code quando e come farlo:

```sh
/plugin install ccam --marketplace jhyunwoo/ccam
```

### Avviare ogni sessione con ccam

Apri un pannello o un terminale e avvia Claude Code con ccam, come al solito:

```sh
ccam c2
ccam c3 --model opus
ccam "$(ccam pick)"
```

`ccam c2` avvia l'account `c2`. `ccam "$(ccam pick)"` avvia l'account con più margine, così i pannelli aperti uno dopo l'altro si distribuiscono sui tuoi account ([Scegliere un account per gli script](/features/pick)).

Solo una sessione avviata da ccam ha un account. Un semplice `claude` non è di ccam, e ccam non fa niente per lui. Questo include la scheda Claude del menu + dell'app Herdr, che avvia un semplice `claude`. Nell'app Herdr, esegui `ccam c2` in un terminale, oppure apri una scheda che lo avvia per te:

```sh
herdr-app do tab.new --name c2 --folder "$PWD" --argv '["ccam","c2"]'
```

Questo apre una scheda chiamata `c2`, nella cartella corrente, che esegue `ccam c2`. Se chiedi a Claude Code di aprire per te un altro Claude Code, la skill del plugin di ccam fa lo stesso, così la nuova sessione ha un account.

In herdr, lascia fuori due cose:

- **L'integrazione per Claude Code di herdr** (`herdr integration install claude`). Riapre anch'essa i pannelli, quindi proverebbero entrambe. Il comando di ccam passa per primo. Ma un pannello che ccam non ha ancora segnalato, per esempio uno che aspetta ancora la fine del primo turno, ricade sul `claude --resume` di herdr. Questo apre con `~/.claude`, forse con l'account sbagliato.
- **`herdr agent start --kind claude`.** Scrive un semplice `claude` nel pannello, quindi quella sessione non ha un account, e ccam non imposta per lei né un nome nella barra laterale né un comando di ripristino.

## Vedere quale account usa una sessione

**In herdr,** il nome del pannello nella barra laterale passa da `claude` a `claude · c2` nel giro di pochi secondi. È lo stesso testo che ccam mette nel titolo del terminale. herdr toglie il nome quando Claude Code esce.

**Nell'app Herdr,** il terminale riceve un'etichetta, `ccam.account=c2`. Esegui questo nel terminale per vederla:

```sh
hc get $HC_TERMINAL_ID
```

La barra laterale dell'app mostra ancora il nome della scheda o il titolo di Claude Code per la tua sessione, perché l'app non ha un posto dove un programma possa mettere lì il nome di un account. L'account compare nelle righe di supporto degli agenti ([sotto](#hand-work-to-your-other-accounts)). Se la sessione prosegue con un altro account, per esempio al limite di utilizzo, l'etichetta cambia con lei.

## Ritrovare la conversazione dopo un riavvio

Dopo che un turno è finito, ccam dice a herdr o all'app Herdr come riaprire la sessione. Al riavvio, quel programma esegue questo comando nella cartella della sessione:

```console
ccam run c2 --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

La conversazione si apre come `c2` e sei tornato dove eri.

- **In herdr,** succede quando herdr si riavvia. Ogni pannello segnalato da ccam si riapre con il suo comando.
- **Nell'app Herdr,** succede quando il motore dell'app si riavvia o il computer viene riavviato, e solo per un terminale mantenuto. Un terminale mantenuto che ccam non ha segnalato si riapre come una shell vuota nella sua cartella. Un terminale che non è mantenuto non viene ripristinato.

I terminali che apri nella finestra dell'app vengono mantenuti. Uno aperto in un altro modo, per esempio dall'app per dispositivi mobili, potrebbe non esserlo. `hc get $HC_TERMINAL_ID` mostra se un terminale è mantenuto, e questo lo attiva:

```sh
hc keep $HC_TERMINAL_ID
```

### Cosa riporta un ripristino

La sessione torna com'era:

- **Modalità dei permessi ed effort.** La modalità in cui si trovava la sessione alla fine del turno, anche se l'hai cambiata con Shift+Tab, e il suo livello di effort. Viene scritto anche `default`, così l'impostazione `permissions.defaultMode` dell'account non dà un'altra modalità alla sessione ripristinata.
- **Le opzioni di avvio che `--resume` non ripristina.** Le opzioni che hai dato avviando la sessione, come `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` e le opzioni per gli strumenti e per il prompt di sistema. Il prompt, `--worktree` e le opzioni che scelgono una conversazione restano fuori. I server MCP condivisi non hanno bisogno di nessuna opzione nel comando, perché `ccam run` li aggiunge di nuovo.
- **La modalità bypass solo se la sessione poteva entrarci.** Torna se la sessione è partita in modalità `bypassPermissions` (`--dangerously-skip-permissions` o `--permission-mode bypassPermissions`) oppure con `--allow-dangerously-skip-permissions`. Una sessione partita senza queste opzioni viene ripristinata senza bypass, qualunque cosa dica il file della conversazione. ccam lo legge dalle opzioni di avvio del processo di Claude Code stesso, non dall'input dell'hook, dalle sue variabili d'ambiente o dal file della conversazione, che un comando eseguito nella sessione potrebbe falsificare o modificare.
- **Su Windows si ripristina meno.** Lì ccam non può leggere le opzioni di avvio di un altro processo, quindi il comando contiene la modalità dei permessi e l'effort ma nessuna opzione di avvio e mai il bypass. L'app Herdr su Windows riceve l'etichetta e nessun ripristino.

ccam costruisce il comando come fa per il passaggio a un altro account (`relay`, `auto_switch`), quindi un ripristino e un passaggio trattano le stesse opzioni allo stesso modo. Se un'opzione supera i limiti di un comando di ripristino (un `'` in un prompt di sistema in herdr, o più di 64 argomenti in uno dei due), il comando conserva solo la modalità e l'effort.

## Dare lavoro ai tuoi altri account

Da una sessione di Claude Code in herdr o nell'app Herdr, `ccam agent --pane "<task>"` esegue l'attività come un Claude Code interattivo in una finestra a parte, con uno dei tuoi account. Può essere anche l'account della sessione stessa. Guardi l'agente lavorare, rispondi alle sue richieste di permesso e la sua risposta torna alla tua sessione.

Raramente scrivi questo comando da solo. Con il plugin `ccam` installato, chiedilo a Claude Code a parole tue, per esempio "rivedi questa modifica con uno dei miei altri account e fammi guardare". La skill del plugin fa avviare l'agente a Claude Code con `--pane`, in herdr e nell'app Herdr. `/ccam:agent-driven-development` lo fa per ogni attività di un piano. Il plugin `ccam-herdr` non serve per questo.

**In herdr,** l'agente si apre in un nuovo pannello accanto al tuo, senza prendere il focus. La barra laterale lo chiama `claude · c3 · agent`. herdr mostra una notifica quando aspetta te. Il pannello resta aperto quando l'agente ha finito, e un'attività successiva può riutilizzarlo.

**Nell'app Herdr,** l'agente si apre in un terminale di supporto sotto la tua sessione. La barra laterale lo mostra come una riga che prende il nome dall'account, `c3`. Se è già aperto un terminale con quel nome, la riga è `c3-2`.

- Fai clic sulla riga per vedere cosa sta facendo l'agente e per rispondere alle sue richieste di permesso.
- Quando aspetta te, l'app segna la sua scheda e il suo spazio come in attesa di te.
- Quando ha risposto, ccam lo chiude e rimuove il terminale, quindi la riga scompare. La tua sessione riceve la risposta.
- Al limite di utilizzo, l'agente prosegue con un altro account in un nuovo terminale, e ccam rimuove quello vecchio.
- Se l'esecuzione fallisce o la fermi, il terminale resta, così puoi leggerlo con `hc read <terminal>`.
- Un'attività successiva con `--resume` apre un nuovo terminale.

La tua sessione vede queste righe nell'app Herdr:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as c3 in Herdr terminal t5k; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in Herdr terminal t5k is waiting for you
The change drops the last token of every line …
ccam: agent finished as c3; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

La seconda riga compare quando l'agente si ferma per una richiesta di permesso. In herdr, queste due righe indicano il pannello invece del terminale: `ccam: agent runs as c3 in herdr pane w1:p4; session …` e `ccam: the agent in pane w1:p4 is waiting for you`.

Se chiedi a Claude Code di avviare un altro Claude Code, lo avvia tramite ccam e non con `hc run … claude`, così l'agente ottiene un account e i limiti di ccam. Nell'app Herdr, ccam tocca solo i terminali che ha aperto. Non ferma né riavvia mai il motore dell'app. [In herdr](/features/agent#in-herdr) descrive in dettaglio come funziona `--pane`.

## Limiti

- **Prima che finisca il primo turno.** Claude Code scrive il file della conversazione dopo il tuo primo prompt, e una conversazione che non esiste non si può riprendere. Un riavvio prima di allora non ripristina la sessione. L'etichetta dell'account o il nome nella barra laterale c'è già.
- **Subito dopo `/clear`.** La nuova sessione non ha ancora un file della conversazione, quindi il comando di ripristino precedente resta fino alla fine del turno successivo. Un riavvio nel frattempo apre la conversazione precedente a `/clear`.
- **Sessioni `claude -w`.** Claude Code salva la conversazione sotto il worktree, e il comando di ripristino viene eseguito nella cartella della sessione, quindi `--resume` potrebbe non trovarla. L'opzione `--worktree` non viene riportata.
- **Un pannello da cui Claude Code era già uscito (herdr).** herdr può scartare il nome per la barra laterale inviato quando in un pannello così parte una nuova sessione. Il nome compare dopo la fine del primo turno.
- **Una sessione aperta con `--resume` o `--continue` (herdr).** ccam invia il comando all'inizio, ma herdr potrebbe non aver ancora notato Claude Code e rifiutarlo. La fine del primo turno lo invia di nuovo. Un riavvio prima di allora non ripristina il pannello.
- **herdr più vecchio.** Prima della 0.9.2, herdr ignora il comando di ripristino.
- **Un terminale creato prima che l'app Herdr desse un token ai terminali.** Un terminale così riceve l'etichetta, ma ccam non può firmare una registrazione di ripristino per lui. Apri un nuovo terminale.
- **Un altro mittente di registrazioni di ripristino (app Herdr).** Se Claude Code o un altro programma comincia a inviare una propria registrazione di ripristino per la stessa sessione, vince l'ultima. ccam ne invia una dopo ogni turno, quindi di solito resta quella di ccam.

Questi limiti seguono la documentazione e il sorgente di herdr 0.9.5 e herdr-core 0.1.23. Entrambi potrebbero cambiare il modo in cui accettano i report.

## Problemi e soluzioni

### A ogni avvio di sessione e fine di turno compare un errore dell'hook

Il plugin è più recente del tuo ccam, che non conosce ancora `ccam hook herdr` (`ccam hook --help` mostra gli hook del tuo ccam). Esegui `ccam update`.

### La barra laterale mostra ancora `claude` (herdr)

Controlla che `echo $HERDR_ENV` stampi `1` nel pannello, che tu abbia avviato la sessione con `ccam <name>` (un semplice `claude` non è di ccam) e che l'account carichi il plugin: `ccam ext` lo elenca. In un pannello da cui Claude Code era già uscito, il nome compare quando finisce il primo turno ([Limiti](#limits)).

### Il terminale non ha l'etichetta `ccam.account` (app Herdr)

Controlla che `echo $HC_TERMINAL_ID` stampi un indirizzo, che tu abbia avviato la sessione con `ccam <name>` e non dalla scheda Claude del menu +, e che l'account carichi il plugin (`ccam ext`). L'etichetta richiede `herdr-core` o `hc` nel `PATH` che vede Claude Code. Una shell raggiunta con ssh da un terminale dell'app ha `HC_TERMINAL_ID` ma potrebbe non avere nessuno dei due, e allora ccam non fa niente.

### Dopo un riavvio il pannello si è aperto con l'account sbagliato, o non si è aperto (herdr)

La conversazione non aveva ancora un turno finito, oppure herdr è più vecchio della 0.9.2, oppure l'integrazione di herdr per Claude Code ha riaperto un pannello che ccam non aveva ancora segnalato ([sopra](#start-each-session-with-ccam)). Per continuare a mano, esegui `ccam c2 --resume` nella cartella del pannello.

### Dopo un riavvio il terminale è una shell vuota, o non c'è più (app Herdr)

Una shell vuota significa che la conversazione non aveva ancora un turno finito, oppure che il terminale è stato creato prima che l'app desse un token ai terminali, oppure che la sessione non è stata avviata da ccam. Un terminale che non c'è più non era mantenuto: esegui `hc keep $HC_TERMINAL_ID` la prossima volta ([sopra](#get-the-conversation-back-after-a-restart)). Per continuare a mano, esegui `ccam c2 --resume` nella cartella.

### Alla sessione ripristinata manca un'opzione

Il comando contiene le opzioni con cui è stato avviato il processo di Claude Code. Un'opzione che imposti dopo, per esempio con `/add-dir`, non ne fa parte. Un comando che supera i limiti di un comando di ripristino (vedi [Cosa riporta un ripristino](#what-a-restore-brings-back)) conserva solo la modalità e l'effort.

### `--pane needs herdr or the Herdr app`

`ccam agent --pane` esce con il codice 2 e questo messaggio quando non viene eseguito da una sessione di Claude Code dentro herdr o l'app Herdr. Avvia la sessione in un pannello o in un terminale. Nell'app Herdr, anche `herdr-core` o `hc` deve trovarsi nel `PATH`.

### Un terminale di supporto è rimasto aperto (app Herdr)

ccam mantiene il terminale di un agente che ha fallito o che hai fermato, così puoi vedere perché. Leggilo con `hc read t5k` e rimuovilo con `hc rm t5k` quando hai finito. ccam rimuove il terminale da solo dopo una risposta, o quando l'agente prosegue con un altro account al limite di utilizzo.

### ccam non è riuscito ad avviare l'agente in un terminale (app Herdr)

ccam dice una di queste tre cose:

- `herdr-core could not start the agent in a Herdr terminal (…)` oppure `the Herdr terminal did not start ccam`. Non è girato niente in un terminale. ccam rimuove il terminale che ha aperto ed esegue invece l'attività in background, come fa `ccam agent` senza `--pane`.
- `the agent's ccam in Herdr terminal t5k failed; see it with: hc read t5k`. ccam è partito nel terminale ma ha fallito prima che girasse Claude Code, per esempio perché `claude` non è stato trovato. ccam esce con `1` e lascia il terminale, che mostra l'errore.
- `herdr-core did not see the agent's Claude Code start in Herdr terminal t5k, so ccam stopped it`. ccam esce con `1` e lascia il terminale perché tu lo legga.

## Cosa fa ccam

`ccam hook herdr` viene eseguito all'avvio di una sessione e alla fine di ogni turno. Si ferma per una sessione davanti a cui non siede nessuno (`claude -p`, sessioni in background), per i worker di `ccam agent`, per il turno di un subagente e per una sessione che ccam non ha avviato.

- **In herdr,** esegue `herdr pane report-metadata … --display-agent "claude · c2"` per il nome e, quando il file della conversazione esiste e appartiene all'account, `herdr pane report-agent-session … -- ccam run c2 --resume <id> …` per il comando di ripristino.
- **Nell'app Herdr,** esegue `hc label <terminal> ccam.account=c2` e scrive una registrazione di ripristino per lo stesso comando nel terminale di Claude Code. La registrazione è firmata con il token del terminale stesso, quindi l'app la accetta solo da un programma in quel terminale.

Ogni chiamata a `herdr` o `hc` ha 2 secondi, qualsiasi errore viene ignorato e l'hook non stampa mai niente, quindi un programma assente o lento non compare mai come errore dell'hook. Imposta solo il nome, l'etichetta e il comando di ripristino. Lo stato che viene mostrato per Claude Code (working, idle, blocked) resta di herdr e dell'app: ccam non lo segnala mai. Quando Claude Code esce, entrambi dimenticano il comando di ripristino. Inviarlo di nuovo a ogni turno è innocuo ed è così che un report rifiutato ottiene un altro tentativo.

## Pagine correlate

- [Cambiare account](/features/launch)
- [Subagenti su altri account: in herdr](/features/agent#in-herdr)
- [Scegliere un account per gli script](/features/pick)
- [Continuare al limite](/features/next)
- [Installare ccam](/docs/install)
