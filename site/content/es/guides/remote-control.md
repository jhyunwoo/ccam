---
title: "Usar Remote Control con ccam"
description: "Inicia Remote Control de Claude Code con cualquier cuenta (ccam <name> rc): opciones, por qué ccam ofrece copiar los servidores MCP y cómo resolver problemas."
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc` inicia Remote Control de Claude Code con la cuenta `work`, para que puedas controlar las sesiones de esta computadora desde claude.ai/code o desde la app móvil de Claude. Funciona como `claude rc`, con una diferencia: si la cuenta comparte servidores MCP, ccam pregunta una vez si quieres copiarlos al `.claude.json` de la cuenta, porque es el único sitio del que las sesiones de Remote Control leen los servidores.

## Iniciarlo

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc` inicia Remote Control con la cuenta `work`, y `ccam 2 rc`, con la cuenta que tiene el número 2 en `ccam list`. `remote-control` es el nombre largo de `rc`. Un [atajo](/features/shortcuts) funciona igual: `ccwork rc` equivale a `ccam work rc`. Ejecuta el comando en la carpeta en la que quieras trabajar y luego abre claude.ai/code o la app de Claude, con la sesión iniciada en la misma cuenta de Claude que `work`.

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

Las opciones que van después de `rc` llegan a Remote Control sin cambios: `--name laptop` le pone nombre a la sesión que aparece en claude.ai/code, y `--spawn worktree` inicia cada sesión nueva en su propio worktree de git ([opciones de Remote Control](#remote-control-options)).

```sh
ccam --dry-run work rc
```

`--dry-run` antes de la cuenta imprime el comando en lugar de ejecutarlo ([opciones de ccam](#ccam-options-and-settings)).

## Opciones

Aquí se juntan dos tipos de opciones: las de ccam, que van antes del nombre de la cuenta o forman parte de la configuración de ccam, y las de Remote Control, que van después de `rc` y llegan a Claude Code sin cambios.

### Opciones y ajustes de ccam

| Opción o ajuste | Qué hace | Valor predeterminado |
| --- | --- | --- |
| `--dry-run` (antes de la cuenta) | Imprime el entorno y el comando, y el aviso de MCP si lo hay. No pregunta ni copia nada | desactivado |
| `mcp_strategy = "sync"` al principio de `~/.config/ccam/config.toml` | Copia los servidores del grupo al `.claude.json` antes de cada inicio, sea de Remote Control o no, así que nunca se pregunta nada | `"flag"` |
| `ccam group leave <group> work` | Saca la cuenta del grupo con el que comparte MCP. Los servidores del grupo se copian a su `.claude.json` como servidores propios, con lo que Remote Control los tiene y no se pregunta nada; con `--fresh`, la cuenta empieza solo con sus propios servidores | en `default` |

Si la cuenta comparte servidores MCP y a su `.claude.json` le falta la lista actual del grupo, o ya no está alguno de los servidores copiados, ccam pregunta `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`. `y` los copia; `N` o Enter inicia sin ellos.

### Opciones de Remote Control

Todo lo que va después de `rc` es de Claude Code. Estas son las opciones de `claude remote-control` en Claude Code 2.1.304; `ccam work rc --help` imprime la lista de tu versión.

| Opción | Qué hace |
| --- | --- |
| `--name <name>` | Nombre de la sesión que aparece en claude.ai/code |
| `--remote-control-session-name-prefix <prefix>` | Prefijo de los nombres de sesión generados (valor predeterminado: el nombre del host) |
| `-c`, `--continue` | Vuelve a conectarse a la última sesión que Remote Control registró para esta carpeta, si no han pasado más de unas 4 horas |
| `--session-id <id>` | Vuelve a conectarse a una sesión concreta |
| `--permission-mode <mode>` | Modo de permisos de las sesiones nuevas: `acceptEdits`, `auto`, `bypassPermissions`, `default`, `dontAsk` o `plan` |
| `--spawn <mode>` | `same-dir` (predeterminado), `worktree` (un worktree de git por sesión) o `session` (una sola sesión; sale cuando termina) |
| `--capacity <N>` | Número máximo de sesiones simultáneas en los modos `same-dir` y `worktree` (valor predeterminado: 32) |
| `--[no-]create-session-in-dir` | Crea una primera sesión en la carpeta actual al arrancar (activado de forma predeterminada) |
| `--[no-]chrome` | Claude in Chrome en las sesiones nuevas (desactivado de forma predeterminada) |
| `-d`, `--debug`, `--debug-file <path>`, `-v`, `--verbose` | Salida de depuración y detallada |

ccam interpreta el comando de Claude Code igual que Claude Code: se salta las opciones junto con sus valores, así que tanto `ccam work rc --name laptop` como `ccam work --model opus rc` inician Remote Control. Una opción que ccam no conoce cuenta como una opción sin valor; para ir sobre seguro, pon `rc` justo después del nombre de la cuenta.

## Qué hace ccam

El inicio sigue el camino habitual ([Cambiar de cuenta](/features/launch)), con un cambio en el paso de MCP:

<!-- motion:launch-rc -->

1. ccam busca la cuenta, comprueba sus enlaces compartidos y localiza `claude`, como en cualquier inicio.
2. Ve que el comando es `rc` o `remote-control` y no agrega `--mcp-config`.
3. Si la cuenta comparte servidores MCP, compara el `mcp.json` del grupo con el `sync-stamp` de `~/.local/state/ccam/mcp/work/` y comprueba que todos los servidores del grupo sigan en `.claude.json`. Si `.claude.json` ya tiene los servidores actuales, o el grupo no tiene ninguno, pasa directamente al paso 6.
4. Si no, nombra los servidores que les faltarían a las sesiones:

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. Si respondes `y`, guarda una copia de seguridad de `.claude.json`, toma el bloqueo propio de Claude Code, agrega los servidores del grupo a `mcpServers` y conserva los demás servidores de la cuenta; si la cuenta tiene un servidor propio con el mismo nombre que uno del grupo, ccam conserva el de la cuenta y lo indica. Si respondes `N`, si no hay terminal o si la cuenta está en ejecución, no cambia nada y lo indica:

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. Registra la sesión, asigna a `CLAUDE_CONFIG_DIR` la carpeta de la cuenta y se reemplaza por `claude rc` mediante `exec`.

A partir de ahí, Remote Control sigue ejecutándose como servidor. Cada sesión que inicia para ti es un proceso hijo suyo y, por tanto, se ejecuta con la cuenta `work`: con el inicio de sesión, la configuración y el historial de conversaciones de `work`, y su uso cuenta para el límite de `work`. ccam considera que la cuenta está en ejecución mientras siga en marcha un servidor de Remote Control iniciado por ccam. Un servidor iniciado con `claude remote-control` a secas solo cuenta mientras tiene sesiones; ccam no puede ver uno que todavía no tenga ninguna.

La ejecución de prueba muestra la diferencia. Un inicio normal lleva los servidores del grupo como argumento; Remote Control, no:

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## Por qué funciona así

**Remote Control no admite `--mcp-config`.** En los inicios normales, ccam le pasa a Claude Code los servidores del grupo como `--mcp-config=<path>` y nunca escribe en los archivos de Claude Code. `claude remote-control` rechaza esa opción antes del nombre del comando y no admite ninguna después, así que antes de ccam 0.6.0, `ccam work rc` fallaba en todas las cuentas que compartían servidores MCP. Ahora ccam no pasa esa opción.

**Sus sesiones solo leen los servidores de `.claude.json`.** Las sesiones que inicia Remote Control no heredan opciones de la línea de comandos. El único sitio donde encuentran servidores MCP de usuario es el `.claude.json` de la cuenta. Ese archivo también guarda los datos de inicio de sesión de la cuenta y el estado de cada carpeta, por lo que ccam no puede enlazarlo a una copia compartida como hace con `settings.json`. Copiar los servidores en él es la única forma de darles a las sesiones la lista compartida.

**ccam pregunta antes de escribir.** Con la estrategia predeterminada (flag), ccam no toca `.claude.json` al iniciar una cuenta. Remote Control es el único inicio en el que tiene que escribir ahí, así que antes pregunta, guarda una copia de seguridad y no toca nada más que `mcpServers`. (Fuera de los inicios, también escriben ahí `ccam mcp import` y los cambios con los que una cuenta deja de compartir MCP o empieza a compartirlo, como indican sus planes).

**No escribe mientras la cuenta está en ejecución.** Claude Code reescribe `.claude.json` durante una sesión, y un cambio hecho desde fuera se perdería o quedaría sobrescrito. Por eso ccam omite la copia cuando hay alguna sesión de la cuenta en ejecución, incluidos otro servidor de Remote Control y Claude Code iniciado sin ccam.

**Pregunta una vez por cada cambio.** Después de una copia, `sync-stamp` guarda la hora de modificación del `mcp.json` del grupo. ccam solo vuelve a preguntar cuando ese archivo cambia, por ejemplo después de `ccam mcp add`, o cuando falta en `.claude.json` algún servidor copiado. Si respondes `N`, todavía no hay copia, y por eso pregunta en cada inicio de Remote Control.

**`ccam mcp` mantiene las copias al día.** Cuando los nombres coinciden, una entrada de `.claude.json` tiene prioridad sobre `--mcp-config`, así que una copia antigua ocultaría una definición más nueva también en los inicios normales. Por eso `ccam mcp add`, `add-json`, `remove` e `import`, y también `ccam migrate`, actualizan las copias de todas las cuentas que no están en ejecución, y lo indican cuando una copia cambia:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**Sin terminal, la respuesta es no.** Remote Control suele ejecutarse desde un script, un servicio o `nohup`, donde nadie puede responder. En ese caso, ccam inicia sin los servidores en lugar de quedarse esperando.

## Problemas y soluciones

### Faltan los servidores MCP compartidos en las sesiones de Remote Control

Se respondió `N` a la pregunta, no había terminal o la cuenta estaba en ejecución. Detén Remote Control, cierra las demás sesiones de la cuenta y vuelve a ejecutar `ccam work rc` en una terminal; responde `y`. Para que no vuelva a preguntar, define `mcp_strategy = "sync"` en `~/.config/ccam/config.toml`. Como los servidores de una sesión no cambian mientras se ejecuta, inicia una sesión nueva después de la copia.

### "Account work is running, so its .claude.json is left alone"

Todavía hay abierta una sesión de `work`: un `ccam work` normal, un atajo u otro servidor de Remote Control. Ciérrala y vuelve a ejecutar `ccam work rc`. Las sesiones de otras cuentas no cuentan.

### ccam pregunta cada vez

Todavía no has copiado los servidores. Responde `y` una vez o define `mcp_strategy = "sync"`. Si nunca quieres tener esos servidores en Remote Control, deja de compartir MCP con la cuenta sin conservarlos: `ccam group leave default work --fresh`, o pon MCP en un grupo propio del que la cuenta no forme parte. Un `ccam group leave` sin más copia los servidores del grupo al `.claude.json` de la cuenta, así que Remote Control los tendrá.

### `ccam work rc` falla de inmediato con un error sobre `--mcp-config`

Tu ccam es anterior a la 0.6.0 y le pasa `--mcp-config` a Remote Control. Ejecuta `ccam update`. Con un ccam actual, el mismo error significa que antes de `rc` había una opción desconocida con un valor, y ccam tomó ese valor por el comando; pon `rc` justo después del nombre de la cuenta.

### Un cambio hecho con `ccam mcp` no llega a Remote Control

`ccam mcp add` y `remove` solo actualizan las copias de las cuentas que no están en ejecución, y lo indican: `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Detén Remote Control y vuelve a iniciarlo; ccam verá que `mcp.json` cambió y volverá a preguntar.

### Se usa mi servidor en vez del servidor del grupo

Si la cuenta tiene un servidor propio con el mismo nombre que uno del grupo, la copia lo deja como está y lo indica: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`. Para usar el del grupo, quita el de la cuenta (`claude mcp remove -s user <name>`); para darles tu versión a todas las cuentas, muévela al grupo con `ccam mcp import work <server> --force`. Las copias de seguridad de `.claude.json` están en `~/.local/state/ccam/mcp/work/backups/`, que conserva las cinco más recientes.

### Quiero quitar los servidores copiados

`ccam mcp remove <server>` quita un servidor del grupo y de todas las copias. Para volver al estado anterior a la copia, restaura la copia de seguridad más reciente de `~/.local/state/ccam/mcp/work/backups/` mientras no haya ninguna sesión de la cuenta en ejecución.

### Remote Control pregunta si confías en la carpeta, o sale si no hay terminal

La confianza en las carpetas se guarda por cuenta en `.claude.json`, así que una carpeta en la que ya confiaste con `personal` es nueva para `work`. Ejecuta `ccam work` una vez en esa carpeta y acepta; después, inicia Remote Control allí.

### "You must be logged in with a Claude account that has a subscription"

Remote Control necesita un inicio de sesión con una suscripción de Claude. Comprueba el correo de la cuenta en `ccam list` y, si hace falta, vuelve a iniciar sesión con `ccam login work`.

### La sesión no aparece en el teléfono

La app de Claude o claude.ai/code tienen la sesión iniciada con otra cuenta de Claude. Compárala con el correo que muestra `ccam list` para `work`.

### ccam avisa de que otra sesión de Claude Code comparte el historial de conversaciones en esta carpeta

Otra cuenta del mismo grupo de historial se está ejecutando en la misma carpeta. Si las dos cuentas continúan la misma conversación, el historial puede mezclarse. Responde `y` solo si van a trabajar en conversaciones distintas, o inicia Remote Control en otra carpeta.

## Páginas relacionadas

- [Cambiar de cuenta](/features/launch)
- [Servidores MCP compartidos](/features/mcp)
- [Compartir entre cuentas](/features/share)
- [Agregar cuentas](/features/accounts)
