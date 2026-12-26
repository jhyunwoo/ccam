---
title: "Plusieurs comptes Claude Code dans VS Code"
description: "Donnez à chaque dossier son compte Claude dans l'extension Claude Code pour VS Code, avec un profil VS Code par compte ccam. Ce qui y fonctionne ou non."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "8e72ac43ccec"
---

L'extension Claude Code pour VS Code utilise `~/.claude`, quels que soient les comptes de ccam. Avec un profil VS Code par compte, chaque dossier s'ouvre avec son propre compte :

- Deux fenêtres peuvent utiliser deux comptes en même temps.
- VS Code retient le profil d'un dossier, même après un redémarrage.
- L'extension utilise la connexion que ccam possède déjà. Vous ne vous reconnectez pas.

Dans le terminal intégré de VS Code, rien de tout cela n'est nécessaire : `ccam work` y fonctionne comme dans n'importe quel terminal.

## Configuration

À faire une fois par compte. L'exemple utilise le compte `work` et le dossier `~/code/company`.

**1. Trouvez le dossier du compte.** `ccam list --json` l'affiche sous le nom `dir` :

```console
$ ccam list --json | grep '"dir"'
    "dir": "/home/me/.local/share/ccam/profiles/work",
```

**2. Créez un profil VS Code.** Ouvrez la palette de commandes, lancez **Profiles: New Profile…**, nommez le profil `work` et copiez-le depuis le profil par défaut, pour reprendre vos extensions et vos paramètres.

**3. Faites pointer le profil vers le compte.** Dans une fenêtre qui utilise le nouveau profil, lancez **Preferences: Open User Settings (JSON)** et ajoutez ceci, avec le chemin de l'étape 1 :

```json
{
  "claudeCode.environmentVariables": [
    { "name": "CLAUDE_CONFIG_DIR", "value": "/home/me/.local/share/ccam/profiles/work" }
  ]
}
```

Écrivez le chemin complet : l'extension ignore `~` et les chemins relatifs. Sous Windows, doublez chaque barre oblique inverse : `"C:\\Users\\me\\.local\\share\\ccam\\profiles\\work"`.

**4. Ouvrez le dossier avec le profil.**

```sh
code --profile work ~/code/company
```

L'option `--profile` n'est nécessaire que la première fois. Ensuite, VS Code ouvre ce dossier avec le profil `work`, quelle que soit la façon dont vous l'ouvrez.

**5. Vérifiez le compte.** Dans le panneau Claude Code, tapez `/` et choisissez **Status**. Le compte auquel vous êtes connecté s'affiche.

## Ce qui fonctionne

| | Dans VS Code |
| --- | --- |
| Connexion | Celle du compte, la même qu'avec `ccam work` |
| Paramètres partagés, `CLAUDE.md`, skills, plugins et historique des conversations | Oui, ils sont liés dans le dossier du compte ([partage](/features/share)) |
| Serveurs MCP partagés | Seulement une fois que ccam les a copiés dans le `.claude.json` du compte, voir plus bas |
| Déplacer une conversation vers un autre compte | Non. Depuis la version 2.1.347, l'extension [refuse](https://github.com/anthropics/claude-code/issues/117760) de poursuivre une conversation sous une autre connexion ; elle propose une copie |
| `auto_switch`, `relay`, `ccam folder` | Non, ils fonctionnent quand ccam lance Claude Code |
| [Comptes à clé d'API](/features/api) | Non, ccam transmet leurs paramètres quand il lance Claude Code |

**Serveurs MCP.** Normalement, ccam transmet les serveurs partagés quand il lance Claude Code ; or ici, c'est VS Code qui le lance. Placez `mcp_strategy = "sync"` en haut de `~/.config/ccam/config.toml` et fermez les fenêtres VS Code et les sessions de ce compte, car ccam n'écrit pas dans un compte en cours d'utilisation. Lancez ensuite `ccam work` une fois : ccam copie les serveurs partagés dans le `.claude.json` du compte. Refaites-le après chaque modification des serveurs partagés.

## Ce qu'il faut éviter

- **Switch account dans l'extension.** Cette commande connecte le dossier lui-même à un autre compte : `ccam work` utilise alors ce compte aussi. Ouvrez plutôt un dossier avec un autre profil.
- **`CLAUDE_CONFIG_DIR=… code <folder>`.** Cela semble fonctionner. Mais chaque dossier que vous ouvrez ensuite dans le même VS Code reçoit aussi ce compte, et après un redémarrage, le compte a disparu.
- **`claudeCode.claudeProcessWrapper`.** Avec un wrapper, les sessions démarrent dans le mode de permission par défaut, et l'extension ne peut plus supprimer de sessions ni lire le terminal.
- **Le fichier `.vscode/settings.json` du projet.** VS Code y ignore `claudeCode.environmentVariables`.

Vérifié avec VS Code 1.151 et l'extension Claude Code 2.1.358 sous macOS.
