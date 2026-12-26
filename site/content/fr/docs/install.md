---
title: "Installer ccam"
metaTitle: "Installer ccam sous Linux, macOS et Windows"
description: "Installez ccam sous Linux, macOS ou Windows : une commande, Homebrew, paquet .deb ou go install. Mise à jour avec ccam update. Installez d'abord Claude Code."
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

ccam lance Claude Code à votre place : installez donc d'abord [Claude Code](https://docs.claude.com/en/docs/claude-code/overview) et vérifiez que `claude --version` fonctionne.

Sous Linux ou macOS, exécutez cette commande dans un terminal :

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

Le script télécharge la version adaptée à votre système, vérifie sa somme de contrôle SHA-256 et place `ccam` dans `~/.local/bin`. C'est aussi dans ce dossier que ccam crée les commandes raccourcis que vous choisirez plus tard, comme `ccwork`. Si le dossier ne figure pas dans votre `PATH`, le script affiche la ligne à ajouter à `~/.bashrc` ou à `~/.zshrc`.

Sous Windows, exécutez cette commande dans PowerShell :

```powershell
irm https://ccam.dev/install.ps1 | iex
```

Le script télécharge `ccam_windows_<arch>.zip`, vérifie sa somme de contrôle SHA-256 et place `ccam.exe` dans `%USERPROFILE%\.local\bin`, le dossier où le programme d'installation de Claude Code place `claude.exe`. Si ce dossier ne figure pas encore dans votre `PATH` utilisateur, le script l'y ajoute sans toucher aux entrées existantes comme `%USERPROFILE%\bin`. Ouvrez ensuite un nouveau terminal.

## Systèmes pris en charge

