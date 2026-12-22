---
title: "Subagenti su altri account"
description: "ccam agent esegue parte di un'attività di Claude Code con un altro tuo account e restituisce la risposta di Claude, così un'attività lunga sfrutta più account."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "9e994d2f3275"
---

I subagenti di Claude Code girano con l'account della sessione che li avvia, quindi consumano l'utilizzo di quell'account. `ccam agent "<task>"` esegue un'attività con `claude -p` nella stessa cartella, ma con un altro dei tuoi account, e stampa l'ultima risposta di Claude. Chiamato da una sessione di Claude Code, funziona come un subagente che consuma l'utilizzo di un altro account, così un'attività lunga può andare avanti anche dopo il punto in cui l'account della sessione avrebbe esaurito i suoi limiti. In [herdr o nell'app Herdr](/guides/herdr) può girare invece in un pannello o in un terminale a parte, dove lo vedi lavorare e rispondi alle sue richieste di permesso ([In herdr](#in-herdr)).

## Utilizzo

Claude Code lo esegue con il suo strumento Bash. Con il [plugin di ccam](/docs/install#claude-code-plugin) installato, basta chiederlo a parole, per esempio "usa gli altri miei account per le parti di questa attività", oppure scriverlo nel tuo CLAUDE.md. La skill del plugin dice a Claude Code di avviare ogni agente in background, di scrivere attività che stiano in piedi da sole e di dare agli agenti che modificano file una parte tutta loro o un proprio git worktree.

### Dare un'attività a un agente

```sh
ccam agent "find why TestParse fails and fix it; reply with what you changed"
ccam agent --json < task.md
```

`ccam agent "<task>"` esegue l'attività con `claude -p` in questa cartella, con un altro account, e aspetta che finisca. ccam unisce in un'unica attività le parole che seguono le opzioni; se non ce ne sono, ccam legge l'attività dallo standard input, come nella seconda riga. L'ultima risposta di Claude va sullo standard output, mentre le righe che iniziano con `ccam:` vanno sullo standard error e indicano l'account e la sessione:

```console
$ ccam agent "summarize what internal/usage does"
ccam: agent runs as work (12% of its 5 hours used); session 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
internal/usage looks up the 5-hour and weekly usage of every account …
ccam: agent finished as work; follow up with: ccam agent --resume 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

`--json` stampa invece `{account, session_id, result, is_error, accounts}`, dove `accounts` elenca tutti gli account con cui è stata eseguita l'attività.

Codici di uscita: quelli di claude stesso (`0` quando l'agente ha finito), `75` (`EX_TEMPFAIL`) quando nessun account diverso dal chiamante ha margine (con `--pane`, quando non ha margine nessun account), `1` per gli altri errori, come un agente che prova ad avviarne un altro.

**Posti nei piani Team ed Enterprise.** `ccam agent` sceglie l'account da solo. All'interno di un'organizzazione Claude Team o Enterprise esegue l'attività su un altro posto, e questo può violare i termini di Anthropic. Leggi le [domande frequenti](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) e verifica con la tua organizzazione e con Anthropic prima di farci affidamento.

### Scegliere il modello

```sh
ccam agent --model opus -- "-v breaks the parser: find out why"
```

`--model` imposta il modello con cui gira l'agente, e a quel punto nella scelta dell'account conta anche la finestra settimanale di quel modello. Senza questa opzione, l'agente usa il modello predefinito dell'account. Se l'attività inizia con `-`, mettila dopo `--`, così ccam non la legge come un'opzione.

### Proseguire il lavoro

```sh
ccam agent --resume 7f3c9a2e-… "now add a test for it"
```

`--resume <id>` continua la conversazione di un agente precedente con un'ulteriore attività. L'id è la sessione indicata nella prima e nell'ultima riga `ccam:` dell'agente. ccam esegue questa nuova attività nella cartella in cui ha girato l'agente, con l'account che lo ha eseguito se ha ancora margine, altrimenti con un altro ([Come funziona](#how-it-works), passo 5).

### Influire sulla scelta dell'account

```sh
ccam agent --strategy expiring "…"
ccam agent --wait=1h "…"
```

`ccam agent` sceglie l'account come fa [`ccam pick`](/features/pick) e accetta le stesse opzioni:

- `--max-usage <1-100>`: vengono prima gli account sotto questo utilizzo. Senza l'opzione vale `auto_max_usage`, altrimenti 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: la [regola di scelta](/docs/account-selection#choosing-by-usage). Senza l'opzione vale `auto_strategy`, altrimenti `headroom`.
- `--cross-org`: usa anche account di altre organizzazioni. Senza l'opzione decide `cross_org`, che resta disattivato finché non lo imposti.
- `--wait[=<duration>]`: quando nessun account ha margine, aspetta che il primo si azzeri invece di uscire con codice 75, al massimo per 5 ore o per il tempo che indichi dopo `=`, come nella seconda riga.

### Anteprima della scelta

```sh
ccam --dry-run agent "…"
```

`--dry-run` stampa l'account che ccam sceglierebbe e il comando che eseguirebbe, senza eseguirlo.

### Eseguire un intero piano su altri account

La skill del plugin di ccam `/ccam:agent-driven-development` esegue un piano di implementazione come lo sviluppo con subagenti di superpowers, con un implementatore per ogni attività, una revisione dopo ogni attività e una revisione generale alla fine, ma avvia ognuno di questi passaggi con `ccam agent`, così l'utilizzo del piano si distribuisce sugli altri tuoi account invece di pesare su quello della sessione. Per correggere ciò che emerge da una revisione, riprende lo stesso agente con `--resume`, così l'agente mantiene la sua conversazione. Quando nessun account ha margine (codice di uscita 75), quel singolo lavoro lo svolge invece con il subagente della sessione. Installa il plugin come descritto in [Il plugin per Claude Code](/docs/install#claude-code-plugin), oppure [aggiornalo](/docs/skills#3-update-or-remove) se lo hai già.

### Controllare gli agenti

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

`ccam agent --list` mostra gli agenti delle ultime 24 ore, più quelli ancora in esecuzione da qualsiasi momento siano partiti, dal più recente: l'account, lo stato, quando è partito e la sua attività, cioè la prima riga dell'attività che hai dato, tagliata a 80 caratteri.

```console
$ ccam agent --list
Account  State               Started  Task
work     running pane w1:p4  3m ago   Task 4: add the --list flag to ccam agent
work     running             8m ago   Review task 3: spec compliance and code quality
side     moved               12m ago  Review task 3: spec compliance and code quality → work
side     done                42m ago  Task 3: record the title and the caller session
work     failed              1h ago   Task 2: print the agent state in a table
```

Gli stati sono:

- `starting`: un agente avviato con `--pane` sta aprendo il suo Claude Code nel pannello e non ha ancora preso in carico l'attività.
- `running`: l'agente sta lavorando. Un agente in un pannello di herdr o in un terminale dell'app Herdr mostra `pane <id>` dopo lo stato, come nella prima riga qui sopra.
- `waiting`: il suo account ha raggiunto il limite di utilizzo e nessun altro ha margine, quindi aspetta che uno si azzeri (`--wait`).
- `done`: ha finito.
- `failed`: è terminato con un errore, oppure non era rimasto nessun account con cui proseguire.
- `moved`: il suo account ha raggiunto il limite di utilizzo e la conversazione è proseguita con un altro account. La colonna dell'attività termina con `→ <account>`, e l'esecuzione che prosegue è una riga a sé, come la seconda riga `work` qui sopra.
- `stopped`: l'esecuzione è stata interrotta, oppure il suo `ccam agent` è stato terminato.

`--session <id>` limita l'elenco agli agenti avviati da quella sessione di Claude Code, da qualsiasi momento siano partiti, e si può indicare più volte; `$CLAUDE_CODE_SESSION_ID` è l'id della sessione che esegue il comando. Se non ce ne sono, stampa `No agents for this session.` e, senza `--session`, `No agents in the last 24 hours.` `--json` stampa un elenco di oggetti (`[]` se non ce ne sono) con le chiavi `session_id`, `account`, `caller`, `caller_session`, `title`, `cwd`, `state`, `moved_to`, `follows`, `pane`, `started_at` e `ended_at` (vuota finché l'agente è in esecuzione o in attesa, oppure quando è stato terminato). `follows` è l'id della sessione dell'esecuzione che questa continua: quella da cui è proseguita al limite di utilizzo, oppure quella indicata da `--resume`; per una prima esecuzione è vuoto. `pane` è il pannello di herdr, o il terminale dell'app Herdr, di un agente avviato con `--pane`, ed è vuoto per qualsiasi altro:

```json
[
  {
    "session_id": "7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f",
    "account": "work",
    "caller": "main",
    "caller_session": "c0ffee00-1111-4222-8333-444455556666",
    "title": "Task 4: add the --list flag to ccam agent",
    "cwd": "/home/me/project",
    "state": "running",
    "moved_to": "",
    "follows": "",
    "pane": "",
    "started_at": "2026-12-05T00:27:10Z",
    "ended_at": ""
  }
]
```

Dentro Claude Code, il plugin `ccam-agents` mostra questo elenco per questa sessione in un pannello accanto alla conversazione, come un albero con i subagenti di Claude Code e con ogni esecuzione che ne continua un'altra sotto di essa, e il numero di agenti in esecuzione nella riga di stato; vedi [Il pannello degli agenti](/docs/install#agents-pane).

## In herdr

[herdr](https://github.com/ogulcancelik/herdr) è un multiplexer di terminale per agenti di programmazione, e l'app Herdr è un'app desktop per eseguirli ([Usare herdr e l'app Herdr con ccam](/guides/herdr)). Da una sessione di Claude Code in un pannello di herdr o in un terminale dell'app Herdr, `--pane` esegue l'agente come un Claude Code interattivo in un nuovo pannello accanto al tuo (nell'app Herdr, un terminale di supporto sotto la tua sessione), così puoi vederlo lavorare e rispondere alle sue richieste di permesso:

```sh
ccam agent --pane "review the parser change; reply with what is wrong"
ccam agent --pane --json < task.md
```

Il pannello si apre senza prendere il focus e la barra laterale di herdr lo chiama `claude · <account> · agent`; per questo non serve il [plugin ccam-herdr](/guides/herdr). Gli altri agenti della stessa sessione si impilano sotto l'ultimo pannello di agente aperto, quindi il tuo pannello si restringe una sola volta. Nell'app Herdr, la barra laterale mostra l'agente come una riga di supporto con il nome del suo account, e fai clic sulla riga per vederlo lavorare. Le righe su stderr indicano il pannello:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as side in herdr pane w1:p4; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in pane w1:p4 is waiting for you
The change drops the last token of every line …
ccam: agent finished as side; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

La seconda riga compare quando l'agente si ferma per una richiesta di permesso, e la terza è l'ultima risposta dell'agente. Nell'app Herdr, le prime due righe indicano il terminale invece del pannello.

- **L'account.** ccam lo sceglie come fa [`ccam pick`](/features/pick), con le stesse opzioni viste sopra, e anche l'account della sessione che lo ha chiamato è un candidato. Quando è lui, stderr dice `(this session's account)`. Le altre cartelle con il login nello stesso account Claude restano escluse, e così le altre organizzazioni, a meno che tu non indichi `--cross-org`. Senza `--pane`, `ccam agent` non esegue mai l'agente con l'account che lo ha chiamato. L'agente riceve la modalità dei permessi e il livello di effort della sessione chiamante e nient'altro, come spiegato [sotto](#how-it-works).
- **Richieste di permesso.** Rispondi nel pannello. Quando l'agente si ferma per una, herdr mostra la notifica `ccam: agent on <account> needs you` e ccam stampa `ccam: the agent in pane <pane> is waiting for you`. L'app Herdr segna la scheda del terminale come in attesa di te, invece di mostrare una notifica. Il Claude Code che ha chiamato l'agente non risponde al posto tuo.
- **Domande sull'attività.** L'agente gira senza lo strumento AskUserQuestion, quindi scrive una domanda del genere nella sua risposta, che torna alla sessione chiamante come risultato. Quella sessione risponde con `--resume`.
- **Quando finisce.** ccam aspetta la fine del turno dell'agente, poi chiude il Claude Code dell'agente; premere Esc nel pannello per interrompere l'agente non è una fine, quindi ccam continua ad aspettare la sua risposta successiva. Il pannello resta aperto e mostra una riga di ccam su come è finito l'agente, poi l'ultima risposta dell'agente. L'output è lo stesso che senza `--pane`, e `--json` aggiunge il pannello: `{account, session_id, result, is_error, accounts, pane}`. Nell'app Herdr, ccam rimuove il terminale una volta che l'agente ha risposto, o è proseguito con un altro account al limite di utilizzo, e lo lascia dopo un'esecuzione fallita o fermata, così nel terminale puoi leggere perché.
- **Proseguire il lavoro.** `ccam agent --pane --resume <id> "<follow-up>"` riapre la conversazione nello stesso pannello quando quel pannello è ancora aperto e la sua shell è al prompt. Se hai chiuso il pannello, o ci hai avviato un altro programma, ccam apre invece un nuovo pannello. ccam non chiude un pannello di herdr quando l'agente finisce. Chiudilo con `herdr pane close <pane>` quando hai finito; ccam gestisce solo i pannelli che ha aperto. L'app Herdr apre sempre un nuovo terminale per un'attività successiva.
- **Al limite di utilizzo,** la conversazione prosegue con un altro account, come senza `--pane`: nello stesso pannello quando la sua shell è tornata al prompt, altrimenti in un nuovo pannello (nell'app Herdr sempre in un nuovo terminale). Dopo che `--wait` ha aspettato l'azzeramento di un account, prosegue sempre in un nuovo pannello, perché nel frattempo potresti aver usato quello vecchio.
- **Quando il pannello non riesce ad avviare ccam (herdr).** ccam avvia l'agente scrivendo un breve comando `ccam` nella shell del pannello, quindi `ccam` deve trovarsi nel `PATH` di quella shell. Se il pannello non lo avvia, ccam chiude il pannello che ha aperto per questa esecuzione (un pannello riutilizzato da `--resume` resta aperto), ne spiega il motivo su stderr ed esegue l'attività in background. Se ccam è partito nel pannello ma herdr non riconosce il Claude Code dell'agente, ccam lo ferma, chiude il pannello ed esce con `1`. Se ccam ha fallito nel pannello prima di avviare Claude Code, per esempio perché `claude` non è stato trovato, il pannello resta aperto con quell'errore e ccam esce con `1`. L'app Herdr avvia ccam con il suo percorso completo, senza una shell, quindi lì ccam non deve trovarsi in nessun PATH. I suoi errori finiscono allo stesso modo: il terminale che non ha avviato ccam viene rimosso e l'attività gira in background, e un terminale in cui sono falliti ccam o Claude Code resta perché tu lo legga.
- **Fuori da herdr e su Windows.** `--pane` fuori da un pannello di herdr e da un terminale dell'app Herdr esce con `2`. Su Windows esegue l'agente in background e lo dice su stderr, perché lì un Claude Code si può chiudere solo terminandolo.

Con il [plugin di ccam](/docs/install#claude-code-plugin) installato, la sua skill e `/ccam:agent-driven-development` aggiungono `--pane` agli agenti che avviano ogni volta che Claude Code gira dentro herdr o l'app Herdr, e chiudono i pannelli di herdr che hanno aperto quando hanno finito con loro (ccam rimuove da solo un terminale dell'app Herdr). Se hai già il plugin, [aggiornalo](/docs/skills#3-update-or-remove).

## Come funziona

1. **Il chiamante resta escluso.** L'account da cui viene chiamato `ccam agent` (quello della sessione avviata da ccam, altrimenti quello la cui cartella è indicata da `CLAUDE_CONFIG_DIR`, altrimenti quello che avvia questa cartella) non esegue mai l'agente, tranne con [`--pane`](#in-herdr), e nemmeno un'altra cartella con il login nello stesso account Claude, che ne condivide i limiti. L'agente resta nell'[organizzazione](/docs/account-selection#staying-in-one-organization) del chiamante, a meno che `--cross-org` non dica altrimenti.
2. **Sceglie come `ccam pick`.** Consulta l'utilizzo nello stesso modo di [`ccam pick`](/features/pick), e gli agenti avviati a meno di 2 minuti l'uno dall'altro ricevono account diversi, finché ce ne sono abbastanza con margine.
3. **Gira con i permessi della sessione, mai di più.** In `claude -p` non c'è nessuno che possa autorizzare uno strumento, quindi l'agente riceve la modalità dei permessi e il livello di effort della sessione che lo ha chiamato. Se lo avvii da un terminale, valgono la modalità predefinita di Claude Code e le regole dei permessi delle tue impostazioni. `ccam agent` non ha alcuna opzione che conceda di più.
4. **Al limite di utilizzo, la conversazione si sposta.** Quando l'account dell'agente raggiunge il suo limite, ccam registra il limite come farebbe l'[hook del plugin](/features/usage#the-limit-record) e continua la stessa conversazione con l'account che ha più margine: Claude Code la copia su quell'account (`--resume <file> --fork-session`), con il primo messaggio "Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete." ccam prova ogni account una sola volta.
5. **Ogni conversazione di un agente viene registrata** in `~/.local/state/ccam/agent/<session id>.json` (per 30 giorni): l'account, la cartella, il titolo dell'attività, l'account e la sessione di Claude Code che lo ha chiamato, lo stato, la sessione che continua (`follows`, quando prosegue da un'altra esecuzione), il pannello di herdr o il terminale dell'app Herdr in cui gira (`--pane`), e quando è iniziata e finita. Finché l'agente gira, il suo `ccam agent` tiene un file di lock, `<session id>.lock`, accanto alla registrazione; così `--list` distingue un agente in esecuzione da uno che è stato terminato, senza leggerne l'output. `--resume <id>` continua la conversazione nella sua cartella, con l'account che l'ha eseguita se ha ancora margine, altrimenti con un altro. [`ccam next --continue`](/features/next) esclude le conversazioni degli agenti, così continua a riprendere le tue.

## Sicurezza e casi limite

- Un agente non può avviare altri agenti: ccam lo contrassegna con `CCAM_AGENT=1`, e lì `ccam agent` si rifiuta di partire.
- Se fermi `ccam agent` (con Ctrl+C, con un segnale o perché Claude Code interrompe il comando), si ferma anche l'agente. Con `--pane`, questo chiude il Claude Code dell'agente e lascia aperto il suo pannello o terminale.
- L'agente non vede la conversazione da cui è stato chiamato, ma solo la sua attività.
- Gli agenti che modificano gli stessi file nello stesso momento si sovrascrivono il lavoro a vicenda. Dai a ciascuno una parte dell'attività tutta sua, o un proprio git worktree.
- Quando la sessione chiamante passa a un altro account ([`auto_switch`](/features/auto-switch)), gli agenti che ha avviato si fermano insieme alla sessione. Le loro conversazioni restano: `--resume <id>` le continua.
- `agent` è il nome di un comando, quindi nessun nuovo account può chiamarsi `agent`; un account esistente con quel nome si avvia ancora con `ccam run agent`.

## Pagine correlate

- [Come ccam sceglie un account](/docs/account-selection)
- [Scegliere un account per gli script](/features/pick)
- [Continuare al limite](/features/next)
- [Sessioni in background di ogni account](/features/agents)
