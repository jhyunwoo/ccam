---
title: "Agregar cuentas"
description: "Agrega cuentas de Claude Code con ccam add, inicia sesión en una máquina remota, registra carpetas existentes con ccam import y lista, renombra o quita cuentas."
updated: 2026-12-26
order: 1
translation: machine
sourceHash: "710d1d1f0a06"
---

Cada cuenta de ccam es una carpeta de configuración de Claude Code independiente, con su propio inicio de sesión. `ccam add` crea una cuenta e inicia sesión en ella, y `ccam import` registra una carpeta que ya tienes, como `~/.claude`. Esta página también explica cómo listar, renombrar y quitar cuentas.

## Uso

Cuando un comando acepta `<name|number>`, puedes indicar el nombre de la cuenta o su número de posición (la columna `#` de `ccam list`). Como `ccam list` y `ccam completion` no cambian nada, admiten `--dry-run`. Los comandos que cambian cuentas (`add`, `login`, `logout`, `use`, `rename`, `remove` e `import`) la rechazan con `` --dry-run is not supported by `ccam add`; nothing was changed `` (con el nombre del comando correspondiente).

### Agregar una cuenta

```sh
ccam add
```

En una terminal y sin opciones, `ccam add` abre un asistente con estos pasos:

1. el nombre de la cuenta, salvo que ya lo hayas indicado;
2. cómo inicia sesión la cuenta: con un inicio de sesión de Claude ahora, con una clave de API o con un inicio de sesión de Claude más tarde;
3. a qué grupos unirse, con `default` marcado (si todavía no hay ningún grupo, muestra lo que compartirá el grupo `default`);
4. `Create a shortcut command for work? [y/N]`;
5. un resumen para confirmar.

`Esc` vuelve al paso anterior. Tras el resumen, ccam crea la cuenta y, si elegiste iniciar sesión en Claude en ese momento, ejecuta `claude auth login`, que abre la página de inicio de sesión en el navegador.

```sh
ccam add work --shortcut ccwork
ccam add side --no-login --group default --group team
```

Si pasas `--group`, `--no-group`, `--shortcut` o `--no-login`, o si ejecutas el comando sin terminal (por ejemplo, desde una tubería), no se abre el asistente y tienes que indicar el nombre. ccam trata cada opción así:

- `--shortcut <command>`: antes de crear nada, ccam comprueba que el nombre del comando cumple las [reglas de los atajos](/features/shortcuts), y crea el comando en `~/.local/bin` como último paso. Sin esta opción no se crea ningún atajo.
- `--group <group>`: la cuenta se une a este grupo en lugar de a `default`. Repite la opción para unirla a varios grupos. ccam crea `default` si no existe, pero rechaza cualquier otro grupo que todavía no exista y te remite a `ccam group add`.
- `--no-group`: la cuenta no se une a ningún grupo y no comparte nada.
- `--no-login`: ccam crea la cuenta sin iniciar sesión. Inicia sesión más tarde con `ccam login <name>`.
- `--api --key-from <source>`: la cuenta usa una clave de API en lugar de un inicio de sesión de Claude ([cuentas con clave de API](/features/api)).

Los nombres de cuenta tienen de 1 a 32 caracteres entre `a-z`, `0-9`, `-` y `_`, y empiezan por una letra o un dígito. Un nombre no puede estar formado solo por dígitos, porque `ccam 2` significa la posición 2. Tampoco puede ser un comando de ccam (`add`, `list`, `ls`, `run`, `use`, `next`, `usage`, `u`, `share`, `mcp`, `login`, `logout`, `rename`, `remove`, `rm`, `import`, `migrate`, `doctor`, `shims`, `shortcut`, `completion`, `help`, `version`, `statusline`, `update`, `uninstall`, `folder`, `pick`, `ext`, `group`, `groups`, `hook`, `agent`, `agents`, `attach`, `ccusage`), de modo que `ccam <name>` nunca es ambiguo.

