---
title: "Skill e plugin"
metaTitle: "Skill e plugin ccam per Claude Code"
description: "Installa i plugin di ccam per Claude Code e scopri cosa fa ogni skill e comando, quando usarlo e cosa dire a Claude per avviarlo."
updated: 2026-12-22
order: 7
translation: machine
sourceHash: "834faec1b4ae"
---

`ccam` è un comando che scrivi in un terminale. I suoi plugin lo portano dentro Claude Code, così puoi chiedere a parole tue: "quale account ha margine?", "usa i miei altri account per questo", "perché qui manca questa skill?" Claude esegue poi il comando `ccam` giusto al posto tuo.

I plugin sono tre. A quasi tutti basta il primo.

| Plugin | A cosa serve | Cosa aggiunge |
| --- | --- | --- |
| `ccam` | Lavorare con i tuoi account da dentro Claude Code | la skill `ccam`, `/ccam:usage`, `/ccam:switch`, `/ccam:ext`, `/ccam:agent-driven-development` e una notifica quando si raggiunge un limite di utilizzo |
| `ccam-agents` | Tenere d'occhio gli agenti che lavorano per la tua sessione | un pannello accanto alla conversazione, `/ccam-agents` |
| `ccam-herdr` | Usare ccam in herdr o nell'app Herdr | i nomi degli account nella barra laterale di herdr e sui terminali dell'app Herdr, conversazioni che riprendono dopo un riavvio |

Una skill è un insieme di istruzioni che Claude legge quando la tua richiesta le corrisponde, così non devi ricordarne il nome. Quello che inizia con `/` lo scrivi tu. Claude può anche avviare da solo `/ccam:usage`, `/ccam:ext` e `/ccam:agent-driven-development` quando la tua richiesta lo giustifica. `/ccam:switch` viene eseguito solo quando lo scrivi tu.

## Quale mi serve?

