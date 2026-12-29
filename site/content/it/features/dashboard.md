---
title: "La dashboard"
description: "In un terminale, ccam apre una dashboard a schermo intero con account, gruppi, regole per cartella, estensioni e controlli; ogni modifica mostra prima il piano."
updated: 2026-12-30
order: 10
translation: machine
sourceHash: "a910039104e5"
---

`ccam` senza argomenti apre una dashboard a schermo intero quando standard input e standard output sono un terminale; altrimenti stampa l'elenco di `ccam list`. La dashboard mostra tutti gli account, con utilizzo e gruppi, e da lì fai quello che fanno i comandi: avviare, aggiungere, fare il login, cambiare i gruppi, impostare le regole per cartella, elencare le sessioni in background, controllare e riparare. Quando avvii un account o ti colleghi a una sessione in background, la dashboard si chiude; quando aggiungi un account o fai il login, ti lascia il terminale per un momento e poi ricompare.

```console
 ccam v0.14.0 · 3 accounts · 2 groups               ✔ default · ▸ this folder · • running

 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Your Claude accounts and their usage limits; enter launches the selected one.

 All accounts (2 of 3)  5-hour ████░░░░  48%   Weekly ██████░░  70%   Fable ████░░░░  49%
    # Account       5-hour        Weekly        Fable         Last  Groups
   1. personal ✔  ↻  72% 1h 40m    41% 3d 6h     88% 3d 6h    -     default
 ❯ 2. work      ▸•   25% 4h 12m   100% 22m       10% 5d 2h    -     default team
   3. side          ✘ not logged in                           -     no group

 enter to launch · n for most room · r to refresh · a to add · ? for shortcuts
```

