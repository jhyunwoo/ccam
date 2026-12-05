---
title: "Plusieurs comptes Claude Code sur un même ordinateur"
description: "Utilisez plusieurs comptes Claude Code côte à côte avec CLAUDE_CONFIG_DIR, à la main avec des alias shell ou automatiquement avec ccam, et changez de compte."
updated: 2026-12-05
order: 1
translation: machine
sourceHash: "c43b5d54d15c"
---

Donnez à chaque compte son propre dossier de configuration. Claude Code lit l'emplacement de ce dossier dans la variable d'environnement `CLAUDE_CONFIG_DIR`, et chaque dossier garde sa connexion, ses paramètres et son historique. Tous les comptes restent ainsi connectés, et vous pouvez les lancer en même temps. Mettez cela en place vous-même avec un alias shell, ou laissez ccam s'en charger.

## Comment configurer cela à la main ?

C'est la méthode que [décrit la documentation de Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Ajoutez une ligne par compte supplémentaire dans `~/.bashrc` ou `~/.zshrc` :

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

Ouvrez un nouveau terminal et lancez `claude-work`. Comme le dossier est nouveau, Claude Code vous demande de vous connecter. Désormais, `claude` correspond à votre premier compte et `claude-work` au second.

Sous Windows sans WSL, une fonction PowerShell placée dans votre profil (`notepad $PROFILE`) fait la même chose :

```powershell
function claude-work { $env:CLAUDE_CONFIG_DIR = "$HOME\.claude-work"; try { claude @args } finally { Remove-Item Env:CLAUDE_CONFIG_DIR } }
```

## Que laissent de côté les alias ?

La méthode convient bien à deux comptes. Quelques points à connaître :

- Chaque dossier part de zéro : ni paramètres, ni `CLAUDE.md`, ni serveurs MCP, ni agents, ni skills. À vous de copier ce dont vous avez besoin, ou d'en faire des liens, puis de garder les copies synchronisées.
- Les alias n'existent que dans les shells interactifs. Les scripts, les Makefiles et les autres programmes ne les voient pas.
- Les serveurs MCP se trouvent dans `.claude.json`, à côté de la connexion : impossible donc de les partager d'un dossier à l'autre par un simple lien.
- Les conversations restent dans le compte où elles ont commencé : vous ne pouvez pas en poursuivre une sur un autre compte.
- Rien n'affiche l'utilisation de tous les comptes à la fois.

## Peut-on plutôt changer de compte avec /login ?

Oui, si vous changez rarement. Taper `/login` dans Claude Code [change le compte](https://code.claude.com/docs/en/quickstart) du dossier où vous vous trouvez. Comme un seul compte est connecté à la fois, vous devez vous reconnecter à chaque changement, et vous ne pouvez pas faire tourner deux comptes côte à côte. Avec des dossiers séparés, ces deux contraintes disparaissent.

## Comment configurer cela avec ccam ?

ccam automatise la même idée et ajoute ce qui manque :

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work --shortcut ccwork
```

Désormais, `ccam personal` et `ccam work` lancent les deux comptes, tout comme `ccwork`, le raccourci que vous avez donné au compte work. Ce sont de vrais programmes et non des alias : ils fonctionnent donc aussi dans les scripts. Lancez `ccam` seul pour choisir un compte dans une liste, et `ccam use work` pour faire de work le compte par défaut.

Dès le départ, les comptes partagent les paramètres, `CLAUDE.md`, les serveurs MCP et les extensions. `ccam next --continue` poursuit une conversation sur l'autre compte. Si vous activez le partage de l'historique des conversations, les deux comptes travaillent sur la même conversation, et non sur une copie. `ccam usage` affiche l'utilisation sur 5 heures et sur la semaine de tous les comptes à la fois.

Si vous utilisez déjà `~/.claude`, lancez `ccam import` plutôt que d'ajouter ce compte une deuxième fois, ou `ccam migrate` pour copier ses paramètres, ses serveurs MCP et ses extensions dans le groupe partagé `default`.

## Comment savoir quel compte est actif ?

Dans Claude Code, `/status` affiche le compte auquel vous êtes connecté. Avec ccam, exécutez une fois `ccam statusline install` : la ligne d'état affiche alors en permanence le nom du compte et son utilisation, par exemple `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`.

## Cela fonctionne-t-il sous Windows et dans WSL ?

Claude Code s'exécute [nativement sous Windows et dans WSL](https://code.claude.com/docs/en/setup). `CLAUDE_CONFIG_DIR` est reconnu dans les deux cas : sous Windows natif, l'alias ou la fonction PowerShell ci-dessus suffit donc. ccam fonctionne lui aussi nativement sous Windows : installez-le dans PowerShell avec `irm https://ccam.dev/install.ps1 | iex`, ou dans WSL avec la commande Linux. Les raccourcis deviennent alors `ccwork.exe`, et le partage de fichiers comme `settings.json` exige le Mode développeur ([Installer ccam](/docs/install)).

## Dépannage

**Claude Code me demande de me connecter à chaque fois.** Le premier démarrage dans un nouveau dossier le demande toujours. Si la demande revient ensuite, la connexion a expiré ou a été supprimée : exécutez `ccam login work` (ou lancez l'alias une fois et connectez-vous).

**Un serveur MCP n'apparaît que dans un seul compte.** Les serveurs ajoutés pendant une session avec `claude mcp add` appartiennent à ce compte et, sans `-s user`, à ce seul dossier. Pour mettre un serveur à disposition de tous les comptes, utilisez `ccam mcp import work <server>`.

**Les paramètres diffèrent d'un compte à l'autre.** `ccam share work` affiche ce que partage le compte, et par quel groupe ; `ccam group join default work` l'aligne sur ce que partage `default`, après vous avoir montré les changements. `ccam doctor --fix` répare les liens cassés et garde une sauvegarde de chaque fichier qu'il modifie.

**Deux comptes ouvrent la même conversation.** Évitez de travailler sur une même conversation avec deux comptes à la fois. ccam vous avertit si vous essayez.

## Quelle méthode choisir ?

Pour deux comptes qui ne partagent rien, un alias suffit. Si vous voulez partager paramètres et serveurs MCP, ajouter d'autres comptes, voir l'utilisation d'un coup d'œil ou poursuivre vos conversations, ccam vous épargne toute cette intendance. La [comparaison avec les alias](/compare/aliases) présente les différences côte à côte, et [ccam et les autres sélecteurs de compte](/compare/account-switchers) décrit les outils qui, eux, remplacent la connexion d'un dossier unique.

Le droit d'utiliser plusieurs comptes dépend des conditions propres à chacun. Lisez-les avant de commencer.

**Sièges Team et Enterprise.** Avec les choix automatiques (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, la touche `n` du tableau de bord et, si vous l'activez, [`auto_switch`](/features/auto-switch)), ccam passe aussi d'un siège à l'autre au sein d'une même organisation Claude Team ou Enterprise, ce qui peut enfreindre les conditions d'Anthropic. Lisez la [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) et renseignez-vous auprès de votre organisation et d'Anthropic avant de vous y fier.
