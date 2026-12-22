---
title: "Questions fréquentes"
metaTitle: "FAQ ccam : plusieurs comptes Claude Code"
description: "Réponses aux questions sur ccam, les comptes Claude Code, les limites d'utilisation, le partage, la confidentialité et les systèmes pris en charge."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "8a178916aab6"
---

## ccam est-il un outil officiel d'Anthropic ?

Non. ccam est un projet open source non officiel, qui n'est ni affilié à Anthropic ni approuvé par l'entreprise. Il s'appuie sur la variable d'environnement `CLAUDE_CONFIG_DIR`, que [Claude Code documente](https://code.claude.com/docs/en/env-vars) pour faire tourner plusieurs comptes côte à côte.

## Ai-je le droit d'utiliser plusieurs comptes Claude Code ?

Cela dépend des conditions de chaque compte et, pour les comptes professionnels, de la politique de votre organisation : les [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) d'Anthropic pour Pro et Max, ses [Commercial Terms](https://www.anthropic.com/legal/commercial-terms) pour Team et Enterprise, et sa [Usage Policy](https://www.anthropic.com/legal/aup) pour tous. Lisez-les avant d'utiliser plusieurs comptes. ccam n'augmente, ne fusionne ni ne masque les limites d'un compte, et chaque compte s'arrête toujours aux siennes. ccam déplace votre travail vers un autre de vos comptes quand vous le demandez, ou de lui-même quand une limite est atteinte, si vous activez [`auto_switch`](/features/auto-switch) (Linux et macOS). Vérifiez que c'est permis pour vos comptes avant de vous en servir ; la décision vous appartient.

**Sièges Team et Enterprise.** Les choix automatiques de compte (`ccam next`, `--fallback`, `ccam pick`, [`ccam agent`](/features/agent), la touche `n` du tableau de bord et [`auto_switch`](/features/auto-switch) si vous l'activez) passent aussi d'un siège à l'autre au sein d'une même organisation Claude Team ou Enterprise. Le centre d'aide d'Anthropic indique : « Each seat on a Team plan is assigned to one named individual, and only that person may use it » (chaque siège d'une offre Team est attribué à une personne nommément désignée, et elle seule peut l'utiliser) et « Users can't route their work through another user's account to use that user's remaining usage » (un utilisateur ne peut pas faire passer son travail par le compte d'un autre pour profiter de l'utilisation qui reste à celui-ci) ([offres Team](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129) ; de même pour les [offres Enterprise](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)). Utiliser les choix automatiques entre sièges peut donc enfreindre les conditions d'Anthropic. C'est à vous de décider de vous en servir dans ce cas : renseignez-vous auprès de votre organisation et d'Anthropic avant de vous y fier. Les offres personnelles (Pro, Max) relèvent du paragraphe précédent.

## ccam contourne-t-il les limites d'utilisation ?

Pas au-delà de la limite propre à chaque compte : chaque compte garde ses limites et s'y arrête, et ccam ne les augmente, ne les fusionne ni ne les masque. ccam les affiche et vous laisse continuer sur un autre de vos comptes quand l'un d'eux est à court ; avec `auto_switch` activé, il le fait de lui-même (voir la question suivante). Entre les sièges d'une même organisation Team ou Enterprise, continuer sur un autre siège consomme l'utilisation restante de ce siège, ce que le centre d'aide d'Anthropic exclut pour le siège d'un autre utilisateur (voir Sièges Team et Enterprise ci-dessus).

## ccam peut-il changer de compte de lui-même quand une session atteint sa limite ?

Seulement si vous l'activez. Avec `auto_switch = true` en haut de `~/.config/ccam/config.toml` (Linux et macOS ; désactivé par défaut et expérimental), quand Claude Code arrête une session interactive (lancée par ccam) à une limite sur 5 heures, hebdomadaire, Opus, Sonnet ou Fable, ccam met fin à la session et poursuit la conversation sous un autre de vos comptes qui a de la marge : un autre siège de la même organisation Team ou Enterprise, ou une autre offre personnelle (Pro, Max). Il ne change jamais de compte avant la limite, ne surveille jamais votre utilisation en arrière-plan et ne fait jamais sortir le travail d'une organisation Team ou Enterprise, ni ne l'y fait entrer.

Sur des sièges, il fait passer votre travail d'un siège à l'autre, ce qui peut enfreindre les conditions d'Anthropic (voir Sièges Team et Enterprise ci-dessus). Pour les offres personnelles, les conditions d'Anthropic ne tranchent pas clairement la question : les Consumer Terms interdisent d'accéder aux Services « through automated or non-human means » (par des moyens automatisés ou non humains) sauf autorisation explicite d'Anthropic, et un changement de compte envoie un message en votre nom. C'est à vous de décider de l'activer.

La page [`auto_switch`](/features/auto-switch) détaille chaque condition et ce que coûte un changement.

## Comment utiliser deux comptes Claude Code sur un même ordinateur ?

Donnez à chaque compte son propre dossier de configuration avec `CLAUDE_CONFIG_DIR`. ccam s'en charge pour vous : exécutez `ccam add` pour chaque compte, puis lancez-les avec `ccam personal` et `ccam work`, ou avec des raccourcis dont vous choisissez le nom, comme `ccwork`. La page [Première configuration](/docs/quick-start) vous guide pas à pas, et le [guide](/guides/multiple-claude-code-accounts) montre aussi comment procéder à la main.

## Comment poursuivre une conversation sur un autre compte ?

Exécutez `ccam next --continue` dans le dossier : la commande fait passer la dernière conversation du dossier au compte suivant (`--auto` pour celui qui a le plus de marge). Dans Claude Code, `/ccam:switch`, fourni par le [plugin ccam](/docs/install#claude-code-plugin), fait de même pour la session en cours. Quand les deux comptes partagent l'historique des conversations (`ccam group set default --add history`, ou un groupe rien qu'à eux : `ccam group add pair --items history --members work,side`), le nouveau compte ouvre exactement cette conversation ; sinon, Claude Code la copie dans l'historique du nouveau compte. Ajoutez `--brief` pour que le nouveau compte démarre sur un court résumé plutôt que sur toute la conversation. Toutes les options sont décrites dans [Continuer quand la limite est atteinte](/features/next).

## ccam voit-il ou envoie-t-il mes identifiants ?

ccam ne partage ni ne copie jamais votre connexion Claude d'un compte à l'autre, et ne copie jamais les connexions aux serveurs MCP. Il ne lit le jeton d'accès d'un compte que pour demander l'utilisation de ce compte au point de terminaison d'utilisation d'Anthropic : pour `ccam usage`, le tableau de bord, `ccam doctor` et les choix automatiques (`ccam next --auto`, `ccam pick`, `ccam agent`, `--fallback`, et `auto_switch` quand une session atteint sa limite). Il ne renouvelle un jeton expiré que dans le tableau de bord et avec `ccam usage --refresh`, et fait renouveler par Claude Code une connexion qui se trouve dans le trousseau macOS ; avec `usage_source = "claude"`, il n'envoie aucun jeton nulle part et ne lit la connexion enregistrée (le fichier, ou l'entrée du trousseau macOS) que pour savoir si elle fonctionne encore. `ccam ext` et `ccam doctor` lisent les noms des connexions MCP d'un compte, jamais leurs jetons. ccam n'a aucune télémétrie. En dehors de ces consultations, la seule requête qu'il envoie de lui-même est la recherche, par le tableau de bord, d'une version plus récente de ccam sur GitHub, et elle ne transmet rien sur vous ni sur vos comptes.

## Comment se connecter sur un serveur distant ?

Exécutez `ccam add` ou `ccam login <name>` dans la session SSH, comme d'habitude. Claude Code attend la connexion sur le serveur : le navigateur de votre ordinateur arrive donc sur une page `http://localhost:<port>/callback?code=…` qui ne se charge pas. Copiez cette adresse depuis le navigateur et collez-la dans le terminal : ccam la transmet à Claude Code sur le serveur, qui termine la connexion. L'adresse contient un code à usage unique : ne la partagez pas.

## Où sont stockés mes comptes ?

Dans `~/.local/share/ccam/profiles/<name>/`, à raison d'un dossier par compte. Sous macOS, Claude Code garde la connexion elle-même dans le trousseau, sous un nom dérivé de ce dossier : c'est pourquoi `ccam rename` y conserve l'ancien nom du dossier.

## Que devient mon dossier ~/.claude existant ?

Rien, sauf si vous lancez `ccam import` ou `ccam migrate`. L'import enregistre le dossier là où il se trouve : `claude` lancé directement et `ccam <name>` continuent donc d'utiliser le même compte et les mêmes paramètres. `ccam migrate` copie ses paramètres, `CLAUDE.md`, ses extensions et ses serveurs MCP dans le groupe partagé `default`, et se contente de lire le dossier.

## Quels systèmes ccam prend-il en charge ?

Linux (Ubuntu, Debian, Fedora, Arch, Alpine et d'autres), macOS et Windows 10 et 11, en natif ou dans WSL. Sous Windows, partager des fichiers comme `settings.json` exige le Mode développeur ; les dossiers partagés fonctionnent sans lui, et dans ce cas le premier `ccam add` crée le groupe `default` avec seulement les serveurs MCP et les extensions ([le partage sous Windows](/features/share#on-windows)).

## Pourquoi un serveur MCP n'apparaît-il que dans un seul compte ?

Les serveurs ajoutés pendant une session avec `claude mcp add` ne sont enregistrés que pour ce compte et, sans `-s user`, que pour le dossier courant. ccam vous le signale au prochain démarrage du compte, et `ccam mcp list` et `ccam ext` les affichent ; déplacez le serveur vers le groupe partagé avec `ccam mcp import <account> <server>`.

## ccam ralentit-il Claude Code ?

Lancer Claude Code par ccam ajoute environ 4 millisecondes, mesurées avec `scripts/perf-check.sh` sur un ordinateur portable. ccam lit un petit fichier, vérifie les liens partagés puis se remplace par `claude` : par défaut, il ne tourne donc pas pendant que vous travaillez. Windows ne sait pas remplacer un processus : ccam y lance Claude Code et l'attend, sans rien faire d'autre. Avec `relay` ou `auto_switch` activé, ccam continue de tourner de la même façon à côté de chaque session interactive, pour pouvoir poursuivre la conversation sur un autre compte.

## Comment mettre à jour ccam ?

Exécutez `ccam update`. La commande télécharge la dernière version, vérifie sa somme de contrôle et remplace le fichier `ccam` ; `ccam update --check` indique seulement s'il existe une version plus récente. Le tableau de bord vous prévient aussi quand une nouvelle version est disponible, et `U` l'installe après confirmation ; ccam ne se met jamais à jour tout seul. Si vous avez installé le paquet `.deb`, installez plutôt le nouveau `.deb` avec apt. Voir [Mettre à jour](/docs/install#update).

## Comment désinstaller ccam ?

Exécutez `ccam uninstall`. La commande liste ce qui va disparaître et demande d'abord confirmation, puis supprime tous les comptes (après les avoir déconnectés), les commandes raccourcis, `~/.config/ccam`, `~/.local/share/ccam`, `~/.local/state/ccam` et la commande `ccam`. Un `~/.claude` importé reste en place, avec une copie de ce qu'il partageait dans ses groupes. Voir [Installer ccam](/docs/install#uninstall).
