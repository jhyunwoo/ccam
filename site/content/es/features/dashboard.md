---
title: "El panel"
description: "En una terminal, ccam abre un panel a pantalla completa con cuentas, grupos, reglas de carpeta, extensiones y comprobaciones; cada cambio muestra antes su plan."
updated: 2026-12-30
order: 10
translation: machine
sourceHash: "a910039104e5"
---

Si la entrada y la salida estándar son una terminal, `ccam` sin argumentos abre un panel a pantalla completa; si no, imprime `ccam list`. El panel muestra todas las cuentas con su uso y sus grupos, y hace lo mismo que los comandos: iniciar Claude Code, agregar cuentas, iniciar sesión, cambiar grupos, definir reglas de carpeta, listar sesiones en segundo plano, comprobar y reparar. Al iniciar una cuenta o abrir una sesión en segundo plano, el panel se cierra; al agregar una cuenta o iniciar sesión, te cede la terminal un momento y después vuelve.

```console
 ccam v0.14.0 · 3 accounts · 2 groups               ✔ default · ▸ this folder · • running

 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Your Claude accounts and their usage limits; enter launches the selected one.

 All accounts (2 of 3)  5-hour ████░░░░  48%   Weekly ██████░░  70%   Fable ████░░░░  49%
    # Account       5-hour        Weekly        Fable         Last  Groups
   1. personal ✔  ↻  72% 1h 40m    41% 3d 6h     88% 3d 6h    -     default
 ❯ 2. work      ▸•   25% 4h 12m   100% 22m       10% 5d 2h    -     default team
   3. side          ✘ not logged in                           -     no group

 enter to launch · n for most room · r to refresh · a to add · ? for shortcuts
```