La primera cuenta que agregas pasa a ser la cuenta predeterminada. Sin `--group`, una cuenta nueva se une al grupo `default`. La primera cuenta crea ese grupo, que comparte los servidores MCP, la configuración, `CLAUDE.md` y las extensiones; consulta [compartir entre cuentas](/features/share). En Windows, los archivos solo se pueden enlazar en el modo de desarrollador. Sin él, la primera cuenta crea `default` solo con `mcp` y `extensions` y avisa de ello (`Note: files can be linked on Windows only in Developer Mode (Settings > System > For developers), so group default shares only mcp, extensions. …`); además, ccam rechaza `--group` con un grupo que comparta la configuración, la memoria o el historial.

### Iniciar sesión en una máquina remota

Por SSH, la parte de `claude auth login` que ocurre en el navegador puede fallar. Claude Code espera el inicio de sesión en un servidor de callback de la máquina remota (`http://localhost:<port>/callback`), pero el navegador que completa el inicio de sesión se ejecuta en tu computadora, donde esa dirección no lleva a ninguna parte, y el navegador muestra un error como `ERR_CONNECTION_REFUSED`. Aun así, la dirección contiene el código de un solo uso, de modo que ccam puede entregarlo:

<!-- motion:accounts-relay -->

ccam no le cede tu terminal a Claude Code. Conecta la entrada estándar de Claude Code a una tubería y copia en ella cada línea que escribes, así que un código que pegues cuando Claude Code pide `Paste code here` le sigue llegando. Si una línea es una dirección de callback, ccam solo la acepta si su host es `localhost`, `127.0.0.1` o `[::1]`, tiene un puerto, su ruta es `/callback` y contiene tanto `code` como `state`; `http://` se puede omitir. Después, ccam solicita esa dirección en el servidor con un tiempo de espera de 10 segundos y sin seguir redirecciones, tal como lo habría hecho el navegador. La solicitud llega al servidor de callback del `claude auth login` que está esperando (la línea discontinua del diagrama). Claude Code recibe el código y guarda el inicio de sesión; en Linux, en `.credentials.json`, dentro de la carpeta de la cuenta. Una línea pegada nunca puede hacer que ccam se conecte a otro host.

ccam imprime esto antes de que empiece el inicio de sesión:

```text
On a remote machine? If your browser ends up on an http://localhost:…/callback page that does not load, paste that address here.
```

Si todo va bien, imprime `→ Passed the sign-in to Claude Code on this machine.`

Mientras el inicio de sesión espera una entrada en una terminal, ccam desactiva el eco y el modo de línea de la terminal y muestra un `*` por cada carácter que escribes, para que el código o la dirección de callback que pegues no aparezcan en pantalla. ccam se encarga de editar la línea: `Enter` envía la línea, `Backspace` borra un carácter y `Ctrl+D` en una línea vacía termina la entrada. La terminal se restaura al terminar el inicio de sesión, y también con `Ctrl+C`, `SIGTERM` o `SIGHUP`, que siguen cerrando ccam. Si la entrada estándar y la salida de error estándar no son una terminal, las líneas se copian tal como llegan.

### Registrar una carpeta que ya tienes

```sh
ccam import
ccam import ~/.claude-ops --name ops
```

`ccam import` registra una carpeta en su ubicación actual, como `dir` en `config.toml`, en lugar de crear una nueva. Nunca la mueve ni la copia: con un token de actualización copiado, cada copia cerraría la sesión de la otra.

Sin una carpeta como argumento, busca carpetas `~/.claude` y `~/.claude-*` sin registrar y pregunta por cada una; `-y` o `--yes` importa sin preguntar todas las que encuentra. Los nombres salen de la carpeta (`~/.claude` es `main`, `~/.claude-work` es `work`, `~/.claude-2` es `acct2`). Si ccam no puede deducir un nombre, o el nombre ya está en uso, muestra la carpeta junto con el comando `--name` que debes ejecutar. Si alguna de las carpetas encontradas falla, aparece como `Skipped <path>: <reason>` y las demás se importan.

`ccam import ~/.claude-ops --name ops` registra solo esa carpeta, con el nombre `ops`; sin `--name`, el nombre sale de la carpeta, como en el caso anterior. `--name` solo funciona junto con una carpeta, así que `ccam import --name ops` se rechaza con `--name needs a folder: ccam import <folder> --name ops`.

