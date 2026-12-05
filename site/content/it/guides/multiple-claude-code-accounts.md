---
title: "Usare più account Claude Code su un solo computer"
description: "Usa più account Claude Code in parallelo con CLAUDE_CONFIG_DIR, a mano con gli alias della shell o in automatico con ccam, e passa dall'uno all'altro."
updated: 2026-12-05
order: 1
translation: machine
sourceHash: "c43b5d54d15c"
---

Dai a ogni account una cartella di configurazione tutta sua. Claude Code legge la cartella dalla variabile d'ambiente `CLAUDE_CONFIG_DIR`, e in ogni cartella login, impostazioni e cronologia restano separati: così ogni account resta connesso e puoi usarli tutti contemporaneamente. Puoi configurare tutto a mano con un alias della shell oppure lasciarlo fare a ccam.

## Come si configura a mano?

È il metodo che [descrive la documentazione di Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Aggiungi a `~/.bashrc` o `~/.zshrc` una riga per ogni account in più:

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

Apri un nuovo terminale ed esegui `claude-work`. Dato che la cartella è nuova, Claude Code ti chiede di accedere. Da quel momento `claude` è il tuo primo account e `claude-work` il secondo.

Su Windows senza WSL fa lo stesso una funzione PowerShell nel tuo profilo (`notepad $PROFILE`):

```powershell
function claude-work { $env:CLAUDE_CONFIG_DIR = "$HOME\.claude-work"; try { claude @args } finally { Remove-Item Env:CLAUDE_CONFIG_DIR } }
```

## Cosa manca con gli alias?

Con due account funziona bene, ma ci sono alcune cose da sapere:

- Ogni cartella parte vuota: niente impostazioni, niente `CLAUDE.md`, niente server MCP, né agenti o skill. Quello che ti serve lo copi o lo colleghi tu, e sei tu a tenere allineate le copie.
- Gli alias esistono solo nelle shell interattive: script, Makefile e altri programmi non li vedono.
- I server MCP stanno in `.claude.json`, insieme al login, quindi non basta un link per condividerli tra le cartelle.
- Le conversazioni restano nell'account in cui sono nate, quindi non puoi continuarne una con un altro account.
- Non c'è niente che mostri l'utilizzo di tutti gli account in una volta.

## Posso cambiare account con /login?

Sì, se cambi account solo ogni tanto. Digitando `/login` dentro Claude Code [cambi l'account](https://code.claude.com/docs/en/quickstart) della cartella in cui ti trovi. Però è connesso un solo account alla volta: devi rifare il login a ogni cambio e non puoi usare due account in parallelo. Con cartelle separate eviti entrambi i problemi.

## Come si configura con ccam?

ccam automatizza la stessa idea e aggiunge quello che manca:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work --shortcut ccwork
```

Ora `ccam personal` e `ccam work` avviano i due account, e lo stesso fa `ccwork`, la scorciatoia che hai dato all'account work. Sono programmi veri e non alias, quindi funzionano anche negli script. Esegui `ccam` da solo per scegliere un account da un elenco, e `ccam use work` per impostarne uno come predefinito.

Impostazioni, `CLAUDE.md`, server MCP ed estensioni sono condivisi fin dall'inizio. `ccam next --continue` prosegue una conversazione sull'altro account. Se attivi la condivisione della cronologia delle conversazioni, i due account lavorano sulla stessa conversazione invece che su una copia. `ccam usage` mostra in una volta l'utilizzo su 5 ore e settimanale di tutti gli account.

Se usi già `~/.claude`, invece di aggiungere di nuovo quell'account esegui `ccam import`, oppure `ccam migrate` per copiarne impostazioni, server MCP ed estensioni nel gruppo condiviso `default`.

## Come faccio a sapere quale account è in uso?

Dentro Claude Code, `/status` mostra l'account con cui hai fatto l'accesso. Con ccam, esegui una volta `ccam statusline install` e la riga di stato mostra sempre il nome dell'account e il suo utilizzo, per esempio `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`.

## Funziona su Windows e in WSL?

Claude Code funziona [in modo nativo su Windows e dentro WSL](https://code.claude.com/docs/en/setup). `CLAUDE_CONFIG_DIR` vale in entrambi i casi, quindi su Windows nativo bastano l'alias o la funzione PowerShell visti sopra. Anche ccam gira in modo nativo su Windows: installalo in PowerShell con `irm https://ccam.dev/install.ps1 | iex`, oppure dentro WSL con il comando per Linux. Le scorciatoie diventano `ccwork.exe`, e per condividere file come `settings.json` serve la Modalità sviluppatore ([Installare ccam](/docs/install)).

## Risoluzione dei problemi

**Claude Code mi chiede di accedere ogni volta.** Al primo avvio in una cartella nuova lo chiede sempre. Se continua a chiederlo, il login è scaduto o è stato rimosso: esegui `ccam login work` (oppure avvia l'alias una volta e accedi).

**Un server MCP compare in un solo account.** I server aggiunti dentro una sessione con `claude mcp add` appartengono a quell'account e, senza `-s user`, solo a quella cartella. Per portarne uno su tutti gli account usa `ccam mcp import work <server>`.

**Le impostazioni cambiano da un account all'altro.** `ccam share work` mostra cosa condivide l'account e tramite quale gruppo; `ccam group join default work` gli fa condividere quello che condivide `default`, dopo averti mostrato cosa cambierà. `ccam doctor --fix` ripara i link danneggiati e conserva un backup di ogni file che modifica.

**Due account aprono la stessa conversazione.** Evita di lavorare sulla stessa conversazione con due account contemporaneamente. Se ci provi, ccam ti avvisa.

## Quale scegliere?

Per due account senza niente in comune basta un alias. Se vuoi impostazioni e server MCP condivisi, più account, l'utilizzo sempre sott'occhio o la possibilità di continuare le conversazioni, ccam ti risparmia tutto il lavoro di gestione. Il [confronto con gli alias](/compare/aliases) mette le differenze una accanto all'altra, e [ccam e gli altri strumenti per cambiare account](/compare/account-switchers) parla degli strumenti che invece scambiano un unico login.

Se puoi usare più di un account dipende dai termini che valgono per ciascuno. Leggili prima di iniziare.

**Posti nei piani Team ed Enterprise.** La scelta automatica dell'account (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, il tasto `n` della dashboard e, una volta attivato, [`auto_switch`](/features/auto-switch)) passa anche da un posto all'altro della stessa organizzazione Claude Team o Enterprise, e questo può violare i termini di Anthropic. Leggi le [domande frequenti](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) e verifica con la tua organizzazione e con Anthropic prima di farci affidamento.
