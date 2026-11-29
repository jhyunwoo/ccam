---
title: "Mettre à jour ccam"
description: "ccam update remplace ccam par la dernière version de GitHub après vérification SHA-256 ; --check informe seulement et --version installe une version précise."
updated: 2026-11-29
order: 18
translation: machine
sourceHash: "528c176166d9"
---

`ccam update` télécharge une version de ccam depuis GitHub, la vérifie avec le fichier `checksums.txt` de cette version, puis remplace le binaire en cours d'exécution en un seul renommage. Utilisez cette commande si vous avez installé ccam avec le script d'installation ou à partir d'une archive. Le [tableau de bord](/features/dashboard) demande lui aussi la dernière version à GitHub à chaque ouverture et la propose avec `U`, qui suit les mêmes étapes après vous avoir demandé confirmation. Les autres commandes ne contactent jamais GitHub : elles fonctionnent donc de la même façon hors ligne.

## Utilisation

### Installer la dernière version

```sh
ccam update
```

`ccam update` demande la dernière version à GitHub, la télécharge, la vérifie et remplace ccam :

```console
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.4.0 → 0.5.0 (/home/you/.local/bin/ccam)
```

S'il n'existe pas de version plus récente, ccam affiche `ccam 0.4.0 is up to date.` et ne change rien.

### Vérifier s'il existe une version plus récente

```sh
ccam update --check
```

`--check` se contente d'indiquer si une version plus récente existe, sans rien télécharger :

```console
$ ccam update --check
ccam 0.5.0 is available (you have 0.4.0). Run `ccam update`.
```

### Installer une version précise

```sh
ccam update --version v0.3.0
```

`--version` installe la version que vous nommez, qu'elle soit plus récente ou plus ancienne que la vôtre : c'est aussi le moyen de revenir en arrière. L'étiquette doit avoir la forme `vMAJOR.MINOR.PATCH`, avec un suffixe facultatif de préversion ou de build ; le `v` initial peut être omis. Toute autre forme échoue, par exemple avec `--version takes a release tag such as v0.3.0, not "1.2"`. Si l'étiquette désigne la version que vous avez déjà, ccam affiche `ccam 0.4.0 is already installed.` `--check` et `--version` ne s'emploient pas ensemble.

### Prévisualiser une mise à jour

```sh
ccam --dry-run update
```

Avec `--dry-run`, ccam cherche la dernière étiquette (sauf si `--version` en désigne une) et fait les mêmes vérifications sur le binaire, puis affiche ce qu'il téléchargerait, vérifierait et remplacerait, sans rien télécharger :

```console
$ ccam --dry-run update
Would update ccam 0.4.0 → 0.5.0:
  download  https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
  verify    with https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/checksums.txt
  replace   /home/you/.local/bin/ccam
```

## Fonctionnement

ccam vérifie le téléchargement avant de toucher au binaire installé, puis remplace ce binaire en un seul renommage. Rien de ce code ne s'exécute quand vous lancez Claude Code.

1. ccam trouve le binaire en cours d'exécution et suit les liens symboliques jusqu'à son chemin réel. C'est ce chemin réel qu'il remplace.
2. Sans `--version`, ccam demande `<releases>/latest` sans suivre la redirection, et lit l'étiquette dans l'en-tête `Location` (`…/tag/v0.5.0`). Il passe ainsi par la page des versions et non par l'API GitHub, dont la limite de 60 requêtes par heure ne s'applique donc pas. La recherche expire au bout de 10 secondes.
3. ccam vérifie l'étiquette avec un motif strict. Une étiquette se retrouve dans des URL de téléchargement et dans une commande shell affichée : rien de ce qui contient `/`, `%`, des espaces ou des caractères spéciaux du shell ne passe. ccam la compare ensuite à la version en cours d'exécution ; une préversion se classe avant la version finale correspondante.
4. ccam détermine s'il a le droit de remplacer le binaire (voir plus bas).
5. ccam télécharge en même temps `ccam_<os>_<arch>.tar.gz` (sous Windows, `ccam_windows_<arch>.zip`) et `checksums.txt`, avec 2 minutes pour l'ensemble. Chaque téléchargement est plafonné à 256 Mo.
6. La somme SHA-256 de l'archive doit correspondre à sa ligne dans `checksums.txt` avant toute autre opération. Une ligne absente ou une somme de contrôle différente arrête la mise à jour avec `nothing was changed`.
7. ccam lit l'archive et prend le premier fichier ordinaire nommé `ccam` (`ccam.exe` dans le zip pour Windows). Il ignore les dossiers, les liens et les autres entrées ; le binaire est lui aussi plafonné à 256 Mo.
8. ccam écrit le nouveau binaire dans un fichier temporaire `.ccam.tmp*` placé à côté, avec les bits de permission de l'ancien fichier, force son écriture sur le disque, puis le renomme par-dessus l'ancien.

