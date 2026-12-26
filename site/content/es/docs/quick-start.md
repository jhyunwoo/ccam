---
title: "Configuración inicial"
metaTitle: "Configuración inicial: agrega cuentas de Claude Code"
description: "Configura ccam desde cero: agrega tus cuentas de Claude Code, trae tu configuración, dale a cada una un atajo como ccwork, activa el plugin y consulta el uso."
updated: 2026-12-26
order: 2
translation: machine
sourceHash: "a786d54356d8"
---

Esta página te guía desde una instalación recién hecha hasta tener varias cuentas entre las que puedes cambiar con una sola palabra. Primero [instala ccam](/docs/install), que necesita Claude Code. Si ya usas Claude Code, lee [¿Ya usas ~/.claude?](#already-using-claude), al final de esta página, antes de empezar.

## 1. Agrega tu primera cuenta

```sh
ccam add
```

El asistente te pide un nombre, como `personal` o `work`, qué elementos debe compartir la cuenta con tus otras cuentas y si quieres crear un atajo (consulta el paso 3). Después ejecuta `claude auth login`, que abre el navegador para que inicies sesión. En una máquina remota, el navegador puede acabar en una página `http://localhost:…/callback` que no carga; pega esa dirección en la terminal y ccam completará el inicio de sesión. Al terminar, verás esto:

```console
✓ personal (me@example.com) added
  no shortcut (add one with `ccam shortcut personal ccpersonal`)
```

## 2. Trae tu configuración actual

Si ya usabas Claude Code, tu configuración, `CLAUDE.md` y tus extensiones están en `~/.claude`, y tus servidores MCP, en `~/.claude.json`. Después de la primera cuenta, el asistente ofrece copiarlos al grupo compartido `default` para que todas las cuentas los tengan. Si respondiste que no, o agregaste la cuenta sin el asistente, ejecútalo tú:

```sh
ccam migrate
```

En ambos casos, ccam muestra lo que va a copiar y te pregunta antes. Solo lee `~/.claude`, nunca copia un inicio de sesión y deja fuera el historial de conversaciones salvo que agregues `--history`. Encontrarás los detalles en [copiar una configuración existente](/features/share#copy-an-existing-setup).

## 3. Agrega la segunda cuenta

```sh
ccam add work
```

Como ya diste el nombre en la línea de comandos, el asistente se salta esa pregunta y muestra los grupos a los que puede unirse la cuenta, con `default` marcado. Esta vez, dale a la cuenta su propio atajo, como `ccwork`, para poder iniciarla con una sola palabra. Después de los grupos, el asistente pregunta:

```console
 Create a shortcut command for work? [y/N]
 A command such as ccwork that opens Claude Code as this account.
```

Pulsa `y` y escribe un nombre, o pulsa Enter para usar el que te sugiere:

```console
 Shortcut name [ccwork]: █
 a-z, 0-9, '.', '-' and '_'; Enter alone uses ccwork
```

Luego inicia sesión con la otra cuenta en el navegador. ccam confirma la cuenta y su atajo:

```console
✓ work (work@example.com) added
  shortcut: ccwork
```

## 4. Cambia de cuenta

`ccam work` inicia Claude Code con la cuenta work. Si te saltaste la pregunta del atajo, puedes agregar uno en cualquier momento:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Ahora cualquiera de estos comandos inicia Claude Code con la cuenta work (`2` es su número en `ccam list`):

```sh
ccwork
ccam work
ccam 2
```

Si ejecutas `ccam` sin nada más, se abre el [panel](/features/dashboard): ve a una cuenta con las flechas o con su número y pulsa Enter. En [Cambiar de cuenta](/features/launch) tienes todas las formas de iniciar una cuenta.

Todo lo que va después del atajo o del nombre de la cuenta llega a Claude Code sin cambios, así que sigues usando las opciones que ya conoces:

```sh
ccwork --resume
ccam work -p "fix the failing test" --output-format json
cat error.log | ccwork -p "what caused this?"
```

## 5. Activa el plugin y la línea de estado

Con dos pasos más, los límites de uso son más fáciles de llevar. Primero, instala el plugin de ccam desde Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

El plugin te avisa cuando una sesión se detiene por un límite de uso, registra el límite para que ccam no vuelva a elegir esa cuenta antes de tiempo, agrega `/ccam:switch` y permite que Claude reparta partes de una tarea entre tus otras cuentas con `ccam agent`. Basta con instalarlo una vez: el grupo `default` comparte las extensiones y `settings.json`, así que todas sus cuentas reciben el plugin. `ccam ext` muestra qué cuentas lo cargan. [Skills y plugins](/docs/skills) explica para qué sirve cada skill y cada comando.

Después, haz que la línea de estado de Claude Code muestre el nombre de la cuenta y su uso:

```sh
ccam statusline install
```

A partir de ahí, la línea de estado muestra, por ejemplo, `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h` (una barra y el tiempo hasta el restablecimiento para cada límite), así que ningún límite te toma por sorpresa.

## 6. Elige qué compartir

De forma predeterminada, las cuentas comparten a través del grupo `default` los servidores MCP, `settings.json`, el `CLAUDE.md` global y las extensiones (agentes, comandos, skills y plugins). El historial de conversaciones no se comparte. Agrégalo al grupo si quieres continuar conversaciones de una cuenta a otra:

```sh
ccam group set default --add history
```

Antes de cambiar nada, ccam muestra lo que va a mover en cada cuenta. Los detalles están en [compartir entre cuentas](/features/share).

## 7. Consulta el uso y sigue trabajando al llegar al límite

```sh
ccam usage
ccam next --continue
```

`ccam usage` muestra el uso de 5 horas y semanal de todas las cuentas ([Uso de todas las cuentas](/features/usage)). Cuando una cuenta llega a su límite, `ccam next --continue` abre la misma conversación con la siguiente cuenta, y `/ccam:switch` hace lo mismo desde dentro de Claude Code ([Continuar al llegar al límite](/features/next)). En Linux y macOS, el [cambio automático de cuenta](/features/auto-switch) puede hacerlo por ti. En una tarea larga, Claude también puede repartir partes del trabajo entre tus otras cuentas con [`ccam agent`](/features/agent).

## ¿Ya usas ~/.claude?

Registra esa carpeta en lugar de volver a iniciar sesión:

```sh
ccam import
```

La carpeta se queda donde está, y `claude` a secas sigue funcionando como antes.
