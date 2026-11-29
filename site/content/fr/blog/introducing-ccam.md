---
title: "Présentation de ccam"
description: "Pourquoi ccam existe, ce qu'il apporte quand on utilise plusieurs comptes Claude Code, et comment il sait se faire oublier."
updated: 2026-11-29
order: 1
translation: machine
sourceHash: "1c216080e7ca"
---

ccam est un petit outil en ligne de commande destiné aux personnes qui utilisent plus d'un compte Claude Code sur le même ordinateur : un compte personnel et un compte professionnel, ou plusieurs comptes pour un long projet.

## Le problème

Claude Code gère plusieurs comptes grâce à [`CLAUDE_CONFIG_DIR`](/guides/claude-config-dir) : un dossier par compte. Dans la pratique, chaque dossier vit en vase clos. Paramètres, `CLAUDE.md`, serveurs MCP, agents et skills sont à configurer de nouveau dans chaque dossier, puis à garder synchronisés à la main. Les conversations restent là où elles ont commencé. Et quand un compte atteint sa limite d'utilisation, vous ne l'apprenez qu'en essayant de vous en servir.

## Ce que fait ccam

- `ccam add` crée le dossier, lance la connexion et, si vous le souhaitez, donne au compte un raccourci dont vous choisissez le nom, comme `ccwork`.
- `ccam work` et `ccwork` lancent Claude Code avec ce compte et lui transmettent tous les arguments tels quels.
- ccam partage les serveurs MCP, les paramètres, `CLAUDE.md` et les extensions au moyen de liens, élément par élément et compte par compte. Les connexions, elles, ne sont jamais partagées.
- `ccam usage` affiche l'utilisation sur 5 heures et sur la semaine de chaque compte, et `ccam next --continue` reprend la conversation sur le compte suivant.

## Se faire oublier

Un outil que vous lancez avant chaque session ne doit pas se faire sentir. ccam lit un seul fichier de configuration, vérifie chaque lien partagé en un ou deux appels système, puis se remplace par `claude`. Il ajoute environ 4 millisecondes et, par défaut, ne tourne plus pendant que vous travaillez.

ccam prend aussi soin de vos fichiers. Avant toute modification du partage, il affiche un plan et met les originaux de côté dans un dossier de sauvegarde. `ccam doctor` vérifie les liens, les permissions et les connexions, et répare ce qui peut l'être sans risque.

## Essayer ccam

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add
```

La [première configuration](/docs/quick-start) vous guide dans l'ajout de deux comptes, et le guide pour [utiliser plusieurs comptes Claude Code](/guides/multiple-claude-code-accounts) présente la démarche, avec et sans ccam.

ccam est un projet open source non officiel : il n'est ni affilié à Anthropic ni approuvé par l'entreprise. Le droit d'utiliser plus d'un compte dépend des conditions qui s'appliquent à chacun. Vos retours et vos traductions sont les bienvenus sur [GitHub](https://github.com/jhyunwoo/ccam).
