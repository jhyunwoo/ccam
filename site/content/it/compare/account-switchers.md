---
title: "Cambiare account Claude Code: ccam e le alternative"
description: "Come si confronta ccam con claude-swap, CCS, clausona, clauth, CAAM, cux e altri strumenti per cambiare account Claude Code, e quale approccio scegliere."
updated: 2026-12-22
order: 2
translation: machine
sourceHash: "a67314a8758c"
---

Gli strumenti per cambiare account Claude Code seguono uno di due approcci. La maggior parte scambia il login dentro l'unica cartella `~/.claude`, quindi è attivo un solo account alla volta. Altri, tra cui ccam, danno a ogni account una cartella tutta sua con `CLAUDE_CONFIG_DIR`, così ogni account resta connesso e puoi usarne diversi contemporaneamente. ccam in più condivide impostazioni e server MCP, e continua una conversazione nella cartella di un altro account.

## Scambiare un login o usare cartelle separate?

**Scambiare il login** mantiene un unico insieme di impostazioni, server MCP e cronologia, perché la cartella è una sola. Il cambio è rapido, e una sessione in corso può passare al nuovo login. Però è attivo un solo account alla volta, per tutti i terminali e gli editor insieme.

Per fare lo scambio, lo strumento conserva una copia del login di ogni altro account e la rimette al suo posto quando serve. Claude Code sostituisce il refresh token di un login ogni volta che lo rinnova, quindi ogni copia salvata va tenuta allineata con le sessioni in esecuzione. Account disconnessi, o che dopo un cambio chiedono di nuovo `/login`, sono tra i problemi che questi progetti correggono più spesso.

