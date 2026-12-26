---
title: "Choisir un compte pour les scripts"
description: "ccam pick donne à un script le compte qui a le plus de marge, attribue des comptes différents aux workers lancés ensemble et quitte avec 75 si aucun n'en a."
updated: 2026-12-26
order: 13
translation: machine
sourceHash: "7a4df80bbca1"
---

`ccam pick` affiche le nom du compte connecté qui a le plus de marge, pour qu'un script puisse lancer Claude Code avec ce compte. Les workers lancés en même temps reçoivent chacun un compte différent tant que suffisamment de comptes ont de la marge : un lot de tâches `claude -p` se répartit ainsi sur vos comptes au lieu d'en épuiser un seul.

## Utilisation

### Lancer une tâche sur le compte choisi

```sh
ccam "$(ccam pick)" -p "fix the failing tests"
```

`ccam pick` n'affiche que le nom du compte : `ccam "$(ccam pick)"` lance donc Claude Code avec ce compte. Codes de sortie : `0` avec un nom sur la sortie standard, `75` (`EX_TEMPFAIL`) quand aucun compte n'a de marge ou qu'aucun n'est connecté, `1` pour les autres erreurs, comme une option invalide. Testez le code `75` dans un script, ou faites attendre la tâche avec `--wait` (voir plus bas).

