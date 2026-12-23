---
title: "Usar herdr y la app de Herdr con ccam"
description: "Usa ccam en herdr o en la app de Herdr. Ve qué cuenta usa cada panel o terminal, recupera las conversaciones tras un reinicio y encarga trabajo a otras cuentas."
updated: 2026-12-23
order: 0
translation: machine
sourceHash: "068b2e3b14d8"
---

[herdr](https://github.com/ogulcancelik/herdr) y la app de Herdr muestran varias sesiones de Claude Code en una sola pantalla. ccam funciona con ambos, así que cada sesión conserva su propia cuenta. Obtienes tres cosas:

- Puedes saber con qué cuenta se ejecuta cada sesión.
- Tras un reinicio, una sesión vuelve con la misma cuenta y en la misma conversación.
- Una sesión puede encargar una tarea a tus otras cuentas, en una ventana donde la ves trabajar.

Sin ccam, nada de esto ocurre:

- Cada sesión es simplemente `claude`, así que no puedes distinguir las cuentas.
- Tras un reinicio, herdr reabre una sesión con un simple `claude --resume`. Eso usa `~/.claude` en lugar de la carpeta de la cuenta, de modo que la conversación no se encuentra o se abre con la cuenta equivocada.
- Tras un reinicio, la app de Herdr devuelve una terminal como un shell vacío.
- Una tarea encargada a otra cuenta se ejecuta fuera de tu vista.

## ¿Cuál de los dos usas?

Son dos programas distintos.

| | herdr | App de Herdr |
| --- | --- | --- |
| Qué es | Un multiplexor de terminal para agentes de programación. Su comando es `herdr`. | Una aplicación de escritorio. Su motor es herdr-core. Sus comandos son `herdr-app` y `hc`. |
| Claude Code se ejecuta en | Un panel | Una terminal (una pestaña) |
| Estás dentro cuando | `echo $HERDR_ENV` imprime `1` | `echo $HC_TERMINAL_ID` imprime una dirección como `t1w` |

Si herdr se ejecuta dentro de una terminal de la app de Herdr, ccam lo trata como herdr. Esta página da una sola vez los pasos que son iguales y marca los que cambian.

Los ejemplos usan dos cuentas, `c2` y `c3`. Usa los nombres de tus propias cuentas; `ccam list` los muestra.

## Configurarlo

Hazlo una vez en cada computadora donde se ejecute herdr o la app de Herdr, en el orden de abajo. Una sesión que no está en herdr ni en la app de Herdr no se ve afectada, y no hay ningún ajuste que activar.

### Comprobar las versiones

Ejecuta esto en un shell:

```sh
ccam --version
herdr status
hc --version
```

- **ccam 0.21.0 o posterior.** Para herdr basta la 0.20.0; la app de Herdr necesita la 0.21.0. Ejecuta `ccam update` para obtener la última versión de ccam.
- **herdr 0.9.2 o posterior.** Un herdr anterior ignora el comando de restauración. `herdr status` muestra dos versiones: la del cliente y, bajo `server:`, la del servidor en ejecución. La que cuenta es la del servidor. Tras `herdr update`, las dos pueden diferir hasta que el servidor se reinicie.
- **La app de Herdr.** Esta guía se comprobó con la app de Herdr 0.1.21 y su motor, herdr-core 0.1.23. `hc --version` imprime la versión de herdr-core.

Solo necesitas la línea del programa que usas.

### Comprobar que los paneles encuentran ccam

Los hooks del plugin ejecutan `ccam hook herdr`, y una restauración ejecuta `ccam run …` en un shell nuevo del panel. Ambos necesitan `ccam` en el `PATH` del shell que inicia herdr o la app de Herdr. Abre un panel o una terminal nuevos y ejecuta:

```sh
command -v ccam
```

Debería imprimir una ruta, como `/home/you/.local/bin/ccam`. Si no imprime nada, agrega la carpeta donde está ccam al `PATH` en el archivo de inicio de tu shell, como `~/.zshrc` o `~/.bashrc`. El script de instalación pone ccam en `~/.local/bin`, y `go install` en `~/go/bin`. Luego abre un panel nuevo: uno que ya estaba abierto conserva su `PATH` anterior.

En la app de Herdr, `herdr-core` o `hc` también tienen que estar en ese `PATH` (`command -v hc`). herdr no necesita nada más, porque le dice a cada panel dónde está su propio `herdr`.

### Instalar los plugins

Inicia una sesión con ccam, por ejemplo `ccam c2`, e instala los plugins dentro de Claude Code:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

```sh
/plugin install ccam --marketplace jhyunwoo/ccam
```

- `ccam-herdr` pone el nombre de la cuenta en la barra lateral de herdr o en la etiqueta de la terminal, y envía el comando de restauración. Ejecuta `ccam hook herdr` cuando empieza una sesión y cuando termina un turno.
- `ccam` sirve para encargar trabajo a tus otras cuentas en una ventana propia ([más abajo](#hand-work-to-your-other-accounts)). Su skill le dice a Claude Code cuándo y cómo hacerlo. Omítelo si solo quieres el nombre y la restauración.

Instálalos una sola vez. Las cuentas que comparten extensiones mediante un grupo, como lo hace el grupo `default`, los cargan todas ([Plugin de Claude Code](/docs/install#claude-code-plugin)). Para ver qué cuentas los cargan, ejecuta `ccam ext` en un shell:

```console
$ ccam ext
Plugins
                   c2       c3       c4
  ccam-herdr@ccam  default  default  -
  ccam@ccam        default  default  -
```

Un nombre de grupo como `default` significa que la cuenta carga el plugin desde ese grupo, y `account`, desde su propia carpeta. `-` significa que la cuenta no lo carga: inicia esa cuenta (`ccam c4`) e instala allí también los plugins. `(off)` significa que el plugin está instalado pero desactivado. Actívalo en `/plugin` dentro de una sesión de esa cuenta.

Una sesión que ya estaba en ejecución cuando instalaste los plugins puede que no los cargue hasta que se inicie de nuevo.

### Dejar fuera la integración de Claude Code de herdr

herdr tiene su propia integración para Claude Code (`herdr integration install claude`). No la uses con ccam. También reabre paneles, así que ambas lo intentarían. El comando de ccam va primero. Pero un panel del que ccam todavía no ha informado, por ejemplo uno que sigue esperando a que termine su primer turno, recurre al `claude --resume` propio de herdr. Ese abre con `~/.claude`, posiblemente con la cuenta equivocada.

La integración es un hook `SessionStart` que ejecuta `herdr-agent-state.sh`. herdr lo escribe en la carpeta de Claude Code del shell desde el que la instalas. Desde un shell normal es `~/.claude`, que solo lee un `claude` a secas, así que ahí no perjudica a las sesiones de ccam. Desde un shell dentro de una sesión de ccam, como la herramienta Bash del propio Claude Code, es la carpeta de esa cuenta. `ccam migrate` también copia el hook junto con `~/.claude/settings.json`. Para encontrarlo en tus cuentas:

```sh
grep -l herdr-agent-state ~/.local/share/ccam/profiles/*/settings.json
```

Cada archivo que imprime carga la integración. Ábrelo y borra la entrada `SessionStart` cuyo comando ejecuta `herdr-agent-state.sh`. Cuando el archivo se comparte mediante un grupo, la ruta es un enlace a `~/.local/share/ccam/groups/`, y el cambio se aplica a todas las cuentas de ese grupo. El patrón cubre las cuentas que creó ccam. Una cuenta que registraste con `ccam import` conserva la carpeta que tenía, que muestra `ccam list --json`.

### Iniciar cada sesión con ccam

Abre un panel o una terminal e inicia Claude Code con ccam, como de costumbre. En herdr, con las teclas predeterminadas, `ctrl+b` y luego `v` o `-` divide el panel, y `ctrl+b` y luego `c` abre una pestaña.

```sh
ccam c2
ccam c3 --model opus
ccam "$(ccam pick)"
```

`ccam c2` inicia la cuenta `c2`. `ccam "$(ccam pick)"` inicia la cuenta con más margen, así que los paneles que abres uno tras otro se reparten entre tus cuentas ([Elegir una cuenta para scripts](/features/pick)).

Solo una sesión que inicia ccam tiene cuenta. Un `claude` a secas no es de ccam, y ccam no hace nada por él. Eso incluye la pestaña Claude del menú + de la app de Herdr, que inicia un `claude` a secas. En la app de Herdr, ejecuta `ccam c2` en una terminal o abre una pestaña que lo inicie por ti:

```sh
herdr-app do tab.new --name c2 --folder "$PWD" --argv '["ccam","c2"]'
```

Esto abre una pestaña llamada `c2`, en la carpeta actual, que ejecuta `ccam c2`. Si le pides a Claude Code que abra otro Claude Code por ti, el skill del plugin de ccam hace lo mismo, de modo que la sesión nueva tiene cuenta.

En herdr, no inicies Claude Code con `herdr agent start --kind claude`. Escribe un `claude` a secas en el panel, así que esa sesión no tiene cuenta, y ccam no define para ella ningún nombre en la barra lateral ni comando de restauración.

### Comprobar que funciona

Inicia `ccam c2` en un panel o una terminal, envía un prompt y espera la respuesta.

- **En herdr,** el nombre del panel en la barra lateral pasa de `claude` a `claude · c2`.
- **En la app de Herdr,** ejecuta `hc get $HC_TERMINAL_ID` en esa terminal. Escribe `!` antes para ejecutarlo desde el prompt de Claude Code. La salida debería tener `"ccam.account":"c2"` bajo `labels`. También debería tener `"keep":true`, que una terminal necesita para volver tras un reinicio ([más abajo](#get-the-conversation-back-after-a-restart)).

Para probar una restauración en herdr, detén su servidor con `herdr server stop` y ejecuta `herdr` de nuevo. Esto termina todos los programas de todos los paneles de herdr, así que hazlo cuando no haya nada más en ejecución allí. El panel debería abrirse como `ccam run c2 --resume …`, en la misma conversación. Desconectarse con `ctrl+b` y luego `q` no detiene nada, así que no necesita restauración. herdr reabre los paneles de agentes a menos que `~/.config/herdr/config.toml` lo desactive:

```toml
[session]
resume_agents_on_restore = false
```

Quita esa línea si la tienes. La app de Herdr restaura en el próximo reinicio de su motor o de la computadora.

Si falta algo, consulta [Problemas y soluciones](#problems-and-fixes).

## Ver qué cuenta usa una sesión

**En herdr,** el nombre del panel en la barra lateral pasa de `claude` a `claude · c2` en unos segundos. Es el mismo texto que ccam pone en el título de la terminal. herdr quita el nombre cuando Claude Code sale.

**En la app de Herdr,** la terminal recibe una etiqueta, `ccam.account=c2`. Ejecuta esto en la terminal para verla:

```sh
hc get $HC_TERMINAL_ID
```

La barra lateral de la app sigue mostrando el nombre de la pestaña o el título de Claude Code para tu propia sesión, porque la app no tiene un lugar donde un programa pueda poner allí un nombre de cuenta. La cuenta aparece en las filas auxiliares de los agentes ([más abajo](#hand-work-to-your-other-accounts)). Si la sesión continúa con otra cuenta, por ejemplo al llegar a un límite de uso, la etiqueta cambia con ella.

## Recuperar la conversación tras un reinicio

Cuando un turno ha terminado, ccam le dice a herdr o a la app de Herdr cómo reabrir la sesión. Al reiniciarse, ejecuta este comando en la carpeta de la sesión:

```console
ccam run c2 --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

La conversación se abre con `c2` y vuelves a donde estabas.

- **En herdr,** esto ocurre cuando herdr se reinicia. Cada panel del que ccam informó se reabre con su comando.
- **En la app de Herdr,** esto ocurre cuando se reinicia el motor de la app o se reinicia la computadora, y solo para una terminal que se conserva. Una terminal conservada de la que ccam no informó se reabre como un shell vacío en su carpeta. Una terminal que no se conserva no se restaura.

Las terminales que abres en la ventana de la app se conservan. Una abierta de otra forma, por ejemplo desde la app móvil, puede que no. `hc get $HC_TERMINAL_ID` muestra si una terminal se conserva, y esto lo activa:

```sh
hc keep $HC_TERMINAL_ID
```

### Qué recupera una restauración

La sesión vuelve como estaba:

- **Modo de permisos y esfuerzo.** El modo en el que estaba la sesión cuando terminó el turno, incluido uno que cambiaste con Shift+Tab, y su nivel de esfuerzo. También se escribe `default`, para que la configuración `permissions.defaultMode` de la cuenta no le dé a la sesión restaurada otro modo.
- **Opciones de inicio que `--resume` no recupera.** Las opciones con las que iniciaste la sesión, como `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` y las opciones de las herramientas y del prompt del sistema. El prompt, `--worktree` y las opciones que eligen una conversación se dejan fuera. Los servidores MCP compartidos no necesitan ninguna opción en el comando, porque `ccam run` los agrega de nuevo.
- **`--no-auto-switch`.** Una sesión que iniciaste con esta opción sigue [en su cuenta](/features/auto-switch#keep-one-session-on-its-account) también después de la restauración.
- **Modo bypass solo si la sesión podía entrar en él.** Se recupera si la sesión se inició en modo `bypassPermissions` (`--dangerously-skip-permissions` o `--permission-mode bypassPermissions`) o con `--allow-dangerously-skip-permissions`. Una sesión que se inició sin ellos se restaura sin bypass, diga lo que diga el archivo de la conversación. ccam lo lee de las opciones de inicio del propio proceso de Claude Code, no de la entrada del hook, ni de sus variables de entorno, ni del archivo de la conversación, que un comando ejecutado en la sesión podría falsificar o editar.
- **En Windows se recupera menos.** ccam no puede leer allí las opciones de inicio de otro proceso, así que el comando lleva el modo de permisos y el esfuerzo, pero ninguna opción de inicio y nunca bypass. La app de Herdr en Windows recibe la etiqueta y ninguna restauración.

ccam construye el comando como lo hace para un cambio a otra cuenta (`relay`, `auto_switch`), de modo que una restauración y un cambio tratan igual las mismas opciones. Si una opción incumple los límites de un comando de restauración (un `'` en un prompt del sistema en herdr, o más de 64 argumentos en cualquiera de los dos), el comando conserva solo el modo, el esfuerzo y `--no-auto-switch`.

## Encargar trabajo a tus otras cuentas

Desde una sesión de Claude Code en herdr o en la app de Herdr, `ccam agent --pane "<task>"` ejecuta la tarea como un Claude Code interactivo en una ventana propia, con una de tus cuentas. Puede ser la cuenta de la propia sesión. Ves al agente trabajar, respondes a sus solicitudes de permiso y su respuesta vuelve a tu sesión.

Rara vez escribes este comando tú mismo. Con el plugin `ccam` instalado, pídeselo a Claude Code con tus palabras, por ejemplo "revisa este cambio con una de mis otras cuentas y déjame verlo". El skill del plugin hace que Claude Code inicie el agente con `--pane`, en herdr y en la app de Herdr. `/ccam:agent-driven-development` lo hace con cada tarea de un plan. El plugin `ccam-herdr` no hace falta para esto.

**En herdr,** el agente se abre en un panel nuevo junto al tuyo, sin quitarte el foco. La barra lateral lo nombra `claude · c3 · agent`. herdr muestra una notificación cuando te espera. El panel queda abierto cuando el agente termina, y un seguimiento puede reutilizarlo.

**En la app de Herdr,** el agente se abre en una terminal auxiliar debajo de tu sesión. La barra lateral la muestra como una fila con el nombre de la cuenta, `c3`. Si ya hay abierta una terminal con ese nombre, la fila es `c3-2`.

- Haz clic en la fila para ver qué hace el agente y responder a sus solicitudes de permiso.
- Cuando te espera, la app marca su pestaña y su espacio como que requieren tu atención.
- Cuando ha respondido, ccam lo finaliza y elimina la terminal, así que la fila desaparece. Tu sesión recibe la respuesta.
- Al llegar a un límite de uso, el agente continúa con otra cuenta en una terminal nueva, y ccam elimina la anterior.
- Si la ejecución falla o la detienes, la terminal se queda para que puedas leerla con `hc read <terminal>`.
- Un seguimiento con `--resume` abre una terminal nueva.

Tu sesión ve estas líneas en la app de Herdr:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as c3 in Herdr terminal t5k; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in Herdr terminal t5k is waiting for you
The change drops the last token of every line …
ccam: agent finished as c3; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

La segunda línea aparece cuando el agente se detiene por una solicitud de permiso. En herdr, estas dos líneas nombran el panel en lugar de la terminal: `ccam: agent runs as c3 in herdr pane w1:p4; session …` y `ccam: the agent in pane w1:p4 is waiting for you`.

Si le pides a Claude Code que inicie otro Claude Code, lo inicia a través de ccam y no con `hc run … claude`, así que el agente recibe una cuenta y los límites de ccam. En la app de Herdr, ccam solo toca las terminales que abrió. Nunca detiene ni reinicia el motor de la app. [En herdr](/features/agent#in-herdr) describe con todo detalle cómo funciona `--pane`.

## Límites

- **Antes de que termine el primer turno.** Claude Code escribe el archivo de la conversación después de tu primer prompt, y una conversación que no existe no se puede reanudar. Un reinicio antes de eso no restaura la sesión. La etiqueta de la cuenta o el nombre de la barra lateral ya está.
- **Justo después de `/clear`.** La sesión nueva todavía no tiene archivo de conversación, así que el comando de restauración anterior se queda hasta que termina el siguiente turno. Un reinicio en ese intervalo abre la conversación anterior a `/clear`.
- **Sesiones con `claude -w`.** Claude Code guarda la conversación en el worktree y el comando de restauración se ejecuta en la carpeta de la sesión, así que `--resume` puede no encontrarla. La opción `--worktree` no se conserva.
- **Un panel donde Claude Code ya salió antes (herdr).** Es posible que herdr descarte el nombre de la barra lateral que se envía cuando empieza una sesión nueva en ese panel. El nombre aparece cuando termina el primer turno.
- **Una sesión abierta con `--resume` o `--continue` (herdr).** ccam envía el comando al principio, pero puede que herdr todavía no haya detectado Claude Code y lo rechace. El final del primer turno lo envía otra vez. Un reinicio antes de eso no restaura el panel.
- **Versiones anteriores de herdr.** Antes de la 0.9.2, herdr ignora el comando de restauración.
- **Una terminal creada antes de que la app de Herdr diera un token a las terminales.** Esa terminal recibe la etiqueta, pero ccam no puede firmar un registro de restauración para ella. Abre una terminal nueva.
- **Otro emisor de registros de restauración (app de Herdr).** Si Claude Code u otro programa empieza a enviar su propio registro de restauración para la misma sesión, gana el más reciente. ccam envía uno después de cada turno, así que lo normal es que el de ccam sea el que queda.

Esto sigue la documentación y el código fuente de herdr 0.9.5 y herdr-core 0.1.23. Cualquiera de los dos puede cambiar la forma en que acepta los informes.

## Problemas y soluciones

### Aparece un error del hook al empezar cada sesión y al terminar cada turno

El plugin es más reciente que tu ccam, que todavía no conoce `ccam hook herdr` (`ccam hook --help` muestra los hooks que tiene tu ccam). Ejecuta `ccam update`.

### La barra lateral sigue mostrando `claude` (herdr)

Comprueba que `echo $HERDR_ENV` imprime `1` en el panel, que iniciaste la sesión con `ccam <name>` (un `claude` a secas no es de ccam) y que la cuenta carga el plugin: `ccam ext` lo muestra. En un panel donde Claude Code ya salió antes, el nombre aparece cuando termina el primer turno ([Límites](#limits)).

### La terminal no tiene la etiqueta `ccam.account` (app de Herdr)

Comprueba que `echo $HC_TERMINAL_ID` imprime una dirección, que iniciaste la sesión con `ccam <name>` y no desde la pestaña Claude del menú +, y que la cuenta carga el plugin (`ccam ext`). La etiqueta necesita `herdr-core` o `hc` en el `PATH` que ve Claude Code. Un shell al que llegaste por ssh desde una terminal de la app tiene `HC_TERMINAL_ID`, pero puede que no tenga ninguno de los dos, y entonces ccam no hace nada.

### Después de un reinicio, el panel se abrió con la cuenta equivocada o no se abrió (herdr)

La conversación todavía no tenía ningún turno terminado, o herdr es anterior a la 0.9.2, o `resume_agents_on_restore = false` está en la configuración de herdr ([arriba](#check-that-it-works)), o la propia integración de Claude Code de herdr reabrió un panel del que ccam todavía no había informado ([arriba](#leave-out-herdr-s-claude-code-integration)). Para continuar a mano, ejecuta `ccam c2 --resume` en la carpeta del panel.

### Después de un reinicio, la terminal es un shell vacío o ha desaparecido (app de Herdr)

Un shell vacío significa que la conversación todavía no tenía ningún turno terminado, o que la terminal se creó antes de que la app diera un token a las terminales, o que ccam no inició la sesión. Una terminal que ha desaparecido no se conservaba: ejecuta `hc keep $HC_TERMINAL_ID` la próxima vez ([arriba](#get-the-conversation-back-after-a-restart)). Para continuar a mano, ejecuta `ccam c2 --resume` en la carpeta.

### A la sesión restaurada le falta una opción

El comando lleva las opciones con las que se inició el proceso de Claude Code. Una opción que defines después, por ejemplo con `/add-dir`, no es una de ellas. Un comando que incumple los límites de un comando de restauración (consulta [Qué recupera una restauración](#what-a-restore-brings-back)) conserva solo el modo y el esfuerzo.

### `--pane needs herdr or the Herdr app`

`ccam agent --pane` sale con el código 2 y este mensaje cuando no se ejecuta desde una sesión de Claude Code dentro de herdr o de la app de Herdr. Inicia la sesión en un panel o una terminal. En la app de Herdr, `herdr-core` o `hc` también tienen que estar en el `PATH`.

### Una terminal auxiliar quedó abierta (app de Herdr)

ccam conserva la terminal de un agente que falló o que detuviste, para que puedas ver por qué. Léela con `hc read t5k` y elimínala con `hc rm t5k` cuando acabes. ccam elimina la terminal por sí solo después de una respuesta, o cuando el agente continúa con otra cuenta al llegar a un límite de uso.

### ccam no pudo iniciar el agente en una terminal (app de Herdr)

ccam dice una de tres cosas:

- `herdr-core could not start the agent in a Herdr terminal (…)` o `the Herdr terminal did not start ccam`. No se ejecutó nada en una terminal. ccam elimina la terminal que abrió y ejecuta la tarea en segundo plano, como hace `ccam agent` sin `--pane`.
- `the agent's ccam in Herdr terminal t5k failed; see it with: hc read t5k`. ccam se inició en la terminal pero falló antes de que se ejecutara Claude Code, por ejemplo porque no se encontró `claude`. ccam sale con `1` y deja la terminal, que muestra el error.
- `herdr-core did not see the agent's Claude Code start in Herdr terminal t5k, so ccam stopped it`. ccam sale con `1` y deja la terminal para que la leas.

## Qué hace ccam

`ccam hook herdr` se ejecuta al empezar una sesión y al terminar cada turno. Se detiene si la sesión es desatendida (`claude -p`, sesiones en segundo plano), si es un worker de `ccam agent`, si es el turno de un subagente o si ccam no inició la sesión.

- **En herdr,** ejecuta `herdr pane report-metadata … --display-agent "claude · c2"` para el nombre y, cuando el archivo de la conversación existe y pertenece a la cuenta, `herdr pane report-agent-session … -- ccam run c2 --resume <id> …` para el comando de restauración.
- **En la app de Herdr,** ejecuta `hc label <terminal> ccam.account=c2` y escribe un registro de restauración para el mismo comando en la terminal de Claude Code. El registro se firma con el token propio de la terminal, así que la app lo acepta solo de un programa que se ejecute en esa terminal.

Cada llamada a `herdr` o `hc` dispone de 2 segundos, se ignora cualquier fallo y el hook nunca imprime nada, así que un programa ausente o lento nunca se ve como un error del hook. Solo define el nombre, la etiqueta y el comando de restauración. El estado que se muestra para Claude Code (working, idle, blocked) sigue siendo de herdr y de la app: ccam nunca lo informa. Cuando Claude Code sale, ambos olvidan el comando de restauración. Enviarlo de nuevo en cada turno es inofensivo y es así como un informe rechazado recibe otro intento.

## Páginas relacionadas

- [Cambiar de cuenta](/features/launch)
- [Subagentes en otras cuentas: en herdr](/features/agent#in-herdr)
- [Elegir una cuenta para scripts](/features/pick)
- [Continuar al llegar al límite](/features/next)
- [Instalar ccam](/docs/install)
