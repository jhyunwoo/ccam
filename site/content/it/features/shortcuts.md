---
title: "Comandi scorciatoia"
description: "Dai a un account un comando tutto suo, come ccwork, con ccam shortcut, e ricrea i link in ~/.local/bin con ccam shims install."
updated: 2026-11-29
order: 8
translation: machine
sourceHash: "c0028a6ba8c7"
---

Una scorciatoia è un comando a cui dai tu il nome e che avvia Claude Code con un certo account: `ccwork --resume` fa quello che fa `ccam work --resume`. È un link a ccam in `~/.local/bin`, quindi funziona in bash, in zsh, negli script e in qualsiasi altro programma che avvii comandi dal `PATH`. Le scorciatoie sono facoltative: creale per gli account che avvii spesso.

## Utilizzo

### Creare una scorciatoia

```sh
ccam shortcut work ccwork
ccam shortcut 2 ccside
ccam add side --shortcut ccside
```

`ccam shortcut work ccwork` crea il comando `ccwork`, che avvia Claude Code con l'account `work`; `ccam shortcut 2 ccside` fa lo stesso per l'account numero 2. Quando aggiungi un account, `--shortcut` ne crea la scorciatoia nello stesso passaggio:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Un account ha al massimo una scorciatoia, salvata come `shortcut` in `~/.config/ccam/config.toml`. La procedura guidata di `ccam add` chiede `Create a shortcut command for <name>? [y/N]` e poi `Shortcut name [cc<name>]:`. Fuori dalla procedura guidata, `ccam add` crea una scorciatoia solo con `--shortcut`. `ccam list` mostra la scorciatoia di ogni account, oppure `-`.

Le regole per il nome, controllate in quest'ordine:

- da 1 a 64 caratteri tra `a-z`, `0-9`, `.`, `-` e `_`, con una lettera o una cifra come primo carattere;
- non `ccam`, `claude` o un comando di ccam come `run` o `usage`;
- non la scorciatoia di un altro account;
- non un file già presente in `~/.local/bin`, a meno che non sia un link creato da ccam (come la scorciatoia attuale di questo account);
- non il nome di un altro eseguibile nel tuo `PATH`.

ccam controlla `config.toml` con le stesse regole quando lo carica. Se modifichi a mano una scorciatoia e il nome non rispetta lo schema, è `claude` o `ccam`, oppure è usato da due account, ogni comando fallisce con un messaggio che indica l'account, finché non lo correggi.

Con `--dry-run`, `ccam shortcut` controlla il nome e stampa `Would set the shortcut of work to ccwork.` senza salvare né creare link.

### Vedere, rinominare e rimuovere una scorciatoia

```sh
ccam shortcut work
ccam shortcut work ccw
ccam shortcut work --remove
```

Senza un comando, `ccam shortcut work` mostra la scorciatoia dell'account. Se indichi un nuovo comando, la scorciatoia cambia nome: ccam elimina il vecchio link e crea quello nuovo. `--remove` elimina la scorciatoia e il suo link. Con `--dry-run`, la rimozione stampa `Would remove ccwork, the shortcut of work.` e non cambia nulla.

```console
$ ccam shortcut work ccw
✓ shortcut for work: ccw (was ccwork)
$ ccam shortcut work --remove
✓ ccw removed; work has no shortcut now
$ ccam shortcut work
work: none (add one with `ccam shortcut work ccwork`)
```

Se indichi insieme un comando e `--remove`, ccam si ferma con `give a command or --remove, not both`. Se imposti il nome che l'account ha già, ccam stampa `work: ccwork (unchanged)` e ricrea il link se manca.

### Usare una scorciatoia

```sh
ccwork -p "summarise" --output-format json
```

Una scorciatoia passa tutti gli argomenti a Claude Code, proprio come fa `ccam <name>` con quelli che seguono il nome. Questo vale anche per `--dry-run` e `--help`: per vedere un avvio in anteprima, usa `ccam --dry-run work`.

