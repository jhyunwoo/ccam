---
title: "ccam frente a los alias del shell"
description: "Los alias del shell con CLAUDE_CONFIG_DIR frente a ccam para usar varias cuentas de Claude Code, comparados función por función."
updated: 2026-10-26
order: 1
translation: machine
sourceHash: "c30d84bceba0"
---

Un alias del shell por cuenta es la forma más sencilla de usar varias cuentas de Claude Code. ccam hace lo mismo por debajo y agrega el uso compartido, el cambio de cuenta y el seguimiento del uso.

## Configuración con alias

Agrega a `~/.bashrc` o `~/.zshrc` una línea por cada cuenta adicional, abre una terminal nueva y ejecuta el alias una vez para iniciar sesión:

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

`claude` sigue siendo tu primera cuenta y `claude-work` inicia la segunda. Es el método que [describe la documentación de Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts).

## Configuración con ccam

Instala ccam y agrega la cuenta, en este caso con su propio comando de atajo:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add work --shortcut ccwork
```

`ccam work` y `ccwork` inician la cuenta, y los dos funcionan también en scripts.

## Comparación punto por punto

| | Alias del shell | ccam |
| --- | --- | --- |
| Inicios de sesión separados | Sí | Sí |
| Configuración de cada cuenta | Editar `~/.bashrc` e iniciar sesión | `ccam add` |
| Funciona en scripts y otros programas | No, los alias solo existen en el shell | Sí, `ccam work` y los atajos como `ccwork` son comandos de verdad |
| Configuración, `CLAUDE.md` y extensiones compartidos | Copiar o enlazar a mano | Sí, elegidos elemento por elemento, con copias de seguridad |
| Servidores MCP compartidos | A mano, en cada cuenta | `ccam mcp add`, una sola vez |
| Continuar una conversación en otra cuenta | No | `ccam next --continue` |
| Uso de todas las cuentas | No | `ccam usage` |
| Elegir la cuenta con más margen | No | `ccam next --auto` |
| Volver a ejecutar un trabajo `-p` con otra cuenta al llegar al límite | No | `ccam --fallback` |
| Una cuenta para cada carpeta de proyecto | No | `ccam folder` |
| Nombre de la cuenta en la línea de estado | No | `ccam statusline install` |
| Reparar enlaces rotos | A mano | `ccam doctor --fix` |
| Software adicional | Ninguno | Un único binario estático |

Elige los alias si tienes dos cuentas y no quieres que compartan nada. Elige ccam si quieres que las cuentas funcionen como una sola configuración. Puedes empezar con alias y pasarte a ccam más adelante: `ccam import` registra las carpetas `~/.claude-*` que ya tienes, sin moverlas.

[Cómo usar varias cuentas en una computadora](/guides/multiple-claude-code-accounts) explica los dos métodos paso a paso, y [ccam y otros selectores de cuentas](/compare/account-switchers) compara ccam con las herramientas que intercambian un único inicio de sesión.