Sotto i nomi delle schede, una riga spiega in una frase a cosa serve la scheda corrente. In un terminale più largo, la scheda Accounts mostra anche l'email di ogni account. In un terminale largo almeno 92 colonne circa, in fondo alla riga delle schede vedi, in ogni scheda, se [`auto_switch`](/features/auto-switch) è attivo (Linux e macOS; Windows lo ignora); la [scheda Settings](#the-settings-tab) lo attiva o lo disattiva. Quando è attivo, la scheda Health elenca cosa manca ancora perché funzioni: Claude Code 2.1.214 o versioni successive e il plugin di ccam attivato in ogni account che accede con un abbonamento Claude. Finché le [priorità](/docs/account-selection#priority) sono attive, la riga delle schede mostra anche `priority on` dove c'è spazio, e la scheda Accounts aggiunge una colonna `Prio` (`-` se non c'è). Quando gli account sono scelti con una [strategia](/docs/account-selection#choosing-by-usage) diversa da quella predefinita, la riga delle schede la nomina dove c'è spazio: `by weekly reset`, `by 5-hour reset` o `by balance`. Un terminale stretto toglie prima `priority on`, poi la strategia.

Ogni volta che si apre, la dashboard chiede a GitHub, in background, se esiste una release più recente di ccam. La prima schermata non aspetta mai la risposta, e se sei offline non compare nulla. Se la release c'è, una riga sotto il titolo consiglia di installarla:

```console
 ● ccam 0.10.2 is available (you have 0.10.1) · press U to update
```

`U` chiede conferma e poi aggiorna come [`ccam update`](/features/update): controlla la release con i checksum SHA-256 e sostituisce ccam in un solo passaggio. La dashboard che hai davanti è ancora la versione vecchia, quindi esci e riavvia `ccam`. Se da qui l'aggiornamento non è possibile, per esempio con una copia di ccam installata dal pacchetto `.deb`, la dashboard mostra lo stesso consiglio di `ccam update` e continua a proporre l'aggiornamento.

Per disegnare la prima schermata basta `config.toml`, quindi compare in molto meno di 100 ms; l'utilizzo arriva man mano che i singoli account rispondono. Ogni limite ha la sua colonna: la finestra di 5 ore, la finestra settimanale per tutti i modelli e la finestra settimanale riservata a Fable; `-` indica che l'account non ha quella finestra. Ogni colonna mostra la percentuale usata e quanto manca all'azzeramento della finestra (`1h 40m`, `3d 6h`), con un conto alla rovescia finché la dashboard resta aperta; in un terminale largo circa 94 colonne o più compare anche una barra davanti alla percentuale. La percentuale diventa gialla all'80% e rossa al 100%. `↻` segna un account con un azzeramento del limite ancora da usare, che puoi sfruttare con `/limit-reset` di Claude Code. ccam lo ricava solo da quello che Claude Code ha salvato nella cartella dell'account durante l'ultima esecuzione, se risale agli ultimi tre giorni: un account senza il simbolo potrebbe quindi averne comunque uno, e la dashboard non sa dire quanti. Se una consultazione fallisce, i valori presi dalla cache compaiono attenuati. Una finestra che Claude Code ha segnalato come piena resta al 100% fino all'azzeramento.

Un account con il token di accesso scaduto, come succede dopo qualche ora di inattività, all'inizio mostra i valori della cache attenuati; nel frattempo ccam rinnova il token, come fa [`ccam usage --refresh`](/features/usage#expired-logins), e poi mostra i valori aggiornati. Se il token non si è potuto rinnovare, i valori restano attenuati, oppure compare un `⚠ token expired` attenuato quando non ce ne sono. Fuori dal Portachiavi di macOS, per esempio, ccam non rinnova il login di un account in esecuzione. Quando la cartella di un altro account contiene lo stesso login, ccam lo rinnova solo quando premi `r`, perché il rinnovo disconnette l'altro account. `⚠ login expired` significa che per quell'account serve `ccam login`.

Con due o più account, la riga sopra la tabella mostra quanta parte dei limiti di tutti gli account è usata: per ogni finestra, la percentuale media degli account che la riportano, con un account al limite conteggiato come 100%. `All accounts (2 of 3)` significa che un account non ha dati (sta ancora caricando, ha il login scaduto o usa una chiave API); per Fable contano solo gli account che hanno una finestra di Fable. In un terminale più stretto di circa 75 colonne questa riga mostra le percentuali senza barre, e sotto circa 62 colonne comincia con `All (2 of 3)`. Quando gli account non stanno tutti sullo schermo, questa riga e le intestazioni delle colonne restano sopra di essi, e `↑ 2 more` e `↓ 1 more` contano gli account fuori vista.

## Schede

| Scheda | Cosa mostra | Tasti |
| --- | --- | --- |
| Accounts | numero, nome, email, utilizzo su 5 ore, settimanale e di Fable con il tempo che manca a ogni azzeramento, ultimo uso, gruppi; `✔` l'account predefinito, `▸` l'account di questa cartella, `•` in esecuzione (anche Claude Code avviato senza ccam: `claude` da solo, un IDE, le sessioni in background e il loro daemon), `↻` ha un azzeramento del limite non usato | vedi sotto |
| Agents | quello che elenca [`ccam agents`](/features/agents): le sessioni in background e le sessioni aperte di tutti gli account, con stato, cartella e ora di avvio (vedi sotto) | `enter` si collega (come `ccam attach`), `x` ferma, `r` ricarica |
| Tokens | i token inviati e ricevuti per ora o per giorno, di tutti gli account o di uno solo, in un grafico e in una tabella (vedi sotto) | `d` ore o giorni, `a` l'account successivo, `↑`/`↓` si spostano, `r` riconta |
| Groups | ogni gruppo, cosa condivide e i suoi account, più gli account che non sono in nessun gruppo | `enter` modifica, `n` nuovo, `e` rinomina, `x` rimuove |
| Folders | le regole di [`ccam folder`](/features/folder) e quella che vale qui, anche se sei arrivato nella cartella tramite un link simbolico (ccam salva le nuove regole con i link già risolti) | `n` usa un account qui, `enter` cambia, `x` rimuove |
| Extensions | quello che mostra [`ccam ext`](/features/ext): ogni estensione una sola volta, con i gruppi da cui arriva, `off:` seguito dagli account in cui un plugin non è attivo, i server propri dell'account che valgono solo per questa cartella, `This folder's project` e i problemi che non riguardano nessun account | `r` ricarica |
| Sign-ins | i server MCP a cui ogni account deve ancora accedere, con un link di accesso e il suo stato (vedi sotto) | `enter` apre il link, `o` apre tutti i link in attesa, `p` incolla l'URL di reindirizzamento, `x` salta, `r` ricontrolla |
| Health | quello che segnala [`ccam doctor`](/features/doctor), con un riquadro per account (vedi sotto) | `f` ripara il riquadro selezionato, `F` ripara tutto (`doctor --fix`), `↑`/`↓` passano da un riquadro all'altro |
| Settings | se le [priorità](/docs/account-selection#priority) sono attive, come vengono [scelti gli account in base all'utilizzo](/docs/account-selection#choosing-by-usage) e se [`auto_switch`](/features/auto-switch) è attivo (vedi sotto) | `↑`/`↓` si spostano, `enter` attiva o disattiva, oppure sceglie |

Con `←`/`→` o `Tab` cambi scheda, e con `?` vedi i tasti della scheda corrente. `r` aggiorna l'utilizzo saltando la cache breve e rinnovando i token di accesso scaduti, e ricarica le schede Agents, Tokens, Extensions, Sign-ins e Health. `q` o `Esc` chiudono la dashboard. Se un rinnovo è già partito, la dashboard ne aspetta la risposta prima di chiudersi o di avviare un account: il server potrebbe aver sostituito il refresh token, e solo quella risposta contiene il login.

## Tasti della scheda Accounts

| Tasto | Cosa fa |
| --- | --- |
| `Enter` | Avvia Claude Code con l'account selezionato |
| `1`–`9` | Va all'account con quel numero; per il 12 digita `1` `2` in rapida successione. Solo `Enter` avvia l'account |
| `↑`/`↓`, `k`/`j` | Sposta la selezione |
| `n` | Avvia l'account che sceglierebbe [`ccam next --auto`](/features/next) ([come sceglie](/docs/account-selection#choosing-by-usage)) |
| `o` | Avvia con opzioni: `--continue`, `--resume`, altri argomenti oppure un dry run |
| `u` | Dettagli sull'utilizzo: le finestre di 5 ore, settimanali e per modello con i rispettivi azzeramenti, se l'account ha un azzeramento del limite non usato e da dove vengono i numeri |
| `a` | Aggiunge un account (con la procedura guidata descritta più avanti) |
| `l` | Rifà il login |
| `s` | Sceglie i gruppi dell'account |
| `d` | Lo rende l'account predefinito |
| `f` | Lo usa nella cartella corrente |
| `e` | Lo rinomina |
| `c` | Imposta o rimuove il suo comando scorciatoia |
| `p` | Imposta la sua [priorità](/docs/account-selection#priority): 1 o più, il numero più basso viene usato per primo; vuoto per nessuna. Le priorità contano solo finché sono attive nella [scheda Settings](#the-settings-tab) |
| `x` | Lo rimuove (prima chiede conferma, con No già selezionato) |

## La scheda Health

Quando la apri, la scheda Health esegue i controlli di [`ccam doctor`](/features/doctor) e ne mostra la stessa vista: una prima riga con un simbolo per ogni account, poi un riquadro per account. Ogni riga di un riquadro corrisponde a un'area controllata, a cominciare da `Folder`, `Login` e `Share links`, ed è segnata con `✔` (OK), `ℹ` (informazione), `⚠` (avviso) o `✘` (errore): così vedi subito quale account ha un problema e dove. Le segnalazioni che non riguardano nessun account finiscono in un riquadro `General`.

```console
 ✘ personal   ⚠ work

 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

 4 problems; f repairs the selected box, F all of them (ccam doctor --fix).
```

`↑`/`↓` passano da un riquadro all'altro, e il riquadro selezionato ha il bordo nel colore di evidenziazione. `f` ripara solo il riquadro selezionato, come farebbe `ccam doctor --fix`: sul riquadro di un account ripara soltanto quell'account, sul riquadro `General` le segnalazioni che non riguardano nessun account (percorsi dei plugin e scorciatoie); tutti gli altri account vengono solo ricontrollati. Prima chiede conferma (``Like `ccam doctor --fix`: missing links and group folders are made, and a real file where a link belongs is backed up first; where the group has its own copy, the account then sees the group's. Nothing is lost.``), e su un riquadro senza niente da riparare dice soltanto `nothing to repair in <name>`. `F` ripara tutto in una volta, come `ccam doctor --fix`, e `r` ripete i controlli.

## La scheda Agents

La scheda Agents mostra quello che stampa [`ccam agents`](/features/agents): le sessioni in background e quelle aperte di tutti gli account, ciascuna con l'account a cui appartiene. Interroga in parallelo il Claude Code di ogni account (`claude agents --json`, con un timeout di 15 secondi ciascuno) la prima volta che apri la scheda, quando premi `r`, dopo che hai fermato una sessione e dopo una modifica alla configurazione; finché non hanno risposto tutti, mostra `Asking every account's Claude Code for its sessions…`.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Background agents and open sessions of every account; enter attaches to one.

    Account   ID        Name   State          Folder      Started
 ❯  work      -         -      open (busy)    ~/code/web  now
    personal  49ec0028  probe  blocked, idle  ~/code/app  12m

 ✘ lab: could not list its sessions: exit status 1 'claude agents --json' is
   not available in this environment.

 enter to attach · x to stop · r to reload · ? for shortcuts
```

`State` indica lo stato di una sessione in background e cosa sta facendo il suo processo, oppure `open` per una sessione interattiva, come in `ccam agents`. Se non si riesce a interrogare un account, una riga `✘` sotto l'elenco riporta quello che ha detto Claude Code: è il caso di `lab` qui sopra, che ha la vista degli agenti disattivata. Le sessioni in background terminate non compaiono (le elenca `ccam agents --all`); se tutti gli account hanno risposto e nessuno ha sessioni, la scheda dice ``No sessions. Start one in the background with `ccam <account> --bg "…"`.`` In un terminale stretto la scheda toglie prima `Started`, poi `Name`, poi `Folder`, e accorcia da sinistra i percorsi lunghi delle cartelle.

`Enter` su una sessione in background chiude la dashboard e apre la sessione in questo terminale con il suo account, come fa `ccam attach <id>`; la dashboard poi non ricompare (in Claude Code, `←` porta alla vista degli agenti e `Ctrl+Z` alla shell). Una sessione aperta non ha un ID, quindi lì `Enter` e `x` si limitano a dire che serve una sessione in background. `x` chiede conferma, con `No, keep it` già selezionato: ``It runs as personal. Like `ccam personal stop 49ec0028`, Claude Code stops it and keeps its conversation, which `ccam attach 49ec0028` opens again.`` Se rispondi sì, ccam esegue `claude stop <id>` con quell'account, conferma con ``49ec0028 (personal) stopped; `ccam attach 49ec0028` opens it again`` oppure spiega perché non ci è riuscito, e rilegge l'elenco.

## La scheda Tokens

La scheda Tokens mostra quanti token hanno usato gli account in ogni ora e quanto sono costati ai prezzi dell'API, così vedi quando si è lavorato e come cambia nel corso dei giorni. Conta le stesse richieste di [`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens), a partire dalle conversazioni presenti su questo computer: non claude.ai, e nemmeno gli stessi account su un altro computer.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Tokens sent and received per hour on this computer; cost at API list prices.

 Tokens per hour · all accounts · 24h 1.0B ($1,046) · 7d 6.7B ($5,180) · counted at 14:30

 246.5M │          █
        │          █▂                 ▂     ▆                                             ▁
        │    ▁▆    ██                 █▂  ▁ █                  ▄ ▁▅▅ ▂                   ▄█
        │    ███ ▄▅██▆   ▇            ██ ▇████               ▁▂█ ███▄█   ▁           ▃▅▁ ██
        │   ▂███▅█████▄ ▅█▇         ▃▇██▅█████▅ ▆▇█         ▃███▆█████▅ ▇█▅         ▄███▇██
      0 └─────────────────────────────────────────────────────────────────────────────────▲
                12:00       12-27       12:00       12-28       12:00       12-29

    Hour          Tokens       Cost     Sent  Received  From cache  Requests
 ❯  12-29 14:00   155.2M    $181.06   154.4M    878.4k         89%       460
    12-29 13:00   122.3M    $161.37   121.6M    683.2k         87%       362
    12-29 12:00    41.1M     $94.98    40.9M    195.2k         74%       120
   ↓ 141 more

 d for days · a for one account · r to count again · ? for shortcuts
