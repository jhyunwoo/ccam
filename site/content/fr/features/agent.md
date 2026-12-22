---
title: "Sous-agents sur d'autres comptes"
description: "ccam agent confie une partie d'une tâche Claude Code à un autre de vos comptes et renvoie la réponse de Claude : une longue tâche puise dans plusieurs comptes."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "9e994d2f3275"
---

Les sous-agents de Claude Code tournent avec le compte de la session qui les lance : ils consomment donc l'utilisation de ce compte. `ccam agent "<task>"` exécute une tâche avec `claude -p`, dans le même dossier mais avec un autre de vos comptes, puis affiche la dernière réponse de Claude. Appelé depuis une session Claude Code, il se comporte comme un sous-agent qui consomme l'utilisation d'un autre compte : une longue tâche peut ainsi se poursuivre au-delà du moment où le compte de la session aurait épuisé son utilisation. Dans [herdr ou l'application Herdr](/guides/herdr), il peut à la place tourner dans un volet ou un terminal à part, où vous le regardez travailler et répondez à ses demandes de permission ([Dans herdr](#in-herdr)).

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

Codes de sortie : celui de claude (`0` quand l'agent a terminé), `75` (`EX_TEMPFAIL`) quand aucun compte autre que l'appelant n'a de marge (avec `--pane`, quand aucun compte du tout n'en a), `1` pour les autres erreurs, comme un agent qui tente d'en lancer un autre.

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
- `--strategy headroom|expiring|expiring-weekly|balance` : la [règle de choix](/docs/account-selection#choosing-by-usage). Sans cette option, c'est `auto_strategy` qui s'applique, ou à défaut `headroom`.
- `--cross-org` : s'exécuter aussi avec des comptes d'autres organisations. Sans cette option, c'est `cross_org` qui décide, et ce réglage reste désactivé tant que vous ne le définissez pas.
- `--wait[=<duration>]` : quand aucun compte n'a de marge, attendre la réinitialisation du premier au lieu de quitter avec le code 75, au plus 5 heures ou la durée indiquée après `=`, comme à la deuxième ligne.

### Prévisualiser le choix

```sh
ccam --dry-run agent "…"
```

`--dry-run` affiche le compte que ccam choisirait et la commande qu'il exécuterait, sans l'exécuter.

### Exécuter tout un plan sur d'autres comptes

Le skill `/ccam:agent-driven-development` du plugin ccam exécute un plan d'implémentation comme le fait le développement piloté par sous-agents de superpowers : un implémenteur par tâche, une revue après chaque tâche et une revue d'ensemble à la fin. La différence, c'est que chacun d'eux est lancé avec `ccam agent`, si bien que l'utilisation du plan se répartit sur vos autres comptes au lieu de peser sur celui de la session. Pour corriger ce qu'une revue relève, il relance le même agent avec `--resume`, et l'agent garde sa conversation. Quand aucun compte n'a de marge (code de sortie 75), il confie ce travail-là au sous-agent propre à la session. Installez le plugin comme décrit dans [Plugin Claude Code](/docs/install#claude-code-plugin), ou [mettez-le à jour](/docs/skills#3-update-or-remove) si vous l'avez déjà.

### Suivre les agents

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

`ccam agent --list` montre les agents des dernières 24 heures, ainsi que tout agent encore en cours quelle que soit son ancienneté, du plus récent au plus ancien : le compte, l'état, l'heure de lancement et la tâche, c'est-à-dire la première ligne de la tâche que vous avez donnée, coupée à 80 caractères.

```console
$ ccam agent --list
Account  State               Started  Task
work     running pane w1:p4  3m ago   Task 4: add the --list flag to ccam agent
work     running             8m ago   Review task 3: spec compliance and code quality
side     moved               12m ago  Review task 3: spec compliance and code quality → work
side     done                42m ago  Task 3: record the title and the caller session
work     failed              1h ago   Task 2: print the agent state in a table
```

Les états sont les suivants :

- `starting` : un agent lancé avec `--pane` ouvre son Claude Code dans le volet et n'a pas encore pris la tâche en charge.
- `running` : l'agent travaille. Un agent dans un volet herdr ou dans un terminal de l'application Herdr affiche `pane <id>` après l'état, comme la première ligne ci-dessus.
- `waiting` : son compte a atteint la limite d'utilisation et aucun autre n'a de marge ; il attend la réinitialisation de l'un d'eux (`--wait`).
- `done` : il a terminé.
- `failed` : il s'est arrêté sur une erreur, ou il ne restait aucun compte pour continuer.
- `moved` : son compte a atteint la limite d'utilisation et la conversation a continué avec un autre compte. La colonne de la tâche se termine par `→ <account>`, et l'exécution qui continue est une ligne à part, comme la deuxième ligne `work` ci-dessus.
- `stopped` : l'exécution a été interrompue, ou son `ccam agent` a été tué.

`--session <id>` limite la liste aux agents lancés par cette session Claude Code, quelle que soit leur ancienneté, et peut être répétée ; `$CLAUDE_CODE_SESSION_ID` est l'identifiant de la session qui exécute la commande. Sans agent, la commande affiche `No agents for this session.`, et sans `--session`, `No agents in the last 24 hours.` `--json` affiche une liste d'objets (`[]` s'il n'y en a aucun) avec les clés `session_id`, `account`, `caller`, `caller_session`, `title`, `cwd`, `state`, `moved_to`, `follows`, `pane`, `started_at` et `ended_at` (vide tant que l'agent tourne ou attend, ou s'il a été tué). `follows` est l'identifiant de session de l'exécution que celle-ci poursuit : celle dont elle a pris la suite à une limite d'utilisation, ou celle que `--resume` a désignée ; il est vide pour une première exécution. `pane` est le volet herdr, ou le terminal de l'application Herdr, d'un agent lancé avec `--pane`, et vide pour tous les autres :

```json
[
  {
    "session_id": "7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f",
    "account": "work",
    "caller": "main",
    "caller_session": "c0ffee00-1111-4222-8333-444455556666",
    "title": "Task 4: add the --list flag to ccam agent",
    "cwd": "/home/me/project",
    "state": "running",
    "moved_to": "",
    "follows": "",
    "pane": "",
    "started_at": "2026-12-05T00:27:10Z",
    "ended_at": ""
  }
]
```

Dans Claude Code, le plugin `ccam-agents` montre cette liste pour cette session dans un volet à côté de la conversation, sous forme d'arbre avec les sous-agents propres à Claude Code et avec chaque exécution qui en poursuit une autre placée sous elle, et le nombre d'agents en cours dans la ligne d'état ; voir [Volet des agents](/docs/install#agents-pane).

## Dans herdr

[herdr](https://github.com/ogulcancelik/herdr) est un multiplexeur de terminal pour agents de code, et l'application Herdr est une application de bureau pour les faire tourner ([Utiliser herdr et l'application Herdr avec ccam](/guides/herdr)). Depuis une session Claude Code dans un volet herdr ou dans un terminal de l'application Herdr, `--pane` lance l'agent comme un Claude Code interactif dans un nouveau volet à côté du vôtre (dans l'application Herdr, un terminal auxiliaire sous votre session) : vous le regardez travailler et vous répondez à ses demandes de permission :

```sh
ccam agent --pane "review the parser change; reply with what is wrong"
ccam agent --pane --json < task.md
```

Le volet s'ouvre sans prendre le focus, et la barre latérale de herdr le nomme `claude · <account> · agent` ; le [plugin ccam-herdr](/guides/herdr) n'est pas nécessaire pour cela. Les autres agents de la même session s'empilent sous le volet d'agent ouvert le plus récent, donc votre propre volet ne rétrécit qu'une fois. Dans l'application Herdr, la barre latérale montre l'agent comme une ligne auxiliaire nommée d'après son compte, et vous cliquez sur la ligne pour le regarder travailler. Les lignes de stderr indiquent le volet :

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as side in herdr pane w1:p4; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in pane w1:p4 is waiting for you
The change drops the last token of every line …
ccam: agent finished as side; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

La deuxième ligne apparaît quand l'agent s'arrête sur une demande de permission, et la troisième est la dernière réponse de l'agent. Dans l'application Herdr, les deux premières lignes nomment le terminal au lieu du volet.

- **Le compte.** ccam le choisit comme le fait [`ccam pick`](/features/pick), avec les mêmes options que ci-dessus, et le compte de la session appelante est lui aussi candidat. Quand c'est lui, stderr affiche `(this session's account)`. Les autres dossiers connectés au même compte Claude restent écartés, tout comme les autres organisations, sauf avec `--cross-org`. Sans `--pane`, `ccam agent` ne tourne toujours jamais avec le compte qui l'a appelé. L'agent reçoit le mode de permission et le niveau d'effort de la session appelante, rien de plus, comme [ci-dessous](#how-it-works).
- **Les demandes de permission.** Vous y répondez dans le volet. Quand l'agent s'arrête sur l'une d'elles, herdr affiche la notification `ccam: agent on <account> needs you`, et ccam affiche `ccam: the agent in pane <pane> is waiting for you`. L'application Herdr signale l'onglet du terminal comme ayant besoin de vous, au lieu d'afficher une notification. Le Claude Code qui a appelé l'agent ne répond pas à votre place.
- **Les questions sur la tâche.** L'agent tourne sans l'outil AskUserQuestion : il écrit donc une telle question dans sa réponse, qui revient à la session appelante comme résultat. Cette session répond avec `--resume`.
- **La fin.** ccam attend la fin du tour de l'agent, puis termine le Claude Code de l'agent ; appuyer sur Échap dans le volet pour interrompre l'agent n'est pas une fin, donc ccam continue d'attendre sa réponse suivante. Le volet reste ouvert et montre une ligne de ccam sur la façon dont l'agent s'est terminé, puis la dernière réponse de l'agent. La sortie est la même que sans `--pane`, et `--json` ajoute le volet : `{account, session_id, result, is_error, accounts, pane}`. Dans l'application Herdr, ccam supprime le terminal une fois que l'agent a répondu ou a continué avec un autre compte à une limite d'utilisation, et le laisse après une exécution échouée ou arrêtée, pour que vous puissiez lire dans le terminal ce qui s'est passé.
- **Donner une suite.** `ccam agent --pane --resume <id> "<follow-up>"` rouvre la conversation dans le même volet quand ce volet est encore ouvert et que son shell est à l'invite. Si vous avez fermé le volet, ou si vous y avez lancé un autre programme, ccam ouvre à la place un nouveau volet. ccam ne ferme pas un volet herdr quand l'agent se termine. Fermez-en un avec `herdr pane close <pane>` quand vous n'en avez plus besoin ; ccam ne s'occupe que des volets qu'il a ouverts. L'application Herdr ouvre toujours un nouveau terminal pour une suite.
- **À une limite d'utilisation,** la conversation continue avec un autre compte, comme sans `--pane` : dans le même volet une fois que son shell est revenu à l'invite, sinon dans un nouveau volet (toujours un nouveau terminal dans l'application Herdr). Quand `--wait` a attendu la réinitialisation d'un compte, elle continue toujours dans un nouveau volet, car vous avez pu utiliser l'ancien entre-temps.
- **Quand le volet ne peut pas lancer ccam (herdr).** ccam démarre l'agent en tapant une courte commande `ccam` dans le shell du volet : `ccam` doit donc se trouver dans le `PATH` de ce shell. Si le volet ne lance pas ccam, ccam ferme le volet qu'il a ouvert pour cette exécution (un volet que `--resume` a réutilisé reste ouvert), en donne la raison sur stderr et exécute la tâche en arrière-plan à la place. Si ccam a démarré dans le volet mais que herdr ne reconnaît pas le Claude Code de l'agent, ccam l'arrête, ferme le volet et quitte avec le code `1`. Si ccam a échoué dans le volet avant l'exécution de Claude Code, par exemple parce que `claude` est introuvable, le volet reste ouvert avec cette erreur, et ccam quitte avec le code `1`. L'application Herdr démarre ccam par son chemin complet, sans shell : ccam n'a donc besoin d'être dans aucun PATH. Ses échecs se terminent de la même façon : le terminal qui n'a pas lancé ccam est supprimé et la tâche s'exécute en arrière-plan, et un terminal où ccam ou Claude Code a échoué reste pour que vous le lisiez.
- **Hors de herdr et sous Windows.** `--pane` hors d'un volet herdr et d'un terminal de l'application Herdr quitte avec le code `2`. Sous Windows, il exécute l'agent en arrière-plan et le dit sur stderr, car un Claude Code ne s'y termine qu'en le tuant.

Avec le [plugin ccam](/docs/install#claude-code-plugin) installé, son skill et `/ccam:agent-driven-development` ajoutent `--pane` aux agents qu'ils lancent chaque fois que Claude Code tourne dans herdr ou dans l'application Herdr, et ferment les volets herdr qu'ils ont ouverts une fois qu'ils n'en ont plus besoin (ccam supprime lui-même un terminal de l'application Herdr). Si vous avez déjà le plugin, [mettez-le à jour](/docs/skills#3-update-or-remove).

## Fonctionnement

1. **L'appelant est mis à l'écart.** Le compte depuis lequel `ccam agent` est appelé (celui de la session lancée par ccam, sinon celui du dossier que désigne `CLAUDE_CONFIG_DIR`, sinon celui que lance ce dossier) n'exécute jamais l'agent, sauf avec [`--pane`](#in-herdr), pas plus qu'un autre dossier connecté au même compte Claude, qui en partage les limites. L'agent reste dans l'[organisation](/docs/account-selection#staying-in-one-organization) de l'appelant, sauf si `--cross-org` en décide autrement.
2. **Le choix se fait comme avec `ccam pick`.** L'utilisation est consultée comme le fait [`ccam pick`](/features/pick), et des agents lancés à moins de 2 minutes d'intervalle reçoivent des comptes différents tant qu'assez de comptes ont de la marge.
3. **L'agent a les permissions de la session, jamais plus.** Dans `claude -p`, personne n'est là pour autoriser un outil : l'agent reçoit donc le mode de permission et le niveau d'effort de la session qui l'a appelé. Lancé depuis un terminal, il suit le mode par défaut de Claude Code et les règles de permission de vos paramètres. `ccam agent` n'a aucune option qui accorde davantage.
4. **Si une limite d'utilisation est atteinte, la conversation change de compte.** Quand le compte de l'agent atteint sa limite, ccam enregistre la limite comme le ferait le [hook du plugin](/features/usage#the-limit-record) et poursuit la même conversation avec le compte qui a le plus de marge : Claude Code l'y copie (`--resume <file> --fork-session`), avec comme premier message « Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete. » Chaque compte n'est essayé qu'une fois.
5. **Chaque conversation d'agent est enregistrée** dans `~/.local/state/ccam/agent/<session id>.json` (30 jours) : le compte, le dossier, le titre de la tâche, le compte et la session Claude Code qui l'ont appelé, son état, la session qu'il poursuit (`follows`, quand il prend la suite d'une autre exécution), le volet herdr ou le terminal de l'application Herdr dans lequel il tourne (`--pane`), et ses heures de début et de fin. Tant que l'agent tourne, son `ccam agent` tient un fichier de verrou, `<session id>.lock`, à côté de l'enregistrement ; c'est ainsi que `--list` distingue un agent en cours d'un agent tué, sans lire la sortie de l'agent. `--resume <id>` poursuit la conversation dans son dossier, avec le compte qui l'a exécutée s'il a encore de la marge, sinon avec un autre. [`ccam next --continue`](/features/next) laisse de côté les conversations d'agents : il continue donc de reprendre les vôtres.

## Sécurité et cas particuliers

- Un agent ne peut pas lancer ses propres agents : ccam le marque avec `CCAM_AGENT=1`, et `ccam agent` refuse de s'exécuter dans ce contexte.
- Arrêter `ccam agent` (Ctrl+C, un signal, ou Claude Code qui interrompt la commande) arrête aussi l'agent. Avec `--pane`, cela termine le Claude Code de l'agent et laisse son volet ou son terminal ouvert.
- L'agent ne voit pas la conversation qui l'a appelé, seulement sa tâche.
- Des agents qui modifient les mêmes fichiers en même temps écrasent le travail les uns des autres. Donnez à chacun sa propre partie de la tâche, ou son propre worktree git.
- Quand la session appelante passe à un autre compte ([`auto_switch`](/features/auto-switch)), les agents qu'elle a lancés s'arrêtent avec elle. Leurs conversations restent : `--resume <id>` les poursuit.
- `agent` est un nom de commande : aucun nouveau compte ne peut donc s'appeler `agent`, mais un compte existant de ce nom se lance encore avec `ccam run agent`.

## Voir aussi

- [Comment ccam choisit un compte](/docs/account-selection)
- [Choisir un compte pour les scripts](/features/pick)
- [Continuer quand la limite est atteinte](/features/next)
- [Sessions en arrière-plan de tous les comptes](/features/agents)
