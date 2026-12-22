---
title: Skills y plugins
metaTitle: Skills y plugins de ccam para Claude Code
description: Instala los plugins de ccam para Claude Code y descubre qué hace cada skill y cada comando, cuándo usarlo y qué decirle a Claude para iniciarlo.
updated: 2026-12-22
order: 7
translation: machine
sourceHash: "834faec1b4ae"
---

`ccam` es un comando que escribes en una terminal. Sus plugins lo traen a Claude Code, de modo que puedes pedir las cosas con tus propias palabras: "¿qué cuenta tiene margen?", "usa mis otras cuentas para esto", "¿por qué falta este skill aquí?" Claude ejecuta entonces el comando `ccam` adecuado por ti.

Hay tres plugins. La mayoría de la gente solo necesita el primero.

| Plugin | Para qué sirve | Qué agrega |
| --- | --- | --- |
| `ccam` | Trabajar con tus cuentas desde dentro de Claude Code | el skill `ccam`, `/ccam:usage`, `/ccam:switch`, `/ccam:ext`, `/ccam:agent-driven-development` y una notificación al llegar a un límite de uso |
| `ccam-agents` | Ver los agentes que trabajan para tu sesión | un panel junto a la conversación, `/ccam-agents` |
| `ccam-herdr` | Usar ccam en herdr o en la app de Herdr | los nombres de las cuentas en la barra lateral de herdr y en las terminales de la app de Herdr, y conversaciones que vuelven tras un reinicio |

Un skill es un conjunto de instrucciones que Claude lee cuando tu petición coincide con él, así que no tienes que recordar su nombre. Lo que empieza por `/` lo escribes tú. Claude también puede iniciar `/ccam:usage`, `/ccam:ext` y `/ccam:agent-driven-development` por su cuenta cuando tu petición encaja. `/ccam:switch` solo se ejecuta cuando lo escribes tú.

## ¿Cuál necesito?

