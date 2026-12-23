---
title: "Cambiare account"
description: "Avvia Claude Code con qualsiasi account tramite ccam <name>, il suo numero, una scorciatoia come ccwork o la dashboard. Gli argomenti vanno a claude invariati."
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

Per cambiare account, avvii Claude Code con l'account che ti serve: `ccam work`, `ccam 2`, una scorciatoia come `ccwork` oppure la dashboard. Tutto ciò che segue il nome arriva a `claude` invariato, quindi puoi usare ccam ovunque scriveresti `claude`: in un terminale, in uno script o con un input passato tramite pipe. Una sessione resta sul suo account finché non termina; per portare una conversazione su un altro account, vedi [Continuare al limite](/features/next).

## Utilizzo

### Avviare un account

```sh
ccam work
ccam 2
ccam run work
```

`ccam work` avvia Claude Code con l'account `work`, e `ccam 2` avvia l'account che ha il numero 2 in `ccam list`. `ccam run work` è la forma estesa di `ccam work`; `ccam run` senza nome avvia l'account della cartella o quello predefinito ([sotto](#without-an-account-name)). Un account non può chiamarsi come un comando di ccam, per esempio `add`, `list`, `run` o `usage`, quindi `ccam <word>` non è mai ambiguo.

### Passare argomenti a Claude Code

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

ccam non legge gli argomenti che seguono il nome dell'account: li passa a `claude` nello stesso ordine. Così `ccam work --resume` esegue `claude --resume` con l'account `work`, e `ccam work --help` mostra l'aiuto di Claude Code. Un `--` dopo il nome è facoltativo. Standard input, codice di uscita e segnali si comportano come con `claude`, quindi puoi passare un input tramite pipe e usare il comando negli script.

ccam legge le proprie opzioni solo prima del nome dell'account: `--dry-run` e `--fallback` (descritte più sotto), `--no-auto-switch`, che [tiene la sessione sul suo account](/features/auto-switch#keep-one-session-on-its-account) quando `auto_switch` è attivo, `-v` o `--version` come primo argomento, che stampa `ccam <version>`, e `-h` o `--help`, che mostra l'aiuto di ccam, come `ccam --help` o `ccam run --help`. Dopo il nome, ogni argomento appartiene a Claude Code, compresi `--dry-run` e `--help`.

### Comandi scorciatoia

Una scorciatoia è un comando dedicato a un solo account, come `ccwork` per `work`. `ccam add` propone di crearne una, e `ccam shortcut` ne aggiunge una in un secondo momento:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Da lì in poi `ccwork --resume` fa la stessa cosa di `ccam work --resume`. [Comandi scorciatoia](/features/shortcuts) spiega come rinominarle, come rimuoverle e come funzionano su Windows.

### La dashboard

`ccam` senza argomenti apre la [dashboard](/features/dashboard) quando standard input e standard output sono un terminale; altrimenti stampa `ccam list`. Spostati su un account (con le frecce o digitandone il numero) e premi `Enter` per avviarlo; `n` avvia l'account con più margine e `o` propone `--continue`, `--resume` o altri argomenti. La dashboard si chiude prima che parta Claude Code, così il terminale è già tornato com'era.

### Senza nome di account

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

Quando il primo argomento inizia con `-` e non è un'opzione di ccam, ccam sceglie l'account al posto tuo e passa tutti gli argomenti a Claude Code. Usa l'account impostato per la cartella corrente con [`ccam folder`](/features/folder), altrimenti l'account predefinito: quello impostato con `ccam use` oppure, se non ne hai impostato uno, l'account con il numero più basso ([dettagli](/docs/account-selection#starting-without-an-account-name)).

`ccam use work` rende `work` l'account predefinito. `ccam folder work ~/code/company` fa di `work` l'account di quella cartella e di tutte le sue sottocartelle, qualunque sia l'account predefinito.

### Anteprima di un avvio

```sh
ccam --dry-run work -p "fix the tests"
```

