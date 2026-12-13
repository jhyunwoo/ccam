---
title: "Usar herdr con ccam"
description: "Ve con qué cuenta de ccam se ejecuta cada panel de herdr y reabre su conversación con la misma cuenta después de reiniciar herdr, con el plugin ccam-herdr."
updated: 2026-12-14
order: 5
translation: machine
sourceHash: "cc8eb04e59d7"
---

[herdr](https://github.com/ogulcancelik/herdr) es un multiplexor de terminal para agentes de programación. Si ejecutas Claude Code en varios paneles de herdr, cada uno con una cuenta de ccam distinta, sin ayuda fallan dos cosas. La barra lateral muestra todos los paneles como `claude`, así que no puedes saber qué cuenta usa cada uno. Y cuando herdr se reinicia con su integración de Claude Code instalada, reabre cada panel con un simple `claude --resume <id>`, que usa `~/.claude` en lugar de la carpeta de la cuenta, de modo que la conversación no se encuentra o se abre con la cuenta equivocada.

El plugin `ccam-herdr` resuelve ambos problemas. Le dice a herdr con qué cuenta se ejecuta cada panel (la barra lateral muestra `claude · work`) y qué comando reabre la conversación con esa cuenta.

## Configurarlo

Necesitas herdr 0.9.2 o posterior, que acepta un comando de restauración enviado por un programa, y una versión de ccam que incluya `ccam hook herdr` (posterior a la 0.19.0). Ejecuta `ccam update` para obtener la última versión de ccam y luego instala el plugin dentro de Claude Code:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

El plugin agrega hooks para `SessionStart` y `Stop` que ejecutan `ccam hook herdr`, así que `ccam` tiene que estar en el `PATH` que ve Claude Code. Instálalo una sola vez: las cuentas que comparten extensiones mediante un grupo, como lo hace el grupo `default`, lo cargan todas, y `ccam ext` muestra cuáles ([Plugin de Claude Code](/docs/install#claude-code-plugin)). No cambia nada más: no hay ningún ajuste para activarlo y una sesión que no está en un panel de herdr no se ve afectada.

## Abrir sesiones en paneles

Ejecuta ccam en un panel de herdr como de costumbre:

```sh
ccam work
ccam side --model opus
ccam "$(ccam pick)"
```

`ccam work` inicia Claude Code con la cuenta `work`. `ccam "$(ccam pick)"` inicia la cuenta con más margen, así que los paneles que abres uno tras otro se reparten entre tus cuentas ([Elegir una cuenta para scripts](/features/pick)). En unos segundos, el nombre del panel en la barra lateral de herdr pasa de `claude` a `claude · work`, el mismo texto que ccam pone en el título de la terminal. herdr quita el nombre cuando Claude Code sale.

## Qué recupera una restauración

Cuando un turno ha terminado, herdr sabe cómo reabrir el panel. Al reiniciar herdr, ejecuta este comando en la carpeta del panel, que es la carpeta a la que pertenece la conversación:

```console
ccam run work --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

La conversación se abre con `work` y la sesión vuelve como estaba:

- **Modo de permisos y esfuerzo.** El modo en el que estaba la sesión cuando terminó el turno, incluido uno que cambiaste con Shift+Tab, y su nivel de esfuerzo. También se escribe `default`, para que la configuración `permissions.defaultMode` de la cuenta no le dé a la sesión restaurada otro modo.
- **Opciones de inicio que `--resume` no recupera.** Las opciones con las que iniciaste la sesión, como `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` y las opciones de las herramientas y del prompt del sistema. El prompt, `--worktree` y las opciones que eligen una conversación se dejan fuera. Los servidores MCP compartidos no necesitan ninguna opción en el comando, porque `ccam run` los agrega de nuevo.
- **Modo bypass solo si la sesión podía entrar en él.** Se recupera si la sesión se inició en modo `bypassPermissions` (`--dangerously-skip-permissions` o `--permission-mode bypassPermissions`) o con `--allow-dangerously-skip-permissions`. Una sesión que se inició sin ellos se restaura sin bypass, diga lo que diga el archivo de la conversación. ccam lo lee de las opciones de inicio del propio proceso de Claude Code, no de la entrada del hook, ni de sus variables de entorno, ni del archivo de la conversación, que un comando ejecutado en la sesión podría falsificar o editar.
- **En Windows se recupera menos.** ccam no puede leer allí las opciones de inicio de otro proceso, así que el comando lleva el modo de permisos y el esfuerzo, pero ninguna opción de inicio y nunca bypass.

ccam construye el comando como lo hace para un cambio a otra cuenta (`relay`, `auto_switch`), de modo que una restauración y un cambio tratan igual las mismas opciones. Si una opción incumple los límites de herdr para un comando de restauración (un `'` en un prompt del sistema o más de 64 argumentos), el comando conserva solo el modo y el esfuerzo.

## Límites

- **Antes de que termine el primer turno.** Claude Code escribe el archivo de la conversación después de tu primer prompt, y una conversación que no existe no se puede reanudar. Si herdr se reinicia antes, el panel no se restaura. El nombre de la barra lateral ya está.
- **Justo después de `/clear`.** La sesión nueva todavía no tiene archivo de conversación, así que herdr conserva el comando de la conversación anterior a `/clear` hasta que termina el siguiente turno. Un reinicio en ese intervalo abre la conversación anterior.
- **Un panel donde Claude Code ya salió antes.** Es posible que herdr descarte el nombre de la barra lateral que se envía cuando empieza una sesión nueva en ese panel. El nombre aparece cuando termina el primer turno.
- **Una sesión abierta con `--resume` o `--continue`.** ccam envía el comando al principio, pero puede que herdr todavía no haya detectado Claude Code y lo rechace. El final del primer turno lo envía otra vez. Un reinicio antes de eso no restaura el panel.
- **Sesiones con `claude -w`.** Claude Code guarda la conversación en el worktree y herdr ejecuta el comando de restauración en la carpeta del panel, así que `--resume` puede no encontrarla. La opción `--worktree` no se conserva.
- **Versiones anteriores de herdr.** Antes de la 0.9.2, herdr ignora el comando de restauración.

Esto sigue la documentación y el código fuente de herdr 0.9.5. herdr puede cambiar la forma en que acepta los informes.

## La integración de herdr para Claude Code

Con ccam no necesitas `herdr integration install claude`, y es mejor no instalarla. Las dos reabrirían un panel, con el comando de ccam primero. Pero un panel del que ccam todavía no ha informado, como uno que sigue esperando a que termine su primer turno, recurriría al `claude --resume` propio de herdr, que abre con `~/.claude`, posiblemente con la cuenta equivocada.

`herdr agent start --kind claude` escribe `claude` en el shell del panel, así que no pasa por ccam: ese panel no tiene cuenta, ni nombre en la barra lateral ni comando de restauración de ccam. En su lugar, abre un panel y ejecuta `ccam <name>` en su shell. Para encargar una tarea a otra cuenta en un panel, usa `ccam agent --pane` ([más abajo](#agents-on-other-accounts-in-a-pane)).

## Agentes en otras cuentas dentro de un panel

Desde una sesión de Claude Code en un panel de herdr, `ccam agent --pane "<task>"` ejecuta la tarea como un Claude Code interactivo en un panel nuevo junto al tuyo, con una de tus cuentas, incluida la de la propia sesión. La barra lateral nombra el panel `claude · <account> · agent`, respondes a las solicitudes de permiso del agente en el panel y herdr muestra una notificación cuando te espera. Para esto basta con herdr y ccam; no hace falta el plugin `ccam-herdr`. ccam no le da a herdr ningún comando de restauración para estos paneles: después de reiniciar herdr, `ccam agent --pane --resume <id>` continúa la conversación. [En herdr](/features/agent#in-herdr) describe cómo funciona.

## Qué hace ccam

`ccam hook herdr` se ejecuta al empezar una sesión y al terminar cada turno:

1. Comprueba que se ejecuta en un panel de herdr (`HERDR_ENV=1`, `HERDR_PANE_ID` y `HERDR_BIN_PATH` definidos). Fuera de herdr, se detiene antes de leer nada.
2. Se detiene si la sesión es desatendida (`claude -p`, sesiones en segundo plano), si es un worker de `ccam agent` (`ccam agent --pane` define por sí mismo el nombre de su panel en la barra lateral), si es el turno de un subagente o si ccam no inició la sesión.
3. Le comunica a herdr el nombre del panel: `herdr pane report-metadata … --display-agent "claude · work"`.
4. Si el archivo de la conversación existe y pertenece a la cuenta, construye el comando de restauración a partir del modo de la sesión, su esfuerzo y las opciones de inicio del proceso de Claude Code, y se lo comunica a herdr: `herdr pane report-agent-session … -- ccam run work --resume <id> …`.

Se comunica con herdr solo a través del programa `herdr`, concede 2 segundos a cada llamada, ignora cualquier fallo y nunca imprime nada, así que, si herdr falta o es lento, nunca se ve un error del hook. Solo define el nombre y el comando de restauración. El estado del agente que herdr muestra (working, idle, blocked) sigue siendo cosa de herdr, que lo deduce de la pantalla. Cuando herdr ve que Claude Code sale, descarta ambos. herdr acepta el mismo informe de nuevo sin que cambie nada, así que repetirlo en cada turno es inofensivo y es así como un informe rechazado recibe otro intento.

## Problemas y soluciones

### Aparece un error del hook al empezar cada sesión y al terminar cada turno

El plugin es más reciente que tu ccam, que todavía no conoce `ccam hook herdr` (`ccam hook --help` muestra los hooks que tiene tu ccam). Ejecuta `ccam update`.

### La barra lateral sigue mostrando `claude`

Comprueba que `echo $HERDR_ENV` imprime `1` en el panel, que Claude Code se inició con `ccam <name>` (un `claude` a secas no es de ccam) y que la cuenta carga el plugin: `ccam ext` lo muestra. En un panel donde Claude Code ya salió antes, el nombre aparece cuando termina el primer turno ([Límites](#limits)).

### Después de un reinicio, el panel se abrió con la cuenta equivocada o no se abrió

La conversación todavía no tenía ningún turno terminado, o herdr es anterior a la 0.9.2, o la propia integración de Claude Code de herdr reabrió un panel del que ccam todavía no había informado ([arriba](#the-herdr-integration-for-claude-code)). Para continuar a mano, ejecuta `ccam work --resume` en la carpeta del panel.

### A la sesión restaurada le falta una opción

El comando lleva las opciones con las que se inició el proceso de Claude Code. Una opción que defines después, por ejemplo con `/add-dir`, no es una de ellas. Un comando que incumple las reglas de herdr (consulta [Qué recupera una restauración](#what-a-restore-brings-back)) conserva solo el modo y el esfuerzo.

## Páginas relacionadas

- [Cambiar de cuenta](/features/launch)
- [Subagentes en otras cuentas: en herdr](/features/agent#in-herdr)
- [Elegir una cuenta para scripts](/features/pick)
- [Continuar al llegar al límite](/features/next)
- [Instalar ccam](/docs/install)
