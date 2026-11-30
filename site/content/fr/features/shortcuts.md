---
title: "Commandes raccourcis"
description: "Donnez à un compte sa propre commande, comme ccwork, avec ccam shortcut, et recréez les liens de ~/.local/bin avec ccam shims install."
updated: 2026-11-29
order: 8
translation: machine
sourceHash: "c0028a6ba8c7"
---

Un raccourci est une commande dont vous choisissez le nom et qui lance Claude Code avec un compte précis : `ccwork --resume` fait la même chose que `ccam work --resume`. C'est un lien vers ccam placé dans `~/.local/bin` ; il fonctionne donc dans bash, zsh, les scripts et tout ce qui lance des programmes trouvés dans le `PATH`. Les raccourcis sont facultatifs : créez-en pour les comptes que vous lancez souvent.

## Utilisation

### Créer un raccourci

```sh
ccam shortcut work ccwork
ccam shortcut 2 ccside
ccam add side --shortcut ccside
```

`ccam shortcut work ccwork` crée la commande `ccwork`, qui lance Claude Code avec `work` ; `ccam shortcut 2 ccside` fait de même pour le compte numéro 2. Quand vous ajoutez un compte, `--shortcut` crée son raccourci dans la foulée :

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Un compte a au plus un raccourci, enregistré sous `shortcut` dans `~/.config/ccam/config.toml`. L'assistant de `ccam add` demande `Create a shortcut command for <name>? [y/N]`, puis `Shortcut name [cc<name>]:`. Hors de l'assistant, `ccam add` n'en crée un qu'avec `--shortcut`. `ccam list` affiche le raccourci de chaque compte, ou `-`.

Règles de nommage, vérifiées dans cet ordre :

- de 1 à 64 caractères parmi `a-z`, `0-9`, `.`, `-` et `_`, en commençant par une lettre ou un chiffre ;
- ni `ccam`, ni `claude`, ni une commande ccam comme `run` ou `usage` ;
- pas le raccourci d'un autre compte ;
- pas un fichier existant de `~/.local/bin`, sauf s'il s'agit d'un lien créé par ccam (comme le raccourci actuel de ce compte) ;
- pas le nom d'un autre exécutable de votre `PATH`.

ccam applique les mêmes règles à `config.toml` quand il le charge. Si vous modifiez un raccourci à la main et qu'il ne respecte plus le motif, vaut `claude` ou `ccam`, ou sert à deux comptes, chaque commande échoue avec un message qui nomme le compte, jusqu'à ce que vous corrigiez le raccourci.

Avec `--dry-run`, `ccam shortcut` vérifie le nom et affiche `Would set the shortcut of work to ccwork.` sans rien enregistrer ni créer de lien.

### Afficher, renommer et supprimer un raccourci

```sh
ccam shortcut work
ccam shortcut work ccw
ccam shortcut work --remove
```

`ccam shortcut work` sans commande affiche le raccourci du compte. Indiquer une nouvelle commande renomme le raccourci : ccam supprime l'ancien lien et crée le nouveau. `--remove` supprime le raccourci et son lien. Avec `--dry-run`, la suppression affiche `Would remove ccwork, the shortcut of work.` et ne change rien.

```console
$ ccam shortcut work ccw
✓ shortcut for work: ccw (was ccwork)
$ ccam shortcut work --remove
✓ ccw removed; work has no shortcut now
$ ccam shortcut work
work: none (add one with `ccam shortcut work ccwork`)
```

Si vous indiquez une commande et `--remove` ensemble, ccam s'arrête avec `give a command or --remove, not both`. Si vous redonnez à un compte le nom qu'il a déjà, ccam affiche `work: ccwork (unchanged)` et recrée son lien s'il manque.

### Utiliser un raccourci

```sh
ccwork -p "summarise" --output-format json
```

Un raccourci transmet tous les arguments à Claude Code, comme le fait `ccam <name>` pour tout ce qui suit le nom. `--dry-run` et `--help` n'y font pas exception : pour prévisualiser un lancement, utilisez `ccam --dry-run work`.

### Recréer les liens

```sh
ccam shims install
```

