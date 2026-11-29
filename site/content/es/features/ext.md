---
title: "Inspeccionar extensiones"
description: "ccam ext muestra los skills, comandos, plugins, servidores MCP y hooks que carga cada cuenta, de dónde sale cada uno y qué está roto."
updated: 2026-11-29
order: 16
translation: machine
sourceHash: "9f5705204b5f"
---

`ccam ext` responde a la pregunta "¿por qué este skill (o este servidor MCP) funciona en una cuenta y en la otra no?". Para cada cuenta, enumera las extensiones que carga Claude Code y de dónde sale cada una: un grupo, la carpeta propia de la cuenta o el proyecto en el que estás. Debajo de la tabla, indica qué impide que una extensión se cargue como esperas. No cambia nada.

## Uso

```sh
ccam ext
ccam ext work
```

`ccam ext` muestra todas las cuentas una al lado de otra, y `ccam ext work`, solo `work` (por nombre o por número):

```console
$ ccam ext
Skills
          personal   work
  half    account !  -
  review  -          default

Commands
          personal  work
  deploy  default   default

MCP servers
       personal   work
  ctx  default !  default

Hooks (commands per event)
              personal     work
  PreToolUse  1 (default)  1 (default)

This project (/home/me/code/app):
  commands: ship
  MCP servers: fs

Sources: a group name (shared), account (its own folder), local (its own, for this folder only), - (not loaded); (off): installed, not turned on.
! personal: MCP server ctx is defined differently in group default's mcp.json and .claude.json
! personal: half: no SKILL.md, so Claude Code does not load it
```

Cada celda indica de dónde sale ese elemento en esa cuenta: el grupo (`default`), `account` si está en la carpeta propia de la cuenta, `local` para un servidor MCP que la cuenta tiene solo para esta carpeta, o `-` si la cuenta no lo tiene. Un plugin instalado pero no activado muestra `(off)` después de su origen. `!` marca un elemento con un problema, que se explica debajo de la tabla; los problemas que no pertenecen a ninguna cuenta, como los servidores que solo tiene `claude` a secas, van al final, sin nombre.

```sh
ccam ext --json
```

`--json` imprime el mismo informe para scripts (`accounts`, el proyecto, `problems`), con `remote` en los servidores MCP a los que Claude Code accede por la red. Si no hay cuentas, imprime el informe con `accounts: []`.

## Qué lee

| Tipo | Dónde | Origen que muestra |
| --- | --- | --- |
| Skills | cada carpeta de `skills/` que tiene un `SKILL.md` | el grupo al que enlaza `skills/`, o `account` |
| Comandos, agentes | los archivos `.md` de `commands/` y `agents/`, con las subcarpetas como `folder/name` | el grupo, o `account` |
| Plugins | `plugins/installed_plugins.json`; cada plugin se activa o se desactiva con `enabledPlugins` en la configuración de la cuenta y en la del proyecto, y uno instalado solo para un proyecto aparece solo en ese proyecto | el grupo, o `account`; `(off)` si no está activado |
| Servidores MCP | el `mcp.json` del grupo (si MCP se comparte), el `.claude.json` de la cuenta (sus propios servidores y los que tiene solo para esta carpeta) y los servidores de sus plugins, como `plugin:<plugin>:<server>` | el grupo, `account` o `local` |
| Hooks | `hooks` en `settings.json`, contados por evento | el grupo, o `account` |
| Este proyecto | `.claude/skills`, `.claude/commands`, `.claude/agents`, `.claude/settings.json`, `.claude/settings.local.json` y `.mcp.json` en la carpeta actual | se muestra una sola vez; una cuenta que no ha confiado en la carpeta recibe un problema por los servidores de su `.mcp.json` |

## Problemas que señala

- **Enlaces rotos**: un enlace en `skills/`, `commands/` o `agents/` cuyo destino ya no existe, o una carpeta compartida (`skills`, `commands`, `agents`, `plugins`) que enlaza con un lugar que no existe (repáralo con `ccam doctor --fix`, que vuelve a crear la carpeta del grupo si falta).
- **Una carpeta de skill sin `SKILL.md`**: Claude Code se la salta.
- **Un servidor MCP definido de forma distinta en dos sitios**: el `mcp.json` del grupo y el `.claude.json` de la cuenta, o uno de ellos y el `.mcp.json` del proyecto. Las definiciones idénticas en los dos sitios (como las que escribe `mcp_strategy = "sync"`) no son un problema. Mueve un servidor propio de una cuenta al grupo con `ccam mcp import <account> <server>`.
- **Un `installed_plugins.json` que no es un JSON válido**, un plugin que `enabledPlugins` no nombra y un plugin al que le falta la carpeta.
- **Servidores que solo carga una cuenta**: un servidor que solo está en el `.claude.json` de esta cuenta, y que las demás cuentas de su grupo no cargan, y uno que está en el ámbito local de la cuenta para esta carpeta (lo que hace `claude mcp add` salvo que le pases `-s user`). Cada uno viene con el comando `ccam mcp import` que lo comparte. Los servidores del `~/.claude.json` de `claude` a secas que no carga ninguna cuenta vienen con el comando `ccam migrate --mcp`.
- **Un servidor del proyecto pendiente de aprobación**: la cuenta todavía no ha confiado en la carpeta, así que Claude Code pregunta una vez, y hasta entonces los servidores del `.mcp.json` del proyecto esperan. El problema indica dónde aprobarlos: `"enabledMcpjsonServers"` en el `settings.json` de las cuentas del grupo que comparte la configuración, o en el de esta cuenta. La confianza que se da al worktree principal de un repositorio git vale también para sus demás worktrees.
- **Inicios de sesión y conectores**: un servidor MCP que necesita un inicio de sesión en esta cuenta cuando otra cuenta ya ha iniciado sesión en él (un inicio de sesión solo vale para una cuenta; inicia sesión con `/mcp`), y los conectores de claude.ai que otra cuenta ha usado y esta no.

## Seguridad y casos límite

- `ccam ext` no cambia nada ni hace solicitudes de red. Lee los nombres de los servidores y el número de hooks, nunca los valores de `env` ni de los encabezados de las definiciones MCP. Para comprobar los inicios de sesión de MCP, lee sus nombres, que se guardan junto al inicio de sesión de cada cuenta (en macOS, en el Llavero), nunca los tokens, y solo en las cuentas que cargan un servidor que también carga otra cuenta.
- Muestra lo que hay en el disco. Si la configuración administrada bloquea un servidor, este sigue apareciendo; un plugin desactivado en la configuración muestra `(off)`.
- Ejecútalo en la carpeta del proyecto para incluir la carpeta `.claude` y el `.mcp.json` de ese proyecto.

## Páginas relacionadas

- [Compartir entre cuentas](/features/share)
- [Servidores MCP compartidos](/features/mcp)
- [Comprobar y reparar](/features/doctor)
