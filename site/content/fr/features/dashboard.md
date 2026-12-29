---
title: "Le tableau de bord"
description: "Dans un terminal, ccam ouvre un tableau de bord plein écran : comptes, groupes, règles de dossier, extensions et vérifications. Un plan précède tout changement."
updated: 2026-12-30
order: 10
translation: machine
sourceHash: "a910039104e5"
---

Sans argument, `ccam` ouvre un tableau de bord plein écran lorsque l'entrée et la sortie standard sont un terminal ; sinon, il affiche la même chose que `ccam list`. Le tableau de bord présente chaque compte avec son utilisation et ses groupes, et fait tout ce que font les commandes : lancer un compte, en ajouter un, se connecter, modifier les groupes, définir des règles de dossier, lister les sessions en arrière-plan, vérifier et réparer. Il se ferme quand vous lancez un compte ou que vous vous rattachez à une session en arrière-plan. Pour ajouter un compte ou vous connecter, il vous cède le terminal un instant, puis revient.

```console
 ccam v0.14.0 · 3 accounts · 2 groups               ✔ default · ▸ this folder · • running

 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Your Claude accounts and their usage limits; enter launches the selected one.

 All accounts (2 of 3)  5-hour ████░░░░  48%   Weekly ██████░░  70%   Fable ████░░░░  49%
    # Account       5-hour        Weekly        Fable         Last  Groups
   1. personal ✔  ↻  72% 1h 40m    41% 3d 6h     88% 3d 6h    -     default
 ❯ 2. work      ▸•   25% 4h 12m   100% 22m       10% 5d 2h    -     default team
   3. side          ✘ not logged in                           -     no group

 enter to launch · n for most room · r to refresh · a to add · ? for shortcuts
```

