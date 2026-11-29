---
title: "Cosa fare al limite di utilizzo di Claude Code"
description: "Aspetta l'azzeramento o continua subito la stessa conversazione su un altro account Claude Code. Come funzionano i limiti di 5 ore e settimanale, passo passo."
updated: 2026-11-29
order: 2
translation: machine
sourceHash: "3c9d6f6f4f66"
---

Quando un account raggiunge il limite di utilizzo (spesso chiamato rate limit), hai due strade: aspettare che il limite si azzeri oppure continuare subito la stessa conversazione su un altro dei tuoi account. Con ccam la seconda richiede un solo comando, `ccam next --auto --continue`.

## Quali limiti ha Claude Code?

Con i piani Pro e Max, Claude Code ha un [limite di sessione di 5 ore e un limite settimanale](https://support.claude.com/en/articles/11145838-using-claude-code-with-your-pro-or-max-plan). Entrambi valgono anche per Claude sul web e nelle app, e ogni utilizzo conta su tutti e due nello stesso momento. Quando uno si esaurisce, Claude Code [mostra un messaggio](https://code.claude.com/docs/en/errors#youve-hit-your-session-limit) come "You've hit your session limit · resets 3:45pm". Cambiare modello non serve, perché i limiti valgono per tutti i modelli.

## Opzione 1: aspettare l'azzeramento

Se hai un solo account, aspetta. Le versioni recenti di Claude Code [restano in attesa nella sessione aperta](https://code.claude.com/docs/en/interactive-mode#wait-for-a-usage-limit-to-reset) e riprendono il lavoro da sole appena il limite si azzera. Dentro Claude Code, `/usage` mostra quanto hai già usato dei limiti del tuo piano.

## Opzione 2: continuare subito su un altro account

Se hai un secondo account, puoi continuare subito la stessa conversazione. Basta configurare tutto una volta:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work
ccam group set default --add history
ccam statusline install
```

Da qui in poi, mentre lavori, la riga di stato mostra l'account e il suo utilizzo su 5 ore, così il limite non ti coglie di sorpresa.

Quando arrivi al limite, esci da Claude Code (`/exit`) ed esegui:

```sh
ccam usage
```

```console
 1 personal  just now
   5-hour   ████████████████████ 100%  resets in 22m
   Weekly   ██████████████░░░░░░  68%  resets in 1d 9h
 2 work      just now
   5-hour   ██░░░░░░░░░░░░░░░░░░   8%  resets in 4h 12m
   Weekly   ████░░░░░░░░░░░░░░░░  19%  resets in 5d 2h
→ Most headroom: work   (open it with ccam next --auto)
```

Apri la conversazione nell'account con più margine:

```sh
ccam next --auto --continue
```

Claude Code si avvia con l'account `work` sulla conversazione più recente della cartella corrente, con tutto quello che è stato detto finora. Con la cronologia condivisa (il `ccam group set default --add history` di prima), i due account lavorano sulla stessa conversazione; senza, Claude Code copia la conversazione in `work` e ccam ti dice quanti token deve rileggere la prima risposta.

Con il [plugin di ccam](/docs/install#claude-code-plugin) in Claude Code, una sessione che si ferma al limite mostra una notifica e registra quale finestra è piena, così `ccam next --auto` non sceglie di nuovo quell'account prima dell'azzeramento. `/ccam:switch` (o `/ccam:switch work`) annota la conversazione per `ccam next --continue`, che così continua proprio quella.

**Posti nei piani Team ed Enterprise.** La scelta automatica dell'account (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, il tasto `n` della dashboard e, una volta attivato, [`auto_switch`](/features/auto-switch)) passa anche da un posto all'altro della stessa organizzazione Claude Team o Enterprise, e questo può violare i termini di Anthropic. Leggi le [domande frequenti](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) e verifica con la tua organizzazione e con Anthropic prima di farci affidamento.

## ccam cambia account da solo?

Solo se lo attivi.

- Per impostazione predefinita ccam non resta in esecuzione mentre lavori: avvia Claude Code e gli lascia il posto, quindi sei tu a decidere quando cambiare. `ccam next --auto` sceglie l'account con più margine all'interno di una stessa organizzazione Team o Enterprise, oppure tra i piani personali ([come sceglie ccam](/docs/account-selection#choosing-by-usage)).
- Con `relay = true` in `config.toml`, invece, ccam resta in esecuzione accanto alla sessione, e così `/ccam:switch` continua da solo la conversazione, con le stesse opzioni, modalità dei permessi, livello di effort e agente della sessione; prima di spostare la conversazione su un account di un'altra organizzazione, ccam te lo chiede.
- Con `auto_switch = true` (Linux e macOS; sperimentale), ccam fa anche il cambio da solo: quando Claude Code ferma la sessione al limite e un altro account dello stesso tipo ha margine, ccam chiude la sessione e continua la conversazione su quell'account ([condizioni e costi](/features/auto-switch)).

Altri strumenti, invece, scambiano il login di una sessione in corso; [ccam e gli altri strumenti per cambiare account](/compare/account-switchers) spiega la differenza.

## Cose da tenere a mente

- Esegui `ccam next --continue` nella stessa cartella in cui stavi lavorando: Claude Code salva le conversazioni per cartella di progetto.
- Evita di usare due account sulla stessa conversazione nello stesso momento. Se ci provi, ccam ti avvisa.
- Senza cronologia condivisa, la conversazione viene copiata nell'altro account e da lì le due copie vanno ognuna per la sua strada; i checkpoint da cui `/rewind` ripristina il codice restano nel primo account.
- Il primo messaggio sul nuovo account può pesare sul limite più del solito, perché quell'account non ha ancora la conversazione in cache. `ccam next --continue --brief` lo fa partire invece da un breve riassunto.
- Se puoi passare da un account all'altro in questo modo dipende dai termini che valgono per ciascun account.

Tutte le opzioni sono descritte in [L'utilizzo di ogni account](/features/usage) e [Continuare al limite](/features/next).
