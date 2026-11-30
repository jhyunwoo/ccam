---
title: "Inspecter les extensions"
description: "ccam ext montre les skills, commandes, plugins, serveurs MCP et hooks que charge chaque compte, d'où vient chacun et ce qui est cassé."
updated: 2026-11-29
order: 16
translation: machine
sourceHash: "9f5705204b5f"
---

`ccam ext` répond à la question : « Pourquoi ce skill (ou ce serveur MCP) fonctionne-t-il dans un compte et pas dans l'autre ? » Pour chaque compte, la commande liste les extensions que charge Claude Code et l'origine de chacune : un groupe de partage, le dossier propre au compte ou le projet dans lequel vous vous trouvez. Sous le tableau, elle indique ce qui empêche une extension de se charger comme vous l'attendez. Elle ne modifie rien.

## Utilisation

```sh
ccam ext
ccam ext work
```

`ccam ext` affiche tous les comptes côte à côte, et `ccam ext work` seulement `work` (désigné par son nom ou son numéro) :

```console
$ ccam ext
Skills
          personal   work
  half    account !  -
  review  -          default

Commands
          personal  work
  deploy  default   default

MCP servers
       personal   work
  ctx  default !  default

Hooks (commands per event)
              personal     work
  PreToolUse  1 (default)  1 (default)

This project (/home/me/code/app):
  commands: ship
  MCP servers: fs

Sources: a group name (shared), account (its own folder), local (its own, for this folder only), - (not loaded); (off): installed, not turned on.
! personal: MCP server ctx is defined differently in group default's mcp.json and .claude.json
! personal: half: no SKILL.md, so Claude Code does not load it
```

Chaque cellule indique d'où vient l'élément dans ce compte : le groupe de partage (`default`), `account` s'il se trouve dans le dossier propre au compte, `local` pour un serveur MCP que le compte n'a que pour ce dossier, ou `-` si le compte ne l'a pas. Un plugin installé mais pas activé affiche `(off)` après sa source. `!` signale un élément qui pose problème, avec une explication sous le tableau ; les problèmes qui ne concernent aucun compte, comme des serveurs que seul possède `claude` lancé directement, viennent en dernier, sans nom.

```sh
ccam ext --json
```

`--json` affiche le même rapport pour les scripts (`accounts`, le projet, `problems`) ; `remote` y marque les serveurs MCP que Claude Code joint par le réseau. S'il n'y a aucun compte, le rapport contient `accounts: []`.

## Ce qu'il lit

| Type | Emplacement | Source affichée |
| --- | --- | --- |
| Skills | chaque dossier de `skills/` qui contient un `SKILL.md` | le groupe vers lequel pointe le lien `skills/`, ou `account` |
| Commandes, agents | les fichiers `.md` de `commands/` et `agents/`, ceux des sous-dossiers sous la forme `folder/name` | le groupe, ou `account` |
| Plugins | `plugins/installed_plugins.json`, activés ou désactivés par `enabledPlugins` dans les paramètres du compte et du projet ; un plugin installé pour un seul projet n'apparaît que dans ce projet | le groupe, ou `account` ; `(off)` s'il n'est pas activé |
| Serveurs MCP | le `mcp.json` du groupe (quand MCP est partagé), le `.claude.json` du compte (ses propres serveurs et ceux qu'il n'a que pour ce dossier) et les serveurs de ses plugins, sous la forme `plugin:<plugin>:<server>` | le groupe, `account` ou `local` |
| Hooks | `hooks` dans `settings.json`, comptés par événement | le groupe, ou `account` |
| Ce projet | `.claude/skills`, `.claude/commands`, `.claude/agents`, `.claude/settings.json`, `.claude/settings.local.json` et `.mcp.json` dans le dossier courant | listé une seule fois ; un compte qui n'a pas approuvé le dossier se voit signaler un problème pour les serveurs du `.mcp.json` |

## Les problèmes signalés

- **Liens cassés** : un lien de `skills/`, `commands/` ou `agents/` dont la cible a disparu, ou un dossier partagé (`skills`, `commands`, `agents`, `plugins`) dont le lien mène à un emplacement qui n'existe pas (réparez-le avec `ccam doctor --fix`, qui recrée un dossier de groupe manquant).
- **Un dossier de skill sans `SKILL.md`** : Claude Code l'ignore.
- **Un serveur MCP défini différemment à deux endroits** : dans le `mcp.json` du groupe et dans le `.claude.json` du compte, ou dans l'un des deux et dans le `.mcp.json` du projet. Des définitions identiques aux deux endroits (celles qu'écrit `mcp_strategy = "sync"`) ne posent pas de problème. Pour placer dans le groupe un serveur propre à un compte, utilisez `ccam mcp import <account> <server>`.
- **Un `installed_plugins.json` qui n'est pas du JSON valide**, un plugin que `enabledPlugins` ne nomme pas et un plugin dont le dossier manque.
- **Des serveurs qu'un seul compte charge** : un serveur présent uniquement dans le `.claude.json` de ce compte, que les autres comptes de son groupe ne chargent pas, et un serveur de la portée locale du compte pour ce dossier (ce que crée `claude mcp add` sans `-s user`). Chacun s'accompagne de la commande `ccam mcp import` qui le partage. Les serveurs qu'aucun compte ne charge et qui ne figurent que dans le `~/.claude.json` de `claude` lancé directement s'accompagnent de la commande `ccam migrate --mcp`.
- **Un serveur de projet en attente d'approbation** : le compte n'a pas encore approuvé le dossier ; Claude Code posera donc la question une fois, et d'ici là les serveurs du `.mcp.json` du projet attendent. Le problème indique où les approuver : `"enabledMcpjsonServers"` dans le `settings.json` des comptes du groupe qui partage les paramètres, ou dans celui de ce compte. L'approbation donnée au worktree principal d'un dépôt git vaut aussi pour ses autres worktrees.
- **Connexions et connecteurs** : un serveur MCP qui demande une connexion dans ce compte alors qu'un autre compte y est connecté (une connexion ne vaut que pour un seul compte ; connectez-vous avec `/mcp`), et les connecteurs claude.ai qu'un autre compte a utilisés, mais pas celui-ci.

## Sécurité et cas particuliers

- `ccam ext` ne modifie rien et n'envoie aucune requête réseau. Il lit les noms des serveurs et le nombre de hooks, jamais les valeurs de `env` ni les en-têtes des définitions MCP. Pour vérifier les connexions, il lit les noms des connexions MCP enregistrées avec la connexion de chaque compte (sous macOS, dans le trousseau), jamais les jetons, et seulement pour les comptes qui chargent un serveur qu'un autre compte charge aussi.
- Il montre ce qui se trouve sur le disque. Un serveur bloqué par des paramètres gérés apparaît quand même ; un plugin désactivé dans les paramètres affiche `(off)`.
- Lancez-le dans le dossier du projet pour inclure le dossier `.claude` et le `.mcp.json` de ce projet.

## Voir aussi

- [Partage entre comptes](/features/share)
- [Serveurs MCP partagés](/features/mcp)
- [Vérifier et réparer](/features/doctor)
