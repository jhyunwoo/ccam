---
title: "Qué hacer cuando Claude Code llega al límite de uso"
description: "Espera al restablecimiento o continúa ya la misma conversación en otra cuenta de Claude Code. Cómo funcionan los límites de 5 horas y semanal, paso a paso."
updated: 2026-11-29
order: 2
translation: machine
sourceHash: "3c9d6f6f4f66"
---

Cuando una cuenta llega a su límite de uso (lo que a menudo se llama *rate limit*), tienes dos opciones: esperar a que el límite se restablezca o continuar ahora la misma conversación en otra de tus cuentas. Con ccam, lo segundo se hace con un solo comando: `ccam next --auto --continue`.

## ¿Qué límites tiene Claude Code?

En los planes Pro y Max, Claude Code tiene un [límite de sesión de 5 horas y un límite semanal](https://support.claude.com/en/articles/11145838-using-claude-code-with-your-pro-or-max-plan). Los dos se comparten con Claude en la web y en las apps, y el uso cuenta para ambos a la vez. Cuando se agota uno, Claude Code [muestra un mensaje](https://code.claude.com/docs/en/errors#youve-hit-your-session-limit) como "You've hit your session limit · resets 3:45pm". Cambiar de modelo no sirve de nada, porque los límites abarcan todos los modelos.

## Opción 1: esperar al restablecimiento

Si tienes una sola cuenta, espera. Las versiones recientes de Claude Code [esperan en la sesión abierta](https://code.claude.com/docs/en/interactive-mode#wait-for-a-usage-limit-to-reset) y retoman la tarea por sí solas cuando el límite se restablece. `/usage`, dentro de Claude Code, muestra cuánto has usado de los límites de tu plan.

## Opción 2: continuar ahora en otra cuenta

Si tienes una segunda cuenta, puedes continuar la misma conversación enseguida. Configúralo una sola vez:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work
ccam group set default --add history
ccam statusline install
```

A partir de ahora, la línea de estado muestra la cuenta y su uso de 5 horas mientras trabajas, así que el límite no te sorprende.

Cuando llegues al límite, sal de Claude Code (`/exit`) y ejecuta:

```sh
ccam usage
```

```console
 1 personal  just now
   5-hour   ████████████████████ 100%  resets in 22m
   Weekly   ██████████████░░░░░░  68%  resets in 1d 9h
 2 work      just now
   5-hour   ██░░░░░░░░░░░░░░░░░░   8%  resets in 4h 12m
   Weekly   ████░░░░░░░░░░░░░░░░  19%  resets in 5d 2h
→ Most headroom: work   (open it with ccam next --auto)
```

Abre la conversación en la cuenta con más margen:

```sh
ccam next --auto --continue
```

Claude Code se inicia con la cuenta `work` y abre la conversación más reciente de la carpeta actual, con todo lo dicho hasta el momento. Al compartir el historial (`ccam group set default --add history`, más arriba), las dos cuentas trabajan sobre la misma conversación; si no lo compartes, Claude Code copia la conversación en `work`, y ccam te dice cuántos tokens tiene que volver a leer la primera respuesta.

Con el [plugin de ccam](/docs/install#claude-code-plugin) en Claude Code, una sesión que se detiene al llegar a su límite muestra una notificación y registra la ventana llena, así que `ccam next --auto` no vuelve a elegir esa cuenta antes de su restablecimiento. `/ccam:switch` (o `/ccam:switch work`) anota la conversación para `ccam next --continue`, que así continúa exactamente esa conversación.

**Asientos de Team y Enterprise.** La selección automática de cuenta (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, la tecla `n` del panel y, si lo activas, [`auto_switch`](/features/auto-switch)) también cambia entre asientos de una misma organización de Claude Team o Enterprise, lo que puede infringir los términos de Anthropic. Lee las [preguntas frecuentes](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) y consúltalo con tu organización y con Anthropic antes de confiar en ella.

## ¿ccam cambia de cuenta automáticamente?

Solo si lo activas.

- De forma predeterminada, ccam no se está ejecutando mientras trabajas: inicia Claude Code y se reemplaza por él, así que tú decides cuándo cambiar. `ccam next --auto` elige la cuenta con más margen dentro de una misma organización de Team o Enterprise, o entre los planes personales ([cómo elige ccam](/docs/account-selection#choosing-by-usage)).
- Con `relay = true` en `config.toml`, ccam sigue ejecutándose junto a la sesión, de modo que `/ccam:switch` continúa la conversación por sí solo y conserva las opciones, el modo de permisos, el nivel de esfuerzo y el agente de la sesión; antes de mover la conversación a una cuenta de otra organización, ccam te pregunta.
- Con `auto_switch = true` (Linux y macOS; experimental), ccam además hace el cambio por sí mismo: cuando Claude Code detiene la sesión por el límite y otra cuenta del mismo tipo tiene margen, ccam termina la sesión y continúa allí la conversación ([condiciones y costes](/features/auto-switch)).

Algunas herramientas, en cambio, cambian el inicio de sesión en plena sesión; [ccam y otros selectores de cuentas](/compare/account-switchers) explica la diferencia.

## Qué tener en cuenta

- Ejecuta `ccam next --continue` en la misma carpeta en la que trabajabas; las conversaciones se guardan por carpeta de proyecto.
- Evita tener dos cuentas trabajando a la vez en la misma conversación. ccam te avisa si lo intentas.
- Sin historial compartido, la conversación se copia a la otra cuenta y cada copia sigue su propio camino; los puntos de control desde los que `/rewind` restaura el código se quedan en la primera cuenta.
- El primer mensaje en la cuenta nueva puede gastar más de su límite de lo habitual, porque esa cuenta todavía no tiene la conversación en caché. Con `ccam next --continue --brief`, en cambio, la cuenta nueva empieza a partir de un resumen breve.
- Que puedas cambiar de cuenta así depende de los términos que rigen cada cuenta.

Consulta todas las opciones en [Uso de todas las cuentas](/features/usage) y [Continuar al llegar al límite](/features/next).
