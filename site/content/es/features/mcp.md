---
title: "Servidores MCP compartidos"
description: "Mantén una sola lista de servidores MCP por grupo con ccam mcp add, add-json, list, remove e import; llega a cada cuenta con --mcp-config o por sincronización."
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

Con `ccam mcp` agregas un servidor MCP una sola vez para todas tus cuentas, y con `ccam mcp import` compartes con las demás un servidor que agregaste dentro de una sesión. Claude Code guarda los servidores MCP de usuario en `.claude.json`, el mismo archivo que contiene el inicio de sesión de la cuenta, así que ese archivo no se puede compartir entre cuentas. En su lugar, ccam guarda los servidores compartidos en un archivo del grupo, `mcp.json`, y se lo entrega al iniciar a todas las cuentas del grupo.

## Uso

`ccam mcp list` no cambia nada y admite `--dry-run`; `add`, `add-json`, `remove` e `import` la rechazan y no cambian nada. `-h` o `--help` después de cualquiera de ellos muestra su ayuda.

### Agregar un servidor

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

`ccam mcp add <name> -- <command>` agrega un servidor local (stdio): Claude Code ejecuta el comando que va después de `--`, con sus argumentos. `-e` o `--env KEY=VALUE` le da a ese comando una variable de entorno, y se puede repetir.

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

`--url` agrega un servidor remoto al que Claude Code accede por la red. `--transport` indica cómo: `http`, el valor predeterminado, o `sse`. `--header 'Name: value'` envía un encabezado HTTP con cada solicitud, como un token, y se puede repetir. `add` necesita un comando después de `--` o bien `--url`; si no, falla con `a command to run (after --) or --url is required`. `--header` solo vale para los servidores con `--url`, y `--env`, solo para los servidores de comando.

Un cambio surte efecto a partir del siguiente inicio de cada cuenta; las sesiones en ejecución conservan los servidores con los que arrancaron:

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

Si agregas un nombre que el grupo ya tiene, se reemplaza su definición y se imprime `updated` en lugar de `added`. Los servidores solo llegan a una cuenta si está en ese grupo y el grupo comparte MCP (`ccam group set <group> --add mcp`); si el grupo no lo comparte, `add` te lo indica.

### Agregar un servidor desde JSON

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

`ccam mcp add-json` acepta el mismo JSON que `claude mcp add-json`. La definición debe ser un objeto con un `command` o una `url`.

### Elegir el grupo

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g` o `--group` pone el servidor en otro grupo. Sin esta opción, `add`, `add-json` y `remove` usan el único grupo en el que alguna cuenta comparte MCP o, si no hay uno solo, `default`. `import` siempre usa el grupo en el que la cuenta comparte MCP, y `list` muestra todos los grupos; por eso `-g` no les afecta.

### Listar y quitar servidores

```sh
ccam mcp list
ccam mcp remove ctx
```

`ccam mcp list` muestra los servidores de todos los grupos:

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

Debajo de los grupos, nombra cada servidor que no llega a las demás cuentas:

- `only in account work: pg` para un servidor que una cuenta agregó para sí misma;
- `only in account side, for /home/me/code/app only: notes` para uno agregado para una sola carpeta (con `claude mcp add` sin más; consulta más abajo);
- `account work has its own …, used in its sessions in place of the group's` cuando un servidor propio de una cuenta tiene el nombre de un servidor del grupo;
- el `.mcp.json` de esta carpeta, con las cuentas en las que está pendiente de aprobación (`waiting for approval in`);
- los servidores que están `in no account, only in ~/.claude.json (plain claude's)`, con el comando [`ccam migrate --mcp`](/features/migrate) que los copia.

`ccam mcp remove ctx` quita el servidor del grupo y de las copias que los inicios de Remote Control hicieron en el `.claude.json` de las cuentas.

### Compartir los servidores propios de una cuenta

```sh
ccam mcp import work
ccam mcp import work gh --force
```

