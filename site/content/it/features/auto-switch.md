---
title: "Cambio automatico di account"
description: "Con auto_switch attivo, ccam sposta una sessione di Claude Code ferma al limite di utilizzo su un altro tuo account con margine e lì continua la conversazione."
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

Con `auto_switch = true` (Linux e macOS), quando Claude Code ferma una sessione a un limite di utilizzo, ccam la sposta da solo su un altro account e la conversazione prosegue lì, senza che tu debba dare alcun comando. Il cambio automatico è disattivato per impostazione predefinita ed è sperimentale, e attivarlo potrebbe violare i termini del tuo piano ([sotto](#anthropic-s-terms)). Se non lo attivi, cambi account tu con `ccam next --continue` o `/ccam:switch` ([Continuare al limite](/features/next)).

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**Posti nei piani Team ed Enterprise.** Sui posti Team ed Enterprise, `auto_switch` sposta il tuo lavoro su un altro posto della stessa organizzazione, e questo può violare i termini di Anthropic. Leggi le [domande frequenti](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) e verifica con la tua organizzazione e con Anthropic prima di farci affidamento.

## Come attivarlo

1. Attiva il [plugin di ccam](/docs/install#claude-code-plugin) in ogni account e usa Claude Code 2.1.214 o successivo, che passa all'hook del plugin l'ID del proprio processo (`CLAUDE_PID`).
2. Nella [dashboard](/features/dashboard) apri la scheda Settings, seleziona `auto_switch`, premi `Enter` e conferma; oppure aggiungi tu l'impostazione in cima a `config.toml`, sopra il primo `[[group]]`, `[[profile]]` o `[[folder]]`:

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. Avvia le nuove sessioni tramite ccam: `ccam <name>`, una scorciatoia o la dashboard. `auto_switch` attiva il [relay](/features/next#relay), quindi ccam resta in esecuzione accanto a ogni sessione interattiva invece di sostituirsi con Claude Code. Il prezzo è un processo ccam in attesa per ogni sessione.
4. Esegui `ccam doctor`. Finché `auto_switch` è attivo, segnala gli account senza il plugin di ccam e le versioni di Claude Code precedenti alla 2.1.214, e per i posti ripete la regola di Anthropic sui posti ([controlli](/features/doctor)).

Su Windows ccam ignora l'impostazione, e `ccam doctor` lo segnala. Lì, con `relay = true`, `/ccam:switch` e `/exit` spostano comunque una conversazione su un altro account.

## Cosa succede quando scatta un limite

1. Claude Code ferma un turno a un limite di utilizzo. L'hook del plugin sceglie un altro account con margine e chiude Claude Code.
2. ccam, in esecuzione accanto alla sessione, mostra una notifica desktop nei terminali che le supportano, per esempio `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`
3. ccam stampa la prima riga dell'esempio qui sopra ed esegue `ccam next --continue` per quella sessione con l'account scelto. Questo comando stampa le altre due righe e avvia Claude Code con le opzioni, la modalità dei permessi, il livello di effort e l'agente della sessione, come fa il relay.
4. La nuova sessione parte con un messaggio fisso, l'unico che uno spostamento invia per conto tuo (uno spostamento dopo `/ccam:switch` non invia nulla):

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

Se a raggiungere il limite è stato un subagente, il messaggio è invece questo, perché i subagenti, i workflow e i comandi in background si sono fermati insieme alla vecchia sessione:

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

Se anche il nuovo account raggiunge il suo limite, lì succede la stessa cosa. Le registrazioni dei limiti impediscono alla catena di tornare su un account prima del suo azzeramento, quindi, quando tutti gli account sono pieni, la sessione resta sull'ultimo.

Per fermare uno spostamento già iniziato, premi Ctrl+C mentre Claude Code si chiude: ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## Quando ccam sposta una sessione

ccam sposta una sessione solo quando valgono tutte queste condizioni:

1. ccam ha avviato la sessione in un terminale, senza [`--no-auto-switch`](#keep-one-session-on-its-account), e resta in esecuzione al suo fianco. Questo vale per le sessioni interattive che avvii dopo aver attivato `auto_switch`. Una sessione avviata prima, o con una versione precedente di ccam, riceve una notifica che termina con ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` Le sessioni non presidiate (esecuzioni `-p` e sessioni in background), `claude remote-control` e Claude Code avviato senza ccam non vengono mai spostati.
2. L'account ha il plugin di ccam attivato ed esegue Claude Code 2.1.214 o successivo.
3. Claude Code ha scritto nella conversazione la richiesta rifiutata, con l'orario di azzeramento, per il limite di 5 ore, settimanale, Opus, Sonnet o Fable di quell'account.
   - Quando un modello Fable ha esaurito la sua quota settimanale, Claude Code dice `You've hit your Fable limit` o `You're out of usage credits`, e la richiesta rifiutata indica la settimana di Fable. Quello è il limite di Fable, e l'account successivo deve avere margine nella propria settimana di Fable.
   - Un limite di spesa, l'esaurimento dei crediti di utilizzo su qualsiasi altra richiesta, un blocco impostato da un'organizzazione, un rallentamento del server e il limite di frequenza di una chiave API non spostano mai una sessione.
   - Il limite raggiunto da un subagente o da un agente di un workflow conta anche mentre la conversazione principale si limita ad aspettarlo. Se si tratta di un limite settimanale Opus, Sonnet o Fable, la sessione si sposta solo se la conversazione stessa usa quel modello.
4. ccam conosce il piano dell'account, dal suo `.claude.json` o da ciò che ha registrato `ccam login`. Altrimenti la notifica termina con `ccam does not know personal's plan, so auto_switch leaves this session.`
5. La sessione non è collegata a Remote Control. Con un altro account non si ricollegherebbe all'app da cui la controlli, quindi resta dov'è, e la notifica lo dice.
6. Il limite si azzera tra più di 15 minuti. Per un'attesa più breve ccam lascia la sessione a Claude Code: `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. Non hai digitato un prompt dopo il limite.
8. Un altro account ha margine ([sotto](#which-account-it-moves-to)).

## Su quale account si sposta

ccam sceglie come fa [`ccam next --auto`](/docs/account-selection#choosing-by-usage), con `auto_max_usage`, `auto_strategy` e il modello della conversazione, tra gli account dello stesso tipo di quello che lasci: un altro posto della stessa organizzazione Team o Enterprise, oppure un altro piano personale (Pro o Max). Qui `cross_org` e `--cross-org` non valgono. L'account deve inoltre avere un login che Claude Code possa rinnovare, un piano che ccam conosca e i crediti di utilizzo disattivati, deve aver dato fiducia a questa cartella in Claude Code e, se la conversazione gira come agente, deve condividere quell'agente. [Come ccam sceglie un account](/docs/account-selection#when-auto-switch-chooses) elenca tutte le condizioni.

Una finestra con una [registrazione del limite](/features/usage#the-limit-record) conta come piena, e un account su cui un'altra sessione si è spostata negli ultimi 2 minuti viene dopo gli altri.

## Quando non si sposta nulla

Quando nessun altro account ha margine, non si sposta nulla: Claude Code gestisce il limite come al solito, aspettando nella sessione oppure offrendo le sue opzioni. La notifica dice quale account si libera per primo, per esempio `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` Per i posti dice `None of your other accounts in Acme has room now`.

Quando a escludere tutti gli account con margine sono le ultime condizioni sull'account elencate sopra, la notifica indica l'account e il motivo:

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

L'hook sa che una conversazione gira come agente dall'impostazione `agent`, oppure dalla riga con il nome dell'agente che Claude Code scrive nella conversazione di tanto in tanto e quando la sessione termina. Se finora lo indica solo l'opzione `--agent` della sessione, e l'account scelto non condivide gli agenti, `ccam next --continue` non avvia nulla e conserva la nota, e una seconda notifica desktop dice ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` L'errore sullo standard error aggiunge: ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``.

## Tenere una sessione sul suo account

Uno spostamento riavvia Claude Code, e gli agenti e i workflow in esecuzione in quel momento si fermano. Per un lavoro che deve restare in un'unica sessione su un unico account, come una lunga scansione di sicurezza, avvia la sessione con `--no-auto-switch`:

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

L'opzione va prima del nome dell'account, quindi una scorciatoia come `ccwork` non può riceverla; usa invece `ccam --no-auto-switch work`. Vale solo per quella sessione: `auto_switch` resta attivo per le altre. Non puoi aggiungerla a una sessione già in esecuzione: digita `/exit`, poi riprendi la conversazione con il secondo comando.

A un limite di utilizzo la sessione resta dov'è, e la notifica lo dice: `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` Claude Code gestisce poi il limite da sé; dalla versione 2.1.234 aspetta nella sessione e continua dopo l'azzeramento di un limite di 5 ore, a meno che la sessione non sia connessa a Remote Control: in quel caso invia un prompt dopo l'azzeramento. ccam registra il limite come al solito, quindi le scelte automatiche saltano l'account fino ad allora.

Puoi comunque spostare tu la conversazione con `/ccam:switch` o `ccam next --continue`. Dopo `/ccam:switch` il relay avvia la sessione sul nuovo account anch'essa con `--no-auto-switch`; `ccam next --continue` la avvia senza. `--no-auto-switch` e `--fallback` non funzionano insieme.

## Quanto costa uno spostamento

- Claude Code si riavvia, e ci vuole qualche secondo.
- Le shell in background, i server di sviluppo e gli agenti avviati da Claude si fermano insieme alla vecchia sessione.
- Il nuovo account rilegge l'intera conversazione con la sua prima risposta, come con [`ccam next --continue`](/features/next#continue), e ccam dice quanto è grande. Uno spostamento non usa mai [`--brief`](/features/next#brief).

## Cosa non fa mai

`auto_switch` non cambia mai account prima che Claude Code segnali un limite, non tiene mai d'occhio il tuo utilizzo in background e non copia, non rinnova e non trasmette mai un login.

## I termini di Anthropic

Sui posti Team ed Enterprise, `auto_switch` sposta il tuo lavoro su un altro posto della stessa organizzazione. Il centro assistenza di Anthropic dice: "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (ogni posto di un piano Team è assegnato nominativamente a una sola persona, e solo quella persona può usarlo) e "Users can't route their work through another user's account to use that user's remaining usage" (gli utenti non possono far passare il proprio lavoro dall'account di un altro utente per sfruttarne l'utilizzo residuo) ([piani Team](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); lo stesso vale per i [piani Enterprise](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)).

Per i piani personali (Pro, Max), i termini di Anthropic non dicono se i tuoi account possano subentrare automaticamente l'uno all'altro quando arrivano a un limite. I [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) vietano di accedere ai Servizi "through automated or non-human means, whether through a bot, script, or otherwise" (con mezzi automatizzati o non umani, tramite un bot, uno script o in altro modo) salvo esplicita autorizzazione di Anthropic, e uno spostamento invia per conto tuo uno dei messaggi fissi visti sopra. La [Usage Policy](https://www.anthropic.com/legal/aup), in vigore dal 12 novembre 2026, elenca tra le cose che vieta "Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products" (aggirare intenzionalmente le funzionalità, le restrizioni o le protezioni previste nei nostri prodotti, o interferire con esse).

ccam non afferma che `auto_switch` rispetti questi termini. Attivarlo è una tua decisione, e il rischio è tuo: Anthropic può sospendere un account, o l'accesso di un'organizzazione Team o Enterprise, quando ritiene che i termini siano stati violati.

## Pagine correlate

- [Continuare al limite](/features/next)
- [Come ccam sceglie un account](/docs/account-selection)
- [L'utilizzo di ogni account](/features/usage)
- [Controllare e riparare](/features/doctor)
