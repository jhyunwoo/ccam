---
title: "Domande frequenti"
metaTitle: "FAQ di ccam: più account Claude Code"
description: "Risposte su ccam, account Claude Code, limiti di utilizzo, condivisione, privacy e sistemi supportati."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "8a178916aab6"
---

## ccam è uno strumento ufficiale di Anthropic?

No. ccam è un progetto open source non ufficiale, non affiliato ad Anthropic né approvato da Anthropic. Usa l'impostazione `CLAUDE_CONFIG_DIR`, che [la documentazione di Claude Code descrive](https://code.claude.com/docs/en/env-vars) per usare più account in parallelo.

## Posso usare più account Claude Code?

Dipende dai termini di ciascun account e, per gli account di lavoro, dalle regole della tua organizzazione: i [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) di Anthropic per Pro e Max, i suoi [Commercial Terms](https://www.anthropic.com/legal/commercial-terms) per Team ed Enterprise e la sua [Usage Policy](https://www.anthropic.com/legal/aup) per tutti. Controllali prima di usare più account. ccam non aumenta, non unisce e non nasconde i limiti di un account, e ogni account continua a fermarsi ai suoi. ccam sposta il tuo lavoro su un altro dei tuoi account quando glielo chiedi, oppure da solo quando si raggiunge un limite, se attivi [`auto_switch`](/features/auto-switch) (Linux e macOS). Prima di usarlo, verifica se per i tuoi account è consentito: la decisione spetta a te.

**Posti nei piani Team ed Enterprise.** La scelta automatica dell'account (`ccam next`, `--fallback`, `ccam pick`, [`ccam agent`](/features/agent), il tasto `n` della dashboard e [`auto_switch`](/features/auto-switch), se lo attivi) passa anche da un posto all'altro della stessa organizzazione Claude Team o Enterprise. Il centro assistenza di Anthropic dice "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (ogni posto di un piano Team è assegnato nominativamente a una sola persona, e solo quella persona può usarlo) e "Users can't route their work through another user's account to use that user's remaining usage" (gli utenti non possono far passare il proprio lavoro dall'account di un altro utente per sfruttarne l'utilizzo residuo) ([piani Team](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); lo stesso vale per i [piani Enterprise](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)). Usare la scelta automatica tra i posti può quindi violare i termini di Anthropic. Decidi tu se usarla in questo caso: verifica con la tua organizzazione e con Anthropic prima di farci affidamento. Per i piani personali (Pro, Max) vale il paragrafo precedente.

## ccam aggira i limiti di utilizzo?

Non oltre il limite di un account: ogni account mantiene i suoi limiti e si ferma quando li raggiunge, e ccam non li aumenta, non li unisce e non li nasconde. ccam te li mostra e, quando un account li esaurisce, ti fa continuare su un altro dei tuoi account; con `auto_switch` attivo lo fa da solo (vedi la domanda successiva). Tra i posti di una stessa organizzazione Team o Enterprise, continuare su un altro posto consuma l'utilizzo residuo di quel posto, e il centro assistenza di Anthropic lo esclude quando il posto è di un altro utente (vedi Posti nei piani Team ed Enterprise, più sopra).

## ccam può cambiare account da solo quando una sessione arriva al limite?

Solo se lo attivi. Con `auto_switch = true` in cima a `~/.config/ccam/config.toml` (Linux e macOS; disattivato per impostazione predefinita e sperimentale), quando Claude Code ferma una sessione interattiva (una di quelle avviate da ccam) a un limite di 5 ore, settimanale, di Opus, di Sonnet o di Fable, ccam chiude la sessione e continua la conversazione con un altro dei tuoi account che ha margine: un altro posto della stessa organizzazione Team o Enterprise, oppure un altro piano personale (Pro, Max). Non cambia mai account prima del limite, non tiene mai d'occhio il tuo utilizzo in background e non porta mai il lavoro fuori da un'organizzazione Team o Enterprise, né dentro.

Sui posti, ccam sposta il tuo lavoro da un posto all'altro, e questo può violare i termini di Anthropic (vedi Posti nei piani Team ed Enterprise, più sopra). Per i piani personali, i termini di Anthropic non affrontano chiaramente la questione: i Consumer Terms vietano di accedere ai Servizi "through automated or non-human means" (con mezzi automatizzati o non umani) senza un permesso esplicito di Anthropic, e uno spostamento invia un messaggio per conto tuo. Sta a te decidere se attivarlo.

La pagina [`auto_switch`](/features/auto-switch) elenca tutte le condizioni e cosa costa uno spostamento.

## Come si usano due account Claude Code sullo stesso computer?

Dai a ogni account una cartella di configurazione tutta sua con `CLAUDE_CONFIG_DIR`. ccam lo fa al posto tuo: esegui `ccam add` per ogni account, poi avviali con `ccam personal` e `ccam work`, oppure con scorciatoie a cui dai tu il nome, come `ccwork`. [Prima configurazione](/docs/quick-start) ti guida passo passo, e la [guida](/guides/multiple-claude-code-accounts) mostra anche come farlo a mano.

## Come continuo una conversazione su un altro account?

Esegui `ccam next --continue` nella cartella: porta l'ultima conversazione della cartella sull'account successivo (con `--auto`, su quello con più margine). Dentro Claude Code, `/ccam:switch` del [plugin di ccam](/docs/install#claude-code-plugin) fa lo stesso con la sessione in cui ti trovi. Se i due account condividono la cronologia delle conversazioni (`ccam group set default --add history`, oppure un gruppo solo per loro: `ccam group add pair --items history --members work,side`), il nuovo account apre proprio quella conversazione; altrimenti Claude Code la copia nella cronologia del nuovo account. Aggiungi `--brief` per far partire il nuovo account da un breve riassunto invece che dall'intera conversazione. Tutte le opzioni sono in [Continuare al limite](/features/next).

## ccam vede o invia il mio login?

ccam non condivide e non copia mai il tuo login Claude da un account all'altro, e non copia mai gli accessi ai server MCP. Legge il token di accesso di un account solo per chiedere all'endpoint di utilizzo di Anthropic quanto ha consumato quell'account: per `ccam usage`, la dashboard, `ccam doctor` e la scelta automatica (`ccam next --auto`, `ccam pick`, `ccam agent`, `--fallback` e `auto_switch` quando una sessione arriva al limite). Rinnova un token scaduto solo nella dashboard e con `ccam usage --refresh`, e fa rinnovare a Claude Code un login che si trova nel Portachiavi di macOS; con `usage_source = "claude"` non invia alcun token e legge il login salvato (il file, o la voce nel Portachiavi di macOS) solo per capire se funziona ancora. `ccam ext` e `ccam doctor` leggono i nomi degli accessi ai server MCP di un account, mai i loro token. ccam non ha telemetria. A parte queste consultazioni, l'unica richiesta che fa di sua iniziativa è il controllo della dashboard su GitHub per vedere se esiste una release più recente di ccam, e questa richiesta non contiene nulla su di te o sui tuoi account.

## Come accedo su un server remoto?

Esegui come al solito `ccam add` o `ccam login <name>` nella sessione SSH. Claude Code aspetta l'accesso sul server, quindi il browser del tuo computer finisce su una pagina `http://localhost:<port>/callback?code=…` che non si carica. Copia quell'indirizzo dal browser e incollalo nel terminale: ccam lo passa a Claude Code sul server, che completa l'accesso. L'indirizzo contiene un codice monouso, quindi non condividerlo.

## Dove vengono salvati i miei account?

In `~/.local/share/ccam/profiles/<name>/`, una cartella per account. Su macOS Claude Code conserva il login vero e proprio nel Portachiavi, con un nome ricavato da quella cartella: per questo su macOS `ccam rename` mantiene il vecchio nome della cartella.

## Cosa succede alla mia ~/.claude esistente?

Niente, a meno che tu non esegua `ccam import` o `ccam migrate`. L'importazione registra la cartella dov'è, quindi `claude` da solo e `ccam <name>` continuano a usare lo stesso account e le stesse impostazioni. `ccam migrate` copia impostazioni, `CLAUDE.md`, estensioni e server MCP della cartella nel gruppo condiviso `default`, e la cartella si limita a leggerla.

## Su quali sistemi funziona ccam?

Linux (Ubuntu, Debian, Fedora, Arch, Alpine e altre distribuzioni), macOS e Windows 10 e 11, in modo nativo o dentro WSL. Su Windows, per condividere file come `settings.json` serve la Modalità sviluppatore; le cartelle condivise funzionano anche senza, e in quel caso il primo `ccam add` crea il gruppo `default` solo con server MCP ed estensioni ([condivisione su Windows](/features/share#on-windows)).

## Perché un server MCP compare in un solo account?

I server aggiunti dentro una sessione con `claude mcp add` vengono salvati solo per quell'account e, senza `-s user`, solo per la cartella corrente. ccam te lo segnala al successivo avvio dell'account, e `ccam mcp list` e `ccam ext` li mostrano; per spostare il server nel gruppo condiviso usa `ccam mcp import <account> <server>`.

## ccam rallenta Claude Code?

Avviare Claude Code tramite ccam aggiunge circa 4 millisecondi, misurati con `scripts/perf-check.sh` su un portatile. ccam legge un piccolo file, controlla i link condivisi e poi si sostituisce con `claude`, quindi per impostazione predefinita non è in esecuzione mentre lavori. Windows non può sostituire un processo, quindi lì ccam avvia Claude Code e ne aspetta la fine, senza fare nient'altro. Con `relay` o `auto_switch` attivi, ccam resta in esecuzione allo stesso modo accanto a ogni sessione interattiva, così può continuare la conversazione su un altro account.

## Come aggiorno ccam?

Esegui `ccam update`. Scarica l'ultima release, ne verifica il checksum e sostituisce il file `ccam`; `ccam update --check` ti dice solo se esiste una release più recente. Anche la dashboard ti avvisa quando ne esce una nuova, e `U` la installa dopo averti chiesto conferma; ccam non si aggiorna mai da solo. Se hai installato il pacchetto `.deb`, installa invece il nuovo `.deb` con apt. Vedi [Aggiornamento](/docs/install#update).

## Come disinstallo ccam?

Esegui `ccam uninstall`. Elenca cosa verrà rimosso e chiede conferma, poi rimuove tutti gli account (dopo averli disconnessi), i comandi scorciatoia, `~/.config/ccam`, `~/.local/share/ccam`, `~/.local/state/ccam` e il comando `ccam`. Una `~/.claude` importata resta al suo posto, con una copia di ciò che condivideva nei suoi gruppi. Vedi [Disinstallazione](/docs/install#uninstall).
