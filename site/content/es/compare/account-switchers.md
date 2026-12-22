---
title: "ccam y otros selectores de cuentas de Claude Code"
description: "ccam frente a claude-swap, CCS, clausona, clauth, CAAM, cux y otras herramientas para cambiar de cuenta en Claude Code, y qué enfoque conviene en cada caso."
updated: 2026-12-22
order: 2
translation: machine
sourceHash: "a67314a8758c"
---

Las herramientas para cambiar de cuenta en Claude Code siguen uno de dos enfoques. La mayoría intercambia el inicio de sesión dentro de la única carpeta `~/.claude`, de modo que solo hay una cuenta activa en cada momento. Otras, entre ellas ccam, dan a cada cuenta su propia carpeta con `CLAUDE_CONFIG_DIR`, de modo que todas las cuentas mantienen la sesión iniciada y varias pueden ejecutarse a la vez. ccam agrega configuración y servidores MCP compartidos, y continúa una conversación en la carpeta de otra cuenta.

## ¿Intercambiar un inicio de sesión o usar carpetas separadas?

**Intercambiar el inicio de sesión** mantiene una sola configuración, un solo conjunto de servidores MCP y un solo historial, porque solo hay una carpeta. El cambio es rápido, y una sesión en curso puede tomar el inicio de sesión nuevo. Pero solo hay una cuenta activa en cada momento, y es la misma para todas las terminales y todos los editores.

Para hacer el intercambio, la herramienta guarda una copia del inicio de sesión de cada una de las demás cuentas y la coloca en su sitio cuando hace falta. Claude Code reemplaza el token de actualización de un inicio de sesión al renovarlo, así que cada copia guardada tiene que mantenerse sincronizada con las sesiones en ejecución. Las cuentas que pierden la sesión o necesitan volver a hacer `/login` después de un cambio están entre los problemas que estos proyectos corrigen con más frecuencia.