`ccam mcp import work` mueve los servidores que solo tiene `work`, incluidos los que tiene para una sola carpeta, al grupo en el que comparte MCP, y los quita de su `.claude.json` después de hacer una copia de seguridad. Si el grupo ya usa el nombre de un servidor para una definición distinta, ese servidor se omite. `--force`, en cambio, reemplaza la definición del grupo después de guardar el `mcp.json` anterior, y `--keep-local` deja las entradas en el `.claude.json` de la cuenta ([cómo](#leaving-and-joining)).

## Cómo funciona

Los archivos que intervienen:

- `~/.local/share/ccam/groups/<group>/mcp.json`: los servidores compartidos, `{"mcpServers": {…}}`, el formato que lee `--mcp-config`. Se escribe mediante un archivo temporal y un cambio de nombre, con el modo `0600`, porque las entradas de servidor suelen llevar claves de API, y solo con el bloqueo `<group>/.mcp.json.lock` tomado, de modo que dos comandos `ccam mcp add` ejecutados a la vez conservan los servidores de ambos.
- `~/.local/share/ccam/profiles/<name>/.claude.json`: el archivo propio de Claude Code con los servidores de la cuenta. ccam solo lee su valor `mcpServers`, buscando esa única clave, y nunca analiza el archivo entero durante un inicio.
- `~/.local/state/ccam/mcp/<name>/`: el archivo `seen`, el `sync-stamp` (con un hash de cada copia que escribió ccam, para distinguir una copia que nadie ha cambiado de una que editaste), `sync-checked` (lo que vio la estrategia de sincronización la última vez), `kept` (los servidores que la cuenta conservó al dejar de compartir MCP) y las copias de seguridad de `.claude.json`.

Hay dos estrategias, que se eligen con `mcp_strategy` en `~/.config/ccam/config.toml`. La predeterminada es la estrategia de opción (flag), que pasa los servidores en la línea de comandos:

<!-- motion:mcp-flag -->

1. ccam busca el grupo MCP de la cuenta y comprueba con un solo `stat` que existe el `mcp.json` del grupo, sin analizarlo.
2. ccam pone `--mcp-config=<path>` justo después de `claude`, antes de tus argumentos, así que tu propio `--mcp-config` o `--strict-mcp-config` se siguen aplicando por encima.
3. ccam comprueba si el `.claude.json` de la cuenta cambió desde el último inicio, y solo en ese caso analiza sus servidores.
4. ccam se reemplaza a sí mismo por Claude Code (`exec`).

El argumento va justo después de `claude`, antes de los tuyos:

<!-- motion:launch-mcp -->

La ruta se pasa como un solo argumento, `--mcp-config=<path>`, y no como dos. El `--mcp-config` de Claude Code admite varios valores, así que `claude --mcp-config a.json "prompt"` leería el prompt como un segundo archivo de configuración y fallaría con `MCP config file not found`. La forma de un solo argumento lo evita, de modo que un prompt o un subcomando que venga después funciona. ccam busca el subcomando de Claude Code en los argumentos igual que Claude Code, saltándose las opciones junto con sus valores, y omite la opción donde Claude Code la rechaza: con `remote-control` o `rc` (más abajo), con un comando de sesiones en segundo plano que va en primer lugar (`attach`, `logs`, `stop`, `kill`, `respawn`, `rm`) y con `ccam work mcp list`, `get` y `remove`. Con estos tres, ccam nombra en su lugar los servidores del grupo en la salida de error estándar:

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

Todos los demás subcomandos y todas las sesiones conservan la opción. Claude Code carga los servidores de `--mcp-config` además de los propios de la cuenta; si coincide un nombre, gana la entrada de `.claude.json`. La estrategia de opción solo escribe en `.claude.json` para Remote Control, cuando una cuenta deja de compartir MCP o vuelve a compartirlo ([más abajo](#leaving-and-joining)), y para `ccam mcp import`.

`claude remote-control` (`rc`) no admite `--mcp-config`, y sus sesiones solo leen los servidores de `.claude.json`. Con `ccam work rc`, ccam omite la opción y, en una terminal, pregunta si quieres copiar los servidores del grupo en `.claude.json`, con una copia de seguridad, como hace la estrategia `sync`. Pregunta hasta que existe una copia y, a partir de ahí, solo vuelve a preguntar cuando cambia el `mcp.json` del grupo o falta un servidor copiado ([Remote Control](/guides/remote-control#what-ccam-does)). Como esa copia gana a `--mcp-config` cuando coincide un nombre, `ccam mcp add`, `add-json`, `remove` e `import` actualizan las copias que tienen las demás cuentas del grupo:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

La línea `✓ Updated` solo aparece cuando cambia una copia. Una copia que creó una versión anterior de ccam se pone al día de la misma forma, igual que la que queda después de `ccam migrate`.

Un servidor que se agrega dentro de una sesión con `claude mcp add` solo acaba en el `.claude.json` de esa cuenta. `claude mcp add` sin más usa el ámbito local: el servidor se carga solo para esa cuenta y en esa carpeta (`-s user` lo deja disponible para la cuenta en todas las carpetas). ccam no puede verlo en el momento, porque Claude Code ya ha reemplazado el proceso de ccam; por eso lo comprueba en el siguiente inicio. El archivo `seen` guarda la fecha de modificación de `.claude.json` y los nombres de los servidores de los que ya avisó. Si la fecha cambia, ccam compara los nombres con el grupo e imprime una sugerencia por cada servidor nuevo, una sola vez y sin esperar ninguna respuesta, con cualquiera de las dos estrategias:

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

La sugerencia también nombra un servidor propio de la cuenta que tenga el nombre de un servidor del grupo, porque en las sesiones de la cuenta gana el suyo.

Con `mcp_strategy = "sync"`, los servidores aparecen en `claude mcp list` y en `/mcp` como servidores de usuario normales, y ccam los escribe en el `.claude.json` de cada cuenta antes del inicio:

<!-- motion:mcp-sync -->

1. ccam compara la fecha de modificación del `mcp.json` del grupo con `sync-stamp`, y el `.claude.json` de la cuenta con lo que vio la última vez. Si ninguno de los dos cambió, no pasa nada más. Si no, comprueba también que todos los servidores del grupo siguen en `.claude.json`, y vuelve a poner la copia que falte (`put back group default's MCP servers that were gone from account work's .claude.json: ctx`).
2. Toma el bloqueo propio de Claude Code, la carpeta `.claude.json.lock` que está junto al archivo y que crea con `mkdir`. Espera hasta 2 segundos y considera obsoleto un bloqueo de más de 10 segundos, igual que la biblioteca de bloqueo de Claude Code.
3. Guarda el `.claude.json` actual en `backups/`, dentro de la carpeta de estado, y conserva los 5 más recientes.
4. Pone todos los servidores del grupo en `mcpServers`, quita los servidores que escribió antes y que el grupo ya no tiene, y escribe el archivo de forma atómica con su modo original, pero solo si algo cambió. Solo cambia o quita las copias que escribió él y que nadie ha tocado desde entonces. Si la cuenta tiene un servidor propio con el mismo nombre que uno del grupo, ccam conserva el de la cuenta y lo dice una vez: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`.
5. Registra la nueva marca con un hash de cada copia, y Claude Code arranca sin `--mcp-config`.

La sincronización se omite, con `ccam: account work is already running, skipping MCP sync`, si hay una sesión de la cuenta en ejecución, sin importar cómo se haya iniciado Claude Code, porque Claude Code reescribe `.claude.json` mientras se ejecuta. Si la sincronización falla, se imprime `ccam: MCP sync failed (launching anyway): …` y el inicio sigue adelante.

### Salir y volver a unirse

Una cuenta que deja de compartir MCP (`ccam group leave`, `ccam group set --remove mcp`, `ccam group remove --leave`) conserva los servidores del grupo: el plan los copia en su `.claude.json`, con una copia de seguridad, y los servidores propios con los mismos nombres se quedan como están. Con `--fresh` no recibe ninguno, y el plan enumera los servidores que dejan de cargarse. Cuando vuelve a unirse a un grupo que tiene esos servidores, se quitan las copias conservadas que nadie ha cambiado, para que le lleguen los cambios que haga después el grupo.

`ccam mcp import` mueve los servidores propios de una cuenta a su grupo:

<!-- motion:mcp-import -->

ccam lee los servidores de la cuenta, los propios y los que tiene para una sola carpeta, y compara cada uno con el servidor del grupo que tiene el mismo nombre, sin tener en cuenta el orden de las claves ni los espacios. Un servidor de carpeta pasa a ser un servidor del grupo para todas las carpetas (`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`); un mismo nombre con dos definiciones de carpeta distintas se rechaza. Los servidores de plugins no se ofrecen, porque ya los trae el plugin. Un servidor que el grupo no tiene, o que tiene con la misma definición, se copia. Uno distinto se omite, porque la definición del grupo es la que usan todas las demás cuentas:

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

Con `--force`, el servidor del grupo se reemplaza, y antes se guarda el `mcp.json` anterior en `.ccam-backup/<time>/mcp.json`, dentro de la carpeta del grupo. Después, ccam quita las entradas copiadas del `.claude.json` de la cuenta, las propias y las de carpeta, en una sola escritura, con el mismo bloqueo y después de hacer una copia de seguridad en la carpeta de estado. ccam mantiene bloqueado el `mcp.json` del grupo desde que lee el archivo hasta que se quitan esas entradas, para que nadie quite el servidor del grupo entretanto. Hace falta porque la entrada de la cuenta ganaría a la del grupo si coincidieran los nombres. Con `--keep-local`, las entradas se quedan en el `.claude.json` de la cuenta.

## Seguridad y casos límite

- **Inicios de sesión.** Los servidores que inician sesión con OAuth guardan sus tokens en el `.credentials.json` de cada cuenta (`mcpOAuth`), no en la lista de servidores, así que compartir un servidor no comparte su inicio de sesión. Inicia sesión una vez por cuenta con `/mcp`. ccam nunca copia inicios de sesión, y [`ccam migrate`](/features/migrate) tampoco: un token de actualización copiado cierra la sesión de todos los demás que lo tienen. [`ccam ext`](/features/ext) y `ccam doctor` nombran los servidores en los que una cuenta no ha iniciado sesión y otra sí, y `ccam next --continue` indica cuáles le faltan a la cuenta nueva. El grupo nunca recibe un archivo de inicio de sesión.
- **Cuentas en ejecución.** `import` copia al grupo, pero deja las entradas propias de una cuenta en ejecución y lo indica; vuelve a ejecutarlo cuando termine la sesión. La sincronización omite las cuentas en ejecución. Los dos detectan también las sesiones de Claude Code iniciadas sin ccam.
- **Copias para Remote Control.** La copia de una cuenta en ejecución no se toca: `Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Con `mcp_strategy = "sync"` no hay nada que actualizar, porque cada inicio sincroniza.
- **Archivos dañados.** Si `.claude.json` no es un JSON válido, la sincronización no lo toca e informa del error. Si no consigue el bloqueo en 2 segundos, ccam avisa con `could not lock … (Claude Code is writing the file)`.
- **Cuentas que no comparten MCP.** `import` se niega y te indica que antes pongas la cuenta en un grupo que comparta MCP (`ccam group join <group> side`).
- **Nombres de grupo.** `-g` solo admite un nombre de grupo, que se convierte en una carpeta dentro de `groups/`, por lo que se rechazan nombres como `../x`.

## Páginas relacionadas

- [Compartir entre cuentas](/features/share)
- [Copiar una configuración existente](/features/migrate)
- [Usar Remote Control con ccam](/guides/remote-control)
- [Referencia de comandos](/docs/commands)
