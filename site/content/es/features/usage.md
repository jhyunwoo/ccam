---
title: "Uso de todas las cuentas"
description: "ccam usage reúne los límites de 5 horas, semanal y por modelo de todas tus cuentas de Claude Code, y ccam statusline muestra la cuenta y su uso en Claude Code."
updated: 2026-12-30
order: 3
translation: machine
sourceHash: "2df40c687862"
---

`ccam usage` muestra a la vez, para todas las cuentas, cuánto se ha usado de cada límite: el límite de 5 horas, el límite semanal y el límite semanal propio de cada modelo (como Fable). Úsalo antes de empezar una tarea larga, o cuando Claude Code te avise de que un límite está cerca, para ver qué cuenta tiene margen. `ccam statusline` muestra el nombre de la cuenta y su uso en la línea de estado de Claude Code mientras trabajas. Si quieres ver los tokens y los costes estimados que hay detrás de ese uso, `ccam ccusage` ejecuta [ccusage](https://ccusage.com) sobre las conversaciones de todas las cuentas ([más abajo](#tokens-and-costs-ccam-ccusage)).

## Uso

### Todas las cuentas a la vez

```sh
ccam usage
ccam u
```

`ccam usage`, o en su forma corta `ccam u`, consulta todas las cuentas y muestra qué parte de cada límite ha usado cada una. No admite argumentos y acepta `--dry-run`, ya que no cambia nada salvo su propia caché.

```console
$ ccam usage
 1 personal  9h 36m ago (cached)
   5-hour   ░░░░░░░░░░░░░░░░░░░░   0%
   Weekly   ██████████████░░░░░░  70%  resets in 2d 16h
   Fable    ██░░░░░░░░░░░░░░░░░░  12%  resets in 2d 16h
 2 work      just now (cached)
   5-hour   █████░░░░░░░░░░░░░░░  24%  resets in 2h 29m
   Weekly   ████████░░░░░░░░░░░░  41%  resets in 3d 11h
   Fable    ███████████░░░░░░░░░  55%  resets in 5d 2h
 3 side      access token expired; `ccam side` renews it when it starts
→ Most headroom: personal   (open it with ccam next --auto)
```

Cada cuenta tiene una línea con su número, su nombre y la antigüedad de sus cifras; `(cached)` significa que salen de un archivo guardado y no del endpoint. Debajo, una línea por límite muestra una barra de 20 celdas, el porcentaje y el tiempo que falta para que la ventana se restablezca: `5-hour`, `Weekly` (todos los modelos) y después la ventana semanal propia de cada modelo, como `Fable`. Una ventana que la cuenta no tiene muestra `-`. Un porcentaje se vuelve amarillo al 80 % y rojo al 100 %. En una terminal, todas las cuentas aparecen de inmediato como `fetching…`, y sus líneas se dibujan a medida que responden.

Si Claude Code rechazó una solicitud porque una ventana estaba llena, esa ventana muestra 100 % hasta que se restablece, salvo que una consulta hecha al menos 5 minutos después del límite vuelva a mostrar margen en ella ([el registro de límite](#the-limit-record)).

Una cuenta sin sesión iniciada muestra `not logged in → ccam login <name>`, y una cuenta con clave de API muestra `no limits (API)`. Los inicios de sesión vencidos se explican [más abajo](#expired-logins).

La última línea, que solo aparece si tienes más de una cuenta, nombra la cuenta que abriría [`ccam next --auto`](/features/next), con casi las mismas reglas: `auto_max_usage`, `auto_strategy`, las [prioridades](/docs/account-selection#priority) con `use_priority = true`, las sesiones en ejecución y la organización de la última cuenta que usaste; nunca nombra una cuenta con una ventana al 100 % ([Cómo elige ccam una cuenta](/docs/account-selection#choosing-by-usage)). A diferencia de `ccam next --auto`, no comprueba el inicio de sesión, así que puede nombrar una cuenta cuyo inicio de sesión haya vencido. Con la estrategia predeterminada, `headroom`, dice `→ Most headroom: <name>`; con `expiring`, `expiring-weekly` o `balance`, o cuando una prioridad decidió la elección, da el motivo, como `→ next --auto picks personal: its 5-hour window resets first, in 1h 12m (40% of its 5 hours used)`. Para seguir con esa cuenta cuando llegues a un límite, consulta [Continuar al llegar al límite](/features/next) y [Cambio automático de cuenta](/features/auto-switch).

### Vigilar las cifras

```sh
ccam usage --watch
ccam usage --watch=10
```

`--watch` vuelve a dibujar el informe cada 60 segundos hasta que pulses Ctrl+C, y `--watch=10`, cada 10 segundos. Un valor de 0 o menos también significa 60. El valor va después de `=`: `--watch 10` se rechaza con una sugerencia.

### Las cuentas con margen primero

```sh
ccam usage --usable-first
```

`--usable-first` lista primero las cuentas con margen, después las que están en un límite, empezando por la que vuelve a estar disponible antes, y por último las que tienen el uso desconocido. Sin esta opción, las cuentas van por orden de número.

Una línea semanal termina con `ahead of pace` cuando la cuenta ha usado al menos 15 puntos más de su semana que la parte de la semana que ha transcurrido. No aparece durante el primer día de la semana.

### Detalles y JSON

```sh
ccam usage -v
ccam usage --json
```

`-v` (`--verbose`) agrega debajo de cada cuenta una línea `source:` con el origen de sus cifras (el endpoint de uso, Claude Code, la línea de estado, un archivo guardado o el límite de uso que informó Claude Code). Cuando un registro de límite se impone a las cifras, aparece además una línea como `Weekly full: Claude Code reported the usage limit 1h 0m ago, so 100% until the reset`.

`--json` imprime los informes en JSON para scripts: `name`, `slot`, `status`, `limits` (con `credits` cuando la cuenta tiene activados los créditos de uso), `source`, `at`, `error`, y `limited` y `limited_windows` cuando un registro de límite pone ventanas al 100 %. Si no hay cuentas, imprime `[]`.

### Elegir de dónde salen las cifras

```sh
ccam usage --source cache
ccam usage --source claude
ccam usage --no-cache
```

`--source` decide cómo obtiene ccam las cifras:

- `live` consulta el endpoint de uso con el inicio de sesión de cada cuenta. Es el valor predeterminado, salvo que `usage_source` en `config.toml` diga otra cosa.
- `claude` hace que sea Claude Code quien consulte el uso, de modo que ccam no envía ningún token ([más abajo](#usage-from-claude-code-itself)).
- `cache` solo muestra las cifras guardadas y no hace ninguna solicitud de red.

Cualquier otro valor falla con `--source must be live, claude or cache`. Una consulta de hace menos de 60 segundos se reutiliza en lugar de volver a preguntar; `--no-cache` vuelve a preguntar de todos modos, salvo para una cuenta a la que el endpoint le ha pedido que espere tras recibir demasiadas solicitudes ([De dónde salen las cifras](#where-the-numbers-come-from)).

### El uso según el propio Claude Code

Con `usage_source = "claude"` al principio de `config.toml` (antes del primer `[[group]]`, `[[profile]]` o `[[folder]]`), o con `--source claude`, ccam no lee en absoluto el token de inicio de sesión. Para cada cuenta, ejecuta `claude -p --input-format stream-json --output-format stream-json --verbose --safe-mode --no-session-persistence` en la carpeta de la cuenta y envía por la entrada estándar la solicitud `get_usage` de Claude Code (Claude Code 2.1.270 o posterior). Claude Code consulta el uso con su propio inicio de sesión y responde con las ventanas de 5 horas, semanal y por modelo.

`--safe-mode` impide que arranquen los hooks, los servidores MCP y los plugins de la cuenta, y no se guarda ninguna sesión. Como cada cuenta necesita arrancar Claude Code una vez (alrededor de un segundo), esta fuente es más lenta que `live`. Todas las cuentas se consultan a la vez, cada una con un tiempo de espera de 20 segundos, y la caché de 60 segundos funciona como siempre.

Un inicio de sesión cuyo token de acceso ha vencido, o vence en menos de 5 minutos, tiene un plazo de 50 segundos, porque Claude Code lo renueva al arrancar y una renovación interrumpida puede hacer que se pierda el inicio de sesión. Si ccam abandona una consulta, da 5 segundos más a una renovación así y luego le pide a Claude Code que termine con SIGTERM, tras lo cual Claude Code espera 2 segundos más a que acabe una renovación que haya empezado (como Windows no tiene SIGTERM, allí el proceso se termina sin más).

Un inicio de sesión que venció del todo muestra `` login expired → `ccam login <name>` `` sin arrancar Claude Code. Claude Code marca la solicitud como experimental; por eso, si deja de responder, ccam muestra las cifras guardadas y `ccam doctor` lo señala. Cuando Claude Code responde que su propia consulta falló, ccam muestra las cifras guardadas con `the usage endpoint gave Claude Code no usage (it may be refusing lookups for now)`, en lugar de mostrar un plan sin límites.

Con `--dry-run`, ccam no arranca Claude Code, porque Claude Code escribe en la carpeta de la cuenta; en su lugar, muestra las cifras guardadas. `usage_source` acepta `live` o `claude`; `cache` solo existe como valor de `--source`.

### Uso desde otra computadora

```sh
ccam usage --json | ssh laptop ccam usage import - --hold 10m
```

Cuando varias computadoras ejecutan las mismas cuentas, una de ellas puede consultar el uso de todas. `ccam usage import` lee la salida de `ccam usage --json` de un archivo, o de la entrada estándar con `-`, y relaciona las cuentas por correo y organización. No se lee ni se envía ningún inicio de sesión. `--hold 10m` impide que la computadora receptora consulte por sí misma esas cuentas durante 10 minutos (como máximo una hora); `--hold 0` lo cancela. Se rechaza una salida de más de una hora, y un límite que Claude Code informó en la computadora receptora se mantiene.

## Inicios de sesión vencidos

Un token de acceso dura unas horas, y Claude Code lo renueva al arrancar. `ccam usage` no lo renueva por ti, porque renovar un inicio de sesión mientras lo usa una sesión de Claude Code podría cerrar esa sesión. Una cuenta cuyo token de acceso venció muestra ``access token expired; `ccam <name>` renews it when it starts``, encima de sus cifras guardadas si las tiene: iníciala una vez con `ccam <name>` y Claude Code renovará el token, o pasa `--refresh`. El [panel](/features/dashboard) renueva los tokens vencidos como lo hace `--refresh`. Un inicio de sesión que venció del todo, porque venció su token de actualización o porque Claude Code lo borró después de que el servidor lo rechazara, muestra `` login expired → `ccam login <name>` `` y hay que volver a iniciar sesión.

```sh
ccam usage --refresh
```

`--refresh` renueva los tokens de acceso vencidos. Un inicio de sesión guardado en el Llavero de macOS lo renueva Claude Code, que ccam inicia un momento en la carpeta de la cuenta; por eso funciona también con cuentas en ejecución y con cuentas importadas, y suele tardar unos segundos (50 como máximo). Cualquier otro inicio de sesión lo renueva ccam por sí mismo, pero solo en las cuentas que no tienen ninguna sesión de Claude Code en ejecución, sin importar cómo se haya iniciado esa sesión, y nunca en un `~/.claude` importado; eso puede tardar hasta 30 segundos ([Renovar tokens](#renewing-tokens)). No se puede combinar con `--dry-run`, porque reescribe los tokens de inicio de sesión: `--dry-run cannot be combined with --refresh, which rewrites login tokens`.

## El uso en la línea de estado

```sh
ccam statusline install
```

A partir de ahí, Claude Code muestra el nombre de la cuenta y su uso en la línea de estado, por ejemplo:

```text
[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h
```

Cada ventana tiene una barra de 8 celdas, que se llena en octavos de celda, y después su porcentaje y, tras `↻`, el tiempo que falta para que se restablezca (`42m`, `1h52m`, `4d3h`). La barra y el porcentaje son verdes por debajo del 70 %, amarillos desde el 70 % y rojos desde el 90 %; con `NO_COLOR` definida no llevan color. `Fable` es el límite semanal de Fable de la cuenta, tomado de las cifras que ccam tiene guardadas para ella (la línea de estado nunca consulta el endpoint de uso), y solo aparece cuando esas cifras lo incluyen y su restablecimiento no ha pasado. ccam lo atenúa cuando esas cifras tienen más de una hora, salvo que el [registro de límite](#the-limit-record) lo mantenga al 100 %; la atenuación se mantiene con `NO_COLOR`, para que una cifra antigua no parezca actual. Desde el 90 %, la línea también sugiere `→ ccam next --auto --continue`, salvo que envuelva un comando de línea de estado tuyo. Si una cuenta ya tiene un comando de línea de estado, ccam lo conserva y pone delante el nombre de la cuenta. La línea de estado también guarda sus cifras, que `ccam usage` usa cuando el endpoint no responde ([el recolector de la línea de estado](#the-status-line-collector)).

`ccam statusline install` no admite opciones. Escribe el comando `ccam statusline` en el `settings.json` de cada cuenta. Ese comando lee de la entrada estándar el JSON de la línea de estado de Claude Code, y su única opción es `--wrap <command>`: un comando de línea de estado existente, a cuya primera línea de salida se le antepone el nombre de la cuenta. Ambos rechazan `--dry-run` con `` --dry-run is not supported by `ccam statusline`; nothing was changed ``.

## Tokens y costes: `ccam ccusage`

`ccam usage` muestra cuánto ha usado una cuenta de cada límite. [ccusage](https://ccusage.com), en cambio, cuenta los tokens y los costes estimados que aparecen en los registros de conversaciones de Claude Code. Por sí solo, busca esos registros únicamente en `~/.claude` y `~/.config/claude` (o en las carpetas que indique `CLAUDE_CONFIG_DIR`), así que la única cuenta de ccam que puede ver es una importada sin moverla de `~/.claude`. `ccam ccusage` lo ejecuta con `CLAUDE_CONFIG_DIR` apuntando a las carpetas de todas las cuentas que tienen conversaciones, de modo que un solo informe las abarca todas:

```sh
ccam ccusage
ccam ccusage daily --breakdown
ccam ccusage claude monthly --json
```

`ccam ccusage` sin más imprime el informe diario de ccusage para todas las cuentas. ccam lee primero sus propias opciones y, a partir del primer argumento que no es suyo, todo pasa a ccusage tal como lo escribiste: `daily --breakdown` agrega el coste por modelo, y `claude monthly --json` muestra solo Claude Code, por meses y en JSON. `ccam ccusage -- --help` muestra la ayuda del propio ccusage. El único argumento que ccam puede cambiar es `--config`, para `bun x` y `npx` (más abajo).

```sh
ccam ccusage -a work blocks --active
ccam ccusage -a work,side weekly
```

`-a` (`--account`) limita el informe a las cuentas que indiques, por nombre o por número, separadas por comas o repitiendo la opción. `blocks --active` muestra el bloque de 5 horas actual; como cada cuenta tiene el suyo, indica una sola cuenta para usarlo.

Con Bun en el `PATH`, ccam ejecuta `bun x --bun ccusage`: Bun ejecuta el `ccusage` que instalaste, o lo descarga de npm, sin iniciar Node.js. Sin Bun, ccam ejecuta `ccusage` si está instalado; si no, `npx ccusage@latest`, que lo descarga. Bun y `npx` se ejecutan en la carpeta propia de ccam (`~/.local/state/ccam/ccusage`), no en la carpeta en la que estás, de modo que un proyecto que esté ahí no puede decidir qué ejecutan con su `node_modules/.bin`, un `bin` en su `package.json` o un registro en su `.npmrc`. `ccam --dry-run ccusage` imprime el comando que ejecutaría, con el `cd` a esa carpeta, en lugar de ejecutarlo. Si no hay ninguno disponible, te indica que instales Node.js, Bun o ccusage. En Linux y macOS, ccusage ocupa el lugar de ccam; en Windows, ccam lo espera y termina con su código de salida. En WSL, ccam se salta un `ccusage`, `bun` o `npx` que esté en una unidad de Windows, porque se ejecutaría como programa de Windows sin ver las carpetas de las cuentas; cuando allí aparece primero un `ccusage` de Windows, ccam inicia el instalado en Linux, o deja que Bun descargue uno.

- El informe abarca las cuentas cuyas carpetas tienen conversaciones (una carpeta `projects`). Una conversación que varias cuentas comparten a través de un grupo cuenta una sola vez.
- Con `-a`, una cuenta que comparte su historial a través de un grupo trae consigo las conversaciones de todo el grupo, y ccam dice de quién son: `ccam: work shares its conversation history with personal, so the report counts their conversations too`.
- ccusage también informa de las demás herramientas de programación que encuentra, como Codex, salvo que indiques una: `ccam ccusage claude daily` muestra solo Claude Code.
- Cuando lo ejecuta ccam, ccusage solo lee su configuración (`ccusage.json`) de `./.ccusage` y de las carpetas de las cuentas. `--config` indica otro archivo: `ccam ccusage daily --config ~/.config/claude/ccusage.json`. Como Bun y `npx` arrancan en la carpeta propia de ccam, ccam les pasa `./.ccusage/ccusage.json` con `--config` cuando ese archivo existe y no indicas ninguno, y convierte un `--config` relativo en una ruta completa. Las demás rutas relativas, como `--pi-path`, ccusage las lee desde la carpeta de ccam, así que escríbelas completas.
- ccusage leería una ruta con una coma como si fueran dos carpetas, por lo que ccam rechaza esa carpeta y nombra la cuenta; deja esa cuenta fuera con `-a`.
- Como `ccusage` es un comando de ccam, una cuenta llamada ccusage se inicia con `ccam run ccusage`; `ccam doctor` lo indica.

## Tokens por prompt: `ccam tokens`

```sh
ccam tokens
ccam tokens --hours 72 --limit 0
ccam tokens -a work --json
```

`ccam tokens` cuenta los tokens enviados y recibidos en las últimas 24 horas, primero por cuenta y después para cada uno de los últimos 25 prompts, a partir de las conversaciones de esta computadora. `--hours` mira más atrás, `--limit` fija cuántos prompts lista (0 para mostrar solo los totales) y `-a` se limita a una cuenta. Muestra cifras, horas, modelos y nombres de carpetas de proyecto, nunca el texto de un prompt ni de una respuesta. No necesita ningún otro programa; para informes por día, semana o mes, usa `ccam ccusage`. La [pestaña Tokens](/features/dashboard#the-tokens-tab) del panel muestra los tokens por hora y por día, para ver la tendencia a lo largo del tiempo.

`COST` es lo que cuestan los tokens en dólares estadounidenses a los precios de lista de la API de Claude, solicitud por solicitud: la entrada, las lecturas de la caché, las escrituras en ella y la salida, al precio del modelo que respondió. Es una estimación para comparar; una suscripción no se factura según ese importe. Un `+` después de la cifra significa que deja fuera las solicitudes a un modelo cuyo precio ccam no conoce, y `-` que son todas. Los precios vienen con ccam, así que `ccam update` trae los de los modelos nuevos.

Cuando las cuentas comparten su historial, ccam se guía por la cuenta que Claude Code escribió en la conversación y por su propia nota de cada conversación que movió. Las solicitudes cuya cuenta no indica ninguna de las dos se listan como `?`. Una conversación que retomas a mano con otra cuenta sigue contando para la cuenta con la que empezó.

## Cómo funciona

### De dónde salen las cifras

Las cifras salen de tres sitios:

- El endpoint de uso de Anthropic, `GET https://api.anthropic.com/api/oauth/usage`, al que se llama con el inicio de sesión de cada cuenta. No está documentado públicamente y puede cambiar; `ccam doctor` te avisa cuando cambia su formato.
- Los valores que Claude Code le pasa a su comando de línea de estado y que `ccam statusline` guarda.
- La consulta del propio Claude Code, con `usage_source = "claude"` ([más arriba](#usage-from-claude-code-itself)).

ccam consulta todas las cuentas a la vez, cada una por separado, y vuelve a dibujar las líneas de una cuenta en cuanto responde. La conexión puede tardar 2 segundos, y cada cuenta tiene 3 segundos en total. Una cuenta que falla o no responde a tiempo muestra sus cifras guardadas; así, una cuenta lenta nunca retrasa a las demás. ccam no sigue redirecciones, porque una redirección enviaría el token a otro sitio, y lee como máximo 1 MB de cada respuesta.

<!-- motion:usage-fetch -->

`personal` y `work` responden a tiempo y muestran cifras en vivo. Como `side` tarda más de 3 segundos, ccam muestra sus cifras guardadas. Después, ccam dibuja un bloque por cuenta y elige la cuenta que nombra la última línea.

Para cada cuenta, ccam hace estas comprobaciones por este orden:

<!-- motion:usage-cache -->

1. Con `--source cache`, pasa directamente a las cifras guardadas.
2. Salvo que indiques `--no-cache`, se usa un resultado en vivo de `~/.local/state/ccam/usage/<name>.json` medido hace menos de 60 segundos, evaluado con la hora actual: una ventana que se ha restablecido desde entonces muestra 0 %, y un archivo con una fecha posterior a la del reloj no cuenta como reciente. Ejecutar `ccam usage` dos veces seguidas cuesta una sola solicitud por cuenta.
3. ccam lee el inicio de sesión de `.credentials.json` (o del Llavero de macOS) sin cambiarlo, y solo su parte `claudeAiOauth`. Si no hay un inicio de sesión de suscripción, muestra `not logged in`, o `no limits (API)` cuando `.claude.json` contiene una clave de API. Un inicio de sesión cuyo token de actualización ha vencido, o que Claude Code ha borrado, muestra `` login expired → `ccam login <name>` `` y no se consulta.
4. Un token de acceso vencido no se usa. Sin `--refresh`, la cuenta muestra sus cifras guardadas con ``access token expired; `ccam <name>` renews it when it starts``.
5. Si no, ccam llama al endpoint. Un 401 o un 403 cuenta como inicio de sesión vencido (`login expired: authentication failed (401)`), y cualquier otro estado o una respuesta que no puede leer cuenta como error; en ambos casos se recurre a las cifras guardadas. Una consulta interrumpida con Ctrl+C dice `cancelled`. Un 429 significa que el endpoint ha recibido demasiadas solicitudes para esta cuenta: ccam escribe `<name>.pause` con la hora a la que volverá a preguntar (`Retry-After`, o 5 minutos, como máximo una hora), muestra las cifras guardadas con `rate limited by the usage endpoint; asking again after 15:10` y no vuelve a llamar al endpoint para esa cuenta hasta entonces, ni siquiera con `--no-cache`. Volver a preguntar enseguida solo alargaría la limitación.
6. Una respuesta correcta se escribe en `<name>.json` con la hora en que se midió.

Para las cifras guardadas, ccam toma la consulta guardada más reciente (`<name>.json`, o `<name>.claude.json` si viene de las consultas de Claude Code) y, si `<name>.statusline.json` se escribió después, superpone las ventanas de 5 horas y semanal de la línea de estado; las ventanas por modelo, que la línea de estado no tiene, se quedan como las guardó la consulta. Una ventana que se ha restablecido desde que se guardaron las cifras muestra 0 %, porque el porcentaje anterior ya no es válido. Por eso `personal`, en el ejemplo, muestra `0%` sin hora de restablecimiento.

El endpoint tiene dos formatos de respuesta. El más nuevo tiene un arreglo `limits` con entradas `session` (5 horas), `weekly_all` y `weekly_scoped` (por modelo). El más antiguo tiene los objetos `five_hour`, `seven_day`, `seven_day_opus` y `seven_day_sonnet`. ccam lee los dos: el arreglo `limits` tiene prioridad, y los objetos antiguos completan lo que no cubre. Una respuesta sin ningún límite se trata como un cambio de formato, del que te avisa `ccam doctor`.

### El registro de límite

Cuando Claude Code detiene un turno por un límite de uso, el hook del [plugin de ccam](/docs/install#claude-code-plugin) lee en la conversación la solicitud rechazada: qué ventana estaba llena (5 horas, semanal, Opus, Sonnet o Fable) y cuándo se restablece. Lo escribe en `~/.local/state/ccam/usage/<name>.limit.json`. El registro se impone a todo lo demás que ccam sabe, venga de la fuente que venga: cada ventana del registro cuenta como 100 % hasta su restablecimiento, por antiguas o bajas que sean las cifras guardadas, así que `ccam next --auto`, `ccam pick`, `--fallback` y [`auto_switch`](/features/auto-switch) no vuelven a elegir la cuenta antes de ese momento.

Un límite puede terminar antes de su hora de restablecimiento, por ejemplo cuando usas un restablecimiento de límite (`/limit-reset` en Claude Code). Por eso, si una consulta al endpoint de uso (de ccam o de Claude Code) hecha 5 minutos o más después del límite muestra esa ventana por debajo del 100 %, esa consulta tiene prioridad sobre el registro en esa ventana. La línea de estado no cuenta. Esos 5 minutos evitan que una cuenta a la que se acaba de rechazar una solicitud se vuelva a elegir con cifras que todavía no reflejan el límite.

Si no se sabe nada más, la cuenta muestra solo el registro (`source: the usage limit Claude Code reported` con `-v`). El hook no escribe ningún registro para las sesiones desatendidas (ejecuciones `-p` y sesiones en segundo plano), aunque `ccam agent` sí registra los límites con los que se topan sus propias ejecuciones. Tampoco lo escribe para una detención impuesta por una organización (por ejemplo, cuando se queda sin uso o el límite de un grupo es de $0), que sus administradores pueden levantar en cualquier momento. Iniciar sesión con `ccam login` en otra cuenta de Claude descarta el registro; eliminar el archivo también lo borra.

### Renovar tokens

Los tokens de actualización rotan: al renovar uno obtienes un token de actualización nuevo y el anterior deja de ser válido. Si ccam renovara el inicio de sesión mientras Claude Code se ejecuta con la misma cuenta, esa sesión se cerraría. Por eso `ccam usage` lee los tokens y nunca los escribe, salvo que pases `--refresh`.

ccam nunca escribe en el Llavero de macOS. Para un inicio de sesión vencido que está allí, inicia Claude Code en la carpeta de la cuenta con la solicitud descrita [más arriba](#usage-from-claude-code-itself): Claude Code renueva el inicio de sesión al arrancar, con sus propios bloqueos, de modo que las sesiones en ejecución de la cuenta siguen con la sesión iniciada. Después ccam consulta el endpoint de uso con el token renovado. Solo se ejecuta una renovación de un inicio de sesión a la vez, y `ccam rename`, `remove` y `logout` se niegan a actuar mientras tanto. Tras Ctrl+C, una renovación que ya empezó dispone de 5 segundos más antes de que ccam le pida a Claude Code que termine. Si el inicio de sesión sigue vencido después, la cuenta muestra `token not renewed: still expired after running Claude Code`.

Para un inicio de sesión en `.credentials.json`, ccam:

1. rechaza las cuentas que `ccam import` registró en su ubicación original, ya que `claude` a secas puede usar ese inicio de sesión sin que ccam lo sepa;
2. toma un archivo de bloqueo, `~/.local/state/ccam/locks/profile-<name>.refresh.lock`, para que nunca haya dos procesos de ccam renovando el mismo token; mientras está tomado, la cuenta muestra `token not renewed: another ccam process is using this login right now (a refresh, rename, remove or logout)`. `ccam rename`, `remove` y `logout` también lo toman, y se niegan a actuar mientras haya una renovación en curso;
3. con el bloqueo tomado, se niega si hay una sesión de la cuenta en ejecución, sin importar cómo se haya iniciado (con ccam, con `claude` a secas, desde un IDE o como sesión en segundo plano, con el daemon que hay detrás, que renueva el inicio de sesión por su cuenta), y omite la solicitud si otro proceso ya renovó el token;
4. no envía nada mientras Claude Code tenga tomados sus propios bloqueos de renovación en la carpeta de la cuenta (`.oauth_refresh.lock`, `<folder>.lock`), porque eso significa que Claude Code está renovando ese inicio de sesión en ese momento;
5. envía el token de actualización al endpoint de tokens y espera la respuesta hasta 30 segundos, el mismo tiempo que Claude Code da a sus propias renovaciones. Una vez enviada, una solicitud nunca se interrumpe, ni siquiera con Ctrl+C: puede que el servidor ya haya rotado el token de actualización, y solo su respuesta trae el inicio de sesión nuevo. Ctrl+C o el cierre de la terminal terminan las demás consultas, y ccam sale (con el código 130 tras Ctrl+C) en cuanto guarda la respuesta;
6. guarda con el bloqueo de escritura de Claude Code (`.storage-write.lock`) y solo cambia los campos de token de `.credentials.json` tal como esté en ese momento: lo que Claude Code haya escrito entretanto (un inicio de sesión MCP) se conserva, un inicio de sesión que Claude Code haya renovado entretanto se mantiene, y un cierre de sesión nunca se deshace. Si la respuesta indica la duración del nuevo token de actualización, se guarda como `refreshTokenExpiresAt`, igual que hace Claude Code.

Si una renovación no se completa, ccam explica el motivo en la línea de la cuenta o encima de sus cifras guardadas: por ejemplo, `token not renewed: a session is running`, o `login may be lost: …` cuando se envió una solicitud pero su respuesta no se pudo usar ni guardar, con el consejo de ejecutar `ccam login <name>` si después Claude Code te pide que inicies sesión.

### El recolector de la línea de estado

Claude Code ejecuta el comando de línea de estado y le pasa un documento JSON por una tubería. ccam lee de él el nombre del modelo y `rate_limits`:

<!-- motion:usage-statusline -->

1. ccam identifica la cuenta a partir de `CCAM_PROFILE`, que ccam define al iniciar Claude Code, o, si no está, comparando `CLAUDE_CONFIG_DIR` con las carpetas de las cuentas.
2. ccam lee `rate_limits.five_hour` y `rate_limits.seven_day`. El JSON no trae límites en las cuentas con clave de API ni antes de la primera respuesta de la sesión; en esos casos no se guarda nada.
3. ccam escribe `~/.local/state/ccam/usage/<name>.statusline.json`, que `ccam usage` usa cuando el endpoint no responde.
4. ccam imprime `[name] model  5h <bar> N% ↻<left>  7d <bar> N% ↻<left>`. El modelo se omite cuando no se conoce, y una ventana se omite cuando se desconoce su uso; después de ellas va `Fable <bar> N% ↻<left>` cuando las cifras guardadas tienen esa ventana (con un restablecimiento que no ha pasado), y la parte de `↻` se omite cuando una ventana no tiene un restablecimiento futuro conocido. Con `--wrap`, ejecuta tu comando mediante `sh -c` con la misma entrada e imprime su salida tal como Claude Code muestra una línea de estado: todas las líneas que no estén en blanco, con `[name]` delante de la primera. Si el comando falla, solo se muestra el nombre de la cuenta. En Windows ejecuta el comando igual que Claude Code: con Git Bash si está instalado y, si no, con PowerShell.
5. Cuando el uso de 5 horas o el semanal está al 90 % o más y hay otra cuenta, una segunda línea bajo la fila muestra `→ ccam next --auto --continue`, por ejemplo `[work] Opus  5h ███████▌ 93% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`. La salida de un comando envuelto no recibe esa sugerencia.

El comando envuelto no tiene un límite de tiempo propio: Claude Code da 10 minutos a un comando de línea de estado y detiene la ejecución cuando empieza una actualización más reciente, por lo que un comando lento se ve igual que sin ccam. Cuando Claude Code termina ccam, el comando también termina (en Linux y macOS, junto con todos los procesos que haya iniciado).

`ccam statusline install` escribe `statusLine` en el `settings.json` de cada cuenta y conserva las demás claves del objeto, como `padding`, `refreshInterval` y `hideVimModeIndicator`. Si una cuenta ya tiene un comando de línea de estado, ccam lo conserva como `--wrap '<old command>'`; en Windows, como `--wrap-base64 <base64>`, que no necesita comillas en ninguno de los dos shells. Si la línea de estado ya ejecuta ccam (desde otra ruta, o entre comillas como lo escribía una versión anterior), ccam la reemplaza en lugar de envolverla, y conserva el comando que envuelve.

En Windows, la ruta a ccam se escribe con barras normales y `~` para la carpeta personal (`~/.local/bin/ccam.exe statusline`), algo que entienden tanto Git Bash como PowerShell. Una ruta que necesita comillas se escribe completa para el shell que usa Claude Code: `'…'` para Git Bash y `& '…'` para PowerShell. Un `settings.json` compartido en un grupo se escribe una sola vez, mediante su enlace, así que todas las cuentas del grupo lo reciben. Si vuelves a ejecutarlo, imprime `(already set)` en los archivos que ya usan ccam.

## Seguridad y casos límite

- `ccam usage` nunca cambia un archivo de tokens salvo que pases `--refresh`. Si un token de acceso ha vencido, inicia la cuenta una vez con `ccam <name>` y Claude Code lo renovará. Un inicio de sesión que venció del todo necesita `ccam login <name>`.
- `--refresh` nunca toca el archivo de inicio de sesión de una cuenta en ejecución (aunque Claude Code se haya iniciado sin ccam) ni el de una cuenta importada, y deja los inicios de sesión del Llavero en manos de Claude Code. Una renovación rechazada muestra las cifras guardadas y el motivo (`token not renewed: …`).
- El endpoint de uso no está documentado públicamente y puede cambiar. Si cambia, seguirás viendo las cifras guardadas, y `ccam doctor` informará del cambio de formato.
- Sin cifras guardadas y sin respuesta, la línea de la cuenta muestra `lookup failed:` y el motivo, por ejemplo `no saved usage` con `--source cache`.
- Los archivos de caché solo contienen porcentajes y horas de restablecimiento, nunca tokens.

## Páginas relacionadas

- [Cómo elige ccam una cuenta](/docs/account-selection)
- [Continuar al llegar al límite](/features/next)
- [Cambio automático de cuenta](/features/auto-switch)
- [Qué hacer cuando Claude Code llega al límite de uso](/guides/usage-limit-workflow)
- [Referencia de comandos](/docs/commands)