`--dry-run` stampa il comando che ccam eseguirebbe ed esce senza avviare Claude Code. Funziona nelle forme `ccam --dry-run work`, `ccam run --dry-run work` e `ccam --dry-run` (per l'account della cartella o quello predefinito), e `--dry-run` e `--fallback` possono comparire in qualsiasi ordine.

Il dry run stampa una sola riga, che potresti incollare in una shell o, su Windows, in PowerShell. La riga comincia con ciò che l'avvio cambia nell'ambiente: sempre `CLAUDE_CONFIG_DIR` e `CCAM_PROFILE`, `env -u <name>` per ogni variabile che toglie (come un `CCAM_RELAY` ereditato) e, per un [account con chiave API](/features/api), l'endpoint, il modello e la provenienza della chiave (`ANTHROPIC_API_KEY="$WORK_KEY"`), mai la chiave stessa:

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

Al termine, la riga per PowerShell ripristina le variabili com'erano, come fa `VAR=x cmd` in una shell, e passa a Claude Code la sua riga di comando tramite `Start-Process`, così Windows PowerShell 5.1 e PowerShell 7 la eseguono allo stesso modo. Quando un avvio imposta una variabile a un valore vuoto, sotto compare una riga `#`: avvisa che PowerShell prima della 7.5, in quel caso, rimuove la variabile invece di lasciarla vuota. Per un `claude.cmd` installato da npm, la riga esegue lo stesso comando `cmd.exe` che userebbe l'avvio ([sotto](#safety-and-edge-cases)), e un argomento che l'avvio lì rifiuterebbe fa fallire anche il dry run.

### Rieseguire al limite

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback` serve per le esecuzioni con `-p` e `--print`. Quando l'account raggiunge il limite di utilizzo, ccam riesegue lo stesso comando con l'account che ha più margine tra quelli connessi, e restituisce solo l'output dell'esecuzione portata a termine ([come decide](/features/next#run-again-at-the-limit)). Senza `-p`, ccam si ferma e suggerisce `ccam next --auto --continue`.

## Come funziona

Un avvio aggiunge circa 4 ms prima che parta Claude Code. ccam legge `~/.config/ccam/config.toml`, trova l'account, controlla i link tra la cartella dell'account e i suoi gruppi, aggiunge i server MCP del gruppo, registra la sessione e si sostituisce con `claude`, con `CLAUDE_CONFIG_DIR` impostata sulla cartella dell'account e `CCAM_PROFILE` sul suo nome. Di ccam non resta in esecuzione nulla, a meno che tu non attivi `relay` o [`auto_switch`](/features/auto-switch). [Come funziona ccam](/docs/how-it-works#starting-claude-code) descrive i passaggi uno per uno.

### Remote Control

`ccam work rc` (o `ccam work remote-control`) avvia Remote Control di Claude Code con l'account `work`. Le sessioni di Remote Control leggono i server MCP solo dal `.claude.json` dell'account, quindi, se l'account condivide dei server MCP, ccam propone prima di copiarli lì ([Usare Remote Control con ccam](/guides/remote-control)).

## Sicurezza e casi limite

- Se nella shell è impostata `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` o `ANTHROPIC_AUTH_TOKEN`, Claude Code potrebbe usare quella chiave o quel token al posto del login dell'account, quindi ccam ti avvisa sullo standard error prima dell'avvio (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`). Si limita a leggere le variabili; un [account con chiave API](/features/api), invece, le cancella.
- Con un nome o un numero sconosciuto, ccam si ferma con `no account "<name>"` e rimanda a `ccam list`. Se non c'è nessun account, ti chiede di aggiungerne uno con `ccam add <name>`.
- Se un percorso condiviso è diventato un file normale o punta al posto sbagliato, ccam si ferma con `stopped because of share link problems:`, elenca i problemi e ti chiede di eseguire `ccam doctor --fix`. Durante l'avvio non sposta dati.
- Se nella stessa cartella è in esecuzione un'altra sessione di Claude Code che condivide con questo account la cronologia delle conversazioni (stesso gruppo), ccam avvisa che la cronologia potrebbe mescolarsi e chiede `Run anyway? [y/N]`. Per confrontare le cartelle, ccam risolve i link simbolici. Senza un terminale (uno standard input da `/dev/null` conta come nessun terminale), o da un job in background, mostra l'avviso e prosegue. Una nuova esecuzione `-p` apre una conversazione tutta sua e non riceve l'avviso; `--version`, `--help` e i sottocomandi che non aprono una conversazione, come `mcp`, `auth` o `plugin`, non vengono controllati affatto.
- `--dry-run` salta la sincronizzazione MCP, l'avviso sui nuovi server, la nota su `mcp list`, il controllo della cronologia, il marcatore di sessione, il titolo e l'ora dell'ultimo uso, e non chiama exec. Controlla comunque i link di condivisione e crea un link mancante, come farebbe un avvio normale.
- Se `work` è già in esecuzione, `ccam work rc` non tocca `.claude.json`, lo segnala e avvia Remote Control senza i server del gruppo; per copiarli, rieseguilo quando la sessione è terminata. Con `--dry-run` stampa il messaggio, ma non chiede nulla e non copia nulla.
- Con `mcp_strategy = "sync"`, se la sincronizzazione non riesce, ccam stampa `ccam: MCP sync failed (launching anyway): …` e Claude Code parte con i server che aveva già.
- Su Windows, un `claude.cmd` installato da npm viene eseguito in `cmd.exe` con il percorso completo e ogni argomento tra virgolette, così `cmd.exe` non interpreta nessun argomento come sintassi propria (`&`, `%PATH%`). Un argomento che contiene un a capo non si può passare in questo modo: ccam lo rifiuta e consiglia di installare la versione nativa di Claude Code.

## Pagine correlate

- [Comandi scorciatoia](/features/shortcuts)
- [Account per cartella](/features/folder)
- [La dashboard](/features/dashboard)
- [Come funziona ccam](/docs/how-it-works)
- [Usare Remote Control con ccam](/guides/remote-control)
- [Riferimento dei comandi](/docs/commands)