```

L'ora più recente è a destra nel grafico e in cima alla tabella, e `▲` segna quella selezionata. `Tokens` è `Sent` più `Received`. `Cost` è quanto sono costati in dollari statunitensi ai prezzi di listino dell'API di Claude, una stima da usare per confronto: un abbonamento non viene fatturato in base a essa. `Sent` è tutto ciò che una richiesta porta con sé: il nuovo input, quello che viene letto dalla cache dei prompt e quello che vi viene scritto; `From cache` è la quota letta dalla cache. `d` passa dalle ore (gli ultimi 30 giorni) ai giorni e viceversa, e `a` passa da tutti gli account a ciascun account che ha dei token. `?` indica le richieste di cui nulla dice l'account, e gli account rimossi. In un terminale con meno di 22 righe la tabella compare senza il grafico.

Claude Code elimina le conversazioni vecchie, dopo 30 giorni se `cleanupPeriodDays` non dice altrimenti, perciò ccam conserva i numeri di ogni ora in `~/.local/state/ccam/token-hours.json`: orari, nomi degli account, conteggi e costi, mai il testo di un prompt o di una risposta. La prima volta che apri la scheda, ccam legge gli ultimi 30 giorni, e può volerci qualche secondo; dopo, solo ciò che è arrivato nel frattempo. Conta quando apri la scheda e con `r`, e nulla viene eseguito in background, quindi apri la scheda almeno una volta ogni 30 giorni per non lasciare buchi.

## La scheda Sign-ins

Ogni account conserva i propri accessi ai server MCP, quindi un server caricato da cinque account richiede cinque accessi. La scheda Sign-ins li raccoglie tutti in una sola schermata e li avvia al posto tuo. Quando apri la scheda, e quando premi `r`, ccam esegue `claude mcp list` con tutti gli account in parallelo nella cartella corrente, con un timeout di 60 secondi ciascuno, e tiene i server che il comando segnala come `Needs authentication`: i server propri dell'account, i server di progetto approvati della cartella, i server dei plugin e i connettori di claude.ai. I server che un account riceve solo da un gruppo con la strategia predefinita `mcp_strategy = "flag"` non compaiono, perché ccam li passa a Claude Code solo quando avvia una sessione, e né `claude mcp list` né `claude mcp login` li vedono. I server di gruppo copiati nel `.claude.json` dell'account, con `mcp_strategy = "sync"` o per Remote Control, compaiono ([condivisione dei server MCP](/features/mcp#how-it-works)).

Le righe compaiono man mano che ogni account risponde, sotto `Checking 3 accounts…`. Quando tutti gli account hanno risposto, ccam esegue `claude mcp login <server> --no-browser` con l'account di ogni riga, sei alla volta; le altre righe mostrano `queued` finché non si libera un posto.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 MCP servers each account still has to sign in to; open the links to sign in.

 ❯  personal  linear                                                          ✓ signed in
    personal  plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 3:41
    side      linear                ✗ the login ended without storing a token
    work      claude.ai Gmail       https://claude.ai/api/organizations/x/m…  open link
              sign in to claude.ai as me@work.example first
    work      plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 4:11

 enter open link · o open all · p paste redirect URL · x skip · r check again
```

