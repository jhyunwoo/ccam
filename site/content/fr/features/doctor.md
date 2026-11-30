---
title: "Vérifier et réparer"
description: "Vérifiez les liens de partage, les permissions, les connexions et la version de Claude Code avec ccam doctor, puis réparez sans risque avec ccam doctor --fix."
updated: 2026-11-29
order: 17
translation: machine
sourceHash: "15b1b632c81d"
---

`ccam doctor` vérifie votre installation de ccam : le binaire de Claude Code, le dossier, la connexion et les liens de partage de chaque compte, les serveurs MCP partagés, le point de terminaison d'utilisation et vos commandes raccourcis. `ccam doctor --fix` répare ce qui peut l'être sans perte de données ; tout fichier qu'il remplace part d'abord dans un dossier de sauvegarde. Lancez-le quand `ccam <name>` s'arrête sur un problème de lien de partage, après avoir restauré des fichiers à la main ou après une mise à jour de Claude Code.

## Utilisation

### Tout vérifier

```sh
ccam doctor
```

`ccam doctor` lance toutes les vérifications sans rien modifier. La commande ne prend aucun argument. La première ligne attribue d'un coup un symbole à chaque compte : vous voyez où sont les problèmes avant même de lire la suite. En dessous, chaque compte a son encadré, et les constats qui ne concernent aucun compte (Claude Code, variables d'environnement, plugins, serveurs MCP, raccourcis, règles de dossier, groupes et réglages, `auto_switch`) vont dans un encadré `General`. Le titre d'un encadré indique le pire symbole du compte et son nombre de problèmes. Chaque ligne de l'encadré correspond à un domaine vérifié et porte un symbole : `✔` OK, `ℹ` information, `⚠` avertissement, `✘` erreur. Viennent toujours d'abord `Folder`, `Login` et `Share links`, dans cet ordre, puis les autres domaines. Un dossier sans problème affiche `✔ Folder  OK`.

```console
$ ccam doctor
 ⚠ General   ✘ personal   ⚠ work

 ╭─ ⚠ General · 1 problem ───────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp              │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

`ccam doctor --fix` repairs what it can.
```

Dans un terminal, les encadrés s'adaptent à la largeur de la fenêtre, les longs messages passent à la ligne et ccam reprend les couleurs du terminal (`NO_COLOR` les désactive). Un encadré ne fait jamais moins de 29 colonnes, si bien qu'aucun mot n'est coupé dans un terminal étroit. Redirigée vers un tube ou un fichier, la sortie n'a pas de couleurs et les messages ne sont ni renvoyés à la ligne ni coupés : `ccam doctor | grep settings.json` trouve donc la ligne entière, et chaque encadré prend alors la largeur de la plus longue ligne. L'onglet Health du tableau de bord affiche les mêmes encadrés.

Le code de sortie vaut `1` quand au moins un constat `✘` reste non réparé, et `0` sinon. Les avertissements et les informations ne font jamais échouer la commande. Quand elle échoue sans `--fix`, ccam termine par une ligne vide et `` `ccam doctor --fix` repairs what it can. ``. Une configuration impossible à charger donne aussi le code `1`, avec une erreur `ccam:`.

### Réparer ce qui peut l'être sans risque

```sh
ccam doctor --fix
```

`--fix` lance les mêmes vérifications, puis répare ce qu'il peut sans perte de données : les fichiers qu'il remplace partent d'abord dans un dossier de sauvegarde, et chaque réparation est décrite dans la section [Fonctionnement](#how-it-works). Chaque constat réparé se termine par `→ fixed` et ne compte plus comme un problème :

```console
$ ccam doctor --fix
 ✔ General   ✔ personal   ⚠ work

 ╭─ ✔ General ───────────────────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp → fixed      │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✔ personal ──────────────────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700) → fixed        │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600) →   │
 │                fixed                                                      │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link → fixed     │
 │ ℹ              settings.json differed from the group's copy, which it now │
 │                uses; this account's copy is in                            │
 │                /home/me/.local/share/ccam/profiles/personal/.ccam-        │
 │                backup/20261023-212553/settings.json                       │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯
```

