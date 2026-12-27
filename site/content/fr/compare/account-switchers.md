---
title: "ccam et les autres sélecteurs de compte Claude Code"
description: "ccam face à Paradev, claude-swap, CCS, clausona, clauth, CAAM, cux et d'autres outils pour changer de compte Claude Code : fonctions, prix, vitesse, emploi."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "3ca94f6b28a7"
---

Pour changer de compte Claude Code, les outils s'y prennent de deux façons. La plupart remplacent la connexion à l'intérieur de l'unique dossier `~/.claude` : un seul compte est alors actif à la fois. D'autres, dont ccam, donnent à chaque compte son propre dossier grâce à `CLAUDE_CONFIG_DIR` : chaque compte reste connecté, et plusieurs peuvent tourner en même temps. ccam y ajoute le partage des paramètres et des serveurs MCP, et sait poursuivre une conversation dans le dossier d'un autre compte. Paradev est une application de bureau pour faire tourner de nombreux agents de code, dont le changement de compte n'est qu'une des fonctions.

En bref : ccam convient le mieux si vous utilisez Claude Code dans un terminal avec plusieurs comptes et que vous le voulez gratuit, sans inscription et, par défaut, sans rien qui tourne à côté. Paradev convient mieux si vous voulez une seule application pour Claude Code, Codex et d'autres agents. Un outil qui remplace la connexion convient si une session en cours doit changer de compte avant d'atteindre la limite. [Lequel choisir ?](#which-one-fits) donne les détails.

## Remplacer la connexion ou séparer les dossiers ?

**Remplacer la connexion** laisse un seul jeu de paramètres, de serveurs MCP et d'historique, puisqu'il n'y a qu'un dossier. Le changement est rapide, et une session en cours peut basculer sur la nouvelle connexion, même si les versions récentes de Claude Code peuvent retenir cette session jusqu'à ce que vous confirmiez le changement de compte. Mais un seul compte est actif à la fois, pour tous les terminaux et éditeurs en même temps.

Pour faire l'échange, l'outil garde une copie de la connexion de chacun des autres comptes et la remet en place au besoin. Claude Code remplace le jeton de renouvellement d'une connexion chaque fois qu'il la renouvelle : chaque copie enregistrée doit donc rester synchronisée avec les sessions en cours. Les comptes déconnectés, ou qui redemandent `/login` après un changement, figurent parmi les problèmes que ces projets corrigent le plus souvent.

**Des dossiers séparés**, c'est la méthode que [décrit la documentation de Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Tous les comptes restent connectés, et vous pouvez faire tourner côte à côte une session professionnelle et une session personnelle. Chaque connexion reste dans son propre dossier, où Claude Code la renouvelle comme d'habitude. La contrepartie : chaque dossier démarre avec ses propres paramètres, serveurs MCP et historique, à moins qu'un outil ne les partage.

## Comparaison des outils

D'après la documentation et le code source de chaque projet, consultés le 26 décembre 2026. Aucun des autres outils n'a été installé ni lancé pour cette page.

| Outil | Approche | Plusieurs comptes à la fois | Utilisation sur 5 heures et sur la semaine | Quand une limite est atteinte | Plateformes |
| --- | --- | --- | --- | --- | --- |
| ccam | Dossiers séparés | Oui | Oui, `ccam usage` | Une notification de bureau, avec le plugin ccam ; `ccam next --auto --continue` déplace la conversation vers le compte qui a le plus de marge, avec ou sans historique partagé ; `/ccam:switch` la confie au compte que vous nommez ou au suivant ; `auto_switch` (Linux, macOS), facultatif, la déplace de lui-même ; `ccam --fallback` relance les tâches `-p` ; `ccam pick` répartit les workers | Linux, macOS, Windows |
| [Paradev](https://paradev.com) | Application de bureau ; un dossier par compte, ou des connexions gardées dans le routeur de Paradev | Oui | Oui, dans l'application | Comptes Local : les nouveaux agents démarrent sur le premier compte de votre ordre qui a de la marge, et dans une conversation arrêtée vous choisissez **Switch account** ; comptes Managed : son routeur les essaie dans l'ordre | macOS ; Linux (expérimental) |
| [claude-swap](https://github.com/realiti4/claude-swap) | Remplace la connexion ; dossiers séparés avec `cswap run` | Oui, avec `cswap run` | Oui | `cswap auto` change de connexion à un seuil (90 % par défaut) ; la session en cours continue une fois que vous avez confirmé, ou sans rien demander si vous désactivez cette vérification | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Dossiers séparés ; un proxy local pour les comptes en pool | Oui | En partie : son application de la barre des menus macOS ; pour les comptes du proxy, aussi une commande et le tableau de bord web | Les comptes ajoutés au proxy se relaient ; ceux qui ont leur propre dossier, non | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Dossiers séparés | Oui | Oui | Des routes choisissent un compte qui a encore du quota avant le démarrage de `clausona run`, peuvent attendre une réinitialisation et attribuent des comptes distincts aux workers ; une session en cours reste telle quelle | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Remplace la connexion ; dossiers séparés avec `clauth start` | Oui, avec `clauth start` | Oui | Chaîne de repli facultative qui change de compte peu avant la limite, tant que son application de terminal ou son démon tourne | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Remplace la connexion, ou profils isolés | Oui, avec des profils isolés | Oui | `caam run` relance les commandes non interactives sur un autre compte | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Remplace la connexion et enveloppe `claude` | Non, un seul compte actif | Oui | Remplace la connexion, redémarre Claude Code et reprend la même conversation | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Remplace la connexion | Non | Oui | Changement facultatif à un seuil | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Remplace la connexion | Non | Oui | Changement facultatif à 100 % | macOS |

ccswap est un fork de claude-swap qui gère aussi les connexions Codex. [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) et [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) donnent eux aussi à chaque compte son propre dossier. Plusieurs de ces outils prennent également en charge d'autres agents de code, comme Codex ou Gemini.

## Prix et licence

| Outil | Prix | Licence | Inscription auprès de l'éditeur |
| --- | --- | --- | --- |
| ccam | Gratuit, toutes les fonctionnalités | MIT | Non |
| Paradev | Offre Free : application de bureau, ligne de commande et espaces de travail locaux, avec plusieurs comptes. [Offres payantes](https://paradev.com/pricing) : Pro à $20 par utilisateur et par mois ($16 facturés à l'année), qui ajoute l'accès à distance, les applications mobiles, les automatisations et les espaces de travail cloud ; Team à $60 ($54 facturés à l'année) ; Ultra à $200 ; Enterprise sur demande | MIT | Oui, avec GitHub ou Google, y compris pour l'offre Free |
| claude-swap, CCS, clausona, clauth, CCSwitcher | Gratuit | MIT | Non |
| CAAM | Gratuit | MIT avec une clause additionnelle (« rider ») qui n'accorde aucun droit à OpenAI ni à Anthropic | Non |
| cux | Gratuit | GPL-3.0 | Non |
| Claude Switcher | Gratuit | MIT d'après son README ; le dépôt n'a pas de fichier de licence | Non |

Dans tous les cas, vos abonnements Claude se paient à Anthropic. Aucun outil de cette page n'inclut d'utilisation de Claude.

## Fonctionnalité par fonctionnalité

« – » signifie que ni la documentation ni le code source ne montrent la fonctionnalité. Les conditions sont dans la cellule.

| Fonctionnalité | ccam | Paradev | claude-swap | CCS | clausona | clauth | CAAM | cux | CCSwitcher | Claude Switcher |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Plusieurs comptes à la fois | Oui | Oui | Oui | Oui | Oui | Oui | Oui | Non | Non | Non |
| Déplace de lui-même une session en cours | Facultatif, à la limite (Linux, macOS) | Comptes Managed, via son routeur | Facultatif | Comptes du proxy | – | Facultatif | Facultatif, dans tmux ou WezTerm | Oui | Facultatif | Facultatif |
| Change de compte dans une session en cours avant la limite | Non | – | Oui | – | – | Oui | – | Avec un seuil plus bas | Oui | – |
| Même conversation sur le compte suivant | Oui, en copie sans historique partagé | Oui | Oui | Avec historique partagé | Avec historique partagé | Oui | Avec historique partagé | Oui | Oui | Oui |
| Relance une tâche `claude -p` à la limite | Oui | – | – | – | – | – | Oui | – | – | – |
| Choisit un compte avec de la marge pour un nouvel agent ou script | Oui, selon l'utilisation | Oui, dans votre ordre | Oui, en changeant la connexion | Comptes du proxy | Oui, selon l'utilisation | Oui | Oui, selon l'utilisation | – | – | – |
| Choisir les éléments que les comptes partagent | Chaque élément, par groupe | Liste fixe | Paramètres et historique | Paramètres et historique | Historique | Tout ou rien | Extensions, élément par élément | Un seul dossier | Un seul dossier | Un seul dossier |
| Un compte par dossier de projet | Oui | – | Oui | – | Oui | – | Oui | Oui | – | – |
| Clés d'API | Oui | Oui | Oui, pas avec `cswap run` | Oui | Oui | Oui | Oui | – | – | – |
| Nombre de jetons ou coûts | Jetons ; coûts via ccusage | Les deux | Jetons | Les deux | Les deux | Les deux | Les deux | Jetons | Les deux | – |
| Autres agents de code | Non | Codex et bien d'autres | Non | Codex, Droid | Codex | Codex | Codex, Gemini et d'autres | – | Non | Codex |
| Interface autre que les commandes | Tableau de bord dans le terminal, barre des menus via SwiftBar | Application de bureau | Tableau de bord dans le terminal, barre des menus | Tableau de bord web, barre des menus | Tableau de bord dans le terminal | Tableau de bord dans le terminal | Tableaux de bord dans le terminal et web | – | Barre des menus, widgets | Barre des menus |
| Crée un worktree git par agent | Seulement les sessions Remote Control | Oui | Seulement les sessions Remote Control | – | Avec ses plugins | – | – | – | – | – |
| Sortie JSON pour les scripts | Oui | Oui | Oui | Oui | Oui | Oui | Oui | Certaines commandes | – | – |

## Ce qu'offre chaque outil, et ce que ccam en a

| Outil | Ce qui le distingue | Dans ccam |
| --- | --- | --- |
| Paradev | Une seule fenêtre pour de nombreux agents : un worktree par tâche, des diffs et des pull requests, des espaces de travail cloud, des applications mobiles, des automatisations | Plusieurs comptes, leur utilisation, configuration et historique partagés : oui. Depuis un téléphone : avec [Remote Control de Claude Code](/guides/remote-control). Worktrees, diffs, espaces de travail cloud et automatisations : non |
| claude-swap | Change de compte avant la limite ; une fenêtre Claude Desktop par compte ; export et import des comptes | Une fenêtre Claude Desktop par compte, avec `ccam desktop` (macOS, Windows ; expérimental). Ne déplace une session qu'après la limite ; pas d'export |
| CCS | Des modèles tiers et locaux, un tableau de bord web, un proxy qui répartit les requêtes | [Comptes à clé d'API](/features/api) pour des points de terminaison au format d'Anthropic, un tableau de bord dans le terminal ; pas de proxy |
| clausona | Des routes qui choisissent un compte à chaque exécution, des serveurs MCP activés ou non par compte, des plugins qui font tourner des flottes de workers | `ccam pick` et `ccam next --auto` choisissent selon l'utilisation, les groupes décident qui reçoit les serveurs MCP, [`ccam agent`](/features/agent) lance des sous-agents sur d'autres comptes |
| clauth | Une chaîne de repli, passer un prompt à un autre compte depuis Claude Code, des questions de permission sur un téléphone | `auto_switch` après la limite, `ccam agent` ; depuis un téléphone avec Remote Control |
| CAAM | De nombreux agents, des relances de `claude -p`, des périodes de repos et des scores de santé, une synchronisation par SSH | Relances avec `--fallback`, et un enregistrement de limite qui écarte les comptes pleins ; pas d'autres agents, pas de synchronisation |
| cux | Poursuit seul une session arrêtée, un pool de comptes par projet, des relances après des erreurs d'API | `auto_switch`, et [un compte par dossier](/features/folder) ; pas de pools, pas de relances après des erreurs d'API |
| CCSwitcher, Claude Switcher | L'utilisation et le changement de compte dans la barre des menus macOS | L'utilisation dans le terminal, le [tableau de bord](/features/dashboard) et la ligne d'état de Claude Code, et dans la barre des menus avec `ccam menubar`, qui nécessite SwiftBar |

## Orca, T3 Code et cc-switch

Ces trois applications de bureau font bien plus que changer de compte ; elles ne figurent donc pas dans les tableaux ci-dessus. Toutes sont gratuites, sous licence MIT, et fonctionnent sous macOS, Windows et Linux. Ces informations viennent de leur propre documentation et de leur code source, au 26 décembre 2026 ; aucune n'a été installée ni exécutée.

- **[Orca](https://github.com/stablyai/orca)** fait tourner de nombreux types d'agents dans une seule fenêtre, avec une application pour téléphone. Chaque compte Claude que vous ajoutez a son propre dossier, et le choix d'un autre compte s'applique aux nouvelles sessions. Orca affiche l'utilisation de tous les comptes et peut faire passer une session au suivant quand une limite est atteinte ; la documentation le décrit pour Codex, et le code source couvre aussi Claude. Orca envoie des données d'utilisation sous des identifiants aléatoires, sauf si vous désactivez cet envoi.
- **[T3 Code](https://github.com/pingdotgg/t3code)** pilote Claude Code, Codex et d'autres agents depuis un ordinateur, un navigateur ou un téléphone. Pour un deuxième compte Claude, vous créez un dossier, vous vous y connectez avec `CLAUDE_CONFIG_DIR` et vous l'ajoutez dans les réglages. Une conversation reste dans le dossier où elle a commencé, et l'absence de changement de compte automatique est délibérée. T3 Code envoie certaines données d'utilisation, sauf si vous désactivez cet envoi.
- **[cc-switch](https://github.com/farion1231/cc-switch)** change le fournisseur et le modèle qu'utilisent Claude Code, Codex et d'autres outils. Avec plusieurs abonnements Claude, il remplace la connexion pour tous les terminaux et éditeurs à la fois, ou ouvre un terminal dans le dossier propre à un compte. Il affiche le quota restant et, par choix de conception, ne change pas de compte quand l'un d'eux s'épuise.

ccam ne s'occupe que des comptes, dans le terminal que vous utilisez déjà : il partage la configuration élément par élément, poursuit une conversation avec un autre compte et choisit des comptes pour les scripts. Pour une application autour de vos agents, choisissez Orca ou T3 Code ; pour changer souvent de fournisseur et de modèle, cc-switch.

## Paradev ou ccam ?

Paradev (anciennement Superset) est un espace de travail, et ccam est un lanceur. Tous deux peuvent donner à chaque compte son propre dossier, afficher l'utilisation sur 5 heures et hebdomadaire de chaque compte, partager paramètres, extensions et serveurs MCP, et poursuivre une conversation avec un autre compte. Ils diffèrent sur les points suivants :

- **Où vous travaillez.** L'ordre des comptes de Paradev s'applique aux agents lancés via Paradev : dans son application, ses terminaux ou avec sa ligne de commande. ccam fonctionne dans n'importe quel terminal et dans des scripts, sous Windows aussi.
- **À la limite.** Avec des comptes Local, Paradev démarre les nouveaux agents sur le premier compte de votre ordre qui a de la marge, et c'est vous qui déplacez une conversation arrêtée. Avec des comptes Managed, son routeur les essaie dans l'ordre. ccam choisit selon la marge de chaque compte, relance les tâches `claude -p` avec `--fallback` et déplace de lui-même une session arrêtée si vous activez `auto_switch` (Linux, macOS).
- **Où vont les connexions.** Le formulaire d'ajout de compte de Paradev s'ouvre sur **Managed**, qui stocke la connexion dans le routeur de Paradev pour qu'elle fonctionne aussi dans les espaces de travail cloud. Les requêtes de Claude Code passent alors par ce routeur, d'après [les notes pour développeurs de Paradev](https://github.com/ParadevAI/Paradev/blob/4e4809569259cf7e92ab67707d2b4f73b6a220aa/docs/agent-tooling.md), bien que sa FAQ indique que Paradev ne fait jamais office de proxy pour les appels au modèle. **Local** garde la connexion sur votre ordinateur. Avec ccam, une connexion reste toujours sur votre ordinateur, et les requêtes vont directement au point de terminaison du compte.
- **Partage.** Paradev partage une liste fixe. Dans ccam, vous choisissez élément par élément et compte par compte.
- **Inscription et télémétrie.** Paradev exige une connexion et envoie des données d'utilisation, sauf si vous le désactivez. ccam n'a ni l'un ni l'autre.
- **Tout ce qui entoure l'agent.** Les worktrees, les diffs, les pull requests, un navigateur, les espaces de travail cloud et les applications mobiles sont dans Paradev, pas dans ccam.

## Comment ils sont construits

| Outil | Écrit en | Pendant que Claude Code tourne | Copie les connexions d'un endroit à l'autre | Ce que les comptes peuvent partager |
| --- | --- | --- | --- | --- |
| ccam | Go, un seul binaire statique | Rien par défaut : ccam se remplace par `claude` (sous Windows, où c'est impossible, il attend que Claude Code se termine) ; avec `relay` ou `auto_switch` activé, ccam continue de tourner à côté des sessions interactives, et avec `--fallback` et `ccam agent` il reste comme processus parent | Non | Des groupes : chacun indique les éléments qu'il partage et ses comptes ; un compte peut appartenir à plusieurs groupes |
| Paradev | TypeScript, une application de bureau (Electron) | L'application et son service en arrière-plan ; les comptes Managed ajoutent le routeur de Paradev | Comptes Local : non ; les comptes Managed sont stockés dans le routeur | Une liste fixe tirée de `~/.claude` : paramètres, `CLAUDE.md`, extensions, serveurs MCP, historique |
| claude-swap | Python 3.12+, installé avec uv ou pipx | Rien avec `cswap run` (sous Windows, il attend Claude Code) ; `cswap auto` et l'application de la barre des menus restent actifs | Oui, quand il remplace la connexion et dans les dossiers de `cswap run` | Avec `cswap run` : paramètres, `CLAUDE.md`, skills, commandes, agents et règles ensemble, pas les plugins ; l'historique peut être désactivé ; serveurs MCP copiés à chaque lancement |
| CCS | Node.js 18+ ou Bun | CCS reste le processus parent ; les pools ajoutent un proxy local | Non pour ses dossiers de compte ; les pools gardent leurs propres connexions | Partagé ou local selon le compte, historique dans des groupes de contexte ; serveurs MCP copiés |
| clausona | TypeScript, Node.js 20+ | `claude` lancé directement passe par une fonction shell ; `clausona run` garde Node comme processus parent ; un processus Node en arrière-plan après chaque sortie | Non, mais il renouvelle lui-même les jetons des comptes inactifs pour lire leur utilisation | Tout sauf les fichiers propres à chaque compte, à partir d'un compte principal ; conversations en option ; les serveurs ajoutés avec `claude mcp add` ne sont pas partagés |
| clauth | Rust | Avec `clauth start`, clauth reste le processus parent ; son application de terminal ou son démon pour le changement automatique | Oui, quand il remplace la connexion | Tout `~/.claude`, ou rien |
| CAAM | Go | Selon le mode ; un démon facultatif | Oui, dans ses modes coffre-fort et « shallow » | Selon le mode : un seul dossier, des extensions choisies, ou un historique partagé avec des paramètres séparés |
| cux | Go | Un wrapper reste autour de `claude` | Oui | Tout : un seul dossier |
| CCSwitcher, Claude Switcher | Applications macOS (Swift, Python) | L'application de la barre des menus | Oui | Tout : un seul dossier |

## Vitesse et taille

Seul ccam a été mesuré pour cette page. Les autres chiffres sont ceux que publie chaque projet, et ils mesurent des choses différentes : ils ne classent donc pas les outils. Les tailles de téléchargement sont celles de la dernière version au 26 décembre 2026.

| Outil | Vitesse publiée | Téléchargement |
| --- | --- | --- |
| ccam | Environ 4 ms ajoutées à chaque lancement | 4 à 5 Mo |
| Paradev | – | 240 à 275 Mo |
| claude-swap | – | Paquet Python ; nécessite Python |
| CCS | – | Paquet npm ; nécessite Node.js ou Bun |
| clausona | Un dixième de seconde ou plus au démarrage de clausona lui-même ; `claude` lancé directement démarre en général depuis un script en cache, sans lui | 1,5 Mo ; nécessite Node.js |
| clauth | – | 21 à 30 Mo |
| CAAM | Environ 50 ms pour changer de connexion | 11 à 12 Mo, compressé |
| cux | Environ 2 secondes pour redémarrer Claude Code sur le compte suivant | 6,5 à 7 Mo |
| CCSwitcher | – | 7,5 Mo |
| Claude Switcher | – | 16 Mo |

## Les points forts de ccam

### Les connexions restent là où Claude Code les a mises

ccam ne copie jamais de connexion Claude d'un endroit à un autre. La connexion de chaque compte reste dans son propre dossier, ou sous macOS dans l'élément du trousseau propre à ce dossier, et c'est Claude Code qui la renouvelle. Aucune copie enregistrée ne risque donc de se désynchroniser. Un `~/.claude` existant enregistré avec `ccam import` garde l'élément du trousseau qu'utilise `claude` lancé directement : il reste connecté dans les deux cas.

ccam ne renouvelle un jeton expiré que dans le tableau de bord et avec `ccam usage --refresh`. Pour une connexion dans le trousseau macOS, il démarre Claude Code un instant et lui fait renouveler le jeton. Toute autre connexion, il la renouvelle lui-même, sauf dans un `~/.claude` importé : il prend d'abord un verrou et refuse tant que ce compte tourne, quelle que soit la façon dont Claude Code a été lancé (sessions en arrière-plan et leur démon compris), et tant que Claude Code renouvelle lui-même cette connexion : il ne remplace donc jamais de jeton pendant qu'une session s'en sert.

### Par défaut, rien ne tourne entre vous et Claude Code

ccam lit un fichier, vérifie ses liens et se remplace par `claude` (`exec`). Par défaut, pendant que vous travaillez, il n'y a ni processus ccam, ni wrapper, ni proxy, ni démon : l'entrée standard, les signaux et le code de sortie appartiennent à Claude Code, et ses requêtes partent directement chez Anthropic. Windows ne sait pas remplacer un processus : ccam y lance Claude Code dans la même console et attend son code de sortie, sans rien faire d'autre. Avec `relay = true` ou `auto_switch = true`, ccam continue de tourner de cette façon à côté des sessions interactives, pour pouvoir poursuivre une conversation sur un autre compte ; les requêtes de Claude Code partent toujours directement chez Anthropic.

Lancer un compte de cette façon ajoute environ 4 ms, moins de 6 ms au 95e centile, avec un pic de mémoire de 12 Mo ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) avec hyperfine, 300 exécutions). Sur le même portable, le seul démarrage de l'interpréteur Python prend 13 ms, et celui de Node.js 31 ms, avant même qu'un programme fasse quoi que ce soit.

### Les groupes décident de ce qui est partagé

Les serveurs MCP, `settings.json`, `CLAUDE.md`, les extensions (agents, commandes, skills, plugins) et l'historique des conversations sont cinq éléments distincts. Un groupe indique les éléments qu'il partage et les comptes qui en font partie : deux comptes professionnels peuvent ainsi partager l'historique dans un groupe `work` pendant qu'un compte personnel garde le sien, et tous les trois partagent les mêmes serveurs MCP par le groupe `default`. `ccam group set work --add memory` met à jour tous les comptes du groupe en un seul plan ; le [tableau de bord](/features/dashboard) fait de même avec des cases à cocher et grise un élément qu'un compte reçoit déjà d'un autre groupe.

- Les serveurs MCP sont transmis avec `--mcp-config` au lancement : par défaut, un lancement ne touche donc jamais à `.claude.json`, le fichier que Claude Code réécrit pendant qu'il tourne. ccam n'y écrit que lors d'étapes qui l'annoncent, sous le verrou de Claude Code et avec une sauvegarde : pour Remote Control après vous avoir posé la question, quand un compte quitte ou rejoint le partage MCP, quand `ccam mcp` modifie des serveurs qui y ont été copiés, quand vous copiez des serveurs depuis `~/.claude`, et pour `ccam mcp import`. `ccam mcp add` ajoute un serveur une seule fois pour tout le groupe.
- Les autres éléments sont des liens vers le dossier du groupe : une modification faite dans un compte apparaît aussitôt dans les autres. Rien n'est copié au lancement.
- Les connexions, `.claude.json` et l'état d'exécution ne sont jamais partagés.

### Chaque modification est annoncée et sauvegardée

`ccam group` et `ccam migrate` affichent un plan et demandent confirmation avant de déplacer quoi que ce soit. Quand un fichier diffère entre un compte et son groupe, c'est vous qui choisissez : garder celui du groupe, utiliser le vôtre ou fusionner le JSON ; à l'intérieur des dossiers, la copie du groupe reste en place et le plan nomme les fichiers qui diffèrent. Les originaux vont dans `.ccam-backup/<time>/`, un compte supprimé est déconnecté et son dossier part dans un dossier de corbeille, et les fichiers sont remplacés en un seul renommage : une écriture interrompue laisse l'ancien fichier intact. `--dry-run` montre ce que feraient le lancement, le partage, la migration, les raccourcis, les mises à jour et les réparations. `ccam doctor --fix` répare les liens cassés et les permissions.

### La même conversation dans le compte suivant

`ccam next --auto --continue` interroge tous les comptes en même temps sur leur utilisation, ouvre celui qui a le plus de marge et poursuit la conversation. Avec un historique partagé, c'est la même conversation ; sinon, Claude Code la copie dans le nouveau compte (`--resume <file> --fork-session`), et ccam indique combien de jetons la première réponse relit.

Quand une limite arrête une session, le hook du plugin ccam affiche une notification dans les terminaux qui en prennent une en charge, et `/ccam:switch` passe la conversation à un autre compte. Par défaut, c'est vous qui décidez quand changer. Avec `auto_switch` activé (Linux, macOS), ccam déplace la session lui-même, mais seulement après que Claude Code l'a arrêtée à une limite, et seulement vers un compte du même type que celui qu'elle quitte : un autre siège de la même organisation, ou une autre offre personnelle ([détails](/features/auto-switch)).

Rien ne surveille votre utilisation en arrière-plan, et par défaut les choix selon l'utilisation restent dans la même organisation Team ou Enterprise, ou parmi les offres personnelles, tant que ccam connaît les offres des deux comptes : une conversation d'entreprise n'atterrit donc pas par accident sur un compte privé. Avec `ccam statusline`, la ligne d'état suggère la commande dès qu'un compte atteint 90 %.

Les scripts ne peuvent pas vous attendre : `ccam --fallback work -p "…"` change donc de compte à leur place. Quand le compte atteint sa limite, la même commande est relancée avec le compte qui a le plus de marge, et seule la sortie de l'exécution qui a abouti est affichée. Un échec qui ne vient pas d'une limite d'utilisation est transmis tel quel. Pour des workers en parallèle, `ccam pick` donne à chacun un compte différent qui a de la marge, et les deux commandes quittent avec le code 75 quand plus aucun compte n'en a.

### Le bon compte dans chaque dossier

Avec `ccam folder work ~/code/company`, tout lancement sans nom de compte dans ce dossier utilise `work`, tandis que vos autres projets gardent le compte par défaut. Le réglage se trouve dans le même `config.toml` que lit chaque lancement : il ne coûte donc aucun temps.

### Un seul binaire, des téléchargements vérifiés

ccam est un binaire statique d'environ 12 Mo, sans environnement d'exécution à installer, pour Linux, macOS et Windows. Les scripts d'installation (`install.sh`, `install.ps1`) et `ccam update` vérifient chaque téléchargement avec les sommes de contrôle SHA-256 de la version, et ccam ne se met jamais à jour sans demander. Il n'a aucune télémétrie : ses seules requêtes sont les consultations de l'utilisation de vos comptes auprès d'Anthropic, en parallèle, avec un délai maximal de 3 secondes et un cache de 60 secondes, les renouvellements de connexions expirées dans le tableau de bord et avec `ccam usage --refresh`, la recherche sur GitHub d'une version plus récente à l'ouverture du tableau de bord, et les téléchargements que vous demandez. Avec `usage_source = "claude"`, même ces consultations passent par Claude Code, et ccam n'envoie aucun jeton.

## Ce que les autres outils font de plus

- Paradev est un espace de travail complet : il crée des worktrees, affiche des diffs et des pull requests, fait tourner des agents dans le cloud et a des applications mobiles. ccam ne fait que lancer Claude Code.
- claude-swap, clauth et CCSwitcher peuvent changer la connexion sous une session en cours avant que le compte atteigne sa limite, et cux redémarre par défaut la session sur le compte suivant. ccam change de compte pour les exécutions `-p` avec `--fallback`, mais ne déplace une session interactive de lui-même qu'avec `auto_switch` activé (Linux, macOS), et seulement après que Claude Code l'a arrêtée à une limite ; sinon, c'est vous qui la déplacez, avec la notification affichée quand la limite est atteinte et `/ccam:switch`.
- Sous Windows sans le Mode développeur, ccam partage les dossiers mais ne peut pas partager de fichiers isolés comme `settings.json` (le premier `ccam add` ne partage alors que les serveurs MCP et les extensions) ; claude-swap et CCS les y copient à la place.
- CCSwitcher, Claude Switcher, claude-swap et CCS ont leur propre application dans la barre des menus de macOS ; le menu de ccam nécessite SwiftBar.
- Paradev, CCS, clausona, CAAM, clauth, ccswap et Claude Switcher gèrent aussi Codex et d'autres agents de code.
- clausona active et désactive aussi les serveurs MCP compte par compte (ccam en décide par groupe), suit lui-même le coût local en jetons (ccam compte les jetons avec `ccam tokens` et laisse les coûts à [ccusage](https://ccusage.com) : `ccam ccusage`) et fournit des plugins Claude Code qui font tourner des flottes de workers dans tmux et d'autres terminaux.
- CAAM, CCSwitcher et Claude Switcher s'installent avec Homebrew, et clauth et CAAM signent les sommes de contrôle de leurs versions. ccam s'installe aussi avec Homebrew, et vérifie des sommes de contrôle non signées.

## Lequel choisir ?

Aucun outil n'est le meilleur pour tout le monde. Pour faire tourner plusieurs comptes Claude Code depuis un terminal, nous recommandons ccam, et nous le développons : vérifiez donc les tableaux au regard de vos propres besoins.

- **ccam** : des comptes côte à côte, une seule configuration partagée, la même conversation dans le compte suivant et, par défaut, rien qui tourne à côté de Claude Code. Gratuit, sans inscription, sous Linux, macOS et Windows.
- **Paradev** : plusieurs sortes d'agents dans une seule application de bureau, avec des worktrees et de la revue de code, sous macOS. Gratuit pour le travail en local ; l'accès à distance, les applications mobiles et le cloud sont payants.
- **claude-swap, clauth ou CCSwitcher** : une session en cours qui change de compte avant la limite. claude-swap et clauth peuvent aussi faire tourner des comptes côte à côte ; CCSwitcher est une application de la barre des menus macOS avec un seul compte actif.
- **CCS** : des modèles tiers et locaux à côté de vos comptes Claude, et Codex.
- **clausona, clauth ou CAAM** : des comptes Codex aussi, gérés depuis un terminal.
- **[De simples alias shell](/compare/aliases)** : deux comptes sans rien partager.

Le droit d'utiliser plus d'un compte dépend des conditions qui s'appliquent à chacun. Lisez ces conditions avant de commencer.

**Sièges Team et Enterprise.** Avec les choix automatiques (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, la touche `n` du tableau de bord et, si vous l'activez, [`auto_switch`](/features/auto-switch)), ccam passe aussi d'un siège à l'autre au sein d'une même organisation Claude Team ou Enterprise, ce qui peut enfreindre les conditions d'Anthropic. Lisez la [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) et renseignez-vous auprès de votre organisation et d'Anthropic avant de vous y fier.