Ogni link è un collegamento ipertestuale del terminale, che la maggior parte dei terminali apre con Ctrl+clic o Cmd+clic. `Enter` apre nel browser il link selezionato, mentre `o` chiede conferma e poi apre tutti i link in attesa; ccam non apre mai da solo una scheda del browser. Claude Code aspetta il browser per cinque minuti, e lo stato mostra il conto alla rovescia. Allo scadere, ccam riavvia l'accesso e la riga riceve un nuovo link, finché la dashboard resta aperta.

Dopo che hai approvato nel browser, la riga diventa `✓ signed in`. ccam lo capisce dal token che l'account ha salvato, non da come si è concluso il login. Un login revoca per prima cosa il token già presente per quel server, quindi ccam ne avvia uno solo per un server di cui l'account non ha un token, e lo ricontrolla subito prima di ogni avvio; se non riesce a leggere gli accessi dell'account, la riga fallisce. Un server per cui l'account ha già un token prima che ccam avvii un qualsiasi login per quel server, come quando l'indirizzo del server è cambiato da quando il token è stato salvato, non riceve un link: la sua riga dice `has a token already; sign in again with /mcp in Claude Code`.

Una riga fallita mostra `✗` e una riga di testo con il motivo. Anche tre timeout consecutivi, ciascuno arrivato meno di due minuti e mezzo dopo il proprio avvio, chiudono la riga in questo modo. `x` salta un accesso fino al controllo successivo, e `r` ricontrolla tutti gli account e riavvia le righe fallite e quelle saltate.

