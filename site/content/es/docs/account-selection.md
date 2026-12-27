---
title: "Cómo elige ccam una cuenta"
description: "Si no nombras ninguna cuenta, ccam elige una por carpeta, por turnos o por uso. Así deciden ccam next, --fallback, ccam pick, ccam agent y auto_switch."
updated: 2026-12-27
order: 4
translation: machine
sourceHash: "c9b799d5ac8f"
---

Cuando nombras una cuenta, como en `ccam work` o con un atajo como `ccwork`, ccam inicia esa cuenta. En cualquier otro inicio, ccam la elige por ti con una de tres reglas: la carpeta en la que estás, ir por turnos o cuánto ha usado cada cuenta de sus límites. Esta página explica las tres reglas, qué regla usa cada comando, qué prioridades puedes dar a las cuentas y qué cuentas no se eligen nunca.

## Qué comandos eligen por ti

| Comando | Cómo elige | Otras organizaciones |
| --- | --- | --- |
| `ccam -p "…"`, `ccam run`, `ccam --dry-run` | La cuenta de la carpeta o, si no la hay, la predeterminada ([más abajo](#starting-without-an-account-name)) | No hay elección: la cuenta ya está fijada |
| `ccam next` | La cuenta que va después de la última que usaste ([por turnos](#taking-turns)) | Sí; con `--continue`, solo con `cross_org = true` |
| `ccam next --auto`, la tecla `n` del panel | La cuenta con más margen ([por uso](#choosing-by-usage)) | Solo con `--cross-org` o `cross_org = true` |
| `ccam --fallback` | La cuenta que nombras o la de la carpeta; al llegar a su límite, la siguiente por uso ([detalles](/features/next#run-again-at-the-limit)) | Solo con `cross_org = true` |
| `ccam pick` | Por uso, y los workers que se inician a la vez reciben cuentas distintas ([detalles](#spreading-parallel-work)) | Solo con `--cross-org` o `cross_org = true` |
| `ccam agent` | Por uso, nunca la cuenta que lo llama, salvo con `--pane` ([En herdr](/features/agent#in-herdr)) | Solo con `--cross-org` o `cross_org = true` |
| [`auto_switch`](/features/auto-switch) | Por uso, con más condiciones ([detalles](#when-auto-switch-chooses)) | Nunca |
| `/ccam:switch` con `relay = true` | La cuenta que nombras o, si no nombras ninguna, por uso | Te pregunta antes |

**Asientos de Team y Enterprise.** Las elecciones automáticas (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, la tecla `n` del panel y, si lo activas, [`auto_switch`](/features/auto-switch)) también cambian entre asientos de una misma organización de Claude Team o Enterprise, lo que puede infringir los términos de Anthropic. Lee las [preguntas frecuentes](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) y consúltalo con tu organización y con Anthropic antes de confiar en ellas.

## Iniciar sin nombre de cuenta

Un inicio sin nombre de cuenta usa:

1. la cuenta asignada con [`ccam folder`](/features/folder) a la carpeta en la que estás o, si no la hay, a la carpeta superior más cercana;
2. si no hay ninguna, la cuenta predeterminada, que se elige con `ccam use`;
3. si no hay cuenta predeterminada, la cuenta con el número más bajo en `ccam list`.

Estos inicios no nombran ninguna cuenta: `ccam -p "…"` y cualquier otro inicio cuyo primer argumento sea una opción de Claude Code, `ccam run` y `ccam --dry-run` sin nada más, y el primer intento de `ccam --fallback -p "…"`. El panel (`ccam` sin argumentos) se abre con el cursor sobre esa cuenta.

`ccam next` no tiene en cuenta las carpetas. `ccam pick` solo usa la cuenta de la carpeta para saber en qué organización debe quedarse.

## Por turnos

`ccam next` a secas va por turnos, por orden de número. Cada inicio con ccam escribe su hora en `~/.local/state/ccam/last-used/<name>`, así que ccam sabe qué cuenta usaste por última vez. A partir de esa cuenta avanza por los números, pasa de la última a la primera y toma la primera cuenta que tenga la sesión iniciada:

<!-- motion:next-rotate -->

Como `work` fue la última cuenta iniciada, el recorrido empieza después de ella. `side` no tiene inicio de sesión y se omite, y se elige `lab`. Si `lab` tampoco tuviera la sesión iniciada, el recorrido habría dado la vuelta hasta `personal` (`% len` en el diagrama).

- Ir por turnos nunca devuelve la cuenta de la que partes. Si no hay otra cuenta con la sesión iniciada, se detiene con `no logged-in account other than <name>`.
- Como no mira el uso, puede caer en una cuenta que ya llegó a su límite. `--auto` lo evita.
- Con `--continue`, el recorrido empieza en la cuenta que tiene la conversación y se salta las cuentas de otra organización, salvo que `cross_org = true` ([más abajo](#staying-in-one-organization)).
- Una ejecución de prueba (`ccam --dry-run next`) no registra ningún inicio, así que no hace avanzar el turno.
- Con las [prioridades](#priority) activadas, el recorrido va primero por prioridad y, entre cuentas con la misma prioridad, por número.

## Elegir por uso

`ccam next --auto`, la tecla `n` del panel, `--fallback`, `ccam pick`, `ccam agent`, `auto_switch` y el relevo eligen la cuenta con más margen, es decir, la que tiene más disponible de sus límites. ccam consulta a la vez el uso de todas las candidatas, igual que [`ccam usage`](/features/usage), y juzga cada cuenta por su ventana de 5 horas y su ventana semanal. Cuando se nombra un modelo (`--model` para Claude Code, `ccam pick` o `ccam agent`), también se tiene en cuenta la ventana semanal propia de ese modelo (si el nombre contiene `opus`, `sonnet`, `haiku` o `fable`). El relevo y `auto_switch` tienen en cuenta el modelo con el que se ejecuta la conversación; en un `ccam next --continue --auto` que escribes tú, agrega el modelo después de `--` (`-- --model opus`) para que cuente.

ccam reparte las cuentas en tres niveles:

<!-- motion:next-auto -->

1. **Con margen**: todas sus ventanas están por debajo de `auto_max_usage` (100 de forma predeterminada). La estrategia elige entre estas cuentas.
2. **Por encima del tope**: por debajo del 100 %, pero en `auto_max_usage` o por encima. Solo se usan cuando ninguna cuenta tiene margen, y entonces elige la estrategia `headroom`. Cuando el trabajo se reparte entre las cuentas, una cuenta elegida hace un momento va la última, aunque eso suponga tomar una que supera `auto_max_usage` ([más abajo](#spreading-parallel-work)).
3. **Llenas**: una ventana al 100 % o un uso de 5 horas que ccam desconoce. No se eligen nunca, salvo por un detalle: `--fallback`, y `ccam agent` cuando sigue después de un límite, prueban en último lugar las cuentas cuyo uso se desconoce.

La estrategia se elige en la pestaña Settings del [panel](/features/dashboard), que la guarda como `auto_strategy` en `config.toml`; `--strategy` la reemplaza para un solo comando:

| Estrategia | Qué cuenta toma | Útil para |
| --- | --- | --- |
| `headroom` (predeterminada) | Entre las cuentas que están a 3 puntos o menos del uso de 5 horas más bajo, la que menos ha gastado de su semana. Una cuenta al 12 % gana a una al 10 % si ha gastado menos de su semana, pero una al 14 % no | Tener el mayor margen ahora mismo |
| `expiring` | La cuenta cuya ventana de 5 horas se restablece antes | Gastar la cuota de 5 horas antes de que se restablezca sin usarse |
| `expiring-weekly` | La cuenta cuya ventana semanal se restablece antes. Una cuenta cuyo restablecimiento semanal se desconoce va la última, y el uso de 5 horas desempata | Gastar la cuota semanal antes de que se restablezca sin usarse |
| `balance` | La cuenta con más cuota semanal restante por día hasta que se restablece su semana; cada sesión de ccam en ejecución cuenta en su contra | Repartir el gasto de las cuotas semanales por igual entre varias sesiones |

Las cifras siguen las reglas de `ccam usage`: las de hace menos de 60 segundos se reutilizan, y una cuenta que no responde, o cuyo token de acceso venció, se juzga por sus cifras guardadas. Una ventana guardada cuya hora de restablecimiento ya pasó cuenta como 0 %. Con la fuente predeterminada, `live`, la consulta de cada cuenta tiene 3 segundos y elegir nunca renueva un inicio de sesión; con `usage_source = "claude"`, es Claude Code quien consulta las cifras (hasta 20 segundos, o 50 si el token está a punto de vencer) y renueva el token al arrancar.

Una ventana en la que Claude Code rechazó una solicitud cuenta como 100 % hasta su restablecimiento, digan lo que digan las cifras, porque el [plugin de ccam](/docs/install#claude-code-plugin) registra el límite ([el registro de límite](/features/usage#the-limit-record)). Así, una cuenta que acaba de llegar a su límite no se vuelve a elegir antes de que se restablezca, aunque sus cifras guardadas sean antiguas. La ventana solo deja de contar como llena antes de tiempo si una consulta de uso hecha 5 minutos o más después del límite muestra margen en esa ventana, como ocurre tras un restablecimiento de límite (`/limit-reset` en Claude Code).

A diferencia de ir por turnos, `--auto` puede elegir la última cuenta que usaste si sigue siendo la que tiene más margen.

## Prioridad

Puedes indicar a ccam qué cuentas usar primero. Da a una cuenta una prioridad, un número entero de 1 o más: se usa primero el número más bajo. Las prioridades solo cuentan mientras `use_priority = true`, así que puedes desactivarlas sin perderlas. En el [panel](/features/dashboard), `p` en la pestaña Accounts define la prioridad de la cuenta seleccionada y `Use priorities` en la pestaña Settings activa y desactiva las prioridades; o edita `config.toml`:

```toml
use_priority = true

[[profile]]
name = "personal"
slot = 1
priority = 1   # used first

[[profile]]
name = "work"
slot = 2
priority = 2
```

- **Elegir por uso**: entre las cuentas con margen (por debajo del 100 %, con el uso de 5 horas conocido), solo se consideran las que tienen el número de prioridad más bajo. Una cuenta se usa hasta que se llena, incluso más allá de `auto_max_usage`; `auto_max_usage` y la estrategia eligen entonces entre las cuentas de la misma prioridad, como se explicó arriba. Cuando todas las cuentas del número más bajo están llenas, se usa el número siguiente.
- **Por turnos**: `ccam next` a secas recorre las cuentas por orden de prioridad y luego por número.
- Las cuentas sin prioridad van después de todas las que la tienen.
- Cuando la prioridad decidió la elección, el motivo lo dice: `priority 1; 60% of its 5 hours used, the least`.
- `--fallback` prueba al final, en el mismo orden, las cuentas cuyo uso se desconoce.
- El reparto del trabajo en paralelo sigue aplicándose: una cuenta elegida en los últimos 2 minutos va la última, sea cual sea su prioridad.

## Cuentas que nunca se eligen

`ccam next`, `--auto`, `--fallback`, `ccam pick`, `ccam agent` y `auto_switch` dejan fuera:

- las cuentas sin un inicio de sesión válido: las que nunca iniciaron sesión, las que la cerraron o las que tienen un inicio de sesión que venció del todo (`ccam login <name>` lo soluciona);
- las cuentas que sacaste con `ccam config set <name>.auto false` o con `t` en la pestaña Accounts del panel. `ccam <name>` las sigue iniciando, y `auto_switch` sigue moviendo sus propias sesiones a otra cuenta al llegar a un límite;
- las cuentas que usan una clave de API, incluidos los inicios de sesión de Console, porque no tienen límites de plan ([Cuentas con clave de API](/features/api));
- en las elecciones por uso, las cuentas al 100 % y las cuentas cuyo uso de 5 horas se desconoce (con la excepción que se indica más arriba para las cuentas llenas);
- las cuentas que usan un token de `claude setup-token`, salvo que permitas otras organizaciones, porque ccam no puede saber de quién es la suscripción del token ([Cuentas con setup-token](/features/api#setup-token-accounts));
- en `ccam agent`, la cuenta que lo llama, salvo con `--pane` ([En herdr](/features/agent#in-herdr)).

La tecla `n` del panel y la última línea de `ccam usage` miran solo las cifras de uso y no comprueban el inicio de sesión, así que pueden nombrar una cuenta cuyo inicio de sesión ha vencido. `ccam next --auto` se la salta.

## Quedarse en una organización

Las elecciones por uso, y `ccam next --continue`, se quedan entre cuentas del mismo tipo que la que dejas: asientos de la misma organización de Claude Team o Enterprise, o planes personales (Pro y Max). Así, el trabajo de una cuenta de empresa no sigue en una cuenta privada, ni al revés. La cuenta que dejas es la de la conversación con `--continue`, la última que usaste con `ccam next --auto`, la de la carpeta con `ccam pick`, la que hace la llamada con `ccam agent` y la que está bajo el cursor en el panel.

- ccam conoce la organización de cada cuenta por su `.claude.json` o, si ese archivo no la indica, por lo que registró `ccam login`. Una cuenta cuya organización ccam no puede determinar puede emparejarse con cualquier cuenta.
- Dos carpetas con la sesión iniciada en la misma cuenta de Claude comparten sus límites, por lo que una nunca sustituye a la otra, ni siquiera con `cross_org`.
- `--cross-org`, o `cross_org = true` en `config.toml`, permite que ccam elija también en otras organizaciones. `--fallback` y la tecla `n` del panel solo hacen caso de `cross_org = true`.
- `auto_switch` nunca sale de la organización, diga lo que diga `cross_org`.
- Después de `/ccam:switch`, un paso a otra organización siempre espera a que respondas que sí ([detalles](/features/next#inside-claude-code)).

Cuando esta regla no deja ninguna cuenta para una elección por uso, ccam lo indica: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.

## Repartir el trabajo en paralelo

El uso de un trabajo nuevo tarda un poco en reflejarse en las cifras, así que todos los workers que se inician a la vez verían la misma cuenta como la de más margen. `ccam pick` y `ccam agent` registran cada elección en `~/.local/state/ccam/picks/<name>` y ponen las cuentas elegidas en los últimos 2 minutos detrás de las demás. Por eso, los workers que se inician a la vez reciben cuentas distintas mientras haya suficientes cuentas con margen. Si todas las cuentas con margen se eligieron hace poco, los siguientes workers se reparten según el margen que le queda a cada cuenta, contando las elecciones recientes ([Cómo funciona](/features/pick#how-it-works)). `auto_switch` registra sus cambios de la misma forma.

Las elecciones se hacen de una en una, con un bloqueo (`~/.local/state/ccam/picks.lock`), de modo que dos scripts que arrancan a la vez ven la elección del otro. Una elección no reserva la cuenta; si un trabajo tiene que sobrevivir a un límite, dale `--fallback`. La estrategia `balance` también reparte las sesiones, porque cada sesión en ejecución cuenta en contra de su cuenta.

## Cuando elige auto_switch

[`auto_switch`](/features/auto-switch) elige por uso igual que `--auto` (`auto_max_usage`, `auto_strategy` y el modelo de la conversación), entre cuentas del mismo tipo que la que deja. Además, la cuenta debe:

- tener la sesión iniciada con un inicio de sesión que Claude Code pueda renovar;
- no tener la sesión iniciada en la misma cuenta de Claude;
- no usar una clave de API;
- tener un plan que ccam conozca;
- no tener activados los créditos de uso, hasta donde muestra la propia consulta de uso de ccam;
- haber confiado en esta carpeta en Claude Code;
- si la conversación se ejecuta con un agente, compartir los agentes de la cuenta que deja: sus carpetas `agents` y `plugins` y su `settings.json` tienen que ser exactamente los mismos (compartidos en un grupo) o faltar en las dos.

Una cuenta a la que otra sesión se haya movido en los últimos 2 minutos va detrás de las demás. La elección tiene que hacerse en unos 6 segundos; si las consultas de uso tardan más, la sesión se queda donde está. Con `usage_source = "claude"`, `auto_switch` decide solo con las cifras guardadas y, como entonces ccam no puede saber si los créditos de uso están activados, supone que no lo están.

## Cuando ninguna cuenta tiene margen

Si una elección por uso no encuentra nada, ccam sale con el código 75 (`EX_TEMPFAIL`), para que un script pueda distinguir un "inténtalo más tarde" de un fallo; ir por turnos, en cambio, se detiene con `no logged-in account other than <name>` y el código 1. ccam dice `no logged-in account to pick` si ninguna cuenta tiene la sesión iniciada, y `` no account with known usage and headroom (see `ccam usage`) `` si todas las cuentas están llenas o se desconoce su uso.

Con `--wait`, `ccam next --auto`, `ccam pick` y `ccam agent` esperan en lugar de salir. ccam espera hasta que se restablece la ventana de la primera cuenta llena (30 segundos después de la hora de restablecimiento, cuando la consulta de uso ya muestra la ventana nueva), imprime `ccam: no account has room; waiting until 15:10` y vuelve a elegir. Si ninguna cuenta indica cuándo se restablece, vuelve a mirar al cabo de 10 minutos. `--wait` sin valor espera hasta 5 horas, y `--wait=2h` fija el límite; el valor va después de `=`. Si no se libera nada a tiempo, ccam sale con 75. `--fallback` espera de la misma forma si pones `--wait` antes del nombre de la cuenta ([detalles](/features/next#run-again-at-the-limit)).

`auto_switch` nunca espera: si ninguna otra cuenta tiene margen, Claude Code gestiona el límite como siempre ([lo que verás](/features/auto-switch#when-nothing-moves)).

## Ajustes

Los ajustes que valen para todas las cuentas van al principio de `config.toml`, antes del primer `[[group]]`, `[[profile]]` o `[[folder]]`. Un ajuste que esté debajo de una de esas tablas pertenece a ella: ccam avisa de ello en cada inicio, y los comandos que guardan la configuración se niegan a hacerlo hasta que lo muevas. `ccam config set <setting> <value>` cambia un ajuste sin abrir el archivo.

```toml
# ~/.config/ccam/config.toml
auto_max_usage = 80        # keep 20% of each account for interactive work
auto_max_weekly = 97       # a line of its own for the weekly windows
auto_strategy = "expiring" # or "headroom" (the default), "expiring-weekly" or "balance"
cross_org = false          # true: --auto, pick and agent may choose in other organizations
use_priority = true        # each account's priority = N counts (lower first)
```

| Ajuste | Para un solo comando | Valor predeterminado |
| --- | --- | --- |
| `auto_max_usage` | `--max-usage <1-100>` | 100 |
| `auto_max_weekly` | ninguna | ninguno: `auto_max_usage` cuenta para todas las ventanas |
| `max_usage` de una cuenta | `--max-usage <1-100>` | ninguno: cuenta `auto_max_usage` |
| `auto` de una cuenta | ninguna | `true` |
| `auto_strategy` | `--strategy headroom\|expiring\|expiring-weekly\|balance` o la pestaña Settings del panel | `headroom` |
| `cross_org` | `--cross-org` | `false` |
| `use_priority` | ninguna | `false` |

## Páginas relacionadas

- [Continuar al llegar al límite](/features/next)
- [Cambio automático de cuenta](/features/auto-switch)
- [Uso de todas las cuentas](/features/usage)
- [Elegir una cuenta para scripts](/features/pick)
- [Subagentes en otras cuentas](/features/agent)
