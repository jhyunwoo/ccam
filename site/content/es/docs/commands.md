---
title: "Referencia de comandos"
metaTitle: "Referencia de comandos de ccam"
description: "Todos los comandos y opciones de ccam, desde ccam add y ccam <name> hasta ccam usage, ccam next y ccam doctor."
updated: 2026-12-30
order: 5
translation: machine
sourceHash: "ca733840b25d"
---

Pon `--dry-run` delante de un comando para ver lo que haría sin hacerlo, por ejemplo `ccam --dry-run work`. Funciona al iniciar Claude Code (`ccam <name>`, `ccam run`, `ccam next`, `ccam agent`, `ccam attach`, `ccam ccusage`) y con `group`, `migrate`, `folder`, `shortcut`, `pick`, `config`, `update`, `uninstall` y `doctor --fix`. Los comandos que solo leen, como `list`, `usage`, `share` y `ext`, lo aceptan, aunque de todos modos no cambian nada. Los demás lo rechazan en lugar de ejecutarse, `group rename` incluido.

<!-- commands -->

## Agregar y quitar cuentas

- `ccam add` abre el asistente: nombre, inicio de sesión, grupos y atajo.
- `ccam add work --group default --group team` agrega `work` sin el asistente y la pone en los dos grupos.
- `ccam add side --shortcut ccside` crea además el comando `ccside`, que inicia `side`.
- `ccam add ci --no-login` crea `ci` sin iniciar sesión; inicia sesión más tarde con `ccam login ci`.
- `ccam add gw --api --base-url https://llm.example.com --auth bearer --key-from env:GW_KEY` agrega una cuenta que usa una clave de API en lugar de un inicio de sesión de Claude. ccam lee la clave en cada inicio y nunca la guarda ([Cuentas con clave de API](/features/api)).
- `ccam add ci --token-from env:CLAUDE_TOKEN_CI` agrega una cuenta que inicia sesión con un token de `claude setup-token`, que se lee en cada inicio de la misma forma ([Cuentas con setup-token](/features/api#setup-token-accounts)).
- `ccam login --expired` inicia sesión, una tras otra, en todas las cuentas cuyo inicio de sesión ya no funciona, incluidos los que borró Claude Code.
- `ccam logout side` cierra la sesión de `side`, y pregunta antes si con ella se van a perder también inicios de sesión de servidores MCP.
- `ccam rename work job` cambia el nombre de `work` a `job`. En macOS, la carpeta conserva su nombre, porque el Llavero guarda el inicio de sesión bajo la ruta de la carpeta.
- `ccam remove side` pregunta antes. Si es una cuenta gestionada (una cuya carpeta creó ccam, a diferencia de una registrada con `ccam import`), cierra su sesión, salvo que otra cuenta tenga el mismo inicio de sesión, y mueve su carpeta a `~/.local/share/ccam/trash`. Al quitar una cuenta importada, ccam la saca de sus grupos y deja en su carpeta una copia de cada elemento compartido.
- `ccam import ~/.claude-old --name old` registra como `old` una carpeta que ya tienes, sin moverla; ccam nunca mueve ni copia un inicio de sesión.

`ccam import` sin carpeta busca `~/.claude` y `~/.claude-*` y pregunta por cada una; si una carpeta falla, aparece como `Skipped <path>: <reason>` y las demás se registran. Si el nombre de una carpeta ya está ocupado, impórtala por separado con `ccam import <folder> --name <name>`.

`ccam rename`, `ccam remove` y los comandos `ccam group` se niegan a cambiar una cuenta mientras Claude Code se está ejecutando con ella, sin importar cómo se haya iniciado (incluidas las sesiones en segundo plano). Cierra antes la sesión. También se niegan mientras haya un cambio de grupo sin terminar: ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.

`ccam list --json` imprime todas las cuentas con su número, su atajo, su correo y su carpeta. Su arreglo `groups` enumera los grupos de la cuenta, y su objeto `share` indica para cada elemento (`mcp`, `settings`, `memory`, `extensions`, `history`) el grupo del que viene, o `local`.

## Iniciar Claude Code

`ccam <name|number> [arguments]` inicia Claude Code con esa cuenta. ccam no lee los argumentos que van después del nombre: se los pasa a `claude` en el mismo orden, y la entrada estándar, el código de salida y las señales se comportan exactamente igual que con el propio `claude`. Un `--` después del nombre es opcional.

`ccam` con argumentos pero sin nombre de cuenta, como `ccam -p "summarise"`, usa la cuenta asignada a la carpeta actual o, si no hay ninguna, la cuenta predeterminada:

- `ccam folder work ~/code/company` hace que `work` sea la cuenta de `~/code/company` y de todas las carpetas que contiene.
- `ccam folder` lista esas carpetas y la cuenta que se usa en la actual.
- `ccam folder --remove ~/code/company` quita la entrada de esa carpeta.
- `ccam use work` convierte `work` en la cuenta predeterminada.

`--fallback` antes del nombre de la cuenta, como en `ccam --fallback work -p "fix the tests"`, es para las ejecuciones con `-p`/`--print`. Cuando la cuenta llega a su límite de uso, ccam vuelve a ejecutar el mismo comando con la cuenta que tiene más margen entre las que tienen la sesión iniciada, y solo imprime la salida de la ejecución que terminó. Consulta [Cuentas por carpeta](/features/folder) y [Volver a ejecutar al llegar al límite](/features/next#run-again-at-the-limit).

`--no-auto-switch` antes del nombre de la cuenta, como en `ccam --no-auto-switch work`, mantiene esa sesión en su cuenta al llegar a un límite de uso, mientras `auto_switch = true` mueve las demás. Consulta [Mantener una sesión en su cuenta](/features/auto-switch#keep-one-session-on-its-account).

Un atajo como `ccwork` inicia su cuenta de la misma forma: `ccwork --resume` hace lo mismo que `ccam work --resume`. Consulta [Atajos](/docs/commands#shortcuts), más abajo.

## Atajos

- `ccam shortcut work ccwork` crea el atajo `ccwork` para `work`, o le cambia el nombre al que ya tiene.
- `ccam shortcut work` lo muestra.
- `ccam shortcut work --remove` lo elimina.

Un atajo es un comando, con el nombre que tú elijas, que inicia Claude Code con una cuenta. Igual que `ccam work`, le pasa a Claude Code todos los argumentos sin cambios, así que `ccwork --resume` y `ccwork -p "hi"` funcionan como esperas. Es un enlace a ccam en `~/.local/bin`.

Los atajos son opcionales. El asistente de `ccam add` pregunta si quieres crear uno, `ccam add <name> --shortcut <command>` lo crea sin preguntar, y `ccam list` muestra el atajo de cada cuenta, o `-` si no tiene.

Los nombres usan los caracteres a-z, 0-9, `.`, `-` y `_`. Un nombre no puede ser un comando de ccam, el atajo de otra cuenta ni el nombre de otro programa de tu `PATH`, ni tampoco un archivo de `~/.local/bin` que no haya creado ccam, como una copia o un enlace tuyo de ccam. Si en `config.toml` editas a mano un atajo que incumple estas reglas, que se llama `claude` o `ccam` o que está asignado a dos cuentas, `config.toml` no se carga y el error nombra la cuenta.

`ccam rename` conserva el nombre del atajo, y `ccam remove` elimina el atajo junto con la cuenta. `ccam shims install` vuelve a crear los enlaces de todas las cuentas, por ejemplo después de mover ccam; si un archivo bloquea un atajo, los demás se crean igualmente.

## Uso y cambio de cuenta

- `ccam usage` (o `ccam u`) muestra el uso de 5 horas y semanal de todas las cuentas. `--watch` lo vuelve a dibujar cada 60 segundos, `--json` lo imprime para scripts y `--source claude` deja que lo consulte Claude Code, así que ccam no envía ningún token. `--usable-first` pone primero las cuentas con margen.
- `ccam usage import` toma el uso que midió otra computadora ([Uso desde otra computadora](/features/usage#usage-from-another-computer)).
- `ccam tokens` cuenta los tokens que envió y recibió cada cuenta y cada prompt en las últimas 24 horas, y cuánto cuestan a precios de la API ([`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens)).
- `ccam next --continue` continúa la última conversación de esta carpeta con la siguiente cuenta; con `--brief`, como una conversación nueva a partir de un resumen de la anterior.
- `ccam next --auto` inicia la cuenta con más margen. `--max-usage 80` da preferencia a las cuentas por debajo del 80 %, y `--wait` espera a un restablecimiento si ninguna cuenta tiene margen.
- `ccam next -c --auto --dsp` hace las dos cosas e inicia Claude Code con `--dangerously-skip-permissions`.
- `ccam pick` imprime para un script la cuenta con más margen, y `ccam "$(ccam pick)" -p "…"` inicia un worker con ella.
- `ccam agent "…"` ejecuta una tarea con otra cuenta, como un subagente, y `ccam agent --resume <id> "…"` le encarga a ese agente una tarea de seguimiento.
- `ccam agents` lista las sesiones en segundo plano de todas las cuentas, y `ccam attach 49ec0028` abre una, por su ID o su nombre, con la cuenta que la inició.
- `ccam ccusage claude daily` informa con ccusage de los tokens y los costes de Claude Code en todas las cuentas, y `ccam ccusage -a work blocks --active` muestra el bloque de 5 horas actual de una cuenta.

**Asientos de Team y Enterprise.** La selección automática de cuenta (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, la tecla `n` del panel y, si lo activas, [`auto_switch`](/features/auto-switch)) también cambia entre asientos de una misma organización de Claude Team o Enterprise, lo que puede infringir los términos de Anthropic. Lee las [preguntas frecuentes](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) y consúltalo con tu organización y con Anthropic antes de confiar en ella.

- `next --auto`, `--fallback`, `ccam pick` y `ccam agent` eligen de la misma forma ([Cómo elige ccam una cuenta](/docs/account-selection)): primero las cuentas por debajo de `auto_max_usage` (`config.toml`; valor predeterminado: 100), según `auto_strategy` (`headroom`, `expiring`, `expiring-weekly` o `balance`; la pestaña Settings del panel lo define) y teniendo en cuenta la ventana semanal de `--model`. Nunca eligen una cuenta al 100 % (una ventana que Claude Code informó como llena cuenta como 100 % hasta su restablecimiento) ni un inicio de sesión con clave de API, y no salen de la organización de la cuenta de la que parten (`--cross-org` o `cross_org = true` para buscar más allá). Con `use_priority = true`, van primero las cuentas con el número de `priority` más bajo que todavía tienen margen ([Prioridad](/docs/account-selection#priority)).
- `--wait` lleva su valor después de `=` (`--wait=2h`); si lo escribes con un espacio, se rechaza con una sugerencia. Cuando no pueden elegir ninguna cuenta, salen con el código 75 o, con `--wait`, esperan a que se restablezca la primera.
- `ccam next --continue` lleva una conversación a otra cuenta aunque las dos no compartan el historial: en ese caso, Claude Code la copia en la cuenta nueva. Con `--brief`, la cuenta nueva empieza, en cambio, una conversación nueva a partir de un resumen de la anterior que ccam escribe sin usar ningún modelo ([`--brief`](/features/next#brief)).
- A diferencia de `ccam <name>`, `ccam next` lee sus propias opciones, así que las de Claude Code van después de `--`; sin él, ccam se detiene con `unknown flag`.
- `ccam agent` ejecuta una tarea con `claude -p` en esta carpeta. Lo hace con una cuenta distinta de la que usa la sesión que lo invoca, pero con el modo de permisos y el nivel de esfuerzo de esa sesión, y después imprime la última respuesta de Claude. Si esa cuenta llega a su límite, la conversación continúa con otra ([Subagentes en otras cuentas](/features/agent)). Dentro de herdr o la app de Herdr, `--pane` ejecuta en cambio la tarea como un Claude Code interactivo en un panel o una terminal nuevos, y puede usar también la cuenta que lo llama ([En herdr](/features/agent#in-herdr)).
- Dentro de Claude Code, `/ccam:switch [account]`, del plugin, pasa una conversación a otra cuenta, y `ccam hook` es lo que ejecutan sus hooks.
- Con `auto_switch = true` en `config.toml` (Linux y macOS; desactivado de forma predeterminada), el hook de límite también termina una sesión interactiva que inició ccam y la continúa en otra cuenta con margen, pero solo si es del mismo tipo: otro asiento de la misma organización u otro plan personal ([`auto_switch`](/features/auto-switch)).

Consulta [Continuar al llegar al límite](/features/next), [Elegir una cuenta para scripts](/features/pick), [Subagentes en otras cuentas](/features/agent) y [Sesiones en segundo plano de todas las cuentas](/features/agents).

## Ajustes

- `ccam config` lista todos los ajustes con su valor, y `ccam config --help` explica cada uno.
- `ccam config set auto_max_usage 80` cambia un ajuste, tras comprobar el valor.
- `ccam config set work.auto false` deja a `work` fuera de las elecciones automáticas; `ccam work` la sigue iniciando.
- `ccam config set work.slot 1` cambia el número de `work`. Si el número ya está en uso, se intercambian.
- `ccam config unset auto_max_usage` devuelve un ajuste a su valor predeterminado.

Los ajustes de una cuenta se escriben `<account>.<setting>`: `auto`, `max_usage`, `priority` y `slot`. `ccam config get <setting>` imprime un valor para un script, y `ccam config path` imprime dónde está `config.toml`. Lo que hacen los ajustes de las elecciones automáticas está en [Cómo elige ccam una cuenta](/docs/account-selection#settings).

## Barra de menús y Claude Desktop

- `ccam menubar install` pone el uso de todas las cuentas en la barra de menús de macOS, a través de [SwiftBar](https://github.com/swiftbar/SwiftBar) (`brew install swiftbar`). El menú también abre Claude Code con una cuenta, define la cuenta predeterminada y activa o desactiva las elecciones automáticas de una cuenta. `ccam menubar uninstall` lo quita.
- `ccam desktop work` abre una ventana de Claude Desktop para `work`, junto a la normal y a las de tus otras cuentas. `ccam desktop` lista las ventanas, y `ccam desktop work --delete` borra la carpeta de una.

`ccam desktop` es experimental y funciona en macOS y Windows. Cada ventana es la app instalada, iniciada con una carpeta de datos propia mediante `--user-data-dir`. Anthropic no documenta esa opción para Claude Desktop, así que una versión posterior podría dejar de aceptarla. Inicia sesión una vez en cada ventana: ccam no copia ningún inicio de sesión ni comprueba en qué cuenta lo haces. Tu Claude Desktop normal y sus datos no se leen ni se modifican. En Windows la app debe estar instalada para un solo usuario, y una ventana cerrada sigue ejecutándose hasta que eliges **File** y luego **Exit**.

## Compartir

- `ccam group` lista los grupos, lo que comparte cada uno y sus cuentas.
- `ccam group add team --items history --members work,side` crea el grupo `team`, que comparte el historial de conversaciones entre `work` y `side`.
- `ccam group set default --add history` hace que todas las cuentas de `default` empiecen a compartir el historial.
- `ccam group join team personal` agrega `personal` a `team`.
- `ccam group leave team side --fresh` saca `side` de `team`; con `--fresh`, la cuenta empieza sin los elementos del grupo en lugar de con una copia.
- `ccam share work` muestra qué comparte `work` y a través de qué grupo.

Un grupo comparte elementos entre sus cuentas; una cuenta puede estar en varios grupos, pero cada elemento viene de un solo grupo. Consulta [Compartir entre cuentas](/features/share).

## Copiar una configuración existente

- `ccam migrate` copia `~/.claude` al grupo `default`.
- `ccam --dry-run migrate` muestra el plan y no copia nada.
- `ccam migrate ~/.claude-work --group work --settings --mcp` copia al grupo `work` solo el `settings.json` y los servidores MCP de `~/.claude-work`.
- `ccam migrate --history --yes` copia solo el historial de conversaciones, sin preguntar.

`ccam migrate` copia `settings.json`, `CLAUDE.md`, las extensiones y los servidores MCP de usuario de una carpeta de Claude Code a un grupo, para que los reciban todas las cuentas que comparten esos elementos. La carpeta de origen solo se lee.

- `--settings`, `--memory`, `--extensions`, `--mcp` y `--history` copian solo los elementos que indiques. Sin ellas, en una terminal eliges en una lista de casillas, con todo marcado salvo el historial de conversaciones; fuera de una terminal, se copia todo salvo el historial de conversaciones.
- `--mcp` también funciona si `~/.claude` está vacío o no existe, pero `~/.claude.json` tiene servidores.
- `-g` o `--group` elige el grupo.
- `-y` o `--yes` copia sin preguntar y, si un archivo es distinto, conserva la copia del grupo.

Los inicios de sesión de servidores MCP no se copian, porque un inicio de sesión copiado cierra la sesión de los demás que lo tienen; el plan nombra las cuentas que deben iniciar sesión con `/mcp`. Consulta [Copiar una configuración existente](/features/migrate).

## Servidores MCP

- `ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code` agrega, para todas las cuentas del grupo, un servidor que ejecuta un comando.
- `ccam mcp add docs --url https://mcp.example.com/mcp --header "Authorization: Bearer $TOKEN"` agrega un servidor remoto, con un encabezado que se envía en cada solicitud.
- `ccam mcp add-json db '{"type":"stdio","command":"db-mcp"}'` agrega un servidor a partir del JSON que admite `claude mcp add-json`.
- `ccam mcp list` lista los servidores de todos los grupos y los que solo tiene una cuenta.
- `ccam mcp import work gh` mueve a su grupo el servidor `gh`, que solo tiene `work`.
- `ccam mcp remove fs` quita un servidor del grupo.

`ccam mcp import <account>` mueve a su grupo los servidores que solo tiene esa cuenta, incluidos los que tiene para una sola carpeta (los de `claude mcp add` a secas), que a partir de entonces se cargan en todas las carpetas. Si el grupo ya usa el nombre de un servidor para una definición distinta, ese servidor se omite; agrega `--force` para reemplazar la copia del grupo, de la que ccam guarda antes una copia de seguridad.

## Mantenimiento

- `ccam doctor` revisa la configuración de ccam sin cambiar nada; `ccam doctor --fix` repara lo que es seguro reparar, con copias de seguridad ([Comprobar y reparar](/features/doctor)).
- `ccam statusline install` pone el nombre de la cuenta y su uso en la línea de estado de Claude Code.
- `ccam ext` muestra los skills, comandos, servidores MCP y hooks de cada cuenta, y los problemas que impiden cargarlos.
- `ccam shims install` vuelve a crear los enlaces de los atajos.
- `ccam update` instala la versión más reciente de ccam, y `ccam update --check` solo te dice si hay una más nueva.
- `ccam uninstall` quita todas las cuentas, las carpetas de ccam y el propio ccam.
- `ccam version`, `ccam -v` y `ccam --version` imprimen la versión.
- `ccam completion bash` imprime un script de autocompletado para bash; `zsh`, `fish` y `powershell` funcionan igual.

`ccam update` comprueba la suma de verificación SHA-256 de la versión antes de reemplazar ccam, y `--version v0.2.0` instala una versión concreta. Si instalaste ccam con el paquete `.deb`, actualízalo con apt. Consulta [Actualizar](/docs/install#update).

`ccam uninstall` lista lo que va a quitar y pregunta antes: todas las cuentas (igual que `ccam remove`), los comandos de atajo, las carpetas de ccam y el comando `ccam`. Una carpeta importada se queda donde está. Consulta [Desinstalar](/docs/install#uninstall).

## Archivos

| Ruta | Contenido |
| --- | --- |
| `~/.config/ccam/config.toml` | Cuentas, grupos y ajustes (`theme`, `usage_source`, `relay`, `auto_switch`, `cross_org` …). Los ajustes van al principio, antes del primer `[[group]]`, `[[profile]]` o `[[folder]]`: uno que esté debajo de una tabla forma parte de esa tabla, así que ccam avisa de ello en cada inicio y en `ccam doctor`, y los comandos que guardan la configuración se niegan a hacerlo hasta que lo muevas. Cuando ccam guarda el archivo, conserva los comentarios que van antes y después de los ajustes, las tablas y las cuentas; también los de una cuenta o un grupo que renombras; los de una cuenta que quitas se descartan, y también los comentarios dentro de un valor que ocupa varias líneas |
| `~/.local/share/ccam/profiles/<name>/` | El `CLAUDE_CONFIG_DIR` de cada cuenta |
| `~/.local/share/ccam/desktop/<name>/` | La carpeta de datos de la ventana de Claude Desktop de cada cuenta |
| `~/.local/share/ccam/groups/<group>/` | Configuración, servidores MCP, extensiones e historial compartidos |
| `~/.local/state/ccam/` | Caché de uso, registros de límite, bloqueos, notas y otros datos de estado (consulta la lista que sigue a la tabla) |
| `~/.local/bin/<shortcut>` | Comandos de atajo como `ccwork`, que son enlaces a ccam |

La carpeta de estado contiene:

- la caché de uso y los registros de límite (`usage/<name>.json`, `usage/<name>.limit.json`);
- la hora del último uso de cada cuenta;
- los marcadores de sesión y los bloqueos (`locks/`);
- los atajos que creó ccam (`shortcuts.json`);
- un cambio de grupo que no ha terminado (`group-change.json`);
- lo que contenían `~/.claude` y `~/.claude.json` la última vez que ccam los miró, para que el panel ofrezca solo lo que cambió desde entonces (`claude-home.json`);
- las notas que dejan `/ccam:switch` y el hook de límite (`handoff/<account>/<session>.json`);
- cuándo `ccam pick`, `ccam agent` o `auto_switch` eligieron cada cuenta por última vez (`picks/<name>`; una elección cuenta durante 2 minutos);
- cuándo una conversación pasó a otra cuenta y a cuál, que se guarda 180 días (`moves/<session id>`);
- los tokens de cada hora que muestra la [pestaña Tokens](/features/dashboard#the-tokens-tab) del panel (`token-hours.json`);
- los resúmenes de `--brief`, que se guardan 7 días (`brief/<session>.md`);
- las conversaciones que ejecutó `ccam agent`, que se guardan 30 días (`agent/<session id>.json`).

Si defines `XDG_CONFIG_HOME`, `XDG_DATA_HOME` o `XDG_STATE_HOME`, estas carpetas cambian de sitio. En Windows, `~` es `%USERPROFILE%` y los atajos son `<shortcut>.exe`.
