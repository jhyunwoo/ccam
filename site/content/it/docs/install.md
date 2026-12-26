---
title: "Installare ccam"
metaTitle: "Installare ccam su Linux, macOS e Windows"
description: "Installa ccam su Linux, macOS o Windows con un comando, Homebrew, un pacchetto .deb o go install, e aggiornalo con ccam update. Prima installa Claude Code."
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

ccam avvia Claude Code al posto tuo, quindi installa prima [Claude Code](https://docs.claude.com/en/docs/claude-code/overview) e controlla che `claude --version` funzioni.

Su Linux o macOS, esegui in un terminale:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

Lo script scarica la release adatta al tuo sistema, ne verifica il checksum SHA-256 e mette `ccam` in `~/.local/bin`. In quella cartella ccam crea anche i comandi scorciatoia che sceglierai più avanti, come `ccwork`. Se la cartella non è nel tuo `PATH`, lo script stampa la riga da aggiungere a `~/.bashrc` o `~/.zshrc`.

Su Windows, esegui in PowerShell:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

Il comando scarica `ccam_windows_<arch>.zip`, ne verifica il checksum SHA-256 e mette `ccam.exe` in `%USERPROFILE%\.local\bin`, la stessa cartella in cui il programma di installazione di Claude Code mette `claude.exe`. Se la cartella non è ancora nel `PATH` del tuo utente, lo script la aggiunge e lascia come sono le voci già presenti, per esempio `%USERPROFILE%\bin`. Al termine apri un nuovo terminale.

## Sistemi supportati

- Linux su x86-64 e ARM64: Ubuntu, Debian, Fedora, Arch, Alpine e altre distribuzioni. Il binario è statico e non ha dipendenze.
- macOS su Apple silicon e Intel.
- Windows 10 e 11 su x86-64 e ARM64, in PowerShell, Windows Terminal o Git Bash:
  - le cartelle condivise funzionano anche senza la Modalità sviluppatore;
  - i file condivisi (`settings.json`, `CLAUDE.md`, `history.jsonl`) richiedono la Modalità sviluppatore (Impostazioni > Sistema > Per sviluppatori), perché Windows permette di creare link a file solo in questa modalità o a un amministratore; vedi [la condivisione su Windows](/features/share#on-windows);
  - senza la Modalità sviluppatore, il primo `ccam add` crea il gruppo `default` solo con i server MCP e le estensioni, e spiega come aggiungere il resto dopo che l'hai attivata.
- In WSL, ccam funziona come su qualsiasi altro sistema Linux.

## Altri metodi di installazione

**Homebrew.** Su macOS e Linux:

```sh
brew install jhyunwoo/tap/ccam
```

Le scorciatoie come `ccwork` vengono comunque create in `~/.local/bin`, quindi quella cartella deve essere nel tuo `PATH`. Continuano a funzionare dopo `brew upgrade`.

**Pacchetto per Debian e Ubuntu.** Scarica `ccam_<version>_linux_amd64.deb` dalla [pagina delle release](https://github.com/jhyunwoo/ccam/releases) e installalo:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

Il pacchetto installa `/usr/bin/ccam`.

**Dal codice sorgente.** Con Go 1.26 o successivo:

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

Se installi un tag di release (`@latest` o `@vX.Y.Z`), ccam indica quella versione, e funzionano sia `ccam update` sia l'aggiornamento proposto dalla dashboard. Una build di `@main`, o di un checkout locale con commit successivi a un tag, indica invece `dev`, e `ccam update` non la aggiorna, a meno che tu non passi `--version`.

**Una versione precisa.** Imposta `CCAM_VERSION`:

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## Completamento nella shell

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

Il completamento copre tutti i comandi e le opzioni di `ccam`, compresi i nomi degli account.

## Il plugin per Claude Code

Per sfruttare ccam al meglio, installa il suo plugin: ne dipendono la notifica e la registrazione del limite quando un account arriva a un limite di utilizzo, `/ccam:switch`, il [cambio automatico di account](/features/auto-switch) e l'uso di [`ccam agent`](/features/agent) da parte di Claude. Il plugin insegna anche a Claude Code stesso a usare ccam: a controllare quale account ha ancora margine, ad avviare worker `claude -p` in parallelo su account diversi con `ccam pick` e a spiegare con `ccam ext` perché manca una skill o un server MCP. Installalo da dentro Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Il plugin aggiunge:

- una skill che suggerisce i comandi che fanno il login o spostano file, ma non li esegue mai;
- i comandi `/ccam:usage`, `/ccam:ext` e `/ccam:switch`;
- la skill `/ccam:agent-driven-development`, che esegue le attività di un piano e le relative revisioni tramite [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts), così l'utilizzo del piano ricade sugli altri tuoi account (se hai già il plugin, [aggiornalo](/docs/skills#3-update-or-remove));
- due hook ([dettagli](/features/next#inside-claude-code)). Il primo mostra una notifica nel terminale quando una sessione si ferma per un limite di utilizzo; su Linux e macOS, se [`auto_switch`](/features/auto-switch) è attivo, ccam sposta poi la sessione su un altro account che ha margine. Con il secondo, `/ccam:switch [account]` passa la conversazione a un altro account.

Gli hook eseguono `ccam`, quindi ccam deve trovarsi nel `PATH` che vede Claude Code. Il plugin va installato una volta sola: lo caricano tutti gli account che condividono le estensioni e `settings.json` tramite un gruppo, come fa il gruppo `default`. `ccam ext` mostra quali account lo caricano.

[Skill e plugin](/docs/skills) spiega ogni skill e ogni comando: cosa fa, quando usarlo e cosa dire a Claude.

## Il pannello degli agenti

Il plugin `ccam-agents` aggiunge accanto alla conversazione un pannello che mostra chi sta lavorando per questa sessione, come un unico albero nell'ordine in cui le esecuzioni sono iniziate. La prima riga è la sessione principale, con il suo account non appena un'esecuzione di [`ccam agent`](/features/agent#watching-agents) lo indica e con `working` o `idle`, e i conteggi delle esecuzioni per stato. Sotto ci sono le esecuzioni di `ccam agent` avviate da questa sessione e i subagenti di Claude Code (lo strumento Agent), ciascuno con il suo stato (uno spinner finché è in corso, poi `✓` completato, `✗` fallito, `■` fermato), l'account per un agente ccam, da quanto tempo è in esecuzione e la sua attività. Un'esecuzione che prosegue dopo un'altra, con un altro account al limite di utilizzo o tramite `--resume`, sta sotto quella che continua. Quella che è proseguita al limite mostra `↪`, e la sua continuazione ha il titolo `after limit` con il nuovo account; una ripresa è contrassegnata da `↻`. In un pannello largo ogni riga ha anche una barra del tempo su un asse condiviso. Quando le esecuzioni terminate sono più delle righe disponibili, le più vecchie vengono compresse in `… <n> earlier finished`. Finché ce n'è una in corso, di uno dei due tipi, la riga di stato mostra `ccam: <n> agent(s) running`. Installalo da dentro Claude Code:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

Servono una versione di Claude Code che esegue i mod (provato con la 2.1.336) e `ccam` nel `PATH`; con un ccam più vecchio il pannello dice `This needs a newer ccam: run ccam update.`, e senza `ccam` nel `PATH` dice `ccam was not found on the PATH.` Il pannello si apre da solo una volta, alla prima esecuzione di questa sessione, di uno dei due tipi, e solo se il terminale è largo almeno 144 colonne. `/ccam-agents` lo apre a qualsiasi larghezza. Mostra solo le esecuzioni di questa sessione: gli agenti di una sessione passata a un altro processo, come fanno [`auto_switch`](/features/auto-switch) e il relay, non compaiono, e non compaiono nemmeno i teammate né gli agenti dei workflow. La riga di un subagente di Claude Code dura quanto il processo di Claude Code, quindi `/clear` la mantiene e sparisce al riavvio di Claude Code.

## Verificare l'installazione

```sh
ccam version
ccam doctor
```

`ccam doctor` controlla che Claude Code venga trovato e che cartelle degli account, link e login siano tutti in ordine. Poi prosegui con la [prima configurazione](/docs/quick-start).

## Aggiornamento

```sh
ccam update --check
ccam update
```

`ccam update --check` ti dice soltanto se esiste una release più recente. `ccam update` scarica la release per il tuo sistema, ne confronta il checksum SHA-256 con il file `checksums.txt` della release e poi sostituisce il file `ccam` in un solo passaggio. Se il checksum non corrisponde, non cambia nulla. Le scorciatoie come `ccwork` sono link a ccam, quindi usano subito la nuova versione.

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

Anche la dashboard (`ccam` senza argomenti, in un terminale) cerca una nuova release ogni volta che si apre e, se ne trova una, te la propone: premi `U` e conferma. Nessun altro comando cerca aggiornamenti, e ccam non si aggiorna mai senza chiedertelo. Per installare una release precisa, anche più vecchia, passa `--version`. `ccam --dry-run update` mostra cosa verrebbe scaricato e sostituito, senza modificare nulla.

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

Anche rieseguire lo script di installazione aggiorna la copia in `~/.local/bin`. Se hai compilato ccam con `go install` da un tag di release, puoi usare `ccam update` oppure ripetere lo stesso comando `go install`.

**Windows.** `ccam update` scarica il `.zip` per Windows. Su Windows un programma in esecuzione non si può sostituire, quindi il vecchio binario viene rinominato `ccam.exe.old` e l'aggiornamento successivo lo elimina; se una sessione sta ancora girando da un `ccam.exe.old` precedente, il nome diventa `ccam.exe.old-<time>`. Subito dopo, ccam rinnova le scorciatoie che sono hard link. Rieseguire `install.ps1` funziona allo stesso modo, anche mentre una sessione di Claude Code gira ancora dal vecchio binario, e quando rinnova le scorciatoie create come hard link stampa `OK 2 shortcuts now run the new ccam`.

**Homebrew.** `ccam update` lascia a Homebrew un ccam installato con Homebrew. Aggiornalo con:

```sh
brew upgrade ccam
```

**Pacchetto per Debian e Ubuntu.** `ccam update` non sostituisce un `/usr/bin/ccam` installato con apt: al suo posto stampa questi passaggi. Scarica il nuovo `ccam_<version>_linux_amd64.deb` dalla [pagina delle release](https://github.com/jhyunwoo/ccam/releases) e installalo sopra quello vecchio:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## Disinstallazione

`ccam uninstall` rimuove ccam e tutto quello che ha creato. Prima elenca cosa verrà eliminato e chiede conferma:

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall` mostra soltanto l'elenco e non rimuove niente. Senza l'opzione, `ccam uninstall` fa quanto segue:

- Rimuove ogni account come farebbe `ccam remove`. Un account che si trova nelle cartelle di ccam viene prima disconnesso e poi eliminato insieme alla sua cartella, comprese la cronologia delle conversazioni e le impostazioni.
- Una cartella `~/.claude` che hai [importato](/docs/commands) resta dov'è, così `claude` da solo continua a usarla. Se fa parte di un gruppo, riceve una copia di tutto ciò che condivideva. Nel suo `settings.json`, la riga di stato di ccam lascia il posto a quella che ccam incorporava, se ce n'era una. Se ha il plugin di ccam, ccam stampa il comando `/plugin uninstall` da eseguire in Claude Code.
- Elimina i comandi scorciatoia, `~/.config/ccam`, `~/.local/share/ccam` (con il cestino di ccam) e `~/.local/state/ccam`, e per ultimo il comando `ccam` stesso.

Se un account è in esecuzione, ccam si rifiuta di procedere: chiudi prima le sue sessioni di Claude Code. Un `/usr/bin/ccam` installato con apt resta al suo posto; rimuovilo dopo con `sudo apt remove ccam`. Resta anche quello installato con Homebrew: `brew uninstall ccam`. Su Windows un programma in esecuzione non può eliminare se stesso, quindi `ccam uninstall` termina stampando il comando `Remove-Item` per `ccam.exe`.