La variable d'environnement `CCAM_RELEASES_URL` remplace `https://github.com/jhyunwoo/ccam/releases`, pour un miroir ou pour des tests. L'adresse doit suivre la même organisation : `<url>/latest` redirige vers `<url>/tag/<tag>`, et les fichiers de la version se trouvent à `<url>/download/<tag>/<asset>`.

Le processus complet, de la recherche de l'étiquette jusqu'au renommage :

<!-- motion:update-pipeline -->

ccam télécharge l'archive et `checksums.txt` en parallèle, et n'écrit rien tant que la somme de contrôle ne correspond pas. Le renommage est atomique : un plantage ou un disque plein laisse soit l'ancien binaire, soit le nouveau, jamais un binaire à moitié écrit. Les commandes raccourcis comme `~/.local/bin/ccwork` sont des liens symboliques vers le binaire ccam : elles lancent donc la nouvelle version sans aucune modification.

Sous Windows, on ne peut ni remplacer ni supprimer le fichier d'un programme en cours d'exécution, seulement le renommer. ccam écrit donc le nouveau binaire dans `ccam.exe.new`, renomme le `ccam.exe` en cours d'exécution en `ccam.exe.old`, puis renomme le nouveau fichier en `ccam.exe`. Si cette dernière étape échoue, ccam redonne son nom à l'ancien binaire. La mise à jour suivante supprime les fichiers `ccam.exe.old` qui peuvent l'être ; si une session tourne encore à partir d'un `ccam.exe.old` antérieur, le binaire en cours d'exécution devient plutôt `ccam.exe.old-<time>`. Juste après, ccam renouvelle les raccourcis qui sont des liens physiques et non des liens symboliques ([Commandes raccourcis](/features/shortcuts)), pour qu'eux aussi lancent la nouvelle version. Le renouvellement couvre les liens physiques que ccam a créés vers n'importe quelle ancienne version de ccam, pas seulement ceux du binaire qui vient d'être remplacé.

### Installations gérées par un paquet

Une copie de ccam installée à partir du `.deb` appartient à apt, et la remplacer à son insu laisserait la base de données des paquets en désaccord avec le fichier. Avant de télécharger, ccam vérifie donc à qui appartient le binaire :

<!-- motion:update-managed -->

1. Un binaire situé dans `/usr/bin`, `/bin`, `/usr/sbin` ou `/sbin` est considéré comme géré par un paquet.
2. Ailleurs, si `dpkg` est installé et que `dpkg -S <path>` réussit, le binaire est lui aussi considéré comme géré par un paquet.
3. Sinon, ccam crée puis supprime un fichier temporaire `.ccam-update-*` à côté du binaire, pour s'assurer qu'il peut écrire dans ce dossier.

Face à un binaire géré par un paquet, ccam s'arrête et affiche les étapes à suivre avec apt :

```console
$ ccam update
ccam: /usr/bin/ccam was installed by a package, so `ccam update` leaves it alone.
To update the .deb, download ccam_0.5.0_linux_amd64.deb from https://github.com/jhyunwoo/ccam/releases/tag/v0.5.0 and run:
  sudo apt install ./ccam_0.5.0_linux_amd64.deb
Or install a copy in ~/.local/bin with the install script:
  curl -fsSL https://ccam.dev/install.sh | sh
```

Sur les systèmes autres que Linux, ccam n'affiche que la ligne du script d'installation : `irm https://ccam.dev/install.ps1 | iex` sous Windows. Si le dossier n'est pas accessible en écriture, ccam propose de relancer le script d'installation, qui installe ccam dans `~/.local/bin`.

## Sécurité et cas particuliers

- Un binaire de développement indique `dev` comme version et n'a aucune version publiée à laquelle se comparer : `ccam update` et `ccam update --check` le refusent donc. `ccam update --version vX.Y.Z` installe une version publiée par-dessus. Pour les binaires compilés avec `go install`, voir [Installer ccam](/docs/install#other-ways-to-install).
- Un téléchargement qui échoue, un fichier absent pour votre plateforme ou une somme de contrôle qui ne correspond pas laissent le binaire installé tel quel.
- Une version qui n'existe pas échoue avec `there is no release <tag>`. Quand GitHub refuse avec une erreur HTTP 403 ou 429, ccam indique qu'il s'agit sans doute d'une limite de débit et vous demande de réessayer plus tard.
- `--check` ne fait que lire. Il ne vérifie pas si le binaire est géré par un paquet ni s'il est accessible en écriture.
- Pour revenir en arrière, passez à `--version` une étiquette plus ancienne.

## Voir aussi

- [Installer ccam](/docs/install)
- [Référence des commandes](/docs/commands)
- [Questions fréquentes](/docs/faq)
