---
title: "Copiare una configurazione esistente"
description: "Copia impostazioni, CLAUDE.md, estensioni e server MCP di una ~/.claude esistente in un gruppo di ccam con ccam migrate."
updated: 2026-12-15
order: 12
translation: machine
sourceHash: "0f97e5a6c58b"
---

Se usavi Claude Code prima di ccam, la tua configurazione si trova in `~/.claude` e in `~/.claude.json`. `ccam migrate` la copia in un gruppo di condivisione, così ogni account che condivide quegli elementi tramite il gruppo parte con la configurazione che hai già. ccam si limita a leggere la cartella di origine, e `claude` da solo continua a funzionare come prima. Esegui il comando una volta, dopo il primo `ccam add`; se `~/.claude.json` contiene server MCP, il primo `ccam add` li cita nel suo suggerimento.

Dopo di che, la [dashboard](/features/dashboard#copying-what-claude-gained) tiene d'occhio `~/.claude` da sola: quando uno strumento vi installa una skill, un plugin o un server MCP, ti propone di copiare le novità in ogni account. `ccam migrate` resta il modo per copiare a mano, elemento per elemento o in un gruppo che indichi tu.

## Utilizzo

### Copiare con la checklist

```sh
ccam migrate
```

`ccam migrate` copia da `~/.claude` nel gruppo `default`. In un terminale, senza opzioni per gli elementi e senza `--yes`, ccam mostra prima una checklist:

```console
 Copy into group default

 From /home/me/.claude
 Choose what to copy (Space to toggle)
 ❯ [✔] MCP servers
   [✔] settings.json
   [✔] global CLAUDE.md
   [✔] skills, agents, commands, plugins
   [ ] conversation history

 space to toggle · enter to show the plan · esc to cancel
```

Spazio (o `x`) seleziona o deseleziona l'elemento sotto il cursore, i tasti freccia o `j`/`k` spostano il cursore, Invio mostra il piano, ed Esc, `q` o Ctrl+C stampano `Cancelled.`. Gli elementi per cui l'origine non ha nulla sono contrassegnati con `not found`. Se deselezioni tutto, ccam stampa `Nothing selected.` e si ferma.

Poi ccam stampa il piano e chiede conferma prima di copiare:

```console
$ ccam migrate --yes
Copy from /home/me/.claude into group default (/home/me/.local/share/ccam/groups/default):
  mcp         ~/.claude.json  new: fs, linear
              sign-ins        not copied (a sign-in works for one account only); sign in with /mcp: linear in personal, work
  settings    settings.json   new: 61 B
              not found, skipped: keybindings.json
  memory      CLAUDE.md       new: 11 B
  extensions  agents/         add 1 file the group lacks (6 B)
              skills/         add 1 file the group lacks (13 B)
              not found, skipped: commands/, plugins/, output-styles/, rules/
  Conversation history (projects/, history.jsonl) is not included; add --history to copy it.
✓ Copied into group default: 2 MCP servers, settings.json, CLAUDE.md, agents/, skills/
MCP sign-ins are not copied (a sign-in works for one account only). Sign in with /mcp to linear in personal, work.
Group default: personal, work
```

Un gruppo riguarda solo i suoi account, e solo gli elementi che condivide, per questo il riepilogo elenca gli account del gruppo. Se il gruppo non condivide uno degli elementi copiati, o se alcuni account non ne fanno parte, ccam stampa i comandi `ccam group set <group> --add <items>` e `ccam group join <group> <accounts>` per rimediare.

### Vedere il piano in anteprima

```sh
ccam --dry-run migrate
```

`--dry-run` stampa il piano e si ferma prima di qualsiasi domanda o copia. La checklist compare comunque, così puoi vedere in anteprima una selezione.

### Scegliere gli elementi senza la checklist

```sh
ccam migrate --settings --mcp
ccam migrate --history --yes
```

Le opzioni per gli elementi copiano solo gli elementi che indichi, e ccam non mostra la checklist:

- `--settings`: `settings.json`;
- `--memory`: il `CLAUDE.md` globale;
- `--extensions`: `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/` e `rules/`;
- `--mcp`: i server MCP utente (`mcpServers` in `.claude.json`);
- `--history`: la cronologia delle conversazioni (`projects/` e `history.jsonl`).

`-y` o `--yes` copia senza chiedere e, in caso di conflitto, tiene la copia del gruppo. Se non indichi opzioni per gli elementi e ccam non mostra la checklist, perché non c'è un terminale o hai usato `--yes`, copia tutto tranne la cronologia delle conversazioni, che resta esclusa per impostazione predefinita perché `projects/` può essere grande.

### Copiare da un'altra cartella o in un altro gruppo

```sh
ccam migrate ~/.claude-work --group work
```

Come argomento puoi indicare la cartella di Claude Code da cui copiare; senza, ccam usa `~/.claude`. `-g` o `--group` indica il gruppo in cui copiare; senza, `default`. I nomi `on`, `off`, `local` e `none` vengono rifiutati, per esempio con `"off" cannot be a group name`.

## Come funziona

Prima di copiare qualsiasi cosa, ccam prepara un piano completo: sceglie gli elementi, legge l'origine e il gruppo e pianifica ogni percorso. Non scrive nulla finché non confermi.

1. **Trovare l'origine.** ccam rifiuta un percorso che non esiste, che non è una cartella o che non contiene nessuna voce nota di Claude Code. Se copi solo i server MCP, una `~/.claude` vuota o assente va bene, purché `~/.claude.json` contenga dei server. ccam cerca il `.claude.json` che appartiene alla cartella: quello al suo interno oppure, per una `~/.claude` che non ne ha uno, `~/.claude.json` lì accanto. È lì che Claude Code lo tiene quando `CLAUDE_CONFIG_DIR` non è impostata.
2. **Associare gli elementi ai percorsi.** Ogni percorso viene dallo stesso elenco di percorsi consentiti che usano i gruppi. ccam legge i server MCP da `.claude.json` cercando solo quella chiave, invece di analizzare tutto il file.
3. **Copiare, mai spostare.** I file arrivano in `~/.local/share/ccam/groups/<group>/` passando da un file temporaneo accanto alla destinazione, che poi viene rinominato, così una copia interrotta non lascia mai un file a metà. I server MCP finiscono nel `mcp.json` del gruppo sotto il suo lock: un server che un altro processo ccam aggiunge nel frattempo non va perso, e alla fine ccam aggiorna anche le copie fatte per [Remote Control](/guides/remote-control).

Ogni elemento associa un percorso di origine a un percorso del gruppo:

<!-- motion:migrate-items -->

Le due righe della cronologia sono tratteggiate perché vengono copiate solo con `--history`. `.credentials.json` e `.claude.json` sono nell'elenco dei file che ccam non condivide mai, e non arrivano mai al gruppo: ccam si ferma con un errore interno se uno dei due compare tra i percorsi, e la scansione della cartella li salta per nome.

ccam assegna a ogni percorso uno stato, ed è questo che descrive ogni riga del piano:

<!-- motion:migrate-states -->

- **Missing**: assente nell'origine, oppure un file dove ci si aspetta una cartella. Compare una volta per elemento come `not found, skipped`.
- **Linked**: il percorso di origine porta già alla copia del gruppo, per esempio quando l'origine è la cartella di un profilo ccam.
- **Same**: il gruppo ha già un contenuto identico.
- **New**: il gruppo non ce l'ha, quindi viene copiato per intero.
- **Merge**: una cartella presente da entrambe le parti. ccam aggiunge solo i file che il gruppo non ha; i file diversi restano come li ha il gruppo, e il piano dice `group copies kept`. Per `plugins/`, ccam unisce i registri `installed_plugins.json` e `known_marketplaces.json` e riscrive i percorsi assoluti dei plugin perché puntino alla cartella del gruppo.
- **Conflict**: un file presente da entrambe le parti con contenuti diversi. Scegli tu, file per file: `keep group`, `use mine`, e in più `merge JSON` per i file `.json` (un'unione in profondità in cui, sui valori in conflitto, vince il gruppo) o `merge by line` per `history.jsonl`. Anche un server MCP con una definizione diversa è un conflitto, con `keep group` o `use mine`. La prima scelta dell'elenco è quella predefinita quando premi Invio; `--yes` tiene sempre la copia del gruppo.

La checklist è dello stesso tipo di quella di `ccam add`; ccam segna gli elementi mancanti controllando i percorsi e l'elenco dei server MCP.

### Accessi ai server MCP

I server MCP che accedono con OAuth tengono i loro token nel file di login, `.credentials.json`, sotto `mcpOAuth`, non nell'elenco dei server. ccam non li copia. Un accesso copiato contiene lo stesso refresh token dell'originale, e il server ruota quel token al primo rinnovo: a quel punto tutti gli altri che lo usano, compresa la `~/.claude` di origine, vengono disconnessi da quel server. Per questo, per ogni server copiato a cui l'origine ha fatto l'accesso, la riga `sign-ins` del piano elenca gli account del gruppo che devono accedere da sé con `/mcp`, e il riepilogo lo ripete. Una voce senza token non è un accesso e non compare nell'elenco; non vi compaiono nemmeno un account che ha già un proprio accesso o un server di cui il gruppo tiene la definizione. ccam non scrive nessun file di login.

## Sicurezza e casi limite

- L'origine viene solo letta: ccam non sposta, non collega e non modifica nessun suo file, e non scrive mai il login di origine, nemmeno su macOS, dove può leggerlo dal Portachiavi.
- Prima di sostituire un file del gruppo, con `use mine`, con un'unione o con nuovi server MCP in un `mcp.json` esistente, ccam salva la copia del gruppo in `<group>/.ccam-backup/<time>/`. Il nome della cartella è diverso a ogni esecuzione, quindi due esecuzioni nello stesso secondo non si sovrascrivono i backup a vicenda. Il riepilogo stampa il percorso.
- Con `--yes` ogni conflitto tiene la copia del gruppo, e ccam spiega come scegliere tu: esegui lo stesso comando senza `--yes`.
- Se non cambierebbe nulla, ccam stampa `Nothing to copy.`; se ogni conflitto tiene la copia del gruppo, `Nothing to copy: the group keeps its own copies.`
- Se una copia fallisce a metà, ccam si ferma con `The source folder was not changed. Group files replaced so far are saved in` seguito dalla cartella di backup. Se riesegui il comando, ccam copia i file che non erano stati copiati del tutto.
- Quando più gruppi condividono i server MCP, i comandi suggeriti da `ccam doctor`, `ccam ext` e `ccam mcp list` hanno la forma `ccam migrate --mcp --group <a|b>`.
- Se l'origine non esiste, il comando termina con `no Claude Code folder at <path>. Give the folder to copy from: ccam migrate <folder>`.

## Pagine correlate

- [Condivisione tra account](/features/share)
- [Controllare e riparare](/features/doctor)
- [Usare più account Claude Code su un solo computer](/guides/multiple-claude-code-accounts)
- [Come funziona CLAUDE_CONFIG_DIR](/guides/claude-config-dir)
