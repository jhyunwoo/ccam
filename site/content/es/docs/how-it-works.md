---
title: "Cómo funciona ccam"
description: "Cómo guarda ccam cada cuenta de Claude Code en su propia carpeta, inicia Claude Code en unos 4 ms, comparte archivos con enlaces y conoce el uso de cada una."
updated: 2026-12-22
order: 3
translation: machine
sourceHash: "d1b119bdb5a0"
---

ccam es un lanzador. Le da a cada cuenta su propia carpeta de configuración de Claude Code, inicia Claude Code con esa carpeta y después se aparta: Claude Code hace todo lo demás como siempre. Conocer las pocas piezas que intervienen te ayuda a prever lo que hará ccam: qué cuenta usa un comando, qué comparten las cuentas, de dónde salen las cifras de uso y cuándo sigue ccam en ejecución.

## Una cuenta es una carpeta

Claude Code guarda el inicio de sesión, la configuración y el historial de conversaciones en una carpeta, que de forma predeterminada es `~/.claude`, y usa otra si `CLAUDE_CONFIG_DIR` la indica. Una cuenta de ccam es una de esas carpetas: `~/.local/share/ccam/profiles/<name>/` si la creó ccam, o una carpeta que registraste en su sitio con `ccam import`, como `~/.claude`. En [Cómo funciona CLAUDE_CONFIG_DIR](/guides/claude-config-dir) tienes la lista de lo que contiene la carpeta.

El inicio de sesión se queda donde lo puso Claude Code: en el archivo `.credentials.json` de la carpeta o, en macOS, en el Llavero, en una entrada asociada a la ruta de la carpeta. ccam nunca copia ni mueve un inicio de sesión. `~/.config/ccam/config.toml` enumera las cuentas, los grupos y las reglas de carpeta, y es el único archivo de configuración que lee un inicio.

## Iniciar Claude Code

Un inicio sigue siempre los mismos pasos, desde la línea de comandos hasta Claude Code:

<!-- motion:launch -->

