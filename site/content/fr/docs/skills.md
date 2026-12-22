---
title: "Skills et plugins"
metaTitle: "Skills et plugins ccam pour Claude Code"
description: "Installez les plugins Claude Code de ccam et découvrez ce que fait chaque skill et chaque commande, quand l'utiliser et quoi dire à Claude pour le lancer."
updated: 2026-12-22
order: 7
translation: machine
sourceHash: "834faec1b4ae"
---

`ccam` est une commande que vous tapez dans un terminal. Ses plugins l'apportent dans Claude Code : vous pouvez demander en mots simples « quel compte a de la marge ? », « utilisez mes autres comptes pour cette tâche », « pourquoi ce skill est-il absent ici ? ». Claude lance alors la bonne commande `ccam` à votre place.

Il y a trois plugins. La plupart des gens n'ont besoin que du premier.

| Plugin | À quoi il sert | Ce qu'il ajoute |
| --- | --- | --- |
| `ccam` | Travailler avec vos comptes depuis Claude Code | le skill `ccam`, `/ccam:usage`, `/ccam:switch`, `/ccam:ext`, `/ccam:agent-driven-development` et une notification à une limite d'utilisation |
| `ccam-agents` | Suivre les agents qui travaillent pour votre session | un volet à côté de la conversation, `/ccam-agents` |
| `ccam-herdr` | Utiliser ccam dans herdr ou l'application Herdr | les noms de compte dans la barre latérale de herdr et sur les terminaux de l'application Herdr, des conversations qui reviennent après un redémarrage |

Un skill est un ensemble d'instructions que Claude lit quand votre demande y correspond : inutile de retenir son nom. Ce qui commence par `/`, vous le tapez vous-même. Claude peut aussi lancer de lui-même `/ccam:usage`, `/ccam:ext` et `/ccam:agent-driven-development` quand votre demande s'y prête. `/ccam:switch` ne s'exécute que si vous le tapez.

## Lequel me faut-il ?

