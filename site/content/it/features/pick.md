---
title: "Scegliere un account per gli script"
description: "ccam pick stampa l'account con più margine per uno script, dà account diversi ai worker avviati insieme ed esce con 75 quando nessuno ha margine."
updated: 2026-12-26
order: 13
translation: machine
sourceHash: "7a4df80bbca1"
---

`ccam pick` stampa il nome dell'account con più margine tra quelli connessi, così uno script può avviare Claude Code con quell'account. Finché abbastanza account hanno margine, i worker avviati nello stesso momento ricevono ciascuno un account diverso: in questo modo una serie di job `claude -p` si distribuisce sui tuoi account invece di esaurirne uno solo.

## Utilizzo

### Avviare un job sull'account scelto

```sh
ccam "$(ccam pick)" -p "fix the failing tests"
```

`ccam pick` stampa solo il nome dell'account, quindi `ccam "$(ccam pick)"` avvia Claude Code con quell'account. I codici di uscita sono: `0` con un nome sullo standard output, `75` (`EX_TEMPFAIL`) quando nessun account ha margine o nessuno è connesso, `1` per gli altri errori, come un'opzione non valida. In uno script controlla il codice `75`, oppure fai aspettare il job con `--wait` (vedi sotto).

**Posti nei piani Team ed Enterprise.** La scelta automatica dell'account (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, il tasto `n` della dashboard e, una volta attivato, [`auto_switch`](/features/auto-switch)) passa anche da un posto all'altro della stessa organizzazione Claude Team o Enterprise, e questo può violare i termini di Anthropic. Leggi le [domande frequenti](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) e verifica con la tua organizzazione e con Anthropic prima di farci affidamento.

### Distribuire job in parallelo

```sh
for task in parse lint docs; do
  ccam "$(ccam pick)" -p "do the $task task" > "$task.json" &
done; wait
```

Ogni `ccam pick` ricorda la propria scelta per 2 minuti, e la scelta successiva lascia fuori quell'account finché altri hanno margine. Così i tre job qui sopra partono su tre account diversi, se tre account hanno margine ([Come funziona](#how-it-works)).

### Vedere perché è stato scelto un account

```sh
ccam pick --json
```

`--json` stampa l'account, il suo utilizzo su 5 ore e settimanale, da dove vengono i numeri e perché è stato scelto:

```console
$ ccam pick --json
{
  "name": "work",
  "slot": 2,
  "email": "dev@company.com",
  "five_hour": { "percent": 12, "resets_at": "2026-10-20T15:10:00Z", "known": true },
  "weekly": { "percent": 41, "resets_at": "2026-10-24T09:00:00Z", "known": true },
  "source": "live",
  "reason": "12% of its 5 hours used, the least"
}
```

### Cambiare il modo in cui sceglie

```sh
ccam pick --model opus
ccam pick --max-usage 80 --strategy expiring
ccam pick --strategy balance
ccam pick --cross-org
```

- `--model <model>`: conta anche la finestra settimanale di quel modello, come `opus`, così un account che ha esaurito la sua quota di Opus non viene scelto per un job con Opus.
- `--max-usage <1-100>`: gli account sotto questo utilizzo vengono prima. Senza l'opzione vale `auto_max_usage`, altrimenti 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom` prende l'utilizzo settimanale più basso tra gli account entro 3 punti dall'utilizzo su 5 ore più basso, `expiring` l'azzeramento della finestra di 5 ore più vicino, `expiring-weekly` l'azzeramento settimanale più vicino e `balance` la quota settimanale residua più alta per giorno, dando la precedenza a chi ha meno sessioni in esecuzione. Senza l'opzione vale `auto_strategy`, altrimenti `headroom`.
- `--cross-org`: sceglie anche tra gli account di altre organizzazioni. Senza l'opzione decide `cross_org`, che è disattivato se non lo imposti.