| Vuoi | Usa |
| --- | --- |
| vedere quale account ha margine | [`/ccam:usage`](#ccam-usage-see-every-account-s-usage), oppure chiedilo a Claude |
| proseguire questa conversazione con un altro account | [`/ccam:switch`](#ccam-switch-continue-on-another-account) |
| far svolgere agli altri tuoi account parti di un'attività grande | [la skill `ccam`](#the-ccam-skill-ask-in-plain-words): "usa i miei altri account per questo" |
| eseguire un piano scritto, con una revisione dopo ogni attività | [`/ccam:agent-driven-development`](#ccam-agent-driven-development-carry-out-a-plan) |
| capire perché in un account manca una skill o un server MCP | [`/ccam:ext`](#ccam-ext-find-out-what-is-missing) |
| vedere quali agenti sono in esecuzione e con quale account | [`ccam-agents`](#the-ccam-agents-plugin-watch-the-agents) |
| distinguere i tuoi account in herdr o nell'app Herdr | [`ccam-herdr`](#the-ccam-herdr-plugin-names-and-restores) |

## Installare i plugin

Prima ti serve ccam stesso ([Installare ccam](/docs/install)), e `ccam` deve trovarsi nel `PATH` che vede Claude Code. I comandi qui sotto richiedono Claude Code 2.1.292 o successivo; `claude update` installa la versione più recente.

### 1. Installare

Avvia Claude Code con ccam, per esempio `ccam work`, e scrivi questo al suo prompt:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Aggiungi gli altri due solo se ti servono:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

```text
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Puoi installare anche da una shell. ccam passa a Claude Code tutto ciò che segue il nome dell'account:

```sh
ccam work plugin install ccam --marketplace jhyunwoo/ccam
```

Una sessione già aperta potrebbe non caricare il plugin finché non la riavvii.

### 2. Controllare quali account lo hanno

Gli account che condividono le estensioni e `settings.json` tramite un gruppo, come fa il gruppo `default`, caricano tutti un plugin installato una sola volta. `ccam ext` mostra chi lo ha:

```console
$ ccam ext
Plugins
             personal  work     side
  ccam@ccam  default   default  -
```

`default` significa che l'account riceve il plugin da quel gruppo, e `account` che lo ha nella propria cartella. `-` significa che non ha il plugin: avvia quell'account (`ccam side`) e installalo anche lì. `(off)` significa che è installato ma disattivato; riattivalo con `/plugin` in una sessione di quell'account.

### 3. Aggiornare o rimuovere

Per ottenere una nuova versione, scrivi `/plugin`, apri il plugin nella scheda **Installed** e scegli **Update now**, oppure esegui questo in una shell:

```sh
ccam work plugin update ccam@ccam
```

I plugin arrivano dallo stesso repository di ccam, e una nuova skill può usare una nuova opzione di ccam, quindi esegui anche `ccam update`.

Per rimuovere un plugin, scrivi questo in una sessione. Per disattivarlo per un po', usa la scheda **Installed**.

```text
/plugin uninstall ccam@ccam
```

Dopo un aggiornamento riavvia la sessione. Gli account che condividono il plugin tramite un gruppo condividono anche queste modifiche: quello che aggiorni, disattivi o rimuovi in uno cambia per tutti.

## La skill ccam: chiedi a parole tue

È la skill che userai di più, e non la richiami tu. Claude la legge quando parli dei tuoi account, di un limite di utilizzo o di lavoro in parallelo. Insegna a Claude quale comando `ccam` risponde alla tua domanda e quali deve lasciare a te.

**Quando serve**

- stai per iniziare qualcosa di grosso e vuoi sapere quale account ha margine;
- un'attività è così grande da esaurire il limite di 5 ore di questo account;
- hai più lavori indipendenti, per esempio test da correggere in tre pacchetti;
- vuoi un secondo parere su una modifica da un agente che non ha visto la tua conversazione;
- una skill o un server MCP funziona in un account ma non in un altro.

**Cosa dire**

```text
Which of my accounts has the most room right now?
```

```text
Use my other accounts for this: review internal/api, internal/db and internal/web
separately, then give me one list of problems.
```

```text
Have an agent on another account review my uncommitted changes. It should only read.
```

Per la seconda e la terza richiesta, Claude avvia gli agenti con [`ccam agent`](/features/agent). Ognuno gira come un altro dei tuoi account, nella stessa cartella e con la stessa modalità dei permessi della tua sessione, e il suo utilizzo conta per quell'account. Claude aspetta le loro risposte e le mette insieme.

**Prima di affidare il lavoro**

- **Permettere agli agenti di fare modifiche.** Un agente non può chiederti un permesso. Nella modalità dei permessi predefinita può leggere, ma non può modificare file né eseguire test. Se deve farlo, passa prima la tua sessione a `acceptEdits` o `auto` premendo Shift+Tab. In `acceptEdits`, un agente esegue solo i comandi consentiti dalle tue regole `permissions.allow`.
- **Sapere quali account possono aiutare.** ccam usa solo account dello stesso tipo: da un posto Team o Enterprise, gli altri posti della stessa organizzazione; da un piano personale, i tuoi altri piani personali. Gli account con chiave API non vengono usati.
- **Controllare i termini.** Far girare lavoro su un altro posto può violare i termini di Anthropic. Leggi prima le [domande frequenti](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts).

Per fare in modo che Claude lo faccia senza che tu lo chieda ogni volta, scrivilo nel tuo `CLAUDE.md`:

```markdown
For big tasks, hand independent parts to my other accounts with `ccam agent`.
```

**Da sapere**

- Un agente non vede la tua conversazione. Claude gli scrive un'attività che si regge da sola, quindi più chiaramente dici cosa vuoi, migliore sarà il risultato.
- Gli agenti che modificano lo stesso file nello stesso momento si sovrascrivono a vicenda. Chiedi parti che non si sovrappongano.
- In herdr e nell'app Herdr, ogni agente si apre in un pannello o in un terminale suo. Lì puoi rispondere alle sue richieste di permesso, e può anche girare con l'account che stai usando.
- Affidare il lavoro costa un po' di tempo e di utilizzo. Per un'attività piccola, lascia che Claude la svolga direttamente.
- La skill fa suggerire a Claude i comandi che fanno il login o spostano file, come `ccam add`, `ccam login` o `ccam migrate`, invece di eseguirli. Dice anche a Claude di non attivare mai per te il [cambio automatico di account](/features/auto-switch).

## /ccam:usage: l'utilizzo di ogni account

Claude consulta l'utilizzo su 5 ore e settimanale di tutti i tuoi account e ti dice in una o due frasi quale ha più margine, quali sono vicini a un limite e quando quel limite si azzera.

**Quando serve**: vuoi controllare in fretta senza uscire dalla conversazione, prima di un'attività lunga, prima di affidare lavoro ad altri account, o quando le risposte iniziano a nominare un limite.

```text
/ccam:usage
```

**Da sapere**

- Per la tabella completa, scrivi `! ccam usage` al prompt di Claude Code oppure esegui `ccam usage` in una shell. Funziona anche al limite, quando Claude non riesce più a scrivere un riepilogo.
- Per tenere sempre sotto gli occhi i numeri, mettili nella [riga di stato](/features/usage#usage-in-the-status-line).

## /ccam:switch: continuare con un altro account

Passa questa conversazione a un altro account. Riprendi da dove ti eri fermato, con tutta la conversazione.

**Quando serve**

- questo account ha raggiunto il limite, o sta per raggiungerlo, e non vuoi aspettare l'azzeramento;
- hai iniziato una conversazione con l'account sbagliato e vuoi proseguirla con quello giusto. L'originale resta nel primo account, a meno che i due account non condividano la cronologia.

```text
/ccam:switch
/ccam:switch side
```

Poi scrivi `/exit` ed esegui questo nella stessa cartella:

```sh
ccam next --continue
```

Se non indichi alcun account, ccam prende il successivo in ordine, anche se è quasi pieno. Per passare a quello con più margine, esegui invece questo:

```sh
ccam next --auto --continue
```

**Da sapere**

- Funziona anche al limite, perché chiude il turno prima che venga inviato qualcosa a Claude.
- Solo tu puoi eseguirlo. Con questo comando Claude non può cambiare account da solo.
- ccam chiede prima conferma quando l'account che indichi è fuori dall'organizzazione di questa conversazione, per esempio un piano personale quando lavori su un posto Team.
- Con `relay = true` nel `config.toml`, ccam esegue per te `/exit` e il secondo comando su Linux e macOS ([Relay](/features/next#relay)).
- Per una conversazione molto lunga, `ccam next --continue --brief` ne avvia una nuova a partire da un riepilogo, e all'altro account costa molto meno.

Il plugin ti avvisa anche quando una sessione si ferma a un limite, con una notifica sul desktop nei terminali che la supportano. Vedi [Continuare al limite](/features/next#inside-claude-code).

## /ccam:ext: scoprire cosa manca

Claude controlla quali skill, comandi, plugin, server MCP e hook carica ogni account e da dove viene ciascuno. Poi ti dice cosa non funziona e quale comando lo ripara.

**Quando serve**

- una skill, un comando o un server MCP funziona in un account ma non in un altro;
- hai appena installato qualcosa e vuoi sapere quali account lo hanno ricevuto;
- un server MCP ti chiede di accedere di nuovo in un account.

```text
/ccam:ext
```

**Da sapere**

- Si limita a guardare. Per l'elenco completo, esegui `ccam ext` in una shell. Per riparare i link rotti, esegui `ccam doctor --fix`; per condividere un server che un account ha aggiunto per conto suo, esegui `ccam mcp import <account> <server>`.
- [Estensioni per account](/features/ext) spiega ogni colonna e ogni problema che può segnalare.

## /ccam:agent-driven-development: eseguire un piano

Esegue un piano di implementazione scritto, attività per attività, usando i tuoi altri account. Per ogni attività, un agente scrive il codice, lo testa e ne fa il commit, e un altro agente lo rivede. I problemi importanti vengono corretti e rivisti di nuovo prima che parta l'attività successiva, in al massimo cinque giri. Quelli piccoli, e quelli ancora aperti dopo, vengono annotati per la fine, quando un ulteriore agente rivede l'intero branch.

**Quando serve**

- hai un piano con più attività che non dipendono strettamente l'una dall'altra;
- il lavoro è troppo lungo per il limite di un solo account;
- vuoi che ogni passaggio sia rivisto da un agente che non l'ha scritto.

**Quando scegliere altro**: non c'è ancora un piano (chiedi prima a Claude di scriverne uno), la modifica è piccola, oppure le attività sono così intrecciate da dover essere svolte tutte insieme. Una revisione dopo ogni attività costa più utilizzo che fare tutto in una sola conversazione.

**Come si usa**

1. Tieni un piano in un file, in un repository git con almeno un commit. Ogni attività ha bisogno di un titolo come `## Task 1: Add the parser`, con la parola inglese `Task`. Puoi chiederlo a Claude: `Write an implementation plan to docs/plan.md, with a heading "## Task N: …" for each task.`
2. Leggi il piano e correggilo. Dopo questo, Claude lo esegue senza chiederti conferma a ogni passaggio.
3. Imposta la modalità dei permessi su `acceptEdits`, `auto` o `bypassPermissions` premendo Shift+Tab. Gli agenti ricevono la stessa modalità della tua sessione, e in quella predefinita non possono modificare file. In `acceptEdits`, gli account hanno bisogno anche di regole `permissions.allow` per i tuoi comandi di test e di commit.
4. Avvialo:

```text
/ccam:agent-driven-development docs/plan.md
```

**Da sapere**

- Lavora in un git worktree separato o su un branch, non su `main`, a meno che tu non sia d'accordo.
- Si ferma e chiede prima di qualsiasi cosa che non si possa annullare, che riguardi la sicurezza o che vada oltre il suo branch, come un merge o un push su un branch condiviso, e quando il piano è troppo poco chiaro per essere seguito. Tutto il resto lo decide da sé. Alla fine elenca quelle decisioni e chiede cosa fare del branch.
- I progressi sono salvati in `.ccam/add/` nel tuo repository, dove git li ignora. Per riprendere dopo una pausa, scrivi di nuovo lo stesso comando nella stessa cartella.
- Possono aiutare gli stessi account della [skill `ccam`](#the-ccam-skill-ask-in-plain-words), e valgono gli stessi termini.
- Quando nessun altro account ha margine, quel singolo passaggio lo svolge invece il subagente della sessione.
- È adattata da una skill del plugin superpowers (subagent-driven development). Non ti serve quel plugin.

## Il plugin ccam-agents: tenere d'occhio gli agenti

Apre accanto alla conversazione un pannello che mostra come albero gli agenti che lavorano per questa sessione: gli agenti sui tuoi altri account, con l'account con cui gira ciascuno, e i subagenti di Claude Code. Ognuno ha il suo stato, da quanto tempo è in esecuzione e la sua attività. La riga di stato indica quanti sono in esecuzione.

**Quando serve**: affidi lavoro a più agenti insieme, o esegui un piano, e vuoi vedere cosa succede senza chiederlo a Claude.

```text
/ccam-agents
```

**Da sapere**

- Il pannello si apre da solo al primo agente quando il terminale è largo almeno 144 colonne. Il comando lo apre a qualsiasi larghezza.
- Serve una versione di Claude Code che supporti i mod. Senza, `ccam agent --list` stampa gli agenti eseguiti sui tuoi altri account.
- [Il pannello degli agenti](/docs/install#agents-pane) spiega i simboli.

## Il plugin ccam-herdr: nomi e ripristino

Per chi tiene più sessioni affiancate in herdr o nell'app Herdr. La barra laterale di herdr mostra con quale account gira ogni sessione. L'app Herdr conserva l'account come etichetta del terminale, che `hc get $HC_TERMINAL_ID` stampa; la sua barra laterale non la mostra. Dopo un riavvio, una sessione che ha concluso almeno un turno torna con lo stesso account, nella stessa conversazione (non nell'app Herdr su Windows).

**Quando serve**: tieni più account aperti insieme in herdr o nell'app Herdr. Fuori da questi due programmi non fa nulla.

Non c'è nessun comando da scrivere: funziona dalla prossima sessione che avvii con `ccam <name>`. [Usare herdr e l'app Herdr con ccam](/guides/herdr) indica le versioni richieste e un controllo per verificare che funzioni.

## Mettere tutto insieme

**Prima di un'attività grande.** Scrivi `/ccam:usage`. Se questo account è quasi pieno, inizia il lavoro con un altro (`ccam side`), oppure chiedi a Claude di distribuire il lavoro sui tuoi altri account.

**Un limite nel mezzo del lavoro.** Scrivi `/ccam:switch`, poi `/exit`, poi esegui `ccam next --auto --continue`. Se vuoi che ccam faccia tutto questo per te, leggi prima il [cambio automatico di account](/features/auto-switch), compreso quello che dicono i termini di Anthropic.

**Una funzionalità che richiede tutto il giorno.** Chiedi a Claude un piano, leggilo, poi esegui `/ccam:agent-driven-development`. Con `ccam-agents` installato, puoi seguire i progressi nel pannello.

**Un nuovo server MCP che ha solo un account.** Scrivi `/ccam:ext`, poi esegui il comando che Claude suggerisce.

## Se una skill non risponde

1. Scrivi `/` e cerca `ccam:` nell'elenco. Se non c'è nulla, il plugin non è caricato: esegui `ccam ext` in una shell e guarda la parte `Plugins`.
2. Riavvia la sessione. Un plugin installato o aggiornato mentre era aperta potrebbe non essere ancora caricato.
3. Scrivi `! ccam version` al prompt di Claude Code. Se il comando non viene trovato, aggiungi la cartella di ccam al `PATH` ([Installare ccam](/docs/install)) e riavvia Claude Code.
4. Se Claude fa il lavoro da solo anche se volevi che lo facessero i tuoi altri account, diglielo per nome: "usa `ccam agent`". Puoi anche scrivere `/ccam:ccam` per fargli leggere la skill.
5. Esegui `ccam doctor`. Trova link rotti, login e percorsi dei plugin.
