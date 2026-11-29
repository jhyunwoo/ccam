---
title: "Sessions en arrière-plan de tous les comptes"
description: "ccam agents liste en un tableau les agents en arrière-plan et les sessions ouvertes de Claude Code de tous vos comptes ; ccam attach en ouvre une par son ID."
updated: 2026-11-29
order: 14
translation: machine
sourceHash: "39ba698776aa"
---

Claude Code range les sessions en arrière-plan (`claude --bg`, la vue des agents) compte par compte : `claude agents` n'affiche que les sessions du compte avec lequel vous le lancez. `ccam agents` interroge tous les comptes à la fois et réunit leurs sessions dans une même liste, et `ccam attach <id|name>` ouvre une session en arrière-plan avec le compte qui l'a lancée, quel qu'il soit.

## Utilisation

### Démarrer une session en arrière-plan

```sh
ccam work --bg "fix the flaky test"
```

`--bg` est une option propre à Claude Code. ccam la transmet comme n'importe quel argument placé après le nom du compte : la session tourne donc en arrière-plan avec `work`.

### Lister les sessions de tous les comptes

```sh
ccam agents
ccam agents --all
ccam agents --json
```

`ccam agents` interroge tous les comptes à la fois et présente leurs sessions dans un seul tableau, de la plus récente à la plus ancienne :

```console
$ ccam agents
Account   ID        Name   State           Folder      Started
work      -         -      open (busy)     ~/code/web  just now
personal  49ec0028  probe  blocked, idle   ~/code/app  12m ago
Open a background session with `ccam attach <id>`.
```

La colonne `State` donne l'état de la session en arrière-plan (`working`, `blocked`, `done`, `failed`, `stopped`) et ce que fait son processus (`busy`, `waiting`, `idle`) ; une session interactive ouverte affiche `open`.

`--all` ajoute à la liste les sessions en arrière-plan terminées, en échec ou arrêtées. `--json` affiche les sessions en JSON pour les scripts, chacune avec un champ `account` qui nomme son compte.

### Ouvrir une session

```sh
ccam attach 49ec0028
ccam attach 49ec
ccam attach probe
```

`ccam attach <id|name>` ouvre une session en arrière-plan avec le compte qui l'a lancée. Un début d'ID suffit s'il est unique, comme à la deuxième ligne. Si le mot n'est pas un début d'ID, ccam le compare aux noms des sessions, sans tenir compte de la casse, comme à la troisième.

Tout ce qui suit l'ID est transmis tel quel à `claude attach`, options comprises : `ccam attach 49ec --dry-run` passe `--dry-run` à Claude Code. Pour afficher la commande sans l'exécuter, placez `--dry-run` avant l'ID (`ccam --dry-run attach 49ec` ou `ccam attach --dry-run 49ec`).

## Fonctionnement

1. ccam exécute `claude agents --json` pour chaque compte, en parallèle, avec le `CLAUDE_CONFIG_DIR` du compte (et `--all` si vous l'avez indiqué). Chaque appel dispose de 15 secondes au plus. Cet appel lit la liste des sessions propre au compte, sans démarrer le service d'arrière-plan de Claude Code.
2. ccam ajoute le nom du compte à chaque entrée et trie la liste par heure de démarrage, de la plus récente à la plus ancienne. Il nomme sur la sortie d'erreur standard tout compte qui ne répond pas, le laisse de côté, puis quitte avec le code 1 : un script ne risque donc pas de prendre un échec pour une liste vide.
3. `ccam attach` cherche `jobs/<id>` dans le dossier de chaque compte (c'est là que Claude Code range une session en arrière-plan), puis exécute `claude attach <id>` avec ce compte, comme `ccam <name>` lance Claude Code. Un mot qui n'est pas un début d'ID est comparé aux noms des sessions sans tenir compte de la casse ; un mot qui ressemble à un ID n'est jamais pris pour un nom.

## Sécurité et cas particuliers

- Un ID de session en arrière-plan n'appartient qu'à un seul compte : lancé avec un autre compte, `claude attach` ne le trouve pas. C'est justement ce que règle `ccam attach`.
- Si des sessions de deux comptes ont en commun un début d'ID ou un mot de leur nom, `ccam attach` les liste et vous demande un ID ou un nom plus long.
- ccam transmet ses serveurs MCP partagés à Claude Code avec `--mcp-config=<file>` en un seul argument, une forme qu'acceptent `claude agents` et `claude attach` ; les sessions en arrière-plan continuent d'utiliser ce fichier quand elles redémarrent.
- Pour un compte à clé d'API, le service d'arrière-plan prend la clé dans le shell qui l'a démarré. Lancez donc la première session en arrière-plan d'un tel compte en passant par ccam (`ccam gw --bg …`), pour que le service dispose de la clé.

## Voir aussi

- [Changer de compte](/features/launch)
- [Choisir un compte pour les scripts](/features/pick)
- [Le tableau de bord](/features/dashboard)
