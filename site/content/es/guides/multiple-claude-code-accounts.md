---
title: "Usar varias cuentas de Claude Code en una computadora"
description: "Usa varias cuentas de Claude Code a la vez con CLAUDE_CONFIG_DIR, a mano con alias del shell o automáticamente con ccam, y cambia de una a otra."
updated: 2026-12-05
order: 1
translation: machine
sourceHash: "c43b5d54d15c"
---

Dale a cada cuenta su propia carpeta de configuración. Claude Code toma la carpeta de la variable de entorno `CLAUDE_CONFIG_DIR`, y cada carpeta guarda su propio inicio de sesión, su configuración y su historial; así, todas las cuentas mantienen la sesión iniciada y puedes usarlas al mismo tiempo. Puedes configurarlo a mano con un alias del shell o dejar que lo haga ccam.

## ¿Cómo lo configuro a mano?

Es el método que [describe la documentación de Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Agrega a `~/.bashrc` o `~/.zshrc` una línea por cada cuenta adicional:

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

Abre una terminal nueva y ejecuta `claude-work`. Como la carpeta es nueva, Claude Code te pide que inicies sesión. A partir de ahí, `claude` es tu primera cuenta y `claude-work`, la segunda.

En Windows sin WSL, consigues lo mismo con una función de PowerShell en tu perfil (`notepad $PROFILE`):

```powershell
function claude-work { $env:CLAUDE_CONFIG_DIR = "$HOME\.claude-work"; try { claude @args } finally { Remove-Item Env:CLAUDE_CONFIG_DIR } }
```

## ¿Qué le falta al método de los alias?

Funciona bien con dos cuentas, pero conviene saber esto:

- Cada carpeta empieza vacía: sin configuración, sin `CLAUDE.md`, sin servidores MCP, sin agentes ni skills. Tienes que copiar o enlazar lo que necesites y mantener tú las copias sincronizadas.
- Los alias solo existen en los shells interactivos. Los scripts, los Makefiles y los demás programas no los ven.
- Los servidores MCP están en `.claude.json`, junto al inicio de sesión, así que no basta con enlazarlos entre carpetas.
- Las conversaciones se quedan en la cuenta donde empezaron, por lo que no puedes continuar una en otra cuenta.
- No hay nada que muestre el uso de todas las cuentas a la vez.

## ¿Puedo cambiar de cuenta con /login?

Sí, si solo cambias de vez en cuando. Escribir `/login` dentro de Claude Code [cambia la cuenta](https://code.claude.com/docs/en/quickstart) de la carpeta en la que estás. Solo puede haber una cuenta con la sesión iniciada a la vez, así que tienes que volver a iniciar sesión en cada cambio y no puedes usar dos cuentas a la vez. Con carpetas separadas te ahorras las dos cosas.

## ¿Cómo lo configuro con ccam?

ccam automatiza la misma idea y agrega lo que falta:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work --shortcut ccwork
```

Ahora `ccam personal` y `ccam work` inician las dos cuentas, y `ccwork`, el atajo que le diste a la cuenta de trabajo, también. Como son programas de verdad y no alias, funcionan también en scripts. Ejecuta `ccam` sin nada más para elegir una cuenta de una lista, y `ccam use work` para convertir una en la predeterminada.

La configuración, `CLAUDE.md`, los servidores MCP y las extensiones se comparten desde el principio. `ccam next --continue` continúa una conversación en la otra cuenta. Si activas el historial de conversaciones compartido, las dos cuentas trabajan sobre la misma conversación en lugar de sobre una copia. `ccam usage` muestra a la vez el uso de 5 horas y semanal de todas las cuentas.

Si ya usas `~/.claude`, ejecuta `ccam import` en vez de volver a agregar esa cuenta, o `ccam migrate` para copiar su configuración, sus servidores MCP y sus extensiones al grupo compartido `default`.

## ¿Cómo sé qué cuenta se está ejecutando?

Dentro de Claude Code, `/status` muestra la cuenta con la que iniciaste sesión. Con ccam, ejecuta una vez `ccam statusline install` y la línea de estado mostrará siempre el nombre de la cuenta y su uso, por ejemplo `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`.

## ¿Funciona en Windows y WSL?

Claude Code funciona [de forma nativa en Windows y dentro de WSL](https://code.claude.com/docs/en/setup). `CLAUDE_CONFIG_DIR` sirve en los dos casos, así que en Windows nativo basta con el alias o la función de PowerShell de arriba. ccam también funciona de forma nativa en Windows: instálalo en PowerShell con `irm https://ccam.dev/install.ps1 | iex`, o dentro de WSL con el comando de Linux. Los atajos pasan a ser `ccwork.exe`, y para compartir archivos como `settings.json` hace falta el modo de desarrollador ([Instalar ccam](/docs/install)).

## Solución de problemas

**Claude Code me pide iniciar sesión cada vez.** El primer inicio en una carpeta nueva siempre lo pide. Si lo sigue pidiendo, el inicio de sesión venció o se borró: ejecuta `ccam login work` (o ejecuta el alias una vez e inicia sesión).

**Un servidor MCP aparece solo en una cuenta.** Los servidores que agregas dentro de una sesión con `claude mcp add` pertenecen a esa cuenta y, sin `-s user`, solo a esa carpeta. Para llevar uno a todas las cuentas, usa `ccam mcp import work <server>`.

**La configuración es distinta en cada cuenta.** `ccam share work` muestra qué comparte la cuenta y a través de qué grupo; `ccam group join default work` hace que comparta lo mismo que `default`, después de mostrarte qué va a cambiar. `ccam doctor --fix` repara los enlaces rotos y guarda una copia de seguridad de cada archivo que cambia.

**Dos cuentas abren la misma conversación.** Evita trabajar en una misma conversación desde dos cuentas a la vez. ccam te avisa si lo intentas.

## ¿Cuál elijo?

Para dos cuentas que no comparten nada, basta con un alias. Si quieres compartir la configuración y los servidores MCP, usar más cuentas, ver el uso de un vistazo o continuar conversaciones, ccam te ahorra todo ese mantenimiento. La [comparación con los alias](/compare/aliases) muestra las diferencias una junto a otra, y [ccam y otros selectores de cuentas](/compare/account-switchers) trata las herramientas que, en cambio, intercambian un único inicio de sesión.

Que puedas usar más de una cuenta depende de los términos que rigen cada una. Léelos antes de empezar.

**Asientos de Team y Enterprise.** La selección automática de cuenta (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, la tecla `n` del panel y, si lo activas, [`auto_switch`](/features/auto-switch)) también cambia entre asientos de una misma organización de Claude Team o Enterprise, lo que puede infringir los términos de Anthropic. Lee las [preguntas frecuentes](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) y consúltalo con tu organización y con Anthropic antes de confiar en ella.
