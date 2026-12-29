---
title: "Référence des commandes"
metaTitle: "Référence des commandes ccam"
description: "Toutes les commandes et options de ccam, de ccam add et ccam <name> à ccam usage, ccam next et ccam doctor."
updated: 2026-12-30
order: 5
translation: machine
sourceHash: "ca733840b25d"
---

Placez `--dry-run` avant une commande pour voir ce qu'elle ferait sans rien exécuter, par exemple `ccam --dry-run work`. L'option fonctionne au lancement de Claude Code (`ccam <name>`, `ccam run`, `ccam next`, `ccam agent`, `ccam attach`, `ccam ccusage`) et avec `group`, `migrate`, `folder`, `shortcut`, `pick`, `config`, `update`, `uninstall` et `doctor --fix`. Les commandes qui ne font que lire, comme `list`, `usage`, `share` et `ext`, l'acceptent et ne modifient rien de toute façon. Les autres la refusent plutôt que de s'exécuter, `group rename` compris.

<!-- commands -->

## Ajouter et supprimer des comptes

- `ccam add` ouvre l'assistant : nom, connexion, groupes et raccourci.
- `ccam add work --group default --group team` ajoute `work` sans passer par l'assistant et le place dans les deux groupes.
- `ccam add side --shortcut ccside` crée en plus la commande `ccside`, qui lance `side`.
- `ccam add ci --no-login` crée `ci` sans connexion ; connectez-vous plus tard avec `ccam login ci`.
- `ccam add gw --api --base-url https://llm.example.com --auth bearer --key-from env:GW_KEY` ajoute un compte qui utilise une clé d'API au lieu d'une connexion Claude. ccam lit la clé à chaque lancement et ne la stocke jamais ([Comptes à clé d'API](/features/api)).
- `ccam add ci --token-from env:CLAUDE_TOKEN_CI` ajoute un compte qui se connecte avec un jeton obtenu par `claude setup-token`, lu de la même façon à chaque lancement ([Comptes à jeton setup-token](/features/api#setup-token-accounts)).
- `ccam login --expired` reconnecte l'un après l'autre tous les comptes dont la connexion ne fonctionne plus, y compris celles que Claude Code a effacées.
- `ccam logout side` déconnecte `side`, et demande d'abord confirmation quand les connexions aux serveurs MCP partent avec celle du compte.
- `ccam rename work job` renomme `work` en `job`. Sous macOS, le dossier garde son nom, car le trousseau range la connexion sous le chemin du dossier.
- `ccam remove side` demande confirmation, déconnecte un compte géré (dont ccam a créé le dossier, par opposition à un compte enregistré avec `ccam import`), sauf si un autre compte détient la même connexion, puis déplace son dossier dans `~/.local/share/ccam/trash`. Supprimer un compte importé le retire de ses groupes et laisse dans son dossier une copie de chaque élément partagé.
- `ccam import ~/.claude-old --name old` enregistre sous le nom `old` un dossier que vous avez déjà, sans le déplacer ; ccam ne déplace ni ne copie jamais de connexion.

Sans dossier, `ccam import` cherche `~/.claude` et `~/.claude-*` et pose la question pour chacun ; un dossier qui échoue est signalé par `Skipped <path>: <reason>`, et les autres sont enregistrés. Si le nom d'un dossier est déjà pris, importez ce dossier à part avec `ccam import <folder> --name <name>`.

`ccam rename`, `ccam remove` et les commandes `ccam group` refusent de modifier un compte tant que Claude Code tourne avec ce compte, quelle que soit la façon dont il a été lancé (sessions en arrière-plan comprises). Quittez d'abord la session. Ces commandes refusent aussi tant qu'une modification de groupe est inachevée : ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.

`ccam list --json` affiche chaque compte avec son numéro d'emplacement, son raccourci, son adresse e-mail et son dossier. Son tableau `groups` liste les groupes du compte, et son objet `share` associe chaque élément (`mcp`, `settings`, `memory`, `extensions`, `history`) au groupe d'où il vient, ou à `local`.

## Lancer Claude Code

`ccam <name|number> [arguments]` lance Claude Code avec ce compte. ccam ne lit pas les arguments qui suivent le nom : il les transmet à `claude` dans le même ordre, et l'entrée standard, le code de sortie et les signaux se comportent exactement comme avec `claude` lui-même. Un `--` après le nom est facultatif.

Avec des arguments mais sans nom de compte, comme dans `ccam -p "summarise"`, `ccam` utilise le compte défini pour le dossier courant, ou à défaut le compte par défaut :

- `ccam folder work ~/code/company` fait de `work` le compte utilisé dans `~/code/company` et dans tous ses sous-dossiers.
- `ccam folder` liste ces dossiers et le compte utilisé dans le dossier courant.
- `ccam folder --remove ~/code/company` supprime l'entrée de ce dossier.
- `ccam use work` fait de `work` le compte par défaut.

Placée avant le nom du compte, comme dans `ccam --fallback work -p "fix the tests"`, l'option `--fallback` sert aux exécutions `-p`/`--print`. Quand le compte atteint sa limite d'utilisation, ccam relance la même commande avec le compte connecté qui a le plus de marge et n'affiche que la sortie de l'exécution qui a abouti. Voir [Comptes par dossier](/features/folder) et [Relancer quand la limite est atteinte](/features/next#run-again-at-the-limit).

Placée avant le nom du compte, comme dans `ccam --no-auto-switch work`, l'option `--no-auto-switch` garde cette session sur son compte à une limite d'utilisation, tandis que `auto_switch = true` déplace les autres. Voir [Garder une session sur son compte](/features/auto-switch#keep-one-session-on-its-account).

Un raccourci comme `ccwork` lance son compte de la même façon : `ccwork --resume` fait la même chose que `ccam work --resume`. Voir [Raccourcis](/docs/commands#shortcuts) plus bas.

## Raccourcis

- `ccam shortcut work ccwork` crée le raccourci `ccwork` pour `work`, ou renomme celui qu'il a déjà.
- `ccam shortcut work` l'affiche.
- `ccam shortcut work --remove` le supprime.

Un raccourci est une commande dont vous choisissez le nom et qui lance Claude Code avec un compte donné. Comme `ccam work`, il transmet tous les arguments tels quels à Claude Code : `ccwork --resume` et `ccwork -p "hi"` fonctionnent donc comme prévu. Il s'agit d'un lien vers ccam dans `~/.local/bin`.

Les raccourcis sont facultatifs. L'assistant de `ccam add` propose d'en créer un, `ccam add <name> --shortcut <command>` en crée un sans rien demander, et `ccam list` affiche le raccourci de chaque compte, ou `-` s'il n'en a pas.

Les noms utilisent les caractères a-z, 0-9, `.`, `-` et `_`. Un nom ne peut être ni une commande ccam, ni le raccourci d'un autre compte, ni le nom d'un autre programme de votre `PATH`, ni un fichier de `~/.local/bin` que ccam n'a pas créé, comme votre propre copie de ccam ou un lien vers lui. Si un raccourci modifié à la main dans `config.toml` enfreint ces règles, vaut `claude` ou `ccam`, ou est attribué à deux comptes, le chargement de `config.toml` échoue avec le nom du compte en cause.

`ccam rename` conserve le nom du raccourci, et `ccam remove` supprime le raccourci avec le compte. `ccam shims install` recrée les liens de tous les comptes, par exemple après un déplacement de ccam ; un fichier qui bloque un raccourci n'empêche pas la création des autres.

## Utilisation et changement de compte

- `ccam usage` (ou `ccam u`) affiche l'utilisation sur 5 heures et sur la semaine de tous les comptes. `--watch` la redessine toutes les 60 secondes, `--json` la fournit aux scripts, et `--source claude` laisse Claude Code la consulter, si bien que ccam n'envoie aucun jeton. `--usable-first` place en tête les comptes qui ont de la marge.
- `ccam usage import` reprend l'utilisation mesurée par un autre ordinateur ([Utilisation depuis un autre ordinateur](/features/usage#usage-from-another-computer)).
- `ccam tokens` compte les jetons que chaque compte et chaque prompt ont envoyés et reçus au cours des dernières 24 heures, et ce que cela coûte aux prix de l'API ([`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens)).
- `ccam next --continue` poursuit la dernière conversation de ce dossier avec le compte suivant ; avec `--brief`, elle repart sous la forme d'une nouvelle conversation, à partir d'un résumé de la précédente.
- `ccam next --auto` lance le compte qui a le plus de marge. `--max-usage 80` privilégie les comptes sous 80 %, et `--wait` attend une réinitialisation quand aucun compte n'a de marge.
- `ccam next -c --auto --dsp` fait les deux et démarre Claude Code avec `--dangerously-skip-permissions`.
- `ccam pick` affiche pour un script le compte qui a le plus de marge, et `ccam "$(ccam pick)" -p "…"` lance un worker sur ce compte.
- `ccam agent "…"` exécute une tâche avec un autre compte, comme un sous-agent, et `ccam agent --resume <id> "…"` donne une suite à cet agent.
- `ccam agents` liste les sessions en arrière-plan de tous les comptes, et `ccam attach 49ec0028` en ouvre une, par son ID ou son nom, avec le compte qui l'a lancée.
- `ccam ccusage claude daily` présente les jetons et les coûts de Claude Code sur tous les comptes avec ccusage, et `ccam ccusage -a work blocks --active` affiche le bloc de 5 heures en cours d'un seul compte.

**Sièges Team et Enterprise.** Avec les choix automatiques (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, la touche `n` du tableau de bord et, si vous l'activez, [`auto_switch`](/features/auto-switch)), ccam passe aussi d'un siège à l'autre au sein d'une même organisation Claude Team ou Enterprise, ce qui peut enfreindre les conditions d'Anthropic. Lisez la [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) et renseignez-vous auprès de votre organisation et d'Anthropic avant de vous y fier.

- `next --auto`, `--fallback`, `ccam pick` et `ccam agent` choisissent de la même façon ([Comment ccam choisit un compte](/docs/account-selection)) : d'abord parmi les comptes sous `auto_max_usage` (`config.toml`, 100 par défaut), selon `auto_strategy` (`headroom`, `expiring`, `expiring-weekly` ou `balance` ; l'onglet Settings du tableau de bord le règle), en tenant compte de la fenêtre hebdomadaire du modèle de `--model`. Ils ne choisissent jamais de compte à 100 % (une fenêtre que Claude Code a signalée pleine compte pour 100 % jusqu'à sa réinitialisation) ni de connexion par clé d'API, et restent dans l'organisation du compte de départ (`--cross-org` ou `cross_org = true` pour chercher au-delà). Avec `use_priority = true`, les comptes dont le numéro de `priority` est le plus bas et qui ont encore de la marge passent en premier ([Priorité](/docs/account-selection#priority)).
- `--wait` prend sa valeur après `=` (`--wait=2h`) ; séparée par une espace, la valeur est refusée avec une indication. Quand aucun compte ne peut être choisi, ces commandes quittent avec le code 75 ou, avec `--wait`, attendent la réinitialisation du premier compte.
- `ccam next --continue` fait passer une conversation d'un compte à l'autre même s'ils ne partagent pas l'historique : Claude Code la copie alors dans le nouveau compte. Avec `--brief`, le nouveau compte démarre plutôt une nouvelle conversation, à partir d'un résumé de la précédente que ccam rédige sans faire appel à un modèle ([`--brief`](/features/next#brief)).
- Contrairement à `ccam <name>`, `ccam next` lit ses propres options : celles de Claude Code se placent donc après `--` ; sans ce séparateur, ccam s'arrête avec `unknown flag`.
- `ccam agent` exécute une tâche avec `claude -p` dans ce dossier, sous un autre compte que celui qui l'appelle, avec le mode de permission et le niveau d'effort de la session appelante, puis affiche la dernière réponse de Claude. Si ce compte atteint sa limite, la conversation continue avec un autre ([Sous-agents sur d'autres comptes](/features/agent)). Dans herdr ou l'application Herdr, `--pane` exécute plutôt la tâche comme un Claude Code interactif dans un nouveau volet ou un nouveau terminal, et peut aussi utiliser le compte appelant ([Dans herdr](/features/agent#in-herdr)).
- Dans Claude Code, la commande `/ccam:switch [account]` du plugin passe une conversation à un autre compte, et `ccam hook` est la commande qu'exécutent ses hooks.
- Avec `auto_switch = true` dans `config.toml` (Linux et macOS ; désactivé par défaut), le hook de limite met aussi fin à une session interactive lancée par ccam et la poursuit sur un autre compte qui a de la marge, mais seulement sur un compte du même type : un autre siège de la même organisation, ou une autre offre personnelle ([`auto_switch`](/features/auto-switch)).

Voir [Continuer quand la limite est atteinte](/features/next), [Choisir un compte pour les scripts](/features/pick), [Sous-agents sur d'autres comptes](/features/agent) et [Sessions en arrière-plan de tous les comptes](/features/agents).

## Réglages

- `ccam config` liste tous les réglages et leur valeur, et `ccam config --help` explique chacun d'eux.
- `ccam config set auto_max_usage 80` modifie un réglage, après avoir vérifié la valeur.
- `ccam config set work.auto false` exclut `work` des choix automatiques ; `ccam work` le lance toujours.
- `ccam config set work.slot 1` change le numéro de `work`. Un numéro déjà pris est échangé.
- `ccam config unset auto_max_usage` remet un réglage à sa valeur par défaut.

Les réglages d'un compte s'écrivent `<account>.<setting>` : `auto`, `max_usage`, `priority` et `slot`. `ccam config get <setting>` affiche une seule valeur pour un script, et `ccam config path` indique où se trouve `config.toml`. Ce que font les réglages des choix automatiques est expliqué dans [Comment ccam choisit un compte](/docs/account-selection#settings).

## Barre de menus et Claude Desktop

- `ccam menubar install` place l'utilisation de tous les comptes dans la barre de menus de macOS, avec [SwiftBar](https://github.com/swiftbar/SwiftBar) (`brew install swiftbar`). Le menu ouvre aussi Claude Code avec un compte, définit le compte par défaut et active ou désactive les choix automatiques pour un compte. `ccam menubar uninstall` le supprime.
- `ccam desktop work` ouvre une fenêtre Claude Desktop pour `work`, à côté de votre fenêtre habituelle et de celles de vos autres comptes. `ccam desktop` liste les fenêtres, et `ccam desktop work --delete` supprime le dossier de l'une d'elles.

`ccam desktop` est expérimental et fonctionne sous macOS et Windows. Chaque fenêtre est l'application installée, lancée sur un dossier de données propre avec `--user-data-dir`. Anthropic ne documente pas cette option pour Claude Desktop : une version ultérieure peut cesser de l'accepter. Connectez-vous une fois dans chaque fenêtre : ccam ne copie aucune connexion et ne vérifie pas avec quel compte vous vous connectez. Votre Claude Desktop habituel et ses données ne sont ni lus ni modifiés. Sous Windows, l'application doit être installée pour l'utilisateur, et une fenêtre fermée continue de tourner jusqu'à ce que vous choisissiez **File**, puis **Exit**.

## Partage

- `ccam group` liste les groupes, ce que partage chacun et ses comptes.
- `ccam group add team --items history --members work,side` crée le groupe `team`, qui partage l'historique des conversations entre `work` et `side`.
- `ccam group set default --add history` fait partager l'historique à tous les comptes de `default`.
- `ccam group join team personal` place `personal` dans `team`.
- `ccam group leave team side --fresh` retire `side` de `team` ; avec `--fresh`, le compte repart sans les éléments du groupe au lieu d'en garder une copie.
- `ccam share work` montre ce que partage `work`, et par quel groupe.

Un groupe partage des éléments entre ses comptes ; un compte peut appartenir à plusieurs groupes, mais chaque élément ne vient que d'un seul groupe. Voir [Partage entre comptes](/features/share).

## Copier une configuration existante

- `ccam migrate` copie `~/.claude` dans le groupe `default`.
- `ccam --dry-run migrate` affiche le plan sans rien copier.
- `ccam migrate ~/.claude-work --group work --settings --mcp` copie seulement `settings.json` et les serveurs MCP de `~/.claude-work`, dans le groupe `work`.
- `ccam migrate --history --yes` copie seulement l'historique des conversations, sans rien demander.

`ccam migrate` copie `settings.json`, `CLAUDE.md`, les extensions et les serveurs MCP utilisateur d'un dossier Claude Code dans un groupe, pour que tous les comptes qui partagent ces éléments les reçoivent. Le dossier est seulement lu.

- `--settings`, `--memory`, `--extensions`, `--mcp` et `--history` ne copient que les éléments indiqués. Sans ces options, une liste à cocher s'affiche dans un terminal, avec tout coché sauf l'historique des conversations ; ailleurs, tout est copié sauf l'historique des conversations.
- `--mcp` fonctionne aussi quand `~/.claude` est vide ou absent mais que `~/.claude.json` contient des serveurs.
- `-g` ou `--group` choisit le groupe.
- `-y` ou `--yes` copie sans rien demander et garde la copie du groupe quand un fichier diffère.

Les connexions MCP ne sont pas copiées, car une connexion copiée déconnecte ses autres détenteurs ; le plan nomme les comptes qui devront se connecter avec `/mcp`. Voir [Copier une configuration existante](/features/migrate).

## Serveurs MCP

- `ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code` ajoute, pour tous les comptes du groupe, un serveur qui exécute une commande.
- `ccam mcp add docs --url https://mcp.example.com/mcp --header "Authorization: Bearer $TOKEN"` ajoute un serveur distant, avec un en-tête envoyé à chaque requête.
- `ccam mcp add-json db '{"type":"stdio","command":"db-mcp"}'` ajoute un serveur à partir du JSON qu'accepte `claude mcp add-json`.
- `ccam mcp list` liste les serveurs de chaque groupe, ainsi que ceux qu'un seul compte possède.
- `ccam mcp import work gh` déplace dans son groupe le serveur `gh`, que seul `work` possède.
- `ccam mcp remove fs` retire un serveur du groupe.

`ccam mcp import <account>` déplace dans son groupe les serveurs que seul ce compte possède, y compris ceux qu'il n'a que pour un dossier (`claude mcp add` sans option), qui se chargent alors dans tous les dossiers. Un serveur dont le groupe utilise déjà le nom pour une autre définition est ignoré ; ajoutez `--force` pour remplacer la copie du groupe, que ccam sauvegarde d'abord.

## Maintenance

- `ccam doctor` vérifie l'installation de ccam sans rien modifier ; `ccam doctor --fix` répare ce qui peut l'être sans risque, avec des sauvegardes ([Vérifier et réparer](/features/doctor)).
- `ccam statusline install` affiche le nom du compte et son utilisation dans la ligne d'état de Claude Code.
- `ccam ext` montre les skills, commandes, serveurs MCP et hooks de chaque compte, et les problèmes qui les empêchent de se charger.
- `ccam shims install` recrée les liens des raccourcis.
- `ccam update` installe la dernière version de ccam, et `ccam update --check` indique seulement s'il en existe une plus récente.
- `ccam uninstall` supprime tous les comptes, les dossiers de ccam et ccam lui-même.
- `ccam version`, `ccam -v` et `ccam --version` affichent la version.
- `ccam completion bash` affiche un script de complétion pour bash ; `zsh`, `fish` et `powershell` fonctionnent de la même façon.

`ccam update` vérifie la somme de contrôle SHA-256 de la version avant de remplacer ccam, et `--version v0.2.0` installe une version précise. Un ccam installé avec le paquet `.deb` se met plutôt à jour avec apt. Voir [Mettre à jour](/docs/install#update).

`ccam uninstall` liste ce qu'il supprime et demande d'abord confirmation : tous les comptes, comme le ferait `ccam remove`, les commandes raccourcis, les dossiers de ccam et la commande `ccam`. Un dossier importé reste là où il est. Voir [Désinstaller](/docs/install#uninstall).

## Fichiers

| Chemin | Contenu |
| --- | --- |
| `~/.config/ccam/config.toml` | Les comptes, les groupes et les réglages (`theme`, `usage_source`, `relay`, `auto_switch`, `cross_org` …). Les réglages se placent en haut, au-dessus du premier `[[group]]`, `[[profile]]` ou `[[folder]]` : un réglage placé sous une table appartient à cette table ; ccam le signale donc à chaque lancement et dans `ccam doctor`, et les commandes qui enregistrent la configuration refusent tant qu'il n'a pas été déplacé. Quand ccam enregistre le fichier, il conserve les commentaires placés au-dessus et après les réglages, les tables et les comptes ; ceux d'un compte ou d'un groupe que vous renommez sont conservés aussi ; ceux d'un compte que vous supprimez disparaissent, tout comme les commentaires à l'intérieur d'une valeur qui s'étend sur plusieurs lignes |
| `~/.local/share/ccam/profiles/<name>/` | Le `CLAUDE_CONFIG_DIR` de chaque compte |
| `~/.local/share/ccam/desktop/<name>/` | Le dossier de données de la fenêtre Claude Desktop de chaque compte |
| `~/.local/share/ccam/groups/<group>/` | Paramètres, serveurs MCP, extensions et historique partagés |
| `~/.local/state/ccam/` | Cache d'utilisation, relevés de limite, verrous, notes et autres états (voir la liste sous le tableau) |
| `~/.local/bin/<shortcut>` | Commandes raccourcis comme `ccwork`, des liens vers ccam |

Le dossier d'état contient :

- le cache d'utilisation et les relevés de limite (`usage/<name>.json`, `usage/<name>.limit.json`) ;
- l'heure de dernière utilisation de chaque compte ;
- les marqueurs de session et les verrous (`locks/`) ;
- les raccourcis créés par ccam (`shortcuts.json`) ;
- une modification de groupe inachevée (`group-change.json`) ;
- ce que `~/.claude` et `~/.claude.json` contenaient la dernière fois que ccam les a consultés, pour que le tableau de bord ne propose que ce qui a changé depuis (`claude-home.json`) ;
- les notes que laissent `/ccam:switch` et le hook de limite (`handoff/<account>/<session>.json`) ;
- le moment où `ccam pick`, `ccam agent` ou `auto_switch` a choisi chaque compte pour la dernière fois (`picks/<name>` ; un choix compte pendant 2 minutes) ;
- le moment où une conversation est passée à un autre compte, et lequel, conservé 180 jours (`moves/<session id>`) ;
- les jetons de chaque heure que montre l'[onglet Tokens](/features/dashboard#the-tokens-tab) du tableau de bord (`token-hours.json`) ;
- les résumés de `--brief`, conservés 7 jours (`brief/<session>.md`) ;
- les conversations menées par `ccam agent`, conservées 30 jours (`agent/<session id>.json`).

Définir `XDG_CONFIG_HOME`, `XDG_DATA_HOME` ou `XDG_STATE_HOME` change l'emplacement de ces dossiers. Sous Windows, `~` correspond à `%USERPROFILE%` et les raccourcis sont des fichiers `<shortcut>.exe`.