### Ricreare i link

```sh
ccam shims install
```

`ccam shims install` crea tutti i link delle scorciatoie che mancano e fa puntare quelli superati al binario di ccam con cui lo esegui, per esempio dopo che hai spostato ccam. Un file che occupa il posto di una scorciatoia non ferma le altre. Il comando non accetta argomenti e rifiuta `--dry-run` con `` ccam: --dry-run is not supported by `ccam shims install`; nothing was changed ``.

## Come funziona

Prima di salvare il nome di una scorciatoia, ccam lo confronta con la cartella bin e con tutte le altre cartelle del `PATH`:

<!-- motion:shortcuts-check -->

Il nome passa per i controlli uno dopo l'altro. Accanto a ogni controllo c'è un nome che quel controllo rifiuta: `Work` non rispetta lo schema, `run` è un comando di ccam, `ccside` appartiene a un altro account, `ccfile` è un file che esiste già in `~/.local/bin` e `git` nasconderebbe `/usr/bin/git`. Solo un nome che supera tutti i controlli viene salvato e collegato.

1. ccam confronta il nome con `^[a-z0-9][a-z0-9._-]{0,63}$`, poi con i nomi dei comandi di ccam e con le scorciatoie degli altri account. Guarda `~/.local/bin/<name>` e, in ogni altra cartella del `PATH`, rifiuta un file eseguibile con quel nome che non sia un link a ccam.
2. ccam salva `config.toml` passando da un file temporaneo, `fsync` e `rename`.
3. ccam elimina il link della vecchia scorciatoia, ma solo se è un link a ccam.
4. ccam scorre tutte le scorciatoie configurate in ordine di nome e crea ogni link che manca: un link simbolico al percorso reale del binario di ccam. Un file che occupa il posto di una scorciatoia non ferma le altre; l'errore le indica una per una.