- Linux sur x86-64 et ARM64 : Ubuntu, Debian, Fedora, Arch, Alpine et les autres distributions. Le binaire est statique et n'a aucune dépendance.
- macOS sur puce Apple et sur Intel.
- Windows 10 et 11 sur x86-64 et ARM64, dans PowerShell, Windows Terminal ou Git Bash :
  - Les dossiers partagés fonctionnent sans le Mode développeur.
  - Les fichiers partagés (`settings.json`, `CLAUDE.md`, `history.jsonl`) exigent le Mode développeur (Paramètres > Système > Pour les développeurs), car sous Windows, seul ce mode (ou un administrateur) permet de créer des liens vers des fichiers. Voir [le partage sous Windows](/features/share#on-windows).
  - Sans le Mode développeur, le premier `ccam add` crée le groupe `default` avec seulement les serveurs MCP et les extensions, et explique comment ajouter le reste une fois le Mode développeur activé.
- Dans WSL, ccam fonctionne comme sur n'importe quel autre système Linux.

## Autres méthodes d'installation

**Homebrew.** Sous macOS et Linux :

```sh
brew install jhyunwoo/tap/ccam
```

Les raccourcis comme `ccwork` sont toujours créés dans `~/.local/bin` : ce dossier doit donc figurer dans votre `PATH`. Ils continuent de fonctionner après `brew upgrade`.

**Paquet Debian et Ubuntu.** Téléchargez `ccam_<version>_linux_amd64.deb` depuis la [page des versions](https://github.com/jhyunwoo/ccam/releases), puis installez-le :

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

Le paquet installe `/usr/bin/ccam`.

**Depuis les sources.** Avec Go 1.26 ou plus récent :

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

Si vous installez à partir d'une étiquette de version (`@latest` ou `@vX.Y.Z`), ccam indique cette version, et `ccam update` ainsi que la mise à jour proposée par le tableau de bord fonctionnent. Un binaire compilé depuis `@main`, ou depuis une copie locale qui contient des commits postérieurs à une étiquette, indique la version `dev`, et `ccam update` la refuse, sauf si vous passez `--version`.

**Une version précise.** Définissez `CCAM_VERSION` :

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## Complétion dans le shell

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

La complétion couvre toutes les commandes et options de `ccam`, noms de comptes compris.

## Plugin Claude Code

Installez le plugin ccam pour profiter de tout ce que ccam sait faire : la notification et le relevé de limite quand une limite d'utilisation est atteinte, `/ccam:switch`, le [changement automatique de compte](/features/auto-switch) et le recours de Claude à [`ccam agent`](/features/agent) en dépendent tous. Le plugin apprend aussi à Claude Code lui-même à se servir de ccam : vérifier quel compte a de la marge, lancer avec `ccam pick` des workers `claude -p` en parallèle sur différents comptes, ou expliquer avec `ccam ext` pourquoi un skill ou un serveur MCP manque. Installez-le depuis Claude Code :

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Il ajoute :

- un skill qui suggère les commandes de connexion ou de déplacement de fichiers, sans jamais les exécuter ;
- les commandes `/ccam:usage`, `/ccam:ext` et `/ccam:switch` ;
- le skill `/ccam:agent-driven-development`, qui exécute les tâches d'un plan et leurs revues avec [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts) : l'utilisation du plan retombe ainsi sur vos autres comptes (si vous avez déjà le plugin, [mettez-le à jour](/docs/skills#3-update-or-remove)) ;
- deux hooks ([détails](/features/next#inside-claude-code)). Le premier affiche une notification dans le terminal quand une session s'arrête à une limite d'utilisation ; sous Linux et macOS, si [`auto_switch`](/features/auto-switch) est activé, ccam déplace ensuite la session vers un autre compte qui a de la marge. Le second permet à `/ccam:switch [account]` de passer la conversation à un autre compte.

Les hooks exécutent `ccam`, qui doit donc se trouver dans le `PATH` que voit Claude Code. Une seule installation suffit : tous les comptes qui partagent les extensions et `settings.json` au sein d'un groupe, comme c'est le cas avec le groupe `default`, chargent le plugin. `ccam ext` indique quels comptes le chargent.

[Skills et plugins](/docs/skills) explique chaque skill et chaque commande : ce qu'elle fait, quand l'utiliser et quoi dire à Claude.

## Volet des agents

Le plugin `ccam-agents` ajoute à côté de la conversation un volet qui montre qui travaille pour cette session, sous forme d'un seul arbre, dans l'ordre de lancement des exécutions. La première ligne est la session principale, avec son compte une fois qu'une exécution de [`ccam agent`](/features/agent#watching-agents) le désigne, son état (`working` ou `idle`) et le nombre d'exécutions par état. Dessous viennent les exécutions de `ccam agent` lancées par cette session et les sous-agents propres à Claude Code (l'outil Agent), chacun avec son état (un spinner pendant l'exécution, puis `✓` terminé, `✗` échoué, `■` arrêté), le compte pour un agent ccam, sa durée d'exécution et sa tâche. Une exécution qui en poursuit une autre, avec un autre compte à une limite d'utilisation ou par `--resume`, se place sous celle qu'elle poursuit. L'exécution qui a continué à une limite affiche `↪`, et sa suite est titrée `after limit` avec le nouveau compte ; une reprise est marquée `↻`. Dans un volet large, chaque ligne a aussi une barre de temps sur un axe commun. Quand il y a plus d'exécutions terminées que de lignes, les plus anciennes sont regroupées en `… <n> earlier finished`. La ligne d'état affiche `ccam: <n> agent(s) running` tant qu'une exécution de l'un ou l'autre type est en cours. Installez-le depuis Claude Code :

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

Il demande une version de Claude Code qui exécute les mods (testé avec la 2.1.336) et `ccam` dans le `PATH` ; avec un ccam trop ancien, le volet affiche `This needs a newer ccam: run ccam update.`, et sans `ccam` dans le `PATH`, `ccam was not found on the PATH.` Le volet s'ouvre de lui-même une seule fois, à la première exécution de l'un ou l'autre type dans la session, et seulement si le terminal fait au moins 144 colonnes de large. `/ccam-agents` l'ouvre quelle que soit la largeur. Il ne montre que les exécutions de cette session : les agents d'une session passée dans un autre processus, comme le font [`auto_switch`](/features/auto-switch) et le relais, n'apparaissent pas, pas plus que les teammates ni les agents de workflow. La ligne d'un sous-agent de Claude Code dure autant que le processus Claude Code : `/clear` la conserve, et elle disparaît au redémarrage de Claude Code.

## Vérifier l'installation

```sh
ccam version
ccam doctor
```

`ccam doctor` vérifie que Claude Code est bien détecté, et que chaque dossier de compte, chaque lien et chaque connexion sont en ordre. Passez ensuite à la [première configuration](/docs/quick-start).

## Mettre à jour

```sh
ccam update --check
ccam update
```

`ccam update --check` se contente d'indiquer s'il existe une version plus récente. `ccam update` télécharge la version adaptée à votre système, compare sa somme de contrôle SHA-256 au fichier `checksums.txt` de la version, puis remplace le fichier `ccam` en une seule opération. Si la somme de contrôle ne correspond pas, rien n'est modifié. Les raccourcis comme `ccwork` sont des liens vers ccam : ils lancent donc tout de suite la nouvelle version.

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

Le tableau de bord (`ccam` sans argument, dans un terminal) cherche lui aussi une nouvelle version à chaque ouverture et, s'il en trouve une, vous la propose : appuyez sur `U` et confirmez. Aucune autre commande ne vérifie les mises à jour, et ccam ne se met jamais à jour sans vous demander votre accord. Pour installer une version donnée, même plus ancienne, passez `--version`. `ccam --dry-run update` montre ce qui serait téléchargé et remplacé, sans rien modifier.

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

Relancer le script d'installation met aussi à jour la copie de `~/.local/bin`. Si vous avez compilé ccam avec `go install` à partir d'une étiquette de version, vous pouvez exécuter `ccam update` ou relancer la même commande `go install`.

**Windows.** `ccam update` télécharge le `.zip` pour Windows. Windows ne permet pas de remplacer un programme en cours d'exécution : l'ancien binaire est donc renommé en `ccam.exe.old`, que la mise à jour suivante supprime ; si une session tourne encore à partir d'un `ccam.exe.old` plus ancien, le nom devient `ccam.exe.old-<time>`. Les raccourcis qui sont des liens physiques sont renouvelés juste après. Relancer `install.ps1` fonctionne de la même façon, même si une session Claude Code tourne encore avec l'ancien binaire, et affiche `OK 2 shortcuts now run the new ccam` lorsqu'il renouvelle des raccourcis en liens physiques.

**Homebrew.** `ccam update` laisse à Homebrew un ccam que Homebrew a installé. Mettez-le à jour avec :

```sh
brew upgrade ccam
```

**Paquet Debian et Ubuntu.** `ccam update` ne remplace pas un `/usr/bin/ccam` installé par apt : il affiche à la place les étapes à suivre. Téléchargez le nouveau `ccam_<version>_linux_amd64.deb` depuis la [page des versions](https://github.com/jhyunwoo/ccam/releases) et installez-le par-dessus l'ancien :

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## Désinstaller

`ccam uninstall` supprime ccam et tout ce qu'il a créé. La commande liste d'abord ce qui va disparaître, puis demande confirmation :

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall` affiche seulement cette liste et ne supprime rien. Sans cette option, `ccam uninstall` procède ainsi :

- Chaque compte est supprimé comme avec `ccam remove`. Un compte situé dans les dossiers de ccam est d'abord déconnecté, puis supprimé avec son dossier, y compris son historique des conversations et ses paramètres.
- Un dossier `~/.claude` que vous avez [importé](/docs/commands) reste en place pour `claude` lancé directement. S'il fait partie d'un groupe, il récupère une copie de tout ce qu'il partageait. Dans son `settings.json`, la ligne d'état de ccam cède la place à celle que ccam enveloppait, s'il y en avait une. Si le plugin ccam y est installé, ccam affiche la commande `/plugin uninstall` à exécuter dans Claude Code.
- ccam supprime enfin les commandes raccourcis, `~/.config/ccam`, `~/.local/share/ccam` (corbeille de ccam comprise) et `~/.local/state/ccam`, puis la commande `ccam` elle-même.

ccam refuse de désinstaller tant qu'un compte est en cours d'utilisation : quittez d'abord ses sessions Claude Code. Un `/usr/bin/ccam` installé par apt reste en place ; supprimez-le ensuite avec `sudo apt remove ccam`. Un ccam installé par Homebrew reste aussi en place : `brew uninstall ccam`. Sous Windows, un programme en cours d'exécution ne peut pas se supprimer lui-même : `ccam uninstall` se termine donc en affichant la commande `Remove-Item` à exécuter pour `ccam.exe`.
