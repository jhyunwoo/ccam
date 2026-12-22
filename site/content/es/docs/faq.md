---
title: "Preguntas frecuentes"
metaTitle: "Preguntas frecuentes: varias cuentas de Claude Code"
description: "Respuestas sobre ccam, las cuentas de Claude Code, los límites de uso, el uso compartido, la privacidad y los sistemas compatibles."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "8a178916aab6"
---

## ¿ccam es una herramienta oficial de Anthropic?

No. ccam es un proyecto de código abierto no oficial, sin relación con Anthropic y sin su respaldo. Usa la variable `CLAUDE_CONFIG_DIR`, que [Claude Code documenta](https://code.claude.com/docs/en/env-vars) para usar varias cuentas a la vez.

## ¿Puedo usar varias cuentas de Claude Code?

Depende de los términos de cada cuenta y, en las cuentas de trabajo, de la política de tu organización: los [Términos para consumidores](https://www.anthropic.com/legal/consumer-terms) de Anthropic en Pro y Max, sus [Términos comerciales](https://www.anthropic.com/legal/commercial-terms) en Team y Enterprise, y su [Política de uso](https://www.anthropic.com/legal/aup) en todos los planes. Revísalos antes de usar varias cuentas. ccam no aumenta, combina ni oculta los límites de ninguna cuenta, y cada cuenta se sigue deteniendo al llegar a los suyos. Lleva tu trabajo a otra de tus cuentas cuando se lo pides, o por sí mismo al llegar a un límite si activas [`auto_switch`](/features/auto-switch) (Linux y macOS). Comprueba si eso está permitido en tus cuentas antes de usarlo; la decisión es tuya.

**Asientos de Team y Enterprise.** La selección automática de cuenta (`ccam next`, `--fallback`, `ccam pick`, [`ccam agent`](/features/agent), la tecla `n` del panel y [`auto_switch`](/features/auto-switch) si lo activas) también cambia entre asientos de una misma organización de Claude Team o Enterprise. El centro de ayuda de Anthropic dice "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (cada asiento de un plan Team se asigna a una persona concreta, y solo esa persona puede usarlo) y "Users can't route their work through another user's account to use that user's remaining usage" (los usuarios no pueden hacer pasar su trabajo por la cuenta de otro usuario para aprovechar el uso que le queda) ([planes Team](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); lo mismo vale para los [planes Enterprise](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)). Por tanto, usar la selección automática entre asientos puede infringir los términos de Anthropic. Usarla ahí o no es decisión tuya: consúltalo con tu organización y con Anthropic antes de confiar en ella. Los planes personales (Pro, Max) se tratan en el párrafo anterior.

## ¿ccam se salta los límites de uso?

No más allá del límite propio de cada cuenta: cada cuenta conserva sus límites y se detiene al llegar a ellos, y ccam no los aumenta, combina ni oculta. ccam te los muestra y te permite continuar en otra de tus cuentas cuando una se agota; con `auto_switch` activado, lo hace por sí mismo (consulta la pregunta siguiente). Entre asientos de una misma organización de Team o Enterprise, continuar en otro asiento consume el uso que le queda a ese asiento, algo que el centro de ayuda de Anthropic descarta cuando el asiento es de otro usuario (consulta Asientos de Team y Enterprise, más arriba).

## ¿Puede ccam cambiar de cuenta por sí mismo cuando una sesión llega a su límite?

Solo si lo activas. Con `auto_switch = true` al principio de `~/.config/ccam/config.toml` (Linux y macOS; desactivado de forma predeterminada y experimental), cuando Claude Code detiene una sesión interactiva (iniciada por ccam) por un límite de 5 horas, semanal, de Opus, de Sonnet o de Fable, ccam termina la sesión y continúa la conversación con otra de tus cuentas que tenga margen: otro asiento de la misma organización de Team o Enterprise, u otro plan personal (Pro, Max). Nunca cambia antes del límite, nunca vigila tu uso en segundo plano y nunca saca trabajo de una organización de Team o Enterprise ni lo mete en una.

En los asientos, mueve tu trabajo de un asiento a otro, lo que puede infringir los términos de Anthropic (consulta Asientos de Team y Enterprise, más arriba). En los planes personales, los términos de Anthropic no lo aclaran: los Términos para consumidores prohíben acceder a los Servicios "through automated or non-human means" (por medios automatizados o no humanos) salvo que Anthropic lo permita expresamente, y un cambio envía un mensaje en tu nombre. Activarlo es decisión tuya.

En [`auto_switch`](/features/auto-switch) están todas las condiciones y lo que cuesta un cambio.

## ¿Cómo uso dos cuentas de Claude Code en una computadora?

Dale a cada cuenta su propia carpeta de configuración con `CLAUDE_CONFIG_DIR`. ccam lo hace por ti: ejecuta `ccam add` para cada cuenta y luego inícialas con `ccam personal` y `ccam work`, o con atajos a los que tú mismo pones nombre, como `ccwork`. La [Configuración inicial](/docs/quick-start) te guía paso a paso, y la [guía](/guides/multiple-claude-code-accounts) explica también cómo hacerlo a mano.

## ¿Cómo continúo una conversación en otra cuenta?

Ejecuta `ccam next --continue` en la carpeta: lleva la última conversación de la carpeta a la siguiente cuenta (con `--auto`, a la que tiene más margen). Dentro de Claude Code, `/ccam:switch`, del [plugin de ccam](/docs/install#claude-code-plugin), hace lo mismo con la sesión en la que estás. Si las dos cuentas comparten el historial de conversaciones (`ccam group set default --add history`, o un grupo propio: `ccam group add pair --items history --members work,side`), la cuenta nueva abre esa misma conversación; si no, Claude Code la copia en el historial de la cuenta nueva. Agrega `--brief` para que la cuenta nueva empiece con un resumen breve en lugar de con la conversación entera. En [Continuar al llegar al límite](/features/next) están todas las opciones.

## ¿ccam ve o envía mi inicio de sesión?

ccam nunca comparte ni copia tu inicio de sesión de Claude entre cuentas, y nunca copia los inicios de sesión de los servidores MCP. Solo lee el token de acceso de una cuenta para pedirle al endpoint de uso de Anthropic el uso de esa cuenta: para `ccam usage`, el panel, `ccam doctor` y la elección automática (`ccam next --auto`, `ccam pick`, `ccam agent`, `--fallback`, y `auto_switch` cuando una sesión llega a su límite). Solo renueva un token vencido en el panel y con `ccam usage --refresh`, y hace que Claude Code renueve un inicio de sesión que está en el Llavero de macOS; con `usage_source = "claude"`, no envía ningún token a ningún sitio y lee el inicio de sesión guardado (el archivo o la entrada del Llavero de macOS) solo para saber si sigue siendo válido. `ccam ext` y `ccam doctor` leen los nombres de los inicios de sesión MCP de una cuenta, nunca sus tokens. ccam no tiene telemetría. Aparte de esas consultas, la única solicitud que hace por iniciativa propia es la comprobación en GitHub que hace el panel por si hay una versión más reciente de ccam, y no incluye nada sobre ti ni sobre tus cuentas.

## ¿Cómo inicio sesión en un servidor remoto?

Ejecuta `ccam add` o `ccam login <name>` en la sesión SSH como siempre. Como Claude Code espera el inicio de sesión en el servidor, el navegador de tu computadora termina en una página `http://localhost:<port>/callback?code=…` que no carga. Copia esa dirección del navegador y pégala en la terminal: ccam se la pasa a Claude Code en el servidor, que completa el inicio de sesión. La dirección contiene un código de un solo uso, así que no la compartas.

## ¿Dónde se guardan mis cuentas?

En `~/.local/share/ccam/profiles/<name>/`, una carpeta por cuenta. En macOS, Claude Code guarda el inicio de sesión propiamente dicho en el Llavero, con un nombre derivado de esa carpeta; por eso `ccam rename` conserva allí el nombre antiguo de la carpeta.

## ¿Qué pasa con mi ~/.claude actual?

Nada, salvo que ejecutes `ccam import` o `ccam migrate`. La importación registra la carpeta donde está, así que `claude` a secas y `ccam <name>` siguen usando la misma cuenta y la misma configuración. `ccam migrate` copia su configuración, `CLAUDE.md`, las extensiones y los servidores MCP al grupo compartido `default`, y solo lee la carpeta, sin modificarla.

## ¿Qué sistemas admite ccam?

Linux (Ubuntu, Debian, Fedora, Arch, Alpine y otras), macOS y Windows 10 y 11, de forma nativa o dentro de WSL. En Windows, para compartir archivos como `settings.json` hace falta el modo de desarrollador; las carpetas compartidas funcionan sin él, y en ese caso el primer `ccam add` crea el grupo `default` solo con los servidores MCP y las extensiones ([compartir en Windows](/features/share#on-windows)).

## ¿Por qué un servidor MCP aparece solo en una cuenta?

Los servidores que agregas dentro de una sesión con `claude mcp add` se guardan solo para esa cuenta y, sin `-s user`, solo para la carpeta actual. ccam te avisa la próxima vez que inicias la cuenta, y `ccam mcp list` y `ccam ext` los muestran; mueve el servidor al grupo compartido con `ccam mcp import <account> <server>`.

## ¿ccam ralentiza Claude Code?

Iniciar Claude Code con ccam agrega unos 4 milisegundos, medidos con `scripts/perf-check.sh` en una computadora portátil. ccam lee un archivo pequeño, comprueba los enlaces compartidos y luego se reemplaza por `claude`, así que, de forma predeterminada, no se está ejecutando mientras trabajas. Como Windows no puede reemplazar un proceso, allí ccam inicia Claude Code y espera a que termine, sin hacer nada más. Con `relay` o `auto_switch` activados, ccam sigue ejecutándose de la misma forma junto a cada sesión interactiva, para poder continuar la conversación en otra cuenta.

## ¿Cómo actualizo ccam?

Ejecuta `ccam update`. Descarga la versión más reciente, comprueba su suma de verificación y reemplaza el archivo `ccam`; `ccam update --check` solo te dice si hay una versión más nueva. El panel también te avisa cuando la hay, y `U` la instala después de preguntar; ccam nunca se actualiza solo. Si instalaste el paquete `.deb`, instala el `.deb` nuevo con apt. Consulta [Actualizar](/docs/install#update).

## ¿Cómo desinstalo ccam?

Ejecuta `ccam uninstall`. Lista lo que se va a quitar y pregunta antes; después quita todas las cuentas (tras cerrar su sesión), los comandos de atajo, `~/.config/ccam`, `~/.local/share/ccam`, `~/.local/state/ccam` y el comando `ccam`. Un `~/.claude` importado se queda donde está, con una copia de lo que compartía en sus grupos. Consulta [Desinstalar](/docs/install#uninstall).
