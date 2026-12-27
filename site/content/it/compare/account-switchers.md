---
title: "Cambiare account Claude Code: ccam e le alternative"
description: "ccam a confronto con Paradev, claude-swap, CCS, clausona, clauth, CAAM, cux e altri strumenti per cambiare account Claude Code: funzioni, prezzo, velocità, uso."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "3ca94f6b28a7"
---

Gli strumenti per cambiare account Claude Code seguono uno di due approcci. La maggior parte scambia il login dentro l'unica cartella `~/.claude`, quindi è attivo un solo account alla volta. Altri, tra cui ccam, danno a ogni account una cartella tutta sua con `CLAUDE_CONFIG_DIR`, così ogni account resta connesso e puoi usarne diversi contemporaneamente. ccam in più condivide impostazioni e server MCP, e continua una conversazione nella cartella di un altro account. Paradev è un'app desktop per eseguire molti agenti di programmazione, e il cambio di account è una delle sue funzioni.

In breve: ccam è la scelta migliore se usi Claude Code in un terminale con più account e lo vuoi gratuito, senza registrazione e, per impostazione predefinita, senza nulla in esecuzione accanto. Paradev è più adatto se vuoi un'unica app per Claude Code, Codex e altri agenti. Uno strumento che scambia il login è adatto se una sessione in corso deve cambiare account prima di arrivare al limite. [Quale scegliere?](#which-one-fits) ha i dettagli.

## Scambiare un login o usare cartelle separate?

**Scambiare il login** mantiene un unico insieme di impostazioni, server MCP e cronologia, perché la cartella è una sola. Il cambio è rapido, e una sessione in corso può passare al nuovo login, anche se le versioni recenti di Claude Code possono tenere ferma quella sessione finché non confermi il cambio di account. Però è attivo un solo account alla volta, per tutti i terminali e gli editor insieme.

Per fare lo scambio, lo strumento conserva una copia del login di ogni altro account e la rimette al suo posto quando serve. Claude Code sostituisce il refresh token di un login ogni volta che lo rinnova, quindi ogni copia salvata va tenuta allineata con le sessioni in esecuzione. Account disconnessi, o che dopo un cambio chiedono di nuovo `/login`, sono tra i problemi che questi progetti correggono più spesso.