**Le cartelle separate** sono il metodo che [descrive la documentazione di Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Ogni account resta connesso, e puoi tenere aperte una sessione di lavoro e una personale una accanto all'altra. Ogni login resta nella sua cartella, dove Claude Code lo rinnova come al solito. Il prezzo da pagare è che ogni cartella parte con impostazioni, server MCP e cronologia propri, a meno che uno strumento non li condivida.

## Gli strumenti a confronto

Informazioni tratte dalla documentazione e dal codice sorgente di ciascun progetto il 20 ottobre 2026 (clausona: v0.12.0-beta). "Non documentato" significa che il progetto non lo dice, non che la funzione manchi.

| Strumento | Approccio | Più account insieme | Utilizzo su 5 ore e settimanale | Quando si raggiunge un limite | Piattaforme |
| --- | --- | --- | --- | --- | --- |
| ccam | Cartelle separate | Sì | Sì, `ccam usage` | Una notifica nella sessione; `ccam next --auto --continue` o `/ccam:switch` sposta la conversazione sull'account con più margine, con o senza cronologia condivisa; `auto_switch`, se lo attivi (Linux, macOS), la sposta da solo; `ccam --fallback` riesegue i job `-p`; `ccam pick` distribuisce i worker | Linux, macOS, Windows |
| [claude-swap](https://github.com/realiti4/claude-swap) | Scambia il login; cartelle separate con `cswap run` | Sì, con `cswap run` | Sì | `cswap auto` cambia il login a una soglia, e la sessione in corso continua | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Cartelle separate | Sì | In parte | I pool di account passano le richieste all'account successivo tramite un proxy locale | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Cartelle separate | Sì | Sì | Le route scelgono un account con quota residua prima di ogni esecuzione, possono aspettare un azzeramento e assegnano account diversi ai worker | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Scambia il login; cartelle separate con `clauth start` | Sì, con `clauth start` | Sì | Passa all'account successivo di una catena di riserva | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Scambia il login, oppure profili isolati | Sì, con i profili isolati | Sì | `caam run` riprova i comandi non interattivi su un altro account | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Scambia il login e fa da wrapper a `claude` | No, un solo account attivo | Sì | Scambia il login e riprende la stessa conversazione | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Scambia il login | No | Sì | Cambio facoltativo a una soglia | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Scambia il login | No | Sì | Cambio facoltativo al 100% | macOS |

ccswap è un fork di claude-swap che gestisce anche i login di Codex. Anche [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) e [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) danno a ogni account una cartella sua. Diversi di questi strumenti gestiscono anche altri agenti di programmazione, come Codex o Gemini.

## Come sono fatti

| Strumento | Scritto in | Mentre Claude Code è in esecuzione | Copia i login da un posto all'altro | Cosa possono condividere gli account |
| --- | --- | --- | --- | --- |
| ccam | Go, un solo binario statico | Nulla, per impostazione predefinita: ccam si sostituisce con `claude` (su Windows, dove non si può, aspetta che Claude Code esca); con `relay` o `auto_switch` attivi, ccam resta in esecuzione accanto alle sessioni interattive | No | Gruppi: ognuno indica gli elementi che condivide e i suoi account; un account può stare in più gruppi |
| claude-swap | Python 3.12+, installato con uv o pipx | Nulla con `cswap run`; `cswap auto` e l'app nella barra dei menu restano in esecuzione | Sì, quando scambia il login | Con `cswap run`: impostazioni, `CLAUDE.md` ed estensioni insieme, cronologia facoltativa; server MCP copiati a ogni avvio |
| CCS | Node.js 18+ o Bun | CCS resta come processo padre; i pool aggiungono un proxy locale | No per le cartelle dei suoi account; i pool hanno login propri | Condiviso o locale, account per account; cronologia nei gruppi di contesto; server MCP copiati |
| clausona | TypeScript, Node.js 20+ | `claude` da solo passa per una funzione della shell; `clausona run` tiene Node come processo padre; un processo Node in background dopo ogni uscita | No, ma rinnova da sé i token degli account inattivi per leggerne l'utilizzo | Tutto tranne i file specifici di ogni account, da un account principale; cronologia facoltativa; i server aggiunti con `claude mcp add` non vengono condivisi |
| clauth | Rust | clauth resta come processo padre | Sì, quando scambia il login | Tutta la cartella `~/.claude`, oppure niente |
| CAAM | Go | Dipende dalla modalità; un daemon facoltativo | Sì, nella modalità vault | Stabilito dalla modalità; server MCP copiati a ogni avvio |
| cux | Go | Un wrapper resta attorno a `claude` | Sì | Tutto: una sola cartella |
| CCSwitcher, Claude Switcher | App per macOS (Swift, Python) | L'app nella barra dei menu | Sì | Tutto: una sola cartella |

## I punti di forza di ccam

### I login restano dove li ha messi Claude Code

ccam non copia mai un login Claude da un posto all'altro. Il login di ogni account resta nella sua cartella, o su macOS nell'elemento del Portachiavi di quella cartella, ed è Claude Code a rinnovarlo. Non esiste nessuna copia salvata che possa disallinearsi. Una `~/.claude` esistente registrata con `ccam import` mantiene l'elemento del Portachiavi che usa `claude` da solo, quindi resta connessa in entrambi i casi.

ccam rinnova un token scaduto solo nella dashboard e con `ccam usage --refresh`. Per un login nel Portachiavi di macOS, avvia Claude Code per un momento e gli fa rinnovare il token. Ogni altro login lo rinnova da sé: prima prende un lock, e si rifiuta di procedere mentre l'account è in esecuzione, comunque sia stato avviato Claude Code (sessioni in background e relativo daemon compresi), e mentre Claude Code stesso sta rinnovando quel login: così non ruota mai un token sotto una sessione attiva.

### Per impostazione predefinita, tra te e Claude Code non c'è nulla

ccam legge un file, controlla i suoi link e si sostituisce con `claude` (`exec`). Per impostazione predefinita, mentre lavori non c'è nessun processo ccam, wrapper, proxy o daemon: standard input, segnali e codice di uscita appartengono a Claude Code, e le sue richieste vanno direttamente ad Anthropic. Windows non può sostituire un processo, quindi lì ccam avvia Claude Code nella stessa console e ne aspetta il codice di uscita, senza fare nient'altro. Con `relay = true` o `auto_switch = true`, ccam resta in esecuzione allo stesso modo accanto alle sessioni interattive, così può continuare una conversazione su un altro account; anche in questo caso le richieste di Claude Code vanno direttamente ad Anthropic.

Avviare un account in questo modo aggiunge circa 4 ms, meno di 6 ms al 95° percentile, con un picco di memoria di 8 MB ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) con hyperfine, 300 esecuzioni). Sullo stesso portatile, il solo avvio dell'interprete Python richiede 13 ms e quello di Node.js 31 ms, prima ancora che un programma faccia qualcosa.

