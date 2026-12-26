---
title: "Varias cuentas de Claude Code en VS Code"
description: "Dale a cada carpeta su propia cuenta de Claude en la extensión de Claude Code para VS Code, con un perfil por cuenta de ccam. Qué funciona ahí y qué no."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "8e72ac43ccec"
---

La extensión de Claude Code para VS Code usa `~/.claude`, sin importar qué cuentas tenga ccam. Con un perfil de VS Code por cuenta, cada carpeta se abre con su propia cuenta:

- Dos ventanas pueden usar dos cuentas al mismo tiempo.
- VS Code recuerda el perfil de cada carpeta, también después de reiniciarse.
- La extensión usa el inicio de sesión que ccam ya tiene. No vuelves a iniciar sesión.

En la terminal integrada de VS Code no necesitas nada de esto: `ccam work` funciona ahí como en cualquier terminal.

## Configurarlo

Haz esto una vez por cuenta. El ejemplo usa la cuenta `work` y la carpeta `~/code/company`.

**1. Busca la carpeta de la cuenta.** `ccam list --json` la imprime como `dir`:

```console
$ ccam list --json | grep '"dir"'
    "dir": "/home/me/.local/share/ccam/profiles/work",
```

**2. Crea un perfil de VS Code.** Abre la paleta de comandos, ejecuta **Profiles: New Profile…**, ponle el nombre `work` y cópialo del perfil predeterminado, para conservar tus extensiones y tu configuración.

**3. Apunta el perfil a la cuenta.** En una ventana que use el perfil nuevo, ejecuta **Preferences: Open User Settings (JSON)** y agrega esto, con la ruta del paso 1:

```json
{
  "claudeCode.environmentVariables": [
    { "name": "CLAUDE_CONFIG_DIR", "value": "/home/me/.local/share/ccam/profiles/work" }
  ]
}
```

Escribe la ruta completa: la extensión ignora `~` y las rutas relativas. En Windows, duplica cada barra invertida: `"C:\\Users\\me\\.local\\share\\ccam\\profiles\\work"`.

**4. Abre la carpeta con el perfil.**

```sh
code --profile work ~/code/company
```

Solo necesitas `--profile` la primera vez. A partir de entonces, VS Code abre esa carpeta con el perfil `work`, la abras como la abras.

**5. Comprueba la cuenta.** En el panel de Claude Code, escribe `/` y elige **Status**. Muestra la cuenta con la que iniciaste sesión.

## Qué funciona ahí

| | En VS Code |
| --- | --- |
| Inicio de sesión | El de la propia cuenta, el mismo que con `ccam work` |
| Configuración compartida, `CLAUDE.md`, skills, plugins e historial de conversaciones | Sí, están enlazados en la carpeta de la cuenta ([compartir](/features/share)) |
| Servidores MCP compartidos | Solo después de que ccam los copie al `.claude.json` de la cuenta, como se explica abajo |
| Mover una conversación a otra cuenta | No. Desde la versión 2.1.347, la extensión [se niega](https://github.com/anthropics/claude-code/issues/117760) a continuar una conversación con otro inicio de sesión; ofrece una copia |
| `auto_switch`, `relay`, `ccam folder` | No, funcionan cuando ccam inicia Claude Code |
| [Cuentas con clave de API](/features/api) | No, ccam pasa su configuración cuando inicia Claude Code |

**Servidores MCP.** Normalmente ccam pasa los servidores compartidos cuando inicia Claude Code, y aquí lo inicia VS Code. Pon `mcp_strategy = "sync"` al principio de `~/.config/ccam/config.toml` y cierra las ventanas de VS Code y las sesiones de esa cuenta, porque ccam no escribe en una cuenta en uso. Luego ejecuta `ccam work` una vez: ccam copia los servidores compartidos al `.claude.json` de la cuenta. Haz lo mismo cada vez que cambies los servidores compartidos.

## Qué evitar

- **Switch account en la extensión.** Inicia sesión con otra cuenta en la carpeta misma, así que `ccam work` también usa esa cuenta. En su lugar, abre una carpeta con otro perfil.
- **`CLAUDE_CONFIG_DIR=… code <folder>`.** Parece que funciona. Pero todas las carpetas que abras después en el mismo VS Code también reciben esa cuenta, y al reiniciar la cuenta desaparece.
- **`claudeCode.claudeProcessWrapper`.** Con un wrapper, las sesiones se inician en el modo de permisos predeterminado, y la extensión ya no puede eliminar sesiones ni leer la terminal.
- **El `.vscode/settings.json` del proyecto.** Ahí VS Code ignora `claudeCode.environmentVariables`.

Comprobado con VS Code 1.151 y la extensión de Claude Code 2.1.358 en macOS.
