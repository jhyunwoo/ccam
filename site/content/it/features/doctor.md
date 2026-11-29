---
title: "Controllare e riparare"
description: "Controlla link di condivisione, permessi dei file, login e versione di Claude Code con ccam doctor, e ripara in sicurezza ciò che si può con ccam doctor --fix."
updated: 2026-11-29
order: 17
translation: machine
sourceHash: "15b1b632c81d"
---

`ccam doctor` controlla l'installazione di ccam: il binario di Claude Code, la cartella, il login e i link di condivisione di ogni account, i server MCP condivisi, l'endpoint di utilizzo e i comandi scorciatoia. `ccam doctor --fix` ripara quello che può senza perdere dati, e sposta prima in una cartella di backup ogni file che sostituisce. Usalo quando `ccam <name>` si ferma per un problema con i link di condivisione, dopo aver ripristinato dei file a mano o dopo un aggiornamento di Claude Code.

## Utilizzo

### Controllare tutto

```sh
ccam doctor
```

`ccam doctor` esegue tutti i controlli senza modificare nulla, e non accetta argomenti. La prima riga dà un simbolo a ogni account, così vedi dove sono i problemi prima ancora di leggere il resto. Sotto, ogni account ha il suo riquadro, mentre le segnalazioni che non riguardano nessun account (Claude Code, variabili d'ambiente, plugin, server MCP, scorciatoie, regole per cartella, gruppi e impostazioni, `auto_switch`) finiscono in un riquadro `General`. Il titolo del riquadro mostra il simbolo più grave dell'account e quanti problemi ha. Ogni riga all'interno corrisponde a un'area controllata, sempre `Folder`, `Login` e `Share links` in quest'ordine, poi le eventuali altre, ciascuna con il suo simbolo: `✔` OK, `ℹ` informazione, `⚠` avviso, `✘` errore. Una cartella senza problemi mostra `✔ Folder  OK`.

```console
$ ccam doctor
 ⚠ General   ✘ personal   ⚠ work

 ╭─ ⚠ General · 1 problem ───────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp              │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

`ccam doctor --fix` repairs what it can.
```

In un terminale, i riquadri si adattano alla sua larghezza, i messaggi lunghi vanno a capo e ccam usa i colori del terminale (`NO_COLOR` li disattiva). Un riquadro non è mai più stretto di 29 colonne, così anche in un terminale stretto nessuna parola viene spezzata. Se invece l'output va in una pipe o in un file, non ha colori e nessun messaggio va a capo o viene tagliato, quindi `ccam doctor | grep settings.json` trova la riga intera; in quel caso ogni riquadro è largo quanto la riga più lunga. La scheda Health della dashboard mostra gli stessi riquadri.

Il codice di uscita è `1` se resta almeno una segnalazione `✘` non riparata, altrimenti `0`. Avvisi e informazioni non fanno mai fallire l'esecuzione. Quando l'esecuzione fallisce senza `--fix`, ccam termina con una riga vuota e `` `ccam doctor --fix` repairs what it can. ``. Anche una configurazione che non si riesce a caricare termina con `1` e un errore `ccam:`.

### Riparare ciò che si può riparare in sicurezza

```sh
ccam doctor --fix
```

`--fix` esegue gli stessi controlli, poi ripara quello che può senza perdere dati: i file che sostituisce finiscono prima in una cartella di backup, e ogni riparazione è descritta in [Come funziona](#how-it-works). Ogni segnalazione riparata termina con `→ fixed` e non conta più come problema:

```console
$ ccam doctor --fix
 ✔ General   ✔ personal   ⚠ work

 ╭─ ✔ General ───────────────────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp → fixed      │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✔ personal ──────────────────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700) → fixed        │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600) →   │
 │                fixed                                                      │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link → fixed     │
 │ ℹ              settings.json differed from the group's copy, which it now │
 │                uses; this account's copy is in                            │
 │                /home/me/.local/share/ccam/profiles/personal/.ccam-        │
 │                backup/20261023-212553/settings.json                       │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯
```

### Vedere in anteprima una riparazione

```sh
ccam --dry-run doctor --fix
```

Con `--dry-run`, ccam esegue tutti i controlli ma non ripara nulla, nemmeno con `--fix`. Stampa le segnalazioni di `ccam doctor` e aggiunge quello che `--fix` metterebbe da parte:

```text
ℹ settings.json differs from the group's copy: --fix would use the group's, and move this account's copy to /home/me/.local/share/ccam/profiles/personal/.ccam-backup/20261023-212543/settings.json
```

## Come funziona

I controlli seguono un ordine fisso e le segnalazioni compaiono in un riquadro per account. ccam carica `~/.config/ccam/config.toml` ed esegue i controlli; ogni segnalazione indica l'account a cui si riferisce e l'area controllata, e ccam le raggruppa nei riquadri. Un dry run non ripara mai nulla, nemmeno con `--fix`.

<!-- motion:doctor-checks -->

Il blocco centrale si ripete per ogni account. Ecco i controlli e cosa fa `--fix` per ciascuno:

1. **Versione di Claude Code**. Trova il binario `claude` come fa ccam all'avvio ed esegue `claude --version`. Sono errori un binario mancante, un `claude_bin` che non è un file eseguibile e un `--version` che fallisce. Nessuna riparazione.
2. **Credenziali nell'ambiente**. Avvisa quando è impostata `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` o `ANTHROPIC_AUTH_TOKEN`: ogni account avviato da quella shell la eredita, e Claude Code la preferisce al login dell'account. Nessuna riparazione: la variabile la devi rimuovere tu.
3. **Cartella**. Se la cartella dell'account manca, è un errore e i controlli di quell'account si fermano lì. Permessi con un qualsiasi bit di gruppo o di altri utenti sono un avviso; `--fix` esegue `chmod 0700`. Una `~/.claude` importata che ha un suo `.claude.json` accanto a `~/.claude.json` è un'informazione: in quel caso `ccam main` e `claude` da solo tengono separati i dati di login e i server MCP. Windows non ha bit di permesso, quindi lì questo controllo e quello su `0600` più sotto vengono saltati; la cartella nel tuo profilo utente è protetta dal suo elenco di controllo di accesso.
4. **File di login**. ccam controlla `.credentials.json` con `lstat`. Un link simbolico è un errore, perché ogni account deve avere il proprio token, e non viene riparato. Permessi diversi da `0600` sono un avviso; `--fix` esegue `chmod 0600`.

   Poi ccam legge il login (su macOS prima dal Portachiavi). Un login mancante, o un file di login che non contiene alcun login, è un avviso che rimanda a `ccam login <name>`. Un refresh token scaduto, o un login che Claude Code ha cancellato dopo che il server l'ha rifiutato, dà l'errore `` login expired → `ccam login <name>` ``; un token di accesso scaduto è solo un'informazione, perché Claude Code lo rinnova al prossimo avvio. Anche un login conservato in Gestione credenziali di Windows è un'informazione, perché ccam non può leggerlo. Un login valido mostra l'email con cui la cartella ha il login in quel momento e il piano (`login valid (dev@company.com, Claude Team · Acme)`). Nessuno di questi casi viene riparato; `ccam login --expired` rifà il login in tutti gli account che ne hanno bisogno.
5. **Link di condivisione**. Confronta con i gruppi dell'account ogni percorso che un elemento può condividere, usando solo `lstat` e `readlink`. Segnala cinque casi: un link mancante, un link che punta altrove, un file vero e proprio dove dovrebbe esserci un link, un link rimasto per un elemento che ora è locale e un link corretto la cui cartella del gruppo manca (`the group folder it links to is missing (…), so Claude Code cannot save there (ccam doctor --fix makes it)`; l'avvio non controlla questo caso). Un link mancante e una cartella del gruppo mancante sono avvisi, gli altri casi sono errori.

   ccam segnala anche una copia dal gruppo all'account che si è interrotta a metà: `--fix` mette al suo posto una copia completa già preparata, ma se nel frattempo un avvio ha ricreato il percorso, indica la cartella che contiene la copia completa, così puoi sistemare tu la situazione. I percorsi aggiunti a un elemento in una versione successiva di ccam (`file-history/`, `tasks/` e `paste-cache/` per la cronologia, `keybindings.json` per le impostazioni) sono solo un avviso finché l'account ne ha ancora una copia propria: `is not shared with the group yet (ccam doctor --fix shares it; if the group has its own copy, that one is kept and this one backed up)`. L'avvio non si ferma mai per questi percorsi.
6. **Voci sconosciute**. Elenca i nomi di primo livello nella cartella dell'account che ccam non conosce: possono indicare che la struttura delle cartelle di Claude Code è cambiata. Solo informazione.
7. **Percorsi dei plugin**. I registri dei plugin (`installed_plugins.json`, `known_marketplaces.json`) contengono percorsi assoluti. Nella cartella `plugins/` di ogni gruppo, i percorsi che passano per la cartella di un account smettono di funzionare quando quell'account viene rimosso o rinominato. `--fix` li riscrive in modo che puntino alla cartella del gruppo, con un'unica scrittura atomica del file di registro.
8. **Server MCP**. Carica una volta il `mcp.json` di ogni gruppo. Un file illeggibile è un errore; un server con una definizione non valida è un avviso. I server nel `~/.claude.json` di `claude` da solo che nessun account carica danno un avviso con il comando `ccam migrate --mcp` che li copia (con `--group <a|b>` quando più gruppi condividono i server MCP). I server presenti in un solo account di un gruppo sono un'informazione, con il comando `ccam mcp import` che li condivide; se un account non ha fatto l'accesso a server MCP a cui altri account invece l'hanno fatto, riceve un avviso che lo invita ad accedere con `/mcp` (ccam non copia mai gli accessi). Nessuna riparazione.
9. **Formato della risposta sull'utilizzo**. Interroga l'endpoint di utilizzo senza cache, un account dopo l'altro finché uno risponde, entro un unico timeout di 4 secondi. Con `usage_source = "claude"` chiede invece a Claude Code, per un solo account. Se la risposta non si riesce più a interpretare, avvisa che `ccam usage` ripiega sulla cache della riga di stato; se nessun account ha risposto, lo dice come informazione (`could not check the usage response format: …`). È l'unico controllo che usa la rete.
10. **Scorciatoie**. Solo se un account ha una scorciatoia. I link mancanti in `~/.local/bin` sono un avviso, e lo sono anche le scorciatoie create da ccam che eseguono ancora una versione precedente di ccam, poi sostituita o spostata (`shortcuts in <bin> that run another ccam (one replaced or moved): …`); `--fix` crea e rinnova solo i link che ccam ha creato e registrato in `~/.local/state/ccam/shortcuts.json`, e non tocca mai altri file. L'avviso termina con `→ fixed` solo se ciascuno di quei link è stato creato; se uno non si è potuto creare, ccam aggiunge il motivo. Una scorciatoia che esegue un altro ccam ancora installato funziona, quindi `ccam doctor` la elenca solo come informazione; `--fix` la fa puntare a questo binario di ccam. Una cartella bin che non è nel `PATH` è un avviso e non viene riparata.
11. **Cartelle**. Solo se esistono voci di [`ccam folder`](/features/folder). Una voce il cui account non esiste è un errore, una voce la cui cartella non c'è più è un avviso. Nessuna delle due viene riparata, perché togliere una voce cambierebbe l'account che parte in quella cartella.
12. **Gruppi e impostazioni**. Sono avvisi: un membro di un gruppo che non è un account, un account il cui nome nel frattempo è diventato un comando di ccam (avvialo con `ccam run <name>` o rinominalo), un `theme` o un `usage_source` sconosciuto e le righe di `config.toml` che ccam non legge. Quest'ultimo caso di solito è un'impostazione scritta sotto una tabella `[[group]]`, `[[profile]]` o `[[folder]]`, che così diventa parte di quella tabella (`config.toml line 43: relay is read as part of the [profile.login] table above it; settings for all accounts go above the first [[group]], [[profile]] or [[folder]]`); finché non la correggi, i comandi che modificano la configurazione si rifiutano di procedere. Nessuna riparazione.
13. **Login**. Legge dal `.claude.json` di ogni cartella con quale account ha il login. Una cartella che ora ha il login in un account diverso da quello registrato da `ccam login` (per esempio dopo un `/login` dentro una sessione) è un avviso; un account senza registrazione del login, come uno importato o creato da una versione precedente di ccam, viene confrontato con l'email registrata. È un avviso anche una cartella con il login nello stesso account Claude di un'altra: le due condividono i limiti di utilizzo. Una cartella che ha lo stesso token di login di un'altra, cioè una cartella copiata (compresa la `~/.claude` di `claude` da solo), è un errore, perché la prima delle due che rinnova il token disconnette l'altra; esegui `ccam login <name>` per darle un login suo. Nessuna riparazione.
14. **`auto_switch`**. Solo con `auto_switch = true`. Un'informazione nel riquadro `General` spiega cosa fa `auto_switch` e rimanda alla [sua descrizione](/features/auto-switch). Per ogni piano con posti tra i tuoi account (Claude Team, Claude Enterprise), una riga elenca gli account interessati, avverte che `auto_switch` sposta una sessione tra i posti di una stessa organizzazione, cita la regola di Anthropic sui posti con il link al centro assistenza e lascia a te la scelta. Le versioni di Claude Code precedenti alla 2.1.214, che non comunicano agli hook il proprio processo (`CLAUDE_PID`), compaiono lì come avviso, perché con quelle ccam non può spostare nessuna sessione.

    Un account senza il plugin di ccam, o con il plugin disattivato, riceve nel proprio riquadro un avviso con il comando che risolve il problema in Claude Code: `auto_switch is on, but work does not have the ccam plugin, so its sessions are not moved. In Claude Code as work: /plugin install ccam --marketplace jhyunwoo/ccam` (oppure `/plugin enable ccam@ccam`). Gli account con chiave API sono esclusi. Su Windows c'è una sola riga: `auto_switch is ignored on Windows; with relay = true, /ccam:switch followed by /exit still moves a conversation to another account.` Nessuna riparazione.

Prima degli account, una **modifica dei gruppi** rimasta a metà compare come errore nel riquadro `General`: ``the last group change stopped halfway (ccam doctor --fix finishes it; noted in ~/.local/state/ccam/group-change.json)``. `--fix` la completa nell'ordine in cui era stata pianificata, con le risposte già date ai suoi conflitti; fino ad allora non parte nessun'altra modifica dei gruppi, rinomina o rimozione. Finché la modifica non è completata, per gli account coinvolti ccam si limita a creare i link mancanti. Se non si può completare, l'errore spiega che rimuovere quel file significa rinunciare al resto della modifica.

`ccam --dry-run doctor --fix` mostra l'ordine (`--fix finishes it in its order (b, a, c), with the answers given to its conflicts`) e, per ogni account, cosa verrebbe messo da parte. Una modifica dei gruppi che un altro processo ccam sta eseguendo in quel momento è un'informazione, e finché è in corso `--fix` non ripara nessun link di condivisione (`its share links are not repaired while another ccam changes the groups; …`). Mentre ripara, `--fix` tiene il lock `~/.local/state/ccam/group-change.lock`, e dopo aver completato una modifica rilegge `config.toml`.

### Riparare i link di condivisione

All'avvio, ccam crea subito un link mancante, ma si ferma davanti a tutto ciò che potrebbe far perdere dati e rimanda qui:

```console
$ ccam work
ccam: stopped because of share link problems:
  /home/me/.local/share/ccam/profiles/work/CLAUDE.md: set to shared but is a real file, not a link
Repair them with `ccam doctor --fix`, then run again
```

Per qualsiasi problema con i link di condivisione, `--fix` ripianifica la condivisione dell'account usando le impostazioni attuali sia come stato di partenza sia come stato di arrivo, poi esegue il piano. ccam ricava ogni passaggio da ciò che trova su disco e ottiene lo stesso piano che produrrebbe una modifica con `ccam group`: la riparazione segue quindi le stesse regole dell'ingresso in un gruppo.

<!-- motion:doctor-repair -->

Qui `settings.json` è un file vero e proprio. Dato che il gruppo ha già un `settings.json` diverso, il conflitto si risolve con la scelta predefinita, `keep group`, e resta la copia del gruppo. Il file dell'account viene spostato in `.ccam-backup/<time>/settings.json` dentro la cartella dell'account, e ccam collega il percorso al gruppo. `--fix` lo segnala: `settings.json differed from the group's copy, which it now uses; this account's copy is in …`. Gli altri casi:

- Se il gruppo non ha ancora una copia, il file dell'account si sposta nel gruppo e ne diventa il primo contenuto.
- Per una cartella, i file che il gruppo non ha si spostano nel gruppo. ccam elimina i file identici alla copia del gruppo, mentre quelli diversi finiscono nel backup e compaiono in una nota (`projects: 1 file differs from the group's copy (-w/memory/MEMORY.md); the group's is kept, the account's stays in …`).
- Se manca la cartella del gruppo, ccam la crea prima di tutto.
- Per `history.jsonl` la scelta predefinita è `merge by line`: prima le righe del gruppo, poi le tue righe nuove. ccam salva la copia precedente del gruppo in `.ccam-backup/<time>/group/`.
- Un link a un altro gruppo viene sostituito. Un link a una cartella esterna a ccam finisce nel backup, e se il gruppo è vuoto il suo contenuto diventa il punto di partenza del gruppo.
- Un link rimasto per un elemento che ora è locale viene rimosso, e l'account riceve una copia del contenuto del gruppo.

A parte la rimozione dei link e l'eliminazione dei file identici alla copia del gruppo, ogni passaggio sposta i dati nel gruppo o nella cartella di backup. Non si perde nulla.

## Sicurezza e casi limite

- `ccam doctor` da solo non modifica mai nulla. Negli script, per andare sul sicuro, usa `--dry-run` insieme a `--fix`.
- Per un account in esecuzione, comunque sia stato avviato Claude Code, `doctor --fix` crea solo i link e le cartelle del gruppo mancanti, operazioni che non fanno perdere nulla. Se resta altro da riparare, aggiunge `` is running; quit Claude Code there, then run `ccam doctor --fix` again to repair the rest ``, perché la sessione continua a scrivere nei file che una riparazione sposterebbe.
- Se la riparazione della condivisione fallisce, ccam segnala `could not repair share links: <error>` per quell'account e ne salta il controllo delle voci sconosciute. Gli altri account vengono controllati comunque.
- Se una modifica con `ccam group` si interrompe a metà, i nuovi gruppi sono già salvati e la modifica resta annotata in `~/.local/state/ccam/group-change.json`; ccam ti chiede di completarla con `ccam doctor --fix`, che esegue il resto, compresi i passaggi MCP.
- Un `.credentials.json` che è un link simbolico, un login scaduto e le credenziali nell'ambiente vengono segnalati ma mai modificati.
- Le riscritture dei registri dei plugin sono atomiche, ma non finiscono in `.ccam-backup/`.

## Pagine correlate

- [Condivisione tra account](/features/share)
- [Copiare una configurazione esistente](/features/migrate)
- [Riferimento dei comandi](/docs/commands)
