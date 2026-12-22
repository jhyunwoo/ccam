---
title: "ccam et les autres sélecteurs de compte Claude Code"
description: "ccam comparé à claude-swap, CCS, clausona, clauth, CAAM, cux et d'autres outils pour changer de compte Claude Code, et quelle approche convient à quel usage."
updated: 2026-12-22
order: 2
translation: machine
sourceHash: "a67314a8758c"
---

Pour changer de compte Claude Code, les outils s'y prennent de deux façons. La plupart remplacent la connexion à l'intérieur de l'unique dossier `~/.claude` : un seul compte est alors actif à la fois. D'autres, dont ccam, donnent à chaque compte son propre dossier grâce à `CLAUDE_CONFIG_DIR` : chaque compte reste connecté, et plusieurs peuvent tourner en même temps. ccam y ajoute le partage des paramètres et des serveurs MCP, et sait poursuivre une conversation dans le dossier d'un autre compte.

## Remplacer la connexion ou séparer les dossiers ?

**Remplacer la connexion** laisse un seul jeu de paramètres, de serveurs MCP et d'historique, puisqu'il n'y a qu'un dossier. Le changement est rapide, et une session en cours peut basculer sur la nouvelle connexion. Mais un seul compte est actif à la fois, pour tous les terminaux et éditeurs en même temps.

Pour faire l'échange, l'outil garde une copie de la connexion de chacun des autres comptes et la remet en place au besoin. Claude Code remplace le jeton de renouvellement d'une connexion chaque fois qu'il la renouvelle : chaque copie enregistrée doit donc rester synchronisée avec les sessions en cours. Les comptes déconnectés, ou qui redemandent `/login` après un changement, figurent parmi les problèmes que ces projets corrigent le plus souvent.

**Des dossiers séparés**, c'est la méthode que [décrit la documentation de Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Tous les comptes restent connectés, et vous pouvez faire tourner côte à côte une session professionnelle et une session personnelle. Chaque connexion reste dans son propre dossier, où Claude Code la renouvelle comme d'habitude. La contrepartie : chaque dossier démarre avec ses propres paramètres, serveurs MCP et historique, à moins qu'un outil ne les partage.

## Comparaison des outils

D'après la documentation et le code source de chaque projet, consultés le 20 octobre 2026 (clausona : v0.12.0-beta). « Non documenté » signifie que le projet n'en dit rien, pas que la fonctionnalité manque.

