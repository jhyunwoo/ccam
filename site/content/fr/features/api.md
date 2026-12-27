---
title: "Comptes à clé d'API"
description: "ccam add --api ajoute un compte à clé d'API (API d'Anthropic ou passerelle) ; ccam lit la clé au lancement, dans une variable ou une commande, sans la stocker."
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

Un compte à clé d'API lance Claude Code avec une clé d'API au lieu d'une connexion à un abonnement Claude. Cette clé peut donner accès à l'API d'Anthropic ou à tout point de terminaison compatible avec le même format Messages, par exemple une passerelle LiteLLM ou OpenRouter. ccam ne stocke pas la clé : il la lit à chaque démarrage du compte, dans une variable d'environnement ou par une commande (celle d'un gestionnaire de mots de passe, par exemple), et ne la transmet qu'à ce processus Claude Code.

## Utilisation

```sh
ccam add api --api --key-from env:ANTHROPIC_KEY_WORK
ccam add gw --api --base-url https://llm.example.com --auth bearer \
  --model claude-sonnet-5-5 --key-from 'command:pass show llm/gateway-key'
ccam add mac --api --key-from 'command:security find-generic-password -s anthropic-api -w'
ccam gw -p "summarise the open issues"
ccam list
```

```console
$ ccam list
   #  Name      Shortcut  Email                   Groups   Last used
*  1  personal  -         me@example.com          default  2h ago
   2  gw        -         (API: llm.example.com)  default  -
```

Comme tout autre compte, un compte à clé d'API rejoint des groupes (par défaut le groupe `default`, qui partage les paramètres, `CLAUDE.md`, les extensions et les serveurs MCP) et fonctionne avec les raccourcis, `ccam folder` et `ccam ext`.

## Options

| Option | Effet | Par défaut |
| --- | --- | --- |
| `--api` | Ajouter un compte à clé d'API au lieu de se connecter | désactivé |
| `--key-from env:NAME` | Lire la clé dans la variable d'environnement `NAME` | |
| `--key-from command:COMMAND` | Exécuter `COMMAND` (avec `sh -c`, ou sous Windows tel que vous l'avez tapé, dans `cmd /d /s /c "…"`, guillemets conservés) et utiliser la première ligne qu'elle affiche | |
| `--base-url <url>` | Le point de terminaison (`ANTHROPIC_BASE_URL`) | L'API d'Anthropic |
| `--auth api-key\|bearer` | Transmettre la clé dans `ANTHROPIC_API_KEY` (`x-api-key`) ou dans `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`, que les passerelles attendent en général) | `api-key` |
| `--model <model>` | Le modèle (`ANTHROPIC_MODEL`) | Le modèle par défaut de Claude Code |

ccam enregistre ces réglages dans `config.toml` :

```toml
[[profile]]
name = 'gw'
slot = 2

[profile.api]
base_url = 'https://llm.example.com'
key_from = 'command:pass show llm/gateway-key'
auth = 'bearer'
model = 'claude-sonnet-5-5'
```

## Fonctionnement

À chaque lancement du compte, après les vérifications habituelles et avant le démarrage de Claude Code :

1. ccam lit la clé : dans l'environnement pour une source `env:` ; pour une source `command:`, en exécutant la commande, qui dispose de 30 secondes au plus. La commande peut demander un mot de passe dans le terminal, où s'affiche aussi sa sortie d'erreur. Une clé vide arrête le lancement avec un message qui indique où la clé était attendue.
2. Il retire toutes les variables héritées qui déterminent comment Claude Code se connecte ou quel fournisseur il utilise :
   - les clés et les jetons : `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`, `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR` ;
   - le point de terminaison : `ANTHROPIC_BASE_URL`, `ANTHROPIC_UNIX_SOCKET`, `ANTHROPIC_MODEL` ;
   - le choix du fournisseur : `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_USE_ANTHROPIC_AWS`, `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`, `CLAUDE_CODE_USE_MANTLE`, `CLAUDE_CODE_USE_GATEWAY`.

   Une clé définie dans votre shell pour un autre usage ne peut donc pas atteindre ce compte, et une connexion par abonnement ne peut pas l'emporter sur sa clé.
3. Il définit `ANTHROPIC_BASE_URL` et `ANTHROPIC_MODEL` si le compte en précise, et place la clé dans `ANTHROPIC_API_KEY` ou `ANTHROPIC_AUTH_TOKEN`.

Les comptes connectés par abonnement gardent, comme avant, l'environnement dont ils héritent. Dans une session interactive, Claude Code peut demander une fois s'il doit utiliser la clé qu'il trouve dans l'environnement.

## Comptes à jeton setup-token

`claude setup-token` affiche un jeton de longue durée pour un abonnement Claude, destiné aux ordinateurs où vous ne pouvez pas vous connecter avec un navigateur. ccam peut lancer un compte avec un tel jeton :

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

Comme pour une clé d'API, ccam ne stocke pas le jeton. Il le lit à chaque lancement et le transmet à ce Claude Code dans `CLAUDE_CODE_OAUTH_TOKEN`, après avoir retiré les mêmes variables héritées.

- Le point de terminaison d'utilisation ne répond pas à un tel jeton. `ccam usage` affiche ce que Claude Code a indiqué dans la ligne d'état ou à une limite, et `usage not known yet` jusque-là.
- Les choix automatiques ne prennent le compte que si son utilisation sur 5 heures est connue, et seulement avec `--cross-org` ou `cross_org = true`, car ccam ne peut pas savoir à qui appartient l'abonnement du jeton. `auto_switch` ne déplace jamais une session vers ce compte ni depuis lui.

## Sécurité et cas particuliers

- ccam n'écrit jamais la clé dans `config.toml`, dans un cache ni dans un journal, et `ccam --dry-run gw` ne la lit pas : une simulation n'exécute pas de source `command:`. Elle affiche à la place le point de terminaison, le modèle et l'origine de la clé :

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  Chaque variable héritée que le lancement retire apparaît au début sous la forme `env -u <name>`. Avec une source `env:` dont la variable est vide, la simulation échoue, comme le ferait le lancement.
- `ccam add --api` vérifie tout de suite une source `env:` et vous avertit si la variable est vide ; une source `command:` ne s'exécute qu'au lancement.
- `ccam login` et `ccam logout` refusent un compte à clé d'API, qui n'a pas de connexion. `ccam doctor` affiche son point de terminaison et la source de sa clé, et avertit quand une variable `env:` est vide.
- Pour ce compte, `ccam usage` affiche `no limits (API)`. `ccam next --auto`, `--fallback` et `ccam pick` ne choisissent que parmi les comptes par abonnement, car une clé d'API n'a ni limite sur 5 heures ni limite hebdomadaire à comparer.
- Un `settings.json` partagé qui contient un bloc `env` ou `apiKeyHelper` s'applique à tous les comptes du groupe, comptes à clé d'API compris. Gardez la configuration du fournisseur hors des paramètres partagés, ou placez le compte à clé d'API dans un groupe sans `settings`.
- Une clé ou un jeton reste attaché à son compte : quand vous lancez un autre compte depuis une session de celui-ci, ccam ne le transmet pas.

## Voir aussi

- [Ajouter des comptes](/features/accounts)
- [Changer de compte](/features/launch)
- [Référence des commandes](/docs/commands)