**Las carpetas separadas** son el método que [describe la documentación de Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Todas las cuentas mantienen la sesión iniciada, y puedes tener abiertas a la vez una sesión de trabajo y otra personal. Cada inicio de sesión se queda en su carpeta, donde Claude Code lo renueva como siempre. El precio es que cada carpeta empieza con su propia configuración, sus propios servidores MCP y su propio historial, salvo que una herramienta los comparta.

## Comparación de las herramientas

Datos tomados de la documentación y el código fuente de cada proyecto el 20 de octubre de 2026 (clausona: v0.12.0-beta). "No documentado" significa que el proyecto no lo indica, no que le falte la función.

| Herramienta | Enfoque | Varias cuentas a la vez | Uso de 5 horas y semanal | Al llegar a un límite | Plataformas |
| --- | --- | --- | --- | --- | --- |
| ccam | Carpetas separadas | Sí | Sí, `ccam usage` | Una notificación en la sesión; `ccam next --auto --continue` o `/ccam:switch` lleva la conversación a la cuenta con más margen, con o sin historial compartido; el `auto_switch` opcional (Linux, macOS) la mueve por sí solo; `ccam --fallback` repite los trabajos `-p`; `ccam pick` reparte los workers | Linux, macOS, Windows |
| [claude-swap](https://github.com/realiti4/claude-swap) | Intercambia el inicio de sesión; carpetas separadas con `cswap run` | Sí, con `cswap run` | Sí | `cswap auto` cambia el inicio de sesión al superar un umbral; la sesión en curso continúa | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Carpetas separadas | Sí | En parte | Los pools de cuentas pasan las solicitudes a la siguiente cuenta mediante un proxy local | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Carpetas separadas | Sí | Sí | Las rutas eligen una cuenta con cuota antes de cada ejecución, pueden esperar a un restablecimiento y reparten cuentas distintas entre los workers | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Intercambia el inicio de sesión; carpetas separadas con `clauth start` | Sí, con `clauth start` | Sí | Pasa a la siguiente cuenta de una cadena de respaldo | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Intercambia el inicio de sesión, o perfiles aislados | Sí, con perfiles aislados | Sí | `caam run` reintenta los comandos no interactivos con otra cuenta | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Intercambia el inicio de sesión y envuelve `claude` | No, una sola cuenta activa | Sí | Intercambia el inicio de sesión y reanuda la misma conversación | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Intercambia el inicio de sesión | No | Sí | Cambio opcional al superar un umbral | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Intercambia el inicio de sesión | No | Sí | Cambio opcional al llegar al 100 % | macOS |

ccswap es una bifurcación de claude-swap que también gestiona inicios de sesión de Codex. [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) y [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) también dan a cada cuenta su propia carpeta. Varias de estas herramientas sirven además para otros agentes de programación, como Codex o Gemini.

## Cómo están hechas

| Herramienta | Escrita en | Mientras se ejecuta Claude Code | Copia inicios de sesión de un sitio a otro | Qué pueden compartir las cuentas |
| --- | --- | --- | --- | --- |
| ccam | Go, un único binario estático | Nada, de forma predeterminada: ccam se reemplaza por `claude` (en Windows, donde eso no es posible, espera a que Claude Code termine); con `relay` o `auto_switch` activados, ccam sigue ejecutándose junto a las sesiones interactivas | No | Grupos: cada uno indica los elementos que comparte y sus cuentas; una cuenta puede estar en varios |
| claude-swap | Python 3.12+, se instala con uv o pipx | Nada con `cswap run`; `cswap auto` y la app de la barra de menús siguen ejecutándose | Sí, cuando intercambia el inicio de sesión | Con `cswap run`: configuración, `CLAUDE.md` y extensiones en bloque, historial opcional; servidores MCP copiados en cada inicio |
| CCS | Node.js 18+ o Bun | CCS se queda como proceso padre; los pools agregan un proxy local | No en sus carpetas de cuenta; los pools guardan sus propios inicios de sesión | Compartido o local según la cuenta, historial en grupos de contexto; servidores MCP copiados |
| clausona | TypeScript, Node.js 20+ | `claude` a secas pasa por una función del shell; `clausona run` mantiene Node como proceso padre; un proceso de Node en segundo plano después de cada salida | No, pero renueva por sí mismo los tokens de las cuentas inactivas para leer su uso | Todo salvo los archivos propios de cada cuenta, a partir de una principal; historial opcional; los servidores agregados con `claude mcp add` no se comparten |
| clauth | Rust | clauth se queda como proceso padre | Sí, cuando intercambia el inicio de sesión | Todo `~/.claude`, o nada |
| CAAM | Go | Depende del modo; un daemon opcional | Sí, en su modo vault | Lo fija el modo; servidores MCP copiados en cada inicio |
| cux | Go | Un envoltorio permanece alrededor de `claude` | Sí | Todo: una sola carpeta |
| CCSwitcher, Claude Switcher | Apps de macOS (Swift, Python) | La app de la barra de menús | Sí | Todo: una sola carpeta |

## Lo que ccam hace bien

### Los inicios de sesión se quedan donde los puso Claude Code

ccam nunca copia un inicio de sesión de Claude de un sitio a otro. El inicio de sesión de cada cuenta se queda en su carpeta, o en macOS en el elemento del Llavero propio de esa carpeta, y quien lo renueva es Claude Code. No hay ninguna copia guardada que pueda desincronizarse. Un `~/.claude` existente registrado con `ccam import` conserva el elemento del Llavero que usa `claude` a secas, así que la sesión sigue iniciada en ambos casos.

ccam renueva un token vencido solo en el panel y con `ccam usage --refresh`. Si el inicio de sesión está en el Llavero de macOS, inicia Claude Code un momento y hace que él renueve el token. Cualquier otro inicio de sesión lo renueva ccam por sí mismo: antes toma un bloqueo, y se niega mientras esa cuenta esté en ejecución, sin importar cómo se haya iniciado Claude Code (incluidas las sesiones en segundo plano y su daemon), y mientras el propio Claude Code esté renovando ese inicio de sesión. Así, nunca rota un token mientras una sesión lo está usando.

### De forma predeterminada, no hay nada entre tú y Claude Code

ccam lee un archivo, comprueba sus enlaces y se reemplaza por `claude` (`exec`). De forma predeterminada, mientras trabajas no hay ningún proceso de ccam, envoltorio, proxy ni daemon: la entrada estándar, las señales y el código de salida son de Claude Code, y sus solicitudes van directamente a Anthropic. Como Windows no puede reemplazar un proceso, allí ccam inicia Claude Code en la misma consola y espera su código de salida, sin hacer nada más. Con `relay = true` o `auto_switch = true`, ccam sigue ejecutándose de la misma forma junto a las sesiones interactivas para poder continuar una conversación en otra cuenta; las solicitudes de Claude Code siguen yendo directamente a Anthropic.

Iniciar una cuenta así agrega unos 4 ms (menos de 6 ms en el percentil 95), con un pico de memoria de 8 MB ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) con hyperfine, 300 ejecuciones). En la misma computadora portátil, solo arrancar el intérprete de Python tarda 13 ms, y Node.js, 31 ms, antes de que un programa haga nada.