Un connettore di claude.ai è legato all'account Claude, quindi gli account che corrispondono allo stesso account Claude condividono una sola riga del connettore. Il suo link accede con l'account claude.ai attivo nel browser in quel momento, per questo la riga indica quale usare (`sign in to claude.ai as me@work.example first`), e `o` esclude i link dei connettori: aprili uno per uno con `Enter`. ccam non può vedere quando termina l'accesso a un connettore. Lo stato passa da `open link` a `opened` dopo che `Enter` l'ha aperto, il controllo successivo non elenca più un connettore a cui hai già effettuato l'accesso, e il connettore funziona dal successivo avvio di Claude Code.

Su una macchina a cui ti colleghi via SSH, il browser gira su un altro computer. Dopo l'approvazione, il browser va a un indirizzo `http://localhost:…/callback?code=…&state=…` che non si carica, e la scheda dice `On a remote machine, press p and paste the address from the browser after approving.` `p` prende quell'indirizzo e lo passa al login in attesa. Prima ccam verifica che l'indirizzo corrisponda al link attuale della riga selezionata, e rifiuta quello di un'altra riga o di un link scaduto con `this redirect URL belongs to another sign-in or an expired link`. Per un connettore non c'è alcun indirizzo da incollare.

Gli accessi continuano mentre guardi le altre schede. Si fermano quando la dashboard si chiude, anche quando cede il terminale per aggiungere un account o per il login. Un account che non è stato possibile controllare riceve una riga sotto l'elenco, per esempio `could not check: claude mcp list did not finish within 1m0s`. Quando non serve nessun accesso, la scheda mostra `Every account is signed in to every MCP server it loads.`

