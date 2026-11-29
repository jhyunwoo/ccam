---
title: "Que faire quand Claude Code atteint sa limite"
description: "Attendez la réinitialisation ou reprenez tout de suite la conversation sur un autre compte Claude Code. Les limites sur 5 heures et hebdomadaires, pas à pas."
updated: 2026-11-29
order: 2
translation: machine
sourceHash: "3c9d6f6f4f66"
---

Quand un compte atteint sa limite d'utilisation (on parle souvent de « rate limit »), deux choix s'offrent à vous : attendre que la limite se réinitialise, ou poursuivre dès maintenant la même conversation sur un autre de vos comptes. Avec ccam, la seconde option tient en une commande : `ccam next --auto --continue`.

## Quelles sont les limites de Claude Code ?

Avec les offres Pro et Max, Claude Code a une [limite de session sur 5 heures et une limite hebdomadaire](https://support.claude.com/en/articles/11145838-using-claude-code-with-your-pro-or-max-plan). Ces deux limites valent aussi pour Claude sur le web et dans les applications, et chaque utilisation compte pour les deux à la fois. Quand l'une est épuisée, Claude Code [affiche un message](https://code.claude.com/docs/en/errors#youve-hit-your-session-limit) comme « You've hit your session limit · resets 3:45pm ». Passer à un autre modèle ne sert à rien, car les limites portent sur tous les modèles.

## Option 1 : attendre la réinitialisation

Si vous n'avez qu'un compte, attendez. Les versions récentes de Claude Code [patientent dans la session ouverte](https://code.claude.com/docs/en/interactive-mode#wait-for-a-usage-limit-to-reset) et reprennent la tâche d'elles-mêmes dès que la limite se réinitialise. Dans Claude Code, `/usage` indique quelle part des limites de votre offre vous avez déjà consommée.

## Option 2 : continuer tout de suite sur un autre compte

Si vous avez un second compte, vous pouvez poursuivre la même conversation immédiatement. Il suffit de tout configurer une fois :

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work
ccam group set default --add history
ccam statusline install
```

La ligne d'état affiche désormais le compte et son utilisation sur 5 heures pendant que vous travaillez : la limite ne vous prend plus par surprise.

Quand la limite est atteinte, quittez Claude Code (`/exit`), puis lancez :

```sh
ccam usage
```

```console
 1 personal  just now
   5-hour   ████████████████████ 100%  resets in 22m
   Weekly   ██████████████░░░░░░  68%  resets in 1d 9h
 2 work      just now
   5-hour   ██░░░░░░░░░░░░░░░░░░   8%  resets in 4h 12m
   Weekly   ████░░░░░░░░░░░░░░░░  19%  resets in 5d 2h
→ Most headroom: work   (open it with ccam next --auto)
```

Ouvrez la conversation dans le compte qui a le plus de marge :

```sh
ccam next --auto --continue
```

Claude Code démarre sous `work` et rouvre la conversation la plus récente du dossier courant, avec tout ce qui a été dit jusque-là. Grâce au partage de l'historique (`ccam group set default --add history` plus haut), les deux comptes travaillent sur la même conversation ; sans ce partage, Claude Code copie la conversation dans `work`, et ccam vous indique combien de jetons la première réponse doit relire.

Avec le [plugin ccam](/docs/install#claude-code-plugin) dans Claude Code, une session qui s'arrête à sa limite affiche une notification et enregistre la fenêtre pleine : `ccam next --auto` ne choisit donc plus ce compte avant sa réinitialisation. `/ccam:switch` (ou `/ccam:switch work`) note la conversation pour `ccam next --continue`, qui reprend alors exactement celle-ci.

**Sièges Team et Enterprise.** Avec les choix automatiques (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, la touche `n` du tableau de bord et, si vous l'activez, [`auto_switch`](/features/auto-switch)), ccam passe aussi d'un siège à l'autre au sein d'une même organisation Claude Team ou Enterprise, ce qui peut enfreindre les conditions d'Anthropic. Lisez la [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) et renseignez-vous auprès de votre organisation et d'Anthropic avant de vous y fier.

## ccam change-t-il de compte automatiquement ?

Seulement si vous l'activez.

- Par défaut, ccam ne tourne pas pendant que vous travaillez : il lance Claude Code et se remplace par lui, et c'est vous qui décidez quand changer de compte. `ccam next --auto` prend le compte qui a le plus de marge, au sein d'une même organisation Team ou Enterprise, ou parmi les offres personnelles ([comment ccam choisit](/docs/account-selection#choosing-by-usage)).
- Avec `relay = true` dans `config.toml`, ccam reste au contraire actif à côté de la session : `/ccam:switch` poursuit alors la conversation de lui-même, en gardant les options de la session, son mode de permission, son niveau d'effort et son agent. Avant de faire passer la conversation sur un compte d'une autre organisation, ccam vous pose la question.
- Avec `auto_switch = true` (Linux et macOS ; expérimental), ccam change aussi de compte de lui-même : quand Claude Code arrête la session à sa limite et qu'un autre compte du même type a de la marge, ccam met fin à la session et poursuit la conversation sur ce compte ([conditions et coûts](/features/auto-switch)).

D'autres outils remplacent plutôt la connexion d'une session en cours ; [ccam et les autres sélecteurs de compte](/compare/account-switchers) explique la différence.

## Points à retenir

- Lancez `ccam next --continue` dans le dossier où vous travailliez : les conversations sont rangées par dossier de projet.
- Évitez de faire travailler deux comptes sur la même conversation en même temps. ccam vous avertit si vous essayez.
- Sans historique partagé, Claude Code copie la conversation dans l'autre compte, et les deux copies évoluent ensuite chacune de leur côté ; les points de contrôle dont `/rewind` se sert pour restaurer le code restent dans le premier compte.
- Le premier message sur le nouveau compte peut consommer une plus grande part de sa limite que d'habitude, car ce compte n'a pas encore la conversation en cache. `ccam next --continue --brief` le fait plutôt démarrer sur un court résumé.
- Le droit de passer ainsi d'un compte à l'autre dépend des conditions qui s'appliquent à chaque compte.

Pour toutes les options, voir [Utilisation de tous les comptes](/features/usage) et [Continuer quand la limite est atteinte](/features/next).
