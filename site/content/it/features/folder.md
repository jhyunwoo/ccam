---
title: "Account per cartella"
description: "Con ccam folder una cartella e tutto ciò che contiene usano un solo account quando avvii Claude Code senza nome di account, come work per il codice aziendale."
updated: 2026-11-29
order: 9
translation: machine
sourceHash: "c3c62f05b28d"
---

`ccam folder` assegna un account a una cartella, per esempio `work` alla cartella con il codice della tua azienda: dopo `ccam folder work ~/code/company`, ogni avvio senza nome di account in `~/code/company` o nelle sue sottocartelle avvia Claude Code con `work`. Fuori da lì parte l'account predefinito, come prima. Se indichi un account, con `ccam personal` o con una scorciatoia come `ccpersonal`, parte sempre quell'account.

## Utilizzo

### Impostare l'account di una cartella

```sh
ccam folder work ~/code/company
ccam folder personal
```

`ccam folder work ~/code/company` rende `work` l'account di `~/code/company` e di tutte le cartelle al suo interno. Indica l'account per nome o per numero, e la cartella con un percorso relativo o assoluto; senza cartella, come nella seconda riga, ccam usa quella corrente. ccam salva la cartella con i link simbolici risolti, e se imposti di nuovo una cartella ne sostituisce l'account. Con `--dry-run`, ccam stampa la modifica senza salvarla.

```console
$ ccam folder work ~/code/company
✓ /home/me/code/company → work
  ccam without an account name starts work here and in every folder below.
```

### Vedere le cartelle

```sh
ccam folder
```

Senza argomenti, `ccam folder` elenca le cartelle che hanno un account, poi l'account che un avvio userebbe nella cartella corrente, e il motivo:

```console
$ cd ~/code/company/api && ccam folder
/home/me/code/company → work

Here (/home/me/code/company/api): work, set for /home/me/code/company
```

### Togliere l'account a una cartella

```sh
ccam folder --remove ~/code/company
```

`--remove` elimina la voce di quella cartella esatta, o della cartella corrente se non ne indichi una. In una sottocartella che si limita a ereditare l'account da una cartella superiore, ccam indica quella cartella e non rimuove nulla.

### Avviare Claude Code nella cartella

```sh
cd ~/code/company/api && ccam -p "summarise the open issues"
```

Dentro `~/code/company`, questo comando usa l'account `work`. Questi avvii usano l'account della cartella:

- `ccam -p "…"` e qualsiasi altro avvio il cui primo argomento sia un'opzione per Claude Code
- `ccam run` senza nome, e `ccam --dry-run`
- `ccam --fallback -p "…"`, per il primo tentativo
- la dashboard (`ccam` da solo), che si apre con il cursore sull'account della cartella, anche se sei arrivato nella cartella tramite un link simbolico

## Come funziona

Ogni cartella è una voce `[[folder]]` in `~/.config/ccam/config.toml`, il file che ogni avvio legge comunque:

```toml
[[folder]]
path = '/home/me/code/company'
account = 'work'
```

1. `ccam folder` trasforma la cartella in un percorso assoluto, con i link simbolici risolti, e lo salva. Se imposti di nuovo una cartella, ccam ne sostituisce l'account.
2. Un avvio senza nome guarda le voci delle cartelle. Se non ce ne sono, prende subito l'account predefinito.
3. Altrimenti confronta la cartella di lavoro con ogni `path` come stringhe: vale la cartella stessa o una al suo interno, mai una cartella che inizia soltanto con le stesse lettere (`/code/company` non copre `/code/companyx`). Vince la voce più profonda, quindi `~/code` può essere `personal` mentre `~/code/company` è `work`.
4. Solo se la cartella di lavoro, così com'è, non corrisponde a nessuna voce, ccam ne risolve i link simbolici e ripete il confronto.
5. Su Windows e macOS il confronto non distingue tra maiuscole e minuscole, come di solito fanno i loro file system.

ccam non legge nessun file oltre a `config.toml`, quindi un avvio dentro una cartella non aggiunge un tempo misurabile (4,0 ms con o senza voci, `hyperfine`, 300 esecuzioni).

## Sicurezza e casi limite

- `ccam rename` porta le voci delle cartelle sul nuovo nome, e `ccam remove` elimina le voci dell'account rimosso.
- Una voce il cui account non esiste più blocca un avvio senza nome in quella cartella: `<folder> is set to account "<name>", which does not exist. Change it with ccam folder`. `ccam doctor` segnala queste voci, e anche quelle la cui cartella non esiste più.
- `ccam next` sceglie a turno o in base all'utilizzo, e non guarda le cartelle.

## Pagine correlate

- [Cambiare account](/features/launch)
- [Comandi scorciatoia](/features/shortcuts)
- [Aggiungere account](/features/accounts)
- [Riferimento dei comandi](/docs/commands)
