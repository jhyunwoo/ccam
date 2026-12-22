---
title: "Come funziona ccam"
description: "Come ccam dà a ogni account Claude Code la sua cartella, avvia Claude Code in circa 4 ms, condivide i file tramite link e conosce l'utilizzo di ogni account."
updated: 2026-12-22
order: 3
translation: machine
sourceHash: "d1b119bdb5a0"
---

ccam è un launcher: dà a ogni account la sua cartella di configurazione di Claude Code, avvia Claude Code con quella cartella e poi si fa da parte. Tutto il resto lo fa Claude Code, come sempre. Conoscere i pochi pezzi in gioco ti aiuta a prevedere il comportamento di ccam: quale account usa un comando, cosa condividono gli account, da dove vengono i numeri dell'utilizzo e quando ccam è ancora in esecuzione.

## Un account è una cartella

Claude Code tiene login, impostazioni e cronologia delle conversazioni in una sola cartella, che è `~/.claude` se `CLAUDE_CONFIG_DIR` non ne indica un'altra. Un account di ccam è proprio una cartella del genere: `~/.local/share/ccam/profiles/<name>/` per un account creato da ccam, oppure una cartella che hai registrato dove si trova con `ccam import`, come `~/.claude`. In [Come funziona CLAUDE_CONFIG_DIR](/guides/claude-config-dir) trovi l'elenco di ciò che contiene.

Il login resta dove l'ha messo Claude Code: in `.credentials.json` dentro la cartella oppure, su macOS, nel Portachiavi, sotto il percorso della cartella. ccam non copia né sposta mai un login. `~/.config/ccam/config.toml` elenca gli account, i gruppi e le regole per cartella, ed è l'unico file di configurazione che un avvio legge.

## Avviare Claude Code

Ogni avvio segue gli stessi passaggi, dalla riga di comando fino a Claude Code:

<!-- motion:launch -->