| Outil | Approche | Plusieurs comptes à la fois | Utilisation sur 5 heures et sur la semaine | Quand une limite est atteinte | Plateformes |
| --- | --- | --- | --- | --- | --- |
| ccam | Dossiers séparés | Oui | Oui, `ccam usage` | Une notification dans la session ; `ccam next --auto --continue` ou `/ccam:switch` déplace la conversation vers le compte qui a le plus de marge, avec ou sans historique partagé ; `auto_switch` (Linux, macOS), facultatif, la déplace de lui-même ; `ccam --fallback` relance les tâches `-p` ; `ccam pick` répartit les workers | Linux, macOS, Windows |
| [claude-swap](https://github.com/realiti4/claude-swap) | Remplace la connexion ; dossiers séparés avec `cswap run` | Oui, avec `cswap run` | Oui | `cswap auto` change de connexion à un seuil ; la session en cours continue | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Dossiers séparés | Oui | En partie | Des pools de comptes transmettent les requêtes au compte suivant via un proxy local | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Dossiers séparés | Oui | Oui | Des routes choisissent avant chaque exécution un compte qui a encore du quota, peuvent attendre une réinitialisation et attribuent des comptes distincts aux workers | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Remplace la connexion ; dossiers séparés avec `clauth start` | Oui, avec `clauth start` | Oui | Passe au compte suivant d'une chaîne de repli | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Remplace la connexion, ou profils isolés | Oui, avec des profils isolés | Oui | `caam run` relance les commandes non interactives sur un autre compte | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Remplace la connexion et enveloppe `claude` | Non, un seul compte actif | Oui | Remplace la connexion et reprend la même conversation | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Remplace la connexion | Non | Oui | Changement facultatif à un seuil | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Remplace la connexion | Non | Oui | Changement facultatif à 100 % | macOS |

ccswap est un fork de claude-swap qui gère aussi les connexions Codex. [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) et [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) donnent eux aussi à chaque compte son propre dossier. Plusieurs de ces outils prennent également en charge d'autres agents de code, comme Codex ou Gemini.

## Comment ils sont construits

| Outil | Écrit en | Pendant que Claude Code tourne | Copie les connexions d'un endroit à l'autre | Ce que les comptes peuvent partager |
| --- | --- | --- | --- | --- |
| ccam | Go, un seul binaire statique | Rien par défaut : ccam se remplace par `claude` (sous Windows, où c'est impossible, il attend que Claude Code se termine) ; avec `relay` ou `auto_switch` activé, ccam continue de tourner à côté des sessions interactives | Non | Des groupes : chacun indique les éléments qu'il partage et ses comptes ; un compte peut appartenir à plusieurs groupes |
| claude-swap | Python 3.12+, installé avec uv ou pipx | Rien avec `cswap run` ; `cswap auto` et l'application de la barre des menus restent actifs | Oui, quand il remplace la connexion | Avec `cswap run` : paramètres, `CLAUDE.md` et extensions ensemble, historique en option ; serveurs MCP copiés à chaque lancement |
| CCS | Node.js 18+ ou Bun | CCS reste le processus parent ; les pools ajoutent un proxy local | Non pour ses dossiers de compte ; les pools gardent leurs propres connexions | Partagé ou local selon le compte, historique dans des groupes de contexte ; serveurs MCP copiés |
| clausona | TypeScript, Node.js 20+ | `claude` lancé directement passe par une fonction shell ; `clausona run` garde Node comme processus parent ; un processus Node en arrière-plan après chaque sortie | Non, mais il renouvelle lui-même les jetons des comptes inactifs pour lire leur utilisation | Tout sauf les fichiers propres à chaque compte, à partir d'un compte principal ; historique en option ; les serveurs ajoutés avec `claude mcp add` ne sont pas partagés |
| clauth | Rust | clauth reste le processus parent | Oui, quand il remplace la connexion | Tout `~/.claude`, ou rien |
| CAAM | Go | Selon le mode ; un démon facultatif | Oui, en mode coffre-fort | Fixé par le mode ; serveurs MCP copiés à chaque lancement |
| cux | Go | Un wrapper reste autour de `claude` | Oui | Tout : un seul dossier |
| CCSwitcher, Claude Switcher | Applications macOS (Swift, Python) | L'application de la barre des menus | Oui | Tout : un seul dossier |

## Les points forts de ccam

### Les connexions restent là où Claude Code les a mises

ccam ne copie jamais de connexion Claude d'un endroit à un autre. La connexion de chaque compte reste dans son propre dossier, ou sous macOS dans l'élément du trousseau propre à ce dossier, et c'est Claude Code qui la renouvelle. Aucune copie enregistrée ne risque donc de se désynchroniser. Un `~/.claude` existant enregistré avec `ccam import` garde l'élément du trousseau qu'utilise `claude` lancé directement : il reste connecté dans les deux cas.

ccam ne renouvelle un jeton expiré que dans le tableau de bord et avec `ccam usage --refresh`. Pour une connexion dans le trousseau macOS, il démarre Claude Code un instant et lui fait renouveler le jeton. Toute autre connexion, il la renouvelle lui-même : il prend d'abord un verrou et refuse tant que ce compte tourne, quelle que soit la façon dont Claude Code a été lancé (sessions en arrière-plan et leur démon compris), et tant que Claude Code renouvelle lui-même cette connexion : il ne remplace donc jamais de jeton pendant qu'une session s'en sert.

### Par défaut, rien ne tourne entre vous et Claude Code

ccam lit un fichier, vérifie ses liens et se remplace par `claude` (`exec`). Par défaut, pendant que vous travaillez, il n'y a ni processus ccam, ni wrapper, ni proxy, ni démon : l'entrée standard, les signaux et le code de sortie appartiennent à Claude Code, et ses requêtes partent directement chez Anthropic. Windows ne sait pas remplacer un processus : ccam y lance Claude Code dans la même console et attend son code de sortie, sans rien faire d'autre. Avec `relay = true` ou `auto_switch = true`, ccam continue de tourner de cette façon à côté des sessions interactives, pour pouvoir poursuivre une conversation sur un autre compte ; les requêtes de Claude Code partent toujours directement chez Anthropic.

Lancer un compte de cette façon ajoute environ 4 ms, moins de 6 ms au 95e centile, avec un pic de mémoire de 8 Mo ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) avec hyperfine, 300 exécutions). Sur le même portable, le seul démarrage de l'interpréteur Python prend 13 ms, et celui de Node.js 31 ms, avant même qu'un programme fasse quoi que ce soit.