### Prévisualiser une réparation

```sh
ccam --dry-run doctor --fix
```

Avec `--dry-run`, ccam lance toutes les vérifications mais ne répare rien, même avec `--fix`. Il affiche les constats de `ccam doctor` et y ajoute ce que `--fix` mettrait de côté :

```text
ℹ settings.json differs from the group's copy: --fix would use the group's, and move this account's copy to /home/me/.local/share/ccam/profiles/personal/.ccam-backup/20261023-212543/settings.json
```

## Fonctionnement

Les vérifications s'exécutent dans un ordre fixe, et les constats apparaissent dans un encadré par compte. ccam charge `~/.config/ccam/config.toml` et lance les vérifications ; chaque constat indique le compte qu'il concerne et le domaine vérifié, puis ccam répartit les constats dans les encadrés. Une simulation ne répare jamais rien, même avec `--fix`.

<!-- motion:doctor-checks -->

Le bloc central s'exécute une fois par compte. Voici les vérifications, et ce que fait `--fix` pour chacune :

1. **Version de Claude Code**. Trouve le binaire `claude` de la même façon que le lanceur et exécute `claude --version`. Un binaire introuvable, un `claude_bin` qui n'est pas un fichier exécutable ou un `--version` qui échoue donne une erreur. Pas de réparation.
2. **Identifiants dans l'environnement**. Avertit quand `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` ou `ANTHROPIC_AUTH_TOKEN` est défini : chaque compte lancé depuis ce shell en hérite, et Claude Code le préfère à la connexion propre au compte. Pas de réparation ; supprimez la variable vous-même.
3. **Dossier**. Un dossier de compte absent donne une erreur et arrête les vérifications de ce compte. Des permissions qui accordent un droit quelconque au groupe ou aux autres utilisateurs donnent un avertissement ; `--fix` exécute `chmod 0700`. Un `~/.claude` importé qui a son propre `.claude.json`, à côté de `~/.claude.json`, donne une information : `ccam main` et `claude` lancé directement gardent alors des informations de connexion et des serveurs MCP distincts. Windows n'a pas de bits de permission : cette vérification et celle de `0600` plus bas n'y ont donc pas lieu, et le dossier situé dans votre profil utilisateur est protégé par sa liste de contrôle d'accès.
4. **Fichier de connexion**. ccam examine `.credentials.json` avec `lstat`. Un lien symbolique donne une erreur, car chaque compte doit avoir son propre jeton, et n'est pas réparé. Un mode autre que `0600` donne un avertissement ; `--fix` exécute `chmod 0600`.

   ccam lit ensuite la connexion (sous macOS, d'abord dans le trousseau). Une connexion absente, ou un fichier de connexion qui n'en contient aucune, donne un avertissement qui renvoie à `ccam login <name>`. Un jeton de renouvellement expiré, ou une connexion que Claude Code a effacée après un refus du serveur, donne l'erreur `` login expired → `ccam login <name>` `` ; un jeton d'accès expiré n'est qu'une information, puisque Claude Code le renouvelle au lancement suivant. Une connexion conservée dans le Gestionnaire d'identification de Windows donne une information, car ccam ne peut pas la lire. Une connexion valide affiche l'adresse e-mail sous laquelle le dossier est connecté en ce moment, ainsi que l'offre (`login valid (dev@company.com, Claude Team · Acme)`). Aucun de ces cas n'est réparé ; `ccam login --expired` reconnecte tous les comptes qui en ont besoin.
5. **Liens de partage**. Compare aux groupes du compte chaque chemin qu'un élément peut partager, avec `lstat` et `readlink` uniquement. Cinq cas sont signalés : un lien absent, un lien qui pointe ailleurs, un vrai fichier à la place d'un lien, un lien resté en place pour un élément devenu local, et un lien correct dont le dossier de groupe a disparu (`the group folder it links to is missing (…), so Claude Code cannot save there (ccam doctor --fix makes it)` ; un lancement ne vérifie pas ce cas). Un lien absent et un dossier de groupe absent donnent des avertissements, les autres cas des erreurs.

   Si la recopie du contenu du groupe dans le compte s'est arrêtée à mi-chemin, ccam le signale aussi : `--fix` met en place une copie complète préparée à l'avance, mais si un lancement a recréé le chemin entre-temps, il indique le dossier qui contient la copie complète pour que vous fassiez le tri vous-même. Les chemins ajoutés à un élément par une version plus récente de ccam (`file-history/`, `tasks/` et `paste-cache/` pour l'historique, `keybindings.json` pour les paramètres) ne donnent qu'un avertissement tant que le compte en garde sa propre copie : `is not shared with the group yet (ccam doctor --fix shares it; if the group has its own copy, that one is kept and this one backed up)`. Un lancement ne s'arrête jamais pour eux.
6. **Entrées inconnues**. Liste les noms de premier niveau du dossier du compte que ccam ne connaît pas, signe possible que l'organisation des fichiers de Claude Code a changé. Simple information.
7. **Chemins des plugins**. Les registres de plugins (`installed_plugins.json`, `known_marketplaces.json`) enregistrent des chemins absolus. Dans le `plugins/` de chaque groupe, les chemins qui passent par le dossier d'un compte cessent de fonctionner quand ce compte est supprimé ou renommé. `--fix` les fait pointer vers le dossier du groupe, en une seule écriture atomique du fichier de registre.
8. **Serveurs MCP**. Charge une fois le `mcp.json` de chaque groupe. Un fichier illisible donne une erreur, et un serveur dont la définition n'est pas valide, un avertissement. Si le `~/.claude.json` de `claude` lancé directement contient des serveurs qu'aucun compte ne charge, ccam donne un avertissement avec la commande `ccam migrate --mcp` qui les copie (et `--group <a|b>` quand plusieurs groupes partagent les serveurs MCP). Les serveurs que possède un seul compte d'un groupe donnent une information, avec la commande `ccam mcp import` qui les partage. Un compte qui n'est pas connecté à des serveurs MCP auxquels d'autres comptes le sont reçoit un avertissement l'invitant à s'y connecter avec `/mcp` (ccam ne copie jamais les connexions). Pas de réparation.
9. **Format de la réponse d'utilisation**. Interroge le point de terminaison d'utilisation sans passer par le cache, un compte après l'autre jusqu'à ce que l'un réponde, le tout dans un délai unique de 4 secondes. Avec `usage_source = "claude"`, la vérification interroge plutôt Claude Code pour un compte. Si la réponse n'est plus lisible, elle avertit que `ccam usage` se rabat sur le cache de la ligne d'état ; si aucun compte n'a répondu, elle le signale par une information (`could not check the usage response format: …`). C'est la seule vérification qui passe par le réseau.
10. **Raccourcis**. Seulement si un compte a un raccourci. Des liens absents dans `~/.local/bin` donnent un avertissement, tout comme des raccourcis créés par ccam qui lancent encore une ancienne version de ccam, remplacée ou déplacée depuis (`shortcuts in <bin> that run another ccam (one replaced or moved): …`) ; `--fix` ne crée et ne renouvelle que les liens que ccam a créés et inscrits dans `~/.local/state/ccam/shortcuts.json`, et ne touche jamais aux autres fichiers. L'avertissement ne se termine par `→ fixed` que si chacun de ces liens a pu être créé ; sinon, la raison de l'échec est ajoutée. Un raccourci qui lance un autre ccam encore installé fonctionne : `ccam doctor` ne le mentionne donc qu'à titre d'information, et `--fix` le fait pointer vers le binaire ccam actuel. Un dossier bin absent du `PATH` donne un avertissement et n'est pas réparé.
11. **Dossiers**. Seulement s'il existe des entrées [`ccam folder`](/features/folder). Une entrée dont le compte n'existe pas donne une erreur, et une entrée dont le dossier a disparu, un avertissement. Aucune n'est réparée, car supprimer une entrée changerait le compte qui démarre à cet endroit.
12. **Groupes et réglages**. Ces cas donnent un avertissement : un membre de groupe qui n'est pas un compte, un compte dont le nom est devenu entre-temps une commande ccam (lancez-le avec `ccam run <name>` ou renommez-le), un `theme` ou un `usage_source` inconnu, et les lignes de `config.toml` que ccam ne lit pas. Ce dernier cas vient en général d'un réglage placé sous une table `[[group]]`, `[[profile]]` ou `[[folder]]`, ce qui le rattache à cette table (`config.toml line 43: relay is read as part of the [profile.login] table above it; settings for all accounts go above the first [[group]], [[profile]] or [[folder]]`) ; les commandes qui modifient la configuration refusent de s'exécuter tant que ce n'est pas corrigé. Pas de réparation.
13. **Connexions**. Lit dans le `.claude.json` de chaque dossier le compte auquel ce dossier est connecté. Un dossier désormais connecté à un autre compte que celui enregistré par `ccam login` (par exemple après un `/login` dans une session) donne un avertissement ; un compte sans enregistrement de connexion, comme un compte importé ou créé par une ancienne version de ccam, est comparé d'après son adresse e-mail enregistrée. Un dossier connecté au même compte Claude qu'un autre donne lui aussi un avertissement : les deux partagent leurs limites d'utilisation. Un dossier qui contient le même jeton de connexion qu'un autre, c'est-à-dire un dossier copié (y compris le `~/.claude` de `claude` lancé directement), donne une erreur, car le premier qui renouvelle le jeton déconnecte l'autre ; exécutez `ccam login <name>` pour lui donner sa propre connexion. Pas de réparation.
14. **`auto_switch`**. Seulement quand `auto_switch = true`. Une information dans l'encadré `General` explique ce que fait `auto_switch` et renvoie à [sa description](/features/auto-switch). Pour chaque offre à sièges présente parmi les comptes (Claude Team, Claude Enterprise), une ligne nomme ces comptes, rappelle que `auto_switch` déplace une session d'un siège à l'autre au sein d'une même organisation, cite la règle d'Anthropic sur les sièges avec le lien du centre d'aide, et vous laisse le choix. Les versions de Claude Code antérieures à 2.1.214, qui ne communiquent pas leur processus aux hooks (`CLAUDE_PID`), y donnent un avertissement, puisqu'aucune session ne peut alors être déplacée.

    Un compte sans le plugin ccam, ou dont le plugin est désactivé, reçoit dans son propre encadré un avertissement avec la commande qui corrige cela dans Claude Code : `auto_switch is on, but work does not have the ccam plugin, so its sessions are not moved. In Claude Code as work: /plugin install ccam --marketplace jhyunwoo/ccam` (ou `/plugin enable ccam@ccam`). Les comptes à clé d'API ne sont pas concernés. Sous Windows, la seule ligne est `auto_switch is ignored on Windows; with relay = true, /ccam:switch followed by /exit still moves a conversation to another account.` Pas de réparation.

Avant les comptes, une **modification de groupe** interrompue à mi-chemin donne une erreur dans l'encadré `General` : ``the last group change stopped halfway (ccam doctor --fix finishes it; noted in ~/.local/state/ccam/group-change.json)``. `--fix` la termine dans l'ordre prévu, avec les réponses déjà données à ses conflits ; d'ici là, aucune autre modification de groupe, aucun renommage ni aucune suppression ne peut démarrer. Tant qu'elle n'est pas terminée, ccam se contente de créer les liens manquants des comptes concernés. Si elle ne peut pas être terminée, l'erreur précise que supprimer ce fichier revient à abandonner le reste de la modification.

`ccam --dry-run doctor --fix` montre l'ordre (`--fix finishes it in its order (b, a, c), with the answers given to its conflicts`) et ce que la partie de chaque compte mettrait de côté. Une modification de groupe qu'un autre processus ccam est en train d'effectuer donne une information, et tant qu'elle est en cours, `--fix` ne répare aucun lien de partage (`its share links are not repaired while another ccam changes the groups; …`). Pendant ses réparations, `--fix` détient `~/.local/state/ccam/group-change.lock`, et il relit `config.toml` après avoir terminé une modification.

### Réparer les liens de partage

Au lancement, ccam crée sur-le-champ un lien manquant, mais s'arrête devant tout ce qui risquerait de faire perdre des données, et renvoie ici :

```console
$ ccam work
ccam: stopped because of share link problems:
  /home/me/.local/share/ccam/profiles/work/CLAUDE.md: set to shared but is a real file, not a link
Repair them with `ccam doctor --fix`, then run again
```

Pour tout problème de lien de partage, `--fix` recalcule le plan de partage du compte, en prenant ses réglages actuels à la fois comme état de départ et comme état d'arrivée, puis exécute ce plan. ccam déduit chaque étape de ce qui se trouve sur le disque et obtient le même plan qu'une modification faite avec `ccam group` : la réparation suit donc les mêmes règles que l'entrée dans un groupe.

<!-- motion:doctor-repair -->

Ici, `settings.json` est un vrai fichier. Comme le groupe a déjà un `settings.json` différent, le conflit prend son choix par défaut, `keep group` : la copie du groupe reste en place. Le fichier du compte part dans `.ccam-backup/<time>/settings.json`, à l'intérieur du dossier du compte, et ccam remplace le chemin par un lien vers le groupe. `--fix` l'annonce : `settings.json differed from the group's copy, which it now uses; this account's copy is in …`. Les autres cas :

- Si le groupe n'a pas encore de copie, le fichier du compte passe dans le groupe et en devient le premier contenu.
- Pour un dossier, les fichiers que le groupe n'a pas passent dans le groupe. Les fichiers identiques à la copie du groupe sont supprimés, et ceux qui diffèrent vont dans la sauvegarde, cités dans une note (`projects: 1 file differs from the group's copy (-w/memory/MEMORY.md); the group's is kept, the account's stays in …`).
- Un dossier de groupe absent est d'abord créé.
- Pour `history.jsonl`, le choix par défaut est `merge by line` : les lignes du groupe, puis vos nouvelles lignes. La copie précédente du groupe est enregistrée dans `.ccam-backup/<time>/group/`.
- Un lien vers un autre groupe est remplacé. Un lien vers un dossier extérieur à ccam va dans la sauvegarde, et son contenu sert de point de départ au groupe si celui-ci est vide.
- Un lien resté en place pour un élément devenu local est supprimé, et le compte reçoit une copie du contenu du groupe.

Hormis la suppression de liens et de fichiers identiques à la copie du groupe, chaque étape déplace des données vers le groupe ou vers le dossier de sauvegarde. Rien n'est perdu.

## Sécurité et cas particuliers

- `ccam doctor` sans option ne modifie jamais rien. Dans les scripts, ajoutez `--dry-run` à `--fix` pour en avoir la certitude.
- Pour un compte en cours d'exécution, quelle que soit la façon dont Claude Code a été lancé, `doctor --fix` se contente de créer les liens et les dossiers de groupe manquants, ce qui ne fait rien perdre. S'il reste autre chose à réparer, il ajoute `` is running; quit Claude Code there, then run `ccam doctor --fix` again to repair the rest ``, car la session continue d'écrire dans les fichiers qu'une réparation déplacerait.
- Si la réparation du partage échoue, ccam signale `could not repair share links: <error>` pour ce compte et saute sa vérification des entrées inconnues. Les autres comptes sont tout de même vérifiés.
- Si une modification `ccam group` échoue à mi-chemin, les nouveaux groupes sont déjà enregistrés et la modification est notée dans `~/.local/state/ccam/group-change.json` ; ccam vous invite à la terminer avec `ccam doctor --fix`, qui en exécute le reste, étapes MCP comprises.
- Un `.credentials.json` qui est un lien symbolique, une connexion expirée et des identifiants dans l'environnement sont signalés, mais jamais modifiés.
- Les registres de plugins réécrits le sont de façon atomique, mais sans copie dans `.ccam-backup/`.

## Voir aussi

- [Partage entre comptes](/features/share)
- [Copier une configuration existante](/features/migrate)
- [Référence des commandes](/docs/commands)
