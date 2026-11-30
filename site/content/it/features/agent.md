---
title: "Subagenti su altri account"
description: "ccam agent esegue parte di un'attività di Claude Code con un altro tuo account e restituisce la risposta di Claude, così un'attività lunga sfrutta più account."
updated: 2026-11-30
order: 6
translation: machine
sourceHash: "889c7793c9ba"
---

I subagenti di Claude Code girano con l'account della sessione che li avvia, quindi consumano l'utilizzo di quell'account. `ccam agent "<task>"` esegue un'attività con `claude -p` nella stessa cartella, ma con un altro dei tuoi account, e stampa l'ultima risposta di Claude. Chiamato da una sessione di Claude Code, funziona come un subagente che consuma l'utilizzo di un altro account, così un'attività lunga può andare avanti anche dopo il punto in cui l'account della sessione avrebbe esaurito i suoi limiti.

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

Codici di uscita: quelli di claude stesso (`0` quando l'agente ha finito), `75` (`EX_TEMPFAIL`) quando nessun account diverso dal chiamante ha margine, `1` per gli altri errori, come un agente che prova ad avviarne un altro.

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
- `--strategy headroom|expiring|balance`: la [regola di scelta](/docs/account-selection#choosing-by-usage). Senza l'opzione vale `auto_strategy`, altrimenti `headroom`.
- `--cross-org`: usa anche account di altre organizzazioni. Senza l'opzione decide `cross_org`, che resta disattivato finché non lo imposti.
- `--wait[=<duration>]`: quando nessun account ha margine, aspetta che il primo si azzeri invece di uscire con codice 75, al massimo per 5 ore o per il tempo che indichi dopo `=`, come nella seconda riga.

### Anteprima della scelta

```sh
ccam --dry-run agent "…"
```

`--dry-run` stampa l'account che ccam sceglierebbe e il comando che eseguirebbe, senza eseguirlo.

## Come funziona

1. **Il chiamante resta escluso.** L'account da cui viene chiamato `ccam agent` (quello della sessione avviata da ccam, altrimenti quello la cui cartella è indicata da `CLAUDE_CONFIG_DIR`, altrimenti quello che avvia questa cartella) non esegue mai l'agente, e nemmeno un'altra cartella con il login nello stesso account Claude, che ne condivide i limiti. L'agente resta nell'[organizzazione](/docs/account-selection#staying-in-one-organization) del chiamante, a meno che `--cross-org` non dica altrimenti.
2. **Sceglie come `ccam pick`.** Consulta l'utilizzo nello stesso modo di [`ccam pick`](/features/pick), e gli agenti avviati a meno di 2 minuti l'uno dall'altro ricevono account diversi, finché ce ne sono abbastanza con margine.
3. **Gira con i permessi della sessione, mai di più.** In `claude -p` non c'è nessuno che possa autorizzare uno strumento, quindi l'agente riceve la modalità dei permessi e il livello di effort della sessione che lo ha chiamato. Se lo avvii da un terminale, valgono la modalità predefinita di Claude Code e le regole dei permessi delle tue impostazioni. `ccam agent` non ha alcuna opzione che conceda di più.
4. **Al limite di utilizzo, la conversazione si sposta.** Quando l'account dell'agente raggiunge il suo limite, ccam registra il limite come farebbe l'[hook del plugin](/features/usage#the-limit-record) e continua la stessa conversazione con l'account che ha più margine: Claude Code la copia su quell'account (`--resume <file> --fork-session`), con il primo messaggio "Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete." ccam prova ogni account una sola volta.
5. **Ogni conversazione di un agente viene registrata** in `~/.local/state/ccam/agent/<session id>.json` (per 30 giorni). `--resume <id>` la continua nella sua cartella, con l'account che l'ha eseguita se ha ancora margine, altrimenti con un altro. [`ccam next --continue`](/features/next) esclude le conversazioni degli agenti, così continua a riprendere le tue.

## Sicurezza e casi limite

- Un agente non può avviare altri agenti: ccam lo contrassegna con `CCAM_AGENT=1`, e lì `ccam agent` si rifiuta di partire.
- Se fermi `ccam agent` (con Ctrl+C, con un segnale o perché Claude Code interrompe il comando), si ferma anche l'agente.
- L'agente non vede la conversazione da cui è stato chiamato, ma solo la sua attività.
- Gli agenti che modificano gli stessi file nello stesso momento si sovrascrivono il lavoro a vicenda. Dai a ciascuno una parte dell'attività tutta sua, o un proprio git worktree.
- Quando la sessione chiamante passa a un altro account ([`auto_switch`](/features/auto-switch)), gli agenti che ha avviato si fermano insieme alla sessione. Le loro conversazioni restano: `--resume <id>` le continua.
- `agent` è il nome di un comando, quindi nessun nuovo account può chiamarsi `agent`; un account esistente con quel nome si avvia ancora con `ccam run agent`.

## Pagine correlate

- [Come ccam sceglie un account](/docs/account-selection)
- [Scegliere un account per gli script](/features/pick)
- [Continuare al limite](/features/next)
- [Sessioni in background di ogni account](/features/agents)
