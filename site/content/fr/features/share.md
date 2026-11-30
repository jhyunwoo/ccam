---
title: "Partage entre comptes"
description: "Les groupes ccam partagent serveurs MCP, settings.json, CLAUDE.md, extensions et historique des conversations entre comptes Claude Code, sauf les connexions."
updated: 2026-11-29
order: 7
translation: machine
sourceHash: "737df85c56b7"
---

Chaque compte garde sa propre connexion. Tout le reste peut se partager au moyen de **groupes** : un groupe indique les éléments qu'il partage et les comptes qui en font partie, et ccam fait pointer les fichiers de chacun de ces comptes vers un même dossier, `~/.local/share/ccam/groups/<group>/`. Une modification faite dans un compte apparaît ainsi dans tous les autres.

## Ce qui peut être partagé

| Élément | Ce qui est partagé |
| --- | --- |
| `mcp` | les serveurs MCP : le `mcp.json` du groupe, transmis à Claude Code au démarrage ([Serveurs MCP partagés](/features/mcp)) |
| `settings` | `settings.json` : permissions, hooks, modèle, ligne d'état |
| `memory` | le `CLAUDE.md` global |
| `extensions` | `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/`, `rules/` |
| `history` | l'historique des conversations : `projects/` et `history.jsonl`, pour qu'un autre compte puisse poursuivre une conversation |

Votre premier compte crée le groupe `default`, qui partage tout sauf l'historique des conversations, et les comptes suivants le rejoignent, sauf indication contraire. Si aucun des groupes d'un compte ne partage un élément, cet élément reste dans le dossier propre au compte.

Les fichiers de connexion `.credentials.json` et `.claude.json` ne sont jamais partagés. ccam ne crée de liens que pour une liste fixe de chemins, et ces deux fichiers n'y figurent pas.

## Groupes

La modification la plus courante consiste à poursuivre dans un compte les conversations d'un autre. Ajoutez pour cela l'historique au groupe :

```sh
ccam group set default --add history
```

Tous les comptes de `default` partagent alors un même historique des conversations. Un compte peut appartenir à plusieurs groupes, mais chaque élément ne vient que d'un seul groupe. Pour partager l'historique entre `work` et `side` sans vos autres comptes, laissez l'historique hors de `default` et donnez à ces deux comptes un groupe à eux. Dans `config.toml`, cette configuration s'écrit ainsi :

```toml
[[group]]
name = 'default'
items = ['mcp', 'settings', 'memory', 'extensions']
members = ['personal', 'work', 'side']

[[group]]
name = 'team'
items = ['history']
members = ['work', 'side']
```

`ccam share work` montre ce que partage un compte, et par quel groupe. Les mêmes modifications se font dans l'onglet **Groups** du [tableau de bord](/features/dashboard) ; appuyez sur `s` sur un compte pour choisir ses groupes.

## Utilisation

Les comptes s'indiquent par leur nom ou leur numéro, et les éléments sous forme de liste séparée par des virgules, parmi `mcp`, `settings`, `memory`, `extensions` et `history`. Quand vous ajoutez un compte, `ccam add --group <group>` (à répéter au besoin) ou `--no-group` choisit ses groupes ([Ajouter des comptes](/features/accounts)).

### Voir les groupes

```sh
ccam group
ccam group show default
ccam share work
```

`ccam group` (ou `ccam group list`) liste les groupes, ce que chacun partage et ses comptes. `ccam group show default` y ajoute le dossier du groupe et ses serveurs MCP. `ccam share work` prend le point de vue inverse : ce que partage un compte, et par quel groupe.

```console
$ ccam group
Group    Shares                          Accounts
default  mcp settings memory extensions  personal, work, side
team     history                         work, side

$ ccam share work
Sharing for work
  mcp         MCP servers                        group default
  settings    settings.json                      group default
  memory      global CLAUDE.md                   group default
  extensions  agents, commands, skills, plugins  group default
  history     conversation history               group team
Groups: default, team. Change them with `ccam group`.
```

### Créer un groupe