1. ccam lee `config.toml` y busca la cuenta por nombre o por número. Sin nombre, toma la cuenta de la carpeta o la predeterminada ([Cómo elige ccam una cuenta](/docs/account-selection#starting-without-an-account-name)).
2. Busca el ejecutable `claude`. La ruta se guarda en caché en `~/.local/state/ccam/claude-path`, junto con la fecha de modificación del archivo y un hash de `PATH`, así que ccam solo vuelve a buscar en `PATH` cuando cambia alguno de los dos. Con `claude_bin` en `config.toml` puedes indicar una ruta propia (`~/` se expande); si no es un archivo ejecutable, el inicio se detiene con `claude_bin X is not an executable file. Check claude_bin in config.toml` antes de escribir nada. Un `claude` que resulta ser el propio ccam se rechaza, porque entraría en un bucle.
3. Comprueba los enlaces entre la carpeta de la cuenta y sus grupos, con una o dos llamadas al sistema por elemento. Si falta un enlace, lo crea en el momento. Cualquier cosa que pudiera hacer perder datos detiene el inicio y remite a `ccam doctor --fix`.
4. Agrega los servidores MCP del grupo como un único argumento `--mcp-config=<path>`, antes de los tuyos ([Servidores MCP compartidos](/features/mcp)).
5. Registra la sesión en `~/.local/state/ccam/locks/profile-<name>/`, para que los demás comandos de ccam sepan que la cuenta está en ejecución, y avisa si en la misma carpeta se está ejecutando otra sesión que comparte el historial de conversaciones de esta cuenta. Si no puede escribir ese registro, el inicio sigue adelante: `ccam: could not mark the session as running (…); starting Claude Code anyway`. Para saber si una cuenta está en ejecución, ccam también lee los registros propios de Claude Code en la carpeta de la cuenta, de modo que también detecta un Claude Code iniciado sin ccam: `claude` a secas, un IDE o las sesiones en segundo plano.
6. Pone `claude · <name>` como título de la terminal, escribe la hora del inicio en `~/.local/state/ccam/last-used/<name>` y se reemplaza a sí mismo por `claude` mediante `exec`.

Claude Code arranca con `CLAUDE_CONFIG_DIR` apuntando a la carpeta de la cuenta y con `CCAM_PROFILE` igual al nombre de la cuenta. ccam descarta cualquier valor heredado de estas variables, y también un `CCAM_RELAY` heredado. En un `~/.claude` registrado con `ccam import`, en macOS y Windows además deja vacía `CLAUDE_SECURESTORAGE_CONFIG_DIR`, para que la cuenta y `claude` a secas usen el mismo inicio de sesión guardado (en el Llavero o en el Administrador de credenciales).

Al reemplazarse por `claude`, ccam no se queda en memoria: las teclas que pulsas, las señales y el código de salida son los de Claude Code, y los argumentos le llegan tal como los escribiste, nunca dentro de una cadena de shell. Como Windows no tiene `exec`, allí ccam inicia `claude.exe` como proceso hijo con el mismo entorno, los mismos argumentos y la misma consola, lo espera y sale con su código de salida. Ctrl+C le llega a Claude Code directamente desde la consola, así que ccam lo ignora mientras espera.

Lo que haya que hacer después de una sesión, como detectar un servidor MCP que agregaste con `claude mcp add`, se hace en el siguiente inicio.

Un atajo como `ccwork` sigue el mismo camino. ccam lo reconoce por el nombre con el que se inició, y `ccam <name>`, por su primer argumento; solo un comando de ccam como `ccam usage` pasa por el analizador completo de comandos de ccam:

<!-- motion:launch-route -->

ccam agrega unos 4 ms antes de que arranque Claude Code, dentro de un presupuesto de 10 ms que vigila `scripts/perf-check.sh`. Para ver cuánto tarda cada paso, define `CCAM_TRACE=1`:

```console
$ CCAM_TRACE=1 ccam --dry-run work >/dev/null
ccam trace: start                 2.830ms (total 2.830ms)
ccam trace: load config           0.397ms (total 3.227ms)
ccam trace: prepare               0.112ms (total 3.339ms)
ccam trace: check links           0.238ms (total 3.578ms)
ccam trace: prelaunch             0.083ms (total 3.661ms)
```

## Compartir mediante grupos

Un grupo comparte los elementos que elijas entre sus cuentas mediante una sola carpeta, `~/.local/share/ccam/groups/<group>/`. En cada cuenta, un elemento compartido es un enlace a la copia del grupo, así que un cambio hecho en una cuenta aparece en todas. Los elementos son los servidores MCP, `settings.json`, el `CLAUDE.md` global, las extensiones (agentes, comandos, skills, plugins, estilos de salida y reglas) y el historial de conversaciones. Tu primera cuenta crea el grupo `default`, que lo comparte todo excepto el historial de conversaciones.

Los archivos de inicio de sesión, `.credentials.json` y `.claude.json`, nunca se comparten: ccam solo enlaza rutas de una lista fija, y estos dos no están en ella. Antes de mover nada, ccam muestra un plan y guarda una copia de seguridad de lo que reemplaza. En [Compartir entre cuentas](/features/share) se explican los grupos a fondo.

## De dónde salen las cifras de uso

`ccam usage` consulta a la vez el endpoint de uso de Anthropic para todas las cuentas, cada una con su propio inicio de sesión, y espera como máximo 3 segundos por cuenta. Las cifras de hace menos de 60 segundos se reutilizan. Si una cuenta no responde, ccam muestra las últimas cifras que guardó, incluidas las que guardó la línea de estado mientras trabajabas. Con `usage_source = "claude"`, es Claude Code quien consulta las cifras, y ccam no envía ningún token.

Cuando Claude Code detiene una sesión por un límite de uso, el plugin de ccam registra qué ventana estaba llena y cuándo se restablece. Hasta entonces, esa ventana cuenta como 100 %, digan lo que digan las demás cifras, salvo que una consulta de uso hecha 5 minutos o más después del límite vuelva a mostrar margen en ella. Así, ccam no vuelve a elegir la cuenta antes de tiempo. En [Uso de todas las cuentas](/features/usage) se explican las fuentes, la caché y el registro de límite.

## El plugin de Claude Code

El [plugin de ccam](/docs/install#claude-code-plugin) conecta Claude Code con ccam:

- Un hook se ejecuta cuando un turno se detiene por un límite de uso. Muestra una notificación, registra el límite y anota la conversación, para que `ccam next --continue` continúe justo esa conversación. Con [`auto_switch`](/features/auto-switch) activado, también pone en marcha el paso a otra cuenta.
- `/ccam:switch` anota la conversación y termina el turno, para continuarla con otra cuenta ([Continuar al llegar al límite](/features/next#inside-claude-code)).
- `/ccam:usage` y `/ccam:ext` muestran, dentro de Claude Code, el uso y las extensiones de todas las cuentas.
- Un skill le explica a Claude cómo usar ccam: qué cuenta tiene margen, cómo ejecutar trabajo con otra cuenta mediante [`ccam agent`](/features/agent) y cuándo no debe cambiar la configuración de ccam.

Sin el plugin, todo lo demás funciona, pero en una sesión interactiva ccam solo se entera de un límite por las cifras de uso; `--fallback` y `ccam agent` siguen leyendo el límite en la propia salida de Claude Code.

## Cuándo sigue ccam en ejecución

De forma predeterminada, no queda nada de ccam en ejecución mientras trabajas: se reemplaza por Claude Code. Solo sigue ejecutándose en estos casos:

- con `relay = true` o `auto_switch = true` (Linux y macOS), junto a cada sesión interactiva, para poder continuar la conversación con otra cuenta después de `/ccam:switch` o al llegar a un límite ([Relevo](/features/next#relay));
- con `--fallback`, que ejecuta `claude -p` como proceso hijo para poder repetir el comando con otra cuenta ([Volver a ejecutar al llegar al límite](/features/next#run-again-at-the-limit));
- con `ccam agent`, que ejecuta `claude -p` con otra cuenta e imprime la respuesta de Claude;
- en Windows, que no tiene `exec`, mientras espera a que Claude Code termine.

## Lo que ccam nunca hace

- Nunca se ejecuta en segundo plano ni vigila tu uso. `auto_switch` solo actúa después de que Claude Code haya detenido una sesión porque la cuenta llegó a su límite.
- Nunca copia, comparte ni transmite un inicio de sesión, y nunca copia los inicios de sesión de los servidores MCP. Solo renueva un token de acceso vencido en el panel y con `ccam usage --refresh`, y aun así solo en las cuentas que no están en ejecución. Un inicio de sesión del Llavero de macOS lo renueva Claude Code, que ccam inicia un momento.
- No mueve los archivos de una cuenta mientras Claude Code se ejecuta con ella: los cambios de grupo, los cambios de nombre y las eliminaciones se rechazan hasta que salgas de la sesión.
- No tiene telemetría. Las únicas solicitudes que hace por iniciativa propia son las consultas de uso, cada una con el inicio de sesión de su cuenta, y la comprobación que hace el panel en GitHub para ver si hay una versión más reciente de ccam.

## Archivos que guarda ccam

- `~/.config/ccam/config.toml`: las cuentas, los grupos, las reglas de carpeta y los ajustes.
- `~/.local/share/ccam/profiles/<name>/`: la carpeta de Claude Code de cada cuenta.
- `~/.local/share/ccam/groups/<group>/`: lo que comparte cada grupo.
- `~/.local/state/ccam/`: las cachés de uso y los registros de límite, las horas de inicio, los marcadores de sesión, las notas para `ccam next --continue` y otros datos de estado.
- `~/.local/state/ccam/claude-home.json`: lo último que ccam vio de `~/.claude` y `~/.claude.json`, para que el panel ofrezca solo lo que cambió desde entonces.
- `~/.local/bin/<shortcut>`: los comandos de atajo, que son enlaces a ccam.

`XDG_CONFIG_HOME`, `XDG_DATA_HOME` y `XDG_STATE_HOME` cambian la ubicación de estas carpetas. La [referencia de comandos](/docs/commands#files) enumera todos los archivos.

## Páginas relacionadas

- [Cómo elige ccam una cuenta](/docs/account-selection)
- [Cambiar de cuenta](/features/launch)
- [Compartir entre cuentas](/features/share)
- [Cómo funciona CLAUDE_CONFIG_DIR](/guides/claude-config-dir)
