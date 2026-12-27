---
title: "ccam y otros selectores de cuentas de Claude Code"
description: "ccam frente a Paradev, claude-swap, CCS, clausona, clauth, CAAM, cux y otros selectores de cuentas de Claude Code: funciones, precio, velocidad y mejor uso."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "3ca94f6b28a7"
---

Las herramientas para cambiar de cuenta en Claude Code siguen uno de dos enfoques. La mayoría intercambia el inicio de sesión dentro de la única carpeta `~/.claude`, de modo que solo hay una cuenta activa en cada momento. Otras, entre ellas ccam, dan a cada cuenta su propia carpeta con `CLAUDE_CONFIG_DIR`, de modo que todas las cuentas mantienen la sesión iniciada y varias pueden ejecutarse a la vez. ccam agrega configuración y servidores MCP compartidos, y continúa una conversación en la carpeta de otra cuenta. Paradev es una app de escritorio para ejecutar muchos agentes de programación, y el cambio de cuenta es una de sus funciones.

En resumen: ccam es lo más adecuado si usas Claude Code en una terminal con varias cuentas y lo quieres gratis, sin registro y, de forma predeterminada, sin nada ejecutándose a su lado. Paradev conviene más si quieres una sola app para Claude Code, Codex y otros agentes. Una herramienta que intercambie el inicio de sesión conviene si una sesión en curso debe cambiar de cuenta antes de llegar al límite. [¿Cuál te conviene?](#which-one-fits) da los detalles.

## ¿Intercambiar un inicio de sesión o usar carpetas separadas?

**Intercambiar el inicio de sesión** mantiene una sola configuración, un solo conjunto de servidores MCP y un solo historial, porque solo hay una carpeta. El cambio es rápido, y una sesión en curso puede tomar el inicio de sesión nuevo, aunque las versiones recientes de Claude Code pueden retener esa sesión hasta que confirmes el cambio de cuenta. Pero solo hay una cuenta activa en cada momento, y es la misma para todas las terminales y todos los editores.

Para hacer el intercambio, la herramienta guarda una copia del inicio de sesión de cada una de las demás cuentas y la coloca en su sitio cuando hace falta. Claude Code reemplaza el token de actualización de un inicio de sesión al renovarlo, así que cada copia guardada tiene que mantenerse sincronizada con las sesiones en ejecución. Las cuentas que pierden la sesión o necesitan volver a hacer `/login` después de un cambio están entre los problemas que estos proyectos corrigen con más frecuencia.

**Las carpetas separadas** son el método que [describe la documentación de Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Todas las cuentas mantienen la sesión iniciada, y puedes tener abiertas a la vez una sesión de trabajo y otra personal. Cada inicio de sesión se queda en su carpeta, donde Claude Code lo renueva como siempre. El precio es que cada carpeta empieza con su propia configuración, sus propios servidores MCP y su propio historial, salvo que una herramienta los comparta.

## Comparación de las herramientas

Datos tomados de la documentación y el código fuente de cada proyecto el 26 de diciembre de 2026. Ninguna de las otras herramientas se instaló ni se ejecutó para esta página.

| Herramienta | Enfoque | Varias cuentas a la vez | Uso de 5 horas y semanal | Al llegar a un límite | Plataformas |
| --- | --- | --- | --- | --- | --- |
| ccam | Carpetas separadas | Sí | Sí, `ccam usage` | Una notificación de escritorio, con el plugin de ccam; `ccam next --auto --continue` lleva la conversación a la cuenta con más margen, con o sin historial compartido; `/ccam:switch` la pasa a la cuenta que indiques o a la siguiente; el `auto_switch` opcional (Linux, macOS) la mueve por sí solo; `ccam --fallback` repite los trabajos `-p`; `ccam pick` reparte los workers | Linux, macOS, Windows |
| [Paradev](https://paradev.com) | App de escritorio; una carpeta por cuenta, o inicios de sesión guardados en el router de Paradev | Sí | Sí, en la app | Cuentas Local: los agentes nuevos se inician con la primera cuenta de tu orden que tenga margen, y en un chat detenido eliges **Switch account**; cuentas Managed: su router las prueba en orden | macOS; Linux (experimental) |
| [claude-swap](https://github.com/realiti4/claude-swap) | Intercambia el inicio de sesión; carpetas separadas con `cswap run` | Sí, con `cswap run` | Sí | `cswap auto` cambia el inicio de sesión al superar un umbral (90 % de forma predeterminada); la sesión en curso continúa cuando confirmas, o sin preguntar si desactivas esa comprobación | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Carpetas separadas; un proxy local para las cuentas en pool | Sí | En parte: su app de la barra de menús de macOS; para las cuentas del proxy, también un comando y el panel web | Las cuentas agregadas al proxy se hacen cargo unas de otras; las cuentas con carpeta propia, no | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Carpetas separadas | Sí | Sí | Las rutas eligen una cuenta con cuota antes de que empiece `clausona run`, pueden esperar a un restablecimiento y reparten cuentas distintas entre los workers; una sesión en curso se queda como está | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Intercambia el inicio de sesión; carpetas separadas con `clauth start` | Sí, con `clauth start` | Sí | Cadena de respaldo opcional que cambia poco antes del límite, mientras se ejecuta su app de terminal o su daemon | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Intercambia el inicio de sesión, o perfiles aislados | Sí, con perfiles aislados | Sí | `caam run` reintenta los comandos no interactivos con otra cuenta | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Intercambia el inicio de sesión y envuelve `claude` | No, una sola cuenta activa | Sí | Intercambia el inicio de sesión, reinicia Claude Code y reanuda la misma conversación | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Intercambia el inicio de sesión | No | Sí | Cambio opcional al superar un umbral | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Intercambia el inicio de sesión | No | Sí | Cambio opcional al llegar al 100 % | macOS |

ccswap es una bifurcación de claude-swap que también gestiona inicios de sesión de Codex. [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) y [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) también dan a cada cuenta su propia carpeta. Varias de estas herramientas sirven además para otros agentes de programación, como Codex o Gemini.

## Precio y licencia

| Herramienta | Precio | Licencia | Registro con el desarrollador |
| --- | --- | --- | --- |
| ccam | Gratis, todas las funciones | MIT | No |
| Paradev | Plan Free: app de escritorio, línea de comandos y espacios de trabajo locales, con varias cuentas. [Planes de pago](https://paradev.com/pricing): Pro, $20 por usuario al mes ($16 con facturación anual), agrega acceso remoto, apps para el teléfono, automatizaciones y espacios de trabajo en la nube; Team, $60 ($54 con facturación anual); Ultra, $200; Enterprise, bajo petición | MIT | Sí, con GitHub o Google, también en el plan Free |
| claude-swap, CCS, clausona, clauth, CCSwitcher | Gratis | MIT | No |
| CAAM | Gratis | MIT con una cláusula adicional que no concede derechos a OpenAI ni a Anthropic | No |
| cux | Gratis | GPL-3.0 | No |
| Claude Switcher | Gratis | MIT según su README; el repositorio no tiene archivo de licencia | No |

Tus suscripciones de Claude se pagan a Anthropic en todos los casos. Ninguna herramienta de esta página incluye uso de Claude.

## Función por función

"–" significa que ni la documentación ni el código fuente muestran la función. Las condiciones están en la celda.

| Función | ccam | Paradev | claude-swap | CCS | clausona | clauth | CAAM | cux | CCSwitcher | Claude Switcher |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Varias cuentas a la vez | Sí | Sí | Sí | Sí | Sí | Sí | Sí | No | No | No |
| Mueve por sí solo una sesión en curso | Opcional, al llegar al límite (Linux, macOS) | Cuentas Managed, mediante su router | Opcional | Cuentas del proxy | – | Opcional | Opcional, en tmux o WezTerm | Sí | Opcional | Opcional |
| Cambia una sesión en curso antes del límite | No | – | Sí | – | – | Sí | – | Con un umbral más bajo | Sí | – |
| Misma conversación en la siguiente cuenta | Sí, como copia si no hay historial compartido | Sí | Sí | Con historial compartido | Con historial compartido | Sí | Con historial compartido | Sí | Sí | Sí |
| Repite un trabajo `claude -p` al llegar al límite | Sí | – | – | – | – | – | Sí | – | – | – |
| Elige una cuenta con margen para un agente o script nuevo | Sí, según el uso | Sí, en tu orden | Sí, cambiando el inicio de sesión | Cuentas del proxy | Sí, según el uso | Sí | Sí, según el uso | – | – | – |
| Elegir qué elementos comparten las cuentas | Cada elemento, por grupo | Lista fija | Configuración e historial | Configuración e historial | Historial | Todo o nada | Extensiones, una por una | Una carpeta | Una carpeta | Una carpeta |
| Una cuenta por carpeta de proyecto | Sí | – | Sí | – | Sí | – | Sí | Sí | – | – |
| Claves de API | Sí | Sí | Sí, no con `cswap run` | Sí | Sí | Sí | Sí | – | – | – |
| Recuento de tokens o costes | Tokens; costes con ccusage | Ambos | Tokens | Ambos | Ambos | Ambos | Ambos | Tokens | Ambos | – |
| Otros agentes de programación | No | Codex y muchos más | No | Codex, Droid | Codex | Codex | Codex, Gemini y más | – | No | Codex |
| Interfaz además de los comandos | Panel en la terminal, barra de menús con SwiftBar | App de escritorio | Panel en la terminal, barra de menús | Panel web, barra de menús | Panel en la terminal | Panel en la terminal | Paneles en la terminal y web | – | Barra de menús, widgets | Barra de menús |
| Crea un worktree de git por agente | Solo en las sesiones de Remote Control | Sí | Solo en las sesiones de Remote Control | – | Con sus plugins | – | – | – | – | – |
| Salida JSON para scripts | Sí | Sí | Sí | Sí | Sí | Sí | Sí | Algunos comandos | – | – |

## Qué ofrece cada herramienta y si ccam lo tiene

| Herramienta | En qué destaca | En ccam |
| --- | --- | --- |
| Paradev | Una sola ventana para muchos agentes: un worktree por tarea, diffs y pull requests, espacios de trabajo en la nube, apps para el teléfono, automatizaciones | Varias cuentas, su uso, y la configuración y el historial compartidos: sí. Desde un teléfono: con [Remote Control de Claude Code](/guides/remote-control). Worktrees, diffs, espacios de trabajo en la nube y automatizaciones: no |
| claude-swap | Cambia antes del límite; una ventana de Claude Desktop por cuenta; exportación e importación de cuentas | Una ventana de Claude Desktop por cuenta, con `ccam desktop` (macOS, Windows; experimental). Mueve una sesión solo después del límite; sin exportación |
| CCS | Modelos locales y de terceros, un panel web, un proxy que reparte las solicitudes | [Cuentas con clave de API](/features/api) para endpoints en el formato de Anthropic, un panel en la terminal; sin proxy |
| clausona | Rutas que eligen una cuenta en cada ejecución, servidores MCP activados o desactivados por cuenta, plugins que ejecutan flotas de workers | `ccam pick` y `ccam next --auto` eligen según el uso, los grupos deciden quién recibe los servidores MCP, [`ccam agent`](/features/agent) ejecuta subagentes en otras cuentas |
| clauth | Una cadena de respaldo, pasar un prompt a otra cuenta desde dentro de Claude Code, preguntas de permisos en el teléfono | `auto_switch` después del límite, `ccam agent`; desde el teléfono, con Remote Control |
| CAAM | Muchos agentes, reintentos de `claude -p`, periodos de enfriamiento y puntuaciones de estado, sincronización por SSH | Reintentos con `--fallback` y un registro de límite que omite las cuentas llenas; sin otros agentes ni sincronización |
| cux | Continúa por sí solo una sesión detenida, un pool de cuentas por proyecto, reintentos tras errores de la API | `auto_switch` y [una cuenta por carpeta](/features/folder); sin pools ni reintentos tras errores de la API |
| CCSwitcher, Claude Switcher | Uso y cambio de cuenta en la barra de menús de macOS | Uso en la terminal, el [panel](/features/dashboard) y la línea de estado de Claude Code, y en la barra de menús con `ccam menubar`, que necesita SwiftBar |

## Orca, T3 Code y cc-switch

Estas tres aplicaciones de escritorio hacen mucho más que cambiar de cuenta, por eso no están en las tablas de arriba. Todas son gratuitas, tienen licencia MIT y funcionan en macOS, Windows y Linux. Los datos se tomaron de su propia documentación y de su código fuente el 26 de diciembre de 2026; no se instaló ni se ejecutó ninguna.

- **[Orca](https://github.com/stablyai/orca)** ejecuta muchos tipos de agentes en una sola ventana y tiene una aplicación para teléfono. Cada cuenta de Claude que agregas recibe su propia carpeta, y elegir otra cuenta se aplica a las sesiones nuevas. Muestra el uso de todas las cuentas y puede pasar una sesión a la siguiente al llegar a un límite; la documentación lo describe para Codex, y el código fuente también abarca Claude. Envía datos de uso con identificadores aleatorios, a menos que lo desactives.
- **[T3 Code](https://github.com/pingdotgg/t3code)** controla Claude Code, Codex y otros agentes desde el escritorio, el navegador o el teléfono. Para una segunda cuenta de Claude, creas una carpeta, inicias sesión en ella con `CLAUDE_CONFIG_DIR` y la agregas en los ajustes. Una conversación se queda en la carpeta donde empezó, y a propósito no hay cambio automático de cuenta. Envía algunos datos de uso, a menos que lo desactives.
- **[cc-switch](https://github.com/farion1231/cc-switch)** cambia el proveedor y el modelo que usan Claude Code, Codex y otras herramientas. Con varias suscripciones de Claude, o bien intercambia el inicio de sesión para todas las terminales y editores a la vez, o bien abre una terminal en la carpeta propia de una cuenta. Muestra la cuota que queda y, por diseño, no cambia de cuenta cuando una se está agotando.

ccam se ocupa solo de las cuentas, en la terminal que ya usas: comparte la configuración elemento por elemento, continúa una conversación con otra cuenta y elige cuentas para los scripts. Si quieres una aplicación en torno a tus agentes, elige Orca o T3 Code; si cambias a menudo de proveedor y de modelo, cc-switch.

## ¿Paradev o ccam?

Paradev (antes Superset) es un espacio de trabajo, y ccam es un lanzador. Ambos pueden dar a cada cuenta su propia carpeta, mostrar el uso de 5 horas y semanal de cada cuenta, compartir configuración, extensiones y servidores MCP, y continuar una conversación con otra cuenta. Se diferencian en lo siguiente:

- **Dónde trabajas.** El orden de cuentas de Paradev se aplica a los agentes que se inician a través de Paradev: en su app, en sus terminales o con su línea de comandos. ccam funciona en cualquier terminal y en scripts, también en Windows.
- **Al llegar a un límite.** Con las cuentas Local, Paradev inicia los agentes nuevos con la primera cuenta de tu orden que tenga margen, y el chat detenido lo mueves tú. Con las cuentas Managed, su router las prueba en orden. ccam elige según el margen de cada cuenta, repite los trabajos `claude -p` con `--fallback` y mueve por sí mismo una sesión detenida si activas `auto_switch` (Linux, macOS).
- **Adónde van los inicios de sesión.** El formulario de Paradev para agregar una cuenta empieza en **Managed**, que guarda el inicio de sesión en el router de Paradev para que también funcione en los espacios de trabajo en la nube. Según las [notas para desarrolladores de Paradev](https://github.com/ParadevAI/Paradev/blob/4e4809569259cf7e92ab67707d2b4f73b6a220aa/docs/agent-tooling.md), las solicitudes de Claude Code pasan entonces por ese router, aunque sus preguntas frecuentes dicen que Paradev nunca actúa como proxy de las llamadas al modelo. **Local** deja el inicio de sesión en tu computadora. Con ccam, el inicio de sesión siempre se queda en tu computadora, y las solicitudes van directamente al endpoint de la cuenta.
- **Qué se comparte.** Paradev comparte una lista fija. En ccam eliges elemento por elemento y cuenta por cuenta.
- **Registro y telemetría.** Paradev exige iniciar sesión y envía datos de uso a menos que lo desactives. ccam no tiene ninguna de las dos cosas.
- **Todo lo que rodea al agente.** Los worktrees, los diffs, las pull requests, un navegador, los espacios de trabajo en la nube y las apps para el teléfono están en Paradev y no en ccam.

## Cómo están hechas

| Herramienta | Escrita en | Mientras se ejecuta Claude Code | Copia inicios de sesión de un sitio a otro | Qué pueden compartir las cuentas |
| --- | --- | --- | --- | --- |
| ccam | Go, un único binario estático | Nada, de forma predeterminada: ccam se reemplaza por `claude` (en Windows, donde eso no es posible, espera a que Claude Code termine); con `relay` o `auto_switch` activados, ccam sigue ejecutándose junto a las sesiones interactivas, y con `--fallback` y `ccam agent` se queda como proceso padre | No | Grupos: cada uno indica los elementos que comparte y sus cuentas; una cuenta puede estar en varios |
| Paradev | TypeScript, una app de escritorio (Electron) | La app y su servicio en segundo plano; las cuentas Managed agregan el router de Paradev | Cuentas Local: no; las cuentas Managed se guardan en el router | Una lista fija de `~/.claude`: configuración, `CLAUDE.md`, extensiones, servidores MCP, historial |
| claude-swap | Python 3.12+, se instala con uv o pipx | Nada con `cswap run` (en Windows espera a Claude Code); `cswap auto` y la app de la barra de menús siguen ejecutándose | Sí, cuando intercambia el inicio de sesión y hacia las carpetas de `cswap run` | Con `cswap run`: configuración, `CLAUDE.md`, skills, comandos, agentes y reglas en bloque, sin los plugins; el historial se puede desactivar; servidores MCP copiados en cada inicio |
| CCS | Node.js 18+ o Bun | CCS se queda como proceso padre; los pools agregan un proxy local | No en sus carpetas de cuenta; los pools guardan sus propios inicios de sesión | Compartido o local según la cuenta, historial en grupos de contexto; servidores MCP copiados |
| clausona | TypeScript, Node.js 20+ | `claude` a secas pasa por una función del shell; `clausona run` mantiene Node como proceso padre; un proceso de Node en segundo plano después de cada salida | No, pero renueva por sí mismo los tokens de las cuentas inactivas para leer su uso | Todo salvo los archivos propios de cada cuenta, a partir de una principal; conversaciones opcionales; los servidores agregados con `claude mcp add` no se comparten |
| clauth | Rust | Con `clauth start`, clauth se queda como proceso padre; su app de terminal o su daemon para el cambio automático | Sí, cuando intercambia el inicio de sesión | Todo `~/.claude`, o nada |
| CAAM | Go | Depende del modo; un daemon opcional | Sí, en sus modos vault y shallow | Depende del modo: una sola carpeta, extensiones elegidas, o historial compartido con configuración separada |
| cux | Go | Un envoltorio permanece alrededor de `claude` | Sí | Todo: una sola carpeta |
| CCSwitcher, Claude Switcher | Apps de macOS (Swift, Python) | La app de la barra de menús | Sí | Todo: una sola carpeta |

## Velocidad y tamaño

Solo se midió ccam para esta página. Las demás cifras son las que publica cada proyecto y miden cosas distintas, así que no sirven para clasificar las herramientas. Los tamaños de descarga son los de la última versión el 26 de diciembre de 2026.

| Herramienta | Velocidad publicada | Descarga |
| --- | --- | --- |
| ccam | Unos 4 ms más en cada inicio | De 4 a 5 MB |
| Paradev | – | De 240 a 275 MB |
| claude-swap | – | Paquete de Python; requiere Python |
| CCS | – | Paquete de npm; requiere Node.js o Bun |
| clausona | Una décima de segundo o más al iniciarse clausona; `claude` a secas suele iniciarse sin ella, desde un script en caché | 1.5 MB; requiere Node.js |
| clauth | – | De 21 a 30 MB |
| CAAM | Unos 50 ms para cambiar un inicio de sesión | De 11 a 12 MB, comprimido |
| cux | Unos 2 segundos para reiniciar Claude Code con la siguiente cuenta | De 6.5 a 7 MB |
| CCSwitcher | – | 7.5 MB |
| Claude Switcher | – | 16 MB |

## Lo que ccam hace bien

### Los inicios de sesión se quedan donde los puso Claude Code

ccam nunca copia un inicio de sesión de Claude de un sitio a otro. El inicio de sesión de cada cuenta se queda en su carpeta, o en macOS en el elemento del Llavero propio de esa carpeta, y quien lo renueva es Claude Code. No hay ninguna copia guardada que pueda desincronizarse. Un `~/.claude` existente registrado con `ccam import` conserva el elemento del Llavero que usa `claude` a secas, así que la sesión sigue iniciada en ambos casos.

ccam renueva un token vencido solo en el panel y con `ccam usage --refresh`. Si el inicio de sesión está en el Llavero de macOS, inicia Claude Code un momento y hace que él renueve el token. Cualquier otro inicio de sesión lo renueva ccam por sí mismo, salvo en un `~/.claude` importado: antes toma un bloqueo, y se niega mientras esa cuenta esté en ejecución, sin importar cómo se haya iniciado Claude Code (incluidas las sesiones en segundo plano y su daemon), y mientras el propio Claude Code esté renovando ese inicio de sesión. Así, nunca rota un token mientras una sesión lo está usando.

### De forma predeterminada, no hay nada entre tú y Claude Code

ccam lee un archivo, comprueba sus enlaces y se reemplaza por `claude` (`exec`). De forma predeterminada, mientras trabajas no hay ningún proceso de ccam, envoltorio, proxy ni daemon: la entrada estándar, las señales y el código de salida son de Claude Code, y sus solicitudes van directamente a Anthropic. Como Windows no puede reemplazar un proceso, allí ccam inicia Claude Code en la misma consola y espera su código de salida, sin hacer nada más. Con `relay = true` o `auto_switch = true`, ccam sigue ejecutándose de la misma forma junto a las sesiones interactivas para poder continuar una conversación en otra cuenta; las solicitudes de Claude Code siguen yendo directamente a Anthropic.

Iniciar una cuenta así agrega unos 4 ms (menos de 6 ms en el percentil 95), con un pico de memoria de 12 MB ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) con hyperfine, 300 ejecuciones). En la misma computadora portátil, solo arrancar el intérprete de Python tarda 13 ms, y Node.js, 31 ms, antes de que un programa haga nada.

### Los grupos deciden qué se comparte

Los servidores MCP, `settings.json`, `CLAUDE.md`, las extensiones (agentes, comandos, skills, plugins) y el historial de conversaciones son cinco elementos independientes. Un grupo indica qué elementos comparte y qué cuentas contiene, así que dos cuentas de trabajo pueden compartir el historial en un grupo `work` mientras una cuenta personal conserva el suyo, y las tres comparten los mismos servidores MCP a través de `default`. `ccam group set work --add memory` actualiza todas las cuentas del grupo con un solo plan; el [panel](/features/dashboard) hace lo mismo con casillas y muestra en gris un elemento que una cuenta ya recibe de otro grupo.

- Los servidores MCP se pasan con `--mcp-config` al iniciar, por lo que, de forma predeterminada, un inicio nunca toca `.claude.json`, el archivo que Claude Code reescribe mientras se ejecuta. ccam solo escribe ahí en los pasos que lo anuncian, con el bloqueo de Claude Code y con una copia de seguridad: para Remote Control, después de preguntar; cuando una cuenta deja de compartir MCP o vuelve a compartirlo; cuando `ccam mcp` cambia servidores que se copiaron ahí; cuando copias servidores desde `~/.claude`, y con `ccam mcp import`. `ccam mcp add` agrega un servidor una sola vez para todo el grupo.
- Los demás elementos son enlaces a la carpeta del grupo, así que un cambio hecho en una cuenta aparece de inmediato en las demás. Al iniciar no se copia nada.
- Los inicios de sesión, `.claude.json` y el estado de ejecución nunca se comparten.

### Todo cambio se muestra antes y deja una copia de seguridad

`ccam group` y `ccam migrate` imprimen un plan y preguntan antes de mover nada. Si un archivo es distinto en una cuenta y en su grupo, tú eliges: conservar el del grupo, usar el tuyo o combinar el JSON; dentro de las carpetas se queda la copia del grupo, y el plan nombra los archivos que difieren. Los originales van a `.ccam-backup/<time>/`; al quitar una cuenta, se cierra su sesión y su carpeta va a una carpeta de papelera; y los archivos se reemplazan con un solo cambio de nombre, de modo que una escritura interrumpida deja el archivo anterior. `--dry-run` muestra lo que harían el inicio, el uso compartido, la migración, los atajos, las actualizaciones y las reparaciones. `ccam doctor --fix` repara los enlaces rotos y los permisos incorrectos.

### La misma conversación en la siguiente cuenta

`ccam next --auto --continue` consulta a la vez el uso de todas las cuentas, abre la que tiene más margen y continúa la conversación. Con el historial compartido, es la misma conversación; sin él, Claude Code la copia en la cuenta nueva (`--resume <file> --fork-session`), y ccam te dice cuántos tokens vuelve a leer la primera respuesta.

Cuando un límite detiene una sesión, el hook del plugin de ccam muestra una notificación en las terminales que admiten una, y `/ccam:switch` pasa la conversación a otra cuenta. De forma predeterminada, tú decides cuándo cambiar. Con `auto_switch` activado (Linux, macOS), ccam mueve la sesión por sí mismo, pero solo después de que Claude Code la haya detenido por un límite, y solo a una cuenta del mismo tipo que la que deja: otro asiento de la misma organización u otro plan personal ([detalles](/features/auto-switch)).

Nada vigila tu uso en segundo plano y, de forma predeterminada, las elecciones según el uso se quedan dentro de la misma organización de Team o Enterprise, o entre planes personales, siempre que ccam conozca los planes de ambas cuentas, así que una conversación de la empresa no acaba por accidente en una cuenta privada. Con `ccam statusline`, la línea de estado sugiere el comando cuando una cuenta llega al 90 %.

Como los scripts no pueden esperarte, `ccam --fallback work -p "…"` cambia de cuenta por ellos: cuando la cuenta llega a su límite, el mismo comando se vuelve a ejecutar con la cuenta que tiene más margen, y solo se imprime la salida de la ejecución que terminó. Un fallo que no se debe a un límite de uso se transmite tal cual. Para los workers en paralelo, `ccam pick` le da a cada uno una cuenta distinta con margen, y los dos comandos salen con el código 75 cuando a ninguna cuenta le queda margen.

### La cuenta adecuada en cada carpeta

`ccam folder work ~/code/company` hace que todos los inicios sin nombre de cuenta dentro de esa carpeta usen `work`, mientras el resto de tus proyectos siguen con la cuenta predeterminada. El ajuste está en el mismo `config.toml` que lee cada inicio, por lo que no cuesta tiempo.

### Un solo binario y descargas verificadas

ccam es un binario estático de unos 12 MB, sin entorno de ejecución que instalar, para Linux, macOS y Windows. Los scripts de instalación (`install.sh`, `install.ps1`) y `ccam update` comprueban cada descarga con las sumas de verificación SHA-256 de la versión, y ccam nunca se actualiza sin preguntar. No tiene telemetría: las únicas solicitudes que hace son las consultas de uso a Anthropic para tus cuentas (en paralelo, con un tiempo de espera de 3 segundos y una caché de 60 segundos), las renovaciones de inicios de sesión vencidos en el panel y con `ccam usage --refresh`, la comprobación en GitHub que hace el panel al abrirse por si hay una versión más reciente, y las descargas que tú pides. Con `usage_source = "claude"`, incluso esas consultas pasan por Claude Code, y ccam no envía ningún token.

## Dónde otras herramientas hacen más

- Paradev es un espacio de trabajo completo: crea worktrees, muestra diffs y pull requests, ejecuta agentes en la nube y tiene apps para el teléfono. ccam solo ejecuta Claude Code.
- claude-swap, clauth y CCSwitcher pueden cambiar el inicio de sesión bajo una sesión en curso antes de que la cuenta llegue a su límite, y cux, de forma predeterminada, reinicia la sesión con la siguiente cuenta. ccam cambia las ejecuciones `-p` con `--fallback`, y solo mueve por sí mismo una sesión interactiva con `auto_switch` activado (Linux, macOS) y después de que Claude Code la haya detenido por un límite; si no, la mueves tú, con la notificación al llegar al límite y `/ccam:switch`.
- En Windows sin el modo de desarrollador, ccam comparte carpetas, pero no archivos sueltos como `settings.json` (en ese caso, el primer `ccam add` solo comparte los servidores MCP y las extensiones); claude-swap y CCS, en cambio, los copian.
- CCSwitcher, Claude Switcher, claude-swap y CCS tienen una app propia en la barra de menús de macOS; el menú de ccam necesita SwiftBar.
- Paradev, CCS, clausona, CAAM, clauth, ccswap y Claude Switcher también gestionan Codex y otros agentes de programación.
- clausona, además, activa y desactiva servidores MCP por cuenta (ccam lo decide por grupo), calcula por sí mismo el coste local en tokens (ccam cuenta los tokens con `ccam tokens` y deja los costes a [ccusage](https://ccusage.com): `ccam ccusage`) e incluye plugins de Claude Code que ejecutan flotas de workers en tmux y otras terminales.
- CAAM, CCSwitcher y Claude Switcher se instalan con Homebrew, y clauth y CAAM firman las sumas de verificación de sus versiones. ccam también se instala con Homebrew, y comprueba las sumas de verificación, que no van firmadas.

## ¿Cuál te conviene?

Ninguna herramienta es la mejor para todos. Para ejecutar varias cuentas de Claude Code desde una terminal recomendamos ccam, pero lo hacemos nosotros, así que contrasta las tablas con lo que tú necesitas.

- **ccam**: varias cuentas a la vez, una sola configuración compartida, la misma conversación en la siguiente cuenta y, de forma predeterminada, nada ejecutándose junto a Claude Code. Gratis, sin registro, en Linux, macOS y Windows.
- **Paradev**: varios tipos de agentes en una sola app de escritorio, con worktrees y revisión de código, en macOS. Gratis para el trabajo local; el acceso remoto, las apps para el teléfono y la nube son de pago.
- **claude-swap, clauth o CCSwitcher**: una sesión en curso que cambia de cuenta antes del límite. claude-swap y clauth también pueden ejecutar varias cuentas a la vez; CCSwitcher es una app de la barra de menús de macOS con una sola cuenta activa.
- **CCS**: modelos locales y de terceros junto a tus cuentas de Claude, y Codex.
- **clausona, clauth o CAAM**: también cuentas de Codex, gestionadas desde una terminal.
- **[Alias simples del shell](/compare/aliases)**: dos cuentas sin compartir nada.

Que puedas usar más de una cuenta depende de los términos que rigen cada una. Léelos antes de empezar.

**Asientos de Team y Enterprise.** La selección automática de cuenta (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, la tecla `n` del panel y, si lo activas, [`auto_switch`](/features/auto-switch)) también cambia entre asientos de una misma organización de Claude Team o Enterprise, lo que puede infringir los términos de Anthropic. Lee las [preguntas frecuentes](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) y consúltalo con tu organización y con Anthropic antes de confiar en ella.
