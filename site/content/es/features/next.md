---
title: "Continuar al llegar al límite"
description: "Si una cuenta llega a su límite de uso, ccam next --continue lleva la conversación a otra cuenta, /ccam:switch la traspasa y --fallback repite los trabajos -p."
updated: 2026-12-15
order: 4
translation: machine
sourceHash: "35e434494015"
---

Cuando un límite de uso detiene Claude Code, puedes esperar al restablecimiento o seguir de inmediato con otra de tus cuentas. ccam te ofrece cuatro formas de seguir:

- `ccam next --continue` abre la última conversación de esta carpeta con otra cuenta, compartan o no el historial las dos ([más abajo](#continue)). `ccam next` a secas abre una sesión nueva con la siguiente cuenta.
- Dentro de Claude Code, el [plugin de ccam](#inside-claude-code) te avisa cuando un límite detiene una sesión, y `/ccam:switch` pasa la conversación a otra cuenta.
- Con el [cambio automático de cuenta](/features/auto-switch) activado (Linux y macOS), ccam mueve por sí solo una sesión interactiva que Claude Code detiene al llegar a su límite.
- En los scripts que ejecutan `claude -p`, `ccam --fallback` vuelve a ejecutar el comando con otra cuenta ([más abajo](#run-again-at-the-limit)).

## Uso

### Cambiar a la siguiente cuenta

```sh
ccam next
```

`ccam next` inicia una sesión nueva de Claude Code con la siguiente cuenta: la primera cuenta con la sesión iniciada que viene después de la última que usaste, por orden de número o, con `use_priority = true`, por orden de [prioridad](/docs/account-selection#priority). ccam imprime el cambio como `→ <from> → <to>` en la salida de error estándar y después inicia Claude Code con la cuenta nueva igual que `ccam <name>`. `<from>` es la última cuenta que usaste o, con `--continue`, la cuenta a la que pertenece la conversación.

**Asientos de Team y Enterprise.** La selección automática de cuenta (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, la tecla `n` del panel y, si lo activas, [`auto_switch`](/features/auto-switch)) también cambia entre asientos de una misma organización de Claude Team o Enterprise, lo que puede infringir los términos de Anthropic. Lee las [preguntas frecuentes](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) y consúltalo con tu organización y con Anthropic antes de confiar en ella.

### Elegir la cuenta con más margen

```sh
ccam next --auto
ccam next --auto --max-usage 80
ccam next --auto --strategy balance
```

`--auto` consulta a la vez el uso de todas las cuentas, igual que `ccam usage`, y elige la cuenta con la sesión iniciada que tiene más margen; las que están al 100 % se omiten ([cómo](/docs/account-selection#choosing-by-usage)). La línea `→` indica entonces el motivo de la elección. Dos opciones cambian el orden en que clasifica las cuentas:

- `--max-usage <1-100>`: las cuentas por debajo de este uso van primero, y las demás solo cuando ninguna está por debajo. Sin la opción, se usa `auto_max_usage` de `config.toml` y, si no está definido, 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom` toma la cuenta con menos uso semanal entre las que están a 3 puntos o menos del uso de 5 horas más bajo; `expiring`, la cuenta cuya ventana de 5 horas se restablece antes; `expiring-weekly`, la cuenta cuya semana se restablece antes, y `balance`, la que tiene más cuota semanal restante por día ([estrategias](/docs/account-selection#choosing-by-usage)). Sin la opción, se usa `auto_strategy` y, si no está definido, `headroom`.

```sh
ccam next --auto --cross-org
ccam next --auto --wait
```

- `--cross-org`: elige también cuentas de otra organización. Sin esta opción, ccam se queda en la organización de la cuenta que dejas, salvo que `cross_org = true` ([organizaciones](/docs/account-selection#staying-in-one-organization)).
- `--wait[=<duration>]`: si ninguna cuenta tiene margen, espera a que se restablezca la primera en lugar de salir con el código 75. ccam espera como máximo 5 horas, o el tiempo que indiques (`--wait=2h`). El valor va después de `=`: `--wait 2h` se rechaza con la sugerencia `--wait takes its value after '=': --wait=2h` ([detalles](/docs/account-selection#when-no-account-has-room)).

Estas cuatro opciones solo funcionan junto con `--auto`.

### Continuar la conversación

```sh
ccam next --continue
ccam next -c --auto
ccam next -c --brief
```

`--continue` (`-c`) abre la última conversación de esta carpeta en la cuenta nueva en lugar de una sesión nueva, compartan o no el historial las dos cuentas. Junto con `--auto`, la conversación va a la cuenta con más margen. En [`--continue`](#continue), más abajo, se explica cómo encuentra ccam la conversación y cómo la traslada.

`--brief` solo funciona con `--continue`. En lugar de reanudar la conversación entera, la cuenta nueva empieza una conversación nueva a partir de un resumen que ccam escribe de la anterior, de modo que no tiene que volver a leer toda la conversación ([`--brief`](#brief)).

### Pasar opciones a Claude Code

```sh
ccam next -c --auto --dsp
ccam next -c --auto -- --model opus
```

`--dsp` inicia Claude Code con `--dangerously-skip-permissions`, como si dieras esa opción después de `--`. A diferencia de `ccam <name>`, que pasa todo lo que va después del nombre, `ccam next` lee sus argumentos por sí mismo. Por eso, las demás opciones propias de Claude Code, como `--model`, van después de `--`, y ccam se las pasa a `claude` sin cambios; con `--continue`, los argumentos de `--resume` van antes que ellas. Sin el `--`, ccam se detiene con `ccam: unknown flag: --model`.

### Vista previa de la elección

```sh
ccam --dry-run next --auto
```

`--dry-run` imprime `→ <from> → <to>` y la línea de comandos que ejecutaría ccam, sin iniciar Claude Code ni registrar un inicio, por lo que la rotación no avanza. Si además usas `--continue`, también indica qué conversación continuaría:

```console
$ ccam --dry-run next --auto --continue
→ personal → work (12% of its 5 hours used, the least)
  continuing "Fix the flaky tests" (about 182k tokens); work does not share personal's history, so Claude Code copies it into work
CLAUDE_CONFIG_DIR=/home/you/.local/share/ccam/profiles/work CCAM_PROFILE=work /usr/local/bin/claude --resume /home/you/.local/share/ccam/profiles/personal/projects/-home-you-code-app/4f1c….jsonl --fork-session
```

## Cómo funciona

Cada inicio con ccam escribe su hora en `~/.local/state/ccam/last-used/<name>`, y `ccam next` lee esos archivos para saber qué cuenta usaste por última vez.

1. ccam reúne las cuentas que tienen un inicio de sesión válido: un inicio de sesión de Claude en `.credentials.json`, o en el Llavero en macOS, que no haya vencido del todo ni lo haya borrado Claude Code. Las cuentas que usan una clave de API no tienen límites de plan y nunca se eligen.
2. Sin `--auto`, ccam va por turnos: empieza después de la última cuenta que usaste y toma la siguiente cuenta con la sesión iniciada por orden de número; con `use_priority = true`, por orden de prioridad y luego por número. Con `--continue`, empieza en la cuenta que tiene la conversación y se queda en su organización, salvo que `cross_org = true`.
3. Con `--auto`, ccam consulta a la vez el uso de todas las cuentas, igual que `ccam usage`, y toma la que tiene más margen; con `use_priority = true`, solo se consideran las cuentas con el número de prioridad más bajo que aún tengan margen. Quedan fuera las cuentas al 100 %, las de otra organización (salvo con `--cross-org`) y las carpetas con la sesión iniciada en la misma cuenta de Claude.
4. Después, ccam inicia la cuenta elegida exactamente como lo haría `ccam <name>`: comprueba los enlaces de la cuenta, aplica el uso compartido de MCP, registra la sesión y se reemplaza a sí mismo por Claude Code ([Cambiar de cuenta](/features/launch)).

[Cómo elige ccam una cuenta](/docs/account-selection) explica las dos reglas paso a paso, con los ajustes que las cambian (`auto_max_usage`, `auto_strategy`, `cross_org`, `use_priority`) y lo que pasa cuando ninguna cuenta tiene margen: ccam sale con el código 75 o, con `--wait`, espera al primer restablecimiento.

### --continue

1. ccam busca la última conversación de esta carpeta en todas las cuentas: entre los archivos `<session>.jsonl` de `projects/<folder>/` (el nombre de la carpeta es la carpeta de trabajo, con los enlaces resueltos y cada carácter que no sea una letra o un dígito convertido en `-`, tal como la nombra Claude Code), elige el que tiene el prompt o la respuesta más reciente. Se omiten las sesiones sin ninguno de los dos, como una sesión que solo ejecutó `/mcp`, `/usage` o `/status`, y los archivos vacíos. Si una sesión dejó una nota (por un límite de uso o por `/ccam:switch`, como se explica más abajo) y ninguna conversación tiene un prompt o una respuesta que llegue más de 2 minutos después de esa nota, se usa exactamente esa sesión; las filas que escribe Claude Code al hacer `/exit` no cuentan.
2. La cuenta a la que pertenece es la cuenta que dejas, y la cuenta nueva se elige como se describe arriba, dentro de la misma organización salvo que `cross_org = true` (o `--cross-org` con `--auto`). Si varias cuentas comparten ese historial, la conversación pertenece a aquella cuyo `.claude.json` indica que fue la última en ejecutarla (`lastSessionId`) y, si no, a la que se usó por última vez.
3. Si la cuenta nueva comparte ese historial (la misma carpeta de grupo), ccam ejecuta `claude --resume <session id>`, que abre justo esa conversación (`--continue` abriría la más reciente de la carpeta, sea cual sea).
4. Si no, ejecuta `claude --resume <the conversation's file> --fork-session`: Claude Code copia la conversación entera, con un ID de sesión nuevo, en el historial de la cuenta nueva, y el original queda como estaba. A partir de ese momento, `--continue` la encuentra en la cuenta nueva.
5. Salvo que indiques `--agent` después de `--`, ccam también pasa el agente con el que se ejecuta la conversación: el ajuste `agent` del `.claude/settings.local.json` o del `.claude/settings.json` de la carpeta, o del `settings.json` de la cuenta y, si no hay ninguno, el agente que nombra la última fila `agent-setting` de la conversación. Claude Code no recupera el agente cuando copia una conversación (paso 4) y seguiría con su agente predeterminado, con todas las herramientas. Si la cuenta nueva no comparte los agentes, los plugins y la configuración de la anterior (las mismas carpetas `agents` y `plugins` y el mismo `settings.json`, a través de un grupo), ccam agrega una línea después de la del cambio: `work does not share personal's agents, plugins and settings, so it may not have agent "reviewer" or may define it differently: the conversation may go on without that agent's tool limits`.

ccam indica el tamaño de la conversación, porque la cuenta nueva la vuelve a leer entera con su primera respuesta. Las cachés de prompts nunca se comparten entre organizaciones, y cada plan personal es una organización propia, así que, si las dos cuentas pertenecen a organizaciones distintas, ccam agrega `prompt caches are not shared between organizations, so the first reply reads it all again`. Si la cuenta anterior tiene la sesión iniciada en servidores MCP en los que la nueva no, ccam los nombra: `work is not signed in to MCP servers that personal is signed in to: linear (sign in with /mcp there; sign-ins are not shared)`. Compartir `history` en un grupo evita la copia, mantiene una sola conversación y también comparte los puntos de control a partir de los cuales `/rewind` restaura el código (`file-history/`).

### --brief

`--continue` reanuda la conversación entera, y la cuenta nueva la vuelve a leer completa con su primera respuesta. `ccam next --continue --brief`, en cambio, empieza una conversación nueva a partir de un resumen de la anterior que ccam escribe sin consultar a ningún modelo:

```console
$ ccam next --auto --continue --brief
→ personal → work (12% of its 5 hours used, the least)
  starting a new conversation with ccam's summary of "Fix the flaky tests" instead of resuming it (about 182k tokens)
  summary (6k characters): /home/you/.local/state/ccam/brief/4f1c….md
```

El resumen contiene, en este orden y solo cuando hay algo que decir:

1. el título de la conversación;
2. la ruta de su transcripción, para que Claude la consulte cuando necesite algún detalle;
3. tu primera solicitud, si hubo más de cuatro;
4. el resumen que escribió Claude Code la última vez que compactó la conversación;
5. tus cuatro últimas solicitudes, con los comandos `!` y los comandos de barra tal como los escribiste;
6. la última respuesta de Claude;
7. la lista de tareas;
8. los 10 últimos archivos que cambió Claude;
9. el `git status --short --branch` de la carpeta, hasta 800 caracteres.

La lista de tareas conserva como máximo 10 elementos: primero se descartan los terminados y después los pasos más lejanos, de modo que se quedan el paso actual y los siguientes. Las partes largas se recortan por el medio, y el resumen completo se mantiene por debajo de los 16 000 caracteres.

ccam lo guarda como `~/.local/state/ccam/brief/<session>.md`, legible solo por ti, y el siguiente `--brief` elimina los resúmenes de más de 7 días. Claude Code arranca con un único prompt y adjunta el archivo que este menciona: `Read @"<the summary>", the summary ccam wrote of my earlier Claude Code conversation, which is not loaded here. Then reply with one or two sentences on where the work stands, and wait for my next message.` Si escribes un prompt después de `--`, ocupa el lugar de la última frase (`Then: <your prompt>`), y tus demás opciones después de `--` van a continuación.

Como Claude Code termina una mención en una `"` y la corta en un `#`, si la ruta del resumen contiene alguno de los dos, ccam lo menciona por su ruta relativa a la carpeta de trabajo; si esa ruta también contiene uno, el prompt nombra el archivo y Claude lo lee con su herramienta Read, que pide permiso antes porque el archivo está fuera de las carpetas de trabajo (en una ejecución `-p` en modo Manual, Claude Code deniega la lectura y Claude sigue sin el resumen).

`ccam --dry-run next --continue --brief` imprime el resumen y no guarda nada. La conversación anterior se queda como estaba, y la nueva solo sabe lo que dice el resumen, así que usa `--brief` cuando te importe más la tarea que cada detalle de cómo llegaste hasta ahí. Sin `--continue`, ccam se detiene con `--brief works with --continue`; si no puede leer la conversación o no encuentra nada que resumir, se detiene e indica que `ccam next --continue` sin `--brief` la reanuda entera. El [relevo](#relay) y [`auto_switch`](#auto-switch) siempre reanudan la conversación completa. La opción `--brief` propia de Claude Code va después de `--`, como sus demás opciones.

## Dentro de Claude Code

El [plugin de ccam](/docs/install#claude-code-plugin) agrega dos hooks (Claude Code 2.1.78 o posterior):

- Cuando un turno se detiene por un límite de uso, anota la conversación y muestra una notificación de escritorio en las terminales que la admiten (iTerm2, WezTerm, Windows Terminal, kitty, Ghostty): ``ccam: work hit its 5-hour limit (resets 3:45pm). `ccam next --continue` continues the conversation on another account.``

  Reconoce todos los mensajes que Claude Code considera un límite de uso: los límites de 5 horas, semanal, genérico y por modelo (`You've hit your session limit`, `You've hit your limit`, `You've reached your …` para la asignación de un modelo), los créditos de uso y los límites de gasto, y una organización que ha detenido la cuenta.

  Si Claude Code ha escrito la solicitud rechazada en la conversación, el hook también registra la ventana llena hasta su restablecimiento ([el registro de límite](/features/usage#the-limit-record)), salvo cuando se trata de una detención impuesta por una organización, que sus administradores pueden levantar en cualquier momento. Una limitación breve del servidor o el límite de solicitudes de una clave de API no son límites de uso, y el hook los ignora, igual que ignora las sesiones desatendidas (ejecuciones `-p` y sesiones en segundo plano). Un subagente o un agente de un flujo de trabajo que se detiene por un límite de uso cuenta como una detención de su sesión, aunque la conversación principal solo esté esperándolo: Claude Code escribe esa solicitud rechazada en el archivo del propio agente, dentro de la carpeta `subagents` de la sesión, y el hook la lee ahí. Si varios agentes se detienen a la vez, la sesión recibe una sola nota y una sola notificación.

  Claude Code 2.1.234 y posteriores también esperan en la sesión y continúan por sí solos tras un restablecimiento de 5 horas; la notificación te da la opción de cambiar de cuenta en su lugar, y con [`auto_switch`](/features/auto-switch) activado (Linux y macOS), ccam cambia por ti cuando otra cuenta tiene margen. Si no hay ninguna otra cuenta que pueda continuar, porque ninguna pertenece a la misma organización de Team o Enterprise o ninguna es otro plan personal (con `cross_org` activado, puede hacerlo cualquier otra cuenta de Claude), la notificación termina en cambio con `You have no other personal plans, so ccam cannot move this conversation.` o `You have no other accounts in Acme, so ccam cannot move this conversation.`
- `/ccam:switch [account]` anota la conversación y termina el turno antes de que se haga ninguna solicitud: escribe `/exit` y después ejecuta `ccam next --continue` para continuarla con la cuenta que nombraste (o con la siguiente). En una sesión que todavía no tiene conversación, avisa de que no hay nada que continuar. Solo se ejecuta cuando lo escribes tú: desde la versión 0.3.2 del plugin, Claude no puede ejecutar `/ccam:switch`, y un trabajo que Claude programa (CronCreate, ScheduleWakeup o `.claude/scheduled_tasks.json`) se lo pasa a Claude como texto normal.

  Si la cuenta que nombras está fuera de la organización de la conversación (un asiento de otra organización de Team o Enterprise, un plan personal en lugar de un asiento o al revés, o una cuenta con clave de API en cualquiera de los dos lados), `ccam next --continue` pregunta antes, diga lo que diga `cross_org`: `ccam: /ccam:switch named home, a personal plan, but this conversation is on work, a Claude Team seat in Acme. Move it to home? [y/N]`. También pregunta antes de pasar a una cuenta que elige por sí mismo cuando no nombras ninguna, si `cross_org = true` le permite tomarla de otra organización: `ccam: the account picked for /ccam:switch is home, a personal plan, …`. Solo `y` o `yes` la mueven; en Linux y macOS, primero se descartan las teclas que se pulsaron antes de la pregunta. Cualquier otra respuesta, o no tener una terminal en la que preguntar, deja la conversación y la nota donde están: ``the conversation stays on work, a Claude Team seat in Acme: it moves to home, a personal plan, only when you answer yes on a terminal. `ccam next --continue` asks again, and `ccam work --resume <session id>` continues it as work`` (si la cuenta la eligió ccam, `ccam next --continue` vuelve a elegir). Como en las elecciones automáticas, una cuenta cuya organización ccam no puede determinar encaja con cualquiera.

La nota se guarda en `~/.local/state/ccam/handoff/<account>/<session>.json`, un archivo por sesión, de modo que dos sesiones de una misma cuenta nunca sobrescriben la nota de la otra. Se conserva 12 horas y se usa una sola vez, cuando la siguiente sesión está a punto de iniciarse; si el inicio falla, la nota se queda para el siguiente intento. Pertenece a la carpeta en la que se inició la sesión, aunque después se haga un `cd` en el shell de Claude Code. `ccam rename` actualiza los nombres que contiene; si la cuenta que nombra se ha quitado desde entonces, ccam lo indica y elige como de costumbre.

### Relevo

Con `relay = true` al principio de `config.toml`, ccam sigue ejecutándose junto a las sesiones interactivas en lugar de reemplazarse por Claude Code, y después de `/ccam:switch` continúa por sí solo la conversación de esa sesión (no actúa sobre una nota que haya dejado otra sesión): el hook termina Claude Code, y ccam ejecuta `ccam next --continue` con la nota de esa sesión. Si no se nombra ninguna cuenta, toma la que tiene más margen, teniendo en cuenta el modelo de la conversación, y si `cross_org = true` permite que sea una cuenta de otra organización, hace la pregunta de arriba antes de mover la conversación allí. En Windows, el hook no puede terminar Claude Code: escribe `/exit` y ccam continúa la conversación. Tampoco lo termina el hook cuando la cuenta de destino está fuera de la organización de la conversación: en su lugar dice `ccam: type /exit; ccam then asks whether to continue this conversation on home, a personal plan (work is a Claude Team seat in Acme).`, y ccam hace la pregunta de arriba en cuanto escribes `/exit`. Esto cuesta un proceso de ccam en espera por cada sesión, y por eso está desactivado de forma predeterminada.

La sesión que toma el relevo conserva lo que no se restaura al reanudar una conversación: opciones como `--add-dir`, `--mcp-config`, las listas de herramientas, `--settings`, `--plugin-dir` y las opciones del prompt del sistema, el modo de permisos de la conversación, el nivel de esfuerzo de la sesión y el agente con el que se ejecuta la conversación (consulta [`--continue`](#continue)). El propio Claude Code restaura `--model` y `--name` a partir de la conversación. Todo lo demás (`--worktree`, `--debug`, `--remote-control`, opciones que ccam no conoce) aparece en `ccam: not carried over: …`. El cambio nunca hace la pregunta del historial compartido, y lo que escribas mientras se ejecuta se descarta; su única pregunta es la que hace antes de pasar a una cuenta de otra organización.

El relevo solo continúa la conversación cuando Claude Code terminó tal como se lo pidió `/ccam:switch`: no cuando escribiste `/exit` antes, pulsaste Ctrl+C mientras se cerraba o ccam recibió SIGHUP u otra señal, ni cuando la terminal ya no existe. En esos casos la nota se queda, y `ccam next --continue` continúa la conversación más tarde. El hook no termina una sesión iniciada con el relevo de una versión anterior de ccam, ni una desatendida (ejecuciones `-p` y sesiones en segundo plano); en su lugar, la sesión recibe el mensaje de `/exit`. `claude remote-control` se ejecuta sin relevo.

### `auto_switch`

Con `auto_switch = true` al principio de `config.toml` (Linux y macOS), ccam hace el cambio por sí mismo cuando Claude Code detiene una sesión interactiva en un límite de uso y otra cuenta del mismo tipo tiene margen: el hook del plugin termina Claude Code, y ccam continúa la conversación en esa cuenta igual que hace el [relevo](#relay) después de `/ccam:switch`. Está desactivado de forma predeterminada, es experimental y activarlo puede infringir los [términos de tu plan](/features/auto-switch#anthropic-s-terms). En [Cambio automático de cuenta](/features/auto-switch) se explica cómo activarlo, cuándo mueve una sesión, qué cuesta un cambio, qué no hace nunca y qué dicen los términos de Anthropic.

## Volver a ejecutar al llegar al límite

`ccam next` es para una sesión interactiva que se ha detenido. Una ejecución no interactiva, como `claude -p` en un script o en una tarea programada, no puede esperarte, así que `--fallback` antes del nombre de la cuenta permite que ccam cambie de cuenta por ella:

```sh
ccam --fallback work -p "fix the failing tests" --output-format json
ccam --fallback -p "summarise" < notes.txt
ccam run --fallback work -p "review the diff"
```

Sin nombre de cuenta, como en la segunda línea, el primer intento se ejecuta con la cuenta de la carpeta o con la predeterminada. `ccam run --fallback work` es la forma larga de `ccam --fallback work`.

```console
$ ccam --fallback personal -p "summarise" < notes.txt
ccam: personal reached its usage limit; running the command again as work
Summary: …
```

1. `--fallback` solo funciona junto con `-p` o `--print`; si no, ccam se detiene y te remite a `ccam next --auto --continue`.
2. La entrada estándar que llega por una tubería se lee una sola vez, hasta 10 MiB, y se entrega a cada intento. Igual que Claude Code, ccam espera como máximo 3 segundos a que empiece a llegar (salvo con `--input-format stream-json`); si una tubería sigue abierta pero no envía nada, la ejecución se queda sin entrada y ccam lo indica en la salida de error estándar.
3. ccam inicia `claude` como proceso hijo en lugar de usar `exec`, retiene su salida estándar y deja pasar la salida de error estándar a medida que llega.
4. Si `claude` sale con 0, o falla por otro motivo, la salida retenida y el código de salida se transmiten sin cambios. Lo mismo ocurre con una ejecución terminada por una señal (un código de salida mayor que 128): se le pidió que se detuviera, así que no se vuelve a ejecutar.
5. Un fallo cuenta como límite de uso si el mensaje de Claude Code lo indica, con cualquiera de los mensajes de límite de uso que reconoce el [hook](#inside-claude-code), también dentro de la salida de `--output-format json` o `stream-json`, o si el uso de la cuenta muestra su ventana de 5 horas, semanal o de `--model` al 100 % (incluido un registro de límite).
6. En ese caso, se descarta la salida de ese intento y el mismo comando se ejecuta con otra cuenta con la sesión iniciada: la que elegiría `--auto` ([cómo](/docs/account-selection#choosing-by-usage)) y después las cuentas cuyo uso no se puede consultar, por orden de número (con `use_priority = true`, primero por prioridad). Las cuentas al 100 % se omiten, las que inician sesión con una clave de API nunca se prueban, y cada cuenta se prueba como máximo una vez.
7. Si entre los argumentos están `-c`, `--continue`, `-r` o `--resume`, solo se prueban las cuentas del mismo grupo de historial, para que la conversación se pueda encontrar.
8. Solo se prueban cuentas de la misma organización, igual que con `--auto` (`cross_org = true` quita esta restricción).

La siguiente cuenta se elige con las mismas reglas que `--auto` (`auto_max_usage`, `auto_strategy`, la ventana de `--model`). Cuando no queda ninguna cuenta, ccam imprime la salida del último intento, indica que ninguna cuenta con la sesión iniciada tiene margen y sale con el código 75. Con `--wait` antes del nombre de la cuenta (`ccam --fallback --wait=2h work -p …`), en cambio, espera a que se restablezca la primera cuenta y después puede volver a probar todas; siempre espera al menos una vez antes, para que una cuenta que acaba de llegar a su límite no se vuelva a ejecutar enseguida. La duración limita el tiempo total de espera de la ejecución, no cada espera. Si la escribes con un espacio (`--wait 30m`), se rechaza con la misma sugerencia que en `ccam next`. Un `--` inicial antes de los argumentos de Claude Code funciona como en cualquier inicio (`ccam --fallback work -- -p …`). `ccam --dry-run --fallback work -p …` imprime el comando del primer intento.

Las sesiones interactivas no cambian de cuenta por sí solas, salvo que actives [`auto_switch`](/features/auto-switch). Con `ccam statusline install`, la línea de estado agrega `→ ccam next --auto --continue` cuando el uso de 5 horas o el semanal llega al 90 %, salvo que envuelva un comando de línea de estado tuyo ([Uso de todas las cuentas](/features/usage)).

## Seguridad y casos límite

- Las cuentas sin inicio de sesión nunca se eligen. Si no hay otra cuenta con la sesión iniciada, `ccam next` a secas se detiene con `no logged-in account other than <name>`.
- Con `--continue` y ninguna conversación en la carpeta: `no account has a conversation in <folder> to continue`.
- Con `--auto`, cuando la regla de la organización no deja ninguna cuenta: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.
- Con `--auto` y ninguna cuenta con la sesión iniciada: `no logged-in account to pick`. Cuando todas las cuentas están llenas o su uso es desconocido: `` no account with known usage and headroom (see `ccam usage`) ``. Los dos casos terminan con el código de salida 75.
- `--max-usage`, `--strategy`, `--wait` y `--cross-org` solo funcionan con `--auto`, y se rechazan los valores fuera de 1-100 y las estrategias desconocidas.
- Una bifurcación copia la conversación, no el resto del estado de la cuenta: los puntos de control de `file-history/` de la cuenta original no se copian, salvo que el historial se comparta.
- `--auto` hace solicitudes de red incluso con `--dry-run`. Solo lee, y nunca escribe archivos de tokens.
- La cuenta elegida se inicia por el mismo camino que `ccam <name>`, por lo que se hacen las mismas comprobaciones, incluido el aviso cuando ya hay en esta carpeta otra sesión de Claude Code en ejecución que comparte el mismo historial.
- `last-used` solo se escribe cuando Claude Code arranca de verdad. `--dry-run` no lo toca, de modo que una ejecución de prueba no hace avanzar la rotación.
- `--fallback` retiene la salida estándar hasta que termina cada intento, así que una salida continua como `--output-format stream-json` llega de una sola vez al final. Un cliente que envía entrada `stream-json` de forma continua y espera respuestas antes de enviar más no puede usar `--fallback`. Los archivos que el primer intento cambió antes de llegar al límite se quedan cambiados; el siguiente intento empieza el prompt desde el principio.

## Páginas relacionadas

- [Cómo elige ccam una cuenta](/docs/account-selection)
- [Cambio automático de cuenta](/features/auto-switch)
- [Uso de todas las cuentas](/features/usage)
- [Compartir entre cuentas](/features/share)
- [Qué hacer cuando Claude Code llega al límite de uso](/guides/usage-limit-workflow)
