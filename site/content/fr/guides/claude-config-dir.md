---
title: "CLAUDE_CONFIG_DIR expliqué"
description: "Ce que fait CLAUDE_CONFIG_DIR dans Claude Code, ce que contient le dossier, où macOS garde la connexion et quels fichiers les comptes peuvent partager."
updated: 2026-11-29
order: 4
translation: machine
sourceHash: "e6982b4bbd14"
---

`CLAUDE_CONFIG_DIR` indique à Claude Code quel dossier utiliser à la place de `~/.claude`. Tout ce qui est propre au compte s'y trouve : la connexion, les paramètres, les serveurs MCP, les plugins et l'historique des conversations. Faites pointer la variable vers des dossiers différents, et vous obtenez des comptes séparés.

```sh
CLAUDE_CONFIG_DIR=~/.claude-work claude
```

## CLAUDE_CONFIG_DIR est-il officiellement pris en charge ?

Oui. Claude Code le range parmi ses [variables d'environnement](https://code.claude.com/docs/en/env-vars) comme le moyen de remplacer le dossier de configuration, « pratique pour utiliser plusieurs comptes côte à côte », et son [guide d'authentification](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts) s'en sert pour se connecter avec plusieurs comptes. Vous pouvez le définir dans votre shell ou dans les paramètres utilisateur, mais pas dans ceux d'un projet.

## Que contient le dossier ?

Vérifié avec Claude Code 2.1.309 :

| Chemin | Contenu | Partageable |
| --- | --- | --- |
| `.credentials.json` | Jetons de connexion (Linux, Windows), jetons OAuth des serveurs MCP | Non |
| `.claude.json` | Informations du compte, serveurs MCP utilisateur, état de chaque projet | Non (les serveurs MCP se partagent à part) |
| `settings.json` | Permissions, hooks, modèle, ligne d'état, plugins | Oui |
| `CLAUDE.md` | Instructions globales | Oui |
| `agents/`, `commands/`, `skills/`, `plugins/` | Extensions | Oui |
| `projects/` | Conversations sous forme de fichiers `.jsonl`, mémoire de chaque projet | Oui |
| `history.jsonl` | Historique des prompts | Oui |
| `sessions/`, `shell-snapshots/`, `cache/` et autres | État d'exécution | Non |

## Quels sont les pièges courants ?

**Sans `CLAUDE_CONFIG_DIR`, `.claude.json` ne se trouve pas dans `~/.claude`.** Claude Code le range alors dans `~/.claude.json`, à côté du dossier. Si vous vous mettez à utiliser `CLAUDE_CONFIG_DIR=~/.claude`, Claude Code cherche plutôt `~/.claude/.claude.json` et ne trouve pas votre compte. `ccam import` règle ce problème en créant un lien entre les deux. Si `~/.claude` contient déjà son propre `.claude.json`, issu d'une exécution précédente avec `CLAUDE_CONFIG_DIR=~/.claude`, ccam laisse les deux fichiers en place et vous le signale, car vous seul savez lequel est le bon.

**Sous macOS, la connexion se trouve dans le trousseau, pas dans le dossier.** Claude Code l'enregistre sous le nom `Claude Code-credentials`. Quand `CLAUDE_CONFIG_DIR` est défini, ce nom se termine en plus par `-` suivi des 8 premiers chiffres hexadécimaux de l'empreinte SHA-256 du chemin du dossier. Le nom de compte de l'élément du trousseau est `$USER`. Chaque dossier a donc sa propre entrée dans le trousseau, et un dossier déplacé ou renommé perd sa connexion : c'est pourquoi `ccam rename` garde le nom du dossier sous macOS. Si le trousseau refuse l'écriture, Claude Code se rabat sur un fichier `.credentials.json` dans le dossier, comme l'explique [sa documentation](https://code.claude.com/docs/en/authentication#credential-management).

**Toutes les connexions ne sont pas stockées dans le dossier.** Une connexion Claude Console sans clé d'API est enregistrée en dehors : des dossiers séparés ne suffisent donc pas à tenir deux connexions de ce type à l'écart l'une de l'autre. Les connexions claude.ai et les clés d'API, elles, sont conservées dossier par dossier.

## Où se trouve le dossier sous Windows ?

Par défaut, c'est `%USERPROFILE%\.claude`. La connexion se trouve dans le fichier `.credentials.json` qu'il contient ou, si Claude Code est configuré pour s'en servir, dans le Gestionnaire d'identification de Windows, sous un nom dérivé du chemin du dossier, comme sous macOS. Pour chaque compte supplémentaire, faites pointer `CLAUDE_CONFIG_DIR` vers un autre dossier, de la même façon que sous Linux et macOS.

## Les dossiers peuvent-ils partager des fichiers ?

Les liens symboliques fonctionnent : Claude Code lit et écrit dans un `settings.json` ou un dossier `projects/` remplacé par un lien, et conserve ce lien. Les serveurs MCP font exception, car ils partagent `.claude.json` avec la connexion ; transmettez-les plutôt avec `--mcp-config`.

ccam repose exactement sur ces règles. Pour savoir comment il crée les liens entre les dossiers, consultez la page sur le [partage](/features/share) ; pour une vue d'ensemble, lisez [le guide sur l'utilisation de plusieurs comptes](/guides/multiple-claude-code-accounts).
