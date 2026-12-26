---
title: "Première configuration"
metaTitle: "Démarrage : ajouter et changer de compte Claude Code"
description: "Configurez ccam : ajoutez vos comptes Claude Code et donnez-leur un raccourci comme ccwork, reprenez vos paramètres, activez le plugin et suivez l'utilisation."
updated: 2026-12-26
order: 2
translation: machine
sourceHash: "a786d54356d8"
---

Cette page vous guide de l'installation jusqu'au moment où vous passez d'un compte à l'autre d'un seul mot. Commencez par [installer ccam](/docs/install) ; il nécessite Claude Code. Si vous utilisez déjà Claude Code, lisez [Vous utilisez déjà ~/.claude ?](#already-using-claude), à la fin de cette page, avant de commencer.

## 1. Ajouter votre premier compte

```sh
ccam add
```

L'assistant vous demande un nom, par exemple `personal` ou `work`, les éléments que le compte doit partager avec vos autres comptes, et s'il faut créer une commande raccourci (voir l'étape 3). Il exécute ensuite `claude auth login`, qui ouvre le navigateur pour que vous vous connectiez. Sur une machine distante, le navigateur peut arriver sur une page `http://localhost:…/callback` qui ne se charge pas : collez cette adresse dans le terminal, et ccam termine la connexion. Une fois la connexion établie, vous voyez :

```console
✓ personal (me@example.com) added
  no shortcut (add one with `ccam shortcut personal ccpersonal`)
```

## 2. Reprendre vos paramètres existants

Si vous avez déjà utilisé Claude Code, vos paramètres, `CLAUDE.md` et vos extensions se trouvent dans `~/.claude`, et vos serveurs MCP dans `~/.claude.json`. Après le premier compte, l'assistant propose de les copier dans le groupe partagé `default` pour que tous les comptes en profitent. Si vous avez refusé, ou ajouté le compte sans l'assistant, lancez la commande vous-même :

```sh
ccam migrate
```

Dans les deux cas, ccam vous montre d'abord ce qu'il va copier et demande votre accord. Il se contente de lire `~/.claude`, ne copie jamais de connexion et laisse de côté l'historique des conversations, sauf si vous ajoutez `--history`. Pour plus de détails, voir [Copier une configuration existante](/features/share#copy-an-existing-setup).

## 3. Ajouter le deuxième compte

```sh
ccam add work
```

Comme vous avez donné le nom sur la ligne de commande, l'assistant saute cette question et affiche les groupes à rejoindre, avec `default` déjà coché. Cette fois, donnez au compte sa propre commande raccourci, comme `ccwork`, pour pouvoir le lancer d'un seul mot. Après les groupes, l'assistant demande :

```console
 Create a shortcut command for work? [y/N]
 A command such as ccwork that opens Claude Code as this account.
```

Appuyez sur `y`, puis tapez un nom, ou appuyez sur Entrée pour garder celui qui est proposé :

```console
 Shortcut name [ccwork]: █
 a-z, 0-9, '.', '-' and '_'; Enter alone uses ccwork
```

Connectez-vous ensuite avec l'autre compte dans le navigateur. ccam confirme le compte et son raccourci :

```console
✓ work (work@example.com) added
  shortcut: ccwork
```

## 4. Changer de compte

`ccam work` lance Claude Code avec le compte work. Si vous avez sauté la question du raccourci, vous pouvez en ajouter un à tout moment :

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Désormais, chacune de ces commandes lance Claude Code avec le compte work (`2` est son numéro dans `ccam list`) :

```sh
ccwork
ccam work
ccam 2
```

`ccam` seul ouvre le [tableau de bord](/features/dashboard) : placez-vous sur un compte avec les flèches ou en tapant son numéro, puis appuyez sur Entrée. [Changer de compte](/features/launch) présente toutes les façons de lancer un compte.

Tout ce qui suit le raccourci ou le nom du compte est transmis tel quel à Claude Code, si bien que vous continuez à utiliser les options que vous connaissez :

```sh
ccwork --resume
ccam work -p "fix the failing test" --output-format json
cat error.log | ccwork -p "what caused this?"
```

## 5. Activer le plugin et la ligne d'état

Deux étapes supplémentaires facilitent la gestion des limites d'utilisation. Installez d'abord le plugin ccam dans Claude Code :

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Le plugin vous prévient quand une session s'arrête à une limite d'utilisation et note cette limite, pour que ccam ne choisisse pas de nouveau ce compte trop tôt. Il ajoute aussi `/ccam:switch`, et Claude peut alors confier des parties d'une tâche à vos autres comptes avec `ccam agent`. Une seule installation suffit : le groupe `default` partage les extensions et `settings.json`, donc tous ses comptes reçoivent le plugin. `ccam ext` indique quels comptes le chargent. [Skills et plugins](/docs/skills) explique à quoi sert chaque skill et chaque commande.

Affichez ensuite le nom du compte et son utilisation dans la ligne d'état de Claude Code :

```sh
ccam statusline install
```

La ligne d'état affiche alors, par exemple, `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h` (une barre et le temps restant avant la réinitialisation pour chaque limite) : une limite ne vous prend plus par surprise.

## 6. Choisir ce qui est partagé

Par défaut, les serveurs MCP, `settings.json`, le `CLAUDE.md` global et les extensions (agents, commandes, skills et plugins) sont partagés entre les comptes par le groupe `default`. Ce n'est pas le cas de l'historique des conversations. Ajoutez-le au groupe si vous voulez poursuivre une conversation d'un compte à l'autre :

```sh
ccam group set default --add history
```

Avant de modifier quoi que ce soit, ccam montre ce qu'il va déplacer pour chaque compte. Pour plus de détails, voir [Partage entre comptes](/features/share).

## 7. Suivre l'utilisation et continuer quand la limite est atteinte

```sh
ccam usage
ccam next --continue
```

`ccam usage` affiche l'utilisation sur 5 heures et sur la semaine de tous les comptes ([Utilisation de tous les comptes](/features/usage)). Quand un compte atteint sa limite, `ccam next --continue` ouvre la même conversation avec le compte suivant, et `/ccam:switch` fait de même depuis Claude Code ([Continuer quand la limite est atteinte](/features/next)). Sous Linux et macOS, le [changement automatique de compte](/features/auto-switch) peut s'en charger pour vous. Pour une longue tâche, Claude peut aussi en confier des parties à vos autres comptes avec [`ccam agent`](/features/agent).

## Vous utilisez déjà ~/.claude ?

Enregistrez-le au lieu de vous reconnecter :

```sh
ccam import
```

Le dossier reste où il est, et `claude` lancé directement fonctionne comme avant.
