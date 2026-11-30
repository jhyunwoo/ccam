---
title: "Presentiamo ccam"
description: "Perché esiste ccam, cosa fa per chi usa più account Claude Code e come riesce a non intralciarti mentre lavori."
updated: 2026-11-29
order: 1
translation: machine
sourceHash: "1c216080e7ca"
---

ccam è un piccolo strumento a riga di comando per chi usa più di un account Claude Code sullo stesso computer: un account personale e uno di lavoro, oppure diversi account per un unico progetto lungo.

## Il problema

Claude Code gestisce più account con [`CLAUDE_CONFIG_DIR`](/guides/claude-config-dir): una cartella per account. In pratica, però, ogni cartella è un'isola. Impostazioni, `CLAUDE.md`, server MCP, agenti e skill vanno configurati di nuovo in ogni cartella e tenuti allineati a mano. Le conversazioni restano dove sono nate. E quando un account raggiunge il limite di utilizzo, lo scopri solo provando.

## Cosa fa ccam

- `ccam add` crea la cartella, avvia il login e, se vuoi, dà all'account una scorciatoia con un nome scelto da te, come `ccwork`.
- `ccam work` e `ccwork` avviano Claude Code con quell'account e gli passano tutti gli argomenti così come sono.
- Server MCP, impostazioni, `CLAUDE.md` ed estensioni si condividono tramite link, elemento per elemento e account per account. I login non si condividono mai.
- `ccam usage` mostra l'utilizzo su 5 ore e settimanale di ogni account; `ccam next --continue` riprende la conversazione sull'account successivo.

## Senza intralciare

Uno strumento che esegui prima di ogni sessione non dovrebbe costarti nulla che tu possa notare. ccam legge un file di configurazione, controlla i link condivisi con una o due chiamate di sistema ciascuno e poi si sostituisce con `claude`. Aggiunge circa 4 millisecondi e, per impostazione predefinita, non resta in esecuzione mentre lavori.

ccam tratta con cura anche i tuoi file. Ogni modifica alla condivisione stampa un piano prima di cominciare e conserva gli originali in una cartella di backup. `ccam doctor` controlla link, permessi e login, e ripara quello che può riparare in sicurezza.

## Provalo

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add
```

La [prima configurazione](/docs/quick-start) ti guida nell'aggiunta di due account, e [Usare più account Claude Code su un solo computer](/guides/multiple-claude-code-accounts) spiega come fare, con e senza ccam.

ccam è open source e non ufficiale: non è affiliato ad Anthropic né approvato da Anthropic. Se puoi usare più di un account dipende dai termini che valgono per ciascuno. Feedback e traduzioni sono benvenuti su [GitHub](https://github.com/jhyunwoo/ccam).
