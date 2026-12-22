---
title: "Comment fonctionne ccam"
description: "Comment ccam range chaque compte dans son dossier, lance Claude Code en 4 ms environ, partage des fichiers par des liens et connaît l'utilisation de chacun."
updated: 2026-12-22
order: 3
translation: machine
sourceHash: "d1b119bdb5a0"
---

ccam est un lanceur. Il donne à chaque compte son propre dossier de configuration Claude Code, lance Claude Code avec ce dossier, puis se retire : Claude Code fait tout le reste comme d'habitude. Connaître les quelques éléments en jeu vous aide à prévoir le comportement de ccam : avec quel compte s'exécute une commande, ce que partagent les comptes, d'où viennent les chiffres d'utilisation et quand ccam continue de tourner.

## Un compte est un dossier

Claude Code garde sa connexion, ses paramètres et l'historique des conversations dans un seul dossier : `~/.claude` par défaut, ou celui que désigne `CLAUDE_CONFIG_DIR`. Un compte ccam est un dossier de ce type : `~/.local/share/ccam/profiles/<name>/` pour un compte créé par ccam, ou un dossier que vous avez enregistré sur place avec `ccam import`, comme `~/.claude`. La page [CLAUDE_CONFIG_DIR expliqué](/guides/claude-config-dir) détaille ce que contient ce dossier.

La connexion reste là où Claude Code l'a mise : dans le fichier `.credentials.json` du dossier ou, sous macOS, dans une entrée du trousseau liée au chemin du dossier. ccam ne copie ni ne déplace jamais de connexion. `~/.config/ccam/config.toml` liste les comptes, les groupes et les règles par dossier ; c'est le seul fichier de configuration que lit un lancement.

## Lancer Claude Code

Un lancement suit toujours les mêmes étapes, de la ligne de commande jusqu'à Claude Code :

<!-- motion:launch -->

