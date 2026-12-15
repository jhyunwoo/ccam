---
title: "Copier une configuration existante"
description: "Copiez les paramètres, le CLAUDE.md, les extensions et les serveurs MCP d'un ~/.claude existant dans un groupe ccam avec ccam migrate."
updated: 2026-12-15
order: 12
translation: machine
sourceHash: "0f97e5a6c58b"
---

Si vous utilisiez Claude Code avant ccam, votre configuration se trouve dans `~/.claude` et `~/.claude.json`. `ccam migrate` la copie dans un groupe de partage : chaque compte qui partage ces éléments par le groupe démarre ainsi avec la configuration que vous avez déjà. ccam ne fait que lire le dossier source, et `claude` lancé directement continue de fonctionner comme avant. Exécutez la commande une fois, après votre premier `ccam add` ; quand `~/.claude.json` contient des serveurs MCP, le premier `ccam add` les mentionne dans le conseil qu'il affiche.

Ensuite, le [tableau de bord](/features/dashboard#copying-what-claude-gained) surveille `~/.claude` tout seul : quand un outil y installe un skill, un plugin ou un serveur MCP, il propose de copier ces nouveautés dans chaque compte. `ccam migrate` reste la façon de copier à la main, élément par élément ou dans un groupe que vous nommez.

## Utilisation

### Copier avec la liste à cocher

```sh
ccam migrate
```

`ccam migrate` copie depuis `~/.claude` vers le groupe `default`. Dans un terminal, sans option d'élément ni `--yes`, ccam affiche d'abord une liste à cocher :

```console
 Copy into group default

 From /home/me/.claude
 Choose what to copy (Space to toggle)
 ❯ [✔] MCP servers
   [✔] settings.json
   [✔] global CLAUDE.md
   [✔] skills, agents, commands, plugins
   [ ] conversation history

 space to toggle · enter to show the plan · esc to cancel
```

Espace (ou `x`) coche ou décoche l'élément sous le curseur, les flèches ou `j`/`k` déplacent le curseur, Entrée affiche le plan, et Échap, `q` ou Ctrl+C annule en affichant `Cancelled.`. Les éléments pour lesquels la source n'a rien sont marqués `not found`. Si vous décochez tout, ccam affiche `Nothing selected.` et s'arrête.

ccam affiche ensuite le plan et demande confirmation avant de copier :

```console
$ ccam migrate --yes
Copy from /home/me/.claude into group default (/home/me/.local/share/ccam/groups/default):
  mcp         ~/.claude.json  new: fs, linear
              sign-ins        not copied (a sign-in works for one account only); sign in with /mcp: linear in personal, work
  settings    settings.json   new: 61 B
              not found, skipped: keybindings.json
  memory      CLAUDE.md       new: 11 B
  extensions  agents/         add 1 file the group lacks (6 B)
              skills/         add 1 file the group lacks (13 B)
              not found, skipped: commands/, plugins/, output-styles/, rules/
  Conversation history (projects/, history.jsonl) is not included; add --history to copy it.
✓ Copied into group default: 2 MCP servers, settings.json, CLAUDE.md, agents/, skills/
MCP sign-ins are not copied (a sign-in works for one account only). Sign in with /mcp to linear in personal, work.
Group default: personal, work
```

Un groupe n'agit que sur ses propres comptes, et seulement pour les éléments qu'il partage : le résumé liste donc les comptes du groupe. Quand le groupe ne partage pas l'un des éléments copiés, ou que certains comptes n'en font pas partie, ccam affiche les commandes `ccam group set <group> --add <items>` et `ccam group join <group> <accounts>` qui y remédient.

### Prévisualiser le plan

```sh
ccam --dry-run migrate
```

`--dry-run` affiche le plan et s'arrête avant toute question ou copie. La liste à cocher apparaît quand même, pour que vous puissiez prévisualiser une sélection.

### Choisir les éléments sans la liste à cocher

```sh
ccam migrate --settings --mcp
ccam migrate --history --yes
```

Les options d'élément ne copient que les éléments que vous nommez, et ccam n'affiche pas de liste à cocher :

- `--settings` : `settings.json` ;
- `--memory` : le `CLAUDE.md` global ;
- `--extensions` : `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/` et `rules/` ;
- `--mcp` : les serveurs MCP utilisateur (`mcpServers` dans `.claude.json`) ;
- `--history` : l'historique des conversations (`projects/` et `history.jsonl`).

`-y` ou `--yes` copie sans rien demander et, en cas de conflit, garde la copie du groupe. Quand vous ne donnez aucune option d'élément et que ccam n'affiche pas de liste à cocher, faute de terminal ou parce que vous avez donné `--yes`, il copie tout sauf l'historique des conversations, laissé de côté par défaut car `projects/` peut être volumineux.

### Copier depuis un autre dossier ou vers un autre groupe

```sh
ccam migrate ~/.claude-work --group work
```

L'argument de dossier désigne le dossier Claude Code source ; sans lui, ccam utilise `~/.claude`. `-g` ou `--group` désigne le groupe de destination ; sans cette option, c'est `default`. Les noms `on`, `off`, `local` et `none` sont refusés, par exemple avec `"off" cannot be a group name`.

## Fonctionnement

ccam construit un plan complet avant de copier quoi que ce soit : il choisit les éléments, lit la source et le groupe, et planifie chaque chemin. Rien n'est écrit tant que vous n'avez pas confirmé.

1. **Trouver la source.** ccam refuse un chemin absent, qui n'est pas un dossier, ou qui ne contient aucune entrée Claude Code connue. Pour les seuls serveurs MCP, un `~/.claude` vide ou absent convient, du moment que `~/.claude.json` contient des serveurs. ccam trouve le `.claude.json` qui appartient au dossier : à l'intérieur de celui-ci ou, pour un `~/.claude` qui n'en contient pas, `~/.claude.json` juste à côté. C'est là que Claude Code le range quand `CLAUDE_CONFIG_DIR` n'est pas défini.
2. **Associer les éléments aux chemins.** Chaque chemin vient de la même liste d'autorisation que celle des groupes. ccam lit les serveurs MCP dans `.claude.json` en cherchant cette seule clé, sans analyser le fichier entier.
3. **Copier, jamais déplacer.** Les fichiers arrivent dans `~/.local/share/ccam/groups/<group>/` en passant par un fichier temporaire placé à côté de la cible, puis renommé : une copie interrompue ne laisse donc jamais de fichier partiel. Les serveurs MCP vont dans le `mcp.json` du groupe, sous son verrou : un serveur qu'un autre processus ccam ajoute entre-temps est conservé, et les copies faites pour [Remote Control](/guides/remote-control) sont mises à jour ensuite.

Chaque élément associe un chemin de la source à un chemin du groupe :

<!-- motion:migrate-items -->

Les deux lignes de l'historique sont en pointillés, car elles ne sont copiées qu'avec `--history`. `.credentials.json` et `.claude.json` figurent sur la liste des fichiers jamais partagés et n'atteignent jamais le groupe : ccam s'arrête avec une erreur interne si l'un d'eux apparaît un jour parmi les chemins, et le parcours des dossiers les saute d'après leur nom.

ccam attribue à chaque chemin un état, que décrit chaque ligne du plan :

<!-- motion:migrate-states -->

- **Missing** : pas dans la source, ou un fichier là où un dossier est attendu. Listé une fois par élément, sous la forme `not found, skipped`.
- **Linked** : le chemin source mène déjà à la copie du groupe, par exemple quand la source est un dossier de profil ccam.
- **Same** : le groupe a déjà le même contenu.
- **New** : le groupe ne l'a pas ; il est donc copié en entier.
- **Merge** : un dossier présent des deux côtés. ccam n'ajoute que les fichiers qui manquent au groupe ; les fichiers qui diffèrent restent tels que le groupe les a, et le plan l'indique par `group copies kept`. Pour `plugins/`, ccam fusionne les registres `installed_plugins.json` et `known_marketplaces.json` et réécrit les chemins absolus des plugins pour qu'ils pointent vers le dossier du groupe.
- **Conflict** : un fichier présent des deux côtés avec un contenu différent. Vous choisissez fichier par fichier : `keep group`, `use mine`, plus `merge JSON` pour les fichiers `.json` (une fusion en profondeur où le groupe l'emporte en cas de valeurs divergentes) ou `merge by line` pour `history.jsonl`. Un serveur MCP dont la définition diffère constitue aussi un conflit, avec `keep group` ou `use mine`. Le premier choix de la liste s'applique quand vous appuyez sur Entrée ; `--yes` garde toujours la copie du groupe.

La liste à cocher est du même type que celle de `ccam add` ; ccam repère les éléments absents en vérifiant les chemins et la liste des serveurs MCP.

### Connexions MCP

Les serveurs MCP qui se connectent par OAuth gardent leurs jetons dans le fichier de connexion, `.credentials.json`, sous `mcpOAuth`, et non dans la liste des serveurs. ccam ne les copie pas. Une connexion copiée contient le même jeton de renouvellement que l'original, et le serveur remplace ce jeton par un nouveau au premier renouvellement : tous les autres détenteurs, `~/.claude` source compris, sont alors déconnectés de ce serveur. Pour chaque serveur copié auquel la source est connectée, la ligne `sign-ins` du plan liste donc les comptes du groupe qui doivent se connecter eux-mêmes avec `/mcp`, et le résumé le rappelle. Une entrée sans jeton n'est pas une connexion et n'apparaît pas, pas plus qu'un compte qui a déjà sa propre connexion, ou qu'un serveur dont le groupe garde sa définition. Aucun fichier de connexion n'est écrit.

## Sécurité et cas particuliers

- ccam ne fait que lire la source. Aucun de ses fichiers n'est déplacé, remplacé par un lien ni modifié, et sa connexion n'est jamais écrite, y compris sous macOS, où elle peut être lue dans le trousseau.
- Avant qu'un fichier du groupe soit remplacé, par `use mine`, par une fusion ou par de nouveaux serveurs MCP dans un `mcp.json` existant, la copie du groupe est sauvegardée dans `<group>/.ccam-backup/<time>/`. Le nom de ce dossier est unique pour chaque exécution : deux exécutions dans la même seconde n'écrasent donc pas leurs sauvegardes respectives. Le résumé affiche le chemin.
- Avec `--yes`, chaque conflit garde la copie du groupe, et ccam indique comment choisir vous-même : relancez la même commande sans `--yes`.
- Quand il n'y a rien à changer, ccam affiche `Nothing to copy.` ; quand tous les conflits gardent la copie du groupe, il affiche `Nothing to copy: the group keeps its own copies.`
- Si une copie échoue à mi-chemin, ccam s'arrête avec `The source folder was not changed. Group files replaced so far are saved in` suivi du dossier de sauvegarde. Relancer la commande copie les fichiers qui ne l'ont pas été entièrement.
- Quand plusieurs groupes partagent MCP, les commandes que suggèrent `ccam doctor`, `ccam ext` et `ccam mcp list` prennent la forme `ccam migrate --mcp --group <a|b>`.
- Si la source est absente, ccam s'arrête avec `no Claude Code folder at <path>. Give the folder to copy from: ccam migrate <folder>`.

## Voir aussi

- [Partage entre comptes](/features/share)
- [Vérifier et réparer](/features/doctor)
- [Plusieurs comptes Claude Code sur un même ordinateur](/guides/multiple-claude-code-accounts)
- [CLAUDE_CONFIG_DIR expliqué](/guides/claude-config-dir)
