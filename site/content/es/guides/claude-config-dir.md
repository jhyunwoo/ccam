---
title: "Cómo funciona CLAUDE_CONFIG_DIR"
description: "Qué hace CLAUDE_CONFIG_DIR en Claude Code, qué se guarda en la carpeta, dónde guarda macOS el inicio de sesión y qué archivos pueden compartir las cuentas."
updated: 2026-11-29
order: 4
translation: machine
sourceHash: "e6982b4bbd14"
---

`CLAUDE_CONFIG_DIR` le indica a Claude Code qué carpeta usar en lugar de `~/.claude`. Ahí está todo lo que depende de la cuenta: el inicio de sesión, la configuración, los servidores MCP, los plugins y el historial de conversaciones. Si apuntas la variable a carpetas distintas, tienes cuentas separadas.

```sh
CLAUDE_CONFIG_DIR=~/.claude-work claude
```

## ¿Claude Code admite CLAUDE_CONFIG_DIR oficialmente?

Sí. Claude Code la incluye entre sus [variables de entorno](https://code.claude.com/docs/en/env-vars) como la forma de cambiar la carpeta de configuración, "useful for running multiple accounts side by side" (útil para usar varias cuentas a la vez), y su [guía de autenticación](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts) la usa para iniciar sesión con varias cuentas. Puedes definirla en tu shell o en la configuración de usuario, pero no en la de un proyecto.

## ¿Qué hay dentro de la carpeta?

Comprobado con Claude Code 2.1.309:

| Ruta | Contenido | Se puede compartir |
| --- | --- | --- |
| `.credentials.json` | Tokens de inicio de sesión (Linux, Windows), tokens OAuth de MCP | No |
| `.claude.json` | Datos de la cuenta, servidores MCP de usuario, estado de cada proyecto | No (los servidores MCP, por separado) |
| `settings.json` | Permisos, hooks, modelo, línea de estado, plugins | Sí |
| `CLAUDE.md` | Instrucciones globales | Sí |
| `agents/`, `commands/`, `skills/`, `plugins/` | Extensiones | Sí |
| `projects/` | Conversaciones en archivos `.jsonl`, memoria de cada proyecto | Sí |
| `history.jsonl` | Historial de prompts | Sí |
| `sessions/`, `shell-snapshots/`, `cache/` y otros | Estado de ejecución | No |

## ¿Qué suele causar problemas?

**Sin `CLAUDE_CONFIG_DIR`, `.claude.json` no está dentro de `~/.claude`.** En ese caso, Claude Code lo guarda en `~/.claude.json`, junto a la carpeta. Si empiezas a usar `CLAUDE_CONFIG_DIR=~/.claude`, Claude Code busca en su lugar `~/.claude/.claude.json` y no encuentra tu cuenta. `ccam import` lo resuelve enlazando los dos. Si `~/.claude` ya tiene su propio `.claude.json`, de una ejecución anterior con `CLAUDE_CONFIG_DIR=~/.claude`, ccam deja los dos archivos como están y te lo indica, porque solo tú sabes cuál es el correcto.

**En macOS, el inicio de sesión está en el Llavero, no en la carpeta.** Claude Code lo guarda con el nombre `Claude Code-credentials`. Si `CLAUDE_CONFIG_DIR` está definida, el nombre termina además en `-` seguido de los 8 primeros dígitos hexadecimales del SHA-256 de la ruta de la carpeta. El nombre de cuenta del elemento del Llavero es `$USER`. Por eso cada carpeta tiene su propia entrada en el Llavero, y una carpeta que se mueve o cambia de nombre pierde su inicio de sesión; de ahí que `ccam rename` conserve el nombre de la carpeta en macOS. Si el Llavero no permite la escritura, Claude Code recurre a un `.credentials.json` dentro de la carpeta, como explica [su documentación](https://code.claude.com/docs/en/authentication#credential-management).

**No todos los inicios de sesión se guardan en la carpeta.** Un inicio de sesión de Claude Console sin clave de API se guarda fuera de ella, así que las carpetas separadas no pueden mantener aparte dos inicios de sesión de ese tipo. Los inicios de sesión de claude.ai y las claves de API sí se guardan por carpeta.

## ¿Dónde está la carpeta en Windows?

De forma predeterminada, es `%USERPROFILE%\.claude`. El inicio de sesión está en el `.credentials.json` que hay dentro o, si Claude Code está configurado para usarlo, en el Administrador de credenciales de Windows, con un nombre derivado de la ruta de la carpeta, como en macOS. Para cada cuenta adicional, asigna otra carpeta a `CLAUDE_CONFIG_DIR`, igual que en Linux y macOS.

## ¿Las carpetas pueden compartir archivos?

Los enlaces simbólicos funcionan: Claude Code lee y escribe a través de un `settings.json` o una carpeta `projects/` enlazados, y conserva el enlace. La excepción son los servidores MCP, porque comparten `.claude.json` con el inicio de sesión; pásalos con `--mcp-config`.

ccam se basa precisamente en estas reglas. Consulta [Compartir entre cuentas](/features/share) para ver cómo enlaza las carpetas, y la [guía de varias cuentas](/guides/multiple-claude-code-accounts) para tener una visión de conjunto.