```sh
ccam group add team --items history --members work,side
```

`ccam group add` crée un groupe qui partage les éléments indiqués avec `--items` entre les comptes indiqués avec `--members`. Vous pouvez omettre `--members` et ajouter des comptes plus tard avec `ccam group join`. Les copies que les comptes ont de ces éléments passent dans le dossier du groupe : la première le remplit, les autres y sont fusionnées, et chaque fichier qui diffère est gardé dans la sauvegarde du compte ([Quand un compte commence à partager](#when-an-account-starts-sharing)). `--from <account>` choisit la copie qui entre en premier ; sans cette option, le compte par défaut passe d'abord, puis les autres par numéro.

### Modifier ce que partage un groupe

```sh
ccam group set default --add history
ccam group set default --remove history --fresh
ccam group set team --items history,memory --from work
```

Avec `--add`, tous les comptes du groupe commencent à partager les éléments ; avec `--remove`, ils cessent de les partager. Les deux options peuvent s'employer ensemble. `--items`, lui, définit la liste complète et ne se combine avec aucune des deux. Un compte qui cesse de partager un élément garde une copie du contenu du groupe ; avec `--fresh`, il repart sans (un dossier importé en garde quand même une). `--from` fonctionne comme pour `ccam group add`.

### Ajouter et retirer des comptes

```sh
ccam group join team personal
ccam group join team personal --replace
ccam group leave team side
```

`ccam group join team personal` place `personal` dans `team` : ce compte commence alors à partager les éléments du groupe. Un compte qui reçoit déjà l'un de ces éléments d'un autre groupe est refusé ; `--replace` le retire d'abord de cet autre groupe. `ccam group leave team side` retire `side` du groupe : il garde une copie des éléments du groupe, serveurs MCP compris, ou repart sans eux avec `--fresh` ([Quand un compte cesse de partager](#when-an-account-stops-sharing)). Les deux commandes acceptent plusieurs comptes à la fois.

### Renommer et supprimer un groupe

```sh
ccam group rename team pair
ccam group remove pair --leave
```

`ccam group rename team pair` renomme le groupe dans la configuration seulement : rien ne bouge. `ccam group remove pair --leave` retire les comptes du groupe, chacun avec une copie de ses éléments, puis supprime le groupe ; sans `--leave`, un groupe qui a encore des comptes ne peut pas être supprimé ([détails](#renaming-removing-and-the-old-format)).

### Plans, questions et simulations

```sh
ccam --dry-run group set default --add history
```

Chaque commande qui déplace des données affiche un plan, vous interroge sur chaque fichier qui diffère de la copie du groupe, et demande `Proceed? [y/N]` avant de modifier quoi que ce soit :

```console
$ ccam group set default --add history
Plan (paths in /home/me/.local/share/ccam):
personal: +history (group default)
  move     projects, history.jsonl: profiles/personal → groups/default (first content of the group)
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/personal → groups/default
work: +history (group default)
  merge    new files in projects: profiles/work → groups/default
  conflict profiles/work/history.jsonl ↔ groups/default/history.jsonl: merge by line
  back up  projects, history.jsonl: profiles/work → profiles/work/.ccam-backup/20261023-213057
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/work → groups/default
  Note: projects: 1 file differs from the group's copy (-home-me-code-app/s1.jsonl); the group's is kept, the account's stays in profiles/work/.ccam-backup/20261023-213057/projects
Proceed? [y/N]
```

`--dry-run` affiche le plan et ne change rien ; `ccam group rename`, qui ne déplace rien, le refuse. `--prefer group|mine|merge` tranche tous les conflits de la même façon au lieu de poser la question. `-y` ou `--yes` exécute la commande sans rien demander : les conflits suivent alors `--prefer`, ou le choix par défaut de chaque fichier ([conflits](#how-it-works)).

## Quand un compte commence à partager

Quand un compte commence à partager un élément (parce qu'il rejoint un groupe, ou que son groupe ajoute cet élément), ccam :

1. affiche le plan de chaque fichier qu'il va déplacer, copier ou remplacer par un lien pour chaque compte, et demande confirmation avant de commencer ;
2. déplace les fichiers du compte dans le dossier du groupe si le groupe est encore vide, ou y ajoute les fichiers que le groupe n'a pas encore ;
3. quand un même fichier diffère, demande s'il faut garder la version du groupe, prendre la vôtre ou fusionner le JSON ;
4. conserve votre original dans `.ccam-backup/<time>/`, à l'intérieur du dossier du compte ;
5. remplace l'original par un lien vers le groupe.

Les fichiers de conversation portent le nom de leur ID de session : les historiques de plusieurs comptes se combinent donc sans conflit.

ccam ne modifie pas un compte pendant que Claude Code tourne avec ce compte, quelle que soit la façon dont la session a été lancée (sessions en arrière-plan comprises), car la session continue d'écrire dans les fichiers en cours de déplacement. Quittez-la d'abord. ccam vérifie de nouveau juste avant d'enregistrer : il repère donc aussi une session lancée pendant qu'il attendait votre réponse.

## Quand un compte cesse de partager

```sh
ccam group leave team work
ccam group set default --remove history
```

`ccam group leave team work` retire un compte d'un groupe, et `ccam group set default --remove history` met fin au partage d'un élément dans tout un groupe. Dans les deux cas, le lien est supprimé et le compte reçoit sa propre copie du contenu actuel du groupe ; les serveurs MCP du groupe vont dans le `.claude.json` du compte, à côté des serveurs qu'il a déjà. Ajoutez plutôt `--fresh` pour repartir de zéro ; le plan liste alors les serveurs MCP qui cessent de se charger. Un dossier importé comme `~/.claude` garde toujours une copie. Le groupe conserve son contenu pour les autres comptes.

## Copier une configuration existante

Si vous utilisiez Claude Code avant ccam, vos paramètres se trouvent dans `~/.claude` et vos serveurs MCP dans `~/.claude.json`. `ccam migrate` les copie dans un groupe, pour que tous les comptes qui partagent ces éléments en disposent :

```sh
ccam migrate
```

ccam montre ce qu'il va copier et demande d'abord confirmation. Il ne fait que lire `~/.claude`, ne copie jamais de connexion, et ne copie l'historique des conversations qu'avec `--history`. La page [Copier une configuration existante](/features/migrate) décrit la liste à cocher, les options et les connexions MCP.

## Serveurs MCP

Claude Code stocke les serveurs MCP dans `.claude.json`, avec la connexion : ce fichier ne peut donc pas être partagé. ccam conserve plutôt les serveurs de chaque groupe dans son `mcp.json`, et lance Claude Code avec `--mcp-config=<group>/mcp.json` :

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp list
```

Un serveur que vous ajoutez pendant une session avec `claude mcp add` reste dans ce compte ; au démarrage suivant du compte, ccam le nomme avec la commande qui le déplace vers le groupe (`ccam mcp import work gh`). Pour les serveurs qui se connectent par OAuth, la connexion est enregistrée avec celle de chaque compte : connectez-vous donc une fois par compte avec `/mcp`. La page [Serveurs MCP partagés](/features/mcp) décrit les commandes, la stratégie `sync` et Remote Control.

## Deux comptes dans le même dossier

Les comptes qui partagent l'historique des conversations écrivent dans les mêmes fichiers. Si vous lancez une seconde session Claude Code dans un dossier où un autre compte du même groupe tourne déjà, ccam vous avertit et vous demande s'il faut continuer.

## Fonctionnement

Les fichiers concernés :

- `~/.config/ccam/config.toml` : les entrées `[[group]]`, avec `name`, `items`, `members` et, quand le nom du dossier diffère, `dir`.
- `~/.local/share/ccam/profiles/<name>/` : le `CLAUDE_CONFIG_DIR` du compte.
- `~/.local/share/ccam/groups/<folder>/` : les copies partagées.

À la lecture de `config.toml`, ccam résout les groupes de chaque compte en un dossier par élément. Cette résolution prend environ 25 µs pour cinq comptes : un lancement continue donc de ne lire que `config.toml`. Une configuration dans laquelle un compte recevrait un élément de deux groupes est une erreur, et rien ne démarre tant qu'elle n'est pas corrigée.

Une modification travaille sur une copie de la configuration :

1. La commande modifie la copie, qui vérifie les règles.
2. ccam compare l'ancienne et la nouvelle configuration, et construit un plan pour chaque compte dont les éléments changent. Les plans sont construits l'un après l'autre, et chacun voit ce que les précédents vont placer dans les dossiers de groupe : seul le premier compte y déplace donc sa copie. La première copie du groupe vient, dans cet ordre : du dossier du groupe (s'il en a déjà une), du compte `--from`, du compte par défaut, puis des autres comptes par numéro.
3. ccam refuse si l'un de ces comptes est en cours d'exécution, quelle que soit la façon dont Claude Code a été lancé (``work is running; quit Claude Code there first, then change the groups (`ccam agents` lists the sessions)``), ainsi que sous Windows sans le Mode développeur si un fichier devait devenir un lien.
4. ccam tranche les conflits (en vous interrogeant, ou avec `--prefer`), affiche le plan et demande confirmation.
5. Juste avant d'enregistrer, ccam vérifie de nouveau. Si un compte a démarré pendant que ccam attendait vos réponses, la modification s'arrête ; elle s'arrête aussi si un autre processus ccam a modifié les mêmes groupes entre-temps (`the groups changed while this plan waited; nothing was moved, make the change again`). La nouvelle configuration est enregistrée avant tout déplacement, et la modification est notée dans `~/.local/state/ccam/group-change.json`. Si une étape s'interrompt à mi-chemin, la note reste : `ccam doctor --fix` termine la modification dans son ordre, avec les réponses que vous aviez données, étapes MCP comprises, et d'ici là aucune autre modification de groupe ne peut commencer (``the last group change stopped halfway; finish it with `ccam doctor --fix` first``).
6. Les étapes MCP passent en premier. Quand des comptes retirent les extensions d'un groupe, ccam fait pointer les listes de plugins du groupe vers le dossier du groupe partout où leurs chemins passent par le dossier d'un compte (`group plugin lists:` dans le plan). Les plans s'exécutent ensuite dans l'ordre. Chaque étape déplace des données vers le groupe ou vers le dossier de sauvegarde ; seuls les fichiers identiques à la copie du groupe sont supprimés au lieu d'être sauvegardés.

ccam tient une liste d'autorisation des chemins que couvre chaque élément. Rien de ce qui n'y figure pas ne peut atteindre un groupe. ccam désigne en outre `.credentials.json` et `.claude.json` comme jamais partagés, et s'arrête avec une erreur interne si l'un d'eux apparaît un jour dans la liste. L'élément `mcp` n'a pas de chemins : la liste des serveurs se trouve dans `.claude.json`, si bien que le [partage MCP](/features/mcp) passe par le `mcp.json` du groupe.

Voici ce qui arrive à un dossier, `projects/`, quand `side` commence à partager l'historique alors que le groupe a déjà du contenu :

<!-- motion:share-on -->

Si le groupe n'a encore rien à ce chemin, le compte est le premier à le partager, et son dossier y est déplacé tel quel. Sinon, chaque fichier qui manque au groupe y est déplacé, et les fichiers présents des deux côtés restent dans le dossier du compte : la version du groupe est donc conservée. Les fichiers identiques à ceux du groupe sont supprimés, et le plan nomme ceux qui diffèrent (`Note: projects: 1 file differs from the group's copy (…); the group's is kept, the account's stays in …`).

Le dossier d'origine part ensuite dans `.ccam-backup/<time>/`, à l'intérieur du dossier du compte, et un lien prend sa place. Si l'entrée du groupe est elle-même un lien vers l'entrée du compte qui rejoint le groupe, le contenu du compte va dans le groupe à la place de ce lien. Les fichiers de conversation portent le nom de leur ID de session : les historiques de plusieurs comptes se combinent donc sans collision. Les registres de `plugins/` contiennent des chemins absolus qui passent par le dossier du compte ; ccam les redirige vers le dossier du groupe et fusionne les entrées du compte dans un registre que le groupe possède déjà.

Quitter le partage inverse le lien :

<!-- motion:share-off -->

ccam copie d'abord le contenu actuel du groupe dans `.ccam-backup/incomplete-<name>`, dans le dossier du compte, et ne remplace le lien qu'une fois la copie terminée. Si la copie s'interrompt, le lien reste en place et `ccam doctor --fix` recommence la copie (le plan d'une telle reprise affiche `restore <entry>: … (copied back from the group before a stop)`). Le groupe conserve son contenu pour les autres comptes.

- ccam ne supprime le lien que s'il pointe encore vers le dossier des groupes, comme au moment où le plan a été créé. Un chemin qui a changé depuis, par exemple un vrai fichier à la place du lien, est laissé tel quel, et la modification s'arrête.
- Avec `--fresh`, la copie n'a pas lieu.
- Un compte qui fait passer un élément dans un groupe dont le dossier est encore vide y apporte une copie de ce qu'il voyait : il garde ainsi ses fichiers. Cette copie est préparée dans `<group>/.ccam-incomplete-<name>` jusqu'à ce qu'elle soit complète.
- Un compte qui cesse de partager MCP garde les serveurs du groupe : ils vont dans son propre `.claude.json` (une sauvegarde est conservée), sauf quand le compte a déjà un serveur du même nom, qui reste tel quel. Avec `--fresh`, le plan liste plutôt les serveurs qui cessent de se charger. Si le compte rejoint de nouveau le groupe, les copies que personne n'a modifiées sont retirées.
- Quitter `extensions` redirige aussi les listes de plugins du groupe vers le dossier du groupe, là où leurs chemins passaient par le dossier du compte qui part ; pour les autres comptes, les chemins réécrits mènent aux mêmes plugins.

Un fichier isolé présent des deux côtés avec un contenu différent constitue un conflit :

<!-- motion:share-conflict -->

Pour les fichiers isolés comme `settings.json`, c'est vous qui choisissez ; dans les dossiers, la copie du groupe reste, et le plan nomme les fichiers qui diffèrent. Les choix possibles dépendent du fichier ; le premier est celui par défaut :

| Fichier | Choix |
| --- | --- |
| `history.jsonl` | `merge by line`, `keep group`, `use mine` |
| Autres fichiers `.json` | `keep group`, `use mine`, `merge JSON` |
| Tout le reste | `keep group`, `use mine` |

`merge JSON` fusionne les objets récursivement, réunit les tableaux sans doublons et garde la valeur du groupe quand les deux côtés donnent à une même clé des valeurs différentes : les autres comptes ne voient ainsi aucun changement. Tous les choix sauf `keep group` enregistrent d'abord la copie du groupe dans le dossier `.ccam-backup/<time>/group/` du compte. Votre propre fichier va toujours dans la sauvegarde.

À chaque lancement, ccam compare chaque chemin de la liste avec les groupes du compte, en n'utilisant que `lstat` et `readlink`. Un lien manquant est créé sur-le-champ. Un vrai fichier là où devrait se trouver un lien, un lien qui pointe au mauvais endroit ou un lien périmé arrête le lancement et renvoie vers `ccam doctor --fix`.

### Renommage, suppression et ancien format

- `ccam group rename` ne modifie que la configuration. Le dossier garde son nom et le groupe l'enregistre comme `dir` : rien ne bouge et rien ne peut se perdre.
- `ccam group remove` refuse un groupe qui a des comptes, sauf si vous ajoutez `--leave`. Chaque compte garde alors une copie, et le dossier part dans `~/.local/share/ccam/trash/`, sauf si un autre groupe l'utilise.
- Avant les groupes, `config.toml` contenait une table `[profile.share]` par compte. ccam lit ce format comme des groupes, sans rien déplacer. Au premier enregistrement, il écrit le nouveau format et garde l'ancien fichier sous le nom `config.toml.bak`. Les éléments partagés par les mêmes comptes deviennent un seul groupe qui porte le nom du dossier ; les autres reçoivent des noms comme `default-history` et continuent d'utiliser le même dossier.

### Sous Windows

Windows ne crée de liens symboliques qu'en Mode développeur (Paramètres > Système > Pour les développeurs) ou pour un administrateur. Sans ce droit, un dossier partagé devient une jonction de répertoire, qui fonctionne de la même façon pour Claude Code. Un fichier partagé (`settings.json`, `CLAUDE.md`, `history.jsonl`) ne peut être qu'un lien symbolique : une modification de groupe qui en exige un est donc refusée avant tout déplacement. Pour la même raison, le premier `ccam add` crée sous Windows le groupe `default` avec seulement `mcp` et `extensions`, en le signalant, et `ccam add --group` vers un groupe qui partage les paramètres, la mémoire ou l'historique est refusé.

## En cas de problème

```sh
ccam doctor
ccam doctor --fix
```

Si un chemin partagé est devenu un fichier ordinaire, par exemple après que vous avez restauré une sauvegarde à la main, ccam s'arrête avant de lancer Claude Code et renvoie vers `ccam doctor --fix`. La réparation recrée le lien vers le groupe : le fichier devient la copie du groupe si le groupe n'en a pas ; sinon, le groupe garde sa propre copie, et la vôtre part dans une sauvegarde que `--fix` nomme. `ccam doctor --fix` termine aussi une modification de groupe interrompue à mi-chemin ([Vérifier et réparer](/features/doctor)).

## Sécurité et cas particuliers

- **Comptes en cours d'exécution.** Une modification est refusée tant que Claude Code tourne avec l'un des comptes qu'elle déplace, car la session continue d'écrire dans ces fichiers, que ccam l'ait lancée ou non (`claude` lancé directement, un IDE, des sessions en arrière-plan). La vérification est répétée juste avant l'enregistrement. Quitter un groupe ou en rejoindre un ne touche que le compte nommé ; quitter `extensions` réécrit aussi des chemins dans les listes de plugins du groupe, sans changer ce qu'ils désignent pour les autres comptes. `--dry-run` affiche tout de même le plan.
- **Sauvegardes.** Chaque plan reçoit son propre dossier `.ccam-backup/<time>/` dans le dossier du compte. ccam ne les supprime jamais.
- **Vos propres liens.** Si un chemin est déjà un lien que vous avez créé, par exemple vers un dépôt de dotfiles, et que le groupe est vide, ccam copie la cible du lien dans le groupe et déplace le lien lui-même dans la sauvegarde. La cible reste intacte.
- **Dossiers importés.** Un compte enregistré sur place avec `ccam import` (comme `~/.claude`) est modifié sur place : `claude` lancé directement voit donc aussi le changement, et le plan le signale. Quand ce compte quitte un groupe, il garde toujours une copie, même avec `--fresh`, et c'est ainsi que `ccam remove` le retire de ses groupes avant d'oublier le compte. Tant qu'il fait partie d'un groupe, ses fichiers partagés se trouvent dans le dossier du groupe : supprimez donc le compte (ou quittez les groupes) avant de supprimer `~/.local/share/ccam`.
- **Deux comptes dans un même dossier.** Les comptes qui partagent l'historique écrivent dans les mêmes fichiers. Quand un second compte démarre dans un dossier où un autre tourne déjà, ccam vous avertit et demande confirmation.
- **Modifications à la main.** Si `members` contient un nom qui n'est pas un compte, ccam l'ignore et `ccam doctor` le signale. Les noms `local`, `on`, `off` et `none` ne peuvent pas servir de noms de groupe.

## Voir aussi

- [Serveurs MCP partagés](/features/mcp)
- [Copier une configuration existante](/features/migrate)
- [Le tableau de bord](/features/dashboard)
- [Comment fonctionne ccam](/docs/how-it-works)
- [Référence des commandes](/docs/commands)
