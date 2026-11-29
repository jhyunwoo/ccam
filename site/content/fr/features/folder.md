---
title: "Comptes par dossier"
description: "ccam folder donne un compte à un dossier et à ses sous-dossiers quand vous lancez Claude Code sans nom de compte, comme work pour le code de votre entreprise."
updated: 2026-11-29
order: 9
translation: machine
sourceHash: "c3c62f05b28d"
---

`ccam folder` définit le compte d'un dossier, par exemple `work` pour le code de votre entreprise : après `ccam folder work ~/code/company`, tout lancement sans nom de compte dans `~/code/company` ou ses sous-dossiers démarre Claude Code avec `work`. Ailleurs, le compte par défaut démarre comme avant. Si vous nommez un compte, avec `ccam personal` ou un raccourci comme `ccpersonal`, c'est toujours ce compte qui démarre.

## Utilisation

### Définir le compte d'un dossier

```sh
ccam folder work ~/code/company
ccam folder personal
```

`ccam folder work ~/code/company` fait de `work` le compte de `~/code/company` et de tous ses sous-dossiers. Indiquez le compte par son nom ou son numéro, et le dossier sous forme de chemin relatif ou absolu ; sans dossier, comme à la deuxième ligne, ccam prend le dossier courant. ccam enregistre le dossier avec ses liens symboliques résolus, et si vous définissez de nouveau un dossier, son compte est remplacé. Avec `--dry-run`, ccam affiche la modification sans l'enregistrer.

```console
$ ccam folder work ~/code/company
✓ /home/me/code/company → work
  ccam without an account name starts work here and in every folder below.
```

### Voir les dossiers

```sh
ccam folder
```

Sans argument, `ccam folder` liste les dossiers qui ont un compte, puis indique le compte qu'utiliserait un lancement dans le dossier courant, et pourquoi :

```console
$ cd ~/code/company/api && ccam folder
/home/me/code/company → work

Here (/home/me/code/company/api): work, set for /home/me/code/company
```

### Retirer le compte d'un dossier

```sh
ccam folder --remove ~/code/company
```

`--remove` supprime l'entrée de ce dossier précis, ou celle du dossier courant si vous n'en indiquez aucun. Dans un sous-dossier qui ne fait qu'hériter du compte d'un dossier parent, ccam nomme le dossier parent et ne supprime rien.

### Lancer Claude Code dans le dossier

```sh
cd ~/code/company/api && ccam -p "summarise the open issues"
```

Dans `~/code/company`, cette commande s'exécute avec `work`. Les lancements suivants utilisent le compte du dossier :

- `ccam -p "…"` et tout autre lancement dont le premier argument est une option de Claude Code
- `ccam run` sans nom, et `ccam --dry-run`
- `ccam --fallback -p "…"`, pour sa première tentative
- le tableau de bord (`ccam` seul), qui s'ouvre avec son curseur sur le compte du dossier, même si vous avez atteint le dossier par un lien symbolique

## Fonctionnement

Chaque dossier correspond à une entrée `[[folder]]` dans `~/.config/ccam/config.toml`, le fichier que chaque lancement lit de toute façon :

```toml
[[folder]]
path = '/home/me/code/company'
account = 'work'
```

1. `ccam folder` convertit le dossier en chemin absolu, liens symboliques résolus, et l'enregistre. Définir de nouveau un dossier remplace son compte.
2. Un lancement sans nom examine les entrées de dossier. S'il n'y en a aucune, il prend aussitôt le compte par défaut.
3. Sinon, il compare le répertoire de travail à chaque `path`, sous forme de chaînes : le dossier lui-même ou l'un de ses sous-dossiers, jamais un dossier dont le nom commence seulement par les mêmes lettres (`/code/company` ne couvre pas `/code/companyx`). L'entrée la plus profonde l'emporte : `~/code` peut ainsi être `personal` alors que `~/code/company` est `work`.
4. Ce n'est que si le répertoire de travail, tel quel, ne correspond à aucune entrée que ccam résout ses liens symboliques et compare de nouveau.
5. Sous Windows et macOS, la comparaison ne tient pas compte des majuscules et des minuscules, comme c'est en général le cas de leurs systèmes de fichiers.

ccam ne lit aucun autre fichier que `config.toml` : un lancement dans un dossier n'ajoute donc aucun temps mesurable (4,0 ms avec ou sans entrées, `hyperfine`, 300 exécutions).

## Sécurité et cas particuliers

- `ccam rename` reporte les entrées de dossier sur le nouveau nom, et `ccam remove` supprime les entrées du compte supprimé.
- Une entrée dont le compte n'existe plus arrête un lancement sans nom dans ce dossier : `<folder> is set to account "<name>", which does not exist. Change it with ccam folder`. `ccam doctor` signale ces entrées, ainsi que celles dont le dossier a disparu.
- `ccam next` choisit à tour de rôle ou selon l'utilisation, et ne tient pas compte des dossiers.

## Voir aussi

- [Changer de compte](/features/launch)
- [Commandes raccourcis](/features/shortcuts)
- [Ajouter des comptes](/features/accounts)
- [Référence des commandes](/docs/commands)
