---
title: "Changer de compte"
description: "Lancez Claude Code avec le compte voulu : ccam <name>, son numéro, un raccourci comme ccwork ou le tableau de bord. Les arguments passent tels quels à claude."
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

Pour changer de compte, lancez Claude Code avec le compte voulu : `ccam work`, `ccam 2`, un raccourci comme `ccwork`, ou le tableau de bord. Tout ce qui suit le nom est transmis tel quel à `claude` : utilisez donc ccam partout où vous taperiez `claude`, dans un terminal, dans un script ou avec une entrée redirigée. Une session reste sur son compte jusqu'à ce qu'elle se termine ; pour poursuivre une conversation sur un autre compte, voir [Continuer quand la limite est atteinte](/features/next).

## Utilisation

### Lancer un compte

```sh
ccam work
ccam 2
ccam run work
```

`ccam work` lance Claude Code avec le compte `work`, et `ccam 2` lance le compte qui porte le numéro 2 dans `ccam list`. `ccam run work` est la forme longue de `ccam work` ; sans nom, `ccam run` lance le compte du dossier ou le compte par défaut ([voir plus bas](#without-an-account-name)). Un nom de compte ne peut pas être un nom de commande ccam comme `add`, `list`, `run` ou `usage` : `ccam <word>` n'est donc jamais ambigu.

### Transmettre des arguments à Claude Code

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

ccam ne lit pas les arguments qui suivent le nom du compte. Il les transmet à `claude` dans le même ordre : `ccam work --resume` exécute donc `claude --resume` avec le compte `work`, et `ccam work --help` affiche l'aide de Claude Code. Un `--` après le nom est facultatif. L'entrée standard, le code de sortie et les signaux se comportent comme avec `claude` : vous pouvez donc rediriger une entrée vers ccam et l'appeler depuis vos scripts.

ccam ne lit ses propres options qu'avant le nom du compte : `--dry-run` et `--fallback` (voir plus bas), `--no-auto-switch`, qui [garde la session sur son compte](/features/auto-switch#keep-one-session-on-its-account) quand `auto_switch` est activé, `-v` ou `--version` en premier argument, qui affiche `ccam <version>`, et `-h` ou `--help`, qui affiche l'aide de ccam quand vous tapez `ccam --help` ou `ccam run --help`. Après le nom, tous les arguments reviennent à Claude Code, `--dry-run` et `--help` compris.

### Commandes raccourcis

Un raccourci est une commande propre à un compte, comme `ccwork` pour `work`. `ccam add` propose d'en créer un, et `ccam shortcut` en ajoute un plus tard :

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

`ccwork --resume` fait alors la même chose que `ccam work --resume`. [Commandes raccourcis](/features/shortcuts) explique comment les renommer et les supprimer, et ce qui change sous Windows.

### Le tableau de bord

Sans argument, `ccam` ouvre le [tableau de bord](/features/dashboard) quand l'entrée et la sortie standard sont un terminal, et affiche sinon la sortie de `ccam list`. Placez-vous sur un compte (avec les flèches ou en tapant son numéro) et appuyez sur `Enter` pour le lancer ; `n` lance le compte qui a le plus de marge et `o` propose `--continue`, `--resume` ou d'autres arguments. Le tableau de bord se ferme avant le démarrage de Claude Code, si bien que le terminal est d'abord restauré.

### Sans nom de compte

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

Quand le premier argument commence par `-` et n'est pas l'une des options de ccam, ccam choisit le compte à votre place et transmet tous les arguments à Claude Code. Il prend le compte attribué au dossier courant avec [`ccam folder`](/features/folder), sinon le compte par défaut : celui que vous avez défini avec `ccam use`, ou le compte au plus petit numéro si vous n'en avez défini aucun ([détails](/docs/account-selection#starting-without-an-account-name)).

`ccam use work` fait de `work` le compte par défaut. `ccam folder work ~/code/company` attribue `work` à ce dossier et à tous ses sous-dossiers, quel que soit le compte par défaut.

### Prévisualiser un lancement

```sh
ccam --dry-run work -p "fix the tests"
```

`--dry-run` affiche la commande que ccam exécuterait, puis quitte sans lancer Claude Code. L'option s'écrit `ccam --dry-run work`, `ccam run --dry-run work` ou `ccam --dry-run` (pour le compte du dossier ou le compte par défaut) ; `--dry-run` et `--fallback` peuvent se suivre dans n'importe quel ordre.

La simulation affiche une ligne que vous pourriez coller dans un shell, ou dans PowerShell sous Windows. Elle commence par ce que le lancement change dans l'environnement : toujours `CLAUDE_CONFIG_DIR` et `CCAM_PROFILE`, `env -u <name>` pour une variable retirée (comme un `CCAM_RELAY` hérité) et, pour un [compte à clé d'API](/features/api), son point de terminaison, son modèle et la provenance de la clé (`ANTHROPIC_API_KEY="$WORK_KEY"`), jamais la clé elle-même :

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

La ligne PowerShell rétablit ensuite les variables, comme le fait `VAR=x cmd` dans un shell, et transmet à Claude Code sa ligne de commande par `Start-Process` : Windows PowerShell 5.1 et PowerShell 7 l'exécutent ainsi de la même façon. Quand un lancement donne une valeur vide à une variable, une ligne `#` en dessous précise que PowerShell, avant la version 7.5, supprime plutôt une telle variable. Pour un `claude.cmd` installé par npm, la ligne exécute la commande `cmd.exe` qu'utiliserait le lancement ([voir plus bas](#safety-and-edge-cases)), et un argument que le lancement y refuserait fait aussi échouer la simulation.

### Relancer quand la limite est atteinte

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback` s'adresse aux exécutions `-p` et `--print`. Quand le compte atteint sa limite d'utilisation, ccam relance la même commande avec le compte connecté qui a le plus de marge, et ne transmet que la sortie de l'exécution qui est allée à son terme ([comment il décide](/features/next#run-again-at-the-limit)). Sans `-p`, ccam s'arrête et renvoie vers `ccam next --auto --continue`.

## Fonctionnement

Un lancement ajoute environ 4 ms avant le démarrage de Claude Code. ccam lit `~/.config/ccam/config.toml`, trouve le compte, vérifie les liens entre le dossier du compte et ses groupes, ajoute les serveurs MCP du groupe, enregistre la session et se remplace par `claude`, avec `CLAUDE_CONFIG_DIR` pointant vers le dossier du compte et `CCAM_PROFILE` contenant son nom. Ensuite, plus aucun processus ccam ne tourne, sauf si vous activez `relay` ou [`auto_switch`](/features/auto-switch). [Comment fonctionne ccam](/docs/how-it-works#starting-claude-code) détaille chaque étape.

### Remote Control

`ccam work rc` (ou `ccam work remote-control`) lance le Remote Control de Claude Code avec le compte `work`. Les sessions Remote Control ne lisent les serveurs MCP que dans le `.claude.json` du compte : quand le compte partage des serveurs MCP, ccam propose donc d'abord de les y copier ([Utiliser Remote Control avec ccam](/guides/remote-control)).

## Sécurité et cas particuliers

- Si le shell définit `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` ou `ANTHROPIC_AUTH_TOKEN`, Claude Code peut utiliser cette clé ou ce jeton au lieu de la connexion du compte : ccam vous avertit donc sur la sortie d'erreur standard avant le lancement (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`). Il se contente de lire ces variables ; un [compte à clé d'API](/features/api), lui, les efface.
- Un nom ou un numéro inconnu arrête le lancement avec `no account "<name>"` et renvoie vers `ccam list`. S'il n'existe aucun compte, ccam vous invite à en ajouter un avec `ccam add <name>`.
- Si un chemin partagé est devenu un fichier ordinaire ou pointe au mauvais endroit, ccam s'arrête avec `stopped because of share link problems:`, liste les problèmes et vous demande d'exécuter `ccam doctor --fix`. Il ne déplace jamais de données pendant un lancement.
- Si une autre session Claude Code qui partage l'historique des conversations avec ce compte (même groupe) tourne dans le même dossier, ccam avertit que l'historique risque de se mélanger et demande `Run anyway? [y/N]`. Les dossiers sont comparés après résolution des liens symboliques. Sans terminal (une entrée standard venant de `/dev/null` compte comme une absence de terminal), ou depuis une tâche en arrière-plan, ccam affiche l'avertissement et continue. Une nouvelle exécution `-p` démarre sa propre conversation et ne reçoit aucun avertissement ; `--version`, `--help` et les sous-commandes qui n'ouvrent aucune conversation, comme `mcp`, `auth` ou `plugin`, ne sont pas vérifiés du tout.
- `--dry-run` saute la synchronisation MCP, l'avis de nouveau serveur, la note de `mcp list`, la vérification de l'historique, le marqueur de session, le titre et l'heure de dernière utilisation, et ne lance pas Claude Code. Il vérifie tout de même les liens de partage, et crée un lien manquant comme le ferait un lancement normal.
- Si `work` tourne déjà, `ccam work rc` laisse `.claude.json` tel quel, le signale et lance Remote Control sans les serveurs du groupe ; relancez la commande une fois la session terminée pour les copier. Avec `--dry-run`, ccam affiche le message, mais ne pose pas de question et ne copie rien.
- Avec `mcp_strategy = "sync"`, une synchronisation qui échoue affiche `ccam: MCP sync failed (launching anyway): …`, et Claude Code démarre avec les serveurs qu'il avait déjà.
- Sous Windows, un `claude.cmd` installé par npm s'exécute dans `cmd.exe`, avec son chemin complet et chaque argument entre guillemets, pour que `cmd.exe` n'en interprète aucun comme sa propre syntaxe (`&`, `%PATH%`). Un argument qui contient un saut de ligne ne peut pas être transmis ainsi : il est refusé, avec le conseil d'installer la version native de Claude Code.

## Voir aussi

- [Commandes raccourcis](/features/shortcuts)
- [Comptes par dossier](/features/folder)
- [Le tableau de bord](/features/dashboard)
- [Comment fonctionne ccam](/docs/how-it-works)
- [Utiliser Remote Control avec ccam](/guides/remote-control)
- [Référence des commandes](/docs/commands)
