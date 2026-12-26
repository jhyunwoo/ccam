---
title: "Più account Claude Code in VS Code"
description: "Dai a ogni cartella il suo account Claude nell'estensione Claude Code per VS Code, con un profilo VS Code per ogni account ccam. Cosa funziona e cosa no."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "8e72ac43ccec"
---

L'estensione Claude Code per VS Code usa `~/.claude`, qualunque account abbia ccam. Con un profilo VS Code per ogni account, ogni cartella si apre con il proprio account:

- Due finestre possono usare due account contemporaneamente.
- VS Code ricorda il profilo di una cartella, anche dopo un riavvio.
- L'estensione usa il login che ccam ha già. Non devi accedere di nuovo.

Nel terminale integrato di VS Code non serve niente di tutto questo: `ccam work` funziona lì come in qualsiasi terminale.

## Configurazione

Fallo una volta per ogni account. L'esempio usa l'account `work` e la cartella `~/code/company`.

**1. Trova la cartella dell'account.** `ccam list --json` la stampa come `dir`:

```console
$ ccam list --json | grep '"dir"'
    "dir": "/home/me/.local/share/ccam/profiles/work",
```

**2. Crea un profilo VS Code.** Apri il riquadro comandi, esegui **Profiles: New Profile…**, chiama il profilo `work` e copialo dal profilo predefinito, così ritrovi le tue estensioni e impostazioni.

**3. Fai puntare il profilo all'account.** In una finestra che usa il nuovo profilo, esegui **Preferences: Open User Settings (JSON)** e aggiungi questo, con il percorso del passaggio 1:

```json
{
  "claudeCode.environmentVariables": [
    { "name": "CLAUDE_CONFIG_DIR", "value": "/home/me/.local/share/ccam/profiles/work" }
  ]
}
```

Scrivi il percorso completo: l'estensione ignora `~` e i percorsi relativi. Su Windows raddoppia ogni barra rovesciata: `"C:\\Users\\me\\.local\\share\\ccam\\profiles\\work"`.

**4. Apri la cartella con il profilo.**

```sh
code --profile work ~/code/company
```

`--profile` serve solo la prima volta. Da quel momento VS Code apre quella cartella con il profilo `work`, in qualunque modo tu la apra.

**5. Controlla l'account.** Nel pannello di Claude Code digita `/` e scegli **Status**. Mostra l'account con cui hai fatto l'accesso.

## Cosa funziona

| | In VS Code |
| --- | --- |
| Login | Quello dell'account, lo stesso di `ccam work` |
| Impostazioni condivise, `CLAUDE.md`, skill, plugin e cronologia delle conversazioni | Sì, sono collegati nella cartella dell'account ([condivisione](/features/share)) |
| Server MCP condivisi | Solo dopo che ccam li ha copiati nel `.claude.json` dell'account, vedi sotto |
| Spostare una conversazione in un altro account | No. Dalla versione 2.1.347 l'estensione [si rifiuta](https://github.com/anthropics/claude-code/issues/117760) di continuare una conversazione con un altro login; offre una copia |
| `auto_switch`, `relay`, `ccam folder` | No, funzionano quando è ccam ad avviare Claude Code |
| [Account con chiave API](/features/api) | No, ccam passa le loro impostazioni quando avvia Claude Code |

**Server MCP.** Di norma ccam passa i server condivisi quando avvia Claude Code, ma qui è VS Code ad avviarlo. Metti `mcp_strategy = "sync"` in cima a `~/.config/ccam/config.toml` e chiudi le finestre di VS Code e le sessioni di quell'account, perché ccam non scrive in un account in uso. Poi esegui `ccam work` una volta: ccam copia i server condivisi nel `.claude.json` dell'account. Fai lo stesso ogni volta che modifichi i server condivisi.

## Cosa evitare

- **Switch account nell'estensione.** Fa accedere la cartella stessa con un altro account, quindi anche `ccam work` usa quell'account. Apri invece una cartella con un altro profilo.
- **`CLAUDE_CONFIG_DIR=… code <folder>`.** Sembra funzionare. Ma anche ogni cartella che apri dopo nello stesso VS Code riceve quell'account, e dopo un riavvio l'account non c'è più.
- **`claudeCode.claudeProcessWrapper`.** Con un wrapper le sessioni partono nella modalità dei permessi predefinita, e l'estensione non può più eliminare le sessioni né leggere il terminale.
- **Il `.vscode/settings.json` del progetto.** Lì VS Code ignora `claudeCode.environmentVariables`.

Verificato con VS Code 1.151 e l'estensione Claude Code 2.1.358 su macOS.