**Le cartelle separate** sono il metodo che [descrive la documentazione di Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Ogni account resta connesso, e puoi tenere aperte una sessione di lavoro e una personale una accanto all'altra. Ogni login resta nella sua cartella, dove Claude Code lo rinnova come al solito. Il prezzo da pagare è che ogni cartella parte con impostazioni, server MCP e cronologia propri, a meno che uno strumento non li condivida.

## Gli strumenti a confronto

Informazioni tratte dalla documentazione e dal codice sorgente di ciascun progetto il 26 dicembre 2026. Nessuno degli altri strumenti è stato installato o eseguito per questa pagina.

| Strumento | Approccio | Più account insieme | Utilizzo su 5 ore e settimanale | Quando si raggiunge un limite | Piattaforme |
| --- | --- | --- | --- | --- | --- |
| ccam | Cartelle separate | Sì | Sì, `ccam usage` | Una notifica sul desktop, con il plugin di ccam; `ccam next --auto --continue` sposta la conversazione sull'account con più margine, con o senza cronologia condivisa; `/ccam:switch` la passa all'account che indichi o al successivo; `auto_switch`, se lo attivi (Linux, macOS), la sposta da solo; `ccam --fallback` riesegue i job `-p`; `ccam pick` distribuisce i worker | Linux, macOS, Windows |
| [Paradev](https://paradev.com) | App desktop; una cartella per account, oppure login conservati nel router di Paradev | Sì | Sì, nell'app | Account Local: i nuovi agenti partono sul primo account, nel tuo ordine, che ha margine, e in una chat ferma scegli **Switch account**; account Managed: il suo router li prova in ordine | macOS; Linux (sperimentale) |
| [claude-swap](https://github.com/realiti4/claude-swap) | Scambia il login; cartelle separate con `cswap run` | Sì, con `cswap run` | Sì | `cswap auto` cambia il login a una soglia (90% per impostazione predefinita); la sessione in corso continua dopo la tua conferma, o senza chiedere se disattivi quel controllo | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Cartelle separate; un proxy locale per gli account in pool | Sì | In parte: la sua app nella barra dei menu di macOS; per gli account del proxy anche un comando e la dashboard web | Gli account aggiunti al proxy subentrano l'uno all'altro; quelli con una cartella propria no | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Cartelle separate | Sì | Sì | Le route scelgono un account con quota residua prima che parta `clausona run`, possono aspettare un azzeramento e assegnano account diversi ai worker; una sessione in corso resta dov'è | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Scambia il login; cartelle separate con `clauth start` | Sì, con `clauth start` | Sì | Catena di riserva facoltativa che cambia poco prima del limite, finché è in esecuzione la sua app nel terminale o il suo daemon | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Scambia il login, oppure profili isolati | Sì, con i profili isolati | Sì | `caam run` riprova i comandi non interattivi su un altro account | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Scambia il login e fa da wrapper a `claude` | No, un solo account attivo | Sì | Scambia il login, riavvia Claude Code e riprende la stessa conversazione | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Scambia il login | No | Sì | Cambio facoltativo a una soglia | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Scambia il login | No | Sì | Cambio facoltativo al 100% | macOS |

ccswap è un fork di claude-swap che gestisce anche i login di Codex. Anche [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) e [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) danno a ogni account una cartella sua. Diversi di questi strumenti gestiscono anche altri agenti di programmazione, come Codex o Gemini.

## Prezzo e licenza

| Strumento | Prezzo | Licenza | Registrazione presso chi lo sviluppa |
| --- | --- | --- | --- |
| ccam | Gratis, tutte le funzioni | MIT | No |
| Paradev | Piano Free: app desktop, riga di comando e workspace locali, con più account. [Piani a pagamento](https://paradev.com/pricing): Pro $20 per utente al mese ($16 con fatturazione annuale) aggiunge accesso remoto, app per telefono, automazioni e workspace nel cloud; Team $60 ($54 con fatturazione annuale); Ultra $200; Enterprise su richiesta | MIT | Sì, con GitHub o Google, anche nel piano Free |
| claude-swap, CCS, clausona, clauth, CCSwitcher | Gratis | MIT | No |
| CAAM | Gratis | MIT con una clausola aggiuntiva che non concede diritti a OpenAI né ad Anthropic | No |
| cux | Gratis | GPL-3.0 | No |
| Claude Switcher | Gratis | MIT secondo il suo README; il repository non ha un file di licenza | No |

In ogni caso gli abbonamenti a Claude si pagano ad Anthropic. Nessuno degli strumenti di questa pagina include l'utilizzo di Claude.

## Funzione per funzione

"–" significa che né la documentazione né il codice sorgente mostrano la funzione. Le condizioni sono indicate nella cella.

| Funzione | ccam | Paradev | claude-swap | CCS | clausona | clauth | CAAM | cux | CCSwitcher | Claude Switcher |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Più account insieme | Sì | Sì | Sì | Sì | Sì | Sì | Sì | No | No | No |
| Sposta da sé una sessione in corso | Facoltativo, al limite (Linux, macOS) | Account Managed, tramite il suo router | Facoltativo | Account del proxy | – | Facoltativo | Facoltativo, in tmux o WezTerm | Sì | Facoltativo | Facoltativo |
| Cambia una sessione in corso prima del limite | No | – | Sì | – | – | Sì | – | Con una soglia più bassa | Sì | – |
| Stessa conversazione sull'account successivo | Sì, come copia senza cronologia condivisa | Sì | Sì | Con cronologia condivisa | Con cronologia condivisa | Sì | Con cronologia condivisa | Sì | Sì | Sì |
| Riesegue un job `claude -p` al limite | Sì | – | – | – | – | – | Sì | – | – | – |
| Sceglie un account con margine per un nuovo agente o script | Sì, in base all'utilizzo | Sì, nel tuo ordine | Sì, cambiando il login | Account del proxy | Sì, in base all'utilizzo | Sì | Sì, in base all'utilizzo | – | – | – |
| Scegli cosa condividono gli account | Ogni elemento, per gruppo | Elenco fisso | Impostazioni e cronologia | Impostazioni e cronologia | Cronologia | Tutto o niente | Estensioni, una per una | Una cartella | Una cartella | Una cartella |
| Un account per cartella di progetto | Sì | – | Sì | – | Sì | – | Sì | Sì | – | – |
| Chiavi API | Sì | Sì | Sì, non con `cswap run` | Sì | Sì | Sì | Sì | – | – | – |
| Conteggio dei token o costi | Token; costi tramite ccusage | Entrambi | Token | Entrambi | Entrambi | Entrambi | Entrambi | Token | Entrambi | – |
| Altri agenti di programmazione | No | Codex e molti altri | No | Codex, Droid | Codex | Codex | Codex, Gemini e altri | – | No | Codex |
| Interfaccia oltre ai comandi | Dashboard nel terminale, barra dei menu tramite SwiftBar | App desktop | Dashboard nel terminale, barra dei menu | Dashboard web, barra dei menu | Dashboard nel terminale | Dashboard nel terminale | Dashboard nel terminale e web | – | Barra dei menu, widget | Barra dei menu |
| Crea un worktree git per ogni agente | Solo le sessioni Remote Control | Sì | Solo le sessioni Remote Control | – | Con i suoi plugin | – | – | – | – | – |
| Output JSON per gli script | Sì | Sì | Sì | Sì | Sì | Sì | Sì | Alcuni comandi | – | – |

## Cosa offre ogni strumento, e se ccam ce l'ha

| Strumento | Cosa lo distingue | In ccam |
| --- | --- | --- |
| Paradev | Un'unica finestra per molti agenti: un worktree per attività, diff e pull request, workspace nel cloud, app per telefono, automazioni | Più account, il loro utilizzo, configurazione e cronologia condivise: sì. Da telefono: con [Remote Control di Claude Code](/guides/remote-control). Worktree, diff, workspace nel cloud e automazioni: no |
| claude-swap | Cambia prima del limite; una finestra di Claude Desktop per account; esportazione e importazione degli account | Una finestra di Claude Desktop per account, con `ccam desktop` (macOS, Windows; sperimentale). Sposta una sessione solo dopo il limite; nessuna esportazione |
| CCS | Modelli di terze parti e locali, una dashboard web, un proxy che distribuisce le richieste | [Account con chiave API](/features/api) per endpoint nel formato di Anthropic, una dashboard nel terminale; nessun proxy |
| clausona | Route che scelgono un account a ogni esecuzione, server MCP attivabili o disattivabili per account, plugin che gestiscono flotte di worker | `ccam pick` e `ccam next --auto` scelgono in base all'utilizzo, i gruppi decidono chi riceve i server MCP, [`ccam agent`](/features/agent) esegue subagenti su altri account |
| clauth | Una catena di riserva, passare un prompt a un altro account da dentro Claude Code, domande sui permessi sul telefono | `auto_switch` dopo il limite, `ccam agent`; dal telefono con Remote Control |
| CAAM | Molti agenti, nuovi tentativi di `claude -p`, tempi di attesa e punteggi di salute, sincronizzazione via SSH | Nuovi tentativi con `--fallback`, e una registrazione del limite che salta gli account esauriti; nessun altro agente, nessuna sincronizzazione |
| cux | Continua da sé una sessione ferma, un pool di account per progetto, nuovi tentativi dopo gli errori dell'API | `auto_switch`, e [un account per cartella](/features/folder); nessun pool, nessun nuovo tentativo dopo gli errori dell'API |
| CCSwitcher, Claude Switcher | Utilizzo e cambio nella barra dei menu di macOS | Utilizzo nel terminale, la [dashboard](/features/dashboard) e la riga di stato di Claude Code, e nella barra dei menu con `ccam menubar`, che richiede SwiftBar |

## Orca, T3 Code e cc-switch

Queste tre app desktop fanno molto più che cambiare account, perciò non compaiono nelle tabelle qui sopra. Sono tutte gratuite, con licenza MIT, e funzionano su macOS, Windows e Linux. Le informazioni vengono dalla loro documentazione e dal loro codice sorgente, al 26 dicembre 2026; nessuna è stata installata o eseguita.

- **[Orca](https://github.com/stablyai/orca)** esegue molti tipi di agenti in un'unica finestra e ha un'app per il telefono. Ogni account Claude che aggiungi ha una sua cartella, e la scelta di un altro account vale per le nuove sessioni. Mostra l'utilizzo di tutti gli account e, raggiunto un limite, può spostare una sessione su quello successivo; la documentazione lo descrive per Codex, e il codice sorgente copre anche Claude. Invia dati di utilizzo con identificatori casuali, a meno che tu non lo disattivi.
- **[T3 Code](https://github.com/pingdotgg/t3code)** controlla Claude Code, Codex e altri agenti da desktop, browser o telefono. Per un secondo account Claude, crei una cartella, vi accedi con `CLAUDE_CONFIG_DIR` e la aggiungi nelle impostazioni. Una conversazione resta nella cartella in cui è iniziata, e la mancanza di un cambio automatico è voluta. Invia alcuni dati di utilizzo, a meno che tu non lo disattivi.
- **[cc-switch](https://github.com/farion1231/cc-switch)** cambia il provider e il modello usati da Claude Code, Codex e altri strumenti. Con più abbonamenti Claude, o scambia il login per tutti i terminali ed editor insieme, oppure apre un terminale nella cartella di un singolo account. Mostra la quota rimasta e, per scelta progettuale, non cambia account quando uno si sta esaurendo.

ccam si occupa solo degli account, nel terminale che usi già: condivide la configurazione voce per voce, continua una conversazione con un altro account e sceglie gli account per gli script. Per un'app attorno ai tuoi agenti scegli Orca o T3 Code; per cambiare spesso provider e modello, cc-switch.

## Paradev o ccam?

Paradev (in precedenza Superset) è un workspace, e ccam è un launcher. Entrambi possono dare a ogni account una cartella propria, mostrare l'utilizzo su 5 ore e settimanale di ogni account, condividere impostazioni, estensioni e server MCP, e continuare una conversazione con un altro account. Differiscono in questi punti:

- **Dove lavori.** L'ordine degli account di Paradev vale per gli agenti avviati tramite Paradev: nella sua app, nei suoi terminali o con la sua riga di comando. ccam funziona in qualsiasi terminale e negli script, anche su Windows.
- **Al limite.** Con gli account Local, Paradev avvia i nuovi agenti sul primo account, nel tuo ordine, che ha margine, e una chat ferma la sposti tu. Con gli account Managed, il suo router li prova in ordine. ccam sceglie in base al margine di ogni account, riesegue i job `claude -p` con `--fallback`, e sposta da solo una sessione ferma se attivi `auto_switch` (Linux, macOS).
- **Dove finiscono i login.** Il modulo di Paradev per aggiungere un account parte da **Managed**, che salva il login nel router di Paradev così che funzioni anche nei workspace nel cloud. Le richieste di Claude Code passano allora da quel router, secondo [le note per sviluppatori di Paradev](https://github.com/ParadevAI/Paradev/blob/4e4809569259cf7e92ab67707d2b4f73b6a220aa/docs/agent-tooling.md), anche se le sue domande frequenti dicono che Paradev non fa mai da proxy per le chiamate ai modelli. **Local** tiene il login sul tuo computer. Con ccam un login resta sempre sul tuo computer, e le richieste vanno direttamente all'endpoint dell'account.
- **Condivisione.** Paradev condivide un elenco fisso. In ccam scegli elemento per elemento e account per account.
- **Registrazione e telemetria.** Paradev richiede di accedere e invia dati di utilizzo, a meno che tu non lo disattivi. ccam non ha nessuna delle due cose.
- **Tutto ciò che sta intorno all'agente.** Worktree, diff, pull request, un browser, workspace nel cloud e app per telefono ci sono in Paradev e non in ccam.

## Come sono fatti

| Strumento | Scritto in | Mentre Claude Code è in esecuzione | Copia i login da un posto all'altro | Cosa possono condividere gli account |
| --- | --- | --- | --- | --- |
| ccam | Go, un solo binario statico | Nulla, per impostazione predefinita: ccam si sostituisce con `claude` (su Windows, dove non si può, aspetta che Claude Code esca); con `relay` o `auto_switch` attivi, ccam resta in esecuzione accanto alle sessioni interattive, e con `--fallback` e `ccam agent` resta come processo padre | No | Gruppi: ognuno indica gli elementi che condivide e i suoi account; un account può stare in più gruppi |
| Paradev | TypeScript, un'app desktop (Electron) | L'app e il suo servizio in background; gli account Managed aggiungono il router di Paradev | Account Local: no; gli account Managed sono salvati nel router | Un elenco fisso da `~/.claude`: impostazioni, `CLAUDE.md`, estensioni, server MCP, cronologia |
| claude-swap | Python 3.12+, installato con uv o pipx | Nulla con `cswap run` (su Windows aspetta Claude Code); `cswap auto` e l'app nella barra dei menu restano in esecuzione | Sì, quando scambia il login e nelle cartelle di `cswap run` | Con `cswap run`: impostazioni, `CLAUDE.md`, skill, comandi, agenti e regole insieme, non i plugin; la cronologia si può disattivare; server MCP copiati a ogni avvio |
| CCS | Node.js 18+ o Bun | CCS resta come processo padre; i pool aggiungono un proxy locale | No per le cartelle dei suoi account; i pool hanno login propri | Condiviso o locale, account per account; cronologia nei gruppi di contesto; server MCP copiati |
| clausona | TypeScript, Node.js 20+ | `claude` da solo passa per una funzione della shell; `clausona run` tiene Node come processo padre; un processo Node in background dopo ogni uscita | No, ma rinnova da sé i token degli account inattivi per leggerne l'utilizzo | Tutto tranne i file specifici di ogni account, da un account principale; conversazioni facoltative; i server aggiunti con `claude mcp add` non vengono condivisi |
| clauth | Rust | Con `clauth start`, clauth resta come processo padre; la sua app nel terminale o il daemon per il cambio automatico | Sì, quando scambia il login | Tutta la cartella `~/.claude`, oppure niente |
| CAAM | Go | Dipende dalla modalità; un daemon facoltativo | Sì, nelle modalità vault e shallow | Dipende dalla modalità: una sola cartella, estensioni scelte, oppure cronologia condivisa con impostazioni separate |
| cux | Go | Un wrapper resta attorno a `claude` | Sì | Tutto: una sola cartella |
| CCSwitcher, Claude Switcher | App per macOS (Swift, Python) | L'app nella barra dei menu | Sì | Tutto: una sola cartella |

## Velocità e dimensioni

Per questa pagina è stato misurato solo ccam. Gli altri valori sono quelli che ogni progetto pubblica, e misurano cose diverse, quindi non fanno una classifica degli strumenti. Le dimensioni dei download sono quelle dell'ultima release al 26 dicembre 2026.

| Strumento | Velocità dichiarata | Download |
| --- | --- | --- |
| ccam | Circa 4 ms aggiunti a ogni avvio | Da 4 a 5 MB |
| Paradev | – | Da 240 a 275 MB |
| claude-swap | – | Pacchetto Python; richiede Python |
| CCS | – | Pacchetto npm; richiede Node.js o Bun |
| clausona | Un decimo di secondo o più all'avvio di clausona stesso; `claude` da solo di solito parte da uno script nella cache, senza clausona | 1,5 MB; richiede Node.js |
| clauth | – | Da 21 a 30 MB |
| CAAM | Circa 50 ms per cambiare login | Da 11 a 12 MB, compresso |
| cux | Circa 2 secondi per riavviare Claude Code sull'account successivo | Da 6,5 a 7 MB |
| CCSwitcher | – | 7,5 MB |
| Claude Switcher | – | 16 MB |

## I punti di forza di ccam

### I login restano dove li ha messi Claude Code

ccam non copia mai un login Claude da un posto all'altro. Il login di ogni account resta nella sua cartella, o su macOS nell'elemento del Portachiavi di quella cartella, ed è Claude Code a rinnovarlo. Non esiste nessuna copia salvata che possa disallinearsi. Una `~/.claude` esistente registrata con `ccam import` mantiene l'elemento del Portachiavi che usa `claude` da solo, quindi resta connessa in entrambi i casi.

ccam rinnova un token scaduto solo nella dashboard e con `ccam usage --refresh`. Per un login nel Portachiavi di macOS, avvia Claude Code per un momento e gli fa rinnovare il token. Ogni altro login lo rinnova da sé, tranne in una `~/.claude` importata: prima prende un lock, e si rifiuta di procedere mentre l'account è in esecuzione, comunque sia stato avviato Claude Code (sessioni in background e relativo daemon compresi), e mentre Claude Code stesso sta rinnovando quel login: così non ruota mai un token sotto una sessione attiva.

### Per impostazione predefinita, tra te e Claude Code non c'è nulla

ccam legge un file, controlla i suoi link e si sostituisce con `claude` (`exec`). Per impostazione predefinita, mentre lavori non c'è nessun processo ccam, wrapper, proxy o daemon: standard input, segnali e codice di uscita appartengono a Claude Code, e le sue richieste vanno direttamente ad Anthropic. Windows non può sostituire un processo, quindi lì ccam avvia Claude Code nella stessa console e ne aspetta il codice di uscita, senza fare nient'altro. Con `relay = true` o `auto_switch = true`, ccam resta in esecuzione allo stesso modo accanto alle sessioni interattive, così può continuare una conversazione su un altro account; anche in questo caso le richieste di Claude Code vanno direttamente ad Anthropic.

Avviare un account in questo modo aggiunge circa 4 ms, meno di 6 ms al 95° percentile, con un picco di memoria di 12 MB ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) con hyperfine, 300 esecuzioni). Sullo stesso portatile, il solo avvio dell'interprete Python richiede 13 ms e quello di Node.js 31 ms, prima ancora che un programma faccia qualcosa.

### I gruppi decidono cosa si condivide

Server MCP, `settings.json`, `CLAUDE.md`, estensioni (agenti, comandi, skill, plugin) e cronologia delle conversazioni sono cinque elementi distinti. Un gruppo indica gli elementi che condivide e gli account che ne fanno parte: così due account di lavoro possono condividere la cronologia in un gruppo `work` mentre un account personale tiene la sua, e tutti e tre usano gli stessi server MCP tramite `default`. `ccam group set work --add memory` aggiorna tutti gli account del gruppo con un solo piano; la [dashboard](/features/dashboard) fa lo stesso con delle caselle di spunta e mostra in grigio un elemento che un account riceve già da un altro gruppo.

- ccam passa i server MCP con `--mcp-config` all'avvio, quindi per impostazione predefinita un avvio non tocca mai `.claude.json`, il file che Claude Code riscrive mentre è in esecuzione. ccam ci scrive solo nei passaggi che lo dichiarano, sotto il lock di Claude Code e con un backup: per Remote Control dopo averlo chiesto, quando un account smette o ricomincia a condividere i server MCP, quando `ccam mcp` modifica server che sono stati copiati lì, quando copi server da `~/.claude`, e per `ccam mcp import`. `ccam mcp add` aggiunge un server una sola volta per tutto il gruppo.
- Gli altri elementi sono link alla cartella del gruppo, quindi una modifica fatta in un account compare subito negli altri. All'avvio non si copia nulla.
- Login, `.claude.json` e stato di esecuzione non vengono mai condivisi.

### Ogni modifica si vede prima e ha un backup

`ccam group` e `ccam migrate` stampano un piano e chiedono conferma prima di spostare qualsiasi cosa. Quando un file è diverso tra un account e il suo gruppo, scegli tu: tenere quello del gruppo, usare il tuo o unire il JSON; dentro le cartelle resta la copia del gruppo, e il piano indica i file diversi. Gli originali finiscono in `.ccam-backup/<time>/`, un account rimosso viene disconnesso e la sua cartella va in un cestino, e ccam sostituisce i file con una sola rinomina, così una scrittura interrotta lascia il file vecchio. `--dry-run` mostra cosa farebbero avvio, condivisione, migrazione, scorciatoie, aggiornamenti e riparazioni. `ccam doctor --fix` ripara link e permessi danneggiati.

### La stessa conversazione sull'account successivo

`ccam next --auto --continue` chiede l'utilizzo a tutti gli account insieme, apre quello con più margine e continua la conversazione. Con la cronologia condivisa è la stessa conversazione; senza, Claude Code la copia nel nuovo account (`--resume <file> --fork-session`) e ccam ti dice quanti token rilegge la prima risposta.

Quando un limite ferma una sessione, l'hook del plugin di ccam mostra una notifica nei terminali che ne supportano una, e `/ccam:switch` passa la conversazione a un altro account. Per impostazione predefinita sei tu a decidere quando cambiare. Con `auto_switch` attivo (Linux, macOS), ccam sposta la sessione da solo, ma solo dopo che Claude Code l'ha fermata a un limite, e solo su un account dello stesso tipo di quello che lascia: un altro posto della stessa organizzazione o un altro piano personale ([dettagli](/features/auto-switch)).

Nulla tiene d'occhio il tuo utilizzo in background, e per impostazione predefinita le scelte in base all'utilizzo restano all'interno della stessa organizzazione Team o Enterprise, o tra piani personali, purché ccam conosca i piani di entrambi gli account: una conversazione aziendale non finisce quindi per sbaglio su un account privato. Con `ccam statusline`, la riga di stato suggerisce il comando quando un account arriva al 90%.

Gli script non possono aspettarti, quindi `ccam --fallback work -p "…"` cambia account al posto loro: quando l'account raggiunge il limite, ccam riesegue lo stesso comando con l'account che ha più margine e stampa solo l'output dell'esecuzione arrivata in fondo. Un errore che non sia un limite di utilizzo passa così com'è. Per i worker in parallelo, `ccam pick` assegna a ognuno un account diverso con margine, ed entrambi i comandi escono con il codice 75 quando nessun account ha più margine.

### L'account giusto in ogni cartella

Con `ccam folder work ~/code/company`, ogni avvio senza nome di account dentro quella cartella usa `work`, mentre il resto dei tuoi progetti continua a usare l'account predefinito. L'impostazione sta nello stesso `config.toml` che ccam legge a ogni avvio, quindi non costa tempo.

### Un solo binario, download verificati

ccam è un binario statico di circa 12 MB, senza runtime da installare, per Linux, macOS e Windows. Gli script di installazione (`install.sh`, `install.ps1`) e `ccam update` verificano ogni download con i checksum SHA-256 della release, e ccam non si aggiorna mai senza chiedere. Non ha telemetria: le uniche richieste che fa sono le consultazioni dell'utilizzo dei tuoi account presso Anthropic (in parallelo, con un timeout di 3 secondi e una cache di 60 secondi), i rinnovi dei login scaduti nella dashboard e con `ccam usage --refresh`, il controllo su GitHub di una release più recente quando si apre la dashboard e i download che chiedi tu. Con `usage_source = "claude"`, anche le consultazioni passano da Claude Code, e ccam non invia nessun token.

## Dove gli altri strumenti fanno di più

- Paradev è un intero workspace: crea worktree, mostra diff e pull request, esegue agenti nel cloud e ha app per telefono. ccam esegue solo Claude Code.
- claude-swap, clauth e CCSwitcher possono cambiare il login sotto una sessione in corso prima che l'account raggiunga il limite, e cux per impostazione predefinita riavvia la sessione sull'account successivo. ccam cambia account per le esecuzioni `-p` con `--fallback`, e sposta da solo una sessione interattiva solo con `auto_switch` attivo (Linux, macOS) e solo dopo che Claude Code l'ha fermata a un limite; altrimenti la sposti tu, con una notifica al limite e `/ccam:switch`.
- Su Windows senza Modalità sviluppatore, ccam condivide le cartelle ma non i singoli file come `settings.json` (in quel caso il primo `ccam add` condivide solo server MCP ed estensioni); claude-swap e CCS invece li copiano.
- CCSwitcher, Claude Switcher, claude-swap e CCS hanno una propria app nella barra dei menu di macOS; il menu di ccam richiede SwiftBar.
- Paradev, CCS, clausona, CAAM, clauth, ccswap e Claude Switcher gestiscono anche Codex e altri agenti di programmazione.
- clausona inoltre attiva e disattiva i server MCP account per account (in ccam lo decide il gruppo), calcola da sé il costo locale dei token (ccam conta i token con `ccam tokens` e lascia i costi a [ccusage](https://ccusage.com): `ccam ccusage`) e include plugin per Claude Code che gestiscono flotte di worker in tmux e in altri terminali.
- CAAM, CCSwitcher e Claude Switcher si installano con Homebrew, e clauth e CAAM firmano i checksum delle loro release. anche ccam si installa con Homebrew, e verifica i checksum senza firma.

## Quale scegliere?

Nessuno strumento va bene per tutti. Per usare più account Claude Code da un terminale consigliamo ccam, e lo realizziamo noi, quindi verifica le tabelle in base alle tue esigenze.

- **ccam**: account affiancati, un'unica configurazione condivisa, la stessa conversazione sull'account successivo e, per impostazione predefinita, niente in esecuzione accanto a Claude Code. Gratis, senza registrazione, su Linux, macOS e Windows.
- **Paradev**: più tipi di agenti in un'unica app desktop, con worktree e revisione del codice, su macOS. Gratis per il lavoro in locale; accesso remoto, app per telefono e cloud sono a pagamento.
- **claude-swap, clauth o CCSwitcher**: una sessione in corso che cambia account prima del limite. claude-swap e clauth possono anche usare gli account affiancati; CCSwitcher è un'app nella barra dei menu di macOS con un solo account attivo.
- **CCS**: modelli di terze parti e locali accanto agli account Claude, e Codex.
- **clausona, clauth o CAAM**: anche account Codex, gestiti da un terminale.
- **[Alias della shell semplici](/compare/aliases)**: due account senza nulla di condiviso.

Se puoi usare più di un account dipende dai termini che valgono per ciascuno. Leggili prima di iniziare.

**Posti nei piani Team ed Enterprise.** La scelta automatica dell'account (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, il tasto `n` della dashboard e, una volta attivato, [`auto_switch`](/features/auto-switch)) passa anche da un posto all'altro della stessa organizzazione Claude Team o Enterprise, e questo può violare i termini di Anthropic. Leggi le [domande frequenti](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) e verifica con la tua organizzazione e con Anthropic prima di farci affidamento.