## La scheda Settings

La scheda Settings raccoglie le scelte che valgono per tutti gli account, non per uno solo. `↑`/`↓` passano da una all'altra delle sue sei righe e `Enter` cambia la riga sotto il cursore. Ogni modifica viene salvata subito in `config.toml`, e la riga di stato dice cosa è cambiato.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 How ccam chooses accounts and what it does at a usage limit.

 Priority
 ❯ [✔] Use priorities        lowest priority number first (p on Accounts)

 Choose accounts by
   (●) Most room now         the least 5-hour use, then weekly
   ( ) Weekly reset soonest  waste no weekly quota
   ( ) 5-hour reset soonest  waste no 5-hour quota
   ( ) Even weekly use       the most weekly quota left per day

 At a usage limit
   [ ] auto_switch           move a session to another account with room

 enter to change · ↑/↓ to move · ? for shortcuts
```

- `Use priorities` attiva o disattiva `use_priority`. Il numero di un account lo imposti con `p` nella scheda Accounts, e i numeri contano solo finché questa riga è attiva ([Priorità](/docs/account-selection#priority)). La riga di stato dice `priority is on: the lowest number with room goes first` oppure `priority is off: accounts are chosen by usage alone`.
- Le quattro righe sotto `Choose accounts by` sono le [strategie](/docs/account-selection#choosing-by-usage), e quella segnata è in uso. `Enter` su un'altra riga la sceglie e la salva come `auto_strategy`: `Most room now` è `headroom`, `Weekly reset soonest` è `expiring-weekly`, `5-hour reset soonest` è `expiring` e `Even weekly use` è `balance`. Poiché `headroom` è la strategia predefinita, scegliere `Most room now` rimuove `auto_strategy` dal file. La riga di stato dice, per esempio, `accounts are now chosen by weekly reset soonest (expiring-weekly)`. `Enter` sulla riga segnata non scrive nulla. Se il `config.toml` contiene un `auto_strategy` che ccam non conosce, nessuna riga è segnata, e scegliere una riga qualsiasi lo sostituisce.
- `auto_switch` attiva o disattiva l'impostazione con lo stesso nome (Linux e macOS). `Enter` la disattiva subito. Per attivarla chiede prima conferma, perché sposta le sessioni da un account all'altro, e decidere se ciò sia compatibile con i termini di Anthropic spetta a te ([dettagli](/features/auto-switch#anthropic-s-terms)). Vale per le sessioni avviate da quel momento. Windows ignora l'impostazione: la riga è attenuata e dice `ignored on Windows`, e `Enter` lo dice e non salva nulla.

## Cambiare i gruppi

Nella scheda Groups, `Enter` apre l'editor: gli elementi a sinistra, gli account a destra; `Tab` passa da una colonna all'altra e `Space` attiva o disattiva la voce. Un elemento che uno degli account riceve già da un altro gruppo appare in grigio con il motivo, e lo stesso vale per un account che riceverebbe un elemento due volte: ogni elemento può arrivare da un solo gruppo. `Enter` mostra il piano:

```console
 ──────────────────────────────────────────────────────────────────────────────
  Groups of side

  ● side  +history (group team)
    ⎿  link     projects, history.jsonl: profiles/side → groups/team

  Do you want to apply this plan?
  ❯ 1. Yes
    2. No
