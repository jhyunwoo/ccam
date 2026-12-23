---
title: "Utiliser herdr et l'application Herdr avec ccam"
description: "Dans herdr ou l'application Herdr, ccam montre le compte de chaque volet, rouvre vos conversations après un redémarrage et confie des tâches à d'autres comptes."
updated: 2026-12-23
order: 0
translation: machine
sourceHash: "068b2e3b14d8"
---

[herdr](https://github.com/ogulcancelik/herdr) et l'application Herdr affichent plusieurs sessions Claude Code sur un même écran. ccam fonctionne avec les deux, si bien que chaque session garde son propre compte. Vous obtenez trois choses :

- Vous voyez avec quel compte chaque session tourne.
- Après un redémarrage, une session revient avec le même compte, dans la même conversation.
- Une session peut confier une tâche à vos autres comptes, dans une fenêtre où vous la regardez travailler.

Sans ccam, rien de tout cela n'a lieu :

- Chaque session est simplement `claude`, et vous ne pouvez pas distinguer les comptes.
- Après un redémarrage, herdr rouvre une session avec un simple `claude --resume`. Celui-ci utilise `~/.claude` au lieu du dossier du compte : la conversation reste introuvable ou s'ouvre sous le mauvais compte.
- Après un redémarrage, l'application Herdr ramène un terminal sous la forme d'un shell vide.
- Une tâche confiée à un autre compte tourne hors de votre vue.

## Lequel des deux utilisez-vous ?

Ce sont deux programmes différents.

| | herdr | Application Herdr |
| --- | --- | --- |
| Ce que c'est | Un multiplexeur de terminal pour agents de code. Sa commande est `herdr`. | Une application de bureau. Son moteur est herdr-core. Ses commandes sont `herdr-app` et `hc`. |
| Claude Code tourne dans | Un volet | Un terminal (un onglet) |
| Vous êtes dedans quand | `echo $HERDR_ENV` affiche `1` | `echo $HC_TERMINAL_ID` affiche une adresse comme `t1w` |

Si herdr tourne dans un terminal de l'application Herdr, ccam le traite comme herdr. Cette page donne une seule fois les étapes identiques et signale celles qui diffèrent.

Les exemples utilisent deux comptes, `c2` et `c3`. Utilisez les noms de vos propres comptes ; `ccam list` les affiche.

## Mise en place

À faire une fois sur chaque ordinateur où tourne herdr ou l'application Herdr, dans l'ordre ci-dessous. Une session qui n'est ni dans herdr ni dans l'application Herdr n'est pas touchée, et il n'y a aucun réglage à activer.

### Vérifier les versions

Lancez ces commandes dans un shell :

```sh
ccam --version
herdr status
hc --version
```

- **ccam 0.21.0 ou plus récent.** La 0.20.0 suffit pour herdr. L'application Herdr demande la 0.21.0. Lancez `ccam update` pour obtenir la dernière version de ccam.
- **herdr 0.9.2 ou plus récent.** Un herdr plus ancien ignore la commande de restauration. `herdr status` affiche deux versions : celle du client et, sous `server:`, celle du serveur en cours d'exécution. Celle du serveur est celle qui compte. Après `herdr update`, les deux peuvent différer tant que le serveur n'a pas redémarré.
- **L'application Herdr.** Ce guide a été testé avec l'application Herdr 0.1.21 et son moteur, herdr-core 0.1.23. `hc --version` affiche la version de herdr-core.

Ne tenez compte que de la ligne qui correspond à ce que vous utilisez.

### S'assurer que les volets trouvent ccam

Les hooks du plugin exécutent `ccam hook herdr`, et une restauration exécute `ccam run …` dans un nouveau shell du volet. Dans les deux cas, `ccam` doit se trouver dans le `PATH` du shell que démarre herdr ou l'application Herdr. Ouvrez un nouveau volet ou un nouveau terminal et lancez :

```sh
command -v ccam
```

Cette commande doit afficher un chemin, par exemple `/home/you/.local/bin/ccam`. Si elle n'affiche rien, ajoutez au `PATH` le dossier où se trouve ccam, dans le fichier de démarrage de votre shell, comme `~/.zshrc` ou `~/.bashrc`. Le script d'installation place ccam dans `~/.local/bin`, et `go install` dans `~/go/bin`. Ouvrez ensuite un nouveau volet : un volet déjà ouvert garde son ancien `PATH`.

Dans l'application Herdr, `herdr-core` ou `hc` doit aussi se trouver dans ce `PATH` (`command -v hc`). herdr n'a besoin de rien de plus, car il indique à chaque volet où se trouve son propre `herdr`.

### Installer les plugins

Démarrez une session avec ccam, par exemple `ccam c2`, et installez les plugins dans Claude Code :

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

```sh
/plugin install ccam --marketplace jhyunwoo/ccam
```

- `ccam-herdr` affiche le compte dans la barre latérale de herdr ou dans l'étiquette du terminal, et envoie la commande de restauration. Il exécute `ccam hook herdr` quand une session démarre et quand un tour se termine.
- `ccam` sert à confier du travail à vos autres comptes dans une fenêtre à part ([ci-dessous](#hand-work-to-your-other-accounts)). Son skill indique à Claude Code quand et comment le faire. Ignorez-le si vous ne voulez que le nom du compte et la restauration.

Installez-les une seule fois. Les comptes qui partagent leurs extensions par un groupe, comme le fait le groupe `default`, les chargent tous ([plugin Claude Code](/docs/install#claude-code-plugin)). Pour voir quels comptes les chargent, lancez `ccam ext` dans un shell :

```console
$ ccam ext
Plugins
                   c2       c3       c4
  ccam-herdr@ccam  default  default  -
  ccam@ccam        default  default  -
```

Un nom de groupe comme `default` signifie que le compte charge le plugin depuis ce groupe, et `account` depuis son propre dossier. `-` signifie que le compte ne le charge pas : démarrez ce compte (`ccam c4`) et installez-y aussi les plugins. `(off)` signifie que le plugin est installé mais désactivé. Activez-le dans `/plugin`, dans une session de ce compte.

Une session déjà ouverte au moment de l'installation des plugins peut ne pas les charger avant d'être redémarrée.

### Laisser de côté l'intégration Claude Code de herdr

herdr a sa propre intégration pour Claude Code (`herdr integration install claude`). Ne l'utilisez pas avec ccam. Elle rouvre aussi les volets, donc les deux essaieraient. La commande de ccam passe en premier. Mais un volet que ccam n'a pas encore signalé, par exemple un volet qui attend encore la fin de son premier tour, retombe sur le `claude --resume` propre à herdr. Celui-ci s'ouvre sous `~/.claude`, peut-être avec le mauvais compte.

L'intégration est un hook `SessionStart` qui exécute `herdr-agent-state.sh`. herdr l'écrit dans le dossier Claude Code du shell depuis lequel vous l'installez. Depuis un shell ordinaire, c'est `~/.claude`, que seul un `claude` seul lit : elle ne gêne donc pas les sessions de ccam. Depuis un shell à l'intérieur d'une session ccam, comme l'outil Bash de Claude Code, c'est le dossier de ce compte. `ccam migrate` copie aussi le hook avec `~/.claude/settings.json`. Pour le trouver dans vos comptes :

```sh
grep -l herdr-agent-state ~/.local/share/ccam/profiles/*/settings.json
```

Chaque fichier affiché charge l'intégration. Ouvrez-le et supprimez l'entrée `SessionStart` dont la commande exécute `herdr-agent-state.sh`. Quand le fichier est partagé par un groupe, le chemin est un lien vers `~/.local/share/ccam/groups/`, et la modification s'applique à tous les comptes du groupe. Le motif couvre les comptes créés par ccam. Un compte enregistré avec `ccam import` garde le dossier qu'il avait, que `ccam list --json` affiche.

### Démarrer chaque session avec ccam

Ouvrez un volet ou un terminal et démarrez Claude Code avec ccam, comme d'habitude. Dans herdr, avec les touches par défaut, `ctrl+b` puis `v` ou `-` divise le volet, et `ctrl+b` puis `c` ouvre un onglet.

```sh
ccam c2
ccam c3 --model opus
ccam "$(ccam pick)"
```

`ccam c2` démarre le compte `c2`. `ccam "$(ccam pick)"` démarre le compte qui a le plus de marge, si bien que les volets ouverts l'un après l'autre se répartissent sur vos comptes ([Choisir un compte pour les scripts](/features/pick)).

Seule une session que ccam démarre a un compte. Un `claude` lancé seul ne passe pas par ccam, et ccam ne fait rien pour lui. Cela inclut l'onglet Claude du menu + de l'application Herdr, qui démarre un `claude` seul. Dans l'application Herdr, lancez `ccam c2` dans un terminal, ou ouvrez un onglet qui le démarre pour vous :

```sh
herdr-app do tab.new --name c2 --folder "$PWD" --argv '["ccam","c2"]'
```

Cela ouvre un onglet nommé `c2`, dans le dossier courant, qui exécute `ccam c2`. Si vous demandez à Claude Code d'ouvrir un autre Claude Code pour vous, le skill du plugin ccam fait la même chose, si bien que la nouvelle session a un compte.

Dans herdr, ne démarrez pas Claude Code avec `herdr agent start --kind claude`. Cette commande tape un `claude` seul dans le volet : la session n'a donc pas de compte, et ccam ne définit pour elle ni nom dans la barre latérale ni commande de restauration.

### Vérifier que tout fonctionne

Démarrez `ccam c2` dans un volet ou un terminal, envoyez un prompt et attendez la réponse.

- **Dans herdr,** le nom du volet dans la barre latérale passe de `claude` à `claude · c2`.
- **Dans l'application Herdr,** lancez `hc get $HC_TERMINAL_ID` dans ce terminal. Tapez d'abord `!` pour la lancer depuis l'invite de Claude Code. La sortie doit contenir `"ccam.account":"c2"` sous `labels`. Elle doit aussi contenir `"keep":true`, dont un terminal a besoin pour revenir après un redémarrage ([ci-dessous](#get-the-conversation-back-after-a-restart)).

Pour essayer une restauration dans herdr, arrêtez son serveur avec `herdr server stop` et relancez `herdr`. Cela met fin à tous les programmes de tous les volets herdr : faites-le quand rien d'autre n'y tourne. Le volet doit s'ouvrir sous la forme `ccam run c2 --resume …`, dans la même conversation. Se détacher avec `ctrl+b` puis `q` n'arrête rien, donc ne demande aucune restauration. herdr rouvre les volets d'agents, sauf si `~/.config/herdr/config.toml` le désactive :

```toml
[session]
resume_agents_on_restore = false
```

Supprimez cette ligne si vous l'avez. L'application Herdr restaure au prochain redémarrage de son moteur ou de l'ordinateur.

S'il manque quelque chose, voir [Problèmes et solutions](#problems-and-fixes).

## Voir quel compte une session utilise

**Dans herdr,** le nom du volet dans la barre latérale passe de `claude` à `claude · c2` en quelques secondes. C'est le même texte que ccam met dans le titre du terminal. herdr retire le nom quand Claude Code se termine.

**Dans l'application Herdr,** le terminal reçoit une étiquette, `ccam.account=c2`. Lancez ceci dans le terminal pour la voir :

```sh
hc get $HC_TERMINAL_ID
```

La barre latérale de l'application montre toujours le nom de l'onglet ou le titre de Claude Code pour votre propre session, car l'application n'offre aucun endroit où un programme puisse y mettre un nom de compte. Le compte apparaît sur les lignes auxiliaires des agents ([ci-dessous](#hand-work-to-your-other-accounts)). Si la session continue avec un autre compte, par exemple à une limite d'utilisation, l'étiquette change avec elle.

## Retrouver la conversation après un redémarrage

Une fois qu'un tour est terminé, ccam indique à herdr ou à l'application Herdr comment rouvrir la session. Au redémarrage, ce programme exécute cette commande dans le dossier de la session :

```console
ccam run c2 --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

La conversation s'ouvre sous `c2`, et vous retrouvez votre place.

- **Dans herdr,** cela se produit quand herdr redémarre. Chaque volet que ccam a signalé se rouvre avec sa commande.
- **Dans l'application Herdr,** cela se produit quand le moteur de l'application redémarre ou que l'ordinateur redémarre, et seulement pour un terminal conservé. Un terminal conservé que ccam n'a pas signalé se rouvre comme un shell vide dans son dossier. Un terminal qui n'est pas conservé n'est pas restauré.

Les terminaux que vous ouvrez dans la fenêtre de l'application sont conservés. Un terminal ouvert autrement, par exemple depuis l'application mobile, peut ne pas l'être. `hc get $HC_TERMINAL_ID` indique si un terminal est conservé, et ceci l'active :

```sh
hc keep $HC_TERMINAL_ID
```

### Ce que la restauration rétablit

La session revient comme elle était :

- **Mode de permission et niveau d'effort.** Le mode dans lequel la session se trouvait à la fin du tour, y compris un mode que vous avez changé avec Shift+Tab, et son niveau d'effort. `default` est aussi écrit explicitement, pour que le paramètre `permissions.defaultMode` du compte ne donne pas à la session restaurée un autre mode.
- **Options de démarrage que `--resume` ne rétablit pas.** Les options que vous avez données au démarrage de la session, comme `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` et les options d'outils et de prompt système. Le prompt, `--worktree` et les options qui choisissent une conversation sont écartés. Les serveurs MCP partagés n'ont pas besoin d'option dans la commande, car `ccam run` les ajoute de nouveau.
- **`--no-auto-switch`.** Une session démarrée avec cette option reste [sur son compte](/features/auto-switch#keep-one-session-on-its-account) après la restauration aussi.
- **Le mode bypass seulement si la session pouvait y entrer.** Il revient si la session a démarré en mode `bypassPermissions` (`--dangerously-skip-permissions` ou `--permission-mode bypassPermissions`) ou avec `--allow-dangerously-skip-permissions`. Une session démarrée sans ces options est restaurée sans bypass, quoi que dise le fichier de conversation. ccam le lit dans les options de démarrage du processus Claude Code lui-même, et non dans l'entrée du hook, ses variables d'environnement ou le fichier de conversation, qu'une commande exécutée dans la session pourrait falsifier ou modifier.
- **Windows rétablit moins.** ccam n'y peut pas lire les options de démarrage d'un autre processus, donc la commande porte le mode de permission et le niveau d'effort, mais aucune option de démarrage et jamais bypass. L'application Herdr sous Windows reçoit l'étiquette et aucune restauration.

ccam construit la commande comme pour un passage à un autre compte (`relay`, `auto_switch`) : une restauration et un passage traitent donc les mêmes options de la même façon. Si une option dépasse les limites d'une commande de restauration (un `'` dans un prompt système dans herdr, ou plus de 64 arguments dans l'un ou l'autre), la commande ne garde que le mode, le niveau d'effort et `--no-auto-switch`.

## Confier du travail à vos autres comptes

Depuis une session Claude Code dans herdr ou dans l'application Herdr, `ccam agent --pane "<task>"` exécute la tâche comme un Claude Code interactif dans une fenêtre à part, avec l'un de vos comptes. Ce peut être le compte de la session elle-même. Vous regardez l'agent travailler, vous répondez à ses demandes de permission, et sa réponse revient dans votre session.

Vous tapez rarement cette commande vous-même. Avec le plugin `ccam` installé, demandez-le à Claude Code avec vos propres mots, par exemple « relisez cette modification avec l'un de mes autres comptes, et laissez-moi regarder ». Le skill du plugin fait démarrer l'agent à Claude Code avec `--pane`, dans herdr comme dans l'application Herdr. `/ccam:agent-driven-development` le fait pour chaque tâche d'un plan. Le plugin `ccam-herdr` n'est pas nécessaire pour cela.

**Dans herdr,** l'agent s'ouvre dans un nouveau volet à côté du vôtre, sans prendre le focus. La barre latérale le nomme `claude · c3 · agent`. herdr affiche une notification quand l'agent vous attend. Le volet reste ouvert quand l'agent a terminé, et une suite peut le réutiliser.

**Dans l'application Herdr,** l'agent s'ouvre dans un terminal auxiliaire sous votre session. La barre latérale le montre comme une ligne nommée d'après le compte, `c3`. Si un terminal portant ce nom est déjà ouvert, la ligne s'appelle `c3-2`.

- Cliquez sur la ligne pour voir ce que fait l'agent et répondre à ses demandes de permission.
- Quand l'agent vous attend, l'application signale son onglet et son espace comme ayant besoin de vous.
- Quand l'agent a répondu, ccam le termine et supprime le terminal : la ligne disparaît. Votre session reçoit la réponse.
- À une limite d'utilisation, l'agent continue avec un autre compte dans un nouveau terminal, et ccam supprime l'ancien.
- Si l'exécution échoue ou si vous l'arrêtez, le terminal reste pour que vous puissiez le lire avec `hc read <terminal>`.
- Une suite avec `--resume` ouvre un nouveau terminal.

Votre session voit ces lignes dans l'application Herdr :

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as c3 in Herdr terminal t5k; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in Herdr terminal t5k is waiting for you
The change drops the last token of every line …
ccam: agent finished as c3; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

La deuxième ligne apparaît quand l'agent s'arrête sur une demande de permission. Dans herdr, ces deux lignes nomment le volet au lieu du terminal : `ccam: agent runs as c3 in herdr pane w1:p4; session …` et `ccam: the agent in pane w1:p4 is waiting for you`.

Si vous demandez à Claude Code de démarrer un autre Claude Code, il le démarre par ccam et non avec `hc run … claude` : l'agent reçoit ainsi un compte et les limites de ccam. Dans l'application Herdr, ccam ne touche qu'aux terminaux qu'il a ouverts. Il n'arrête ni ne redémarre jamais le moteur de l'application. [Dans herdr](/features/agent#in-herdr) décrit en détail le fonctionnement de `--pane`.

## Limites

- **Avant la fin du premier tour.** Claude Code écrit le fichier de conversation après votre premier prompt, et une conversation qui n'existe pas ne peut pas être reprise. Un redémarrage avant ne restaure pas la session. L'étiquette du compte ou le nom dans la barre latérale est déjà là.
- **Juste après `/clear`.** La nouvelle session n'a pas encore de fichier de conversation : la commande de restauration précédente reste donc jusqu'à la fin du tour suivant. Un redémarrage entre-temps ouvre la conversation d'avant `/clear`.
- **Sessions `claude -w`.** Claude Code range la conversation sous le worktree, et la commande de restauration s'exécute dans le dossier de la session : `--resume` peut donc ne pas la trouver. L'option `--worktree` n'est pas reprise.
- **Un volet où Claude Code s'était déjà terminé (herdr).** herdr peut ignorer le nom de la barre latérale envoyé quand une nouvelle session démarre dans un tel volet. Le nom apparaît après la fin du premier tour.
- **Une session ouverte avec `--resume` ou `--continue` (herdr).** ccam envoie la commande au démarrage, mais herdr n'a peut-être pas encore remarqué Claude Code et la refuse. La fin du premier tour l'envoie de nouveau. Un redémarrage avant ne restaure pas le volet.
- **herdr plus ancien.** Avant la 0.9.2, herdr ignore la commande de restauration.
- **Un terminal créé avant que l'application Herdr donne un jeton aux terminaux.** Un tel terminal reçoit l'étiquette, mais ccam ne peut pas signer d'enregistrement de restauration pour lui. Ouvrez un nouveau terminal.
- **Un autre émetteur d'enregistrements de restauration (application Herdr).** Si Claude Code ou un autre programme se met à envoyer son propre enregistrement de restauration pour la même session, c'est le dernier qui l'emporte. ccam en envoie un après chaque tour : c'est donc en général celui de ccam qui reste.

Ces points suivent la documentation et le code source de herdr 0.9.5 et de herdr-core 0.1.23. L'un comme l'autre peut changer la façon dont il accepte les signalements.

## Problèmes et solutions

### Une erreur de hook apparaît à chaque début de session et à chaque fin de tour

Le plugin est plus récent que votre ccam, qui ne connaît pas encore `ccam hook herdr` (`ccam hook --help` montre les hooks de votre ccam). Lancez `ccam update`.

### La barre latérale affiche toujours `claude` (herdr)

Vérifiez que `echo $HERDR_ENV` affiche `1` dans le volet, que vous avez démarré la session avec `ccam <name>` (un `claude` lancé seul ne passe pas par ccam) et que le compte charge le plugin : `ccam ext` l'indique. Dans un volet où Claude Code s'était déjà terminé, le nom apparaît à la fin du premier tour ([Limites](#limits)).

### Le terminal n'a pas d'étiquette `ccam.account` (application Herdr)

Vérifiez que `echo $HC_TERMINAL_ID` affiche une adresse, que vous avez démarré la session avec `ccam <name>` et non depuis l'onglet Claude du menu +, et que le compte charge le plugin (`ccam ext`). L'étiquette exige `herdr-core` ou `hc` dans le `PATH` que voit Claude Code. Un shell atteint par ssh depuis un terminal de l'application a `HC_TERMINAL_ID` mais peut n'avoir ni l'un ni l'autre : ccam ne fait alors rien.

### Après un redémarrage, le volet s'est ouvert avec le mauvais compte, ou ne s'est pas ouvert (herdr)

La conversation n'avait pas encore de tour terminé, ou herdr est plus ancien que la 0.9.2, ou `resume_agents_on_restore = false` figure dans la configuration de herdr ([ci-dessus](#check-that-it-works)), ou l'intégration propre à herdr pour Claude Code a rouvert un volet que ccam n'avait pas encore signalé ([ci-dessus](#leave-out-herdr-s-claude-code-integration)). Pour continuer à la main, lancez `ccam c2 --resume` dans le dossier du volet.

### Après un redémarrage, le terminal est un shell vide ou a disparu (application Herdr)

Un shell vide signifie que la conversation n'avait pas encore de tour terminé, ou que le terminal a été créé avant que l'application donne un jeton aux terminaux, ou que la session n'a pas été démarrée par ccam. Un terminal qui a disparu n'était pas conservé : lancez `hc keep $HC_TERMINAL_ID` la prochaine fois ([ci-dessus](#get-the-conversation-back-after-a-restart)). Pour continuer à la main, lancez `ccam c2 --resume` dans le dossier.

### Il manque une option à la session restaurée

La commande porte les options avec lesquelles le processus Claude Code a été démarré. Une option que vous avez définie plus tard, par exemple avec `/add-dir`, n'en fait pas partie. Une commande qui dépasse les limites d'une commande de restauration (voir [Ce que la restauration rétablit](#what-a-restore-brings-back)) ne garde que le mode et le niveau d'effort.

### `--pane needs herdr or the Herdr app`

`ccam agent --pane` quitte avec le code 2 et ce message quand il ne s'exécute pas depuis une session Claude Code dans herdr ou dans l'application Herdr. Démarrez la session dans un volet ou un terminal. Dans l'application Herdr, `herdr-core` ou `hc` doit aussi se trouver dans le `PATH`.

### Un terminal auxiliaire est resté ouvert (application Herdr)

ccam conserve le terminal d'un agent qui a échoué ou que vous avez arrêté, pour que vous puissiez voir pourquoi. Lisez-le avec `hc read t5k`, et supprimez-le avec `hc rm t5k` quand vous avez fini. ccam supprime lui-même le terminal après une réponse, ou quand l'agent continue avec un autre compte à une limite d'utilisation.

### ccam n'a pas pu démarrer l'agent dans un terminal (application Herdr)

ccam affiche l'un de ces trois messages :

- `herdr-core could not start the agent in a Herdr terminal (…)` ou `the Herdr terminal did not start ccam`. Rien ne s'est exécuté dans un terminal. ccam supprime le terminal qu'il a ouvert et exécute la tâche en arrière-plan à la place, comme le fait `ccam agent` sans `--pane`.
- `the agent's ccam in Herdr terminal t5k failed; see it with: hc read t5k`. ccam a démarré dans le terminal mais a échoué avant l'exécution de Claude Code, par exemple parce que `claude` est introuvable. ccam quitte avec le code `1` et laisse le terminal, qui montre l'erreur.
- `herdr-core did not see the agent's Claude Code start in Herdr terminal t5k, so ccam stopped it`. ccam quitte avec le code `1` et laisse le terminal pour que vous le lisiez.

## Ce que fait ccam

`ccam hook herdr` s'exécute au début d'une session et à la fin de chaque tour. Il s'arrête pour une session devant laquelle personne n'est assis (`claude -p`, sessions en arrière-plan), pour les workers de `ccam agent`, pour le tour d'un sous-agent et pour une session que ccam n'a pas lancée.

- **Dans herdr,** il exécute `herdr pane report-metadata … --display-agent "claude · c2"` pour le nom et, quand le fichier de conversation existe et appartient au compte, `herdr pane report-agent-session … -- ccam run c2 --resume <id> …` pour la commande de restauration.
- **Dans l'application Herdr,** il exécute `hc label <terminal> ccam.account=c2` et écrit un enregistrement de restauration pour la même commande dans le terminal de Claude Code. L'enregistrement est signé avec le jeton propre au terminal : l'application ne l'accepte donc que d'un programme qui tourne dans ce terminal.

Chaque appel à `herdr` ou `hc` dispose de 2 secondes, tout échec est ignoré et le hook n'affiche jamais rien, si bien qu'un programme absent ou lent n'apparaît jamais comme une erreur de hook. Il ne définit que le nom, l'étiquette et la commande de restauration. L'état affiché pour Claude Code (en cours, inactif, bloqué) reste celui de herdr et de l'application : ccam ne le signale jamais. Quand Claude Code se termine, les deux oublient la commande de restauration. La renvoyer à chaque tour est sans danger, et c'est ainsi qu'un signalement refusé a une nouvelle chance.

## Voir aussi

- [Changer de compte](/features/launch)
- [Sous-agents sur d'autres comptes : dans herdr](/features/agent#in-herdr)
- [Choisir un compte pour les scripts](/features/pick)
- [Continuer quand la limite est atteinte](/features/next)
- [Installer ccam](/docs/install)