### Les groupes décident de ce qui est partagé

Les serveurs MCP, `settings.json`, `CLAUDE.md`, les extensions (agents, commandes, skills, plugins) et l'historique des conversations sont cinq éléments distincts. Un groupe indique les éléments qu'il partage et les comptes qui en font partie : deux comptes professionnels peuvent ainsi partager l'historique dans un groupe `work` pendant qu'un compte personnel garde le sien, et tous les trois partagent les mêmes serveurs MCP par le groupe `default`. `ccam group set work --add memory` met à jour tous les comptes du groupe en un seul plan ; le [tableau de bord](/features/dashboard) fait de même avec des cases à cocher et grise un élément qu'un compte reçoit déjà d'un autre groupe.

- Les serveurs MCP sont transmis avec `--mcp-config` au lancement : par défaut, un lancement ne touche donc jamais à `.claude.json`, le fichier que Claude Code réécrit pendant qu'il tourne. ccam n'y écrit que lors d'étapes qui l'annoncent, sous le verrou de Claude Code et avec une sauvegarde : pour Remote Control après vous avoir posé la question, quand un compte quitte ou rejoint le partage MCP, et pour `ccam mcp import`. `ccam mcp add` ajoute un serveur une seule fois pour tout le groupe.
- Les autres éléments sont des liens vers le dossier du groupe : une modification faite dans un compte apparaît aussitôt dans les autres. Rien n'est copié au lancement.
- Les connexions, `.claude.json` et l'état d'exécution ne sont jamais partagés.

### Chaque modification est annoncée et sauvegardée

`ccam group` et `ccam migrate` affichent un plan et demandent confirmation avant de déplacer quoi que ce soit. Quand un fichier diffère entre un compte et son groupe, c'est vous qui choisissez : garder celui du groupe, utiliser le vôtre ou fusionner le JSON ; à l'intérieur des dossiers, la copie du groupe reste en place et le plan nomme les fichiers qui diffèrent. Les originaux vont dans `.ccam-backup/<time>/`, un compte supprimé est déconnecté et son dossier part dans un dossier de corbeille, et les fichiers sont remplacés en un seul renommage : une écriture interrompue laisse l'ancien fichier intact. `--dry-run` montre ce que feraient le lancement, le partage, la migration, les raccourcis, les mises à jour et les réparations. `ccam doctor --fix` répare les liens cassés et les permissions.

### La même conversation dans le compte suivant

`ccam next --auto --continue` interroge tous les comptes en même temps sur leur utilisation, ouvre celui qui a le plus de marge et poursuit la conversation. Avec un historique partagé, c'est la même conversation ; sinon, Claude Code la copie dans le nouveau compte (`--resume <file> --fork-session`), et ccam indique combien de jetons la première réponse relit.

Quand une limite arrête une session, le hook du plugin ccam affiche une notification, et `/ccam:switch` passe la conversation à un autre compte. Par défaut, c'est vous qui décidez quand changer. Avec `auto_switch` activé (Linux, macOS), ccam déplace la session lui-même, mais seulement après que Claude Code l'a arrêtée à une limite, et seulement vers un compte du même type que celui qu'elle quitte : un autre siège de la même organisation, ou une autre offre personnelle ([détails](/features/auto-switch)).

Rien ne surveille votre utilisation en arrière-plan, et par défaut les choix automatiques ne font jamais sortir le travail d'une organisation Team ou Enterprise, ni ne l'y font entrer : une conversation d'entreprise n'atterrit donc jamais par accident sur un compte privé. La ligne d'état suggère la commande dès qu'un compte atteint 90 %.

