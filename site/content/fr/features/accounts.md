---
title: "Ajouter des comptes"
description: "Ajoutez des comptes Claude Code avec ccam add, même à distance, enregistrez vos dossiers avec ccam import, puis listez, renommez ou supprimez vos comptes."
updated: 2026-12-26
order: 1
translation: machine
sourceHash: "710d1d1f0a06"
---

Chaque compte ccam est un dossier de configuration Claude Code distinct, avec sa propre connexion. `ccam add` crée un compte et le connecte, et `ccam import` enregistre un dossier que vous avez déjà, comme `~/.claude`. Cette page explique aussi comment lister, renommer et supprimer des comptes.

## Utilisation

Partout où une commande attend `<name|number>`, vous pouvez indiquer le nom du compte ou son numéro d'emplacement (la colonne `#` de `ccam list`). `ccam list` et `ccam completion` ne modifient rien et acceptent donc `--dry-run`. Les commandes qui modifient les comptes (`add`, `login`, `logout`, `use`, `rename`, `remove` et `import`) le refusent avec `` --dry-run is not supported by `ccam add`; nothing was changed `` (le message nomme la commande).

### Ajouter un compte

```sh
ccam add
```

Lancé dans un terminal sans option, `ccam add` ouvre un assistant qui passe par ces étapes :