### I gruppi decidono cosa si condivide

Server MCP, `settings.json`, `CLAUDE.md`, estensioni (agenti, comandi, skill, plugin) e cronologia delle conversazioni sono cinque elementi distinti. Un gruppo indica gli elementi che condivide e gli account che ne fanno parte: così due account di lavoro possono condividere la cronologia in un gruppo `work` mentre un account personale tiene la sua, e tutti e tre usano gli stessi server MCP tramite `default`. `ccam group set work --add memory` aggiorna tutti gli account del gruppo con un solo piano; la [dashboard](/features/dashboard) fa lo stesso con delle caselle di spunta e mostra in grigio un elemento che un account riceve già da un altro gruppo.

- ccam passa i server MCP con `--mcp-config` all'avvio, quindi per impostazione predefinita un avvio non tocca mai `.claude.json`, il file che Claude Code riscrive mentre è in esecuzione. ccam ci scrive solo nei passaggi che lo dichiarano, sotto il lock di Claude Code e con un backup: per Remote Control dopo averlo chiesto, quando un account smette o ricomincia a condividere i server MCP, e per `ccam mcp import`. `ccam mcp add` aggiunge un server una sola volta per tutto il gruppo.
- Gli altri elementi sono link alla cartella del gruppo, quindi una modifica fatta in un account compare subito negli altri. All'avvio non si copia nulla.
- Login, `.claude.json` e stato di esecuzione non vengono mai condivisi.

### Ogni modifica si vede prima e ha un backup

`ccam group` e `ccam migrate` stampano un piano e chiedono conferma prima di spostare qualsiasi cosa. Quando un file è diverso tra un account e il suo gruppo, scegli tu: tenere quello del gruppo, usare il tuo o unire il JSON; dentro le cartelle resta la copia del gruppo, e il piano indica i file diversi. Gli originali finiscono in `.ccam-backup/<time>/`, un account rimosso viene disconnesso e la sua cartella va in un cestino, e ccam sostituisce i file con una sola rinomina, così una scrittura interrotta lascia il file vecchio. `--dry-run` mostra cosa farebbero avvio, condivisione, migrazione, scorciatoie, aggiornamenti e riparazioni. `ccam doctor --fix` ripara link e permessi danneggiati.

### La stessa conversazione sull'account successivo

`ccam next --auto --continue` chiede l'utilizzo a tutti gli account insieme, apre quello con più margine e continua la conversazione. Con la cronologia condivisa è la stessa conversazione; senza, Claude Code la copia nel nuovo account (`--resume <file> --fork-session`) e ccam ti dice quanti token rilegge la prima risposta.

Quando un limite ferma una sessione, l'hook del plugin di ccam mostra una notifica, e `/ccam:switch` passa la conversazione a un altro account. Per impostazione predefinita sei tu a decidere quando cambiare. Con `auto_switch` attivo (Linux, macOS), ccam sposta la sessione da solo, ma solo dopo che Claude Code l'ha fermata a un limite, e solo su un account dello stesso tipo di quello che lascia: un altro posto della stessa organizzazione o un altro piano personale ([dettagli](/features/auto-switch)).

Nulla tiene d'occhio il tuo utilizzo in background, e per impostazione predefinita le scelte automatiche non portano mai il lavoro fuori da un'organizzazione Team o Enterprise, né dentro: una conversazione aziendale non finisce mai per sbaglio su un account privato. La riga di stato suggerisce il comando quando un account arriva al 90%.

