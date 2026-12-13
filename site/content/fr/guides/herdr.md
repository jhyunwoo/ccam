---
title: "Utiliser herdr avec ccam"
description: "Voyez avec quel compte ccam tourne chaque volet herdr et rouvrez sa conversation avec le même compte après un redémarrage de herdr, grâce au plugin ccam-herdr."
updated: 2026-12-14
order: 5
translation: machine
sourceHash: "cc8eb04e59d7"
---

[herdr](https://github.com/ogulcancelik/herdr) est un multiplexeur de terminal (terminal multiplexer) pour agents de code. Si vous lancez Claude Code dans plusieurs volets (panes) herdr, chacun avec un compte ccam différent, deux choses se passent mal sans aide. La barre latérale affiche chaque volet comme `claude`, et vous ne savez pas quel compte un volet utilise. Et quand herdr redémarre avec son intégration de Claude Code installée, il rouvre chaque volet avec un simple `claude --resume <id>`, qui utilise `~/.claude` au lieu du dossier du compte : la conversation reste introuvable ou s'ouvre sous le mauvais compte.

Le plugin `ccam-herdr` corrige les deux. Il indique à herdr le compte avec lequel chaque volet tourne (la barre latérale affiche `claude · work`) et la commande qui rouvre la conversation avec ce compte.

## Mise en place

Il vous faut herdr 0.9.2 ou plus récent, qui accepte une commande de restauration venant d'un programme, et une version de ccam qui inclut `ccam hook herdr` (postérieure à la 0.19.0). Lancez `ccam update` pour obtenir la dernière version de ccam, puis installez le plugin dans Claude Code :

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Le plugin ajoute des hooks pour `SessionStart` et `Stop` qui exécutent `ccam hook herdr`, donc `ccam` doit se trouver dans le `PATH` que voit Claude Code. Installez-le une seule fois : les comptes qui partagent leurs extensions par un groupe, comme le fait le groupe `default`, le chargent tous, et `ccam ext` indique lesquels ([plugin Claude Code](/docs/install#claude-code-plugin)). Rien d'autre ne change : il n'y a pas de réglage à activer, et une session qui n'est pas dans un volet herdr n'est pas touchée.

## Démarrer des sessions dans les volets

Lancez ccam dans un volet herdr comme d'habitude :

```sh
ccam work
ccam side --model opus
ccam "$(ccam pick)"
```

`ccam work` démarre le compte `work`. `ccam "$(ccam pick)"` démarre le compte qui a le plus de marge, si bien que les volets ouverts l'un après l'autre se répartissent sur vos comptes ([Choisir un compte pour les scripts](/features/pick)). En quelques secondes, le nom du volet dans la barre latérale de herdr passe de `claude` à `claude · work`, le même texte que ccam met dans le titre du terminal. herdr retire le nom quand Claude Code se termine.

## Ce que la restauration rétablit

Une fois qu'un tour est terminé, herdr sait comment rouvrir le volet. Quand vous redémarrez herdr, il exécute cette commande dans le dossier du volet, qui est celui auquel la conversation appartient :

```console
ccam run work --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

La conversation s'ouvre sous `work`, et la session revient comme elle était :

- **Mode de permission et niveau d'effort.** Le mode dans lequel la session se trouvait à la fin du tour, y compris un mode que vous avez changé avec Shift+Tab, et son niveau d'effort. `default` est aussi écrit explicitement, pour que le paramètre `permissions.defaultMode` du compte ne donne pas à la session restaurée un autre mode.
- **Options de démarrage que `--resume` ne rétablit pas.** Les options que vous avez données au démarrage de la session, comme `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` et les options d'outils et de prompt système. Le prompt, `--worktree` et les options qui choisissent une conversation sont écartés. Les serveurs MCP partagés n'ont pas besoin d'option dans la commande, car `ccam run` les ajoute de nouveau.
- **Le mode bypass seulement si la session pouvait y entrer.** Il revient si la session a démarré en mode `bypassPermissions` (`--dangerously-skip-permissions` ou `--permission-mode bypassPermissions`) ou avec `--allow-dangerously-skip-permissions`. Une session démarrée sans ces options est restaurée sans bypass, quoi que dise le fichier de conversation. ccam le lit dans les options de démarrage du processus Claude Code lui-même, et non dans l'entrée du hook, ses variables d'environnement ou le fichier de conversation, qu'une commande exécutée dans la session pourrait falsifier ou modifier.
- **Windows rétablit moins.** ccam n'y peut pas lire les options de démarrage d'un autre processus, donc la commande porte le mode de permission et le niveau d'effort, mais aucune option de démarrage et jamais bypass.

ccam construit la commande comme pour un passage à un autre compte (`relay`, `auto_switch`) : une restauration et un passage traitent donc les mêmes options de la même façon. Si une option dépasse les limites de herdr pour une commande de restauration (un `'` dans un prompt système, ou plus de 64 arguments), la commande ne garde que le mode et le niveau d'effort.

## Limites

- **Avant la fin du premier tour.** Claude Code écrit le fichier de conversation après votre premier prompt, et une conversation qui n'existe pas ne peut pas être reprise. Un redémarrage de herdr avant ne restaure pas le volet. Le nom dans la barre latérale, lui, est déjà là.
- **Juste après `/clear`.** La nouvelle session n'a pas encore de fichier de conversation, donc herdr garde la commande de la conversation d'avant `/clear` jusqu'à la fin du tour suivant. Un redémarrage entre-temps ouvre l'ancienne conversation.
- **Un volet où Claude Code s'était déjà terminé.** herdr peut ignorer le nom envoyé quand une nouvelle session démarre dans un tel volet. Le nom apparaît après la fin du premier tour.
- **Une session ouverte avec `--resume` ou `--continue`.** ccam envoie la commande au démarrage, mais herdr n'a peut-être pas encore remarqué Claude Code et la refuse. La fin du premier tour l'envoie de nouveau. Un redémarrage avant ne restaure pas le volet.
- **Sessions `claude -w`.** Claude Code range la conversation sous le worktree, et herdr exécute la commande de restauration dans le dossier du volet, donc `--resume` peut ne pas la trouver. L'option `--worktree` n'est pas reprise.
- **herdr plus ancien.** Avant la 0.9.2, herdr ignore la commande de restauration.

Ces points suivent la documentation et le code source de herdr 0.9.5. herdr peut changer la façon dont il accepte les signalements.

## L'intégration herdr pour Claude Code

Avec ccam, vous n'avez pas besoin de `herdr integration install claude`, et mieux vaut ne pas l'utiliser. Les deux rouvriraient un volet, la commande de ccam en premier. Mais un volet que ccam n'a pas encore signalé, comme un volet qui attend la fin de son premier tour, retomberait sur le `claude --resume` propre à herdr, qui s'ouvre sous `~/.claude`, peut-être avec le mauvais compte.

La commande `herdr agent start --kind claude` tape `claude` dans le shell du volet, donc elle ne passe pas par ccam : ce volet n'a ni compte, ni nom dans la barre latérale, ni commande de restauration de ccam. Ouvrez plutôt un volet et lancez `ccam <name>` dans son shell. Pour confier une tâche à un autre compte dans un volet, utilisez `ccam agent --pane` ([ci-dessous](#agents-on-other-accounts-in-a-pane)).

## Agents sur d'autres comptes dans un volet

Depuis une session Claude Code dans un volet herdr, `ccam agent --pane "<task>"` exécute la tâche comme un Claude Code interactif dans un nouveau volet à côté du vôtre, avec l'un de vos comptes, y compris celui de la session. La barre latérale nomme le volet `claude · <account> · agent`, vous répondez dans le volet aux demandes de permission de l'agent, et herdr affiche une notification quand il vous attend. Il ne faut que herdr et ccam, pas le plugin `ccam-herdr`. ccam ne donne à herdr aucune commande de restauration pour ces volets : après un redémarrage de herdr, `ccam agent --pane --resume <id>` poursuit la conversation. [Dans herdr](/features/agent#in-herdr) en décrit le fonctionnement.

## Ce que fait ccam

La commande `ccam hook herdr` s'exécute au début d'une session et à la fin de chaque tour :

1. Le hook vérifie qu'il s'exécute dans un volet herdr (`HERDR_ENV=1`, `HERDR_PANE_ID` et `HERDR_BIN_PATH` définis). Hors de herdr, il s'arrête avant de lire quoi que ce soit.
2. Il s'arrête pour une session devant laquelle personne n'est assis (`claude -p`, sessions en arrière-plan), pour les workers de `ccam agent` (`ccam agent --pane` définit lui-même le nom de son volet dans la barre latérale), pour le tour d'un sous-agent et pour une session que ccam n'a pas lancée.
3. Il signale le nom du volet à herdr : `herdr pane report-metadata … --display-agent "claude · work"`.
4. Si le fichier de conversation existe et appartient au compte, il construit la commande de restauration à partir du mode de la session, de son niveau d'effort et des options de démarrage du processus Claude Code, puis la signale : `herdr pane report-agent-session … -- ccam run work --resume <id> …`.

Le hook ne parle à herdr que par le programme `herdr`, laisse 2 secondes à chaque appel, ignore tout échec et n'affiche jamais rien, si bien qu'un herdr absent ou lent n'apparaît jamais comme une erreur de hook. Il ne définit que le nom et la commande de restauration. L'état que herdr affiche pour l'agent (en cours, inactif, bloqué) reste celui de herdr, tiré de l'écran. Quand herdr voit Claude Code se terminer, il abandonne les deux. herdr accepte de nouveau le même signalement sans rien changer, donc le répéter à chaque tour est sans danger, et c'est ainsi qu'un signalement refusé a une nouvelle chance.

## Problèmes et solutions

### Une erreur de hook apparaît à chaque début de session et à chaque fin de tour

Le plugin est plus récent que votre ccam, qui ne connaît pas encore `ccam hook herdr` (`ccam hook --help` montre les hooks de votre ccam). Lancez `ccam update`.

### La barre latérale affiche toujours `claude`

Vérifiez que `echo $HERDR_ENV` affiche `1` dans le volet, que vous avez démarré la session avec `ccam <name>` (un `claude` lancé seul ne passe pas par ccam) et que le compte charge le plugin : `ccam ext` l'indique. Dans un volet où Claude Code s'était déjà terminé, le nom apparaît à la fin du premier tour ([Limites](#limits)).

### Après un redémarrage, le volet s'est ouvert avec le mauvais compte, ou ne s'est pas ouvert

La conversation n'avait pas encore de tour terminé, ou herdr est plus ancien que la 0.9.2, ou l'intégration propre à herdr pour Claude Code a rouvert un volet que ccam n'avait pas encore signalé ([ci-dessus](#the-herdr-integration-for-claude-code)). Pour continuer à la main, lancez `ccam work --resume` dans le dossier du volet.

### Il manque une option à la session restaurée

La commande porte les options avec lesquelles le processus Claude Code a été démarré. Une option que vous avez définie plus tard, par exemple avec `/add-dir`, n'en fait pas partie. Une commande qui enfreint les règles de herdr (voir [Ce que la restauration rétablit](#what-a-restore-brings-back)) ne garde que le mode et le niveau d'effort.

## Voir aussi

- [Changer de compte](/features/launch)
- [Sous-agents sur d'autres comptes : dans herdr](/features/agent#in-herdr)
- [Choisir un compte pour les scripts](/features/pick)
- [Continuer quand la limite est atteinte](/features/next)
- [Installer ccam](/docs/install)