`ccam shims install` crée tous les liens de raccourci manquants et fait pointer les liens obsolètes vers le binaire ccam avec lequel vous l'exécutez, par exemple après un déplacement de ccam. Un fichier qui gêne un raccourci n'empêche pas de créer les autres. La commande n'accepte aucun argument et refuse `--dry-run` avec `` ccam: --dry-run is not supported by `ccam shims install`; nothing was changed ``.

## Fonctionnement

Avant d'enregistrer un nom de raccourci, ccam le confronte au dossier bin et à tous les autres dossiers du `PATH` :

<!-- motion:shortcuts-check -->

Le nom passe les vérifications une à une, de haut en bas. À côté de chacune figure un nom qu'elle refuse : `Work` ne respecte pas le motif, `run` est une commande ccam, `ccside` appartient à un autre compte, `ccfile` est un fichier existant de `~/.local/bin`, et `git` masquerait `/usr/bin/git`. Seul un nom qui passe toutes les vérifications est enregistré et reçoit un lien.

1. ccam compare le nom à `^[a-z0-9][a-z0-9._-]{0,63}$`, puis aux noms des commandes de ccam et aux raccourcis des autres comptes. Il examine `~/.local/bin/<name>`, et, dans chacun des autres dossiers du `PATH`, il refuse un fichier exécutable de ce nom qui n'est pas un lien vers ccam.
2. ccam enregistre `config.toml` en passant par un fichier temporaire, `fsync` et `rename`.
3. ccam supprime le lien de l'ancien raccourci, mais seulement s'il s'agit d'un lien vers ccam.
4. ccam parcourt tous les raccourcis configurés, par ordre de nom, et crée chaque lien manquant : un lien symbolique vers le chemin réel du binaire ccam. Un fichier qui gêne un raccourci n'empêche pas de créer les autres ; le message d'erreur les nomme un par un.

ccam note dans `~/.local/state/ccam/shortcuts.json` chaque lien qu'il crée, ainsi que le binaire que lance chacun. ccam considère un lien comme le sien quand il pointe vers le chemin de ccam, ou quand le lien et le chemin de ccam mènent au même fichier. Un lien noté dont le binaire a été déplacé ou remplacé depuis (binaire ccam déplacé dans un autre dossier, réinstallation) est obsolète, et ccam le fait pointer vers le binaire ccam en cours d'exécution. Un lien noté vers une autre copie installée de ccam reste tel quel. Chaque suppression et chaque vérification avant écrasement passent par ces tests : ccam ne touche donc pas aux fichiers qu'il n'a pas créés, comme votre propre copie de ccam ou un lien que vous avez fait vous-même.

Quand vous lancez un raccourci, ccam n'a besoin que du nom que vous avez tapé :

<!-- motion:shortcuts-link -->

Le shell trouve `ccwork` dans le `PATH`, le noyau suit le lien et lance le binaire ccam, et le nom sous lequel celui-ci a été lancé (`argv[0]`) reste `ccwork`. Lancé sous un autre nom que `ccam`, ccam charge une fois `config.toml` et cherche le compte dont le `shortcut` vaut ce nom. Il suit ensuite les mêmes étapes que [`ccam <name>`](/features/launch), avec la configuration déjà chargée, et transmet vos arguments à `claude` sans y toucher.

Pourquoi un lien symbolique plutôt qu'un alias de shell ou un script enveloppe ? Un lien symbolique fonctionne dans tous les shells et dans les scripts, il évite de démarrer un shell supplémentaire, qui coûterait environ 1 à 2 ms, et le lancement continue de ne lire qu'un seul fichier. `scripts/perf-check.sh` mesure un raccourci avec `hyperfine` et lui applique la même limite de 10 ms (p95) qu'à `ccam <name>`.

### Sous Windows

Un raccourci est un fichier `ccwork.exe` dans `%USERPROFILE%\.local\bin`, et ccam retire le `.exe` (sans tenir compte de la casse) avant la recherche : `ccwork`, `ccwork.exe` et `CCWORK.EXE` lancent tous `work`. ccam crée d'abord un lien symbolique, ce que Windows autorise en Mode développeur ou pour un administrateur. Sans ce droit, il crée un lien physique : un second nom pour le même fichier `ccam.exe`, qui ne demande aucun privilège. ccam considère un lien physique comme le sien s'il s'agit du même fichier que `ccam.exe`.