`ccam --dry-run pick` sceglie allo stesso modo ma non registra la scelta, quindi la scelta successiva può cadere sullo stesso account.

### Quando nessun account ha margine

```sh
ccam pick --wait=2h
ccam --fallback "$(ccam pick)" -p "…"
```

Invece di uscire con codice 75, `--wait` aspetta che il primo account si azzeri, al massimo per 5 ore o per il tempo che indichi. Il valore va dopo `=`: `--wait 30m` viene rifiutato con il suggerimento `--wait takes its value after '=': --wait=30m`.

Se l'account raggiunge il limite durante il job, `--fallback` prima del nome dell'account riesegue il job con un altro account ([Rieseguire al limite](/features/next#run-again-at-the-limit)).

## Come funziona

1. ccam elenca gli account connessi (gli account con chiave API e i login della Console non hanno limiti e restano fuori) nell'organizzazione dell'account che questa cartella avvierebbe (vedi [organizzazioni](/docs/account-selection#staying-in-one-organization)); resta fuori anche una cartella che ha il login nello stesso account Claude di quell'account.
2. Prende un lock (`~/.local/state/ccam/picks.lock`), così le scelte fatte nello stesso momento avvengono una dopo l'altra.
3. Consulta l'utilizzo di tutti gli account contemporaneamente, come fa `ccam usage`, con la cache di 60 secondi. Una finestra che Claude Code ha segnalato piena conta come 100% fino all'azzeramento ([la registrazione del limite](/features/usage#the-limit-record)), così un account che ha appena raggiunto il limite resta escluso anche se i numeri salvati mostrano ancora margine.
4. Gli account scelti negli ultimi 2 minuti, da `ccam pick`, da `ccam agent` o da [`auto_switch`](/features/auto-switch) quando vi ha spostato una sessione (`~/.local/state/ccam/picks/<name>`; una scelta con un orario nel futuro non conta), vengono messi da parte per primi, e le [regole di scelta](/docs/account-selection#choosing-by-usage) di `ccam next --auto` scelgono tra gli altri: prima quelli sotto `auto_max_usage`, secondo la strategia, mai un account al 100%. Se così viene saltato l'account che le regole avrebbero scelto, il campo `reason` di `--json` lo dice: `30% of its 5 hours used; work was picked a moment ago`.
5. Se tutti gli account con margine sono stati scelti di recente, i worker successivi vanno dove resta più margine per ciascuno: ccam divide il margine di un account (fino a `auto_max_usage`) per il numero di worker inviati lì negli ultimi 2 minuti, compreso quello nuovo. Con 80, 80 e 40 punti di margine, dieci worker si dividono in 4, 4 e 2.
6. ccam registra la scelta e rilascia il lock, poi stampa il nome.

La finestra di 2 minuti serve perché l'utilizzo di un nuovo job impiega un po' a comparire nei numeri: senza, cinque worker avviati insieme vedrebbero tutti lo stesso account come quello con più margine.

## Sicurezza e casi limite

- `ccam pick` legge solo l'utilizzo e scrive l'ora della scelta; non rinnova né legge mai token oltre a quello che fa `ccam usage`.
- Una scelta non riserva l'account. Dopo 2 minuti due script possono comunque partire sullo stesso account; usa `--fallback` per rimediare quando quell'account raggiunge il limite.
- L'attesa con `--wait` non tiene nessun lock, quindi nel frattempo le altre scelte vanno avanti.
- `ccam pick` non si limita a restituire l'account che [`ccam folder`](/features/folder) ha assegnato alla cartella: sceglie in base all'utilizzo, e usa l'account della cartella solo per sapere in quale organizzazione restare.

## Pagine correlate

- [Come ccam sceglie un account](/docs/account-selection)
- [Rieseguire al limite](/features/next#run-again-at-the-limit)
- [Subagenti su altri account](/features/agent)
- [L'utilizzo di ogni account](/features/usage)
- [Account con chiave API](/features/api)