```

Se un file è diverso dalla copia del gruppo, ccam chiede prima cosa fare (tenere quella del gruppo, usare la tua o unirle). Poi la modifica parte in background con lo stesso codice di [`ccam group`](/features/share): prima ccam salva la configurazione, poi sposta in ordine i dati di ogni account e mette gli originali in `.ccam-backup/`; un account che smette di condividere i server MCP conserva quelli del gruppo nel suo `.claude.json`.

ccam rifiuta una modifica che sposterebbe i dati di un account in esecuzione e indica il nome dell'account, anche se l'account è partito mentre il piano era aperto. Rifiuta anche un piano ormai superato perché nel frattempo un altro processo ccam ha cambiato i gruppi, con il messaggio `the groups changed while this plan waited; nothing was moved, make the change again`. Mentre un altro processo ccam sta cambiando i gruppi, una nuova modifica, una rinomina o una rimozione rispondono `another ccam process is changing the groups right now`; dopo una modifica rimasta a metà, restano bloccate finché `F` nella scheda Health (o `ccam doctor --fix`) non l'ha completata.

## Aggiungere un account

`a` apre la stessa procedura guidata che `ccam add` usa in un terminale:

1. Il nome dell'account.
2. Come accede: con un abbonamento Claude subito (nel browser), con una [chiave API](/features/api) oppure con un abbonamento Claude più tardi.
3. Per una chiave API: da dove ccam legge la chiave a ogni avvio (`env:NAME` o `command:COMMAND`), l'endpoint, come inviare la chiave e il modello.
4. I gruppi in cui entrare, con `default` già spuntato (se non esiste ancora nessun gruppo, cosa condividerà il gruppo `default`).
5. Un comando scorciatoia, se ne vuoi uno.
6. Un riepilogo da confermare.

`Esc` torna al passo precedente; al primo passo chiude la procedura guidata.

## Rimuovere un account

`x` chiede conferma prima di fare qualsiasi cosa, con No già selezionato, e spiega cosa succede: l'account viene prima disconnesso, con il login revocato, poi la sua cartella finisce nel cestino di ccam, mentre i file condivisi dei gruppi restano (`It is logged out first (its login is revoked), then its folder goes to ccam's trash; the groups' shared files stay.`). Un account con chiave API non ha un login da revocare, e se un altro account ha lo stesso login l'account non viene disconnesso. Un account importato conserva la sua cartella dov'è: prima esce dai suoi gruppi tenendo una copia di quello che condividono, poi ccam lo dimentica (`It was imported, so its folder /home/me/.claude stays where it is: it leaves its groups first and keeps a copy of what they share, then ccam forgets it.`).

## Colori

I colori seguono i ruoli dell'interfaccia da terminale di Claude Code, così ccam non stona accanto a Claude Code; ogni gruppo riceve un colore ricavato dal suo nome. ccam chiede al terminale il colore di sfondo e sceglie di conseguenza un tema chiaro o scuro. Per sceglierlo tu, imposta il tema in cima a `config.toml`, sopra il primo `[[group]]`, `[[profile]]` o `[[folder]]`:

```toml
theme = 'dark'   # auto (default), dark, light, dark-daltonized, light-daltonized, dark-ansi, light-ansi
```

I temi `-daltonized` sono pensati per il daltonismo rosso-verde, mentre i temi `-ansi` usano i 16 colori del terminale. `NO_COLOR` disattiva i colori.

## Copiare ciò che ~/.claude ha guadagnato

Alcuni strumenti installano le loro skill, i plugin, gli hook o i server MCP in `~/.claude` e in `~/.claude.json`: lì `claude` da solo li legge, mentre gli account di ccam no. A ogni apertura della dashboard, ccam confronta in background quei file con quello che aveva visto l'ultima volta. Quando qualcosa di nuovo potrebbe arrivare agli account, te lo chiede una volta sola, appena nessun altro dialogo è aperto:

```console
 ──────────────────────────────────────────────────────────────────────────────
  ~/.claude changed

  Since ccam last looked, ~/.claude gained:
    skills/        new: find-skills, review
    settings.json  adds hooks.SessionStart
    MCP servers    new: linear
  Copy them into every account (personal, work, side)?

  ❯ 1. Copy into every account
    2. No, skip these changes