### Los grupos deciden qué se comparte

Los servidores MCP, `settings.json`, `CLAUDE.md`, las extensiones (agentes, comandos, skills, plugins) y el historial de conversaciones son cinco elementos independientes. Un grupo indica qué elementos comparte y qué cuentas contiene, así que dos cuentas de trabajo pueden compartir el historial en un grupo `work` mientras una cuenta personal conserva el suyo, y las tres comparten los mismos servidores MCP a través de `default`. `ccam group set work --add memory` actualiza todas las cuentas del grupo con un solo plan; el [panel](/features/dashboard) hace lo mismo con casillas y muestra en gris un elemento que una cuenta ya recibe de otro grupo.

- Los servidores MCP se pasan con `--mcp-config` al iniciar, por lo que, de forma predeterminada, un inicio nunca toca `.claude.json`, el archivo que Claude Code reescribe mientras se ejecuta. ccam solo escribe ahí en los pasos que lo anuncian, con el bloqueo de Claude Code y con una copia de seguridad: para Remote Control, después de preguntar; cuando una cuenta deja de compartir MCP o vuelve a compartirlo, y con `ccam mcp import`. `ccam mcp add` agrega un servidor una sola vez para todo el grupo.
- Los demás elementos son enlaces a la carpeta del grupo, así que un cambio hecho en una cuenta aparece de inmediato en las demás. Al iniciar no se copia nada.
- Los inicios de sesión, `.claude.json` y el estado de ejecución nunca se comparten.

### Todo cambio se muestra antes y deja una copia de seguridad

`ccam group` y `ccam migrate` imprimen un plan y preguntan antes de mover nada. Si un archivo es distinto en una cuenta y en su grupo, tú eliges: conservar el del grupo, usar el tuyo o combinar el JSON; dentro de las carpetas se queda la copia del grupo, y el plan nombra los archivos que difieren. Los originales van a `.ccam-backup/<time>/`; al quitar una cuenta, se cierra su sesión y su carpeta va a una carpeta de papelera; y los archivos se reemplazan con un solo cambio de nombre, de modo que una escritura interrumpida deja el archivo anterior. `--dry-run` muestra lo que harían el inicio, el uso compartido, la migración, los atajos, las actualizaciones y las reparaciones. `ccam doctor --fix` repara los enlaces rotos y los permisos incorrectos.

### La misma conversación en la siguiente cuenta

`ccam next --auto --continue` consulta a la vez el uso de todas las cuentas, abre la que tiene más margen y continúa la conversación. Con el historial compartido, es la misma conversación; sin él, Claude Code la copia en la cuenta nueva (`--resume <file> --fork-session`), y ccam te dice cuántos tokens vuelve a leer la primera respuesta.

Cuando un límite detiene una sesión, el hook del plugin de ccam muestra una notificación, y `/ccam:switch` pasa la conversación a otra cuenta. De forma predeterminada, tú decides cuándo cambiar. Con `auto_switch` activado (Linux, macOS), ccam mueve la sesión por sí mismo, pero solo después de que Claude Code la haya detenido por un límite, y solo a una cuenta del mismo tipo que la que deja: otro asiento de la misma organización u otro plan personal ([detalles](/features/auto-switch)).

Nada vigila tu uso en segundo plano y, de forma predeterminada, las elecciones automáticas nunca sacan trabajo de una organización de Team o Enterprise ni lo meten en una, así que una conversación de la empresa nunca acaba por accidente en una cuenta privada. La línea de estado sugiere el comando cuando una cuenta llega al 90 %.