Un lien physique lance toujours le fichier à partir duquel il a été créé. Quand `ccam update` met un nouveau fichier à la place de `ccam.exe`, il renouvelle donc chaque raccourci en lien physique et affiche `✓ shortcut ccwork renewed`. Relancer `install.ps1` fait de même par l'intermédiaire de `ccam shims install` (`OK 2 shortcuts now run the new ccam`), tout comme `ccam shims install` et `ccam doctor --fix` pour tout raccourci qui est une copie d'une ancienne version de ccam. La vérification du nom cherche `<name>` avec chaque extension de `PATHEXT` (`.exe`, `.cmd`, etc.) dans les autres dossiers du `PATH`.

Tapez un raccourci dans un shell (PowerShell, cmd.exe, Git Bash). Un lien symbolique ouvert depuis l'Explorateur, la boîte de dialogue Exécuter ou `Start-Process` démarre comme `ccam` seul, qui ouvre le tableau de bord au lieu du compte.

## Sécurité et cas particuliers

- **Un lien qu'aucun compte ne revendique.** Si un lien vers ccam dans `~/.local/bin` porte un nom qu'aucun compte n'utilise, par exemple après une modification de `shortcut` à la main dans `config.toml`, ccam ne se rabat pas sur le compte par défaut. Il s'arrête avec `` ccam: ccold is not the shortcut of any account (see `ccam list`, `ccam shortcut`) ``. Redéfinissez le nom avec `ccam shortcut`, ou supprimez le lien.
- **Fichiers existants.** ccam ne remplace jamais un fichier qu'il n'a pas créé. `ccam shims install` signale `<path> already exists and is not a ccam link, so it was left alone` et crée quand même les autres liens. `ccam add` et `ccam import` affichent alors `shortcut: ccwork (not created; see above)`.
- **Un binaire ccam déplacé.** Si vous déplacez le binaire ccam, les liens créés par ccam pointent vers un chemin qui n'existe plus. `ccam shims install` (ou `ccam doctor --fix`) les fait pointer vers le binaire ccam avec lequel vous lancez la commande.
- **Renommer et supprimer.** `ccam rename` conserve le nom du raccourci, et le lien continue de fonctionner, car il pointe vers ccam, qui cherche le nom dans `config.toml`. `ccam remove` supprime le lien du compte. `ccam shortcut <account> <new>` supprime l'ancien lien avant de créer le nouveau.
- **PATH.** Quand ccam crée un lien alors que `~/.local/bin` n'est pas dans votre `PATH`, il affiche `Note: /home/me/.local/bin is not in PATH. Add it to ~/.bashrc or ~/.zshrc:` suivi de la ligne `export PATH=...` à ajouter. Sous Windows, il affiche plutôt la ligne PowerShell qui ajoute le dossier à votre `PATH` utilisateur.
- **Vérifier plus tard.** `ccam doctor` signale `missing shortcuts in /home/me/.local/bin: ccwork` ainsi que les raccourcis qui lancent une ancienne version de ccam, et avertit quand le dossier n'est pas dans le `PATH`. `ccam doctor --fix` crée les liens manquants et renouvelle les liens obsolètes, et n'affiche `→ fixed` que pour ceux qu'il a créés. Un raccourci qui lance un autre ccam encore installé fonctionne : `ccam doctor` ne le cite donc qu'à titre d'information. `ccam doctor --fix` le fait pointer vers le binaire ccam avec lequel vous lancez la commande, et `ccam add` et `ccam import` l'affichent sous la forme ``shortcut: ccwork (runs another ccam, <path>; `ccam doctor --fix` points it at this one)``.

## Voir aussi

- [Changer de compte](/features/launch)
- [Ajouter des comptes](/features/accounts)
- [Référence des commandes](/docs/commands#shortcuts)
- [Installer ccam](/docs/install)