| Quieres | Usa |
| --- | --- |
| ver qué cuenta tiene margen | [`/ccam:usage`](#ccam-usage-see-every-account-s-usage), o pregúntale a Claude |
| continuar esta conversación en otra cuenta | [`/ccam:switch`](#ccam-switch-continue-on-another-account) |
| que tus otras cuentas hagan partes de una tarea grande | [el skill `ccam`](#the-ccam-skill-ask-in-plain-words): "usa mis otras cuentas para esto" |
| ejecutar un plan escrito, con una revisión después de cada tarea | [`/ccam:agent-driven-development`](#ccam-agent-driven-development-carry-out-a-plan) |
| averiguar por qué falta un skill o un servidor MCP en una cuenta | [`/ccam:ext`](#ccam-ext-find-out-what-is-missing) |
| ver qué agentes se están ejecutando, y con qué cuenta | [`ccam-agents`](#the-ccam-agents-plugin-watch-the-agents) |
| distinguir tus cuentas en herdr o en la app de Herdr | [`ccam-herdr`](#the-ccam-herdr-plugin-names-and-restores) |

## Instalar los plugins

Primero necesitas ccam ([Instalar ccam](/docs/install)), y `ccam` tiene que estar en el `PATH` que ve Claude Code. Los comandos de abajo requieren Claude Code 2.1.292 o posterior; `claude update` instala la versión más reciente.

### 1. Instalar

Inicia Claude Code con ccam, por ejemplo con `ccam work`, y escribe esto en su prompt:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Agrega los otros dos solo si los quieres:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

```text
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

También puedes instalar desde un shell. ccam pasa a Claude Code todo lo que va después del nombre de la cuenta:

```sh
ccam work plugin install ccam --marketplace jhyunwoo/ccam
```

Una sesión que ya estaba abierta puede no cargar el plugin hasta que la inicies de nuevo.

### 2. Comprobar qué cuentas lo tienen

Las cuentas que comparten las extensiones y `settings.json` a través de un grupo, como hace el grupo `default`, cargan todas un plugin que instalaste una sola vez. `ccam ext` muestra quién lo tiene:

```console
$ ccam ext
Plugins
             personal  work     side
  ccam@ccam  default   default  -
```

`default` significa que la cuenta recibe el plugin de ese grupo, y `account` significa que lo tiene en su propia carpeta. `-` significa que no tiene el plugin: inicia esa cuenta (`ccam side`) e instálalo también allí. `(off)` significa que está instalado pero desactivado; actívalo con `/plugin` en una sesión de esa cuenta.

### 3. Actualizar o quitar

Para obtener una versión nueva, escribe `/plugin`, abre el plugin en la pestaña **Installed** y elige **Update now**, o ejecuta esto en un shell:

```sh
ccam work plugin update ccam@ccam
```

Los plugins vienen del mismo repositorio que ccam, y un skill nuevo puede usar una opción nueva de ccam, así que ejecuta también `ccam update`.

Para quitar un plugin, escribe esto en una sesión. Para desactivarlo por un tiempo, usa la pestaña **Installed**.

```text
/plugin uninstall ccam@ccam
```

Inicia la sesión de nuevo después de una actualización. Las cuentas que comparten el plugin a través de un grupo comparten también estos cambios: lo que actualices, desactives o quites en una de ellas cambia para todas.

## El skill ccam: pide con tus propias palabras

Es el skill que más usarás, y no lo llamas tú. Claude lo lee cuando hablas de tus cuentas, de un límite de uso o de trabajo en paralelo. Le enseña a Claude qué comando `ccam` responde a tu pregunta y cuáles debe dejarte a ti.

**Úsalo cuando**

- vas a empezar algo grande y quieres saber qué cuenta tiene margen para ello;
- una tarea es tan grande que agotaría el límite de 5 horas de esta cuenta;
- tienes varios trabajos independientes, como pruebas que arreglar en tres paquetes;
- quieres una segunda opinión sobre un cambio, de un agente que no ha visto tu conversación;
- un skill o un servidor MCP funciona en una cuenta pero no en otra.

**Qué decir**

```text
Which of my accounts has the most room right now?
```

```text
Use my other accounts for this: review internal/api, internal/db and internal/web
separately, then give me one list of problems.
```

```text
Have an agent on another account review my uncommitted changes. It should only read.
```

Para la segunda y la tercera petición, Claude inicia agentes con [`ccam agent`](/features/agent). Cada uno se ejecuta con otra de tus cuentas, en la misma carpeta y con el mismo modo de permisos que tu sesión, y su uso se descuenta de esa cuenta. Claude espera sus respuestas y las reúne.

**Antes de repartir el trabajo**

- **Deja que los agentes hagan cambios.** Un agente no puede pedirte permiso. En el modo de permisos predeterminado puede leer, pero no puede cambiar archivos ni ejecutar pruebas. Si debe hacerlo, cambia antes tu sesión a `acceptEdits` o `auto` con Shift+Tab. En `acceptEdits`, un agente ejecuta solo los comandos que permitan tus reglas `permissions.allow`.
- **Averigua qué cuentas pueden ayudar.** ccam usa solo cuentas del mismo tipo: desde un asiento de Team o Enterprise, otros asientos de la misma organización; desde un plan personal, tus otros planes personales. Las cuentas con clave de API no se usan.
- **Revisa los términos.** Ejecutar trabajo en otro asiento puede infringir los términos de Anthropic. Lee antes las [preguntas frecuentes](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts).

Para que Claude haga esto sin que se lo pidas cada vez, escríbelo en tu `CLAUDE.md`:

```markdown
For big tasks, hand independent parts to my other accounts with `ccam agent`.
```

**Qué tener en cuenta**

- Un agente no ve tu conversación. Claude le escribe una tarea que se entiende por sí sola, así que cuanto más claro digas lo que quieres, mejor será el resultado.
- Los agentes que cambian el mismo archivo a la vez se sobrescriben entre sí. Pide partes que no se solapen.
- En herdr y en la app de Herdr, cada agente se abre en un panel o una terminal propios. Allí puedes responder sus preguntas de permisos, y además puede ejecutarse con la cuenta que estás usando.
- Repartir el trabajo cuesta algo de tiempo y de uso. Para una tarea pequeña, deja que Claude la haga directamente.
- El skill hace que Claude sugiera los comandos que inician sesión o mueven archivos, como `ccam add`, `ccam login` o `ccam migrate`, en lugar de ejecutarlos. También le indica a Claude que nunca active por ti el [cambio automático de cuenta](/features/auto-switch).

## /ccam:usage: ver el uso de todas las cuentas

Claude consulta el uso de 5 horas y el semanal de todas tus cuentas y te dice, en una o dos frases, cuál tiene más margen, cuáles están cerca de un límite y cuándo se restablece ese límite.

**Úsalo cuando** quieras comprobarlo rápido sin salir de la conversación: antes de una tarea larga, antes de repartir trabajo entre otras cuentas, o cuando las respuestas empiecen a mencionar un límite.

```text
/ccam:usage
```

**Qué tener en cuenta**

- Para ver la tabla completa, escribe `! ccam usage` en el prompt de Claude Code o ejecuta `ccam usage` en un shell. Esto funciona también en el límite, cuando Claude ya no puede escribir un resumen.
- Para tener los números siempre a la vista, ponlos en la [línea de estado](/features/usage#usage-in-the-status-line).

## /ccam:switch: continuar en otra cuenta

Pasa esta conversación a otra cuenta. Sigues donde lo dejaste, con toda la conversación.

**Úsalo cuando**

- esta cuenta llegó a su límite, o está a punto de hacerlo, y no quieres esperar al restablecimiento;
- empezaste una conversación con la cuenta equivocada y quieres seguir con la correcta. El original se queda en la primera cuenta, salvo que las dos cuentas compartan su historial.

```text
/ccam:switch
/ccam:switch side
```

Después escribe `/exit` y ejecuta esto en la misma carpeta:

```sh
ccam next --continue
```

Si no indicaste ninguna cuenta, ccam toma la siguiente por orden, aunque esté casi llena. Para ir a la que tiene más margen, ejecuta esto en su lugar:

```sh
ccam next --auto --continue
```

**Qué tener en cuenta**

- Funciona también en el límite, porque termina el turno antes de enviar nada a Claude.
- Solo puedes ejecutarlo tú. Claude no puede cambiar de cuenta por sí mismo con este comando.
- ccam pregunta antes cuando la cuenta que indicas está fuera de la organización de esta conversación, por ejemplo un plan personal cuando trabajas con un asiento de Team.
- Con `relay = true` en `config.toml`, ccam hace el `/exit` y el segundo comando por ti en Linux y macOS ([Relevo](/features/next#relay)).
- Para una conversación muy larga, `ccam next --continue --brief` inicia una nueva a partir de un resumen, lo que cuesta mucho menos a la otra cuenta.

El plugin también te avisa cuando una sesión se detiene en un límite, con una notificación de escritorio en las terminales que la admiten. Consulta [Continuar al llegar al límite](/features/next#inside-claude-code).

## /ccam:ext: descubrir qué falta

Claude comprueba qué skills, comandos, plugins, servidores MCP y hooks carga cada cuenta y de dónde viene cada uno. Después te dice qué está roto y qué comando lo arregla.

**Úsalo cuando**

- un skill, un comando o un servidor MCP funciona en una cuenta pero no en otra;
- acabas de instalar algo y quieres saber qué cuentas lo recibieron;
- un servidor MCP te pide volver a iniciar sesión en una cuenta.

```text
/ccam:ext
```

**Qué tener en cuenta**

- Solo mira. Para ver la lista completa, ejecuta `ccam ext` en un shell. Para reparar enlaces rotos, ejecuta `ccam doctor --fix`; para compartir un servidor que una cuenta agregó por su cuenta, ejecuta `ccam mcp import <account> <server>`.
- [Inspeccionar extensiones](/features/ext) explica cada columna y cada problema que puede informar.

## /ccam:agent-driven-development: ejecutar un plan

Ejecuta un plan de implementación escrito, tarea por tarea, con tus otras cuentas. En cada tarea, un agente escribe el código, lo prueba y hace el commit, y otro agente lo revisa. Los problemas importantes se corrigen y se vuelven a revisar antes de que empiece la tarea siguiente, en hasta cinco rondas. Los pequeños, y los que sigan abiertos después, se anotan para el final, cuando un agente más revisa toda la rama.

**Úsalo cuando**

- tienes un plan con varias tareas que no dependen mucho unas de otras;
- el trabajo es demasiado largo para el límite de una sola cuenta;
- quieres que cada paso lo revise un agente que no lo escribió.

**Usa otra cosa cuando** todavía no haya un plan (pide primero a Claude que escriba uno), el cambio sea pequeño o las tareas estén tan enredadas que haya que hacerlas de una vez. Una revisión después de cada tarea cuesta más uso que hacerlo todo en una sola conversación.

**Cómo usarlo**

1. Ten un plan en un archivo, en un repositorio git con al menos un commit. Cada tarea necesita un encabezado como `## Task 1: Add the parser`, con la palabra inglesa `Task`. Puedes pedírselo a Claude: `Write an implementation plan to docs/plan.md, with a heading "## Task N: …" for each task.`
2. Lee el plan y corrígelo. Después, Claude lo recorre sin preguntar en cada paso.
3. Cambia el modo de permisos a `acceptEdits`, `auto` o `bypassPermissions` con Shift+Tab. Los agentes reciben el mismo modo que tu sesión, y en el modo predeterminado no pueden cambiar archivos. En `acceptEdits`, las cuentas necesitan además reglas `permissions.allow` para tus comandos de prueba y de commit.
4. Inícialo:

```text
/ccam:agent-driven-development docs/plan.md
```

**Qué tener en cuenta**

- Trabaja en un worktree de git aparte o en una rama, no en `main`, salvo que lo aceptes.
- Se detiene y pregunta antes de lo que no se puede deshacer, de lo que afecta a la seguridad o de lo que va más allá de su rama, como un merge o un push a una rama compartida, y también cuando el plan es demasiado poco claro para seguirlo. Todo lo demás lo decide por sí mismo. Al final enumera esas decisiones y pregunta qué hacer con la rama.
- El avance se guarda en `.ccam/add/` de tu repositorio, que git ignora. Para continuar después de una pausa, escribe el mismo comando en la misma carpeta.
- Pueden ayudar las mismas cuentas que con [el skill `ccam`](#the-ccam-skill-ask-in-plain-words), y rigen los mismos términos.
- Cuando ninguna otra cuenta tiene margen, el subagente de la propia sesión hace ese paso.
- Está adaptado de un skill del plugin superpowers (desarrollo con subagentes). No necesitas ese plugin.

## El plugin ccam-agents: ver los agentes

Abre un panel junto a la conversación que muestra, como un árbol, los agentes que trabajan para esta sesión: los agentes de tus otras cuentas, con la cuenta con la que se ejecuta cada uno, y los subagentes del propio Claude Code. Cada uno tiene su estado, cuánto tiempo lleva en marcha y su tarea. La línea de estado indica cuántos se están ejecutando.

**Úsalo cuando** repartas trabajo entre varios agentes a la vez, o ejecutes un plan, y quieras ver qué está pasando sin preguntarle a Claude.

```text
/ccam-agents
```

**Qué tener en cuenta**

- El panel se abre solo con el primer agente cuando la terminal tiene al menos 144 columnas de ancho. El comando lo abre con cualquier ancho.
- Necesita una versión de Claude Code compatible con los mods. Sin ella, `ccam agent --list` imprime los agentes que se ejecutaron en tus otras cuentas.
- [Panel de agentes](/docs/install#agents-pane) explica los símbolos.

## El plugin ccam-herdr: nombres y restauración

Es para quienes ejecutan varias sesiones en paralelo en herdr o en la app de Herdr. La barra lateral de herdr muestra con qué cuenta se ejecuta cada sesión. La app de Herdr guarda la cuenta como una etiqueta de la terminal, que imprime `hc get $HC_TERMINAL_ID`; su barra lateral no la muestra. Tras un reinicio, una sesión que ha terminado al menos un turno vuelve con la misma cuenta, en la misma conversación (no en la app de Herdr en Windows).

**Úsalo cuando** mantengas varias cuentas abiertas a la vez en herdr o en la app de Herdr. Fuera de esos dos programas no hace nada.

No hay ningún comando que escribir: funciona desde la próxima sesión que inicies con `ccam <name>`. [Usar herdr y la app de Herdr con ccam](/guides/herdr) indica las versiones que necesita y cómo comprobar que funciona.

## Todo junto

**Antes de una tarea grande.** Escribe `/ccam:usage`. Si esta cuenta está casi llena, empieza el trabajo en otra (`ccam side`), o pide a Claude que reparta el trabajo entre tus otras cuentas.

**Un límite en medio del trabajo.** Escribe `/ccam:switch`, luego `/exit` y después ejecuta `ccam next --auto --continue`. Para que ccam haga todo esto por ti, lee antes sobre el [cambio automático de cuenta](/features/auto-switch), incluido lo que dicen los términos de Anthropic.

**Una función que lleva todo el día.** Pide a Claude un plan, léelo y ejecuta `/ccam:agent-driven-development`. Con `ccam-agents` instalado, puedes seguir el avance en el panel.

**Un servidor MCP nuevo que solo tiene una cuenta.** Escribe `/ccam:ext` y ejecuta el comando que Claude sugiera.

## Si un skill no reacciona

1. Escribe `/` y busca `ccam:` en la lista. Si no aparece nada, el plugin no está cargado: ejecuta `ccam ext` en un shell y mira la parte `Plugins`.
2. Inicia la sesión de nuevo. Un plugin instalado o actualizado mientras estaba abierta puede no haberse cargado todavía.
3. Escribe `! ccam version` en el prompt de Claude Code. Si no se encuentra el comando, agrega la carpeta de ccam al `PATH` ([Instalar ccam](/docs/install)) e inicia Claude Code de nuevo.
4. Si Claude hace el trabajo por sí mismo aunque querías que lo hicieran tus otras cuentas, díselo por su nombre: "usa `ccam agent`". También puedes escribir `/ccam:ccam` para que Claude lea el skill.
5. Ejecuta `ccam doctor`. Encuentra problemas en los enlaces, los inicios de sesión y las rutas de los plugins.
