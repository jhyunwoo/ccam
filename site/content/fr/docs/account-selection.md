---
title: "Comment ccam choisit un compte"
description: "Sans nom de compte, ccam choisit selon le dossier, le tour de rôle ou l'utilisation. Les règles de ccam next, --fallback, ccam pick, ccam agent et auto_switch."
updated: 2026-12-27
order: 4
translation: machine
sourceHash: "c9b799d5ac8f"
---

Quand vous nommez un compte, par exemple avec `ccam work` ou avec un raccourci comme `ccwork`, ccam lance ce compte. Pour tous les autres lancements, ccam en choisit un pour vous selon l'une de ces trois règles : le dossier où vous êtes, le tour de rôle, ou la part de ses limites que chaque compte a déjà consommée. Cette page présente ces trois règles, indique quelle commande applique laquelle, présente les priorités que vous pouvez donner aux comptes et dit quels comptes ne sont jamais choisis.

## Les commandes qui choisissent pour vous

| Commande | Comment elle choisit | Autres organisations |
| --- | --- | --- |
| `ccam -p "…"`, `ccam run`, `ccam --dry-run` | Le compte du dossier, sinon le compte par défaut ([voir plus bas](#starting-without-an-account-name)) | Aucun choix : le compte est déjà fixé |
| `ccam next` | Le compte qui suit celui que vous avez utilisé en dernier ([à tour de rôle](#taking-turns)) | Oui ; avec `--continue`, seulement si `cross_org = true` |
| `ccam next --auto`, la touche `n` du tableau de bord | Le compte qui a le plus de marge ([selon l'utilisation](#choosing-by-usage)) | Seulement avec `--cross-org` ou `cross_org = true` |
| `ccam --fallback` | Le compte que vous nommez, ou celui du dossier ; une fois sa limite atteinte, le suivant selon l'utilisation ([détails](/features/next#run-again-at-the-limit)) | Seulement si `cross_org = true` |
| `ccam pick` | Selon l'utilisation, et les workers lancés ensemble reçoivent des comptes différents ([détails](#spreading-parallel-work)) | Seulement avec `--cross-org` ou `cross_org = true` |
| `ccam agent` | Selon l'utilisation, jamais le compte qui l'appelle, sauf avec `--pane` ([Dans herdr](/features/agent#in-herdr)) | Seulement avec `--cross-org` ou `cross_org = true` |
| [`auto_switch`](/features/auto-switch) | Selon l'utilisation, avec des conditions supplémentaires ([détails](#when-auto-switch-chooses)) | Jamais |
| `/ccam:switch` avec `relay = true` | Le compte que vous nommez, sinon selon l'utilisation | Vous pose d'abord la question |

**Sièges Team et Enterprise.** Avec les choix automatiques (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, la touche `n` du tableau de bord et, si vous l'activez, [`auto_switch`](/features/auto-switch)), ccam passe aussi d'un siège à l'autre au sein d'une même organisation Claude Team ou Enterprise, ce qui peut enfreindre les conditions d'Anthropic. Lisez la [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) et renseignez-vous auprès de votre organisation et d'Anthropic avant de vous y fier.

## Lancer sans nom de compte

Un lancement sans nom de compte utilise :

1. le compte défini avec [`ccam folder`](/features/folder) pour le dossier où vous êtes, ou pour le dossier parent le plus proche ;
2. sinon, le compte par défaut, que définit `ccam use` ;
3. s'il n'y a pas de compte par défaut, le compte qui a le plus petit numéro dans `ccam list`.

Ces lancements ne nomment aucun compte : `ccam -p "…"` et tout autre lancement dont le premier argument est une option de Claude Code, `ccam run` et `ccam --dry-run` employés seuls, et la première tentative de `ccam --fallback -p "…"`. Le tableau de bord (`ccam` seul) s'ouvre avec son curseur sur ce compte.

`ccam next` ne tient pas compte des dossiers. `ccam pick` ne se sert du compte du dossier que pour savoir dans quelle organisation rester.

## À tour de rôle

`ccam next` seul passe d'un compte à l'autre dans l'ordre des numéros. Chaque lancement par ccam écrit son heure dans `~/.local/state/ccam/last-used/<name>` : ccam sait ainsi quel compte vous avez utilisé en dernier. À partir de ce compte, il avance dans l'ordre des numéros, revient au début après le dernier et s'arrête sur le premier compte connecté :

<!-- motion:next-rotate -->

`work` est le dernier compte lancé : le parcours commence donc juste après lui. `side` n'a pas de connexion : ccam le saute et choisit `lab`. Si `lab` avait lui aussi été déconnecté, le parcours serait revenu au début, jusqu'à `personal` (`% len` dans le diagramme).

- Le tour de rôle ne revient jamais au compte de départ. Sans autre compte connecté, il s'arrête avec `no logged-in account other than <name>`.
- Il ne regarde pas l'utilisation et peut donc tomber sur un compte qui a atteint sa limite. `--auto` évite ce cas.
- Avec `--continue`, le parcours part du compte qui détient la conversation et saute les comptes d'une autre organisation, sauf si `cross_org = true` ([voir plus bas](#staying-in-one-organization)).
- Une simulation (`ccam --dry-run next`) n'enregistre aucun lancement et ne fait donc pas avancer le tour.
- Quand les [priorités](#priority) sont activées, le parcours suit d'abord la priorité, puis le numéro parmi les comptes de même priorité.

## Choisir selon l'utilisation

`ccam next --auto`, la touche `n` du tableau de bord, `--fallback`, `ccam pick`, `ccam agent`, `auto_switch` et le relais choisissent le compte qui a le plus de marge, c'est-à-dire celui à qui il reste la plus grande part de ses limites. ccam consulte l'utilisation de tous les candidats à la fois, comme [`ccam usage`](/features/usage), et juge chaque compte sur sa fenêtre de 5 heures et sa fenêtre hebdomadaire. Quand un modèle est indiqué (`--model` pour Claude Code, `ccam pick` ou `ccam agent`), la fenêtre hebdomadaire propre à ce modèle compte aussi (`opus`, `sonnet`, `haiku` ou `fable` dans le nom). Le relais et `auto_switch` tiennent compte du modèle de la conversation ; pour un `ccam next --continue --auto` que vous tapez vous-même, ajoutez le modèle après `--` (`-- --model opus`) pour qu'il soit pris en compte.

ccam répartit les comptes en trois niveaux :

<!-- motion:next-auto -->

1. **Marge** : chaque fenêtre est sous `auto_max_usage` (100 par défaut). La stratégie choisit parmi ces comptes.
2. **Au-dessus** : sous 100 %, mais à `auto_max_usage` ou au-delà. Ces comptes ne servent que si aucun compte n'a de marge, et c'est alors la stratégie `headroom` qui choisit. Quand le travail est réparti sur les comptes, un compte choisi il y a un instant passe en dernier, même s'il faut pour cela prendre un compte au-dessus de `auto_max_usage` ([voir plus bas](#spreading-parallel-work)).
3. **Plein** : une fenêtre à 100 %, ou une utilisation sur 5 heures que ccam ne connaît pas. Ces comptes ne sont jamais choisis, à une exception près : `--fallback`, ainsi que `ccam agent` lorsqu'il continue après une limite, essaient en dernier recours les comptes dont l'utilisation est inconnue.

Choisissez la stratégie dans l'onglet Settings du [tableau de bord](/features/dashboard) : elle est enregistrée comme `auto_strategy` dans `config.toml`. L'option `--strategy` la remplace pour une seule commande :

| Stratégie | Ce qu'elle prend | Utile pour |
| --- | --- | --- |
| `headroom` (par défaut) | Parmi les comptes à 3 points au plus de l'utilisation sur 5 heures la plus basse, celui qui a le moins entamé sa semaine. Un compte à 12 % l'emporte sur un compte à 10 % s'il a moins entamé sa semaine, mais pas un compte à 14 % | Avoir le plus de marge tout de suite |
| `expiring` | Le compte dont la fenêtre de 5 heures se réinitialise le plus tôt | Consommer le quota sur 5 heures avant qu'il ne se réinitialise sans avoir servi |
| `expiring-weekly` | Le compte dont la fenêtre hebdomadaire se réinitialise le plus tôt. Un compte dont la réinitialisation hebdomadaire est inconnue passe en dernier, et l'utilisation sur 5 heures départage les égalités | Consommer le quota hebdomadaire avant qu'il ne se réinitialise sans avoir servi |
| `balance` | Le compte auquel il reste le plus de quota hebdomadaire par jour d'ici la réinitialisation de sa semaine, en tenant compte des sessions ccam déjà en cours sur ce compte | Dépenser les quotas hebdomadaires de façon régulière sur plusieurs sessions |

Les chiffres suivent les règles de `ccam usage` : ceux de moins de 60 secondes sont réutilisés, et un compte qui ne répond pas, ou dont le jeton d'accès a expiré, est jugé sur ses chiffres enregistrés. Une fenêtre enregistrée dont l'heure de réinitialisation est passée compte pour 0 %. Avec la source `live` par défaut, la consultation de chaque compte dispose de 3 secondes et le choix ne renouvelle jamais de connexion ; avec `usage_source = "claude"`, Claude Code consulte lui-même les chiffres (jusqu'à 20 secondes, ou 50 quand le jeton est sur le point d'expirer) et renouvelle le jeton au démarrage.

Une fenêtre dans laquelle Claude Code a refusé une requête compte pour 100 % jusqu'à sa réinitialisation, quoi que disent les chiffres : le [plugin ccam](/docs/install#claude-code-plugin) enregistre la limite ([le relevé de limite](/features/usage#the-limit-record)). Un compte qui vient d'atteindre sa limite n'est donc pas choisi de nouveau avant sa réinitialisation, même si ses chiffres enregistrés sont anciens. Seule une consultation de l'utilisation faite au moins 5 minutes après la limite, et qui montre de la marge dans cette fenêtre, y met fin plus tôt, par exemple après une réinitialisation de limite (`/limit-reset` dans Claude Code).

Contrairement au tour de rôle, `--auto` peut choisir le compte que vous avez utilisé en dernier s'il a encore le plus de marge.

## Priorité

Vous pouvez dire à ccam quels comptes utiliser en premier. Donnez à un compte une priorité, un nombre entier supérieur ou égal à 1 : le nombre le plus bas est utilisé en premier. Les priorités ne comptent que tant que `use_priority = true`, vous pouvez donc les désactiver sans les perdre. Dans le [tableau de bord](/features/dashboard), `p` dans l'onglet Accounts définit la priorité du compte sélectionné et `Use priorities` dans l'onglet Settings active ou désactive les priorités ; ou modifiez `config.toml` :

```toml
use_priority = true

[[profile]]
name = "personal"
slot = 1
priority = 1   # used first

[[profile]]
name = "work"
slot = 2
priority = 2
```

- **Choix selon l'utilisation** : parmi les comptes qui ont de la marge (sous 100 %, avec une utilisation sur 5 heures connue), seuls ceux dont le numéro de priorité est le plus bas sont pris en compte. Un compte est utilisé jusqu'à ce qu'il soit plein, même au-delà de `auto_max_usage` ; `auto_max_usage` et la stratégie choisissent ensuite parmi les comptes de même priorité, comme ci-dessus. Quand tous les comptes du numéro le plus bas sont pleins, le numéro suivant est utilisé.
- **Tour de rôle** : `ccam next` seul parcourt les comptes par ordre de priorité, puis par numéro.
- Les comptes sans priorité passent après tous ceux qui en ont une.
- Quand la priorité a décidé du choix, le motif l'indique : `priority 1; 60% of its 5 hours used, the least`.
- L'option `--fallback` essaie en dernier les comptes dont l'utilisation est inconnue, dans le même ordre.
- La répartition du travail en parallèle s'applique toujours : un compte choisi au cours des 2 dernières minutes passe en dernier, quelle que soit sa priorité.

## Les comptes jamais choisis

`ccam next`, `--auto`, `--fallback`, `ccam pick`, `ccam agent` et `auto_switch` écartent :

- les comptes sans connexion valide : jamais connectés, déconnectés, ou dont la connexion a entièrement expiré (`ccam login <name>` y remédie) ;
- les comptes que vous avez exclus avec `ccam config set <name>.auto false`, ou avec `t` dans l'onglet Accounts du tableau de bord. `ccam <name>` les lance toujours, et `auto_switch` continue de faire quitter leurs propres sessions à une limite ;
- les comptes qui utilisent une clé d'API, connexions Console comprises, puisqu'ils n'ont pas de limites d'offre ([Comptes à clé d'API](/features/api)) ;
- pour les choix selon l'utilisation, les comptes à 100 % et ceux dont l'utilisation sur 5 heures est inconnue (voir toutefois le niveau Plein plus haut) ;
- les comptes qui utilisent un jeton obtenu par `claude setup-token`, sauf si vous autorisez les autres organisations, car ccam ne peut pas savoir à qui appartient l'abonnement du jeton ([Comptes à jeton setup-token](/features/api#setup-token-accounts)) ;
- pour `ccam agent`, le compte qui l'appelle, sauf avec `--pane` ([Dans herdr](/features/agent#in-herdr)).

La touche `n` du tableau de bord et la dernière ligne de `ccam usage` ne regardent que les chiffres d'utilisation, sans vérifier la connexion : elles peuvent donc nommer un compte dont la connexion a expiré. `ccam next --auto`, lui, l'écarte.

## Rester dans la même organisation

Les choix selon l'utilisation, ainsi que `ccam next --continue`, restent parmi les comptes du même type que celui que vous quittez : des sièges de la même organisation Claude Team ou Enterprise, ou des offres personnelles (Pro et Max). Un travail commencé sur un compte d'entreprise ne se poursuit donc pas sur un compte privé, ni l'inverse. Le compte que vous quittez est celui de la conversation avec `--continue`, celui utilisé en dernier pour `ccam next --auto`, celui du dossier pour `ccam pick`, le compte appelant pour `ccam agent` et le compte sous le curseur dans le tableau de bord.

- ccam connaît l'organisation de chaque compte grâce à son `.claude.json`, ou grâce à ce qu'a enregistré `ccam login` quand ce fichier ne l'indique pas. Un compte dont ccam ne peut pas déterminer l'organisation peut être associé à n'importe quel compte.
- Deux dossiers connectés au même compte Claude partagent ses limites : l'un ne prend donc jamais le relais de l'autre, même avec `cross_org`.
- Avec `--cross-org`, ou `cross_org = true` dans `config.toml`, ccam choisit aussi dans d'autres organisations. `--fallback` et la touche `n` du tableau de bord ne tiennent compte que de `cross_org = true`.
- `auto_switch` ne quitte jamais l'organisation, quelle que soit la valeur de `cross_org`.
- Après `/ccam:switch`, un passage à une autre organisation attend toujours votre accord ([détails](/features/next#inside-claude-code)).

Quand cette règle ne laisse aucun compte pour un choix selon l'utilisation, ccam l'indique : `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.

## Répartir le travail en parallèle

L'utilisation d'une nouvelle tâche met un moment à apparaître dans les chiffres : des workers lancés ensemble verraient donc tous le même compte comme celui qui a le plus de marge. `ccam pick` et `ccam agent` enregistrent chaque choix dans `~/.local/state/ccam/picks/<name>` et font passer après les autres les comptes choisis au cours des 2 dernières minutes. Des workers lancés ensemble reçoivent ainsi des comptes différents, tant que suffisamment de comptes ont de la marge. Quand tous les comptes qui ont de la marge ont été choisis récemment, les workers suivants sont répartis selon la marge qui reste à chaque compte, en tenant compte des choix récents ([Fonctionnement](/features/pick#how-it-works)). `auto_switch` enregistre de la même façon les changements de compte qu'il effectue.

Les choix se font un par un, sous un verrou (`~/.local/state/ccam/picks.lock`) : deux scripts qui démarrent ensemble voient chacun le choix de l'autre. Un choix ne réserve pas le compte ; donnez `--fallback` à une tâche qui doit survivre à une limite. La stratégie `balance` répartit elle aussi les sessions, puisque chaque session en cours est décomptée de son compte.

## Quand auto_switch choisit

[`auto_switch`](/features/auto-switch) choisit selon l'utilisation, comme `--auto` (`auto_max_usage`, `auto_strategy` et le modèle de la conversation), parmi les comptes du même type que celui qu'il quitte. Le compte doit en outre :

- être connecté avec une connexion que Claude Code peut renouveler ;
- ne pas être connecté au même compte Claude ;
- ne pas utiliser de clé d'API ;
- avoir une offre que ccam connaît ;
- ne pas avoir de crédits d'utilisation activés, d'après la consultation de l'utilisation que fait ccam lui-même ;
- avoir approuvé ce dossier dans Claude Code ;
- si la conversation tourne avec un agent, partager les agents du compte qu'elle quitte : ses dossiers `agents` et `plugins` et son `settings.json` doivent chacun être exactement les mêmes (grâce à un groupe), ou absents des deux côtés.

Un compte vers lequel une autre session est passée au cours des 2 dernières minutes vient après les autres. Le choix doit se faire en 6 secondes environ ; si les consultations de l'utilisation prennent plus de temps, la session reste où elle est. Avec `usage_source = "claude"`, `auto_switch` décide sur les seuls chiffres enregistrés ; comme ccam ne peut alors pas savoir si les crédits d'utilisation sont activés, il suppose qu'ils ne le sont pas.

## Quand aucun compte n'a de marge

Quand un choix selon l'utilisation ne trouve rien, ccam quitte avec le code 75 (`EX_TEMPFAIL`), pour qu'un script distingue « réessayer plus tard » d'un échec ; le tour de rôle, lui, s'arrête avec `no logged-in account other than <name>` et le code 1. ccam affiche `no logged-in account to pick` quand aucun compte n'est connecté, et `` no account with known usage and headroom (see `ccam usage`) `` quand chaque compte est plein ou que son utilisation est inconnue.

Avec `--wait`, `ccam next --auto`, `ccam pick` et `ccam agent` attendent au lieu de quitter. ccam patiente jusqu'à la première réinitialisation d'un compte plein (30 secondes après l'heure de réinitialisation, quand la consultation de l'utilisation montre la nouvelle fenêtre), affiche `ccam: no account has room; waiting until 15:10` et choisit de nouveau. Quand aucun compte n'indique l'heure de sa réinitialisation, il regarde de nouveau au bout de 10 minutes. `--wait` seul attend jusqu'à 5 heures, et `--wait=2h` fixe la limite ; la valeur se place après `=`. Si rien ne se libère à temps, ccam quitte avec 75. `--fallback` attend de la même façon, avec `--wait` placé avant le nom du compte ([détails](/features/next#run-again-at-the-limit)).

`auto_switch` n'attend jamais : quand aucun autre compte n'a de marge, Claude Code gère la limite comme d'habitude ([ce que vous voyez alors](/features/auto-switch#when-nothing-moves)).

## Réglages

Les réglages communs à tous les comptes se placent en haut de `config.toml`, au-dessus du premier `[[group]]`, `[[profile]]` ou `[[folder]]`. Un réglage placé sous l'une de ces tables lui appartient : ccam vous en avertit à chaque lancement, et les commandes qui enregistrent la configuration refusent de le faire tant qu'il n'a pas été déplacé. `ccam config set <setting> <value>` modifie un réglage sans ouvrir le fichier.

```toml
# ~/.config/ccam/config.toml
auto_max_usage = 80        # keep 20% of each account for interactive work
auto_max_weekly = 97       # a line of its own for the weekly windows
auto_strategy = "expiring" # or "headroom" (the default), "expiring-weekly" or "balance"
cross_org = false          # true: --auto, pick and agent may choose in other organizations
use_priority = true        # each account's priority = N counts (lower first)
```

| Réglage | Pour une seule commande | Par défaut |
| --- | --- | --- |
| `auto_max_usage` | `--max-usage <1-100>` | 100 |
| `auto_max_weekly` | aucune | aucune : `auto_max_usage` vaut pour toutes les fenêtres |
| `max_usage` d'un compte | `--max-usage <1-100>` | aucune : `auto_max_usage` s'applique |
| `auto` d'un compte | aucune | `true` |
| `auto_strategy` | `--strategy headroom\|expiring\|expiring-weekly\|balance`, ou l'onglet Settings du tableau de bord | `headroom` |
| `cross_org` | `--cross-org` | `false` |
| `use_priority` | aucune | `false` |

## Voir aussi

- [Continuer quand la limite est atteinte](/features/next)
- [Changement automatique de compte](/features/auto-switch)
- [Utilisation de tous les comptes](/features/usage)
- [Choisir un compte pour les scripts](/features/pick)
- [Sous-agents sur d'autres comptes](/features/agent)
