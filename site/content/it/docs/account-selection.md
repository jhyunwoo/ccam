---
title: "Come ccam sceglie un account"
description: "Se non indichi un account, ccam ne sceglie uno per cartella, a turno o per utilizzo. Le regole di ccam next, --fallback, ccam pick, ccam agent e auto_switch."
updated: 2026-12-27
order: 4
translation: machine
sourceHash: "c9b799d5ac8f"
---

Quando indichi un account, come in `ccam work` o con una scorciatoia come `ccwork`, ccam avvia quell'account. In tutti gli altri avvii è ccam a sceglierne uno per te, con una di tre regole: la cartella in cui ti trovi, la rotazione a turno oppure quanta parte dei propri limiti ha già usato ogni account. Questa pagina spiega le tre regole, quale comando usa quale regola, le priorità che puoi dare agli account e quali account non vengono mai scelti.

## Quali comandi scelgono per te

| Comando | Come sceglie | Altre organizzazioni |
| --- | --- | --- |
| `ccam -p "…"`, `ccam run`, `ccam --dry-run` | L'account della cartella, altrimenti l'account predefinito ([sotto](#starting-without-an-account-name)) | Nessuna scelta: l'account è già deciso |
| `ccam next` | L'account dopo quello che hai usato per ultimo ([a turno](#taking-turns)) | Sì; con `--continue`, solo con `cross_org = true` |
| `ccam next --auto`, il tasto `n` della dashboard | L'account con più margine ([in base all'utilizzo](#choosing-by-usage)) | Solo con `--cross-org` o `cross_org = true` |
| `ccam --fallback` | L'account che indichi, o quello della cartella; al suo limite, il successivo in base all'utilizzo ([dettagli](/features/next#run-again-at-the-limit)) | Solo con `cross_org = true` |
| `ccam pick` | In base all'utilizzo, e i worker avviati insieme ricevono account diversi ([dettagli](#spreading-parallel-work)) | Solo con `--cross-org` o `cross_org = true` |
| `ccam agent` | In base all'utilizzo, mai l'account che lo chiama, tranne con `--pane` ([In herdr](/features/agent#in-herdr)) | Solo con `--cross-org` o `cross_org = true` |
| [`auto_switch`](/features/auto-switch) | In base all'utilizzo, con altre condizioni ([dettagli](#when-auto-switch-chooses)) | Mai |
| `/ccam:switch` con `relay = true` | L'account che indichi, altrimenti in base all'utilizzo | Prima te lo chiede |

**Posti nei piani Team ed Enterprise.** Le scelte automatiche (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, il tasto `n` della dashboard e, una volta attivato, [`auto_switch`](/features/auto-switch)) passano anche da un posto all'altro della stessa organizzazione Claude Team o Enterprise, e questo può violare i termini di Anthropic. Leggi le [domande frequenti](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) e verifica con la tua organizzazione e con Anthropic prima di farci affidamento.

## Avviare senza nome di account

Un avvio senza nome di account usa:

1. l'account impostato con [`ccam folder`](/features/folder) per la cartella in cui ti trovi, o per la cartella superiore più vicina;
2. altrimenti l'account predefinito, quello impostato da `ccam use`;
3. se non c'è un account predefinito, l'account con il numero più basso in `ccam list`.

Questi avvii non indicano alcun account: `ccam -p "…"` e qualsiasi altro avvio il cui primo argomento sia un'opzione per Claude Code, `ccam run` e `ccam --dry-run` da soli, e il primo tentativo di `ccam --fallback -p "…"`. La dashboard (`ccam` da solo) si apre con il cursore su quell'account.

`ccam next` non guarda le cartelle. `ccam pick` usa l'account della cartella solo per sapere in quale organizzazione restare.

## A turno

`ccam next` senza opzioni passa da un account all'altro a turno, in ordine di numero. Ogni avvio tramite ccam scrive l'ora in `~/.local/state/ccam/last-used/<name>`, così ccam sa quale account hai usato per ultimo. Da lì scorre in avanti i numeri, ricomincia dal primo dopo l'ultimo e prende il primo account connesso:

<!-- motion:next-rotate -->

`work` è stato avviato più di recente, quindi il giro parte da quello successivo. `side` non ha un login e viene saltato, e la scelta cade su `lab`. Se anche `lab` fosse stato disconnesso, il giro sarebbe ricominciato da `personal` (`% len` nel diagramma).

- La rotazione non restituisce mai l'account da cui sei partito. Se non c'è un altro account connesso, si ferma con `no logged-in account other than <name>`.
- Non guarda l'utilizzo, quindi può finire su un account che ha raggiunto il suo limite. `--auto` lo evita.
- Con `--continue`, il giro parte dall'account che ha la conversazione e salta gli account di un'altra organizzazione, a meno che non sia impostato `cross_org = true` ([sotto](#staying-in-one-organization)).
- Un dry run (`ccam --dry-run next`) non registra alcun avvio, quindi non fa avanzare il turno.
- Con le [priorità](#priority) attive, il giro segue prima la priorità e, tra account con la stessa priorità, il numero.

## Scegliere in base all'utilizzo

`ccam next --auto`, il tasto `n` della dashboard, `--fallback`, `ccam pick`, `ccam agent`, `auto_switch` e il relay scelgono l'account con più margine, cioè quello a cui resta la parte più grande dei suoi limiti. ccam consulta l'utilizzo di tutti i candidati contemporaneamente, come fa [`ccam usage`](/features/usage), e valuta ogni account in base alla finestra di 5 ore e a quella settimanale. Quando indichi un modello (`--model` per Claude Code, `ccam pick` o `ccam agent`), conta anche la finestra settimanale propria di quel modello (`opus`, `sonnet`, `haiku` o `fable` nel nome). Il relay e `auto_switch` contano il modello su cui gira la conversazione; se digiti tu un `ccam next --continue --auto`, aggiungi il modello dopo `--` (`-- --model opus`) perché venga contato.

ccam divide gli account in tre livelli:

<!-- motion:next-auto -->

1. **Con margine**: ogni finestra è sotto `auto_max_usage` (predefinito 100). La strategia sceglie tra questi account.
2. **Oltre la soglia**: sotto il 100%, ma pari o superiore a `auto_max_usage`. Entrano in gioco solo quando nessun account ha margine, e allora sceglie la strategia `headroom`. Quando il lavoro viene distribuito sugli account, un account scelto poco prima finisce in fondo, anche se così se ne prende uno oltre `auto_max_usage` ([sotto](#spreading-parallel-work)).
3. **Pieni**: una finestra al 100%, oppure un utilizzo su 5 ore che ccam non conosce. Non vengono mai scelti, con un'eccezione: `--fallback`, e `ccam agent` quando prosegue dopo un limite, provano per ultimi gli account con utilizzo sconosciuto.

La strategia si sceglie nella scheda Settings della [dashboard](/features/dashboard), che la salva come `auto_strategy` in `config.toml`; `--strategy` la sostituisce per un solo comando:

| Strategia | Cosa sceglie | Ideale per |
| --- | --- | --- |
| `headroom` (predefinita) | Tra gli account entro 3 punti dall'utilizzo su 5 ore più basso, quello che ha usato meno della sua settimana. Un account al 12% batte uno al 10% se ha usato meno della settimana, uno al 14% no | Avere più margine subito |
| `expiring` | L'account la cui finestra di 5 ore si azzera prima | Sfruttare la quota di 5 ore prima che si azzeri inutilizzata |
| `expiring-weekly` | L'account la cui finestra settimanale si azzera prima. Un account di cui non si conosce l'azzeramento settimanale va per ultimo, e l'utilizzo su 5 ore decide a parità | Sfruttare la quota settimanale prima che si azzeri inutilizzata |
| `balance` | L'account con più quota settimanale residua per ogni giorno che manca all'azzeramento della sua settimana, contando a suo carico ogni sessione ccam in esecuzione | Spendere le quote settimanali in modo uniforme su più sessioni |

I numeri seguono le regole di `ccam usage`: ccam riusa quelli che hanno meno di 60 secondi, e valuta in base ai numeri salvati un account che non risponde o il cui token di accesso è scaduto. Una finestra salvata il cui orario di azzeramento è già passato conta come 0%. Con la fonte predefinita `live`, la consultazione di ogni account ha 3 secondi di tempo e la scelta non rinnova mai un login; con `usage_source = "claude"` è Claude Code a consultare i numeri (fino a 20 secondi, o 50 quando il token sta per scadere), e rinnova il token mentre si avvia.

Una finestra in cui Claude Code ha rifiutato una richiesta conta come 100% fino al suo azzeramento, qualunque cosa dicano i numeri: il [plugin di ccam](/docs/install#claude-code-plugin) registra il limite ([la registrazione del limite](/features/usage#the-limit-record)). Così un account che ha appena raggiunto il suo limite non viene scelto di nuovo prima dell'azzeramento, anche quando i numeri salvati sono vecchi. Il blocco finisce prima solo se una consultazione dell'utilizzo fatta 5 minuti o più dopo il limite mostra margine in quella finestra, come dopo un azzeramento del limite (`/limit-reset` in Claude Code).

A differenza della rotazione, `--auto` può scegliere l'account che hai usato per ultimo, se è ancora quello con più margine.

## Priorità

Puoi dire a ccam quali account usare per primi. Dai a un account una priorità, un numero intero da 1 in su: il numero più basso viene usato per primo. Le priorità contano solo finché `use_priority = true`, quindi puoi disattivarle senza perderle. Nella [dashboard](/features/dashboard), `p` nella scheda Accounts imposta la priorità dell'account selezionato e `Use priorities` nella scheda Settings attiva e disattiva le priorità; oppure modifica `config.toml`:

```toml
use_priority = true

[[profile]]
name = "personal"
slot = 1
priority = 1   # used first

[[profile]]
name = "work"
slot = 2
priority = 2
```

- **Scelta in base all'utilizzo**: tra gli account con margine (sotto il 100%, con l'utilizzo su 5 ore noto) vengono considerati solo quelli con il numero di priorità più basso. Un account viene usato finché non è pieno, anche oltre `auto_max_usage`; `auto_max_usage` e la strategia scelgono poi tra gli account con la stessa priorità, come sopra. Quando tutti gli account del numero più basso sono pieni, si passa al numero successivo.
- **A turno**: `ccam next` semplice percorre gli account in ordine di priorità, poi per numero.
- Gli account senza priorità vengono dopo tutti quelli che ce l'hanno.
- Quando la priorità ha deciso la scelta, il motivo lo dice: `priority 1; 60% of its 5 hours used, the least`.
- `--fallback` prova per ultimi, nello stesso ordine, gli account con utilizzo sconosciuto.
- La distribuzione del lavoro in parallelo vale ancora: un account scelto negli ultimi 2 minuti va per ultimo, qualunque sia la sua priorità.

## Account che non vengono mai scelti

`ccam next`, `--auto`, `--fallback`, `ccam pick`, `ccam agent` e `auto_switch` escludono:

- gli account senza un login funzionante: quelli che non hanno mai fatto il login, quelli disconnessi e quelli con un login scaduto del tutto (si risolve con `ccam login <name>`);
- gli account che hai escluso con `ccam config set <name>.auto false`, o con `t` nella scheda Accounts della dashboard. `ccam <name>` li avvia comunque, e `auto_switch` continua a spostare altrove le loro sessioni quando arrivano a un limite;
- gli account che usano una chiave API, compresi i login della Console, perché non hanno limiti di piano ([Account con chiave API](/features/api));
- nelle scelte in base all'utilizzo, gli account al 100% e quelli il cui utilizzo su 5 ore è sconosciuto (ma vedi il livello Pieni qui sopra);
- gli account che usano un token di `claude setup-token`, a meno che tu non consenta altre organizzazioni, perché ccam non può sapere di chi sia l'abbonamento a cui appartiene il token ([Account con setup-token](/features/api#setup-token-accounts));
- per `ccam agent`, l'account che lo chiama, tranne con `--pane` ([In herdr](/features/agent#in-herdr)).

Il tasto `n` della dashboard e l'ultima riga di `ccam usage` guardano solo i numeri dell'utilizzo e non controllano il login, quindi possono indicare un account il cui login è scaduto. `ccam next --auto` lo salta.

## Restare in una sola organizzazione

Le scelte in base all'utilizzo, e `ccam next --continue`, restano tra account dello stesso tipo di quello che lasci: posti della stessa organizzazione Claude Team o Enterprise, oppure piani personali (Pro e Max). Così il lavoro di un account aziendale non prosegue su uno privato, né viceversa. L'account che lasci è quello della conversazione con `--continue`, quello usato per ultimo con `ccam next --auto`, quello della cartella con `ccam pick`, quello che fa la chiamata con `ccam agent` e quello sotto il cursore nella dashboard.

- ccam conosce l'organizzazione di ogni account dal suo `.claude.json`, oppure da ciò che ha registrato `ccam login` quando quel file non la riporta. Un account di cui ccam non riesce a stabilire l'organizzazione può essere abbinato a qualsiasi account.
- Due cartelle con il login nello stesso account Claude ne condividono i limiti, quindi una non subentra mai all'altra, nemmeno con `cross_org`.
- Con `--cross-org`, oppure con `cross_org = true` in `config.toml`, ccam sceglie anche in altre organizzazioni. `--fallback` e il tasto `n` della dashboard seguono solo `cross_org = true`.
- `auto_switch` non esce mai dall'organizzazione, qualunque sia il valore di `cross_org`.
- Dopo `/ccam:switch`, uno spostamento verso un'altra organizzazione aspetta sempre il tuo sì ([dettagli](/features/next#inside-claude-code)).

Quando questa regola non lascia alcun account per una scelta in base all'utilizzo, ccam lo dice: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.

## Distribuire il lavoro in parallelo

L'utilizzo di un nuovo job impiega un po' a comparire nei numeri, quindi dei worker avviati insieme vedrebbero tutti lo stesso account come quello con più margine. `ccam pick` e `ccam agent` registrano ogni scelta in `~/.local/state/ccam/picks/<name>` e mettono gli account scelti negli ultimi 2 minuti dopo gli altri. Così i worker avviati insieme ricevono account diversi, finché abbastanza account hanno margine. Quando tutti gli account con margine sono stati scelti di recente, i worker successivi vengono distribuiti in base al margine che resta a ogni account, contando le scelte recenti ([Come funziona](/features/pick#how-it-works)). `auto_switch` registra i suoi spostamenti allo stesso modo.

Le scelte avvengono una alla volta sotto un lock (`~/.local/state/ccam/picks.lock`), così due script che partono insieme vedono ciascuno la scelta dell'altro. Una scelta non riserva l'account: a un job che deve sopravvivere a un limite dai `--fallback`. Anche la strategia `balance` distribuisce le sessioni, perché ogni sessione in esecuzione pesa sul suo account.

## Quando sceglie auto_switch

[`auto_switch`](/features/auto-switch) sceglie in base all'utilizzo come `--auto` (`auto_max_usage`, `auto_strategy` e il modello della conversazione), tra gli account dello stesso tipo di quello che lascia. L'account deve inoltre:

- avere un login che Claude Code possa rinnovare;
- non avere il login nello stesso account Claude;
- non usare una chiave API;
- avere un piano che ccam conosca;
- non avere i crediti di utilizzo attivi, per quanto risulta dalla consultazione dell'utilizzo fatta da ccam;
- aver dato fiducia a questa cartella in Claude Code;
- se la conversazione gira come agente, condividere gli agenti dell'account che lascia: le cartelle `agents` e `plugins` e il `settings.json` devono essere, ciascuno, esattamente gli stessi (tramite un gruppo), oppure mancare in entrambi.

Un account su cui un'altra sessione si è spostata negli ultimi 2 minuti viene dopo gli altri. La scelta va fatta entro circa 6 secondi; se le consultazioni dell'utilizzo durano di più, la sessione resta dov'è. Con `usage_source = "claude"`, `auto_switch` decide solo in base ai numeri salvati e, dato che in quel caso ccam non può sapere se i crediti di utilizzo sono attivi, li considera disattivati.

## Quando nessun account ha margine

Quando una scelta in base all'utilizzo non trova nulla, ccam esce con codice 75 (`EX_TEMPFAIL`), così uno script può distinguere un "riprova più tardi" da un errore; la rotazione invece si ferma con `no logged-in account other than <name>` e codice 1. ccam dice `no logged-in account to pick` quando nessun account è connesso, e `` no account with known usage and headroom (see `ccam usage`) `` quando ogni account è pieno o ha un utilizzo sconosciuto.

Con `--wait`, invece, `ccam next --auto`, `ccam pick` e `ccam agent` aspettano. ccam attende che si azzeri la finestra del primo account pieno (30 secondi dopo l'orario di azzeramento, quando la consultazione dell'utilizzo mostra la nuova finestra), stampa `ccam: no account has room; waiting until 15:10` e sceglie di nuovo. Se nessun account dice quando si azzera, ricontrolla dopo 10 minuti. `--wait` da solo aspetta fino a 5 ore, mentre `--wait=2h` fissa il limite; il valore va dopo `=`. Se nulla si libera in tempo, ccam esce con 75. `--fallback` aspetta allo stesso modo, con `--wait` prima del nome dell'account ([dettagli](/features/next#run-again-at-the-limit)).

`auto_switch` non aspetta mai: quando nessun altro account ha margine, Claude Code gestisce il limite come al solito ([cosa vedi](/features/auto-switch#when-nothing-moves)).

## Impostazioni

Le impostazioni valide per tutti gli account vanno in cima a `config.toml`, sopra il primo `[[group]]`, `[[profile]]` o `[[folder]]`. Un'impostazione scritta sotto uno di questi appartiene a quella tabella: ccam la segnala a ogni avvio, e i comandi che salvano la configurazione si rifiutano di farlo finché non la sposti. `ccam config set <setting> <value>` cambia un'impostazione senza aprire il file.

```toml
# ~/.config/ccam/config.toml
auto_max_usage = 80        # keep 20% of each account for interactive work
auto_max_weekly = 97       # a line of its own for the weekly windows
auto_strategy = "expiring" # or "headroom" (the default), "expiring-weekly" or "balance"
cross_org = false          # true: --auto, pick and agent may choose in other organizations
use_priority = true        # each account's priority = N counts (lower first)
```

| Impostazione | Per un solo comando | Predefinito |
| --- | --- | --- |
| `auto_max_usage` | `--max-usage <1-100>` | 100 |
| `auto_max_weekly` | nessuna | nessuno: `auto_max_usage` vale per tutte le finestre |
| `max_usage` di un account | `--max-usage <1-100>` | nessuno: vale `auto_max_usage` |
| `auto` di un account | nessuna | `true` |
| `auto_strategy` | `--strategy headroom\|expiring\|expiring-weekly\|balance`, oppure la scheda Settings della dashboard | `headroom` |
| `cross_org` | `--cross-org` | `false` |
| `use_priority` | nessuna | `false` |

## Pagine correlate

- [Continuare al limite](/features/next)
- [Cambio automatico di account](/features/auto-switch)
- [L'utilizzo di ogni account](/features/usage)
- [Scegliere un account per gli script](/features/pick)
- [Subagenti su altri account](/features/agent)
