---
title: "Cambio automático de cuenta"
description: "Con auto_switch activado, ccam mueve una sesión de Claude Code detenida por su límite de uso a otra de tus cuentas con margen y continúa allí la conversación."
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

Con `auto_switch = true` (Linux y macOS), ccam mueve una sesión a otra cuenta por sí mismo cuando Claude Code la detiene por un límite de uso, y la conversación sigue en esa cuenta sin que tengas que escribir ningún comando. Está desactivado de forma predeterminada, es experimental y activarlo puede infringir los términos de tu plan ([más abajo](#anthropic-s-terms)). Si no lo activas, cambias tú de cuenta con `ccam next --continue` o `/ccam:switch` ([Continuar al llegar al límite](/features/next)).

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**Asientos de Team y Enterprise.** En los asientos de Team y Enterprise, `auto_switch` mueve tu trabajo a otro asiento de la misma organización, lo que puede infringir los términos de Anthropic. Lee las [preguntas frecuentes](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) y consúltalo con tu organización y con Anthropic antes de confiar en esta función.

## Cómo activarlo

1. Activa el [plugin de ccam](/docs/install#claude-code-plugin) en todas las cuentas y usa Claude Code 2.1.214 o posterior, que le pasa el ID de su proceso al hook del plugin (`CLAUDE_PID`).
2. En el [panel](/features/dashboard), abre la pestaña Settings, selecciona `auto_switch`, pulsa `Enter` y confirma; o agrega tú mismo el ajuste al principio de `config.toml`, antes del primer `[[group]]`, `[[profile]]` o `[[folder]]`:

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. Inicia las sesiones nuevas desde ccam: con `ccam <name>`, un atajo o el panel. `auto_switch` activa el [relevo](/features/next#relay), así que ccam sigue ejecutándose junto a cada sesión interactiva en lugar de reemplazarse por Claude Code. Esto cuesta un proceso de ccam en espera por sesión.
4. Ejecuta `ccam doctor`. Mientras `auto_switch` está activado, avisa de las cuentas que no tienen el plugin de ccam y de las versiones de Claude Code anteriores a la 2.1.214, y, si la cuenta es un asiento, recuerda la regla de Anthropic sobre los asientos ([comprobaciones](/features/doctor)).

En Windows, el ajuste se ignora, y `ccam doctor` lo indica. Allí, con `relay = true`, `/ccam:switch` y `/exit` siguen moviendo una conversación a otra cuenta.

## Qué pasa al llegar a un límite

1. Claude Code detiene un turno por un límite de uso. El hook del plugin elige otra cuenta con margen y termina Claude Code.
2. ccam, que se ejecuta junto a la sesión, muestra una notificación de escritorio en las terminales que la admiten, como `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`
3. ccam imprime la primera línea del ejemplo de arriba y ejecuta `ccam next --continue` para esa sesión con la cuenta elegida. Ese comando imprime las otras dos líneas e inicia Claude Code con las opciones, el modo de permisos, el nivel de esfuerzo y el agente de la sesión, igual que el relevo.
4. La sesión nueva empieza con un mensaje fijo, el único que un cambio envía en tu nombre (un cambio después de `/ccam:switch` no envía nada):

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

Si el límite lo alcanzó un subagente, el mensaje es este otro, porque los subagentes, los flujos de trabajo y los comandos en segundo plano se detuvieron con la sesión anterior:

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

Si la cuenta nueva también llega a su límite, ocurre lo mismo con ella. Los registros de límite impiden que la cadena vuelva a una cuenta antes de su restablecimiento, así que, cuando todas las cuentas están llenas, la sesión se queda en la última.

Para detener un cambio que ya ha empezado, pulsa Ctrl+C mientras Claude Code se cierra: ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## Cuándo mueve ccam una sesión

ccam solo mueve una sesión cuando se cumplen todas estas condiciones:

1. ccam inició la sesión en una terminal, sin [`--no-auto-switch`](#keep-one-session-on-its-account), y sigue ejecutándose junto a ella. Esto se cumple en las sesiones interactivas que inicias después de activar `auto_switch`. Una sesión iniciada antes, o con una versión anterior de ccam, recibe una notificación que termina con ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` Las sesiones desatendidas (ejecuciones `-p` y sesiones en segundo plano), `claude remote-control` y Claude Code iniciado sin ccam nunca se mueven.
2. La cuenta tiene activado el plugin de ccam y ejecuta Claude Code 2.1.214 o posterior.
3. Claude Code escribió en la conversación la solicitud rechazada, con la hora a la que se restablece, por el límite de 5 horas, semanal, de Opus, de Sonnet o de Fable de esa cuenta.
   - Cuando un modelo Fable ha agotado su asignación semanal, Claude Code dice `You've hit your Fable limit` o `You're out of usage credits`, y la solicitud rechazada nombra la semana de Fable. Ese es el límite de Fable, y la cuenta siguiente necesita margen en su propia semana de Fable.
   - Un límite de gasto, el agotamiento de los créditos de uso en cualquier otra solicitud, una detención impuesta por una organización, una limitación del servidor y el límite de solicitudes de una clave de API nunca mueven una sesión.
   - El límite de un subagente o de un agente de un flujo de trabajo sí cuenta, aunque la conversación principal solo esté esperándolo. Si es un límite semanal de Opus, de Sonnet o de Fable, la sesión solo se mueve si la propia conversación se ejecuta con ese modelo.
4. ccam conoce el plan de la cuenta, por su `.claude.json` o por lo que registró `ccam login`. Si no, la notificación termina con `ccam does not know personal's plan, so auto_switch leaves this session.`
5. La sesión no está conectada a Remote Control. Con otra cuenta no volvería a conectarse a la app desde la que la controlas, así que se queda donde está, y la notificación lo indica.
6. Al límite le quedan más de 15 minutos para restablecerse. Si la espera es más corta, ccam deja la sesión en manos de Claude Code: `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. No has escrito ningún prompt desde que se alcanzó el límite.
8. Otra cuenta tiene margen ([más abajo](#which-account-it-moves-to)).

## A qué cuenta la mueve

ccam elige igual que [`ccam next --auto`](/docs/account-selection#choosing-by-usage), con `auto_max_usage`, `auto_strategy` y el modelo de la conversación, entre cuentas del mismo tipo que la que dejas: otro asiento de la misma organización de Team o Enterprise, u otro plan personal (Pro o Max). `cross_org` y `--cross-org` no tienen efecto aquí. Además, la cuenta debe tener la sesión iniciada con un inicio de sesión que Claude Code pueda renovar, tener un plan que ccam conozca, tener desactivados los créditos de uso, haber confiado en esta carpeta en Claude Code y, si la conversación se ejecuta con un agente, compartir ese agente. En [Cómo elige ccam una cuenta](/docs/account-selection#when-auto-switch-chooses) están todas las condiciones.

Una ventana con un [registro de límite](/features/usage#the-limit-record) cuenta como llena, y una cuenta a la que otra sesión se haya movido en los últimos 2 minutos va detrás de las demás.

## Cuando no se mueve nada

Si ninguna otra cuenta tiene margen, no se mueve nada: Claude Code gestiona el límite como siempre, esperando en la sesión u ofreciendo sus opciones. La notificación indica qué cuenta se libera primero, por ejemplo `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` En los asientos dice `None of your other accounts in Acme has room now`.

Si las últimas condiciones que debe cumplir la cuenta dejan fuera a todas las cuentas con margen, la notificación nombra la cuenta y el motivo:

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

El hook sabe que una conversación se ejecuta con un agente por el ajuste `agent` o por la fila que nombra al agente y que Claude Code escribe en la conversación de vez en cuando y al terminar la sesión. Si hasta ese momento solo lo nombra el `--agent` de la sesión, y la cuenta elegida no comparte los agentes, `ccam next --continue` no inicia nada y conserva la nota, y una segunda notificación de escritorio dice ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` El error que aparece en la salida de error estándar agrega: ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``.

## Mantener una sesión en su cuenta

Un cambio reinicia Claude Code, y los agentes y flujos de trabajo que se estén ejecutando en ese momento se detienen. Para un trabajo que tiene que quedarse en una sola sesión y en una sola cuenta, como un análisis de seguridad largo, inicia la sesión con `--no-auto-switch`:

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

La opción va antes del nombre de la cuenta, así que un atajo como `ccwork` no puede recibirla; usa `ccam --no-auto-switch work` en su lugar. Vale solo para esa sesión: `auto_switch` sigue activado para las demás. No puedes agregarla a una sesión que ya se está ejecutando: escribe `/exit` y luego reanuda la conversación con el segundo comando.

Al llegar a un límite de uso, la sesión se queda donde está, y la notificación lo dice: `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` Claude Code gestiona entonces el límite por su cuenta; a partir de la versión 2.1.234 espera en la sesión y continúa después del restablecimiento de un límite de 5 horas, salvo que la sesión esté conectada a Remote Control: en ese caso, envía un prompt después del restablecimiento. ccam registra el límite como siempre, así que la selección automática omite la cuenta hasta entonces.

Todavía puedes mover la conversación tú mismo con `/ccam:switch` o `ccam next --continue`. Después de `/ccam:switch`, el relevo inicia la sesión en la nueva cuenta también con `--no-auto-switch`; `ccam next --continue` la inicia sin él. `--no-auto-switch` y `--fallback` no funcionan juntos.

## Qué cuesta un cambio

- Claude Code se reinicia, lo que tarda unos segundos.
- Los shells en segundo plano, los servidores de desarrollo y los agentes que inició Claude se detienen con la sesión anterior.
- La cuenta nueva vuelve a leer la conversación entera con su primera respuesta, igual que con [`ccam next --continue`](/features/next#continue), y ccam indica su tamaño. Un cambio nunca usa [`--brief`](/features/next#brief).

## Lo que nunca hace

`auto_switch` nunca cambia de cuenta antes de que Claude Code informe de un límite, nunca vigila tu uso en segundo plano y nunca copia, renueva ni transmite un inicio de sesión.

## Términos de Anthropic

En los asientos de Team y Enterprise, `auto_switch` mueve tu trabajo a otro asiento de la misma organización. El centro de ayuda de Anthropic dice "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (cada asiento de un plan Team se asigna a una persona concreta, y solo esa persona puede usarlo) y "Users can't route their work through another user's account to use that user's remaining usage" (los usuarios no pueden hacer pasar su trabajo por la cuenta de otro usuario para aprovechar el uso que le queda) ([planes Team](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); lo mismo vale para los [planes Enterprise](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)).

En los planes personales (Pro, Max), los términos de Anthropic no dicen si tus propias cuentas pueden sustituirse unas a otras automáticamente al llegar a un límite. Los [Términos para consumidores](https://www.anthropic.com/legal/consumer-terms) prohíben acceder a los Servicios "through automated or non-human means, whether through a bot, script, or otherwise" (por medios automatizados o no humanos, ya sea mediante un bot, un script o de otro modo) salvo que Anthropic lo permita expresamente, y un cambio envía en tu nombre uno de los mensajes fijos de arriba. La [Política de uso](https://www.anthropic.com/legal/aup), vigente desde el 12 de noviembre de 2026, incluye entre lo que prohíbe "Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products" (eludir intencionadamente las capacidades, restricciones o salvaguardas establecidas en nuestros productos, o interferir en ellas).

ccam no afirma que `auto_switch` cumpla estos términos. Activarlo es decisión tuya, y el riesgo también: Anthropic puede suspender una cuenta, o el acceso de una organización de Team o Enterprise, si considera que se han infringido los términos.

## Páginas relacionadas

- [Continuar al llegar al límite](/features/next)
- [Cómo elige ccam una cuenta](/docs/account-selection)
- [Uso de todas las cuentas](/features/usage)
- [Comprobar y reparar](/features/doctor)
