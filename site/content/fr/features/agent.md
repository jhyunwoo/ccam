---
title: "Sous-agents sur d'autres comptes"
description: "ccam agent confie une partie d'une tâche Claude Code à un autre de vos comptes et renvoie la réponse de Claude : une longue tâche puise dans plusieurs comptes."
updated: 2026-11-30
order: 6
translation: machine
sourceHash: "889c7793c9ba"
---

Les sous-agents de Claude Code tournent avec le compte de la session qui les lance : ils consomment donc l'utilisation de ce compte. `ccam agent "<task>"` exécute une tâche avec `claude -p`, dans le même dossier mais avec un autre de vos comptes, puis affiche la dernière réponse de Claude. Appelé depuis une session Claude Code, il se comporte comme un sous-agent qui consomme l'utilisation d'un autre compte : une longue tâche peut ainsi se poursuivre au-delà du moment où le compte de la session aurait épuisé son utilisation.

## Utilisation

Claude Code le lance avec son outil Bash. Si le [plugin ccam](/docs/install#claude-code-plugin) est installé, il suffit de le demander avec vos mots, par exemple « utilise mes autres comptes pour certaines parties de cette tâche », ou de l'écrire dans votre CLAUDE.md. Le skill du plugin indique à Claude Code de lancer chaque agent en arrière-plan, de rédiger une tâche qui se suffit à elle-même, et de donner aux agents qui modifient des fichiers leur propre partie du travail ou leur propre worktree git.

### Confier une tâche à un agent

```sh
ccam agent "find why TestParse fails and fix it; reply with what you changed"
ccam agent --json < task.md
```

`ccam agent "<task>"` exécute la tâche avec `claude -p` dans ce dossier, avec un autre compte, et attend qu'elle se termine. Les mots qui suivent les options forment une seule tâche ; s'il n'y en a aucun, ccam lit la tâche sur l'entrée standard, comme à la deuxième ligne. La dernière réponse de Claude va sur la sortie standard, et les lignes qui commencent par `ccam:` vont sur la sortie d'erreur standard ; elles nomment le compte et la session :

```console
$ ccam agent "summarize what internal/usage does"
ccam: agent runs as work (12% of its 5 hours used); session 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
internal/usage looks up the 5-hour and weekly usage of every account …
ccam: agent finished as work; follow up with: ccam agent --resume 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

`--json` affiche plutôt `{account, session_id, result, is_error, accounts}`, où `accounts` liste tous les comptes avec lesquels la tâche s'est exécutée.

Codes de sortie : celui de claude (`0` quand l'agent a terminé), `75` (`EX_TEMPFAIL`) quand aucun compte autre que l'appelant n'a de marge, `1` pour les autres erreurs, comme un agent qui tente d'en lancer un autre.

**Sièges Team et Enterprise.** `ccam agent` choisit le compte de lui-même. Au sein d'une même organisation Claude Team ou Enterprise, il exécute la tâche sur un autre siège, ce qui peut enfreindre les conditions d'Anthropic. Lisez la [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) et renseignez-vous auprès de votre organisation et d'Anthropic avant de vous y fier.

### Choisir le modèle

```sh
ccam agent --model opus -- "-v breaks the parser: find out why"
```

`--model` définit le modèle de l'agent, et la fenêtre hebdomadaire de ce modèle compte alors aussi dans le choix du compte. Sans cette option, l'agent utilise le modèle par défaut du compte. Placez la tâche après `--` si elle commence par `-`, pour que ccam ne la prenne pas pour une option.

### Donner une suite

```sh
ccam agent --resume 7f3c9a2e-… "now add a test for it"
```

`--resume <id>` poursuit la conversation d'un agent précédent avec une tâche de suivi. L'identifiant est celui de la session nommée sur la première et la dernière ligne `ccam:` de l'agent. ccam exécute la suite dans le dossier où l'agent a tourné, avec le compte qui l'a exécuté s'il a encore de la marge, sinon avec un autre ([Fonctionnement](#how-it-works), étape 5).

### Changer le compte qui l'exécute

```sh
ccam agent --strategy expiring "…"
ccam agent --wait=1h "…"
```

`ccam agent` choisit le compte comme [`ccam pick`](/features/pick) et accepte les mêmes options :

- `--max-usage <1-100>` : les comptes sous ce niveau d'utilisation passent en premier. Sans cette option, c'est `auto_max_usage` qui s'applique, ou à défaut 100.
- `--strategy headroom|expiring|balance` : la [règle de choix](/docs/account-selection#choosing-by-usage). Sans cette option, c'est `auto_strategy` qui s'applique, ou à défaut `headroom`.
- `--cross-org` : s'exécuter aussi avec des comptes d'autres organisations. Sans cette option, c'est `cross_org` qui décide, et ce réglage reste désactivé tant que vous ne le définissez pas.
- `--wait[=<duration>]` : quand aucun compte n'a de marge, attendre la réinitialisation du premier au lieu de quitter avec le code 75, au plus 5 heures ou la durée indiquée après `=`, comme à la deuxième ligne.

### Prévisualiser le choix

```sh
ccam --dry-run agent "…"
```

`--dry-run` affiche le compte que ccam choisirait et la commande qu'il exécuterait, sans l'exécuter.

## Fonctionnement

1. **L'appelant est mis à l'écart.** Le compte depuis lequel `ccam agent` est appelé (celui de la session lancée par ccam, sinon celui du dossier que désigne `CLAUDE_CONFIG_DIR`, sinon celui que lance ce dossier) n'exécute jamais l'agent, pas plus qu'un autre dossier connecté au même compte Claude, qui en partage les limites. L'agent reste dans l'[organisation](/docs/account-selection#staying-in-one-organization) de l'appelant, sauf si `--cross-org` en décide autrement.
2. **Le choix se fait comme avec `ccam pick`.** L'utilisation est consultée comme le fait [`ccam pick`](/features/pick), et des agents lancés à moins de 2 minutes d'intervalle reçoivent des comptes différents tant qu'assez de comptes ont de la marge.
3. **L'agent a les permissions de la session, jamais plus.** Dans `claude -p`, personne n'est là pour autoriser un outil : l'agent reçoit donc le mode de permission et le niveau d'effort de la session qui l'a appelé. Lancé depuis un terminal, il suit le mode par défaut de Claude Code et les règles de permission de vos paramètres. `ccam agent` n'a aucune option qui accorde davantage.
4. **Si une limite d'utilisation est atteinte, la conversation change de compte.** Quand le compte de l'agent atteint sa limite, ccam enregistre la limite comme le ferait le [hook du plugin](/features/usage#the-limit-record) et poursuit la même conversation avec le compte qui a le plus de marge : Claude Code l'y copie (`--resume <file> --fork-session`), avec comme premier message « Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete. » Chaque compte n'est essayé qu'une fois.
5. **Chaque conversation d'agent est enregistrée** dans `~/.local/state/ccam/agent/<session id>.json` (30 jours). `--resume <id>` la poursuit dans son dossier, avec le compte qui l'a exécutée s'il a encore de la marge, sinon avec un autre. [`ccam next --continue`](/features/next) laisse de côté les conversations d'agents : il continue donc de reprendre les vôtres.

## Sécurité et cas particuliers

- Un agent ne peut pas lancer ses propres agents : ccam le marque avec `CCAM_AGENT=1`, et `ccam agent` refuse de s'exécuter dans ce contexte.
- Arrêter `ccam agent` (Ctrl+C, un signal, ou Claude Code qui interrompt la commande) arrête aussi l'agent.
- L'agent ne voit pas la conversation qui l'a appelé, seulement sa tâche.
- Des agents qui modifient les mêmes fichiers en même temps écrasent le travail les uns des autres. Donnez à chacun sa propre partie de la tâche, ou son propre worktree git.
- Quand la session appelante passe à un autre compte ([`auto_switch`](/features/auto-switch)), les agents qu'elle a lancés s'arrêtent avec elle. Leurs conversations restent : `--resume <id>` les poursuit.
- `agent` est un nom de commande : aucun nouveau compte ne peut donc s'appeler `agent`, mais un compte existant de ce nom se lance encore avec `ccam run agent`.

## Voir aussi

- [Comment ccam choisit un compte](/docs/account-selection)
- [Choisir un compte pour les scripts](/features/pick)
- [Continuer quand la limite est atteinte](/features/next)
- [Sessions en arrière-plan de tous les comptes](/features/agents)
