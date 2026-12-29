---
title: "Riferimento dei comandi"
metaTitle: "Riferimento dei comandi di ccam"
description: "Tutti i comandi e le opzioni di ccam, da ccam add e ccam <name> fino a ccam usage, ccam next e ccam doctor."
updated: 2026-12-30
order: 5
translation: machine
sourceHash: "ca733840b25d"
---

Metti `--dry-run` prima di un comando per vedere cosa farebbe senza farlo, per esempio `ccam --dry-run work`. Funziona quando avvii Claude Code (`ccam <name>`, `ccam run`, `ccam next`, `ccam agent`, `ccam attach`, `ccam ccusage`) e con `group`, `migrate`, `folder`, `shortcut`, `pick`, `config`, `update`, `uninstall` e `doctor --fix`. I comandi che si limitano a leggere, come `list`, `usage`, `share` ed `ext`, lo accettano e comunque non cambiano nulla. Tutti gli altri lo rifiutano invece di partire, compreso `group rename`.

<!-- commands -->

## Aggiungere e rimuovere account

- `ccam add` apre la procedura guidata: nome, accesso, gruppi e scorciatoia.
- `ccam add work --group default --group team` aggiunge `work` senza procedura guidata e lo mette in entrambi i gruppi.
- `ccam add side --shortcut ccside` crea anche il comando `ccside`, che avvia `side`.
- `ccam add ci --no-login` crea `ci` senza fare il login, che potrai fare più tardi con `ccam login ci`.
- `ccam add gw --api --base-url https://llm.example.com --auth bearer --key-from env:GW_KEY` aggiunge un account che usa una chiave API invece di un login Claude. ccam legge la chiave a ogni avvio e non la salva mai ([Account con chiave API](/features/api)).
- `ccam add ci --token-from env:CLAUDE_TOKEN_CI` aggiunge un account che accede con un token di `claude setup-token`, letto allo stesso modo a ogni avvio ([Account con setup-token](/features/api#setup-token-accounts)).
- `ccam login --expired` rifà il login, uno dopo l'altro, di tutti gli account il cui login non funziona più, compresi quelli che Claude Code ha cancellato.
- `ccam logout side` disconnette `side` e, se insieme al login se ne andrebbero anche gli accessi ai server MCP, prima chiede conferma.
- `ccam rename work job` rinomina `work` in `job`. Su macOS la cartella mantiene il suo nome, perché il Portachiavi conserva il login sotto il percorso della cartella.
- `ccam remove side` chiede conferma, disconnette un account gestito (uno di cui ccam ha creato la cartella, a differenza di uno registrato con `ccam import`), a meno che un altro account non abbia lo stesso login, e sposta la sua cartella in `~/.local/share/ccam/trash`. Se rimuovi un account importato, ccam lo toglie dai suoi gruppi e lascia nella sua cartella una copia di ogni elemento condiviso.
- `ccam import ~/.claude-old --name old` registra con il nome `old` una cartella che hai già, lasciandola dov'è; ccam non sposta né copia mai un login.

Senza una cartella, `ccam import` cerca `~/.claude` e `~/.claude-*` e chiede conferma per ognuna. ccam segnala con `Skipped <path>: <reason>` una cartella che non riesce a importare, e registra le altre. Se il nome di una cartella è già occupato, importala da sola con `ccam import <folder> --name <name>`.

`ccam rename`, `ccam remove` e i comandi `ccam group` si rifiutano di modificare un account mentre Claude Code è in esecuzione con quell'account, comunque sia stato avviato (sessioni in background comprese): chiudi prima la sessione. Si rifiutano anche finché una modifica dei gruppi è rimasta a metà: ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.

`ccam list --json` stampa ogni account con numero, scorciatoia, email e cartella. L'array `groups` elenca i gruppi dell'account, e l'oggetto `share` associa a ogni elemento (`mcp`, `settings`, `memory`, `extensions`, `history`) il gruppo da cui arriva, oppure `local`.

## Avviare Claude Code

`ccam <name|number> [arguments]` avvia Claude Code con quell'account. ccam non legge gli argomenti che seguono il nome: li passa a `claude` nello stesso ordine, e standard input, codice di uscita e segnali si comportano esattamente come con `claude`. Il `--` dopo il nome è facoltativo.

`ccam` con degli argomenti ma senza nome di account, come `ccam -p "summarise"`, usa l'account impostato per la cartella corrente, altrimenti l'account predefinito:

- `ccam folder work ~/code/company` fa di `work` l'account di `~/code/company` e di tutte le sue sottocartelle.
- `ccam folder` elenca queste cartelle e l'account usato in quella corrente.
- `ccam folder --remove ~/code/company` rimuove la voce di quella cartella.
- `ccam use work` rende `work` l'account predefinito.

`--fallback` prima del nome dell'account, come in `ccam --fallback work -p "fix the tests"`, serve per le esecuzioni con `-p`/`--print`. Quando l'account raggiunge il limite di utilizzo, ccam riesegue lo stesso comando con l'account connesso che ha più margine e stampa solo l'output dell'esecuzione arrivata in fondo. Vedi [Account per cartella](/features/folder) e [Rieseguire al limite](/features/next#run-again-at-the-limit).

`--no-auto-switch` prima del nome dell'account, come in `ccam --no-auto-switch work`, tiene quella sessione sul suo account a un limite di utilizzo, mentre `auto_switch = true` sposta le altre. Vedi [Tenere una sessione sul suo account](/features/auto-switch#keep-one-session-on-its-account).

Una scorciatoia come `ccwork` avvia il suo account allo stesso modo: `ccwork --resume` fa quello che fa `ccam work --resume`. Vedi [Scorciatoie](/docs/commands#shortcuts) più sotto.

## Scorciatoie

- `ccam shortcut work ccwork` crea la scorciatoia `ccwork` per `work`, oppure rinomina quella che ha già.
- `ccam shortcut work` la mostra.
- `ccam shortcut work --remove` la elimina.

Una scorciatoia è un comando a cui dai tu il nome e che avvia Claude Code con un certo account. Come `ccam work`, passa a Claude Code tutti gli argomenti così come sono, quindi `ccwork --resume` e `ccwork -p "hi"` funzionano come ti aspetti. È un link a ccam in `~/.local/bin`.

Le scorciatoie sono facoltative. La procedura guidata di `ccam add` chiede se crearne una, `ccam add <name> --shortcut <command>` la crea senza chiedere, e `ccam list` mostra la scorciatoia di ogni account, oppure `-` se non ne ha.

I nomi usano i caratteri a-z, 0-9, `.`, `-` e `_`. Un nome non può essere un comando di ccam, la scorciatoia di un altro account o il nome di un altro programma nel tuo `PATH`, e nemmeno un file in `~/.local/bin` che ccam non ha creato, come una tua copia o un tuo link di ccam. Se modifichi a mano in `config.toml` una scorciatoia che viola queste regole, che si chiama `claude` o `ccam` o che è assegnata a due account, `config.toml` non si carica più e l'errore indica l'account.

`ccam rename` mantiene il nome della scorciatoia, mentre `ccam remove` elimina la scorciatoia insieme all'account. `ccam shims install` ricrea i link di tutti gli account, per esempio dopo che hai spostato ccam; se un file blocca una scorciatoia, le altre vengono create comunque.

## Utilizzo e cambio di account

- `ccam usage` (o `ccam u`) mostra l'utilizzo su 5 ore e settimanale di tutti gli account. `--watch` lo ridisegna ogni 60 secondi, `--json` lo stampa per gli script e `--source claude` lascia la consultazione a Claude Code, così ccam non invia nessun token. `--usable-first` mette per primi gli account con margine.
- `ccam usage import` recupera l'utilizzo misurato da un altro computer ([Utilizzo da un altro computer](/features/usage#usage-from-another-computer)).
- `ccam tokens` conta i token inviati e ricevuti da ogni account e da ogni prompt nelle ultime 24 ore e quanto sono costati ai prezzi dell'API ([`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens)).
- `ccam next --continue` continua l'ultima conversazione di questa cartella con l'account successivo; con `--brief`, la continua come nuova conversazione a partire da un riassunto dell'ultima.
- `ccam next --auto` avvia l'account con più margine. `--max-usage 80` preferisce gli account sotto l'80%, e `--wait` aspetta un azzeramento quando nessun account ha margine.
- `ccam next -c --auto --dsp` fa entrambe le cose e avvia Claude Code con `--dangerously-skip-permissions`.
- `ccam pick` stampa per uno script l'account con più margine, e `ccam "$(ccam pick)" -p "…"` ci avvia un worker.
- `ccam agent "…"` esegue un'attività con un altro account, come un subagente, e `ccam agent --resume <id> "…"` riprende quell'agente con una nuova richiesta.
- `ccam agents` elenca le sessioni in background di tutti gli account, e `ccam attach 49ec0028` ne apre una, per ID o per nome, con l'account che l'ha avviata.
- `ccam ccusage claude daily` riporta con ccusage i token e i costi di Claude Code su tutti gli account, e `ccam ccusage -a work blocks --active` mostra il blocco di 5 ore in corso di un solo account.

**Posti nei piani Team ed Enterprise.** La scelta automatica dell'account (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, il tasto `n` della dashboard e, una volta attivato, [`auto_switch`](/features/auto-switch)) passa anche da un posto all'altro della stessa organizzazione Claude Team o Enterprise, e questo può violare i termini di Anthropic. Leggi le [domande frequenti](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) e verifica con la tua organizzazione e con Anthropic prima di farci affidamento.

- `next --auto`, `--fallback`, `ccam pick` e `ccam agent` scelgono tutti allo stesso modo ([Come ccam sceglie un account](/docs/account-selection)): prima gli account sotto `auto_max_usage` (`config.toml`, predefinito 100), secondo `auto_strategy` (`headroom`, `expiring`, `expiring-weekly` o `balance`; la scheda Settings della dashboard la imposta), tenendo conto della finestra settimanale del modello indicato con `--model`. Non scelgono mai un account al 100% (una finestra che Claude Code ha segnalato come piena conta come 100% fino all'azzeramento) né un login con chiave API, e restano nell'organizzazione dell'account da cui partono (con `--cross-org` o `cross_org = true` cercano anche fuori). Con `use_priority = true` vengono per primi gli account con il numero `priority` più basso che hanno ancora margine ([Priorità](/docs/account-selection#priority)).
- `--wait` vuole il valore dopo `=` (`--wait=2h`); se lo scrivi con uno spazio viene rifiutato, con un suggerimento. Quando non c'è nessun account da scegliere, questi comandi escono con il codice 75 oppure, con `--wait`, aspettano che il primo account si azzeri.
- `ccam next --continue` porta una conversazione su un altro account anche se i due account non condividono la cronologia: in quel caso Claude Code la copia nel nuovo account. Con `--brief`, invece, il nuovo account inizia una nuova conversazione a partire da un riassunto dell'ultima, che ccam scrive senza usare un modello ([`--brief`](/features/next#brief)).
- A differenza di `ccam <name>`, `ccam next` legge le sue opzioni, quindi quelle di Claude Code vanno dopo `--`; senza, ccam si ferma con `unknown flag`.
- `ccam agent` esegue un'attività con `claude -p` in questa cartella, con un account diverso da quello da cui lo chiami e con la modalità dei permessi e il livello di effort della sessione chiamante, poi stampa l'ultima risposta di Claude. Se quell'account arriva al limite, la conversazione prosegue con un altro ([Subagenti su altri account](/features/agent)). Dentro herdr o l'app Herdr, `--pane` esegue invece l'attività come un Claude Code interattivo in un nuovo pannello o terminale e può usare anche l'account chiamante ([In herdr](/features/agent#in-herdr)).
- Dentro Claude Code, il comando `/ccam:switch [account]` del plugin passa una conversazione a un altro account, e `ccam hook` è ciò che eseguono gli hook del plugin.
- Con `auto_switch = true` in `config.toml` (Linux e macOS; disattivato per impostazione predefinita), l'hook del limite chiude anche una sessione interattiva avviata da ccam e la continua su un altro account con margine, ma solo su uno dello stesso tipo: un altro posto della stessa organizzazione o un altro piano personale ([`auto_switch`](/features/auto-switch)).

Vedi [Continuare al limite](/features/next), [Scegliere un account per gli script](/features/pick), [Subagenti su altri account](/features/agent) e [Sessioni in background di ogni account](/features/agents).

## Impostazioni

- `ccam config` elenca tutte le impostazioni con il loro valore, e `ccam config --help` spiega ognuna.
- `ccam config set auto_max_usage 80` cambia un'impostazione, dopo aver controllato il valore.
- `ccam config set work.auto false` esclude `work` dalle scelte automatiche; `ccam work` lo avvia comunque.
- `ccam config set work.slot 1` cambia il numero di `work`. Se il numero è già in uso, i due vengono scambiati.
- `ccam config unset auto_max_usage` riporta un'impostazione al valore predefinito.

Le impostazioni di un singolo account si scrivono `<account>.<setting>`: `auto`, `max_usage`, `priority` e `slot`. `ccam config get <setting>` stampa un solo valore per uno script, e `ccam config path` stampa dove si trova `config.toml`. Cosa fanno le impostazioni per le scelte automatiche è spiegato in [Come ccam sceglie un account](/docs/account-selection#settings).

## Barra dei menu e Claude Desktop

- `ccam menubar install` mette l'utilizzo di tutti gli account nella barra dei menu di macOS, tramite [SwiftBar](https://github.com/swiftbar/SwiftBar) (`brew install swiftbar`). Dal menu puoi anche aprire Claude Code con un account, impostare l'account predefinito e disattivare o riattivare le scelte automatiche per un account. `ccam menubar uninstall` lo rimuove.
- `ccam desktop work` apre una finestra di Claude Desktop per `work`, accanto a quella normale e a quelle degli altri account. `ccam desktop` elenca le finestre, e `ccam desktop work --delete` elimina la cartella di una.

`ccam desktop` è sperimentale e funziona su macOS e Windows. Ogni finestra è l'app installata, avviata su una cartella di dati propria con `--user-data-dir`. Anthropic non documenta quell'opzione per Claude Desktop, quindi una versione futura potrebbe non accettarla più. Accedi una volta in ogni finestra: ccam non copia nessun login e non controlla con quale account accedi. Il tuo Claude Desktop normale e i suoi dati non vengono né letti né modificati. Su Windows l'app deve essere installata per utente, e una finestra chiusa continua a girare finché non scegli **File**, poi **Exit**.

## Condivisione

- `ccam group` elenca i gruppi, cosa condivide ognuno e i suoi account.
- `ccam group add team --items history --members work,side` crea il gruppo `team`, che condivide la cronologia delle conversazioni tra `work` e `side`.
- `ccam group set default --add history` fa sì che tutti gli account di `default` inizino a condividere la cronologia.
- `ccam group join team personal` mette `personal` in `team`.
- `ccam group leave team side --fresh` toglie `side` da `team`; con `--fresh` l'account riparte senza gli elementi del gruppo, invece che con una loro copia.
- `ccam share work` mostra cosa condivide `work` e tramite quale gruppo.

Un gruppo condivide degli elementi tra i suoi account. Un account può stare in più gruppi, ma ogni elemento arriva da un solo gruppo. Vedi [Condivisione tra account](/features/share).

## Copiare una configurazione esistente

- `ccam migrate` copia `~/.claude` nel gruppo `default`.
- `ccam --dry-run migrate` mostra il piano e non copia nulla.
- `ccam migrate ~/.claude-work --group work --settings --mcp` copia nel gruppo `work` solo `settings.json` e i server MCP di `~/.claude-work`.
- `ccam migrate --history --yes` copia solo la cronologia delle conversazioni, senza chiedere.

`ccam migrate` copia `settings.json`, `CLAUDE.md`, le estensioni e i server MCP utente da una cartella di Claude Code in un gruppo, così li riceve ogni account che condivide quegli elementi. La cartella di partenza viene solo letta.

- `--settings`, `--memory`, `--extensions`, `--mcp` e `--history` copiano solo gli elementi indicati. Senza queste opzioni, in un terminale scegli da una checklist in cui è già spuntato tutto tranne la cronologia delle conversazioni; altrove ccam copia tutto tranne la cronologia.
- `--mcp` funziona anche quando `~/.claude` è vuota o non esiste, ma `~/.claude.json` contiene dei server.
- `-g` o `--group` sceglie il gruppo.
- `-y` o `--yes` copia senza chiedere e, se un file è diverso, tiene la copia del gruppo.

Gli accessi ai server MCP non vengono copiati, perché un accesso copiato disconnette chi lo usa già; il piano indica gli account che devono accedere con `/mcp`. Vedi [Copiare una configurazione esistente](/features/migrate).

## Server MCP

- `ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code` aggiunge per tutti gli account del gruppo un server che esegue un comando.
- `ccam mcp add docs --url https://mcp.example.com/mcp --header "Authorization: Bearer $TOKEN"` aggiunge un server remoto, con un'intestazione inviata a ogni richiesta.
- `ccam mcp add-json db '{"type":"stdio","command":"db-mcp"}'` aggiunge un server a partire dal JSON che accetta `claude mcp add-json`.
- `ccam mcp list` elenca i server di ogni gruppo e quelli presenti in un solo account.
- `ccam mcp import work gh` sposta nel gruppo dell'account il server `gh`, che ha solo `work`.
- `ccam mcp remove fs` toglie un server dal gruppo.

`ccam mcp import <account>` sposta nel suo gruppo i server presenti solo in quell'account, compresi quelli che ha per una sola cartella (aggiunti con un semplice `claude mcp add`), che da quel momento si caricano in tutte le cartelle. Se nel gruppo il nome di un server è già usato per una definizione diversa, ccam salta quel server; aggiungi `--force` per sostituire la copia del gruppo, di cui ccam fa prima un backup.

## Manutenzione

- `ccam doctor` controlla la configurazione di ccam senza cambiare nulla; `ccam doctor --fix` ripara ciò che si può riparare in sicurezza, con dei backup ([Controllare e riparare](/features/doctor)).
- `ccam statusline install` mette il nome dell'account e il suo utilizzo nella riga di stato di Claude Code.
- `ccam ext` mostra skill, comandi, server MCP e hook di ogni account, e i problemi che ne impediscono il caricamento.
- `ccam shims install` ricrea i link delle scorciatoie.
- `ccam update` installa l'ultima release di ccam, mentre `ccam update --check` dice solo se ne esiste una più recente.
- `ccam uninstall` rimuove tutti gli account, le cartelle di ccam e ccam stesso.
- `ccam version`, `ccam -v` e `ccam --version` stampano la versione.
- `ccam completion bash` stampa uno script di completamento per bash; `zsh`, `fish` e `powershell` funzionano allo stesso modo.

Prima di sostituire ccam, `ccam update` verifica il checksum SHA-256 della release, e con `--version v0.2.0` installa una release specifica. Una copia di ccam installata dal pacchetto `.deb` si aggiorna invece con apt. Vedi [Aggiornamento](/docs/install#update).

`ccam uninstall` elenca cosa rimuove e chiede prima conferma: tutti gli account (come fa `ccam remove`), i comandi scorciatoia, le cartelle di ccam e il comando `ccam`. Una cartella importata resta dov'è. Vedi [Disinstallazione](/docs/install#uninstall).

## File

| Percorso | Contenuto |
| --- | --- |
| `~/.config/ccam/config.toml` | Account, gruppi e impostazioni (`theme`, `usage_source`, `relay`, `auto_switch`, `cross_org` …). Le impostazioni vanno in cima, sopra il primo `[[group]]`, `[[profile]]` o `[[folder]]`: un'impostazione scritta sotto una tabella appartiene a quella tabella, quindi ccam lo segnala a ogni avvio e in `ccam doctor`, e i comandi che salvano la configurazione si rifiutano di procedere finché non la sposti. Quando ccam salva il file, conserva i commenti sopra e dopo impostazioni, tabelle e account, anche quelli di un account o di un gruppo che rinomini; quelli di un account che rimuovi vengono eliminati, così come i commenti dentro un valore che si estende su più righe |
| `~/.local/share/ccam/profiles/<name>/` | La `CLAUDE_CONFIG_DIR` di ogni account |
| `~/.local/share/ccam/desktop/<name>/` | La cartella di dati della finestra di Claude Desktop di ogni account |
| `~/.local/share/ccam/groups/<group>/` | Impostazioni, server MCP, estensioni e cronologia condivisi |
| `~/.local/state/ccam/` | Cache dell'utilizzo, registrazioni dei limiti, lock, note e altro stato (vedi l'elenco sotto la tabella) |
| `~/.local/bin/<shortcut>` | Comandi scorciatoia come `ccwork`, cioè link a ccam |

La cartella di stato contiene:

- la cache dell'utilizzo e le registrazioni dei limiti (`usage/<name>.json`, `usage/<name>.limit.json`);
- l'ora dell'ultimo uso di ogni account;
- i marcatori di sessione e i lock (`locks/`);
- le scorciatoie create da ccam (`shortcuts.json`);
- una modifica dei gruppi non ancora completata (`group-change.json`);
- ciò che `~/.claude` e `~/.claude.json` contenevano l'ultima volta che ccam ha guardato, così la dashboard propone solo ciò che è cambiato da allora (`claude-home.json`);
- le note lasciate da `/ccam:switch` e dall'hook del limite (`handoff/<account>/<session>.json`);
- quando `ccam pick`, `ccam agent` o `auto_switch` hanno scelto ogni account per l'ultima volta (`picks/<name>`; una scelta conta per 2 minuti);
- quando una conversazione è passata a un altro account, e a quale, conservato per 180 giorni (`moves/<session id>`);
- i token di ogni ora che mostra la [scheda Tokens](/features/dashboard#the-tokens-tab) della dashboard (`token-hours.json`);
- i riassunti di `--brief`, conservati per 7 giorni (`brief/<session>.md`);
- le conversazioni eseguite da `ccam agent`, conservate per 30 giorni (`agent/<session id>.json`).

Impostando `XDG_CONFIG_HOME`, `XDG_DATA_HOME` o `XDG_STATE_HOME` cambi la posizione di queste cartelle. Su Windows, `~` è `%USERPROFILE%` e le scorciatoie sono `<shortcut>.exe`.
