---
title: "Serveurs MCP partagés"
description: "Gardez une liste de serveurs MCP par groupe avec ccam mcp add, add-json, list, remove et import, transmise par --mcp-config ou synchronisée dans chaque compte."
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

Avec `ccam mcp`, vous ajoutez un serveur MCP une seule fois pour tous vos comptes, et avec `ccam mcp import`, vous partagez avec les autres comptes un serveur ajouté pendant une session. Claude Code garde les serveurs MCP utilisateur dans `.claude.json`, le fichier qui contient aussi la connexion du compte : ce fichier ne peut donc pas être partagé entre comptes. ccam conserve plutôt les serveurs partagés dans un fichier de groupe, `mcp.json`, qu'il transmet au lancement à chaque compte du groupe.

## Utilisation

`ccam mcp list` ne modifie rien et accepte `--dry-run` ; `add`, `add-json`, `remove` et `import` le refusent et ne modifient alors rien. `-h` ou `--help` après l'une de ces commandes affiche son aide.

### Ajouter un serveur

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

`ccam mcp add <name> -- <command>` ajoute un serveur local (stdio) : Claude Code exécute la commande qui suit `--`, avec ses arguments. `-e` ou `--env KEY=VALUE` donne une variable d'environnement à cette commande ; l'option peut être répétée.

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

`--url` ajoute un serveur distant, que Claude Code joint par le réseau. `--transport` indique comment : `http`, la valeur par défaut, ou `sse`. `--header 'Name: value'` envoie un en-tête HTTP avec chaque requête, par exemple un jeton, et peut être répété. `add` demande soit une commande après `--`, soit `--url`, et échoue sinon avec `a command to run (after --) or --url is required`. `--header` ne s'applique qu'aux serveurs `--url`, et `--env` qu'aux serveurs lancés par une commande.

Une modification s'applique à partir du lancement suivant de chaque compte ; les sessions en cours gardent les serveurs avec lesquels elles ont démarré :

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

Ajouter un nom que le groupe possède déjà remplace sa définition, et ccam affiche `updated` au lieu de `added`. Les serveurs n'atteignent un compte que s'il fait partie de ce groupe et que le groupe partage MCP (`ccam group set <group> --add mcp`) ; si ce n'est pas le cas, `add` le signale.

### Ajouter un serveur à partir de JSON

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

`ccam mcp add-json` accepte le même JSON que `claude mcp add-json`. La définition doit être un objet qui contient `command` ou `url`.

### Choisir le groupe

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g` ou `--group` place le serveur dans un autre groupe. Sans cette option, `add`, `add-json` et `remove` utilisent le groupe par lequel des comptes partagent MCP s'il n'y en a qu'un, et sinon `default`. `import` utilise toujours le groupe par lequel le compte partage MCP, et `list` affiche tous les groupes : `-g` ne change donc rien pour ces deux commandes.

### Lister et supprimer des serveurs

```sh
ccam mcp list
ccam mcp remove ctx
```

`ccam mcp list` affiche les serveurs de tous les groupes :

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

Sous les groupes, la commande nomme chaque serveur qui n'atteint pas les autres comptes :

- `only in account work: pg` pour un serveur qu'un compte a ajouté pour lui seul ;
- `only in account side, for /home/me/code/app only: notes` pour un serveur ajouté pour un seul dossier (`claude mcp add` sans option, voir plus bas) ;
- `account work has its own …, used in its sessions in place of the group's` quand un serveur propre à un compte porte le nom d'un serveur du groupe ;
- le `.mcp.json` de ce dossier, avec les comptes dans lesquels il attend une approbation (`waiting for approval in`) ;
- les serveurs signalés `in no account, only in ~/.claude.json (plain claude's)`, avec la commande [`ccam migrate --mcp`](/features/migrate) qui les copie.

`ccam mcp remove ctx` retire le serveur du groupe, ainsi que des copies que les lancements de Remote Control ont faites dans le `.claude.json` des comptes.

### Partager les serveurs propres à un compte

```sh
ccam mcp import work
ccam mcp import work gh --force
```

