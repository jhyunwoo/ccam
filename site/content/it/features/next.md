---
title: "Continuare al limite"
description: "Se un account raggiunge il limite di utilizzo, ccam next --continue porta la conversazione su un altro, /ccam:switch la passa e --fallback riesegue i job -p."
updated: 2026-12-15
order: 4
translation: machine
sourceHash: "35e434494015"
---

Quando un limite di utilizzo ferma Claude Code, puoi aspettare l'azzeramento oppure continuare subito con un altro dei tuoi account. ccam ti offre quattro modi per andare avanti:

- `ccam next --continue` apre l'ultima conversazione di questa cartella con un altro account, che i due condividano o no la cronologia ([sotto](#continue)). `ccam next` da solo apre una nuova sessione con l'account successivo.
- Dentro Claude Code, il [plugin di ccam](#inside-claude-code) ti avvisa quando un limite ferma una sessione, e `/ccam:switch` passa la conversazione a un altro account.
- Con il [cambio automatico di account](/features/auto-switch) attivo (Linux e macOS), ccam sposta da solo una sessione interattiva che Claude Code ha fermato per un limite di utilizzo.
- Per gli script che eseguono `claude -p`, `ccam --fallback` riesegue il comando con un altro account ([sotto](#run-again-at-the-limit)).

## Utilizzo

### Passare all'account successivo

```sh
ccam next
```

`ccam next` avvia una nuova sessione di Claude Code con l'account successivo, cioè il primo account connesso che segue, in ordine di numero, quello usato per ultimo, oppure in ordine di [priorità](/docs/account-selection#priority) con `use_priority = true`. ccam stampa il cambio sullo standard error come `→ <from> → <to>`, poi avvia Claude Code con il nuovo account, come fa `ccam <name>`. `<from>` è l'account usato per ultimo oppure, con `--continue`, l'account a cui appartiene la conversazione.

**Posti nei piani Team ed Enterprise.** La scelta automatica dell'account (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, il tasto `n` della dashboard e, una volta attivato, [`auto_switch`](/features/auto-switch)) passa anche da un posto all'altro della stessa organizzazione Claude Team o Enterprise, e questo può violare i termini di Anthropic. Leggi le [domande frequenti](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) e verifica con la tua organizzazione e con Anthropic prima di farci affidamento.

### Scegliere l'account con più margine

```sh
ccam next --auto
ccam next --auto --max-usage 80
ccam next --auto --strategy balance
```

`--auto` consulta l'utilizzo di tutti gli account insieme, come fa `ccam usage`, e sceglie l'account connesso con più margine, saltando gli account al 100% ([come](/docs/account-selection#choosing-by-usage)). La riga `→` riporta allora il motivo della scelta. Due opzioni cambiano il modo in cui ccam ordina gli account:

- `--max-usage <1-100>`: vengono prima gli account sotto questo utilizzo, e gli altri solo quando nessuno è sotto la soglia. Senza l'opzione vale `auto_max_usage` di `config.toml`, altrimenti 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom` prende, tra gli account entro 3 punti dall'utilizzo su 5 ore più basso, quello con l'utilizzo settimanale più basso; `expiring` l'account la cui finestra di 5 ore si azzera prima; `expiring-weekly` l'account la cui settimana si azzera prima; `balance` quello con più quota settimanale residua per giorno ([strategie](/docs/account-selection#choosing-by-usage)). Senza l'opzione vale `auto_strategy`, altrimenti `headroom`.

```sh
ccam next --auto --cross-org
ccam next --auto --wait
```

- `--cross-org`: sceglie anche account di un'altra organizzazione. Senza questa opzione, ccam resta nell'organizzazione dell'account che lasci, a meno che non sia impostato `cross_org = true` ([organizzazioni](/docs/account-selection#staying-in-one-organization)).
- `--wait[=<duration>]`: quando nessun account ha margine, aspetta che il primo si azzeri invece di uscire con codice 75. ccam aspetta al massimo 5 ore, o quanto indichi tu (`--wait=2h`). Il valore va dopo `=`: `--wait 2h` viene rifiutato con il suggerimento `--wait takes its value after '=': --wait=2h` ([dettagli](/docs/account-selection#when-no-account-has-room)).

Queste quattro opzioni funzionano solo insieme a `--auto`.

### Continuare la conversazione

```sh
ccam next --continue
ccam next -c --auto
ccam next -c --brief
```

`--continue` (`-c`) apre sul nuovo account l'ultima conversazione di questa cartella invece di una nuova sessione, che i due account condividano o no la cronologia. Insieme a `--auto`, la conversazione va all'account con più margine. Più sotto, [`--continue`](#continue) spiega come ccam trova la conversazione e la trasferisce.

`--brief` funziona solo con `--continue`. Invece di riprendere tutta la conversazione, il nuovo account ne inizia una nuova da un riassunto che ccam scrive dell'ultima, così non deve rileggere l'intera conversazione ([`--brief`](#brief)).

### Passare opzioni a Claude Code

```sh
ccam next -c --auto --dsp
ccam next -c --auto -- --model opus
```

`--dsp` avvia Claude Code con `--dangerously-skip-permissions`, come se avessi dato quell'opzione dopo `--`. A differenza di `ccam <name>`, che passa a Claude Code tutto ciò che segue il nome, `ccam next` legge da sé i propri argomenti. Le altre opzioni di Claude Code, come `--model`, vanno quindi dopo `--`, e ccam le passa a `claude` invariate; con `--continue`, ccam mette prima gli argomenti di `--resume`. Senza `--`, ccam si ferma con `ccam: unknown flag: --model`.

### Anteprima della scelta

```sh
ccam --dry-run next --auto
```

`--dry-run` stampa `→ <from> → <to>` e la riga di comando che ccam eseguirebbe, senza avviare Claude Code e senza registrare un avvio, così la rotazione non avanza. Se c'è anche `--continue`, dice pure quale conversazione continuerebbe:

```console
$ ccam --dry-run next --auto --continue
→ personal → work (12% of its 5 hours used, the least)
  continuing "Fix the flaky tests" (about 182k tokens); work does not share personal's history, so Claude Code copies it into work
CLAUDE_CONFIG_DIR=/home/you/.local/share/ccam/profiles/work CCAM_PROFILE=work /usr/local/bin/claude --resume /home/you/.local/share/ccam/profiles/personal/projects/-home-you-code-app/4f1c….jsonl --fork-session
```

## Come funziona

Ogni avvio tramite ccam scrive la propria ora in `~/.local/state/ccam/last-used/<name>`, e `ccam next` legge questi file per sapere quale account hai usato per ultimo.

1. ccam elenca gli account che hanno un login funzionante: un login di Claude in `.credentials.json` (o, su macOS, nel Portachiavi) che non sia scaduto del tutto né cancellato da Claude Code. Gli account che usano una chiave API non hanno limiti di piano e non vengono mai scelti.
2. Senza `--auto`, ccam procede a turno: parte dall'account usato per ultimo e prende il successivo account connesso, in ordine di numero; con `use_priority = true`, in ordine di priorità, poi di numero. Con `--continue`, parte dall'account che ha la conversazione e resta nella sua organizzazione, a meno che non sia impostato `cross_org = true`.
3. Con `--auto`, ccam consulta l'utilizzo di tutti gli account insieme, come fa `ccam usage`, e prende quello con più margine; con `use_priority = true` vengono considerati solo gli account con il numero di priorità più basso che hanno ancora margine. Restano esclusi gli account al 100%, quelli di un'altra organizzazione (salvo `--cross-org`) e le cartelle con il login nello stesso account Claude.
4. Poi ccam avvia l'account scelto esattamente come farebbe `ccam <name>`: controlla i link dell'account, applica la condivisione dei server MCP, registra la sessione e si sostituisce con Claude Code ([Cambiare account](/features/launch)).

[Come ccam sceglie un account](/docs/account-selection) spiega passo per passo entrambe le regole, con le impostazioni che le modificano (`auto_max_usage`, `auto_strategy`, `cross_org`, `use_priority`) e cosa succede quando nessun account ha margine: ccam esce con codice 75 oppure, con `--wait`, aspetta il primo azzeramento.

### --continue

1. ccam cerca l'ultima conversazione di questa cartella in tutti gli account: tra i file `<session>.jsonl` in `projects/<folder>/` (il nome della cartella è quello della cartella di lavoro, con i link risolti e ogni carattere diverso da una lettera o una cifra sostituito da `-`, come lo costruisce Claude Code), prende quello con il prompt o la risposta più recente. Le sessioni senza prompt né risposte, come una sessione che ha solo eseguito `/mcp`, `/usage` o `/status`, o un file vuoto, vengono saltate. Se una sessione ha lasciato una nota (per un limite di utilizzo o per `/ccam:switch`, vedi sotto) e nessuna conversazione ha un prompt o una risposta arrivati più di 2 minuti dopo la nota, ccam usa proprio quella sessione; le righe che Claude Code scrive a `/exit` non contano.
2. L'account a cui appartiene la conversazione è quello che lasci, e il nuovo account viene scelto come descritto sopra, nella stessa organizzazione a meno che non sia impostato `cross_org = true` (o `--cross-org` insieme a `--auto`). Quando più account condividono quella cronologia, la conversazione appartiene a quello il cui `.claude.json` dice di averla eseguita per ultimo (`lastSessionId`), altrimenti a quello usato per ultimo.
3. Se il nuovo account condivide quella cronologia (la stessa cartella di gruppo), ccam avvia `claude --resume <session id>`, cioè proprio quella conversazione (`--continue` aprirebbe la più recente della cartella, qualunque fosse).
4. Altrimenti avvia `claude --resume <the conversation's file> --fork-session`: Claude Code copia l'intera conversazione, con un nuovo ID di sessione, nella cronologia del nuovo account, e l'originale resta com'era. Da quel momento il `--continue` del nuovo account la trova.
5. A meno che tu non indichi `--agent` dopo `--`, ccam passa anche l'agente con cui gira la conversazione: l'impostazione `agent` del `.claude/settings.local.json` o del `.claude/settings.json` della cartella, o del `settings.json` dell'account; altrimenti l'agente indicato dall'ultima riga `agent-setting` della conversazione. Quando copia una conversazione (passo 4), Claude Code non ripristina l'agente e proseguirebbe con il suo agente predefinito, che ha tutti gli strumenti. Se il nuovo account non condivide gli agenti, i plugin e le impostazioni di quello vecchio (le stesse cartelle `agents` e `plugins` e lo stesso `settings.json`, tramite un gruppo), ccam aggiunge una riga dopo quella sullo spostamento: `work does not share personal's agents, plugins and settings, so it may not have agent "reviewer" or may define it differently: the conversation may go on without that agent's tool limits`.

ccam indica quanto è grande la conversazione, perché il nuovo account la rilegge tutta con la sua prima risposta. Le cache dei prompt non vengono mai condivise tra organizzazioni, e ogni piano personale è un'organizzazione a sé, quindi quando i due account appartengono a organizzazioni diverse ccam aggiunge `prompt caches are not shared between organizations, so the first reply reads it all again`. Se il vecchio account ha accessi a server MCP che il nuovo non ha, ccam li elenca: `work is not signed in to MCP servers that personal is signed in to: linear (sign in with /mcp there; sign-ins are not shared)`. Condividere `history` in un gruppo evita la copia, mantiene un'unica conversazione e condivide anche i checkpoint da cui `/rewind` ripristina il codice (`file-history/`).

### --brief

`--continue` riprende l'intera conversazione, e il nuovo account la rilegge tutta con la sua prima risposta. `ccam next --continue --brief`, invece, avvia una nuova conversazione a partire da un riassunto della vecchia, che ccam scrive senza interpellare un modello:

```console
$ ccam next --auto --continue --brief
→ personal → work (12% of its 5 hours used, the least)
  starting a new conversation with ccam's summary of "Fix the flaky tests" instead of resuming it (about 182k tokens)
  summary (6k characters): /home/you/.local/state/ccam/brief/4f1c….md
```

Il riassunto contiene, in quest'ordine e solo dove c'è qualcosa da dire:

1. il titolo della conversazione;
2. il percorso della trascrizione, in cui Claude può cercare quando gli serve un dettaglio;
3. la tua prima richiesta, se ce n'erano più di quattro;
4. il riassunto scritto da Claude Code l'ultima volta che ha compattato la conversazione;
5. le tue ultime quattro richieste, con i comandi `!` e i comandi slash così come li hai digitati;
6. l'ultima risposta di Claude;
7. la lista delle cose da fare;
8. i 10 file modificati per ultimi da Claude;
9. il `git status --short --branch` della cartella, fino a 800 caratteri.

La lista delle cose da fare tiene al massimo 10 voci: prima si tolgono quelle completate, poi i passi più lontani, così restano il passo in corso e quelli subito dopo. Le parti lunghe vengono tagliate nel mezzo, e l'intero riassunto resta sotto i 16.000 caratteri.

ccam lo salva come `~/.local/state/ccam/brief/<session>.md`, leggibile solo da te, e il `--brief` successivo elimina i riassunti più vecchi di 7 giorni. Claude Code parte con un solo prompt e allega il file che il prompt menziona: `Read @"<the summary>", the summary ccam wrote of my earlier Claude Code conversation, which is not loaded here. Then reply with one or two sentences on where the work stands, and wait for my next message.` Un prompt che scrivi dopo `--` prende il posto dell'ultima frase (`Then: <your prompt>`), e le altre opzioni che metti dopo `--` lo seguono.

Claude Code chiude una menzione a un `"` e la tronca a un `#`, quindi, se il percorso del riassunto contiene uno dei due caratteri, ccam lo menziona con il percorso relativo alla cartella di lavoro. Se anche quel percorso ne contiene uno, il prompt nomina il file e Claude lo legge con il suo strumento Read, che prima chiede il permesso perché il file è fuori dalle cartelle di lavoro (in un'esecuzione `-p` in modalità Manual, Claude Code nega la lettura e Claude prosegue senza il riassunto).

`ccam --dry-run next --continue --brief` stampa il riassunto e non salva nulla. La vecchia conversazione resta com'era, e quella nuova sa solo ciò che dice il riassunto, quindi usa `--brief` quando conta più l'attività che ogni dettaglio di come ci sei arrivato. Senza `--continue`, ccam si ferma con `--brief works with --continue`; quando non riesce a leggere la conversazione o non vi trova nulla da riassumere, si ferma e spiega che `ccam next --continue` senza `--brief` la riprende per intero. Il [relay](#relay) e [`auto_switch`](#auto-switch) riprendono sempre l'intera conversazione. L'opzione `--brief` di Claude Code va dopo `--`, come le sue altre opzioni.

## Dentro Claude Code

Il [plugin di ccam](/docs/install#claude-code-plugin) aggiunge due hook (Claude Code 2.1.78 o successivo):

- Quando un turno si ferma a un limite di utilizzo, il primo hook annota la conversazione e mostra una notifica desktop nei terminali che le supportano (iTerm2, WezTerm, Windows Terminal, kitty, Ghostty): ``ccam: work hit its 5-hour limit (resets 3:45pm). `ccam next --continue` continues the conversation on another account.``

  Riconosce tutti i messaggi che Claude Code considera un limite di utilizzo: i limiti di 5 ore, settimanale, generico e per modello (`You've hit your session limit`, `You've hit your limit`, `You've reached your …` per la quota di un modello), i crediti di utilizzo e i limiti di spesa, e un'organizzazione che ha fermato l'account.

  Quando Claude Code ha scritto la richiesta rifiutata nella conversazione, l'hook registra anche la finestra piena fino al suo azzeramento ([la registrazione del limite](/features/usage#the-limit-record)), tranne che per un blocco impostato da un'organizzazione, che i suoi amministratori possono togliere in qualsiasi momento. Un breve rallentamento del server o il limite di frequenza di una chiave API non è un limite di utilizzo e l'hook lo ignora, come ignora le sessioni non presidiate (esecuzioni `-p` e sessioni in background). Un subagente o un agente di un workflow che si ferma a un limite di utilizzo conta come un arresto della sua sessione, anche mentre la conversazione principale si limita ad aspettarlo: Claude Code scrive la richiesta rifiutata nel file dell'agente, nella cartella `subagents` della sessione, e l'hook la legge da lì. Quando più agenti si fermano insieme, la sessione riceve una sola nota e una sola notifica.

  Inoltre, dalla versione 2.1.234 Claude Code resta in attesa nella sessione e riprende da solo dopo l'azzeramento delle 5 ore; la notifica ti lascia la scelta di cambiare account invece di aspettare, e con [`auto_switch`](/features/auto-switch) attivo (Linux e macOS) è ccam a cambiare account al posto tuo quando un altro account ha margine. Quando nessun altro account può subentrare, perché nessun altro account appartiene alla stessa organizzazione Team o Enterprise, o nessuno è un altro piano personale (con `cross_org` attivo può farlo qualsiasi altro account Claude), la notifica termina invece con `You have no other personal plans, so ccam cannot move this conversation.` oppure `You have no other accounts in Acme, so ccam cannot move this conversation.`
- `/ccam:switch [account]` annota la conversazione e chiude il turno prima che parta qualsiasi richiesta: digita `/exit`, poi esegui `ccam next --continue` per continuarla sull'account che hai indicato (o su quello successivo). In una sessione che non ha ancora una conversazione, dice che non c'è nulla da continuare. Parte solo quando lo digiti tu: dalla versione 0.3.2 del plugin, Claude non può eseguire `/ccam:switch`, e un job pianificato da Claude (CronCreate, ScheduleWakeup o `.claude/scheduled_tasks.json`) lo passa a Claude come semplice testo.

  Quando l'account che indichi è fuori dall'organizzazione della conversazione (un posto di un'altra organizzazione Team o Enterprise, un piano personale quando la conversazione è su un posto o viceversa, oppure un account con chiave API da una delle due parti), `ccam next --continue` chiede prima conferma, qualunque sia il valore di `cross_org`: `ccam: /ccam:switch named home, a personal plan, but this conversation is on work, a Claude Team seat in Acme. Move it to home? [y/N]`. Chiede lo stesso prima di passare a un account che sceglie da solo quando non ne indichi nessuno, e che `cross_org = true` gli permette di prendere da un'altra organizzazione: `ccam: the account picked for /ccam:switch is home, a personal plan, …`. Solo `y` o `yes` sposta la conversazione; su Linux e macOS, i tasti premuti prima della domanda vengono scartati. Qualsiasi altra risposta, o la mancanza di un terminale su cui chiedere, lascia la conversazione e la nota dove sono: ``the conversation stays on work, a Claude Team seat in Acme: it moves to home, a personal plan, only when you answer yes on a terminal. `ccam next --continue` asks again, and `ccam work --resume <session id>` continues it as work`` (se l'account l'aveva scelto ccam, `ccam next --continue` sceglie di nuovo). Come per le scelte automatiche, un account di cui ccam non riesce a stabilire l'organizzazione va bene con qualsiasi altro.

La nota si trova in `~/.local/state/ccam/handoff/<account>/<session>.json`, un file per sessione, così due sessioni dello stesso account non sovrascrivono mai l'una la nota dell'altra. Viene conservata per 12 ore e usata una sola volta, quando la sessione successiva sta per partire; un avvio che fallisce la lascia per il tentativo successivo. Appartiene alla cartella in cui la sessione è partita, anche dopo un `cd` nella shell di Claude Code. `ccam rename` aggiorna i nomi che contiene; se nel frattempo l'account indicato nella nota è stato rimosso, ccam lo segnala e sceglie come al solito.

### Relay

Con `relay = true` in cima a `config.toml`, ccam resta in esecuzione accanto alle sessioni interattive invece di sostituirsi con Claude Code, e dopo `/ccam:switch` continua da solo la conversazione di quella sessione (non agisce sulla nota lasciata da un'altra sessione): l'hook chiude Claude Code, e ccam esegue `ccam next --continue` con la nota di quella sessione. Se non hai indicato un account, prende quello con più margine, tenendo conto del modello della conversazione; e quando `cross_org = true` permette che sia un account di un'altra organizzazione, pone la domanda vista sopra prima di spostare lì la conversazione. Su Windows l'hook non può chiudere Claude Code: digita `/exit`, e ccam continua la conversazione. L'hook non chiude Claude Code nemmeno per un account fuori dall'organizzazione della conversazione: dice `ccam: type /exit; ccam then asks whether to continue this conversation on home, a personal plan (work is a Claude Team seat in Acme).`, e ccam pone la domanda vista sopra dopo che hai digitato `/exit`. Il prezzo è un processo ccam in attesa per ogni sessione, ed è per questo che il relay è disattivato per impostazione predefinita.

La sessione che prosegue tramite il relay mantiene ciò che la ripresa di una conversazione non ripristina: opzioni come `--add-dir`, `--mcp-config`, gli elenchi degli strumenti, `--settings`, `--plugin-dir` e le opzioni del prompt di sistema, la modalità dei permessi della conversazione, il livello di effort della sessione e l'agente con cui gira la conversazione (vedi [`--continue`](#continue)). `--model` e `--name` li ripristina Claude Code stesso dalla conversazione. Tutto il resto (`--worktree`, `--debug`, `--remote-control`, opzioni che ccam non conosce) viene elencato in `ccam: not carried over: …`. Il cambio non pone mai la domanda sulla cronologia condivisa, e ciò che hai digitato mentre era in corso viene scartato; l'unica domanda possibile è quella prima di un account di un'altra organizzazione.

Il relay continua la conversazione solo se Claude Code è terminato nel modo richiesto da `/ccam:switch`: non se hai digitato prima `/exit`, se hai premuto Ctrl+C mentre terminava o se ccam ha ricevuto un hangup o un altro segnale, e nemmeno se il terminale non c'è più. In quei casi la nota resta, e `ccam next --continue` continua la conversazione più tardi. Una sessione avviata sotto il relay di una versione precedente di ccam, o una sessione non presidiata (esecuzioni `-p` e sessioni in background), l'hook non la chiude: riceve invece il messaggio che invita a digitare `/exit`. `claude remote-control` gira senza relay.

### `auto_switch`

Con `auto_switch = true` in cima a `config.toml` (Linux e macOS), ccam fa lo spostamento da solo quando Claude Code ferma una sessione interattiva a un limite di utilizzo e un altro account dello stesso tipo ha margine: l'hook del plugin chiude Claude Code, e ccam continua lì la conversazione come fa il [relay](#relay) dopo `/ccam:switch`. È disattivato per impostazione predefinita ed è sperimentale, e attivarlo potrebbe violare i [termini del tuo piano](/features/auto-switch#anthropic-s-terms). [Cambio automatico di account](/features/auto-switch) spiega come attivarlo, quando sposta una sessione, quanto costa uno spostamento, cosa non fa mai e cosa dicono i termini di Anthropic.

## Rieseguire al limite

`ccam next` serve per una sessione interattiva che si è fermata. Un'esecuzione non interattiva, come `claude -p` in uno script o in un job pianificato, non può aspettarti, quindi con `--fallback` prima del nome dell'account è ccam a cambiare account al suo posto:

```sh
ccam --fallback work -p "fix the failing tests" --output-format json
ccam --fallback -p "summarise" < notes.txt
ccam run --fallback work -p "review the diff"
```

Senza nome di account, come nella seconda riga, il primo tentativo usa l'account della cartella o quello predefinito. `ccam run --fallback work` è la forma estesa di `ccam --fallback work`.

```console
$ ccam --fallback personal -p "summarise" < notes.txt
ccam: personal reached its usage limit; running the command again as work
Summary: …
```

1. `--fallback` funziona solo insieme a `-p` o `--print`; altrimenti ccam si ferma e suggerisce `ccam next --auto --continue`.
2. ccam legge una sola volta lo standard input che arriva da una pipe, fino a 10 MiB, e lo passa a ogni tentativo. Come Claude Code, ccam aspetta al massimo 3 secondi che l'input cominci ad arrivare (tranne con `--input-format stream-json`); se una pipe resta aperta ma non invia nulla, l'esecuzione parte senza input e ccam lo segnala sullo standard error.
3. ccam avvia `claude` come processo figlio invece di usare `exec`, trattiene il suo standard output e lascia passare lo standard error man mano che arriva.
4. Quando `claude` esce con 0, o fallisce per un altro motivo, ccam passa invariati l'output trattenuto e il codice di uscita. Lo stesso vale per un'esecuzione terminata da un segnale (un codice di uscita superiore a 128): le è stato chiesto di fermarsi, quindi ccam non la riesegue.
5. Un errore conta come limite di utilizzo quando lo dice il messaggio di Claude Code, cioè uno qualsiasi dei messaggi di limite che l'[hook](#inside-claude-code) riconosce, anche dentro un output `--output-format json` o `stream-json`, oppure quando l'utilizzo dell'account mostra al 100% la finestra di 5 ore, quella settimanale o quella del modello di `--model` (compresa una registrazione del limite).
6. In quel caso ccam scarta l'output di quel tentativo ed esegue lo stesso comando con un altro account connesso: prima quello che sceglierebbe `--auto` ([come](/docs/account-selection#choosing-by-usage)), poi gli account di cui non si riesce a consultare l'utilizzo, in ordine di numero (con `use_priority = true`, prima per priorità). ccam salta gli account al 100%, non prova mai quelli con un login a chiave API e prova ogni account al massimo una volta.
7. Se tra gli argomenti c'è `-c`, `--continue`, `-r` o `--resume`, ccam prova solo gli account dello stesso gruppo di cronologia, così la conversazione si può trovare.
8. ccam prova solo gli account della stessa organizzazione, come con `--auto` (`cross_org = true` toglie questo vincolo).

ccam sceglie l'account successivo con le stesse regole di `--auto` (`auto_max_usage`, `auto_strategy`, la finestra di `--model`). Quando non resta nessun account, ccam stampa l'output dell'ultimo tentativo, dice che nessun account connesso ha ancora margine ed esce con codice 75. Con `--wait` prima del nome dell'account (`ccam --fallback --wait=2h work -p …`), invece, aspetta che il primo account si azzeri e poi può riprovare tutti gli account; prima di riprovare aspetta sempre almeno una volta, così non riesegue subito il comando con un account che ha appena raggiunto il limite. La durata limita il tempo di attesa totale dell'esecuzione, non le singole attese. Se la scrivi con uno spazio (`--wait 30m`), ccam la rifiuta con lo stesso suggerimento di `ccam next`. Un `--` iniziale prima degli argomenti di Claude Code funziona come per qualsiasi avvio (`ccam --fallback work -- -p …`). `ccam --dry-run --fallback work -p …` stampa il comando del primo tentativo.

Le sessioni interattive non cambiano account da sole, a meno che tu non attivi [`auto_switch`](/features/auto-switch). Con `ccam statusline install`, la riga di stato aggiunge `→ ccam next --auto --continue` quando l'utilizzo su 5 ore o quello settimanale arriva al 90%, a meno che non incorpori un tuo comando per la riga di stato ([L'utilizzo di ogni account](/features/usage)).

## Sicurezza e casi limite

- Gli account senza login non vengono mai scelti. Se non c'è un altro account connesso, `ccam next` da solo si ferma con `no logged-in account other than <name>`.
- Con `--continue` e nessuna conversazione nella cartella: `no account has a conversation in <folder> to continue`.
- Con `--auto`, quando la regola dell'organizzazione non lascia nessun account: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.
- Con `--auto` e nessun account connesso: `no logged-in account to pick`. Quando ogni account è pieno o ha un utilizzo sconosciuto: `` no account with known usage and headroom (see `ccam usage`) ``. In entrambi i casi il codice di uscita è 75.
- `--max-usage`, `--strategy`, `--wait` e `--cross-org` funzionano solo con `--auto`, e un valore fuori dall'intervallo 1-100 o una strategia sconosciuta vengono rifiutati.
- Un fork copia la conversazione, non il resto dello stato dell'account: i checkpoint nel `file-history/` dell'account originale non la seguono, a meno che la cronologia non sia condivisa.
- `--auto` fa richieste di rete anche con `--dry-run`. Si limita a leggere, e non scrive mai i file dei token.
- L'account scelto si avvia seguendo lo stesso percorso di `ccam <name>`, quindi valgono gli stessi controlli, compreso l'avviso quando in questa cartella è già in esecuzione un'altra sessione di Claude Code che condivide la stessa cronologia.
- `last-used` viene scritto solo quando Claude Code si avvia davvero. `--dry-run` non lo tocca, quindi un dry run non fa avanzare la rotazione.
- `--fallback` trattiene lo standard output finché un tentativo non termina, quindi un output in streaming come `--output-format stream-json` arriva tutto insieme alla fine. Un client che invia input `stream-json` in streaming e aspetta le risposte prima di mandarne altro non può usare `--fallback`. I file che il primo tentativo ha modificato prima di raggiungere il limite restano modificati; il tentativo successivo ricomincia il prompt da capo.

## Pagine correlate

- [Come ccam sceglie un account](/docs/account-selection)
- [Cambio automatico di account](/features/auto-switch)
- [L'utilizzo di ogni account](/features/usage)
- [Condivisione tra account](/features/share)
- [Cosa fare quando Claude Code raggiunge il limite di utilizzo](/guides/usage-limit-workflow)