ccam registra in `~/.local/state/ccam/shortcuts.json` ogni link che crea e il binario che ciascun link esegue. Un link è considerato di ccam quando punta al percorso di ccam, oppure quando il link e il percorso di ccam portano allo stesso file. Un link registrato il cui binario è stato poi spostato o sostituito (il binario di ccam spostato in un'altra cartella, una reinstallazione) è superato, e ccam lo fa puntare al binario di ccam in esecuzione. Un link registrato che porta a un'altra copia installata di ccam resta com'è. Ogni rimozione e ogni controllo prima di sovrascrivere passa da queste verifiche, così ccam non tocca i file che non ha creato, come una tua copia di ccam o un link che hai fatto tu.

Quando esegui una scorciatoia, a ccam basta il nome che hai digitato:

<!-- motion:shortcuts-link -->

La shell trova `ccwork` nel `PATH`, il kernel segue il link e avvia il binario di ccam, e il nome con cui è stato avviato (`argv[0]`) resta `ccwork`. Quando viene avviato con un nome diverso da `ccam`, ccam carica `config.toml` una volta e cerca l'account il cui `shortcut` corrisponde a quel nome. Poi segue gli stessi passaggi di [`ccam <name>`](/features/launch), con la configurazione già caricata, e passa i tuoi argomenti a `claude` senza toccarli.

Perché un link simbolico e non un alias della shell o uno script wrapper? Un link simbolico funziona in ogni shell e negli script, evita di avviare una shell in più, che costerebbe da 1 a 2 ms circa, e l'avvio continua a leggere un solo file. `scripts/perf-check.sh` misura una scorciatoia con `hyperfine` rispetto allo stesso limite di 10 ms (p95) di `ccam <name>`.

### Su Windows

Su Windows una scorciatoia è `ccwork.exe` in `%USERPROFILE%\.local\bin`, e ccam toglie il `.exe` (senza distinguere tra maiuscole e minuscole) prima della ricerca, quindi `ccwork`, `ccwork.exe` e `CCWORK.EXE` avviano tutti `work`. ccam prova prima a creare un link simbolico, che Windows consente in Modalità sviluppatore o a un amministratore. Senza questo diritto crea un hard link: un secondo nome per lo stesso file `ccam.exe`, che non richiede privilegi. Un hard link è considerato di ccam quando è lo stesso file di `ccam.exe`.

Un hard link esegue sempre il file da cui è stato creato. Per questo, quando `ccam update` mette un nuovo file al posto di `ccam.exe`, rinnova tutte le scorciatoie create come hard link e stampa `✓ shortcut ccwork renewed`. Rieseguire `install.ps1` fa lo stesso tramite `ccam shims install` (`OK 2 shortcuts now run the new ccam`), e lo fanno anche `ccam shims install` e `ccam doctor --fix` per ogni scorciatoia che è una copia di una versione precedente di ccam. Il controllo del nome cerca `<name>` con ogni estensione di `PATHEXT` (`.exe`, `.cmd` e così via) nelle altre cartelle del `PATH`.

Digita le scorciatoie in una shell (PowerShell, cmd.exe, Git Bash). Un link simbolico aperto da Esplora file, dalla finestra Esegui o con `Start-Process` parte come `ccam` da solo, che apre la dashboard invece dell'account.

## Sicurezza e casi limite

- **Un link senza account.** Se un link a ccam in `~/.local/bin` ha un nome che nessun account usa, per esempio dopo che hai modificato a mano `shortcut` in `config.toml`, ccam non ripiega sull'account predefinito, ma si ferma con `` ccam: ccold is not the shortcut of any account (see `ccam list`, `ccam shortcut`) ``. Imposta di nuovo il nome con `ccam shortcut`, oppure elimina il link.
- **File esistenti.** ccam non sostituisce mai un file che non ha creato. `ccam shims install` segnala `<path> already exists and is not a ccam link, so it was left alone` e crea comunque gli altri link. In questo caso `ccam add` e `ccam import` stampano `shortcut: ccwork (not created; see above)`.
- **Un binario di ccam spostato.** Se sposti il binario di ccam, i link creati da ccam puntano a un percorso che non esiste più. `ccam shims install` (o `ccam doctor --fix`) li fa puntare al binario di ccam con cui lo esegui.
- **Rinomina e rimozione.** `ccam rename` mantiene il nome della scorciatoia, e il link continua a funzionare, perché punta a ccam e ccam cerca il nome in `config.toml`. `ccam remove` elimina il link dell'account. `ccam shortcut <account> <new>` elimina il vecchio link prima di creare quello nuovo.
- **PATH.** Quando ccam crea un link e `~/.local/bin` non è nel tuo `PATH`, stampa `Note: /home/me/.local/bin is not in PATH. Add it to ~/.bashrc or ~/.zshrc:` seguito dalla riga `export PATH=...` da aggiungere. Su Windows stampa invece la riga di PowerShell che aggiunge la cartella al `PATH` del tuo utente.
- **Controlli successivi.** `ccam doctor` segnala `missing shortcuts in /home/me/.local/bin: ccwork` e le scorciatoie che eseguono una versione precedente di ccam, e avvisa quando la cartella non è nel `PATH`. `ccam doctor --fix` crea i link mancanti e rinnova quelli superati, e scrive `→ fixed` solo per quelli che ha creato. Una scorciatoia che esegue un altro ccam ancora installato funziona, quindi `ccam doctor` la elenca solo a titolo informativo; `ccam doctor --fix` la fa puntare al binario di ccam con cui lo esegui, e `ccam add` e `ccam import` la mostrano come ``shortcut: ccwork (runs another ccam, <path>; `ccam doctor --fix` points it at this one)``.

## Pagine correlate

- [Cambiare account](/features/launch)
- [Aggiungere account](/features/accounts)
- [Riferimento dei comandi](/docs/commands#shortcuts)
- [Installare ccam](/docs/install)