```

- `1` li copia. Ogni elemento va al gruppo che lo condivide, così tutti i suoi membri lo ricevono una volta sola, e alla cartella di ogni account che non lo riceve da nessun gruppo. La riga di stato dice quali account lo hanno ricevuto.
- `2` annota che cosa contiene `~/.claude` adesso e non copia nulla: `skipped; ccam asks again when ~/.claude changes`.
- `Esc` chiude il dialogo e non annota nulla, quindi la dashboard successiva lo chiede di nuovo.

La prima volta ccam non ha ancora una registrazione, quindi il dialogo si intitola `Copy from ~/.claude` ed elenca ciò che `~/.claude` ha e gli account no. Se non cambierebbe nulla, la dashboard non chiede niente.

Cosa copia: `settings.json`, `keybindings.json`, `CLAUDE.md`, le cartelle `agents`, `commands`, `skills`, `plugins`, `output-styles` e `rules`, e i server MCP utente di `~/.claude.json`: gli elementi che un [gruppo](/features/share) può condividere, senza la cronologia delle conversazioni. Non elimina ciò che è stato rimosso da `~/.claude`, e lascia fuori `hooks/`, `skills/synced/` e i token di accesso.

- Un file modificato da un account resta com'è. ccam sostituisce un file solo finché la copia dell'account è ancora quella che ccam aveva visto in `~/.claude`; altrimenti la riga di stato termina con `1 file differs in the accounts and stays as it is`. `settings.json` e `keybindings.json` vengono invece uniti: si aggiungono le chiavi nuove e prevalgono i valori dell'account. I percorsi nei registri dei plugin vengono puntati alla cartella del gruppo o dell'account.
- Un marketplace di plugin (`plugins/marketplaces/<name>`) è un unico checkout, quindi ccam lo aggiorna per intero o per niente: solo finché l'account ha ancora tutto com'era quando ccam l'ha visto in `~/.claude`. Se l'account ha modificato anche un solo file, l'intero marketplace resta com'è nell'account; se all'account manca un marketplace che ccam aveva visto prima, non ne viene copiato nulla. Un marketplace nuovo in `~/.claude` arriva a ogni account.
- Un file sostituito o unito viene prima copiato in `.ccam-backup/<time>/` nella cartella di quel gruppo o account.
- Il `.claude.json` di un account in esecuzione non viene scritto finché anche Claude Code potrebbe scriverlo: i suoi server MCP aspettano, la riga di stato dice `MCP servers wait until no session runs in side` e la dashboard successiva alla fine della sessione lo chiede di nuovo.
- `~/.claude` e `~/.claude.json` vengono solo letti. ccam tiene la sua registrazione in `~/.local/state/ccam/claude-home.json`.

## Sicurezza e casi limite

- La dashboard usa le stesse funzioni dei comandi, quindi valgono tutte le stesse regole: un piano prima di spostare dati, nessuna modifica agli account in esecuzione, i backup e i token di login che non escono mai da un account.
- La dashboard non ha un dry run: `ccam --dry-run` senza nome stampa come partirebbe l'account di questa cartella, e `o` su un account propone un dry run di quel singolo avvio.
- Prima che Claude Code parta o che si apra il login, il terminale torna allo stato normale.
- Se lo schermo è troppo piccolo per una finestra di dialogo, spariscono prima le righe della scheda; le righe troppo lunghe vengono troncate con `…` invece di andare a capo. Su uno schermo basso spariscono poi le righe vuote e la descrizione della scheda, così la riga con i tasti resta visibile. Sotto le 40 colonne o le 8 righe, la dashboard mostra solo `Too small: ccam needs 40x8 (now 36x7)`.
- Se premi `Ctrl+C` mentre è in corso una modifica, una rimozione, un aggiornamento o una riparazione, ccam aspetta che finisca: la riga di stato dice `ccam quits when it is done.`
- Dopo che `U` ha aggiornato ccam, la proposta di aggiornamento non ricompare quando la dashboard torna da un'aggiunta di account o da un login.

## Pagine correlate

- [Condivisione tra account](/features/share)
- [Cambiare account](/features/launch)
- [Aggiungere account](/features/accounts)
- [L'utilizzo di ogni account](/features/usage)