`ccam mcp import work` déplace les serveurs que seul `work` possède, y compris ceux qu'il a pour un seul dossier, vers le groupe par lequel il partage MCP, puis les retire de son `.claude.json` après une sauvegarde. Un serveur dont le nom désigne déjà une autre définition dans le groupe est ignoré. Avec `--force`, c'est la définition du groupe qui est remplacée, après une sauvegarde de l'ancien `mcp.json` ; `--keep-local` laisse les entrées dans le `.claude.json` du compte ([comment](#leaving-and-joining)).

## Fonctionnement

Les fichiers concernés :

- `~/.local/share/ccam/groups/<group>/mcp.json` : les serveurs partagés, `{"mcpServers": {…}}`, le format que lit `--mcp-config`. ccam l'écrit au moyen d'un fichier temporaire et d'un renommage, avec le mode `0600`, car les entrées de serveur contiennent souvent des clés d'API, et seulement sous le verrou `<group>/.mcp.json.lock` : deux commandes `ccam mcp add` lancées en même temps gardent ainsi toutes deux leurs serveurs.
- `~/.local/share/ccam/profiles/<name>/.claude.json` : le fichier propre à Claude Code, avec les serveurs du compte. ccam n'en lit que la valeur `mcpServers`, en cherchant cette seule clé, et n'analyse jamais le fichier entier lors d'un lancement.
- `~/.local/state/ccam/mcp/<name>/` : le fichier `seen`, le `sync-stamp` (avec un hachage de chaque copie écrite par ccam, pour distinguer une copie que personne n'a touchée d'une copie que vous avez modifiée), `sync-checked` (ce que la stratégie de synchronisation a vu en dernier), `kept` (les serveurs que le compte a gardés en quittant le partage MCP) et les sauvegardes de `.claude.json`.

ccam propose deux stratégies, que règle `mcp_strategy` dans `~/.config/ccam/config.toml`. La stratégie par défaut, « flag », passe par une option de la ligne de commande :

<!-- motion:mcp-flag -->

1. ccam trouve le groupe MCP du compte et vérifie, avec un seul `stat`, que le `mcp.json` du groupe existe, sans l'analyser.
2. ccam place `--mcp-config=<path>` juste après `claude`, avant vos propres arguments : vos propres `--mcp-config` ou `--strict-mcp-config` s'appliquent donc toujours par-dessus.
3. ccam vérifie si le `.claude.json` du compte a changé depuis le dernier lancement, et n'analyse ses serveurs que dans ce cas.
4. ccam se remplace par Claude Code (`exec`).

L'argument se place juste après `claude`, avant les vôtres :

<!-- motion:launch-mcp -->

Le chemin est transmis en un seul argument, `--mcp-config=<path>`, et non en deux. Le `--mcp-config` de Claude Code accepte plusieurs valeurs : `claude --mcp-config a.json "prompt"` lirait donc le prompt comme un second fichier de configuration et échouerait avec `MCP config file not found`. La forme en un seul argument évite ce problème, si bien que ce qui suit, prompt ou sous-commande, fonctionne. ccam lit la sous-commande de Claude Code dans les arguments comme le fait Claude Code, en sautant les options avec leurs valeurs, et omet l'option là où Claude Code la refuse : pour `remote-control` ou `rc` (voir plus bas), pour une commande de session en arrière-plan donnée en premier (`attach`, `logs`, `stop`, `kill`, `respawn`, `rm`) et pour `ccam work mcp list`, `get` et `remove`. Pour ces trois dernières, ccam nomme à la place les serveurs du groupe sur la sortie d'erreur standard :

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