Les scripts ne peuvent pas vous attendre : `ccam --fallback work -p "…"` change donc de compte à leur place. Quand le compte atteint sa limite, la même commande est relancée avec le compte qui a le plus de marge, et seule la sortie de l'exécution qui a abouti est affichée. Un échec qui ne vient pas d'une limite d'utilisation est transmis tel quel. Pour des workers en parallèle, `ccam pick` donne à chacun un compte différent qui a de la marge, et les deux commandes quittent avec le code 75 quand plus aucun compte n'en a.

### Le bon compte dans chaque dossier

Avec `ccam folder work ~/code/company`, tout lancement sans nom de compte dans ce dossier utilise `work`, tandis que vos autres projets gardent le compte par défaut. Le réglage se trouve dans le même `config.toml` que lit chaque lancement : il ne coûte donc aucun temps.

### Un seul binaire, des téléchargements vérifiés

ccam est un binaire statique d'environ 10 Mo, sans environnement d'exécution à installer, pour Linux, macOS et Windows. Les scripts d'installation (`install.sh`, `install.ps1`) et `ccam update` vérifient chaque téléchargement avec les sommes de contrôle SHA-256 de la version, et ccam ne se met jamais à jour sans demander. Il n'a aucune télémétrie : ses seules requêtes sont les consultations de l'utilisation de vos comptes auprès d'Anthropic, en parallèle, avec un délai maximal de 3 secondes et un cache de 60 secondes, la recherche sur GitHub d'une version plus récente à l'ouverture du tableau de bord, et les téléchargements que vous demandez. Avec `usage_source = "claude"`, même ces consultations passent par Claude Code, et ccam n'envoie aucun jeton.

## Ce que les autres outils font de plus

- claude-swap, clauth, cux, CAAM et CCSwitcher savent changer de compte d'eux-mêmes dans une session interactive en cours quand un compte franchit un seuil d'utilisation. ccam change de compte pour les exécutions `-p` avec `--fallback`, mais ne déplace une session interactive de lui-même qu'avec `auto_switch` activé (Linux, macOS), et seulement après que Claude Code l'a arrêtée à une limite ; sinon, c'est vous qui la déplacez, avec la notification affichée quand la limite est atteinte et `/ccam:switch`.
- Sous Windows sans le Mode développeur, ccam partage les dossiers mais ne peut pas partager de fichiers isolés comme `settings.json` (le premier `ccam add` ne partage alors que les serveurs MCP et les extensions) ; claude-swap et CCS les y copient à la place.
- CCSwitcher, Claude Switcher et claude-swap affichent l'utilisation dans la barre des menus de macOS.
- CCS, clausona, CAAM, clauth, ccswap et Claude Switcher gèrent aussi Codex et d'autres agents de code.
- clausona active et désactive aussi les extensions compte par compte (`ccam ext` se contente de les afficher), suit lui-même le coût local en jetons (ccam confie cette tâche à [ccusage](https://ccusage.com) : `ccam ccusage`) et fournit des plugins Claude Code qui font tourner des flottes de workers dans tmux et d'autres terminaux.
- CAAM, CCSwitcher et Claude Switcher s'installent avec Homebrew, et clauth et CAAM signent les sommes de contrôle de leurs versions. ccam s'installe avec son script, un `.deb` ou `go install`, et vérifie des sommes de contrôle non signées.

## Lequel choisir ?

Choisissez un outil qui remplace la connexion si vous utilisez un compte à la fois, ou si vous voulez qu'une session en cours change de compte sans redémarrer, même avant d'atteindre la limite. Choisissez ccam si vous voulez des comptes côte à côte, une seule configuration partagée, la même conversation dans le compte suivant et, par défaut, rien qui tourne à côté de Claude Code, sous Linux, macOS ou Windows. Si vous n'avez besoin de rien partager, de [simples alias shell](/compare/aliases) suffisent.

Le droit d'utiliser plus d'un compte dépend des conditions qui s'appliquent à chacun. Lisez ces conditions avant de commencer.

**Sièges Team et Enterprise.** Avec les choix automatiques (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, la touche `n` du tableau de bord et, si vous l'activez, [`auto_switch`](/features/auto-switch)), ccam passe aussi d'un siège à l'autre au sein d'une même organisation Claude Team ou Enterprise, ce qui peut enfreindre les conditions d'Anthropic. Lisez la [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) et renseignez-vous auprès de votre organisation et d'Anthropic avant de vous y fier.