1. ccam legge `config.toml` e trova l'account per nome o per numero. Senza un nome prende l'account della cartella oppure quello predefinito ([Come ccam sceglie un account](/docs/account-selection#starting-without-an-account-name)).
2. Trova l'eseguibile `claude`. ccam ne memorizza il percorso in `~/.local/state/ccam/claude-path`, insieme all'ora di modifica del file e a un hash di `PATH`, così cerca di nuovo in `PATH` solo quando uno dei due cambia. Con `claude_bin` in `config.toml` puoi indicare un percorso tuo (ccam espande `~/`); se non è un file eseguibile, l'avvio si ferma con `claude_bin X is not an executable file. Check claude_bin in config.toml` prima di scrivere qualsiasi cosa. ccam rifiuta un `claude` che in realtà è ccam stesso, perché si richiamerebbe all'infinito.
3. Controlla i link tra la cartella dell'account e i suoi gruppi, con una o due chiamate di sistema per elemento. Se manca un link, ccam lo crea sul momento. Tutto ciò che potrebbe far perdere dati ferma l'avvio e rimanda a `ccam doctor --fix`.
4. Aggiunge i server MCP del gruppo come un unico argomento `--mcp-config=<path>`, prima dei tuoi ([Server MCP condivisi](/features/mcp)).
5. Registra la sessione in `~/.local/state/ccam/locks/profile-<name>/`, così gli altri comandi di ccam sanno che l'account è in esecuzione, e ti avvisa se nella stessa cartella gira già un'altra sessione che condivide la cronologia delle conversazioni di questo account. Se non riesce a registrarla, l'avvio prosegue comunque: `ccam: could not mark the session as running (…); starting Claude Code anyway`. I controlli su quali account sono in esecuzione leggono anche i file che Claude Code tiene nella cartella dell'account, così vedono pure un Claude Code avviato senza ccam: `claude` da solo, un IDE, le sessioni in background.
6. Imposta il titolo del terminale su `claude · <name>`, scrive l'ora dell'avvio in `~/.local/state/ccam/last-used/<name>` e si sostituisce con `claude` tramite `exec`.

Claude Code parte con `CLAUDE_CONFIG_DIR` impostata sulla cartella dell'account e `CCAM_PROFILE` sul nome dell'account. ccam cancella gli eventuali valori ereditati di queste variabili, e anche un `CCAM_RELAY` ereditato. Per una `~/.claude` registrata con `ccam import`, su macOS e Windows imposta anche `CLAUDE_SECURESTORAGE_CONFIG_DIR` a un valore vuoto, così l'account e `claude` da solo usano lo stesso login salvato (nel Portachiavi o in Gestione credenziali).

Dato che si sostituisce con `claude`, ccam non resta in memoria: i tasti che premi, i segnali e il codice di uscita sono quelli di Claude Code, e gli argomenti arrivano a Claude Code esattamente come li hai digitati, mai attraverso una stringa della shell. Windows non ha `exec`, quindi lì ccam avvia `claude.exe` come processo figlio, con lo stesso ambiente, gli stessi argomenti e la stessa console, aspetta che termini ed esce con il suo codice di uscita. Ctrl+C arriva a Claude Code direttamente dalla console, perciò ccam lo ignora mentre aspetta.

Ciò che resta da fare dopo una sessione, come accorgersi di un server MCP che hai aggiunto con `claude mcp add`, ccam lo fa all'avvio successivo.

Una scorciatoia come `ccwork` segue lo stesso percorso. ccam riconosce la scorciatoia dal nome con cui è stato avviato, e `ccam <name>` dal primo argomento; solo un comando di ccam come `ccam usage` passa per il parser completo dei comandi:

<!-- motion:launch-route -->

ccam aggiunge circa 4 ms prima che Claude Code parta, entro un tetto di 10 ms che `scripts/perf-check.sh` fa rispettare. Per vedere quanto dura ogni passaggio, imposta `CCAM_TRACE=1`:

```console
$ CCAM_TRACE=1 ccam --dry-run work >/dev/null
ccam trace: start                 2.830ms (total 2.830ms)
ccam trace: load config           0.397ms (total 3.227ms)
ccam trace: prepare               0.112ms (total 3.339ms)
ccam trace: check links           0.238ms (total 3.578ms)
ccam trace: prelaunch             0.083ms (total 3.661ms)
```

## Condividere tramite i gruppi

Un gruppo condivide tra i suoi account gli elementi che scegli, attraverso un'unica cartella: `~/.local/share/ccam/groups/<group>/`. In ogni account, un elemento condiviso è un link alla copia del gruppo, quindi una modifica fatta in un account compare in tutti. Gli elementi sono i server MCP, `settings.json`, il `CLAUDE.md` globale, le estensioni (agenti, comandi, skill, plugin, stili di output e regole) e la cronologia delle conversazioni. Il tuo primo account crea il gruppo `default`, che condivide tutto tranne la cronologia delle conversazioni.

I file di login `.credentials.json` e `.claude.json` non vengono mai condivisi: ccam collega solo i percorsi di un elenco fisso, e questi due non ne fanno parte. Prima di spostare qualcosa, ccam mostra un piano e conserva un backup di ciò che sostituisce. [Condivisione tra account](/features/share) spiega i gruppi in tutti i dettagli.

## Da dove vengono i numeri dell'utilizzo

`ccam usage` interroga l'endpoint di utilizzo di Anthropic per tutti gli account contemporaneamente, ciascuno con il proprio login, e aspetta al massimo 3 secondi per account. ccam riusa i numeri che hanno meno di 60 secondi. Quando un account non risponde, ccam mostra gli ultimi numeri che ha salvato, compresi quelli che la riga di stato ha salvato mentre lavoravi. Con `usage_source = "claude"` è Claude Code a consultare i numeri, e ccam non invia alcun token.

Quando Claude Code ferma una sessione a un limite di utilizzo, il plugin di ccam registra quale finestra era piena e quando si azzera. Fino ad allora quella finestra conta come 100%, qualunque cosa dicano gli altri numeri, a meno che una consultazione dell'utilizzo fatta 5 minuti o più dopo il limite non mostri di nuovo margine in quella finestra: così ccam non torna a scegliere l'account troppo presto. [L'utilizzo di ogni account](/features/usage) descrive le fonti, la cache e la registrazione del limite.

## Il plugin per Claude Code

Il [plugin di ccam](/docs/install#claude-code-plugin) collega Claude Code a ccam:

- Un hook entra in azione quando un turno si ferma a un limite di utilizzo. Mostra una notifica, registra il limite e annota la conversazione, così `ccam next --continue` riprende proprio quella. Con [`auto_switch`](/features/auto-switch) attivo, avvia anche lo spostamento su un altro account.
- `/ccam:switch` annota la conversazione e chiude il turno, per continuarla con un altro account ([Continuare al limite](/features/next#inside-claude-code)).
- `/ccam:usage` e `/ccam:ext` mostrano dentro Claude Code l'utilizzo e le estensioni di ogni account.
- Una skill spiega a Claude come usare ccam: quale account ha margine, come far eseguire un lavoro a un altro account con [`ccam agent`](/features/agent) e quando non toccare le impostazioni di ccam.

Senza il plugin tutto il resto funziona, ma in una sessione interattiva ccam viene a sapere di un limite solo dai numeri dell'utilizzo; `--fallback` e `ccam agent` continuano invece a leggere il limite dall'output di Claude Code.

## Quando ccam resta in esecuzione

Per impostazione predefinita, mentre lavori non c'è nessun processo di ccam in esecuzione: ccam si sostituisce con Claude Code. Resta in esecuzione solo in questi casi:

- con `relay = true` o `auto_switch = true` (Linux e macOS), accanto a ogni sessione interattiva, per poter continuare la conversazione con un altro account dopo `/ccam:switch` o a un limite ([Relay](/features/next#relay));
- con `--fallback`, che esegue `claude -p` come processo figlio per poter rieseguire il comando con un altro account ([Rieseguire al limite](/features/next#run-again-at-the-limit));
- con `ccam agent`, che esegue `claude -p` con un altro account e stampa la risposta di Claude;
- su Windows, che non ha `exec`, mentre aspetta che Claude Code termini.

## Cosa ccam non fa mai

- Non gira mai in background e non tiene d'occhio il tuo utilizzo. `auto_switch` interviene solo dopo che Claude Code ha fermato una sessione al suo limite.
- Non copia, non condivide e non trasmette mai un login, e non copia mai gli accessi ai server MCP. Rinnova un token di accesso scaduto solo nella dashboard e con `ccam usage --refresh`, e anche allora solo per gli account che non sono in esecuzione. Un login nel Portachiavi di macOS lo rinnova Claude Code, che ccam avvia per un momento.
- Non sposta i file di un account mentre Claude Code è in esecuzione con quell'account: ccam si rifiuta di cambiare i gruppi, rinominare o rimuovere l'account finché non chiudi la sessione.
- Non ha telemetria. Le uniche richieste che fa di sua iniziativa sono le consultazioni dell'utilizzo, ognuna con il login del proprio account, e il controllo che la dashboard fa su GitHub per vedere se c'è una release più recente di ccam.

## I file di ccam

- `~/.config/ccam/config.toml`: account, gruppi, regole per cartella e impostazioni.
- `~/.local/share/ccam/profiles/<name>/`: la cartella di Claude Code di ogni account.
- `~/.local/share/ccam/groups/<group>/`: ciò che condivide ogni gruppo.
- `~/.local/state/ccam/`: cache dell'utilizzo e registrazioni dei limiti, orari di avvio, marcatori di sessione, note per `ccam next --continue` e altri dati di stato.
- `~/.local/state/ccam/claude-home.json`: ciò che ccam ha visto per ultimo di `~/.claude` e `~/.claude.json`, così la dashboard propone solo ciò che è cambiato da allora.
- `~/.local/bin/<shortcut>`: i comandi scorciatoia, che sono link a ccam.

`XDG_CONFIG_HOME`, `XDG_DATA_HOME` e `XDG_STATE_HOME` spostano queste cartelle. Il [riferimento dei comandi](/docs/commands#files) elenca tutti i file.

## Pagine correlate

- [Come ccam sceglie un account](/docs/account-selection)
- [Cambiare account](/features/launch)
- [Condivisione tra account](/features/share)
- [Come funziona CLAUDE_CONFIG_DIR](/guides/claude-config-dir)
