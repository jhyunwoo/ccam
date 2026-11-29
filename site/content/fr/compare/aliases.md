---
title: "ccam face aux alias shell"
description: "Des alias shell avec CLAUDE_CONFIG_DIR ou ccam pour utiliser plusieurs comptes Claude Code : la comparaison, fonctionnalité par fonctionnalité."
updated: 2026-10-26
order: 1
translation: machine
sourceHash: "c30d84bceba0"
---

Un alias shell par compte reste le moyen le plus simple d'utiliser plusieurs comptes Claude Code. ccam fait la même chose en coulisses, et y ajoute le partage, le changement de compte et le suivi de l'utilisation.

## Avec des alias

Ajoutez une ligne par compte supplémentaire dans `~/.bashrc` ou `~/.zshrc`, ouvrez un nouveau terminal et lancez l'alias une première fois pour vous connecter :

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

`claude` reste votre premier compte, et `claude-work` lance le second. C'est la méthode que [décrit la documentation de Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts).

## Avec ccam

Installez ccam et ajoutez le compte, ici avec sa propre commande raccourci :

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add work --shortcut ccwork
```

`ccam work` et `ccwork` lancent le compte, et tous deux fonctionnent aussi dans les scripts.

## Côte à côte

| | Alias shell | ccam |
| --- | --- | --- |
| Connexions séparées | Oui | Oui |
| Mise en place d'un compte | Modifier `~/.bashrc`, se connecter | `ccam add` |
| Fonctionne dans les scripts et les autres programmes | Non, les alias n'existent que dans le shell | Oui, `ccam work` et les raccourcis comme `ccwork` sont de vraies commandes |
| Paramètres, `CLAUDE.md` et extensions partagés | Copie ou lien à la main | Oui, au choix pour chaque élément, avec sauvegardes |
| Serveurs MCP partagés | À la main, compte par compte | `ccam mcp add`, une seule fois |
| Poursuivre une conversation sur un autre compte | Non | `ccam next --continue` |
| Utilisation de tous les comptes | Non | `ccam usage` |
| Choisir le compte qui a le plus de marge | Non | `ccam next --auto` |
| Relancer une tâche `-p` avec un autre compte quand la limite est atteinte | Non | `ccam --fallback` |
| Un compte attitré pour chaque dossier de projet | Non | `ccam folder` |
| Nom du compte dans la ligne d'état | Non | `ccam statusline install` |
| Réparer les liens cassés | À la main | `ccam doctor --fix` |
| Logiciel supplémentaire | Aucun | Un seul binaire statique |

Choisissez les alias si vous avez deux comptes et ne voulez rien partager entre eux. Choisissez ccam si vous voulez retrouver la même configuration dans tous vos comptes. Rien ne vous empêche de commencer avec des alias et de passer à ccam plus tard : `ccam import` enregistre vos dossiers `~/.claude-*` là où ils se trouvent.

Le guide [Utiliser plusieurs comptes sur un même ordinateur](/guides/multiple-claude-code-accounts) détaille les deux approches pas à pas, et [ccam et les autres sélecteurs de compte](/compare/account-switchers) compare ccam aux outils qui remplacent la connexion d'un dossier unique.