**Sièges Team et Enterprise.** Avec la sélection automatique de compte (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, la touche `n` du tableau de bord et, si vous l'activez, [`auto_switch`](/features/auto-switch)), ccam passe aussi d'un siège à l'autre au sein d'une même organisation Claude Team ou Enterprise, ce qui peut enfreindre les conditions d'Anthropic. Lisez la [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) et renseignez-vous auprès de votre organisation et d'Anthropic avant de vous y fier.

### Répartir des tâches en parallèle

```sh
for task in parse lint docs; do
  ccam "$(ccam pick)" -p "do the $task task" > "$task.json" &
done; wait
```

Chaque `ccam pick` retient son choix pendant 2 minutes, et le choix suivant écarte ce compte tant que d'autres ont de la marge. Les trois tâches ci-dessus démarrent donc sur trois comptes différents si trois comptes ont de la marge ([Fonctionnement](#how-it-works)).

### Voir pourquoi un compte a été choisi

```sh
ccam pick --json
```

`--json` affiche le compte, son utilisation sur 5 heures et sur la semaine, l'origine des chiffres et la raison du choix :

```console
$ ccam pick --json
{
  "name": "work",
  "slot": 2,
  "email": "dev@company.com",
  "five_hour": { "percent": 12, "resets_at": "2026-10-20T15:10:00Z", "known": true },
  "weekly": { "percent": 41, "resets_at": "2026-10-24T09:00:00Z", "known": true },
  "source": "live",
  "reason": "12% of its 5 hours used, the least"
}
```

### Modifier la façon de choisir

```sh
ccam pick --model opus
ccam pick --max-usage 80 --strategy expiring
ccam pick --strategy balance
ccam pick --cross-org
```

- `--model <model>` : compter aussi la fenêtre hebdomadaire de ce modèle, par exemple `opus`, pour qu'un compte qui a épuisé son allocation Opus ne soit pas choisi pour une tâche Opus.
- `--max-usage <1-100>` : les comptes sous ce niveau d'utilisation passent en premier. Sans cette option, c'est `auto_max_usage` qui s'applique, ou à défaut 100.
- `--strategy headroom|expiring|expiring-weekly|balance` : `headroom` prend l'utilisation hebdomadaire la plus faible parmi les comptes à 3 points au plus de l'utilisation sur 5 heures la plus basse, `expiring` la réinitialisation sur 5 heures la plus proche, `expiring-weekly` la réinitialisation hebdomadaire la plus proche et `balance` le plus de quota hebdomadaire restant par jour, en privilégiant les comptes qui ont le moins de sessions en cours. Sans cette option, c'est `auto_strategy` qui s'applique, ou à défaut `headroom`.
- `--cross-org` : choisir aussi des comptes d'autres organisations. Sans cette option, c'est `cross_org` qui décide, et ce réglage reste désactivé tant que vous ne le définissez pas.

`ccam --dry-run pick` choisit de la même façon, mais n'enregistre pas le choix : le choix suivant peut donc retomber sur le même compte.

### Quand aucun compte n'a de marge

```sh
ccam pick --wait=2h
ccam --fallback "$(ccam pick)" -p "…"
```

`--wait` attend la réinitialisation du premier compte au lieu de quitter avec le code 75, pendant 5 heures au plus ou pendant la durée que vous indiquez. La valeur se place après `=` : `--wait 30m` est refusé avec l'indication `--wait takes its value after '=': --wait=30m`.

Si le compte atteint sa limite pendant la tâche, `--fallback` placé avant le nom du compte relance la tâche avec un autre compte ([Relancer quand la limite est atteinte](/features/next#run-again-at-the-limit)).

## Fonctionnement

1. ccam liste les comptes connectés (les comptes à clé d'API et les connexions Console n'ont pas de limites : ccam les laisse de côté) dans l'organisation du compte que ce dossier lancerait (voir [organisations](/docs/account-selection#staying-in-one-organization)) ; un dossier connecté au même compte Claude que celui-ci est lui aussi écarté.
2. Il prend un verrou (`~/.local/state/ccam/picks.lock`) : des choix lancés en même temps se font ainsi l'un après l'autre.
3. Il consulte l'utilisation de tous les comptes à la fois, comme `ccam usage`, avec le cache de 60 secondes. Une fenêtre que Claude Code a signalée pleine compte pour 100 % jusqu'à sa réinitialisation ([le relevé de limite](/features/usage#the-limit-record)) : un compte qui vient d'atteindre sa limite est donc exclu, même si ses chiffres enregistrés montrent encore de la marge.
4. Les comptes choisis au cours des 2 dernières minutes, par `ccam pick`, par `ccam agent` ou par [`auto_switch`](/features/auto-switch) quand il y a déplacé une session (`~/.local/state/ccam/picks/<name>` ; un choix horodaté dans le futur ne compte pas), sont d'abord écartés, et les [règles de choix](/docs/account-selection#choosing-by-usage) de `ccam next --auto` choisissent parmi les autres : d'abord ceux sous `auto_max_usage`, selon la stratégie, jamais un compte à 100 %. Si cela écarte le compte que les règles auraient choisi sinon, la `reason` de `--json` le signale : `30% of its 5 hours used; work was picked a moment ago`.
5. Si tous les comptes qui ont de la marge ont été choisis récemment, les workers suivants vont là où il reste le plus de marge pour chacun : ccam divise la marge d'un compte (jusqu'à `auto_max_usage`) par le nombre de workers qui y ont été envoyés au cours des 2 dernières minutes, le nouveau compris. Avec 80, 80 et 40 points de marge, dix workers se répartissent en 4, 4 et 2.
6. ccam enregistre le choix, libère le verrou, puis affiche le nom.

Cette fenêtre de 2 minutes est nécessaire, car l'utilisation d'une nouvelle tâche met un moment à apparaître dans les chiffres : sans elle, cinq workers lancés ensemble verraient tous le même compte comme celui qui a le plus de marge.

## Sécurité et cas particuliers

- `ccam pick` se contente de lire l'utilisation et d'écrire l'heure du choix ; il ne renouvelle ni ne lit jamais de jetons au-delà de ce que fait `ccam usage`.
- Un choix ne réserve pas le compte. Deux scripts peuvent encore démarrer sur le même compte après 2 minutes ; utilisez `--fallback` pour que la tâche soit relancée avec un autre compte quand celui-ci atteint sa limite.
- L'attente avec `--wait` ne garde aucun verrou : les autres choix continuent pendant ce temps.
- `ccam pick` ne renvoie pas simplement le compte défini pour le dossier avec [`ccam folder`](/features/folder) : il choisit selon l'utilisation, et ne se sert du compte du dossier que pour savoir dans quelle organisation rester.

## Voir aussi

- [Comment ccam choisit un compte](/docs/account-selection)
- [Relancer quand la limite est atteinte](/features/next#run-again-at-the-limit)
- [Sous-agents sur d'autres comptes](/features/agent)
- [Utilisation de tous les comptes](/features/usage)
- [Comptes à clé d'API](/features/api)
