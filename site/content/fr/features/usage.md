---
title: "Utilisation de tous les comptes"
description: "ccam usage affiche les limites sur 5 heures, hebdomadaires et par modèle de tous vos comptes Claude Code ; ccam statusline montre le compte et son utilisation."
updated: 2026-12-30
order: 3
translation: machine
sourceHash: "2df40c687862"
---

`ccam usage` indique, pour tous les comptes à la fois, quelle part de chaque limite est consommée : la limite sur 5 heures, la limite hebdomadaire et la limite hebdomadaire propre à chaque modèle (comme Fable). Consultez-le avant de lancer une longue tâche, ou quand Claude Code annonce qu'une limite approche, pour voir quel compte a encore de la marge. Pendant que vous travaillez, `ccam statusline` affiche le nom du compte et son utilisation dans la ligne d'état de Claude Code. Pour connaître les jetons et les coûts estimés derrière cette utilisation, `ccam ccusage` exécute [ccusage](https://ccusage.com) sur les conversations de tous les comptes ([voir plus bas](#tokens-and-costs-ccam-ccusage)).

## Utilisation

### Tous les comptes à la fois

```sh
ccam usage
ccam u
```

`ccam usage`, ou `ccam u` en abrégé, interroge tous les comptes et montre quelle part de chaque limite chacun a consommée. La commande ne prend aucun argument et accepte `--dry-run`, puisqu'elle ne modifie rien d'autre que son propre cache.

```console
$ ccam usage
 1 personal  9h 36m ago (cached)
   5-hour   ░░░░░░░░░░░░░░░░░░░░   0%
   Weekly   ██████████████░░░░░░  70%  resets in 2d 16h
   Fable    ██░░░░░░░░░░░░░░░░░░  12%  resets in 2d 16h
 2 work      just now (cached)
   5-hour   █████░░░░░░░░░░░░░░░  24%  resets in 2h 29m
   Weekly   ████████░░░░░░░░░░░░  41%  resets in 3d 11h
   Fable    ███████████░░░░░░░░░  55%  resets in 5d 2h
 3 side      access token expired; `ccam side` renews it when it starts
→ Most headroom: personal   (open it with ccam next --auto)
```

Chaque compte a une ligne avec son numéro, son nom et l'âge de ses chiffres ; `(cached)` signifie qu'ils viennent d'un fichier enregistré, et non du point de terminaison. En dessous, une ligne par limite affiche une barre de 20 cases, le pourcentage et le temps restant avant la réinitialisation de la fenêtre : `5-hour`, `Weekly` (tous modèles confondus), puis la fenêtre hebdomadaire propre à chaque modèle, comme `Fable`. Une fenêtre que le compte n'a pas affiche `-`. Un pourcentage passe au jaune à 80 % et au rouge à 100 %. Dans un terminal, tous les comptes apparaissent d'emblée avec `fetching…`, et leurs lignes se dessinent à mesure qu'ils répondent.

Si Claude Code a refusé une requête parce qu'une fenêtre était pleine, cette fenêtre affiche 100 % jusqu'à sa réinitialisation, sauf si une consultation faite au moins 5 minutes après la limite y montre de nouveau de la marge ([le relevé de limite](#the-limit-record)).

Un compte non connecté affiche `not logged in → ccam login <name>`, et un compte à clé d'API affiche `no limits (API)`. Les connexions expirées sont traitées [plus bas](#expired-logins).

La dernière ligne, affichée seulement si vous avez plus d'un compte, nomme le compte qu'ouvrirait [`ccam next --auto`](/features/next), selon des règles presque identiques : `auto_max_usage`, `auto_strategy`, les [priorités](/docs/account-selection#priority) avec `use_priority = true`, les sessions en cours et l'organisation du dernier compte utilisé, et jamais un compte dont une fenêtre est à 100 % ([Comment ccam choisit un compte](/docs/account-selection#choosing-by-usage)). Contrairement à `ccam next --auto`, elle ne vérifie pas la connexion : elle peut donc nommer un compte dont la connexion a expiré. Avec la stratégie par défaut, `headroom`, elle indique `→ Most headroom: <name>` ; avec `expiring`, `expiring-weekly` ou `balance`, ou quand une priorité a décidé du choix, elle donne la raison, par exemple `→ next --auto picks personal: its 5-hour window resets first, in 1h 12m (40% of its 5 hours used)`. Pour poursuivre votre travail avec ce compte quand vous atteignez une limite, voir [Continuer quand la limite est atteinte](/features/next) et [Changement automatique de compte](/features/auto-switch).

### Suivre les chiffres en continu

```sh
ccam usage --watch
ccam usage --watch=10
```

`--watch` redessine le rapport toutes les 60 secondes jusqu'à ce que vous appuyiez sur Ctrl+C, et `--watch=10` toutes les 10 secondes. Une valeur de 0 ou moins signifie aussi 60. La valeur se place après `=` : `--watch 10` est refusé, avec une indication.

### Les comptes qui ont de la marge en premier

```sh
ccam usage --usable-first
```

`--usable-first` liste d'abord les comptes qui ont de la marge, puis ceux qui sont à une limite, en commençant par celui qui redeviendra utilisable le plus tôt, puis ceux dont l'utilisation est inconnue. Sans cette option, les comptes sont classés par numéro.

Une ligne hebdomadaire se termine par `ahead of pace` quand le compte a consommé au moins 15 points de plus de sa semaine que la part de la semaine écoulée. Elle ne s'affiche pas pendant le premier jour de la semaine.

### Détails et JSON

```sh
ccam usage -v
ccam usage --json
```

`-v` (`--verbose`) ajoute sous chaque compte une ligne `source:` qui indique d'où viennent ses chiffres (le point de terminaison d'utilisation, Claude Code, la ligne d'état, un fichier enregistré, ou la limite d'utilisation signalée par Claude Code). Quand un relevé de limite remplace les chiffres, une ligne comme `Weekly full: Claude Code reported the usage limit 1h 0m ago, so 100% until the reset` suit.

`--json` affiche les rapports en JSON, pour les scripts : `name`, `slot`, `status`, `limits` (avec `credits` quand le compte a des crédits d'utilisation activés), `source`, `at`, `error`, ainsi que `limited` et `limited_windows` quand un relevé de limite met des fenêtres à 100 %. Sans aucun compte, la commande affiche `[]`.

### Choisir la provenance des chiffres

```sh
ccam usage --source cache
ccam usage --source claude
ccam usage --no-cache
```

`--source` détermine comment ccam obtient les chiffres :

- `live` interroge le point de terminaison d'utilisation avec la connexion de chaque compte. C'est la valeur par défaut, sauf si `usage_source` en décide autrement dans `config.toml`.
- `claude` laisse Claude Code consulter l'utilisation : ccam n'envoie alors aucun jeton ([voir plus bas](#usage-from-claude-code-itself)).
- `cache` n'affiche que les chiffres enregistrés, sans aucune requête réseau.

Toute autre valeur échoue avec `--source must be live, claude or cache`. Une consultation de moins de 60 secondes est réutilisée plutôt que relancée ; `--no-cache` interroge malgré tout, sauf pour un compte auquel le point de terminaison a demandé d'attendre après trop de requêtes ([D'où viennent les chiffres](#where-the-numbers-come-from)).

### L'utilisation vue par Claude Code lui-même

Avec `usage_source = "claude"` en haut de `config.toml` (au-dessus du premier `[[group]]`, `[[profile]]` ou `[[folder]]`), ou avec `--source claude`, ccam ne lit pas du tout le jeton de connexion. Pour chaque compte, il lance `claude -p --input-format stream-json --output-format stream-json --verbose --safe-mode --no-session-persistence` dans le dossier du compte et envoie la requête `get_usage` de Claude Code sur l'entrée standard (Claude Code 2.1.270 ou plus récent). Claude Code consulte l'utilisation avec sa propre connexion et répond avec les fenêtres de 5 heures, hebdomadaire et par modèle.

`--safe-mode` empêche les hooks, les serveurs MCP et les plugins du compte de démarrer, et aucune session n'est enregistrée. Chaque compte demande un démarrage de Claude Code (environ une seconde) : cette source est donc plus lente que `live`. Tous les comptes sont interrogés en même temps, chacun avec un délai maximal de 20 secondes, et le cache de 60 secondes s'applique comme d'habitude.

Une connexion dont le jeton d'accès a expiré, ou expire dans les 5 minutes, a droit à 50 secondes : Claude Code renouvelle ce jeton au démarrage, et un renouvellement interrompu peut faire perdre la connexion. Si ccam abandonne une consultation, il accorde 5 secondes de plus à un tel renouvellement, puis demande à Claude Code de se terminer avec SIGTERM ; Claude Code attend alors 2 secondes de plus pour achever un renouvellement déjà commencé (Windows n'a pas de SIGTERM : le processus y est donc arrêté net).

Une connexion entièrement expirée affiche `` login expired → `ccam login <name>` `` sans que Claude Code soit lancé. Claude Code présente cette requête comme expérimentale : s'il cesse d'y répondre, ccam affiche les chiffres enregistrés et `ccam doctor` le signale. Quand Claude Code répond que sa propre consultation a échoué, ccam affiche les chiffres enregistrés avec `the usage endpoint gave Claude Code no usage (it may be refusing lookups for now)`, et non une offre sans limites.

Avec `--dry-run`, ccam ne lance pas Claude Code, qui écrirait dans le dossier du compte ; il affiche plutôt les chiffres enregistrés. `usage_source` accepte `live` ou `claude` ; `cache` n'existe que pour `--source`.

### Utilisation depuis un autre ordinateur

```sh
ccam usage --json | ssh laptop ccam usage import - --hold 10m
```

Quand plusieurs ordinateurs font tourner les mêmes comptes, l'un d'eux peut consulter l'utilisation pour tous. `ccam usage import` lit la sortie de `ccam usage --json` dans un fichier, ou sur l'entrée standard avec `-`, et associe les comptes par adresse e-mail et organisation. Aucune connexion n'est lue ni envoyée. `--hold 10m` empêche l'ordinateur récepteur de consulter lui-même ces comptes pendant 10 minutes (une heure au plus) ; `--hold 0` met fin à cette pause. Une sortie vieille de plus d'une heure est refusée, et une limite que Claude Code a signalée sur l'ordinateur récepteur est conservée.

## Connexions expirées

Un jeton d'accès dure quelques heures, et Claude Code le renouvelle à son démarrage. `ccam usage` ne le renouvelle pas à votre place, car renouveler une connexion pendant qu'une session Claude Code l'utilise pourrait déconnecter cette session. Un compte dont le jeton d'accès a expiré affiche ``access token expired; `ccam <name>` renews it when it starts``, au-dessus de ses chiffres enregistrés s'il en a : lancez-le une fois avec `ccam <name>`, et Claude Code renouvellera le jeton, ou passez `--refresh`. Le [tableau de bord](/features/dashboard) renouvelle les jetons expirés comme le fait `--refresh`. Une connexion entièrement expirée, parce que son jeton de renouvellement a expiré ou que Claude Code l'a effacée après un refus du serveur, affiche `` login expired → `ccam login <name>` `` et demande une nouvelle connexion.

```sh
ccam usage --refresh
```

`--refresh` renouvelle les jetons d'accès expirés. Une connexion stockée dans le trousseau macOS est renouvelée par Claude Code, que ccam démarre un instant dans le dossier du compte : cela fonctionne donc aussi pour les comptes en cours d'exécution et les comptes importés, et prend en général quelques secondes (50 au plus). Toute autre connexion, ccam la renouvelle lui-même, mais seulement pour les comptes sans session Claude Code en cours, quelle que soit la façon dont cette session a été lancée, et jamais dans un `~/.claude` importé ; cela peut prendre jusqu'à 30 secondes ([Renouveler les jetons](#renewing-tokens)). Comme il réécrit les jetons de connexion, il ne se combine pas avec `--dry-run` : `--dry-run cannot be combined with --refresh, which rewrites login tokens`.

## L'utilisation dans la ligne d'état

```sh
ccam statusline install
```

Claude Code affiche alors le nom du compte et son utilisation dans la ligne d'état, par exemple :

```text
[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h
```

Chaque fenêtre a une barre de 8 cases, remplies par huitièmes de case, puis son pourcentage et, après `↻`, le temps restant avant sa réinitialisation (`42m`, `1h52m`, `4d3h`). La barre et le pourcentage sont verts sous 70 %, jaunes à partir de 70 % et rouges à partir de 90 % ; avec `NO_COLOR` défini, ils n'ont pas de couleur. `Fable` est la limite hebdomadaire Fable du compte, lue dans les chiffres que ccam a enregistrés pour ce compte (la ligne d'état n'interroge jamais le point de terminaison d'utilisation) ; elle n'apparaît que si ces chiffres l'incluent et que sa réinitialisation n'est pas passée. ccam l'estompe quand ces chiffres datent de plus d'une heure, sauf si le [relevé de limite](#the-limit-record) la maintient à 100 % ; l'atténuation reste sous `NO_COLOR`, pour qu'un vieux chiffre ne passe pas pour récent. À partir de 90 %, la ligne suggère aussi `→ ccam next --auto --continue`, sauf si elle enveloppe votre propre commande de ligne d'état. Si un compte a déjà une commande de ligne d'état, ccam la conserve et place le nom du compte devant. La ligne d'état enregistre aussi ses chiffres, que `ccam usage` utilise quand le point de terminaison ne répond pas ([le collecteur de la ligne d'état](#the-status-line-collector)).

`ccam statusline install` n'accepte aucune option ; elle inscrit la commande `ccam statusline` dans le `settings.json` de chaque compte. Celle-ci lit sur l'entrée standard le JSON de ligne d'état de Claude Code, et sa seule option est `--wrap <command>` : une commande de ligne d'état existante, dont la première ligne de sortie reçoit le nom du compte en tête. Les deux refusent `--dry-run` avec `` --dry-run is not supported by `ccam statusline`; nothing was changed ``.

## Jetons et coûts : `ccam ccusage`

`ccam usage` indique quelle part de chaque limite un compte a consommée. [ccusage](https://ccusage.com), lui, compte les jetons et les coûts estimés dans les journaux de conversation de Claude Code. Utilisé seul, il ne cherche ces journaux que dans `~/.claude` et `~/.config/claude` (ou dans les dossiers que désigne `CLAUDE_CONFIG_DIR`) : le seul compte ccam qu'il peut voir est donc un compte importé sur place dans `~/.claude`. `ccam ccusage` l'exécute avec `CLAUDE_CONFIG_DIR` pointant vers les dossiers de tous les comptes qui ont des conversations, si bien qu'un seul rapport les couvre tous :

```sh
ccam ccusage
ccam ccusage daily --breakdown
ccam ccusage claude monthly --json
```

Sans argument, `ccam ccusage` affiche le rapport quotidien de ccusage pour tous les comptes. ccam lit d'abord ses propres options ; à partir du premier autre argument, tout est transmis à ccusage tel que vous l'avez tapé : `daily --breakdown` ajoute le coût par modèle, et `claude monthly --json` ne couvre que Claude Code, par mois, en JSON. `ccam ccusage -- --help` affiche l'aide de ccusage lui-même. Le seul argument que ccam peut modifier est `--config`, pour `bun x` et `npx` (voir plus bas).

```sh
ccam ccusage -a work blocks --active
ccam ccusage -a work,side weekly
```

`-a` (`--account`) limite le rapport aux comptes que vous indiquez, par nom ou par numéro, séparés par des virgules ou en répétant l'option. `blocks --active` affiche le bloc de 5 heures en cours ; comme chaque compte a le sien, nommez un seul compte pour ce rapport.

Quand Bun est dans le `PATH`, ccam exécute `bun x --bun ccusage` : Bun lance le `ccusage` que vous avez installé, ou le récupère depuis npm, sans démarrer Node.js. Sans Bun, ccam exécute `ccusage` s'il est installé, sinon `npx ccusage@latest`, qui le récupère. Bun et `npx` démarrent dans le dossier propre à ccam (`~/.local/state/ccam/ccusage`), et non dans le dossier où vous êtes : un projet qui s'y trouve ne peut donc pas choisir ce qu'ils exécutent au moyen de son `node_modules/.bin`, d'un `bin` dans son `package.json` ou d'un registre dans son `.npmrc`. `ccam --dry-run ccusage` affiche la commande qu'il exécuterait, avec le `cd` vers ce dossier, au lieu de l'exécuter. Si aucun des trois n'est disponible, ccam vous invite à installer Node.js, Bun ou ccusage. Sous Linux et macOS, ccusage prend la place de ccam ; sous Windows, ccam l'attend et se termine avec son code de sortie. Sous WSL, ccam ignore un `ccusage`, `bun` ou `npx` situé sur un lecteur Windows, qui s'exécuterait comme un programme Windows, sans accès aux dossiers des comptes ; quand un `ccusage` de Windows y vient en premier, ccam démarre celui qui est installé sous Linux, ou laisse Bun en récupérer un.

- Le rapport couvre les comptes dont le dossier contient des conversations (un dossier `projects`). Une conversation que des comptes partagent par un groupe n'est comptée qu'une fois.
- Avec `-a`, un compte qui partage son historique par un groupe apporte les conversations de tout le groupe, et ccam précise de quels comptes elles viennent : `ccam: work shares its conversation history with personal, so the report counts their conversations too`.
- ccusage inclut aussi les autres outils de code qu'il trouve, comme Codex, sauf si vous en nommez un : `ccam ccusage claude daily` ne porte que sur Claude Code.
- Lancé par ccam, ccusage ne lit ses paramètres (`ccusage.json`) que dans `./.ccusage` et dans les dossiers des comptes. `--config` désigne un autre fichier : `ccam ccusage daily --config ~/.config/claude/ccusage.json`. Comme Bun et `npx` démarrent dans le dossier propre à ccam, ccam leur passe `./.ccusage/ccusage.json` avec `--config` quand ce fichier existe et que vous n'en désignez aucun, et transforme un `--config` relatif en chemin complet. ccusage lit alors les autres chemins relatifs, comme `--pi-path`, depuis le dossier de ccam : indiquez-les donc en entier.
- ccusage lirait un dossier dont le chemin contient une virgule comme deux dossiers : ccam le refuse donc et nomme le compte en cause ; laissez ce compte de côté avec `-a`.
- `ccusage` est une commande de ccam : un compte nommé ccusage se lance donc avec `ccam run ccusage`, ce que `ccam doctor` rappelle.

## Jetons par prompt : `ccam tokens`

```sh
ccam tokens
ccam tokens --hours 72 --limit 0
ccam tokens -a work --json
```

`ccam tokens` compte les jetons envoyés et reçus au cours des dernières 24 heures, d'abord par compte, puis pour chacun des 25 derniers prompts, d'après les conversations présentes sur cet ordinateur. `--hours` remonte plus loin, `--limit` fixe le nombre de prompts listés (0 pour les totaux seulement), et `-a` se limite à un compte. La commande affiche des nombres, des heures, des modèles et des noms de dossiers de projet, jamais le texte d'un prompt ni d'une réponse. Elle n'a besoin d'aucun autre programme ; pour des rapports par jour, par semaine ou par mois, utilisez `ccam ccusage`. L'[onglet Tokens](/features/dashboard#the-tokens-tab) du tableau de bord montre les jetons par heure et par jour, pour suivre l'évolution dans le temps.

`COST` est ce que les jetons coûtent en dollars américains aux prix catalogue de l'API Claude, requête par requête : l'entrée, les lectures du cache, les écritures dans le cache et la sortie, au prix du modèle qui a répondu. C'est une estimation pour comparer ; un abonnement n'est pas facturé selon ce montant. Un `+` après le montant signale qu'il omet des requêtes adressées à un modèle dont ccam ne connaît pas le prix, et un `-` que c'est le cas de toutes. Les prix sont fournis avec ccam : `ccam update` apporte donc ceux des nouveaux modèles.

Quand des comptes partagent leur historique, ccam se fie au compte que Claude Code a inscrit dans la conversation et à sa propre note de chaque conversation qu'il a déplacée. Les requêtes dont aucun des deux n'indique le compte sont listées avec `?`. Une conversation que vous reprenez à la main avec un autre compte compte toujours pour le compte avec lequel elle a commencé.

## Fonctionnement

### D'où viennent les chiffres

Les chiffres proviennent de trois sources :

- Le point de terminaison d'utilisation d'Anthropic, `GET https://api.anthropic.com/api/oauth/usage`, appelé avec la propre connexion de chaque compte. Il n'est pas documenté publiquement et peut changer ; `ccam doctor` vous prévient quand son format change.
- Les valeurs que Claude Code transmet à sa commande de ligne d'état, et que `ccam statusline` enregistre.
- La consultation faite par Claude Code lui-même, avec `usage_source = "claude"` ([voir plus haut](#usage-from-claude-code-itself)).

ccam interroge tous les comptes en même temps, chacun par sa propre consultation, et redessine les lignes d'un compte dès que celui-ci répond. La connexion au serveur peut prendre jusqu'à 2 secondes, et chaque compte dispose de 3 secondes au total. Un compte qui échoue ou ne répond pas à temps affiche ses chiffres enregistrés : un compte lent ne retarde donc jamais les autres. ccam ne suit pas les redirections, qui enverraient le jeton ailleurs, et lit au plus 1 Mo de chaque réponse.

<!-- motion:usage-fetch -->

`personal` et `work` répondent à temps et affichent des chiffres à jour. `side` met plus de 3 secondes : ccam affiche donc ses chiffres enregistrés à la place. ccam dessine ensuite un bloc par compte et choisit le compte nommé sur la dernière ligne.

Pour chaque compte, ccam effectue ces vérifications dans l'ordre :

<!-- motion:usage-cache -->

1. Avec `--source cache`, il passe directement aux chiffres enregistrés.
2. Sauf avec `--no-cache`, un résultat en direct de `~/.local/state/ccam/usage/<name>.json` mesuré il y a moins de 60 secondes est réutilisé, et lu par rapport à l'heure actuelle : une fenêtre réinitialisée depuis affiche 0 %, et un fichier daté en avance sur l'horloge ne compte pas comme récent. Lancer `ccam usage` deux fois de suite ne coûte qu'une requête par compte.
3. ccam lit la connexion dans `.credentials.json` (ou dans le trousseau macOS) sans la modifier, et seulement sa partie `claudeAiOauth`. Sans connexion par abonnement, le compte affiche `not logged in`, ou `no limits (API)` quand `.claude.json` contient une clé d'API. Une connexion dont le jeton de renouvellement a expiré, ou que Claude Code a effacée, affiche `` login expired → `ccam login <name>` `` et n'est pas consultée.
4. Un jeton d'accès expiré n'est pas utilisé. Sans `--refresh`, le compte affiche ses chiffres enregistrés avec ``access token expired; `ccam <name>` renews it when it starts``.
5. Sinon, ccam appelle le point de terminaison. Un code 401 ou 403 compte comme une connexion expirée (`login expired: authentication failed (401)`), et tout autre statut, ou une réponse illisible, comme une erreur ; dans les deux cas, ccam se rabat sur les chiffres enregistrés. Une consultation interrompue par Ctrl+C indique `cancelled`. Un code 429 signifie que le point de terminaison a reçu trop de requêtes pour ce compte : ccam écrit `<name>.pause` avec l'heure à laquelle réessayer (`Retry-After`, ou 5 minutes, une heure au plus), affiche les chiffres enregistrés avec `rate limited by the usage endpoint; asking again after 15:10` et n'appelle plus le point de terminaison pour ce compte d'ici là, même avec `--no-cache`. Réessayer tout de suite ne ferait que prolonger la limite de débit.
6. Une réponse valide est écrite dans `<name>.json`, avec l'heure de la mesure.

Pour les chiffres enregistrés, ccam prend la consultation enregistrée la plus récente (`<name>.json`, ou `<name>.claude.json` pour celles de Claude Code) et, si `<name>.statusline.json` a été écrit après elle, y superpose les fenêtres de 5 heures et hebdomadaire de la ligne d'état ; les fenêtres par modèle, que la ligne d'état ne connaît pas, restent telles que la consultation les a enregistrées. Une fenêtre réinitialisée depuis l'enregistrement des chiffres affiche 0 %, car l'ancien pourcentage n'est plus valable. C'est pourquoi, dans l'exemple, `personal` affiche `0%` sans heure de réinitialisation.

Le point de terminaison a deux formats de réponse. Le plus récent contient un tableau `limits` avec des entrées `session` (5 heures), `weekly_all` et `weekly_scoped` (par modèle). L'ancien contient des objets `five_hour`, `seven_day`, `seven_day_opus` et `seven_day_sonnet`. ccam lit les deux : le tableau `limits` l'emporte, et les anciens objets complètent ce qu'il ne couvre pas. Une réponse sans aucune limite est traitée comme un changement de format, que `ccam doctor` vous signale.

### Le relevé de limite

Quand Claude Code arrête un tour à une limite d'utilisation, le hook du [plugin ccam](/docs/install#claude-code-plugin) lit la requête refusée dans la conversation : quelle fenêtre était pleine (5 heures, semaine, Opus, Sonnet ou Fable) et quand elle se réinitialise. Il l'écrit dans `~/.local/state/ccam/usage/<name>.limit.json`. ccam applique ce relevé par-dessus tout ce qu'il sait par ailleurs, quelle qu'en soit la source : chaque fenêtre du relevé compte pour 100 % jusqu'à sa réinitialisation, aussi anciens ou bas que soient les chiffres enregistrés. `ccam next --auto`, `ccam pick`, `--fallback` et [`auto_switch`](/features/auto-switch) ne choisissent donc pas ce compte de nouveau d'ici là.

Une limite peut prendre fin avant son heure de réinitialisation, par exemple quand vous utilisez une réinitialisation de limite (`/limit-reset` dans Claude Code). Une consultation du point de terminaison d'utilisation, par ccam ou par Claude Code, faite 5 minutes ou plus après la limite et qui montre cette fenêtre sous les 100 % l'emporte donc sur le relevé pour cette fenêtre. La ligne d'état ne compte pas. Ces 5 minutes évitent qu'un compte qui vient d'être refusé soit choisi de nouveau sur la foi de chiffres qui ne montrent pas encore la limite.

Quand rien d'autre n'est connu, le compte n'affiche que le relevé (`source: the usage limit Claude Code reported` avec `-v`). Le hook n'écrit pas de relevé pour les sessions sans surveillance (exécutions `-p` et sessions en arrière-plan), même si `ccam agent` enregistre les limites que ses propres exécutions atteignent. Il n'en écrit pas non plus pour une suspension décidée par une organisation (par exemple quand elle n'a plus d'utilisation disponible ou que la limite d'un groupe est de 0 $), que ses administrateurs peuvent lever à tout moment. `ccam login` vers un autre compte Claude efface le relevé ; supprimer le fichier l'efface aussi.

### Renouveler les jetons

Les jetons de renouvellement sont à usage unique : chaque renouvellement en fournit un nouveau et invalide l'ancien. Si ccam renouvelait la connexion pendant que Claude Code tournait avec le même compte, cette session serait déconnectée. `ccam usage` lit donc les jetons et ne les écrit jamais, sauf si vous passez `--refresh`.

ccam n'écrit jamais dans le trousseau macOS. Pour une connexion expirée qui s'y trouve, il démarre Claude Code dans le dossier du compte avec la requête décrite [ci-dessus](#usage-from-claude-code-itself) : Claude Code renouvelle la connexion à son démarrage, sous ses propres verrous, si bien que les sessions en cours du compte restent connectées. ccam interroge ensuite le point de terminaison d'utilisation avec le jeton renouvelé. Un seul renouvellement d'une connexion a lieu à la fois, et `ccam rename`, `remove` et `logout` refusent d'agir entre-temps. Après Ctrl+C, un renouvellement déjà commencé dispose de 5 secondes de plus avant que ccam demande à Claude Code de se terminer. Si la connexion est toujours expirée ensuite, le compte affiche `token not renewed: still expired after running Claude Code`.

Pour une connexion dans `.credentials.json`, ccam :

1. refuse les comptes enregistrés sur place avec `ccam import`, puisque `claude` lancé directement peut utiliser cette connexion à l'insu de ccam ;
2. prend un fichier de verrou, `~/.local/state/ccam/locks/profile-<name>.refresh.lock`, pour que deux processus ccam ne renouvellent jamais le même jeton ; tant que ce verrou est pris, le compte affiche `token not renewed: another ccam process is using this login right now (a refresh, rename, remove or logout)`. `ccam rename`, `remove` et `logout` prennent aussi ce verrou, et refusent d'agir pendant un renouvellement ;
3. sous le verrou, refuse si une session du compte est en cours, quelle que soit la façon dont elle a été lancée (par ccam, avec `claude` lancé directement, depuis un IDE, ou en session en arrière-plan, dont le démon renouvelle lui-même la connexion), et renonce à la requête si un autre processus a déjà renouvelé le jeton ;
4. n'envoie rien tant que Claude Code détient ses propres verrous de renouvellement dans le dossier du compte (`.oauth_refresh.lock`, `<folder>.lock`) : Claude Code est alors en train de renouveler cette connexion ;
5. envoie le jeton de renouvellement au point de terminaison des jetons et attend la réponse jusqu'à 30 secondes, le délai que Claude Code accorde à ses propres renouvellements. Une fois envoyée, une requête n'est jamais interrompue, même par Ctrl+C : le serveur a peut-être déjà remplacé le jeton de renouvellement, et seule sa réponse contient la nouvelle connexion. Ctrl+C ou la fermeture du terminal met fin aux autres consultations, et ccam quitte (avec le code 130 après Ctrl+C) une fois la réponse enregistrée ;
6. enregistre sous le verrou d'écriture de Claude Code (`.storage-write.lock`) et ne modifie que les champs de jeton de `.credentials.json`, dans son état du moment : ce que Claude Code a écrit entre-temps (une connexion MCP) reste, une connexion que Claude Code a renouvelée entre-temps est conservée, et une déconnexion n'est jamais annulée. Quand la réponse indique la durée de vie du nouveau jeton de renouvellement, ccam l'enregistre dans `refreshTokenExpiresAt`, comme le fait Claude Code.

Un renouvellement qui n'aboutit pas en donne la raison, sur la ligne du compte ou au-dessus de ses chiffres enregistrés : par exemple `token not renewed: a session is running`, ou `login may be lost: …` quand une requête a été envoyée mais que sa réponse n'a pas pu être utilisée ou enregistrée, avec le conseil d'exécuter `ccam login <name>` si Claude Code vous demande ensuite de vous connecter.

### Le collecteur de la ligne d'état

Claude Code exécute la commande de ligne d'état et lui envoie un document JSON par un tube. ccam y lit le nom du modèle et `rate_limits` :

<!-- motion:usage-statusline -->

1. ccam trouve le compte grâce à `CCAM_PROFILE`, qu'il définit quand il lance Claude Code, ou sinon en comparant `CLAUDE_CONFIG_DIR` aux dossiers des comptes.
2. ccam lit `rate_limits.five_hour` et `rate_limits.seven_day`. Le JSON ne contient pas de limites pour les comptes à clé d'API, ni avant la première réponse de la session ; rien n'est alors enregistré.
3. ccam écrit `~/.local/state/ccam/usage/<name>.statusline.json`, que `ccam usage` utilise quand le point de terminaison ne répond pas.
4. ccam affiche `[name] model  5h <bar> N% ↻<left>  7d <bar> N% ↻<left>`. Le modèle est omis quand il est inconnu, et une fenêtre est omise quand son utilisation est inconnue ; `Fable <bar> N% ↻<left>` les suit quand les chiffres enregistrés ont cette fenêtre (avec une réinitialisation non passée), et la partie `↻` est omise quand une fenêtre n'a pas de réinitialisation connue à venir. Avec `--wrap`, il exécute votre commande par `sh -c` avec la même entrée et affiche sa sortie comme Claude Code affiche une ligne d'état : chaque ligne non vide, avec `[name]` devant la première. Si la commande échoue, seul le nom du compte s'affiche. Sous Windows, ccam exécute la commande comme le fait Claude Code : avec Git Bash s'il est installé, sinon avec PowerShell.
5. Quand l'utilisation sur 5 heures ou sur la semaine atteint 90 % ou plus et qu'il existe un autre compte, une deuxième ligne, sous la première, affiche `→ ccam next --auto --continue`, par exemple `[work] Opus  5h ███████▌ 93% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`. La sortie d'une commande enveloppée ne reçoit pas cette suggestion.

La commande enveloppée n'a pas de limite de temps propre : Claude Code accorde 10 minutes à une commande de ligne d'état et arrête une exécution quand une mise à jour plus récente commence, si bien qu'une commande lente s'affiche comme elle le ferait sans ccam. Quand Claude Code met fin à ccam, la commande s'arrête aussi (sous Linux et macOS, avec tous les processus qu'elle a lancés).

`ccam statusline install` écrit `statusLine` dans le `settings.json` de chaque compte et conserve les autres clés de l'objet, comme `padding`, `refreshInterval` et `hideVimModeIndicator`. Quand un compte a déjà une commande de ligne d'état, ccam la conserve sous la forme `--wrap '<old command>'`, et sous Windows sous la forme `--wrap-base64 <base64>`, qui ne demande de guillemets dans aucun des deux shells. Si la ligne d'état lance déjà ccam (depuis un autre chemin, ou entre guillemets à la manière d'une ancienne version), ccam la remplace au lieu de l'envelopper, et garde la commande qu'elle enveloppe.

Sous Windows, le chemin de ccam est écrit avec des barres obliques et `~` pour le dossier personnel (`~/.local/bin/ccam.exe statusline`), ce que comprennent Git Bash comme PowerShell. Un chemin qui demande des guillemets est écrit en entier pour le shell qu'utilise Claude Code : `'…'` pour Git Bash, `& '…'` pour PowerShell. Un `settings.json` partagé par un groupe n'est écrit qu'une fois, par son lien, et tous les comptes du groupe en profitent. Relancer la commande affiche `(already set)` pour les fichiers qui utilisent déjà ccam.

## Sécurité et cas particuliers

- `ccam usage` ne modifie jamais les fichiers de jetons, sauf si vous passez `--refresh`. Quand un jeton d'accès a expiré, lancez le compte une fois avec `ccam <name>`, et Claude Code le renouvelle. Une connexion entièrement expirée demande `ccam login <name>`.
- `--refresh` ne touche jamais au fichier de connexion d'un compte en cours d'utilisation (même quand Claude Code a été lancé sans ccam) ni à celui d'un compte importé, et laisse à Claude Code les connexions du trousseau. Un renouvellement refusé affiche les chiffres enregistrés et la raison (`token not renewed: …`).
- Le point de terminaison d'utilisation n'est pas documenté publiquement et peut changer. Dans ce cas, vous voyez quand même les chiffres enregistrés, et `ccam doctor` signale le changement de format.
- Sans chiffres enregistrés ni réponse, la ligne du compte affiche `lookup failed:` et la raison, par exemple `no saved usage` avec `--source cache`.
- Les fichiers de cache ne contiennent que des pourcentages et des heures de réinitialisation, jamais de jetons.

## Voir aussi

- [Comment ccam choisit un compte](/docs/account-selection)
- [Continuer quand la limite est atteinte](/features/next)
- [Changement automatique de compte](/features/auto-switch)
- [Que faire quand Claude Code atteint sa limite](/guides/usage-limit-workflow)
- [Référence des commandes](/docs/commands)