ccam hace primero todas las preguntas y después vuelve a cargar `config.toml` y registra las carpetas, así que se conservan los cambios que otros comandos de ccam hayan guardado entretanto. Las líneas `✓` aparecen después de guardar.

Sin `CLAUDE_CONFIG_DIR`, Claude Code guarda `.claude.json` en tu carpeta personal, junto a `~/.claude`. Por eso, cuando importas `~/.claude` y no tiene su propio `.claude.json`, ccam crea el enlace `~/.claude/.claude.json` que apunta a `~/.claude.json`. Así, `claude` a secas y `ccam main` ven la misma cuenta.

Si `~/.claude` tiene su propio `.claude.json` además de `~/.claude.json`, ccam deja los dos y te avisa. `ccam main` usaría el de dentro y `claude` a secas el de fuera, cada uno con sus propios datos de inicio de sesión y servidores MCP. Para quedarte con uno solo, reemplaza el archivo de dentro por un enlace ([doctor](/features/doctor) también lo señala).

Si la carpeta tiene el mismo inicio de sesión que una cuenta ya registrada (una carpeta copiada), ccam te avisa: la que lo renueve primero cerrará la sesión de la otra, así que ejecuta `ccam login <name>` antes de usarla.

Las cuentas importadas no pertenecen a ningún grupo hasta que las agregas a uno (`ccam group join <group> <name>`), y no se les crea ningún atajo.

### Listar las cuentas y elegir la predeterminada

```sh
ccam list
ccam list --json
ccam use 2
```

`ccam list` (o `ccam ls`) muestra la posición, el nombre, el atajo, el correo, los grupos y el último uso, con `*` delante de la cuenta predeterminada. El correo es el de la sesión que la carpeta tiene iniciada ahora (según su `.claude.json`); si no coincide con el que registró ccam, el registrado aparece a continuación como `(was …)`:

```console
$ ccam list
   #  Name      Shortcut  Email             Groups        Last used
*  1  work      ccwork    user@example.com  default team  -
   2  personal  -         me@side.dev       default       -
```

```console
$ ccam list
   #  Name      Shortcut  Email                                     Groups   Last used
*  1  work      ccwork    other@company.com (was work@example.com)  default  2m ago
```

`ccam list` agrega una columna `Organization` cuando las cuentas pertenecen a más de una organización (los planes personales muestran `personal`).

`ccam list --json` imprime las cuentas en JSON para usarlas en scripts. Cada cuenta es un objeto con `slot`, `shortcut`, `name`, `email` (el del inicio de sesión actual, como en la tabla), `default`, `dir`, `last_used` (se omite si la cuenta nunca se ha iniciado), `groups`, `share`, `plan` y `org`. `share` asigna a cada elemento (`mcp`, `settings`, `memory`, `extensions`, `history`) el grupo del que proviene, o `"local"`.

`ccam use 2` convierte la cuenta de la posición 2 en la predeterminada, es decir, la que se inicia cuando no indicas ningún nombre de cuenta y ninguna [carpeta](/features/folder) tiene una cuenta asignada. Solo cambia `default` en `config.toml` y no admite opciones.

### Volver a iniciar sesión y cerrar sesión

```sh
ccam login work
ccam login --expired
```

