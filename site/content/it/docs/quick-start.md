---
title: "Prima configurazione"
metaTitle: "Per iniziare: aggiungi e cambia account Claude Code"
description: "Configura ccam da zero: aggiungi gli account Claude Code, copia le impostazioni, crea scorciatoie come ccwork, attiva il plugin e controlla l'utilizzo."
updated: 2026-12-26
order: 2
translation: machine
sourceHash: "a786d54356d8"
---

Questa pagina ti porta da un'installazione appena fatta ad account tra cui passare con una sola parola. Prima di tutto [installa ccam](/docs/install), che richiede Claude Code. Se usi già Claude Code, leggi [Usi già ~/.claude?](#already-using-claude) in fondo alla pagina prima di cominciare.

## 1. Aggiungi il primo account

```sh
ccam add
```

La procedura guidata ti chiede un nome, come `personal` o `work`, quali elementi l'account deve condividere con gli altri tuoi account e se creare un comando scorciatoia (vedi il passo 3). Poi esegue `claude auth login`, che apre il browser per farti accedere. Su una macchina remota il browser può finire su una pagina `http://localhost:…/callback` che non si carica: incolla quell'indirizzo nel terminale e ccam completa l'accesso. Ad accesso completato, vedi:

```console
✓ personal (me@example.com) added
  no shortcut (add one with `ccam shortcut personal ccpersonal`)
```

## 2. Copia le impostazioni che hai già

Se hai già usato Claude Code, le tue impostazioni, il `CLAUDE.md` e le estensioni sono in `~/.claude`, mentre i server MCP sono in `~/.claude.json`. Dopo il primo account, la procedura guidata propone di copiarli nel gruppo condiviso `default`, così li ricevono tutti gli account. Se hai risposto di no, o hai aggiunto l'account senza la procedura guidata, esegui tu il comando:

```sh
ccam migrate
```

In entrambi i casi, ccam mostra cosa copierà e chiede conferma prima di farlo. Si limita a leggere `~/.claude`, non copia mai un login e lascia fuori la cronologia delle conversazioni, a meno che tu non aggiunga `--history`. Trovi i dettagli in [Copiare una configurazione esistente](/features/share#copy-an-existing-setup).

## 3. Aggiungi il secondo account

```sh
ccam add work
```

Il nome l'hai già indicato sulla riga di comando, quindi la procedura guidata lo salta e mostra i gruppi a cui unirsi, con `default` già selezionato. Questa volta dai all'account un comando scorciatoia tutto suo, come `ccwork`, così potrai avviarlo con una sola parola. Dopo i gruppi, la procedura guidata chiede:

```console
 Create a shortcut command for work? [y/N]
 A command such as ccwork that opens Claude Code as this account.
```

Premi `y`, poi digita un nome oppure premi Invio per usare quello suggerito:

```console
 Shortcut name [ccwork]: █
 a-z, 0-9, '.', '-' and '_'; Enter alone uses ccwork
```

Poi accedi nel browser con l'altro account. ccam conferma l'account e la sua scorciatoia:

```console
✓ work (work@example.com) added
  shortcut: ccwork
```

## 4. Cambia account

`ccam work` avvia Claude Code con l'account work. Se hai saltato la domanda sulla scorciatoia, puoi aggiungerne una quando vuoi:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Ora ognuno di questi comandi avvia Claude Code con l'account work (`2` è il suo numero in `ccam list`):

```sh
ccwork
ccam work
ccam 2
```

`ccam` da solo apre la [dashboard](/features/dashboard): spostati su un account con i tasti freccia o digitandone il numero, poi premi Invio. [Cambiare account](/features/launch) descrive tutti i modi per avviare un account.

Tutto quello che scrivi dopo la scorciatoia o il nome dell'account arriva a Claude Code così com'è, quindi continui a usare le opzioni che già conosci:

```sh
ccwork --resume
ccam work -p "fix the failing test" --output-format json
cat error.log | ccwork -p "what caused this?"
```

## 5. Attiva il plugin e la riga di stato

Altri due passi rendono più semplice gestire i limiti di utilizzo. Per prima cosa, installa il plugin di ccam da dentro Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Il plugin ti avvisa quando una sessione si ferma per un limite di utilizzo e registra il limite, così ccam non sceglie di nuovo quell'account troppo presto. Aggiunge anche `/ccam:switch`, e con `ccam agent` Claude può affidare parti di un'attività agli altri tuoi account. Basta installarlo una volta: il gruppo `default` condivide le estensioni e `settings.json`, quindi il plugin arriva a tutti gli account del gruppo. `ccam ext` mostra quali account lo caricano. [Skill e plugin](/docs/skills) spiega a cosa serve ogni skill e ogni comando.

Poi fai comparire il nome dell'account e il suo utilizzo nella riga di stato di Claude Code:

```sh
ccam statusline install
```

Da qui in poi la riga di stato mostra, per esempio, `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h` (una barra e il tempo che manca all'azzeramento per ogni limite), così un limite non ti coglie di sorpresa.

## 6. Scegli cosa condividere

Per impostazione predefinita, gli account condividono tramite il gruppo `default` i server MCP, `settings.json`, il `CLAUDE.md` globale e le estensioni (agenti, comandi, skill e plugin). La cronologia delle conversazioni invece no. Se vuoi continuare le conversazioni passando da un account all'altro, aggiungila al gruppo:

```sh
ccam group set default --add history
```

Prima di modificare qualsiasi cosa, ccam mostra cosa sposterà per ogni account. Trovi i dettagli in [Condivisione tra account](/features/share).

## 7. Controlla l'utilizzo e continua quando arrivi al limite

```sh
ccam usage
ccam next --continue
```

`ccam usage` mostra l'utilizzo su 5 ore e settimanale di tutti gli account ([L'utilizzo di ogni account](/features/usage)). Quando un account raggiunge il limite, `ccam next --continue` riapre la stessa conversazione con l'account successivo, e `/ccam:switch` fa lo stesso da dentro Claude Code ([Continuare al limite](/features/next)). Su Linux e macOS, il [cambio automatico di account](/features/auto-switch) può fare questo passaggio al posto tuo. Per un'attività lunga, Claude può anche affidarne delle parti agli altri tuoi account con [`ccam agent`](/features/agent).

## Usi già ~/.claude?

Registra quella cartella invece di accedere di nuovo:

```sh
ccam import
```

La cartella resta dov'è e `claude` da solo continua a funzionare come prima.