Gli script non possono aspettarti, quindi `ccam --fallback work -p "…"` cambia account al posto loro: quando l'account raggiunge il limite, ccam riesegue lo stesso comando con l'account che ha più margine e stampa solo l'output dell'esecuzione arrivata in fondo. Un errore che non sia un limite di utilizzo passa così com'è. Per i worker in parallelo, `ccam pick` assegna a ognuno un account diverso con margine, ed entrambi i comandi escono con il codice 75 quando nessun account ha più margine.

### L'account giusto in ogni cartella

Con `ccam folder work ~/code/company`, ogni avvio senza nome di account dentro quella cartella usa `work`, mentre il resto dei tuoi progetti continua a usare l'account predefinito. L'impostazione sta nello stesso `config.toml` che ccam legge a ogni avvio, quindi non costa tempo.

### Un solo binario, download verificati

ccam è un binario statico di circa 10 MB, senza runtime da installare, per Linux, macOS e Windows. Gli script di installazione (`install.sh`, `install.ps1`) e `ccam update` verificano ogni download con i checksum SHA-256 della release, e ccam non si aggiorna mai senza chiedere. Non ha telemetria: le uniche richieste che fa sono le consultazioni dell'utilizzo dei tuoi account presso Anthropic (in parallelo, con un timeout di 3 secondi e una cache di 60 secondi), il controllo su GitHub di una release più recente quando si apre la dashboard e i download che chiedi tu. Con `usage_source = "claude"`, anche le consultazioni passano da Claude Code, e ccam non invia nessun token.

## Dove gli altri strumenti fanno di più

- claude-swap, clauth, cux, CAAM e CCSwitcher possono cambiare da soli l'account di una sessione interattiva in corso quando un account supera una soglia di utilizzo. ccam cambia account per le esecuzioni `-p` con `--fallback`, e sposta da solo una sessione interattiva solo con `auto_switch` attivo (Linux, macOS) e solo dopo che Claude Code l'ha fermata a un limite; altrimenti la sposti tu, con una notifica al limite e `/ccam:switch`.
- Su Windows senza Modalità sviluppatore, ccam condivide le cartelle ma non i singoli file come `settings.json` (in quel caso il primo `ccam add` condivide solo server MCP ed estensioni); claude-swap e CCS invece li copiano.
- CCSwitcher, Claude Switcher e claude-swap mostrano l'utilizzo nella barra dei menu di macOS.
- CCS, clausona, CAAM, clauth, ccswap e Claude Switcher gestiscono anche Codex e altri agenti di programmazione.
- clausona inoltre attiva e disattiva le estensioni account per account (`ccam ext` di ccam si limita a mostrarle), calcola da sé il costo locale dei token (ccam lo lascia a [ccusage](https://ccusage.com): `ccam ccusage`) e include plugin per Claude Code che gestiscono flotte di worker in tmux e in altri terminali.
- CAAM, CCSwitcher e Claude Switcher si installano con Homebrew, e clauth e CAAM firmano i checksum delle loro release. ccam si installa con il suo script, con un `.deb` o con `go install`, e verifica i checksum senza firma.

## Quale scegliere?

Scegli uno strumento che scambia il login se usi un account alla volta, o se vuoi che una sessione in corso cambi account senza riavviarsi, anche prima di arrivare al limite. Scegli ccam se vuoi più account in parallelo, un'unica configurazione condivisa, la stessa conversazione sull'account successivo e, per impostazione predefinita, niente in esecuzione accanto a Claude Code, su Linux, macOS o Windows. Se non ti serve condividere nulla, bastano [i semplici alias della shell](/compare/aliases).

Se puoi usare più di un account dipende dai termini che valgono per ciascuno. Leggili prima di iniziare.

**Posti nei piani Team ed Enterprise.** La scelta automatica dell'account (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, il tasto `n` della dashboard e, una volta attivato, [`auto_switch`](/features/auto-switch)) passa anche da un posto all'altro della stessa organizzazione Claude Team o Enterprise, e questo può violare i termini di Anthropic. Leggi le [domande frequenti](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) e verifica con la tua organizzazione e con Anthropic prima di farci affidamento.
