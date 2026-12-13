---
title: "Usare herdr con ccam"
description: "Vedi con quale account gira ogni pannello di herdr e riapri la sua conversazione con lo stesso account dopo un riavvio di herdr, con il plugin ccam-herdr."
updated: 2026-12-14
order: 5
translation: machine
sourceHash: "cc8eb04e59d7"
---

[herdr](https://github.com/ogulcancelik/herdr) è un multiplexer di terminale per agenti di programmazione. Se esegui Claude Code in più pannelli di herdr, ciascuno con un account ccam diverso, senza aiuto vanno storte due cose. La barra laterale mostra ogni pannello come `claude`, quindi non capisci quale account usi in un pannello. E quando herdr si riavvia con la sua integrazione per Claude Code installata, riapre ogni pannello con un semplice `claude --resume <id>`, che usa `~/.claude` invece della cartella dell'account: la conversazione non viene trovata oppure si apre con l'account sbagliato.

Il plugin `ccam-herdr` risolve entrambi i problemi. Dice a herdr con quale account gira ogni pannello (la barra laterale mostra `claude · work`) e con quale comando riaprire la conversazione con quell'account.

## Configurarlo

Ti servono herdr 0.9.2 o successivo, che accetta un comando di ripristino da un programma, e una release di ccam che includa `ccam hook herdr` (successiva alla 0.19.0). Esegui `ccam update` per avere l'ultimo ccam, poi installa il plugin dentro Claude Code:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Il plugin aggiunge gli hook `SessionStart` e `Stop`, che eseguono `ccam hook herdr`, quindi `ccam` deve trovarsi nel `PATH` che vede Claude Code. Installalo una volta sola: lo caricano tutti gli account che condividono le estensioni tramite un gruppo, come fa il gruppo `default`, e `ccam ext` mostra quali sono ([plugin per Claude Code](/docs/install#claude-code-plugin)). Non cambia nient'altro: non c'è nessuna impostazione da attivare e una sessione fuori da un pannello di herdr non ne risente.

## Avviare le sessioni nei pannelli

Esegui ccam in un pannello di herdr come al solito:

```sh
ccam work
ccam side --model opus
ccam "$(ccam pick)"
```

`ccam work` avvia l'account `work`. `ccam "$(ccam pick)"` avvia l'account con più margine, così i pannelli aperti uno dopo l'altro si distribuiscono sui tuoi account ([Scegliere un account per gli script](/features/pick)). Nel giro di pochi secondi il nome del pannello nella barra laterale di herdr passa da `claude` a `claude · work`, lo stesso testo che ccam mette nel titolo del terminale. herdr toglie il nome quando Claude Code esce.

## Cosa riporta un ripristino

Dopo che un turno è finito, herdr sa come riaprire il pannello. Quando riavvii herdr, esegue questo comando nella cartella del pannello, che è la cartella a cui appartiene la conversazione:

```console
ccam run work --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

La conversazione si apre con `work` e la sessione torna com'era:

- **Modalità dei permessi ed effort.** La modalità in cui si trovava la sessione alla fine del turno, anche se l'hai cambiata con Shift+Tab, e il suo livello di effort. Viene scritto anche `default`, così l'impostazione `permissions.defaultMode` dell'account non dà un'altra modalità alla sessione ripristinata.
- **Le opzioni di avvio che `--resume` non ripristina.** Le opzioni che hai dato avviando la sessione, come `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` e le opzioni per gli strumenti e per il prompt di sistema. Il prompt, `--worktree` e le opzioni che scelgono una conversazione restano fuori. I server MCP condivisi non hanno bisogno di nessuna opzione nel comando, perché `ccam run` li aggiunge di nuovo.
- **La modalità bypass solo se la sessione poteva entrarci.** Torna se la sessione è partita in modalità `bypassPermissions` (`--dangerously-skip-permissions` o `--permission-mode bypassPermissions`) oppure con `--allow-dangerously-skip-permissions`. Una sessione partita senza queste opzioni viene ripristinata senza bypass, qualunque cosa dica il file della conversazione. ccam lo legge dalle opzioni di avvio del processo di Claude Code stesso, non dall'input dell'hook, dalle sue variabili d'ambiente o dal file della conversazione, che un comando eseguito nella sessione potrebbe falsificare o modificare.
- **Su Windows si ripristina meno.** Lì ccam non può leggere le opzioni di avvio di un altro processo, quindi il comando contiene la modalità dei permessi e l'effort ma nessuna opzione di avvio e mai il bypass.

ccam costruisce il comando come fa per il passaggio a un altro account (`relay`, `auto_switch`), quindi un ripristino e un passaggio trattano le stesse opzioni allo stesso modo. Se un'opzione supera i limiti di herdr per un comando di ripristino (un `'` in un prompt di sistema, o più di 64 argomenti), il comando conserva solo la modalità e l'effort.

## Limiti

- **Prima che finisca il primo turno.** Claude Code scrive il file della conversazione dopo il tuo primo prompt, e una conversazione che non esiste non si può riprendere. Se herdr si riavvia prima, il pannello non viene ripristinato. Il nome nella barra laterale invece c'è già.
- **Subito dopo `/clear`.** La nuova sessione non ha ancora un file della conversazione, quindi herdr tiene il comando della conversazione precedente a `/clear` fino alla fine del turno successivo. Un riavvio nel frattempo apre la vecchia conversazione.
- **Un pannello da cui Claude Code era già uscito.** herdr può scartare il nome per la barra laterale inviato quando in un pannello così parte una nuova sessione. Il nome compare dopo la fine del primo turno.
- **Una sessione aperta con `--resume` o `--continue`.** ccam invia il comando all'inizio, ma herdr potrebbe non aver ancora notato Claude Code e rifiutarlo. La fine del primo turno lo invia di nuovo. Un riavvio prima di allora non ripristina il pannello.
- **Sessioni `claude -w`.** Claude Code salva la conversazione sotto il worktree, e herdr esegue il comando di ripristino nella cartella del pannello, quindi `--resume` potrebbe non trovarla. L'opzione `--worktree` non viene riportata.
- **herdr più vecchio.** Prima della 0.9.2, herdr ignora il comando di ripristino.

Questi limiti seguono la documentazione e il sorgente di herdr 0.9.5. herdr potrebbe cambiare il modo in cui accetta i report.

## L'integrazione di herdr per Claude Code

Con ccam non ti serve `herdr integration install claude`, ed è meglio non installarla. Entrambe riaprirebbero un pannello, prima quella di ccam. Ma un pannello che ccam non ha ancora segnalato, per esempio uno che aspetta ancora la fine del primo turno, ricadrebbe sul `claude --resume` di herdr, che apre con `~/.claude`, forse con l'account sbagliato.

`herdr agent start --kind claude` scrive `claude` nella shell del pannello, quindi non passa da ccam: quel pannello non ha nessun account, nessun nome nella barra laterale e nessun comando di ripristino da ccam. Apri invece un pannello ed esegui `ccam <name>` nella sua shell. Per dare un'attività a un altro account in un pannello, usa `ccam agent --pane` ([sotto](#agents-on-other-accounts-in-a-pane)).

## Agenti su altri account in un pannello

Da una sessione di Claude Code in un pannello di herdr, `ccam agent --pane "<task>"` esegue l'attività come un Claude Code interattivo in un nuovo pannello accanto al tuo, con uno dei tuoi account, compreso quello della sessione stessa. La barra laterale chiama il pannello `claude · <account> · agent`, rispondi alle richieste di permesso dell'agente nel pannello e herdr mostra una notifica quando aspetta te. Servono solo herdr e ccam, non il plugin `ccam-herdr`. ccam non dà a herdr nessun comando di ripristino per questi pannelli: dopo un riavvio di herdr, `ccam agent --pane --resume <id>` continua la conversazione. [In herdr](/features/agent#in-herdr) descrive come funziona.

## Cosa fa ccam

`ccam hook herdr` viene eseguito all'avvio di una sessione e alla fine di ogni turno:

1. Controlla di essere eseguito in un pannello di herdr (`HERDR_ENV=1`, `HERDR_PANE_ID` e `HERDR_BIN_PATH` impostati). Fuori da herdr si ferma prima di leggere qualsiasi cosa.
2. Si ferma per una sessione davanti a cui non siede nessuno (`claude -p`, sessioni in background), per i worker di `ccam agent` (`ccam agent --pane` imposta da solo il nome del suo pannello nella barra laterale), per il turno di un subagente e per una sessione che non è stata avviata da ccam.
3. Segnala a herdr il nome del pannello: `herdr pane report-metadata … --display-agent "claude · work"`.
4. Se il file della conversazione esiste e appartiene all'account, costruisce il comando di ripristino dalla modalità della sessione, dal suo effort e dalle opzioni di avvio del processo di Claude Code, e lo segnala: `herdr pane report-agent-session … -- ccam run work --resume <id> …`.

Parla con herdr solo tramite il programma `herdr`, dà a ogni chiamata 2 secondi, ignora qualsiasi errore e non stampa mai niente, quindi un herdr assente o lento non compare mai come errore dell'hook. Imposta solo il nome e il comando di ripristino. Lo stato dell'agente che herdr mostra (working, idle, blocked) resta di herdr, ricavato dallo schermo. Quando herdr vede uscire Claude Code, scarta entrambi. herdr accetta di nuovo lo stesso report senza cambiare nulla, quindi ripeterlo a ogni turno è innocuo ed è così che un report rifiutato ottiene un altro tentativo.

## Problemi e soluzioni

### A ogni avvio di sessione e fine di turno compare un errore dell'hook

Il plugin è più recente del tuo ccam, che non conosce ancora `ccam hook herdr` (`ccam hook --help` mostra gli hook del tuo ccam). Esegui `ccam update`.

### La barra laterale mostra ancora `claude`

Controlla che `echo $HERDR_ENV` stampi `1` nel pannello, che tu abbia avviato la sessione con `ccam <name>` (un semplice `claude` non è di ccam) e che l'account carichi il plugin: `ccam ext` lo elenca. In un pannello da cui Claude Code era già uscito, il nome compare quando finisce il primo turno ([Limiti](#limits)).

### Dopo un riavvio il pannello si è aperto con l'account sbagliato, o non si è aperto

La conversazione non aveva ancora un turno finito, oppure herdr è più vecchio della 0.9.2, oppure l'integrazione di herdr per Claude Code ha riaperto un pannello che ccam non aveva ancora segnalato ([sopra](#the-herdr-integration-for-claude-code)). Per continuare a mano, esegui `ccam work --resume` nella cartella del pannello.

### Alla sessione ripristinata manca un'opzione

Il comando contiene le opzioni con cui è stato avviato il processo di Claude Code. Un'opzione che imposti dopo, per esempio con `/add-dir`, non ne fa parte. Un comando che viola le regole di herdr (vedi [Cosa riporta un ripristino](#what-a-restore-brings-back)) conserva solo la modalità e l'effort.

## Pagine correlate

- [Cambiare account](/features/launch)
- [Subagenti su altri account: in herdr](/features/agent#in-herdr)
- [Scegliere un account per gli script](/features/pick)
- [Continuare al limite](/features/next)
- [Installare ccam](/docs/install)