| Vous voulez | Utilisez |
| --- | --- |
| voir quel compte a de la marge | [`/ccam:usage`](#ccam-usage-see-every-account-s-usage), ou demandez à Claude |
| poursuivre cette conversation sur un autre compte | [`/ccam:switch`](#ccam-switch-continue-on-another-account) |
| faire traiter des parties d'une grosse tâche par vos autres comptes | [le skill `ccam`](#the-ccam-skill-ask-in-plain-words) : « utilisez mes autres comptes pour cette tâche » |
| exécuter un plan écrit, avec une revue après chaque tâche | [`/ccam:agent-driven-development`](#ccam-agent-driven-development-carry-out-a-plan) |
| comprendre pourquoi un skill ou un serveur MCP manque dans un compte | [`/ccam:ext`](#ccam-ext-find-out-what-is-missing) |
| voir quels agents tournent, et sous quel compte | [`ccam-agents`](#the-ccam-agents-plugin-watch-the-agents) |
| distinguer vos comptes dans herdr ou l'application Herdr | [`ccam-herdr`](#the-ccam-herdr-plugin-names-and-restores) |

## Installer les plugins

Il vous faut d'abord ccam lui-même ([Installer ccam](/docs/install)), et `ccam` doit se trouver dans le `PATH` que voit Claude Code. Les commandes ci-dessous demandent Claude Code 2.1.292 ou plus récent ; `claude update` installe la dernière version.

### 1. Installer

Lancez Claude Code avec ccam, par exemple `ccam work`, et tapez ceci à son invite :

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

N'ajoutez les deux autres que si vous les voulez :

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

```text
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Vous pouvez aussi installer depuis un shell. ccam transmet à Claude Code tout ce qui suit le nom du compte :

```sh
ccam work plugin install ccam --marketplace jhyunwoo/ccam
```

Une session déjà ouverte peut ne charger le plugin qu'au prochain démarrage.

### 2. Vérifier quels comptes l'ont

Les comptes qui partagent les extensions et `settings.json` au sein d'un groupe, comme le fait le groupe `default`, chargent tous un plugin installé une seule fois. `ccam ext` indique qui l'a :

```console
$ ccam ext
Plugins
             personal  work     side
  ccam@ccam  default   default  -
```

`default` signifie que le compte reçoit le plugin de ce groupe, et `account` qu'il l'a dans son propre dossier. `-` signifie qu'il n'a pas le plugin : démarrez ce compte (`ccam side`) et installez-le là aussi. `(off)` signifie qu'il est installé mais désactivé ; activez-le avec `/plugin` dans une session de ce compte.

### 3. Mettre à jour ou supprimer

Pour obtenir une nouvelle version, tapez `/plugin`, ouvrez le plugin dans l'onglet **Installed** et choisissez **Update now**, ou lancez ceci dans un shell :

```sh
ccam work plugin update ccam@ccam
```

Les plugins viennent du même dépôt que ccam, et un nouveau skill peut utiliser une nouvelle option de ccam : lancez donc aussi `ccam update`.

Pour supprimer un plugin, tapez ceci dans une session. Pour le désactiver un moment, utilisez l'onglet **Installed**.

```text
/plugin uninstall ccam@ccam
```

Redémarrez la session après une mise à jour. Les comptes qui partagent le plugin au sein d'un groupe partagent aussi ces changements : ce que vous mettez à jour, désactivez ou supprimez dans l'un d'eux change pour tous.

## Le skill ccam : demander en mots simples

C'est le skill que vous utiliserez le plus, et vous ne l'appelez pas. Claude le lit quand vous parlez de vos comptes, d'une limite d'utilisation ou de travail en parallèle. Il apprend à Claude quelle commande `ccam` répond à votre question, et lesquelles il doit vous laisser lancer.

**Quand l'utiliser**

- vous allez commencer quelque chose de gros et voulez savoir quel compte a de la marge pour cela ;
- une tâche est si grosse qu'elle épuiserait la limite sur 5 heures de ce compte ;
- vous avez plusieurs travaux indépendants, par exemple des tests à corriger dans trois packages ;
- vous voulez un deuxième avis sur une modification, donné par un agent qui n'a pas vu votre conversation ;
- un skill ou un serveur MCP fonctionne dans un compte mais pas dans un autre.

**Quoi dire**

```text
Which of my accounts has the most room right now?
```

```text
Use my other accounts for this: review internal/api, internal/db and internal/web
separately, then give me one list of problems.
```

```text
Have an agent on another account review my uncommitted changes. It should only read.
```

Pour la deuxième et la troisième demande, Claude lance des agents avec [`ccam agent`](/features/agent). Chacun tourne sous un autre de vos comptes, dans le même dossier et avec le même mode de permission que votre session, et son utilisation est décomptée de ce compte. Claude attend leurs réponses et les réunit.

**Avant de répartir le travail**

- **Laisser les agents modifier des fichiers.** Un agent ne peut pas vous demander une permission. Dans le mode de permission par défaut, il peut lire, mais pas modifier de fichiers ni lancer de tests. S'il doit le faire, passez d'abord votre session en `acceptEdits` ou `auto` avec Maj+Tab. En `acceptEdits`, un agent n'exécute que les commandes que vos règles `permissions.allow` autorisent.
- **Savoir quels comptes peuvent aider.** ccam n'utilise que des comptes de même nature : depuis un siège Team ou Enterprise, les autres sièges de la même organisation ; depuis une offre personnelle, vos autres offres personnelles. Les comptes à clé d'API ne sont pas utilisés.
- **Vérifier les conditions d'utilisation.** Faire tourner du travail sur un autre siège peut enfreindre les conditions d'Anthropic. Lisez d'abord la [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts).

Pour que Claude le fasse sans qu'on le lui demande chaque fois, écrivez-le dans votre `CLAUDE.md` :

```markdown
For big tasks, hand independent parts to my other accounts with `ccam agent`.
```

**À savoir**

- Un agent ne voit pas votre conversation. Claude lui écrit une tâche qui se suffit à elle-même : plus vous dites clairement ce que vous voulez, meilleur est le résultat.
- Des agents qui modifient le même fichier en même temps s'écrasent mutuellement. Demandez des parties qui ne se chevauchent pas.
- Dans herdr et l'application Herdr, chaque agent s'ouvre dans un volet ou un terminal à part. Vous pouvez y répondre à ses questions de permission, et il peut aussi tourner sous le compte que vous utilisez.
- Confier du travail coûte lui-même du temps et de l'utilisation. Pour une petite tâche, laissez Claude la faire directement.
- Le skill fait proposer à Claude les commandes qui connectent ou déplacent des fichiers, comme `ccam add`, `ccam login` ou `ccam migrate`, au lieu de les exécuter. Il lui dit aussi de ne jamais activer pour vous le [changement automatique de compte](/features/auto-switch).

## /ccam:usage : voir l'utilisation de tous les comptes

Claude consulte l'utilisation sur 5 heures et hebdomadaire de tous vos comptes et vous dit en une ou deux phrases lequel a le plus de marge, lesquels approchent d'une limite et quand cette limite se réinitialise.

**Quand l'utiliser** : vous voulez vérifier rapidement sans quitter la conversation, avant une longue tâche, avant de confier du travail à d'autres comptes, ou quand les réponses commencent à mentionner une limite.

```text
/ccam:usage
```

**À savoir**

- Pour le tableau complet, tapez `! ccam usage` à l'invite de Claude Code ou lancez `ccam usage` dans un shell. Cela marche aussi à la limite, quand Claude ne peut plus écrire de résumé.
- Pour garder les chiffres sous les yeux en permanence, mettez-les dans la [ligne d'état](/features/usage#usage-in-the-status-line).

## /ccam:switch : continuer sur un autre compte

Passe cette conversation à un autre compte. Vous reprenez là où vous vous étiez arrêté, avec toute la conversation.

**Quand l'utiliser**

- ce compte a atteint sa limite, ou va l'atteindre, et vous ne voulez pas attendre la réinitialisation ;
- vous avez commencé une conversation avec le mauvais compte et voulez la poursuivre avec le bon. L'original reste dans le premier compte, sauf si les deux comptes partagent leur historique.

```text
/ccam:switch
/ccam:switch side
```

Tapez ensuite `/exit` et lancez ceci dans le même dossier :

```sh
ccam next --continue
```

Si vous n'avez nommé aucun compte, ccam prend le suivant dans l'ordre, même s'il est presque plein. Pour aller vers celui qui a le plus de marge, lancez plutôt ceci :

```sh
ccam next --auto --continue
```

**À savoir**

- Cela marche aussi à la limite, car la commande termine le tour avant que quoi que ce soit parte vers Claude.
- Vous seul pouvez la lancer. Claude ne peut pas changer de compte de lui-même avec cette commande.
- ccam demande d'abord confirmation quand le compte que vous nommez est hors de l'organisation de cette conversation, par exemple une offre personnelle quand vous travaillez sur un siège Team.
- Avec `relay = true` dans `config.toml`, ccam fait à votre place le `/exit` et la seconde commande sous Linux et macOS ([Relais](/features/next#relay)).
- Pour une très longue conversation, `ccam next --continue --brief` en démarre une nouvelle à partir d'un résumé, ce qui coûte bien moins à l'autre compte.

Le plugin vous prévient aussi quand une session s'arrête à une limite, par une notification de bureau dans les terminaux qui en prennent en charge. Voir [Continuer à la limite](/features/next#inside-claude-code).

## /ccam:ext : trouver ce qui manque

Claude vérifie quels skills, commandes, plugins, serveurs MCP et hooks chaque compte charge, et d'où chacun vient. Il vous dit ensuite ce qui est cassé et quelle commande le répare.

**Quand l'utiliser**

- un skill, une commande ou un serveur MCP fonctionne dans un compte mais pas dans un autre ;
- vous venez d'installer quelque chose et voulez savoir quels comptes l'ont reçu ;
- un serveur MCP vous demande de vous reconnecter dans un compte.

```text
/ccam:ext
```

**À savoir**

- Il ne fait que regarder. Pour la liste complète, lancez `ccam ext` dans un shell. Pour réparer des liens cassés, lancez `ccam doctor --fix` ; pour partager un serveur qu'un compte a ajouté de son côté, lancez `ccam mcp import <account> <server>`.
- [Extensions par compte](/features/ext) explique chaque colonne et chaque problème qu'il peut signaler.

## /ccam:agent-driven-development : exécuter un plan

Exécute un plan d'implémentation écrit, tâche après tâche, avec vos autres comptes. Pour chaque tâche, un agent écrit le code, le teste et le valide par un commit, et un autre agent le relit. Les problèmes importants sont corrigés et relus avant que la tâche suivante commence, en cinq tours au plus. Les petits, et ceux qui restent ouverts après cela, sont notés pour la fin, quand un agent de plus relit toute la branche.

**Quand l'utiliser**

- vous avez un plan de plusieurs tâches qui ne dépendent pas étroitement les unes des autres ;
- le travail est trop long pour la limite d'un seul compte ;
- vous voulez que chaque étape soit relue par un agent qui ne l'a pas écrite.

**Choisissez autre chose quand** il n'y a pas encore de plan (demandez d'abord à Claude d'en écrire un), que la modification est petite, ou que les tâches sont si imbriquées qu'il faut les faire d'un seul tenant. Une revue après chaque tâche coûte plus d'utilisation que de tout faire dans une seule conversation.

**Mode d'emploi**

1. Ayez un plan dans un fichier, dans un dépôt git qui compte au moins un commit. Chaque tâche a besoin d'un titre comme `## Task 1: Add the parser`, avec le mot anglais `Task`. Vous pouvez le demander à Claude : `Write an implementation plan to docs/plan.md, with a heading "## Task N: …" for each task.`
2. Lisez le plan et corrigez-le. Ensuite, Claude le déroule sans demander à chaque étape.
3. Réglez le mode de permission sur `acceptEdits`, `auto` ou `bypassPermissions` avec Maj+Tab. Les agents reçoivent le même mode que votre session, et dans le mode par défaut ils ne peuvent pas modifier de fichiers. En `acceptEdits`, les comptes ont aussi besoin de règles `permissions.allow` pour vos commandes de test et de commit.
4. Lancez-le :

```text
/ccam:agent-driven-development docs/plan.md
```

**À savoir**

- Il travaille dans un git worktree séparé ou sur une branche, pas sur `main`, sauf si vous l'acceptez.
- Il s'arrête et demande avant tout ce qui ne peut pas être annulé, qui touche à la sécurité ou qui dépasse sa branche, comme une fusion ou un push vers une branche partagée, et quand le plan est trop flou pour être suivi. Tout le reste, il le décide lui-même. À la fin, il liste ces décisions et demande quoi faire de la branche.
- La progression est conservée dans `.ccam/add/` de votre dépôt, que git ignore. Pour reprendre après une pause, tapez la même commande dans le même dossier.
- Les mêmes comptes peuvent aider que pour [le skill `ccam`](#the-ccam-skill-ask-in-plain-words), et les mêmes conditions s'appliquent.
- Quand aucun autre compte n'a de marge, le sous-agent propre à la session fait cette étape-là à la place.
- Il est adapté d'un skill du plugin superpowers (le développement piloté par sous-agents). Vous n'avez pas besoin de ce plugin.

## Le plugin ccam-agents : suivre les agents

Ouvre à côté de la conversation un volet qui montre, sous forme d'arbre, les agents qui travaillent pour cette session : les agents de vos autres comptes, avec le compte sous lequel chacun tourne, et les sous-agents de Claude Code lui-même. Chacun a son état, sa durée d'exécution et sa tâche. La ligne d'état indique combien tournent.

**Quand l'utiliser** : vous confiez du travail à plusieurs agents à la fois, ou vous exécutez un plan, et vous voulez voir ce qui se passe sans demander à Claude.

```text
/ccam-agents
```

**À savoir**

- Le volet s'ouvre de lui-même au premier agent quand le terminal fait au moins 144 colonnes de large. La commande l'ouvre à n'importe quelle largeur.
- Il faut une version de Claude Code qui prend en charge les mods. Sans elle, `ccam agent --list` affiche les agents qui ont tourné sur vos autres comptes.
- [Volet des agents](/docs/install#agents-pane) explique les symboles.

## Le plugin ccam-herdr : noms et restauration

Pour ceux qui font tourner plusieurs sessions côte à côte dans herdr ou l'application Herdr. La barre latérale de herdr montre sous quel compte chaque session tourne. L'application Herdr garde le compte comme étiquette du terminal, que `hc get $HC_TERMINAL_ID` affiche ; sa barre latérale ne le montre pas. Après un redémarrage, une session qui a terminé au moins un tour revient sous le même compte, dans la même conversation (pas dans l'application Herdr sous Windows).

**Quand l'utiliser** : vous gardez plusieurs comptes ouverts en même temps dans herdr ou l'application Herdr. En dehors de ces deux programmes, il ne fait rien.

Il n'y a aucune commande à taper : il agit dès la prochaine session que vous démarrez avec `ccam <name>`. [Utiliser herdr et l'application Herdr avec ccam](/guides/herdr) indique les versions requises et un moyen de vérifier que tout marche.

## Scénarios types

**Avant une grosse tâche.** Tapez `/ccam:usage`. Si ce compte est presque plein, commencez le travail sur un autre (`ccam side`), ou demandez à Claude de répartir le travail entre vos autres comptes.

**Une limite en plein travail.** Tapez `/ccam:switch`, puis `/exit`, puis lancez `ccam next --auto --continue`. Pour que ccam fasse tout cela à votre place, lisez d'abord [le changement automatique de compte](/features/auto-switch), y compris ce que disent les conditions d'Anthropic.

**Une fonctionnalité qui prend toute la journée.** Demandez un plan à Claude, lisez-le, puis lancez `/ccam:agent-driven-development`. Avec `ccam-agents` installé, vous pouvez suivre la progression dans le volet.

**Un nouveau serveur MCP que seul un compte possède.** Tapez `/ccam:ext`, puis lancez la commande que Claude vous propose.

## Si un skill ne réagit pas

1. Tapez `/` et cherchez `ccam:` dans la liste. S'il n'y a rien, le plugin n'est pas chargé : lancez `ccam ext` dans un shell et regardez la partie `Plugins`.
2. Redémarrez la session. Un plugin installé ou mis à jour pendant qu'elle était ouverte peut ne pas être encore chargé.
3. Tapez `! ccam version` à l'invite de Claude Code. Si la commande est introuvable, ajoutez le dossier de ccam à votre `PATH` ([Installer ccam](/docs/install)) et relancez Claude Code.
4. Si Claude fait le travail lui-même alors que vous vouliez que vos autres comptes le fassent, dites-le en nommant la commande : « utilisez `ccam agent` ». Vous pouvez aussi taper `/ccam:ccam` pour que Claude lise le skill.
5. Lancez `ccam doctor`. Il repère les liens cassés, les connexions et les chemins de plugin.