1. ccam lit `config.toml` et trouve le compte par son nom ou son numéro. Sans nom, il prend le compte du dossier ou le compte par défaut ([Comment ccam choisit un compte](/docs/account-selection#starting-without-an-account-name)).
2. Il trouve l'exécutable `claude`. ccam met son chemin en cache dans `~/.local/state/ccam/claude-path`, avec la date de modification du fichier et un hachage de `PATH`, et ne parcourt de nouveau `PATH` que si l'un des deux change. `claude_bin` dans `config.toml` désigne un chemin de votre choix (`~/` y est développé) ; si ce chemin n'est pas un fichier exécutable, le lancement s'arrête avec `claude_bin X is not an executable file. Check claude_bin in config.toml` avant toute écriture. ccam refuse un `claude` qui serait ccam lui-même, car il tournerait en boucle.
3. Il vérifie les liens entre le dossier du compte et ses groupes, à raison d'un ou deux appels système par élément. Un lien manquant est créé sur-le-champ. Tout ce qui risquerait de faire perdre des données arrête le lancement et renvoie vers `ccam doctor --fix`.
4. Il ajoute les serveurs MCP du groupe sous la forme d'un seul argument `--mcp-config=<path>`, placé avant les vôtres ([Serveurs MCP partagés](/features/mcp)).
5. Il enregistre la session dans `~/.local/state/ccam/locks/profile-<name>/`, pour que les autres commandes ccam sachent que le compte est en cours d'exécution, et vous avertit si une autre session qui partage l'historique des conversations de ce compte tourne déjà dans le même dossier. Un enregistrement impossible à écrire n'empêche pas le lancement : `ccam: could not mark the session as running (…); starting Claude Code anyway`. Pour savoir si un compte tourne, ccam lit aussi les enregistrements que Claude Code tient lui-même dans le dossier du compte. Il repère donc également Claude Code lancé sans ccam : `claude` lancé directement, un IDE, les sessions en arrière-plan.
6. Il donne au terminal le titre `claude · <name>`, écrit l'heure du lancement dans `~/.local/state/ccam/last-used/<name>` et se remplace par `claude` avec `exec`.

Claude Code démarre avec `CLAUDE_CONFIG_DIR` défini sur le dossier du compte et `CCAM_PROFILE` sur son nom. ccam efface les valeurs héritées de ces variables, ainsi qu'un `CCAM_RELAY` hérité. Pour un `~/.claude` enregistré avec `ccam import`, il donne en plus une valeur vide à `CLAUDE_SECURESTORAGE_CONFIG_DIR` sous macOS et Windows, pour que le compte et `claude` lancé directement utilisent la même connexion enregistrée (dans le trousseau ou le Gestionnaire d'identification).

Puisque ccam se remplace par `claude`, il ne reste pas en mémoire. Vos frappes au clavier, les signaux et le code de sortie sont ceux de Claude Code, et les arguments lui parviennent tels que vous les avez tapés, sans jamais passer par une chaîne de shell. Windows n'a pas d'`exec` : ccam y démarre `claude.exe` comme processus enfant, avec le même environnement, les mêmes arguments et la même console, l'attend, puis quitte avec son code de sortie. Ctrl+C parvient directement à Claude Code par la console : ccam l'ignore donc pendant qu'il attend.

Le travail qui suit une session, par exemple repérer un serveur MCP ajouté avec `claude mcp add`, se fait au lancement suivant.

Un raccourci comme `ccwork` emprunte le même chemin. ccam le reconnaît au nom sous lequel il a été lancé, et `ccam <name>` à son premier argument ; seule une commande ccam comme `ccam usage` passe par l'analyseur de commandes complet de ccam :

<!-- motion:launch-route -->

ccam ajoute environ 4 ms avant le démarrage de Claude Code, pour un budget de 10 ms que `scripts/perf-check.sh` fait respecter. Pour voir la durée de chaque étape, définissez `CCAM_TRACE=1` :

```console
$ CCAM_TRACE=1 ccam --dry-run work >/dev/null
ccam trace: start                 2.830ms (total 2.830ms)
ccam trace: load config           0.397ms (total 3.227ms)
ccam trace: prepare               0.112ms (total 3.339ms)
ccam trace: check links           0.238ms (total 3.578ms)
ccam trace: prelaunch             0.083ms (total 3.661ms)
```

## Le partage par groupes

Un groupe partage des éléments choisis entre ses comptes au moyen d'un seul dossier, `~/.local/share/ccam/groups/<group>/`. Dans chaque compte, un élément partagé est un lien vers la copie du groupe : une modification faite dans un compte apparaît donc dans tous les autres. Ces éléments sont les serveurs MCP, `settings.json`, le `CLAUDE.md` global, les extensions (agents, commandes, skills, plugins, styles de sortie et règles) et l'historique des conversations. Votre premier compte crée le groupe `default`, qui partage tout sauf l'historique des conversations.

Les fichiers de connexion `.credentials.json` et `.claude.json` ne sont jamais partagés : ccam ne crée de liens que pour une liste fixe de chemins, et ces deux fichiers n'y figurent pas. Avant de déplacer quoi que ce soit, ccam affiche un plan et garde une sauvegarde de ce qu'il remplace. La page [Partage entre comptes](/features/share) décrit les groupes en détail.

## D'où viennent les chiffres d'utilisation

`ccam usage` interroge le point de terminaison d'utilisation d'Anthropic pour tous les comptes à la fois, chacun avec sa propre connexion, et attend au plus 3 secondes par compte. Les chiffres de moins de 60 secondes sont réutilisés. Quand un compte ne répond pas, ccam affiche les derniers chiffres enregistrés, y compris ceux que la ligne d'état a notés pendant que vous travailliez. Avec `usage_source = "claude"`, Claude Code consulte lui-même les chiffres et ccam n'envoie aucun jeton.

Quand Claude Code arrête une session à une limite d'utilisation, le plugin ccam enregistre quelle fenêtre était pleine et quand elle se réinitialise. Jusque-là, cette fenêtre compte pour 100 %, quoi que disent les autres chiffres, sauf si une consultation de l'utilisation faite au moins 5 minutes après la limite y montre de nouveau de la marge. ccam évite ainsi de choisir de nouveau ce compte trop tôt. La page [Utilisation de tous les comptes](/features/usage) décrit les sources, le cache et le relevé de limite.

## Le plugin Claude Code

Le [plugin ccam](/docs/install#claude-code-plugin) relie Claude Code à ccam :

- Un hook s'exécute quand un tour s'arrête à une limite d'utilisation. Il affiche une notification, enregistre la limite et note la conversation, pour que `ccam next --continue` reprenne exactement celle-ci. Si [`auto_switch`](/features/auto-switch) est activé, il lance aussi le passage à un autre compte.
- `/ccam:switch` note la conversation et termine le tour, pour qu'elle se poursuive avec un autre compte ([Continuer quand la limite est atteinte](/features/next#inside-claude-code)).
- `/ccam:usage` et `/ccam:ext` affichent dans Claude Code l'utilisation et les extensions de tous les comptes.
- Un skill explique à Claude comment se servir de ccam : quel compte a de la marge, comment confier du travail à un autre compte avec [`ccam agent`](/features/agent) et quand ne pas toucher aux réglages de ccam.

Sans le plugin, tout le reste fonctionne, mais dans une session interactive, ccam ne détecte une limite que par les chiffres d'utilisation ; `--fallback` et `ccam agent` continuent de lire la limite dans la sortie même de Claude Code.

## Quand ccam continue de tourner

Par défaut, plus rien de ccam ne tourne pendant que vous travaillez : il s'est remplacé par Claude Code. Il ne continue de tourner que dans les cas suivants :

- avec `relay = true` ou `auto_switch = true` (Linux et macOS), à côté de chaque session interactive, pour poursuivre la conversation avec un autre compte après `/ccam:switch` ou quand une limite est atteinte ([Relais](/features/next#relay)) ;
- avec `--fallback`, qui exécute `claude -p` comme processus enfant pour pouvoir relancer la commande avec un autre compte ([Relancer quand la limite est atteinte](/features/next#run-again-at-the-limit)) ;
- pour `ccam agent`, qui exécute `claude -p` avec un autre compte et affiche la réponse de Claude ;
- sous Windows, qui n'a pas d'`exec`, le temps d'attendre que Claude Code se termine.

## Ce que ccam ne fait jamais

- Il ne tourne jamais en arrière-plan et ne surveille pas votre utilisation. `auto_switch` n'agit que lorsque Claude Code a arrêté une session à sa limite.
- Il ne copie, ne partage ni ne transmet jamais de connexion, et ne copie jamais les connexions aux serveurs MCP. Il ne renouvelle un jeton d'accès expiré que dans le tableau de bord et avec `ccam usage --refresh`, et seulement pour les comptes qui ne tournent pas. Une connexion dans le trousseau macOS est renouvelée par Claude Code, que ccam démarre un instant.
- Il ne déplace pas les fichiers d'un compte pendant que Claude Code tourne avec ce compte : les modifications de groupe, les renommages et les suppressions sont refusés tant que vous n'avez pas quitté la session.
- Il n'intègre aucune télémétrie. De lui-même, il n'envoie que deux sortes de requêtes : les consultations de l'utilisation, chacune avec la connexion du compte concerné, et la recherche sur GitHub d'une version plus récente de ccam, que fait le tableau de bord.

## Les fichiers de ccam

- `~/.config/ccam/config.toml` : les comptes, les groupes, les règles par dossier et les réglages.
- `~/.local/share/ccam/profiles/<name>/` : le dossier Claude Code de chaque compte.
- `~/.local/share/ccam/groups/<group>/` : ce que partage chaque groupe.
- `~/.local/state/ccam/` : les caches d'utilisation et les relevés de limite, les heures de lancement, les marqueurs de session, les notes pour `ccam next --continue` et d'autres données d'état.
- `~/.local/state/ccam/claude-home.json` : ce que ccam a vu en dernier de `~/.claude` et de `~/.claude.json`, pour que le tableau de bord ne propose que ce qui a changé depuis.
- `~/.local/bin/<shortcut>` : les raccourcis, qui sont des liens vers ccam.

`XDG_CONFIG_HOME`, `XDG_DATA_HOME` et `XDG_STATE_HOME` déplacent ces dossiers. La [référence des commandes](/docs/commands#files) liste tous les fichiers.

## Voir aussi

- [Comment ccam choisit un compte](/docs/account-selection)
- [Changer de compte](/features/launch)
- [Partage entre comptes](/features/share)
- [CLAUDE_CONFIG_DIR expliqué](/guides/claude-config-dir)