Sous les noms des onglets, une ligne résume en une phrase à quoi sert l'onglet affiché. Dans un terminal plus large, l'onglet Accounts montre aussi l'adresse e-mail de chaque compte. Dans un terminal d'environ 92 colonnes ou plus, la fin de la ligne des onglets indique, quel que soit l'onglet, si [`auto_switch`](/features/auto-switch) est activé (Linux et macOS ; Windows l'ignore) ; l'[onglet Settings](#the-settings-tab) l'active ou le désactive. Dans ce cas, l'onglet Health liste les conditions qui ne sont pas encore remplies : Claude Code 2.1.214 ou plus récent, et le plugin ccam activé dans chaque compte qui se connecte avec un abonnement Claude. Tant que les [priorités](/docs/account-selection#priority) sont activées, la ligne des onglets indique aussi `priority on` quand il y a de la place, et l'onglet Accounts ajoute une colonne `Prio` (`-` si aucune). Quand les comptes sont choisis selon une [stratégie](/docs/account-selection#choosing-by-usage) autre que celle par défaut, la ligne des onglets la nomme quand il y a de la place : `by weekly reset`, `by 5-hour reset` ou `by balance`. Un terminal étroit supprime d'abord `priority on`, puis la stratégie.

À chaque ouverture, le tableau de bord demande en arrière-plan à GitHub s'il existe une version plus récente de ccam. Le premier affichage n'attend jamais la réponse, et rien ne s'affiche si vous êtes hors ligne. Quand une nouvelle version existe, une ligne sous le titre la recommande :

```console
 ● ccam 0.10.2 is available (you have 0.10.1) · press U to update
```

`U` demande confirmation, puis met ccam à jour comme [`ccam update`](/features/update) : la version est vérifiée avec ses sommes de contrôle SHA-256 et remplace ccam en une seule étape. Le tableau de bord ouvert reste celui de l'ancienne version : quittez-le et relancez `ccam`. Si la mise à jour ne peut pas se faire ici, par exemple pour un ccam installé avec le paquet `.deb`, le tableau de bord affiche le même conseil que `ccam update` et continue de la proposer.

Le premier affichage ne lit que `config.toml` et prend bien moins de 100 ms ; les chiffres d'utilisation s'ajoutent à mesure que chaque compte répond. Chaque limite a sa colonne : la fenêtre de 5 heures, la fenêtre hebdomadaire tous modèles confondus et la fenêtre hebdomadaire propre à Fable ; `-` signifie que le compte n'a pas cette fenêtre. Une colonne affiche le pourcentage consommé et le temps restant avant la réinitialisation de la fenêtre (`1h 40m`, `3d 6h`), qui continue de décroître tant que le tableau de bord reste ouvert ; à partir d'environ 94 colonnes, une barre précède aussi le pourcentage. Un pourcentage passe au jaune à 80 % et au rouge à 100 %. `↻` signale un compte qui dispose d'une réinitialisation de limite inutilisée, que la commande `/limit-reset` de Claude Code peut consommer. ccam ne le sait que par ce que Claude Code a enregistré dans le dossier du compte la dernière fois qu'il y a tourné, et seulement si c'était il y a moins de trois jours : un compte sans ce symbole peut donc en avoir une malgré tout, et le tableau de bord ne peut pas dire combien. Si une consultation échoue, les valeurs en cache s'affichent en grisé. Une fenêtre que Claude Code a signalée pleine reste affichée à 100 % jusqu'à sa réinitialisation.

Un compte dont le jeton d'accès a expiré, comme après quelques heures sans utilisation, affiche d'abord ses valeurs en cache en grisé ; ccam renouvelle entre-temps le jeton, comme le fait [`ccam usage --refresh`](/features/usage#expired-logins), puis affiche les valeurs à jour. Si le jeton n'a pas pu être renouvelé, les valeurs restent grisées, ou un `⚠ token expired` discret s'affiche s'il n'y en a pas. En dehors du trousseau macOS, par exemple, ccam ne renouvelle pas la connexion d'un compte qui tourne. Quand le dossier d'un autre compte contient la même connexion, ccam ne la renouvelle que si vous appuyez sur `r`, car le renouvellement déconnecte l'autre compte. `⚠ login expired` signifie que le compte a besoin de `ccam login`.

Avec au moins deux comptes, la ligne au-dessus du tableau indique quelle part des limites de tous les comptes est utilisée : pour chaque fenêtre, la moyenne des pourcentages des comptes qui la signalent, un compte à sa limite comptant pour 100 %. `All accounts (2 of 3)` signifie qu'un compte n'a pas de données (chargement en cours, compte déconnecté ou clé d'API) ; pour Fable, seuls comptent les comptes qui ont une fenêtre Fable. Dans un terminal de moins d'environ 75 colonnes, cette ligne affiche ses pourcentages sans barres, et en dessous d'environ 62 colonnes elle commence par `All (2 of 3)`. Quand tous les comptes ne tiennent pas à l'écran, cette ligne et les en-têtes de colonnes restent au-dessus d'eux, et `↑ 2 more` et `↓ 1 more` comptent les comptes hors de vue.

## Onglets

| Onglet | Contenu | Touches |
| --- | --- | --- |
| Accounts | numéro, nom, adresse e-mail, utilisation sur 5 heures, hebdomadaire et Fable avec le temps restant avant chaque réinitialisation, dernière utilisation, groupes ; `✔` le compte par défaut, `▸` le compte de ce dossier, `•` en cours d'exécution (y compris Claude Code lancé sans ccam : `claude` lancé directement, un IDE, les sessions en arrière-plan et leur démon), `↻` une réinitialisation de limite inutilisée disponible | ci-dessous |
| Agents | ce que liste [`ccam agents`](/features/agents) : les sessions en arrière-plan et les sessions ouvertes de tous les comptes, avec leur état, leur dossier et leur heure de démarrage (voir plus bas) | `enter` se rattacher (comme `ccam attach`), `x` arrêter, `r` recharger |
| Tokens | les jetons envoyés et reçus par heure ou par jour, pour tous les comptes ou pour un seul, sous forme de graphique et de tableau (voir plus bas) | `d` heures ou jours, `a` compte suivant, `↑`/`↓` se déplacer, `r` recompter |
| Groups | chaque groupe, ce qu'il partage et ses comptes, ainsi que les comptes sans groupe | `enter` modifier, `n` créer, `e` renommer, `x` supprimer |
| Folders | les règles [`ccam folder`](/features/folder) et celle qui s'applique ici, même si vous avez atteint le dossier par un lien symbolique (les nouvelles règles sont enregistrées avec les liens résolus) | `n` utiliser un compte ici, `enter` modifier, `x` supprimer |
| Extensions | ce que montre [`ccam ext`](/features/ext) : chaque extension une seule fois avec les groupes d'où elle vient, `off:` les comptes où un plugin n'est pas activé, les serveurs propres au compte qui ne valent que pour ce dossier, `This folder's project`, et les problèmes qui ne concernent aucun compte | `r` recharger |
| Sign-ins | les serveurs MCP auxquels chaque compte doit encore se connecter, avec un lien de connexion et son état (voir plus bas) | `enter` ouvrir le lien, `o` ouvrir tous les liens en attente, `p` coller l'URL de redirection, `x` ignorer, `r` vérifier de nouveau |
| Health | ce que signale [`ccam doctor`](/features/doctor), avec un encadré par compte (voir plus bas) | `f` réparer l'encadré sélectionné, `F` tout réparer (`doctor --fix`), `↑`/`↓` passer d'un encadré à l'autre |
| Settings | si les [priorités](/docs/account-selection#priority) sont activées, comment les comptes sont [choisis selon l'utilisation](/docs/account-selection#choosing-by-usage) et si [`auto_switch`](/features/auto-switch) est activé (voir plus bas) | `↑`/`↓` se déplacer, `enter` activer ou désactiver, ou choisir |

`←`/`→` ou `Tab` changent d'onglet, et `?` liste les touches de l'onglet affiché. `r` actualise l'utilisation sans passer par le cache de courte durée, renouvelle les jetons d'accès expirés et recharge les onglets Agents, Tokens, Extensions, Sign-ins et Health. `q` ou `Esc` quitte. Si un renouvellement est déjà parti, ccam attend sa réponse avant de quitter ou de démarrer un compte : le serveur a peut-être remplacé le jeton de renouvellement, et seule cette réponse contient la connexion.

## Touches de l'onglet Accounts

| Touche | Action |
| --- | --- |
| `Enter` | Lancer Claude Code avec le compte sélectionné |
| `1`–`9` | Aller au compte qui porte ce numéro ; tapez rapidement `1` `2` pour le 12. Seul `Enter` lance le compte |
| `↑`/`↓`, `k`/`j` | Se déplacer |
| `n` | Lancer le compte que choisirait [`ccam next --auto`](/features/next) ([comment](/docs/account-selection#choosing-by-usage)) |
| `o` | Lancer avec des options : `--continue`, `--resume`, d'autres arguments, ou une simulation |
| `u` | Détails de l'utilisation : fenêtres de 5 heures, hebdomadaire et par modèle avec leurs réinitialisations, présence d'une réinitialisation de limite inutilisée et provenance des chiffres |
| `a` | Ajouter un compte (avec l'assistant décrit plus bas) |
| `l` | Se reconnecter |
| `s` | Choisir les groupes du compte |
| `d` | En faire le compte par défaut |
| `f` | L'utiliser dans le dossier courant |
| `e` | Le renommer |
| `c` | Définir ou supprimer sa commande raccourci |
| `p` | Définir sa [priorité](/docs/account-selection#priority) : 1 ou plus, le nombre le plus bas est utilisé en premier ; vide pour aucune. Les priorités ne comptent que tant qu'elles sont activées dans l'[onglet Settings](#the-settings-tab) |
| `x` | Le supprimer (après confirmation, avec « No » présélectionné) |

## L'onglet Health

À son ouverture, l'onglet Health lance les vérifications de [`ccam doctor`](/features/doctor) et en reprend la présentation : une première ligne avec un symbole par compte, puis un encadré par compte. Chaque ligne d'un encadré correspond à un domaine vérifié, en commençant par `Folder`, `Login` et `Share links`, et porte un symbole : `✔` OK, `ℹ` information, `⚠` avertissement ou `✘` erreur. Vous voyez ainsi d'un coup d'œil quel compte a un problème, et où. Les constats qui ne concernent aucun compte vont dans un encadré `General`.

```console
 ✘ personal   ⚠ work

 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

 4 problems; f repairs the selected box, F all of them (ccam doctor --fix).
```

`↑`/`↓` passent d'un encadré à l'autre, et l'encadré sélectionné a une bordure de couleur d'accentuation. `f` ne répare que l'encadré sélectionné, comme le ferait `ccam doctor --fix` : sur l'encadré d'un compte, ce compte seul ; sur l'encadré `General`, les constats qui ne concernent aucun compte (chemins des plugins et raccourcis). Tous les autres comptes sont seulement revérifiés. Une question s'affiche avant la réparation (``Like `ccam doctor --fix`: missing links and group folders are made, and a real file where a link belongs is backed up first; where the group has its own copy, the account then sees the group's. Nothing is lost.``), et un encadré sans rien à réparer indique simplement `nothing to repair in <name>`. `F` répare tout d'un coup, comme `ccam doctor --fix`, et `r` relance les vérifications.

## L'onglet Agents

L'onglet Agents montre ce qu'affiche [`ccam agents`](/features/agents) : les sessions en arrière-plan et les sessions ouvertes de tous les comptes, avec le compte de chacune. Il interroge le Claude Code de tous les comptes en même temps (`claude agents --json`, avec un délai maximal de 15 secondes pour chacun) à la première ouverture de l'onglet, quand vous appuyez sur `r`, après un arrêt et après une modification de la configuration. Tant que tous n'ont pas répondu, il affiche `Asking every account's Claude Code for its sessions…`.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Background agents and open sessions of every account; enter attaches to one.

    Account   ID        Name   State          Folder      Started
 ❯  work      -         -      open (busy)    ~/code/web  now
    personal  49ec0028  probe  blocked, idle  ~/code/app  12m

 ✘ lab: could not list its sessions: exit status 1 'claude agents --json' is
   not available in this environment.

 enter to attach · x to stop · r to reload · ? for shortcuts
```

`State` donne l'état d'une session en arrière-plan et ce que fait son processus, ou `open` pour une session interactive, comme dans `ccam agents`. Si un compte ne peut pas être interrogé, une ligne `✘` sous la liste reprend la réponse de Claude Code, comme pour `lab` ci-dessus, dont la vue des agents est désactivée. Les sessions en arrière-plan terminées n'apparaissent pas (`ccam agents --all` les liste) ; si tous les comptes ont répondu et qu'aucun n'a de session, l'onglet affiche ``No sessions. Start one in the background with `ccam <account> --bg "…"`.`` Dans un terminal étroit, l'onglet masque `Started`, puis `Name`, puis `Folder`, et raccourcit par la gauche les chemins de dossier trop longs.

Sur une session en arrière-plan, `Enter` ferme le tableau de bord et ouvre la session dans ce terminal sous son compte, comme `ccam attach <id>`. Le tableau de bord ne revient pas ensuite (dans Claude Code, `←` mène à la vue des agents et `Ctrl+Z` au shell). Une session ouverte n'a pas d'ID : sur elle, `Enter` et `x` indiquent seulement qu'il faut une session en arrière-plan. `x` demande d'abord confirmation, avec `No, keep it` présélectionné : ``It runs as personal. Like `ccam personal stop 49ec0028`, Claude Code stops it and keeps its conversation, which `ccam attach 49ec0028` opens again.`` Si vous confirmez, ccam exécute `claude stop <id>` sous ce compte, affiche ``49ec0028 (personal) stopped; `ccam attach 49ec0028` opens it again`` ou la raison de l'échec, puis relit la liste.

## L'onglet Tokens

L'onglet Tokens montre combien de jetons les comptes ont utilisés à chaque heure et ce que cela coûte aux prix de l'API : vous voyez ainsi quand le travail a eu lieu et comment il évolue au fil des jours. Il compte les mêmes requêtes que [`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens), d'après les conversations présentes sur cet ordinateur : ni claude.ai, ni les mêmes comptes sur un autre ordinateur.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Tokens sent and received per hour on this computer; cost at API list prices.

 Tokens per hour · all accounts · 24h 1.0B ($1,046) · 7d 6.7B ($5,180) · counted at 14:30

 246.5M │          █
        │          █▂                 ▂     ▆                                             ▁
        │    ▁▆    ██                 █▂  ▁ █                  ▄ ▁▅▅ ▂                   ▄█
        │    ███ ▄▅██▆   ▇            ██ ▇████               ▁▂█ ███▄█   ▁           ▃▅▁ ██
        │   ▂███▅█████▄ ▅█▇         ▃▇██▅█████▅ ▆▇█         ▃███▆█████▅ ▇█▅         ▄███▇██
      0 └─────────────────────────────────────────────────────────────────────────────────▲
                12:00       12-27       12:00       12-28       12:00       12-29

    Hour          Tokens       Cost     Sent  Received  From cache  Requests
 ❯  12-29 14:00   155.2M    $181.06   154.4M    878.4k         89%       460
    12-29 13:00   122.3M    $161.37   121.6M    683.2k         87%       362
    12-29 12:00    41.1M     $94.98    40.9M    195.2k         74%       120
   ↓ 141 more

 d for days · a for one account · r to count again · ? for shortcuts
```

L'heure la plus récente se trouve à droite du graphique et en haut du tableau, et `▲` marque celle qui est sélectionnée. `Tokens` est la somme de `Sent` et de `Received`. `Cost` est ce que cela coûte en dollars américains aux prix catalogue de l'API Claude, une estimation pour comparer : un abonnement n'est pas facturé selon ce montant. `Sent` correspond à tout ce que transporte une requête : la nouvelle entrée, ce qui est lu dans le cache de prompts et ce qui y est écrit ; `From cache` est la part qui y a été lue. `d` bascule entre les heures (les 30 derniers jours) et les jours, et `a` passe de l'ensemble des comptes à chacun des comptes qui ont des jetons. `?` désigne les requêtes dont rien n'indique le compte, ainsi que les comptes supprimés. Dans un terminal de moins de 22 lignes, le tableau s'affiche sans le graphique.

Claude Code supprime les anciennes conversations, au bout de 30 jours sauf si `cleanupPeriodDays` en décide autrement ; ccam conserve donc les chiffres de chaque heure dans `~/.local/state/ccam/token-hours.json` : des heures, des noms de comptes, des totaux et des coûts, jamais le texte d'un prompt ni d'une réponse. La première fois que vous ouvrez l'onglet, ccam lit les 30 derniers jours, ce qui peut prendre quelques secondes ; ensuite, seulement ce qui est arrivé depuis. Le comptage a lieu à l'ouverture de l'onglet et avec `r`, et rien ne tourne en arrière-plan : ouvrez donc l'onglet au moins une fois tous les 30 jours pour ne pas laisser de trou.

## L'onglet Sign-ins

Chaque compte garde ses propres connexions aux serveurs MCP : un serveur que cinq comptes chargent demande donc cinq connexions. L'onglet Sign-ins les rassemble toutes sur un seul écran et les lance pour vous. À l'ouverture de l'onglet et quand vous appuyez sur `r`, ccam lance `claude mcp list` sous tous les comptes en même temps dans le dossier courant, avec un délai maximal de 60 secondes pour chacun, et garde les serveurs signalés comme `Needs authentication` : les serveurs propres au compte, les serveurs de projet approuvés pour ce dossier, les serveurs de plugins et les connecteurs claude.ai. Les serveurs qu'un compte reçoit uniquement d'un groupe réglé sur la valeur par défaut `mcp_strategy = "flag"` n'apparaissent pas : ccam ne les transmet à Claude Code qu'au lancement d'une session, si bien que `claude mcp list` et `claude mcp login` ne les voient pas. Les serveurs de groupe copiés dans le `.claude.json` du compte, avec `mcp_strategy = "sync"` ou pour Remote Control, apparaissent ([partage MCP](/features/mcp#how-it-works)).

Les lignes s'affichent sous `Checking 3 accounts…` au fur et à mesure que les comptes répondent. Une fois que tous ont répondu, ccam lance `claude mcp login <server> --no-browser` sous le compte de chaque ligne, six à la fois ; les autres lignes affichent `queued` jusqu'à ce qu'une place se libère.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 MCP servers each account still has to sign in to; open the links to sign in.

 ❯  personal  linear                                                          ✓ signed in
    personal  plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 3:41
    side      linear                ✗ the login ended without storing a token
    work      claude.ai Gmail       https://claude.ai/api/organizations/x/m…  open link
              sign in to claude.ai as me@work.example first
    work      plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 4:11

 enter open link · o open all · p paste redirect URL · x skip · r check again
```

Chaque lien est un lien hypertexte de terminal, que la plupart des terminaux ouvrent avec Ctrl+clic ou Cmd+clic. `Enter` ouvre le lien sélectionné dans le navigateur, et `o` demande confirmation, puis ouvre tous les liens en attente ; ccam n'ouvre jamais d'onglet de navigateur de lui-même. Claude Code attend le navigateur pendant cinq minutes, et l'état affiche le décompte de ce temps. Une fois ce délai écoulé, ccam relance la connexion et la ligne reçoit un nouveau lien, tant que le tableau de bord reste ouvert.

Une fois que vous avez approuvé dans le navigateur, la ligne passe à `✓ signed in`. ccam s'en rend compte grâce au jeton que le compte a enregistré, et non d'après la façon dont la connexion s'est terminée. Une connexion commence par révoquer le jeton existant du serveur : ccam n'en lance donc une que pour un serveur pour lequel le compte n'a pas de jeton, et vérifie de nouveau ce point juste avant chaque lancement ; s'il ne peut pas lire les connexions du compte, la ligne échoue à la place. Un serveur pour lequel le compte a déjà un jeton avant que ccam ne lance la moindre connexion pour lui, par exemple parce que l'adresse du serveur a changé depuis l'enregistrement du jeton, ne reçoit pas de lien : sa ligne indique `has a token already; sign in again with /mcp in Claude Code`.

Une ligne en échec affiche `✗` et une phrase qui en donne la raison. Trois délais dépassés d'affilée, chacun moins de deux minutes et demie après son lancement, terminent aussi la ligne de cette façon. `x` ignore une connexion jusqu'à la vérification suivante, et `r` vérifie de nouveau tous les comptes et relance les lignes en échec et ignorées.

Un connecteur claude.ai est lié au compte Claude : les comptes qui correspondent au même compte Claude partagent donc une seule ligne de connecteur. Son lien connecte le compte claude.ai avec lequel le navigateur est connecté à ce moment-là. La ligne indique donc lequel utiliser (`sign in to claude.ai as me@work.example first`), et `o` laisse de côté les liens de connecteur : ouvrez-les un par un avec `Enter`. ccam ne peut pas voir quand la connexion d'un connecteur se termine. L'état passe de `open link` à `opened` dès que `Enter` a ouvert le lien, la vérification suivante ne liste plus un connecteur connecté, et le connecteur fonctionne à partir du prochain démarrage de Claude Code.

Sur une machine à laquelle vous accédez par SSH, le navigateur tourne sur un autre ordinateur. Après votre approbation, il arrive sur une adresse `http://localhost:…/callback?code=…&state=…` qui ne se charge pas, et l'onglet affiche `On a remote machine, press p and paste the address from the browser after approving.` `p` prend cette adresse et la transmet à la connexion en attente. ccam vérifie d'abord que l'adresse correspond au lien actuel de la ligne sélectionnée, et refuse une adresse provenant d'une autre ligne ou d'un lien expiré avec `this redirect URL belongs to another sign-in or an expired link`. Un connecteur n'a pas d'adresse à coller.

Les connexions continuent pendant que vous consultez d'autres onglets. Elles s'arrêtent à la fermeture du tableau de bord, y compris quand il cède le terminal pour ajouter un compte ou se connecter. Un compte qui n'a pas pu être vérifié reçoit une ligne sous la liste, par exemple `could not check: claude mcp list did not finish within 1m0s`. Quand aucune connexion n'est nécessaire, l'onglet affiche `Every account is signed in to every MCP server it loads.`

## L'onglet Settings

L'onglet Settings regroupe les choix qui valent pour tous les comptes, et non pour un seul. `↑`/`↓` se déplacent entre ses six lignes et `Enter` modifie la ligne sous le curseur. Chaque modification est enregistrée aussitôt dans `config.toml`, et la ligne d'état indique ce qui a changé.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 How ccam chooses accounts and what it does at a usage limit.

 Priority
 ❯ [✔] Use priorities        lowest priority number first (p on Accounts)

 Choose accounts by
   (●) Most room now         the least 5-hour use, then weekly
   ( ) Weekly reset soonest  waste no weekly quota
   ( ) 5-hour reset soonest  waste no 5-hour quota
   ( ) Even weekly use       the most weekly quota left per day

 At a usage limit
   [ ] auto_switch           move a session to another account with room

 enter to change · ↑/↓ to move · ? for shortcuts
```

- `Use priorities` active ou désactive `use_priority`. Vous définissez le numéro d'un compte avec `p` dans l'onglet Accounts, et les numéros ne comptent que tant que ce réglage est activé ([Priorité](/docs/account-selection#priority)). La ligne d'état affiche `priority is on: the lowest number with room goes first` ou `priority is off: accounts are chosen by usage alone`.
- Les quatre lignes sous `Choose accounts by` sont les [stratégies](/docs/account-selection#choosing-by-usage) ; celle qui est marquée est utilisée. `Enter` sur une autre ligne la choisit et l'enregistre comme `auto_strategy` : `Most room now` correspond à `headroom`, `Weekly reset soonest` à `expiring-weekly`, `5-hour reset soonest` à `expiring` et `Even weekly use` à `balance`. Comme `headroom` est la valeur par défaut, choisir `Most room now` supprime `auto_strategy` du fichier. La ligne d'état affiche, par exemple, `accounts are now chosen by weekly reset soonest (expiring-weekly)`. `Enter` sur la ligne marquée n'écrit rien. Quand `config.toml` contient pour `auto_strategy` une valeur que ccam ne connaît pas, aucune ligne n'est marquée, et choisir n'importe quelle ligne la remplace.
- `auto_switch` active ou désactive le réglage du même nom (Linux et macOS). `Enter` le désactive aussitôt. L'activer demande d'abord confirmation, parce que ce réglage déplace vos sessions d'un compte à l'autre, et c'est à vous de juger si cela respecte les conditions d'Anthropic ([détails](/features/auto-switch#anthropic-s-terms)). Il s'applique aux sessions lancées ensuite. Windows ignore le réglage : la ligne est grisée et affiche `ignored on Windows`, et `Enter` l'indique sans rien enregistrer.

## Modifier les groupes

Dans l'onglet Groups, `Enter` ouvre l'éditeur : les éléments à gauche, les comptes à droite, `Tab` pour passer d'un côté à l'autre et `Space` pour cocher ou décocher. Un élément que l'un des comptes reçoit déjà d'un autre groupe apparaît en grisé avec la raison, tout comme un compte qui recevrait un élément en double : un élément ne peut venir que d'un seul groupe. `Enter` affiche le plan :

```console
 ──────────────────────────────────────────────────────────────────────────────
  Groups of side

  ● side  +history (group team)
    ⎿  link     projects, history.jsonl: profiles/side → groups/team

  Do you want to apply this plan?
  ❯ 1. Yes
    2. No
```

Si un fichier diffère de la copie du groupe, ccam demande d'abord quoi faire (garder celle du groupe, utiliser la mienne ou fusionner). La modification s'exécute ensuite en arrière-plan, avec le même code que [`ccam group`](/features/share) : ccam enregistre d'abord la configuration, déplace les données de chaque compte dans l'ordre et range les originaux dans `.ccam-backup/` ; un compte qui quitte le partage MCP garde les serveurs du groupe dans son `.claude.json`.

Une modification qui déplacerait les données d'un compte en cours d'exécution est refusée avec le nom du compte, même si celui-ci a démarré pendant que le plan était affiché. Un plan devenu obsolète parce qu'un autre processus ccam a modifié les groupes est refusé avec `the groups changed while this plan waited; nothing was moved, make the change again`. Pendant qu'un autre processus ccam modifie les groupes, toute nouvelle modification, tout renommage et toute suppression affichent `another ccam process is changing the groups right now`. Après une modification interrompue à mi-chemin, ces actions attendent que `F` dans l'onglet Health (ou `ccam doctor --fix`) l'ait terminée.

## Ajouter un compte

`a` ouvre l'assistant que `ccam add` utilise aussi dans un terminal :

1. Le nom du compte.
2. Sa méthode de connexion : un abonnement Claude tout de suite (dans le navigateur), une [clé d'API](/features/api), ou un abonnement Claude plus tard.
3. Pour une clé d'API : l'endroit où ccam lit la clé à chaque lancement (`env:NAME` ou `command:COMMAND`), le point de terminaison, la façon d'envoyer la clé et le modèle.
4. Les groupes à rejoindre, avec `default` coché (s'il n'existe encore aucun groupe, ce que partagera le groupe `default`).
5. Une commande raccourci, si vous en voulez une.
6. Un récapitulatif à confirmer.

`Esc` revient à l'étape précédente et, à la première étape, ferme l'assistant.

## Supprimer un compte

`x` demande confirmation avant toute action, avec « No » présélectionné, et explique ce que fait la suppression : `It is logged out first (its login is revoked), then its folder goes to ccam's trash; the groups' shared files stay.` Un compte à clé d'API n'a pas de connexion à révoquer, et un compte dont la connexion est aussi détenue par un autre compte n'est pas déconnecté. Un compte importé garde son dossier : `It was imported, so its folder /home/me/.claude stays where it is: it leaves its groups first and keeps a copy of what they share, then ccam forgets it.`

## Couleurs

Les couleurs reprennent les rôles de l'interface de Claude Code dans le terminal, si bien que ccam s'y intègre naturellement ; chaque nom de groupe reçoit une couleur tirée de son nom. ccam demande au terminal sa couleur de fond et choisit un thème clair ou sombre. Pour imposer un thème, indiquez-le en haut de `config.toml`, au-dessus du premier `[[group]]`, `[[profile]]` ou `[[folder]]` :

```toml
theme = 'dark'   # auto (default), dark, light, dark-daltonized, light-daltonized, dark-ansi, light-ansi
```

Les thèmes `-daltonized` sont adaptés au daltonisme rouge-vert, et les thèmes `-ansi` utilisent les 16 couleurs du terminal. `NO_COLOR` désactive les couleurs.

## Copier ce que ~/.claude a gagné

Certains outils installent leurs skills, plugins, hooks ou serveurs MCP dans `~/.claude` et `~/.claude.json` : `claude` lancé directement les lit, mais pas les comptes de ccam. À chaque ouverture du tableau de bord, ccam compare en arrière-plan ces fichiers avec ce qu'il avait vu la dernière fois. Quand quelque chose de nouveau pourrait arriver dans les comptes, il pose la question une fois qu'aucune autre boîte de dialogue n'est ouverte :

```console
 ──────────────────────────────────────────────────────────────────────────────
  ~/.claude changed

  Since ccam last looked, ~/.claude gained:
    skills/        new: find-skills, review
    settings.json  adds hooks.SessionStart
    MCP servers    new: linear
  Copy them into every account (personal, work, side)?

  ❯ 1. Copy into every account
    2. No, skip these changes
```

- `1` les copie. Chaque élément va dans le groupe qui le partage, si bien que tous ses membres le reçoivent une seule fois, et dans le dossier de chaque compte qui ne reçoit cet élément d'aucun groupe. La ligne d'état indique quels comptes l'ont reçu.
- `2` note ce que contient `~/.claude` maintenant et ne copie rien : `skipped; ccam asks again when ~/.claude changes`.
- `Esc` ferme la boîte de dialogue sans rien noter ; le prochain tableau de bord pose donc de nouveau la question.

La première fois, ccam n'a encore aucun enregistrement : la boîte de dialogue s'intitule alors `Copy from ~/.claude` et liste ce que `~/.claude` contient et que les comptes n'ont pas. Si rien ne changerait, le tableau de bord ne demande rien.

Ce qui est copié : `settings.json`, `keybindings.json`, `CLAUDE.md`, les dossiers `agents`, `commands`, `skills`, `plugins`, `output-styles` et `rules`, ainsi que les serveurs MCP utilisateur de `~/.claude.json`. Ce sont les éléments qu'un [groupe](/features/share) peut partager, sans l'historique des conversations. ccam ne supprime pas ce qui a été retiré de `~/.claude`, et il laisse de côté `hooks/`, `skills/synced/` et les jetons de connexion.

- Un fichier modifié par un compte reste tel quel. ccam ne remplace un fichier que tant que la copie du compte est encore celle que ccam avait vue dans `~/.claude` ; sinon, la ligne d'état se termine par `1 file differs in the accounts and stays as it is`. `settings.json` et `keybindings.json` sont fusionnés à la place : les nouvelles clés sont ajoutées et les valeurs propres au compte l'emportent. Les chemins des registres de plugins sont réorientés vers le dossier du groupe ou du compte.
- Une marketplace de plugins (`plugins/marketplaces/<name>`) est un seul checkout : ccam la met à jour en entier ou pas du tout, et seulement tant que le compte en détient encore la totalité telle que ccam l'a vue dans `~/.claude`. Si le compte a modifié l'un de ses fichiers, toute la marketplace reste telle que le compte l'a ; si le compte n'a pas une marketplace que ccam avait vue auparavant, rien n'en est copié. Une marketplace nouvelle dans `~/.claude` arrive dans tous les comptes.
- Un fichier remplacé ou fusionné est d'abord copié dans `.ccam-backup/<time>/`, dans le dossier de ce groupe ou de ce compte.
- Le `.claude.json` d'un compte en cours d'exécution n'est pas écrit tant que Claude Code peut y écrire aussi : ses serveurs MCP attendent, la ligne d'état affiche `MCP servers wait until no session runs in side`, et le prochain tableau de bord ouvert après la fin de la session pose de nouveau la question.
- `~/.claude` et `~/.claude.json` sont seulement lus. ccam garde son enregistrement dans `~/.local/state/ccam/claude-home.json`.

## Sécurité et cas particuliers

- Le tableau de bord appelle les mêmes fonctions que les commandes, et toutes leurs règles s'appliquent : un plan avant tout déplacement de données, un refus pour les comptes en cours d'exécution, des sauvegardes, et des jetons de connexion qui ne quittent jamais leur compte.
- Le tableau de bord n'a pas de mode simulation : `ccam --dry-run` sans nom affiche comment démarrerait le compte de ce dossier, et `o` sur un compte propose une simulation de ce seul lancement.
- ccam restaure le terminal avant que Claude Code démarre ou que la connexion s'ouvre.
- Si l'écran est trop petit pour une boîte de dialogue, les lignes de l'onglet disparaissent en premier ; les lignes trop longues sont coupées avec `…` plutôt que renvoyées à la ligne. Sur un écran peu haut, ce sont ensuite les lignes vides et la description de l'onglet qui disparaissent, pour que la ligne d'aide des touches reste visible. En dessous de 40 colonnes ou de 8 lignes, le tableau de bord n'affiche plus que `Too small: ccam needs 40x8 (now 36x7)`.
- Si vous appuyez sur `Ctrl+C` pendant qu'une modification, une suppression, une mise à jour ou une réparation est en cours, ccam attend qu'elle se termine : la ligne d'état affiche `ccam quits when it is done.`
- Une fois ccam mis à jour avec `U`, la proposition ne réapparaît pas quand le tableau de bord revient après l'ajout d'un compte ou une connexion.

## Voir aussi

- [Partage entre comptes](/features/share)
- [Changer de compte](/features/launch)
- [Ajouter des comptes](/features/accounts)
- [Utilisation de tous les comptes](/features/usage)