Como los scripts no pueden esperarte, `ccam --fallback work -p "…"` cambia de cuenta por ellos: cuando la cuenta llega a su límite, el mismo comando se vuelve a ejecutar con la cuenta que tiene más margen, y solo se imprime la salida de la ejecución que terminó. Un fallo que no se debe a un límite de uso se transmite tal cual. Para los workers en paralelo, `ccam pick` le da a cada uno una cuenta distinta con margen, y los dos comandos salen con el código 75 cuando a ninguna cuenta le queda margen.

### La cuenta adecuada en cada carpeta

`ccam folder work ~/code/company` hace que todos los inicios sin nombre de cuenta dentro de esa carpeta usen `work`, mientras el resto de tus proyectos siguen con la cuenta predeterminada. El ajuste está en el mismo `config.toml` que lee cada inicio, por lo que no cuesta tiempo.

### Un solo binario y descargas verificadas

ccam es un binario estático de unos 10 MB, sin entorno de ejecución que instalar, para Linux, macOS y Windows. Los scripts de instalación (`install.sh`, `install.ps1`) y `ccam update` comprueban cada descarga con las sumas de verificación SHA-256 de la versión, y ccam nunca se actualiza sin preguntar. No tiene telemetría: las únicas solicitudes que hace son las consultas de uso a Anthropic para tus cuentas (en paralelo, con un tiempo de espera de 3 segundos y una caché de 60 segundos), la comprobación en GitHub que hace el panel al abrirse por si hay una versión más reciente, y las descargas que tú pides. Con `usage_source = "claude"`, incluso esas consultas pasan por Claude Code, y ccam no envía ningún token.

## Dónde otras herramientas hacen más

- claude-swap, clauth, cux, CAAM y CCSwitcher pueden cambiar por sí solos una sesión interactiva en curso cuando una cuenta supera un umbral de uso. ccam cambia las ejecuciones `-p` con `--fallback`, y solo mueve por sí mismo una sesión interactiva con `auto_switch` activado (Linux, macOS) y después de que Claude Code la haya detenido por un límite; si no, la mueves tú, con la notificación al llegar al límite y `/ccam:switch`.
- En Windows sin el modo de desarrollador, ccam comparte carpetas, pero no archivos sueltos como `settings.json` (en ese caso, el primer `ccam add` solo comparte los servidores MCP y las extensiones); claude-swap y CCS, en cambio, los copian.
- CCSwitcher, Claude Switcher y claude-swap muestran el uso en la barra de menús de macOS.
- CCS, clausona, CAAM, clauth, ccswap y Claude Switcher también gestionan Codex y otros agentes de programación.
- clausona, además, activa y desactiva extensiones por cuenta (`ccam ext` solo las muestra), calcula por sí mismo el coste local en tokens (ccam se lo deja a [ccusage](https://ccusage.com): `ccam ccusage`) e incluye plugins de Claude Code que ejecutan flotas de workers en tmux y otras terminales.
- CAAM, CCSwitcher y Claude Switcher se instalan con Homebrew, y clauth y CAAM firman las sumas de verificación de sus versiones. ccam se instala con su script, con un `.deb` o con `go install`, y comprueba las sumas de verificación, que no van firmadas.

## ¿Cuál te conviene?

Elige una herramienta que intercambie el inicio de sesión si usas una sola cuenta cada vez, o si quieres que una sesión en curso cambie de cuenta sin reiniciarse, incluso antes de llegar al límite. Elige ccam si quieres varias cuentas a la vez, una sola configuración compartida, la misma conversación en la siguiente cuenta y, de forma predeterminada, nada ejecutándose junto a Claude Code, en Linux, macOS o Windows. Si no necesitas compartir nada, te bastan unos [simples alias del shell](/compare/aliases).

Que puedas usar más de una cuenta depende de los términos que rigen cada una. Léelos antes de empezar.

**Asientos de Team y Enterprise.** La selección automática de cuenta (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, la tecla `n` del panel y, si lo activas, [`auto_switch`](/features/auto-switch)) también cambia entre asientos de una misma organización de Claude Team o Enterprise, lo que puede infringir los términos de Anthropic. Lee las [preguntas frecuentes](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) y consúltalo con tu organización y con Anthropic antes de confiar en ella.