Toutes les autres sous-commandes et toutes les sessions gardent l'option. Claude Code charge les serveurs de `--mcp-config` en plus de ceux du compte ; en cas de conflit de noms, l'entrée de `.claude.json` l'emporte. La stratégie « flag » n'écrit dans `.claude.json` que pour Remote Control, quand un compte quitte le partage MCP ou le rejoint ([voir plus bas](#leaving-and-joining)), et pour `ccam mcp import`.

`claude remote-control` (`rc`) n'accepte pas `--mcp-config`, et ses sessions ne lisent les serveurs que dans `.claude.json`. Pour `ccam work rc`, ccam omet l'option et, dans un terminal, demande s'il faut copier les serveurs du groupe dans `.claude.json`, avec une sauvegarde, comme le fait la stratégie `sync`. Il pose la question tant qu'aucune copie n'existe, puis uniquement quand le `mcp.json` du groupe a changé ou qu'un serveur copié a disparu ([Remote Control](/guides/remote-control#what-ccam-does)). Comme une telle copie l'emporte sur `--mcp-config` en cas de conflit de noms, `ccam mcp add`, `add-json`, `remove` et `import` mettent à jour les copies que détiennent les autres comptes du groupe :

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

La ligne `✓ Updated` n'apparaît que lorsqu'une copie a changé. Une copie créée par une ancienne version de ccam est mise à jour de la même façon, tout comme une copie faite par `ccam migrate`.

Un serveur ajouté pendant une session avec `claude mcp add` n'arrive que dans le `.claude.json` de ce compte. Sans option, `claude mcp add` utilise la portée locale : le serveur se charge pour ce seul compte, dans ce seul dossier (`-s user` le rend disponible pour le compte dans tous les dossiers). ccam ne peut pas le voir au moment où cela se produit, puisque Claude Code a déjà remplacé le processus ccam : il vérifie donc au lancement suivant. Le fichier `seen` contient la date de modification de `.claude.json` et les noms des serveurs déjà signalés. Quand la date diffère, ccam compare les noms avec ceux du groupe et affiche une seule fois une indication pour chaque nouveau serveur, sans attendre de saisie, quelle que soit la stratégie :

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

L'indication nomme aussi un serveur propre au compte qui porte le nom d'un serveur du groupe, puisque celui du compte l'emporte dans ses sessions.

Avec `mcp_strategy = "sync"`, les serveurs apparaissent dans `claude mcp list` et `/mcp` comme des serveurs utilisateur ordinaires, et ccam les écrit dans le `.claude.json` de chaque compte avant le lancement :

<!-- motion:mcp-sync -->

1. ccam compare la date de modification du `mcp.json` du groupe avec `sync-stamp`, et le `.claude.json` du compte avec ce qu'il a vu la dernière fois. Si aucun des deux n'a changé, rien d'autre ne se passe. Sinon, il vérifie aussi que chaque serveur du groupe se trouve encore dans `.claude.json`, et remet en place une copie disparue (`put back group default's MCP servers that were gone from account work's .claude.json: ctx`).
2. Il prend le verrou propre à Claude Code, le dossier `.claude.json.lock` situé à côté du fichier, créé avec `mkdir`. Il attend jusqu'à 2 secondes et considère comme périmé un verrou de plus de 10 secondes, comme le fait la bibliothèque de verrous de Claude Code.
3. Il sauvegarde le `.claude.json` actuel dans `backups/`, dans le dossier d'état, et conserve les 5 sauvegardes les plus récentes.
4. Il définit chaque serveur du groupe dans `mcpServers`, retire les serveurs qu'il avait écrits et que le groupe n'a plus, et n'écrit le fichier, de façon atomique et avec son mode d'origine, que si quelque chose a changé. Il ne modifie ou ne supprime que les copies qu'il a écrites et que personne n'a modifiées depuis. Si le compte possède son propre serveur portant le même nom qu'un serveur du groupe, ccam garde celui du compte et le signale une fois : `account work has its own MCP servers fs, so group default's servers with those names are not copied there`.
5. Il enregistre le nouveau tampon avec un hachage de chaque copie, et Claude Code démarre sans `--mcp-config`.

La synchronisation n'a pas lieu, avec le message `ccam: account work is already running, skipping MCP sync`, quand une session du compte est en cours, quelle que soit la façon dont Claude Code a été lancé, car Claude Code réécrit `.claude.json` pendant qu'il tourne. Une synchronisation qui échoue affiche `ccam: MCP sync failed (launching anyway): …`, et le lancement a lieu quand même.

### Quitter et rejoindre

Un compte qui cesse de partager MCP (`ccam group leave`, `ccam group set --remove mcp`, `ccam group remove --leave`) garde les serveurs du groupe : le plan les copie dans son `.claude.json`, avec une sauvegarde, et les serveurs du compte qui portent les mêmes noms restent en place. Avec `--fresh`, il n'en reçoit aucun, et le plan liste les serveurs qui cessent de se charger. Quand il rejoint de nouveau un groupe qui a ces serveurs, les copies conservées que personne n'a modifiées sont retirées, pour que les modifications ultérieures du groupe lui parviennent.

`ccam mcp import` déplace les serveurs propres à un compte vers son groupe :

<!-- motion:mcp-import -->

ccam lit les serveurs du compte, les siens et ceux qu'il a pour un seul dossier, et compare chacun au serveur du groupe qui porte le même nom, sans tenir compte de l'ordre des clés ni des espaces. Un serveur de dossier devient un serveur de groupe valable dans tous les dossiers (`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`) ; un même nom associé à deux définitions de dossier différentes est refusé. Les serveurs de plugin ne sont pas proposés, puisque le plugin les apporte lui-même. Un serveur que le groupe n'a pas, ou qu'il a avec la même définition, est copié. Un serveur différent est ignoré, car la définition du groupe est celle qu'utilisent tous les autres comptes :

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

Avec `--force`, le serveur du groupe est remplacé, et l'ancien `mcp.json` est d'abord sauvegardé dans `.ccam-backup/<time>/mcp.json`, à l'intérieur du dossier du groupe. ccam retire ensuite les entrées copiées du `.claude.json` du compte, les siennes et celles du dossier en une seule écriture, sous le même verrou et après une sauvegarde dans le dossier d'état. ccam garde le `mcp.json` du groupe verrouillé depuis sa lecture jusqu'au retrait de ces entrées, pour que personne ne retire le serveur du groupe entre-temps. C'est indispensable, car l'entrée du compte l'emporterait sur celle du groupe en cas de conflit de noms. Avec `--keep-local`, les entrées restent dans le `.claude.json` du compte.

## Sécurité et cas particuliers

- **Connexions.** Les serveurs qui se connectent par OAuth gardent leurs jetons dans le `.credentials.json` de chaque compte (`mcpOAuth`), pas dans la liste des serveurs : partager un serveur ne partage donc pas sa connexion. Connectez-vous une fois par compte avec `/mcp`. ccam ne copie jamais les connexions, pas plus que [`ccam migrate`](/features/migrate) : un jeton de renouvellement copié déconnecte tous ses autres détenteurs. [`ccam ext`](/features/ext) et `ccam doctor` nomment les serveurs auxquels un compte n'est pas connecté alors qu'un autre compte l'est, et `ccam next --continue` indique ceux qui manquent au nouveau compte. Le groupe ne reçoit jamais de fichier de connexion.
- **Comptes en cours d'exécution.** `import` copie vers le groupe, mais laisse en place les entrées propres à un compte en cours d'exécution, et le signale ; relancez la commande une fois la session terminée. La synchronisation saute les comptes en cours d'exécution. Les deux détectent aussi les sessions Claude Code lancées sans ccam.
- **Copies pour Remote Control.** La copie d'un compte en cours d'exécution reste intacte : `Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Avec `mcp_strategy = "sync"`, il n'y a rien à mettre à jour, car chaque lancement synchronise.
- **Fichiers abîmés.** Si `.claude.json` n'est pas du JSON valide, la synchronisation n'y touche pas et signale l'erreur. Si ccam ne peut pas prendre le verrou en 2 secondes, il signale `could not lock … (Claude Code is writing the file)`.
- **Comptes qui ne partagent pas MCP.** `import` refuse et vous indique de placer d'abord le compte dans un groupe qui partage MCP (`ccam group join <group> side`).
- **Noms de groupe.** `-g` n'accepte qu'un nom de groupe ; ce nom devient un dossier sous `groups/`, si bien que des noms comme `../x` sont refusés.

## Voir aussi

- [Partage entre comptes](/features/share)
- [Copier une configuration existante](/features/migrate)
- [Utiliser Remote Control avec ccam](/guides/remote-control)
- [Référence des commandes](/docs/commands)