La línea que hay debajo de los nombres de las pestañas explica en una frase para qué sirve la pestaña actual. En una terminal más ancha, la pestaña Accounts muestra también el correo electrónico de cada cuenta. En una terminal de unas 92 columnas o más, el final de la línea de pestañas indica en todas las pestañas si [`auto_switch`](/features/auto-switch) está activado (Linux y macOS; Windows lo ignora); la [pestaña Settings](#the-settings-tab) lo activa o desactiva. Cuando lo está, la pestaña Health indica lo que todavía le falta: Claude Code 2.1.214 o posterior, y el plugin de ccam activado en todas las cuentas que inician sesión con una suscripción de Claude. Mientras las [prioridades](/docs/account-selection#priority) están activadas, la línea de pestañas también muestra `priority on` donde hay espacio, y la pestaña Accounts añade una columna `Prio` (`-` si no hay ninguna). Cuando las cuentas se eligen con una [estrategia](/docs/account-selection#choosing-by-usage) distinta de la predeterminada, la línea de pestañas la nombra donde hay espacio: `by weekly reset`, `by 5-hour reset` o `by balance`. Una terminal estrecha quita primero `priority on` y después la estrategia.

Cada vez que se abre, el panel le pregunta a GitHub en segundo plano si hay una versión más reciente de ccam. La primera pantalla nunca espera esa respuesta y, si no tienes conexión, no se muestra nada. Si hay una versión nueva, una línea bajo el título la recomienda:

```console
 ● ccam 0.10.2 is available (you have 0.10.1) · press U to update
```

`U` pregunta antes y luego actualiza igual que [`ccam update`](/features/update): comprueba la versión con sus sumas de verificación SHA-256 y reemplaza ccam en un solo paso. El panel que tienes abierto sigue siendo la versión anterior, así que sal y vuelve a ejecutar `ccam`. Si la actualización no se puede hacer desde aquí, por ejemplo porque ccam se instaló con el paquete `.deb`, el panel muestra el mismo consejo que `ccam update` y sigue ofreciendo la versión nueva.

La primera pantalla se dibuja solo con `config.toml`, en bastante menos de 100 ms, y el uso va apareciendo a medida que responde cada cuenta. Cada límite tiene su columna: la ventana de 5 horas, la ventana semanal de todos los modelos y la ventana semanal propia de Fable; `-` indica que la cuenta no tiene esa ventana. Cada columna muestra el porcentaje usado y el tiempo que falta para que la ventana se restablezca (`1h 40m`, `3d 6h`), un tiempo que va bajando mientras el panel sigue abierto; en una terminal de unas 94 columnas o más, aparece además una barra delante del porcentaje. El porcentaje se vuelve amarillo al 80 % y rojo al 100 %. `↻` señala una cuenta que guarda un restablecimiento de límite sin usar, que puedes aprovechar con `/limit-reset` en Claude Code. ccam solo lo sabe por lo que Claude Code guardó en la carpeta de la cuenta la última vez que se ejecutó allí, dentro de los últimos tres días; por eso una cuenta sin la marca puede tener uno igualmente, y el panel no puede saber cuántos. Si una consulta falla, los valores en caché se muestran atenuados. Una ventana que Claude Code informó como llena muestra 100 % hasta que se restablece.

Una cuenta cuyo token de acceso venció, como ocurre tras unas horas sin uso, muestra primero sus valores en caché atenuados; entretanto ccam renueva el token, como hace [`ccam usage --refresh`](/features/usage#expired-logins), y luego muestra los valores actuales. Si no se pudo renovar el token, los valores siguen atenuados, o aparece un tenue `⚠ token expired` si no hay ninguno. Fuera del Llavero de macOS, por ejemplo, ccam no renueva el inicio de sesión de una cuenta en ejecución. Cuando la carpeta de otra cuenta tiene el mismo inicio de sesión, ccam lo renueva solo cuando pulsas `r`, porque la renovación cierra la sesión de la otra cuenta. `⚠ login expired` significa que la cuenta necesita `ccam login`.

Con dos o más cuentas, la línea que hay sobre la tabla muestra cuánto se ha usado de los límites de todas las cuentas: para cada ventana, el porcentaje medio de las cuentas que la informan, y una cuenta en su límite cuenta como 100 %. `All accounts (2 of 3)` significa que una cuenta no tiene datos (aún se está cargando, tiene la sesión cerrada o usa una clave de API); Fable cuenta solo las cuentas que tienen una ventana de Fable. En una terminal de menos de unas 75 columnas, esta línea muestra los porcentajes sin barras, y por debajo de unas 62 columnas empieza con `All (2 of 3)`. Cuando las cuentas no caben todas en la pantalla, esta línea y los encabezados de las columnas se quedan sobre ellas, y `↑ 2 more` y `↓ 1 more` cuentan las cuentas que quedan fuera de la vista.

## Pestañas

| Pestaña | Qué muestra | Teclas |
| --- | --- | --- |
| Accounts | número, nombre, correo electrónico, uso de 5 horas, semanal y de Fable con el tiempo hasta cada restablecimiento, último uso y grupos; `✔` la cuenta predeterminada, `▸` la cuenta de esta carpeta, `•` en ejecución (también cuando Claude Code se inició sin ccam: `claude` a secas, un IDE, las sesiones en segundo plano y su daemon), `↻` tiene un restablecimiento de límite sin usar | más abajo |
| Agents | lo que lista [`ccam agents`](/features/agents): las sesiones en segundo plano y las sesiones abiertas de todas las cuentas, con su estado, su carpeta y la hora de inicio (más abajo) | `enter` abrir (como `ccam attach`), `x` detener, `r` recargar |
| Tokens | los tokens enviados y recibidos por hora o por día, de todas las cuentas o de una, en un gráfico y una tabla (más abajo) | `d` horas o días, `a` la cuenta siguiente, `↑`/`↓` mover, `r` contar de nuevo |
| Groups | cada grupo, lo que comparte y sus cuentas, y las cuentas que no están en ningún grupo | `enter` editar, `n` nuevo, `e` renombrar, `x` quitar |
| Folders | las reglas de [`ccam folder`](/features/folder) y la que rige aquí, aunque hayas llegado a la carpeta por un enlace simbólico (las reglas nuevas se guardan con los enlaces resueltos) | `n` usar una cuenta aquí, `enter` cambiar, `x` quitar |
| Extensions | lo que muestra [`ccam ext`](/features/ext): cada extensión una sola vez con los grupos de los que viene, `off:` con las cuentas en las que un plugin no está activado, los servidores propios de la cuenta que solo valen para esta carpeta, `This folder's project` y los problemas que no son de ninguna cuenta | `r` recargar |
| Sign-ins | los servidores MCP en los que cada cuenta aún tiene que iniciar sesión, con un enlace de inicio de sesión y su estado (más abajo) | `enter` abrir el enlace, `o` abrir todos los enlaces en espera, `p` pegar la URL de redirección, `x` omitir, `r` volver a comprobar |
| Health | lo que informa [`ccam doctor`](/features/doctor), en un recuadro por cuenta (más abajo) | `f` reparar el recuadro seleccionado, `F` reparar todo (`doctor --fix`), `↑`/`↓` pasar de un recuadro a otro |
| Settings | si las [prioridades](/docs/account-selection#priority) están activadas, cómo se [eligen las cuentas por uso](/docs/account-selection#choosing-by-usage) y si [`auto_switch`](/features/auto-switch) está activado (más abajo) | `↑`/`↓` mover, `enter` activar o desactivar, o elegir |

Con `←`/`→` o `Tab` cambias de pestaña, y `?` muestra las teclas de la pestaña actual. `r` actualiza el uso sin pasar por la caché corta, renueva los tokens de acceso vencidos y vuelve a cargar las pestañas Agents, Tokens, Extensions, Sign-ins y Health. `q` o `Esc` cierran el panel. Si ya se envió una renovación, el panel espera a que termine antes de cerrarse o de iniciar una cuenta: puede que el servidor ya haya reemplazado el token de actualización, y solo su respuesta trae el inicio de sesión vigente.

## Teclas de la pestaña Accounts

| Tecla | Qué hace |
| --- | --- |
| `Enter` | Inicia Claude Code con la cuenta seleccionada |
| `1`–`9` | Va a la cuenta con ese número; para la 12, escribe `1` `2` rápido. Solo `Enter` la inicia |
| `↑`/`↓`, `k`/`j` | Mueve la selección |
| `n` | Inicia la cuenta que elegiría [`ccam next --auto`](/features/next) ([cómo elige](/docs/account-selection#choosing-by-usage)) |
| `o` | Inicia con opciones: `--continue`, `--resume`, otros argumentos o una ejecución de prueba |
| `u` | Detalles del uso: las ventanas de 5 horas, semanal y por modelo con sus restablecimientos, si la cuenta tiene un restablecimiento de límite sin usar y de dónde salen las cifras |
| `a` | Agrega una cuenta (con el asistente que se describe más abajo) |
| `l` | Vuelve a iniciar sesión |
| `s` | Elige los grupos de la cuenta |
| `d` | La convierte en la cuenta predeterminada |
| `f` | La usa en la carpeta actual |
| `e` | Le cambia el nombre |
| `c` | Define o quita su comando de atajo |
| `p` | Define su [prioridad](/docs/account-selection#priority): 1 o más, se usa primero el número más bajo; vacío para ninguna. Las prioridades solo cuentan mientras están activadas en la [pestaña Settings](#the-settings-tab) |
| `x` | La quita (pregunta antes, con No seleccionado) |

## La pestaña Health

Al abrirla, la pestaña Health ejecuta las comprobaciones de [`ccam doctor`](/features/doctor) y dibuja la misma vista: una primera línea con una marca por cuenta y, debajo, un recuadro por cuenta. Cada fila de un recuadro corresponde a un área comprobada (primero `Folder`, `Login` y `Share links`) y lleva su marca: `✔` correcto, `ℹ` información, `⚠` advertencia o `✘` error. Así ves enseguida qué cuenta tiene un problema y dónde. Los resultados que no son de ninguna cuenta van en un recuadro `General`.

```console
 ✘ personal   ⚠ work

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

 4 problems; f repairs the selected box, F all of them (ccam doctor --fix).
```

Con `↑`/`↓` pasas de un recuadro a otro, y el seleccionado tiene el borde del color de acento. `f` repara solo el recuadro seleccionado, como lo haría `ccam doctor --fix`: en el recuadro de una cuenta, repara solo esa cuenta, y en el recuadro `General`, los resultados que no son de ninguna cuenta (rutas de plugins y atajos); las demás cuentas solo se vuelven a comprobar. Antes de reparar, pregunta (``Like `ccam doctor --fix`: missing links and group folders are made, and a real file where a link belongs is backed up first; where the group has its own copy, the account then sees the group's. Nothing is lost.``), y un recuadro sin nada que reparar solo dice `nothing to repair in <name>`. `F` lo repara todo de una vez, como `ccam doctor --fix`, y `r` vuelve a comprobar.

## La pestaña Agents

La pestaña Agents muestra lo mismo que imprime [`ccam agents`](/features/agents): las sesiones en segundo plano y las sesiones abiertas de todas las cuentas, cada una con la cuenta a la que pertenece. Consulta a la vez el Claude Code de cada cuenta (`claude agents --json`, con un tiempo de espera de 15 segundos cada uno) la primera vez que abres la pestaña, al pulsar `r`, después de detener una sesión y después de un cambio en la configuración. Hasta que todas responden, muestra `Asking every account's Claude Code for its sessions…`.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Background agents and open sessions of every account; enter attaches to one.

    Account   ID        Name   State          Folder      Started
 ❯  work      -         -      open (busy)    ~/code/web  now
    personal  49ec0028  probe  blocked, idle  ~/code/app  12m

 ✘ lab: could not list its sessions: exit status 1 'claude agents --json' is
   not available in this environment.

 enter to attach · x to stop · r to reload · ? for shortcuts
```

`State` es el estado de una sesión en segundo plano y lo que está haciendo su proceso, o `open` si es una sesión interactiva, igual que en `ccam agents`. Si no se puede consultar una cuenta, una línea `✘` debajo de la lista muestra lo que respondió Claude Code; es lo que pasa arriba con `lab`, que tiene desactivada la vista de agentes. Las sesiones en segundo plano terminadas no aparecen (`ccam agents --all` las lista), y si todas las cuentas respondieron y ninguna tiene sesiones, la pestaña dice ``No sessions. Start one in the background with `ccam <account> --bg "…"`.`` En una terminal estrecha, la pestaña quita primero `Started`, luego `Name` y luego `Folder`, y recorta por la izquierda las rutas de carpeta largas.

`Enter` sobre una sesión en segundo plano cierra el panel y abre la sesión en esta terminal con su cuenta, como hace `ccam attach <id>`. El panel ya no vuelve (en Claude Code, `←` lleva a su vista de agentes y `Ctrl+Z` al shell). Una sesión abierta no tiene ID, así que `Enter` y `x` solo te avisan de que hace falta una sesión en segundo plano. `x` pregunta antes, con `No, keep it` seleccionado: ``It runs as personal. Like `ccam personal stop 49ec0028`, Claude Code stops it and keeps its conversation, which `ccam attach 49ec0028` opens again.`` Si respondes que sí, ccam ejecuta `claude stop <id>` con esa cuenta, muestra ``49ec0028 (personal) stopped; `ccam attach 49ec0028` opens it again`` o el motivo por el que no pudo, y vuelve a leer la lista.

## La pestaña Tokens

La pestaña Tokens muestra cuántos tokens usaron las cuentas en cada hora y cuánto costaron a precios de la API, para que veas cuándo se trabajó y cómo cambia a lo largo de los días. Cuenta las mismas solicitudes que [`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens), a partir de las conversaciones de esta computadora: ni claude.ai ni las mismas cuentas en otra computadora.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Tokens sent and received per hour on this computer; cost at API list prices.

 Tokens per hour · all accounts · 24h 1.0B ($1,046) · 7d 6.7B ($5,180) · counted at 14:30

 246.5M │          █
        │          █▂                 ▂     ▆                                             ▁
        │    ▁▆    ██                 █▂  ▁ █                  ▄ ▁▅▅ ▂                   ▄█
        │    ███ ▄▅██▆   ▇            ██ ▇████               ▁▂█ ███▄█   ▁           ▃▅▁ ██
        │   ▂███▅█████▄ ▅█▇         ▃▇██▅█████▅ ▆▇█         ▃███▆█████▅ ▇█▅         ▄███▇██
      0 └─────────────────────────────────────────────────────────────────────────────────▲
                12:00       12-27       12:00       12-28       12:00       12-29

    Hour          Tokens       Cost     Sent  Received  From cache  Requests
 ❯  12-29 14:00   155.2M    $181.06   154.4M    878.4k         89%       460
    12-29 13:00   122.3M    $161.37   121.6M    683.2k         87%       362
    12-29 12:00    41.1M     $94.98    40.9M    195.2k         74%       120
   ↓ 141 more

 d for days · a for one account · r to count again · ? for shortcuts
```

La hora más reciente está a la derecha del gráfico y arriba de la tabla, y `▲` marca la seleccionada. `Tokens` es `Sent` más `Received`. `Cost` es lo que cuestan en dólares estadounidenses a los precios de lista de la API de Claude, una estimación para comparar: una suscripción no se factura según ese importe. `Sent` es todo lo que lleva una solicitud: la entrada nueva, lo que se lee de la caché de prompts y lo que se escribe en ella; `From cache` es la parte que se leyó de la caché. `d` alterna entre horas (los últimos 30 días) y días, y `a` pasa de todas las cuentas a cada cuenta que tiene tokens. `?` representa las solicitudes cuya cuenta no se puede saber y las cuentas quitadas. En una terminal de menos de 22 filas, la tabla se muestra sin el gráfico.

Claude Code borra las conversaciones antiguas, a los 30 días salvo que `cleanupPeriodDays` indique otra cosa, así que ccam guarda las cifras de cada hora en `~/.local/state/ccam/token-hours.json`: horas, nombres de cuentas, recuentos y costes, nunca el texto de un prompt ni de una respuesta. La primera vez que abres la pestaña, ccam lee los últimos 30 días, lo que puede tardar unos segundos; después, solo lo que llegó desde entonces. Cuenta cuando abres la pestaña y con `r`, y no se ejecuta nada en segundo plano, así que abre la pestaña al menos una vez cada 30 días para no dejar huecos.

## La pestaña Sign-ins

Cada cuenta guarda sus propios inicios de sesión en servidores MCP, así que un servidor que cargan cinco cuentas necesita cinco inicios de sesión. La pestaña Sign-ins los reúne todos en una sola pantalla y los inicia por ti. Al abrir la pestaña y al pulsar `r`, ccam ejecuta `claude mcp list` con todas las cuentas a la vez en la carpeta actual, con un tiempo de espera de 60 segundos cada una, y se queda con los servidores que aparecen como `Needs authentication`: los servidores propios de la cuenta, los servidores de proyecto aprobados de la carpeta, los servidores de plugins y los conectores de claude.ai. Los servidores que una cuenta recibe solo de un grupo con el valor predeterminado `mcp_strategy = "flag"` no aparecen, porque ccam se los pasa a Claude Code solo al iniciar una sesión, y `claude mcp list` y `claude mcp login` no los ven. Los servidores de grupo copiados en el `.claude.json` de la cuenta, con `mcp_strategy = "sync"` o para Remote Control, sí aparecen ([el uso compartido de MCP](/features/mcp#how-it-works)).

Las filas aparecen bajo `Checking 3 accounts…` a medida que responde cada cuenta. Cuando todas han respondido, ccam ejecuta `claude mcp login <server> --no-browser` con la cuenta de cada fila, seis a la vez; las demás muestran `queued` hasta que se libera un hueco.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 MCP servers each account still has to sign in to; open the links to sign in.

 ❯  personal  linear                                                          ✓ signed in
    personal  plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 3:41
    side      linear                ✗ the login ended without storing a token
    work      claude.ai Gmail       https://claude.ai/api/organizations/x/m…  open link
              sign in to claude.ai as me@work.example first
    work      plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 4:11

 enter open link · o open all · p paste redirect URL · x skip · r check again
```

Cada enlace es un hipervínculo de terminal, que la mayoría de las terminales abren con Ctrl+clic o Cmd+clic. `Enter` abre el enlace seleccionado en el navegador, y `o` pregunta primero y luego abre todos los enlaces en espera; ccam nunca abre una pestaña del navegador por su cuenta. Claude Code espera cinco minutos al navegador, y el estado muestra la cuenta atrás de ese tiempo. Cuando se agota, ccam reinicia el inicio de sesión y la fila recibe un enlace nuevo, mientras el panel siga abierto.

Después de que apruebes en el navegador, la fila pasa a `✓ signed in`. ccam lo sabe por el token que guardó la cuenta, no por cómo terminó el inicio de sesión. Un inicio de sesión primero revoca el token que ya tenía el servidor, así que ccam solo lo inicia para un servidor del que la cuenta no tiene token, y lo vuelve a comprobar justo antes de lanzar cada uno; si no puede leer los inicios de sesión de la cuenta, la fila falla en su lugar. Un servidor para el que la cuenta ya tiene token antes de que ccam lance ningún inicio de sesión para él, como cuando la dirección del servidor ha cambiado desde que se guardó el token, no recibe enlace: su fila dice `has a token already; sign in again with /mcp in Claude Code`.

Una fila fallida muestra `✗` y una línea con el motivo. Tres tiempos de espera agotados seguidos, cada uno menos de dos minutos y medio después de empezar, también terminan la fila así. `x` omite un inicio de sesión hasta la siguiente comprobación, y `r` vuelve a comprobar todas las cuentas y reinicia las filas fallidas y omitidas.

Un conector de claude.ai va con la cuenta de Claude, así que las cuentas que son la misma cuenta de Claude comparten una sola fila de conector. Su enlace conecta la cuenta de claude.ai con la que el navegador tenga la sesión iniciada en ese momento, por eso la fila indica cuál usar (`sign in to claude.ai as me@work.example first`), y `o` deja fuera los enlaces de conectores: ábrelos uno a uno con `Enter`. ccam no puede ver cuándo termina el inicio de sesión de un conector. El estado cambia de `open link` a `opened` en cuanto `Enter` lo abre, la siguiente comprobación ya no muestra un conector con la sesión iniciada, y el conector funciona desde el siguiente inicio de Claude Code.

En una máquina a la que accedes por SSH, el navegador se ejecuta en otra computadora. Después de aprobar, va a una dirección `http://localhost:…/callback?code=…&state=…` que no carga, y la pestaña dice `On a remote machine, press p and paste the address from the browser after approving.` `p` toma esa dirección y se la pasa al inicio de sesión en espera. ccam comprueba primero que la dirección corresponde al enlace actual de la fila seleccionada, y rechaza una de otra fila o de un enlace vencido con `this redirect URL belongs to another sign-in or an expired link`. Un conector no tiene dirección que pegar.

Los inicios de sesión siguen en marcha mientras miras otras pestañas. Se detienen cuando se cierra el panel, también cuando cede la terminal para agregar una cuenta o iniciar sesión. Una cuenta que no se pudo comprobar recibe una línea bajo la lista, como `could not check: claude mcp list did not finish within 1m0s`. Cuando nada necesita un inicio de sesión, la pestaña dice `Every account is signed in to every MCP server it loads.`

## La pestaña Settings

La pestaña Settings reúne las decisiones que valen para todas las cuentas, no para una sola. Con `↑`/`↓` pasas de una fila a otra (son seis) y `Enter` cambia la fila que está bajo el cursor. Cada cambio se guarda de inmediato en `config.toml`, y la línea de estado dice qué cambió.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 How ccam chooses accounts and what it does at a usage limit.

 Priority
 ❯ [✔] Use priorities        lowest priority number first (p on Accounts)

 Choose accounts by
   (●) Most room now         the least 5-hour use, then weekly
   ( ) Weekly reset soonest  waste no weekly quota
   ( ) 5-hour reset soonest  waste no 5-hour quota
   ( ) Even weekly use       the most weekly quota left per day

 At a usage limit
   [ ] auto_switch           move a session to another account with room

 enter to change · ↑/↓ to move · ? for shortcuts
```

- `Use priorities` activa o desactiva `use_priority`. El número de una cuenta se define con `p` en la pestaña Accounts, y los números solo cuentan mientras este ajuste está activado ([Prioridad](/docs/account-selection#priority)). La línea de estado dice `priority is on: the lowest number with room goes first` o `priority is off: accounts are chosen by usage alone`.
- Las cuatro filas bajo `Choose accounts by` son las [estrategias](/docs/account-selection#choosing-by-usage), y la que está marcada es la que se usa. `Enter` sobre otra fila la elige y la guarda como `auto_strategy`: `Most room now` es `headroom`, `Weekly reset soonest` es `expiring-weekly`, `5-hour reset soonest` es `expiring` y `Even weekly use` es `balance`. Como `headroom` es el valor predeterminado, elegir `Most room now` quita `auto_strategy` del archivo. La línea de estado dice, por ejemplo, `accounts are now chosen by weekly reset soonest (expiring-weekly)`. `Enter` sobre la fila marcada no escribe nada. Cuando `config.toml` contiene un valor de `auto_strategy` que ccam no conoce, no se marca ninguna fila, y elegir cualquiera lo reemplaza.
- `auto_switch` activa o desactiva el ajuste del mismo nombre (Linux y macOS). `Enter` lo desactiva de inmediato. Activarlo pregunta antes, porque mueve tus sesiones entre cuentas, y decidir si eso se ajusta a los términos de Anthropic te corresponde a ti ([detalles](/features/auto-switch#anthropic-s-terms)). Se aplica a las sesiones que se inicien a partir de ese momento. Windows ignora el ajuste: la fila aparece atenuada y dice `ignored on Windows`, y `Enter` lo indica y no guarda nada.

## Cambiar grupos

En la pestaña Groups, `Enter` abre el editor: los elementos a la izquierda y las cuentas a la derecha; `Tab` cambia de lado y `Space` marca o desmarca. Un elemento que alguna de las cuentas ya recibe de otro grupo aparece en gris junto con el motivo, igual que una cuenta que recibiría un elemento dos veces, porque cada elemento solo puede venir de un grupo. `Enter` muestra el plan:

```console
 ──────────────────────────────────────────────────────────────────────────────
  Groups of side

  ● side  +history (group team)
    ⎿  link     projects, history.jsonl: profiles/side → groups/team

  Do you want to apply this plan?
  ❯ 1. Yes
    2. No
```

Si un archivo es distinto de la copia del grupo, ccam pregunta primero qué hacer (conservar la del grupo, usar la tuya o combinarlas). Después, el cambio se ejecuta en segundo plano con el mismo código que [`ccam group`](/features/share): primero se guarda la configuración, luego se mueven por orden los datos de cada cuenta, y los originales van a `.ccam-backup/`. Una cuenta que deja de compartir los servidores MCP conserva los del grupo en su `.claude.json`.

Un cambio que movería los datos de una cuenta en ejecución se rechaza con el nombre de esa cuenta, aunque se haya iniciado mientras el plan estaba abierto. También se rechaza un plan que quedó desactualizado porque otro proceso de ccam cambió los grupos, con `the groups changed while this plan waited; nothing was moved, make the change again`. Mientras otro proceso de ccam está cambiando los grupos, un cambio nuevo, un cambio de nombre o una eliminación muestran `another ccam process is changing the groups right now`; si un cambio anterior se quedó a medias, esas acciones esperan a que `F` en la pestaña Health (o `ccam doctor --fix`) lo termine.

## Agregar una cuenta

`a` abre el mismo asistente que usa `ccam add` en una terminal:

1. El nombre de la cuenta.
2. Cómo inicia sesión: con una suscripción de Claude ahora (en el navegador), con una [clave de API](/features/api) o con una suscripción de Claude más adelante.
3. Si es una clave de API: de dónde la lee ccam en cada inicio (`env:NAME` o `command:COMMAND`), el endpoint, cómo se envía la clave y el modelo.
4. Los grupos a los que se une, con `default` marcado (si todavía no hay grupos, qué compartirá el grupo `default`).
5. Un comando de atajo, si quieres uno.
6. Un resumen para confirmar.

`Esc` retrocede un paso y, en el primero, cierra el asistente.

## Quitar una cuenta

`x` pregunta antes de hacer nada, con No seleccionado, y explica qué supone quitar la cuenta: `It is logged out first (its login is revoked), then its folder goes to ccam's trash; the groups' shared files stay.` Una cuenta con clave de API no tiene inicio de sesión que revocar, y si otra cuenta usa el mismo inicio de sesión, no se cierra la sesión. Una cuenta importada conserva su carpeta: `It was imported, so its folder /home/me/.claude stays where it is: it leaves its groups first and keeps a copy of what they share, then ccam forgets it.`

## Colores

Los colores siguen los roles de la interfaz de terminal de Claude Code, así que ccam no desentona a su lado; cada grupo recibe un color derivado de su nombre. ccam le pregunta a la terminal qué fondo tiene y elige un tema claro u oscuro. Si prefieres fijarlo tú, hazlo al principio de `config.toml`, antes del primer `[[group]]`, `[[profile]]` o `[[folder]]`:

```toml
theme = 'dark'   # auto (default), dark, light, dark-daltonized, light-daltonized, dark-ansi, light-ansi
```

Los temas `-daltonized` están pensados para el daltonismo rojo-verde, y los temas `-ansi` usan los 16 colores propios de la terminal. `NO_COLOR` desactiva los colores.

## Copiar lo que ganó ~/.claude

Algunas herramientas instalan sus skills, plugins, hooks o servidores MCP en `~/.claude` y `~/.claude.json`, donde `claude` a secas los lee pero las cuentas de ccam no. Cada vez que se abre el panel, ccam compara en segundo plano esos archivos con lo que vio la última vez. Cuando algo nuevo llegaría a las cuentas, pregunta una sola vez, cuando no hay otro diálogo abierto:

```console
 ──────────────────────────────────────────────────────────────────────────────
  ~/.claude changed

  Since ccam last looked, ~/.claude gained:
    skills/        new: find-skills, review
    settings.json  adds hooks.SessionStart
    MCP servers    new: linear
  Copy them into every account (personal, work, side)?

  ❯ 1. Copy into every account
    2. No, skip these changes
```

- `1` los copia. Cada elemento va al grupo que lo comparte, de modo que todos sus miembros lo reciben una sola vez, y a la carpeta de cada cuenta que no obtiene ese elemento de ningún grupo. La línea de estado indica qué cuentas lo recibieron.
- `2` anota lo que contiene ahora `~/.claude` y no copia nada: `skipped; ccam asks again when ~/.claude changes`.
- `Esc` cierra el diálogo y no anota nada, así que el siguiente panel vuelve a preguntar.

La primera vez, ccam aún no tiene ningún registro, así que el diálogo se titula `Copy from ~/.claude` y enumera lo que `~/.claude` tiene y las cuentas no. Si no cambiaría nada, el panel no pregunta nada.

Qué copia: `settings.json`, `keybindings.json`, `CLAUDE.md`, las carpetas `agents`, `commands`, `skills`, `plugins`, `output-styles` y `rules`, y los servidores MCP de usuario de `~/.claude.json`: los elementos que un [grupo](/features/share) puede compartir, sin el historial de conversaciones. No borra lo que se quitó de `~/.claude`, y deja fuera `hooks/`, `skills/synced/` y los tokens de inicio de sesión.

- Un archivo que una cuenta modificó se queda como está. ccam reemplaza un archivo solo mientras la copia de la cuenta siga siendo la que ccam vio por última vez en `~/.claude`; de lo contrario, la línea de estado termina con `1 file differs in the accounts and stays as it is`. `settings.json` y `keybindings.json` se fusionan en su lugar: se agregan las claves nuevas y prevalecen los valores propios de la cuenta. Las rutas de los registros de plugins apuntan a la carpeta del grupo o de la cuenta.
- Un marketplace de plugins (`plugins/marketplaces/<name>`) es una sola copia de trabajo, así que ccam lo actualiza entero o no lo actualiza: solo mientras la cuenta conserve todo él tal como ccam lo vio por última vez en `~/.claude`. Si la cuenta modificó alguno de sus archivos, todo el marketplace se queda como lo tiene la cuenta; si a la cuenta le falta un marketplace que ccam vio antes, no se copia nada de él. Un marketplace nuevo en `~/.claude` llega a todas las cuentas.
- Un archivo que se reemplaza o se fusiona se copia antes a `.ccam-backup/<time>/`, en la carpeta de ese grupo o de esa cuenta.
- El `.claude.json` de una cuenta en ejecución no se escribe mientras Claude Code también pueda escribirlo: sus servidores MCP esperan, la línea de estado dice `MCP servers wait until no session runs in side` y el siguiente panel que se abra después de que termine la sesión vuelve a preguntar.
- `~/.claude` y `~/.claude.json` solo se leen. ccam guarda su registro en `~/.local/state/ccam/claude-home.json`.

## Seguridad y casos límite

- El panel llama a las mismas funciones que los comandos, así que rigen las mismas reglas: un plan antes de mover datos, rechazo para las cuentas en ejecución, copias de seguridad y tokens de inicio de sesión que nunca salen de su cuenta.
- El panel no tiene ejecución de prueba: `ccam --dry-run` sin nombre imprime cómo se iniciaría la cuenta de esta carpeta, y `o` sobre una cuenta ofrece una ejecución de prueba de ese inicio concreto.
- La terminal se restaura antes de que arranque Claude Code o se abra el inicio de sesión.
- Si la pantalla es demasiado pequeña para un diálogo, primero desaparecen las filas de la pestaña; las líneas se cortan con `…` en vez de pasar a la siguiente. En una pantalla baja, después se quitan las líneas en blanco y la descripción de la pestaña, para que la línea de ayuda de teclas siga a la vista. Con menos de 40 columnas u 8 filas, el panel solo muestra `Too small: ccam needs 40x8 (now 36x7)`.
- Si pulsas `Ctrl+C` mientras se aplica un cambio, una eliminación, una actualización o una reparación, el panel espera a que termine, y su línea de estado dice `ccam quits when it is done.`
- Después de que `U` actualice ccam, el aviso de la versión nueva no reaparece cuando el panel vuelve de agregar una cuenta o de un inicio de sesión.

## Páginas relacionadas

- [Compartir entre cuentas](/features/share)
- [Cambiar de cuenta](/features/launch)
- [Agregar cuentas](/features/accounts)
- [Uso de todas las cuentas](/features/usage)