`ccam login work` vuelve a iniciar sesión en la cuenta existente `work`, igual que hace `ccam add` ([Cómo funciona](#how-it-works), pasos 5 y 6). Claude Code solo usa el correo como sugerencia para la página de inicio de sesión, así que puedes acabar con la sesión iniciada en una cuenta de Claude distinta de la anterior; ccam compara el nuevo inicio de sesión con `[profile.login]` y te lo indica (`ccam: this login is other@company.com, but work was dev@company.com before.`). Conserva el nuevo inicio de sesión y te explica cómo deshacerlo: ``To undo it, run `ccam login work` again and sign in as dev@company.com.``

Iniciar sesión en otra cuenta de Claude también descarta el [registro de límite](/features/usage#the-limit-record) de la cuenta, porque esos límites eran de la otra cuenta. Si otra cuenta de ccam tiene la sesión iniciada en la misma cuenta de Claude, ccam te avisa de que las dos comparten sus límites de uso.

`ccam login --expired` inicia sesión, una tras otra, en todas las cuentas que nunca han iniciado sesión o cuyo inicio de sesión ha vencido, ya sea porque venció su token de actualización o porque Claude Code borró el inicio de sesión después de que el servidor lo rechazara. Antes de abrir el primer navegador, comprueba que `config.toml` se puede guardar. `--expired` es la única opción de `ccam login`.

```sh
ccam logout side
```

`ccam logout side` ejecuta `claude auth logout` en la cuenta y borra el correo guardado; el registro del inicio de sesión se conserva, y el siguiente inicio de sesión se compara con él. Claude Code revoca el inicio de sesión y elimina lo que guarda para la cuenta, incluidas las sesiones iniciadas en servidores MCP. Por eso ccam te avisa y te pregunta antes cuando:

- la cuenta tiene sesiones iniciadas en servidores MCP;
- la cuenta está en ejecución (sus sesiones también se cierran);
- la carpeta de otra cuenta tiene el mismo inicio de sesión (una carpeta copiada), que el cierre de sesión también revoca.

Por ejemplo:

```console
$ ccam logout side
Logging out also removes side's MCP server sign-ins (linear); sign in to them again with /mcp.
Log out side? [y/N]
```

`-y` o `--yes` cierra la sesión sin preguntar. Para iniciar sesión con otra cuenta de Claude, basta con `ccam login <name>`, que además conserva las sesiones iniciadas en servidores MCP.

### Renombrar y quitar cuentas

```sh
ccam rename side personal
ccam remove personal
```

`ccam rename side personal` cambia el nombre de la cuenta `side` a `personal`. La carpeta, el estado que ccam guarda con ese nombre y las notas de sesión pasan al nombre nuevo; si era la cuenta predeterminada, lo sigue siendo, y su atajo conserva su propio nombre y sigue funcionando. No admite opciones.

`ccam remove personal` pregunta primero. Después cierra la sesión de la cuenta si ccam creó su carpeta, mueve la carpeta a la papelera, en `~/.local/share/ccam/trash/`, y elimina el atajo de la cuenta. `-y` o `--yes` la quita sin preguntar. Una cuenta registrada con `ccam import` conserva su carpeta y su inicio de sesión ([Seguridad y casos límite](#safety-and-edge-cases)).

Ninguno de los dos comandos funciona mientras Claude Code se está ejecutando con esa cuenta. En [Renombrar y quitar](#rename-and-remove) se detalla qué se mueve, en qué orden y cuándo conserva la carpeta su nombre anterior.

### Autocompletado del shell

```sh
ccam completion zsh > "${fpath[1]}/_ccam"
```

`ccam completion zsh` imprime un script de autocompletado para zsh que también completa los nombres de cuenta; el ejemplo lo guarda en la primera carpeta del `fpath` de zsh. `bash`, `fish` y `powershell` funcionan igual, y cualquier otro shell falla con `only bash, zsh, fish and powershell are supported`.

## Cómo funciona

Al agregar una cuenta, ccam crea su carpeta, la une a sus grupos, guarda la configuración, inicia sesión y crea el atajo, en ese orden. Cuando ejecutas `ccam add work --shortcut ccwork`, ccam sigue estos pasos:

<!-- motion:accounts-add -->

1. ccam comprueba el nombre y el atajo antes de crear nada.
2. ccam crea `~/.local/share/ccam/profiles/work/` con el modo `0700` y le asigna a la cuenta el número de posición libre más bajo, de modo que el número de una cuenta quitada se reutiliza. La primera cuenta pasa a ser la predeterminada.
3. La cuenta se une a sus grupos (`default`, salvo que `--group` o `--no-group` indiquen otra cosa; la primera cuenta crea `default`), y ccam enlaza con ellos la carpeta nueva y vacía, por ejemplo `settings.json` con `groups/default/settings.json`. Si esto falla, se elimina la carpeta nueva, porque una carpeta sobrante bloquearía cada reintento con `folder already exists`.
4. La cuenta se guarda en `~/.config/ccam/config.toml` mediante un archivo temporal, `fsync` y `rename`, así que un fallo nunca deja la configuración a medio escribir.
5. ccam ejecuta `claude auth login` con `CLAUDE_CONFIG_DIR` apuntando a la carpeta de la cuenta, y con `--email` y el último correo de la cuenta para que la página de inicio de sesión aparezca ya rellena. Si el inicio de sesión falla, la cuenta se conserva, y ccam imprime el error y te indica que ejecutes `ccam login work` más tarde.
6. ccam lee `oauthAccount` de `profiles/work/.claude.json`: el correo, los ID de la cuenta y de la organización, el nombre de la organización y el plan (`claude_max`, `claude_team` …). Como ese archivo puede ocupar varios megabytes, ccam busca solo esa clave en lugar de analizarlo entero. ccam guarda estos datos en `[profile.login]`, dentro de `config.toml`.
7. ccam enlaza `~/.local/bin/ccwork` con el binario de ccam, que al arrancar busca `argv[0]` en `config.toml`, y registra el enlace en `~/.local/state/ccam/shortcuts.json`. Si no se puede crear el enlace, la cuenta se agrega de todos modos, ccam explica el motivo (`Could not create shortcuts: …`) y el resumen muestra `shortcut: ccwork (not created; see above)`.

Un inicio de sesión puede tardar minutos, y mientras tanto otro proceso de ccam puede guardar la configuración. Por eso, los comandos que esperan vuelven a cargar `config.toml`, aplican su único cambio (aquí, el correo) y guardan. Por el mismo motivo, `ccam remove` vuelve a cargarlo después de preguntar.

### Renombrar y quitar

`ccam rename` y `ccam remove` actúan sobre la carpeta de la cuenta y sobre lo que ccam guarda en otros lugares con el nombre de la cuenta, que es lo siguiente:

- `~/.local/state/ccam/last-used/<name>`;
- `~/.local/state/ccam/mcp/<name>`;
- las cachés de uso `~/.local/state/ccam/usage/<name>.json` y `<name>.statusline.json`;
- el registro de límite `<name>.limit.json`;
- las notas de sesión de `~/.local/state/ccam/handoff/<name>/`.

`ccam remove work` los procesa en este orden:

<!-- motion:accounts-remove -->

1. `ccam remove` se niega primero si la cuenta está en ejecución; después pregunta y vuelve a comprobarlo cuando respondes (así detecta una sesión iniciada mientras la pregunta estaba abierta).
2. Antes de cambiar nada, comprueba que `config.toml` se puede guardar.
3. Si la cuenta comparte extensiones, ccam reescribe los archivos `installed_plugins.json` y `known_marketplaces.json` del grupo, porque Claude Code guarda rutas absolutas de plugins que pueden pasar por la carpeta de esta cuenta.
4. A continuación se cierra la sesión de las cuentas gestionadas (aquellas cuya carpeta creó ccam, a diferencia de las registradas con `ccam import`): `claude auth logout` se ejecuta en su carpeta, para que no quede ningún inicio de sesión válido esperando en la papelera (ni, en macOS, en un elemento del Llavero con el nombre de la carpeta, que heredaría una cuenta posterior con ese nombre). Este paso se omite en las cuentas con clave de API y cuando la carpeta de otra cuenta tiene el mismo inicio de sesión, que el cierre de sesión también revocaría. Si el cierre de sesión falla, se informa y la eliminación continúa.
5. ccam mueve la carpeta a `~/.local/share/ccam/trash/<name>-<time>/`, la cuenta sale de `config.toml`, se eliminan las rutas de la lista anterior para que una cuenta posterior con el mismo nombre no las herede y se quita el enlace del atajo: `✓ side removed (folder moved to /home/you/.local/share/ccam/trash/side-20261023-212306; logged out first)`.

Si al final `config.toml` no se puede guardar, la carpeta vuelve de la papelera. Para recuperar una cuenta quitada, restaura la carpeta desde la papelera y vuelve a iniciar sesión.

`ccam rename` cambia el nombre de la carpeta y reescribe las rutas de plugins de su `plugins/` para que apunten a la carpeta nueva en lugar de a la anterior. Pasa las rutas de la lista al nombre nuevo y mantiene la cuenta como predeterminada si lo era. También actualiza las notas de sesión, para que `ccam next --continue` las siga encontrando. El atajo conserva su nombre. Si falla la reescritura de los plugins, o no se puede guardar `config.toml`, la carpeta recupera su nombre anterior.

En macOS, y en Windows cuando Claude Code guarda los inicios de sesión en el Administrador de credenciales, la carpeta en sí conserva su nombre anterior, porque el inicio de sesión y las sesiones iniciadas en servidores MCP se guardan con la ruta de la carpeta, y al mover la carpeta se perdería la sesión. En ese caso, la configuración registra la carpeta como `folder` junto al nombre nuevo, y ccam dice `its folder stays …: the macOS Keychain keeps the login under the folder's path`.

## Seguridad y casos límite

- `ccam rename` y `ccam remove` se niegan a actuar mientras la cuenta está en ejecución, con ``work is running; quit its Claude Code sessions first (`ccam agents` lists them, `ccam work stop <id>` ends a background one)``, porque la sesión sigue escribiendo en la carpeta. La comprobación detecta Claude Code sin importar cómo se haya iniciado: con ccam, con `claude` a secas, desde un IDE, en sesiones en segundo plano y con su daemon.
- `ccam rename`, `ccam remove` y `ccam logout` se niegan mientras otro proceso de ccam renueva o cambia ese inicio de sesión: ``another ccam process is using the login of work right now (a refresh, rename, remove or logout); try again in a moment``.
- Mientras otro proceso de ccam está cambiando los grupos, `ccam rename` y `ccam remove` se niegan con `another ccam process is changing the groups right now; try again when it is done`; si un cambio se quedó a medias, con ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.
- Con una cuenta importada, `ccam remove` conserva la carpeta y su inicio de sesión, para que `claude` a secas los siga usando. Si la cuenta está en grupos, primero sale de ellos como lo hace `ccam group leave`: cada elemento compartido se convierte, dentro de la carpeta, en una copia del que tiene el grupo, y los servidores MCP del grupo pasan a su `.claude.json`. Después se anula su registro: `✓ main unregistered (folder ... left in place; it left its groups with a copy of what they share)`. Las copias de seguridad de su `.claude.json` que creó ccam pasan a `<folder>/.ccam-backup/mcp-<time>`; si no se pueden mover, se quedan en `~/.local/state/ccam/mcp/<name>/backups` y el mensaje lo indica. Tu `~/.claude` no va a la papelera.
- Dos cuentas no pueden tener la misma carpeta: si `config.toml` nombra dos veces la misma carpeta, no se puede cargar.
- `ccam add` rechaza un nombre cuya carpeta ya existe en `profiles/` y te remite a `ccam import`. En macOS también se detiene si en el Llavero quedan, de una versión anterior de ccam, un inicio de sesión o sesiones iniciadas en servidores MCP para la ruta de la carpeta nueva, e indica el comando `security delete-generic-password` que los borra. Si `config.toml` no se puede guardar, la carpeta nueva se vuelve a eliminar.
- `ccam import` rechaza una carpeta que ya está registrada, una ruta que no es una carpeta y un nombre que ya está en uso. ccam también avisa si la carpeta es una copia de `~/.claude` (con el mismo inicio de sesión), aunque `~/.claude` no esté registrada.
- `ccam logout` pregunta antes si la cuenta está en ejecución; `ccam login` no lo comprueba.
- Si el reenvío no llega a Claude Code, por ejemplo porque el inicio de sesión ya terminó, ccam imprime `ccam: could not pass the sign-in to Claude Code:` con el motivo. Un error HTTP suele significar que el código venció; vuelve a empezar el inicio de sesión.

## Páginas relacionadas

- [Configuración inicial](/docs/quick-start)
- [Cambiar de cuenta](/features/launch)
- [Atajos](/features/shortcuts)
- [Compartir entre cuentas](/features/share)
- [Cuentas con clave de API](/features/api)
