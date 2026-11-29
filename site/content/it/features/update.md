---
title: "Aggiornare ccam"
description: "ccam update sostituisce ccam con l'ultima release di GitHub dopo un controllo SHA-256; --check si limita a segnalarla e --version installa il tag indicato."
updated: 2026-11-29
order: 18
translation: machine
sourceHash: "528c176166d9"
---

`ccam update` scarica una release di ccam da GitHub, la verifica con il `checksums.txt` della release e sostituisce il binario in esecuzione con un'unica rinomina. Usalo se hai installato ccam con lo script di installazione o da un archivio. Anche la [dashboard](/features/dashboard) chiede a GitHub qual è l'ultima release ogni volta che si apre e te la propone con `U`, che esegue gli stessi passaggi dopo averti chiesto conferma. Gli altri comandi non contattano mai GitHub, quindi funzionano allo stesso modo anche offline.

## Utilizzo

### Installare l'ultima release

```sh
ccam update
```

`ccam update` chiede a GitHub qual è l'ultima release, la scarica, la verifica e sostituisce ccam:

```console
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.4.0 → 0.5.0 (/home/you/.local/bin/ccam)
```

Se non esiste una release più recente, ccam stampa `ccam 0.4.0 is up to date.` e non cambia nulla.

### Controllare se c'è una release più recente

```sh
ccam update --check
```

`--check` dice soltanto se esiste una release più recente, senza scaricare nulla:

```console
$ ccam update --check
ccam 0.5.0 is available (you have 0.4.0). Run `ccam update`.
```

### Installare una release specifica

```sh
ccam update --version v0.3.0
```

`--version` installa la release che indichi, più recente o più vecchia di quella che hai, quindi serve anche a tornare a una versione precedente. Il tag deve avere la forma `vMAJOR.MINOR.PATCH`, con un suffisso facoltativo di pre-release o di build; la `v` iniziale si può omettere. Con qualsiasi altro valore il comando fallisce, per esempio con `--version takes a release tag such as v0.3.0, not "1.2"`. Se indichi la versione che hai già, ccam stampa `ccam 0.4.0 is already installed.` `--check` e `--version` non si possono usare insieme.

### Vedere in anteprima un aggiornamento

```sh
ccam --dry-run update
```

Con `--dry-run`, ccam cerca l'ultimo tag (a meno che `--version` non ne indichi uno) ed esegue gli stessi controlli sul binario, poi stampa cosa scaricherebbe, verificherebbe e sostituirebbe, senza scaricare nulla:

```console
$ ccam --dry-run update
Would update ccam 0.4.0 → 0.5.0:
  download  https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
  verify    with https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/checksums.txt
  replace   /home/you/.local/bin/ccam
```

## Come funziona

ccam verifica il download prima di toccare il binario installato, e lo sostituisce con un'unica rinomina. Nessuna parte di questo codice viene eseguita quando avvii Claude Code.

1. ccam trova il binario in esecuzione e ne risolve i link simbolici fino al percorso reale, che è il file da sostituire.
2. Senza `--version`, ccam richiede `<releases>/latest` senza seguire il reindirizzamento e legge il tag dall'intestazione `Location` (`…/tag/v0.5.0`). Usa così la pagina delle release invece dell'API di GitHub, quindi non è soggetto al limite di 60 richieste all'ora dell'API. La ricerca ha un timeout di 10 secondi.
3. ccam controlla il tag con uno schema rigoroso. Il tag finisce negli URL di download e in un comando di shell stampato, quindi non passa nulla che contenga `/`, `%`, spazi o caratteri speciali della shell. Poi ccam lo confronta con la versione in esecuzione; una pre-release viene prima della release corrispondente.
4. ccam stabilisce se può davvero sostituire il binario (vedi sotto).
5. ccam scarica insieme `ccam_<os>_<arch>.tar.gz` (su Windows `ccam_windows_<arch>.zip`) e `checksums.txt`, con 2 minuti di tempo per entrambi. Ogni download può arrivare al massimo a 256 MB.
6. Prima che succeda qualsiasi altra cosa, lo SHA-256 dell'archivio deve corrispondere alla sua riga in `checksums.txt`. Se la riga manca o il checksum è diverso, l'aggiornamento si ferma con `nothing was changed`.
7. ccam legge l'archivio e prende il primo file normale chiamato `ccam` (`ccam.exe` dallo zip per Windows). Ignora cartelle, link e altre voci, e anche il binario può arrivare al massimo a 256 MB.
8. ccam scrive il nuovo binario in un file temporaneo `.ccam.tmp*` accanto a quello attuale, con gli stessi bit di permesso del vecchio file; dopo averlo salvato su disco, lo rinomina al posto del vecchio.

