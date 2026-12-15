---
title: "Continuer quand la limite est atteinte"
description: "Quand un compte atteint sa limite, ccam next --continue passe la conversation à un autre compte, /ccam:switch la transmet et --fallback relance les tâches -p."
updated: 2026-12-15
order: 4
translation: machine
sourceHash: "35e434494015"
---

Quand une limite d'utilisation arrête Claude Code, vous pouvez attendre la réinitialisation ou continuer tout de suite avec un autre de vos comptes. ccam vous propose quatre façons de poursuivre :

- `ccam next --continue` ouvre la dernière conversation de ce dossier avec un autre compte, que les deux comptes partagent l'historique ou non ([voir plus bas](#continue)). `ccam next` seul ouvre une nouvelle session avec le compte suivant.
- Dans Claude Code, le [plugin ccam](#inside-claude-code) vous prévient quand une limite arrête une session, et `/ccam:switch` passe la conversation à un autre compte.
- Si le [changement automatique de compte](/features/auto-switch) est activé (Linux et macOS), ccam déplace de lui-même une session interactive que Claude Code arrête à sa limite.
- Pour les scripts qui exécutent `claude -p`, `ccam --fallback` relance la commande avec un autre compte ([voir plus bas](#run-again-at-the-limit)).

## Utilisation

### Passer au compte suivant

```sh
ccam next
```

`ccam next` lance une nouvelle session Claude Code avec le compte suivant, c'est-à-dire le compte connecté qui vient après le dernier utilisé, dans l'ordre des numéros ou, avec `use_priority = true`, par ordre de [priorité](/docs/account-selection#priority). ccam affiche le changement sous la forme `→ <from> → <to>` sur la sortie d'erreur standard, puis lance Claude Code avec le nouveau compte, comme le fait `ccam <name>`. `<from>` est le compte utilisé en dernier ou, avec `--continue`, le compte auquel appartient la conversation.

**Sièges Team et Enterprise.** La sélection automatique de compte (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, la touche `n` du tableau de bord et, si vous l'activez, [`auto_switch`](/features/auto-switch)) passe aussi d'un siège à l'autre au sein d'une même organisation Claude Team ou Enterprise, ce qui peut enfreindre les conditions d'Anthropic. Lisez la [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) et renseignez-vous auprès de votre organisation et d'Anthropic avant de vous y fier.

### Choisir le compte qui a le plus de marge

```sh
ccam next --auto
ccam next --auto --max-usage 80
ccam next --auto --strategy balance
```

`--auto` consulte l'utilisation de tous les comptes en même temps, comme `ccam usage`, et choisit le compte connecté qui a le plus de marge, en écartant les comptes à 100 % ([comment](/docs/account-selection#choosing-by-usage)). La ligne `→` donne alors la raison du choix. Deux options changent la manière de classer les comptes :

- `--max-usage <1-100>` : les comptes sous ce niveau d'utilisation passent en premier, et les autres seulement si aucun n'est en dessous. Sans cette option, c'est `auto_max_usage` de `config.toml` qui s'applique, ou à défaut 100.
- `--strategy headroom|expiring|expiring-weekly|balance` : `headroom` prend le compte à l'utilisation hebdomadaire la plus faible parmi ceux situés à 3 points au plus de l'utilisation sur 5 heures la plus basse, `expiring` le compte dont la fenêtre de 5 heures se réinitialise en premier, `expiring-weekly` le compte dont la semaine se réinitialise en premier, et `balance` celui à qui il reste le plus de quota hebdomadaire par jour ([stratégies](/docs/account-selection#choosing-by-usage)). Sans cette option, c'est `auto_strategy` qui s'applique, ou à défaut `headroom`.

```sh
ccam next --auto --cross-org
ccam next --auto --wait
```

- `--cross-org` : choisir aussi des comptes d'une autre organisation. Sans cette option, ccam reste dans l'organisation du compte que vous quittez, sauf si `cross_org = true` ([organisations](/docs/account-selection#staying-in-one-organization)).
- `--wait[=<duration>]` : quand aucun compte n'a de marge, attendre la réinitialisation du premier au lieu de quitter avec le code 75. ccam attend au plus 5 heures, ou la durée que vous indiquez (`--wait=2h`). La valeur se place après `=` : `--wait 2h` est refusé avec l'indication `--wait takes its value after '=': --wait=2h` ([détails](/docs/account-selection#when-no-account-has-room)).

Ces quatre options ne fonctionnent qu'avec `--auto`.

### Poursuivre la conversation

```sh
ccam next --continue
ccam next -c --auto
ccam next -c --brief
```

`--continue` (`-c`) ouvre la dernière conversation de ce dossier sur le nouveau compte, au lieu d'une nouvelle session, que les deux comptes partagent l'historique ou non. Avec `--auto`, la conversation part vers le compte qui a le plus de marge. La section [`--continue`](#continue) ci-dessous explique comment ccam trouve la conversation et la transfère.

`--brief` ne fonctionne qu'avec `--continue`. Au lieu de reprendre toute la conversation, le nouveau compte en démarre une nouvelle à partir d'un résumé de la précédente rédigé par ccam : il n'a donc pas à relire toute la conversation ([`--brief`](#brief)).

### Transmettre des options à Claude Code

```sh
ccam next -c --auto --dsp
ccam next -c --auto -- --model opus
```

`--dsp` démarre Claude Code avec `--dangerously-skip-permissions`, comme si vous aviez donné cette option après `--`. Contrairement à `ccam <name>`, qui transmet tout ce qui suit le nom, `ccam next` lit lui-même ses arguments. Les autres options propres à Claude Code, comme `--model`, se placent donc après `--`, et ccam les transmet telles quelles à `claude` ; avec `--continue`, les arguments `--resume` viennent avant elles. Sans le `--`, ccam s'arrête avec `ccam: unknown flag: --model`.

### Prévisualiser le choix

```sh
ccam --dry-run next --auto
```

`--dry-run` affiche `→ <from> → <to>` et la ligne de commande que ccam exécuterait, sans lancer Claude Code ni enregistrer de lancement : la rotation n'avance donc pas. Si vous ajoutez `--continue`, ccam indique aussi quelle conversation il poursuivrait :

```console
$ ccam --dry-run next --auto --continue
→ personal → work (12% of its 5 hours used, the least)
  continuing "Fix the flaky tests" (about 182k tokens); work does not share personal's history, so Claude Code copies it into work
CLAUDE_CONFIG_DIR=/home/you/.local/share/ccam/profiles/work CCAM_PROFILE=work /usr/local/bin/claude --resume /home/you/.local/share/ccam/profiles/personal/projects/-home-you-code-app/4f1c….jsonl --fork-session
```

## Fonctionnement

Chaque lancement par ccam enregistre son heure dans `~/.local/state/ccam/last-used/<name>`, et `ccam next` lit ces fichiers pour savoir quel compte vous avez utilisé en dernier.

1. ccam liste les comptes dont la connexion fonctionne : une connexion Claude dans `.credentials.json` (ou, sous macOS, dans le trousseau) qui n'a pas entièrement expiré et que Claude Code n'a pas effacée. Les comptes qui utilisent une clé d'API n'ont pas de limites d'offre et ne sont jamais choisis.
2. Sans `--auto`, ccam procède à tour de rôle : il part du compte utilisé en dernier et prend le compte connecté suivant dans l'ordre des numéros ; avec `use_priority = true`, par ordre de priorité, puis par numéro. Avec `--continue`, il part du compte qui détient la conversation et reste dans son organisation, sauf si `cross_org = true`.
3. Avec `--auto`, ccam consulte l'utilisation de tous les comptes en même temps, comme `ccam usage`, et prend celui qui a le plus de marge ; avec `use_priority = true`, seuls les comptes dont le numéro de priorité est le plus bas et qui ont encore de la marge sont pris en compte. Les comptes à 100 %, ceux d'une autre organisation (sauf avec `--cross-org`) et les dossiers connectés au même compte Claude sont écartés.
4. ccam lance ensuite le compte choisi exactement comme le ferait `ccam <name>` : il vérifie les liens du compte, applique le partage MCP, enregistre la session et se remplace par Claude Code ([Changer de compte](/features/launch)).

[Comment ccam choisit un compte](/docs/account-selection) détaille ces deux règles pas à pas, avec les réglages qui les modifient (`auto_max_usage`, `auto_strategy`, `cross_org`, `use_priority`), et explique ce qui se passe quand aucun compte n'a de marge : ccam quitte avec le code 75 ou, avec `--wait`, attend la première réinitialisation.

### --continue

1. ccam cherche la dernière conversation de ce dossier dans tous les comptes : parmi les fichiers `<session>.jsonl` de `projects/<folder>/` (le nom de ce dossier reprend le dossier de travail, liens résolus, en remplaçant par `-` chaque caractère autre qu'une lettre ou un chiffre, comme le fait Claude Code), celui dont le dernier message (prompt ou réponse) est le plus récent. Les sessions sans aucun message de ce type, comme une session qui n'a exécuté que `/mcp`, `/usage` ou `/status`, ou un fichier vide, sont ignorées. Si une session a laissé une note (limite d'utilisation ou `/ccam:switch`, voir plus bas) et qu'aucune conversation n'a de prompt ni de réponse plus de 2 minutes après cette note, c'est précisément cette session qui est reprise ; les lignes que Claude Code écrit au moment de `/exit` ne comptent pas.
2. Le compte auquel elle appartient est celui que vous quittez, et le nouveau compte est choisi comme ci-dessus, dans la même organisation, sauf si `cross_org = true` (ou `--cross-org` avec `--auto`). Quand plusieurs comptes partagent cet historique, la conversation appartient à celui dont le `.claude.json` indique qu'il l'a exécutée en dernier (`lastSessionId`), sinon au compte utilisé en dernier.
3. Si le nouveau compte partage cet historique (même dossier de groupe), ccam lance `claude --resume <session id>`, c'est-à-dire précisément cette conversation (`--continue` ouvrirait la plus récente du dossier, quelle qu'elle soit).
4. Sinon, il lance `claude --resume <the conversation's file> --fork-session` : Claude Code copie toute la conversation, sous un nouvel ID de session, dans l'historique propre au nouveau compte, et l'original reste intact. Dès lors, le `--continue` du nouveau compte la trouve.
5. Sauf si vous donnez `--agent` après `--`, ccam transmet aussi l'agent avec lequel tourne la conversation : le réglage `agent` du `.claude/settings.local.json` ou du `.claude/settings.json` du dossier, ou du `settings.json` du compte, sinon l'agent que nomme la dernière ligne `agent-setting` de la conversation. Claude Code ne rétablit pas l'agent quand il copie une conversation (étape 4), et continuerait avec son agent par défaut, qui a accès à tous les outils. Quand le nouveau compte ne partage pas les agents, les plugins et les paramètres de l'ancien (les mêmes dossiers `agents` et `plugins` et le même `settings.json`, par un groupe), ccam ajoute une ligne après celle qui annonce le changement : `work does not share personal's agents, plugins and settings, so it may not have agent "reviewer" or may define it differently: the conversation may go on without that agent's tool limits`.

ccam indique la taille de la conversation, car le nouveau compte la relit entièrement avec sa première réponse. Les caches de prompt ne sont jamais partagés entre organisations, et chaque offre personnelle forme une organisation à elle seule : quand les deux comptes appartiennent à des organisations différentes, ccam ajoute donc `prompt caches are not shared between organizations, so the first reply reads it all again`. Quand l'ancien compte est connecté à des serveurs MCP auxquels le nouveau ne l'est pas, ccam les nomme : `work is not signed in to MCP servers that personal is signed in to: linear (sign in with /mcp there; sign-ins are not shared)`. Partager `history` dans un groupe évite la copie, garde une seule conversation, et partage aussi les points de contrôle à partir desquels `/rewind` restaure le code (`file-history/`).

### --brief

`--continue` reprend toute la conversation, et le nouveau compte la relit entièrement avec sa première réponse. `ccam next --continue --brief` démarre plutôt une nouvelle conversation, à partir d'un résumé de l'ancienne que ccam rédige lui-même, sans faire appel à un modèle :

```console
$ ccam next --auto --continue --brief
→ personal → work (12% of its 5 hours used, the least)
  starting a new conversation with ccam's summary of "Fix the flaky tests" instead of resuming it (about 182k tokens)
  summary (6k characters): /home/you/.local/state/ccam/brief/4f1c….md
```

Le résumé contient, dans cet ordre et seulement s'il y a quelque chose à dire :

1. le titre de la conversation ;
2. le chemin de sa transcription, où Claude peut chercher un détail au besoin ;
3. votre première demande, s'il y en a eu plus de quatre ;
4. le résumé que Claude Code a rédigé lors du dernier compactage de la conversation ;
5. vos quatre dernières demandes, avec les commandes `!` et les commandes slash telles que vous les avez tapées ;
6. la dernière réponse de Claude ;
7. la liste de tâches ;
8. les 10 derniers fichiers modifiés par Claude ;
9. le `git status --short --branch` du dossier, jusqu'à 800 caractères.

La liste de tâches garde au plus 10 éléments : les éléments terminés partent en premier, puis les étapes les plus lointaines, pour que l'étape en cours et les suivantes restent. Les parties longues sont coupées au milieu, et le résumé entier reste sous les 16 000 caractères.

ccam l'enregistre dans `~/.local/state/ccam/brief/<session>.md`, lisible par vous seul, et le `--brief` suivant supprime les résumés de plus de 7 jours. Claude Code démarre avec un seul prompt et joint le fichier qu'il mentionne : `Read @"<the summary>", the summary ccam wrote of my earlier Claude Code conversation, which is not loaded here. Then reply with one or two sentences on where the work stands, and wait for my next message.` Un prompt que vous donnez après `--` remplace la dernière phrase (`Then: <your prompt>`), et vos autres options après `--` viennent à sa suite.

Claude Code termine une mention à un `"` et la coupe à un `#` : si le chemin du résumé contient l'un de ces caractères, ccam le mentionne par son chemin relatif au dossier de travail ; si ce chemin en contient un aussi, le prompt nomme simplement le fichier, et Claude le lit avec son outil Read, qui demande d'abord l'autorisation, car le fichier se trouve hors des dossiers de travail (dans une exécution `-p` en mode Manual, Claude Code refuse la lecture et Claude continue sans le résumé).

`ccam --dry-run next --continue --brief` affiche le résumé et n'enregistre rien. L'ancienne conversation reste intacte, et la nouvelle ne sait que ce que dit le résumé : utilisez donc `--brief` quand la tâche compte plus que le détail du chemin parcouru. Sans `--continue`, ccam s'arrête avec `--brief works with --continue` ; s'il ne peut pas lire la conversation ou n'y trouve rien à résumer, il s'arrête en indiquant que `ccam next --continue` sans `--brief` la reprend en entier. Le [relais](#relay) et [`auto_switch`](#auto-switch) reprennent toujours toute la conversation. L'option `--brief` propre à Claude Code se place après `--`, comme ses autres options.

## Dans Claude Code

Le [plugin ccam](/docs/install#claude-code-plugin) ajoute deux hooks (Claude Code 2.1.78 ou plus récent) :

- Quand un tour s'arrête à une limite d'utilisation, le premier note la conversation et affiche une notification de bureau dans les terminaux qui le permettent (iTerm2, WezTerm, Windows Terminal, kitty, Ghostty) : ``ccam: work hit its 5-hour limit (resets 3:45pm). `ccam next --continue` continues the conversation on another account.``

  Il reconnaît chaque message que Claude Code considère comme une limite d'utilisation : les limites sur 5 heures, hebdomadaire, générique et par modèle (`You've hit your session limit`, `You've hit your limit`, `You've reached your …` pour l'allocation d'un modèle), les crédits d'utilisation et les plafonds de dépenses, et une organisation qui a suspendu le compte.

  Quand Claude Code a écrit la requête refusée dans la conversation, le hook enregistre aussi la fenêtre pleine jusqu'à sa réinitialisation ([le relevé de limite](/features/usage#the-limit-record)), sauf pour une suspension décidée par une organisation, que ses administrateurs peuvent lever à tout moment. Un bref ralentissement imposé par le serveur ou la limite de débit d'une clé d'API n'est pas une limite d'utilisation : le hook les ignore, tout comme les sessions sans surveillance (exécutions `-p` et sessions en arrière-plan). Un sous-agent ou un agent de workflow qui s'arrête à une limite d'utilisation compte comme un arrêt de sa session, même si la conversation principale ne fait que l'attendre : Claude Code écrit cette requête refusée dans le fichier propre à l'agent, dans le dossier `subagents` de la session, et c'est là que le hook la lit. Quand plusieurs agents s'arrêtent en même temps, la session reçoit une seule note et une seule notification.

  Depuis la version 2.1.234, Claude Code attend aussi dans la session et reprend de lui-même après la réinitialisation de la fenêtre de 5 heures ; la notification vous laisse le choix de changer de compte à la place et, si [`auto_switch`](/features/auto-switch) est activé (Linux et macOS), ccam change de compte pour vous quand un autre compte a de la marge. Quand aucun autre compte ne peut prendre le relais, parce qu'aucun autre compte n'appartient à la même organisation Team ou Enterprise, ou qu'aucun n'est une autre offre personnelle (avec `cross_org` activé, tout autre compte Claude le peut), la notification se termine à la place par `You have no other personal plans, so ccam cannot move this conversation.` ou `You have no other accounts in Acme, so ccam cannot move this conversation.`
- `/ccam:switch [account]` note la conversation et termine le tour avant qu'aucune requête ne parte : tapez `/exit`, puis exécutez `ccam next --continue` pour poursuivre la conversation sur le compte que vous avez nommé (ou sur le suivant). Dans une session qui n'a pas encore de conversation, la commande indique qu'il n'y a rien à poursuivre. Seul ce que vous tapez la déclenche : depuis la version 0.3.2 du plugin, Claude ne peut pas exécuter `/ccam:switch`, et une tâche que Claude planifie (CronCreate, ScheduleWakeup ou `.claude/scheduled_tasks.json`) la lui transmet comme simple texte.

  Quand le compte que vous nommez est hors de l'organisation de la conversation (un siège d'une autre organisation Team ou Enterprise, une offre personnelle à la place d'un siège ou l'inverse, ou un compte à clé d'API d'un côté ou de l'autre), `ccam next --continue` demande d'abord votre accord, quelle que soit la valeur de `cross_org` : `ccam: /ccam:switch named home, a personal plan, but this conversation is on work, a Claude Team seat in Acme. Move it to home? [y/N]`. Il pose la même question avant un compte qu'il choisit lui-même quand vous n'en nommez aucun, et que `cross_org = true` l'autorise à prendre dans une autre organisation : `ccam: the account picked for /ccam:switch is home, a personal plan, …`. Seuls `y` ou `yes` déplacent la conversation ; sous Linux et macOS, les touches tapées avant la question sont d'abord ignorées. Toute autre réponse, ou l'absence de terminal pour poser la question, laisse la conversation et la note où elles sont : ``the conversation stays on work, a Claude Team seat in Acme: it moves to home, a personal plan, only when you answer yes on a terminal. `ccam next --continue` asks again, and `ccam work --resume <session id>` continues it as work`` (après un choix automatique, `ccam next --continue` choisit de nouveau). Comme pour les choix automatiques, un compte dont ccam ne peut pas déterminer l'organisation convient partout.

La note se trouve dans `~/.local/state/ccam/handoff/<account>/<session>.json`, un fichier par session : deux sessions d'un même compte n'écrasent donc jamais la note l'une de l'autre. Elle est conservée 12 heures et ne sert qu'une fois, au moment où la session suivante va démarrer ; un lancement qui échoue la laisse pour la tentative suivante. Elle appartient au dossier dans lequel la session a démarré, même après un `cd` dans le shell de Claude Code. `ccam rename` met à jour les noms qu'elle contient ; si le compte qu'elle nomme a été supprimé entre-temps, ccam le signale et choisit comme d'habitude.

### Relais

Avec `relay = true` en haut de `config.toml`, ccam continue de tourner à côté des sessions interactives au lieu de se remplacer par Claude Code ; après `/ccam:switch`, il poursuit lui-même la conversation de cette session (une note laissée par une autre session n'est pas prise en compte) : le hook arrête Claude Code, et ccam exécute `ccam next --continue` avec la note de la session. Si aucun compte n'est nommé, il prend celui qui a le plus de marge, en tenant compte du modèle de la conversation et, quand `cross_org = true` permet que ce soit un compte d'une autre organisation, il pose la question ci-dessus avant d'y déplacer la conversation. Sous Windows, le hook ne peut pas arrêter Claude Code : tapez `/exit`, et ccam poursuit la conversation. Le hook ne l'arrête pas non plus pour un compte hors de l'organisation de la conversation : il affiche `ccam: type /exit; ccam then asks whether to continue this conversation on home, a personal plan (work is a Claude Team seat in Acme).`, et ccam pose la question ci-dessus une fois que vous avez tapé `/exit`. Le relais coûte un processus ccam en attente par session, c'est pourquoi il est désactivé par défaut.

La session relayée conserve ce que la reprise d'une conversation ne restaure pas : des options comme `--add-dir`, `--mcp-config`, les listes d'outils, `--settings`, `--plugin-dir` et les options de prompt système, le mode de permission de la conversation, le niveau d'effort de la session et l'agent avec lequel tourne la conversation (voir [`--continue`](#continue)). Claude Code rétablit lui-même `--model` et `--name` à partir de la conversation. Tout le reste (`--worktree`, `--debug`, `--remote-control`, les options que ccam ne connaît pas) est cité dans `ccam: not carried over: …`. Le changement ne pose jamais la question de l'historique partagé, et ce que vous tapez pendant qu'il s'effectue est abandonné ; sa seule question est celle qui précède un compte d'une autre organisation.

Le relais ne poursuit la conversation que si Claude Code s'est terminé comme `/ccam:switch` le lui a demandé : pas si vous avez tapé `/exit` avant, appuyé sur Ctrl+C pendant qu'il se fermait, ou si ccam a reçu un signal de raccrochage (SIGHUP) ou un autre signal, ni si le terminal a disparu. La note reste alors en place, et `ccam next --continue` poursuit la conversation plus tard. Le hook n'arrête pas une session lancée sous le relais d'une ancienne version de ccam, ni une session sans surveillance (exécutions `-p` et sessions en arrière-plan) : celles-ci reçoivent à la place le message qui demande de taper `/exit`. `claude remote-control` tourne sans relais.

### `auto_switch`

Avec `auto_switch = true` en haut de `config.toml` (Linux et macOS), ccam fait lui-même le changement quand Claude Code arrête une session interactive à une limite d'utilisation et qu'un autre compte du même type a de la marge : le hook du plugin arrête Claude Code, et ccam poursuit la conversation sur cet autre compte, comme le fait le [relais](#relay) après `/ccam:switch`. Ce réglage est désactivé par défaut et expérimental, et l'activer peut enfreindre les [conditions de votre offre](/features/auto-switch#anthropic-s-terms). [Changement automatique de compte](/features/auto-switch) explique comment l'activer, quand il déplace une session, ce que coûte un changement, ce qu'il ne fait jamais et ce que disent les conditions d'Anthropic.

## Relancer quand la limite est atteinte

`ccam next` sert aux sessions interactives qui se sont arrêtées. Une exécution non interactive, `claude -p` dans un script ou une tâche planifiée, ne peut pas vous attendre : `--fallback`, placé avant le nom du compte, laisse ccam changer de compte à sa place :

```sh
ccam --fallback work -p "fix the failing tests" --output-format json
ccam --fallback -p "summarise" < notes.txt
ccam run --fallback work -p "review the diff"
```

Sans nom de compte, comme à la deuxième ligne, la première tentative s'exécute avec le compte du dossier ou le compte par défaut. `ccam run --fallback work` est la forme longue de `ccam --fallback work`.

```console
$ ccam --fallback personal -p "summarise" < notes.txt
ccam: personal reached its usage limit; running the command again as work
Summary: …
```

1. `--fallback` ne fonctionne qu'avec `-p` ou `--print` ; sinon, ccam s'arrête et renvoie vers `ccam next --auto --continue`.
2. L'entrée standard reçue par un tube est lue une seule fois, jusqu'à 10 Mio, et fournie à chaque tentative. Comme Claude Code, ccam attend au plus 3 secondes qu'elle commence à arriver (sauf avec `--input-format stream-json`) ; si un tube reste ouvert sans rien envoyer, l'exécution ne reçoit aucune entrée, et ccam le signale sur la sortie d'erreur standard.
3. ccam lance `claude` comme processus enfant au lieu de faire un `exec`, retient sa sortie standard et laisse passer la sortie d'erreur standard au fil de l'eau.
4. Quand `claude` se termine avec 0, ou échoue pour une autre raison, la sortie retenue et le code de sortie sont transmis tels quels. De même pour une exécution terminée par un signal (code de sortie supérieur à 128) : on lui a demandé de s'arrêter, elle n'est donc pas relancée.
5. Un échec est traité comme une limite d'utilisation atteinte quand le message de Claude Code le dit (l'un des messages de limite d'utilisation que reconnaît le [hook](#inside-claude-code), y compris dans une sortie `--output-format json` ou `stream-json`), ou quand l'utilisation du compte montre sa fenêtre de 5 heures, hebdomadaire ou `--model` à 100 % (relevé de limite compris).
6. La sortie de cette tentative est alors abandonnée, et la même commande s'exécute avec un autre compte connecté : celui que choisirait `--auto` ([comment](/docs/account-selection#choosing-by-usage)), puis les comptes dont l'utilisation ne peut pas être consultée, dans l'ordre des numéros (par priorité d'abord avec `use_priority = true`). Les comptes à 100 % sont écartés, les comptes connectés par clé d'API ne sont jamais essayés, et chaque compte est essayé une fois au plus.
7. Avec `-c`, `--continue`, `-r` ou `--resume` parmi les arguments, seuls les comptes du même groupe d'historique sont essayés, pour que la conversation puisse être trouvée.
8. Seuls les comptes de la même organisation sont essayés, comme avec `--auto` (`cross_org = true` lève cette restriction).

Le compte suivant est choisi selon les mêmes règles que `--auto` (`auto_max_usage`, `auto_strategy`, la fenêtre de `--model`). Quand il ne reste aucun compte, ccam affiche la sortie de la dernière tentative, indique qu'aucun compte connecté n'a plus de marge et quitte avec le code 75. Avec `--wait` avant le nom du compte (`ccam --fallback --wait=2h work -p …`), il attend plutôt la réinitialisation du premier compte, puis peut réessayer chaque compte ; il commence toujours par attendre au moins une fois, pour qu'un compte qui vient d'atteindre sa limite ne soit pas relancé aussitôt. La durée limite le temps d'attente total de l'exécution, et non chaque attente. Écrite avec une espace (`--wait 30m`), elle est refusée avec la même indication que pour `ccam next`. Un `--` placé avant les arguments de Claude Code fonctionne comme pour tout lancement (`ccam --fallback work -- -p …`). `ccam --dry-run --fallback work -p …` affiche la commande de la première tentative.

Les sessions interactives ne changent pas de compte d'elles-mêmes, sauf si vous activez [`auto_switch`](/features/auto-switch). Avec `ccam statusline install`, la ligne d'état ajoute `→ ccam next --auto --continue` dès que l'utilisation sur 5 heures ou sur la semaine atteint 90 %, sauf si elle enveloppe votre propre commande de ligne d'état ([Utilisation de tous les comptes](/features/usage)).

## Sécurité et cas particuliers

- Les comptes sans connexion ne sont jamais choisis. S'il n'y a aucun autre compte connecté, `ccam next` seul s'arrête avec `no logged-in account other than <name>`.
- Avec `--continue` et aucune conversation dans le dossier : `no account has a conversation in <folder> to continue`.
- Avec `--auto`, quand la règle d'organisation ne laisse aucun compte : `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.
- Avec `--auto` et aucun compte connecté : `no logged-in account to pick`. Quand tous les comptes sont pleins ou que leur utilisation est inconnue : `` no account with known usage and headroom (see `ccam usage`) ``. Les deux cas se terminent avec le code de sortie 75.
- `--max-usage`, `--strategy`, `--wait` et `--cross-org` ne fonctionnent qu'avec `--auto`, et une valeur hors de l'intervalle 1-100 ou une stratégie inconnue est refusée.
- Une copie (fork) reprend la conversation, pas le reste de l'état du compte : les points de contrôle du `file-history/` du compte d'origine ne suivent pas, sauf si l'historique est partagé.
- `--auto` fait des requêtes réseau même avec `--dry-run`. Il ne fait que lire et n'écrit jamais dans les fichiers de jetons.
- Le compte choisi démarre par le même chemin que `ccam <name>`, avec donc les mêmes vérifications, y compris l'avertissement quand une autre session Claude Code qui partage le même historique tourne déjà dans ce dossier.
- `last-used` n'est écrit que lorsque Claude Code démarre réellement. `--dry-run` n'y touche pas : une simulation ne fait donc pas avancer la rotation.
- `--fallback` retient la sortie standard jusqu'à la fin d'une tentative : une sortie en flux comme `--output-format stream-json` arrive donc d'un seul bloc à la fin. Un client qui envoie une entrée `stream-json` en flux et attend des réponses avant d'en envoyer davantage ne peut pas utiliser `--fallback`. Les fichiers que la première tentative a modifiés avant d'atteindre la limite restent modifiés ; la tentative suivante reprend le prompt depuis le début.

## Voir aussi

- [Comment ccam choisit un compte](/docs/account-selection)
- [Changement automatique de compte](/features/auto-switch)
- [Utilisation de tous les comptes](/features/usage)
- [Partage entre comptes](/features/share)
- [Que faire quand Claude Code atteint sa limite](/guides/usage-limit-workflow)
