---
title: "Changement automatique de compte"
description: "Avec auto_switch activé, ccam déplace une session Claude Code arrêtée à sa limite vers un autre de vos comptes qui a de la marge et y poursuit la conversation."
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

Avec `auto_switch = true` (Linux et macOS), ccam déplace de lui-même une session vers un autre compte quand Claude Code l'arrête à une limite d'utilisation, et la conversation s'y poursuit sans que vous ayez à taper de commande. Ce réglage est désactivé par défaut et expérimental, et l'activer peut enfreindre les conditions de votre offre ([voir plus bas](#anthropic-s-terms)). Sans lui, vous changez de compte vous-même avec `ccam next --continue` ou `/ccam:switch` ([Continuer quand la limite est atteinte](/features/next)).

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**Sièges Team et Enterprise.** Sur des sièges Team et Enterprise, `auto_switch` fait passer votre travail sur un autre siège de la même organisation, ce qui peut enfreindre les conditions d'Anthropic. Lisez la [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) et renseignez-vous auprès de votre organisation et d'Anthropic avant de vous y fier.

## Activation

1. Activez le [plugin ccam](/docs/install#claude-code-plugin) dans chaque compte, et utilisez Claude Code 2.1.214 ou plus récent, qui transmet l'identifiant de son processus au hook du plugin (`CLAUDE_PID`).
2. Dans le [tableau de bord](/features/dashboard), ouvrez l'onglet Settings, sélectionnez `auto_switch`, appuyez sur `Enter` et confirmez ; ou ajoutez vous-même le réglage en haut de `config.toml`, au-dessus du premier `[[group]]`, `[[profile]]` ou `[[folder]]` :

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. Lancez vos nouvelles sessions par ccam : `ccam <name>`, un raccourci ou le tableau de bord. `auto_switch` active le [relais](/features/next#relay) : ccam continue donc de tourner à côté de chaque session interactive au lieu de se remplacer par Claude Code, ce qui coûte un processus ccam en attente par session.
4. Exécutez `ccam doctor`. Tant que `auto_switch` est activé, il signale les comptes sans le plugin ccam et les versions de Claude Code antérieures à 2.1.214 et, pour les sièges, rappelle la règle d'Anthropic qui s'y applique ([vérifications](/features/doctor)).

Sous Windows, ce réglage est ignoré, et `ccam doctor` le signale. Avec `relay = true`, vous pouvez quand même y déplacer une conversation vers un autre compte avec `/ccam:switch` et `/exit`.

## Ce qui se passe quand la limite est atteinte

1. Claude Code arrête un tour à une limite d'utilisation. Le hook du plugin choisit un autre compte qui a de la marge et arrête Claude Code.
2. ccam, qui tourne à côté de la session, affiche une notification de bureau dans les terminaux qui le permettent, par exemple `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`
3. ccam affiche la première ligne de l'exemple ci-dessus et exécute `ccam next --continue` pour cette session avec le compte choisi. Cette commande affiche les deux autres lignes et lance Claude Code avec les options, le mode de permission, le niveau d'effort et l'agent de la session, comme le fait le relais.
4. La nouvelle session commence par un message fixe, le seul qu'un changement envoie en votre nom (un changement après `/ccam:switch` n'envoie rien) :

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

Quand c'est un sous-agent qui a atteint la limite, le message est plutôt celui-ci, car les sous-agents, les workflows et les commandes en arrière-plan se sont arrêtés avec l'ancienne session :

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

Si le nouveau compte atteint à son tour sa limite, la même chose se produit. Les relevés de limite empêchent la chaîne de revenir à un compte avant sa réinitialisation : quand tous les comptes sont pleins, la session reste donc sur le dernier.

Pour arrêter un changement déjà commencé, appuyez sur Ctrl+C pendant que Claude Code se ferme : ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## Quand ccam déplace une session

ccam ne déplace une session que si toutes ces conditions sont réunies :

1. ccam a lancé la session dans un terminal, sans [`--no-auto-switch`](#keep-one-session-on-its-account), et continue de tourner à côté d'elle. C'est le cas des sessions interactives que vous lancez après avoir activé `auto_switch`. Une session lancée avant, ou sous une ancienne version de ccam, reçoit une notification qui se termine par ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` Les sessions sans surveillance (exécutions `-p` et sessions en arrière-plan), `claude remote-control` et Claude Code lancé sans ccam ne sont jamais déplacés.
2. Le compte a le plugin ccam activé et utilise Claude Code 2.1.214 ou plus récent.
3. Claude Code a écrit la requête refusée dans la conversation, avec son heure de réinitialisation, pour la limite sur 5 heures, hebdomadaire, Opus, Sonnet ou Fable de ce compte.
   - Quand un modèle Fable a épuisé son allocation hebdomadaire, Claude Code affiche `You've hit your Fable limit` ou `You're out of usage credits`, et la requête refusée nomme la semaine Fable. Il s'agit de la limite Fable : le compte suivant doit avoir de la marge dans sa propre semaine Fable.
   - Un plafond de dépenses, l'épuisement des crédits d'utilisation sur toute autre requête, une suspension décidée par une organisation, un ralentissement imposé par le serveur et la limite de débit d'une clé d'API ne déclenchent jamais de déplacement.
   - La limite d'un sous-agent ou d'un agent de workflow compte, même si la conversation principale ne fait que l'attendre. S'il s'agit d'une limite hebdomadaire Opus, Sonnet ou Fable, la session n'est déplacée que si la conversation elle-même tourne sur ce modèle.
4. ccam connaît l'offre du compte, d'après son `.claude.json` ou ce qu'a enregistré `ccam login`. Sinon, la notification se termine par `ccam does not know personal's plan, so auto_switch leaves this session.`
5. La session n'est pas connectée à Remote Control. Sous un autre compte, elle ne se reconnecterait pas à l'application depuis laquelle vous la pilotez : elle reste donc en place, et la notification le signale.
6. La limite se réinitialise dans plus de 15 minutes. Pour une attente plus courte, ccam laisse la session à Claude Code : `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. Vous n'avez tapé aucun prompt depuis la limite.
8. Un autre compte a de la marge ([voir plus bas](#which-account-it-moves-to)).

## Choix du compte de destination

ccam choisit comme le fait [`ccam next --auto`](/docs/account-selection#choosing-by-usage), avec `auto_max_usage`, `auto_strategy` et le modèle de la conversation, parmi les comptes du même type que celui que vous quittez : un autre siège de la même organisation Team ou Enterprise, ou une autre offre personnelle (Pro ou Max). `cross_org` et `--cross-org` ne s'appliquent pas ici. Le compte doit aussi être connecté avec une connexion que Claude Code peut renouveler, avoir une offre que ccam connaît, avoir les crédits d'utilisation désactivés, avoir approuvé ce dossier dans Claude Code et, si la conversation tourne avec un agent, partager cet agent. [Comment ccam choisit un compte](/docs/account-selection#when-auto-switch-chooses) détaille toutes les conditions.

Une fenêtre qui a un [relevé de limite](/features/usage#the-limit-record) compte comme pleine, et un compte vers lequel une autre session a été déplacée dans les 2 dernières minutes passe après les autres.

## Quand rien ne bouge

Quand aucun autre compte n'a de marge, rien ne bouge : Claude Code gère la limite comme d'habitude, en attendant dans la session ou en proposant ses options. La notification indique quel compte se libère en premier, par exemple `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` Pour des sièges, elle indique `None of your other accounts in Acme has room now`.

Quand les conditions supplémentaires que doit remplir le compte (voir plus haut) écartent tous les comptes qui ont de la marge, la notification nomme le compte et la raison :

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

Le hook apprend qu'une conversation tourne avec un agent par le réglage `agent`, ou par la ligne qui nomme l'agent, que Claude Code écrit dans la conversation de temps en temps et à la fin de la session. Si, jusque-là, seul le `--agent` de la session le nomme et que le compte choisi ne partage pas les agents, `ccam next --continue` ne lance rien et garde la note, et une deuxième notification de bureau indique ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` Le message d'erreur, sur la sortie d'erreur standard, ajoute : ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``.

## Garder une session sur son compte

Un déplacement redémarre Claude Code, et les agents et workflows en cours à ce moment-là s'arrêtent. Pour un travail qui doit rester dans une seule session, sur un seul compte, comme une longue analyse de sécurité, démarrez la session avec `--no-auto-switch` :

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

L'option se place avant le nom du compte, si bien qu'une commande raccourci comme `ccwork` ne peut pas la recevoir ; utilisez plutôt `ccam --no-auto-switch work`. Elle ne vaut que pour cette session : `auto_switch` reste activé pour les autres. Vous ne pouvez pas l'ajouter à une session déjà en cours : tapez `/exit`, puis reprenez la conversation avec la seconde commande.

À une limite d'utilisation, la session reste où elle est, et la notification le dit : `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` Claude Code gère alors la limite lui-même ; à partir de la version 2.1.234, il attend dans la session et continue après la réinitialisation d'une limite sur 5 heures, sauf si la session est connectée à Remote Control : envoyez alors un prompt après la réinitialisation. ccam enregistre la limite comme d'habitude, si bien que les choix automatiques ignorent le compte jusque-là.

Vous pouvez toujours déplacer la conversation vous-même avec `/ccam:switch` ou `ccam next --continue`. Après `/ccam:switch`, le relais démarre la session sur le nouveau compte avec `--no-auto-switch` également ; `ccam next --continue` la démarre sans. `--no-auto-switch` et `--fallback` ne fonctionnent pas ensemble.

## Ce que coûte un changement

- Claude Code redémarre, ce qui prend quelques secondes.
- Les shells en arrière-plan, les serveurs de développement et les agents lancés par Claude s'arrêtent avec l'ancienne session.
- Le nouveau compte relit toute la conversation avec sa première réponse, comme avec [`ccam next --continue`](/features/next#continue), et ccam en indique la taille. Un changement n'utilise jamais [`--brief`](/features/next#brief).

## Ce que le changement automatique ne fait jamais

`auto_switch` ne change jamais de compte avant que Claude Code ne signale une limite, ne surveille jamais votre utilisation en arrière-plan, et ne copie, ne renouvelle ni ne transmet jamais de connexion.

## Les conditions d'Anthropic

Sur des sièges Team et Enterprise, `auto_switch` fait passer votre travail sur un autre siège de la même organisation. Le centre d'aide d'Anthropic indique : « Each seat on a Team plan is assigned to one named individual, and only that person may use it » (chaque siège d'une offre Team est attribué à une personne nommément désignée, et seule cette personne peut l'utiliser) et « Users can't route their work through another user's account to use that user's remaining usage » (les utilisateurs ne peuvent pas faire passer leur travail par le compte d'un autre utilisateur pour profiter de l'utilisation qui reste à celui-ci) ([offres Team](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129) ; de même pour les [offres Enterprise](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)).

Pour les offres personnelles (Pro, Max), les conditions d'Anthropic ne disent pas si vos propres comptes peuvent automatiquement prendre le relais les uns des autres quand une limite est atteinte. Les [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) interdisent d'accéder aux Services « through automated or non-human means, whether through a bot, script, or otherwise » (par des moyens automatisés ou non humains, que ce soit au moyen d'un bot, d'un script ou autrement) sans autorisation explicite d'Anthropic, et un changement envoie en votre nom l'un des messages fixes ci-dessus. La [Usage Policy](https://www.anthropic.com/legal/aup), en vigueur depuis le 12 novembre 2026, range « Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products » (contourner ou perturber intentionnellement les capacités, restrictions ou garde-fous établis dans nos produits) parmi ce qu'elle interdit.

ccam n'affirme pas que `auto_switch` respecte ces conditions. C'est à vous de décider de l'activer, et le risque vous revient aussi : Anthropic peut suspendre un compte, ou l'accès d'une organisation Team ou Enterprise, si elle estime que les conditions ne sont pas respectées.

## Voir aussi

- [Continuer quand la limite est atteinte](/features/next)
- [Comment ccam choisit un compte](/docs/account-selection)
- [Utilisation de tous les comptes](/features/usage)
- [Vérifier et réparer](/features/doctor)