La variabile d'ambiente `CCAM_RELEASES_URL` prende il posto di `https://github.com/jhyunwoo/ccam/releases`, per un mirror o per i test. Deve avere la stessa struttura: `<url>/latest` reindirizza a `<url>/tag/<tag>`, e i file della release si trovano in `<url>/download/<tag>/<asset>`.

L'intera sequenza, dalla ricerca del tag alla rinomina:

<!-- motion:update-pipeline -->

ccam scarica l'archivio e `checksums.txt` in parallelo, e non scrive nulla finché il checksum non corrisponde. La rinomina è atomica: un crash o un disco pieno lasciano il vecchio binario o quello nuovo, mai un binario a metà. I comandi scorciatoia come `~/.local/bin/ccwork` sono link simbolici al binario di ccam, quindi eseguono la nuova versione senza bisogno di modifiche.

Su Windows il file di un programma in esecuzione non si può sostituire né eliminare, ma solo rinominare. ccam scrive quindi il nuovo binario in `ccam.exe.new`, rinomina il `ccam.exe` in esecuzione in `ccam.exe.old` e poi rinomina il nuovo file in `ccam.exe`. Se l'ultimo passaggio fallisce, il vecchio binario riprende il suo nome. L'aggiornamento successivo elimina, dove può, i file `ccam.exe.old`; se una sessione è ancora in esecuzione da un `ccam.exe.old` precedente, il binario in esecuzione diventa invece `ccam.exe.old-<time>`. Subito dopo, ccam rinnova le scorciatoie che sono hard link anziché link simbolici ([Comandi scorciatoia](/features/shortcuts)), così anche queste eseguono la nuova versione. Il rinnovo vale per gli hard link creati da ccam verso qualsiasi versione precedente di ccam, non solo verso il binario appena sostituito.

### Installazioni gestite da un pacchetto

Una copia di ccam installata dal `.deb` appartiene ad apt, e sostituirla all'insaputa di apt lascerebbe il database dei pacchetti disallineato rispetto al file. Prima di scaricare, ccam controlla a chi appartiene il binario:

<!-- motion:update-managed -->

1. Un binario in `/usr/bin`, `/bin`, `/usr/sbin` o `/sbin` conta come gestito da un pacchetto.
2. Altrove, se `dpkg` è installato e `dpkg -S <path>` va a buon fine, il binario conta comunque come gestito da un pacchetto.
3. Negli altri casi ccam crea e rimuove un file temporaneo `.ccam-update-*` accanto al binario, per assicurarsi di poter scrivere in quella cartella.

Se il binario è gestito da un pacchetto, ccam si ferma e stampa i passaggi da fare con apt:

```console
$ ccam update
ccam: /usr/bin/ccam was installed by a package, so `ccam update` leaves it alone.
To update the .deb, download ccam_0.5.0_linux_amd64.deb from https://github.com/jhyunwoo/ccam/releases/tag/v0.5.0 and run:
  sudo apt install ./ccam_0.5.0_linux_amd64.deb
Or install a copy in ~/.local/bin with the install script:
  curl -fsSL https://ccam.dev/install.sh | sh
```

Sui sistemi diversi da Linux ccam stampa solo la riga dello script di installazione, che su Windows è `irm https://ccam.dev/install.ps1 | iex`. Quando non può scrivere nella cartella, ccam suggerisce di rieseguire lo script di installazione, che installa ccam in `~/.local/bin`.

## Sicurezza e casi limite

- Una build di sviluppo riporta come versione `dev` e non ha una release con cui confrontarsi, quindi `ccam update` e `ccam update --check` la rifiutano. `ccam update --version vX.Y.Z` installa una release al suo posto. Per le build fatte con `go install`, vedi [Installare ccam](/docs/install#other-ways-to-install).
- Un download fallito, un file della release che manca per la tua piattaforma o un checksum che non corrisponde lasciano il binario installato com'era.
- Una release che non esiste fa fallire il comando con `there is no release <tag>`. Quando GitHub rifiuta la richiesta con HTTP 403 o 429, ccam spiega che probabilmente si tratta di un limite di frequenza delle richieste e ti chiede di riprovare più tardi.
- `--check` si limita a leggere: non controlla se il binario è gestito da un pacchetto né se ccam può scriverlo.
- Per tornare a una versione precedente, usa `--version` con un tag più vecchio.

## Pagine correlate

- [Installare ccam](/docs/install)
- [Riferimento dei comandi](/docs/commands)
- [Domande frequenti](/docs/faq)
