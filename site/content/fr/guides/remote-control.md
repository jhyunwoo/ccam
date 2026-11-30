---
title: "Utiliser Remote Control avec ccam"
description: "Lancez le Remote Control de Claude Code avec n'importe quel compte via ccam <name> rc : options valables, copie des serveurs MCP partagés et dépannage."
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc` lance le Remote Control de Claude Code avec le compte `work` : vous pilotez alors les sessions de cet ordinateur depuis claude.ai/code ou l'application mobile Claude. La commande fonctionne comme `claude rc`, à une différence près : si le compte partage des serveurs MCP, ccam demande une fois s'il faut les copier dans le `.claude.json` du compte, car c'est le seul fichier où les sessions Remote Control lisent leurs serveurs.

## Démarrer

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc` lance Remote Control avec le compte `work`, et `ccam 2 rc` avec le compte qui porte le numéro 2 dans `ccam list`. `remote-control` est le nom long de `rc`. Un [raccourci](/features/shortcuts) fonctionne de la même façon : `ccwork rc` équivaut à `ccam work rc`. Lancez la commande dans le dossier où vous voulez travailler, puis ouvrez claude.ai/code ou l'application Claude en étant connecté au même compte Claude que `work`.

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

Les options placées après `rc` sont transmises telles quelles à Remote Control : `--name laptop` donne un nom à la session affichée dans claude.ai/code, et `--spawn worktree` démarre chaque nouvelle session dans son propre git worktree ([options de Remote Control](#remote-control-options)).

```sh
ccam --dry-run work rc
```

Placé avant le compte, `--dry-run` affiche la commande au lieu de l'exécuter ([options de ccam](#ccam-options-and-settings)).

## Options

Deux sortes d'options se côtoient ici : celles de ccam, qui se placent avant le nom du compte ou figurent dans les réglages de ccam, et celles de Remote Control, qui se placent après `rc` et parviennent telles quelles à Claude Code.

### Options et réglages de ccam

| Option ou réglage | Effet | Par défaut |
| --- | --- | --- |
| `--dry-run` (avant le compte) | Affiche l'environnement et la commande, ainsi que l'avertissement MCP s'il y en a un. Ne pose aucune question et ne copie rien | désactivé |
| `mcp_strategy = "sync"` en haut de `~/.config/ccam/config.toml` | Copie les serveurs du groupe dans `.claude.json` avant chaque lancement, Remote Control ou non : aucune question n'est jamais posée | `"flag"` |
| `ccam group leave <group> work` | Retire le compte du groupe qui partage les serveurs MCP avec lui. Les serveurs du groupe sont copiés dans son `.claude.json` comme s'ils étaient les siens : Remote Control les a donc, sans aucune question ; avec `--fresh`, le compte repart avec ses seuls serveurs | membre de `default` |

Quand le compte partage des serveurs MCP et que son `.claude.json` ne contient pas la liste actuelle du groupe, ou qu'un serveur copié en a disparu, ccam demande `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`. `y` les copie ; `N` ou Entrée démarre sans eux.

### Options de Remote Control

Tout ce qui suit `rc` revient à Claude Code. Voici les options de `claude remote-control` dans Claude Code 2.1.304 ; `ccam work rc --help` affiche la liste pour votre version.

| Option | Effet |
| --- | --- |
| `--name <name>` | Nom de la session affiché dans claude.ai/code |
| `--remote-control-session-name-prefix <prefix>` | Préfixe des noms de session générés (par défaut : le nom de la machine) |
| `-c`, `--continue` | Se rattacher à la dernière session que Remote Control a enregistrée pour ce dossier, dans un délai d'environ 4 heures |
| `--session-id <id>` | Se rattacher à une session précise |
| `--permission-mode <mode>` | Mode de permission des nouvelles sessions : `acceptEdits`, `auto`, `bypassPermissions`, `default`, `dontAsk` ou `plan` |
| `--spawn <mode>` | `same-dir` (par défaut), `worktree` (un git worktree par session) ou `session` (une seule session, Remote Control s'arrête avec elle) |
| `--capacity <N>` | Nombre maximal de sessions simultanées en mode `same-dir` et `worktree` (32 par défaut) |
| `--[no-]create-session-in-dir` | Créer une première session dans le dossier courant au démarrage (activé par défaut) |
| `--[no-]chrome` | Claude in Chrome pour les nouvelles sessions (désactivé par défaut) |
| `-d`, `--debug`, `--debug-file <path>`, `-v`, `--verbose` | Sortie de débogage et sortie détaillée |

ccam repère la commande de Claude Code comme Claude Code lui-même, en sautant les options et leurs valeurs : `ccam work rc --name laptop` et `ccam work --model opus rc` lancent donc tous deux Remote Control. Une option que ccam ne connaît pas est traitée comme une option sans valeur ; par précaution, placez `rc` juste après le nom du compte.

## Ce que fait ccam

Le lancement suit le chemin habituel ([Changer de compte](/features/launch)), avec une seule différence à l'étape MCP :

<!-- motion:launch-rc -->

1. ccam trouve le compte, vérifie ses liens de partage et localise `claude`, comme pour tout lancement.
2. Il constate que la commande est `rc` ou `remote-control` et omet `--mcp-config`.
3. Si le compte partage des serveurs MCP, ccam compare le `mcp.json` du groupe au `sync-stamp` de `~/.local/state/ccam/mcp/work/` et vérifie que chaque serveur du groupe figure encore dans `.claude.json`. Si `.claude.json` contient déjà les serveurs actuels, ou si le groupe n'en a aucun, il passe directement à l'étape 6.
4. Sinon, il nomme les serveurs qui manqueraient aux sessions :

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. Avec `y`, il sauvegarde `.claude.json`, prend le verrou de Claude Code, ajoute les serveurs du groupe à `mcpServers` et garde les autres serveurs du compte ; si le compte a son propre serveur portant le même nom qu'un serveur du groupe, ccam garde celui du compte et le signale. Avec `N`, sans terminal ou pendant que le compte tourne, il ne modifie rien et l'indique :

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. Il enregistre la session, fait pointer `CLAUDE_CONFIG_DIR` vers le dossier du compte et se remplace par `claude rc` avec `exec`.

Remote Control continue ensuite de tourner comme serveur. Chaque session qu'il démarre pour vous est un processus enfant de ce serveur et tourne donc sous `work` : avec la connexion, les paramètres et l'historique des conversations de `work`, et en puisant dans la limite d'utilisation de `work`. ccam considère le compte comme en cours d'exécution tant qu'un serveur Remote Control lancé par ccam tourne. Un serveur lancé directement avec `claude remote-control` ne compte que tant qu'il a des sessions : ccam ne voit pas un serveur qui n'en a encore aucune.

La simulation montre la différence. Un lancement normal transmet les serveurs du groupe en argument, mais pas Remote Control :

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## Pourquoi ce fonctionnement

**Remote Control n'accepte pas `--mcp-config`.** Pour un lancement normal, ccam transmet les serveurs du groupe à Claude Code sous la forme `--mcp-config=<path>` et n'écrit jamais dans les fichiers de Claude Code. `claude remote-control` refuse cette option avant son nom de commande et n'en accepte aucune après : avant ccam 0.6.0, `ccam work rc` échouait donc pour tout compte qui partageait des serveurs MCP. ccam omet désormais cette option.

**Ses sessions ne lisent les serveurs que dans `.claude.json`.** Les sessions que démarre Remote Control n'héritent pas des options de la ligne de commande. Le seul endroit où elles trouvent des serveurs MCP utilisateur est le `.claude.json` du compte. Ce fichier contient aussi les informations de connexion du compte et l'état de chaque dossier : ccam ne peut donc pas le remplacer par un lien vers une copie partagée, comme il le fait pour `settings.json`. Y copier les serveurs est le seul moyen de donner la liste partagée aux sessions.

**ccam demande avant d'écrire.** Avec la stratégie par défaut, « flag », ccam ne touche pas à `.claude.json` au lancement. Remote Control est le seul lancement où il doit y écrire : il demande donc d'abord, garde une sauvegarde et ne modifie que `mcpServers`. (En dehors des lancements, quitter ou rejoindre le partage MCP et `ccam mcp import` y écrivent aussi, comme leurs plans l'annoncent.)

**ccam n'écrit pas pendant que le compte tourne.** Claude Code réécrit `.claude.json` pendant une session, et une modification faite de l'extérieur serait perdue ou écrasée. C'est pourquoi ccam renonce à la copie dès qu'une session du compte tourne, y compris un autre serveur Remote Control ou Claude Code lancé sans ccam.

**Une seule question par changement.** Après une copie, `sync-stamp` contient l'heure de modification du `mcp.json` du groupe. ccam ne repose la question que si ce fichier change, par exemple après `ccam mcp add`, ou si un serveur copié a disparu de `.claude.json`. Si vous répondez `N`, aucune copie n'existe encore : la question revient donc à chaque lancement de Remote Control.

**`ccam mcp` tient les copies à jour.** En cas de conflit de noms, une entrée de `.claude.json` l'emporte sur `--mcp-config` : une ancienne copie masquerait donc une définition plus récente, même lors des lancements normaux. C'est pourquoi `ccam mcp add`, `add-json`, `remove` et `import`, ainsi que `ccam migrate`, mettent à jour les copies de chaque compte qui ne tourne pas, et le signalent quand une copie a changé :

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**Sans terminal, la réponse est non.** Remote Control tourne souvent depuis un script, un service ou `nohup`, où personne ne peut répondre. ccam démarre alors sans les serveurs au lieu d'attendre.

## Problèmes et solutions

### Les serveurs MCP partagés manquent dans les sessions Remote Control

Vous avez répondu `N` à la question, il n'y avait pas de terminal, ou le compte tournait. Arrêtez Remote Control, fermez les autres sessions du compte et relancez `ccam work rc` dans un terminal ; répondez `y`. Pour ne plus avoir la question, définissez `mcp_strategy = "sync"` dans `~/.config/ccam/config.toml`. Les serveurs d'une session ne changent pas tant qu'elle tourne : démarrez donc une nouvelle session après la copie.

### « Account work is running, so its .claude.json is left alone »

Une session de `work` est encore ouverte : un `ccam work` normal, un raccourci ou un autre serveur Remote Control. Quittez-la et relancez `ccam work rc`. Les sessions d'un autre compte ne comptent pas.

### ccam pose la question à chaque fois

Vous n'avez pas encore copié les serveurs. Répondez `y` une fois, ou définissez `mcp_strategy = "sync"`. Si vous ne voulez jamais de ces serveurs dans Remote Control, cessez de partager les serveurs MCP avec le compte, sans les garder : `ccam group leave default work --fresh`, ou placez MCP dans un groupe à part dont le compte ne fait pas partie. Un simple `ccam group leave` copie les serveurs du groupe dans le `.claude.json` du compte, et Remote Control les a alors.

### `ccam work rc` échoue aussitôt avec une erreur sur `--mcp-config`

Votre ccam est antérieur à la version 0.6.0 et transmet `--mcp-config` à Remote Control. Lancez `ccam update`. Avec un ccam à jour, la même erreur signifie qu'une option inconnue suivie d'une valeur précédait `rc`, et que ccam a pris cette valeur pour la commande ; placez `rc` juste après le nom du compte.

### Une modification faite avec `ccam mcp` n'atteint pas Remote Control

`ccam mcp add` et `remove` ne mettent à jour les copies que dans les comptes qui ne tournent pas, et le signalent : `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Arrêtez Remote Control et relancez-le ; ccam voit que `mcp.json` a changé et repose la question.

### Mon propre serveur est utilisé à la place de celui du groupe

Si le compte a son propre serveur portant le même nom qu'un serveur du groupe, la copie le laisse en place et le signale : `account work has its own MCP servers fs, so group default's servers with those names are not copied there`. Pour utiliser celui du groupe, supprimez celui du compte (`claude mcp remove -s user <name>`) ; pour donner votre version à tous les comptes, déplacez-la dans le groupe avec `ccam mcp import work <server> --force`. Les sauvegardes de `.claude.json` se trouvent dans `~/.local/state/ccam/mcp/work/backups/`, qui conserve les cinq plus récentes.

### Je veux retirer les serveurs copiés

`ccam mcp remove <server>` retire un serveur du groupe et de toutes les copies. Pour revenir à l'état d'avant la copie, restaurez la sauvegarde la plus récente de `~/.local/state/ccam/mcp/work/backups/` pendant qu'aucune session du compte ne tourne.

### Remote Control demande d'approuver le dossier, ou quitte sans terminal

L'approbation des dossiers est enregistrée compte par compte dans `.claude.json` : un dossier approuvé sous `personal` est donc nouveau pour `work`. Lancez `ccam work` une fois dans ce dossier et acceptez, puis démarrez-y Remote Control.

### « You must be logged in with a Claude account that has a subscription »

Remote Control exige une connexion avec un abonnement Claude. Vérifiez l'adresse e-mail du compte dans `ccam list`, et reconnectez-vous avec `ccam login work` si nécessaire.

### La session n'apparaît pas sur le téléphone

L'application Claude ou claude.ai/code est connectée à un autre compte Claude. Comparez ce compte avec l'adresse e-mail que `ccam list` affiche pour `work`.

### ccam signale qu'une autre session Claude Code partage l'historique des conversations dans ce dossier

Un autre compte du même groupe d'historique tourne dans le même dossier. Si des sessions des deux comptes poursuivent la même conversation, l'historique risque de s'emmêler. Répondez `y` seulement si elles travaillent sur des conversations différentes, ou démarrez Remote Control dans un autre dossier.

## Voir aussi

- [Changer de compte](/features/launch)
- [Serveurs MCP partagés](/features/mcp)
- [Partage entre comptes](/features/share)
- [Ajouter des comptes](/features/accounts)