1. le nom du compte, sauf si vous l'avez déjà donné ;
2. la façon dont le compte se connecte : une connexion Claude tout de suite, une clé d'API ou une connexion Claude plus tard ;
3. les groupes à rejoindre, avec `default` coché (s'il n'existe encore aucun groupe, l'assistant montre ce que le groupe `default` partagera) ;
4. `Create a shortcut command for work? [y/N]` ;
5. un récapitulatif à confirmer.

`Esc` revient à l'étape précédente. Après le récapitulatif, ccam crée le compte et, si vous avez choisi de vous connecter à Claude tout de suite, lance `claude auth login`, qui ouvre la page de connexion dans votre navigateur.

```sh
ccam add work --shortcut ccwork
ccam add side --no-login --group default --group team
```

Avec l'une des options `--group`, `--no-group`, `--shortcut` ou `--no-login`, ou sans terminal (depuis un tube, par exemple), ccam passe l'assistant ; il faut alors donner un nom. ccam traite chaque option ainsi :

- `--shortcut <command>` : ccam vérifie que le nom de la commande respecte les [règles des raccourcis](/features/shortcuts) avant de créer quoi que ce soit, et crée la commande dans `~/.local/bin` en dernier. Sans cette option, aucun raccourci n'est créé.
- `--group <group>` : le compte rejoint ce groupe au lieu de `default`. Répétez l'option pour rejoindre plusieurs groupes. ccam crée `default` s'il n'existe pas, mais refuse tout autre groupe qui n'existe pas encore et renvoie vers `ccam group add`.
- `--no-group` : le compte ne rejoint aucun groupe et ne partage rien.
- `--no-login` : ccam crée le compte sans le connecter. Connectez-le plus tard avec `ccam login <name>`.
- `--api --key-from <source>` : le compte utilise une clé d'API au lieu d'une connexion Claude ([Comptes à clé d'API](/features/api)).

Un nom de compte fait de 1 à 32 caractères pris parmi `a-z`, `0-9`, `-` et `_`, et commence par une lettre ou un chiffre. Il ne peut pas être composé uniquement de chiffres, car `ccam 2` désigne l'emplacement 2. Il ne peut pas non plus être une commande ccam (`add`, `list`, `ls`, `run`, `use`, `next`, `usage`, `u`, `share`, `mcp`, `login`, `logout`, `rename`, `remove`, `rm`, `import`, `migrate`, `doctor`, `shims`, `shortcut`, `completion`, `help`, `version`, `statusline`, `update`, `uninstall`, `folder`, `pick`, `ext`, `group`, `groups`, `hook`, `agent`, `agents`, `attach`, `ccusage`), si bien que `ccam <name>` n'est jamais ambigu.

Le premier compte ajouté devient le compte par défaut. Sans `--group`, un nouveau compte rejoint le groupe `default`. Le premier compte crée ce groupe, qui partage les serveurs MCP, les paramètres, `CLAUDE.md` et les extensions ; voir [Partage entre comptes](/features/share). Sous Windows, ccam ne peut lier des fichiers qu'en Mode développeur. Sans ce mode, le premier compte crée `default` avec seulement `mcp` et `extensions`, et le signale (`Note: files can be linked on Windows only in Developer Mode (Settings > System > For developers), so group default shares only mcp, extensions. …`) ; ccam refuse alors `--group` avec un groupe qui partage les paramètres, la mémoire ou l'historique.

### Se connecter sur une machine distante

Par SSH, la partie de `claude auth login` qui se joue dans le navigateur peut échouer. Claude Code attend la connexion sur un serveur de rappel de la machine distante (`http://localhost:<port>/callback`), mais le navigateur qui termine la connexion tourne sur votre ordinateur : là, cette adresse ne mène nulle part, et le navigateur affiche une erreur comme `ERR_CONNECTION_REFUSED`. L'adresse contient pourtant le code à usage unique, que ccam peut donc transmettre :

<!-- motion:accounts-relay -->

ccam ne confie pas votre terminal à Claude Code. Il relie l'entrée standard de Claude Code à un tube et y recopie chaque ligne que vous tapez : un code collé à l'invite `Paste code here` de Claude Code arrive donc quand même. Quand une ligne est une adresse de rappel, ccam ne l'accepte que si l'hôte est `localhost`, `127.0.0.1` ou `[::1]`, si un port est indiqué, si le chemin est `/callback` et si `code` et `state` sont tous deux présents ; `http://` peut être omis. ccam envoie alors lui-même une requête à cette adresse, sur la machine distante, avec un délai maximal de 10 secondes et sans suivre les redirections, comme l'aurait fait le navigateur. La requête atteint le serveur de rappel du `claude auth login` en attente (la ligne en pointillés du diagramme). Claude Code reçoit le code et enregistre la connexion, sous Linux dans le fichier `.credentials.json` du dossier du compte. Une ligne collée ne peut jamais amener ccam à contacter un autre hôte.

Avant le début de la connexion, ccam affiche :

```text
On a remote machine? If your browser ends up on an http://localhost:…/callback page that does not load, paste that address here.
```

En cas de réussite, il affiche `→ Passed the sign-in to Claude Code on this machine.`

Pendant que la connexion attend une saisie dans un terminal, ccam désactive l'écho et le mode ligne du terminal et affiche un `*` pour chaque caractère tapé : un code ou une adresse de rappel collés n'apparaissent donc pas à l'écran. ccam gère lui-même l'édition de la ligne : `Enter` envoie la ligne, `Backspace` efface un caractère et `Ctrl+D` sur une ligne vide termine la saisie. Le terminal est restauré à la fin de la connexion, et aussi en cas de `Ctrl+C`, `SIGTERM` ou `SIGHUP`, qui continuent de mettre fin à ccam. Sans terminal sur l'entrée standard et la sortie d'erreur standard, les lignes sont recopiées telles qu'elles arrivent.

### Enregistrer un dossier existant

```sh
ccam import
ccam import ~/.claude-ops --name ops
```

`ccam import` enregistre un dossier là où il se trouve, dans la clé `dir` de `config.toml`, au lieu d'en créer un nouveau. Il ne le déplace ni ne le copie jamais : avec un jeton de renouvellement copié, les copies se déconnecteraient l'une l'autre.

Sans dossier en argument, la commande cherche les dossiers `~/.claude` et `~/.claude-*` non enregistrés et pose la question pour chacun ; `-y` ou `--yes` importe sans demander tous les dossiers trouvés. Le nom vient du dossier (`~/.claude` devient `main`, `~/.claude-work` devient `work`, `~/.claude-2` devient `acct2`). Si ccam ne peut pas en déduire un nom, ou si ce nom est déjà pris, il liste le dossier avec la commande `--name` à exécuter. Un dossier trouvé dont l'importation échoue est signalé par `Skipped <path>: <reason>`, et les autres sont importés.

`ccam import ~/.claude-ops --name ops` enregistre ce seul dossier sous le nom `ops` ; sans `--name`, le nom vient du dossier, comme ci-dessus. `--name` ne fonctionne qu'avec un dossier : `ccam import --name ops` est donc refusé avec `--name needs a folder: ccam import <folder> --name ops`.

ccam pose d'abord toutes ses questions, puis recharge `config.toml` et enregistre les dossiers : les modifications que d'autres commandes ccam ont enregistrées entre-temps sont ainsi conservées. Les lignes `✓` s'affichent après l'enregistrement.

Sans `CLAUDE_CONFIG_DIR`, Claude Code garde `.claude.json` dans votre dossier personnel, à côté de `~/.claude`. Quand vous importez `~/.claude` et qu'il n'a pas de `.claude.json` à lui, ccam crée donc le lien `~/.claude/.claude.json` vers `~/.claude.json`. `claude` lancé directement et `ccam main` voient alors le même compte.

Si `~/.claude` a son propre `.claude.json` en plus de `~/.claude.json`, ccam laisse les deux en place et le signale. `ccam main` utiliserait le fichier intérieur et `claude` lancé directement le fichier extérieur, chacun avec ses informations de connexion et ses serveurs MCP. Pour n'en garder qu'un, remplacez le fichier intérieur par un lien ([doctor](/features/doctor) le signale aussi).

Quand le dossier contient la même connexion qu'un compte déjà enregistré (un dossier copié), ccam le signale : le premier qui renouvelle la connexion déconnecte l'autre. Exécutez donc `ccam login <name>` avant de l'utiliser.

Un compte importé n'appartient à aucun groupe tant que vous ne l'ajoutez pas à l'un d'eux (`ccam group join <group> <name>`), et aucun raccourci n'est créé.

### Lister les comptes et choisir le compte par défaut

```sh
ccam list
ccam list --json
ccam use 2
```

`ccam list` (ou `ccam ls`) affiche l'emplacement, le nom, le raccourci, l'adresse e-mail, les groupes et la dernière utilisation, avec `*` devant le compte par défaut. L'adresse e-mail est celle de la connexion actuelle du dossier (d'après son `.claude.json`) ; si elle diffère de celle que ccam a enregistrée, cette dernière suit sous la forme `(was …)` :

```console
$ ccam list
   #  Name      Shortcut  Email             Groups        Last used
*  1  work      ccwork    user@example.com  default team  -
   2  personal  -         me@side.dev       default       -
```

```console
$ ccam list
   #  Name      Shortcut  Email                                     Groups   Last used
*  1  work      ccwork    other@company.com (was work@example.com)  default  2m ago
```

`ccam list` ajoute une colonne `Organization` quand les comptes appartiennent à plusieurs organisations (les offres personnelles y affichent `personal`).

`ccam list --json` affiche les comptes en JSON, pour les scripts. Chaque compte est un objet avec `slot`, `shortcut`, `name`, `email` (l'adresse de la connexion actuelle, comme dans le tableau), `default`, `dir`, `last_used` (absent si le compte n'a jamais été lancé), `groups`, `share`, `plan` et `org`. `share` associe chaque élément (`mcp`, `settings`, `memory`, `extensions`, `history`) au groupe dont il provient, ou à `"local"`.

`ccam use 2` fait du compte de l'emplacement 2 le compte par défaut, c'est-à-dire celui qui démarre quand vous ne nommez aucun compte et qu'aucun compte n'est attribué au [dossier](/features/folder). La commande ne change que `default` dans `config.toml` et n'accepte aucune option.

### Se reconnecter et se déconnecter

```sh
ccam login work
ccam login --expired
```

`ccam login work` reconnecte le compte existant `work`, comme le fait `ccam add` ([Fonctionnement](#how-it-works), étapes 5 et 6). Claude Code ne se sert de l'adresse e-mail que comme indication pour la page de connexion : vous pouvez donc vous retrouver connecté à un autre compte Claude qu'avant. ccam compare la nouvelle connexion avec `[profile.login]` et vous signale la différence (`ccam: this login is other@company.com, but work was dev@company.com before.`). Il garde la nouvelle connexion et vous indique comment revenir en arrière : ``To undo it, run `ccam login work` again and sign in as dev@company.com.``

Une connexion à un autre compte Claude efface aussi le [relevé de limite](/features/usage#the-limit-record) du compte, puisque ces limites étaient celles de l'autre compte Claude. Quand un autre compte ccam est connecté au même compte Claude, ccam vous avertit que les deux partagent leurs limites d'utilisation.

`ccam login --expired` connecte, l'un après l'autre, tous les comptes jamais connectés ou dont la connexion a expiré : jeton de renouvellement expiré, ou connexion effacée par Claude Code après un refus du serveur. Avant d'ouvrir le premier navigateur, la commande vérifie que `config.toml` peut être enregistré. `--expired` est la seule option de `ccam login`.

```sh
ccam logout side
```

`ccam logout side` exécute `claude auth logout` dans le compte et efface l'adresse e-mail enregistrée, mais garde la trace de la connexion, à laquelle la prochaine connexion sera comparée. Claude Code révoque la connexion et supprime ce qu'il conserve pour le compte, y compris les connexions aux serveurs MCP. ccam vous avertit donc et demande d'abord confirmation quand :

- le compte est connecté à des serveurs MCP ;
- le compte est en cours d'utilisation (ses sessions sont déconnectées elles aussi) ;
- le dossier d'un autre compte contient la même connexion (un dossier copié), que la déconnexion révoque également.

Par exemple :

```console
$ ccam logout side
Logging out also removes side's MCP server sign-ins (linear); sign in to them again with /mcp.
Log out side? [y/N]
```

`-y` ou `--yes` déconnecte sans demander. Pour passer à un autre compte Claude, `ccam login <name>` suffit, et les connexions MCP sont conservées.

### Renommer et supprimer des comptes

```sh
ccam rename side personal
ccam remove personal
```

`ccam rename side personal` renomme le compte `side` en `personal`. Son dossier, l'état que ccam conserve sous son nom et ses notes de session passent sous le nouveau nom. Le compte reste le compte par défaut s'il l'était, et sa commande raccourci garde son nom et continue de fonctionner. La commande n'accepte aucune option.

`ccam remove personal` demande d'abord confirmation. La commande déconnecte ensuite le compte si c'est ccam qui a créé son dossier, déplace ce dossier dans la corbeille, `~/.local/share/ccam/trash/`, et supprime le raccourci du compte. `-y` ou `--yes` supprime sans demander. Un compte enregistré avec `ccam import` garde son dossier et sa connexion ([Sécurité et cas particuliers](#safety-and-edge-cases)).

Les deux commandes refusent d'agir tant que Claude Code tourne avec ce compte. [Renommer et supprimer](#rename-and-remove) détaille ce qui est déplacé, dans quel ordre, et quand le dossier garde son ancien nom.

### Complétion dans le shell

```sh
ccam completion zsh > "${fpath[1]}/_ccam"
```

`ccam completion zsh` affiche un script de complétion zsh qui complète aussi les noms de comptes ; l'exemple l'enregistre dans le premier dossier du `fpath` de zsh. `bash`, `fish` et `powershell` fonctionnent de la même façon, et tout autre shell échoue avec `only bash, zsh, fish and powershell are supported`.

## Fonctionnement

Quand vous ajoutez un compte, ccam crée son dossier, l'inscrit dans ses groupes, enregistre la configuration, connecte le compte puis crée le raccourci, dans cet ordre. Pour `ccam add work --shortcut ccwork`, ccam suit ces étapes :

<!-- motion:accounts-add -->

1. ccam vérifie le nom et le raccourci avant de créer quoi que ce soit.
2. ccam crée `~/.local/share/ccam/profiles/work/` avec le mode `0700` et attribue au compte le plus petit numéro d'emplacement libre : le numéro d'un compte supprimé est donc réutilisé. Le premier compte devient le compte par défaut.
3. Le compte rejoint ses groupes (`default`, sauf si `--group` ou `--no-group` en décide autrement ; le premier compte crée `default`), et ccam crée dans le nouveau dossier, encore vide, les liens vers ces groupes, par exemple `settings.json` vers `groups/default/settings.json`. En cas d'échec, le nouveau dossier est supprimé, car un dossier resté en place bloquerait chaque nouvelle tentative avec `folder already exists`.
4. Le compte est enregistré dans `~/.config/ccam/config.toml` en passant par un fichier temporaire, `fsync` et `rename` : un plantage ne laisse donc jamais de configuration à moitié écrite.
5. ccam lance `claude auth login` avec `CLAUDE_CONFIG_DIR` pointant vers le dossier du compte, et `--email` avec la dernière adresse e-mail du compte pour préremplir la page de connexion. Si la connexion échoue, le compte est conservé ; ccam affiche l'erreur et vous invite à exécuter `ccam login work` plus tard.
6. ccam lit `oauthAccount` dans `profiles/work/.claude.json` : l'adresse e-mail, les identifiants du compte et de l'organisation, le nom de l'organisation et l'offre (`claude_max`, `claude_team` …). Ce fichier peut peser plusieurs mégaoctets : ccam y cherche donc cette seule clé au lieu d'analyser tout le fichier. Il conserve ces informations dans la section `[profile.login]` de `config.toml`.
7. ccam fait de `~/.local/bin/ccwork` un lien vers le binaire ccam, qui cherche `argv[0]` dans `config.toml` au démarrage, et note le lien dans `~/.local/state/ccam/shortcuts.json`. Si le lien ne peut pas être créé, le compte est quand même ajouté : ccam explique pourquoi (`Could not create shortcuts: …`) et le récapitulatif affiche `shortcut: ccwork (not created; see above)`.

Une connexion peut prendre plusieurs minutes, et un autre processus ccam peut enregistrer la configuration entre-temps. Les commandes qui attendent rechargent donc `config.toml`, y appliquent leur seule modification (ici, l'adresse e-mail) et enregistrent. Pour la même raison, `ccam remove` recharge la configuration après sa question.

### Renommer et supprimer

`ccam rename` et `ccam remove` agissent sur le dossier du compte et sur ce que ccam conserve ailleurs sous le nom du compte, à savoir :

- `~/.local/state/ccam/last-used/<name>` ;
- `~/.local/state/ccam/mcp/<name>` ;
- les caches d'utilisation `~/.local/state/ccam/usage/<name>.json` et `<name>.statusline.json` ;
- le relevé de limite `<name>.limit.json` ;
- les notes de session dans `~/.local/state/ccam/handoff/<name>/`.

`ccam remove work` les traite dans cet ordre :

<!-- motion:accounts-remove -->

1. `ccam remove` refuse d'abord si le compte est en cours d'utilisation, puis pose sa question, et vérifie de nouveau après votre réponse (pour repérer une session lancée pendant que la question attendait).
2. La commande vérifie que `config.toml` peut être enregistré avant de modifier quoi que ce soit.
3. Si le compte partage les extensions, ccam réécrit les fichiers `installed_plugins.json` et `known_marketplaces.json` du groupe, car Claude Code y enregistre des chemins de plugins absolus qui peuvent passer par le dossier de ce compte.
4. Un compte géré (dont ccam a créé le dossier, par opposition à un compte enregistré avec `ccam import`) est ensuite déconnecté : `claude auth logout` s'exécute dans son dossier, pour qu'aucune connexion valide ne reste dans la corbeille (ni, sous macOS, dans un élément du trousseau nommé d'après le dossier, dont hériterait un futur compte du même nom). Cette étape est sautée pour un compte à clé d'API, et quand le dossier d'un autre compte contient la même connexion, que la déconnexion révoquerait aussi. Si la déconnexion échoue, ccam le signale et poursuit la suppression.
5. ccam déplace le dossier vers `~/.local/share/ccam/trash/<name>-<time>/`, retire le compte de `config.toml`, supprime les chemins ci-dessus pour qu'un futur compte du même nom n'en hérite pas, puis supprime le lien du raccourci : `✓ side removed (folder moved to /home/you/.local/share/ccam/trash/side-20261023-212306; logged out first)`.

Si `config.toml` ne peut finalement pas être enregistré, le dossier revient de la corbeille. Pour récupérer un compte supprimé, remettez son dossier en place depuis la corbeille et reconnectez-vous.

`ccam rename` renomme le dossier et, dans son `plugins/`, remplace l'ancien dossier par le nouveau dans les chemins des plugins. La commande fait passer les chemins ci-dessus sous le nouveau nom et garde le compte comme compte par défaut s'il l'était. Elle met aussi à jour les notes de session, pour que `ccam next --continue` continue de les trouver. La commande raccourci garde son nom. Si la réécriture des plugins échoue, ou si `config.toml` ne peut pas être enregistré, le dossier reprend son ancien nom.

Sous macOS, et sous Windows quand Claude Code conserve les connexions dans le Gestionnaire d'identification, le dossier lui-même garde son ancien nom : la connexion et les connexions MCP sont stockées sous le chemin du dossier, et un dossier déplacé serait déconnecté. La configuration enregistre alors le dossier dans `folder`, à côté du nouveau nom, et ccam affiche `its folder stays …: the macOS Keychain keeps the login under the folder's path`.

## Sécurité et cas particuliers

- `ccam rename` et `ccam remove` refusent d'agir tant que le compte est en cours d'utilisation, avec ``work is running; quit its Claude Code sessions first (`ccam agents` lists them, `ccam work stop <id>` ends a background one)``, car la session continue d'écrire dans le dossier. La vérification couvre Claude Code quelle que soit la façon dont il a été lancé : par ccam, avec `claude` lancé directement, depuis un IDE, en session en arrière-plan ou par le démon de ces sessions.
- `ccam rename`, `ccam remove` et `ccam logout` refusent pendant qu'un autre processus ccam renouvelle ou modifie cette connexion : ``another ccam process is using the login of work right now (a refresh, rename, remove or logout); try again in a moment``.
- Pendant qu'un autre processus ccam modifie les groupes, `ccam rename` et `ccam remove` refusent avec `another ccam process is changing the groups right now; try again when it is done` ; après une modification interrompue à mi-chemin, avec ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.
- Sur un compte importé, `ccam remove` conserve le dossier et sa connexion, pour `claude` lancé directement. Si le compte appartient à des groupes, il les quitte d'abord comme avec `ccam group leave` : chaque élément partagé devient, dans le dossier, une copie de celui du groupe, et les serveurs MCP du groupe vont dans son `.claude.json`. ccam annule ensuite l'enregistrement du compte : `✓ main unregistered (folder ... left in place; it left its groups with a copy of what they share)`. Les sauvegardes de son `.claude.json` créées par ccam sont déplacées dans `<folder>/.ccam-backup/mcp-<time>` ; si elles ne peuvent pas l'être, elles restent dans `~/.local/state/ccam/mcp/<name>/backups`, et le message le précise. Votre `~/.claude` n'est pas mis à la corbeille.
- Deux comptes ne peuvent pas partager le même dossier : un `config.toml` qui nomme deux fois le même dossier ne se charge pas.
- `ccam add` refuse un nom dont le dossier existe déjà dans `profiles/`, et renvoie vers `ccam import`. Sous macOS, il s'arrête aussi quand le trousseau contient encore, pour le chemin du nouveau dossier, une connexion ou des connexions MCP laissées par une ancienne version de ccam, et indique la commande `security delete-generic-password` qui les supprime. Si `config.toml` ne peut pas être enregistré, le nouveau dossier est supprimé.
- `ccam import` refuse un dossier déjà enregistré, un chemin qui n'est pas un dossier et un nom déjà pris. ccam avertit aussi quand le dossier est une copie de `~/.claude` (même connexion), même si `~/.claude` n'est pas lui-même enregistré.
- `ccam logout` demande d'abord confirmation quand le compte est en cours d'utilisation ; `ccam login` ne vérifie pas.
- Si le relais de connexion ne peut pas joindre Claude Code, par exemple parce que la connexion est déjà terminée, il affiche `ccam: could not pass the sign-in to Claude Code:` suivi de la raison. Une erreur HTTP signifie généralement que le code a expiré : relancez la connexion.

## Voir aussi

- [Première configuration](/docs/quick-start)
- [Changer de compte](/features/launch)
- [Commandes raccourcis](/features/shortcuts)
- [Partage entre comptes](/features/share)
- [Comptes à clé d'API](/features/api)
